# Changelog

All notable changes to ordo are listed here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

## [0.20.0] - 2026-12-23

### Added

- On the web and the phone, a task needs no top-level note: the add sheet and "Move" offer "Top level", in an empty project too
- On the web and the phone, "Add separator above" in a top-level note's menu puts a separator between two notes (`_` on its title on the web); "Add a separator" there is now "Add separator inside"
- `ordo undo` takes back the last change made from the command line, up to 20
- `ordo tasks --search` searches titles and descriptions, `--open` lists what's to do or in progress, and `-s` takes several statuses
- `ordo task add` takes several titles, at the top level (`--top`) or at a chosen place (`--before`, `--after`, `--first`), and reads a description from stdin with `--description -`; `task status` and `task delete` take several rows, all or nothing
- `ordo categories --rows` lists every top-level row, `category show` lists its rows, projects and categories count their open tasks, and `tasks -l` shows a short ID

### Changed

- The command line refuses instead of guessing: a title several rows share lists them, a folder linked to no project takes no write without `-p`, and an unknown command, a stray argument or an edit with no flag is an error
- `ordo task delete` says how many rows go with the one you delete, and leaves categories to `category delete`
- An error names what to run next, lists the close names when one isn't found, and is JSON with `--json`
- `ordo category edit` moves a category renamed to a new number to its place in the series
- `ordo task show` lists the rows under a task, `task delete` names them, and `task add --before`/`--after` says where the row landed
- `changelog`, `attachments`, `config path`, `serve devices` and `serve pair` answer JSON with `--json`
- `ordo tasks` cuts a title at 100 characters, unless `--full`, and so does an error
- A command that moves or adds says which rows it landed between
- `ordo project add` in a folder already linked keeps that link and says so
- A numbered series is read as it stands: after you turn it round, on any device, `ordo category add` and `move` follow the new order
- A search or filter of `ordo tasks` that matches nothing names it, instead of saying there are no tasks
- `ordo category rename` and other commands that don't exist are refused and name the right one, with `--help` too
- `ordo undo` says in one line what it took back, with the row's title
- `ordo project add` refuses the name of a project whose file can't be read
- `ordo --help` and `ordo serve --help` name the web app beside the Android app
- On the web, a new top-level note lands above the one in sight (the one the bar names, or the selected one on a wide screen) instead of last; from the overview or the top-level rows page, above the first one on screen
- On the web, a row added at the top level is brought into view and said, with Undo
- On the web, top-level tasks and separators that follow a note sit clear of it
- On the web, an empty project says so and offers "New task" first
- On the web, the add sheet offers "Top level", and `+` and `a` work in a project with no top-level note
- On the web, a top-level task or separator dragged in the list stays at the top level: it goes between notes, never into one
- On the web, the top-level rows page lists tasks and separators too
- On the web, top-level rows are called "Top level" instead of "Untitled"
- On the phone, a task needs no top-level note: the add sheet and Move offer "Top level", in an empty project too, and nothing reads "Untitled" any more
- On the phone, a new top-level note lands above the one in sight instead of always last
- On the phone, a row added at the top level is brought into sight, with a message saying where it went and an Undo
- On the phone, top-level rows stand further from the notes around them
- On the phone, the drawer is as wide as its longest project name asks, instead of covering most of the screen
- On the phone, a dragged top-level task or separator stays at the top level: notes close to their titles while it moves, and it lands between them, never inside one
- On the phone, an empty project offers "New task" first, then "New top-level note"
- On the phone, the new separator and new note sheets name the top-level note they will land in

### Fixed

- `<` on a row directly under a top-level note takes it out to the top level, right below that note, instead of answering "Already at the top level"
- `J` and `K` at a top-level note's edge go into the next or previous top-level note, past separators and top-level tasks, and never put a row under a task
- A row turned into a note or moved to the top level is refused when a top-level note already has its name
- In the terminal, a pinned separator shows the `↑` pin mark, and a cut one keeps its `✂` on a narrow screen
- In the terminal, `gf` and `gn` on a top-level task say they need a top-level note, instead of acting on another row
- In the terminal, a filter on one top-level note marks that note `[filtered]`, no longer the project line and the board's title
- In the terminal, `y`, a visual `y` and `x` on a top-level note's title put its bare title in the system clipboard, with no `>`
- `ordo project show` and `project delete` count top-level tasks, and no longer list them as categories
- `ordo project add`, `edit` and `import` refuse a blank name
- `ordo category move --first` and `--last` count categories only, and leave top-level tasks where they are
- `ordo attachments prune` keeps the images `ordo undo` could bring back
- `ordo export -o` no longer empties the file when the format is unknown
- On the web, a separator goes between top-level notes: "Add separator above" in a note's menu, or `_` on its title, with room around it in the list; "Add separator inside" is the one within it
- On the web, "Move" offers "Top level" to a task, a note or a separator
- A category's description survives a markdown export and import
- A markdown file starting with `---` and no closing `---` imports its rows again, instead of an empty project
- On the phone and the web, undoing a deleted top-level note brings back its details and tag, and naming a bare top-level separator can be undone
- A new note or a title edit sent by the phone or the web can't give two top-level notes the same name
- On the web, "Reverse top-level order" reverses every top-level row, instead of dropping tasks and separators to the bottom
- On the web, the menus of the add sheet and the task page open again after a choice
- On the web, `Escape` closes the add sheet under a filter, and gives a menu's focus back to the button that opened it
- On the web, a pinned note's menu no longer offers a new note above it, and a blank separator's menu has a title
- A Markdown export imports back with its top-level tasks and separators, no longer as notes named "Untitled"
- `ordo category show`, `edit`, `move` and `delete` refuse a top-level task, and name the `task` command that does the same
- `ordo task move` onto a nested row's own category takes it out from under its parent
- `--description -` with nothing piped is refused instead of clearing the description
- A project file that can't be read, or comes from a newer ordo, no longer breaks commands on other projects
- On the phone, a separator or note added from a held + with top-level tasks in sight lands below them, and "Reverse top-level order" reverses tasks too
- On the phone, a row being reordered stays inside the list instead of sliding under the top bar, lands where it is dropped even past an edge, and a finger resting on the grip no longer stops the list from scrolling
- A markdown import no longer drops the rows between two `---`: only a block of `key: value` metadata at the top is skipped
- On the phone, a row held on the top bar or in the last row of the "Top-level rows" page scrolls the list to its first or last place
- On the web and the phone, "Untitled" is gone: rows with no note above them are at the "Top level", stand clear of the notes around them and stay there when dragged; the web's top-level rows page lists them too
- On the web and the phone, a new top-level note lands above the one in sight instead of last, a row added at the top level is brought into view with an Undo, and an empty project offers "New task" first
- In the terminal, `_` on a top-level note's title puts the separator above the note, not inside it (on a top-level task with rows under it, below the task), and top-level separators have a blank line above and below
- On the phone, the drawer is as wide as its longest project name instead of covering most of the screen, and the new separator and note sheets name the note they will land in
- Commands say what they did (which rows a move or an add landed between, what goes with a delete), errors name what to run next, and `--json` covers errors, `changelog`, `attachments`, `config path` and `serve`
- A numbered series is read as it stands, so `category add` and `move` follow one you turned round; `category edit` places a renamed number, and `category move` warns when it breaks the order
- `ordo task delete` leaves categories to `category delete`, `ordo tasks` cuts titles at 100 characters unless `--full`, and `project add` keeps a folder's existing link
- In the terminal, the board leaves top-level separators out and fits its title line, `Y` on a top-level task copies it with no "Untitled" heading, `<` says where a row landed when pins move it, and `[filtered]` is easier to read on a light background

### Fixed

- `<` on a row right under a top-level note takes it to the top level, instead of answering "Already at the top level"
- `J` and `K` at a top-level note's edge go to the next or previous note, and never put a row under a task
- On the phone, a dragged row stays inside the list and lands where it is dropped, even past an edge, and a finger resting on the grip no longer stops the scrolling
- On the phone and the web, "Reverse top-level order" reverses every top-level row, tasks and separators included, and undoing a deleted note brings back its details and tag
- On the phone, a separator or note added from a held + with top-level tasks in sight lands below them
- On the web, `Escape` closes the add sheet under a filter, menus open again after a choice and give focus back, and a blank separator's menu has a title
- Two top-level notes can no longer get the same name, from any app or the command line
- A Markdown export imports back with its top-level tasks, separators and category descriptions
- In the terminal, a filter on one note marks only that note `[filtered]`, `y` and `x` on a note's title copy the bare title, `gf` and `gn` on a top-level task say they need a note, and pinned and cut separators keep their marks
- `ordo project show` and `delete` count top-level tasks instead of listing them as categories, and the `category` commands leave them alone
- `ordo export -o` no longer empties the file on an unknown format, `ordo task move` to a nested row's own category takes it out from under its parent, and blank project names are refused
- A project file that can't be read, or comes from a newer ordo, no longer breaks commands on other projects, and its name stays taken

## [0.19.0] - 2026-12-22

### Added

- `gj` lists every top-level note, with its status and count, to jump to one: type to filter, `enter` puts it at the top of the screen
- `gy` also offers the row's ID and its top-level note's ID, and `gi` shows the ID
- `ordo category add` takes `--before`, `--after`, `--first` and `--last`, and says where the category landed, in `--json` too

### Changed

- In the terminal, the list starts at the left edge: no more empty cursor columns, the selected row is a full-width highlight, and titles, notes and headers line up on one column
- After a title come its priority arrow, tag dot and fold count (`▸`/`▾`), then the start of its description. Open headers draw a rule to the right edge, separators are a faint dotted line, folded top-level notes stack with no blank line, and the shortcut bar loses its dots
- With `NO_COLOR` or a terminal without colour, a `>` marks the selected row
- The shortcuts help (`?`) is one sheet with every shortcut and row mark, in columns that fill the terminal; on a smaller one it splits into named pages you turn with `tab` and `shift+tab`. The short list and its `a` toggle are gone
- In the help, just type to search (or `/`): matches light up where they are, each page shows how many it holds, the arrows go from one to the next, `enter` runs it and `esc` clears before closing
- `h` lowers and `l` raises the priority again, in the list, on the board and on a visual selection, and on the web; `ctrl+x`/`ctrl+a` still work. On the board, `←`/`→` change column and `H`/`L` carry the row
- `A` adds the new top-level note beside the cursor: above it from a note's title, below it from a row inside, and never in the middle of the top-level tasks
- `ordo category add` places the category by its name instead of always last: a numbered one (`v1.4.0`, `dispatch 5`, `dispatch 3.5`) beside its series, any other above the first numbered one
- On screen, what was called a category is now a top-level note, as on the phone: in the terminal's messages, the filter and the options, and on the web. The command line, config keys and project files keep "category"
- On the web and the phone, a long title wraps and grows as you type, up to five lines, in the add sheet, the name sheets and the subtask and note fields; Enter saves it, and a title holds no line break

### Fixed

- On the phone, opening the ☰ menu no longer flashes a strip at the left edge of the screen
- On the phone, the task page's ⋮, image and value menus no longer drop the keyboard when opened over it
- On the phone, a sheet no longer closes by itself as its keyboard rises: the + right after creating a project opens it
- In the move and project pickers, an exact name is selected first: typing `dispatch 2` no longer lands on `dispatch 29`
- A nested row that wraps keeps its tree guide while you edit it, and a nested separator draws it
- In a visual selection, priority arrows and tag dots stay readable instead of showing as colour blocks

## [0.18.1] - 2026-12-14

### Changed

- On the phone, the project menu and the sheets say top-level note and top-level order where they said category: New top-level note, Reverse top-level order, Delete top-level note

### Fixed

- On the command line, `ordo task show`, `status`, `priority`, `edit`, `delete` and `move` now find a top-level note or task by its title or id, and `--before`, `--after` and `--parent` accept one as the anchor; `ordo task move <row> --top` takes a row directly under a top-level note out of it, to the top level of the project
- Two ordo sessions on the same data no longer erase each other's saved cursor, and the project picker puts the project you just edited first, so `j` then `Enter` reaches the other one

## [0.18.0] - 2026-12-14

### Changed

- A category is now a top-level note, and a project file is one list of rows (schema 6). A task can also sit at the top level, with no note above it. Pinned categories stay pinned, and folds and filters keep working. The first save turns a file into schema 6, and the old file is kept once in `recovery/<id>.schema5.json`
- The sync format changed (protocol 3). Update every device (the terminal, the phone, the web app and the server) to 0.18.0 before syncing or saving again: an older build refuses the new files and the new sync, and asks to be updated
- In the terminal, the cursor walks one list of rows: a top-level note, or a top-level task with rows under it, is a card titled by it with its fold, count and pin mark, and the top-level tasks with no note above them share one card with no header
- Every category key works on top-level rows in the terminal: `za`/`zc`/`zo`, `S`, `gp`, `gf`, `gn`, `g+`/`g-`/`gm`/`gM`, `m` (which also moves to the top level), `M`, `J`/`K`, cut and paste; `A` adds a top-level note, and `a` on the project row adds a top-level task
- On the board (`B`), each top-level row holding rows is a column and each run of top-level tasks a column titled "Top-level tasks". `h`/`l` move to the previous or next column, like `←`/`→`, and `H`/`L` carry the row with its children to the next column, like `⇧←`/`⇧→`, in normal and visual mode; in the list `h`/`l` do nothing and `H`/`L` still nest like `>`/`<`
- Priority moves to `ctrl+a` (up) and `ctrl+x` (down), in normal mode, on a whole visual selection in one undo step, and on the web; the terminal's multiplexer may keep `ctrl+a` for itself (tmux does by default), in which case press it twice or change the multiplexer's prefix
- The version patch +1 / -1 moves to `g+` / `g-`, on the web landing page too; visual mode loses its version bump, and its `g` jumps to the top
- A parent task shows its fold marker (`▼` / `▶`) left of its checkbox, over the end of its branch when nested, so no level gets wider; its count stays at the end of the first line, in the list and on the board
- `Ctrl+P` and `M` open faster with many projects: a project file is read again only when it changed on disk, and a project that can't be read no longer stops the picker from opening
- The `M` dialog (move to another project) no longer shows blank rows between its title and the first project
- `-C` on the command line also names a top-level task, by its title or its id
- On the web, a project kept in the browser moves to rows when it opens, with its categories as top-level notes; the list shows the top-level tasks in a block of their own, and the categories page acts on top-level notes
- On the phone, the categories page is now the top-level rows of the project, tasks included, and the ⋮ menu entry is named for it
- On the phone, a task opens with its description rendered, with no markers, struck words crossed out and links that open. A tap on it brings the editor with the cursor at the end of the line you touched, and leaving the field shows the rendering again, as on the web. A task with no description still opens on the field

### Added

- On the web, an overview of a project as cards, one per top-level note holding rows plus one for the top-level tasks: the `Overview` button in the header or `B` opens it, a click on a row opens it beside the cards, a click on a card's title or its `+n` goes back to the list there, a row dragged onto another card moves there with its rows (one undo), and `H`/`L` carry the selected row to the card before or after
- On the phone, an overview of the project: every top-level note and the top-level tasks as columns on one zoomed-out canvas. Pinch to zoom, tap a column to zoom onto it and a row to open it, double-tap a header to go back to the list there, and hold a row then drag it to another column. Open it from the ⋮ menu or by pinching in on the list; the phone remembers it per project
- In a description, `~~text~~` is struck through, in the terminal, on the web and on the phone: the editor crosses the words out and dims the tildes, and the rendered description hides them

### Fixed

- Typing in a description of a few thousand lines no longer takes seconds a key. In the terminal, a key in 3000 lines goes from 1.7 s to 85 ms. On the web, styling 3000 lines goes from 2.3 s to under 70 ms. On the phone, such a description opens in about a second and a typed letter shows at once, where it froze for many seconds and could crash the page: the editor holds a hundred lines at a time, the lines around them stay rendered above and below, and a tap on them moves the editor there
- `kill -INT` ends ordo quietly, like `kill -TERM`, with no error printed and your last edits saved

## [0.17.1] - 2026-12-12

### Fixed

- On the web, the workspace menu on a wide screen shows each project count as quiet text after the name, as on a phone, instead of after a comma
- On the web, a pinned project shows its pin in the phone's tab row
- On the web, a category rename that meets a clash hides its sheet while the clash dialog asks, and Cancel brings the sheet back with the name you typed
- On the phone, Enter on an empty list item (`- `, `1. `, `- [ ] `, `> `) ends the list in a description instead of piling up newlines, with a hardware key or the keyboard's own
- On the phone, the drawer reopens on the projects of your workspace, not on the workspace list

## [0.17.0] - 2026-12-12

### Added

- On the web, a task's description is markdown: while you type, headings, bold, code, links and checkboxes are coloured and the markers fade, and Enter continues a list or a checkbox (and ends it on an empty item). `Tab` and `Shift+Tab` indent a list item, `Ctrl/⌘+B`, `I`, `K` and `E` make bold, italic, a link and code (on a selection or the word under the cursor), `Alt+X` toggles a checkbox, and `(`, `[` and `` ` `` close themselves. A row of buttons does the same on a phone. `Ctrl/⌘+Enter` saves
- On the web, a description reads rendered on the task page and in the list, with no backticks or dashes, and a task with checkboxes shows `1/3` beside its priority
- On the web, the projects sit in a drawer opened from the bar's menu button, and in a sidebar from 68 rem wide: a block on top names the workspace you are in, with its project count, and a tap swaps to the other workspaces (a group of projects is a workspace, and "Other" shows only while some project has no group). Below it, "Pinned" and "Recent" list the projects with the time of their last change (`2 h`, `Yesterday`, `1 w`), New project sits at the foot, and the workspace you chose is still there at the next visit. A link to a project in another workspace switches to it. The group headers and the line between groups in the phone's tabs are gone
- On the web, a project's sheet pins and unpins it, and the project menu has Reverse category order, one step you can undo
- On the web, a category name that clashes with a numbered one lists core's answers in order, including shifting the other numbered categories up or down with full names, as in `Sprint 4 → Sprint 5, Sprint 3 → Sprint 4, then add Sprint 3`, applied as one step with one Undo
- In the TUI, `M` moves the row under the cursor, or a visual selection with the rows nested under it, to another project: pick the project, then the category or note there. `u` brings them back in both projects at once
- In the TUI project picker, `p` pins the project under the cursor to the top, or unpins it, and pinned projects are marked
- `ordo project pin <project>` and `ordo project unpin <project>` pin a project so it lists first, and `ordo project list` marks the pinned ones (`pinned` in `-j`). The phone, the web and the TUI picker follow
- In the TUI, `B` shows the project as a board: one column per category in bands, `←`/`→` between columns, `shift+→`/`shift+←` carrying the row to the next or previous column, and every other key working on the cursor row. A narrow terminal shows fewer columns, then the list, and says so
- In the app, a description is markdown: headings, bold, italic, code, links, quotes and lists are coloured as you type, with the markers dimmed
- In the app, Enter in a list goes on with the next item or box and ends the list on an empty one, `(`, `[`, `*` and a backtick close themselves, and a bar above the keyboard wraps the selection in bold, italic, code or a link, toggles a checkbox or a bullet, and indents or outdents. A hardware keyboard has Ctrl+B, I, E and K, and Tab and Shift+Tab
- In the app, a task's row in the list shows the start of its description rendered, without `**`, `#` or backticks, and a `1/3` chip counts its checkboxes done
- In the app, a project pins and unpins from the ⋮ menu, a long-pressed drawer row and the project sheet; a pinned tab shows a pin
- In the app, the ⋮ menu has "Reverse category order" (when a project has more than one category), undone from the Undo bar

### Changed

- On the web, "Add a description" on an empty task is a small quiet line, no longer text the size of a description
- In the TUI, the project picker lists pinned projects first, then by last change, newest first, instead of by what you opened last on this device. The groups stay
- In the TUI, a description is markdown. The editor highlights it as you type, with the markers dimmed and headings, code, links and checkboxes in colour. `shift+enter` starts a new line and carries a list or a checkbox on, an empty item ends the list, `tab` and `shift+tab` indent and outdent a list item, `alt+x` ticks or unticks a checkbox, and `ctrl+o` then `b`, `i`, `c` or `k` wraps the selection in bold, italic, code or a link, `1`, `2` or `3` makes a heading and `-` a bullet. Typing `*`, `_`, a backtick, `[` or `(` over a selection wraps it, `[`, `(` and a backtick close themselves, and a URL pasted over a selection makes a link
- In the TUI, `ctrl+l` in the description editor swaps the dialog for a page that fills the screen and back, and the next editor opens as the one you left
- On the web, the project menu no longer has Rename and Group: tap the open project's name, in the tabs, the sidebar or the drawer, for its sheet, which opens on the name with a Rename row, as the category sheet does. The filter switch says On or Off beside it, and the disabled Pair button says what it waits for
- On the web, a screen that already shows a change (a rename, a group, a pin, an import) no longer adds a bar saying it, and the bar that stays, with its Undo, goes after 4 seconds instead of 6
- On the web, with no task open the list takes a readable width beside the projects instead of leaving a blank pane, and a task opens beside it as before. The + sits at the foot of the list and never over its last row. Below 68 rem the projects stay behind the bar's button
- In the TUI, the description editor is a calm dialog: the task's title and the keys sit in its border, its height never changes as you type or move, and the list behind is dimmed with no band from the selected row. On the page, a line under the text shows the cursor's line and column and the word count
- In the TUI, a collapsed row with a description ends with a chip of its checkboxes, `☑ 1/3` or `☐ 0/4`, with `▣ 2` for images, and an expanded description shows its markdown without the markers, with no italic and no priority colour, blank lines left out and each image as a chip
- In the app, the tabs and the lists show one workspace at a time, picked from a drawer (the ☰ button): the account block at its top opens the workspaces (Perso, Work, and Other for projects with no group, only when one exists), and the workspace you were in comes back on the next launch. A link or a search to a project in another workspace switches to it
- In the app, projects rank the same as on the other devices: pinned first, then the most recently updated, and the tabs follow a change live instead of staying frozen until the app comes back to the front. A project's row in the drawer shows how long ago it was updated
- In the app, the "Group" choice is now "Workspace", with an "Other" choice to take a project out of its group, and a new project joins the workspace you are in. Setting a workspace, a pin, an import or a rename saved from its own field no longer shows an Undo bar
- In the app, the Undo bar goes away on a swipe to the left or the right, and stays 4 seconds
- In the app, a rename that clashes with a numbered category lists what core proposes in words (`Shift up: Sprint 2 → Sprint 3, then Sprint 1 → Sprint 2`), and applying one is a single Undo
- In the TUI, a row that holds rows stands out: a note shows `▼` or `▶` in place of its dash, a task ends with `▼ 1/3` or `▶ 1/3` (done out of all the tasks under it), and its title is bold, folded or not. A priority mark on a parent never moves its children
- In the TUI, `H` and `L` un-nest and nest like `<` and `>`, on a row and on a visual range
- In the TUI, renaming a category to a number another one holds (`Sprint 3`, `v2`, `0.16.1 - polish`) first offers to shift the others up or down, in whichever direction the rename goes and with full names, as in `0.16.2 → 0.16.3, then 0.16.1 → 0.16.2` or the swap `0.16.1 → 0.16.2, then 0.16.2 → 0.16.1` (`U`, `D`), applied as one undo, then the next free number up and down (`u`, `d`). It no longer offers the name the category already has, or a 0

### Fixed

- Wrapping a word in bold, italic or code leaves it selected without the closing marker, so wrapping it again takes the markers off instead of doubling them
- In the TUI, while "Delete N rows?" is open, the rows it takes stay highlighted, the rows nested under them included, and the dialog sits below them or above, no longer over them
- In the TUI, folding, filtering, nesting, searching and moving the cursor no longer wait for the disk: the writes of the fold, the filter, the cursor and the open time happen in the background, in order, and a quit by `q`, Ctrl+C, a closed terminal or a stop signal lands them first. On a slow disk, such as a Windows-hosted one under WSL, each of these keys used to take a tenth of a second or more
- On the web, the project menu is no longer cut off on a phone, and the top bar of a project with no category yet shows the project's name instead of nothing

## [0.16.2] - 2026-12-10

### Fixed

- In the app, the end of a long description stays where it is when the keyboard goes down, by Back or by the keyboard's own button, instead of sliding down half a line
- In the app, when the keyboard goes down, the field you were typing in lets go of its cursor and keeps what you typed: a title or a description is saved, and a subtask or a note you were writing is added. A tap in the field puts the cursor there and brings the keyboard back
- In the app, a line you tap near the bottom of a long description after the keyboard went down rises just above the keyboard as it comes back, instead of the page jumping back and leaving the cursor hidden under the keyboard until you type
- In the app, the + rises above an "Added … / Undo" bar the moment you come back to the list from a task's page, so a tap meant for + no longer lands on Undo and takes back what you just added
- In the TUI, a cut or a delete counts every row it takes, notes, separators and the rows under them included, as `Cut: 1 row` or `Delete 6 rows?`, and a status change counts its tasks: `Set 3 tasks to Completed`
- On the web, deleting a project or a category says `1 category` and `1 task` in the singular, and leaves out a count of 0
- On the web, a link to a project opens that project in a browser that has no copy of it yet, once the first sync brings it, instead of the first project of the list
- `ordo category move <category> --up 3` takes the count after a space, as `--up=3` does, and `--down` alike; `--up` alone still moves it one place
- The CLI's errors and prompts print a category name with `\/` as you typed it, no longer doubling the backslash

## [0.16.1] - 2026-12-09

### Changed

- In the app, the rows under a task or a note are drawn with a thin line from the parent's icon down to its last row, one level every 24 dp, in place of the subtask count: a folded row shows `1/3` beside its chevron, and a note that holds rows reads as a heading. A long press lifts any row with everything under it, at any depth; slide the finger right or left by a level to drop it under the row above or out of its parent, and a row dropped into a folded one lands last under it and opens it. A task's page lists every row under it with the same lines, adds a subtask or a note under it, and names every row above it, each one a tap away

### Fixed

- On the web, a second separator or note added from a category's ⋮ menu lands below the first one, as on the phone, not above it
- `ordo category move --up=N` and `--down=N` past the end stop at the first or last place instead of failing, and a negative count is refused
- `ordo export -f json` stamps the schema a save would write, so an older ordo refuses a file whose rows it would flatten
- `gs` on the phone or the web no longer overwrites a title renamed on another device meanwhile: the swap keeps the new title as the first line of the description
- In the TUI, a paste or a move counts every row it moved, notes, separators and the rows under them included: `Moved 6 rows from Alpha`
- In the app, a long description you scrolled through while typing stays on the lines you were reading when you come back from another app, turn the phone or the keyboard goes down and up, instead of jumping back to the cursor. Typing or moving the cursor brings it back into view

## [0.16.0] - 2026-12-07

### Added

- A note takes a description and images, as a task does: in the TUI with the same keys, the `¶` mark and the description row, on a note's page in the app and the web, and in a markdown export or import. `c` and the app's ⋮ keep the description when a task becomes a note and back, and the rows under it stay under it. A server from before 0.16 refuses a note's description
- Renaming a category to a taken name that ends in a number, as in `Sprint 3`, also offers the next free number up and down, in the TUI, the phone and the web
- A cut pasted in another project moves the rows out of the project they were cut from, with their subtasks, descriptions and tags; `u` puts them back there
- `gs` swaps a task's title and its description: the description's first line becomes the title, and the old title heads the rest of the description
- In the app, the filter sheet has a Section row: pick one or more separators and the list shows only the rows under them. Every separator still draws, so you see where the hidden sections stand
- In the app, Settings has a Sync row that says where the sync stands, `Synced 2 min ago` or `3 edits waiting`, and opens the sync sheet even when all is well, with a Sync now button. The time of the last sync survives a restart
- `ordo task add --kind note` and `--kind separator` add a note or a separator, a separator with or without a label, and `ordo task edit --kind note` turns a task into a note heading the rows under it, `--kind task` back. Notes and separators answer by ID in `task show`, `edit`, `delete` and `move`, and completion offers them
- `ordo task move` places a row as well as changing its category: `--parent <id>` nests it under a task or a note, which is how a task becomes what a sub-category was, `--top` lifts it to the top level, and `--before`/`--after <id>` put it next to another row
- `ordo category move` reorders categories, with `--first`, `--last`, `--before`/`--after <name>` or `--up`/`--down [n]`
- `ordo task`, `category` and `project delete` take `--yes` (`-y`) to delete without asking
- `ordo categories` has a NOTES column, and the JSON of a category and a project has a `note_count` beside `task_count`
- In the web app, the filter sheet has a Section row: pick separators to see only the rows under them. Every separator still shows, the others with the count of rows they hide
- In the TUI, the filter has a Section row: pick separators to see only the rows under them
- In the TUI, a category can have a filter of its own, by status, priority or tag, that leaves the other categories whole: the filter's `Only in <category>` row, or `gf` on any row of it, opens it, and the category's header reads `[filtered]`. It is kept in the project's view file as `filter.per_category`
- In the TUI, `J` and `K` move a task or a visual selection into a folded category instead of refusing: the category opens, and the opposite `J`/`K` right after takes the rows back out and folds it again, while any other key keeps it open. One `u` takes back the move and the unfold together

### Changed

- A project saved with a row nested deeper than one level, or with a note that holds rows or sits under one, is stamped schema 5: an ordo before this version refuses to open it and says to upgrade, so update every device before editing such a project on one of them. A project without that keeps opening in older versions. The app and the web app must be updated together with `ordo serve`: the sync protocol is now 2, and an older one is told to update
- `-` adds a note and `_` a separator, in the TUI and on the web's keyboard, the other way round from before; `o` still adds a note
- In the TUI, every category header has one blank line above it and none under it, folded or open, so folded categories no longer stack one per row and an open category's rows start right under its name
- In the app, separators draw as real separators under a filter: one whose rows the filter hides is drawn like any separator, with only its `2 hidden` count muted beside the label, instead of as a faint line, and one with nothing hidden under it is just the separator
- A task or a note now holds tasks and notes, as deep as you like, where a task held one level of subtasks. `>` nests a row one level under the one above it and `<` takes it back out one level, in the TUI, the app and the web. A parent task keeps its own status and counts the tasks under it at every depth. Deleting or cutting a row takes everything under it. The markdown export indents each level and the import reads it back
- In the TUI, a category's rows start under its name, and each level sits four columns further in, joined to its parent by faint `├─`, `└─` and `│` lines drawn down from the parent's status mark. Under a filter the lines join the rows that show. A note that holds rows reads bold, and a parent shows its `done/total` only when folded, after a `▶`, or how many rows it hides when they are all notes
- In the TUI, `m` also offers each note that holds rows, under its category, and puts the rows last inside the one you pick. Typing `/` finds a note by its category's name or its own
- In the TUI, `gA` adds a note right after the focused row, at its level, to head the rows typed next: name it, and each `enter` adds a task inside it, until an `enter` on an empty one or an `esc`. A note works as the sub-category of old, and `gA` is back to make one
- Sub-categories are gone: a category holds rows, not categories. A file that has some opens with each one as a note in its parent category, after the category's own rows, with the sub-category's rows under it, so a meeting's sub-category becomes a note holding that meeting's notes and to-dos. A separator inside a sub-category becomes a note holding its section when it has a label, and goes when it has none. A fold on the sub-category stays on its note, and a filter on it is dropped. `gA`, `ordo category add --parent`, the app's "Add sub-category" and the second level of the categories screens are gone with them, and category names are now unique in the whole project
- In the web app, rows show their tree at any depth: each level steps in, and a thin line runs from an open row down to its last row, as on the phone. A folded row counts the done tasks under it, and a note holding rows reads as a heading, its fold button saying "rows under". Dragging a row lifts the rows under it with it, and dragging it sideways nests it under the row above or takes it back out. A task's page lists every row under it, adds a subtask or a note at any level, and shows the rows it sits under as links at its top
- Under a status or priority filter a note always shows, with the notes under it; the tasks under it are filtered like any task, and a row that shows keeps the rows it sits under on screen. A tag filter or the search still hides a note
- ordo.ilyasturki.com counts its visits with Umami, without cookies. The private build that `ordo serve` answers with sends nothing
- In the web app, a separator whose section the filter leaves empty draws as the separator itself, and one whose rows the filter hides reads like a separator too, with `· 2 hidden` beside its label
- In the TUI, a separator stays a real separator under a filter, even when the filter hides every row of its section: it adds, deletes, relabels, moves and takes a note or a separator under it as without a filter, with a faint `· 2 hidden` after its label. A new row the filter would hide stays in view, marked `(filtered out)`, until the cursor leaves it, instead of being refused. This replaces 0.15.2's one-line `── Done · 2 hidden` section
- `ordo tasks` lists notes and separators in their place in the tree, each with its kind, so a task under a note no longer reads as under the task above. Under `-s` or `--priority` it also prints the rows a match sits under; `-j` lists the matches alone
- Under `-j`, every add and edit prints the task, category or project it made or changed, with its `id`, and every other command that changes something prints `{"message": …}` instead of a line of text
- A delete with nothing to answer its prompt, as in a script, fails and says to pass `--yes`, where it waited. The prompt goes to stderr, and `-f` stays as another name for `--yes`
- In a folder linked to no project, a command that falls back to another project says so on stderr, naming it and `ordo project link`
- `-C` reads `\/` as a `/` in a category name, as the markdown export writes it, so `-C 'CI\/CD'` names the category `CI/CD`

### Fixed

- In the app, the description you are typing keeps its text, its cursor and the cursor's line on screen across a rotation, a resize into split screen, a switch to another app and back, the app being closed in the background, and the keyboard going down and up. In a long description the line you type on stays above the keyboard, without the empty band that sat between them, and a description changed on another device while you scroll keeps the line you were reading in place
- In the app, a separator added under a filter is added and drawn in its place, instead of being refused. Two separators added in a row keep the order you added them in, a tap right after adding one goes through to the list instead of being taken by the closing sheet, and a separator added out of sight scrolls into view
- In the app, a project you put in a group joins that group's tabs at once, instead of keeping its old place until the app came back from the background
- In the web app, a project put in a group joins the other projects of that group in the side list and the tabs, instead of keeping its place and showing the group's name a second time until a reload
- In the web app, a second separator added in a row under a filter is no longer refused with "Clear the filter to add a separator here"
- In the TUI, a second separator added in a row under a filter is no longer refused with "Clear the filter to add a separator here"

## [0.15.2] - 2026-11-22

### Changed

- Under a filter, a separator whose rows the filter all hides stays in place as one faint line, `── Done · 2 hidden`, in the TUI, the app and the web, instead of vanishing with its rows. `enter` on it, or a tap, shows them under it and reads `Done · hide 2` until you hide them again or leave the category; `(N hidden by the filter)` at the category's end now counts only the rows outside such lines. `J`/`K` and a drag take the line as one row: above it lands before the section, just under it lands at the section's end, where its separator shows again. The line itself moves its separator, as a separator does. This replaces 0.15.0's guesses that kept a row moved up from landing in a section the filter hid

### Fixed

- In the app, a swipe down on the add sheet or a name sheet takes the keyboard down with it under the finger, as one motion, instead of the sheet sliding under a keyboard that stays put and leaves after
- In the app, a back swipe on a sheet moves the sheet and the keyboard with the finger and saves when you let go, instead of saving as the swipe starts. A swipe taken back leaves the sheet, the keyboard and your text as they were, where it used to save anyway and leave the keyboard up over the list
- In the app, a back right after opening a sheet closes it for good: the keyboard no longer rises after it, carrying the empty sheet up. What you typed stays in the field until the sheet is gone, instead of the field emptying before it moves

## [0.15.1] - 2026-11-19

### Security

- The web app runs on SvelteKit 3, which closes the four SvelteKit 2 advisories GitHub raised. None reached the static builds, which use none of the affected features

## [0.15.0] - 2026-11-19

### Added

- `shift+enter` in a task's title being edited keeps the text before the cursor as the title and moves what follows to the top of the description, as one undo step, then opens the description editor on it. At the end of the title, it saves the title and opens the description
- `gn` on a category named after a version, or any row in it, adds the next version's category: `v1.3.0 - polish` gives `v1.4.0`, in the same format and without the label, on the newest side of the versions you have, newest first or last as the project runs them. Its name opens in the editor to tweak, `esc` saves it like `enter`, and it is one undo step. With no version in the name, the status line says so. The app's category menu has Add next version
- A web app, in two static builds from the flake: `web-site`, the public site with the app at `/app/` keeping projects in the browser, and `web-private`, the app alone for the host that proxies `ordo serve`. It runs edits through the same Go code as the TUI and the phone, and imports and exports a project's JSON file
- The public site serves a `robots.txt` that keeps crawlers out of `/app` and a `sitemap.xml` listing the landing
- `c` turns a task into a note and a note into a task, on the cursor's row or a visual range, in one undo step. A task loses its status and priority; one with a description, an image or subtasks, or a subtask, stays a task, and the status line says why. In the app, a task's ⋮ has Turn into note, and a note's Turn into task. A server from before this release refuses it
- `o` adds a note below the cursor, like `_`, in one press on any keyboard layout
- In the app, holding `+` opens a menu of what it can add to the focused category: a task, a note, a separator, a category or a project. A tap still adds a task, and in a project without categories the `+` adds the first one
- The web app has every screen of the phone app in its look, keeping its projects and images in the browser: tabs and one list on a phone, a project list and the open task beside its list on a wider screen. Create, rename, group and delete projects, add and order categories, fold them, step statuses, set priorities, tags and subtasks, add notes and separators, turn a task into a note and back, attach images, search and filter, and undo any edit from the snackbar. On a keyboard it takes the TUI's keys, `?` listing them
- The web app drags rows into place with the mouse, or a finger held on them: a task with its subtasks, a note or a separator, within its category or into another, the list scrolling at its edges. The categories page drags categories, with their sub-categories. A drop lands where it shows under the filter and folded headers, as on the phone, and `u` takes it back
- A landing page at the public site's `/`: the same project in the terminal, the browser and the phone, a version you can bump with `ctrl+a`, `gm` and `gM`, the plain JSON file, and the ways to get Ordo, with copy buttons for the install commands. No cookies, no analytics
- The web app syncs with `ordo serve`, as the phone does: edits show at once, wait in the browser while the server is out of reach, and arrive live from your other devices. The private build signs in with the passphrase or a pairing link opened in it; the public site's "Connect to ordo serve" takes the server's address and a pairing link or the passphrase, and keeps its own projects apart until you sign out. Devices lists who syncs, pairs a new device with its code and signs one out. Importing a project file while signed in puts it on the server. One tab syncs at a time: another offers to take over. A project whose file the server can't open keeps its copy in the browser and shows why under the red cloud

### Changed

- `ordo serve` refuses a sign-in that asks for the browser cookie from another origin, without spending its pairing code or counting a wrong guess
- The app answers an edit as soon as it is made: the phone saves it right after, in order, instead of the buzz waiting on the disk. A sync that brings nothing new redraws nothing and leaves the saved queue alone, a cold start shows the project you were on before loading the others, and with the server out of reach the live stream retries every 5 seconds, then less often, up to once a minute
- A change from Syncthing or the phone no longer freezes the TUI for a moment after a long session of edits: undo history catches up with it only when `u` or `ctrl+r` reaches a step, and merging is faster on big projects
- `esc` in a title, name, note, separator label or description being edited saves it, as `enter` does, instead of throwing the text away: `u` takes it back. A new row left empty still goes away, and a name already taken keeps the editor open until a second `esc` drops the edit. Search, the filters, a command's prompt and the pickers keep `esc` as cancel
- The description editor names its task under its heading, the title cut to one row, and grows with the text up to the screen's height, its top staying put. It follows a terminal resize, and a description past 99 lines takes a new line again
- Every dialog is one list, the same width each time: `↑`/`↓` or `j`/`k` move a full-width highlight, `enter` picks, `esc` cancels, and the underlined letter or the leading digit picks a row at once. It covers the delete and quit questions, the conflict, name-clash and paste choices, and the tag, link, copy and move pickers; the key hints under them are gone. Delete reads red
- The delete question's "keep the subtasks" (and sub-categories) is `s`, since `k` moves; `y` and `n` still answer every question. On a project, `d` no longer deletes from the question: `enter` or `y` does
- `esc` in the conflict dialog keeps theirs for every conflict left, and `u` brings yours back; `a` and `h` (or `M` and `T`) take all mine or all theirs
- `m` in the picker lists the groups in use, the project's current one marked, then No group and New group…: pick one with `enter`, a digit, `n` or `w`. New group… asks the name, and `esc` there saves it like `enter`. `tab` no longer cycles through the groups
- The app's add sheet and name sheets ride the keyboard: they rise and leave with it in one motion, and back, a swipe down or a tap outside saves what you typed, with an Undo, instead of dropping it. An empty new task, category or note adds nothing, and a save the filter or a taken name refuses keeps the sheet up until you dismiss it again. The priority, colour and category menus no longer take the keyboard down, and the sheets keep their text when the phone rotates
- On a task's page in the app, a subtask typed and left is added as you leave the field or the page, and a description rewritten on another device while you type keeps both texts, the other one first, instead of replacing yours
- A new project starts empty, from the TUI, `ordo init` and `ordo project add` as from the app: no sample categories or tasks to delete first. An empty project says "No categories yet: A adds one, ? shows the keys", and `a` there opens the first category's name, as `A` does

### Fixed

- A save no longer overwrites a version Syncthing put in place while the save was writing: the TUI merges it with your edits, and the CLI and `ordo serve` redo their change on it. See [`docs/file-format.md`](docs/file-format.md#writing-a-file)
- An `$EDITOR` that exits with an error leaves its file in place, named in the status line, instead of deleting what it wrote
- Rows shown by `enter` on `(N hidden by the filter)` and moved into another category with `J`/`K`, one or a visual range, stay shown and selected until the cursor leaves them, instead of hiding and leaving visual mode on `0 tasks selected`. Visual mode now ends by itself when none of its rows shows, and its status line counts notes and separators too, as `2 tasks, 1 note selected`. `m` says when the filter hides the rows where they landed
- `K` on a row, or a visual range, just under a section the filter hides whole now lands it above that section, where it shows, instead of inside it with the hidden separator popping up beside it
- `t` reaches every tag dot, those other tasks of the category wear included: it starts at a free one, steps through the rest and ends on none
- In the app under a filter, a row dropped just above a separator, or last in a category, stays in the section shown around it, instead of bringing up a separator the filter hides
- In the app, a row dragged up into an empty category stays there instead of bouncing back under the next header, and an empty category keeps its "No tasks" line while a row passes through
- In the app, a row flicked and let go at once lands where the finger left it, instead of a row or two short

### Removed

- **Breaking:** time estimates, everywhere. The TUI drops `ctrl+t`, the `~1h` marks and the Estimate line in `gi`; the app drops the Estimate chip and picker. `ordo task add` and `ordo task edit` no longer take `-e`/`--estimate`, `ordo tasks -l` and `ordo categories` lose the ESTIMATE column, and their JSON loses `estimate_minutes`. A project file keeps its `estimate_minutes` until ordo next saves it, then drops the key. An app not yet updated gets its estimate edits refused by an updated `ordo serve`

## [0.14.3] - 2026-11-11

### Added

- `ordo pick <name>` opens that project: the exact name, else a unique name prefix, else a unique part of a name (a capital makes it case-sensitive). When several match, the picker opens with the name already in its filter, and with none the command exits with `no project matches "<name>"`. Shell completion offers the project names
- `z+` and `z-` show more or fewer rows of every long title, name and description: 3, 6, 10, then whole, and back. The status line says the new limit, and ordo starts at 3 again on the next launch. `j` and `k` scroll through a row taller than the screen before leaving it
- `ctrl+g` in a title, name or description being edited opens its unsaved text in `$VISUAL` or `$EDITOR`, as in Claude Code. Back from the editor, the field holds the new text, a title with its lines joined, and `enter` saves or `esc` cancels as usual; an editor that fails leaves the field as it was. It takes `ctrl+g` from select-all in the description editor
- `gy` offers each path written in a title or description (`/…`, `~/…`, `./…`, `../…`, `file://…`) as typed, and no longer offers the digits inside a path, as in the `2` of `/x/v2`
- Path suggestions while typing: a word starting `/`, `~/`, `./` or `../` in a title, note, separator or description lists the matching files under the field. `tab` completes the picked one, and a directory's list follows; `↑`/`↓` pick; `esc` closes the list, and a second `esc` cancels as before
- Separators and notes take a tag: `t`, `T`, `gt` and `p` mark them as they mark a task, the dot shows on the row, `●` after the rule's lead or the note's dash, and the info view names it. The tasks below keep their own. In the app, the row shows its dot and its page has the tag field. A server from before this release leaves such a tag off
- Project groups, such as Work and Perso: `m` in the picker (`ctrl+p`) sets the focused project's group, `tab` completing and cycling through the groups in use, and an empty name clears it. The picker lists each group under a separator bearing its name, the groups ordered by their most recent project and the projects without a group last; `/` still searches them all, and with no group set the picker looks as before. `ordo project group <project> <group>` sets one (`""` clears it), `ordo project group <project>` shows it, and `ordo projects` (or `ordo project list`) lists them by group. The app's project menu has Group, and its tabs follow the same order, with a divider between groups. A group change moves no project in the recency order, and older builds drop the group. See [`docs/file-format.md`](docs/file-format.md#groups)

### Changed

- A task whose description is hidden shows a bold blue `¶` after its title, with the description's first line faint in what is left of the row. A row expanded with `ze` while descriptions are hidden drops the mark, since its description shows
- Separators and notes follow their section under the filter instead of all hiding: one shows when a task below it, up to the next separator, shows, or when the filter holds its own tag, and a category-only filter keeps all of them. `-` and `_` work under a filter when the new row would show. The app filters the same way
- A note starts with a dash under the status column, its text lined up with the task titles, wrapped lines and the editor included, whatever the status display; the app draws it the same way. A copied note stays `> text`
- An outside change now merges into the open project instead of refusing your edits, whichever writer made it: an edit committed under an open input, or one a sync tool replaced after it saved, stays, row by row and field by field, with no prompt. Only one field changed to two values asks: `m` keeps yours, `t` theirs, `b` both, with yours as a copy just below, `M` and `T` the rest, and `u` takes it back. An edited row outlives a delete. `r` keeps your edits, undo survives a change from outside, and what a choice could discard stays in `recovery/`. See [`docs/file-format.md`](docs/file-format.md#edits-from-outside)
- A long description keeps its three rows when the cursor lands on it, instead of growing to ten, so the rows below never shift. `ze` still shows it whole

### Fixed

- Deleting a visual selection leaves the cursor where the selection started: on the row that took its first slot, or the one above when nothing follows, instead of a few rows further down

## [0.14.2] - 2026-11-04

### Added

- Pinned categories: `gp` pins or unpins the category under the cursor, and the app's category menu has Pin and Unpin. A pinned category comes first among its siblings, in the list, the pickers, the filter and `ordo categories`, marked with a faint `↑` in the TUI and a pin in the app. A pinned category takes its sub-categories along, and a pinned sub-category goes first under its parent. Moves, adds and pastes keep pinned ones first: `J` and `K` stop at the end of the pinned run. Older builds keep the order but drop the pin. See [`docs/file-format.md`](docs/file-format.md#pins)
- `gA` adds a sub-category: on a category or any row in it, a new last sub-category of it; on a sub-category, a new last sibling. The parent unfolds and the name editor opens, as with `A`
- Notes: `_` adds a line of free text below the focused row, with no status or priority, and opens it for typing. It wraps like a title, moves, cuts, copies and deletes like a separator, and hides under a filter. It copies as `> text`, and a pasted or imported `> ` line comes back as a note. The app shows notes in the list, adds one from a category's menu, and drags, edits and deletes it like a separator. A project holding a note is saved as schema 4, which older builds refuse to open: update ordo on every machine, `ordo serve` and the phone before adding the first one. See [`docs/file-format.md`](docs/file-format.md)
- The readline keys in every text field: `ctrl+_` (or `ctrl+/`) undoes the last change, a typed word at a time, with the cursor back where it was; `ctrl+y` yanks what `ctrl+w`, `alt+backspace`, `alt+d`, `ctrl+k` or `ctrl+u` killed, in the same field or another; `ctrl+t` and `alt+t` swap characters and words; `alt+u`, `alt+l` and `alt+c` change a word's case; `alt+<` and `alt+>` go to the start and end. The help filter keeps `ctrl+d` and `ctrl+u` for paging
- `F` turns the filter off and back on and keeps what it holds: off, every task shows, with no `[filtered]` and no hidden rows, and a change in `f` turns it on again. The app's filter sheet has the same switch at its top, and its filter button shows when the filter is off. Both keep the switch in the project's view file; an older TUI, app or `ordo serve` shows such a filter on and turns it back on when it changes it. See [`docs/file-format.md`](docs/file-format.md#views)
- `ordo changelog` prints the changelog, to pipe into a pager, next to `gc` in the TUI

### Changed

- Naming a category like one of its siblings opens a chooser instead of the merge offer: `t` names this one with the next free number, as in "Fix (2)", `o` gives that number to the other one, `m` merges as before, and `esc` goes back to the name. In the app, the add and rename sheets offer the first two, or Cancel
- `J` and `K` move a sub-category past its parent's edge: `K` on the first one makes it the last sub-category of the category above, `J` on the last one the first of the category below, unfolding it. The first and last top-level categories still stop it, and so does a sub-category of the same name there
- The app's list shows a task title on two lines at most, ending in an ellipsis, and a description preview on one line under a title that wraps. The task page still shows the whole title
- The app's snackbar sits on the bottom edge and the `+` (or "Mark done") rises above it while it shows. A status tap in the list or on a subtask no longer snacks unless it lands on done, which still offers Undo, and every snack lasts 4 seconds
- A tap on a category in the app's categories page goes to it: the page closes, the category unfolds, the list scrolls to it and it stays the top bar's category and the `+`'s target until you scroll. Rename, delete, sub-category and separator move behind the row's ⋮. A category the filter hides says so instead
- No priority and medium are one level, Medium, between High and Low in the TUI filter, the info view, the app's pickers and filter, and the CLI, where `--priority medium` and `none` both match it. A medium task carries no `priority` in its file, so the first save rewrites every medium task of an older file, and the markdown export drops the `(medium)` suffix
- The app's add sheet fits on one line under the title: the category, then icons for the description, priority, colour and estimate, then Save. A set value shows in place of its icon, as the priority's arrows, the colour's dot or the estimate, and a long category name shortens instead of pushing Save onto a second line
- The TUI's filter dialog shows each status and priority with the mark its rows draw, `/`, `x`, `▲`, `▼`…, in a column, following the status display and priority colour options. The app's filter sheet shows the status and priority icons on its chips, and a selected chip keeps its icon or tag dot, its fill saying it is on
- The app's Settings: the Version row opens the changelog, offline, and the Server and Sync rows, which did nothing, are gone; the server shows under Devices as "Signed in to …"
- `just run` runs from source on a fresh copy of your data and config, so a dev build never writes the real files; `just run-real` keeps the old behaviour
- A new app icon: three white bars climbing to the right on indigo, larger on the home screen, whole as a themed icon, and on orange for the Ordo Dev build. The README carries it too
- The app looks more finished: a task's values are the same outlined chips in the list, the add sheet and the task page, legible in dark mode; the task page's image button sits in its top bar, and its subtasks line up with the field that adds them; sheet actions are full-width rows; every empty screen shows its line in the middle; the top bar tints as the list scrolls under it instead of a fixed line; and a ⋮ on Home holds the project's rename, categories, new category, delete and Settings, the tab gestures staying as shortcuts

### Fixed

- The `gc` changelog dialog no longer ends with the list of comparison links
- `alt+d` on a word's last letter in a title, a name, the search or a filter deletes that letter alone, no longer the next word with it
- A row dragged in the app lands where you let it go instead of snapping back: past the line counting what the filter hides, while the previous drop is still saving, back to where it started, or into a category the filter hides, where it stays in sight. A row dropped under a folded category lands first in it and unfolds it, and the confirming buzz comes only once the move is saved. The list scrolls when a row is held just above the navigation bar, follows the row under your finger even when a task is held by one of its subtasks, and no longer scrolls back when you lift the top row of a scrolled list. On the categories page, a category dragged back where it was stays there

## [0.14.1] - 2026-11-01

### Added

- A long press on a project tab or a category header in the app opens that project's categories on a page of their own, as a tree. Drag a row to reorder it among its siblings, its sub-categories with it, and every move offers Undo; a tap opens the menu the header's tap does, and the `+` adds a category. On another project's tab the app goes to that project first. Tapping the current tab still opens the project's menu. The move reaches `ordo serve` as a new `category.place` op in [`docs/sync.md`](docs/sync.md)
- Folds in the app: a chevron folds a category or a task with subtasks, as `za` does in the TUI. A folded category shows its status, how many of its tasks are finished and its estimate, and hides its sub-categories; a folded task keeps its subtask count. A tap on the header still opens its menu, search looks through folds, and adding to a folded category unfolds it

### Changed

- The TUI notices an outside change to the open project's file within a second, without a keypress. With no edit waiting it reloads by itself, keeps the cursor on the same row and says `Changed on disk: reloaded`; a dialog or an input left open waits until it closes. With an edit waiting or refused, `[changed on disk: r drops N edits]` shows at once instead of at the next save, and `r` and the quit confirmations work as before
- The `(N hidden by the filter)` row stays while it shows those tasks and reads `(hide the N filtered out)`: `enter` or `space` on it hides them again with the cursor on it, and so does `esc` from anywhere in the category. Leaving the category still hides them, and the saved filter never changes
- The project picker lists the most recently used project first, where it was alphabetical or in a hand-made order. A project is as recent as the later of its last open on this device and its last edit anywhere, one never opened here counts by its last edit, and a tie falls to the name. `J` and `K` no longer reorder the picker, and `state.json` drops `project_order` for `last_opened`, so an older file still loads. `ordo project list` and completion stay alphabetical
- The app's project tabs follow the same order, by the later of the last time you had a project open or edited it on the phone and its last edit anywhere. The order is set when the app starts and each time it comes back to the front, and stays put in between: opening, editing or syncing a project never moves a tab under your finger, and a project that appears meanwhile goes last
- The Android app draws a separator like the terminal does, a thick rule with a short lead before a bold label, in full contrast
- The Android app's add sheet and task page say "Priority" and "Colour" beside their icons until a value is set, the colour control takes a palette icon instead of a label shape, and the priority menu shows each level's arrows
- The app's top bar has two lines: the name of the category taking most of the screen with the search, filter and settings buttons, then the project tabs on their own line, at a larger size. Settings is a gear instead of an account icon
- The app's `+` opens the add sheet on the category the top bar names, not on the last one used, and the sheet can still change it. A category the filter hides falls back to the first one it shows
- Folds, the filter and which directory opens which project now travel with `projects/`: `<id>.view.json` for each project and `.directories.json` for the links, with directories under your home written from `~`. The first run moves them out of `state.json` and leaves what another device already wrote alone. A change arriving applies in an open TUI within a second, with the cursor on its row. Conflict copies of these files are ignored, as Syncthing reports them. See [`docs/file-format.md`](docs/file-format.md)
- The app shows the same filter as the TUI: a change on either side reaches the other through `ordo serve` with no project edit, last writer wins, and one made offline goes out when back. The phone's own filters move over once, unless a file on the server already has one. The current project stays per device. Older apps and servers keep working without it. See [`docs/sync.md`](docs/sync.md#views)

### Removed

- The status-line notice about Syncthing conflict copies. Ordo ignores them; reporting them is Syncthing's job

### Fixed

- The app's name and add sheets rise with the keyboard in one motion: the keyboard no longer covers them before they jump above it

## [0.14.0] - 2026-10-31

### Added

- `l` in the project picker, dialog or full screen, unlinks this directory on the row marked `(linked)`, and the footer reads `l unlink` there. The unlink holds for the rest of the session: opening or creating a project no longer links the directory until `l` links it again
- A Row marks section at the end of `?` names what each glyph on a row means: status boxes, priority arrows, the tag dot, `¶`, `▣`, the estimate, subtask progress, `✂`, separators, folds and `(filtered out)`. The help filter `/` finds them by meaning

### Changed

- **Breaking:** the Android app is now native, in Kotlin and Jetpack Compose with Material 3. The release APK keeps the app id `io.github.ilyasturki.ordo`, its signing key and its launcher name, so it updates the old app in place and home-screen icons keep working, but it starts signed out: pair it again. Edits the old app hasn't synced stay behind, so let it sync before updating. Plain http now reaches only `localhost`, `127.0.0.1` and the emulator's host, so a server on plain http in a LAN needs TLS first. Scan the code needs Google Play services; without them, paste the link
- The app's edits run through the TUI's own Go code, bound with gomobile, and it syncs with `ordo serve` over the same API, in the background too once the app is closed
- Finished tasks stay in place in the app, struck through, and its filter follows the TUI's rules, counting what it hides in each category; a tap on that count shows the hidden rows until you change project or filter
- Projects are tabs over a pager that follows the finger, one `+` opens a sheet on the keyboard to add tasks, and the task page shows only the fields that are set, with Mark done floating at the bottom right. The not-synced icon only shows once edits stay stuck, and tapping it says why. On a paired server, the device shows as `<model> · Ordo`
- Search in the app: the icon beside the filter opens a search bar on the keyboard and narrows the open project's list in place, matching what the TUI's `/` matches: titles, descriptions, separators and category names, smartcase. Back closes it
- Images in the app: a task's thumbnails open a full-screen viewer with pinch to zoom and a swipe between images, and the row of unset fields adds one from the photo picker or the camera. A photo waits on the phone with the edits, counted in the not-synced explanation, and reaches `ordo serve` later even with the app closed. Formats the server refuses, such as a phone's HEIC, become a JPEG
- Settings → Devices in the app: the paired devices with this one marked, signing one out behind a confirm, Sign out, and Pair a new device with the code, the link and the share sheet
- Passphrase sign-in in the app: the sign-in field also takes a server's address, and the passphrase shows only when that server has one, or at once when signing back in after a session ended
- The app moves like any other Android app: its pages open and close, and follow the back gesture, with the system's own animation
- The app does what the TUI does: Mark done stays on the task's page, statuses read Todo, In Progress, Completed and Cancelled (in the app's messages too), a new separator lands first in its category and needs no label, labels read as typed and can be cleared, a task or separator the filter would hide is refused with the TUI's words, finished rows keep their marks, an empty category says No tasks, the filter lists Category before Tag, a sub-category's menu adds a sibling, and deleting the open project opens the first one. "Details" is now "description"
- Undo brings back a category deleted in the app, with its sub-categories and tasks, through a new `category.restore` op in [`docs/sync.md`](docs/sync.md)
- `ordo serve pair` says to scan the code or paste the link in the Ordo app, and warns when it has no address to put in the link but localhost, which a phone can't reach
- `enter` or `space` on a category's `(N hidden by the filter)` row shows those tasks in place, marked `(filtered out)`, until the cursor leaves the category, where it used to clear the whole filter. The filter and its saved copy stay as they were; `f` → Clear all filters still clears it
- The project picker dialog (`ctrl+p`) has the rounded border of the other dialogs, so it stands out from the list behind it. The full-screen picker stays frameless
- Four tag marks instead of eight: `t`, `T`, the filter and the app offer the four coloured dots and drop the diamonds. A diamond already in a project file, or sent by an older app, reads as its colour's dot
- `just native` builds and installs the app as Ordo Dev, `just native-test` and `just native-ui <emulator>` test it, and `just dev-phone` runs it on the USB phone, signed in by itself to a throwaway seeded server

### Removed

- **Breaking:** the browser app and the old Capacitor Android app. `ordo serve` now answers only its sync API, under `/api`, and a short plain-text page anywhere else, so a browser can no longer open your projects and a device pairs through `ordo serve pair` or Devices on a paired device. Every build of `ordo serve` is now the same, with no bundle and no placeholder page. Selecting several tasks and nesting a task by dragging it went with the old app
- `just web`, `just wasm`, `just android`, `just phone` and `just web-deps-hash`. `nix build` no longer needs node

### Fixed

- Creating a project from the picker, or deleting the current project, no longer replaces the directory's link to another project, and deleting the linked project drops its link

## [0.13.0] - 2026-10-29

### Added

- An Android app, attached to each release as an APK. It keeps a copy of every project and a queue of the edits made on it, so it opens at once and works without signal, and the queue reaches the project files through `ordo serve` once the connection is back. The layout follows Google Tasks. Projects are tabs, each category is a card with its own `+` and Completed row, and the task page lists its fields in rows that open their choices
- The app pairs once, by scanning the QR code `ordo serve pair` prints or pasting its link. A long press lifts a row to drag it, and sliding it right nests it under the task above. A sideways swipe on the list changes project, a tap plays the system click sound, a long press buzzes, and Back closes the open sheet or page before it leaves the app
- The app manages categories and projects. A category's ⋮ menu renames it, adds a sub-category or deletes it, New category ends the list, New project follows the tabs, and the top bar's ⋮ renames or deletes the open project. A project made in the app starts empty
- Search and Filter in the app's top bar. The filter picks statuses, priorities, tags and categories, and the app keeps it per project
- Every edit in the app offers Undo in its snackbar, a delete included, offline too
- An open app syncs as soon as a project file changes on the server, from the TUI, Syncthing or another device
- [`docs/sync.md`](docs/sync.md) documents the `/api` the app syncs through, for any other client

### Changed

- `ordo serve` serves the new app to a browser in place of the htmx pages, and a browser paired before stays signed in. A build without the app bundle shows a browser a placeholder page instead and still syncs the Android app. That covers `go install`, the AUR source package and the nix package outside x86_64-linux; the release binaries, Homebrew, `ordo-bin` and the x86_64-linux nix package carry the app
- Undo takes an edit back on the app's own copy and queues the change, so it works offline and after another device's edit, which the htmx app's undo refused

### Removed

- The htmx web app, with its drawer, its Task button and its PWA manifest

## [0.12.1] - 2026-10-22

### Added

- `l` in the project picker links this directory to the highlighted project and opens it, so the next launch here opens it too. The picker marks the linked project `(linked)`
- While a filter hides some of a category's tasks, the category ends with an `(N hidden by the filter)` row the cursor stops on, and `enter` or `space` there clears the filter. It replaces the `(no tasks)` such a category showed, and the shortcut bar reads `f filtered` while a filter is on
- The TUI remembers each project's filter across restarts, in this machine's `state.json`. A new project starts unfiltered, and the web app keeps its own filter
- The web app's sign-in page pairs with a code: Scan code reads the QR code with the camera inside the app, and Pairing link or code takes a pasted link or code. Without a camera it says why and offers the paste field
- Devices → Pair a new device shows a one-time pairing QR code and link on a device already signed in, after the passphrase when one is set. Devices shows which device paired which
- The sign-in page moves on by itself once the device is paired in another tab, and the pair page opened in a browser tab suggests pasting the link into the installed app instead
- Touch gestures in the web app: a swipe from the left edge opens the drawer and a sideways swipe on it or outside it closes it, both following the finger and finishing with its speed; a swipe down on a bottom sheet's handle, or anywhere on it while its content is at the top, closes it; a sideways swipe dismisses the snackbar

### Changed

- A task an edit takes out of the filter stays where it is, marked `(filtered out)`, until the cursor leaves it, so `space` can walk it through every status under a status filter. Status, priority and tag edits all behave this way, in visual mode too, where the rows go once visual mode ends and the cursor moves off them. Before, the tag picker and a pasted tag hid the task at once, and the other edits left it unmarked until the next fold or move
- Revoking a device, from Devices or `ordo serve revoke`, also signs out the devices it paired, and lists them; `ordo serve devices` shows which device paired each
- The web app folds finished tasks into a "Completed (n)" row at the bottom of each category, closed until you open it, and remembers it open. A task goes there once it and all its subtasks are done or cancelled; a finished subtask of an open task stays in place, struck through. The Open, Done and All chips are gone, and separators show again
- A web task's circle still steps through To do, Doing, Done and Cancelled, but the row changes at once and stays put a second after the last tap, then slides into Completed once the task is finished, or back out of it. Undo stays in the snackbar
- The web app no longer shows progress the terminal app lacks: no bar or "N of M done" under a category, no percentage or done count on the projects page. A category keeps its `~` estimate
- A web row shows the first two lines of its task's details in grey, without the images, instead of a notes icon
- `+` on a web category opens an add row at the top of that category with the keyboard up, in place of the New task sheet. Enter adds the task there and opens the next row below it, so a batch keeps its typing order and the keyboard stays up between tasks. Escape or back closes the row; tapping away adds what it holds, then closes it. The Task button opens the row in the category at the top of the screen
- A web category's ⋮ menu offers Add separator, which puts one at the top of the category, Fold, and Select completed, which selects its finished tasks for the bulk actions. With one task selected, the edit sheet offers Separator below, like `-` in the terminal. A new separator opens its label in place, and leaving it empty keeps a bare rule; tapping a separator edits its label
- An empty category on the web reads "No tasks yet", and one whose tasks are all finished "All tasks complete" above its Completed row
- The web app's task page is laid out like Google Tasks: the category name in the top bar moves the task, and `⋮` holds Move up, Move down, Nest or Un-nest and Delete. Status, priority, tag and estimate are one row each showing the current value, and tapping a row opens a sheet with the choices. Details and images follow, then the subtasks with an "Add subtask" row, and a "Mark done" or "Mark open" button sits at the bottom. The created and updated dates are gone from the page
- Dragging in the web app works like Google Tasks. A long-press lifts the row, with a haptic tap where the browser allows, and moving it drags it; sliding it about 40px right nests it under the task above and left un-nests it, the gap it leaves showing the indent before the drop. Letting go without moving selects the row, in place of the old long-press timer that cut drags short. A row no longer nests by accident, a place the drop can't keep isn't offered, an empty category takes a drop, the list scrolls at the screen's edge, a drop never opens the task, and a live refresh waits for the finger to lift. A mouse still drags at once, and Escape cancels

### Fixed

- `y` on a separator copies it as `### label`, or `---` for a bare one, so `p` pastes a separator, here or in another ordo, instead of a task, or instead of the task copied before. `gy` on a separator offers the plain label
- `x` and `d` on a lone separator take it the way they take a task, so `p` puts it back, label and all. `x` cuts it to the clipboard as `y` would copy it, where it used to refuse with "Can only cut tasks", and `d` keeps it for `p` where it used to drop it
- A visual `y` or `Y` copies the separators in the range as those same lines, in order, so pasting the text into another ordo keeps them
- Visual mode from a task moves onto folded categories instead of stopping above them, and never unfolds them. A folded header in the range stands for its whole category, sub-categories included: `y`, `Y`, `x`, `d` and `m` take its tasks and separators along, status and tag edits leave them alone, and the status line counts them (`1 task + 1 folded category (2 tasks) selected`). A range that ran past folded categories used to leave their tasks out. `J`, `K`, `>` and `<` refuse such a range
- The visual delete prompt no longer counts separators as tasks
- A filter on a category that was then deleted, from the TUI, the CLI or another machine, hid every task until "Clear all". The filter now drops a category that no longer exists
- The TUI no longer drops edits silently after the phone, the CLI or Syncthing changed the project first. A refused save marks the project `[changed on disk: r drops N edits]` until `r` reloads it, the mark staying when the status line clears; `q`, `ctrl+c`, switching projects and creating one ask before dropping those edits, and quitting anyway exits with status 1, naming them on stderr
- A save still queued when `r` reloads can no longer land after the reload and overwrite the change it showed: `r` waits for it, and each save is checked against the load it came from
- After a cut whose paste was refused, `r` gives the cut back, so `p` moves the rows instead of leaving a second copy
- `ctrl+c` in the inline title, category or add editor saves what was typed before quitting, as the description editor already did, instead of dropping it. An edit the editor refuses, like a name another category has, keeps the editor open on the first `ctrl+c`, and a second one quits without it. When the project already holds edits that couldn't be saved, it asks first, and `n` goes back to the editor
- `ordo task add` and `ordo task edit` take `-e 2d`, a day being 8 hours, so the CLI reads back the `2d` it and the web app print. It refused any day estimate before
- On the phone, a title or details edit refused because the task changed elsewhere no longer loses the typed text to Reload: the field keeps it and offers Keep mine or Use theirs, and a refresh, an action or leaving the page and coming back keeps it too
- On the phone, text typed into a task another device deletes is no longer lost: "That task is gone" offers Copy, which puts the text on the clipboard. The offer comes back after any other message and after a reload, until Copy takes the text. The open page moves to its project instead of reading "That didn't work"
- Saving a task's details of a few KB on the phone no longer fails behind a reverse proxy: the web app's answers carried the whole text in a response header, which nginx refuses past its 4 or 8 KB buffer. They now carry only flags
- The web app's drawer and bottom sheets slide away when they close, by a tap outside, Escape, Android back or a drawer item, instead of vanishing in one frame, Firefox for Android included. A drawer item closes the drawer before the next page shows, and the current project just closes it. The task page's `⋮` menu fades out the same way
- Touch in the web app: the page no longer scrolls behind an open drawer or sheet, a sideways swipe no longer goes back a page, chips, buttons and segments answer a 48px touch, and a long-press on a row, a separator or a drawer item no longer selects text or opens the link menu
- The web app's Task button steps aside while a category's `+` or `⋮` sits under it, so a tap on a header at the bottom of the screen reaches that category instead of adding to the one at the top
- A web page swap no longer trips the Content-Security-Policy: htmx stopped copying the old page's inline styles, such as the task title's height, onto the new one. `testdata/web/run.sh` now fails on any CSP violation

## [0.12.0] - 2026-10-19

### Added

- `ordo serve`, a Material web app for the phone over the same project files: step a task's status from the list, edit its title, details, priority, tag, estimate and category, attach photos, add tasks, subtasks and separators, long-press to select several and edit them together, drag to reorder or nest, fold categories, filter open or done tasks, and undo from the snackbar. An open page refreshes when the TUI, the CLI or Syncthing changes the file, and a title or details edit made on a stale page is refused instead of overwriting the newer one
- `ordo serve pair` prints a one-time link and QR code that pairs a device, which then stays signed in while it's used at least once a year; `ordo serve passphrase` sets a passphrase to sign in without a link, and `ordo serve devices` and `ordo serve revoke` list and sign out devices
- A NixOS module, `nixosModules.default`, runs `ordo serve` as a hardened service

## [0.11.0] - 2026-10-11

### Added

- `gc` shows this changelog in the TUI
- A "Category Counts" option (`show_category_counts`, off by default) shows done / total on every top-level category that holds tasks, a parent counting its sub-categories
- `ctrl+a` and `ctrl+x` add or take one from the patch of the version in a category's name, on the focused category or a visual range of them, and `gm` and `gM` bump its minor or major. Only the digits change, and a name a sibling already has is refused
- Images on tasks: `p` with an image on the clipboard attaches it to the focused task, and so does dropping image files on the terminal. In the description editor, `ctrl+v` and a drop insert it at the cursor. The image is copied into `projects/attachments/`, named by its content, and the description references it as `![name](attachments/<hash>.png)`
- An image reads `▣ name` in the description, or `▣ name (not synced yet)` before its file arrives, and the title row counts them as `▣` or `▣2`, with descriptions expanded too. `gi` lists each image's path, size and pixel size, and `gy` offers its path
- `gx` opens the URLs in the description as well as the title's, and opens an image in the desktop's viewer
- `ordo attachments prune` lists the images no project references any more and that are over 30 days old, conflict copies counted; `--yes` removes them. Nothing else ever deletes an image
- Text that leaves ordo points an image at its absolute path, so an agent handed it can open the file: `y` on a task, `Y` on a category and `ordo export -f markdown`. A visual `y` or `Y` lists each task's images under its bullet. The project file keeps the relative reference, and `ordo export -f json` too
- `ordo task attach <task> <file>` attaches an image from the command line, and `-` reads it from stdin: `wl-paste -t image/png | ordo task attach <task> -`. `--name` names it
- `ordo task show` lists the task's images with their absolute path, marking a missing one, and `ordo attachments path` prints the directory they live in
- Task commands get `ORDO_TASK_IMAGES`, the absolute paths of the task's images, one per line

### Changed

- Folded categories in a row stack one header per row, with no blank line between them and no `(folded)` row. Folded sub-categories under the same parent stack at their indent
- Category headers no longer show counts unless "Category Counts" is on, versions included, and the `· N in progress` suffix is gone: the `[/]` badge says it
- `M` is now `m` and moves the task, or a visual range, to any category instead of an open version, with `/` to filter the list

### Removed

- Shipping a version: `s`, `ordo category ship|unship`, the ship date on its header, the dimming and auto-folding of shipped versions and the red `! N open`. A file a 0.10.0 build saved with a ship date still opens, and the date is dropped on the next save
- `ordo versions`. `ordo categories` lists the same task counts
- The `next` inbox. A category named `next` is an ordinary category again

### Fixed

- `A` on a version adds an empty category right after it again, like on any other category, instead of proposing the next patch at the top or the end of the project
- Moving onto the row just above the last one of a scrolled project shows it again. A category added or pasted at the end, a folded last category and the second-to-last task were left under `↓ more below`
- Status messages and the visual-mode count stay on screen once the project line scrolls off: they sit on the `↑ more above` row instead
- The view follows the focused row when a cut mark, a priority or a tag makes it wrap onto one more row at the bottom of the screen
- `ctrl+d` and `ctrl+u` move half a screen of rows, so wrapped titles and open descriptions no longer make them skip past a whole screen
- `zb` no longer leaves the row one line below the screen when the view lands one row from the top
- `p` and `ctrl+v` with an image on the clipboard no longer paste its bytes as hundreds of garbage tasks or characters

## [0.10.0] - 2026-10-11

Update ordo on every machine that shares the data directory before nesting anything or shipping a version. A project with a sub-category or subtask is saved as schema 2, one with a shipped version as schema 3, and older builds refuse to open both.

phasionary is now ordo. The binary, the Go module, the `ORDO_*` variables and the directories are renamed, and nothing reads the old ones: move `~/.config/phasionary` to `~/.config/ordo` and `~/.local/share/phasionary` to `~/.local/share/ordo` on every machine.

### Added

- Versions: a `vX.Y.Z` category is a version. `s` ships or reopens it; a shipped version folds and dims, and shows a red `! N open` while tasks are left in it. Open versions show done, total and in-progress counts
- `M` sends the task, or a visual range, to an open version or to the `next` inbox
- `A` on a version proposes the next patch version as the new category's name
- `ordo versions [--json]` lists versions with their progress and ship date, and `ordo category ship|unship` ships or reopens one
- One level of sub-categories and subtasks. `>` nests the row under the one above it and `<` un-nests it; `a`, `A` and `-` add at the cursor's depth
- `--parent` on `category add` and `task add`, and `parent/child` paths wherever the CLI takes a category
- Markdown export and import keep the nesting, and indented bullets in a paste become subtasks
- A multi-line paste asks how it lands: one task per line (`t`), one task with the rest as its description (`d`), every line joined into one title (`o`) or appended to the focused task's description (`a`). Indented lines under a pasted task go into its description
- `x` cuts to the system clipboard, and `p` moves the cut task, keeping its ID and any edit made since the cut
- `ze` expands the focused task in place; a focused description is capped at ten rows
- Eight tag marks, a dot and a diamond in each colour. `t` on an untagged task or a visual range picks a mark the category's open tasks don't use, and `T` recolours every task sharing a mark at once
- Renaming a category to a name its siblings already use keeps the editor open and offers to merge the two
- `task_commands` in the config binds a key to a program that acts on the focused task, with an optional one-line prompt
- `--task <id>` opens the TUI on that task; `task edit --description` sets a description, and the CLI shows descriptions
- A Syncthing conflict copy of a project is named when the project opens
- `docs/file-format.md` documents the project file for other apps
- `ctrl+c` quits from every mode, saving a description being edited
- macOS release binaries for Intel and Apple silicon, and a Homebrew tap. On macOS, `gx` opens links with `open`, `p` reads the clipboard with `pbpaste` and `copy_via: wl-copy` copies with `pbcopy`
- The Nix flake builds for aarch64-linux and aarch64-darwin as well as x86_64-linux
- `--version` reports the module version of a `go install` build, and the pseudo-version and commit of a plain `go build`

### Changed

- phasionary is now ordo: the `ordo` command, the `ordo` and `ordo-bin` AUR packages, `ORDO_*` environment variables, `~/.config/ordo` and `~/.local/share/ordo`
- The Go module is `github.com/ilyasturki/ordo`, so `go install github.com/ilyasturki/ordo/cmd/ordo@latest` works
- Copies go to the clipboard through the terminal's OSC 52 by default. `copy_via: wl-copy` uses `wl-copy` instead
- `ctrl+v` in every line input reads the system clipboard
- `p` skips reading the system clipboard while the terminal has kept focus since ordo's last copy
- A hung `wl-copy` or `wl-paste` is killed with its process group after two seconds
- Tags are coloured marks only; labels are gone
- Category names only need to be unique among siblings. Imports, pastes and the CLI keep them unique, and a JSON import suffixes a clashing name
- The expanded help screen lasts for the session instead of being saved in the config
- Only `<id>.json` files whose ID matches the file name load as projects; other files in `projects/` are skipped

### Removed

- The sync server, the web app, the change journal and the NixOS module, along with `phasionary serve` and `phasionary sync`. Syncthing over the plain JSON files replaces them
- The `help_expanded` config key, which is now ignored

### Fixed

- The cursor stays on its item when the tree is rebuilt or the filter changes
- A wrapped title or category name gets the rows its tag and badges take, so it no longer spills past its row
- Renaming a project keeps unsaved edits
- The project opened after a delete keeps the guard against overwriting changes made on disk
- `p` on an empty clipboard says there is nothing to paste instead of calling the clipboard unreadable
- The stale-project message names `r`, the key that reloads
- `category delete` asks before deleting a category that holds only separators
- `task edit` validates every field it sets, as the TUI does

## [0.9.0] - 2026-09-14

### Added

- A self-hosted sync server with `phasionary sync` commands, an embedded web app with keyboard shortcuts and search, and a pairing QR code
- Sync at launch and at quit once a device is enrolled
- A schema version in each project file
- Multi-line pastes become tasks and separators
- `esc` cancels a pending cut
- A full-screen project picker with metadata columns
- The options dialog marks non-default values with a dot, and `d` resets one

### Changed

- The view scrolls by rendered row, so tall titles can be edited and wrap
- The help dialog shows the shortcuts in two layouts on a shared dialog frame

### Removed

- The Android app and its JSON API

### Fixed

- The clipboard finds the Wayland socket when `WAYLAND_DISPLAY` is unset, and falls back to OSC 52

## [0.8.6] - 2026-08-28

### Added

- A description preview under each task
- Separators can be cut and pasted
- The cursor is saved in the background, so a force quit keeps it

### Changed

- Titles have no length cap; the rendered rows are clamped instead

## [0.8.5] - 2026-07-21

### Added

- `space` in visual mode cycles the status of the whole range
- The cursor is restored and centred per project when it reopens
- Description rows can be selected in visual mode
- The Android client edits tasks, categories, folds and separators

### Changed

- `phasionary serve` requires a token by default and keeps `config.json` owner-only

### Fixed

- IDs are validated at the store boundary and imports are checked
- Control characters are rejected and single-line fields are capped
- `state.json` is written atomically and reloaded before each write

## [0.8.4] - 2026-07-13

### Added

- Paste and `ctrl`+arrow word movement in the description editor
- The mouse wheel scrolls the description editor, one line per notch

### Fixed

- Copying from a description row copies the description body
- Wheel scrolling is throttled

## [0.8.3] - 2026-07-10

### Added

- Critical and trivial priority levels

### Changed

- Saves run in the background and projects load faster

## [0.8.2] - 2026-07-09

### Added

- `/` in the help dialog filters shortcuts by key or label
- Visual selections sweep up separators

### Changed

- `enter` saves a description and `shift+enter` adds a newline

### Fixed

- A new task added on a separator lands below it
- `shift+backspace` acts as backspace in text inputs
- Priority icons and tag colours stay visible on the highlighted row

## [0.8.1] - 2026-07-09

### Added

- Separators: divider rows inside a category
- Coloured task tags with labels, filtering and copy-paste
- Type to filter in the project picker

### Fixed

- `zz` centres the cursor consistently
- `alt+enter` works as `shift+enter` to edit a description

## [0.8.0] - 2026-07-02

### Added

- A JSON API under `/api/v1` and a native Android client
- Release builds ship a signed Android APK

### Removed

- The htmx web UI

## [0.7.2] - 2026-06-30

### Added

- `/` searches titles, with `n` and `N` to jump between matches
- `gy` copies a task's ID, URL or title
- The project picker pages, keeps a scroll margin and shows each project's progress
- Visual mode moves a block across category boundaries

### Fixed

- `pick` and `--project` no longer override a directory's linked project

## [0.7.1] - 2026-06-01

### Added

- A login form for the web UI

### Changed

- `phasionary serve` takes separate host and port options

### Fixed

- `import` saves the projects it creates

## [0.7.0] - 2026-05-29

### Added

- `phasionary serve`, a web UI over the same files, guarded by per-project locks, and a NixOS module for it
- An option to expand descriptions by default
- The mouse wheel scrolls the task list

### Changed

- Item info moved to `gi`, the project picker to `ctrl+p` and the time estimate to `ctrl+t`
- Descriptions render as an italic quote block

## [0.6.5] - 2026-05-27

### Added

- `pick`, `link` and `unlink` tie a project to a directory
- `J` and `K` shift a visual selection
- A release workflow that publishes binaries and the AUR packages

## [0.6.4] - 2026-05-26

### Added

- Undo and redo with `u` and `ctrl+r`
- A shortcut bar at the bottom of the screen
- `shift+space` cycles the status backwards
- In visual mode, `o` and `O` swap the anchor

### Changed

- Moved to Bubble Tea, Bubbles and Lip Gloss v2
- Mouse clicks are no longer handled

## [0.6.3] - 2026-05-26

### Added

- Inline task descriptions with an in-app editor
- `r` reloads the project from disk

### Changed

- `status_display` defaults to icons

## [0.6.2] - 2026-05-26

### Added

- Visual select mode
- A priority colour preference in the options dialog

### Changed

- The status moved to the project line

### Removed

- Task sorting

## [0.6.1] - 2026-05-25

### Added

- Task descriptions, exported to markdown and shown as a badge
- A filter hub for status, priority and category
- `J` and `K` move tasks across categories
- `gx` opens a URL from the focused task
- `zt` and `zb` scroll the cursor to the top or bottom
- A scrollable help dialog

## [0.6.0] - 2026-03-18

### Added

- `{` and `}` jump between categories
- A new directory opens the project picker instead of the global last project

### Fixed

- Selection colours adapt to light terminals

## [0.5.1] - 2026-03-05

### Fixed

- A `state.json` inside the projects directory no longer shows up as a project

## [0.5.0] - 2026-03-04

### Added

- `Y` copies a whole category as markdown
- Categories show an aggregate status badge
- Fold state persists across sessions

### Changed

- New tasks are sorted into place after adding
- The status toggle includes cancelled
- The shortcuts line at the bottom is gone

### Fixed

- `?` no longer opens the help while typing
- The cursor and paste in wrapped text fields

## [0.4.0] - 2026-02-03

### Added

- Fold and unfold categories
- Manual project order in the project picker

### Changed

- Completed and cancelled tasks are dimmed

## [0.3.1] - 2026-02-03

### Changed

- Projects are stored in a `projects/` subdirectory

### Fixed

- Custom data paths get the `projects/` subdirectory too

## [0.3.0] - 2026-02-03

### Added

- Time estimates on categories
- Vim-style cut, copy and paste for tasks

## [0.2.1] - 2026-02-03

### Added

- A project per directory, with a global fallback
- `--version` and `-v`
- Shell completions, installed by the Nix package

## [0.2.0] - 2026-02-03

### Added

- New projects start with sample tasks

### Changed

- A flat CLI with short aliases
- Unfocused selection styles for light and dark themes

## [0.1.1] - 2026-02-03

First tagged release: a TUI and CLI over one JSON file per project, with categories, priorities, statuses, time estimates, a project picker, markdown import and export, and a Nix flake.

[Unreleased]: https://github.com/ilyasturki/ordo/compare/v0.20.0...HEAD
[0.20.0]: https://github.com/ilyasturki/ordo/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/ilyasturki/ordo/compare/v0.18.1...v0.19.0
[0.18.1]: https://github.com/ilyasturki/ordo/compare/v0.18.0...v0.18.1
[0.18.0]: https://github.com/ilyasturki/ordo/compare/v0.17.1...v0.18.0
[0.17.1]: https://github.com/ilyasturki/ordo/compare/v0.17.0...v0.17.1
[0.17.0]: https://github.com/ilyasturki/ordo/compare/v0.16.2...v0.17.0
[0.16.2]: https://github.com/ilyasturki/ordo/compare/v0.16.1...v0.16.2
[0.16.1]: https://github.com/ilyasturki/ordo/compare/v0.16.0...v0.16.1
[0.16.0]: https://github.com/ilyasturki/ordo/compare/v0.15.2...v0.16.0
[0.15.2]: https://github.com/ilyasturki/ordo/compare/v0.15.1...v0.15.2
[0.15.1]: https://github.com/ilyasturki/ordo/compare/v0.15.0...v0.15.1
[0.15.0]: https://github.com/ilyasturki/ordo/compare/v0.14.3...v0.15.0
[0.14.3]: https://github.com/ilyasturki/ordo/compare/v0.14.2...v0.14.3
[0.14.2]: https://github.com/ilyasturki/ordo/compare/v0.14.1...v0.14.2
[0.14.1]: https://github.com/ilyasturki/ordo/compare/v0.14.0...v0.14.1
[0.14.0]: https://github.com/ilyasturki/ordo/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/ilyasturki/ordo/compare/v0.12.1...v0.13.0
[0.12.1]: https://github.com/ilyasturki/ordo/compare/v0.12.0...v0.12.1
[0.12.0]: https://github.com/ilyasturki/ordo/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/ilyasturki/ordo/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/ilyasturki/ordo/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/ilyasturki/ordo/compare/v0.8.6...v0.9.0
[0.8.6]: https://github.com/ilyasturki/ordo/compare/v0.8.5...v0.8.6
[0.8.5]: https://github.com/ilyasturki/ordo/compare/v0.8.4...v0.8.5
[0.8.4]: https://github.com/ilyasturki/ordo/compare/v0.8.3...v0.8.4
[0.8.3]: https://github.com/ilyasturki/ordo/compare/v0.8.2...v0.8.3
[0.8.2]: https://github.com/ilyasturki/ordo/compare/v0.8.1...v0.8.2
[0.8.1]: https://github.com/ilyasturki/ordo/compare/v0.8.0...v0.8.1
[0.8.0]: https://github.com/ilyasturki/ordo/compare/v0.7.2...v0.8.0
[0.7.2]: https://github.com/ilyasturki/ordo/compare/v0.7.1...v0.7.2
[0.7.1]: https://github.com/ilyasturki/ordo/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/ilyasturki/ordo/compare/v0.6.5...v0.7.0
[0.6.5]: https://github.com/ilyasturki/ordo/compare/v0.6.4...v0.6.5
[0.6.4]: https://github.com/ilyasturki/ordo/compare/v0.6.3...v0.6.4
[0.6.3]: https://github.com/ilyasturki/ordo/compare/v0.6.2...v0.6.3
[0.6.2]: https://github.com/ilyasturki/ordo/compare/v0.6.1...v0.6.2
[0.6.1]: https://github.com/ilyasturki/ordo/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/ilyasturki/ordo/compare/v0.5.1...v0.6.0
[0.5.1]: https://github.com/ilyasturki/ordo/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/ilyasturki/ordo/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/ilyasturki/ordo/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/ilyasturki/ordo/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/ilyasturki/ordo/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/ilyasturki/ordo/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/ilyasturki/ordo/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/ilyasturki/ordo/releases/tag/v0.1.1
