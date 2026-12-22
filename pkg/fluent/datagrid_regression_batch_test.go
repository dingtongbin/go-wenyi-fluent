// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestDataGridSelectionModesAndZeroColumns(t *testing.T) {
	app := newTestApp(t, 700, 420)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 700, 420)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	rows := [][]string{{"a", "1"}, {"b", "2"}, {"c", "3"}}
	var rowMode, cellMode, empty *fluent.DataGridController
	kit.DataGrid(col, fluent.DataGridColumns(
		fluent.DataGridColumn{Header: "A", Width: 120}, fluent.DataGridColumn{Header: "B", Width: 120}),
		fluent.DataGridRows(rows...), fluent.Height(140),
		fluent.DataGridSelectionRow, fluent.DataGridControl(func(c *fluent.DataGridController) { rowMode = c }),
		fluent.DebugName("reg.dg.row"))
	kit.DataGrid(col, fluent.DataGridColumns(
		fluent.DataGridColumn{Header: "A", Width: 120}, fluent.DataGridColumn{Header: "B", Width: 120}),
		fluent.DataGridRows(rows...), fluent.Height(140),
		fluent.DataGridSelectionCell, fluent.DataGridControl(func(c *fluent.DataGridController) { cellMode = c }),
		fluent.DebugName("reg.dg.cell"))
	kit.DataGrid(col, fluent.DataGridRows(rows...), fluent.Height(120),
		fluent.DataGridSelectionCell, fluent.DataGridControl(func(c *fluent.DataGridController) { empty = c }),
		fluent.DebugName("reg.dg.empty"))
	commit(t, win)
	if rowMode == nil || cellMode == nil || empty == nil {
		t.Fatal("DataGrid controller missing")
	}
	if !rowMode.SelectCell(1, 1) || rowMode.SelectedRow() != 1 || rowMode.SelectedCol() != -1 {
		t.Errorf("row-mode SelectCell = row %d col %d, want row 1 col -1", rowMode.SelectedRow(), rowMode.SelectedCol())
	}
	if !cellMode.SelectRow(2) || cellMode.SelectedRow() != 2 || cellMode.SelectedCol() < 0 || cellMode.SelectedCol() >= 2 {
		t.Errorf("cell-mode SelectRow = row %d col %d", cellMode.SelectedRow(), cellMode.SelectedCol())
	}
	if empty.ColumnCount() != 0 {
		t.Fatalf("empty grid column count = %d", empty.ColumnCount())
	}
	if !empty.SelectRow(0) || empty.SelectedRow() != 0 || empty.SelectedCol() != -1 {
		t.Errorf("zero-column SelectRow = row %d col %d, want 0/-1", empty.SelectedRow(), empty.SelectedCol())
	}
	if empty.SelectCell(0, 0) {
		t.Error("zero-column SelectCell returned true")
	}
	if got := debugNodeByName(t, win, "reg.dg.empty.empty.text")["text"]; got != "No columns" {
		t.Errorf("zero-column empty text = %v, want No columns", got)
	}
}

func TestDataGridNewlineRowHeightsAndHorizontalScroll(t *testing.T) {
	app := newTestApp(t, 760, 440)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 760, 440)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	var ctrl *fluent.DataGridController
	kit.DataGrid(col, fluent.DataGridColumns(
		fluent.DataGridColumn{Header: "Note", Width: 160, Wrap: true},
		fluent.DataGridColumn{Header: "B", Width: 120}, fluent.DataGridColumn{Header: "C", Width: 120},
		fluent.DataGridColumn{Header: "D", Width: 120}, fluent.DataGridColumn{Header: "E", Width: 120}),
		fluent.DataGridRows(
			[]string{"one", "1", "1", "1", "1"},
			[]string{"alpha\nbeta\ngamma", "2", "2", "2", "2"},
			[]string{"single", "3", "3", "3", "3"},
		), fluent.Width(320), fluent.Height(180),
		fluent.DataGridControl(func(c *fluent.DataGridController) { ctrl = c }), fluent.DebugName("reg.dg.wrap"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("DataGrid controller missing")
	}
	h0 := layoutOf(t, elementByDebugName(t, win, "reg.dg.wrap.row[0]")).H
	h1 := layoutOf(t, elementByDebugName(t, win, "reg.dg.wrap.row[1]")).H
	h2 := layoutOf(t, elementByDebugName(t, win, "reg.dg.wrap.row[2]")).H
	if h1 <= h0*2 || h2 != h0 {
		t.Errorf("newline row heights = %v,%v,%v; want multi-line row much taller and single-line base", h0, h1, h2)
	}
	if ctrl.MaxHorizontalOffset() <= 0 {
		t.Fatalf("wide non-pinned columns MaxHorizontalOffset = %v, want > 0", ctrl.MaxHorizontalOffset())
	}
	if !ctrl.SetHorizontalOffset(160) || ctrl.HorizontalOffset() <= 0 {
		t.Errorf("SetHorizontalOffset(160) offset = %v", ctrl.HorizontalOffset())
	}
	commit(t, win)
	if !ctrl.ScrollToColumn(4) || ctrl.HorizontalOffset() <= 0 {
		t.Errorf("ScrollToColumn(4) offset = %v", ctrl.HorizontalOffset())
	}
	commit(t, win)
	if el := elementByDebugName(t, win, "reg.dg.wrap.header.cell[4]"); el == nil || !el.Visible() {
		t.Error("far non-pinned column header not reachable via horizontal scroll")
	}
}

func TestDataGridFocusBorderAndSlotRecycling(t *testing.T) {
	app := newTestApp(t, 760, 460)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 760, 460)
	root := resetRoot(t, win, kit.Palette().Background2)
	p := kit.Palette()
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	const total = 2000
	rows := make([][]string, total)
	for i := range rows {
		rows[i] = []string{fmt.Sprintf("R%d", i), "1", "2"}
	}
	var ctrl *fluent.DataGridController
	kit.DataGrid(col, fluent.DataGridColumns(
		fluent.DataGridColumn{Header: "A", Width: 120}, fluent.DataGridColumn{Header: "B", Width: 120}, fluent.DataGridColumn{Header: "C", Width: 120}),
		fluent.DataGridRows(rows...), fluent.Width(420), fluent.Height(180),
		fluent.DataGridControl(func(c *fluent.DataGridController) { ctrl = c }), fluent.DebugName("reg.dg.focus"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("DataGrid controller missing")
	}
	// Unfocused grid must not paint a focus border on the initial focus cell.
	if got := styleColor(debugNodeByName(t, win, "reg.dg.focus.row[0].cell[0]"), "border_color"); got == p.StrokeFocus2 {
		t.Errorf("unfocused grid painted focus border: %+v", got)
	}
	if !ctrl.FocusCell(0, 0) {
		t.Fatal("FocusCell(0,0) failed")
	}
	commit(t, win)
	if got := styleColor(debugNodeByName(t, win, "reg.dg.focus.row[0].cell[0]"), "border_color"); got != p.StrokeFocus2 {
		t.Errorf("keyboard/programmatic focused cell border = %+v, want %+v", got, p.StrokeFocus2)
	}
	// Pointer focus must not show the keyboard focus border.
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "reg.dg.focus.row[1].cell[1]")))
	commit(t, win)
	if got := styleColor(debugNodeByName(t, win, "reg.dg.focus.row[1].cell[1]"), "border_color"); got == p.StrokeFocus2 {
		t.Errorf("pointer-focused cell painted focus border: %+v", got)
	}
	// Recycling: scrolling the focused cell out must not leave native focus on a
	// different recycled slot, and scrolling back must restore focus to its row.
	if !ctrl.FocusCell(1500, 1) {
		t.Fatal("FocusCell(1500,1) failed")
	}
	commit(t, win)
	if !ctrl.ScrollToCell(100, 0) {
		t.Fatal("ScrollToCell(100,0) failed")
	}
	commit(t, win)
	if r, c := ctrl.FocusedCell(); r != 1500 || c != 1 {
		t.Errorf("FocusedCell after scroll away = %d,%d, want 1500,1", r, c)
	}
	for slot := 0; slot < ctrl.RenderedRowCount(); slot++ {
		name := fmt.Sprintf("reg.dg.focus.row[%d].cell[1]", slot)
		if el := elementByDebugName(t, win, name); el != nil && el.Focused() {
			t.Errorf("recycled slot %s remained focused after scroll away", name)
		}
	}
	if !ctrl.ScrollToCell(1500, 1) {
		t.Fatal("ScrollToCell(1500,1) failed")
	}
	commit(t, win)
	if r, c := ctrl.FocusedCell(); r != 1500 || c != 1 {
		t.Errorf("FocusedCell after scroll back = %d,%d, want 1500,1", r, c)
	}
	foundFocused := false
	for slot := 0; slot < ctrl.RenderedRowCount(); slot++ {
		name := fmt.Sprintf("reg.dg.focus.row[%d].cell[1]", slot)
		if el := elementByDebugName(t, win, name); el != nil && el.Focused() {
			foundFocused = true
			if got := debugNodeByName(t, win, fmt.Sprintf("reg.dg.focus.row[%d].cell[0].label", slot))["text"]; got != "R1500" {
				t.Errorf("focused recycled slot %s label = %v, want R1500", name, got)
			}
		}
	}
	if !foundFocused {
		t.Error("logical focused cell was not refocused after scrolling back")
	}
}

func TestDataGridResizeCancelDetachesSubscriptions(t *testing.T) {
	app := newTestApp(t, 760, 400)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 760, 400)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	var ctrl *fluent.DataGridController
	kit.DataGrid(col, fluent.DataGridColumns(
		fluent.DataGridColumn{Header: "A", Width: 120, Resizable: true},
		fluent.DataGridColumn{Header: "B", Width: 120, Resizable: true}),
		fluent.DataGridRows([]string{"a", "1"}, []string{"b", "2"}), fluent.Height(140),
		fluent.DataGridControl(func(c *fluent.DataGridController) { ctrl = c }), fluent.DebugName("reg.dg.cancel"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("DataGrid controller missing")
	}
	rect := layoutOf(t, elementByDebugName(t, win, "reg.dg.cancel.header.cell[0]"))
	px, py := rect.X+rect.W-2, rect.Y+rect.H/2
	injectPointerEvent(t, win, wenyi.PointerDown, px, py, wenyi.PointerButtonLeft)
	injectPointerEvent(t, win, wenyi.PointerMove, px+30, py, wenyi.PointerButtonLeft)
	commit(t, win)
	w1 := ctrl.ColumnWidth(0)
	if w1 <= 120 {
		t.Fatalf("resize move width = %v, want > 120", w1)
	}
	injectPointerEvent(t, win, wenyi.PointerCancel, px+30, py, wenyi.PointerButtonLeft)
	commit(t, win)
	injectPointerEvent(t, win, wenyi.PointerMove, px+120, py, wenyi.PointerButtonLeft)
	commit(t, win)
	if w2 := ctrl.ColumnWidth(0); w2 != w1 {
		t.Errorf("pointer move after cancel still resized: %v -> %v", w1, w2)
	}
	// A later resize starts a fresh subscription set and works normally.
	rect = layoutOf(t, elementByDebugName(t, win, "reg.dg.cancel.header.cell[0]"))
	px, py = rect.X+rect.W-2, rect.Y+rect.H/2
	injectPointerEvent(t, win, wenyi.PointerDown, px, py, wenyi.PointerButtonLeft)
	injectPointerEvent(t, win, wenyi.PointerMove, px+15, py, wenyi.PointerButtonLeft)
	injectPointerEvent(t, win, wenyi.PointerUp, px+15, py, wenyi.PointerButtonLeft)
	commit(t, win)
	if w3 := ctrl.ColumnWidth(0); w3 <= w1 {
		t.Errorf("resize after cancel = %v, want > %v", w3, w1)
	}
}
