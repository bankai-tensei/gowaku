package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bankai-tensei/gowaku/gowakutest"
)

// The pictures move while they show, and stand still while they are hidden.
func TestPage_PlaysUntilHidden(t *testing.T) {
	// They never come to rest, so each act lets them play for a while.
	tt := gowakutest.New(t, page{clips: madeUp()}, gowakutest.Options{Width: 840, Height: 300, Scale: 2, Settle: 1100 * time.Millisecond})
	tt.Settle()
	shot(tt, "animated")
	before := tt.Screenshot()
	tt.Advance(300 * time.Millisecond)
	if bytes.Equal(before.Pix, tt.Screenshot().Pix) {
		t.Error("the pictures do not move")
	}
	tt.Tap("Show")
	before = tt.Screenshot()
	tt.Advance(300 * time.Millisecond)
	if !bytes.Equal(before.Pix, tt.Screenshot().Pix) {
		t.Error("the hidden pictures still change the window")
	}
}

// shot draws the window to the folder that EXAMPLE_SHOTS names, if it names one.
func shot(tt *gowakutest.Tester, name string) {
	if dir := os.Getenv("EXAMPLE_SHOTS"); dir != "" {
		tt.SaveScreenshot(filepath.Join(dir, name+".png"))
	}
}
