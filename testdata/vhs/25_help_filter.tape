Output "/tmp/ordo-vt/vhs-out/25_help_filter.gif"
Set Shell "bash"
Set Width 840
Set Height 482
Set FontSize 16
Set Padding 8
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "clear && ./ordo -p Default"
Enter
Sleep 800ms
Show

Type "?"
Sleep 500ms
Type "copy"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/25_help_search.png"
Down
Sleep 500ms
Down
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/25_help_search_next_page.png"
Escape
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/25_help_search_cleared.png"
Type "zzzz"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/25_help_search_no_match.png"
Escape
Sleep 500ms
Type "options"
Sleep 500ms
Enter
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/25_help_search_enter_runs.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms
