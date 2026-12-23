package io.github.ilyasturki.ordo.compose.model

import kotlin.math.floor
import kotlin.math.max
import kotlin.math.min

// The overview of a project: a column per group that shows rows, in bands of three, on a canvas measured in dp at the scale of the list.
object Overview {
    const val BAND = 3
    const val COLUMN = 280f
    const val GAP = 12f
    const val PAD = 12f
    const val HEADER = 44f
    const val ROW = 36f
    const val INSET = 8f

    // At this scale and above a tap opens a row; below it, a tap zooms onto its column.
    const val OPENS = 0.8f

    data class Item(val task: Task, val depth: Int)

    data class Column(val cat: Category, val items: List<Item>, val x: Float, val y: Float) {
        val height: Float get() = HEADER + items.size * ROW + INSET
        val tasks: Int get() = items.count { !it.task.line }

        fun contains(px: Float, py: Float) = px >= x && px < x + COLUMN && py >= y && py < y + height

        // The row under py, null over the header and below the last row.
        fun itemAt(py: Float): Item? {
            val i = floor((py - y - HEADER) / ROW).toInt()
            return if (py - y >= HEADER) items.getOrNull(i) else null
        }
    }

    data class Layout(val columns: List<Column>, val width: Float, val height: Float) {
        fun column(id: String) = columns.firstOrNull { it.cat.id == id }

        fun columnAt(px: Float, py: Float) = columns.firstOrNull { it.contains(px, py) }
    }

    // The first note with a part inside the viewport, given in canvas units; the first one when none is.
    fun firstNote(layout: Layout, left: Float, top: Float, width: Float, height: Float): String {
        val notes = layout.columns.filter { !it.cat.loose }
        val seen = notes.firstOrNull { it.x < left + width && it.x + COLUMN > left && it.y < top + height && it.y + it.height > top }
        return (seen ?: notes.firstOrNull())?.cat?.id.orEmpty()
    }

    fun layout(project: Project, filter: Filter): Layout {
        val shown = project.categories.mapNotNull { cat ->
            if (!filter.categoryVisible(cat)) return@mapNotNull null
            val visible = Board.shownRows(cat, filter)
            val depths = Board.depths(cat.tasks)
            val items = cat.tasks.indices.filter { visible[it] }.map { Item(cat.tasks[it], depths[it]) }
            if (items.isEmpty()) null else cat to items
        }
        val across = min(BAND, shown.size).coerceAtLeast(1)
        val width = PAD * 2 + across * COLUMN + (across - 1) * GAP
        val columns = ArrayList<Column>()
        var y = PAD
        for (band in shown.chunked(BAND)) {
            val placed = band.mapIndexed { k, (cat, items) -> Column(cat, items, PAD + k * (COLUMN + GAP), y) }
            columns += placed
            y += placed.maxOf { it.height } + GAP
        }
        return Layout(columns, width, y - GAP + PAD)
    }

    // The scale that shows every column across the viewport, at most the list's own.
    fun fit(viewportWidth: Float, layout: Layout): Float = min(1f, viewportWidth / layout.width)

    fun clampScale(scale: Float, fit: Float) = scale.coerceIn(fit, max(fit, 1f))

    // An axis' translation: a canvas smaller than the viewport centres on it or stays at the start, a larger one keeps the viewport inside.
    fun clampOffset(offset: Float, viewport: Float, content: Float, scale: Float, centre: Boolean): Float {
        val size = content * scale
        return if (size <= viewport) (if (centre) (viewport - size) / 2 else 0f) else offset.coerceIn(viewport - size, 0f)
    }

    // The translation that puts the canvas point (px, py) under the viewport point (vx, vy) at scale.
    fun anchored(px: Float, vx: Float, scale: Float) = vx - px * scale

    // Where a column sits on screen once zoomed onto: centred across, its top at the viewport's.
    fun onto(column: Column, viewportWidth: Float, fit: Float): Triple<Float, Float, Float> {
        val scale = clampScale(viewportWidth / (COLUMN + 2 * PAD), fit)
        return Triple(scale, (viewportWidth - COLUMN * scale) / 2 - column.x * scale, -(column.y - PAD) * scale)
    }
}
