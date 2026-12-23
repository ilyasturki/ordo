Output "/tmp/ordo-vt/vhs-out/213_top_separators_narrow_light.gif"
Set Shell "bash"
Set Width 430
Set Height 482
Set FontSize 16
Set Padding 8
Set Theme "Builtin Light"
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "./ordo import testdata/vhs/top_separators.json -q && clear && ./ordo -p House"
Enter
Wait+Screen@30s /more below/
Sleep 500ms
# Kitchen open, Garden and Garage folded.
Type "gj"
Sleep 300ms
Type "Garden"
Sleep 300ms
Enter
Sleep 300ms
Type "za"
Sleep 300ms
Type "gj"
Sleep 300ms
Type "Garage"
Sleep 300ms
Enter
Sleep 300ms
Type "za"
Sleep 300ms
Type "gg"
Sleep 300ms
Show

Screenshot "/tmp/ordo-vt/vhs-out/213_top_separators_narrow_light_top.png"
Sleep 300ms
Type "G"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/213_top_separators_narrow_light_bottom.png"
Sleep 300ms
Type "gg"
Sleep 300ms
Type "B"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/213_top_separators_narrow_light_board.png"
Sleep 300ms
# A filter on one note: the project line says nothing about it.
Type "B"
Sleep 400ms
Type "gj"
Sleep 300ms
Type "Kitchen"
Sleep 300ms
Enter
Sleep 300ms
Type "gf"
Sleep 300ms
Enter
Sleep 300ms
Space
Sleep 300ms
Escape
Sleep 300ms
Type "f"
Sleep 300ms
Type "gg"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/213_top_separators_narrow_light_filtered.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
