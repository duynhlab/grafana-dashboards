package kubernetes

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/dashboardv2"

	"github.com/duynhlab/grafana-dashboards/internal/panels"
	k8squeries "github.com/duynhlab/grafana-dashboards/internal/queries/prometheus/kubernetes"
	"github.com/duynhlab/grafana-dashboards/internal/standards"
)

// KEDA builds the "KEDA — Worker Autoscaling" board: what the temporal
// scaler computed per worker version, what the HPA it renders actually did,
// the Temporal server backlog and SDK schedule-to-start it is meant to
// drain, and KEDA's own health. See internal/queries/prometheus/kubernetes/keda.go
// for the source and the two selectors that became template variables.
func KEDA() cog.Builder[dashboardv2.Dashboard] {
	b := dashboardv2.NewDashboardBuilder("KEDA — Worker Autoscaling").
		Description("KEDA as the Temporal workers' autoscaler (ADR-055): what the temporal scaler computed per worker version, what the HPA it renders actually did, the server backlog and SDK schedule-to-start it is meant to drain, and KEDA's own health.").
		Editable(true).
		Tags([]string{"keda", "temporal", "generated", "foundation-sdk"}).
		TimeSettings(standards.TimeSettings("now-3h", "now", "30s")).
		QueryVariable(panels.QueryVar("namespace", "Namespace", k8squeries.KedaNamespaceLabelValues)).
		QueryVariable(panels.QueryVar("scaledObject", "Scaled Object", k8squeries.KedaScaledObjectLabelValues)).
		QueryVariable(panels.QueryVar("deployment", "Deployment", k8squeries.KedaDeploymentLabelValues)).

		// Row: Scaler — what KEDA computed
		Panel("scaler-metric-value", panels.Series("Scaler metric value (backlog per worker version)", "short",
			panels.PromQuery(k8squeries.KedaScalerMetricValue, "{{scaledObject}}"),
		)).
		Panel("desired-vs-target", panels.Series("Desired vs target (value ÷ targetQueueSize 5)", "short",
			panels.PromQuery(k8squeries.KedaScalerDesired, "{{scaledObject}} desired"),
			panels.Query("B", k8squeries.KedaHPACurrentReplicas, "{{horizontalpodautoscaler}} current"),
		)).
		Panel("scaler-active", panels.StateTimeline("Scaler active",
			[]panels.Threshold{
				panels.Thr("transparent", nil),
				panels.Thr("green", panels.Ptr(1)),
			},
			panels.PromQuery(k8squeries.KedaScalerActive, "{{scaledObject}}"),
		)).
		Panel("scaler-metric-latency", panels.Series("Scaler metric latency (last fetch)", "s",
			panels.PromQuery(k8squeries.KedaScalerMetricLatency, "{{scaler}}"),
		)).
		Panel("scaler-errors", panels.Series("Scaler errors (rate)", "ops",
			panels.PromQuery(k8squeries.KedaScalerErrorsRate, "{{scaledObject}} / {{scaler}}"),
		)).
		Panel("scaledobject-errors", panels.Series("ScaledObject errors (rate)", "ops",
			panels.PromQuery(k8squeries.KedaScaledObjectErrorsRate, "{{scaledObject}}"),
		)).

		// Row: Scale target — what the HPA did
		Panel("current-vs-max-replicas", panels.Series("Current vs max replicas", "short",
			panels.PromQuery(k8squeries.KedaHPACurrentReplicas, "{{horizontalpodautoscaler}} current"),
			panels.Query("B", k8squeries.KedaHPAMaxReplicas, "{{horizontalpodautoscaler}} max"),
		)).
		Panel("replica-changes", panels.Series("Replica changes", "short",
			panels.PromQuery(k8squeries.KedaHPAReplicaChanges, "{{horizontalpodautoscaler}}"),
		)).

		// Row: Temporal — the signal being scaled on
		Panel("taskqueue-backlog", panels.Series("Task-queue backlog (server; summed over partition only)", "short",
			panels.PromQuery(k8squeries.KedaTaskQueueBacklog, "{{taskqueue}} {{task_type}} {{worker_version}}"),
		)).
		Panel("worker-replicas", panels.Series("Worker replicas (versioned Deployments)", "short",
			panels.PromQuery(k8squeries.KedaWorkerReplicas, "{{namespace}}/{{deployment}}"),
		)).
		Panel("schedule-to-start-p99", panels.Series("Schedule-to-start p99 by task type (SDK)", "s",
			panels.PromQuery(k8squeries.KedaScheduleToStartP99, "{{task_type}} {{task_queue}}"),
		)).

		// Row: KEDA health
		Panel("health", panels.StatGroup("KEDA health",
			panels.StatTile{Title: "Operator up", Steps: []panels.Threshold{
				panels.Thr("red", nil),
				panels.Thr("green", panels.Ptr(1)),
			}, Query: panels.PromQuery(k8squeries.KedaOperatorUp, "")},
			panels.StatTile{Title: "Metrics adapter up", Steps: []panels.Threshold{
				panels.Thr("red", nil),
				panels.Thr("green", panels.Ptr(1)),
			}, Query: panels.PromQuery(k8squeries.KedaMetricsAdapterUp, "")},
			panels.StatTile{Title: "ScaledObjects registered", Steps: []panels.Threshold{
				panels.Thr("green", nil),
			}, Query: panels.PromQuery(k8squeries.KedaScaledObjectsRegistered, "")},
			panels.StatTile{Title: "temporal triggers registered", Steps: []panels.Threshold{
				panels.Thr("green", nil),
			}, Query: panels.PromQuery(k8squeries.KedaTemporalTriggersRegistered, "")},
			// Named from the series' version label, which the value (1) cannot show.
			panels.StatTile{Title: "KEDA version ${__field.labels.version}", Unit: "none", Steps: []panels.Threshold{
				panels.Thr("green", nil),
			}, Query: panels.PromQuery(k8squeries.KedaBuildInfo, "")},
		)).
		Panel("scale-loop-latency", panels.Series("Scale-loop latency (internal)", "s",
			panels.PromQuery(k8squeries.KedaScaleLoopLatency, "{{scaledObject}}"),
		))

	b = b.Annotations([]cog.Builder[dashboardv2.AnnotationQueryKind]{panels.FiringAlertsAnnotation(k8squeries.KEDAAlertMatcher)}).
		Panel(panels.FiringAlertsElement, panels.ActiveAlertsTable(k8squeries.KEDAAlertMatcher))

	return b.RowsLayout(panels.RowsLayout(
		panels.FiringAlertsRow(),
		panels.Row("Scaler — what KEDA computed", panels.Stack(
			panels.Half(8, "scaler-metric-value", "desired-vs-target"),
			panels.Half(8, "scaler-active", "scaler-metric-latency"),
			panels.Half(8, "scaler-errors", "scaledobject-errors"),
		)...),
		panels.Row("Scale target — what the HPA did",
			panels.GridItem("current-vs-max-replicas", 0, 0, 12, 8),
			panels.GridItem("replica-changes", 12, 0, 12, 8),
		),
		panels.Row("Temporal — the signal being scaled on", panels.Stack(
			panels.Half(8, "taskqueue-backlog", "schedule-to-start-p99"),
			panels.Full(8, "worker-replicas"),
		)...),
		panels.Row("KEDA health", panels.Stack(
			panels.Full(5, "health"),
			panels.Full(8, "scale-loop-latency"),
		)...),
	))
}
