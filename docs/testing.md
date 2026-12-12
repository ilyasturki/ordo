# Where a test goes

A new behaviour gets its test in the layer that runs it the way it is used.

| Behaviour | Test | Run |
|---|---|---|
| A key, mode, dialog or frame of the TUI | a script in `internal/app/testdata/script/` | `go test ./internal/app -run TestScript` |
| An edit (`internal/operations`) | its own test, and a generator in `property_test.go` for a new App action | `go test ./internal/operations` |
| Reading or writing the data dir (`internal/data`) | a test in its package; a `Store` method taking a project id joins `badIDProbes` | `go test ./internal/data` |
| The web app | a spec in `web/e2e` | `just web-e2e <spec>` |
| The phone app | a Compose test in `native/android/app/src/androidTest`, a JVM one in `src/test` | `just native-ui <serial>`, `just native-test` |

## TUI scripts

A script is a txtar file: a comment saying what it checks, then sections. It runs the model `ordo` itself builds (`newSession`) on a temp data dir, at 80x24, with the clock fixed at 2026-06-01 12:00 UTC. Each command's `tea.Cmd` runs to completion and each save lands before the next line.

- `-- seed <path> --` imports a project file, its path from the repo root; `-- seed.json --` holds one inline. `internal/app/testdata/script/board.json` is the shared board. A `-- other.json --` section seeds a second project beside it.
- `-- script --` holds one command per line:
  - `size W H` resizes the terminal.
  - `keys j J ctrl+r enter esc space tab ...` presses keys in order.
  - `type "text"` types into the open field.
  - `outside "Old" "New"` retitles a task from another process, as the web or phone would; `disk` then makes ordo look at the file.
  - `status "text"` asserts the status line.
  - `frame <label>` compares the screen, colours stripped, with the section `-- frame <label> --`.
  - `saved <label>` compares an outline of the file on disk, each description after a `¶`, with `-- saved <label> --`; `saved-other <label>` does the same for the second project.

`go test ./internal/app -run TestScript -update` rewrites the `frame` and `saved` sections from what the model does; read the diff before committing it. Prefer `saved` and `status`, which survive a restyle: keep `frame` for what only the screen shows, at most one or two per script.

## Edits

`TestOpsRoundTrip` applies random ops of every App action to random boards, and for each op that lands checks that the file stays valid and reads back as written, that the op `Perform` sends replays on the earlier project to the same result and changes nothing a second time, and that `Undo` gives the earlier project back. `TestEveryAppActionHasAGenerator` goes red until a new App action has its generator in `opGens`. A failure names the seed and step; `go test ./internal/operations -fuzz FuzzOpsRoundTrip` searches more seeds.

## Markdown

A change to `internal/markdown` (the tokenizer, `Render` or an edit helper) adds a case to `testdata/markdown/tokenize.json` or `edit.json`, inputs only, then `go test ./internal/markdown -update` fills the expected output; read the diff. The Go tests, `MarkdownTest.kt` and `markdown.test.ts` check the same files through each binding. See `docs/markdown.md`.
