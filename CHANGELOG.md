# Changelog

Notable changes to the generated dashboards and their delivery. Versions are git
tags (`vX.Y.Z`, no GitHub Releases); homelab pins one by `semver` in its
`OCIRepository`. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

New entries go at the top of `[Unreleased]`. Released sections are append-only.
Cutting a release renames `[Unreleased]` to `[X.Y.Z] - YYYY-MM-DD` and adds a
fresh empty `[Unreleased]`.

## [Unreleased]

### Changed

- CI lints with golangci-lint (`lint: true` on the shared `check.yml`) using
  the new `.golangci.yml`, which replaces the `gofmt` and `go vet` steps;
  `make lint` runs the same linter. The tests no longer use unchecked type
  assertions.
- CI calls the shared workflows of `gha-workflows` (pinned at `b585c49`):
  `check.yml` replaces the inline test steps of `validate`, and new
  `security` (govulncheck) and `gitleaks` jobs run on every event. The
  repository-only checks move to a `generated` job. The `go` directive moves
  to 1.27.5, which fixes GO-2026-7038 in `encoding/json`.
- CI sends the merged coverage profile to SonarQube Cloud: `validate` runs
  `make coverage` and a new `sonar` job analyses pull requests and `main`
  through the shared `sonarqube.yml`. The project moves from automatic
  analysis, which cannot import coverage, to CI-based analysis.

## [0.10.0] - 2026-12-18

### Removed

- **Breaking:** the four Grafana-managed alert rules and every
  `GrafanaAlertRuleGroup` in `deploy/`. Alerts are VMAlert's in homelab; CI now
  fails if one reappears. homelab prunes the two groups on the pin bump (#53).
- The `.cursor/skills` symlink; the skill lives in `.agents/skills/` (#54).

### Added

- Twelve boards open with a **Firing alerts** table and mark firing alerts on
  every graph, read from VMAlert's `ALERTS` / `ALERTS_FOR_STATE` series (#52).
- `panels.Subtitle` (two panels) and `panels.Saturation`, yellow→red by peak on a
  0..1 scale (six utilization panels); a test requires min/max on any
  continuous color scheme (#51).

### Changed

- Business board: the product cache panels read go-redis's native metrics.
  Pool usage is `db_client_connection_count` by `db_client_connection_state`;
  the conn use-time panel becomes a per-command p95 from
  `db_client_operation_duration_seconds{db_system_name="redis"}`. Needs
  product-service with redisotel-native; the old `db_client_connections_*`
  series are gone from it (#57).
- Microservices board: "DB p95 by operation type" keeps only pgx series, so the
  cache's commands do not appear as an unlabelled line (#57).
- Kind e2e runs on Grafana 13.3.2, the version homelab runs (#51).
- Grafana Foundation SDK v0.0.20 → v0.0.22; empty panel descriptions are no
  longer emitted (#50).

## [0.9.3] - 2026-12-05

### Fixed

- Envoy Gateway board: drop `watchable_depth`, removed in Envoy Gateway v1.10 (#49).

## [0.9.2] - 2026-12-04

### Removed

- The Pigsty `pg-exporter-instance` board: Pigsty pg_exporter is not deployed
  and the CNPG boards cover PostgreSQL (#48).

### Fixed

- Every stat and gauge carries explicit thresholds instead of Grafana's
  green/red-at-80 default (#48).

## [0.9.1] - 2026-12-04

### Removed

- Business panels whose producer no longer exists (#47).

## [0.9.0] - 2026-12-04

### Added

- Temporal Worker Controller versioned-rollout board (#44).

### Changed

- Wide-panel layout on every board: one full-width or two half-width panels per
  row, enforced by `TestDashboardLayoutRule`; legend and metric-name fixes (#45).

## [0.8.0] - 2026-10-22

### Added

- Microservices: pool connection churn (#41).

## [0.7.0] - 2026-10-16

### Changed

- Query telemetry filters and groups by `application_name` (#40).

## [0.6.0] - 2026-10-15

### Added

- Query telemetry drill-down, load and real error rate (#39).

### Changed

- The dashboard catalog moves from README to `DASHBOARD.md` (#38).
- CI skips the Kind e2e on docs-only pull requests (#37).

## [0.5.0] - 2026-10-13

### Added

- PostgreSQL query telemetry board on pg_stat_ch / ClickHouse (#35).

## [0.4.0] - 2026-10-02

### Added

- Microservices OTel board: deploy markers, running versions and links (#34).

## [0.3.1] - 2026-10-02

### Fixed

- OTel pie charts show their legends (#33).
- Grafana-managed alerts leave NoData on a healthy cluster (#32).

## [0.3.0] - 2026-10-02

### Added

- Microservices OTel board ported 1:1 (#31).
- Dependabot for Go modules and actions (#27).

### Changed

- Go 1.27.1 (#26); README rewritten around tables (#29).

### Fixed

- Every panel gets a distinct id; Grafana rendered the first panel in every
  slot without one (#30).

### Removed

- Legacy JSON that nothing fetches (#28).

## [0.2.2] - 2026-09-30

### Fixed

- Kubernetes boards filter kube-state-metrics series on `exported_namespace` (#25).

## [0.2.1] - 2026-09-25

### Fixed

- Every target in a panel gets a distinct refId (#24).

## [0.2.0] - 2026-09-25

### Added

- Business board: p50, p95 and p99 for every histogram (#23).

## [0.1.0] - 2026-09-23

First tagged release of dashboards as code.

### Added

- 18 dashboards in 6 folders written in Go with the Grafana Foundation SDK (Dashboard v2),
  generated into Grafana Operator `GrafanaManifest` CRs and shipped as one OCI
  artifact for Flux (#15, #16, #17).
- Ported boards: Kubernetes cluster overview and workloads, the OTel
  microservices boards, Temporal and eight homelab boards (#17, #19, #21, #22).
- Project Agent Skill for single- and multi-agent work; CI and Kind e2e cover
  every dashboard (#18).

### Changed

- Generated output grouped by domain (#20).

### Fixed

- Ship dashboards as `GrafanaManifest`: `GrafanaDashboard` cannot carry a v2
  payload. Query variables Grafana can resolve (#21).

Before v0.1.0 the repository held hand-made JSON dashboards (CNPG, pg_stat_io,
Temporal, SLOs, platform boards; #1–#14). Two of them stay under `dashboard/`
because homelab fetches them by raw URL.

[Unreleased]: https://github.com/duynhlab/grafana-dashboards/compare/v0.9.3...HEAD
[0.9.3]: https://github.com/duynhlab/grafana-dashboards/compare/v0.9.2...v0.9.3
[0.9.2]: https://github.com/duynhlab/grafana-dashboards/compare/v0.9.1...v0.9.2
[0.9.1]: https://github.com/duynhlab/grafana-dashboards/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/duynhlab/grafana-dashboards/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/duynhlab/grafana-dashboards/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/duynhlab/grafana-dashboards/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/duynhlab/grafana-dashboards/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/duynhlab/grafana-dashboards/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/duynhlab/grafana-dashboards/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/duynhlab/grafana-dashboards/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/duynhlab/grafana-dashboards/compare/v0.2.2...v0.3.0
[0.2.2]: https://github.com/duynhlab/grafana-dashboards/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/duynhlab/grafana-dashboards/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/duynhlab/grafana-dashboards/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/duynhlab/grafana-dashboards/releases/tag/v0.1.0
