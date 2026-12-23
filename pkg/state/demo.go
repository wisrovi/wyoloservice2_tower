package state

import (
	"fmt"
	"time"
)

// DemoStudyID identifies the in-memory 7x10 sandbox building.
const DemoStudyID = "demo-sandbox-7x10"

const (
	demoTotalTrials = 7
	demoTotalEpochs = 10
	demoFailTrial   = 4
	demoFailEpoch   = 6
)

// StepDemo advances the 7-trial x 10-epoch interactive sandbox building by one step,
// or jumps to the next floor/phase boundary when jump == "floor".
func (m *Manager) StepDemo(jump string) TowerSnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()

	maxStep := 2 + demoTotalTrials*demoTotalEpochs + 3 // 1:QUEUED, 2:EDA, 3..72:7x10, 73:FORENSICS, 74:REPORTING, 75:COMPLETED
	step := m.snapshot.DemoStep

	if jump == "floor" && m.snapshot.DemoActive {
		step = nextDemoFloorStep(step)
	} else {
		step++
		// Right after Trial 4 fails at Epoch 6, advance straight to Trial 5 Epoch 1 on next click.
		failStep := 3 + (demoFailTrial-1)*demoTotalEpochs + (demoFailEpoch - 1)
		if step > failStep && step <= 2+demoFailTrial*demoTotalEpochs {
			step = 3 + demoFailTrial*demoTotalEpochs
		}
	}

	if step > maxStep {
		m.resetDemoLocked()
		m.broadcastLocked()
		return m.snapshot
	}

	b, label := buildDemoBuilding(step)
	m.snapshot.DemoActive = true
	m.snapshot.DemoStep = step
	m.snapshot.DemoLabel = label
	m.upsertBuildingLocked(b)
	m.broadcastLocked()
	return m.snapshot
}

// ResetDemo removes the in-memory sandbox building without affecting real studies or skyline history.
func (m *Manager) ResetDemo() TowerSnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.resetDemoLocked()
	m.broadcastLocked()
	return m.snapshot
}

func (m *Manager) resetDemoLocked() {
	m.snapshot.DemoActive = false
	m.snapshot.DemoStep = 0
	m.snapshot.DemoLabel = ""
	filtered := m.snapshot.Buildings[:0]
	for _, b := range m.snapshot.Buildings {
		if b.StudyID != DemoStudyID {
			filtered = append(filtered, b)
		}
	}
	m.snapshot.Buildings = filtered
	if m.snapshot.ActiveIdx >= len(m.snapshot.Buildings) {
		m.snapshot.ActiveIdx = max(0, len(m.snapshot.Buildings)-1)
	}
}

func nextDemoFloorStep(cur int) int {
	switch {
	case cur <= 0:
		return 1
	case cur == 1:
		return 2
	case cur == 2:
		return 3
	case cur >= 3 && cur <= 2+demoTotalTrials*demoTotalEpochs:
		idx := cur - 3
		trial := idx/demoTotalEpochs + 1
		epoch := idx%demoTotalEpochs + 1
		if trial == demoFailTrial {
			if epoch < demoFailEpoch {
				return 3 + (trial-1)*demoTotalEpochs + (demoFailEpoch - 1)
			}
			return 3 + trial*demoTotalEpochs
		}
		if epoch < demoTotalEpochs {
			return 3 + (trial-1)*demoTotalEpochs + (demoTotalEpochs - 1)
		}
		return 3 + trial*demoTotalEpochs
	default:
		return cur + 1
	}
}

func buildDemoBuilding(step int) (BuildingSnapshot, string) {
	trialTargets := []float64{0.44, 0.57, 0.68, 0.39, 0.74, 0.86, 0.91}
	prevRecord := 0.78

	b := BuildingSnapshot{
		StudyID:        DemoStudyID,
		StudyName:      "[DEMO] sandbox_7x10",
		TaskType:       "detect",
		WorkerHost:     "sandbox-sim",
		TotalTrials:    demoTotalTrials,
		TotalEpochs:    demoTotalEpochs,
		PreviousRecord: prevRecord,
		EdaVerdict:     "APTO CON OBSERVACIONES",
		VRAMPercent:    62.5,
		GPUPowerWatts:  185.0,
		Artifacts: ArtifactsMap{
			EdaPDF:  "extras/report/eda.pdf",
			EdaJSON: "extras/report/eda.json",
		},
		UpdatedAt: time.Now(),
	}

	var label string
	switch {
	case step == 1:
		b.Phase = PhaseQueued
		b.OrderTruck = TruckState{Active: true, Origin: "local", Progress: 0.45, Label: "sandbox_7x10"}
		label = "QUEUED · Camion"
	case step == 2:
		b.Phase = PhaseEDA
		label = "EDA · Excavadora"
	case step >= 3 && step <= 2+demoTotalTrials*demoTotalEpochs:
		idx := step - 3
		trial := idx/demoTotalEpochs + 1
		epoch := idx%demoTotalEpochs + 1
		if trial == demoFailTrial && epoch > demoFailEpoch {
			epoch = demoFailEpoch
		}
		b.CompletedTrials = trial - 1
		b.ActiveEpoch = epoch
		if trial == demoFailTrial && epoch >= demoFailEpoch {
			b.Phase = PhaseFailed
			b.ErrorMessage = "Dataset label mismatch / broken glass in batch 4"
			label = fmt.Sprintf("T%d/7 · FALLO E%d", trial, epoch)
		} else {
			b.Phase = PhaseTraining
			label = fmt.Sprintf("T%d/7 · E%d/10", trial, epoch)
		}
		b.LossHistory = demoLosses(epoch)
	case step == 3+demoTotalTrials*demoTotalEpochs:
		b.Phase = PhaseForensics
		b.CompletedTrials = demoTotalTrials
		b.ActiveEpoch = demoTotalEpochs
		b.LossHistory = demoLosses(demoTotalEpochs)
		label = "FORENSICS · XAI"
	case step == 4+demoTotalTrials*demoTotalEpochs:
		b.Phase = PhaseReporting
		b.CompletedTrials = demoTotalTrials
		b.ActiveEpoch = demoTotalEpochs
		b.MLflowVan = VanState{Active: true, Progress: 0.72}
		b.Artifacts.TrainReportPDF = "extras/report/sandbox_7x10_report.pdf"
		b.LossHistory = demoLosses(demoTotalEpochs)
		label = "REPORTING · PDF"
	default:
		b.Phase = PhaseCompleted
		b.CompletedTrials = demoTotalTrials
		b.ActiveEpoch = demoTotalEpochs
		b.Artifacts.TrainReportPDF = "extras/report/sandbox_7x10_report.pdf"
		b.LossHistory = demoLosses(demoTotalEpochs)
		label = "COMPLETED · 7/7"
	}

	floors := make([]FloorState, demoTotalTrials)
	best := 0.0
	for i := 0; i < demoTotalTrials; i++ {
		trNum := i + 1
		fl := FloorState{
			TrialNumber: trNum,
			TotalEpochs: demoTotalEpochs,
			MetricLabel: "mAP",
			Artifacts:   b.Artifacts,
		}
		curTrial := b.CompletedTrials + 1
		switch {
		case step <= 2:
			fl.Phase = PhaseQueued
		case trNum < curTrial || b.Phase == PhaseCompleted || b.Phase == PhaseForensics || b.Phase == PhaseReporting:
			if trNum == demoFailTrial {
				fl.Phase = PhaseFailed
				fl.Epoch = demoFailEpoch
				fl.Score = trialTargets[i]
				fl.ErrorCategory = ErrCatData
				fl.ErrorMsg = "Dataset label mismatch / broken glass in batch 4"
			} else {
				fl.Phase = PhaseCompleted
				fl.Epoch = demoTotalEpochs
				fl.Score = trialTargets[i]
				fl.Synced = b.Artifacts.TrainReportPDF != ""
				if fl.Score > best {
					best = fl.Score
				}
			}
		case trNum == curTrial:
			fl.Phase = b.Phase
			fl.Epoch = b.ActiveEpoch
			fl.Score = trialTargets[i] * (float64(b.ActiveEpoch) / float64(demoTotalEpochs))
			if b.Phase == PhaseFailed {
				fl.ErrorCategory = ErrCatData
				fl.ErrorMsg = b.ErrorMessage
			} else if fl.Score > best {
				best = fl.Score
			}
		default:
			fl.Phase = PhaseQueued
		}
		floors[i] = fl
	}
	markChampionFloor(floors)
	b.Floors = floors
	b.BestValue = best
	b.NewRecord = best > prevRecord
	return b, label
}

func demoLosses(epoch int) []LossPoint {
	pts := make([]LossPoint, 0, epoch)
	for e := 1; e <= epoch; e++ {
		pts = append(pts, LossPoint{
			Epoch:     e,
			TrainLoss: 1.8 - 0.12*float64(e),
			ValLoss:   2.0 - 0.10*float64(e),
		})
	}
	return pts
}
