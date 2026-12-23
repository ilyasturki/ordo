package io.github.ilyasturki.ordo.compose.model

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class OverviewTest {
    private fun row(id: String, parent: String = "", kind: String = "") =
        """{"id":"$id","title":"T $id","status":"todo","kind":"$kind","parent_id":"$parent"}"""

    private fun project(vararg rows: String) = Project.parse("""{"schema":6,"id":"p","name":"P","tasks":[${rows.joinToString(",")}]}""")

    // Four notes, the second one empty, and a loose task after them.
    private val four = project(
        row("n1", kind = "note"), row("a", "n1"), row("b", "a"),
        row("n2", kind = "note"),
        row("n3", kind = "note"), row("c", "n3"),
        row("n4", kind = "note"), row("d", "n4"),
        row("t"),
    )

    @Test
    fun columnsFollowTheGroupsThatShowRowsInBandsOfThree() {
        val l = Overview.layout(four, Filter.NONE)
        assertEquals(listOf("n1", "n3", "n4", "loose-t"), l.columns.map { it.cat.id })
        assertEquals(listOf(3, 1), l.columns.groupBy { it.y }.values.map { it.size })
        assertEquals(listOf(0, 1, 2), l.columns.take(3).map { ((it.x - Overview.PAD) / (Overview.COLUMN + Overview.GAP)).toInt() })
        assertEquals(l.columns[0].x, l.columns[3].x, 0f)
        assertTrue(l.columns[3].y > l.columns[0].y + l.columns[0].height)
    }

    @Test
    fun aColumnListsItsRowsAtTheirDepth() {
        val col = Overview.layout(four, Filter.NONE).columns.first()
        assertEquals(listOf("a" to 0, "b" to 1), col.items.map { it.task.id to it.depth })
        assertEquals(Overview.HEADER + 2 * Overview.ROW + Overview.INSET, col.height, 0f)
    }

    @Test
    fun theFirstNoteOnScreenSkipsThoseScrolledAway() {
        val l = Overview.layout(four, Filter.NONE)
        val notes = l.columns.filter { !it.cat.loose }
        assertEquals(notes.first().cat.id, Overview.firstNote(l, 0f, 0f, l.width, l.height))
        val last = notes.last()
        assertEquals(last.cat.id, Overview.firstNote(l, last.x, last.y, Overview.COLUMN, last.height))
        assertEquals(notes.first().cat.id, Overview.firstNote(l, l.width * 2, l.height * 2, 10f, 10f))
    }

    @Test
    fun aPointFindsItsColumnAndRow() {
        val l = Overview.layout(four, Filter.NONE)
        val col = l.columns[1]
        val inside = col.y + Overview.HEADER + 4f
        assertEquals(col, l.columnAt(col.x + 5, inside))
        assertEquals("c", col.itemAt(inside)?.task?.id)
        assertNull(col.itemAt(col.y + 5))
        assertNull(l.columnAt(col.x + Overview.COLUMN + 1, inside))
    }

    @Test
    fun aFilterThatHidesACategoryDropsItsColumn() {
        val only = Filter(categories = setOf("n3"))
        assertEquals(listOf("n3"), Overview.layout(four, only).columns.map { it.cat.id })
    }

    @Test
    fun theFitShowsEveryColumnAndNeverEnlargesPastTheList() {
        val l = Overview.layout(four, Filter.NONE)
        assertEquals(1f, Overview.fit(5_000f, l), 0f)
        val fit = Overview.fit(411f, l)
        assertEquals(411f / l.width, fit, 1e-6f)
        assertEquals(fit, Overview.clampScale(0.1f, fit), 0f)
        assertEquals(1f, Overview.clampScale(3f, fit), 0f)
    }

    @Test
    fun theCanvasStaysInViewAndCentresWhenItIsSmallerThanTheScreen() {
        assertEquals(50f, Overview.clampOffset(0f, 500f, 400f, 1f, true), 0f)
        assertEquals(0f, Overview.clampOffset(30f, 500f, 400f, 1f, false), 0f)
        assertEquals(-100f, Overview.clampOffset(-300f, 500f, 600f, 1f, true), 0f)
        assertEquals(0f, Overview.clampOffset(40f, 500f, 600f, 1f, true), 0f)
    }

    @Test
    fun zoomingOntoAColumnCentresItAtTheListsScaleOnAPhone() {
        val l = Overview.layout(four, Filter.NONE)
        val fit = Overview.fit(411f, l)
        val col = l.columns[2]
        val (s, x, _) = Overview.onto(col, 411f, fit)
        assertEquals(1f, s, 0f)
        assertEquals((411f - Overview.COLUMN) / 2, col.x * s + x, 0.01f)
        assertTrue(s >= Overview.OPENS)
    }
}
