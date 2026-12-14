package io.github.ilyasturki.ordo.compose.model

private val stored = Regex("""^attachments/([0-9a-f]{32}\.(?:png|jpg|gif|webp))$""")

data class ImageRef(val name: String, val target: String) {
    // The name the server stores it under; null for a path only the machine that wrote it can open.
    val file: String? get() = stored.matchEntire(target)?.groupValues?.get(1)
}

// A long text cut around an offset: the lines being edited, and what lies before and after them; head + middle + tail is the text.
data class Slice(val head: String, val middle: String, val tail: String)

object Description {
    const val RUN_LINES = 100
    private val ref = Regex("""!\[([^\[\]\n]*)]\(([^()\n]+)\)""")

    private fun isImage(target: String): Boolean {
        val t = target.trim()
        return stored.matches(t) || t.startsWith("/")
    }

    fun refs(description: String): List<ImageRef> {
        if (!description.contains("![")) return emptyList()
        return ref.findAll(description)
            .map { ImageRef(it.groupValues[1].trim(), it.groupValues[2].trim()) }
            .filter { isImage(it.target) }
            .distinctBy { it.target }
            .toList()
    }

    fun images(description: String): Int = refs(description).size

    // As the TUI's search reads a description (attachments.Display): each reference turned into its label.
    fun display(description: String): String {
        if (!description.contains("![")) return description
        return ref.replace(description) { m ->
            if (isImage(m.groupValues[2])) "▣ " + m.groupValues[1].trim().ifEmpty { "image" } else m.value
        }
    }

    // Each stored image reference taken out: the list shows those as a count.
    fun withoutImages(description: String): String =
        if (!description.contains("![")) description else ref.replace(description) { m -> if (isImage(m.groupValues[2])) "" else m.value }

    private fun imageOnly(line: String): Boolean {
        val m = ref.findAll(line).toList()
        return m.size == 1 && m[0].value == line && isImage(m[0].groupValues[2])
    }

    fun join(text: String, images: List<String>): String {
        val body = text.replace("\r\n", "\n").trimEnd('\n')
        val parts = if (body.isBlank()) emptyList() else listOf(body)
        return (parts + images).joinToString("\n")
    }

    // Two versions of the details, the other device's first; a version the other already holds isn't repeated.
    fun keepBoth(theirs: String, mine: String): String = when {
        mine.isBlank() || theirs.contains(mine.trim()) -> theirs
        mine.contains(theirs.trim()) -> mine
        else -> theirs.trimEnd() + "\n\n" + mine.trimStart()
    }

    // The details field and the image lines under it, or the whole description when splitting would lose something.
    fun fields(description: String): Pair<String, List<String>> {
        val lines = description.split("\n")
        var cut = lines.size
        while (cut > 0) {
            val line = lines[cut - 1].trim()
            if (line.isEmpty()) {
                cut--
                continue
            }
            if (!imageOnly(line)) break
            cut--
        }
        val images = lines.drop(cut).map(String::trim).filter(String::isNotEmpty)
        val text = lines.take(cut).joinToString("\n").trimEnd('\n')
        if (join(text, images) != description.trimEnd('\n')) return description to emptyList()
        return text to images
    }

    // A text of more lines than two runs is cut to one run around the line holding at; a shorter one stays whole.
    fun slice(text: String, at: Int): Slice {
        var total = 1
        var line = 0
        for (i in text.indices) {
            if (text[i] != '\n') continue
            total++
            if (i < at) line++
        }
        if (total <= 2 * RUN_LINES) return Slice("", text, "")
        val first = (line - RUN_LINES / 2).coerceIn(0, total - RUN_LINES)
        val last = first + RUN_LINES
        var from = 0
        var to = text.length
        var seen = 0
        for (i in text.indices) {
            if (text[i] != '\n') continue
            seen++
            if (seen == first) from = i + 1
            if (seen == last) {
                to = i
                break
            }
        }
        return Slice(text.substring(0, from), text.substring(from, to), text.substring(to))
    }

    fun cuts(text: String): Boolean = text.count { it == '\n' } >= 2 * RUN_LINES
}
