package io.github.ilyasturki.ordo.compose.model

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class BoardTest {
    private fun task(id: String, status: String = Status.TODO, parent: String = "", priority: String = "", tag: String = "", kind: String = "") =
        Task(id = id, parentId = parent, title = id, status = status, priority = priority, tagColor = tag, kind = kind)

    private val project = Project(
        id = "p",
        name = "P",
        categories = listOf(
            Category(
                "feat", "Feature",
                tasks = listOf(
                    task("a", Status.IN_PROGRESS),
                    task("a1", Status.COMPLETED, parent = "a"),
                    task("a2", parent = "a", priority = "high"),
                    task("sep", kind = "separator"),
                    task("b", Status.COMPLETED),
                    task("c", tag = "green-diamond"),
                ),
            ),
            Category("ui", "UI", tasks = listOf(task("d", Status.CANCELLED))),
            Category("fix", "Fix", tasks = listOf(task("e", priority = "high"))),
        ),
    )

    private val lines = listOf(
        Header(project.categories[0]),
        Block("feat", Row(task("a")), emptyList()),
        Header(project.categories[1]),
        Block("ui", Row(task("d")), emptyList()),
        Header(project.categories[2]),
        Block("fix", Row(task("e")), emptyList()),
    )

    @Test
    fun theFocusIsTheCategoryWithTheMostPixelsAcrossItsRows() {
        assertEquals("fix", Board.focused(lines, listOf(Seen(1, 0, 100), Seen(4, 100, 60), Seen(5, 160, 60)), 0, 400))
        assertEquals("feat", Board.focused(lines, listOf(Seen(1, 0, 100), Seen(4, 100, 40), Seen(5, 140, 50)), 0, 400))
    }

    @Test
    fun onlyTheVisiblePartOfARowCounts() {
        val seen = listOf(Seen(1, -300, 400), Seen(5, 100, 200))
        assertEquals("fix", Board.focused(lines, seen, 0, 300))
        assertEquals("fix", Board.focused(lines, listOf(Seen(1, -90, 100), Seen(5, 200, 200)), 0, 250))
    }

    @Test
    fun aTieGoesToTheUpperCategoryAndNothingOnScreenIsNoFocus() {
        assertEquals("feat", Board.focused(lines, listOf(Seen(1, 0, 50), Seen(5, 50, 50)), 0, 300))
        assertEquals(null, Board.focused(lines, emptyList(), 0, 300))
        assertEquals(null, Board.focused(lines, listOf(Seen(99, 0, 50)), 0, 300))
    }

    @Test
    fun theTargetIsTheFocusUnlessTheFilterHidesIt() {
        assertEquals("fix", Board.target(project, Filter.NONE, "fix")?.id)
        assertEquals("feat", Board.target(project, Filter.NONE, null)?.id)
        assertEquals("feat", Board.target(project, Filter.NONE, "gone")?.id)
        assertEquals("fix", Board.target(project, Filter(categories = setOf("fix")), "feat")?.id)
        assertEquals("feat", Board.target(project, Filter(categories = setOf("feat")), "ui")?.id)
        assertEquals(null, Board.target(Project(id = "p", name = "P"), Filter.NONE, null))
    }

    // A top-level row with the rows under it, indented by depth, as one entry.
    private fun shape(lines: List<Line>): List<String> {
        val out = ArrayList<String>()
        for (it in lines) {
            if (it is Block && it.row.depth > 0 && out.isNotEmpty()) {
                out[out.lastIndex] += ",${"  ".repeat(it.row.depth)}${it.row.task.id}${if (it.row.muted) "~" else ""}"
                continue
            }
            out += when (it) {
                is Header -> "# ${it.category.name}"
                is Block -> it.row.task.id + if (it.row.muted) "~" else ""
                is Section -> "[${it.row.task.id} · ${it.count}${if (it.revealed) ", revealed" else ""}]"
                is Hidden -> "(${it.count} hidden${if (it.peeking) ", peeking" else ""})"
                is NoTasks -> "(no tasks)"
            }
        }
        return out
    }

    @Test
    fun anEmptyCategorySaysSo() {
        val empty = Project(
            id = "p",
            categories = listOf(
                Category("a", "A"),
                Category("b", "B"),
                Category("c", "C", tasks = listOf(task("s", kind = "separator"))),
            ),
        )
        assertEquals(
            listOf("# A", "(no tasks)", "# B", "(no tasks)", "# C", "s"),
            shape(Board.lines(empty, Filter.NONE)),
        )
        assertEquals(
            "a separator whose section the filter leaves empty draws as itself",
            listOf("# A", "(no tasks)", "# B", "(no tasks)", "# C", "s"),
            shape(Board.lines(empty, Filter(statuses = setOf(Status.TODO)))),
        )
    }

    @Test
    fun aCategoryWhoseRowsTheFilterHidesCountsThemInstead() {
        assertEquals(
            listOf("# Feature", "[sep · 2]", "(3 hidden)", "# UI", "(1 hidden)", "# Fix", "(1 hidden)"),
            shape(Board.lines(project, Filter(tags = setOf("blue")))),
        )
    }

    @Test
    fun finishedRowsStayInPlaceWithNoFilter() {
        assertEquals(
            listOf("# Feature", "a,  a1,  a2", "sep", "b", "c", "# UI", "d", "# Fix", "e"),
            shape(Board.lines(project, Filter.NONE)),
        )
    }

    private fun titled(id: String, title: String, description: String = "", parent: String = "", kind: String = "") =
        Task(id = id, parentId = parent, title = title, description = description, kind = kind)

    private val searched = Project(
        id = "p",
        name = "P",
        categories = listOf(
            Category(
                "feat", "Feature",
                tasks = listOf(
                    titled("a", "Parent"),
                    titled("a1", "Pair a phone", parent = "a"),
                    titled("a2", "Other child", parent = "a"),
                    titled("sep", "Later", kind = "separator"),
                    titled("b", "Done", "Reach ordo\n![holiday](attachments/00000000000000000000000000000000.png)"),
                ),
            ),
            Category("docs", "Docs", tasks = listOf(titled("c", "Guide"), titled("d", "Notes"))),
            Category("idle", "Idle"),
        ),
    )

    private fun found(query: String, filter: Filter = Filter.NONE) = shape(Board.search(Board.lines(searched, filter), query))

    @Test
    fun aSearchKeepsTheRowsThatMatchUnderTheirCategory() {
        assertEquals(listOf("# Feature", "a,  a1"), found("pair"))
        assertEquals(listOf("# Feature", "sep"), found("later"))
        assertEquals(listOf("# Feature", "b"), found("reach"))
        assertEquals(emptyList<String>(), found("nothing like this"))
    }

    @Test
    fun aSearchIsSmartcase() {
        assertEquals(listOf("# Feature", "a,  a1"), found("pair"))
        assertEquals(listOf("# Feature", "a,  a1"), found("Pair"))
        assertEquals(emptyList<String>(), found("PAIR"))
    }

    @Test
    fun aSearchMatchesACategoryNameWithAllItsRows() {
        assertEquals(listOf("# Docs", "c", "d"), found("docs"))
        assertEquals(listOf("# Idle", "(no tasks)"), found("idle"))
    }

    @Test
    fun aSearchReadsAnImageByItsLabelNotItsFileName() {
        assertEquals(listOf("# Feature", "b"), found("▣ holiday"))
        assertEquals(emptyList<String>(), found("attachments/"))
    }

    @Test
    fun aSearchStaysInsideTheFilterAndCountsNothingHidden() {
        val f = Filter(statuses = setOf(Status.COMPLETED))
        assertEquals(emptyList<String>(), found("pair", f))
    }

    @Test
    fun aParentShowsWhenAChildMatchesAndAHiddenSectionCollapses() {
        val f = Filter(priorities = setOf("high"))
        assertEquals(
            listOf("# Feature", "a,  a2", "[sep · 2]", "(1 hidden)", "# UI", "(1 hidden)", "# Fix", "e"),
            shape(Board.lines(project, f)),
        )
    }

    // Cat [t1, s1, n1, t2 done blue, s2, t3, n2, s4] and Cat B [s3, t4], as internal/app/line_filter_test.go.
    private fun sections(green: Set<String> = emptySet()): Project {
        fun line(id: String, kind: String) = task(id, status = "", kind = kind, tag = if (id in green) "green" else "")
        return Project(
            id = "p",
            categories = listOf(
                Category("c1", "A", tasks = listOf(
                    task("t1"), line("s1", "separator"), line("n1", "note"), task("t2", Status.COMPLETED, tag = "blue"),
                    line("s2", "separator"), task("t3"), line("n2", "note"), line("s4", "separator"),
                )),
                Category("c2", "B", tasks = listOf(line("s3", "separator"), task("t4"))),
            ),
        )
    }

    private fun shown(p: Project, f: Filter): List<String> =
        p.categories.flatMap { cat -> Board.shownRows(cat, f).withIndex().filter { it.value }.map { cat.tasks[it.index].id } }

    @Test
    fun aNoteOutlastsStatusAndPriorityAndASeparatorFollowsItsSection() {
        assertEquals(listOf("t1", "s1", "n1", "s2", "t3", "n2", "s3", "t4"), shown(sections(), Filter(statuses = setOf(Status.TODO))))
        assertEquals(listOf("s1", "n1", "t2", "s2", "n2"), shown(sections(), Filter(statuses = setOf(Status.COMPLETED))))
        assertEquals("a priority hides no note", listOf("s1", "n1", "s2", "n2"), shown(sections(), Filter(priorities = setOf("high"))))
        assertEquals("a tag hides the notes it leaves out", listOf("s1", "t2"), shown(sections(), Filter(tags = setOf("blue"))))
        assertEquals("a line's own tag", listOf("s2", "n2", "s4"), shown(sections(setOf("n2", "s4")), Filter(tags = setOf("green"))))
        assertEquals("its own tag under a status too", listOf("s4"), shown(sections(setOf("s4")), Filter(statuses = setOf(Status.TODO), tags = setOf("green"))))
        assertEquals("untagged keeps the untagged notes", listOf("t1", "s1", "n1", "s2", "t3", "n2", "s3", "t4"), shown(sections(), Filter(tags = setOf(""))))
        assertEquals(
            "a category alone keeps all its lines",
            listOf("t1", "s1", "n1", "t2", "s2", "t3", "n2", "s4"),
            shown(sections(), Filter(categories = setOf("c1"))),
        )
        assertEquals("a tagged line outside the kept category", emptyList<String>(), shown(sections(setOf("s3")), Filter(categories = setOf("c1"), tags = setOf("green"))))
        assertEquals(10, shown(sections(), Filter(statuses = setOf(Status.TODO), off = true)).size)
    }

    @Test
    fun aNoteAddedMustShowUnderTheFilter() {
        val p = sections()
        val todo = Filter(statuses = setOf(Status.TODO))
        assertTrue("a status hides no note", Board.noteShows(p.categories[1], todo, ""))
        assertTrue(Board.noteShows(p.categories[0], Filter(statuses = setOf(Status.CANCELLED)), ""))
        assertFalse("a tag hides an untagged note", Board.noteShows(p.categories[0], Filter(tags = setOf("blue")), ""))
        assertFalse("above the first separator is no section", Board.noteShows(p.categories[0], Filter(sections = setOf("s1")), ""))
        assertTrue("inside a listed section", Board.noteShows(p.categories[0], Filter(sections = setOf("s1")), "s1"))
        assertTrue(Board.noteShows(p.categories[1], Filter.NONE, ""))
        assertTrue(Board.noteShows(p.categories[1], Filter(categories = setOf("c2")), ""))
    }

    @Test
    fun aSeparatorAddedUnderTheFilterDrawsInItsPlace() {
        val b = sections().categories[1]
        val added = sections().copy(categories = listOf(b.copy(tasks = listOf(task("s5", status = "", kind = "separator")) + b.tasks)))
        val lines = Board.lines(added, Filter(statuses = setOf(Status.TODO)))
        assertEquals(listOf("c:c2", "t:s5", "t:s3", "t:t4"), lines.map { it.key })
        assertTrue("its empty section: the separator itself", lines[1] is Block)
    }

    @Test
    fun aSectionFilterShowsOnlyTheRowsUnderTheListedSeparators() {
        assertEquals("rows above the first separator belong to no section", listOf("s1", "n1", "t2"), shown(sections(), Filter(sections = setOf("s1"))))
        assertEquals(listOf("s1", "n1", "t2", "s3", "t4"), shown(sections(), Filter(sections = setOf("s1", "s3"))))
        assertEquals("ANDed with the statuses, which hide no note", listOf("s1", "n1", "s2", "t3", "n2"), shown(sections(), Filter(statuses = setOf(Status.TODO), sections = setOf("s1", "s2"))))
        assertEquals("off shows all", 10, shown(sections(), Filter(sections = setOf("s1"), off = true)).size)
    }

    @Test
    fun underASectionFilterEverySeparatorStillDraws() {
        assertEquals(
            listOf("# A", "s1", "n1", "t2", "[s2 · 2]", "s4", "(1 hidden)", "# B", "[s3 · 1]"),
            shape(Board.lines(sections(), Filter(sections = setOf("s1")))),
        )
    }

    @Test
    fun aSectionGoneFromTheProjectIsPruned() {
        val f = Filter(sections = setOf("s1", "gone"))
        assertEquals(setOf("s1"), f.pruned(sections()).sections)
        assertTrue(Filter(sections = setOf("gone")).hasValues)
    }

    @Test
    fun linesAddedInARowKeepTheirOrder() {
        val b = sections().categories[1]
        assertEquals("the first goes first", "", Board.lineAfter(b, ""))
        val one = b.copy(tasks = listOf(task("a", status = "", kind = "separator")) + b.tasks)
        assertEquals("the next goes under it", "a", Board.lineAfter(one, "a"))
        val two = one.copy(tasks = listOf(one.tasks[0], task("b", status = "", kind = "note")) + b.tasks)
        assertEquals("b", Board.lineAfter(two, "b"))
        val typed = two.copy(tasks = listOf(task("t0")) + two.tasks)
        assertEquals("a task above it since: first again", "", Board.lineAfter(typed, "b"))
        assertEquals("gone: first again", "", Board.lineAfter(b, "a"))
    }

    @Test
    fun aLineAddedToARunOfTopLevelRowsGoesBelowIt() {
        val run = Category("loose-a", "Top level", tasks = listOf(task("a"), task("b")), loose = true, last = "b")
        assertEquals("b", Board.lineAfter(run, ""))
    }

    @Test
    fun theTopLevelFilterKeepsEveryRunAndOutlivesTheOneItWasSetOn() {
        val runs = project.copy(categories = listOf(Category("loose-t", "Top level", tasks = listOf(task("t")), loose = true)) + project.categories)
        val f = Filter(categories = setOf(Category.LOOSE))
        assertEquals(listOf(true, false, false, false), runs.categories.map { f.categoryVisible(it) })
        assertEquals(setOf(Category.LOOSE), f.pruned(runs).categories)
        assertEquals(emptySet<String>(), f.pruned(project).categories)
    }

    @Test
    fun aSearchForTheTopLevelLabelMatchesNoRun() {
        val run = Category("loose-t", "Top level", tasks = listOf(task("t")), loose = true)
        val lines = Board.lines(project.copy(categories = listOf(run)), Filter.NONE)
        assertEquals(emptyList<String>(), shape(Board.search(lines, "Top level")))
    }

    @Test
    fun aSelectedCategoryShowsItselfAlone() {
        val f = Filter(categories = setOf("feat"))
        assertFalse(f.categoryVisible(project.categories[1]))
        assertFalse(f.categoryVisible(project.categories[2]))
        assertEquals(
            listOf("# Feature", "a,  a1,  a2", "sep", "b", "c", "# UI", "(1 hidden)", "# Fix", "(1 hidden)"),
            shape(Board.lines(project, f)),
        )
    }

    @Test
    fun theMediumAndUntaggedBucketsAreEmpty() {
        val f = Filter(priorities = setOf(""), tags = setOf(""))
        assertEquals(listOf("a", "a1", "sep", "b", "d"), Board.lines(project, f).filterIsInstance<Block>().flatMap { listOf(it.row) + it.children }.map { it.task.id })
    }

    @Test
    fun aDiamondTagMatchesItsColoursDot() {
        val f = Filter(tags = setOf("green"))
        assertEquals(listOf("sep", "c"), Board.lines(project, f).filterIsInstance<Block>().map { it.row.task.id })
    }

    @Test
    fun aPeekRevealsTheCategoryMuted() {
        val f = Filter(statuses = setOf(Status.TODO))
        assertEquals(
            listOf("# Feature", "a,  a1~,  a2", "sep", "b~", "c", "(2 hidden, peeking)", "# UI", "(1 hidden)", "# Fix", "e"),
            shape(Board.lines(project, f, peek = "feat")),
        )
    }

    // Inbox [p, x done, —done, b done (b1 done), k done, —next, c, r], Work [w, —later, o done].
    private val inbox = Project(
        id = "s",
        categories = listOf(
            Category("inbox", "Inbox", tasks = listOf(
                task("p"), task("x", Status.COMPLETED), task("done", kind = "separator"), task("b", Status.COMPLETED), task("b1", Status.COMPLETED, parent = "b"),
                task("k", Status.COMPLETED), task("next", kind = "separator"), task("c"), task("r"),
            )),
            Category("work", "Work", tasks = listOf(task("w"), task("later", kind = "separator"), task("o", Status.COMPLETED))),
        ),
    )

    private val todo = Filter(statuses = setOf(Status.TODO))

    @Test
    fun aSectionTheFilterHidesWholeStaysAsALineCountingItsRun() {
        assertEquals(
            "its subtasks count too, and only the rest goes to the category's line",
            listOf("# Inbox", "p", "[done · 3]", "next", "c", "r", "(1 hidden)", "# Work", "w", "[later · 1]"),
            shape(Board.lines(inbox, todo)),
        )
        assertEquals(
            "a category the filter hides counts every row",
            listOf("# Inbox", "(7 hidden)", "# Work", "w", "[later · 1]"),
            shape(Board.lines(inbox, todo.copy(categories = setOf("work")))),
        )
    }

    @Test
    fun aSeparatorAHeldRowOrItsOwnTagShowsIsPlain() {
        assertEquals(
            listOf("# Inbox", "p", "done", "b~", "next", "c", "r", "(3 hidden)"),
            shape(Board.lines(inbox, todo, held = setOf("b"))).take(8),
        )
        assertEquals(listOf("# Inbox", "p", "done", "next", "c", "r", "(4 hidden)"), shape(Board.lines(inbox, todo, held = setOf("done"))).take(7))
        fun one(vararg tasks: Task) = Project(id = "t", categories = listOf(Category("c", "C", tasks = tasks.toList())))
        val green = Filter(tags = setOf("green"))
        assertEquals(listOf("# C", "s", "(1 hidden)"), shape(Board.lines(one(task("s", kind = "separator", tag = "green"), task("a", Status.COMPLETED)), green)))
        assertEquals(
            "a note its own tag shows brings its separator",
            listOf("# C", "s", "n", "(2 hidden)"),
            shape(Board.lines(one(task("s", kind = "separator"), task("a", Status.COMPLETED), task("n", kind = "note", tag = "green"), task("b", Status.COMPLETED)), green)),
        )
    }

    @Test
    fun aPeekOfTheSeparatorRevealsItsRunMutedUnderTheLine() {
        assertEquals(
            listOf("# Inbox", "p", "[done · 3, revealed]", "b~,  b1~", "k~", "next", "c", "r", "(1 hidden)"),
            shape(Board.lines(inbox, todo, peek = "done")).take(9),
        )
        assertEquals(
            "a category's peek leaves the run behind its line",
            listOf("# Inbox", "p", "x~", "[done · 3]", "next", "c", "r", "(1 hidden, peeking)"),
            shape(Board.lines(inbox, todo, peek = "inbox")).take(8),
        )
    }

    @Test
    fun aSearchLeavesTheSectionLinesOut() {
        assertEquals(emptyList<String>(), shape(Board.search(Board.lines(inbox, todo), "done")))
        assertEquals(listOf("# Inbox", "done"), shape(Board.search(Board.lines(inbox, Filter.NONE), "done")))
    }

    @Test
    fun aHeldRowStaysMutedAndIsNotCountedHidden() {
        val f = Filter(statuses = setOf(Status.TODO))
        assertEquals(
            listOf("# Feature", "a,  a2", "sep", "c", "(2 hidden)"),
            shape(Board.lines(project, f)).take(5),
        )
        assertEquals(
            listOf("# Feature", "a,  a2", "sep", "b~", "c", "(1 hidden)"),
            shape(Board.lines(project, f, held = setOf("b"))).take(6),
        )
    }

    @Test
    fun aFilterDropsCategoriesThatAreGone() {
        val f = Filter(categories = setOf("feat", "gone"))
        assertEquals(setOf("feat"), f.pruned(project).categories)
    }

    @Test
    fun theFilterHoldsOneBucketValueOnDiskAndReadsBoth() {
        val filter = Filter(priorities = setOf("", "high"), tags = setOf(""))
        val raw = json.encodeToString(Filter.serializer(), filter)
        assertTrue(raw, raw.contains("\"none\"") && !raw.contains("\"\""))
        assertEquals(filter, json.decodeFromString(Filter.serializer(), raw))
        assertEquals(filter, json.decodeFromString(Filter.serializer(), """{"priorities":["","high"],"tags":[""]}"""))
        assertEquals(filter, json.decodeFromString(Filter.serializer(), """{"priorities":["medium","none","high"],"tags":["none"]}"""))
    }

    @Test
    fun anOlderMediumReadsAsTheMissingPriority() {
        val p = Project.parse("""{"id":"p","categories":[{"id":"c","tasks":[{"id":"a","priority":"medium"},{"id":"b"},{"id":"h","priority":"high"}]}]}""")
        assertEquals(listOf("", "", "high"), p.categories[0].tasks.map { it.priority })
        assertEquals(listOf("Critical", "High", "Medium", "Low", "Trivial"), Priority.all.map(Priority::label))
    }

    @Test
    fun aViewEditKeepsWhatItLeavesOut() {
        val view = View(setOf("c1"), Filter(statuses = setOf("todo")))
        assertEquals(View(emptySet(), view.filter), ViewEdit(folds = emptySet()).onto(view))
        assertEquals(View(view.folds), ViewEdit(filter = Filter()).onto(view))
        assertEquals(ViewEdit(setOf("c2"), Filter()), ViewEdit(setOf("c1"), Filter()).then(ViewEdit(folds = setOf("c2"))))
    }

    @Test
    fun aFilterTurnedOffShowsEveryRowAndKeepsItsValues() {
        val on = Filter(priorities = setOf("high"), categories = setOf("fix"))
        val off = on.copy(off = true)
        assertFalse(off.active)
        assertTrue(off.hasValues)
        assertTrue(off.categoryVisible(project.categories[0]))
        assertEquals(shape(Board.lines(project, Filter.NONE)), shape(Board.lines(project, off)))
        assertFalse(View(filter = off).empty)
        assertEquals(on, off.copy(off = false))
    }

    @Test
    fun aFilterSaysOffOnlyWhileOff() {
        val on = Filter(statuses = setOf("todo"))
        assertEquals("""{"statuses":["todo"]}""", json.encodeToString(Filter.serializer(), on))
        assertEquals("""{"off":true,"statuses":["todo"]}""", json.encodeToString(Filter.serializer(), on.copy(off = true)))
        assertEquals(on, json.decodeFromString(Filter.serializer(), """{"statuses":["todo"]}"""))
        assertEquals(on.copy(off = true), json.decodeFromString(Filter.serializer(), """{"off":true,"statuses":["todo"]}"""))
    }

    @Test
    fun aViewEditSaysWhatItClears() {
        assertEquals("""{"folds":[]}""", json.encodeToString(ViewEdit.serializer(), ViewEdit(folds = emptySet())))
        assertEquals("""{"filter":{}}""", json.encodeToString(ViewEdit.serializer(), ViewEdit(filter = Filter())))
    }

    @Test
    fun aNoteStandsAmongTheTasksAndOutOfTheirCount() {
        val noted = Project(
            id = "p",
            categories = listOf(Category("c", "C", tasks = listOf(task("a"), task("n", kind = "note"), task("b", Status.COMPLETED)))),
        )
        assertEquals(listOf("# C", "a", "n", "b"), shape(Board.lines(noted, Filter.NONE)))
        assertEquals(listOf("# C", "a", "n", "(1 hidden)"), shape(Board.lines(noted, Filter(statuses = setOf(Status.TODO)))))
        assertEquals(listOf("# C", "n", "b", "(1 hidden)"), shape(Board.lines(noted, Filter(statuses = setOf(Status.COMPLETED)))))
        assertEquals("only a tag hides it, uncounted", listOf("# C", "(2 hidden)"), shape(Board.lines(noted, Filter(tags = setOf("blue")))))
        val header = Board.lines(noted, Filter.NONE, folds = setOf("c")).first() as Header
        assertEquals(1, header.done)
        assertEquals(2, header.total)
        assertEquals(Status.IN_PROGRESS, header.status)
        assertTrue(noted.categories[0].tasks[1].line)
        assertFalse(noted.categories[0].tasks[1].separator)
    }

    @Test
    fun aFoldedCategoryShowsItsHeaderAlone() {
        val lines = Board.lines(project, Filter.NONE, folds = setOf("fix"))
        assertEquals(
            listOf("# Feature", "a,  a1,  a2", "sep", "b", "c", "# UI", "d", "# Fix"),
            shape(lines),
        )
    }

    @Test
    fun aFoldedCategoryCountsItsTasks() {
        val lines = Board.lines(project, Filter.NONE, folds = setOf("feat"))
        assertEquals(listOf("# Feature", "# UI", "d", "# Fix", "e"), shape(lines))
        val header = lines[0] as Header
        assertTrue(header.folded)
        assertEquals(Status.IN_PROGRESS, header.status)
        assertEquals(2, header.done)
        assertEquals(5, header.total)
    }

    @Test
    fun aFoldedRowHidesItsSubtasksAndKeepsTheirCount() {
        val lines = Board.lines(project, Filter.NONE, folds = setOf("a"))
        val a = lines.filterIsInstance<Block>().first { it.row.task.id == "a" }
        assertTrue(a.children.isEmpty())
        assertTrue(a.row.folded)
        assertEquals(1, a.row.childDone)
        assertEquals(2, a.row.childTotal)
    }

    @Test
    fun aFoldOnARowWithNoSubtasksMarksNothing() {
        val b = Board.lines(project, Filter.NONE, folds = setOf("b")).filterIsInstance<Block>().first { it.row.task.id == "b" }
        assertFalse(b.row.folded)
    }

    @Test
    fun aFoldedRowStaysForASubtaskTheFilterKeeps() {
        val lines = Board.lines(project, Filter(priorities = setOf("high")), folds = setOf("a"))
        val a = lines.filterIsInstance<Block>().first { it.row.task.id == "a" }
        assertTrue("its parent shows while the filter keeps a subtask", a.row.folded)
        assertTrue(a.children.isEmpty())
    }

    @Test
    fun aFoldedCategoryShowsNoHiddenLine() {
        val lines = Board.lines(project, Filter(statuses = setOf("todo")), folds = setOf("feat", "fix"))
        assertEquals(listOf("# Feature", "# UI", "(1 hidden)", "# Fix"), shape(lines))
    }

    @Test
    fun aPeekDoesNotOpenAFoldedRow() {
        val lines = Board.lines(project, Filter(statuses = setOf("completed")), peek = "feat", folds = setOf("a"))
        val a = lines.filterIsInstance<Block>().first { it.row.task.id == "a" }
        assertTrue(a.children.isEmpty())
    }

    @Test
    fun searchLooksThroughFolds() {
        val lines = Board.search(Board.lines(project, Filter.NONE), "a1")
        assertEquals(listOf("# Feature", "a,  a1"), shape(lines))
    }

    @Test
    fun aFoldNamingNothingChangesNothing() {
        assertEquals(shape(Board.lines(project, Filter.NONE)), shape(Board.lines(project, Filter.NONE, folds = setOf("gone"))))
    }

    // Deep [r (n — (x high (y done, z —), k —), m blue), sep, t].
    private val deep = Project(
        id = "d",
        categories = listOf(
            Category("c", "Deep", tasks = listOf(
                task("r"), task("n", status = "", parent = "r", kind = "note"), task("x", parent = "n", priority = "high"),
                task("y", Status.COMPLETED, parent = "x"), task("z", status = "", parent = "x", kind = "note"),
                task("k", status = "", parent = "n", kind = "note"), task("m", parent = "r", tag = "blue"),
                task("sep", status = "", kind = "separator"), task("t"),
            )),
        ),
    )

    private fun rows(lines: List<Line>) = lines.filterIsInstance<Block>().flatMap { listOf(it.row) + it.children }.associateBy { it.task.id }

    @Test
    fun rowsNestAtAnyDepthAndIndentByIt() {
        val lines = Board.lines(deep, Filter.NONE)
        assertEquals(listOf("# Deep", "r,  n,    x,      y,      z,    k,  m", "sep", "t"), shape(lines))
        val rows = rows(lines)
        assertEquals(listOf(0, 1, 2, 3, 3, 2, 1, 0, 0), deep.categories[0].tasks.map { rows.getValue(it.id).depth })
        assertEquals("the rows under a row end where its parent's next row starts", 7, Board.blockEnd(deep.categories[0].tasks, 0))
        assertEquals(6, Board.blockEnd(deep.categories[0].tasks, 1))
        assertEquals(5, Board.blockEnd(deep.categories[0].tasks, 2))
        assertEquals(4, Board.blockEnd(deep.categories[0].tasks, 3))
    }

    @Test
    fun aParentCountsTheTasksUnderItAtEveryDepthAndNoNote() {
        val rows = rows(Board.lines(deep, Filter.NONE))
        assertEquals(listOf(1, 3), rows.getValue("r").let { listOf(it.childDone, it.childTotal) })
        assertEquals(listOf(1, 2), rows.getValue("n").let { listOf(it.childDone, it.childTotal) })
        assertEquals(listOf(1, 1), rows.getValue("x").let { listOf(it.childDone, it.childTotal) })
        assertEquals("a parent keeps its own status", Status.TODO, rows.getValue("x").task.status)
        assertEquals(listOf("r", "n", "x"), rows.values.filter { it.parent }.map { it.task.id })
    }

    @Test
    fun aFoldedRowHidesEveryRowUnderItAtAnyDepth() {
        assertEquals(listOf("# Deep", "r,  n,  m", "sep", "t"), shape(Board.lines(deep, Filter.NONE, folds = setOf("n"))))
        assertEquals(listOf("# Deep", "r,  n,    x,    k,  m", "sep", "t"), shape(Board.lines(deep, Filter.NONE, folds = setOf("x"))))
        assertEquals(listOf("# Deep", "r", "sep", "t"), shape(Board.lines(deep, Filter.NONE, folds = setOf("r", "x"))))
        val rows = rows(Board.lines(deep, Filter.NONE, folds = setOf("n", "k")))
        assertTrue("a note folds the rows it holds", rows.getValue("n").folded)
        assertEquals(listOf(1, 2), rows.getValue("n").let { listOf(it.childDone, it.childTotal) })
        assertFalse(rows.getValue("r").folded)
        assertEquals(listOf("# Deep"), shape(Board.lines(deep, Filter.NONE, folds = setOf("c"))))
    }

    @Test
    fun aNoteKeepsItsNotesWhileItsTasksAreJudged() {
        assertEquals(
            "a status hides no note, and the task that shows brings every row above it",
            listOf("# Deep", "r,  n,    x,      y,      z,    k", "[sep · 1]", "(1 hidden)"),
            shape(Board.lines(deep, Filter(statuses = setOf(Status.COMPLETED)))),
        )
        assertEquals(
            listOf("# Deep", "r,  n,    x,      z,    k,  m", "sep", "t", "(1 hidden)"),
            shape(Board.lines(deep, Filter(statuses = setOf(Status.TODO)))),
        )
        assertEquals(
            "a note that shows brings the task it sits under, whatever it matches",
            listOf("# Deep", "r,  n,    x,      z,    k", "[sep · 1]", "(2 hidden)"),
            shape(Board.lines(deep, Filter(priorities = setOf("low")))),
        )
        assertEquals(
            "a tag hides the notes it leaves out",
            listOf("# Deep", "r,  m", "[sep · 1]", "(2 hidden)"),
            shape(Board.lines(deep, Filter(tags = setOf("blue")))),
        )
        assertEquals(
            "a peek shows the rest muted, in place",
            listOf("# Deep", "r,  n,    x,      y~,      z,    k,  m~", "[sep · 1]", "(2 hidden, peeking)"),
            shape(Board.lines(deep, Filter(priorities = setOf("high")), peek = "c")),
        )
    }

    @Test
    fun aRowsLinesRunWhileItsAncestorsHaveRowsBelowIt() {
        val rows = rows(Board.lines(deep, Filter.NONE))
        val want = mapOf(
            "r" to (emptyList<Boolean>() to true),
            "n" to (listOf(true) to true),
            "x" to (listOf(true, true) to true),
            "y" to (listOf(true, true, true) to false),
            "z" to (listOf(true, true, false) to false),
            "k" to (listOf(true, false) to false),
            "m" to (listOf(false) to false),
            "t" to (emptyList<Boolean>() to false),
        )
        for ((id, w) in want) assertEquals(id, w, rows.getValue(id).let { it.rails to it.open })
        val folded = rows(Board.lines(deep, Filter.NONE, folds = setOf("n")))
        assertFalse("a folded row draws no line down", folded.getValue("n").open)
        assertEquals(listOf(false), folded.getValue("m").rails)
    }

    @Test
    fun aLiftedRowCarriesTheRowsUnderIt() {
        val lifted = Board.lift(Board.lines(deep, Filter.NONE), "t:n")
        assertEquals(listOf("c:c", "t:r", "t:n", "t:m", "t:sep", "t:t"), lifted.map { it.key })
        assertEquals(listOf("x", "y", "z", "k"), (lifted[2] as Block).children.map { it.task.id })
        assertEquals("a row with nothing under it lifts alone", Board.lines(deep, Filter.NONE), Board.lift(Board.lines(deep, Filter.NONE), "t:m"))
    }

    @Test
    fun aTaskPageListsTheRowsUnderItFromTheirOwnDepth() {
        val under = Board.under(deep.categories[0], 0)
        assertEquals(listOf("n" to 0, "x" to 1, "y" to 2, "z" to 2, "k" to 1, "m" to 0), under.map { it.task.id to it.depth })
        assertEquals(listOf("n", "x"), under.filter { it.parent }.map { it.task.id })
        assertEquals(listOf(true, true), under.first { it.task.id == "y" }.rails)
        assertEquals(listOf(true, false), under.first { it.task.id == "z" }.rails)
        assertEquals(emptyList<Row>(), Board.under(deep.categories[0], 8))
    }

    @Test
    fun aSearchKeepsEveryRowAboveAMatch() {
        assertEquals(listOf("# Deep", "r,  n,    x,      y"), shape(Board.search(Board.lines(deep, Filter.NONE), "y")))
        assertEquals(listOf("# Deep", "r,  n,    k"), shape(Board.search(Board.lines(deep, Filter.NONE), "k")))
        assertEquals(listOf("# Deep", "r"), shape(Board.search(Board.lines(deep, Filter.NONE), "r")))
    }
}
