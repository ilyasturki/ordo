Output "/tmp/ordo-vt/vhs-out/02_help.gif"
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
Screenshot "/tmp/ordo-vt/vhs-out/02_help.png"
Tab
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/02_help_page2.png"
Shift+Tab
Sleep 500ms
Shift+Tab
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/02_help_last_page.png"
Escape
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/02_help_closed.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms
