package main

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"wyoloservice2_tower/pkg/state"
)

// drawFoundation3D renders the isometric 3D construction plot beneath the building.
func (g *OverlayApp) drawFoundation3D(screen *ebiten.Image, active *state.BuildingSnapshot, bldX, baseY, bldW float32) {
	img := g.foundationConcreteImg
	if active.Phase == state.PhaseEDA || active.Phase == state.PhaseQueued || active.Phase == state.PhaseDispatching {
		if g.foundationEdaImg != nil {
			img = g.foundationEdaImg
		}
	}
	if img != nil {
		bw, bh := img.Bounds().Dx(), img.Bounds().Dy()
		if bw > 0 && bh > 0 {
			w := bldW + 14
			scale := float64(w) / float64(bw)
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Scale(scale, scale)
			op.GeoM.Translate(float64(bldX-7), float64(baseY-36))
			screen.DrawImage(img, op)
		}
	}
}

// drawExteriorHoist renders an animated material elevator on the left facade when >= 2 floors.
func (g *OverlayApp) drawExteriorHoist(screen *ebiten.Image, active *state.BuildingSnapshot, hx, baseY, floorH float32, builtHeight int) {
	totalH := float32(builtHeight)*(floorH+4) - 8
	topY := baseY - totalH
	// Vertical steel rail
	vector.StrokeLine(screen, hx+5, topY, hx+5, baseY-4, 2.0, color.RGBA{100, 116, 139, 210}, true)
	vector.StrokeLine(screen, hx+11, topY, hx+11, baseY-4, 1.5, color.RGBA{71, 85, 105, 190}, true)

	// Smoothly oscillating lift cage traveling from ground to active floor
	travel := float32(0.5 + 0.5*math.Sin(g.elapsed*1.15))
	cageY := baseY - 18 - travel*maxFloat32(12, totalH-24)
	fillRoundedRect(screen, hx+1, cageY, 14, 13, 3, color.RGBA{245, 158, 11, 225})
	fillRoundedRect(screen, hx+3, cageY+2, 10, 6, 2, color.RGBA{15, 23, 42, 180})
}

// drawCombinedRooftop renders the Avengers-inspired cantilevered rooftop with helipad,
// satellite telemetry pulse, task emblem, floating project icon, and golden VIP badge.
func (g *OverlayApp) drawCombinedRooftop(screen *ebiten.Image, active *state.BuildingSnapshot, bldX, roofY, bldW float32) {
	if g.rooftopImg != nil {
		bw, bh := g.rooftopImg.Bounds().Dx(), g.rooftopImg.Bounds().Dy()
		if bw > 0 && bh > 0 {
			w := bldW + 16
			scale := float64(w) / float64(bw)
			dh := float32(float64(bh) * scale)
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Scale(scale, scale)
			op.GeoM.Translate(float64(bldX-8), float64(roofY-dh+22))
			screen.DrawImage(g.rooftopImg, op)
		}
	}

	// Helipad beacon blink (left wing)
	if int(g.elapsed*2.5)%2 == 0 {
		vector.DrawFilledCircle(screen, bldX+42, roofY-28, 2.5, colEmerald, true)
	}

	// Satellite telemetry pulse (right wing)
	satX, satY := bldX+bldW-36, roofY-64
	ring := float32(math.Mod(g.elapsed*12.0, 14.0))
	alpha := uint8(maxInt(0, 190-int(ring*13)))
	vector.StrokeCircle(screen, satX, satY, 3+ring, 1.3, color.RGBA{52, 211, 153, alpha}, true)

	// Task-specific rooftop micro-detail
	switch active.TaskType {
	case "detect":
		ang := g.elapsed * 2.2
		vector.StrokeLine(screen, satX, satY, satX+float32(math.Cos(ang)*8), satY+float32(math.Sin(ang)*8), 1.4, colCyan, true)
	case "segment":
		vector.DrawFilledCircle(screen, satX, satY+4, 3.2, color.RGBA{168, 85, 247, 150}, true)
	}

	// Floating project icon on central Avengers pedestal
	bob := float32(math.Sin(g.elapsed*2.0) * 1.6)
	if g.nfIcon != nil {
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		bw, bh := g.nfIcon.Bounds().Dx(), g.nfIcon.Bounds().Dy()
		scale := 30.0 / float64(maxInt(bw, bh))
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(float64(bldX+bldW/2-15), float64(roofY-68+bob))
		screen.DrawImage(g.nfIcon, op)
	}

	// Golden VIP emblem crowning the pedestal
	if g.vipBadgeImg != nil {
		drawSprite(screen, g.vipBadgeImg, bldX+bldW/2-17, roofY-40+bob*0.5, 34)
	}
}

// drawFloorLifeOverlays adds subtle living lighting, glass reflections, inauguration cascades,
// XAI scanner beams, or failure-specific damage visuals onto a floor.
func (g *OverlayApp) drawFloorLifeOverlays(screen *ebiten.Image, b *state.BuildingSnapshot, fl state.FloorState, x, y, w, h, prog float32) {
	switch fl.Phase {
	case state.PhaseCompleted:
		if prog >= 0.95 {
			// Living office window lights alternating gently
			for i := 0; i < 4; i++ {
				phase := math.Sin(g.elapsed*1.3 + float64(fl.TrialNumber*3+i))
				if phase > 0.15 {
					wx := x + 46 + float32(i*32)
					wy := y + 20
					a := uint8(30 + phase*55)
					fillRoundedRect(screen, wx, wy, 10, 7, 2, color.RGBA{254, 240, 138, a})
				}
			}
			// Periodic diagonal glass sheen sweep
			cycle := math.Mod(g.elapsed+float64(fl.TrialNumber)*0.6, 6.0)
			if cycle < 1.2 {
				sx := x + 28 + float32(cycle/1.2)*(w-76)
				vector.StrokeLine(screen, sx, y+14, sx+12, y+h-12, 3.0, color.RGBA{255, 255, 255, 42}, true)
			}
		}
		// Sequential bottom-up inauguration cascade glow
		if g.inaugurateAt > 0 {
			dt := g.elapsed - g.inaugurateAt - float64(fl.TrialNumber-1)*0.16
			if dt >= 0 && dt < 0.7 {
				a := uint8((1.0 - dt/0.7) * 95)
				fillRoundedRect(screen, x+14, y+8, w-28, h-14, 8, color.RGBA{250, 204, 21, a})
			}
		}
	case state.PhaseForensics:
		// Purple XAI / LLM scanner beam sweeping across the facade
		scanX := x + 28 + float32(0.5+0.5*math.Sin(g.elapsed*3.2))*(w-56)
		vector.StrokeLine(screen, scanX, y+10, scanX, y+h-8, 3.0, color.RGBA{168, 85, 247, 175}, true)
	case state.PhaseFailed:
		g.drawFloorFailureEffect(screen, fl.ErrorCategory, x, y, w, h)
	}
}

func (g *OverlayApp) drawFloorFailureEffect(screen *ebiten.Image, cat string, x, y, w, h float32) {
	switch cat {
	case state.ErrCatData:
		// Broken glass jagged cracks ("Cristales rotos")
		col := color.RGBA{248, 113, 113, 215}
		cx, cy := x+w*0.52, y+h*0.52
		vector.StrokeLine(screen, cx-16, cy-10, cx, cy, 1.6, col, true)
		vector.StrokeLine(screen, cx, cy, cx+14, cy+11, 1.6, col, true)
		vector.StrokeLine(screen, cx, cy, cx+12, cy-9, 1.3, col, true)
		vector.StrokeLine(screen, cx, cy, cx-10, cy+10, 1.3, col, true)
	case state.ErrCatVRAM:
		// Electric overload sparks ("Sobrecarga VRAM")
		if int(g.elapsed*9)%3 != 0 {
			sx := x + w*0.48 + float32(math.Sin(g.elapsed*17)*10)
			sy := y + h*0.48
			vector.StrokeLine(screen, sx-6, sy-6, sx+2, sy, 1.8, colAmber, true)
			vector.StrokeLine(screen, sx+2, sy, sx-4, sy+8, 1.8, colCyan, true)
		}
	case state.ErrCatNaN:
		// Structural crack + dark smoke ("Estructura NaN")
		vector.StrokeLine(screen, x+w*0.4, y+10, x+w*0.48, y+h*0.5, 2.2, colCrimson, true)
		vector.StrokeLine(screen, x+w*0.48, y+h*0.5, x+w*0.42, y+h-10, 2.2, colCrimson, true)
		g.drawSmokePuffs(screen, x+w*0.5, y+14, color.RGBA{71, 85, 105, 145}, 3)
	case state.ErrCatTimeout:
		// Yellow/black hazard tape across the floor ("Obra Precintada")
		vector.StrokeLine(screen, x+24, y+14, x+w-24, y+h-12, 3.0, colAmber, true)
		vector.StrokeLine(screen, x+24, y+h-12, x+w-24, y+14, 3.0, colCrimson, true)
	default:
		vector.StrokeLine(screen, x+24, y+h-8, x+w-24, y+h-8, 2.0, colCrimson, true)
	}
}

func (g *OverlayApp) drawWeldingSparks(screen *ebiten.Image, x, y float32, seed float64) {
	for i := 0; i < 4; i++ {
		t := math.Mod(g.elapsed*3.2+seed+float64(i)*0.27, 0.8)
		if t < 0.45 {
			px := x + float32(math.Cos(float64(i)*1.7+seed)*t*22)
			py := y - float32(t*14) + float32(t*t*36)
			vector.DrawFilledCircle(screen, px, py, 1.4, colAmber, true)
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
