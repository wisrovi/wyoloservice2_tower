package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

// HealthResponse mirrors the NeuralForge Control Server /health payload.
type HealthResponse struct {
	Status       string `json:"status"`
	Redis        string `json:"redis"`
	Message      string `json:"message,omitempty"`
	Broker       string `json:"broker,omitempty"`
	RedisMetrics struct {
		UsedMemoryHuman  string `json:"used_memory_human"`
		ConnectedClients int    `json:"connected_clients"`
	} `json:"redis_metrics"`
}

// TrainResponse represents the Control Server response from POST /train.
type TrainResponse struct {
	Status  string `json:"status"`
	StudyID string `json:"study_id"`
	Detail  string `json:"detail,omitempty"`
}

// StudyResponse captures live telemetry from GET /study/{id}.
type StudyResponse struct {
	StudyID            string             `json:"study_id"`
	State              string             `json:"state"`
	Ready              bool               `json:"ready"`
	ActiveWorker       string             `json:"active_worker"`
	AllInvokers        []string           `json:"all_invokers"`
	CompletedTrials    *int               `json:"completed_trials"`
	TotalTrials        *int               `json:"total_trials"`
	CurrentEpoch       *int               `json:"current_epoch"`
	MLflowURL          string             `json:"mlflow_url"`
	MLflowExperimentID string             `json:"mlflow_experiment_id"`
	MLflowRunID        string             `json:"mlflow_run_id"`
	RealMetrics        map[string]float64 `json:"real_metrics"`
	Config             struct {
		Model   string `json:"model"`
		Style   string `json:"style"`
		Task    string `json:"task"`
		Status  string `json:"status"`
		Sweeper struct {
			StudyName string `json:"study_name"`
			NTrials   int    `json:"n_trials"`
			Fitness   string `json:"fitness"`
		} `json:"sweeper"`
		Train struct {
			Data   string `json:"data"`
			Epochs int    `json:"epochs"`
			Task   string `json:"task"`
		} `json:"train"`
	} `json:"config"`
	ActiveTrial *struct {
		TrialID        string `json:"trial_id"`
		TrialNumber    int    `json:"trial_number"`
		Invoker        string `json:"invoker"`
		CurrentEpoch   int    `json:"current_epoch"`
		TotalEpochs    int    `json:"total_epochs"`
		PodName        string `json:"pod_name"`
		Details        struct {
			WorkerHostname string `json:"worker_hostname"`
			WorkerHost     string `json:"worker_host"`
		} `json:"details"`
	} `json:"active_trial"`
	Result *struct {
		Status    string  `json:"status"`
		StudyName string  `json:"study_name"`
		BestValue float64 `json:"best_value"`
	} `json:"result"`
	ResultsData *struct {
		BestValue float64 `json:"best_value"`
		Fitness   float64 `json:"fitness"`
		Accuracy  float64 `json:"accuracy"`
	} `json:"results_data"`
	ErrorData any `json:"error_data"`
}

// NeuralForgeClient communicates with the NeuralForge Kubernetes Control Server API.
type NeuralForgeClient struct {
	baseURL string
	http    *http.Client
}

// NewNeuralForgeClient constructs a NeuralForgeClient for baseURL.
func NewNeuralForgeClient(baseURL string) *NeuralForgeClient {
	return &NeuralForgeClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 8 * time.Second},
	}
}

// SetBaseURL updates the target Control Server base URL dynamically.
func (c *NeuralForgeClient) SetBaseURL(baseURL string) {
	c.baseURL = strings.TrimRight(baseURL, "/")
}

// GetHealth queries GET /health on the Control Server.
func (c *NeuralForgeClient) GetHealth(ctx context.Context) (HealthResponse, error) {
	var out HealthResponse
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return out, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return out, err
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return out, err
	}
	if resp.StatusCode >= 400 {
		return out, fmt.Errorf("health HTTP %d: %s", resp.StatusCode, out.Message)
	}
	return out, nil
}

// SubmitTrain uploads a YAML training configuration to POST /train.
func (c *NeuralForgeClient) SubmitTrain(ctx context.Context, yamlBytes []byte, filename string) (TrainResponse, error) {
	var out TrainResponse
	if filename == "" {
		filename = "config.yaml"
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("config_file", filename)
	if err != nil {
		return out, err
	}
	if _, err := part.Write(yamlBytes); err != nil {
		return out, err
	}
	if err := writer.Close(); err != nil {
		return out, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/train", &body)
	if err != nil {
		return out, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp, err := c.http.Do(req)
	if err != nil {
		return out, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return out, err
	}
	_ = json.Unmarshal(raw, &out)
	if resp.StatusCode >= 400 {
		msg := out.Detail
		if msg == "" {
			msg = string(raw)
		}
		return out, fmt.Errorf("train HTTP %d: %s", resp.StatusCode, msg)
	}
	return out, nil
}

// GetStudy fetches live status and telemetry for studyID via GET /study/{id}.
func (c *NeuralForgeClient) GetStudy(ctx context.Context, studyID string) (StudyResponse, error) {
	var out StudyResponse
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/study/"+studyID, nil)
	if err != nil {
		return out, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return out, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return out, fmt.Errorf("study HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return out, err
	}
	return out, nil
}

// CancelStudy requests cancellation of studyID via POST /cancel/{id}.
func (c *NeuralForgeClient) CancelStudy(ctx context.Context, studyID string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/cancel/"+studyID, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("cancel HTTP %d", resp.StatusCode)
	}
	return nil
}
