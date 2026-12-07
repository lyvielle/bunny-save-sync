package main

import (
	"os/exec"

	"golang.org/x/sys/windows/registry"
)

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

// setAutostart adds or removes the per-user Run entry (the installer removes it again on uninstall).
func setAutostart(on bool, exe string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if on {
		return k.SetStringValue("BunnySaveSync", `"`+exe+`" --background`)
	}
	if err := k.DeleteValue("BunnySaveSync"); err != nil && err != registry.ErrNotExist {
		return err
	}
	return nil
}

func openPath(p string) {
	if c := exec.Command("rundll32", "url.dll,FileProtocolHandler", p); c.Start() == nil {
		go c.Wait() // reap the helper process
	}
}
