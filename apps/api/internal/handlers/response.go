package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"sync"

	"github.com/rakeshai-dev/ai-video/apps/api/internal/config"
)

type Server struct {
	DB            *sql.DB
	Cfg           *config.Config
	renderMu      sync.Mutex
	activeRenders map[string]bool
}

func NewServer(dbConn *sql.DB, cfg *config.Config) *Server {
	return &Server{
		DB:            dbConn,
		Cfg:           cfg,
		activeRenders: make(map[string]bool),
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

func decodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return nil
	}
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	return dec.Decode(dst)
}
