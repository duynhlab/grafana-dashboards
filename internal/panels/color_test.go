package panels

import (
	"testing"

	"github.com/grafana/grafana-foundation-sdk/go/dashboardv2"
)

func TestSaturationColorsByPeakOnAFixedScale(t *testing.T) {
	p, err := Saturation(SeriesExpr("t", "percentunit", "x", "")).Build()
	if err != nil {
		t.Fatal(err)
	}
	d := p.Spec.VizConfig.Spec.FieldConfig.Defaults
	if d.Color == nil || d.Color.Mode != dashboardv2.FieldColorModeIdContinuousYlRd {
		t.Fatalf("color = %+v, want continuous-YlRd", d.Color)
	}
	if d.Color.SeriesBy == nil || *d.Color.SeriesBy != dashboardv2.FieldColorSeriesByModeMax {
		t.Errorf("seriesBy = %v, want max: a series that peaked high must read hot", d.Color.SeriesBy)
	}
	// A continuous scheme spans the field's min..max. Left to the data, the
	// busiest series reads red at any level, so the scale is pinned to 0..1.
	if d.Min == nil || *d.Min != 0 || d.Max == nil || *d.Max != 1 {
		t.Errorf("min=%v max=%v, want 0 and 1", d.Min, d.Max)
	}
}
