---
name: grafana-foundation-sdk
description: >-
  Build, port, review, or test Grafana dashboards and alert rules as Go code with the
  Grafana Foundation SDK (dashboardv2) in this repository. Use for any change under
  internal/, cmd/generate, generated/, deploy/, test/, or .github/workflows/as-code.yml;
  for the Kubernetes, PostgreSQL (CNPG, pg_stat_ch), PGDog, and Temporal
  domains; for Flux OCI delivery, Grafana Operator CRs, or the Kind e2e. Also use when
  several agents split dashboard work in parallel. Never edit legacy JSON in dashboard/.
metadata:
  short-description: Grafana dashboards and alerts as Go (Foundation SDK dashboardv2)
  version: "2"
---

# Grafana Foundation SDK (dashboardv2)

This repository defines Grafana dashboards and alert rules as Go code, renders them
with `go run ./cmd/generate`, and ships the result to Grafana through Flux OCI
artifacts and the Grafana Operator. Go under `internal/` is the only source of truth.

## Invariants

- Never edit files under `dashboard/`. They are frozen legacy JSON kept for porting.
- Never hand-edit `generated/` or `deploy/`. Run `make generate`; commit the output.
- Use `dashboardv2` (`dashboard.grafana.app/v2`), not `dashboard` v1 or `dashboardv2beta1`.
- Dashboard UID equals the K8s manifest name passed to `dashboardv2.Manifest(uid, builder)`.
- Grafana folders come from `internal/standards/folders.go` (`Kubernetes`, `Databases`,
  `Observability`, `Microservices`). A resource also declares a **domain**, its owning Go
  package, from `internal/standards/domains.go` (`kubernetes`, `postgres`,
  `observability`, `microservices`). The two differ for Postgres, and the domain is the
  directory segment under `generated/`.
- `make validate` must pass before any change is done (fmt, vet, coverage >= 90%,
  generate, clean diff on `generated/` and `deploy/`).

## Reference map

Read only what the task needs.

| Read | When |
|---|---|
| [references/architecture.md](references/architecture.md) | first time in the repo, or before adding abstractions |
| [references/domains.md](references/domains.md) | choosing a folder, porting legacy JSON, metric model per exporter |
| [references/alerts.md](references/alerts.md) | adding or changing alert rules |
| [references/testing.md](references/testing.md) | writing tests, before running `make validate` |
| [references/multi-agent.md](references/multi-agent.md) | splitting work across several agents or subagents |
| [references/cicd.md](references/cicd.md) | touching the GitHub Actions workflow or OCI publishing |
| [references/e2e-kind.md](references/e2e-kind.md) | touching `deploy/` or `test/e2e/kind/` |

## Repository shape

```text
internal/queries/prometheus/<domain>/   PromQL constants, one file per board or topic
internal/panels/                        panel and layout helpers (see below)
internal/standards/                     folders, labels, datasource, time settings
internal/dashboards/<domain>/           one Go file per dashboard, returns a builder
internal/alerts/<domain>.go             alert rules, flat, one file per domain
internal/registry/dashboards.go|alerts.go   the only place resources are registered
internal/generate/                      renderer; do not touch for new resources
generated/dashboards/<domain>/          spec.json + manifest.json, mirrors the packages
generated/alerts/<domain>/              one JSON per rule
deploy/folders/, deploy/dashboards/     GrafanaManifest CRs, one file per UID
test/dashboards/                        one contract test per dashboard + alerts_test.go
```

SDK is pinned in `go.mod` (`github.com/grafana/grafana-foundation-sdk/go`). Verify an
API before using it:

```bash
go doc github.com/grafana/grafana-foundation-sdk/go/dashboardv2 DashboardBuilder
```

## Helpers to reuse (do not re-wrap the SDK)

| Need | Use |
|---|---|
| single-stat / gauge | `panels.Stat`, `panels.Gauge`, `panels.StatValue`, each with explicit threshold steps; `panels.Neutral()` for a value with nothing to judge (`TestStatAndGaugeValuesHaveThresholds`) |
| strip of stat tiles | `panels.StatGroup(title, panels.StatTile{Title, Unit, Steps, Query}...)`: one stat panel, one value per tile, per-tile unit and thresholds (every tile sets `Steps`) |
| time series | `panels.SeriesExpr(title, unit, expr, legend)`, `panels.Series(title, unit, queries...)`, `panels.TimeSeriesExpr` |
| threshold line | `panels.SeriesThresholdLine` with `panels.Thr`, `panels.Ptr` |
| panel caveat | `panels.Describe(text, panel)` for the "i" tooltip; `panels.Subtitle(text, panel)` for a one-line caveat under the title (a variable that does not apply, a fixed window). Both leave the field unset when empty |
| firing alerts | `panels.FiringAlertsAnnotation(matcher)` + `Panel(panels.FiringAlertsElement, panels.ActiveAlertsTable(matcher))` + `panels.FiringAlertsRow()` first in the layout; the matcher constant lives in the domain's `alert_matchers.go` (`TestBoardsShowTheirFiringAlerts`). Rules are VMAlert's, never Grafana's |
| 0–1 utilization | `panels.Saturation(panel)`: yellow→red by each series' peak on a pinned 0..1 scale. Only where higher is strictly worse; never on error, hit or progress ratios (`TestContinuousColorsHaveAFixedScale`) |
| table | `panels.Table` + `panels.QueryTable`, `panels.Merge`, `panels.Organize`, `panels.SortBy` |
| multi-target panel | `panels.PromQuery(expr, legend)` for ref A, `panels.Query("B", expr, legend)` for the rest |
| template variable | `panels.QueryVar(name, label, definition)` |
| ClickHouse SQL target | `panels.ClickHouseSeries(refID, sql)` (time bucket first column), `panels.ClickHouseTable(refID, sql)` (rows; a one-row table feeds a stat) — any panel helper that takes queries accepts them |
| ClickHouse variable | `panels.ClickHouseQueryVar(name, label, sql)` (one column of values) |
| layout | `panels.RowsLayout(panels.Row(title, panels.Stack(panels.Full(h, id), panels.Half(h, left, right))...))`; `panels.GridItem(id, x, y, w, h)` for hand placement. Each grid row is one `w` 24 or two `w` 12 panels (`TestDashboardLayoutRule`) |
| time / datasource | `standards.TimeSettings(from, to, refresh)`, `standards.PrometheusDatasource()`, `standards.ClickHouseDatasource()` (logical name `clickhouse`) |
| alert | `alerts.Rule{...}` with `standards.Label*` and `standards.Annotation*` keys |

### Colors, verified on Grafana 13.3.2 (2026-12-09)

Checked by posting a v2 board through the API of a local `grafana/grafana:13.3.2`
container and rendering it in both themes:

- Keep the default `palette-classic` for series identity. `palette-colorblind` keeps
  about 8 colors after its contrast filter, so ten services repeat colors.
- Do not use `palette-categorical-next*`: Grafana lists them as *Experimental*,
  applies no contrast filter, and some are near-invisible on the light theme.
- Do not use the `gradient` mode (`GradientColorTo`): only the pie chart interpolates;
  every other panel draws one fixed color, and a pie loses the hue that maps a slice
  to its legend.
- A `continuous-*` scheme needs a fixed min and max, or the busiest series reads red
  at any level. `panels.Saturation` sets both.

## Dashboard skeleton

```go
package postgres

func PGExample() cog.Builder[dashboardv2.Dashboard] {
    b := dashboardv2.NewDashboardBuilder("PostgreSQL Example").
        Description("...").
        Editable(true).
        Tags([]string{"postgresql", "generated", "foundation-sdk"}).
        TimeSettings(standards.TimeSettings("now-1h", "now", "1m")).
        QueryVariable(panels.QueryVar("cluster", "Cluster", pgqueries.ClusterLabelValues)).
        QueryVariable(panels.QueryVar("datname", "Database", pgqueries.DatnameLabelValues)).
        Panel("calls", panels.SeriesExpr("Calls/s", "ops", pgqueries.CallsPerSec, "calls")).
        Panel("latency", panels.SeriesExpr("Mean latency", "ms", pgqueries.MeanLatency, "mean"))

    return b.RowsLayout(panels.RowsLayout(
        panels.Row("Throughput",
            panels.GridItem("calls", 0, 0, 12, 8),
            panels.GridItem("latency", 12, 0, 12, 8),
        ),
    ))
}
```

Register it in `internal/registry/dashboards.go` with `UID`, `Folder`, `Build`.

## Workflows

**Add a dashboard**
1. Pick the domain and folder (see `domains.md`). Check the metric model the target
   exporter exposes before writing PromQL.
2. Add PromQL constants under `internal/queries/prometheus/<domain>/`. Reuse existing ones.
3. Compose the board in `internal/dashboards/<domain>/<name>.go` using the helpers above.
4. Register in `internal/registry/dashboards.go` with `UID`, `Domain`, `Folder`, `Build`.
   The generator refuses an empty `Domain`.
5. Add `test/dashboards/<name>_test.go` (title, variable count, panel count, manifest
   name, key PromQL fragments). Add alerts if the board has operational thresholds.
6. Update `DASHBOARD.md`: add the board to its tables, bump the counts, and record its
   folder membership. A removed or renamed board edits the same file.
7. `make validate`. Inspect the diff in `generated/` and `deploy/`.

**Add an alert**: reuse a domain query, define `alerts.Rule` in `internal/alerts/<domain>.go`,
set `Group`, labels `severity|domain|component`, annotations `summary|description|dashboard_uid`
(the UID must exist in the dashboard registry), register in `internal/registry/alerts.go`,
add it to the alert table in `DASHBOARD.md`, `make validate`. Details in `alerts.md`.

**Port legacy JSON**: read the JSON under `dashboard/` for titles, PromQL, variables, and
layout; rewrite as dashboardv2 with the helpers; keep the same UID when the board is a
replacement; do not aim for v1 schema parity. Recipe in `domains.md`.

**Add a domain**: add a `Folder*` constant in `internal/standards/folders.go`, create the
`queries`, `dashboards`, and `alerts` packages, register resources with that folder. The
generator discovers folders from the registries; do not change `cmd/generate`.

## Verification

```bash
make validate     # gofmt check, go vet, coverage >= 90%, generate, git diff --exit-code generated/ deploy/
make e2e-kind     # only when deploy/ or test/e2e/kind changed; needs Docker
```

## Working with several agents

One orchestrator owns `internal/registry/`, `internal/standards/`, `internal/panels/`,
`generated/`, `deploy/`, the Makefile, and the workflow. Each worker owns exactly one
dashboard or one alert group and touches only its own query, dashboard, and test files.
Workers report back instead of editing shared files; the orchestrator registers, runs
`make generate` once, and runs `make validate` once. Full contract, report format, and
per-harness delegation hints in `references/multi-agent.md`.

## Agent rules

- Inspect existing queries, panels, and dashboards before creating new abstractions.
- Abstract observability meaning (a named query, a domain section), not SDK method names.
- Keep changes scoped to the requested dashboard, alert, or domain. Do not touch other
  boards, and do not reformat generated output by hand.
- Do not duplicate PromQL across dashboards unless the semantic difference is intentional.
- Keep definitions environment-independent: logical datasource names, no secrets,
  no cluster-specific label values.
- Report what `make validate` printed. A failing gate is a result, not a detail to omit.
