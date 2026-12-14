Output "/tmp/ordo-vt/vhs-out/312_board_wide.gif"
Set Shell "bash"
Set Width 2100
Set Height 800
Set FontSize 16
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "clear && ./ordo -p Default"
Enter
Sleep 800ms
Show

# B turns the list into columns; h/l walk them and L carries the row to the next one.
Type "B"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/312_board.png"
Sleep 300ms
Type "j"
Sleep 200ms
Type "l"
Sleep 300ms
Screenshot "/tmp/ordo-vt/vhs-out/312_next_column.png"
Sleep 300ms
Type "L"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/312_carried.png"
Sleep 500ms
Type "u"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/312_undone.png"
Sleep 500ms

Hide
Type "q"
Enter
Sleep 300ms
