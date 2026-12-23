package state

import "time"

// Phase represents the lifecycle stage of a NeuralForge Tower construction site.
type Phase string

const (
	PhaseIdle        Phase = "IDLE"
	PhaseDispatching Phase = "DISPATCHING"
	PhaseQueued      Phase = "QUEUED"
	PhaseEDA         Phase = "EDA"
	PhaseTraining    Phase = "TRAINING"
	PhaseForensics   Phase = "FORENSICS"
	PhaseReporting   Phase = "REPORTING"
	PhaseCompleted   Phase = "COMPLETED"
	PhaseFailed      Phase = "FAILED"
)

// ArtifactsMap holds MLflow artifact paths for a study/trial.
type ArtifactsMap struct {
	EdaPDF            string   `json:"eda_pdf,omitempty"`
	EdaHTML           string   `json:"eda_html,omitempty"`
	EdaDOCX           string   `json:"eda_docx,omitempty"`
	EdaJSON           string   `json:"eda_json,omitempty"`
	EdaSuggestedYAML  string   `json:"eda_suggested_yaml,omitempty"`
	CleanDatasetPy    string   `json:"clean_dataset_py,omitempty"`
	TrainReportPDF    string   `json:"train_report_pdf,omitempty"`
	TrainReportHTML   string   `json:"train_report_html,omitempty"`
	TrainReportDOCX   string   `json:"train_report_docx,omitempty"`
	ConfigTrainYAML   string   `json:"config_train_yaml,omitempty"`
	InferenceExamples []string `json:"inference_examples,omitempty"`
}

// Error category constants for construction-metaphor floor failure badges.
const (
	ErrCatNone    = ""
	ErrCatData    = "data"
	ErrCatVRAM    = "vram"
	ErrCatNaN     = "nan"
	ErrCatTimeout = "timeout"
	ErrCatConfig  = "config"
	ErrCatGeneric = "generic"
)

// FloorState describes one Optuna trial floor on the building.
type FloorState struct {
	TrialNumber   int          `json:"trial_number"`
	Phase         Phase        `json:"phase"`
	Epoch         int          `json:"epoch"`
	TotalEpochs   int          `json:"total_epochs"`
	Score         float64      `json:"score"`
	MetricLabel   string       `json:"metric_label,omitempty"`
	IsChampion    bool         `json:"is_champion"`
	Synced        bool         `json:"synced"`
	RunID         string       `json:"run_id,omitempty"`
	ErrorCategory string       `json:"error_category,omitempty"`
	ErrorMsg      string       `json:"error_msg,omitempty"`
	Artifacts     ArtifactsMap `json:"artifacts"`
}

// LossPoint records one epoch loss snapshot for X-Ray floor inspection.
type LossPoint struct {
	Epoch     int     `json:"epoch"`
	TrainLoss float64 `json:"train_loss"`
	ValLoss   float64 `json:"val_loss"`
}

// TruckState drives the w-TRUCK arrival animation when an order is dispatched.
type TruckState struct {
	Active   bool    `json:"active"`
	Origin   string  `json:"origin"` // "vscode" or "local"
	Progress float64 `json:"progress"`
	Label    string  `json:"label"`
	ErrorMsg string  `json:"error_msg,omitempty"`
}

// VanState drives the w-MLflow artifact-sync van animation.
type VanState struct {
	Active   bool    `json:"active"`
	Progress float64 `json:"progress"`
}

// BuildingSnapshot represents a single active or recently completed training study.
type BuildingSnapshot struct {
	StudyID          string       `json:"study_id"`
	StudyName        string       `json:"study_name"`
	TaskType         string       `json:"task_type"` // detect, segment, classify
	Phase            Phase        `json:"phase"`
	WorkerHost       string       `json:"worker_host"`
	ActiveTrialID    string       `json:"active_trial_id,omitempty"`
	ActiveEpoch      int          `json:"active_epoch"`
	TotalEpochs      int          `json:"total_epochs"`
	CompletedTrials  int          `json:"completed_trials"`
	TotalTrials      int          `json:"total_trials"`
	BestValue        float64      `json:"best_value"`
	PreviousRecord   float64      `json:"previous_record"`
	NewRecord        bool         `json:"new_record"`
	OverfittingAlert bool         `json:"overfitting_alert"`
	EdaVerdict       string       `json:"eda_verdict"` // APTO, APTO CON OBSERVACIONES, CRITICO
	VRAMPercent      float64      `json:"vram_percent"`
	GPUPowerWatts    float64      `json:"gpu_power_watts"`
	MLflowURL        string       `json:"mlflow_url"`
	MLflowRunID      string       `json:"mlflow_run_id"`
	MLflowExpID      string       `json:"mlflow_exp_id"`
	Artifacts        ArtifactsMap `json:"artifacts"`
	Floors           []FloorState `json:"floors"`
	LossHistory      []LossPoint  `json:"loss_history"`
	OrderTruck       TruckState   `json:"order_truck"`
	MLflowVan        VanState     `json:"mlflow_van"`
	ErrorMessage     string       `json:"error_message,omitempty"`
	UpdatedAt        time.Time    `json:"updated_at"`
}

// ClusterHealth captures live Control Server and Redis broker status.
type ClusterHealth struct {
	Online         bool   `json:"online"`
	RedisConnected bool   `json:"redis_connected"`
	Message        string `json:"message,omitempty"`
	Clients        int    `json:"clients"`
}

// SkylineEntry stores a completed historical building for quick re-opening.
type SkylineEntry struct {
	StudyID     string       `json:"study_id"`
	StudyName   string       `json:"study_name"`
	TaskType    string       `json:"task_type"`
	BestValue   float64      `json:"best_value"`
	MLflowURL   string       `json:"mlflow_url"`
	MLflowRunID string       `json:"mlflow_run_id"`
	Artifacts   ArtifactsMap `json:"artifacts"`
	CompletedAt time.Time    `json:"completed_at"`
}

// TowerSnapshot is broadcast over WebSocket to the Ebiten overlay.
type TowerSnapshot struct {
	ClusterHealth ClusterHealth      `json:"cluster_health"`
	Buildings     []BuildingSnapshot `json:"buildings"`
	ActiveIdx     int                `json:"active_idx"`
	Skyline       []SkylineEntry     `json:"skyline"`
	DiscreteMode      bool               `json:"discrete_mode"`
	SoundEnabled      bool               `json:"sound_enabled"`
	DemoActive        bool               `json:"demo_active"`
	DemoStep          int                `json:"demo_step"`
	DemoLabel         string             `json:"demo_label,omitempty"`
	DemoButtonVisible bool               `json:"demo_button_visible"`
	Sequence          int64              `json:"sequence"`
}
