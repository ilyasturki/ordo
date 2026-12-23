Output "/tmp/ordo-vt/vhs-out/215_board_fit_light.gif"
Set Shell "bash"
Set Width 840
Set Height 482
Set FontSize 16
Set Padding 8
Set Theme "Builtin Light"
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "./ordo import testdata/vhs/top_separators.json -q && clear && stty size && sleep 2 && ./ordo -p House"
Enter
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/215_board_fit_light_size.png"
Wait+Screen@30s /help/
Sleep 800ms
Show

# A filter, then the board: no separator takes a column, and the title line holds both the tag and the width message.
Type "f"
Sleep 300ms
Enter
Sleep 300ms
Space
Sleep 300ms
Escape
Sleep 300ms
Escape
Sleep 300ms
Type "ggB"
Sleep 600ms
Screenshot "/tmp/ordo-vt/vhs-out/215_board_fit_light_board.png"
Sleep 500ms

Hide
Type "q"
Enter
Sleep 300ms
