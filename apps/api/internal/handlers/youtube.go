package handlers

import (
	"bytes"
	"crypto/sha1"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rakeshai-dev/ai-video/apps/api/internal/config"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/middleware"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/security"
)

const youtubeOAuthScopes = "https://www.googleapis.com/auth/youtube.upload https://www.googleapis.com/auth/youtube.readonly"

type pendingOAuthState struct {
	UserID        string
	FullName      string
	WorkspaceSlug string
	Provider      string
	ExpiresAt     time.Time
}

var (
	oauthStateMu    sync.Mutex
	oauthStateStore = map[string]pendingOAuthState{}
)

func savePendingOAuthState(state, provider string, u *middleware.AuthenticatedUser) {
	oauthStateMu.Lock()
	defer oauthStateMu.Unlock()
	now := time.Now().UTC()
	for k, v := range oauthStateStore {
		if now.After(v.ExpiresAt) {
			delete(oauthStateStore, k)
		}
	}
	oauthStateStore[state] = pendingOAuthState{
		UserID:        u.ID,
		FullName:      u.FullName,
		WorkspaceSlug: u.WorkspaceSlug,
		Provider:      provider,
		ExpiresAt:     now.Add(15 * time.Minute),
	}
}

func consumePendingOAuthState(state, provider string) (pendingOAuthState, bool) {
	oauthStateMu.Lock()
	defer oauthStateMu.Unlock()
	entry, ok := oauthStateStore[state]
	if !ok {
		return pendingOAuthState{}, false
	}
	delete(oauthStateStore, state)
	if entry.Provider != provider || time.Now().UTC().After(entry.ExpiresAt) {
		return pendingOAuthState{}, false
	}
	return entry, true
}

// resolveProjectRenderedMP4Path returns the absolute local filesystem path of the latest rendered MP4 for a project.
func (s *Server) resolveProjectRenderedMP4Path(userID, projectID string) (string, error) {
	var rawPath sql.NullString
	_ = s.DB.QueryRow(`
		SELECT output_mp4_path
		FROM renders
		WHERE project_id = ? AND user_id = ? AND status = 'completed' AND output_mp4_path IS NOT NULL AND output_mp4_path != ''
		ORDER BY created_at DESC
		LIMIT 1`, projectID, userID).Scan(&rawPath)

	candidate := strings.TrimSpace(rawPath.String)
	if candidate == "" {
		var projMp4 sql.NullString
		_ = s.DB.QueryRow(`SELECT mp4_path FROM video_projects WHERE id = ? AND user_id = ?`, projectID, userID).Scan(&projMp4)
		candidate = strings.TrimSpace(projMp4.String)
	}
	if candidate == "" {
		return "", fmt.Errorf("no rendered MP4 found for this project — please render the video first")
	}

	// Try direct path first, then relative to RendersDir / WebRoot / RepoRoot
	tryPaths := []string{candidate}
	if !filepath.IsAbs(candidate) {
		tryPaths = append(tryPaths,
			filepath.Join(s.Cfg.RendersDir, candidate),
			filepath.Join(s.Cfg.WebRoot, candidate),
			filepath.Join(s.Cfg.RepoRoot, candidate),
		)
	}
	for _, p := range tryPaths {
		if info, err := os.Stat(p); err == nil && !info.IsDir() && info.Size() > 0 {
			return p, nil
		}
	}
	return "", fmt.Errorf("rendered MP4 file not found on disk (%s)", filepath.Base(candidate))
}

func (s *Server) getMemberYouTubeAccount(userID string) map[string]any {
	var (
		id, channelID, channelTitle, customURL, thumbURL string
		encAccess, encRefresh, tokenExpiresAt, status    string
		createdAt, updatedAt                             string
		subCount                                         int64
	)
	err := s.DB.QueryRow(`
		SELECT id, channel_id, channel_title, custom_url, thumbnail_url,
		       subscriber_count, encrypted_access_token, encrypted_refresh_token,
		       token_expires_at, status, created_at, updated_at
		FROM youtube_accounts
		WHERE user_id = ? AND status != 'disconnected'
		ORDER BY rowid DESC
		LIMIT 1`, userID).Scan(
		&id, &channelID, &channelTitle, &customURL, &thumbURL,
		&subCount, &encAccess, &encRefresh,
		&tokenExpiresAt, &status, &createdAt, &updatedAt,
	)
	if err != nil {
		return nil
	}

	var pubCount int64
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM youtube_publishes WHERE user_id = ?`, userID).Scan(&pubCount)

	return map[string]any{
		"id":              id,
		"userId":          userID,
		"channelId":       channelID,
		"channelTitle":    channelTitle,
		"customUrl":       customURL,
		"thumbnailUrl":    thumbURL,
		"subscriberCount": subCount,
		"hasRefreshToken": encRefresh != "",
		"tokenExpiresAt":  tokenExpiresAt,
		"status":          status,
		"publishedCount":  pubCount,
		"createdAt":       createdAt,
		"updatedAt":       updatedAt,
	}
}

func (s *Server) listRecentYouTubePublishes(userID string, limit int) []map[string]any {
	rows, err := s.DB.Query(`
		SELECT id, project_id, channel_id, channel_title, title, description,
		       privacy_status, video_id, video_url, published_at, created_at
		FROM youtube_publishes
		WHERE user_id = ?
		ORDER BY created_at DESC
		LIMIT ?`, userID, limit)
	if err != nil {
		return []map[string]any{}
	}
	defer rows.Close()

	out := []map[string]any{}
	for rows.Next() {
		var id, projID, chID, chTitle, title, desc, privacy, vidID, vidURL, pubAt, createdAt string
		if err := rows.Scan(&id, &projID, &chID, &chTitle, &title, &desc, &privacy, &vidID, &vidURL, &pubAt, &createdAt); err != nil {
			continue
		}
		out = append(out, map[string]any{
			"id":            id,
			"projectId":     projID,
			"channelId":     chID,
			"channelTitle":  chTitle,
			"title":         title,
			"description":   desc,
			"privacyStatus": privacy,
			"videoId":       vidID,
			"videoUrl":      vidURL,
			"publishedAt":   pubAt,
			"createdAt":     createdAt,
		})
	}
	return out
}

func (s *Server) HandleGetYouTubeAccount(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"account":               s.getMemberYouTubeAccount(u.ID),
		"recentPublishes":       s.listRecentYouTubePublishes(u.ID, 6),
		"googleOAuthConfigured": config.IsRealAPIKey(s.Cfg.GoogleClientID) && config.IsRealAPIKey(s.Cfg.GoogleClientSecret),
		"tenantId":              u.ID,
	})
}

func (s *Server) HandleDisconnectYouTube(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	nowIso := time.Now().UTC().Format(time.RFC3339Nano)
	_, _ = s.DB.Exec(`UPDATE youtube_accounts SET status = 'disconnected', updated_at = ? WHERE user_id = ?`, nowIso, u.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "disconnected",
		"account": nil,
	})
}

func (s *Server) HandleYouTubeOAuthStart(w http.ResponseWriter, r *http.Request) {
	u, _ := middleware.ResolveAuthenticatedUser(s.DB, r)
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	if !config.IsRealAPIKey(s.Cfg.GoogleClientID) || !config.IsRealAPIKey(s.Cfg.GoogleClientSecret) {
		http.Redirect(w, r, "/dashboard/integrations?yt_error=google_keys_not_configured", http.StatusFound)
		return
	}

	state, _ := security.RandomHex(20)
	savePendingOAuthState(state, "youtube", u)
	origin := strings.TrimRight(s.Cfg.AppURL, "/")
	redirectURI := origin + "/api/v1/youtube/callback"
	log.Printf("[youtube-oauth] START user=%s redirect_uri=%s", u.ID, redirectURI)

	q := url.Values{}
	q.Set("client_id", s.Cfg.GoogleClientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("response_type", "code")
	q.Set("scope", youtubeOAuthScopes)
	q.Set("access_type", "offline")
	q.Set("prompt", "consent")
	q.Set("include_granted_scopes", "true")
	q.Set("state", state)

	http.SetCookie(w, &http.Cookie{
		Name:     "animora_yt_oauth_state",
		Value:    state,
		Path:     "/",
		MaxAge:   900,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   strings.HasPrefix(strings.ToLower(origin), "https://"),
	})

	http.Redirect(w, r, "https://accounts.google.com/o/oauth2/v2/auth?"+q.Encode(), http.StatusFound)
}

func (s *Server) HandleYouTubeOAuthCallback(w http.ResponseWriter, r *http.Request) {
	if errParam := r.URL.Query().Get("error"); errParam != "" {
		log.Printf("[youtube-oauth] CALLBACK provider error=%s", errParam)
		http.Redirect(w, r, "/dashboard/integrations?yt_error="+url.QueryEscape(errParam), http.StatusFound)
		return
	}

	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	pending, hasPending := consumePendingOAuthState(state, "youtube")

	u, _ := middleware.ResolveAuthenticatedUser(s.DB, r)
	userID := ""
	userFullName := ""
	if u != nil {
		userID = u.ID
		userFullName = u.FullName
	} else if hasPending {
		userID = pending.UserID
		userFullName = pending.FullName
	} else {
		log.Printf("[youtube-oauth] CALLBACK unauthenticated and no pending state")
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	// Accept either server-side single-use state OR matching state cookie
	stateValid := hasPending
	if !stateValid {
		if stateCookie, err := r.Cookie("animora_yt_oauth_state"); err == nil && stateCookie != nil && state != "" {
			stateValid = security.TimingSafeEqual(state, stateCookie.Value)
		}
	}
	if code == "" || state == "" || !stateValid {
		log.Printf("[youtube-oauth] CALLBACK invalid state/code user=%s hasCode=%v stateValid=%v", userID, code != "", stateValid)
		http.Redirect(w, r, "/dashboard/integrations?yt_error=invalid_oauth_state", http.StatusFound)
		return
	}

	origin := strings.TrimRight(s.Cfg.AppURL, "/")
	redirectURI := origin + "/api/v1/youtube/callback"

	form := url.Values{}
	form.Set("code", code)
	form.Set("client_id", s.Cfg.GoogleClientID)
	form.Set("client_secret", s.Cfg.GoogleClientSecret)
	form.Set("redirect_uri", redirectURI)
	form.Set("grant_type", "authorization_code")

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.PostForm("https://oauth2.googleapis.com/token", form)
	if err != nil {
		log.Printf("[youtube-oauth] CALLBACK token exchange network err=%v", err)
		http.Redirect(w, r, "/dashboard/integrations?yt_error=token_exchange_network_error", http.StatusFound)
		return
	}
	defer resp.Body.Close()
	rawTok, _ := io.ReadAll(resp.Body)

	var tokResp struct {
		AccessToken      string `json:"access_token"`
		RefreshToken     string `json:"refresh_token"`
		ExpiresIn        int    `json:"expires_in"`
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}
	if json.Unmarshal(rawTok, &tokResp) != nil || tokResp.AccessToken == "" {
		log.Printf("[youtube-oauth] CALLBACK token exchange failed status=%d err=%s desc=%s", resp.StatusCode, tokResp.Error, tokResp.ErrorDescription)
		errTag := "token_exchange_failed"
		if tokResp.Error != "" {
			errTag = tokResp.Error
		}
		http.Redirect(w, r, "/dashboard/integrations?yt_error="+url.QueryEscape(errTag), http.StatusFound)
		return
	}

	// Fetch authenticated user's YouTube channel metadata
	channelID := "yt_channel_" + userID
	channelTitle := userFullName + " YouTube"
	customURL := ""
	thumbURL := ""
	var subCount int64

	chReq, _ := http.NewRequest(http.MethodGet, "https://www.googleapis.com/youtube/v3/channels?part=snippet,statistics&mine=true", nil)
	chReq.Header.Set("Authorization", "Bearer "+tokResp.AccessToken)
	if chResp, chErr := client.Do(chReq); chErr == nil {
		defer chResp.Body.Close()
		chRaw, _ := io.ReadAll(chResp.Body)
		var chData struct {
			Items []struct {
				ID      string `json:"id"`
				Snippet struct {
					Title      string `json:"title"`
					CustomURL  string `json:"customUrl"`
					Thumbnails struct {
						Default struct {
							URL string `json:"url"`
						} `json:"default"`
					} `json:"thumbnails"`
				} `json:"snippet"`
				Statistics struct {
					SubscriberCount string `json:"subscriberCount"`
				} `json:"statistics"`
			} `json:"items"`
		}
		if json.Unmarshal(chRaw, &chData) == nil && len(chData.Items) > 0 {
			it := chData.Items[0]
			channelID = it.ID
			if it.Snippet.Title != "" {
				channelTitle = it.Snippet.Title
			}
			customURL = it.Snippet.CustomURL
			thumbURL = it.Snippet.Thumbnails.Default.URL
			subCount, _ = strconv.ParseInt(it.Statistics.SubscriberCount, 10, 64)
		}
	}

	encAccess, err := security.EncryptAESGCM(tokResp.AccessToken, s.Cfg.VaultEncryptionSecret)
	if err != nil {
		http.Redirect(w, r, "/dashboard/integrations?yt_error=vault_encrypt_failed", http.StatusFound)
		return
	}
	encRefresh := ""
	if tokResp.RefreshToken != "" {
		encRefresh, _ = security.EncryptAESGCM(tokResp.RefreshToken, s.Cfg.VaultEncryptionSecret)
	} else {
		// Preserve previously stored refresh token if Google omitted it on reconnect
		var prevRefresh sql.NullString
		_ = s.DB.QueryRow(`SELECT encrypted_refresh_token FROM youtube_accounts WHERE user_id = ? AND encrypted_refresh_token != '' ORDER BY rowid DESC LIMIT 1`, userID).Scan(&prevRefresh)
		encRefresh = prevRefresh.String
	}

	now := time.Now().UTC()
	nowIso := now.Format(time.RFC3339Nano)
	expSec := tokResp.ExpiresIn
	if expSec <= 0 {
		expSec = 3600
	}
	expIso := now.Add(time.Duration(expSec) * time.Second).Format(time.RFC3339Nano)

	ytHex, _ := security.RandomHex(6)
	tx, err := s.DB.Begin()
	if err == nil {
		_, _ = tx.Exec(`DELETE FROM youtube_accounts WHERE user_id = ?`, userID)
		_, _ = tx.Exec(`
			INSERT INTO youtube_accounts (
				id, user_id, channel_id, channel_title, custom_url, thumbnail_url,
				subscriber_count, encrypted_access_token, encrypted_refresh_token,
				token_expires_at, status, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'active', ?, ?)`,
			"yt_"+ytHex, userID, channelID, channelTitle, customURL, thumbURL,
			subCount, encAccess, encRefresh, expIso, nowIso, nowIso,
		)
		_ = tx.Commit()
	}

	log.Printf("[youtube-oauth] CONNECTED user=%s channel=%s (%s)", userID, channelTitle, channelID)
	http.SetCookie(w, &http.Cookie{Name: "animora_yt_oauth_state", Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/dashboard/integrations?yt_connected=1", http.StatusFound)
}

func (s *Server) getValidYouTubeAccessToken(userID string) (accessToken, channelID, channelTitle string, err error) {
	var id, encAccess, encRefresh, expStr string
	err = s.DB.QueryRow(`
		SELECT id, channel_id, channel_title, encrypted_access_token, encrypted_refresh_token, token_expires_at
		FROM youtube_accounts
		WHERE user_id = ? AND status = 'active'
		ORDER BY rowid DESC
		LIMIT 1`, userID).Scan(&id, &channelID, &channelTitle, &encAccess, &encRefresh, &expStr)
	if err != nil {
		return "", "", "", fmt.Errorf("no connected YouTube channel found — connect YouTube on the Integrations page first")
	}

	plainAccess, decErr := security.DecryptAESGCM(encAccess, s.Cfg.VaultEncryptionSecret)
	if decErr != nil || plainAccess == "" {
		return "", "", "", fmt.Errorf("failed to decrypt YouTube OAuth token — please reconnect your YouTube channel")
	}

	expTime, _ := time.Parse(time.RFC3339Nano, expStr)
	if !expTime.IsZero() && time.Now().UTC().Before(expTime.Add(-2*time.Minute)) {
		return plainAccess, channelID, channelTitle, nil
	}

	// Token expired or close to expiry — refresh via Google OAuth
	if encRefresh == "" {
		return plainAccess, channelID, channelTitle, nil
	}
	plainRefresh, refErr := security.DecryptAESGCM(encRefresh, s.Cfg.VaultEncryptionSecret)
	if refErr != nil || plainRefresh == "" {
		return plainAccess, channelID, channelTitle, nil
	}

	form := url.Values{}
	form.Set("client_id", s.Cfg.GoogleClientID)
	form.Set("client_secret", s.Cfg.GoogleClientSecret)
	form.Set("refresh_token", plainRefresh)
	form.Set("grant_type", "refresh_token")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, reqErr := client.PostForm("https://oauth2.googleapis.com/token", form)
	if reqErr != nil {
		return "", "", "", fmt.Errorf("failed to refresh expired YouTube token: %v", reqErr)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var refResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		Error       string `json:"error"`
	}
	if json.Unmarshal(raw, &refResp) != nil || refResp.AccessToken == "" {
		return "", "", "", fmt.Errorf("YouTube refresh token rejected (%s) — please reconnect YouTube", refResp.Error)
	}

	newEnc, _ := security.EncryptAESGCM(refResp.AccessToken, s.Cfg.VaultEncryptionSecret)
	expSec := refResp.ExpiresIn
	if expSec <= 0 {
		expSec = 3600
	}
	now := time.Now().UTC()
	_, _ = s.DB.Exec(`UPDATE youtube_accounts SET encrypted_access_token = ?, token_expires_at = ?, updated_at = ? WHERE id = ?`,
		newEnc, now.Add(time.Duration(expSec)*time.Second).Format(time.RFC3339Nano), now.Format(time.RFC3339Nano), id)

	return refResp.AccessToken, channelID, channelTitle, nil
}

func (s *Server) HandlePublishYouTube(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())

	var body struct {
		ProjectID     string   `json:"projectId"`
		Title         string   `json:"title"`
		Description   string   `json:"description"`
		Tags          []string `json:"tags"`
		PrivacyStatus string   `json:"privacyStatus"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid YouTube publish payload.")
		return
	}

	proj, err := s.getUserProjectByID(u.ID, strings.TrimSpace(body.ProjectID))
	if err != nil {
		writeError(w, http.StatusNotFound, "Project not found in your isolated workspace.")
		return
	}

	title := strings.TrimSpace(body.Title)
	if title == "" {
		title = proj.Title
	}
	if titleRunes := []rune(title); len(titleRunes) > 100 {
		title = string(titleRunes[:100])
	}

	description := strings.TrimSpace(body.Description)
	if !strings.Contains(strings.ToLower(description), "#shorts") && proj.AspectRatio == "9:16" {
		if description != "" {
			description += "\n\n#Shorts"
		} else {
			description = title + "\n\n#Shorts"
		}
	}

	privacy := strings.ToLower(strings.TrimSpace(body.PrivacyStatus))
	if privacy != "public" && privacy != "unlisted" && privacy != "private" {
		privacy = "public"
	}

	accessToken, channelID, channelTitle, tokErr := s.getValidYouTubeAccessToken(u.ID)
	if tokErr != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"code":  "YT_NOT_CONNECTED",
			"error": tokErr.Error(),
		})
		return
	}

	mp4Path, mp4Err := s.resolveProjectRenderedMP4Path(u.ID, proj.ID)
	if mp4Err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"code":  "RENDER_REQUIRED",
			"error": mp4Err.Error(),
		})
		return
	}

	mp4File, openErr := os.Open(mp4Path)
	if openErr != nil {
		writeError(w, http.StatusInternalServerError, "Unable to read rendered MP4 file for YouTube upload.")
		return
	}
	defer mp4File.Close()

	fi, statErr := mp4File.Stat()
	if statErr != nil || fi.Size() <= 0 {
		writeError(w, http.StatusInternalServerError, "Rendered MP4 file is empty.")
		return
	}

	// Step 1: Initiate YouTube Data API v3 Resumable Upload session
	cleanTags := make([]string, 0, len(body.Tags))
	for _, t := range body.Tags {
		t = strings.TrimPrefix(strings.TrimSpace(t), "#")
		if t != "" {
			cleanTags = append(cleanTags, t)
		}
	}
	if proj.AspectRatio == "9:16" {
		cleanTags = append(cleanTags, "Shorts")
	}

	metaPayload := map[string]any{
		"snippet": map[string]any{
			"title":       title,
			"description": description,
			"tags":        cleanTags,
			"categoryId":  "27", // Education
		},
		"status": map[string]any{
			"privacyStatus":           privacy,
			"selfDeclaredMadeForKids": false,
		},
	}
	metaBytes, _ := json.Marshal(metaPayload)

	initReq, _ := http.NewRequest(
		http.MethodPost,
		"https://www.googleapis.com/upload/youtube/v3/videos?uploadType=resumable&part=snippet,status",
		bytes.NewReader(metaBytes),
	)
	initReq.Header.Set("Authorization", "Bearer "+accessToken)
	initReq.Header.Set("Content-Type", "application/json; charset=UTF-8")
	initReq.Header.Set("X-Upload-Content-Length", strconv.FormatInt(fi.Size(), 10))
	initReq.Header.Set("X-Upload-Content-Type", "video/mp4")

	client := &http.Client{Timeout: 5 * time.Minute}
	initResp, initErr := client.Do(initReq)
	if initErr != nil {
		writeError(w, http.StatusBadGateway, fmt.Sprintf("Failed to contact YouTube upload API: %v", initErr))
		return
	}
	defer initResp.Body.Close()

	if initResp.StatusCode < 200 || initResp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(initResp.Body)
		writeJSON(w, http.StatusBadGateway, map[string]any{
			"code":  "YT_UPLOAD_INIT_FAILED",
			"error": fmt.Sprintf("YouTube API rejected upload session (HTTP %d): %s", initResp.StatusCode, strings.TrimSpace(string(errBody))),
		})
		return
	}

	uploadURL := initResp.Header.Get("Location")
	if uploadURL == "" {
		writeError(w, http.StatusBadGateway, "YouTube API did not return a resumable upload Location URL.")
		return
	}

	// Step 2: Stream the MP4 bytes directly to YouTube's upload URL
	putReq, _ := http.NewRequest(http.MethodPut, uploadURL, mp4File)
	putReq.ContentLength = fi.Size()
	putReq.Header.Set("Authorization", "Bearer "+accessToken)
	putReq.Header.Set("Content-Type", "video/mp4")

	putResp, putErr := client.Do(putReq)
	if putErr != nil {
		writeError(w, http.StatusBadGateway, fmt.Sprintf("YouTube MP4 transfer failed: %v", putErr))
		return
	}
	defer putResp.Body.Close()

	putRaw, _ := io.ReadAll(putResp.Body)
	if putResp.StatusCode < 200 || putResp.StatusCode >= 300 {
		writeJSON(w, http.StatusBadGateway, map[string]any{
			"code":  "YT_UPLOAD_PUT_FAILED",
			"error": fmt.Sprintf("YouTube MP4 upload failed (HTTP %d): %s", putResp.StatusCode, strings.TrimSpace(string(putRaw))),
		})
		return
	}

	var uploaded struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(putRaw, &uploaded) != nil || uploaded.ID == "" {
		writeError(w, http.StatusBadGateway, "YouTube upload succeeded but returned no video ID.")
		return
	}

	videoURL := "https://youtu.be/" + uploaded.ID
	if proj.AspectRatio == "9:16" {
		videoURL = "https://youtube.com/shorts/" + uploaded.ID
	}

	nowIso := time.Now().UTC().Format(time.RFC3339Nano)
	pubHex, _ := security.RandomHex(6)
	pubID := "ytp_" + pubHex

	_, _ = s.DB.Exec(`
		INSERT INTO youtube_publishes (
			id, user_id, project_id, channel_id, channel_title, title, description,
			privacy_status, video_id, video_url, published_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		pubID, u.ID, proj.ID, channelID, channelTitle, title, description,
		privacy, uploaded.ID, videoURL, nowIso, nowIso,
	)

	middleware.Metrics.PublishesYouTubeTotal.Add(1)
	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "published",
		"videoId":  uploaded.ID,
		"videoUrl": videoURL,
		"publish": map[string]any{
			"id":            pubID,
			"projectId":     proj.ID,
			"channelId":     channelID,
			"channelTitle":  channelTitle,
			"title":         title,
			"description":   description,
			"privacyStatus": privacy,
			"videoId":       uploaded.ID,
			"videoUrl":      videoURL,
			"publishedAt":   nowIso,
			"createdAt":     nowIso,
		},
	})
}

// uploadMP4ToCloudinary uploads a local MP4 file to Cloudinary using a signed upload and returns its public HTTPS secure_url.
func (s *Server) uploadMP4ToCloudinary(mp4Path, publicIDPrefix string) (string, error) {
	if !config.IsRealShortSecret(s.Cfg.CloudinaryCloudName) ||
		!config.IsRealShortSecret(s.Cfg.CloudinaryAPIKey) ||
		!config.IsRealAPIKey(s.Cfg.CloudinaryAPISecret) {
		return "", fmt.Errorf("Cloudinary credentials are not configured in apps/web/.env.local")
	}

	f, err := os.Open(mp4Path)
	if err != nil {
		return "", fmt.Errorf("unable to open MP4 for Cloudinary upload: %w", err)
	}
	defer f.Close()

	ts := strconv.FormatInt(time.Now().Unix(), 10)
	folder := "animora_reels"
	params := map[string]string{
		"folder":    folder,
		"public_id": publicIDPrefix,
		"timestamp": ts,
	}

	// Build Cloudinary SHA-1 signature over sorted params + api_secret
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%s", k, params[k]))
	}
	toSign := strings.Join(parts, "&") + s.Cfg.CloudinaryAPISecret
	sum := sha1.Sum([]byte(toSign))
	signature := hex.EncodeToString(sum[:])

	// Stream multipart form upload via io.Pipe so large MP4s don't spike RAM
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	go func() {
		defer pw.Close()
		defer mw.Close()
		_ = mw.WriteField("api_key", s.Cfg.CloudinaryAPIKey)
		_ = mw.WriteField("timestamp", ts)
		_ = mw.WriteField("folder", folder)
		_ = mw.WriteField("public_id", publicIDPrefix)
		_ = mw.WriteField("signature", signature)
		part, pErr := mw.CreateFormFile("file", filepath.Base(mp4Path))
		if pErr != nil {
			_ = pw.CloseWithError(pErr)
			return
		}
		if _, cpErr := io.Copy(part, f); cpErr != nil {
			_ = pw.CloseWithError(cpErr)
			return
		}
	}()

	endpoint := fmt.Sprintf("https://api.cloudinary.com/v1_1/%s/video/upload", url.PathEscape(s.Cfg.CloudinaryCloudName))
	req, _ := http.NewRequest(http.MethodPost, endpoint, pr)
	req.Header.Set("Content-Type", mw.FormDataContentType())

	client := &http.Client{Timeout: 5 * time.Minute}
	resp, reqErr := client.Do(req)
	if reqErr != nil {
		return "", fmt.Errorf("Cloudinary video upload request failed: %w", reqErr)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("Cloudinary upload error (HTTP %d): %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var parsed struct {
		SecureURL string `json:"secure_url"`
		URL       string `json:"url"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("invalid Cloudinary response: %w", err)
	}
	if parsed.SecureURL != "" {
		return parsed.SecureURL, nil
	}
	if parsed.URL != "" {
		return parsed.URL, nil
	}
	return "", fmt.Errorf("Cloudinary upload returned no secure_url")
}
