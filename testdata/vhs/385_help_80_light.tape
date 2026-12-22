Output "/tmp/ordo-vt/vhs-out/385_help_80_light.gif"
Set Shell "bash"
Set Width 840
Set Height 482
Set FontSize 16
Set Padding 8
Set Theme "Builtin Light"
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "clear && ./ordo -p Default"
Enter
Sleep 800ms
Show

Type "?"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/385_help_80_light.png"
Type "fold"
Sleep 500ms
Screenshot "/tmp/ordo-vt/vhs-out/385_help_80_light_search.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms
