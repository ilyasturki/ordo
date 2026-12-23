# <img src="assets/logo.svg" width="40" height="40" alt="" align="top"> Ordo

A local-only project planner for the terminal, run entirely from the keyboard. Name a top-level note after a version (`v1.3.0`) and `g+` or `gm` bumps it in place, `gn` starts the next one. It is a single binary that keeps each project in a plain JSON file. The terminal app never touches the network; `ordo serve` adds an opt-in [Android app](#on-the-phone) and [web app](#web).

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/demo-dark.gif">
  <img alt="Ordo demo: capture a task, move it to a version, paste a checklist, mark a range done, search, undo, filter, bump the version and switch project, with past versions folded one per row" src="assets/demo-light.gif">
</picture>

[![CI](https://github.com/ilyasturki/ordo/actions/workflows/ci.yml/badge.svg)](https://github.com/ilyasturki/ordo/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/ilyasturki/ordo)](https://github.com/ilyasturki/ordo/releases/latest)
[![AUR version](https://img.shields.io/aur/version/ordo)](https://aur.archlinux.org/packages/ordo)
[![License: MIT](https://img.shields.io/github/license/ilyasturki/ordo)](LICENSE)

## Install

Ordo runs on Linux and macOS.

### Homebrew

```bash
brew install ilyasturki/ordo/ordo
```

### Arch Linux (AUR)

```bash
yay -S ordo       # build from source
yay -S ordo-bin   # prebuilt binary
```

### Nix

Run without installing:

```bash
nix run github:ilyasturki/ordo
```

Or pin it in your system flake (x86_64-linux, aarch64-linux and aarch64-darwin):

```nix
inputs.ordo.url = "github:ilyasturki/ordo";
# environment.systemPackages = [ inputs.ordo.packages.${pkgs.stdenv.hostPlatform.system}.default ];
```

### Go

```bash
go install github.com/ilyasturki/ordo/cmd/ordo@latest
```

### Prebuilt binary

Grab `ordo-linux-x64`, `ordo-linux-arm64`, `ordo-darwin-x64` or `ordo-darwin-arm64` from the [releases page](https://github.com/ilyasturki/ordo/releases), `chmod +x` it and put it in your `$PATH`. On macOS, a binary downloaded with a browser also needs `xattr -d com.apple.quarantine <file>`.

### From source

```bash
go build -o ordo ./cmd/ordo
```

To try a change, `just run` runs from source on a fresh copy of your data and config in `~/.cache/ordo-run`, so a dev build never writes the real files (`just run-real` runs on them).

## Quick start

```bash
ordo                        # open the project linked to this directory, or the picker
ordo -p ferry               # open a project by name
ordo -p ferry --task <id>   # open with the cursor on a task
ordo pick                   # open the project picker
ordo pick fer               # open the project `fer` names: a unique prefix or part of a name; several open the picker filtered
ordo project link <project> # link this directory to a project
ordo project unlink         # remove this directory's link
ordo project group ferry Work # put a project in a group ("" takes it out)
```

The first run creates an empty `Default` project. In the TUI, `A` adds a top-level note beside the cursor (above from a note's title, below from a row inside it), `a` a task (on the project row, a top-level one), `space` cycles its status, `gj` lists the top-level notes to jump to one, `gi` shows its details, `u` and `ctrl+r` undo and redo, and `?` shows every key and what each mark on a row means, all at once on a large terminal and in pages (`tab`, `shift+tab`) on a smaller one; type there to search, move between matches with the arrows and run one with `enter`. `gc` shows the changelog, and so does `ordo changelog` in a terminal, to pipe into a pager. In the picker (`ctrl+p`), `l` links this directory to the focused project, and on the row marked `(linked)` it unlinks it. `p` pins the focused project to the top, or unpins it, and the rest follow by last change, newest first. `m` puts the focused project in a group, such as Work or Perso: it lists the groups in use, the current one marked, then No group and New group…, and the picker then lists each group under its name, the projects without one last.

## Features

- `g+` and `g-` add or take one from the patch of the version in a top-level note's name (`v1.3.0`, `v1.3.0 - polish`); visual mode has no version bump, its `g` jumps to the top. `gm` and `gM` bump the minor or the major. Only the digits change, so a label or a suffix stays. `gn` adds the next version's note instead: `v1.3.0 - polish` gives `v1.4.0`, without the label, on the newest side of the versions you have, with its name open in the editor.
- `m` moves the focused row, or a whole visual range, under any other top-level row, a nested note, or to the top level, at its end. `M` does the same into another project: it asks for the project, then for the row there or the top level, and `u` brings the rows back to both. `/` filters the list.
- A task or a note holds tasks and notes, as deep as you like: `>` nests a row one level under the one above it and `<` takes it back out one level, out of a top-level note to the top level, right below that note; in the list `L` and `H` do the same. A note with rows under it works as a heading, one per meeting for instance, its notes and to-dos under it. `gA` adds one right after the focused row, at its level: name it, and each `enter` adds a task inside it, until an `enter` on an empty one; `esc` stops there too. Each level sits four columns in, joined to its parent by faint lines drawn from the parent's status mark. A row with rows under it reads bold and says so after its title: `▾ 1/3` when open, `▸ 1/3` when folded, the tasks done out of all those under it at any depth. A parent task keeps its own status; `za` folds it. A top-level note or a top-level task with rows under it is drawn as a card titled by it, `▼` with a rule to the right edge when open and `▶` when folded, with its count and its pin mark. Top-level tasks with no note above them in the same run share one headerless card, and `j`/`k`, `J`/`K` and `v` treat them as plain rows. A sub-category from an older file opens as a note holding its rows.
- `gp` pins a top-level row: pinned ones come first, marked `↑`. A name another top-level note already has offers to number this one or the other, as in `Fix (2)`, or to merge them. A taken name ending in a number, as in `Sprint 3`, also offers to shift the others up (`3 → 4, 2 → 3, then 1 → 2`) or down, in either direction the rename goes (renaming `3` to `1` among 1, 2, 3 gives `2 → 3, 1 → 2, then 3 → 1`), each one a number, and the next free number up and down, in the TUI with `U`, `D`, `u` and `d`; the apps follow.
- The keys are vim's where vim has one: `j`/`k`, `gg`/`G`, `{`/`}` between top-level rows, `/` then `n`/`N`, `v` for a visual range, `za` to fold or unfold a row and `zc`/`zo` for all of them, `zz` to center. `J`/`K` at a top-level note's edge go into the next or previous top-level note, past the separators and tasks between them. `J`/`K` into a folded card open it and move in; the opposite `J`/`K` right after takes the row back out and folds it again, and one `u` undoes both. `ze` shows a long row in full, and `z+` and `z-` show more or fewer rows of every long title and description, 3, 6, 10 or whole, until ordo quits.
- `B` lays the project out as a board: one column per top-level row with rows under it, and a “Top-level tasks” column for each run of loose top-level tasks and notes (top-level separators stay in the list and are left off the board, which `J`/`K` and `>` step over), `←`/`→` or `{`/`}` between columns, `j`/`k` inside one, `ctrl+d`/`ctrl+u` a band down or up, and `H`/`L` (or `shift+←`/`shift+→`) carry the row, with its children, to the end of the next or previous column (under that column's row, or to the top level in a “Top-level tasks” one), the cursor following it, one `u` to undo. Columns sit in bands of ten rows, three to a band at 120 terminal columns and five at 200; a fold makes a column thin, a column that outgrows its cell scrolls with `▼ n more` and `▲ n` marks, and under 60 columns the list shows again. Every key of the list still works on the cursor row, the filter, the search and `v` included, and `B` again returns to the list. Each device remembers the choice per project.
- Every text field, from a title to the help search, takes the readline keys: `ctrl+_` (or `ctrl+/`) undoes the last change a word at a time, `ctrl+w`, `alt+d`, `ctrl+k` and `ctrl+u` kill and `ctrl+y` yanks the kill back, in any field, `ctrl+t` and `alt+t` swap characters and words, `alt+u`, `alt+l` and `alt+c` change a word's case, and `alt+<` and `alt+>` go to the start and end. The help search keeps `ctrl+d` and `ctrl+u` for paging.
- `esc` in a title, name, note, separator label or description being edited saves it as `enter` does, so no text is lost to a reflex `esc`, and `u` takes the edit back. A new row left empty still goes away. A name another top-level note or project holds keeps the editor open, and a second `esc` drops the edit. Search, the filters, a command's prompt and the pickers keep `esc` as cancel.
- `ctrl+g` in a title, name or description being edited opens its unsaved text in `$VISUAL` or `$EDITOR`. Back from the editor, the field holds the new text, a title on one line, and `enter` or `esc` saves it as usual. In the description editor, `ctrl+g` no longer selects all. An editor that exits with an error leaves its file in place, and the status line names it.
- A description is markdown. The editor opens as a dialog with the task's title and the keys in its border, and the text is highlighted as you type. `shift+enter` starts a new line and carries a list or a checkbox on (an empty item ends the list), `tab` and `shift+tab` indent and outdent a list item, `alt+x` ticks or unticks a checkbox, and `ctrl+o` then `b`, `i`, `c` or `k` wraps the selection in bold, italic, code or a link, `1`, `2` or `3` makes a heading and `-` a bullet, and `~~text~~` is struck through. Typing `*`, `_`, a backtick, `[` or `(` over a selection wraps it, `[`, `(` and a backtick close themselves, and a URL pasted over a selection makes a link. `ctrl+l` swaps the dialog for a page that fills the screen, with the line and column and the word count under the text, and back; the next editor opens as the one you left. In the list, a collapsed row ends with a chip of its description's checkboxes, `☑ 1/3` or `☐ 0/4`, plus `▣ 2` for images, and `zd` draws the markdown without its markers.
- `gs` swaps a task's title and its description: the description's first line becomes the title, and the old title heads the rest of the description. With no description, the status line says so, and `u` takes the swap back.
- `shift+enter` in a task's title being edited keeps the text before the cursor as the title and moves what follows to the top of the description, as one undo step, then opens the description editor there. At the end of the title it saves the title and opens the description.
- Typing a path in a title, a note, a separator or a description (a word starting `/`, `~/`, `./` or `../`, relative to where ordo runs) opens the matching files under the field, directories marked `/`, hidden ones only after a `.`. `tab` completes the picked one and goes into a directory, `↑`/`↓` or `ctrl+p`/`ctrl+n` pick, and `esc` closes the list, while a second `esc` saves the edit.
- `gy` copies a part of the focused row: its title, its description, an ID, URL, image path, path or number written in it, or the row's own ID and its top-level note's (`gi` shows the ID; the CLI takes it). `y` copies the title alone. A path is one starting `/`, `~/`, `./`, `../` or `file://`, copied as typed.
- `_` adds a separator below the focused row, or above the top-level note whose title the cursor is on, and `-` (or `o`) adds a note: a line of free text among the tasks, led by a dash under the status column and lined up with the titles, with no status, that moves, cuts, copies and deletes like a separator. A note takes a description and images as a task does, with the same keys and the same `¶`. Under a filter, a separator always shows and keeps every key it has without one. Under a status or priority filter a note stays, with the notes under it, and a row that shows keeps the rows it sits under; a tag filter shows a note only when it holds its tag. A note copies as `> text`, and a pasted or imported `> ` line comes back as one. `c` turns the focused task into a note, dropping its status and priority, and a note into a todo task, the description and the rows under it kept both ways; on a visual range, every row follows the first.
- Every dialog is a list: `↑`/`↓` or `j`/`k` move, `enter` picks, `esc` cancels, and the underlined letter or the leading digit picks at once. A delete of a row that holds others offers Delete, Keep its rows (`s`) and Cancel, and `y` and `n` still answer any question.
- `p` on several lines of text asks how they should land: one task per line, one task with the rest as its description, every line joined into one title, or appended to the focused task's description. A markdown checklist keeps its `[x]` and `[~]` statuses, its headings become separators, and each indented bullet or `> ` line goes under the row above it, level by level. `x` cuts a task, and `p` puts it back elsewhere with the same ID. Pasted in another project, the cut rows leave their project's file and keep their IDs unless the new project already holds one, and `u` there puts them back; rows changed since the cut stay put, and the status line says so.
- `p` with an image on the clipboard attaches it to the focused task or note, and so does dropping image files on the terminal; in the description editor, `ctrl+v` and a drop insert it at the cursor. Ordo copies the image into `attachments/` next to the project files, so it syncs with them, and the description references it as `![name](attachments/<hash>.png)`. The description shows it as `▣ name` and the title row as `▣` (`▣2` for two), descriptions expanded or not. `gx` opens it in the desktop's image viewer, `gi` lists its path, size and pixel size, and `gy` copies its path. An image another machine hasn't synced yet reads `▣ name (not synced yet)`. Text copied out of ordo (`y`, `Y`, a visual `y` or `Y`) and `ordo export -f markdown` point the reference at the file's absolute path instead, so an agent handed the text can open it, and a visual copy lists each task's images under its bullet.
- `h` lowers and `l` raises the priority (`ctrl+x`/`ctrl+a` too) through five levels, on a task or on every task of a visual selection, and `t`/`T` set one of four tag dots, on a task, a separator or a note, which `gt` copies and `p` paints. `t` starts at a dot no other open task of the card wears, then steps through the others, those in use included, and back to none. `f` filters by status, priority, top-level row, section or tag, and its `Only in` row, or `gf` on a top-level note or a row inside one, sets a status, priority or tag filter for that card alone, whose header then reads `[filtered]`; a card the filter hides tasks in ends with an `(N hidden by the filter)` row, and `enter` on it shows them, marked `(filtered out)`. The row stays and reads `(hide the N filtered out)`: `enter` on it, `esc` or leaving the card hides them again. A separator stays a separator, with a faint `· 2 hidden` after its label when the filter hides rows of its section; `J` and `K` past it land at the end of the section above or the start of the one below. A task an edit or a `J`/`K` takes out of the filter stays, marked `(filtered out)`, until the cursor moves off it. `F` turns the filter off and back on without losing what it holds, and a change in `f` turns it on again. Each project keeps its filter across restarts and on every device.
- Each project is one JSON file, written atomically, which Syncthing can carry between machines. If Syncthing or another program changes the file while it's open, the TUI merges it within a second, with the cursor on the same row, and says so; a dialog or an input left open waits until it closes. Your edits stay, even one a sync tool replaced after it saved. Only two values for the same field ask: one key keeps yours, theirs or both, `esc` keeps theirs, and `u` takes it back. Conflict copies are Syncthing's to report: Ordo ignores them.
- [Task commands](#task-commands) are opt-in keys that hand the focused task to a program of yours.

## On the phone

Ordo has an Android app, a native one in Kotlin and Jetpack Compose, synced through `ordo serve`. The app keeps a copy of every project, so it opens at once and works without signal: an edit shows right away, waits in a queue, and reaches the project files the next time `ordo serve` answers, even with the app closed. It runs the edits through the TUI's own Go code, and `ordo serve` replays the queue through that code under the same project lock, so an edit sent twice, or landing after another device changed the file, never overwrites anyone. An open app syncs as soon as a project file changes on the server. The APK comes with each [release](https://github.com/ilyasturki/ordo/releases).

It feels like Google Tasks and behaves like the TUI. Projects are tabs over a pager that follows the finger. The top bar names the top-level note taking most of the screen, and one `+` opens a sheet to add tasks under it, or at the top level; held, it adds a note, a separator, a top-level note or a project instead. The sheet rides the keyboard, and back, a swipe down or a tap outside saves what it holds. Finished tasks stay in place, struck through. Tap a task's circle to step its status, open it to read its description rendered and tap the text to edit it, or to edit its title, images, status, priority, tag and subtasks, and long-press a row to drag it. A note starts with a dash under the status circles, its text lined up with the titles, and its description's first lines under it. A separator opens to its label and its tag, a note to its text, description, images and tag. A task's ⋮ turns it into a note, and a note's back into a task, the description kept. A top-level note's menu renames it, adds a separator or a note to it or a separator above it, pins it first, or deletes it, and a long press on a tab or a note's header opens the project's top-level rows, to drag them into order or tap one to go to it. The top bar's ⋮ renames the project, sets its group, adds a top-level note above the one in sight, opens the top-level rows and the overview, deletes the project and leads to Settings, and a tap on the open tab renames it too. The overview lays every top-level note, and the top-level tasks, out as columns on one canvas: pinch to zoom, tap a row to open it, double-tap a header to go back to the list there, and hold a row to drag it to another column; pinching in on the list opens it too. The tabs keep the TUI picker's groups, a divider between one group and the next. Search and Filter sit in the top bar, with the TUI's rules, and every edit offers Undo, apart from a status step short of done. A title edit that crosses one made elsewhere shows the file's text and offers Keep mine; a description being typed keeps both texts, the other one first.

A task's thumbnails open a full-screen viewer, and new images come from the photo picker or the camera, even with no signal: a photo waits on the phone with the edits. Settings → Version opens the changelog, and Settings → Devices names the server and lists the paired devices, signs one out, and shows the code and link that pair a new one.

The TUI doesn't watch the file: once an edit from the app lands, the TUI's next edit is refused and marked, and `r` shows the change, dropping the TUI edits made since.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/phone-dark.png">
  <img alt="The Ordo app on a phone: the ferry project's tasks under the project tabs, a task with its description, status, priority, tag and subtasks, and the sheet adding a task" src="assets/phone-light.png">
</picture>

```bash
ordo serve --base-url https://ordo.example.com   # listens on 127.0.0.1:7319
ordo serve pair                                  # a one-time link and QR code to scan or paste in an app
ordo serve passphrase                            # optional: sign in without a link
ordo serve devices                               # the paired devices; ordo serve revoke <id>
```

The server speaks plain HTTP, so keep it on loopback behind a TLS reverse proxy: the app sends plain HTTP only to `localhost`, `127.0.0.1` and the emulator's host. A paired device stays signed in as long as it's used at least once a year.

To pair the Android app, tap Scan the code on its sign-in screen and point the camera at the code `ordo serve pair` prints, or at the one Devices → Pair a new device shows on a device already signed in, or paste the link; scanning needs Google Play services. The link starts with the address `--base-url` gave the server; `ordo serve pair --base-url` overrides it for one link. A server with a passphrase also offers it on the sign-in screen once you type the server's address. Revoking a device also signs out the devices it paired. Anywhere outside `/api`, the server answers a short plain-text page. On NixOS, the flake's module runs it as a service:

```nix
imports = [ inputs.ordo.nixosModules.default ];
services.ordo-web = { enable = true; user = "alice"; baseUrl = "https://ordo.example.com"; };
```

## Web

Ordo also runs in the browser, built from `web/`. Edits go through the same Go code as the TUI and the app, compiled to WebAssembly. Two builds come out of it: `nix build .#web-site` is the public site, with the app at `/app/` keeping its projects in the browser, and `nix build .#web-private` is the app alone, served at `/` on the same host as `ordo serve`, whose `/api` your reverse proxy forwards. Both are static files, so `ordo serve` and `nix build` stay free of node. Both builds sign in to `ordo serve` with a pairing link or its passphrase and then work on its projects, as the Android app does. A project moves in and out as its JSON file. `just web-dev` runs it locally, and `just web-check` tests it in Chromium, Firefox and WebKit.

It looks like the phone app and follows the system's light or dark theme. On a phone it is the app's one list under the project tabs: a task opens as a page, and `+` opens the sheet to add one. On a wider screen the projects are a list on the left and the open task sits beside its list. Statuses, priorities, tags, subtasks, notes, separators, folds, search, the filter and images work as they do on the phone, and every edit offers Undo. Drag a row with the mouse, or hold it with a finger, to move it with its subtasks, and drag top-level rows into order on their page; the list scrolls at its edges. A top-level task or separator dragged in the list stays at the top level, between the notes, and those that follow a note sit clear of it. The project menu renames, groups, exports or deletes the project, adds a top-level note above the one in sight (from the overview or the top-level rows page, the first on screen), orders the top-level rows, and imports a project file. A top-level note's menu puts a separator above it or inside it. The projects and their images stay in the browser's storage, a signed-in server's as a copy that syncs with it.

On a keyboard the web app takes the TUI's keys: `j`/`k` or the arrows move, `gg` and `G` jump to the ends, `za` folds, `enter` or `e` opens and edits, `a` adds a task, `-` or `o` a note, `_` a separator (above a top-level note, from its title) and `A` a top-level note. `x` or `space` steps the status, `h`/`l` (or `ctrl+x`/`ctrl+a`) the priority, `t` the tag, `c` turns a task into a note and back, `J`/`K` move a task, `>`/`<` nest it, `m` moves it under a top-level note or to the top level, and `d` deletes it. `B` or the header's Overview button swaps the list for a mosaic of cards, one per top-level note holding rows and one for the top-level tasks, in which a click on a row opens it, a click on a card's title goes back to the list there, a dragged row moves to another card and `H`/`L` carry the selected row to the card before or after. `u` and `ctrl+r` undo and redo, `/` searches, `f` opens the filter and `F` turns it off and on, `esc` goes back to the list and `?` lists the keys.

## CLI

Most of what the TUI does has a command, for scripts, agents and quick edits. Every command that reads or changes a project takes `-j` for JSON output, errors included, and an add or an edit then prints the row, category or project it made, with its `id`.

A command names a row by its ID, its title or the first 4 characters or more of its ID, and `tasks -l` shows a short ID for each; when several rows match, it lists them and changes nothing. A project is named with `-p` or by linking the directory (`ordo project link`): without either, a command that writes refuses, and one that reads says which project it reads. `ordo undo` takes back the last change a command made, up to 20, as long as nothing else has written the project since; `ordo undo -p <project>` brings back a deleted one, its folder link included.

```bash
ordo task add -C next "Retry uploads on a flaky connection"   # capture
ordo tasks --open -C v1.3.0                    # what's left, with the rows it sits under
ordo tasks -s todo,completed --search upload   # by status, and by words in titles and descriptions
ordo tasks -l                                  # with short IDs; long titles are cut unless --full
ordo categories --rows                         # every top-level row in order: categories, tasks, separators
ordo task add --parent <id> "Decrypt on apply" # under a task or a note
ordo task add --kind note "Standup" -C next    # a note; --kind separator adds a separator, its label optional
ordo task add --top "Renew the domain" "Call Sam" # several at once, at the top level
ordo task add --before <id> "Write the test"   # where: --before/--after a row, or --first in the list
printf 'Why\nHow\n' | ordo task add -C next "Retry" --description - # a description from stdin
ordo task edit <id> --kind note                # a task becomes a note heading its rows, and back with --kind task
ordo task move <id> v1.3.0                     # plan it
ordo task move <id> --parent <id>              # nest it; --top lifts it out, --before/--after <id> place it
ordo category add "dispatch 5"                 # placed by its name, and says where; --before/--after, --first, --last
ordo category move v1.3.0 --first              # or --last, --before/--after <name>, --up/--down [n]
ordo task add -C 'CI\/CD' "Cache the runner"   # a category whose name holds a "/"
ordo tasks -C <id>                            # -C also names a top-level task or note by its id, with the rows under it
ordo task delete <id> <id> -y                  # without --yes, a script gets an error instead of a prompt
ordo task status <id> <id> completed           # several rows, all or none
ordo category show v1.3.0 -l                   # a category and its rows
ordo undo                                      # take the last change back
ordo export -f json -o ferry.json              # snapshot
ordo import ferry.json -n ferry-copy           # load it back as a new project
wl-paste -t image/png | ordo task attach <id> - # attach a screenshot (or a file instead of -)
ordo task show <id>                            # its images, by absolute path
ordo attachments path                          # the directory the images live in
ordo attachments prune                         # images no task references nor `ordo undo` could bring back (--yes removes them)
```

Categories read top to bottom. A numbered series (`v1.4.0`, `dispatch 5`) runs the way it is sorted now; out of order, or with only two members, it follows the other sorted series, and failing those the way most of it runs. `category add` puts a new number beside the closest one among the members in order, and any other name just above the first numbered category; `category edit` moves a category renamed to a new number to its place; `category move` warns when the moved category ends out of order, with a command that puts it right when there is one, and stays quiet when the move leaves the series sorted.

The Markdown `ordo export` writes reads back with `ordo import` as the same rows: a `##` heading per category, the tasks and separators outside them as they are, a `***` line closing a category before them, `<!-- pinned -->` above a pinned heading or row, and a category's description under its heading, after `<!-- description -->`, indented four spaces. The JSON export holds everything.

Run `ordo --help` for the rest: projects, categories, config and completions.

## Configuration

Config lives at `~/.config/ordo/config.json`. The options screen (`,`) edits the first five keys below, and `ordo config set <key> <value>` sets `status_display` and `copy_via`.

| Key | Values | Default | Description |
|-----|--------|---------|-------------|
| `status_display` | `icons`, `text` | `icons` | The status column as `[x]` glyphs or as words |
| `priority_color` | `full`, `icon`, `none` | `full` | Color the whole title, the priority arrow alone, or nothing |
| `show_shortcut_bar` | `true`, `false` | `true` | The key hints along the bottom of the screen |
| `expand_descriptions_by_default` | `true`, `false` | `false` | Whether descriptions start expanded; `zd` toggles them |
| `show_category_counts` | `true`, `false` | `false` | Done / total after each top-level note |
| `copy_via` | `osc52`, `wl-copy` | `osc52` | How copies reach the system clipboard: the terminal's OSC 52, or `wl-copy` (`pbcopy` on macOS) |
| `task_commands` | list | none | Keys that run a program on the focused task, below |

`ORDO_CONFIG_PATH` and `ORDO_DATA_PATH` move the config and data directories. `ORDO_CONFIG_PATH` also takes a path ending in `config.json`.

### Task commands

`task_commands` binds keys in the TUI to programs that act on the focused task, such as filing it in another tool. None are set by default.

```json
{
  "task_commands": [
    { "key": "gr", "label": "notify", "prompt": "message", "run": ["notify-send", "--app-name=ordo"] }
  ]
}
```

| Field | Required | Description |
|-------|----------|-------------|
| `key` | yes | One character (`w`), or `g` or `z` followed by one (`gr`). A key a built-in shortcut already uses is refused at launch. |
| `label` | yes | Name shown in `?` and the shortcut bar. |
| `prompt` | no | Asks for one line first; Enter on an empty line cancels. |
| `run` | yes | Program and arguments, run directly, never through a shell. |

The command runs in the background. It gets the task through environment variables: `ORDO_PROJECT_ID`, `ORDO_PROJECT_NAME`, `ORDO_TASK_ID`, `ORDO_TASK_TITLE`, `ORDO_TASK_DESCRIPTION`, `ORDO_TASK_IMAGES` (the absolute paths of its images, one per line), `ORDO_CATEGORY` (its name, which `-C` resolves), `ORDO_CATEGORY_ID` and `ORDO_INPUT` (the prompt's answer). The first line it prints shows in the status line. A non-zero exit shows as a failure with the first line of its error output.

## Data

```
~/.local/share/ordo/
├── projects/
│   ├── <id>.json          one project per file
│   ├── <id>.view.json     its folds and filter, on every device
│   └── .directories.json  which directory opens which project
├── state.json             this machine's cursors and project open times
└── web.json               devices paired with ordo serve
```

Edits save in the background as you make them, and `u` / `ctrl+r` undo and redo them within a session. Only `projects/` belongs in a sync folder; add `(?d)*.tmp` and `*.lock` to `.stignore` so the write and lock sidecars stay local. [`docs/file-format.md`](docs/file-format.md) documents the format for any other app that reads or writes these files.

## License

[MIT](LICENSE)
