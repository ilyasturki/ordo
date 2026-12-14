Output "/tmp/ordo-vt/vhs-out/340_board_keys.gif"
Set Shell "bash"
Set Width 1200
Set Height 700
Set FontSize 16
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "clear && ./ordo -p Default"
Enter
Sleep 800ms
Show

# On the board h/l change column, H/L carry the row; the arrows still work.
Type "B"
Sleep 500ms
Type "j"
Sleep 200ms
Type "l"
Sleep 300ms
Screenshot "/tmp/ordo-vt/vhs-out/340_next_column.png"
Sleep 300ms
Type "H"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/340_carried_back.png"
Sleep 300ms
Type "u"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/340_undone.png"
Sleep 300ms
Sleep 500ms

Hide
Type "q"
