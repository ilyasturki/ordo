package io.github.ilyasturki.ordo.compose.model

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class VersionTest {
    @Test
    fun aNameHoldsAVersionAsTheTuiReadsIt() {
        for (name in listOf("v1.3.0", "1.3", "Release v0.9 - polish", "app 2.0.1")) assertTrue(name, hasVersion(name))
        for (name in listOf("Inbox", "v1", "1.2.3.4", "x1.2", "")) assertFalse(name, hasVersion(name))
    }
}
