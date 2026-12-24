package dashboards_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/duynhlab/grafana-dashboards/internal/registry"
)

// boardAlertMatchers is which VMAlert rules each board shows. The names come
// from homelab's prometheusrules/ (read 2026-12-09); this repository cannot
// see them, so a rule renamed there drops off its board without a failure here.
var boardAlertMatchers = map[string]string{
	"kubernetes-cluster-overview":       `alertname=~"Kube.*|CoreDNS.*|Etcd.*"`,
	"kubernetes-workloads":              `alertname=~"KubePod.*|KubeDeployment.*|KubeStatefulSet.*|KubeHPA.*|KubeJob.*|KubeContainer.*"`,
	"keda":                              `alertname=~"Keda.*"`,
	"pgdog":                             `alertname=~"PgDog.*"`,
	"pg-maintenance":                    `alertname=~"CNPG.*|Cnpg.*|Postgres.*"`,
	"postgresql-query-telemetry":        `alertname=~"PgStatCh.*"`,
	"keycloak-identity":                 `alertname=~"Keycloak.*"`,
	"cert-manager":                      `alertname=~"CertManager.*"`,
	"eg-edge":                           `alertname=~"Edge.*|EnvoyGateway.*"`,
	"otel-collector-health":             `alertname=~"Otel.*"`,
	"microservices-monitoring-001-otel": `alertname=~"Microservice.*|Grpc.*|DBClient.*|Pgx.*"`,
	"inventory-overview":                `alertname=~"Inventory.*"`,
}

// TestBoardsShowTheirFiringAlerts: each listed board opens with a firing-alerts
// table and marks firing alerts on its graphs, both reading VMAlert's ALERTS
// series. Grafana evaluates nothing; the rules live in homelab.
func TestBoardsShowTheirFiringAlerts(t *testing.T) {
	found := 0
	for _, def := range registry.Dashboards {
		matcher, ok := boardAlertMatchers[def.UID]
		if !ok {
			continue
		}
		found++
		dash, err := def.Build().Build()
		if err != nil {
			t.Fatalf("%s: build: %v", def.UID, err)
		}
		table := dash.Elements["firing-alerts"].PanelKind
		if table == nil {
			t.Errorf("%s: no firing-alerts table", def.UID)
			continue
		}
		body, _ := json.Marshal(table)
		if !strings.Contains(string(body), `ALERTS_FOR_STATE{`+strings.ReplaceAll(matcher, `"`, `\"`)+`}`) {
			t.Errorf("%s: firing-alerts table does not select %s", def.UID, matcher)
		}
		annotated := false
		for _, a := range dash.Annotations {
			expr, _ := a.Spec.LegacyOptions["expr"].(string)
			if a.Spec.Name == "Firing alerts (VMAlert)" && strings.Contains(expr, matcher) {
				annotated = true
			}
		}
		if !annotated {
			t.Errorf("%s: no firing-alerts annotation for %s", def.UID, matcher)
		}
		first := dash.Layout.RowsLayoutKind.Spec.Rows[0].Spec
		if first.Title == nil || *first.Title != "Firing alerts" {
			t.Errorf("%s: the firing-alerts row must come first", def.UID)
		}
	}
	if found != len(boardAlertMatchers) {
		t.Errorf("matched %d registered boards, want %d: a UID in boardAlertMatchers is wrong", found, len(boardAlertMatchers))
	}
}
