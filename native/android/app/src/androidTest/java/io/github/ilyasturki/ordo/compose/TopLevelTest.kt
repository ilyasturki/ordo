package io.github.ilyasturki.ordo.compose

import android.view.KeyEvent
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.test.ExperimentalTestApi
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.assertTextEquals
import androidx.compose.ui.test.hasAnyAncestor
import androidx.compose.ui.test.hasClickAction
import androidx.compose.ui.test.hasContentDescription
import androidx.compose.ui.test.hasSetTextAction
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.isPopup
import androidx.compose.ui.test.longClick
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performScrollToNode
import androidx.compose.ui.test.performSemanticsAction
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.unit.dp
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import io.github.ilyasturki.ordo.compose.model.Category
import io.github.ilyasturki.ordo.compose.model.Ops
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

@OptIn(ExperimentalTestApi::class)
@RunWith(AndroidJUnit4::class)
class TopLevelTest : AppFixture(seed = "toplevel.json") {
    private val start = listOf("Renew the ferry pass", "Call the garage about the roof rack", "v1.2", "Write the release post", "—", "Buy a second charger", "Ideas", "Later")

    private val project get() = engine.state.value.project(PID)!!.project

    private fun tops() = project.tops.map { if (it.separator && it.title == "") "—" else it.title }

    private fun awaitTops(expected: List<String>) {
        runCatching { compose.waitUntil(20_000) { tops() == expected } }
        assertEquals(expected, tops())
    }

    private fun with(vararg added: Pair<Int, String>) = start.toMutableList().apply { for ((at, t) in added) add(at, t) }

    private val field = hasSetTextAction()

    private fun header(name: String) = compose.onNode(hasText(name) and hasClickAction())

    private fun menuItem(text: String) = run {
        compose.waitUntilAtLeastOneExists(isPopup(), 20_000)
        compose.onNode(hasText(text) and hasAnyAncestor(isPopup()))
    }

    private fun ready() {
        compose.waitUntilAtLeastOneExists(hasTestTag("list"), 20_000)
    }

    private fun hold(kind: String) {
        ready()
        compose.onNodeWithContentDescription("Add a task").performTouchInput { longClick() }
        compose.waitUntilAtLeastOneExists(hasText("Project"), 20_000)
        compose.onNodeWithText(kind).performClick()
        compose.waitUntilAtLeastOneExists(field, 20_000)
    }

    private fun typeAndAdd(text: String, button: String = "Add") {
        compose.waitUntilAtLeastOneExists(field, 20_000)
        compose.onNode(field).performTextInput(text)
        compose.onNodeWithText(button).performClick()
    }

    private fun shows(text: String) {
        compose.waitUntil(10_000) { runCatching { compose.onNodeWithText(text).assertIsDisplayed() }.isSuccess }
    }

    private fun openPage(header: String) {
        ready()
        compose.onNodeWithTag("list").performScrollToNode(hasText(header))
        header(header).performTouchInput { longClick() }
        compose.waitUntil(20_000) { pageHasFocus() }
        compose.waitUntilAtLeastOneExists(hasTestTag("categories"), 20_000)
    }

    // The notes outweigh a run of two rows: only a jump to one of them leaves the bar naming the run.
    private fun sightRun() {
        openPage("v1.2")
        compose.onNode(hasText("Renew the ferry pass") and hasAnyAncestor(hasTestTag("categories"))).performClick()
        compose.waitUntil(20_000) { runCatching { compose.onNodeWithTag("focus").assertTextEquals(Category.LOOSE_NAME) }.isSuccess }
    }

    @Test
    fun runsOfTopLevelRowsHaveNoTitleInTheListAndSayTopLevelInTheSearch() {
        ready()
        shows("Renew the ferry pass")
        compose.onNodeWithText("Untitled").assertDoesNotExist()
        compose.onNode(hasText("Top level") and hasAnyAncestor(hasTestTag("list"))).assertDoesNotExist()
        compose.onNodeWithContentDescription("Search").performClick()
        compose.waitUntilAtLeastOneExists(field, 20_000)
        compose.onNode(field).performTextInput("ferry")
        compose.waitUntilAtLeastOneExists(hasText("Top level") and hasAnyAncestor(hasTestTag("list")), 20_000)
    }

    @Test
    fun thePickerOffersTopLevelFromANoteAndTheTaskLandsLast() {
        openPage("v1.2")
        compose.onNodeWithText("Ideas").performClick()
        compose.waitUntil(20_000) { runCatching { compose.onNodeWithTag("focus").assertTextEquals("Ideas") }.isSuccess }
        compose.onNodeWithContentDescription("Add a task").performClick()
        compose.waitUntilAtLeastOneExists(field, 20_000)
        compose.onNode(hasText("Ideas") and hasClickAction() and hasAnyAncestor(sheetPane)).performClick()
        menuItem(Category.LOOSE_NAME).performClick()
        typeAndAdd("TEST last", button = "Save")
        awaitTops(start + "TEST last")

        back()
        waitSheetGone()
        val said = "Added “TEST last” at the top level"
        compose.waitUntilAtLeastOneExists(hasText(said), 20_000)
        shows("TEST last")
        compose.waitForIdle()
        assertTrue("clear of the snackbar", bounds("TEST last").bottom <= compose.onNodeWithTag("snackbar").fetchSemanticsNode().boundsInRoot.top)
        compose.onNodeWithText("Undo").performClick()
        awaitTops(start)
    }

    private fun back() = InstrumentationRegistry.getInstrumentation().sendKeyDownUpSync(KeyEvent.KEYCODE_BACK)

    private fun bounds(text: String) = compose.onNode(hasText(text) and hasClickAction()).fetchSemanticsNode().boundsInRoot

    @Test
    fun aRunOfTopLevelRowsStandsClearOfTheNotesAroundIt() {
        ready()
        compose.waitForIdle()
        val wide = with(compose.density) { 40.dp.toPx() } - 1
        fun gap(above: String, below: String) = bounds(below).top - bounds(above).bottom
        compose.onNodeWithTag("list").performScrollToNode(hasText("Write the release post"))
        assertTrue("above the run: ${gap("Export keeps separators", "Write the release post")}", gap("Export keeps separators", "Write the release post") >= wide)
        compose.onNodeWithTag("list").performScrollToNode(hasText("Ideas"))
        assertTrue("below the run: ${gap("Buy a second charger", "Ideas")}", gap("Buy a second charger", "Ideas") >= wide)
    }

    @Test
    fun aPinnedNoteOffersNoSeparatorAboveIt() {
        ready()
        compose.onNodeWithTag("list").performScrollToNode(hasText("Ideas"))
        header("Ideas").performClick()
        compose.waitUntilAtLeastOneExists(hasText("Add separator above"), 20_000)
        // Unclipped, as rows still under the screen are all clipped to one place.
        fun y(text: String) = compose.onNodeWithText(text).fetchSemanticsNode().positionInWindow.y
        compose.waitUntil(20_000) { y("Add separator above") < y("Add separator inside") }
        compose.onNodeWithText("Pin").performClick()
        compose.waitUntil(20_000) { project.categories.any { it.name == "Ideas" && it.pinned } }
        compose.onNodeWithTag("list").performScrollToNode(hasText("Ideas", substring = true))
        compose.onNode(hasText("Ideas", substring = true) and hasClickAction()).performClick()
        compose.waitUntilAtLeastOneExists(hasText("Add separator inside"), 20_000)
        compose.onNodeWithText("Add separator above").assertDoesNotExist()
    }

    @Test
    fun aNewNoteFromTheOverviewLandsAboveTheFirstNoteOnScreen() {
        ready()
        compose.onNodeWithContentDescription("More options").performClick()
        menuItem("Overview").performClick()
        compose.waitUntilAtLeastOneExists(hasTestTag("overview"), 20_000)
        compose.waitForIdle()
        compose.onNodeWithContentDescription("More options").performClick()
        menuItem("New top-level note").performClick()
        typeAndAdd("TEST seen")
        awaitTops(with(2 to "TEST seen"))
    }

    @Test
    fun moveOffersTopLevelFromInsideANote() {
        ready()
        compose.onNodeWithText("Sync after a restart").performClick()
        compose.waitUntil(20_000) { pageHasFocus() }
        compose.waitUntilAtLeastOneExists(hasContentDescription("More"), 20_000)
        compose.onNode(hasText("v1.2") and hasClickAction()).performClick()
        menuItem("Top level").performClick()
        awaitTops(start + "Sync after a restart")
        compose.waitUntilAtLeastOneExists(hasText("Top level") and hasClickAction(), 20_000)
        compose.onNode(hasText("Top level") and hasClickAction()).performClick()
        menuItem("Ideas").assertIsDisplayed()
        compose.onNode(hasText("Top level") and hasAnyAncestor(isPopup())).assertDoesNotExist()
    }

    private fun sheetNames(place: String) = compose.onNode(hasText(place) and hasAnyAncestor(sheetPane)).assertIsDisplayed()

    @Test
    fun aSeparatorFromTheHeldPlusLandsBelowTheRunInSight() {
        sightRun()
        hold("Separator")
        sheetNames(Category.LOOSE_NAME)
        // Not a tap, which the sheet still rising with the keyboard can dodge.
        compose.onNodeWithText("Add").performSemanticsAction(SemanticsActions.OnClick)
        awaitTops(with(2 to "—"))
        compose.waitUntilAtLeastOneExists(hasText("Added at the top level"), 20_000)
        waitSheetGone()
        compose.onNodeWithText("Undo").performClick()
        awaitTops(start)
    }

    @Test
    fun aNoteFromTheHeldPlusLandsBelowTheRunInSight() {
        sightRun()
        hold("Note")
        sheetNames(Category.LOOSE_NAME)
        typeAndAdd("TEST note")
        awaitTops(with(2 to "TEST note"))
    }

    @Test
    fun theSheetsOfTheHeldPlusNameTheNoteTheBarNames() {
        openPage("v1.2")
        compose.onNodeWithText("Ideas").performClick()
        compose.waitUntil(20_000) { runCatching { compose.onNodeWithTag("focus").assertTextEquals("Ideas") }.isSuccess }
        hold("Separator")
        sheetNames("Ideas")
        back()
        waitSheetGone()
        hold("Note")
        sheetNames("Ideas")
    }

    @Test
    fun anEmptyProjectOffersANewTaskThenATopLevelNote() {
        ready()
        val pid = runBlocking { engine.createProject("TEST bare")!!.also { engine.setCurrent(it) } }
        fun rows() = engine.state.value.project(pid)!!.project.tops.map { it.title to it.note }
        compose.waitUntilAtLeastOneExists(hasText("This project is empty"), 20_000)
        val task = compose.onNode(hasText("New task") and hasClickAction())
        val note = compose.onNode(hasText("New top-level note") and hasClickAction())
        assertTrue(task.fetchSemanticsNode().boundsInRoot.bottom <= note.fetchSemanticsNode().boundsInRoot.top)

        task.performClick()
        compose.waitUntilAtLeastOneExists(field, 20_000)
        sheetNames(Category.LOOSE_NAME)
        back()
        waitSheetGone()
        note.performClick()
        typeAndAdd("TEST heading")
        compose.waitUntil(20_000) { rows() == listOf("TEST heading" to true) }

        runBlocking {
            engine.edit(pid, Ops.delete(engine.state.value.project(pid)!!.project.tops.single().id), quiet = true)
            engine.setOverview(pid, true)
        }
        compose.waitUntilAtLeastOneExists(hasText("This project is empty"), 20_000)
        task.performClick()
        typeAndAdd("TEST first", button = "Save")
        compose.waitUntil(20_000) { rows() == listOf("TEST first" to false) }
    }

    private fun page() {
        compose.waitUntil(20_000) { pageHasFocus() }
        compose.waitUntilAtLeastOneExists(hasContentDescription("More"), 20_000)
    }

    private fun openSeparator() {
        ready()
        compose.onNodeWithTag("list").performScrollToNode(hasContentDescription("Separator"))
        compose.onNode(hasContentDescription("Separator")).performClick()
        page()
    }

    private fun moveFrom(from: String, to: String) {
        compose.waitUntilAtLeastOneExists(hasText(from) and hasClickAction(), 20_000)
        compose.onNode(hasText(from) and hasClickAction()).performClick()
        menuItem(to).performClick()
        compose.waitUntilAtLeastOneExists(hasText(to) and hasClickAction(), 20_000)
    }

    private fun under(note: String) = project.categories.first { it.name == note }.tasks.map { it.title }

    private fun leavePage() = closePage(hasTestTag("list"))

    @Test
    fun aTopLevelSeparatorIsNamedFromItsPage() {
        openSeparator()
        compose.onNode(field and hasText("Separator label")).performTextInput("TEST break")
        leavePage()
        awaitTops(start.map { if (it == "—") "TEST break" else it })
        shows("TEST break")
    }

    @Test
    fun aTopLevelSeparatorIsRenamedOnTheTopLevelRowsPage() {
        openPage("v1.2")
        compose.onNodeWithContentDescription("Edit separator").performClick()
        compose.waitUntilAtLeastOneExists(field, 20_000)
        compose.onNode(field).performTextInput("TEST break")
        compose.onNodeWithText("Rename").performClick()
        awaitTops(start.map { if (it == "—") "TEST break" else it })
        waitSheetGone()
        shows("TEST break")
    }

    @Test
    fun aTopLevelSeparatorMovesIntoANoteAndBack() {
        openSeparator()
        moveFrom(Category.LOOSE_NAME, "Ideas")
        awaitTops(start - "—")
        assertEquals("", under("Ideas").last())
        moveFrom("Ideas", Category.LOOSE_NAME)
        awaitTops(start - "—" + "—")
    }

    @Test
    fun aTopLevelSeparatorIsDeletedFromItsPageAndUndone() {
        openSeparator()
        compose.onNodeWithContentDescription("More").performClick()
        menuItem("Delete").performClick()
        awaitTops(start - "—")
        compose.waitUntilAtLeastOneExists(hasText("Undo"), 20_000)
        compose.onNodeWithText("Undo").performClick()
        awaitTops(start)
    }

    @Test
    fun aNoteAndASeparatorInsideANoteMoveToTheTopLevel() {
        ready()
        val ideas = project.categories.first { it.name == "Ideas" }
        runBlocking {
            engine.edit(PID, Ops.separator(ideas.id, "", "TEST split"), quiet = true)
            engine.edit(PID, Ops.note(ideas.id, "", "TEST line"), quiet = true)
        }
        fun open(title: String) {
            compose.onNodeWithTag("list").performScrollToNode(hasText(title))
            compose.onNodeWithText(title).performClick()
            page()
        }
        open("TEST split")
        moveFrom("Ideas", Category.LOOSE_NAME)
        awaitTops(start + "TEST split")
        leavePage()

        // A note at the top level is a top-level note, which has no page of its own: this one closes.
        open("TEST line")
        compose.onNode(hasText("Ideas") and hasClickAction()).performClick()
        menuItem(Category.LOOSE_NAME).performClick()
        compose.waitUntil(20_000) { !pageHasFocus() }
        awaitTops(start + "TEST split" + "TEST line")
        assertTrue(project.tops.last().note)
        compose.waitUntilAtLeastOneExists(hasText("Moved to the top level"), 20_000)
        compose.onNodeWithText("Undo").performClick()
        awaitTops(start + "TEST split")
        assertTrue("TEST line" in under("Ideas"))
    }

    @Test
    fun reverseSendsEveryTopLevelRow() {
        ready()
        compose.onNodeWithContentDescription("More options").performClick()
        menuItem("Reverse top-level order").performClick()
        awaitTops(start.reversed())
    }

    @Test
    fun aNoteMenuAddsASeparatorAboveIt() {
        ready()
        compose.onNodeWithTag("list").performScrollToNode(hasText("Ideas"))
        header("Ideas").performClick()
        compose.waitUntilAtLeastOneExists(hasText("Add separator above"), 20_000)
        compose.onNodeWithText("Add separator above").performClick()
        compose.waitUntilAtLeastOneExists(hasText("Separator label"), 20_000)
        typeAndAdd("TEST break")
        awaitTops(with(6 to "TEST break"))
        shows("TEST break")
    }

    @Test
    fun theTopLevelRowsPageDrawsAnUnnamedSeparatorsBar() {
        openPage("v1.2")
        compose.onNodeWithContentDescription("Separator").assertIsDisplayed()
        compose.onNodeWithContentDescription("Edit separator").performClick()
        compose.waitUntilAtLeastOneExists(hasText("Delete separator"), 20_000)
        compose.onNodeWithText("Separator").assertIsDisplayed()
        compose.onNodeWithText("Delete separator").performClick()
        compose.waitUntilAtLeastOneExists(hasText("Delete separator?"), 20_000)
        compose.onNodeWithText("Delete").performClick()
        awaitTops(start - "—")
    }

    @Test
    fun aNewNoteLandsAboveTheNoteInSightAndIsOnScreen() {
        openPage("v1.2")
        compose.onNodeWithText("Later").performClick()
        compose.waitUntil(20_000) { runCatching { compose.onNodeWithTag("focus").assertTextEquals("Later") }.isSuccess }
        compose.onNodeWithContentDescription("More options").performClick()
        menuItem("New top-level note").performClick()
        typeAndAdd("TEST above Later")
        awaitTops(with(7 to "TEST above Later"))
        compose.waitUntil(20_000) { runCatching { header("TEST above Later").assertIsDisplayed() }.isSuccess }
        compose.waitUntil(20_000) { runCatching { compose.onNodeWithTag("focus").assertTextEquals("TEST above Later") }.isSuccess }
    }

    @Test
    fun aNewNoteFromTheTopLevelRowsPageLandsAboveTheFirstRowOnScreen() {
        openPage("v1.2")
        compose.onNodeWithContentDescription("New top-level note").performClick()
        typeAndAdd("TEST first")
        awaitTops(with(0 to "TEST first"))
        shows("TEST first")
    }

    @Test
    fun theFilterHasOneTopLevelEntry() {
        ready()
        compose.onNodeWithContentDescription("Filter").performClick()
        compose.waitUntilAtLeastOneExists(hasText("Top-level rows"), 20_000)
        compose.onNodeWithText(Category.LOOSE_NAME).performClick()
        compose.waitUntil(20_000) { engine.state.value.views[PID]?.filter?.categories == setOf(Category.LOOSE) }
    }
}
