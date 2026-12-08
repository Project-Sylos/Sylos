//go:build windows

package osalert

import (
	"fmt"

	"golang.org/x/sys/windows"
)

func showNative(title, message string) error {
	return messageBox(title, message, windows.MB_OK|windows.MB_ICONERROR|windows.MB_SETFOREGROUND)
}

func showNativeWarn(title, message string) error {
	return messageBox(title, message, windows.MB_OK|windows.MB_ICONWARNING|windows.MB_SETFOREGROUND)
}

func messageBox(title, message string, style uint32) error {
	t, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return fmt.Errorf("title: %w", err)
	}
	m, err := windows.UTF16PtrFromString(message)
	if err != nil {
		return fmt.Errorf("message: %w", err)
	}
	_, err = windows.MessageBox(0, m, t, style)
	return err
}
