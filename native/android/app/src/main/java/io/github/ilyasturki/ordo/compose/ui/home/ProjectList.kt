package io.github.ilyasturki.ordo.compose.ui.home

import android.os.SystemClock
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.foundation.gestures.ScrollableState
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.gestures.awaitLongPressOrCancellation
import androidx.compose.foundation.gestures.drag
import androidx.compose.foundation.interaction.DragInteraction
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListItemInfo
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.MutableFloatState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.onPlaced
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.input.pointer.PointerInputChange
import androidx.compose.ui.input.pointer.PointerInputScope
import androidx.compose.ui.input.pointer.changedToUp
import androidx.compose.ui.input.pointer.positionChange
import androidx.compose.ui.input.pointer.positionChangeIgnoreConsumed
import androidx.compose.foundation.layout.offset
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import io.github.ilyasturki.ordo.compose.model.Block
import io.github.ilyasturki.ordo.compose.model.Board
import io.github.ilyasturki.ordo.compose.model.Category
import io.github.ilyasturki.ordo.compose.model.Filter
import io.github.ilyasturki.ordo.compose.model.Header
import io.github.ilyasturki.ordo.compose.model.Hidden
import io.github.ilyasturki.ordo.compose.model.Line
import io.github.ilyasturki.ordo.compose.model.Movable
import io.github.ilyasturki.ordo.compose.model.NoTasks
import io.github.ilyasturki.ordo.compose.model.Ops
import io.github.ilyasturki.ordo.compose.model.Project
import io.github.ilyasturki.ordo.compose.model.Section
import io.github.ilyasturki.ordo.compose.model.Seen
import io.github.ilyasturki.ordo.compose.model.Status
import io.github.ilyasturki.ordo.compose.sync.Entry
import io.github.ilyasturki.ordo.compose.ui.LocalAppScope
import io.github.ilyasturki.ordo.compose.ui.LocalEngine
import io.github.ilyasturki.ordo.compose.ui.rememberFeedback
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull
import kotlinx.serialization.json.JsonObject
import kotlin.math.abs
import kotlin.math.roundToInt
import sh.calvin.reorderable.DragGestureDetector
import sh.calvin.reorderable.rememberReorderableLazyListState
import sh.calvin.reorderable.rememberScroller

// A peek reveals one category's hidden rows, or a section line's when it names the separator; held rows
// stay where an edit from the list left them though the filter no longer matches. Both end when the
// project or the filter changes.
data class ListUi(val peek: String? = null, val held: Set<String> = emptySet())

// One instance for every page without a state: a fresh one on each recomposition would never compare equal.
val NoUi = ListUi()

@Composable
fun ProjectList(
    entry: Entry,
    filter: Filter,
    folds: Set<String>,
    ui: ListUi,
    onUi: (ListUi) -> Unit,
    onOpen: (String) -> Unit,
    onHeader: (Category) -> Unit,
    onCategories: () -> Unit,
    onNewCategory: () -> Unit,
    onFocus: (String?) -> Unit,
    onScrolled: (Boolean) -> Unit = {},
    query: String = "",
    jump: String? = null,
    onJumped: () -> Unit = {},
    added: String? = null,
    onShown: () -> Unit = {},
) {
    val engine = LocalEngine.current
    val appScope = LocalAppScope.current
    val scope = rememberCoroutineScope()
    val feedback = rememberFeedback()
    val pid = entry.id
    val searching = query.isNotBlank()
    val lines = remember(entry.project, filter, folds, ui, query) {
        if (searching) Board.search(Board.lines(entry.project, filter, held = ui.held), query) else Board.lines(entry.project, filter, ui.peek, ui.held, folds)
    }
    // Search looks through folds without changing them, so nothing there has a fold to toggle.
    val fold = { id: String, folded: Boolean -> scope.launch { engine.setFolded(pid, id, !folded) }; Unit }
    var dragOrder by remember { mutableStateOf<List<Line>?>(null) }
    // A drop's order stays on screen until its edit lands, and the next lift builds on it.
    var landing by remember { mutableStateOf<List<Line>?>(null) }
    // The lines follow the rows a drag moves, so a parent's line ends at the last row still under it.
    val shown = dragOrder?.let(Board::railed) ?: landing ?: lines
    // A filter arriving from another device ends them too.
    LaunchedEffect(filter) { if (ui != ListUi()) onUi(ListUi()) }
    // A lifted row's release also reaches the row as a tap: that one neither opens it nor steps its status.
    var lifting by remember { mutableStateOf(false) }
    var droppedAt by remember { mutableLongStateOf(0L) }
    val tapping = { !lifting && SystemClock.uptimeMillis() - droppedAt > 400 }
    val listState = rememberLazyListState()
    var lifted by remember { mutableStateOf(emptyList<Line>()) }
    var carried by remember { mutableStateOf<Movable?>(null) }
    var landed by remember { mutableStateOf<Drop?>(null) }
    // A section line's separator stays out: held, it would show as a plain separator.
    val holds = { line: Movable? -> filter.active && line is Block }
    val swaps = remember { mutableIntStateOf(0) }
    var gathered by remember { mutableStateOf(false) }
    // The list changes shape around a lifted row, whose slot stays at its height on screen.
    val reshape = { order: List<Line>, key: String ->
        val at = listState.layoutInfo.visibleItemsInfo.firstOrNull { it.key == key }?.offset
        dragOrder = order
        if (at != null) listState.requestScrollToItem(order.indexOfFirst { it.key == key }, -at)
    }
    // A top-level row never drops into a note: while it moves, a note is its title alone, so no note stands between two slots.
    val gather by rememberUpdatedState {
        val line = carried
        if (line != null && line.top && dragOrder != null) {
            val notes = entry.project.categories.filterNot { it.loose }.map { it.id }
            lifted = Board.lift(Board.lines(entry.project, filter, ui.peek, ui.held, folds + notes), line.key)
            gathered = true
            reshape(lifted, line.key)
        }
    }
    val step = with(LocalDensity.current) { LEVEL.toPx() }
    // The depth the finger asks for, a level for each step it goes right or left, as deep as the slot allows.
    fun depthOf(order: List<Line>, line: Movable, dx: Float): Int =
        ((line as? Block)?.row?.depth ?: 0).plus((dx / step).roundToInt()).coerceIn(depths(order, line))
    val dx = remember { mutableFloatStateOf(0f) }
    // Before the library lets the row go: the list as the drop leaves it, so the row settles in its last slot.
    val finish by rememberUpdatedState(suspend {
        val order = dragOrder
        val line = carried
        val drop = if (order != null && line != null) dropPlace(order, line, lifted, depthOf(order, line, dx.floatValue)) else null
        if (drop != null) {
            landed = drop
            val held = if (holds(line)) ui.held + entry.project.lineage(drop.id) else ui.held
            val placed = Board.lines(entry.project.placed(drop), filter, ui.peek, held, folds - drop.unfold)
            // The notes open again around the row where it was let go.
            if (gathered) reshape(placed, drop.row) else dragOrder = placed
            withFrameNanos {}
            withFrameNanos {}
        } else if (gathered && line != null) {
            lifted = Board.lift(landing ?: lines, line.key)
            reshape(lifted, line.key)
            withFrameNanos {}
            withFrameNanos {}
        }
    })
    val pull = remember(listState) { Pull(listState, { swaps.intValue }, dx, { gather() }) { finish() } }
    val navBar = WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding()
    val navPx = WindowInsets.navigationBars.getBottom(LocalDensity.current)
    val trade = trade@{ from: LazyListItemInfo, to: LazyListItemInfo ->
        // A swap asked as the finger lets go would leave its order on screen, never saved.
        if (carried == null) return@trade false
        val order = dragOrder ?: landing ?: lines
        val next = moved(order, from.key.toString(), to.key.toString(), up = to.index < from.index) ?: return@trade false
        if (next.map { it.key } == order.map { it.key }) return@trade false
        dragOrder = next
        swaps.intValue++
        feedback.slot()
        true
    }
    val area = remember { Placed() }
    val reorder = rememberReorderableLazyListState(
        listState,
        scrollThresholdPadding = remember(navBar) { PaddingValues(bottom = navBar) },
        // The library's own pace: a twentieth of the list each tenth of a second.
        scroller = rememberScroller(pull, { listState.layoutInfo.viewportSize.height * 0.05f }),
    ) { from, to -> trade(from, to) }
    val onScreen by rememberUpdatedState(shown)
    val drop: (Movable) -> Unit = drop@{ line ->
        lifting = false
        droppedAt = SystemClock.uptimeMillis()
        val order = dragOrder
        dragOrder = null
        val drop = landed ?: order?.let { dropPlace(it, line, lifted, depthOf(it, line, dx.floatValue)) }
        landed = null
        carried = null
        if (order != null) scope.launch { listState.reveal(line.key, order.indexOfFirst { it.key == line.key }, navPx) }
        if (order == null || drop == null) return@drop
        if (holds(line)) onUi(ui.copy(held = ui.held + entry.project.lineage(drop.id)))
        landing = order
        // The edit lands even if the page goes on the drop; only what follows it dies with the page.
        val answer = appScope.async { engine.edit(pid, drop.op, quiet = true) }
        scope.launch {
            val a = answer.await()
            if (a.applied) feedback.commit() else if (a.status != "unchanged") feedback.reject()
            // As adding to it does: the row stays in sight where it landed.
            if (a.applied && drop.unfold != "") engine.setFolded(pid, drop.unfold, false)
            if (landing === order) landing = null
        }
    }
    // A handle's gesture keeps the callbacks it started with: these reach the current ones.
    val lift by rememberUpdatedState { line: Movable ->
        lifted = Board.lift(onScreen, line.key)
        carried = lifted.firstOrNull { it.key == line.key } as Movable? ?: line
        dragOrder = lifted
        gathered = false
        lifting = true
        feedback.hold()
    }
    val dropped by rememberUpdatedState(drop)
    val report by rememberUpdatedState(onFocus)
    val scrolledReport by rememberUpdatedState(onScrolled)
    LaunchedEffect(listState) { snapshotFlow { listState.canScrollBackward }.collect { scrolledReport(it) } }
    // A category gone to stays the focus until the user scrolls, short or last as it may be.
    var held by remember { mutableStateOf<String?>(null) }
    LaunchedEffect(listState) {
        snapshotFlow {
            val info = listState.layoutInfo
            held ?: Board.focused(onScreen, info.visibleItemsInfo.map { Seen(it.index, it.offset, it.size) }, info.viewportStartOffset, info.viewportEndOffset)
        }.collect { report(it) }
    }
    LaunchedEffect(listState) {
        listState.interactionSource.interactions.collect { if (it is DragInteraction.Start) held = null }
    }
    val jumped by rememberUpdatedState(onJumped)
    LaunchedEffect(jump) {
        val cat = jump ?: return@LaunchedEffect
        held = cat
        val at = withTimeoutOrNull(5_000) {
            snapshotFlow { onScreen.indexOfFirst { it is Header && it.cat == cat && !it.folded } }.first { it >= 0 }
        }
        if (at != null) listState.animateScrollToItem(at)
        jumped()
    }

    val shownAdded by rememberUpdatedState(onShown)
    LaunchedEffect(added) {
        val key = "t:${added ?: return@LaunchedEffect}"
        val at = withTimeoutOrNull(5_000) { snapshotFlow { onScreen.indexOfFirst { it.key == key } }.first { it >= 0 } }
        if (at != null) {
            val info = listState.layoutInfo
            val item = info.visibleItemsInfo.firstOrNull { it.index == at }
            // Clear of the padding the snackbar and the + lie over.
            if (item == null || item.offset < info.viewportStartOffset || item.offset + item.size > info.viewportEndOffset - info.afterContentPadding) {
                listState.animateScrollToItem(at)
            }
        }
        shownAdded()
    }

    if (entry.project.categories.isEmpty()) {
        EmptyState("No top-level notes yet", action = "New top-level note", onAction = onNewCategory)
        return
    }

    if (searching && shown.isEmpty()) {
        EmptyState("Nothing matches")
        return
    }

    LaunchedEffect(query) { if (searching) listState.scrollToItem(0) }
    val bottom = WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding() + 96.dp
    val blank = remember(shown) { entered(shown) }
    LazyColumn(state = listState, modifier = Modifier.fillMaxSize().onPlaced { area.at = it }.testTag("list"), contentPadding = PaddingValues(bottom = bottom)) {
        itemsIndexed(shown, key = { _, it -> it.key }) { i, line ->
            val top = carried?.top == true
            val past = { from: LazyListItemInfo, to: LazyListItemInfo ->
                onScreen.getOrNull(to.index)?.let { swappable(it, to.index, top) } == true && trade(from, to)
            }
            KeptItem(reorder, listState, area, line.key, swappable(line, i, top), past) { dragging ->
                when (line) {
                    is Header -> CategoryHeader(
                        line,
                        titled = searching,
                        first = i == 0,
                        afterRun = shown.getOrNull(i - 1)?.cat?.startsWith(Category.LOOSE) == true,
                        onLongClick = onCategories,
                        onFold = if (searching || line.category.loose) null else ({ fold(line.category.id, line.folded) }),
                    ) { onHeader(line.category) }
                    is Hidden -> HiddenLine(line) {
                        onUi(if (line.peeking) ui.copy(peek = null) else ui.copy(peek = line.cat))
                    }
                    is NoTasks -> Box(Modifier.alpha(if (line.key in blank) 0f else 1f)) { NoTasksLine() }
                    is Movable -> {
                        val elevation by animateDpAsState(if (dragging) 6.dp else 0.dp, label = "lift")
                        // Each row is a handle of the block, so the autoscroll's edge test follows the row under the finger.
                        val handle = Modifier.draggableHandle(
                            enabled = !searching,
                            onDragStarted = { lift(line) },
                            onDragStopped = { dropped(line) },
                            dragGestureDetector = pull,
                        )
                        // A separator at the top level stands apart, unless the gap around its run already does.
                        val aired = line.top && line.row.task.separator && line.row.depth == 0
                        Surface(
                            modifier = if (aired) {
                                val top = when {
                                    shown.getOrNull(i - 1) !is Header -> 24.dp
                                    i == 1 -> 8.dp
                                    else -> 0.dp
                                }
                                val next = shown.getOrNull(i + 1) as? Header
                                Modifier.padding(top = top, bottom = if (next?.category?.loose == false) 0.dp else 16.dp)
                            } else Modifier,
                            tonalElevation = elevation,
                            shadowElevation = elevation,
                            color = if (dragging) MaterialTheme.colorScheme.surfaceContainerHigh else MaterialTheme.colorScheme.surface,
                        ) {
                            if (line is Section) {
                                SectionLine(line, modifier = handle, onClick = {
                                    if (tapping()) onUi(ui.copy(peek = if (line.revealed) null else line.row.task.id))
                                })
                            } else if (line is Block) Column(
                                Modifier
                                    .fillMaxWidth()
                                    .offset {
                                        val c = carried
                                        val order = dragOrder
                                        if (c == null || c.key != line.key || order == null) {
                                            IntOffset.Zero
                                        } else {
                                            IntOffset(((depthOf(order, c, dx.floatValue) - line.row.depth) * step).roundToInt(), 0)
                                        }
                                    },
                            ) {
                                val cycle = { id: String, status: String ->
                                    if (tapping()) {
                                        if (filter.active) onUi(ui.copy(held = ui.held + id))
                                        // The step shows in place; done keeps its Undo, since the row may leave the view.
                                        val done = Status.next(status) == Status.COMPLETED
                                        scope.launch {
                                            if (engine.edit(pid, Ops.cycle(id), quiet = !done).applied && done) feedback.commit()
                                        }
                                    }
                                }
                                val open = { id: String -> if (tapping()) onOpen(id) }
                                // A lifted row draws none of the lines of the rows it leaves.
                                val from = if (dragging) line.row.depth else 0
                                for (r in listOf(line.row) + line.children) {
                                    TaskRow(
                                        r,
                                        from = from,
                                        onCycle = { cycle(r.task.id, r.task.status) },
                                        onOpen = { open(r.task.id) },
                                        modifier = handle,
                                        onFold = if (searching) null else ({ fold(r.task.id, r.folded) }),
                                    )
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}

// The long press that lifts a row, and the list as the autoscroll sees it: an edge scrolls the list
// only once the finger has moved toward it, so a row lifted near an edge doesn't carry the list off.
// The library swaps only on a move of the finger, never while the last swap waits for its layout: each
// layout asks again, and the release waits for the order to catch up with where the finger left the row.
private class Pull(
    private val list: LazyListState,
    private val swaps: () -> Int,
    private val dx: MutableFloatState,
    private val leave: () -> Unit,
    private val finish: suspend () -> Unit,
) : ScrollableState by list, DragGestureDetector {
    private var y = 0f
    private var low = 0f
    private var high = 0f
    private var slop = 0f
    private var letGo = false
    private var left = false

    override val canScrollForward: Boolean get() = !letGo && list.canScrollForward && y > low + slop
    override val canScrollBackward: Boolean get() = !letGo && list.canScrollBackward && y < high - slop

    override suspend fun PointerInputScope.detect(
        onDragStart: (Offset) -> Unit,
        onDragEnd: () -> Unit,
        onDragCancel: () -> Unit,
        onDrag: (change: PointerInputChange, dragAmount: Offset) -> Unit,
    ) {
        slop = viewConfiguration.touchSlop
        coroutineScope {
            var last: PointerInputChange? = null
            var asking: Job? = null
            val move = { change: PointerInputChange, amount: Offset ->
                last = change
                y += amount.y
                dx.floatValue += amount.x
                low = minOf(low, y)
                high = maxOf(high, y)
                // A move up or down, not the sideways one that only sets a depth.
                if (!left && abs(y) > slop) {
                    left = true
                    leave()
                }
                onDrag(change, amount)
            }
            // detectDragGesturesAfterLongPress, but for the release's own move: the system resamples a moving
            // finger to the frame, so the last move a flick sends falls short of where the finger lifts.
            awaitEachGesture {
                val down = awaitFirstDown(requireUnconsumed = false)
                val press = awaitLongPressOrCancellation(down.id) ?: return@awaitEachGesture
                y = 0f
                dx.floatValue = 0f
                low = 0f
                high = 0f
                letGo = false
                left = false
                onDragStart(press.position)
                // A frame after the layout, once the library has let go of the swap that waited for it.
                asking = launch {
                    snapshotFlow { list.layoutInfo }.collect {
                        withFrameNanos {}
                        last?.let { change -> onDrag(change, Offset.Zero) }
                    }
                }
                val ended = try {
                    drag(press.id) { move(it, it.positionChange()); it.consume() }
                } catch (e: CancellationException) {
                    asking?.cancel()
                    onDragCancel()
                    throw e
                }
                if (ended) {
                    currentEvent.changes.firstOrNull { it.changedToUp() }?.let { up ->
                        val rest = up.positionChangeIgnoreConsumed()
                        if (rest != Offset.Zero) move(up, rest)
                        up.consume()
                    }
                    letGo = true
                    launch {
                        settle { last?.let { change -> onDrag(change, Offset.Zero) } }
                        asking?.cancel()
                        last = null
                        finish()
                        onDragEnd()
                    }
                } else {
                    asking?.cancel()
                    last = null
                    onDragCancel()
                }
            }
        }
    }

    // A swap asked for lands within two frames.
    private suspend fun settle(ask: () -> Unit) {
        var seen = swaps()
        var still = 0
        var frames = 0
        while (still < 3 && frames++ < 30) {
            withFrameNanos {}
            ask()
            val now = swaps()
            if (now == seen) still++ else still = 0
            seen = now
        }
    }
}

// The places a lifted line can take: no row lands above the first header, nor beside a line that only counts rows.
// A top-level row goes above the first note too.
internal fun swappable(line: Line, index: Int, top: Boolean = false): Boolean =
    line is Movable || (line is Header && (index > 0 || top && !line.category.loose))

// A row no note holds.
internal val Movable.top: Boolean get() = cat.startsWith(Category.LOOSE)

private fun pinnedFirst(order: List<Line>, moving: Movable): Boolean {
    var free = false
    for (line in order) {
        val pinned = when {
            line is Header && !line.category.loose -> line.category.pinned
            line is Movable && line.top && (line === moving || line.row.depth == 0) -> line.row.task.pinned
            else -> continue
        }
        if (pinned && free) return false
        if (!pinned) free = true
    }
    return true
}

// Every line keeps its place and height until the release, so each move is the swap the library expects.
// The library asks from a layout that can trail the order by a frame: the same ask again changes nothing.
internal fun moved(order: List<Line>, from: String, to: String, up: Boolean = order.indexOfFirst { it.key == to } < order.indexOfFirst { it.key == from }): List<Line>? {
    val f = order.indexOfFirst { it.key == from }
    if (f < 0 || from == to) return null
    val rest = order.toMutableList().apply { removeAt(f) }
    var t = rest.indexOfFirst { it.key == to }
    if (t < 0) return null
    if (!up) t++ else if (rest[t] is Header) while (t > 0 && (rest[t - 1] is Hidden || rest[t - 1] is NoTasks)) t--
    // A separator stays top-level: it steps over the rows under a row whole.
    val line = order[f]
    if (line is Section || line is Block && line.row.task.separator) {
        val nested = { k: Int -> (rest.getOrNull(k) as? Block)?.row?.depth?.let { it > 0 } == true }
        if (up) while (t > 0 && nested(t)) t-- else while (nested(t)) t++
    }
    rest.add(t, line)
    // The core keeps the pinned rows first.
    if (line is Movable && line.top && !pinnedFirst(rest, line)) return null
    return rest
}

// The "No tasks" lines of categories a lifted line has entered: blank, so the list holds still under the finger.
internal fun entered(order: List<Line>): Set<String> {
    val out = HashSet<String>()
    var rows = false
    for (line in order) {
        when (line) {
            is Header -> rows = false
            is Movable -> rows = true
            is NoTasks -> if (rows) out += line.key
            is Hidden -> {}
        }
    }
    return out
}

private fun rows(order: List<Line>) = order.filter { it is Header || it is Movable }.map { it.key }

// The untitled header of a run is space, not a place: a top-level row crossing it alone hasn't moved.
private fun places(order: List<Line>) = rows(order.filterNot { it is Header && it.category.loose })

// unfold names the folded category or row the drop lands in, which opens so the row stays in sight.
internal data class Drop(val id: String, val cat: String, val before: String, val parent: String = "", val unfold: String = "") {
    val row: String get() = "t:$id"
    val op: JsonObject get() = Ops.place(id, cat, before, parent)
}

// The depths a lifted line can take where it is: under the row above it at most, and no shallower than the row below it, which would leave its parent.
internal fun depths(order: List<Line>, line: Movable): IntRange {
    val i = order.indexOfFirst { it.key == line.key }
    if (i < 0 || line !is Block || line.row.task.separator) return 0..0
    val h = (i - 1 downTo 0).firstOrNull { order[it] is Header } ?: return 0..0
    if ((order[h] as Header).folded) return 0..0
    val above = order.subList(h + 1, i).lastOrNull { it is Movable }
    val below = order.subList(i + 1, order.size).takeWhile { it !is Header }.firstOrNull { it is Movable }
    val hi = if (above !is Block || above.row.task.separator) 0 else above.row.depth + 1
    val lo = (below as? Block)?.row?.depth ?: 0
    return minOf(lo, hi)..hi
}

// Rows the filter hides between the lines shown around the drop stay below a line moved down, as J leaves
// them, and above one moved up, as K does. A collapsed section line holds its run: a row dropped under it lands last there.
// A row lands at depth under the row above it at depth - 1, last under it when that one is folded.
internal fun dropPlace(order: List<Line>, line: Movable, lifted: List<Line>, depth: Int = (line as? Block)?.row?.depth ?: 0): Drop? {
    val shape = rows(order)
    val i = order.indexOfFirst { it.key == line.key }
    if (i < 0) return null
    val d = depth.coerceIn(depths(order, line))
    val same = if (line.top) places(order) == places(lifted) else shape == rows(lifted)
    if (same && d == ((line as? Block)?.row?.depth ?: 0)) return null
    val h = (i - 1 downTo 0).firstOrNull { order[it] is Header } ?: -1
    val header = order.getOrNull(h) as Header?
    val id = line.row.task.id
    // Between two notes, or above the first: before whatever the next group starts with.
    if (line.top && header?.category?.loose != true) {
        val own = setOf(id) + (line as? Block)?.children.orEmpty().map { it.task.id }
        val next = order.drop(i + 1).filterIsInstance<Header>().firstNotNullOfOrNull { n ->
            if (n.category.loose) n.category.tasks.firstOrNull { it.id !in own }?.id else n.category.id
        }
        return Drop(id, "", next.orEmpty())
    }
    if (header == null) return null
    val all = header.category.tasks
    val at = all.indexOfFirst { it.id == id }
    val tasks = if (at < 0) all else all.subList(0, at) + all.subList(Board.blockEnd(all, at), all.size)
    if (header.folded) return Drop(id, header.category.id, tasks.firstOrNull { it.parentId == "" }?.id.orEmpty(), unfold = header.category.id)
    val index = { m: Movable -> tasks.indexOfFirst { it.id == m.row.task.id } }
    val before = order.subList(h + 1, i).filterIsInstance<Movable>()
    val above = before.lastOrNull()
    val below = order.subList(i + 1, order.size).takeWhile { it !is Header }.firstOrNull { it is Movable } as Movable?
    val parent = if (d == 0) null else before.lastOrNull { it.row.depth < d }
    var to = below?.let { b -> index(b).takeIf { it >= 0 } } ?: tasks.size
    parent?.let { p -> index(p).takeIf { it >= 0 }?.let { to = minOf(to, Board.blockEnd(tasks, it)) } }
    val from = if (above == null) 0 else index(above).let {
        when {
            it < 0 -> to
            above is Section && !above.revealed -> minOf(it + 1 + above.count, to)
            above is Section -> minOf(it + 1, to)
            above === parent && above.row.folded -> minOf(Board.blockEnd(tasks, it), to)
            above === parent -> minOf(it + 1, to)
            else -> {
                // The row above's ancestor at the drop's depth: the drop lands after every row under it.
                val sibling = before.last { it.row.depth <= d }
                minOf(index(sibling).let { s -> if (s < 0) it + 1 else Board.blockEnd(tasks, s) }, to)
            }
        }
    }
    val up = shape.indexOf(line.key) < rows(lifted).indexOf(line.key)
    val land = if (up) to else from
    val last = parent?.let { p -> index(p).takeIf { it >= 0 }?.let { land >= Board.blockEnd(tasks, it) } } == true
    val unfold = if (parent != null && parent === above && above.row.folded) parent.row.task.id else ""
    val beforeId = if (last) "" else tasks.getOrNull(land)?.id.orEmpty()
    // A run of loose tasks ends where the next note starts, not at the end of the project.
    return Drop(id, header.category.id, if (beforeId == "" && parent == null) header.category.next else beforeId, parent?.row?.task?.id.orEmpty(), unfold)
}

// A row and the rows it sat under, held through a drop so a parent the filter showed for it stays in place.
internal fun Project.lineage(id: String): Set<String> {
    val tasks = categories.firstOrNull { c -> c.tasks.any { it.id == id } }?.tasks ?: return setOf(id)
    return generateSequence(tasks.firstOrNull { it.id == id }) { t -> tasks.firstOrNull { it.id == t.parentId } }.mapTo(HashSet()) { it.id }
}

// The project once the drop lands, as the core's task.place leaves it.
internal fun Project.placed(drop: Drop): Project {
    val all = rows()
    val from = all.indexOfFirst { it.id == drop.id }
    if (from < 0) return this
    val end = Board.blockEnd(all, from)
    val parent = drop.parent.ifEmpty { if (drop.cat.startsWith(Category.LOOSE)) "" else drop.cat }
    val block = listOf(all[from].copy(parentId = parent)) + all.subList(from + 1, end)
    val kept = all.subList(0, from) + all.subList(end, all.size)
    val under = kept.indexOfFirst { it.id == parent }.takeIf { parent != "" && it >= 0 }?.let { Board.blockEnd(kept, it) }
    val at = kept.indexOfFirst { it.id == drop.before }.takeIf { drop.before != "" && it >= 0 } ?: under ?: kept.size
    return withRows(kept.subList(0, at) + block + kept.subList(at, kept.size))
}
