package handlers

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rakeshai-dev/ai-video/apps/api/internal/config"
)

// generateSceneArtwork fetches a custom AI illustration matching the scene's visual_prompt
// and writes it into packages/video-engine/public/scenes/ so Remotion renders it cleanly offline.
// Provider priority:
//  1. Fal.ai Flux Schnell (if FAL_API_KEY is configured — ~1.5s, ~$0.003/image)
//  2. Cloudflare Workers AI FLUX.1-schnell (if CF_ACCOUNT_ID + CF_API_TOKEN are configured — free daily tier)
//  3. Pollinations.ai Flux (100% free built-in fallback, zero API key required)
func (s *Server) generateSceneArtwork(renderID string, sceneIdx int, visualPrompt, aspectRatio string) (string, error) {
	prompt := strings.TrimSpace(visualPrompt)
	if prompt == "" {
		return "", fmt.Errorf("empty visual prompt")
	}

	styledPrompt := fmt.Sprintf("%s, vibrant cinematic 3D animated film still, dynamic composition, rich lighting, ultra detailed, no text, no watermark", prompt)
	width, height := 1080, 1920
	if aspectRatio == "16:9" {
		width, height = 1920, 1080
	}

	scenesDir := filepath.Join(s.Cfg.EngineRoot, "public", "scenes")
	if err := os.MkdirAll(scenesDir, 0755); err != nil {
		return "", err
	}
	fileName := fmt.Sprintf("%s_sc%02d.jpg", renderID, sceneIdx+1)
	destPath := filepath.Join(scenesDir, fileName)

	// Tier 1: Optional Fal.ai Flux Schnell
	if falKey := strings.TrimSpace(os.Getenv("FAL_API_KEY")); config.IsRealAPIKey(falKey) {
		if err := fetchFalFluxImage(falKey, styledPrompt, aspectRatio, destPath); err == nil {
			return "scenes/" + fileName, nil
		} else {
			slog.Warn("fal_image_failed_falling_back", "scene", sceneIdx+1, "err", err.Error())
		}
	}

	// Tier 2: Optional Cloudflare Workers AI FLUX.1-schnell
	if cfAcct, cfTok := strings.TrimSpace(os.Getenv("CF_ACCOUNT_ID")), strings.TrimSpace(os.Getenv("CF_API_TOKEN")); config.IsRealShortSecret(cfAcct) && config.IsRealAPIKey(cfTok) {
		if err := fetchCloudflareFluxImage(cfAcct, cfTok, styledPrompt, destPath); err == nil {
			return "scenes/" + fileName, nil
		} else {
			slog.Warn("cf_image_failed_falling_back", "scene", sceneIdx+1, "err", err.Error())
		}
	}

	// Tier 3: Free Pollinations.ai Flux
	if err := fetchPollinationsFluxImage(styledPrompt, width, height, sceneIdx+101, destPath); err == nil {
		return "scenes/" + fileName, nil
	} else {
		return "", err
	}
}

func fetchFalFluxImage(apiKey, prompt, aspectRatio, destPath string) error {
	imgSize := "portrait_16_9"
	if aspectRatio == "16:9" {
		imgSize = "landscape_16_9"
	}
	body, _ := json.Marshal(map[string]any{
		"prompt":              prompt,
		"image_size":          imgSize,
		"num_inference_steps": 4,
		"num_images":          1,
	})
	req, _ := http.NewRequest(http.MethodPost, "https://fal.run/fal-ai/flux/schnell", bytes.NewReader(body))
	req.Header.Set("Authorization", "Key "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 35 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("fal HTTP %d", resp.StatusCode)
	}
	var out struct {
		Images []struct {
			URL string `json:"url"`
		} `json:"images"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || len(out.Images) == 0 || out.Images[0].URL == "" {
		return fmt.Errorf("fal returned no image url")
	}
	return downloadImageToFile(client, out.Images[0].URL, destPath)
}

func fetchCloudflareFluxImage(accountID, apiToken, prompt, destPath string) error {
	endpoint := fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts/%s/ai/run/@cf/black-forest-labs/flux-1-schnell", url.PathEscape(accountID))
	body, _ := json.Marshal(map[string]any{"prompt": prompt, "num_steps": 4})
	req, _ := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+apiToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 35 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("cloudflare AI HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 16*1024*1024))
	if err != nil || len(raw) < 128 {
		return fmt.Errorf("cloudflare AI returned empty payload")
	}
	// Cloudflare Workers AI FLUX returns JSON {"result":{"image":"<base64>"}} rather than raw JPEG
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if strings.Contains(ct, "application/json") || (len(raw) > 0 && raw[0] == '{') {
		var cfResp struct {
			Result struct {
				Image string `json:"image"`
			} `json:"result"`
		}
		if err := json.Unmarshal(raw, &cfResp); err != nil || cfResp.Result.Image == "" {
			return fmt.Errorf("cloudflare AI JSON missing result.image")
		}
		decoded, decErr := base64.StdEncoding.DecodeString(cfResp.Result.Image)
		if decErr != nil || len(decoded) < 4096 {
			return fmt.Errorf("cloudflare AI base64 decode failed")
		}
		return os.WriteFile(destPath, decoded, 0644)
	}
	if len(raw) < 4096 {
		return fmt.Errorf("cloudflare AI returned tiny binary payload")
	}
	return os.WriteFile(destPath, raw, 0644)
}

func fetchPollinationsFluxImage(prompt string, width, height, seed int, destPath string) error {
	endpoint := fmt.Sprintf("https://image.pollinations.ai/prompt/%s?width=%d&height=%d&model=flux&nologo=true&seed=%d",
		url.PathEscape(prompt), width, height, seed)
	client := &http.Client{Timeout: 35 * time.Second}
	return downloadImageToFile(client, endpoint, destPath)
}

func downloadImageToFile(client *http.Client, imgURL, destPath string) error {
	resp, err := client.Get(imgURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("image download HTTP %d", resp.StatusCode)
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if ct != "" && !strings.Contains(ct, "image/") && !strings.Contains(ct, "octet-stream") {
		return fmt.Errorf("unexpected content-type: %s", ct)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 12*1024*1024))
	if err != nil || len(raw) < 4096 {
		return fmt.Errorf("downloaded image invalid or too small")
	}
	return os.WriteFile(destPath, raw, 0644)
}
