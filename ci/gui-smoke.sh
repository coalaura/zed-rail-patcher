#!/usr/bin/env bash
# Run inside a private Xvfb display on the Linux test runner.
set -eu
"$1" --demo &
pid=$!
trap 'kill "$pid" 2>/dev/null || true' EXIT
window=$(timeout 15 xdotool search --sync --onlyvisible --name '^Zed activity bar$' | head -1)
height=$(xdotool getwindowgeometry --shell "$window" | sed -n 's/^HEIGHT=//p')
for _ in $(seq 1 35); do
    if ! kill -0 "$pid" 2>/dev/null; then
        wait "$pid"
        exit 0
    fi
    # The Close button spans the bottom of the GTK dialog and unlocks on completion.
    xdotool mousemove --window "$window" 70 "$((height - 30))" click 1 || true
    sleep 0.25
done
echo 'The demo window did not complete and close.' >&2
exit 1
