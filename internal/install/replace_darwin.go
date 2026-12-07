package install

/*
#include <stdio.h>
#include <stdlib.h>
static int swap_app(const char *a, const char *b) { return renamex_np(a,b,RENAME_SWAP); }
*/
import "C"
import (
	"errors"
	"fmt"
	"os/exec"
	"unsafe"
)

func replace(from, to string) error {
	source := C.CString(from)
	destination := C.CString(to)
	defer C.free(unsafe.Pointer(source))
	defer C.free(unsafe.Pointer(destination))

	result, err := C.swap_app(source, destination)
	if result != 0 {
		return err
	}

	return nil
}

func checkClosed(path string) error {
	output, err := exec.Command("/usr/sbin/lsof", "-t", path).Output()

	var exit *exec.ExitError

	if errors.As(err, &exit) && exit.ExitCode() == 1 && len(output) == 0 {
		return nil
	}

	if err != nil {
		return err
	}

	return fmt.Errorf("quit Zed before patching %s", path)
}
