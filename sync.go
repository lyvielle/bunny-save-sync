package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
)

// Backup is one entry of the Bunny Save server's GET /api/backups.
type Backup struct {
	ID        string `json:"id"`
	SetupID   string `json:"setup_id"`
	SetupName string `json:"setup_name"`
	Filename  string `json:"filename"`
	Created   string `json:"created"`
	Size      int64  `json:"size"`
	Sha256    string `json:"sha256"`
	Status    string `json:"status"`
}

type Setup struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Archive suffixes Bunny Save writes. Retention only ever deletes files with one of these.
var archiveExt = []string{".tar.gz", ".tar.zst", ".tar.bz2", ".zip", ".tar.gz.gpg", ".tar.zst.gpg", ".tar.bz2.gpg",
	".tar.gz.age", ".tar.zst.age", ".tar.bz2.age"}

func isArchive(name string) bool {
	for _, e := range archiveExt {
		if strings.HasSuffix(strings.ToLower(name), e) {
			return true
		}
	}
	return false
}

// cleanName turns a server-supplied name into one safe path element (no separators, no "..", valid on Windows).
func cleanName(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		return r
	}, s)
	s = strings.Trim(s, " .")
	if s == "" {
		return "_"
	}
	return s
}

func getJSON(c *http.Client, url string, v any) error {
	r, err := c.Get(url)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("%s: HTTP %d", url, r.StatusCode)
	}
	return json.NewDecoder(r.Body).Decode(v)
}

// newestPerSetup picks the newest cfg.Keep successful backups of every wanted setup, newest first.
func newestPerSetup(all []Backup, cfg Config) []Backup {
	var ok []Backup
	for _, b := range all {
		if b.Status == "ok" && cfg.wants(b.SetupID) {
			ok = append(ok, b)
		}
	}
	sort.SliceStable(ok, func(i, j int) bool { return ok[i].Created > ok[j].Created }) // fixed-width UTC ISO strings sort correctly
	count := map[string]int{}
	var out []Backup
	for _, b := range ok {
		if count[b.SetupID] < cfg.Keep {
			count[b.SetupID]++
			out = append(out, b)
		}
	}
	return out
}

// syncOnce pulls the newest Keep backups of each wanted setup that are not on disk yet, pruning each setup folder.
func (a *App) syncOnce(cfg Config) error {
	var all []Backup
	if err := getJSON(a.client, cfg.Server+"/api/backups", &all); err != nil {
		return err
	}
	var errs []string
	for _, b := range newestPerSetup(all, cfg) {
		if err := a.pull(cfg, b); err != nil {
			a.logf("%s: %v", b.SetupName, err)
			if !slices.Contains(errs, b.SetupName) {
				errs = append(errs, b.SetupName)
			}
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("failed: %s", strings.Join(errs, ", "))
	}
	return nil
}

func (a *App) pull(cfg Config, b Backup) error {
	dir := filepath.Join(cfg.Dest, cleanName(b.SetupName))
	name := cleanName(b.Filename)
	if !isArchive(name) {
		return fmt.Errorf("unexpected file name %q", b.Filename)
	}
	dst := filepath.Join(dir, name)
	if fi, err := os.Stat(dst); err == nil && fi.Size() == b.Size {
		return prune(dir, cfg.Keep, a.logf) // already have it
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	a.logf("%s: downloading %s (%s)", b.SetupName, name, human(b.Size))
	if err := a.download(cfg.Server+"/api/backups/"+b.ID+"/download", dst, b); err != nil {
		return err
	}
	if t, err := time.Parse(time.RFC3339, b.Created); err == nil {
		os.Chtimes(dst, t, t) // retention sorts by this
	}
	a.logf("%s: saved %s", b.SetupName, dst)
	return prune(dir, cfg.Keep, a.logf)
}

// download writes to <dst>.part, checks size and SHA-256, then renames, so a broken file never looks complete.
func (a *App) download(url, dst string, b Backup) error {
	r, err := a.client.Get(url)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("download: HTTP %d", r.StatusCode)
	}
	part := dst + ".part"
	f, err := os.Create(part)
	if err != nil {
		return err
	}
	h := sha256.New()
	a.setProgress(&Progress{File: b.Filename, Total: b.Size})
	n, err := io.Copy(io.MultiWriter(f, h, progressWriter{a}), r.Body)
	a.setProgress(nil)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && n != b.Size {
		err = fmt.Errorf("size mismatch: got %d, expected %d", n, b.Size)
	}
	if err == nil && b.Sha256 != "" && !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), b.Sha256) {
		err = fmt.Errorf("SHA-256 mismatch")
	}
	if err != nil {
		os.Remove(part)
		return err
	}
	return os.Rename(part, dst)
}

type LocalFile struct {
	Name     string    `json:"name"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
}

func listArchives(dir string) []LocalFile {
	ents, _ := os.ReadDir(dir)
	var out []LocalFile
	for _, e := range ents {
		if fi, err := e.Info(); err == nil && fi.Mode().IsRegular() && isArchive(e.Name()) {
			out = append(out, LocalFile{e.Name(), fi.Size(), fi.ModTime()})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Modified.After(out[j].Modified) })
	return out
}

// prune keeps the newest `keep` archives in dir (newest first by mtime, set to the backup's creation time).
func prune(dir string, keep int, logf func(string, ...any)) error {
	if keep < 1 {
		keep = 1
	}
	files := listArchives(dir)
	for i := keep; i < len(files); i++ {
		if err := os.Remove(filepath.Join(dir, files[i].Name)); err != nil {
			return err
		}
		logf("removed old backup %s", files[i].Name)
	}
	return nil
}

type Progress struct {
	File  string `json:"file"`
	Done  int64  `json:"done"`
	Total int64  `json:"total"`
}

type progressWriter struct{ a *App }

func (w progressWriter) Write(p []byte) (int, error) {
	w.a.mu.Lock()
	if w.a.progress != nil {
		w.a.progress.Done += int64(len(p))
	}
	w.a.mu.Unlock()
	return len(p), nil
}

func human(n int64) string {
	f, u := float64(n), []string{"B", "KB", "MB", "GB", "TB"}
	i := 0
	for f >= 1024 && i < len(u)-1 {
		f /= 1024
		i++
	}
	return fmt.Sprintf("%.1f %s", f, u[i])
}
