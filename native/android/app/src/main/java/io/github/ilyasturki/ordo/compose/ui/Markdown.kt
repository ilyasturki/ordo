package io.github.ilyasturki.ordo.compose.ui

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.focusProperties
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.key.KeyEventType
import androidx.compose.ui.input.key.isCtrlPressed
import androidx.compose.ui.input.key.isShiftPressed
import androidx.compose.ui.input.key.key
import androidx.compose.ui.input.key.onPreviewKeyEvent
import androidx.compose.ui.input.key.type
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.SpanStyle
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
import androidx.compose.ui.unit.dp
import io.github.ilyasturki.ordo.compose.model.Description
import io.github.ilyasturki.ordo.compose.model.MdLine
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

fun highlight(text: String, s: MdStyles): AnnotatedString {
    val doc = Markdown.tokenize(text)
    return buildAnnotatedString {
        append(text)
        val boxes = ArrayList<Triple<Int, Int, Boolean>>()
        for (l in doc.lines) {
            when (l.block) {
                "heading" -> style(s.heading, l.start, l.end)
                "quote" -> style(s.quote, l.start, l.end)
                "rule" -> style(s.mark, l.start, l.end)
                "fence" -> style(if (text.startsWith("```", l.start + indent(text, l))) s.mark else s.code, l.start, l.end)
                "list" -> if (l.task == "done") l.marks.getOrNull(1)?.let { style(s.done, it[1], l.end) }
            }
            for (sp in l.spans) {
                if (sp.kind == "checkbox") {
                    boxes.add(Triple(sp.start, sp.end, l.task == "done"))
                } else {
                    styleOf(sp.kind, s)?.let { style(it, sp.start, sp.end) }
                }
            }
            for (m in l.marks) style(s.mark, m[0], m[1])
            for (sp in l.spans) for (m in sp.marks) style(s.mark, m[0], m[1])
        }
        for ((a, b, done) in boxes) style(if (done) s.boxDone else s.boxOpen, a, b)
    }
}

private fun indent(text: String, l: MdLine): Int {
    var n = 0
    while (l.start + n < l.end && text[l.start + n] == ' ') n++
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

// A description as the list shows it: markers gone, its first lines styled; null when nothing is left to show.
fun preview(text: String, s: MdStyles, lines: Int = 2): AnnotatedString? {
    val r = Markdown.render(text)
    if (r.text.isBlank()) return null
    val all = buildAnnotatedString {
        append(r.text)
        for (sp in r.spans) {
            when (sp.kind) {
                "checkbox" -> style(if (r.text[sp.start] == '☑') s.boxDone else s.boxOpen, sp.start, sp.end)
                "heading" -> style(s.heading, sp.start, sp.end)
                "quote" -> style(s.quote, sp.start, sp.end)
                else -> styleOf(sp.kind, s)?.let { style(it, sp.start, sp.end) }
            }
        }
    }
    val out = buildAnnotatedString {
        var at = 0
        var n = 0
        for (row in r.text.split('\n')) {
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
