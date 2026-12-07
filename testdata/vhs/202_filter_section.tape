Output "/tmp/ordo-vt/vhs-out/202_filter_section.gif"
Set Shell "bash"
Set Width 1200
Set Height 700
Set FontSize 16
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "./ordo import testdata/vhs/hidden_section.json -q && clear && ./ordo -p Errands"
Enter
Sleep 800ms
Show

# The filter's Section row lists every separator by label, with its category.
Type "f"
Sleep 300ms
Type "jjj"
Enter
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/202_list.png"
Sleep 300ms

# Only "next": the rows above it hide, every separator still shows.
Type "j"
Type " "
Sleep 200ms
Type "q"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/202_only_next.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
