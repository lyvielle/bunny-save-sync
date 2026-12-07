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
