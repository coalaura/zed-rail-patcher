package gui

/*
#cgo LDFLAGS: -framework Cocoa
#include <stdlib.h>
char *rail_pick(void);
*/
import "C"
import "unsafe"

func pickTarget(_ uintptr) string {
	path := C.rail_pick()
	if path == nil {
		return ""
	}

	defer C.free(unsafe.Pointer(path))

	return C.GoString(path)
}
