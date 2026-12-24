package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rakeshai-dev/ai-video/apps/api/internal/config"
)

func TestSendSignupOTPEmail_ResendSuccess(t *testing.T) {
	var capturedAuth string
	var capturedPayload struct {
		From    string   `json:"from"`
		To      []string `json:"to"`
		Subject string   `json:"subject"`
		HTML    string   `json:"html"`
		Text    string   `json:"text"`
	}

	mockResend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedAuth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&capturedPayload); err != nil {
			t.Fatalf("failed to decode resend request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"email_test_123"}`))
	}))
	defer mockResend.Close()

	origEndpoint := resendAPIEndpoint
	resendAPIEndpoint = mockResend.URL
	defer func() { resendAPIEndpoint = origEndpoint }()

	srv := &Server{
		Cfg: &config.Config{
			ResendAPIKey: "re_test_valid_key_1234567890",
			EmailFrom:    "Animora Studio <noreply@animorastudio.cloud>",
			AppURL:       "https://animorastudio.cloud",
		},
	}

	if !srv.isEmailConfigured() {
		t.Fatalf("expected isEmailConfigured() to be true for valid re_ key")
	}

	if err := srv.sendSignupOTPEmail("creator@example.com", "Rakesh <Studio>", "849201"); err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}

	if capturedAuth != "Bearer re_test_valid_key_1234567890" {
		t.Fatalf("unexpected Authorization header: %q", capturedAuth)
	}
	if capturedPayload.From != "Animora Studio <noreply@animorastudio.cloud>" {
		t.Fatalf("unexpected from address: %q", capturedPayload.From)
	}
	if len(capturedPayload.To) != 1 || capturedPayload.To[0] != "creator@example.com" {
		t.Fatalf("unexpected recipients: %+v", capturedPayload.To)
	}
	if !strings.Contains(capturedPayload.Subject, "849201") {
		t.Fatalf("expected OTP in subject, got %q", capturedPayload.Subject)
	}
	if !strings.Contains(capturedPayload.HTML, "Rakesh &lt;Studio&gt;") {
		t.Fatalf("expected escaped HTML name in email body")
	}
	if !strings.Contains(capturedPayload.Text, "849201") {
		t.Fatalf("expected OTP in plain-text body")
	}
}

func TestSendResendEmail_PropagatesProviderError(t *testing.T) {
	mockResend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"name":"validation_error","message":"You can only send testing emails to your own email address."}`))
	}))
	defer mockResend.Close()

	origEndpoint := resendAPIEndpoint
	resendAPIEndpoint = mockResend.URL
	defer func() { resendAPIEndpoint = origEndpoint }()

	srv := &Server{
		Cfg: &config.Config{
			ResendAPIKey: "re_test_valid_key_1234567890",
			EmailFrom:    "Animora Studio <onboarding@resend.dev>",
			AppURL:       "https://animorastudio.cloud",
		},
	}

	err := srv.sendSignupOTPEmail("other@example.com", "Other", "123456")
	if err == nil {
		t.Fatalf("expected error on HTTP 403 from Resend")
	}
	if !strings.Contains(err.Error(), "testing emails") {
		t.Fatalf("expected Resend error message to be preserved, got: %v", err)
	}
}
