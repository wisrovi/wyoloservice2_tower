package state

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"wyoloservice2_tower/pkg/config"
)

// TestDetectOverfittingAndEdaVerdict verifies loss-trend overfitting detection and eda.json parsing.
func TestDetectOverfittingAndEdaVerdict(t *testing.T) {
	pts := []LossPoint{
		{Epoch: 1, TrainLoss: 1.5, ValLoss: 1.2},
		{Epoch: 2, TrainLoss: 1.2, ValLoss: 1.4},
		{Epoch: 3, TrainLoss: 0.9, ValLoss: 1.7},
	}
	if !DetectOverfitting(pts) {
		t.Fatalf("expected overfitting to be detected")
	}
	if v := ParseEdaVerdict(`{"readiness_audit":{"verdict":"APTO CON OBSERVACIONES"}}`); v != "APTO CON OBSERVACIONES" {
		t.Fatalf("unexpected parsed verdict: %q", v)
	}
}

// TestManagerPollCompletedStudy verifies full state transition, artifact discovery, and skyline persistence.
func TestManagerPollCompletedStudy(t *testing.T) {
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok", "redis": "connected"})
		case "/study/study-123":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"study_id":             "study-123",
				"state":                "COMPLETED",
				"ready":                true,
				"active_worker":        "192.168.1.79",
				"completed_trials":     1,
				"total_trials":         1,
				"mlflow_run_id":        "run-abc",
				"mlflow_experiment_id": "16",
				"mlflow_url":           "http://mlflow/16/run-abc",
				"config": map[string]any{
					"task":    "detect",
					"sweeper": map[string]any{"study_name": "pcb_detect", "n_trials": 1},
					"train":   map[string]any{"epochs": 2},
				},
				"results_data": map[string]any{"best_value": 0.84},
			})
		}
	}))
	defer apiSrv.Close()

	mlfSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/api/2.0/mlflow/artifacts/list"):
			p := r.URL.Query().Get("path")
			if p == "extras/report" {
				_ = json.NewEncoder(w).Encode(map[string]any{"files": []map[string]any{
					{"path": "extras/report/eda.pdf"},
					{"path": "extras/report/eda.json"},
					{"path": "extras/report/pcb_detect_report.pdf"},
				}})
			} else {
				_ = json.NewEncoder(w).Encode(map[string]any{"files": []map[string]any{
					{"path": "extras/inference_examples/infer_wyolo.py"},
				}})
			}
		case r.URL.Path == "/get-artifact":
			_, _ = w.Write([]byte(`{"verdict":"APTO"}`))
		case r.URL.Path == "/api/2.0/mlflow/runs/search":
			_ = json.NewEncoder(w).Encode(map[string]any{"runs": []any{}})
		}
	}))
	defer mlfSrv.Close()

	apiU, _ := url.Parse(apiSrv.URL)
	mlfU, _ := url.Parse(mlfSrv.URL)
	apiPort, _ := strconv.Atoi(apiU.Port())
	mlfPort, _ := strconv.Atoi(mlfU.Port())

	cfg := config.DefaultConfig()
	cfg.ControlHost = apiU.Hostname()
	cfg.ControlPort = apiPort
	cfg.MLflowHost = mlfU.Hostname()
	cfg.MLflowPort = mlfPort

	mgr := NewManager(cfg, t.TempDir())
	mgr.TriggerOrderTruck("study-123", "pcb_detect", "detect", "vscode")
	mgr.RefreshOnce(context.Background())

	snap := mgr.Snapshot()
	if !snap.ClusterHealth.Online || !snap.ClusterHealth.RedisConnected {
		t.Fatalf("expected online cluster health, got %+v", snap.ClusterHealth)
	}
	if len(snap.Buildings) != 1 || snap.Buildings[0].Phase != PhaseCompleted {
		t.Fatalf("expected completed building, got %+v", snap.Buildings)
	}
	if snap.Buildings[0].EdaVerdict != "APTO" || snap.Buildings[0].Artifacts.TrainReportPDF == "" {
		t.Fatalf("expected EDA verdict and report PDF, got %+v", snap.Buildings[0])
	}
	if len(snap.Skyline) != 1 || snap.Skyline[0].BestValue != 0.84 {
		t.Fatalf("expected 1 skyline entry with bestValue 0.84, got %+v", snap.Skyline)
	}
}
