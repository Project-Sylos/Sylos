// Package osalert surfaces fatal launch errors as a native OS dialog when possible.
// Double-clicked binaries often have nowhere for stderr to go; a MessageBox /
// kdialog / zenity / osascript alert is the usual desktop fallback.
package osalert

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const defaultTitle = "Sylos"

// Error shows an OS error dialog (best-effort), writes stderr, and appends a
// startup-error.log under dataDir when that directory is known.
func Error(message string, dataDir string) {
	message = strings.TrimSpace(message)
	if message == "" {
		message = "Sylos failed to start."
	}

	fmt.Fprintln(os.Stderr, message)
	writeLog(dataDir, message)
	_ = showNative(defaultTitle, message)
}

// Warn shows a non-fatal alert (best-effort) and writes stderr.
func Warn(message string, dataDir string) {
	message = strings.TrimSpace(message)
	if message == "" {
		return
	}
	fmt.Fprintln(os.Stderr, message)
	writeLog(dataDir, message)
	_ = showNativeWarn(defaultTitle, message)
}

func writeLog(dataDir, message string) {
	dataDir = strings.TrimSpace(dataDir)
	if dataDir == "" {
		return
	}
	path := filepath.Join(dataDir, "startup-error.log")
	line := fmt.Sprintf("%s  %s\n", time.Now().Format(time.RFC3339), message)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	_, _ = f.WriteString(line)
	_ = f.Close()
}
