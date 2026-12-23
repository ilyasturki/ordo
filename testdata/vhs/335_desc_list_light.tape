Output "/tmp/ordo-vt/vhs-out/335_desc_list_light.gif"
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

# A collapsed row carries a progress chip; zd renders the markdown without its markers.
Sleep 300ms
Screenshot "/tmp/ordo-vt/vhs-out/335_collapsed.png"
Sleep 300ms

Type "zd"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/335_expanded.png"
Sleep 300ms
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
