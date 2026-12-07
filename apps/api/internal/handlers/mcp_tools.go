package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/rakeshai-dev/ai-video/apps/api/internal/config"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/middleware"
)

func mcpToolCatalog() []mcpToolDefinition {
	return []mcpToolDefinition{
		// Stage A — Workspace & Discovery (4 Read-Only Tools)
		{
			Name:        "get_workspace_status",
			Description: "Get safe workspace context: plan tier, remaining video credits, connected YouTube channel status, connected Instagram account status (live vs sandbox), and Cloudinary readiness. Never returns secrets or OAuth tokens.",
			InputSchema: map[string]any{
				"type":                 "object",
				"properties":           map[string]any{},
				"additionalProperties": false,
			},
			Annotations: mcpToolAnnotations{
				Title:           "Get Workspace Status",
				ReadOnlyHint:    true,
				DestructiveHint: false,
				IdempotentHint:  true,
				OpenWorldHint:   false,
			},
		},
		{
			Name:        "list_voices",
			Description: "List available Hindi and English voiceover personas (ElevenLabs and free Microsoft Edge Neural TTS) to pick a valid voiceId and voiceEngine.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"language": map[string]any{
						"type":        "string",
						"enum":        []string{"all", "en", "hi"},
						"description": "Filter voices by language: 'en', 'hi', or 'all' (default 'all').",
					},
				},
				"additionalProperties": false,
			},
			Annotations: mcpToolAnnotations{
				Title:           "List Available Voices",
				ReadOnlyHint:    true,
				DestructiveHint: false,
				IdempotentHint:  true,
				OpenWorldHint:   false,
			},
		},
		{
			Name:        "list_projects",
			Description: "List video projects in the authenticated user's isolated workspace with status, template, duration, and whether a rendered 1080p MP4 is ready.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"limit": map[string]any{
						"type":        "integer",
						"minimum":     1,
						"maximum":     50,
						"description": "Max projects to return (1-50, default 20).",
					},
					"status": map[string]any{
						"type":        "string",
						"enum":        []string{"all", "draft", "rendering", "rendered", "scheduled", "published"},
						"description": "Optional status filter (default 'all').",
					},
				},
				"additionalProperties": false,
			},
			Annotations: mcpToolAnnotations{
				Title:           "List Video Projects",
				ReadOnlyHint:    true,
				DestructiveHint: false,
				IdempotentHint:  true,
				OpenWorldHint:   false,
			},
		},
		{
			Name:        "get_project",
			Description: "Get complete details of a single video project including all timed scenes (sceneId, headline, narration, visualPrompt, durationMs) and latest render status.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"projectId": map[string]any{
						"type":        "string",
						"description": "Project ID (e.g., proj_...).",
					},
				},
				"required":             []string{"projectId"},
				"additionalProperties": false,
			},
			Annotations: mcpToolAnnotations{
				Title:           "Get Video Project Details",
				ReadOnlyHint:    true,
				DestructiveHint: false,
				IdempotentHint:  true,
				OpenWorldHint:   false,
			},
		},

		// Stage B — Ideation & Storyboard Authoring (4 Safe Write Tools)
		{
			Name:        "brainstorm_video_ideas",
			Description: "Generate 5 high-retention short-form video concepts with hooks and scene outlines for a topic in English or Hindi.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"topic": map[string]any{
						"type":        "string",
						"minLength":   2,
						"maxLength":   800,
						"description": "Topic, educational concept, or story prompt.",
					},
					"primaryTemplate": map[string]any{
						"type": "string",
						"enum": []string{"diagram_flow", "kids_counting", "split_comparison", "stat_counter", "illustrated_motion", "character_explainer", "cartoon_story", "cartoon_3d", "cinematic_cartoon"},
					},
					"durationSec": map[string]any{
						"type": "integer",
						"enum": []int{30, 40, 60, 90},
					},
					"language": map[string]any{
						"type": "string",
						"enum": []string{"en", "hi"},
					},
				},
				"required":             []string{"topic"},
				"additionalProperties": false,
			},
			Annotations: mcpToolAnnotations{
				Title:           "Brainstorm Video Ideas",
				ReadOnlyHint:    true,
				DestructiveHint: false,
				IdempotentHint:  false,
				OpenWorldHint:   true,
			},
		},
		{
			Name:        "create_video_project",
			Description: "Create a new multi-scene animated video project with generated narration script, visual prompts, and timed scenes.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"title": map[string]any{
						"type":        "string",
						"minLength":   3,
						"maxLength":   160,
						"description": "Project title.",
					},
					"topicPrompt": map[string]any{
						"type":        "string",
						"minLength":   3,
						"maxLength":   1200,
						"description": "Detailed story or explainer prompt used to generate scenes.",
					},
					"primaryTemplate": map[string]any{
						"type": "string",
						"enum": []string{"diagram_flow", "kids_counting", "split_comparison", "stat_counter", "illustrated_motion", "character_explainer", "cartoon_story", "cartoon_3d", "cinematic_cartoon"},
					},
					"aspectRatio": map[string]any{
						"type": "string",
						"enum": []string{"9:16", "16:9"},
					},
					"durationSec": map[string]any{
						"type": "integer",
						"enum": []int{30, 40, 60, 90},
					},
					"language": map[string]any{
						"type": "string",
						"enum": []string{"en", "hi"},
					},
					"voiceEngine": map[string]any{
						"type": "string",
						"enum": []string{"edge_tts", "elevenlabs"},
					},
					"voiceId": map[string]any{
						"type":        "string",
						"description": "Voice ID from list_voices (e.g., en-US-ChristopherNeural or hi-IN-MadhurNeural).",
					},
					"subtitleStyle": map[string]any{
						"type": "string",
						"enum": []string{"karaoke_highlight", "hormozi_pop", "kids_read_along", "clean_minimal"},
					},
				},
				"required":             []string{"title", "topicPrompt"},
				"additionalProperties": false,
			},
			Annotations: mcpToolAnnotations{
				Title:           "Create Video Project",
				ReadOnlyHint:    false,
				DestructiveHint: false,
				IdempotentHint:  false,
				OpenWorldHint:   true,
			},
		},
		{
			Name:        "update_scene",
			Description: "Edit a single scene's headline, narration script, visual prompt, or duration inside a project. Non-destructive (cannot delete scenes).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"projectId": map[string]any{
						"type": "string",
					},
					"sceneId": map[string]any{
						"type": "string",
					},
					"onScreenHeadline": map[string]any{
						"type": "string",
					},
					"narrationText": map[string]any{
						"type": "string",
					},
					"visualPrompt": map[string]any{
						"type": "string",
					},
					"durationMs": map[string]any{
						"type":    "integer",
						"minimum": 2500,
						"maximum": 25000,
					},
				},
				"required":             []string{"projectId", "sceneId"},
				"additionalProperties": false,
			},
			Annotations: mcpToolAnnotations{
				Title:           "Update Storyboard Scene",
				ReadOnlyHint:    false,
				DestructiveHint: false,
				IdempotentHint:  true,
				OpenWorldHint:   false,
			},
		},
		{
			Name:        "add_scene",
			Description: "Append a new timed scene to an existing video project (up to 20 scenes max).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"projectId": map[string]any{
						"type": "string",
					},
					"sceneType": map[string]any{
						"type": "string",
						"enum": []string{"diagram_flow", "kids_counting", "split_comparison", "stat_counter", "illustrated_motion", "character_explainer", "cartoon_story", "cartoon_3d", "cinematic_cartoon"},
					},
					"onScreenHeadline": map[string]any{
						"type": "string",
					},
					"narrationText": map[string]any{
						"type": "string",
					},
				},
				"required":             []string{"projectId", "onScreenHeadline", "narrationText"},
				"additionalProperties": false,
			},
			Annotations: mcpToolAnnotations{
				Title:           "Add Storyboard Scene",
				ReadOnlyHint:    false,
				DestructiveHint: false,
				IdempotentHint:  false,
				OpenWorldHint:   false,
			},
		},

		// Stage C — 1080p MP4 Rendering (2 Credit-Guarded Tools)
		{
			Name:        "render_video",
			Description: "Start a 1080p H.264 MP4 render for a project. Automatically checks video credits and blocks duplicate concurrent renders on the same project.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"projectId": map[string]any{
						"type": "string",
					},
					"aspectRatio": map[string]any{
						"type": "string",
						"enum": []string{"9:16", "16:9"},
					},
					"fps": map[string]any{
						"type": "integer",
						"enum": []int{30, 60},
					},
				},
				"required":             []string{"projectId"},
				"additionalProperties": false,
			},
			Annotations: mcpToolAnnotations{
				Title:           "Render 1080p MP4 Video",
				ReadOnlyHint:    false,
				DestructiveHint: false,
				IdempotentHint:  false,
				OpenWorldHint:   false,
			},
		},
		{
			Name:        "get_render_status",
			Description: "Poll real-time 1080p MP4 render progress (0-100%), current stage, file size, duration, and output MP4 URL.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"projectId": map[string]any{
						"type": "string",
					},
				},
				"required":             []string{"projectId"},
				"additionalProperties": false,
			},
			Annotations: mcpToolAnnotations{
				Title:           "Get Render Status",
				ReadOnlyHint:    true,
				DestructiveHint: false,
				IdempotentHint:  true,
				OpenWorldHint:   false,
			},
		},

		// Stage D — Captions, YouTube Shorts & Instagram Reels (3 Guarded Publish Tools)
		{
			Name:        "generate_social_caption",
			Description: "Generate a ready-to-publish social caption, hook, CTA, and hashtags for a video project.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"projectId": map[string]any{
						"type": "string",
					},
					"tone": map[string]any{
						"type": "string",
						"enum": []string{"educational", "kids_parent_friendly", "viral_hook", "professional_brand"},
					},
					"includeCta": map[string]any{
						"type": "boolean",
					},
				},
				"required":             []string{"projectId"},
				"additionalProperties": false,
			},
			Annotations: mcpToolAnnotations{
				Title:           "Generate Social Caption",
				ReadOnlyHint:    true,
				DestructiveHint: false,
				IdempotentHint:  true,
				OpenWorldHint:   false,
			},
		},
		{
			Name:        "publish_youtube_short",
			Description: "Upload a rendered 1080p MP4 to the user's connected YouTube channel via Google Resumable Upload. Safety: defaults to 'unlisted'. Setting privacyStatus='public' requires confirm_public_publish=true.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"projectId": map[string]any{
						"type": "string",
					},
					"title": map[string]any{
						"type":      "string",
						"maxLength": 100,
					},
					"description": map[string]any{
						"type":      "string",
						"maxLength": 4500,
					},
					"tags": map[string]any{
						"type":  "array",
						"items": map[string]any{"type": "string"},
					},
					"privacyStatus": map[string]any{
						"type":        "string",
						"enum":        []string{"unlisted", "private", "public"},
						"description": "Defaults to 'unlisted' for safety. Pass 'public' with confirm_public_publish=true to go live immediately.",
					},
					"confirm_public_publish": map[string]any{
						"type":        "boolean",
						"description": "Must be true when privacyStatus is 'public'.",
					},
				},
				"required":             []string{"projectId"},
				"additionalProperties": false,
			},
			Annotations: mcpToolAnnotations{
				Title:           "Publish YouTube Short",
				ReadOnlyHint:    false,
				DestructiveHint: false,
				IdempotentHint:  false,
				OpenWorldHint:   true,
			},
		},
		{
			Name:        "publish_or_schedule_instagram_reel",
			Description: "Schedule or publish a rendered 1080p MP4 as an Instagram Reel (staging via Cloudinary + Meta Graph API v21.0). Safety: defaults to mode='schedule'. Publishing immediately (mode='now') to a live Instagram account requires confirm_live_publish=true.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"projectId": map[string]any{
						"type": "string",
					},
					"caption": map[string]any{
						"type":      "string",
						"minLength": 3,
						"maxLength": 2200,
					},
					"hashtags": map[string]any{
						"type":  "array",
						"items": map[string]any{"type": "string"},
					},
					"mode": map[string]any{
						"type":        "string",
						"enum":        []string{"schedule", "now"},
						"description": "Defaults to 'schedule'. Use 'now' with confirm_live_publish=true for immediate live posting.",
					},
					"scheduledFor": map[string]any{
						"type":        "string",
						"description": "Future ISO-8601 timestamp (required when mode='schedule').",
					},
					"timezone": map[string]any{
						"type": "string",
					},
					"confirm_live_publish": map[string]any{
						"type":        "boolean",
						"description": "Must be true when mode='now' on a live (non-sandbox) Instagram account.",
					},
				},
				"required":             []string{"projectId", "caption"},
				"additionalProperties": false,
			},
			Annotations: mcpToolAnnotations{
				Title:           "Publish or Schedule Instagram Reel",
				ReadOnlyHint:    false,
				DestructiveHint: false,
				IdempotentHint:  false,
				OpenWorldHint:   true,
			},
		},
	}
}

func argString(args map[string]any, key string) string {
	v, ok := args[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(fmt.Sprintf("%v", v))
}

func argInt(args map[string]any, key string, fallback int) int {
	v, ok := args[key]
	if !ok || v == nil {
		return fallback
	}
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	default:
		return fallback
	}
}

func argBool(args map[string]any, key string, fallback bool) bool {
	v, ok := args[key]
	if !ok || v == nil {
		return fallback
	}
	if b, ok := v.(bool); ok {
		return b
	}
	return fallback
}

func argStringSlice(args map[string]any, key string) []string {
	v, ok := args[key]
	if !ok || v == nil {
		return nil
	}
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, strings.TrimSpace(s))
		}
	}
	return out
}

func (s *Server) dispatchMCPTool(r *http.Request, name string, args map[string]any) mcpToolCallResult {
	u := middleware.UserFromContext(r.Context())
	if u == nil {
		return mcpErrorResult("Unauthenticated MCP request.")
	}

	switch name {
	case "get_workspace_status":
		igAcc := s.getMemberInstagramAccount(u.ID)
		ytAcc := s.getMemberYouTubeAccount(u.ID)
		igSummary := map[string]any{"connected": false}
		if igAcc != nil {
			igSummary = map[string]any{
				"connected":   true,
				"handle":      igAcc["handle"],
				"accountType": igAcc["accountType"],
				"sandboxMode": igAcc["sandboxMode"],
				"isExpired":   igAcc["isExpired"],
			}
		}
		ytSummary := map[string]any{"connected": false}
		if ytAcc != nil {
			ytSummary = map[string]any{
				"connected":       true,
				"channelTitle":    ytAcc["channelTitle"],
				"customUrl":       ytAcc["customUrl"],
				"publishedCount":  ytAcc["publishedCount"],
				"hasRefreshToken": ytAcc["hasRefreshToken"],
			}
		}
		return mcpSuccessResult(map[string]any{
			"workspaceSlug":       u.WorkspaceSlug,
			"planTier":            u.PlanTier,
			"creditsBalance":      u.CreditsBalance,
			"timezone":            u.Timezone,
			"niche":               u.Niche,
			"youtube":             ytSummary,
			"instagram":           igSummary,
			"cloudinaryReady":     config.IsRealShortSecret(s.Cfg.CloudinaryCloudName) && config.IsRealShortSecret(s.Cfg.CloudinaryAPIKey) && config.IsRealAPIKey(s.Cfg.CloudinaryAPISecret),
			"elevenLabsReady":     config.IsRealAPIKey(s.Cfg.ElevenLabsAPIKey),
			"destructiveOpsGuard": "ENABLED (all delete/account/billing operations blocked)",
		})

	case "list_voices":
		lang := strings.ToLower(argString(args, "language"))
		if lang == "" {
			lang = "all"
		}
		filtered := make([]VoicePersona, 0, len(VoiceCatalog))
		for _, vp := range VoiceCatalog {
			isHindi := strings.HasPrefix(strings.ToLower(vp.VoiceID), "hi-") ||
				strings.Contains(strings.ToLower(vp.Name), "hindi") ||
				strings.Contains(strings.ToLower(vp.AccentAndTone), "hindi")
			if lang == "hi" && !isHindi {
				continue
			}
			if lang == "en" && isHindi {
				continue
			}
			filtered = append(filtered, vp)
		}
		return mcpSuccessResult(map[string]any{
			"language": lang,
			"count":    len(filtered),
			"voices":   filtered,
		})

	case "list_projects":
		statusCode, payload, err := s.invokeInternalHandler(r, s.HandleListProjects, http.MethodGet, "/api/v1/projects", nil, nil)
		if err != nil || statusCode >= 400 {
			return mcpErrorResult(extractHandlerError(payload, "Failed to list projects."))
		}
		limit := argInt(args, "limit", 20)
		if limit < 1 {
			limit = 1
		}
		if limit > 50 {
			limit = 50
		}
		statusFilter := strings.ToLower(argString(args, "status"))
		if projects, ok := payload["projects"].([]any); ok {
			out := make([]any, 0, len(projects))
			for _, item := range projects {
				if m, ok := item.(map[string]any); ok {
					if statusFilter != "" && statusFilter != "all" {
						if st, _ := m["status"].(string); strings.ToLower(st) != statusFilter {
							continue
						}
					}
					out = append(out, m)
					if len(out) >= limit {
						break
					}
				}
			}
			return mcpSuccessResult(map[string]any{"count": len(out), "projects": out})
		}
		return mcpSuccessResult(payload)

	case "get_project":
		projID := argString(args, "projectId")
		if projID == "" {
			return mcpErrorResult("projectId is required.")
		}
		statusCode, payload, err := s.invokeInternalHandler(r, s.HandleGetProject, http.MethodGet, "/api/v1/projects/"+projID, map[string]string{"id": projID}, nil)
		if err != nil || statusCode >= 400 {
			return mcpErrorResult(extractHandlerError(payload, "Project not found."))
		}
		return mcpSuccessResult(payload)

	case "brainstorm_video_ideas":
		topic := argString(args, "topic")
		if len([]rune(topic)) < 2 {
			return mcpErrorResult("topic must be at least 2 characters.")
		}
		reqBody := map[string]any{
			"topic":           topic,
			"primaryTemplate": argString(args, "primaryTemplate"),
			"durationSec":     argInt(args, "durationSec", 60),
			"language":        argString(args, "language"),
		}
		statusCode, payload, err := s.invokeInternalHandler(r, s.HandleBrainstorm, http.MethodPost, "/api/v1/ai/brainstorm", nil, reqBody)
		if err != nil || statusCode >= 400 {
			return mcpErrorResult(extractHandlerError(payload, "Failed to brainstorm video ideas."))
		}
		return mcpSuccessResult(payload)

	case "create_video_project":
		title := argString(args, "title")
		topicPrompt := argString(args, "topicPrompt")
		if title == "" || topicPrompt == "" {
			return mcpErrorResult("Both title and topicPrompt are required.")
		}
		reqBody := map[string]any{
			"title":           title,
			"topicPrompt":     topicPrompt,
			"primaryTemplate": argString(args, "primaryTemplate"),
			"aspectRatio":     argString(args, "aspectRatio"),
			"durationSec":     argInt(args, "durationSec", 60),
			"language":        argString(args, "language"),
			"voiceEngine":     argString(args, "voiceEngine"),
			"voiceId":         argString(args, "voiceId"),
			"subtitleStyle":   argString(args, "subtitleStyle"),
		}
		statusCode, payload, err := s.invokeInternalHandler(r, s.HandleCreateProject, http.MethodPost, "/api/v1/projects", nil, reqBody)
		if err != nil || statusCode >= 400 {
			return mcpErrorResult(extractHandlerError(payload, "Failed to create video project."))
		}
		return mcpSuccessResult(payload)

	case "update_scene":
		projID := argString(args, "projectId")
		sceneID := argString(args, "sceneId")
		if projID == "" || sceneID == "" {
			return mcpErrorResult("Both projectId and sceneId are required.")
		}
		reqBody := map[string]any{}
		if v := argString(args, "onScreenHeadline"); v != "" {
			reqBody["onScreenHeadline"] = v
		}
		if v := argString(args, "narrationText"); v != "" {
			reqBody["narrationText"] = v
		}
		if v := argString(args, "visualPrompt"); v != "" {
			reqBody["visualPrompt"] = v
		}
		if d := argInt(args, "durationMs", 0); d > 0 {
			reqBody["durationMs"] = d
		}
		statusCode, payload, err := s.invokeInternalHandler(
			r, s.HandleUpdateScene, http.MethodPut,
			fmt.Sprintf("/api/v1/projects/%s/scenes/%s", projID, sceneID),
			map[string]string{"id": projID, "sceneId": sceneID},
			reqBody,
		)
		if err != nil || statusCode >= 400 {
			return mcpErrorResult(extractHandlerError(payload, "Failed to update scene."))
		}
		return mcpSuccessResult(payload)

	case "add_scene":
		projID := argString(args, "projectId")
		if projID == "" {
			return mcpErrorResult("projectId is required.")
		}
		reqBody := map[string]any{
			"sceneType":        argString(args, "sceneType"),
			"onScreenHeadline": argString(args, "onScreenHeadline"),
			"narrationText":    argString(args, "narrationText"),
		}
		statusCode, payload, err := s.invokeInternalHandler(
			r, s.HandleAddScene, http.MethodPost,
			fmt.Sprintf("/api/v1/projects/%s/scenes", projID),
			map[string]string{"id": projID},
			reqBody,
		)
		if err != nil || statusCode >= 400 {
			return mcpErrorResult(extractHandlerError(payload, "Failed to add scene."))
		}
		return mcpSuccessResult(payload)

	case "render_video":
		projID := argString(args, "projectId")
		if projID == "" {
			return mcpErrorResult("projectId is required.")
		}
		// Duplicate-render guard: block starting a second render only if one is actively running in memory
		if latest := s.getLatestRenderForProject(u.ID, projID); latest != nil && (latest.Status == "queued" || latest.Status == "rendering") {
			s.renderMu.Lock()
			running := s.activeRenders[latest.ID]
			s.renderMu.Unlock()
			if running {
				return mcpErrorResult(fmt.Sprintf("A render (%s) is already %s (%d%%). Poll get_render_status instead of starting a duplicate render.", latest.ID, latest.Status, latest.ProgressPct))
			}
		}
		reqBody := map[string]any{
			"aspectRatio": argString(args, "aspectRatio"),
			"fps":         argInt(args, "fps", 30),
		}
		statusCode, payload, err := s.invokeInternalHandler(
			r, s.HandleStartRender, http.MethodPost,
			fmt.Sprintf("/api/v1/projects/%s/render", projID),
			map[string]string{"id": projID},
			reqBody,
		)
		if err != nil || statusCode >= 400 {
			return mcpErrorResult(extractHandlerError(payload, "Failed to start 1080p MP4 render."))
		}
		return mcpSuccessResult(payload)

	case "get_render_status":
		projID := argString(args, "projectId")
		if projID == "" {
			return mcpErrorResult("projectId is required.")
		}
		statusCode, payload, err := s.invokeInternalHandler(
			r, s.HandleGetRenderStatus, http.MethodGet,
			fmt.Sprintf("/api/v1/projects/%s/render", projID),
			map[string]string{"id": projID},
			nil,
		)
		if err != nil || statusCode >= 400 {
			return mcpErrorResult(extractHandlerError(payload, "Failed to fetch render status."))
		}
		return mcpSuccessResult(payload)

	case "generate_social_caption":
		projID := argString(args, "projectId")
		if projID == "" {
			return mcpErrorResult("projectId is required.")
		}
		reqBody := map[string]any{
			"tone":       argString(args, "tone"),
			"includeCta": argBool(args, "includeCta", true),
		}
		statusCode, payload, err := s.invokeInternalHandler(
			r, s.HandleGenerateCaption, http.MethodPost,
			fmt.Sprintf("/api/v1/projects/%s/generate-caption", projID),
			map[string]string{"id": projID},
			reqBody,
		)
		if err != nil || statusCode >= 400 {
			return mcpErrorResult(extractHandlerError(payload, "Failed to generate social caption."))
		}
		return mcpSuccessResult(payload)

	case "publish_youtube_short":
		projID := argString(args, "projectId")
		if projID == "" {
			return mcpErrorResult("projectId is required.")
		}
		privacy := strings.ToLower(argString(args, "privacyStatus"))
		if privacy == "" {
			privacy = "unlisted" // Safe default
		}
		if privacy == "public" && !argBool(args, "confirm_public_publish", false) {
			return mcpErrorResult("SAFETY GUARD: Publishing publicly on YouTube requires confirm_public_publish=true. Use privacyStatus='unlisted' to upload safely for review, or re-call with confirm_public_publish=true after confirming with the user.")
		}
		reqBody := map[string]any{
			"projectId":     projID,
			"title":         argString(args, "title"),
			"description":   argString(args, "description"),
			"tags":          argStringSlice(args, "tags"),
			"privacyStatus": privacy,
		}
		statusCode, payload, err := s.invokeInternalHandler(r, s.HandlePublishYouTube, http.MethodPost, "/api/v1/publish/youtube", nil, reqBody)
		if err != nil || statusCode >= 400 {
			return mcpErrorResult(extractHandlerError(payload, "Failed to publish YouTube Short."))
		}
		return mcpSuccessResult(payload)

	case "publish_or_schedule_instagram_reel":
		projID := argString(args, "projectId")
		caption := argString(args, "caption")
		if projID == "" || caption == "" {
			return mcpErrorResult("Both projectId and caption are required.")
		}
		mode := strings.ToLower(argString(args, "mode"))
		if mode == "" {
			mode = "schedule" // Safe default
		}
		if mode == "now" {
			igAcc := s.getMemberInstagramAccount(u.ID)
			isLive := igAcc != nil && igAcc["sandboxMode"] == false
			if isLive && !argBool(args, "confirm_live_publish", false) {
				return mcpErrorResult("SAFETY GUARD: Publishing immediately to a live Instagram account requires confirm_live_publish=true. Use mode='schedule' with a future scheduledFor timestamp, or re-call with confirm_live_publish=true after confirming with the user.")
			}
		}
		reqBody := map[string]any{
			"projectId": projID,
			"caption":   caption,
			"hashtags":  argStringSlice(args, "hashtags"),
			"mode":      mode,
			"timezone":  argString(args, "timezone"),
		}
		if sf := argString(args, "scheduledFor"); sf != "" {
			reqBody["scheduledFor"] = sf
		}
		statusCode, payload, err := s.invokeInternalHandler(r, s.HandlePublishInstagram, http.MethodPost, "/api/v1/publish/instagram", nil, reqBody)
		if err != nil || statusCode >= 400 {
			return mcpErrorResult(extractHandlerError(payload, "Failed to publish/schedule Instagram Reel."))
		}
		return mcpSuccessResult(payload)

	default:
		return mcpErrorResult(fmt.Sprintf("Unknown or blocked MCP tool: %s. Only the 13 non-destructive Animora Studio tools are permitted.", name))
	}
}

func extractHandlerError(payload map[string]any, fallback string) string {
	if payload != nil {
		if msg, ok := payload["error"].(string); ok && strings.TrimSpace(msg) != "" {
			return msg
		}
	}
	return fallback
}
