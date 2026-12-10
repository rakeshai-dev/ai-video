package middleware

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/rakeshai-dev/ai-video/apps/api/internal/security"
)

const SessionCookieName = "animora_session"

type contextKey string

const (
	userContextKey  contextKey = "authenticated_user"
	tokenContextKey contextKey = "raw_session_token"
)

type AuthenticatedUser struct {
	ID                 string  `json:"id"`
	Email              string  `json:"email"`
	FullName           string  `json:"fullName"`
	EmailVerified      bool    `json:"emailVerified"`
	PlanTier           string  `json:"planTier"`
	CreditsBalance     int     `json:"creditsBalance"`
	WorkspaceSlug      string  `json:"workspaceSlug"`
	Timezone           string  `json:"timezone"`
	Niche              string  `json:"niche"`
	InstagramHandle    *string `json:"instagramHandle"`
	InstagramConnected bool    `json:"instagramConnected"`
}

func UserFromContext(ctx context.Context) *AuthenticatedUser {
	u, _ := ctx.Value(userContextKey).(*AuthenticatedUser)
	return u
}

func RawSessionTokenFromContext(ctx context.Context) string {
	t, _ := ctx.Value(tokenContextKey).(string)
	return t
}

func ResolveAuthenticatedUser(conn *sql.DB, r *http.Request) (*AuthenticatedUser, string) {
	nowIso := time.Now().UTC().Format(time.RFC3339Nano)

	// 1. Check HttpOnly Session Cookie
	if c, err := r.Cookie(SessionCookieName); err == nil && strings.TrimSpace(c.Value) != "" {
		rawToken := strings.TrimSpace(c.Value)
		tokenHash := security.SHA256Hex(rawToken)

		var u AuthenticatedUser
		var emailVerified int
		var expiresAt string
		var slug sql.NullString
		var igHandle, igStatus, igExpires sql.NullString

		err := conn.QueryRow(`
			SELECT u.id, u.email, u.full_name, u.email_verified, u.plan_tier,
			       u.credits_balance, u.workspace_slug, u.timezone, u.niche,
			       s.expires_at,
			       sa.ig_handle, sa.status, sa.token_expires_at
			FROM sessions s
			JOIN users u ON u.id = s.user_id
			LEFT JOIN social_accounts sa ON sa.user_id = u.id AND sa.platform = 'instagram' AND sa.status = 'active'
			WHERE s.token_hash = ?
			LIMIT 1`, tokenHash).Scan(
			&u.ID, &u.Email, &u.FullName, &emailVerified, &u.PlanTier,
			&u.CreditsBalance, &slug, &u.Timezone, &u.Niche,
			&expiresAt, &igHandle, &igStatus, &igExpires,
		)
		if err == nil {
			if expiresAt < nowIso {
				_, _ = conn.Exec("DELETE FROM sessions WHERE token_hash = ?", tokenHash)
				return nil, ""
			}
			u.EmailVerified = emailVerified != 0
			if slug.Valid && slug.String != "" {
				u.WorkspaceSlug = slug.String
			} else {
				u.WorkspaceSlug = u.ID
			}
			if igHandle.Valid && igHandle.String != "" {
				h := igHandle.String
				u.InstagramHandle = &h
			}
			u.InstagramConnected = igStatus.String == "active" && (!igExpires.Valid || igExpires.String == "" || igExpires.String > nowIso)
			return &u, rawToken
		}
	}

	// 2. Check Headless Bearer API Key (`Authorization: Bearer ak_live_...`)
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		rawKey := strings.TrimSpace(authHeader[7:])
		if strings.HasPrefix(rawKey, "ak_live_") {
			keyHash := security.SHA256Hex(rawKey)
			var u AuthenticatedUser
			var emailVerified int
			var slug, igHandle, igStatus, igExpires sql.NullString

			err := conn.QueryRow(`
				SELECT u.id, u.email, u.full_name, u.email_verified, u.plan_tier,
				       u.credits_balance, u.workspace_slug, u.timezone, u.niche,
				       sa.ig_handle, sa.status, sa.token_expires_at
				FROM user_account_vault v
				JOIN users u ON u.id = v.user_id
				LEFT JOIN social_accounts sa ON sa.user_id = u.id AND sa.platform = 'instagram' AND sa.status = 'active'
				WHERE v.api_key_hash = ?
				LIMIT 1`, keyHash).Scan(
				&u.ID, &u.Email, &u.FullName, &emailVerified, &u.PlanTier,
				&u.CreditsBalance, &slug, &u.Timezone, &u.Niche,
				&igHandle, &igStatus, &igExpires,
			)
			if err == nil {
				u.EmailVerified = emailVerified != 0
				if slug.Valid && slug.String != "" {
					u.WorkspaceSlug = slug.String
				} else {
					u.WorkspaceSlug = u.ID
				}
				if igHandle.Valid && igHandle.String != "" {
					h := igHandle.String
					u.InstagramHandle = &h
				}
				u.InstagramConnected = igStatus.String == "active" && (!igExpires.Valid || igExpires.String == "" || igExpires.String > nowIso)
				return &u, ""
			}
		}
	}

	return nil, ""
}

func RequireAuth(conn *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, rawToken := ResolveAuthenticatedUser(conn, r)
			if u == nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": "Unauthorized"})
				return
			}
			ctx := context.WithValue(r.Context(), userContextKey, u)
			ctx = context.WithValue(ctx, tokenContextKey, rawToken)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
