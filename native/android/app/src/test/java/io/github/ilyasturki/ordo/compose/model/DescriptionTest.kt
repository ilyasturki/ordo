package io.github.ilyasturki.ordo.compose.model

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class DescriptionTest {
    @Test
    fun bothVersionsStayTheOtherDevicesFirst() {
        assertEquals("Theirs\n\nMine", Description.keepBoth("Theirs\n", "Mine"))
    }

    @Test
    fun aVersionTheOtherHoldsIsNotRepeated() {
        assertEquals("Mine, then more", Description.keepBoth("Mine", "Mine, then more"))
        assertEquals("Theirs and mine", Description.keepBoth("Theirs and mine", "mine"))
        assertEquals("Theirs", Description.keepBoth("Theirs", "  "))
    }

    private val long = (1..500).joinToString("\n") { "line $it" }

    @Test
    fun aShortTextIsNotCut() {
        val text = (1..200).joinToString("\n") { "line $it" }
        assertEquals(Slice("", text, ""), Description.slice(text, 100))
    }

    @Test
    fun aLongTextIsCutToARunAroundTheLine() {
        val at = long.indexOf("line 250")
        val cut = Description.slice(long, at)
        assertEquals(long, cut.head + cut.middle + cut.tail)
        assertEquals(Description.RUN_LINES, cut.middle.split("\n").size)
        assertEquals("line 200", cut.middle.lines().first())
        assertTrue(cut.middle.contains("line 250"))
        assertTrue(cut.head.endsWith("\n"))
        assertTrue(cut.tail.startsWith("\n"))
    }

    @Test
    fun theRunStaysInsideTheText() {
        val start = Description.slice(long, 0)
        assertEquals("", start.head)
        assertEquals("line 1", start.middle.lines().first())
        assertEquals(Description.RUN_LINES, start.middle.split("\n").size)
        val end = Description.slice(long, long.length)
        assertEquals("", end.tail)
        assertEquals("line 500", end.middle.lines().last())
        assertEquals(Description.RUN_LINES, end.middle.split("\n").size)
    }

    @Test
    fun aTextCutsAtTwoRuns() {
        assertTrue(Description.cuts((1..201).joinToString("\n")))
        assertFalse(Description.cuts((1..200).joinToString("\n")))
    }
}
