package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/middleware"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/security"
)

func (s *Server) StartBackgroundCron(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_, _ = s.dispatchDueScheduledReels("")
			}
		}
	}()
}

func (s *Server) getScheduledReelByID(userID, postID string) map[string]any {
	var (
		id, uID, projID, igHandle, caption, hashtags, schedFor, tz, status, createdAt, updatedAt string
		projTitle, aspect, primaryTpl                                                            string
		durSec, doiInt, retryCnt                                                                 int
		renderID, contID, mediaID, permalink, errMsg, pubAt, mp4Path                             sql.NullString
	)
	err := s.DB.QueryRow(`
		SELECT sp.id, sp.user_id, sp.project_id, sp.render_id, sp.ig_handle,
		       sp.caption, sp.hashtags, sp.scheduled_for, sp.timezone, sp.status,
		       sp.ig_container_id, sp.ig_media_id, sp.ig_permalink, sp.doi_auto_comment,
		       sp.retry_count, sp.error_message, sp.published_at, sp.created_at, sp.updated_at,
		       vp.title, vp.aspect_ratio, vp.duration_sec, vp.primary_template, vp.mp4_path
		FROM scheduled_posts sp
		JOIN video_projects vp ON vp.id = sp.project_id
		WHERE sp.id = ? AND sp.user_id = ?
		LIMIT 1`, postID, userID).Scan(
		&id, &uID, &projID, &renderID, &igHandle,
		&caption, &hashtags, &schedFor, &tz, &status,
		&contID, &mediaID, &permalink, &doiInt,
		&retryCnt, &errMsg, &pubAt, &createdAt, &updatedAt,
		&projTitle, &aspect, &durSec, &primaryTpl, &mp4Path,
	)
	if err != nil {
		return nil
	}
	return formatScheduledRow(
		id, uID, projID, projTitle, aspect, durSec, primaryTpl, mp4Path,
		renderID, igHandle, caption, hashtags, schedFor, tz, status,
		contID, mediaID, permalink, doiInt, retryCnt, errMsg, pubAt, createdAt, updatedAt,
	)
}

func formatScheduledRow(
	id, uID, projID, projTitle, aspect string, durSec int, primaryTpl string, mp4Path sql.NullString,
	renderID sql.NullString, igHandle, caption, hashtags, schedFor, tz, status string,
	contID, mediaID, permalink sql.NullString, doiInt, retryCnt int,
	errMsg, pubAt sql.NullString, createdAt, updatedAt string,
) map[string]any {
	if aspect != "16:9" {
		aspect = "9:16"
	}
	if primaryTpl == "" {
		primaryTpl = "diagram_flow"
	}
	if tz == "" {
		tz = "Asia/Kolkata"
	}
	if updatedAt == "" {
		updatedAt = createdAt
	}
	var mp4URL any
	if mp4Path.Valid && mp4Path.String != "" {
		if strings.HasPrefix(mp4Path.String, "/api/") {
			mp4URL = mp4Path.String
		} else {
			mp4URL = fmt.Sprintf("/api/v1/projects/%s/video", projID)
		}
	}
	return map[string]any{
		"id":              id,
		"userId":          uID,
		"projectId":       projID,
		"projectTitle":    projTitle,
		"aspectRatio":     aspect,
		"durationSec":     durSec,
		"primaryTemplate": primaryTpl,
		"mp4Url":          mp4URL,
		"renderId":        nullStrPtr(renderID),
		"igHandle":        igHandle,
		"caption":         caption,
		"hashtags":        hashtags,
		"scheduledFor":    schedFor,
		"timezone":        tz,
		"status":          status,
		"igContainerId":   nullStrPtr(contID),
		"igMediaId":       nullStrPtr(mediaID),
		"igPermalink":     nullStrPtr(permalink),
		"doiAutoComment":  doiInt != 0,
		"retryCount":      retryCnt,
		"errorMessage":    nullStrPtr(errMsg),
		"publishedAt":     nullStrPtr(pubAt),
		"createdAt":       createdAt,
		"updatedAt":       updatedAt,
	}
}

func (s *Server) executeScheduledDispatch(userID, postID string, simulateFailure bool) (map[string]any, int, error) {
	existing := s.getScheduledReelByID(userID, postID)
	if existing == nil {
		return nil, http.StatusNotFound, fmt.Errorf("Scheduled Reel not found in your isolated workspace.")
	}

	projID, _ := existing["projectId"].(string)
	retryCount, _ := existing["retryCount"].(int)
	nowIso := time.Now().UTC().Format(time.RFC3339Nano)

	// Atomic claim lock prevents duplicate dispatch across concurrent cron ticks or manual retries
	claimRes, claimErr := s.DB.Exec(`
		UPDATE scheduled_posts
		SET status = 'dispatching', updated_at = ?
		WHERE id = ? AND user_id = ? AND status IN ('scheduled', 'failed')`,
		nowIso, postID, userID,
	)
	if claimErr != nil {
		return nil, http.StatusInternalServerError, fmt.Errorf("Failed to lock scheduled post for dispatch.")
	}
	if affected, _ := claimRes.RowsAffected(); affected == 0 {
		return s.getScheduledReelByID(userID, postID), http.StatusConflict, nil
	}

	acc := s.getMemberInstagramAccount(userID)
	isExp := false
	if acc != nil {
		isExp, _ = acc["isExpired"].(bool)
	}

	if simulateFailure || acc == nil || isExp {
		reason := "Simulated Meta Graph API container timeout — ready for retry."
		if acc == nil {
			reason = "Instagram Creator/Business account disconnected before scheduled slot."
		} else if isExp {
			reason = "60-day Meta OAuth bearer token expired before scheduled dispatch."
		}
		_, _ = s.DB.Exec(`
			UPDATE scheduled_posts
			SET status = 'failed', retry_count = ?, error_message = ?, updated_at = ?
			WHERE id = ? AND user_id = ?`,
			retryCount+1, reason, nowIso, postID, userID,
		)
		return s.getScheduledReelByID(userID, postID), http.StatusOK, nil
	}

	cHex, _ := security.RandomHex(5)
	mHex, _ := security.RandomHex(5)
	codeHex, _ := security.RandomHex(4)
	contID := "ig_cnt_" + cHex
	mediaID := "ig_med_" + mHex
	permalink := fmt.Sprintf("https://www.instagram.com/reel/ANM%s/", strings.ToUpper(codeHex))

	sbMode, _ := acc["sandboxMode"].(bool)
	if !sbMode {
		// LIVE SCHEDULED REELS PUBLISH: Cloudinary staging + Meta Graph API v21.0
		var encToken, igUserID string
		tokErr := s.DB.QueryRow(`
			SELECT encrypted_token, ig_user_id
			FROM social_accounts
			WHERE user_id = ? AND platform = 'instagram' AND status = 'active'
			ORDER BY rowid DESC LIMIT 1`, userID).Scan(&encToken, &igUserID)
		plainToken, decErr := security.DecryptAESGCM(encToken, s.Cfg.VaultEncryptionSecret)
		mp4Path, mp4Err := s.resolveProjectRenderedMP4Path(userID, projID)

		var liveErr error
		if tokErr != nil || decErr != nil || plainToken == "" || igUserID == "" {
			liveErr = fmt.Errorf("Instagram account credentials missing or undecryptable.")
		} else if mp4Err != nil {
			liveErr = mp4Err
		} else {
			publicVideoURL, upErr := s.uploadMP4ToCloudinary(mp4Path, "sched_"+projID+"_"+postID)
			if upErr != nil {
				liveErr = upErr
			} else {
				captionStr, _ := existing["caption"].(string)
				hashtagsStr, _ := existing["hashtags"].(string)
				fullCaption := strings.TrimSpace(captionStr)
				if hashtagsStr != "" && !strings.Contains(fullCaption, hashtagsStr) {
					fullCaption = fullCaption + "\n\n" + hashtagsStr
				}
				realContID, realMediaID, realPermalink, igErr := publishReelToInstagramGraph(igUserID, plainToken, publicVideoURL, fullCaption)
				if igErr != nil {
					liveErr = igErr
				} else {
					contID = realContID
					mediaID = realMediaID
					if realPermalink != "" {
						permalink = realPermalink
					} else {
						handleStr, _ := acc["handle"].(string)
						permalink = "https://www.instagram.com/" + strings.TrimPrefix(handleStr, "@") + "/reels/"
					}
				}
			}
		}

		if liveErr != nil {
			nextRetries := retryCount + 1
			nextStatus := "failed"
			nextSched := ""
			// Exponential backoff retry up to 3 attempts (2m, 6m, 18m), then Dead-Letter failed state
			if nextRetries < 3 {
				backoffMin := 2
				for i := 1; i < nextRetries; i++ {
					backoffMin *= 3
				}
				nextStatus = "scheduled"
				nextSched = time.Now().UTC().Add(time.Duration(backoffMin) * time.Minute).Format(time.RFC3339Nano)
				_, _ = s.DB.Exec(`
					UPDATE scheduled_posts
					SET status = ?, scheduled_for = ?, retry_count = ?, error_message = ?, updated_at = ?
					WHERE id = ? AND user_id = ?`,
					nextStatus, nextSched, nextRetries, liveErr.Error(), nowIso, postID, userID,
				)
			} else {
				_, _ = s.DB.Exec(`
					UPDATE scheduled_posts
					SET status = 'failed', retry_count = ?, error_message = ?, updated_at = ?
					WHERE id = ? AND user_id = ?`,
					nextRetries, "Dead-letter after 3 attempts: "+liveErr.Error(), nowIso, postID, userID,
				)
			}
			return s.getScheduledReelByID(userID, postID), http.StatusOK, nil
		}
		middleware.Metrics.PublishesIGTotal.Add(1)
	}

	_, _ = s.DB.Exec(`
		UPDATE scheduled_posts
		SET status = 'published',
		    ig_container_id = ?,
		    ig_media_id = ?,
		    ig_permalink = ?,
		    error_message = NULL,
		    published_at = ?,
		    updated_at = ?
		WHERE id = ? AND user_id = ?`,
		contID, mediaID, permalink, nowIso, nowIso, postID, userID,
	)
	_, _ = s.DB.Exec("UPDATE video_projects SET status = 'published', updated_at = ? WHERE id = ? AND user_id = ?", nowIso, projID, userID)

	return s.getScheduledReelByID(userID, postID), http.StatusOK, nil
}

func (s *Server) dispatchDueScheduledReels(targetUserID string) (int, int) {
	nowIso := time.Now().UTC().Format(time.RFC3339Nano)
	var rows *sql.Rows
	var err error
	if targetUserID != "" {
		rows, err = s.DB.Query(`
			SELECT id, user_id FROM scheduled_posts
			WHERE user_id = ? AND status = 'scheduled' AND scheduled_for <= ?
			ORDER BY scheduled_for ASC LIMIT 25`, targetUserID, nowIso)
	} else {
		rows, err = s.DB.Query(`
			SELECT id, user_id FROM scheduled_posts
			WHERE status = 'scheduled' AND scheduled_for <= ?
			ORDER BY scheduled_for ASC LIMIT 50`, nowIso)
	}
	if err != nil {
		return 0, 0
	}

	type dueItem struct {
		id     string
		userID string
	}
	var due []dueItem
	for rows.Next() {
		var d dueItem
		if rows.Scan(&d.id, &d.userID) == nil {
			due = append(due, d)
		}
	}
	rows.Close()

	dispatched := 0
	failed := 0
	for _, item := range due {
		res, _, err := s.executeScheduledDispatch(item.userID, item.id, false)
		if err != nil || res == nil {
			failed++
			continue
		}
		if st, _ := res["status"].(string); st == "published" {
			dispatched++
		} else {
			failed++
		}
	}
	return dispatched, failed
}

func (s *Server) listMemberScheduledPayload(userID, statusFilter, monthFilter string) map[string]any {
	// Strictly read-only GET handler (background cron & POST /api/v1/schedule/run-due handle dispatches)

	rows, err := s.DB.Query(`
		SELECT sp.id, sp.user_id, sp.project_id, sp.render_id, sp.ig_handle,
		       sp.caption, sp.hashtags, sp.scheduled_for, sp.timezone, sp.status,
		       sp.ig_container_id, sp.ig_media_id, sp.ig_permalink, sp.doi_auto_comment,
		       sp.retry_count, sp.error_message, sp.published_at, sp.created_at, sp.updated_at,
		       vp.title, vp.aspect_ratio, vp.duration_sec, vp.primary_template, vp.mp4_path
		FROM scheduled_posts sp
		JOIN video_projects vp ON vp.id = sp.project_id
		WHERE sp.user_id = ? AND sp.status != 'cancelled'
		ORDER BY sp.scheduled_for ASC`, userID)

	allPosts := []map[string]any{}
	if err == nil {
		for rows.Next() {
			var (
				id, uID, projID, igHandle, caption, hashtags, schedFor, tz, status, createdAt, updatedAt string
				projTitle, aspect, primaryTpl                                                            string
				durSec, doiInt, retryCnt                                                                 int
				renderID, contID, mediaID, permalink, errMsg, pubAt, mp4Path                             sql.NullString
			)
			if rows.Scan(
				&id, &uID, &projID, &renderID, &igHandle,
				&caption, &hashtags, &schedFor, &tz, &status,
				&contID, &mediaID, &permalink, &doiInt,
				&retryCnt, &errMsg, &pubAt, &createdAt, &updatedAt,
				&projTitle, &aspect, &durSec, &primaryTpl, &mp4Path,
			) == nil {
				allPosts = append(allPosts, formatScheduledRow(
					id, uID, projID, projTitle, aspect, durSec, primaryTpl, mp4Path,
					renderID, igHandle, caption, hashtags, schedFor, tz, status,
					contID, mediaID, permalink, doiInt, retryCnt, errMsg, pubAt, createdAt, updatedAt,
				))
			}
		}
		rows.Close()
	}

	schCnt, pubCnt, failCnt := 0, 0, 0
	filtered := []map[string]any{}
	for _, p := range allPosts {
		st, _ := p["status"].(string)
		switch st {
		case "scheduled":
			schCnt++
		case "published":
			pubCnt++
		case "failed":
			failCnt++
		}
		if statusFilter != "" && statusFilter != "all" && st != statusFilter {
			continue
		}
		if monthFilter != "" {
			sf, _ := p["scheduledFor"].(string)
			if !strings.HasPrefix(sf, monthFilter) {
				continue
			}
		}
		filtered = append(filtered, p)
	}

	projects := s.listUserProjects(userID)
	eligible := make([]map[string]any, 0, len(projects))
	for _, pr := range projects {
		hasMP4 := pr.Mp4Path != nil && *pr.Mp4Path != ""
		if !hasMP4 {
			if lr := s.getLatestRenderForProject(userID, pr.ID); lr != nil && lr.Status == "completed" {
				hasMP4 = true
			}
		}
		eligible = append(eligible, map[string]any{
			"id":              pr.ID,
			"title":           pr.Title,
			"aspectRatio":     pr.AspectRatio,
			"durationSec":     pr.DurationSec,
			"primaryTemplate": pr.PrimaryTemplate,
			"status":          pr.Status,
			"hasMp4":          hasMP4,
		})
	}

	return map[string]any{
		"posts":            filtered,
		"eligibleProjects": eligible,
		"summary": map[string]any{
			"total":     len(allPosts),
			"scheduled": schCnt,
			"published": pubCnt,
			"failed":    failCnt,
		},
	}
}

func (s *Server) HandleListSchedule(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	st := r.URL.Query().Get("status")
	if st == "" {
		st = "all"
	}
	month := r.URL.Query().Get("month")
	writeJSON(w, http.StatusOK, s.listMemberScheduledPayload(u.ID, st, month))
}

func (s *Server) HandleGetScheduledItem(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	id := chi.URLParam(r, "id")
	post := s.getScheduledReelByID(u.ID, id)
	if post == nil {
		writeError(w, http.StatusNotFound, "Scheduled Reel not found in your isolated workspace.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"post": post})
}

func (s *Server) HandlePatchScheduledItem(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	id := chi.URLParam(r, "id")

	existing := s.getScheduledReelByID(u.ID, id)
	if existing == nil {
		writeError(w, http.StatusNotFound, "Scheduled Reel not found in your isolated workspace.")
		return
	}

	var body struct {
		ScheduledFor   *string `json:"scheduledFor"`
		Caption        *string `json:"caption"`
		Timezone       *string `json:"timezone"`
		DOIAutoComment *bool   `json:"doiAutoComment"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid schedule update payload.")
		return
	}

	nextSched, _ := existing["scheduledFor"].(string)
	if body.ScheduledFor != nil {
		t, err := parseFlexibleISO(*body.ScheduledFor)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"code":  "INVALID_SCHEDULE_TIME",
				"error": "Invalid scheduledFor timestamp.",
			})
			return
		}
		nextSched = t.UTC().Format(time.RFC3339Nano)
	}

	nextCap, _ := existing["caption"].(string)
	if body.Caption != nil {
		c := strings.TrimSpace(*body.Caption)
		if len(c) < 3 || len(c) > 2200 {
			writeError(w, http.StatusBadRequest, "Caption must be between 3 and 2,200 characters.")
			return
		}
		nextCap = c
	}

	nextTZ, _ := existing["timezone"].(string)
	if body.Timezone != nil && strings.TrimSpace(*body.Timezone) != "" {
		nextTZ = strings.TrimSpace(*body.Timezone)
	}

	doiBool, _ := existing["doiAutoComment"].(bool)
	if body.DOIAutoComment != nil {
		doiBool = *body.DOIAutoComment
	}
	doiInt := 0
	if doiBool {
		doiInt = 1
	}

	nowIso := time.Now().UTC().Format(time.RFC3339Nano)
	_, _ = s.DB.Exec(`
		UPDATE scheduled_posts
		SET scheduled_for = ?, caption = ?, timezone = ?, doi_auto_comment = ?, updated_at = ?
		WHERE id = ? AND user_id = ?`,
		nextSched, nextCap, nextTZ, doiInt, nowIso, id, u.ID,
	)

	writeJSON(w, http.StatusOK, map[string]any{
		"status": "updated",
		"post":   s.getScheduledReelByID(u.ID, id),
	})
}

func (s *Server) HandleDeleteScheduledItem(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	id := chi.URLParam(r, "id")

	existing := s.getScheduledReelByID(u.ID, id)
	if existing == nil {
		writeError(w, http.StatusNotFound, "Scheduled Reel not found in your isolated workspace.")
		return
	}

	projID, _ := existing["projectId"].(string)
	nowIso := time.Now().UTC().Format(time.RFC3339Nano)

	_, _ = s.DB.Exec("DELETE FROM scheduled_posts WHERE id = ? AND user_id = ?", id, u.ID)
	_, _ = s.DB.Exec(`
		UPDATE video_projects
		SET status = CASE WHEN status = 'scheduled' THEN 'rendered' ELSE status END,
		    updated_at = ?
		WHERE id = ? AND user_id = ?`, nowIso, projID, u.ID)

	writeJSON(w, http.StatusOK, map[string]any{
		"status": "cancelled",
		"id":     id,
	})
}

func (s *Server) HandleDispatchScheduledItem(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	id := chi.URLParam(r, "id")

	var body struct {
		SimulateFailure bool `json:"simulateFailure"`
	}
	_ = decodeJSON(r, &body)

	post, status, err := s.executeScheduledDispatch(u.ID, id, body.SimulateFailure && s.Cfg.Env != "production")
	if err != nil {
		writeError(w, status, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status": post["status"],
		"post":   post,
	})
}

func (s *Server) HandleRunDueSchedule(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	disp, fail := s.dispatchDueScheduledReels(u.ID)
	payload := s.listMemberScheduledPayload(u.ID, "all", "")
	payload["status"] = "swept"
	payload["dispatchedCount"] = disp
	payload["failedCount"] = fail
	writeJSON(w, http.StatusOK, payload)
}
