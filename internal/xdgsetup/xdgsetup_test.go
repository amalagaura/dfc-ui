package xdgsetup_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/adrg/xdg"
	"github.com/amalagaura/dfc-ui/internal/xdgsetup"
)

func TestEnsureWritableDirsEmptyHome(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_CACHE_HOME", "")
	xdg.Reload()
	t.Cleanup(func() { xdg.Reload() })

	if err := xdgsetup.EnsureWritableDirs(); err != nil {
		t.Fatalf("EnsureWritableDirs: %v", err)
	}

	if got := os.Getenv("HOME"); got == "" {
		t.Fatal("HOME still empty")
	}
	if got := os.Getenv("XDG_CONFIG_HOME"); got == "" {
		t.Fatal("XDG_CONFIG_HOME still empty")
	}
	if got := os.Getenv("XDG_CACHE_HOME"); got == "" {
		t.Fatal("XDG_CACHE_HOME still empty")
	}
	if xdg.ConfigHome != os.Getenv("XDG_CONFIG_HOME") {
		t.Fatalf("xdg.ConfigHome=%q want %q", xdg.ConfigHome, os.Getenv("XDG_CONFIG_HOME"))
	}

	// Same check DFC performs: ConfigFile must succeed without touching / or /etc.
	path, err := xdg.ConfigFile(filepath.Join("dev.chainguard.dfc", "builtin-mappings.yaml"))
	if err != nil {
		t.Fatalf("xdg.ConfigFile: %v", err)
	}
	rel, err := filepath.Rel(os.Getenv("XDG_CONFIG_HOME"), path)
	if err != nil || strings.HasPrefix(rel, "..") {
		t.Fatalf("ConfigFile path %q not under %q", path, os.Getenv("XDG_CONFIG_HOME"))
	}
}

func TestEnsureWritableDirsPreservesWritable(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "config")
	cache := filepath.Join(dir, "cache")
	home := filepath.Join(dir, "home")
	for _, d := range []string{config, cache, home} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("XDG_CACHE_HOME", cache)
	xdg.Reload()
	t.Cleanup(func() { xdg.Reload() })

	if err := xdgsetup.EnsureWritableDirs(); err != nil {
		t.Fatalf("EnsureWritableDirs: %v", err)
	}
	if os.Getenv("HOME") != home {
		t.Fatalf("HOME changed to %q", os.Getenv("HOME"))
	}
	if os.Getenv("XDG_CONFIG_HOME") != config {
		t.Fatalf("XDG_CONFIG_HOME changed to %q", os.Getenv("XDG_CONFIG_HOME"))
	}
	if os.Getenv("XDG_CACHE_HOME") != cache {
		t.Fatalf("XDG_CACHE_HOME changed to %q", os.Getenv("XDG_CACHE_HOME"))
	}
}
