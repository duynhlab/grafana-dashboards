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

// retiredMetricNames are names whose producer is gone, mapped to where the
// signal lives now. A panel reading one is permanently empty.
var retiredMetricNames = map[string]string{
	// auth-service was retired for Keycloak (RFC-0024 P5): logins, refresh
	// grants and password hashing are on keycloak-identity; Keycloak has no
	// self-registration and no token-family revocation.
	"auth_registrations_total":                   "keycloak-identity",
	"auth_refresh_operations_total":              "keycloak-identity",
	"auth_family_revocations_total":              "keycloak-identity",
	"auth_password_hash_duration_seconds_bucket": "keycloak-identity",
	// product-service dropped ReserveStock in 1.7.0; reservations are
	// inventory_reservation_total on inventory-overview.
	"product_stock_reservations_total": "inventory-overview",
	// Envoy Gateway v1.10.0 removed the watchable queue-depth gauge; upstream
	// keys its dashboard variables on watchable_subscribe_total instead.
	"watchable_depth": "eg-edge (watchable_subscribe_total)",
}

// TestNoRetiredMetricNames keeps the names above off every board and alert.
func TestNoRetiredMetricNames(t *testing.T) {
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
	for name, now := range retiredMetricNames {
		if regexp.MustCompile(`\b` + name + `\b`).MatchString(text) {
			t.Errorf("%s has no producer any more; the signal is on %s", name, now)
		}
	}
}
