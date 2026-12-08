package gui

import (
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

const messageOnlyParent = ^uintptr(2) // HWND_MESSAGE

type WinMSG struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	x       int32
	y       int32
	private uint32
}

func TestWindowIconsDoNotWaitForMessagePump(t *testing.T) {
	// Keep the window's thread out of the message pump, as Gio does while it
	// delivers a Win32ViewEvent to the application goroutine.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	class, err := syscall.UTF16PtrFromString("STATIC")
	if err != nil {
		t.Fatal(err)
	}

	hwnd, _, err := user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class)), 0, 0, 0, 0, 0, 0, messageOnlyParent, 0, 0, 0)
	if hwnd == 0 {
		t.Fatalf("create message-only window: %v", err)
	}

	defer user32.NewProc("DestroyWindow").Call(hwnd)

	icon, _, err := user32.NewProc("LoadIconW").Call(0, 32512) // IDI_APPLICATION
	if icon == 0 {
		t.Fatalf("load shared icon: %v", err)
	}

	done := make(chan struct{})

	go func() {
		setWindowIcons(hwnd, icon)

		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("setting the icons blocked on the window thread")
	}

	// MSG, as defined in winuser.h.
	var msg WinMSG

	peek := user32.NewProc("PeekMessageW")

	for _, size := range []uintptr{0, 1} {
		ok, _, _ := peek.Call(uintptr(unsafe.Pointer(&msg)), hwnd, wmSetIcon, wmSetIcon, 1) // PM_REMOVE
		if ok == 0 || msg.wParam != size || msg.lParam != icon {
			t.Fatalf("missing queued WM_SETICON for size %d", size)
		}
	}
}
