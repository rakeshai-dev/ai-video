package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/config"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/db"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/handlers"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/middleware"
)

func main() {
	cfg := config.Load()
	if err := cfg.ValidateProductionSecrets(); err != nil {
		log.Fatalf("[animora-go-api] security check failed: %v", err)
	}

	conn, err := db.Open(cfg.DBPath, cfg.VaultEncryptionSecret)
	if err != nil {
		log.Fatalf("[animora-go-api] failed to open SQLite WAL database (%s): %v", cfg.DBPath, err)
	}
	defer conn.Close()

	srv := handlers.NewServer(conn, cfg)
	if recovered := srv.RecoverOrphanedRenders(); recovered > 0 {
		log.Printf("[animora-go-api] startup crash recovery refunded %d interrupted render(s)", recovered)
	}

	cronCtx, cancelCron := context.WithCancel(context.Background())
	defer cancelCron()
	srv.StartBackgroundCron(cronCtx)

	r := chi.NewRouter()
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(middleware.Observability)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("X-Powered-By", "Animora-Go-Engine/1.23")
			if origin := req.Header.Get("Origin"); origin != "" && cfg.IsOriginAllowed(origin) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Range, Accept, Mcp-Session-Id, Idempotency-Key, X-Request-Id")
			}
			if req.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, req)
		})
	})

	// Observability Prometheus Metrics Endpoint
	r.Get("/metrics", middleware.HandlePrometheusMetrics)

	// MCP Streamable HTTP Server (public metadata + authenticated JSON-RPC 2.0 endpoint)
	r.Get("/mcp/info", srv.HandleMCPInfo)
	r.Group(func(mcpPriv chi.Router) {
		mcpPriv.Use(middleware.RequireAuth(conn))
		mcpPriv.Post("/mcp", srv.HandleMCP)
	})

	r.Route("/api/v1", func(api chi.Router) {
		// Public endpoints
		api.Get("/health", srv.HandleHealth)
		api.Get("/video-file", srv.HandlePublicVideoFile)
		api.Get("/scene-image", srv.HandleSceneImage)

		// Auth endpoints
		api.Post("/auth/signup", srv.HandleSignup)
		api.Post("/auth/verify-otp", srv.HandleVerifyOTP)
		api.Post("/auth/login", srv.HandleLogin)
		api.Post("/auth/logout", srv.HandleLogout)
		api.Get("/auth/me", srv.HandleMe)
		api.Post("/auth/forgot-password", srv.HandleForgotPassword)
		api.Post("/auth/reset-password", srv.HandleResetPassword)

		// Instagram browser redirect OAuth endpoints (handle their own redirect if unauthenticated)
		api.Get("/instagram/oauth/start", srv.HandleInstagramOAuthStart)
		api.Get("/instagram/oauth/callback", srv.HandleInstagramOAuthCallback)

		// YouTube Shorts browser redirect OAuth endpoints
		api.Get("/youtube/oauth/start", srv.HandleYouTubeOAuthStart)
		api.Get("/youtube/callback", srv.HandleYouTubeOAuthCallback)

		// Protected Tenant-Isolated Endpoints (`animora_session` cookie OR `Bearer ak_live_...`)
		api.Group(func(priv chi.Router) {
			priv.Use(middleware.RequireAuth(conn))

			// MCP Streamable HTTP endpoint under /api/v1/mcp as well
			priv.Post("/mcp", srv.HandleMCP)

			// F-05 AI Brainstorm & Voices
			priv.Post("/ai/brainstorm", srv.HandleBrainstorm)
			priv.Get("/voices", srv.HandleGetVoices)
			priv.Get("/voices/audition", srv.HandleVoiceAudition)

			// F-04 / F-05 / F-06 / F-07 Projects, Storyboard Scenes & Render Pipeline
			priv.Get("/projects", srv.HandleListProjects)
			priv.Post("/projects", srv.HandleCreateProject)
			priv.Delete("/projects", srv.HandleDeleteProject)

			priv.Get("/projects/{id}", srv.HandleGetProject)
			priv.Patch("/projects/{id}", srv.HandlePatchProject)
			priv.Post("/projects/{id}/scenes", srv.HandleAddScene)
			priv.Post("/projects/{id}/scenes/reorder", srv.HandleReorderScenes)
			priv.Put("/projects/{id}/scenes/{sceneId}", srv.HandleUpdateScene)
			priv.Delete("/projects/{id}/scenes/{sceneId}", srv.HandleDeleteScene)
			priv.Post("/projects/{id}/generate-assets", srv.HandleGenerateAssets)
			priv.Post("/projects/{id}/generate-caption", srv.HandleGenerateCaption)
			priv.Get("/projects/{id}/backup", srv.HandleBackupProject)

			priv.Get("/projects/{id}/render", srv.HandleGetRenderStatus)
			priv.With(middleware.Idempotent(conn)).Post("/projects/{id}/render", srv.HandleStartRender)
			priv.Get("/projects/{id}/events", srv.HandleProjectEventsSSE)
			priv.Get("/projects/{id}/video", srv.HandleProjectVideoStream)

			// F-08 Instagram Vault & Publisher
			priv.Get("/instagram/account", srv.HandleGetInstagramAccount)
			priv.Delete("/instagram/account", srv.HandleDisconnectInstagram)
			priv.Post("/instagram/connect", srv.HandleConnectInstagram)
			priv.Post("/instagram/refresh", srv.HandleRefreshInstagram)
			priv.Post("/instagram/probe", srv.HandleProbeInstagram)
			priv.With(middleware.Idempotent(conn)).Post("/publish/instagram", srv.HandlePublishInstagram)

			// Real YouTube Shorts Vault & Publisher
			priv.Get("/youtube/account", srv.HandleGetYouTubeAccount)
			priv.Delete("/youtube/account", srv.HandleDisconnectYouTube)
			priv.With(middleware.Idempotent(conn)).Post("/publish/youtube", srv.HandlePublishYouTube)

			// F-09 Content Calendar & Scheduled Reels Queue
			priv.Get("/schedule", srv.HandleListSchedule)
			priv.Post("/schedule/run-due", srv.HandleRunDueSchedule)
			priv.Get("/schedule/{id}", srv.HandleGetScheduledItem)
			priv.Patch("/schedule/{id}", srv.HandlePatchScheduledItem)
			priv.Delete("/schedule/{id}", srv.HandleDeleteScheduledItem)
			priv.Post("/schedule/{id}/dispatch", srv.HandleDispatchScheduledItem)

			// F-10 Personal Brand Kit Studio
			priv.Get("/brand-kit", srv.HandleGetBrandKit)
			priv.Put("/brand-kit", srv.HandleUpdateBrandKit)
			priv.Post("/brand-kit/reset", srv.HandleResetBrandKit)

			// F-11 Video Credits Billing, Plan Tiers & Immutable Audit Ledger
			priv.Get("/credits/ledger", srv.HandleGetCreditLedger)
			priv.With(middleware.Idempotent(conn)).Post("/credits/topup", srv.HandleTopUpCredits)
			priv.Post("/credits/plan", srv.HandleChangePlan)

			// F-12 Account Profile, Security Vault, Webhooks & API Keys
			priv.Get("/account/settings", srv.HandleGetAccountSettings)
			priv.Put("/account/settings", srv.HandleUpdateAccountSettings)
			priv.Post("/account/password", srv.HandleRotateAccountPassword)
			priv.Post("/account/totp", srv.HandleAccountTOTP)
			priv.Get("/account/sessions", srv.HandleListSessions)
			priv.Post("/account/sessions", srv.HandleSpawnSession)
			priv.Delete("/account/sessions", srv.HandleRevokeOtherSessions)
			priv.Delete("/account/sessions/{id}", srv.HandleRevokeSingleSession)
			priv.Post("/account/webhooks/test", srv.HandleTestWebhook)
			priv.Post("/account/api-key/regenerate", srv.HandleRegenerateAPIKey)
			priv.Delete("/account/workspace", srv.HandleDeleteWorkspace)
		})
	})

	addr := ":" + cfg.Port
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		cancelCron()
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(ctx)
		srv.WaitForActiveRenders()
	}()

	fmt.Printf("[animora-go-api] Listening on http://127.0.0.1:%s (DB: %s)\n", cfg.Port, cfg.DBPath)
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("[animora-go-api] server exited: %v", err)
	}
}
