package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

func (s *Server) HandleHealth(w http.ResponseWriter, r *http.Request) {
	var tableCount int
	err := s.DB.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table'").Scan(&tableCount)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"service": "animora-go-api",
			"status":  "error",
			"error":   err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"service":           "animora-go-api",
		"runtime":           runtime.Version(),
		"status":            "healthy",
		"database":          "sqlite-wal-connected",
		"tablesInitialized": tableCount,
		"emailConfigured":   s.isEmailConfigured(),
		"timestamp":         time.Now().UTC().Format(time.RFC3339Nano),
	})
}

func (s *Server) HandlePublicVideoFile(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("name")
	if key == "" {
		key = "solar"
	}
	download := r.URL.Query().Get("download") == "1"

	fileName := "solar-explainer-video.mp4"
	if key == "prototype" {
		fileName = "prototype-video.mp4"
	}

	filePath := filepath.Join(s.Cfg.RepoRoot, fileName)
	f, err := os.Open(filePath)
	if err != nil {
		writeError(w, http.StatusNotFound, "Rendered prototype MP4 file not found on disk.")
		return
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to stat MP4 file.")
		return
	}

	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("Accept-Ranges", "bytes")
	if download {
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
	}

	http.ServeContent(w, r, fileName, stat.ModTime(), f)
}

func (s *Server) HandleSceneImage(w http.ResponseWriter, r *http.Request) {
	name := filepath.Base(r.URL.Query().Get("name"))
	if name == "" || name == "." || name == "/" {
		writeError(w, http.StatusBadRequest, "Image name is required.")
		return
	}
	imgPath := filepath.Join(s.Cfg.EngineRoot, "public", "images", name)
	f, err := os.Open(imgPath)
	if err != nil {
		writeError(w, http.StatusNotFound, "Scene image not found.")
		return
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to stat image.")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	http.ServeContent(w, r, name, stat.ModTime(), f)
}
