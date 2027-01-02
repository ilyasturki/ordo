# Where a test goes

A new behaviour gets its test in the layer that runs it the way it is used.

| Behaviour | Test | Run |
|---|---|---|
| A key, mode, dialog or frame of the TUI | a script in `internal/app/testdata/script/` | `go test ./internal/app -run TestScript` |
| A command line command, flag or error | a script in `internal/cli/testdata/script/` | `go test ./internal/cli -run TestScript` |
| An edit (`internal/operations`) | its own test, and a generator in `property_test.go` for a new App action | `go test ./internal/operations` |
| Reading or writing the data dir (`internal/data`) | a test in its package; a `Store` method taking a project id joins `badIDProbes` | `go test ./internal/data` |
| The web app | a spec in `web/e2e` | `just web-e2e <spec>` |
| The phone app | a Compose test in `native/android/app/src/androidTest`, a JVM one in `src/test` | `just native-ui <serial>`, `just native-test` |

A new mode, modal or non-trivial key of the TUI also gets a tape in `testdata/vhs`: `./testdata/vhs/run.sh <tape>` writes its PNGs to look at.

## TUI scripts

A script is a txtar file: a comment saying what it checks, then sections. It runs the model `ordo` itself builds (`newSession`) on a temp data dir, at 80x24, with the clock fixed at 2026-06-01 12:00 UTC. Each command's `tea.Cmd` runs to completion and each save lands before the next line.

- `-- seed <path> --` imports a project file, its path from the repo root; `-- seed.json --` holds one inline. `internal/app/testdata/script/board.json` is the shared board. A `-- other.json --` section seeds a second project beside it.
- `-- script --` holds one command per line:
  - `size W H` resizes the terminal.
  - `relaunch` closes the session and opens a new one on the same data and state, at the same size.
  - `keys j J ctrl+r enter esc space tab ...` presses keys in order.
  - `type "text"` types into the open field.
  - `outside "Old" "New"` retitles a task from another process, as the web or phone would; `disk` then makes ordo look at the file.
  - `status "text"` asserts the status line.
  - `frame <label>` compares the screen, colours stripped, with the section `-- frame <label> --`.
  - `clipboard <label>` compares the system clipboard, redirected to a file, with `-- clipboard <label> --`.
  - `saved <label>` compares an outline of the file on disk, each description after a `¶`, with `-- saved <label> --`; `saved-other <label>` does the same for the second project.

`go test ./internal/app -run TestScript -update` rewrites the `frame` and `saved` sections from what the model does; read the diff before committing it. Prefer `saved` and `status`, which survive a restyle: keep `frame` for what only the screen shows, at most one or two per script.

## Command line scripts

Same txtar shape, but each `ordo` line runs the real `main` in a process of its own, on a temp data dir, home and config, with no terminal, and the scripts run in parallel. What a script can't set up, such as a history entry that can't be removed, a write made while a prompt waits or a property over random input, is a Go test in the same package (`internal/cli/history_test.go`, `category_fix_test.go`). `-- seed <path> --` and `-- seed.json --` import a project, `-- file <path> --` writes a file under the work dir, and `-- output --` holds the transcript of the whole session, stderr lines behind `2>` and a failing exit code as `[exit 1]`. In `-- script --`:

- `ordo ...` must succeed, `! ordo ...` must fail. `'single'` quotes keep their bytes, `"double"` quotes take Go's escapes; `$` means nothing but in `$WORK`, `{id:Title}`, `{short:Title}` and `{project:Name}`.
- `has "text" ordo ...` runs a command whose output is too long to keep and looks for the text.
- `stdin "text"` feeds the next command, `cd dir` moves, `write path "content"` and `cat path` touch files.
- `outside "Old" "New"` retitles a row as another writer would.
- `start ordo serve ... unix:$WORK/s` and `stop` run the daemon.

`-update` rewrites the `output` sections from what the binary printed; read the diff. Random IDs and times are numbered or blanked, seeded IDs stay. `TestEveryCommandAndFlagHasAScript` goes red until a new command or flag runs in a script, with `--json` too.

## Edits

`TestOpsRoundTrip` applies random ops of every App action to random boards, and for each op that lands checks that the file stays valid and reads back as written, that the op `Perform` sends replays on the earlier project to the same result and changes nothing a second time, and that `Undo` gives the earlier project back. `TestEveryAppActionHasAGenerator` goes red until a new App action has its generator in `opGens`. A failure names the seed and step; `go test ./internal/operations -fuzz FuzzOpsRoundTrip` searches more seeds.

## Markdown

A change to `internal/markdown` (the tokenizer, `Render` or an edit helper) adds a case to `testdata/markdown/tokenize.json` or `edit.json`, inputs only, then `go test ./internal/markdown -update` fills the expected output; read the diff. The Go tests, `MarkdownTest.kt` and `markdown.test.ts` check the same files through each binding. See `docs/markdown.md`.

## Performance

The TUI must never wait on the disk: a key's `Update` stays under one frame (16 ms), whatever an fsync costs. `internal/app/perf_test.go` drives the real model (`newSession`) on a board the size of the sonar project, 15 categories and 420 nested rows with descriptions, and `fsutil.SetSyncDelay` makes every fsync wait, standing in for a slow disk (WSL, a network mount).

| Test | What it holds |
|---|---|
| `TestPerfKeysThresholds` | on a fast disk, navigation `Update` under 5 ms, `View` under 20 ms, every other action (fold, nest, undo, search, filter, status) under 100 ms. These catch a 10x regression, not a 20% one, so they hold on a loaded CI machine |
| `TestPerfSlowFsyncKeepsKeysUnderAFrame` | with a 50 ms fsync, no key's `Update` takes 16 ms, over every action twice and 100 `j`/`k` pairs |
| `TestPerfCursorFlushNeverBlocksUpdate` | the 500 ms cursor flush runs while keys arrive and none stalls |
| `TestPerfTwoSessionsOneDataDir` | two sessions on one data dir, moving and polling the disk, each stays under a frame and both cursors survive |
| `TestPerfSwitchProjectAfterSavesLandUnderSlowFsync`, `TestPerfLeavingWaitsForTheOpenProjectsSave` | switching project stays under a frame once the saves have landed; with a save in flight it waits for that save, on purpose |
| `TestPerfOutsideChangeUnderSlowFsync` | an outside change picked up by the disk tick, with a save in flight, stays under a frame |
| `TestPerfStartupWithFiftyProjects`, `TestPerfIdleTick` | start-up and the picker with 50 projects, and the cost of a tick when nothing changed |

`ORDO_PERF_REPORT=1 go test ./internal/app -run TestPerfReport -v` prints each action's slowest `Update` with no delay and with 50 ms; run it before and after a change that touches a write path.

The drain is tested apart: `internal/data/state_writer_test.go` holds the queue's order, coalescing and `Close`, and `internal/app/drain_test.go` checks that `q` and Ctrl+C land a queued fold, filter and cursor, and that a real `ordo` process (`TestRunHelper`, re-run by the test) lands them on SIGTERM, SIGINT, SIGHUP and two signals in a row, with fsyncs of 400 ms. These do not run under `-race`: its overhead makes the frame budgets flaky.

```
go test ./internal/app -run 'TestPerf|TestQuitLands|TestSignalsLand'
go test ./internal/data -run 'TestQueued|TestClose'
```
