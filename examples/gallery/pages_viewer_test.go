package main

import (
	"testing"

	"github.com/bankai-tensei/gowaku/gowakutest"
)

// TestPageViewer_FitsAndPressesThroughTheZoom renders the page, which shows
// the whole drawing at first, and presses a button on the drawing where the
// zoom shows it.
func TestPageViewer_FitsAndPressesThroughTheZoom(t *testing.T) {
	tt := gowakutest.New(t, pageViewer(), gowakutest.Options{Width: 860, Height: 620})
	tt.Settle()
	node := func(label string) *gowakutest.Node {
		n, ok := tt.Find(label)
		if !ok {
			t.Fatalf("no node %q:\n%s", label, tt.Dump())
		}
		return n
	}
	viewer := node("図面")
	if viewer.Value == "100%" {
		t.Errorf("the page opened at %s, want the whole drawing", viewer.Value)
	}
	// The label is in step with the viewer.
	node("倍率 " + viewer.Value)
	// The semantics tree follows the zoom, so the rectangle of the button is
	// where it shows.
	tt.TapAt(node("開く").Rect.Center())
	node("「開く」を押しました。")
}
