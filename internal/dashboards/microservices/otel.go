package microservices

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/dashboardv2"

	"github.com/duynhlab/grafana-dashboards/internal/panels"
	msqueries "github.com/duynhlab/grafana-dashboards/internal/queries/prometheus/microservices"
	"github.com/duynhlab/grafana-dashboards/internal/standards"
)

// MicroservicesOTel builds the OpenTelemetry microservices board
// (UID microservices-monitoring-001-otel).
//
// It is a port of the helm-charts JSON: the same seven rows, panels in the
// source order with the same titles, descriptions, units, thresholds and
// legends. The source's ten overview tiles are folded into two stat panels
// (latency, traffic) so every grid line holds one or two panels; each tile
// keeps its title, unit, thresholds and description. Only the plumbing differs: the logical prometheus
// datasource replaces the DS_PROMETHEUS picker, $__rate_interval replaces the
// custom $rate window, and the unused namespace variable is dropped, so app is
// the single template variable. Row titles drop the source's leading emoji.
//
// On top of the port (otel_extras.go): deploy markers, a Running versions
// table, and links from per-service series to that service's traces and logs.
func MicroservicesOTel() cog.Builder[dashboardv2.Dashboard] {
	b := dashboardv2.NewDashboardBuilder("Microservices (OTel)").
		Description("RED and resource view of the Go microservices from OpenTelemetry semantic-convention metrics: HTTP server (http_server_request_duration_seconds, request/response body size), gRPC client and server call duration, the OTel Go runtime (goroutines, memory, GC pacing) and the otelpgx DB client with its pgx pool. Ported from the helm-charts grafana-dashboards chart (dashboards/microservices/microservices-dashboard-otel.json).").
		Editable(true).
		Tags([]string{"prometheus", "kubernetes", "microservices", "go", "observability", "rfc-0014", "generated", "foundation-sdk"}).
		TimeSettings(standards.TimeSettings("now-30m", "now", "")).
		QueryVariable(panels.QueryVar("app", "App", msqueries.OTelAppLabelValues)).
		Annotations([]cog.Builder[dashboardv2.AnnotationQueryKind]{otelDeployMarkers(), panels.FiringAlertsAnnotation(msqueries.OTelAlertMatcher)})

	b = otelOverview(b)
	b = otelTraffic(b)
	b = otelErrors(b)
	b = otelRuntime(b)
	b = otelGRPC(b)
	b = otelGRPCPerCallee(b)
	b = otelDatabase(b)

	b = b.Panel(panels.FiringAlertsElement, panels.ActiveAlertsTable(msqueries.OTelAlertMatcher))

	return b.RowsLayout(panels.RowsLayout(
		panels.FiringAlertsRow(),
		panels.Row("Overview & Key Metrics", panels.Stack(
			panels.Full(5, "otel-latency"),
			panels.Full(5, "otel-traffic"),
			panels.Full(15, "otel-running-versions"),
		)...),
		panels.Row("Traffic & Requests",
			panels.GridItem("otel-status-pie", 0, 0, 12, 9),
			panels.GridItem("otel-route-pie", 12, 0, 12, 9),
			panels.GridItem("otel-rps-route", 0, 9, 24, 8),
		),
		panels.Row("Errors & Performance",
			panels.GridItem("otel-rps-method-route", 0, 0, 24, 8),
			panels.GridItem("otel-5xx-ratio", 0, 8, 24, 8),
			panels.GridItem("otel-4xx-service", 0, 16, 12, 8),
			panels.GridItem("otel-5xx-service", 12, 16, 12, 8),
			panels.GridItem("otel-route-p95", 0, 24, 12, 8),
			panels.GridItem("otel-route-p50", 12, 24, 12, 8),
			panels.GridItem("otel-route-p99", 0, 32, 24, 8),
		),
		panels.Row("Go Runtime & HTTP I/O (OTel)",
			panels.GridItem("otel-go-memory", 0, 0, 12, 8),
			panels.GridItem("otel-go-alloc", 12, 0, 12, 8),
			panels.GridItem("otel-go-goroutines", 0, 8, 12, 8),
			panels.GridItem("otel-go-gc", 12, 8, 12, 8),
			panels.GridItem("otel-http-bytes", 0, 16, 24, 8),
		),
		panels.Row("gRPC East-West (RED)",
			panels.GridItem("otel-grpc-server-rps", 0, 0, 12, 8),
			panels.GridItem("otel-grpc-client-rps", 12, 0, 12, 8),
			panels.GridItem("otel-grpc-server-errors", 0, 8, 12, 8),
			panels.GridItem("otel-grpc-client-errors", 12, 8, 12, 8),
			panels.GridItem("otel-grpc-server-p95", 0, 16, 12, 8),
			panels.GridItem("otel-grpc-client-p95", 12, 16, 12, 8),
		),
		panels.Row("gRPC East-West (RED) — Per Callee",
			panels.GridItem("otel-grpc-callee-rps", 0, 0, 12, 8),
			panels.GridItem("otel-grpc-callee-error-ratio", 12, 0, 12, 8),
			panels.GridItem("otel-grpc-callee-p95", 0, 8, 24, 8),
		),
		panels.Row("Database (client — otelpgx)",
			panels.GridItem("otel-db-p95-service", 0, 0, 12, 8),
			panels.GridItem("otel-db-p95-op", 12, 0, 12, 8),
			panels.GridItem("otel-db-errors", 0, 8, 12, 8),
			panels.GridItem("otel-pool-inflight", 12, 8, 12, 8),
			panels.GridItem("otel-pool-saturation", 0, 16, 12, 8),
			panels.GridItem("otel-pool-contention", 12, 16, 12, 8),
			panels.GridItem("otel-pool-evictions", 0, 24, 12, 8),
			panels.GridItem("otel-pool-connect-failures", 12, 24, 12, 8),
		),
	))
}
