#!/usr/bin/env bash
# Run on a private Xvfb display. Each title is set after the associated Gio frame.
set -euo pipefail

app=$1
pid=
runtime_dir=$(mktemp -d)
cleanup() {
	if [[ -n "$pid" ]]; then
		kill "$pid" 2>/dev/null || true
		wait "$pid" 2>/dev/null || true
	fi
	rmdir "$runtime_dir" 2>/dev/null || true
}
trap cleanup EXIT
export XDG_RUNTIME_DIR="$runtime_dir" LIBGL_ALWAYS_SOFTWARE=1
unset WAYLAND_DISPLAY

start() {
	"$app" --demo "$@" &
	pid=$!
}

click_footer() {
	local stage=$1 side=$2 window geometry width height x
	# Jammy's xdotool searches legacy WM_NAME, which can misdecode the em dash.
	if ! window=$(timeout 25 xdotool search --sync --onlyvisible --limit 1 --name "^Zed Rail .* ${stage}$") || [[ ! "$window" =~ ^[1-9][0-9]*$ ]]; then
		echo "Could not find the visible Zed Rail $stage page" >&2
		xdotool search --onlyvisible --name '.*' getwindowname %@ >&2 || true
		return 1
	fi

	geometry=$(xdotool getwindowgeometry --shell "$window")
	width=$(awk -F= '$1 == "WIDTH" {print $2}' <<<"$geometry")
	height=$(awk -F= '$1 == "HEIGHT" {print $2}' <<<"$geometry")
	if [[ ! "$width" =~ ^[1-9][0-9]*$ || ! "$height" =~ ^[1-9][0-9]*$ ]]; then
		echo "Invalid geometry for the $stage page (window $window): $geometry" >&2
		return 1
	fi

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
click_footer Review left
finish

for mode in install restore; do
	if [[ "$mode" == restore ]]; then
		start --restore
	else
		start
	fi
	click_footer Review right
	click_footer Finished right
	finish
done
