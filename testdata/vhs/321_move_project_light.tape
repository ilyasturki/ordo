Output "/tmp/ordo-vt/vhs-out/321_move_project_light.gif"
Set Shell "bash"
Set Width 1200
Set Height 700
Set FontSize 16
Set Theme "Builtin Light"
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"
Env ORDO_CLIPBOARD_FILE "/tmp/ordo-vt/clipboard"

Hide
Type "clear && for n in Ferry Garden; do ./ordo project add $n -q >/dev/null 2>&1; done && ./ordo project pin Garden -q && ./ordo category add Trips -p Garden -q && ./ordo category add Later -p Garden -q && ./ordo task add Ticket -p Garden -C Trips -q && ./ordo -p Default"
Enter
Sleep 2000ms
Show

# M on a row asks for a project, then for a category or note of it.
Type "M"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/321_move_projects.png"
Sleep 500ms
Enter
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/321_move_categories.png"
Sleep 500ms
Enter
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/321_moved.png"
Sleep 500ms

# u brings the row back.
Type "u"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/321_undone.png"
Sleep 500ms

# In the picker, p pins the project under the cursor to the top.
Ctrl+P
Sleep 300ms
Type "G"
Type "p"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/321_pinned.png"
Sleep 500ms

Escape
Sleep 300ms
Hide
Type "q"
Sleep 300ms
