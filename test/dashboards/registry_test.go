package dashboards_test

import (
	"testing"

	"github.com/duynhlab/grafana-dashboards/internal/registry"
	"github.com/duynhlab/grafana-dashboards/internal/standards"
)

func TestDomainFolders(t *testing.T) {
	want := map[string]struct{}{
		standards.FolderKubernetes:    {},
		standards.FolderDatabases:     {},
		standards.FolderObservability: {},
		standards.FolderMicroservices: {},
		standards.FolderPlatform:      {},
		standards.FolderGateway:       {},
	}
	for _, folder := range registry.Folders() {
		delete(want, folder)
	}
	if len(want) != 0 {
		t.Fatalf("missing folders: %v", want)
	}

	for _, d := range registry.Dashboards {
		if d.Folder == "as-code" {
			t.Fatalf("dashboard %s still uses catch-all folder as-code", d.UID)
		}
	}
}

// retiredDashboards maps a removed UID to the reason it must not come back.
var retiredDashboards = map[string]string{
	// Pigsty postgres_exporter model (pg_*, pg:* rules, ins/cls): nothing
	// scrapes it since the move to CloudNativePG, so every panel was empty.
	"pg-exporter-instance": "CNPG boards cover PostgreSQL",
}

func TestRetiredDashboardsStayUnregistered(t *testing.T) {
	for _, d := range registry.Dashboards {
		if why, retired := retiredDashboards[d.UID]; retired {
			t.Errorf("dashboard %s is retired: %s", d.UID, why)
		}
	}
}

// Alert queries are evaluated outside any dashboard, so a template variable
// such as $cluster stays literal and matches nothing: the rule sits in NoData.
// Only Grafana's own $__ macros are allowed.
