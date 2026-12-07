Output "/tmp/ordo-vt/vhs-out/245_tree_heading_light.gif"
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

# gA adds a note right after the row, at its level; enter then types rows inside it.
Type "/"
Sleep 200ms
Type "Fix the version"
Enter
Sleep 200ms
Escape
Sleep 200ms
Type "gA"
Sleep 300ms
Type "Release checklist"
Enter
Sleep 200ms
Type "Tag the version"
Enter
Sleep 200ms
Type "Write the notes"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/245_light_typing.png"
Enter
Sleep 200ms
Enter
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/245_light_done.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
Enter
Sleep 300ms
