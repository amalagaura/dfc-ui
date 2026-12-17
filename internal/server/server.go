package server

import (
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/amalagaura/dfc-ui/internal/config"
	"github.com/chainguard-dev/dfc/pkg/dfc"
)

const maxMemory = 8 << 20 // multipart memory

// Server is the HTTP front-end for DFC conversion.
type Server struct {
	cfg      config.Config
	log      *slog.Logger
	staticFS fs.FS
	mux      *http.ServeMux
}

// New constructs a Server that serves the embedded UI and conversion API.
func New(cfg config.Config, log *slog.Logger, staticFS fs.FS) *Server {
	if log == nil {
		log = slog.Default()
	}
	s := &Server{
		cfg:      cfg,
		log:      log,
		staticFS: staticFS,
		mux:      http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) routes() {
	fileServer := http.FileServerFS(s.staticFS)
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/config", s.handleConfig)
	s.mux.HandleFunc("POST /api/convert", s.handleConvert)
	s.mux.HandleFunc("GET /{$}", s.handleIndex)
	s.mux.Handle("GET /static/", http.StripPrefix("/static/", fileServer))
}

// Handler returns the root HTTP handler.
func (s *Server) Handler() http.Handler {
	return s.withMiddleware(s.mux)
}

func (s *Server) withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := &statusWriter{ResponseWriter: w, code: http.StatusOK}
		next.ServeHTTP(ww, r)
		s.log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.code,
			"dur_ms", time.Since(start).Milliseconds(),
		)
	})
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	raw, err := fs.ReadFile(s.staticFS, "index.html")
	if err != nil {
		http.Error(w, "UI not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(raw)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleConfig(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.cfg.Public())
}

type convertRequest struct {
	Content  string `json:"content"`
	Filename string `json:"filename,omitempty"`
}

type convertResponse struct {
	Original  string                `json:"original"`
	Converted string                `json:"converted"`
	Filename  string                `json:"filename,omitempty"`
	Lines     []*dfc.DockerfileLine `json:"lines,omitempty"`
}

func (s *Server) handleConvert(w http.ResponseWriter, r *http.Request) {
	content, filename, err := s.readDockerfile(w, r)
	if err != nil {
		writeError(w, err)
		return
	}
	content = strings.ReplaceAll(content, "\r\n", "\n")
	if strings.TrimSpace(content) == "" {
		writeError(w, badRequest("Dockerfile content is empty"))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	parsed, err := dfc.ParseDockerfile(ctx, []byte(content))
	if err != nil {
		writeError(w, badRequest("failed to parse Dockerfile: "+err.Error()))
		return
	}

	converted, err := parsed.Convert(ctx, s.cfg.Options())
	if err != nil {
		writeError(w, badRequest("conversion failed: "+err.Error()))
		return
	}

	writeJSON(w, http.StatusOK, convertResponse{
		Original:  content,
		Converted: converted.String(),
		Filename:  filename,
		Lines:     converted.Lines,
	})
}

func (s *Server) readDockerfile(w http.ResponseWriter, r *http.Request) (content string, filename string, err error) {
	ct := r.Header.Get("Content-Type")

	switch {
	case strings.HasPrefix(ct, "application/json"):
		limited := http.MaxBytesReader(w, r.Body, s.cfg.MaxDockerfileBytes+1024)
		defer limited.Close()
		var req convertRequest
		dec := json.NewDecoder(limited)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			if isMaxBytes(err) {
				return "", "", tooLarge(s.cfg.MaxDockerfileBytes)
			}
			return "", "", badRequest("invalid JSON body: " + err.Error())
		}
		if int64(len(req.Content)) > s.cfg.MaxDockerfileBytes {
			return "", "", tooLarge(s.cfg.MaxDockerfileBytes)
		}
		return req.Content, req.Filename, nil

	case strings.HasPrefix(ct, "multipart/form-data"):
		r.Body = http.MaxBytesReader(w, r.Body, s.cfg.MaxDockerfileBytes+maxMemory)
		if err := r.ParseMultipartForm(maxMemory); err != nil {
			if isMaxBytes(err) {
				return "", "", tooLarge(s.cfg.MaxDockerfileBytes)
			}
			return "", "", badRequest("invalid multipart form: " + err.Error())
		}
		file, header, err := r.FormFile("dockerfile")
		if err != nil {
			if text := r.FormValue("content"); text != "" {
				if int64(len(text)) > s.cfg.MaxDockerfileBytes {
					return "", "", tooLarge(s.cfg.MaxDockerfileBytes)
				}
				return text, r.FormValue("filename"), nil
			}
			return "", "", badRequest("expected multipart field \"dockerfile\" or \"content\"")
		}
		defer file.Close()
		raw, err := io.ReadAll(io.LimitReader(file, s.cfg.MaxDockerfileBytes+1))
		if err != nil {
			return "", "", badRequest("failed to read upload: " + err.Error())
		}
		if int64(len(raw)) > s.cfg.MaxDockerfileBytes {
			return "", "", tooLarge(s.cfg.MaxDockerfileBytes)
		}
		name := ""
		if header != nil {
			name = header.Filename
		}
		return string(raw), name, nil

	default:
		limited := http.MaxBytesReader(w, r.Body, s.cfg.MaxDockerfileBytes+1024)
		defer limited.Close()
		raw, err := io.ReadAll(limited)
		if err != nil {
			if isMaxBytes(err) {
				return "", "", tooLarge(s.cfg.MaxDockerfileBytes)
			}
			return "", "", badRequest("failed to read body: " + err.Error())
		}
		return string(raw), "", nil
	}
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (w *statusWriter) WriteHeader(code int) {
	w.code = code
	w.ResponseWriter.WriteHeader(code)
}
