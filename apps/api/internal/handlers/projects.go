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
	case "cartoon_story":
		return map[string]any{
			"environment":   "jungle_clearing",
			"scene_fx":      "brawl_dust",
			"comic_callout": "💥 JUNGLE ACTION!",
			"actors": []map[string]any{
				{"species": "lion", "action": "fight_left", "position": "center_left"},
				{"species": "lion_rival", "action": "fight_right", "position": "center_right", "flip_x": true},
				{"species": "cat", "action": "record_phone", "position": "foreground_left"},
				{"species": "donkey", "action": "laugh_point", "position": "foreground_right", "flip_x": true},
			},
		}
	case "cartoon_3d":
		return map[string]any{
			"world_preset": "bedroom_3d",
			"camera_rig":   "orbit_smooth",
			"gadget_prop":  "time_gadget",
			"callout_3d":   "🤖✨ जादुई 3D गैजेट कमाल!",
			"actors": []map[string]any{
				{"role": "robot_cat", "action": "pull_gadget", "slot": "center_left"},
				{"role": "kid_boy", "action": "panic_jump", "slot": "center_right"},
			},
		}
	case "cinematic_cartoon":
		return map[string]any{
			"shot_type":     "boy_running_rain",
			"weather":       "monsoon_storm",
			"story_caption": "🌧️ तूफानी रात में रेस्क्यू मिशन!",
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

func extractStoryCast(prompt string) (fighterA, fighterB, camA, camB string) {
	lower := strings.ToLower(prompt)
	var mentioned []string
	catalog := []struct {
		species string
		keys    []string
	}{
		{"lion", []string{"lion", "lions", "sher", "शेर"}},
		{"cat", []string{"cat", "cats", "billi", "बिल्ली"}},
		{"donkey", []string{"donkey", "donkeys", "gadha", "गधा", "गधे"}},
		{"monkey", []string{"monkey", "monkeys", "bandar", "बंदर"}},
		{"elephant", []string{"elephant", "hathi", "हाथी"}},
		{"fox", []string{"fox", "lomdi", "लोमड़ी"}},
	}
	for _, item := range catalog {
		for _, k := range item.keys {
			if strings.Contains(lower, k) {
				mentioned = append(mentioned, item.species)
				break
			}
		}
	}

	hasTwoLions := strings.Contains(lower, "two lion") || strings.Contains(lower, "2 lion") || strings.Contains(lower, "lions") || strings.Contains(lower, "दो शेर") || strings.Contains(lower, "शेरों")
	fighterA = "lion"
	fighterB = "lion_rival"
	camA = "cat"
	camB = "donkey"

	if !hasTwoLions && len(mentioned) >= 2 {
		fighterA = mentioned[0]
		if mentioned[0] == "lion" && len(mentioned) >= 3 {
			fighterB = "lion_rival"
			camA = mentioned[1]
			camB = mentioned[2]
		} else if len(mentioned) >= 4 {
			fighterB = mentioned[1]
			camA = mentioned[2]
			camB = mentioned[3]
		}
	} else {
		nonLions := []string{}
		for _, sp := range mentioned {
			if sp != "lion" {
				nonLions = append(nonLions, sp)
			}
		}
		if len(nonLions) >= 1 {
			camA = nonLions[0]
		}
		if len(nonLions) >= 2 {
			camB = nonLions[1]
		}
	}
	return
}

func speciesHindiName(sp string) string {
	switch sp {
	case "lion", "lion_rival":
		return "शेर"
	case "cat":
		return "बिल्ली"
	case "donkey":
		return "गधा"
	case "monkey":
		return "बंदर"
	case "elephant":
		return "हाथी"
	case "fox":
		return "लोमड़ी"
	default:
		return "शेर"
	}
}

func speciesEnglishName(sp string) string {
	switch sp {
	case "lion", "lion_rival":
		return "Lion"
	case "cat":
		return "Cat"
	case "donkey":
		return "Donkey"
	case "monkey":
		return "Monkey"
	case "elephant":
		return "Elephant"
	case "fox":
		return "Fox"
	default:
		return "Lion"
	}
}

func buildDynamicCartoonStoryScenes(title, topicPrompt, hookLine, language string, durationSec int, voiceSpeed float64) []SceneData {
	fighterA, fighterB, camA, camB := extractStoryCast(topicPrompt + " " + title)
	isHindi := strings.EqualFold(language, "hi") || containsDevanagari(topicPrompt) || containsDevanagari(title) || strings.Contains(strings.ToLower(topicPrompt), "hindi")

	type storyBeat struct {
		head  string
		narr  string
		props map[string]any
	}

	var beats []storyBeat
	if isHindi {
		cA := speciesHindiName(camA)
		cB := speciesHindiName(camB)
		fA := speciesHindiName(fighterA)
		beats = []storyBeat{
			{
				head: fmt.Sprintf("जंगल में दो %s की भयंकर लड़ाई! 🦁💥", fA),
				narr: fmt.Sprintf("एक दिन घने जंगल के बीचों-बीच दो ताकतवर %s आपस में भिड़ गए! दोनों दहाड़ मार-मार कर ऐसे लड़ रहे थे कि पूरा जंगल हिल उठा!", fA),
				props: map[string]any{
					"environment":   "jungle_clearing",
					"scene_fx":      "brawl_dust",
					"comic_callout": "💥 ढिशूम! जंगल में महा-मुकाबला!",
					"actors": []map[string]any{
						{"species": fighterA, "action": "fight_left", "position": "center_left"},
						{"species": fighterB, "action": "fight_right", "position": "center_right", "flip_x": true},
						{"species": camA, "action": "talk", "position": "foreground_left", "scale": 0.84},
						{"species": camB, "action": "laugh_point", "position": "foreground_right", "flip_x": true, "scale": 0.84},
					},
				},
			},
			{
				head: fmt.Sprintf("चालाक %s और %s ने निकाला कैमरा! 📱😂", cA, cB),
				narr: fmt.Sprintf("झाड़ियों के पीछे छुपी चालाक %s ने तुरंत अपना स्मार्टफोन निकाला, और पास खड़ा %s हँस-हँस कर पूरी लड़ाई का वीडियो रिकॉर्ड करने लगा!", cA, cB),
				props: map[string]any{
					"environment":   "jungle_bushes",
					"scene_fx":      "phone_rec_overlay",
					"comic_callout": fmt.Sprintf("🔴 REC • %s और %s का खुफिया कैमरा!", cA, cB),
					"actors": []map[string]any{
						{"species": fighterA, "action": "fight_left", "position": "center_left", "scale": 0.9},
						{"species": fighterB, "action": "fight_right", "position": "center_right", "flip_x": true, "scale": 0.9},
						{"species": camA, "action": "record_phone", "position": "foreground_left", "scale": 1.05},
						{"species": camB, "action": "laugh_point", "position": "foreground_right", "flip_x": true, "scale": 1.05},
					},
				},
			},
			{
				head: "जंगल-ग्राम पर वीडियो अपलोड! 📲🚀",
				narr: fmt.Sprintf("लड़ाई खत्म भी नहीं हुई थी कि नटखट %s और %s ने दनादन बटन दबाया और ये मज़ेदार वीडियो पूरे जंगल के नेटवर्क पर फैला दिया!", cA, cB),
				props: map[string]any{
					"environment":   "treetop_signal",
					"scene_fx":      "viral_upload_waves",
					"comic_callout": "📲 JUNGLE-GRAM पर सुपरफास्ट अपलोड!",
					"actors": []map[string]any{
						{"species": camA, "action": "upload_viral", "position": "center_left", "scale": 1.12},
						{"species": camB, "action": "celebrate", "position": "center_right", "flip_x": true, "scale": 1.12},
					},
				},
			},
			{
				head: "पूरे जंगल में फैल गया वायरल वीडियो! 🔥🤣",
				narr: "बस फिर क्या था! पेड़ पर बैठे बंदर, नदी किनारे हाथी, लोमड़ी और सारे जानवर अपने-अपने फोन पर लड़ाई देखकर लोट-पोट होकर हँसने लगे!",
				props: map[string]any{
					"environment":   "forest_crowd",
					"scene_fx":      "viral_hearts_stream",
					"comic_callout": "😂 बंदर, हाथी और पूरा जंगल लोट-पोट!",
					"actors": []map[string]any{
						{"species": "monkey", "action": "watch_phone", "position": "left", "scale": 0.98},
						{"species": "elephant", "action": "watch_phone", "position": "center_left", "scale": 1.04},
						{"species": "fox", "action": "watch_phone", "position": "center_right", "flip_x": true, "scale": 0.98},
						{"species": camB, "action": "laugh_point", "position": "right", "flip_x": true, "scale": 0.98},
					},
				},
			},
			{
				head: fmt.Sprintf("दोनों %s ने देखा अपना वायरल मीम! 😱🩹", fA),
				narr: fmt.Sprintf("जब पट्टी बाँधे दोनों %s ने फोन पर अपने ही तमाशे के बीस लाख व्यूज़ देखे, तो शर्म के मारे दोनों के पसीने छूट गए!", fA),
				props: map[string]any{
					"environment":   "jungle_clearing",
					"scene_fx":      "shock_sweat",
					"comic_callout": "😱 अरे बाप रे! हम तो पूरे जंगल में वायरल हो गए!",
					"actors": []map[string]any{
						{"species": fighterA, "action": "embarrassed", "position": "center_left", "scale": 1.1},
						{"species": fighterB, "action": "embarrassed", "position": "center_right", "flip_x": true, "scale": 1.1},
					},
				},
			},
			{
				head: fmt.Sprintf("%s और %s बने जंगल के स्टार रिपोर्टर! 👑🎬", cA, cB),
				narr: fmt.Sprintf("उधर %s और %s रातों-रात जंगल के सुपरस्टार रिपोर्टर बन गए! कहानी मज़ेदार लगी तो अभी लाइक ठोको और अगली कार्टून कहानी के लिए फॉलो करो!", cA, cB),
				props: map[string]any{
					"environment":   "sunset_stage",
					"scene_fx":      "viral_hearts_stream",
					"comic_callout": "👑 जंगल के नंबर-1 वायरल रिपोर्टर! 🔥",
					"actors": []map[string]any{
						{"species": fighterA, "action": "embarrassed", "position": "left", "scale": 0.88},
						{"species": camA, "action": "record_phone", "position": "center_left", "scale": 1.1},
						{"species": camB, "action": "celebrate", "position": "center_right", "flip_x": true, "scale": 1.1},
						{"species": fighterB, "action": "embarrassed", "position": "right", "flip_x": true, "scale": 0.88},
					},
				},
			},
		}
	} else {
		cA := speciesEnglishName(camA)
		cB := speciesEnglishName(camB)
		fA := speciesEnglishName(fighterA)
		beats = []storyBeat{
			{
				head: fmt.Sprintf("Two Fierce %ss Clash in the Forest! 🦁💥", fA),
				narr: fmt.Sprintf("Deep inside the sunny jungle clearing, two mighty %ss started roaring and wrestling in a giant cloud of dust over who owned the royal rock!", strings.ToLower(fA)),
				props: map[string]any{
					"environment":   "jungle_clearing",
					"scene_fx":      "brawl_dust",
					"comic_callout": "💥 HUGE JUNGLE SHOWDOWN!",
					"actors": []map[string]any{
						{"species": fighterA, "action": "fight_left", "position": "center_left"},
						{"species": fighterB, "action": "fight_right", "position": "center_right", "flip_x": true},
						{"species": camA, "action": "talk", "position": "foreground_left", "scale": 0.84},
						{"species": camB, "action": "laugh_point", "position": "foreground_right", "flip_x": true, "scale": 0.84},
					},
				},
			},
			{
				head: fmt.Sprintf("Sneaky %s & %s Hit Record! 📱😂", cA, cB),
				narr: fmt.Sprintf("Hiding right behind the bushes, a clever %s pulled out a smartphone and zoomed in while a hilarious %s pointed and laughed uncontrollably!", strings.ToLower(cA), strings.ToLower(cB)),
				props: map[string]any{
					"environment":   "jungle_bushes",
					"scene_fx":      "phone_rec_overlay",
					"comic_callout": fmt.Sprintf("🔴 REC • %s & %s Secret Camera!", cA, cB),
					"actors": []map[string]any{
						{"species": fighterA, "action": "fight_left", "position": "center_left", "scale": 0.9},
						{"species": fighterB, "action": "fight_right", "position": "center_right", "flip_x": true, "scale": 0.9},
						{"species": camA, "action": "record_phone", "position": "foreground_left", "scale": 1.05},
						{"species": camB, "action": "laugh_point", "position": "foreground_right", "flip_x": true, "scale": 1.05},
					},
				},
			},
			{
				head: "Uploaded Straight to Jungle-Gram! 📲🚀",
				narr: fmt.Sprintf("Before the dust even settled, the %s tapped upload and blasted the funny fight video straight across the entire forest network!", strings.ToLower(cA)),
				props: map[string]any{
					"environment":   "treetop_signal",
					"scene_fx":      "viral_upload_waves",
					"comic_callout": "📲 BLASTING VIRAL ACROSS THE FOREST!",
					"actors": []map[string]any{
						{"species": camA, "action": "upload_viral", "position": "center_left", "scale": 1.12},
						{"species": camB, "action": "celebrate", "position": "center_right", "flip_x": true, "scale": 1.12},
					},
				},
			},
			{
				head: "The Whole Forest Laughs Together! 🔥🤣",
				narr: "Within minutes, monkeys in the trees, elephants by the river, and clever foxes were all glued to their glowing phones laughing nonstop!",
				props: map[string]any{
					"environment":   "forest_crowd",
					"scene_fx":      "viral_hearts_stream",
					"comic_callout": "😂 2.5 MILLION FOREST VIEWS!",
					"actors": []map[string]any{
						{"species": "monkey", "action": "watch_phone", "position": "left", "scale": 0.98},
						{"species": "elephant", "action": "watch_phone", "position": "center_left", "scale": 1.04},
						{"species": "fox", "action": "watch_phone", "position": "center_right", "flip_x": true, "scale": 0.98},
						{"species": camB, "action": "laugh_point", "position": "right", "flip_x": true, "scale": 0.98},
					},
				},
			},
			{
				head: fmt.Sprintf("Both %ss Discover They Went Viral! 😱🩹", fA),
				narr: fmt.Sprintf("Covered in cartoon bandages, both %ss spotted their silly brawl trending at number one and turned bright red with embarrassment!", strings.ToLower(fA)),
				props: map[string]any{
					"environment":   "jungle_clearing",
					"scene_fx":      "shock_sweat",
					"comic_callout": "😱 OH NO! WE ARE MEME #1!",
					"actors": []map[string]any{
						{"species": fighterA, "action": "embarrassed", "position": "center_left", "scale": 1.1},
						{"species": fighterB, "action": "embarrassed", "position": "center_right", "flip_x": true, "scale": 1.1},
					},
				},
			},
			{
				head: fmt.Sprintf("%s & %s Become Forest Legends! 👑🎬", cA, cB),
				narr: fmt.Sprintf("Meanwhile, the %s and %s became the most famous reporters in the whole jungle! Smash like and follow for the next animated story!", strings.ToLower(cA), strings.ToLower(cB)),
				props: map[string]any{
					"environment":   "sunset_stage",
					"scene_fx":      "viral_hearts_stream",
					"comic_callout": "👑 JUNGLE MEDIA LEGENDS! 🔥",
					"actors": []map[string]any{
						{"species": fighterA, "action": "embarrassed", "position": "left", "scale": 0.88},
						{"species": camA, "action": "record_phone", "position": "center_left", "scale": 1.1},
						{"species": camB, "action": "celebrate", "position": "center_right", "flip_x": true, "scale": 1.1},
						{"species": fighterB, "action": "embarrassed", "position": "right", "flip_x": true, "scale": 0.88},
					},
				},
			},
		}
	}

	out := make([]SceneData, 0, len(beats))
	for i, b := range beats {
		wc := len(strings.Fields(b.narr))
		// Target ~6.6s–7.2s per scene so 6 scenes = ~40 seconds!
		durMs := int(math.Min(9500, math.Max(6200, math.Round((float64(wc)*300.0)/voiceSpeed+800.0))))
		scHex, _ := security.RandomHex(4)
		out = append(out, SceneData{
			SceneID:          "sc_" + scHex,
			OrderIndex:       i + 1,
			SceneType:        "cartoon_story",
			OnScreenHeadline: b.head,
			NarrationText:    b.narr,
			VisualPrompt:     fmt.Sprintf("%s — %s", title, b.head),
			AnimationProps:   b.props,
			WordTimestamps:   GenerateEstimatedWordTimestamps(b.narr, durMs),
			DurationMs:       durMs,
		})
	}
	return out
}

func buildDynamicCartoon3DScenes(title, topicPrompt, language string, voiceSpeed float64) []SceneData {
	isHindi := strings.EqualFold(language, "hi") || containsDevanagari(topicPrompt) || containsDevanagari(title) || strings.Contains(strings.ToLower(topicPrompt), "hindi")

	type beat3D struct {
		head  string
		narr  string
		props map[string]any
	}

	var beats []beat3D
	if isHindi {
		beats = []beat3D{
			{
				head: "नोबी के कमरे में होमवर्क का हंगामा! 😭📚",
				narr: "अरे डोरा-बॉट मेरी मदद करो! स्कूल का इतना सारा होमवर्क मिला है और बाहर पार्क में सब दोस्त मेरा इंतज़ार कर रहे हैं!",
				props: map[string]any{
					"world_preset": "bedroom_3d",
					"camera_rig":   "dolly_in",
					"gadget_prop":  "none",
					"callout_3d":   "😭 डोरा-बॉट प्लीज़ कोई जादुई गैजेट निकालो!",
					"actors": []map[string]any{
						{"role": "robot_cat", "action": "talk_wave", "slot": "center_left"},
						{"role": "kid_boy", "action": "panic_jump", "slot": "center_right"},
					},
				},
			},
			{
				head: "4D पॉकेट से निकला जादुई 3D गैजेट! 🤖✨",
				narr: "अरे रोना बंद करो मेरे दोस्त! देखो मेरी जादुई फोर-डी पॉकेट से निकला है सुपर स्मार्ट टाइम गैजेट और उड़ने वाला ताकेकॉप्टर!",
				props: map[string]any{
					"world_preset": "pocket_magic_3d",
					"camera_rig":   "orbit_smooth",
					"gadget_prop":  "time_gadget",
					"callout_3d":   "✨ टन-टड़ा! 4D पॉकेट का सुपर गैजेट!",
					"actors": []map[string]any{
						{"role": "robot_cat", "action": "pull_gadget", "slot": "center_left"},
						{"role": "kid_boy", "action": "celebrate_3d", "slot": "center_right"},
					},
				},
			},
			{
				head: "खुला कहीं भी जाने वाला गुलाबी 3D दरवाज़ा! 🚪🌈",
				narr: "चलो अब गुलाबी जादुई दरवाज़ा खोलते हैं! जैसे ही दरवाज़ा खुला, सामने चमकता हुआ पार्क और खुला नीला आसमान आ गया!",
				props: map[string]any{
					"world_preset": "park_portal_3d",
					"camera_rig":   "hero_low_angle",
					"gadget_prop":  "anywhere_door",
					"callout_3d":   "🚪 कहीं भी जाने वाला 3D दरवाज़ा खुला!",
					"actors": []map[string]any{
						{"role": "robot_cat", "action": "walk_happy", "slot": "left"},
						{"role": "kid_boy", "action": "walk_happy", "slot": "right"},
					},
				},
			},
			{
				head: "ताकेकॉप्टर लगाकर बादलों के ऊपर उड़ान! 🚁☁️",
				narr: "सिर पर ताकेकॉप्टर लगाया और ज़ूम! दोनों दोस्त सफेद रुई जैसे बादलों को चीरते हुए पूरे शहर की छतों के ऊपर उड़ने लगे!",
				props: map[string]any{
					"world_preset": "sky_flight_3d",
					"camera_rig":   "sky_tracking",
					"gadget_prop":  "bamboo_copter",
					"callout_3d":   "🚁 वाह! बादलों के बीच 3D सुपर उड़ान!",
					"actors": []map[string]any{
						{"role": "robot_cat", "action": "fly_copter", "slot": "center_left", "has_copter": true},
						{"role": "kid_boy", "action": "fly_copter", "slot": "center_right", "has_copter": true},
					},
				},
			},
			{
				head: "पार्क में सारे दोस्तों ने देखा 3D कमाल! 🎉🤩",
				narr: "जब दोनों आसमान से सीधे पार्क के पाइप वाले मैदान में उतरे, तो शिज़ु और तकेशी यह जादुई नज़ारा देखकर खुशी से उछल पड़े!",
				props: map[string]any{
					"world_preset": "park_friends_3d",
					"camera_rig":   "orbit_smooth",
					"gadget_prop":  "none",
					"callout_3d":   "🤩 पार्क के दोस्तों में मची धूम!",
					"actors": []map[string]any{
						{"role": "girl_friend", "action": "celebrate_3d", "slot": "left"},
						{"role": "robot_cat", "action": "talk_wave", "slot": "center_left"},
						{"role": "kid_boy", "action": "celebrate_3d", "slot": "center_right"},
						{"role": "bully_kid", "action": "celebrate_3d", "slot": "right"},
					},
				},
			},
			{
				head: "सच्ची दोस्ती और शाम का सुनहरा नज़ारा! 🌅💙",
				narr: "हर मुश्किल में साथ निभाने वाला ऐसा प्यारा रोबोट दोस्त हो तो ज़िंदगी मज़ेदार बन जाती है! वीडियो पसंद आया तो अभी लाइक और फॉलो करो!",
				props: map[string]any{
					"world_preset": "sunset_town_3d",
					"camera_rig":   "dolly_in",
					"gadget_prop":  "none",
					"callout_3d":   "💙 सबसे पक्की 3D दोस्ती! लाइक और फॉलो करें!",
					"actors": []map[string]any{
						{"role": "robot_cat", "action": "talk_wave", "slot": "center_left"},
						{"role": "kid_boy", "action": "talk_wave", "slot": "center_right"},
					},
				},
			},
		}
	} else {
		beats = []beat3D{
			{
				head: "Homework Panic in the 3D Bedroom! 😭📚",
				narr: "Help me Dora-Bot! I have a giant stack of homework on my desk and everyone is already waiting for me at the playground!",
				props: map[string]any{
					"world_preset": "bedroom_3d",
					"camera_rig":   "dolly_in",
					"gadget_prop":  "none",
					"callout_3d":   "😭 HELP ME DORA-BOT!",
					"actors": []map[string]any{
						{"role": "robot_cat", "action": "talk_wave", "slot": "center_left"},
						{"role": "kid_boy", "action": "panic_jump", "slot": "center_right"},
					},
				},
			},
			{
				head: "Magical 4D Pocket Gadget Reveal! 🤖✨",
				narr: "Don't worry my best friend! Look what just floated out of my magical four-D pocket—the glowing Time Gadget and twin Sky Copters!",
				props: map[string]any{
					"world_preset": "pocket_magic_3d",
					"camera_rig":   "orbit_smooth",
					"gadget_prop":  "time_gadget",
					"callout_3d":   "✨ TA-DA! 4D POCKET FUTURE GADGET!",
					"actors": []map[string]any{
						{"role": "robot_cat", "action": "pull_gadget", "slot": "center_left"},
						{"role": "kid_boy", "action": "celebrate_3d", "slot": "center_right"},
					},
				},
			},
			{
				head: "Opening the 3D Pink Portal Door! 🚪🌈",
				narr: "One turn of the golden knob swings open the magical pink portal door—stepping straight from the room into the sunny town park!",
				props: map[string]any{
					"world_preset": "park_portal_3d",
					"camera_rig":   "hero_low_angle",
					"gadget_prop":  "anywhere_door",
					"callout_3d":   "🚪 MAGICAL 3D PORTAL DOOR!",
					"actors": []map[string]any{
						{"role": "robot_cat", "action": "walk_happy", "slot": "left"},
						{"role": "kid_boy", "action": "walk_happy", "slot": "right"},
					},
				},
			},
			{
				head: "Soaring Through 3D Clouds with Sky-Copters! 🚁☁️",
				narr: "Spinning rotors lift them high into the blue sky, banking smoothly past fluffy white three-D clouds above miniature town rooftops!",
				props: map[string]any{
					"world_preset": "sky_flight_3d",
					"camera_rig":   "sky_tracking",
					"gadget_prop":  "bamboo_copter",
					"callout_3d":   "🚁 FLYING ABOVE THE 3D TOWN!",
					"actors": []map[string]any{
						{"role": "robot_cat", "action": "fly_copter", "slot": "center_left", "has_copter": true},
						{"role": "kid_boy", "action": "fly_copter", "slot": "center_right", "has_copter": true},
					},
				},
			},
			{
				head: "All Friends Cheer at the 3D Park! 🎉🤩",
				narr: "Touching down right beside the playground pipes, their neighborhood friends jump and cheer in amazement at the futuristic gadget!",
				props: map[string]any{
					"world_preset": "park_friends_3d",
					"camera_rig":   "orbit_smooth",
					"gadget_prop":  "none",
					"callout_3d":   "🤩 AMAZED AT THE 3D PLAYGROUND!",
					"actors": []map[string]any{
						{"role": "girl_friend", "action": "celebrate_3d", "slot": "left"},
						{"role": "robot_cat", "action": "talk_wave", "slot": "center_left"},
						{"role": "kid_boy", "action": "celebrate_3d", "slot": "center_right"},
						{"role": "bully_kid", "action": "celebrate_3d", "slot": "right"},
					},
				},
			},
			{
				head: "Golden Sunset Best-Friends Finale! 🌅💙",
				narr: "With a futuristic robot cat by your side, every single day turns into a magical adventure! Like and follow for more three-D stories!",
				props: map[string]any{
					"world_preset": "sunset_town_3d",
					"camera_rig":   "dolly_in",
					"gadget_prop":  "none",
					"callout_3d":   "💙 BEST FRIENDS FOREVER IN 3D!",
					"actors": []map[string]any{
						{"role": "robot_cat", "action": "talk_wave", "slot": "center_left"},
						{"role": "kid_boy", "action": "talk_wave", "slot": "center_right"},
					},
				},
			},
		}
	}

	out := make([]SceneData, 0, len(beats))
	for i, b := range beats {
		wc := len(strings.Fields(b.narr))
		durMs := int(math.Min(9500, math.Max(6200, math.Round((float64(wc)*300.0)/voiceSpeed+800.0))))
		scHex, _ := security.RandomHex(4)
		out = append(out, SceneData{
			SceneID:          "sc_" + scHex,
			OrderIndex:       i + 1,
			SceneType:        "cartoon_3d",
			OnScreenHeadline: b.head,
			NarrationText:    b.narr,
			VisualPrompt:     fmt.Sprintf("%s — %s", title, b.head),
			AnimationProps:   b.props,
			WordTimestamps:   GenerateEstimatedWordTimestamps(b.narr, durMs),
			DurationMs:       durMs,
		})
	}
	return out
}

func (s *Server) generateStoryboardScenes(userID, title, topicPrompt, hookLine, mode, customScript, language string, durationSec int, primaryTemplate string, voiceSpeed float64) ([]SceneData, string) {
	if voiceSpeed <= 0 {
		voiceSpeed = 1.0
	}

	targetCount := 8
	if durationSec <= 30 {
		targetCount = 5
	} else if durationSec == 40 {
		targetCount = 6
	} else if durationSec >= 90 {
		targetCount = 12
	}

	// Tier 1: Live Gemini 3.5 / Groq LLM Storyboard Director FIRST for ALL templates!
	if mode != "custom_script" {
		if llmScenes, llmProvider := s.tryLLMStoryboard(userID, title, topicPrompt, hookLine, primaryTemplate, language, targetCount, voiceSpeed); len(llmScenes) >= 3 {
			return llmScenes, llmProvider
		}
	}

	// Tier 2: Offline Fallback Story Directors if LLM is unreachable
	if primaryTemplate == "cartoon_3d" && mode != "custom_script" {
		return buildDynamicCartoon3DScenes(title, topicPrompt, language, voiceSpeed), "animora-3d-cgi-director"
	}
	if primaryTemplate == "cartoon_story" && mode != "custom_script" {
		return buildDynamicCartoonStoryScenes(title, topicPrompt, hookLine, language, durationSec, voiceSpeed), "animora-cartoon-story-director"
	}

	templatesCycle := []string{primaryTemplate, "diagram_flow", "split_comparison", "stat_counter", "illustrated_motion"}
	if primaryTemplate == "kids_counting" {
		templatesCycle = []string{"kids_counting", "illustrated_motion", "kids_counting", "diagram_flow", "kids_counting"}
	} else if primaryTemplate == "character_explainer" {
		templatesCycle = []string{"character_explainer"}
	} else if primaryTemplate == "cartoon_story" {
		templatesCycle = []string{"cartoon_story"}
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
		Language        string  `json:"language"`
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
	if len([]rune(title)) < 3 || len([]rune(title)) > 160 {
		writeError(w, http.StatusBadRequest, "Please enter a video title (at least 3 characters).")
		return
	}
	if len([]rune(topicPrompt)) < 3 || len([]rune(topicPrompt)) > 4000 {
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
	if mode == "custom_script" && len([]rune(strings.TrimSpace(body.CustomScript))) < 15 {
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
		dur = 40
	}
	if dur != 30 && dur != 40 && dur != 60 && dur != 90 {
		writeError(w, http.StatusBadRequest, "Duration must be 30, 40, 60, or 90.")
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

	lang := body.Language
	if lang == "" && (strings.HasPrefix(effectiveVoiceID, "hi-") || containsDevanagari(topicPrompt) || containsDevanagari(title)) {
		lang = "hi"
	}
	scenes, providerUsed := s.generateStoryboardScenes(u.ID, title, topicPrompt, body.HookLine, mode, body.CustomScript, lang, dur, tpl, speed)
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
		VisualPrompt     *string        `json:"visualPrompt"`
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
		if h == "" || len([]rune(h)) > 110 {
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
	if patch.VisualPrompt != nil {
		cur.VisualPrompt = strings.TrimSpace(*patch.VisualPrompt)
	}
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
