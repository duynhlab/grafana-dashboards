package panels

import (
	"errors"
	"testing"

	"github.com/grafana/grafana-foundation-sdk/go/dashboardv2"
)

type failingPanel struct{}

func (failingPanel) Build() (dashboardv2.PanelKind, error) {
	return dashboardv2.PanelKind{}, errors.New("boom")
}

func TestDescribeSetsThePanelDescription(t *testing.T) {
	p, err := Describe("empty until set", Text("t", "body")).Build()
	if err != nil {
		t.Fatal(err)
	}
	if p.Spec.Description != "empty until set" || p.Spec.Title != "t" {
		t.Errorf("description=%q title=%q", p.Spec.Description, p.Spec.Title)
	}
	if _, err := Describe("x", failingPanel{}).Build(); err == nil {
		t.Fatal("expected the inner build error to propagate")
	}
}

func TestAxisRangeBoundsTheField(t *testing.T) {
	p, err := AxisRange(0, 1, SeriesExpr("t", "percentunit", "x", "")).Build()
	if err != nil {
		t.Fatal(err)
	}
	d := p.Spec.VizConfig.Spec.FieldConfig.Defaults
	if d.Min == nil || *d.Min != 0 || d.Max == nil || *d.Max != 1 {
		t.Errorf("min=%v max=%v, want 0 and 1", d.Min, d.Max)
	}
	if d.Unit == nil || *d.Unit != "percentunit" {
		t.Errorf("unit = %v, want the helper's unit kept", d.Unit)
	}
	if _, err := AxisRange(0, 1, failingPanel{}).Build(); err == nil {
		t.Fatal("expected the inner build error to propagate")
	}
}
