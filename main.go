// Bunny Save Sync: pulls the newest backups from a Bunny Save server to this PC.
package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"fyne.io/systray"
)

var version = "dev" // set by -ldflags "-X main.version=..."

//go:embed web
var webFS embed.FS

type Config struct {
	Server    string   `json:"server"`
	Dest      string   `json:"dest"`
	Keep      int      `json:"keep"`
	Interval  int      `json:"interval_minutes"`
	AllSetups bool     `json:"all_setups"`
	Setups    []string `json:"setups"`
	Autostart bool     `json:"autostart"`
}

func (c Config) wants(id string) bool { return c.AllSetups || slices.Contains(c.Setups, id) }

func defaultConfig() Config {
	home, _ := os.UserHomeDir()
	return Config{Dest: filepath.Join(home, "Bunny Save Backups"), Keep: 5, Interval: 30, AllSetups: true, Autostart: true}
}

// validate normalises c and rejects anything that could point the service somewhere unexpected.
func (c *Config) validate() error {
	c.Server = strings.TrimRight(strings.TrimSpace(c.Server), "/")
	if c.Server != "" {
		u, err := url.Parse(c.Server)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return errors.New("server must be an http:// or https:// URL")
		}
	}
	c.Dest = strings.TrimSpace(c.Dest)
	if !filepath.IsAbs(c.Dest) {
		return errors.New("download folder must be an absolute path")
	}
	if c.Keep < 1 || c.Keep > 1000 {
		return errors.New("keep must be between 1 and 1000")
	}
	if c.Interval < 5 || c.Interval > 1440 {
		return errors.New("check interval must be between 5 and 1440 minutes")
	}
	return nil
}

type App struct {
	mu       sync.Mutex
	cfg      Config
	cfgPath  string
	running  bool
	lastRun  time.Time
	lastOK   time.Time
	lastErr  string
	nextRun  time.Time
	progress *Progress
	logs     []string
	kick     chan struct{}
	client   *http.Client
}

func newApp(cfgPath string) *App {
	a := &App{cfg: defaultConfig(), cfgPath: cfgPath, kick: make(chan struct{}, 1),
		client: &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, ResponseHeaderTimeout: time.Minute}}}
	if b, err := os.ReadFile(cfgPath); err == nil {
		if err := json.Unmarshal(b, &a.cfg); err != nil {
			a.logf("config %s unreadable, using defaults: %v", cfgPath, err)
			a.cfg = defaultConfig()
		}
	}
	return a
}

func (a *App) config() Config { a.mu.Lock(); defer a.mu.Unlock(); return a.cfg }

func (a *App) saveConfig(c Config) error {
	if err := c.validate(); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	if err := os.MkdirAll(filepath.Dir(a.cfgPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(a.cfgPath, b, 0o600); err != nil {
		return err
	}
	a.mu.Lock()
	a.cfg = c
	a.mu.Unlock()
	a.applyAutostart()
	a.kickSync()
	return nil
}

func (a *App) applyAutostart() {
	exe, err := os.Executable()
	if err == nil {
		exe, _ = filepath.EvalSymlinks(exe)
		err = setAutostart(a.config().Autostart, exe)
	}
	if err == nil {
		err = installLauncher(exe)
	}
	if err != nil {
		a.logf("autostart: %v", err)
	}
}

func (a *App) logf(format string, args ...any) {
	line := time.Now().Format("2006-01-02 15:04:05 ") + fmt.Sprintf(format, args...)
	log.Println(line) // log flags are cleared in main: the line has its own time
	a.mu.Lock()
	a.logs = append(a.logs, line)
	if len(a.logs) > 200 {
		a.logs = a.logs[len(a.logs)-200:]
	}
	a.mu.Unlock()
}

func (a *App) setProgress(p *Progress) { a.mu.Lock(); a.progress = p; a.mu.Unlock() }

func (a *App) kickSync() {
	select {
	case a.kick <- struct{}{}:
	default:
	}
}

// loop syncs at start-up (this is the catch-up after the PC was off), then every interval or when kicked.
func (a *App) loop() {
	for {
		cfg := a.config()
		wait := time.Duration(cfg.Interval) * time.Minute
		if cfg.Server != "" {
			a.mu.Lock()
			a.running = true
			a.mu.Unlock()
			err := a.syncOnce(cfg)
			a.mu.Lock()
			a.running, a.lastRun, a.lastErr = false, time.Now(), ""
			if err != nil {
				a.lastErr = err.Error()
				wait = min(wait, 2*time.Minute) // network is often not up yet right after boot
			} else {
				a.lastOK = a.lastRun
			}
			a.mu.Unlock()
			if err != nil {
				a.logf("sync: %v", err)
			}
		}
		a.mu.Lock()
		a.nextRun = time.Now().Add(wait)
		a.mu.Unlock()
		select {
		case <-a.kick:
		case <-time.After(wait):
		}
	}
}

func ts(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

type folder struct {
	Name  string      `json:"name"`
	Files []LocalFile `json:"files"`
}

func (a *App) routes() http.Handler {
	m := http.NewServeMux()
	static, _ := fs.Sub(webFS, "web")
	m.Handle("GET /", http.FileServer(http.FS(static)))
	m.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		s := map[string]any{"version": version, "config": a.cfg, "config_path": a.cfgPath, "running": a.running,
			"last_run": ts(a.lastRun), "last_ok": ts(a.lastOK), "last_error": a.lastErr, "next_run": ts(a.nextRun),
			"progress": a.progress, "log": slices.Clone(a.logs)}
		dest := a.cfg.Dest
		a.mu.Unlock()
		folders := []folder{}
		ents, _ := os.ReadDir(dest)
		for _, e := range ents {
			if e.IsDir() {
				if files := listArchives(filepath.Join(dest, e.Name())); len(files) > 0 {
					folders = append(folders, folder{e.Name(), files})
				}
			}
		}
		s["local"] = folders
		writeJSON(w, 200, s)
	})
	m.HandleFunc("PUT /api/config", func(w http.ResponseWriter, r *http.Request) {
		var c Config
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			writeJSON(w, 400, map[string]string{"error": "bad JSON"})
			return
		}
		if err := a.saveConfig(c); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]bool{"ok": true})
	})
	// Server setups and info, fetched here because the browser cannot call the server cross-origin.
	m.HandleFunc("GET /api/setups", func(w http.ResponseWriter, r *http.Request) {
		c := Config{Server: r.URL.Query().Get("server"), Dest: "/x", Keep: 1, Interval: 5}
		if err := c.validate(); err != nil || c.Server == "" {
			writeJSON(w, 400, map[string]string{"error": "enter the server URL, e.g. http://127.0.0.1:8484"})
			return
		}
		var setups []Setup
		var info struct {
			Version  string `json:"version"`
			Hostname string `json:"hostname"`
		}
		err := getJSON(a.client, c.Server+"/api/info", &info)
		if err == nil {
			err = getJSON(a.client, c.Server+"/api/setups", &setups)
		}
		if err != nil {
			writeJSON(w, 502, map[string]string{"error": "cannot reach Bunny Save: " + err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"setups": setups, "info": info})
	})
	m.HandleFunc("POST /api/sync", func(w http.ResponseWriter, r *http.Request) {
		a.kickSync()
		writeJSON(w, 202, map[string]bool{"ok": true})
	})
	m.HandleFunc("POST /api/open-folder", func(w http.ResponseWriter, r *http.Request) {
		d := a.config().Dest
		if err := os.MkdirAll(d, 0o755); err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		openPath(d)
		writeJSON(w, 200, map[string]bool{"ok": true})
	})
	m.HandleFunc("POST /api/quit", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]bool{"ok": true})
		go func() { time.Sleep(300 * time.Millisecond); os.Exit(0) }()
	})
	return m
}

// guard makes the local API usable only from its own page: the Host check stops DNS rebinding, and the custom
// header on writes forces a CORS preflight (never answered), so other websites cannot change settings.
func guard(port int, next http.Handler) http.Handler {
	hosts := map[string]bool{fmt.Sprintf("127.0.0.1:%d", port): true, fmt.Sprintf("localhost:%d", port): true}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hosts[r.Host] || (r.Method != http.MethodGet && r.Header.Get("X-Bunny-Sync") != "1") {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func (a *App) tray(openWindow func()) {
	icon, _ := webFS.ReadFile("web/icon-64.png")
	if runtime.GOOS == "windows" {
		icon, _ = webFS.ReadFile("web/favicon.ico") // the Windows tray wants ICO
	}
	systray.SetIcon(icon)
	systray.SetTitle("Bunny Save Sync")
	systray.SetTooltip("Bunny Save Sync")
	open := systray.AddMenuItem("Open", "Open the control page")
	now := systray.AddMenuItem("Sync now", "Check the server now")
	systray.AddSeparator()
	quit := systray.AddMenuItem("Quit", "Stop syncing until the next login")
	go func() {
		for {
			select {
			case <-open.ClickedCh:
				openWindow()
			case <-now.ClickedCh:
				a.kickSync()
			case <-quit.ClickedCh:
				os.Exit(0) // nothing to flush: unfinished downloads are .part files and get redone
			}
		}
	}()
}

// spawn starts this program again, detached, so it outlives the process that started it.
func spawn(args ...string) {
	exe, err := os.Executable()
	if err == nil {
		c := exec.Command(exe, args...)
		detach(c)
		if err = c.Start(); err == nil {
			go c.Wait()
		}
	}
	if err != nil {
		log.Printf("start %v: %v", args, err)
	}
}

func serviceUp(addr string) bool {
	c, err := net.DialTimeout("tcp", addr, 300*time.Millisecond)
	if err == nil {
		c.Close()
	}
	return err == nil
}

// Without --background this is the app window: it makes sure the service runs, then shows the control page.
// With --background it is the service: sync loop, local API and tray (started at login).
func main() {
	bg := flag.Bool("background", false, "run the background service (used by autostart) instead of the app window")
	noTray := flag.Bool("no-tray", false, "service: run without a tray icon")
	port := flag.Int("port", 8485, "local port of the control page")
	flag.Parse()
	log.SetFlags(0)
	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	pageURL := "http://" + addr + "/"
	portArg := fmt.Sprintf("--port=%d", *port)

	if !*bg {
		if !serviceUp(addr) {
			spawn("--background", portArg)
			for i := 0; i < 50 && !serviceUp(addr); i++ {
				time.Sleep(100 * time.Millisecond)
			}
		}
		runWindow(pageURL)
		return
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil { // already running
		log.Printf("port %d is busy (%v), service already running", *port, err)
		return
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	a := newApp(filepath.Join(dir, "bunny-save-sync", "config.json"))
	a.logf("Bunny Save Sync %s started, settings in %s", version, a.cfgPath)
	a.applyAutostart()
	go func() { log.Fatal(http.Serve(ln, guard(*port, a.routes()))) }()
	go a.loop()
	if a.config().Server == "" {
		spawn(portArg) // first run: show the window so it can be set up
	}
	if *noTray {
		select {}
	}
	systray.Run(func() { a.tray(func() { spawn(portArg) }) }, nil)
}
