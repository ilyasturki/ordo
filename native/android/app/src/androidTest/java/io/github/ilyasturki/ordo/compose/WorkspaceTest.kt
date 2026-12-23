package io.github.ilyasturki.ordo.compose

import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.test.ExperimentalTestApi
import androidx.compose.ui.test.assertCountEquals
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.onFirst
import androidx.compose.ui.test.hasAnyAncestor
import androidx.compose.ui.test.hasClickAction
import androidx.compose.ui.test.hasContentDescription
import androidx.compose.ui.test.hasSetTextAction
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.longClick
import androidx.compose.ui.test.onAllNodesWithText
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.onRoot
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performSemanticsAction
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.swipeLeft
import androidx.compose.ui.text.TextLayoutResult
import androidx.test.ext.junit.runners.AndroidJUnit4
import io.github.ilyasturki.ordo.compose.model.Ops
import io.github.ilyasturki.ordo.compose.sync.tabsOf
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith

private val NAMES = listOf("Ab", "Home", "Garden", "Ferry", "Loose")

@OptIn(ExperimentalTestApi::class)
@RunWith(AndroidJUnit4::class)
class WorkspaceTest : AppFixture(NAMES) {
    private fun id(name: String) = if (NAMES.indexOf(name) == 0) PID else "$PID-${NAMES.indexOf(name)}"

    private fun entry(name: String) = engine.state.value.project(id(name))!!

    private fun group(name: String, group: String) {
        runBlocking {
            engine.edit(id(name), Ops.projectGroup(group), quiet = true)
            // An edit takes the seed file's name: it goes back to the fixture's.
            engine.edit(id(name), Ops.projectRename(name), quiet = true)
        }
    }

    private fun openDrawer() {
        compose.waitUntilAtLeastOneExists(hasTestTag("indicator"), 20_000)
        compose.onNodeWithContentDescription("Workspaces and projects").performClick()
        compose.waitUntilAtLeastOneExists(hasTestTag("workspace"), 20_000)
    }

    private fun tab(name: String) = compose.onAllNodesWithText(name, useUnmergedTree = true)

    @Before
    fun grouped() {
        group("Ab", "Perso")
        group("Home", "Perso")
        group("Garden", "Work")
        group("Ferry", "Work")
        runBlocking { engine.setCurrent(PID) }
        compose.waitUntil(20_000) { tab("Home").fetchSemanticsNodes().isNotEmpty() }
    }

    private fun row(name: String) = hasText(name) and hasClickAction() and hasAnyAncestor(hasTestTag("drawer")) and !hasTestTag("workspace")

    @Test
    fun theDrawerOpensTheWorkspaceListAndASwitchChangesTheTabs() {
        openDrawer()
        compose.onNodeWithTag("workspace").assertExists()
        compose.onNodeWithTag("workspace").performClick()
        compose.waitUntilAtLeastOneExists(row("Work"), 20_000)
        compose.onNode(row("Other")).assertExists()
        compose.onNode(row("Work")).performClick()
        compose.waitUntil(20_000) { engine.state.value.prefs.workspace == "work" }

        compose.waitUntilAtLeastOneExists(hasTestTag("drawer-projects"), 20_000)
        compose.onNode(row("Garden")).performClick()
        compose.waitUntil(20_000) { engine.state.value.prefs.current == id("Garden") }
        compose.waitUntil(20_000) { tab("Ab").fetchSemanticsNodes().isEmpty() }
        tab("Garden").assertCountEquals(1)
        tab("Ferry").assertCountEquals(1)
    }

    @Test
    fun theDrawerReopensOnTheProjectsOfTheWorkspace() {
        openDrawer()
        compose.onNodeWithTag("workspace").performClick()
        compose.waitUntilAtLeastOneExists(row("Work"), 20_000)
        compose.onNode(row("Work")).performClick()
        compose.waitUntil(20_000) { engine.state.value.prefs.workspace == "work" }
        closeDrawer()
        openDrawer()
        compose.waitUntilAtLeastOneExists(hasTestTag("drawer-projects"), 20_000)
        compose.onNode(row("Garden")).assertExists()

        compose.onNodeWithTag("workspace").performClick()
        compose.waitUntilAtLeastOneExists(row("Perso"), 20_000)
        closeDrawer()
        openDrawer()
        compose.waitUntilAtLeastOneExists(hasTestTag("drawer-projects"), 20_000)
        compose.onNode(row("Garden")).assertExists()
    }

    private fun closeDrawer() {
        androidx.test.platform.app.InstrumentationRegistry.getInstrumentation().sendKeyDownUpSync(android.view.KeyEvent.KEYCODE_BACK)
        compose.waitUntilDoesNotExist(hasTestTag("workspace"), 20_000)
    }

    private fun drawer() = compose.onNodeWithTag("drawer", useUnmergedTree = true)

    private fun closedWidth(): Int {
        compose.waitUntilAtLeastOneExists(hasTestTag("indicator"), 20_000)
        return drawer().fetchSemanticsNode().size.width
    }

    private fun assertWhole(width: Int) {
        compose.waitForIdle()
        val node = drawer().fetchSemanticsNode()
        assertEquals(0f, node.positionInRoot.x, 0.5f)
        assertEquals(width, node.size.width)
        compose.onNodeWithTag("workspace").assertIsDisplayed()
        compose.onNodeWithTag("drawer-projects").assertIsDisplayed()
    }

    // A sheet narrower empty than full shows a strip at the edge when its content lands.
    @Test
    fun theDrawerIsAsWideClosedAsOpen() {
        val closed = closedWidth()
        openDrawer()
        compose.waitForIdle()
        assertEquals(closed, drawer().fetchSemanticsNode().size.width)
    }

    private fun rename(project: String, to: String) {
        runBlocking { engine.edit(id(project), Ops.projectRename(to), quiet = true) }
        compose.waitForIdle()
    }

    private fun widthDp() = with(compose.density) { drawer().fetchSemanticsNode().size.width.toDp().value }

    private fun widest() = minOf(300f, with(compose.density) { compose.onRoot().fetchSemanticsNode().size.width.toDp().value } - 56f)

    private fun cut(name: String): Boolean {
        val layouts = mutableListOf<TextLayoutResult>()
        compose.onNode(hasText(name) and hasAnyAncestor(hasTestTag("drawer")), useUnmergedTree = true)
            .performSemanticsAction(SemanticsActions.GetTextLayoutResult) { it(layouts) }
        return layouts.single().let { it.isLineEllipsized(0) }
    }

    @Test
    fun theDrawerFollowsTheLongestNameOfAnyWorkspaceAndStaysOffScreenClosed() {
        compose.waitUntilAtLeastOneExists(hasTestTag("indicator"), 20_000)
        assertEquals(240f, widthDp(), 0.5f)

        // Garden is in the workspace not shown.
        val long = "Garden and orchard plan 27"
        rename("Garden", long)
        val width = drawer().fetchSemanticsNode().size.width
        assertTrue("${widthDp()}dp", widthDp() > 250f && widthDp() < widest())
        val closed = drawer().fetchSemanticsNode().let { it.positionInRoot.x + it.size.width }
        assertTrue("closed, none of it shows: $closed", closed <= 0.5f)

        openDrawer()
        assertWhole(width)
        compose.onNodeWithTag("workspace").performClick()
        compose.waitUntilAtLeastOneExists(row("Work"), 20_000)
        compose.onNode(row("Work")).performClick()
        compose.waitUntilAtLeastOneExists(row(long), 20_000)
        assertEquals(width, drawer().fetchSemanticsNode().size.width)
        assertFalse(cut(long))
    }

    @Test
    fun aNameTooLongIsCutAtTheWidestDrawer() {
        val long = "A project whose name goes on far past what any phone drawer could hold"
        rename("Home", long)
        compose.waitUntilAtLeastOneExists(hasTestTag("indicator"), 20_000)
        openDrawer()
        compose.waitForIdle()
        assertEquals(widest(), widthDp(), 0.5f)
        assertTrue(cut(long))
    }

    @Test
    fun theDrawerComesBackWholeAfterASwipeAndABack() {
        val width = closedWidth()
        repeat(2) {
            openDrawer()
            assertWhole(width)
            drawer().performTouchInput { swipeLeft() }
            compose.waitUntilDoesNotExist(hasTestTag("workspace"), 20_000)
            openDrawer()
            assertWhole(width)
            closeDrawer()
        }
    }

    @Test
    fun theDrawerOpensWholeRightAfterLeavingSearch() {
        val width = closedWidth()
        repeat(2) {
            compose.onNodeWithContentDescription("Search").performClick()
            compose.waitUntilAtLeastOneExists(hasContentDescription("Close search"), 20_000)
            compose.onNodeWithContentDescription("Close search").performClick()
            openDrawer()
            assertWhole(width)
            closeDrawer()
        }
    }

    @Test
    fun backClosesTheDrawerBeforeLeavingTheApp() {
        openDrawer()
        androidx.test.platform.app.InstrumentationRegistry.getInstrumentation().sendKeyDownUpSync(android.view.KeyEvent.KEYCODE_BACK)
        compose.waitUntilDoesNotExist(hasTestTag("workspace"), 20_000)
        compose.onNodeWithContentDescription("Workspaces and projects").assertExists()
    }

    private fun switchTo(workspace: String) {
        openDrawer()
        compose.onNodeWithTag("workspace").performClick()
        compose.waitUntilAtLeastOneExists(row(workspace), 20_000)
        compose.onNode(row(workspace)).performClick()
        closeDrawer()
    }

    // The tab left is the second of its two, so the pager stands past the single one it goes to.
    @Test
    fun aWorkspaceOfOneProjectShowsItAloneAndSwitchingBackWorks() {
        val last = tabsOf(engine.state.value.projects, "perso").last().name
        tab(last).onFirst().performClick()
        compose.waitUntil(20_000) { engine.state.value.prefs.current == id(last) }

        switchTo("Other")
        compose.waitUntil(20_000) { engine.state.value.prefs.current == id("Loose") }
        compose.waitUntil(20_000) { tab("Ab").fetchSemanticsNodes().isEmpty() && tab("Home").fetchSemanticsNodes().isEmpty() }
        tab("Loose").assertCountEquals(1)
        compose.onNodeWithContentDescription("Add a task").performClick()
        compose.waitUntilAtLeastOneExists(hasSetTextAction(), 20_000)
        compose.onNode(hasSetTextAction()).performTextInput("TEST alone")
        compose.onNodeWithText("Save").performClick()
        compose.waitUntil(20_000) { entry("Loose").project.categories.any { c -> c.tasks.any { it.title == "TEST alone" } } }
        closeSheet()

        switchTo("Perso")
        compose.waitUntil(20_000) { tab("Loose").fetchSemanticsNodes().isEmpty() }
        tab("Ab").assertCountEquals(1)
        tab("Home").assertCountEquals(1)
    }

    private fun closeSheet() {
        androidx.test.platform.app.InstrumentationRegistry.getInstrumentation().sendKeyDownUpSync(android.view.KeyEvent.KEYCODE_BACK)
        waitSheetGone()
    }

    @Test
    fun otherHoldsTheUngroupedProjects() {
        openDrawer()
        compose.onNodeWithTag("workspace").performClick()
        compose.waitUntilAtLeastOneExists(row("Other"), 20_000)
        compose.onNode(row("Other")).performClick()
        compose.waitUntil(20_000) { engine.state.value.prefs.current == id("Loose") }
        compose.waitUntil(20_000) { tab("Home").fetchSemanticsNodes().isEmpty() }
        assertEquals("", entry("Loose").project.group)
    }

    @Test
    fun pinningFromTheMenuMarksTheTabAndLeadsItsWorkspace() {
        tab("Home").onFirst().performClick()
        compose.waitUntil(20_000) { engine.state.value.prefs.current == id("Home") }
        compose.onNodeWithContentDescription("More options").performClick()
        compose.waitUntilAtLeastOneExists(hasText("Pin project"), 20_000)
        compose.onNodeWithText("Pin project").performClick()
        compose.waitUntil(20_000) { entry("Home").project.pinned }
        compose.waitUntilAtLeastOneExists(hasContentDescription("Pinned"), 20_000)
        compose.onAllNodesWithText("Undo").assertCountEquals(0)
        assertEquals(id("Home"), engine.state.value.projects.first().id)

        compose.onNodeWithContentDescription("More options").performClick()
        compose.waitUntilAtLeastOneExists(hasText("Unpin project"), 20_000)
        compose.onNodeWithText("Unpin project").performClick()
        compose.waitUntil(20_000) { !entry("Home").project.pinned }
    }

    @Test
    fun aHeldDrawerRowOpensItsProjectSheet() {
        openDrawer()
        compose.onNode(row("Home")).performTouchInput { longClick() }
        compose.waitUntilAtLeastOneExists(hasText("Pin"), 20_000)
        compose.onNodeWithText("Workspace").assertExists()
    }
}
