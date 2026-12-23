package io.github.ilyasturki.ordo.compose.model

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class ProjectTest {
    private fun row(id: String, parent: String = "", kind: String = "", pinned: Boolean = false) =
        """{"id":"$id","title":"T $id","status":"todo","kind":"$kind","parent_id":"$parent","pinned":$pinned}"""

    private fun file(vararg rows: String) = """{"schema":6,"id":"p","name":"P","tasks":[${rows.joinToString(",")}]}"""

    @Test
    fun eachTopLevelNoteIsAGroupOfTheRowsUnderIt() {
        val p = Project.parse(file(
            row("n1", kind = "note", pinned = true), row("a", "n1"), row("b", "a"),
            row("n2", kind = "note"), row("c", "n2"),
        ))
        assertEquals(listOf("n1", "n2"), p.categories.map { it.id })
        assertEquals(listOf("T n1", "T n2"), p.categories.map { it.name })
        assertEquals(listOf(true, false), p.categories.map { it.pinned })
        assertEquals(listOf("a" to "", "b" to "a"), p.categories[0].tasks.map { it.id to it.parentId })
        assertEquals(listOf("n1", "n2"), p.tops.map { it.id })
    }

    @Test
    fun topLevelTasksBetweenNotesShareOneGroupWithoutAHeader() {
        val p = Project.parse(file(
            row("t1"), row("s1", "t1"), row("t2"),
            row("n", kind = "note"), row("x", "n"),
            row("t3"),
        ))
        assertEquals(listOf("loose-t1", "n", "loose-t3"), p.categories.map { it.id })
        val loose = p.categories[0]
        assertTrue(loose.loose)
        assertEquals(listOf("t1", "s1", "t2"), loose.tasks.map { it.id })
        assertEquals("t2", loose.last)
        assertEquals("n", loose.next)
        assertEquals("", p.categories[2].next)
        assertFalse(p.categories[1].loose)
        assertEquals(p.categories[0], p.groupOf("t2"))
        assertEquals(p.categories[1], p.groupOf("n"))
    }

    @Test
    fun reversingSendsEveryTopLevelRowAndPinnedOnesStayFirst() {
        val p = Project.parse(file(
            row("t1"), row("p", kind = "note", pinned = true), row("s", kind = "separator"),
            row("n", kind = "note"), row("x", "n"), row("t2"),
        ))
        assertEquals(listOf("p", "t2", "n", "s", "t1"), p.reversedCategories())
    }

    @Test
    fun aCopyCachedBeforeRowsStillReadsAsCategories() {
        val raw = """{"schema":5,"id":"p","name":"P","categories":[{"id":"c","name":"Docs","pinned":true,"tasks":[{"id":"a","title":"A","status":"todo"}]}]}"""
        val p = Project.parse(raw)
        assertEquals(listOf("c"), p.categories.map { it.id })
        assertEquals(listOf("c"), p.tops.map { it.id })
        assertTrue(p.tops.single().pinned)
        assertEquals(listOf("a"), p.categories.single().tasks.map { it.id })
        assertTrue(Project.holdsCategories(raw))
        assertFalse(Project.holdsCategories(file(row("a"))))
    }

    @Test
    fun opsNameTheTopLevelForALooseGroupAndTheNoteOtherwise() {
        assertEquals("""{"action":"task.insert","ids":["x"],"title":"T"}""", Ops.insert("loose-a", "x", "T").toString())
        assertEquals("""{"action":"task.insert","cat":"n","ids":[],"title":"T"}""", Ops.insert("n", "", "T").toString())
        assertEquals("""{"action":"task.place","ids":["a"],"before":"b"}""", Ops.place("a", "loose-t", "b").toString())
        assertEquals("""{"action":"category.add","title":"v2","before":"n"}""", Ops.categoryAdd("v2", "n").toString())
        assertEquals("""{"action":"category.add","title":"v2"}""", Ops.categoryAdd("v2").toString())
        assertEquals("""{"action":"row.pin","ids":["n"],"value":"true"}""", Ops.pin("n", true).toString())
    }
}
