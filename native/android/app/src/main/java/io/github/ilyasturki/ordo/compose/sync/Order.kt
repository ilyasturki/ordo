package io.github.ilyasturki.ordo.compose.sync

import java.time.Instant
import java.time.OffsetDateTime
import java.util.Locale

private fun edited(e: Entry): Long = runCatching { OffsetDateTime.parse(e.project.updatedAt).toInstant().toEpochMilli() }.getOrDefault(0)

// internal/app RankProjects, the order every device shares: pinned first, then the last change newest first, then the name.
val projectRank: Comparator<Entry> = compareByDescending<Entry> { it.project.pinned }
    .thenByDescending(::edited)
    .thenBy { it.name.lowercase(Locale.ROOT) }
    .thenBy { it.id }

fun rankProjects(entries: List<Entry>): List<Entry> = entries.sortedWith(projectRank)

// Groups match trimmed and case-insensitive; "" is no group.
fun groupKey(e: Entry): String = e.project.group.trim().lowercase(Locale.ROOT)

data class Workspace(val key: String, val name: String, val count: Int)

const val OTHER = "Other"

fun workspaces(entries: List<Entry>): List<Workspace> {
    if (entries.none { groupKey(it) != "" }) return emptyList()
    val named = entries.filter { groupKey(it) != "" }.groupBy(::groupKey)
        .map { (key, es) -> Workspace(key, es.first().project.group.trim(), es.size) }
        .sortedBy { it.key }
    val loose = entries.count { groupKey(it) == "" }
    return if (loose > 0) named + Workspace("", OTHER, loose) else named
}

fun shownWorkspace(entries: List<Entry>, current: String, remembered: String): String {
    val all = workspaces(entries)
    if (all.isEmpty()) return ""
    entries.firstOrNull { it.id == current }?.let { return groupKey(it) }
    return all.firstOrNull { it.key == remembered }?.key ?: all.first().key
}

fun tabsOf(entries: List<Entry>, workspace: String): List<Entry> =
    rankProjects(if (workspaces(entries).isEmpty()) entries else entries.filter { groupKey(it) == workspace })

fun projectGroups(entries: List<Entry>): List<String> = workspaces(entries).filter { it.key != "" }.map { it.name }

fun ago(updatedAt: String, now: Instant): String {
    val then = runCatching { OffsetDateTime.parse(updatedAt).toInstant() }.getOrNull() ?: return ""
    val minutes = (now.epochSecond - then.epochSecond).coerceAtLeast(0) / 60
    val hours = minutes / 60
    val days = hours / 24
    return when {
        minutes < 1 -> "now"
        minutes < 60 -> "$minutes min"
        hours < 24 -> "$hours h"
        days == 1L -> "Yesterday"
        days < 7 -> "$days d"
        days < 30 -> "${days / 7} w"
        days < 365 -> "${days / 30} mo"
        else -> "${days / 365} y"
    }
}
