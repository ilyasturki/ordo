Output "/tmp/ordo-vt/vhs-out/209_category_spacing_light.gif"
Set Shell "bash"
Set Width 1200
Set Height 600
Set FontSize 16
Set Theme "Builtin Light"
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "./ordo import testdata/vhs/folded_shelf.json -q && ./ordo import testdata/vhs/folded_history.json -q && clear && ./ordo -p Shelf"
Enter
Sleep 800ms
# Fold everything, then let search open the categories that hold work.
Type "zc"
Sleep 200ms
Type "/Polish"
Enter
Sleep 200ms
Type "/Rate limit"
Enter
Sleep 200ms
Type "gg"
Sleep 400ms
Show

# Folded top-level notes stack with no blank line between them; an open one has a blank line above it.
Screenshot "/tmp/ordo-vt/vhs-out/209_mixed.png"
Sleep 300ms

Type "/Polish"
Enter
Type "zz"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/209_open.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
