package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSortableRoundTrip(t *testing.T) {
	view := ui.NewTester(itinerary, 600, 620)
	row := func(label string, position int, at float64) ui.Point {
		t.Helper()
		for _, n := range view.Access().Nodes {
			if n.Label == label && n.PosInSet == position && n.SetSize == len(route) {
				b := n.Bounds
				return ui.Point{X: float32(b.X + b.W/2), Y: float32(b.Y + b.H*at)}
			}
		}
		t.Fatalf("missing %q at position %d", label, position)
		return ui.Point{}
	}
	view.Drag(row("Flower market", 2, .5), row("Paper mill", 4, .8))
	view.Drag(row("Flower market", 4, .5), row("Glasshouse", 2, .2))
	for i, stop := range route[:4] {
		row(stop.name, i+1, .5)
	}
}
