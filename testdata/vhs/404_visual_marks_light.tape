Output "/tmp/ordo-vt/vhs-out/404_visual_marks_light.gif"
Set Shell "bash"
Set Width 1400
Set Height 900
Set FontSize 16
Set Theme "Builtin Light"
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "./ordo import testdata/vhs/fix_minor.json -q && stty cols 80 rows 24 && clear && ./ordo -p Minor"
Enter
Sleep 900ms
Show

Type "jj"
Type "v"
Type "jjj"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/404_visual_marks_light.png"
Escape

# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
