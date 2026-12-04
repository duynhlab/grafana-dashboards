package panels

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/dashboardv2"
)

func RowsLayout(rows ...cog.Builder[dashboardv2.RowsLayoutRowKind]) cog.Builder[dashboardv2.RowsLayoutKind] {
	b := dashboardv2.Rows()
	for _, row := range rows {
		b = b.Row(row)
	}
	return b
}

// CollapsedRow is Row with the section folded on load. Boards that carry one
// section per service domain use it so the page opens on the sections that
// matter and the rest stay one click away.
func CollapsedRow(title string, items ...cog.Builder[dashboardv2.GridLayoutItemKind]) cog.Builder[dashboardv2.RowsLayoutRowKind] {
	grid := dashboardv2.Grid()
	for _, item := range items {
		grid = grid.Item(item)
	}
	return dashboardv2.Row(title).GridLayout(grid).Collapse(true)
}

// GridLine is one grid row under the layout rule: one full-width panel or two
// half-width panels. Build them with Full and Half and place them with Stack.
type GridLine struct {
	height int64
	names  []string
}

// Full is a grid row holding one panel at w 24.
func Full(height int64, name string) GridLine {
	return GridLine{height: height, names: []string{name}}
}

// Half is a grid row holding two panels at w 12, left then right.
func Half(height int64, left, right string) GridLine {
	return GridLine{height: height, names: []string{left, right}}
}

// Stack places grid lines top to bottom from y 0, so a section's layout
// states only order and height and cannot hold three panels side by side.
func Stack(lines ...GridLine) []cog.Builder[dashboardv2.GridLayoutItemKind] {
	var items []cog.Builder[dashboardv2.GridLayoutItemKind]
	var y int64
	for _, line := range lines {
		width := int64(24 / len(line.names))
		for i, name := range line.names {
			items = append(items, GridItem(name, int64(i)*width, y, width, line.height))
		}
		y += line.height
	}
	return items
}
