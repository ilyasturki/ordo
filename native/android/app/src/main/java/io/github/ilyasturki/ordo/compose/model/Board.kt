package io.github.ilyasturki.ordo.compose.model

// childDone and childTotal count the tasks under the row at every depth, notes left out; parent says rows sit under it, tasks or notes.
// rails[a] says the line of the row's ancestor at depth a runs on past it; open, that its own line starts at its icon.
data class Row(
    val task: Task,
    val depth: Int = 0,
    val childDone: Int = 0,
    val childTotal: Int = 0,
    val parent: Boolean = false,
    val images: Int = 0,
    val muted: Boolean = false,
    val folded: Boolean = false,
    val rails: List<Boolean> = emptyList(),
    val open: Boolean = false,
)

sealed interface Line {
    val key: String
    val cat: String
}

// A folded header also tells what the TUI's does of the rows it hides: their status and how many are finished.
data class Header(
    val category: Category,
    val folded: Boolean = false,
    val status: String = "",
    val done: Int = 0,
    val total: Int = 0,
) : Line {
    override val key get() = "c:${category.id}"
    override val cat get() = category.id
}

// A line a drag lifts: its key is its row's, so a separator keeps its item as a section line and back.
sealed interface Movable : Line {
    val row: Row
    override val key: String get() = "t:${row.task.id}"
}

// A row at any depth; lifted, it carries the rows under it that the filter and the folds show, in file order.
data class Block(override val cat: String, override val row: Row, val children: List<Row>) : Movable

// A separator whose rows the filter hides, drawn as a separator; count is the rows of its run, which a peek of its ID reveals.
data class Section(override val cat: String, override val row: Row, val count: Int, val revealed: Boolean) : Movable

data class Hidden(override val cat: String, val count: Int, val peeking: Boolean) : Line {
    override val key get() = "h:$cat"
}

data class NoTasks(override val cat: String) : Line {
    override val key get() = "n:$cat"
}

// A row of the list on screen: its index in the lines, where it starts and how tall it is, in pixels.
data class Seen(val index: Int, val offset: Int, val size: Int)

// The list the TUI draws (internal/app/sync.go rebuildPositions): every category header, rows in
// file order with the finished ones in place, a separator the filter hides as a section line in its
// place, and a line counting the other rows it hides. A folded category shows its header alone; a
// folded row hides every row under it.
object Board {
    // The category with the most pixels between start and end, the upper one on a tie.
    fun focused(lines: List<Line>, seen: List<Seen>, start: Int, end: Int): String? {
        val pixels = LinkedHashMap<String, Int>()
        for (s in seen) {
            val cat = lines.getOrNull(s.index)?.cat ?: continue
            val shown = minOf(s.offset + s.size, end) - maxOf(s.offset, start)
            if (shown > 0) pixels[cat] = (pixels[cat] ?: 0) + shown
        }
        return pixels.maxByOrNull { it.value }?.key
    }

    // The category the top bar names and the + adds to: the focus, unless the filter hides it.
    fun target(project: Project, filter: Filter, focus: String?): Category? =
        project.categories.firstOrNull { it.id == focus && filter.categoryVisible(it) }
            ?: project.categories.firstOrNull(filter::categoryVisible)
            ?: project.categories.firstOrNull()

    fun lines(project: Project, filter: Filter, peek: String? = null, held: Set<String> = emptySet(), folds: Set<String> = emptySet()): List<Line> {
        val out = ArrayList<Line>()
        for (cat in project.categories) {
            if (cat.id in folds && !cat.loose) {
                out += foldedHeader(cat)
                continue
            }
            out += Header(cat)
            val first = out.size
            val tasks = cat.tasks
            val shown = shownRows(cat, filter, held)
            val depths = depths(tasks)
            val peeking = peek == cat.id
            val sections = filter.categoryVisible(cat)
            fun rowAt(i: Int): Row {
                val end = blockEnd(tasks, i)
                val under = tasks.subList(i + 1, end).filter { !it.line }
                return row(tasks[i], cat, filter, held, hidden = !shown[i]).copy(
                    depth = depths[i],
                    childDone = under.count { it.finished },
                    childTotal = under.size,
                    parent = end > i + 1,
                    folded = end > i + 1 && tasks[i].id in folds,
                )
            }
            fun blocks(from: Int, to: Int, revealed: Boolean) {
                var i = from
                while (i < to) {
                    val end = blockEnd(tasks, i)
                    if (shown[i] || revealed) {
                        out += Block(cat.id, rowAt(i), emptyList())
                        i = if (tasks[i].id in folds) end else i + 1
                    } else {
                        i = end
                    }
                }
            }
            var hidden = 0
            var i = 0
            while (i < tasks.size) {
                val t = tasks[i]
                if (sections && t.separator && !shown[i]) {
                    val end = sectionEnd(tasks, shown, i)
                    if (end == i + 1) {
                        out += Block(cat.id, row(t, cat, filter, held, hidden = false), emptyList())
                        i = end
                        continue
                    }
                    val revealed = peek == t.id
                    out += Section(cat.id, row(t, cat, filter, held, hidden = true), end - i - 1, revealed)
                    if (revealed) blocks(i + 1, end, true)
                    i = end
                    continue
                }
                val end = blockEnd(tasks, i)
                blocks(i, end, peeking)
                hidden += (i until end).count { !shown[it] && !tasks[it].line }
                i = end
            }
            if (hidden > 0) out += Hidden(cat.id, hidden, peeking)
            if (out.size == first) out += NoTasks(cat.id)
        }
        return railed(out)
    }

    // The thin lines: each open parent's runs from its icon to its last direct child shown.
    fun railed(lines: List<Line>): List<Line> {
        val out = lines.toMutableList()
        val later = ArrayList<Boolean>()
        for (i in out.indices.reversed()) {
            val line = out[i]
            if (line !is Block) {
                later.clear()
                continue
            }
            val d = line.row.depth
            val rails = List(d) { later.getOrElse(it + 1) { false } }
            val open = later.getOrElse(d + 1) { false }
            if (rails != line.row.rails || open != line.row.open) out[i] = line.copy(row = line.row.copy(rails = rails, open = open))
            while (later.size > d) later.removeAt(later.lastIndex)
            while (later.size < d) later += false
            later += true
        }
        return out
    }

    // The lines once a row is lifted: it carries the rows shown under it.
    fun lift(lines: List<Line>, key: String): List<Line> {
        val i = lines.indexOfFirst { it.key == key }
        val line = lines.getOrNull(i) as? Block ?: return lines
        var end = i + 1
        while (end < lines.size && (lines[end] as? Block)?.row?.depth?.let { it > line.row.depth } == true) end++
        if (end == i + 1) return lines
        val children = lines.subList(i + 1, end).map { (it as Block).row }
        return lines.subList(0, i) + line.copy(children = children) + lines.subList(end, lines.size)
    }

    private fun foldedHeader(cat: Category): Header {
        val tasks = cat.tasks.filter { !it.line }
        return Header(cat, folded = true, status = aggregateStatus(tasks), done = tasks.count { it.finished }, total = tasks.size)
    }

    private fun aggregateStatus(tasks: List<Task>): String = when {
        tasks.isEmpty() -> ""
        tasks.any { it.status == Status.IN_PROGRESS } -> Status.IN_PROGRESS
        tasks.all { it.finished } -> Status.COMPLETED
        tasks.any { it.finished } -> Status.IN_PROGRESS
        else -> Status.TODO
    }

    // Muted: a row only a peek shows, or one held where an edit left it though the filter no longer matches.
    private fun row(task: Task, cat: Category, filter: Filter, held: Set<String>, hidden: Boolean) = Row(
        task = task,
        images = Description.images(task.description),
        muted = !task.line && (hidden || (task.id in held && !filter.taskVisible(task, cat))),
    )

    // The TUI's search (internal/app/search.go rowMatches) as a narrower list: a row stays when it or a row under it matches, every row under a matching category.
    fun search(lines: List<Line>, query: String): List<Line> {
        val q = query.trim()
        if (q == "") return lines
        val out = ArrayList<Line>()
        val kept = matching(lines, q)
        var header: Header? = null
        var named = false
        for (line in lines) {
            when (line) {
                is Header -> {
                    header = line
                    named = !line.category.loose && contains(line.category.name, q)
                    if (named) out += line
                }
                is Block -> if (named || line.key in kept) {
                    if (!named) header?.let { out += it }
                    header = null
                    out += line
                }
                is Section, is Hidden -> {}
                is NoTasks -> if (named) out += line
            }
        }
        return railed(out)
    }

    // The rows that match, with every row they sit under.
    private fun matching(lines: List<Line>, query: String): Set<String> {
        val kept = HashSet<String>()
        var under = Int.MAX_VALUE
        for (line in lines.asReversed()) {
            if (line !is Block) {
                under = Int.MAX_VALUE
                continue
            }
            val d = line.row.depth
            if (d < under && under != Int.MAX_VALUE || matches(line.row.task, query)) {
                kept += line.key
                under = minOf(under, d)
            }
        }
        return kept
    }

    private fun matches(task: Task, query: String): Boolean =
        contains(task.title, query) || contains(Description.display(task.description), query)

    // The TUI's smartcase: an uppercase letter in the query makes it case-sensitive.
    private fun contains(text: String, query: String): Boolean =
        text.contains(query, ignoreCase = query.none(Char::isUpperCase))

    fun shownRows(cat: Category, filter: Filter, held: Set<String> = emptySet()): BooleanArray {
        val tasks = cat.tasks
        var section = ""
        val shown = BooleanArray(tasks.size) { i ->
            val t = tasks[i]
            if (t.separator) section = t.id
            t.id in held || filter.sectionVisible(section) && if (t.line) filter.lineMatches(t, cat) else filter.taskVisible(t, cat)
        }
        // A row that shows brings the rows it sits under, whatever they match (internal/domain ShowAncestors).
        val at = tasks.withIndex().associate { it.value.id to it.index }
        for (i in tasks.indices.reversed()) {
            if (shown[i] && tasks[i].parentId != "") at[tasks[i].parentId]?.let { shown[it] = true }
        }
        // A separator shows with a row of its section, up to the next separator or the category's end (showSections).
        var start = 0
        while (start < tasks.size) {
            var end = start + 1
            while (end < tasks.size && !tasks[end].separator) end++
            if (tasks[start].separator && (start + 1 until end).any { shown[it] }) shown[start] = true
            start = end
        }
        return shown
    }

    // Where an added separator or note goes: below a run of top-level rows; in a note, after the line added last while only lines stand above that one, so lines added in a row keep their order, first otherwise.
    fun lineAfter(cat: Category, last: String): String {
        if (cat.loose) return cat.last
        val at = cat.tasks.indexOfFirst { it.id == last }
        return if (at >= 0 && (0..at).all { cat.tasks[it].line }) last else ""
    }

    // Whether a note added after `after`, first in cat without one, would show under the filter.
    fun noteShows(cat: Category, filter: Filter, after: String): Boolean {
        val at = cat.tasks.indexOfFirst { it.id == after } + 1
        val tasks = cat.tasks.toMutableList().apply { add(at, Task(id = "+", status = "", kind = "note")) }
        return shownRows(cat.copy(tasks = tasks), filter)[at]
    }

    // internal/operations HiddenSectionEnd, which J and K step over as one block.
    private fun sectionEnd(tasks: List<Task>, shown: BooleanArray, sep: Int): Int {
        var end = sep + 1
        while (end < tasks.size && !shown[end] && !tasks[end].separator) end++
        return end
    }

    // The rows under tasks[i] as its page lists them, its children at depth 0, with their lines.
    fun under(cat: Category, i: Int): List<Row> {
        val tasks = cat.tasks
        val depths = depths(tasks)
        val lines = (i + 1 until blockEnd(tasks, i)).map { j ->
            val end = blockEnd(tasks, j)
            val below = tasks.subList(j + 1, end).filter { !it.line }
            Block(cat.id, row(tasks[j], cat, Filter.NONE, emptySet(), hidden = false).copy(
                depth = depths[j] - depths[i] - 1,
                childDone = below.count { it.finished },
                childTotal = below.size,
                parent = end > j + 1,
            ), emptyList())
        }
        return railed(lines).map { (it as Block).row }
    }

    // One past the last row under tasks[i], at every depth (internal/domain BlockEnd).
    fun blockEnd(tasks: List<Task>, i: Int): Int {
        val id = tasks[i].id
        var end = i + 1
        if (id == "" || end >= tasks.size || tasks[end].parentId != id) return end
        val inside = hashSetOf(id)
        while (end < tasks.size && tasks[end].parentId != "" && tasks[end].parentId in inside) {
            inside += tasks[end].id
            end++
        }
        return end
    }

    fun depths(tasks: List<Task>): IntArray {
        val depths = IntArray(tasks.size)
        val at = HashMap<String, Int>()
        for ((i, t) in tasks.withIndex()) {
            if (t.parentId != "") at[t.parentId]?.let { depths[i] = depths[it] + 1 }
            at[t.id] = i
        }
        return depths
    }
}
