package doom

import (
	"compress/gzip"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"ubunatic.com/loom-games/internal/spec"
)

// ResolveIWAD resolves paths directly and known names through standard IWAD directories.
func ResolveIWAD(value string, entries []spec.IWADSpec) (string, error) {
	if strings.ContainsAny(value, `/\\`) || strings.EqualFold(filepath.Ext(value), ".wad") {
		return value, nil
	}
	entry, ok := findIWAD(value, entries)
	if !ok {
		return "", fmt.Errorf("unknown IWAD %q", value)
	}
	locations := IWADLocations(entries)
	if path, ok := locations[entry.Name]; ok {
		return path, nil
	}
	return "", fmt.Errorf("IWAD %q is not installed; %s", value, IWADInstallHint(entry))
}

// IWADInstallHint describes how to obtain a missing known IWAD.
func IWADInstallHint(entry spec.IWADSpec) string {
	if entry.URL != "" {
		return "run loom-doom wad fetch " + entry.Name
	}
	return "install your distribution's Freedoom package"
}

// SystemIWADDirs are the system-wide directories searched after DOOMWADDIR and HOME.
var SystemIWADDirs = []string{"/usr/share/games/doom", "/usr/share/doom"}

// goomIWADNames matches the search order of goom's engine.findIWAD.
var goomIWADNames = []string{"doom2.wad", "doom.wad", "doom1.wad", "DOOM2.WAD", "DOOM.WAD", "DOOM1.WAD"}

// FindDefaultIWAD looks in loom-doom's IWAD directories for doom2.wad, doom.wad,
// doom1.wad (lower then upper case, matching goom), then known fallback entries
// such as freedoom1.wad and freedoom2.wad.
func FindDefaultIWAD(entries []spec.IWADSpec) (string, string, bool) {
	for _, dir := range iwadDirs() {
		for _, file := range goomIWADNames {
			candidate := filepath.Join(dir, file)
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				return strings.TrimSuffix(strings.ToLower(file), ".wad"), candidate, true
			}
		}
	}
	locations := IWADLocations(entries)
	for _, entry := range entries {
		if path, ok := locations[entry.Name]; ok {
			return entry.Name, path, true
		}
	}
	return "", "", false
}

// DefaultIWAD returns the first installed IWAD from FindDefaultIWAD, or an error naming loom-doom setup.
func DefaultIWAD(entries []spec.IWADSpec) (string, string, error) {
	if name, path, ok := FindDefaultIWAD(entries); ok {
		return name, path, nil
	}
	return "", "", fmt.Errorf("no IWAD found; run loom-doom setup")
}

// IWADLocations returns the first installed location for each known entry.
func IWADLocations(entries []spec.IWADSpec) map[string]string {
	locations := make(map[string]string, len(entries))
	for _, entry := range entries {
		for _, dir := range iwadDirs() {
			candidate := filepath.Join(dir, entry.File)
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				locations[entry.Name] = candidate
				break
			}
		}
	}
	return locations
}

func iwadDirs() []string {
	dirs := []string{}
	if d := os.Getenv("DOOMWADDIR"); d != "" {
		dirs = append(dirs, filepath.SplitList(d)...)
	}
	if home := os.Getenv("HOME"); home != "" {
		dirs = append(dirs, filepath.Join(home, ".local", "share", "games", "doom"))
	}
	dirs = append(dirs, SystemIWADDirs...)
	return dirs
}

func findIWAD(name string, entries []spec.IWADSpec) (spec.IWADSpec, bool) {
	for _, entry := range entries {
		if entry.Name == name {
			return entry, true
		}
	}
	return spec.IWADSpec{}, false
}

// FetchIWAD downloads, optionally decompresses, verifies, and atomically installs an IWAD.
func FetchIWAD(entry spec.IWADSpec, client *http.Client, dir string) (string, error) {
	if entry.URL == "" || entry.SHA1 == "" || entry.Size < 1 {
		return "", fmt.Errorf("IWAD %q has no fetch metadata", entry.Name)
	}
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Get(entry.URL)
	if err != nil {
		return "", fmt.Errorf("download IWAD %s: %w", entry.Name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("download IWAD %s: HTTP %s", entry.Name, resp.Status)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("create IWAD directory: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".loom-doom-*.tmp")
	if err != nil {
		return "", fmt.Errorf("create temporary IWAD: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	var source io.Reader = resp.Body
	if entry.Gzip {
		gz, err := gzip.NewReader(source)
		if err != nil {
			return "", fmt.Errorf("decompress IWAD %s: %w", entry.Name, err)
		}
		defer gz.Close()
		source = gz
	}
	h := sha1.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), source)
	if err != nil {
		return "", fmt.Errorf("write IWAD %s: %w", entry.Name, err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("close temporary IWAD: %w", err)
	}
	if n != entry.Size {
		return "", fmt.Errorf("IWAD %s size mismatch: got %d, want %d", entry.Name, n, entry.Size)
	}
	if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, entry.SHA1) {
		return "", fmt.Errorf("IWAD %s SHA-1 mismatch: got %s", entry.Name, got)
	}
	target := filepath.Join(dir, entry.File)
	if err := os.Rename(tmpName, target); err != nil {
		return "", fmt.Errorf("install IWAD %s: %w", entry.Name, err)
	}
	return target, nil
}
