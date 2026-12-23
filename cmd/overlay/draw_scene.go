package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"wyoloservice2_tower/pkg/state"
)

type hitRect struct {
	id          string
	x, y        float32
	w, h        float32
	action      func()
	rightAction func()
}

type confettiDot struct {
	x, y   float64
	vx, vy float64
	col    color.RGBA
}

var (
	colGlass     = color.RGBA{17, 24, 39, 175}
	colSurface   = color.RGBA{30, 41, 59, 190}
	colShadow    = color.RGBA{0, 0, 0, 75}
	colGold      = color.RGBA{250, 204, 21, 255}
	colEmerald   = color.RGBA{16, 185, 129, 255}
	colAmber     = color.RGBA{245, 158, 11, 255}
	colCrimson   = color.RGBA{239, 68, 68, 255}
	colCyan      = color.RGBA{56, 189, 248, 255}
	colPurple    = color.RGBA{168, 85, 247, 255}
	colText      = color.RGBA{248, 250, 252, 255}
	colMuted     = color.RGBA{148, 163, 184, 255}
	colDarkSlate = color.RGBA{15, 23, 42, 255}
)

func (g *OverlayApp) addHit(id string, x, y, w, h float32, fn func()) {
	g.hits = append(g.hits, hitRect{id: id, x: x, y: y, w: w, h: h, action: fn})
}

func (g *OverlayApp) addHitWithRight(id string, x, y, w, h float32, fn, rightFn func()) {
	g.hits = append(g.hits, hitRect{id: id, x: x, y: y, w: w, h: h, action: fn, rightAction: rightFn})
}

func (g *OverlayApp) checkHoverTip(x, y, w, h float32, tip string) {
	cx, cy := ebiten.CursorPosition()
	if float32(cx) >= x && float32(cx) <= x+w && float32(cy) >= y && float32(cy) <= y+h {
		g.hoverTip = tip
	}
}

func (g *OverlayApp) drawText(screen *ebiten.Image, s string, x, y, size float64, col color.Color) {
	if g.fontSource == nil || s == "" {
		return
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(col)
	text.Draw(screen, s, &text.GoTextFace{
		Source: g.fontSource,
		Size:   size,
	}, op)
}

func fillRoundedRect(screen *ebiten.Image, x, y, w, h, r float32, col color.Color) {
	if r > w/2 {
		r = w / 2
	}
	if r > h/2 {
		r = h / 2
	}
	var p vector.Path
	p.MoveTo(x+r, y)
	p.LineTo(x+w-r, y)
	p.ArcTo(x+w, y, x+w, y+r, r)
	p.LineTo(x+w, y+h-r)
	p.ArcTo(x+w, y+h, x+w-r, y+h, r)
	p.LineTo(x+r, y+h)
	p.ArcTo(x, y+h, x, y+h-r, r)
	p.LineTo(x, y+r)
	p.ArcTo(x, y, x+r, y, r)
	p.Close()

	vs, is := p.AppendVerticesAndIndicesForFilling(nil, nil)
	r8, g8, b8, a8 := col.RGBA()
	rf := float32(r8) / 0xffff
	gf := float32(g8) / 0xffff
	bf := float32(b8) / 0xffff
	af := float32(a8) / 0xffff
	for i := range vs {
		vs[i].ColorR = rf
		vs[i].ColorG = gf
		vs[i].ColorB = bf
		vs[i].ColorA = af
	}
	op := &ebiten.DrawTrianglesOptions{AntiAlias: true}
	screen.DrawTriangles(vs, is, whiteSubImage, op)
}

var whiteSubImage = func() *ebiten.Image {
	img := ebiten.NewImage(3, 3)
	img.Fill(color.White)
	return img
}()

// DrawScene renders ONLY the floating building construction metaphor over a 100% transparent background.
// When no training has been sent in this session, only a discreet floating badge is shown.
func (g *OverlayApp) DrawScene(screen *ebiten.Image) {
	g.hits = g.hits[:0]
	g.hoverTip = ""
	snap := g.getSnapshot()

	if snap.DiscreteMode {
		g.drawDiscretePill(screen, snap)
		return
	}

	var active *state.BuildingSnapshot
	if len(snap.Buildings) > 0 {
		idx := snap.ActiveIdx
		if idx < 0 || idx >= len(snap.Buildings) {
			idx = len(snap.Buildings) - 1
		}
		active = &snap.Buildings[idx]
	}

	// Idle state: no window, no old trainings — animated 3D Order Mailbox + sleek + Train badge.
	if active == nil {
		bx := float32(g.screenW) - 146
		by := float32(g.screenH) - 48
		fillRoundedRect(screen, bx+1, by+2, 134, 36, 18, colShadow)
		fillRoundedRect(screen, bx, by, 134, 36, 18, colGlass)

		cx, cy := ebiten.CursorPosition()
		hovered := float32(cx) >= bx && float32(cx) <= bx+134 && float32(cy) >= by-8 && float32(cy) <= by+36
		if g.mailboxSheetImg != nil {
			mbFrame := int(g.elapsed*2.0) % 4
			mbSize := float32(34)
			mbY := by - 2
			if hovered {
				mbFrame = 2 // Open lid with peeking YAML envelope on hover!
				mbSize = 38
				mbY = by - 5
			}
			drawSpriteFrame(screen, g.mailboxSheetImg, mbFrame, 4, bx+6, mbY, mbSize, false)
		} else if g.nfIcon != nil {
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			bw, bh := g.nfIcon.Bounds().Dx(), g.nfIcon.Bounds().Dy()
			scale := 20.0 / float64(maxInt(bw, bh))
			op.GeoM.Scale(scale, scale)
			op.GeoM.Translate(float64(bx+8), float64(by+8))
			screen.DrawImage(g.nfIcon, op)
		}
		g.drawText(screen, "+ Train", float64(bx+48), float64(by+11), 11, colCyan)
		g.checkHoverTip(bx, by-4, 134, 40, "Buzón de Pedidos · Enviar YAML")
		g.addHit("idle_drag", bx, by, 42, 36, func() {})
		g.addHit("train_idle", bx+42, by, 92, 36, func() {
			go g.pickAndSubmitYAML()
		})
		if snap.DemoButtonVisible {
			g.drawDemoHammerControl(screen, snap, bx-42, by+2)
		}
		if g.menu != nil {
			g.drawFloatingMenu(screen)
		} else if g.hoverTip != "" {
			g.drawHoverTooltip(screen)
		}
		return
	}

	// Active/Inaugurated 3D architectural building floating directly on the transparent desktop
	bldW := float32(216)
	bldX := (float32(g.screenW) - bldW) / 2
	baseY := float32(g.screenH) - 66

	// Subtle 3D architectural ground plinth/curb directly under Floor 1 (no flat container box)
	g.drawFoundation3D(screen, active, bldX, baseY, bldW)

	visibleFloors := len(active.Floors)
	if visibleFloors < 1 {
		visibleFloors = 1
	}
	if visibleFloors > 5 {
		visibleFloors = 5
	}
	floorH := float32(34)

	// Base drag hit-rect for the site silhouette (added first so floor/menu buttons take priority)
	siteTop := baseY - float32(visibleFloors)*floorH - 80
	if siteTop < 6 {
		siteTop = 6
	}
	g.addHit("site_body", bldX-14, siteTop, bldW+28, baseY-siteTop+18, func() {})

	// Auto-scroll the 5-floor elevator viewport to follow the active/highest floor as the tower grows.
	topActiveIdx := 0
	for i, fl := range active.Floors {
		if fl.Phase != state.PhaseQueued {
			topActiveIdx = i
		}
	}
	if active.Phase == state.PhaseCompleted && len(active.Floors) > 0 {
		topActiveIdx = len(active.Floors) - 1
	}
	if active.StudyID != g.lastAutoStudy || topActiveIdx != g.lastAutoFloor {
		g.lastAutoStudy = active.StudyID
		g.lastAutoFloor = topActiveIdx
		if len(active.Floors) > visibleFloors {
			g.floorOffset = maxInt(0, topActiveIdx-visibleFloors+1)
		} else {
			g.floorOffset = 0
		}
	}

	// Draw floors bottom-up flush (0 gap) so vertical corner piers & mullions form a continuous tower
	startIdx := g.floorOffset
	if len(active.Floors) <= visibleFloors {
		startIdx = 0
	} else if startIdx+visibleFloors > len(active.Floors) {
		startIdx = len(active.Floors) - visibleFloors
	}
	builtHeight := 0
	activeFloorY := baseY - floorH
	for vi := 0; vi < visibleFloors && startIdx+vi < len(active.Floors); vi++ {
		fi := startIdx + vi
		if fi > 0 {
			prevKey := fmt.Sprintf("%s:%d", active.StudyID, active.Floors[fi-1].TrialNumber)
			prevPh := active.Floors[fi-1].Phase
			if (prevPh != state.PhaseCompleted && prevPh != state.PhaseFailed) || (prevPh == state.PhaseCompleted && g.floorAnim[prevKey] < 0.99) {
				break
			}
		}
		fl := active.Floors[fi]
		fy := baseY - float32(vi+1)*floorH
		if fl.Phase != state.PhaseCompleted {
			activeFloorY = fy
		}
		g.drawFloor(screen, active, fl, bldX, fy, bldW, floorH)
		builtHeight = vi + 1
	}
	if builtHeight == 0 {
		builtHeight = 1
	}

	roofY := baseY - float32(builtHeight)*floorH

	// Sleek modern elevator shaft (▲ / ▼) on the left side when > 5 trials (clear of crane mast)
	if len(active.Floors) > 5 {
		lx := bldX - 24
		if lx < 4 {
			lx = 4
		}
		shaftH := float32(visibleFloors)*floorH - 4
		fillRoundedRect(screen, lx+9, roofY+22, 2, shaftH-44, 1, colSurface)

		canUp := startIdx < len(active.Floors)-visibleFloors
		canDn := startIdx > 0
		upCol := colCyan
		if !canUp {
			upCol = colMuted
		}
		dnCol := colCyan
		if !canDn {
			dnCol = colMuted
		}

		fillRoundedRect(screen, lx, roofY, 20, 20, 6, colGlass)
		g.drawText(screen, "▲", float64(lx+5.5), float64(roofY+4), 9.5, upCol)
		g.checkHoverTip(lx, roofY, 20, 20, "Subir por el ascensor")
		g.addHit("lift_up", lx, roofY, 20, 20, func() { g.scrollFloors(1, len(active.Floors)) })

		midY := roofY + shaftH/2 - 8
		rngTxt := fmt.Sprintf("%d-%d", startIdx+1, startIdx+builtHeight)
		fillRoundedRect(screen, lx-2, midY, 24, 15, 6, colDarkSlate)
		g.drawText(screen, rngTxt, float64(lx+2), float64(midY+3), 7.8, colText)

		dnY := baseY - 22
		fillRoundedRect(screen, lx, dnY, 20, 20, 6, colGlass)
		g.drawText(screen, "▼", float64(lx+5.5), float64(dnY+4), 9.5, dnCol)
		g.checkHoverTip(lx, dnY, 20, 20, "Bajar por el ascensor")
		g.addHit("lift_dn", lx, dnY, 20, 20, func() { g.scrollFloors(-1, len(active.Floors)) })
	}

	// Rooftop: Ground-anchored 2.5D Tower Crane + Continuous Scaffold until ALL floors finish
	allFloorsAnimDone := active.Phase == state.PhaseCompleted && startIdx+builtHeight >= len(active.Floors)
	if allFloorsAnimDone && len(active.Floors) > 0 {
		lastKey := fmt.Sprintf("%s:%d", active.StudyID, active.Floors[len(active.Floors)-1].TrialNumber)
		if g.floorAnim[lastKey] < 0.99 {
			allFloorsAnimDone = false
		}
	}
	if allFloorsAnimDone {
		g.drawCombinedRooftop(screen, active, bldX, roofY, bldW)
	} else {
		g.drawContinuousScaffold(screen, bldX, baseY, activeFloorY, bldW, floorH)
		g.drawCraneMastToGround(screen, bldX+bldW+11, baseY, roofY-2)
		craneX := bldX + bldW - 48
		if g.craneSheetImg != nil {
			craneFrame := int(g.elapsed * 0.72)
			drawSpriteFrame(screen, g.craneSheetImg, craneFrame, 4, craneX, roofY-78, 86, false)
		} else {
			craneBob := float32(math.Sin(g.elapsed*0.9) * 1.5)
			drawSprite(screen, g.craneImg, craneX, roofY-62+craneBob, 68)
		}
	}

	// Floating compact study label above roof (no window box)
	lblY := roofY - 78
	if allFloorsAnimDone {
		lblY = roofY - 96
	}
	if lblY < 6 {
		lblY = 6
	}
	studyTitle := active.StudyName
	if len(studyTitle) > 18 {
		studyTitle = studyTitle[:17] + "…"
	}
	fillRoundedRect(screen, bldX, lblY, bldW, 22, 11, colGlass)
	dotCol := colAmber
	stepTxt := "Cola"
	switch active.Phase {
	case state.PhaseCompleted:
		dotCol = colEmerald
		stepTxt = "Listo"
	case state.PhaseFailed:
		dotCol = colCrimson
		stepTxt = "Error"
	case state.PhaseEDA:
		dotCol = colAmber
		stepTxt = "EDA"
	case state.PhaseTraining:
		dotCol = colCyan
		stepTxt = fmt.Sprintf("Ep %d/%d", active.ActiveEpoch, maxInt(1, active.TotalEpochs))
	case state.PhaseForensics:
		dotCol = colPurple
		stepTxt = "XAI/LLM"
	}
	if len(studyTitle) > 15 {
		studyTitle = studyTitle[:14] + "…"
	}
	vector.DrawFilledCircle(screen, bldX+12, lblY+11, 3.5, dotCol, true)
	g.drawText(screen, studyTitle, float64(bldX+20), float64(lblY+5), 9.5, colText)
	fillRoundedRect(screen, bldX+bldW-74, lblY+3, 48, 16, 8, color.RGBA{dotCol.R, dotCol.G, dotCol.B, 85})
	g.drawText(screen, stepTxt, float64(bldX+bldW-68), float64(lblY+5), 8.5, colText)
	g.checkHoverTip(bldX, lblY, bldW-26, 22, fmt.Sprintf("%s · ID: %s", active.StudyName, active.StudyID))
	menuX := bldX + bldW - 22
	g.drawText(screen, "•••", float64(menuX), float64(lblY+5), 9, colMuted)
	g.addHit("more_menu", menuX-4, lblY, 26, 22, func() {
		g.openTowerActionsMenu(active, snap, menuX, lblY+26)
	})

	// Sleek EDA Foundation Slab directly under the building
	edaCol := colMuted
	edaText := "EDA · Pending"
	if active.EdaVerdict != "" {
		upper := strings.ToUpper(active.EdaVerdict)
		switch {
		case strings.Contains(upper, "CRIT") || strings.Contains(upper, "CRÍT"):
			edaCol = colCrimson
			edaText = "EDA · Critical"
		case strings.Contains(upper, "OBSERV"):
			edaCol = colAmber
			edaText = "EDA · Review"
		case strings.Contains(upper, "APTO"):
			edaCol = colEmerald
			edaText = "EDA · Ready"
		default:
			edaCol = colAmber
			edaText = "EDA · " + active.EdaVerdict
		}
	}
	fillRoundedRect(screen, bldX-6, baseY+20, bldW+12, 18, 6, colGlass)
	fillRoundedRect(screen, bldX-6, baseY+20, 4, 18, 2, edaCol)
	g.drawText(screen, edaText, float64(bldX+4), float64(baseY+23), 9.5, colText)
	g.checkHoverTip(bldX-6, baseY+20, bldW+12, 18, edaText+" · Click to open EDA PDF")
	if active.Artifacts.EdaPDF != "" {
		g.addHit("eda_pdf", bldX-6, baseY+20, bldW+12, 18, func() {
			g.openMLflowArtifact(active, active.MLflowRunID, active.Artifacts.EdaPDF)
		})
	}

	// Compact floating + Train pill AND Architect's Blueprint Table ('w' + project name) below foundation
	btnY := baseY + 42
	fillRoundedRect(screen, bldX-6, btnY, 64, 22, 11, colGlass)
	g.drawText(screen, "+ Train", float64(bldX+9), float64(btnY+5), 9.5, colCyan)
	g.addHit("train_btn", bldX-6, btnY, 64, 22, func() {
		go g.pickAndSubmitYAML()
	})

	// 3D Blueprint Table sprite + project pill below foundation
	tblX := bldX + 64
	tblW := bldW + 12 - 70
	drawSprite(screen, g.tableImg, tblX, btnY-6, 28)
	fillRoundedRect(screen, tblX+30, btnY, tblW-30, 22, 11, colGlass)
	projShort := active.StudyName
	if len(projShort) > 12 {
		projShort = projShort[:11] + "…"
	}
	g.drawText(screen, "w · "+projShort, float64(tblX+38), float64(btnY+5), 8.5, colText)
	g.checkHoverTip(tblX, btnY-6, tblW, 28, "Blueprints & Reports · Click to open")
	g.addHit("blueprint_tbl", tblX, btnY-6, tblW, 28, func() {
		g.openTowerActionsMenu(active, snap, tblX, btnY-80)
	})

	// Animated construction crew, wheelbarrow, excavator & rising smoke/dust puffs on site
	if active.Phase == state.PhaseEDA || active.Phase == state.PhaseQueued {
		g.drawModernExcavator(screen, bldX+bldW-42, baseY, g.elapsed)
		g.drawModernWorker(screen, bldX+16, baseY, colCyan, 1.2)
		g.drawSmokePuffs(screen, bldX+bldW-18, baseY-8, color.RGBA{203, 213, 225, 110}, 5)
	} else if active.Phase == state.PhaseTraining {
		if g.wheelbarrowSheetImg != nil {
			wbX := bldX + 8 + float32(math.Mod(g.elapsed*18.0, float64(bldW-68)))
			wbFrame := int(g.elapsed * 5.0)
			drawSpriteFrame(screen, g.wheelbarrowSheetImg, wbFrame, 4, wbX, baseY-22, 42, false)
		} else {
			walkX := bldX + 28 + float32(math.Sin(g.elapsed*0.75)*16.0)
			g.drawModernWorker(screen, walkX, baseY, colEmerald, 2.1)
		}
		g.drawSmokePuffs(screen, bldX+bldW-28, roofY-2, color.RGBA{226, 232, 240, 125}, 6)
	} else if active.Phase == state.PhaseForensics {
		walkX := bldX + 28 + float32(math.Sin(g.elapsed*0.75)*16.0)
		g.drawModernWorker(screen, walkX, baseY, colPurple, 2.1)
		g.drawSmokePuffs(screen, bldX+bldW/2, roofY-2, color.RGBA{168, 85, 247, 110}, 5)
	}

	// Smooth 4-frame rolling Delivery Truck decelerating naturally onto the curb (right-to-left)
	if active.OrderTruck.Active {
		eased := easeOutCubic(active.OrderTruck.Progress)
		tx := bldX + bldW + 14 - float32(eased)*(bldW*0.62)
		ty := baseY - 30
		if g.truckSheetImg != nil {
			wheelFrame := int(eased * 20.0)
			drawSpriteFrame(screen, g.truckSheetImg, wheelFrame, 4, tx, ty, 58, false)
		} else {
			drawSprite(screen, g.truckImg, tx, ty, 52)
		}
	}

	// Subtle celebratory particles across the entire overlay canvas for 30s when inaugurated
	for _, c := range g.confetti {
		vector.DrawFilledCircle(screen, float32(c.x), float32(c.y), 2.4, c.col, true)
	}

	if snap.DemoButtonVisible {
		g.drawDemoHammerControl(screen, snap, bldX+bldW+10, btnY-4)
	}

	if g.menu != nil {
		g.drawFloatingMenu(screen)
	} else if g.toastText != "" && g.elapsed < g.toastUntil {
		tw := float32(len(g.toastText)*5 + 20)
		if tw > float32(g.screenW-16) {
			tw = float32(g.screenW - 16)
		}
		tx := (float32(g.screenW) - tw) / 2
		fillRoundedRect(screen, tx, 8, tw, 20, 8, colEmerald)
		g.drawText(screen, g.toastText, float64(tx+8), 13, 8.5, colDarkSlate)
	} else if g.hoverTip != "" {
		g.drawHoverTooltip(screen)
	}
}

func (g *OverlayApp) drawHoverTooltip(screen *ebiten.Image) {
	cx, cy := ebiten.CursorPosition()
	tw := float32(len(g.hoverTip)*5 + 16)
	if tw > float32(g.screenW-16) {
		tw = float32(g.screenW - 16)
	}
	tx := float32(cx) - tw/2
	if tx < 6 {
		tx = 6
	}
	if tx+tw > float32(g.screenW-6) {
		tx = float32(g.screenW) - tw - 6
	}
	ty := float32(cy) - 24
	if ty < 6 {
		ty = float32(cy) + 14
	}
	fillRoundedRect(screen, tx, ty, tw, 18, 6, colDarkSlate)
	g.drawText(screen, g.hoverTip, float64(tx+7), float64(ty+4), 8.5, colText)
}

func (g *OverlayApp) drawDemoHammerControl(screen *ebiten.Image, snap state.TowerSnapshot, x, y float32) {
	const sz = float32(32)
	if x+sz > float32(g.screenW)-6 {
		x = float32(g.screenW) - sz - 6
	}
	if x < 6 {
		x = 6
	}
	bg := colGlass
	if snap.DemoActive {
		bg = color.RGBA{45, 32, 12, 210}
	}
	fillRoundedRect(screen, x+1, y+2, sz, sz, 10, colShadow)
	fillRoundedRect(screen, x, y, sz, sz, 10, bg)
	if g.hammerDemoImg != nil {
		drawSprite(screen, g.hammerDemoImg, x+4, y+4, sz-8)
	} else {
		g.drawText(screen, "🔨", float64(x+9), float64(y+8), 13, colAmber)
	}
	tip := "Simulador 7x10 · Izq: +1 paso | Der: +1 piso"
	if snap.DemoActive && snap.DemoLabel != "" {
		tip = "[DEMO] " + snap.DemoLabel + " · Izq: +1 paso | Der: +1 piso"
		badge := snap.DemoLabel
		if len(badge) > 10 {
			badge = badge[:10]
		}
		bw := float32(len(badge)*5 + 8)
		fillRoundedRect(screen, x+sz/2-bw/2, y-13, bw, 12, 5, colAmber)
		g.drawText(screen, badge, float64(x+sz/2-bw/2+4), float64(y-12), 7.5, colDarkSlate)

		rx := x + sz - 10
		ry := y - 2
		fillRoundedRect(screen, rx, ry, 14, 14, 7, colCrimson)
		g.drawText(screen, "x", float64(rx+4.5), float64(ry+1), 8.5, colText)
		g.checkHoverTip(rx, ry, 14, 14, "Salir del Simulador 7x10")
		g.addHit("demo_reset", rx, ry, 14, 14, func() { go g.resetDemo() })
	}
	g.checkHoverTip(x, y, sz, sz, tip)
	g.addHitWithRight("demo_hammer", x, y, sz, sz,
		func() { go g.stepDemo("") },
		func() { go g.stepDemo("floor") },
	)
}

func (g *OverlayApp) drawFloor(screen *ebiten.Image, b *state.BuildingSnapshot, fl state.FloorState, x, y, w, h float32) {
	accent := colCyan
	switch b.TaskType {
	case "segment":
		accent = colPurple
	case "classify":
		accent = colEmerald
	}
	if fl.IsChampion {
		accent = colGold
	}

	// 10-step progressive floor staging:
	// Queued: 0.05 (stage 0) | EDA: 0.20 (stage 1) | Training: 0.25..0.85 (stages 2..8 per 10% epochs)
	// Forensics/Reporting: 0.92 (stage 9) | Completed: 1.00 (finished curtain-wall + living interior)
	targetProg := 0.05
	switch fl.Phase {
	case state.PhaseEDA:
		targetProg = 0.20
	case state.PhaseTraining:
		epFrac := float64(fl.Epoch) / float64(maxInt(1, fl.TotalEpochs))
		if epFrac < 0 {
			epFrac = 0
		}
		if epFrac > 1 {
			epFrac = 1
		}
		targetProg = 0.25 + 0.60*epFrac
	case state.PhaseForensics, state.PhaseReporting:
		targetProg = 0.92
	case state.PhaseCompleted:
		targetProg = 1.0
	case state.PhaseFailed:
		epFrac := float64(fl.Epoch) / float64(maxInt(1, fl.TotalEpochs))
		targetProg = 0.25 + 0.60*epFrac
	}

	animKey := fmt.Sprintf("%s:%d", b.StudyID, fl.TrialNumber)
	animProg := g.floorAnim[animKey]
	if animProg < targetProg {
		animProg += (1.0 / 60.0) * 0.24
		if animProg > targetProg {
			animProg = targetProg
		}
	} else if animProg > targetProg {
		animProg = targetProg
	}
	g.floorAnim[animKey] = animProg
	prog := float32(animProg)

	stage := int(animProg * 10.0)
	if stage > 9 {
		stage = 9
	}
	if prevSt, ok := g.floorLastStage[animKey]; !ok || stage > prevSt {
		g.floorLastStage[animKey] = stage
		if ok && stage >= 3 {
			g.floorSparkAt[animKey] = g.elapsed
		}
	}

	// Render ONE single coherent 3D isometric sprite per stage (never mixing two different sprites):
	// Stages 0..9 from floor_iso_sheet.png -> floor_done.png at 100%.
	var frameImg *ebiten.Image
	if prog >= 0.98 && fl.Phase == state.PhaseCompleted && g.floorDoneImg != nil {
		frameImg = g.floorDoneImg
	} else if g.floorIsoSheetImg != nil {
		frameImg, _, _ = sliceVerticalSheet(g.floorIsoSheetImg, stage, 10)
	} else {
		frameImg = g.floorColsImg
	}
	if frameImg != nil {
		bw, bh := frameImg.Bounds().Dx(), frameImg.Bounds().Dy()
		if bw > 0 && bh > 0 {
			scale := float64(w) / float64(bw)
			dh := float32(float64(bh) * scale)
			dy := y + h - dh + 6
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Scale(scale, scale)
			op.GeoM.Translate(float64(x), float64(dy))
			if fl.Phase == state.PhaseFailed && fl.ErrorCategory == state.ErrCatVRAM {
				op.ColorScale.Scale(0.55, 0.45, 0.50, 1.0)
			}
			screen.DrawImage(frameImg, op)
		}
	}

	// Subtle snap flash when a new 10% glass bay locks into place
	if sparkAt, ok := g.floorSparkAt[animKey]; ok {
		dt := g.elapsed - sparkAt
		if dt >= 0 && dt < 0.45 {
			a := uint8((1.0 - dt/0.45) * 110)
			fillRoundedRect(screen, x+10, y+6, w-20, h-10, 4, color.RGBA{125, 211, 252, a})
		}
	}

	// Living visual layers on top of the floor sprite
	g.drawFloorLifeOverlays(screen, b, fl, x, y, w, h, prog)

	// Clear metric or failure sign badge for this floor
	title := formatFloorBadge(fl)
	badgeColor := accent
	if fl.Phase == state.PhaseFailed {
		badgeColor = colCrimson
	}
	badgeW := float32(len(title)*5 + 16)
	if badgeW > w-34 {
		badgeW = w - 34
	}
	fillRoundedRect(screen, x+4, y+4, badgeW, 15, 7, color.RGBA{15, 23, 42, 205})
	g.drawText(screen, title, float64(x+10), float64(y+6), 8.2, badgeColor)

	tip := formatFloorTooltip(b, fl, title)
	g.checkHoverTip(x, y, w, h, tip)

	slabFootY := func(px float32) float32 {
		dx := float32(math.Abs(float64(px - (x + w*0.5))))
		return y + h - 2 - dx*0.09
	}
	switch fl.Phase {
	case state.PhaseForensics, state.PhaseReporting:
		walkX := x + 46 + float32(0.5+0.5*math.Sin(g.elapsed*0.9))*(w-96)
		g.drawModernWorker(screen, walkX, slabFootY(walkX), colPurple, 1.5)
	case state.PhaseTraining, state.PhaseQueued, state.PhaseEDA, state.PhaseDispatching:
		// Workers and wheelbarrow grounded cleanly on the 3D isometric floor slab
		p1 := float32(0.5 + 0.5*math.Sin(g.elapsed*0.75+float64(fl.TrialNumber)))
		p2 := float32(0.5 + 0.5*math.Cos(g.elapsed*0.65+float64(fl.TrialNumber)*1.3))
		wx1 := x + 44 + p1*(w*0.28)
		wx2 := x + w*0.52 + p2*(w*0.26)
		fy1 := slabFootY(wx1)
		fy2 := slabFootY(wx2)
		g.drawModernWorker(screen, wx1, fy1, colCyan, float64(fl.TrialNumber)+0.7)
		g.drawModernWorker(screen, wx2, fy2, colAmber, float64(fl.TrialNumber))
		g.drawWeldingSparks(screen, wx2, fy2-14, float64(fl.TrialNumber))
		if g.wheelbarrowSheetImg != nil {
			wbX := x + 44 + float32(math.Mod(g.elapsed*20.0+float64(fl.TrialNumber)*17, float64(w-104)))
			wbFrame := int(g.elapsed * 5.0)
			drawSpriteFrame(screen, g.wheelbarrowSheetImg, wbFrame, 4, wbX, slabFootY(wbX)-30, 32, false)
		}
	}

	if fl.IsChampion && fl.Phase != state.PhaseFailed && g.vipBadgeImg != nil {
		bob := float32(math.Sin(g.elapsed*2.4) * 1.2)
		drawSprite(screen, g.vipBadgeImg, x+6, y+h-20+bob, 34)
	}

	if fl.Phase == state.PhaseFailed {
		if g.flagErrorSheetImg != nil {
			flagFrame := int(g.elapsed * 5.0)
			drawSpriteFrame(screen, g.flagErrorSheetImg, flagFrame, 4, x+w-30, y+h-32, 28, false)
		}
		flCopy := fl
		g.addHit(fmt.Sprintf("failed_%d", fl.TrialNumber), x, y, w, h, func() {
			g.openFloorFailedMenu(b, flCopy, x+w-20, y)
		})
	} else if fl.Phase == state.PhaseCompleted {
		hasArtifacts := fl.Artifacts.TrainReportPDF != "" || fl.Artifacts.EdaPDF != "" || fl.RunID != ""
		bx, by := x+w-28, y+h-26
		bob := float32(0)
		if hasArtifacts {
			bob = float32(math.Sin(g.elapsed*2.2+float64(fl.TrialNumber)) * 1.3)
		}
		if g.briefcaseImg != nil {
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			bw, bh := g.briefcaseImg.Bounds().Dx(), g.briefcaseImg.Bounds().Dy()
			scale := 24.0 / float64(maxInt(bw, bh))
			op.GeoM.Scale(scale, scale)
			op.GeoM.Translate(float64(bx), float64(by+bob))
			if !hasArtifacts {
				op.ColorScale.Scale(0.65, 0.65, 0.70, 0.75)
			}
			screen.DrawImage(g.briefcaseImg, op)
		} else {
			fillRoundedRect(screen, bx, by, 22, 18, 5, color.RGBA{16, 185, 129, 95})
			g.drawText(screen, "↗", float64(bx+6), float64(by+3), 10, colEmerald)
		}
		g.checkHoverTip(bx, by, 24, 24, fmt.Sprintf("Abrir artefactos Trial %d", fl.TrialNumber))
		flCopy := fl
		g.addHit(fmt.Sprintf("brief_%d", fl.TrialNumber), bx, by, 24, 24, func() {
			g.openFloorBriefcaseMenu(b, flCopy, bx, by)
		})
	}
}

func (g *OverlayApp) openTowerActionsMenu(active *state.BuildingSnapshot, snap state.TowerSnapshot, x, y float32) {
	items := []menuItem{
		{label: "+ Launch Training YAML", onClick: func() { go g.pickAndSubmitYAML() }},
	}
	if active != nil {
		shortID := active.StudyID
		if len(shortID) > 12 {
			shortID = shortID[:12] + "…"
		}
		items = append(items, menuItem{
			label:   "ID: " + shortID + " (Copiar)",
			onClick: func() { copyTextToClipboard(active.StudyID) },
		})
		if active.Artifacts.EdaPDF != "" {
			items = append(items, menuItem{label: "Open EDA Report (PDF)", onClick: func() { g.openMLflowArtifact(active, active.MLflowRunID, active.Artifacts.EdaPDF) }})
		}
		if active.Artifacts.TrainReportPDF != "" {
			items = append(items, menuItem{label: "Open Training Report (PDF)", onClick: func() { g.openMLflowArtifact(active, active.MLflowRunID, active.Artifacts.TrainReportPDF) }})
		}
		if active.MLflowURL != "" {
			items = append(items, menuItem{label: "Open in MLflow", onClick: func() { openBrowserURL(active.MLflowURL) }})
		}
	}
	if len(snap.Buildings) > 1 {
		for i, b := range snap.Buildings {
			idx := i
			name := b.StudyName
			if len(name) > 18 {
				name = name[:17] + "…"
			}
			items = append(items, menuItem{
				label:   fmt.Sprintf("Switch: %s", name),
				onClick: func() { g.selectBuilding(idx) },
			})
		}
	}
	items = append(items, menuItem{label: "Compact Pill Mode", onClick: func() { g.toggleDiscrete() }})
	g.menu = &floatingMenu{title: "NeuralForge Tower", x: x, y: y, items: items}
}

func (g *OverlayApp) drawDiscretePill(screen *ebiten.Image, snap state.TowerSnapshot) {
	px, py := float32(8), float32(8)
	pw, ph := float32(236), float32(34)
	fillRoundedRect(screen, px+1, py+2, pw, ph, 17, colShadow)
	fillRoundedRect(screen, px, py, pw, ph, 17, colGlass)
	dotCol := colEmerald
	txt := "wTower · Ready"
	if len(snap.Buildings) > 0 {
		b := snap.Buildings[0]
		switch b.Phase {
		case state.PhaseFailed:
			dotCol = colCrimson
			txt = fmt.Sprintf("%s · Error", b.StudyName)
		case state.PhaseCompleted:
			dotCol = colGold
			scoreStr := formatMetricPct(b.BestValue)
			txt = fmt.Sprintf("VIP · %s %s", b.StudyName, scoreStr)
		default:
			dotCol = colCyan
			txt = fmt.Sprintf("%s · Ep %d/%d", b.StudyName, b.ActiveEpoch, maxInt(1, b.TotalEpochs))
		}
		if len(txt) > 25 {
			txt = txt[:24] + "…"
		}
	}
	pulse := float32(3.5 + math.Sin(g.elapsed*4.0)*0.9)
	vector.DrawFilledCircle(screen, px+15, py+17, pulse, dotCol, true)
	g.drawText(screen, txt, float64(px+26), float64(py+10), 10.2, colText)
	g.addHit("expand", px, py, pw, ph, func() { g.toggleDiscrete() })
}

func (g *OverlayApp) drawFloatingMenu(screen *ebiten.Image) {
	m := g.menu
	mw := float32(196)
	mh := float32(28 + len(m.items)*24)
	mx := float32(g.screenW) - mw - 14
	my := float32(38)
	if my+mh > float32(g.screenH-8) {
		my = float32(g.screenH) - mh - 8
	}
	fillRoundedRect(screen, mx+2, my+3, mw, mh, 10, colShadow)
	fillRoundedRect(screen, mx, my, mw, mh, 10, colDarkSlate)
	g.drawText(screen, m.title, float64(mx+10), float64(my+7), 10, colCyan)
	for i, it := range m.items {
		iy := my + 24 + float32(i*24)
		fillRoundedRect(screen, mx+6, iy, mw-12, 20, 6, colSurface)
		g.drawText(screen, it.label, float64(mx+12), float64(iy+4), 9.5, colText)
		itemCopy := it
		g.addHit(fmt.Sprintf("menu_%d", i), mx+6, iy, mw-12, 20, func() {
			itemCopy.onClick()
			g.menu = nil
		})
	}
}

func drawSprite(screen, img *ebiten.Image, x, y, targetW float32) {
	if img == nil {
		return
	}
	bw, bh := img.Bounds().Dx(), img.Bounds().Dy()
	if bw <= 0 || bh <= 0 {
		return
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	scale := float64(targetW) / float64(bw)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(img, op)
}

func drawSpriteFrame(screen, sheet *ebiten.Image, frameIdx, totalFrames int, x, y, targetW float32, flipX bool) {
	if sheet == nil || totalFrames <= 0 {
		return
	}
	sw, sh := sheet.Bounds().Dx(), sheet.Bounds().Dy()
	cw := sw / totalFrames
	if cw <= 0 || sh <= 0 {
		return
	}
	idx := ((frameIdx % totalFrames) + totalFrames) % totalFrames
	sub := sheet.SubImage(image.Rect(idx*cw, 0, (idx+1)*cw, sh)).(*ebiten.Image)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	scale := float64(targetW) / float64(cw)
	if flipX {
		op.GeoM.Scale(-scale, scale)
		op.GeoM.Translate(float64(x+targetW), float64(y))
	} else {
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(float64(x), float64(y))
	}
	screen.DrawImage(sub, op)
}

func (g *OverlayApp) drawModernWorker(screen *ebiten.Image, cx, groundY float32, vestCol color.RGBA, phaseOffset float64) {
	if g.workerSheetImg != nil {
		frameIdx := int(g.elapsed*5.0 + phaseOffset)
		flip := vestCol == colEmerald || vestCol == colPurple
		drawSpriteFrame(screen, g.workerSheetImg, frameIdx, 4, cx-21, groundY-42, 42, flip)
		return
	}
	drawSprite(screen, g.worker1Img, cx-18, groundY-44, 36)
}

func (g *OverlayApp) drawModernExcavator(screen *ebiten.Image, x, groundY float32, t float64) {
	if g.excavatorSheetImg != nil {
		frameIdx := int(t * 3.5)
		drawSpriteFrame(screen, g.excavatorSheetImg, frameIdx, 4, x-12, groundY-44, 52, false)
		return
	}
	drawSprite(screen, g.excavatorImg, x-10, groundY-34, 48)
}

func (g *OverlayApp) drawSmokePuffs(screen *ebiten.Image, originX, originY float32, baseCol color.RGBA, count int) {
	if g.smokeImg == nil {
		return
	}
	bw := float64(g.smokeImg.Bounds().Dx())
	for i := 0; i < count; i++ {
		life := math.Mod(g.elapsed*0.45+float64(i)/float64(count), 1.0)
		px := float64(originX) + math.Sin(g.elapsed*1.8+float64(i)*1.7)*7.0 + life*10.0
		py := float64(originY) - life*34.0
		targetW := 14.0 + life*22.0
		scale := targetW / bw
		alpha := float32(1.0-life) * (float32(baseCol.A) / 255.0)
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(px-targetW/2, py-targetW/2)
		op.ColorScale.Scale(float32(baseCol.R)/255.0*alpha, float32(baseCol.G)/255.0*alpha, float32(baseCol.B)/255.0*alpha, alpha)
		screen.DrawImage(g.smokeImg, op)
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
