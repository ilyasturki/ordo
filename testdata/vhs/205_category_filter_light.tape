Output "/tmp/ordo-vt/vhs-out/205_category_filter_light.gif"
Set Shell "bash"
Set Width 1200
Set Height 700
Set FontSize 16
Set Theme "Builtin Light"
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "./ordo import testdata/vhs/hidden_section.json -q && clear && ./ordo -p Errands"
Enter
Sleep 800ms
Show

# gf on a row of Inbox opens a filter for Inbox alone.
Type "gg"
Type "jj"
Type "gf"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/205_scoped.png"
Sleep 300ms

# Todo only, in Inbox: Garden keeps its done task, Inbox's header reads [filtered].
Enter
Sleep 200ms
Type " "
Sleep 200ms
Escape
Sleep 200ms
Escape
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/205_hub.png"
Sleep 300ms
Escape
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/205_filtered.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
