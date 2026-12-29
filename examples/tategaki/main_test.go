package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bankai-tensei/gowaku/gowakutest"
	"github.com/bankai-tensei/gowaku/semantics"
)

// The vertical field takes text at its caret.
func TestPage_TakesVerticalInput(t *testing.T) {
	tt := gowakutest.New(t, page{}, gowakutest.Options{Width: windowWidth, Height: windowHeight, Scale: 2})
	tt.Settle()
	shot(tt, "tategaki")
	field, ok := tt.FindRole(semantics.RoleTextField, "")
	if !ok {
		t.Fatalf("no field:\n%s", tt.Dump())
	}
	before := field.Value
	tt.TapAt(field.Rect.Center())
	tt.Type("字")
	if field, _ = tt.FindRole(semantics.RoleTextField, ""); len(field.Value) != len(before)+len("字") {
		t.Errorf("the field holds %q after typing into %q", field.Value, before)
	}
}

// shot draws the window to the folder that EXAMPLE_SHOTS names, if it names one.
func shot(tt *gowakutest.Tester, name string) {
	if dir := os.Getenv("EXAMPLE_SHOTS"); dir != "" {
		tt.SaveScreenshot(filepath.Join(dir, name+".png"))
	}
}
