#!/usr/bin/env bash
# Run on a private Xvfb display. Each title is set after the associated Gio frame.
set -euo pipefail

app=$1
pid=
trap 'if [[ -n "$pid" ]]; then kill "$pid" 2>/dev/null || true; fi' EXIT
export LIBGL_ALWAYS_SOFTWARE=1
unset WAYLAND_DISPLAY

window_at() {
	timeout 25 xdotool search --sync --onlyvisible --name "^Zed Rail — $1$" | head -1
}

start() {
	"$app" --demo "$@" &
	pid=$!
}

click_footer() {
	local window=$1 side=$2 width height x
	read -r width height < <(xdotool getwindowgeometry --shell "$window" | awk -F= '/^WIDTH=/{w=$2} /^HEIGHT=/{h=$2} END{print w,h}')
	x=62

	if [[ "$side" == right ]]; then
		x=$((width-74))
	fi

	xdotool mousemove --window "$window" "$x" "$((height-32))" click 1
}

finish() {
	for _ in {1..150}; do
		if ! kill -0 "$pid" 2>/dev/null; then
			wait "$pid"
			pid=

			return
		fi

		sleep 0.1
	done

	echo "Wizard did not close" >&2
	return 1
}

start
click_footer "$(window_at Review)" left
finish

for mode in install restore; do
	if [[ "$mode" == restore ]]; then
		start --restore
	else
		start
	fi

	click_footer "$(window_at Review)" right
	click_footer "$(window_at Finished)" right
	finish
done
