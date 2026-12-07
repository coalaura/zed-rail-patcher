//go:build linux || darwin

package gui

/*
#include <stdlib.h>
int rail_open(const char*);
int rail_poll(void);
char *rail_pick(void);
void rail_update(const char*,int,int);
*/
import "C"
import (
	"errors"
	"unsafe"
)

func openWindow(title string) error {
	text := C.CString(title)
	defer C.free(unsafe.Pointer(text))

	if C.rail_open(text) == 0 {
		return errors.New("could not open a graphical desktop session")
	}

	return nil
}

func windowOpen() bool {
	return C.rail_poll() != 0
}

func show(log string, percent int, done bool) {
	text := C.CString(log)
	defer C.free(unsafe.Pointer(text))

	var complete C.int

	if done {
		complete = 1
	}

	C.rail_update(text, C.int(percent), complete)
}

func pickTarget() string {
	value := C.rail_pick()
	if value == nil {
		return ""
	}

	defer C.free(unsafe.Pointer(value))

	return C.GoString(value)
}
