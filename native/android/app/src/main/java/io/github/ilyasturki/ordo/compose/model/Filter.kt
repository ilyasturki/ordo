package io.github.ilyasturki.ordo.compose.model

import kotlinx.serialization.Serializable
import kotlinx.serialization.builtins.SetSerializer
import kotlinx.serialization.builtins.serializer
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.JsonTransformingSerializer
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonPrimitive

// "none" on disk and on the wire, "" here, where it matches a task's empty field. Older prefs.json files hold "", older builds also "medium".
internal object Buckets : JsonTransformingSerializer<Set<String>>(SetSerializer(String.serializer())) {
    private fun swap(element: JsonElement, from: String, to: String) = JsonArray(
        element.jsonArray.map { if (it.jsonPrimitive.content == from) JsonPrimitive(to) else it },
    )

    override fun transformDeserialize(element: JsonElement) = swap(swap(element, "none", ""), "medium", "")

    override fun transformSerialize(element: JsonElement) = swap(element, "", "none")
}

// The TUI's filter (internal/app/state.go): "" is the medium and the untagged bucket.
@Serializable
data class Filter(
    val off: Boolean = false,
    val statuses: Set<String> = emptySet(),
    @Serializable(with = Buckets::class) val priorities: Set<String> = emptySet(),
    val categories: Set<String> = emptySet(),
    @Serializable(with = Buckets::class) val tags: Set<String> = emptySet(),
    // Separator IDs: a row shows only inside a listed section.
    val sections: Set<String> = emptySet(),
) {
    val hasValues: Boolean
        get() = statuses.isNotEmpty() || priorities.isNotEmpty() || categories.isNotEmpty() || tags.isNotEmpty() || sections.isNotEmpty()

    val active: Boolean get() = hasValues && !off

    fun categoryVisible(cat: Category): Boolean =
        off || categories.isEmpty() || cat.id in categories || cat.loose && allLoose

    fun taskVisible(task: Task, cat: Category): Boolean {
        if (!active) return true
        if (statuses.isNotEmpty() && task.status !in statuses) return false
        if (priorities.isNotEmpty() && task.priority !in priorities) return false
        if (!categoryVisible(cat)) return false
        if (tags.isNotEmpty() && Tags.dot(task.tagColor) !in tags) return false
        return true
    }

    // A line's own verdict (internal/app/state.go LineMatches): a tag list alone hides a note, and only its tag or a category list alone shows a separator.
    fun lineMatches(line: Task, cat: Category): Boolean {
        if (!active) return true
        if (!categoryVisible(cat)) return false
        if (line.note) return tags.isEmpty() || Tags.dot(line.tagColor) in tags
        if (statuses.isEmpty() && priorities.isEmpty() && tags.isEmpty()) return true
        return line.tagColor != "" && Tags.dot(line.tagColor) in tags
    }

    // Category.LOOSE among the categories stands for every run of top-level rows.
    val allLoose: Boolean get() = Category.LOOSE in categories

    // Whether the section a row stands in, by its separator's ID or "" above the first, is one the filter keeps.
    fun sectionVisible(section: String): Boolean = !active || sections.isEmpty() || section in sections

    fun pruned(project: Project): Filter {
        val ids = project.categories.mapTo(HashSet()) { it.id }
        if (project.categories.any { it.loose }) ids += Category.LOOSE
        val rows = project.categories.flatMapTo(HashSet()) { c -> c.tasks.map { it.id } }
        if (categories.all { it in ids } && sections.all { it in rows }) return this
        return copy(categories = categories.filterTo(HashSet()) { it in ids }, sections = sections.filterTo(HashSet()) { it in rows })
    }

    companion object {
        val NONE = Filter()
    }
}
