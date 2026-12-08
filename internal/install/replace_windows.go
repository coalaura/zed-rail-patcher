package install

import (
	"os"
	"syscall"
)

func lock(path string) (func(), error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}

	handle, err := syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}

	return func() {
		syscall.CloseHandle(handle)
	}, nil
}

func replace(from, to string) error {
	return os.Rename(from, to)
}

func checkClosed(path string) error {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}

	handle, err := syscall.CreateFile(name, syscall.GENERIC_READ|0x10000, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|4, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return &os.PathError{Op: "check that Zed is closed", Path: path, Err: err}
	}

	return syscall.CloseHandle(handle)
}

func replaceMissing(from, to string) error {
	source, err := syscall.UTF16PtrFromString(from)
	if err != nil {
		return err
	}

	target, err := syscall.UTF16PtrFromString(to)
	if err != nil {
		return err
	}

	return syscall.MoveFile(source, target)
}
