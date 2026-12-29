package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bankai-tensei/gowaku/gowakutest"
	"github.com/bankai-tensei/gowaku/input"
	"github.com/bankai-tensei/gowaku/semantics"
)

// The menus open from the keyboard, in both themes.
func TestEditor_MenusFromTheKeyboard(t *testing.T) {
	type press struct {
		key  input.KeyCode
		mods input.Modifiers
	}
	for _, tc := range []struct {
		name    string
		presses []press
		shows   string
	}{
		{"menus", []press{{input.KeyF, input.ModAlt}, {input.KeyDown, 0}, {input.KeyDown, 0}, {input.KeyRight, 0}, {input.KeyDown, 0}}, "買い物.txt"},
		// Tab goes to the field, and the menu key opens its menu.
		{"menus-context", []press{{input.KeyTab, 0}, {input.KeyContextMenu, 0}, {input.KeyDown, 0}}, "すべて選択(A)"},
	} {
		for _, dark := range []bool{false, true} {
			name := tc.name
			if dark {
				name += "-dark"
			}
			t.Run(name, func(t *testing.T) {
				// A Tester has no frame of gowaku, so the menu bar goes at the
				// top of the window, as under the title bar of the OS.
				tt := gowakutest.New(t, editor{native: true}, gowakutest.Options{Width: 720, Height: 460, Scale: 2, Dark: dark})
				tt.Settle()
				for _, p := range tc.presses {
					tt.Key(p.key, p.mods)
				}
				shot(tt, name)
				if _, ok := tt.FindRole(semantics.RoleMenuItem, tc.shows); !ok {
					t.Errorf("no menu item %q:\n%s", tc.shows, tt.Dump())
				}
			})
		}
	}
}

// shot draws the window to the folder that EXAMPLE_SHOTS names, if it names one.
func shot(tt *gowakutest.Tester, name string) {
	if dir := os.Getenv("EXAMPLE_SHOTS"); dir != "" {
		tt.SaveScreenshot(filepath.Join(dir, name+".png"))
	}
}
