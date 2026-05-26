package users

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// User is the canonical user shape. acme-auth-svc owns this table; every
// other service references users by id only.
type User struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	Name          string    `json:"name"`
	EmailVerified bool      `json:"emailVerified"`
	CreatedAt     time.Time `json:"createdAt"`
}

// stubStore stands in for Postgres. Production loads via sqlx + a real
// `users` table — see docs/runbook.md for the schema.
var stubStore = map[string]User{
	"user_stub": {
		ID:            "user_stub",
		Email:         "test@acmeworkflow.example",
		Name:          "Test User",
		EmailVerified: true,
		CreatedAt:     time.Now().Add(-30 * 24 * time.Hour),
	},
}

// GetHandler returns a user by id. Called internally by acme-api-gateway
// when handling `/v1/users/me` (after JWT verification).
func GetHandler(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	user, ok := stubStore[id]
	if !ok {
		http.Error(w, "not_found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}
