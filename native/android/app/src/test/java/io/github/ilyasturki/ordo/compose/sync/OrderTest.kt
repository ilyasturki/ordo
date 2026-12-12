package io.github.ilyasturki.ordo.compose.sync

import io.github.ilyasturki.ordo.compose.data.Store
import io.github.ilyasturki.ordo.compose.model.Ops
import io.github.ilyasturki.ordo.compose.model.Project
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.CoroutineStart
import kotlinx.coroutines.async
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Before
import org.junit.Test
import java.io.File
import java.nio.file.Files
import java.time.Instant

private fun entry(name: String, updated: String) = Entry(name, name, "", "", Project(name, name, updated))

private fun Instant.ms() = toEpochMilli()

class RankTest {
    private val jan = "2026-01-01T00:00:00Z"
    private val feb = "2026-02-01T00:00:00Z"
    private val mar = "2026-03-01T00:00:00Z"

    private fun names(entries: List<Entry>) = rankProjects(entries).map { it.name }

    private fun made(name: String, updated: String, group: String = "", pinned: Boolean = false) =
        Entry(name, name, "", "", Project(name, name, updated, group = group, pinned = pinned))

    @Test
    fun theLastChangeLeadsAndNothingElseDoes() {
        assertEquals(listOf("Gamma", "Beta", "Alpha"), names(listOf(made("Alpha", jan), made("Beta", feb), made("Gamma", mar))))
    }

    @Test
    fun pinnedProjectsComeFirstThenByLastChange() {
        assertEquals(listOf("Old pin", "New pin", "Fresh", "Stale"), names(listOf(made("Stale", jan), made("New pin", feb, pinned = true), made("Fresh", mar), made("Old pin", mar, pinned = true))))
    }

    @Test
    fun aTieFallsToTheNameIgnoringCaseThenTheId() {
        assertEquals(listOf("Alpha", "beta", "Cedar"), names(listOf(made("beta", feb), made("Cedar", feb), made("Alpha", feb))))
        assertEquals(listOf("a", "b"), rankProjects(listOf(Entry("b", "same", "", "", Project("b", "same", feb)), Entry("a", "same", "", "", Project("a", "same", feb)))).map { it.id })
    }

    @Test
    fun anUnreadableEditTimeRanksLast() {
        assertEquals(listOf("Beta", "Alpha"), names(listOf(made("Alpha", ""), made("Beta", jan))))
    }

    private val projects = listOf(
        made("Loose", mar),
        made("Ferry", jan, "Work"),
        made("Garden", feb, "Perso"),
        made("Api", mar, "work "),
        made("Books", jan, "Perso", pinned = true),
    )

    @Test
    fun workspacesAreAlphabeticalWithOtherLastAndCountTheirProjects() {
        assertEquals(listOf("Perso" to 2, "Work" to 2, "Other" to 1), workspaces(projects).map { it.name to it.count })
        assertEquals(listOf("perso", "work", ""), workspaces(projects).map { it.key })
    }

    @Test
    fun withoutAGroupThereIsNoWorkspaceAndEveryProjectShows() {
        val flat = listOf(made("Alpha", jan), made("Beta", feb))
        assertEquals(emptyList<Workspace>(), workspaces(flat))
        assertEquals(listOf("Beta", "Alpha"), tabsOf(flat, "").map { it.name })
    }

    @Test
    fun otherIsOnlyThereWhileAProjectHasNoGroup() {
        assertEquals(listOf("Perso", "Work"), workspaces(projects.filter { groupKey(it) != "" }).map { it.name })
    }

    @Test
    fun theTabsAreTheWorkspacesProjectsRankedPinnedFirst() {
        assertEquals(listOf("Books", "Garden"), tabsOf(projects, "perso").map { it.name })
        assertEquals(listOf("Api", "Ferry"), tabsOf(projects, "work").map { it.name })
        assertEquals(listOf("Loose"), tabsOf(projects, "").map { it.name })
    }

    @Test
    fun theWorkspaceShownIsTheCurrentProjectsThenTheRememberedOneThenTheFirst() {
        assertEquals("work", shownWorkspace(projects, "Ferry", "perso"))
        assertEquals("perso", shownWorkspace(projects, "gone", "perso"))
        assertEquals("perso", shownWorkspace(projects, "gone", "vanished"))
        assertEquals("", shownWorkspace(projects.filter { groupKey(it) == "" }, "gone", "perso"))
    }

    @Test
    fun theGroupsForTheChipsKeepTheirFirstSpelling() {
        assertEquals(listOf("Perso", "work"), projectGroups(listOf(made("Api", mar, "work "), made("Ferry", jan, "Work"), made("Garden", feb, "Perso"))))
    }

    @Test
    fun agoIsShortAndCoarse() {
        val now = Instant.parse("2026-06-15T12:00:00Z")
        fun at(then: String) = ago(then, now)
        assertEquals("now", at("2026-06-15T11:59:40Z"))
        assertEquals("5 min", at("2026-06-15T11:55:00Z"))
        assertEquals("2 h", at("2026-06-15T10:00:00Z"))
        assertEquals("Yesterday", at("2026-06-14T10:00:00Z"))
        assertEquals("3 d", at("2026-06-12T10:00:00Z"))
        assertEquals("2 w", at("2026-06-01T10:00:00Z"))
        assertEquals("4 mo", at("2026-02-10T10:00:00Z"))
        assertEquals("2 y", at("2024-02-10T10:00:00Z"))
        assertEquals("", at(""))
    }
}

// The tab order across a sync: ranked at boot and on a return to the front, frozen in between.
class OrderTest {
    private lateinit var server: Server
    private lateinit var dir: File
    private val cores = mutableListOf<PipeCore>()
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    private val quiet = Delays(sync = 600_000, poll = 600_000, firstBackoff = 600_000, maxBackoff = 600_000, reconnect = 600_000)

    // Ahead of every edit time the server stamps, so an open here outranks an edit.
    private var now = System.currentTimeMillis() + 3_600_000

    @Before
    fun setUp() {
        server = Server()
        dir = Files.createTempDirectory("ordo-phone").toFile()
    }

    @After
    fun tearDown() {
        scope.cancel()
        cores.forEach(PipeCore::close)
        server.close()
        dir.deleteRecursively()
    }

    private fun engine(): SyncEngine {
        val core = PipeCore().also(cores::add)
        return SyncEngine(Store(dir), { core }, scope, "test phone", quiet, { now++ }, { Api(it.server, it.token) })
    }

    private fun SyncEngine.names() = state.value.projects.map { it.name }

    private fun SyncEngine.id(name: String) = state.value.projects.first { it.name == name }.id

    @Test
    fun theTabsRankByTheLastChangeAndAPinLeadsOnEveryCopy() = runBlocking {
        withTimeout(90_000) {
            server.ordo("project", "add", "Alpha", "-q")
            delay(1_100)
            server.ordo("project", "add", "Bravo", "-q")
            val e = engine()
            e.boot()
            assertNull(e.pair(server.pairLink()))
            assertEquals(true, e.names().indexOf("Bravo") < e.names().indexOf("Alpha"))

            e.setCurrent(e.id("Alpha"))
            assertEquals(true, e.names().indexOf("Bravo") < e.names().indexOf("Alpha"))
            assertEquals(true, e.edit(e.id("Alpha"), Ops.projectPin(true), quiet = true).applied)
            assertEquals("Alpha", e.names().first())
            e.sync()
            assertEquals(true, "Pinned:     yes" in server.ordo("project", "show", "Alpha"))

            val cold = engine()
            cold.boot()
            assertEquals(e.names(), cold.names())
            delay(1_100)
            server.ordo("project", "add", "Charlie", "-q")
            e.sync()
            assertEquals(listOf("Alpha", "Charlie"), e.names().take(2))
        }
    }

    @Test
    fun aGroupMakesAWorkspaceTheProjectLeavesTheOthersTabs() = runBlocking {
        withTimeout(90_000) {
            server.ordo("project", "add", "Alpha", "-q")
            server.ordo("project", "add", "Bravo", "-q")
            val e = engine()
            e.boot()
            assertNull(e.pair(server.pairLink()))
            val alpha = e.id("Alpha")
            assertEquals(emptyList<Workspace>(), workspaces(e.state.value.projects))

            assertEquals(true, e.edit(alpha, Ops.projectGroup("Work")).applied)
            val all = e.state.value.projects
            assertEquals(listOf("Work" to 1, "Other" to 2), workspaces(all).map { it.name to it.count })
            e.sync()
            assertEquals("Work\n", server.ordo("project", "group", "Alpha"))

            e.setCurrent(alpha)
            assertEquals("work", e.state.value.prefs.workspace)
            e.setWorkspace("")
            val state = e.state.value
            assertEquals("", state.prefs.workspace)
            assertEquals("", state.projects.first { it.id == state.prefs.current }.project.group)
            assertEquals(listOf("Alpha"), tabsOf(state.projects, "work").map { it.name })

            val cold = engine()
            cold.boot()
            assertEquals("", cold.state.value.prefs.workspace)
        }
    }

    @Test
    fun aNewProjectJoinsTheWorkspaceItWasMadeIn() = runBlocking {
        withTimeout(90_000) {
            val e = engine()
            e.boot()
            assertNull(e.pair(server.pairLink()))
            val pid = e.createProject("Garden", "Perso")!!
            assertEquals("Perso", e.state.value.project(pid)?.project?.group)
            e.sync()
            assertEquals("Perso\n", server.ordo("project", "group", "Garden"))
        }
    }

    @Test
    fun severalOpsAreOneStepAndUndoTakesThemAllBack() = runBlocking {
        withTimeout(90_000) {
            val e = engine()
            e.boot()
            assertNull(e.pair(server.pairLink()))
            val pid = e.createProject("Steps")!!
            e.edit(pid, Ops.categoryAdd("v1"), quiet = true)
            e.edit(pid, Ops.categoryAdd("v2"), quiet = true)
            val project = e.state.value.project(pid)!!.project
            val v1 = project.categories.first { it.name == "v1" }.id
            val v2 = project.categories.first { it.name == "v2" }.id
            val snack = async(start = CoroutineStart.UNDISPATCHED) { e.snacks.first() }
            assertEquals(true, e.editAll(pid, listOf(Ops.categoryRename(v2, "v3"), Ops.categoryRename(v1, "v2")), "Renamed 1 other category"))
            assertEquals(listOf("v2", "v3"), e.state.value.project(pid)!!.project.categories.map { it.name })
            val said = snack.await()
            assertEquals("Undo", said.action)
            said.run!!.invoke()
            assertEquals(listOf("v1", "v2"), e.state.value.project(pid)!!.project.categories.map { it.name })
        }
    }
}
