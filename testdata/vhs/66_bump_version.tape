Output "/tmp/ordo-vt/vhs-out/66_bump_version.gif"
Set Shell "bash"
Set Width 1200
Set Height 900
Set FontSize 16
Env ORDO_DATA_PATH "/tmp/ordo-vt/data"
Env ORDO_CONFIG_PATH "/tmp/ordo-vt/cfg"

Hide
Type "./ordo import testdata/vhs/releases.json -q && clear && ./ordo -p Releases"
Enter
Sleep 800ms
Show

# Fold every category so the versions sit one per row.
Type "zc"
Sleep 300ms
Type "gg}}}"
Sleep 200ms
Screenshot "/tmp/ordo-vt/vhs-out/66_start.png"
Sleep 300ms

# g+ on "v0.9.1 - polish" adds one to the patch and keeps the label.
Type "g+"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/66_patch_up.png"
Sleep 300ms

# gm bumps the minor and zeroes the patch; gM bumps the major.
Type "gm"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/66_minor.png"
Sleep 300ms
Type "k"
Type "gM"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/66_major.png"
Sleep 300ms

# g- on v0.8.5 would take v0.8.4; g+ would take v0.8.6, which exists.
Type "jjjj"
Sleep 200ms
Type "g+"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/66_clash.png"
Sleep 300ms

# Visual mode has no bump: its g jumps to the top. On v0.8.6, g+ moves it on to v0.8.7 and one u takes it back.
Type "k"
Sleep 200ms
Type "g+"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/66_bump_again.png"
Sleep 300ms
Type "u"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/66_undo.png"
Sleep 300ms

# A category without a version stays as it is.
Type "G"
Type "g+"
Sleep 400ms
Screenshot "/tmp/ordo-vt/vhs-out/66_no_version.png"
# Let the final capture land before quitting (see run.sh).
Sleep 500ms

Hide
Type "q"
