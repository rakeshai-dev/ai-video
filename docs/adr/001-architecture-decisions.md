# Architecture Decision Records (ADRs)

## ADR-001: Go Control Plane + Remotion Video Engine
- **Decision:** Run all authentication, tenant isolation, credit ledger transactions, OAuth token management, MCP tool dispatch, and async render orchestration in a single compiled **Go 1.23** service (`apps/api`), spawning **Remotion + Headless Chromium + FFmpeg** (`packages/video-engine`) only for frame encoding.
- **Why:** Go provides low baseline memory overhead, deterministic concurrency primitives (bounded channel semaphores, `sync.WaitGroup` graceful shutdown), native AES-256-GCM cryptography, and zero-dependency static Linux binaries for Docker deployment.
- **Tradeoff:** Running Chromium on the same container requires >= 2 GB RAM for 1080p renders; once concurrency exceeds ~20 simultaneous renders, the `renderSlots` worker boundary is designed to swap to a distributed queue (PostgreSQL `SKIP LOCKED` / Redis) with separate worker replicas.

## ADR-002: Embedded Streamable HTTP MCP Server (`POST /mcp`)
- **Decision:** Expose MCP (`2025-03-26` Streamable HTTP JSON-RPC 2.0) directly inside `apps/api` reusing `middleware.RequireAuth` (`Bearer ak_live_...`) and invoking existing authenticated Go handlers in-process.
- **Why:** Eliminates code duplication between REST and MCP, guarantees identical tenant isolation and credit accounting, and requires zero local binaries for clients.
- **Safety Invariant:** Zero destructive operations (`delete_*`, `disconnect_*`, billing/password mutations) are registered in `mcpToolCatalog()`, and live public publishing requires explicit boolean confirmation parameters.

## ADR-003: Bounded Render Worker Pool + Startup Crash Recovery + Idempotency
- **Decision:** Gate 1080p renders behind a bounded semaphore (`MAX_CONCURRENT_RENDERS`), auto-refund orphaned `queued`/`rendering` rows on boot (`RecoverOrphanedRenders`), and enforce 24-hour `Idempotency-Key` deduplication on credit-bearing and external publish mutations.
- **Why:** Prevents OOM crashes under burst traffic, guarantees users never lose video credits after a container restart, and eliminates duplicate YouTube/Instagram uploads on flaky client networks.

## ADR-004: Atomic Claim Locking for Scheduled Social Publishes
- **Decision:** Scheduled Instagram Reels dispatches claim rows atomically via `UPDATE scheduled_posts SET status='dispatching' WHERE id=? AND status IN ('scheduled','failed')`, verify `RowsAffected == 1`, and use exponential backoff (2m → 6m → 18m) before transitioning to a dead-letter `failed` state.
- **Why:** Prevents duplicate social posts across overlapping cron ticks or manual retries while keeping `GET /api/v1/schedule` strictly read-only.
