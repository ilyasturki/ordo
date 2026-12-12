Output "/tmp/ordo-vt/vhs-out/290_clash_cascade.gif"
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

# Name the first three categories Sprint 1, 2 and 3.
Type "gg"
Sleep 200ms
Type "}"
Sleep 200ms
Enter
Sleep 200ms
Ctrl+U
Type "Sprint 1"
Enter
Sleep 400ms
Type "}"
Sleep 200ms
Enter
Sleep 200ms
Ctrl+U
Type "Sprint 2"
Enter
Sleep 400ms
Type "}"
Sleep 200ms
Enter
Sleep 200ms
Ctrl+U
Type "Sprint 3"
Enter
Sleep 400ms

# Rename Sprint 1 to Sprint 2: the chooser offers to shift the others up or down.
Type "gg"
Sleep 200ms
Type "}"
Sleep 200ms
Enter
Sleep 200ms
Ctrl+U
Type "Sprint 2"
Enter
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/290_chooser.png"
Sleep 200ms

# U shifts the others up: Sprint 3 to 4, Sprint 2 to 3, then Sprint 1 to 2.
Type "U"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/290_shifted.png"
Sleep 200ms

# One u takes every name back.
Type "u"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/290_undone.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
