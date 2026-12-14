package io.github.ilyasturki.ordo.compose

import androidx.compose.ui.test.ExperimentalTestApi
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.assertTextEquals
import androidx.compose.ui.test.hasContentDescription
import androidx.compose.ui.test.hasSetTextAction
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.click
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.test.assert
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.test.isFocused
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.test.performTextReplacement
import android.view.KeyEvent
import androidx.compose.ui.text.SpanStyle
import io.github.ilyasturki.ordo.compose.ui.MdStyles
import io.github.ilyasturki.ordo.compose.ui.highlight
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.runner.lifecycle.ActivityLifecycleMonitorRegistry
import androidx.test.runner.lifecycle.Stage
import io.github.ilyasturki.ordo.compose.model.Ops
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

// Descriptions are markdown: the editor goes on with a list and has a bar of its own, and the list shows the text rendered.
@OptIn(ExperimentalTestApi::class)
@RunWith(AndroidJUnit4::class)
class MarkdownTest : AppFixture() {
    private val focused = hasSetTextAction() and isFocused()

    private fun waitFor(matcher: SemanticsMatcher) = compose.waitUntil(30_000) {
        runCatching { compose.onAllNodes(matcher).fetchSemanticsNodes().isNotEmpty() }.getOrDefault(false)
    }

    private fun keyboardIsUp(): Boolean {
        var up = false
        InstrumentationRegistry.getInstrumentation().runOnMainSync {
            val a = ActivityLifecycleMonitorRegistry.getInstance().getActivitiesInStage(Stage.RESUMED).singleOrNull()
            up = a != null && ViewCompat.getRootWindowInsets(a.window.decorView)?.isVisible(WindowInsetsCompat.Type.ime()) == true
        }
        return up
    }

    private fun startTyping(text: String) {
        scrollTo("Tap a row to focus it")
        compose.onNodeWithText("Tap a row to focus it").performClick()
        waitFor(hasContentDescription("More"))
        compose.onNodeWithText("Add a description").performClick()
        waitFor(focused)
        compose.onNode(focused).performTextReplacement(text)
    }

    @Test
    fun enterGoesOnWithTheList() {
        startTyping("- one")
        compose.onNode(focused).performTextInput("\n")
        compose.onNode(focused).assertTextEquals("- one\n- ")
        compose.onNode(focused).performTextInput("two")
        compose.onNode(focused).performTextInput("\n")
        compose.onNode(focused).assertTextEquals("- one\n- two\n- ")
        compose.onNode(focused).performTextInput("\n")
        compose.onNode(focused).assertTextEquals("- one\n- two\n")
    }

    private fun enter() {
        InstrumentationRegistry.getInstrumentation().sendKeyDownUpSync(KeyEvent.KEYCODE_ENTER)
        compose.waitForIdle()
    }

    private fun enterKeyEndsTheList(item: String, next: String) {
        startTyping(item)
        enter()
        compose.onNode(focused).assertTextEquals("$item\n$next")
        enter()
        compose.onNode(focused).assertTextEquals("$item\n")
    }

    @Test
    fun keysTypedLikeAdbEndAList() {
        startTyping("")
        InstrumentationRegistry.getInstrumentation().sendStringSync("- a")
        compose.waitForIdle()
        enter()
        compose.onNode(focused).assertTextEquals("- a\n- ")
        enter()
        compose.onNode(focused).assertTextEquals("- a\n")
    }

    @Test
    fun theEnterKeyEndsAnEmptyBullet() = enterKeyEndsTheList("- one", "- ")

    @Test
    fun theEnterKeyEndsAnEmptyNumberedItem() = enterKeyEndsTheList("1. one", "2. ")

    @Test
    fun theEnterKeyEndsAnEmptyCheckbox() = enterKeyEndsTheList("- [ ] one", "- [ ] ")

    @Test
    fun theEnterKeyEndsAnEmptyQuote() = enterKeyEndsTheList("> one", "> ")

    @Test
    fun anEnterTheKeyboardSendsAsTextEndsAnEmptyItemToo() {
        startTyping("- [ ] one")
        compose.onNode(focused).performTextInput("\n")
        compose.onNode(focused).performTextInput("\n")
        compose.onNode(focused).assertTextEquals("- [ ] one\n")
    }

    @Test
    fun theBarTogglesABoxAndWrapsTheWord() {
        startTyping("item")
        compose.onNodeWithContentDescription("Checkbox").performClick()
        compose.onNode(focused).assertTextEquals("- [ ] item")
        compose.onNodeWithContentDescription("Checkbox").performClick()
        compose.onNode(focused).assertTextEquals("- [x] item")
        compose.onNodeWithContentDescription("Bold").performClick()
        compose.onNode(focused).assertTextEquals("- [x] **item**")
    }

    @Test
    fun anOpenerClosesItself() {
        startTyping("see ")
        compose.onNode(focused).performTextInput("(")
        compose.onNode(focused).assertTextEquals("see ()")
    }

    @Test
    fun theAddSheetGoesOnWithTheListAndHasTheBar() {
        compose.waitUntilAtLeastOneExists(hasContentDescription("Add a task"), 20_000)
        compose.onNodeWithContentDescription("Add a task").performClick()
        compose.onNodeWithContentDescription("Description").performClick()
        compose.onNodeWithText("Add a description").performClick()
        waitFor(focused and hasText("Add a description"))
        compose.onNode(focused).performTextInput("- TEST one")
        compose.onNode(focused).performTextInput("\n")
        compose.onNode(focused).assertTextEquals("- TEST one\n- ")
        compose.onNodeWithContentDescription("Checkbox").performClick()
        compose.onNode(focused).assertTextEquals("- TEST one\n- [ ] ")
    }

    @Test
    fun theListShowsTheDescriptionRendered() {
        val id = task("Tap a row to focus it")!!.id
        runBlocking { engine.edit(PID, Ops.description(id, "# Dashboard\nWith **bold** and `code`\n- [x] a\n- [ ] b", ""), quiet = true) }
        scrollTo("Tap a row to focus it")
        waitFor(hasText("Dashboard\nWith bold and code"))
        assertTrue(compose.onAllNodes(hasText("**", substring = true)).fetchSemanticsNodes().isEmpty())
        assertTrue(compose.onAllNodes(hasText("# ", substring = true)).fetchSemanticsNodes().isEmpty())
        compose.onNodeWithText("1/2", useUnmergedTree = true).assertExists()
    }

    @Test
    fun aDescriptionReadsRenderedAndATapOpensTheEditorOnItsLine() {
        val raw = "# Plan\nShip **now** with ~~old~~ `code`\nlast line"
        val id = task("Tap a row to focus it")!!.id
        runBlocking { engine.edit(PID, Ops.description(id, raw, ""), quiet = true) }
        scrollTo("Tap a row to focus it")
        compose.onNodeWithText("Tap a row to focus it").performClick()
        waitFor(hasContentDescription("More"))
        val reader = hasTestTag("description-read")
        waitFor(reader)
        compose.onNode(reader).assertTextEquals("Plan\nShip now with old code\nlast line")
        assertTrue(compose.onAllNodes(hasSetTextAction() and hasText("Plan", substring = true)).fetchSemanticsNodes().isEmpty())

        compose.onNode(reader).performTouchInput { click(Offset(20f, 20f)) }
        waitFor(focused)
        compose.onNode(focused).assertTextEquals(raw)
        compose.onNode(focused).assert(SemanticsMatcher.expectValue(SemanticsProperties.TextSelectionRange, TextRange("# Plan".length)))

        compose.waitUntil(30_000) { keyboardIsUp() }
        InstrumentationRegistry.getInstrumentation().sendKeyDownUpSync(KeyEvent.KEYCODE_BACK)
        waitFor(reader)
        compose.onNode(reader).assertTextEquals("Plan\nShip now with old code\nlast line")
    }

    @Test
    fun aTaskWithoutADescriptionOpensWithTheFieldReady() {
        scrollTo("Tap a row to focus it")
        compose.onNodeWithText("Tap a row to focus it").performClick()
        waitFor(hasContentDescription("More"))
        waitFor(hasSetTextAction() and hasText("Add a description"))
        assertTrue(compose.onAllNodes(hasTestTag("description-read")).fetchSemanticsNodes().isEmpty())
    }

    @Test
    fun aKeyInA3000LineDescriptionReHighlightsInUnder100Ms() {
        val s = SpanStyle()
        val styles = MdStyles(s, s, s, s, s, s, s, s, s, s, s)
        val text = (1..3000).joinToString("\n") { "Line $it of a long description with a [link](https://example.com/$it), some **bold** words and enough plain text to wrap." }
        highlight(text, styles)
        val times = (1..10).map {
            val typed = text.replaceRange(6000, 6000, "x".repeat(it))
            val t = System.nanoTime()
            highlight(typed, styles)
            (System.nanoTime() - t) / 1_000_000.0
        }.sorted()
        assertTrue("median ${times[5]} ms", times[5] < 100)
    }
}
