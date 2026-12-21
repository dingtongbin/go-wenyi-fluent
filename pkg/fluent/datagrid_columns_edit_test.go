// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestDataGridColumnKeyboardResizeReorderAndPointerDrag(t *testing.T) {
	app := newTestApp(t, 900, 620)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 900, 620)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))

	var resizes [][2]float32
	var reorders [][]int
	var headerClicks []int
	var sortEvents [][]fluent.DataGridSortDescriptor
	var ctrl *fluent.DataGridController
	grid := kit.DataGrid(col,
		fluent.DataGridColumns(
			fluent.DataGridColumn{ID: "a", Header: "A", Width: 120, MinWidth: 80, MaxWidth: 200, Resizable: true, Reorderable: true, Sortable: true},
			fluent.DataGridColumn{ID: "b", Header: "B", Width: 120, MinWidth: 80, MaxWidth: 200, Resizable: true, Reorderable: true, Sortable: true},
			fluent.DataGridColumn{ID: "c", Header: "C", Width: 120, Reorderable: true},
			fluent.DataGridColumn{ID: "d", Header: "D", Width: 120},
		),
		fluent.DataGridRows([]string{"a1", "b1", "c1", "d1"}, []string{"a2", "b2", "c2", "d2"}),
		fluent.Width(520),
		fluent.Height(200),
		fluent.DataGridOnColumnResize(func(col int, width float32) {
			resizes = append(resizes, [2]float32{float32(col), width})
		}),
		fluent.DataGridOnColumnReorder(func(order []int) {
			reorders = append(reorders, append([]int(nil), order...))
		}),
		fluent.DataGridOnHeaderClick(func(col int) { headerClicks = append(headerClicks, col) }),
		fluent.DataGridOnSortChange(func(sorts []fluent.DataGridSortDescriptor) {
			sortEvents = append(sortEvents, append([]fluent.DataGridSortDescriptor(nil), sorts...))
		}),
		fluent.DataGridControl(func(c *fluent.DataGridController) { ctrl = c }),
		fluent.DebugName("dg.cols"),
	)
	if ctrl == nil {
		t.Fatal("column controller missing")
	}
	commit(t, win)
	if grid.Err() != nil {
		t.Fatalf("DataGrid error: %v", grid.Err())
	}
	if got := ctrl.ColumnOrder(); strings.Trim(fmt.Sprint(got), "[]") != "0 1 2 3" {
		t.Fatalf("initial column order = %v", got)
	}
	// Keyboard resize: Alt+Left/Right adjusts focused resizable header within
	// min/max and emits OnColumnResize without sorting or header click.
	headerA := elementByDebugName(t, win, "dg.cols.header.cell[0]")
	if err := headerA.Focus(); err != nil {
		t.Fatalf("headerA.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 39, 4) // Alt+Right +16
	commit(t, win)
	if ctrl.ColumnWidth(0) != 136 {
		t.Fatalf("Alt+Right width = %v, want 136", ctrl.ColumnWidth(0))
	}
	if len(resizes) != 1 || resizes[0] != [2]float32{0, 136} {
		t.Fatalf("keyboard resize callbacks = %v, want [[0 136]]", resizes)
	}
	injectKey(t, win, 37, 4) // Alt+Left -16
	commit(t, win)
	if ctrl.ColumnWidth(0) != 120 {
		t.Fatalf("Alt+Left width = %v, want 120", ctrl.ColumnWidth(0))
	}
	for i := 0; i < 12; i++ {
		injectKey(t, win, 39, 4)
	}
	commit(t, win)
	if ctrl.ColumnWidth(0) != 200 {
		t.Fatalf("Alt+Right max clamp width = %v, want 200", ctrl.ColumnWidth(0))
	}
	for i := 0; i < 20; i++ {
		injectKey(t, win, 37, 4)
	}
	commit(t, win)
	if ctrl.ColumnWidth(0) != 80 {
		t.Fatalf("Alt+Left min clamp width = %v, want 80", ctrl.ColumnWidth(0))
	}
	if len(headerClicks) != 0 || len(sortEvents) != 0 {
		t.Fatalf("keyboard resize triggered sort/header callbacks: clicks=%v sorts=%v", headerClicks, sortEvents)
	}
	// Keyboard reorder: Alt+Shift+Right/Left moves focused reorderable column
	// within its group and preserves header focus without toggling sort.
	if err := headerA.Focus(); err != nil {
		t.Fatalf("headerA.Focus reorder: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 39, 5) // Alt+Shift+Right
	commit(t, win)
	if got := ctrl.ColumnOrder(); strings.Trim(fmt.Sprint(got), "[]") != "1 0 2 3" {
		t.Fatalf("Alt+Shift+Right order = %v, want [1 0 2 3]", got)
	}
	if len(reorders) != 1 || strings.Trim(fmt.Sprint(reorders[0]), "[]") != "1 0 2 3" {
		t.Fatalf("reorder callbacks = %v", reorders)
	}
	if !headerA.Focused() {
		t.Fatal("keyboard reorder lost header focus")
	}
	if len(headerClicks) != 0 || len(sortEvents) != 0 {
		t.Fatalf("keyboard reorder triggered sort: clicks=%v sorts=%v", headerClicks, sortEvents)
	}
	injectKey(t, win, 37, 5) // Alt+Shift+Left
	commit(t, win)
	if got := ctrl.ColumnOrder(); strings.Trim(fmt.Sprint(got), "[]") != "0 1 2 3" {
		t.Fatalf("Alt+Shift+Left order = %v, want [0 1 2 3]", got)
	}
	// Controller MoveColumn/SetColumnOrder and validation.
	if !ctrl.MoveColumn(0, 1) {
		t.Fatal("MoveColumn(0,1) returned false")
	}
	if got := ctrl.ColumnOrder(); strings.Trim(fmt.Sprint(got), "[]") != "1 0 2 3" {
		t.Fatalf("MoveColumn(0,1) order = %v", got)
	}
	if !ctrl.MoveColumn(0, -1) {
		t.Fatal("MoveColumn(0,-1) returned false")
	}
	if ctrl.MoveColumn(0, -1) || ctrl.MoveColumn(3, 1) || ctrl.MoveColumn(9, 1) {
		t.Fatal("out-of-range MoveColumn returned true")
	}
	if !ctrl.SetColumnOrder([]int{3, 2, 1, 0}) {
		t.Fatal("SetColumnOrder reverse returned false")
	}
	commit(t, win)
	if got := ctrl.ColumnOrder(); strings.Trim(fmt.Sprint(got), "[]") != "3 2 1 0" {
		t.Fatalf("SetColumnOrder order = %v", got)
	}
	// Widths are A=80, B=120, C=120, D=120; reverse order puts D at 0, C at 120, B at 240, A at 320.
	headerRect := layoutOf(t, elementByDebugName(t, win, "dg.cols.header"))
	if got := layoutOf(t, elementByDebugName(t, win, "dg.cols.header.cell[3]")).X - headerRect.X; got != 0 {
		t.Fatalf("reversed D header X = %v, want 0", got)
	}
	if got := layoutOf(t, elementByDebugName(t, win, "dg.cols.header.cell[0]")).X - headerRect.X; got != 360 {
		t.Fatalf("reversed A header X = %v, want 360", got)
	}
	if ctrl.SetColumnOrder([]int{0, 0, 1, 2}) || ctrl.SetColumnOrder([]int{0, 1, 2}) {
		t.Fatal("invalid SetColumnOrder returned true")
	}
	if !ctrl.SetColumnOrder([]int{0, 1, 2, 3}) {
		t.Fatal("restore column order returned false")
	}
	commit(t, win)
	if !ctrl.SetColumnWidth(0, 120) {
		t.Fatal("restore width failed")
	}
	commit(t, win)
	// Pointer drag reorder: drag A over B; order changes without header click or
	// sort activation. Header activation on release still sorts on a plain click.
	beforeReorders := len(reorders)
	beforeClicks := len(headerClicks)
	aRect := layoutOf(t, elementByDebugName(t, win, "dg.cols.header.cell[0]"))
	bRect := layoutOf(t, elementByDebugName(t, win, "dg.cols.header.cell[1]"))
	ax, ay := aRect.X+aRect.W/2, aRect.Y+aRect.H/2
	bx, by := bRect.X+bRect.W/2, bRect.Y+bRect.H/2
	injectPointerEvent(t, win, wenyi.PointerDown, ax, ay, wenyi.PointerButtonLeft)
	injectPointerEvent(t, win, wenyi.PointerMove, bx, by, wenyi.PointerButtonLeft)
	commit(t, win)
	injectPointerEvent(t, win, wenyi.PointerUp, bx, by, wenyi.PointerButtonLeft)
	commit(t, win)
	if got := ctrl.ColumnOrder(); strings.Trim(fmt.Sprint(got), "[]") != "1 0 2 3" {
		t.Fatalf("drag reorder order = %v, want [1 0 2 3]", got)
	}
	if len(reorders) != beforeReorders+1 || len(headerClicks) != beforeClicks || len(sortEvents) != 0 {
		t.Fatalf("drag reorder callbacks reorders=%d clicks=%d sorts=%d", len(reorders), len(headerClicks), len(sortEvents))
	}
	// Plain click after drag still activates header sorting.
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "dg.cols.header.cell[0]")))
	commit(t, win)
	if len(headerClicks) != beforeClicks+1 || len(ctrl.Sorts()) != 1 || ctrl.Sorts()[0].Column != 0 {
		t.Fatalf("post-drag header click clicks=%v sorts=%+v", headerClicks, ctrl.Sorts())
	}
	// Header arrow navigation follows visual order after reorder.
	if err := elementByDebugName(t, win, "dg.cols.header.cell[0]").Focus(); err != nil {
		t.Fatalf("headerA.Focus nav: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 37, 0) // Left -> B (visual left neighbor after swap)
	commit(t, win)
	if !elementByDebugName(t, win, "dg.cols.header.cell[1]").Focused() {
		t.Fatal("Left did not focus visual neighbor B after reorder")
	}
}

func TestDataGridPinnedColumnsHorizontalScrollAndReorder(t *testing.T) {
	app := newTestApp(t, 900, 620)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 900, 620)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))

	var ctrl *fluent.DataGridController
	grid := kit.DataGrid(col,
		fluent.DataGridColumns(
			fluent.DataGridColumn{ID: "name", Header: "Name", Width: 120, Pinned: fluent.DataGridPinLeft},
			fluent.DataGridColumn{ID: "a", Header: "A", Width: 120, Reorderable: true},
			fluent.DataGridColumn{ID: "b", Header: "B", Width: 120, Reorderable: true},
			fluent.DataGridColumn{ID: "c", Header: "C", Width: 120, Reorderable: true},
			fluent.DataGridColumn{ID: "actions", Header: "Actions", Width: 100, Pinned: fluent.DataGridPinRight},
		),
		fluent.DataGridRows(
			[]string{"row-0", "a0", "b0", "c0", "act0"},
			[]string{"row-1", "a1", "b1", "c1", "act1"},
		),
		fluent.Width(400),
		fluent.Height(200),
		fluent.DataGridControl(func(c *fluent.DataGridController) { ctrl = c }),
		fluent.DebugName("dg.pin"),
	)
	if ctrl == nil {
		t.Fatal("pinned controller missing")
	}
	commit(t, win)
	if grid.Err() != nil {
		t.Fatalf("DataGrid error: %v", grid.Err())
	}
	if got := ctrl.MaxHorizontalOffset(); got != 182 {
		t.Fatalf("MaxHorizontalOffset = %v, want 182", got)
	}
	if ctrl.HorizontalOffset() != 0 {
		t.Fatalf("initial HorizontalOffset = %v, want 0", ctrl.HorizontalOffset())
	}
	if !debugVisibleByName(t, win, "dg.pin.hscroll") {
		t.Fatal("horizontal scrollbar not visible with overflow")
	}
	if got := layoutOf(t, elementByDebugName(t, win, "dg.pin.header")).W; got != 398 {
		t.Fatalf("header content width = %v, want 398", got)
	}
	headerRect := layoutOf(t, elementByDebugName(t, win, "dg.pin.header"))
	rowRect := layoutOf(t, elementByDebugName(t, win, "dg.pin.row[0]"))
	colX := func(root string, c int) float32 {
		return layoutOf(t, elementByDebugName(t, win, fmt.Sprintf("%s.cell[%d]", root, c))).X
	}
	if got := colX("dg.pin.header", 0) - headerRect.X; got != 0 {
		t.Fatalf("pinned-left Name header X = %v, want 0", got)
	}
	if got := colX("dg.pin.header", 1) - headerRect.X; got != 120 {
		t.Fatalf("A header X = %v, want 120", got)
	}
	if got := colX("dg.pin.header", 3) - headerRect.X; got != 360 {
		t.Fatalf("C header X = %v, want 360", got)
	}
	if got := colX("dg.pin.header", 4) - headerRect.X; got != 298 {
		t.Fatalf("pinned-right Actions header X = %v, want 298", got)
	}
	if got := colX("dg.pin.row[0]", 0) - rowRect.X; got != 0 {
		t.Fatalf("pinned-left Name cell X = %v, want 0", got)
	}
	if got := colX("dg.pin.row[0]", 4) - rowRect.X; got != 298 {
		t.Fatalf("pinned-right Actions cell X = %v, want 298", got)
	}
	if got := debugNodeByName(t, win, "dg.pin.row[0].cell[0]")["style"].(map[string]any)["z_index"]; got != float64(2) {
		t.Fatalf("pinned-left cell z_index = %v, want 2", got)
	}
	if got := debugNodeByName(t, win, "dg.pin.row[0].cell[1]")["style"].(map[string]any)["z_index"]; got != float64(1) {
		t.Fatalf("middle cell z_index = %v, want 1", got)
	}
	// Horizontal scroll moves only middle columns; pinned columns stay fixed.
	if !ctrl.SetHorizontalOffset(120) {
		t.Fatal("SetHorizontalOffset(120) returned false")
	}
	commit(t, win)
	if ctrl.HorizontalOffset() != 120 {
		t.Fatalf("HorizontalOffset = %v, want 120", ctrl.HorizontalOffset())
	}
	if got := colX("dg.pin.header", 0) - headerRect.X; got != 0 {
		t.Fatalf("pinned-left Name header moved to X=%v", got)
	}
	if got := colX("dg.pin.header", 4) - headerRect.X; got != 298 {
		t.Fatalf("pinned-right Actions header moved to X=%v", got)
	}
	if got := colX("dg.pin.header", 1) - headerRect.X; got != 0 {
		t.Fatalf("A header X after scroll = %v, want 0", got)
	}
	if got := colX("dg.pin.header", 2) - headerRect.X; got != 120 {
		t.Fatalf("B header X after scroll = %v, want 120", got)
	}
	if got := colX("dg.pin.header", 3) - headerRect.X; got != 240 {
		t.Fatalf("C header X after scroll = %v, want 240", got)
	}
	if got := colX("dg.pin.row[0]", 0) - rowRect.X; got != 0 {
		t.Fatalf("pinned-left Name cell moved to X=%v", got)
	}
	if got := colX("dg.pin.row[0]", 4) - rowRect.X; got != 298 {
		t.Fatalf("pinned-right Actions cell moved to X=%v", got)
	}
	if got := colX("dg.pin.row[0]", 3) - rowRect.X; got != 240 {
		t.Fatalf("C cell X after scroll = %v, want 240", got)
	}
	// Clamping and invalid offsets.
	if !ctrl.SetHorizontalOffset(999) {
		t.Fatal("SetHorizontalOffset(999) should change to clamped max")
	}
	if ctrl.HorizontalOffset() != 182 {
		t.Fatalf("clamped max offset = %v, want 182", ctrl.HorizontalOffset())
	}
	if !ctrl.SetHorizontalOffset(-50) || ctrl.HorizontalOffset() != 0 {
		t.Fatalf("negative offset = %v, want 0", ctrl.HorizontalOffset())
	}
	if ctrl.SetHorizontalOffset(float32(math.NaN())) {
		t.Fatal("NaN offset returned true")
	}
	// ScrollToColumn and keyboard focus reveal offscreen middle columns.
	if !ctrl.ScrollToColumn(3) || ctrl.HorizontalOffset() != 182 {
		t.Fatalf("ScrollToColumn(C) offset = %v, want 182", ctrl.HorizontalOffset())
	}
	commit(t, win)
	if got := colX("dg.pin.header", 3) - headerRect.X; got != 178 {
		t.Fatalf("C header X at max scroll = %v, want 178", got)
	}
	if got := colX("dg.pin.header", 4) - headerRect.X; got != 298 {
		t.Fatalf("pinned-right header moved at max scroll X=%v", got)
	}
	ctrl.SetHorizontalOffset(0)
	commit(t, win)
	if !ctrl.FocusCell(0, 1) {
		t.Fatal("FocusCell(0,1) failed")
	}
	commit(t, win)
	injectKey(t, win, 39, 0) // Right -> B
	commit(t, win)
	if fr, fc := ctrl.FocusedCell(); fr != 0 || fc != 2 {
		t.Fatalf("Right focus = %d,%d, want 0,2", fr, fc)
	}
	injectKey(t, win, 39, 0) // Right -> C offscreen -> scroll to reveal
	commit(t, win)
	if fr, fc := ctrl.FocusedCell(); fr != 0 || fc != 3 {
		t.Fatalf("second Right focus = %d,%d, want 0,3", fr, fc)
	}
	if ctrl.HorizontalOffset() != 182 {
		t.Fatalf("focusing offscreen C offset = %v, want 182", ctrl.HorizontalOffset())
	}
	if got := colX("dg.pin.header", 4) - headerRect.X; got != 298 {
		t.Fatalf("pinned-right header moved after keyboard focus X=%v", got)
	}
	// Reorder middle columns while pinned columns remain pinned at edges.
	if !ctrl.MoveColumn(1, 1) { // swap A and B
		t.Fatal("MoveColumn(1,1) failed")
	}
	commit(t, win)
	if got := ctrl.ColumnOrder(); strings.Trim(fmt.Sprint(got), "[]") != "0 2 1 3 4" {
		t.Fatalf("middle reorder order = %v, want [0 2 1 3 4]", got)
	}
	if got := colX("dg.pin.header", 0) - headerRect.X; got != 0 {
		t.Fatalf("pinned-left moved after reorder X=%v", got)
	}
	if got := colX("dg.pin.header", 4) - headerRect.X; got != 298 {
		t.Fatalf("pinned-right moved after reorder X=%v", got)
	}
}

func TestDataGridCellEditingLifecycleValidationFocusAndControlled(t *testing.T) {
	app := newTestApp(t, 900, 620)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 900, 620)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))

	var events []string
	var invalid []string
	var ctrl *fluent.DataGridController
	grid := kit.DataGrid(col,
		fluent.DataGridColumns(
			fluent.DataGridColumn{ID: "name", Header: "Name", Width: 160, Editable: true},
			fluent.DataGridColumn{ID: "value", Header: "Value", Width: 120, Editable: true},
			fluent.DataGridColumn{ID: "notes", Header: "Notes", Width: 140},
		),
		fluent.DataGridRows(
			[]string{"alpha", "1", "x"},
			[]string{"beta", "2", "y"},
			[]string{"gamma", "3", "z"},
		),
		fluent.Width(460),
		fluent.Height(200),
		fluent.DataGridValidateCellEdit(func(row, col int, value string) string {
			if strings.TrimSpace(value) == "" {
				return "Required"
			}
			if value == "bad" {
				return "Invalid value"
			}
			return ""
		}),
		fluent.DataGridOnCellEditStart(func(row, col int) { events = append(events, fmt.Sprintf("start:%d:%d", row, col)) }),
		fluent.DataGridOnCellEditChange(func(row, col int, value string) {
			events = append(events, fmt.Sprintf("change:%d:%d:%s", row, col, value))
		}),
		fluent.DataGridOnCellEditCommit(func(row, col int, value string) {
			events = append(events, fmt.Sprintf("commit:%d:%d:%s", row, col, value))
		}),
		fluent.DataGridOnCellEditCancel(func(row, col int) { events = append(events, fmt.Sprintf("cancel:%d:%d", row, col)) }),
		fluent.DataGridOnCellEditInvalid(func(row, col int, value, message string) {
			invalid = append(invalid, fmt.Sprintf("%d:%d:%s:%s", row, col, value, message))
		}),
		fluent.DataGridOnCellActivate(func(row, col int) { events = append(events, fmt.Sprintf("activate:%d:%d", row, col)) }),
		fluent.DataGridControl(func(c *fluent.DataGridController) { ctrl = c }),
		fluent.DebugName("dg.edit"),
	)
	if ctrl == nil {
		t.Fatal("edit controller missing")
	}
	commit(t, win)
	if grid.Err() != nil {
		t.Fatalf("DataGrid error: %v", grid.Err())
	}
	// Enter starts editing on editable cell; input auto-focused; live typing
	// emits change events; Enter commits and restores focus to the cell.
	if !ctrl.FocusCell(0, 0) {
		t.Fatal("FocusCell(0,0) failed")
	}
	commit(t, win)
	injectKey(t, win, 13, 0)
	commit(t, win)
	if !ctrl.IsEditing() {
		t.Fatal("editing state not active")
	}
	if fr, fc := ctrl.EditingCell(); fr != 0 || fc != 0 {
		t.Fatalf("editing cell = %d,%d, want 0,0", fr, fc)
	}
	if ctrl.EditValue() != "alpha" || ctrl.EditError() != "" {
		t.Fatalf("initial edit value=%q error=%q", ctrl.EditValue(), ctrl.EditError())
	}
	if !debugVisibleByName(t, win, "dg.edit.editor") || !hasDebugName(t, win, "dg.edit.editor.input") {
		t.Fatal("editor elements missing")
	}
	input := elementByDebugName(t, win, "dg.edit.editor.input")
	if !input.Focused() {
		t.Fatal("editor input not focused")
	}
	if info, _ := input.A11y(); info.Role != wenyi.A11yRoleTextInput || info.Name != "Edit Name" {
		t.Fatalf("editor input a11y = %+v, want TextInput/Edit Name", info)
	}
	if len(events) != 1 || events[0] != "start:0:0" {
		t.Fatalf("events after start = %v", events)
	}
	if err := win.InjectText("!"); err != nil {
		t.Fatalf("InjectText edit: %v", err)
	}
	commit(t, win)
	if ctrl.EditValue() != "alpha!" {
		t.Fatalf("EditValue after typing = %q, want alpha!", ctrl.EditValue())
	}
	if len(events) < 2 || events[len(events)-1] != "change:0:0:alpha!" {
		t.Fatalf("change event missing: %v", events)
	}
	injectKey(t, win, 13, 0)
	commit(t, win)
	if ctrl.IsEditing() || debugVisibleByName(t, win, "dg.edit.editor") || hasDebugName(t, win, "dg.edit.editor") {
		t.Fatal("editor still visible/present after commit")
	}
	if got := debugNodeByName(t, win, "dg.edit.row[0].cell[0].label")["text"]; got != "alpha!" {
		t.Fatalf("committed cell text = %v, want alpha!", got)
	}
	if len(events) < 3 || events[len(events)-1] != "commit:0:0:alpha!" {
		t.Fatalf("commit event missing: %v", events)
	}
	if !elementByDebugName(t, win, "dg.edit.row[0].cell[0]").Focused() {
		t.Fatal("commit did not restore focus to edited cell")
	}
	if strings.Contains(strings.Join(events, "|"), "activate:0:0") {
		t.Fatalf("editable cell Enter also emitted activate: %v", events)
	}

	// Escape cancels, discards value and restores focus.
	if !ctrl.FocusCell(1, 0) {
		t.Fatal("FocusCell(1,0) failed")
	}
	commit(t, win)
	injectKey(t, win, 13, 0)
	commit(t, win)
	if !ctrl.BeginEdit(1, 0) || !ctrl.SetEditValue("zzz") {
		t.Fatal("controller BeginEdit/SetEditValue failed")
	}
	commit(t, win)
	injectKey(t, win, 27, 0)
	commit(t, win)
	if ctrl.IsEditing() || debugVisibleByName(t, win, "dg.edit.editor") {
		t.Fatal("editor still visible after Escape")
	}
	if got := debugNodeByName(t, win, "dg.edit.row[1].cell[0].label")["text"]; got != "beta" {
		t.Fatalf("cancel changed cell text to %v", got)
	}
	if !elementByDebugName(t, win, "dg.edit.row[1].cell[0]").Focused() {
		t.Fatal("cancel did not restore focus to edited cell")
	}
	if len(events) < 2 || events[len(events)-1] != "cancel:1:0" {
		t.Fatalf("cancel event missing: %v", events)
	}

	// Invalid value keeps editor open/focused with invalid border, error text and
	// controller.EditError; fixing value clears error and commits.
	if !ctrl.FocusCell(2, 0) {
		t.Fatal("FocusCell(2,0) failed")
	}
	commit(t, win)
	injectKey(t, win, 13, 0)
	commit(t, win)
	if !ctrl.SetEditValue("bad") {
		t.Fatal("SetEditValue bad failed")
	}
	commit(t, win)
	injectKey(t, win, 13, 0)
	commit(t, win)
	if !ctrl.IsEditing() || ctrl.EditError() != "Invalid value" {
		t.Fatalf("invalid commit state active=%v err=%q", ctrl.IsEditing(), ctrl.EditError())
	}
	if fr, fc := ctrl.EditingCell(); fr != 2 || fc != 0 {
		t.Fatalf("invalid editing cell = %d,%d, want 2,0", fr, fc)
	}
	if !debugVisibleByName(t, win, "dg.edit.editor") || !elementByDebugName(t, win, "dg.edit.editor.input").Focused() {
		t.Fatal("invalid commit did not keep editor visible/focused")
	}
	if got := styleColor(debugNodeByName(t, win, "dg.edit.editor"), "border_color"); got != p.PaletteRedBorder2 {
		t.Fatalf("invalid editor border = %+v, want %+v", got, p.PaletteRedBorder2)
	}
	if len(invalid) != 1 || invalid[0] != "2:0:bad:Invalid value" {
		t.Fatalf("invalid callbacks = %v", invalid)
	}
	if got := debugNodeByName(t, win, "dg.edit.row[2].cell[0].label")["text"]; got != "gamma" {
		t.Fatalf("invalid commit changed cell text to %v", got)
	}
	if !ctrl.SetEditValue("gamma2") || ctrl.EditError() != "" {
		t.Fatalf("SetEditValue valid error=%q", ctrl.EditError())
	}
	commit(t, win)
	if got := styleColor(debugNodeByName(t, win, "dg.edit.editor"), "border_color"); got != p.Stroke2 {
		t.Fatalf("cleared editor border = %+v, want %+v", got, p.Stroke2)
	}
	injectKey(t, win, 13, 0)
	commit(t, win)
	if ctrl.IsEditing() || debugNodeByName(t, win, "dg.edit.row[2].cell[0].label")["text"] != "gamma2" {
		t.Fatal("valid edit did not commit after error clear")
	}

	// Tab commits and moves to the next cell; Shift+Tab commits and moves back.
	if !ctrl.FocusCell(0, 1) {
		t.Fatal("FocusCell(0,1) failed")
	}
	commit(t, win)
	injectKey(t, win, 13, 0)
	commit(t, win)
	if !ctrl.SetEditValue("11") {
		t.Fatal("SetEditValue 11 failed")
	}
	commit(t, win)
	injectKey(t, win, 9, 0)
	commit(t, win)
	if ctrl.IsEditing() {
		t.Fatal("Tab did not commit edit")
	}
	if got := debugNodeByName(t, win, "dg.edit.row[0].cell[1].label")["text"]; got != "11" {
		t.Fatalf("Tab-committed cell text = %v, want 11", got)
	}
	if fr, fc := ctrl.FocusedCell(); fr != 0 || fc != 2 {
		t.Fatalf("Tab focus = %d,%d, want 0,2", fr, fc)
	}
	if !elementByDebugName(t, win, "dg.edit.row[0].cell[2]").Focused() {
		t.Fatal("Tab did not focus next cell")
	}
	if !ctrl.FocusCell(1, 1) {
		t.Fatal("FocusCell(1,1) failed")
	}
	commit(t, win)
	injectKey(t, win, 13, 0)
	commit(t, win)
	if !ctrl.SetEditValue("22") {
		t.Fatal("SetEditValue 22 failed")
	}
	commit(t, win)
	injectKey(t, win, 9, 1) // Shift+Tab
	commit(t, win)
	if ctrl.IsEditing() {
		t.Fatal("Shift+Tab did not commit edit")
	}
	if fr, fc := ctrl.FocusedCell(); fr != 1 || fc != 0 {
		t.Fatalf("Shift+Tab focus = %d,%d, want 1,0", fr, fc)
	}
	if got := debugNodeByName(t, win, "dg.edit.row[1].cell[1].label")["text"]; got != "22" {
		t.Fatalf("Shift+Tab committed cell text = %v, want 22", got)
	}
	// Invalid Tab keeps editor open.
	if !ctrl.FocusCell(0, 0) {
		t.Fatal("FocusCell(0,0) invalid tab failed")
	}
	commit(t, win)
	injectKey(t, win, 13, 0)
	commit(t, win)
	ctrl.SetEditValue("bad")
	commit(t, win)
	injectKey(t, win, 9, 0)
	commit(t, win)
	if !ctrl.IsEditing() || ctrl.EditError() != "Invalid value" {
		t.Fatalf("invalid Tab closed editor active=%v err=%q", ctrl.IsEditing(), ctrl.EditError())
	}
	if fr, fc := ctrl.EditingCell(); fr != 0 || fc != 0 {
		t.Fatalf("invalid Tab editing cell = %d,%d, want 0,0", fr, fc)
	}
	injectKey(t, win, 27, 0)
	commit(t, win)

	// Non-editable column Enter selects/activates rather than editing.
	if !ctrl.FocusCell(0, 2) {
		t.Fatal("FocusCell(0,2) failed")
	}
	commit(t, win)
	injectKey(t, win, 13, 0)
	commit(t, win)
	if ctrl.IsEditing() {
		t.Fatal("non-editable cell started editing")
	}
	if len(events) == 0 || events[len(events)-1] != "activate:0:2" {
		t.Fatalf("non-editable Enter events = %v", events)
	}

	// Controlled ClientEdit(false): commit emits callback but leaves rows
	// untouched; SetRows updates display.
	var controlledEvents []string
	var controlledCtrl *fluent.DataGridController
	kit.DataGrid(col,
		fluent.DataGridColumns(fluent.DataGridColumn{Header: "Name", Width: 140, Editable: true}),
		fluent.DataGridRows([]string{"one"}, []string{"two"}),
		fluent.Width(200),
		fluent.Height(150),
		fluent.DataGridClientEdit(false),
		fluent.DataGridOnCellEditCommit(func(row, col int, value string) {
			controlledEvents = append(controlledEvents, fmt.Sprintf("%d:%d:%s", row, col, value))
		}),
		fluent.DataGridControl(func(c *fluent.DataGridController) { controlledCtrl = c }),
		fluent.DebugName("dg.controlled"),
	)
	if controlledCtrl == nil {
		t.Fatal("controlled controller missing")
	}
	commit(t, win)
	if !controlledCtrl.BeginEdit(0, 0) || !controlledCtrl.SetEditValue("edited") || !controlledCtrl.CommitEdit() {
		t.Fatal("controlled edit commit failed")
	}
	commit(t, win)
	if len(controlledEvents) != 1 || controlledEvents[0] != "0:0:edited" {
		t.Fatalf("controlled commit events = %v", controlledEvents)
	}
	if got := debugNodeByName(t, win, "dg.controlled.row[0].cell[0].label")["text"]; got != "one" {
		t.Fatalf("ClientEdit(false) mutated cell text to %v", got)
	}
	if !controlledCtrl.SetRows([]string{"edited"}, []string{"two"}) {
		t.Fatal("controlled SetRows failed")
	}
	commit(t, win)
	if got := debugNodeByName(t, win, "dg.controlled.row[0].cell[0].label")["text"]; got != "edited" {
		t.Fatalf("controlled SetRows display = %v, want edited", got)
	}

	// CellEditable hook controls per-cell editing; non-editable Enter activates.
	var hookEvents []string
	var hookCtrl *fluent.DataGridController
	kit.DataGrid(col,
		fluent.DataGridColumns(fluent.DataGridColumn{Header: "Name", Width: 140}),
		fluent.DataGridRows([]string{"even0"}, []string{"odd1"}, []string{"even2"}),
		fluent.Width(200),
		fluent.Height(170),
		fluent.DataGridCellEditable(func(row, col int) bool { return row%2 == 0 }),
		fluent.DataGridOnCellEditStart(func(row, col int) { hookEvents = append(hookEvents, fmt.Sprintf("start:%d", row)) }),
		fluent.DataGridOnCellActivate(func(row, col int) { hookEvents = append(hookEvents, fmt.Sprintf("activate:%d", row)) }),
		fluent.DataGridControl(func(c *fluent.DataGridController) { hookCtrl = c }),
		fluent.DebugName("dg.hook"),
	)
	if hookCtrl == nil {
		t.Fatal("hook controller missing")
	}
	commit(t, win)
	if hookCtrl.BeginEdit(1, 0) {
		t.Fatal("CellEditable hook allowed odd row edit")
	}
	if !hookCtrl.FocusCell(1, 0) {
		t.Fatal("hook FocusCell(1,0) failed")
	}
	commit(t, win)
	injectKey(t, win, 13, 0)
	commit(t, win)
	if hookCtrl.IsEditing() {
		t.Fatal("hook non-editable row started editing")
	}
	if len(hookEvents) != 1 || hookEvents[0] != "activate:1" {
		t.Fatalf("hook events = %v, want activate:1", hookEvents)
	}
	if !hookCtrl.BeginEdit(0, 0) || !hookCtrl.IsEditing() {
		t.Fatal("hook even row edit failed")
	}
	commit(t, win)
	if len(hookEvents) != 2 || hookEvents[1] != "start:0" {
		t.Fatalf("hook start events = %v", hookEvents)
	}
	if !hookCtrl.CancelEdit() {
		t.Fatal("hook CancelEdit failed")
	}
	commit(t, win)
}
