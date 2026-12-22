Output "/tmp/ordo-vt/vhs-out/301_parent_rows_light.gif"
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

# A parent shows ▼ or ▶ and its count after the title, open or folded; a priority mark follows the title and moves no row.
Type "/"
Sleep 200ms
Type "Show the level"
Enter
Sleep 200ms
Escape
Ctrl+A
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/301_open.png"
Sleep 300ms

Type "za"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/301_folded.png"
Sleep 300ms

# L nests the row under the one above, H takes it back out.
Type "L"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/301_nested.png"
Type "H"
Sleep 500ms

Hide
Type "q"
