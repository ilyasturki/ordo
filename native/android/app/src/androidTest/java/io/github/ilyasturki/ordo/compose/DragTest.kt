package io.github.ilyasturki.ordo.compose

import android.graphics.Rect
import android.os.SystemClock
import android.view.MotionEvent
import androidx.test.ext.junit.runners.AndroidJUnit4
import io.github.ilyasturki.ordo.compose.model.Filter
import io.github.ilyasturki.ordo.compose.model.Status
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

private val OPEN = Filter(statuses = setOf(Status.TODO, Status.IN_PROGRESS))

// Drags on drag.json.
@RunWith(AndroidJUnit4::class)
class DragTest : FingerTest("drag.json") {
    private fun titles(category: String) = project.categories.first { it.name == category }.tasks.filter { it.parentId == "" }.map { it.title }

    private fun waitFor(category: String, want: List<String>) {
        val until = SystemClock.uptimeMillis() + 20_000
        while (titles(category) != want && SystemClock.uptimeMillis() < until) Thread.sleep(100)
        assertEquals(want, titles(category))
    }

    // A long press on the row, a slow move of dy, then a hold of the trembling finger before the release.
    private fun drag(title: String, dy: Float, hold: Long = 600, held: () -> Unit = {}) {
        val at = bounds(title)
        val x = at.exactCenterX()
        val from = at.exactCenterY()
        touch(MotionEvent.ACTION_DOWN, x, from)
        Thread.sleep(800)
        slide(x, from, from + dy, steps = 20, pause = 30)
        val until = SystemClock.uptimeMillis() + hold
        var i = 0
        while (SystemClock.uptimeMillis() < until) {
            touch(MotionEvent.ACTION_MOVE, x, from + dy + if (i++ % 2 == 0) 1f else -1f)
            Thread.sleep(50)
        }
        try {
            held()
        } finally {
            touch(MotionEvent.ACTION_UP, x, from + dy)
        }
    }

    // A long press, then moves at a touchscreen's pace that bring the row's centre onto the line's, and the
    // finger lifted at once: none waits for the app, so the last moves reach it with the release.
    private fun flick(title: String, onto: String) {
        val at = bounds(title)
        val x = at.exactCenterX()
        val from = at.exactCenterY()
        val to = bounds(onto).exactCenterY()
        touch(MotionEvent.ACTION_DOWN, x, from)
        Thread.sleep(800)
        for (i in 1..4) {
            touch(MotionEvent.ACTION_MOVE, x, from + (to - from) * i / 4, wait = false)
            Thread.sleep(8)
        }
        touch(MotionEvent.ACTION_UP, x, to, wait = false)
    }

    private fun filter(filter: Filter) {
        runBlocking { engine.setFilter(PID, filter) }
        waitFor("the filter applies") { onScreen("Done · 2 hidden") }
    }

    private val screen get() = ins.targetContext.resources.displayMetrics

    // Slow and still before the release, so the list stops where the finger does.
    private fun scrollBy(dy: Float) {
        val x = screen.widthPixels / 2f
        val from = screen.heightPixels * 0.8f
        touch(MotionEvent.ACTION_DOWN, x, from)
        slide(x, from, from - dy, steps = 40, pause = 30)
        Thread.sleep(500)
        touch(MotionEvent.ACTION_UP, x, from - dy)
        Thread.sleep(500)
    }

    // Scrolls until the header starts the list, where the first one started.
    private fun bringToTop(header: String) {
        val top = bounds("Inbox").top
        while (!onScreen(header)) scrollBy(screen.heightPixels * 0.3f)
        scrollBy((bounds(header).top - top).toFloat())
    }

    @Test
    fun aRowDroppedAboveASectionLineLandsBeforeTheSection() {
        filter(OPEN)
        assertFalse(onScreen("Done"))
        drag("Call the bank", bounds("Done · 2 hidden").exactCenterY() - bounds("Call the bank").exactCenterY())
        waitFor("Inbox", listOf("Plan the trip", "Call the bank", "Done", "Book the ferry", "Pack the bags", "Next", "Renew passport"))
        Thread.sleep(500)
        assertTrue("the section stays collapsed under the row", bounds("Call the bank").bottom <= bounds("Done · 2 hidden").top)
    }

    @Test
    fun aRowDroppedUnderASectionLineLandsLastInTheSection() {
        filter(OPEN)
        drag("Call the bank", bounds("Next").exactCenterY() - bounds("Call the bank").exactCenterY())
        waitFor("Inbox", listOf("Plan the trip", "Done", "Book the ferry", "Pack the bags", "Call the bank", "Next", "Renew passport"))
        waitFor("the section's other rows go to the category's count") { onScreen("2 hidden by the filter") }
        assertFalse(onScreen("Done · 2 hidden"))
        assertTrue("the separator shows over the row", bounds("Done").bottom <= bounds("Call the bank").top)
    }

    @Test
    fun aSectionLineDraggedMovesItsSeparatorAlone() {
        filter(OPEN)
        drag("Done · 2 hidden", bounds("Next").exactCenterY() - bounds("Done · 2 hidden").exactCenterY())
        waitFor("Inbox", listOf("Plan the trip", "Book the ferry", "Pack the bags", "Next", "Done", "Call the bank", "Renew passport"))
        waitFor("its rows stay behind, counted") { onScreen("2 hidden by the filter") }
        assertTrue("the emptied section's separator draws as a separator row", rows("Next").isNotEmpty())
    }

    @Test
    fun aRowMovedLastInACategoryLeavesItsHiddenTailHidden() {
        filter(OPEN)
        drag("Write the report", bounds("Review the slides").exactCenterY() - bounds("Write the report").exactCenterY())
        waitFor("Work", listOf("Review the slides", "Write the report", "Later", "Old ticket", "Older ticket"))
        Thread.sleep(500)
        assertTrue("the section stays collapsed", onScreen("Later · 2 hidden"))
    }

    @Test
    fun aRowDraggedUpAcrossAHeaderStaysAboveTheHiddenLine() {
        filter(OPEN)
        bringToTop("Shapes")
        val row = bounds("Book 1")
        drag("Book 1", bounds("Reading").exactCenterY() - row.top - row.height() * 0.15f)
        waitFor("Shapes", listOf("Head", "Old one", "Mid", "A note", "Gone", "Tail", "Kept", "Last", "Sub", "Book 1"))
        Thread.sleep(500)
        val landed = bounds("Book 1")
        assertTrue("under the note's rows", bounds("Sub task").bottom <= landed.top)
        val hidden = rows("3 hidden by the filter").map { n -> Rect().also(n::getBoundsInScreen) }.filter { !it.isEmpty && it.top >= landed.bottom }.minBy { it.top }
        assertTrue(hidden.bottom <= bounds("Reading").top)
    }

    @Test
    fun aRowDraggedJustIntoAnEmptyCategoryAboveStaysThere() {
        bringToTop("Work")
        val row = bounds("Fix the sink")
        drag("Fix the sink", bounds("Home").exactCenterY() - row.top - row.height() * 0.15f, hold = 1_500)
        waitFor("Empty", listOf("Fix the sink"))
        assertEquals(listOf("Paint the door", "Mow the lawn", "Clean the gutter"), titles("Home"))
    }

    @Test
    fun underAFilterARowDraggedJustIntoAnEmptyCategoryAboveStaysThere() {
        filter(OPEN)
        val row = bounds("Fix the sink")
        drag("Fix the sink", bounds("Home").exactCenterY() - row.top - row.height() * 0.15f, hold = 1_500)
        waitFor("Empty", listOf("Fix the sink"))
    }

    @Test
    fun underAFilterARowDraggedUpThroughAnEmptyCategoryLeavesItsNoTasksLine() {
        filter(OPEN)
        val row = bounds("Fix the sink")
        drag("Fix the sink", bounds("Empty").exactCenterY() - row.top - row.height() * 0.15f, hold = 1_500) {
            val empty = bounds("Empty")
            val below = rows("No tasks", untappable = true).map { n -> Rect().also(n::getBoundsInScreen) }.filter { !it.isEmpty && it.top >= empty.bottom }
            assertTrue("Empty keeps its No tasks line", below.any { it.top < empty.bottom + empty.height() })
        }
        waitFor("Work", listOf("Write the report", "Review the slides", "Later", "Old ticket", "Older ticket", "Fix the sink"))
        waitFor("the separator shows over the row") { onScreen("Later") }
        assertTrue(bounds("Later").bottom <= bounds("Fix the sink").top)
    }

    @Test
    fun aFlickedRowLandsWhereItIsLetGo() {
        flick("Renew passport", onto = "Book the ferry")
        waitFor("Inbox", listOf("Plan the trip", "Done", "Renew passport", "Book the ferry", "Pack the bags", "Next", "Call the bank"))
    }

    @Test
    fun underAFilterARowFlickedAcrossAHeaderLandsWhereItIsLetGo() {
        filter(OPEN)
        flick("Write the report", onto = "Renew passport")
        waitFor("Inbox", listOf("Plan the trip", "Done", "Book the ferry", "Pack the bags", "Next", "Call the bank", "Write the report", "Renew passport"))
    }

    @Test
    fun aRowFlickedUpAScrolledListLandsWhereItIsLetGo() {
        bringToTop("Reading")
        flick("Book 10", onto = "Book 4")
        waitFor("Reading", (listOf(1, 2, 3, 10) + (4..9) + listOf(11, 12)).map { "Book $it" })
    }
}
