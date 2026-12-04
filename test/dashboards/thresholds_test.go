package dashboards_test

import (
	"encoding/json"
	"sort"
	"testing"

	"github.com/duynhlab/grafana-dashboards/internal/registry"
)

// colouredByThresholds lists the visualizations whose value colour comes from
// thresholds. Without explicit steps Grafana applies its default, green with
// red at 80, which paints a healthy count of 118 pods red and never moves on a
// 0–1 percentunit gauge.
var colouredByThresholds = map[string]bool{"stat": true, "gauge": true}

// TestStatAndGaugeValuesHaveThresholds fails when any stat or gauge value, per
// query ref id for a multi-query stat, would fall back to Grafana's default
// thresholds. A value with nothing to judge takes a single neutral step
// (panels.Neutral).
func TestStatAndGaugeValuesHaveThresholds(t *testing.T) {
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
			var doc thresholdDoc
			if err := json.Unmarshal(body, &doc); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			names := make([]string, 0, len(doc.Elements))
			for name := range doc.Elements {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				spec := doc.Elements[name].Spec
				if !colouredByThresholds[spec.VizConfig.Group] {
					continue
				}
				fc := spec.VizConfig.Spec.FieldConfig
				if fc.Defaults.Thresholds != nil && len(fc.Defaults.Thresholds.Steps) > 0 {
					continue
				}
				byRef := map[string]bool{}
				for _, o := range fc.Overrides {
					if o.Matcher.ID != "byFrameRefID" {
						continue
					}
					var ref string
					if err := json.Unmarshal(o.Matcher.Options, &ref); err != nil {
						continue
					}
					for _, p := range o.Properties {
						if p.ID == "thresholds" {
							byRef[ref] = true
						}
					}
				}
				for _, q := range spec.Data.Spec.Queries {
					if !byRef[q.Spec.RefID] {
						t.Errorf("%s (%q) ref %s: %s value has no thresholds, Grafana's default (red at 80) applies",
							name, spec.Title, q.Spec.RefID, spec.VizConfig.Group)
					}
				}
			}
		})
	}
}

type thresholdDoc struct {
	Elements map[string]struct {
		Spec struct {
			Title string `json:"title"`
			Data  struct {
				Spec struct {
					Queries []struct {
						Spec struct {
							RefID string `json:"refId"`
						} `json:"spec"`
					} `json:"queries"`
				} `json:"spec"`
			} `json:"data"`
			VizConfig struct {
				Group string `json:"group"`
				Spec  struct {
					FieldConfig struct {
						Defaults struct {
							Thresholds *struct {
								Steps []json.RawMessage `json:"steps"`
							} `json:"thresholds"`
						} `json:"defaults"`
						Overrides []struct {
							Matcher struct {
								ID      string          `json:"id"`
								Options json.RawMessage `json:"options"`
							} `json:"matcher"`
							Properties []struct {
								ID string `json:"id"`
							} `json:"properties"`
						} `json:"overrides"`
					} `json:"fieldConfig"`
				} `json:"spec"`
			} `json:"vizConfig"`
		} `json:"spec"`
	} `json:"elements"`
}
