// Package xdgsetup ensures DFC can resolve its XDG config/cache paths in
// environments where HOME is unset or not writable (containers, serverless).
package xdgsetup

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/adrg/xdg"
)

const baseDirName = "dfc-ui"

// EnsureWritableDirs points HOME / XDG_CONFIG_HOME / XDG_CACHE_HOME at a
// writable location under the process temp dir when the current values would
// force DFC to create paths under / or /etc (which fails for non-root).
func EnsureWritableDirs() error {
	base := filepath.Join(os.TempDir(), baseDirName)
	home := filepath.Join(base, "home")
	configHome := filepath.Join(base, "config")
	cacheHome := filepath.Join(base, "cache")

	for _, dir := range []string{home, configHome, cacheHome} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create writable XDG dir %q: %w", dir, err)
		}
	}

	if needsOverride(os.Getenv("HOME")) {
		if err := os.Setenv("HOME", home); err != nil {
			return fmt.Errorf("set HOME: %w", err)
		}
	}
	if needsOverride(os.Getenv("XDG_CONFIG_HOME")) {
		if err := os.Setenv("XDG_CONFIG_HOME", configHome); err != nil {
			return fmt.Errorf("set XDG_CONFIG_HOME: %w", err)
		}
	}
	if needsOverride(os.Getenv("XDG_CACHE_HOME")) {
		if err := os.Setenv("XDG_CACHE_HOME", cacheHome); err != nil {
			return fmt.Errorf("set XDG_CACHE_HOME: %w", err)
		}
	}

	xdg.Reload()
	return nil
}

func needsOverride(path string) bool {
	if path == "" {
		return true
	}
	cleaned := filepath.Clean(path)
	// Reject roots that produce /.config/... or /etc/xdg/... in locked-down runtimes.
	if cleaned == "/" || cleaned == "/etc" || cleaned == "/etc/xdg" {
		return true
	}
	if err := os.MkdirAll(path, 0o755); err != nil {
		return true
	}
	f, err := os.CreateTemp(path, ".xdg-write-*")
	if err != nil {
		return true
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return false
}
