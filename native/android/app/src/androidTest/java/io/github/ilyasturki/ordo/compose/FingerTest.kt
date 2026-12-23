package io.github.ilyasturki.ordo.compose

import android.graphics.Rect
import android.os.SystemClock
import android.view.InputDevice
import android.view.MotionEvent
import android.view.accessibility.AccessibilityNodeInfo
import androidx.test.platform.app.InstrumentationRegistry
import io.github.ilyasturki.ordo.compose.sync.Delays
import org.junit.Assert.assertTrue

// The system's input in real time, as a finger makes it: a flick's events come faster than the list
// lays out its swaps, and a still finger sends none.
abstract class FingerTest(seed: String) : AppFixture(composing = false, seed = seed) {
    override val delays = Delays(600_000, 600_000, 600_000, 600_000, 600_000)

    protected val ins get() = InstrumentationRegistry.getInstrumentation()

    protected val project get() = engine.state.value.project(PID)!!.project

    protected fun waitFor(what: String, check: () -> Boolean) {
        val until = SystemClock.uptimeMillis() + 20_000
        while (!check()) {
            assertTrue(what, SystemClock.uptimeMillis() < until)
            Thread.sleep(100)
        }
    }

    // The rows, headers and lines holding the text, read afresh: the cached tree lags a swap behind. The top
    // bar's name of the category isn't one, but for a line nothing can tap.
    protected fun rows(text: String, untappable: Boolean = false): List<AccessibilityNodeInfo> {
        val found = ArrayList<AccessibilityNodeInfo>()
        val next = ArrayDeque(listOfNotNull(ins.uiAutomation.rootInActiveWindow))
        while (next.isNotEmpty()) {
            val n = next.removeFirst()
            if (!n.refresh()) continue
            if (n.text?.toString() == text) (if (untappable || n.isClickable) n else n.parent?.takeIf { it.refresh() && it.isClickable })?.let(found::add)
            for (i in 0 until n.childCount) n.getChild(i)?.let(next::add)
        }
        return found
    }

    protected fun onScreen(text: String) = rows(text).any { n -> !Rect().also(n::getBoundsInScreen).isEmpty }

    protected fun bounds(text: String): Rect {
        waitFor("$text shows") { onScreen(text) }
        return rows(text).map { n -> Rect().also(n::getBoundsInScreen) }.first { !it.isEmpty }
    }

    private var downAt = 0L

    protected fun touch(action: Int, x: Float, y: Float, wait: Boolean = true) {
        val now = SystemClock.uptimeMillis()
        if (action == MotionEvent.ACTION_DOWN) downAt = now
        val event = MotionEvent.obtain(downAt, now, action, x, y, 0).apply { source = InputDevice.SOURCE_TOUCHSCREEN }
        ins.uiAutomation.injectInputEvent(event, wait)
        event.recycle()
    }

    protected fun slide(x: Float, from: Float, to: Float, steps: Int, pause: Long) {
        for (i in 1..steps) {
            touch(MotionEvent.ACTION_MOVE, x, from + (to - from) * i / steps)
            Thread.sleep(pause)
        }
    }
}
