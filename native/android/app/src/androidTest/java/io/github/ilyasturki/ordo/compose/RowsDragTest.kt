package io.github.ilyasturki.ordo.compose

import android.graphics.Rect
import android.view.MotionEvent
import android.view.accessibility.AccessibilityNodeInfo
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.runner.lifecycle.ActivityLifecycleMonitorRegistry
import androidx.test.runner.lifecycle.Stage
import io.github.ilyasturki.ordo.compose.model.Ops
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

private const val PINNED = "Pinned first"
private const val BAR = "Ordo top-level rows"

private fun errand(i: Int) = "Errand %02d".format(i)

// A row held past an edge of the list, on rows.json: it stays in the list and lands where it was taken.
@RunWith(AndroidJUnit4::class)
class RowsDragTest : FingerTest("rows.json") {
    private val start = listOf(PINNED) + (1..28).map(::errand) + "Archive"

    private fun tops() = project.tops.map { it.title }

    private fun awaitTops(expected: List<String>) {
        runCatching { waitFor("saved") { tops() == expected } }
        assertEquals(expected, tops())
    }

    private fun node(match: (AccessibilityNodeInfo) -> Boolean): AccessibilityNodeInfo? {
        val next = ArrayDeque(listOfNotNull(ins.uiAutomation.rootInActiveWindow))
        while (next.isNotEmpty()) {
            val n = next.removeFirst()
            if (!n.refresh()) continue
            if (match(n)) return n
            for (i in 0 until n.childCount) n.getChild(i)?.let(next::add)
        }
        return null
    }

    private fun place(match: (AccessibilityNodeInfo) -> Boolean, what: String): Rect {
        waitFor("$what shows") { node(match) != null }
        return Rect().also { node(match)!!.getBoundsInScreen(it) }
    }

    private fun handle(title: String) = place({ it.contentDescription?.toString() == "Move $title" }, "the handle of $title")

    private fun text(text: String) = place({ it.text?.toString() == text }, text)

    private fun pitch() = text(errand(4)).centerY() - text(errand(3)).centerY()

    private fun tap(rect: Rect) {
        touch(MotionEvent.ACTION_DOWN, rect.exactCenterX(), rect.exactCenterY())
        touch(MotionEvent.ACTION_UP, rect.exactCenterX(), rect.exactCenterY())
        Thread.sleep(800)
    }

    // A tap on a window that isn't ready is lost.
    private fun openPage() {
        waitFor("the menu opens") {
            node { it.text?.toString() == "Top-level rows" } != null || run {
                tap(place({ it.contentDescription?.toString() == "More options" }, "the menu"))
                false
            }
        }
        tap(text("Top-level rows"))
        text(BAR)
    }

    private val screen get() = ins.targetContext.resources.displayMetrics.heightPixels

    private fun navTop(): Int {
        var top = 0
        ins.runOnMainSync {
            val view = ActivityLifecycleMonitorRegistry.getInstance().getActivitiesInStage(Stage.RESUMED).single().window.decorView
            val nav = ViewCompat.getRootWindowInsets(view)!!.getInsets(WindowInsetsCompat.Type.navigationBars())
            top = view.height - nav.bottom
        }
        return top
    }

    // Holds the handle and takes it to `to`, past the screen's edge or not, in `steps` moves.
    private fun hold(title: String, to: Float, steps: Int, rest: Long = 300): Float {
        val at = handle(title)
        val x = at.exactCenterX()
        touch(MotionEvent.ACTION_DOWN, x, at.exactCenterY())
        Thread.sleep(rest)
        slide(x, at.exactCenterY(), to, steps, pause = 30)
        return x
    }

    private fun release(x: Float, y: Float) {
        touch(MotionEvent.ACTION_UP, x, y)
        Thread.sleep(1_500)
    }

    // How far the lifted row's fill runs down the screen's edge, between `top` and `bottom`, ripple and all.
    // Read off the pixels, as a row held over another one leaves the accessibility tree.
    private fun lifted(top: Int, bottom: Int): Int {
        val shot = ins.uiAutomation.takeScreenshot()
        val column = (top until bottom).map { shot.getPixel(2, it) }
        shot.recycle()
        val page = column.groupingBy { it }.eachCount().maxBy { it.value }.key
        var run = 0
        return column.maxOf { if (it == page) 0.also { run = 0 } else ++run }
    }

    // Where the rows start, read off the first one before the list moves.
    private fun topOf(first: Rect) = first.centerY() - pitch() / 2

    // The whole row shows, sampled while the finger stays past an edge and the list scrolls under it.
    private fun staysIn(height: Int, top: Int, bottom: Int) {
        repeat(10) {
            val shown = lifted(top, bottom)
            assertTrue("the row shows whole: $shown of $height in $top..$bottom", shown >= height - 4)
            Thread.sleep(200)
        }
    }

    private fun fling(from: Float, to: Float) {
        val x = screen / 6f
        repeat(3) {
            touch(MotionEvent.ACTION_DOWN, x, screen * from)
            slide(x, screen * from, screen * to, steps = 4, pause = 10)
            touch(MotionEvent.ACTION_UP, x, screen * to)
            Thread.sleep(800)
        }
    }

    private fun toEnd() {
        fling(0.8f, 0.1f)
        text("Archive")
    }

    private fun movedTo(row: String, at: Int) = (start - row).toMutableList().apply { add(at, row) }

    @Test
    fun aRowHeldPastTheTopStaysUnderTheBarAndLandsUnderThePinnedOnes() {
        openPage()
        val bar = topOf(handle(PINNED))
        val height = pitch()
        val x = hold(errand(9), 5f, steps = 20)
        staysIn(height, bar, navTop())
        release(x, 5f)
        awaitTops(movedTo(errand(9), 1))
        assertTrue(handle(PINNED).bottom <= handle(errand(9)).top + 1)
    }

    @Test
    fun aRowThrownFromTheEndPastTheTopScrollsUpToTheFirstPlace() {
        runBlocking { engine.edit(PID, Ops.delete(project.tops.first().id)) }
        waitFor("no pinned row") { tops().first() == errand(1) }
        openPage()
        val bar = topOf(handle(errand(1)))
        val height = pitch()
        toEnd()
        val x = hold(errand(24), 5f, steps = 3)
        staysIn(height, bar, navTop())
        waitFor("the list reaches its start") { onScreen(errand(1)) }
        Thread.sleep(500)
        release(x, 5f)
        val rows = start - PINNED - errand(24)
        awaitTops(listOf(errand(24)) + rows)
        assertTrue(text(errand(24)).bottom <= text(errand(1)).top + 1)
    }

    @Test
    fun aRowRestedOnThenHeldPastTheBottomStaysAboveTheSystemBarAndLandsLast() {
        openPage()
        val bar = topOf(handle(PINNED))
        val height = pitch()
        // Long enough on the grip to pass for a long press.
        val x = hold(errand(2), screen - 2f, steps = 10, rest = 900)
        staysIn(height, bar, navTop())
        waitFor("the list reaches its end") { onScreen("Archive") }
        Thread.sleep(1_000)
        release(x, screen - 2f)
        awaitTops(movedTo(errand(2), start.lastIndex))
        assertTrue(text("Archive").bottom <= text(errand(2)).top + 1)
    }

    // From the end, a row taken to the bar and held there lands first, under the pinned one.
    private fun upOntoTheBar(steps: Int, rest: Long = 300) {
        openPage()
        val bar = text(BAR).exactCenterY()
        toEnd()
        val x = hold(errand(24), bar, steps, rest)
        // The held row covers the pinned one, which leaves the accessibility tree.
        waitFor("the list reaches its start") { onScreen(errand(1)) }
        Thread.sleep(1_000)
        release(x, bar)
        awaitTops(movedTo(errand(24), 1))
        assertTrue(handle(PINNED).bottom <= handle(errand(24)).top + 1)
        assertTrue(handle(errand(24)).bottom <= handle(errand(1)).top + 1)
    }

    @Test
    fun aRowTakenSlowlyOntoTheBarScrollsUpToTheFirstPlace() = upOntoTheBar(steps = 40)

    @Test
    fun aRowThrownOntoTheBarScrollsUpToTheFirstPlace() = upOntoTheBar(steps = 3)

    @Test
    fun aRowRestedOnThenTakenOntoTheBarScrollsUpToTheFirstPlace() = upOntoTheBar(steps = 10, rest = 900)

    // A finger resting in the last row's height, clear of the system bar.
    private fun downIntoTheLastRow(steps: Int, rest: Long = 300) {
        openPage()
        val y = navTop() - pitch() * 0.75f
        val x = hold(errand(2), y, steps, rest)
        waitFor("the list reaches its end") { onScreen("Archive") }
        Thread.sleep(1_000)
        release(x, y)
        awaitTops(movedTo(errand(2), start.lastIndex))
        assertTrue(text("Archive").bottom <= text(errand(2)).top + 1)
    }

    @Test
    fun aRowTakenSlowlyIntoTheLastRowScrollsDownToTheLastPlace() = downIntoTheLastRow(steps = 40)

    @Test
    fun aRowThrownIntoTheLastRowScrollsDownToTheLastPlace() = downIntoTheLastRow(steps = 3)

    @Test
    fun aRowRestedOnThenTakenIntoTheLastRowScrollsDownToTheLastPlace() = downIntoTheLastRow(steps = 10, rest = 900)

    @Test
    fun aRowLiftedUnderTheBarAndMovedDownLeavesTheListWhereItIs() {
        openPage()
        val bar = topOf(handle(PINNED))
        val height = pitch()
        toEnd()
        // Off the end a little, slowly, so that the list could scroll either way.
        val grip = screen / 6f
        touch(MotionEvent.ACTION_DOWN, grip, screen * 0.5f)
        slide(grip, screen * 0.5f, screen * 0.6f, steps = 10, pause = 30)
        Thread.sleep(300)
        touch(MotionEvent.ACTION_UP, grip, screen * 0.6f)
        Thread.sleep(800)
        val first = (start - PINNED).first { onScreen(it) && text(it).top >= bar }
        val still = text(errand(24)).top
        val at = handle(first).exactCenterY()
        val x = hold(first, at + height, steps = 10)
        Thread.sleep(1_000)
        assertEquals(still, text(errand(24)).top)
        release(x, at + height)
    }

    // The top of the lowest row that shows whole above the system bar.
    private fun lastWhole(): Pair<String, Int> = (start - PINNED).filter { onScreen(it) }
        .map { it to topOf(text(it)) }.last { (_, top) -> top + pitch() <= navTop() }

    // Two looks alike: the list has stopped.
    private fun awaitStill(title: String) {
        var last: Int? = null
        waitFor("the list stands still") { text(title).top.let { now -> (now == last).also { last = now } } }
    }

    // The finger then sends nothing: the list has to go on by itself.
    @Test
    fun aStillFingerAtTheTopOfTheLastWholeRowScrollsDownToTheLastPlace() {
        openPage()
        val y = lastWhole().second + 4f
        val x = hold(errand(2), y, steps = 10)
        waitFor("the list reaches its end") { onScreen("Archive") }
        awaitStill("Archive")
        release(x, y)
        awaitTops(movedTo(errand(2), start.lastIndex))
    }

    @Test
    fun aStillFingerAtTheBottomOfTheFirstWholeRowScrollsUpToTheFirstPlace() {
        openPage()
        val height = pitch()
        val bar = handle(PINNED).centerY() - height / 2
        toEnd()
        val first = (start - PINNED).filter { onScreen(it) }.map { text(it).centerY() - height / 2 }.first { it >= bar - 1 }
        val y = first + height - 4f
        val x = hold(errand(24), y, steps = 10)
        waitFor("the list reaches its start") { onScreen(errand(1)) }
        awaitStill(errand(1))
        release(x, y)
        awaitTops(movedTo(errand(24), 1))
    }

    @Test
    fun aRowLiftedInTheLastWholeRowAndNotMovedLeavesTheListWhereItIs() {
        openPage()
        val last = lastWhole().first
        val still = text(errand(1)).top
        val at = handle(last).exactCenterY()
        val x = hold(last, at, steps = 1)
        Thread.sleep(1_500)
        assertEquals(still, text(errand(1)).top)
        release(x, at)
        assertEquals(start, tops())
    }

    @Test
    fun aRowLetGoWhileTheListScrollsStaysInSight() {
        openPage()
        val bar = topOf(handle(PINNED))
        toEnd()
        val x = hold(errand(22), 5f, steps = 4)
        release(x, 5f)
        waitFor("it is saved") { tops() != start }
        val row = text(errand(22))
        assertTrue("$row under $bar", row.top >= bar - 1 && row.bottom <= navTop() + 1)
        val at = tops().indexOf(errand(22))
        assertTrue("above the row it was dropped before", row.bottom <= text(tops()[at + 1]).top + 1)
    }

    @Test
    fun aPinnedRowDraggedAmongTheOthersStaysFirst() {
        openPage()
        val fifth = handle(errand(5)).exactCenterY()
        val x = hold(PINNED, fifth, steps = 20)
        release(x, fifth)
        assertEquals(start, tops())
        assertTrue(handle(PINNED).bottom <= handle(errand(1)).top + 1)
    }

    @Test
    fun aRowOfTheListHeldPastAnEdgeStaysBetweenTheTabsAndTheSystemBar() {
        val height = pitch()
        val tabs = text("Ordo").bottom
        // A press on a window that isn't ready is lost.
        Thread.sleep(1_000)
        val at = text(errand(8))
        val x = at.exactCenterX()
        touch(MotionEvent.ACTION_DOWN, x, at.exactCenterY())
        Thread.sleep(800)
        slide(x, at.exactCenterY(), 5f, steps = 20, pause = 30)
        staysIn(height, tabs, navTop())
        release(x, 5f)
        awaitTops(movedTo(errand(8), 1))
        assertTrue(text(PINNED).bottom <= text(errand(8)).top + 1)
    }
}
