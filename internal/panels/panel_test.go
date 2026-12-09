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
	if p.Spec.Description == nil || *p.Spec.Description != "empty until set" || p.Spec.Title != "t" {
		t.Errorf("description=%v title=%q", p.Spec.Description, p.Spec.Title)
	}
	if _, err := Describe("x", failingPanel{}).Build(); err == nil {
		t.Fatal("expected the inner build error to propagate")
	}
}

func TestDescribeWithAnEmptyStringLeavesNoDescription(t *testing.T) {
	// The SDK made description optional (omitempty) in v0.0.22. A pointer to ""
	// would still serialise "description": "", so an empty one must stay nil.
	p, err := Describe("", Text("t", "body")).Build()
	if err != nil {
		t.Fatal(err)
	}
	if p.Spec.Description != nil {
		t.Errorf("description = %q, want unset", *p.Spec.Description)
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

func TestStatAndGaugeCarryTheirThresholds(t *testing.T) {
	steps := []Threshold{Thr("green", nil), Thr("red", Ptr(1))}
	for name, panel := range map[string]interface {
		Build() (dashboardv2.PanelKind, error)
	}{
		"stat":  Stat("t", steps, "x", ""),
		"gauge": Gauge("t", steps, "x", ""),
	} {
		p, err := panel.Build()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		th := p.Spec.VizConfig.Spec.FieldConfig.Defaults.Thresholds
		if th == nil || len(th.Steps) != 2 || th.Steps[1].Value == nil || *th.Steps[1].Value != 1 {
			t.Errorf("%s: thresholds = %+v, want the two given steps", name, th)
		}
	}
}

func TestNeutralIsOneBaseStep(t *testing.T) {
	steps := Neutral()
	if len(steps) != 1 || steps[0].Value != nil || steps[0].Color != "blue" {
		t.Errorf("Neutral() = %+v, want one blue base step", steps)
	}
}
