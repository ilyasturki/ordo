Output "/tmp/ordo-vt/vhs-out/401_dialog_slivers.gif"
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

Type "f"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/401_filter_40.png"
Escape
Hide
Type "q"
Sleep 300ms
Type "stty cols 80 rows 24 && clear && ./ordo -p Minor"
Enter
Sleep 900ms
Show
Type "jj"
Type "gf"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/401_gf_80.png"
Escape
Type "f"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/401_filter_80.png"
Escape

# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
