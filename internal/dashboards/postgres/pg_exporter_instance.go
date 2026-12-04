package postgres

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/dashboardv2"

	"github.com/duynhlab/grafana-dashboards/internal/panels"
	pgqueries "github.com/duynhlab/grafana-dashboards/internal/queries/prometheus/postgres"
	"github.com/duynhlab/grafana-dashboards/internal/standards"
)

// PGExporterInstance builds the PG Exporter Instance dashboard (Pigsty PGRDS).
//
// This board is a faithful port of the Pigsty postgres_exporter instance
// dashboard and therefore uses the Pigsty metric model (pg_* raw metrics plus
// pg:ins:* / pg:db:* / pg:cls:* recording rules with ins/cls/datname labels),
// not the CloudNativePG (cnpg_*) model used by the other PostgreSQL dashboards.
// The Pigsty cross-dashboard navigation header (dropdown links and $primary
// summary tables that depend on sibling Pigsty dashboards not present in this
// repository) is intentionally omitted; every analytical panel is preserved.
func PGExporterInstance() cog.Builder[dashboardv2.Dashboard] {
	b := dashboardv2.NewDashboardBuilder("PG Exporter Instance").
		Description("PostgreSQL monitoring for remote/RDS instances via the Pigsty postgres_exporter (pg_* metrics and pg:* recording rules). Faithful port of the Pigsty PGRDS instance dashboard by Ruohang Feng. Tested on PostgreSQL 18.").
		Editable(true).
		Tags([]string{"postgresql", "pigsty", "pgrds", "instance", "generated", "foundation-sdk"}).
		TimeSettings(standards.TimeSettings("now-1h", "now", "")).
		QueryVariable(panels.SingleQueryVar("ins", "Instance", pgqueries.PigstyInsValues)).
		QueryVariable(panels.SingleQueryVar("cls", "Cluster", pgqueries.PigstyClsValues).
			Hide(dashboardv2.VariableHideHideVariable))

	b = exporterOverviewPanels(b)
	b = exporterActivityPanels(b)
	b = exporterSessionPanels(b)
	b = exporterPersistPanels(b)
	b = exporterDatabasePanels(b)
	b = exporterTableQueryPanels(b)

	return b.RowsLayout(panels.RowsLayout(
		panels.Row("Overview", panels.Stack(
			panels.Half(4, "kpi-workload", "kpi-capacity"),
			panels.Half(8, "cluster-load", "instance-load"),
			panels.Half(8, "alerts-count", "alerts-list"),
		)...),
		panels.Row("Activity", panels.Stack(
			panels.Half(8, "act-commits-rollbacks", "act-txn-rt"),
			panels.Half(8, "act-tps", "act-load"),
			panels.Half(8, "act-row-fetched", "act-row-modified"),
			panels.Half(12, "act-locks-category", "act-locks"),
			panels.Full(8, "act-sage"),
		)...),
		panels.Row("Session", panels.Stack(
			panels.Half(8, "sess-conn-usage", "sess-idle-in-tx"),
			panels.Half(8, "sess-backends", "sess-new-sessions"),
			panels.Half(8, "sess-backends-state", "sess-backends-type"),
			panels.Half(8, "sess-max-conn-lifespan", "sess-backends-wait"),
			panels.Half(8, "sess-active-pct", "sess-failure"),
		)...),
		panels.Row("Persist", panels.Stack(
			panels.Half(8, "persist-lsn", "persist-age-usage"),
			panels.Half(8, "persist-cluster-size", "persist-wal-log-size"),
			panels.Half(8, "persist-checkpoint-sched", "persist-checkpoint-time"),
			panels.Half(8, "persist-bgwriter-flush", "persist-bgwriter-alloc"),
			panels.Half(8, "persist-blocks-access", "persist-blocks-hit-ratio"),
			panels.Half(8, "persist-blocks-read", "persist-blocks-rw-time"),
		)...),
		panels.Row("Database", panels.Stack(
			panels.Half(8, "db-size", "db-size-delta"),
			panels.Half(8, "db-tps", "db-session"),
			panels.Half(8, "db-blocks-hit", "db-idle-in-tx"),
			panels.Half(8, "db-conn-usage", "db-new-sessions"),
			panels.Half(8, "db-row-fetched", "db-row-modified"),
		)...),
		panels.Row("Table & Query", panels.Stack(
			panels.Half(8, "tq-table-scan", "tq-tuple-read"),
			panels.Half(11, "tq-query-call", "tq-query-time"),
		)...),
	))
}
