package panels

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/dashboardv2"
)

// Saturation colors a 0–1 utilization panel yellow to red by each series'
// peak, so the pod or node closest to its limit stands out. The scale is
// pinned to 0..1: a continuous scheme otherwise spans the data's own range and
// paints the busiest series red at any level.
//
// Use it only where higher is strictly worse and the ratio is bounded by 1.
// Error ratios keep thresholds; progress and hit ratios, where high is good,
// must not use it.
func Saturation(panel cog.Builder[dashboardv2.PanelKind]) cog.Builder[dashboardv2.PanelKind] {
	return modified{panel: panel, apply: func(p *dashboardv2.PanelKind) {
		peak := dashboardv2.FieldColorSeriesByModeMax
		defaults := &p.Spec.VizConfig.Spec.FieldConfig.Defaults
		defaults.Color = &dashboardv2.FieldColor{Mode: dashboardv2.FieldColorModeIdContinuousYlRd, SeriesBy: &peak}
		defaults.Min = Ptr(0)
		defaults.Max = Ptr(1)
	}}
}
