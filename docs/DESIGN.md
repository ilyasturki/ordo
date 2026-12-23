# The app's look

The Android app's settled look decisions, one line each. Later work starts from them; changing one is a decision of its own.

- **Colour**: Material 3 dynamic colour, light and dark following the system, no toggle; red and teal (`marks.up`, `marks.down`) only for priority, the tag colours only for tags.
- **Type**: Google Sans Flex for every role.
- **Motion**: the platform's defaults (`MotionScheme.standard()`); only what follows the finger (the pager, a drag) and list changes (`animateItem`) move otherwise.
- **Chips**: one outlined chip for a task's values (`MarkChip`): 1dp `outline` border, no fill, the priority tint kept; 24dp and read only in the list, 32dp where a tap opens its picker (add sheet, task page); the add bar keeps a set value compact (the arrow, the dot) to stay on one line. An unset value is its bare icon, except the task page's "Colour".
- **Dragging**: a top-level row never drops into a note: once it moves up or down, each note shows its title alone until the release.
- **Separators**: 3dp terminal-style bars in `onSurface`, with the label in bold; at the top level, a clear space above (24dp) and below (16dp).
- **Drawer**: as wide as the longest project row of any workspace, between 240 and 300dp and 56dp short of the screen at most; it never changes while shown.
- **Top level**: rows with no note above them take no title in the list; where a name is needed (add sheet, task page, move, overview, filter) it is "Top level". A run of them after a note stands 40dp from it and from what follows.
- **Text edge**: 16dp for every screen's text and chips; a row with a status or leading icon puts its text at 52dp, in the list and on the task page alike.
- **Top bar**: the focused category's name as Home's title, the project tabs on their own line; no divider, the bar takes `surfaceContainer` once the page in sight scrolls under it.
- **Hidden gestures**: each has a visible way too; the project's actions sit behind Home's ⋮ (with Settings), and a tap on the open tab or a long press stays a shortcut. A held `+` opens the kinds it adds (task, note, separator, top-level note, project), the user's pick knowing it is hidden: New top-level note stays in ⋮ and New project on the tab row.
- **Snackbar**: on the bottom edge, through `OrdoApp`'s single collector, 4 seconds; the `+` (or "Mark done") rises above it while it shows.
- **Add sheet**: one row under the title, at 360dp whatever is set: the place ("Top level" or a top-level note), icons for the unset fields, chips for the set ones, then Save; it stays open after Save. A menu opened over the keyboard, here or on the task page, leaves it up, and a tap outside only closes the menu.
- **Keyboard sheets**: the add sheet and the name sheets sit in the page's own window, placed by the keyboard alone, so they rise and leave on its frames as one motion. Back, a swipe down or a tap outside saves what was typed, with an Undo; an empty new row adds nothing, and a save the app refuses keeps the sheet up until the next dismissal.
- **Title fields**: every one wraps and grows to five lines, then scrolls (the task page's own title isn't capped); Enter or Done saves, and a title holds no line break.
- **Sheet actions**: 56dp list items (`SheetAction`), icon and label, red for a destructive one.
- **Empty screens**: one centred line in `onSurfaceVariant` (`EmptyState`), with a tonal button when there is a way out the screen doesn't already offer, and a text button under it for a second one.
