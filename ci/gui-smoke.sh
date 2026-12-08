#!/usr/bin/env bash
# Exercise both confirmation paths on a private Xvfb display.
set -euo pipefail

app=$1
pid=
trap 'if [[ -n "$pid" ]]; then kill "$pid" 2>/dev/null || true; fi' EXIT

window_id() {
	timeout 15 xdotool search --sync --onlyvisible --name "$1" | head -1
}

start() {
	"$app" --demo "$@" &
	pid=$!
}

finish() {
	for _ in {1..100}; do
		if ! kill -0 "$pid" 2>/dev/null; then
			wait "$pid"
			pid=
			return
		fi

		sleep 0.1
	done

	echo "Installer did not exit" >&2
	return 1
}

start
review=$(window_id '^Install activity bar\?$')
xdotool windowfocus --sync "$review" key Return # Cancel is the default.
finish

start --restore
review=$(window_id '^Restore original editor\?$')
xdotool windowfocus --sync "$review" key alt+r

for _ in {1..100}; do
	if ! xdotool search --onlyvisible --name '^Restore original editor\?$' >/dev/null; then
		break
	fi

	sleep 0.1
done

if xdotool search --onlyvisible --name '^Restore original editor\?$' >/dev/null; then
	echo "Restore confirmation did not dismiss" >&2
	exit 1
fi

main=$(window_id '^Zed activity bar$')

# The Close button becomes available only after the operation finishes.
for _ in {1..50}; do
	kill -0 "$pid" 2>/dev/null || break
	xdotool windowfocus "$main" key alt+c 2>/dev/null || true
	sleep 0.1
done

finish
