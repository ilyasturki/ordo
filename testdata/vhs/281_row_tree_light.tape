Output "/tmp/ordo-vt/vhs-out/281_row_tree_light.gif"
Set Shell "bash"
Set Width 1200
Set Height 900
Set FontSize 16
Set Theme "Builtin Light"
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "./ordo import testdata/migration/meetings.json -q && clear && ./ordo -p Travail"
Enter
Sleep 800ms
Show

# A file with one sub-category per meeting opens with each as a note holding the meeting's rows.
Screenshot "/tmp/ordo-vt/vhs-out/281_migrated.png"
Sleep 300ms

# a adds a task beside the one under the cursor; > takes it one level deeper each time.
Type "/relire"
Enter
Sleep 200ms
Type "a"
Sleep 200ms
Type "Corriger les fautes"
Enter
Sleep 200ms
Type ">"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/281_four_levels.png"
Sleep 300ms

# za on a note that holds rows folds them away.
Type "/point d"
Enter
Sleep 200ms
Type "za"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/281_folded_note.png"
Sleep 300ms
Type "za"
Sleep 200ms

# Under a status filter the notes stay, and a task that shows keeps the rows it sits under.
Type "f"
Sleep 300ms
Enter
Sleep 200ms
Type "jj"
Type " "
Sleep 200ms
Escape
Sleep 200ms
Escape
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/281_filtered.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
