package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/rakeshai-dev/ai-video/apps/api/internal/config"
)

var (
	resendAPIEndpoint = "https://api.resend.com/emails"
	resendHTTPClient  = &http.Client{Timeout: 12 * time.Second}
)

func (s *Server) isEmailConfigured() bool {
	key := strings.TrimSpace(s.Cfg.ResendAPIKey)
	if len(key) < 15 {
		return false
	}
	lower := strings.ToLower(key)
	for _, p := range []string{"your_", "placeholder", "replace", "example", "dummy", "xxxx"} {
		if strings.Contains(lower, p) {
			return false
		}
	}
	if strings.HasPrefix(key, "re_") && len(key) >= 20 {
		return true
	}
	return config.IsRealAPIKey(key)
}

func (s *Server) sendResendEmail(to, subject, htmlBody, textBody string) error {
	if !s.isEmailConfigured() {
		return fmt.Errorf("RESEND_API_KEY is not configured")
	}

	fromAddr := strings.TrimSpace(s.Cfg.EmailFrom)
	if fromAddr == "" {
		fromAddr = "Animora Studio <onboarding@resend.dev>"
	}

	payload := map[string]any{
		"from":    fromAddr,
		"to":      []string{to},
		"subject": subject,
		"html":    htmlBody,
		"text":    textBody,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal email payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, resendAPIEndpoint, bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("failed to construct email request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+s.Cfg.ResendAPIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Animora-Studio-API/1.0")

	resp, err := resendHTTPClient.Do(req)
	if err != nil {
		log.Printf("[email] Resend network error to=%s err=%v", to, err)
		return fmt.Errorf("email provider unreachable: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errResp struct {
			Message string `json:"message"`
			Name    string `json:"name"`
		}
		_ = json.Unmarshal(bodyBytes, &errResp)
		msg := strings.TrimSpace(errResp.Message)
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d from Resend", resp.StatusCode)
		}
		log.Printf("[email] Resend send failed status=%d from=%q to=%s err=%s", resp.StatusCode, fromAddr, to, msg)
		return fmt.Errorf("%s", msg)
	}

	var okResp struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(bodyBytes, &okResp)
	log.Printf("[email] Resend delivered id=%s from=%q to=%s subject=%q", okResp.ID, fromAddr, to, subject)
	return nil
}

func (s *Server) sendSignupOTPEmail(to, fullName, otpCode string) error {
	name := strings.TrimSpace(fullName)
	if name == "" {
		name = "Creator"
	}
	safeName := html.EscapeString(name)
	safeCode := html.EscapeString(otpCode)
	appURL := strings.TrimRight(s.Cfg.AppURL, "/")

	subject := fmt.Sprintf("%s is your Animora Studio verification code", otpCode)
	textBody := fmt.Sprintf(
		"Hi %s,\n\nWelcome to Animora Studio! Use this 6-digit verification code to verify your email and unlock your +15 free starter video credits:\n\n%s\n\nThis code expires in 10 minutes.\n\nStudio URL: %s\n",
		name, otpCode, appURL,
	)

	htmlBody := fmt.Sprintf(`<!DOCTYPE html>
<html>
<body style="margin:0;padding:24px;background:#09090B;color:#F4F4F5;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;">
  <div style="max-width:520px;margin:0 auto;background:#121216;border:1px solid #27272A;border-radius:16px;padding:32px;">
    <div style="font-size:13px;font-weight:700;letter-spacing:0.08em;color:#FF4F28;margin-bottom:12px;">ANIMORA STUDIO</div>
    <h1 style="margin:0 0 12px;font-size:22px;color:#FFFFFF;">Verify your email address</h1>
    <p style="margin:0 0 20px;font-size:14px;line-height:1.6;color:#A1A1AA;">Hi %s, enter the 6-digit code below to activate your isolated studio vault and claim <strong style="color:#FFFFFF;">+15 free starter video credits</strong>.</p>
    <div style="background:#09090B;border:1px solid #FF4F28;border-radius:12px;padding:18px;text-align:center;margin:0 0 20px;">
      <div style="font-family:monospace;font-size:34px;font-weight:800;letter-spacing:10px;color:#FFFFFF;">%s</div>
    </div>
    <p style="margin:0 0 16px;font-size:12px;color:#71717A;">This code expires in 10 minutes. If you did not create an Animora Studio account, you can safely ignore this email.</p>
    <a href="%s/signup" style="display:inline-block;padding:10px 16px;border-radius:8px;background:#FF4F28;color:#09090B;text-decoration:none;font-size:13px;font-weight:700;">Open Animora Studio</a>
  </div>
</body>
</html>`, safeName, safeCode, html.EscapeString(appURL))

	return s.sendResendEmail(to, subject, htmlBody, textBody)
}

func (s *Server) sendPasswordResetEmail(to, fullName, resetToken string) error {
	name := strings.TrimSpace(fullName)
	if name == "" {
		name = "Creator"
	}
	safeName := html.EscapeString(name)
	safeToken := html.EscapeString(resetToken)
	appURL := strings.TrimRight(s.Cfg.AppURL, "/")

	subject := "Reset your Animora Studio password"
	textBody := fmt.Sprintf(
		"Hi %s,\n\nWe received a request to reset your Animora Studio vault password.\n\nRecovery Token (expires in 15 minutes):\n%s\n\nPaste this token at: %s/forgot-password\n\nIf you did not request this reset, you can safely ignore this email.\n",
		name, resetToken, appURL,
	)

	htmlBody := fmt.Sprintf(`<!DOCTYPE html>
<html>
<body style="margin:0;padding:24px;background:#09090B;color:#F4F4F5;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;">
  <div style="max-width:520px;margin:0 auto;background:#121216;border:1px solid #27272A;border-radius:16px;padding:32px;">
    <div style="font-size:13px;font-weight:700;letter-spacing:0.08em;color:#FF4F28;margin-bottom:12px;">ANIMORA STUDIO</div>
    <h1 style="margin:0 0 12px;font-size:22px;color:#FFFFFF;">Reset your vault password</h1>
    <p style="margin:0 0 16px;font-size:14px;line-height:1.6;color:#A1A1AA;">Hi %s, paste this 15-minute recovery token on the password reset page to update your master password:</p>
    <div style="background:#09090B;border:1px solid #27272A;border-radius:10px;padding:14px;word-break:break-all;font-family:monospace;font-size:13px;color:#FCD34D;margin:0 0 20px;">%s</div>
    <a href="%s/forgot-password" style="display:inline-block;padding:10px 16px;border-radius:8px;background:#FF4F28;color:#09090B;text-decoration:none;font-size:13px;font-weight:700;">Reset Password</a>
    <p style="margin:18px 0 0;font-size:12px;color:#71717A;">This token expires in 15 minutes. If you did not request a password reset, ignore this email.</p>
  </div>
</body>
</html>`, safeName, safeToken, html.EscapeString(appURL))

	return s.sendResendEmail(to, subject, htmlBody, textBody)
}
