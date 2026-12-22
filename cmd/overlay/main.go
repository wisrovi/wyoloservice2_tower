package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/goregular"

	"wyoloservice2_tower/pkg/state"
)

//go:embed assets
var embeddedAssets embed.FS

type menuItem struct {
	label   string
	onClick func()
}

type floatingMenu struct {
	title string
	x, y  float32
	items []menuItem
}

// OverlayApp implements ebiten.Game for NeuralForge Tower.
type OverlayApp struct {
	mu            sync.RWMutex
	snap          state.TowerSnapshot
	apiBase       string
	wsURL         string
	screenW       int
	screenH       int
	plotX         int
	plotY         int
	draggingPlot  bool
	winX          int
	winY          int
	dragStartWinX int
	dragStartWinY int
	dragStartCurX int
	dragStartCurY int
	pressLocalX   int
	pressLocalY   int
	didDrag       bool
	wasClicking   bool
	mousePassthrough bool
	hits          []hitRect
	menu          *floatingMenu
	floorOffset   int
	elapsed       float64
	confetti      []confettiDot
	lastPhase     state.Phase
	fontSource    *text.GoTextFaceSource
	nfIcon        *ebiten.Image
	worker1Img    *ebiten.Image
	worker2Img    *ebiten.Image
	truckImg              *ebiten.Image
	truckSheetImg         *ebiten.Image
	mailboxSheetImg       *ebiten.Image
	excavatorImg      *ebiten.Image
	smokeImg          *ebiten.Image
	workerSheetImg    *ebiten.Image
	excavatorSheetImg *ebiten.Image
	craneImg            *ebiten.Image
	tableImg            *ebiten.Image
	craneSheetImg       *ebiten.Image
	wheelbarrowSheetImg *ebiten.Image
	floorColsImg          *ebiten.Image
	floorBuildImg         *ebiten.Image
	floorDoneImg          *ebiten.Image
	floorProgressSheetImg *ebiten.Image
	floorIsoSheetImg      *ebiten.Image
	rooftopImg            *ebiten.Image
	foundationEdaImg      *ebiten.Image
	foundationConcreteImg *ebiten.Image
	briefcaseImg          *ebiten.Image
	vipBadgeImg           *ebiten.Image
	flagErrorSheetImg     *ebiten.Image
	flagCorpSheetImg      *ebiten.Image
	hoverTip              string
	floorAnim             map[string]float64
	floorLastStage        map[string]int
	floorSparkAt          map[string]float64
	inaugurateAt          float64
	prefs                 state.OverlayPreferences
	sfx                   *soundFX
	screenshotOut string
	frameCount    int
}

func newOverlayApp(wsURL, apiBase, screenshotOut string) *OverlayApp {
	sw, sh := ebiten.Monitor().Size()
	if sw <= 0 || sh <= 0 {
		sw, sh = 1920, 1080
	}
	var src *text.GoTextFaceSource
	if fontRaw, err := embeddedAssets.ReadFile("assets/font.ttf"); err == nil {
		src, _ = text.NewGoTextFaceSource(bytes.NewReader(fontRaw))
	}
	if src == nil {
		src, _ = text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	}
	loadEmbeddedImg := func(name string) *ebiten.Image {
		if raw, err := embeddedAssets.ReadFile(name); err == nil {
			if decoded, _, err := image.Decode(bytes.NewReader(raw)); err == nil {
				return ebiten.NewImageFromImage(decoded)
			}
		}
		return nil
	}
	const winW, winH = 340, 456
	return &OverlayApp{
		wsURL:         wsURL,
		apiBase:       apiBase,
		screenW:       winW,
		screenH:       winH,
		plotX:         0,
		plotY:         0,
		winX:          sw - winW - 24,
		winY:          sh - winH - 48,
		fontSource:    src,
		nfIcon:        loadEmbeddedImg("assets/neuralforge_icon.png"),
		worker1Img:    loadEmbeddedImg("assets/worker_1.png"),
		worker2Img:    loadEmbeddedImg("assets/worker_2.png"),
		truckImg:          loadEmbeddedImg("assets/truck.png"),
		truckSheetImg:     loadEmbeddedImg("assets/truck_sheet.png"),
		mailboxSheetImg:   loadEmbeddedImg("assets/mailbox_sheet.png"),
		excavatorImg:      loadEmbeddedImg("assets/excavator.png"),
		smokeImg:          loadEmbeddedImg("assets/smoke.png"),
		workerSheetImg:    loadEmbeddedImg("assets/worker_sheet.png"),
		excavatorSheetImg: loadEmbeddedImg("assets/excavator_sheet.png"),
		craneImg:            loadEmbeddedImg("assets/crane.png"),
		tableImg:            loadEmbeddedImg("assets/table.png"),
		craneSheetImg:       loadEmbeddedImg("assets/crane_sheet.png"),
		wheelbarrowSheetImg: loadEmbeddedImg("assets/wheelbarrow_sheet.png"),
		floorColsImg:          loadEmbeddedImg("assets/floor_columns.png"),
		floorBuildImg:         loadEmbeddedImg("assets/floor_building.png"),
		floorDoneImg:          loadEmbeddedImg("assets/floor_done.png"),
		floorProgressSheetImg: loadEmbeddedImg("assets/floor_progress_sheet.png"),
		floorIsoSheetImg:      loadEmbeddedImg("assets/floor_iso_sheet.png"),
		rooftopImg:            loadEmbeddedImg("assets/rooftop_combined.png"),
		foundationEdaImg:      loadEmbeddedImg("assets/foundation_eda.png"),
		foundationConcreteImg: loadEmbeddedImg("assets/foundation_concrete.png"),
		briefcaseImg:          loadEmbeddedImg("assets/briefcase.png"),
		vipBadgeImg:           loadEmbeddedImg("assets/vip_badge.png"),
		flagErrorSheetImg:     loadEmbeddedImg("assets/flag_error_sheet.png"),
		flagCorpSheetImg:      loadEmbeddedImg("assets/flag_corp_sheet.png"),
		floorAnim:             make(map[string]float64),
		floorLastStage:        make(map[string]int),
		floorSparkAt:          make(map[string]float64),
		sfx:                   newSoundFX(),
		screenshotOut: screenshotOut,
	}
}

func (g *OverlayApp) getSnapshot() state.TowerSnapshot {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.snap
}

func (g *OverlayApp) connectWS() {
	for {
		conn, _, err := websocket.DefaultDialer.Dial(g.wsURL, nil)
		if err != nil {
			time.Sleep(1500 * time.Millisecond)
			continue
		}
		for {
			var next state.TowerSnapshot
			if err := conn.ReadJSON(&next); err != nil {
				_ = conn.Close()
				break
			}
			g.mu.Lock()
			g.applySnapshotLocked(next)
			g.mu.Unlock()
		}
	}
}

func (g *OverlayApp) applySnapshotLocked(next state.TowerSnapshot) {
	for i := range next.Buildings {
		for _, prev := range g.snap.Buildings {
			if prev.StudyID == next.Buildings[i].StudyID && prev.OrderTruck.Active && next.Buildings[i].OrderTruck.Active {
				next.Buildings[i].OrderTruck.Progress = prev.OrderTruck.Progress
			}
		}
	}
	if len(next.Buildings) > 0 {
		b := next.Buildings[0]
		if b.OrderTruck.Active && (len(g.snap.Buildings) == 0 || !g.snap.Buildings[0].OrderTruck.Active) {
			g.sfx.PlayTruckArrive(next.SoundEnabled)
		}
		if b.Phase == state.PhaseCompleted && g.lastPhase != state.PhaseCompleted {
			g.sfx.PlayInaugurate(next.SoundEnabled)
			g.inaugurateAt = g.elapsed
			g.spawnConfettiLocked()
		} else if b.Phase == state.PhaseFailed && g.lastPhase != state.PhaseFailed {
			g.sfx.PlayFloorFailed(next.SoundEnabled)
		}
		g.lastPhase = b.Phase
	}
	g.prefs.Apply(&next)
	g.snap = next
}

func (g *OverlayApp) spawnConfettiLocked() {
	cols := []color.RGBA{colGold, colCyan, colEmerald, colPurple}
	px, py := float64(g.plotX+165), float64(g.plotY+80)
	for i := 0; i < 40; i++ {
		g.confetti = append(g.confetti, confettiDot{
			x:  px,
			y:  py,
			vx: (rand.Float64() - 0.5) * 180,
			vy: -rand.Float64()*140 - 40,
			col: cols[i%len(cols)],
		})
	}
}

// Update advances animations, truck motion, confetti, and click/drag hit-testing.
func (g *OverlayApp) Update() error {
	dt := 1.0 / 60.0
	g.elapsed += dt
	g.frameCount++

	g.mu.Lock()
	if len(g.snap.Buildings) > 0 {
		for i := range g.snap.Buildings {
			if g.snap.Buildings[i].OrderTruck.Active {
				g.snap.Buildings[i].OrderTruck.Progress += dt * 0.45
				if g.snap.Buildings[i].OrderTruck.Progress >= 1.0 {
					g.snap.Buildings[i].OrderTruck.Active = false
				}
			}
		}
	}
	for i := len(g.confetti) - 1; i >= 0; i-- {
		g.confetti[i].x += g.confetti[i].vx * dt
		g.confetti[i].y += g.confetti[i].vy * dt
		g.confetti[i].vy += 260 * dt
		if g.confetti[i].y > float64(g.screenH) {
			g.confetti = append(g.confetti[:i], g.confetti[i+1:]...)
		}
	}
	g.mu.Unlock()

	cx, cy := ebiten.CursorPosition()
	clicking := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	scx, scy, globalClicking := getLeftClickPos()
	wx, wy := ebiten.WindowPosition()
	if !g.draggingPlot {
		g.winX, g.winY = wx, wy
	}
	relX, relY := float32(scx-wx), float32(scy-wy)

	overUI := g.draggingPlot || g.isOverInteractive(relX, relY)
	wantPassthrough := !overUI
	if wantPassthrough != g.mousePassthrough {
		g.mousePassthrough = wantPassthrough
		ebiten.SetWindowMousePassthrough(wantPassthrough)
	}
	if globalClicking && overUI && !clicking {
		clicking = true
	}

	if clicking && !g.wasClicking && overUI {
		g.draggingPlot = true
		g.didDrag = false
		g.dragStartWinX = wx
		g.dragStartWinY = wy
		g.dragStartCurX = scx
		g.dragStartCurY = scy
		g.pressLocalX = int(relX)
		g.pressLocalY = int(relY)
		if g.pressLocalX == 0 && g.pressLocalY == 0 {
			g.pressLocalX = cx
			g.pressLocalY = cy
		}
	} else if clicking && g.draggingPlot {
		dx := scx - g.dragStartCurX
		dy := scy - g.dragStartCurY
		if dx*dx+dy*dy > 16 {
			g.didDrag = true
			g.winX = g.dragStartWinX + dx
			g.winY = g.dragStartWinY + dy
			ebiten.SetWindowPosition(g.winX, g.winY)
		}
	} else if !clicking && g.wasClicking {
		g.draggingPlot = false
		g.winX, g.winY = ebiten.WindowPosition()
		if !g.didDrag {
			handled := false
			for i := len(g.hits) - 1; i >= 0; i-- {
				h := g.hits[i]
				if float32(g.pressLocalX) >= h.x && float32(g.pressLocalX) <= h.x+h.w && float32(g.pressLocalY) >= h.y && float32(g.pressLocalY) <= h.y+h.h {
					h.action()
					handled = true
					break
				}
			}
			if !handled {
				g.menu = nil
			}
		}
	}
	g.wasClicking = clicking
	return nil
}

// Draw renders the scene and captures a PNG screenshot if --screenshot-out is set.
func (g *OverlayApp) Draw(screen *ebiten.Image) {
	screen.Clear()
	g.DrawScene(screen)
	if g.screenshotOut != "" && g.frameCount == 25 {
		if f, err := os.Create(g.screenshotOut); err == nil {
			_ = png.Encode(f, screen)
			_ = f.Close()
		}
	}
}

// Layout returns the overlay logical viewport size.
func (g *OverlayApp) Layout(outsideWidth, outsideHeight int) (int, int) {
	return g.screenW, g.screenH
}

func (g *OverlayApp) isOverInteractive(lx, ly float32) bool {
	if g.menu != nil {
		mw := float32(196)
		mh := float32(28 + len(g.menu.items)*24)
		mx := float32(g.screenW) - mw - 14
		my := float32(38)
		if my+mh > float32(g.screenH-8) {
			my = float32(g.screenH) - mh - 8
		}
		if lx >= mx && lx <= mx+mw && ly >= my && ly <= my+mh {
			return true
		}
	}
	for _, h := range g.hits {
		if lx >= h.x && lx <= h.x+h.w && ly >= h.y && ly <= h.y+h.h {
			return true
		}
	}
	return false
}

func (g *OverlayApp) selectBuilding(idx int) {
	g.mu.Lock()
	g.snap.ActiveIdx = idx
	g.prefs.SelectBuilding(g.snap.Buildings, idx)
	g.floorOffset = 0
	g.mu.Unlock()
}

func (g *OverlayApp) scrollFloors(delta, total int) {
	next := g.floorOffset + delta
	if next < 0 {
		next = 0
	}
	if next > maxInt(0, total-5) {
		next = maxInt(0, total-5)
	}
	g.floorOffset = next
}

func (g *OverlayApp) toggleDiscrete() {
	g.mu.Lock()
	g.snap.DiscreteMode = g.prefs.ToggleDiscrete(g.snap.DiscreteMode)
	g.mu.Unlock()
}

func mlflowBaseFromBuilding(b *state.BuildingSnapshot) string {
	if b != nil && b.MLflowURL != "" {
		if u, err := url.Parse(b.MLflowURL); err == nil && u.Scheme != "" && u.Host != "" {
			return u.Scheme + "://" + u.Host
		}
	}
	return "http://192.168.10.252:23435"
}

func (g *OverlayApp) openMLflowArtifact(b *state.BuildingSnapshot, runID, path string) {
	if runID == "" || path == "" {
		return
	}
	base := mlflowBaseFromBuilding(b)
	u := fmt.Sprintf("%s/get-artifact?path=%s&run_uuid=%s",
		base, url.QueryEscape(path), url.QueryEscape(runID))
	openBrowserURL(u)
}

func copyTextToClipboard(text string) {
	if text == "" {
		return
	}
	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/c", "clip")
		cmd.Stdin = bytes.NewBufferString(text)
		_ = cmd.Run()
		return
	}
	for _, bin := range [][]string{{"wl-copy"}, {"xclip", "-selection", "clipboard"}, {"xsel", "--clipboard", "--input"}} {
		if p, err := exec.LookPath(bin[0]); err == nil {
			cmd := exec.Command(p, bin[1:]...)
			cmd.Stdin = bytes.NewBufferString(text)
			if cmd.Run() == nil {
				return
			}
		}
	}
}

func (g *OverlayApp) openFloorBriefcaseMenu(b *state.BuildingSnapshot, fl state.FloorState, x, y float32) {
	runID := fl.RunID
	if runID == "" {
		runID = b.MLflowRunID
	}
	edaPDF := fl.Artifacts.EdaPDF
	if edaPDF == "" {
		edaPDF = b.Artifacts.EdaPDF
	}
	reportPDF := fl.Artifacts.TrainReportPDF
	if reportPDF == "" {
		reportPDF = b.Artifacts.TrainReportPDF
	}
	cfgYAML := fl.Artifacts.ConfigTrainYAML
	if cfgYAML == "" {
		cfgYAML = b.Artifacts.ConfigTrainYAML
	}

	var items []menuItem
	if edaPDF != "" && runID != "" {
		items = append(items, menuItem{label: "Ver EDA (eda.pdf)", onClick: func() { g.openMLflowArtifact(b, runID, edaPDF) }})
	}
	if reportPDF != "" && runID != "" {
		items = append(items, menuItem{label: "Ver Informe PDF", onClick: func() { g.openMLflowArtifact(b, runID, reportPDF) }})
	}
	if cfgYAML != "" && runID != "" {
		items = append(items, menuItem{label: "Ver config_train.yaml", onClick: func() { g.openMLflowArtifact(b, runID, cfgYAML) }})
	}

	mlURL := b.MLflowURL
	if mlURL == "" {
		base := mlflowBaseFromBuilding(b)
		if b.MLflowExpID != "" && runID != "" {
			mlURL = fmt.Sprintf("%s/#/experiments/%s/runs/%s", base, b.MLflowExpID, runID)
		} else {
			mlURL = base
		}
	}
	items = append(items,
		menuItem{label: "Abrir en MLflow", onClick: func() { openBrowserURL(mlURL) }},
		menuItem{label: "Copiar Study ID", onClick: func() { copyTextToClipboard(b.StudyID) }},
		menuItem{label: "Cerrar menu", onClick: func() {}},
	)
	shortID := b.StudyID
	if len(shortID) > 8 {
		shortID = shortID[:8]
	}
	g.menu = &floatingMenu{title: fmt.Sprintf("Trial %d · %s", fl.TrialNumber, shortID), x: x, y: y, items: items}
}

func (g *OverlayApp) openFloorFailedMenu(b *state.BuildingSnapshot, fl state.FloorState, x, y float32) {
	catLabel := state.ErrorBannerLabel(fl.ErrorCategory)
	items := []menuItem{
		{label: catLabel, onClick: func() {}},
	}
	if b.MLflowURL != "" {
		items = append(items, menuItem{label: "Abrir en MLflow", onClick: func() { openBrowserURL(b.MLflowURL) }})
	}
	items = append(items,
		menuItem{label: "Relanzar YAML", onClick: func() { go g.pickAndSubmitYAML() }},
		menuItem{label: "Cerrar menu", onClick: func() {}},
	)
	g.menu = &floatingMenu{title: fmt.Sprintf("Trial %d · Fallo", fl.TrialNumber), x: x, y: y, items: items}
}

func (g *OverlayApp) openBriefcaseMenu(b *state.BuildingSnapshot, x, y float32) {
	items := []menuItem{
		{label: "Ver EDA (eda.pdf)", onClick: func() { g.openMLflowArtifact(b, b.MLflowRunID, b.Artifacts.EdaPDF) }},
		{label: "Ver Informe PDF", onClick: func() { g.openMLflowArtifact(b, b.MLflowRunID, b.Artifacts.TrainReportPDF) }},
		{label: "Abrir en MLflow", onClick: func() { openBrowserURL(b.MLflowURL) }},
	}
	if len(b.Artifacts.InferenceExamples) > 0 {
		items = append(items, menuItem{
			label:   "Ver infer_wyolo.py",
			onClick: func() { g.openMLflowArtifact(b, b.MLflowRunID, b.Artifacts.InferenceExamples[0]) },
		})
	}
	items = append(items, menuItem{label: "Cerrar menu", onClick: func() {}})
	g.menu = &floatingMenu{title: "Azotea · " + b.StudyName, x: x, y: y, items: items}
}

func (g *OverlayApp) openHutMenu(x, y float32) {
	items := []menuItem{
		{label: "+ Lanzar .yaml local", onClick: func() { go g.pickAndSubmitYAML() }},
		{label: "Modo Discreto", onClick: func() { g.toggleDiscrete() }},
		{label: "Apagar wTower", onClick: func() { go func() { _, _ = http.Post(g.apiBase+"/shutdown", "application/json", nil) }() }},
		{label: "Cerrar menu", onClick: func() {}},
	}
	g.menu = &floatingMenu{title: "Caseta de Obra w", x: x, y: y, items: items}
}

func (g *OverlayApp) toggleSkylineMenu(x, y float32) {
	snap := g.getSnapshot()
	var items []menuItem
	for _, s := range snap.Skyline {
		sc := s
		items = append(items, menuItem{
			label:   fmt.Sprintf("%s (%.2f)", sc.StudyName, sc.BestValue),
			onClick: func() { openBrowserURL(sc.MLflowURL) },
		})
	}
	if len(items) == 0 {
		items = append(items, menuItem{label: "Sin obras previas", onClick: func() {}})
	}
	items = append(items, menuItem{label: "Cerrar", onClick: func() {}})
	g.menu = &floatingMenu{title: "Skyline NeuralForge", x: x, y: y, items: items}
}

func (g *OverlayApp) pickAndSubmitYAML() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("powershell", "-NoProfile", "-Command",
			"Add-Type -AssemblyName System.Windows.Forms; $f = New-Object System.Windows.Forms.OpenFileDialog; $f.Filter='YAML|*.yaml;*.yml'; if($f.ShowDialog() -eq 'OK'){ $f.FileName }")
	} else {
		cmd = exec.Command("zenity", "--file-selection", "--title=Select NeuralForge Training YAML", "--file-filter=*.yaml *.yml")
	}
	out, err := cmd.Output()
	if err != nil {
		return
	}
	path := string(bytes.TrimSpace(out))
	if path == "" {
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	body, _ := json.Marshal(map[string]string{
		"yaml":     string(raw),
		"filename": path,
		"origin":   "local",
	})
	resp, err := http.Post(g.apiBase+"/train", "application/json", bytes.NewReader(body))
	if err == nil && resp != nil {
		_ = resp.Body.Close()
	}
}

func openBrowserURL(rawURL string) {
	if rawURL == "" {
		return
	}
	if runtime.GOOS == "windows" {
		_ = exec.Command("cmd", "/c", "start", rawURL).Start()
	} else {
		_ = exec.Command("xdg-open", rawURL).Start()
	}
}

func main() {
	wsURL := flag.String("ws", "ws://127.0.0.1:48731/ws", "wtower WebSocket URL")
	apiBase := flag.String("api", "http://127.0.0.1:48731", "wtower HTTP API URL")
	screenshotOut := flag.String("screenshot-out", "", "Optional PNG path for automated visual audit")
	flag.Parse()

	app := newOverlayApp(*wsURL, *apiBase, *screenshotOut)
	go app.connectWS()

	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowFloating(true)
	ebiten.SetWindowMousePassthrough(true)
	app.mousePassthrough = true
	ebiten.SetWindowSize(app.screenW, app.screenH)
	ebiten.SetWindowPosition(app.winX, app.winY)
	ebiten.SetWindowTitle("NeuralForge Tower")

	op := &ebiten.RunGameOptions{
		ScreenTransparent: true,
		SkipTaskbar:       true,
	}
	if err := ebiten.RunGameWithOptions(app, op); err != nil {
		log.Fatalf("overlay exited: %v", err)
	}
}
