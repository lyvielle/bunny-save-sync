//go:build !windows

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// setAutostart writes or removes an XDG autostart entry (~/.config/autostart), run at desktop login.
func setAutostart(on bool, exe string) error {
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	p := filepath.Join(dir, "autostart", "bunny-save-sync.desktop")
	if !on {
		if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	q := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", `$`, `\$`).Replace(exe) // desktop-entry Exec quoting
	entry := fmt.Sprintf("[Desktop Entry]\nType=Application\nName=Bunny Save Sync\nComment=Pulls backups from Bunny Save\n"+
		"Exec=\"%s\" --background\nTerminal=false\nX-GNOME-Autostart-enabled=true\n", q)
	return os.WriteFile(p, []byte(entry), 0o644)
}

func openPath(p string) {
	if c := exec.Command("xdg-open", p); c.Start() == nil {
		go c.Wait() // reap the helper process
	}
}

func detach(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

// installLauncher puts an app-menu entry and its icons (64 px for old themes, SVG) into ~/.local/share, pointing at this binary.
func installLauncher(exe string) error {
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		data = filepath.Join(home, ".local", "share")
	}
	icon, _ := webFS.ReadFile("web/icon-64.png")
	svg, _ := webFS.ReadFile("web/icon.svg")
	iconPath := filepath.Join(data, "icons", "hicolor", "64x64", "apps", "bunny-save-sync.png")
	svgPath := filepath.Join(data, "icons", "hicolor", "scalable", "apps", "bunny-save-sync.svg")
	entryPath := filepath.Join(data, "applications", "bunny-save-sync.desktop")
	q := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", `$`, `\$`).Replace(exe)
	entry := fmt.Sprintf("[Desktop Entry]\nType=Application\nName=Bunny Save Sync\nComment=Pull backups from your Bunny Save server\n"+
		"Exec=\"%s\"\nIcon=bunny-save-sync\nTerminal=false\nCategories=Utility;Archiving;\nStartupWMClass=bunny-save-sync\n", q)
	for p, b := range map[string][]byte{iconPath: icon, svgPath: svg, entryPath: []byte(entry)} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			return err
		}
	}
	return nil
}
