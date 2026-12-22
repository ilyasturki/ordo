Output "/tmp/ordo-vt/vhs-out/402_nested_edit.gif"
Set Shell "bash"
Set Width 1400
Set Height 900
Set FontSize 16
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "./ordo import testdata/vhs/fix_minor.json -q && stty cols 40 rows 24 && clear && ./ordo -p Minor"
Enter
Sleep 900ms
Show

Type "jj"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/402_nested_row.png"
Enter
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/402_nested_edit.png"
Escape
Type "a"
Type "A new child row that is long enough to wrap onto a second line"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/402_nested_add.png"
Escape

# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
