// Command glass shows a glass dialog, Dialog{Glass: true}, over a colorful list
// that keeps scrolling behind it. See docs/ADR/0044-drawing-extensions.md.
//
//	glass                         opens the window; the button opens the dialog
//	glass -dark                   the same in the dark theme
//	glass -glass=false            opens the opaque dialog, to compare
package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/control"
	"github.com/bankai-tensei/gowaku/widgets/overlay"

	"github.com/bankai-tensei/gowaku"
	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/layout"
	"github.com/bankai-tensei/gowaku/paint"
	"github.com/bankai-tensei/gowaku/text"
)

const (
	rowHeight = 64
	rowCount  = 24
	// speed is how fast the list scrolls, in logical pixels per second.
	speed = 90
)

// palette holds the colors of the rows, two per row for a gradient.
var palette = [][2]uint32{
	{0xff6b6b, 0xffa94d}, {0xffd43b, 0x69db7c}, {0x38d9a9, 0x4dabf7}, {0x748ffc, 0xda77f2},
	{0xf783ac, 0xff8787}, {0x63e6be, 0x74c0fc}, {0xffc078, 0xffe066}, {0x9775fa, 0x5c7cfa},
}

func row(i int) core.Widget {
	c := palette[i%len(palette)]
	return basic.RepaintBoundary{Child: basic.Padding{Insets: geom.Symmetric(16, 6), Child: basic.Container{
		Height: rowHeight - 12, Radius: 14, Padding: geom.Symmetric(16, 0),
		Gradient: &paint.Gradient{
			End:        geom.Offset{X: 1200, Y: 40},
			StartColor: geom.Hex(c[0]), EndColor: geom.Hex(c[1]),
		},
		Child: basic.Row{Cross: layout.CrossCenter, Spacing: 12, Children: []core.Widget{
			basic.Container{Width: 28, Height: 28, Radius: 14, Color: geom.Hex(0xffffff).WithAlpha(0.8)},
			basic.Expanded{Child: basic.Text{
				Content: fmt.Sprintf("%d 行目 Row number %d of a list that keeps moving", i%rowCount+1, i%rowCount+1),
				Style:   text.Style{Size: 15, Color: geom.Hex(0x14161a)},
			}},
		}},
	}}}
}

// drift is the list behind the dialog. It scrolls by itself, without a pointer,
// so that every frame has a new backdrop to blur.
type drift struct {
	core.StatefulBase
}

type driftState struct {
	core.StateBase
	ticker *core.Ticker
	now    time.Duration
	rows   []core.Widget
}

func (drift) CreateState() core.State { return &driftState{} }

func (s *driftState) InitState() {
	// Two rounds of rows, so that the first comes back where it started.
	for i := range 2 * rowCount {
		s.rows = append(s.rows, row(i))
	}
	s.ticker = s.NewTicker(func(now time.Duration) {
		s.SetState(func() { s.now = now })
	})
	s.ticker.Start()
}

func (s *driftState) Dispose() { s.ticker.Stop() }

func (s *driftState) Build(core.BuildContext) core.Widget {
	cycle := float32(rowCount * rowHeight)
	y := float32(s.now.Seconds()) * speed
	y -= geom.Floor32(y/cycle) * cycle
	return conveyor{y: y, child: basic.Column{Size: layout.MainMin, Children: s.rows}}
}

// conveyor shows its child at its natural height, moved up by y, as a list that
// scrolls by itself.
type conveyor struct {
	y     float32
	child core.Widget
}

func (conveyor) Key() core.Key { return nil }

func (c conveyor) CreateRenderObject() core.RenderObject { return &renderConveyor{y: c.y} }

func (c conveyor) UpdateRenderObject(ro core.RenderObject) {
	if r := ro.(*renderConveyor); r.y != c.y {
		r.y = c.y
		r.MarkNeedsPaint()
	}
}

func (c conveyor) ChildWidget() core.Widget { return c.child }

type renderConveyor struct {
	layout.RenderProxy
	y float32
}

func (r *renderConveyor) Layout(c geom.Constraints) geom.Size {
	if r.ChildCount() > 0 {
		core.LayoutChild(r.ChildAt(0), geom.Constraints{MinW: c.MaxW, MaxW: c.MaxW, MaxH: geom.Inf})
	}
	return c.Biggest()
}

func (r *renderConveyor) Paint(cv *paint.Canvas, off geom.Offset) {
	sz := r.Size()
	cv.Save()
	cv.ClipRect(geom.Rect{X: off.X, Y: off.Y, W: sz.W, H: sz.H})
	r.RenderProxy.Paint(cv, off.Add(geom.Offset{Y: -r.y}))
	cv.Restore()
}

// page is the list with a bar on top that opens the dialog.
type page struct {
	core.StatelessBase
	// opaque opens the dialog without glass, to compare.
	opaque bool
}

func (p page) Build(ctx core.BuildContext) core.Widget {
	return basic.Stack{Fit: layout.StackExpand, Children: []core.Widget{
		drift{},
		basic.Positioned{Right: 24, Bottom: 24, AnchorRight: true, AnchorBottom: true, Child: control.Button{
			Label: "Glass dialog", Style: control.ButtonPrimary, OnPress: func() { showDialog(ctx, !p.opaque) },
		}},
	}}
}

func showDialog(ctx core.BuildContext, glass bool) {
	overlay.ShowDialog(ctx, func(dismiss func()) core.Widget {
		return overlay.Dialog{
			Title: "Glass dialog",
			Message: "The list keeps scrolling behind this card. It shows through, blurred, " +
				"while the text stays easy to read. 背景はぼかして透かし、文字は読みやすいままにする。",
			Actions: []core.Widget{
				control.Button{Label: "Cancel", OnPress: dismiss},
				control.Button{Label: "OK", Style: control.ButtonPrimary, OnPress: dismiss},
			},
			Width: 560,
			Glass: glass,
		}
	})
}

func main() {
	dark := flag.Bool("dark", false, "use the dark theme")
	glass := flag.Bool("glass", true, "open the glass dialog; false opens the opaque one, to compare")
	flag.Parse()
	mode := gowaku.ThemeLight
	if *dark {
		mode = gowaku.ThemeDark
	}
	err := gowaku.Run(gowaku.App{Title: "gowaku: glass", Width: 900, Height: 640, ThemeMode: mode, Home: page{opaque: !*glass}})
	if err != nil {
		log.Fatal(err)
	}
}
