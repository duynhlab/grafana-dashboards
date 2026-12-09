package panels

import (
	"encoding/json"
	"strings"
	"testing"
)

const testMatcher = `alertname=~"Kube.*"`

func TestFiringAlertsExprSelectsOnlyFiring(t *testing.T) {
	got := FiringAlertsExpr(testMatcher)
	want := `ALERTS{alertstate="firing", alertname=~"Kube.*"}`
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestFiringForExprDropsPendingAlerts(t *testing.T) {
	got := firingForExpr(testMatcher)
	// ALERTS_FOR_STATE has no alertstate label and covers pending alerts too;
	// the join on firing ALERTS is what keeps pending ones out of the table.
	for _, part := range []string{
		`time() - ALERTS_FOR_STATE{alertname=~"Kube.*"}`,
		`and ignoring(alertstate) ALERTS{alertstate="firing", alertname=~"Kube.*"}`,
	} {
		if !strings.Contains(got, part) {
			t.Errorf("%s: missing %q", got, part)
		}
	}
}

func TestFiringAlertsAnnotationQueriesFiringAlerts(t *testing.T) {
	a, err := FiringAlertsAnnotation(testMatcher).Build()
	if err != nil {
		t.Fatal(err)
	}
	spec, _ := a.Spec.Query.Spec.(map[string]any)
	if spec["expr"] != FiringAlertsExpr(testMatcher) {
		t.Errorf("annotation expr = %v", spec["expr"])
	}
	if a.Spec.LegacyOptions["titleFormat"] != "{{alertname}}" {
		t.Errorf("titleFormat = %v", a.Spec.LegacyOptions["titleFormat"])
	}
}

func TestActiveAlertsTableIsADescribedInstantTable(t *testing.T) {
	p, err := ActiveAlertsTable(testMatcher).Build()
	if err != nil {
		t.Fatal(err)
	}
	if p.Spec.Description == nil {
		t.Error("the table must say where the rules live")
	}
	body, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	for _, part := range []string{`"instant":true`, `"format":"table"`, `ALERTS_FOR_STATE`, `"dtdurations"`} {
		if !strings.Contains(text, part) {
			t.Errorf("table panel missing %s", part)
		}
	}
}

func TestFiringAlertsRowHoldsTheTableFullWidth(t *testing.T) {
	r, err := FiringAlertsRow().Build()
	if err != nil {
		t.Fatal(err)
	}
	if r.Spec.Title == nil || *r.Spec.Title != "Firing alerts" {
		t.Errorf("title = %v", r.Spec.Title)
	}
	items := r.Spec.Layout.GridLayoutKind.Spec.Items
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	s := items[0].Spec
	if s.Element.Name != FiringAlertsElement || s.Width != 24 || s.Height < 8 {
		t.Errorf("item = %+v, want %s at w24 h>=8", s, FiringAlertsElement)
	}
}
