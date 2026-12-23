package state

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"wyoloservice2_tower/pkg/client"
	"wyoloservice2_tower/pkg/config"
	"wyoloservice2_tower/pkg/wpokemon"
)

// Manager coordinates study polling, MLflow artifact discovery, and TowerSnapshot streaming.
type Manager struct {
	mu           sync.RWMutex
	cfg          config.TowerConfig
	nf           *client.NeuralForgeClient
	mlf          *client.MLflowClient
	snapshot     TowerSnapshot
	stateDir     string
	subscribers  map[chan TowerSnapshot]struct{}
	notifiedEda  map[string]bool
	notifiedRec  map[string]bool
	notifiedDone map[string]bool
}

// NewManager initializes a Manager with API/MLflow clients and loads persisted skyline history.
func NewManager(cfg config.TowerConfig, stateDir string) *Manager {
	m := &Manager{
		cfg:          cfg,
		nf:           client.NewNeuralForgeClient(cfg.BaseControlURL()),
		mlf:          client.NewMLflowClient(cfg.BaseMLflowURL()),
		stateDir:     stateDir,
		subscribers:  make(map[chan TowerSnapshot]struct{}),
		notifiedEda:  make(map[string]bool),
		notifiedRec:  make(map[string]bool),
		notifiedDone: make(map[string]bool),
		snapshot: TowerSnapshot{
			DiscreteMode:      cfg.DiscreteMode,
			SoundEnabled:      cfg.SoundEnabled,
			DemoButtonVisible: cfg.ShowDemoButton(),
		},
	}
	m.loadPersisted()
	return m
}

// Subscribe returns a buffered channel receiving TowerSnapshot updates.
func (m *Manager) Subscribe() chan TowerSnapshot {
	ch := make(chan TowerSnapshot, 8)
	m.mu.Lock()
	m.subscribers[ch] = struct{}{}
	snap := m.snapshot
	m.mu.Unlock()
	ch <- snap
	return ch
}

// Unsubscribe removes a subscriber channel.
func (m *Manager) Unsubscribe(ch chan TowerSnapshot) {
	m.mu.Lock()
	delete(m.subscribers, ch)
	m.mu.Unlock()
	close(ch)
}

func (m *Manager) broadcastLocked() {
	m.snapshot.Sequence++
	snap := m.snapshot
	for ch := range m.subscribers {
		select {
		case ch <- snap:
		default:
		}
	}
}

// Snapshot returns a copy of the latest TowerSnapshot.
func (m *Manager) Snapshot() TowerSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.snapshot
}

// UpdateConfig applies new TowerConfig settings and refreshes clients.
func (m *Manager) UpdateConfig(cfg config.TowerConfig) {
	m.mu.Lock()
	m.cfg = cfg
	m.nf.SetBaseURL(cfg.BaseControlURL())
	m.mlf.SetBaseURL(cfg.BaseMLflowURL())
	m.snapshot.DiscreteMode = cfg.DiscreteMode
	m.snapshot.SoundEnabled = cfg.SoundEnabled
	m.snapshot.DemoButtonVisible = cfg.ShowDemoButton()
	m.broadcastLocked()
	m.mu.Unlock()
}

// TriggerOrderTruck activates the visual truck animation for a newly submitted study.
func (m *Manager) TriggerOrderTruck(studyID, studyName, taskType, origin string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b := BuildingSnapshot{
		StudyID:     studyID,
		StudyName:   nonEmpty(studyName, "new_training"),
		TaskType:    normalizeTask(taskType),
		Phase:       PhaseQueued,
		TotalTrials: 1,
		TotalEpochs: 1,
		OrderTruck: TruckState{
			Active:   true,
			Origin:   nonEmpty(origin, "vscode"),
			Progress: 0.05,
			Label:    nonEmpty(studyName, studyID[:min(8, len(studyID))]),
		},
		UpdatedAt: time.Now(),
	}
	m.upsertBuildingLocked(b)
	m.broadcastLocked()
	m.persistLocked()
}

// WatchStudy registers an existing studyID on the building district.
func (m *Manager) WatchStudy(studyID string) {
	if strings.TrimSpace(studyID) == "" {
		return
	}
	m.mu.Lock()
	for i, b := range m.snapshot.Buildings {
		if b.StudyID == studyID {
			m.snapshot.ActiveIdx = i
			m.broadcastLocked()
			m.mu.Unlock()
			return
		}
	}
	m.snapshot.Buildings = append(m.snapshot.Buildings, BuildingSnapshot{
		StudyID:     studyID,
		StudyName:   studyID[:min(8, len(studyID))],
		TaskType:    "detect",
		Phase:       PhaseQueued,
		TotalTrials: 1,
		TotalEpochs: 1,
		UpdatedAt:   time.Now(),
	})
	m.snapshot.ActiveIdx = len(m.snapshot.Buildings) - 1
	m.broadcastLocked()
	m.persistLocked()
	m.mu.Unlock()
}

// RefreshOnce polls cluster health, active studies, and MLflow artifacts.
func (m *Manager) RefreshOnce(ctx context.Context) {
	hCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	health, hErr := m.nf.GetHealth(hCtx)
	cancel()

	m.mu.Lock()
	if hErr != nil {
		m.snapshot.ClusterHealth = ClusterHealth{Online: false, RedisConnected: false, Message: hErr.Error()}
	} else {
		m.snapshot.ClusterHealth = ClusterHealth{
			Online:         true,
			RedisConnected: strings.EqualFold(health.Redis, "connected"),
			Message:        health.Message,
			Clients:        health.RedisMetrics.ConnectedClients,
		}
	}
	buildings := make([]BuildingSnapshot, len(m.snapshot.Buildings))
	copy(buildings, m.snapshot.Buildings)
	m.mu.Unlock()

	for _, b := range buildings {
		if b.Phase == PhaseCompleted || b.Phase == PhaseFailed || strings.HasPrefix(b.StudyID, "demo-") {
			continue
		}
		sCtx, sCancel := context.WithTimeout(ctx, 6*time.Second)
		st, err := m.nf.GetStudy(sCtx, b.StudyID)
		sCancel()
		if err != nil {
			continue
		}
		updated := m.mergeStudy(ctx, b, st)
		m.mu.Lock()
		m.upsertBuildingLocked(updated)
		m.broadcastLocked()
		m.persistLocked()
		m.mu.Unlock()
	}

	m.mu.Lock()
	m.broadcastLocked()
	m.mu.Unlock()
}

func (m *Manager) mergeStudy(ctx context.Context, prev BuildingSnapshot, st client.StudyResponse) BuildingSnapshot {
	b := prev
	b.UpdatedAt = time.Now()
	if st.Config.Sweeper.StudyName != "" {
		b.StudyName = st.Config.Sweeper.StudyName
	}
	if t := st.Config.Task; t != "" {
		b.TaskType = normalizeTask(t)
	} else if st.Config.Style != "" {
		b.TaskType = normalizeTask(st.Config.Style)
	}
	if st.Config.Sweeper.NTrials > 0 {
		b.TotalTrials = st.Config.Sweeper.NTrials
	}
	if st.TotalTrials != nil && *st.TotalTrials > 0 {
		b.TotalTrials = *st.TotalTrials
	}
	if st.CompletedTrials != nil && *st.CompletedTrials > b.CompletedTrials {
		b.CompletedTrials = *st.CompletedTrials
	}
	if st.Config.Train.Epochs > 0 {
		b.TotalEpochs = st.Config.Train.Epochs
	}
	if st.ActiveTrial != nil {
		if st.ActiveTrial.TotalEpochs > 0 {
			b.TotalEpochs = st.ActiveTrial.TotalEpochs
		}
		b.ActiveEpoch = st.ActiveTrial.CurrentEpoch
		if st.ActiveTrial.Details.WorkerHostname != "" {
			b.WorkerHost = st.ActiveTrial.Details.WorkerHostname
		} else if st.ActiveTrial.Invoker != "" {
			b.WorkerHost = st.ActiveTrial.Invoker
		}
	}
	if st.CurrentEpoch != nil && *st.CurrentEpoch > b.ActiveEpoch {
		b.ActiveEpoch = *st.CurrentEpoch
	}
	if b.WorkerHost == "" && st.ActiveWorker != "" {
		b.WorkerHost = st.ActiveWorker
	}

	// Detect trial transition accurately using ActiveTrial.TrialID (not just MLflowRunID,
	// because Control Server may expose a prior study's MLflowRunID before the new trial creates its own run).
	newTrialID := ""
	if st.ActiveTrial != nil {
		newTrialID = st.ActiveTrial.TrialID
	}
	trialChanged := newTrialID != "" && prev.ActiveTrialID != "" && newTrialID != prev.ActiveTrialID
	runChangedWithoutTrialID := newTrialID == "" && prev.ActiveTrialID == "" && st.MLflowRunID != "" && prev.MLflowRunID != "" && st.MLflowRunID != prev.MLflowRunID
	if trialChanged || runChangedWithoutTrialID {
		if b.CompletedTrials+1 < max(1, b.TotalTrials) {
			b.CompletedTrials++
		}
		b.ActiveEpoch = 0
		b.Artifacts = ArtifactsMap{}
	} else if st.MLflowRunID != "" && prev.MLflowRunID != "" && st.MLflowRunID != prev.MLflowRunID {
		// Same trial just initialized its real MLflow run: clear stale artifacts without advancing floor.
		b.Artifacts = ArtifactsMap{}
	}
	if newTrialID != "" {
		b.ActiveTrialID = newTrialID
	}

	b.MLflowURL = nonEmpty(st.MLflowURL, b.MLflowURL)
	b.MLflowRunID = nonEmpty(st.MLflowRunID, b.MLflowRunID)
	b.MLflowExpID = nonEmpty(st.MLflowExperimentID, b.MLflowExpID)
	if msg := ExtractErrorMessage(st.ErrorData); msg != "" {
		b.ErrorMessage = msg
	}

	if st.RealMetrics != nil {
		b.VRAMPercent = st.RealMetrics["system/gpu_0_memory_usage_percentage"]
		b.GPUPowerWatts = st.RealMetrics["system/gpu_0_power_usage_watts"]
		trLoss, valLoss := extractLosses(st.RealMetrics)
		if b.ActiveEpoch == 0 && (trLoss > 0 || valLoss > 0 || st.RealMetrics["lr/pg0"] > 0) && b.TotalEpochs > 0 {
			b.ActiveEpoch = 1
		}
		if b.ActiveEpoch > 0 && (trLoss > 0 || valLoss > 0) {
			if len(b.LossHistory) == 0 || b.LossHistory[len(b.LossHistory)-1].Epoch != b.ActiveEpoch {
				b.LossHistory = append(b.LossHistory, LossPoint{Epoch: b.ActiveEpoch, TrainLoss: trLoss, ValLoss: valLoss})
			}
		}
		b.OverfittingAlert = DetectOverfitting(b.LossHistory)
	}

	best := extractBestValue(st)
	if best > b.BestValue {
		b.BestValue = best
	}
	if b.PreviousRecord == 0 && b.MLflowExpID != "" {
		b.PreviousRecord = m.mlf.GetHistoricalBest(ctx, b.MLflowExpID, b.MLflowRunID)
	}
	if b.PreviousRecord > 0 && b.BestValue > b.PreviousRecord {
		b.NewRecord = true
		if !m.notifiedRec[b.StudyID] {
			m.notifiedRec[b.StudyID] = true
			wpokemon.NotifyAsync(m.cfg.WpokemonHookURL, wpokemon.EventPayload{
				Event: "NEW_RECORD", StudyID: b.StudyID, StudyName: b.StudyName, Value: b.BestValue,
			})
		}
	}

	// Fetch MLflow artifacts & live epoch step when run ID is known.
	if b.MLflowRunID != "" {
		if ep := m.mlf.GetLatestEpoch(ctx, b.MLflowRunID); ep > b.ActiveEpoch {
			if b.TotalEpochs > 0 && ep > b.TotalEpochs {
				ep = b.TotalEpochs
			}
			b.ActiveEpoch = ep
		}
		b.Artifacts = m.fetchArtifacts(ctx, b.MLflowRunID, b.Artifacts)
		if b.Artifacts.EdaJSON != "" && b.EdaVerdict == "" {
			if txt, err := m.mlf.FetchArtifactText(ctx, b.MLflowRunID, b.Artifacts.EdaJSON); err == nil {
				b.EdaVerdict = ParseEdaVerdict(txt)
				if b.EdaVerdict != "" && !m.notifiedEda[b.StudyID] {
					m.notifiedEda[b.StudyID] = true
					wpokemon.NotifyAsync(m.cfg.WpokemonHookURL, wpokemon.EventPayload{
						Event: "EDA_" + strings.ReplaceAll(b.EdaVerdict, " ", "_"), StudyID: b.StudyID, StudyName: b.StudyName,
					})
				}
			}
		}
	}

	b.Phase = resolvePhase(st, b)
	if b.Phase == PhaseCompleted && b.TotalTrials > 0 && b.CompletedTrials < b.TotalTrials {
		b.CompletedTrials = b.TotalTrials
	}
	if b.Phase != PhaseQueued {
		b.OrderTruck.Active = false
	}
	metricLabel := MetricLabelForTask(b.TaskType, st.Config.Sweeper.Fitness)
	liveScore := extractLiveMetricScore(st.RealMetrics)
	b.Floors = buildFloors(b, prev.Floors, metricLabel, liveScore)
	if b.MLflowExpID != "" {
		if runs := m.mlf.GetStudyTrialRuns(ctx, b.MLflowExpID, b.StudyName); len(runs) > 0 {
			for i := range b.Floors {
				if i < len(runs) && (b.Floors[i].RunID == "" || b.Floors[i].RunID == runs[i].RunID) && b.Floors[i].Phase != PhaseQueued {
					r := runs[i]
					if r.RunID != "" {
						b.Floors[i].RunID = r.RunID
					}
					if r.Score > 0 {
						b.Floors[i].Score = r.Score
					}
					if r.Status == "FAILED" || r.Status == "KILLED" {
						b.Floors[i].Phase = PhaseFailed
						if r.ErrorMsg != "" {
							b.Floors[i].ErrorMsg = ExtractErrorMessage(r.ErrorMsg)
						}
						cat, _ := ClassifyError(b.Floors[i].ErrorMsg)
						b.Floors[i].ErrorCategory = cat
					}
				}
			}
		}
	}
	for i := range b.Floors {
		if b.Floors[i].RunID != "" {
			if b.Floors[i].Score == 0 || b.Floors[i].Phase == PhaseFailed {
				runStatus, runScore, runErr := m.mlf.GetRunMetricsAndStatus(ctx, b.Floors[i].RunID)
				if runScore > 0 {
					b.Floors[i].Score = runScore
				}
				if runStatus == "FAILED" || runStatus == "KILLED" {
					b.Floors[i].Phase = PhaseFailed
					if runErr != "" {
						b.Floors[i].ErrorMsg = ExtractErrorMessage(runErr)
					}
					cat, _ := ClassifyError(b.Floors[i].ErrorMsg)
					b.Floors[i].ErrorCategory = cat
				}
			}
			if b.Floors[i].Artifacts.TrainReportPDF == "" || b.Floors[i].Artifacts.EdaPDF == "" {
				b.Floors[i].Artifacts = m.fetchArtifacts(ctx, b.Floors[i].RunID, b.Floors[i].Artifacts)
				b.Floors[i].Synced = b.Floors[i].Artifacts.TrainReportPDF != ""
			}
		}
	}
	if b.MLflowURL == "" && b.MLflowExpID != "" && b.MLflowRunID != "" {
		b.MLflowURL = fmt.Sprintf("%s/#/experiments/%s/runs/%s", m.cfg.BaseMLflowURL(), b.MLflowExpID, b.MLflowRunID)
	}
	markChampionFloor(b.Floors)

	if b.Phase == PhaseCompleted && !m.notifiedDone[b.StudyID] {
		m.notifiedDone[b.StudyID] = true
		b.MLflowVan = VanState{Active: false, Progress: 1.0}
		m.recordSkylineLocked(b)
		wpokemon.NotifyAsync(m.cfg.WpokemonHookURL, wpokemon.EventPayload{
			Event: "COMPLETED", StudyID: b.StudyID, StudyName: b.StudyName, Value: b.BestValue,
		})
	}
	return b
}

func (m *Manager) fetchArtifacts(ctx context.Context, runID string, cur ArtifactsMap) ArtifactsMap {
	out := cur
	if files, err := m.mlf.ListRunArtifacts(ctx, runID, "extras/report"); err == nil {
		for _, f := range files {
			if f.IsDir {
				continue
			}
			base := filepath.Base(f.Path)
			switch {
			case base == "eda.pdf":
				out.EdaPDF = f.Path
			case base == "eda.html":
				out.EdaHTML = f.Path
			case base == "eda.docx":
				out.EdaDOCX = f.Path
			case base == "eda.json":
				out.EdaJSON = f.Path
			case base == "eda_suggested_config.yaml":
				out.EdaSuggestedYAML = f.Path
			case base == "clean_dataset.py":
				out.CleanDatasetPy = f.Path
			case base == "config_train.yaml":
				out.ConfigTrainYAML = f.Path
			case base == "report.html":
				out.TrainReportHTML = f.Path
			case strings.HasSuffix(base, "_report.pdf"):
				out.TrainReportPDF = f.Path
			case strings.HasSuffix(base, "_report.docx"):
				out.TrainReportDOCX = f.Path
			}
		}
	}
	if exFiles, err := m.mlf.ListRunArtifacts(ctx, runID, "extras/inference_examples"); err == nil {
		var list []string
		for _, f := range exFiles {
			if !f.IsDir && strings.HasSuffix(f.Path, ".py") {
				list = append(list, f.Path)
			}
		}
		if len(list) > 0 {
			out.InferenceExamples = list
		}
	}
	return out
}

// DetectOverfitting returns true when valLoss rises while trainLoss falls over >= 3 consecutive epochs.
func DetectOverfitting(points []LossPoint) bool {
	if len(points) < 3 {
		return false
	}
	n := len(points)
	a, b, c := points[n-3], points[n-2], points[n-1]
	return c.TrainLoss < b.TrainLoss && b.TrainLoss < a.TrainLoss &&
		c.ValLoss > b.ValLoss && b.ValLoss > a.ValLoss
}

// ParseEdaVerdict extracts the readiness verdict string from eda.json text.
func ParseEdaVerdict(raw string) string {
	var parsed map[string]any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return ""
	}
	if v, ok := parsed["verdict"].(string); ok && v != "" {
		return v
	}
	for _, key := range []string{"readiness", "readiness_audit"} {
		if audit, ok := parsed[key].(map[string]any); ok {
			if v, ok := audit["verdict"].(string); ok && v != "" {
				return v
			}
		}
	}
	return ""
}

func resolvePhase(st client.StudyResponse, b BuildingSnapshot) Phase {
	upper := strings.ToUpper(st.State)
	cfgStatus := strings.ToUpper(st.Config.Status)
	if upper == "FAILED" || upper == "FAILURE" || upper == "REVOKED" || cfgStatus == "FAILED" {
		return PhaseFailed
	}
	studyDone := cfgStatus == "COMPLETED" || upper == "COMPLETED" ||
		((upper == "SUCCESS" || st.Ready) && (b.TotalTrials <= 1 || b.CompletedTrials >= b.TotalTrials))
	if st.ActiveTrial == nil && studyDone {
		return PhaseCompleted
	}
	if upper == "PENDING" || upper == "QUEUED" {
		return PhaseQueued
	}
	if b.TotalEpochs > 0 && b.ActiveEpoch >= b.TotalEpochs {
		if b.Artifacts.TrainReportPDF != "" {
			return PhaseReporting
		}
		return PhaseForensics
	}
	if b.ActiveEpoch == 0 && b.MLflowRunID != "" && b.Artifacts.EdaPDF == "" {
		return PhaseEDA
	}
	if b.ActiveEpoch > 0 || upper == "STARTED" || upper == "RUNNING" {
		return PhaseTraining
	}
	return PhaseQueued
}

func buildFloors(b BuildingSnapshot, prevFloors []FloorState, metricLabel string, liveScore float64) []FloorState {
	total := max(1, b.TotalTrials)
	floors := make([]FloorState, total)
	for i := 0; i < total; i++ {
		var prev FloorState
		if i < len(prevFloors) {
			prev = prevFloors[i]
		}
		fl := FloorState{
			TrialNumber:   i + 1,
			TotalEpochs:   max(1, b.TotalEpochs),
			MetricLabel:   nonEmpty(prev.MetricLabel, metricLabel),
			Score:         prev.Score,
			RunID:         prev.RunID,
			Artifacts:     prev.Artifacts,
			ErrorCategory: prev.ErrorCategory,
			ErrorMsg:      prev.ErrorMsg,
		}
		switch {
		case prev.Phase == PhaseFailed:
			fl.Phase = PhaseFailed
			fl.Epoch = prev.Epoch
			if fl.ErrorCategory == "" {
				cat, _ := ClassifyError(fl.ErrorMsg)
				fl.ErrorCategory = cat
			}
		case b.Phase == PhaseCompleted || i < b.CompletedTrials:
			fl.Phase = PhaseCompleted
			fl.Epoch = fl.TotalEpochs
			if fl.Score == 0 && total == 1 {
				fl.Score = b.BestValue
			}
			if fl.RunID == "" {
				fl.RunID = b.MLflowRunID
				fl.Artifacts = b.Artifacts
			}
			fl.Synced = fl.Artifacts.TrainReportPDF != ""
		case i == b.CompletedTrials:
			fl.Phase = b.Phase
			fl.Epoch = b.ActiveEpoch
			if liveScore > 0 {
				fl.Score = liveScore
			} else if b.Phase == PhaseCompleted && fl.Score == 0 {
				fl.Score = b.BestValue
			}
			if b.MLflowRunID != "" {
				fl.RunID = b.MLflowRunID
				fl.Artifacts = b.Artifacts
			}
			if b.Phase == PhaseFailed {
				fl.ErrorMsg = nonEmpty(fl.ErrorMsg, b.ErrorMessage)
				cat, _ := ClassifyError(fl.ErrorMsg)
				fl.ErrorCategory = cat
			}
		default:
			fl.Phase = PhaseQueued
		}
		floors[i] = fl
	}
	markChampionFloor(floors)
	return floors
}

func markChampionFloor(floors []FloorState) {
	bestScore := 0.0
	bestIdx := -1
	for i := range floors {
		floors[i].IsChampion = false
		if floors[i].Phase == PhaseFailed {
			continue
		}
		if floors[i].Score > bestScore {
			bestScore = floors[i].Score
			bestIdx = i
		}
	}
	if bestIdx >= 0 {
		floors[bestIdx].IsChampion = true
	}
}

func extractLiveMetricScore(m map[string]float64) float64 {
	if m == nil {
		return 0
	}
	for _, k := range []string{"metrics/mAP50-95(B)", "metrics/mAP50-95B", "metrics/mAP50(B)", "metrics/mAP50B", "metrics/mAP50(M)", "metrics/mAP50M", "metrics/accuracy_top1", "fitness"} {
		if v := m[k]; v > 0 {
			return v
		}
	}
	return 0
}

func extractLosses(m map[string]float64) (float64, float64) {
	tr := m["train/box_loss"] + m["train/cls_loss"] + m["train/loss"]
	val := m["val/box_loss"] + m["val/cls_loss"] + m["val/loss"]
	return tr, val
}

func extractBestValue(st client.StudyResponse) float64 {
	if st.ResultsData != nil {
		if st.ResultsData.BestValue > 0 {
			return st.ResultsData.BestValue
		}
		if st.ResultsData.Fitness > 0 {
			return st.ResultsData.Fitness
		}
	}
	if st.Result != nil && st.Result.BestValue > 0 {
		return st.Result.BestValue
	}
	if st.RealMetrics != nil {
		for _, k := range []string{"metrics/mAP50-95B", "metrics/mAP50M", "metrics/accuracy_top1", "metrics/mAP50B"} {
			if v := st.RealMetrics[k]; v > 0 {
				return v
			}
		}
	}
	return 0
}

func (m *Manager) upsertBuildingLocked(b BuildingSnapshot) {
	for i := range m.snapshot.Buildings {
		if m.snapshot.Buildings[i].StudyID == b.StudyID {
			m.snapshot.Buildings[i] = b
			return
		}
	}
	m.snapshot.Buildings = append(m.snapshot.Buildings, b)
	m.snapshot.ActiveIdx = len(m.snapshot.Buildings) - 1
}

func (m *Manager) recordSkylineLocked(b BuildingSnapshot) {
	for _, s := range m.snapshot.Skyline {
		if s.StudyID == b.StudyID {
			return
		}
	}
	entry := SkylineEntry{
		StudyID: b.StudyID, StudyName: b.StudyName, TaskType: b.TaskType,
		BestValue: b.BestValue, MLflowURL: b.MLflowURL, MLflowRunID: b.MLflowRunID,
		Artifacts: b.Artifacts, CompletedAt: time.Now(),
	}
	m.snapshot.Skyline = append([]SkylineEntry{entry}, m.snapshot.Skyline...)
	if len(m.snapshot.Skyline) > 8 {
		m.snapshot.Skyline = m.snapshot.Skyline[:8]
	}
}

func (m *Manager) persistLocked() {
	if m.stateDir == "" {
		return
	}
	_ = os.MkdirAll(m.stateDir, 0o700)
	if raw, err := json.MarshalIndent(m.snapshot.Skyline, "", "  "); err == nil {
		_ = os.WriteFile(filepath.Join(m.stateDir, "history.json"), raw, 0o600)
	}
	if raw, err := json.MarshalIndent(m.snapshot.Buildings, "", "  "); err == nil {
		_ = os.WriteFile(filepath.Join(m.stateDir, "state.json"), raw, 0o600)
	}
}

func (m *Manager) loadPersisted() {
	if m.stateDir == "" {
		return
	}
	if raw, err := os.ReadFile(filepath.Join(m.stateDir, "history.json")); err == nil {
		var sky []SkylineEntry
		if json.Unmarshal(raw, &sky) == nil {
			m.snapshot.Skyline = sky
		}
	}
	// Do not restore old completed/stale buildings on startup; history lives in MLflow.
	m.snapshot.Buildings = nil
}

func normalizeTask(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "segment", "segmentation":
		return "segment"
	case "classify", "classification":
		return "classify"
	default:
		return "detect"
	}
}

func nonEmpty(v, fallback string) string {
	if strings.TrimSpace(v) != "" {
		return v
	}
	return fallback
}
