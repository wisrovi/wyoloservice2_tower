package state

import "testing"

// TestOverlayPreferencesToggleDiscretePersists validates that toggling
// Compact Pill Mode (DiscreteMode) is preserved when subsequent daemon
// WebSocket snapshots arrive with DiscreteMode=false.
// Previously, every daemon snapshot overwrite reset DiscreteMode back to false,
// causing the collapsed pill to uncollapse on its own after ~1 second.
func TestOverlayPreferencesToggleDiscretePersists(t *testing.T) {
	var prefs OverlayPreferences
	snap := TowerSnapshot{DiscreteMode: false}

	// User clicks "Compact Pill Mode" to collapse the overlay.
	snap.DiscreteMode = prefs.ToggleDiscrete(snap.DiscreteMode)
	if !snap.DiscreteMode {
		t.Fatalf("expected DiscreteMode=true after ToggleDiscrete, got false")
	}

	// Daemon pushes a fresh snapshot with DiscreteMode=false.
	incoming := TowerSnapshot{DiscreteMode: false}
	prefs.Apply(&incoming)
	if !incoming.DiscreteMode {
		t.Fatalf("expected DiscreteMode=true to persist across daemon snapshot updates, got false")
	}

	// User clicks the compact pill to expand back to the full overlay.
	snap.DiscreteMode = prefs.ToggleDiscrete(incoming.DiscreteMode)
	if snap.DiscreteMode {
		t.Fatalf("expected DiscreteMode=false after expanding, got true")
	}

	// Subsequent daemon snapshot with DiscreteMode=true should not override explicit user expand.
	incoming2 := TowerSnapshot{DiscreteMode: true}
	prefs.Apply(&incoming2)
	if incoming2.DiscreteMode {
		t.Fatalf("expected DiscreteMode=false to persist after explicit user expand, got true")
	}
}

// TestOverlayPreferencesSelectBuildingPersists validates that selecting a
// specific building study in the overlay preserves the user's ActiveIdx selection
// across subsequent WebSocket snapshot updates, even if the daemon reports a
// different ActiveIdx or reorders buildings.
func TestOverlayPreferencesSelectBuildingPersists(t *testing.T) {
	var prefs OverlayPreferences
	buildings := []BuildingSnapshot{
		{StudyID: "study-a", StudyName: "A"},
		{StudyID: "study-b", StudyName: "B"},
	}

	// User switches to study-a (index 0).
	prefs.SelectBuilding(buildings, 0)

	// Daemon pushes an update with ActiveIdx=1 and reordered buildings.
	incoming := TowerSnapshot{
		ActiveIdx: 1,
		Buildings: []BuildingSnapshot{
			{StudyID: "study-b", StudyName: "B"},
			{StudyID: "study-a", StudyName: "A"},
		},
	}
	prefs.Apply(&incoming)

	if incoming.ActiveIdx != 1 || incoming.Buildings[incoming.ActiveIdx].StudyID != "study-a" {
		t.Fatalf("expected ActiveIdx to track study-a (index 1), got %d", incoming.ActiveIdx)
	}
}
