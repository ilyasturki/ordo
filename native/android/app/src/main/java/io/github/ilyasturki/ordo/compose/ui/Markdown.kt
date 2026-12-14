package io.github.ilyasturki.ordo.compose.ui

import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.focusProperties
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.key.KeyEventType
import androidx.compose.ui.input.key.isCtrlPressed
import androidx.compose.ui.input.key.isShiftPressed
import androidx.compose.ui.input.key.key
import androidx.compose.ui.input.key.onPreviewKeyEvent
import androidx.compose.ui.input.key.type
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.LinkAnnotation
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextLayoutResult
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.OffsetMapping
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.text.input.TransformedText
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp
import io.github.ilyasturki.ordo.compose.model.Description
import io.github.ilyasturki.ordo.compose.model.MdDoc
import io.github.ilyasturki.ordo.compose.model.MdRendered
import io.github.ilyasturki.ordo.compose.model.Markdown

class MdStyles(
    val mark: SpanStyle,
    val heading: SpanStyle,
    val bold: SpanStyle,
    val italic: SpanStyle,
    val strike: SpanStyle,
    val code: SpanStyle,
    val link: SpanStyle,
    val quote: SpanStyle,
    val boxOpen: SpanStyle,
    val boxDone: SpanStyle,
    val done: SpanStyle,
)

// The field's styles change only a glyph's colour, weight and slant, so the text lays out as plain text does and the page's cursor tracking stays true.
@Composable
fun rememberEditorStyles(): MdStyles {
    val colors = MaterialTheme.colorScheme
    val marks = MaterialTheme.marks
    return remember(colors, marks) {
        val outline = colors.outline
        MdStyles(
            mark = SpanStyle(color = outline),
            heading = SpanStyle(color = colors.primary, fontWeight = FontWeight.SemiBold),
            bold = SpanStyle(fontWeight = FontWeight.Bold),
            italic = SpanStyle(fontStyle = FontStyle.Italic),
            strike = SpanStyle(textDecoration = TextDecoration.LineThrough),
            code = SpanStyle(fontFamily = FontFamily.Monospace, color = colors.tertiary, background = colors.surfaceContainerHigh),
            link = SpanStyle(color = marks.blue, textDecoration = TextDecoration.Underline),
            quote = SpanStyle(color = colors.onSurfaceVariant, fontStyle = FontStyle.Italic),
            boxOpen = SpanStyle(color = outline),
            boxDone = SpanStyle(color = marks.green),
            done = SpanStyle(color = colors.onSurfaceVariant),
        )
    }
}

@Composable
fun rememberPreviewStyles(): MdStyles {
    val colors = MaterialTheme.colorScheme
    val marks = MaterialTheme.marks
    return remember(colors, marks) {
        MdStyles(
            mark = SpanStyle(),
            heading = SpanStyle(color = colors.onSurface, fontWeight = FontWeight.SemiBold),
            bold = SpanStyle(color = colors.onSurface, fontWeight = FontWeight.Bold),
            italic = SpanStyle(fontStyle = FontStyle.Italic),
            strike = SpanStyle(textDecoration = TextDecoration.LineThrough),
            code = SpanStyle(fontFamily = FontFamily.Monospace, color = colors.tertiary),
            link = SpanStyle(color = marks.blue, textDecoration = TextDecoration.Underline),
            quote = SpanStyle(fontStyle = FontStyle.Italic),
            boxOpen = SpanStyle(),
            boxDone = SpanStyle(color = marks.green),
            done = SpanStyle(),
        )
    }
}

private fun AnnotatedString.Builder.style(s: SpanStyle, start: Int, end: Int) {
    if (end > start) addStyle(s, start, end)
}

private fun styleOf(kind: String, s: MdStyles): SpanStyle? = when (kind) {
    "bold" -> s.bold
    "italic" -> s.italic
    "strike" -> s.strike
    "code" -> s.code
    "link", "url", "image" -> s.link
    else -> null
}

private const val CHUNK_LINES = 40
private const val CHUNK_CACHE = 512

private fun isFence(text: String, from: Int, to: Int): Boolean {
    var i = from
    while (i < to && (text[i] == ' ' || text[i] == '\t')) i++
    return text.startsWith("```", i) && i + 3 <= to
}

// The text cut into runs of lines at places no fence spans, each tokenized once and remembered by its text, so a key re-reads one run, not the whole description.
private val chunks = object : LinkedHashMap<String, MdDoc>(64, 0.75f, true) {
    override fun removeEldestEntry(eldest: MutableMap.MutableEntry<String, MdDoc>) = size > CHUNK_CACHE
}

// Where each run of lines starts and ends, cut at places no fence spans.
private fun runs(text: String, chunkLines: Int): List<Pair<Int, Int>> {
    val out = ArrayList<Pair<Int, Int>>()
    var from = 0
    var start = 0
    var lines = 0
    var inFence = false
    while (true) {
        val nl = text.indexOf('\n', start)
        val end = if (nl < 0) text.length else nl
        if (isFence(text, start, end)) inFence = !inFence
        lines++
        if (nl < 0 || (lines >= chunkLines && !inFence)) {
            out.add(from to end)
            if (nl < 0) return out
            from = nl + 1
            lines = 0
        }
        start = nl + 1
    }
}

private fun tokenized(text: String, chunkLines: Int): List<Pair<Int, MdDoc>> =
    runs(text, chunkLines).map { (from, end) ->
        val chunk = text.substring(from, end)
        from to synchronized(chunks) { chunks.getOrPut(chunk) { Markdown.tokenize(chunk) } }
    }

private var lastHighlight: Triple<String, MdStyles, AnnotatedString>? = null

fun highlight(text: String, s: MdStyles): AnnotatedString {
    lastHighlight?.let { (t, st, out) -> if (st === s && t == text) return out }
    return build(text, s, CHUNK_LINES).also { lastHighlight = Triple(text, s, it) }
}

internal fun build(text: String, s: MdStyles, chunkLines: Int): AnnotatedString {
    return buildAnnotatedString {
        append(text)
        val boxes = ArrayList<Triple<Int, Int, Boolean>>()
        for ((base, doc) in tokenized(text, chunkLines)) for (l in doc.lines) {
            val start = base + l.start
            val end = base + l.end
            when (l.block) {
                "heading" -> style(s.heading, start, end)
                "quote" -> style(s.quote, start, end)
                "rule" -> style(s.mark, start, end)
                "fence" -> style(if (text.startsWith("```", start + indentOf(text, start, end))) s.mark else s.code, start, end)
                "list" -> if (l.task == "done") l.marks.getOrNull(1)?.let { style(s.done, base + it[1], end) }
            }
            for (sp in l.spans) {
                if (sp.kind == "checkbox") {
                    boxes.add(Triple(base + sp.start, base + sp.end, l.task == "done"))
                } else {
                    styleOf(sp.kind, s)?.let { style(it, base + sp.start, base + sp.end) }
                }
            }
            for (m in l.marks) style(s.mark, base + m[0], base + m[1])
            for (sp in l.spans) for (m in sp.marks) style(s.mark, base + m[0], base + m[1])
        }
        for ((a, b, done) in boxes) style(if (done) s.boxDone else s.boxOpen, a, b)
    }
}

private fun indentOf(text: String, start: Int, end: Int): Int {
    var n = 0
    while (start + n < end && text[start + n] == ' ') n++
    return n
}

// The text as typed, its markers dimmed and its words styled; the offsets are the field's own.
class MarkdownTransformation(private val styles: MdStyles) : VisualTransformation {
    private var lastText = ""
    private var last: AnnotatedString = AnnotatedString("")

    override fun filter(text: AnnotatedString): TransformedText {
        val raw = text.text
        if (raw != lastText) {
            last = highlight(raw, styles)
            lastText = raw
        }
        return TransformedText(last, OffsetMapping.Identity)
    }
}

@Composable
fun rememberMarkdownTransformation(): VisualTransformation {
    val styles = rememberEditorStyles()
    return remember(styles) { MarkdownTransformation(styles) }
}

private fun opens(href: String) = href.startsWith("http://", true) || href.startsWith("https://", true) || href.startsWith("mailto:", true)

private fun styled(r: MdRendered, s: MdStyles): AnnotatedString = buildAnnotatedString {
    append(r.text)
    for (sp in r.spans) {
        when (sp.kind) {
            "checkbox" -> style(if (r.text[sp.start] == '☑') s.boxDone else s.boxOpen, sp.start, sp.end)
            "heading" -> style(s.heading, sp.start, sp.end)
            "quote" -> style(s.quote, sp.start, sp.end)
            else -> styleOf(sp.kind, s)?.let { style(it, sp.start, sp.end) }
        }
        if (sp.end > sp.start && opens(sp.href)) addLink(LinkAnnotation.Url(sp.href), sp.start, sp.end)
    }
}

// A description as it reads: markers gone, words styled, and a web or mail link opening on a tap; null when nothing is left to show.
fun rendered(text: String, s: MdStyles): AnnotatedString? {
    val r = Markdown.render(text)
    if (r.text.isBlank()) return null
    return styled(r, s)
}

private val renderings = object : LinkedHashMap<String, MdRendered>(64, 0.75f, true) {
    override fun removeEldestEntry(eldest: MutableMap.MutableEntry<String, MdRendered>) = size > CHUNK_CACHE
}

// A run of lines as it reads, with where each of its lines ends in the raw text; null when the render dropped lines and a line can't be told.
class Reading(val text: AnnotatedString, val ends: IntArray?, val end: Int) {
    fun at(layout: TextLayoutResult?, tap: Offset): Int {
        val ends = ends ?: return end
        if (layout == null) return end
        val line = text.text.substring(0, layout.getOffsetForPosition(tap)).count { it == '\n' }
        return ends[line.coerceAtMost(ends.size - 1)]
    }
}

// The text in runs of lines, each rendered apart and remembered by its text: a long description reads in time linear in its length, not in its styled words squared.
fun readings(text: String, s: MdStyles): List<Reading> = runs(text, Description.RUN_LINES).map { (from, end) ->
    val raw = text.substring(from, end)
    val r = synchronized(renderings) { renderings.getOrPut(raw) { Markdown.render(raw) } }
    val shown = if (r.text.isBlank()) AnnotatedString(raw) else styled(r, s)
    val ends = ArrayList<Int>()
    for (i in raw.indices) if (raw[i] == '\n') ends.add(from + i)
    ends.add(end)
    Reading(shown, ends.toIntArray().takeIf { shown.text.count { it == '\n' } == ends.size - 1 }, end)
}

// A description as it reads, in runs of lines laid out apart; a tap, padding included, hands over the raw offset of the end of the line it fell on.
@Composable
fun DescriptionRead(text: String, modifier: Modifier = Modifier, pad: PaddingValues = PaddingValues(), onTap: (Int) -> Unit) {
    val styles = rememberPreviewStyles()
    val runs = remember(text, styles) { readings(text, styles) }
    val density = LocalDensity.current
    val shift = with(density) { Offset(pad.calculateLeftPadding(LayoutDirection.Ltr).toPx(), pad.calculateTopPadding().toPx()) }
    Column(modifier) {
        runs.forEachIndexed { i, run ->
            key(i) {
                var layout by remember { mutableStateOf<TextLayoutResult?>(null) }
                val top = if (i == 0) shift.y else 0f
                Text(
                    run.text,
                    Modifier
                        .fillMaxWidth()
                        .pointerInput(run) { detectTapGestures { onTap(run.at(layout, it - Offset(shift.x, top))) } }
                        .padding(
                            start = pad.calculateLeftPadding(LayoutDirection.Ltr),
                            top = if (i == 0) pad.calculateTopPadding() else 0.dp,
                            end = pad.calculateRightPadding(LayoutDirection.Ltr),
                            bottom = if (i == runs.size - 1) pad.calculateBottomPadding() else 0.dp,
                        ),
                    color = MaterialTheme.colorScheme.onSurface,
                    style = MaterialTheme.typography.bodyLarge,
                    onTextLayout = { layout = it },
                )
            }
        }
    }
}

// The list's view of a description: its first lines rendered.
fun preview(text: String, s: MdStyles, lines: Int = 2): AnnotatedString? {
    val all = rendered(text, s) ?: return null
    val out = buildAnnotatedString {
        var at = 0
        var n = 0
        for (row in all.text.split('\n')) {
            val end = at + row.length
            if (row.isNotBlank() && n < lines) {
                if (n > 0) append("\n")
                append(all.subSequence(at, end))
                n++
            }
            at = end + 1
        }
    }
    return out.takeIf { it.text.isNotEmpty() }
}

fun TextFieldValue.markdown(op: String, arg: String = ""): TextFieldValue? {
    val e = Markdown.edit(op, text, selection.min, selection.max, arg)
    return if (e.ok) copy(text = e.text, selection = TextRange(e.start, e.end), composition = null) else null
}

// A change the keyboard made, with the list gone on, the pair closed or the empty pair taken out; as it came when it is none of those.
fun markdownChange(old: TextFieldValue, new: TextFieldValue): TextFieldValue {
    if (!new.selection.collapsed) return new
    if (new.composition != null && !(new.text.length == old.text.length - (old.selection.max - old.selection.min) + 1 && new.text.getOrNull(new.selection.start - 1) == '\n')) return new
    val e = Markdown.typed(old.text, old.selection.min, old.selection.max, new.text, new.selection.start) ?: return new
    return new.copy(text = e.text, selection = TextRange(e.start, e.end))
}

// The shortcuts of a hardware keyboard, as a markdown editor has them.
fun Modifier.markdownKeys(value: () -> TextFieldValue, onValue: (TextFieldValue) -> Unit): Modifier = onPreviewKeyEvent { ev ->
    if (ev.type != KeyEventType.KeyDown) return@onPreviewKeyEvent false
    val op = when {
        ev.isCtrlPressed && ev.key == Key.B -> Markdown.BOLD
        ev.isCtrlPressed && ev.key == Key.I -> Markdown.ITALIC
        ev.isCtrlPressed && ev.key == Key.E -> Markdown.CODE
        ev.isCtrlPressed && ev.key == Key.K -> Markdown.LINK
        ev.key == Key.Tab && ev.isShiftPressed -> Markdown.OUTDENT
        ev.key == Key.Tab -> Markdown.INDENT
        (ev.key == Key.Enter || ev.key == Key.NumPadEnter) && !ev.isShiftPressed && !ev.isCtrlPressed -> Markdown.ENTER
        else -> return@onPreviewKeyEvent false
    }
    val next = value().markdown(op) ?: return@onPreviewKeyEvent false
    onValue(next)
    true
}

private class Tool(val label: String, val said: String, val op: String)

private val tools = listOf(
    Tool("B", "Bold", Markdown.BOLD),
    Tool("I", "Italic", Markdown.ITALIC),
    Tool("</>", "Code", Markdown.CODE),
    Tool("link", "Link", Markdown.LINK),
    Tool("☑", "Checkbox", Markdown.CHECKBOX),
    Tool("•", "Bullet", Markdown.BULLET),
    Tool("⇥", "Indent", Markdown.INDENT),
    Tool("⇤", "Outdent", Markdown.OUTDENT),
)

// The row above the keyboard; its buttons never take the focus, so the keyboard stays up.
@Composable
fun FormatBar(value: TextFieldValue, onValue: (TextFieldValue) -> Unit, modifier: Modifier = Modifier) {
    Surface(modifier.fillMaxWidth(), color = MaterialTheme.colorScheme.surfaceContainer) {
        Box {
            HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
            Row(Modifier.fillMaxWidth().padding(horizontal = 6.dp), verticalAlignment = Alignment.CenterVertically) {
                for (t in tools) {
                    Box(
                        Modifier
                            .weight(1f)
                            .height(48.dp)
                            .focusProperties { canFocus = false }
                            .semantics { contentDescription = t.said }
                            .clickable(role = Role.Button) { value.markdown(t.op)?.let(onValue) },
                        contentAlignment = Alignment.Center,
                    ) {
                        Text(
                            t.label,
                            style = MaterialTheme.typography.labelLarge,
                            fontWeight = if (t.op == Markdown.BOLD) FontWeight.ExtraBold else null,
                            fontStyle = if (t.op == Markdown.ITALIC) FontStyle.Italic else null,
                            fontFamily = if (t.op == Markdown.CODE) FontFamily.Monospace else null,
                        )
                    }
                }
            }
        }
    }
}

// What a row shows of a description: its first lines rendered, and its checkboxes counted.
class Described(val preview: AnnotatedString?, val done: Int, val total: Int)

@Composable
fun rememberDescribed(description: String): Described {
    val styles = rememberPreviewStyles()
    return remember(description, styles) {
        val text = Description.withoutImages(description)
        val counts = Markdown.counts(text)
        Described(preview(text, styles), counts.done, counts.total)
    }
}
