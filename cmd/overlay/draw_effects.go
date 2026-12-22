package main

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"wyoloservice2_tower/pkg/state"
)

func easeOutCubic(t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	inv := 1.0 - t
	return 1.0 - inv*inv*inv
}

func easeInOutSine(t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return -(math.Cos(math.Pi*t) - 1.0) / 2.0
}

func easeOutBack(t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	const c1 = 1.70158
	const c3 = c1 + 1.0
	u := t - 1.0
	return 1.0 + c3*u*u*u + c1*u*u
}

func sliceVerticalSheet(sheet *ebiten.Image, frame, totalFrames int) (*ebiten.Image, int, int) {
	if sheet == nil || totalFrames <= 0 {
		return nil, 0, 0
	}
	w, h := sheet.Bounds().Dx(), sheet.Bounds().Dy()
	fh := h / totalFrames
	if w <= 0 || fh <= 0 {
		return nil, 0, 0
	}
	idx := frame
	if idx < 0 {
		idx = 0
	}
	if idx >= totalFrames {
		idx = totalFrames - 1
	}
	y0 := idx * fh
	sub := sheet.SubImage(image.Rect(0, y0, w, y0+fh)).(*ebiten.Image)
	return sub, w, fh
}

// drawFoundation3D renders a subtle architectural ground plinth/shadow beneath Floor 1
// so the 3D building sits naturally on the desktop without looking like a stacked container.
func (g *OverlayApp) drawFoundation3D(screen *ebiten.Image, active *state.BuildingSnapshot, bldX, baseY, bldW float32) {
	// Soft ground shadow + slim architectural concrete curb
	fillRoundedRect(screen, bldX-8, baseY+2, bldW+26, 8, 4, color.RGBA{15, 23, 42, 130})
	fillRoundedRect(screen, bldX-4, baseY-2, bldW+18, 6, 3, color.RGBA{51, 65, 85, 210})
	// Concrete crane footing pad on the right
	fillRoundedRect(screen, bldX+bldW-4, baseY-4, 20, 7, 2, color.RGBA{100, 116, 139, 235})
}

// drawContinuousScaffold draws a grounded steel scaffold along the 3D building's sides
// with a subtle isometric catwalk aligned to the active floor slab.
func (g *OverlayApp) drawContinuousScaffold(screen *ebiten.Image, bldX, baseY, activeFloorY, bldW, floorH float32) {
	leftX := bldX + 12
	rightX := bldX + bldW - 12
	topY := activeFloorY + 6
	postCol := color.RGBA{148, 163, 184, 155}
	braceCol := color.RGBA{100, 116, 139, 115}

	vector.StrokeLine(screen, leftX, baseY, leftX, topY, 1.6, postCol, true)
	vector.StrokeLine(screen, rightX, baseY, rightX, topY, 1.6, postCol, true)
	vector.StrokeLine(screen, leftX-5, baseY, leftX-5, topY, 1.2, braceCol, true)

	for ry := baseY - 8; ry > topY; ry -= 10 {
		vector.StrokeLine(screen, leftX-5, ry, leftX, ry, 1.1, postCol, true)
	}

	// Isometric V-aligned safety rail along the active floor's front edge
	midX := bldX + bldW*0.5
	midY := activeFloorY + floorH - 1
	edgeY := activeFloorY + floorH - 10
	vector.StrokeLine(screen, leftX, edgeY, midX, midY, 2.2, color.RGBA{148, 163, 184, 185}, true)
	vector.StrokeLine(screen, midX, midY, rightX, edgeY, 2.2, color.RGBA{148, 163, 184, 185}, true)
}

// drawCraneMastToGround extends a matching yellow lattice mast from the 3D crane sprite
// down to the concrete crane footing pad at baseY so the crane is grounded cleanly.
func (g *OverlayApp) drawCraneMastToGround(screen *ebiten.Image, mastX, baseY, topY float32) {
	if baseY <= topY {
		return
	}
	yellow := color.RGBA{234, 179, 8, 235}
	darkYellow := color.RGBA{161, 98, 7, 245}
	vector.StrokeLine(screen, mastX-3, baseY-2, mastX-3, topY, 1.6, yellow, true)
	vector.StrokeLine(screen, mastX+3, baseY-2, mastX+3, topY, 1.6, yellow, true)
	for y := baseY - 6; y > topY+6; y -= 10 {
		vector.StrokeLine(screen, mastX-3, y, mastX+3, y-8, 1.1, darkYellow, true)
		vector.StrokeLine(screen, mastX+3, y, mastX-3, y-8, 1.1, darkYellow, true)
	}
}

// drawCombinedRooftop renders the sleek 2.5D headquarters crown with easeOutBack entrance,
// big project icon, readable project name, waving corporate flag, and telemetry beacon.
func (g *OverlayApp) drawCombinedRooftop(screen *ebiten.Image, active *state.BuildingSnapshot, bldX, roofY, bldW float32) {
	dropOffset := float32(0)
	if g.inaugurateAt > 0 {
		dt := g.elapsed - g.inaugurateAt
		if dt >= 0 && dt < 0.65 {
			dropOffset = -float32(1.0-easeOutBack(dt/0.65)) * 22.0
		}
	}
	ry := roofY + dropOffset

	// Clean headquarters rooftop sign bar resting naturally above the 3D glass building
	fillRoundedRect(screen, bldX+28, ry-46, bldW-56, 30, 8, color.RGBA{15, 23, 42, 235})
	vector.StrokeLine(screen, bldX+32, ry-46, bldX+bldW-32, ry-46, 1.5, color.RGBA{56, 189, 248, 190}, true)

	if g.flagCorpSheetImg != nil {
		flagFrame := int(g.elapsed * 5.0)
		drawSpriteFrame(screen, g.flagCorpSheetImg, flagFrame, 4, bldX+4, ry-60, 32, false)
	}

	satX, satY := bldX+bldW-14, ry-44
	ring := float32(math.Mod(g.elapsed*12.0, 11.0))
	alpha := uint8(maxInt(0, 185-int(ring*16)))
	vector.StrokeCircle(screen, satX, satY, 2.5+ring, 1.3, color.RGBA{52, 211, 153, alpha}, true)

	if g.nfIcon != nil {
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		bw, bh := g.nfIcon.Bounds().Dx(), g.nfIcon.Bounds().Dy()
		scale := 24.0 / float64(maxInt(bw, bh))
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(float64(bldX+36), float64(ry-43))
		screen.DrawImage(g.nfIcon, op)
	}
	projName := active.StudyName
	if len(projName) > 15 {
		projName = projName[:14] + "…"
	}
	g.drawText(screen, projName, float64(bldX+64), float64(ry-36), 9.5, colText)

	if active.NewRecord && g.vipBadgeImg != nil {
		drawSprite(screen, g.vipBadgeImg, bldX+bldW/2-15, ry-68, 30)
	}
}

// drawFloorLifeOverlays adds natural walking/pausing office silhouettes, smooth room fades,
// diagonal glass sheen, inauguration cascades, XAI scanner beams, or failure visuals.
func (g *OverlayApp) drawFloorLifeOverlays(screen *ebiten.Image, b *state.BuildingSnapshot, fl state.FloorState, x, y, w, h, prog float32) {
	switch fl.Phase {
	case state.PhaseCompleted:
		if prog >= 0.98 {
			// Smooth ambient office lighting across vertical bays
			for i := 0; i < 3; i++ {
				phase := 0.5 + 0.5*math.Sin(g.elapsed*0.85+float64(fl.TrialNumber*3+i*2))
				wx := x + 16 + float32(i*56)
				wy := y + 10
				a := uint8(14 + phase*36)
				fillRoundedRect(screen, wx, wy, 48, 34, 2, color.RGBA{254, 240, 138, a})
			}
			// 2 office people walking leisurely (15-18s per crossing) and pausing at desks
			for p := 0; p < 2; p++ {
				cycleHz := 1.0 / (38.0 + float64(p)*6.0)
				cycle := math.Mod(g.elapsed*cycleHz+float64(fl.TrialNumber)*0.37+float64(p)*0.5, 1.0)
				var u float64
				walking := true
				switch {
				case cycle < 0.40:
					u = easeInOutSine(cycle / 0.40)
				case cycle < 0.50:
					u = 1.0
					walking = false
				case cycle < 0.90:
					u = 1.0 - easeInOutSine((cycle-0.50)/0.40)
				default:
					u = 0.0
					walking = false
				}
				px := x + 22 + float32(u)*(w-56)
				py := y + h - 18
				colSil := color.RGBA{226, 232, 240, 175}
				if p == 1 {
					colSil = color.RGBA{125, 211, 252, 175}
				}
				vector.DrawFilledCircle(screen, px, py-4, 2.3, colSil, true)
				fillRoundedRect(screen, px-2, py-1, 4, 6, 1.5, colSil)
				stride := float32(0)
				if walking {
					stride = float32(math.Sin(g.elapsed*2.6+float64(p)) * 1.4)
				}
				vector.StrokeLine(screen, px-1, py+5, px-1+stride, py+9, 1.2, colSil, true)
				vector.StrokeLine(screen, px+1, py+5, px+1-stride, py+9, 1.2, colSil, true)
			}
			// Periodic diagonal glass sheen sweep
			cycle := math.Mod(g.elapsed+float64(fl.TrialNumber)*0.6, 6.0)
			if cycle < 1.2 {
				sx := x + 16 + float32(easeInOutSine(cycle/1.2))*(w-48)
				vector.StrokeLine(screen, sx, y+8, sx+10, y+h-10, 2.5, color.RGBA{255, 255, 255, 42}, true)
			}
		}
		// Sequential bottom-up inauguration cascade glow
		if g.inaugurateAt > 0 {
			dt := g.elapsed - g.inaugurateAt - float64(fl.TrialNumber-1)*0.16
			if dt >= 0 && dt < 0.7 {
				a := uint8((1.0 - dt/0.7) * 95)
				fillRoundedRect(screen, x+8, y+6, w-16, h-12, 4, color.RGBA{250, 204, 21, a})
			}
		}
	case state.PhaseForensics:
		scanX := x + 16 + float32(easeInOutSine(0.5+0.5*math.Sin(g.elapsed*2.6)))*(w-32)
		vector.StrokeLine(screen, scanX, y+8, scanX, y+h-8, 3.0, color.RGBA{168, 85, 247, 175}, true)
	case state.PhaseFailed:
		g.drawFloorFailureEffect(screen, fl.ErrorCategory, x, y, w, h)
	}
}

func (g *OverlayApp) drawFloorFailureEffect(screen *ebiten.Image, cat string, x, y, w, h float32) {
	switch cat {
	case state.ErrCatData:
		col := color.RGBA{248, 113, 113, 220}
		cx, cy := x+w*0.52, y+h*0.52
		vector.StrokeLine(screen, cx-16, cy-10, cx, cy, 1.6, col, true)
		vector.StrokeLine(screen, cx, cy, cx+14, cy+11, 1.6, col, true)
		vector.StrokeLine(screen, cx, cy, cx+12, cy-9, 1.3, col, true)
		vector.StrokeLine(screen, cx, cy, cx-10, cy+10, 1.3, col, true)
	case state.ErrCatVRAM:
		if int(g.elapsed*9)%3 != 0 {
			sx := x + w*0.48 + float32(math.Sin(g.elapsed*17)*10)
			sy := y + h*0.48
			vector.StrokeLine(screen, sx-6, sy-6, sx+2, sy, 1.8, colAmber, true)
			vector.StrokeLine(screen, sx+2, sy, sx-4, sy+8, 1.8, colCyan, true)
		}
	case state.ErrCatNaN:
		vector.StrokeLine(screen, x+w*0.4, y+10, x+w*0.48, y+h*0.5, 2.2, colCrimson, true)
		vector.StrokeLine(screen, x+w*0.48, y+h*0.5, x+w*0.42, y+h-10, 2.2, colCrimson, true)
		g.drawSmokePuffs(screen, x+w*0.5, y+14, color.RGBA{71, 85, 105, 145}, 3)
	case state.ErrCatTimeout:
		vector.StrokeLine(screen, x+16, y+12, x+w-16, y+h-10, 3.0, colAmber, true)
		vector.StrokeLine(screen, x+16, y+h-10, x+w-16, y+12, 3.0, colCrimson, true)
	default:
		vector.StrokeLine(screen, x+16, y+h-8, x+w-16, y+h-8, 2.0, colCrimson, true)
	}
}

func (g *OverlayApp) drawWeldingSparks(screen *ebiten.Image, x, y float32, seed float64) {
	for i := 0; i < 5; i++ {
		t := math.Mod(g.elapsed*3.2+seed+float64(i)*0.23, 0.75)
		if t < 0.50 {
			frac := t / 0.50
			a := uint8((1.0 - frac) * 245)
			px := x + float32(math.Cos(float64(i)*1.7+seed)*t*24)
			py := y - float32(t*16) + float32(t*t*42)
			vector.DrawFilledCircle(screen, px, py, 1.4, color.RGBA{251, 191, 36, a}, true)
		}
	}
}

func formatMetricPct(score float64) string {
	if score <= 0 {
		return ""
	}
	if score <= 1.0 {
		return fmt.Sprintf("%.0f%%", score*100.0)
	}
	return fmt.Sprintf("%.2f", score)
}

func formatFloorBadge(fl state.FloorState) string {
	if fl.Phase == state.PhaseFailed {
		return fmt.Sprintf("T%d · %s", fl.TrialNumber, state.ErrorBannerLabel(fl.ErrorCategory))
	}
	if fl.Score > 0 {
		lbl := fl.MetricLabel
		if lbl == "" {
			lbl = "mAP"
		}
		return fmt.Sprintf("T%d · %s %s", fl.TrialNumber, lbl, formatMetricPct(fl.Score))
	}
	return fmt.Sprintf("T%d · Ep %d/%d", fl.TrialNumber, fl.Epoch, maxInt(1, fl.TotalEpochs))
}

func formatFloorTooltip(b *state.BuildingSnapshot, fl state.FloorState, badge string) string {
	if fl.Phase == state.PhaseFailed {
		lbl := state.ErrorBannerLabel(fl.ErrorCategory)
		if fl.ErrorMsg != "" {
			return fmt.Sprintf("Trial %d · %s: %s", fl.TrialNumber, lbl, fl.ErrorMsg)
		}
		return fmt.Sprintf("Trial %d · %s (Click para opciones)", fl.TrialNumber, lbl)
	}
	tip := fmt.Sprintf("Trial %d · %s · %s", fl.TrialNumber, b.TaskType, badge)
	if fl.IsChampion {
		tip = "VIP · " + tip
	}
	if b.WorkerHost != "" {
		tip = fmt.Sprintf("%s · %s", tip, b.WorkerHost)
	}
	return tip
}

func maxFloat32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
