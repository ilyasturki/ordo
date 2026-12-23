package io.github.ilyasturki.ordo.compose.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put
import java.security.SecureRandom

// What internal/core answers an edit; queue and undo stay JSON, sent back as the core wrote them.
@Serializable
data class Answer(
    val status: String,
    val msg: String = "",
    val row: String = "",
    val saved: Boolean = false,
    val theirs: String? = null,
    val clash: Clash? = null,
    val queue: JsonObject? = null,
    val undo: List<JsonObject> = emptyList(),
) {
    val applied: Boolean get() = status == "applied"
}

// A category name a sibling holds: taken is that sibling, mine and other the names that free it.
@Serializable
data class Clash(
    val taken: String,
    @SerialName("this") val mine: String,
    val other: String,
    val up: String? = null,
    val down: String? = null,
    @SerialName("shift_up") val shiftUp: List<ClashRename> = emptyList(),
    @SerialName("shift_down") val shiftDown: List<ClashRename> = emptyList(),
    @SerialName("shift_up_label") val shiftUpLabel: String = "",
    @SerialName("shift_down_label") val shiftDownLabel: String = "",
)

// One step of a clash's cascade; an empty cat is the edited category itself.
@Serializable
data class ClashRename(val cat: String = "", val from: String = "", val to: String)

// The ops of docs/sync.md the app makes.
object Ops {
    private fun op(action: String, vararg fields: Pair<String, Any?>): JsonObject = buildJsonObject {
        put("action", action)
        for ((k, v) in fields) {
            when (v) {
                null -> {}
                is String -> if (v != "") put(k, v)
                is Int -> put(k, v)
                is Boolean -> if (v) put(k, true)
                is List<*> -> put(k, JsonArray(v.map { JsonPrimitive(it as String) }))
                else -> error("unsupported field $k")
            }
        }
    }

    fun cycle(id: String) = op("status.cycle", "ids" to listOf(id))
    fun status(id: String, value: String) = op("status.set", "ids" to listOf(id), "value" to value)
    fun priority(id: String, value: String) = op("priority.set", "ids" to listOf(id), "value" to value)
    fun tag(id: String, value: String) = op("tag.set", "ids" to listOf(id), "value" to value)
    fun kind(id: String, note: Boolean) = op("task.kind", "ids" to listOf(id), "value" to if (note) "note" else "")
    fun title(id: String, title: String, base: String) =
        op("task.title", "ids" to listOf(id), "title" to title, "base" to base)
    fun description(id: String, text: String, base: String) =
        op("task.description", "ids" to listOf(id), "text" to text, "base" to base)
    fun attach(id: String, lines: List<String>) = op("task.attach", "ids" to listOf(id), "lines" to lines)
    // A run of loose top-level tasks has no row to sit under: its ops name none and land at the top level.
    private fun under(cat: String) = if (cat.startsWith(Category.LOOSE)) "" else cat

    // cat, not parent, names the note: a note gone from the file refuses the edit instead of leaving the row top-level.
    fun add(cat: String, title: String, parent: String = "") =
        op("task.add", "cat" to under(cat), "title" to title, "parent" to parent)
    fun insert(cat: String, after: String, title: String) =
        op("task.insert", "cat" to under(cat), "ids" to (if (after == "") emptyList() else listOf(after)), "title" to title)
    fun separator(cat: String, after: String, label: String) =
        op("separator.add", "cat" to under(cat), "ids" to (if (after == "") emptyList() else listOf(after)), "title" to label)
    fun note(cat: String, after: String, text: String) =
        op("note.add", "cat" to under(cat), "ids" to (if (after == "") emptyList() else listOf(after)), "title" to text)
    fun noteUnder(parent: String, text: String) = op("note.add", "parent" to parent, "title" to text)
    fun delete(id: String) = op("task.delete", "ids" to listOf(id))
    fun move(id: String, cat: String) = op("task.move", "ids" to listOf(id), "cat" to under(cat))
    fun place(id: String, cat: String, before: String, parent: String = "") =
        op("task.place", "ids" to listOf(id), "cat" to under(cat), "parent" to parent, "before" to before)
    fun categoryAdd(title: String, before: String = "") = op("category.add", "title" to title, "before" to before)
    fun versionNext(cat: String) = op("version.next", "cat" to cat)
    fun categoryRename(cat: String, title: String) = op("category.rename", "cat" to cat, "title" to title)
    fun categoryRenames(ids: List<String>, lines: List<String>) = op("category.renames", "ids" to ids, "lines" to lines)
    fun categoryReverse(ids: List<String>) = op("category.reverse", "ids" to ids)
    fun categoryDelete(cat: String) = op("category.delete", "cat" to cat)
    fun pin(id: String, pinned: Boolean) = op("row.pin", "ids" to listOf(id), "value" to pinned.toString())
    fun topPlace(id: String, before: String) = op("task.place", "ids" to listOf(id), "before" to before)
    fun projectCreate(title: String) = op("project.create", "title" to title)
    fun projectRename(title: String) = op("project.rename", "title" to title)
    fun projectDelete() = op("project.delete")
    fun projectGroup(group: String) = op("project.group", "value" to group)
    fun projectPin(pinned: Boolean) = op("project.pin", "value" to pinned.toString())

    private val random = SecureRandom()

    // The ID ordo mints: 16 random bytes as lowercase hex in 8-4-4-4-12 groups.
    fun newId(): String {
        val b = ByteArray(16).also(random::nextBytes)
        val h = b.joinToString("") { "%02x".format(it) }
        return "${h.substring(0, 8)}-${h.substring(8, 12)}-${h.substring(12, 16)}-${h.substring(16, 20)}-${h.substring(20)}"
    }
}
