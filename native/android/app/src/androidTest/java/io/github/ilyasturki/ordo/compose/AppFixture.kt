package io.github.ilyasturki.ordo.compose

import android.view.KeyEvent
import androidx.compose.ui.test.ExperimentalTestApi
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.test.hasAnyDescendant
import androidx.compose.ui.test.hasSetTextAction
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.v2.createEmptyComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performScrollToNode
import androidx.test.core.app.ActivityScenario
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.runner.lifecycle.ActivityLifecycleMonitorRegistry
import androidx.test.runner.lifecycle.Stage
import io.github.ilyasturki.ordo.compose.core.CoreApi
import io.github.ilyasturki.ordo.compose.core.GoCore
import io.github.ilyasturki.ordo.compose.data.Session
import io.github.ilyasturki.ordo.compose.data.Store
import io.github.ilyasturki.ordo.compose.data.StoredProject
import io.github.ilyasturki.ordo.compose.model.Task
import io.github.ilyasturki.ordo.compose.sync.Delays
import io.github.ilyasturki.ordo.compose.sync.SyncEngine
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.job
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Before
import org.junit.Rule
import org.junit.rules.RuleChain
import org.junit.rules.TestRule
import java.io.File

const val PID = "0rd0-web-fixture"

// The app on the seed project under each name, signed in to a server that never answers, so nothing leaves the phone.
@OptIn(ExperimentalTestApi::class)
abstract class AppFixture(private val names: List<String> = listOf("Ordo"), composing: Boolean = true, private val seed: String = "seed.json") {
    // v2: effects resume on the main thread as on a phone; v1 resumed them off it, racing a new window's first composition.
    val compose = createEmptyComposeRule()

    // Without the compose rule the app runs its effects on its own dispatchers, as on a phone.
    @get:Rule
    val rule: TestRule = if (composing) compose else RuleChain.emptyRuleChain()

    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    private lateinit var scenario: ActivityScenario<MainActivity>
    private lateinit var store: Store
    protected lateinit var engine: SyncEngine

    // Made on the engine's lane at boot.
    protected open fun newCore(): CoreApi = GoCore()

    protected open val delays = Delays(sync = 50, poll = 600_000, firstBackoff = 100, maxBackoff = 200, reconnect = 600_000)

    @Before
    fun setUp() {
        val ins = InstrumentationRegistry.getInstrumentation()
        val raw = ins.context.assets.open(seed).bufferedReader().use { it.readText() }
        // The last test's files stay: an edit it started on the app's scope can still be saving them.
        ins.targetContext.filesDir.listFiles { f -> f.name.startsWith("ui-") && f != last }?.forEach { it.deleteRecursively() }
        val dir = File(ins.targetContext.filesDir, "ui-${System.nanoTime()}")
        last = dir
        store = Store(dir)
        store.saveSession(Session("http://127.0.0.1:9", "token"))
        names.forEachIndexed { i, name ->
            val id = if (i == 0) PID else "$PID-$i"
            store.saveProject(StoredProject(id, name, "stamp"), raw.replace(PID, id))
        }
        engine = SyncEngine(store, ::newCore, scope, "test", delays)
        runBlocking {
            engine.boot()
            engine.foreground(true)
        }
        (ins.targetContext.applicationContext as OrdoApp).use(engine)
        scenario = ActivityScenario.launch(MainActivity::class.java)
    }

    @After
    fun tearDown() {
        InstrumentationRegistry.getInstrumentation().runOnMainSync {
            val monitor = ActivityLifecycleMonitorRegistry.getInstance()
            for (stage in listOf(Stage.RESUMED, Stage.PAUSED, Stage.STOPPED)) monitor.getActivitiesInStage(stage).forEach { it.finish() }
        }
        scenario.close()
        runBlocking { scope.coroutineContext.job.cancelAndJoin() }
        store.settle()
    }

    private companion object {
        var last: File? = null
    }

    // A rotation: the activity goes and comes back with what it saved.
    protected fun recreate() {
        scenario.recreate()
    }

    // A keyboard sheet: it stays on screen, scrim and all, until the keyboard has taken it down.
    protected val sheetPane = SemanticsMatcher.keyIsDefined(SemanticsProperties.PaneTitle) and hasAnyDescendant(hasSetTextAction())

    protected fun waitSheetGone() {
        compose.waitUntil(30_000) { compose.onAllNodes(sheetPane).fetchSemanticsNodes().isEmpty() }
    }

    protected fun task(title: String): Task? =
        engine.state.value.project(PID)?.project?.categories?.flatMap { it.tasks }?.firstOrNull { it.title == title }

    protected fun scrollTo(text: String) {
        compose.waitUntilAtLeastOneExists(androidx.compose.ui.test.hasTestTag("list"), 20_000)
        compose.onNodeWithTag("list").performScrollToNode(hasText(text, substring = true))
    }

    protected fun pageHasFocus(): Boolean {
        var focused = false
        InstrumentationRegistry.getInstrumentation().runOnMainSync {
            val top = ActivityLifecycleMonitorRegistry.getInstance().getActivitiesInStage(Stage.RESUMED).singleOrNull()
            focused = top is PageActivity && top.hasWindowFocus()
        }
        return focused
    }

    // A key goes to the focused window, a page's only once it has opened.
    protected fun closePage(until: SemanticsMatcher) {
        compose.waitUntil(30_000) {
            if (pageHasFocus()) InstrumentationRegistry.getInstrumentation().sendKeyDownUpSync(KeyEvent.KEYCODE_BACK)
            Thread.sleep(2_000)
            compose.onAllNodes(until).fetchSemanticsNodes().isNotEmpty()
        }
    }
}
