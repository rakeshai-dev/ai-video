package handlers

import (
	"strings"
	"testing"
	"time"
)

func TestMCPToolCatalogNonDestructive(t *testing.T) {
	tools := mcpToolCatalog()
	if len(tools) != 13 {
		t.Fatalf("expected 13 MCP tools, got %d", len(tools))
	}

	forbiddenPrefixes := []string{"delete_", "disconnect_", "revoke_", "rotate_", "drop_", "exec_", "shell_"}
	seen := map[string]bool{}
	for _, tool := range tools {
		if seen[tool.Name] {
			t.Fatalf("duplicate MCP tool name: %s", tool.Name)
		}
		seen[tool.Name] = true
		if tool.Annotations.DestructiveHint {
			t.Fatalf("tool %s must have DestructiveHint=false", tool.Name)
		}
		lower := strings.ToLower(tool.Name)
		for _, pref := range forbiddenPrefixes {
			if strings.HasPrefix(lower, pref) {
				t.Fatalf("forbidden destructive tool prefix %q found in %s", pref, tool.Name)
			}
		}
		if tool.InputSchema == nil || tool.InputSchema["type"] != "object" {
			t.Fatalf("tool %s missing valid object inputSchema", tool.Name)
		}
	}
}

func TestSanitizeMCPErrorRedactsSensitiveInfo(t *testing.T) {
	cases := []string{
		"SQLITE_CONSTRAINT: unique failed",
		`open C:\Users\secret\file.txt: denied`,
		"failed to decrypt aes256gcm:deadbeef",
		"error reading /workspace/apps/web/data/db.sqlite",
	}
	for _, tc := range cases {
		out := sanitizeMCPError(tc)
		if strings.Contains(strings.ToLower(out), "sqlite") ||
			strings.Contains(strings.ToLower(out), "aes256gcm:") ||
			strings.Contains(out, `C:\`) {
			t.Fatalf("sanitizeMCPError leaked sensitive info for %q -> %q", tc, out)
		}
	}
}

func TestMCPRateLimiterEnforcesLimit(t *testing.T) {
	lim := &mcpRateLimiter{buckets: make(map[string][]time.Time)}
	for i := 0; i < 3; i++ {
		if ok, _ := lim.Allow("user_1", 3, time.Minute); !ok {
			t.Fatalf("expected call %d to be allowed", i+1)
		}
	}
	if ok, retry := lim.Allow("user_1", 3, time.Minute); ok || retry <= 0 {
		t.Fatalf("expected 4th call to be rate-limited with positive retry duration")
	}
}
