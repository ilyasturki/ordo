package io.github.ilyasturki.ordo.compose

import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.test.ExperimentalTestApi
import androidx.compose.ui.test.getUnclippedBoundsInRoot
import androidx.compose.ui.test.hasClickAction
import androidx.compose.ui.test.hasSetTextAction
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.longClick
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.onRoot
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performScrollTo
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.unit.DpRect
import androidx.compose.ui.unit.lerp
import androidx.compose.ui.unit.width
import androidx.test.ext.junit.runners.AndroidJUnit4
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

private val NAMES = listOf("Ab", "Ordo app", "Planning the next big release", "Zed", "Zulu field notes", "Zzz the very last project")

@OptIn(ExperimentalTestApi::class)
@RunWith(AndroidJUnit4::class)
class TabsTest : AppFixture(NAMES) {
    private fun bar(): DpRect = compose.onNodeWithTag("indicator", useUnmergedTree = true).getUnclippedBoundsInRoot()

    private fun label(name: String): DpRect = compose.onNodeWithText(name, useUnmergedTree = true).getUnclippedBoundsInRoot()

    private fun assertUnder(name: String) {
        val bar = bar()
        val label = label(name)
        assertEquals("$name centre", (label.left + label.right).value / 2, (bar.left + bar.right).value / 2, 1f)
        assertEquals("$name width", maxOf(label.width.value, 24f), bar.width.value, 1f)
    }

    private fun settled() {
        compose.waitUntilAtLeastOneExists(hasTestTag("indicator"), 20_000)
        compose.waitForIdle()
    }

    private fun tap(name: String) {
        compose.onNodeWithText(name, useUnmergedTree = true).performScrollTo().performClick()
        compose.waitForIdle()
    }

    @Test
    fun aHeldTabGoesToItsProjectAndOpensItsCategories() {
        settled()
        compose.onNodeWithText("Zed", useUnmergedTree = true).performScrollTo().performTouchInput { longClick() }
        compose.waitUntilAtLeastOneExists(hasTestTag("categories"), 20_000)
        compose.onNodeWithText("Zed categories").assertExists()
        compose.waitUntil(20_000) { engine.state.value.prefs.current == "$PID-${NAMES.indexOf("Zed")}" }
        closePage(until = hasTestTag("indicator"))
        settled()
        assertUnder("Zed")
    }

    @Test
    fun theMenuHoldsWhatTheTabsGesturesDo() {
        settled()
        tap("Zed")
        compose.onNodeWithContentDescription("More options").performClick()
        compose.waitUntilAtLeastOneExists(hasText("Categories"), 20_000)
        compose.onNodeWithText("Categories").performClick()
        compose.waitUntilAtLeastOneExists(hasTestTag("categories"), 20_000)
        compose.onNodeWithText("Zed categories").assertExists()
        closePage(until = hasTestTag("indicator"))
        settled()
        compose.onNodeWithContentDescription("More options").performClick()
        compose.waitUntilAtLeastOneExists(hasText("Rename project"), 20_000)
        compose.onNodeWithText("Rename project").performClick()
        compose.waitUntilAtLeastOneExists(hasSetTextAction() and hasText("Zed"), 20_000)
        compose.onNodeWithText("Delete project").assertExists()
    }

    private fun id(name: String) = if (NAMES.indexOf(name) == 0) PID else "$PID-${NAMES.indexOf(name)}"

    private fun group(name: String) = engine.state.value.project(id(name))?.project?.group

    // An edited project takes its file's name, the seed's "Ordo": the tabs left unedited are the ones to tap.
    @Test
    fun theMenuSetsAGroupAndOffersItToTheNextProject() {
        settled()
        tap("Zed")
        compose.onNodeWithContentDescription("More options").performClick()
        compose.waitUntilAtLeastOneExists(hasText("Group"), 20_000)
        compose.onNodeWithText("Group").performClick()
        compose.waitUntilAtLeastOneExists(hasSetTextAction(), 20_000)
        compose.onNode(hasSetTextAction()).performTextInput("Work")
        compose.onNodeWithText("Set").performClick()
        compose.waitUntil(20_000) { group("Zed") == "Work" }
        waitSheetGone()
        val zedFirst = listOf("Zed") + NAMES.filter { it != "Zed" }
        compose.waitUntil(20_000) { engine.state.value.projects.map { it.id } == zedFirst.map(::id) }

        // The tab sheet's Group offers the groups in use, and a project put in one joins it.
        tap("Ab")
        tap("Ab")
        compose.onNodeWithText("Group").performClick()
        compose.waitUntilAtLeastOneExists(hasText("Work") and hasClickAction(), 20_000)
        compose.onNode(hasText("Work") and hasClickAction()).performClick()
        compose.waitUntil(20_000) { group("Ab") == "Work" }
        settled()
        assertEquals(zedFirst.map(::id), engine.state.value.projects.map { it.id })

        // A divider now stands before Ordo app; the underline still sits under the tab.
        for (name in listOf("Ordo app", "Zulu field notes", "Planning the next big release")) {
            tap(name)
            assertUnder(name)
        }
    }

    @Test
    fun theUnderlineSitsUnderATabNarrowerThanItsMinimum() {
        settled()
        assertUnder("Ab")
    }

    @Test
    fun theUnderlineSitsUnderEachTabItIsMovedToAsTheRowScrolls() {
        settled()
        for (name in listOf("Ordo app", "Planning the next big release", "Zed", "Zulu field notes", "Zzz the very last project", "Zed", "Ab")) {
            tap(name)
            assertUnder(name)
        }
    }

    @Test
    fun deletingTheOpenProjectOpensTheFirstOne() {
        settled()
        tap("Zed")
        tap("Zed")
        compose.onNodeWithText("Delete project").performClick()
        compose.onNodeWithText("Delete", useUnmergedTree = true).performClick()
        compose.waitUntil(20_000) { engine.state.value.projects.none { it.name == "Zed" } }
        compose.waitUntil(20_000) { engine.state.value.prefs.current == PID }
        compose.waitForIdle()
        assertUnder("Ab")
    }

    @Test
    fun theUnderlineFollowsTheFingerBetweenTwoTabs() {
        settled()
        tap("Ordo app")
        val a = label("Ordo app")
        val b = label("Planning the next big release")
        compose.onRoot().performTouchInput {
            down(center)
            moveBy(Offset(-width * 0.2f, 0f), 100)
            moveBy(Offset(-width * 0.2f, 0f), 100)
        }
        compose.waitForIdle()
        val bar = bar()
        val f = (bar.left - a.left) / (b.left - a.left)
        assertTrue("the finger is between the tabs, at $f", f > 0.1f && f < 0.9f)
        assertEquals(lerp(a.width, b.width, f).value, bar.width.value, 1f)
        compose.onRoot().performTouchInput { up() }
    }
}
