package io.github.ilyasturki.ordo.compose.sync

import io.github.ilyasturki.ordo.compose.data.Prefs
import io.github.ilyasturki.ordo.compose.data.Store
import io.github.ilyasturki.ordo.compose.data.StoredProject
import io.github.ilyasturki.ordo.compose.model.Filter
import io.github.ilyasturki.ordo.compose.model.Ops
import io.github.ilyasturki.ordo.compose.model.View
import io.github.ilyasturki.ordo.compose.model.Project
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.async
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import kotlinx.serialization.json.jsonPrimitive
import okhttp3.Interceptor
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Protocol
import okhttp3.Response
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import java.io.File
import java.nio.file.Files
import java.util.Collections
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

private const val PID = "0rd0-web-fixture"
private const val EXPORT = "aaaaaaaa-0000-4000-8000-000000000005"
private const val RECURRING = "aaaaaaaa-0000-4000-8000-000000000007"
private const val DOCUMENTATION = "cccccccc-0000-4000-8000-000000000019"
private const val FEATURE = "cccccccc-0000-4000-8000-000000000008"
private const val WEB_UI = "aaaaaaaa-0000-4000-8000-000000000001"
private const val LATER = "bbbbbbbb-0000-4000-8000-000000000006"
private const val FIX = "cccccccc-0000-4000-8000-000000000012"
private const val CURSOR = "aaaaaaaa-0000-4000-8000-000000000009"
private const val WRAPPED = "aaaaaaaa-0000-4000-8000-000000000010"

// Holds the next /api/sync request until released, so a test can edit while a round is out.
class Gate : Interceptor {
    @Volatile
    var armed = false
    val entered = CountDownLatch(1)
    val release = CountDownLatch(1)

    override fun intercept(chain: Interceptor.Chain): Response {
        if (armed && chain.request().url.encodedPath == "/api/sync") {
            armed = false
            entered.countDown()
            release.await(20, TimeUnit.SECONDS)
        }
        return chain.proceed(chain.request())
    }
}

class SyncEngineTest {
    private lateinit var server: Server
    private lateinit var dir: File
    private val cores = mutableListOf<PipeCore>()
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    private val quiet = Delays(
        sync = 600_000,
        poll = 600_000,
        firstBackoff = 600_000,
        maxBackoff = 600_000,
        reconnect = 600_000,
    )

    @Before
    fun setUp() {
        server = Server()
        dir = Files.createTempDirectory("ordo-phone").toFile()
    }

    @After
    fun tearDown() {
        scope.cancel()
        cores.forEach(PipeCore::close)
        server.close()
        dir.deleteRecursively()
    }

    private fun engine(
        http: OkHttpClient = Api.client,
        clock: () -> Long = System::currentTimeMillis,
        delays: Delays = quiet,
        store: Store = Store(dir),
    ): SyncEngine {
        val core = PipeCore().also(cores::add)
        return SyncEngine(store, { core }, scope, "test phone", delays, clock, { Api(it.server, it.token, http) })
    }

    private fun <T> test(block: suspend CoroutineScope.() -> T): T = runBlocking { withTimeout(60_000) { block() } }

    private suspend fun paired(e: SyncEngine): SyncEngine {
        e.boot()
        assertNull(e.pair(server.pairLink()))
        return e
    }

    private fun SyncEngine.task(id: String) = state.value.project(PID)!!.project.find(id)!!.second

    private fun serverTask(id: String) = Project.parse(server.project(PID)).find(id)!!.second

    @Test
    fun pairingAdoptsTheServerProjects() = test {
        val e = paired(engine())
        val s = e.state.value
        assertTrue(s.signedIn)
        assertEquals(listOf("Ordo"), s.projects.map { it.name })
        assertTrue(s.projects[0].stamp.isNotEmpty())
        assertNotNull(Store(dir).session())
    }

    @Test
    fun aSignInWhoseScreenClosesStillSyncs() = test {
        val e = engine()
        e.boot()
        val link = server.pairLink()
        val pairing = launch(Dispatchers.Default) { e.pair(link) }
        e.state.first { it.session != null }
        pairing.cancel()
        withTimeout(10_000) { e.state.first { it.projects.isNotEmpty() } }
        assertEquals(listOf("Ordo"), e.state.value.projects.map { it.name })
    }

    @Test
    fun anEditReachesTheServerFile() = test {
        val e = paired(engine())
        assertTrue(e.edit(PID, Ops.cycle(EXPORT)).applied)
        assertEquals("in_progress", e.task(EXPORT).status)
        assertEquals(1, e.state.value.pending)
        assertEquals(Round.OK, e.sync())
        assertEquals(0, e.state.value.pending)
        assertEquals("in_progress", serverTask(EXPORT).status)
    }

    @Test
    fun aPinReachesTheServerFirstAmongItsSiblings() = test {
        val e = paired(engine())
        val a = e.edit(PID, Ops.pin(DOCUMENTATION, true))
        assertTrue(a.applied)
        assertEquals("Pinned", a.msg)
        assertEquals(DOCUMENTATION, e.state.value.project(PID)!!.project.categories.first().id)
        assertEquals(Round.OK, e.sync())
        val first = Project.parse(server.project(PID)).categories.first()
        assertEquals(DOCUMENTATION, first.id)
        assertTrue(first.pinned)
    }

    @Test
    fun theNextVersionReachesTheServerWhereTheCoreLandedIt() = test {
        val e = paired(engine())
        assertTrue(e.edit(PID, Ops.categoryRename(FEATURE, "v1.2.0"), quiet = true).applied)
        assertTrue(e.edit(PID, Ops.categoryRename(FIX, "v1.1.0"), quiet = true).applied)
        val a = e.edit(PID, Ops.versionNext(FEATURE))
        assertTrue(a.applied)
        assertEquals("Added “v1.3.0”", a.msg)
        val names = { p: Project -> p.categories.map { it.name } }
        val held = names(e.state.value.project(PID)!!.project)
        assertEquals("v1.3.0", held.first())
        assertEquals(Round.OK, e.sync())
        assertEquals(held, names(Project.parse(server.project(PID))))
    }

    @Test
    fun aTakenCategoryNameAnswersTheNamesThatFreeIt() = test {
        val e = paired(engine())
        val a = e.edit(PID, Ops.categoryAdd("feature"), quiet = true)
        assertEquals("refused", a.status)
        assertEquals(FEATURE, a.clash!!.taken)
        assertEquals("feature (2)", a.clash!!.mine)
        assertEquals("Feature (2)", a.clash!!.other)
        assertEquals(null, a.clash!!.up)
        assertEquals(0, e.state.value.pending)
    }

    @Test
    fun aTakenNameEndingInANumberAnswersTheNextFreeOnes() = test {
        val e = paired(engine())
        assertTrue(e.edit(PID, Ops.categoryAdd("Sprint 3"), quiet = true).applied)
        val a = e.edit(PID, Ops.categoryAdd("Sprint 3"), quiet = true)
        assertEquals("Sprint 4", a.clash!!.up)
        assertEquals("Sprint 2", a.clash!!.down)
    }

    @Test
    fun aNoteReachesTheServerAsANote() = test {
        val e = paired(engine())
        val a = e.edit(PID, Ops.note(FEATURE, EXPORT, "Ask Sam first"))
        assertTrue(a.applied)
        assertTrue(e.task(a.row).note)
        assertEquals(Round.OK, e.sync())
        val note = serverTask(a.row)
        assertTrue(note.note)
        assertEquals("Ask Sam first", note.title)
        assertEquals("", note.status)
    }

    @Test
    fun aTagOnANoteReachesTheServer() = test {
        val e = paired(engine())
        val a = e.edit(PID, Ops.note(FEATURE, EXPORT, "Ask Sam first"))
        assertTrue(e.edit(PID, Ops.tag(a.row, "cyan")).applied)
        assertEquals("cyan", e.task(a.row).tagColor)
        assertEquals(Round.OK, e.sync())
        assertEquals("cyan", serverTask(a.row).tagColor)
    }

    @Test
    fun anEditMadeDuringARoundLandsOnTheServerCopy() = test {
        val gate = Gate()
        val e = paired(engine(Api.client.newBuilder().addInterceptor(gate).build()))
        server.ordo("task", "edit", EXPORT, "-p", PID, "--priority", "high")
        gate.armed = true
        val round = async(Dispatchers.IO) { e.sync() }
        assertTrue(gate.entered.await(20, TimeUnit.SECONDS))
        e.edit(PID, Ops.title(RECURRING, "Recurring tasks, weekly", "Recurring tasks"))
        gate.release.countDown()
        assertEquals(Round.OK, round.await())
        assertEquals("high", e.task(EXPORT).priority)
        assertEquals("Recurring tasks, weekly", e.task(RECURRING).title)
        assertEquals(1, e.state.value.pending)
        assertEquals(Round.OK, e.sync())
        assertEquals("Recurring tasks, weekly", serverTask(RECURRING).title)
    }

    @Test
    fun aProjectDeletedOnTheServerGoesAndOneCreatedSinceStays() = test {
        val gate = Gate()
        val e = paired(engine(Api.client.newBuilder().addInterceptor(gate).build()))
        server.ordo("project", "delete", PID, "-f")
        gate.armed = true
        val round = async(Dispatchers.IO) { e.sync() }
        assertTrue(gate.entered.await(20, TimeUnit.SECONDS))
        val phone = e.createProject("Phone")!!
        gate.release.countDown()
        assertEquals(Round.OK, round.await())
        assertEquals(listOf("Phone"), e.state.value.projects.map { it.name })
        assertEquals(Round.OK, e.sync())
        assertTrue(server.ordo("projects").contains("Phone"))
        assertEquals(phone, e.state.value.projects.single().id)
    }

    @Test
    fun anExpiredSessionKeepsTheCopyAndTheQueue() = test {
        val e = paired(engine())
        server.revoke("test phone")
        e.edit(PID, Ops.cycle(EXPORT))
        assertEquals(Round.STOP, e.sync())
        val s = e.state.value
        assertEquals(Trouble.Expired, s.trouble)
        assertTrue(s.session!!.expired)
        assertEquals(1, s.pending)
        assertEquals("in_progress", e.task(EXPORT).status)
        assertNull(e.pair(server.pairLink()))
        assertEquals(0, e.state.value.pending)
        assertEquals("in_progress", serverTask(EXPORT).status)
    }

    @Test
    fun aProtocolMismatchStopsWithTheServersWords() = test {
        val refuse = Interceptor { chain ->
            if (chain.request().url.encodedPath != "/api/sync") return@Interceptor chain.proceed(chain.request())
            Response.Builder()
                .request(chain.request())
                .protocol(Protocol.HTTP_1_1)
                .code(409)
                .message("Conflict")
                .body("""{"error":"Update the app","protocol":3}""".toResponseBody("application/json".toMediaType()))
                .build()
        }
        val e = paired(engine(Api.client.newBuilder().addInterceptor(refuse).build()))
        assertEquals(Trouble.Outdated("Update the app"), e.state.value.trouble)
        assertEquals(Round.STOP, e.sync())
    }

    @Test
    fun aConflictOffersToKeepMine() = test {
        val e = paired(engine())
        val snacks = Collections.synchronizedList(mutableListOf<Snack>())
        val collecting = launch { e.snacks.collect { snacks += it } }
        e.edit(PID, Ops.title(RECURRING, "Mine", "Recurring tasks"), quiet = true)
        server.ordo("task", "edit", RECURRING, "-p", PID, "--title", "Theirs")
        assertEquals(Round.OK, e.sync())
        assertEquals("Theirs", e.task(RECURRING).title)
        val keep = withTimeout(5_000) {
            while (snacks.none { it.action == "Keep mine" }) kotlinx.coroutines.delay(20)
            snacks.first { it.action == "Keep mine" }
        }
        keep.run!!()
        assertEquals("Mine", e.task(RECURRING).title)
        assertEquals(Round.OK, e.sync())
        assertEquals("Mine", serverTask(RECURRING).title)
        collecting.cancel()
    }

    @Test
    fun theQueueSurvivesARestart() = test {
        paired(engine()).also {
            server.stop()
            it.edit(PID, Ops.cycle(EXPORT))
            assertEquals(Round.RETRY, it.sync())
        }
        val again = engine()
        again.boot()
        assertEquals(1, again.state.value.pending)
        assertEquals("in_progress", again.task(EXPORT).status)
        server.start()
        assertEquals(Round.OK, again.sync())
        assertEquals("in_progress", serverTask(EXPORT).status)
    }

    @Test
    fun aCategoryAddQueuedByAnOlderAppReplaysAsATopLevelNote() = test {
        val e = paired(engine())
        server.stop()
        assertTrue(e.edit(PID, Ops.categoryAdd("TEST Old"), quiet = true).applied)
        assertEquals("category.add", Store(dir).queue().single().op["action"]?.jsonPrimitive?.content)
        val again = engine()
        again.boot()
        server.start()
        assertEquals(Round.OK, again.sync())
        assertEquals(0, again.state.value.pending)
        for (p in listOf(again.state.value.project(PID)!!.project, Project.parse(server.project(PID)))) {
            val note = p.categories.last()
            assertEquals("TEST Old", note.name)
            assertTrue(p.tops.last().note)
            assertEquals(note.id, p.tops.last().id)
        }
    }

    @Test
    fun troubleWaitsForRepeatedFailuresWithEditsWaiting() = test {
        val e = paired(engine())
        server.stop()
        assertEquals(Round.RETRY, e.sync())
        assertEquals(Round.RETRY, e.sync())
        assertEquals(Round.RETRY, e.sync())
        assertNull("nothing waits: no trouble", e.state.value.trouble)
        e.edit(PID, Ops.cycle(EXPORT))
        assertEquals(Round.RETRY, e.sync())
        val t = e.state.value.trouble as Trouble.Failing
        assertTrue(t.offline)
        server.start()
        assertEquals(Round.OK, e.sync())
        assertNull(e.state.value.trouble)
    }

    @Test
    fun troubleShowsAfterTheGraceEvenOnTheFirstFailures() = test {
        var now = 1_000_000L
        val e = paired(engine(clock = { now }))
        server.stop()
        e.edit(PID, Ops.cycle(EXPORT))
        assertEquals(Round.RETRY, e.sync())
        assertNull(e.state.value.trouble)
        now += quiet.graceBeforeTrouble
        assertEquals(Round.RETRY, e.sync())
        assertTrue(e.state.value.trouble is Trouble.Failing)
    }

    @Test
    fun aFailureRetriesByItselfOnlyInSight() = test {
        val rounds = java.util.concurrent.atomic.AtomicInteger()
        val count = Interceptor { chain ->
            if (chain.request().url.encodedPath == "/api/sync") rounds.incrementAndGet()
            chain.proceed(chain.request())
        }
        val e = paired(engine(Api.client.newBuilder().addInterceptor(count).build(), delays = quiet.copy(firstBackoff = 50, maxBackoff = 50)))
        server.stop()
        val before = rounds.get()
        assertEquals(Round.RETRY, e.sync())
        Thread.sleep(600)
        assertEquals("out of sight, WorkManager retries", before + 1, rounds.get())
        e.foreground(true)
        Thread.sleep(600)
        assertTrue("in sight, the backoff retries", rounds.get() > before + 3)
    }

    @Test
    fun whatWaitsOutOfSightGoesToWorkManager() = test {
        val asked = java.util.concurrent.atomic.AtomicInteger()
        val core = PipeCore().also(cores::add)
        val e = paired(SyncEngine(Store(dir), { core }, scope, "test phone", quiet, background = { asked.incrementAndGet() }))
        e.foreground(true)
        e.edit(PID, Ops.cycle(EXPORT))
        assertEquals("in sight, the app's own timer syncs it", 0, asked.get())
        e.foreground(false)
        assertEquals("leaving with an edit waiting", 1, asked.get())
        server.stop()
        assertEquals(Round.RETRY, e.sync())
        assertEquals("a failed round out of sight", 2, asked.get())
        e.edit(PID, Ops.cycle(RECURRING))
        assertEquals("an edit out of sight", 3, asked.get())
        server.start()
        assertEquals(Round.OK, e.sync())
        e.foreground(false)
        assertEquals("nothing waits, nothing to hand over", 3, asked.get())
    }

    @Test
    fun undoPutsBackWhatAnEditChanged() = test {
        val e = paired(engine())
        val snacks = Collections.synchronizedList(mutableListOf<Snack>())
        val collecting = launch { e.snacks.collect { snacks += it } }
        e.edit(PID, Ops.delete(EXPORT))
        assertNull(e.state.value.project(PID)!!.project.find(EXPORT))
        val undo = withTimeout(5_000) {
            while (snacks.none { it.action == "Undo" }) kotlinx.coroutines.delay(20)
            snacks.first { it.action == "Undo" }
        }
        undo.run!!()
        assertEquals("Export a project as Markdown", e.task(EXPORT).title)
        assertEquals(Round.OK, e.sync())
        assertEquals("Export a project as Markdown", serverTask(EXPORT).title)
        collecting.cancel()
    }

    @Test
    fun aTaskTurnedIntoANoteReachesTheServerAndUndoBringsItBack() = test {
        val e = paired(engine())
        val snacks = Collections.synchronizedList(mutableListOf<Snack>())
        val collecting = launch { e.snacks.collect { snacks += it } }
        assertTrue(e.edit(PID, Ops.kind(RECURRING, note = true)).applied)
        assertTrue(e.task(RECURRING).note)
        assertEquals(Round.OK, e.sync())
        val note = serverTask(RECURRING)
        assertTrue(note.note)
        assertEquals("", note.priority)
        val undo = withTimeout(5_000) {
            while (snacks.none { it.action == "Undo" }) kotlinx.coroutines.delay(20)
            snacks.first { it.action == "Undo" }
        }
        undo.run!!()
        assertFalse(e.task(RECURRING).note)
        assertEquals("trivial", e.task(RECURRING).priority)
        assertEquals(Round.OK, e.sync())
        assertEquals("todo", serverTask(RECURRING).status)
        assertEquals("trivial", serverTask(RECURRING).priority)
        collecting.cancel()
    }

    @Test
    fun undoBringsADeletedCategoryBackOnTheServerToo() = test {
        val e = paired(engine())
        val names = { p: Project -> p.categories.map { it.name } }
        val before = names(e.state.value.project(PID)!!.project)
        val snacks = Collections.synchronizedList(mutableListOf<Snack>())
        val collecting = launch { e.snacks.collect { snacks += it } }
        e.edit(PID, Ops.categoryDelete(DOCUMENTATION))
        assertEquals(Round.OK, e.sync())
        assertEquals(before - "Documentation", names(Project.parse(server.project(PID))))
        val undo = withTimeout(5_000) {
            while (snacks.none { it.action == "Undo" }) kotlinx.coroutines.delay(20)
            snacks.first { it.action == "Undo" }
        }
        undo.run!!()
        assertEquals(before, names(e.state.value.project(PID)!!.project))
        assertEquals(Round.OK, e.sync())
        val back = Project.parse(server.project(PID))
        assertEquals(before, names(back))
        val rows = back.categories.first { it.name == "Documentation" }.tasks
        assertEquals(6, rows.size)
        assertEquals("the rows under its note come back under it", rows.first { it.title == "API" }.id, rows.first { it.title == "List the endpoints" }.parentId)
        collecting.cancel()
    }

    @Test
    fun aDraggedCategoryReachesTheServerAndUndoPutsItBack() = test {
        val e = paired(engine())
        val names = { p: Project -> p.categories.map { it.name } }
        val before = names(e.state.value.project(PID)!!.project)
        val snacks = Collections.synchronizedList(mutableListOf<Snack>())
        val collecting = launch { e.snacks.collect { snacks += it } }
        assertTrue(e.edit(PID, Ops.topPlace(DOCUMENTATION, FEATURE)).applied)
        val moved = listOf("Documentation", "Feature", "Fix", "Ergonomy", "Research")
        assertEquals(moved, names(e.state.value.project(PID)!!.project))
        assertEquals(Round.OK, e.sync())
        assertEquals(moved, names(Project.parse(server.project(PID))))
        val undo = withTimeout(5_000) {
            while (snacks.none { it.action == "Undo" }) kotlinx.coroutines.delay(20)
            snacks.first { it.action == "Undo" }
        }
        assertEquals("Moved", undo.message)
        undo.run!!()
        assertEquals(before, names(e.state.value.project(PID)!!.project))
        assertEquals(Round.OK, e.sync())
        assertEquals(before, names(Project.parse(server.project(PID))))
        collecting.cancel()
    }

    @Test
    fun aDraggedCategoryLandsOnAFileChangedSince() = test {
        val e = paired(engine())
        val names = { p: Project -> p.categories.map { it.name } }
        assertTrue(e.edit(PID, Ops.topPlace(DOCUMENTATION, FEATURE)).applied)
        server.ordo("category", "delete", FEATURE, "-p", PID, "--force")
        assertEquals(Round.OK, e.sync())
        val landed = listOf("Fix", "Ergonomy", "Research", "Documentation")
        assertEquals(landed, names(Project.parse(server.project(PID))))
        assertEquals(landed, names(e.state.value.project(PID)!!.project))
        assertEquals(0, e.state.value.pending)
    }

    @Test
    fun aCopyCachedWithASubCategoryBootsWithItAsANote() = test {
        val old = """{"schema":2,"id":"old-copy","name":"Old","categories":[""" +
            """{"id":"c1","name":"Docs","tasks":[{"id":"t1","title":"Guide","status":"todo"}]},""" +
            """{"id":"c2","name":"API","parent_id":"c1","tasks":[{"id":"t2","title":"Endpoints","status":"todo"}]}]}"""
        Store(dir).saveProject(StoredProject("old-copy", "Old", ""), old)
        val e = engine()
        e.boot()
        val p = e.state.value.project("old-copy")!!.project
        assertEquals(listOf("Docs"), p.categories.map { it.name })
        assertEquals(listOf("t1" to "", "c2" to "", "t2" to "c2"), p.categories[0].tasks.map { it.id to it.parentId })
        assertTrue(p.find("c2")!!.second.note)
        assertTrue(e.edit("old-copy", Ops.add("c1", "Errors", parent = "c2"), quiet = true).applied)
        assertEquals("c2", e.state.value.project("old-copy")!!.project.categories[0].tasks.last().parentId)
    }

    private fun SyncEngine.rows(cat: String) = state.value.project(PID)!!.project.category(cat)!!.tasks.filter { it.parentId == "" }.map { it.id }

    private fun serverRows(cat: String) = Project.parse(server.project(PID)).category(cat)!!.tasks.filter { it.parentId == "" }.map { it.id }

    private val recurringFirst = listOf(RECURRING, WEB_UI, EXPORT, LATER)

    @Test
    fun aDraggedTaskReachesTheServer() = test {
        val e = paired(engine())
        assertTrue(e.edit(PID, Ops.place(RECURRING, FEATURE, WEB_UI), quiet = true).applied)
        assertEquals(recurringFirst, e.rows(FEATURE))
        assertEquals(Round.OK, e.sync())
        assertEquals(recurringFirst, serverRows(FEATURE))
        assertEquals(recurringFirst, e.rows(FEATURE))
        assertEquals(0, e.state.value.pending)
    }

    @Test
    fun aTaskDraggedDuringARoundStaysWhereItWasDropped() = test {
        val gate = Gate()
        val e = paired(engine(Api.client.newBuilder().addInterceptor(gate).build()))
        server.ordo("task", "edit", EXPORT, "-p", PID, "--priority", "high")
        gate.armed = true
        val round = async(Dispatchers.IO) { e.sync() }
        assertTrue(gate.entered.await(20, TimeUnit.SECONDS))
        assertTrue(e.edit(PID, Ops.place(RECURRING, FEATURE, WEB_UI), quiet = true).applied)
        gate.release.countDown()
        assertEquals(Round.OK, round.await())
        assertEquals("the round's answer doesn't put it back", recurringFirst, e.rows(FEATURE))
        assertEquals("high", e.task(EXPORT).priority)
        assertEquals(1, e.state.value.pending)
        assertEquals(Round.OK, e.sync())
        assertEquals(recurringFirst, serverRows(FEATURE))
        assertEquals(recurringFirst, e.rows(FEATURE))
    }

    @Test
    fun aTaskDraggedOnAFileChangedSinceLandsWithoutGoingBack() = test {
        val e = paired(engine())
        val snacks = Collections.synchronizedList(mutableListOf<Snack>())
        val collecting = launch { e.snacks.collect { snacks += it } }
        assertTrue(e.edit(PID, Ops.place(EXPORT, FIX, CURSOR), quiet = true).applied)
        server.ordo("task", "add", "Added elsewhere", "-C", FIX, "-p", PID)
        assertEquals(Round.OK, e.sync())
        val fix = serverRows(FIX)
        assertEquals("right above its before, rows added beside it", fix.indexOf(CURSOR) - 1, fix.indexOf(EXPORT))
        assertEquals(fix, e.rows(FIX))
        assertEquals(listOf(WEB_UI, LATER, RECURRING), e.rows(FEATURE))

        assertTrue(e.edit(PID, Ops.place(RECURRING, FIX, WRAPPED), quiet = true).applied)
        server.ordo("task", "delete", WRAPPED, "-p", PID, "-f")
        assertEquals(Round.OK, e.sync())
        assertEquals("its before gone: last", RECURRING, serverRows(FIX).last())
        assertEquals(serverRows(FIX), e.rows(FIX))
        assertEquals(listOf(WEB_UI, LATER), e.rows(FEATURE))
        assertEquals(0, e.state.value.pending)
        assertEquals(emptyList<String>(), snacks.map { it.message })
        collecting.cancel()
    }

    @Test
    fun aDropSentAgainAfterALostAnswerLandsOnce() = test {
        val lose = object : Interceptor {
            @Volatile
            var armed = false

            override fun intercept(chain: Interceptor.Chain): Response {
                val answer = chain.proceed(chain.request())
                if (!armed || chain.request().url.encodedPath != "/api/sync") return answer
                armed = false
                answer.close()
                throw java.io.IOException("the answer got lost")
            }
        }
        val e = paired(engine(Api.client.newBuilder().addInterceptor(lose).build()))
        val snacks = Collections.synchronizedList(mutableListOf<Snack>())
        val collecting = launch { e.snacks.collect { snacks += it } }
        assertTrue(e.edit(PID, Ops.place(RECURRING, FEATURE, WEB_UI), quiet = true).applied)
        lose.armed = true
        assertEquals(Round.RETRY, e.sync())
        assertEquals("the server took it", recurringFirst, serverRows(FEATURE))
        assertEquals(1, e.state.value.pending)
        assertEquals(Round.OK, e.sync())
        assertEquals(recurringFirst, serverRows(FEATURE))
        assertEquals(recurringFirst, e.rows(FEATURE))
        assertEquals(0, e.state.value.pending)
        assertEquals(emptyList<String>(), snacks.map { it.message })
        collecting.cancel()
    }

    @Test
    fun aDropIntoACategoryDeletedElsewhereSaysSoAndGoesBack() = test {
        val e = paired(engine())
        val snacks = Collections.synchronizedList(mutableListOf<Snack>())
        val collecting = launch { e.snacks.collect { snacks += it } }
        assertTrue(e.edit(PID, Ops.place(EXPORT, FIX, CURSOR), quiet = true).applied)
        server.ordo("category", "delete", FIX, "-p", PID, "--force")
        assertEquals(Round.OK, e.sync())
        assertEquals(listOf(WEB_UI, EXPORT, LATER, RECURRING), e.rows(FEATURE))
        assertNull(e.state.value.project(PID)!!.project.category(FIX))
        assertEquals(0, e.state.value.pending)
        withTimeout(5_000) { while (snacks.none { it.message == "That top-level note is gone" }) kotlinx.coroutines.delay(20) }
        collecting.cancel()
    }

    @Test
    fun signingOutWipesThePhoneCopy() = test {
        val e = paired(engine())
        e.edit(PID, Ops.cycle(EXPORT))
        e.signOut()
        val s = e.state.value
        assertNull(s.session)
        assertTrue(s.projects.isEmpty())
        assertEquals(0, s.pending)
        assertNull(Store(dir).session())
        assertTrue(Store(dir).projects().isEmpty())
        assertTrue(server.ordo("serve", "devices").lines().none { it.contains("test phone") })
    }

    @Test
    fun theLastSyncSurvivesARestartAndGoesWithTheSignOut() = test {
        val e = paired(engine(clock = { 1_000_000L }))
        assertEquals(1_000_000L, e.state.value.lastSync)
        // Held: the restarted engine's own boot round would put its time over the stored one.
        val gate = Gate().apply { armed = true }
        val restarted = engine(Api.client.newBuilder().addInterceptor(gate).build(), clock = { 2_000_000L })
        restarted.boot()
        assertTrue(gate.entered.await(20, TimeUnit.SECONDS))
        assertEquals(1_000_000L, restarted.state.value.lastSync)
        gate.release.countDown()
        withTimeout(10_000) { restarted.state.first { it.lastSync == 2_000_000L } }
        e.signOut()
        assertEquals(0L, e.state.value.lastSync)
        val after = engine()
        after.boot()
        assertEquals(0L, after.state.value.lastSync)
    }

    @Test
    fun aBrokenLinkSaysWhatToPaste() = test {
        val e = engine()
        e.boot()
        assertEquals("Paste the whole pairing link, https://…/pair/…", e.pair("ABCD"))
        assertTrue(e.pair("${server.url}/pair/NOTACODE")!!.isNotEmpty())
        assertNull(e.state.value.session)
    }

    private fun SyncEngine.view(pid: String = PID) = state.value.views[pid] ?: View()

    // Boot's own round and the test's may run either way round: what a round finds to send goes out with the next.
    private suspend fun settle(e: SyncEngine) {
        repeat(3) { assertEquals(Round.OK, e.sync()) }
    }

    private fun anotherPhone(): SyncEngine {
        val core = PipeCore().also(cores::add)
        return SyncEngine(Store(Files.createTempDirectory("ordo-phone-2").toFile()), { core }, scope, "other phone", quiet)
    }

    @Test
    fun aFilterAndAFoldReachTheFileAndAnotherPhone() = test {
        val e = paired(engine())
        val before = e.state.value.project(PID)!!.stamp
        e.setFilter(PID, Filter(statuses = setOf("todo"), priorities = setOf(""), tags = setOf("", "green")))
        e.setFolded(PID, DOCUMENTATION, true)
        e.setFolded(PID, EXPORT, true)
        assertEquals(1, e.state.value.viewsWaiting)
        assertEquals(Round.OK, e.sync())
        assertEquals(0, e.state.value.viewsWaiting)

        val file = server.view(PID)!!
        val onDisk = kotlinx.serialization.json.Json.parseToJsonElement(file).toString()
        assertTrue(onDisk, onDisk.contains("\"priorities\":[\"none\"]"))
        assertTrue(onDisk, onDisk.contains("\"tags\":[\"green\",\"none\"]"))
        assertTrue(onDisk, onDisk.contains(DOCUMENTATION) && onDisk.contains(EXPORT))
        assertEquals("a view change restamps nothing", before, e.state.value.project(PID)!!.stamp)

        val other = anotherPhone()
        other.boot()
        assertNull(other.pair(server.pairLink()))
        assertEquals(setOf(DOCUMENTATION, EXPORT), other.view().folds)
        assertEquals(setOf(""), other.view().filter.priorities)
        assertEquals(setOf("", "green"), other.view().filter.tags)
        assertEquals(setOf("todo"), other.view().filter.statuses)
    }

    @Test
    fun aViewWrittenBesideTheProjectReachesThePhone() = test {
        val e = paired(engine())
        server.writeView(PID, """{"folds":["$DOCUMENTATION"],"filter":{"priorities":["none","high"],"tags":["none"]}}""")
        assertEquals(Round.OK, e.sync())
        assertEquals(setOf(DOCUMENTATION), e.view().folds)
        assertEquals(setOf("", "high"), e.view().filter.priorities)
        assertEquals(setOf(""), e.view().filter.tags)
        assertEquals(0, e.state.value.viewsWaiting)

        server.writeView(PID, "{}")
        assertEquals(Round.OK, e.sync())
        assertTrue(e.view().empty)
    }

    @Test
    fun aFilterTurnedOffTravelsBothWaysWithItsValues() = test {
        val e = paired(engine())
        server.writeView(PID, """{"filter":{"off":true,"statuses":["todo"]}}""")
        assertEquals(Round.OK, e.sync())
        assertEquals(Filter(off = true, statuses = setOf("todo")), e.view().filter)

        e.setFilter(PID, e.view().filter.copy(off = false))
        assertEquals(Round.OK, e.sync())
        val back = server.view(PID)!!
        assertTrue(back, back.contains("todo") && !back.contains("off"))

        e.setFilter(PID, e.view().filter.copy(off = true))
        assertEquals(Round.OK, e.sync())
        val off = kotlinx.serialization.json.Json.parseToJsonElement(server.view(PID)!!).toString()
        assertTrue(off, off.contains("\"off\":true") && off.contains("todo"))
    }

    @Test
    fun aFoldKeepsAFilterSetElsewhere() = test {
        val e = paired(engine())
        assertEquals(Round.OK, e.sync())
        server.writeView(PID, """{"filter":{"statuses":["todo"]}}""")
        e.setFolded(PID, DOCUMENTATION, true)
        assertEquals(Round.OK, e.sync())
        assertEquals(setOf("todo"), e.view().filter.statuses)
        assertEquals(setOf(DOCUMENTATION), e.view().folds)
        val file = server.view(PID)!!
        assertTrue(file, file.contains("todo") && file.contains(DOCUMENTATION))
    }

    @Test
    fun aViewChangeMadeOfflineSurvivesARestartAndGoesOutWhenBack() = test {
        val e = paired(engine())
        server.stop()
        e.setFolded(PID, DOCUMENTATION, true)
        assertEquals(Round.RETRY, e.sync())
        assertEquals(1, e.state.value.viewsWaiting)
        assertEquals(setOf(DOCUMENTATION), e.view().folds)
        assertTrue(e.state.value.waitingWords, e.state.value.waitingWords.contains("fold"))

        val again = engine()
        again.boot()
        assertEquals(setOf(DOCUMENTATION), again.view().folds)
        assertEquals(1, again.state.value.viewsWaiting)

        server.start()
        assertEquals(Round.OK, again.sync())
        assertEquals(0, again.state.value.viewsWaiting)
        assertTrue(server.view(PID)!!.contains(DOCUMENTATION))
    }

    @Test
    fun aViewChangeMadeDuringARoundStaysOnTopOfTheAnswer() = test {
        val gate = Gate()
        val e = paired(engine(Api.client.newBuilder().addInterceptor(gate).build()))
        e.setFolded(PID, DOCUMENTATION, true)
        gate.armed = true
        val round = async(Dispatchers.IO) { e.sync() }
        assertTrue(gate.entered.await(20, TimeUnit.SECONDS))
        e.setFilter(PID, Filter(statuses = setOf("todo")))
        gate.release.countDown()
        assertEquals(Round.OK, round.await())

        assertEquals(setOf("todo"), e.view().filter.statuses)
        assertEquals(setOf(DOCUMENTATION), e.view().folds)
        assertEquals("the filter still waits", 1, e.state.value.viewsWaiting)
        assertEquals(Round.OK, e.sync())
        assertEquals(0, e.state.value.viewsWaiting)
        assertTrue(server.view(PID)!!.contains("todo"))
    }

    @Test
    fun theFiltersOfPrefsMoveOnceAndReachTheServer() = test {
        paired(engine()).also { it.sync() }
        Store(dir).savePrefs(Prefs(current = PID, filters = mapOf(PID to Filter(priorities = setOf("")))))

        val e = engine()
        e.boot()
        assertEquals(setOf(""), e.view().filter.priorities)
        assertEquals(PID, e.state.value.prefs.current)
        assertTrue("moved", Store(dir).prefs().filters.isEmpty())
        assertEquals(PID, Store(dir).prefs().current)

        settle(e)
        assertEquals("the server had none: this phone's goes up", 0, e.state.value.viewsWaiting)
        assertTrue(server.view(PID)!!.contains("none"))
    }

    @Test
    fun aViewFileAlreadyThereWinsOverTheFiltersOfPrefs() = test {
        paired(engine()).also { it.sync() }
        Store(dir).savePrefs(Prefs(current = PID, filters = mapOf(PID to Filter(statuses = setOf("todo")))))
        server.writeView(PID, """{"filter":{"statuses":["completed"]}}""")

        val e = engine()
        e.boot()
        assertEquals(Round.OK, e.sync())
        assertEquals(setOf("completed"), e.view().filter.statuses)
        assertEquals(0, e.state.value.viewsWaiting)
        assertTrue(server.view(PID)!!.contains("completed"))
    }

    @Test
    fun anOldServerLeavesTheViewOnThePhoneAndStopsSending() = test {
        val strip = Interceptor { chain ->
            val res = chain.proceed(chain.request())
            if (chain.request().url.encodedPath != "/api/sync") return@Interceptor res
            val body = kotlinx.serialization.json.Json.parseToJsonElement(res.body.string()) as kotlinx.serialization.json.JsonObject
            res.newBuilder().body(kotlinx.serialization.json.JsonObject(body - "views").toString().toResponseBody("application/json".toMediaType())).build()
        }
        val http = Api.client.newBuilder().addInterceptor(strip).build()
        val e = paired(engine(http))
        e.setFilter(PID, Filter(statuses = setOf("todo")))
        assertEquals(Round.OK, e.sync())
        assertEquals("no round waits for what it can't store", 0, e.state.value.viewsWaiting)
        assertEquals(setOf("todo"), e.view().filter.statuses)

        val updated = engine()
        updated.boot()
        assertEquals(setOf("todo"), updated.view().filter.statuses)
        settle(updated)
        assertEquals(0, updated.state.value.viewsWaiting)
        assertTrue("a newer server has no view: this phone's goes up", server.view(PID)!!.contains("todo"))
    }

    @Test
    fun aChangeToTheViewFileWakesAnOpenApp() = test {
        val e = paired(engine(delays = quiet.copy(sync = 50)))
        e.foreground(true)
        withTimeout(10_000) { e.state.first { it.lastSync > 0L } }
        Thread.sleep(500)
        server.writeView(PID, """{"folds":["$DOCUMENTATION"]}""")
        withTimeout(10_000) { e.state.first { it.views[PID]?.folds == setOf(DOCUMENTATION) } }
        e.foreground(false)
    }

    @Test
    fun signingOutAndDeletingDropTheViews() = test {
        val e = paired(engine())
        val pid = e.createProject("Doomed")!!
        e.setFolded(pid, "c1", true)
        e.edit(pid, Ops.projectDelete())
        assertNull(e.state.value.views[pid])
        e.setFolded(PID, DOCUMENTATION, true)
        e.signOut()
        assertTrue(e.state.value.views.isEmpty())
        assertEquals(0, e.state.value.viewsWaiting)
        assertTrue(Store(dir).views().held.isEmpty())
    }

    @Test
    fun anEditReturnsBeforeItsWritesLandAndTheyLandInOrder() = test {
        val disk = Executors.newSingleThreadExecutor()
        val store = Store(dir, writer = disk)
        val e = paired(engine(store = store))
        e.sync()
        store.queue()
        val held = CountDownLatch(1)
        disk.execute { held.await() }
        assertTrue(e.edit(PID, Ops.cycle(EXPORT)).applied)
        assertTrue(e.edit(PID, Ops.title(RECURRING, "Recurring tasks, weekly", "Recurring tasks")).applied)
        assertEquals(2, e.state.value.pending)
        assertFalse("the edits answered while the disk was held", File(dir, "queue.json").exists())
        held.countDown()
        assertEquals(2, store.queue().size)
        val stored = Project.parse(store.projects().single().second)
        assertEquals("in_progress", stored.find(EXPORT)!!.second.status)
        assertEquals("Recurring tasks, weekly", stored.find(RECURRING)!!.second.title)
        disk.shutdown()
    }

    @Test
    fun aSecondStoreReadsWhatTheFirstQueued() = test {
        val e = paired(engine())
        e.edit(PID, Ops.cycle(EXPORT))
        assertEquals(1, Store(dir).queue().size)
        e.signOut()
        val after = Store(dir)
        assertNull(after.session())
        assertTrue(after.queue().isEmpty())
        assertTrue(after.projects().isEmpty())
    }

    @Test
    fun anIdleRoundChangesNoProjectAndWritesNoQueue() = test {
        val e = paired(engine())
        e.sync()
        Store(dir).queue()
        File(dir, "queue.json").delete()
        val before = e.state.value
        val seen = Collections.synchronizedList(mutableListOf<SyncState>())
        val watching = launch(Dispatchers.Unconfined) { e.state.collect { seen += it } }
        assertEquals(Round.OK, e.sync())
        watching.cancel()
        assertTrue("only the clock moved: ${seen.size} states", seen.size <= 2)
        assertTrue(seen.all { it.projects === before.projects && it.pending == 0 })
        Store(dir).queue()
        assertFalse("an idle poll leaves queue.json alone", File(dir, "queue.json").exists())
        e.edit(PID, Ops.cycle(EXPORT))
        assertEquals(Round.OK, e.sync())
        assertTrue("a round that sent an op writes the queue it left", Store(dir).queue().isEmpty())
        assertTrue(File(dir, "queue.json").exists())
    }

    @Test
    fun theStreamReconnectsSlowerWhileItFailsAndStartsOverOnceItOpens() = test {
        val tries = Collections.synchronizedList(mutableListOf<Long>())
        val flaky = Interceptor { chain ->
            if (chain.request().url.encodedPath != "/api/events") return@Interceptor chain.proceed(chain.request())
            tries += System.nanoTime() / 1_000_000
            when (tries.size) {
                4 -> Response.Builder()
                    .request(chain.request())
                    .protocol(Protocol.HTTP_1_1)
                    .code(200)
                    .message("OK")
                    .body("".toResponseBody("text/event-stream".toMediaType()))
                    .build()
                else -> throw java.io.IOException("unreachable")
            }
        }
        val e = paired(engine(Api.client.newBuilder().addInterceptor(flaky).build(), delays = quiet.copy(reconnect = 250, maxReconnect = 1_000)))
        e.foreground(true)
        withTimeout(20_000) { while (tries.size < 8) delay(20) }
        e.foreground(false)
        val gaps = tries.zipWithNext { a, b -> b - a }
        assertTrue("it backs off: $gaps", gaps[1] > gaps[0] * 3 / 2 && gaps[2] > gaps[1] * 3 / 2)
        assertTrue("an open stream starts it over: $gaps", gaps[3] < gaps[2] / 2)
        assertTrue("it stops at the cap: $gaps", gaps.drop(4).all { it < 1_000 + 400 } && gaps[6] > gaps[4] * 3 / 2)
    }

    @Test
    fun coldStartShowsTheCurrentProjectBeforeTheOthers() = test {
        val first = paired(engine())
        val other = first.createProject("Second")!!
        first.sync()
        first.setCurrent(other)
        Store(dir).queue()

        val e = engine()
        val seen = Collections.synchronizedList(mutableListOf<Pair<List<String>, Boolean>>())
        val watching = launch(Dispatchers.Unconfined) { e.state.collect { if (it.booted) seen += it.projects.map(Entry::id) to it.complete } }
        e.boot()
        watching.cancel()
        assertEquals(listOf(other) to false, seen.first())
        assertEquals(setOf(PID, other), seen.last().first.toSet())
        assertTrue(seen.last().second)
        assertEquals(other, e.state.value.prefs.current)
    }
}
