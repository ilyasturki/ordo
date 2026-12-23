package io.github.ilyasturki.ordo.compose.sync

import io.github.ilyasturki.ordo.compose.core.CoreApi
import io.github.ilyasturki.ordo.compose.core.perform
import io.github.ilyasturki.ordo.compose.core.replay
import io.github.ilyasturki.ordo.compose.data.Kept
import io.github.ilyasturki.ordo.compose.data.Prefs
import io.github.ilyasturki.ordo.compose.data.Queued
import io.github.ilyasturki.ordo.compose.data.Session
import io.github.ilyasturki.ordo.compose.data.Store
import io.github.ilyasturki.ordo.compose.data.StoredProject
import io.github.ilyasturki.ordo.compose.data.Views
import io.github.ilyasturki.ordo.compose.model.Answer
import io.github.ilyasturki.ordo.compose.model.Filter
import io.github.ilyasturki.ordo.compose.model.Ops
import io.github.ilyasturki.ordo.compose.model.Project
import io.github.ilyasturki.ordo.compose.model.View
import io.github.ilyasturki.ordo.compose.model.ViewEdit
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Deferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.async
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asSharedFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import okhttp3.sse.EventSource
import java.io.File

data class Entry(
    val id: String,
    val name: String,
    val stamp: String,
    val raw: String,
    val project: Project,
    val error: String? = null,
)

// What keeps edits from reaching the server, once it is worth telling: never a single blip.
sealed interface Trouble {
    data class Failing(val since: Long, val message: String, val offline: Boolean) : Trouble
    data class Refused(val message: String) : Trouble
    data class Outdated(val message: String) : Trouble
    data object Expired : Trouble
}

data class SyncState(
    val booted: Boolean = false,
    // False for the turn of a cold start that shows the current project alone: a page that names another one waits.
    val complete: Boolean = false,
    val session: Session? = null,
    val projects: List<Entry> = emptyList(),
    val prefs: Prefs = Prefs(),
    val views: Map<String, View> = emptyMap(),
    val pending: Int = 0,
    // Images on the phone the server hasn't stored yet, each named by an edit that waits behind it.
    val uploads: Int = 0,
    // Projects whose folds or filter the server hasn't had yet.
    val viewsWaiting: Int = 0,
    val lastSync: Long = 0,
    val trouble: Trouble? = null,
    // Why the last round failed, empty once one gets through.
    val error: String = "",
) {
    val signedIn: Boolean get() = session != null && !session.expired
    val waiting: Boolean get() = pending > 0 || uploads > 0 || viewsWaiting > 0

    // What hasn't reached the server, in words: "2 edits and 1 photo".
    val waitingWords: String
        get() = listOfNotNull(
            when (pending) {
                0 -> null
                1 -> "1 edit"
                else -> "$pending edits"
            },
            when (uploads) {
                0 -> null
                1 -> "1 photo"
                else -> "$uploads photos"
            },
            when (viewsWaiting) {
                0 -> null
                1 -> "1 fold or filter"
                else -> "$viewsWaiting folds or filters"
            },
        ).joinToString(" and ")

    fun project(id: String): Entry? = projects.firstOrNull { it.id == id }
}

class Snack(val message: String, val action: String? = null, val run: (suspend () -> Unit)? = null)

enum class Round { OK, RETRY, STOP }

data class Delays(
    val sync: Long = 400,
    val poll: Long = 30_000,
    val firstBackoff: Long = 2_000,
    val maxBackoff: Long = 60_000,
    val reconnect: Long = 5_000,
    val maxReconnect: Long = 60_000,
    val failuresBeforeTrouble: Int = 3,
    val graceBeforeTrouble: Long = 3 * 60_000,
)

// The phone's copy of every project and the queue of edits made on it, synced with ordo serve.
// One lane runs every core call and state change in order.
class SyncEngine(
    private val store: Store,
    private val newCore: () -> CoreApi,
    private val scope: CoroutineScope,
    private val deviceName: String,
    private val delays: Delays = Delays(),
    private val clock: () -> Long = System::currentTimeMillis,
    private val api: (Session) -> Api = { Api(it.server, it.token) },
    private val background: () -> Unit = {},
    private val io: CoroutineDispatcher = Dispatchers.IO,
) {
    @OptIn(kotlinx.coroutines.ExperimentalCoroutinesApi::class)
    private val lane = Dispatchers.Default.limitedParallelism(1)

    private val _state = MutableStateFlow(SyncState())
    val state: StateFlow<SyncState> = _state.asStateFlow()

    private val _snacks = MutableSharedFlow<Snack>(extraBufferCapacity = 16)
    val snacks: SharedFlow<Snack> = _snacks.asSharedFlow()

    // Made by boot, on the lane: loading the Go library stays off the main thread.
    private lateinit var core: CoreApi

    val images get() = store.images

    private val booted = CompletableDeferred<Unit>()
    private var queue: List<Queued> = emptyList()
    private var unsent: List<String> = emptyList()
    private var viewEdits: Map<String, ViewEdit> = emptyMap()
    private var seq = 0L
    private val opened = HashSet<String>()
    private var timer: Job? = null
    private var inflight: Deferred<Round>? = null
    private var again = false
    private var backoff = 0L
    private var failures = 0
    private var failingSince = 0L
    private var foreground = false
    // The last state asked for, set in the caller's order: the lane applies it whatever order the calls reach it in.
    @Volatile
    private var wanted = false
    private var stream: EventSource? = null
    // The wait before the stream's next try: doubles from delays.reconnect while it fails, back to zero once one opens.
    private var reconnectIn = 0L
    private var streamGen = 0

    private inline fun publish(f: SyncState.() -> SyncState) = _state.update(f)

    private val session: Session? get() = _state.value.session

    suspend fun boot() = withContext(lane) {
        if (booted.isCompleted) return@withContext
        core = newCore()
        val session = store.session()
        val stored = store.projects()
        queue = store.queue()
        seq = queue.lastOrNull()?.seq ?: 0
        val prefs = store.prefs()
        val lastSync = store.lastSync()
        images.sweep()
        unsent = images.waiting()
        val views = withOldFilters(store.views(), prefs)
        viewEdits = views.unsent
        fun load(meta: StoredProject, cached: String) = runCatching {
            val raw = if (Project.holdsCategories(cached)) settled(meta.id, cached) else cached
            Entry(meta.id, meta.name, meta.stamp, raw, Project.parse(raw), meta.error)
        }.getOrNull()
        // The project on screen is parsed and shown first: the others follow in the same lane turn, so no round sees a partial list.
        val shown = stored.firstOrNull { it.first.id == prefs.current }?.let { (meta, raw) -> load(meta, raw) }
        fun booted(at: SyncState, projects: List<Entry>, complete: Boolean) = at.copy(
            booted = true,
            complete = complete,
            session = session,
            projects = projects,
            prefs = prefs.copy(filters = emptyMap()),
            views = views.held,
            pending = queue.size,
            uploads = unsent.size,
            viewsWaiting = viewEdits.size,
            lastSync = if (session == null) 0 else lastSync,
            trouble = if (session?.expired == true) Trouble.Expired else null,
        )
        if (shown != null) publish { booted(this, listOf(shown), false) }
        val entries = stored.mapNotNull { (meta, raw) -> if (meta.id == shown?.id) shown else load(meta, raw) }
        publish { booted(this, rankProjects(entries), true) }
        booted.complete(Unit)
        if (session?.expired == false) scope.launch { sync() }
    }

    // Moves the filters of prefs.json, once: the views are saved first, so a crash repeats the move.
    private fun withOldFilters(views: Views, prefs: Prefs): Views {
        if (prefs.filters.isEmpty()) return views
        val moved = prefs.filters.filterValues { it.hasValues }.mapValues { View(filter = it.value) }
        val next = views.copy(held = moved + views.held)
        store.saveViews(next)
        store.savePrefs(prefs.copy(filters = emptyMap()))
        return next
    }

    suspend fun awaitBoot() = booted.await()

    // A copy the core refuses stays as it was cached.
    private fun settled(pid: String, raw: String): String = try {
        core.open(raw)
        opened += pid
        core.project(pid).ifEmpty { raw }
    } catch (_: Exception) {
        raw
    }

    private fun ensureOpen(e: Entry) {
        if (e.id in opened) return
        try {
            core.open(e.raw)
            opened += e.id
        } catch (_: Exception) {
            // The core refuses the copy: the edit then answers gone.
        }
    }

    // Runs a user's edit on the phone's copy and queues what the server replays. said speaks for an op that answers no message.
    suspend fun edit(pid: String, op: JsonObject, quiet: Boolean = false, said: String = ""): Answer = withContext(lane) {
        _state.value.project(pid)?.let(::ensureOpen)
        val a = core.perform(pid, op)
        val queued = a.queue
        if (!a.applied || queued == null) {
            when {
                a.status == "conflict" && a.theirs != null ->
                    snack(a.msg, "Keep mine") { edit(pid, op.with("base", a.theirs)) }
                a.clash != null -> {}
                a.status != "unchanged" && a.msg != "" -> snack(a.msg)
            }
            return@withContext a
        }
        land(pid, listOf(queued))
        val msg = a.msg.ifEmpty { said }
        if (!quiet && msg != "") {
            val undo = a.undo
            if (undo.isEmpty()) snack(msg) else snack(msg, "Undo") { replay(pid, undo) }
        }
        a
    }

    // The ops are one undo step: Undo takes them back last first; a failing step takes back those before it.
    suspend fun editAll(pid: String, ops: List<JsonObject>, said: String): Boolean = withContext(lane) {
        _state.value.project(pid)?.let(::ensureOpen)
        val undo = ArrayList<JsonObject>()
        for (op in ops) {
            val a = core.perform(pid, op)
            val queued = a.queue
            if (!a.applied || queued == null) {
                if (undo.isNotEmpty()) replay(pid, undo)
                if (a.msg != "") snack(a.msg)
                return@withContext false
            }
            land(pid, listOf(queued))
            undo.addAll(0, a.undo)
        }
        snack(said, "Undo") { replay(pid, undo) }
        true
    }

    // The bytes are on the phone before this op: a crash between the two leaves a file to upload, never a line the server can't show.
    suspend fun attach(pid: String, tid: String, kept: List<Kept>): Answer = withContext(lane) {
        tracked()
        val a = edit(pid, Ops.attach(tid, kept.map(Kept::line)))
        if (a.queue == null) {
            schedule(delays.sync)
            if (!foreground) background()
        }
        a
    }

    private fun tracked() {
        unsent = images.waiting()
        publish { copy(uploads = unsent.size) }
    }

    // The image's file on the phone, fetched the first time; null when it can't be had right now.
    suspend fun image(name: String): File? = withContext(io) {
        images.file(name)?.let { return@withContext it }
        val s = session?.takeUnless { it.expired } ?: return@withContext null
        try {
            images.cached(name) { api(s).image(name, it) }
        } catch (e: CancellationException) {
            throw e
        } catch (_: Exception) {
            null
        }
    }

    // Applies ops as they are, an undo's, and queues those that changed something.
    suspend fun replay(pid: String, ops: List<JsonObject>) = withContext(lane) {
        _state.value.project(pid)?.let(::ensureOpen)
        val landed = ops.filter { core.replay(pid, it).applied }
        if (landed.isNotEmpty()) land(pid, landed)
    }

    suspend fun createProject(name: String, group: String = ""): String? {
        val pid = Ops.newId()
        if (!edit(pid, Ops.projectCreate(name), quiet = true).applied) return null
        if (group != "") edit(pid, Ops.projectGroup(group), quiet = true)
        return pid
    }

    private fun land(pid: String, ops: List<JsonObject>) {
        val queued = ops.map { Queued(++seq, Ops.newId(), pid, it) }
        queue = queue + queued
        if (ops.any { it.action == "project.delete" }) {
            core.close(pid)
            opened -= pid
            viewEdits = viewEdits - pid
            val views = _state.value.views - pid
            publish { copy(projects = projects.filter { it.id != pid }, pending = queue.size, views = views, viewsWaiting = viewEdits.size) }
            store.saveQueue(queue)
            store.saveViews(Views(views, viewEdits))
            store.deleteProject(pid)
        } else {
            val raw = core.project(pid).ifEmpty { error("The project is not open") }
            val p = Project.parse(raw)
            val prev = _state.value.project(pid)
            opened += pid
            val e = Entry(pid, p.name, prev?.stamp.orEmpty(), raw, p, prev?.error)
            publish { copy(projects = rankProjects(projects.filter { it.id != pid } + e), pending = queue.size) }
            // The queue first: an op that is queued brings the server's copy back, a copy saved without its op stays behind.
            store.saveQueue(queue)
            store.saveProject(StoredProject(pid, p.name, e.stamp, e.error), raw)
        }
        schedule(delays.sync)
        if (!foreground) background()
    }

    private fun schedule(ms: Long) {
        timer?.cancel()
        timer = null
        if (ms < 0 || !_state.value.signedIn) return
        timer = scope.launch {
            delay(ms)
            sync()
        }
    }

    // One round at a time; a round asked for meanwhile runs once after it.
    suspend fun sync(): Round {
        val round = withContext(lane) {
            inflight?.also { again = true } ?: scope.async(lane) {
                try {
                    run()
                } finally {
                    inflight = null
                    if (again) {
                        again = false
                        scope.launch { sync() }
                    }
                }
            }.also { inflight = it }
        }
        return round.await()
    }

    private suspend fun run(): Round {
        val s = session
        if (s == null || s.expired) return Round.STOP
        timer?.cancel()
        try {
            if (!upload(s)) return Round.STOP
            val sent = queue
            val sentViews = viewEdits
            val last = sent.lastOrNull()?.seq ?: seq
            val busy = sent.mapTo(HashSet()) { it.project }
            val have = _state.value.projects
                .filter { it.id !in busy && it.stamp != "" && it.error == null }
                .associate { it.id to it.stamp }
            val answer = withContext(io) { api(s).sync(sent.map { it.op.withIds(it.qid, it.project) }, have, sentViews) }
            if (session != s) return Round.STOP
            adopt(answer.projects, last)
            adoptViews(answer.views, sentViews)
            report(sent, answer.results)
            backoff = 0
            failures = 0
            failingSince = 0
            val now = clock()
            publish { copy(lastSync = now, trouble = null, error = "") }
            store.saveLastSync(now)
            schedule(if (waiting) delays.sync else if (foreground) delays.poll else -1)
            return Round.OK
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            return if (session == s) failed(e) else Round.STOP
        }
    }

    private val waiting: Boolean get() = queue.isNotEmpty() || unsent.isNotEmpty() || viewEdits.isNotEmpty()

    // Sends the images ahead of the ops naming them, those kept meanwhile too; false when the session changed under it.
    private suspend fun upload(s: Session): Boolean {
        while (true) {
            val name = unsent.firstOrNull() ?: return true
            val file = images.file(name)
            if (file != null) {
                try {
                    withContext(io) { api(s).putImage(name, file) }
                } catch (e: ServerError) {
                    // The same bytes get the same answer: one bad image can't hold back every edit behind it.
                    if (e.status == 401 || e.status == 408 || e.status == 429 || e.status >= 500) throw e
                    snack("The server refused an image: ${e.message}")
                }
                if (session != s) return false
                images.stored(name)
            }
            tracked()
        }
    }

    private fun failed(e: Exception): Round {
        if (e is ServerError && e.status == 401) {
            expire()
            return Round.STOP
        }
        val now = clock()
        failures++
        if (failingSince == 0L) failingSince = now
        val message = e.message.orEmpty()
        val trouble = when {
            e is ServerError && e.status == 409 -> Trouble.Outdated(message)
            e is ServerError && e.status in 400..499 -> Trouble.Refused(message)
            waiting && (failures >= delays.failuresBeforeTrouble || now - failingSince >= delays.graceBeforeTrouble) ->
                Trouble.Failing(failingSince, message, e is Offline)
            else -> _state.value.trouble
        }
        publish { copy(trouble = trouble, error = message) }
        if (trouble is Trouble.Outdated) return Round.STOP
        backoff = minOf(delays.maxBackoff, if (backoff == 0L) delays.firstBackoff else backoff * 2)
        // Out of sight, WorkManager retries what waits; nothing else needs the radio.
        if (foreground) schedule(backoff) else if (waiting) background()
        return Round.RETRY
    }

    // Takes the server's copy of each project, with the edits queued since the request put back on top.
    private fun adopt(states: List<ProjectState>, last: Long) {
        val sent = queue.size
        queue = queue.filter { it.seq > last }
        val later = queue
        val onServer = states.mapTo(HashSet()) { it.id }
        val mine = _state.value.projects
        val next = ArrayList<Entry>()
        val saves = ArrayList<Entry>()
        for (st in states) {
            val held = mine.firstOrNull { it.id == st.id }
            val raw = st.raw()
            if (raw == null) {
                if (held != null) {
                    if (st.error == held.error) {
                        next += held
                    } else {
                        val e = held.copy(error = st.error)
                        next += e
                        saves += e
                    }
                }
                continue
            }
            try {
                core.open(raw)
            } catch (err: Exception) {
                val e = held?.copy(error = err.message ?: "Can't open this project") ?: continue
                next += e
                saves += e
                continue
            }
            opened += st.id
            for (q in later) if (q.project == st.id) core.replay(st.id, q.op)
            val merged = core.project(st.id)
            val p = Project.parse(merged)
            val e = Entry(st.id, p.name, st.stamp, merged, p)
            next += e
            saves += e
        }
        val createdSince = later.filter { it.op.action == "project.create" }.mapTo(HashSet()) { it.project }
        val gone = ArrayList<String>()
        for (p in mine) {
            if (p.id in onServer) continue
            if (p.id in createdSince) {
                next += p
                continue
            }
            core.close(p.id)
            opened -= p.id
            gone += p.id
        }
        val arranged = rankProjects(next)
        if (arranged != mine || queue.size != _state.value.pending || gone.isNotEmpty()) {
            publish { copy(projects = arranged, pending = queue.size) }
        }
        if (queue.size != sent) store.saveQueue(queue)
        for (e in saves) store.saveProject(StoredProject(e.id, e.name, e.stamp, e.error), e.raw)
        for (id in gone) store.deleteProject(id)
    }

    // Takes the server's view of each project, with the changes made since the request on top. A
    // project with no view file gets the one held here, unless it just went out: a server that
    // can't write the file would otherwise have it sent again every round.
    private fun adoptViews(theirs: Map<String, View>?, sent: Map<String, ViewEdit>) {
        val heldBefore = _state.value.views
        val editsBefore = viewEdits
        var edits = viewEdits.filter { (pid, edit) -> sent[pid] != edit }
        var held = heldBefore
        if (theirs != null) {
            val ids = _state.value.projects.map { it.id }
            held = held.filterKeys { it in ids }
            for (id in ids) {
                val view = theirs[id]
                val mine = held[id]
                if (view != null) {
                    held = held + (id to (edits[id]?.onto(view) ?: view))
                } else if (mine != null && !mine.empty && id !in edits && id !in sent) {
                    edits = edits + (id to ViewEdit(mine.folds, mine.filter))
                }
            }
        }
        viewEdits = edits
        if (held == heldBefore && edits == editsBefore) return
        publish { copy(views = held, viewsWaiting = edits.size) }
        store.saveViews(Views(held, edits))
    }

    private fun report(sent: List<Queued>, results: List<SyncResult>) {
        for (r in results) {
            val q = sent.firstOrNull { it.qid == r.id } ?: continue
            if (!r.isProblem()) continue
            val theirs = r.theirs
            if (r.status == "conflict" && theirs != null) {
                val mine = q.op.with("base", theirs)
                snack(r.msg.ifEmpty { "Changed on another device" }, "Keep mine") { edit(q.project, mine) }
            } else if (r.msg != "") {
                snack(r.msg)
            }
        }
    }

    private fun snack(message: String, action: String? = null, run: (suspend () -> Unit)? = null) {
        _snacks.tryEmit(Snack(message, action, run))
    }

    // A page's own word, in line with the engine's snacks so the two never overlap.
    fun say(message: String) = snack(message)

    fun offer(pid: String, said: String, undo: List<JsonObject>) = snack(said, "Undo") { replay(pid, undo) }

    // The app came to the front or left it: the front polls and keeps the live stream open.
    suspend fun foreground(on: Boolean) {
        wanted = on
        awaitBoot()
        val front = withContext(lane) {
            foreground = wanted
            if (foreground) reconnectIn = 0
            listen(foreground)
            if (!foreground) {
                if (!waiting) {
                    timer?.cancel()
                    timer = null
                } else {
                    background()
                }
            }
            foreground
        }
        if (front) sync()
    }

    // The network came back.
    suspend fun online() {
        awaitBoot()
        val front = withContext(lane) {
            if (foreground) {
                reconnectIn = 0
                listen(true)
            }
            foreground
        }
        if (front) sync()
    }

    private fun listen(on: Boolean) {
        stream?.cancel()
        stream = null
        val gen = ++streamGen
        val s = session
        if (!on || s == null || s.expired) return
        stream = api(s).listen(
            changed = { scope.launch(lane) { if (gen == streamGen) schedule(delays.sync) } },
            closed = {
                scope.launch {
                    val wait = withContext(lane) {
                        if (gen != streamGen) return@withContext -1L
                        reconnectIn = minOf(delays.maxReconnect, if (reconnectIn == 0L) delays.reconnect else reconnectIn * 2)
                        reconnectIn
                    }
                    if (wait < 0) return@launch
                    delay(wait)
                    withContext(lane) { if (gen == streamGen && foreground) listen(true) }
                }
            },
            opened = { scope.launch(lane) { if (gen == streamGen) reconnectIn = 0 } },
        )
    }

    suspend fun pair(link: String): String? {
        val p = parsePairing(link) ?: return "Paste the whole pairing link, https://…/pair/…"
        return try {
            val token = withContext(io) { api(Session(p.server, "")).pair(p.code, deviceName) }
            signIn(Session(p.server, token))
            null
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            e.message ?: "Can't pair"
        }
    }

    // Whether that server takes a passphrase: false for one that doesn't, or doesn't answer.
    suspend fun offersPassphrase(server: String): Boolean = try {
        withContext(io) { api(Session(server, "")).hello().hasPassphrase }
    } catch (e: CancellationException) {
        throw e
    } catch (_: Exception) {
        false
    }

    suspend fun login(server: String, passphrase: String): String? = try {
        val token = withContext(io) { api(Session(server, "")).login(passphrase, deviceName) }
        signIn(Session(server, token))
        null
    } catch (e: CancellationException) {
        throw e
    } catch (e: Exception) {
        e.message ?: "Can't sign in"
    }

    // The device's own calls: a token the server stopped taking ends the session as a sync would.
    private suspend fun <T> asDevice(call: suspend Api.() -> T): T {
        val s = session ?: throw ServerError(401, "Sign in again")
        try {
            return withContext(io) { api(s).call() }
        } catch (e: ServerError) {
            if (e.status == 401) withContext(lane) { if (session == s) expire() }
            throw e
        }
    }

    suspend fun devices(): Devices = asDevice { devices() }

    suspend fun pairDevice(passphrase: String): PairCode = asDevice { pairDevice(passphrase) }

    // Signs that device out, with the ones it paired: this phone too when it is one of them.
    suspend fun revoke(id: String) {
        if (asDevice { revoke(id) }) signOut()
    }

    suspend fun signIn(next: Session) {
        // Published, the session closes the screen calling this: the first sync can't be its to cancel.
        val first = withContext(lane) {
            val previous = session
            if (previous != null && previous.server != next.server) wipe()
            store.saveSession(next)
            backoff = 0
            failures = 0
            failingSince = 0
            publish { copy(session = next, trouble = null) }
            if (foreground) {
                reconnectIn = 0
                listen(true)
            }
            scope.launch { sync() }
        }
        first.join()
    }

    private fun expire() {
        listen(false)
        val s = session ?: return
        val next = s.copy(expired = true)
        store.saveSession(next)
        timer?.cancel()
        publish { copy(session = next, trouble = Trouble.Expired) }
    }

    suspend fun signOut() {
        val s = withContext(lane) {
            listen(false)
            session
        }
        if (s != null && !s.expired) {
            try {
                withContext(io) { api(s).logout() }
            } catch (_: Exception) {
                // Signed out on the phone either way.
            }
        }
        withContext(lane) {
            wipe()
            store.saveSession(null)
            timer?.cancel()
            publish { copy(session = null, trouble = null, lastSync = 0) }
        }
    }

    private fun wipe() {
        store.wipe()
        for (id in opened) core.close(id)
        opened.clear()
        queue = emptyList()
        unsent = emptyList()
        viewEdits = emptyMap()
        publish { copy(projects = emptyList(), pending = 0, uploads = 0, prefs = Prefs(), views = emptyMap(), viewsWaiting = 0, lastSync = 0) }
    }

    suspend fun setCurrent(pid: String) = withContext(lane) {
        val prefs = _state.value.prefs.copy(current = pid, workspace = _state.value.project(pid)?.let(::groupKey) ?: _state.value.prefs.workspace)
        publish { copy(prefs = prefs) }
        store.savePrefs(prefs)
    }

    suspend fun followWorkspace() = withContext(lane) {
        val state = _state.value
        val key = state.project(state.prefs.current)?.let(::groupKey) ?: return@withContext
        if (key == state.prefs.workspace) return@withContext
        val prefs = state.prefs.copy(workspace = key)
        publish { copy(prefs = prefs) }
        store.savePrefs(prefs)
    }

    suspend fun setWorkspace(key: String) = withContext(lane) {
        val state = _state.value
        val stay = state.project(state.prefs.current)?.takeIf { groupKey(it) == key }
        val pid = stay?.id ?: tabsOf(state.projects, key).firstOrNull()?.id ?: state.prefs.current
        val prefs = state.prefs.copy(current = pid, workspace = key)
        publish { copy(prefs = prefs) }
        store.savePrefs(prefs)
    }

    suspend fun setOverview(pid: String, on: Boolean) = withContext(lane) {
        val held = _state.value.prefs.overview
        if ((pid in held) == on) return@withContext
        val prefs = _state.value.prefs.copy(overview = if (on) held + pid else held - pid)
        publish { copy(prefs = prefs) }
        store.savePrefs(prefs)
    }

    suspend fun setFilter(pid: String, filter: Filter) = withContext(lane) {
        changeView(pid, ViewEdit(filter = filter))
    }

    suspend fun setFolded(pid: String, id: String, folded: Boolean) = withContext(lane) {
        val folds = _state.value.views[pid]?.folds.orEmpty()
        if ((id in folds) != folded) changeView(pid, ViewEdit(folds = if (folded) folds + id else folds - id))
    }

    private fun changeView(pid: String, edit: ViewEdit) {
        viewEdits = viewEdits + (pid to (viewEdits[pid]?.then(edit) ?: edit))
        val views = _state.value.views + (pid to edit.onto(_state.value.views[pid] ?: View()))
        publish { copy(views = views, viewsWaiting = viewEdits.size) }
        store.saveViews(Views(views, viewEdits))
        schedule(delays.sync)
        if (!foreground) background()
    }
}

private fun JsonObject.with(key: String, value: String): JsonObject = JsonObject(this + (key to JsonPrimitive(value)))

