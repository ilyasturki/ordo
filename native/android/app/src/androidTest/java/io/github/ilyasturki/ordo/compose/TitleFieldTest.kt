package io.github.ilyasturki.ordo.compose

import android.view.KeyEvent
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.test.ExperimentalTestApi
import androidx.compose.ui.test.SemanticsNodeInteraction
import androidx.compose.ui.test.assertIsFocused
import androidx.compose.ui.test.assertIsNotFocused
import androidx.compose.ui.test.hasAnyAncestor
import androidx.compose.ui.test.hasContentDescription
import androidx.compose.ui.test.hasSetTextAction
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.isFocused
import androidx.compose.ui.test.isPopup
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performImeAction
import androidx.compose.ui.test.performTextInputSelection
import androidx.compose.ui.test.performTextReplacement
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.test.getUnclippedBoundsInRoot
import androidx.compose.ui.unit.sp
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith

private const val PASTED = "Water\nthe\r\nplants"
private const val JOINED = "Water the plants"

// Every title field wraps to five lines, never holds a line break, and Enter saves it.
@OptIn(ExperimentalTestApi::class)
@RunWith(AndroidJUnit4::class)
class TitleFieldTest : AppFixture() {
    private val long = "water the plants on the balcony ".repeat(10)

    private val focused get() = compose.onNode(hasSetTextAction() and isFocused())

    private fun height(node: SemanticsNodeInteraction) = node.fetchSemanticsNode().size.height

    private fun text(node: SemanticsNodeInteraction) = node.fetchSemanticsNode().config[SemanticsProperties.EditableText].text

    private fun enter() {
        compose.waitForIdle()
        InstrumentationRegistry.getInstrumentation().sendKeyDownUpSync(KeyEvent.KEYCODE_ENTER)
        compose.waitForIdle()
    }

    private fun waitForField() = compose.waitUntil(30_000) {
        compose.onAllNodes(hasSetTextAction() and isFocused()).fetchSemanticsNodes().isNotEmpty()
    }

    private fun assertGrowsToFiveLinesAndKeepsNoBreak() {
        focused.performTextReplacement("Water")
        compose.waitForIdle()
        val one = height(focused)
        focused.performTextReplacement(long)
        compose.waitForIdle()
        val line = with(compose.density) { 24.sp.toPx() }
        assertEquals("five lines", one + 4 * line, height(focused).toFloat(), 6f)
        focused.performTextReplacement(long + long)
        compose.waitForIdle()
        assertEquals("then it scrolls", one + 4 * line, height(focused).toFloat(), 6f)
        focused.performTextReplacement(PASTED)
        compose.waitForIdle()
        assertEquals(JOINED, text(focused))
    }

    private fun openTask(title: String) {
        scrollTo(title)
        compose.onNodeWithText(title).performClick()
        compose.waitUntil(30_000) {
            runCatching { compose.onAllNodes(hasContentDescription("More")).fetchSemanticsNodes().isNotEmpty() }.getOrDefault(false)
        }
        compose.waitUntil(30_000) { pageHasFocus() }
    }

    @Test
    fun theAddSheetTitle() {
        compose.waitUntilAtLeastOneExists(hasContentDescription("Add a task"), 20_000)
        compose.onNodeWithContentDescription("Add a task").performClick()
        waitForField()
        assertGrowsToFiveLinesAndKeepsNoBreak()
        enter()
        compose.waitUntil(20_000) { task(JOINED) != null }
    }

    @Test
    fun aNameSheet() {
        compose.waitUntilAtLeastOneExists(hasContentDescription("More options"), 20_000)
        compose.onNodeWithContentDescription("More options").performClick()
        compose.waitUntilAtLeastOneExists(isPopup(), 20_000)
        compose.onNode(hasText("Rename project") and hasAnyAncestor(isPopup())).performClick()
        waitForField()
        assertGrowsToFiveLinesAndKeepsNoBreak()
        enter()
        waitSheetGone()
        compose.waitUntil(20_000) { engine.state.value.project(PID)?.name == JOINED }
    }

    @Test
    fun theSubtaskAndNoteRows() {
        openTask("Tap a row to focus it")
        for ((hint, byKey) in listOf("Add a subtask" to true, "Add a note" to false)) {
            val top = compose.onNodeWithText(hint, useUnmergedTree = true).getUnclippedBoundsInRoot().top
            val row = compose.onAllNodes(hasSetTextAction()).fetchSemanticsNodes().indexOfFirst { n ->
                with(compose.density) { n.boundsInRoot.bottom.toDp() > top }
            }
            compose.onAllNodes(hasSetTextAction())[row].performClick()
            waitForField()
            assertGrowsToFiveLinesAndKeepsNoBreak()
            if (byKey) enter() else focused.performImeAction()
            compose.waitUntil(20_000) { task(JOINED) != null }
            compose.waitForIdle()
            focused.assertIsFocused()
            assertEquals("", text(focused))
            focused.performTextReplacement("TEST $hint")
            focused.performImeAction()
            compose.waitUntil(20_000) { task("TEST $hint") != null }
        }
    }

    @Test
    fun enterInTheMiddleOfTheTaskTitleSaves() {
        openTask("Tap a row to focus it")
        val title = compose.onAllNodes(hasSetTextAction())[0]
        title.performClick()
        title.performTextInputSelection(TextRange(2))
        enter()
        title.assertIsNotFocused()
        assertEquals("Tap a row to focus it", text(title))
        title.performClick()
        title.performTextReplacement(PASTED)
        enter()
        compose.waitUntil(20_000) { task(JOINED) != null }
    }
}
