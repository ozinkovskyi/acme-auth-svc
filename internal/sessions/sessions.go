package sessions

import (
	"net/http"

	"github.com/gorilla/mux"
)

// In-memory session store. Production uses Redis with TTL.
var revoked = map[string]bool{}

// RevokeHandler invalidates a session — used by logout flow.
// Once revoked, any refresh-token rotation using this session returns 401.
func RevokeHandler(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	revoked[id] = true
	w.WriteHeader(http.StatusNoContent)
}

// IsRevoked is called by oauth.refreshToken to check if the underlying
// session is still valid. Public so other packages can probe.
func IsRevoked(sessionID string) bool {
	return revoked[sessionID]
}
