package postgres

// VMAlert rule selectors for the boards' firing-alerts table and annotation.
// The names are homelab's (kubernetes/infra/configs/observability/metrics/
// prometheusrules/, read 2026-12-09). This repository cannot see them, so a
// rule renamed there drops off its board silently; re-read them when a board
// gains or loses rules. Matching alertname rather than namespace keeps node
// and control-plane alerts, which carry no namespace.
const (
	PGDogAlertMatcher       = `alertname=~"PgDog.*"`
	MaintenanceAlertMatcher = `alertname=~"CNPG.*|Cnpg.*|Postgres.*"`
	PgStatChAlertMatcher    = `alertname=~"PgStatCh.*"`
)
