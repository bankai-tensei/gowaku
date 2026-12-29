package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bankai-tensei/gowaku/gowakutest"
	"github.com/bankai-tensei/gowaku/semantics"
)

func TestPage_OpensTheDialog(t *testing.T) {
	for _, dark := range []bool{false, true} {
		name := "glass"
		if dark {
			name += "-dark"
		}
		t.Run(name, func(t *testing.T) {
			// The list never comes to rest. The dialog takes 280 ms to come in.
			tt := gowakutest.New(t, page{}, gowakutest.Options{Width: 1280, Height: 720, Scale: 2, Dark: dark, Settle: 600 * time.Millisecond})
			tt.Tap("Glass dialog")
			shot(tt, name)
			if _, ok := tt.FindRole(semantics.RoleDialog, "Glass dialog"); !ok {
				t.Errorf("no dialog:\n%s", tt.Dump())
			}
		})
	}
}

// shot draws the window to the folder that EXAMPLE_SHOTS names, if it names one.
func shot(tt *gowakutest.Tester, name string) {
	if dir := os.Getenv("EXAMPLE_SHOTS"); dir != "" {
		tt.SaveScreenshot(filepath.Join(dir, name+".png"))
	}
}
