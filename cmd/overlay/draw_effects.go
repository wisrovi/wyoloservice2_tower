package main

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"wyoloservice2_tower/pkg/state"
)

// drawFoundation3D renders the 2.5D street-level construction site base beneath the building.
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
			w := bldW + 26
			scale := float64(w) / float64(bw)
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Scale(scale, scale)
			op.GeoM.Translate(float64(bldX-8), float64(baseY-16))
			screen.DrawImage(img, op)
		}
	}
}

// drawContinuousScaffold draws a grounded steel scaffold from baseY up to activeFloorY
// with side posts, cross-bracing, ladder rungs, and a solid walkway plank under the active floor.
func (g *OverlayApp) drawContinuousScaffold(screen *ebiten.Image, bldX, baseY, activeFloorY, bldW, floorH float32) {
	leftX := bldX + 4
	rightX := bldX + bldW - 4
	topY := activeFloorY + 6
	postCol := color.RGBA{148, 163, 184, 195}
	braceCol := color.RGBA{100, 116, 139, 145}

	// Vertical scaffold poles grounded at baseY
	vector.StrokeLine(screen, leftX, baseY, leftX, topY, 2.0, postCol, true)
	vector.StrokeLine(screen, rightX, baseY, rightX, topY, 2.0, postCol, true)
	vector.StrokeLine(screen, leftX-6, baseY, leftX-6, topY, 1.5, braceCol, true)

	// Side access ladder rungs from ground to active floor
	for ry := baseY - 8; ry > topY; ry -= 10 {
		vector.StrokeLine(screen, leftX-6, ry, leftX, ry, 1.2, postCol, true)
	}

	// Cross-bracing per floor level
	for fy := baseY; fy > topY+12; fy -= (floorH + 4) {
		ny := fy - (floorH + 4)
		if ny < topY {
			ny = topY
		}
		vector.StrokeLine(screen, leftX, fy, leftX+24, ny, 1.1, braceCol, true)
		vector.StrokeLine(screen, rightX, fy, rightX-24, ny, 1.1, braceCol, true)
	}

	// Solid safety walkway plank under the active floor
	plankY := activeFloorY + floorH - 4
	fillRoundedRect(screen, leftX-2, plankY, (rightX-leftX)+4, 4, 2, color.RGBA{217, 119, 6, 225})
}

// drawGroundCrane renders a complete 2.5D tower crane whose lattice mast is anchored
// on the concrete footing pad at baseY and extends above roofY, lowering panels to activeFloorY.
func (g *OverlayApp) drawGroundCrane(screen *ebiten.Image, bldX, baseY, roofY, activeFloorY, bldW float32) {
	mastX := bldX + bldW + 6
	jibY := roofY - 34
	yellow := color.RGBA{234, 179, 8, 245}
	darkYellow := color.RGBA{161, 98, 7, 255}
	steel := color.RGBA{203, 213, 225, 235}

	// Lattice vertical mast anchored at baseY (reaches the ground!)
	vector.StrokeLine(screen, mastX-4, baseY-4, mastX-4, jibY, 2.0, yellow, true)
	vector.StrokeLine(screen, mastX+4, baseY-4, mastX+4, jibY, 2.0, yellow, true)
	for y := baseY - 8; y > jibY+6; y -= 12 {
		vector.StrokeLine(screen, mastX-4, y, mastX+4, y-10, 1.3, darkYellow, true)
		vector.StrokeLine(screen, mastX+4, y, mastX-4, y-10, 1.3, darkYellow, true)
	}

	// Operator cab
	fillRoundedRect(screen, mastX-9, jibY+2, 12, 12, 2, colDarkSlate)
	fillRoundedRect(screen, mastX-7, jibY+4, 7, 6, 1, colCyan)

	// Top A-frame apex & stay cables
	apexY := jibY - 14
	jibLeft := bldX + 26
	jibRight := mastX + 22
	vector.StrokeLine(screen, mastX, apexY, jibLeft, jibY, 1.4, steel, true)
	vector.StrokeLine(screen, mastX, apexY, jibRight, jibY, 1.4, steel, true)
	vector.StrokeLine(screen, mastX-4, jibY, mastX, apexY, 1.8, yellow, true)
	vector.StrokeLine(screen, mastX+4, jibY, mastX, apexY, 1.8, yellow, true)

	// Main horizontal jib & counterweight with 'w'
	fillRoundedRect(screen, jibLeft, jibY-3, jibRight-jibLeft, 5, 2, yellow)
	fillRoundedRect(screen, mastX+8, jibY+2, 14, 11, 2, colDarkSlate)
	g.drawText(screen, "w", float64(mastX+12), float64(jibY+1), 8.5, colCyan)

	// Animated trolley & cable lowering a cyan glass panel to the active floor
	cycle := math.Mod(g.elapsed*0.45, 1.0)
	trolleyX := jibLeft + 24 + float32(0.5+0.5*math.Sin(g.elapsed*0.9))*(mastX-jibLeft-44)
	fillRoundedRect(screen, trolleyX-5, jibY+2, 10, 4, 1, colCyan)

	maxDrop := (activeFloorY + 14) - (jibY + 6)
	if maxDrop < 12 {
		maxDrop = 12
	}
	dropFrac := float32(0.35 + 0.65*math.Sin(cycle*math.Pi))
	hookY := jibY + 6 + maxDrop*dropFrac
	vector.StrokeLine(screen, trolleyX, jibY+6, trolleyX, hookY, 1.5, steel, true)
	vector.DrawFilledCircle(screen, trolleyX, hookY, 2.2, yellow, true)
	if dropFrac < 0.92 {
		fillRoundedRect(screen, trolleyX-9, hookY+2, 18, 9, 2, color.RGBA{56, 189, 248, 175})
	}
}

// drawCombinedRooftop renders the clean 2.5D headquarters crown with big project icon,
// readable project name, continuously waving corporate flag, and telemetry beacon.
func (g *OverlayApp) drawCombinedRooftop(screen *ebiten.Image, active *state.BuildingSnapshot, bldX, roofY, bldW float32) {
	if g.rooftopImg != nil {
		bw, bh := g.rooftopImg.Bounds().Dx(), g.rooftopImg.Bounds().Dy()
		if bw > 0 && bh > 0 {
			w := bldW + 24
			scale := float64(w) / float64(bw)
			dh := float32(float64(bh) * scale)
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Scale(scale, scale)
			op.GeoM.Translate(float64(bldX-8), float64(roofY-dh+10))
			screen.DrawImage(g.rooftopImg, op)
		}
	}

	// Left wing: continuously waving corporate flag
	if g.flagCorpSheetImg != nil {
		flagFrame := int(g.elapsed * 5.0)
		drawSpriteFrame(screen, g.flagCorpSheetImg, flagFrame, 4, bldX+2, roofY-60, 34, false)
	}

	// Right wing: subtle green telemetry pulse
	satX, satY := bldX+bldW-16, roofY-48
	ring := float32(math.Mod(g.elapsed*12.0, 11.0))
	alpha := uint8(maxInt(0, 185-int(ring*16)))
	vector.StrokeCircle(screen, satX, satY, 2.5+ring, 1.3, color.RGBA{52, 211, 153, alpha}, true)

	// Prominent central marquee: large NeuralForge icon + readable project name
	if g.nfIcon != nil {
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		bw, bh := g.nfIcon.Bounds().Dx(), g.nfIcon.Bounds().Dy()
		scale := 26.0 / float64(maxInt(bw, bh))
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(float64(bldX+44), float64(roofY-44))
		screen.DrawImage(g.nfIcon, op)
	}
	projName := active.StudyName
	if len(projName) > 15 {
		projName = projName[:14] + "…"
	}
	g.drawText(screen, projName, float64(bldX+75), float64(roofY-36), 9.5, colText)

	if active.NewRecord && g.vipBadgeImg != nil {
		drawSprite(screen, g.vipBadgeImg, bldX+bldW/2-15, roofY-68, 30)
	}
}

// drawFloorLifeOverlays adds living office silhouettes walking inside, warm interior lights,
// diagonal glass reflections, inauguration cascades, XAI scanner beams, or failure visuals.
func (g *OverlayApp) drawFloorLifeOverlays(screen *ebiten.Image, b *state.BuildingSnapshot, fl state.FloorState, x, y, w, h, prog float32) {
	switch fl.Phase {
	case state.PhaseCompleted:
		if prog >= 0.95 {
			// Living office rooms lighting up gently
			for i := 0; i < 3; i++ {
				phase := math.Sin(g.elapsed*1.1 + float64(fl.TrialNumber*3+i*2))
				if phase > 0.05 {
					wx := x + 16 + float32(i*64)
					wy := y + 10
					a := uint8(24 + phase*36)
					fillRoundedRect(screen, wx, wy, 56, 26, 3, color.RGBA{254, 240, 138, a})
				}
			}
			// 2 office people silhouettes walking horizontally inside behind the glass
			for p := 0; p < 2; p++ {
				speed := 0.55 + float64(p)*0.25
				pos := float32(0.5 + 0.5*math.Sin(g.elapsed*speed+float64(fl.TrialNumber*2+p*3)))
				px := x + 22 + pos*(w-54)
				py := y + h - 18
				colSil := color.RGBA{226, 232, 240, 165}
				if p == 1 {
					colSil = color.RGBA{125, 211, 252, 165}
				}
				vector.DrawFilledCircle(screen, px, py-4, 2.3, colSil, true)
				fillRoundedRect(screen, px-2, py-1, 4, 6, 1.5, colSil)
				stride := float32(math.Sin(g.elapsed*6.0+float64(p)) * 1.8)
				vector.StrokeLine(screen, px-1, py+5, px-1+stride, py+9, 1.2, colSil, true)
				vector.StrokeLine(screen, px+1, py+5, px+1-stride, py+9, 1.2, colSil, true)
			}
			// Periodic diagonal glass sheen sweep
			cycle := math.Mod(g.elapsed+float64(fl.TrialNumber)*0.6, 6.0)
			if cycle < 1.2 {
				sx := x + 18 + float32(cycle/1.2)*(w-54)
				vector.StrokeLine(screen, sx, y+8, sx+12, y+h-10, 2.5, color.RGBA{255, 255, 255, 42}, true)
			}
		}
		// Sequential bottom-up inauguration cascade glow
		if g.inaugurateAt > 0 {
			dt := g.elapsed - g.inaugurateAt - float64(fl.TrialNumber-1)*0.16
			if dt >= 0 && dt < 0.7 {
				a := uint8((1.0 - dt/0.7) * 95)
				fillRoundedRect(screen, x+10, y+6, w-20, h-12, 6, color.RGBA{250, 204, 21, a})
			}
		}
	case state.PhaseForensics:
		scanX := x + 18 + float32(0.5+0.5*math.Sin(g.elapsed*3.2))*(w-36)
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
		vector.StrokeLine(screen, x+18, y+12, x+w-18, y+h-10, 3.0, colAmber, true)
		vector.StrokeLine(screen, x+18, y+h-10, x+w-18, y+12, 3.0, colCrimson, true)
	default:
		vector.StrokeLine(screen, x+18, y+h-8, x+w-18, y+h-8, 2.0, colCrimson, true)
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
