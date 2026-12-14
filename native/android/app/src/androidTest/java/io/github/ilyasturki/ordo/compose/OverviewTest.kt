package io.github.ilyasturki.ordo.compose

import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.test.ExperimentalTestApi
import androidx.compose.ui.test.SemanticsNodeInteraction
import androidx.compose.ui.test.click
import androidx.compose.ui.test.doubleClick
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.pinch
import androidx.test.ext.junit.runners.AndroidJUnit4
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

@OptIn(ExperimentalTestApi::class)
@RunWith(AndroidJUnit4::class)
class OverviewTest : AppFixture() {
    private val fix = "Fix, 3 tasks"
    private val cursor = "Cursor jumps after a sync reload, To do"

    private fun node(description: String) = compose.onNodeWithContentDescription(description)

    private fun SemanticsNodeInteraction.width() = fetchSemanticsNode().boundsInRoot.width

    private fun SemanticsNodeInteraction.centre() = fetchSemanticsNode().boundsInRoot.center

    private fun open() {
        compose.onNodeWithContentDescription("More options").performClick()
        compose.onNodeWithText("Overview").performClick()
        compose.waitUntilAtLeastOneExists(androidx.compose.ui.test.hasContentDescription(fix), 20_000)
    }

    private fun columnOf(title: String) = engine.state.value.project(PID)!!.project.categories.first { c -> c.tasks.any { it.title == title } }.name

    @Test
    fun theMenuOpensEveryColumnOnOneCanvasAndRemembersIt() {
        open()
        assertTrue(PID in engine.state.value.prefs.overview)
        for (name in listOf("Feature, 4 tasks", fix, "Ergonomy, 1 tasks", "Documentation, 6 tasks", "Research, 2 tasks")) node(name).assertExists()
        val dp = compose.density.density
        assertTrue("zoomed out to fit: ${node(fix).width() / dp}dp wide", node(fix).width() / dp < 200)
        assertTrue(node("Feature, 4 tasks").centre().y <= node("Documentation, 6 tasks").centre().y)
    }

    @Test
    fun aPinchZoomsAndStopsAtTheListsScale() {
        open()
        val dp = compose.density.density
        val fit = node(fix).width()
        compose.onNodeWithTag("overview").performTouchInput {
            pinch(Offset(centerX - 60, centerY), Offset(centerX + 60, centerY), Offset(centerX - 400, centerY), Offset(centerX + 400, centerY))
        }
        compose.waitForIdle()
        val zoomed = node(fix).width()
        assertTrue("grew from $fit to $zoomed", zoomed > fit * 1.5)
        compose.onNodeWithTag("overview").performTouchInput {
            pinch(Offset(centerX - 60, centerY), Offset(centerX + 60, centerY), Offset(centerX - 900, centerY), Offset(centerX + 900, centerY))
        }
        compose.waitForIdle()
        assertTrue("no bigger than the list: ${node(fix).width() / dp}dp", node(fix).width() <= 280 * dp + 2)
    }

    @Test
    fun aTapZoomsOntoAColumnAndASecondTapOpensTheRow() {
        open()
        val fit = node(fix).width()
        node(cursor).performTouchInput { click() }
        compose.waitUntil(20_000) { node(fix).width() > fit * 1.5 }
        assertEquals("the first tap opens nothing", 0, compose.onAllNodes(hasText("Description")).fetchSemanticsNodes().size)
        node(cursor).performTouchInput { click() }
        compose.waitUntil(20_000) { pageHasFocus() }
    }

    @Test
    fun aDoubleTapOnAHeaderGoesBackToTheListAtThatColumn() {
        open()
        node("Research, 2 tasks").performTouchInput { doubleClick(Offset(width / 2f, 6f)) }
        compose.waitUntilAtLeastOneExists(hasTestTag("list"), 20_000)
        assertFalse(PID in engine.state.value.prefs.overview)
        compose.waitUntilAtLeastOneExists(hasText("Material 3 motion specs"), 20_000)
    }

    @Test
    fun aPinchInOnTheListOpensTheOverview() {
        compose.waitUntilAtLeastOneExists(hasTestTag("list"), 20_000)
        compose.onNodeWithTag("list").performTouchInput {
            pinch(Offset(centerX - 300, centerY), Offset(centerX + 300, centerY), Offset(centerX - 40, centerY), Offset(centerX + 40, centerY))
        }
        compose.waitUntilAtLeastOneExists(androidx.compose.ui.test.hasContentDescription(fix), 20_000)
        assertTrue(PID in engine.state.value.prefs.overview)
    }

    @Test
    fun aHeldRowDragsToAnotherColumnAndOneUndoBringsItBack() {
        open()
        assertEquals("Fix", columnOf("Cursor jumps after a sync reload"))
        val to = node("Research, 2 tasks").centre()
        val from = node(cursor).centre()
        node(cursor).performTouchInput {
            down(center)
            advanceEventTime(viewConfiguration.longPressTimeoutMillis + 300)
            repeat(10) { moveBy((to - from) / 10f, 60) }
            up()
        }
        compose.waitUntil(20_000) { columnOf("Cursor jumps after a sync reload") == "Research" }
        compose.waitUntilAtLeastOneExists(hasText("Undo"), 20_000)
        compose.onNodeWithText("Undo").performClick()
        compose.waitUntil(20_000) { columnOf("Cursor jumps after a sync reload") == "Fix" }
    }

    @Test
    fun theOverviewComesBackAfterARotation() {
        runBlocking { engine.setOverview(PID, true) }
        compose.waitUntilAtLeastOneExists(androidx.compose.ui.test.hasContentDescription(fix), 20_000)
        recreate()
        compose.waitUntilAtLeastOneExists(androidx.compose.ui.test.hasContentDescription(fix), 20_000)
    }
}
