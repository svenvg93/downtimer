package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// defaultLogDir is the logs folder next to the exe, or in the current folder under go run.
func defaultLogDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "logs"
	}
	dir := filepath.Dir(exe)
	// "go run" builds into a temp folder: use the current folder instead.
	if strings.Contains(strings.ToLower(dir), strings.ToLower(os.TempDir())) {
		return "logs"
	}
	return filepath.Join(dir, "logs")
}

// openBrowser opens url in the default browser, or prints it if that fails.
func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		fmt.Println("Open this address in your browser:", url)
	}
}

// fatal prints err and waits for Enter, so a window opened by double-clicking
// the exe stays open long enough to read it. Then it exits.
func fatal(err error) {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = fmt.Errorf("%s: %w", pe.Path, pe.Err)
	}
	fmt.Fprintln(os.Stderr, "Error:", err)
	fmt.Fprintln(os.Stderr, "Press Enter to close.")
	_, _ = fmt.Scanln() // keep the window open when started by double-clicking
	os.Exit(1)
}
