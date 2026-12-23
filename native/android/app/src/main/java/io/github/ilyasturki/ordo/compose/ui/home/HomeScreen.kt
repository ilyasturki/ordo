package io.github.ilyasturki.ordo.compose.ui.home

import androidx.activity.compose.BackHandler
import androidx.compose.animation.animateColorAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.pager.HorizontalPager
import androidx.compose.foundation.pager.PagerState
import androidx.compose.foundation.pager.rememberPagerState
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.DrawerValue
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.ModalNavigationDrawer
import androidx.compose.material3.rememberDrawerState
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.PrimaryScrollableTabRow
import androidx.compose.material3.SearchBarDefaults
import androidx.compose.material3.TabIndicatorScope
import androidx.compose.material3.TabRowDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TextField
import androidx.compose.material3.TextFieldDefaults
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.material3.FilterChip
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.saveable.Saver
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.input.pointer.PointerEventPass
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.lerp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import io.github.ilyasturki.ordo.compose.model.Board
import io.github.ilyasturki.ordo.compose.model.Filter
import io.github.ilyasturki.ordo.compose.model.Ops
import io.github.ilyasturki.ordo.compose.sync.Entry
import io.github.ilyasturki.ordo.compose.sync.OTHER
import io.github.ilyasturki.ordo.compose.sync.projectGroups
import io.github.ilyasturki.ordo.compose.sync.shownWorkspace
import io.github.ilyasturki.ordo.compose.sync.tabsOf
import io.github.ilyasturki.ordo.compose.sync.workspaces
import io.github.ilyasturki.ordo.compose.ui.CategoriesKey
import io.github.ilyasturki.ordo.compose.ui.Icons
import io.github.ilyasturki.ordo.compose.ui.LocalEngine
import io.github.ilyasturki.ordo.compose.ui.Jump
import io.github.ilyasturki.ordo.compose.ui.LocalJump
import io.github.ilyasturki.ordo.compose.ui.NavKey
import io.github.ilyasturki.ordo.compose.ui.SettingsKey
import io.github.ilyasturki.ordo.compose.ui.SignInKey
import io.github.ilyasturki.ordo.compose.ui.SnackScaffold
import io.github.ilyasturki.ordo.compose.ui.TaskKey
import io.github.ilyasturki.ordo.compose.ui.rememberFeedback
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.filterNotNull
import kotlinx.coroutines.flow.drop
import kotlinx.coroutines.flow.filterNotNull
import kotlinx.coroutines.launch
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import kotlin.math.abs
import kotlin.math.max

@Serializable
private sealed interface HomeSheet {
    @Serializable
    data class Add(val pid: String, val cat: String) : HomeSheet
    @Serializable
    data class Filters(val pid: String) : HomeSheet
    @Serializable
    data class ProjectMenu(val pid: String) : HomeSheet
    @Serializable
    data class Group(val pid: String) : HomeSheet
    @Serializable
    data class OfCategory(val pid: String, val sheet: CategorySheet) : HomeSheet
    @Serializable
    data object NewProject : HomeSheet
    @Serializable
    data object Sync : HomeSheet
}

// Saved as JSON: a sheet and what it holds come back after a rotation.
private val sheetSaver = Saver<HomeSheet?, String>(
    save = { it?.let { s -> Json.encodeToString(HomeSheet.serializer(), s) } },
    restore = { Json.decodeFromString(HomeSheet.serializer(), it) },
)

private sealed interface Confirm {
    data class DeleteProject(val pid: String) : Confirm
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun HomeScreen(open: (NavKey) -> Unit) {
    val engine = LocalEngine.current
    val state by engine.state.collectAsStateWithLifecycle()
    val all = state.projects
    val workspace = shownWorkspace(all, state.prefs.current, state.prefs.workspace)
    val projects = tabsOf(all, workspace)
    val scope = rememberCoroutineScope()
    val drawer = rememberDrawerState(DrawerValue.Closed)
    LaunchedEffect(workspace) { engine.followWorkspace() }
    val feedback = rememberFeedback()
    var sheet by rememberSaveable(stateSaver = sheetSaver) { mutableStateOf<HomeSheet?>(null) }
    var adding by remember { mutableStateOf(false) }
    var confirm by remember { mutableStateOf<Confirm?>(null) }
    // Saved: a task opened from the results comes back to them.
    var searching by rememberSaveable { mutableStateOf(false) }
    var query by rememberSaveable { mutableStateOf("") }
    val closeSearch = {
        searching = false
        query = ""
    }
    BackHandler(searching, closeSearch)
    BackHandler(drawer.isOpen) { scope.launch { drawer.close() } }
    val uis = remember { mutableStateMapOf<String, ListUi>() }
    val focus = remember { mutableStateMapOf<String, String?>() }
    val jumps = LocalJump.current
    val landing = remember { mutableStateMapOf<String, String>() }
    // The row a sheet just added, brought into sight once the list has it.
    val added = remember { mutableStateMapOf<String, String>() }
    var lastLine by rememberSaveable { mutableStateOf("") }
    // The first note each overview has on screen.
    val sighted = remember { mutableMapOf<String, String>() }
    val scrolled = remember { mutableStateMapOf<String, Boolean>() }

    val pager = rememberPagerState(initialPage = projects.indexOfFirst { it.id == state.prefs.current }.coerceAtLeast(0)) { projects.size }
    val current = projects.getOrNull(pager.currentPage.coerceAtMost(projects.lastIndex))
    BackHandler(!searching && !drawer.isOpen && current != null && current.id in state.prefs.overview) {
        current?.let { scope.launch { engine.setOverview(it.id, false) } }
    }
    val latest by rememberUpdatedState(projects)
    fun filterOf(e: Entry): Filter = (state.views[e.id]?.filter ?: Filter.NONE).pruned(e.project)
    fun targetOf(e: Entry) = Board.target(e.project, filterOf(e), focus[e.id])

    LaunchedEffect(projects.map { it.id }, state.prefs.current) {
        val i = projects.indexOfFirst { it.id == state.prefs.current }
        if (i >= 0 && i != pager.currentPage) pager.scrollToPage(i)
    }
    LaunchedEffect(pager) {
        // The page's key, not its index: tabs that reorder under a still page move the index and not the project.
        snapshotFlow { pager.layoutInfo.visiblePagesInfo.firstOrNull { it.index == pager.settledPage }?.key as? String }
            .filterNotNull().distinctUntilChanged().drop(1).collect { id ->
            uis.keys.filter { it != id }.forEach(uis::remove)
            if (id != engine.state.value.prefs.current) {
                feedback.tick()
                engine.setCurrent(id)
            }
        }
    }

    // A new top-level note lands above the one in sight, or above the run of top-level rows in sight.
    fun newNote(e: Entry): HomeSheet {
        val before = if (e.id in state.prefs.overview && !searching) {
            sighted[e.id]
        } else {
            targetOf(e)?.let { if (it.loose) it.tasks.first().id else it.id }
        }
        return HomeSheet.OfCategory(e.id, CategorySheet.New(before.orEmpty()))
    }

    // Each kind in the focused category, a note refused as the header's sheet refuses one the filter would hide.
    fun sheetFor(e: Entry, kind: AddKind): HomeSheet? {
        val cat = targetOf(e)
        return when (kind) {
            AddKind.TASK -> HomeSheet.Add(e.id, cat?.id.orEmpty())
            AddKind.NOTE -> when {
                cat == null -> null
                !Board.noteShows(cat, filterOf(e), Board.lineAfter(cat, lastLine)) -> {
                    feedback.reject()
                    engine.say("Clear the filter to add a note here")
                    null
                }
                else -> HomeSheet.OfCategory(e.id, CategorySheet.NewNote(cat.id))
            }
            AddKind.SEPARATOR -> cat?.let { HomeSheet.OfCategory(e.id, CategorySheet.NewSeparator(it.id)) }
            AddKind.CATEGORY -> newNote(e)
            AddKind.PROJECT -> HomeSheet.NewProject
        }
    }

    // As the TUI's add does: what just went into a folded category stays in sight.
    suspend fun reveal(e: Entry, cat: String) {
        engine.setFolded(e.id, cat, false)
    }

    // Held while the page is on top, and taken as the list comes back.
    LaunchedEffect(jumps) {
        jumps.filterNotNull().collect { j ->
            jumps.value = null
            val e = latest.firstOrNull { it.id == j.pid } ?: return@collect
            closeSearch()
            if (j.pid != engine.state.value.prefs.current) engine.setCurrent(j.pid)
            reveal(e, j.cat)
            focus[j.pid] = j.cat
            landing[j.pid] = j.cat
        }
    }

    // M3's on-scroll container colour, read from the page in sight: a bar's own scroll behaviour would carry one page's scroll to the next.
    val scrolledUnder = current != null && !searching && scrolled[current.id] == true
    val barColor by animateColorAsState(
        if (scrolledUnder) MaterialTheme.colorScheme.surfaceContainer else MaterialTheme.colorScheme.surface,
        MaterialTheme.motionScheme.defaultEffectsSpec(),
        label = "bar",
    )
    ModalNavigationDrawer(
        drawerContent = {
            WorkspaceDrawer(
                drawer.currentValue == DrawerValue.Open || drawer.targetValue == DrawerValue.Open || drawer.isAnimationRunning,
                all,
                workspace,
                state.prefs.current,
                onWorkspace = { scope.launch { engine.setWorkspace(it) } },
                onProject = {
                    scope.launch {
                        engine.setCurrent(it.id)
                        drawer.close()
                    }
                },
                onMenu = { sheet = HomeSheet.ProjectMenu(it.id) },
                onNew = {
                    scope.launch { drawer.close() }
                    sheet = HomeSheet.NewProject
                },
            )
        },
        drawerState = drawer,
        gesturesEnabled = drawer.isOpen,
    ) {
        SnackScaffold(
            topBar = {
                Column(Modifier.background(barColor).statusBarsPadding()) {
                    if (searching && current != null) {
                        ProjectSearchBar(current.name, query, { query = it }, closeSearch)
                    } else {
                        TopAppBar(
                            colors = TopAppBarDefaults.topAppBarColors(containerColor = Color.Transparent),
                            navigationIcon = {
                                IconButton(onClick = { scope.launch { drawer.open() } }) {
                                    Icon(Icons.Menu, "Workspaces and projects", tint = MaterialTheme.colorScheme.onSurfaceVariant)
                                }
                            },
                            title = {
                                Text(
                                    current?.let { targetOf(it) }?.name.orEmpty(),
                                    modifier = Modifier.testTag("focus"),
                                    maxLines = 1,
                                    overflow = TextOverflow.Ellipsis,
                                )
                            },
                            actions = {
                                if (state.trouble != null) {
                                    IconButton(onClick = { sheet = HomeSheet.Sync }) {
                                        Icon(Icons.CloudOff, "Not synced", tint = MaterialTheme.colorScheme.error)
                                    }
                                }
                                if (current != null) {
                                    val filter = filterOf(current)
                                    IconButton(onClick = { searching = true }) {
                                        Icon(Icons.Search, "Search", tint = MaterialTheme.colorScheme.onSurfaceVariant)
                                    }
                                    IconButton(onClick = { sheet = HomeSheet.Filters(current.id) }) {
                                        when {
                                            filter.active -> Icon(Icons.Filter, "Filter, on", tint = MaterialTheme.colorScheme.primary)
                                            filter.hasValues -> Icon(Icons.FilterOff, "Filter, off", tint = MaterialTheme.colorScheme.onSurfaceVariant)
                                            else -> Icon(Icons.Filter, "Filter", tint = MaterialTheme.colorScheme.onSurfaceVariant)
                                        }
                                    }
                                }
                                HomeMenu(
                                    current,
                                    onRename = { sheet = HomeSheet.ProjectMenu(it) },
                                    onGroup = { sheet = HomeSheet.Group(it) },
                                    onPin = { e -> scope.launch { engine.edit(e.id, Ops.projectPin(!e.project.pinned), quiet = true) } },
                                    onReverse = { e -> scope.launch { engine.edit(e.id, Ops.categoryReverse(e.project.reversedCategories())) } },
                                    onNewCategory = { pid -> all.firstOrNull { it.id == pid }?.let { sheet = newNote(it) } },
                                    onCategories = { open(CategoriesKey(it)) },
                                    onOverview = { e -> scope.launch { engine.setOverview(e.id, e.id !in state.prefs.overview) } },
                                    overview = current?.id in state.prefs.overview,
                                    onDelete = { confirm = Confirm.DeleteProject(it) },
                                    onSettings = { open(SettingsKey) },
                                )
                            },
                        )
                        PrimaryScrollableTabRow(
                            selectedTabIndex = pager.currentPage.coerceIn(0, projects.lastIndex.coerceAtLeast(0)),
                            containerColor = Color.Transparent,
                            edgePadding = 4.dp,
                            divider = {},
                            indicator = { PagerIndicator(pager, projects.size) },
                            minTabWidth = 0.dp,
                        ) {
                            projects.forEachIndexed { i, p ->
                                ProjectTab(
                                    p.name,
                                    selected = i == pager.currentPage,
                                    pinned = p.project.pinned,
                                    onClick = {
                                        if (i == pager.currentPage) sheet = HomeSheet.ProjectMenu(p.id)
                                        else scope.launch { pager.animateScrollToPage(i) }
                                    },
                                    onLongClick = {
                                        scope.launch {
                                            if (i != pager.currentPage) pager.scrollToPage(i)
                                            open(CategoriesKey(p.id))
                                        }
                                    },
                                )
                            }
                            NewProjectTab { sheet = HomeSheet.NewProject }
                        }
                    }
                }
            },
            floatingActionButton = {
                if (!searching && current != null) {
                    val empty = current.project.categories.isEmpty()
                    AddButton(
                        "Add a task",
                        if (empty) listOf(AddKind.PROJECT, AddKind.CATEGORY, AddKind.TASK) else AddKind.entries.reversed(),
                        adding,
                        onOpen = { adding = it },
                        onTap = { sheet = HomeSheet.Add(current.id, targetOf(current)?.id.orEmpty()) },
                        onPick = { kind -> sheet = sheetFor(current, kind) },
                    )
                }
            },
        ) { pad ->
            if (projects.isEmpty()) {
                val waiting = state.lastSync == 0L
                when {
                    waiting && state.error != "" -> EmptyState("Can't load your projects yet: ${state.error}", Modifier.padding(pad), action = "Retry") { scope.launch { engine.sync() } }
                    waiting -> EmptyState("Loading your projects…", Modifier.padding(pad))
                    else -> EmptyState("No projects yet", Modifier.padding(pad), action = "New project") { sheet = HomeSheet.NewProject }
                }
            } else {
                HorizontalPager(
                    state = pager,
                    key = { latest.getOrNull(it)?.id ?: it },
                    modifier = Modifier.fillMaxSize().padding(top = pad.calculateTopPadding()).then(if (searching) Modifier.imePadding() else Modifier),
                    beyondViewportPageCount = 1,
                    userScrollEnabled = !searching,
                ) { page ->
                    val entry = projects.getOrNull(page) ?: return@HorizontalPager
                    if (entry.id in state.prefs.overview && !searching && entry.project.categories.isNotEmpty()) {
                        OverviewPage(
                            pid = entry.id,
                            project = entry.project,
                            filter = filterOf(entry),
                            onOpen = { open(TaskKey(entry.id, it)) },
                            onList = { cat ->
                                scope.launch { engine.setOverview(entry.id, false) }
                                jumps.value = Jump(entry.id, cat)
                            },
                            onSight = { sighted[entry.id] = it },
                        )
                        return@HorizontalPager
                    }
                    Box(Modifier.pinchIn { scope.launch { engine.setOverview(entry.id, true) } }) {
                    ProjectList(
                        entry = entry,
                        filter = filterOf(entry),
                        folds = state.views[entry.id]?.folds.orEmpty(),
                        ui = uis[entry.id] ?: NoUi,
                        onUi = { uis[entry.id] = it },
                        onOpen = { open(TaskKey(entry.id, it)) },
                        onHeader = { sheet = HomeSheet.OfCategory(entry.id, CategorySheet.Menu(it.id)) },
                        onCategories = { open(CategoriesKey(entry.id)) },
                        onNewTask = { sheet = HomeSheet.Add(entry.id, "") },
                        onNewCategory = { sheet = newNote(entry) },
                        onFocus = { focus[entry.id] = it },
                        onScrolled = { scrolled[entry.id] = it },
                        jump = landing[entry.id],
                        onJumped = { landing.remove(entry.id) },
                        added = added[entry.id],
                        onShown = { added.remove(entry.id) },
                        query = query,
                    )
                    }
                }
            }
            // A touch anywhere on the list closes the + menu, and only that.
            if (adding) {
                Box(
                    Modifier.fillMaxSize().pointerInput(Unit) {
                        awaitEachGesture {
                            awaitFirstDown(pass = PointerEventPass.Initial).consume()
                            adding = false
                        }
                    },
                )
            }
        }
    }

    fun entry(pid: String): Entry? = all.firstOrNull { it.id == pid }

    when (val s = sheet) {
        null -> {}
        is HomeSheet.Add -> entry(s.pid)?.let { e ->
            AddSheet(e, filterOf(e), s.cat, onDismiss = { sheet = null }) { cat, row ->
                if (cat == "") added[e.id] = row else scope.launch { reveal(e, cat) }
            }
        }
        is HomeSheet.Filters -> entry(s.pid)?.let { e ->
            FilterSheet(e.project, filterOf(e), onChange = { f ->
                uis.remove(e.id)
                scope.launch { engine.setFilter(e.id, f) }
            }, onDismiss = { sheet = null })
        }
        is HomeSheet.ProjectMenu -> entry(s.pid)?.let { e ->
            NameSheet(e.name, "Project name", "Rename", onDismiss = { sheet = null }, onDone = { name, quiet ->
                name == e.name || engine.edit(e.id, Ops.projectRename(name), quiet = quiet).applied
            }) { leave ->
                SheetAction(Icons.Pin, if (e.project.pinned) "Unpin" else "Pin") {
                    leave {
                        sheet = null
                        feedback.commit()
                        scope.launch { engine.edit(e.id, Ops.projectPin(!e.project.pinned), quiet = true) }
                    }
                }
                SheetAction(Icons.Group, "Workspace") { leave { sheet = HomeSheet.Group(e.id) } }
                SheetAction(Icons.NewFolder, "New top-level note") { leave { sheet = newNote(e) } }
                SheetAction(Icons.Delete, "Delete project", danger = true) {
                    sheet = null
                    confirm = Confirm.DeleteProject(e.id)
                }
            }
        }
        is HomeSheet.Group -> entry(s.pid)?.let { e ->
            val group = e.project.group
            NameSheet(group, "Workspace", "Set", onDismiss = { sheet = null }, blankAllowed = true, onDone = { name, _ ->
                name == group || engine.edit(e.id, Ops.projectGroup(name), quiet = true).applied
            }) {
                GroupChoices(projectGroups(all), group) { pick ->
                    sheet = null
                    if (pick != group) scope.launch { engine.edit(e.id, Ops.projectGroup(pick), quiet = true) }
                }
            }
        }
        is HomeSheet.OfCategory -> entry(s.pid)?.let { e ->
            CategorySheets(e, filterOf(e), s.sheet, lastLine, onAdded = { id ->
                lastLine = id
                added[e.id] = id
            }, onNewNote = { id ->
                focus[e.id] = id
                landing[e.id] = id
            }) { next -> sheet = next?.let { HomeSheet.OfCategory(e.id, it) } }
        }
        HomeSheet.NewProject -> NameSheet("", "New project", "Add", onDismiss = { sheet = null }, onDone = { name, _ ->
            val pid = engine.createProject(name, workspaces(all).firstOrNull { it.key == workspace }?.takeIf { it.key != "" }?.name.orEmpty())
            if (pid != null) {
                feedback.commit()
                engine.setCurrent(pid)
            }
            pid != null
        })
        HomeSheet.Sync -> SyncSheet(
            state,
            onRetry = { scope.launch { engine.sync() } },
            onSignIn = {
                sheet = null
                open(SignInKey)
            },
            onDismiss = { sheet = null },
        )
    }

    when (val c = confirm) {
        null -> {}
        is Confirm.DeleteProject -> entry(c.pid)?.let { e ->
            ConfirmDialog("Delete project “${e.name}”?", "Its ${e.project.rowCount} tasks go too. This can't be undone.", "Delete", { confirm = null }) {
                val wasCurrent = current?.id == e.id
                scope.launch {
                    if (engine.edit(e.id, Ops.projectDelete()).applied && wasCurrent) {
                        val left = engine.state.value.projects
                        (tabsOf(left, workspace).firstOrNull() ?: left.firstOrNull())?.let { engine.setCurrent(it.id) }
                    }
                }
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun ProjectSearchBar(project: String, query: String, onQuery: (String) -> Unit, onClose: () -> Unit) {
    val focus = remember { FocusRequester() }
    val focusManager = LocalFocusManager.current
    val container = SearchBarDefaults.colors().containerColor
    // SearchBarDefaults.InputField opens no keyboard on focus: it hands over to the expanded search bar, which results in place don't use.
    TextField(
        query,
        onQuery,
        modifier = Modifier.fillMaxWidth().padding(horizontal = 8.dp).padding(bottom = 8.dp).focusRequester(focus),
        placeholder = { Text("Search $project", maxLines = 1) },
        leadingIcon = { IconButton(onClick = onClose) { Icon(Icons.Back, "Close search") } },
        trailingIcon = if (query == "") null else ({ IconButton(onClick = { onQuery("") }) { Icon(Icons.Close, "Clear") } }),
        singleLine = true,
        shape = SearchBarDefaults.inputFieldShape,
        colors = TextFieldDefaults.colors(
            focusedContainerColor = container,
            unfocusedContainerColor = container,
            focusedIndicatorColor = Color.Transparent,
            unfocusedIndicatorColor = Color.Transparent,
        ),
        keyboardOptions = KeyboardOptions(imeAction = ImeAction.Search),
        keyboardActions = KeyboardActions(onSearch = { focusManager.clearFocus() }),
    )
    LaunchedEffect(Unit) { focus.requestFocus() }
}

// The project's actions behind a visible ⋮; a tap on the open tab and a long press stay their shortcuts.
@Composable
private fun HomeMenu(
    current: Entry?,
    onRename: (String) -> Unit,
    onGroup: (String) -> Unit,
    onPin: (Entry) -> Unit,
    onReverse: (Entry) -> Unit,
    onNewCategory: (String) -> Unit,
    onCategories: (String) -> Unit,
    onOverview: (Entry) -> Unit,
    overview: Boolean,
    onDelete: (String) -> Unit,
    onSettings: () -> Unit,
) {
    var open by remember { mutableStateOf(false) }
    @Composable
    fun Item(label: String, icon: androidx.compose.ui.graphics.vector.ImageVector, danger: Boolean = false, onClick: () -> Unit) {
        val color = if (danger) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.onSurface
        DropdownMenuItem(
            text = { Text(label, color = color) },
            leadingIcon = { Icon(icon, null, tint = if (danger) color else MaterialTheme.colorScheme.onSurfaceVariant) },
            onClick = {
                open = false
                onClick()
            },
        )
    }
    Box {
        IconButton(onClick = { open = true }) { Icon(Icons.More, "More options", tint = MaterialTheme.colorScheme.onSurfaceVariant) }
        DropdownMenu(expanded = open, onDismissRequest = { open = false }) {
            if (current != null) {
                Item("Rename project", Icons.Edit) { onRename(current.id) }
                Item(if (current.project.pinned) "Unpin project" else "Pin project", Icons.Pin) { onPin(current) }
                Item("Workspace", Icons.Group) { onGroup(current.id) }
                Item("New top-level note", Icons.NewFolder) { onNewCategory(current.id) }
                Item(if (overview) "List" else "Overview", if (overview) Icons.Categories else Icons.Overview) { onOverview(current) }
                Item("Top-level rows", Icons.Categories) { onCategories(current.id) }
                if (current.project.reversedCategories().size > 1) Item("Reverse top-level order", Icons.Reverse) { onReverse(current) }
                Item("Delete project", Icons.Delete, danger = true) { onDelete(current.id) }
                HorizontalDivider()
            }
            Item("Settings", Icons.Settings, onClick = onSettings)
        }
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun GroupChoices(groups: List<String>, current: String, onPick: (String) -> Unit) {
    if (groups.isEmpty()) return
    FlowRow(Modifier.padding(horizontal = 16.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        groups.forEach { g ->
            val on = g.equals(current.trim(), ignoreCase = true)
            FilterChip(selected = on, onClick = { onPick(if (on) "" else g) }, label = { Text(g) })
        }
        FilterChip(selected = current.isBlank(), onClick = { onPick("") }, label = { Text(OTHER) })
    }
}

@OptIn(ExperimentalFoundationApi::class)
@Composable
private fun ProjectTab(name: String, selected: Boolean, pinned: Boolean, onClick: () -> Unit, onLongClick: () -> Unit) {
    val color = if (selected) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant
    Row(
        Modifier
            .height(48.dp)
            .combinedClickable(onClick = onClick, onLongClick = onLongClick, role = Role.Tab)
            .padding(horizontal = 16.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        if (pinned) Icon(Icons.Pin, "Pinned", Modifier.size(14.dp), tint = color)
        Text(name, style = MaterialTheme.typography.titleMedium, color = color, maxLines = 1)
    }
}

@Composable
private fun NewProjectTab(onClick: () -> Unit) {
    Box(
        Modifier
            .height(48.dp)
            .combinedClickable(onClick = onClick, role = Role.Button)
            .padding(horizontal = 16.dp),
        contentAlignment = Alignment.Center,
    ) {
        Icon(Icons.Add, "New project", tint = MaterialTheme.colorScheme.onSurfaceVariant)
    }
}

// The indicator slides with the pager as the finger drags it, between the two tabs it is over.
@Composable
private fun TabIndicatorScope.PagerIndicator(pager: PagerState, count: Int) {
    TabRowDefaults.PrimaryIndicator(
        Modifier.tabIndicatorLayout { measurable, constraints, positions ->
            if (count == 0 || positions.size < count) return@tabIndicatorLayout layout(0, 0) {}
            val page = pager.currentPage.coerceIn(0, count - 1)
            val fraction = pager.currentPageOffsetFraction
            val next = (if (fraction > 0) page + 1 else page - 1).coerceIn(0, count - 1)
            val f = abs(fraction)
            val a = positions[page]
            val b = positions[next]
            val width: Dp = lerp(a.contentWidth, b.contentWidth, f)
            val start: Dp = lerp(a.left + (a.width - a.contentWidth) / 2, b.left + (b.width - b.contentWidth) / 2, f)
            val w = width.roundToPx()
            val placeable = measurable.measure(constraints.copy(minWidth = w, maxWidth = w))
            // PrimaryScrollableTabRow places this node at half the selected tab's width left over by the node's: taken back off here.
            val shift = max(0, (a.width.roundToPx() - constraints.maxWidth) / 2)
            layout(constraints.maxWidth, placeable.height) { placeable.placeRelative(start.roundToPx() - shift, 0) }
        }.testTag("indicator"),
        width = Dp.Unspecified,
    )
}
