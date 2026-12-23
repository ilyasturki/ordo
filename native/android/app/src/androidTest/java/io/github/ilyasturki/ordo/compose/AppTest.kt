package io.github.ilyasturki.ordo.compose

import android.content.Intent
import android.view.KeyEvent
import android.view.inspector.WindowInspector
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.test.ExperimentalTestApi
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.SemanticsNodeInteraction
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.assertIsNotEnabled
import androidx.compose.ui.test.assertIsOff
import androidx.compose.ui.test.assertIsOn
import androidx.compose.ui.test.getUnclippedBoundsInRoot
import androidx.compose.ui.test.hasAnyAncestor
import androidx.compose.ui.test.hasAnyDescendant
import androidx.compose.ui.test.hasClickAction
import androidx.compose.ui.test.hasContentDescription
import androidx.compose.ui.test.hasParent
import androidx.compose.ui.test.hasSetTextAction
import androidx.compose.ui.test.hasStateDescription
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.isFocused
import androidx.compose.ui.test.isPopup
import androidx.compose.ui.test.onAllNodesWithContentDescription
import androidx.compose.ui.test.onFirst
import androidx.compose.ui.test.onLast
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performImeAction
import androidx.compose.ui.test.performScrollTo
import androidx.compose.ui.test.performScrollToKey
import androidx.compose.ui.test.performScrollToNode
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.test.performTextReplacement
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.longClick
import androidx.compose.ui.unit.DpRect
import androidx.compose.ui.unit.height
import androidx.compose.ui.unit.width
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.runner.lifecycle.ActivityLifecycleMonitorRegistry
import androidx.test.runner.lifecycle.Stage
import io.github.ilyasturki.ordo.compose.model.Filter
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Test
import org.junit.runner.RunWith

@OptIn(ExperimentalTestApi::class)
@RunWith(AndroidJUnit4::class)
class AppTest : AppFixture() {
    private fun statusOf(title: String, status: String): SemanticsMatcher =
        hasContentDescription("$status, change status") and hasParent(hasText(title, substring = true))

    // The top bar can name the same category, without the header's click.
    private fun header(name: String) = compose.onNode(hasText(name) and hasClickAction())

    // Under the v2 rules the popup composes after the click that opens it returns.
    private fun menuItem(text: String): SemanticsNodeInteraction {
        compose.waitUntilAtLeastOneExists(isPopup(), 20_000)
        return compose.onNode(hasText(text) and hasAnyAncestor(isPopup()))
    }

    // At the list's bottom edge, the + covers a header's chevron.
    private fun headerToTop(name: String) {
        val cat = engine.state.value.project(PID)!!.project.categories.first { it.name == name }
        compose.waitUntilAtLeastOneExists(hasTestTag("list"), 20_000)
        compose.onNodeWithTag("list").performScrollToKey("c:${cat.id}")
    }

    // No activity is on screen for a moment as one replaces another, and the rule then throws.
    private fun waitAcrossPages(matcher: SemanticsMatcher) = compose.waitUntil(20_000) {
        runCatching { compose.onAllNodes(matcher).fetchSemanticsNodes().isNotEmpty() }.getOrDefault(false)
    }

    private fun openTask(title: String) {
        scrollTo(title)
        compose.onNodeWithText(title).performClick()
        waitAcrossPages(hasContentDescription("More"))
    }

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

    // The first back may only close the keyboard.
    private fun backUntil(gone: String) {
        repeat(3) {
            if (compose.onAllNodesWithContentDescription(gone).fetchSemanticsNodes().isNotEmpty()) back()
        }
        compose.onNodeWithContentDescription(gone).assertDoesNotExist()
    }

    @Test
    fun theUnderlineSitsUnderTheOnlyTab() {
        scrollTo("Tap a row to focus it")
        val bar = compose.onNodeWithTag("indicator", useUnmergedTree = true).getUnclippedBoundsInRoot()
        val label = compose.onNodeWithText("Ordo", useUnmergedTree = true).getUnclippedBoundsInRoot()
        assertEquals(label.left.value, bar.left.value, 1f)
        assertEquals(label.width.value, bar.width.value, 1f)
    }

    @Test
    fun theFilterCountsWhatItHidesAndAPeekShowsIt() {
        runBlocking { engine.setFilter(PID, Filter(statuses = setOf("todo"))) }
        scrollTo("3 hidden by the filter")
        compose.onNodeWithText("Write the install guide").assertDoesNotExist()
        compose.onNodeWithText("3 hidden by the filter").performClick()
        scrollTo("Hide the 3 filtered out")
        compose.onNodeWithText("Write the install guide", substring = true).assertExists()
        compose.onNodeWithText("Hide the 3 filtered out").performClick()
        compose.onNodeWithText("Write the install guide").assertDoesNotExist()
        compose.onNodeWithText("3 hidden by the filter").assertExists()
    }

    @Test
    fun aFinishedRowStaysWhereItIs() {
        val before = engine.state.value.project(PID)!!.project.categories[0].tasks.map { it.id }
        scrollTo("Export a project as Markdown")
        compose.onNode(statusOf("Export a project as Markdown", "Todo")).performClick()
        compose.waitUntil(20_000) { task("Export a project as Markdown")?.status == "in_progress" }
        compose.onNode(statusOf("Export a project as Markdown", "In Progress")).performClick()
        compose.waitUntil(20_000) { task("Export a project as Markdown")?.status == "completed" }
        compose.onNode(statusOf("Export a project as Markdown", "Completed")).assertExists()
        assertEquals(before, engine.state.value.project(PID)!!.project.categories[0].tasks.map { it.id })
    }

    @Test
    fun aFinishedRowKeepsItsMarks() {
        scrollTo("Shared action layer")
        assertEquals("completed", task("Shared action layer")?.status)
        compose.onNode(hasText("Shared action layer") and hasText("Low")).assertExists()
    }

    @Test
    fun aSeparatorReadsAsTyped() {
        scrollTo("Later")
        compose.onNodeWithText("Later").assertExists()
    }

    @Test
    fun aSeparatorLandsFirstInItsCategoryWithNoLabelNeeded() {
        scrollTo("Research")
        header("Research").performClick()
        compose.onNodeWithText("Add separator inside").performClick()
        compose.onNodeWithText("Add").performClick()
        compose.waitUntil(20_000) { engine.state.value.project(PID)!!.project.categories.first { it.name == "Research" }.tasks.first().separator }
        assertEquals("", engine.state.value.project(PID)!!.project.categories.first { it.name == "Research" }.tasks.first().title)
    }

    @Test
    fun anUnlabelledSeparatorOpensLikeALabelledOne() {
        scrollTo("Research")
        header("Research").performClick()
        compose.onNodeWithText("Add separator inside").performClick()
        compose.onNodeWithText("Add").performClick()
        compose.waitUntilAtLeastOneExists(hasContentDescription("Separator"), 20_000)
        waitSheetGone()
        compose.onNodeWithTag("list").performScrollToNode(hasContentDescription("Separator"))
        compose.onNodeWithContentDescription("Separator").performClick()
        waitAcrossPages(hasText("Separator label"))
    }

    @Test
    fun aNoteLandsFirstInItsCategoryAndOpensAsANote() {
        scrollTo("Research")
        header("Research").performClick()
        compose.onNodeWithText("Add a note").performClick()
        compose.onNodeWithText("Add").assertIsNotEnabled()
        compose.onNode(hasSetTextAction()).performTextInput("Ask Sam first")
        compose.onNode(hasSetTextAction()).performImeAction()
        compose.waitUntil(20_000) { engine.state.value.project(PID)!!.project.categories.first { it.name == "Research" }.tasks.first().note }
        waitSheetGone()
        scrollTo("Ask Sam first")
        compose.onNodeWithText("Ask Sam first").performClick()
        waitAcrossPages(hasContentDescription("More"))
        compose.onNodeWithText("Mark done").assertDoesNotExist()
        compose.onNodeWithText("Priority").assertDoesNotExist()
    }

    @Test
    fun aTaskTurnsIntoANoteFromItsMenuAndBack() {
        openTask("Export a project as Markdown")
        compose.onNodeWithContentDescription("More").performClick()
        menuItem("Turn into note").performClick()
        compose.waitUntil(20_000) { task("Export a project as Markdown")?.note == true }
        compose.onNodeWithContentDescription("Mark done").assertDoesNotExist()
        compose.onNodeWithContentDescription("More").performClick()
        menuItem("Turn into task").performClick()
        compose.waitUntil(20_000) { task("Export a project as Markdown")?.status == "todo" }
        waitAcrossPages(hasContentDescription("Mark done"))
    }

    @Test
    fun aNoteTakesADescriptionOnItsPageAndKeepsItBothWays() {
        openTask("Export a project as Markdown")
        compose.onAllNodes(hasSetTextAction())[1].performClick()
        compose.onAllNodes(hasSetTextAction())[1].performTextInput("Said Sam")
        compose.waitUntil(20_000) { task("Export a project as Markdown")?.description == "Said Sam" }
        compose.onNodeWithContentDescription("More").performClick()
        menuItem("Turn into note").performClick()
        compose.waitUntil(20_000) { task("Export a project as Markdown")?.let { it.note && it.description == "Said Sam" } == true }
        compose.onNodeWithContentDescription("Add an image").assertExists()
        compose.onAllNodes(hasSetTextAction())[1].performClick()
        compose.onAllNodes(hasSetTextAction())[1].performTextInput(", twice")
        compose.waitUntil(20_000) { task("Export a project as Markdown")?.description == "Said Sam, twice" }
        closePage(hasContentDescription("Add a task"))
        scrollTo("Said Sam, twice")
        compose.onNodeWithText("Said Sam, twice").assertIsDisplayed()
    }

    @Test
    fun theFilterRefusesANoteItWouldHide() {
        runBlocking { engine.setFilter(PID, Filter(tags = setOf("blue"))) }
        scrollTo("Research")
        header("Research").performClick()
        compose.onNodeWithText("Add a note").performClick()
        compose.waitUntilAtLeastOneExists(hasText("Clear the filter to add a note here"), 20_000)
    }

    @Test
    fun aNoteAddedUnderTheFilterShowsWithItsSectionAndTakesATag() {
        runBlocking { engine.setFilter(PID, Filter(statuses = setOf("todo"))) }
        scrollTo("Research")
        header("Research").performClick()
        compose.onNodeWithText("Add a note").performClick()
        compose.onNode(hasSetTextAction()).performTextInput("Ask Sam first")
        compose.onNode(hasSetTextAction()).performImeAction()
        waitSheetGone()
        scrollTo("Ask Sam first")
        compose.onNodeWithText("Ask Sam first").performClick()
        waitAcrossPages(hasText("Colour"))
        compose.onNodeWithText("Colour").performClick()
        compose.onNodeWithText("Cyan").performClick()
        compose.waitUntil(20_000) { task("Ask Sam first")?.tagColor == "cyan" }
        compose.onNodeWithText("Priority").assertDoesNotExist()
        compose.onNodeWithText("Medium").assertDoesNotExist()
    }

    @Test
    fun theAddSheetShowsEachValueInPlaceOfItsIcon() {
        compose.waitUntilAtLeastOneExists(hasContentDescription("Add a task"), 20_000)
        compose.onNodeWithContentDescription("Add a task").performClick()
        compose.onNodeWithContentDescription("Priority").performClick()
        menuItem("Medium").assertExists()
        menuItem("None").assertDoesNotExist()
        menuItem("High").performClick()
        compose.onNode(hasContentDescription("Priority") and hasStateDescription("High")).assertIsDisplayed()
        compose.onNodeWithContentDescription("Colour").performClick()
        compose.onNodeWithText("Green").performClick()
        compose.onNode(hasContentDescription("Colour") and hasStateDescription("Green")).assertIsDisplayed()
        compose.onNodeWithContentDescription("Description").performClick()
        compose.onNodeWithText("Add a description").assertIsDisplayed()
        compose.onNodeWithContentDescription("Description").assertDoesNotExist()
    }

    // The sheet rises with the keyboard for a while after the typing starts: a tap before it rests lands where Save was.
    private fun saveOnceTheSheetRests() {
        var last: DpRect? = null
        compose.waitUntil(20_000) {
            val now = compose.onNodeWithText("Save").getUnclippedBoundsInRoot()
            (now == last).also {
                last = now
                if (!it) Thread.sleep(300)
            }
        }
        compose.onNodeWithText("Save").performClick()
    }

    @Test
    fun saveAddsTheTaskAndChainsTheNextAfterIt() {
        compose.waitUntilAtLeastOneExists(hasTestTag("list"), 20_000)
        compose.onNodeWithContentDescription("Add a task").performClick()
        compose.onNode(hasSetTextAction()).performTextInput("Water the plants")
        saveOnceTheSheetRests()
        compose.waitUntil(20_000) { task("Water the plants") != null }
        compose.onNodeWithText("New task").assertIsDisplayed()
        compose.onNode(hasSetTextAction()).performTextInput("Feed the cat")
        saveOnceTheSheetRests()
        compose.waitUntil(20_000) { task("Feed the cat") != null }
        val titles = engine.state.value.project(PID)!!.project.categories.first { c -> c.tasks.any { it.title == "Feed the cat" } }.tasks.map { it.title }
        assertEquals(titles.indexOf("Water the plants") + 1, titles.indexOf("Feed the cat"))
        compose.onNodeWithText("New task").assertIsDisplayed()
    }

    @Test
    fun theTaskPageNamesColourUntilItIsSetAndAPriorityAsMedium() {
        openTask("Drag to reorder")
        compose.onNodeWithText("Colour").performClick()
        compose.onNodeWithText("Cyan").performClick()
        compose.waitUntil(20_000) { task("Drag to reorder")?.tagColor == "cyan" }
        compose.onNodeWithText("Colour").assertDoesNotExist()
        compose.onNodeWithText("Priority").assertDoesNotExist()
        compose.onNodeWithText("Medium").performClick()
        menuItem("None").assertDoesNotExist()
        menuItem("High").performClick()
        compose.waitUntil(20_000) { task("Drag to reorder")?.priority == "high" }
        compose.onNodeWithText("High").performClick()
        menuItem("Medium").performClick()
        compose.waitUntil(20_000) { task("Drag to reorder")?.priority == "" }
    }

    @Test
    fun underAFilterASeparatorIsAddedAndDrawnInItsPlace() {
        runBlocking { engine.setFilter(PID, Filter(statuses = setOf("completed"))) }
        scrollTo("Research")
        header("Research").performClick()
        compose.onNodeWithText("Add separator inside").performClick()
        compose.onNode(hasSetTextAction()).performTextInput("TEST Later")
        compose.onNodeWithText("Add").performClick()
        compose.waitUntil(20_000) { task("TEST Later")?.separator == true }
        compose.onNodeWithTag("list").performScrollToNode(hasText("TEST Later", substring = true))
    }

    // The second header tap comes while the first sheet is still leaving, as a quick hand's does.
    @Test
    fun twoSeparatorsAddedInARowKeepTheirOrder() {
        scrollTo("Research")
        for (label in listOf("TEST One", "TEST Two")) {
            // The leaving sheet swallows a tap that lands on it.
            compose.waitUntil(5_000) {
                val menu = compose.onAllNodes(hasText("Add separator inside"))
                if (menu.fetchSemanticsNodes().isEmpty()) header("Research").performClick()
                menu.fetchSemanticsNodes().isNotEmpty()
            }
            compose.onNodeWithText("Add separator inside").performClick()
            compose.onNode(hasSetTextAction()).performTextInput(label)
            compose.onNodeWithText("Add").performClick()
            compose.waitUntil(20_000) { task(label) != null }
        }
        val research = engine.state.value.project(PID)!!.project.categories.first { it.name == "Research" }
        assertEquals(listOf("TEST One", "TEST Two"), research.tasks.take(2).map { it.title })
    }

    @Test
    fun theSectionRowKeepsTheRowsUnderASeparator() {
        compose.waitUntilAtLeastOneExists(hasContentDescription("Filter"), 20_000)
        compose.onNodeWithContentDescription("Filter").performClick()
        val inSheet = hasAnyAncestor(hasAnyDescendant(hasContentDescription("Filter on")))
        compose.onNode(hasText("Later") and hasClickAction() and inSheet).performScrollTo().performClick()
        val later = task("Later")!!.id
        compose.waitUntil(20_000) { engine.state.value.views[PID]?.filter == Filter(sections = setOf(later)) }
        InstrumentationRegistry.getInstrumentation().sendKeyDownUpSync(KeyEvent.KEYCODE_BACK)
        compose.waitUntilDoesNotExist(hasText("Drag to reorder"), 20_000)
        scrollTo("Recurring tasks")
        compose.onNodeWithText("Recurring tasks").assertIsDisplayed()
        compose.onNodeWithText("Compare htmx and plain fetch").assertDoesNotExist()
    }

    @Test
    fun theFilterSwitchTurnsItOffAndBackOnKeepingItsValues() {
        val high = Filter(priorities = setOf("high"))
        runBlocking { engine.setFilter(PID, high) }
        scrollTo("hidden by the filter")
        compose.onNodeWithContentDescription("Filter, on").performClick()
        compose.onNodeWithContentDescription("Filter on").assertIsOn().performClick()
        compose.waitUntil(20_000) { engine.state.value.views[PID]?.filter == high.copy(off = true) }
        compose.onNodeWithContentDescription("Filter on").assertIsOff()
        compose.onNodeWithContentDescription("Filter, off").assertExists()
        compose.waitUntil(20_000) { compose.onAllNodes(hasText("hidden by the filter", substring = true)).fetchSemanticsNodes().isEmpty() }

        compose.onNodeWithContentDescription("Filter on").performClick()
        compose.waitUntil(20_000) { engine.state.value.views[PID]?.filter == high }
        compose.onNodeWithContentDescription("Filter, on").assertExists()
    }

    @Test
    fun aChangeInTheFilterSheetTurnsTheFilterOn() {
        runBlocking { engine.setFilter(PID, Filter(off = true, priorities = setOf("high"))) }
        compose.waitUntilAtLeastOneExists(hasContentDescription("Filter, off"), 20_000)
        compose.onNodeWithContentDescription("Filter, off").performClick()
        compose.onNodeWithContentDescription("Filter on").assertIsOff()
        compose.onNode(hasText("Low") and hasAnyAncestor(hasContentDescription("Filter on").let { hasAnyDescendant(it) })).performClick()
        compose.waitUntil(20_000) { engine.state.value.views[PID]?.filter == Filter(priorities = setOf("high", "low")) }
        compose.onNodeWithContentDescription("Filter on").assertIsOn()
    }

    @Test
    fun theFilterSwitchWaitsForAValue() {
        compose.waitUntilAtLeastOneExists(hasContentDescription("Filter"), 20_000)
        compose.onNodeWithContentDescription("Filter").performClick()
        compose.onNodeWithContentDescription("Filter on").assertIsNotEnabled()
    }

    @Test
    fun theFilterRefusesATaskItWouldHide() {
        runBlocking { engine.setFilter(PID, Filter(priorities = setOf("high"))) }
        scrollTo("hidden by the filter")
        compose.onNodeWithContentDescription("Add a task").performClick()
        compose.onNodeWithText("Clear the filter to add a task here").assertExists()
        compose.onNode(hasSetTextAction()).performTextInput("Water the plants")
        compose.onNodeWithText("Save").assertIsNotEnabled()
        compose.onNodeWithContentDescription("Priority").performClick()
        menuItem("High").performClick()
        compose.waitUntilDoesNotExist(hasText("Clear the filter to add a task here"), 20_000)
        saveOnceTheSheetRests()
        compose.waitUntil(20_000) { task("Water the plants")?.priority == "high" }
    }

    @Test
    fun theAddSheetPutsTheTaskFirstInItsCategory() {
        compose.waitUntilAtLeastOneExists(hasTestTag("list"), 20_000)
        compose.onNodeWithContentDescription("Add a task").performClick()
        compose.onNode(hasSetTextAction()).performTextInput("Water the plants")
        compose.onNode(hasSetTextAction()).performImeAction()
        compose.waitUntil(20_000) { task("Water the plants") != null }
        assertEquals("Water the plants", engine.state.value.project(PID)!!.project.categories[0].tasks.first().title)
    }

    // Where the keyboard starts on the screen, in dp; null while it is down.
    private fun keyboardTop(): Float? {
        var top: Float? = null
        InstrumentationRegistry.getInstrumentation().runOnMainSync {
            for (window in WindowInspector.getGlobalWindowViews()) {
                val insets = ViewCompat.getRootWindowInsets(window) ?: continue
                if (insets.isVisible(WindowInsetsCompat.Type.ime())) {
                    top = (window.height - insets.getInsets(WindowInsetsCompat.Type.ime()).bottom) / compose.density.density
                }
            }
        }
        return top
    }

    // The sheet sits on the keyboard, and the back that takes the keyboard down takes the sheet with it.
    private fun assertTheSheetRidesTheKeyboard() {
        val pane = SemanticsMatcher.keyIsDefined(SemanticsProperties.PaneTitle) and hasAnyDescendant(hasSetTextAction())
        compose.waitUntil(30_000) { keyboardTop() != null }
        compose.waitUntil(30_000) {
            compose.onNode(hasSetTextAction()).getUnclippedBoundsInRoot().bottom.value <= keyboardTop()!!
        }
        back()
        compose.waitUntil(30_000) { keyboardTop() == null }
        compose.waitUntil(30_000) { compose.onAllNodes(pane).fetchSemanticsNodes().isEmpty() }
    }

    @Test
    fun theNameSheetRidesTheKeyboard() {
        scrollTo("Tap a row to focus it")
        compose.onNodeWithText("Ordo").performClick()
        assertTheSheetRidesTheKeyboard()
    }

    @Test
    fun theAddSheetRidesTheKeyboard() {
        scrollTo("Tap a row to focus it")
        compose.onNodeWithContentDescription("Add a task").performClick()
        assertTheSheetRidesTheKeyboard()
    }

    @Test
    fun theCloudShowsOnlyOnceAnEditWaitsThroughFailures() {
        Thread.sleep(1_500)
        compose.onNodeWithContentDescription("Not synced").assertDoesNotExist()
        scrollTo("Recurring tasks")
        compose.onNode(statusOf("Recurring tasks", "Todo")).performClick()
        compose.waitUntil(15_000) { compose.onAllNodesWithContentDescription("Not synced").fetchSemanticsNodes().isNotEmpty() }
        compose.onNodeWithContentDescription("Not synced").performClick()
        compose.onNodeWithText("Can't reach your server").assertIsDisplayed()
        compose.onNodeWithText("1 edit waits safely on this phone.").assertIsDisplayed()
        compose.onNodeWithText("Retry").assertIsDisplayed()
    }

    @Test
    fun aPhotoWaitingOnThePhoneShowsAndCountsInTheExplanation() {
        val images = engine.images
        val temp = images.newTemp().apply { writeBytes(byteArrayOf(0x89.toByte(), 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 1, 2, 3)) }
        val kept = images.keep(temp, "offline.png")
        runBlocking { engine.attach(PID, task("Recurring tasks")!!.id, listOf(kept)) }
        compose.waitUntilAtLeastOneExists(hasContentDescription("Not synced"), 20_000)
        compose.onNodeWithContentDescription("Not synced").performClick()
        compose.waitUntilAtLeastOneExists(hasText("1 edit and 1 photo wait safely on this phone."), 20_000)
        back()
        compose.waitUntil(20_000) { compose.onAllNodes(hasText("1 edit and 1 photo wait safely on this phone.")).fetchSemanticsNodes().isEmpty() }
        openTask("Recurring tasks")
        compose.waitUntilAtLeastOneExists(hasContentDescription("offline"), 20_000)
        compose.onNodeWithContentDescription("Remove offline").assertIsDisplayed()
    }

    @Test
    fun aSubtaskAddedOnTheTaskPageStartsWhereTheFieldsTextDoes() {
        openTask("Tap a row to focus it")
        val image = compose.onNodeWithContentDescription("Add an image").getUnclippedBoundsInRoot()
        val more = compose.onNodeWithContentDescription("More").getUnclippedBoundsInRoot()
        assertEquals("the image button sits in the top bar", more.top.value, image.top.value, 1f)
        val field = compose.onNodeWithText("Add a subtask", useUnmergedTree = true).getUnclippedBoundsInRoot()
        addUnder("Add a subtask", "Check the edge")
        compose.waitUntil(20_000) { task("Check the edge")?.parentId == task("Tap a row to focus it")?.id }
        compose.waitUntil(20_000) { compose.onAllNodes(hasText("Check the edge") and hasSetTextAction().not(), useUnmergedTree = true).fetchSemanticsNodes().isNotEmpty() }
        val title = compose.onNode(hasText("Check the edge") and hasSetTextAction().not(), useUnmergedTree = true).getUnclippedBoundsInRoot()
        assertEquals(field.left.value, title.left.value, 1f)
    }

    // The empty field the hint sits in.
    private fun addUnder(hint: String, text: String) {
        val at = compose.onNodeWithText(hint, useUnmergedTree = true).getUnclippedBoundsInRoot()
        val field = compose.onAllNodes(hasSetTextAction()).fetchSemanticsNodes().indexOfFirst { n ->
            with(compose.density) { n.boundsInRoot.top.toDp() <= at.top && n.boundsInRoot.bottom.toDp() >= at.bottom }
        }
        compose.onAllNodes(hasSetTextAction())[field].performTextInput(text)
        compose.onAllNodes(hasSetTextAction())[field].performImeAction()
    }

    @Test
    fun aTaskPageAddsANoteUnderItAndNamesEveryRowAboveIt() {
        val drag = task("Drag to reorder")!!
        openTask("Drag to reorder")
        compose.onNodeWithText("Web UI for the phone").assertExists()
        addUnder("Add a note", "TEST a note under")
        compose.waitUntil(20_000) { task("TEST a note under")?.let { it.parentId == drag.id && it.note } == true }
        addUnder("Add a subtask", "TEST deep")
        compose.waitUntil(20_000) { task("TEST deep")?.parentId == drag.id }
        compose.waitUntilAtLeastOneExists(hasText("TEST deep") and hasSetTextAction().not(), 20_000)
        compose.onNode(hasText("TEST deep") and hasSetTextAction().not()).performClick()
        waitAcrossPages(hasText("›"))
        compose.onNodeWithText("Drag to reorder").assertExists()
        compose.onNodeWithText("Web UI for the phone").performClick()
        waitAcrossPages(hasText("Pairing link login"))
    }

    // The status circle on the row with that title.
    private fun statusOf(title: String): SemanticsNodeInteraction {
        val row = compose.onNode(hasText(title) and hasSetTextAction().not(), useUnmergedTree = true).getUnclippedBoundsInRoot()
        val circles = hasContentDescription(", change status", substring = true)
        val i = compose.onAllNodes(circles).fetchSemanticsNodes().indexOfFirst { n ->
            with(compose.density) { n.boundsInRoot.top.toDp() <= row.bottom && n.boundsInRoot.bottom.toDp() >= row.top }
        }
        return compose.onAllNodes(circles)[i]
    }

    @Test
    fun backLetsGoOfTheNoteFieldAddsWhatItHoldsAndTheNextTapLands() {
        val drag = task("Drag to reorder")!!
        openTask("Drag to reorder")
        compose.onNodeWithText("Add a note", useUnmergedTree = true).performClick()
        compose.waitUntil(20_000) { keyboardIsUp() }
        compose.onNode(hasSetTextAction() and isFocused()).performTextInput("TEST said before Back")
        back()
        compose.waitUntil(20_000) { !keyboardIsUp() }
        compose.waitUntil(20_000) { compose.onAllNodes(hasSetTextAction() and isFocused()).fetchSemanticsNodes().isEmpty() }
        compose.waitUntil(20_000) { task("TEST said before Back")?.let { it.parentId == drag.id && it.note } == true }
        back()
        waitAcrossPages(hasContentDescription("Add a task"))
        scrollTo("Export a project as Markdown")
        statusOf("Export a project as Markdown").performClick()
        compose.waitUntil(20_000) { task("Export a project as Markdown")?.status != "todo" }
    }

    @Test
    fun theTaskPageShowsWhatIsSetAndMarkDoneStaysOnIt() {
        openTask("Tap a row to focus it")
        compose.onNodeWithContentDescription("Mark done").assertIsDisplayed()
        compose.onNodeWithText("Medium").assertExists()
        compose.onNodeWithText("Green").assertExists()
        compose.onNodeWithContentDescription("Status: Todo").assertExists()
        compose.onNodeWithText("Add a description").assertExists()
        compose.onNodeWithContentDescription("Mark done").performClick()
        compose.waitUntil(20_000) { task("Tap a row to focus it")?.status == "completed" }
        compose.waitUntilAtLeastOneExists(hasContentDescription("Mark todo"), 20_000)
        compose.onNodeWithContentDescription("More").assertIsDisplayed()
        compose.waitUntilAtLeastOneExists(hasText("Undo"), 20_000)
        compose.onNodeWithText("Undo").performClick()
        compose.waitUntil(20_000) { task("Tap a row to focus it")?.status == "todo" }
    }

    @Test
    fun theBackKeyClosesThePage() {
        openTask("Tap a row to focus it")
        val list = hasContentDescription("Add a task")
        // A key goes to the focused window, the page's only once it has opened; each try waits for that, so none reaches the list.
        compose.waitUntil(30_000) {
            if (pageHasFocus()) InstrumentationRegistry.getInstrumentation().sendKeyDownUpSync(KeyEvent.KEYCODE_BACK)
            Thread.sleep(2_000)
            compose.onAllNodes(list).fetchSemanticsNodes().isNotEmpty()
        }
    }

    @Test
    fun whatWasTypedLandsAsThePageCloses() {
        openTask("Tap a row to focus it")
        compose.onNodeWithText("Tap a row to focus it").performTextReplacement("Tap a row to edit it")
        compose.onNodeWithContentDescription("Back").performClick()
        waitAcrossPages(hasContentDescription("Add a task"))
        compose.waitUntil(20_000) { task("Tap a row to edit it") != null }
        assertNull(task("Tap a row to focus it"))
    }

    @Test
    fun aTaskDeletedOnItsPageOffersUndoOnTheList() {
        openTask("Tap a row to focus it")
        compose.onNodeWithContentDescription("More").performClick()
        compose.onNodeWithText("Delete").performClick()
        waitAcrossPages(hasContentDescription("Add a task"))
        compose.waitUntilAtLeastOneExists(hasText("Undo"), 20_000)
        compose.onNodeWithText("Undo").performClick()
        compose.waitUntil(20_000) { task("Tap a row to focus it") != null }
    }

    @Test
    fun theSearchNarrowsTheListInPlaceAndBackClosesIt() {
        compose.waitUntilAtLeastOneExists(hasContentDescription("Search"), 20_000)
        compose.onNodeWithContentDescription("Search").performClick()
        compose.waitUntil(30_000) { keyboardIsUp() }
        compose.onNode(hasSetTextAction()).performTextInput("pairing")
        compose.onNodeWithText("Pairing link login").assertIsDisplayed()
        compose.onNodeWithText("Recurring tasks").assertDoesNotExist()
        compose.onNodeWithContentDescription("Add a task").assertDoesNotExist()
        compose.onNodeWithText("Pairing link login").performClick()
        waitAcrossPages(hasContentDescription("More"))
        closePage(hasContentDescription("Close search"))
        compose.onNodeWithText("Pairing link login").assertIsDisplayed()
        compose.onNodeWithText("Recurring tasks").assertDoesNotExist()
        compose.onNode(hasSetTextAction()).performTextReplacement("no such task anywhere")
        compose.onNodeWithText("Nothing matches").assertIsDisplayed()
        backUntil("Close search")
        compose.waitUntilAtLeastOneExists(hasContentDescription("Search"), 20_000)
        compose.onNodeWithContentDescription("Add a task").assertIsDisplayed()
        scrollTo("Recurring tasks")
        compose.onNodeWithText("Recurring tasks").assertExists()
    }

    @Test
    fun aRowLiftedAndLetGoInPlaceStaysShut() {
        scrollTo("Recurring tasks")
        compose.onNodeWithText("Recurring tasks").performTouchInput { longClick() }
        compose.waitForIdle()
        Thread.sleep(1_000)
        compose.onNodeWithContentDescription("Mark done").assertDoesNotExist()
        assertEquals("todo", task("Recurring tasks")?.status)
    }

    @Test
    fun deletingACategoryAsksFirst() {
        scrollTo("Research")
        header("Research").performClick()
        compose.onNodeWithText("Delete top-level note").performClick()
        compose.waitUntilAtLeastOneExists(hasText("Delete top-level note “Research”?"), 20_000)
        compose.onNodeWithText("Delete top-level note “Research”?").assertIsDisplayed()
        compose.onNodeWithText("Its 2 tasks go too.").assertIsDisplayed()
        compose.onNodeWithText("Cancel").performClick()
        compose.onNodeWithText("Delete top-level note “Research”?").assertDoesNotExist()
        assertNotNull(engine.state.value.project(PID)!!.project.categories.firstOrNull { it.name == "Research" })
        compose.onAllNodesWithContentDescription("Add a task").onFirst().assertExists()
    }

    @Test
    fun undoBringsADeletedCategoryBackWhereItWas() {
        val before = engine.state.value.project(PID)!!.project.categories.map { it.name }
        scrollTo("Documentation")
        header("Documentation").performClick()
        compose.onNodeWithText("Delete top-level note").performClick()
        compose.waitUntilAtLeastOneExists(hasText("Delete top-level note “Documentation”?"), 20_000)
        compose.onNodeWithText("Delete top-level note “Documentation”?").assertIsDisplayed()
        compose.onNodeWithText("Its 5 tasks go too.").assertIsDisplayed()
        compose.onNodeWithText("Delete").performClick()
        compose.waitUntil(20_000) { engine.state.value.project(PID)!!.project.categories.none { it.name == "Documentation" } }
        compose.waitUntilAtLeastOneExists(hasText("Undo"), 20_000)
        compose.onNodeWithText("Undo").performClick()
        compose.waitUntil(20_000) { engine.state.value.project(PID)!!.project.categories.map { it.name } == before }
        assertEquals("the row under its note comes back under it", task("API")!!.id, task("List the endpoints")!!.parentId)
    }

    @Test
    fun theLauncherOpensTheAppThroughTheOldAppsComponentName() {
        val context = InstrumentationRegistry.getInstrumentation().targetContext
        val launcher = Intent(Intent.ACTION_MAIN).addCategory(Intent.CATEGORY_LAUNCHER).setPackage(context.packageName)
        val found = context.packageManager.resolveActivity(launcher, 0)!!.activityInfo
        assertEquals("io.github.ilyasturki.ordo.MainActivity", found.name)
        assertEquals(MainActivity::class.java.name, found.targetActivity)
    }

    @Test
    fun theChevronFoldsACategoryAndATapStillOpensItsMenu() {
        headerToTop("Research")
        compose.onNodeWithContentDescription("Fold Research").performClick()
        compose.onNodeWithContentDescription("Unfold Research").assertExists()
        compose.waitUntil(20_000) { engine.state.value.views[PID]?.folds?.size == 1 }
        val folded = engine.state.value.project(PID)!!.project.categories.first { it.name == "Research" }
        assertEquals(setOf(folded.id), engine.state.value.views[PID]!!.folds)
        for (t in folded.tasks) compose.onNodeWithText(t.title).assertDoesNotExist()

        header("Research").performClick()
        compose.waitUntilAtLeastOneExists(hasText("Delete top-level note"), 20_000)
        // A back while the keyboard is still coming up only stops it.
        compose.waitUntil(30_000) {
            back()
            Thread.sleep(1_000)
            compose.onAllNodes(sheetPane).fetchSemanticsNodes().isEmpty()
        }

        compose.onNodeWithContentDescription("Unfold Research").performClick()
        compose.waitUntil(20_000) { engine.state.value.views[PID]?.folds?.isEmpty() == true }
        scrollTo(folded.tasks.first { !it.separator }.title)
    }

    @Test
    fun aFoldedCategoryHidesTheRowsUnderItsNotes() {
        scrollTo("List the endpoints")
        val docs = engine.state.value.project(PID)!!.project.categories.first { it.name == "Documentation" }
        compose.onNodeWithContentDescription("Fold rows under API").assertExists()
        compose.onNodeWithContentDescription("Fold Documentation").performClick()
        compose.waitUntil(20_000) { engine.state.value.views[PID]?.folds == setOf(docs.id) }
        compose.onNodeWithText("API").assertDoesNotExist()
        compose.onNodeWithText("List the endpoints").assertDoesNotExist()
    }

    @Test
    fun theChevronOfANoteFoldsTheRowsUnderIt() {
        scrollTo("List the endpoints")
        val note = task("API")!!
        compose.onNodeWithContentDescription("Fold rows under API").performClick()
        compose.waitUntil(20_000) { engine.state.value.views[PID]?.folds == setOf(note.id) }
        compose.onNodeWithText("List the endpoints").assertDoesNotExist()
        compose.onNodeWithText("API").assertExists()
        compose.onNodeWithContentDescription("Unfold rows under API").performClick()
        compose.waitUntilAtLeastOneExists(hasText("List the endpoints"), 20_000)
    }

    @Test
    fun theChevronFoldsARowWithoutOpeningIt() {
        val parent = engine.state.value.project(PID)!!.project.categories.flatMap { it.tasks }.first { t ->
            engine.state.value.project(PID)!!.project.categories.flatMap { it.tasks }.any { it.parentId == t.id }
        }
        val kid = engine.state.value.project(PID)!!.project.categories.flatMap { it.tasks }.first { it.parentId == parent.id }
        scrollTo(parent.title)
        compose.onNodeWithText(kid.title).assertExists()
        compose.onNodeWithContentDescription("Fold subtasks of ${parent.title}").performClick()
        compose.waitUntil(20_000) { engine.state.value.views[PID]?.folds == setOf(parent.id) }
        compose.onNodeWithText(kid.title).assertDoesNotExist()
        compose.onNodeWithContentDescription("More").assertDoesNotExist()
        compose.onNodeWithContentDescription("Unfold subtasks of ${parent.title}").performClick()
        compose.waitUntilAtLeastOneExists(hasText(kid.title), 20_000)
    }

    @Test
    fun aFoldArrivingAppliesWithTheListInPlace() {
        scrollTo("Research")
        val research = engine.state.value.project(PID)!!.project.categories.first { it.name == "Research" }
        runBlocking { engine.setFolded(PID, research.id, true) }
        compose.waitUntilAtLeastOneExists(hasContentDescription("Unfold Research"), 20_000)
        header("Research").assertIsDisplayed()
    }

    @Test
    fun searchLooksThroughAFold() {
        val research = engine.state.value.project(PID)!!.project.categories.first { it.name == "Research" }
        val title = research.tasks.first { !it.separator }.title
        runBlocking { engine.setFolded(PID, research.id, true) }
        scrollTo("Research")
        compose.onNodeWithContentDescription("Search").performClick()
        compose.onNode(hasSetTextAction()).performTextInput(title)
        compose.waitUntilAtLeastOneExists(hasText(title), 20_000)
        compose.onNodeWithContentDescription("Unfold Research").assertDoesNotExist()
        assertEquals(setOf(research.id), engine.state.value.views[PID]!!.folds)
    }
}
