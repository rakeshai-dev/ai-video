package handlers

import (
	"database/sql"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/rakeshai-dev/ai-video/apps/api/internal/middleware"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/security"
)

const (
	maxLoginAttempts = 5
	maxOTPAttempts   = 5
	lockoutDuration  = 15 * time.Minute
)

var (
	reEmail    = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	reIGHandle = regexp.MustCompile(`^@[A-Za-z0-9._]{2,30}$`)
	reSixDigit = regexp.MustCompile(`^\d{6}$`)
	reSlugChar = regexp.MustCompile(`[^a-z0-9]+`)
)

func (s *Server) createSession(userID, deviceLabel, ipAddr string, ttlDays int) (string, time.Time, error) {
	rawToken, err := security.RandomHex(32)
	if err != nil {
		return "", time.Time{}, err
	}
	sesHex, err := security.RandomHex(10)
	if err != nil {
		return "", time.Time{}, err
	}
	tokenHash := security.SHA256Hex(rawToken)
	now := time.Now().UTC()
	exp := now.Add(time.Duration(ttlDays) * 24 * time.Hour)

	if deviceLabel == "" {
		deviceLabel = "Web Browser"
	}
	if len(deviceLabel) > 64 {
		deviceLabel = deviceLabel[:64]
	}
	if ipAddr == "" {
		ipAddr = "127.0.0.1"
	}

	_, err = s.DB.Exec(`
		INSERT INTO sessions (id, user_id, token_hash, device_label, ip_address, expires_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		"ses_"+sesHex, userID, tokenHash, deviceLabel, ipAddr, exp.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano),
	)
	return rawToken, exp, err
}

func (s *Server) setSessionCookie(w http.ResponseWriter, rawToken string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    rawToken,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   strings.HasPrefix(strings.ToLower(s.Cfg.AppURL), "https://"),
	})
}

func (s *Server) clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(middleware.SessionCookieName); err == nil && c.Value != "" {
		_, _ = s.DB.Exec("DELETE FROM sessions WHERE token_hash = ?", security.SHA256Hex(c.Value))
	}
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) HandleSignup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		FullName        string `json:"fullName"`
		Email           string `json:"email"`
		InstagramHandle string `json:"instagramHandle"`
		Niche           string `json:"niche"`
		Password        string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid registration payload.")
		return
	}

	fullName := strings.TrimSpace(body.FullName)
	email := strings.ToLower(strings.TrimSpace(body.Email))
	igHandle := strings.TrimSpace(body.InstagramHandle)
	niche := strings.TrimSpace(body.Niche)
	if niche == "" {
		niche = "STEM & Science"
	}

	fieldErrors := map[string]string{}
	if len(fullName) < 2 {
		fieldErrors["fullName"] = "Please enter your creator or channel name (min 2 chars)."
	}
	if !reEmail.MatchString(email) {
		fieldErrors["email"] = "Please enter a valid work email address."
	}
	if igHandle != "" && !reIGHandle.MatchString(igHandle) {
		fieldErrors["instagramHandle"] = "Handle must start with @ and contain no spaces or illegal symbols."
	}
	if len(fieldErrors) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error":       "Please fix the highlighted fields below.",
			"fieldErrors": fieldErrors,
		})
		return
	}

	strength := security.ValidatePasswordStrength(body.Password)
	if !strength.Valid {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "Password does not meet security requirements.",
			"fieldErrors": map[string]string{
				"password": "Must include 12+ characters, 1 uppercase letter, 1 number & 1 symbol.",
			},
			"strength": strength,
		})
		return
	}

	var existingID string
	if err := s.DB.QueryRow("SELECT id FROM users WHERE email = ?", email).Scan(&existingID); err == nil {
		writeJSON(w, http.StatusConflict, map[string]any{
			"code":  "EMAIL_CONFLICT",
			"error": fmt.Sprintf("Email %s is already assigned to an existing workspace.", email),
			"fieldErrors": map[string]string{
				"email": "Email address is already in use by another workspace tenant.",
			},
		})
		return
	}

	uHex, _ := security.RandomHex(8)
	userID := "usr_" + uHex
	hash, salt, err := security.HashPassword(body.Password, "")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to hash password.")
		return
	}

	otpCode := security.GenerateOTPCode()
	now := time.Now().UTC()
	nowIso := now.Format(time.RFC3339Nano)
	otpExpiresAt := now.Add(10 * time.Minute).Format(time.RFC3339Nano)
	emailConfigured := s.isEmailConfigured()
	autoVerify := !emailConfigured && strings.EqualFold(s.Cfg.Env, "production")
	initialVerified := 0
	var storedOTP any = otpCode
	var storedOTPExp any = otpExpiresAt
	if autoVerify {
		initialVerified = 1
		storedOTP = nil
		storedOTPExp = nil
	}

	baseSlug := strings.Trim(reSlugChar.ReplaceAllString(strings.ToLower(fullName), "-"), "-")
	if len(baseSlug) > 24 {
		baseSlug = baseSlug[:24]
	}
	if baseSlug == "" {
		baseSlug = "studio"
	}
	slugRand, _ := security.RandomHex(2)
	workspaceSlug := fmt.Sprintf("%s-%s", baseSlug, slugRand)
	handleClean := igHandle
	if handleClean == "" {
		handleClean = "@" + strings.ReplaceAll(workspaceSlug, "-", "_")
	}
	txHex, _ := security.RandomHex(6)

	tx, err := s.DB.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Database transaction failed.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`
		INSERT INTO users (
			id, email, full_name, password_hash, password_salt,
			email_verified, otp_code, otp_expires_at, otp_attempts,
			plan_tier, credits_balance, workspace_slug, timezone, niche, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0, 'starter_free', 15, ?, 'Asia/Kolkata', ?, ?, ?)`,
		userID, email, fullName, hash, salt, initialVerified, storedOTP, storedOTPExp, workspaceSlug, niche, nowIso, nowIso,
	); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to create studio account.")
		return
	}

	if _, err := tx.Exec(`INSERT INTO brand_kits (user_id, watermark_text, updated_at) VALUES (?, ?, ?)`, userID, handleClean, nowIso); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to initialize Brand Kit.")
		return
	}

	if _, err := tx.Exec(`
		INSERT INTO credit_ledger (id, user_id, delta, balance_after, reason, created_at)
		VALUES (?, ?, 15, 15, 'Starter Account Allocation Grant (+15 Free Credits)', ?)`,
		"tx_"+txHex, userID, nowIso,
	); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to grant starter credits.")
		return
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to commit studio account.")
		return
	}

	if autoVerify {
		rawToken, exp, sesErr := s.createSession(userID, r.UserAgent(), clientIP(r), 14)
		if sesErr == nil {
			s.setSessionCookie(w, rawToken, exp)
		}
		writeJSON(w, http.StatusCreated, map[string]any{
			"status":         "authenticated",
			"autoVerified":   true,
			"userId":         userID,
			"email":          email,
			"workspaceSlug":  workspaceSlug,
			"creditsGranted": 15,
			"user": map[string]any{
				"id":             userID,
				"email":          email,
				"fullName":       fullName,
				"creditsBalance": 15,
			},
		})
		return
	}

	resp := map[string]any{
		"status":         "verification_required",
		"userId":         userID,
		"email":          email,
		"workspaceSlug":  workspaceSlug,
		"creditsGranted": 15,
		"otpExpiresAt":   otpExpiresAt,
	}
	if emailConfigured {
		if sendErr := s.sendSignupOTPEmail(email, fullName, otpCode); sendErr != nil {
			resp["emailSent"] = false
			resp["emailWarning"] = fmt.Sprintf("Verification email could not be delivered (%s). Please check your Resend domain/sender configuration and click Resend Code.", sendErr.Error())
		} else {
			resp["emailSent"] = true
			resp["emailDelivery"] = "resend"
		}
	} else if !strings.EqualFold(s.Cfg.Env, "production") {
		resp["devOtpPreview"] = otpCode
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) HandleVerifyOTP(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email  string `json:"email"`
		Code   string `json:"code"`
		Action string `json:"action"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid verification payload.")
		return
	}

	email := strings.ToLower(strings.TrimSpace(body.Email))
	if body.Action == "resend" {
		if !reEmail.MatchString(email) {
			writeError(w, http.StatusBadRequest, "Invalid email address.")
			return
		}
		var userID, fullName string
		var verified, creditsBalance int
		err := s.DB.QueryRow("SELECT id, full_name, email_verified, credits_balance FROM users WHERE email = ?", email).Scan(&userID, &fullName, &verified, &creditsBalance)
		if err != nil {
			writeError(w, http.StatusNotFound, "Account not found.")
			return
		}
		if verified != 0 {
			writeError(w, http.StatusBadRequest, "This email is already verified. Please sign in.")
			return
		}
		now := time.Now().UTC()
		nowIso := now.Format(time.RFC3339Nano)
		if !s.isEmailConfigured() && strings.EqualFold(s.Cfg.Env, "production") {
			_, _ = s.DB.Exec(`
				UPDATE users
				SET email_verified = 1, otp_code = NULL, otp_expires_at = NULL, otp_attempts = 0, updated_at = ?
				WHERE id = ?`, nowIso, userID)
			rawToken, exp, sesErr := s.createSession(userID, r.UserAgent(), clientIP(r), 14)
			if sesErr == nil {
				s.setSessionCookie(w, rawToken, exp)
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"status":       "verified",
				"autoVerified": true,
				"user": map[string]any{
					"id":             userID,
					"email":          email,
					"fullName":       fullName,
					"creditsBalance": creditsBalance,
				},
			})
			return
		}

		newOTP := security.GenerateOTPCode()
		expIso := now.Add(10 * time.Minute).Format(time.RFC3339Nano)
		_, _ = s.DB.Exec("UPDATE users SET otp_code = ?, otp_expires_at = ?, otp_attempts = 0, updated_at = ? WHERE id = ?",
			newOTP, expIso, nowIso, userID)

		resp := map[string]any{
			"status":       "resent",
			"otpExpiresAt": expIso,
		}
		if s.isEmailConfigured() {
			if sendErr := s.sendSignupOTPEmail(email, fullName, newOTP); sendErr != nil {
				writeError(w, http.StatusBadGateway, fmt.Sprintf("Failed to send verification email via Resend: %s", sendErr.Error()))
				return
			}
			resp["emailSent"] = true
			resp["emailDelivery"] = "resend"
		} else if !strings.EqualFold(s.Cfg.Env, "production") {
			resp["devOtpPreview"] = newOTP
		}
		writeJSON(w, http.StatusOK, resp)
		return
	}

	code := strings.TrimSpace(body.Code)
	if !reEmail.MatchString(email) || !reSixDigit.MatchString(code) {
		writeError(w, http.StatusBadRequest, "Please enter the 6-digit verification code.")
		return
	}

	var (
		userID, fullName string
		verified         int
		otpCode          sql.NullString
		otpExp           sql.NullString
		otpAttempts      int
		creditsBalance   int
	)
	err := s.DB.QueryRow(`
		SELECT id, full_name, email_verified, otp_code, otp_expires_at, otp_attempts, credits_balance
		FROM users WHERE email = ?`, email).Scan(
		&userID, &fullName, &verified, &otpCode, &otpExp, &otpAttempts, &creditsBalance,
	)
	if err != nil {
		writeError(w, http.StatusNotFound, "No pending account found for this email.")
		return
	}
	if verified != 0 {
		writeError(w, http.StatusBadRequest, "This email is already verified. Please sign in.")
		return
	}
	if otpAttempts >= maxOTPAttempts || !otpCode.Valid || otpCode.String == "" {
		writeJSON(w, http.StatusTooManyRequests, map[string]any{
			"code":  "OTP_LOCKED",
			"error": "Too many failed verification attempts or no active code. Please request a new verification code.",
		})
		return
	}

	nowIso := time.Now().UTC().Format(time.RFC3339Nano)
	if otpExp.Valid && otpExp.String != "" && otpExp.String < nowIso {
		writeError(w, http.StatusGone, "This verification code has expired. Please request a new code.")
		return
	}

	if !security.TimingSafeEqual(otpCode.String, code) {
		nextAttempts := otpAttempts + 1
		rem := maxOTPAttempts - nextAttempts
		if rem < 0 {
			rem = 0
		}
		if nextAttempts >= maxOTPAttempts {
			_, _ = s.DB.Exec("UPDATE users SET otp_code = NULL, otp_expires_at = NULL, otp_attempts = ?, updated_at = ? WHERE id = ?",
				nextAttempts, nowIso, userID)
			writeJSON(w, http.StatusTooManyRequests, map[string]any{
				"code":              "OTP_LOCKED",
				"error":             "5 incorrect verification attempts reached. Code invalidated — please click Resend Verification Code.",
				"attemptsRemaining": 0,
			})
			return
		}
		_, _ = s.DB.Exec("UPDATE users SET otp_attempts = ?, updated_at = ? WHERE id = ?", nextAttempts, nowIso, userID)
		plural := "s"
		if rem == 1 {
			plural = ""
		}
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"error":             fmt.Sprintf("Invalid 6-digit verification code — %d attempt%s remaining.", rem, plural),
			"attemptsRemaining": rem,
		})
		return
	}

	_, _ = s.DB.Exec(`
		UPDATE users
		SET email_verified = 1, otp_code = NULL, otp_expires_at = NULL, otp_attempts = 0, updated_at = ?
		WHERE id = ?`, nowIso, userID)

	rawToken, exp, err := s.createSession(userID, r.UserAgent(), clientIP(r), 14)
	if err == nil {
		s.setSessionCookie(w, rawToken, exp)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status": "verified",
		"user": map[string]any{
			"id":             userID,
			"email":          email,
			"fullName":       fullName,
			"creditsBalance": creditsBalance,
		},
	})
}

func (s *Server) HandleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email           string `json:"email"`
		Password        string `json:"password"`
		RememberSession *bool  `json:"rememberSession"`
		DemoEmail       string `json:"demoEmail"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid login payload.")
		return
	}

	if strings.TrimSpace(body.DemoEmail) != "" {
		if s.Cfg.Env == "production" {
			writeError(w, http.StatusForbidden, "Demo tenant switcher is disabled in production.")
			return
		}
		var id, email, fullName, planTier string
		var credits int
		err := s.DB.QueryRow(`
			SELECT id, email, full_name, credits_balance, plan_tier
			FROM users WHERE email = ? AND id LIKE 'usr_demo_%'`,
			strings.ToLower(strings.TrimSpace(body.DemoEmail)),
		).Scan(&id, &email, &fullName, &credits, &planTier)
		if err != nil {
			writeError(w, http.StatusNotFound, "Demo tenant not found.")
			return
		}
		rawToken, exp, err := s.createSession(id, "Demo Tenant Switcher", "127.0.0.1", 14)
		if err == nil {
			s.setSessionCookie(w, rawToken, exp)
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "authenticated",
			"user": map[string]any{
				"id":              id,
				"email":           email,
				"full_name":       fullName,
				"credits_balance": credits,
				"plan_tier":       planTier,
			},
		})
		return
	}

	email := strings.ToLower(strings.TrimSpace(body.Email))
	fieldErrors := map[string]string{}
	if !reEmail.MatchString(email) {
		fieldErrors["email"] = "Please enter a valid work email address."
	}
	if body.Password == "" {
		fieldErrors["password"] = "Please enter your studio password."
	}
	if len(fieldErrors) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error":       "Please check your email and password format.",
			"fieldErrors": fieldErrors,
		})
		return
	}

	var (
		userID, fullName, pwHash, pwSalt, planTier string
		verified, failedAttempts, credits          int
		lockedUntil                                sql.NullString
	)
	err := s.DB.QueryRow(`
		SELECT id, full_name, password_hash, password_salt, email_verified,
		       failed_login_attempts, locked_until, credits_balance, plan_tier
		FROM users WHERE email = ?`, email).Scan(
		&userID, &fullName, &pwHash, &pwSalt, &verified, &failedAttempts, &lockedUntil, &credits, &planTier,
	)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"code":  "INVALID_CREDENTIALS",
			"error": "Invalid email or password. Please check your credentials and try again.",
		})
		return
	}

	now := time.Now().UTC()
	nowIso := now.Format(time.RFC3339Nano)
	if lockedUntil.Valid && lockedUntil.String != "" && lockedUntil.String > nowIso {
		secLeft := 60
		if t, parseErr := time.Parse(time.RFC3339Nano, lockedUntil.String); parseErr == nil {
			secLeft = int(math.Max(1, math.Ceil(time.Until(t).Seconds())))
		}
		writeJSON(w, http.StatusTooManyRequests, map[string]any{
			"code":          "RATE_LIMITED",
			"error":         "Too many failed attempts. Your studio vault is temporarily locked.",
			"lockedUntil":   lockedUntil.String,
			"retryAfterSec": secLeft,
		})
		return
	}

	if !security.VerifyPassword(body.Password, pwHash, pwSalt) {
		nextAttempts := failedAttempts + 1
		rem := maxLoginAttempts - nextAttempts
		if rem < 0 {
			rem = 0
		}
		if nextAttempts >= maxLoginAttempts {
			lockIso := now.Add(lockoutDuration).Format(time.RFC3339Nano)
			_, _ = s.DB.Exec("UPDATE users SET failed_login_attempts = ?, locked_until = ?, updated_at = ? WHERE id = ?",
				nextAttempts, lockIso, nowIso, userID)
			writeJSON(w, http.StatusTooManyRequests, map[string]any{
				"code":              "RATE_LIMITED",
				"error":             "5 failed attempts reached. Account locked for 15 minutes for security.",
				"lockedUntil":       lockIso,
				"retryAfterSec":     int(lockoutDuration.Seconds()),
				"attemptsRemaining": 0,
			})
			return
		}
		_, _ = s.DB.Exec("UPDATE users SET failed_login_attempts = ?, updated_at = ? WHERE id = ?", nextAttempts, nowIso, userID)
		plural := "s"
		if rem == 1 {
			plural = ""
		}
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"code":              "INVALID_CREDENTIALS",
			"error":             fmt.Sprintf("Invalid email or password — %d attempt%s remaining before 15-minute cooldown.", rem, plural),
			"attemptsRemaining": rem,
			"fieldErrors":       map[string]string{"password": "Incorrect master password."},
		})
		return
	}

	if verified == 0 {
		writeJSON(w, http.StatusForbidden, map[string]any{
			"code":  "EMAIL_UNVERIFIED",
			"error": "Please verify your email address with the 6-digit OTP code before signing in.",
			"email": email,
		})
		return
	}

	_, _ = s.DB.Exec("UPDATE users SET failed_login_attempts = 0, locked_until = NULL, updated_at = ? WHERE id = ?", nowIso, userID)

	ttlDays := 14
	if body.RememberSession != nil && !*body.RememberSession {
		ttlDays = 1
	}
	rawToken, exp, err := s.createSession(userID, r.UserAgent(), clientIP(r), ttlDays)
	if err == nil {
		s.setSessionCookie(w, rawToken, exp)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status": "authenticated",
		"user": map[string]any{
			"id":             userID,
			"email":          email,
			"fullName":       fullName,
			"creditsBalance": credits,
			"planTier":       planTier,
		},
	})
}

func (s *Server) HandleLogout(w http.ResponseWriter, r *http.Request) {
	s.clearSessionCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]any{"status": "logged_out"})
}

func (s *Server) HandleMe(w http.ResponseWriter, r *http.Request) {
	u, _ := middleware.ResolveAuthenticatedUser(s.DB, r)
	if u == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"authenticated": false,
			"user":          nil,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"user":          u,
	})
}

func (s *Server) HandleForgotPassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid email address.")
		return
	}
	email := strings.ToLower(strings.TrimSpace(body.Email))
	if !reEmail.MatchString(email) {
		writeError(w, http.StatusBadRequest, "Please enter a valid work email address.")
		return
	}

	expIso := time.Now().UTC().Add(15 * time.Minute).Format(time.RFC3339Nano)
	genericMsg := "If an account exists for this email, a 15-minute recovery token has been dispatched."

	var userID, fullName string
	if err := s.DB.QueryRow("SELECT id, full_name FROM users WHERE email = ?", email).Scan(&userID, &fullName); err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":    "dispatched",
			"message":   genericMsg,
			"expiresAt": expIso,
		})
		return
	}

	rawReset, _ := security.RandomHex(24)
	tokenHash := security.SHA256Hex(rawReset)
	_, _ = s.DB.Exec("UPDATE users SET reset_token = ?, reset_expires_at = ?, updated_at = ? WHERE id = ?",
		tokenHash, expIso, time.Now().UTC().Format(time.RFC3339Nano), userID)

	resp := map[string]any{
		"status":    "dispatched",
		"message":   genericMsg,
		"expiresAt": expIso,
	}
	if s.isEmailConfigured() {
		if sendErr := s.sendPasswordResetEmail(email, fullName, rawReset); sendErr != nil {
			resp["emailSent"] = false
		} else {
			resp["emailSent"] = true
		}
	} else if !strings.EqualFold(s.Cfg.Env, "production") {
		resp["devResetToken"] = rawReset
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) HandleResetPassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email       string `json:"email"`
		Token       string `json:"token"`
		NewPassword string `json:"newPassword"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid reset request.")
		return
	}
	email := strings.ToLower(strings.TrimSpace(body.Email))
	token := strings.TrimSpace(body.Token)
	if !reEmail.MatchString(email) || len(token) < 10 {
		writeError(w, http.StatusBadRequest, "Recovery token is required.")
		return
	}

	strength := security.ValidatePasswordStrength(body.NewPassword)
	if !strength.Valid {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error":    "New password must include 12+ characters, 1 uppercase letter, 1 number & 1 symbol.",
			"strength": strength,
		})
		return
	}

	var userID string
	var resetHash, resetExp sql.NullString
	err := s.DB.QueryRow("SELECT id, reset_token, reset_expires_at FROM users WHERE email = ?", email).Scan(&userID, &resetHash, &resetExp)
	tokenHash := security.SHA256Hex(token)
	if err != nil || !resetHash.Valid || !security.TimingSafeEqual(resetHash.String, tokenHash) {
		writeError(w, http.StatusUnauthorized, "Invalid or already used recovery token.")
		return
	}

	nowIso := time.Now().UTC().Format(time.RFC3339Nano)
	if resetExp.Valid && resetExp.String != "" && resetExp.String < nowIso {
		writeError(w, http.StatusGone, "Recovery token has expired. Please request a new reset link.")
		return
	}

	hash, salt, err := security.HashPassword(body.NewPassword, "")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to reset password.")
		return
	}

	_, _ = s.DB.Exec(`
		UPDATE users
		SET password_hash = ?, password_salt = ?, reset_token = NULL, reset_expires_at = NULL,
		    failed_login_attempts = 0, locked_until = NULL, updated_at = ?
		WHERE id = ?`, hash, salt, nowIso, userID)
	_, _ = s.DB.Exec("DELETE FROM sessions WHERE user_id = ?", userID)

	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "password_updated",
		"message": "Master password updated and vault re-encrypted. You can now sign in.",
	})
}

func clientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	return "127.0.0.1"
}
