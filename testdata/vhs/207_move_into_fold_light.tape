Output "/tmp/ordo-vt/vhs-out/207_move_into_fold_light.gif"
Set Shell "bash"
Set Width 1200
Set Height 600
Set FontSize 16
Set Theme "Builtin Light"
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "./ordo import testdata/vhs/hidden_section.json -q && clear && ./ordo -p Errands"
Enter
Sleep 800ms
# Fold Garden, then put the cursor on the last task of Inbox.
Type "/Order"
Enter
Type "za"
Sleep 200ms
Type "/Return"
Enter
Sleep 400ms
Show

Screenshot "/tmp/ordo-vt/vhs-out/207_folded.png"
Sleep 300ms

# J opens Garden and moves the task in.
Type "J"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/207_in.png"
Sleep 300ms

# K right after takes it back out and folds Garden again.
Type "K"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/207_back.png"
Sleep 300ms

# J, then another key: Garden stays open.
Type "J"
Sleep 200ms
Type "j"
Sleep 200ms
Type "k"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/207_kept.png"
Sleep 300ms

# One undo takes back the move and the unfold.
Type "u"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/207_undone.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
