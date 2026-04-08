package internal

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

type contextKey string

const userContextKey contextKey = "user"

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func randomToken(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// --- Rate limiter ---

type rateLimiter struct {
	mu      sync.Mutex
	entries map[string][]time.Time
	max     int
	window  time.Duration
}

func newRateLimiter(max int, window time.Duration) *rateLimiter {
	return &rateLimiter{entries: make(map[string][]time.Time), max: max, window: window}
}

func (rl *rateLimiter) allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	cutoff := now.Add(-rl.window)
	var recent []time.Time
	for _, t := range rl.entries[key] {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}
	if len(recent) >= rl.max {
		rl.entries[key] = recent
		return false
	}
	rl.entries[key] = append(recent, now)
	return true
}

var magicLinkLimiter = newRateLimiter(5, 15*time.Minute)

// --- Magic token DB methods ---

func (db *DB) CreateMagicToken(email string) (string, error) {
	token, err := randomToken(32)
	if err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	expiresAt := time.Now().UTC().Add(15 * time.Minute)
	_, err = db.conn.Exec(
		`INSERT INTO magic_tokens (token, email, expires_at) VALUES (?, ?, ?)`,
		token, email, expiresAt,
	)
	if err != nil {
		return "", fmt.Errorf("insert magic token: %w", err)
	}
	return token, nil
}

func (db *DB) ValidateMagicToken(token string) (string, error) {
	result, err := db.conn.Exec(
		`UPDATE magic_tokens SET used = 1 WHERE token = ? AND used = 0 AND expires_at > ?`,
		token, time.Now().UTC(),
	)
	if err != nil {
		return "", fmt.Errorf("validate token: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return "", fmt.Errorf("invalid, expired, or already used token")
	}
	var email string
	err = db.conn.QueryRow(`SELECT email FROM magic_tokens WHERE token = ?`, token).Scan(&email)
	if err != nil {
		return "", fmt.Errorf("fetch token email: %w", err)
	}
	return email, nil
}

func (db *DB) GetOrCreateUser(email string) (int64, error) {
	var id int64
	err := db.conn.QueryRow(`SELECT id FROM users WHERE email = ?`, email).Scan(&id)
	if err == nil {
		return id, nil
	}
	result, err := db.conn.Exec(`INSERT INTO users (email) VALUES (?)`, email)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// --- JWT (HMAC-SHA256, no external deps) ---

func b64Encode(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}

func b64Decode(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(s)
}

func mintJWT(email, secret string) (string, error) {
	header := b64Encode([]byte(`{"alg":"HS256","typ":"JWT"}`))
	now := time.Now().Unix()
	exp := now + 7*24*3600
	payload := b64Encode([]byte(fmt.Sprintf(
		`{"sub":"%s","iat":%d,"exp":%d}`, email, now, exp,
	)))
	sigInput := header + "." + payload
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(sigInput))
	sig := b64Encode(mac.Sum(nil))
	return sigInput + "." + sig, nil
}

func validateJWT(tokenStr, secret string) (string, bool) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return "", false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(parts[0] + "." + parts[1]))
	expectedSig := b64Encode(mac.Sum(nil))
	if !hmac.Equal([]byte(parts[2]), []byte(expectedSig)) {
		return "", false
	}

	payloadBytes, err := b64Decode(parts[1])
	if err != nil {
		return "", false
	}
	var claims struct {
		Sub string `json:"sub"`
		Exp int64  `json:"exp"`
	}
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return "", false
	}
	if time.Now().Unix() > claims.Exp {
		return "", false
	}
	return claims.Sub, true
}

// --- Cookie ---

func setAuthCookie(w http.ResponseWriter, token, baseURL string) {
	secure := true
	if strings.Contains(baseURL, "localhost") {
		secure = false
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "dnd_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   7 * 24 * 3600,
	})
}

// --- Email ---

func sendMagicLinkEmail(to, verifyURL string) error {
	resendKey := os.Getenv("RESEND_API_KEY")
	if resendKey == "" {
		log.Printf("[DEV] Magic link for %s: %s", to, verifyURL)
		return nil
	}

	fromEmail := os.Getenv("RESEND_FROM_EMAIL")
	if fromEmail == "" {
		fromEmail = "noreply@example.com"
	}

	htmlContent := fmt.Sprintf(`<!DOCTYPE html>
<html>
<body style="font-family: Georgia, serif; padding: 20px; background: #0d0d0f; color: #e8e0d4;">
  <h1 style="color: #d4a843;">Enter the Realm</h1>
  <p>Click below to sign in to your D&amp;D Voice DM adventure:</p>
  <a href="%s" style="display: inline-block; background-color: #d4a843; color: #0d0d0f; padding: 12px 24px; text-decoration: none; border-radius: 6px; font-weight: bold;">Sign In</a>
  <p style="margin-top: 20px; color: #9b8e7e; font-size: 14px;">Or copy this link:</p>
  <p style="color: #9b8e7e; font-size: 14px;">%s</p>
</body>
</html>`, verifyURL, verifyURL)

	payload, _ := json.Marshal(map[string]interface{}{
		"from":    fromEmail,
		"to":      []string{to},
		"subject": "Sign in to D&D Voice DM",
		"html":    htmlContent,
	})

	req, err := http.NewRequest("POST", "https://api.resend.com/emails", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+resendKey)

	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return fmt.Errorf("send email: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("resend API error (%d): %s", resp.StatusCode, string(body))
	}
	return nil
}

// --- Auth Middleware ---

func (s *Server) AuthMiddleware(next http.Handler) http.Handler {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-me"
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		// Static files and Next.js pages — skip auth
		if !strings.HasPrefix(path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}

		// Auth endpoints — skip
		if strings.HasPrefix(path, "/api/auth/") {
			next.ServeHTTP(w, r)
			return
		}

		// Rules endpoints — public
		if strings.HasPrefix(path, "/api/rules/") {
			next.ServeHTTP(w, r)
			return
		}

		// All other API routes require auth
		cookie, err := r.Cookie("dnd_token")
		if err != nil || cookie.Value == "" {
			writeError(w, 401, "authentication required")
			return
		}

		email, valid := validateJWT(cookie.Value, secret)
		if !valid {
			writeError(w, 401, "invalid or expired token")
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, email)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// UserFromContext extracts the authenticated email from request context.
func UserFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(userContextKey).(string); ok {
		return v
	}
	return ""
}
