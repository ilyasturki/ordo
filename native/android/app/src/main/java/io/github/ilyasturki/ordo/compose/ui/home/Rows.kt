package io.github.ilyasturki.ordo.compose.ui.home

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.text.InlineTextContent
import androidx.compose.foundation.text.appendInlineContent
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.Placeholder
import androidx.compose.ui.text.PlaceholderVerticalAlign
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.em
import io.github.ilyasturki.ordo.compose.model.Header
import io.github.ilyasturki.ordo.compose.model.Hidden
import io.github.ilyasturki.ordo.compose.model.Row
import io.github.ilyasturki.ordo.compose.model.Section
import io.github.ilyasturki.ordo.compose.model.Status
import io.github.ilyasturki.ordo.compose.ui.Icons
import io.github.ilyasturki.ordo.compose.ui.marks
import io.github.ilyasturki.ordo.compose.ui.rememberDescribed

// The chevron is a target of its own: a tap or a long press anywhere else on the header is the header's, and a drag never starts from either.
@Composable
fun CategoryHeader(header: Header, titled: Boolean, first: Boolean, afterRun: Boolean, onLongClick: () -> Unit, onFold: (() -> Unit)?, onClick: () -> Unit) {
    if (header.category.loose && !titled) {
        // Wide after a note, or the run would read as that note's own rows.
        Spacer(Modifier.fillMaxWidth().height(if (first) 16.dp else 40.dp))
        return
    }
    val muted = MaterialTheme.colorScheme.onSurfaceVariant
    // Outside the click target: a tap in the gap under a run is not a tap on this note.
    val gap = if (afterRun && !titled) 40.dp else 0.dp
    Row(
        Modifier
            .fillMaxWidth()
            .padding(top = gap)
            .then(if (header.category.loose) Modifier else Modifier.combinedClickable(onClick = onClick, onLongClick = onLongClick))
            .padding(start = 20.dp, end = 4.dp, top = if (gap == 0.dp) 4.dp else 0.dp)
            .defaultMinSize(minHeight = 48.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Text(
            buildAnnotatedString {
                append(header.category.name)
                if (header.category.pinned) pinMark()
            },
            inlineContent = pinContent(muted),
            style = MaterialTheme.typography.titleSmall,
            color = MaterialTheme.colorScheme.primary,
            modifier = Modifier.weight(1f).padding(vertical = 8.dp),
        )
        if (header.folded) {
            Spacer(Modifier.width(8.dp))
            FoldedMarks(header)
        }
        if (onFold != null) {
            FoldButton(header.folded, header.category.name, onFold)
        } else {
            Spacer(Modifier.width(12.dp))
        }
    }
}

fun AnnotatedString.Builder.pinMark() {
    append(" ")
    appendInlineContent(PIN, "pinned")
}

private const val PIN = "pin"

@Composable
fun pinContent(tint: Color): Map<String, InlineTextContent> = mapOf(
    PIN to InlineTextContent(Placeholder(1.em, 1.em, PlaceholderVerticalAlign.TextCenter)) {
        Icon(Icons.Pin, "Pinned", tint = tint, modifier = Modifier.fillMaxSize())
    },
)

@Composable
private fun FoldedMarks(header: Header) {
    if (header.status != "") {
        MarkChip(if (header.total > 0) "${header.done}/${header.total}" else "", icon = Icons.status(header.status))
    }
}

@Composable
private fun FoldButton(folded: Boolean, name: String, onClick: () -> Unit) {
    IconButton(onClick = onClick) {
        Icon(
            if (folded) Icons.ExpandMore else Icons.ExpandLess,
            if (folded) "Unfold $name" else "Fold $name",
            tint = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}

@Composable
fun StatusIcon(status: String, onClick: () -> Unit, modifier: Modifier = Modifier) {
    val active = status == Status.IN_PROGRESS || status == Status.COMPLETED
    IconButton(onClick = onClick, modifier = modifier) {
        Icon(
            Icons.status(status),
            contentDescription = "${Status.label(status)}, change status",
            tint = if (active) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
fun TaskRow(row: Row, onCycle: () -> Unit, onOpen: () -> Unit, modifier: Modifier = Modifier, onFold: (() -> Unit)? = null, from: Int = 0) {
    val t = row.task
    if (t.separator) {
        SeparatorRow(t.title, t.tagColor, onOpen, modifier)
        return
    }
    if (t.note) {
        NoteRow(row, onOpen, modifier.rails(row, from), onFold)
        return
    }
    val colors = MaterialTheme.colorScheme
    val done = t.finished
    Row(
        modifier
            .rails(row, from)
            .fillMaxWidth()
            .alpha(if (row.muted) 0.5f else 1f)
            .clickable(onClick = onOpen)
            .padding(start = 4.dp + LEVEL * row.depth, end = 12.dp)
            .defaultMinSize(minHeight = 48.dp),
        verticalAlignment = Alignment.Top,
    ) {
        StatusIcon(t.status, onCycle)
        Column(
            Modifier
                .weight(1f)
                .padding(top = 12.dp, bottom = 12.dp, end = 4.dp),
        ) {
            var wrapped by remember(t.title) { mutableStateOf(false) }
            Text(
                t.title,
                style = MaterialTheme.typography.bodyLarge,
                color = if (done) colors.onSurfaceVariant else colors.onSurface,
                textDecoration = if (done) TextDecoration.LineThrough else null,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
                onTextLayout = { wrapped = it.lineCount > 1 },
            )
            val described = rememberDescribed(t.description)
            if (described.preview != null) {
                Text(
                    described.preview,
                    style = MaterialTheme.typography.bodyMedium,
                    color = colors.onSurfaceVariant,
                    maxLines = if (wrapped) 1 else 2,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            val pri = t.priority.takeIf { it != "" }
            if (pri != null || row.images > 0 || described.total > 0) {
                FlowRow(
                    Modifier.padding(top = 6.dp),
                    horizontalArrangement = Arrangement.spacedBy(6.dp),
                    verticalArrangement = Arrangement.spacedBy(6.dp),
                ) {
                    if (pri != null) PriorityChip(pri, done)
                    if (described.total > 0) MarkChip("${described.done}/${described.total}", icon = Icons.Checklist)
                    if (row.images > 0) MarkChip(row.images.toString(), icon = Icons.Image)
                }
            }
        }
        if (t.tagColor != "") {
            Box(Modifier.height(48.dp), contentAlignment = Alignment.Center) { TagDot(t.tagColor, Modifier.alpha(if (done) 0.5f else 1f)) }
        }
        RowFold(row, "subtasks of ${t.title}", onFold)
    }
}

// A level's step: an open parent's line runs down its icon's middle, so its children's icons start there.
val LEVEL = 24.dp

// A folded parent counts the tasks it hides, beside its chevron; an open one shows its line instead.
@Composable
private fun RowFold(row: Row, name: String, onFold: (() -> Unit)?) {
    if (row.folded && row.childTotal > 0) {
        Box(Modifier.height(48.dp).padding(start = 8.dp), contentAlignment = Alignment.Center) {
            MarkChip("${row.childDone}/${row.childTotal}")
        }
    }
    if (onFold != null && row.parent) FoldButton(row.folded, name, onFold)
}

// The lines of the rows it sits under, from level `from` down: each ancestor's runs on past it until that one's last child, where it stops at the icon's middle.
@Composable
private fun Modifier.rails(row: Row, from: Int): Modifier {
    if (row.depth <= from && !row.open) return this
    val color = MaterialTheme.colorScheme.outlineVariant
    return drawBehind {
        val width = 1.dp.toPx()
        val x = { level: Int -> (4.dp + LEVEL * level + 24.dp).toPx() }
        val line = { level: Int, top: Float, bottom: Float -> drawLine(color, Offset(x(level), top), Offset(x(level), bottom), width) }
        for (level in from until row.depth) {
            when {
                row.rails.getOrElse(level) { false } -> line(level, 0f, size.height)
                level == row.depth - 1 -> line(level, 0f, 24.dp.toPx())
            }
        }
        if (row.open) line(row.depth, 38.dp.toPx(), size.height)
    }
}

@Composable
fun TagDot(color: String, modifier: Modifier = Modifier) {
    Box(
        modifier
            .size(10.dp)
            .background(MaterialTheme.marks.tag(color).takeIf { it != Color.Unspecified } ?: MaterialTheme.colorScheme.outline, CircleShape),
    )
}

@Composable
private fun SeparatorRow(label: String, tag: String, onOpen: () -> Unit, modifier: Modifier) {
    Row(
        modifier
            .fillMaxWidth()
            .clickable(onClick = onOpen)
            .then(if (label == "") Modifier.semantics { contentDescription = "Separator" } else Modifier)
            .padding(start = 20.dp, end = 16.dp)
            .height(48.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        if (label != "") {
            SeparatorRule(Modifier.width(20.dp))
            Spacer(Modifier.width(10.dp))
            Text(
                label,
                style = MaterialTheme.typography.titleSmall,
                fontWeight = FontWeight.Bold,
                color = MaterialTheme.colorScheme.onSurface,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Spacer(Modifier.width(10.dp))
        }
        SeparatorRule(Modifier.weight(1f))
        if (tag != "") TagDot(tag, Modifier.padding(start = 12.dp))
    }
}

// The dash sits where a task's status icon does and the text where its title starts.
@Composable
private fun NoteRow(row: Row, onOpen: () -> Unit, modifier: Modifier, onFold: (() -> Unit)?) {
    val t = row.task
    val color = MaterialTheme.colorScheme.onSurfaceVariant
    // A note holding rows reads as their heading.
    val heading = row.parent
    val ink = if (heading) MaterialTheme.colorScheme.onSurface else color
    Row(
        modifier
            .fillMaxWidth()
            .clickable(onClick = onOpen)
            .padding(start = 4.dp + LEVEL * row.depth, end = 12.dp)
            .defaultMinSize(minHeight = 48.dp),
        verticalAlignment = Alignment.Top,
    ) {
        Box(Modifier.size(48.dp), contentAlignment = Alignment.Center) {
            Box(Modifier.size(width = 10.dp, height = 2.dp).background(ink, CircleShape))
        }
        Column(
            Modifier
                .weight(1f)
                .padding(top = 14.dp, bottom = 14.dp, end = 4.dp),
        ) {
            Text(
                t.title,
                style = if (heading) MaterialTheme.typography.titleSmall else MaterialTheme.typography.bodyMedium,
                color = ink,
            )
            val described = rememberDescribed(t.description)
            if (described.preview != null) {
                Text(
                    described.preview,
                    style = MaterialTheme.typography.bodySmall,
                    color = color,
                    maxLines = 2,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            if (described.total > 0 || row.images > 0) {
                Row(Modifier.padding(top = 6.dp), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    if (described.total > 0) MarkChip("${described.done}/${described.total}", icon = Icons.Checklist)
                    if (row.images > 0) MarkChip(row.images.toString(), icon = Icons.Image)
                }
            }
        }
        if (t.tagColor != "") {
            Box(Modifier.height(48.dp), contentAlignment = Alignment.Center) { TagDot(t.tagColor) }
        }
        RowFold(row, "rows under ${t.title}", onFold)
    }
}

@Composable
internal fun SeparatorRule(modifier: Modifier, color: Color = MaterialTheme.colorScheme.onSurface) {
    Box(modifier.height(3.dp).background(color, CircleShape))
}

// The separator itself, with what the filter hides of its section beside its label; a tap shows those rows.
@Composable
fun SectionLine(line: Section, onClick: () -> Unit, modifier: Modifier = Modifier) {
    val label = line.row.task.title
    val count = if (line.revealed) "hide ${line.count}" else "${line.count} hidden"
    Row(
        modifier
            .fillMaxWidth()
            .clickable(onClick = onClick)
            .padding(start = 20.dp, end = 16.dp)
            .height(48.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        SeparatorRule(Modifier.width(20.dp))
        Spacer(Modifier.width(10.dp))
        Text(
            buildAnnotatedString {
                if (label != "") {
                    withStyle(SpanStyle(fontWeight = FontWeight.Bold)) { append(label) }
                    append(" · ")
                }
                withStyle(SpanStyle(color = MaterialTheme.colorScheme.onSurfaceVariant)) { append(count) }
            },
            style = MaterialTheme.typography.titleSmall,
            color = MaterialTheme.colorScheme.onSurface,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
        )
        Spacer(Modifier.width(10.dp))
        SeparatorRule(Modifier.weight(1f))
        if (line.row.task.tagColor != "") TagDot(line.row.task.tagColor, Modifier.padding(start = 12.dp))
    }
}

@Composable
fun NoTasksLine() {
    Text(
        "No tasks",
        style = MaterialTheme.typography.bodyMedium,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
        modifier = Modifier.padding(start = 52.dp, end = 16.dp, top = 4.dp, bottom = 12.dp),
    )
}

@Composable
fun HiddenLine(line: Hidden, onClick: () -> Unit) {
    Text(
        if (line.peeking) "Hide the ${line.count} filtered out" else "${line.count} hidden by the filter",
        style = MaterialTheme.typography.labelLarge,
        color = MaterialTheme.colorScheme.primary,
        modifier = Modifier
            .fillMaxWidth()
            .clickable(onClick = onClick)
            .padding(start = 56.dp, end = 16.dp, top = 12.dp, bottom = 12.dp),
    )
}
