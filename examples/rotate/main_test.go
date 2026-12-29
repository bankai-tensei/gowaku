package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bankai-tensei/gowaku/gowakutest"
)

// The card spins, and the turned button takes a press.
func TestSpinner(t *testing.T) {
	// The card never comes to rest, so each act lets it turn for a while.
	tt := gowakutest.New(t, spinner{}, gowakutest.Options{Width: 640, Height: 400, Scale: 2, Settle: 480 * time.Millisecond})
	tt.Settle()
	shot(tt, "rotate")
	tt.Tap("押せる範囲も回る")
	if _, ok := tt.Find("押した回数: 1"); !ok {
		t.Errorf("the press did not count:\n%s", tt.Dump())
	}
}

// shot draws the window to the folder that EXAMPLE_SHOTS names, if it names one.
func shot(tt *gowakutest.Tester, name string) {
	if dir := os.Getenv("EXAMPLE_SHOTS"); dir != "" {
		tt.SaveScreenshot(filepath.Join(dir, name+".png"))
	}
}
