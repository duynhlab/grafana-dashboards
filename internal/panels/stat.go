package panels

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboardv2"
	"github.com/grafana/grafana-foundation-sdk/go/stat"
)

// StatValue renders a single-value stat panel with an explicit unit and optional
// threshold coloring. Values reduce to the last non-null sample and color the
// displayed value, matching the source dashboards.
func StatValue(title, unit string, steps []Threshold, expr, legend string) cog.Builder[dashboardv2.PanelKind] {
	return StatValues(title, unit, steps, PromQuery(expr, legend))
}

// StatValues is StatValue with several targets side by side, for a figure that
// needs context — an average next to the quantiles that place it. Each target
// needs a distinct ref id (see Query).
func StatValues(title, unit string, steps []Threshold, queries ...cog.Builder[dashboardv2.PanelQueryKind]) cog.Builder[dashboardv2.PanelKind] {
	viz := stat.NewVisualizationV2Builder().
		ColorMode(common.BigValueColorModeValue).
		ReduceOptions(common.NewReduceDataOptionsBuilder().Calcs([]string{"lastNotNull"}))
	if unit != "" {
		viz = viz.Unit(unit)
	}
	if len(steps) > 0 {
		viz = viz.Thresholds(thresholds(steps))
	}
	return dashboardv2.NewPanelBuilder().
		Title(title).
		Data(queryGroup(queries...)).
		Visualization(viz)
}

// StatTile is one figure in a StatGroup: what used to be a stat panel of its
// own. Title names the value (a displayName override, so it also covers a
// ClickHouse column); leave it empty to keep the series' own name, e.g. a
// version label. Unit and Steps apply to this figure only.
type StatTile struct {
	Title string
	Unit  string
	Steps []Threshold
	Query cog.Builder[dashboardv2.PanelQueryKind]
}

// StatGroup folds a row of related stat tiles into one stat panel, one value
// per tile, so the row holds one wide panel instead of four to twelve narrow
// ones. Tiles get ref ids A, B, C... in order, and each tile's title, unit and
// thresholds are overrides on its own ref id, so no figure loses its scale or
// its colouring. The values reduce to the last non-null sample, as StatValue.
func StatGroup(title string, tiles ...StatTile) cog.Builder[dashboardv2.PanelKind] {
	viz := stat.NewVisualizationV2Builder().
		ColorMode(common.BigValueColorModeValue).
		TextMode(common.BigValueTextModeValueAndName).
		Orientation(common.VizOrientationVertical).
		ReduceOptions(common.NewReduceDataOptionsBuilder().Calcs([]string{"lastNotNull"}))
	data := dashboardv2.NewQueryGroupBuilder()
	for i, tile := range tiles {
		refID := string(rune('A' + i))
		data = data.Target(withRefID{target: tile.Query, refID: refID})
		var props []dashboardv2.DynamicConfigValue
		if tile.Title != "" {
			props = append(props, dashboardv2.DynamicConfigValue{Id: "displayName", Value: tile.Title})
		}
		if tile.Unit != "" {
			props = append(props, dashboardv2.DynamicConfigValue{Id: "unit", Value: tile.Unit})
		}
		if len(tile.Steps) > 0 {
			props = append(props, dashboardv2.DynamicConfigValue{Id: "thresholds", Value: thresholdsConfig(tile.Steps)})
		}
		if len(props) > 0 {
			viz = viz.OverrideByQuery(refID, props)
		}
	}
	return dashboardv2.NewPanelBuilder().
		Title(title).
		Data(data).
		Visualization(viz)
}

// withRefID pins a target's ref id, which StatGroup's overrides match on.
type withRefID struct {
	target cog.Builder[dashboardv2.PanelQueryKind]
	refID  string
}

func (w withRefID) Build() (dashboardv2.PanelQueryKind, error) {
	q, err := w.target.Build()
	if err != nil {
		return q, err
	}
	q.Spec.RefId = w.refID
	return q, nil
}
