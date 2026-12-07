Output "/tmp/ordo-vt/vhs-out/247_tree_move_light.gif"
Set Shell "bash"
Set Width 1200
Set Height 900
Set FontSize 16
Set Theme "Builtin Light"
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "./ordo import testdata/vhs/tree.json -q && clear && ./ordo -p Roadmap"
Enter
Sleep 800ms
Show

# m offers the notes that hold rows, under their category.
Type "/"
Sleep 200ms
Type "Export as CSV"
Enter
Sleep 200ms
Escape
Sleep 200ms
Type "m"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/247_light_picker.png"
Type "/"
Sleep 200ms
Type "daniel"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/247_light_picker_filtered.png"
Enter
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/247_light_moved.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
Enter
Sleep 300ms
