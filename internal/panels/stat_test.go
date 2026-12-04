package panels

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestStatGroupOverridesEachTileByRefID(t *testing.T) {
	p, err := StatGroup("Health",
		StatTile{Title: "Up", Steps: []Threshold{Thr("red", nil), Thr("green", Ptr(1))}, Query: PromQuery("up", "")},
		StatTile{Title: "Rate", Unit: "reqps", Query: Query("Z", "rate(x[5m])", "")},
		StatTile{Query: PromQuery("build_info", "{{version}}")},
	).Build()
	if err != nil {
		t.Fatal(err)
	}
	var refs []string
	for _, q := range p.Spec.Data.Spec.Queries {
		refs = append(refs, q.Spec.RefId)
	}
	if strings.Join(refs, ",") != "A,B,C" {
		t.Fatalf("refIds = %v, want A,B,C", refs)
	}
	body, err := json.Marshal(p.Spec.VizConfig)
	if err != nil {
		t.Fatal(err)
	}
	s := string(body)
	for _, want := range []string{
		`"id":"byFrameRefID","options":"A"`,
		`"id":"displayName","value":"Up"`,
		`"id":"thresholds"`,
		`"id":"byFrameRefID","options":"B"`,
		`"id":"unit","value":"reqps"`,
		`"textMode":"value_and_name"`,
		// The tiles sit side by side; an unset orientation stacks them and a
		// short panel shows only the first (seen on Kind, 2026-12-04).
		`"orientation":"vertical"`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("viz config missing %s: %s", want, s)
		}
	}
	if strings.Contains(s, `"options":"C"`) {
		t.Errorf("a tile with no title, unit or steps must not get an override: %s", s)
	}
}

func TestWithRefIDPropagatesBuildErrors(t *testing.T) {
	if _, err := (withRefID{target: failingTarget{}, refID: "A"}).Build(); err == nil {
		t.Fatal("want the target's build error, got nil")
	}
}
