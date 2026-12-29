package main

import (
	"testing"

	"github.com/bankai-tensei/gowaku/gowakutest"
	"github.com/bankai-tensei/gowaku/semantics"
)

// The page of the number, range and token inputs builds and shows each of
// them, without a GPU.
func TestPageInputs_Builds(t *testing.T) {
	tt := gowakutest.New(t, pageInputs(), gowakutest.Options{Width: 1000, Height: 900})
	count := map[semantics.Role]int{}
	tt.Semantics().Walk(func(n *semantics.Node) bool {
		count[n.Role]++
		return true
	})
	if count[semantics.RoleStepper] != 4 || count[semantics.RoleSlider] != 6 || count[semantics.RoleList] != 3 {
		t.Errorf("got %v", count)
	}
}
