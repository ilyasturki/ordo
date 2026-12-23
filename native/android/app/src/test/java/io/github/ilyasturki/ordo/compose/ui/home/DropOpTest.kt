package io.github.ilyasturki.ordo.compose.ui.home

import io.github.ilyasturki.ordo.compose.model.Movable
import io.github.ilyasturki.ordo.compose.model.Block
import io.github.ilyasturki.ordo.compose.model.Board
import io.github.ilyasturki.ordo.compose.model.Category
import io.github.ilyasturki.ordo.compose.model.Filter
import io.github.ilyasturki.ordo.compose.model.Header
import io.github.ilyasturki.ordo.compose.model.Hidden
import io.github.ilyasturki.ordo.compose.model.Line
import io.github.ilyasturki.ordo.compose.model.NoTasks
import io.github.ilyasturki.ordo.compose.model.Ops
import io.github.ilyasturki.ordo.compose.model.Project
import io.github.ilyasturki.ordo.compose.model.Section
import io.github.ilyasturki.ordo.compose.model.Status
import io.github.ilyasturki.ordo.compose.model.Task
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import kotlinx.serialization.json.JsonObject
import org.junit.Test

class DropOpTest {
    private fun dropOp(order: List<Line>, line: Movable, lifted: List<Line>) = dropPlace(order, line, lifted)?.op

    private fun task(id: String, status: String = Status.TODO, parent: String = "", kind: String = "") =
        Task(id = id, parentId = parent, title = id, status = status, kind = kind)

    // Feature [a, b (b1), separator, c], UI [d], Fix [e, f done], an empty category, Docs [g done, h].
    private val project = Project(
        id = "p",
        categories = listOf(
            Category("feat", "Feature", tasks = listOf(task("a"), task("b"), task("b1", parent = "b"), task("sep", kind = "separator"), task("c"))),
            Category("ui", "UI", tasks = listOf(task("d"))),
            Category("fix", "Fix", tasks = listOf(task("e"), task("f", Status.COMPLETED))),
            Category("empty", "Empty"),
            Category("docs", "Docs", tasks = listOf(task("g", Status.COMPLETED), task("h"))),
        ),
    )

    private fun lines(filter: Filter = Filter.NONE, folds: Set<String> = emptySet()) = Board.lines(project, filter, folds = folds)

    private fun List<Line>.block(id: String) = first { it.key == "t:$id" } as Movable

    private fun List<Line>.drag(id: String, over: String): List<Line> = moved(this, "t:$id", over)!!

    private fun drop(lines: List<Line>, id: String, over: String): JsonObject? {
        val lifted = Board.lift(lines, row(id))
        return dropOp(lifted.drag(id, over), lifted.block(id), lifted)
    }

    private fun row(id: String) = "t:$id"

    private fun header(id: String) = "c:$id"

    @Test
    fun aDropLandsAboveTheNextRowUnderTheHeaderAboveIt() {
        val lines = lines()
        for ((name, drag, want) in listOf(
            Triple("down between a row and its child: under it", Pair("a", row("b")), Ops.place("a", "feat", "b1", parent = "b")),
            Triple("down past a row's last child", Pair("a", row("b1")), Ops.place("a", "feat", "sep")),
            Triple("up by one", Pair("f", row("e")), Ops.place("f", "fix", "e")),
            Triple("first under its header", Pair("c", row("a")), Ops.place("c", "feat", "a")),
            Triple("last above the next header", Pair("a", row("c")), Ops.place("a", "feat", "")),
            Triple("above a separator", Pair("c", row("sep")), Ops.place("c", "feat", "sep")),
            Triple("a dragged separator", Pair("sep", row("a")), Ops.place("sep", "feat", "a")),
            Triple("a row with its subtasks", Pair("b", row("a")), Ops.place("b", "feat", "a")),
            Triple("past a header going down: first of the next category", Pair("c", header("ui")), Ops.place("c", "ui", "d")),
            Triple("past a header going up: last of the previous one", Pair("e", header("fix")), Ops.place("e", "ui", "")),
            Triple("into an empty category from above", Pair("f", header("empty")), Ops.place("f", "empty", "")),
            Triple("into an empty category from below", Pair("g", header("docs")), Ops.place("g", "empty", "")),
        )) {
            assertEquals(name, want, drop(lines, drag.first, drag.second))
        }
    }

    @Test
    fun aDropTakesTheDepthItWasShownAt() {
        val lines = lines()
        fun at(id: String, over: String?, depth: Int): JsonObject? {
            val lifted = Board.lift(lines, row(id))
            val order = if (over == null) lifted else lifted.drag(id, over)
            return dropPlace(order, order.block(id), lifted, depth)?.op
        }
        val b = Board.lift(lines, row("b"))
        assertEquals(0..1, depths(b, b.block("b")))
        val between = lines.drag("a", row("b"))
        assertEquals(1..1, depths(between, between.block("a")))
        for ((name, got, want) in listOf(
            Triple("in place, one level in: under the row above", at("b", null, 1), Ops.place("b", "feat", "", parent = "a")),
            Triple("in place, one level out: out of its parent", at("b1", null, 0), Ops.place("b1", "feat", "sep")),
            Triple("in place, at its depth: nothing", at("b1", null, 1), null),
            Triple("up under a subtree, at its depth: last under its parent", at("c", row("sep"), 1), Ops.place("c", "feat", "", parent = "b")),
            Triple("up under a subtree, deepest: under its last row", at("c", row("sep"), 2), Ops.place("c", "feat", "", parent = "b1")),
            Triple("up under a subtree, top level: before the next row", at("c", row("sep"), 0), Ops.place("c", "feat", "sep")),
        )) {
            assertEquals(name, want, got)
        }
        val nested = project.placed(Drop("b", "feat", "", parent = "a"))
        assertEquals(listOf("a", "b", "b1", "sep", "c"), nested.categories[0].tasks.map { it.id })
        assertEquals(listOf("", "a", "b", "", ""), nested.categories[0].tasks.map { it.parentId })
    }

    @Test
    fun aDropIntoAFoldedRowLandsLastUnderItAndOpensIt() {
        val lines = lines(folds = setOf("b"))
        val lifted = Board.lift(lines, row("c"))
        val order = lifted.drag("c", row("sep"))
        val drop = dropPlace(order, order.block("c"), lifted, 1)!!
        assertEquals(Drop("c", "feat", "", parent = "b", unfold = "b"), drop)
        assertEquals(listOf("a", "b", "b1", "c", "sep"), project.placed(drop).categories[0].tasks.map { it.id })
    }

    @Test
    fun aSeparatorStepsOverARowsSubtreeWhole() {
        val lines = lines()
        assertEquals(listOf(row("a"), row("sep"), row("b"), row("b1"), row("c")), lines.drag("sep", row("b1")).subList(1, 6).map { it.key })
        assertEquals(0..0, depths(lines, lines.block("sep")))
    }

    @Test
    fun onlyRowsSectionLinesAndTheHeadersAfterTheFirstAreSlots() {
        val lines = lines(Filter(statuses = setOf(Status.TODO))) + Board.lines(sections, Filter(statuses = setOf(Status.TODO)))
        assertTrue(lines.any { it is Hidden } && lines.any { it is NoTasks } && lines.any { it is Section })
        for ((i, line) in lines.withIndex()) {
            assertEquals(line.key, line is Movable || (line is Header && i > 0), swappable(line, i))
        }
    }

    @Test
    fun aDropWhereItWasLiftedSendsNothing() {
        val lines = lines()
        assertNull(dropOp(lines, lines.block("a"), lines))
        val there = lines.drag("c", row("sep"))
        val back = there.drag("c", row("sep"))
        assertEquals(lines.map { it.key }, back.map { it.key })
        assertNull(dropOp(back, back.block("c"), lines))
        assertNull("measured against what the lift showed", dropOp(there, there.block("c"), there))
    }

    @Test
    fun underAFilterTheHiddenLineStaysLastOfItsCategory() {
        val lines = lines(Filter(statuses = setOf(Status.TODO)))
        val down = lines.drag("e", header("empty"))
        assertEquals(Ops.place("e", "empty", ""), dropOp(down, down.block("e"), lines))
        assertEquals("No tasks keeps its height under the row", listOf(header("fix"), "h:fix", header("empty"), row("e"), "n:empty", header("docs")), down.slice(down.indexOf(down.first { it.key == header("fix") }) until down.indexOfFirst { it.key == header("docs") } + 1).map { it.key })
        assertEquals(setOf("n:empty"), entered(down))
        val up = down.drag("e", header("empty"))
        assertEquals("the row back above the line counting what the filter hides", listOf(header("fix"), row("e"), "h:fix", header("empty")), up.slice(up.indexOfFirst { it.key == header("fix") } until up.indexOfFirst { it.key == header("empty") } + 1).map { it.key })
        assertNull(dropOp(up, up.block("e"), lines))
        assertEquals(emptySet<String>(), entered(up))
        val last = lines.drag("h", header("docs"))
        assertEquals(Ops.place("h", "empty", ""), dropOp(last, last.block("h"), lines))
        assertEquals(listOf(header("empty"), row("h"), "n:empty", header("docs"), "h:docs"), last.takeLast(5).map { it.key })
    }

    @Test
    fun theSameAskFromALayoutAFrameBehindLeavesTheOrder() {
        val lines = lines(Filter(statuses = setOf(Status.TODO)))
        val up = moved(lines, row("e"), header("fix"), up = true)!!
        assertEquals(up.map { it.key }, moved(up, row("e"), header("fix"), up = true)!!.map { it.key })
        val down = moved(lines, row("a"), row("b"), up = false)!!
        assertEquals(listOf(row("b"), row("a")), down.filter { it.key == row("a") || it.key == row("b") }.map { it.key })
        assertEquals(down.map { it.key }, moved(down, row("a"), row("b"), up = false)!!.map { it.key })
    }

    @Test
    fun aLiftedLineNeverAddsNorDropsALine() {
        val todo = Filter(statuses = setOf(Status.TODO))
        for (lines in listOf(lines(), lines(todo), Board.lines(sections, todo), Board.lines(sections, todo, peek = "done"))) {
            for ((t, over) in lines.withIndex()) {
                if (!swappable(over, t)) continue
                for (block in lines.filterIsInstance<Movable>()) {
                    if (block.key == over.key) continue
                    val order = lines.drag(block.row.task.id, over.key)
                    assertEquals("${block.key} onto ${over.key}", lines.map { it.key }.sorted(), order.map { it.key }.sorted())
                }
            }
        }
    }

    // Inbox [p, —done, b done, k done, —next, c, r], Work [w, v, —later, o done], Home [f], Loose [a, x done, y, z].
    private val sections = Project(
        id = "s",
        categories = listOf(
            Category("inbox", "Inbox", tasks = listOf(task("p"), task("done", kind = "separator"), task("b", Status.COMPLETED), task("k", Status.COMPLETED), task("next", kind = "separator"), task("c"), task("r"))),
            Category("work", "Work", tasks = listOf(task("w"), task("v"), task("later", kind = "separator"), task("o", Status.COMPLETED))),
            Category("home", "Home", tasks = listOf(task("f"))),
            Category("loose", "Loose", tasks = listOf(task("a"), task("x", Status.COMPLETED), task("y"), task("z"))),
        ),
    )

    @Test
    fun underAFilterASectionLineIsWhereADropLands() {
        val todo = Filter(statuses = setOf(Status.TODO))
        val lines = Board.lines(sections, todo)
        assertEquals(listOf(Section("inbox", lines.block("done").row, 2, false), Section("work", lines.block("later").row, 1, false)), lines.filterIsInstance<Section>())
        for ((name, drag, want) in listOf(
            Triple("up above the line: before the section", Pair("c", row("done")), Ops.place("c", "inbox", "done")),
            Triple("up between the line and the next row: last of its section", Pair("c", row("next")), Ops.place("c", "inbox", "next")),
            Triple("down between the line and the next row: last of its section", Pair("p", row("done")), Ops.place("p", "inbox", "next")),
            Triple("down to the last row: above the line", Pair("w", row("v")), Ops.place("w", "work", "later")),
            Triple("up past a header: under the line, last of its section", Pair("f", header("home")), Ops.place("f", "work", "")),
            Triple("up past hidden rows: as K, right above the next row", Pair("z", row("y")), Ops.place("z", "loose", "y")),
            Triple("down past hidden rows: as J, right below the last row", Pair("a", row("y")), Ops.place("a", "loose", "z")),
            Triple("first under its header", Pair("r", row("p")), Ops.place("r", "inbox", "p")),
            Triple("the line dragged up: its separator alone", Pair("done", row("p")), Ops.place("done", "inbox", "p")),
            Triple("the line dragged down: its separator alone", Pair("done", row("next")), Ops.place("done", "inbox", "c")),
            Triple("the line dragged up past a header: last of the category above", Pair("later", header("work")), Ops.place("later", "inbox", "")),
        )) {
            assertEquals(name, want, drop(lines, drag.first, drag.second))
        }
        val revealed = Board.lines(sections, todo, peek = "done")
        assertEquals(listOf(row("p"), row("done"), row("b"), row("k"), row("next")), revealed.subList(1, 6).map { it.key })
        for ((name, drag, want) in listOf(
            Triple("up right under the line: first of its section", Pair("c", row("b")), Ops.place("c", "inbox", "b")),
            Triple("down right under the line: first of its section", Pair("p", row("done")), Ops.place("p", "inbox", "b")),
            Triple("up under its last row: last of its section", Pair("c", row("next")), Ops.place("c", "inbox", "next")),
            Triple("up above the line: before the section", Pair("c", row("done")), Ops.place("c", "inbox", "done")),
        )) {
            assertEquals(name, want, drop(revealed, drag.first, drag.second))
        }
    }

    @Test
    fun aRowDroppedUnderALineShowsItsSeparatorAndTheRestJoinsTheCount() {
        val todo = Filter(statuses = setOf(Status.TODO))
        val lines = Board.lines(sections, todo)
        val order = lines.drag("c", row("next"))
        val drop = dropPlace(order, order.block("c"), lines)!!
        val placed = Board.lines(sections.placed(drop), todo, held = setOf(drop.id))
        assertEquals("the item keeps its key as a separator", order.take(6).map { it.key }, placed.take(6).map { it.key })
        assertTrue(placed[2] !is Section)
        assertEquals(Hidden("inbox", 2, false), placed[6])
    }

    @Test
    fun theProjectAsADropLeavesIt() {
        val placed = project.placed(Drop("b", "fix", "f"))
        assertEquals(listOf("a", "sep", "c"), placed.categories.first { it.id == "feat" }.tasks.map { it.id })
        assertEquals(listOf("e", "b", "b1", "f"), placed.categories.first { it.id == "fix" }.tasks.map { it.id })
        assertEquals(listOf("g", "h", "a"), project.placed(Drop("a", "docs", "")).categories.first { it.id == "docs" }.tasks.map { it.id })
    }

    @Test
    fun belowAFoldedHeaderARowLandsFirstThere() {
        val lines = lines(folds = setOf("fix"))
        val down = lines.drag("c", header("fix"))
        assertEquals(Drop("c", "fix", "e", unfold = "fix"), dropPlace(down, down.block("c"), lines))
        val up = lines.drag("h", header("empty"))
        assertEquals(Ops.place("h", "fix", "e"), dropOp(up, up.block("h"), lines))
    }

    // Loose [t1, t2], note n [x], loose [t3].
    private val loose = Project.parse(
        """{"schema":6,"id":"l","name":"L","tasks":[""" +
            """{"id":"t1","title":"t1","status":"todo"},{"id":"t2","title":"t2","status":"todo"},""" +
            """{"id":"n","title":"N","status":"","kind":"note"},{"id":"x","title":"x","status":"todo","parent_id":"n"},""" +
            """{"id":"t3","title":"t3","status":"todo"}]}""",
    )

    @Test
    fun aDropInALooseRunEndsBeforeTheNextNoteNotAtTheEndOfTheProject() {
        val lines = Board.lines(loose, Filter.NONE)
        assertEquals(listOf("c:loose-t1", "t:t1", "t:t2", "c:n", "t:x", "c:loose-t3", "t:t3"), lines.filter { it !is NoTasks }.map { it.key })
        for ((name, drag, want) in listOf(
            Triple("down past the last loose task", Pair("t1", row("t2")), Ops.place("t1", "loose-t1", "n")),
            Triple("a note's row up into the run", Pair("x", header("n")), Ops.place("x", "loose-t1", "n")),
            Triple("a loose task past a note: below it, never in it", Pair("t2", header("n")), Ops.place("t2", "", "t3")),
            Triple("the last run's end is the project's end", Pair("x", row("t3")), Ops.place("x", "loose-t3", "")),
        )) {
            val lifted = Board.lift(lines, row(drag.first))
            val order = lifted.drag(drag.first, drag.second)
            assertEquals(name, want, dropOp(order, lifted.block(drag.first), lifted))
        }
    }

    // Loose [t1, —], note p (pinned) [x], note n [y, z], loose [t2 (t3), t4], note m [w].
    private val top = Project.parse(
        listOf(
            """{"id":"p","title":"P","status":"","kind":"note","pinned":true}""",
            """{"id":"x","title":"x","status":"todo","parent_id":"p"}""",
            """{"id":"t1","title":"t1","status":"todo"}""",
            """{"id":"sep","title":"","status":"","kind":"separator"}""",
            """{"id":"n","title":"N","status":"","kind":"note"}""",
            """{"id":"y","title":"y","status":"todo","parent_id":"n"}""",
            """{"id":"z","title":"z","status":"todo","parent_id":"n"}""",
            """{"id":"t2","title":"t2","status":"todo"}""",
            """{"id":"t3","title":"t3","status":"todo","parent_id":"t2"}""",
            """{"id":"t4","title":"t4","status":"todo"}""",
            """{"id":"m","title":"M","status":"","kind":"note"}""",
            """{"id":"w","title":"w","status":"todo","parent_id":"m"}""",
        ).joinToString(",", """{"schema":6,"id":"q","name":"Q","tasks":[""", "]}"),
    )

    // What a top-level row is dragged over: every note its title alone.
    private val closed get() = Board.lines(top, Filter.NONE, folds = setOf("p", "n", "m"))

    private fun topDrop(id: String, vararg over: String): Drop? {
        val lifted = Board.lift(closed, row(id))
        var order = lifted
        for (to in over) order = moved(order, row(id), to) ?: order
        return dropPlace(order, lifted.block(id), lifted)
    }

    @Test
    fun aTopLevelRowTakesEverySlotBetweenNotesAndTheEnd() {
        for ((name, got, want) in listOf(
            Triple("down past a note: above the run after it", topDrop("t1", header("n")), Ops.place("t1", "", "t2")),
            Triple("up past a note: between two notes", topDrop("t4", row("t2"), header("loose-t2"), header("n")), Ops.place("t4", "", "n")),
            Triple("to the very end", topDrop("t1", header("m")), Ops.place("t1", "", "")),
            Triple("a separator between two notes", topDrop("sep", header("n"), header("loose-t2"), row("t2"), row("t4"), header("m")), Ops.place("sep", "", "")),
            Triple("the last row of its run, up between two notes", topDrop("t2", header("loose-t2"), header("n")), Ops.place("t2", "", "n")),
        )) {
            assertEquals(name, want, got?.op)
        }
        assertEquals(listOf("p", "x", "t1", "sep", "n", "y", "z", "t2", "t3", "t4", "m", "w"), top.rows().map { it.id })
        assertEquals(listOf("p", "x", "t2", "t3", "t1", "sep", "n", "y", "z", "t4", "m", "w"), top.placed(Drop("t2", "", "t1")).rows().map { it.id })
        assertEquals(listOf("p", "x", "sep", "n", "y", "z", "t2", "t3", "t4", "m", "w", "t1"), top.placed(Drop("t1", "", "")).rows().map { it.id })
    }

    @Test
    fun aTopLevelRowStaysBelowThePinnedNotes() {
        val lifted = Board.lift(closed, row("t1"))
        assertEquals("c:p", lifted.first().key)
        assertTrue(swappable(lifted.first(), 0, top = true))
        assertNull(moved(lifted, row("t1"), header("p")))
        val free = Board.lines(top.copy(categories = top.categories.map { it.copy(pinned = false) }), Filter.NONE, folds = setOf("p", "n", "m"))
        val up = moved(free, row("t1"), header("p"))!!
        assertEquals(row("t1"), up.first().key)
        assertEquals(Ops.place("t1", "", "p"), dropOp(up, up.block("t1"), free))
    }

    @Test
    fun aTopLevelRowOverAnEmptyRunsSpaceAloneSendsNothing() {
        assertNull(topDrop("t2", header("loose-t2")))
        assertNull(topDrop("t2", header("loose-t2"), header("loose-t2")))
    }

    // Tree [r (n — (x (y)), m), s, t (u)], Other [o].
    private val tree = Project(
        id = "t",
        categories = listOf(
            Category("tree", "Tree", tasks = listOf(
                task("r"), task("n", status = "", parent = "r", kind = "note"), task("x", parent = "n"), task("y", Status.COMPLETED, parent = "x"),
                task("m", parent = "r"), task("s"), task("t"), task("u", parent = "t"),
            )),
            Category("other", "Other", tasks = listOf(task("o"))),
        ),
    )

    @Test
    fun aDraggedRowTakesEveryRowUnderIt() {
        val lines = Board.lines(tree, Filter.NONE)
        assertEquals(listOf("n", "x", "y", "m"), (Board.lift(lines, row("r")).block("r") as Block).children.map { it.task.id })
        for ((name, drag, want) in listOf(
            Triple("down past a row", Pair("r", row("s")), Ops.place("r", "tree", "t")),
            Triple("between a row and its child: under it", Pair("r", row("t")), Ops.place("r", "tree", "u", parent = "t")),
            Triple("down past a block: below its last row", Pair("r", row("u")), Ops.place("r", "tree", "")),
            Triple("up above a block: above its first row", Pair("t", row("r")), Ops.place("t", "tree", "r")),
            Triple("a row dropped under a block lands below its last row", Pair("o", row("s")), Ops.place("o", "tree", "s")),
            Triple("into another category", Pair("r", header("other")), Ops.place("r", "other", "o")),
        )) {
            assertEquals(name, want, drop(lines, drag.first, drag.second))
        }
        val placed = tree.placed(Drop("r", "other", "o"))
        assertEquals(listOf("s", "t", "u"), placed.categories[0].tasks.map { it.id })
        assertEquals(listOf("r", "n", "x", "y", "m", "o"), placed.categories[1].tasks.map { it.id })
        assertEquals(listOf("", "r", "n", "x", "r", ""), placed.categories[1].tasks.map { it.parentId })
        assertEquals(
            "above a block: the rows under it stay under it",
            listOf("s", "r", "n", "x", "y", "m", "t", "u"),
            tree.placed(Drop("s", "tree", "r")).categories[0].tasks.map { it.id },
        )
    }

    @Test
    fun aFoldedRowOrAFilterMovesTheRowsItHidesToo() {
        val folded = Board.lines(tree, Filter.NONE, folds = setOf("n"))
        assertEquals(listOf("n", "m"), (Board.lift(folded, row("r")).block("r") as Block).children.map { it.task.id })
        assertEquals(Ops.place("r", "tree", "t"), drop(folded, "r", row("s")))
        val done = Filter(statuses = setOf(Status.COMPLETED))
        val lines = Board.lines(tree, done)
        assertEquals(listOf(header("tree"), row("r"), row("n"), row("x"), row("y"), "h:tree", header("other"), "h:other"), lines.map { it.key })
        val lifted = Board.lift(lines, row("r"))
        val order = lifted.drag("r", header("other"))
        val drop = dropPlace(order, order.block("r"), lifted)!!
        assertEquals(Ops.place("r", "other", "o"), drop.op)
        assertEquals(listOf("r", "n", "x", "y", "m", "o"), tree.placed(drop).categories[1].tasks.map { it.id })
    }
}
