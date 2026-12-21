package handlers

import (
	"bufio"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/config"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/middleware"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/security"
)

type RenderJobRecord struct {
	ID             string   `json:"id"`
	ProjectID      string   `json:"projectId"`
	UserID         string   `json:"userId"`
	AspectRatio    string   `json:"aspectRatio"`
	FPS            int      `json:"fps"`
	Status         string   `json:"status"`
	ProgressPct    int      `json:"progressPct"`
	CurrentStep    string   `json:"currentStep"`
	OutputMp4URL   *string  `json:"outputMp4Url"`
	FileSizeBytes  int64    `json:"fileSizeBytes"`
	DurationMs     int      `json:"durationMs"`
	TotalFrames    int      `json:"totalFrames"`
	CreditsCharged int      `json:"creditsCharged"`
	RefundTxID     *string  `json:"refundTxId"`
	ErrorMessage   *string  `json:"errorMessage"`
	WorkerTrace    []string `json:"workerTrace"`
	CreatedAt      string   `json:"createdAt"`
	CompletedAt    *string  `json:"completedAt"`
}

func CalculateRenderCreditCost(durationSec int) (int, string) {
	if durationSec <= 35 {
		return 1, "30s Explainer Reel"
	}
	if durationSec <= 70 {
		return 2, "60s Explainer Reel"
	}
	return 3, "90s Deep-Dive Reel"
}

func (s *Server) getLatestRenderForProject(userID, projectID string) *RenderJobRecord {
	var (
		rec         RenderJobRecord
		outPath     sql.NullString
		refundTx    sql.NullString
		errMsg      sql.NullString
		traceRaw    string
		completedAt sql.NullString
	)
	err := s.DB.QueryRow(`
		SELECT id, project_id, user_id, aspect_ratio, fps, status, progress_pct,
		       current_step, output_mp4_path, file_size_bytes, duration_ms, total_frames,
		       credits_charged, refund_tx_id, error_message, worker_trace, created_at, completed_at
		FROM renders
		WHERE project_id = ? AND user_id = ?
		ORDER BY created_at DESC
		LIMIT 1`, projectID, userID).Scan(
		&rec.ID, &rec.ProjectID, &rec.UserID, &rec.AspectRatio, &rec.FPS, &rec.Status, &rec.ProgressPct,
		&rec.CurrentStep, &outPath, &rec.FileSizeBytes, &rec.DurationMs, &rec.TotalFrames,
		&rec.CreditsCharged, &refundTx, &errMsg, &traceRaw, &rec.CreatedAt, &completedAt,
	)
	if err != nil {
		return nil
	}

	if rec.AspectRatio != "16:9" {
		rec.AspectRatio = "9:16"
	}
	_ = json.Unmarshal([]byte(traceRaw), &rec.WorkerTrace)
	if rec.WorkerTrace == nil {
		rec.WorkerTrace = []string{}
	}
	if rec.Status == "completed" && outPath.Valid && outPath.String != "" {
		u := fmt.Sprintf("/api/v1/projects/%s/video?renderId=%s", rec.ProjectID, url.QueryEscape(rec.ID))
		rec.OutputMp4URL = &u
	}
	if refundTx.Valid && refundTx.String != "" {
		v := refundTx.String
		rec.RefundTxID = &v
	}
	if errMsg.Valid && errMsg.String != "" {
		v := errMsg.String
		rec.ErrorMessage = &v
	}
	if completedAt.Valid && completedAt.String != "" {
		v := completedAt.String
		rec.CompletedAt = &v
	}
	return &rec
}

func (s *Server) getRecentCreditLedger(userID string, limit int) []map[string]any {
	rows, err := s.DB.Query(`
		SELECT id, delta, balance_after, reason, project_id, created_at
		FROM credit_ledger
		WHERE user_id = ?
		ORDER BY created_at DESC
		LIMIT ?`, userID, limit)
	if err != nil {
		return []map[string]any{}
	}
	defer rows.Close()

	out := []map[string]any{}
	for rows.Next() {
		var id, reason, createdAt string
		var delta, bal int
		var projID sql.NullString
		if err := rows.Scan(&id, &delta, &bal, &reason, &projID, &createdAt); err != nil {
			continue
		}
		var pid any
		if projID.Valid && projID.String != "" {
			pid = projID.String
		}
		out = append(out, map[string]any{
			"id":           id,
			"delta":        delta,
			"balanceAfter": bal,
			"reason":       reason,
			"projectId":    pid,
			"createdAt":    createdAt,
		})
	}
	return out
}

func (s *Server) HandleGetRenderStatus(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	id := chi.URLParam(r, "id")

	proj, err := s.getUserProjectByID(u.ID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Project not found in your isolated workspace.")
		return
	}

	totalMs := 0
	for _, sc := range proj.Scenes {
		totalMs += sc.DurationMs
	}
	durSec := proj.DurationSec
	if durSec <= 0 {
		durSec = int(math.Max(10, math.Round(float64(totalMs)/1000.0)))
	}
	reqCredits, tierLabel := CalculateRenderCreditCost(durSec)

	writeJSON(w, http.StatusOK, map[string]any{
		"project":         proj,
		"latestRender":    s.getLatestRenderForProject(u.ID, id),
		"recentLedger":    s.getRecentCreditLedger(u.ID, 6),
		"creditsBalance":  u.CreditsBalance,
		"requiredCredits": reqCredits,
		"tierLabel":       tierLabel,
	})
}

func (s *Server) HandleStartRender(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	id := chi.URLParam(r, "id")

	proj, err := s.getUserProjectByID(u.ID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Project not found in your isolated workspace.")
		return
	}

	var body struct {
		AspectRatio     string `json:"aspectRatio"`
		FPS             int    `json:"fps"`
		SimulateFailure bool   `json:"simulateFailure"`
	}
	_ = decodeJSON(r, &body)

	aspect := body.AspectRatio
	if aspect == "" {
		aspect = proj.AspectRatio
	}
	if aspect != "9:16" && aspect != "16:9" {
		writeError(w, http.StatusBadRequest, "Invalid aspectRatio.")
		return
	}

	fps := 30
	if body.FPS == 60 {
		fps = 60
	} else if body.FPS != 0 && body.FPS != 30 {
		writeError(w, http.StatusBadRequest, "FPS must be 30 or 60.")
		return
	}

	// Check if already running in a Go goroutine
	if latest := s.getLatestRenderForProject(u.ID, id); latest != nil && (latest.Status == "queued" || latest.Status == "rendering") {
		s.renderMu.Lock()
		running := s.activeRenders[latest.ID]
		s.renderMu.Unlock()
		if running {
			var curBal int
			_ = s.DB.QueryRow("SELECT credits_balance FROM users WHERE id = ?", u.ID).Scan(&curBal)
			writeJSON(w, http.StatusAccepted, map[string]any{
				"status":           "already_rendering",
				"render":           latest,
				"creditsDeducted":  0,
				"remainingBalance": curBal,
				"sseStreamUrl":     fmt.Sprintf("/api/v1/projects/%s/events", id),
			})
			return
		}
	}

	totalMs := 0
	for _, sc := range proj.Scenes {
		if sc.DurationMs > 0 {
			totalMs += sc.DurationMs
		} else {
			totalMs += 5000
		}
	}
	durSec := proj.DurationSec
	if durSec <= 0 {
		durSec = int(math.Max(10, math.Round(float64(totalMs)/1000.0)))
	}
	reqCredits, tierLabel := CalculateRenderCreditCost(durSec)
	totalFrames := int(math.Max(float64(fps*2), math.Ceil((float64(totalMs)/1000.0)*float64(fps))))

	rHex, _ := security.RandomHex(6)
	renderID := "rnd_" + rHex
	txHex, _ := security.RandomHex(5)
	chargeTxID := "tx_rnd_" + txHex
	now := time.Now().UTC()
	nowIso := now.Format(time.RFC3339Nano)
	clock := nowIso[11:23]

	initTrace, _ := json.Marshal([]string{
		fmt.Sprintf("[%s] GO_WORKER_INIT: Deducted %d CR (%s) for %s", clock, reqCredits, chargeTxID, tierLabel),
	})

	tx, err := s.DB.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to start render transaction.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var currentBalance int
	if err := tx.QueryRow("SELECT credits_balance FROM users WHERE id = ?", u.ID).Scan(&currentBalance); err != nil {
		writeError(w, http.StatusNotFound, "User not found.")
		return
	}

	if currentBalance < reqCredits {
		writeJSON(w, http.StatusPaymentRequired, map[string]any{
			"error":           fmt.Sprintf("Not enough credits to export 1080p MP4. Required: %d credits, Current balance: %d credits.", reqCredits, currentBalance),
			"code":            "INSUFFICIENT_CREDITS",
			"requiredCredits": reqCredits,
			"currentBalance":  currentBalance,
		})
		return
	}

	remBalance := currentBalance - reqCredits
	if _, err := tx.Exec("UPDATE users SET credits_balance = ?, updated_at = ? WHERE id = ?", remBalance, nowIso, u.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to deduct credits.")
		return
	}

	if _, err := tx.Exec(`
		INSERT INTO credit_ledger (id, user_id, delta, balance_after, reason, project_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		chargeTxID, u.ID, -reqCredits, remBalance,
		fmt.Sprintf("1080p MP4 Export (%s • %s)", tierLabel, renderID),
		id, nowIso,
	); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to log render ledger entry.")
		return
	}

	if _, err := tx.Exec(`
		INSERT INTO renders (
			id, project_id, user_id, aspect_ratio, fps, status, progress_pct,
			current_step, credits_charged, worker_trace, total_frames, created_at
		) VALUES (?, ?, ?, ?, ?, 'rendering', 6, 'Stage 1/4: Queued on Go Goroutine Render Engine...', ?, ?, ?, ?)`,
		renderID, id, u.ID, aspect, fps, reqCredits, string(initTrace), totalFrames, nowIso,
	); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create render record.")
		return
	}

	_, _ = tx.Exec("UPDATE video_projects SET aspect_ratio = ?, status = 'rendering', updated_at = ? WHERE id = ? AND user_id = ?",
		aspect, nowIso, id, u.ID)

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to commit render job.")
		return
	}

	s.renderMu.Lock()
	s.activeRenders[renderID] = true
	s.renderMu.Unlock()

	simFail := body.SimulateFailure && s.Cfg.Env != "production"
	middleware.Metrics.RendersQueued.Add(1)
	s.renderWG.Add(1)
	go func() {
		defer s.renderWG.Done()
		defer func() {
			s.renderMu.Lock()
			delete(s.activeRenders, renderID)
			s.renderMu.Unlock()
		}()

		// Bounded concurrency backpressure: wait for a worker slot before spawning Chromium/FFmpeg
		if len(s.renderSlots) >= cap(s.renderSlots) {
			s.updateRenderProgress(renderID, 5,
				fmt.Sprintf("Queued: Waiting for available 1080p render worker (%d/%d busy)...", len(s.renderSlots), cap(s.renderSlots)),
				fmt.Sprintf("QUEUE_WAIT: All %d worker slots busy — queued cleanly with backpressure", cap(s.renderSlots)),
			)
		}
		s.renderSlots <- struct{}{}
		middleware.Metrics.RendersQueued.Add(-1)
		middleware.Metrics.RendersActive.Add(1)
		defer func() {
			<-s.renderSlots
			middleware.Metrics.RendersActive.Add(-1)
		}()

		s.executeRenderGoroutine(renderID, u.ID, id, aspect, fps, simFail)
	}()

	created := s.getLatestRenderForProject(u.ID, id)
	writeJSON(w, http.StatusAccepted, map[string]any{
		"status":           "rendering",
		"render":           created,
		"creditsDeducted":  reqCredits,
		"remainingBalance": remBalance,
		"sseStreamUrl":     fmt.Sprintf("/api/v1/projects/%s/events", id),
	})
}

func (s *Server) updateRenderProgress(renderID string, pct int, step string, traceLine string) {
	if traceLine != "" {
		var raw string
		_ = s.DB.QueryRow("SELECT worker_trace FROM renders WHERE id = ?", renderID).Scan(&raw)
		var trace []string
		_ = json.Unmarshal([]byte(raw), &trace)
		clock := time.Now().UTC().Format(time.RFC3339Nano)[11:23]
		trace = append(trace, fmt.Sprintf("[%s] %s", clock, traceLine))
		if len(trace) > 24 {
			trace = trace[len(trace)-24:]
		}
		b, _ := json.Marshal(trace)
		_, _ = s.DB.Exec("UPDATE renders SET progress_pct = ?, current_step = ?, worker_trace = ? WHERE id = ?",
			pct, step, string(b), renderID)
		return
	}
	_, _ = s.DB.Exec("UPDATE renders SET progress_pct = ?, current_step = ? WHERE id = ?", pct, step, renderID)
}

// RecoverOrphanedRenders runs on server boot to clean up any renders interrupted by a previous crash
// and automatically refund their deducted video credits.
func (s *Server) RecoverOrphanedRenders() int {
	rows, err := s.DB.Query(`SELECT id, user_id, project_id FROM renders WHERE status IN ('queued', 'rendering')`)
	if err != nil {
		return 0
	}
	type orphan struct{ id, userID, projectID string }
	var list []orphan
	for rows.Next() {
		var o orphan
		if rows.Scan(&o.id, &o.userID, &o.projectID) == nil {
			list = append(list, o)
		}
	}
	rows.Close()
	for _, o := range list {
		s.autoRefundFailedRender(o.id, o.userID, o.projectID, "Server restarted while render was in progress — credits automatically refunded.")
	}
	// Also recover any scheduled posts interrupted mid-dispatch so they are never stuck in 'dispatching'
	nowIso := time.Now().UTC().Format(time.RFC3339Nano)
	_, _ = s.DB.Exec(`
		UPDATE scheduled_posts
		SET status = 'failed',
		    error_message = 'Server restarted during scheduled dispatch — verify on Instagram before retrying.',
		    updated_at = ?
		WHERE status = 'dispatching'`, nowIso)
	return len(list)
}

func (s *Server) autoRefundFailedRender(renderID, userID, projectID, errMsg string) {
	middleware.Metrics.RendersFailedTotal.Add(1)
	nowIso := time.Now().UTC().Format(time.RFC3339Nano)
	clock := nowIso[11:23]

	tx, err := s.DB.Begin()
	if err != nil {
		return
	}
	defer func() { _ = tx.Rollback() }()

	var charged int
	var existingRefund sql.NullString
	var traceRaw string
	if err := tx.QueryRow("SELECT credits_charged, refund_tx_id, worker_trace FROM renders WHERE id = ? AND user_id = ?", renderID, userID).
		Scan(&charged, &existingRefund, &traceRaw); err != nil {
		return
	}
	if existingRefund.Valid && existingRefund.String != "" {
		return
	}

	var curBal int
	if err := tx.QueryRow("SELECT credits_balance FROM users WHERE id = ?", userID).Scan(&curBal); err != nil {
		return
	}

	nextBal := curBal + charged
	refHex, _ := security.RandomHex(4)
	refTxID := fmt.Sprintf("tx_ref_%s_refunded", refHex)

	var trace []string
	_ = json.Unmarshal([]byte(traceRaw), &trace)
	trace = append(trace, fmt.Sprintf("[%s] ERROR: %s — Triggering Go AutoRefundLedgerWorker()", clock, errMsg))

	if charged > 0 {
		_, _ = tx.Exec("UPDATE users SET credits_balance = ?, updated_at = ? WHERE id = ?", nextBal, nowIso, userID)
		_, _ = tx.Exec(`
			INSERT INTO credit_ledger (id, user_id, delta, balance_after, reason, project_id, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			refTxID, userID, charged, nextBal,
			fmt.Sprintf("Auto-Refund: Failed 1080p Render (%s)", renderID),
			projectID, nowIso,
		)
		trace = append(trace, fmt.Sprintf("[%s] LEDGER: Credited +%d CR to %s (%s). Balance: %d CR [SUCCESS]", clock, charged, userID, refTxID, nextBal))
	}

	tb, _ := json.Marshal(trace)
	_, _ = tx.Exec(`
		UPDATE renders
		SET status = 'failed',
		    current_step = 'Render interrupted — credits automatically refunded',
		    refund_tx_id = ?,
		    error_message = ?,
		    worker_trace = ?,
		    completed_at = ?
		WHERE id = ?`, refTxID, errMsg, string(tb), nowIso, renderID)

	_, _ = tx.Exec(`
		UPDATE video_projects
		SET status = CASE WHEN mp4_path IS NOT NULL AND mp4_path != '' THEN 'rendered' ELSE 'draft' END,
		    updated_at = ?
		WHERE id = ? AND user_id = ?`, nowIso, projectID, userID)

	_ = tx.Commit()
}

var (
	reRemotionRatio = regexp.MustCompile(`(?i)(?:Rendered|Encoded|Stitching)\s+(\d+)\s*/\s*(\d+)`)
	reRemotionPct   = regexp.MustCompile(`(\d{1,3})%`)
)

func (s *Server) executeRenderGoroutine(renderID, userID, projectID, aspectRatio string, fps int, simulateFailure bool) {
	ttsInPath := filepath.Join(s.Cfg.RendersDir, renderID+"-tts-in.json")
	ttsOutPath := filepath.Join(s.Cfg.RendersDir, renderID+"-tts-out.json")
	propsPath := filepath.Join(s.Cfg.RendersDir, renderID+"-props.json")
	outputMp4Path := filepath.Join(s.Cfg.RendersDir, renderID+".mp4")

	defer func() {
		_ = os.Remove(ttsInPath)
		_ = os.Remove(ttsOutPath)
		_ = os.Remove(propsPath)
		for _, subDir := range []string{"audio", "scenes"} {
			dir := filepath.Join(s.Cfg.EngineRoot, "public", subDir)
			if entries, err := os.ReadDir(dir); err == nil {
				for _, ent := range entries {
					if strings.HasPrefix(ent.Name(), renderID+"_") {
						_ = os.Remove(filepath.Join(dir, ent.Name()))
					}
				}
			}
		}
	}()

	proj, err := s.getUserProjectByID(userID, projectID)
	if err != nil {
		s.autoRefundFailedRender(renderID, userID, projectID, "Project deleted before render started.")
		return
	}

	var primaryColor, accentColor, displayFont, watermarkText string
	err = s.DB.QueryRow(`
		SELECT primary_color, accent_color, display_font, watermark_text
		FROM brand_kits WHERE user_id = ?`, userID).
		Scan(&primaryColor, &accentColor, &displayFont, &watermarkText)
	if err != nil {
		primaryColor = "#FF4F28"
		accentColor = "#F59E0B"
		displayFont = "Space Grotesk"
		watermarkText = "Animora Studio"
	}

	edgeVoiceID := "en-US-ChristopherNeural"
	if v, ok := FindVoicePersona(proj.VoiceID); ok {
		if v.Provider == "edge_tts" {
			edgeVoiceID = v.VoiceID
		} else if v.FallbackEdgeVoiceID != "" {
			edgeVoiceID = v.FallbackEdgeVoiceID
		}
	}

	elevenKey := ""
	if config.IsRealAPIKey(s.Cfg.ElevenLabsAPIKey) {
		elevenKey = s.Cfg.ElevenLabsAPIKey
	}
	var byokEleven sql.NullString
	if s.DB.QueryRow("SELECT byok_elevenlabs_encrypted FROM user_account_vault WHERE user_id = ?", userID).Scan(&byokEleven) == nil && byokEleven.Valid && byokEleven.String != "" {
		if dec, decErr := security.DecryptAESGCM(byokEleven.String, s.Cfg.VaultEncryptionSecret); decErr == nil && config.IsRealAPIKey(dec) {
			elevenKey = dec
		}
	}

	ttsLabel := edgeVoiceID
	if proj.VoiceEngine == "elevenlabs" && elevenKey != "" {
		ttsLabel = fmt.Sprintf("ElevenLabs Pro (%s)", proj.VoiceID)
	}

	s.updateRenderProgress(renderID, 12,
		fmt.Sprintf("Stage 1/4: Synthesizing neural voiceover (%s)...", ttsLabel),
		fmt.Sprintf("STAGE_02_TTS: Synthesizing %d scene voiceovers via %s", len(proj.Scenes), ttsLabel),
	)

	ttsInBytes, _ := json.MarshalIndent(map[string]any{
		"renderId":         renderID,
		"voiceEngine":      proj.VoiceEngine,
		"voiceId":          proj.VoiceID,
		"edgeVoiceId":      edgeVoiceID,
		"elevenlabsApiKey": elevenKey,
		"voiceSpeed":       proj.VoiceSpeed,
		"scenes":           proj.Scenes,
	}, "", "  ")
	if err := os.WriteFile(ttsInPath, ttsInBytes, 0644); err != nil {
		s.autoRefundFailedRender(renderID, userID, projectID, err.Error())
		return
	}

	synthScript := filepath.Join(s.Cfg.EngineRoot, "scripts", "synthesize-scenes.mjs")
	if err := runStreamingCmd("node", []string{synthScript, "--input=" + ttsInPath, "--output=" + ttsOutPath}, s.Cfg.EngineRoot, func(line string) {
		if strings.HasPrefix(line, "TTS_PROGRESS:") {
			var info struct {
				SceneIndex  int     `json:"sceneIndex"`
				TotalScenes int     `json:"totalScenes"`
				DurationMs  float64 `json:"durationMs"`
			}
			if json.Unmarshal([]byte(strings.TrimPrefix(line, "TTS_PROGRESS:")), &info) == nil && info.TotalScenes > 0 {
				pct := 12 + int(math.Round((float64(info.SceneIndex)/float64(info.TotalScenes))*24.0))
				s.updateRenderProgress(renderID, pct,
					fmt.Sprintf("Stage 1/4: Voiceover synced for Scene %d of %d", info.SceneIndex, info.TotalScenes),
					fmt.Sprintf("TTS_SYNC: Scene %d/%d (%.1fs)", info.SceneIndex, info.TotalScenes, info.DurationMs/1000.0),
				)
			}
		}
	}); err != nil {
		s.autoRefundFailedRender(renderID, userID, projectID, err.Error())
		return
	}

	if simulateFailure {
		s.updateRenderProgress(renderID, 52,
			"Stage 3/4: Rasterizing 1080p WebGL & SVG vector frames...",
			"STAGE_03_RASTER: Headless Chromium worker started on go-worker-pool-01",
		)
		time.Sleep(450 * time.Millisecond)
		s.autoRefundFailedRender(renderID, userID, projectID, "Worker Error #504 — Headless Chromium Timeout during WebGL vector rasterization")
		return
	}

	ttsOutRaw, err := os.ReadFile(ttsOutPath)
	if err != nil {
		s.autoRefundFailedRender(renderID, userID, projectID, "TTS synthesis output missing.")
		return
	}
	var ttsParsed struct {
		Scenes []SceneData `json:"scenes"`
	}
	if err := json.Unmarshal(ttsOutRaw, &ttsParsed); err != nil || len(ttsParsed.Scenes) == 0 {
		s.autoRefundFailedRender(renderID, userID, projectID, "Malformed TTS scene payload.")
		return
	}

	totalDurationMs := 0
	for _, sc := range ttsParsed.Scenes {
		if sc.DurationMs > 0 {
			totalDurationMs += sc.DurationMs
		} else {
			totalDurationMs += 5000
		}
	}
	totalFrames := int(math.Max(float64(fps*2), math.Ceil((float64(totalDurationMs)/1000.0)*float64(fps))))

	remotionProps := map[string]any{
		"project": map[string]any{
			"project_id":      proj.ID,
			"title":           proj.Title,
			"category_preset": proj.PrimaryTemplate,
			"aspect_ratio":    aspectRatio,
			"fps":             fps,
			"brand_kit": map[string]any{
				"primary_color": primaryColor,
				"accent_color":  accentColor,
				"font_family":   fmt.Sprintf(`%s, "Nirmala UI", "Noto Sans Devanagari", system-ui, sans-serif`, displayFont),
				"brand_name":    watermarkText,
			},
			"caption_config": map[string]any{
				"enabled":         true,
				"style":           proj.SubtitleStyle,
				"font_family":     `Plus Jakarta Sans, "Nirmala UI", "Noto Sans Devanagari", Inter, system-ui, sans-serif`,
				"text_color":      "#FFFFFF",
				"highlight_color": "#F59E0B",
				"position":        "bottom_safe",
			},
			"scenes": ttsParsed.Scenes,
		},
	}

	propsBytes, _ := json.MarshalIndent(remotionProps, "", "  ")
	if err := os.WriteFile(propsPath, propsBytes, 0644); err != nil {
		s.autoRefundFailedRender(renderID, userID, projectID, err.Error())
		return
	}

	// Stage 2: For illustrated_motion scenes without custom artwork, generate per-scene AI illustrations
	for i := range ttsParsed.Scenes {
		sc := &ttsParsed.Scenes[i]
		if sc.SceneType == "illustrated_motion" && strings.TrimSpace(sc.ImageURL) == "" {
			visPrompt := strings.TrimSpace(sc.VisualPrompt)
			if visPrompt == "" {
				visPrompt = strings.TrimSpace(sc.OnScreenHeadline + " — " + sc.NarrationText)
			}
			s.updateRenderProgress(renderID, 38,
				fmt.Sprintf("Stage 2/4: Generating custom AI artwork for Scene %d of %d...", i+1, len(ttsParsed.Scenes)),
				fmt.Sprintf("AI_VISUAL: Generating 1080p artwork for Scene %d/%d", i+1, len(ttsParsed.Scenes)),
			)
			if relImg, imgErr := s.generateSceneArtwork(renderID, i, visPrompt, aspectRatio); imgErr == nil && relImg != "" {
				sc.ImageURL = relImg
			}
		}
	}

	s.updateRenderProgress(renderID, 40,
		fmt.Sprintf("Stage 2/4: Bundling scenes (%d frames)...", totalFrames),
		fmt.Sprintf("STAGE_03_BUNDLE: Prepared %d scenes (%.1fs, %d frames)", len(ttsParsed.Scenes), float64(totalDurationMs)/1000.0, totalFrames),
	)

	remotionCLI := filepath.Join(s.Cfg.EngineRoot, "node_modules", "@remotion", "cli", "remotion-cli.js")
	glBackend := "angle"
	concurrencyFlag := "--concurrency=2"
	if runtime.GOOS == "linux" {
		glBackend = "swangle"
		concurrencyFlag = "--concurrency=1"
	}
	cliArgs := []string{
		remotionCLI,
		"render",
		"src/index.ts",
		"AnimoraVideo",
		outputMp4Path,
		"--props=" + propsPath,
		"--gl=" + glBackend,
		concurrencyFlag,
	}
	chromeCandidates := []string{
		os.Getenv("REMOTION_CHROME_EXECUTABLE"),
		`/usr/bin/chromium`,
		`/usr/bin/chromium-browser`,
		`/usr/bin/google-chrome`,
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
	}
	for _, cp := range chromeCandidates {
		if cp == "" {
			continue
		}
		if _, err := os.Stat(cp); err == nil {
			cliArgs = append(cliArgs, "--browser-executable="+cp)
			break
		}
	}

	lastPct := 42
	resLabel := "1080×1920"
	if aspectRatio == "16:9" {
		resLabel = "1920×1080"
	}
	s.updateRenderProgress(renderID, lastPct,
		fmt.Sprintf("Stage 3/4: Rendering %s H.264 frames...", resLabel),
		"STAGE_04_ENCODE: Spawning headless Chromium + FFmpeg H.264 encoder from Go worker",
	)

	if err := runStreamingCmd("node", cliArgs, s.Cfg.EngineRoot, func(line string) {
		if m := reRemotionRatio.FindStringSubmatch(line); len(m) == 3 {
			done, _ := strconv.Atoi(m[1])
			tot, _ := strconv.Atoi(m[2])
			if tot < 1 {
				tot = 1
			}
			lower := strings.ToLower(line)
			isEnc := strings.Contains(lower, "encoded") || strings.Contains(lower, "stitching")
			mapped := 44 + int(math.Round((float64(done)/float64(tot))*34.0))
			if isEnc {
				mapped = 78 + int(math.Round((float64(done)/float64(tot))*18.0))
			}
			if mapped > lastPct {
				if mapped > 97 {
					mapped = 97
				}
				lastPct = mapped
				stepText := fmt.Sprintf("Stage 3/4: Rendering %s frames (%d/%d)...", resLabel, done, tot)
				if isEnc {
					stepText = fmt.Sprintf("Stage 4/4: Multiplexing H.264 MP4 & AAC audio (%d/%d)...", done, tot)
				}
				s.updateRenderProgress(renderID, lastPct, stepText, "")
			}
		} else if pm := reRemotionPct.FindStringSubmatch(line); len(pm) == 2 {
			lower := strings.ToLower(line)
			// Ignore Webpack bundling percentages so the progress bar doesn't jump prematurely to 94%
			if strings.Contains(lower, "bundl") || strings.Contains(lower, "webpack") || strings.Contains(lower, "copying") {
				return
			}
			rawP, _ := strconv.Atoi(pm[1])
			if rawP > 100 {
				rawP = 100
			}
			mapped := 42 + int(math.Round((float64(rawP)/100.0)*52.0))
			if mapped > lastPct {
				if mapped > 96 {
					mapped = 96
				}
				lastPct = mapped
				s.updateRenderProgress(renderID, lastPct, fmt.Sprintf("Stage 3/4: Encoding 1080p H.264 MP4 (%d%%)...", rawP), "")
			}
		}
	}); err != nil {
		s.autoRefundFailedRender(renderID, userID, projectID, err.Error())
		return
	}

	mp4Stat, err := os.Stat(outputMp4Path)
	if err != nil || mp4Stat.Size() < 1024 {
		s.autoRefundFailedRender(renderID, userID, projectID, "FFmpeg completed without writing valid MP4 output.")
		return
	}

	completedIso := time.Now().UTC().Format(time.RFC3339Nano)
	mp4URL := fmt.Sprintf("/api/v1/projects/%s/video?renderId=%s", projectID, url.QueryEscape(renderID))
	totalSecFinal := int(math.Max(10, math.Round(float64(totalDurationMs)/1000.0)))

	middleware.Metrics.RendersCompletedTotal.Add(1)
	s.updateRenderProgress(renderID, 100,
		"Pipeline Telemetry: 100% Complete — Final 1080p MP4 Ready!",
		fmt.Sprintf("RENDER_OK: Wrote %.2f MB H.264 MP4 (%d frames)", float64(mp4Stat.Size())/(1024.0*1024.0), totalFrames),
	)

	_, _ = s.DB.Exec(`
		UPDATE renders
		SET status = 'completed',
		    progress_pct = 100,
		    current_step = 'Pipeline Telemetry: 100% Complete',
		    output_mp4_path = ?,
		    file_size_bytes = ?,
		    duration_ms = ?,
		    total_frames = ?,
		    completed_at = ?
		WHERE id = ?`,
		outputMp4Path, mp4Stat.Size(), totalDurationMs, totalFrames, completedIso, renderID,
	)

	persistedScenes := make([]SceneData, len(ttsParsed.Scenes))
	for i, sc := range ttsParsed.Scenes {
		sc.VoiceoverURL = ""
		if strings.HasPrefix(sc.ImageURL, "scenes/"+renderID+"_") {
			sc.ImageURL = ""
		}
		persistedScenes[i] = sc
	}
	scBytes, _ := json.Marshal(persistedScenes)

	_, _ = s.DB.Exec(`
		UPDATE video_projects
		SET status = 'rendered',
		    mp4_path = ?,
		    duration_sec = ?,
		    scenes_json = ?,
		    updated_at = ?
		WHERE id = ? AND user_id = ?`,
		mp4URL, totalSecFinal, string(scBytes), completedIso, projectID, userID,
	)
}

func runStreamingCmd(bin string, args []string, cwd string, onLine func(string)) error {
	cmd := exec.Command(bin, args...)
	cmd.Dir = cwd

	pr, pw := io.Pipe()
	cmd.Stdout = pw
	cmd.Stderr = pw

	if err := cmd.Start(); err != nil {
		_ = pw.Close()
		return err
	}

	var tail []string
	doneScan := make(chan struct{})
	go func() {
		defer close(doneScan)
		scanner := bufio.NewScanner(pr)
		scanner.Split(scanCRLFOrCR)
		for scanner.Scan() {
			ln := strings.TrimSpace(scanner.Text())
			if ln != "" {
				tail = append(tail, ln)
				if len(tail) > 6 {
					tail = tail[len(tail)-6:]
				}
				if onLine != nil {
					onLine(ln)
				}
			}
		}
	}()

	err := cmd.Wait()
	_ = pw.Close()
	<-doneScan

	if err != nil {
		return fmt.Errorf("render worker failed: %v (%s)", err, strings.Join(tail, " | "))
	}
	return nil
}

func scanCRLFOrCR(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	for i, b := range data {
		if b == '\n' || b == '\r' {
			return i + 1, data[0:i], nil
		}
	}
	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}

func (s *Server) HandleProjectEventsSSE(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	id := chi.URLParam(r, "id")

	if _, err := s.getUserProjectByID(u.ID, id); err != nil {
		writeError(w, http.StatusNotFound, "Project not found in your isolated workspace.")
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "Streaming unsupported.")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	sendSnapshot := func() bool {
		latest := s.getLatestRenderForProject(u.ID, id)
		var curBal int
		if err := s.DB.QueryRow("SELECT credits_balance FROM users WHERE id = ?", u.ID).Scan(&curBal); err != nil {
			curBal = u.CreditsBalance
		}

		phase := "idle"
		pct := 0
		step := "Ready to export"
		var outURL any
		if latest != nil {
			pct = latest.ProgressPct
			step = latest.CurrentStep
			if latest.OutputMp4URL != nil {
				outURL = *latest.OutputMp4URL
			}
			switch latest.Status {
			case "completed":
				phase = "render_complete"
			case "failed":
				phase = "render_failed"
			default:
				phase = "rendering_mp4"
			}
		}

		payload, _ := json.Marshal(map[string]any{
			"project_id":         id,
			"phase":              phase,
			"progress_pct":       pct,
			"current_step_label": step,
			"output_mp4_url":     outURL,
			"credits_balance":    curBal,
			"render":             latest,
		})

		_, err := fmt.Fprintf(w, "event: progress\ndata: %s\n\n", string(payload))
		if err != nil {
			return true
		}
		flusher.Flush()
		return phase == "render_complete" || phase == "render_failed" || phase == "idle"
	}

	if sendSnapshot() {
		return
	}

	ticker := time.NewTicker(750 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			if sendSnapshot() {
				return
			}
		}
	}
}

func (s *Server) HandleProjectVideoStream(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	id := chi.URLParam(r, "id")

	proj, err := s.getUserProjectByID(u.ID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Project not found in your isolated workspace.")
		return
	}

	renderID := strings.TrimSpace(r.URL.Query().Get("renderId"))
	download := r.URL.Query().Get("download") == "1"

	var filePath sql.NullString
	if renderID != "" {
		_ = s.DB.QueryRow(`
			SELECT output_mp4_path FROM renders
			WHERE id = ? AND project_id = ? AND user_id = ? AND status = 'completed'`,
			renderID, id, u.ID).Scan(&filePath)
	} else {
		_ = s.DB.QueryRow(`
			SELECT output_mp4_path FROM renders
			WHERE project_id = ? AND user_id = ? AND status = 'completed' AND output_mp4_path IS NOT NULL
			ORDER BY completed_at DESC LIMIT 1`,
			id, u.ID).Scan(&filePath)
	}

	resolvedPath := ""
	if filePath.Valid && filePath.String != "" {
		resolvedPath = filePath.String
	} else if proj.Mp4Path != nil && !strings.HasPrefix(*proj.Mp4Path, "/api/") {
		resolvedPath = *proj.Mp4Path
	} else {
		// Fallback for pre-seeded demo project pointing to prototype solar MP4
		fallback := filepath.Join(s.Cfg.RepoRoot, "solar-explainer-video.mp4")
		if proj.Mp4Path != nil && strings.Contains(*proj.Mp4Path, "video-file") {
			resolvedPath = fallback
		}
	}

	if resolvedPath == "" {
		writeError(w, http.StatusNotFound, "No rendered MP4 file found for this project yet.")
		return
	}

	f, err := os.Open(resolvedPath)
	if err != nil {
		writeError(w, http.StatusNotFound, "No rendered MP4 file found for this project yet.")
		return
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to stat MP4 file.")
		return
	}

	safeTitle := reSlugChar.ReplaceAllString(strings.ToLower(proj.Title), "-")
	safeTitle = strings.Trim(safeTitle, "-")
	if safeTitle == "" {
		safeTitle = proj.ID
	}
	dlName := fmt.Sprintf("animora-%s-1080p.mp4", safeTitle)

	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("Accept-Ranges", "bytes")
	if download {
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, dlName))
	}

	http.ServeContent(w, r, dlName, stat.ModTime(), f)
}
