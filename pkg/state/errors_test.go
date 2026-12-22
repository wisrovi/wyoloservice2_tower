package state

import "testing"

// TestClassifyErrorCategories validates that raw worker/CUDA/Optuna error strings
// map to the expected construction-metaphor category and banner label.
func TestClassifyErrorCategories(t *testing.T) {
	cases := []struct {
		msg          string
		wantCategory string
		wantLabel    string
	}{
		{"RuntimeError: CUDA out of memory. Tried to allocate 2.00 GiB", ErrCatVRAM, "Sobrecarga (VRAM)"},
		{"FileNotFoundError: dataset/images/train has no labels found", ErrCatData, "Cristales rotos (Datos)"},
		{"ValueError: loss became NaN at epoch 3", ErrCatNaN, "Estructura (NaN)"},
		{"celery.exceptions.TaskRevokedError: task revoked after timeout", ErrCatTimeout, "Obra Precintada"},
		{"yaml.scanner.ScannerError: invalid config key in train.yaml", ErrCatConfig, "Error de Planos"},
		{"Unexpected subprocess exit code 137", ErrCatGeneric, "Error de Obra"},
	}

	for _, tc := range cases {
		cat, lbl := ClassifyError(tc.msg)
		if cat != tc.wantCategory || lbl != tc.wantLabel {
			t.Fatalf("ClassifyError(%q) = (%q, %q), want (%q, %q)", tc.msg, cat, lbl, tc.wantCategory, tc.wantLabel)
		}
	}
}

// TestBuildFloorsPreservesPerTrialScoresAndFailures validates that each trial floor
// keeps its own RunID, individual metric score, failure classification, and that
// only the highest-scoring non-failed floor is marked as the VIP champion.
func TestBuildFloorsPreservesPerTrialScoresAndFailures(t *testing.T) {
	prevFloors := []FloorState{
		{
			TrialNumber: 1,
			Phase:       PhaseCompleted,
			Epoch:       10,
			TotalEpochs: 10,
			Score:       0.72,
			MetricLabel: "mAP",
			RunID:       "run-1",
			Artifacts:   ArtifactsMap{TrainReportPDF: "extras/report/t1.pdf"},
		},
		{
			TrialNumber:   2,
			Phase:         PhaseFailed,
			Epoch:         3,
			TotalEpochs:   10,
			Score:         0.0,
			MetricLabel:   "mAP",
			RunID:         "run-2",
			ErrorCategory: ErrCatVRAM,
			ErrorMsg:      "CUDA out of memory",
		},
	}

	b := BuildingSnapshot{
		TotalTrials:     3,
		CompletedTrials: 2,
		TotalEpochs:     10,
		ActiveEpoch:     6,
		BestValue:       0.86,
		Phase:           PhaseTraining,
		MLflowRunID:     "run-3",
		Artifacts:       ArtifactsMap{EdaPDF: "extras/report/eda.pdf"},
	}

	floors := buildFloors(b, prevFloors, "mAP", 0.86)
	if len(floors) != 3 {
		t.Fatalf("expected 3 floors, got %d", len(floors))
	}
	if floors[0].Score != 0.72 || floors[0].RunID != "run-1" {
		t.Fatalf("floor 1 should keep its own score/runID, got %+v", floors[0])
	}
	if floors[1].Phase != PhaseFailed || floors[1].ErrorCategory != ErrCatVRAM {
		t.Fatalf("floor 2 should remain FAILED with ErrCatVRAM, got %+v", floors[1])
	}
	if floors[2].Phase != PhaseTraining || floors[2].Score != 0.86 || floors[2].RunID != "run-3" {
		t.Fatalf("floor 3 should reflect live training run-3 score=0.86, got %+v", floors[2])
	}
	if !floors[2].IsChampion || floors[0].IsChampion || floors[1].IsChampion {
		t.Fatalf("only floor 3 (score 0.86) should be VIP champion, got [%v, %v, %v]",
			floors[0].IsChampion, floors[1].IsChampion, floors[2].IsChampion)
	}
}
