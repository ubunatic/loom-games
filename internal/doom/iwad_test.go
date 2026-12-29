package doom

import (
	"bytes"
	"compress/gzip"
	"crypto/sha1"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ubunatic.com/loom-games/internal/spec"
)

func TestResolveIWAD(t *testing.T) {
	home, dirs := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("DOOMWADDIR", dirs)
	entries := []spec.IWADSpec{{Name: "known", File: "known.wad"}}
	installed := filepath.Join(dirs, "known.wad")
	if err := os.WriteFile(installed, []byte("wad"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := ResolveIWAD("known", entries); err != nil || got != installed {
		t.Fatalf("resolve installed: %q, %v", got, err)
	}
	path := filepath.Join(t.TempDir(), "known")
	if err := os.WriteFile(path, []byte("wad"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := ResolveIWAD(path, entries); err != nil || got != path {
		t.Fatalf("resolve path: %q, %v", got, err)
	}
	wadPath := "missing.WAD"
	if got, err := ResolveIWAD(wadPath, entries); err != nil || got != wadPath {
		t.Fatalf("resolve .WAD path: %q, %v", got, err)
	}
	if _, err := ResolveIWAD("unknown", entries); err == nil || !strings.Contains(err.Error(), "unknown IWAD") {
		t.Fatalf("unknown: %v", err)
	}
	if _, err := ResolveIWAD("known", []spec.IWADSpec{{Name: "known", File: "absent.wad", URL: "https://example.invalid/known.wad"}}); err == nil || !strings.Contains(err.Error(), "loom-doom wad fetch known") {
		t.Fatalf("missing fetchable IWAD: %v", err)
	}
	if _, err := ResolveIWAD("freedoom1", []spec.IWADSpec{{Name: "freedoom1", File: "absent-freedoom1.wad"}}); err == nil || !strings.Contains(err.Error(), "Freedoom package") || strings.Contains(err.Error(), "wad fetch") {
		t.Fatalf("missing non-fetchable IWAD: %v", err)
	}
}

func TestDefaultIWAD(t *testing.T) {
	origSystem := SystemIWADDirs
	SystemIWADDirs = nil
	t.Cleanup(func() { SystemIWADDirs = origSystem })
	entries := []spec.IWADSpec{
		{Name: "doom1", File: "doom1.wad"},
		{Name: "freedoom1", File: "freedoom1.wad"},
		{Name: "freedoom2", File: "freedoom2.wad"},
	}
	t.Run("missing names setup", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		t.Setenv("DOOMWADDIR", "")
		if _, _, err := DefaultIWAD(entries); err == nil || !strings.Contains(err.Error(), "loom-doom setup") {
			t.Fatalf("DefaultIWAD() error = %v, want loom-doom setup hint", err)
		}
	})
	t.Run("doom2 beats doom1", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		wadDir := t.TempDir()
		t.Setenv("DOOMWADDIR", wadDir)
		want := filepath.Join(wadDir, "doom2.wad")
		for _, f := range []string{"doom1.wad", "doom2.wad"} {
			if err := os.WriteFile(filepath.Join(wadDir, f), []byte("IWAD"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		name, got, ok := FindDefaultIWAD(entries)
		if !ok || name != "doom2" || got != want {
			t.Fatalf("FindDefaultIWAD() = (%q, %q, %v), want (doom2, %q, true)", name, got, ok, want)
		}
	})
	t.Run("uppercase DOOM.WAD", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		wadDir := t.TempDir()
		t.Setenv("DOOMWADDIR", wadDir)
		want := filepath.Join(wadDir, "DOOM.WAD")
		if err := os.WriteFile(want, []byte("IWAD"), 0600); err != nil {
			t.Fatal(err)
		}
		name, got, ok := FindDefaultIWAD(entries)
		if !ok || name != "doom" || got != want {
			t.Fatalf("FindDefaultIWAD() = (%q, %q, %v), want (doom, %q, true)", name, got, ok, want)
		}
	})
	t.Run("DOOMWADDIR doom1", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		wadDir := t.TempDir()
		t.Setenv("DOOMWADDIR", wadDir)
		want := filepath.Join(wadDir, "doom1.wad")
		if err := os.WriteFile(want, []byte("IWAD"), 0600); err != nil {
			t.Fatal(err)
		}
		name, got, err := DefaultIWAD(entries)
		if err != nil || name != "doom1" || got != want {
			t.Fatalf("DefaultIWAD() = (%q, %q, %v), want (doom1, %q, nil)", name, got, err, want)
		}
	})
	t.Run("HOME freedoom1", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("DOOMWADDIR", "")
		dir := filepath.Join(home, ".local", "share", "games", "doom")
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		want := filepath.Join(dir, "freedoom1.wad")
		if err := os.WriteFile(want, []byte("IWAD"), 0600); err != nil {
			t.Fatal(err)
		}
		name, got, err := DefaultIWAD(entries)
		if err != nil || name != "freedoom1" || got != want {
			t.Fatalf("DefaultIWAD() = (%q, %q, %v), want (freedoom1, %q, nil)", name, got, err, want)
		}
	})
}

func TestFetchIWAD(t *testing.T) {
	data := []byte("fixture IWAD bytes")
	digest := sha1.Sum(data)
	var compressed bytes.Buffer
	zw := gzip.NewWriter(&compressed)
	if _, err := zw.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		body    []byte
		hash    string
		wantErr bool
	}{
		{"gzip success", compressed.Bytes(), hex.EncodeToString(digest[:]), false},
		{"wrong hash", compressed.Bytes(), strings.Repeat("0", 40), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(tc.body) }))
			defer server.Close()
			dir := t.TempDir()
			entry := spec.IWADSpec{Name: "fixture", File: "fixture.wad", SHA1: tc.hash, Size: int64(len(data)), URL: server.URL, Gzip: true}
			path, err := FetchIWAD(entry, server.Client(), dir)
			if (err != nil) != tc.wantErr {
				t.Fatalf("FetchIWAD error = %v", err)
			}
			if tc.wantErr {
				entries, readErr := os.ReadDir(dir)
				if readErr != nil || len(entries) != 0 {
					t.Fatalf("failed fetch left files: %v, %v", entries, readErr)
				}
				return
			}
			got, readErr := os.ReadFile(path)
			if readErr != nil || !bytes.Equal(got, data) {
				t.Fatalf("installed bytes = %q, %v", got, readErr)
			}
		})
	}
}
