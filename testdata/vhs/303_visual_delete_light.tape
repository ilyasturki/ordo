Output "/tmp/ordo-vt/vhs-out/303_visual_delete_light.gif"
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

# While Delete asks, the picked rows and the rows under them stay highlighted, and the dialog sits clear of them.
Type "/"
Sleep 200ms
Type "Show the level"
Enter
Sleep 200ms
Escape
Type "vjj"
Sleep 200ms
Type "d"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/303_asks.png"
Sleep 500ms

Hide
Type "q"
