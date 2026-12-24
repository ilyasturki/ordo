package io.github.ilyasturki.ordo.compose.ui.home

import android.os.SystemClock
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListItemInfo
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.saveable.Saver
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.onPlaced
import androidx.compose.ui.input.nestedscroll.nestedScroll
import androidx.compose.ui.input.pointer.PointerEventPass
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.input.pointer.positionChangeIgnoreConsumed
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalViewConfiguration
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import io.github.ilyasturki.ordo.compose.model.Board
import io.github.ilyasturki.ordo.compose.model.Category
import io.github.ilyasturki.ordo.compose.model.Clash
import io.github.ilyasturki.ordo.compose.model.ClashRename
import io.github.ilyasturki.ordo.compose.model.Filter
import io.github.ilyasturki.ordo.compose.model.Ops
import io.github.ilyasturki.ordo.compose.model.Task
import io.github.ilyasturki.ordo.compose.model.hasVersion
import io.github.ilyasturki.ordo.compose.sync.Entry
import io.github.ilyasturki.ordo.compose.ui.Icons
import io.github.ilyasturki.ordo.compose.ui.Jump
import io.github.ilyasturki.ordo.compose.ui.LocalAppScope
import io.github.ilyasturki.ordo.compose.ui.LocalEngine
import io.github.ilyasturki.ordo.compose.ui.LocalJump
import io.github.ilyasturki.ordo.compose.ui.SnackScaffold
import io.github.ilyasturki.ordo.compose.ui.rememberFeedback
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.async
import kotlinx.coroutines.launch
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.jsonPrimitive
import sh.calvin.reorderable.rememberReorderableLazyListState

@Serializable
sealed interface CategorySheet {
    @Serializable
    data class Menu(val cat: String) : CategorySheet
    @Serializable
    data class New(val before: String = "") : CategorySheet
    @Serializable
    data class SeparatorAbove(val cat: String) : CategorySheet
    @Serializable
    data class NewSeparator(val cat: String) : CategorySheet
    @Serializable
    data class NewNote(val cat: String) : CategorySheet
    @Serializable
    data class Delete(val cat: String) : CategorySheet
}

// Where a line added from this sheet lands, named before it is saved.
@Composable
private fun Place(entry: Entry, cat: String) {
    val name = entry.project.category(cat)?.name ?: return
    MarkChip(name, Modifier.padding(start = 16.dp, top = 8.dp))
}

private val categorySheetSaver = Saver<CategorySheet?, String>(
    save = { it?.let { s -> Json.encodeToString(CategorySheet.serializer(), s) } },
    restore = { Json.decodeFromString(CategorySheet.serializer(), it) },
)

@Composable
fun CategorySheets(
    entry: Entry,
    filter: Filter,
    sheet: CategorySheet,
    lastLine: String = "",
    onAdded: (String) -> Unit = {},
    onNewNote: (String) -> Unit = {},
    onSheet: (CategorySheet?) -> Unit,
) {
    val engine = LocalEngine.current
    val scope = LocalAppScope.current
    val feedback = rememberFeedback()
    val pid = entry.id
    val dismiss = { onSheet(null) }
    var clash by remember { mutableStateOf<Pair<Clash, CompletableDeferred<ClashPick?>>?>(null) }
    // A taken name asks what frees it, and the sheet stays open until a pick lands or is cancelled.
    suspend fun shifted(renames: List<ClashRename>, edit: (String) -> JsonObject): Boolean {
        val own = edit(renames.last().to)
        val editedId = own["cat"]?.jsonPrimitive?.content.orEmpty()
        val steps = if (editedId == "") renames.filter { it.cat != "" } else renames.map { if (it.cat == "") it.copy(cat = editedId) else it }
        val ops = listOfNotNull(Ops.categoryRenames(steps.map { it.cat }, steps.map { it.to }).takeIf { steps.isNotEmpty() }, own.takeIf { editedId == "" })
        val n = renames.size - 1
        return engine.editAll(pid, ops, if (n == 1) "Renamed 1 other top-level note" else "Renamed $n other top-level notes")
    }
    suspend fun named(name: String, quiet: Boolean, edit: (String) -> JsonObject): Boolean {
        val a = engine.edit(pid, edit(name), quiet = quiet)
        val taken = a.clash ?: return a.applied
        val pick = CompletableDeferred<ClashPick?>()
        clash = taken to pick
        return when (pick.await()) {
            ClashPick.SHIFT_UP -> shifted(taken.shiftUp, edit)
            ClashPick.SHIFT_DOWN -> shifted(taken.shiftDown, edit)
            ClashPick.MINE -> engine.edit(pid, edit(taken.mine), quiet = quiet).applied
            ClashPick.UP -> engine.edit(pid, edit(taken.up.orEmpty()), quiet = quiet).applied
            ClashPick.DOWN -> engine.edit(pid, edit(taken.down.orEmpty()), quiet = quiet).applied
            ClashPick.OTHER -> engine.edit(pid, Ops.categoryRename(taken.taken, taken.other), quiet = true).applied &&
                engine.edit(pid, edit(name), quiet = quiet).applied
            null -> false
        }
    }
    suspend fun addLine(cat: String, quiet: Boolean, op: (after: String) -> JsonObject): Boolean {
        val category = entry.project.category(cat)
        val after = category?.let { Board.lineAfter(it, lastLine) }.orEmpty()
        // A row at the top level has no note to say where it went.
        val loose = category?.loose == true
        val a = engine.edit(pid, op(after), quiet = quiet || loose)
        if (a.applied) {
            if (loose) engine.offer(pid, "Added at the top level", a.undo)
            onAdded(a.row)
            scope.launch { engine.setFolded(pid, cat, false) }
        }
        return a.applied
    }
    // Read off the file once it landed: a name clash can rename others and the note on the way.
    fun noteIds() = engine.state.value.project(pid)?.project?.categories.orEmpty().filter { !it.loose }.map { it.id }
    when (sheet) {
        is CategorySheet.Menu -> {
            val cat = entry.project.category(sheet.cat) ?: return TopTaskSheet(entry, sheet.cat, dismiss, onSheet)
            NameSheet(cat.name, "Note name", "Rename", onDismiss = dismiss, onDone = { name, quiet ->
                name == cat.name || named(name, quiet) { Ops.categoryRename(cat.id, it) }
            }) { leave ->
                if (hasVersion(cat.name)) {
                    SheetAction(Icons.Add, "Add next version") {
                        leave {
                            onSheet(null)
                            feedback.commit()
                            scope.launch { engine.edit(pid, Ops.versionNext(cat.id)) }
                        }
                    }
                }
                // A separator is never pinned: above a pinned note it would settle below the pinned rows.
                if (!cat.pinned) {
                    SheetAction(Icons.Separator, "Add separator above") {
                        leave {
                            val i = entry.project.categories.indexOf(cat)
                            val run = entry.project.categories.getOrNull(i - 1)?.takeIf { it.loose } ?: Category(Category.LOOSE, "", loose = true)
                            if (!filter.categoryVisible(run)) {
                                onSheet(null)
                                feedback.reject()
                                engine.say("Clear the filter to add a separator here")
                            } else {
                                onSheet(CategorySheet.SeparatorAbove(cat.id))
                            }
                        }
                    }
                }
                SheetAction(Icons.Separator, "Add separator inside") { leave { onSheet(CategorySheet.NewSeparator(cat.id)) } }
                SheetAction(Icons.Note, "Add a note") {
                    leave {
                        if (!Board.noteShows(cat, filter, Board.lineAfter(cat, lastLine))) {
                            onSheet(null)
                            feedback.reject()
                            engine.say("Clear the filter to add a note here")
                        } else {
                            onSheet(CategorySheet.NewNote(cat.id))
                        }
                    }
                }
                SheetAction(Icons.Pin, if (cat.pinned) "Unpin" else "Pin") {
                    leave {
                        onSheet(null)
                        feedback.commit()
                        scope.launch { engine.edit(pid, Ops.pin(cat.id, !cat.pinned)) }
                    }
                }
                SheetAction(Icons.Delete, "Delete top-level note", danger = true) { onSheet(CategorySheet.Delete(cat.id)) }
            }
        }
        is CategorySheet.New -> NameSheet("", "New top-level note", "Add", onDismiss = dismiss, onDone = { name, quiet ->
            val had = noteIds().toSet()
            named(name, quiet) { Ops.categoryAdd(it, sheet.before) }.also {
                if (it) {
                    feedback.commit()
                    noteIds().firstOrNull { id -> id !in had }?.let(onNewNote)
                }
            }
        })
        is CategorySheet.SeparatorAbove -> NameSheet("", "Separator label", "Add", blankAllowed = true, onDismiss = dismiss, onDone = { label, quiet ->
            val tops = entry.project.tops
            val above = tops.getOrNull(tops.indexOfFirst { it.id == sheet.cat } - 1)?.id.orEmpty()
            val a = engine.edit(pid, Ops.separator("", above, label), quiet = quiet)
            if (a.applied) onAdded(a.row)
            a.applied
        })
        is CategorySheet.NewSeparator -> NameSheet("", "Separator label", "Add", blankAllowed = true, onDismiss = dismiss, onDone = { label, quiet ->
            addLine(sheet.cat, quiet) { Ops.separator(sheet.cat, it, label) }
        }) { Place(entry, sheet.cat) }
        is CategorySheet.NewNote -> NameSheet("", "Note", "Add", onDismiss = dismiss, onDone = { text, quiet ->
            addLine(sheet.cat, quiet) { Ops.note(sheet.cat, it, text) }
        }) { Place(entry, sheet.cat) }
        is CategorySheet.Delete -> {
            val cat = entry.project.category(sheet.cat) ?: return TopTaskDelete(entry, sheet.cat, dismiss)
            ConfirmDialog("Delete top-level note “${cat.name}”?", deletedWith(cat), "Delete", dismiss) {
                scope.launch { engine.edit(pid, Ops.categoryDelete(cat.id)) }
            }
        }
    }
    clash?.let { (taken, pick) ->
        ClashDialog(entry.project.category(taken.taken)?.name.orEmpty(), taken) {
            clash = null
            pick.complete(it)
        }
    }
}

// A top-level task or separator has no category menu: it renames, pins and deletes.
@Composable
private fun TopTaskSheet(entry: Entry, id: String, dismiss: () -> Unit, onSheet: (CategorySheet?) -> Unit) {
    val engine = LocalEngine.current
    val scope = LocalAppScope.current
    val feedback = rememberFeedback()
    val task = entry.project.tops.firstOrNull { it.id == id } ?: return
    val heading = if (task.separator && task.title == "") "Separator" else ""
    NameSheet(task.title, if (task.separator) "Separator label" else "Task title", "Rename", blankAllowed = task.separator, heading = heading, onDismiss = dismiss, onDone = { name, quiet ->
        name == task.title || engine.edit(entry.id, Ops.title(id, name, task.title), quiet = quiet).applied
    }) { leave ->
        SheetAction(Icons.Pin, if (task.pinned) "Unpin" else "Pin") {
            leave {
                onSheet(null)
                feedback.commit()
                scope.launch { engine.edit(entry.id, Ops.pin(id, !task.pinned)) }
            }
        }
        SheetAction(Icons.Delete, if (task.separator) "Delete separator" else "Delete task", danger = true) { onSheet(CategorySheet.Delete(id)) }
    }
}

@Composable
private fun TopTaskDelete(entry: Entry, id: String, dismiss: () -> Unit) {
    val engine = LocalEngine.current
    val scope = LocalAppScope.current
    val task = entry.project.tops.firstOrNull { it.id == id } ?: return
    val what = if (task.separator) "separator" else "task"
    ConfirmDialog(if (task.title == "") "Delete $what?" else "Delete $what “${task.title}”?", "", "Delete", dismiss) {
        scope.launch { engine.edit(entry.id, Ops.delete(id)) }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun CategoriesScreen(pid: String, back: () -> Unit) {
    val engine = LocalEngine.current
    val state by engine.state.collectAsStateWithLifecycle()
    val entry = state.project(pid)
    if (entry == null) {
        LaunchedEffect(Unit) { back() }
        return
    }
    var sheet by rememberSaveable(stateSaver = categorySheetSaver) { mutableStateOf<CategorySheet?>(null) }
    val jump = LocalJump.current
    val feedback = rememberFeedback()
    val filter = (state.views[pid]?.filter ?: Filter.NONE).pruned(entry.project)
    val go = { top: Task ->
        val group = entry.project.groupOf(top.id)
        if (group != null && filter.categoryVisible(group)) {
            jump.value = Jump(pid, group.id)
            back()
        } else {
            feedback.reject()
            engine.say("“${top.title}” is hidden by the filter")
        }
    }

    val listState = rememberLazyListState()
    var added by remember { mutableStateOf("") }
    val bar = TopAppBarDefaults.pinnedScrollBehavior()
    SnackScaffold(
        modifier = Modifier.nestedScroll(bar.nestedScrollConnection),
        topBar = {
            TopAppBar(
                scrollBehavior = bar,
                navigationIcon = { IconButton(onClick = back) { Icon(Icons.Back, "Back") } },
                title = { Text("${entry.name} top-level rows", maxLines = 1, overflow = TextOverflow.Ellipsis) },
            )
        },
        floatingActionButton = {
            FloatingActionButton(
                onClick = {
                    val first = listState.layoutInfo.visibleItemsInfo.firstOrNull { it.offset + it.size / 2 > 0 }
                    sheet = CategorySheet.New(first?.key as? String ?: "")
                },
            ) { Icon(Icons.Add, "New top-level note") }
        },
    ) { pad ->
        if (entry.project.tops.isEmpty()) {
            EmptyState("Nothing at the top level yet", Modifier.padding(pad))
        } else {
            CategoryList(entry, listState, pad, added, onShown = { added = "" }, onGo = go, onMenu = { sheet = CategorySheet.Menu(it) })
        }
    }

    var lastLine by rememberSaveable { mutableStateOf("") }
    sheet?.let { s ->
        CategorySheets(entry, filter, s, lastLine, onAdded = {
            lastLine = it
            added = it
        }, onNewNote = { added = it }) { sheet = it }
    }
}

@Composable
private fun CategoryList(
    entry: Entry,
    listState: LazyListState,
    pad: PaddingValues,
    added: String,
    onShown: () -> Unit,
    onGo: (Task) -> Unit,
    onMenu: (String) -> Unit,
) {
    val engine = LocalEngine.current
    val appScope = LocalAppScope.current
    val scope = rememberCoroutineScope()
    val feedback = rememberFeedback()
    val pid = entry.id
    val tops = entry.project.tops
    var dragOrder by remember { mutableStateOf<List<Task>?>(null) }
    // A drop's order stays on screen until its edit lands, and the next lift builds on it.
    var landing by remember { mutableStateOf<List<Task>?>(null) }
    val shown = dragOrder ?: landing ?: tops
    val onScreen by rememberUpdatedState(shown)
    // A handle's gesture keeps the callbacks it started with: what they compare goes through state.
    var lifted by remember { mutableStateOf(emptyList<Task>()) }
    // A lifted row's release also reaches the row as a tap: that one goes nowhere.
    var lifting by remember { mutableStateOf(false) }
    var droppedAt by remember { mutableLongStateOf(0L) }
    val tapping = { !lifting && SystemClock.uptimeMillis() - droppedAt > 400 }
    val lift = {
        lifted = onScreen
        lifting = true
        feedback.hold()
    }
    val letGo = {
        lifting = false
        droppedAt = SystemClock.uptimeMillis()
    }
    // The edit lands even if the page closes on the drop; only what follows it dies with the page.
    fun place(cat: String, before: String, done: (Boolean) -> Unit) {
        val answer = appScope.async { engine.edit(pid, Ops.topPlace(cat, before)) }
        scope.launch {
            val a = answer.await()
            if (a.applied) feedback.commit() else if (a.status != "unchanged") feedback.reject()
            done(a.applied)
        }
    }

    // Pinned rows stay first, so a row only trades places with rows pinned like itself.
    var carried by remember { mutableStateOf<Task?>(null) }
    val free = { top: Task -> carried?.let { it.pinned == top.pinned } != false }
    val trade = trade@{ from: LazyListItemInfo, to: LazyListItemInfo ->
        val order = dragOrder ?: landing ?: tops
        val f = order.indexOfFirst { it.id == from.key }
        val t = order.indexOfFirst { it.id == to.key }
        // A swap asked as the finger lets go would leave its order on screen, never saved.
        if (carried == null || f < 0 || t < 0 || !free(order[t])) return@trade false
        dragOrder = order.toMutableList().apply { add(t, removeAt(f)) }
        feedback.slot()
        true
    }
    val area = remember { Placed() }
    val aim = remember(listState) { Aim(listState) }
    aim.slop = LocalViewConfiguration.current.touchSlop
    // The library's autoscroll stops at a swap until the finger moves again: it is off, the page scrolls itself.
    val reorder = rememberReorderableLazyListState(listState, scrollThreshold = 0.dp) { from, to -> trade(from, to) }
    val finger = remember { mutableFloatStateOf(0f) }
    val navPx = WindowInsets.navigationBars.getBottom(LocalDensity.current)
    val row = with(LocalDensity.current) { 56.dp.toPx() }
    val pace = with(LocalDensity.current) { 400.dp.toPx() }
    val swap by rememberUpdatedState(trade)
    LaunchedEffect(carried?.id) {
        val id = carried?.id ?: return@LaunchedEffect
        listState.autoscroll(id, aim, { finger.floatValue }, navPx, row, pace) { from, to -> swap(from, to) }
    }
    val at = tops.indexOfFirst { it.id == added }
    LaunchedEffect(at >= 0) {
        if (at < 0) return@LaunchedEffect
        val info = listState.layoutInfo
        val item = info.visibleItemsInfo.firstOrNull { it.key == added }
        if (item == null || item.offset < 0 || item.offset + item.size > info.viewportEndOffset - info.afterContentPadding) {
            listState.animateScrollToItem(at)
        }
        onShown()
    }

    val bottom = WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding() + 96.dp
    LazyColumn(
        state = listState,
        // Under the bar, not behind it: the autoscroll's top zone starts at the list's own edge.
        modifier = Modifier.fillMaxSize().padding(top = pad.calculateTopPadding())
            .onPlaced { area.at = it }
            .pointerInput(aim) {
                awaitEachGesture {
                    awaitFirstDown(requireUnconsumed = false, pass = PointerEventPass.Initial)
                    aim.lift()
                    do {
                        val event = awaitPointerEvent(PointerEventPass.Initial)
                        event.changes.firstOrNull()?.let {
                            aim.move(it.positionChangeIgnoreConsumed().y)
                            finger.floatValue = it.position.y
                        }
                    } while (event.changes.any { it.pressed })
                }
            }
            .testTag("categories"),
        contentPadding = PaddingValues(bottom = bottom),
    ) {
        items(shown, key = { it.id }) { top ->
            KeptItem(reorder, listState, area, top.id, free(top), trade) { dragging ->
                val stopped = {
                    letGo()
                    carried = null
                    val order = dragOrder
                    dragOrder = null
                    if (order != null) scope.launch { listState.reveal(top.id, order.indexOfFirst { it.id == top.id }, navPx) }
                    if (order != null && order.map { it.id } != lifted.map { it.id }) {
                        landing = order
                        val at = order.indexOfFirst { it.id == top.id }
                        place(top.id, order.getOrNull(at + 1)?.id.orEmpty()) { if (landing === order) landing = null }
                    }
                }
                Lifted(dragging) {
                    CategoryLine(
                        top.title,
                        top.pinned,
                        top.separator,
                        rowDrag = Modifier.longPressDraggableHandle(onDragStarted = { carried = top; lift() }, onDragStopped = stopped),
                        handleDrag = Modifier.draggableHandle(onDragStarted = { carried = top; lift() }, onDragStopped = stopped),
                        onClick = { if (tapping()) onGo(top) },
                        onMenu = { if (tapping()) onMenu(top.id) },
                    )
                }
            }
        }
    }
}

@Composable
private fun Lifted(dragging: Boolean, content: @Composable () -> Unit) {
    val lift by animateDpAsState(if (dragging) 6.dp else 0.dp, label = "lift")
    Surface(
        tonalElevation = lift,
        shadowElevation = lift,
        color = if (dragging) MaterialTheme.colorScheme.surfaceContainerHigh else MaterialTheme.colorScheme.surface,
        content = content,
    )
}

@Composable
private fun CategoryLine(name: String, pinned: Boolean, separator: Boolean, rowDrag: Modifier, handleDrag: Modifier, onClick: () -> Unit, onMenu: () -> Unit) {
    Row(
        Modifier
            .fillMaxWidth()
            .clickable(onClick = onClick)
            .padding(end = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        val called = name.ifEmpty { if (separator) "separator" else "" }
        // Not over the grip: a finger resting there would start both drags, which fight.
        Box(Modifier.weight(1f).then(rowDrag).padding(start = 24.dp).defaultMinSize(minHeight = 56.dp), Alignment.CenterStart) {
            if (separator && name == "") {
                SeparatorRule(Modifier.fillMaxWidth().padding(end = 12.dp).semantics { contentDescription = "Separator" })
            } else Text(
                buildAnnotatedString {
                    append(name)
                    if (pinned) pinMark()
                },
                inlineContent = pinContent(MaterialTheme.colorScheme.onSurfaceVariant),
                style = MaterialTheme.typography.titleMedium,
                modifier = Modifier.fillMaxWidth().padding(vertical = 12.dp),
            )
        }
        IconButton(onClick = onMenu) {
            Icon(Icons.More, "Edit $called", tint = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        Box(handleDrag.size(48.dp), contentAlignment = Alignment.Center) {
            Icon(Icons.DragHandle, "Move $called", tint = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    }
}
