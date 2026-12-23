package io.github.ilyasturki.ordo.compose.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.builtins.serializer
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.JsonTransformingSerializer
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive

// Read only: the core's JSON stays the copy that is stored and synced, so a field this app
// doesn't know survives.
val json = Json {
    ignoreUnknownKeys = true
    explicitNulls = false
}

@Serializable
data class Task(
    val id: String,
    @SerialName("parent_id") val parentId: String = "",
    val title: String = "",
    val status: String = Status.TODO,
    @Serializable(with = Priority.Legacy::class) val priority: String = "",
    val description: String = "",
    val kind: String = "",
    @SerialName("tag_color") val tagColor: String = "",
    val pinned: Boolean = false,
) {
    val separator: Boolean get() = kind == "separator"
    val note: Boolean get() = kind == "note"
    val line: Boolean get() = kind != ""
    val finished: Boolean get() = status == Status.COMPLETED || status == Status.CANCELLED
}

// A group of the list: a top-level note and the rows under it, or the run of top-level tasks between two
// notes, which has no header. A direct row of a note has no parentId here, as in a file before schema 6.
// last and next are the ids of the run's last top-level row and of the top-level row after the group, for a run.
data class Category(
    val id: String,
    val name: String,
    val pinned: Boolean = false,
    val tasks: List<Task> = emptyList(),
    val loose: Boolean = false,
    val last: String = "",
    val next: String = "",
) {
    companion object {
        const val LOOSE = "loose-"
        const val LOOSE_NAME = "Top level"
    }
}

// The project file's rows, schema 6; a copy cached before it holds categories.
@Serializable
private data class ProjectFile(
    val id: String,
    val name: String = "",
    @SerialName("updated_at") val updatedAt: String = "",
    val tasks: List<Task> = emptyList(),
    val categories: List<LegacyCategory> = emptyList(),
    val group: String = "",
    val pinned: Boolean = false,
)

@Serializable
private data class LegacyCategory(
    val id: String,
    val name: String = "",
    val pinned: Boolean = false,
    val tasks: List<Task> = emptyList(),
)

data class Project(
    val id: String,
    val name: String = "",
    val updatedAt: String = "",
    val categories: List<Category> = emptyList(),
    val group: String = "",
    val pinned: Boolean = false,
    val tops: List<Task> = emptyList(),
) {
    // The order category.reverse carries: the pinned run and the unpinned run each flipped.
    fun reversedCategories(): List<String> =
        tops.partition { it.pinned }.let { (pinned, rest) -> pinned.reversed() + rest.reversed() }.map { it.id }

    fun category(id: String): Category? = categories.firstOrNull { it.id == id }

    fun find(taskId: String): Pair<Category, Task>? {
        for (cat in categories) {
            val task = cat.tasks.firstOrNull { it.id == taskId } ?: continue
            return cat to task
        }
        return null
    }

    // The group a top-level row heads or sits in.
    fun groupOf(topId: String): Category? =
        category(topId) ?: categories.firstOrNull { c -> c.loose && c.tasks.any { it.id == topId } }

    // The file's rows, which the groups were cut from.
    fun rows(): List<Task> = categories.flatMap { c ->
        if (c.loose) return@flatMap c.tasks
        val head = tops.firstOrNull { it.id == c.id } ?: Task(c.id, title = c.name, kind = "note", pinned = c.pinned)
        listOf(head) + c.tasks.map { if (it.parentId == "") it.copy(parentId = c.id) else it }
    }

    fun withRows(rows: List<Task>): Project = copy(categories = groups(rows), tops = rows.filter { it.parentId == "" })

    val rowCount: Int get() = categories.sumOf { c -> c.tasks.count { !it.line } }

    companion object {
        fun parse(raw: String): Project {
            val f = json.decodeFromString(ProjectFile.serializer(), raw)
            if (f.tasks.isEmpty() && f.categories.isNotEmpty()) {
                val cats = f.categories.map { Category(it.id, it.name, it.pinned, it.tasks) }
                return Project(f.id, f.name, f.updatedAt, cats, f.group, f.pinned, f.categories.map { Task(it.id, title = it.name, kind = "note", pinned = it.pinned) })
            }
            return Project(f.id, f.name, f.updatedAt, groups(f.tasks), f.group, f.pinned, f.tasks.filter { it.parentId == "" })
        }

        // The rows are in tree order: a top-level row is followed by the rows under it.
        fun groups(rows: List<Task>): List<Category> {
            val spans = ArrayList<IntArray>()
            var i = 0
            while (i < rows.size) {
                var end = i + 1
                while (end < rows.size && rows[end].parentId != "") end++
                val run = spans.lastOrNull()?.takeIf { !rows[i].note && !rows[it[0]].note }
                if (run != null) {
                    run[1] = end
                    run[2] = i
                } else {
                    spans += intArrayOf(i, end, i)
                }
                i = end
            }
            return spans.mapIndexed { k, (from, to, lastTop) ->
                val head = rows[from]
                if (head.note) {
                    val under = rows.subList(from + 1, to).map { if (it.parentId == head.id) it.copy(parentId = "") else it }
                    Category(head.id, head.title, head.pinned, under)
                } else {
                    Category(Category.LOOSE + head.id, Category.LOOSE_NAME, tasks = rows.subList(from, to), loose = true, last = rows[lastTop].id, next = spans.getOrNull(k + 1)?.let { rows[it[0]].id }.orEmpty())
                }
            }
        }

        // A copy saved before schema 6 groups its rows into categories: the core turns it into rows.
        fun holdsCategories(raw: String): Boolean = "\"categories\"" in raw
    }
}

object Status {
    const val TODO = "todo"
    const val IN_PROGRESS = "in_progress"
    const val COMPLETED = "completed"
    const val CANCELLED = "cancelled"
    val all = listOf(TODO, IN_PROGRESS, COMPLETED, CANCELLED)

    fun label(status: String): String = when (status) {
        TODO -> "Todo"
        IN_PROGRESS -> "In Progress"
        COMPLETED -> "Completed"
        CANCELLED -> "Cancelled"
        else -> status
    }

    // What status.cycle steps to.
    fun next(status: String): String = when (status) {
        TODO -> IN_PROGRESS
        IN_PROGRESS -> COMPLETED
        COMPLETED -> CANCELLED
        else -> TODO
    }
}

// Medium is the missing field (docs/file-format.md); the cache an older build wrote can still hold "medium".
object Priority {
    val all = listOf("critical", "high", "", "low", "trivial")

    fun label(priority: String): String =
        if (priority == "") "Medium" else priority.replaceFirstChar { it.uppercase() }

    internal object Legacy : JsonTransformingSerializer<String>(String.serializer()) {
        override fun transformDeserialize(element: JsonElement) =
            if (element.jsonPrimitive.content == "medium") JsonPrimitive("") else element
    }
}

object Tags {
    val all = listOf("green", "blue", "magenta", "cyan")

    // A diamond mark from a file written before the four dots reads as its colour's dot.
    fun dot(color: String): String = color.removeSuffix("-diamond")

    fun label(color: String): String =
        if (color == "") "None" else dot(color).replaceFirstChar { it.uppercase() }
}

private val versionPattern = Regex("""\bv?\d+\.\d+(?:\.\d+)?""")

// The name holds a version as internal/domain does: v1.2 or 1.2.3, not the start of 1.2.3.4.
fun hasVersion(name: String): Boolean = versionPattern.findAll(name).any { m ->
    val rest = name.substring(m.range.last + 1)
    !(rest.length >= 2 && rest[0] == '.' && rest[1] in '0'..'9')
}
