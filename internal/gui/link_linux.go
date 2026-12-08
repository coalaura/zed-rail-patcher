package gui

/*
#cgo pkg-config: gtk+-3.0
#include <stdlib.h>
char *rail_pick(void);
*/
import "C"

import (
	"runtime"
	"sync"
	"unsafe"
)

var (
	startPicker  sync.Once
	pickRequests = make(chan chan string)
)

// Gio's X11 and Wayland drivers can run callbacks inline. GTK requires every
// invocation of its native file chooser to use the same OS thread.
func pickTarget(_ uintptr) string {
	startPicker.Do(func() {
		go func() {
			runtime.LockOSThread()

			for reply := range pickRequests {
				value := C.rail_pick()
				path := ""

				if value != nil {
					path = C.GoString(value)
					C.free(unsafe.Pointer(value))
				}

				reply <- path
			}
		}()
	})

	reply := make(chan string)
	pickRequests <- reply

	return <-reply
}
