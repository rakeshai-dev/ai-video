# Animora Studio — AI Video SaaS, Social Publisher & MCP Server

**Animora Studio** is a production-oriented, multi-tenant AI video creation and direct social publishing platform built with a **Go 1.23 backend**, **Next.js 15 frontend**, **Remotion 1080p video rendering engine**, and an **embedded 13-tool Streamable HTTP MCP server** so AI agents (Antigravity, Claude Desktop, Cursor) can brainstorm, script, render, and publish short-form videos autonomously.

---

## System Architecture

```mermaid
flowchart LR
    subgraph Clients
        Web["Next.js 15 Studio UI\n(apps/web)"]
        MCPClient["AI Agents\n(Antigravity / Claude / Cursor)"]
    end

    subgraph GoAPI["Go 1.23 Control Plane (apps/api)"]
        MW["Observability (slog + X-Request-Id)\nCORS Allowlist • Idempotency-Key • Rate Limiter"]
        Auth["Session & Bearer API Key Auth\nAES-256-GCM Per-Tenant Token Vault"]
        REST["REST API (/api/v1/*)"]
        MCP["Streamable HTTP MCP (POST /mcp)\n13 Non-Destructive Tools"]
        Metrics["Prometheus Metrics (/metrics)"]
    end

    subgraph Pipeline["Bounded Async Pipeline"]
        AI["LLM Fallback Chain\nGemini 3.5 → NVIDIA NIM"]
        Visuals["Per-Scene AI Artwork\nFal.ai → Cloudflare AI → Pollinations"]
        TTS["Dual Neural Voiceover\nElevenLabs → Edge Neural TTS"]
        Remotion["Bounded Render Pool (MAX_CONCURRENT_RENDERS)\nRemotion + Headless Chromium + FFmpeg\nStartup Crash Recovery + Auto-Refund"]
    end

    subgraph External["Live Social Distribution"]
        YT["YouTube Data API v3\nResumable 1080p Shorts Upload"]
        Cloud["Cloudinary Signed Staging\nPublic HTTPS MP4 Hosting"]
        IG["Meta Graph API v21.0\nLive & Scheduled Instagram Reels"]
    end

    Web --> MW
    MCPClient --> MW
    MW --> Auth --> REST & MCP
    REST & MCP --> AI & Visuals & TTS & Remotion
    Remotion --> YT
    Remotion --> Cloud --> IG
```

---

## Key Engineering Highlights

- **Multi-Provider AI Resilience:** Tiered LLM failover (**Gemini 3.5 Flash Lite → NVIDIA NIM MiniMax M3.1**), dual TTS (**ElevenLabs Multilingual v2 / Flash v2.5 → Microsoft Edge Neural TTS**), and 3-tier per-scene AI artwork (**Fal.ai Flux → Cloudflare Workers AI Flux → Pollinations Flux**).
- **Real Social Distribution (Zero Mock Needed):**
  - **YouTube Shorts:** Google OAuth 2.0 (`offline` refresh tokens), automatic token refresh, and streaming Google Resumable Upload to `youtube.com/shorts/<id>`.
  - **Instagram Reels:** Meta Graph API v21.0 OAuth 2.0 with Business Portfolio discovery, signed Cloudinary MP4 staging, Reels container status polling, live `media_publish`, and atomic-locked scheduled queue with exponential backoff & dead-letter handling.
- **Embedded Go MCP Server (`POST /mcp`, Protocol `2025-03-26`):**
  - 13 scoped, strictly non-destructive tools (`destructiveHint: false` across every tool).
  - Explicit publish confirmation guards (`confirm_public_publish` for YouTube public uploads; `confirm_live_publish` for live Instagram Reels), sliding-window rate limits, 256 KB payload cap, and sanitized errors.
- **Production Reliability & Security:**
  - Per-tenant **AES-256-GCM** encrypted credential vault with fail-fast production secret validation.
  - Explicit **CORS origin allowlist**, `X-Request-Id` correlation, JSON **`log/slog`** structured logs, and **Prometheus `/metrics`**.
  - **Idempotency-Key** middleware (`24h` durable cache) preventing duplicate credit deductions or double-published videos.
  - **Bounded Render Worker Pool** (`MAX_CONCURRENT_RENDERS`) + **Startup Crash Recovery** automatically refunding credits for renders interrupted by restarts.

---

## Connecting an AI Agent via MCP

Every user has an isolated Bearer API key (`ak_live_...`) under **Account & Security**:

```json
{
  "mcpServers": {
    "animora-studio": {
      "url": "https://<your-api-host>/mcp",
      "headers": {
        "Authorization": "Bearer ak_live_YOUR_API_KEY"
      }
    }
  }
}
```

Inspect non-sensitive MCP metadata at `GET /mcp/info` and Prometheus telemetry at `GET /metrics`.

---

## Local Development

1. Copy `apps/web/.env.example` to `apps/web/.env.local` and configure your keys (`GEMINI_API_KEY`, `ELEVENLABS_API_KEY`, `GOOGLE_CLIENT_ID/SECRET`, `META_APP_ID/SECRET`, `CLOUDINARY_*`).
2. Start the Go API backend (`http://127.0.0.1:8080`):
   ```bash
   cd apps/api && go build -o bin/animora-api ./cmd/server && ./bin/animora-api
   ```
3. Start the Next.js frontend (`http://localhost:3010`):
   ```bash
   cd apps/web && npm install && npx next dev -p 3010
   ```

## Docker / Render Deployment

The multi-stage Linux [apps/api/Dockerfile](apps/api/Dockerfile) builds the static Go binary alongside Node 22, Chromium, FFmpeg, and `packages/video-engine`:
- **Dockerfile Path:** `apps/api/Dockerfile` (repo root build context)
- **Health Check Path:** `/api/v1/health`
- **Required Prod Env:** `ACCOUNT_VAULT_KEY` (>= 32 chars), `APP_URL`, `ALLOWED_ORIGINS`, plus your AI/OAuth/Cloudinary keys.

See [docs/adr/001-architecture-decisions.md](docs/adr/001-architecture-decisions.md) for Architecture Decision Records.
