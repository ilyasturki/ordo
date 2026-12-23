Output "/tmp/ordo-vt/vhs-out/216_board_fit_40.gif"
Set Shell "bash"
Set Width 430
Set Height 482
Set FontSize 16
Set Padding 8
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "./ordo import testdata/vhs/top_separators.json -q && clear && stty size && sleep 2 && ./ordo -p House"
Enter
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/216_board_fit_40_size.png"
Wait+Screen@30s /help/
Sleep 800ms
Show

# Too narrow for the board: the list says so on a line that fits.
Type "ggB"
Sleep 600ms
Screenshot "/tmp/ordo-vt/vhs-out/216_board_fit_40_message.png"
Sleep 500ms

Hide
Type "q"
Enter
Sleep 300ms
