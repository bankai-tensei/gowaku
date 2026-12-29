package main

import (
	"testing"

	"github.com/bankai-tensei/gowaku/gowakutest"
	"github.com/bankai-tensei/gowaku/input"
	"github.com/bankai-tensei/gowaku/semantics"
)

// The page of the bars builds, closes a bar, and opens its palette.
func TestPageBars(t *testing.T) {
	tt := gowakutest.New(t, pageBars(), gowakutest.Options{Width: 860, Height: 620})
	if got := len(tt.FindAllRole(semantics.RoleButton, "Close")); got != 4 {
		t.Errorf("%d close buttons, want one per bar", got)
	}
	if len(tt.FindAllRole(semantics.RoleGroup, "Status bar")) != 1 {
		t.Error("no status bar")
	}
	tt.Key(input.KeyP, input.ModControl|input.ModShift)
	commands := tt.FindAllFunc(func(n *gowakutest.Node) bool { return n.Role == semantics.RoleListItem })
	if len(commands) != 7 {
		t.Errorf("the palette lists %d commands, want 7", len(commands))
	}
	tt.Type("閉じる")
	tt.Key(input.KeyEnter, 0)
	if got := len(tt.FindAllRole(semantics.RoleButton, "Close")); got != 0 {
		t.Errorf("すべての通知を閉じる left %d bars", got)
	}
}
