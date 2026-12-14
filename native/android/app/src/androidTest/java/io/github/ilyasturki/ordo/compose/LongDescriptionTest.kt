package io.github.ilyasturki.ordo.compose

import android.os.SystemClock
import android.util.Log
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.hasSetTextAction
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.isFocused
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.click
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.performScrollTo
import androidx.compose.ui.test.performSemanticsAction
import androidx.compose.ui.test.performTextInput
import androidx.test.ext.junit.runners.AndroidJUnit4
import io.github.ilyasturki.ordo.compose.model.Description
import io.github.ilyasturki.ordo.compose.model.Ops
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

// A description of 3000 lines through the real page: it opens, its editor opens and keeps what is typed, and a key shows soon.
@RunWith(AndroidJUnit4::class)
class LongDescriptionTest : AppFixture() {
    private val title = "Tap a row to focus it"
    private val focused = hasSetTextAction() and isFocused()
    private val reader = hasTestTag("description-read")
    private val head = hasTestTag("description-head")

    // Each line wraps to two lines on a phone's width.
    private val wrapping = (1..3000).joinToString("\n") { "TEST line $it ~~struck~~ **bold** and enough plain words after them to run past the right edge of the screen" }
    private val short = (1..3000).joinToString("\n") { "TEST line $it ~~strike~~ **bold** word" }

    private fun waitFor(matcher: SemanticsMatcher, ms: Long = 120_000) = compose.waitUntil(ms) {
        runCatching { compose.onAllNodes(matcher).fetchSemanticsNodes().isNotEmpty() }.getOrDefault(false)
    }

    private fun describe(text: String) {
        val id = task(title)!!.id
        runBlocking { engine.edit(PID, Ops.description(id, text, task(title)!!.description), quiet = true) }
        compose.waitUntil(30_000) { task(title)?.description == text }
    }

    private fun open(): Long {
        scrollTo(title)
        val from = SystemClock.uptimeMillis()
        compose.onNodeWithText(title).performClick()
        waitFor(reader)
        compose.waitForIdle()
        return SystemClock.uptimeMillis() - from
    }

    private fun edit(): Long {
        val from = SystemClock.uptimeMillis()
        compose.onNode(reader).performSemanticsAction(SemanticsActions.OnClick)
        waitFor(focused)
        compose.waitForIdle()
        return SystemClock.uptimeMillis() - from
    }

    private fun keys(count: Int): List<Long> = (1..count).map {
        val from = SystemClock.uptimeMillis()
        compose.onNode(focused).performTextInput("x")
        compose.waitForIdle()
        SystemClock.uptimeMillis() - from
    }

    private fun run(label: String, text: String) {
        describe(text)
        val opened = open()
        val editing = edit()
        val typed = keys(5).sorted()
        val median = typed[typed.size / 2]
        Log.i("LongDescription", "$label open=${opened}ms edit=${editing}ms key median=${median}ms max=${typed.last()}ms")
        compose.onNode(hasSetTextAction() and hasText("xxxxx", substring = true)).assertExists()
        assertTrue("$label: open ${opened}ms", opened < 5_000)
        assertTrue("$label: edit ${editing}ms", editing < 5_000)
        assertTrue("$label: key ${median}ms", median < 500)
    }

    @Test
    fun aDescriptionOfWrappingLinesOpensAndTypes() = run("wrapping", wrapping)

    @Test
    fun aDescriptionOfShortLinesOpensAndTypes() = run("short", short)

    @Test
    fun whatIsTypedKeepsTheRestOfTheText() {
        describe(wrapping)
        open()
        edit()
        compose.onNode(focused).performTextInput("TEST typed")
        compose.waitUntil(30_000) { Description.fields(task(title)!!.description).first == wrapping + "TEST typed" }
    }

    @Test
    fun aTapOnTheFirstLineEditsThereAndKeepsTheRest() {
        describe(short)
        open()
        compose.onNode(reader).performTouchInput { click(Offset(120f, 90f)) }
        waitFor(focused)
        compose.onNode(focused).performTextInput("TEST typed")
        val first = short.substringBefore("\n")
        val expected = first + "TEST typed" + short.removePrefix(first)
        compose.waitUntil(30_000) { Description.fields(task(title)!!.description).first == expected }
    }

    @Test
    fun aTapOnTheLinesAboveTheEditedRunEditsThereAndKeepsTheRest() {
        describe(short)
        open()
        edit()
        compose.onNode(head).performScrollTo()
        compose.onNode(head).performTouchInput { click(Offset(120f, 90f)) }
        compose.waitForIdle()
        compose.onNode(focused).performTextInput("TEST typed")
        compose.waitUntil(30_000) { Description.fields(task(title)!!.description).first.contains("TEST typed") }
        val saved = Description.fields(task(title)!!.description).first
        assertEquals(short.length + "TEST typed".length, saved.length)
        assertEquals(short, saved.replace("TEST typed", ""))
        assertTrue(saved.indexOf("TEST typed") < short.indexOf("TEST line 2901"))
    }
}
