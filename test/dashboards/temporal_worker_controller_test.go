package dashboards_test

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/grafana/grafana-foundation-sdk/go/dashboardv2"

	"github.com/duynhlab/grafana-dashboards/internal/registry"
	"github.com/duynhlab/grafana-dashboards/internal/standards"
)

const (
	twcUID   = "temporal-worker-controller"
	twcTitle = "Temporal Worker Controller — Versioned Rollouts"
	// twcJob scopes every controller query: controller-runtime and workqueue
	// metric names are emitted by every operator on the cluster.
	twcJob = `job="temporal-worker-controller-metrics-service"`
)

// twcPanels is the designed element set, by element name.
var twcPanels = []string{
	// Rollout — replicas per version
	"versioned-deployment-replicas",
	"hpa-current-vs-desired",
	// Slot utilization per version
	"slot-utilization-per-version",
	// Backlog per version
	"workflow-backlog-per-version",
	"activity-backlog-per-version",
	// Raw slot gauges
	"activity-slot-gauges",
	"workflow-slot-gauges",
	// Controller — reconcile
	"controller-up",
	"reconcile-rate",
	"reconcile-errors",
	"reconcile-duration",
	"reconcile-workers",
	"workqueue-depth",
	// Controller — workqueue and webhook
	"workqueue-adds-retries",
	"workqueue-latency",
	"workqueue-stuck-work",
	"webhook-requests",
	"webhook-latency",
}

// twcDefinition returns the registry entry, so the test fails (rather than
// failing to compile) until the board is registered.
func twcDefinition(t *testing.T) registry.DashboardDefinition {
	t.Helper()
	for _, d := range registry.Dashboards {
		if d.UID == twcUID {
			return d
		}
	}
	t.Fatalf("dashboard %s is not registered", twcUID)
	return registry.DashboardDefinition{}
}

func twcBuild(t *testing.T) (dashboardv2.Dashboard, []byte) {
	t.Helper()
	def := twcDefinition(t)
	dash, err := def.Build().Build()
	if err != nil {
		t.Fatalf("build dashboard: %v", err)
	}
	body, err := json.Marshal(dash)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return dash, body
}

// twcExprs returns every PromQL expression on the board, keyed by element name.
func twcExprs(t *testing.T, body []byte) map[string][]string {
	t.Helper()
	var doc struct {
		Elements map[string]struct {
			Spec struct {
				Data struct {
					Spec struct {
						Queries []struct {
							Spec struct {
								Query struct {
									Spec struct {
										Expr string `json:"expr"`
									} `json:"spec"`
								} `json:"query"`
							} `json:"spec"`
						} `json:"queries"`
					} `json:"spec"`
				} `json:"data"`
			} `json:"spec"`
		} `json:"elements"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		t.Fatalf("unmarshal elements: %v", err)
	}
	out := map[string][]string{}
	for name, el := range doc.Elements {
		for _, q := range el.Spec.Data.Spec.Queries {
			out[name] = append(out[name], q.Spec.Query.Spec.Expr)
		}
	}
	return out
}

func TestTemporalWorkerControllerRegistration(t *testing.T) {
	def := twcDefinition(t)
	if def.Folder != standards.FolderObservability {
		t.Errorf("folder = %q, want %q (beside temporal-worker)", def.Folder, standards.FolderObservability)
	}
	if def.Domain != standards.DomainObservability {
		t.Errorf("domain = %q, want %q", def.Domain, standards.DomainObservability)
	}

	dash, body := twcBuild(t)
	if dash.Title != twcTitle {
		t.Fatalf("unexpected title: %s", dash.Title)
	}
	if len(dash.Variables) != 3 {
		t.Fatalf("expected 3 variables (namespace, service_name, deployment), got %d", len(dash.Variables))
	}

	manifest, err := dashboardv2.Manifest(twcUID, def.Build()).Build()
	if err != nil {
		t.Fatalf("build manifest: %v", err)
	}
	if manifest.Metadata.Name != twcUID {
		t.Fatalf("unexpected manifest name: %s", manifest.Metadata.Name)
	}

	// Cross-links to the two boards this one must not duplicate.
	s := string(body)
	for _, link := range []string{`"url":"/d/keda"`, `"url":"/d/temporal-worker"`} {
		if !strings.Contains(s, link) {
			t.Errorf("missing dashboard link %s", link)
		}
	}
	registered := map[string]bool{}
	for _, d := range registry.Dashboards {
		registered[d.UID] = true
	}
	for _, uid := range []string{"keda", "temporal-worker"} {
		if !registered[uid] {
			t.Errorf("linked dashboard %s is not registered", uid)
		}
	}
}

func TestTemporalWorkerControllerPanels(t *testing.T) {
	dash, body := twcBuild(t)

	got := make([]string, 0, len(dash.Elements))
	for name := range dash.Elements {
		got = append(got, name)
	}
	want := append([]string(nil), twcPanels...)
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("elements mismatch\n got: %v\nwant: %v", got, want)
	}

	exprs := twcExprs(t, body)
	for _, name := range twcPanels {
		if len(exprs[name]) == 0 {
			t.Errorf("%s: no query", name)
		}
		for _, e := range exprs[name] {
			if strings.TrimSpace(e) == "" {
				t.Errorf("%s: empty expression", name)
			}
		}
	}
}

func TestTemporalWorkerControllerQueries(t *testing.T) {
	_, body := twcBuild(t)
	exprs := twcExprs(t, body)

	slotSelector := regexp.MustCompile(`temporal_worker_task_slots_(?:used|available)\{([^}]*)\}`)
	backlogShape := regexp.MustCompile(`^sum by \(taskqueue, task_type, worker_version\) \(approximate_backlog_count\{([^}]*)\}\)$`)

	var sawController, sawSlots, sawBacklog, sawWorkflowBacklog, sawActivityBacklog bool
	for name, list := range exprs {
		for _, e := range list {
			// Controller scope: the metric names are shared with KEDA, ESO, CNPG...
			if strings.Contains(e, "controller_runtime_") || strings.Contains(e, "workqueue_") || strings.Contains(e, "up{") {
				sawController = true
				if strings.Count(e, "{") != strings.Count(e, twcJob) {
					t.Errorf("%s: every controller selector must carry %s: %s", name, twcJob, e)
				}
			}
			for _, reconcile := range []string{"controller_runtime_reconcile", "controller_runtime_active_workers", "controller_runtime_max_concurrent_reconciles"} {
				if strings.Contains(e, reconcile) && !strings.Contains(e, `controller!~"deprecated-.*"`) {
					t.Errorf("%s: %s must drop the always-zero deprecated controllers: %s", name, reconcile, e)
				}
			}
			if strings.Contains(e, "workqueue_") && !strings.Contains(e, `name!~"deprecated-.*"`) {
				t.Errorf("%s: workqueue query must drop the deprecated controllers' queues: %s", name, e)
			}

			// SDK slots: the server's internal worker (service_name="worker")
			// carries no service_version.
			for _, m := range slotSelector.FindAllStringSubmatch(e, -1) {
				sawSlots = true
				if !strings.Contains(m[1], `service_version!=""`) {
					t.Errorf("%s: slot selector must require service_version: {%s}", name, m[1])
				}
			}
			if strings.Contains(e, "temporal_worker_task_slots_") && strings.Contains(e, `service_name="worker"`) {
				t.Errorf("%s: slot query selects the server's internal worker: %s", name, e)
			}

			// Backlog: sum over partitions only, versioned series only.
			if strings.Contains(e, "approximate_backlog_count") {
				sawBacklog = true
				m := backlogShape.FindStringSubmatch(e)
				if m == nil {
					t.Errorf("%s: backlog must be sum by (taskqueue, task_type, worker_version) (...): %s", name, e)
					continue
				}
				if !strings.Contains(m[1], `worker_version!="__unversioned__"`) {
					t.Errorf("%s: backlog must exclude __unversioned__: %s", name, e)
				}
				if strings.Contains(m[1], `task_type="Workflow"`) {
					sawWorkflowBacklog = true
				}
				if strings.Contains(m[1], `task_type="Activity"`) {
					sawActivityBacklog = true
				}
			}

			// Nothing from the upstream demo survives.
			for _, forbidden := range []string{
				"default", "helloworld",
				"temporal_worker_build_id", "temporal_worker_deployment_name",
				"temporal_slot_utilization", "temporal_approximate_backlog_count",
				"checkout", "order-fulfillment", "order_fulfillment",
				"[5m]",
			} {
				if strings.Contains(e, forbidden) {
					t.Errorf("%s: expression contains %q: %s", name, forbidden, e)
				}
			}
		}
	}
	if !sawController || !sawSlots || !sawBacklog || !sawWorkflowBacklog || !sawActivityBacklog {
		t.Fatalf("coverage gap: controller=%v slots=%v backlog=%v workflow=%v activity=%v",
			sawController, sawSlots, sawBacklog, sawWorkflowBacklog, sawActivityBacklog)
	}

	s := string(body)
	for _, forbidden := range []string{"DS_PROMETHEUS", "helloworld"} {
		if strings.Contains(s, forbidden) {
			t.Errorf("marshalled JSON must not contain %q", forbidden)
		}
	}
}

// TestTemporalWorkerControllerLayout enforces the owner's layout rule: each
// grid row holds one full-width panel or two half-width panels, never three,
// and no panel is short.
func TestTemporalWorkerControllerLayout(t *testing.T) {
	dash, body := twcBuild(t)

	var doc struct {
		Layout struct {
			Kind string `json:"kind"`
			Spec struct {
				Rows []struct {
					Spec struct {
						Title  string `json:"title"`
						Layout struct {
							Spec struct {
								Items []struct {
									Spec struct {
										X       int64 `json:"x"`
										Y       int64 `json:"y"`
										Width   int64 `json:"width"`
										Height  int64 `json:"height"`
										Element struct {
											Name string `json:"name"`
										} `json:"element"`
									} `json:"spec"`
								} `json:"items"`
							} `json:"spec"`
						} `json:"layout"`
					} `json:"spec"`
				} `json:"rows"`
			} `json:"spec"`
		} `json:"layout"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		t.Fatalf("unmarshal layout: %v", err)
	}
	if doc.Layout.Kind != "RowsLayout" {
		t.Fatalf("layout kind = %s, want RowsLayout", doc.Layout.Kind)
	}

	placed := map[string]bool{}
	for _, row := range doc.Layout.Spec.Rows {
		byY := map[int64][]int64{}
		for _, it := range row.Spec.Layout.Spec.Items {
			s := it.Spec
			if s.Width != 12 && s.Width != 24 {
				t.Errorf("%s/%s: width %d, want 12 or 24", row.Spec.Title, s.Element.Name, s.Width)
			}
			if s.Width < 12 {
				t.Errorf("%s/%s: narrower than 12", row.Spec.Title, s.Element.Name)
			}
			if s.Height < 8 {
				t.Errorf("%s/%s: height %d, want >= 8", row.Spec.Title, s.Element.Name, s.Height)
			}
			if s.X+s.Width > 24 {
				t.Errorf("%s/%s: x %d + width %d overflows the grid", row.Spec.Title, s.Element.Name, s.X, s.Width)
			}
			if placed[s.Element.Name] {
				t.Errorf("%s placed twice", s.Element.Name)
			}
			placed[s.Element.Name] = true
			byY[s.Y] = append(byY[s.Y], s.Width)
		}
		for y, widths := range byY {
			total := int64(0)
			for _, w := range widths {
				total += w
			}
			if len(widths) > 2 || total != 24 {
				t.Errorf("%s: grid row y=%d holds widths %v; want one 24 or two 12", row.Spec.Title, y, widths)
			}
		}
	}
	for name := range dash.Elements {
		if !placed[name] {
			t.Errorf("element %s is not placed in the layout", name)
		}
	}
}

// TestTemporalWorkerControllerSlotUtilizationAxis pins the ratio axis to 0..1.
// Unbounded, an all-zero series auto-scales to 0..100 and percentunit reads
// it as 0–10000 %.
func TestTemporalWorkerControllerSlotUtilizationAxis(t *testing.T) {
	dash, _ := twcBuild(t)
	el, ok := dash.Elements["slot-utilization-per-version"]
	if !ok || el.PanelKind == nil {
		t.Fatal("slot-utilization-per-version panel missing")
	}
	d := el.PanelKind.Spec.VizConfig.Spec.FieldConfig.Defaults
	if d.Unit == nil || *d.Unit != "percentunit" {
		t.Errorf("unit = %v, want percentunit", d.Unit)
	}
	if d.Min == nil || *d.Min != 0 || d.Max == nil || *d.Max != 1 {
		t.Errorf("min=%v max=%v, want 0 and 1", d.Min, d.Max)
	}
}
