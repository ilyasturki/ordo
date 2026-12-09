#!/usr/bin/env bash
# Run VHS tapes against an isolated Ordo data dir.
#
# Usage: ./testdata/vhs/run.sh [tape-name ...]
#   ./testdata/vhs/run.sh                  # run all
#   ./testdata/vhs/run.sh 03_add_task      # run one
#
# Writing tapes: always put a Sleep after the LAST Screenshot, before the
# closing Hide/q. VHS writes a screenshot on the next rendered frame, so a tape
# that quits straight after its final Screenshot can exit before that frame
# exists and silently drop the file — no error, just a missing PNG. Measured on
# 20_center_zz: 2/5 runs captured without the trailing Sleep, 8/8 with it.
set -euo pipefail

root=$(git rev-parse --show-toplevel 2>/dev/null) || {
    echo "run.sh must be invoked from within the ordo git repo" >&2
    exit 1
}
cd "$root"

VT="/tmp/ordo-vt"
DATA="$VT/data"
CFG="$VT/cfg"
OUT="$VT/vhs-out"
# Stands in for the desktop clipboard, which wl-copy and wl-paste can only
# reach with keyboard focus on GNOME. Tapes seed it and read it back.
export ORDO_CLIPBOARD_FILE="$VT/clipboard"

rm -rf "$OUT" && mkdir -p "$OUT"
go build -o "$VT/ordo" ./cmd/ordo
# The tapes run ./ordo and read testdata/ and assets/ from vhs's directory.
for dir in testdata assets; do
    ln -sfn "$root/$dir" "$VT/$dir"
done

mapfile -t TAPES < <(
    if [ "$#" -gt 0 ]; then
        for arg in "$@"; do
            name=$(basename "${arg%.tape}")
            echo "$root/testdata/vhs/${name}.tape"
        done
    else
        find "$root/testdata/vhs" -maxdepth 1 -name '*.tape' | sort
    fi
)

# Re-seed a pristine data dir before every tape so state never bleeds between
# them. Import is cheap, and an unconditional reset can't go stale the way a
# hand-maintained "these tapes mutate" list does.
seed() {
    if ! BIN="$VT/ordo" ./testdata/vhs/seed.sh "$DATA" "$CFG" >/dev/null; then
        echo "seed failed for $DATA; aborting" >&2
        exit 1
    fi
    rm -f "$ORDO_CLIPBOARD_FILE"
}

for tape in "${TAPES[@]}"; do
    echo
    echo "=== $(basename "$tape") ==="
    seed
    (cd "$VT" && vhs "$tape")
done

echo
echo "Screenshots in $OUT (delete after verification):"
find "$OUT" -name '*.png' | sort
