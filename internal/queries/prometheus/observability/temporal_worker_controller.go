package observability

// PromQL for the Temporal Worker Controller rollout board.
//
// Modeled on the upstream demo board "Temporal Worker Controller — HPA
// Scaling", temporalio/temporal-worker-controller
// internal/demo/k8s/grafana-dashboard.json at commit
// 29c2ab6817f28083fed6316713686b8016e9b311. Its shape is kept (replicas,
// slot utilization and backlog per version, raw slot gauges); every query
// is rewritten for the metrics this platform emits, measured on Kind
// 2026-12-04 (controller v1.15.0, chart 0.34.0). The demo's
// namespace="default", task_queue="default/helloworld", its
// temporal_slot_utilization recording rule and the
// temporal_worker_build_id / temporal_worker_deployment_name labels do not
// exist here.
//
// The replica and HPA series reuse the keda board's constants
// (internal/queries/prometheus/kubernetes/keda.go).

// Template variables. $namespace holds the Kubernetes namespaces the
// versioned workers run in; the SDK calls it k8s_namespace_name and
// kube-state-metrics exported_namespace, and every query filters the label
// its source carries.
const (
	// TWCNamespaceLabelValues reads the SDK slot gauges, restricted to the
	// application workers (Temporal's own internal worker has no
	// service_version).
	TWCNamespaceLabelValues = `label_values(temporal_worker_task_slots_used{service_version!=""}, k8s_namespace_name)`

	// TWCServiceNameLabelValues lists the worker services in $namespace.
	TWCServiceNameLabelValues = `label_values(temporal_worker_task_slots_used{service_version!="", k8s_namespace_name=~"$namespace"}, service_name)`

	// TWCDeploymentLabelValues lists the controller's versioned Deployments,
	// named <workerdeployment>-<build id, dots to dashes>, so the name ends
	// in the dashed semver of the build ID. Matching that suffix keeps the
	// namespaces' other Deployments (the API services) off the replica
	// panel, which reads "All" as the alternation of these values.
	TWCDeploymentLabelValues = `label_values(kube_deployment_status_replicas{exported_namespace=~"$namespace", deployment=~".+-[0-9]+-[0-9]+-[0-9]+-.+"}, deployment)`
)

// Rollout: what the HPA KEDA renders per version asked for.
const (
	// TWCHPADesiredReplicas pairs with kubernetes.KedaHPACurrentReplicas.
	TWCHPADesiredReplicas = `sum by (horizontalpodautoscaler) (kube_horizontalpodautoscaler_status_desired_replicas{exported_namespace=~"$namespace", horizontalpodautoscaler=~"keda-hpa-.*"})`
)

// Worker SDK slots. Temporal's Go SDK exports these as OTel gauges (no
// _total); service_version is the worker build ID. LocalActivityWorker is
// left out of utilization: local activities run inside a workflow task and
// do not drain the task queue the controller versions.
const (
	// TWCSlotUtilizationPerVersion is used / (used + available) per build ID.
	TWCSlotUtilizationPerVersion = `sum by (service_name, service_version, worker_type) (temporal_worker_task_slots_used{worker_type!="LocalActivityWorker", service_version!="", k8s_namespace_name=~"$namespace", service_name=~"$service_name"}) / clamp_min(sum by (service_name, service_version, worker_type) (temporal_worker_task_slots_used{worker_type!="LocalActivityWorker", service_version!="", k8s_namespace_name=~"$namespace", service_name=~"$service_name"} + temporal_worker_task_slots_available{worker_type!="LocalActivityWorker", service_version!="", k8s_namespace_name=~"$namespace", service_name=~"$service_name"}), 1)`

	TWCActivitySlotsUsed      = `sum by (k8s_pod_name, service_version) (temporal_worker_task_slots_used{worker_type="ActivityWorker", service_version!="", k8s_namespace_name=~"$namespace", service_name=~"$service_name"})`
	TWCActivitySlotsAvailable = `sum by (k8s_pod_name, service_version) (temporal_worker_task_slots_available{worker_type="ActivityWorker", service_version!="", k8s_namespace_name=~"$namespace", service_name=~"$service_name"})`
	TWCWorkflowSlotsUsed      = `sum by (k8s_pod_name, service_version) (temporal_worker_task_slots_used{worker_type="WorkflowWorker", service_version!="", k8s_namespace_name=~"$namespace", service_name=~"$service_name"})`
	TWCWorkflowSlotsAvailable = `sum by (k8s_pod_name, service_version) (temporal_worker_task_slots_available{worker_type="WorkflowWorker", service_version!="", k8s_namespace_name=~"$namespace", service_name=~"$service_name"})`
)

// Server backlog per version. Same aggregation as ServerTaskQueueBacklogCount
// and the keda board's KedaTaskQueueBacklog (sum over partitions only), split
// by task type as the demo does and with the __unversioned__ series dropped:
// this board is about versions, and that series is not one. The server
// labels carry no Kubernetes namespace, so $namespace does not apply.
const (
	TWCWorkflowBacklogPerVersion = `sum by (taskqueue, task_type, worker_version) (approximate_backlog_count{job=~".*temporal.*", task_type="Workflow", worker_version!="__unversioned__"})`
	TWCActivityBacklogPerVersion = `sum by (taskqueue, task_type, worker_version) (approximate_backlog_count{job=~".*temporal.*", task_type="Activity", worker_version!="__unversioned__"})`
)

// Controller health. controller-runtime and workqueue metric names are
// emitted by every operator on the cluster, so every selector carries the
// controller's scrape job. Of its three controllers only workerdeployment
// is live; deprecated-tc and deprecated-twd always read 0 and are dropped.
const (
	TWCControllerUp = `min(up{job="temporal-worker-controller-metrics-service"})`

	TWCReconcileRate              = `sum by (result) (rate(controller_runtime_reconcile_total{job="temporal-worker-controller-metrics-service", controller!~"deprecated-.*"}[$__rate_interval]))`
	TWCReconcileErrorRate         = `sum(rate(controller_runtime_reconcile_errors_total{job="temporal-worker-controller-metrics-service", controller!~"deprecated-.*"}[$__rate_interval]))`
	TWCReconcileTerminalErrorRate = `sum(rate(controller_runtime_terminal_reconcile_errors_total{job="temporal-worker-controller-metrics-service", controller!~"deprecated-.*"}[$__rate_interval]))`
	TWCReconcilePanics            = `sum(increase(controller_runtime_reconcile_panics_total{job="temporal-worker-controller-metrics-service", controller!~"deprecated-.*"}[$__rate_interval]))`

	TWCReconcileDurationP50 = `histogram_quantile(0.50, sum by (le) (rate(controller_runtime_reconcile_time_seconds_bucket{job="temporal-worker-controller-metrics-service", controller!~"deprecated-.*"}[$__rate_interval])))`
	TWCReconcileDurationP95 = `histogram_quantile(0.95, sum by (le) (rate(controller_runtime_reconcile_time_seconds_bucket{job="temporal-worker-controller-metrics-service", controller!~"deprecated-.*"}[$__rate_interval])))`
	TWCReconcileDurationP99 = `histogram_quantile(0.99, sum by (le) (rate(controller_runtime_reconcile_time_seconds_bucket{job="temporal-worker-controller-metrics-service", controller!~"deprecated-.*"}[$__rate_interval])))`

	TWCActiveWorkers           = `sum(controller_runtime_active_workers{job="temporal-worker-controller-metrics-service", controller!~"deprecated-.*"})`
	TWCMaxConcurrentReconciles = `sum(controller_runtime_max_concurrent_reconciles{job="temporal-worker-controller-metrics-service", controller!~"deprecated-.*"})`

	// Workqueue series are keyed by `name`, as on the cert-manager board.
	TWCWorkqueueDepth             = `sum by (name) (workqueue_depth{job="temporal-worker-controller-metrics-service", name!~"deprecated-.*"})`
	TWCWorkqueueAddRate           = `sum by (name) (rate(workqueue_adds_total{job="temporal-worker-controller-metrics-service", name!~"deprecated-.*"}[$__rate_interval]))`
	TWCWorkqueueRetryRate         = `sum by (name) (rate(workqueue_retries_total{job="temporal-worker-controller-metrics-service", name!~"deprecated-.*"}[$__rate_interval]))`
	TWCWorkqueueQueueDurationP95  = `histogram_quantile(0.95, sum by (le, name) (rate(workqueue_queue_duration_seconds_bucket{job="temporal-worker-controller-metrics-service", name!~"deprecated-.*"}[$__rate_interval])))`
	TWCWorkqueueWorkDurationP95   = `histogram_quantile(0.95, sum by (le, name) (rate(workqueue_work_duration_seconds_bucket{job="temporal-worker-controller-metrics-service", name!~"deprecated-.*"}[$__rate_interval])))`
	TWCWorkqueueLongestProcessor  = `max by (name) (workqueue_longest_running_processor_seconds{job="temporal-worker-controller-metrics-service", name!~"deprecated-.*"})`
	TWCWorkqueueUnfinishedWorkSec = `max by (name) (workqueue_unfinished_work_seconds{job="temporal-worker-controller-metrics-service", name!~"deprecated-.*"})`

	TWCWebhookRequestRate = `sum by (webhook, code) (rate(controller_runtime_webhook_requests_total{job="temporal-worker-controller-metrics-service"}[$__rate_interval]))`
	TWCWebhookLatencyP95  = `histogram_quantile(0.95, sum by (le, webhook) (rate(controller_runtime_webhook_latency_seconds_bucket{job="temporal-worker-controller-metrics-service"}[$__rate_interval])))`
	TWCWebhookLatencyP99  = `histogram_quantile(0.99, sum by (le, webhook) (rate(controller_runtime_webhook_latency_seconds_bucket{job="temporal-worker-controller-metrics-service"}[$__rate_interval])))`
)
