// Command gallery shows the widgets of gowaku in the design of docs/DESIGN.md, as
// a settings window. It follows the light and dark modes of the OS.
//
//	gallery                     opens the window
//	gallery -accent 0x0f766e    takes another accent color
//	gallery -locale ja|en       speaks that language; the pages are labeled in
//	                            Japanese, so the words of the library are
//	                            Japanese unless told otherwise, whatever the OS
package main

import (
	"flag"
	"log"
	"time"

	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/collection"
	"github.com/bankai-tensei/gowaku/widgets/control"
	"github.com/bankai-tensei/gowaku/widgets/field"
	"github.com/bankai-tensei/gowaku/widgets/overlay"

	"golang.org/x/text/language"

	"github.com/bankai-tensei/gowaku"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/icons"
	"github.com/bankai-tensei/gowaku/layout"
	"github.com/bankai-tensei/gowaku/motion"
	"github.com/bankai-tensei/gowaku/paint"
	"github.com/bankai-tensei/gowaku/theme"
)

// iconCloud is a shape that package icons lacks, from the path data of an
// SVG icon.
const iconCloud = "M19 18H6a4 4 0 0 1-.6-8A6 6 0 0 1 17 9a4.5 4.5 0 0 1 2 9z"

func path(data string) *paint.Path {
	p, err := paint.ParseSVGPath(data)
	if err != nil {
		log.Fatal(err)
	}
	return p
}

// gallery is the window. A locale other than the root one overrides that of the
// window for everything below, the dialogs and popups opened from there
// included: the pages are labeled in Japanese, so the words of the library
// are Japanese too unless -locale says otherwise, whatever the OS speaks.
type gallery struct {
	gowaku.StatelessBase
	locale language.Tag
}

// Build implements core.StatelessWidget.
func (g gallery) Build(ctx gowaku.BuildContext) gowaku.Widget {
	media := basic.MediaQueryOf(ctx)
	if g.locale != language.Und {
		media.Locale = g.locale
	}
	return basic.MediaQuery{Data: media, Child: galleryPages{}}
}

// galleryPages is the sidebar and the page under the MediaQuery of gallery.
type galleryPages struct{ gowaku.StatefulBase }

type galleryState struct {
	gowaku.StateBase
	page              int
	name, mail        string
	appearance        int
	notify, sound     bool
	volume            float32
	launch            bool
	moved             bool
	home, star, cloud *paint.Path
	plus              *paint.Path

	// The display and form pages.
	tab, plan          int
	bold, pinned       bool
	tags               map[string]bool
	query, fruit, city string
	date               time.Time
	clock              time.Duration
	form               field.FormController
	nick, code         string
	agree              bool

	// The desktop page.
	desk desktopState

	// The page of the other widgets and the navigation page.
	other otherState
}

// today is fixed so that screenshots stay the same from day to day.
var today = time.Date(2026, 11, 9, 0, 0, 0, 0, time.Local)

func (galleryPages) CreateState() gowaku.State { return &galleryState{} }

func (s *galleryState) InitState() {
	s.name, s.mail = "山田 太郎", "taro@example.jp"
	s.appearance, s.notify, s.volume, s.launch = 2, true, 0.45, true
	s.home, s.star, s.cloud, s.plus = icons.Home(), icons.Star(), path(iconCloud), icons.Plus()
	s.tags = map[string]bool{"仕事": true}
	s.fruit, s.plan, s.date = "りんご", 1, today
	s.clock = 9*time.Hour + 30*time.Minute
}

func (s *galleryState) set(fn func()) { s.SetState(fn) }

func (s *galleryState) sidebar(th *theme.Theme) gowaku.Widget {
	item := func(i int, label string, icon *paint.Path) gowaku.Widget {
		return collection.SidebarItem{Label: label, Icon: icon, Selected: s.page == i, OnPress: func() { s.SetState(func() { s.page = i }) }}
	}
	pages := extraPages()
	items := make([]gowaku.Widget, 0, firstExtra+1+len(pages))
	items = append(items,
		item(0, "一般", s.home),
		item(1, "部品", s.star),
		item(2, "動き", s.cloud),
		item(3, "表示", s.home),
		item(4, "フォーム", s.star),
		item(5, "デスクトップ", s.cloud),
		item(6, "そのほか", s.home),
		item(7, "ナビゲーション", s.star),
	)
	section := th.Text.Caption
	section.Color = th.Color.Ink2
	items = append(items, basic.Padding{
		Insets: geom.Insets{Left: theme.Space10, Top: theme.Space16, Bottom: theme.Space4},
		Child:  basic.Text{Content: "ウィジェット", Style: section},
	})
	marks := []*paint.Path{s.home, s.star, s.cloud}
	for i, p := range pages {
		items = append(items, item(firstExtra+i, p.label, marks[i%len(marks)]))
	}
	return collection.Sidebar{Title: "gowaku", Children: items}
}

// extraPage is a page under the second heading of the sidebar. Each is a
// widget of its own that keeps its state, unlike the pages above it, which live
// in galleryState.
type extraPage struct {
	// label names the page in the sidebar, and state in the tests.
	label, state string
	build        func() gowaku.Widget
	// body pages go in the scrolling column of the window, as the pages above
	// them do. The others scroll themselves or fill the window.
	body bool
}

// firstExtra is the index of the first extra page in the sidebar.
const firstExtra = 8

// extraPages are the extra pages in the order of the sidebar.
func extraPages() []extraPage {
	return []extraPage{
		{label: "開閉とリンク", state: "disclosure", build: pageDisclosure, body: true},
		{label: "パスワード欄", state: "obscure", build: pageObscure, body: true},
		{label: "テキストの選択", state: "selection", build: func() gowaku.Widget { return basic.Scroll{Child: pageSelection()} }},
		{label: "グリッドと並べ替え", state: "grid", build: pageGrid},
		{label: "パンとズーム", state: "viewer", build: pageViewer},
		{label: "数値とタグ", state: "inputs", build: pageInputs},
		{label: "色と読み込み", state: "visual", build: pageVisual},
		{label: "通知とバー", state: "bars", build: pageBars},
		{label: "ドック", state: "dock", build: pageDock},
		{label: "エディターのビュー", state: "editors", build: pageEditors},
		{label: "SVG の描画", state: "svg", build: pageSVG, body: true},
		{label: "差分とメニュー", state: "lines", build: pageLines},
	}
}

func heading(th *theme.Theme, title, detail string) gowaku.Widget {
	big, small := th.Text.LargeTitle, th.Text.Body
	big.Color, small.Color = th.Color.Ink, th.Color.Ink2
	return basic.Column{Size: layout.MainMin, Spacing: 2, Cross: layout.CrossStart, Children: []gowaku.Widget{
		basic.Text{Content: title, Style: big},
		basic.Text{Content: detail, Style: small},
	}}
}

func (s *galleryState) general(th *theme.Theme) []gowaku.Widget {
	textField := func(value string, change func(string)) gowaku.Widget {
		return basic.SizedBox{Width: 240, Child: field.Input{Value: value, OnChange: change}}
	}
	return []gowaku.Widget{
		heading(th, "一般", "名前、通知、表示をまとめて設定します。"),
		collection.Group{Title: "アカウント", Children: []gowaku.Widget{
			collection.GroupRow{Label: "名前", Child: textField(s.name, func(v string) { s.SetState(func() { s.name = v }) })},
			collection.GroupRow{Label: "メール", Child: textField(s.mail, func(v string) { s.SetState(func() { s.mail = v }) })},
		}},
		collection.Group{Title: "表示", Children: []gowaku.Widget{
			collection.GroupRow{Label: "外観", Child: control.SegmentedControl{
				Options: []string{"ライト", "ダーク", "自動"}, Selected: s.appearance, Label: "外観",
				OnChange: func(i int) { s.SetState(func() { s.appearance = i }) },
			}},
			collection.GroupRow{Label: "通知を受け取る", Child: control.Switch{
				Value: s.notify, Label: "通知", OnChange: func(v bool) { s.SetState(func() { s.notify = v }) },
			}},
			collection.GroupRow{Label: "音を鳴らす", Detail: "通知のときに短い音を出します", Child: control.Switch{
				Value: s.sound, Label: "音", OnChange: func(v bool) { s.SetState(func() { s.sound = v }) },
			}},
			collection.GroupRow{Label: "音量", Child: basic.SizedBox{Width: 200, Child: control.Slider{
				Value: s.volume, Label: "音量", OnChange: func(v float32) { s.SetState(func() { s.volume = v }) },
			}}},
		}},
		basic.Row{Spacing: 8, Cross: layout.CrossCenter, Children: []gowaku.Widget{
			control.Checkbox{Value: s.launch, Label: "起動時に開く", OnChange: func(v bool) { s.SetState(func() { s.launch = v }) }},
			basic.Expanded{Child: basic.SizedBox{}},
			control.Button{Label: "削除", Style: control.ButtonDanger, OnPress: s.dialog},
			control.Button{Label: "下書き", OnPress: func() {}},
			control.Button{Label: "保存", Style: control.ButtonPrimary, OnPress: s.dialog},
		}},
	}
}

func (s *galleryState) parts(th *theme.Theme) []gowaku.Widget {
	press := func() {}
	row := func(children ...gowaku.Widget) gowaku.Widget {
		return basic.Row{Size: layout.MainMin, Spacing: 8, Cross: layout.CrossCenter, Children: children}
	}
	return []gowaku.Widget{
		heading(th, "部品", "ボタンは 4 種類、大きさは 3 段階です。"),
		collection.Group{Title: "ボタン", Children: []gowaku.Widget{
			basic.Pad(theme.Space16, basic.Column{Size: layout.MainMin, Spacing: theme.Space10, Cross: layout.CrossStart, Children: []gowaku.Widget{
				row(
					control.Button{Label: "主要", Style: control.ButtonPrimary, OnPress: press},
					control.Button{Label: "通常", OnPress: press},
					control.Button{Label: "控えめ", Style: control.ButtonQuiet, OnPress: press},
					control.Button{Label: "削除", Style: control.ButtonDanger, OnPress: press},
				),
				row(
					control.Button{Label: "無効", Style: control.ButtonPrimary},
					control.Button{Label: "無効"},
					control.Button{Label: "無効", Style: control.ButtonQuiet},
				),
				row(
					control.Button{Label: "小", Size: control.ButtonSmall, OnPress: press},
					control.Button{Label: "標準", OnPress: press},
					control.Button{Label: "大", Size: control.ButtonLarge, Style: control.ButtonPrimary, OnPress: press},
					control.Button{Label: "追加", Icon: s.plus, OnPress: press},
				),
			}}),
		}},
		collection.Group{Title: "入力", Children: []gowaku.Widget{
			basic.Pad(theme.Space16, basic.Row{Spacing: theme.Space12, Children: []gowaku.Widget{
				basic.Expanded{Child: field.Input{Label: "お名前", Value: s.name, Placeholder: "氏名"}},
				basic.Expanded{Child: field.Input{Label: "メモ", Placeholder: "何か書く"}},
			}}),
		}},
	}
}

func (s *galleryState) motions(th *theme.Theme) []gowaku.Widget {
	c := &th.Color
	size, color, radius := float32(64), c.AccentTint, th.Radius.Control
	align := layout.AlignCenterLeft
	if s.moved {
		size, color, radius = 96, c.Accent, th.Radius.Dialog
		align = layout.AlignCenterRight
	}
	return []gowaku.Widget{
		heading(th, "動き", "値を変えるだけで、前の値から補間されます。"),
		basic.Row{Size: layout.MainMin, Children: []gowaku.Widget{
			control.Button{Label: "動かす", OnPress: func() { s.SetState(func() { s.moved = !s.moved }) }},
		}},
		basic.SizedBox{Height: 112, Child: basic.Row{Spacing: 16, Cross: layout.CrossCenter, Children: []gowaku.Widget{
			basic.AnimatedContainer{
				Duration: 350 * time.Millisecond, Curve: motion.SpringOut,
				Width: size, Height: size, Color: color, Radius: radius,
			},
			basic.Expanded{Child: basic.AnimatedAlign{
				Duration: 400 * time.Millisecond, Curve: motion.SpringOut, Alignment: align,
				Child: basic.Container{Width: 32, Height: 32, Radius: 16, Color: c.Accent},
			}},
		}}},
	}
}

func (s *galleryState) dialog() {
	overlay.ShowDialog(s.Context(), func(dismiss func()) gowaku.Widget {
		return overlay.Dialog{
			Title:   "保存しますか",
			Message: "変更はまだ保存されていません。閉じると、入力した内容は失われます。",
			Actions: []gowaku.Widget{
				control.Button{Label: "キャンセル", OnPress: dismiss},
				control.Button{Label: "保存", Style: control.ButtonPrimary, OnPress: dismiss},
			},
		}
	})
}

// Build implements core.State.
func (s *galleryState) Build(ctx gowaku.BuildContext) gowaku.Widget {
	th := basic.ThemeOf(ctx)
	var body []gowaku.Widget
	switch s.page {
	case 1:
		body = s.parts(th)
	case 2:
		body = s.motions(th)
	case 3:
		body = s.display(th)
	case 4:
		body = s.forms(th)
	case 6:
		body = s.others(th)
	default:
		body = s.general(th)
	}
	// fill is an extra page that takes the whole window.
	var fill gowaku.Widget
	if i := s.page - firstExtra; i >= 0 && i < len(extraPages()) {
		if p := extraPages()[i]; p.body {
			body = []gowaku.Widget{p.build()}
		} else {
			fill = p.build()
		}
	}
	// The desktop page fills the window, as the panes of an application do, and
	// so do the extra pages that are not body pages.
	content := gowaku.Widget(basic.Scroll{Child: basic.Pad(theme.Space28, basic.Column{
		Size: layout.MainMin, Spacing: theme.Space24, Cross: layout.CrossStretch, Children: body,
	})})
	switch s.page {
	case 5:
		content = s.desktop(th)
	case 7:
		content = s.navigation()
	default:
		if fill != nil {
			content = fill
		}
	}
	return basic.Row{Cross: layout.CrossStretch, Children: []gowaku.Widget{
		s.sidebar(th),
		basic.Expanded{Child: content},
	}}
}

func main() {
	accent := flag.Uint("accent", 0x2f5fd0, "the accent color")
	localeFlag := flag.String("locale", "", "speak en, or another language, instead of Japanese")
	flag.Parse()
	// The pages are labeled in Japanese, so without -locale the words of the
	// library are Japanese too, whatever the OS speaks.
	locale := language.Japanese
	if *localeFlag != "" {
		var err error
		if locale, err = language.Parse(*localeFlag); err != nil {
			log.Fatal("gallery: -locale: ", err)
		}
	}
	themes := theme.FromAccent(geom.Hex(uint32(*accent)))
	err := gowaku.Run(gowaku.App{Title: "gowaku: gallery", Width: 860, Height: 720, Theme: themes, Locale: locale, Home: gallery{locale: locale}})
	if err != nil {
		log.Fatal(err)
	}
}
