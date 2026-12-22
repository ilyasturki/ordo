Output "/tmp/ordo-vt/vhs-out/400_help_footer_tabs.gif"
Set Shell "bash"
Set Width 1400
Set Height 900
Set FontSize 16
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "./ordo import testdata/vhs/fix_minor.json -q && stty cols 80 rows 24 && clear && ./ordo -p Minor"
Enter
Sleep 900ms
Show

Type "?"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/400_help_80.png"
Type "zzz"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/400_help_80_none.png"
Escape
Escape
Hide
Type "q"
Sleep 300ms
Type "stty cols 40 rows 24 && clear && ./ordo -p Minor"
Enter
Sleep 900ms
Show
Type "?"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/400_help_40.png"
Type "move"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/400_help_40_search.png"
Escape
Escape
Hide
Type "q"
Sleep 300ms
Type "stty cols 70 rows 15 && clear && ./ordo -p Minor"
Enter
Sleep 900ms
Show
Type "?"
Type "/a"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/400_help_70_search.png"
Escape
Escape
Hide
Type "q"
Sleep 300ms
Type "stty cols 46 rows 20 && clear && ./ordo -p Minor"
Enter
Sleep 900ms
Show
Type "?"
Type "/a"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/400_help_46_search.png"
Escape
Escape
Hide
Type "q"
Sleep 300ms
Type "stty cols 120 rows 40 && clear && ./ordo -p Minor"
Enter
Sleep 900ms
Show
Type "?"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/400_help_120.png"
Escape

# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
