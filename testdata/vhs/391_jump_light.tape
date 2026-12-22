Output "/tmp/ordo-vt/vhs-out/391_jump_light.gif"
Set Shell "bash"
Set Width 900
Set Height 600
Set FontSize 16
Set Theme "Builtin Light"
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "./ordo import testdata/vhs/tree.json -q && clear && ./ordo -p Roadmap"
Enter
Sleep 800ms
Show

# gj lists the top-level notes; typing filters, enter lands at the top of the screen.
Type "j"
Sleep 200ms
Type "gj"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/391_jump_light_dialog.png"
Sleep 300ms
Down
Enter
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/391_jump_light_there.png"
Sleep 500ms

Hide
Type "q"
