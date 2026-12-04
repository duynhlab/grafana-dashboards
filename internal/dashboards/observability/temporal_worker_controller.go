package observability

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/dashboardv2"

	"github.com/duynhlab/grafana-dashboards/internal/panels"
	k8squeries "github.com/duynhlab/grafana-dashboards/internal/queries/prometheus/kubernetes"
	obsqueries "github.com/duynhlab/grafana-dashboards/internal/queries/prometheus/observability"
	"github.com/duynhlab/grafana-dashboards/internal/standards"
)

// TemporalWorkerController builds the "Temporal Worker Controller — Versioned
// Rollouts" board: replicas, slot utilization and backlog per worker build
// ID while the controller moves traffic between versions, plus the
// controller's own reconcile, workqueue and webhook health. KEDA scaler
// internals stay on the keda board and workflow/activity RED on
// temporal-worker; both are linked from the header. Sources and metric
// notes: internal/queries/prometheus/observability/temporal_worker_controller.go.
func TemporalWorkerController() cog.Builder[dashboardv2.Dashboard] {
	upSteps := []panels.Threshold{
		panels.Thr("red", nil),
		panels.Thr("green", panels.Ptr(1)),
	}

	b := dashboardv2.NewDashboardBuilder("Temporal Worker Controller — Versioned Rollouts").
		Description("Temporal Worker Controller rollouts: per worker build ID, the replicas its versioned Deployment and KEDA HPA run, how busy its task slots are and the server backlog waiting for it, plus the controller's reconcile, workqueue and webhook health.").
		Editable(true).
		Tags([]string{"temporal", "temporal-worker-controller", "keda", "generated", "foundation-sdk"}).
		TimeSettings(standards.TimeSettings("now-3h", "now", "30s")).
		Links([]cog.Builder[dashboardv2.DashboardLink]{
			dashboardv2.NewDashboardLinkBuilder().
				Title("KEDA — Worker Autoscaling").
				Type(dashboardv2.DashboardLinkTypeLink).
				Url("/d/keda").
				Icon("dashboard").
				KeepTime(true),
			dashboardv2.NewDashboardLinkBuilder().
				Title("Temporal — Workflows & Activities").
				Type(dashboardv2.DashboardLinkTypeLink).
				Url("/d/temporal-worker").
				Icon("dashboard").
				KeepTime(true),
		}).
		QueryVariable(panels.QueryVar("namespace", "Namespace", obsqueries.TWCNamespaceLabelValues)).
		QueryVariable(panels.QueryVar("service_name", "Worker", obsqueries.TWCServiceNameLabelValues)).
		QueryVariable(panels.QueryVar("deployment", "Versioned Deployment", obsqueries.TWCDeploymentLabelValues)).

		// Rollout — replicas per version
		Panel("versioned-deployment-replicas", panels.Describe(
			"One Deployment per build ID. During a rollout both versions show; the old one keeps 1 replica after Drained until the sunset delay removes it.",
			panels.Series("Replicas per versioned Deployment", "short",
				panels.PromQuery(k8squeries.KedaWorkerReplicas, "{{namespace}}/{{deployment}}"),
			))).
		Panel("hpa-current-vs-desired", panels.Series("KEDA HPA replicas per version (current vs desired)", "short",
			panels.PromQuery(k8squeries.KedaHPACurrentReplicas, "{{horizontalpodautoscaler}} current"),
			panels.Query("B", obsqueries.TWCHPADesiredReplicas, "{{horizontalpodautoscaler}} desired"),
		)).

		// Slot utilization per version
		Panel("slot-utilization-per-version", panels.Describe(
			"Used ÷ (used + available) task slots per build ID (service_version) and worker type; 0 is idle, 1 saturated. Local-activity slots are excluded.",
			panels.AxisRange(0, 1, panels.SeriesExpr("Slot utilization per version", "percentunit",
				obsqueries.TWCSlotUtilizationPerVersion, "{{service_name}} {{service_version}} {{worker_type}}")),
		)).

		// Backlog per version
		Panel("workflow-backlog-per-version", panels.SeriesExpr("Workflow task backlog per version (server)", "short",
			obsqueries.TWCWorkflowBacklogPerVersion, "{{taskqueue}} {{worker_version}}")).
		Panel("activity-backlog-per-version", panels.SeriesExpr("Activity task backlog per version (server)", "short",
			obsqueries.TWCActivityBacklogPerVersion, "{{taskqueue}} {{worker_version}}")).

		// Raw slot gauges
		Panel("activity-slot-gauges", panels.Series("Activity slots per pod (used / available)", "short",
			panels.PromQuery(obsqueries.TWCActivitySlotsUsed, "{{k8s_pod_name}} used"),
			panels.Query("B", obsqueries.TWCActivitySlotsAvailable, "{{k8s_pod_name}} available"),
		)).
		Panel("workflow-slot-gauges", panels.Series("Workflow slots per pod (used / available)", "short",
			panels.PromQuery(obsqueries.TWCWorkflowSlotsUsed, "{{k8s_pod_name}} used"),
			panels.Query("B", obsqueries.TWCWorkflowSlotsAvailable, "{{k8s_pod_name}} available"),
		)).

		// Controller — reconcile
		Panel("controller-up", panels.StateTimeline("Controller up", upSteps,
			panels.PromQuery(obsqueries.TWCControllerUp, "up"),
		)).
		Panel("reconcile-rate", panels.SeriesExpr("Reconciles by result (rate)", "ops",
			obsqueries.TWCReconcileRate, "{{result}}")).
		Panel("reconcile-errors", panels.Series("Reconcile errors, terminal errors and panics", "short",
			panels.PromQuery(obsqueries.TWCReconcileErrorRate, "errors/s"),
			panels.Query("B", obsqueries.TWCReconcileTerminalErrorRate, "terminal errors/s"),
			panels.Query("C", obsqueries.TWCReconcilePanics, "panics"),
		)).
		Panel("reconcile-duration", panels.SeriesQuantiles("Reconcile duration", "s", "",
			obsqueries.TWCReconcileDurationP50, obsqueries.TWCReconcileDurationP95, obsqueries.TWCReconcileDurationP99)).
		Panel("reconcile-workers", panels.Series("Active reconcile workers vs max concurrent", "short",
			panels.PromQuery(obsqueries.TWCActiveWorkers, "active"),
			panels.Query("B", obsqueries.TWCMaxConcurrentReconciles, "max"),
		)).
		Panel("workqueue-depth", panels.SeriesExpr("Workqueue depth", "short",
			obsqueries.TWCWorkqueueDepth, "{{name}}")).

		// Controller — workqueue and webhook
		Panel("workqueue-adds-retries", panels.Series("Workqueue adds and retries (rate)", "ops",
			panels.PromQuery(obsqueries.TWCWorkqueueAddRate, "{{name}} adds"),
			panels.Query("B", obsqueries.TWCWorkqueueRetryRate, "{{name}} retries"),
		)).
		Panel("workqueue-latency", panels.Series("Workqueue wait and work time p95", "s",
			panels.PromQuery(obsqueries.TWCWorkqueueQueueDurationP95, "{{name}} queue p95"),
			panels.Query("B", obsqueries.TWCWorkqueueWorkDurationP95, "{{name}} work p95"),
		)).
		Panel("workqueue-stuck-work", panels.Describe(
			"Seconds the longest in-flight reconcile has run, and the total age of unfinished work. Steady growth means a stuck reconcile.",
			panels.Series("Longest running processor and unfinished work", "s",
				panels.PromQuery(obsqueries.TWCWorkqueueLongestProcessor, "{{name}} longest running"),
				panels.Query("B", obsqueries.TWCWorkqueueUnfinishedWorkSec, "{{name}} unfinished"),
			))).
		Panel("webhook-requests", panels.SeriesExpr("Webhook requests by code (rate)", "reqps",
			obsqueries.TWCWebhookRequestRate, "{{webhook}} {{code}}")).
		Panel("webhook-latency", panels.Series("Webhook latency p95 / p99", "s",
			panels.PromQuery(obsqueries.TWCWebhookLatencyP95, "{{webhook}} p95"),
			panels.Query("B", obsqueries.TWCWebhookLatencyP99, "{{webhook}} p99"),
		))

	return b.RowsLayout(panels.RowsLayout(
		panels.Row("Rollout — replicas per version",
			panels.GridItem("versioned-deployment-replicas", 0, 0, 12, 9),
			panels.GridItem("hpa-current-vs-desired", 12, 0, 12, 9),
		),
		panels.Row("Slot utilization per version",
			panels.GridItem("slot-utilization-per-version", 0, 0, 24, 9),
		),
		panels.Row("Backlog per version",
			panels.GridItem("workflow-backlog-per-version", 0, 0, 12, 9),
			panels.GridItem("activity-backlog-per-version", 12, 0, 12, 9),
		),
		panels.Row("Raw slot gauges (per pod)",
			panels.GridItem("activity-slot-gauges", 0, 0, 12, 9),
			panels.GridItem("workflow-slot-gauges", 12, 0, 12, 9),
		),
		panels.Row("Controller — reconcile",
			panels.GridItem("controller-up", 0, 0, 12, 8),
			panels.GridItem("reconcile-rate", 12, 0, 12, 8),
			panels.GridItem("reconcile-errors", 0, 8, 12, 8),
			panels.GridItem("reconcile-duration", 12, 8, 12, 8),
			panels.GridItem("reconcile-workers", 0, 16, 12, 8),
			panels.GridItem("workqueue-depth", 12, 16, 12, 8),
		),
		panels.Row("Controller — workqueue and webhook",
			panels.GridItem("workqueue-adds-retries", 0, 0, 12, 8),
			panels.GridItem("workqueue-latency", 12, 0, 12, 8),
			panels.GridItem("workqueue-stuck-work", 0, 8, 12, 8),
			panels.GridItem("webhook-requests", 12, 8, 12, 8),
			panels.GridItem("webhook-latency", 0, 16, 24, 8),
		),
	))
}
