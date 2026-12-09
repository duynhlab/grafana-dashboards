package dashboards_test

import (
	"strings"
	"testing"

	"github.com/duynhlab/grafana-dashboards/internal/registry"
)

// TestContinuousColorsHaveAFixedScale: a continuous color scheme maps the
// field's min..max onto the gradient. Without both bounds Grafana uses the
// data's own range, so the highest series turns red whether it is at 20% or
// at 99%. Every panel that colors by a continuous scheme pins both.
func TestContinuousColorsHaveAFixedScale(t *testing.T) {
	seen := 0
	for _, def := range registry.Dashboards {
		dash, err := def.Build().Build()
		if err != nil {
			t.Fatalf("%s: build: %v", def.UID, err)
		}
		for name, element := range dash.Elements {
			if element.PanelKind == nil {
				continue
			}
			d := element.PanelKind.Spec.VizConfig.Spec.FieldConfig.Defaults
			if d.Color == nil || !strings.HasPrefix(string(d.Color.Mode), "continuous-") {
				continue
			}
			seen++
			if d.Min == nil || d.Max == nil {
				t.Errorf("%s/%s: %s without a fixed min and max", def.UID, name, d.Color.Mode)
			}
		}
	}
	if seen == 0 {
		t.Fatal("no panel uses a continuous color scheme; the saturation panels lost panels.Saturation")
	}
}
