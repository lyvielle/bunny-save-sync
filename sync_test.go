package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// fakeServer imitates the two Bunny Save endpoints the sync uses.
func fakeServer(t *testing.T, backups []Backup, data map[string]string) *httptest.Server {
	t.Helper()
	m := http.NewServeMux()
	m.HandleFunc("GET /api/backups", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(backups) })
	m.HandleFunc("GET /api/backups/{id}/download", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, data[r.PathValue("id")])
	})
	s := httptest.NewServer(m)
	t.Cleanup(s.Close)
	return s
}

func bk(id, setup, file, created, body string) Backup {
	sum := sha256.Sum256([]byte(body))
	return Backup{ID: id, SetupID: setup, SetupName: "Setup " + setup, Filename: file, Created: created,
		Size: int64(len(body)), Sha256: hex.EncodeToString(sum[:]), Status: "ok"}
}

func TestSyncPullsNewestAndPrunes(t *testing.T) {
	dest := t.TempDir()
	a := newApp(filepath.Join(t.TempDir(), "c.json"))
	cfg := Config{Dest: dest, Keep: 2, Interval: 30, AllSetups: true}
	dir := filepath.Join(dest, "Setup a")

	// three older local copies already on disk; keep=2 must pull the two newest from the server and drop the old ones
	os.MkdirAll(dir, 0o755)
	for i, n := range []string{"a-1.tar.gz", "a-2.tar.gz", "a-3.tar.gz"} {
		p := filepath.Join(dir, n)
		os.WriteFile(p, []byte("old"), 0o644)
		tm := time.Date(2026, 1, i+1, 0, 0, 0, 0, time.UTC)
		os.Chtimes(p, tm, tm)
	}
	os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("mine"), 0o644) // not an archive: never touched

	newest := bk("n", "a", "a-9.tar.gz", "2026-12-07T10:00:00Z", "newest")
	older := bk("o", "a", "a-8.tar.gz", "2026-12-06T10:00:00Z", "older")
	failed := bk("f", "a", "a-10.tar.gz", "2026-12-08T10:00:00Z", "failed")
	failed.Status = "failed"
	badSum := bk("x", "b", "b-1.tar.gz", "2026-12-07T10:00:00Z", "tampered")
	badSum.Sha256 = "00"
	evil := bk("e", "c", "../../evil.tar.gz", "2026-12-07T10:00:00Z", "evil")
	cfg.Server = fakeServer(t, []Backup{failed, newest, older, badSum, evil},
		map[string]string{"n": "newest", "o": "older", "f": "failed", "x": "tampered", "e": "evil"}).URL

	if err := a.syncOnce(cfg); err == nil {
		t.Fatal("expected an error for the setup with a bad checksum")
	}
	got := listArchives(dir)
	if len(got) != 2 || got[0].Name != "a-9.tar.gz" || got[1].Name != "a-8.tar.gz" {
		t.Fatalf("setup a: got %+v", got)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "a-9.tar.gz")); string(b) != "newest" {
		t.Fatalf("content %q", b)
	}
	if _, err := os.Stat(filepath.Join(dir, "notes.txt")); err != nil {
		t.Fatal("non-archive file was deleted")
	}
	if ents, _ := os.ReadDir(filepath.Join(dest, "Setup b")); len(ents) != 0 {
		t.Fatalf("checksum mismatch left files behind: %v", ents)
	}
	if _, err := os.Stat(filepath.Join(dest, "Setup c", "_.._evil.tar.gz")); err != nil {
		t.Fatal("path traversal name was not flattened into the setup folder")
	}

	// second run: already on disk, nothing downloaded again
	cfg.AllSetups, cfg.Setups = false, []string{"a"}
	if err := a.syncOnce(cfg); err != nil {
		t.Fatal(err)
	}
}

func TestGuard(t *testing.T) {
	h := guard(8485, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	cases := []struct {
		method, host, hdr string
		want              int
	}{
		{"GET", "127.0.0.1:8485", "", 200},
		{"PUT", "127.0.0.1:8485", "", 403}, // cross-site form/fetch without the header
		{"PUT", "localhost:8485", "1", 200},
		{"GET", "evil.example:8485", "", 403}, // DNS rebinding
	}
	for _, c := range cases {
		r := httptest.NewRequest(c.method, "/api/state", nil)
		r.Host = c.host
		if c.hdr != "" {
			r.Header.Set("X-Bunny-Sync", c.hdr)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s %s hdr=%q: got %d want %d", c.method, c.host, c.hdr, w.Code, c.want)
		}
	}
}
