package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/config"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/middleware"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/security"
)

type WordTimestamp struct {
	Word    string `json:"word"`
	StartMs int    `json:"start_ms"`
	EndMs   int    `json:"end_ms"`
}

type SceneData struct {
	SceneID          string         `json:"scene_id"`
	OrderIndex       int            `json:"order_index"`
	SceneType        string         `json:"scene_type"`
	NarrationText    string         `json:"narration_text"`
	OnScreenHeadline string         `json:"on_screen_headline"`
	VisualPrompt     string         `json:"visual_prompt,omitempty"`
	AnimationProps   map[string]any `json:"animation_props"`
	VoiceoverURL     string         `json:"voiceover_url,omitempty"`
	ImageURL         string         `json:"image_url,omitempty"`
	WordTimestamps   []WordTimestamp `json:"word_timestamps"`
	DurationMs       int            `json:"duration_ms"`
}

type VideoProjectSummary struct {
	ID              string  `json:"id"`
	UserID          string  `json:"userId"`
	Title           string  `json:"title"`
	TopicPrompt     string  `json:"topicPrompt"`
	AspectRatio     string  `json:"aspectRatio"`
	DurationSec     int     `json:"durationSec"`
	PrimaryTemplate string  `json:"primaryTemplate"`
	VoiceEngine     string  `json:"voiceEngine"`
	VoiceID         string  `json:"voiceId"`
	SubtitleStyle   string  `json:"subtitleStyle"`
	Status          string  `json:"status"`
	ScenesCount     int     `json:"scenesCount"`
	Mp4Path         *string `json:"mp4Path"`
	CreatedAt       string  `json:"createdAt"`
	UpdatedAt       string  `json:"updatedAt"`
}

type VideoProjectDetail struct {
	VideoProjectSummary
	VoiceSpeed float64     `json:"voiceSpeed"`
	Scenes     []SceneData `json:"scenes"`
}

func isValidSubtitleStyle(st string) bool {
	switch st {
	case "karaoke_highlight", "hormozi_pop", "kids_read_along", "clean_minimal":
		return true
	}
	return false
}

func GenerateEstimatedWordTimestamps(text string, durationMs int) []WordTimestamp {
	words := strings.Fields(strings.TrimSpace(text))
	if len(words) == 0 {
		return []WordTimestamp{}
	}
	activeDur := durationMs - 350
	if activeDur < 1000 {
		activeDur = 1000
	}
	totalChars := 0
	for _, w := range words {
		totalChars += len(w) + 1
	}
	if totalChars <= 0 {
		totalChars = 1
	}
	cursor := 120
	out := make([]WordTimestamp, 0, len(words))
	for _, w := range words {
		share := float64(len(w)+1) / float64(totalChars)
		wDur := int(math.Round(share * float64(activeDur)))
		if wDur < 180 {
			wDur = 180
		}
		out = append(out, WordTimestamp{
			Word:    w,
			StartMs: cursor,
			EndMs:   cursor + wDur,
		})
		cursor += wDur
	}
	return out
}

func BuildDefaultAnimationProps(sceneType, headline, topicTitle string, sceneIdx int) map[string]any {
	cleanHead := strings.TrimSpace(headline)
	if cleanHead == "" {
		cleanHead = fmt.Sprintf("Step %d Breakdown", sceneIdx+1)
	}
	switch sceneType {
	case "kids_counting":
		count := ((sceneIdx % 5) + 3)
		return map[string]any{
			"mode":                 "counting",
			"focus_symbol":         fmt.Sprintf("★ • %d", count),
			"phonetic_word":        cleanHead,
			"target_count":         count,
			"item_label":           "Stars",
			"item_emoji":           "⭐",
			"theme_palette":        "playful",
			"confetti_on_complete": true,
		}
	case "split_comparison":
		return map[string]any{
			"left_or_top_card": map[string]any{
				"badge_text": "✗ COMMON MYTH",
				"title":      "Outdated Assumption",
				"points":     []string{"High friction & energy loss", "Fails under peak load"},
				"color_hex":  "#EF4444",
			},
			"right_or_bottom_card": map[string]any{
				"badge_text": "✓ VERIFIED FACT",
				"title":      cleanHead,
				"points":     []string{"High measured efficiency", "Proven in real-world benchmarks"},
				"color_hex":  "#10B981",
			},
		}
	case "stat_counter":
		return map[string]any{
			"display_mode":  "bar_chart",
			"target_number": 87,
			"number_prefix": "+",
			"number_suffix": "%",
			"takeaway_label": cleanHead,
			"bars": []map[string]any{
				{"label": "Baseline", "value": 32, "color_hex": "#64748B"},
				{"label": "Standard", "value": 58, "color_hex": "#F59E0B"},
				{"label": "Optimized", "value": 87, "color_hex": "#10B981"},
			},
		}
	case "illustrated_motion":
		runes := []rune(cleanHead)
		if len(runes) > 28 {
			runes = runes[:28]
		}
		return map[string]any{
			"art_style":     "dark_tech",
			"camera_motion": "zoom_in",
			"callout_badge": "✨ " + string(runes),
		}
	case "character_explainer":
		runes := []rune(cleanHead)
		if len(runes) > 32 {
			runes = runes[:32]
		}
		props := []string{"chai", "coin", "dumbbell", "crown"}
		return map[string]any{
			"character_variant": "sheru_bhai",
			"prop_type":         props[sceneIdx%len(props)],
			"board_title":       "📚 " + string(runes),
			"speech_bubble":     "असली फॉर्मूला समझो! 💡🔥",
			"steps": []map[string]any{
				{"badge": "POINT 01", "title": "1. Core Concept", "detail": string(runes), "icon": "💡", "accent_hex": "#F59E0B"},
				{"badge": "POINT 02", "title": "2. How It Works", "detail": "Step-by-step live breakdown", "icon": "⚡", "accent_hex": "#10B981"},
				{"badge": "POINT 03", "title": "3. Key Takeaway", "detail": "Smart real-world result", "icon": "🚀", "accent_hex": "#6366F1"},
			},
		}
	default:
		return map[string]any{
			"flow_direction": "auto",
			"nodes": []map[string]any{
				{"id": "n1", "title": "1. Input Signal", "subtitle": "Primary source stage", "icon": "☀️"},
				{"id": "n2", "title": "2. Active Core", "subtitle": cleanHead, "icon": "⚡"},
				{"id": "n3", "title": "3. Live Output", "subtitle": "Delivered usable result", "icon": "🚀"},
			},
		}
	}
}

func SanitizeAnimationProps(sceneType string, raw map[string]any, headline, topicTitle string, idx int) map[string]any {
	defaults := BuildDefaultAnimationProps(sceneType, headline, topicTitle, idx)
	if len(raw) == 0 {
		return defaults
	}
	// Merge non-nil keys from raw onto defaults so partial UI inspector edits preserve structure
	merged := make(map[string]any, len(defaults)+len(raw))
	for k, v := range defaults {
		merged[k] = v
	}
	for k, v := range raw {
		if v != nil {
			merged[k] = v
		}
	}
	return merged
}

func normalizeScenesJSON(rawJSON, fallbackTemplate, fallbackTopic string) []SceneData {
	if strings.TrimSpace(rawJSON) == "" {
		return []SceneData{}
	}
	var rawArr []map[string]any
	if err := json.Unmarshal([]byte(rawJSON), &rawArr); err != nil {
		return []SceneData{}
	}

	out := make([]SceneData, 0, len(rawArr))
	for idx, item := range rawArr {
		if _, hasSceneID := item["scene_id"]; hasSceneID {
			b, _ := json.Marshal(item)
			var sc SceneData
			if err := json.Unmarshal(b, &sc); err == nil {
				if sc.OrderIndex <= 0 {
					sc.OrderIndex = idx + 1
				}
				if sc.AnimationProps == nil {
					sc.AnimationProps = BuildDefaultAnimationProps(sc.SceneType, sc.OnScreenHeadline, fallbackTopic, idx)
				}
				if sc.WordTimestamps == nil {
					sc.WordTimestamps = GenerateEstimatedWordTimestamps(sc.NarrationText, sc.DurationMs)
				}
				out = append(out, sc)
				continue
			}
		}

		// Legacy upgrade fallback
		tpl, _ := item["template"].(string)
		if !isValidTemplate(tpl) {
			tpl = fallbackTemplate
		}
		if !isValidTemplate(tpl) {
			tpl = "diagram_flow"
		}
		head, _ := item["title"].(string)
		if head == "" {
			head = fmt.Sprintf("Scene %d", idx+1)
		}
		narr, _ := item["narration"].(string)
		if narr == "" {
			narr = fallbackTopic
		}
		durSec := 6.0
		if d, ok := item["durationSec"].(float64); ok && d > 0 {
			durSec = d
		}
		durMs := int(math.Max(3000, durSec*1000))
		scID, _ := item["id"].(string)
		if scID == "" {
			scID = fmt.Sprintf("sc_%02d", idx+1)
		}
		out = append(out, SceneData{
			SceneID:          scID,
			OrderIndex:       idx + 1,
			SceneType:        tpl,
			NarrationText:    narr,
			OnScreenHeadline: head,
			AnimationProps:   BuildDefaultAnimationProps(tpl, head, fallbackTopic, idx),
			WordTimestamps:   GenerateEstimatedWordTimestamps(narr, durMs),
			DurationMs:       durMs,
		})
	}
	return out
}

func (s *Server) getUserProjectByID(userID, projectID string) (*VideoProjectDetail, error) {
	var (
		p            VideoProjectDetail
		mp4Path      sql.NullString
		voiceSpeed   sql.NullFloat64
		scenesJSON   string
	)
	err := s.DB.QueryRow(`
		SELECT id, user_id, title, topic_prompt, aspect_ratio, duration_sec,
		       primary_template, voice_engine, voice_id, subtitle_style, voice_speed,
		       status, scenes_json, mp4_path, created_at, updated_at
		FROM video_projects
		WHERE id = ? AND user_id = ?
		LIMIT 1`, projectID, userID).Scan(
		&p.ID, &p.UserID, &p.Title, &p.TopicPrompt, &p.AspectRatio, &p.DurationSec,
		&p.PrimaryTemplate, &p.VoiceEngine, &p.VoiceID, &p.SubtitleStyle, &voiceSpeed,
		&p.Status, &scenesJSON, &mp4Path, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if p.AspectRatio != "16:9" {
		p.AspectRatio = "9:16"
	}
	if p.PrimaryTemplate == "" {
		p.PrimaryTemplate = "diagram_flow"
	}
	if p.SubtitleStyle == "" {
		p.SubtitleStyle = "karaoke_highlight"
	}
	if voiceSpeed.Valid && voiceSpeed.Float64 > 0 {
		p.VoiceSpeed = voiceSpeed.Float64
	} else {
		p.VoiceSpeed = 1.0
	}
	if mp4Path.Valid && mp4Path.String != "" {
		v := mp4Path.String
		p.Mp4Path = &v
	}
	p.Scenes = normalizeScenesJSON(scenesJSON, p.PrimaryTemplate, p.TopicPrompt)
	p.ScenesCount = len(p.Scenes)
	return &p, nil
}

func (s *Server) listUserProjects(userID string) []VideoProjectSummary {
	rows, err := s.DB.Query(`
		SELECT id, user_id, title, topic_prompt, aspect_ratio, duration_sec,
		       primary_template, voice_engine, voice_id, subtitle_style,
		       status, scenes_json, mp4_path, created_at, updated_at
		FROM video_projects
		WHERE user_id = ?
		ORDER BY updated_at DESC`, userID)
	if err != nil {
		return []VideoProjectSummary{}
	}
	defer rows.Close()

	out := []VideoProjectSummary{}
	for rows.Next() {
		var p VideoProjectSummary
		var scenesJSON string
		var mp4 sql.NullString
		if err := rows.Scan(
			&p.ID, &p.UserID, &p.Title, &p.TopicPrompt, &p.AspectRatio, &p.DurationSec,
			&p.PrimaryTemplate, &p.VoiceEngine, &p.VoiceID, &p.SubtitleStyle,
			&p.Status, &scenesJSON, &mp4, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			continue
		}
		if p.AspectRatio != "16:9" {
			p.AspectRatio = "9:16"
		}
		if p.SubtitleStyle == "" {
			p.SubtitleStyle = "karaoke_highlight"
		}
		if mp4.Valid && mp4.String != "" {
			v := mp4.String
			p.Mp4Path = &v
		}
		scenes := normalizeScenesJSON(scenesJSON, p.PrimaryTemplate, p.TopicPrompt)
		p.ScenesCount = len(scenes)
		out = append(out, p)
	}
	return out
}

var reSentenceSplit = regexp.MustCompile(`[.!?]+\s+|\n+`)

func (s *Server) generateStoryboardScenes(title, topicPrompt, hookLine, mode, customScript string, durationSec int, primaryTemplate string, voiceSpeed float64) ([]SceneData, string) {
	if voiceSpeed <= 0 {
		voiceSpeed = 1.0
	}
	targetCount := 8
	if durationSec <= 30 {
		targetCount = 5
	} else if durationSec >= 90 {
		targetCount = 12
	}

	if mode != "custom_script" {
		if llmScenes, llmProvider := s.tryLLMStoryboard(title, topicPrompt, hookLine, primaryTemplate, targetCount, voiceSpeed); len(llmScenes) >= 3 {
			return llmScenes, llmProvider
		}
	}

	templatesCycle := []string{primaryTemplate, "diagram_flow", "split_comparison", "stat_counter", "illustrated_motion"}
	if primaryTemplate == "kids_counting" {
		templatesCycle = []string{"kids_counting", "illustrated_motion", "kids_counting", "diagram_flow", "kids_counting"}
	}

	var rawChunks []string
	if mode == "custom_script" && strings.TrimSpace(customScript) != "" {
		parts := reSentenceSplit.Split(strings.TrimSpace(customScript), -1)
		for _, p := range parts {
			t := strings.TrimSpace(p)
			if len(t) >= 4 {
				rawChunks = append(rawChunks, t)
			}
		}
		if len(rawChunks) == 0 {
			rawChunks = []string{strings.TrimSpace(customScript)}
		}
	} else {
		openHook := strings.TrimSpace(hookLine)
		if openHook == "" {
			openHook = fmt.Sprintf("Here is how %s works step by step—explained visually in %d seconds.", title, durationSec)
		}
		stages := []struct {
			head string
			text string
		}{
			{"1. Scroll-Stopping Hook", openHook},
			{"2. Core Problem & Context", fmt.Sprintf("To understand %s, start with the fundamental input force that triggers the entire process.", topicPrompt)},
			{"3. Stage 1 Input Signal", fmt.Sprintf("First, raw input enters the %s pipeline and activates the primary conversion layer.", title)},
			{"4. Active Transformation", "Inside the core mechanism, high-speed state transitions convert raw potential into structured output."},
			{"5. Common Myth vs. Reality", fmt.Sprintf("Many assume %s loses efficiency under load, but modern architecture maintains peak throughput.", title)},
			{"6. Measured Performance Gain", "Field benchmarks show up to an eighty-seven percent jump in clarity, retention, and real-world output."},
			{"7. Real-World Application", fmt.Sprintf("That is why engineers and educators rely on %s every single day across modern systems.", title)},
			{"8. Key Takeaway & Follow", fmt.Sprintf("Now you know the exact science behind %s—save this Reel and follow for the next visual breakdown!", title)},
			{"9. Edge-Case Resilience", "Even when conditions fluctuate rapidly, built-in feedback loops stabilize output automatically."},
			{"10. Scaling Across Systems", "When combined in parallel arrays, each unit compounds capacity without adding bottlenecks."},
			{"11. Future Horizon", fmt.Sprintf("Next-generation %s designs push efficiency even further while cutting overhead in half.", title)},
			{"12. Final Summary Recap", fmt.Sprintf("Three stages—input, conversion, and verified output—power %s from start to finish.", title)},
		}
		for i := 0; i < targetCount && i < len(stages); i++ {
			rawChunks = append(rawChunks, stages[i].head+"|||"+stages[i].text)
		}
	}

	scenes := make([]SceneData, 0, len(rawChunks))
	for i, chunk := range rawChunks {
		if i >= 20 {
			break
		}
		head := fmt.Sprintf("Scene %d: Visual Takeaway", i+1)
		narr := chunk
		if strings.Contains(chunk, "|||") {
			sp := strings.SplitN(chunk, "|||", 2)
			head = sp[0]
			narr = sp[1]
		} else {
			words := strings.Fields(narr)
			limit := 5
			if len(words) < limit {
				limit = len(words)
			}
			head = strings.Join(words[:limit], " ")
		}

		tpl := templatesCycle[i%len(templatesCycle)]
		wordCount := len(strings.Fields(narr))
		durMs := int(math.Round((float64(wordCount)*414.0)/voiceSpeed + 600.0))
		if durMs < 3500 {
			durMs = 3500
		}
		if durMs > 15000 {
			durMs = 15000
		}

		scHex, _ := security.RandomHex(4)
		scenes = append(scenes, SceneData{
			SceneID:          "sc_" + scHex,
			OrderIndex:       i + 1,
			SceneType:        tpl,
			OnScreenHeadline: head,
			NarrationText:    narr,
			VisualPrompt:     fmt.Sprintf("%s — %s", title, head),
			AnimationProps:   BuildDefaultAnimationProps(tpl, head, title, i),
			WordTimestamps:   GenerateEstimatedWordTimestamps(narr, durMs),
			DurationMs:       durMs,
		})
	}
	return scenes, "animora-go-storyboard-engine"
}

func (s *Server) HandleListProjects(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	projects := s.listUserProjects(u.ID)

	scheduledSet := map[string]bool{}
	rows, err := s.DB.Query("SELECT DISTINCT project_id FROM scheduled_posts WHERE user_id = ? AND status = 'scheduled'", u.ID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var pid string
			if err := rows.Scan(&pid); err == nil {
				scheduledSet[pid] = true
			}
		}
	}

	renderedCount := 0
	for _, p := range projects {
		if p.Status == "scheduled" {
			scheduledSet[p.ID] = true
		}
		if p.Status == "rendered" || p.Status == "published" || p.Status == "scheduled" {
			renderedCount++
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"totalProjects":   len(projects),
		"renderedExports": renderedCount,
		"scheduledReels":  len(scheduledSet),
		"projects":        projects,
	})
}

func (s *Server) HandleCreateProject(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())

	var body struct {
		Title           string  `json:"title"`
		TopicPrompt     string  `json:"topicPrompt"`
		HookLine        string  `json:"hookLine"`
		Mode            string  `json:"mode"`
		CustomScript    string  `json:"customScript"`
		AspectRatio     string  `json:"aspectRatio"`
		DurationSec     int     `json:"durationSec"`
		PrimaryTemplate string  `json:"primaryTemplate"`
		VoiceEngine     string  `json:"voiceEngine"`
		VoiceID         string  `json:"voiceId"`
		VoiceSpeed      float64 `json:"voiceSpeed"`
		SubtitleStyle   string  `json:"subtitleStyle"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid project configuration.")
		return
	}

	title := strings.TrimSpace(body.Title)
	topicPrompt := strings.TrimSpace(body.TopicPrompt)
	if len(title) < 3 || len(title) > 140 {
		writeError(w, http.StatusBadRequest, "Please enter a video title (at least 3 characters).")
		return
	}
	if len(topicPrompt) < 3 || len(topicPrompt) > 4000 {
		writeError(w, http.StatusBadRequest, "Please describe your video topic or script.")
		return
	}

	mode := body.Mode
	if mode == "" {
		mode = "brainstorm"
	}
	if mode != "brainstorm" && mode != "custom_script" {
		writeError(w, http.StatusBadRequest, "Invalid mode.")
		return
	}
	if mode == "custom_script" && len(strings.TrimSpace(body.CustomScript)) < 15 {
		writeError(w, http.StatusBadRequest, "Please paste at least 15 characters of custom script or lecture notes.")
		return
	}

	aspect := body.AspectRatio
	if aspect == "" {
		aspect = "9:16"
	}
	if aspect != "9:16" && aspect != "16:9" {
		writeError(w, http.StatusBadRequest, "Aspect ratio must be 9:16 or 16:9.")
		return
	}

	dur := body.DurationSec
	if dur == 0 {
		dur = 60
	}
	if dur != 30 && dur != 60 && dur != 90 {
		writeError(w, http.StatusBadRequest, "Duration must be 30, 60, or 90.")
		return
	}

	tpl := body.PrimaryTemplate
	if tpl == "" {
		tpl = "diagram_flow"
	} else if !isValidTemplate(tpl) {
		writeError(w, http.StatusBadRequest, "Unsupported primaryTemplate.")
		return
	}

	voiceEngine := body.VoiceEngine
	if voiceEngine == "" {
		voiceEngine = "edge_tts"
	}
	if voiceEngine != "edge_tts" && voiceEngine != "elevenlabs" {
		writeError(w, http.StatusBadRequest, "Unsupported voiceEngine.")
		return
	}

	voiceID := strings.TrimSpace(body.VoiceID)
	if voiceID == "" {
		voiceID = "en-US-ChristopherNeural"
	}
	chosenVoice, ok := FindVoicePersona(voiceID)
	if !ok {
		writeError(w, http.StatusBadRequest, "Selected voice persona is not in the supported voice catalog.")
		return
	}

	speed := body.VoiceSpeed
	if speed == 0 {
		speed = 1.0
	}
	if speed < 0.8 || speed > 1.4 {
		writeError(w, http.StatusBadRequest, "voiceSpeed must be between 0.8 and 1.4.")
		return
	}

	var brandSub sql.NullString
	_ = s.DB.QueryRow("SELECT subtitle_preset FROM brand_kits WHERE user_id = ?", u.ID).Scan(&brandSub)

	subStyle := body.SubtitleStyle
	if subStyle != "" && !isValidSubtitleStyle(subStyle) {
		writeError(w, http.StatusBadRequest, "Invalid subtitleStyle.")
		return
	}
	if subStyle == "" {
		if tpl == "kids_counting" {
			subStyle = "kids_read_along"
		} else if tpl == "split_comparison" {
			subStyle = "hormozi_pop"
		} else if brandSub.Valid && isValidSubtitleStyle(brandSub.String) {
			subStyle = brandSub.String
		} else {
			subStyle = "karaoke_highlight"
		}
	}

	elevenCfg := config.IsRealAPIKey(s.Cfg.ElevenLabsAPIKey)
	effectiveEngine := voiceEngine
	effectiveVoiceID := voiceID
	fallbackApplied := false
	if voiceEngine == "elevenlabs" && !elevenCfg {
		effectiveEngine = "edge_tts"
		effectiveVoiceID = chosenVoice.FallbackEdgeVoiceID
		fallbackApplied = true
	}

	scenes, providerUsed := s.generateStoryboardScenes(title, topicPrompt, body.HookLine, mode, body.CustomScript, dur, tpl, speed)
	scenesBytes, _ := json.Marshal(scenes)

	pHex, _ := security.RandomHex(6)
	projectID := "proj_" + pHex
	nowIso := time.Now().UTC().Format(time.RFC3339Nano)

	_, err := s.DB.Exec(`
		INSERT INTO video_projects (
			id, user_id, title, topic_prompt, aspect_ratio, duration_sec,
			primary_template, voice_engine, voice_id, subtitle_style, voice_speed,
			status, scenes_json, mp4_path, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'draft', ?, NULL, ?, ?)`,
		projectID, u.ID, title, topicPrompt, aspect, dur, tpl,
		effectiveEngine, effectiveVoiceID, subStyle, speed, string(scenesBytes), nowIso, nowIso,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create video project.")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"status":               "created",
		"providerUsed":         providerUsed,
		"voiceFallbackApplied": fallbackApplied,
		"project": map[string]any{
			"id":              projectID,
			"userId":          u.ID,
			"title":           title,
			"topicPrompt":     topicPrompt,
			"aspectRatio":     aspect,
			"durationSec":     dur,
			"primaryTemplate": tpl,
			"voiceEngine":     effectiveEngine,
			"voiceId":         effectiveVoiceID,
			"voiceSpeed":      speed,
			"subtitleStyle":   subStyle,
			"status":          "draft",
			"scenesCount":     len(scenes),
			"scenes":          scenes,
			"createdAt":       nowIso,
			"updatedAt":       nowIso,
		},
	})
}

func (s *Server) HandleDeleteProject(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	projectID := strings.TrimSpace(r.URL.Query().Get("id"))
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "Project id is required.")
		return
	}

	var mp4Paths []string
	rows, err := s.DB.Query("SELECT output_mp4_path FROM renders WHERE project_id = ? AND user_id = ? AND output_mp4_path IS NOT NULL", projectID, u.ID)
	if err == nil {
		for rows.Next() {
			var p sql.NullString
			if err := rows.Scan(&p); err == nil && p.Valid && p.String != "" {
				mp4Paths = append(mp4Paths, p.String)
			}
		}
		rows.Close()
	}

	res, err := s.DB.Exec("DELETE FROM video_projects WHERE id = ? AND user_id = ?", projectID, u.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to delete project.")
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		writeError(w, http.StatusNotFound, "Project not found in your workspace.")
		return
	}

	for _, fp := range mp4Paths {
		_ = os.Remove(fp)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status": "deleted",
		"id":     projectID,
	})
}

func (s *Server) HandleGetProject(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	id := chi.URLParam(r, "id")
	proj, err := s.getUserProjectByID(u.ID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Project not found in your isolated workspace.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"project": proj})
}

func (s *Server) HandlePatchProject(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	id := chi.URLParam(r, "id")
	existing, err := s.getUserProjectByID(u.ID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Project not found in your isolated workspace.")
		return
	}

	var patch struct {
		Title         *string  `json:"title"`
		AspectRatio   *string  `json:"aspectRatio"`
		VoiceEngine   *string  `json:"voiceEngine"`
		VoiceID       *string  `json:"voiceId"`
		VoiceSpeed    *float64 `json:"voiceSpeed"`
		SubtitleStyle *string  `json:"subtitleStyle"`
	}
	if err := decodeJSON(r, &patch); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid project update payload.")
		return
	}

	nextTitle := existing.Title
	if patch.Title != nil {
		t := strings.TrimSpace(*patch.Title)
		if len(t) < 2 || len(t) > 140 {
			writeError(w, http.StatusBadRequest, "Title must be between 2 and 140 characters.")
			return
		}
		nextTitle = t
	}

	nextAspect := existing.AspectRatio
	if patch.AspectRatio != nil {
		if *patch.AspectRatio != "9:16" && *patch.AspectRatio != "16:9" {
			writeError(w, http.StatusBadRequest, "Aspect ratio must be 9:16 or 16:9.")
			return
		}
		nextAspect = *patch.AspectRatio
	}

	nextSub := existing.SubtitleStyle
	if patch.SubtitleStyle != nil {
		if !isValidSubtitleStyle(*patch.SubtitleStyle) {
			writeError(w, http.StatusBadRequest, "Unsupported subtitleStyle.")
			return
		}
		nextSub = *patch.SubtitleStyle
	}

	reqEngine := existing.VoiceEngine
	if patch.VoiceEngine != nil {
		if *patch.VoiceEngine != "edge_tts" && *patch.VoiceEngine != "elevenlabs" {
			writeError(w, http.StatusBadRequest, "Unsupported voiceEngine.")
			return
		}
		reqEngine = *patch.VoiceEngine
	}

	reqVoiceID := existing.VoiceID
	if patch.VoiceID != nil {
		v := strings.TrimSpace(*patch.VoiceID)
		if _, ok := FindVoicePersona(v); !ok {
			writeError(w, http.StatusBadRequest, "Selected voice persona is not in the supported voice catalog.")
			return
		}
		reqVoiceID = v
	}

	elevenCfg := config.IsRealAPIKey(s.Cfg.ElevenLabsAPIKey)
	chosenVoice, _ := FindVoicePersona(reqVoiceID)
	effEngine := reqEngine
	effVoiceID := reqVoiceID
	if reqEngine == "elevenlabs" && !elevenCfg {
		effEngine = "edge_tts"
		effVoiceID = chosenVoice.FallbackEdgeVoiceID
		if effVoiceID == "" {
			effVoiceID = "en-US-ChristopherNeural"
		}
	}

	nextSpeed := existing.VoiceSpeed
	updatedScenes := existing.Scenes
	if patch.VoiceSpeed != nil {
		if *patch.VoiceSpeed < 0.8 || *patch.VoiceSpeed > 1.4 {
			writeError(w, http.StatusBadRequest, "voiceSpeed must be between 0.8 and 1.4.")
			return
		}
		nextSpeed = *patch.VoiceSpeed
		if math.Abs(nextSpeed-existing.VoiceSpeed) > 0.01 {
			ratio := existing.VoiceSpeed / nextSpeed
			updatedScenes = make([]SceneData, len(existing.Scenes))
			for i, sc := range existing.Scenes {
				nextDur := int(math.Round(float64(sc.DurationMs) * ratio))
				if nextDur < 3000 {
					nextDur = 3000
				}
				if nextDur > 15000 {
					nextDur = 15000
				}
				sc.DurationMs = nextDur
				sc.WordTimestamps = GenerateEstimatedWordTimestamps(sc.NarrationText, nextDur)
				updatedScenes[i] = sc
			}
		}
	}

	totalMs := 0
	for _, sc := range updatedScenes {
		totalMs += sc.DurationMs
	}
	totalSec := int(math.Max(15, math.Round(float64(totalMs)/1000.0)))
	scenesBytes, _ := json.Marshal(updatedScenes)
	nowIso := time.Now().UTC().Format(time.RFC3339Nano)

	_, _ = s.DB.Exec(`
		UPDATE video_projects
		SET title = ?, aspect_ratio = ?, duration_sec = ?, voice_engine = ?, voice_id = ?,
		    voice_speed = ?, subtitle_style = ?, scenes_json = ?, updated_at = ?
		WHERE id = ? AND user_id = ?`,
		nextTitle, nextAspect, totalSec, effEngine, effVoiceID, nextSpeed, nextSub, string(scenesBytes), nowIso, id, u.ID,
	)

	updated, _ := s.getUserProjectByID(u.ID, id)
	writeJSON(w, http.StatusOK, map[string]any{
		"status":               "updated",
		"voiceFallbackApplied": reqEngine == "elevenlabs" && !elevenCfg,
		"project":              updated,
	})
}

func (s *Server) HandleAddScene(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	id := chi.URLParam(r, "id")
	proj, err := s.getUserProjectByID(u.ID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Project not found in your isolated workspace.")
		return
	}
	if len(proj.Scenes) >= 20 {
		writeError(w, http.StatusBadRequest, "Maximum of 20 scenes allowed per video project.")
		return
	}

	var body struct {
		SceneType        string `json:"sceneType"`
		OnScreenHeadline string `json:"onScreenHeadline"`
		NarrationText    string `json:"narrationText"`
	}
	_ = decodeJSON(r, &body)

	nextIdx := len(proj.Scenes) + 1
	scType := strings.TrimSpace(body.SceneType)
	if scType == "" {
		scType = proj.PrimaryTemplate
	} else if !isValidTemplate(scType) {
		writeError(w, http.StatusBadRequest, "Invalid sceneType.")
		return
	}

	headline := strings.TrimSpace(body.OnScreenHeadline)
	if headline == "" {
		headline = fmt.Sprintf("Step %d: Key Visual Takeaway", nextIdx)
	}
	narration := strings.TrimSpace(body.NarrationText)
	if narration == "" {
		narration = fmt.Sprintf("Here is the next essential mechanism behind %s, animated clearly at sixty frames per second.", proj.Title)
	}

	words := len(strings.Fields(narration))
	speed := math.Min(1.4, math.Max(0.8, proj.VoiceSpeed))
	durMs := int(math.Round((float64(words)*414.0)/speed + 600.0))
	if durMs < 4200 {
		durMs = 4200
	}
	if durMs > 15000 {
		durMs = 15000
	}

	scHex, _ := security.RandomHex(4)
	newScene := SceneData{
		SceneID:          "sc_" + scHex,
		OrderIndex:       nextIdx,
		SceneType:        scType,
		OnScreenHeadline: headline,
		NarrationText:    narration,
		VisualPrompt:     fmt.Sprintf("%s — %s", proj.Title, headline),
		AnimationProps:   SanitizeAnimationProps(scType, nil, headline, proj.Title, nextIdx-1),
		WordTimestamps:   GenerateEstimatedWordTimestamps(narration, durMs),
		DurationMs:       durMs,
	}

	nextScenes := append(proj.Scenes, newScene)
	totalMs := 0
	for _, sc := range nextScenes {
		totalMs += sc.DurationMs
	}
	totalSec := int(math.Max(15, math.Round(float64(totalMs)/1000.0)))
	scenesBytes, _ := json.Marshal(nextScenes)
	nowIso := time.Now().UTC().Format(time.RFC3339Nano)

	_, _ = s.DB.Exec("UPDATE video_projects SET scenes_json = ?, duration_sec = ?, updated_at = ? WHERE id = ? AND user_id = ?",
		string(scenesBytes), totalSec, nowIso, id, u.ID)

	writeJSON(w, http.StatusCreated, map[string]any{
		"status":      "scene_added",
		"scene":       newScene,
		"scenes":      nextScenes,
		"durationSec": totalSec,
	})
}

func (s *Server) HandleUpdateScene(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	id := chi.URLParam(r, "id")
	sceneID := chi.URLParam(r, "sceneId")

	proj, err := s.getUserProjectByID(u.ID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Project not found in your isolated workspace.")
		return
	}

	targetIdx := -1
	for i, sc := range proj.Scenes {
		if sc.SceneID == sceneID {
			targetIdx = i
			break
		}
	}
	if targetIdx == -1 {
		writeError(w, http.StatusNotFound, "Scene not found in this project.")
		return
	}

	var patch struct {
		SceneType        *string        `json:"sceneType"`
		OnScreenHeadline *string        `json:"onScreenHeadline"`
		NarrationText    *string        `json:"narrationText"`
		DurationMs       *int           `json:"durationMs"`
		ImageURL         *string        `json:"imageUrl"`
		AnimationProps   map[string]any `json:"animationProps"`
	}
	if err := decodeJSON(r, &patch); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid scene update payload.")
		return
	}

	cur := proj.Scenes[targetIdx]
	nextType := cur.SceneType
	if patch.SceneType != nil {
		if !isValidTemplate(*patch.SceneType) {
			writeError(w, http.StatusBadRequest, "Invalid sceneType.")
			return
		}
		nextType = *patch.SceneType
	}

	nextHead := cur.OnScreenHeadline
	if patch.OnScreenHeadline != nil {
		h := strings.TrimSpace(*patch.OnScreenHeadline)
		if h == "" || len(h) > 95 {
			writeError(w, http.StatusBadRequest, "Headline cannot be empty.")
			return
		}
		nextHead = h
	}

	nextNarr := cur.NarrationText
	if patch.NarrationText != nil {
		n := strings.TrimSpace(*patch.NarrationText)
		if len(n) < 2 || len(n) > 1200 {
			writeError(w, http.StatusBadRequest, "Narration cannot be empty.")
			return
		}
		nextNarr = n
	}

	narrChanged := nextNarr != cur.NarrationText
	speed := math.Min(1.4, math.Max(0.8, proj.VoiceSpeed))
	nextDur := cur.DurationMs
	if patch.DurationMs != nil {
		if *patch.DurationMs < 2500 || *patch.DurationMs > 20000 {
			writeError(w, http.StatusBadRequest, "durationMs must be between 2500 and 20000.")
			return
		}
		nextDur = *patch.DurationMs
	} else if narrChanged {
		wc := len(strings.Fields(nextNarr))
		nextDur = int(math.Min(18000, math.Max(3200, math.Round((float64(wc)*414.0)/speed+550.0))))
	}

	var rawProps map[string]any
	if patch.AnimationProps != nil {
		rawProps = patch.AnimationProps
	} else if nextType == cur.SceneType {
		rawProps = cur.AnimationProps
	}
	nextProps := SanitizeAnimationProps(nextType, rawProps, nextHead, proj.Title, targetIdx)

	nextWords := cur.WordTimestamps
	if narrChanged || nextDur != cur.DurationMs {
		nextWords = GenerateEstimatedWordTimestamps(nextNarr, nextDur)
	}

	cur.SceneType = nextType
	cur.OnScreenHeadline = nextHead
	cur.NarrationText = nextNarr
	cur.DurationMs = nextDur
	cur.AnimationProps = nextProps
	cur.WordTimestamps = nextWords
	if patch.ImageURL != nil {
		cur.ImageURL = strings.TrimSpace(*patch.ImageURL)
	}

	proj.Scenes[targetIdx] = cur
	totalMs := 0
	for _, sc := range proj.Scenes {
		totalMs += sc.DurationMs
	}
	totalSec := int(math.Max(15, math.Round(float64(totalMs)/1000.0)))
	scenesBytes, _ := json.Marshal(proj.Scenes)
	nowIso := time.Now().UTC().Format(time.RFC3339Nano)

	_, _ = s.DB.Exec("UPDATE video_projects SET scenes_json = ?, duration_sec = ?, updated_at = ? WHERE id = ? AND user_id = ?",
		string(scenesBytes), totalSec, nowIso, id, u.ID)

	writeJSON(w, http.StatusOK, map[string]any{
		"status":      "scene_updated",
		"scene":       cur,
		"scenes":      proj.Scenes,
		"durationSec": totalSec,
	})
}

func (s *Server) HandleDeleteScene(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	id := chi.URLParam(r, "id")
	sceneID := chi.URLParam(r, "sceneId")

	proj, err := s.getUserProjectByID(u.ID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Project not found in your isolated workspace.")
		return
	}
	if len(proj.Scenes) <= 1 {
		writeError(w, http.StatusBadRequest, "A storyboard must contain at least 1 scene.")
		return
	}

	remaining := make([]SceneData, 0, len(proj.Scenes)-1)
	found := false
	for _, sc := range proj.Scenes {
		if sc.SceneID == sceneID {
			found = true
			continue
		}
		sc.OrderIndex = len(remaining) + 1
		remaining = append(remaining, sc)
	}
	if !found {
		writeError(w, http.StatusNotFound, "Scene not found in this project.")
		return
	}

	totalMs := 0
	for _, sc := range remaining {
		totalMs += sc.DurationMs
	}
	totalSec := int(math.Max(10, math.Round(float64(totalMs)/1000.0)))
	scenesBytes, _ := json.Marshal(remaining)
	nowIso := time.Now().UTC().Format(time.RFC3339Nano)

	_, _ = s.DB.Exec("UPDATE video_projects SET scenes_json = ?, duration_sec = ?, updated_at = ? WHERE id = ? AND user_id = ?",
		string(scenesBytes), totalSec, nowIso, id, u.ID)

	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "scene_deleted",
		"deletedSceneId": sceneID,
		"scenes":         remaining,
		"durationSec":    totalSec,
	})
}

func (s *Server) HandleReorderScenes(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	id := chi.URLParam(r, "id")

	proj, err := s.getUserProjectByID(u.ID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Project not found in your isolated workspace.")
		return
	}

	var body struct {
		OrderedSceneIDs []string `json:"orderedSceneIds"`
	}
	if err := decodeJSON(r, &body); err != nil || len(body.OrderedSceneIDs) == 0 {
		writeError(w, http.StatusBadRequest, "orderedSceneIds array is required.")
		return
	}
	if len(body.OrderedSceneIDs) != len(proj.Scenes) {
		writeError(w, http.StatusBadRequest, "orderedSceneIds count must match existing project scenes.")
		return
	}

	byID := make(map[string]SceneData, len(proj.Scenes))
	for _, sc := range proj.Scenes {
		byID[sc.SceneID] = sc
	}

	reordered := make([]SceneData, 0, len(proj.Scenes))
	for i, sid := range body.OrderedSceneIDs {
		sc, ok := byID[sid]
		if !ok {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("Unknown scene id in reorder payload: %s", sid))
			return
		}
		sc.OrderIndex = i + 1
		reordered = append(reordered, sc)
		delete(byID, sid)
	}

	scenesBytes, _ := json.Marshal(reordered)
	nowIso := time.Now().UTC().Format(time.RFC3339Nano)
	_, _ = s.DB.Exec("UPDATE video_projects SET scenes_json = ?, updated_at = ? WHERE id = ? AND user_id = ?",
		string(scenesBytes), nowIso, id, u.ID)

	writeJSON(w, http.StatusOK, map[string]any{
		"status": "reordered",
		"scenes": reordered,
	})
}

func (s *Server) HandleGenerateAssets(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	id := chi.URLParam(r, "id")

	proj, err := s.getUserProjectByID(u.ID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Project not found in your isolated workspace.")
		return
	}

	speed := math.Min(1.4, math.Max(0.8, proj.VoiceSpeed))
	synced := make([]SceneData, len(proj.Scenes))
	totalMs := 0
	for i, sc := range proj.Scenes {
		words := len(strings.Fields(sc.NarrationText))
		calMs := int(math.Min(18000, math.Max(3400, math.Round((float64(words)*414.0)/speed+550.0))))
		sc.DurationMs = calMs
		sc.VoiceoverURL = "/api/v1/voices/audition?voiceId=" + proj.VoiceID
		sc.WordTimestamps = GenerateEstimatedWordTimestamps(sc.NarrationText, calMs)
		synced[i] = sc
		totalMs += calMs
	}

	totalSec := int(math.Max(15, math.Round(float64(totalMs)/1000.0)))
	scenesBytes, _ := json.Marshal(synced)
	nowIso := time.Now().UTC().Format(time.RFC3339Nano)

	_, _ = s.DB.Exec("UPDATE video_projects SET scenes_json = ?, duration_sec = ?, updated_at = ? WHERE id = ? AND user_id = ?",
		string(scenesBytes), totalSec, nowIso, id, u.ID)

	writeJSON(w, http.StatusOK, map[string]any{
		"status":      "assets_ready",
		"syncedCount": len(synced),
		"durationSec": totalSec,
		"scenes":      synced,
	})
}

func (s *Server) HandleBackupProject(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	id := chi.URLParam(r, "id")

	proj, err := s.getUserProjectByID(u.ID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Project not found in your isolated workspace.")
		return
	}

	bundle := map[string]any{
		"exportedAt":    time.Now().UTC().Format(time.RFC3339Nano),
		"projectId":     proj.ID,
		"title":         proj.Title,
		"topicPrompt":   proj.TopicPrompt,
		"aspectRatio":   proj.AspectRatio,
		"durationSec":   proj.DurationSec,
		"voiceEngine":   proj.VoiceEngine,
		"voiceId":       proj.VoiceID,
		"voiceSpeed":    proj.VoiceSpeed,
		"subtitleStyle": proj.SubtitleStyle,
		"scenes":        proj.Scenes,
	}

	raw, _ := json.MarshalIndent(bundle, "", "  ")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="animora-storyboard-backup-%s.json"`, proj.ID))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}
