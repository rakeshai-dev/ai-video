package middleware

import (
	"bytes"
	"database/sql"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/rakeshai-dev/ai-video/apps/api/internal/security"
)

var (
	idemInFlightMu sync.Mutex
	idemInFlight   = map[string]bool{}
)

type bodyCaptureWriter struct {
	http.ResponseWriter
	status int
	buf    bytes.Buffer
}

func (w *bodyCaptureWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *bodyCaptureWriter) Write(p []byte) (int, error) {
	if w.buf.Len() < 128*1024 {
		_, _ = w.buf.Write(p)
	}
	return w.ResponseWriter.Write(p)
}

// Idempotent caches 2xx/4xx responses for 24 hours keyed by (user_id, method, path, Idempotency-Key),
// guaranteeing safe client retries on credit deductions and social video publishes.
func Idempotent(conn *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rawKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
			if rawKey == "" {
				next.ServeHTTP(w, r)
				return
			}
			if len(rawKey) > 128 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"Idempotency-Key must be <= 128 characters."}`))
				return
			}

			u := UserFromContext(r.Context())
			if u == nil {
				next.ServeHTTP(w, r)
				return
			}

			keyHash := security.SHA256Hex(u.ID + "|" + r.Method + "|" + r.URL.Path + "|" + rawKey)
			nowIso := time.Now().UTC().Format(time.RFC3339Nano)

			var cachedStatus int
			var cachedBody, expiresAt string
			err := conn.QueryRow(`
				SELECT status_code, response_body, expires_at
				FROM idempotency_keys
				WHERE key_hash = ? AND user_id = ?
				LIMIT 1`, keyHash, u.ID).Scan(&cachedStatus, &cachedBody, &expiresAt)
			if err == nil && expiresAt > nowIso {
				Metrics.IdempotencyReplays.Add(1)
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.Header().Set("X-Idempotency-Replayed", "true")
				w.WriteHeader(cachedStatus)
				_, _ = w.Write([]byte(cachedBody))
				return
			}

			// Guard against concurrent in-flight requests sharing the same Idempotency-Key
			idemInFlightMu.Lock()
			if idemInFlight[keyHash] {
				idemInFlightMu.Unlock()
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(`{"error":"A request with this Idempotency-Key is already in progress."}`))
				return
			}
			idemInFlight[keyHash] = true
			idemInFlightMu.Unlock()
			defer func() {
				idemInFlightMu.Lock()
				delete(idemInFlight, keyHash)
				idemInFlightMu.Unlock()
			}()

			cw := &bodyCaptureWriter{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(cw, r)

			// Persist successful or client-error deterministic outcomes (never cache 5xx transient errors)
			if cw.status >= 200 && cw.status < 500 {
				expIso := time.Now().UTC().Add(24 * time.Hour).Format(time.RFC3339Nano)
				_, _ = conn.Exec(`
					INSERT OR REPLACE INTO idempotency_keys (key_hash, user_id, method, path, status_code, response_body, expires_at, created_at)
					VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
					keyHash, u.ID, r.Method, r.URL.Path, cw.status, cw.buf.String(), expIso, nowIso,
				)
			}
		})
	}
}
