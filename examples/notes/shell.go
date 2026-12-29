package main

import (
	"time"

	"github.com/bankai-tensei/gowaku/widgets/nav"

	"github.com/bankai-tensei/gowaku"
	"github.com/bankai-tensei/gowaku/core"
)

// Size of a new window.
const (
	windowWidth  = 1100
	windowHeight = 720
)

// gowakuShell is the shell of Run.
type gowakuShell struct{}

func (gowakuShell) post(fn func()) { gowaku.Post(fn) }

func (gowakuShell) async(work func() func()) {
	go func() {
		done := work()
		gowaku.Post(done)
	}()
}

func (gowakuShell) after(d time.Duration, fn func()) {
	time.AfterFunc(d, func() { gowaku.Post(fn) })
}

func (gowakuShell) openWindow(title string, root core.Widget, onClose func()) error {
	_, err := gowaku.OpenWindow(gowaku.WindowOptions{Title: title, Width: windowWidth, Height: windowHeight, OnClose: onClose}, root)
	return err
}

func (gowakuShell) tearOff(e nav.TabTearOff, title string, root core.Widget, onClose func()) error {
	_, err := gowaku.TearOffWindow(e, gowaku.WindowOptions{Title: title, Width: windowWidth, Height: windowHeight, OnClose: onClose}, root)
	return err
}

func (gowakuShell) fileDialog(ctx core.BuildContext, d gowaku.FileDialog, done func([]string, error)) {
	gowaku.ShowFileDialog(ctx, d, done)
}

func (gowakuShell) window(ctx core.BuildContext) windowHandle { return gowaku.WindowOf(ctx) }

func (gowakuShell) quit() { gowaku.Quit() }
