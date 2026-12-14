package io.github.ilyasturki.ordo.compose

import android.app.Activity
import android.content.Intent
import android.provider.Settings
import android.view.KeyEvent
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.assert
import androidx.compose.ui.test.click
import androidx.compose.ui.test.hasAnyDescendant
import androidx.compose.ui.test.hasContentDescription
import androidx.compose.ui.test.hasScrollAction
import androidx.compose.ui.test.hasSetTextAction
import androidx.compose.ui.test.assertCountEquals
import androidx.compose.ui.test.assertTextEquals
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.isFocused
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.test.performTextInputSelection
import androidx.compose.ui.test.performTextReplacement
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.swipeUp
import androidx.compose.ui.text.TextLayoutResult
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.unit.dp
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.runner.lifecycle.ActivityLifecycleMonitorRegistry
import androidx.test.runner.lifecycle.Stage
import io.github.ilyasturki.ordo.compose.model.Description
import io.github.ilyasturki.ordo.compose.model.Ops
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

// The description field through what pulls the page out from under the typing: its text, its cursor and the cursor's line on screen come back.
@RunWith(AndroidJUnit4::class)
class DescriptionTest : AppFixture() {
    private val long = (1..80).joinToString("\n") { "TEST line $it" }
    private val field = hasSetTextAction() and hasText("TEST line 1", substring = true)
    private val reader = hasTestTag("description-read")
    private val page = field or reader

    // The field while the cursor is in it, the rendered text while it reads.
    private fun body() = if (compose.onAllNodes(field).fetchSemanticsNodes().isNotEmpty()) field else reader

    private fun top(): Activity? {
        var a: Activity? = null
        InstrumentationRegistry.getInstrumentation().runOnMainSync {
            a = ActivityLifecycleMonitorRegistry.getInstance().getActivitiesInStage(Stage.RESUMED).singleOrNull()
        }
        return a
    }

    private fun keyboardIsUp(): Boolean {
        var up = false
        InstrumentationRegistry.getInstrumentation().runOnMainSync {
            val a = ActivityLifecycleMonitorRegistry.getInstance().getActivitiesInStage(Stage.RESUMED).singleOrNull()
            up = a != null && ViewCompat.getRootWindowInsets(a.window.decorView)?.isVisible(WindowInsetsCompat.Type.ime()) == true
        }
        return up
    }

    private fun waitFor(matcher: SemanticsMatcher) = compose.waitUntil(30_000) {
        runCatching { compose.onAllNodes(matcher).fetchSemanticsNodes().isNotEmpty() }.getOrDefault(false)
    }

    private fun openTask(title: String) {
        scrollTo(title)
        compose.onNodeWithText(title).performClick()
        waitFor(hasContentDescription("More"))
    }

    // The long description typed with the cursor put on its given line, the keyboard up.
    private fun typeLong(line: Int) {
        openTask("Tap a row to focus it")
        compose.onNodeWithText("Add a description").performClick()
        compose.waitUntil(30_000) { keyboardIsUp() }
        compose.onNode(hasSetTextAction() and isFocused()).performTextReplacement(long)
        compose.onNode(field).performTextInputSelection(TextRange(lineEnd(line)))
        compose.waitUntil(30_000) { cursorOnScreen() }
    }

    private fun selection(): TextRange? = runCatching {
        compose.onNode(field).fetchSemanticsNode().config.getOrNull(SemanticsProperties.TextSelectionRange)
    }.getOrNull()

    // The cursor's line between the top bar and the keyboard's top.
    private fun cursorOnScreen(): Boolean = linesAboveKeyboard() != null

    // How many lines lie between the cursor's line and the top of the keyboard's formatting bar, the line on screen; null off it.
    private fun linesAboveKeyboard(): Float? = runCatching {
        val node = compose.onNode(field).fetchSemanticsNode()
        val layouts = mutableListOf<TextLayoutResult>()
        node.config[SemanticsActions.GetTextLayoutResult].action?.invoke(layouts)
        val cursor = layouts.first().getCursorRect(node.config[SemanticsProperties.TextSelectionRange].end)
        // The text lies the field's 16dp padding below the node's top.
        val y = node.positionInRoot.y + with(compose.density) { 16.dp.toPx() } + cursor.bottom
        val bar = compose.onNode(hasContentDescription("Back")).fetchSemanticsNode().boundsInRoot.bottom
        val page = top()!!
        var bottom = 0
        InstrumentationRegistry.getInstrumentation().runOnMainSync {
            val view = page.window.decorView
            val ime = ViewCompat.getRootWindowInsets(view)?.getInsets(WindowInsetsCompat.Type.ime() or WindowInsetsCompat.Type.navigationBars())?.bottom ?: 0
            bottom = view.height - ime
        }
        val formatBar = compose.onAllNodes(hasContentDescription("Bold")).fetchSemanticsNodes().firstOrNull()?.boundsInRoot?.top
        val floor = formatBar?.let { minOf(bottom.toFloat(), it) } ?: bottom.toFloat()
        if (y - cursor.height >= bar - 1 && y <= floor) (floor - y) / cursor.height else null
    }.getOrNull()

    private fun lineEnd(line: Int) = "$long\n".indexOf("TEST line $line\n") + "TEST line $line".length

    private fun assertBack(line: Int) {
        compose.waitUntil(30_000) { selection() == TextRange(lineEnd(line)) }
        compose.waitUntil(30_000) { cursorOnScreen() }
        compose.onNode(field).assert(isFocused())
        compose.onNode(hasSetTextAction() and hasText(long)).assertExists()
    }

    private fun fieldTop(): Float = compose.onNode(body()).fetchSemanticsNode().positionInRoot.y

    // The cursor typed on line 10, then the page swiped by hand to the lines below, out of the cursor's sight.
    private fun readElsewhere(): Float {
        typeLong(10)
        compose.onNode(hasScrollAction() and hasAnyDescendant(page)).performTouchInput { swipeUp(bottom - 20f, top + 20f, 1_000) }
        compose.waitUntil(30_000) { !cursorOnScreen() }
        compose.waitForIdle()
        return fieldTop()
    }

    // Still on the lines being read once whatever would pull the page back to the cursor has run.
    private fun assertStillReading(top: Float) {
        compose.waitForIdle()
        Thread.sleep(2_000)
        compose.waitForIdle()
        assertEquals(top, fieldTop(), 2f)
        compose.onNode(field).assert(isFocused())
        assertFalse(cursorOnScreen())
    }

    // By Back, or by the keyboard's own button, which the window's insets controller stands in for.
    private fun dropKeyboard(byBack: Boolean) {
        if (byBack) {
            InstrumentationRegistry.getInstrumentation().sendKeyDownUpSync(KeyEvent.KEYCODE_BACK)
        } else {
            val window = top()!!.window
            InstrumentationRegistry.getInstrumentation().runOnMainSync {
                WindowCompat.getInsetsController(window, window.decorView).hide(WindowInsetsCompat.Type.ime())
            }
        }
        compose.waitUntil(30_000) { !keyboardIsUp() }
    }

    // The text and the lines on screen where they were, the field put away for the rendered text.
    private fun assertLetGo(top: Float) {
        compose.waitUntil(30_000) { compose.onAllNodes(reader).fetchSemanticsNodes().isNotEmpty() }
        Thread.sleep(1_000)
        compose.waitForIdle()
        assertEquals(top, fieldTop(), 2f)
        compose.onAllNodes(hasSetTextAction() and hasText("TEST line 1", substring = true)).assertCountEquals(0)
        compose.onNode(reader).assertTextEquals(long)
    }

    private fun layout(): TextLayoutResult {
        val layouts = mutableListOf<TextLayoutResult>()
        compose.onNode(body()).fetchSemanticsNode().config[SemanticsActions.GetTextLayoutResult].action?.invoke(layouts)
        return layouts.first()
    }

    // The line in the middle of the page.
    private fun middleLine(): Int {
        val middle = compose.onNode(hasScrollAction() and hasAnyDescendant(page)).fetchSemanticsNode().boundsInRoot.center.y
        val y = middle - fieldTop() - with(compose.density) { 16.dp.toPx() }
        return layout().getLineForVerticalPosition(y) + 1
    }

    // A tap past the end of the line puts the cursor there, brings the keyboard up and keeps the line on screen.
    private fun tapLine(line: Int) {
        val l = layout()
        val pad = with(compose.density) { 16.dp.toPx() }
        // A touch counts from the field's visible top, not from its own top scrolled off the screen.
        val hidden = compose.onNode(body()).fetchSemanticsNode().let { it.boundsInRoot.top - it.positionInRoot.y }
        compose.onNode(body()).performTouchInput { click(Offset(pad + l.getLineRight(line - 1) + 40f, pad + (l.getLineTop(line - 1) + l.getLineBottom(line - 1)) / 2 - hidden)) }
        compose.waitUntil(30_000) { keyboardIsUp() }
        assertBack(line)
    }

    // The page swiped by hand to its end.
    private fun scrollToEnd() {
        val page = compose.onNode(hasScrollAction() and hasAnyDescendant(page))
        repeat(3) { page.performTouchInput { swipeUp(bottom - 20f, top + 20f, 300) } }
        compose.waitForIdle()
    }

    // The line that far down the page's visible part.
    private fun lineAt(share: Float): Int {
        val page = compose.onNode(hasScrollAction() and hasAnyDescendant(page)).fetchSemanticsNode().boundsInRoot
        val y = page.top + page.height * share - fieldTop() - with(compose.density) { 16.dp.toPx() }
        return layout().getLineForVerticalPosition(y) + 1
    }

    // A line tapped where the keyboard comes up rises with it to just above it, the line typed on.
    private fun tapUnderTheKeyboard(line: Int) {
        tapLine(line)
        compose.waitForIdle()
        Thread.sleep(1_000)
        val gap = linesAboveKeyboard()
        assertTrue("line $line sits $gap lines above the keyboard", gap != null && gap < 3)
    }

    private fun leaveAndComeBack() {
        val context = InstrumentationRegistry.getInstrumentation().targetContext
        context.startActivity(Intent(Settings.ACTION_SETTINGS).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
        compose.waitUntil(30_000) { top() == null }
        compose.waitUntil(30_000) {
            InstrumentationRegistry.getInstrumentation().uiAutomation.executeShellCommand("input keyevent KEYCODE_BACK").close()
            Thread.sleep(2_000)
            top() != null
        }
    }

    @Test
    fun aRotationKeepsTheTextTheCursorAndItsLineOnScreen() {
        typeLong(40)
        val page = top()!!
        InstrumentationRegistry.getInstrumentation().runOnMainSync { page.recreate() }
        compose.waitUntil(30_000) { top().let { it != null && it !== page } }
        assertBack(40)
    }

    @Test
    fun anotherAppAndBackBringsTheCursorLineBack() {
        typeLong(60)
        leaveAndComeBack()
        assertBack(60)
    }

    @Test
    fun anotherAppAndBackKeepsTheLinesReadAwayFromTheCursor() {
        val top = readElsewhere()
        leaveAndComeBack()
        assertStillReading(top)
        compose.onNode(field).performTextInput("x")
        compose.waitUntil(30_000) { cursorOnScreen() }
    }

    @Test
    fun backAwayFromTheCursorKeepsTheLinesReadAndATapTypesThere() {
        val top = readElsewhere()
        dropKeyboard(byBack = true)
        assertLetGo(top)
        tapLine(middleLine())
    }

    @Test
    fun aRotationKeepsTheLinesReadAwayFromTheCursor() {
        val top = readElsewhere()
        val page = top()!!
        InstrumentationRegistry.getInstrumentation().runOnMainSync { page.recreate() }
        compose.waitUntil(30_000) { top().let { it != null && it !== page } }
        assertStillReading(top)
    }

    @Test
    fun theKeyboardsButtonLetsGoOfTheCursorAndATapBringsItBack() {
        typeLong(70)
        val top = fieldTop()
        dropKeyboard(byBack = false)
        assertLetGo(top)
        tapLine(70)
    }

    @Test
    fun theLastLineHoldsWhenBackDropsTheKeyboard() {
        typeLong(80)
        val top = fieldTop()
        dropKeyboard(byBack = true)
        assertLetGo(top)
        tapLine(76)
    }

    @Test
    fun theLastLineHoldsWhenTheKeyboardsButtonDropsIt() {
        typeLong(80)
        val top = fieldTop()
        dropKeyboard(byBack = false)
        assertLetGo(top)
        tapLine(80)
    }

    @Test
    fun aLineTappedAtTheBottomRisesJustAboveTheKeyboard() {
        typeLong(10)
        dropKeyboard(byBack = true)
        compose.waitUntil(30_000) { compose.onAllNodes(reader).fetchSemanticsNodes().isNotEmpty() }
        scrollToEnd()
        tapUnderTheKeyboard(80)
        dropKeyboard(byBack = false)
        compose.waitUntil(30_000) { compose.onAllNodes(reader).fetchSemanticsNodes().isNotEmpty() }
        scrollToEnd()
        tapUnderTheKeyboard(lineAt(0.8f))
    }

    @Test
    fun aDescriptionLandingWhileTypingKeepsTheTypingAndTheCursor() {
        typeLong(30)
        val id = task("Tap a row to focus it")!!.id
        compose.waitUntil(30_000) { task("Tap a row to focus it")?.description == long }
        runBlocking { engine.edit(PID, Ops.description(id, "TEST from the laptop", long), quiet = true) }
        compose.onNode(field).performTextInputSelection(TextRange(long.length))
        compose.onNode(field).performTextReplacement("$long\nTEST typed here")
        compose.waitUntil(30_000) { Description.fields(task("Tap a row to focus it")!!.description).first.contains("TEST typed here") }
        val saved = Description.fields(task("Tap a row to focus it")!!.description).first
        assertTrue(saved, saved.startsWith("TEST from the laptop"))
        assertTrue(saved, saved.endsWith("TEST typed here"))
        compose.onNode(hasSetTextAction() and hasText(saved)).assertExists()
        assertEquals(saved.length, selection()?.end)
    }
}
