# Alerts

Read this when a board should show alert state, or when someone asks to add an
alert rule here.

**This repository defines no alert rule.** Rules live in homelab
(`kubernetes/infra/configs/observability/metrics/prometheusrules/`), where VMAlert
evaluates them and VMAlertmanager routes them. Grafana is a read-only viewer. A
rule added here would be a second evaluator with no route, so the generator emits
no `GrafanaAlertRuleGroup` and CI fails if one appears. A request for a new rule
becomes a homelab `PrometheusRule` change.

## Showing firing alerts on a board

VMAlert remote-writes `ALERTS` and `ALERTS_FOR_STATE` to VictoriaMetrics. A board
reads them through four helpers in `internal/panels/alerts.go`:

| Helper | Gives |
|---|---|
| `FiringAlertsAnnotation(m)` | red marks on every graph while a matched alert fires |
| `ActiveAlertsTable(m)` | the `Firing alerts` table: alert, severity, labels, firing for |
| `FiringAlertsElement` | the element name the table is registered under |
| `FiringAlertsRow()` | the row holding the table full width; make it the board's first row |

`m` is an `alertname` matcher constant in the domain's
`internal/queries/prometheus/<domain>/alert_matchers.go`, e.g.
`alertname=~"PgDog.*"`. Select by `alertname`, not `namespace`: node and
control-plane alerts carry no namespace.

## Adding a board to the set

1. Read the rule names in homelab's `prometheusrules/` and add a matcher constant
   with a provenance comment.
2. On the board: `b.Annotations(...FiringAlertsAnnotation(m))`, then
   `.Panel(FiringAlertsElement, ActiveAlertsTable(m))`, and `FiringAlertsRow()`
   first in `RowsLayout`.
3. Add the board to `boardAlertMatchers` in `test/dashboards/alerts_on_boards_test.go`,
   bump its element count in DASHBOARD.md, `make validate`.

## Drift

A rule renamed in homelab drops off its board and no test here fails, because
this repository cannot see homelab. Re-read the names when rules change.
