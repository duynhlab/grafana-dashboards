package panels

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/dashboardv2"
)

// TestSeriesHelpersShowTheLegend pins the owner's default: every timeseries
// helper shows its legend as a list under the graph. The SDK serializes an
// unset legend as hidden, so a helper that forgets it ships unlabelled lines.
func TestSeriesHelpersShowTheLegend(t *testing.T) {
	q := PromQuery("up", "{{job}}")
	for name, panel := range map[string]cog.Builder[dashboardv2.PanelKind]{
		"Series":              Series("t", "short", q),
		"SeriesExpr":          SeriesExpr("t", "", "up", "{{job}}"),
		"SeriesQuantiles":     SeriesQuantiles("t", "s", "", "a", "b", "c"),
		"SeriesThresholdLine": SeriesThresholdLine("t", "short", []Threshold{Thr("green", nil)}, q),
		"TimeSeries":          TimeSeries("t", q),
		"TimeSeriesExpr":      TimeSeriesExpr("t", "up", "{{job}}"),
	} {
		t.Run(name, func(t *testing.T) {
			p, err := panel.Build()
			if err != nil {
				t.Fatal(err)
			}
			body, err := json.Marshal(p.Spec.VizConfig)
			if err != nil {
				t.Fatal(err)
			}
			s := string(body)
			for _, want := range []string{`"showLegend":true`, `"displayMode":"list"`, `"placement":"bottom"`} {
				if !strings.Contains(s, want) {
					t.Errorf("legend missing %s: %s", want, s)
				}
			}
		})
	}
}
