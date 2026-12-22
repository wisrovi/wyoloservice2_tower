# Changelog

All notable changes to `wyoloservice2_tower` will be documented in this file.

## [0.2.7] - 2026-12-22
### Fixed
- Replaced dual-sprite cropping during floor construction with a unified 10-stage 3D isometric sprite sheet (`floor_iso_sheet.png`) built directly from `floor_done.png`'s geometry, eliminating visual sprite mixing and showing clean bay-by-bay 3D progress as epochs advance.

## [0.2.6] - 2026-12-22
### Changed
- Constrained indoor office silhouettes inside the 3D isometric glass walls (`48px` padding + isometric floor slope) and removed the distracting moving sweep bars.
- Restored the 3D isometric rooftop helipad (`rooftop_combined.png`) aligned to `floor_done.png`.
### Fixed
- Fixed per-floor briefcase artifact discovery (`fetchArtifacts` per floor `RunID` + fallback to study artifacts), dynamic MLflow host resolution, and added Study ID display & one-click clipboard copy in menus and header tooltip.

## [0.2.5] - 2026-12-22
### Added
- Animated 4-frame 3D corporate order mailbox (`mailbox_sheet.png`) for the idle `+ Train` badge with waving flag, ready LED, and envelope peek on hover.

## [0.2.4] - 2026-12-22
### Changed
- Rebuilt `floor_done.png` in the exact same 3D isometric corner-toward-viewer perspective as `floor_columns.png` and `floor_building.png` (eliminating the frontal 2D jump upon floor completion).
- Added progressive left-to-right 3D curtain-wall reveal (`drawPartial3D`) across `floor_columns` → `floor_building` → `floor_done` as epochs advance.

## [0.2.3] - 2026-12-22
### Changed
- Restored the photorealistic 3D architectural glass office floor sprites (`floor_columns`, `floor_building`, `floor_done`) with smooth progressive cross-fade across training stages instead of flat container-style boxes.
- Replaced the container-like ground box with a sleek architectural plinth/curb and replaced the static truck with an animated 4-frame rolling delivery truck (`truck_sheet.png`) decelerating smoothly (`easeOutCubic`) onto the site curb.

## [0.2.2] - 2026-12-22
### Changed
- Redesigned building proportions (`bldW=192`, `floorH=54`, flush stacking) into a sleek 6-bay vertical glass curtain-wall skyscraper with a tall glass lobby podium (`foundation_concrete.png`) instead of wide horizontal train-car blocks.
- Added a 10-stage progressive floor sprite sheet (`floor_progress_sheet.png`) advancing smoothly per 10% of epochs, with `easeOutCubic` glass panel lock-in glow, `easeInOutSine` crane kinematics with pendulum cable sway, `easeOutBack` rooftop entrance, natural walking/pausing office silhouettes, and gravity-faded welding sparks.

## [0.2.1] - 2026-12-22
### Changed
- Unified all building sprites (`floor_columns`, `floor_building`, `floor_done`, `foundation_eda`, `foundation_concrete`, `rooftop_combined`, `flag_corp_sheet`) into a single coherent 2.5D frontal-architectural perspective.
- Replaced floating left hoist with a grounded continuous scaffold + access ladder + safety walkway, and anchored the tower crane mast to the ground concrete footing pad.
- Added 2 walking office silhouettes and room lighting inside completed floors, multi-worker patrolling + wheelbarrow across active floors, and a prominent headquarters rooftop marquee with large project icon, readable name, and continuously waving corporate flag.
### Fixed
- Fixed window drag/interaction loss after moving the overlay by syncing hit-testing to `ebiten.WindowPosition()`.
- Added `MLflowClient.GetStudyTrialRuns` so each Optuna trial floor resolves its own individual MLflow run and metric score.

## [0.2.0] - 2026-12-22
### Added
- Per-trial metrics (`MetricLabel` + individual `Score`/`RunID`/`Artifacts` preservation), construction-metaphor failure classifier (`ErrCatData`, `ErrCatVRAM`, `ErrCatNaN`, `ErrCatTimeout`, `ErrCatConfig`, `ErrCatGeneric`), and MLflow `GetRunMetricsAndStatus`.
- New 3D isometric sprites: combined Avengers-style rooftop (`rooftop_combined.png` with helipad + satellite dish + central pedestal), 3D EDA/concrete foundations (`foundation_eda.png`, `foundation_concrete.png`), larger 3D briefcase (`briefcase.png`), golden `VIP` badge (`vip_badge.png`), and 4-frame waving error flag (`flag_error_sheet.png`).
- Living floor overlays (window lights, glass sheen, inauguration cascade, welding sparks, exterior hoist, purple XAI scanner beam), clickable failed-floor menu + full-floor tooltips, failure audio alert, and enriched compact pill mode.

## [0.1.1] - 2026-12-22
### Fixed
- Preserved user-toggled `DiscreteMode` (Compact Pill Mode) and selected building (`ActiveIdx`) across WebSocket snapshot updates in `cmd/overlay`, preventing the collapsed pill from uncollapsing automatically.

## [0.1.0] - 2026-12-21
### Added
- Initial architecture for **NeuralForge Tower (`wTower`)**: standalone Go host daemon (`cmd/wtower`), HTTP/WebSocket local gateway (`127.0.0.1:48731`), NeuralForge Kubernetes API (`32442`) + MLflow (`23435`) clients, and Ebiten click-through desktop building overlay (`cmd/overlay`).
- Multi-study district view, per-trial floor construction, EDA foundation status, I+D forensics scanner, interactive briefcases for MLflow artifacts (`eda.pdf`, `*_report.pdf`, `inference_examples/*.py`), and Cloudflare CDN distribution manifest.
