// Command rotate turns widgets with Transform: a card that spins with an
// AnimationController, and a turned button that is hit only inside its turned
// shape. See docs/ADR/0044-drawing-extensions.md.
package main

import (
	"fmt"
	"log"
	"math"
	"time"

	"github.com/bankai-tensei/gowaku"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/motion"
	"github.com/bankai-tensei/gowaku/paint"
	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/control"
)

type spinner struct{ gowaku.StatefulBase }

type spinnerState struct {
	gowaku.StateBase
	controller motion.AnimationController
	presses    int
}

func (spinner) CreateState() gowaku.State { return &spinnerState{} }

func (s *spinnerState) InitState() {
	s.controller.Duration = 6 * time.Second
	s.controller.OnChange = func() { s.SetState(func() {}) }
	s.controller.Attach(&s.StateBase)
	s.controller.Repeat(false)
}

func (s *spinnerState) Dispose() { s.controller.Dispose() }

func (s *spinnerState) Build(ctx gowaku.BuildContext) gowaku.Widget {
	th := basic.ThemeOf(ctx)
	angle := 2 * math.Pi * s.controller.Value()
	card := basic.Container{
		Width: 180, Height: 110, Radius: th.Radius.Group,
		Gradient: &paint.Gradient{
			End:        geom.Offset{X: 180, Y: 110},
			StartColor: geom.Hex(0x7b2ff7), EndColor: geom.Hex(0xff8a00),
		},
		Shadows: []paint.BoxShadow{{Color: geom.Hex(0x000000).WithAlpha(0.25), Blur: 18, Offset: geom.Offset{Y: 6}}},
		Padding: geom.All(16),
		Child:   basic.Text{Content: "回るカード", Style: th.Text.Title.WithColor(geom.Hex(0xffffff))},
	}
	return basic.Center{Child: basic.HStack(
		basic.Pad(40, basic.Rotate(angle, card)),
		basic.VStack(
			basic.Rotate(-0.25, control.Button{
				Label: "押せる範囲も回る", Style: control.ButtonPrimary,
				OnPress: func() { s.SetState(func() { s.presses++ }) },
			}),
			basic.Pad(16, basic.Text{Content: fmt.Sprintf("押した回数: %d", s.presses)}),
		),
	)}
}

func main() {
	if err := gowaku.Run(gowaku.App{Title: "gowaku: rotate", Width: 640, Height: 400, Home: spinner{}}); err != nil {
		log.Fatal(err)
	}
}
