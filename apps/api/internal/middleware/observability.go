package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/rakeshai-dev/ai-video/apps/api/internal/security"
)

const requestIDContextKey contextKey = "request_id"

var (
	processStartedAt = time.Now()
	slogLogger       = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
)

// Metrics holds lock-free atomic counters exposed at GET /metrics in Prometheus text format.
var Metrics = struct {
	HTTPRequestsTotal      atomic.Int64
	HTTPErrors5xxTotal     atomic.Int64
	RendersActive          atomic.Int64
	RendersQueued          atomic.Int64
	RendersCompletedTotal  atomic.Int64
	RendersFailedTotal     atomic.Int64
	PublishesYouTubeTotal  atomic.Int64
	PublishesIGTotal       atomic.Int64
	MCPToolCallsTotal      atomic.Int64
	IdempotencyReplays     atomic.Int64
}{}

func RequestIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(requestIDContextKey).(string)
	return v
}

type statusCaptureWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusCaptureWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusCaptureWriter) Flush() {
	if fl, ok := w.ResponseWriter.(http.Flusher); ok {
		fl.Flush()
	}
}

// Observability attaches X-Request-Id, security headers, Prometheus counters, and structured slog access logs.
func Observability(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := strings.TrimSpace(r.Header.Get("X-Request-Id"))
		if reqID == "" || len(reqID) > 64 {
			rHex, _ := security.RandomHex(8)
			reqID = "req_" + rHex
		}

		w.Header().Set("X-Request-Id", reqID)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		ctx := context.WithValue(r.Context(), requestIDContextKey, reqID)
		cw := &statusCaptureWriter{ResponseWriter: w, status: http.StatusOK}
		started := time.Now()

		next.ServeHTTP(cw, r.WithContext(ctx))

		Metrics.HTTPRequestsTotal.Add(1)
		if cw.status >= 500 {
			Metrics.HTTPErrors5xxTotal.Add(1)
		}

		// Skip verbose access logging for high-frequency SSE or health scrapes unless errored
		if (r.URL.Path == "/api/v1/health" || r.URL.Path == "/metrics") && cw.status < 400 {
			return
		}
		slogLogger.Info("http_request",
			"request_id", reqID,
			"method", r.Method,
			"path", r.URL.Path,
			"status", cw.status,
			"duration_ms", time.Since(started).Milliseconds(),
			"remote_ip", r.RemoteAddr,
		)
	})
}

// HandlePrometheusMetrics renders Prometheus text exposition format 0.0.4 at GET /metrics.
func HandlePrometheusMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	uptime := int64(time.Since(processStartedAt).Seconds())
	_, _ = fmt.Fprintf(w, `# HELP animora_uptime_seconds Seconds since animora-go-api booted.
# TYPE animora_uptime_seconds gauge
animora_uptime_seconds %d
# HELP animora_http_requests_total Total HTTP requests served.
# TYPE animora_http_requests_total counter
animora_http_requests_total %d
# HELP animora_http_errors_5xx_total Total 5xx HTTP responses.
# TYPE animora_http_errors_5xx_total counter
animora_http_errors_5xx_total %d
# HELP animora_renders_active Currently executing 1080p Remotion renders.
# TYPE animora_renders_active gauge
animora_renders_active %d
# HELP animora_renders_queued Renders currently waiting for a bounded worker slot.
# TYPE animora_renders_queued gauge
animora_renders_queued %d
# HELP animora_renders_completed_total Total 1080p renders completed.
# TYPE animora_renders_completed_total counter
animora_renders_completed_total %d
# HELP animora_renders_failed_total Total 1080p renders failed (and auto-refunded).
# TYPE animora_renders_failed_total counter
animora_renders_failed_total %d
# HELP animora_publishes_youtube_total Total YouTube Shorts uploaded via Data API v3.
# TYPE animora_publishes_youtube_total counter
animora_publishes_youtube_total %d
# HELP animora_publishes_instagram_total Total Instagram Reels published via Meta Graph API v21.0.
# TYPE animora_publishes_instagram_total counter
animora_publishes_instagram_total %d
# HELP animora_mcp_calls_total Total MCP JSON-RPC tools/call invocations.
# TYPE animora_mcp_calls_total counter
animora_mcp_calls_total %d
# HELP animora_idempotency_replays_total Duplicate mutation requests safely replayed via Idempotency-Key.
# TYPE animora_idempotency_replays_total counter
animora_idempotency_replays_total %d
`,
		uptime,
		Metrics.HTTPRequestsTotal.Load(),
		Metrics.HTTPErrors5xxTotal.Load(),
		Metrics.RendersActive.Load(),
		Metrics.RendersQueued.Load(),
		Metrics.RendersCompletedTotal.Load(),
		Metrics.RendersFailedTotal.Load(),
		Metrics.PublishesYouTubeTotal.Load(),
		Metrics.PublishesIGTotal.Load(),
		Metrics.MCPToolCallsTotal.Load(),
		Metrics.IdempotencyReplays.Load(),
	)
}
