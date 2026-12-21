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

func TestDataGridColumnsRowsSelectionKeyboardHeaderResizeA11y(t *testing.T) {
	app := newTestApp(t, 900, 620)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 900, 620)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))

	var selections [][2]int
	var headerClicks []int
	var resizes [][2]float32
	var activations [][2]int
	var ctrl *fluent.DataGridController
	rows := [][]string{
		{"a-very-long-file-name-that-should-truncate-with-ellipsis.txt", "12 KB", "This is a long wrapped note that spans several lines inside the notes column for row one.", "Ready"},
		{"beta.txt", "48 KB", "Short note", "Ready"},
		{"gamma.txt", "1 MB", "Another note", "Pending"},
		{"delta.txt", "2 KB", "Final note", "Ready"},
	}
	grid := kit.DataGrid(col,
		fluent.DataGridColumns(
			fluent.DataGridColumn{ID: "name", Header: "Name", Width: 160, MinWidth: 80, MaxWidth: 240, Sortable: true, Resizable: true},
			fluent.DataGridColumn{ID: "size", Header: "Size", Width: 90, Align: wenyi.AlignEnd, Sortable: true},
			fluent.DataGridColumn{ID: "notes", Header: "Notes", Width: 140, MinWidth: 80, MaxWidth: 200, Wrap: true, Resizable: true},
			fluent.DataGridColumn{ID: "status", Header: "Status", Width: 100, Align: wenyi.AlignCenter},
		),
		fluent.DataGridRows(rows...),
		fluent.DataGridLabel("Files grid"),
		fluent.Width(600),
		fluent.Height(260),
		fluent.DataGridOnSelectionChange(func(row, col int) { selections = append(selections, [2]int{row, col}) }),
		fluent.DataGridOnHeaderClick(func(col int) { headerClicks = append(headerClicks, col) }),
		fluent.DataGridOnColumnResize(func(col int, width float32) { resizes = append(resizes, [2]float32{float32(col), width}) }),
		fluent.DataGridOnCellActivate(func(row, col int) { activations = append(activations, [2]int{row, col}) }),
		fluent.DataGridControl(func(c *fluent.DataGridController) { ctrl = c }),
		fluent.DebugName("dg.main"),
	)
	if ctrl == nil {
		t.Fatal("DataGridControl did not receive a controller")
	}
	commit(t, win)
	if grid.Err() != nil {
		t.Fatalf("DataGrid error: %v", grid.Err())
	}
	if got := layoutOf(t, grid); got.W != 600 || got.H != 260 {
		t.Fatalf("DataGrid rect = %+v, want 600x260", got)
	}
	if info, _ := grid.A11y(); info.Role != wenyi.A11yRoleList || info.Name != "Files grid" {
		t.Fatalf("DataGrid a11y = %+v, want List/Files grid", info)
	}
	if ctrl.RowCount() != 4 || ctrl.ColumnCount() != 4 || ctrl.SelectedRow() != -1 || ctrl.SelectedCol() != -1 {
		t.Fatalf("initial controller rows=%d cols=%d sel=%d/%d", ctrl.RowCount(), ctrl.ColumnCount(), ctrl.SelectedRow(), ctrl.SelectedCol())
	}
	for _, name := range []string{
		"dg.main.header", "dg.main.header.cell[0]", "dg.main.header.cell[0].content",
		"dg.main.header.cell[0].label", "dg.main.header.cell[0].resize",
		"dg.main.header.cell[1]", "dg.main.header.cell[1].label",
		"dg.main.scroll", "dg.main.content", "dg.main.spacer.top", "dg.main.rows",
		"dg.main.spacer.bottom", "dg.main.empty", "dg.main.empty.text",
		"dg.main.loading", "dg.main.loading.content", "dg.main.loading.spinner", "dg.main.loading.text",
		"dg.main.row[0]", "dg.main.row[0].cell[0]", "dg.main.row[0].cell[0].content",
		"dg.main.row[0].cell[0].label", "dg.main.row[0].cell[1]", "dg.main.row[0].cell[2]",
		"dg.main.row[1]", "dg.main.row[1].cell[0]",
	} {
		if !hasDebugName(t, win, name) {
			t.Errorf("missing debug name %q", name)
		}
	}
	// Header geometry: 36px high inside the 1px root border, column widths and
	// offsets stable.
	headerRect := layoutOf(t, elementByDebugName(t, win, "dg.main.header"))
	if headerRect.H != 36 || headerRect.W != 598 {
		t.Fatalf("header rect = %+v, want 598x36", headerRect)
	}
	for c, wantW := range []float32{160, 90, 140, 100} {
		cell := elementByDebugName(t, win, fmt.Sprintf("dg.main.header.cell[%d]", c))
		rect := layoutOf(t, cell)
		if rect.W != wantW || rect.H != 36 {
			t.Errorf("header cell[%d] = %+v, want width %v height 36", c, rect, wantW)
		}
	}
	if !debugVisibleByName(t, win, "dg.main.header.cell[0].resize") || debugVisibleByName(t, win, "dg.main.header.cell[1].resize") {
		t.Fatal("header resize handles visibility wrong")
	}
	if debugVisibleByName(t, win, "dg.main.empty") || debugVisibleByName(t, win, "dg.main.loading") {
		t.Fatal("empty/loading states visible with rows")
	}
	// Variable row height from wrapped Notes cell; other rows keep base 32.
	row0 := elementByDebugName(t, win, "dg.main.row[0]")
	row1 := elementByDebugName(t, win, "dg.main.row[1]")
	row0Rect := layoutOf(t, row0)
	row1Rect := layoutOf(t, row1)
	if row0Rect.H <= 32 {
		t.Fatalf("wrapped row0 height = %v, want > 32", row0Rect.H)
	}
	if row1Rect.H != 32 {
		t.Fatalf("non-wrapped row1 height = %v, want 32", row1Rect.H)
	}
	if got := layoutOf(t, elementByDebugName(t, win, "dg.main.row[0].cell[2]")).H; got != row0Rect.H {
		t.Fatalf("row0 wrapped cell height = %v, want row height %v", got, row0Rect.H)
	}
	noteLabel := debugNodeByName(t, win, "dg.main.row[0].cell[2].label")
	if got := nodeLayout(noteLabel).H; got <= 20 {
		t.Fatalf("wrapped Notes label height = %v, want > 20", got)
	}
	noteTS, _ := noteLabel["text_style"].(map[string]any)
	if noteTS == nil || noteTS["wrap"] != float64(1) {
		t.Fatalf("Notes label wrap = %v, want 1", noteTS)
	}
	nameLabel := debugNodeByName(t, win, "dg.main.row[0].cell[0].label")
	nameTS, _ := nameLabel["text_style"].(map[string]any)
	if nameTS == nil || nameTS["wrap"] != float64(0) {
		t.Fatalf("Name label wrap = %v, want ellipsis wrap 0", nameTS)
	}
	if got := nodeLayout(nameLabel).W; got > 160-2*8-2+0.5 {
		t.Fatalf("truncated Name label width = %v exceeds cell content width", got)
	}
	// Alignment: Size end -> right text align; Status center -> center.
	sizeTS, _ := debugNodeByName(t, win, "dg.main.row[0].cell[1].label")["text_style"].(map[string]any)
	if sizeTS == nil || sizeTS["align"] != float64(wenyi.TextAlignRight) {
		t.Fatalf("Size cell align = %v, want right %v", sizeTS, wenyi.TextAlignRight)
	}
	statusTS, _ := debugNodeByName(t, win, "dg.main.row[0].cell[3].label")["text_style"].(map[string]any)
	if statusTS == nil || statusTS["align"] != float64(wenyi.TextAlignCenter) {
		t.Fatalf("Status cell align = %v, want center %v", statusTS, wenyi.TextAlignCenter)
	}
	// Header/cell a11y fallback roles and roving focusability.
	if info, _ := elementByDebugName(t, win, "dg.main.header.cell[0]").A11y(); info.Role != wenyi.A11yRoleButton ||
		info.Name != "Name" || info.Description != "Column header" {
		t.Fatalf("header cell0 a11y = %+v, want Button/Name/Column header", info)
	}
	cell00 := elementByDebugName(t, win, "dg.main.row[0].cell[0]")
	if info, _ := cell00.A11y(); info.Role != wenyi.A11yRoleListItem || info.Name != rows[0][0] ||
		info.Description != "Row 1, Column 1" || info.Flags&wenyi.A11yFlagSelected != 0 || info.ValueNow != 0 {
		t.Fatalf("cell00 a11y = %+v", info)
	}
	if !cell00.Focusable() || elementByDebugName(t, win, "dg.main.row[0].cell[1]").Focusable() ||
		elementByDebugName(t, win, "dg.main.row[1].cell[0]").Focusable() {
		t.Fatal("initial roving focusable cell is not only cell 0,0")
	}
	for c := 0; c < 4; c++ {
		if !elementByDebugName(t, win, fmt.Sprintf("dg.main.header.cell[%d]", c)).Focusable() {
			t.Errorf("header cell[%d] not focusable", c)
		}
	}

	// Row selection via pointer: row1 clicked at col1; selection callback row mode
	// reports col -1; all cells in row1 show selected state/a11y.
	cell11 := layoutOf(t, elementByDebugName(t, win, "dg.main.row[1].cell[1]"))
	pointerClick(t, win, cell11)
	commit(t, win)
	if ctrl.SelectedRow() != 1 || ctrl.SelectedCol() != -1 || len(selections) != 1 || selections[0] != [2]int{1, -1} {
		t.Fatalf("pointer row select selected=%d/%d callbacks=%v", ctrl.SelectedRow(), ctrl.SelectedCol(), selections)
	}
	if fr, fc := ctrl.FocusedCell(); fr != 1 || fc != 1 {
		t.Fatalf("focused cell after click = %d,%d, want 1,1", fr, fc)
	}
	if got := styleColor(debugNodeByName(t, win, "dg.main.row[1].cell[0]"), "background"); got != p.SubtleBackgroundSelected {
		t.Fatalf("selected row cell background = %+v, want %+v", got, p.SubtleBackgroundSelected)
	}
	if got := styleColor(debugNodeByName(t, win, "dg.main.row[0].cell[0]"), "background"); got == p.SubtleBackgroundSelected {
		t.Fatal("unselected row0 cell has selected background")
	}
	if info, _ := elementByDebugName(t, win, "dg.main.row[1].cell[0]").A11y(); info.Flags&wenyi.A11yFlagSelected == 0 || info.ValueNow != 1 {
		t.Fatalf("selected row cell a11y = %+v, want Selected/1", info)
	}

	// Keyboard grid navigation: Down selects next row, Right/Left move focus
	// column without changing row selection, Home/End jump columns, Enter
	// activates and emits OnCellActivate.
	if !ctrl.FocusCell(0, 0) {
		t.Fatal("FocusCell(0,0) failed")
	}
	commit(t, win)
	if !elementByDebugName(t, win, "dg.main.row[0].cell[0]").Focused() {
		t.Fatal("FocusCell did not focus cell 0,0")
	}
	injectKey(t, win, 40, 0) // Down -> row1 col0
	commit(t, win)
	if fr, fc := ctrl.FocusedCell(); fr != 1 || fc != 0 || ctrl.SelectedRow() != 1 {
		t.Fatalf("Down focus=%d,%d selected=%d", fr, fc, ctrl.SelectedRow())
	}
	if len(selections) != 1 || selections[0] != [2]int{1, -1} {
		t.Fatalf("selections after Down = %v, want [[1 -1]]", selections)
	}
	injectKey(t, win, 39, 0) // Right -> row1 col1
	commit(t, win)
	if fr, fc := ctrl.FocusedCell(); fr != 1 || fc != 1 || ctrl.SelectedRow() != 1 || len(selections) != 1 {
		t.Fatalf("Right focus=%d,%d selected=%d callbacks=%v", fr, fc, ctrl.SelectedRow(), selections)
	}
	injectKey(t, win, 35, 0) // End -> col3
	commit(t, win)
	if _, fc := ctrl.FocusedCell(); fc != 3 {
		t.Fatalf("End focused col = %d, want 3", fc)
	}
	injectKey(t, win, 36, 0) // Home -> col0
	commit(t, win)
	if _, fc := ctrl.FocusedCell(); fc != 0 {
		t.Fatalf("Home focused col = %d, want 0", fc)
	}
	injectKey(t, win, 38, 0) // Up -> row0 col0
	commit(t, win)
	if fr, fc := ctrl.FocusedCell(); fr != 0 || fc != 0 || ctrl.SelectedRow() != 0 {
		t.Fatalf("Up focus=%d,%d selected=%d", fr, fc, ctrl.SelectedRow())
	}
	if len(selections) != 2 || selections[1] != [2]int{0, -1} {
		t.Fatalf("selections after Up = %v, want second [0 -1]", selections)
	}
	injectKey(t, win, 39, 0)
	injectKey(t, win, 39, 0)
	commit(t, win)
	if _, fc := ctrl.FocusedCell(); fc != 2 {
		t.Fatalf("Right x2 focused col = %d, want 2", fc)
	}
	injectKey(t, win, 13, 0) // Enter activates cell 0,2
	commit(t, win)
	if len(activations) != 1 || activations[0] != [2]int{0, 2} {
		t.Fatalf("Enter activations = %v, want [[0 2]]", activations)
	}
	if ctrl.SelectedRow() != 0 || len(selections) != 2 {
		t.Fatalf("Enter selection selected=%d callbacks=%v", ctrl.SelectedRow(), selections)
	}

	// Sorting-ready headers: Enter on focused sortable header and pointer click
	// emit OnHeaderClick; non-sortable Status header ignores activation.
	header0 := elementByDebugName(t, win, "dg.main.header.cell[0]")
	if err := header0.Focus(); err != nil {
		t.Fatalf("header0.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 13, 0)
	commit(t, win)
	if len(headerClicks) != 1 || headerClicks[0] != 0 {
		t.Fatalf("header Enter clicks = %v, want [0]", headerClicks)
	}
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "dg.main.header.cell[1]")))
	commit(t, win)
	if len(headerClicks) != 2 || headerClicks[1] != 1 {
		t.Fatalf("header pointer clicks = %v, want [0 1]", headerClicks)
	}
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "dg.main.header.cell[3]")))
	commit(t, win)
	if len(headerClicks) != 2 {
		t.Fatalf("non-sortable header emitted click: %v", headerClicks)
	}

	// Pointer column resize within bounds; selection is preserved and widths
	// reflow headers/cells. Controller SetColumnWidth clamps min/max.
	beforeSelCount := len(selections)
	beforeRow0H := layoutOf(t, elementByDebugName(t, win, "dg.main.row[0]")).H
	nameHeader := layoutOf(t, elementByDebugName(t, win, "dg.main.header.cell[0]"))
	px := nameHeader.X + nameHeader.W - 2
	py := nameHeader.Y + nameHeader.H/2
	injectPointerEvent(t, win, wenyi.PointerDown, px, py, wenyi.PointerButtonLeft)
	injectPointerEvent(t, win, wenyi.PointerMove, px+50, py, wenyi.PointerButtonLeft)
	commit(t, win)
	injectPointerEvent(t, win, wenyi.PointerUp, px+50, py, wenyi.PointerButtonLeft)
	commit(t, win)
	if got := ctrl.ColumnWidth(0); got != 210 {
		t.Fatalf("resized Name width = %v, want 210", got)
	}
	if len(resizes) == 0 || resizes[len(resizes)-1] != [2]float32{0, 210} {
		t.Fatalf("resize callbacks = %v, want last [0 210]", resizes)
	}
	if got := layoutOf(t, elementByDebugName(t, win, "dg.main.header.cell[0]")).W; got != 210 {
		t.Fatalf("header cell0 width after resize = %v, want 210", got)
	}
	if got := layoutOf(t, elementByDebugName(t, win, "dg.main.header.cell[1]")).X - headerRect.X; got != 210 {
		t.Fatalf("header cell1 relative X after resize = %v, want 210", got)
	}
	if ctrl.SelectedRow() != 1 || ctrl.SelectedCol() != -1 || len(selections) != beforeSelCount {
		t.Fatalf("resize changed selection: row=%d col=%d callbacks=%v", ctrl.SelectedRow(), ctrl.SelectedCol(), selections)
	}
	// Controller clamps to min/max; resizing wrapped Notes narrower grows row0.
	if !ctrl.SetColumnWidth(0, 10) || ctrl.ColumnWidth(0) != 80 {
		t.Fatalf("clamped min width = %v, want 80", ctrl.ColumnWidth(0))
	}
	if !ctrl.SetColumnWidth(0, 999) || ctrl.ColumnWidth(0) != 240 {
		t.Fatalf("clamped max width = %v, want 240", ctrl.ColumnWidth(0))
	}
	if ctrl.SetColumnWidth(99, 100) || ctrl.SetColumnWidth(0, float32(math.NaN())) {
		t.Fatal("invalid SetColumnWidth returned true")
	}
	if !ctrl.SetColumnWidth(2, 80) {
		t.Fatal("SetColumnWidth Notes failed")
	}
	commit(t, win)
	afterRow0H := layoutOf(t, elementByDebugName(t, win, "dg.main.row[0]")).H
	if afterRow0H < beforeRow0H {
		t.Fatalf("narrower wrapped Notes column did not grow row0: %v -> %v", beforeRow0H, afterRow0H)
	}
	if ctrl.ColumnWidth(2) != 80 {
		t.Fatalf("Notes width = %v, want 80", ctrl.ColumnWidth(2))
	}
}

func TestDataGridEmptyLoadingCellSelectionAndVariableRows(t *testing.T) {
	app := newTestApp(t, 760, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 520)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))

	var ctrl *fluent.DataGridController
	emptyGrid := kit.DataGrid(col,
		fluent.DataGridColumns(
			fluent.DataGridColumn{Header: "A", Width: 140},
			fluent.DataGridColumn{Header: "B", Width: 80, Align: wenyi.AlignEnd},
		),
		fluent.DataGridEmptyText("Nothing here"),
		fluent.DataGridLoadingText("Fetching rows"),
		fluent.DataGridLoading(true),
		fluent.Width(320),
		fluent.Height(180),
		fluent.DataGridControl(func(c *fluent.DataGridController) { ctrl = c }),
		fluent.DebugName("dg.state"),
	)
	if ctrl == nil {
		t.Fatal("state controller missing")
	}
	commit(t, win)
	if emptyGrid.Err() != nil {
		t.Fatalf("state DataGrid error: %v", emptyGrid.Err())
	}
	if !ctrl.Loading() || ctrl.RowCount() != 0 || ctrl.RenderedRowCount() != 0 {
		t.Fatalf("loading state loading=%v rows=%d rendered=%d", ctrl.Loading(), ctrl.RowCount(), ctrl.RenderedRowCount())
	}
	if !debugVisibleByName(t, win, "dg.state.loading") || debugVisibleByName(t, win, "dg.state.empty") ||
		debugVisibleByName(t, win, "dg.state.rows") {
		t.Fatal("loading/empty/rows visibility wrong while loading")
	}
	if got := debugNodeByName(t, win, "dg.state.loading.text")["text"]; got != "Fetching rows" {
		t.Fatalf("loading text = %v, want Fetching rows", got)
	}
	if !hasDebugName(t, win, "dg.state.loading.spinner") {
		t.Fatal("loading spinner missing")
	}
	if info, _ := elementByDebugName(t, win, "dg.state.loading").A11y(); info.Role != wenyi.A11yRoleStatus || info.Name != "Fetching rows" {
		t.Fatalf("loading a11y = %+v", info)
	}
	ctrl.SetLoading(false)
	commit(t, win)
	if ctrl.Loading() || !debugVisibleByName(t, win, "dg.state.empty") || debugVisibleByName(t, win, "dg.state.loading") {
		t.Fatal("empty state not shown after loading cleared")
	}
	if got := debugNodeByName(t, win, "dg.state.empty.text")["text"]; got != "Nothing here" {
		t.Fatalf("empty text = %v, want Nothing here", got)
	}
	if info, _ := elementByDebugName(t, win, "dg.state.empty").A11y(); info.Role != wenyi.A11yRoleStatus || info.Name != "Nothing here" {
		t.Fatalf("empty a11y = %+v", info)
	}
	if ctrl.SelectRow(0) || ctrl.SelectCell(0, 0) {
		t.Fatal("empty grid allowed selection")
	}

	// Cell selection mode with variable wrapped row heights and loading toggle
	// preserving selection.
	var cellSelections [][2]int
	var cellCtrl *fluent.DataGridController
	cellGrid := kit.DataGrid(col,
		fluent.DataGridColumns(
			fluent.DataGridColumn{Header: "Name", Width: 120, Wrap: true},
			fluent.DataGridColumn{Header: "Value", Width: 90, Align: wenyi.AlignEnd},
			fluent.DataGridColumn{Header: "Flag", Width: 70, Align: wenyi.AlignCenter},
		),
		fluent.DataGridRows(
			[]string{"short", "1", "yes"},
			[]string{"This is a much longer wrapped cell value that will need multiple lines in the grid", "2", "no"},
			[]string{"third", "3", "yes"},
		),
		fluent.Width(320),
		fluent.Height(200),
		fluent.DataGridSelectionCell,
		fluent.DataGridSelectedCell(0, 1),
		fluent.DataGridOnSelectionChange(func(row, col int) { cellSelections = append(cellSelections, [2]int{row, col}) }),
		fluent.DataGridControl(func(c *fluent.DataGridController) { cellCtrl = c }),
		fluent.DebugName("dg.cell"),
	)
	commit(t, win)
	if cellGrid.Err() != nil || cellCtrl == nil {
		t.Fatalf("cell grid err=%v ctrl=%v", cellGrid.Err(), cellCtrl)
	}
	if cellCtrl.SelectedRow() != 0 || cellCtrl.SelectedCol() != 1 {
		t.Fatalf("initial cell selection = %d/%d, want 0/1", cellCtrl.SelectedRow(), cellCtrl.SelectedCol())
	}
	if fr, fc := cellCtrl.FocusedCell(); fr != 0 || fc != 1 {
		t.Fatalf("initial focused cell = %d,%d, want 0,1", fr, fc)
	}
	if got := layoutOf(t, elementByDebugName(t, win, "dg.cell.row[0]")).H; got != 32 {
		t.Fatalf("short row height = %v, want 32", got)
	}
	longRowH := layoutOf(t, elementByDebugName(t, win, "dg.cell.row[1]")).H
	if longRowH <= 32 {
		t.Fatalf("wrapped long row height = %v, want > 32", longRowH)
	}
	if got := layoutOf(t, elementByDebugName(t, win, "dg.cell.row[1].cell[0].label")).H; got <= 20 {
		t.Fatalf("wrapped long label height = %v, want > 20", got)
	}
	if got := styleColor(debugNodeByName(t, win, "dg.cell.row[0].cell[1]"), "background"); got != p.SubtleBackgroundSelected {
		t.Fatalf("selected cell background = %+v, want %+v", got, p.SubtleBackgroundSelected)
	}
	if got := styleColor(debugNodeByName(t, win, "dg.cell.row[0].cell[0]"), "background"); got == p.SubtleBackgroundSelected {
		t.Fatal("cell mode selected unselected cell0")
	}
	if info, _ := elementByDebugName(t, win, "dg.cell.row[0].cell[1]").A11y(); info.Flags&wenyi.A11yFlagSelected == 0 || info.ValueNow != 1 {
		t.Fatalf("selected cell a11y = %+v, want Selected/1", info)
	}
	if info, _ := elementByDebugName(t, win, "dg.cell.row[0].cell[0]").A11y(); info.Flags&wenyi.A11yFlagSelected != 0 || info.ValueNow != 0 {
		t.Fatalf("unselected cell a11y = %+v, want unselected/0", info)
	}
	// Click cell 1,2 and move with arrows in cell mode; selection follows focus.
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "dg.cell.row[1].cell[2]")))
	commit(t, win)
	if cellCtrl.SelectedRow() != 1 || cellCtrl.SelectedCol() != 2 || len(cellSelections) != 1 || cellSelections[0] != [2]int{1, 2} {
		t.Fatalf("cell click selected=%d/%d callbacks=%v", cellCtrl.SelectedRow(), cellCtrl.SelectedCol(), cellSelections)
	}
	injectKey(t, win, 37, 0) // Left -> cell 1,1
	commit(t, win)
	if cellCtrl.SelectedRow() != 1 || cellCtrl.SelectedCol() != 1 || len(cellSelections) != 2 || cellSelections[1] != [2]int{1, 1} {
		t.Fatalf("cell Left selected=%d/%d callbacks=%v", cellCtrl.SelectedRow(), cellCtrl.SelectedCol(), cellSelections)
	}
	injectKey(t, win, 38, 0) // Up -> cell 0,1
	commit(t, win)
	if cellCtrl.SelectedRow() != 0 || cellCtrl.SelectedCol() != 1 {
		t.Fatalf("cell Up selected=%d/%d", cellCtrl.SelectedRow(), cellCtrl.SelectedCol())
	}
	injectKey(t, win, 36, 0) // Home -> col0
	commit(t, win)
	if cellCtrl.SelectedCol() != 0 {
		t.Fatalf("cell Home selected col=%d", cellCtrl.SelectedCol())
	}
	injectKey(t, win, 35, 0) // End -> col2
	commit(t, win)
	if cellCtrl.SelectedCol() != 2 {
		t.Fatalf("cell End selected col=%d", cellCtrl.SelectedCol())
	}
	injectKey(t, win, 32, 0) // Space selects focused cell (already selected)
	commit(t, win)
	if !cellCtrl.ClearSelection() || cellCtrl.SelectedRow() != -1 || cellCtrl.SelectedCol() != -1 {
		t.Fatalf("ClearSelection sel=%d/%d", cellCtrl.SelectedRow(), cellCtrl.SelectedCol())
	}
	last := cellSelections[len(cellSelections)-1]
	if last != [2]int{-1, -1} {
		t.Fatalf("ClearSelection callback = %v, want [-1 -1]", last)
	}
	if cellCtrl.ClearSelection() {
		t.Fatal("second ClearSelection returned true")
	}
	if cellCtrl.SelectCell(2, 1) == false {
		t.Fatal("SelectCell(2,1) failed")
	}
	commit(t, win)
	if cellCtrl.SelectedRow() != 2 || cellCtrl.SelectedCol() != 1 {
		t.Fatalf("SelectCell(2,1) selected=%d/%d", cellCtrl.SelectedRow(), cellCtrl.SelectedCol())
	}
	// Loading toggle preserves selection and restores it visually.
	cellCtrl.SetLoading(true)
	commit(t, win)
	if !debugVisibleByName(t, win, "dg.cell.loading") || debugVisibleByName(t, win, "dg.cell.rows") {
		t.Fatal("cell grid loading state did not replace rows")
	}
	if cellCtrl.SelectedRow() != 2 || cellCtrl.SelectedCol() != 1 {
		t.Fatalf("loading cleared selection: %d/%d", cellCtrl.SelectedRow(), cellCtrl.SelectedCol())
	}
	cellCtrl.SetLoading(false)
	commit(t, win)
	if !debugVisibleByName(t, win, "dg.cell.rows") || debugVisibleByName(t, win, "dg.cell.loading") {
		t.Fatal("cell grid rows did not return after loading")
	}
	if cellCtrl.SelectedRow() != 2 || cellCtrl.SelectedCol() != 1 {
		t.Fatalf("selection after loading toggle = %d/%d", cellCtrl.SelectedRow(), cellCtrl.SelectedCol())
	}
	if got := styleColor(debugNodeByName(t, win, "dg.cell.row[2].cell[1]"), "background"); got != p.SubtleBackgroundSelected {
		t.Fatalf("selection fill lost after loading toggle = %+v", got)
	}
}

func TestDataGridVirtualizationScrollingCompactAndRegistry(t *testing.T) {
	app := newTestApp(t, 860, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 860, 520)
	root := resetRoot(t, win, p.Background2)

	const totalRows = 2000
	rows := make([][]string, totalRows)
	for r := 0; r < totalRows; r++ {
		rows[r] = []string{fmt.Sprintf("R%dC0", r), fmt.Sprintf("R%dC1", r), fmt.Sprintf("R%dC2", r), fmt.Sprintf("R%dC3", r)}
	}
	var ctrl *fluent.DataGridController
	grid := kit.DataGrid(root,
		fluent.DataGridColumns(
			fluent.DataGridColumn{Header: "A", Width: 120},
			fluent.DataGridColumn{Header: "B", Width: 120},
			fluent.DataGridColumn{Header: "C", Width: 120},
			fluent.DataGridColumn{Header: "D", Width: 120},
		),
		fluent.DataGridRows(rows...),
		fluent.Width(520),
		fluent.Height(160),
		fluent.DataGridControl(func(c *fluent.DataGridController) { ctrl = c }),
		fluent.DebugName("dg.virt"),
	)
	if ctrl == nil {
		t.Fatal("virtual controller missing")
	}
	commit(t, win)
	if grid.Err() != nil {
		t.Fatalf("DataGrid error: %v", grid.Err())
	}
	if ctrl.RowCount() != totalRows || ctrl.ColumnCount() != 4 {
		t.Fatalf("virtual counts rows=%d cols=%d", ctrl.RowCount(), ctrl.ColumnCount())
	}
	if ctrl.RenderedRowCount() == 0 || ctrl.RenderedRowCount() > 12 {
		t.Fatalf("rendered row slots = %d, want bounded 1..12", ctrl.RenderedRowCount())
	}
	tree := readTree(t, win)
	rowSlots := 0
	cellNodes := 0
	for _, n := range tree.Nodes {
		name, _ := n["debug_name"].(string)
		if strings.HasPrefix(name, "dg.virt.row[") && !strings.Contains(strings.TrimPrefix(name, "dg.virt.row["), "].") {
			rowSlots++
		}
		if strings.HasPrefix(name, "dg.virt.row[") {
			if idx := strings.Index(name, ".cell["); idx >= 0 {
				rest := name[idx+len(".cell["):]
				if closeIdx := strings.Index(rest, "]"); closeIdx >= 0 && closeIdx == len(rest)-1 {
					cellNodes++
				}
			}
		}
	}
	if rowSlots == 0 || rowSlots > 12 {
		t.Fatalf("virtual row slots in tree = %d, want <= 12", rowSlots)
	}
	if cellNodes == 0 || cellNodes > rowSlots*4 {
		t.Fatalf("materialized cell nodes = %d, want <= %d", cellNodes, rowSlots*4)
	}
	if tree.findTextNode("R0C0") == nil || tree.findTextNode("R100C0") != nil {
		t.Fatalf("initial virtual window wrong: R0C0=%v R100C0=%v",
			tree.findTextNode("R0C0") != nil, tree.findTextNode("R100C0") != nil)
	}
	scroll := elementByDebugName(t, win, "dg.virt.scroll")
	if scroll.MaxOffset() <= 0 {
		t.Fatalf("virtual scroll MaxOffset = %v, want > 0", scroll.MaxOffset())
	}
	if !ctrl.ScrollToCell(1000, 2) {
		t.Fatal("ScrollToCell(1000,2) failed")
	}
	commit(t, win)
	if scroll.Offset() <= 0 {
		t.Fatalf("scroll offset after ScrollToCell = %v", scroll.Offset())
	}
	tree = readTree(t, win)
	if tree.findTextNode("R1000C2") == nil || tree.findTextNode("R0C0") != nil {
		t.Fatalf("scrolled window wrong: R1000C2=%v R0C0=%v",
			tree.findTextNode("R1000C2") != nil, tree.findTextNode("R0C0") != nil)
	}
	if !ctrl.FocusCell(1500, 1) {
		t.Fatal("FocusCell(1500,1) failed")
	}
	commit(t, win)
	if fr, fc := ctrl.FocusedCell(); fr != 1500 || fc != 1 {
		t.Fatalf("focused cell = %d,%d, want 1500,1", fr, fc)
	}
	tree = readTree(t, win)
	if tree.findTextNode("R1500C1") == nil {
		t.Fatal("focused virtual cell R1500C1 not rendered")
	}
	if ctrl.RenderedRowCount() > 12 {
		t.Fatalf("virtual pool grew to %d rows", ctrl.RenderedRowCount())
	}
	if err := scroll.ScrollTo(3200); err != nil {
		t.Fatalf("native ScrollTo: %v", err)
	}
	commit(t, win)
	tree = readTree(t, win)
	if tree.findTextNode("R100C0") == nil {
		t.Fatal("native scroll did not render row 100")
	}

	// Compact density geometry.
	app2 := newTestApp(t, 700, 420)
	compactKit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	if err := app2.Use(compactKit); err != nil {
		t.Fatal(err)
	}
	p2 := compactKit.Palette()
	win2 := newTestWindow(t, app2, 700, 420)
	root2 := resetRoot(t, win2, p2.Background2)
	compactKit.DataGrid(root2,
		fluent.DataGridColumns(
			fluent.DataGridColumn{Header: "Name"},
			fluent.DataGridColumn{Header: "Value", Align: wenyi.AlignEnd},
		),
		fluent.DataGridRows([]string{"one", "1"}, []string{"two", "2"}),
		fluent.Height(140),
		fluent.DebugName("dg.compact"),
	)
	commit(t, win2)
	if got := layoutOf(t, elementByDebugName(t, win2, "dg.compact.header")).H; got != 32 {
		t.Fatalf("compact header height = %v, want 32", got)
	}
	if got := layoutOf(t, elementByDebugName(t, win2, "dg.compact.row[0]")).H; got != 28 {
		t.Fatalf("compact row height = %v, want 28", got)
	}
	if got := layoutOf(t, elementByDebugName(t, win2, "dg.compact.header.cell[0]")).W; got != 120 {
		t.Fatalf("compact default column width = %v, want 120", got)
	}
	comfortable := fluent.WinUIMetrics().DataGrid
	compact := fluent.CompactMetrics().DataGrid
	if compact.RowHeight >= comfortable.RowHeight || compact.HeaderHeight >= comfortable.HeaderHeight ||
		compact.DefaultColumnWidth >= comfortable.DefaultColumnWidth || compact.MinColumnWidth >= comfortable.MinColumnWidth ||
		compact.CellPaddingH >= comfortable.CellPaddingH || compact.CellPaddingV >= comfortable.CellPaddingV ||
		compact.DefaultHeight >= comfortable.DefaultHeight {
		t.Fatalf("compact DataGrid metrics not smaller: compact=%+v comfortable=%+v", compact, comfortable)
	}

	// Registry value/pointer/nil options and deterministic debug names.
	reg, err := app.CreateComponent("fluent.datagrid", root, fluent.DataGridProps{
		Columns: []fluent.DataGridColumn{
			{Header: "Name", Width: 160, Sortable: true, Resizable: true},
			{Header: "Value", Width: 80, Align: wenyi.AlignEnd},
		},
		Rows:      [][]string{{"alpha", "1"}, {"beta", "2"}},
		Height:    140,
		DebugName: "registry.grid",
	})
	if err != nil {
		t.Fatalf("CreateComponent datagrid: %v", err)
	}
	if got := reg.DebugName(); got != "registry.grid" {
		t.Fatalf("registry DataGrid DebugName = %q", got)
	}
	regPtr, err := app.CreateComponent("fluent.datagrid", root, &fluent.DataGridProps{
		Columns: []fluent.DataGridColumn{{Header: "A"}},
		Rows:    [][]string{{"a"}},
		Height:  100,
	})
	if err != nil {
		t.Fatalf("CreateComponent datagrid pointer: %v", err)
	}
	if got := regPtr.DebugName(); got != "fluent.datagrid" {
		t.Fatalf("pointer DataGrid DebugName = %q, want fluent.datagrid", got)
	}
	if _, err := app.CreateComponent("fluent.datagrid", root, nil); err != nil {
		t.Fatalf("CreateComponent datagrid nil: %v", err)
	}
	commit(t, win)
	requireDebugNames(t, readTree(t, win),
		"registry.grid", "registry.grid.header", "registry.grid.header.cell[0]",
		"registry.grid.header.cell[0].label", "registry.grid.header.cell[0].resize",
		"registry.grid.scroll", "registry.grid.content", "registry.grid.spacer.top",
		"registry.grid.rows", "registry.grid.spacer.bottom", "registry.grid.row[0]",
		"registry.grid.row[0].cell[0]", "registry.grid.row[0].cell[0].label",
		"registry.grid.empty", "registry.grid.loading", "fluent.datagrid",
	)
}
