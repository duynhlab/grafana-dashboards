package kubernetes

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/dashboardv2"

	"github.com/duynhlab/grafana-dashboards/internal/panels"
	k8squeries "github.com/duynhlab/grafana-dashboards/internal/queries/prometheus/kubernetes"
	"github.com/duynhlab/grafana-dashboards/internal/standards"
)

var (
	// A count of broken things is healthy only at zero.
	anyIsRed    = []panels.Threshold{panels.Thr("green", nil), panels.Thr("red", panels.Ptr(1))}
	anyIsYellow = []panels.Threshold{panels.Thr("green", nil), panels.Thr("yellow", panels.Ptr(1))}
	// Requests over allocatable, a 0–1 ratio: scheduling gets tight near 1.
	requestRatio = []panels.Threshold{
		panels.Thr("green", nil), panels.Thr("yellow", panels.Ptr(0.7)), panels.Thr("red", panels.Ptr(0.9)),
	}
)

func ClusterOverview() cog.Builder[dashboardv2.Dashboard] {
	b := dashboardv2.NewDashboardBuilder("Kubernetes Cluster Overview").
		Description("Kubernetes cluster overview using the USE method. Covers node/pod counts, workload health, resource utilization, and persistent volume storage.").
		Editable(true).
		Tags([]string{"kubernetes", "cluster", "generated", "foundation-sdk"}).
		TimeSettings(standards.TimeSettings("now-1h", "now", "30s")).
		QueryVariable(panels.QueryVar("namespace", "Namespace", k8squeries.NamespaceValues))

	b = b.
		Panel("cluster-summary", panels.StatGroup("Nodes and pods",
			panels.StatTile{Title: "Nodes", Steps: panels.Neutral(), Query: panels.PromQuery(k8squeries.NodeCount, "Nodes")},
			panels.StatTile{Title: "Running Pods", Steps: panels.Neutral(), Query: panels.PromQuery(k8squeries.RunningPods, "Running Pods")},
			panels.StatTile{Title: "Pending Pods", Steps: anyIsYellow, Query: panels.PromQuery(k8squeries.PendingPods, "Pending Pods")},
			panels.StatTile{Title: "Failed Pods", Steps: anyIsRed, Query: panels.PromQuery(k8squeries.FailedPods, "Failed Pods")},
		)).
		Panel("cpu-req-cap", panels.Gauge("CPU Requests vs Capacity", requestRatio, k8squeries.CPURequestsVsCapacity, "")).
		Panel("mem-req-cap", panels.Gauge("Memory Requests vs Capacity", requestRatio, k8squeries.MemoryRequestsCapacity, "")).
		Panel("workload-health", panels.StatGroup("Workload health",
			panels.StatTile{Title: "Deployment Mismatches", Steps: anyIsRed, Query: panels.PromQuery(k8squeries.DeploymentMismatches, "")},
			panels.StatTile{Title: "StatefulSet Mismatches", Steps: anyIsRed, Query: panels.PromQuery(k8squeries.StatefulSetMismatches, "")},
			panels.StatTile{Title: "CrashLooping Pods", Steps: anyIsRed, Query: panels.PromQuery(k8squeries.CrashLoopingPods, "")},
			panels.StatTile{Title: "OOM Events (1h)", Steps: anyIsRed, Query: panels.PromQuery(k8squeries.OOMEvents1h, "")},
		)).
		Panel("pvc-risk", panels.Stat("PVCs at Risk (>80% used)", anyIsRed, k8squeries.PVCsAtRisk, ""))

	b = b.
		Panel("pod-restarts", panels.Subtitle("Restarts in the trailing hour at each point, not per scrape", panels.TimeSeriesExpr("Pod Restarts by Namespace", k8squeries.PodRestartsByNamespace, "{{namespace}}"))).
		Panel("pod-status", panels.TimeSeriesExpr("Pod Status by Namespace", k8squeries.PodStatusByNamespace, "{{namespace}} {{phase}}")).
		Panel("cpu-usage", panels.TimeSeriesExpr("CPU Usage by Namespace", k8squeries.CPUUsageByNamespace, "{{namespace}}")).
		Panel("mem-usage", panels.TimeSeriesExpr("Memory Usage by Namespace", k8squeries.MemoryUsageByNS, "{{namespace}}")).
		Panel("cpu-throttle", panels.TimeSeriesExpr("CPU Throttled Containers", k8squeries.CPUThrottled, "{{namespace}}/{{pod}}")).
		Panel("net-io", panels.TimeSeries("Network I/O by Namespace",
			panels.PromQuery(k8squeries.NetworkReceiveByNS, "rx {{namespace}}"),
			panels.PromQuery(k8squeries.NetworkTransmitByNS, "tx {{namespace}}"),
		)).
		Panel("pvc-used-ts", panels.TimeSeriesExpr("PVC Usage Over Time", k8squeries.PVCUsedTS, "{{persistentvolumeclaim}}")).
		Panel("pvc-table", panels.TimeSeries("PVC Utilization",
			panels.PromQuery(k8squeries.PVCCapacity, "capacity"),
			panels.PromQuery(k8squeries.PVCUsed, "used"),
		))

	b = clusterOverviewNodeSectionPanels(b)

	b = b.Annotations([]cog.Builder[dashboardv2.AnnotationQueryKind]{panels.FiringAlertsAnnotation(k8squeries.ClusterAlertMatcher)}).
		Panel(panels.FiringAlertsElement, panels.ActiveAlertsTable(k8squeries.ClusterAlertMatcher))

	return b.RowsLayout(panels.RowsLayout(
		panels.FiringAlertsRow(),
		panels.Row("Cluster Overview", panels.Stack(
			panels.Full(4, "cluster-summary"),
			panels.Half(4, "cpu-req-cap", "mem-req-cap"),
		)...),
		panels.Row("Workload Health", panels.Stack(
			panels.Full(4, "workload-health"),
			panels.Half(8, "pod-restarts", "pod-status"),
			panels.Full(8, "node-pressure"),
		)...),
		panels.Row("Resource Utilization",
			panels.GridItem("cpu-usage", 0, 0, 12, 8),
			panels.GridItem("mem-usage", 12, 0, 12, 8),
			panels.GridItem("cpu-throttle", 0, 8, 12, 8),
			panels.GridItem("net-io", 12, 8, 12, 8),
			panels.GridItem("cpu-req-alloc-node", 0, 16, 12, 8),
			panels.GridItem("mem-req-alloc-node", 12, 16, 12, 8),
			panels.GridItem("packets-dropped", 0, 24, 12, 8),
			panels.GridItem("pods-per-node", 12, 24, 12, 8),
		),
		panels.Row("Storage", panels.Stack(
			panels.Half(8, "pvc-risk", "pvc-table"),
			panels.Full(8, "pvc-used-ts"),
		)...),
	))
}
