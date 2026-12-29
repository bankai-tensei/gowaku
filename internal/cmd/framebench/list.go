package main

import (
	"fmt"

	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/collection"
	"github.com/bankai-tensei/gowaku/widgets/control"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/layout"
	"github.com/bankai-tensei/gowaku/paint"
	"github.com/bankai-tensei/gowaku/theme"
)

// The scene is that of examples/listview, kept apart so that a change of the
// example does not change what is measured.

const rows = 10000

type listPage struct {
	core.StatelessBase
	icon *paint.Path
}

func (p listPage) row(th *theme.Theme, i int) core.Widget {
	return basic.Padding{Insets: geom.Symmetric(16, 4), Child: basic.Row{
		Spacing: 12,
		Cross:   layout.CrossCenter,
		Children: []core.Widget{
			basic.Icon{Path: p.icon, Color: th.Color.Accent},
			basic.Expanded{Child: basic.Text{
				Content: fmt.Sprintf("%d 行目の項目 Item number %d", i+1, i+1),
				Style:   th.Text.Body,
			}},
			control.Button{Label: "開く", OnPress: func() {}},
		},
	}}
}

// Build implements core.StatelessWidget.
func (p listPage) Build(ctx core.BuildContext) core.Widget {
	th := basic.ThemeOf(ctx)
	return collection.List{
		ItemCount: rows, ItemExtent: 52,
		ItemBuilder: func(i int) core.Widget { return p.row(th, i) },
	}
}
