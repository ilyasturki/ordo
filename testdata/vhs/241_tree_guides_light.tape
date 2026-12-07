Output "/tmp/ordo-vt/vhs-out/241_tree_guides_light.gif"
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

# Every level four columns in, joined to its parent by faint lines; a note
# holding rows reads bold. The cursor band takes the guides with it.
Type "/"
Sleep 200ms
Type "Pick a variant"
Enter
Sleep 200ms
Escape
Sleep 200ms
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/241_light_open.png"

# za folds a parent: only then does it show its count, after a faint ▶.
Type "/"
Sleep 200ms
Type "Fold the parents"
Enter
Sleep 200ms
Escape
Sleep 200ms
Type "za"
Type "/"
Sleep 200ms
Type "Migrate the sub"
Enter
Sleep 200ms
Escape
Sleep 200ms
Type "za"
Type "/"
Sleep 200ms
Type "Meeting 01/12"
Enter
Sleep 200ms
Escape
Sleep 200ms
Type "za"
Type "/"
Sleep 200ms
Type "Ship the phone"
Enter
Sleep 200ms
Escape
Sleep 200ms
Type "{"
Sleep 200ms
Type "za"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/241_light_folded.png"

# A deep description carries its row's guides.
Type "zd"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/241_light_descriptions.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
Enter
Sleep 300ms
