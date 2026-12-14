Output "/tmp/ordo-vt/vhs-out/342_fold_marker.gif"
Set Shell "bash"
Set Width 1200
Set Height 900
Set FontSize 16
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "./ordo import testdata/vhs/tree.json -q && clear && ./ordo -p Roadmap"
Enter
Sleep 800ms
Show

# A parent task shows its fold glyph left of the checkbox and its count at the end; a nested one draws it over the end of its branch.
Type "/"
Sleep 200ms
Type "Fold the parents"
Enter
Sleep 200ms
Escape
Sleep 300ms
Screenshot "/tmp/ordo-vt/vhs-out/342_open.png"
Sleep 300ms
Type "za"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/342_folded.png"
Sleep 300ms
Type "gg"
Type "jjj"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/342_top_parent.png"
Sleep 300ms
Sleep 500ms

Hide
Type "q"
