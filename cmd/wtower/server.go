package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"gopkg.in/yaml.v3"

	"wyoloservice2_tower/pkg/client"
	"wyoloservice2_tower/pkg/config"
	"wyoloservice2_tower/pkg/state"
)

var wsUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// TowerServer exposes local HTTP and WebSocket endpoints for VS Code and the overlay UI.
type TowerServer struct {
	mgr        *state.Manager
	nf         *client.NeuralForgeClient
	cfgPath    string
	cfg        config.TowerConfig
	shutdownCh chan struct{}
}

// NewTowerServer constructs a TowerServer wired to Manager and NeuralForgeClient.
func NewTowerServer(mgr *state.Manager, nf *client.NeuralForgeClient, cfgPath string, cfg config.TowerConfig) *TowerServer {
	return &TowerServer{
		mgr:        mgr,
		nf:         nf,
		cfgPath:    cfgPath,
		cfg:        cfg,
		shutdownCh: make(chan struct{}),
	}
}

// Handler returns the HTTP mux for all wtower local endpoints.
func (s *TowerServer) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/snapshot", s.handleSnapshot)
	mux.HandleFunc("/train", s.handleTrain)
	mux.HandleFunc("/watch", s.handleWatch)
	mux.HandleFunc("/config", s.handleConfig)
	mux.HandleFunc("/cancel", s.handleCancel)
	mux.HandleFunc("/demo/step", s.handleDemoStep)
	mux.HandleFunc("/artifact/view", s.handleArtifactView)
	mux.HandleFunc("/shutdown", s.handleShutdown)
	mux.HandleFunc("/ws", s.handleWS)
	return mux
}

func (s *TowerServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	snap := s.mgr.Snapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"status":          "ok",
		"service":         "wyoloservice2_tower",
		"cluster_online":  snap.ClusterHealth.Online,
		"redis_connected": snap.ClusterHealth.RedisConnected,
		"active_studies":  len(snap.Buildings),
	})
}

func (s *TowerServer) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.mgr.Snapshot())
}

func (s *TowerServer) handleTrain(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var yamlBytes []byte
	var filename, origin string

	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(4 << 20); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f, hdr, err := r.FormFile("config_file")
		if err != nil {
			http.Error(w, "config_file required", http.StatusBadRequest)
			return
		}
		defer f.Close()
		yamlBytes, err = io.ReadAll(f)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		filename = hdr.Filename
		origin = r.FormValue("origin")
	} else {
		var body struct {
			YAML     string `json:"yaml"`
			Filename string `json:"filename"`
			Origin   string `json:"origin"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		yamlBytes = []byte(body.YAML)
		filename = body.Filename
		origin = body.Origin
	}

	studyName, taskType, err := parseTrainYAMLMetadata(yamlBytes)
	if err != nil {
		http.Error(w, "invalid YAML: "+err.Error(), http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	resp, err := s.nf.SubmitTrain(ctx, yamlBytes, filename)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"status": "error", "detail": err.Error()})
		return
	}
	s.mgr.TriggerOrderTruck(resp.StudyID, studyName, taskType, origin)
	writeJSON(w, http.StatusOK, resp)
}

func (s *TowerServer) handleWatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		StudyID string `json:"study_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.StudyID) == "" {
		http.Error(w, "study_id required", http.StatusBadRequest)
		return
	}
	s.mgr.WatchStudy(strings.TrimSpace(body.StudyID))
	writeJSON(w, http.StatusOK, map[string]string{"status": "watching", "study_id": body.StudyID})
}

func (s *TowerServer) handleConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, s.cfg)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var next config.TowerConfig
	if err := json.NewDecoder(r.Body).Decode(&next); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.cfg = next
	s.nf.SetBaseURL(next.BaseControlURL())
	s.mgr.UpdateConfig(next)
	if s.cfgPath != "" {
		_ = config.SaveToPath(s.cfgPath, next)
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (s *TowerServer) handleCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		StudyID string `json:"study_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.StudyID == "" {
		http.Error(w, "study_id required", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	if err := s.nf.CancelStudy(ctx, body.StudyID); err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "cancelled", "study_id": body.StudyID})
}

func (s *TowerServer) handleDemoStep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	action := r.URL.Query().Get("action")
	jump := r.URL.Query().Get("jump")
	var snap state.TowerSnapshot
	if action == "reset" {
		snap = s.mgr.ResetDemo()
	} else {
		snap = s.mgr.StepDemo(jump)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"demo_active": snap.DemoActive,
		"demo_step":   snap.DemoStep,
		"demo_label":  snap.DemoLabel,
	})
}

func (s *TowerServer) handleArtifactView(w http.ResponseWriter, r *http.Request) {
	runID := strings.TrimSpace(r.URL.Query().Get("run_id"))
	artPath := strings.TrimSpace(r.URL.Query().Get("path"))
	if runID == "" || artPath == "" {
		http.Error(w, "run_id and path required", http.StatusBadRequest)
		return
	}
	base := strings.TrimRight(strings.TrimSpace(r.URL.Query().Get("base")), "/")
	if base == "" {
		base = s.cfg.BaseMLflowURL()
	}
	target := base + "/get-artifact?path=" + url.QueryEscape(artPath) + "&run_uuid=" + url.QueryEscape(runID)
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	resp, err := (&http.Client{Timeout: 25 * time.Second}).Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		http.Error(w, "mlflow artifact fetch failed", resp.StatusCode)
		return
	}
	fname := filepath.Base(artPath)
	ext := strings.ToLower(filepath.Ext(fname))
	disp := "inline"
	ctype := resp.Header.Get("Content-Type")
	switch ext {
	case ".pdf":
		ctype = "application/pdf"
	case ".html", ".htm":
		ctype = "text/html; charset=utf-8"
	case ".yaml", ".yml", ".py", ".json", ".txt", ".log", ".csv":
		ctype = "text/plain; charset=utf-8"
	case ".png":
		ctype = "image/png"
	case ".jpg", ".jpeg":
		ctype = "image/jpeg"
	default:
		disp = "attachment"
		if ctype == "" {
			ctype = "application/octet-stream"
		}
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Content-Disposition", disp+`; filename="`+fname+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, resp.Body)
}

func (s *TowerServer) handleShutdown(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "shutting_down"})
	select {
	case <-s.shutdownCh:
	default:
		close(s.shutdownCh)
	}
}

func (s *TowerServer) handleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	ch := s.mgr.Subscribe()
	defer s.mgr.Unsubscribe(ch)

	for snap := range ch {
		_ = conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
		if err := conn.WriteJSON(snap); err != nil {
			return
		}
	}
}

func parseTrainYAMLMetadata(raw []byte) (string, string, error) {
	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return "", "", err
	}
	var studyName, taskType string
	if sw, ok := doc["sweeper"].(map[string]any); ok {
		if v, ok := sw["study_name"].(string); ok {
			studyName = v
		}
	}
	if t, ok := doc["task"].(string); ok {
		taskType = t
	} else if st, ok := doc["style"].(string); ok {
		taskType = st
	} else if tr, ok := doc["train"].(map[string]any); ok {
		if t, ok := tr["task"].(string); ok {
			taskType = t
		}
	}
	return studyName, taskType, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
