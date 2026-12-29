package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bankai-tensei/gowaku/examples/shader/shaders"
	"github.com/bankai-tensei/gowaku/gowakutest"
)

// The shaders draw on the CPU, with their Go fallbacks, and move with time.
func TestScene_Draws(t *testing.T) {
	at := func(now time.Duration) *gowakutest.Tester {
		tt := gowakutest.New(t, shaders.Scene(now, false, shaders.Picture()), gowakutest.Options{
			Width: shaders.SceneWidth, Height: shaders.SceneHeight,
		})
		tt.Settle()
		return tt
	}
	first := at(1250 * time.Millisecond)
	shot(first, "shader")
	if bytes.Equal(first.Screenshot().Pix, at(2*time.Second).Screenshot().Pix) {
		t.Error("the picture does not change with time")
	}
}

// shot draws the window to the folder that EXAMPLE_SHOTS names, if it names one.
func shot(tt *gowakutest.Tester, name string) {
	if dir := os.Getenv("EXAMPLE_SHOTS"); dir != "" {
		tt.SaveScreenshot(filepath.Join(dir, name+".png"))
	}
}
