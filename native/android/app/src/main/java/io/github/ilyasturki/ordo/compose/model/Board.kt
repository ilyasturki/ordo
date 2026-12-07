package io.github.ilyasturki.ordo.compose.model

data class Row(
    val task: Task,
    val childDone: Int = 0,
    val childTotal: Int = 0,
    val images: Int = 0,
    val preview: String = "",
    val muted: Boolean = false,
    val folded: Boolean = false,
)

sealed interface Line {
    val key: String
    val cat: String
}

// A folded header also tells what the TUI's does of the rows it hides: their status and, on a top-level category, how many are finished.
data class Header(
    val category: Category,
    val parentName: String,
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

// A top-level row with the subtasks the filter shows: the unit a drag moves.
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
// place, and a line counting the other rows it hides. A folded category shows its header alone, and
// hides its sub-categories; a folded row hides its subtasks.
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
        val names = project.categories.associate { it.id to it.name }
        val out = ArrayList<Line>()
        var foldedParent = ""
        for (cat in project.categories) {
            if (cat.parentId == "") foldedParent = "" else if (cat.parentId == foldedParent) continue
            if (cat.id in folds) {
                if (cat.parentId == "") foldedParent = cat.id
                out += foldedHeader(project, cat, names[cat.parentId].orEmpty())
                continue
            }
            out += Header(cat, names[cat.parentId].orEmpty())
            val first = out.size
            val shown = shownRows(cat, filter, held)
            val peeking = peek == cat.id
            val sections = filter.categoryVisible(cat)
            fun blocks(from: Int, to: Int, revealed: Boolean) {
                var i = from
                while (i < to) {
                    val end = blockEnd(cat.tasks, i)
                    if (shown[i] || revealed) {
                        val folded = cat.tasks[i].id in folds
                        val children = (i + 1 until end)
                            .filter { !folded && (shown[it] || revealed) }
                            .map { row(cat.tasks[it], cat, filter, held, hidden = !shown[it]) }
                        val kids = cat.tasks.subList(i + 1, end)
                        out += Block(
                            cat.id,
                            row(cat.tasks[i], cat, filter, held, hidden = !shown[i]).copy(
                                childDone = kids.count { it.finished },
                                childTotal = kids.size,
                                folded = folded && kids.isNotEmpty(),
                            ),
                            children,
                        )
                    }
                    i = end
                }
            }
            var hidden = 0
            var i = 0
            while (i < cat.tasks.size) {
                val t = cat.tasks[i]
                if (sections && t.separator && !shown[i]) {
                    val end = sectionEnd(cat.tasks, shown, i)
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
                val end = blockEnd(cat.tasks, i)
                blocks(i, end, peeking)
                hidden += (i until end).count { !shown[it] && !cat.tasks[it].line }
                i = end
            }
            if (hidden > 0) out += Hidden(cat.id, hidden, peeking)
            if (out.size == first && project.categories.none { it.parentId == cat.id }) out += NoTasks(cat.id)
        }
        return out
    }

    // headerOf and aggregateStatus of internal: a parent speaks for its sub-categories too.
    private fun foldedHeader(project: Project, cat: Category, parentName: String): Header {
        val tree = if (cat.parentId != "") cat.tasks else project.categories.filter { it.id == cat.id || it.parentId == cat.id }.flatMap { it.tasks }
        val tasks = tree.filter { !it.line }
        val counted = cat.parentId == ""
        return Header(
            cat,
            parentName,
            folded = true,
            status = aggregateStatus(tasks),
            done = if (counted) tasks.count { it.finished } else 0,
            total = if (counted) tasks.size else 0,
        )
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
        preview = Description.preview(task.description),
        muted = !task.line && (hidden || (task.id in held && !filter.taskVisible(task, cat))),
    )

    // The TUI's search (internal/app/search.go rowMatches) as a narrower list: a row stays when it or a subtask matches, every row under a matching category.
    fun search(lines: List<Line>, query: String): List<Line> {
        val q = query.trim()
        if (q == "") return lines
        val out = ArrayList<Line>()
        var header: Header? = null
        var named = false
        for (line in lines) {
            when (line) {
                is Header -> {
                    header = line
                    named = contains(line.category.name, q)
                    if (named) out += line
                }
                is Block -> {
                    val children = if (named) line.children else line.children.filter { matches(it.task, q) }
                    if (named || children.isNotEmpty() || matches(line.row.task, q)) {
                        if (!named) header?.let { out += it }
                        header = null
                        out += line.copy(children = children)
                    }
                }
                is Section, is Hidden -> {}
                is NoTasks -> if (named) out += line
            }
        }
        return out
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
        // A line shows with a task of its section, from a separator to the next or the category's end (internal/app/sync.go showSections).
        var start = 0
        while (start < tasks.size) {
            var end = start + 1
            while (end < tasks.size && !tasks[end].separator) end++
            if ((start until end).any { !tasks[it].line && shown[it] }) {
                for (j in start until end) if (tasks[j].line) shown[j] = true
            }
            start = end
        }
        var i = 0
        while (i < tasks.size) {
            val end = blockEnd(tasks, i)
            for (j in i + 1 until end) shown[i] = shown[i] || shown[j]
            i = end
        }
        return shown
    }

    // Where a separator or a note the category's menu adds goes: after the line it added last while only lines stand above that one, so lines added in a row keep their order; first otherwise.
    fun lineAfter(cat: Category, last: String): String {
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

    fun blockEnd(tasks: List<Task>, i: Int): Int {
        var end = i + 1
        if (tasks[i].parentId != "") return end
        while (end < tasks.size && tasks[end].parentId == tasks[i].id) end++
        return end
    }
}
