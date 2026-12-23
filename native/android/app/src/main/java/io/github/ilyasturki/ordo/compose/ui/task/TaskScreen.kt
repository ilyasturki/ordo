package io.github.ilyasturki.ordo.compose.ui.task

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.runtime.SideEffect
import androidx.compose.ui.input.pointer.PointerEventPass
import androidx.compose.ui.window.PopupProperties
import kotlinx.serialization.json.JsonObject
import io.github.ilyasturki.ordo.compose.ui.TITLE_LINES
import io.github.ilyasturki.ordo.compose.ui.home.SheetMenus
import io.github.ilyasturki.ordo.compose.ui.home.TaskRow
import io.github.ilyasturki.ordo.compose.model.Row
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.background
import android.content.ActivityNotFoundException
import android.net.Uri
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.ScrollState
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.DragInteraction
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.PressInteraction
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.ime
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.isImeVisible
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.relocation.BringIntoViewRequester
import androidx.compose.foundation.relocation.bringIntoViewRequester
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ExtendedFloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TextField
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.Saver
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.input.nestedscroll.nestedScroll
import androidx.compose.ui.layout.LayoutCoordinates
import androidx.compose.ui.layout.layout
import androidx.compose.ui.node.ModifierNodeElement
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.layout.positionInParent
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.relocation.BringIntoViewModifierNode
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.onClick
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextLayoutResult
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.TextRange
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.unit.Constraints
import androidx.compose.ui.text.rememberTextMeasurer
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.unit.dp
import androidx.core.content.FileProvider
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import io.github.ilyasturki.ordo.compose.data.ImageRefused
import io.github.ilyasturki.ordo.compose.data.Images
import io.github.ilyasturki.ordo.compose.data.Kept
import io.github.ilyasturki.ordo.compose.model.Board
import io.github.ilyasturki.ordo.compose.model.Category
import io.github.ilyasturki.ordo.compose.model.Description
import io.github.ilyasturki.ordo.compose.model.ImageRef
import io.github.ilyasturki.ordo.compose.model.Ops
import io.github.ilyasturki.ordo.compose.model.Priority
import io.github.ilyasturki.ordo.compose.model.Slice
import io.github.ilyasturki.ordo.compose.model.Status
import io.github.ilyasturki.ordo.compose.model.Tags
import io.github.ilyasturki.ordo.compose.model.Task
import io.github.ilyasturki.ordo.compose.ui.DescriptionRead
import io.github.ilyasturki.ordo.compose.ui.FormatBar
import io.github.ilyasturki.ordo.compose.ui.Icons
import io.github.ilyasturki.ordo.compose.ui.LocalAppScope
import io.github.ilyasturki.ordo.compose.ui.LocalEngine
import io.github.ilyasturki.ordo.compose.ui.LocalSnackbar
import io.github.ilyasturki.ordo.compose.ui.NavKey
import io.github.ilyasturki.ordo.compose.ui.SnackScaffold
import io.github.ilyasturki.ordo.compose.ui.TaskKey
import io.github.ilyasturki.ordo.compose.ui.ViewerKey
import io.github.ilyasturki.ordo.compose.ui.home.MarkChip
import io.github.ilyasturki.ordo.compose.ui.home.Picker
import io.github.ilyasturki.ordo.compose.ui.home.PriorityChip
import io.github.ilyasturki.ordo.compose.ui.home.StatusIcon
import io.github.ilyasturki.ordo.compose.ui.home.TagDot
import io.github.ilyasturki.ordo.compose.ui.home.plainFieldColors
import io.github.ilyasturki.ordo.compose.ui.highlight
import io.github.ilyasturki.ordo.compose.ui.markdownChange
import io.github.ilyasturki.ordo.compose.ui.markdownKeys
import io.github.ilyasturki.ordo.compose.ui.onEnter
import io.github.ilyasturki.ordo.compose.ui.oneLine
import io.github.ilyasturki.ordo.compose.ui.rememberEditorStyles
import io.github.ilyasturki.ordo.compose.ui.rememberFeedback
import io.github.ilyasturki.ordo.compose.ui.rememberMarkdownTransformation
import io.github.ilyasturki.ordo.compose.ui.rememberPreviewStyles
import io.github.ilyasturki.ordo.compose.ui.rendered
import java.io.File
import java.io.IOException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.filterNotNull
import kotlinx.coroutines.flow.first
import kotlin.math.roundToInt
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

private val space = Regex("\\s+")

// TextField's own padding above its text, without a label.
private val DETAILS_PAD = 16.dp

// Layout sizes are held to 18 bits of pixels: a field taller than that crashes the page, so a taller one scrolls inside.
private const val MAX_FIELD = 100_000

private const val SAVED_TEXT = 20_000

private val shortText = Saver<String, String>(save = { it.takeIf { s -> s.length <= SAVED_TEXT } }, restore = { it })

// Where the eye was in the description before a text from elsewhere replaced it: the line at the top of the
// screen, by its text, and how far below the screen's top it sat.
private class DetailsAnchor {
    var top = 0f
    private var last: TextLayoutResult? = null
    private var held: Triple<String, Float, Float>? = null

    fun hold(scroll: Int) {
        val l = last ?: return
        val y = scroll - top
        if (y <= 0f) return
        if (y >= l.size.height) {
            held = Triple("", y - l.size.height, 0f)
            return
        }
        val line = l.getLineForVerticalPosition(y)
        val text = l.layoutInput.text.text
        held = Triple(text.substring(l.getLineStart(line), l.getLineEnd(line)), l.getLineTop(line) - y, l.getLineStart(line).toFloat())
    }

    suspend fun settle(l: TextLayoutResult, scroll: ScrollState) {
        last = l
        val (line, gap, at) = held ?: return
        held = null
        val text = l.layoutInput.text.text
        val y = if (line == "") {
            l.size.height + gap
        } else {
            val starts = generateSequence(text.indexOf(line)) { i -> text.indexOf(line, i + 1).takeIf { it >= 0 } }.takeWhile { it >= 0 }.toList()
            val start = starts.minByOrNull { kotlin.math.abs(it - at) } ?: return
            l.getLineTop(l.getLineForOffset(start)) - gap
        }
        scroll.scrollTo((top + y).toInt())
    }
}

// Swallows the field's own scroll requests, the whole field and its old cursor as it takes the focus: the page brings the cursor into view itself.
private class IgnoreOwnScroll : Modifier.Node(), BringIntoViewModifierNode {
    override suspend fun bringIntoView(childCoordinates: LayoutCoordinates, boundsProvider: () -> Rect?) {}
}

private object IgnoreOwnScrollElement : ModifierNodeElement<IgnoreOwnScroll>() {
    override fun create() = IgnoreOwnScroll()
    override fun update(node: IgnoreOwnScroll) {}
    override fun hashCode() = 0
    override fun equals(other: Any?) = other === this
}

// Lets go of the focus when the keyboard goes down under the field by Back or its own button, not as the window or the page goes.
@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun Modifier.letGoWithKeyboard(): Modifier {
    val focus = LocalFocusManager.current
    val imeUp = WindowInsets.isImeVisible
    val window = LocalWindowInfo.current
    val lifecycle = LocalLifecycleOwner.current.lifecycle
    var focused by remember { mutableStateOf(false) }
    var typing by remember { mutableStateOf(false) }
    LaunchedEffect(focused, imeUp) {
        when {
            !focused -> typing = false
            imeUp -> typing = true
            typing -> {
                // A page brought back by a rotation sees the keyboard drop for a few frames and come back up.
                delay(300)
                if (!window.isWindowFocused || !lifecycle.currentState.isAtLeast(Lifecycle.State.RESUMED)) return@LaunchedEffect
                typing = false
                focus.clearFocus()
            }
        }
    }
    return onFocusChanged { focused = it.isFocused }
}

@OptIn(ExperimentalMaterial3Api::class, ExperimentalLayoutApi::class, FlowPreview::class)
@Composable
fun TaskScreen(pid: String, tid: String, open: (NavKey) -> Unit, back: () -> Unit) {
    val engine = LocalEngine.current
    val appScope = LocalAppScope.current
    val lifecycle = LocalLifecycleOwner.current.lifecycle
    val scope = rememberCoroutineScope()
    val feedback = rememberFeedback()
    val context = LocalContext.current
    val snackbar = LocalSnackbar.current
    val state by engine.state.collectAsStateWithLifecycle()
    val project = state.project(pid)?.project
    val found = project?.find(tid)
    if (project == null || found == null) {
        LaunchedEffect(Unit) { back() }
        return
    }
    val (cat, task) = found

    // Saved, so a rotation, a resize or the process's death brings back the text, the cursor and the field being edited.
    var title by rememberSaveable(tid, stateSaver = TextFieldValue.Saver) { mutableStateOf(TextFieldValue(task.title)) }
    var titleBase by rememberSaveable(tid) { mutableStateOf(task.title) }
    var editingTitle by remember { mutableStateOf(false) }
    val fields = Description.fields(task.description)
    // A long description is edited a run of lines at a time: the field holds the run, and the lines before and after it read rendered.
    var head by remember(tid) { mutableStateOf("") }
    var tail by remember(tid) { mutableStateOf("") }
    // A text too long for the saved state, or one cut in runs, is read again from the task instead: the state's limit is a megabyte for the whole page.
    val detailsSaver = remember(tid) {
        Saver<TextFieldValue, Any>(
            save = { if (head.isNotEmpty() || tail.isNotEmpty() || it.text.length > SAVED_TEXT) null else with(TextFieldValue.Saver) { save(it) } },
            restore = { TextFieldValue.Saver.restore(it) },
        )
    }
    var details by rememberSaveable(tid, stateSaver = detailsSaver) { mutableStateOf(TextFieldValue(fields.first)) }
    var detailsBase by rememberSaveable(tid, stateSaver = shortText) { mutableStateOf(fields.first) }
    var descBase by rememberSaveable(tid, stateSaver = shortText) { mutableStateOf(task.description) }
    var editingDetails by remember { mutableStateOf(false) }
    // A description with text reads rendered; a tap on it brings the field back, and leaving the field puts it away.
    var tapped by remember { mutableStateOf(false) }
    fun fullText() = head + details.text + tail
    fun show(text: String, at: Int) {
        val cut = if (tapped || editingDetails) Description.slice(text, at) else Slice("", text, "")
        head = cut.head
        tail = cut.tail
        details = TextFieldValue(cut.middle, TextRange((at - cut.head.length).coerceIn(0, cut.middle.length)))
    }
    // Off once the user scrolls the page by hand, on again as they type or move the cursor.
    var followCursor by rememberSaveable(tid) { mutableStateOf(true) }
    var editing by rememberSaveable(tid) { mutableStateOf("") }
    var menu by remember { mutableStateOf("") }
    // A focusable menu takes the window's focus, and the keyboard with it: one opened over the keyboard isn't.
    val imeUp = WindowInsets.isImeVisible
    val overKeyboard = remember(menu) { imeUp }
    val menus = remember { SheetMenus() }
    SideEffect { menus.shown(overKeyboard && menu != "") }
    BackHandler(overKeyboard && menu != "") { menu = "" }
    val menuProperties = PopupProperties(focusable = !overKeyboard)
    val focus = LocalFocusManager.current
    val scroll = rememberScrollState()
    val anchor = remember { DetailsAnchor() }

    fun adoptTitle() {
        if (task.title != titleBase && title.text.replace(space, " ").trim() == titleBase) {
            title = TextFieldValue(task.title, TextRange(task.title.length))
            titleBase = task.title
        }
    }
    // Text not saved yet stays: its save keeps both.
    fun adoptDetails() {
        if (task.description != descBase && fullText() == detailsBase) {
            val text = Description.fields(task.description).first
            if (text != fullText()) anchor.hold(scroll.value)
            show(text, (head.length + details.selection.end).coerceAtMost(text.length))
            detailsBase = text
            descBase = task.description
        }
    }
    LaunchedEffect(task.title) { if (!editingTitle) adoptTitle() }
    LaunchedEffect(task.description) { if (!editingDetails) adoptDetails() }

    suspend fun saveTitle() {
        val next = title.text.replace(space, " ").trim()
        if ((next.isEmpty() && !task.separator) || next == titleBase) return
        val base = titleBase
        titleBase = next
        val a = engine.edit(pid, Ops.title(tid, next, base), quiet = true)
        if (!a.applied && a.status != "unchanged") titleBase = base
    }

    suspend fun saveDetails() {
        if (fullText() == detailsBase) return
        val current = engine.state.value.project(pid)?.project?.find(tid)?.second ?: return
        val (theirs, lines) = Description.fields(current.description)
        // Already there, as a save that landed after the page saved its state leaves it.
        if (theirs == fullText()) {
            detailsBase = theirs
            descBase = current.description
            return
        }
        // Rewritten on another device while this one was typing: both texts stay, theirs first, for the user to settle.
        if (current.description != descBase && theirs != detailsBase && theirs.isNotBlank()) {
            val mine = fullText()
            val both = Description.keepBoth(theirs, mine)
            val shift = if (both.endsWith(mine.trimStart())) both.length - mine.length else 0
            show(both, (head.length + details.selection.end + shift).coerceIn(0, both.length))
            engine.say("Changed on another device: both texts kept")
        }
        val text = Description.join(fullText(), lines)
        val base = current.description
        val savedBase = descBase
        val savedDetails = detailsBase
        detailsBase = fullText()
        descBase = text
        val a = engine.edit(pid, Ops.description(tid, text, base), quiet = true)
        if (!a.applied && a.status != "unchanged") {
            descBase = savedBase
            detailsBase = savedDetails
        }
    }

    LaunchedEffect(title.text) {
        if (title.text.replace(space, " ").trim() != titleBase) {
            delay(800)
            saveTitle()
        }
    }
    LaunchedEffect(details.text) {
        if (fullText() != detailsBase) {
            delay(1000)
            saveDetails()
        }
    }
    LifecycleEventEffect(Lifecycle.Event.ON_PAUSE) {
        appScope.launch {
            saveTitle()
            saveDetails()
        }
    }

    fun edit(op: kotlinx.serialization.json.JsonObject, quiet: Boolean = true) {
        scope.launch { engine.edit(pid, op, quiet) }
    }

    fun followDescription() {
        engine.state.value.project(pid)?.project?.find(tid)?.second?.description?.let { descBase = it }
    }

    // Outlives the page: the picker's result can arrive as it closes.
    fun attach(take: (Images) -> List<Kept>) {
        appScope.launch(Dispatchers.Main) {
            try {
                val kept = withContext(Dispatchers.IO) { take(engine.images) }
                if (kept.isEmpty()) return@launch
                saveDetails()
                engine.attach(pid, tid, kept)
                followDescription()
                feedback.commit()
            } catch (e: ImageRefused) {
                feedback.reject()
                snackbar.showSnackbar(e.message.orEmpty())
            } catch (e: IOException) {
                feedback.reject()
                snackbar.showSnackbar("Can't read that image")
            }
        }
    }

    fun removeImage(ref: ImageRef) {
        scope.launch {
            saveDetails()
            val current = engine.state.value.project(pid)?.project?.find(tid)?.second ?: return@launch
            val (text, lines) = Description.fields(current.description)
            val line = lines.firstOrNull { it.contains("(${ref.target})") } ?: return@launch
            engine.edit(pid, Ops.description(tid, Description.join(text, lines - line), current.description), said = "Image removed")
            followDescription()
        }
    }

    val pickImages = rememberLauncherForActivityResult(ActivityResultContracts.PickMultipleVisualMedia()) { uris ->
        if (uris.isNotEmpty()) attach { images -> uris.map { images.take(context.contentResolver, it) } }
    }
    // Saved: the camera app can push this one out of memory.
    var photo by rememberSaveable { mutableStateOf<String?>(null) }
    val takePicture = rememberLauncherForActivityResult(ActivityResultContracts.TakePicture()) { taken ->
        val file = photo?.let(::File)
        photo = null
        if (taken && file != null) {
            attach { images -> listOf(images.take(context.contentResolver, Uri.fromFile(file), alt = "photo").also { file.delete() }) }
        } else {
            file?.delete()
        }
    }
    fun openCamera() {
        val file = File(context.cacheDir, "camera/${System.currentTimeMillis()}.jpg").apply { parentFile?.mkdirs() }
        photo = file.path
        try {
            takePicture.launch(FileProvider.getUriForFile(context, "${context.packageName}.files", file))
        } catch (_: ActivityNotFoundException) {
            photo = null
            scope.launch { snackbar.showSnackbar("No camera app on this phone") }
        }
    }

    val ancestors = generateSequence(cat.tasks.firstOrNull { it.id == task.parentId }) { a -> cat.tasks.firstOrNull { it.id == a.parentId } }
        .toList().asReversed()
    val at = cat.tasks.indexOf(task)
    val under = remember(cat, at) { if (task.separator) emptyList() else Board.under(cat, at) }
    val done = task.finished

    val bar = TopAppBarDefaults.pinnedScrollBehavior()
    SnackScaffold(
        modifier = Modifier.nestedScroll(bar.nestedScrollConnection).swallowTapsUnder(menus) { menu = "" },
        topBar = {
            TopAppBar(
                scrollBehavior = bar,
                navigationIcon = { IconButton(onClick = back) { Icon(Icons.Back, "Back") } },
                title = {
                    Box {
                        TextButton(onClick = { menu = "move" }) {
                            Text(cat.name, style = MaterialTheme.typography.titleMedium)
                            Icon(Icons.ExpandMore, null, Modifier.size(20.dp))
                        }
                        val top = listOf(Category("", Category.LOOSE_NAME, loose = true)).filter { !cat.loose || task.parentId != "" }
                        Picker(menu == "move", { menu = "" }, top + project.categories.filter { it.id != cat.id && !it.loose }, { it.name }, { c -> edit(Ops.move(tid, c.id), quiet = false) }, properties = menuProperties)
                    }
                },
                actions = {
                    if (!task.separator) {
                        ImageButton(
                            menu == "image",
                            { menu = if (it) "image" else "" },
                            onPick = { pickImages.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly)) },
                            onCamera = ::openCamera,
                            properties = menuProperties,
                        )
                    }
                    Box {
                        IconButton(onClick = { menu = "more" }) { Icon(Icons.More, "More") }
                        DropdownMenu(expanded = menu == "more", onDismissRequest = { menu = "" }, properties = menuProperties) {
                            if (!task.separator) {
                                DropdownMenuItem(
                                    text = { Text(if (task.note) "Turn into task" else "Turn into note") },
                                    leadingIcon = { Icon(if (task.note) Icons.Todo else Icons.Note, null) },
                                    onClick = {
                                        menu = ""
                                        scope.launch {
                                            saveTitle()
                                            saveDetails()
                                            engine.edit(pid, Ops.kind(tid, !task.note))
                                        }
                                    },
                                )
                            }
                            DropdownMenuItem(
                                text = { Text("Delete") },
                                leadingIcon = { Icon(Icons.Delete, null) },
                                onClick = {
                                    menu = ""
                                    scope.launch { engine.edit(pid, Ops.delete(tid)) }
                                },
                            )
                        }
                    }
                },
            )
        },
        floatingActionButton = {
            if (!task.line && !WindowInsets.isImeVisible) {
                val label = if (done) "Mark todo" else "Mark done"
                ExtendedFloatingActionButton(
                    text = { Text(label) },
                    icon = { Icon(if (done) Icons.Todo else Icons.Check, null) },
                    modifier = Modifier.semantics { contentDescription = label },
                    onClick = {
                        scope.launch {
                            val a = engine.edit(pid, Ops.status(tid, if (done) Status.TODO else Status.COMPLETED))
                            if (a.applied && !done) feedback.commit()
                        }
                    },
                )
            }
        },
    ) { pad ->
        val titleFocus = remember { FocusRequester() }
        val detailsFocus = remember { FocusRequester() }
        val cursor = remember { BringIntoViewRequester() }
        val density = LocalDensity.current
        val padTop = with(density) { DETAILS_PAD.toPx() }
        // The description laid out as its field lays it out, which Material's field doesn't hand out with a TextFieldValue.
        val measurer = rememberTextMeasurer()
        val bodyStyle = MaterialTheme.typography.bodyLarge
        var fieldWidth by remember { mutableIntStateOf(0) }
        val markdownStyles = rememberEditorStyles()
        val markdown = rememberMarkdownTransformation()
        val layout = remember(details.text, fieldWidth, bodyStyle, markdownStyles) {
            val width = fieldWidth - 2 * padTop.toInt()
            if (width <= 0) null else measurer.measure(highlight(details.text, markdownStyles), bodyStyle, constraints = Constraints(maxWidth = width))
        }
        val laidOut by rememberUpdatedState(layout)
        // Where the user reads away from the cursor: the description's line at the screen's top, by its offset, and how far into it; -1 off the description.
        var readingAt by rememberSaveable(tid) { mutableIntStateOf(-1) }
        var readingInto by rememberSaveable(tid) { mutableFloatStateOf(0f) }
        LaunchedEffect(Unit) {
            snapshotFlow { Triple(scroll.value, laidOut, followCursor) }.collect { (y, l, follow) ->
                if (follow || l == null) return@collect
                val at = y - anchor.top
                if (at < 0 || at >= l.size.height) {
                    readingAt = -1
                    return@collect
                }
                val line = l.getLineForVerticalPosition(at)
                readingAt = l.getLineStart(line)
                readingInto = at - l.getLineTop(line)
            }
        }
        // The cursor's line, with a line's room around it: the field is taller than the screen when the text is long.
        suspend fun showCursor() {
            val l = laidOut ?: return
            if (!editingDetails || !followCursor) return
            val r = l.getCursorRect(details.selection.end.coerceAtMost(l.layoutInput.text.length))
            val room = r.height
            cursor.bringIntoView(Rect(0f, r.top + padTop - room, r.right, r.bottom + padTop + room))
        }
        // Back from another app or window, or the keyboard come or gone: the cursor, not the field's top, is what comes into view.
        LifecycleEventEffect(Lifecycle.Event.ON_RESUME) { scope.launch { showCursor() } }
        val windowFocused = LocalWindowInfo.current.isWindowFocused
        LaunchedEffect(windowFocused) { if (windowFocused) showCursor() }
        LaunchedEffect(details.selection) { showCursor() }
        val ime = WindowInsets.ime
        LaunchedEffect(Unit) {
            snapshotFlow { ime.getBottom(density) }.debounce(150).collect { showCursor() }
        }
        LaunchedEffect(scroll) {
            scroll.interactionSource.interactions.collect { if (it is DragInteraction.Start) followCursor = false }
        }
        // A tap in the description types there, even on the cursor's own spot: the page follows the cursor again.
        val detailsTaps = remember { MutableInteractionSource() }
        LaunchedEffect(detailsTaps) {
            detailsTaps.interactions.collect { if (it is PressInteraction.Release) followCursor = true }
        }
        LaunchedEffect(Unit) {
            val px = scroll.value
            val at = readingAt
            val into = readingInto
            when (editing) {
                "title" -> titleFocus.requestFocus()
                "details" -> detailsFocus.requestFocus()
                else -> return@LaunchedEffect
            }
            if (followCursor) return@LaunchedEffect
            // The field brings its own cursor into view as it takes the focus back: the lines being read go back over it.
            val l = snapshotFlow { laidOut }.filterNotNull().first()
            withFrameNanos {}
            val y = if (at < 0) px else (anchor.top + l.getLineTop(l.getLineForOffset(at.coerceAtMost(l.layoutInput.text.length))) + into).roundToInt()
            scroll.scrollTo(y)
        }
        LaunchedEffect(tapped) {
            if (!tapped) return@LaunchedEffect
            followCursor = true
            detailsFocus.requestFocus()
        }
        // A description replaced from elsewhere keeps what was under the eye in place.
        LaunchedEffect(layout) {
            val l = layout ?: return@LaunchedEffect
            anchor.settle(l, scroll)
        }
        val viewport = remember { intArrayOf(0) }
        Column(Modifier.fillMaxSize().padding(pad).consumeWindowInsets(pad).imePadding()) {
        Column(
            Modifier
                .weight(1f)
                .fillMaxWidth()
                .layout { m, c ->
                    viewport[0] = c.maxHeight
                    val p = m.measure(c)
                    layout(p.width, p.height) { p.place(0, 0) }
                }
                .verticalScroll(scroll)
                // Never shorter than where the page stands plus the screen: the keyboard going down leaves the lines in place.
                .layout { m, c ->
                    val p = m.measure(c)
                    layout(p.width, maxOf(p.height, scroll.value + viewport[0])) { p.place(0, 0) }
                },
        ) {
            if (ancestors.isNotEmpty()) Breadcrumb(ancestors) { open(TaskKey(pid, it)) }
            TextField(
                title,
                {
                    if (it.text != title.text || it.selection != title.selection) followCursor = true
                    title = it.copy(text = it.text.oneLine())
                },
                modifier = Modifier
                    .fillMaxWidth()
                    .focusRequester(titleFocus)
                    .onEnter { focus.clearFocus() }
                    .letGoWithKeyboard()
                    .onFocusChanged {
                        val was = editingTitle
                        editingTitle = it.isFocused
                        if (it.isFocused) {
                            editing = "title"
                            return@onFocusChanged
                        }
                        if (was && lifecycle.currentState != Lifecycle.State.DESTROYED) editing = ""
                        if (title.text.replace(space, " ").trim() == titleBase) adoptTitle() else scope.launch { saveTitle() }
                    },
                placeholder = { Text(if (task.separator) "Separator label" else if (task.note) "Note" else "Title") },
                textStyle = MaterialTheme.typography.headlineSmall.copy(textDecoration = if (done) TextDecoration.LineThrough else null),
                colors = plainFieldColors(),
                keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences, imeAction = ImeAction.Done),
            )
            val reading = !task.separator && !tapped && !editingDetails && editing != "details" && details.text.isNotBlank()
            // The cursor goes to the end of the line tapped when the render kept every line, else to the end of the run tapped.
            fun startEditing(at: Int) {
                tapped = true
                show(details.text, at)
            }
            if (reading) {
                DescriptionRead(
                    details.text,
                    Modifier
                        .fillMaxWidth()
                        .testTag("description-read")
                        .semantics(mergeDescendants = true) { onClick("Edit description") { startEditing(details.text.length); true } },
                    pad = PaddingValues(DETAILS_PAD),
                    onTap = ::startEditing,
                )
            }
            if (!task.separator && !reading) {
                if (head.isNotEmpty()) {
                    DescriptionRead(
                        head.removeSuffix("\n"),
                        Modifier.fillMaxWidth().testTag("description-head"),
                        pad = PaddingValues(start = DETAILS_PAD, top = DETAILS_PAD, end = DETAILS_PAD),
                        onTap = { show(fullText(), it) },
                    )
                }
                TextField(
                    details,
                    {
                        val next = markdownChange(details, it)
                        if (next.text != details.text || next.selection != details.selection) followCursor = true
                        details = next
                    },
                    modifier = Modifier
                        .fillMaxWidth()
                        .heightIn(max = with(density) { MAX_FIELD.toDp() })
                        .markdownKeys({ details }, { details = it })
                        .bringIntoViewRequester(cursor)
                        .then(IgnoreOwnScrollElement)
                        .focusRequester(detailsFocus)
                        .letGoWithKeyboard()
                        .onGloballyPositioned {
                            anchor.top = it.positionInParent().y + padTop
                            fieldWidth = it.size.width
                        }
                        .onFocusChanged {
                            val was = editingDetails
                            editingDetails = it.isFocused
                            if (it.isFocused) {
                                editing = "details"
                                return@onFocusChanged
                            }
                            // Not as the field attaches or the page goes: the page saves its state after, and a recreated one refocuses the field.
                            if (was && lifecycle.currentState != Lifecycle.State.DESTROYED) editing = ""
                            if (was) tapped = false
                            if (was && lifecycle.currentState != Lifecycle.State.DESTROYED && (head.isNotEmpty() || tail.isNotEmpty())) {
                                val at = head.length + details.selection.end
                                val text = fullText()
                                head = ""
                                tail = ""
                                details = TextFieldValue(text, TextRange(at))
                            }
                            if (fullText() == detailsBase) adoptDetails() else scope.launch { saveDetails() }
                        },
                    placeholder = { Text("Add a description") },
                    interactionSource = detailsTaps,
                    textStyle = bodyStyle,
                    colors = plainFieldColors(),
                    visualTransformation = markdown,
                    keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences),
                )
                if (tail.isNotEmpty()) {
                    DescriptionRead(
                        tail.removePrefix("\n"),
                        Modifier.fillMaxWidth(),
                        pad = PaddingValues(start = DETAILS_PAD, bottom = DETAILS_PAD, end = DETAILS_PAD),
                        onTap = { show(fullText(), head.length + details.text.length + 1 + it) },
                    )
                }
                val refs = Description.refs(task.description)
                if (refs.isNotEmpty()) {
                    Thumbnails(refs, onOpen = { open(ViewerKey(pid, tid, it)) }, onRemove = ::removeImage)
                }
            }
            Properties(task, menu, { menu = it }, menuProperties, ::edit)
            if (!task.separator) {
                Subtasks(pid, cat.id, task, under, open)
            }
            Spacer(Modifier.height(120.dp))
        }
        if (editingDetails && !task.separator) FormatBar(details, { details = it })
        }
    }
}

// The tap that closes a menu left unfocusable lands on the page too: it ends here.
private fun Modifier.swallowTapsUnder(menus: SheetMenus, close: () -> Unit) = pointerInput(menus) {
    awaitEachGesture {
        val down = awaitFirstDown(requireUnconsumed = false, pass = PointerEventPass.Initial)
        if (!menus.open && menus.closedAt < down.uptimeMillis) return@awaitEachGesture
        close()
        down.consume()
        do {
            val event = awaitPointerEvent(PointerEventPass.Initial)
            event.changes.forEach { it.consume() }
        } while (event.changes.any { it.pressed })
    }
}

// The fields that are set as chips, then one small button for each of the others; a separator or a note has its tag alone.
@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun Properties(
    task: Task,
    menu: String,
    setMenu: (String) -> Unit,
    properties: PopupProperties,
    edit: (kotlinx.serialization.json.JsonObject, Boolean) -> Unit,
) {
    val id = task.id
    val statusSet = task.status == Status.IN_PROGRESS || task.status == Status.CANCELLED
    val muted = MaterialTheme.colorScheme.onSurfaceVariant
    @Composable
    fun Field(key: String, chip: @Composable (() -> Unit) -> Unit) {
        Box {
            chip { setMenu(key) }
            when (key) {
                "status" -> Picker(menu == key, { setMenu("") }, Status.all, Status::label, { edit(Ops.status(id, it), false) }, leading = { Icon(Icons.status(it), null) }, properties = properties)
                "priority" -> Picker(menu == key, { setMenu("") }, Priority.all, Priority::label, { edit(Ops.priority(id, it), true) }, leading = { Icon(Icons.priority(it), null) }, properties = properties)
                "tag" -> Picker(menu == key, { setMenu("") }, Tags.all + "", Tags::label, { edit(Ops.tag(id, it), true) }, leading = { if (it != "") TagDot(it) }, properties = properties)
            }
        }
    }
    FlowRow(
        Modifier.padding(start = 16.dp, end = 12.dp, top = 4.dp, bottom = 4.dp),
        horizontalArrangement = Arrangement.spacedBy(8.dp),
        verticalArrangement = Arrangement.spacedBy(4.dp),
        itemVerticalAlignment = Alignment.CenterVertically,
    ) {
        val line = task.line
        if (statusSet && !line) Field("status") { MarkChip(Status.label(task.status), icon = Icons.status(task.status), onClick = it) }
        if (!line) Field("priority") { PriorityChip(task.priority, task.finished, onClick = it) }
        // Named until it is set: a palette alone doesn't say it colours the task.
        Field("tag") {
            if (task.tagColor == "") MarkChip("Colour", icon = Icons.Palette, onClick = it) else MarkChip(Tags.label(task.tagColor), tag = task.tagColor, onClick = it)
        }
        if (line) return@FlowRow
        if (!statusSet) Field("status") { IconButton(onClick = it) { Icon(Icons.status(task.status), "Status: ${Status.label(task.status)}", tint = muted) } }
    }
}

@Composable
private fun ImageButton(open: Boolean, setOpen: (Boolean) -> Unit, onPick: () -> Unit, onCamera: () -> Unit, properties: PopupProperties) {
    Box {
        IconButton(onClick = { setOpen(true) }) { Icon(Icons.AddPhoto, "Add an image") }
        DropdownMenu(expanded = open, onDismissRequest = { setOpen(false) }, properties = properties) {
            DropdownMenuItem(
                text = { Text("Choose a photo") },
                leadingIcon = { Icon(Icons.Image, null) },
                onClick = {
                    setOpen(false)
                    onPick()
                },
            )
            DropdownMenuItem(
                text = { Text("Take a photo") },
                leadingIcon = { Icon(Icons.Camera, null) },
                onClick = {
                    setOpen(false)
                    onCamera()
                },
            )
        }
    }
}

@Composable
private fun Subtasks(pid: String, cat: String, task: Task, under: List<Row>, open: (NavKey) -> Unit) {
    val engine = LocalEngine.current
    val scope = rememberCoroutineScope()
    Column(Modifier.padding(top = 8.dp)) {
        for (r in under) {
            TaskRow(
                r,
                onCycle = { scope.launch { engine.edit(pid, Ops.cycle(r.task.id), quiet = Status.next(r.task.status) != Status.COMPLETED) } },
                onOpen = { open(TaskKey(pid, r.task.id)) },
            )
        }
        AddUnder(pid, "Add a subtask", { Icon(Icons.Subtask, null, tint = MaterialTheme.colorScheme.onSurfaceVariant) }) { Ops.add(cat, it, parent = task.id) }
        AddUnder(pid, "Add a note", {
            Box(Modifier.size(width = 10.dp, height = 2.dp).background(MaterialTheme.colorScheme.onSurfaceVariant, CircleShape))
        }) { Ops.noteUnder(task.id, it) }
    }
}

// The rows this one sits under, outermost first; a tap opens one.
@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun Breadcrumb(ancestors: List<Task>, onOpen: (String) -> Unit) {
    FlowRow(Modifier.padding(horizontal = 4.dp)) {
        ancestors.forEachIndexed { i, a ->
            if (i > 0) {
                Text(
                    "›",
                    style = MaterialTheme.typography.labelLarge,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(vertical = 8.dp),
                )
            }
            Text(
                a.title,
                style = MaterialTheme.typography.labelLarge,
                color = MaterialTheme.colorScheme.primary,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier
                    .clickable { onOpen(a.id) }
                    .padding(horizontal = 12.dp, vertical = 8.dp),
            )
        }
    }
}

// Leaving the field or the page adds what it holds, with its Undo; a refused add gives the text back.
@Composable
private fun AddUnder(pid: String, hint: String, icon: @Composable () -> Unit, op: (String) -> JsonObject) {
    val engine = LocalEngine.current
    val appScope = LocalAppScope.current
    val feedback = rememberFeedback()
    var text by rememberSaveable { mutableStateOf("") }
    fun add(quiet: Boolean) {
        val t = text.replace(space, " ").trim()
        if (t.isEmpty()) return
        text = ""
        appScope.launch(Dispatchers.Main) {
            if (engine.edit(pid, op(t), quiet = quiet).applied) {
                feedback.commit()
            } else {
                if (text.isEmpty()) text = t
                feedback.reject()
            }
        }
    }
    LifecycleEventEffect(Lifecycle.Event.ON_PAUSE) { add(quiet = false) }
    Row(Modifier.padding(start = 4.dp, end = 16.dp), verticalAlignment = Alignment.Top) {
        Box(Modifier.size(48.dp), contentAlignment = Alignment.Center) { icon() }
        val style = MaterialTheme.typography.bodyLarge.copy(color = MaterialTheme.colorScheme.onSurface)
        // A TextField's own 16dp inset would put this text past the subtasks' titles.
        BasicTextField(
            text,
            { text = it.oneLine() },
            modifier = Modifier.weight(1f).padding(vertical = 12.dp).onEnter { add(quiet = true) }.letGoWithKeyboard().onFocusChanged { if (!it.isFocused) add(quiet = false) },
            textStyle = style,
            cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
            decorationBox = { field ->
                Box {
                    if (text.isEmpty()) Text(hint, style = style, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    field()
                }
            },
            maxLines = TITLE_LINES,
            keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences, imeAction = ImeAction.Done),
            keyboardActions = KeyboardActions(onDone = { add(quiet = true) }),
        )
    }
}
