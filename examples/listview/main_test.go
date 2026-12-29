package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/gowakutest"
	"github.com/bankai-tensei/gowaku/paint"
)

func TestPage_Scrolls(t *testing.T) {
	icon, err := paint.ParseSVGPath(star)
	if err != nil {
		t.Fatal(err)
	}
	tt := gowakutest.New(t, page{icon: icon}, gowakutest.Options{Width: 480, Height: 360, Scale: 2})
	tt.Settle()
	shot(tt, "listview")
	const first = "1 行目の項目 Item number 1"
	if _, ok := tt.Find(first); !ok {
		t.Fatalf("the first row is missing:\n%s", tt.Dump())
	}
	tt.ScrollAt(geom.Offset{X: 200, Y: 200}, 0, -30, 0)
	if _, ok := tt.Find(first); ok {
		t.Error("the list did not scroll")
	}
}

// The last of 100,000 rows shows whole, though no one measured the rows above.
func TestMeasuredPage_JumpsToTheEnd(t *testing.T) {
	tt := gowakutest.New(t, measuredPage{}, gowakutest.Options{Width: 480, Height: 360, Scale: 2})
	tt.Tap("末尾")
	shot(tt, "listview-measured")
	if _, ok := tt.Find(note(measuredRows - 1)); !ok {
		t.Errorf("the last row is missing:\n%s", tt.Dump())
	}
}

// shot draws the window to the folder that EXAMPLE_SHOTS names, if it names one.
func shot(tt *gowakutest.Tester, name string) {
	if dir := os.Getenv("EXAMPLE_SHOTS"); dir != "" {
		tt.SaveScreenshot(filepath.Join(dir, name+".png"))
	}
}
