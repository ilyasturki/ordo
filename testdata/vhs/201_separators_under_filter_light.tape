Output "/tmp/ordo-vt/vhs-out/201_separators_under_filter_light.gif"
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
Show

# Todo filter: every row of "done" is completed, yet "done" stays a separator with its count.
Type "f"
Sleep 300ms
Enter
Sleep 200ms
Type " "
Sleep 200ms
Type "q"
Sleep 300ms
Type "gg"
Type "jjj"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/201_separator.png"
Sleep 300ms

# Two separators in a row under the filter, then a label on the second.
Type "_"
Sleep 200ms
Type "_"
Sleep 200ms
Enter
Type "soon"
Enter
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/201_two_separators.png"
Sleep 300ms

# Delete both new separators, then K moves "next" above "done".
Type "d"
Sleep 300ms
Type "k"
Type "d"
Sleep 300ms
Type "K"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/201_moved.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
