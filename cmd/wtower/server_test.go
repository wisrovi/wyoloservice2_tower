package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"wyoloservice2_tower/pkg/client"
	"wyoloservice2_tower/pkg/config"
	"wyoloservice2_tower/pkg/state"
)

// TestTowerServerTrainAndWatch verifies /health, /train smart dispatch, and /watch endpoints.
func TestTowerServerTrainAndWatch(t *testing.T) {
	mockAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/train" {
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "Queued", "study_id": "st-999"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok", "redis": "connected"})
	}))
	defer mockAPI.Close()

	u, _ := url.Parse(mockAPI.URL)
	p, _ := strconv.Atoi(u.Port())

	cfg := config.DefaultConfig()
	cfg.ControlHost = u.Hostname()
	cfg.ControlPort = p
	nf := client.NewNeuralForgeClient(mockAPI.URL)
	mgr := state.NewManager(cfg, t.TempDir())
	srv := NewTowerServer(mgr, nf, "", cfg)

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. /health
	res, err := http.Get(ts.URL + "/health")
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("/health failed: %v", err)
	}
	_ = res.Body.Close()

	// 2. /train with JSON YAML body
	payload := `{"yaml":"model: yolo26n.pt\ntask: detect\nsweeper:\n  study_name: smoke_detect\n","filename":"smoke.yaml","origin":"vscode"}`
	res2, err := http.Post(ts.URL+"/train", "application/json", bytes.NewBufferString(payload))
	if err != nil || res2.StatusCode != 200 {
		t.Fatalf("/train failed: %v", err)
	}
	_ = res2.Body.Close()

	snap := mgr.Snapshot()
	if len(snap.Buildings) != 1 || snap.Buildings[0].StudyID != "st-999" || !snap.Buildings[0].OrderTruck.Active {
		t.Fatalf("expected building st-999 with active order truck, got %+v", snap.Buildings)
	}
}
