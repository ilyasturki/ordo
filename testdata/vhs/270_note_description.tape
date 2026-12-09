Output "/tmp/ordo-vt/vhs-out/270_note_description.gif"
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

# A note below the first task.
Type "j"
Sleep 200ms
Type "-"
Sleep 300ms
Type "Ask Sam before merging the dashboard"
Enter
Sleep 300ms

# shift+enter opens its description editor, as on a task.
Alt+Enter
Sleep 400ms
Type "The reports page still reads the old totals."
Alt+Enter
Type "Check the export too."
Sleep 200ms
Screenshot "/tmp/ordo-vt/vhs-out/270_note_description_editor.png"
Enter
Sleep 400ms

# Collapsed, the note shows the ¶ mark and the first line, as a task does.
Screenshot "/tmp/ordo-vt/vhs-out/270_note_description_mark.png"

# zd shows the description under the note's text.
Type "zd"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/270_note_description_expanded.png"

# c turns it into a task and back, its description kept.
Type "c"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/270_note_description_task.png"
Type "c"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/270_note_description_note.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
Enter
Sleep 300ms
