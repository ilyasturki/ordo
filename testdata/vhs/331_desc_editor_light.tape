Output "/tmp/ordo-vt/vhs-out/331_desc_editor_light.gif"
Set Shell "bash"
Set Width 1200
Set Height 700
Set FontSize 16
Set Theme "Builtin Light"
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type `clear && ./ordo task add "Ship the dashboard" -C Ergonomy --description "$(printf '# Plan\n\nShip **now**, _later_ with \x60go\x60 and [docs](https://ordo.dev)\n- [x] design the screen\n- [ ] build it and wrap the line onto a second row of the dialog\n1. first\n> a quote\n---\n![shot](ordo-image:none)')" -p Default -q && ./ordo task add "Call the harbour office" -C Ergonomy --description "Ask for the winter PDF" -p Default -q`
Enter
Type "clear && ./ordo -p Default"
Enter
Sleep 800ms
Show

# The description editor opens as a calm dialog: the title and keys in its border, markers dimmed, headings, code, links and checkboxes coloured, the list dimmed behind.
Type "/Ship the dashboard"
Enter
Sleep 300ms
Escape
Alt+Enter
Sleep 300ms
Alt+Enter
Sleep 600ms
Screenshot "/tmp/ordo-vt/vhs-out/331_dialog.png"
Sleep 300ms

# Alt+Enter carries a list on, Tab indents, Alt+X ticks the box.
Alt+Enter
Type "- [ ] one more"
Alt+Enter
Type "nested"
Tab
Alt+X
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/331_typed.png"
Sleep 300ms

# Ctrl+O waits for a letter: b bold, i italic, c code, k link, 1-3 heading, - list.
Ctrl+O
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/331_menu.png"
Sleep 300ms
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Escape
Type "q"
