package state

import (
	"testing"

	"wyoloservice2_tower/pkg/config"
)

// TestDemoStepProgressionAndReset verifies the 7-trial x 10-epoch interactive emulator:
// QUEUED -> EDA -> Trial 1..3 -> Trial 4 failure at epoch 6 -> Trial 5..7 -> FORENSICS -> REPORTING -> COMPLETED -> reset.
func TestDemoStepProgressionAndReset(t *testing.T) {
	mgr := NewManager(config.DefaultConfig(), t.TempDir())

	snap := mgr.StepDemo("")
	if !snap.DemoActive || len(snap.Buildings) != 1 || snap.Buildings[0].Phase != PhaseQueued {
		t.Fatalf("expected QUEUED on step 1, got %+v", snap.Buildings)
	}
	if snap.DemoButtonVisible {
		t.Fatalf("expected DemoButtonVisible default false")
	}
	show := true
	cfgOn := config.DefaultConfig()
	cfgOn.DemoButtonVisible = &show
	mgr.UpdateConfig(cfgOn)
	if !mgr.Snapshot().DemoButtonVisible {
		t.Fatalf("expected DemoButtonVisible true when enabled in config")
	}

	snap = mgr.StepDemo("")
	if snap.Buildings[0].Phase != PhaseEDA {
		t.Fatalf("expected EDA on step 2, got %s", snap.Buildings[0].Phase)
	}

	// Jump floor by floor through Trial 1..3 to Trial 4 failure.
	for i := 0; i < 6; i++ {
		snap = mgr.StepDemo("floor")
	}
	// Step until Trial 4 fails.
	for snap.DemoActive && snap.Buildings[0].Phase != PhaseFailed {
		snap = mgr.StepDemo("floor")
	}
	if snap.Buildings[0].Phase != PhaseFailed || snap.Buildings[0].Floors[3].ErrorCategory != ErrCatData {
		t.Fatalf("expected Trial 4 data failure, got phase=%s floor4=%+v", snap.Buildings[0].Phase, snap.Buildings[0].Floors[3])
	}

	// Next single click after failure must jump straight to Trial 5 Epoch 1.
	snap = mgr.StepDemo("")
	if snap.Buildings[0].Phase != PhaseTraining || snap.Buildings[0].CompletedTrials != 4 || snap.Buildings[0].ActiveEpoch != 1 {
		t.Fatalf("expected Trial 5 Epoch 1 after failure, got completed=%d epoch=%d phase=%s",
			snap.Buildings[0].CompletedTrials, snap.Buildings[0].ActiveEpoch, snap.Buildings[0].Phase)
	}

	// Jump to completion.
	for snap.DemoActive && snap.Buildings[0].Phase != PhaseCompleted {
		snap = mgr.StepDemo("floor")
	}
	if snap.Buildings[0].Phase != PhaseCompleted || snap.Buildings[0].CompletedTrials != 7 || len(snap.Buildings[0].Floors) != 7 {
		t.Fatalf("expected COMPLETED with 7 floors, got %+v", snap.Buildings[0])
	}
	if len(snap.Skyline) != 0 {
		t.Fatalf("demo must never pollute skyline history, got %d entries", len(snap.Skyline))
	}

	// One more step or ResetDemo clears the sandbox cleanly.
	snap = mgr.ResetDemo()
	if snap.DemoActive || len(snap.Buildings) != 0 {
		t.Fatalf("expected clean reset, got active=%v buildings=%d", snap.DemoActive, len(snap.Buildings))
	}
}
