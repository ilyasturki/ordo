package io.github.ilyasturki.ordo.compose

import android.view.MotionEvent
import androidx.test.ext.junit.runners.AndroidJUnit4
import io.github.ilyasturki.ordo.compose.model.Ops
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import kotlin.math.abs

private const val RENEW = "Renew the ferry pass"
private const val CALL = "Call the garage about the roof rack"
private const val SYNC = "Sync after a restart"
private const val WRITE = "Write the release post"
private const val CHARGER = "Buy a second charger"

// A top-level row dragged on toplevel.json: it never drops into a note.
@RunWith(AndroidJUnit4::class)
class TopLevelDragTest : FingerTest("toplevel.json") {
    private val start = listOf(RENEW, CALL, "v1.2", WRITE, "—", CHARGER, "Ideas", "Later")

    private fun tops() = project.tops.map { if (it.separator && it.title == "") "—" else it.title }

    private fun under(note: String) = project.categories.first { it.name == note }.tasks.size

    private fun awaitTops(expected: List<String>) {
        runCatching { waitFor("saved") { tops() == expected } }
        assertEquals(expected, tops())
    }

    // Lifts the row and takes it up or down far enough for the notes to close; answers where the finger is.
    private fun lift(title: String, toward: Float): Pair<Float, Float> {
        val at = bounds(title)
        val x = at.exactCenterX()
        val from = at.exactCenterY()
        touch(MotionEvent.ACTION_DOWN, x, from)
        Thread.sleep(800)
        val to = from + toward * at.height() * 0.6f
        slide(x, from, to, steps = 6, pause = 30)
        waitFor("the notes close") { !onScreen(SYNC) }
        Thread.sleep(300)
        return x to to
    }

    private fun carry(x: Float, from: Float, to: Float) {
        slide(x, from, to, steps = 30, pause = 30)
        Thread.sleep(600)
    }

    private fun release(x: Float, y: Float) {
        touch(MotionEvent.ACTION_UP, x, y)
        Thread.sleep(500)
    }

    private fun under(title: String, finger: Float) {
        val row = bounds(title)
        assertTrue("$title is under the finger: $row, $finger", abs(row.exactCenterY() - finger) < row.height())
    }

    @Test
    fun aTaskDraggedPastANoteLandsBelowItWhileTheNotesAreTitlesAlone() {
        val (x, y) = lift(RENEW, 1f)
        val to = bounds("v1.2").exactCenterY() + bounds(RENEW).height() * 0.2f
        carry(x, y, to)
        under(RENEW, to)
        assertFalse(onScreen(SYNC))
        assertTrue("below v1.2's title", bounds("v1.2").bottom <= bounds(RENEW).top)
        assertTrue("above the next run", bounds(RENEW).bottom <= bounds(WRITE).top)
        release(x, to)
        awaitTops(listOf(CALL, "v1.2", RENEW) + start.drop(3))
        assertEquals(4, under("v1.2"))
        waitFor("it shows below the note's rows") { onScreen("Export keeps separators") && onScreen(RENEW) && bounds("Export keeps separators").bottom <= bounds(RENEW).top }
        assertTrue(bounds(RENEW).bottom <= bounds(WRITE).top)
    }

    @Test
    fun aTaskDraggedUpPastANoteLandsBetweenTheRunAndTheNote() {
        val (x, y) = lift(WRITE, -1f)
        val to = bounds("v1.2").exactCenterY() - bounds(WRITE).height() * 0.2f
        carry(x, y, to)
        under(WRITE, to)
        assertTrue(bounds(CALL).bottom <= bounds(WRITE).top && bounds(WRITE).bottom <= bounds("v1.2").top)
        release(x, to)
        awaitTops(listOf(RENEW, CALL, WRITE, "v1.2") + start.drop(4))
        assertEquals(4, under("v1.2"))
    }

    @Test
    fun aTaskGoesAboveTheFirstNote() {
        runBlocking {
            for (title in listOf(RENEW, CALL)) engine.edit(PID, Ops.delete(project.tops.first { it.title == title }.id))
        }
        waitFor("v1.2 leads") { tops().first() == "v1.2" && !onScreen(CALL) }
        val (x, y) = lift(CHARGER, -1f)
        val to = bounds("v1.2").exactCenterY() - bounds(CHARGER).height() * 0.3f
        carry(x, y, to)
        under(CHARGER, to)
        assertTrue(bounds(CHARGER).bottom <= bounds("v1.2").top)
        release(x, to)
        awaitTops(listOf(CHARGER, "v1.2", WRITE, "—", "Ideas", "Later"))
    }

    @Test
    fun aTaskCrossesANoteLongerThanTheScreenToTheVeryEnd() {
        val note = project.categories.first { it.name == "v1.2" }.id
        runBlocking { for (i in 1..40) engine.edit(PID, Ops.add(note, "TEST $i")) }
        waitFor("the rows are in") { under("v1.2") == 44 }
        val (x, y) = lift(RENEW, 1f)
        val to = bounds("Later").exactCenterY() + bounds(RENEW).height() * 1.5f
        carry(x, y, to)
        under(RENEW, to)
        assertTrue(bounds("Later").bottom <= bounds(RENEW).top)
        release(x, to)
        awaitTops(start.drop(1) + RENEW)
        assertEquals(44, under("v1.2"))
    }

    @Test
    fun aTaskBroughtBackStaysWhereItWas() {
        val (x, y) = lift(CALL, 1f)
        val down = bounds("Ideas").exactCenterY()
        carry(x, y, down)
        carry(x, down, y - bounds(CALL).height() * 0.5f)
        carry(x, y - bounds(CALL).height() * 0.5f, y - bounds(CALL).height() * 0.6f)
        release(x, y - bounds(CALL).height() * 0.6f)
        Thread.sleep(1_000)
        assertEquals(start, tops())
    }

    @Test
    fun aSidewaysMoveSetsADepthAndLeavesTheNotesOpen() {
        val at = bounds(CALL)
        val x = at.exactCenterX()
        val y = at.exactCenterY()
        touch(MotionEvent.ACTION_DOWN, x, y)
        Thread.sleep(800)
        val to = x + at.height()
        for (i in 1..10) {
            touch(MotionEvent.ACTION_MOVE, x + (to - x) * i / 10, y)
            Thread.sleep(30)
        }
        Thread.sleep(500)
        assertTrue(onScreen(SYNC))
        touch(MotionEvent.ACTION_UP, to, y)
        val renew = project.tops.first { it.title == RENEW }.id
        waitFor("it goes under the row above") { project.categories.first().tasks.any { it.title == CALL && it.parentId == renew } }
    }
}
