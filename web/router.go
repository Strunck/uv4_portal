package web

import (
	"net/http"
	"time"

	"github.com/Strunck/uv4_portal/state"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// ServeHttp set up all routes of the app
// here I only want a list of my routes
// file handler.go then holds all handler functions beginning with Path
func ServeHttp(s *state.Session) (r *chi.Mux, err error) {
	r = chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/", PathRoot(s))

	// Serve assets files from the "assets" directory
	r.Handle("/assets/*", http.StripPrefix("/assets/", http.FileServer(http.Dir("./assets"))))

	return r, nil
}
