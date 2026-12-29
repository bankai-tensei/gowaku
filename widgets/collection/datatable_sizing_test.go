package collection

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bankai-tensei/gowaku/widgets/internal/wtest"

	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/overlay"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/input"
	"github.com/bankai-tensei/gowaku/layout"
	"github.com/bankai-tensei/gowaku/paint"
	"github.com/bankai-tensei/gowaku/semantics"
)

const longPath = "/home/aiko/projects/gowaku/widgets/collection/datatable_sizing_test.go"

// columnWidths returns the widths of the columns on screen, from the boxes of
// the header.
func columnWidths(tree *core.Tree) []float32 {
	heads := wtest.RolesOf(tree.Semantics(), semantics.RoleColumnHeader)
	out := make([]float32, len(heads))
	for i, h := range heads {
		out[i] = h.Rect.W
	}
	return out
}

// self is the text of a column of a table of strings.
func self(s string) string { return s }

// wideScreen has room for a table wider than tableScreen.
var wideScreen = geom.Size{W: 1000, H: tableScreen.H}

// tableSwap renders what table returns in a box of the size that size returns,
// and returns the tree with a function that builds both again.
func tableSwap(t *testing.T, size func() geom.Size, table func() core.Widget) (*core.Tree, func()) {
	t.Helper()
	build := func() core.Widget {
		sz := size()
		return overlay.Overlay{Child: basic.MediaQuery{Data: basic.MediaQueryData{Scale: 1}, Child: basic.Align{
			Alignment: layout.AlignTopLeft, Child: basic.SizedBox{Width: sz.W, Height: sz.H, Child: table()},
		}}}
	}
	tree, swap := wtest.SwapTree(t, build())
	wtest.Ops(tree, wideScreen)
	return tree, func() {
		swap(build())
		wtest.Ops(tree, wideScreen)
	}
}

func fullSize() geom.Size { return geom.Size{W: tableScreen.W, H: tableTestHeight} }

func TestDataTable_LongTextEndsWithAnEllipsis(t *testing.T) {
	cols := []TableColumn[string]{
		{Title: "Path", Width: 160, Text: self},
		{Title: "Trailing", Width: 160, Text: self, Trailing: true},
		{Title: "A title far too long for its column", Width: 160, Text: func(string) string { return "ok" }},
	}
	tree := tableTree(t, Table[string]{Rows: []string{longPath}, Columns: cols})
	r := tableOf(t, tree)
	const room = 160 - 2*tablePadding
	for _, tt := range []struct {
		s     string
		style tableStyle
	}{{longPath, styleCell}, {cols[2].Title, styleHead}} {
		if l := r.fit(tt.s, tt.style, room); !l.Truncated() || l.Size().W > room || l.LineCount() != 1 {
			t.Errorf("%q: truncated %v, %v wide, %d lines", tt.s, l.Truncated(), l.Size().W, l.LineCount())
		}
	}
	if l := r.fit("short", styleCell, room); l.Truncated() {
		t.Error("text that fits is cut")
	}
	if l := r.fit("a\nb of two lines, both of them too long for the cell", styleCell, room); l.LineCount() != 2 {
		t.Errorf("text of two lines shows %d", l.LineCount())
	}

	// Both cells draw the cut text: one from its padding, and the trailing one
	// up to it.
	cut := r.fit(longPath, styleCell, room)
	var at []float32
	for _, op := range wtest.Ops(tree, tableScreen) {
		if op.Kind == paint.OpGlyphs && op.Glyphs == &cut.Runs()[0] {
			at = append(at, op.Origin.X)
		}
	}
	if want := []float32{tablePadding, 2*160 - tablePadding - cut.Size().W}; !slices.Equal(at, want) {
		t.Errorf("the cut text is drawn at %v, want %v", at, want)
	}

	// A screen reader still reads all of it.
	if cells := wtest.RolesOf(tree.Semantics(), semantics.RoleGridCell); cells[0].Label != longPath {
		t.Errorf("the cell is named %q", cells[0].Label)
	}
}

// A drag of an edge cuts the texts to a new width at every step.
func TestDataTable_CutTextsAreForgotten(t *testing.T) {
	ctrl := &TableController{}
	tree := tableTree(t, Table[string]{Rows: []string{longPath}, Controller: ctrl, Columns: []TableColumn[string]{{Title: "Path", Text: self}}})
	r := tableOf(t, tree)
	for i := range 3 * tableTextCache {
		ctrl.SetColumnWidth(0, 100+float32(i)/64)
		wtest.Ops(tree, tableScreen)
	}
	if n := len(r.cuts); n > tableTextCache+tableTextAge {
		t.Errorf("the table keeps %d cut texts", n)
	}
}

// The room of a text does not depend on where its cell is on the screen, whose
// rounding would cut text that just fits, and cut the rest anew at every step.
func TestDataTable_ScrollingSidewaysCutsNothingAnew(t *testing.T) {
	var cols []TableColumn[string]
	for _, k := range []CellKind{CellText, CellBadge, CellDot, CellProgress, CellCheck} {
		for _, trailing := range []bool{false, true} {
			cols = append(cols, TableColumn[string]{Title: "Kind", Width: 130, Kind: k, Text: self, Trailing: trailing})
		}
	}
	tree := tableTree(t, Table[string]{Rows: []string{longPath}, Columns: cols})
	r := tableOf(t, tree)
	for i := range 200 {
		r.c.horz.Jump(float64(i) * 3.37)
		wtest.Ops(tree, tableScreen)
	}
	// One room for each kind.
	if n := len(r.cuts); n != 5 {
		t.Errorf("the text is cut to %d widths, want 5", n)
	}
}

func TestDataTable_CutTextIsKept(t *testing.T) {
	rows := slices.Repeat([]string{longPath}, 200)
	tree := tableTree(t, Table[string]{Rows: rows, Columns: []TableColumn[string]{
		{Title: "Path", Text: self}, {Title: "Badge", Kind: CellBadge, Text: self}, {Title: "Auto", Sizing: ColumnAuto, Text: self},
		{Title: "Fill", Sizing: ColumnFill, MinWidth: 150, Text: self},
	}})
	r := tableOf(t, tree)
	var cv paint.Canvas
	now := time.Second
	step := func() {
		at := r.c.vert.Offset.Value() + 11
		if at > 5000 {
			at = 0
		}
		r.c.vert.Jump(at)
		now += 8 * time.Millisecond
		tableFrame(tree, &cv, now)
	}
	for range 100 {
		step()
	}
	if allocs := testing.AllocsPerRun(100, step); allocs != 0 {
		t.Errorf("a scroll step allocates %v times", allocs)
	}
}

func TestDataTable_AutoColumnIsAsWideAsItsContent(t *testing.T) {
	rows := make([]string, 100)
	for i := range rows {
		rows[i] = "short"
	}
	rows[50] = longPath
	cols := []TableColumn[string]{
		{Title: "Name", Sizing: ColumnAuto, MinWidth: 10, Text: self},
		{Title: "A title that is wider than its cells", Sizing: ColumnAuto, Sortable: true, Filterable: true, Text: func(string) string { return "x" }},
		{Title: "X", Sizing: ColumnAuto, MinWidth: 90, Text: func(string) string { return "" }},
		{Title: "Bar", Sizing: ColumnAuto, Width: 130, Kind: CellProgress, Value: func(string) float32 { return 0.5 }},
	}
	tree := tableTree(t, Table[string]{Rows: rows, Columns: cols, OnSort: func(TableSort) {}, OnFilter: func(int, TableFilter) {}})
	r := tableOf(t, tree)
	width := func(s string, style tableStyle, more float32) float32 {
		return geom.Ceil32(r.layoutOf(s, style).Size().W + 2*tablePadding + more)
	}
	want := []float32{
		max(width("short", styleCell, 0), width("Name", styleHead, 0)),
		width(cols[1].Title, styleHead, tableFilterRoom+tableSortRoom),
		90,
		130,
	}
	if got := columnWidths(tree); !slices.Equal(got, want) {
		t.Fatalf("got widths %v, want %v", got, want)
	}
	if l := r.fit("short", styleCell, want[0]-2*tablePadding); l.Truncated() {
		t.Error("the widest cell of an Auto column is cut")
	}

	// The long row widens its column once it is in view, and for good.
	r.c.vert.Jump(45 * tableRowHeight)
	wtest.Ops(tree, tableScreen)
	want[0] = width(longPath, styleCell, 0)
	if got := columnWidths(tree); !slices.Equal(got, want) {
		t.Errorf("with the long row in view got %v, want %v", got, want)
	}
	r.c.vert.Jump(0)
	wtest.Ops(tree, tableScreen)
	if got := columnWidths(tree); !slices.Equal(got, want) {
		t.Errorf("after the long row left got %v, want %v", got, want)
	}
}

func TestDataTable_AutoColumnShowsWholeCellsOfEveryKind(t *testing.T) {
	label := func(string) string { return "A label of some length" }
	var cols []TableColumn[string]
	for _, k := range []CellKind{CellText, CellBadge, CellDot, CellCheck} {
		cols = append(cols, TableColumn[string]{Title: "K", Sizing: ColumnAuto, Kind: k, Text: label})
	}
	tree := tableTree(t, Table[string]{Rows: []string{""}, Columns: cols})
	r := tableOf(t, tree)
	for k := range r.cuts {
		t.Errorf("%q in style %d is cut to %v", k.s, k.style, k.width)
	}
}

func TestDataTable_FillColumnsShareTheRest(t *testing.T) {
	size := fullSize()
	ctrl := &TableController{}
	cols := []TableColumn[string]{
		{Title: "Fixed", Width: 101, Text: self},
		{Title: "One", Sizing: ColumnFill, Text: self},
		{Title: "Two", Sizing: ColumnFill, MinWidth: 200, Text: self},
		{Title: "Three", Sizing: ColumnFill, Text: self},
	}
	tree, rebuild := tableSwap(t, func() geom.Size { return size }, func() core.Widget {
		return Table[string]{Rows: []string{"a", "b"}, Columns: cols, Controller: ctrl}
	})
	for _, tt := range []struct {
		width float32
		want  []float32
	}{
		{600, []float32{101, 149, 200, 150}},
		{701, []float32{101, 200, 200, 200}},
		{800, []float32{101, 233, 233, 233}},
		{802, []float32{101, 233, 234, 234}},
		// Not even the minimums fit: the table scrolls sideways.
		{300, []float32{101, 40, 200, 40}},
	} {
		size.W = tt.width
		rebuild()
		if got := columnWidths(tree); !slices.Equal(got, tt.want) {
			t.Errorf("in %v got widths %v, want %v", tt.width, got, tt.want)
		}
	}
	m := tableOf(t, tree).c.horz.Metrics
	if m.Content != 381 || m.View != 300 {
		t.Errorf("sideways metrics %+v", m)
	}

	// A width from code takes the place of the share, and zero gives it back.
	size.W = 600
	ctrl.SetColumnWidth(1, 60)
	rebuild()
	if got, want := columnWidths(tree), []float32{101, 60, 219, 220}; !slices.Equal(got, want) {
		t.Errorf("with a set width got %v, want %v", got, want)
	}
	ctrl.SetColumnWidth(1, 0)
	rebuild()
	if got, want := columnWidths(tree), []float32{101, 149, 200, 150}; !slices.Equal(got, want) {
		t.Errorf("without it got %v, want %v", got, want)
	}
}

func TestDataTable_DraggingAnEdgeNextToAFillColumn(t *testing.T) {
	ctrl := &TableController{}
	tree := tableTree(t, Table[string]{Rows: []string{"a"}, Controller: ctrl, Columns: []TableColumn[string]{
		{Title: "Auto", Sizing: ColumnAuto, MinWidth: 100, Text: self},
		{Title: "Fill", Sizing: ColumnFill, Text: self},
		{Title: "Fixed", Width: 100, Text: self},
	}})
	if got, want := columnWidths(tree), []float32{100, 400, 100}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	// The Fill column gives way while the edge moves.
	drag(tree, geom.Offset{X: 100, Y: 16}, geom.Offset{X: 180, Y: 16})
	if got, want := columnWidths(tree), []float32{180, 320, 100}; !slices.Equal(got, want) {
		t.Errorf("after a drag of the Auto column got %v, want %v", got, want)
	}
	// Its own edge gives it a width of the user's, and the rest stays empty.
	drag(tree, geom.Offset{X: 500, Y: 16}, geom.Offset{X: 400, Y: 16})
	if got, want := columnWidths(tree), []float32{180, 220, 100}; !slices.Equal(got, want) {
		t.Errorf("after a drag of the Fill column got %v, want %v", got, want)
	}
	if ctrl.ColumnWidth(0) != 180 || ctrl.ColumnWidth(1) != 220 || ctrl.ColumnWidth(2) != 0 {
		t.Errorf("the controller holds %v %v %v", ctrl.ColumnWidth(0), ctrl.ColumnWidth(1), ctrl.ColumnWidth(2))
	}
}

// editedCell returns the field that edits a cell, or nil.
func editedCell(tree *core.Tree) *semantics.Node {
	return wtest.FindRole(tree.Semantics(), semantics.RoleTextField)
}

func TestTableController_EditCellOpensARowJustAdded(t *testing.T) {
	ctrl := &TableController{}
	rows := make([]string, 0, 64)
	for range 30 {
		rows = append(rows, "row")
	}
	var edits []TableEdit
	tree, rebuild := tableSwap(t, fullSize, func() core.Widget {
		return Table[string]{Rows: rows, Controller: ctrl, RowKey: nil,
			Columns: []TableColumn[string]{{Title: "Path", Text: self, Editable: true}, {Title: "Note", Text: self}},
			OnCommit: func(e TableEdit) bool {
				edits = append(edits, e)
				rows[e.Row] = e.Text
				return true
			}}
	})
	rows = append(rows, "new")
	ctrl.EditCell(len(rows)-1, 0)
	rebuild()
	f := editedCell(tree)
	if f == nil || f.Value != "new" || f.State&semantics.Focused == 0 {
		t.Fatalf("editor %+v", f)
	}
	if f.Rect.Y < tableHeaderHeight || f.Rect.Y+f.Rect.H > tableTestHeight {
		t.Errorf("the editor is out of view, at %v", f.Rect)
	}
	if ctrl.SelectedCount() != 0 {
		t.Error("EditCell changed the selection")
	}
	tree.DispatchText("er")
	// Another call commits the open editor first.
	ctrl.EditCell(0, 0)
	rebuild()
	if len(edits) != 1 || edits[0] != (TableEdit{Row: 30, Column: 0, Text: "newer"}) {
		t.Fatalf("edits %v", edits)
	}
	if f = editedCell(tree); f == nil || f.Value != "row" || f.State&semantics.Focused == 0 {
		t.Fatalf("editor %+v", f)
	}
	tableKey(tree, input.KeyEscape, 0)
	if editedCell(tree) != nil || len(edits) != 1 {
		t.Errorf("Escape left the editor, or committed: %v", edits)
	}
	if row, col := ctrl.FocusedCell(); row != 0 || col != 0 {
		t.Errorf("the focus is on %d, %d", row, col)
	}
}

func TestTableController_EditCellDoesNothingWhereF2WouldNot(t *testing.T) {
	for _, tt := range []struct {
		name        string
		row, column int
		readOnly    bool
	}{
		{"not editable", 0, 1, false}, {"past the last row", 10, 0, false}, {"the header", -1, 0, false},
		{"no such column", 0, 7, false}, {"without OnCommit", 0, 0, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := &TableController{}
			table := Table[track]{Rows: tracks(10), Columns: trackColumns(), Controller: ctrl, OnCommit: func(TableEdit) bool { return true }}
			if tt.readOnly {
				table.OnCommit = nil
			}
			tree := tableTree(t, table)
			ctrl.EditCell(tt.row, tt.column)
			wtest.Ops(tree, tableScreen)
			if f := editedCell(tree); f != nil {
				t.Errorf("an editor opened: %+v", f)
			}
			if row, col := ctrl.FocusedCell(); row != 0 || col != 0 {
				t.Errorf("the focus moved to %d, %d", row, col)
			}
			if ctrl.edit.open {
				t.Error("the request waits for another build")
			}
		})
	}
}

func TestTableController_EditCellWaitsForARefusedEdit(t *testing.T) {
	ctrl := &TableController{}
	tree := tableTree(t, Table[track]{Rows: tracks(10), Columns: trackColumns(), Controller: ctrl, OnCommit: func(TableEdit) bool { return false }})
	ctrl.EditCell(1, 0)
	wtest.Ops(tree, tableScreen)
	ctrl.EditCell(2, 0)
	wtest.Ops(tree, tableScreen)
	if f := editedCell(tree); f == nil || f.Value != "Track 1" {
		t.Errorf("the refused editor must stay: %+v", f)
	}
}

// A list that shows a placeholder while it is empty builds its table with the
// first row, after the call.
func TestTableController_EditCellBeforeTheTableAppears(t *testing.T) {
	ctrl := &TableController{}
	ctrl.EditCell(3, 0)
	tree := tableTree(t, Table[track]{Rows: tracks(100), Columns: trackColumns(), Controller: ctrl, OnCommit: func(TableEdit) bool { return true }})
	if f := editedCell(tree); f == nil || f.Value != "Track 3" || f.State&semantics.Focused == 0 {
		t.Errorf("editor %+v", f)
	}
}

// The selection follows the rows by key when a row is added in front of them,
// and the editor opens on the new row.
func TestTableController_EditCellKeepsTheKeyedSelection(t *testing.T) {
	ctrl := &TableController{}
	rows := []string{"a", "b", "c"}
	tree, rebuild := tableSwap(t, fullSize, func() core.Widget {
		return Table[string]{Rows: rows, Controller: ctrl, RowKey: func(s string) core.Key { return s },
			Columns: []TableColumn[string]{{Title: "Path", Text: self, Editable: true}}, OnCommit: func(TableEdit) bool { return true }}
	})
	now := uint32(0)
	clickAt(tree, rowPos(1), 0, &now)
	rows = []string{"new", "a", "b", "c"}
	ctrl.EditCell(0, 0)
	rebuild()
	if f := editedCell(tree); f == nil || f.Value != "new" {
		t.Fatalf("editor %+v", f)
	}
	if got := selection(ctrl); !sameRanges(got, []RowRange{{2, 3}}) {
		t.Errorf("the selection is %v, want b at 2", got)
	}
	if row, _ := ctrl.FocusedCell(); row != 0 {
		t.Errorf("the focus is on row %d", row)
	}
}

func TestColumnSizing_String(t *testing.T) {
	got := strings.Join([]string{ColumnFixed.String(), ColumnAuto.String(), ColumnFill.String()}, " ")
	if got != "fixed auto fill" {
		t.Errorf("got %q", got)
	}
}
