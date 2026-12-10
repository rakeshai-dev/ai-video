package handlers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rakeshai-dev/ai-video/apps/api/internal/config"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/middleware"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/security"
)

type VoicePersona struct {
	VoiceID             string `json:"voiceId"`
	Provider            string `json:"provider"`
	Name                string `json:"name"`
	Initials            string `json:"initials"`
	AccentAndTone       string `json:"accentAndTone"`
	IdealFor            string `json:"idealFor"`
	SampleDuration      string `json:"sampleDuration"`
	IsFreeUnlimited     bool   `json:"isFreeUnlimited"`
	FallbackEdgeVoiceID string `json:"fallbackEdgeVoiceId"`
}

var VoiceCatalog = []VoicePersona{
	{
		VoiceID:             "en-US-ChristopherNeural",
		Provider:            "edge_tts",
		Name:                "Christopher",
		Initials:            "CH",
		AccentAndTone:       "US Male • Deep & Authoritative",
		IdealFor:            "STEM, Tech & Explainer breakdowns",
		SampleDuration:      "0:04",
		IsFreeUnlimited:     true,
		FallbackEdgeVoiceID: "en-US-ChristopherNeural",
	},
	{
		VoiceID:             "en-US-AnaNeural",
		Provider:            "edge_tts",
		Name:                "Ana",
		Initials:            "AN",
		AccentAndTone:       "US Female • Cheerful Kids Voice",
		IdealFor:            "Kids Counting, ABCs & Storybooks",
		SampleDuration:      "0:04",
		IsFreeUnlimited:     true,
		FallbackEdgeVoiceID: "en-US-AnaNeural",
	},
	{
		VoiceID:             "en-US-AriaNeural",
		Provider:            "edge_tts",
		Name:                "Aria",
		Initials:            "AR",
		AccentAndTone:       "US Female • Crisp Reels Host",
		IdealFor:            "High-retention Myth vs. Fact Reels",
		SampleDuration:      "0:04",
		IsFreeUnlimited:     true,
		FallbackEdgeVoiceID: "en-US-AriaNeural",
	},
	{
		VoiceID:             "en-IN-NeerjaNeural",
		Provider:            "edge_tts",
		Name:                "Neerja",
		Initials:            "NJ",
		AccentAndTone:       "Indian English • Warm Educator",
		IdealFor:            "Academic lessons & NCERT/JEE topics",
		SampleDuration:      "0:04",
		IsFreeUnlimited:     true,
		FallbackEdgeVoiceID: "en-IN-NeerjaNeural",
	},
	{
		VoiceID:             "hi-IN-MadhurNeural",
		Provider:            "edge_tts",
		Name:                "Madhur (Hindi)",
		Initials:            "MD",
		AccentAndTone:       "Hindi (India) • Energetic Desi Host",
		IdealFor:            "Sheru Bhai Cartoons, Kahani & Hindi Reels",
		SampleDuration:      "0:04",
		IsFreeUnlimited:     true,
		FallbackEdgeVoiceID: "hi-IN-MadhurNeural",
	},
	{
		VoiceID:             "hi-IN-SwaraNeural",
		Provider:            "edge_tts",
		Name:                "Swara (Hindi)",
		Initials:            "SW",
		AccentAndTone:       "Hindi (India) • Expressive Storyteller",
		IdealFor:            "Hindi Kids Stories, Facts & Explainers",
		SampleDuration:      "0:04",
		IsFreeUnlimited:     true,
		FallbackEdgeVoiceID: "hi-IN-SwaraNeural",
	},
	{
		VoiceID:             "JBFqnCBsd6RMkjVDRZzb",
		Provider:            "elevenlabs",
		Name:                "George (Pro)",
		Initials:            "GG",
		AccentAndTone:       "British Studio • Warm Narrator",
		IdealFor:            "Documentary & Historical Explainers",
		SampleDuration:      "0:05",
		IsFreeUnlimited:     false,
		FallbackEdgeVoiceID: "en-US-ChristopherNeural",
	},
	{
		VoiceID:             "EXAVITQu4vr4xnSDxMaL",
		Provider:            "elevenlabs",
		Name:                "Sarah (Pro)",
		Initials:            "SR",
		AccentAndTone:       "US Studio • Conversational Creator",
		IdealFor:            "Finance, Startup & Product Reels",
		SampleDuration:      "0:04",
		IsFreeUnlimited:     false,
		FallbackEdgeVoiceID: "en-US-AriaNeural",
	},
	{
		VoiceID:             "XrExE9yKIg1WjnnlVkGX",
		Provider:            "elevenlabs",
		Name:                "Matilda (Pro)",
		Initials:            "MT",
		AccentAndTone:       "Expressive • Kids & Storytelling",
		IdealFor:            "Early learning & Illustrated fables",
		SampleDuration:      "0:04",
		IsFreeUnlimited:     false,
		FallbackEdgeVoiceID: "en-US-AnaNeural",
	},
	{
		VoiceID:             "onwK4e9ZLuTAKqWW03F9",
		Provider:            "elevenlabs",
		Name:                "Daniel (Pro)",
		Initials:            "DN",
		AccentAndTone:       "Deep Broadcast • News & Stats",
		IdealFor:            "Data counters & Market benchmarks",
		SampleDuration:      "0:05",
		IsFreeUnlimited:     false,
		FallbackEdgeVoiceID: "en-US-ChristopherNeural",
	},
}

func FindVoicePersona(voiceID string) (VoicePersona, bool) {
	for _, v := range VoiceCatalog {
		if v.VoiceID == voiceID {
			return v, true
		}
	}
	return VoicePersona{}, false
}

var sampleMP3Map = map[string]string{
	"en-US-ChristopherNeural": "solar_01.mp3",
	"en-US-AnaNeural":         "sc_03.mp3",
	"en-US-AriaNeural":        "sc_01.mp3",
	"en-IN-NeerjaNeural":      "sc_02.mp3",
	"JBFqnCBsd6RMkjVDRZzb":    "solar_02.mp3",
	"EXAVITQu4vr4xnSDxMaL":    "sc_04.mp3",
	"XrExE9yKIg1WjnnlVkGX":    "sc_03.mp3",
	"onwK4e9ZLuTAKqWW03F9":    "sc_05.mp3",
}

type BrainstormIdea struct {
	ID                     string `json:"id"`
	Badge                  string `json:"badge"`
	Title                  string `json:"title"`
	HookLine               string `json:"hookLine"`
	VisualConcept          string `json:"visualConcept"`
	RecommendedTemplate    string `json:"recommendedTemplate"`
	RecommendedDurationSec int    `json:"recommendedDurationSec"`
	RecommendedVoiceID     string `json:"recommendedVoiceId"`
}

func (s *Server) HandleGetVoices(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"elevenlabsConfigured": config.IsRealAPIKey(s.Cfg.ElevenLabsAPIKey),
		"voices":               VoiceCatalog,
	})
}

func (s *Server) HandleVoiceAudition(w http.ResponseWriter, r *http.Request) {
	voiceID := r.URL.Query().Get("voiceId")
	if voiceID == "" {
		voiceID = "en-US-ChristopherNeural"
	}

	sampleFile, ok := sampleMP3Map[voiceID]
	if !ok {
		if v, found := FindVoicePersona(voiceID); found {
			sampleFile = sampleMP3Map[v.FallbackEdgeVoiceID]
		}
	}
	if sampleFile == "" {
		sampleFile = "sc_01.mp3"
	}

	audioPath := filepath.Join(s.Cfg.EngineRoot, "public", "audio", sampleFile)
	f, err := os.Open(audioPath)
	if err != nil {
		writeError(w, http.StatusNotFound, "Voice audition sample not found.")
		return
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to stat audio sample.")
		return
	}

	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeContent(w, r, sampleFile, stat.ModTime(), f)
}

func isValidTemplate(t string) bool {
	switch t {
	case "diagram_flow", "kids_counting", "split_comparison", "stat_counter", "illustrated_motion", "character_explainer", "cartoon_story", "cartoon_3d", "cinematic_cartoon":
		return true
	}
	return false
}

func (s *Server) resolveAIKeys(userID string) (geminiKey, groqKey string) {
	geminiKey = s.Cfg.GeminiAPIKey
	groqKey = s.Cfg.GroqAPIKey
	if userID == "" {
		return
	}
	var enc sql.NullString
	if s.DB.QueryRow("SELECT byok_gemini_encrypted FROM user_account_vault WHERE user_id = ?", userID).Scan(&enc) == nil && enc.Valid && enc.String != "" {
		if dec, err := security.DecryptAESGCM(enc.String, s.Cfg.VaultEncryptionSecret); err == nil && config.IsRealAPIKey(dec) {
			trimmed := strings.TrimSpace(dec)
			if strings.HasPrefix(trimmed, "gsk_") {
				groqKey = trimmed
			} else {
				geminiKey = trimmed
			}
		}
	}
	return
}

func (s *Server) HandleBrainstorm(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	userID := ""
	if u != nil {
		userID = u.ID
	}
	var body struct {
		Topic           string `json:"topic"`
		PrimaryTemplate string `json:"primaryTemplate"`
		DurationSec     int    `json:"durationSec"`
		VariationSeed   int    `json:"variationSeed"`
		Language        string `json:"language"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid brainstorm prompt.")
		return
	}

	topic := strings.TrimSpace(body.Topic)
	if len([]rune(topic)) < 2 || len([]rune(topic)) > 800 {
		writeError(w, http.StatusBadRequest, "Please enter a topic, niche, or story prompt (at least 2 characters).")
		return
	}

	tpl := body.PrimaryTemplate
	if tpl == "" {
		tpl = "diagram_flow"
	} else if !isValidTemplate(tpl) {
		writeError(w, http.StatusBadRequest, "Invalid animation template.")
		return
	}

	dur := body.DurationSec
	if dur == 0 {
		dur = 40
	}
	if dur != 30 && dur != 40 && dur != 60 && dur != 90 {
		writeError(w, http.StatusBadRequest, "Duration must be 30, 40, 60, or 90 seconds.")
		return
	}

	ideas, provider := s.generateBrainstormIdeas(userID, topic, tpl, dur, body.VariationSeed, body.Language)
	writeJSON(w, http.StatusOK, map[string]any{
		"status":       "ok",
		"providerUsed": provider,
		"ideas":        ideas,
	})
}

func (s *Server) generateBrainstormIdeas(userID, topic, primaryTemplate string, durationSec, seed int, language string) ([]BrainstormIdea, string) {
	geminiKey, groqKey := s.resolveAIKeys(userID)
	isHindi := strings.EqualFold(language, "hi") || containsDevanagari(topic) || strings.Contains(strings.ToLower(topic), "hindi")

	// Tier 1: Live Gemini 3.5 Flash-Lite (supports both AIza... and AQ... Gemini keys across ALL templates!)
	if config.IsRealAPIKey(geminiKey) {
		if ideas, err := callGeminiBrainstorm(geminiKey, topic, primaryTemplate, durationSec, isHindi); err == nil && len(ideas) >= 3 {
			return ideas, "gemini-3.5-flash-lite"
		}
	}

	// Tier 2: NVIDIA NIM (`minimaxai/minimax-m3.1-flash`) if NVIDIA_API_KEY is configured
	if config.IsRealAPIKey(s.Cfg.NvidiaAPIKey) {
		if ideas, err := callNvidiaBrainstorm(s.Cfg.NvidiaAPIKey, topic, primaryTemplate, durationSec, isHindi); err == nil && len(ideas) >= 3 {
			return ideas, "nvidia-nim-minimax-m3.1-flash"
		}
	}

	// Tier 3: Groq Llama 3.3 70B if real API key is configured (env or BYOK vault)
	if config.IsRealAPIKey(groqKey) {
		if ideas, err := callGroqBrainstorm(groqKey, topic, primaryTemplate, durationSec); err == nil && len(ideas) >= 3 {
			return ideas, "groq-llama-3.3-70b"
		}
	}

	if primaryTemplate == "cartoon_3d" {
		isHindi := strings.EqualFold(language, "hi") || containsDevanagari(topic) || strings.Contains(strings.ToLower(topic), "hindi")
		if isHindi {
			return []BrainstormIdea{
				{
					ID:                     "idea_1",
					Badge:                  "REAL 3D CGI EPISODE",
					Title:                  "डोरा-बॉट का जादुई 4D गैजेट और आसमान की सैर! 🤖🚁✨",
					HookLine:               "अरे नोबी रोना बंद करो! आज मेरी जादुई पॉकेट से निकलेगा सबसे कमाल का 3D गैजेट और ताकेकॉप्टर!",
					VisualConcept:          "Real Three.js 3D WebGL CGI: 3D Bedroom -> Glowing 4D Gadget -> 3D Pink Portal Door -> 3D Sky Flight over Town -> 3D Park Friends!",
					RecommendedTemplate:    "cartoon_3d",
					RecommendedDurationSec: durationSec,
					RecommendedVoiceID:     "JBFqnCBsd6RMkjVDRZzb",
				},
				{
					ID:                     "idea_2",
					Badge:                  "3D PORTAL ADVENTURE",
					Title:                  "कहीं भी जाने वाला गुलाबी 3D दरवाज़ा! 🚪🌈🤖",
					HookLine:               "जब होमवर्क के डर से भागा नोबी, तब डोरा-बॉट ने खोला जादुई 3D गुलाबी दरवाज़ा!",
					VisualConcept:          "Full 3D WebGL perspective camera orbiting 3D Robot Cat, 3D Boy with glasses, swinging 3D Portal Door, and 3D playground pipes.",
					RecommendedTemplate:    "cartoon_3d",
					RecommendedDurationSec: durationSec,
					RecommendedVoiceID:     "hi-IN-MadhurNeural",
				},
			}, "animora-3d-cgi-director"
		}
		return []BrainstormIdea{
			{
				ID:                     "idea_1",
				Badge:                  "REAL 3D CGI EPISODE",
				Title:                  "Dora-Bot's Magical 3D Gadget & Sky Copter Adventure! 🤖🚁✨",
				HookLine:               "Don't cry over your test paper! Watch what comes out of my magical 4D pocket in full 3D!",
				VisualConcept:          "Real Three.js 3D WebGL CGI: 3D Bedroom -> 4D Pocket Gadget -> Swinging 3D Pink Portal Door -> 3D Cloud Flight -> Sunset Park Finale!",
				RecommendedTemplate:    "cartoon_3d",
				RecommendedDurationSec: durationSec,
				RecommendedVoiceID:     "JBFqnCBsd6RMkjVDRZzb",
			},
			{
				ID:                     "idea_2",
				Badge:                  "3D PORTAL ADVENTURE",
				Title:                  "Through the 3D Pink Portal Door! 🚪🌈🤖",
				HookLine:               "One turn of the golden doorknob opens a glowing 3D portal straight into the clouds!",
				VisualConcept:          "Real-time 3D WebGL lighting, soft shadows, orbiting 3D camera, and syllable-synced 3D characters.",
				RecommendedTemplate:    "cartoon_3d",
				RecommendedDurationSec: durationSec,
				RecommendedVoiceID:     "en-US-AnaNeural",
			},
		}, "animora-3d-cgi-director"
	}

	if primaryTemplate == "cartoon_story" {
		isHindi := strings.EqualFold(language, "hi") || containsDevanagari(topic) || strings.Contains(strings.ToLower(topic), "hindi")
		shortRunes := []rune(strings.TrimSpace(topic))
		if len(shortRunes) > 48 {
			shortRunes = shortRunes[:48]
		}
		shortTopic := string(shortRunes)
		if isHindi {
			return []BrainstormIdea{
				{
					ID:                     "idea_1",
					Badge:                  "VIRAL JUNGLE CARTOON",
					Title:                  "जंगल में महा-मुकाबला और वायरल वीडियो! 🦁📱😂",
					HookLine:               "अरे भाई लोग देखो! जंगल में दो शेर भिड़ गए और चुपके से कैमरे में रिकॉर्ड हो गया पूरा तमाशा!",
					VisualConcept:          "6-scene 2D animated cartoon: brawling lions in dust cloud, sneaky cat & donkey recording on 4K phone, and viral forest crowd!",
					RecommendedTemplate:    "cartoon_story",
					RecommendedDurationSec: durationSec,
					RecommendedVoiceID:     "JBFqnCBsd6RMkjVDRZzb",
				},
				{
					ID:                     "idea_2",
					Badge:                  "COMEDY STORY EPISODE",
					Title:                  "बिल्ली और गधे का जंगल-ग्राम धमाका! 🐱🫏🔥",
					HookLine:               "जब बिल्ली ने निकाला फोन और गधे ने लगाई हँसी, पूरे जंगल के जानवरों ने देखा नंबर-1 वायरल रील!",
					VisualConcept:          "Multi-animal 2D cartoon comedy with animated smartphone REC viewfinder, radio upload waves, and laughing forest animals.",
					RecommendedTemplate:    "cartoon_story",
					RecommendedDurationSec: durationSec,
					RecommendedVoiceID:     "hi-IN-MadhurNeural",
				},
				{
					ID:                     "idea_3",
					Badge:                  "MORAL & COMEDY",
					Title:                  fmt.Sprintf("कहानी: %s 🎬🐾", shortTopic),
					HookLine:               "गुस्से में लड़ाई करोगे तो पूरे जंगल में मज़ाक ही बनेगा—सुनो आज की सबसे मज़ेदार कार्टून कहानी!",
					VisualConcept:          "Full animated forest episode from opening clash to embarrassed viral reaction and sunset finale.",
					RecommendedTemplate:    "cartoon_story",
					RecommendedDurationSec: durationSec,
					RecommendedVoiceID:     "JBFqnCBsd6RMkjVDRZzb",
				},
			}, "animora-cartoon-director"
		}
		return []BrainstormIdea{
			{
				ID:                     "idea_1",
				Badge:                  "VIRAL CARTOON EPISODE",
				Title:                  "Caught on Jungle-Cam: The Viral Forest Showdown! 🦁📱😂",
				HookLine:               "Two fierce rivals thought nobody was watching their big jungle fight—until a sneaky cat and laughing donkey hit record!",
				VisualConcept:          "6-scene 2D multi-animal cartoon: brawling rivals in dust cloud, 4K phone REC overlay, viral upload waves, and laughing forest crowd.",
				RecommendedTemplate:    "cartoon_story",
				RecommendedDurationSec: durationSec,
				RecommendedVoiceID:     "JBFqnCBsd6RMkjVDRZzb",
			},
			{
				ID:                     "idea_2",
				Badge:                  "COMEDY REEL",
				Title:                  fmt.Sprintf("Animated Story: %s 🎬🐾", shortTopic),
				HookLine:               "Within ten minutes, every monkey, elephant, and fox in the entire forest was laughing at their screens!",
				VisualConcept:          "Dynamic multi-character 2D cartoon theater with expressive animal rigs and viral reaction stream.",
				RecommendedTemplate:    "cartoon_story",
				RecommendedDurationSec: durationSec,
				RecommendedVoiceID:     "en-US-AriaNeural",
			},
		}, "animora-cartoon-director"
	}

	// Tier 3: Deterministic Topic-Aware Go Brainstorm Synthesis
	rawTrimmed := strings.TrimSpace(topic)
	lowerTrim := strings.ToLower(rawTrimmed)
	for _, pref := range []string{"how do ", "how does ", "how ", "why do ", "why does ", "why ", "what is ", "what are "} {
		if strings.HasPrefix(lowerTrim, pref) {
			rawTrimmed = strings.TrimSpace(rawTrimmed[len(pref):])
			break
		}
	}
	cleanTopic := strings.Title(rawTrimmed)
	if len(cleanTopic) > 64 {
		cleanTopic = cleanTopic[:64]
	}

	variantTag := ""
	if seed > 0 {
		variantTag = fmt.Sprintf(" (Angle #%d)", (seed%9)+2)
	}

	return []BrainstormIdea{
		{
			ID:                     "idea_1",
			Badge:                  "STEP-BY-STEP MECHANISM",
			Title:                  fmt.Sprintf("How %s Works Under the Hood%s", cleanTopic, variantTag),
			HookLine:               fmt.Sprintf("Most people use %s every single day—without knowing the hidden 3-stage mechanism powering it.", topic),
			VisualConcept:          "3-node animated vector flowchart tracing input signal, active conversion, and real-world output.",
			RecommendedTemplate:    primaryTemplate,
			RecommendedDurationSec: durationSec,
			RecommendedVoiceID:     "en-US-ChristopherNeural",
		},
		{
			ID:                     "idea_2",
			Badge:                  "MYTH VS. VERIFIED FACT",
			Title:                  fmt.Sprintf("3 Myths vs. Facts About %s", cleanTopic),
			HookLine:               fmt.Sprintf("90%% of beginners believe this popular myth about %s—here is what measured data actually proves.", topic),
			VisualConcept:          "High-contrast split comparison cards flipping red misconceptions into emerald verified facts.",
			RecommendedTemplate:    "split_comparison",
			RecommendedDurationSec: durationSec,
			RecommendedVoiceID:     "en-US-AriaNeural",
		},
		{
			ID:                     "idea_3",
			Badge:                  "DATA & BENCHMARK",
			Title:                  fmt.Sprintf("%s by the Numbers in %ds", cleanTopic, durationSec),
			HookLine:               fmt.Sprintf("One surprising number explains why %s is transforming the entire field faster than expected.", topic),
			VisualConcept:          "Animated stat counters and 3-bar benchmark chart highlighting efficiency breakthroughs.",
			RecommendedTemplate:    "stat_counter",
			RecommendedDurationSec: durationSec,
			RecommendedVoiceID:     "en-IN-NeerjaNeural",
		},
		{
			ID:                     "idea_4",
			Badge:                  "VISUAL STORYBOOK",
			Title:                  fmt.Sprintf("Explain %s Like I'm 10!", cleanTopic),
			HookLine:               fmt.Sprintf("Imagine %s as a tiny super-fast factory—let's zoom inside and watch every step come alive!", topic),
			VisualConcept:          "Playful counting badges and illustrated motion zoom cards synced word-for-word.",
			RecommendedTemplate:    "kids_counting",
			RecommendedDurationSec: int(math.Max(30, float64(durationSec))),
			RecommendedVoiceID:     "en-US-AnaNeural",
		},
		{
			ID:                     "idea_5",
			Badge:                  "DEEP-DIVE CINEMA",
			Title:                  fmt.Sprintf("The Future Impact of %s", cleanTopic),
			HookLine:               fmt.Sprintf("Within the next 5 years, %s will reshape how every creator and engineer builds—here's why.", topic),
			VisualConcept:          "Cinematic dark-tech motion frames with smooth Ken Burns camera zoom and callout badges.",
			RecommendedTemplate:    "illustrated_motion",
			RecommendedDurationSec: durationSec,
			RecommendedVoiceID:     "en-US-ChristopherNeural",
		},
	}, "animora-go-deterministic"
}

func callGeminiBrainstorm(apiKey, topic, tpl string, durationSec int, isHindi bool) ([]BrainstormIdea, error) {
	langRule := "Write title and hookLine in punchy English, and write visualConcept as a clear scene-by-scene visual picture plan (Scene 1 -> Scene 2 -> Scene 3 -> Scene 4) so the creator clearly pictures every scene."
	defaultVoice := "JBFqnCBsd6RMkjVDRZzb"
	if isHindi {
		langRule = "Write title and hookLine in natural, expressive Hindi (Devanagari script), and write visualConcept as a clear scene-by-scene visual picture plan (Scene 1 -> Scene 2 -> Scene 3 -> Scene 4)."
		defaultVoice = "hi-IN-MadhurNeural"
	}

	prompt := fmt.Sprintf(`Generate exactly 5 distinct, vivid video story/explainer concepts as a JSON array for user prompt: %q.
%s
Each JSON object in the array MUST have exact keys:
- "id": "idea_1" .. "idea_5"
- "badge": short uppercase style tag (e.g. "DRAMATIC STORY ARC", "COMEDY TWIST", "STEP-BY-STEP VISUAL", "3D ADVENTURE")
- "title": catchy specific title directly about %q
- "hookLine": gripping 1-sentence opening spoken hook
- "visualConcept": clear Scene 1 -> Scene 2 -> Scene 3 -> Scene 4 visual picture description
- "recommendedTemplate": one of "cartoon_3d", "cartoon_story", "character_explainer", "diagram_flow", "kids_counting", "split_comparison", "stat_counter", "illustrated_motion" (use %q for idea_1 and idea_2)
- "recommendedDurationSec": %d
- "recommendedVoiceId": %q
Return valid JSON array only.`, topic, langRule, topic, tpl, durationSec, defaultVoice)

	reqBody, _ := json.Marshal(map[string]any{
		"contents": []map[string]any{
			{"parts": []map[string]string{{"text": prompt}}},
		},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
		},
	})

	client := &http.Client{Timeout: 12 * time.Second}
	for _, modelName := range []string{"gemini-3.5-flash-lite", "gemini-3.1-flash-lite", "gemini-flash-latest"} {
		u := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", modelName, apiKey)
		resp, err := client.Post(u, "application/json", bytes.NewReader(reqBody))
		if err != nil {
			continue
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 300 {
			continue
		}
		var parsed struct {
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}
		if json.Unmarshal(raw, &parsed) != nil || len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
			continue
		}
		txt := strings.TrimSpace(parsed.Candidates[0].Content.Parts[0].Text)
		var ideas []BrainstormIdea
		if json.Unmarshal([]byte(txt), &ideas) == nil && len(ideas) > 0 {
			for i := range ideas {
				if !isValidTemplate(ideas[i].RecommendedTemplate) {
					ideas[i].RecommendedTemplate = tpl
				}
				if ideas[i].RecommendedDurationSec == 0 {
					ideas[i].RecommendedDurationSec = durationSec
				}
			}
			return ideas, nil
		}
		var wrapper struct {
			Ideas []BrainstormIdea `json:"ideas"`
		}
		if json.Unmarshal([]byte(txt), &wrapper) == nil && len(wrapper.Ideas) > 0 {
			for i := range wrapper.Ideas {
				if !isValidTemplate(wrapper.Ideas[i].RecommendedTemplate) {
					wrapper.Ideas[i].RecommendedTemplate = tpl
				}
				if wrapper.Ideas[i].RecommendedDurationSec == 0 {
					wrapper.Ideas[i].RecommendedDurationSec = durationSec
				}
			}
			return wrapper.Ideas, nil
		}
	}
	return nil, fmt.Errorf("gemini brainstorm unavailable")
}

func callGroqBrainstorm(apiKey, topic, tpl string, durationSec int) ([]BrainstormIdea, error) {
	prompt := fmt.Sprintf(`Return JSON object {"ideas":[...]} with 5 educational video concepts for topic %q. Fields: id, badge, title, hookLine, visualConcept, recommendedTemplate (%s), recommendedDurationSec (%d), recommendedVoiceId ("en-US-ChristopherNeural").`, topic, tpl, durationSec)
	reqBody, _ := json.Marshal(map[string]any{
		"model": "llama-3.3-70b-versatile",
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"response_format": map[string]string{"type": "json_object"},
	})
	req, _ := http.NewRequest("POST", "https://api.groq.com/openai/v1/chat/completions", bytes.NewReader(reqBody))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("groq status %d", resp.StatusCode)
	}
	raw, _ := io.ReadAll(resp.Body)
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("empty groq choices")
	}
	var wrapper struct {
		Ideas []BrainstormIdea `json:"ideas"`
	}
	if err := json.Unmarshal([]byte(parsed.Choices[0].Message.Content), &wrapper); err != nil {
		return nil, err
	}
	return wrapper.Ideas, nil
}

type llmSceneDraft struct {
	SceneType        string         `json:"scene_type"`
	OnScreenHeadline string         `json:"on_screen_headline"`
	NarrationText    string         `json:"narration_text"`
	AnimationProps   map[string]any `json:"animation_props"`
}

func containsDevanagari(s string) bool {
	for _, r := range s {
		if r >= 0x0900 && r <= 0x097F {
			return true
		}
	}
	return false
}

func (s *Server) tryLLMStoryboard(userID, title, topicPrompt, hookLine, primaryTemplate, language string, targetCount int, voiceSpeed float64) ([]SceneData, string) {
	geminiKey, groqKey := s.resolveAIKeys(userID)
	isHindi := strings.EqualFold(language, "hi") || containsDevanagari(topicPrompt) || containsDevanagari(title) || strings.Contains(strings.ToLower(topicPrompt), "hindi")
	langInstruction := "Write on_screen_headline and narration_text in vivid, natural English."
	if isHindi {
		langInstruction = "Write on_screen_headline and narration_text in natural, expressive Hindi (Devanagari script)."
	}

	templateGuide := ""
	switch primaryTemplate {
	case "cartoon_story":
		templateGuide = `For "cartoon_story", set "animation_props" with:
- "environment": one of "jungle_clearing", "jungle_bushes", "treetop_signal", "forest_crowd", "sunset_stage"
- "scene_fx": one of "brawl_dust", "phone_rec_overlay", "viral_upload_waves", "viral_hearts_stream", "shock_sweat"
- "comic_callout": short punchy action caption with emoji
- "actors": array of 2 to 4 objects {"species": "lion"|"lion_rival"|"cat"|"donkey"|"monkey"|"elephant"|"fox", "action": "fight_left"|"fight_right"|"record_phone"|"laugh_point"|"upload_viral"|"watch_phone"|"embarrassed"|"celebrate"|"talk", "position": "left"|"center_left"|"center"|"center_right"|"right"|"foreground_left"|"foreground_right", "flip_x": true|false}`
	case "cartoon_3d":
		templateGuide = `For "cartoon_3d", set "animation_props" with:
- "world_preset": one of "bedroom_3d", "pocket_magic_3d", "park_portal_3d", "sky_flight_3d", "park_friends_3d", "sunset_town_3d"
- "camera_rig": one of "orbit_smooth", "dolly_in", "hero_low_angle", "sky_tracking"
- "gadget_prop": one of "none", "time_gadget", "anywhere_door", "bamboo_copter"
- "callout_3d": short 3D scene caption with emoji
- "actors": array of 2 to 4 objects {"role": "robot_cat"|"kid_boy"|"girl_friend"|"bully_kid"|"lion_3d"|"cat_3d"|"donkey_3d", "action": "talk_wave"|"panic_jump"|"pull_gadget"|"fly_copter"|"walk_happy"|"celebrate_3d"|"fight_3d"|"record_3d", "slot": "left"|"center_left"|"center"|"center_right"|"right"}`
	case "character_explainer":
		templateGuide = `For "character_explainer", set "animation_props" with "prop_type" ("chai"|"coin"|"dumbbell"|"crown"), "board_title", "speech_bubble", and "steps": 3 items {"badge","title","detail","icon","accent_hex"}.`
	}

	prompt := fmt.Sprintf(`Create a %d-scene animated video storyboard as JSON {"scenes":[...]} for Title: %q, Story/Topic Prompt: %q, Opening Hook: %q.
%s
Each scene object MUST include:
- "scene_type": %q (keep consistent or mix "diagram_flow", "split_comparison", "stat_counter", "character_explainer" if educational)
- "on_screen_headline": concise punchy scene title (3 to 7 words, max 60 chars)
- "narration_text": expressive spoken voiceover for this scene (16 to 26 words)
- "animation_props": object matching the scene_type. %s
Return valid JSON only.`, targetCount, title, topicPrompt, hookLine, langInstruction, primaryTemplate, templateGuide)

	var drafts []llmSceneDraft
	provider := ""

	if config.IsRealAPIKey(geminiKey) {
		if d, err := callGeminiStoryboard(geminiKey, prompt); err == nil && len(d) >= 3 {
			drafts = d
			provider = "gemini-3.5-flash-lite"
		}
	}

	if len(drafts) == 0 && config.IsRealAPIKey(s.Cfg.NvidiaAPIKey) {
		if d, err := callNvidiaStoryboard(s.Cfg.NvidiaAPIKey, prompt); err == nil && len(d) >= 3 {
			drafts = d
			provider = "nvidia-nim-minimax-m3.1-flash"
		}
	}

	if len(drafts) == 0 && config.IsRealAPIKey(groqKey) {
		if d, err := callGroqStoryboard(groqKey, prompt); err == nil && len(d) >= 3 {
			drafts = d
			provider = "groq-llama-3.3-70b"
		}
	}

	if len(drafts) == 0 {
		return nil, ""
	}

	out := make([]SceneData, 0, len(drafts))
	for i, dr := range drafts {
		if i >= 20 {
			break
		}
		tpl := dr.SceneType
		if !isValidTemplate(tpl) {
			tpl = primaryTemplate
		}
		head := strings.TrimSpace(dr.OnScreenHeadline)
		if head == "" {
			head = fmt.Sprintf("Step %d: Key Insight", i+1)
		}
		narr := strings.TrimSpace(dr.NarrationText)
		if len(narr) < 4 {
			continue
		}
		wc := len(strings.Fields(narr))
		durMs := int(math.Min(15000, math.Max(3500, math.Round((float64(wc)*414.0)/voiceSpeed+600.0))))
		scID := fmt.Sprintf("sc_%02d", len(out)+1)
		out = append(out, SceneData{
			SceneID:          scID,
			OrderIndex:       len(out) + 1,
			SceneType:        tpl,
			OnScreenHeadline: head,
			NarrationText:    narr,
			VisualPrompt:     fmt.Sprintf("%s — %s", title, head),
			AnimationProps:   SanitizeAnimationProps(tpl, dr.AnimationProps, head, title, i),
			WordTimestamps:   GenerateEstimatedWordTimestamps(narr, durMs),
			DurationMs:       durMs,
		})
	}
	if len(out) < 3 {
		return nil, ""
	}
	return out, provider
}

func callGeminiStoryboard(apiKey, prompt string) ([]llmSceneDraft, error) {
	reqBody, _ := json.Marshal(map[string]any{
		"contents": []map[string]any{
			{"parts": []map[string]string{{"text": prompt}}},
		},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
		},
	})
	client := &http.Client{Timeout: 16 * time.Second}
	for _, modelName := range []string{"gemini-3.5-flash-lite", "gemini-3.1-flash-lite", "gemini-flash-latest"} {
		u := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", modelName, apiKey)
		resp, err := client.Post(u, "application/json", bytes.NewReader(reqBody))
		if err != nil {
			continue
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 300 {
			continue
		}
		var parsed struct {
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}
		if json.Unmarshal(raw, &parsed) != nil || len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
			continue
		}
		txt := parsed.Candidates[0].Content.Parts[0].Text
		var wrapper struct {
			Scenes []llmSceneDraft `json:"scenes"`
		}
		if json.Unmarshal([]byte(txt), &wrapper) == nil && len(wrapper.Scenes) > 0 {
			return wrapper.Scenes, nil
		}
		var arr []llmSceneDraft
		if json.Unmarshal([]byte(txt), &arr) == nil && len(arr) > 0 {
			return arr, nil
		}
	}
	return nil, fmt.Errorf("gemini storyboard unavailable")
}

func stripJSONFences(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "```") {
		if idx := strings.Index(s, "\n"); idx != -1 {
			s = s[idx+1:]
		}
		if end := strings.LastIndex(s, "```"); end != -1 {
			s = s[:end]
		}
	}
	return strings.TrimSpace(s)
}

func callNvidiaBrainstorm(apiKey, topic, tpl string, durationSec int, isHindi bool) ([]BrainstormIdea, error) {
	langRule := "Write title and hookLine in punchy English, and visualConcept as a clear Scene 1 -> Scene 2 -> Scene 3 -> Scene 4 visual plan."
	defaultVoice := "JBFqnCBsd6RMkjVDRZzb"
	if isHindi {
		langRule = "Write title and hookLine in natural Hindi (Devanagari script), and visualConcept as a clear Scene 1 -> Scene 2 -> Scene 3 -> Scene 4 visual plan."
		defaultVoice = "hi-IN-MadhurNeural"
	}
	prompt := fmt.Sprintf(`Return a raw JSON object {"ideas":[...]} with exactly 5 distinct video story concepts for: %q.
%s
Each item must have keys: id ("idea_1".."idea_5"), badge, title, hookLine, visualConcept, recommendedTemplate (%q), recommendedDurationSec (%d), recommendedVoiceId (%q).
Return valid JSON only with no markdown fences.`, topic, langRule, tpl, durationSec, defaultVoice)

	reqBody, _ := json.Marshal(map[string]any{
		"model": "minimaxai/minimax-m3.1-flash",
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"temperature": 0.4,
		"max_tokens":  1600,
	})
	req, _ := http.NewRequest("POST", "https://integrate.api.nvidia.com/v1/chat/completions", bytes.NewReader(reqBody))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 16 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("nvidia status %d", resp.StatusCode)
	}
	raw, _ := io.ReadAll(resp.Body)
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("empty nvidia brainstorm")
	}
	txt := stripJSONFences(parsed.Choices[0].Message.Content)
	var wrapper struct {
		Ideas []BrainstormIdea `json:"ideas"`
	}
	if json.Unmarshal([]byte(txt), &wrapper) == nil && len(wrapper.Ideas) > 0 {
		for i := range wrapper.Ideas {
			if !isValidTemplate(wrapper.Ideas[i].RecommendedTemplate) {
				wrapper.Ideas[i].RecommendedTemplate = tpl
			}
			if wrapper.Ideas[i].RecommendedDurationSec == 0 {
				wrapper.Ideas[i].RecommendedDurationSec = durationSec
			}
		}
		return wrapper.Ideas, nil
	}
	var arr []BrainstormIdea
	if err := json.Unmarshal([]byte(txt), &arr); err != nil {
		return nil, err
	}
	return arr, nil
}

func callNvidiaStoryboard(apiKey, prompt string) ([]llmSceneDraft, error) {
	reqBody, _ := json.Marshal(map[string]any{
		"model": "minimaxai/minimax-m3.1-flash",
		"messages": []map[string]string{
			{"role": "user", "content": prompt + "\nReturn valid JSON only with no markdown fences."},
		},
		"temperature": 0.35,
		"max_tokens":  2400,
	})
	req, _ := http.NewRequest("POST", "https://integrate.api.nvidia.com/v1/chat/completions", bytes.NewReader(reqBody))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("nvidia storyboard status %d", resp.StatusCode)
	}
	raw, _ := io.ReadAll(resp.Body)
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if json.Unmarshal(raw, &parsed) != nil || len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("empty nvidia storyboard")
	}
	txt := stripJSONFences(parsed.Choices[0].Message.Content)
	var wrapper struct {
		Scenes []llmSceneDraft `json:"scenes"`
	}
	if json.Unmarshal([]byte(txt), &wrapper) == nil && len(wrapper.Scenes) > 0 {
		return wrapper.Scenes, nil
	}
	var arr []llmSceneDraft
	if err := json.Unmarshal([]byte(txt), &arr); err != nil {
		return nil, err
	}
	return arr, nil
}

func callGroqStoryboard(apiKey, prompt string) ([]llmSceneDraft, error) {
	reqBody, _ := json.Marshal(map[string]any{
		"model": "llama-3.3-70b-versatile",
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"response_format": map[string]string{"type": "json_object"},
	})
	req, _ := http.NewRequest("POST", "https://api.groq.com/openai/v1/chat/completions", bytes.NewReader(reqBody))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("groq status %d", resp.StatusCode)
	}
	raw, _ := io.ReadAll(resp.Body)
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if json.Unmarshal(raw, &parsed) != nil || len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("empty groq storyboard")
	}
	var wrapper struct {
		Scenes []llmSceneDraft `json:"scenes"`
	}
	if err := json.Unmarshal([]byte(parsed.Choices[0].Message.Content), &wrapper); err != nil {
		return nil, err
	}
	return wrapper.Scenes, nil
}
