package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/ozinkovskyi/acme-auth-svc/internal/oauth"
	"github.com/ozinkovskyi/acme-auth-svc/internal/sessions"
	"github.com/ozinkovskyi/acme-auth-svc/internal/users"
)

func main() {
	r := mux.NewRouter()

	// OAuth2 endpoints
	r.HandleFunc("/oauth/authorize", oauth.AuthorizeHandler).Methods("GET")
	r.HandleFunc("/oauth/token", oauth.TokenHandler).Methods("POST")

	// User profile (internal — called by api-gateway after JWT verify)
	r.HandleFunc("/users/{id}", users.GetHandler).Methods("GET")

	// Session lifecycle
	r.HandleFunc("/sessions/{id}/revoke", sessions.RevokeHandler).Methods("POST")

	// Health probe
	r.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	}).Methods("GET")

	addr := ":4001"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}

	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("acme-auth-svc listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
