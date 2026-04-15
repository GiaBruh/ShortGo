package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// mount sets up and returns the HTTP router with middleware stack and routes
func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	// middlewares
	r.Use(middleware.RequestID)                 // generates unique request IDs for tracking and rate limiting
	r.Use(middleware.RealIP)                    // extracts the client's real IP from headers for accurate logging and rate limiting
	r.Use(middleware.Logger)                    // logs HTTP requests and responses for debugging and monitoring
	r.Use(middleware.Recoverer)                 // recovers from panics and logs them instead of crashing the server
	r.Use(middleware.Timeout(60 * time.Second)) // sets a 60-second timeout for all requests to prevent hanging connections

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome"))
	})

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Good!"))
	})

	return r
}

// run starts the HTTP server and listens on the configured address
func (app *application) run(h http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	log.Printf("Server has started at%s", app.config.addr)

	return srv.ListenAndServe()
}

type application struct {
	config config
}

type config struct {
	addr string
	db   dbConfig
}

type dbConfig struct {
	dsn string
}
