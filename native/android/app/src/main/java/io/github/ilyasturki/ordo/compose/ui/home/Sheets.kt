package io.github.ilyasturki.ordo.compose.ui.home

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.FilterChip
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.ListItem
import androidx.compose.material3.ListItemDefaults
import androidx.compose.material3.LocalContentColor
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TextField
import androidx.compose.material3.TextFieldDefaults
import androidx.compose.material3.Switch
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.PopupProperties
import io.github.ilyasturki.ordo.compose.model.Answer
import io.github.ilyasturki.ordo.compose.model.Category
import io.github.ilyasturki.ordo.compose.model.Clash
import io.github.ilyasturki.ordo.compose.model.Filter
import io.github.ilyasturki.ordo.compose.model.Ops
import io.github.ilyasturki.ordo.compose.model.Priority
import io.github.ilyasturki.ordo.compose.model.Project
import io.github.ilyasturki.ordo.compose.model.Status
import io.github.ilyasturki.ordo.compose.model.Tags
import io.github.ilyasturki.ordo.compose.model.Task
import io.github.ilyasturki.ordo.compose.sync.Entry
import io.github.ilyasturki.ordo.compose.sync.SyncState
import io.github.ilyasturki.ordo.compose.sync.Trouble
import io.github.ilyasturki.ordo.compose.ui.FormatBar
import io.github.ilyasturki.ordo.compose.ui.Icons
import io.github.ilyasturki.ordo.compose.ui.LocalAppScope
import io.github.ilyasturki.ordo.compose.ui.LocalEngine
import io.github.ilyasturki.ordo.compose.ui.TITLE_LINES
import io.github.ilyasturki.ordo.compose.ui.markdownChange
import io.github.ilyasturki.ordo.compose.ui.markdownKeys
import io.github.ilyasturki.ordo.compose.ui.marks
import io.github.ilyasturki.ordo.compose.ui.onEnter
import io.github.ilyasturki.ordo.compose.ui.oneLine
import io.github.ilyasturki.ordo.compose.ui.rememberFeedback
import io.github.ilyasturki.ordo.compose.ui.rememberMarkdownTransformation
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

private val space = Regex("\\s+")

@Composable
fun plainFieldColors() = TextFieldDefaults.colors(
    focusedContainerColor = Color.Transparent,
    unfocusedContainerColor = Color.Transparent,
    disabledContainerColor = Color.Transparent,
    focusedIndicatorColor = Color.Transparent,
    unfocusedIndicatorColor = Color.Transparent,
)

// A sheet around one name, docked to the keyboard. onDone's quiet is false for a save the user didn't ask for by name (a dismissal, another action), which then offers its Undo.
// A dismissal saves a changed name; an emptied one keeps the old, and a new row left empty adds nothing.
@Composable
fun NameSheet(
    initial: String,
    placeholder: String,
    action: String,
    onDismiss: () -> Unit,
    onDone: suspend (name: String, quiet: Boolean) -> Boolean,
    blankAllowed: Boolean = false,
    heading: String = "",
    extra: @Composable ColumnScope.(leave: (then: () -> Unit) -> Unit) -> Unit = {},
) {
    val appScope = LocalAppScope.current
    val focus = remember { FocusRequester() }
    var text by rememberSaveable(stateSaver = TextFieldValue.Saver) { mutableStateOf(TextFieldValue(initial, TextRange(0, initial.length))) }
    suspend fun saveOnLeave(): Boolean {
        val name = text.text.trim()
        if (name == initial.trim() || (name.isEmpty() && (!blankAllowed || initial.isBlank()))) return true
        return onDone(name, false)
    }
    val leave: (() -> Unit) -> Unit = { then -> appScope.launch(Dispatchers.Main) { if (saveOnLeave()) then() } }
    KeyboardSheet(onLeave = ::saveOnLeave, onGone = onDismiss) { finish ->
        val done = { finish { (blankAllowed || text.text.isNotBlank()) && onDone(text.text.trim(), true) } }
        Column(Modifier.padding(top = 12.dp, bottom = 8.dp)) {
            if (heading != "") Text(heading, style = MaterialTheme.typography.titleSmall, modifier = Modifier.padding(horizontal = 16.dp))
            Row(verticalAlignment = Alignment.Bottom) {
                TextField(
                    text,
                    { text = it.copy(text = it.text.oneLine()) },
                    modifier = Modifier.weight(1f).focusRequester(focus).onEnter { done() },
                    placeholder = { Text(placeholder) },
                    maxLines = TITLE_LINES,
                    textStyle = MaterialTheme.typography.titleMedium,
                    colors = plainFieldColors(),
                    keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences, imeAction = ImeAction.Done),
                    keyboardActions = KeyboardActions(onDone = { done() }),
                )
                TextButton(onClick = done, enabled = blankAllowed || text.text.isNotBlank(), modifier = Modifier.padding(end = 8.dp, bottom = 8.dp)) { Text(action) }
            }
            extra(leave)
        }
    }
    LaunchedEffect(Unit) { focus.requestFocus() }
}

@Composable
fun SheetAction(icon: ImageVector, label: String, danger: Boolean = false, onClick: () -> Unit) {
    val colors = MaterialTheme.colorScheme
    ListItem(
        headlineContent = { Text(label) },
        modifier = Modifier.clickable(onClick = onClick, role = Role.Button),
        leadingContent = { Icon(icon, null) },
        colors = ListItemDefaults.colors(
            containerColor = Color.Transparent,
            headlineColor = if (danger) colors.error else colors.onSurface,
            leadingIconColor = if (danger) colors.error else colors.onSurfaceVariant,
        ),
    )
}

@Composable
fun ConfirmDialog(title: String, text: String, action: String, onDismiss: () -> Unit, onConfirm: () -> Unit) {
    val feedback = rememberFeedback()
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(title) },
        text = { Text(text) },
        confirmButton = {
            TextButton(onClick = {
                feedback.commit()
                onDismiss()
                onConfirm()
            }) { Text(action, color = MaterialTheme.colorScheme.error) }
        },
        dismissButton = { TextButton(onClick = onDismiss) { Text("Cancel") } },
    )
}

enum class ClashPick { SHIFT_UP, SHIFT_DOWN, UP, DOWN, MINE, OTHER }

// The TUI's chooser for a taken category name (internal/app/category_clash.go), merge aside.
@Composable
fun ClashDialog(takenName: String, clash: Clash, onPick: (ClashPick?) -> Unit) {
    AlertDialog(
        onDismissRequest = { onPick(null) },
        title = { Text("“$takenName” is taken") },
        text = { Text("Another top-level note has that name.") },
        confirmButton = {
            Column(horizontalAlignment = Alignment.End) {
                if (clash.shiftUp.isNotEmpty()) TextButton(onClick = { onPick(ClashPick.SHIFT_UP) }) { Text("Shift up: ${clash.shiftUpLabel}") }
                if (clash.shiftDown.isNotEmpty()) TextButton(onClick = { onPick(ClashPick.SHIFT_DOWN) }) { Text("Shift down: ${clash.shiftDownLabel}") }
                clash.up?.let { TextButton(onClick = { onPick(ClashPick.UP) }) { Text("Up to “$it”") } }
                clash.down?.let { TextButton(onClick = { onPick(ClashPick.DOWN) }) { Text("Down to “$it”") } }
                TextButton(onClick = { onPick(ClashPick.MINE) }) { Text("Name it “${clash.mine}”") }
                if (clash.shiftUp.isEmpty() && clash.shiftDown.isEmpty()) {
                    TextButton(onClick = { onPick(ClashPick.OTHER) }) { Text("Rename the other to “${clash.other}”") }
                }
                TextButton(onClick = { onPick(null) }) { Text("Cancel") }
            }
        },
    )
}

// What deleting a category takes with it, in the TUI's words (internal/app/view_confirm.go).
fun deletedWith(cat: Category): String {
    val tasks = cat.tasks.count { !it.line }
    return if (tasks == 1) "Its 1 task go too." else "Its $tasks tasks go too."
}

// Picks one value from a short list, anchored to what opened it.
@Composable
fun <T> Picker(
    expanded: Boolean,
    onDismiss: () -> Unit,
    options: List<T>,
    label: (T) -> String,
    onPick: (T) -> Unit,
    leading: (@Composable (T) -> Unit)? = null,
    properties: PopupProperties = PopupProperties(focusable = true),
) {
    DropdownMenu(expanded = expanded, onDismissRequest = onDismiss, properties = properties) {
        for (o in options) {
            DropdownMenuItem(
                text = { Text(label(o)) },
                leadingIcon = leading?.let { { it(o) } },
                onClick = {
                    onDismiss()
                    onPick(o)
                },
            )
        }
    }
}

// Save keeps the sheet open for the next task; a dismissal saves what is typed, with its Undo, and a refused save keeps the sheet up once.
@Composable
fun AddSheet(entry: Entry, filter: Filter, initialCat: String, onDismiss: () -> Unit, onAdded: (cat: String, row: String) -> Unit) {
    val engine = LocalEngine.current
    val appScope = LocalAppScope.current
    val feedback = rememberFeedback()
    val focus = remember { FocusRequester() }
    val categories = entry.project.categories
    // "" is the top level, one place for every run of top-level rows.
    val places = listOf(Category("", Category.LOOSE_NAME, loose = true)) + categories.filter { !it.loose }
    var title by rememberSaveable { mutableStateOf("") }
    var details by rememberSaveable { mutableStateOf<String?>(null) }
    var detailsSelection by rememberSaveable { mutableStateOf(0 to 0) }
    var detailsFocused by remember { mutableStateOf(false) }
    val markdown = rememberMarkdownTransformation()
    var cat by rememberSaveable { mutableStateOf(initialCat.takeUnless { it.startsWith(Category.LOOSE) }.orEmpty()) }
    var priority by rememberSaveable { mutableStateOf("") }
    var tag by rememberSaveable { mutableStateOf("") }
    var after by rememberSaveable { mutableStateOf("") }
    val pid = entry.id
    // A new task lands last in its category, in the section of its last separator.
    val target = if (cat != "") categories.firstOrNull { it.id == cat } else categories.lastOrNull()?.takeIf { it.loose } ?: Category("", "", loose = true)
    val hidden = target?.let {
        !filter.taskVisible(Task(id = "", priority = priority, tagColor = tag), it) ||
            !filter.sectionVisible(it.tasks.lastOrNull { t -> t.separator }?.id.orEmpty())
    } == true
    var left by rememberSaveable { mutableStateOf(false) }
    // The last task saved at the top level behind the open sheet, where no snackbar shows: told as the sheet goes.
    var untold by remember { mutableStateOf<Pair<Answer, String>?>(null) }
    // A sheet recreated after its leaving save landed opens empty.
    LaunchedEffect(Unit) {
        if (left) {
            left = false
            title = ""
            details = null
        }
    }

    // Runs on the app's scope: the edits after the insert land even when the sheet has gone. A dismissal's save leaves the text in place while the sheet goes.
    suspend fun commit(leaving: Boolean): Boolean {
        if (left) return true
        val text = title.replace(space, " ").trim()
        if (text.isEmpty()) {
            if (details.isNullOrBlank()) return true
            feedback.reject()
            return false
        }
        if (hidden) {
            feedback.reject()
            return false
        }
        if (leaving) left = true else title = ""
        val shown = if (text.length > 40) text.take(39) + "…" else text
        val op = if (cat == "") Ops.add("", text) else Ops.insert(cat, after, text)
        val said = if (cat == "") "Added “$shown” at the top level" else "Added “$shown”"
        val a = engine.edit(pid, op, quiet = !leaving, said = said)
        if (!a.applied) {
            left = false
            title = text
            feedback.reject()
            return false
        }
        feedback.commit()
        val row = a.row
        after = row
        untold = if (cat == "" && !leaving) a to said else null
        details?.takeIf(String::isNotBlank)?.let { engine.edit(pid, Ops.description(row, it.trim(), ""), quiet = true) }
        if (priority != "") engine.edit(pid, Ops.priority(row, priority), quiet = true)
        if (tag != "") engine.edit(pid, Ops.tag(row, tag), quiet = true)
        if (!leaving) details = null
        onAdded(cat, row)
        return true
    }
    val save: () -> Unit = { appScope.launch(Dispatchers.Main) { commit(leaving = false) } }

    val gone = {
        untold?.let { (a, said) ->
            engine.offer(pid, said, a.undo)
            onAdded("", a.row)
        }
        onDismiss()
    }

    KeyboardSheet(onLeave = { commit(leaving = true) }, onGone = gone) {
        Column(Modifier.padding(top = 8.dp, bottom = 4.dp)) {
            TextField(
                title,
                { title = it.oneLine() },
                modifier = Modifier.fillMaxWidth().focusRequester(focus).onEnter(save),
                placeholder = { Text("New task") },
                maxLines = TITLE_LINES,
                textStyle = MaterialTheme.typography.titleMedium,
                colors = plainFieldColors(),
                keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences, imeAction = ImeAction.Done),
                keyboardActions = KeyboardActions(onDone = { save() }),
            )
            if (hidden) {
                Text(
                    "Clear the filter to add a task here",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.error,
                    modifier = Modifier.padding(horizontal = 16.dp),
                )
            }
            details?.let { d ->
                val value = TextFieldValue(d, TextRange(detailsSelection.first.coerceAtMost(d.length), detailsSelection.second.coerceAtMost(d.length)))
                val set = { next: TextFieldValue ->
                    details = next.text
                    detailsSelection = next.selection.start to next.selection.end
                }
                TextField(
                    value,
                    { set(markdownChange(value, it)) },
                    modifier = Modifier.fillMaxWidth().markdownKeys({ value }, set).onFocusChanged { detailsFocused = it.isFocused },
                    placeholder = { Text("Add a description") },
                    textStyle = MaterialTheme.typography.bodyMedium,
                    colors = plainFieldColors(),
                    maxLines = 5,
                    visualTransformation = markdown,
                    keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences),
                )
                if (detailsFocused) FormatBar(value, set)
            }
            AddBar(
                places, cat, details != null, priority, tag,
                canSave = title.isNotBlank() && !hidden,
                onCategory = { c ->
                    if (c != cat) after = ""
                    cat = c
                },
                onDescription = { details = "" },
                onPriority = { priority = it },
                onTag = { tag = it },
                onSave = save,
            )
        }
    }
    LaunchedEffect(Unit) { focus.requestFocus() }
}

// One line at 360dp whatever is set: an unset field is its icon, a set one its value in a compact chip (the priority's arrow, the colour's dot).
@Composable
fun AddBar(
    categories: List<Category>,
    cat: String,
    describing: Boolean,
    priority: String,
    tag: String,
    canSave: Boolean,
    onCategory: (String) -> Unit,
    onDescription: () -> Unit,
    onPriority: (String) -> Unit,
    onTag: (String) -> Unit,
    onSave: () -> Unit,
) {
    var menu by remember { mutableStateOf("") }
    val leaving = LocalSheetLeaving.current
    LaunchedEffect(leaving) { if (leaving) menu = "" }
    val menus = LocalSheetMenus.current
    SideEffect { menus?.shown(menu != "") }
    // A focusable menu would take the window's focus, and the keyboard with it.
    val keepsKeyboard = PopupProperties(focusable = false)
    Row(Modifier.fillMaxWidth().padding(horizontal = 8.dp), verticalAlignment = Alignment.CenterVertically) {
        Row(Modifier.weight(1f), verticalAlignment = Alignment.CenterVertically) {
            Box(Modifier.weight(1f, fill = false).padding(end = 4.dp)) {
                MarkChip(categories.firstOrNull { it.id == cat }?.name ?: "Top-level note", Modifier.padding(start = 8.dp), trailing = Icons.ExpandMore) { menu = "cat" }
                Picker(menu == "cat", { menu = "" }, categories, { it.name }, { onCategory(it.id) }, properties = keepsKeyboard)
            }
            if (!describing) BarIcon(Icons.Notes, "Description", onDescription)
            Box {
                if (priority == "") {
                    BarIcon(Icons.Flag, "Priority") { menu = "priority" }
                } else {
                    PriorityChip(priority, compact = true, onClick = { menu = "priority" }, modifier = Modifier.padding(horizontal = 4.dp))
                }
                Picker(menu == "priority", { menu = "" }, Priority.all, Priority::label, onPriority, leading = { Icon(Icons.priority(it), null) }, properties = keepsKeyboard)
            }
            Box {
                if (tag == "") {
                    BarIcon(Icons.Palette, "Colour") { menu = "tag" }
                } else {
                    MarkChip("", Modifier.padding(horizontal = 4.dp), tag = tag, name = "Colour", value = Tags.label(tag)) { menu = "tag" }
                }
                Picker(menu == "tag", { menu = "" }, listOf("") + Tags.all, Tags::label, onTag, leading = { if (it != "") TagDot(it) }, properties = keepsKeyboard)
            }
        }
        TextButton(onClick = onSave, enabled = canSave) { Text("Save") }
    }
}

@Composable
private fun BarIcon(icon: ImageVector, name: String, onClick: () -> Unit) {
    IconButton(onClick = onClick) { Icon(icon, name, tint = MaterialTheme.colorScheme.onSurfaceVariant) }
}

@OptIn(ExperimentalMaterial3Api::class, ExperimentalLayoutApi::class)
@Composable
fun FilterSheet(project: Project, filter: Filter, onChange: (Filter) -> Unit, onDismiss: () -> Unit) {
    ModalBottomSheet(onDismissRequest = onDismiss) {
        Column(Modifier.verticalScroll(rememberScrollState()).padding(horizontal = 20.dp).padding(bottom = 16.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text("Filter", style = MaterialTheme.typography.titleLarge, modifier = Modifier.weight(1f))
                Switch(
                    checked = filter.active,
                    onCheckedChange = { onChange(filter.copy(off = !it)) },
                    enabled = filter.hasValues,
                    modifier = Modifier.semantics { contentDescription = "Filter on" },
                )
                TextButton(onClick = { onChange(Filter.NONE) }, enabled = filter.hasValues) { Text("Clear") }
            }
            Section("Status") {
                for (s in Status.all) {
                    Toggle(Status.label(s), s in filter.statuses, leading = { Icon(Icons.status(s), null, Modifier.size(18.dp)) }) { onChange(filter.copy(off = false, statuses = filter.statuses.flip(s))) }
                }
            }
            Section("Priority") {
                for (p in Priority.all) {
                    Toggle(Priority.label(p), p in filter.priorities, leading = { PriorityMark(p) }) { onChange(filter.copy(off = false, priorities = filter.priorities.flip(p))) }
                }
            }
            if (project.categories.isNotEmpty()) {
                Section("Top-level rows") {
                    if (project.categories.any { it.loose }) {
                        val runs = filter.categories.filterTo(HashSet()) { it.startsWith(Category.LOOSE) }
                        Toggle(Category.LOOSE_NAME, runs.isNotEmpty()) {
                            onChange(filter.copy(off = false, categories = if (runs.isEmpty()) filter.categories + Category.LOOSE else filter.categories - runs))
                        }
                    }
                    for (c in project.categories.filter { !it.loose }) {
                        Toggle(c.name, c.id in filter.categories) {
                            onChange(filter.copy(off = false, categories = filter.categories.flip(c.id)))
                        }
                    }
                }
            }
            val separators = project.categories.flatMap { c -> c.tasks.filter { it.separator }.map { it to c } }
            if (separators.isNotEmpty()) {
                val across = separators.distinctBy { it.second.id }.size > 1
                Section("Section") {
                    for ((t, c) in separators) {
                        val name = t.title.ifEmpty { "Separator" }
                        Toggle(if (across) "${c.name} · $name" else name, t.id in filter.sections) {
                            onChange(filter.copy(off = false, sections = filter.sections.flip(t.id)))
                        }
                    }
                }
            }
            Section("Tag") {
                for (t in Tags.all + "") {
                    Toggle(if (t == "") "Untagged" else Tags.label(t), t in filter.tags, leading = if (t == "") null else ({ TagDot(t) })) {
                        onChange(filter.copy(off = false, tags = filter.tags.flip(t)))
                    }
                }
            }
        }
    }
}

private fun Set<String>.flip(v: String): Set<String> = if (v in this) this - v else this + v

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun Section(title: String, content: @Composable () -> Unit) {
    Text(title, style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.padding(top = 16.dp, bottom = 4.dp))
    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) { content() }
}

@Composable
private fun Toggle(label: String, on: Boolean, leading: (@Composable () -> Unit)? = null, onClick: () -> Unit) {
    FilterChip(
        selected = on,
        onClick = onClick,
        label = { Text(label) },
        leadingIcon = leading ?: if (on) ({ Icon(Icons.Check, null, Modifier.size(18.dp)) }) else null,
    )
}

@Composable
private fun PriorityMark(priority: String) {
    val tint = when (priority) {
        "critical", "high" -> MaterialTheme.marks.up
        "low", "trivial" -> MaterialTheme.marks.down
        else -> LocalContentColor.current
    }
    Icon(Icons.priority(priority), null, Modifier.size(18.dp), tint = tint)
}

// What keeps edits from reaching the server, as a headline and its explanation; null when nothing does.
fun troubleWords(trouble: Trouble?): Pair<String, String> = when (trouble) {
    is Trouble.Failing -> if (trouble.offline) {
        "Can't reach your server" to "The phone can't get to ordo serve right now: no signal, or the server is down. It keeps trying, in the background too."
    } else {
        "Your server isn't answering" to "ordo serve answered with an error: ${trouble.message}. The phone keeps trying, in the background too."
    }
    is Trouble.Refused -> "Your server refused the sync" to "ordo serve said: ${trouble.message}"
    is Trouble.Outdated -> "Update needed" to "This app and your server speak different versions of the sync: ${trouble.message}"
    Trouble.Expired -> "Sign in again" to "Your server no longer knows this phone: pair it again to keep syncing."
    null -> "Synced" to "Everything on this phone has reached your server."
}

// The sync state in a few words: the trouble first, then what waits, then when the last round got through.
fun syncSummary(state: SyncState, now: Long): String = when {
    state.trouble != null -> troubleWords(state.trouble).first
    state.waiting -> "${state.waitingWords} waiting"
    state.lastSync == 0L -> "Not synced yet"
    else -> "Synced ${ago(state.lastSync, now)}"
}

// The wall clock, read again each minute so an "ago" on screen keeps up.
@Composable
fun rememberNow(): Long {
    var now by remember { mutableLongStateOf(System.currentTimeMillis()) }
    LaunchedEffect(Unit) {
        while (true) {
            delay(60_000 - now % 60_000)
            now = System.currentTimeMillis()
        }
    }
    return now
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun SyncSheet(state: SyncState, onRetry: () -> Unit, onSignIn: () -> Unit, onDismiss: () -> Unit) {
    val trouble = state.trouble
    val (headline, body) = when {
        trouble != null -> troubleWords(trouble)
        state.waiting -> "Syncing" to "Edits made here reach your server within seconds."
        state.lastSync == 0L -> "Not synced yet" to "This phone hasn't reached your server yet. It keeps trying, in the background too."
        else -> troubleWords(null)
    }
    val now = rememberNow()
    ModalBottomSheet(onDismissRequest = onDismiss) {
        Column(Modifier.padding(horizontal = 24.dp).padding(bottom = 24.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Icon(if (trouble == null) Icons.Sync else Icons.CloudOff, null, tint = if (trouble == null) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.error)
                Spacer(Modifier.width(12.dp))
                Text(headline, style = MaterialTheme.typography.titleLarge)
            }
            Text(body, style = MaterialTheme.typography.bodyMedium)
            val waiting = when {
                !state.waiting -> "No edit is waiting."
                state.pending + state.uploads + state.viewsWaiting == 1 -> "${state.waitingWords} waits safely on this phone."
                else -> "${state.waitingWords} wait safely on this phone."
            }
            Text(waiting, style = MaterialTheme.typography.bodyMedium)
            Text(
                "Last synced: ${if (state.lastSync == 0L) "never" else ago(state.lastSync, now)}\nServer: ${state.session?.server.orEmpty()}",
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Row(Modifier.fillMaxWidth().padding(top = 8.dp), horizontalArrangement = Arrangement.End) {
                if (trouble == Trouble.Expired) {
                    FilledTonalButton(onClick = onSignIn) { Text("Sign in again") }
                } else {
                    FilledTonalButton(onClick = onRetry) { Text(if (trouble == null) "Sync now" else "Retry") }
                }
            }
        }
    }
}

fun ago(at: Long, now: Long = System.currentTimeMillis()): String {
    val s = (now - at).coerceAtLeast(0) / 1000
    return when {
        s < 60 -> "just now"
        s < 3600 -> "${s / 60} min ago"
        s < 86_400 -> "${s / 3600} h ago"
        else -> "${s / 86_400} days ago"
    }
}
