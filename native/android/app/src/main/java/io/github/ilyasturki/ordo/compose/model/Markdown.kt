package io.github.ilyasturki.ordo.compose.model

import io.github.ilyasturki.ordo.compose.core.CoreApi
import io.github.ilyasturki.ordo.compose.core.GoCore
import kotlinx.serialization.Serializable

@Serializable
data class MdSpan(
    val kind: String,
    val start: Int,
    val end: Int,
    val marks: List<List<Int>> = emptyList(),
    val href: String = "",
)

@Serializable
data class MdLine(
    val start: Int,
    val end: Int,
    val block: String = "",
    val level: Int = 0,
    val task: String = "",
    val marks: List<List<Int>> = emptyList(),
    val spans: List<MdSpan> = emptyList(),
)

@Serializable
data class MdDoc(val lines: List<MdLine> = emptyList())

@Serializable
data class MdRendered(val text: String = "", val spans: List<MdSpan> = emptyList())

@Serializable
data class MdCounts(val done: Int = 0, val total: Int = 0)

// A text with its selection, in UTF-16 indices; ok is false when the helper had nothing to do.
@Serializable
data class MdEdit(val text: String, val start: Int, val end: Int, val ok: Boolean = false)

// The Go package behind every surface (internal/markdown), through the core's stateless calls.
object Markdown {
    private val lock = Any()
    private var core: CoreApi? = null

    fun use(core: CoreApi) = synchronized(lock) { this.core = core }

    private fun <T> call(run: (CoreApi) -> T): T = synchronized(lock) { run(core ?: GoCore().also { core = it }) }

    fun tokenize(text: String): MdDoc =
        if (text.isEmpty()) MdDoc() else call { json.decodeFromString(MdDoc.serializer(), it.tokenize(text)) }

    fun render(text: String): MdRendered =
        if (text.isEmpty()) MdRendered() else call { json.decodeFromString(MdRendered.serializer(), it.render(text)) }

    fun counts(text: String): MdCounts =
        if (!text.contains('[')) MdCounts() else call { json.decodeFromString(MdCounts.serializer(), it.counts(text)) }

    fun edit(op: String, text: String, start: Int, end: Int, arg: String = ""): MdEdit =
        call { json.decodeFromString(MdEdit.serializer(), it.markdownEdit(op, text, start, end, arg)) }

    const val ENTER = "enter"
    const val INDENT = "indent"
    const val OUTDENT = "outdent"
    const val CHECKBOX = "checkbox"
    const val BULLET = "bullet"
    const val BOLD = "bold"
    const val ITALIC = "italic"
    const val CODE = "code"
    const val LINK = "link"
    const val TYPE = "type"
    const val BACKSPACE = "backspace"

    // What the field's own change did, as a keyboard says it: a typed character, a newline or a backspace.
    // The helper runs on the text as it stood before, so a list goes on, a pair closes; null leaves the change as it is.
    fun typed(old: String, oldStart: Int, oldEnd: Int, new: String, newCursor: Int): MdEdit? {
        val s = minOf(oldStart, oldEnd)
        val e = maxOf(oldStart, oldEnd)
        if (s > old.length || e > old.length) return null
        val kept = old.length - (e - s)
        if (new.length == kept + 1 && newCursor == s + 1 && new.startsWith(old.substring(0, s)) && new.endsWith(old.substring(e))) {
            val c = new.substring(s, s + 1)
            val op = if (c == "\n") ENTER else TYPE
            if (op == TYPE && c[0].isSurrogate()) return null
            return edit(op, old, s, e, if (op == TYPE) c else "").takeIf { it.ok }
        }
        if (s == e && s > 0 && new.length == old.length - 1 && newCursor == s - 1 && new == old.removeRange(s - 1, s)) {
            return edit(BACKSPACE, old, s, e).takeIf { it.ok }
        }
        return null
    }
}
