# NeuralForge Tower (`wyoloservice2_tower`)

**NeuralForge Tower (`wTower`)** is a standalone, cross-platform desktop companion and smart training dispatcher for the **NeuralForge AI (`train_service2`)** ecosystem. It visualizes distributed vision training studies (`detect`, `segment`, `classify`) as a multi-floor building under construction—without stealing IDE focus or requiring VS Code to remain open.

## Key Technologies and Libraries
- **Go 1.22 (`cmd/wtower`, `pkg/*`):** Standalone host daemon, local HTTP/WebSocket gateway (`127.0.0.1:48731`), Kubernetes Control Server API client (`32442`), and MLflow artifact client (`23435`).
- **Ebiten v2 (`cmd/overlay`):** Hardware-accelerated 2D click-through transparent desktop overlay (`SetWindowMousePassthrough`) with X11/Win32 non-focus click/drag detection.
- **Gorilla WebSocket (`github.com/gorilla/websocket`):** Real-time snapshot streaming between `wtower` and the embedded overlay binary (`//go:embed embed_overlay.bin`).
- **Cloudflare CDN (`cloudflare-cdn/`):** Lightweight binary distribution with SHA-256 verification (`version.json`) for `wyoloservice2_extension`.
- **Docker (`golang:1.22`):** Containerized unit testing (`run_tests.sh`), coverage reporting (`coverage.sh`), and cross-compilation (`docker/Dockerfile.builder`).

## Architecture Overview

```mermaid
flowchart LR
    VSC[wyoloservice2_extension] -->|POST /train or /watch| WT[wtower Host Daemon :48731]
    WT -->|POST /train & GET /study| API[NeuralForge K8s API :32442]
    WT -->|Artifacts & Best Record| MLF[MLflow Server :23435]
    WT <-->|WebSocket TowerSnapshot| OV[Ebiten Overlay wTower]
    WT -.->|Optional Productivity Events| WPK[wpokemon Local Hook]
```

## Running Unit Tests (Docker)

All unit tests run inside a Docker container:

```bash
bash run_tests.sh
bash coverage.sh
```

## Changelog

### Version 0.2.7 - 2026-12-22
- Unified floor construction into a single 10-stage 3D isometric sprite sheet (`floor_iso_sheet.png`) derived directly from `floor_done.png`, eliminating mixed sprite artifacts.

### Version 0.2.6 - 2026-12-22
- Constrained indoor silhouettes inside 3D walls, removed moving sweep bars, restored 3D isometric helipad rooftop, fixed per-floor briefcase MLflow artifact links, and added Study ID visibility + clipboard copy.

### Version 0.2.5 - 2026-12-22
- Added an animated 4-frame 3D order mailbox (`mailbox_sheet.png`) to the idle `+ Train` badge with waving flag, status LED, and hover envelope peek.

### Version 0.2.4 - 2026-12-22
- Unified `floor_done.png` to the exact 3D isometric perspective of `floor_columns.png` / `floor_building.png` and added progressive left-to-right 3D reveal (`drawPartial3D`) per epoch.

### Version 0.2.3 - 2026-12-22
- Restored the photorealistic 3D architectural glass floor sprites with smooth progressive cross-fade, sleek ground plinth, and a 4-frame rolling delivery truck (`truck_sheet.png`) with `easeOutCubic` braking.

### Version 0.2.2 - 2026-12-22
- Redesigned tower proportions into a sleek 6-bay vertical glass skyscraper with tall lobby entrance, 10-step progressive floor construction sheet (`floor_progress_sheet.png`, every 10% of epochs), `easeOutCubic`/`easeInOutSine`/`easeOutBack` modern animations, and natural walking/pausing interior office silhouettes.

### Version 0.2.1 - 2026-12-22
- Unified all sprites to a coherent 2.5D frontal-architectural style, added grounded crane mast and continuous scaffold, living office silhouettes inside completed floors, multi-worker + wheelbarrow patrolling, prominent headquarters rooftop with waving flag, `ebiten.WindowPosition()` drag fix, and per-trial MLflow `GetStudyTrialRuns` metrics.

### Version 0.2.0 - 2026-12-22
- Added per-trial metrics and MLflow run isolation, construction-metaphor failure classification with animated warning flag and full-floor tooltips, 3D isometric EDA/concrete foundations, combined Avengers-style rooftop with helipad + satellite telemetry + `VIP` badge, larger 3D artifact briefcase, exterior construction hoist, living floor animations, and enriched compact pill mode.

### Version 0.1.1 - 2026-12-22
- Fixed `DiscreteMode` (Compact Pill Mode) and building selection (`ActiveIdx`) being overwritten by periodic daemon WebSocket snapshots in `cmd/overlay`, so collapsing the overlay now persists until the user expands it again.

### Version 0.1.0 - 2026-12-21
- Initial standalone Go host daemon, NeuralForge API + MLflow clients, state machine, Ebiten building overlay, and Cloudflare CDN manifest.
