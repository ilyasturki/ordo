package io.github.ilyasturki.ordo.compose.ui.home

import androidx.compose.foundation.MutatePriority
import androidx.compose.foundation.gestures.ScrollScope
import androidx.compose.foundation.gestures.ScrollableState
import androidx.compose.foundation.gestures.animateScrollBy
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.lazy.LazyItemScope
import androidx.compose.foundation.lazy.LazyListItemInfo
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawWithContent
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.drawscope.translate
import androidx.compose.ui.input.pointer.PointerEventPass
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.LayoutCoordinates
import androidx.compose.ui.layout.onPlaced
import androidx.compose.ui.platform.LocalDensity
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.delay
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.flow.first
import sh.calvin.reorderable.ReorderableCollectionItemScope
import sh.calvin.reorderable.ReorderableItem
import sh.calvin.reorderable.ReorderableLazyListState
import kotlin.coroutines.cancellation.CancellationException
import kotlin.math.max
import kotlin.math.min

private const val SETTLE_NANOS = 1_000_000_000L
private const val RECHECK_MILLIS = 50L

internal class Placed {
    var at: LayoutCoordinates? = null
}

// The list as the autoscroll sees it: an edge scrolls it only once the finger has moved toward that edge,
// so a row lifted near an edge doesn't carry the list off.
internal class Aim(private val list: LazyListState) : ScrollableState by list {
    var slop = 0f
    var moved = 0f
        private set
    private var low = 0f
    private var high = 0f
    private var held = true

    override val canScrollForward: Boolean get() = held && list.canScrollForward && moved > low + slop
    override val canScrollBackward: Boolean get() = held && list.canScrollBackward && moved < high - slop

    fun lift() {
        moved = 0f
        low = 0f
        high = 0f
        held = true
    }

    fun move(dy: Float) {
        moved += dy
        low = min(low, moved)
        high = max(high, moved)
    }

    fun letGo() {
        held = false
    }

    // A swap's requestScrollToItem interrupts the autoscroll, and the library's Scroller never starts again after that.
    override suspend fun scroll(scrollPriority: MutatePriority, block: suspend ScrollScope.() -> Unit) {
        try {
            list.scroll(scrollPriority, block)
        } catch (e: CancellationException) {
            currentCoroutineContext().ensureActive()
        }
    }
}

// A reorderable row that stays in its list's area while lifted and while it slides back. The library
// only swaps with what the row covers, so `past` takes a row thrown beyond an end that can't scroll.
@Composable
internal fun LazyItemScope.KeptItem(
    reorder: ReorderableLazyListState,
    list: LazyListState,
    area: Placed,
    key: Any,
    enabled: Boolean,
    past: (from: LazyListItemInfo, to: LazyListItemInfo) -> Boolean,
    content: @Composable ReorderableCollectionItemScope.(dragging: Boolean) -> Unit,
) {
    val slot = remember { Placed() }
    val row = remember { Placed() }
    val navBar = WindowInsets.navigationBars.getBottom(LocalDensity.current)
    val take by rememberUpdatedState(past)
    ReorderableItem(reorder, key = key, modifier = Modifier.onPlaced { slot.at = it }, enabled = enabled) { dragging ->
        var lifted by remember { mutableStateOf(false) }
        var frame by remember { mutableLongStateOf(0L) }
        // Timed, not every frame, so the list still counts as idle: the library only looks again when the finger moves.
        var tick by remember { mutableIntStateOf(0) }
        LaunchedEffect(dragging) {
            if (dragging) {
                lifted = true
                while (true) {
                    delay(RECHECK_MILLIS)
                    tick++
                    list.takePast(key, row.at, area.at, take)
                }
            } else if (lifted) {
                val since = withFrameNanos { it }
                while (frame - since < SETTLE_NANOS) frame = withFrameNanos { it }
                lifted = false
            }
        }
        // The library moves the row on the finger's events: drawn from them too, the clamp is never one behind.
        var moves by remember { mutableIntStateOf(0) }
        val scope = this
        Box(
            Modifier
                .onPlaced { row.at = it }
                .pointerInput(Unit) {
                    awaitPointerEventScope {
                        while (true) {
                            awaitPointerEvent(PointerEventPass.Initial)
                            moves++
                        }
                    }
                }
                // Drawn moved, not a layer: drawing comes after the scroll has placed everything, a layer can lag it by a frame.
                .drawWithContent {
                    frame
                    moves
                    tick
                    list.layoutInfo
                    val y = if (lifted) row.at.topIn(area.at) else null
                    if (y == null) {
                        drawContent()
                        return@drawWithContent
                    }
                    var top = (-list.layoutInfo.viewportStartOffset).toFloat()
                    var bottom = max(top, list.layoutInfo.viewportSize.height - navBar - size.height)
                    // Let go, it may settle in a slot the area cuts.
                    val rest = slot.at.topIn(area.at)
                    if (!dragging && rest != null) {
                        top = min(top, rest)
                        bottom = max(bottom, rest)
                    }
                    translate(top = y.coerceIn(top, bottom) - y) { this@drawWithContent.drawContent() }
                },
            propagateMinConstraints = true,
        ) { scope.content(dragging) }
    }
}

// Scrolls the list while the finger is on the last whole row at either end, or past it, and takes the held
// row under the finger along, frame by frame, until cancelled. The rows are those shown at the lift.
internal suspend fun LazyListState.autoscroll(
    key: Any,
    aim: Aim,
    finger: () -> Float,
    navBar: Int,
    row: Float,
    pace: Float,
    past: (LazyListItemInfo, LazyListItemInfo) -> Boolean,
) {
    val end = layoutInfo.viewportEndOffset - navBar
    val shown = layoutInfo.visibleItemsInfo
    val top = max(row, shown.firstOrNull { it.offset >= 0 }?.let { (it.offset + it.size).toFloat() } ?: 0f)
    val bottom = min(end - row, shown.lastOrNull { it.offset + it.size <= end }?.offset?.toFloat() ?: end.toFloat())
    fun way() = when {
        finger() >= bottom && aim.canScrollForward -> 1
        finger() <= top && aim.canScrollBackward -> -1
        else -> 0
    }
    while (true) {
        // No frame is asked for while there is nowhere to go, so the page still counts as idle.
        snapshotFlow { way() }.first { it != 0 }
        var then = withFrameNanos { it }
        while (way() != 0) {
            val now = withFrameNanos { it }
            val step = pace * (now - then) / 1e9f
            then = now
            val way = way()
            val from = layoutInfo.visibleItemsInfo.firstOrNull { it.key == key } ?: continue
            // Its slot out of the viewport would be disposed, and the drag with it.
            val room = if (way > 0) from.offset + from.size - 1 else end - from.offset - 1
            dispatchRawDelta(way * min(step, max(room, 0).toFloat()))
            val items = layoutInfo.visibleItemsInfo
            val held = items.firstOrNull { it.key == key } ?: continue
            val y = finger().coerceIn(0f, end - 1f)
            val over = items.firstOrNull { y < it.offset + it.size } ?: items.last()
            val reach = if (way > 0) {
                items.asReversed().filter { it.index in held.index + 1..over.index }
            } else {
                items.filter { it.index in over.index..<held.index }
            }
            trade(held, reach, past)
        }
    }
}

// Swaps the held row with the first of `to` that takes it, the list staying where it is.
private fun LazyListState.trade(from: LazyListItemInfo, to: List<LazyListItemInfo>, past: (LazyListItemInfo, LazyListItemInfo) -> Boolean) {
    val first = firstVisibleItemIndex
    val offset = firstVisibleItemScrollOffset
    val taken = to.firstOrNull { past(from, it) } ?: return
    if (from.index == first || taken.index == first) requestScrollToItem(first, offset)
}

// A release mid-scroll can leave the slot past an edge, where the row would settle out of sight.
internal suspend fun LazyListState.reveal(key: Any, index: Int, navBar: Int) {
    withFrameNanos {}
    withFrameNanos {}
    val item = layoutInfo.visibleItemsInfo.firstOrNull { it.key == key }
    if (item == null) {
        if (index >= 0) animateScrollToItem(index)
        return
    }
    val over = item.offset + item.size - (layoutInfo.viewportEndOffset - navBar)
    if (item.offset < 0) animateScrollBy(item.offset.toFloat()) else if (over > 0) animateScrollBy(min(over, item.offset).toFloat())
}

private fun LayoutCoordinates?.topIn(area: LayoutCoordinates?): Float? =
    if (this == null || area == null || !isAttached || !area.isAttached) null else area.localPositionOf(this, Offset.Zero).y

private fun LazyListState.takePast(key: Any, row: LayoutCoordinates?, area: LayoutCoordinates?, past: (LazyListItemInfo, LazyListItemInfo) -> Boolean) {
    val y = row.topIn(area) ?: return
    val items = layoutInfo.visibleItemsInfo
    val from = items.firstOrNull { it.key == key } ?: return
    val center = y + row!!.size.height / 2f + layoutInfo.viewportStartOffset
    val beyond = { to: LazyListItemInfo -> center - (to.offset + to.size / 2f) }
    val ends = when {
        !canScrollBackward -> items.filter { it.index < from.index && beyond(it) < 0 }
        else -> emptyList()
    } + when {
        !canScrollForward -> items.asReversed().filter { it.index > from.index && beyond(it) > 0 }
        else -> emptyList()
    }
    trade(from, ends, past)
}
