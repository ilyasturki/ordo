# Sync API

`ordo serve` answers the Android app and the web app under `/api`. The app keeps a copy of every project and a queue of the edits made on it, and edits the copy through `internal/operations`, bound with gomobile (`native/core`), so an edit made with no signal shows at once and reaches the files later. The server replays the queue through the same code, under the same lock as every other writer (see [file-format.md](file-format.md#locks)). Any path outside `/api` answers a short plain-text page saying what the server is; a pairing link opened in a browser says to scan or paste it in the app, and stays unspent.

Every answer is JSON, and gzipped for a client that sends `Accept-Encoding: gzip`. An error answers `{"error": "<message for the user>", "protocol": 3}`.

## Signing in

`GET /api/hello` needs no token. It answers `{"protocol": 3, "has_passphrase": true}`, so the sign-in screen knows whether to offer the passphrase.

`POST /api/pair` takes `{"token": "<code>", "name": "<device name>"}`, where the code is the one `ordo serve pair` prints, or the link around it. It answers `{"token": "<device token>", "protocol": 3}`. The client sends that token on every later request as `Authorization: Bearer <device token>`, and the API answers it from any origin. With `"cookie": true` the server sets the token as an `HttpOnly` cookie and leaves it out of the answer; it answers 403 to such a request from another origin, without spending the code, and a request carrying the cookie must come from the same origin too.

`POST /api/login` takes `{"passphrase": "<passphrase>", "name": "<device name>"}` and answers like `/api/pair`, `"cookie": true` included.

A code works once. A wrong code or passphrase counts toward a limit on failed attempts, past which the server answers 429. A request without a valid token or cookie answers 401.

## Devices

A signed-in device manages the others:

- `GET /api/devices` answers `{"devices": [...], "has_passphrase": true}`. Each device has `id`, `name`, `created_at`, `last_seen`, `from` (the name of the device that paired it, missing when it signed in another way), `also` (the names of the devices revoking it also signs out: the ones it paired, and theirs) and `self` (true for the device asking).
- `POST /api/devices/pair` takes `{"passphrase": "<passphrase>"}`, needed when one is set, and answers `{"link": "<pairing link>", "qr": "data:image/png;base64,...", "minutes": 10}`. The link pairs one device within `minutes`, and replaces the last one this device minted.
- `POST /api/devices/<id>/revoke` signs out that device and every device it paired. It answers `{"self": true}` when the device asking is one of them.
- `POST /api/logout` signs out the device asking, and the devices it paired, and answers 204.

## `POST /api/sync`

One round trip sends the queue and brings back every project that changed.

```json
{
  "protocol": 3,
  "ops": [
    { "id": "q1", "project": "<pid>", "action": "status.set", "ids": ["<task>"], "value": "completed" },
    { "id": "q2", "project": "<pid>", "action": "task.add", "new": "<task id the client minted>", "cat": "<category>", "title": "Retry uploads" }
  ],
  "have": { "<pid>": "<stamp>" },
  "views": { "<pid>": { "folds": ["<category or task>"] } }
}
```

```json
{
  "protocol": 3,
  "results": [
    { "id": "q1", "status": "applied", "msg": "Marked completed" },
    { "id": "q2", "status": "applied", "msg": "Added “Retry uploads”" }
  ],
  "projects": [
    { "id": "<pid>", "name": "Ferry", "stamp": "<stamp>", "data": { "...": "the project, as in file-format.md" } }
  ],
  "views": { "<pid>": { "folds": ["<category or task>"], "filter": { "statuses": ["todo"] } } }
}
```

- The server applies the ops in order. Consecutive ops on one project share one lock and one save, and an op that fails leaves the project as it was before it, so the ops after it still run. A project op runs on its own, see [Projects](#projects).
- `results` has one entry per op, in the same order. `status` is `applied`, `unchanged` (the file already held the edit), `conflict` (a title or details edit typed over text the file no longer holds; `theirs` has the file's text), `gone` (none of its rows, or its category or project, is left; a delete of what is already gone is `unchanged`) or `refused` (`msg` says why). Every status but `applied` leaves the file as it was, and the client drops the op from its queue whatever its status.
- `projects` lists every project. `stamp` changes whenever the file's bytes do. `data` is left out when the stamp matches the one the client sent in `have`. A project that is missing from the list was deleted. A project whose file doesn't load has `error` and no `data`, and the client keeps its copy.
- After a sync, the client takes `data` as its new copy of each project, then applies the ops it queued since it sent the request.
- `views` carries folds and filter, see [Views](#views).

A client and a server with different `protocol` numbers refuse to sync: the server answers 409.

The `data` of a project is the schema 6 file: its flat `tasks` array.

## Ops

An op names its rows by ID and says where they end up, never how far they moved, because it can be sent twice when an answer is lost, and land on a file another device changed in the meantime. Sending an op a second time changes nothing and answers `unchanged`.

| Action | Fields | Does |
| --- | --- | --- |
| `task.add` | `new`, `cat`, `title`, `parent` | Adds a task last in `cat`, or last under `parent`, a task or a note at any depth, wherever it is. |
| `task.insert` | `new`, `cat`, `ids`, `title` | Adds a task below `ids[0]` and the rows under it, at its level, or first in `cat`. |
| `separator.add` | `new`, `cat`, `ids`, `title` | The same, for a separator labelled `title`, which lands top-level, below the top-level row `ids[0]` sits under. |
| `note.add` | `new`, `cat`, `ids`, `parent`, `title` | Like `task.insert`, for a note reading `title`, which can't be empty. With `parent`, it lands last under that row instead, as `task.add` does. A top-level note can't take the name of another one; one whose `cat` or `parent` was to hold it, and that lands top-level because that row is gone, takes the name with ` (2)`. |
| `task.title` | `ids`, `title`, `base` | Sets the title, if the file's title is still `base`. A top-level note can't take the name of another one. |
| `task.description` | `ids`, `text`, `base` | Sets the details of a task or a note, if the file's details are still `base`. A server from before 0.16 refuses it on a note. |
| `task.text` | `ids`, `title`, `text`, `base`, `base_title` | Sets the title and the details of a task or a note together, if the file's details are still `base`: what a swap of the two landed on. `base_title` is the title the swap was made on: when the file's title has changed since, the file's title replaces it as the first line of `text`, so both sides stay, and a `text` that doesn't start with `base_title` is `refused`. Without `base_title`, as from an app before 0.16.1, the title isn't checked. |
| `task.attach` | `ids`, `lines` | Appends the image lines the details of a task or a note don't hold yet. |
| `task.delete` | `ids`, `keep` | Deletes the rows with every row under them, or with `keep` hands the rows right under each to its parent. |
| `status.set` | `ids`, `value` | `todo`, `in_progress`, `completed` or `cancelled`. |
| `priority.set` | `ids`, `value` | A priority, or empty for medium. `medium` from an older client lands as empty. |
| `tag.set` | `ids`, `value` | A tag mark, or empty to clear it, on tasks, separators and notes. A `-diamond` name from an older client lands as its colour's dot. A server from before 0.14.3 leaves a separator or a note untagged and answers no change. |
| `task.kind` | `ids`, `value` | `note` turns the tasks into notes, which keep their title, tag and description and drop their status and priority; empty turns the notes into `todo` tasks, their description kept. Separators stay. The rows under a row stay under it, and a row keeps its parent. |
| `task.place` | `ids`, `cat`, `parent`, `before` | Moves the rows, each with every row under it, above `before` in `cat`, under `parent` when set, a task or a note at any depth, or last without `before`. A separator among them stays top-level, below the top-level row `parent` sits under; a `parent` that is a separator, or one of the rows moved, is `refused`. |
| `task.move` | `ids`, `cat` | Moves the rows, each with every row under it, last in `cat`. |
| `task.restore` | `cat`, `parent`, `before`, `rows` | Puts back rows a delete removed, with their IDs and every field, above `before` in `cat`, under `parent` when set, or last without `before`. `rows` is one row followed by every row under it, in file order. |
| `category.add` | `new`, `title`, `before` | Adds a category above `before`, or last. The app's "Add next version" queues it with the name and the `before` the next version landed on. A server from before 0.15.0 ignores `before` and adds it last. With a `parent`, as a client before protocol 2 sent for a sub-category, it is `refused`. |
| `category.rename` | `cat`, `title` | Renames the category. |
| `category.renames` | `ids`, `lines` | Renames each category in `ids` to the name at the same place in `lines`, all at once so a swap lands; one that already has its name is skipped, and the op is refused when any name ends up taken or empty. The clash's `shift_up` and `shift_down` apply as one of these. |
| `category.place` | `cat`, `before` | Moves the category above `before`, or last without it. |
| `category.reverse` | `ids` | Puts the categories `ids` name first, in that order, the pinned ones still ahead; a category `ids` leaves out follows in its place and an ID that is gone is skipped. The ops carry the order the flip ended in, so replaying one twice is `unchanged`. |
| `category.pin` | `cat`, `value` | `true` pins the category, last among the pinned ones; `false` unpins it, first among the unpinned ones. See [Pins](file-format.md#pins). |
| `category.delete` | `cat` | Deletes the category with all its rows. |
| `category.restore` | `cats`, `before` | Puts back a category a delete removed, above `before`, or last without it. `cats` is that one category, with its rows. |
| `row.pin` | `ids`, `value` | `true` pins the top-level rows `ids` name, last among the pinned ones; `false` unpins them, first among the unpinned ones. A row that isn't top-level is skipped. See [Pins](file-format.md#pins). |
| `project.create` | `title` | Creates the project `project` names, with no rows. |
| `project.rename` | `title` | Renames the project. |
| `project.delete` | | Deletes the project. |
| `project.pin` | `value` | `true` pins the project, `false` unpins it. See [Project pins](file-format.md#project-pins). |
| `project.group` | `value` | Sets the project's group, or clears it with an empty `value`. See [Groups](file-format.md#groups). |

The file is [schema 6](file-format.md#schema): a category is a top-level note, and the `category.*` ops and every `cat` field keep working over top-level notes. `cat` and `parent` both name a row, and an op that gives only `cat` puts its rows directly under that top-level row, so `parent` is the one to use for a row at any depth, a top-level task included. A queue made before the change replays as it was written.

`new` is a client-minted ID (see [IDs](file-format.md#ids-and-timestamps)), so the ops queued after an add can name its row or category. An add whose `new` is already in the project is `unchanged`. A row an op was made beside can be gone by the time it lands: `task.insert` then adds first in `cat`, `task.add`, `note.add`, `task.place`, `task.restore` and `category.add` drop a missing `parent` and land top-level, and `task.place` and `task.restore` put a missing `before` last. `category.add` and `category.place` put a missing `before` last.

`task.restore` takes `rows` as the Task objects of [file-format.md](file-format.md#task) and checks them like a file it imports. It skips the rows the project holds again; the rows under a row that is back go last under it. A category name another category already has is `refused`, and so is a project name another project has.

`category.restore` takes `cats` as the category objects of a [schema 5 file](file-format.md#categories-before-schema-6) and checks them like a file it imports. It skips a category and the rows the project holds again, and puts a missing `before` last. A name another category already has is `refused`, and so is a second category in `cats` or one with a `parent_id`: sub-categories are gone.

`status.cycle`, `task.shift`, `task.nest`, `task.unnest` and `task.swap` step from the state they were made on, one level at a time for the nesting two, so the server refuses them from a queue. The client runs them on its copy and queues the `status.set`, `task.place` or `task.text` that describes where they landed; `operations.Perform` returns that op. `task.swap` makes the first line of the details the title, and the old title the first line of the details, and is `refused` when the details are empty. Like `task.title` and `task.text`, it can't give a top-level note the name of another one.

Undoing an edit queues more ops: `operations.Undo` lists the ones that put back what an applied op changed, from the project before and after it, and the client runs and queues them like any edit.

### Category name clashes

A `category.add` or `category.rename` to a name another category holds is `refused`. On a device, the core's answer to it also carries a `clash` that names the ways out, so the phone and the web offer them without asking the server: `taken` (the category holding the name), `this` and `other` (the names that free it with ` (2)`), `up` and `down` (the name's number stepped to the nearest free one, for the edited category, never to its own name nor below 1), and `shift_up` and `shift_down`, with `shift_up_label` and `shift_down_label` reading each in words with full names (`0.16.2 → 0.16.3, then 0.16.1 → 0.16.2`). The lists are renames, `cat` (empty for the new category of an add), `from` and `to`, the edited category's last: the category holding the name takes the next number in the direction, the one holding that the next, and so on until a free number, then the edited one takes the name. A number the edited category frees ends the line, so the result can be a swap: apply the whole list at once, not one rename after the other. They are left out when the name has no number or when a step would go below 1. The number is the last part of the name's version (`v1.3.0 - polish`) or its last run of digits (`Sprint 3`). A surface applies a list as one undo step.

### Projects

A project op's `project` is the project it creates, renames or deletes. `project.group` and `project.pin` aren't among them: they change nothing but the project's own file, so they run like any edit, in the run of its project's ops, and keep `updated_at` when they are the only change. `project.create` takes the ID the client minted, like `new`, so the ops queued after it can name the project. The server runs each project op on its own, between the runs of edits around it; a create or a rename holds the lock that guards project names (see [Locks](file-format.md#locks)). A create whose ID is already on disk, a rename to the name the project already has and a delete of a project already gone are `unchanged`; a rename of a project that is gone is `gone`.

## Views

Folds and filter travel beside the queue rather than in it: they change no project, so they restamp nothing, answer no result and have no undo.

`views` in the request holds, per project, the fields the client changed since its last answer, `folds` and `filter` as in [file-format.md](file-format.md#views), `filter.off` included: a client that sends the filter without it turns the filter back on. A field left out keeps what the file holds; `[]` or `{}` clears it. The same goes for `filter.per_category` inside a `filter` the client sends. The client sends the whole field, so the last writer of a field wins, in the order changes reach the server: a change made offline wins over one made since on another device, once it gets through. The server merges each one onto `<id>.view.json` after the ops of the same request, so a project the request creates has its view, and skips a project that isn't on disk. Sending a change a second time changes nothing.

`views` in the answer holds the view of every project that has a view file, whether or not it changed: a few short lists per project, cheap enough to need no stamp. A project with no entry has no file, which is not the same as an empty view: a client holding folds or a filter for it sends them, so what a phone kept before these files reaches the others, while a file already there wins over it.

The file's `none` is the bucket for medium, the missing priority, and for no tag, on the wire too; a client that holds it as an empty string translates on both ways.

The client keeps its view and the changes not sent yet across restarts, sends them with the next round, and after an answer takes the server's view with the changes made since the request on top. An answer without `views` comes from a server that doesn't know them: the client drops what it sent and keeps its own view for itself, and its next answer from a newer server decides as above. A server ignores the field from a client that doesn't know it, and such a client ignores it in the answer.

## Images

The client names an image the way the store does: `<hash>.<ext>`, the first 32 hex digits of the sha256 of its bytes and the extension of its type (see [Images](file-format.md#images)). `PUT /api/attachments/<name>` with the bytes as the body stores it, and is refused when the bytes don't hash to the name. Once it is stored, a `task.attach` op adds `![<name>](attachments/<hash>.<ext>)` to the task. `GET /api/attachments/<name>` serves a stored image.

## Live changes

`GET /api/events` is a stream of server-sent events that stays open: each time a project file or its view file changes, from a sync, the TUI or Syncthing, it sends `event: change` with the project's ID as `data`. A conflict copy of either sends nothing. The app syncs when one arrives instead of waiting for its next poll. The stream sends a comment every 25 seconds so proxies keep it open.

## Protocol

`protocol` goes up when an older client or server would misread the other: an op whose fields change meaning, or an answer shaped differently. A new action doesn't need it: a server that doesn't know an action refuses it with a message to update. Nor does a removed one: `estimate.set`, which an app before 0.15 still queues, is `refused`. Neither does a new field both sides can go without, like `views`: each skips a field it doesn't know.

Protocol 2 came with the row tree of [schema 5](file-format.md#schema): `parent` names a task or a note at any depth where it named a top-level task, `rows` holds a whole subtree, `cats` holds one category, and a category has no parent. `category.nest` and a `category.add` with a `parent` are `refused`, with a message saying to nest rows under a note instead.

Protocol 3 came with the flat rows of [schema 6](file-format.md#schema): `data` is the file's `tasks` array, where protocol 2 sent schema 5's `categories`, and a client on 2 gets the server's "update" refusal. The ops did not change, and the `category.*` ops stay: a client's queue made before its update lands as written, each translated to the row it names.
