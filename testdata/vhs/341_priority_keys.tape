Output "/tmp/ordo-vt/vhs-out/341_priority_keys.gif"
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

# l (or ctrl+a) raises the priority of the row, h (or ctrl+x) lowers it; on a visual range every task moves one step.
Type "j"
Sleep 200ms
Type "l"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/341_raised.png"
Sleep 300ms
Type "h"
Sleep 200ms
Ctrl+X
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/341_lowered.png"
Sleep 300ms
Type "vjj"
Sleep 200ms
Type "l"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/341_range_raised.png"
Sleep 300ms
Escape
Sleep 200ms
Type "u"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/341_range_undone.png"
Sleep 300ms
Sleep 500ms

Hide
Type "q"
