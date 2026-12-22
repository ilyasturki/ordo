Output "/tmp/ordo-vt/vhs-out/373_compact_wide_light.gif"
Set Shell "bash"
Set Width 1350
Set Height 895
Set FontSize 16
Set Theme "Builtin Light"
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "./ordo import testdata/vhs/compact.json -q && clear && ./ordo -p 'TEST ordo'"
Enter
Sleep 900ms
# The five shipped versions fold, leaving the cursor on the first task.
Type "G"
Type "za"
Type "k"
Type "za"
Type "k"
Type "za"
Type "k"
Type "za"
Type "k"
Type "za"
Sleep 200ms
Type "gg"
Type "j"
Type "j"
Sleep 500ms
Show

# Every row kind from column 0: the reversed cursor row, the marks after the titles, the header rules.
Screenshot "/tmp/ordo-vt/vhs-out/373_compact_wide_light_top.png"
Sleep 300ms
Type "G"
Sleep 400ms
# The folded versions stack at the end.
Screenshot "/tmp/ordo-vt/vhs-out/373_compact_wide_light_end.png"
Sleep 500ms

Hide
Type "q"
Enter
Sleep 300ms
