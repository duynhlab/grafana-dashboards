package panels

import "testing"

func TestPromAnnotationCarriesTheQueryInBothPlaces(t *testing.T) {
	a, err := PromAnnotation("Deploys", "blue", "up", "{{job}}", "text").Build()
	if err != nil {
		t.Fatal(err)
	}
	spec, _ := a.Spec.Query.Spec.(map[string]any)
	if spec["expr"] != "up" || spec["refId"] != "Anno" {
		t.Errorf("query spec = %v", spec)
	}
	// The Prometheus datasource reads expr and formats from legacyOptions.
	if a.Spec.LegacyOptions["expr"] != "up" || a.Spec.LegacyOptions["titleFormat"] != "{{job}}" {
		t.Errorf("legacyOptions = %v", a.Spec.LegacyOptions)
	}
	if a.Spec.Name != "Deploys" || !a.Spec.Enable || a.Spec.IconColor != "blue" {
		t.Errorf("name=%q enable=%v color=%q", a.Spec.Name, a.Spec.Enable, a.Spec.IconColor)
	}
}
