package io.github.ilyasturki.ordo.compose.model

import org.junit.Assert.assertEquals
import org.junit.Test

class RenamesTest {
    @Test
    fun aCascadeReadsAsTheNumbersThatChangeTheEditedOneLast() {
        val shift = listOf(
            ClashRename("a", "Sprint 3", "Sprint 4"),
            ClashRename("b", "Sprint 2", "Sprint 3"),
            ClashRename("", "Sprint 1", "Sprint 2"),
        )
        assertEquals("3 → 4, 2 → 3, then 1 → 2", describeRenames(shift))
    }

    @Test
    fun aSingleStepHasNoThen() {
        assertEquals("1 → 2", describeRenames(listOf(ClashRename("a", "Sprint 1", "Sprint 2"))))
    }

    @Test
    fun aVersionShowsOnlyItsNumber() {
        assertEquals("3 → 4", describeRenames(listOf(ClashRename("a", "v1.3.0 - polish", "v1.4.0 - polish"))))
    }

    @Test
    fun aLongChangeIsCut() {
        assertEquals("Alpha beta ga… → Zed", describeRenames(listOf(ClashRename("a", "Alpha beta gamma delta", "Zed"))))
    }
}
