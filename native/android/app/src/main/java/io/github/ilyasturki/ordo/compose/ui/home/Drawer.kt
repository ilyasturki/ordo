package io.github.ilyasturki.ordo.compose.ui.home

import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.background
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.DrawerDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalDrawerSheet
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.rememberTextMeasurer
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import io.github.ilyasturki.ordo.compose.sync.Entry
import io.github.ilyasturki.ordo.compose.sync.Workspace
import io.github.ilyasturki.ordo.compose.sync.ago
import io.github.ilyasturki.ordo.compose.sync.tabsOf
import io.github.ilyasturki.ordo.compose.sync.workspaces
import io.github.ilyasturki.ordo.compose.ui.Icons
import java.time.Instant

@OptIn(ExperimentalFoundationApi::class)
@Composable
fun WorkspaceDrawer(
    show: Boolean,
    all: List<Entry>,
    workspace: String,
    current: String,
    onWorkspace: (String) -> Unit,
    onProject: (Entry) -> Unit,
    onMenu: (Entry) -> Unit,
    onNew: () -> Unit,
) {
    val spaces = workspaces(all)
    val shown = spaces.firstOrNull { it.key == workspace }
    var choosing by rememberSaveable { mutableStateOf(false) }
    LaunchedEffect(show) { if (!show) choosing = false }
    val projects = tabsOf(all, workspace)
    val now = remember(all) { Instant.now() }
    // Every workspace's projects, so that one width serves them all; held while shown, so a sync never moves the sheet.
    val fit = drawerWidth(all, now)
    var width by remember { mutableStateOf(fit) }
    if (!show) width = fit
    ModalDrawerSheet(Modifier.width(width).testTag("drawer")) {
        // As wide empty as full: a narrower sheet parks closer to the edge, and shows a strip when its content lands.
        Column(Modifier.fillMaxWidth().statusBarsPadding().navigationBarsPadding()) {
            if (!show) return@Column
            if (shown != null) {
                Account(shown, open = choosing, onClick = { choosing = !choosing })
            }
            if (choosing) {
                Column(Modifier.weight(1f)) {
                    spaces.forEach { w ->
                        WorkspaceRow(w, w.key == workspace) {
                            choosing = false
                            onWorkspace(w.key)
                        }
                    }
                }
            } else {
                LazyColumn(Modifier.weight(1f).testTag("drawer-projects")) {
                    val pinned = projects.filter { it.project.pinned }
                    if (pinned.isNotEmpty()) item { Label("Pinned") }
                    items(pinned.size) { i -> ProjectRow(pinned[i], pinned[i].id == current, now, onProject, onMenu) }
                    val rest = projects.filter { !it.project.pinned }
                    if (pinned.isNotEmpty() && rest.isNotEmpty()) item { Label("Recent") }
                    items(rest.size) { i -> ProjectRow(rest[i], rest[i].id == current, now, onProject, onMenu) }
                }
            }
            Row(
                Modifier.fillMaxWidth().combinedClickable(onClick = onNew, role = Role.Button).padding(horizontal = 28.dp).defaultMinSize(minHeight = 56.dp),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(16.dp),
            ) {
                Icon(Icons.Add, null, tint = MaterialTheme.colorScheme.onSurfaceVariant)
                Text("New project", style = MaterialTheme.typography.labelLarge)
            }
        }
    }
}

// The longest project row, between 240 and 300dp, leaving 56dp of screen beside it.
@Composable
private fun drawerWidth(all: List<Entry>, now: Instant): Dp {
    val measurer = rememberTextMeasurer()
    val density = LocalDensity.current
    val name = nameStyle(on = true)
    val time = MaterialTheme.typography.bodySmall
    val inset = DrawerDefaults.windowInsets.getLeft(density, LocalLayoutDirection.current)
    val screen = LocalWindowInfo.current.containerSize.width
    return remember(all, now, density, name, time, inset, screen) {
        with(density) {
            fun wide(text: String, style: TextStyle) = measurer.measure(text, style, maxLines = 1).size.width
            val row = all.maxOfOrNull {
                val pin = if (it.project.pinned) RowGap.roundToPx() + PinSize.roundToPx() else 0
                wide(it.name, name) + RowGap.roundToPx() + wide(ago(it.project.updatedAt, now), time) + pin
            } ?: 0
            val wanted = inset + row + 2 * (RowMargin.roundToPx() + RowPadding.roundToPx())
            wanted.toDp().coerceIn(240.dp, 300.dp).coerceAtMost(screen.toDp() - 56.dp)
        }
    }
}

private val RowMargin = 12.dp
private val RowPadding = 16.dp
private val RowGap = 8.dp
private val PinSize = 16.dp

@Composable
private fun nameStyle(on: Boolean) = MaterialTheme.typography.labelLarge.copy(fontWeight = if (on) FontWeight.SemiBold else FontWeight.Medium)

@Composable
private fun Avatar(name: String, on: Boolean) {
    Box(
        Modifier.size(40.dp).clip(CircleShape).background(if (on) MaterialTheme.colorScheme.primaryContainer else MaterialTheme.colorScheme.surfaceContainerHighest),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            name.take(1).uppercase(),
            style = MaterialTheme.typography.titleMedium,
            color = if (on) MaterialTheme.colorScheme.onPrimaryContainer else MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}

@Composable
private fun Account(w: Workspace, open: Boolean, onClick: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().combinedClickable(onClick = onClick, role = Role.Button).padding(horizontal = 28.dp, vertical = 16.dp).testTag("workspace"),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        Avatar(w.name, true)
        Column(Modifier.weight(1f)) {
            Text(w.name, style = MaterialTheme.typography.titleMedium, maxLines = 1, overflow = TextOverflow.Ellipsis)
            Text(count(w.count), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        Icon(if (open) Icons.ExpandLess else Icons.ExpandMore, if (open) "Hide workspaces" else "Show workspaces", tint = MaterialTheme.colorScheme.onSurfaceVariant)
    }
}

private fun count(n: Int) = if (n == 1) "1 project" else "$n projects"

@OptIn(ExperimentalFoundationApi::class)
@Composable
private fun WorkspaceRow(w: Workspace, on: Boolean, onClick: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().combinedClickable(onClick = onClick, role = Role.Button).padding(horizontal = 28.dp, vertical = 8.dp).defaultMinSize(minHeight = 48.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        Avatar(w.name, on)
        Text(w.name, style = MaterialTheme.typography.bodyLarge, modifier = Modifier.weight(1f), maxLines = 1, overflow = TextOverflow.Ellipsis)
        Text(w.count.toString(), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        if (on) Icon(Icons.Check, "Current", tint = MaterialTheme.colorScheme.primary)
    }
}

@Composable
private fun Label(text: String) {
    Text(
        text,
        style = MaterialTheme.typography.titleSmall,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
        modifier = Modifier.padding(start = 28.dp, end = 28.dp, top = 16.dp, bottom = 8.dp),
    )
}

@OptIn(ExperimentalFoundationApi::class)
@Composable
private fun ProjectRow(e: Entry, on: Boolean, now: Instant, onClick: (Entry) -> Unit, onMenu: (Entry) -> Unit) {
    Row(
        Modifier
            .padding(horizontal = RowMargin)
            .fillMaxWidth()
            .clip(RoundedCornerShape(28.dp))
            .background(if (on) MaterialTheme.colorScheme.secondaryContainer else androidx.compose.ui.graphics.Color.Transparent)
            .combinedClickable(onClick = { onClick(e) }, onLongClick = { onMenu(e) }, role = Role.Button)
            .padding(horizontal = RowPadding)
            .defaultMinSize(minHeight = 56.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(RowGap),
    ) {
        Text(
            e.name,
            style = nameStyle(on),
            color = if (on) MaterialTheme.colorScheme.onSecondaryContainer else MaterialTheme.colorScheme.onSurfaceVariant,
            modifier = Modifier.weight(1f),
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
        )
        Text(ago(e.project.updatedAt, now), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        if (e.project.pinned) Icon(Icons.Pin, "Pinned", Modifier.size(PinSize), tint = MaterialTheme.colorScheme.onSurfaceVariant)
    }
}
