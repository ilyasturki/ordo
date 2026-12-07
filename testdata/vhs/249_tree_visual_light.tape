Output "/tmp/ordo-vt/vhs-out/249_tree_visual_light.gif"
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

# A visual range carries each row's subtree; J moves it whole, u takes it back.
Type "/"
Sleep 200ms
Type "Show the level"
Enter
Sleep 200ms
Escape
Sleep 200ms
Type "v"
Sleep 200ms
Type "j"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/249_light_range.png"
Type "J"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/249_light_moved.png"
Escape
Sleep 200ms
Type "u"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/249_light_undone.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
Enter
Sleep 300ms
