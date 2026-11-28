package handlers

import (
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/rakeshai-dev/ai-video/apps/api/internal/middleware"
)

var reHex6 = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

func (s *Server) getMemberBrandKit(userID, fallbackWatermark string) map[string]any {
	if fallbackWatermark == "" {
		fallbackWatermark = "@animora_creator"
	}
	nowIso := time.Now().UTC().Format(time.RFC3339Nano)

	var (
		primary, secondary, accent, surface                string
		displayFont, bodyFont, subtitlePreset              string
		voiceEngine, voiceID, wmText, wmPos, updatedAt     string
		wmOpacity, safeGuides, syncActive                  int
	)
	err := s.DB.QueryRow(`
		SELECT primary_color, secondary_color, accent_color, surface_color,
		       display_font, body_font, subtitle_preset, default_voice_engine,
		       default_voice_id, watermark_text, watermark_position,
		       watermark_opacity, safe_zone_guides, sync_active_projects, updated_at
		FROM brand_kits WHERE user_id = ? LIMIT 1`, userID).Scan(
		&primary, &secondary, &accent, &surface,
		&displayFont, &bodyFont, &subtitlePreset, &voiceEngine,
		&voiceID, &wmText, &wmPos,
		&wmOpacity, &safeGuides, &syncActive, &updatedAt,
	)
	if err != nil {
		_, _ = s.DB.Exec(`
			INSERT OR IGNORE INTO brand_kits (
				user_id, primary_color, secondary_color, accent_color, surface_color,
				display_font, body_font, subtitle_preset, default_voice_engine,
				default_voice_id, watermark_text, watermark_position,
				watermark_opacity, safe_zone_guides, sync_active_projects, updated_at
			) VALUES (?, '#FF4F28', '#F59E0B', '#10B981', '#09090B', 'Space Grotesk', 'Plus Jakarta Sans',
			          'karaoke_highlight', 'edge_tts', 'en-US-ChristopherNeural', ?, 'top-right', 70, 1, 1, ?)`,
			userID, fallbackWatermark, nowIso,
		)
		primary, secondary, accent, surface = "#FF4F28", "#F59E0B", "#10B981", "#09090B"
		displayFont, bodyFont, subtitlePreset = "Space Grotesk", "Plus Jakarta Sans", "karaoke_highlight"
		voiceEngine, voiceID = "edge_tts", "en-US-ChristopherNeural"
		wmText, wmPos = fallbackWatermark, "top-right"
		wmOpacity, safeGuides, syncActive = 70, 1, 1
		updatedAt = nowIso
	}

	return map[string]any{
		"userId":             userID,
		"primaryColor":       strings.ToUpper(primary),
		"secondaryColor":     strings.ToUpper(secondary),
		"accentColor":        strings.ToUpper(accent),
		"surfaceColor":       strings.ToUpper(surface),
		"displayFont":        displayFont,
		"bodyFont":           bodyFont,
		"subtitlePreset":     subtitlePreset,
		"defaultVoiceEngine": voiceEngine,
		"defaultVoiceId":     voiceID,
		"watermarkText":      wmText,
		"watermarkPosition":  wmPos,
		"watermarkOpacity":   wmOpacity,
		"safeZoneGuides":     safeGuides != 0,
		"syncActiveProjects": syncActive != 0,
		"updatedAt":          updatedAt,
	}
}

func (s *Server) HandleGetBrandKit(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	fb := "@" + u.WorkspaceSlug
	if u.InstagramHandle != nil && *u.InstagramHandle != "" {
		fb = *u.InstagramHandle
	}
	var draftCnt int
	_ = s.DB.QueryRow("SELECT COUNT(*) FROM video_projects WHERE user_id = ? AND status = 'draft'", u.ID).Scan(&draftCnt)

	writeJSON(w, http.StatusOK, map[string]any{
		"brandKit":           s.getMemberBrandKit(u.ID, fb),
		"draftProjectsCount": draftCnt,
		"voices":             VoiceCatalog,
	})
}

func (s *Server) HandleUpdateBrandKit(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	fb := "@" + u.WorkspaceSlug
	if u.InstagramHandle != nil && *u.InstagramHandle != "" {
		fb = *u.InstagramHandle
	}
	cur := s.getMemberBrandKit(u.ID, fb)

	var body struct {
		PrimaryColor       *string `json:"primaryColor"`
		SecondaryColor     *string `json:"secondaryColor"`
		AccentColor        *string `json:"accentColor"`
		SurfaceColor       *string `json:"surfaceColor"`
		DisplayFont        *string `json:"displayFont"`
		BodyFont           *string `json:"bodyFont"`
		SubtitlePreset     *string `json:"subtitlePreset"`
		DefaultVoiceEngine *string `json:"defaultVoiceEngine"`
		DefaultVoiceID     *string `json:"defaultVoiceId"`
		WatermarkText      *string `json:"watermarkText"`
		WatermarkPosition  *string `json:"watermarkPosition"`
		WatermarkOpacity   *int    `json:"watermarkOpacity"`
		SafeZoneGuides     *bool   `json:"safeZoneGuides"`
		SyncActiveProjects *bool   `json:"syncActiveProjects"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid Brand Kit settings.")
		return
	}

	pickHex := func(in *string, curKey string) (string, bool) {
		if in == nil {
			v, _ := cur[curKey].(string)
			return v, true
		}
		trimmed := strings.ToUpper(strings.TrimSpace(*in))
		if !reHex6.MatchString(trimmed) {
			return "", false
		}
		return trimmed, true
	}

	pCol, ok1 := pickHex(body.PrimaryColor, "primaryColor")
	sCol, ok2 := pickHex(body.SecondaryColor, "secondaryColor")
	aCol, ok3 := pickHex(body.AccentColor, "accentColor")
	sfCol, ok4 := pickHex(body.SurfaceColor, "surfaceColor")
	if !ok1 || !ok2 || !ok3 || !ok4 {
		writeError(w, http.StatusBadRequest, "Colors must be valid 6-digit hex codes (e.g. #FF4F28).")
		return
	}

	dispFont, _ := cur["displayFont"].(string)
	if body.DisplayFont != nil {
		switch *body.DisplayFont {
		case "Space Grotesk", "Plus Jakarta Sans", "Montserrat", "Fredoka":
			dispFont = *body.DisplayFont
		default:
			writeError(w, http.StatusBadRequest, "Unsupported displayFont.")
			return
		}
	}

	bFont, _ := cur["bodyFont"].(string)
	if body.BodyFont != nil {
		switch *body.BodyFont {
		case "Plus Jakarta Sans", "Inter", "JetBrains Mono":
			bFont = *body.BodyFont
		default:
			writeError(w, http.StatusBadRequest, "Unsupported bodyFont.")
			return
		}
	}

	subPreset, _ := cur["subtitlePreset"].(string)
	if body.SubtitlePreset != nil {
		if !isValidSubtitleStyle(*body.SubtitlePreset) {
			writeError(w, http.StatusBadRequest, "Unsupported subtitlePreset.")
			return
		}
		subPreset = *body.SubtitlePreset
	}

	vEng, _ := cur["defaultVoiceEngine"].(string)
	if body.DefaultVoiceEngine != nil {
		if *body.DefaultVoiceEngine != "edge_tts" && *body.DefaultVoiceEngine != "elevenlabs" {
			writeError(w, http.StatusBadRequest, "Unsupported defaultVoiceEngine.")
			return
		}
		vEng = *body.DefaultVoiceEngine
	}

	vID, _ := cur["defaultVoiceId"].(string)
	if body.DefaultVoiceID != nil {
		if _, ok := FindVoicePersona(strings.TrimSpace(*body.DefaultVoiceID)); !ok {
			writeError(w, http.StatusBadRequest, "Selected default voice persona is not in the supported catalog.")
			return
		}
		vID = strings.TrimSpace(*body.DefaultVoiceID)
	}

	wmText, _ := cur["watermarkText"].(string)
	if body.WatermarkText != nil {
		t := strings.TrimSpace(*body.WatermarkText)
		if len(t) > 36 {
			writeError(w, http.StatusBadRequest, "Watermark text must be 36 characters or fewer.")
			return
		}
		wmText = t
	}

	wmPos, _ := cur["watermarkPosition"].(string)
	if body.WatermarkPosition != nil {
		switch *body.WatermarkPosition {
		case "top-right", "top-left", "bottom-right", "hidden":
			wmPos = *body.WatermarkPosition
		default:
			writeError(w, http.StatusBadRequest, "Invalid watermarkPosition.")
			return
		}
	}

	wmOp, _ := cur["watermarkOpacity"].(int)
	if body.WatermarkOpacity != nil {
		if *body.WatermarkOpacity < 15 || *body.WatermarkOpacity > 100 {
			writeError(w, http.StatusBadRequest, "watermarkOpacity must be between 15 and 100.")
			return
		}
		wmOp = *body.WatermarkOpacity
	}

	safeBool, _ := cur["safeZoneGuides"].(bool)
	if body.SafeZoneGuides != nil {
		safeBool = *body.SafeZoneGuides
	}
	syncBool, _ := cur["syncActiveProjects"].(bool)
	if body.SyncActiveProjects != nil {
		syncBool = *body.SyncActiveProjects
	}

	safeInt, syncInt := 0, 0
	if safeBool {
		safeInt = 1
	}
	if syncBool {
		syncInt = 1
	}

	nowIso := time.Now().UTC().Format(time.RFC3339Nano)
	syncedCount := 0

	tx, err := s.DB.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Transaction failed.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	_, _ = tx.Exec(`
		UPDATE brand_kits
		SET primary_color = ?, secondary_color = ?, accent_color = ?, surface_color = ?,
		    display_font = ?, body_font = ?, subtitle_preset = ?, default_voice_engine = ?,
		    default_voice_id = ?, watermark_text = ?, watermark_position = ?,
		    watermark_opacity = ?, safe_zone_guides = ?, sync_active_projects = ?, updated_at = ?
		WHERE user_id = ?`,
		pCol, sCol, aCol, sfCol, dispFont, bFont, subPreset, vEng, vID,
		wmText, wmPos, wmOp, safeInt, syncInt, nowIso, u.ID,
	)

	if syncBool {
		res, err := tx.Exec(`
			UPDATE video_projects
			SET subtitle_style = ?, voice_engine = ?, voice_id = ?, updated_at = ?
			WHERE user_id = ? AND status = 'draft'`,
			subPreset, vEng, vID, nowIso, u.ID,
		)
		if err == nil {
			n, _ := res.RowsAffected()
			syncedCount = int(n)
		}
	}

	_ = tx.Commit()

	writeJSON(w, http.StatusOK, map[string]any{
		"status":              "saved",
		"brandKit":            s.getMemberBrandKit(u.ID, fb),
		"syncedProjectsCount": syncedCount,
	})
}

func (s *Server) HandleResetBrandKit(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	fb := "@" + u.WorkspaceSlug
	if u.InstagramHandle != nil && *u.InstagramHandle != "" {
		fb = *u.InstagramHandle
	}
	nowIso := time.Now().UTC().Format(time.RFC3339Nano)
	_, _ = s.DB.Exec(`
		UPDATE brand_kits
		SET primary_color = '#FF4F28', secondary_color = '#F59E0B', accent_color = '#10B981',
		    surface_color = '#09090B', display_font = 'Space Grotesk', body_font = 'Plus Jakarta Sans',
		    subtitle_preset = 'karaoke_highlight', default_voice_engine = 'edge_tts',
		    default_voice_id = 'en-US-ChristopherNeural', watermark_text = ?,
		    watermark_position = 'top-right', watermark_opacity = 70,
		    safe_zone_guides = 1, sync_active_projects = 1, updated_at = ?
		WHERE user_id = ?`, fb, nowIso, u.ID)

	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "reset",
		"brandKit": s.getMemberBrandKit(u.ID, fb),
	})
}
