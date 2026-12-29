package collection

import (
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/theme"
	"github.com/bankai-tensei/gowaku/widgets/internal/kit"
)

// ColumnSizing is where a TableColumn takes its width from, until the user
// drags its edge or TableController.SetColumnWidth sets one. See
// docs/ADR/0162-table-column-sizing-edit-cell-ellipsis.md.
//
// It is ColumnFixed (the zero value), ColumnAuto or ColumnFill.
type ColumnSizing uint8

// The sizings. The zero value is a width in logical pixels.
const (
	// ColumnFixed is as wide as TableColumn.Width.
	ColumnFixed ColumnSizing = iota
	// ColumnAuto is as wide as the widest of the header, with room for its
	// sort arrow and its filter button, and the cells that have been in view.
	// The column grows as wider cells scroll into view, and stays as wide when
	// they leave it, so that it does not jump back and forth. A CellProgress
	// or CellWidget cell has no width of its own, and counts as Width.
	ColumnAuto
	// ColumnFill shares the width of the table that the other columns leave
	// evenly with the other ColumnFill columns. Where not even their MinWidth
	// is left, the table scrolls sideways.
	ColumnFill
)

// String returns the name of the sizing.
func (s ColumnSizing) String() string {
	switch s {
	case ColumnAuto:
		return "auto"
	case ColumnFill:
		return "fill"
	}
	return "fixed"
}

// tableFilterRoom is the room the filter button takes from the title of a
// header: the title may run up to the button, short of the padding.
const tableFilterRoom = tableFilterInset + tableFilterButton - (tablePadding - theme.Space4)

// tableSortRoom is the room the sort arrow takes from the title of a header.
const tableSortRoom = sortChevronWidth + tableSortGap

// tableColSize is what a table remembers of the width of a column of
// Table.Columns that is not ColumnFixed.
type tableColSize struct {
	// title and kind tell whether the column is still the same one.
	title string
	kind  CellKind
	// cells is the width of the widest cell of a ColumnAuto column so far, and
	// width that of the column at the last layout.
	cells, width float32
}

// keepSizes makes room for the sizes of the columns of a build, and forgets
// those of columns that another took the place of.
func (c *tableCore) keepSizes() {
	n := len(c.models)
	for len(c.sizes) < n {
		c.sizes = append(c.sizes, tableColSize{})
	}
	c.sizes = c.sizes[:n]
	for i := range c.models {
		m, s := &c.models[i], &c.sizes[i]
		if s.title != m.title || s.kind != m.kind || s.width <= 0 {
			*s = tableColSize{title: m.title, kind: m.kind, width: m.start}
		}
	}
}

// sizeColumns gives the ColumnAuto and ColumnFill columns their widths in a
// layout, from the rows in view and the width of the table. It allocates only
// to shape texts that come into view for the first time.
func (r *renderTable) sizeColumns() {
	c := r.c
	if !c.sized {
		return
	}
	rest, fills := c.viewW, 0
	for j := range c.cols {
		col := &c.cols[j]
		switch col.sizing {
		case ColumnAuto:
			col.width = max(r.autoWidth(col), col.min)
		case ColumnFill:
			fills++
			col.width = 0
			continue
		}
		rest -= col.width
	}
	// A column whose minimum is more than an even share takes the minimum, and
	// the others share what is left, until every share is enough.
	for again := fills > 0; again; {
		again = false
		for j := range c.cols {
			col := &c.cols[j]
			if col.sizing == ColumnFill && col.width == 0 && col.min > rest/float32(fills) {
				col.width = col.min
				rest -= col.min
				fills--
				again = fills > 0
			}
			if fills == 0 {
				break
			}
		}
	}
	for j := range c.cols {
		col := &c.cols[j]
		if col.sizing == ColumnFill && col.width == 0 {
			// The last one takes the rest whole, so that the columns end at
			// the edge of the table.
			col.width = rest
			if fills > 1 {
				col.width = max(geom.Floor32(rest/float32(fills)), col.min)
			}
			rest -= col.width
			fills--
		}
		if col.sizing != ColumnFixed {
			c.sizes[col.model].width = col.width
		}
	}
	c.placeColumns()
}

// autoWidth returns the width of a ColumnAuto column, after it has seen the
// rows in view.
func (r *renderTable) autoWidth(col *tableCol) float32 {
	c := r.c
	size := &c.sizes[col.model]
	first, last := c.visibleRows()
	if col.kind == CellProgress || col.kind == CellWidget {
		// Every cell counts the same.
		last = min(last, first+1)
	}
	for i := first; i < last; i++ {
		size.cells = max(size.cells, r.cellWidth(col, i))
	}
	// A whole width, so that rounding never cuts the text that set it.
	return geom.Ceil32(max(size.cells, r.headWidth(col)))
}

// headWidth returns the width that shows the whole header of col, also while
// it shows its sort arrow and its filter button.
func (r *renderTable) headWidth(col *tableCol) float32 {
	w := float32(2 * tablePadding)
	if col.title != "" {
		w += r.layoutOf(col.title, styleHead).Size().W
	}
	if col.filterable {
		w += tableFilterRoom
	}
	if sort := r.c.cfg.sort; col.sortable || sort.Order != SortNone && sort.Column == col.model {
		w += tableSortRoom
	}
	return w
}

// cellWidth returns the width that shows the whole cell of row i in col.
func (r *renderTable) cellWidth(col *tableCol, i int) float32 {
	if col.kind == CellProgress || col.kind == CellWidget {
		return col.start
	}
	style := styleCell
	if col.kind == CellBadge {
		style = styleBadge
	}
	var text float32
	s := r.c.src.cellText(i, col.model)
	if s != "" {
		text = r.layoutOf(s, style).Size().W
	}
	w := text + 2*tablePadding
	switch {
	case col.kind == CellBadge && s != "":
		w += 2 * tableBadgePad
	case col.kind == CellDot:
		w += tableDot
	case col.kind == CellCheck:
		w += kit.CheckboxBox
	}
	if s != "" && (col.kind == CellDot || col.kind == CellCheck) {
		w += tableKindGap
	}
	return w
}
