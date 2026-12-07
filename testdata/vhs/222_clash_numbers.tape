Output "/tmp/ordo-vt/vhs-out/222_clash_numbers.gif"
Set Shell "bash"
Set Width 1200
Set Height 700
Set FontSize 16
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "clear && ./ordo -p Default"
Enter
Sleep 800ms
Show

# Name the first category "Sprint 3".
Type "gg"
Sleep 200ms
Type "}"
Sleep 200ms
Enter
Sleep 200ms
Ctrl+U
Type "Sprint 3"
Enter
Sleep 400ms

# The next one takes the same name: the chooser steps the number up and down.
Type "}"
Sleep 200ms
Enter
Sleep 200ms
Ctrl+U
Type "Sprint 3"
Enter
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/222_chooser.png"
Sleep 200ms

# u takes the next free number up.
Type "u"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/222_up.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
