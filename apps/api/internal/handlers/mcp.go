package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/middleware"
)

const (
	mcpProtocolVersion = "2025-03-26"
	mcpServerName      = "animora-studio-mcp"
	mcpServerVersion   = "1.0.0"
	mcpMaxBodyBytes    = 256 * 1024 // 256 KB max JSON-RPC body
)

type jsonRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type jsonRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *jsonRPCError   `json:"error,omitempty"`
}

type mcpToolAnnotations struct {
	Title           string `json:"title,omitempty"`
	ReadOnlyHint    bool   `json:"readOnlyHint"`
	DestructiveHint bool   `json:"destructiveHint"`
	IdempotentHint  bool   `json:"idempotentHint"`
	OpenWorldHint   bool   `json:"openWorldHint"`
}

type mcpToolDefinition struct {
	Name        string             `json:"name"`
	Description string             `json:"description"`
	InputSchema map[string]any     `json:"inputSchema"`
	Annotations mcpToolAnnotations `json:"annotations"`
}

type mcpContentItem struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type mcpToolCallResult struct {
	Content           []mcpContentItem `json:"content"`
	StructuredContent any              `json:"structuredContent,omitempty"`
	IsError           bool             `json:"isError,omitempty"`
}

// mcpRateLimiter enforces per-user sliding-window limits across MCP tool buckets.
type mcpRateLimiter struct {
	mu      sync.Mutex
	buckets map[string][]time.Time
}

var globalMCPLimiter = &mcpRateLimiter{
	buckets: make(map[string][]time.Time),
}

func (l *mcpRateLimiter) Allow(key string, limit int, window time.Duration) (bool, time.Duration) {
	now := time.Now()
	cutoff := now.Add(-window)

	l.mu.Lock()
	defer l.mu.Unlock()

	stamps := l.buckets[key]
	kept := stamps[:0]
	for _, ts := range stamps {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= limit {
		l.buckets[key] = kept
		retryAfter := kept[0].Add(window).Sub(now)
		if retryAfter < time.Second {
			retryAfter = time.Second
		}
		return false, retryAfter
	}
	kept = append(kept, now)
	l.buckets[key] = kept
	return true, 0
}

func writeRPCResult(w http.ResponseWriter, id json.RawMessage, result any) {
	writeJSON(w, http.StatusOK, jsonRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	})
}

func writeRPCError(w http.ResponseWriter, id json.RawMessage, code int, msg string) {
	writeJSON(w, http.StatusOK, jsonRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error: &jsonRPCError{
			Code:    code,
			Message: msg,
		},
	})
}

func mcpSuccessResult(data any) mcpToolCallResult {
	pretty, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		pretty = []byte(`{"status":"ok"}`)
	}
	return mcpToolCallResult{
		Content:           []mcpContentItem{{Type: "text", Text: string(pretty)}},
		StructuredContent: data,
		IsError:           false,
	}
}

func mcpErrorResult(msg string) mcpToolCallResult {
	clean := sanitizeMCPError(msg)
	return mcpToolCallResult{
		Content: []mcpContentItem{{Type: "text", Text: clean}},
		IsError: true,
	}
}

func sanitizeMCPError(msg string) string {
	trimmed := strings.TrimSpace(msg)
	if trimmed == "" {
		return "Operation could not be completed. Please verify your parameters and try again."
	}
	lower := strings.ToLower(trimmed)
	// Never leak internal SQLite errors, file paths, or secret material
	if strings.Contains(lower, "sqlite") || strings.Contains(lower, "c:\\") || strings.Contains(lower, "/workspace/") || strings.Contains(lower, "aes256gcm:") {
		return "Internal storage error while processing request. Please retry or check server logs."
	}
	if len(trimmed) > 600 {
		return trimmed[:600] + "..."
	}
	return trimmed
}

// HandleMCPInfo returns non-sensitive discovery metadata for MCP clients & health checks.
func (s *Server) HandleMCPInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"name":            mcpServerName,
		"version":         mcpServerVersion,
		"protocolVersion": mcpProtocolVersion,
		"transport":       "streamable-http",
		"endpoint":        "/mcp",
		"auth":            "Authorization: Bearer ak_live_...",
		"toolCount":       len(mcpToolCatalog()),
		"destructiveOps":  false,
	})
}

// HandleMCP is the authenticated Streamable HTTP JSON-RPC 2.0 MCP endpoint (POST /mcp).
func (s *Server) HandleMCP(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	if u == nil {
		writeError(w, http.StatusUnauthorized, "Authentication required. Pass Authorization: Bearer ak_live_...")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, mcpMaxBodyBytes)
	rawBody, err := io.ReadAll(r.Body)
	if err != nil {
		writeRPCError(w, nil, -32700, "Request body exceeds 256 KB limit or could not be read.")
		return
	}

	var req jsonRPCRequest
	if err := json.Unmarshal(rawBody, &req); err != nil || req.JSONRPC != "2.0" || strings.TrimSpace(req.Method) == "" {
		writeRPCError(w, nil, -32600, "Invalid JSON-RPC 2.0 request.")
		return
	}

	// Global per-user MCP rate limit: 60 calls / minute
	if ok, retry := globalMCPLimiter.Allow("mcp:all:"+u.ID, 60, time.Minute); !ok {
		writeRPCError(w, req.ID, -32029, fmt.Sprintf("MCP rate limit exceeded. Retry in %ds.", int(retry.Seconds())))
		return
	}

	switch req.Method {
	case "initialize":
		writeRPCResult(w, req.ID, map[string]any{
			"protocolVersion": mcpProtocolVersion,
			"capabilities": map[string]any{
				"tools": map[string]any{
					"listChanged": false,
				},
			},
			"serverInfo": map[string]any{
				"name":    mcpServerName,
				"version": mcpServerVersion,
			},
			"instructions": "Animora Studio MCP Server. All tools are non-destructive and strictly scoped to the authenticated workspace. Always check get_workspace_status before rendering or publishing. Publishing publicly on YouTube requires confirm_public_publish=true; publishing live on Instagram requires confirm_live_publish=true.",
		})
		return

	case "notifications/initialized", "notifications/cancelled":
		w.WriteHeader(http.StatusAccepted)
		return

	case "ping":
		writeRPCResult(w, req.ID, map[string]any{})
		return

	case "tools/list":
		writeRPCResult(w, req.ID, map[string]any{
			"tools": mcpToolCatalog(),
		})
		return

	case "tools/call":
		var params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil || strings.TrimSpace(params.Name) == "" {
			writeRPCError(w, req.ID, -32602, "Invalid tools/call params: 'name' is required.")
			return
		}
		if params.Arguments == nil {
			params.Arguments = map[string]any{}
		}

		// Tool-specific rate limits for expensive or external-world operations
		switch params.Name {
		case "render_video":
			if ok, retry := globalMCPLimiter.Allow("mcp:render:"+u.ID, 5, 10*time.Minute); !ok {
				writeRPCResult(w, req.ID, mcpErrorResult(fmt.Sprintf("Render rate limit reached (max 5 renders per 10 minutes). Retry in %ds.", int(retry.Seconds()))))
				return
			}
		case "publish_youtube_short", "publish_or_schedule_instagram_reel":
			if ok, retry := globalMCPLimiter.Allow("mcp:publish:"+u.ID, 10, time.Hour); !ok {
				writeRPCResult(w, req.ID, mcpErrorResult(fmt.Sprintf("Publish rate limit reached (max 10 publishes per hour). Retry in %ds.", int(retry.Seconds()))))
				return
			}
		}

		started := time.Now()
		middleware.Metrics.MCPToolCallsTotal.Add(1)
		res := s.dispatchMCPTool(r, params.Name, params.Arguments)
		statusLabel := "ok"
		if res.IsError {
			statusLabel = "error"
		}
		log.Printf("[mcp-audit] user=%s tool=%s status=%s duration_ms=%d", u.ID, params.Name, statusLabel, time.Since(started).Milliseconds())
		writeRPCResult(w, req.ID, res)
		return

	default:
		writeRPCError(w, req.ID, -32601, fmt.Sprintf("Unsupported MCP method: %s", req.Method))
	}
}

// invokeInternalHandler runs an existing authenticated Go HTTP handler in-process,
// preserving tenant context and chi URL params without duplicating business logic.
func (s *Server) invokeInternalHandler(
	parentReq *http.Request,
	handler http.HandlerFunc,
	method string,
	targetPath string,
	routeParams map[string]string,
	bodyPayload any,
) (int, map[string]any, error) {
	var bodyReader io.Reader
	if bodyPayload != nil {
		b, err := json.Marshal(bodyPayload)
		if err != nil {
			return http.StatusBadRequest, nil, err
		}
		bodyReader = bytes.NewReader(b)
	}

	subReq := httptest.NewRequest(method, targetPath, bodyReader)
	if bodyPayload != nil {
		subReq.Header.Set("Content-Type", "application/json")
	}

	// Inherit authenticated user context & inject chi URL params
	ctx := parentReq.Context()
	if len(routeParams) > 0 {
		rctx := chi.NewRouteContext()
		for k, v := range routeParams {
			rctx.URLParams.Add(k, v)
		}
		ctx = context.WithValue(ctx, chi.RouteCtxKey, rctx)
	}
	subReq = subReq.WithContext(ctx)

	rec := httptest.NewRecorder()
	handler(rec, subReq)

	var parsed map[string]any
	raw := strings.TrimSpace(rec.Body.String())
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
			parsed = map[string]any{"raw": raw}
		}
	}
	return rec.Code, parsed, nil
}
