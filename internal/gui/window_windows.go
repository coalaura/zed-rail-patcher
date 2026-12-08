package gui

import (
	"errors"
	"strings"
	"syscall"
	"unsafe"
)

const (
	// rsrc assigns ID 1 to the manifest and ID 2 to the first icon group.
	windowIconID = 2

	messageBoxOKCancel      = 1
	messageBoxInformation   = 0x40
	messageBoxDefaultCancel = 0x100
	messageBoxOK            = 1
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
	user        = syscall.NewLazyDLL("user32.dll")
	kernel      = syscall.NewLazyDLL("kernel32.dll")
	controls    = syscall.NewLazyDLL("comctl32.dll")
	hwnd        uintptr
	edit        uintptr
	bar         uintptr
	statusLabel uintptr
	button      uintptr
	alive       bool
	complete    bool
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
		Icon:       proc("LoadIconW", instance, windowIconID),
		Callback:   syscall.NewCallback(callback),
		Name:       ptr("ZedRailPatcherWindow"),
		Cursor:     proc("LoadCursorW", 0, 32512),
		Background: 16,
	}

	if proc("RegisterClassW", uintptr(unsafe.Pointer(&class))) == 0 {
		return errors.New("could not register window")
	}

	hwnd = proc("CreateWindowExW", 0, address(class.Name), address(ptr(title)), 0x00ca0000, 0x80000000, 0x80000000, 590, 385, 0, 0, instance, 0)
	if hwnd == 0 {
		return errors.New("could not create patcher window")
	}

	child := func(class, label string, style, left, top, width, height, id uintptr) uintptr {
		return proc("CreateWindowExW", 0, address(ptr(class)), address(ptr(label)), 0x50000000|style, left, top, width, height, hwnd, id, instance, 0)
	}

	heading := child("STATIC", "Zed activity bar", 0, 20, 16, 534, 37, 0)
	statusLabel = child("STATIC", "Preparing", 0, 21, 64, 534, 24, 0)
	bar = child("msctls_progress32", "", 0, 20, 94, 534, 12, 0)
	edit = child("EDIT", "", 0x00A00844, 20, 125, 534, 148, 0)
	button = child("BUTTON", "Close", 0x00010001, 452, 292, 102, 32, 100)

	if heading == 0 || statusLabel == 0 || bar == 0 || edit == 0 || button == 0 {
		return errors.New("could not create patcher controls")
	}

	// These fonts live for the lifetime of the single installer window.
	setFont := func(control uintptr, family string, height int32, weight uintptr) {
		font, _, _ := syscall.NewLazyDLL("gdi32.dll").NewProc("CreateFontW").Call(uintptr(height), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, address(ptr(family)))
		proc("SendMessageW", control, 0x30, font, 1)
	}

	setFont(heading, "Segoe UI", -26, 600)
	setFont(statusLabel, "Segoe UI", -16, 400)
	setFont(edit, "Consolas", -14, 400)
	proc("SendMessageW", edit, 0xD3, 3, 8|(8<<16)) // EM_SETMARGINS
	setFont(button, "Segoe UI", -15, 400)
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

func show(heading, log string, percent int, done bool) {
	proc("SetWindowTextW", statusLabel, address(ptr(heading)))
	proc("SetWindowTextW", edit, address(ptr(strings.ReplaceAll(log, "\n", "\r\n"))))
	proc("SendMessageW", edit, 0xB1, ^uintptr(0), ^uintptr(0)) // EM_SETSEL
	proc("SendMessageW", edit, 0xB7, 0, 0)                     // EM_SCROLLCARET
	proc("SendMessageW", bar, 0x402, uintptr(percent), 0)

	complete = done

	if done {
		proc("EnableWindow", button, 1)
		proc("SetFocus", button)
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

func confirmAction(review Review) bool {
	// OK/Cancel with Cancel as the default. Dismissing the dialog also cancels.
	flags := uintptr(messageBoxOKCancel | messageBoxInformation | messageBoxDefaultCancel)
	return proc("MessageBoxW", hwnd, address(ptr(review.detail())), address(ptr(review.title())), flags) == messageBoxOK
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
