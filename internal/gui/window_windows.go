package gui

import (
	"errors"
	"strings"
	"syscall"
	"unsafe"
)

type point struct{ X, Y int32 }

type message struct {
	Window  uintptr
	Msg     uint32
	W, L    uintptr
	Time    uint32
	Point   point
	Private uint32
}

type windowClass struct {
	Style                              uint32
	Callback                           uintptr
	ClassExtra, WindowExtra            int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Name                         *uint16
}

type commonControls struct {
	Size  uint32
	Flags uint32
}

type openFileName struct {
	Size                         uint32
	Owner, Instance              uintptr
	Filter, CustomFilter         *uint16
	MaxCustomFilter, FilterIndex uint32
	File                         *uint16
	MaxFile                      uint32
	FileTitle                    *uint16
	MaxFileTitle                 uint32
	InitialDir, Title            *uint16
	Flags                        uint32
	FileOffset, ExtensionOffset  uint16
	DefExt                       *uint16
	CustomData, Hook             uintptr
	TemplateName                 *uint16
	Reserved                     uintptr
	Reserved2, FlagsEx           uint32
}

var (
	user     = syscall.NewLazyDLL("user32.dll")
	kernel   = syscall.NewLazyDLL("kernel32.dll")
	controls = syscall.NewLazyDLL("comctl32.dll")
	hwnd     uintptr
	edit     uintptr
	bar      uintptr
	button   uintptr
	alive    bool
	complete bool
)

func callback(window uintptr, message uint32, wparam, lparam uintptr) uintptr {
	switch message {
	case 0x10:
		if complete {
			proc("DestroyWindow", window)
		}

		return 0
	case 0x111:
		if wparam&0xffff == 100 && complete {
			proc("DestroyWindow", window)
		}

		return 0
	case 2:
		alive = false

		return 0
	}

	return proc("DefWindowProcW", window, uintptr(message), wparam, lparam)
}

func openWindow(title string) error {
	instance, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)

	controlInfo := commonControls{Size: 8, Flags: 0x20}
	controls.NewProc("InitCommonControlsEx").Call(uintptr(unsafe.Pointer(&controlInfo)))

	class := windowClass{
		Instance:   instance,
		Callback:   syscall.NewCallback(callback),
		Name:       ptr("ZedRailPatcherWindow"),
		Cursor:     proc("LoadCursorW", 0, 32512),
		Background: 16,
	}

	if proc("RegisterClassW", uintptr(unsafe.Pointer(&class))) == 0 {
		return errors.New("could not register window")
	}

	hwnd = proc("CreateWindowExW", 0, address(class.Name), address(ptr(title)), 0x00ca0000, 0x80000000, 0x80000000, 580, 330, 0, 0, instance, 0)
	if hwnd == 0 {
		return errors.New("could not create patcher window")
	}

	child := func(class, label string, style, left, top, width, height, id uintptr) uintptr {
		return proc("CreateWindowExW", 0, address(ptr(class)), address(ptr(label)), 0x50000000|style, left, top, width, height, hwnd, id, instance, 0)
	}

	bar = child("msctls_progress32", "", 0, 16, 14, 536, 20, 0)
	edit = child("EDIT", "", 0x00200844, 16, 46, 536, 181, 0)
	button = child("BUTTON", "Close", 0, 453, 245, 100, 30, 100)

	if bar == 0 || edit == 0 || button == 0 {
		return errors.New("could not create patcher controls")
	}

	font, _, _ := syscall.NewLazyDLL("gdi32.dll").NewProc("GetStockObject").Call(17)

	proc("SendMessageW", edit, 0x30, font, 1)
	proc("SendMessageW", button, 0x30, font, 1)
	proc("EnableWindow", button, 0)

	alive = true

	proc("ShowWindow", hwnd, 5)
	proc("UpdateWindow", hwnd)

	return nil
}

func windowOpen() bool {
	var event message

	for proc("PeekMessageW", uintptr(unsafe.Pointer(&event)), 0, 0, 0, 1) != 0 {
		proc("TranslateMessage", uintptr(unsafe.Pointer(&event)))
		proc("DispatchMessageW", uintptr(unsafe.Pointer(&event)))
	}

	return alive
}

func show(log string, percent int, done bool) {
	proc("SetWindowTextW", edit, address(ptr(strings.ReplaceAll(log, "\n", "\r\n"))))
	proc("SendMessageW", bar, 0x402, uintptr(percent), 0)

	complete = done

	if done {
		proc("EnableWindow", button, 1)
	}
}

func pickTarget() string {
	file := make([]uint16, 32768)

	dialog := openFileName{Owner: hwnd, File: &file[0], MaxFile: uint32(len(file)), Title: ptr("Select the installed Zed.exe"), Flags: 0x1808}
	dialog.Size = uint32(unsafe.Sizeof(dialog))

	ok, _, _ := syscall.NewLazyDLL("comdlg32.dll").NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&dialog)))
	if ok == 0 {
		return ""
	}

	return syscall.UTF16ToString(file)
}

func proc(name string, args ...uintptr) uintptr {
	result, _, _ := user.NewProc(name).Call(args...)

	return result
}

func ptr(text string) *uint16 {
	value, err := syscall.UTF16PtrFromString(text)
	if err != nil {
		panic(err)
	}

	return value
}

func address(value *uint16) uintptr {
	return uintptr(unsafe.Pointer(value))
}
