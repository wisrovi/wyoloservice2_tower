package state

// OverlayPreferences stores user-driven local UI overrides in the desktop
// overlay so periodic daemon WebSocket snapshots do not clobber them.
type OverlayPreferences struct {
	DiscreteOverride *bool
	SelectedStudyID  string
}

// ToggleDiscrete flips the compact pill mode and records the user's explicit
// preference so subsequent daemon snapshots preserve the collapsed/expanded state.
func (p *OverlayPreferences) ToggleDiscrete(current bool) bool {
	next := !current
	p.DiscreteOverride = &next
	return next
}

// SelectBuilding records the study ID at idx so subsequent daemon snapshots
// keep the same building active even if ActiveIdx changes or studies reorder.
func (p *OverlayPreferences) SelectBuilding(buildings []BuildingSnapshot, idx int) {
	if idx >= 0 && idx < len(buildings) {
		p.SelectedStudyID = buildings[idx].StudyID
	}
}

// Apply reapplies the user's local overrides onto an incoming daemon snapshot.
func (p *OverlayPreferences) Apply(next *TowerSnapshot) {
	if next == nil {
		return
	}
	if p.DiscreteOverride != nil {
		next.DiscreteMode = *p.DiscreteOverride
	}
	if p.SelectedStudyID != "" {
		for i, b := range next.Buildings {
			if b.StudyID == p.SelectedStudyID {
				next.ActiveIdx = i
				break
			}
		}
	}
}
