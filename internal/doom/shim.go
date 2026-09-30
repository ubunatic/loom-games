package doom

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

//go:embed libloomdoom.so
var embeddedShim []byte

// EnsureShimPath resolves the absolute path to libloomdoom.so, checking:
//  1. Explicit r.Shim
//  2. LOOM_DOOM_SHIM environment variable (checked in r.Env, then os.Environ)
//  3. Local ./libloomdoom.so if running in repo / dev workspace
//  4. Cached or extracted embedded libloomdoom.so in user cache or temp directory
func EnsureShimPath(r Runner) (string, error) {
	// 1. Explicit r.Shim
	if r.Shim != "" {
		abs, err := filepath.Abs(r.Shim)
		if err != nil {
			return "", fmt.Errorf("resolve capture shim: %w", err)
		}
		if _, err := os.Stat(abs); err != nil {
			return "", fmt.Errorf("capture shim (run make doom-shim): %w", err)
		}
		return abs, nil
	}

	// 2. LOOM_DOOM_SHIM environment variable
	if envShim := getShimEnv(r.Env); envShim != "" {
		abs, err := filepath.Abs(envShim)
		if err != nil {
			return "", fmt.Errorf("resolve capture shim: %w", err)
		}
		if _, err := os.Stat(abs); err != nil {
			return "", fmt.Errorf("capture shim (run make doom-shim): %w", err)
		}
		return abs, nil
	}

	// 3. Local ./libloomdoom.so if running in repo / dev workspace
	if info, err := os.Stat("libloomdoom.so"); err == nil && !info.IsDir() {
		abs, err := filepath.Abs("libloomdoom.so")
		if err == nil {
			return abs, nil
		}
	}

	// 4. Extract embedded libloomdoom.so
	return extractEmbeddedShim()
}

func (r Runner) ensureShimPath() (string, error) {
	return EnsureShimPath(r)
}

func getShimEnv(env []string) string {
	val := ""
	found := false
	for _, item := range env {
		if k, v, ok := strings.Cut(item, "="); ok && k == "LOOM_DOOM_SHIM" {
			val = v
			found = true
		}
	}
	if found {
		return val
	}
	return os.Getenv("LOOM_DOOM_SHIM")
}

func extractEmbeddedShim() (string, error) {
	if len(embeddedShim) == 0 {
		return "", fmt.Errorf("capture shim (run make doom-shim): no embedded shim available")
	}

	// Try $XDG_CACHE_HOME/loom-doom/libloomdoom.so or ~/.cache/loom-doom/libloomdoom.so
	if cacheDir, err := os.UserCacheDir(); err == nil && cacheDir != "" {
		shimPath := filepath.Join(cacheDir, "loom-doom", "libloomdoom.so")
		if err := writeEmbeddedShim(shimPath); err == nil {
			return shimPath, nil
		}
	}

	// Fallback to temp directory candidates
	for _, tempSubdir := range []string{"loom-doom", "loom-doom-shim", ""} {
		tempShimPath := filepath.Join(os.TempDir(), tempSubdir, "libloomdoom.so")
		if err := writeEmbeddedShim(tempShimPath); err == nil {
			return tempShimPath, nil
		}
	}

	return "", fmt.Errorf("capture shim (run make doom-shim): extract embedded shim failed")
}

func writeEmbeddedShim(targetPath string) error {
	if isShimUpToDate(targetPath, embeddedShim) {
		return nil
	}

	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	f, err := os.CreateTemp(dir, "libloomdoom-*.tmp")
	if err != nil {
		return err
	}
	tmpName := f.Name()
	defer func() {
		_ = os.Remove(tmpName)
	}()

	if _, err := f.Write(embeddedShim); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Chmod(0755); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}

	return os.Rename(tmpName, targetPath)
}

func isShimUpToDate(path string, data []byte) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	if info.Size() != int64(len(data)) {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return false
	}
	existingHash := hasher.Sum(nil)
	dataHash := sha256.Sum256(data)
	return bytes.Equal(existingHash, dataHash[:])
}
