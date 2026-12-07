Output "/tmp/ordo-vt/vhs-out/220_swap_title.gif"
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

# The cursor on the first task's description, shown under it.
Type "zd"
Sleep 300ms
Type "j"
Sleep 300ms
Screenshot "/tmp/ordo-vt/vhs-out/220_before.png"
Sleep 200ms

# gs: the description's first line becomes the title, the old title heads the rest.
Type "gs"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/220_swapped.png"
Sleep 200ms

# A task with no description: the status line says so.
Type "j"
Sleep 200ms
Type "gs"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/220_refused.png"
Sleep 200ms

# u takes the swap back.
Type "k"
Sleep 200ms
Type "u"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/220_undone.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
