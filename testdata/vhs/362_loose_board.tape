Output "/tmp/ordo-vt/vhs-out/362_loose_board.gif"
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

Type "gg"
Sleep 200ms
Type "a"
Type@40ms "Buy milk"
Enter
Sleep 400ms
Type "a"
Type@40ms "Call Sam"
Enter
Sleep 400ms
# B draws the loose rows as an untitled column beside the titled ones; L carries a row under the next column's row.
Type "B"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/362_untitled_column.png"
Sleep 300ms
Type "L"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/362_carried_under.png"
Sleep 300ms
Type "H"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/362_carried_back.png"
Sleep 500ms

Hide
Type "q"
Enter
Sleep 300ms
