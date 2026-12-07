Output "/tmp/ordo-vt/vhs-out/221_cut_across_projects.gif"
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

# x cuts the first task, with its description.
Type "j"
Sleep 200ms
Type "x"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/221_cut.png"
Sleep 200ms

# A second project, with a category to land in.
Ctrl+P
Sleep 400ms
Type "k"
Sleep 200ms
Enter
Sleep 200ms
Type "Trip"
Enter
Sleep 600ms
Type "A"
Sleep 200ms
Type "Packing"
Enter
Sleep 400ms

# p moves the cut rows here: they leave Default's file.
Type "p"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/221_pasted.png"
Sleep 200ms

# u puts them back in Default.
Type "u"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/221_undone.png"
Sleep 200ms

# Default holds the task again.
Ctrl+P
Sleep 400ms
Type "/Default"
Sleep 200ms
Enter
Sleep 600ms
Screenshot "/tmp/ordo-vt/vhs-out/221_back_in_default.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
