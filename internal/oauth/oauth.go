package oauth

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Authorization codes are short-lived (1 minute) and single-use.
const codeTTL = 1 * time.Minute

// Access tokens are 15 minutes; refresh tokens are 30 days (with rotation).
const accessTTL = 15 * time.Minute
const refreshTTL = 30 * 24 * time.Hour

// authCodes stores PKCE-bound authorization codes in memory. Production
// uses Redis; this stub is here so the file compiles.
var authCodes = map[string]authCode{}

type authCode struct {
	UserID        string
	ClientID      string
	CodeChallenge string
	ExpiresAt     time.Time
}

// AuthorizeHandler begins the OAuth2 authorization-code-with-PKCE flow.
// In production this renders a login page; here it just stubs to a code.
func AuthorizeHandler(w http.ResponseWriter, r *http.Request) {
	clientID := r.URL.Query().Get("client_id")
	redirectURI := r.URL.Query().Get("redirect_uri")
	state := r.URL.Query().Get("state")
	challenge := r.URL.Query().Get("code_challenge")

	if clientID == "" || redirectURI == "" || state == "" || challenge == "" {
		http.Error(w, "missing required params", http.StatusBadRequest)
		return
	}

	code := uuid.NewString()
	authCodes[code] = authCode{
		UserID:        "user_stub", // would come from session in real impl
		ClientID:      clientID,
		CodeChallenge: challenge,
		ExpiresAt:     time.Now().Add(codeTTL),
	}

	http.Redirect(w, r, redirectURI+"?code="+code+"&state="+state, http.StatusFound)
}

// TokenHandler exchanges an authorization code (or refresh token) for tokens.
func TokenHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	grantType := r.FormValue("grant_type")

	switch grantType {
	case "authorization_code":
		exchangeCode(w, r)
	case "refresh_token":
		refreshToken(w, r)
	default:
		http.Error(w, "unsupported grant_type", http.StatusBadRequest)
	}
}

func exchangeCode(w http.ResponseWriter, r *http.Request) {
	code := r.FormValue("code")
	verifier := r.FormValue("code_verifier")

	stored, ok := authCodes[code]
	if !ok || time.Now().After(stored.ExpiresAt) {
		http.Error(w, "invalid_grant", http.StatusBadRequest)
		return
	}

	// PKCE verification — sha256(verifier) must equal challenge.
	hash := sha256.Sum256([]byte(verifier))
	expected := base64.RawURLEncoding.EncodeToString(hash[:])
	if expected != stored.CodeChallenge {
		http.Error(w, "invalid_grant", http.StatusBadRequest)
		return
	}

	delete(authCodes, code)
	issueTokens(w, stored.UserID)
}

func refreshToken(w http.ResponseWriter, r *http.Request) {
	// Stub — real implementation looks up the refresh token in Redis,
	// rotates it, and issues a new access token.
	refresh := r.FormValue("refresh_token")
	if refresh == "" {
		http.Error(w, "invalid_grant", http.StatusBadRequest)
		return
	}
	issueTokens(w, "user_stub")
}

func issueTokens(w http.ResponseWriter, userID string) {
	claims := jwt.MapClaims{
		"sub": userID,
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(accessTTL).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte("dev-only-secret-do-not-use-in-prod"))
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	resp := map[string]interface{}{
		"access_token":  signed,
		"token_type":    "Bearer",
		"expires_in":    int(accessTTL.Seconds()),
		"refresh_token": uuid.NewString(),
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
