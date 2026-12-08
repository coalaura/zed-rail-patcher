//go:build darwin || linux

package gui

import "gioui.org/app"

func nativeView(app.ViewEvent) uintptr {
	return 0
}
