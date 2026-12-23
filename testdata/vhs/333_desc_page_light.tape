Output "/tmp/ordo-vt/vhs-out/333_desc_page_light.gif"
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

# Ctrl+L swaps the dialog for the whole page, and the next editor opens as the page.
Type "/Ship the dashboard"
Enter
Sleep 300ms
Escape
Alt+Enter
Sleep 300ms
Alt+Enter
Sleep 600ms
Ctrl+L
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/333_page.png"
Sleep 300ms

Escape
Sleep 400ms
Alt+Enter
Sleep 300ms
Alt+Enter
Sleep 600ms
Screenshot "/tmp/ordo-vt/vhs-out/333_remembered.png"
Sleep 300ms
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Escape
Type "q"
