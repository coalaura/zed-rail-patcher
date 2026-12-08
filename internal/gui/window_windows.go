package gui

import (
	"syscall"
	"unsafe"

	"gioui.org/app"
)

const wmSetIcon = 0x0080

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

var user32 = syscall.NewLazyDLL("user32.dll")

func nativeView(event app.ViewEvent) uintptr {
	v, ok := event.(app.Win32ViewEvent)
	if !ok || v.HWND == 0 {
		return 0
	}
	// The embedded icon group follows the application manifest at resource ID 2.
	instance, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)

	icon, _, _ := user32.NewProc("LoadIconW").Call(instance, 2)
	if icon != 0 {
		setWindowIcons(v.HWND, icon)
	}

	return v.HWND
}

func setWindowIcons(hwnd, icon uintptr) {
	// Gio waits for this view event to return before pumping Win32 messages.
	// LoadIconW returns a shared handle that stays valid after we post it.
	post := user32.NewProc("PostMessageW")

	post.Call(hwnd, wmSetIcon, 0, icon) // ICON_SMALL
	post.Call(hwnd, wmSetIcon, 1, icon) // ICON_BIG
}

func pickTarget(owner uintptr) string {
	file := make([]uint16, 32768)
	title, _ := syscall.UTF16PtrFromString("Select the installed Zed.exe")

	dialog := openFileName{Owner: owner, File: &file[0], MaxFile: uint32(len(file)), Title: title, Flags: 0x1808}
	dialog.Size = uint32(unsafe.Sizeof(dialog))

	ok, _, _ := syscall.NewLazyDLL("comdlg32.dll").NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&dialog)))
	if ok == 0 {
		return ""
	}

	return syscall.UTF16ToString(file)
}
