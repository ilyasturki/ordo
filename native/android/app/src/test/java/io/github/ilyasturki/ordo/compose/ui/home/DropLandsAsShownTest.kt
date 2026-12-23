package io.github.ilyasturki.ordo.compose.ui.home

import io.github.ilyasturki.ordo.compose.core.perform
import io.github.ilyasturki.ordo.compose.model.Block
import io.github.ilyasturki.ordo.compose.model.Board
import io.github.ilyasturki.ordo.compose.model.Filter
import io.github.ilyasturki.ordo.compose.model.Header
import io.github.ilyasturki.ordo.compose.model.Line
import io.github.ilyasturki.ordo.compose.model.Movable
import io.github.ilyasturki.ordo.compose.model.Project
import io.github.ilyasturki.ordo.compose.model.Section
import io.github.ilyasturki.ordo.compose.model.Status
import io.github.ilyasturki.ordo.compose.sync.PipeCore
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File

private const val PID = "0rd0-web-fixture"
private const val FEATURE = "cccccccc-0000-4000-8000-000000000008"
private const val FIX = "cccccccc-0000-4000-8000-000000000012"
private const val DOCUMENTATION = "cccccccc-0000-4000-8000-000000000019"
private const val WEB_UI = "aaaaaaaa-0000-4000-8000-000000000001"
private const val INBOX = "cccccccc-0000-4000-8000-000000000018"
private const val HOME = "cccccccc-0000-4000-8000-000000000031"
private const val SHAPES = "cccccccc-0000-4000-8000-000000000010"
private const val LATER = "bbbbbbbb-0000-4000-8000-000000000006"
private const val DONE = "dddddddd-0000-4000-8000-000000000012"
private const val MID = "dddddddd-0000-4000-8000-000000000004"

// Every drop of every row and section line onto every slot of the seed and of drag.json, as the list shows it, run through the
// real core: the list the edit leaves is the one shown at the release, and the one the release lays out.
class DropLandsAsShownTest {
    private val RUN = "run"

    private val core = PipeCore()

    @After
    fun tearDown() = core.close()

    private data class View(val name: String, val filter: Filter = Filter.NONE, val peek: String? = null, val folds: Set<String> = emptySet())

    private val todo = Filter(statuses = setOf(Status.TODO))

    private val fixtures = mapOf(
        "seed.json" to listOf(
            View("all"),
            View("todo", todo),
            View("a peek", todo, peek = DOCUMENTATION),
            View("high", Filter(priorities = setOf("high"))),
            View("a revealed section", Filter(priorities = setOf("high")), peek = LATER),
            View("one category", Filter(categories = setOf(FEATURE))),
            View("folded categories", folds = setOf(FIX, DOCUMENTATION)),
            View("a folded row", folds = setOf(WEB_UI)),
        ),
        // Sections the filters hide whole: at a category's head, in its middle, at its tail; an empty category,
        // a separator and a note shown by their own tag, a note holding rows.
        "drag.json" to listOf(
            View("all"),
            View("todo", todo),
            View("open", Filter(statuses = setOf(Status.TODO, Status.IN_PROGRESS))),
            View("green", Filter(tags = setOf("green"))),
            View("blue", Filter(tags = setOf("blue"))),
            View("a peek", todo, peek = SHAPES),
            View("a revealed section", todo, peek = DONE),
            View("a revealed section with a note", todo, peek = MID),
            View("one category", Filter(categories = setOf(INBOX))),
            View("folded categories", folds = setOf(HOME, SHAPES)),
        ),
        // Runs of top-level rows between notes, whose drags fold the notes.
        "toplevel.json" to listOf(View("all"), View("todo", todo)),
    )

    // A run's header is only the space before it, and takes the id of whatever row comes first.
    private fun shape(lines: List<Line>) = lines.filter { it is Header || it is Movable }.map { if (it is Header && it.category.loose) RUN else it.key }

    private fun spaced(shape: List<String>) = shape.filterIndexed { i, k -> k != RUN || shape.getOrNull(i + 1)?.let { it != RUN && !it.startsWith("c:") } == true }

    private fun names(lines: List<Line>) = lines.map {
        when (it) {
            is Header -> "[${it.category.name}]"
            is Block -> it.row.task.title
            is Section -> "<${it.row.task.title} ${it.count}${if (it.revealed) " shown" else ""}>"
            else -> it.key.take(1)
        }
    }

    @Test
    fun everyDropLandsWhereItWasShown() {
        val failures = ArrayList<String>()
        var drops = 0
        for ((file, views) in fixtures) {
            val raw = File(System.getProperty("ordo.repo")!!, "testdata/native/$file").readText()
            val project = Project.parse(raw)
            for (v in views) {
                val lines = Board.lines(project, v.filter, v.peek, folds = v.folds)
                for (line in lines.filterIsInstance<Movable>()) {
                    // As the list does: the notes fold while a top-level row moves.
                    val shut = if (line.top) project.categories.filterNot { it.loose }.map { it.id }.toSet() else emptySet()
                    val lifted = Board.lift(if (line.top) Board.lines(project, v.filter, v.peek, folds = v.folds + shut) else lines, line.key)
                    val block = lifted.first { it.key == line.key } as Movable
                    val under = shape(lines).toSet() - shape(lifted).toSet()
                    val depth = (block as? Block)?.row?.depth ?: 0
                    // With the notes shut, only the notes and the rows say where a top-level row is.
                    val marks = { s: List<String> -> if (block.top) s.filter { it != RUN } else spaced(s) }
                    for ((t, over) in lifted.withIndex()) {
                        if (over.key == block.key || !swappable(over, t, block.top)) continue
                        val order = moved(lifted, block.key, over.key) ?: continue
                        for (d in depths(order, block)) {
                            val what = "$file ${v.name}: ${block.row.task.title} onto ${over.key} at depth $d"
                            val drop = dropPlace(order, block, lifted, d)
                            val op = drop?.op
                            val same = if (block.top) marks(shape(order)) == marks(shape(lifted)) else shape(order) == shape(lifted)
                            if (same && d == depth) {
                                if (op != null) failures += "$what: sends $op for an order it didn't change"
                                continue
                            }
                            if (drop == null || op == null) {
                                failures += "$what: sends nothing"
                                continue
                            }
                            drops++
                            core.open(raw)
                            val answer = core.perform(PID, op)
                            if (!answer.applied) {
                                failures += "$what: $op answered ${answer.status}"
                                continue
                            }
                            val folds = v.folds - drop.unfold
                            val held = if (v.filter.active && block is Block) project.lineage(block.row.task.id) else emptySet()
                            val editedProject = Project.parse(core.project(PID))
                            val edited = Board.lines(editedProject, v.filter, v.peek, held, folds)
                            val laid = Board.lines(project.placed(drop), v.filter, v.peek, held, folds)
                            if (names(laid) != names(edited)) failures += "$what: the release lays out ${names(laid)}, the edit leaves ${names(edited)}"
                            val landedAt = edited.firstOrNull { it.key == block.key } as? Block
                            if (landedAt != null && landedAt.row.depth != d) failures += "$what: lands at depth ${landedAt.row.depth}"
                            // A peek reveals the rows its line counts: a separator the drop turns plain, or into a line, takes rows out of its reach or into it.
                            val peeked = shape(lines).toSet() - shape(Board.lines(project, v.filter, folds = v.folds)).toSet() - block.key - under
                            val revealed = shape(edited).toSet() - shape(Board.lines(editedProject, v.filter, null, held, folds)).toSet()
                            val after = shape(edited).filter { (it !in revealed || it in shape(order)) && it !in under }
                            val shown = shape(order) - (peeked - after.toSet())
                            val landed = if (drop.unfold != "") after.filter { it in shown } else after
                            val above = { s: List<String> -> s.getOrNull(s.indexOf(block.key) - 1) }
                            val title = { s: List<String> -> s.map { k -> if (k == RUN) "-" else names(listOf(lines.first { it.key == k })).single() } }
                            if (block.top && editedProject.categories.none { c -> c.loose && c.tasks.any { it.id == drop.id } }) failures += "$what: lands in a note"
                            if (marks(landed) != marks(shown) || above(marks(landed)) != above(marks(shown))) failures += "$what: shown ${title(shown)}, landed ${names(edited.filter { it is Header || it is Movable })}"
                        }
                    }
                }
            }
        }
        assertEquals("${failures.size} of $drops drops:\n" + failures.take(20).joinToString("\n"), 0, failures.size)
        assertTrue("only $drops drops", drops > 1_000)
    }
}
