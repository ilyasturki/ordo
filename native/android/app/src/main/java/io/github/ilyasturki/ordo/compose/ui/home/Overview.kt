package io.github.ilyasturki.ordo.compose.ui.home

import androidx.compose.animation.core.animate
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.calculateCentroid
import androidx.compose.foundation.gestures.calculatePan
import androidx.compose.foundation.gestures.calculateZoom
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.wrapContentSize
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.isSpecified
import androidx.compose.ui.graphics.TransformOrigin
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.input.pointer.PointerEventPass
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.input.pointer.positionChange
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.customActions
import androidx.compose.ui.semantics.CustomAccessibilityAction
import androidx.compose.ui.semantics.onClick
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.gestures.waitForUpOrCancellation
import io.github.ilyasturki.ordo.compose.model.Filter
import io.github.ilyasturki.ordo.compose.model.Ops
import io.github.ilyasturki.ordo.compose.model.Overview
import io.github.ilyasturki.ordo.compose.model.Project
import io.github.ilyasturki.ordo.compose.model.Task
import io.github.ilyasturki.ordo.compose.ui.Icons
import io.github.ilyasturki.ordo.compose.ui.LocalAppScope
import io.github.ilyasturki.ordo.compose.ui.LocalEngine
import io.github.ilyasturki.ordo.compose.ui.rememberFeedback
import kotlinx.coroutines.launch
import kotlinx.coroutines.Job

private enum class Phase { TAP, PAN, HOLD }

// A row lifted by a long press: where the finger is, in canvas dp.
private data class Lift(val item: Overview.Item, val from: String, val at: Offset)

private data class Tap(val at: Offset, val time: Long, val cat: String)

// The canvas's scale (1 is the list's own) and where its top left sits, in pixels.
private data class Tr(val scale: Float, val x: Float, val y: Float)

private fun statusWords(task: Task) = when {
    task.separator -> "Section"
    task.note -> "Note"
    task.status == "completed" -> "Done"
    task.status == "cancelled" -> "Cancelled"
    task.status == "in_progress" -> "In progress"
    else -> "To do"
}

// Every column of the project on one canvas, opening zoomed out to fit; a pinch brings it to the list's scale.
@Composable
fun OverviewPage(
    pid: String,
    project: Project,
    filter: Filter,
    onOpen: (taskId: String) -> Unit,
    onList: (groupId: String) -> Unit,
    onSight: (groupId: String) -> Unit,
    modifier: Modifier = Modifier,
) {
    val engine = LocalEngine.current
    val appScope = LocalAppScope.current
    val scope = rememberCoroutineScope()
    val feedback = rememberFeedback()
    val density = LocalDensity.current.density
    val layout = remember(project, filter) { Overview.layout(project, filter) }
    val latest = rememberUpdatedState(layout)
    val openRow = rememberUpdatedState(onOpen)
    val openList = rememberUpdatedState(onList)
    val spec = MaterialTheme.motionScheme.defaultSpatialSpec<Float>()

    BoxWithConstraints(modifier.fillMaxSize().background(MaterialTheme.colorScheme.surface).clipToBounds()) {
        val width = constraints.maxWidth.toFloat()
        val height = constraints.maxHeight.toFloat()
        val fit = Overview.fit(width / density, layout)
        val fitNow = rememberUpdatedState(fit)
        var tr by remember { mutableStateOf(Tr(fit, 0f, 0f)) }
        var lift by remember { mutableStateOf<Lift?>(null) }
        var anim by remember { mutableStateOf<Job?>(null) }

        // A scale between the fit and the list's own, the canvas kept in view.
        fun fitted(s: Float, x: Float, y: Float): Tr {
            val k = Overview.clampScale(s, fitNow.value)
            val l = latest.value
            return Tr(
                k,
                Overview.clampOffset(x, width, l.width * density * k, 1f, true),
                Overview.clampOffset(y, height, l.height * density * k, 1f, false),
            )
        }

        LaunchedEffect(fit, layout.width, layout.height, width, height) {
            tr = fitted(maxOf(tr.scale, fit), tr.x, tr.y)
        }

        val sighted = rememberUpdatedState(onSight)
        LaunchedEffect(layout, width, height) {
            snapshotFlow { tr }.collect { t ->
                val px = density * t.scale
                sighted.value(Overview.firstNote(layout, -t.x / px, -t.y / px, width / px, height / px))
            }
        }

        fun animateTo(to: Tr) {
            anim?.cancel()
            val from = tr
            anim = scope.launch {
                animate(0f, 1f, animationSpec = spec) { p, _ ->
                    tr = Tr(from.scale + (to.scale - from.scale) * p, from.x + (to.x - from.x) * p, from.y + (to.y - from.y) * p)
                }
            }
        }

        fun zoomOnto(column: Overview.Column) {
            val (s, x, y) = Overview.onto(column, width / density, fitNow.value)
            animateTo(fitted(s, x * density, y * density))
        }

        fun canvasAt(p: Offset) = Offset((p.x - tr.x) / tr.scale / density, (p.y - tr.y) / tr.scale / density)

        fun drop(l: Lift) {
            val target = latest.value.columnAt(l.at.x, l.at.y)?.takeIf { it.cat.id != l.from }
            if (target == null) {
                feedback.reject()
                return
            }
            feedback.commit()
            val op = Ops.place(l.item.task.id, target.cat.id, if (target.cat.loose) target.cat.next else "")
            appScope.launch { engine.edit(pid, op) }
        }

        Box(
            Modifier
                .fillMaxSize()
                .testTag("overview")
                .pointerInput(width, height, density) {
                    var last: Tap? = null
                    awaitEachGesture {
                        val down = awaitFirstDown(requireUnconsumed = false)
                        anim?.cancel()
                        val slop = viewConfiguration.touchSlop
                        val phase = withTimeoutOrNull(viewConfiguration.longPressTimeoutMillis) {
                            var out: Phase? = null
                            while (out == null) {
                                val ev = awaitPointerEvent()
                                val c = ev.changes.firstOrNull { it.id == down.id }
                                out = when {
                                    ev.changes.count { it.pressed } > 1 -> Phase.PAN
                                    c == null || c.isConsumed || !c.pressed -> Phase.TAP
                                    (c.position - down.position).getDistance() > slop -> Phase.PAN
                                    else -> null
                                }
                            }
                            out
                        } ?: Phase.HOLD
                        when (phase) {
                            Phase.TAP -> {
                                val at = down.position
                                val before = last
                                last = null
                                // The first tap may have moved the canvas: the second one is told apart by where and when, not by what it lands on.
                                if (before != null && (at - before.at).getDistance() < slop * 4 && down.uptimeMillis - before.time < viewConfiguration.doubleTapTimeoutMillis) {
                                    openList.value(before.cat)
                                } else {
                                    val p = canvasAt(at)
                                    val col = latest.value.columnAt(p.x, p.y)
                                    val item = col?.itemAt(p.y)
                                    when {
                                        col == null -> {}
                                        item != null -> if (tr.scale >= Overview.OPENS) openRow.value(item.task.id) else zoomOnto(col)
                                        else -> {
                                            last = Tap(at, down.uptimeMillis, col.cat.id)
                                            if (tr.scale < Overview.OPENS) zoomOnto(col)
                                        }
                                    }
                                }
                            }
                            Phase.PAN -> {
                                last = null
                                do {
                                    val ev = awaitPointerEvent()
                                    val pressed = ev.changes.count { it.pressed }
                                    if (pressed == 0) break
                                    val zoom = if (pressed > 1) ev.calculateZoom() else 1f
                                    val pan = ev.calculatePan()
                                    val centre = ev.calculateCentroid(useCurrent = false)
                                    if (centre.isSpecified) {
                                        val k = Overview.clampScale(tr.scale * zoom, fitNow.value) / tr.scale
                                        tr = fitted(tr.scale * k, centre.x - (centre.x - tr.x) * k + pan.x, centre.y - (centre.y - tr.y) * k + pan.y)
                                    }
                                    ev.changes.forEach { if (it.positionChange() != Offset.Zero) it.consume() }
                                } while (true)
                            }
                            Phase.HOLD -> {
                                last = null
                                val p = canvasAt(down.position)
                                val col = latest.value.columnAt(p.x, p.y)
                                val item = col?.itemAt(p.y)
                                if (col == null || item == null) {
                                    waitForUpOrCancellation()
                                } else {
                                    feedback.hold()
                                    lift = Lift(item, col.cat.id, p)
                                    do {
                                        val ev = awaitPointerEvent()
                                        val c = ev.changes.firstOrNull { it.id == down.id }
                                        if (c == null || !c.pressed) {
                                            if (c != null) lift?.let(::drop)
                                            break
                                        }
                                        lift = lift?.copy(at = canvasAt(c.position))
                                        c.consume()
                                    } while (true)
                                    lift = null
                                }
                            }
                        }
                    }
                },
        ) {
            val l = lift
            Box(
                Modifier
                    .wrapContentSize(Alignment.TopStart, unbounded = true)
                    .size(layout.width.dp, layout.height.dp)
                    .graphicsLayer {
                        transformOrigin = TransformOrigin(0f, 0f)
                        scaleX = tr.scale
                        scaleY = tr.scale
                        translationX = tr.x
                        translationY = tr.y
                    },
            ) {
                for (col in layout.columns) {
                    ColumnCard(
                        col,
                        target = l != null && l.from != col.cat.id && col.contains(l.at.x, l.at.y),
                        onZoom = { zoomOnto(col) },
                        onList = { openList.value(col.cat.id) },
                        onOpen = { openRow.value(it) },
                    )
                }
                if (l != null) {
                    Box(
                        Modifier
                            .offset((l.at.x - Overview.COLUMN / 2).dp, (l.at.y - Overview.ROW / 2).dp)
                            .size(Overview.COLUMN.dp, Overview.ROW.dp)
                            .shadow(6.dp, RoundedCornerShape(8.dp))
                            .background(MaterialTheme.colorScheme.surfaceContainerHighest, RoundedCornerShape(8.dp))
                            .clearAndSetSemantics {},
                    ) { OverviewRow(l.item) }
                }
            }
        }
    }
}

@Composable
private fun ColumnCard(col: Overview.Column, target: Boolean, onZoom: () -> Unit, onList: () -> Unit, onOpen: (String) -> Unit) {
    val scheme = MaterialTheme.colorScheme
    val shape = RoundedCornerShape(12.dp)
    val name = col.cat.name
    Box(
        Modifier
            .offset(col.x.dp, col.y.dp)
            .size(Overview.COLUMN.dp, col.height.dp)
            .background(scheme.surfaceContainer, shape)
            .then(if (target) Modifier.border(2.dp, scheme.primary, shape) else Modifier)
            .semantics {
                contentDescription = "$name, ${col.tasks} tasks"
                onClick("Zoom in") { onZoom(); true }
                customActions = listOf(CustomAccessibilityAction("Show in the list") { onList(); true })
            },
    ) {
        Row(Modifier.height(Overview.HEADER.dp).padding(horizontal = 12.dp).clearAndSetSemantics {}, verticalAlignment = Alignment.CenterVertically) {
            if (col.cat.pinned) {
                Icon(Icons.Pin, null, Modifier.size(14.dp), tint = scheme.onSurfaceVariant)
            }
            Text(
                name,
                style = MaterialTheme.typography.titleSmall,
                fontWeight = FontWeight.SemiBold,
                color = if (col.cat.loose) scheme.onSurfaceVariant else scheme.onSurface,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier.padding(start = if (col.cat.pinned) 4.dp else 0.dp),
            )
        }
        for ((i, item) in col.items.withIndex()) {
            Box(
                Modifier
                    .offset(0.dp, (Overview.HEADER + i * Overview.ROW).dp)
                    .size(Overview.COLUMN.dp, Overview.ROW.dp)
                    .semantics {
                        contentDescription = "${item.task.title}, ${statusWords(item.task)}"
                        onClick("Open") { onOpen(item.task.id); true }
                    },
            ) { OverviewRow(item) }
        }
    }
}

@Composable
private fun OverviewRow(item: Overview.Item) {
    val scheme = MaterialTheme.colorScheme
    val t = item.task
    val muted = t.note || t.finished || t.separator
    Row(
        Modifier.fillMaxSize().padding(start = (12 + item.depth * 12).dp, end = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        when {
            t.separator -> Box(Modifier.size(width = 10.dp, height = 1.dp).background(scheme.outline))
            t.note -> Box(Modifier.size(width = 10.dp, height = 2.dp).background(scheme.onSurfaceVariant, androidx.compose.foundation.shape.CircleShape))
            else -> Icon(Icons.status(t.status), null, Modifier.size(16.dp), tint = if (t.finished) scheme.onSurfaceVariant else scheme.primary)
        }
        Text(
            t.title,
            style = MaterialTheme.typography.bodyMedium,
            color = if (muted) scheme.onSurfaceVariant else scheme.onSurface,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
            modifier = Modifier.padding(start = 8.dp),
        )
    }
}

// A second finger coming in and closing on the first fires once; nothing is consumed, so the list keeps its touch.
fun Modifier.pinchIn(onPinch: () -> Unit): Modifier = pointerInput(Unit) {
    awaitEachGesture {
        awaitFirstDown(requireUnconsumed = false, pass = PointerEventPass.Initial)
        var start = 0f
        do {
            val ev = awaitPointerEvent(PointerEventPass.Initial)
            val down = ev.changes.filter { it.pressed }
            if (down.size == 2) {
                val gap = (down[0].position - down[1].position).getDistance()
                if (start == 0f) start = gap
                else if (gap < start * 0.75f) {
                    onPinch()
                    break
                }
            }
        } while (ev.changes.any { it.pressed })
    }
}
