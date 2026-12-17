package server_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/adrg/xdg"
	"github.com/amalagaura/dfc-ui/internal/config"
	"github.com/amalagaura/dfc-ui/internal/server"
	"github.com/amalagaura/dfc-ui/internal/xdgsetup"
)

func TestConvertJSON(t *testing.T) {
	srv := newTestServer(t)
	body := `{"content":"FROM node:20\nRUN apt-get update && apt-get install -y curl\n"}`
	req := httptest.NewRequest(http.MethodPost, "/api/convert", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}

	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("json: %v", err)
	}
	converted, _ := resp["converted"].(string)
	if !strings.Contains(converted, "cgr.dev/") {
		t.Fatalf("expected chainguard FROM, got: %q", converted)
	}
	if !strings.Contains(converted, "apk add") {
		t.Fatalf("expected apk conversion, got: %q", converted)
	}
}

func TestConvertPlainText(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/convert", bytes.NewBufferString("FROM alpine\n"))
	req.Header.Set("Content-Type", "text/plain")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestConvertEmpty(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/convert", strings.NewReader(`{"content":"   "}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHealthAndConfig(t *testing.T) {
	srv := newTestServer(t)
	for _, path := range []string{"/api/health", "/api/config"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status=%d", path, rec.Code)
		}
	}
}

func TestIndex(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	body, _ := io.ReadAll(rec.Body)
	if !bytes.Contains(body, []byte("DFC UI")) {
		t.Fatalf("index missing brand")
	}
}

func TestConvertJSONEmptyHome(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_CACHE_HOME", "")
	xdg.Reload()
	t.Cleanup(func() { xdg.Reload() })
	if err := xdgsetup.EnsureWritableDirs(); err != nil {
		t.Fatalf("xdgsetup: %v", err)
	}
	TestConvertJSON(t)
}

func newTestServer(t *testing.T) *server.Server {
	t.Helper()
	cfg := config.Config{
		ListenAddr:         ":0",
		Org:                "example.com",
		MaxDockerfileBytes: 1 << 20,
	}
	static := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html>DFC UI</html>")},
		"styles.css": &fstest.MapFile{Data: []byte("body{}")},
		"app.js":     &fstest.MapFile{Data: []byte("//")},
	}
	return server.New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), static)
}
