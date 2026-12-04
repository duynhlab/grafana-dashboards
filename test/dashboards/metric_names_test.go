package dashboards_test

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/duynhlab/grafana-dashboards/internal/registry"
)

// wrongMetricNames maps a metric name no exporter publishes to the name its
// exporter does publish. Each was found by diffing every name the boards
// reference against a Kind cluster's VictoriaMetrics __name__ list
// (2026-12-04): the right name was in the TSDB, the wrong one never is.
var wrongMetricNames = map[string]string{
	// kube-state-metrics: the readiness count is ..._replicas_ready.
	"kube_deployment_status_ready_replicas": "kube_deployment_status_replicas_ready",
	// CNPG's default pg_stat_checkpointer query exposes the PG17 columns
	// write_time and sync_time, with no checkpoint_ prefix.
	"cnpg_pg_stat_checkpointer_checkpoint_write_time": "cnpg_pg_stat_checkpointer_write_time",
	"cnpg_pg_stat_checkpointer_checkpoint_sync_time":  "cnpg_pg_stat_checkpointer_sync_time",
}

// TestNoKnownWrongMetricNames keeps the names above from coming back on any
// board or alert, and checks each panel that used one now reads the right name.
func TestNoKnownWrongMetricNames(t *testing.T) {
	var all strings.Builder
	for _, d := range registry.Dashboards {
		dash, err := d.Build().Build()
		if err != nil {
			t.Fatalf("%s: build: %v", d.UID, err)
		}
		body, err := json.Marshal(dash)
		if err != nil {
			t.Fatalf("%s: marshal: %v", d.UID, err)
		}
		all.Write(body)
		all.WriteByte('\n')
	}
	for _, a := range registry.Alerts {
		all.WriteString(a.Expr)
		all.WriteByte('\n')
	}
	text := all.String()
	for wrong, right := range wrongMetricNames {
		if regexp.MustCompile(`\b` + wrong + `\b`).MatchString(text) {
			t.Errorf("%s is not published by any exporter; use %s", wrong, right)
		}
		if !regexp.MustCompile(`\b` + right + `\b`).MatchString(text) {
			t.Errorf("%s is no longer referenced; the panel that read %s was dropped instead of fixed", right, wrong)
		}
	}
}
