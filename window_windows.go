package main

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	"github.com/jchv/go-webview2"
)

// runWindow shows the control page in a WebView2 window until it is closed.
func runWindow(url string) {
	dir, _ := os.UserConfigDir()
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus:     true,
		DataPath:      filepath.Join(dir, "bunny-save-sync", "webview"),
		WindowOptions: webview2.WindowOptions{Title: "Bunny Save Sync", Width: 980, Height: 860, Center: true},
	})
	if w == nil { // WebView2 runtime missing: fall back to the default browser
		openPath(url)
		return
	}
	defer w.Destroy()
	setIcon(uintptr(w.Window()))
	w.Navigate(url)
	w.Run()
}

// setIcon gives the window (and its taskbar button) the icon the installer puts next to the exe.
func setIcon(hwnd uintptr) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	path, _ := syscall.UTF16PtrFromString(filepath.Join(filepath.Dir(exe), "bunny-save-sync.ico"))
	user32 := syscall.NewLazyDLL("user32.dll")
	const imageIcon, lrLoadFromFile, wmSetIcon = 1, 0x10, 0x80
	for size, which := range map[uintptr]uintptr{16: 0, 32: 1} { // ICON_SMALL, ICON_BIG
		h, _, _ := user32.NewProc("LoadImageW").Call(0, uintptr(unsafe.Pointer(path)), imageIcon, size, size, lrLoadFromFile)
		if h != 0 {
			user32.NewProc("SendMessageW").Call(hwnd, wmSetIcon, which, h)
		}
	}
}
