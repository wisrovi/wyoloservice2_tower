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

### Version 0.2.17 - 2026-12-23
- Added inline `/artifact/view` proxy so briefcase links (`Informe PDF`, `Informe Web`, `EDA`, `config_train.yaml`, `inferencia`) open directly in the browser, fixed per-floor MLflow run links, and fixed Linux `Copiar Study ID` clipboard copy with visual toast feedback.

### Version 0.2.16 - 2026-12-23
- Prevented multi-trial studies from falsely completing between trials when `completed_trials < total_trials` or `active_trial` is still present.

### Version 0.2.15 - 2026-12-23
- Fixed rooftop helipad vertical alignment (`ry - dh + 10`) so the top floor's glass facade remains 100% visible beneath the crown.

### Version 0.2.14 - 2026-12-23
- Fixed premature floor jump when `mlflow_run_id` updates on the same `active_trial.trial_id`, ensuring real-time epoch progress stays on the active floor until the trial actually completes.

### Version 0.2.13 - 2026-12-23
- Cleaned rooftop emblem transparency (no background patch), replaced the floating flag with a grounded Avengers-style neon project marquee, aligned the unobstructed antenna pulse, and extended celebration confetti to 30 seconds across the full overlay.

### Version 0.2.12 - 2026-12-23
- Replaced the rooftop helipad `H` with the isometric NeuralForge project emblem, moved the elevator (`▲`/`▼` + floor range badge) to the unobstructed left side, and added mouse-wheel floor scrolling.

### Version 0.2.11 - 2026-12-23
- Fixed stacked floor spacing (`floorH = 34`) to match the 3D isometric floor sprite wall height so multi-floor buildings connect flush without floating gaps.

### Version 0.2.10 - 2026-12-23
- Fixed multi-floor (>5 trials) auto-scrolling in `cmd/overlay/draw_scene.go` so floors 6+ and the completed rooftop VIP helipad appear automatically as the tower grows.

### Version 0.2.9 - 2026-12-23
- Added a permanent 7-trial × 10-epoch step-by-step sandbox emulator (`POST /demo/step`) with a 3D hammer button (`hammer_demo.png`) supporting left-click (+1 step/epoch), right-click (jump floor/phase), and `demoButtonVisible` visibility toggle.

### Version 0.2.8 - 2026-12-23
- Fixed `resolvePhase` and `mergeStudy` to recognize `config.status` (`completed` / `failed`) as a completion/failure fallback when Control Server leaves root `state` as `STARTED`, ensuring floor 1 and skyline transitions finish reliably.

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
