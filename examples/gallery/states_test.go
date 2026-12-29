package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/text/language"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/gowakutest"
	"github.com/bankai-tensei/gowaku/input"
	"github.com/bankai-tensei/gowaku/semantics"
	"github.com/bankai-tensei/gowaku/theme"
	"github.com/bankai-tensei/gowaku/widgets/basic"
)

// testerDriver is the window that bringTo drives.
type testerDriver struct{ tt *gowakutest.Tester }

func (d testerDriver) tree() *core.Tree { return d.tt.Tree() }

// settle draws frames until nothing moves any more.
func (d testerDriver) settle() { d.tt.Settle() }

// frames draws at least one frame and at most n, until nothing moves, for a
// page that keeps animating.
func (d testerDriver) frames(n int) {
	for i := range n {
		tree := d.tt.Tree()
		if i > 0 && !tree.Ticking() && !tree.NeedsFrame() {
			break
		}
		d.tt.Advance(gowakutest.FrameTime)
	}
}

// windowSize is the size of the window for state. The sidebar of
// eighteen pages needs 720 high; the panes of the desktop, dock, grid and
// editor pages need a wider window.
func windowSize(state string) (w, h float32) {
	if strings.HasPrefix(state, "desktop") || strings.HasPrefix(state, "dock") || strings.HasPrefix(state, "editors") || strings.HasPrefix(state, "lines") || state == "grid" {
		return 1180, 720
	}
	return 860, 720
}

// stateNames are the states that are not an extra page.
var stateNames = []string{
	"hover", "focus", "dialog", "fields", "parts", "display", "forms", "date", "submit",
	"desktop", "desktop-memo", "others", "navigation", "navigation-detail", "dock-flyout",
}

// bringTo drives the window to state with the events a user would cause. It
// finds the controls through the accessibility tree, by role and label, rather
// than counting presses of Tab, so that rows added to the sidebar or a page
// leave the states alone: a page opens from its sidebar row, which takes the
// keyboard and Enter, and a control takes the keyboard as from Tab, focus
// ring included.
func bringTo(d testerDriver, state string) error {
	tree := d.tree()
	key := func(k input.KeyCode, m input.Modifiers) { tree.DispatchKey(core.KeyEvent{Key: k, Modifiers: m}) }
	click := func(at geom.Offset) {
		for _, kind := range []core.PointerKind{core.PointerMove, core.PointerDown, core.PointerUp} {
			tree.DispatchPointer(core.PointerEvent{Kind: kind, Pos: at})
		}
	}
	// find returns the node of role and label, after a frame so that the
	// tree is up to date.
	find := func(role semantics.Role, label string) (*semantics.Node, error) {
		d.frames(1)
		root, _ := tree.SemanticsTree()
		if n := findNode(root, role, label); n != nil {
			return n, nil
		}
		return nil, fmt.Errorf("gallery: state %q: no %v %q on the page", state, role, label)
	}
	focus := func(role semantics.Role, label string) error {
		n, err := find(role, label)
		if err != nil {
			return err
		}
		if !tree.PerformSemanticsAction(n.ID, semantics.ActionFocus, core.SemanticsArg{}) {
			return fmt.Errorf("gallery: state %q: %v %q takes no focus", state, role, label)
		}
		return nil
	}
	tap := func(role semantics.Role, label string) error {
		n, err := find(role, label)
		if err != nil {
			return err
		}
		click(n.Rect.Center())
		return nil
	}
	open := func(page string) error {
		if err := focus(semantics.RoleListItem, page); err != nil {
			return err
		}
		key(input.KeyEnter, 0)
		d.settle()
		return nil
	}
	for _, p := range extraPages() {
		end := state == p.state+"-end"
		// dock-flyout is the dock page with its hidden panel slid out.
		flyout := p.state == "dock" && state == "dock-flyout"
		if p.state != state && !end && !flyout {
			continue
		}
		if err := focus(semantics.RoleListItem, p.label); err != nil {
			return err
		}
		key(input.KeyEnter, 0)
		// The skeletons of the visual page shimmer for as long as they
		// show, so the page never settles; two seconds bring the rest to
		// rest.
		d.frames(120)
		if flyout {
			if err := tap(semantics.RoleTab, "アウトライン"); err != nil {
				return err
			}
			d.frames(120)
		}
		if p.state == "editors" && !end {
			// The left editor scrolls down and sideways; the right one
			// follows it down.
			n, err := find(semantics.RoleTextField, "左（折り返しなし）")
			if err != nil {
				return err
			}
			at := n.Rect.Center()
			tree.DispatchPointer(core.PointerEvent{Kind: core.PointerMove, Pos: at})
			tree.DispatchPointer(core.PointerEvent{Kind: core.PointerScroll, Pos: at, Scroll: geom.Offset{Y: -4.5}})
			tree.DispatchPointer(core.PointerEvent{Kind: core.PointerScroll, Pos: at, Scroll: geom.Offset{X: 0.9}})
			d.frames(120)
		}
		if p.state == "lines" && !end {
			// The quick open matches a query, and a right click on a row of
			// the tree selects it and opens its menu.
			if err := focus(semantics.RoleTextField, "クイックオープン"); err != nil {
				return err
			}
			tree.DispatchText("mdrn")
			n, err := find(semantics.RoleTreeItem, "render.go")
			if err != nil {
				return err
			}
			at := geom.Offset{X: n.Rect.X + 60, Y: n.Rect.Y + n.Rect.H/2}
			tree.DispatchPointer(core.PointerEvent{Kind: core.PointerMove, Pos: at})
			tree.DispatchPointer(core.PointerEvent{Kind: core.PointerDown, Pos: at, Button: input.ButtonSecondary})
			d.frames(2)
			tree.DispatchPointer(core.PointerEvent{Kind: core.PointerUp, Pos: at, Button: input.ButtonSecondary})
		}
		if p.state == "obscure" {
			// The password shows its bullets.
			if err := focus(semantics.RoleTextField, "ユーザー名"); err != nil {
				return err
			}
			tree.DispatchText("taro")
			if err := focus(semantics.RoleTextField, "パスワード"); err != nil {
				return err
			}
			tree.DispatchText("hunter2")
		}
		if end {
			// The wheel at the right edge, clear of the widgets that
			// scroll themselves, takes the page to its end.
			at := geom.Offset{X: 840, Y: 700}
			tree.DispatchPointer(core.PointerEvent{Kind: core.PointerMove, Pos: at})
			for range 20 {
				tree.DispatchPointer(core.PointerEvent{Kind: core.PointerScroll, Pos: at, Scroll: geom.Offset{Y: -3}})
				d.frames(2)
			}
		}
		d.frames(120)
		return nil
	}
	var err error
	switch state {
	case "":
		return nil
	case "hover":
		var n *semantics.Node
		if n, err = find(semantics.RoleButton, "下書き"); err == nil {
			tree.DispatchPointer(core.PointerEvent{Kind: core.PointerMove, Pos: n.Rect.Center()})
		}
	case "focus":
		err = focus(semantics.RoleButton, "保存")
	case "fields":
		if err = focus(semantics.RoleTextField, "名前"); err == nil {
			key(input.KeyEnd, 0)
			tree.DispatchText("さん")
		}
	case "dialog":
		if err = focus(semantics.RoleButton, "保存"); err == nil {
			key(input.KeyEnter, 0)
		}
	case "parts":
		err = open("部品")
	case "display":
		err = open("表示")
	case "forms":
		err = open("フォーム")
	case "desktop":
		err = open("デスクトップ")
	case "others":
		err = open("そのほか")
	case "navigation":
		err = open("ナビゲーション")
	case "navigation-detail":
		if err = open("ナビゲーション"); err == nil {
			err = tap(semantics.RoleButton, "読みたい本")
		}
	case "desktop-memo":
		if err = open("デスクトップ"); err != nil {
			break
		}
		// Open the notes, then look for TODO in them.
		if err = tap(semantics.RoleTab, "会議のメモ.txt"); err != nil {
			break
		}
		d.settle()
		if err = tap(semantics.RoleTextField, "会議のメモ"); err != nil {
			break
		}
		key(input.KeyF, input.ModControl)
		tree.DispatchText("TODO")
	case "date":
		if err = open("フォーム"); err == nil {
			err = tap(semantics.RoleComboBox, "日付を選択")
		}
	case "submit":
		if err = open("フォーム"); err != nil {
			break
		}
		// Leave the nickname empty and the postal code short: each shows its
		// error once the keyboard moves on, here to the agreement, which
		// takes the tick.
		if err = tap(semantics.RoleTextField, "ニックネーム"); err != nil {
			break
		}
		if err = tap(semantics.RoleTextField, "郵便番号"); err != nil {
			break
		}
		tree.DispatchText("123")
		err = tap(semantics.RoleCheckbox, "規約に同意する")
	default:
		return fmt.Errorf("unknown state %q", state)
	}
	if err != nil {
		return err
	}
	d.settle()
	return nil
}

// findNode returns the first node below n, n included, of role and label, or
// nil.
func findNode(n *semantics.Node, role semantics.Role, label string) *semantics.Node {
	var found *semantics.Node
	n.Walk(func(m *semantics.Node) bool {
		if m.Role == role && m.Label == label {
			found = m
		}
		return found == nil
	})
	return found
}

// shot draws the window to the folder that EXAMPLE_SHOTS names, if it names one.
func shot(tt *gowakutest.Tester, name string) {
	if dir := os.Getenv("EXAMPLE_SHOTS"); dir != "" {
		tt.SaveScreenshot(filepath.Join(dir, name+".png"))
	}
}

// stateWant is what a state must end with: the page chosen in the
// sidebar, the control with the keyboard and its value, a node on show.
type stateWant struct {
	page              string
	focusRole         semantics.Role
	focusLabel, value string
	shows             semantics.Role
	showsLabel        string
	// ring means the focus ring shows, as after Tab; invalid are fields that
	// show their errors.
	ring    bool
	invalid []string
}

// TestStates drives the gallery to every state, and checks that it ends where
// its name says, so that rows added to the sidebar or to a page cannot send a
// state elsewhere unnoticed.
func TestStates(t *testing.T) {
	wants := map[string]stateWant{
		"hover":  {page: "一般"},
		"focus":  {page: "一般", focusRole: semantics.RoleButton, focusLabel: "保存", ring: true},
		"fields": {page: "一般", focusRole: semantics.RoleTextField, focusLabel: "名前", value: "山田 太郎さん", ring: true},
		// The dialog hides the page, sidebar and all, from assistive technology.
		"dialog": {page: "", shows: semantics.RoleDialog, showsLabel: "保存しますか"},

		"parts":             {page: "部品"},
		"display":           {page: "表示"},
		"forms":             {page: "フォーム"},
		"date":              {page: "フォーム", shows: semantics.RoleDialog, showsLabel: "日付を選択"},
		"submit":            {page: "フォーム", invalid: []string{"ニックネーム", "郵便番号"}},
		"desktop":           {page: "デスクトップ"},
		"desktop-memo":      {page: "デスクトップ", focusRole: semantics.RoleTextField, focusLabel: "検索", value: "TODO"},
		"others":            {page: "そのほか"},
		"navigation":        {page: "ナビゲーション"},
		"navigation-detail": {page: "ナビゲーション", shows: semantics.RoleButton, showsLabel: "メモ"},
		"dock-flyout":       {page: "ドック"},
	}
	for _, p := range extraPages() {
		wants[p.state] = stateWant{page: p.label}
		wants[p.state+"-end"] = stateWant{page: p.label}
	}
	obscure := wants["obscure"]
	obscure.focusRole, obscure.focusLabel, obscure.value = semantics.RoleTextField, "パスワード", "•••••••"
	obscure.ring = true
	wants["obscure"] = obscure
	lines := wants["lines"]
	lines.shows, lines.showsLabel = semantics.RoleMenuItem, "名前を変更"
	wants["lines"] = lines
	for _, name := range stateNames {
		if _, ok := wants[name]; !ok {
			t.Errorf("state %q has no expectation here", name)
		}
	}
	for name, want := range wants {
		t.Run(name, func(t *testing.T) {
			w, h := windowSize(name)
			tt := gowakutest.New(t, gallery{locale: language.Japanese}, gowakutest.Options{Width: w, Height: h, Scale: 2, Theme: theme.Default()})
			tt.Settle()
			if err := bringTo(testerDriver{tt}, name); err != nil {
				t.Fatal(err)
			}
			shot(tt, "gallery-"+name)
			root, focus := tt.Tree().SemanticsTree()
			if row := selectedRow(root); row != want.page {
				t.Errorf("the sidebar has %q chosen, want %q", row, want.page)
			}
			if want.focusLabel != "" {
				f := root.Find(focus)
				switch {
				case focus == 0 || f == nil:
					t.Errorf("nothing has the keyboard, want %v %q", want.focusRole, want.focusLabel)
				case f.Role != want.focusRole || f.Label != want.focusLabel:
					t.Errorf("%v %q has the keyboard, want %v %q", f.Role, f.Label, want.focusRole, want.focusLabel)
				case want.value != "" && f.Value != want.value:
					t.Errorf("%v %q holds %q, want %q", f.Role, f.Label, f.Value, want.value)
				}
			}
			if want.ring && !tt.Tree().FocusVisible() {
				t.Error("the focus ring is hidden")
			}
			for _, label := range want.invalid {
				if n := findNode(root, semantics.RoleTextField, label); n == nil || n.State&semantics.Invalid == 0 {
					t.Errorf("the field %q shows no error", label)
				}
			}
			if want.showsLabel != "" && findNode(root, want.shows, want.showsLabel) == nil {
				t.Errorf("no %v %q:\n%s", want.shows, want.showsLabel, tt.Dump())
			}
		})
	}
}

// selectedRow returns the label of the chosen row of the sidebar.
func selectedRow(root *semantics.Node) string {
	var row string
	root.Walk(func(n *semantics.Node) bool {
		if n.Role == semantics.RoleListItem && n.State&semantics.Selected != 0 {
			row = n.Label
		}
		return row == ""
	})
	return row
}

// The window of the gallery speaks Japanese, as its pages do, whatever the
// OS: the words of the library in the date picker are Japanese.
func TestGallery_SpeaksJapaneseOnAnEnglishOS(t *testing.T) {
	tt := gowakutest.New(t, englishOS{child: gallery{locale: language.Japanese}}, gowakutest.Options{Width: 860, Height: 720, Theme: theme.Default()})
	if err := bringTo(testerDriver{tt}, "date"); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"前の月", "次の月", "今日"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("no %q in the date picker:\n%s", label, tt.Dump())
		}
	}
	if strings.Contains(tt.Dump(), "Today") {
		t.Error("the date picker speaks English")
	}
}

// englishOS stands for the root that Run gives a window on an English OS.
type englishOS struct {
	core.StatelessBase
	child core.Widget
}

func (e englishOS) Build(ctx core.BuildContext) core.Widget {
	md := basic.MediaQueryOf(ctx)
	md.Locale = language.AmericanEnglish
	return basic.MediaQuery{Data: md, Child: basic.Localizations{Child: e.child}}
}

// The states in the dark are for the pictures only: what they show does not
// depend on the theme.
func TestStates_DrawDark(t *testing.T) {
	if os.Getenv("EXAMPLE_SHOTS") == "" {
		t.Skip("EXAMPLE_SHOTS names no folder to draw to")
	}
	names := slices.Clone(stateNames)
	for _, p := range extraPages() {
		names = append(names, p.state, p.state+"-end")
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			w, h := windowSize(name)
			tt := gowakutest.New(t, gallery{locale: language.Japanese}, gowakutest.Options{Width: w, Height: h, Scale: 2, Theme: theme.Default(), Dark: true})
			tt.Settle()
			if err := bringTo(testerDriver{tt}, name); err != nil {
				t.Fatal(err)
			}
			shot(tt, "gallery-"+name+"-dark")
		})
	}
}
