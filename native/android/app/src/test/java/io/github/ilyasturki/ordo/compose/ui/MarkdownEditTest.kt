package io.github.ilyasturki.ordo.compose.ui

import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.text.style.TextDecoration
import io.github.ilyasturki.ordo.compose.model.Markdown
import io.github.ilyasturki.ordo.compose.sync.PipeCore
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Before
import org.junit.Test

class MarkdownEditTest {
    private val core = PipeCore()

    @Before
    fun use() = Markdown.use(core)

    @After
    fun close() = core.close()

    private fun at(text: String, cursor: Int = text.length) = TextFieldValue(text, TextRange(cursor))

    // What the keyboard hands over: the old value with one thing typed at its selection.
    private fun type(old: TextFieldValue, typed: String): TextFieldValue {
        val text = old.text.replaceRange(old.selection.min, old.selection.max, typed)
        return markdownChange(old, at(text, old.selection.min + typed.length))
    }

    @Test
    fun enterContinuesAListAndEndsItOnAnEmptyItem() {
        val two = type(at("- one"), "\n")
        assertEquals("- one\n- ", two.text)
        assertEquals(TextRange(8), two.selection)
        val ended = type(two, "\n")
        assertEquals("- one\n", ended.text)
    }

    @Test
    fun enterEndsAnEmptyItemWhateverTheKeyboardIsComposing() {
        for ((item, empty) in listOf("- one\n- " to "- one\n", "1. one\n2. " to "1. one\n", "- [ ] one\n- [ ] " to "- [ ] one\n", "> one\n> " to "> one\n")) {
            val old = at(item)
            val composing = TextFieldValue(item + "\n", TextRange(item.length + 1), TextRange(item.length - 1, item.length + 1))
            assertEquals(empty, markdownChange(old, composing).text)
        }
    }

    @Test
    fun aComposedWordIsLeftToTheKeyboard() {
        val composing = TextFieldValue("- ab", TextRange(4), TextRange(2, 4))
        assertEquals("- ab", markdownChange(at("- a"), composing).text)
    }

    @Test
    fun enterContinuesACheckboxAndANumberedItem() {
        assertEquals("- [x] done\n- [ ] ", type(at("- [x] done"), "\n").text)
        assertEquals("1. a\n2. ", type(at("1. a"), "\n").text)
    }

    @Test
    fun enterOnPlainTextIsLeftAlone() {
        assertEquals("plain\n", type(at("plain"), "\n").text)
    }

    @Test
    fun typingAnOpenerClosesItAndTheCloserIsSteppedOver() {
        val open = type(at("see "), "(")
        assertEquals("see ()", open.text)
        assertEquals(TextRange(5), open.selection)
        val closed = type(open, ")")
        assertEquals("see ()", closed.text)
        assertEquals(TextRange(6), closed.selection)
    }

    @Test
    fun typingOverASelectionWrapsIt() {
        val old = TextFieldValue("a word here", TextRange(2, 6))
        val wrapped = type(old, "`")
        assertEquals("a `word` here", wrapped.text)
    }

    @Test
    fun backspaceInAnEmptyPairTakesBothOut() {
        val pair = at("x()", 2)
        val next = markdownChange(pair, at("x)", 1))
        assertEquals("x", next.text)
    }

    @Test
    fun anOrdinaryLetterIsLeftAlone() {
        assertEquals("abc", type(at("ab"), "c").text)
    }

    @Test
    fun theBarsOpsWrapToggleAndIndent() {
        assertEquals("a **word** b", TextFieldValue("a word b", TextRange(2, 6)).markdown(Markdown.BOLD)!!.text)
        assertEquals("- [ ] item", at("item").markdown(Markdown.CHECKBOX)!!.text)
        assertEquals("- [x] item", at("- [ ] item").markdown(Markdown.CHECKBOX)!!.text)
        assertEquals("- item", at("item").markdown(Markdown.BULLET)!!.text)
        assertEquals("  - item", at("- item").markdown(Markdown.INDENT)!!.text)
        assertNull(at("plain").markdown(Markdown.INDENT))
    }

    @Test
    fun theListPreviewDropsTheMarkersAndKeepsTheStyles() {
        val styles = MdStyles(
            mark = SpanStyle(), heading = SpanStyle(fontWeight = FontWeight.SemiBold), bold = SpanStyle(fontWeight = FontWeight.Bold),
            italic = SpanStyle(), strike = SpanStyle(), code = SpanStyle(), link = SpanStyle(), quote = SpanStyle(), boxOpen = SpanStyle(),
            boxDone = SpanStyle(color = Color.Green), done = SpanStyle(),
        )
        val p = preview("# Dashboard v1\n\nTop **status** and `focus` here\nthird line", styles)!!
        assertEquals("Dashboard v1\nTop status and focus here", p.text)
        assertEquals(FontWeight.SemiBold, p.spanStyles.first { it.start == 0 }.item.fontWeight)
        assertEquals(FontWeight.Bold, p.spanStyles.first { it.item.fontWeight == FontWeight.Bold }.item.fontWeight)
        assertEquals("☑ wire it", preview("- [x] wire it", styles)!!.text.replace("• ", ""))
        assertNull(preview("", styles))
    }

    @Test
    fun theEditorHighlightKeepsTheTextAndDimsTheMarkers() {
        val dim = SpanStyle(color = Color.Gray)
        val styles = MdStyles(
            mark = dim, heading = SpanStyle(), bold = SpanStyle(fontWeight = FontWeight.Bold), italic = SpanStyle(), strike = SpanStyle(), code = SpanStyle(),
            link = SpanStyle(), quote = SpanStyle(), boxOpen = SpanStyle(), boxDone = SpanStyle(), done = SpanStyle(),
        )
        val text = "a **b** 😀 `c`"
        val h = highlight(text, styles)
        assertEquals(text, h.text)
        val marks = h.spanStyles.filter { it.item == dim }.map { it.start to it.end }
        assertEquals(listOf(2 to 4, 5 to 7, 11 to 12, 13 to 14), marks.sortedBy { it.first })
    }

    @Test
    fun strikethroughIsDrawnStruckThroughInTheEditorAndThePreview() {
        val strike = SpanStyle(textDecoration = TextDecoration.LineThrough)
        val dim = SpanStyle(color = Color.Gray)
        val styles = MdStyles(
            mark = dim, heading = SpanStyle(), bold = SpanStyle(), italic = SpanStyle(), strike = strike, code = SpanStyle(),
            link = SpanStyle(), quote = SpanStyle(), boxOpen = SpanStyle(), boxDone = SpanStyle(), done = SpanStyle(),
        )
        val h = highlight("a ~~b~~ c", styles)
        assertEquals(listOf(2 to 7), h.spanStyles.filter { it.item == strike }.map { it.start to it.end })
        assertEquals(listOf(2 to 4, 5 to 7), h.spanStyles.filter { it.item == dim }.map { it.start to it.end }.sortedBy { it.first })
        val p = preview("a ~~b~~ c", styles)!!
        assertEquals("a b c", p.text)
        assertEquals(listOf(2 to 3), p.spanStyles.filter { it.item == strike }.map { it.start to it.end })
    }

    @Test
    fun highlightingInRunsOfLinesStylesTheSameAsAllAtOnce() {
        val repo = java.io.File(System.getProperty("ordo.repo") ?: error("run through gradle: ordo.repo is unset"))
        val cases = kotlinx.serialization.json.Json.parseToJsonElement(java.io.File(repo, "testdata/markdown/tokenize.json").readText())
            .let { it as kotlinx.serialization.json.JsonArray }
            .map { (it as kotlinx.serialization.json.JsonObject)["text"].toString().let { t -> kotlinx.serialization.json.Json.decodeFromString<String>(t) } }
        val long = (1..60).joinToString("\n") { if (it % 17 == 0) "```" else if (it % 5 == 0) "- [x] **b$it** ~~s~~ and `c`" else "Line $it with a [link](https://e.com) and _it_" }
        var n = 0
        fun style() = SpanStyle(color = Color(0xFF000000 + n++))
        val styles = MdStyles(style(), style(), style(), style(), style(), style(), style(), style(), style(), style(), style())
        for (text in cases + long + "```\na\n\nb\n```\nc" + "") {
            val whole = build(text, styles, Int.MAX_VALUE)
            for (lines in listOf(1, 2, 3, 7)) {
                val runs = build(text, styles, lines)
                assertEquals(text, whole.text, runs.text)
                assertEquals(text, whole.spanStyles.sortedBy { it.start * 100000 + it.end }.map { Triple(it.start, it.end, it.item) }, runs.spanStyles.sortedBy { it.start * 100000 + it.end }.map { Triple(it.start, it.end, it.item) })
            }
        }
    }
}
