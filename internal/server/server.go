package server

import (
	"errors"
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/maciejparol/goodput/internal/auth"
	"github.com/maciejparol/goodput/internal/clientip"
	"github.com/maciejparol/goodput/internal/history"
	"github.com/maciejparol/goodput/internal/measure"
)

type Server struct {
	History *history.Store
	Auth    *auth.Auth
	Clients *clientip.Resolver
	Measure *measure.Handler
	Page    fs.FS
	Version string
	Log     *slog.Logger
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/measure/download", s.Measure.Download)
	mux.HandleFunc("GET /api/measure/upload", s.Measure.Upload)
	mux.HandleFunc("GET /api/measure/ping", s.Measure.Ping)

	mux.HandleFunc("GET /api/session", s.handle(s.getSession))
	mux.HandleFunc("POST /api/session", s.handle(s.signIn))
	mux.HandleFunc("DELETE /api/session", s.handle(s.signOut))

	mux.HandleFunc("GET /api/results", s.handle(s.listResults))
	mux.HandleFunc("GET /api/results.csv", s.handle(s.exportResults))
	mux.HandleFunc("POST /api/results", s.handle(s.saveResult))
	mux.HandleFunc("GET /api/results/{id}/trace", s.handle(s.getTrace))
	mux.HandleFunc("DELETE /api/results/{id}", s.handle(s.deleteResult))

	mux.HandleFunc("GET /healthz", func(http.ResponseWriter, *http.Request) {})
	mux.Handle("GET /", page(s.Page))

	return securityHeaders(http.NewCrossOriginProtection().Handler(mux))
}

type statusError struct {
	status  int
	message string
}

func (e statusError) Error() string { return e.message }

func (s *Server) handle(handler func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := handler(w, r)
		if err == nil {
			return
		}

		var mistake statusError
		switch {
		case errors.As(err, &mistake):
			http.Error(w, mistake.message, mistake.status)
		case errors.Is(err, history.ErrNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		default:
			s.logFailure(r, err)
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
	}
}

func (s *Server) logFailure(r *http.Request, err error) {
	level := slog.LevelError
	if r.Context().Err() != nil {
		level = slog.LevelDebug
	}
	s.Log.Log(r.Context(), level, "request failed",
		"method", r.Method, "path", r.URL.Path, "error", err)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy",
			"default-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'self'")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Embedder-Policy", "require-corp")
		next.ServeHTTP(w, r)
	})
}

func page(files fs.FS) http.Handler {
	server := http.FileServerFS(files)
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		server.ServeHTTP(w, r)
	})
	mux.HandleFunc("/assets/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		server.ServeHTTP(w, r)
	})
	return mux
}
