// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"fmt"
	"math"
	"sort"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// DataGridColumn describes one read-only DataGrid column. Width defaults to
// the DataGridMetrics default column width and is clamped to MinWidth/MaxWidth
// (default MinWidth from metrics, unlimited MaxWidth when zero). Wrap enables
// multi-line cells and grows affected row heights; otherwise cell text is
// single-line with ellipsis truncation. Sortable marks a sorting-ready header
// that activates OnHeaderClick; Resizable enables the pointer resize handle.
type DataGridColumn struct {
	ID          string
	Header      string
	Width       float32
	MinWidth    float32
	MaxWidth    float32
	Align       wenyi.Align
	HeaderAlign wenyi.Align
	Wrap        bool
	Sortable    bool
	Resizable   bool
}

// DataGridSelectionMode selects row, cell or no selection behavior.
type DataGridSelectionMode string

const (
	DataGridSelectionNone DataGridSelectionMode = "none"
	DataGridSelectionRow  DataGridSelectionMode = "row"
	DataGridSelectionCell DataGridSelectionMode = "cell"
)

func (m DataGridSelectionMode) applyDataGrid(p *DataGridProps) {
	p.SelectionMode = m
}

func normalizeDataGridSelectionMode(mode DataGridSelectionMode) DataGridSelectionMode {
	switch mode {
	case DataGridSelectionNone, DataGridSelectionRow, DataGridSelectionCell:
		return mode
	default:
		return DataGridSelectionRow
	}
}

// DataGridProps configures k.DataGrid and the registered
// "<namespace>.datagrid" factory.
type DataGridProps struct {
	Columns           []DataGridColumn
	Rows              [][]string
	Label             string
	SelectionMode     DataGridSelectionMode
	SelectedRow       int
	selectedRowSet    bool
	SelectedCol       int
	selectedColSet    bool
	RowHeight         float32
	HeaderHeight      float32
	Width             float32
	Height            float32
	MinWidth          float32
	MaxWidth          float32
	MinHeight         float32
	MaxHeight         float32
	Grow              bool
	Loading           bool
	EmptyText         string
	LoadingText       string
	Background        wenyi.Color
	BorderWidth       float32
	BorderColor       wenyi.Color
	borderSet         bool
	Radius            float32
	radiusSet         bool
	OnSelectionChange func(row, col int)
	OnHeaderClick     func(col int)
	OnColumnResize    func(col int, width float32)
	OnCellActivate    func(row, col int)
	OnReady           func(*DataGridController)
	DebugName         string
}

// DataGridOption configures k.DataGrid.
type DataGridOption interface{ applyDataGrid(*DataGridProps) }

// DataGridController exposes programmatic selection, focus, scrolling, column
// width and loading control over a DataGrid.
type DataGridController struct {
	selectedRowFn      func() int
	selectedColFn      func() int
	selectRowFn        func(int) bool
	selectCellFn       func(int, int) bool
	clearSelectionFn   func() bool
	focusedCellFn      func() (int, int)
	focusCellFn        func(int, int) bool
	scrollToCellFn     func(int, int) bool
	columnWidthFn      func(int) float32
	setColumnWidthFn   func(int, float32) bool
	rowCountFn         func() int
	columnCountFn      func() int
	renderedRowCountFn func() int
	loadingFn          func() bool
	setLoadingFn       func(bool)
	refreshFn          func()
}

// SelectedRow returns the selected row index or -1.
func (c *DataGridController) SelectedRow() int {
	if c == nil || c.selectedRowFn == nil {
		return -1
	}
	return c.selectedRowFn()
}

// SelectedCol returns the selected column index or -1 (row selection/none).
func (c *DataGridController) SelectedCol() int {
	if c == nil || c.selectedColFn == nil {
		return -1
	}
	return c.selectedColFn()
}

// SelectRow selects a row and returns whether the row exists and selection is
// enabled.
func (c *DataGridController) SelectRow(row int) bool {
	if c == nil || c.selectRowFn == nil {
		return false
	}
	return c.selectRowFn(row)
}

// SelectCell selects a cell and returns whether it exists and selection is
// enabled.
func (c *DataGridController) SelectCell(row, col int) bool {
	if c == nil || c.selectCellFn == nil {
		return false
	}
	return c.selectCellFn(row, col)
}

// ClearSelection clears row/cell selection and reports whether it changed.
func (c *DataGridController) ClearSelection() bool {
	if c == nil || c.clearSelectionFn == nil {
		return false
	}
	return c.clearSelectionFn()
}

// FocusedCell returns the roving focused row and column.
func (c *DataGridController) FocusedCell() (int, int) {
	if c == nil || c.focusedCellFn == nil {
		return -1, -1
	}
	return c.focusedCellFn()
}

// FocusCell scrolls the cell into view and focuses its cell element without
// changing selection.
func (c *DataGridController) FocusCell(row, col int) bool {
	if c == nil || c.focusCellFn == nil {
		return false
	}
	return c.focusCellFn(row, col)
}

// ScrollToCell scrolls the cell row into view.
func (c *DataGridController) ScrollToCell(row, col int) bool {
	if c == nil || c.scrollToCellFn == nil {
		return false
	}
	return c.scrollToCellFn(row, col)
}

// ColumnWidth returns the current width of column col (0 when invalid).
func (c *DataGridController) ColumnWidth(col int) float32 {
	if c == nil || c.columnWidthFn == nil {
		return 0
	}
	return c.columnWidthFn(col)
}

// SetColumnWidth updates a column width within its min/max bounds, reflows
// headers/cells/row heights and invokes OnColumnResize when the width changes.
func (c *DataGridController) SetColumnWidth(col int, width float32) bool {
	if c == nil || c.setColumnWidthFn == nil {
		return false
	}
	return c.setColumnWidthFn(col, width)
}

// RowCount returns the total data row count.
func (c *DataGridController) RowCount() int {
	if c == nil || c.rowCountFn == nil {
		return 0
	}
	return c.rowCountFn()
}

// ColumnCount returns the column count.
func (c *DataGridController) ColumnCount() int {
	if c == nil || c.columnCountFn == nil {
		return 0
	}
	return c.columnCountFn()
}

// RenderedRowCount returns the number of virtual row slots currently
// materialized.
func (c *DataGridController) RenderedRowCount() int {
	if c == nil || c.renderedRowCountFn == nil {
		return 0
	}
	return c.renderedRowCountFn()
}

// Loading reports whether the loading state is active.
func (c *DataGridController) Loading() bool {
	if c == nil || c.loadingFn == nil {
		return false
	}
	return c.loadingFn()
}

// SetLoading toggles the loading state and re-renders the grid body.
func (c *DataGridController) SetLoading(v bool) {
	if c != nil && c.setLoadingFn != nil {
		c.setLoadingFn(v)
	}
}

// Refresh recomputes the viewport height and virtual row window from the
// current laid-out ScrollArea height. Call after a programmatic resize when
// Grow is used without an explicit Height.
func (c *DataGridController) Refresh() {
	if c != nil && c.refreshFn != nil {
		c.refreshFn()
	}
}

// ---- DataGrid options ----

type dataGridColumnsOption []DataGridColumn

func cloneDataGridColumns(cols []DataGridColumn) []DataGridColumn {
	if len(cols) == 0 {
		return nil
	}
	out := make([]DataGridColumn, len(cols))
	copy(out, cols)
	return out
}

func (o dataGridColumnsOption) applyDataGrid(p *DataGridProps) {
	p.Columns = cloneDataGridColumns([]DataGridColumn(o))
}

// DataGridColumns seeds the column definitions.
func DataGridColumns(cols ...DataGridColumn) dataGridColumnsOption {
	return dataGridColumnsOption(cloneDataGridColumns(cols))
}

type dataGridRowsOption [][]string

func cloneDataGridRows(rows [][]string) [][]string {
	if len(rows) == 0 {
		return nil
	}
	out := make([][]string, len(rows))
	for i := range rows {
		out[i] = append([]string(nil), rows[i]...)
	}
	return out
}

func (o dataGridRowsOption) applyDataGrid(p *DataGridProps) {
	p.Rows = cloneDataGridRows([][]string(o))
}

// DataGridRows seeds the row cell strings.
func DataGridRows(rows ...[]string) dataGridRowsOption {
	return dataGridRowsOption(cloneDataGridRows(rows))
}

type dataGridLabelOption string

func (o dataGridLabelOption) applyDataGrid(p *DataGridProps) { p.Label = string(o) }

// DataGridLabel sets the accessible List name ("Data grid").
func DataGridLabel(label string) dataGridLabelOption { return dataGridLabelOption(label) }

type dataGridSelectedRowOption int

func (o dataGridSelectedRowOption) applyDataGrid(p *DataGridProps) {
	p.SelectedRow = int(o)
	p.selectedRowSet = true
}

// DataGridSelectedRow selects an initial row.
func DataGridSelectedRow(row int) dataGridSelectedRowOption {
	return dataGridSelectedRowOption(row)
}

type dataGridSelectedCellOption struct{ row, col int }

func (o dataGridSelectedCellOption) applyDataGrid(p *DataGridProps) {
	p.SelectedRow = o.row
	p.SelectedCol = o.col
	p.selectedRowSet = true
	p.selectedColSet = true
	p.SelectionMode = DataGridSelectionCell
}

// DataGridSelectedCell selects an initial cell and enables cell selection.
func DataGridSelectedCell(row, col int) dataGridSelectedCellOption {
	return dataGridSelectedCellOption{row: row, col: col}
}

type dataGridRowHeightOption float32

func (o dataGridRowHeightOption) applyDataGrid(p *DataGridProps) { p.RowHeight = float32(o) }

// DataGridRowHeight sets the base row height (wrapped cells may grow rows).
func DataGridRowHeight(px float32) dataGridRowHeightOption {
	return dataGridRowHeightOption(px)
}

type dataGridHeaderHeightOption float32

func (o dataGridHeaderHeightOption) applyDataGrid(p *DataGridProps) {
	p.HeaderHeight = float32(o)
}

// DataGridHeaderHeight sets the header row height.
func DataGridHeaderHeight(px float32) dataGridHeaderHeightOption {
	return dataGridHeaderHeightOption(px)
}

type dataGridLoadingOption bool

func (o dataGridLoadingOption) applyDataGrid(p *DataGridProps) { p.Loading = bool(o) }

// DataGridLoading shows the loading state instead of rows.
func DataGridLoading(v bool) dataGridLoadingOption { return dataGridLoadingOption(v) }

type dataGridEmptyTextOption string

func (o dataGridEmptyTextOption) applyDataGrid(p *DataGridProps) { p.EmptyText = string(o) }

// DataGridEmptyText sets the empty-state text ("No rows").
func DataGridEmptyText(text string) dataGridEmptyTextOption {
	return dataGridEmptyTextOption(text)
}

type dataGridLoadingTextOption string

func (o dataGridLoadingTextOption) applyDataGrid(p *DataGridProps) { p.LoadingText = string(o) }

// DataGridLoadingText sets the loading-state text ("Loading...").
func DataGridLoadingText(text string) dataGridLoadingTextOption {
	return dataGridLoadingTextOption(text)
}

type dataGridSelectionChangeOption struct{ fn func(int, int) }

func (o dataGridSelectionChangeOption) applyDataGrid(p *DataGridProps) {
	p.OnSelectionChange = o.fn
}

// DataGridOnSelectionChange registers the selection callback with row and
// column indices (row selection uses col -1; no selection uses -1/-1).
func DataGridOnSelectionChange(fn func(row, col int)) dataGridSelectionChangeOption {
	return dataGridSelectionChangeOption{fn: fn}
}

// DataGridOnSelect is an alias of DataGridOnSelectionChange.
func DataGridOnSelect(fn func(row, col int)) dataGridSelectionChangeOption {
	return dataGridSelectionChangeOption{fn: fn}
}

type dataGridHeaderClickOption struct{ fn func(int) }

func (o dataGridHeaderClickOption) applyDataGrid(p *DataGridProps) {
	p.OnHeaderClick = o.fn
}

// DataGridOnHeaderClick registers the sorting-ready header activation callback.
func DataGridOnHeaderClick(fn func(col int)) dataGridHeaderClickOption {
	return dataGridHeaderClickOption{fn: fn}
}

type dataGridColumnResizeOption struct{ fn func(int, float32) }

func (o dataGridColumnResizeOption) applyDataGrid(p *DataGridProps) {
	p.OnColumnResize = o.fn
}

// DataGridOnColumnResize registers the column resize callback.
func DataGridOnColumnResize(fn func(col int, width float32)) dataGridColumnResizeOption {
	return dataGridColumnResizeOption{fn: fn}
}

type dataGridCellActivateOption struct{ fn func(int, int) }

func (o dataGridCellActivateOption) applyDataGrid(p *DataGridProps) {
	p.OnCellActivate = o.fn
}

// DataGridOnCellActivate registers the Enter activation callback for cells.
func DataGridOnCellActivate(fn func(row, col int)) dataGridCellActivateOption {
	return dataGridCellActivateOption{fn: fn}
}

type dataGridControlOption struct{ fn func(*DataGridController) }

func (o dataGridControlOption) applyDataGrid(p *DataGridProps) { p.OnReady = o.fn }

// DataGridControl receives a controller for selection/focus/scroll/column
// width/loading control.
func DataGridControl(fn func(*DataGridController)) dataGridControlOption {
	return dataGridControlOption{fn: fn}
}

func (o widthOption) applyDataGrid(p *DataGridProps)     { p.Width = float32(o) }
func (o heightOption) applyDataGrid(p *DataGridProps)    { p.Height = float32(o) }
func (o minWidthOption) applyDataGrid(p *DataGridProps)  { p.MinWidth = float32(o) }
func (o maxWidthOption) applyDataGrid(p *DataGridProps)  { p.MaxWidth = float32(o) }
func (o minHeightOption) applyDataGrid(p *DataGridProps) { p.MinHeight = float32(o) }
func (o maxHeightOption) applyDataGrid(p *DataGridProps) { p.MaxHeight = float32(o) }
func (o growOption) applyDataGrid(p *DataGridProps)      { p.Grow = bool(o) }
func (o backgroundOption) applyDataGrid(p *DataGridProps) {
	p.Background = wenyi.Color(o)
}
func (o borderOption) applyDataGrid(p *DataGridProps) {
	p.BorderWidth = o.width
	p.BorderColor = o.color
	p.borderSet = true
}
func (o radiusOption) applyDataGrid(p *DataGridProps) {
	p.Radius = float32(o)
	p.radiusSet = true
}

var (
	_ DataGridOption = DataGridColumns()
	_ DataGridOption = DataGridRows()
	_ DataGridOption = DataGridLabel("")
	_ DataGridOption = DataGridSelectionRow
	_ DataGridOption = DataGridSelectionCell
	_ DataGridOption = DataGridSelectionNone
	_ DataGridOption = DataGridSelectedRow(0)
	_ DataGridOption = DataGridSelectedCell(0, 0)
	_ DataGridOption = DataGridRowHeight(0)
	_ DataGridOption = DataGridHeaderHeight(0)
	_ DataGridOption = DataGridLoading(false)
	_ DataGridOption = DataGridEmptyText("")
	_ DataGridOption = DataGridLoadingText("")
	_ DataGridOption = DataGridOnSelectionChange(nil)
	_ DataGridOption = DataGridOnSelect(nil)
	_ DataGridOption = DataGridOnHeaderClick(nil)
	_ DataGridOption = DataGridOnColumnResize(nil)
	_ DataGridOption = DataGridOnCellActivate(nil)
	_ DataGridOption = DataGridControl(nil)
	_ DataGridOption = Width(0)
	_ DataGridOption = Height(0)
	_ DataGridOption = MinWidth(0)
	_ DataGridOption = MaxWidth(0)
	_ DataGridOption = MinHeight(0)
	_ DataGridOption = MaxHeight(0)
	_ DataGridOption = Grow()
	_ DataGridOption = Background(wenyi.Color{})
	_ DataGridOption = Border(0, wenyi.Color{})
	_ DataGridOption = Radius(0)
	_ DataGridOption = debugNameOption("")
)

type dataGridHeaderCell struct {
	col     int
	btn     *wenyi.Element
	content *wenyi.Element
	label   *wenyi.Element
	handle  *wenyi.Element
	hover   bool
	pressed bool
}

type dataGridCellVisual struct {
	col     int
	btn     *wenyi.Element
	content *wenyi.Element
	label   *wenyi.Element
}

type dataGridRowSlot struct {
	index      int
	row        *wenyi.Element
	cells      []*dataGridCellVisual
	rowIndex   int
	hover      bool
	hoverCol   int
	pressed    bool
	pressedCol int
}

func dataGridAlignJustify(align wenyi.Align) wenyi.Justify {
	switch align {
	case wenyi.AlignCenter:
		return wenyi.JustifyCenter
	case wenyi.AlignEnd:
		return wenyi.JustifyEnd
	default:
		return wenyi.JustifyStart
	}
}

func dataGridAlignText(align wenyi.Align) wenyi.TextAlign {
	switch align {
	case wenyi.AlignCenter:
		return wenyi.TextAlignCenter
	case wenyi.AlignEnd:
		return wenyi.TextAlignRight
	default:
		return wenyi.TextAlignLeft
	}
}

func dataGridViewportHeight(root *wenyi.Element, props DataGridProps, metrics DataGridMetrics, headerHeight float32) float32 {
	h := props.Height
	if h <= 0 {
		if props.Grow {
			if rect, err := root.Layout(); err == nil && rect.H > 0 {
				h = rect.H
			} else if parent, ok, err := root.Parent(); err == nil && ok && parent != nil && parent.Valid() {
				if rect, err := parent.Layout(); err == nil && rect.H > 0 {
					h = rect.H
				}
			}
			if h <= 0 {
				if scene := findSceneRoot(root); scene != nil && scene.Valid() {
					if rect, err := scene.Layout(); err == nil && rect.H > 0 {
						h = rect.H
					} else if app := root.App(); app != nil {
						for _, win := range app.Windows() {
							if win == nil {
								continue
							}
							wr := win.Root()
							if wr == nil || !wr.Valid() || wr.Handle() != scene.Handle() {
								continue
							}
							if info, err := win.ScaleInfo(); err == nil && info.LayoutHeight > 0 {
								h = float32(info.LayoutHeight)
							}
						}
					}
				}
			}
		}
	}
	if h <= 0 {
		h = metrics.DefaultHeight
	}
	if h <= 0 {
		h = 240
	}
	h -= headerHeight
	if metrics.BorderWidth > 0 && h > 2*metrics.BorderWidth {
		h -= 2 * metrics.BorderWidth
	}
	if h < metrics.RowHeight {
		h = metrics.RowHeight
	}
	return h
}

// DataGrid builds a read-only Fluent DataGrid/Table: column definitions with
// stable/clamped widths, ellipsis or wrapped cells with variable row heights,
// a sortable-ready header row, pointer-resizable columns, virtualized rows in
// a native scrolling ScrollArea with a bounded reusable row-slot pool, row or
// cell selection, empty/loading states, roving keyboard grid navigation
// (arrows/Home/End/Enter/Space) and List/ListItem a11y fallback semantics.
//
// The current wenyi core A11yRole enum has no Grid/GridCell/ColumnHeader roles;
// the root uses List, body cells use ListItem with Row/Column descriptions and
// Selected flags, and header cells use Button roles until upstream adds grid
// roles.
func (k *Kit) DataGrid(parent *wenyi.Element, opts ...DataGridOption) *wenyi.Element {
	props := DataGridProps{
		Label:         "Data grid",
		SelectionMode: DataGridSelectionRow,
		SelectedRow:   -1,
		SelectedCol:   -1,
		EmptyText:     "No rows",
		LoadingText:   "Loading...",
	}
	for _, opt := range opts {
		if opt != nil {
			opt.applyDataGrid(&props)
		}
	}
	return k.buildDataGrid(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildDataGrid(parent *wenyi.Element, props DataGridProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "datagrid", props.DebugName)
	metrics := k.design.Metrics.DataGrid
	if metrics.RowHeight <= 0 {
		metrics.RowHeight = 32
	}
	if metrics.HeaderHeight <= 0 {
		metrics.HeaderHeight = 36
	}
	if metrics.DefaultColumnWidth <= 0 {
		metrics.DefaultColumnWidth = 140
	}
	if metrics.MinColumnWidth <= 0 {
		metrics.MinColumnWidth = 48
	}
	if metrics.CellPaddingH < 0 {
		metrics.CellPaddingH = 0
	}
	if metrics.CellPaddingV < 0 {
		metrics.CellPaddingV = 0
	}
	if metrics.DefaultHeight <= 0 {
		metrics.DefaultHeight = 240
	}
	if metrics.BorderWidth < 0 {
		metrics.BorderWidth = 0
	}
	if metrics.Radius <= 0 {
		metrics.Radius = 4
	}
	if metrics.ResizeHandleWidth <= 0 {
		metrics.ResizeHandleWidth = 6
	}
	rowBaseH := props.RowHeight
	if rowBaseH <= 0 {
		rowBaseH = metrics.RowHeight
	}
	headerH := props.HeaderHeight
	if headerH <= 0 {
		headerH = metrics.HeaderHeight
	}
	borderW := metrics.BorderWidth
	if props.borderSet {
		borderW = props.BorderWidth
	} else if props.BorderWidth > 0 {
		borderW = props.BorderWidth
	}
	if borderW < 0 {
		borderW = 0
	}
	borderColor := p.Stroke2
	if props.BorderColor != (wenyi.Color{}) {
		borderColor = props.BorderColor
	}
	background := p.Background1
	if props.Background != (wenyi.Color{}) {
		background = props.Background
	}
	radius := metrics.Radius
	if props.radiusSet {
		radius = props.Radius
	} else if props.Radius > 0 {
		radius = props.Radius
	}
	label := props.Label
	if label == "" {
		label = "Data grid"
	}
	emptyText := props.EmptyText
	if emptyText == "" {
		emptyText = "No rows"
	}
	loadingText := props.LoadingText
	if loadingText == "" {
		loadingText = "Loading..."
	}
	selectionMode := normalizeDataGridSelectionMode(props.SelectionMode)
	columns := cloneDataGridColumns(props.Columns)
	rows := cloneDataGridRows(props.Rows)
	colCount := len(columns)
	rowCount := len(rows)
	lineH := Typography(Body1).LineHeight
	bodyFontSize := Typography(Body1).FontSize

	widths := make([]float32, colCount)
	minWidths := make([]float32, colCount)
	maxWidths := make([]float32, colCount)
	for i, col := range columns {
		minW := col.MinWidth
		if minW <= 0 {
			minW = metrics.MinColumnWidth
		}
		maxW := col.MaxWidth
		if maxW <= 0 {
			maxW = metrics.MaxColumnWidth
		}
		if maxW > 0 && maxW < minW {
			maxW = minW
		}
		minWidths[i] = minW
		maxWidths[i] = maxW
		w := col.Width
		if w <= 0 {
			w = metrics.DefaultColumnWidth
		}
		if w < minW {
			w = minW
		}
		if maxW > 0 && w > maxW {
			w = maxW
		}
		widths[i] = w
	}
	colOffsets := make([]float32, colCount+1)
	for i := 0; i < colCount; i++ {
		colOffsets[i+1] = colOffsets[i] + widths[i]
	}

	rootStyle := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		Background(background).
		BorderWidth(borderW).
		BorderColor(borderColor).
		Radius(radius).
		Overflow(wenyi.OverflowHidden).
		FlexShrink(0)
	if props.Width > 0 {
		rootStyle = rootStyle.Width(props.Width)
	} else {
		rootStyle = rootStyle.WidthPercent(100)
	}
	if props.MinWidth > 0 {
		rootStyle = rootStyle.MinWidth(props.MinWidth)
	}
	if props.MaxWidth > 0 {
		rootStyle = rootStyle.MaxWidth(props.MaxWidth)
	}
	if props.Height > 0 {
		rootStyle = rootStyle.Height(props.Height)
	} else if !props.Grow {
		rootStyle = rootStyle.Height(metrics.DefaultHeight)
	}
	if props.MinHeight > 0 {
		rootStyle = rootStyle.MinHeight(props.MinHeight)
	}
	if props.MaxHeight > 0 {
		rootStyle = rootStyle.MaxHeight(props.MaxHeight)
	}
	if props.Grow {
		rootStyle = rootStyle.FlexGrow(1).FlexShrink(1)
	}
	root := wenyi.NewColumn(parent, rootStyle)
	setElementDebugName(root, debugRoot)
	_ = root.SetA11y(wenyi.A11yRoleList, label, "")

	header := wenyi.NewContainer(root, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		WidthPercent(100).
		Height(headerH).
		Background(p.Background2).
		BorderWidthTRBL(0, 0, StrokeThin, 0).
		BorderColor(p.Stroke2).
		Overflow(wenyi.OverflowHidden).
		FlexShrink(0))
	setElementDebugName(header, debugChildName(debugRoot, "header"))

	scroll := wenyi.NewScrollArea(root, 0, true, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		WidthPercent(100).
		FlexGrow(1).
		FlexShrink(1))
	setElementDebugName(scroll, debugChildName(debugRoot, "scroll"))
	content := wenyi.NewColumn(scroll, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).
		FlexShrink(0))
	setElementDebugName(content, debugChildName(debugRoot, "content"))
	topSpacer := wenyi.NewContainer(content, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		WidthPercent(100).
		Height(0).
		FlexShrink(0))
	setElementDebugName(topSpacer, debugChildName(debugRoot, "spacer.top"))
	rowsHost := wenyi.NewColumn(content, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).
		FlexShrink(0))
	setElementDebugName(rowsHost, debugChildName(debugRoot, "rows"))
	bottomSpacer := wenyi.NewContainer(content, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		WidthPercent(100).
		Height(0).
		FlexShrink(0))
	setElementDebugName(bottomSpacer, debugChildName(debugRoot, "spacer.bottom"))

	emptyState := wenyi.NewContainer(content, wenyi.NewStyle().
		Display(wenyi.DisplayNone).
		WidthPercent(100).
		Padding(16).
		FlexShrink(0))
	setElementDebugName(emptyState, debugChildName(debugRoot, "empty"))
	_ = emptyState.SetA11y(wenyi.A11yRoleStatus, emptyText, "")
	emptyLabel := wenyi.NewText(emptyState, emptyText,
		wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100),
		roleStyle(Body1, p.Foreground2, fonts))
	setElementDebugName(emptyLabel, debugChildName(debugRoot, "empty.text"))

	loadingState := wenyi.NewContainer(content, wenyi.NewStyle().
		Display(wenyi.DisplayNone).
		WidthPercent(100).
		Padding(16).
		FlexShrink(0))
	setElementDebugName(loadingState, debugChildName(debugRoot, "loading"))
	_ = loadingState.SetA11y(wenyi.A11yRoleStatus, loadingText, "")
	loadingRow := wenyi.NewRow(loadingState, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyStart).
		Gap(SpacingS).
		FlexShrink(0))
	setElementDebugName(loadingRow, debugChildName(debugRoot, "loading.content"))
	_ = k.Spinner(loadingRow, SizeSmall, DebugName(debugChildName(debugRoot, "loading.spinner")))
	loadingLabel := wenyi.NewText(loadingRow, loadingText,
		wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
		roleStyle(Body1, p.Foreground2, fonts))
	setElementDebugName(loadingLabel, debugChildName(debugRoot, "loading.text"))

	selectedRow := -1
	selectedCol := -1
	if props.selectedRowSet && props.SelectedRow >= 0 && props.SelectedRow < rowCount {
		selectedRow = props.SelectedRow
	}
	if selectionMode == DataGridSelectionNone {
		selectedRow = -1
		selectedCol = -1
	} else if selectionMode == DataGridSelectionRow {
		selectedCol = -1
	} else if selectedRow >= 0 {
		selectedCol = props.SelectedCol
		if props.selectedColSet && (selectedCol < 0 || selectedCol >= colCount) {
			selectedCol = -1
		}
		if selectedCol < 0 && colCount > 0 {
			selectedCol = 0
		}
	}
	focusRow := 0
	focusCol := 0
	if selectedRow >= 0 {
		focusRow = selectedRow
		if selectedCol >= 0 {
			focusCol = selectedCol
		}
	}
	if focusRow < 0 || focusRow >= rowCount {
		focusRow = 0
	}
	if focusCol < 0 || focusCol >= colCount {
		focusCol = 0
	}
	loading := props.Loading
	scrollOffset := float32(0)
	rowHeights := make([]float32, rowCount)
	rowOffsets := make([]float32, rowCount+1)
	slots := make([]*dataGridRowSlot, 0, 16)
	headerCells := make([]*dataGridHeaderCell, colCount)
	renderedCount := 0
	resizingCol := -1
	resizeStartX := float32(0)
	resizeStartWidth := float32(0)
	estimatedViewportH := dataGridViewportHeight(root, props, metrics, headerH)

	var (
		recomputeOffsets    func()
		recomputeRowHeights func()
		applyHeaderCell     func(*dataGridHeaderCell)
		applyCellStyle      func(*dataGridRowSlot, *dataGridCellVisual)
		updateFocusable     func()
		updateWindow        func(bool)
		currentViewportH    func() float32
		scrollToOffset      func(float32)
		ensureRowVisible    func(int)
		notifySelection     func()
		setSelection        func(int, int, bool) bool
		updateHeaderCells   func()
		updateStateViews    func()
		moveFocus           func(int, int, bool, bool) bool
		handleCellPointer   func(*dataGridRowSlot, int, wenyi.Event)
		handleCellKey       func(*dataGridRowSlot, int, wenyi.Event)
		handleCellHover     func(*dataGridRowSlot, int, bool)
		handleCellPress     func(*dataGridRowSlot, int, bool)
		handleHeaderPointer func(*dataGridHeaderCell, wenyi.Event)
		handleHeaderKey     func(*dataGridHeaderCell, wenyi.Event)
		handleHeaderHover   func(*dataGridHeaderCell, bool)
		handleHeaderPress   func(*dataGridHeaderCell, bool)
		ensureSlots         func(int)
		createRowSlot       func(int) *dataGridRowSlot
		setColumnWidth      func(int, float32, bool) bool
	)

	notifySelection = func() {
		if props.OnSelectionChange != nil {
			props.OnSelectionChange(selectedRow, selectedCol)
		}
	}

	setSelection = func(row, col int, notify bool) bool {
		if row < 0 || row >= rowCount {
			return false
		}
		if selectionMode == DataGridSelectionNone {
			return false
		}
		newCol := -1
		if selectionMode == DataGridSelectionCell {
			if col < 0 || col >= colCount {
				col = 0
			}
			if col < 0 {
				return false
			}
			newCol = col
		}
		changed := row != selectedRow || newCol != selectedCol
		selectedRow = row
		selectedCol = newCol
		if notify && changed {
			notifySelection()
		}
		return true
	}

	recomputeOffsets = func() {
		colOffsets[0] = 0
		for i := 0; i < colCount; i++ {
			colOffsets[i+1] = colOffsets[i] + widths[i]
		}
	}

	recomputeRowHeights = func() {
		if len(rowHeights) != rowCount {
			rowHeights = make([]float32, rowCount)
			rowOffsets = make([]float32, rowCount+1)
		}
		hasWrap := false
		for _, col := range columns {
			if col.Wrap {
				hasWrap = true
				break
			}
		}
		for r := 0; r < rowCount; r++ {
			h := rowBaseH
			if hasWrap {
				for c := 0; c < colCount; c++ {
					if !columns[c].Wrap {
						continue
					}
					avail := widths[c] - 2*metrics.CellPaddingH - 2
					if avail < 1 {
						avail = 1
					}
					text := ""
					if c < len(rows[r]) {
						text = rows[r][c]
					}
					estW := estimateTextWidth(text, bodyFontSize)
					lines := int(math.Ceil(float64(estW / avail)))
					if lines < 1 {
						lines = 1
					}
					cellH := float32(lines)*lineH + 2*metrics.CellPaddingV + 2
					if cellH > h {
						h = cellH
					}
				}
			}
			rowHeights[r] = h
			rowOffsets[r+1] = rowOffsets[r] + h
		}
	}
	recomputeRowHeights()

	applyHeaderCell = func(cell *dataGridHeaderCell) {
		if cell == nil || cell.btn == nil || !cell.btn.Valid() {
			return
		}
		col := columns[cell.col]
		align := col.HeaderAlign
		if align == wenyi.AlignStart && col.Align != wenyi.AlignStart {
			// HeaderAlign zero uses the column alignment when set.
			align = col.Align
		}
		justify := dataGridAlignJustify(align)
		textAlign := dataGridAlignText(align)
		avail := widths[cell.col] - 2*metrics.CellPaddingH - 2
		if avail < 1 {
			avail = 1
		}
		geom := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(justify).
			Absolute().
			Left(colOffsets[cell.col]).Top(0).
			Width(widths[cell.col]).Height(headerH).
			PaddingTRBL(0, metrics.CellPaddingH, 0, metrics.CellPaddingH).
			Background(clearFill).
			BorderWidth(1).
			BorderColor(clearStroke).
			Radius(0).
			FlexShrink(0).
			Cursor(wenyi.CursorHand)
		_ = cell.btn.SetStyle(geom)
		_ = cell.btn.SetHoverStyle(geom.Background(p.SubtleBackgroundHover))
		_ = cell.btn.SetPressedStyle(geom.Background(p.SubtleBackgroundPressed))
		_ = cell.btn.SetStateStyle(wenyi.StateFocus, geom.BorderColor(p.StrokeFocus2))
		fg := p.Foreground2
		switch {
		case cell.pressed:
			fg = p.Foreground2Pressed
		case cell.hover:
			fg = p.Foreground2Hover
		}
		_ = cell.btn.SetTextStyle(roleStyle(Body1Strong, fg, fonts))
		_ = cell.content.SetStyle(wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(justify).
			WidthPercent(100).
			FlexGrow(1).
			FlexShrink(1))
		_ = cell.label.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayBlock).Width(avail).FlexShrink(1))
		_ = cell.label.SetText(col.Header)
		_ = cell.label.SetTextStyle(wenyi.NewTextStyle().
			Size(bodyFontSize).LineHeight(lineH).Color(fg).
			Align(textAlign).Wrap(false))
		if cell.handle != nil && cell.handle.Valid() {
			_ = cell.handle.SetVisible(col.Resizable)
		}
		name := col.Header
		if name == "" {
			name = fmt.Sprintf("Column %d", cell.col+1)
		}
		_ = cell.btn.SetA11y(wenyi.A11yRoleButton, name, "Column header")
		_ = cell.btn.SetFocusable(true)
	}

	applyCellStyle = func(slot *dataGridRowSlot, cell *dataGridCellVisual) {
		if slot == nil || cell == nil || cell.btn == nil || !cell.btn.Valid() || slot.rowIndex < 0 || slot.rowIndex >= rowCount {
			return
		}
		rowIdx := slot.rowIndex
		colIdx := cell.col
		col := columns[colIdx]
		rowH := rowHeights[rowIdx]
		text := ""
		if colIdx < len(rows[rowIdx]) {
			text = rows[rowIdx][colIdx]
		}
		justify := dataGridAlignJustify(col.Align)
		textAlign := dataGridAlignText(col.Align)
		avail := widths[colIdx] - 2*metrics.CellPaddingH - 2
		if avail < 1 {
			avail = 1
		}
		rowSelected := selectionMode == DataGridSelectionRow && selectedRow == rowIdx
		cellSelected := selectionMode == DataGridSelectionCell && selectedRow == rowIdx && selectedCol == colIdx
		isSelected := rowSelected || cellSelected
		restBg := clearFill
		if isSelected {
			restBg = p.SubtleBackgroundSelected
		} else if slot.pressed {
			restBg = p.SubtleBackgroundPressed
		} else if slot.hover {
			restBg = p.SubtleBackgroundHover
		}
		hoverBg := p.SubtleBackgroundHover
		if isSelected {
			hoverBg = p.SubtleBackgroundSelected
		}
		pressedBg := p.SubtleBackgroundPressed
		if isSelected {
			pressedBg = p.SubtleBackgroundSelected
		}
		borderCol := clearStroke
		if cellSelected {
			borderCol = p.BrandStroke1
		}
		if rowIdx == focusRow && colIdx == focusCol {
			borderCol = p.StrokeFocus2
		}
		geom := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(justify).
			Absolute().
			Left(colOffsets[colIdx]).Top(0).
			Width(widths[colIdx]).Height(rowH).
			PaddingTRBL(metrics.CellPaddingV, metrics.CellPaddingH, metrics.CellPaddingV, metrics.CellPaddingH).
			Background(restBg).
			BorderWidth(1).
			BorderColor(borderCol).
			Radius(0).
			FlexShrink(0).
			Cursor(wenyi.CursorArrow)
		_ = cell.btn.SetStyle(geom)
		_ = cell.btn.SetHoverStyle(geom.Background(hoverBg))
		_ = cell.btn.SetPressedStyle(geom.Background(pressedBg))
		_ = cell.btn.SetStateStyle(wenyi.StateFocus, geom.Background(restBg).BorderColor(p.StrokeFocus2))
		_ = cell.btn.SetDisabledStyle(geom.Background(clearFill))
		contentAlign := wenyi.AlignCenter
		if col.Wrap {
			contentAlign = wenyi.AlignStart
		}
		_ = cell.content.SetStyle(wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(contentAlign).
			JustifyContent(justify).
			WidthPercent(100).
			FlexGrow(1).
			FlexShrink(1))
		_ = cell.label.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayBlock).Width(avail).FlexShrink(1))
		_ = cell.label.SetText(text)
		_ = cell.label.SetTextStyle(wenyi.NewTextStyle().
			Size(bodyFontSize).LineHeight(lineH).Color(p.Foreground1).
			Align(textAlign).Wrap(col.Wrap))
		name := text
		if name == "" {
			name = col.Header
		}
		if name == "" {
			name = fmt.Sprintf("Cell %d,%d", rowIdx+1, colIdx+1)
		}
		desc := fmt.Sprintf("Row %d, Column %d", rowIdx+1, colIdx+1)
		_ = cell.btn.SetA11y(wenyi.A11yRoleListItem, name, desc)
		flags := uint32(0)
		if isSelected {
			flags |= wenyi.A11yFlagSelected
		}
		setButtonA11yFlags(cell.btn, flags, wenyi.A11yFlagSelected)
		value := 0.0
		if isSelected {
			value = 1
		}
		_ = cell.btn.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yValueNow: wenyi.FloatValue(value),
		})
		_ = cell.btn.SetFocusable(!loading && rowCount > 0 && rowIdx == focusRow && colIdx == focusCol)
	}

	updateFocusable = func() {
		for _, slot := range slots {
			if slot == nil {
				continue
			}
			for _, cell := range slot.cells {
				if cell == nil || cell.btn == nil || !cell.btn.Valid() {
					continue
				}
				if slot.rowIndex < 0 || loading || rowCount == 0 {
					_ = cell.btn.SetFocusable(false)
					continue
				}
				_ = cell.btn.SetFocusable(slot.rowIndex == focusRow && cell.col == focusCol)
			}
		}
	}

	updateHeaderCells = func() {
		for _, cell := range headerCells {
			applyHeaderCell(cell)
		}
	}

	createRowSlot = func(slotIndex int) *dataGridRowSlot {
		rowDebug := debugChildName(debugRoot, "row["+itoa(slotIndex)+"]")
		row := wenyi.NewContainer(rowsHost, wenyi.NewStyle().
			Display(wenyi.DisplayNone).
			WidthPercent(100).
			Height(rowBaseH).
			FlexShrink(0))
		setElementDebugName(row, rowDebug)
		slot := &dataGridRowSlot{index: slotIndex, row: row, rowIndex: -1, hoverCol: -1, pressedCol: -1}
		for c := 0; c < colCount; c++ {
			col := columns[c]
			cellDebug := debugChildName(rowDebug, "cell["+itoa(c)+"]")
			justify := dataGridAlignJustify(col.Align)
			geom := wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(justify).
				Absolute().
				Left(colOffsets[c]).Top(0).
				Width(widths[c]).Height(rowBaseH).
				PaddingTRBL(metrics.CellPaddingV, metrics.CellPaddingH, metrics.CellPaddingV, metrics.CellPaddingH).
				Background(clearFill).
				BorderWidth(1).
				BorderColor(clearStroke).
				Radius(0).
				FlexShrink(0).
				Cursor(wenyi.CursorArrow)
			ts := roleStyle(Body1, p.Foreground1, fonts)
			btn := wenyi.NewButton(row, "", geom, ts)
			setElementDebugName(btn, cellDebug)
			_ = btn.SetTextStyle(ts)
			attachWinUIFocusRing(btn, p.StrokeFocus2, p.StrokeFocus1, 0, -(metrics.CellPaddingH + 1), -(metrics.CellPaddingV + 1), cellDebug)
			_ = btn.SetFocusable(false)
			contentEl := wenyi.NewRow(btn, wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(justify).
				WidthPercent(100).
				FlexGrow(1).
				FlexShrink(1))
			setElementDebugName(contentEl, cellDebug+".content")
			labelEl := wenyi.NewText(contentEl, "",
				wenyi.NewStyle().Display(wenyi.DisplayBlock).Width(1).FlexShrink(1),
				wenyi.NewTextStyle().Size(bodyFontSize).LineHeight(lineH).Color(p.Foreground1).Wrap(col.Wrap))
			setElementDebugName(labelEl, cellDebug+".label")
			vis := &dataGridCellVisual{col: c, btn: btn, content: contentEl, label: labelEl}
			slot.cells = append(slot.cells, vis)
			_, _ = btn.OnHoverChange(func(v bool) { handleCellHover(slot, c, v) })
			_, _ = btn.OnPressedChange(func(v bool) { handleCellPress(slot, c, v) })
			_, _ = btn.OnFocusChange(func(v bool) {
				if !v || slot.rowIndex < 0 {
					return
				}
				focusRow = slot.rowIndex
				focusCol = c
				updateFocusable()
			})
			_, _ = btn.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
				handleCellPointer(slot, c, ev)
			})
			_, _ = btn.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
				handleCellKey(slot, c, ev)
			})
		}
		return slot
	}

	ensureSlots = func(n int) {
		for len(slots) < n {
			slots = append(slots, createRowSlot(len(slots)))
		}
	}

	currentViewportH = func() float32 {
		if scroll != nil && scroll.Valid() {
			if rect, err := scroll.Layout(); err == nil && rect.H > 0 {
				return rect.H
			}
		}
		return estimatedViewportH
	}

	updateStateViews = func() {
		if loading {
			_ = emptyState.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayNone).WidthPercent(100).Padding(16).FlexShrink(0))
			_ = emptyState.SetVisible(false)
			_ = loadingState.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100).Padding(16).FlexShrink(0))
			_ = loadingState.SetVisible(true)
			_ = rowsHost.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayNone).WidthPercent(100).FlexShrink(0))
			_ = rowsHost.SetVisible(false)
		} else if rowCount == 0 {
			_ = emptyState.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100).Padding(16).FlexShrink(0))
			_ = emptyState.SetVisible(true)
			_ = loadingState.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayNone).WidthPercent(100).Padding(16).FlexShrink(0))
			_ = loadingState.SetVisible(false)
			_ = rowsHost.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayNone).WidthPercent(100).FlexShrink(0))
			_ = rowsHost.SetVisible(false)
		} else {
			_ = emptyState.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayNone).WidthPercent(100).Padding(16).FlexShrink(0))
			_ = emptyState.SetVisible(false)
			_ = loadingState.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayNone).WidthPercent(100).Padding(16).FlexShrink(0))
			_ = loadingState.SetVisible(false)
			_ = rowsHost.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).WidthPercent(100).FlexShrink(0))
			_ = rowsHost.SetVisible(true)
		}
	}

	updateWindow = func(force bool) {
		_ = force
		updateStateViews()
		if loading || rowCount == 0 || colCount == 0 {
			for _, slot := range slots {
				if slot == nil {
					continue
				}
				slot.rowIndex = -1
				slot.hover = false
				slot.pressed = false
				if slot.row != nil && slot.row.Valid() {
					_ = slot.row.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayNone).WidthPercent(100).Height(rowBaseH).FlexShrink(0))
					_ = slot.row.SetVisible(false)
				}
			}
			_ = topSpacer.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100).Height(0).FlexShrink(0))
			_ = bottomSpacer.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100).Height(0).FlexShrink(0))
			renderedCount = 0
			updateFocusable()
			return
		}
		vpH := currentViewportH()
		if vpH <= 0 {
			vpH = estimatedViewportH
		}
		totalH := rowOffsets[rowCount]
		maxOff := totalH - vpH
		if maxOff < 0 {
			maxOff = 0
		}
		if scrollOffset < 0 {
			scrollOffset = 0
		}
		if scrollOffset > maxOff {
			scrollOffset = maxOff
		}
		start := sort.Search(rowCount, func(i int) bool { return rowOffsets[i+1] > scrollOffset })
		if start >= rowCount {
			start = rowCount - 1
		}
		if start > 0 {
			start--
		}
		end := start
		bottomLimit := scrollOffset + vpH
		for end < rowCount && rowOffsets[end] < bottomLimit {
			end++
		}
		if end < rowCount {
			end++
		}
		rendered := end - start
		if rendered < 1 {
			rendered = 1
		}
		if rendered > rowCount-start {
			rendered = rowCount - start
		}
		ensureSlots(rendered)
		topH := rowOffsets[start]
		bottomH := totalH - rowOffsets[start+rendered]
		if bottomH < 0 {
			bottomH = 0
		}
		_ = topSpacer.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100).Height(topH).FlexShrink(0))
		_ = bottomSpacer.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100).Height(bottomH).FlexShrink(0))
		for i, slot := range slots {
			if slot == nil {
				continue
			}
			if i < rendered {
				rowIdx := start + i
				slot.rowIndex = rowIdx
				slot.hover = false
				slot.pressed = false
				slot.hoverCol = -1
				slot.pressedCol = -1
				_ = slot.row.SetStyle(wenyi.NewStyle().
					Display(wenyi.DisplayBlock).
					WidthPercent(100).
					Height(rowHeights[rowIdx]).
					FlexShrink(0))
				_ = slot.row.SetVisible(true)
				for _, cell := range slot.cells {
					applyCellStyle(slot, cell)
				}
			} else {
				slot.rowIndex = -1
				slot.hover = false
				slot.pressed = false
				if slot.row != nil && slot.row.Valid() {
					_ = slot.row.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayNone).WidthPercent(100).Height(rowBaseH).FlexShrink(0))
					_ = slot.row.SetVisible(false)
				}
				for _, cell := range slot.cells {
					if cell != nil && cell.btn != nil && cell.btn.Valid() {
						_ = cell.btn.SetFocusable(false)
					}
				}
			}
		}
		renderedCount = rendered
		updateFocusable()
	}

	scrollToOffset = func(offset float32) {
		if math.IsNaN(float64(offset)) || math.IsInf(float64(offset), 0) {
			return
		}
		vpH := currentViewportH()
		totalH := rowOffsets[rowCount]
		maxOff := totalH - vpH
		if maxOff < 0 {
			maxOff = 0
		}
		if offset < 0 {
			offset = 0
		}
		if offset > maxOff {
			offset = maxOff
		}
		scrollOffset = offset
		if scroll != nil && scroll.Valid() {
			_ = scroll.ScrollTo(float64(offset))
		}
		updateWindow(false)
	}

	ensureRowVisible = func(row int) {
		if row < 0 || row >= rowCount {
			return
		}
		vpH := currentViewportH()
		top := rowOffsets[row]
		bottom := rowOffsets[row+1]
		target := scrollOffset
		if top < scrollOffset {
			target = top
		} else if bottom > scrollOffset+vpH {
			target = bottom - vpH
		}
		if target < 0 {
			target = 0
		}
		if target != scrollOffset {
			scrollToOffset(target)
		}
	}

	moveFocus = func(row, col int, selectFocus bool, focusElement bool) bool {
		if row < 0 || row >= rowCount || col < 0 || col >= colCount {
			return false
		}
		focusRow = row
		focusCol = col
		if selectFocus {
			setSelection(row, col, true)
		}
		ensureRowVisible(row)
		updateWindow(false)
		if focusElement {
			for _, slot := range slots {
				if slot != nil && slot.rowIndex == row {
					for _, cell := range slot.cells {
						if cell != nil && cell.col == col && cell.btn != nil && cell.btn.Valid() {
							_ = cell.btn.Focus()
							break
						}
					}
					break
				}
			}
		}
		return true
	}

	handleCellHover = func(slot *dataGridRowSlot, col int, hovered bool) {
		if slot == nil || slot.rowIndex < 0 {
			return
		}
		if hovered {
			slot.hover = true
			slot.hoverCol = col
		} else if slot.hoverCol == col {
			slot.hover = false
			slot.hoverCol = -1
		}
		for _, cell := range slot.cells {
			applyCellStyle(slot, cell)
		}
	}

	handleCellPress = func(slot *dataGridRowSlot, col int, pressed bool) {
		if slot == nil || slot.rowIndex < 0 {
			return
		}
		if pressed {
			slot.pressed = true
			slot.pressedCol = col
		} else if slot.pressedCol == col {
			slot.pressed = false
			slot.pressedCol = -1
		}
		for _, cell := range slot.cells {
			applyCellStyle(slot, cell)
		}
	}

	handleCellPointer = func(slot *dataGridRowSlot, col int, ev wenyi.Event) {
		if isCapturePhase(ev) || slot == nil || slot.rowIndex < 0 || loading {
			return
		}
		if ev.Button == wenyi.PointerButtonRight || ev.Button == wenyi.PointerButtonMiddle {
			return
		}
		row := slot.rowIndex
		if row < 0 || row >= rowCount || col < 0 || col >= colCount {
			return
		}
		focusRow = row
		focusCol = col
		setSelection(row, col, true)
		ensureRowVisible(row)
		updateWindow(false)
		for _, c := range slot.cells {
			if c.col == col && c.btn != nil && c.btn.Valid() {
				_ = c.btn.Focus()
				break
			}
		}
	}

	handleCellKey = func(slot *dataGridRowSlot, col int, ev wenyi.Event) {
		if isCapturePhase(ev) || slot == nil || slot.rowIndex < 0 || loading {
			return
		}
		row := slot.rowIndex
		switch ev.Key {
		case 37: // Left
			if col > 0 {
				moveFocus(row, col-1, true, true)
			}
		case 39: // Right
			if col+1 < colCount {
				moveFocus(row, col+1, true, true)
			}
		case 38: // Up
			if row > 0 {
				moveFocus(row-1, col, true, true)
			}
		case 40: // Down
			if row+1 < rowCount {
				moveFocus(row+1, col, true, true)
			}
		case 36: // Home
			moveFocus(row, 0, true, true)
		case 35: // End
			moveFocus(row, colCount-1, true, true)
		case 13, 32: // Enter/Space select focused cell and activate on Enter
			setSelection(row, col, true)
			updateWindow(false)
			if ev.Key == 13 && props.OnCellActivate != nil {
				props.OnCellActivate(row, col)
			}
		}
	}

	handleHeaderHover = func(cell *dataGridHeaderCell, hovered bool) {
		if cell == nil {
			return
		}
		cell.hover = hovered
		applyHeaderCell(cell)
	}

	handleHeaderPress = func(cell *dataGridHeaderCell, pressed bool) {
		if cell == nil {
			return
		}
		cell.pressed = pressed
		applyHeaderCell(cell)
	}

	handleHeaderPointer = func(cell *dataGridHeaderCell, ev wenyi.Event) {
		if isCapturePhase(ev) || cell == nil || cell.col < 0 || cell.col >= colCount {
			return
		}
		if ev.Button == wenyi.PointerButtonRight || ev.Button == wenyi.PointerButtonMiddle {
			return
		}
		col := columns[cell.col]
		if col.Resizable && cell.btn != nil && cell.btn.Valid() {
			if rect, err := cell.btn.Layout(); err == nil {
				if ev.PointerX >= rect.X+rect.W-metrics.ResizeHandleWidth-1 {
					resizingCol = cell.col
					resizeStartX = ev.PointerX
					resizeStartWidth = widths[cell.col]
					return
				}
			}
		}
		if col.Sortable && props.OnHeaderClick != nil {
			props.OnHeaderClick(cell.col)
		}
	}

	handleHeaderKey = func(cell *dataGridHeaderCell, ev wenyi.Event) {
		if isCapturePhase(ev) || cell == nil {
			return
		}
		switch ev.Key {
		case 37: // Left
			if cell.col > 0 {
				if prev := headerCells[cell.col-1]; prev != nil && prev.btn != nil {
					_ = prev.btn.Focus()
				}
			}
		case 39: // Right
			if cell.col+1 < colCount {
				if next := headerCells[cell.col+1]; next != nil && next.btn != nil {
					_ = next.btn.Focus()
				}
			}
		case 36: // Home
			if len(headerCells) > 0 && headerCells[0] != nil && headerCells[0].btn != nil {
				_ = headerCells[0].btn.Focus()
			}
		case 35: // End
			if len(headerCells) > 0 && headerCells[len(headerCells)-1] != nil && headerCells[len(headerCells)-1].btn != nil {
				_ = headerCells[len(headerCells)-1].btn.Focus()
			}
		case 13, 32: // Enter/Space activate sortable header
			if cell.col >= 0 && cell.col < colCount && columns[cell.col].Sortable && props.OnHeaderClick != nil {
				props.OnHeaderClick(cell.col)
			}
		}
	}

	setColumnWidth = func(col int, width float32, notify bool) bool {
		if col < 0 || col >= colCount || math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
			return false
		}
		w := width
		if w < minWidths[col] {
			w = minWidths[col]
		}
		if maxWidths[col] > 0 && w > maxWidths[col] {
			w = maxWidths[col]
		}
		if math.Abs(float64(w-widths[col])) < 0.001 {
			return true
		}
		widths[col] = w
		recomputeOffsets()
		recomputeRowHeights()
		updateHeaderCells()
		updateWindow(false)
		if notify && props.OnColumnResize != nil {
			props.OnColumnResize(col, w)
		}
		return true
	}

	// Header cells.
	for c := 0; c < colCount; c++ {
		col := columns[c]
		cellDebug := debugChildName(debugChildName(debugRoot, "header"), "cell["+itoa(c)+"]")
		justify := dataGridAlignJustify(col.HeaderAlign)
		geom := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(justify).
			Absolute().
			Left(colOffsets[c]).Top(0).
			Width(widths[c]).Height(headerH).
			PaddingTRBL(0, metrics.CellPaddingH, 0, metrics.CellPaddingH).
			Background(clearFill).
			BorderWidth(1).
			BorderColor(clearStroke).
			Radius(0).
			FlexShrink(0).
			Cursor(wenyi.CursorHand)
		ts := roleStyle(Body1Strong, p.Foreground2, fonts)
		btn := wenyi.NewButton(header, "", geom, ts)
		setElementDebugName(btn, cellDebug)
		_ = btn.SetTextStyle(ts)
		attachWinUIFocusRing(btn, p.StrokeFocus2, p.StrokeFocus1, 0, -(metrics.CellPaddingH + 1), -1, cellDebug)
		_ = btn.SetFocusable(true)
		contentEl := wenyi.NewRow(btn, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(justify).
			WidthPercent(100).
			FlexGrow(1).
			FlexShrink(1))
		setElementDebugName(contentEl, cellDebug+".content")
		avail := widths[c] - 2*metrics.CellPaddingH - 2
		if avail < 1 {
			avail = 1
		}
		labelEl := wenyi.NewText(contentEl, col.Header,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).Width(avail).FlexShrink(1),
			wenyi.NewTextStyle().Size(bodyFontSize).LineHeight(lineH).Color(p.Foreground2).Wrap(false))
		setElementDebugName(labelEl, cellDebug+".label")
		handle := wenyi.NewContainer(btn, wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Absolute().
			Right(0).Top(0).
			Width(metrics.ResizeHandleWidth).Height(headerH).
			Background(clearFill).
			Cursor(wenyi.CursorResizeHorizontal).
			ZIndex(1))
		setElementDebugName(handle, cellDebug+".resize")
		_ = handle.SetA11y(wenyi.A11yRoleNone, "", "")
		_ = handle.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yFlags: wenyi.UintValue(uint64(wenyi.A11yFlagHidden)),
		})
		_ = handle.SetVisible(col.Resizable)
		cell := &dataGridHeaderCell{col: c, btn: btn, content: contentEl, label: labelEl, handle: handle}
		headerCells[c] = cell
		_, _ = btn.OnHoverChange(func(v bool) { handleHeaderHover(cell, v) })
		_, _ = btn.OnPressedChange(func(v bool) { handleHeaderPress(cell, v) })
		_, _ = btn.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
			handleHeaderPointer(cell, ev)
		})
		_, _ = btn.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
			handleHeaderKey(cell, ev)
		})
	}
	updateHeaderCells()

	// Global pointer move/up subscriptions drive column resize.
	rootEl := findSceneRoot(root)
	if rootEl != nil && rootEl.Valid() {
		_, _ = rootEl.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerMove, func(ev wenyi.Event) {
			if isCapturePhase(ev) || resizingCol < 0 || resizingCol >= colCount {
				return
			}
			delta := ev.PointerX - resizeStartX
			_ = setColumnWidth(resizingCol, resizeStartWidth+delta, true)
		})
		_, _ = rootEl.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerUp, func(ev wenyi.Event) {
			if isCapturePhase(ev) {
				return
			}
			resizingCol = -1
		})
	}

	_, _ = scroll.Subscribe(wenyi.EventClassMask(wenyi.EventClassScroll), wenyi.EventScrolled, func(wenyi.Event) {
		if scroll == nil || !scroll.Valid() {
			return
		}
		scrollOffset = float32(scroll.Offset())
		updateWindow(false)
	})

	initialSlots := int(math.Ceil(float64(estimatedViewportH/rowBaseH))) + 4
	if initialSlots < 6 {
		initialSlots = 6
	}
	ensureSlots(initialSlots)
	updateWindow(true)

	if props.OnReady != nil {
		props.OnReady(&DataGridController{
			selectedRowFn: func() int { return selectedRow },
			selectedColFn: func() int { return selectedCol },
			selectRowFn: func(row int) bool {
				if row < 0 || row >= rowCount || selectionMode == DataGridSelectionNone {
					return false
				}
				col := -1
				if selectionMode == DataGridSelectionCell {
					col = focusCol
					if col < 0 || col >= colCount {
						col = 0
					}
				}
				changed := row != selectedRow || col != selectedCol
				selectedRow = row
				selectedCol = col
				focusRow = row
				if col >= 0 {
					focusCol = col
				}
				ensureRowVisible(row)
				updateWindow(false)
				if changed {
					notifySelection()
				}
				return true
			},
			selectCellFn: func(row, col int) bool {
				if row < 0 || row >= rowCount || col < 0 || col >= colCount || selectionMode == DataGridSelectionNone {
					return false
				}
				changed := row != selectedRow || col != selectedCol
				selectedRow = row
				selectedCol = col
				focusRow = row
				focusCol = col
				ensureRowVisible(row)
				updateWindow(false)
				if changed {
					notifySelection()
				}
				return true
			},
			clearSelectionFn: func() bool {
				if selectedRow < 0 && selectedCol < 0 {
					return false
				}
				selectedRow = -1
				selectedCol = -1
				notifySelection()
				updateWindow(false)
				return true
			},
			focusedCellFn: func() (int, int) { return focusRow, focusCol },
			focusCellFn: func(row, col int) bool {
				if row < 0 || row >= rowCount || col < 0 || col >= colCount || loading {
					return false
				}
				return moveFocus(row, col, false, true)
			},
			scrollToCellFn: func(row, col int) bool {
				if row < 0 || row >= rowCount || col < 0 || col >= colCount {
					return false
				}
				ensureRowVisible(row)
				updateWindow(false)
				return true
			},
			columnWidthFn: func(col int) float32 {
				if col < 0 || col >= colCount {
					return 0
				}
				return widths[col]
			},
			setColumnWidthFn: func(col int, width float32) bool {
				return setColumnWidth(col, width, true)
			},
			rowCountFn:         func() int { return rowCount },
			columnCountFn:      func() int { return colCount },
			renderedRowCountFn: func() int { return renderedCount },
			loadingFn:          func() bool { return loading },
			setLoadingFn: func(v bool) {
				loading = v
				updateWindow(false)
			},
			refreshFn: func() {
				estimatedViewportH = dataGridViewportHeight(root, props, metrics, headerH)
				needed := int(math.Ceil(float64(estimatedViewportH/rowBaseH))) + 4
				if needed < 6 {
					needed = 6
				}
				ensureSlots(needed)
				updateWindow(true)
			},
		})
	}
	return root
}
