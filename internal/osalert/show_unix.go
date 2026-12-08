//go:build !windows

package osalert

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

func showNative(title, message string) error {
	return showUnix(title, message, true)
}

func showNativeWarn(title, message string) error {
	return showUnix(title, message, false)
}

func showUnix(title, message string, fatal bool) error {
	if runtime.GOOS == "darwin" {
		return showDarwin(title, message, fatal)
	}
	if err := showKDialog(title, message, fatal); err == nil {
		return nil
	}
	if err := showZenity(title, message, fatal); err == nil {
		return nil
	}
	return showXMessage(title, message)
}

func showDarwin(title, message string, fatal bool) error {
	level := "informational"
	if fatal {
		level = "critical"
	}
	script := fmt.Sprintf(
		`display alert %s message %s as %s`,
		appleString(title),
		appleString(message),
		level,
	)
	return runTimed("osascript", "-e", script)
}

func showKDialog(title, message string, fatal bool) error {
	flag := "--sorry"
	if fatal {
		flag = "--error"
	}
	return runTimed("kdialog", flag, message, "--title", title)
}

func showZenity(title, message string, fatal bool) error {
	kind := "--warning"
	if fatal {
		kind = "--error"
	}
	return runTimed("zenity", kind, "--title="+title, "--text="+message, "--width=420")
}

func showXMessage(title, message string) error {
	return runTimed("xmessage", "-center", "-title", title, message)
}

func appleString(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return `"` + s + `"`
}

func runTimed(name string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, name, args...).Run()
}
