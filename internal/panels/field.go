package panels

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/dashboardv2"
)

// Threshold is a single colored step in a panel's threshold configuration.
// A nil Value represents the base (-Infinity) step.
type Threshold struct {
	Color string
	Value *float64
}

// Ptr returns a pointer to the supplied float64. It is a convenience helper for
// declaring threshold step values inline.
func Ptr(v float64) *float64 { return &v }

// Thr builds a threshold step. Pass a nil value for the base step.
func Thr(color string, value *float64) Threshold {
	return Threshold{Color: color, Value: value}
}

// Neutral is a single blue base step for a value that carries no judgement,
// such as a count of nodes; it keeps Grafana's default red-at-80 off it.
func Neutral() []Threshold {
	return []Threshold{Thr("blue", nil)}
}

// thresholds converts a slice of steps into an absolute ThresholdsConfig builder.
func thresholds(steps []Threshold) cog.Builder[dashboardv2.ThresholdsConfig] {
	return dashboardv2.NewThresholdsConfigBuilder().
		Mode(dashboardv2.ThresholdsModeAbsolute).
		Steps(thresholdsConfig(steps).Steps)
}

// thresholdsConfig is thresholds as a plain value, for a field override.
func thresholdsConfig(steps []Threshold) dashboardv2.ThresholdsConfig {
	out := make([]dashboardv2.Threshold, 0, len(steps))
	for _, s := range steps {
		out = append(out, dashboardv2.Threshold{Color: s.Color, Value: s.Value})
	}
	return dashboardv2.ThresholdsConfig{Mode: dashboardv2.ThresholdsModeAbsolute, Steps: out}
}

// axisRanged pins a panel's min and max, applied to the built panel like
// Describe so any helper can take it.
type axisRanged struct {
	panel    cog.Builder[dashboardv2.PanelKind]
	min, max float64
}

func (a axisRanged) Build() (dashboardv2.PanelKind, error) {
	p, err := a.panel.Build()
	if err != nil {
		return dashboardv2.PanelKind{}, err
	}
	p.Spec.VizConfig.Spec.FieldConfig.Defaults.Min = Ptr(a.min)
	p.Spec.VizConfig.Spec.FieldConfig.Defaults.Max = Ptr(a.max)
	return p, nil
}

// AxisRange fixes a panel's value range. Use it on a ratio: unbounded, an
// all-zero percentunit series auto-scales to 0..100 and reads 0–10000 %.
func AxisRange(min, max float64, panel cog.Builder[dashboardv2.PanelKind]) cog.Builder[dashboardv2.PanelKind] {
	return axisRanged{panel: panel, min: min, max: max}
}
