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
	if _, err := ResolveIWAD("known", []spec.IWADSpec{{Name: "known", File: "absent.wad"}}); err == nil || !strings.Contains(err.Error(), "loom-doom wad fetch known") {
		t.Fatalf("missing known: %v", err)
	}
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
