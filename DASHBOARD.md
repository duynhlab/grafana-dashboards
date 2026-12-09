# Dashboard & alert catalog

The inventory this repository generates: 19 dashboards across 6 folders, and 4
alert rules. For what the repository is and how to build a board, see
[`README.md`](README.md). This file is the catalog; keep it in step with
`internal/registry/` whenever a dashboard, alert, or folder is added, removed, or
renamed.

## Dashboards

Every query uses a logical datasource resolved at deploy time: `prometheus`
(homelab maps it to VictoriaMetrics) or, for the pg_stat_ch board, `clickhouse`
(homelab's ClickHouse datasource uid). *Elements* is the number of panels and
other elements in the generated spec.

| Folder | UID | Title | Elements | What it shows |
|---|---|---|---:|---|
| Kubernetes | `kubernetes-cluster-overview` | Kubernetes Cluster Overview | 19 | Cluster health by the USE method: node and pod counts, workload health, utilization, persistent-volume storage |
| Kubernetes | `kubernetes-workloads` | Kubernetes Workloads | 12 | Per-workload and per-pod CPU, memory, network and reliability, filtered by namespace and owner |
| Kubernetes | `keda` | KEDA — Worker Autoscaling | 14 | What the Temporal scaler computed per worker version, what the HPA did, the backlog it scales on, KEDA's own health |
| Databases | `pg-io-waits` | PostgreSQL — IO & Waits (pg_stat_io) | 10 | IO attribution from PostgreSQL 18 `pg_stat_io` and sampled wait classes |
| Databases | `pg-maintenance` | PostgreSQL — Maintenance (CNPG) | 16 | Locks and blocking, checkpointer, autovacuum and bloat, long transactions, VACUUM progress |
| Databases | `pg-query-performance` | PostgreSQL — Query Performance (pg_stat_statements) | 11 | Throughput, latency, cache efficiency, block I/O, top statements |
| Databases | `pgdog` | PGDog | 31 | PGDog pooler: clients, servers, transactions, queries, traffic, prepared statements, mirroring |
| Databases | `postgresql-query-telemetry` | PostgreSQL — Query telemetry (pg_stat_ch) | 31 | Per-execution statement events from the pg_stat_ch extension, read from ClickHouse (logical datasource `clickhouse`): p50/p95/p99 over time, statements/s by operation, database and `application_name`, errors (ERROR and above) and warnings by SQLSTATE, WAL and dirtied-block writes, top statements, work_mem spills, a per-`query_id` drill-down (textbox), load and error rate by `application_name`/role from the 1-minute rollup, the roles whose statements arrive without an `application_name`, JIT and parallel-worker shortfall (collapsed), plus the exporter's own health from Prometheus. A *Sessions* variable hides the platform's own sessions (CNPG, PgDog's health check, Barman, the grant jobs) by default |
| Observability | `temporal-worker` | Temporal — Workflows & Activities | 21 | Both halves of Temporal: SDK/worker metrics over OTLP and server metrics (gRPC by role, persistence, task-queue backlog) |
| Observability | `temporal-worker-controller` | Temporal Worker Controller — Versioned Rollouts | 18 | Temporal Worker Controller rollouts per worker build ID: versioned Deployment and KEDA HPA replicas, SDK slot utilization and raw slot gauges, server backlog per version (`__unversioned__` excluded), and the controller's reconcile, workqueue and webhook health. Links to `keda` and `temporal-worker`, which own the scaler internals and workflow/activity RED |
| Observability | `otel-collector-health` | OTel Collector Health | 11 | Collector pipeline throughput, exporter fan-out, self resource usage |
| Microservices | `microservices-monitoring-001-otel` | Microservices (OTel) | 36 | Port of the helm-charts board (its ten overview tiles folded into two stat panels): Go services RED, Go runtime and HTTP I/O, east-west gRPC by method and per callee, and the `otelpgx` DB client and pool (including the `pkg/dbx` dead-connection and connect-failure counters), from OpenTelemetry semantic-convention metrics keyed on `service_name`. Adds deploy markers, a running-versions table, and links from per-service series to their traces and logs |
| Microservices | `business-otel` | Microservices — Business KPIs | 33 | Business KPIs, one row per domain: payments, orders and saga, product, cart, shipping, user, review, notification, checkout (sign-in is on `keycloak-identity`, stock reservations on `inventory-overview`) |
| Microservices | `red-spanmetrics` | Microservices — RED Span Metrics | 5 | RED per service from the Collector's spanmetrics connector — distinct from the board above, which reads `http_server_*`/`rpc_server_*` directly |
| Microservices | `rfc0021-baseline` | Order Saga & Payment — Cutover Baseline | 8 | The order-saga and payment signals every cutover gate is judged against |
| Microservices | `inventory-overview` | Inventory Service — Stock Authority | 8 | Reservation FSM outcomes, availability checks, gRPC RED, DB latency |
| Platform | `cert-manager` | cert-manager | 14 | Certificate readiness and time to expiry, controller sync, work queues, ACME traffic |
| Platform | `keycloak-identity` | Keycloak — Identity | 15 | Auth event rates and failure ratio, realm and token endpoint latency against a 250 ms SLO, JVM and DB pool |
| API Gateway | `eg-edge` | Envoy Gateway — Edge Overview | 19 | Edge golden signals on the data plane, control-plane health, process-level resources |

Notes:

- **Recording rules required.** `rfc0021-baseline` and `inventory-overview` read
  `rfc0021:*` and `inventory:*` recording rules, not raw metrics. They live in
  homelab under
  `kubernetes/infra/configs/observability/metrics/prometheusrules/microservices/`;
  without them the two boards are empty.
- **Firing alerts.** Twelve boards open with a *Firing alerts* table and mark
  firing alerts on their graphs. Both read the `ALERTS` / `ALERTS_FOR_STATE`
  series VMAlert remote-writes to VictoriaMetrics; Grafana evaluates no rule
  for them. Each board selects its rules by `alertname` prefix
  (`internal/queries/prometheus/<domain>/alert_matchers.go`), taken from
  homelab's `prometheusrules/`. A rule renamed in homelab drops off its board
  without failing anything here, so re-read the names when rules change.
- **PostgreSQL version.** The PostgreSQL boards are tested on PostgreSQL 18.
- **Provenance.** Ported boards record the source path and the commit they were
  read at in their query file. `microservices-monitoring-001-otel` and
  `business-otel` came from the `duynhlab/helm-charts` `grafana-dashboards` chart,
  `pgdog` from Grafana.com dashboard 24583, and the rest from JSON that homelab
  used to vendor.

## Folders

| Title | UID | Dashboards | Alert groups |
|---|---|---|---|
| Kubernetes | `kubernetes` | `kubernetes-cluster-overview`, `kubernetes-workloads`, `keda` | `kubernetes` |
| Databases | `databases` | `pg-io-waits`, `pg-maintenance`, `pg-query-performance`, `pgdog`, `postgresql-query-telemetry` | `databases` |
| Observability | `observability` | `temporal-worker`, `temporal-worker-controller`, `otel-collector-health` | — |
| Microservices | `microservices` | `microservices-monitoring-001-otel`, `business-otel`, `red-spanmetrics`, `rfc0021-baseline`, `inventory-overview` | — |
| Platform | `platform` | `cert-manager`, `keycloak-identity` | — |
| API Gateway | `api-gateway` | `eg-edge` | — |

The folder UID is the slug of its title. Other dashboards can share these folders
by UID; homelab files its Envoy Gateway, service-graph and Vector boards into
`api-gateway`, `microservices` and `observability`.

## Alert rules

| UID | Title | Group / folder | Severity | For | Linked dashboard | Fires when |
|---|---|---|---|---|---|---|
| `kubernetes_crashlooping_pods` | Kubernetes crashlooping pods | `kubernetes` / Kubernetes | warning | 5m | `kubernetes-cluster-overview` | any container is waiting in `CrashLoopBackOff` |
| `kubernetes_pending_pods` | Kubernetes pending pods | `kubernetes` / Kubernetes | warning | 15m | `kubernetes-cluster-overview` | any pod is `Pending` |
| `kubernetes_pvcs_at_risk` | Kubernetes PVCs above 80% used | `kubernetes` / Kubernetes | warning | 15m | `kubernetes-cluster-overview` | any PVC is more than 80% full |
| `postgres_backends_waiting` | PostgreSQL backends waiting | `databases` / Databases | warning | 10m | `pg-io-waits` | CNPG reports waiting backends |

Every rule shares one shape: a 1-minute group interval, an instant query over the
last 10 minutes against datasource UID `prometheus`, a threshold of `> 0`, and
`NoData` / `Error` as the no-data and error states. Each rule carries the
`dashboard_uid` annotation of the board that explains it.
