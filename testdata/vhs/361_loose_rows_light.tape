Output "/tmp/ordo-vt/vhs-out/361_loose_rows_light.gif"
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

# a on the project row adds a top-level task: it sits above the first note with no header of its own.
Type "gg"
Sleep 200ms
Type "a"
Type@40ms "Buy milk"
Enter
Sleep 400ms
Type "a"
Type@40ms "Call Sam"
Enter
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/361_loose_card.png"
Sleep 300ms
Type "A"
Type@40ms "Errands"
Enter
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/361_top_note.png"
# Folding a top-level note works like folding a category did.
Type "zc"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/361_folded.png"
Sleep 500ms

Hide
Type "q"
Enter
Sleep 300ms
