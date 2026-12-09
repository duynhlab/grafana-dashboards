package panels

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/dashboardv2"
	"github.com/grafana/grafana-foundation-sdk/go/gauge"
	"github.com/grafana/grafana-foundation-sdk/go/stat"
)

// Stat and Gauge take their threshold steps explicitly: without them Grafana
// colours the value by its default (green, red at 80).
func Stat(title string, steps []Threshold, expr, legend string) cog.Builder[dashboardv2.PanelKind] {
	return dashboardv2.NewPanelBuilder().
		Title(title).
		Data(queryGroup(PromQuery(expr, legend))).
		Visualization(stat.NewVisualizationV2Builder().Thresholds(thresholds(steps)))
}

func Gauge(title string, steps []Threshold, expr, legend string) cog.Builder[dashboardv2.PanelKind] {
	return dashboardv2.NewPanelBuilder().
		Title(title).
		Data(queryGroup(PromQuery(expr, legend))).
		Visualization(gauge.NewVisualizationV2Builder().Unit("percentunit").Thresholds(thresholds(steps)))
}

func TimeSeries(title string, queries ...cog.Builder[dashboardv2.PanelQueryKind]) cog.Builder[dashboardv2.PanelKind] {
	return dashboardv2.NewPanelBuilder().
		Title(title).
		Data(queryGroup(queries...)).
		Visualization(seriesViz())
}

func TimeSeriesExpr(title, expr, legend string) cog.Builder[dashboardv2.PanelKind] {
	return TimeSeries(title, PromQuery(expr, legend))
}

func GridItem(name string, x, y, w, h int64) cog.Builder[dashboardv2.GridLayoutItemKind] {
	return dashboardv2.GridItem(name).X(x).Y(y).Width(w).Height(h)
}

func Row(title string, items ...cog.Builder[dashboardv2.GridLayoutItemKind]) cog.Builder[dashboardv2.RowsLayoutRowKind] {
	grid := dashboardv2.Grid()
	for _, item := range items {
		grid = grid.Item(item)
	}
	return dashboardv2.Row(title).GridLayout(grid)
}

// modified applies one change to a panel after any helper has built it. The
// helpers return a cog.Builder, so a cross-cutting setting such as the
// description is applied to the built panel rather than threaded through every
// helper's signature.
type modified struct {
	panel cog.Builder[dashboardv2.PanelKind]
	apply func(*dashboardv2.PanelKind)
}

func (m modified) Build() (dashboardv2.PanelKind, error) {
	p, err := m.panel.Build()
	if err != nil {
		return dashboardv2.PanelKind{}, err
	}
	m.apply(&p)
	return p, nil
}

// Describe attaches a description, the "i" tooltip beside the title, to a
// panel built by any helper. Use it when a panel can legitimately be empty, or
// when a column means something its name does not say. An empty description
// leaves the field unset, so the spec carries no "description": "".
func Describe(description string, panel cog.Builder[dashboardv2.PanelKind]) cog.Builder[dashboardv2.PanelKind] {
	return modified{panel: panel, apply: func(p *dashboardv2.PanelKind) {
		if description != "" {
			p.Spec.Description = &description
		}
	}}
}

// Subtitle puts a short line under the panel title. Keep it for a caveat a
// reader would otherwise miss, such as a dashboard variable that does not
// apply or a window that ignores the time picker; longer context belongs in
// Describe. An empty subtitle leaves the field unset.
func Subtitle(subtitle string, panel cog.Builder[dashboardv2.PanelKind]) cog.Builder[dashboardv2.PanelKind] {
	return modified{panel: panel, apply: func(p *dashboardv2.PanelKind) {
		if subtitle != "" {
			p.Spec.Subtitle = &subtitle
		}
	}}
}
