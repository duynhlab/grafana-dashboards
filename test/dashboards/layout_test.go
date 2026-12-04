package dashboards_test

import (
	"encoding/json"
	"sort"
	"testing"

	"github.com/duynhlab/grafana-dashboards/internal/registry"
)

// shortAllowed lists the visualizations that may sit lower than minHeight: a
// stat or gauge reads at a glance and a text panel is a caption. Graphs and
// tables need the height to be legible.
var shortAllowed = map[string]bool{"stat": true, "gauge": true, "text": true}

const minHeight = 8

// TestDashboardLayoutRule enforces the owner's layout rule (AGENTS.md,
// Invariants → Layout) on every registered dashboard: each grid row holds one
// full-width panel (w 24) or two half-width panels (w 12) — never three or
// more, stat tiles included — and every graph or table is at least
// minHeight tall. Every timeseries also shows its legend.
func TestDashboardLayoutRule(t *testing.T) {
	for _, definition := range registry.Dashboards {
		t.Run(definition.UID, func(t *testing.T) {
			dash, err := definition.Build().Build()
			if err != nil {
				t.Fatalf("build: %v", err)
			}
			body, err := json.Marshal(dash)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var doc layoutDoc
			if err := json.Unmarshal(body, &doc); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if doc.Layout.Kind != "RowsLayout" {
				t.Fatalf("layout kind = %s, want RowsLayout", doc.Layout.Kind)
			}
			for _, row := range doc.Layout.Spec.Rows {
				title := row.Spec.Title
				if kind := row.Spec.Layout.Kind; kind != "GridLayout" {
					t.Errorf("%s: row layout kind = %s, want GridLayout", title, kind)
					continue
				}
				byY := map[int64][]gridItem{}
				for _, it := range row.Spec.Layout.Spec.Items {
					s := it.Spec
					if s.Width != 12 && s.Width != 24 {
						t.Errorf("%s/%s: width %d, want 12 or 24", title, s.Element.Name, s.Width)
					}
					viz := doc.Elements[s.Element.Name].Spec.VizConfig
					kind := viz.Group
					if kind == "" {
						kind = viz.Kind
					}
					// Owner decision 2026-12-04: every graph shows its legend,
					// so a line can be named without hovering it.
					if kind == "timeseries" && !viz.Spec.Options.Legend.ShowLegend {
						t.Errorf("%s/%s: timeseries hides its legend", title, s.Element.Name)
					}
					if !shortAllowed[kind] && s.Height < minHeight {
						t.Errorf("%s/%s: %s height %d, want >= %d", title, s.Element.Name, kind, s.Height, minHeight)
					}
					byY[s.Y] = append(byY[s.Y], s)
				}
				ys := make([]int64, 0, len(byY))
				for y := range byY {
					ys = append(ys, y)
				}
				sort.Slice(ys, func(i, j int) bool { return ys[i] < ys[j] })
				for _, y := range ys {
					items := byY[y]
					sort.Slice(items, func(i, j int) bool { return items[i].X < items[j].X })
					total := int64(0)
					var names []string
					for _, s := range items {
						total += s.Width
						names = append(names, s.Element.Name)
					}
					if len(items) > 2 || total != 24 {
						t.Errorf("%s: grid row y=%d holds %v (total width %d); want one w=24 or two w=12", title, y, names, total)
					}
				}
			}
		})
	}
}

type gridItem struct {
	X       int64 `json:"x"`
	Y       int64 `json:"y"`
	Width   int64 `json:"width"`
	Height  int64 `json:"height"`
	Element struct {
		Name string `json:"name"`
	} `json:"element"`
}

type layoutDoc struct {
	Elements map[string]struct {
		Spec struct {
			VizConfig struct {
				Kind  string `json:"kind"`
				Group string `json:"group"`
				Spec  struct {
					Options struct {
						Legend struct {
							ShowLegend bool `json:"showLegend"`
						} `json:"legend"`
					} `json:"options"`
				} `json:"spec"`
			} `json:"vizConfig"`
		} `json:"spec"`
	} `json:"elements"`
	Layout struct {
		Kind string `json:"kind"`
		Spec struct {
			Rows []struct {
				Spec struct {
					Title  string `json:"title"`
					Layout struct {
						Kind string `json:"kind"`
						Spec struct {
							Items []struct {
								Spec gridItem `json:"spec"`
							} `json:"items"`
						} `json:"spec"`
					} `json:"layout"`
				} `json:"spec"`
			} `json:"rows"`
		} `json:"spec"`
	} `json:"layout"`
}
