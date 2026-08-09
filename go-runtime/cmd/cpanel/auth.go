// OVAV cPanel v5.0 — Auth handlers (JWT RS256).
//
// POST /api/v1/auth/login   — Authenticate, return JWT
// GET  /api/v1/auth/session  — Return active session info
//
// RS256 JWT using crypto/rsa + crypto/sha256. Stdlib only.
// Keys auto-generated on first run. Stored in .ovav/runtime/cpanel_jwt.*

package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ── OVAV Session integration ──────────────────────────────────────────────────

// OVAVSession mirrors the CLI session struct for token validation.
type OVAVSession struct {
	VaultKeyHash string `json:"vault_key_hash"`
	MachineID    string `json:"machine_id"`
	CreatedAt    string `json:"created_at"`
	IdentityID   string `json:"identity_id,omitempty"`
	Role         string `json:"role,omitempty"`
	Level        int    `json:"level,omitempty"`
	Name         string `json:"name,omitempty"`
}

// loadOVAVSession reads the active OVAV Systems session from disk.
func loadOVAVSession() (OVAVSession, bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		return OVAVSession{}, false
	}
	sessionPath := filepath.Join(home, ".local", "share", "ovav", "session")
	data, err := os.ReadFile(sessionPath)
	if err != nil {
		return OVAVSession{}, false
	}
	var s OVAVSession
	if err := json.Unmarshal(data, &s); err != nil {
		return OVAVSession{}, false
	}
	// Verify session is not expired (24h TTL)
	if s.CreatedAt != "" {
		created, err := time.Parse(time.RFC3339, s.CreatedAt)
		if err == nil && time.Since(created) > 24*time.Hour {
			return OVAVSession{}, false
		}
	}
	return s, true
}

// ── JWT key management ────────────────────────────────────────────────────────

var (
	jwtPrivateKey *rsa.PrivateKey
	jwtKeyLock    sync.RWMutex
	jwtSessions   = make(map[string]sessionInfo)
	jwtSessLock   sync.RWMutex
)

type sessionInfo struct {
	Token     string    `json:"token"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

func initJWT() error {
	jwtKeyLock.Lock()
	defer jwtKeyLock.Unlock()

	if jwtPrivateKey != nil {
		return nil
	}

	keyPath := filepath.Join(RepoRoot, ".ovav", "runtime", "cpanel_jwt.key")

	// Try to load existing key
	if keyData, err := os.ReadFile(keyPath); err == nil {
		block, _ := pem.Decode(keyData)
		if block != nil {
			key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
			if err == nil {
				if rsaKey, ok := key.(*rsa.PrivateKey); ok {
					jwtPrivateKey = rsaKey
					startSessionCleanup()
					return nil
				}
			}
		}
	}

	// Generate new key pair
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return err
	}

	// Save private key
	privBytes, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return err
	}
	privPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privBytes,
	})
	os.MkdirAll(filepath.Dir(keyPath), 0700)
	if err := os.WriteFile(keyPath, privPEM, 0600); err != nil {
		return err
	}

	// Save public key
	pubPath := filepath.Join(RepoRoot, ".ovav", "runtime", "cpanel_jwt.pub")
	pubBytes, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return err
	}
	pubPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubBytes,
	})
	os.WriteFile(pubPath, pubPEM, 0644)

	jwtPrivateKey = key
	startSessionCleanup()
	return nil
}

// startSessionCleanup launches a background goroutine that removes expired
// sessions every hour, preventing unbounded memory growth.
func startSessionCleanup() {
	go func() {
		for {
			time.Sleep(1 * time.Hour)
			jwtSessLock.Lock()
			now := time.Now()
			for token, sess := range jwtSessions {
				if now.After(sess.ExpiresAt) {
					delete(jwtSessions, token)
				}
			}
			jwtSessLock.Unlock()
		}
	}()
}

// ── JWT encode/decode ─────────────────────────────────────────────────────────

type jwtClaims struct {
	Sub  string `json:"sub"`
	Role string `json:"role"`
	Iat  int64  `json:"iat"`
	Exp  int64  `json:"exp"`
}

func base64urlEncode(data []byte) string {
	return strings.TrimRight(base64.URLEncoding.EncodeToString(data), "=")
}

func base64urlDecode(s string) ([]byte, error) {
	switch len(s) % 4 {
	case 2:
		s += "=="
	case 3:
		s += "="
	}
	return base64.URLEncoding.DecodeString(s)
}

func signJWT(claims jwtClaims) (string, error) {
	header := map[string]string{"alg": "RS256", "typ": "JWT"}
	headerJSON, _ := json.Marshal(header)
	claimsJSON, _ := json.Marshal(claims)

	headerB64 := base64urlEncode(headerJSON)
	claimsB64 := base64urlEncode(claimsJSON)

	signingInput := headerB64 + "." + claimsB64
	hashed := sha256.Sum256([]byte(signingInput))

	jwtKeyLock.RLock()
	key := jwtPrivateKey
	jwtKeyLock.RUnlock()

	if key == nil {
		return "", &authError{"JWT not initialized"}
	}

	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, hashed[:])
	if err != nil {
		return "", err
	}

	sigB64 := base64urlEncode(signature)
	return signingInput + "." + sigB64, nil
}

func verifyJWT(token string) (*jwtClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, &authError{"invalid token format"}
	}

	claimsJSON, err := base64urlDecode(parts[1])
	if err != nil {
		return nil, &authError{"invalid token encoding"}
	}
	var claims jwtClaims
	if err := json.Unmarshal(claimsJSON, &claims); err != nil {
		return nil, &authError{"invalid token claims"}
	}

	if time.Now().Unix() > claims.Exp {
		return nil, &authError{"token expired"}
	}

	signingInput := parts[0] + "." + parts[1]
	hashed := sha256.Sum256([]byte(signingInput))
	signature, err := base64urlDecode(parts[2])
	if err != nil {
		return nil, &authError{"invalid signature encoding"}
	}

	jwtKeyLock.RLock()
	pubKey := &jwtPrivateKey.PublicKey
	jwtKeyLock.RUnlock()

	if err := rsa.VerifyPKCS1v15(pubKey, crypto.SHA256, hashed[:], signature); err != nil {
		return nil, &authError{"invalid signature"}
	}

	return &claims, nil
}

type authError struct{ msg string }

func (e *authError) Error() string { return e.msg }

// ── Rate limiting ─────────────────────────────────────────────────────────────

var (
	rateLimitStore   = make(map[string]*rateLimiter)
	rateLimitStoreMu sync.Mutex
)

type rateLimiter struct {
	attempts int
	resetAt  time.Time
}

// checkRateLimit returns true if the request should be allowed.
// Allows 5 attempts per minute per IP.
func checkRateLimit(ip string) bool {
	rateLimitStoreMu.Lock()
	defer rateLimitStoreMu.Unlock()

	now := time.Now()
	rl, ok := rateLimitStore[ip]
	if !ok || now.After(rl.resetAt) {
		rateLimitStore[ip] = &rateLimiter{attempts: 1, resetAt: now.Add(time.Minute)}
		return true
	}
	if rl.attempts >= 5 {
		return false
	}
	rl.attempts++
	return true
}

// ResetRateLimiterForTesting clears the rate limiter store.
// Must be called between test runs when using -count=N to prevent
// state leakage across iterations (FLAKY-01).
func ResetRateLimiterForTesting() {
	rateLimitStoreMu.Lock()
	defer rateLimitStoreMu.Unlock()
	rateLimitStore = make(map[string]*rateLimiter)
}

func handleAuthLogin(w http.ResponseWriter, r *http.Request) {
	// Rate limiting: 5 attempts per minute per IP
	ip := r.RemoteAddr
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		ip = strings.Split(fwd, ",")[0]
	}
	if !checkRateLimit(strings.TrimSpace(ip)) {
		sendError(w, "too many attempts — try again in 1 minute", http.StatusTooManyRequests)
		return
	}

	if err := initJWT(); err != nil {
		sendError(w, "JWT init failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var body struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		sendError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Enforce minimum token length for brute-force resistance.
	if len(body.Token) < 32 {
		sendError(w, "token must be at least 32 characters", http.StatusUnauthorized)
		return
	}

	// Validate token against OVAV Systems session.
	// Token must match the vault_key_hash from an active session.
	sess, ok := loadOVAVSession()
	if !ok {
		sendError(w, "no active OVAV session — run 'ovav login' first", http.StatusUnauthorized)
		return
	}
	if !strings.EqualFold(body.Token, sess.VaultKeyHash) {
		sendError(w, "invalid token", http.StatusUnauthorized)
		return
	}

	// Role from session — never from token prefix
	role := sess.Role
	if role == "" {
		role = "operator"
	}

	now := time.Now()
	claims := jwtClaims{
		Sub:  "cpanel-user",
		Role: role,
		Iat:  now.Unix(),
		Exp:  now.Add(24 * time.Hour).Unix(),
	}

	token, err := signJWT(claims)
	if err != nil {
		sendError(w, "JWT signing failed", http.StatusInternalServerError)
		return
	}

	jwtSessLock.Lock()
	jwtSessions[token] = sessionInfo{
		Token:     token,
		Role:      role,
		CreatedAt: now,
		ExpiresAt: now.Add(24 * time.Hour),
	}
	jwtSessLock.Unlock()

	sendOK(w, map[string]interface{}{
		"token":      token,
		"role":       role,
		"expires_at": claims.Exp,
		"token_type": "Bearer",
	})
}

func handleAuthSession(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	token := strings.TrimPrefix(authHeader, "Bearer ")

	if token == "" || token == authHeader {
		sendError(w, "no token provided", http.StatusUnauthorized)
		return
	}

	claims, err := verifyJWT(token)
	if err != nil {
		sendError(w, err.Error(), http.StatusUnauthorized)
		return
	}

	jwtSessLock.RLock()
	_, ok := jwtSessions[token]
	jwtSessLock.RUnlock()

	if !ok {
		sendError(w, "session not found", http.StatusUnauthorized)
		return
	}

	sendOK(w, map[string]interface{}{
		"valid":      true,
		"role":       claims.Role,
		"sub":        claims.Sub,
		"expires_at": claims.Exp,
	})
}
