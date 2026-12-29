package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bankai-tensei/gowaku/gowakutest"
	"github.com/bankai-tensei/gowaku/semantics"
)

// The sparklines of the page sit in the cells of a real table, and move with
// their rows when the table sorts.
func TestPageVisualSparklineTable(t *testing.T) {
	// The skeletons of the page shimmer for as long as they show, so it never
	// comes to rest.
	tt := gowakutest.New(t, pageVisual(), gowakutest.Options{Width: 1000, Height: 2400, Settle: 100 * time.Millisecond})
	grid := func() *semantics.Node {
		n, ok := tt.FindRole(semantics.RoleGrid, "気温")
		if !ok {
			t.Fatal("no table of sparklines")
		}
		return n
	}
	// Each row holds the line of its own place: the first image of the row
	// is named after the place in its first cell.
	check := func() []string {
		var places []string
		for _, row := range grid().Children[1:] {
			place := row.Children[0].Label
			places = append(places, place)
			var img string
			row.Walk(func(n *semantics.Node) bool {
				if n.Role == semantics.RoleImage {
					img = n.Label
					return false
				}
				return true
			})
			if !strings.HasPrefix(img, place+"の気温") {
				t.Errorf("the row of %s shows %q", place, img)
			}
		}
		return places
	}
	before := check()
	if len(before) != 5 || before[0] != "東京" {
		t.Fatalf("places %q", before)
	}
	// A click on the header of 現在 sorts by the temperature now.
	head := grid().Children[0].Children[2]
	if head.Label != "現在" {
		t.Fatalf("header %q", head.Label)
	}
	tt.TapAt(head.Rect.Center())
	if after := check(); slices.Equal(after, before) {
		t.Errorf("the rows did not sort: %q", after)
	}
}
