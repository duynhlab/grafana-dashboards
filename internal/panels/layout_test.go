package panels

import "testing"

func TestStackPlacesFullAndHalfLinesTopToBottom(t *testing.T) {
	items := Stack(Full(4, "tiles"), Half(8, "left", "right"), Full(9, "table"))
	want := []struct {
		name       string
		x, y, w, h int64
	}{
		{"tiles", 0, 0, 24, 4},
		{"left", 0, 4, 12, 8},
		{"right", 12, 4, 12, 8},
		{"table", 0, 12, 24, 9},
	}
	if len(items) != len(want) {
		t.Fatalf("got %d items, want %d", len(items), len(want))
	}
	for i, w := range want {
		it, err := items[i].Build()
		if err != nil {
			t.Fatal(err)
		}
		s := it.Spec
		if s.Element.Name != w.name || s.X != w.x || s.Y != w.y || s.Width != w.w || s.Height != w.h {
			t.Errorf("item %d = %s (%d,%d %dx%d), want %+v", i, s.Element.Name, s.X, s.Y, s.Width, s.Height, w)
		}
	}
}
