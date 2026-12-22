package io.github.ilyasturki.ordo.compose.ui

import androidx.compose.ui.Modifier
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.key.KeyEventType
import androidx.compose.ui.input.key.key
import androidx.compose.ui.input.key.onPreviewKeyEvent
import androidx.compose.ui.input.key.type

// A title field wraps and grows to this many lines, then scrolls.
const val TITLE_LINES = 5

private val lineBreak = Regex("\r\n?|\n")

fun String.oneLine() = replace(lineBreak, " ")

// A wrapping field types a line break on a hardware Enter, which a title never holds.
fun Modifier.onEnter(finish: () -> Unit) = onPreviewKeyEvent {
    if (it.key != Key.Enter && it.key != Key.NumPadEnter) return@onPreviewKeyEvent false
    if (it.type == KeyEventType.KeyDown) finish()
    true
}
