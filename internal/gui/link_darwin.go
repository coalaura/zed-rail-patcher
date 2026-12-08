package gui

/*
#cgo LDFLAGS: -framework Cocoa
*/
import "C"

import "runtime"

// AppKit must be initialized and polled on the process's original main thread.
func init() {
	runtime.LockOSThread()
}
