# File format

Version 0.9.0, released as phasionary, carried its own sync, made of a change journal, a SQLite server and a web app. Each change to the data model had to be taught to all three. The server was never deployed, and Syncthing already carried the files between machines, so the whole stack was removed. Ordo syncs through these files alone. Its Android app, synced through `ordo serve`, lives in this repository and edits them through the same code as the TUI, under the same lock. Any other client works on the files described here.

## Layout

```
~/.local/share/ordo/       or $ORDO_DATA_PATH
├── projects/
│   ├── <id>.json                one project per file
│   ├── <id>.json.tmp            a write in progress
│   ├── <id>.json.lock           flock for that project and its view file
│   ├── <id>.view.json           what every device shows of it, see Views
│   ├── .directories.json        which directory opens which project, see Directory links
│   ├── .directories.json.lock   flock for that file
│   ├── .global.lock             flock for creating and renaming projects
│   └── attachments/             images, see Images
│       ├── <hash>.<ext>             one image, never rewritten
│       └── .<hash>.<ext>.*.tmp      a write in progress
├── writes/<id>                  the versions local writers made of one project, see Edits from outside
├── recovery/                    versions a merge could discard, see Edits from outside
├── undo/<id>/                   what `ordo undo` can take back, see Command line undo
├── state.json                   this device's UI state
├── state.json.lock              flock for that file
└── web.json                     devices paired with `ordo serve` and who paired them, mode 0600
```

Only `projects/` travels between devices, `attachments/` included, and with it each project's folds and filter and the directory links. `state.json` holds cursor positions, when each project was last opened there and which projects this device shows as a board (`boards`); it belongs to one device and stays there, and so do `writes/`, `recovery/`, `undo/` and `web.json`, which holds hashes of the paired devices' tokens and of the pending pairing codes, and which device paired which so that revoking one revokes those it paired. The config file, `~/.config/ordo/config.json`, is per device too.

A file in `projects/` is a project only when its name is `<id>.json`, `<id>` is a valid ID, and the `id` inside the file is that same `<id>`. An ID holds no dot, so `<id>.view.json` and `.directories.json` are never projects. Ordo reads those two by their exact names and ignores every other file in the directory, from the `.tmp` and `.lock` sidecars to renamed and conflict copies.

## Project JSON

```json
{
  "schema": 6,
  "id": "872e2818-9fd7-44c6-e33e-e6ef4c934ef0",
  "name": "Default",
  "created_at": "2026-05-23T16:37:34Z",
  "updated_at": "2026-10-07T09:12:03Z",
  "tasks": [
    {
      "id": "de2e32f7-b882-b2cb-309a-9048dbf3936c",
      "kind": "note",
      "title": "Feature",
      "status": "",
      "created_at": "2026-05-23T16:37:34Z",
      "updated_at": "2026-05-23T16:37:34Z"
    },
    {
      "id": "9652ac64-1187-6d0e-3f4c-5a2b7d8e9f01",
      "parent_id": "de2e32f7-b882-b2cb-309a-9048dbf3936c",
      "title": "Build the main dashboard",
      "status": "in_progress",
      "created_at": "2026-05-23T16:37:34Z",
      "updated_at": "2026-06-02T18:40:11Z",
      "priority": "high"
    }
  ]
}
```

A project is one list of rows, `tasks`, in the order the tree reads top to bottom. A row with no `parent_id` is a top-level row. What earlier versions called a category is a top-level note and its rows are the rows under it. Where this page says "category", it means a top-level note that holds rows.

Fields marked optional are left out of the file when empty or zero, and a reader treats a missing one as empty or zero.

### Project

| Field | Type | Rule |
| --- | --- | --- |
| `schema` | integer | Format version, see [Schema](#schema). Missing means 1. |
| `id` | string | Same as the filename. |
| `name` | string | One line. Unique across projects, compared trimmed and case-insensitive. |
| `group` | string | Optional. One line, trimmed. See [Groups](#groups). |
| `created_at` | timestamp | |
| `pinned` | boolean | Optional. `true` lists the project first. See [Project pins](#project-pins). |
| `updated_at` | timestamp | Restamped on every save, but one that changes only `group` or `pinned`. |
| `tasks` | array | Every row of the project in tree order, see [Nesting](#nesting). The shape before schema 6 had `categories` here, see [Categories before schema 6](#categories-before-schema-6); ordo no longer writes that key. |

### Task

| Field | Type | Rule |
| --- | --- | --- |
| `id` | string | |
| `parent_id` | string | Optional. Puts the row under that task or note, see [Nesting](#nesting). A top-level row has none. |
| `title` | string | One line. On a separator, its label, often empty. On a note, its text, never empty. On a top-level note, the name of what was a category: unique among the top-level notes, trimmed and case-insensitive. A top-level task may repeat a title. |
| `status` | string | `todo`, `in_progress`, `completed` or `cancelled`. Empty on a separator or a note. |
| `created_at` | timestamp | |
| `updated_at` | timestamp | Restamped whenever the task changes. |
| `priority` | string | Optional. `critical`, `high`, `low` or `trivial`; missing means medium. Older builds also wrote `medium`, and kept a missing one apart as no priority: a reader takes `medium` as missing, and ordo drops it on its next save. |
| `completion_date` | timestamp | Optional. Set when the status becomes `completed`, cleared when it leaves it. |
| `description` | string | Optional. The one field that may hold newlines and tabs. A task's or a note's, never a separator's. |
| `kind` | string | Optional. `separator` turns the row into a divider, `note` into a line of free text; missing means an ordinary task. A separator keeps only its `title` and `tag_color`, a note those and its `description`: neither has a status or a priority. Before 0.16 ordo refused a description on a note but kept one it read. |
| `pinned` | boolean | Optional. Only on a top-level row: a pinned one comes before the unpinned ones, see [Pins](#pins). |
| `tag_color` | string | Optional. A mark, drawn as a dot, on a task, a separator or a note: `green`, `blue`, `magenta` or `cyan`. Older builds also wrote these names with `-diamond` appended; a reader takes such a name as its colour's dot, and ordo writes the plain name back on its next save. |

Every string is valid UTF-8 with no control characters: nothing below U+0020, no U+007F, nothing from U+0080 to U+009F. `description` is the exception for newline and tab. Ordo strips control characters from any file it loads, since a terminal would run them as commands.

## Images

A task carries an image as a markdown image reference inside its `description`, usually on a line of its own:

```
the overflow here:
![Screenshot 2026-10-11 10.10.05](attachments/3f2a9c0e5b7d41f6a8c2e9d0b1f4a7c3.png)
```

- The target `attachments/<hash>.<ext>` resolves against the projects directory. `<hash>` is the first 32 lowercase hex digits of the sha256 of the file's bytes, and `<ext>` is `png`, `jpg`, `gif` or `webp`, from the bytes, not from the original name. Only a target of exactly that form is an image in the store, so a reference can't point outside `attachments/`.
- The alt text is the image's name: the original file name, or `Screenshot <local time>` for a clipboard image. It holds no brackets and no newline.
- A target that is an absolute path is an image outside the store. Ordo shows and opens it while the file exists.
- A file in `attachments/` is written once, through a temp file renamed into place, and its bytes never change. Adding an image that is already there only sets the file's modification time to now, which keeps prune away from it. Two devices that add the same image write the same bytes under the same name, so Syncthing never makes a conflict copy of one. Ordo writes the image before the project that references it, but Syncthing doesn't keep that order: a reference whose file is missing means the file hasn't synced yet, and ordo shows it as `▣ name (not synced yet)`, never as an error.
- Clients never delete an image on their own. Removing its reference from a description leaves the file, since undo, a cut waiting to be pasted, or a device that hasn't synced the change yet can bring the reference back. Only `ordo attachments prune --yes`, run by hand, deletes: a file whose name appears in no file of `projects/` with `.json` in its name, conflict copies and temp files included, nor in the command line undo history, and whose modification time is more than 30 days old, since Syncthing carries the delete to every device, including one that has just referenced the file in an edit not synced yet. It also deletes the temp file of a write that never finished, after the same 30 days.

Images change no field, so they need no schema bump: an older ordo keeps the reference as plain text.

## Nesting

A task or a note can hold tasks and notes, to any depth. A separator is a leaf: it holds nothing, and it sits at the top level, as a mark between top-level rows, or directly under a top-level row, where it splits that row's rows into sections.

- A child names its parent in `parent_id`; nothing marks the parent itself. A row with no `parent_id` is top-level, a task as well as a note.
- A row's children follow it directly, each followed by its own, before the row's next sibling: the array reads top to bottom as the tree shows.
- A parent task keeps its own status, and nothing completes it when the rows under it are done. Its progress counts the tasks under it at every depth, notes left out.

```json
"tasks": [
  { "id": "c1", "kind": "note", "title": "Meetings", "status": "", "created_at": "2026-10-01T09:00:00Z", "updated_at": "2026-10-01T09:00:00Z" },
  { "id": "n1", "parent_id": "c1", "kind": "note", "title": "Kickoff", "status": "", "created_at": "2026-10-01T09:05:00Z", "updated_at": "2026-10-01T09:05:00Z" },
  { "id": "t1", "parent_id": "n1", "title": "Send the notes", "status": "todo", "created_at": "2026-10-01T09:06:00Z", "updated_at": "2026-10-01T09:06:00Z" },
  { "id": "t2", "parent_id": "t1", "title": "Ask Sam for the slides", "status": "todo", "created_at": "2026-10-01T09:07:00Z", "updated_at": "2026-10-01T09:07:00Z" },
  { "id": "n2", "parent_id": "n1", "kind": "note", "title": "Budget is frozen until March", "status": "", "created_at": "2026-10-01T09:08:00Z", "updated_at": "2026-10-01T09:08:00Z" },
  { "id": "s1", "parent_id": "c1", "kind": "separator", "title": "Later", "status": "", "created_at": "2026-10-01T09:09:00Z", "updated_at": "2026-10-01T09:09:00Z" }
]
```

Ordo repairs a file that breaks these rules when it loads it. A child whose parent is missing or is a separator becomes top-level where it stands, and so does a separator whose parent isn't a top-level row, and a row that sits under itself through its own children. Every other child joins its parent's children, which follow the parent in the order they had in the file. `pinned` on a row that isn't top-level is dropped. The repair reaches the file on the next save.

### Categories before schema 6

A file up to schema 5 holds `categories`, each with its own `tasks`, and no top-level `tasks`. Ordo turns it into rows when it loads it, the same way on every device, and stamps nothing:

- Each category becomes a top-level note with the category's `id`, its `name` as `title`, its `pinned`, `created_at` and `updated_at`, followed by its rows, in the order of `categories`. A row with no `parent_id` gets the note as its parent, a separator included. A view that folded the category still folds that note, and a filter that names it still names it.
- A category name that another has gets a number after it, as before. A category whose `id` a row already holds gets an ID derived from its own.
- A category with a blank name is named `Untitled`.
- The rows of a file with top-level `tasks` and no `categories` are read as they are, whatever its `schema` says.

The change reaches the file on the next save, which stamps schema 6. A build before 6 refuses that file from then on, saying to upgrade ordo, so every device moves to a build that reads schema 6 before one of them saves. Before that first save ordo copies the old bytes, see [Backup](#backup).

A top-level row that isn't a note, a task with no category above it, is allowed. The apps that still show categories group a run of such rows under a category named `Untitled`.

### Backup

The first save of a file loaded at a schema before 6 writes its old bytes, once, to `recovery/<id>.schema5.json`, a sibling of `projects/` that Syncthing doesn't carry. The copy is fsynced, and its directory, before the schema 6 file lands, and an existing copy is never overwritten, so the oldest bytes stay. Ordo never reads or deletes it: to go back, put it in `projects/<id>.json` by hand.

### Sub-categories

Before schema 5 a category could hold sub-categories, one level deep, and a task could hold subtasks, one level deep. A sub-category named its parent in the category's `parent_id` and followed it in `categories`. Ordo turns each one into rows when it loads such a file:

- The sub-category becomes a note in its parent category, after the parent's own rows, in the order the sub-categories showed: the pinned ones first. The note keeps the sub-category's `id`, so a view that folded it still folds it, takes its `name` as `title`, and its `created_at` and `updated_at`. Its `pinned` is dropped.
- Its rows go under that note, one level down, and their subtasks one level further.
- A separator can't nest. One with a label becomes a note under the sub-category's note, holding the rows of its section; one without a label goes, and the rows after it sit under the sub-category's note.
- A category whose `parent_id` names no category, or a sub-category, stays a category and loses the field.
- A category name that another category now has gets a number after it.

The change reaches the file on the next save, which stamps schema 6 as in [Categories before schema 6](#categories-before-schema-6). A view that filtered on the sub-category keeps its ID in `filter.categories`, where it now names no category and is skipped like any other the project doesn't hold.

## Pins

Pinned top-level rows come first. `tasks` holds them in that order, so a reader shows the list as the array has it, with no sorting of its own. A pinned row brings its rows along, as any top-level row does.

- Pinning a row moves it, with its rows, to the end of the pinned run; unpinning moves it to the start of the unpinned ones. A writer that adds or moves a top-level row keeps the order: an unpinned one never lands among the pinned ones.
- Ordo repairs a file that breaks the order when it loads it, moving each pinned top-level row ahead of the unpinned ones and keeping the order within each run. The repair reaches the file on the next save.

A category's pin in a file before schema 6 becomes the `pinned` of its note, so it carries over.

## Groups

`group` sorts projects into groups, such as Work and Perso. Two projects are in the same group when their groups match trimmed and case-insensitive; a project without one is in none. A list of projects shows each group's projects together, the groups ordered by their most recent project and the projects without a group last.

A save that changes only `group` keeps `updated_at`, so a project keeps its place among its group's projects by recency.

Groups need no schema bump: an older ordo that saves the file drops `group`, so only the group itself is lost.

## Project pins

`pinned` lists a project before the others, wherever projects are listed. Pinned projects come first, then each side by last change (`updated_at`, newest first, the same on every device), then by name.

A save that changes only `pinned` keeps `updated_at`, so pinning moves no project in the recency order but its own.

Project pins need no schema bump: an older ordo that saves the file drops `pinned`, so only the pin itself is lost.

## Views

`<id>.view.json` holds what every device shows of one project. It stays apart from the project file because a fold toggled there would restamp `updated_at`, trip the check in [Edits from outside](#edits-from-outside) and show up as a change to the tasks.

```json
{
  "folds": ["de2e32f7-b882-b2cb-309a-9048dbf3936c", "9652ac64-1187-6d0e-3f4c-5a2b7d8e9f01"],
  "filter": {
    "statuses": ["todo", "in_progress"],
    "priorities": ["high", "none"],
    "categories": ["de2e32f7-b882-b2cb-309a-9048dbf3936c"],
    "tags": ["green", "none"]
  }
}
```

| Field | Type | Rule |
| --- | --- | --- |
| `folds` | array | Optional. IDs of the folded tasks and notes that hold rows, top-level ones included. |
| `filter` | object | Optional. A list holds the values to keep, any of which matches, and a task must match every list that isn't empty. A note has no status or priority, so those lists leave it showing; `tags` keeps it when its own tag is listed, and `categories` when the top-level row it sits under is listed. A row that shows brings the rows it sits under, whatever they match. Every separator of a category the filter keeps shows. |
| `filter.off` | boolean | Optional. `true` keeps the lists but shows every task, as with no filter. Only written beside a list; older builds ignore it, show the filter on and drop `off` when they write the filter. |
| `filter.statuses` | array | Optional. Task statuses. |
| `filter.priorities` | array | Optional. Priorities, with `none` for medium, the task without one. Older builds also wrote `medium`, which a reader folds into `none`. |
| `filter.categories` | array | Optional. IDs of top-level rows. |
| `filter.tags` | array | Optional. Tag marks, with `none` for a task without one. |
| `filter.sections` | array | Optional. Separator IDs. A row shows only inside a listed section, from that separator to the next or the category's end; the rows above a category's first separator belong to no section. Every separator still shows, an unlisted one with the count of the rows it hides. |
| `filter.per_category` | object | Optional. A filter for one category alone, keyed by the ID of its top-level row: `statuses`, `priorities` and `tags`, each as above. A row of that category must match it as well as the lists above; the other categories don't see it. A reader drops an entry left with no value. A `filter` written without `per_category` keeps the file's, so an app that doesn't know it can write the rest of the filter; `{}` clears it. |

- Ordo writes the lists sorted and leaves out what is empty, so two devices that agree write the same bytes.
- A missing file reads as nothing folded and no filter. A file that doesn't parse reads the same way, and Ordo refuses to write over it.
- A reader drops a value no filter offers and an ID that isn't valid. It keeps in the file a category the project doesn't hold, and shows the project as if the filter didn't name it: a view can arrive before the project that holds its category.
- Writing merges under the project's lock: reload the file, replace only the field that changed, keep every other key, and leave the file untouched when nothing changed. Folds and filter are each one value, so the last writer of a field wins. The write itself is the one in [Writing a file](#writing-a-file). A client on another device sends its changes through `ordo serve`, see [sync.md](sync.md#views).
- The TUI queues a view write and lands it from a goroutine of its own, so a key never waits on the disk: writes to one file land in the order they were made, and several to the same field before one lands collapse into the last. It lands what is queued when it quits, by `q`, Ctrl+C, SIGINT, SIGTERM or SIGHUP; a crash loses at most the writes still queued, a few hundred ms of folds, filter and cursor, never a project edit. `state.json` (cursors, open times) is written the same way. Linking a directory to a project stays synchronous.
- Clearing folds and filter leaves the file holding `{}`, so an older device's `state.json` can't bring them back. Deleting the project deletes the file.
- Reading never writes. An open TUI applies a change to the file within a second without a keypress, with the cursor on the same row, unless a dialog or an input is open, where it waits until that closes.

A view isn't part of the project's format, so it needs no schema bump: an ordo that doesn't know these files skips them.

## Directory links

`.directories.json` says which project opens in which directory, as one object:

```json
{
  "~/Projects/ordo": "872e2818-9fd7-44c6-e33e-e6ef4c934ef0",
  "/srv/www": "9b0f1c34-52de-41aa-8c77-0e1d2f3a4b5c"
}
```

A directory under the home directory is written from `~`, so the same place matches across machines whatever `$HOME` is, and any other stays absolute. Writing merges one key under `.directories.json.lock`: reload, change that key, keep the others, so two machines linking different directories keep each other's links. A link can name a project that isn't on disk: the TUI then opens the project picker.

## From older builds

Builds before these files kept folds, filter and links in `state.json`, as `folded_categories`, `filters` and `directory_projects`. The first run of a newer build moves them and removes the keys:

- A project with no view file gets one from those keys. One already there, from another device, wins, and the keys are dropped.
- A directory with no link gets one. A key already in `.directories.json` wins.
- The entry of a project not on disk stays in `state.json` until one is.

## IDs and timestamps

An ID is 1 to 64 characters from `A-Z`, `a-z`, `0-9`, `-` and `_`. Ordo makes them from 16 random bytes printed as lowercase hex in 8-4-4-4-12 groups, the same for projects and rows. An ID never changes and is never reused, even after the thing it named is deleted.

Timestamps are RFC 3339 in UTC to the second: `2026-05-23T16:37:34Z`.

## Schema

`schema` is the version of this format. A reader accepts up to 6, and a writer stamps 6.

- A reader refuses a file whose `schema` is higher than the one it knows, saying `schema version 6, this build reads up to 5: written by a newer ordo; upgrade ordo to open it` with its own numbers. Loading it and saving it back would drop whatever the newer version added.
- A writer stamps 6 on every save. Builds before schema 6 stamped the lowest version that held the file's content, 5, 4, 2 or 1; the first save by a build that reads 6 makes the file schema 6, whatever it holds.
- A file without the field reads as version 1.

| Version | Adds |
| --- | --- |
| 1 | The format above, without nesting. |
| 2 | `parent_id` on categories and tasks. |
| 3 | `released_at` on categories, written by 0.10.0 only. Later builds open such a file and drop the field on save. |
| 4 | `kind: "note"` rows. An older ordo would read a note as a task with no status. |
| 5 | Rows nested to any depth, under a task or a note, and no sub-categories. An older ordo would flatten the tree to one level on load and save it that way. |
| 6 | One flat `tasks` array holds every row, and `categories` is gone: a category is a top-level note, a top-level row may be a task, and `pinned` is on top-level rows. An older ordo refuses the file. |

The number goes up when an older ordo would misread a file, or would lose data by saving it without a field it does not know (see below). A new field whose loss is harmless needs no bump.

## Unknown fields are dropped

Ordo decodes a project into fixed types and writes back only the fields listed above. A field another app adds survives until ordo next saves that project, then it is gone. Another client writes these fields and no others. A new field lands in ordo first.

`estimate_minutes`, on categories and tasks, was written by builds up to 0.14: ordo reads past it and drops it on its next save. An older build still opens a newer file, and reads a missing estimate as none.

## Writing a file

1. Write the whole project to `<id>.json.tmp` in the same directory.
2. fsync it.
3. Check that `<id>.json` is still the version the write started from (inode, size, modification time). If it isn't, delete the temp file and don't rename: see [Edits from outside](#edits-from-outside).
4. Rename it over `<id>.json`.
5. fsync the directory.

A reader then sees either the old file or the new one in full. Syncthing should ignore the temp files: `(?d)*.tmp` in `.stignore`.

Syncthing takes no lock, so it can replace `<id>.json` at any moment. Step 3 shrinks the time in which its version would be overwritten unseen from the whole write to the instant between the check and the rename; nothing short of Syncthing taking the lock closes that instant.

## Locks

Ordo holds a flock on `state.json.lock`, beside `state.json`, while it reads, changes and writes that file, so two ordo processes on one machine keep each other's cursors. It holds a flock on `<id>.json.lock` while it reads, changes and writes a project, and on `.global.lock` while it creates or renames one, since that is where it checks names for duplicates. These are advisory locks inside one machine and protect nothing across devices. Two devices that edit the same project between syncs end in a Syncthing conflict, locks or not.

A client on the same machine as ordo takes the same locks, `<id>.json.lock` for `<id>.view.json` too and `.directories.json.lock` for `.directories.json`. A client on another device has no use for them. Keep `*.lock` in `.stignore`, or the lock files replicate as empty files.

## Edits from outside

The TUI keeps the open project in memory and saves snapshots of it. When it loads the file it notes its identity (inode, size, modification time), each of its own saves moves the note to the version it wrote, and every snapshot is checked against the note of the load it came from. If Syncthing, the CLI, `ordo serve` or another app has changed the file in between, the save is refused, and so is every later one until a reload.

The TUI also compares the file with the note about once a second, without a keypress, and after every key; its own saves move the note, so they never count. A dialog or an input left open is not disturbed: the change comes as it closes.

A change merges into the open copy, whichever writer made it, row by row and field by field by ID, with the cursor on the same row while that row exists:

- **What the merge starts from:** the version the copy last wrote when the file was built on it, otherwise the version its edits started from. A file is built on a write when `writes/<id>` chains from one to the other, or when it still holds a row that write changed, `updated_at` included. A file that was swapped in without those edits thus gets them back, and a later edit over them stays.
- **No collision:** the TUI says `Changed on disk: reloaded` when the file already holds everything, and `Changed on disk: merged with your edits` when the merge added to it and saved over it. No dialog opens.
- **A collision**, one field changed to two values, opens a dialog. `m` keeps mine, `t` theirs and `b` both, with mine as a copy just below the task; `M` and `T` settle the rest. `u` takes the picks back. `ctrl+c` leaves the file as theirs and exits with status 1, naming where mine is.
- **Delete against edit:** the edited row stays, and with it the rows it sits under.
- **Order:** the file's order, with the rows the copy added or moved placed after the row they follow in it. A row both moved stays where the file has it. Two top-level notes added under one name join.
- **The file is gone or unreadable:** the copy stays on screen and the status line says so once. Its saves stay refused, and the next readable version merges as above. `q`, `ctrl+c`, switching projects and creating one ask before dropping those edits and keep a copy in `recovery/`; quitting anyway exits with status 1 and names them on stderr.

`r` runs the same merge at once, and saves again an edit a failed write left behind, so it never drops one. Undo history survives: each step keeps what came from the file.

`writes/<id>` holds a line per version, the stamp of its bytes, oldest first and at most 64: each version was written over the one before, under the lock, on this machine. A version from anywhere else starts it over. A file missing from it only means comparing contents.

`recovery/<id>.<time>.<mine|theirs>.json` is a whole project in the format above, written before a collision asks and before a leave drops edits. Ordo never reads or deletes these files: getting one back is by hand. `ordo attachments prune` doesn't look there, so an image only they reference can go.

A snapshot queued before a reload keeps the note of the load it came from, so it can't land after the reload and overwrite the change the reload just showed.

The TUI checks the note again just before each rename, so a file Syncthing swapped in while a snapshot was being written refuses that snapshot and merges like any other change.

The CLI and `ordo serve` do each change as one read, change and write under the lock, so they always start from the current file. When the file was replaced between their read and their rename, they read it again and redo the change on it, for up to three tries in all, then fail. The app queues its edits and `ordo serve` replays them under the lock, see [sync.md](sync.md). A title or details edit carries the text it was typed over, and the server refuses it when the file holds other text: the app shows the file's text and offers Keep mine, which sends the edit again over it. Another client should do the same: re-read before writing, or check that the file is still the one it loaded.

## Command line undo

`undo/<id>/<sequence>.json` holds one write the command line made to that project, the nine-digit sequence rising, at most 20:

```json
{"what": "Deleted task: Ship it (1f0c2a9b) in project Home", "command": "ordo task delete", "after": "<stamp>", "before": "<base64>"}
```

`before` is the whole project file as it was, absent when the write created the project. `after` is the stamp of the bytes the write left, absent when it deleted the project. The entry is written under `<id>.json.lock`, after the rename, and only by the `ordo` commands: the TUI, `ordo serve` and other apps add none. `command` is the command that wrote, so `category move` can tell the order a run of moves started from. An entry for a project created or deleted also holds `"folder": {"dir": "<path>", "project": "<id>"}`: the folder the command ran in and the project it was linked to then.

`ordo undo` takes the newest entry, checks under the lock that the file is still what `after` names (gone, when there is no `after`), writes `before` back as [Writing a file](#writing-a-file) says, or removes the project when there is no `before`, then deletes the entry. With a `folder`, it also puts that folder's link back, when the create or delete it takes back had changed it. An entry it can't read is where the history ends; newer ones still undo. One it can't delete stays, and is passed over once the file already equals its `before`. Any other writer's change fails that check, so an undo never drops it. An entry lost to a crash leaves the check failing in the same way. Another client has no need to write here.

## Conflict copies

When two devices change the same file before Syncthing reconciles them, Syncthing keeps one version as `<id>.json` and renames the other to `<id>.sync-conflict-<date>-<time>-<device>.json`. Ordo ignores conflict copies: it never loads, edits, deletes or mentions one. Reporting them is Syncthing's job, and deleting the copy is a manual one. An open TUI that loses its version this way merges its edits back, see [Edits from outside](#edits-from-outside), so its copy is then redundant; the edits of a device whose ordo was closed stay in the copy, to merge by hand. The same goes for `<id>.view.sync-conflict-*.json` and `.directories.sync-conflict-*.json`: the stem of neither is a valid ID, and Ordo only reads those two files by their exact names.
