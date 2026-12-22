package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ArtifactEntry describes one MLflow artifact file or directory.
type ArtifactEntry struct {
	Path     string `json:"path"`
	IsDir    bool   `json:"is_dir"`
	FileSize int64  `json:"file_size"`
}

// MLflowClient queries MLflow Tracking REST API for artifacts and historical best records.
type MLflowClient struct {
	baseURL string
	http    *http.Client
}

// NewMLflowClient constructs an MLflowClient for baseURL.
func NewMLflowClient(baseURL string) *MLflowClient {
	return &MLflowClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

// SetBaseURL updates the MLflow Tracking base URL dynamically.
func (c *MLflowClient) SetBaseURL(baseURL string) {
	c.baseURL = strings.TrimRight(baseURL, "/")
}

// ListRunArtifacts returns files inside subPath (e.g., "extras/report") for runID.
func (c *MLflowClient) ListRunArtifacts(ctx context.Context, runID, subPath string) ([]ArtifactEntry, error) {
	if runID == "" {
		return nil, nil
	}
	u := fmt.Sprintf("%s/api/2.0/mlflow/artifacts/list?run_id=%s&path=%s",
		c.baseURL, url.QueryEscape(runID), url.QueryEscape(subPath))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("mlflow artifacts HTTP %d", resp.StatusCode)
	}
	var payload struct {
		Files []ArtifactEntry `json:"files"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	return payload.Files, nil
}

// ArtifactDownloadURL builds the direct MLflow get-artifact URL.
func (c *MLflowClient) ArtifactDownloadURL(runID, artifactPath string) string {
	return fmt.Sprintf("%s/get-artifact?path=%s&run_uuid=%s",
		c.baseURL, url.QueryEscape(artifactPath), url.QueryEscape(runID))
}

// DownloadArtifact fetches an artifact to destPath.
func (c *MLflowClient) DownloadArtifact(ctx context.Context, runID, artifactPath, destPath string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.ArtifactDownloadURL(runID, artifactPath), nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("download HTTP %d", resp.StatusCode)
	}
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}
	f, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, resp.Body)
	return err
}

// FetchArtifactText downloads a small text/JSON artifact and returns its contents.
func (c *MLflowClient) FetchArtifactText(ctx context.Context, runID, artifactPath string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.ArtifactDownloadURL(runID, artifactPath), nil)
	if err != nil {
		return "", err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("fetch HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// GetHistoricalBest returns the highest fitness/mAP/accuracy among prior finished runs in experimentID.
func (c *MLflowClient) GetHistoricalBest(ctx context.Context, experimentID, excludeRunID string) float64 {
	if experimentID == "" {
		return 0
	}
	body, _ := json.Marshal(map[string]any{
		"experiment_ids": []string{experimentID},
		"max_results":    25,
		"order_by":       []string{"attributes.start_time DESC"},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/2.0/mlflow/runs/search", bytes.NewReader(body))
	if err != nil {
		return 0
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return 0
	}
	var payload struct {
		Runs []struct {
			Info struct {
				RunID  string `json:"run_id"`
				Status string `json:"status"`
			} `json:"info"`
			Data struct {
				Metrics []struct {
					Key   string  `json:"key"`
					Value float64 `json:"value"`
				} `json:"metrics"`
			} `json:"data"`
		} `json:"runs"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return 0
	}
	var best float64
	for _, r := range payload.Runs {
		if r.Info.RunID == excludeRunID || r.Info.Status != "FINISHED" {
			continue
		}
		for _, m := range r.Data.Metrics {
			switch m.Key {
			case "metrics/mAP50-95(B)", "metrics/mAP50-95B", "metrics/mAP50(M)", "metrics/mAP50M", "metrics/accuracy_top1":
				if m.Value > best {
					best = m.Value
				}
			}
		}
	}
	return best
}

// GetLatestEpoch queries MLflow metric history for the latest logged training step (epoch).
func (c *MLflowClient) GetLatestEpoch(ctx context.Context, runID string) int {
	if runID == "" {
		return 0
	}
	keys := []string{"lr/pg0", "train/loss", "train/box_loss", "metrics/accuracy_top1"}
	maxStep := 0
	for _, key := range keys {
		u := fmt.Sprintf("%s/api/2.0/mlflow/metrics/get-history?run_id=%s&metric_key=%s",
			c.baseURL, url.QueryEscape(runID), url.QueryEscape(key))
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		resp, err := c.http.Do(req)
		if err != nil {
			continue
		}
		var payload struct {
			Metrics []struct {
				Step int `json:"step"`
			} `json:"metrics"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		_ = resp.Body.Close()
		for _, m := range payload.Metrics {
			if m.Step > maxStep {
				maxStep = m.Step
			}
		}
		if maxStep > 0 {
			break
		}
	}
	return maxStep
}

// GetRunMetricsAndStatus fetches an individual MLflow run's status, primary score, and error note if any.
func (c *MLflowClient) GetRunMetricsAndStatus(ctx context.Context, runID string) (string, float64, string) {
	if runID == "" {
		return "", 0, ""
	}
	u := fmt.Sprintf("%s/api/2.0/mlflow/runs/get?run_id=%s", c.baseURL, url.QueryEscape(runID))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", 0, ""
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return "", 0, ""
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", 0, ""
	}
	var payload struct {
		Run struct {
			Info struct {
				Status string `json:"status"`
			} `json:"info"`
			Data struct {
				Metrics []struct {
					Key   string  `json:"key"`
					Value float64 `json:"value"`
				} `json:"metrics"`
				Tags []struct {
					Key   string `json:"key"`
					Value string `json:"value"`
				} `json:"tags"`
			} `json:"data"`
		} `json:"run"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", 0, ""
	}
	var score float64
	priority := []string{
		"metrics/mAP50-95(B)", "metrics/mAP50-95B",
		"metrics/mAP50(B)", "metrics/mAP50B",
		"metrics/mAP50(M)", "metrics/mAP50M",
		"metrics/accuracy_top1", "fitness",
	}
	metricMap := make(map[string]float64, len(payload.Run.Data.Metrics))
	for _, m := range payload.Run.Data.Metrics {
		metricMap[m.Key] = m.Value
	}
	for _, k := range priority {
		if v, ok := metricMap[k]; ok && v > 0 {
			score = v
			break
		}
	}
	var errMsg string
	for _, t := range payload.Run.Data.Tags {
		if t.Key == "error" || t.Key == "error_message" || t.Key == "mlflow.note.content" {
			if t.Value != "" {
				errMsg = t.Value
				break
			}
		}
	}
	return payload.Run.Info.Status, score, errMsg
}

// TrialRunSummary holds per-trial telemetry fetched from MLflow runs/search.
type TrialRunSummary struct {
	RunID    string
	Status   string
	Score    float64
	ErrorMsg string
}

// GetStudyTrialRuns returns matching runs in experimentID ordered oldest-to-newest
// so each Optuna trial floor maps to its own individual MLflow run and score.
func (c *MLflowClient) GetStudyTrialRuns(ctx context.Context, experimentID, studyName string) []TrialRunSummary {
	if experimentID == "" {
		return nil
	}
	body, _ := json.Marshal(map[string]any{
		"experiment_ids": []string{experimentID},
		"max_results":    50,
		"order_by":       []string{"attributes.start_time ASC"},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/2.0/mlflow/runs/search", bytes.NewReader(body))
	if err != nil {
		return nil
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil
	}
	var payload struct {
		Runs []struct {
			Info struct {
				RunID  string `json:"run_id"`
				Status string `json:"status"`
			} `json:"info"`
			Data struct {
				Metrics []struct {
					Key   string  `json:"key"`
					Value float64 `json:"value"`
				} `json:"metrics"`
				Tags []struct {
					Key   string `json:"key"`
					Value string `json:"value"`
				} `json:"tags"`
			} `json:"data"`
		} `json:"runs"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil
	}
	priority := []string{
		"metrics/mAP50-95(B)", "metrics/mAP50-95B",
		"metrics/mAP50(B)", "metrics/mAP50B",
		"metrics/mAP50(M)", "metrics/mAP50M",
		"metrics/accuracy_top1", "fitness",
	}
	var out []TrialRunSummary
	for _, r := range payload.Runs {
		runName := ""
		errMsg := ""
		isParent := false
		for _, t := range r.Data.Tags {
			switch t.Key {
			case "mlflow.runName":
				runName = t.Value
			case "error", "error_message", "mlflow.note.content":
				if errMsg == "" && t.Value != "" {
					errMsg = t.Value
				}
			case "optuna_study_parent":
				isParent = true
			}
		}
		if isParent {
			continue
		}
		if studyName != "" && runName != "" && !strings.Contains(strings.ToLower(runName), strings.ToLower(studyName)) && !strings.Contains(strings.ToLower(runName), "trial") {
			continue
		}
		metricMap := make(map[string]float64, len(r.Data.Metrics))
		for _, m := range r.Data.Metrics {
			metricMap[m.Key] = m.Value
		}
		var score float64
		for _, k := range priority {
			if v, ok := metricMap[k]; ok && v > 0 {
				score = v
				break
			}
		}
		out = append(out, TrialRunSummary{
			RunID:    r.Info.RunID,
			Status:   r.Info.Status,
			Score:    score,
			ErrorMsg: errMsg,
		})
	}
	return out
}
