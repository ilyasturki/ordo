package io.github.ilyasturki.ordo.compose

import android.os.SystemClock
import android.view.InputDevice
import android.view.KeyEvent
import android.view.MotionEvent
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.test.ExperimentalTestApi
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.SemanticsNodeInteraction
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.assertIsFocused
import androidx.compose.ui.test.hasAnyAncestor
import androidx.compose.ui.test.hasAnyDescendant
import androidx.compose.ui.test.hasContentDescription
import androidx.compose.ui.test.hasSetTextAction
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.isPopup
import androidx.compose.ui.test.click
import androidx.compose.ui.test.getBoundsInRoot
import androidx.compose.ui.test.longClick
import androidx.compose.ui.test.onLast
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performScrollToNode
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.test.performTextReplacement
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.swipeDown
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.runner.lifecycle.ActivityLifecycleMonitorRegistry
import androidx.test.runner.lifecycle.Stage
import io.github.ilyasturki.ordo.compose.model.Filter
import io.github.ilyasturki.ordo.compose.model.Ops
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

// The keyboard sheets: every way out keeps what was typed, the chips leave the keyboard up, and the held + adds every kind.
@OptIn(ExperimentalTestApi::class)
@RunWith(AndroidJUnit4::class)
class SheetTest : AppFixture() {
    private val pane = SemanticsMatcher.keyIsDefined(SemanticsProperties.PaneTitle) and hasAnyDescendant(hasSetTextAction())
    private val field = hasSetTextAction() and hasAnyAncestor(pane)

    private fun keyboardIsUp(): Boolean {
        var up = false
        InstrumentationRegistry.getInstrumentation().runOnMainSync {
            val top = ActivityLifecycleMonitorRegistry.getInstance().getActivitiesInStage(Stage.RESUMED).singleOrNull()
            up = top != null && ViewCompat.getRootWindowInsets(top.window.decorView)?.isVisible(WindowInsetsCompat.Type.ime()) == true
        }
        return up
    }

    private fun back() {
        InstrumentationRegistry.getInstrumentation().sendKeyDownUpSync(KeyEvent.KEYCODE_BACK)
        compose.waitForIdle()
    }

    private fun menuItem(text: String): SemanticsNodeInteraction {
        compose.waitUntilAtLeastOneExists(isPopup(), 20_000)
        return compose.onNode(hasText(text) and hasAnyAncestor(isPopup()))
    }

    private fun openAdd() {
        compose.waitUntilAtLeastOneExists(hasTestTag("list"), 20_000)
        compose.onNodeWithContentDescription("Add a task").performClick()
        compose.waitUntilAtLeastOneExists(field, 20_000)
    }

    private fun typeWithTheKeyboardUp(text: String) {
        compose.onNode(field).performClick()
        compose.waitUntil(30_000) { keyboardIsUp() }
        compose.onNode(field).performTextInput(text)
    }

    private fun waitGone() {
        compose.waitUntil(30_000) { compose.onAllNodes(pane).fetchSemanticsNodes().isEmpty() }
    }

    // Above the sheet and the keyboard: the scrim's top edge.
    private fun tapOutside() {
        compose.onNodeWithContentDescription("Close sheet").performTouchInput { click(Offset(centerX, top + 200f)) }
    }

    private fun categoryNames() = engine.state.value.project(PID)!!.project.categories.map { it.name }

    @Test
    fun aTapOutsideTheAddSheetSavesWhatIsTyped() {
        openAdd()
        typeWithTheKeyboardUp("Water the plants")
        tapOutside()
        compose.waitUntil(20_000) { task("Water the plants") != null }
        waitGone()
        compose.waitUntil(30_000) { !keyboardIsUp() }
        compose.waitUntilAtLeastOneExists(hasText("Undo"), 20_000)
    }

    @Test
    fun backLeavesWithTheKeyboardAndSaves() {
        openAdd()
        typeWithTheKeyboardUp("Water the plants")
        back()
        compose.waitUntil(20_000) { task("Water the plants") != null }
        waitGone()
        assertTrue(!keyboardIsUp())
    }

    @Test
    fun aSwipeDownSaves() {
        openAdd()
        typeWithTheKeyboardUp("Water the plants")
        compose.onNode(pane).performTouchInput { swipeDown(top + 10f, bottom + 600f, 200) }
        compose.waitUntil(20_000) { task("Water the plants") != null }
        waitGone()
    }

    @Test
    fun anEmptySheetLeavesAndAddsNothing() {
        val before = engine.state.value.project(PID)!!.project.categories.sumOf { it.tasks.size }
        openAdd()
        tapOutside()
        waitGone()
        assertEquals(before, engine.state.value.project(PID)!!.project.categories.sumOf { it.tasks.size })
    }

    @Test
    fun aSaveTheFilterRefusesKeepsTheSheetOnceThenDrops() {
        runBlocking { engine.setFilter(PID, Filter(priorities = setOf("high"))) }
        openAdd()
        typeWithTheKeyboardUp("Water the plants")
        tapOutside()
        compose.waitUntilAtLeastOneExists(hasText("Clear the filter to add a task here"), 20_000)
        Thread.sleep(1_000)
        compose.onNode(pane).assertExists()
        tapOutside()
        waitGone()
        assertEquals(null, task("Water the plants"))
    }

    @Test
    fun theChipsLeaveTheKeyboardUp() {
        openAdd()
        typeWithTheKeyboardUp("Water the plants")
        compose.onNodeWithContentDescription("Priority").performClick()
        menuItem("High").assertExists()
        Thread.sleep(1_000)
        assertTrue("the keyboard stays up under the menu", keyboardIsUp())
        compose.onNode(field).assertIsFocused()
        menuItem("High").performClick()
        Thread.sleep(1_000)
        assertTrue(keyboardIsUp())
        compose.onNode(field).assertIsFocused()
        compose.onNodeWithContentDescription("Colour").performClick()
        menuItem("Green").performClick()
        Thread.sleep(1_000)
        assertTrue(keyboardIsUp())
    }

    @Test
    fun theAddSheetKeepsItsTextAcrossARotation() {
        openAdd()
        compose.onNode(field).performTextInput("Water the plants")
        recreate()
        compose.waitUntilAtLeastOneExists(hasText("Water the plants") and hasSetTextAction(), 20_000)
    }

    @Test
    fun aRenameLeftByATapOutsideIsSaved() {
        compose.waitUntilAtLeastOneExists(hasTestTag("list"), 20_000)
        compose.onNodeWithText("Ordo").performClick()
        compose.waitUntilAtLeastOneExists(field, 20_000)
        compose.onNode(field).performTextReplacement("Ordo app")
        tapOutside()
        compose.waitUntil(20_000) { engine.state.value.project(PID)?.name == "Ordo app" }
        waitGone()
    }

    @Test
    fun aNewCategoryLeftByBackIsAddedAndAnEmptyOneIsNot() {
        compose.waitUntilAtLeastOneExists(hasTestTag("list"), 20_000)
        compose.onNodeWithContentDescription("More options").performClick()
        menuItem("New top-level note").performClick()
        compose.waitUntilAtLeastOneExists(field, 20_000)
        back()
        waitGone()
        val before = categoryNames()
        compose.onNodeWithContentDescription("More options").performClick()
        menuItem("New top-level note").performClick()
        compose.waitUntilAtLeastOneExists(field, 20_000)
        compose.onNode(field).performTextInput("Ideas")
        back()
        compose.waitUntil(20_000) { "Ideas" in categoryNames() }
        assertEquals(before.size + 1, categoryNames().size)
    }

    private fun hold() {
        compose.waitUntilAtLeastOneExists(hasTestTag("list"), 20_000)
        compose.onNodeWithContentDescription("Add a task").performTouchInput { longClick() }
        compose.waitUntilAtLeastOneExists(hasText("Project"), 20_000)
    }

    @Test
    fun aTapOnPlusStillOpensATask() {
        openAdd()
        compose.onNodeWithText("New task").assertExists()
        compose.onNodeWithText("Project").assertDoesNotExist()
    }

    @Test
    fun theHeldPlusAddsATask() {
        hold()
        compose.onNodeWithText("Task").performClick()
        compose.waitUntilAtLeastOneExists(hasText("New task"), 20_000)
    }

    @Test
    fun theHeldPlusAddsANoteToTheFocusedCategory() {
        hold()
        compose.onNodeWithText("Note").performClick()
        compose.waitUntilAtLeastOneExists(field, 20_000)
        compose.onNode(field).performTextInput("Ask Sam first")
        compose.onNodeWithText("Add").performClick()
        compose.waitUntil(20_000) { engine.state.value.project(PID)!!.project.categories.first { it.name == "Feature" }.tasks.first().let { it.note && it.title == "Ask Sam first" } }
    }

    @Test
    fun theHeldPlusAddsASeparatorToTheFocusedCategory() {
        hold()
        compose.onNodeWithText("Separator").performClick()
        compose.waitUntilAtLeastOneExists(field, 20_000)
        compose.onNodeWithText("Add").performClick()
        compose.waitUntil(20_000) { engine.state.value.project(PID)!!.project.categories.first { it.name == "Feature" }.tasks.first().separator }
    }

    @Test
    fun aSeparatorAddedAboveTheScreenScrollsIntoSight() {
        val feature = engine.state.value.project(PID)!!.project.categories.first { it.name == "Feature" }
        runBlocking { repeat(30) { engine.edit(PID, Ops.add(feature.id, "TEST row $it")) } }
        val last = engine.state.value.project(PID)!!.project.categories.first { it.name == "Feature" }.tasks.last { !it.line }.title
        compose.waitUntilAtLeastOneExists(hasTestTag("list"), 20_000)
        compose.onNodeWithTag("list").performScrollToNode(hasText(last))
        hold()
        compose.onNodeWithText("Separator").performClick()
        compose.waitUntilAtLeastOneExists(field, 20_000)
        compose.onNode(field).performTextInput("TEST Up here")
        compose.onNodeWithText("Add").performClick()
        compose.waitUntil(20_000) { engine.state.value.project(PID)!!.project.categories.first { it.name == "Feature" }.tasks.first().title == "TEST Up here" }
        compose.waitUntil(10_000) { runCatching { compose.onNodeWithText("TEST Up here").assertIsDisplayed() }.isSuccess }
    }

    @Test
    fun theHeldPlusAddsACategory() {
        hold()
        compose.onNodeWithText("Top-level note").performClick()
        compose.waitUntilAtLeastOneExists(field, 20_000)
        compose.onNode(field).performTextInput("Ideas")
        compose.onNodeWithText("Add").performClick()
        compose.waitUntil(20_000) { "Ideas" in categoryNames() }
    }

    @Test
    fun theHeldPlusAddsAProjectAndShowsIt() {
        hold()
        compose.onNodeWithText("Project").performClick()
        compose.waitUntilAtLeastOneExists(field, 20_000)
        compose.onNode(field).performTextInput("Garden")
        compose.onNodeWithText("Add").performClick()
        compose.waitUntil(20_000) { engine.state.value.projects.any { it.name == "Garden" && it.id == engine.state.value.prefs.current } }
    }

    @Test
    fun theHeldPlusClosesOnBackAndAddsNothing() {
        hold()
        back()
        compose.waitUntil(20_000) { compose.onAllNodes(hasText("Project")).fetchSemanticsNodes().isEmpty() }
        compose.onNode(pane).assertDoesNotExist()
    }

    @Test
    fun aProjectWithoutCategoriesKeepsThePlusForANewCategory() {
        hold()
        compose.onNodeWithText("Project").performClick()
        compose.waitUntilAtLeastOneExists(field, 20_000)
        compose.onNode(field).performTextInput("Garden")
        compose.onNodeWithText("Add").performClick()
        waitGone()
        compose.waitUntilAtLeastOneExists(hasContentDescription("New top-level note"), 20_000)
        compose.onNodeWithContentDescription("New top-level note").performClick()
        compose.waitUntilAtLeastOneExists(field, 20_000)
        compose.onNode(field).performTextInput("Beds")
        compose.onNodeWithText("Add").performClick()
        compose.waitUntil(20_000) { engine.state.value.projects.first { it.name == "Garden" }.project.categories.any { it.name == "Beds" } }
        compose.waitUntilAtLeastOneExists(hasContentDescription("Add a task"), 20_000)
    }

    private fun openTask(title: String) {
        scrollTo(title)
        compose.onNodeWithText(title).performClick()
        compose.waitUntil(20_000) {
            runCatching { compose.onAllNodes(hasContentDescription("More")).fetchSemanticsNodes().isNotEmpty() }.getOrDefault(false)
        }
    }

    // A tap as a finger makes it, which a popup's own window hears too.
    private fun tap(node: SemanticsNodeInteraction) {
        val n = node.fetchSemanticsNode()
        val at = n.positionOnScreen + Offset(n.size.width / 2f, n.size.height / 2f)
        val ui = InstrumentationRegistry.getInstrumentation().uiAutomation
        val down = SystemClock.uptimeMillis()
        for (action in listOf(MotionEvent.ACTION_DOWN, MotionEvent.ACTION_UP)) {
            val event = MotionEvent.obtain(down, SystemClock.uptimeMillis(), action, at.x, at.y, 0)
            event.source = InputDevice.SOURCE_TOUCHSCREEN
            ui.injectInputEvent(event, true)
            event.recycle()
        }
    }

    @Test
    fun theTaskPageMenusLeaveTheKeyboardUp() {
        openTask("Tap a row to focus it")
        val fields = compose.onAllNodes(hasSetTextAction()).fetchSemanticsNodes().size
        val other = compose.onAllNodes(hasSetTextAction())[fields - 2]
        val under = compose.onAllNodes(hasSetTextAction()).onLast()
        under.performClick()
        compose.waitUntil(30_000) { pageHasFocus() && keyboardIsUp() }
        for ((button, item) in listOf("More" to "Delete", "Add an image" to "Take a photo")) {
            tap(compose.onNodeWithContentDescription(button))
            menuItem(item).assertExists()
            Thread.sleep(1_000)
            assertTrue("the keyboard stays up under $button", keyboardIsUp())
            under.assertIsFocused()
            compose.onNodeWithContentDescription("Mark done").assertDoesNotExist()
            // The tap outside closes the menu and nothing else: the row above doesn't take the cursor.
            tap(other)
            compose.waitUntilDoesNotExist(isPopup(), 20_000)
            Thread.sleep(1_000)
            under.assertIsFocused()
            assertTrue("the keyboard stays up after $button", keyboardIsUp())
        }
        tap(compose.onNodeWithContentDescription("More"))
        menuItem("Turn into note").performClick()
        compose.waitUntil(20_000) { task("Tap a row to focus it")?.note == true }
        assertTrue("the keyboard stays up after a pick", keyboardIsUp())
    }

    @Test
    fun aSubtaskTypedAndLeftIsAdded() {
        openTask("Tap a row to focus it")
        compose.onAllNodes(hasSetTextAction()).onLast().performTextInput("Check the edge")
        closePage(hasContentDescription("Add a task"))
        compose.waitUntil(20_000) { task("Check the edge")?.parentId == task("Tap a row to focus it")?.id }
    }

    // A bar brought back from a page is there at the list's first frame: the + clears it within two, before a thumb can reach either.
    @Test
    fun thePlusClearsTheUndoBarAPageBringsBack() {
        openTask("Tap a row to focus it")
        compose.onAllNodes(hasSetTextAction()).onLast().performTextInput("Check the edge")
        compose.waitUntil(30_000) { pageHasFocus() && keyboardIsUp() }
        back()
        compose.waitUntil(20_000) { task("Check the edge") != null && compose.onAllNodes(hasText("Undo")).fetchSemanticsNodes().isNotEmpty() }
        compose.mainClock.autoAdvance = false
        InstrumentationRegistry.getInstrumentation().sendKeyDownUpSync(KeyEvent.KEYCODE_BACK)
        val listed = hasContentDescription("Add a task")
        val deadline = System.currentTimeMillis() + 20_000
        while (compose.onAllNodes(listed).fetchSemanticsNodes().isEmpty() || compose.onAllNodes(hasText("Undo")).fetchSemanticsNodes().isEmpty()) {
            assertTrue("the list came back with its Undo bar", System.currentTimeMillis() < deadline)
            compose.mainClock.advanceTimeByFrame()
        }
        repeat(2) { compose.mainClock.advanceTimeByFrame() }
        val plus = compose.onNode(listed).getBoundsInRoot()
        val bar = compose.onNodeWithTag("snackbar").getBoundsInRoot()
        compose.mainClock.autoAdvance = true
        assertTrue("the + (${plus.bottom}) sits on the bar (${bar.top})", plus.bottom <= bar.top)
        compose.onNode(listed).performClick()
        compose.waitUntilAtLeastOneExists(field, 20_000)
        assertTrue("the + undid the subtask", task("Check the edge") != null)
    }

    @Test
    fun aDescriptionRewrittenElsewhereWhileTypingKeepsBothTexts() {
        openTask("Drag to reorder")
        val id = task("Drag to reorder")!!.id
        compose.onAllNodes(hasSetTextAction())[1].performClick()
        compose.onAllNodes(hasSetTextAction())[1].performTextInput("Mine first")
        compose.waitUntil(20_000) { task("Drag to reorder")?.description == "Mine first" }
        runBlocking { engine.edit(PID, Ops.description(id, "Theirs", "Mine first"), quiet = true) }
        compose.onAllNodes(hasSetTextAction())[1].performTextInput(", then more")
        compose.waitUntil(20_000) { task("Drag to reorder")?.description == "Theirs\n\nMine first, then more" }
    }
}
