Output "/tmp/ordo-vt/vhs-out/311_board_light.gif"
Set Shell "bash"
Set Width 1200
Set Height 700
Set FontSize 16
Set Theme "Builtin Light"
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "clear && ./ordo -p Default"
Enter
Sleep 800ms
Show

# B turns the list into columns; ←/→ walk them and ⇧→ carries the row to the next one.
Type "B"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/311_board_light.png"
Sleep 300ms
Type "j"
Sleep 200ms
Right
Sleep 300ms
Screenshot "/tmp/ordo-vt/vhs-out/311_next_column.png"
Sleep 300ms
Set TypingSpeed 0ms
Ctrl+[
Type "[1;2C"
Set TypingSpeed 50ms
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/311_carried.png"
Sleep 500ms
Type "u"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/311_undone.png"
Sleep 500ms

Hide
Type "q"
Enter
Sleep 300ms
