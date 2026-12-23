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

// TestManagerPollConfigCompletedFallback verifies that config.status == "completed" transitions
// the building and floor 1 to PhaseCompleted even when Control Server leaves root state as STARTED.
func TestManagerPollConfigCompletedFallback(t *testing.T) {
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok", "redis": "connected"})
		case "/study/study-456":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"study_id":             "study-456",
				"state":                "STARTED",
				"ready":                false,
				"active_worker":        "192.168.1.73",
				"completed_trials":     nil,
				"total_trials":         nil,
				"mlflow_run_id":        "run-xyz",
				"mlflow_experiment_id": "16",
				"mlflow_url":           "http://mlflow/16/run-xyz",
				"config": map[string]any{
					"task":    "detect",
					"status":  "completed",
					"sweeper": map[string]any{"study_name": "component_detection", "n_trials": 1},
					"train":   map[string]any{"epochs": 2},
				},
				"results_data": map[string]any{"accuracy": 0.3153},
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
					{"path": "extras/report/component_detection_report.pdf"},
				}})
			} else {
				_ = json.NewEncoder(w).Encode(map[string]any{"files": []any{}})
			}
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
	mgr.TriggerOrderTruck("study-456", "component_detection", "detect", "vscode")
	mgr.RefreshOnce(context.Background())

	snap := mgr.Snapshot()
	if len(snap.Buildings) != 1 || snap.Buildings[0].Phase != PhaseCompleted {
		t.Fatalf("expected PhaseCompleted via config.status fallback, got %+v", snap.Buildings)
	}
	if snap.Buildings[0].CompletedTrials != 1 {
		t.Fatalf("expected CompletedTrials=1, got %d", snap.Buildings[0].CompletedTrials)
	}
	if len(snap.Buildings[0].Floors) != 1 || snap.Buildings[0].Floors[0].Phase != PhaseCompleted || !snap.Buildings[0].Floors[0].Synced {
		t.Fatalf("expected floor 1 PhaseCompleted & Synced, got %+v", snap.Buildings[0].Floors)
	}
	if len(snap.Skyline) != 1 {
		t.Fatalf("expected 1 skyline entry, got %d", len(snap.Skyline))
	}
}

// TestManagerSameTrialMLflowRunSwitchDoesNotJumpFloor verifies that switching MLflowRunID
// while ActiveTrial.TrialID stays the same does not falsely increment CompletedTrials.
func TestManagerSameTrialMLflowRunSwitchDoesNotJumpFloor(t *testing.T) {
	runID := "stale-run-old"
	epoch := 1
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok", "redis": "connected"})
		case "/study/study-789":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"study_id":             "study-789",
				"state":                "STARTED",
				"ready":                false,
				"mlflow_run_id":        runID,
				"mlflow_experiment_id": "14",
				"config": map[string]any{
					"task":    "classify",
					"sweeper": map[string]any{"study_name": "color_ball_classification", "n_trials": 4},
					"train":   map[string]any{"epochs": 10},
				},
				"active_trial": map[string]any{
					"trial_id":      "trial-uuid-0",
					"trial_number":  0,
					"current_epoch": epoch,
					"total_epochs":  10,
				},
			})
		}
	}))
	defer apiSrv.Close()

	mlfSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/api/2.0/mlflow/artifacts/list"):
			_ = json.NewEncoder(w).Encode(map[string]any{"files": []any{}})
		case r.URL.Path == "/api/2.0/mlflow/runs/search":
			_ = json.NewEncoder(w).Encode(map[string]any{"runs": []any{}})
		case strings.HasPrefix(r.URL.Path, "/api/2.0/mlflow/runs/get"):
			_ = json.NewEncoder(w).Encode(map[string]any{"run": map[string]any{"info": map[string]any{"status": "RUNNING"}, "data": map[string]any{"metrics": []any{}}}})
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
	mgr.WatchStudy("study-789")
	mgr.RefreshOnce(context.Background())

	runID = "real-new-run"
	epoch = 5
	mgr.RefreshOnce(context.Background())

	snap := mgr.Snapshot()
	if snap.Buildings[0].CompletedTrials != 0 || snap.Buildings[0].ActiveEpoch != 5 {
		t.Fatalf("expected CompletedTrials=0 ActiveEpoch=5 on same TrialID, got completed=%d epoch=%d",
			snap.Buildings[0].CompletedTrials, snap.Buildings[0].ActiveEpoch)
	}
	if snap.Buildings[0].Floors[0].Phase != PhaseTraining || snap.Buildings[0].Floors[0].Epoch != 5 {
		t.Fatalf("expected floor 1 still TRAINING at epoch 5, got %+v", snap.Buildings[0].Floors[0])
	}
}

// TestManagerMultiTrialDoesNotCompletePrematurely verifies that a transient Celery SUCCESS/ready=true
// between trials in a 4-trial study does not falsely mark all 4 floors COMPLETED.
func TestManagerMultiTrialDoesNotCompletePrematurely(t *testing.T) {
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok", "redis": "connected"})
		case "/study/study-multi":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"study_id":         "study-multi",
				"state":            "SUCCESS",
				"ready":            true,
				"completed_trials": 1,
				"total_trials":     4,
				"mlflow_run_id":    "run-t1",
				"config": map[string]any{
					"task":    "classify",
					"status":  "running",
					"sweeper": map[string]any{"study_name": "color_ball_classification", "n_trials": 4},
					"train":   map[string]any{"epochs": 10},
				},
			})
		}
	}))
	defer apiSrv.Close()

	mlfSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/api/2.0/mlflow/artifacts/list"):
			_ = json.NewEncoder(w).Encode(map[string]any{"files": []any{}})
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
	mgr.WatchStudy("study-multi")
	mgr.RefreshOnce(context.Background())

	snap := mgr.Snapshot()
	if snap.Buildings[0].Phase == PhaseCompleted || snap.Buildings[0].CompletedTrials != 1 {
		t.Fatalf("expected multi-trial study NOT to complete at 1/4 trials, got phase=%s completed=%d",
			snap.Buildings[0].Phase, snap.Buildings[0].CompletedTrials)
	}
}
