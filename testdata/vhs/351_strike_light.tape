Output "/tmp/ordo-vt/vhs-out/351_strike_light.gif"
Set Shell "bash"
Set Width 1200
Set Height 700
Set FontSize 16
Set Theme "Builtin Light"
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type `clear && ./ordo task add "Plan the trip" -C Ergonomy --description "$(printf 'Book the ~~night train~~ **~~and~~** the flight\n- [x] ~~passports~~ renewed\nA single ~ stays text')" -p Default -q`
Enter
Type "clear && ./ordo -p Default"
Enter
Sleep 800ms
Show

# The rendered description draws ~~struck~~ words crossed out with their markers gone.
Type "/Plan the trip"
Enter
Sleep 300ms
Escape
Type "ze"
Sleep 600ms
Screenshot "/tmp/ordo-vt/vhs-out/351_rendered.png"
Sleep 300ms

# The editor keeps the markers, dimmed, and crosses the words out.
Alt+Enter
Sleep 300ms
Alt+Enter
Sleep 600ms
Screenshot "/tmp/ordo-vt/vhs-out/351_editor.png"
Sleep 500ms

Hide
Escape
Type "q"
