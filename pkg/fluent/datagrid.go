// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// DataGridPin selects whether a column is pinned to the leading edge, trailing
// edge or scrolls with the middle columns.
type DataGridPin string

const (
	DataGridPinNone  DataGridPin = ""
	DataGridPinLeft  DataGridPin = "left"
	DataGridPinRight DataGridPin = "right"
)

func normalizeDataGridPin(pin DataGridPin) DataGridPin {
	switch pin {
	case DataGridPinLeft, DataGridPinRight:
		return pin
	default:
		return DataGridPinNone
	}
}

// DataGridColumn describes one read-only or editable DataGrid column. Width
// defaults to the DataGridMetrics default column width and is clamped to
// MinWidth/MaxWidth (default MinWidth from metrics, unlimited MaxWidth when
// zero). Wrap enables multi-line cells and grows affected row heights;
// otherwise cell text is single-line with ellipsis truncation. Sortable marks
// a sorting-ready header that cycles sort descriptors and activates
// OnHeaderClick; Resizable enables pointer and Alt+Left/Right resize;
// Reorderable enables pointer drag and Alt+Shift+Left/Right reorder; Filterable
// adds a filter button and anchored filter popover; Editable enables inline
// cell editing on Enter; Pinned pins the column to the leading/trailing edge
// during horizontal scrolling.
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
	Filterable  bool
	Editable    bool
	Pinned      DataGridPin
	Reorderable bool
}

// DataGridSortDirection selects ascending or descending sort order.
type DataGridSortDirection string

const (
	DataGridSortAscending  DataGridSortDirection = "asc"
	DataGridSortDescending DataGridSortDirection = "desc"
	DataGridSortNone       DataGridSortDirection = ""
)

// DataGridSortDescriptor identifies one sorted column and its direction.
// Column is the column index; ColumnID mirrors the column ID when present.
type DataGridSortDescriptor struct {
	Column    int
	ColumnID  string
	Direction DataGridSortDirection
}

func normalizeDataGridSortDirection(d DataGridSortDirection) DataGridSortDirection {
	switch d {
	case DataGridSortAscending, DataGridSortDescending:
		return d
	default:
		return DataGridSortNone
	}
}

func cloneDataGridSorts(sorts []DataGridSortDescriptor) []DataGridSortDescriptor {
	if len(sorts) == 0 {
		return nil
	}
	out := make([]DataGridSortDescriptor, len(sorts))
	copy(out, sorts)
	return out
}

func dataGridSortsEqual(a, b []DataGridSortDescriptor) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Column != b[i].Column || a[i].ColumnID != b[i].ColumnID || a[i].Direction != b[i].Direction {
			return false
		}
	}
	return true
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
	FilteredEmptyText string
	LoadingText       string
	Sorts             []DataGridSortDescriptor
	MultiSort         bool
	ClientSort        bool
	clientSortSet     bool
	ClientFilter      bool
	clientFilterSet   bool
	Filters           map[int]string
	SortComparator    func(col int, a, b string) int
	FilterMatcher     func(col int, cell, query string) bool
	ColumnOrder       []int
	ColumnReorder     bool
	OnColumnReorder   func(order []int)
	CellEditable      func(row, col int) bool
	ClientEdit        bool
	clientEditSet     bool
	ValidateCellEdit  func(row, col int, value string) string
	OnCellEditStart   func(row, col int)
	OnCellEditCommit  func(row, col int, value string)
	OnCellEditCancel  func(row, col int)
	OnCellEditChange  func(row, col int, value string)
	OnCellEditInvalid func(row, col int, value, message string)
	OnSortChange      func(sorts []DataGridSortDescriptor)
	OnFilterChange    func(col int, query string)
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
	selectedRowFn         func() int
	selectedColFn         func() int
	selectRowFn           func(int) bool
	selectCellFn          func(int, int) bool
	clearSelectionFn      func() bool
	focusedCellFn         func() (int, int)
	focusCellFn           func(int, int) bool
	scrollToCellFn        func(int, int) bool
	columnWidthFn         func(int) float32
	setColumnWidthFn      func(int, float32) bool
	rowCountFn            func() int
	columnCountFn         func() int
	renderedRowCountFn    func() int
	loadingFn             func() bool
	setLoadingFn          func(bool)
	refreshFn             func()
	sortsFn               func() []DataGridSortDescriptor
	setSortsFn            func([]DataGridSortDescriptor) bool
	toggleSortFn          func(int) bool
	clearSortFn           func() bool
	filterFn              func(int) string
	setFilterFn           func(int, string) bool
	clearFilterFn         func(int) bool
	clearFiltersFn        func() bool
	filterCountFn         func() int
	totalRowCountFn       func() int
	isFilteredFn          func() bool
	setRowsFn             func(...[]string) bool
	columnOrderFn         func() []int
	setColumnOrderFn      func([]int) bool
	moveColumnFn          func(int, int) bool
	horizontalOffsetFn    func() float32
	setHorizontalOffsetFn func(float32) bool
	maxHorizontalOffsetFn func() float32
	scrollToColumnFn      func(int) bool
	editingCellFn         func() (int, int)
	isEditingFn           func() bool
	beginEditFn           func(int, int) bool
	commitEditFn          func() bool
	cancelEditFn          func() bool
	editValueFn           func() string
	setEditValueFn        func(string) bool
	editErrorFn           func() string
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

// RowCount returns the current filtered/visible row count.
func (c *DataGridController) RowCount() int {
	if c == nil || c.rowCountFn == nil {
		return 0
	}
	return c.rowCountFn()
}

// TotalRowCount returns the original unfiltered data row count.
func (c *DataGridController) TotalRowCount() int {
	if c == nil || c.totalRowCountFn == nil {
		return 0
	}
	return c.totalRowCountFn()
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

// Sorts returns a copy of the current sort descriptors in precedence order.
func (c *DataGridController) Sorts() []DataGridSortDescriptor {
	if c == nil || c.sortsFn == nil {
		return nil
	}
	return c.sortsFn()
}

// SetSorts replaces the sort descriptors, emits OnSortChange when they change,
// updates header indicators and re-sorts client-side rows when enabled.
func (c *DataGridController) SetSorts(sorts []DataGridSortDescriptor) bool {
	if c == nil || c.setSortsFn == nil {
		return false
	}
	return c.setSortsFn(sorts)
}

// ToggleSort cycles the sortable column asc -> desc -> none (single sort) or
// adds/updates/removes it while preserving other descriptors (multi-sort).
func (c *DataGridController) ToggleSort(col int) bool {
	if c == nil || c.toggleSortFn == nil {
		return false
	}
	return c.toggleSortFn(col)
}

// ClearSort removes all sort descriptors.
func (c *DataGridController) ClearSort() bool {
	if c == nil || c.clearSortFn == nil {
		return false
	}
	return c.clearSortFn()
}

// Filter returns the current filter query for column col.
func (c *DataGridController) Filter(col int) string {
	if c == nil || c.filterFn == nil {
		return ""
	}
	return c.filterFn(col)
}

// SetFilter updates the filter query for a filterable column, emits
// OnFilterChange when changed and re-filters client-side rows when enabled.
func (c *DataGridController) SetFilter(col int, query string) bool {
	if c == nil || c.setFilterFn == nil {
		return false
	}
	return c.setFilterFn(col, query)
}

// ClearFilter clears the filter query for column col.
func (c *DataGridController) ClearFilter(col int) bool {
	if c == nil || c.clearFilterFn == nil {
		return false
	}
	return c.clearFilterFn(col)
}

// ClearFilters clears every column filter.
func (c *DataGridController) ClearFilters() bool {
	if c == nil || c.clearFiltersFn == nil {
		return false
	}
	return c.clearFiltersFn()
}

// FilterCount returns the number of active column filters.
func (c *DataGridController) FilterCount() int {
	if c == nil || c.filterCountFn == nil {
		return 0
	}
	return c.filterCountFn()
}

// IsFiltered reports whether any column filter is active.
func (c *DataGridController) IsFiltered() bool {
	if c == nil || c.isFilteredFn == nil {
		return false
	}
	return c.isFilteredFn()
}

// SetRows replaces the source rows (app-owned data updates), preserving
// filters/sorts and selection when the selected original row still exists.
func (c *DataGridController) SetRows(rows ...[]string) bool {
	if c == nil || c.setRowsFn == nil {
		return false
	}
	return c.setRowsFn(rows...)
}

// ColumnOrder returns the current column order permutation (indices into the
// original column definitions).
func (c *DataGridController) ColumnOrder() []int {
	if c == nil || c.columnOrderFn == nil {
		return nil
	}
	return c.columnOrderFn()
}

// SetColumnOrder replaces the column order permutation, emits
// OnColumnReorder and reflows headers/cells/pinned positions.
func (c *DataGridController) SetColumnOrder(order []int) bool {
	if c == nil || c.setColumnOrderFn == nil {
		return false
	}
	return c.setColumnOrderFn(order)
}

// MoveColumn moves a column by delta positions within its pinned group in
// visual order and emits OnColumnReorder.
func (c *DataGridController) MoveColumn(col, delta int) bool {
	if c == nil || c.moveColumnFn == nil {
		return false
	}
	return c.moveColumnFn(col, delta)
}

// HorizontalOffset returns the current horizontal scroll offset for unpinned
// columns.
func (c *DataGridController) HorizontalOffset() float32 {
	if c == nil || c.horizontalOffsetFn == nil {
		return 0
	}
	return c.horizontalOffsetFn()
}

// MaxHorizontalOffset returns the maximum horizontal scroll offset.
func (c *DataGridController) MaxHorizontalOffset() float32 {
	if c == nil || c.maxHorizontalOffsetFn == nil {
		return 0
	}
	return c.maxHorizontalOffsetFn()
}

// SetHorizontalOffset scrolls unpinned columns horizontally within bounds;
// pinned columns remain fixed.
func (c *DataGridController) SetHorizontalOffset(offset float32) bool {
	if c == nil || c.setHorizontalOffsetFn == nil {
		return false
	}
	return c.setHorizontalOffsetFn(offset)
}

// ScrollToColumn scrolls horizontally to reveal an unpinned column.
func (c *DataGridController) ScrollToColumn(col int) bool {
	if c == nil || c.scrollToColumnFn == nil {
		return false
	}
	return c.scrollToColumnFn(col)
}

// EditingCell returns the row/column currently being edited or (-1,-1).
func (c *DataGridController) EditingCell() (int, int) {
	if c == nil || c.editingCellFn == nil {
		return -1, -1
	}
	return c.editingCellFn()
}

// IsEditing reports whether a cell editor is active.
func (c *DataGridController) IsEditing() bool {
	if c == nil || c.isEditingFn == nil {
		return false
	}
	return c.isEditingFn()
}

// BeginEdit starts inline editing of an editable cell.
func (c *DataGridController) BeginEdit(row, col int) bool {
	if c == nil || c.beginEditFn == nil {
		return false
	}
	return c.beginEditFn(row, col)
}

// CommitEdit validates and commits the active edit; invalid values keep the
// editor open and return false.
func (c *DataGridController) CommitEdit() bool {
	if c == nil || c.commitEditFn == nil {
		return false
	}
	return c.commitEditFn()
}

// CancelEdit cancels the active edit and restores focus to the cell.
func (c *DataGridController) CancelEdit() bool {
	if c == nil || c.cancelEditFn == nil {
		return false
	}
	return c.cancelEditFn()
}

// EditValue returns the current inline editor text.
func (c *DataGridController) EditValue() string {
	if c == nil || c.editValueFn == nil {
		return ""
	}
	return c.editValueFn()
}

// SetEditValue replaces the inline editor text.
func (c *DataGridController) SetEditValue(value string) bool {
	if c == nil || c.setEditValueFn == nil {
		return false
	}
	return c.setEditValueFn(value)
}

// EditError returns the current edit validation error message, if any.
func (c *DataGridController) EditError() string {
	if c == nil || c.editErrorFn == nil {
		return ""
	}
	return c.editErrorFn()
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

type dataGridFilteredEmptyTextOption string

func (o dataGridFilteredEmptyTextOption) applyDataGrid(p *DataGridProps) {
	p.FilteredEmptyText = string(o)
}

// DataGridFilteredEmptyText sets the empty-state text when active filters match
// no rows ("No matching rows").
func DataGridFilteredEmptyText(text string) dataGridFilteredEmptyTextOption {
	return dataGridFilteredEmptyTextOption(text)
}

type dataGridSortsOption []DataGridSortDescriptor

func (o dataGridSortsOption) applyDataGrid(p *DataGridProps) {
	p.Sorts = cloneDataGridSorts([]DataGridSortDescriptor(o))
}

// DataGridSorts seeds the initial sort descriptors in precedence order.
func DataGridSorts(sorts ...DataGridSortDescriptor) dataGridSortsOption {
	return dataGridSortsOption(cloneDataGridSorts(sorts))
}

type dataGridMultiSortOption bool

func (o dataGridMultiSortOption) applyDataGrid(p *DataGridProps) {
	p.MultiSort = bool(o)
}

// DataGridMultiSort enables multi-column sorting while preserving other sort
// descriptors when a header cycles.
func DataGridMultiSort(v bool) dataGridMultiSortOption { return dataGridMultiSortOption(v) }

type dataGridClientSortOption bool

func (o dataGridClientSortOption) applyDataGrid(p *DataGridProps) {
	p.ClientSort = bool(o)
	p.clientSortSet = true
}

// DataGridClientSort enables or disables client-side row reordering from sort
// descriptors (default true; false keeps app-owned row order).
func DataGridClientSort(v bool) dataGridClientSortOption {
	return dataGridClientSortOption(v)
}

type dataGridClientFilterOption bool

func (o dataGridClientFilterOption) applyDataGrid(p *DataGridProps) {
	p.ClientFilter = bool(o)
	p.clientFilterSet = true
}

// DataGridClientFilter enables or disables client-side row filtering from
// column filters (default true; false keeps app-owned rows).
func DataGridClientFilter(v bool) dataGridClientFilterOption {
	return dataGridClientFilterOption(v)
}

type dataGridSortComparatorOption struct {
	fn func(col int, a, b string) int
}

func (o dataGridSortComparatorOption) applyDataGrid(p *DataGridProps) {
	p.SortComparator = o.fn
}

// DataGridSortComparator supplies an optional comparator for client-side sort
// cell values; return <0, 0 or >0 for a before/equal/after b.
func DataGridSortComparator(fn func(col int, a, b string) int) dataGridSortComparatorOption {
	return dataGridSortComparatorOption{fn: fn}
}

type dataGridFilterMatcherOption struct {
	fn func(col int, cell, query string) bool
}

func (o dataGridFilterMatcherOption) applyDataGrid(p *DataGridProps) {
	p.FilterMatcher = o.fn
}

// DataGridFilterMatcher supplies an optional client-side filter matcher
// (default case-insensitive substring containment).
func DataGridFilterMatcher(fn func(col int, cell, query string) bool) dataGridFilterMatcherOption {
	return dataGridFilterMatcherOption{fn: fn}
}

type dataGridFilterOption struct {
	col   int
	query string
}

func (o dataGridFilterOption) applyDataGrid(p *DataGridProps) {
	if p.Filters == nil {
		p.Filters = map[int]string{}
	}
	p.Filters[o.col] = o.query
}

// DataGridFilter seeds one column filter query.
func DataGridFilter(col int, query string) dataGridFilterOption {
	return dataGridFilterOption{col: col, query: query}
}

type dataGridFiltersOption map[int]string

func (o dataGridFiltersOption) applyDataGrid(p *DataGridProps) {
	if len(o) == 0 {
		p.Filters = nil
		return
	}
	p.Filters = make(map[int]string, len(o))
	for k, v := range o {
		p.Filters[k] = v
	}
}

// DataGridFilters seeds multiple column filter queries.
func DataGridFilters(filters map[int]string) dataGridFiltersOption {
	return dataGridFiltersOption(filters)
}

type dataGridSortChangeOption struct {
	fn func([]DataGridSortDescriptor)
}

func (o dataGridSortChangeOption) applyDataGrid(p *DataGridProps) {
	p.OnSortChange = o.fn
}

// DataGridOnSortChange registers the sort-descriptor change callback.
func DataGridOnSortChange(fn func(sorts []DataGridSortDescriptor)) dataGridSortChangeOption {
	return dataGridSortChangeOption{fn: fn}
}

type dataGridFilterChangeOption struct {
	fn func(int, string)
}

func (o dataGridFilterChangeOption) applyDataGrid(p *DataGridProps) {
	p.OnFilterChange = o.fn
}

// DataGridOnFilterChange registers the per-column filter change callback.
func DataGridOnFilterChange(fn func(col int, query string)) dataGridFilterChangeOption {
	return dataGridFilterChangeOption{fn: fn}
}

type dataGridColumnOrderOption []int

func (o dataGridColumnOrderOption) applyDataGrid(p *DataGridProps) {
	p.ColumnOrder = append([]int(nil), o...)
}

// DataGridColumnOrder sets the initial column order permutation.
func DataGridColumnOrder(order ...int) dataGridColumnOrderOption {
	return dataGridColumnOrderOption(append([]int(nil), order...))
}

type dataGridColumnReorderOption bool

func (o dataGridColumnReorderOption) applyDataGrid(p *DataGridProps) {
	p.ColumnReorder = bool(o)
}

// DataGridColumnReorder makes every column reorderable by drag and keyboard.
func DataGridColumnReorder(v bool) dataGridColumnReorderOption {
	return dataGridColumnReorderOption(v)
}

type dataGridColumnReorderCallbackOption struct{ fn func([]int) }

func (o dataGridColumnReorderCallbackOption) applyDataGrid(p *DataGridProps) {
	p.OnColumnReorder = o.fn
}

// DataGridOnColumnReorder registers the column-order callback.
func DataGridOnColumnReorder(fn func(order []int)) dataGridColumnReorderCallbackOption {
	return dataGridColumnReorderCallbackOption{fn: fn}
}

type dataGridCellEditableOption struct{ fn func(int, int) bool }

func (o dataGridCellEditableOption) applyDataGrid(p *DataGridProps) {
	p.CellEditable = o.fn
}

// DataGridCellEditable overrides per-cell editability (default column.Editable).
func DataGridCellEditable(fn func(row, col int) bool) dataGridCellEditableOption {
	return dataGridCellEditableOption{fn: fn}
}

type dataGridClientEditOption bool

func (o dataGridClientEditOption) applyDataGrid(p *DataGridProps) {
	p.ClientEdit = bool(o)
	p.clientEditSet = true
}

// DataGridClientEdit controls whether a valid commit updates local rows
// (default true; false leaves persistence to the app).
func DataGridClientEdit(v bool) dataGridClientEditOption {
	return dataGridClientEditOption(v)
}

type dataGridValidateEditOption struct{ fn func(int, int, string) string }

func (o dataGridValidateEditOption) applyDataGrid(p *DataGridProps) {
	p.ValidateCellEdit = o.fn
}

// DataGridValidateCellEdit validates a cell value; non-empty return marks the
// editor invalid and keeps editing active.
func DataGridValidateCellEdit(fn func(row, col int, value string) string) dataGridValidateEditOption {
	return dataGridValidateEditOption{fn: fn}
}

type dataGridEditStartOption struct{ fn func(int, int) }

func (o dataGridEditStartOption) applyDataGrid(p *DataGridProps) {
	p.OnCellEditStart = o.fn
}

// DataGridOnCellEditStart registers the edit-start callback.
func DataGridOnCellEditStart(fn func(row, col int)) dataGridEditStartOption {
	return dataGridEditStartOption{fn: fn}
}

type dataGridEditCommitOption struct{ fn func(int, int, string) }

func (o dataGridEditCommitOption) applyDataGrid(p *DataGridProps) {
	p.OnCellEditCommit = o.fn
}

// DataGridOnCellEditCommit registers the edit-commit callback.
func DataGridOnCellEditCommit(fn func(row, col int, value string)) dataGridEditCommitOption {
	return dataGridEditCommitOption{fn: fn}
}

type dataGridEditCancelOption struct{ fn func(int, int) }

func (o dataGridEditCancelOption) applyDataGrid(p *DataGridProps) {
	p.OnCellEditCancel = o.fn
}

// DataGridOnCellEditCancel registers the edit-cancel callback.
func DataGridOnCellEditCancel(fn func(row, col int)) dataGridEditCancelOption {
	return dataGridEditCancelOption{fn: fn}
}

type dataGridEditChangeOption struct{ fn func(int, int, string) }

func (o dataGridEditChangeOption) applyDataGrid(p *DataGridProps) {
	p.OnCellEditChange = o.fn
}

// DataGridOnCellEditChange registers the live editor text callback.
func DataGridOnCellEditChange(fn func(row, col int, value string)) dataGridEditChangeOption {
	return dataGridEditChangeOption{fn: fn}
}

type dataGridEditInvalidOption struct {
	fn func(int, int, string, string)
}

func (o dataGridEditInvalidOption) applyDataGrid(p *DataGridProps) {
	p.OnCellEditInvalid = o.fn
}

// DataGridOnCellEditInvalid registers the validation-failure callback.
func DataGridOnCellEditInvalid(fn func(row, col int, value, message string)) dataGridEditInvalidOption {
	return dataGridEditInvalidOption{fn: fn}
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
	_ DataGridOption = DataGridFilteredEmptyText("")
	_ DataGridOption = DataGridSorts()
	_ DataGridOption = DataGridMultiSort(true)
	_ DataGridOption = DataGridClientSort(true)
	_ DataGridOption = DataGridClientFilter(true)
	_ DataGridOption = DataGridSortComparator(nil)
	_ DataGridOption = DataGridFilterMatcher(nil)
	_ DataGridOption = DataGridFilter(0, "")
	_ DataGridOption = DataGridFilters(nil)
	_ DataGridOption = DataGridOnSortChange(nil)
	_ DataGridOption = DataGridOnFilterChange(nil)
	_ DataGridOption = DataGridColumnOrder()
	_ DataGridOption = DataGridColumnReorder(true)
	_ DataGridOption = DataGridOnColumnReorder(nil)
	_ DataGridOption = DataGridCellEditable(nil)
	_ DataGridOption = DataGridClientEdit(true)
	_ DataGridOption = DataGridValidateCellEdit(nil)
	_ DataGridOption = DataGridOnCellEditStart(nil)
	_ DataGridOption = DataGridOnCellEditCommit(nil)
	_ DataGridOption = DataGridOnCellEditCancel(nil)
	_ DataGridOption = DataGridOnCellEditChange(nil)
	_ DataGridOption = DataGridOnCellEditInvalid(nil)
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
	col           int
	btn           *wenyi.Element
	content       *wenyi.Element
	label         *wenyi.Element
	sort          *wenyi.Element
	handle        *wenyi.Element
	filterHolder  *wenyi.Element
	filterBtn     *wenyi.Element
	filterPopover *Popover
	filterInput   *wenyi.Element
	filterOpen    bool
	hover         bool
	pressed       bool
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

func normalizeDataGridSorts(sorts []DataGridSortDescriptor, columns []DataGridColumn, multi bool) []DataGridSortDescriptor {
	if len(sorts) == 0 || len(columns) == 0 {
		return nil
	}
	out := make([]DataGridSortDescriptor, 0, len(sorts))
	seen := map[int]bool{}
	for _, d := range sorts {
		dir := normalizeDataGridSortDirection(d.Direction)
		if dir == DataGridSortNone {
			continue
		}
		col := d.Column
		if d.ColumnID != "" && (col < 0 || col >= len(columns) || columns[col].ID != d.ColumnID) {
			for i := range columns {
				if columns[i].ID == d.ColumnID {
					col = i
					break
				}
			}
		}
		if col < 0 || col >= len(columns) || seen[col] {
			continue
		}
		seen[col] = true
		out = append(out, DataGridSortDescriptor{Column: col, ColumnID: columns[col].ID, Direction: dir})
		if !multi {
			break
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func defaultDataGridCompare(a, b string) int {
	ta := strings.TrimSpace(a)
	tb := strings.TrimSpace(b)
	fa, erra := strconv.ParseFloat(ta, 64)
	fb, errb := strconv.ParseFloat(tb, 64)
	if erra == nil && errb == nil {
		switch {
		case fa < fb:
			return -1
		case fa > fb:
			return 1
		default:
			return 0
		}
	}
	la := strings.ToLower(ta)
	lb := strings.ToLower(tb)
	return strings.Compare(la, lb)
}

func defaultDataGridFilterMatch(cell, query string) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	return strings.Contains(strings.ToLower(cell), q)
}

func dataGridViewportWidth(root *wenyi.Element, props DataGridProps, borderW float32) float32 {
	w := props.Width
	if w <= 0 {
		if root != nil && root.Valid() {
			if rect, err := root.Layout(); err == nil && rect.W > 0 {
				w = rect.W
			} else if parent, ok, err := root.Parent(); err == nil && ok && parent != nil && parent.Valid() {
				if rect, err := parent.Layout(); err == nil && rect.W > 0 {
					w = rect.W
				}
			}
			if w <= 0 {
				if scene := findSceneRoot(root); scene != nil && scene.Valid() {
					if rect, err := scene.Layout(); err == nil && rect.W > 0 {
						w = rect.W
					} else if app := root.App(); app != nil {
						for _, win := range app.Windows() {
							if win == nil {
								continue
							}
							wr := win.Root()
							if wr == nil || !wr.Valid() || wr.Handle() != scene.Handle() {
								continue
							}
							if info, err := win.ScaleInfo(); err == nil && info.LayoutWidth > 0 {
								w = float32(info.LayoutWidth)
							}
						}
					}
				}
			}
		}
	}
	if w <= 0 {
		return 0
	}
	if borderW > 0 && w > 2*borderW {
		w -= 2 * borderW
	}
	return w
}

// DataGrid builds a read-only Fluent DataGrid/Table: column definitions with
// stable/clamped widths, ellipsis or wrapped cells with variable row heights,
// sortable/filterable headers with sort indicators and anchored filter
// popovers, pointer-resizable columns, virtualized rows in a native scrolling
// ScrollArea with a bounded reusable row-slot pool, row or cell selection,
// empty/loading/filtered-empty states, roving keyboard grid navigation
// (arrows/Home/End/Enter/Space), client-side sorting/filtering with custom
// comparators/matchers and List/ListItem a11y fallback semantics.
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
	if metrics.SortIconSize <= 0 {
		metrics.SortIconSize = 12
	}
	if metrics.FilterButtonSize <= 0 {
		metrics.FilterButtonSize = 20
	}
	if metrics.FilterPopupWidth <= 0 {
		metrics.FilterPopupWidth = 220
	}
	if metrics.ColumnResizeStep <= 0 {
		metrics.ColumnResizeStep = 16
	}
	if metrics.HorizontalScrollbarHeight <= 0 {
		metrics.HorizontalScrollbarHeight = 12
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
	filteredEmptyText := props.FilteredEmptyText
	if filteredEmptyText == "" {
		filteredEmptyText = "No matching rows"
	}
	loadingText := props.LoadingText
	if loadingText == "" {
		loadingText = "Loading..."
	}
	selectionMode := normalizeDataGridSelectionMode(props.SelectionMode)
	columns := cloneDataGridColumns(props.Columns)
	allRows := cloneDataGridRows(props.Rows)
	colCount := len(columns)
	allRowCount := len(allRows)
	clientSort := true
	if props.clientSortSet {
		clientSort = props.ClientSort
	}
	clientFilter := true
	if props.clientFilterSet {
		clientFilter = props.ClientFilter
	}
	multiSort := props.MultiSort
	sorts := normalizeDataGridSorts(props.Sorts, columns, multiSort)
	filters := map[int]string{}
	for col, query := range props.Filters {
		if col >= 0 && col < colCount && strings.TrimSpace(query) != "" {
			filters[col] = query
		}
	}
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
	pins := make([]DataGridPin, colCount)
	for i, col := range columns {
		pins[i] = normalizeDataGridPin(col.Pinned)
	}
	order := make([]int, colCount)
	for i := range order {
		order[i] = i
	}
	if len(props.ColumnOrder) == colCount {
		seen := make([]bool, colCount)
		valid := true
		for _, idx := range props.ColumnOrder {
			if idx < 0 || idx >= colCount || seen[idx] {
				valid = false
				break
			}
			seen[idx] = true
		}
		if valid {
			copy(order, props.ColumnOrder)
		}
	}
	colOffsets := make([]float32, colCount)
	colLocalOffsets := make([]float32, colCount)
	pinnedLeftW := float32(0)
	pinnedRightW := float32(0)
	middleTotalW := float32(0)
	viewportW := float32(0)
	maxHOffset := float32(0)
	hOffset := float32(0)
	updatingHScroll := false

	cellTextOrig := func(orig, col int) string {
		if orig < 0 || orig >= len(allRows) || col < 0 || col >= colCount {
			return ""
		}
		if col < len(allRows[orig]) {
			return allRows[orig][col]
		}
		return ""
	}
	var viewRows []int
	viewCellText := func(viewRow, col int) string {
		if viewRow < 0 || viewRow >= len(viewRows) {
			return ""
		}
		return cellTextOrig(viewRows[viewRow], col)
	}
	hasActiveFilters := func() bool {
		for _, query := range filters {
			if strings.TrimSpace(query) != "" {
				return true
			}
		}
		return false
	}
	computeViewRows := func() []int {
		out := make([]int, 0, allRowCount)
		for orig := 0; orig < allRowCount; orig++ {
			keep := true
			if clientFilter && len(filters) > 0 {
				for col, query := range filters {
					if strings.TrimSpace(query) == "" {
						continue
					}
					cell := cellTextOrig(orig, col)
					match := false
					if props.FilterMatcher != nil {
						match = props.FilterMatcher(col, cell, query)
					} else {
						match = defaultDataGridFilterMatch(cell, query)
					}
					if !match {
						keep = false
						break
					}
				}
			}
			if keep {
				out = append(out, orig)
			}
		}
		if clientSort && len(sorts) > 0 {
			sort.SliceStable(out, func(i, j int) bool {
				aOrig, bOrig := out[i], out[j]
				for _, d := range sorts {
					if d.Column < 0 || d.Column >= colCount {
						continue
					}
					a := cellTextOrig(aOrig, d.Column)
					b := cellTextOrig(bOrig, d.Column)
					cmp := 0
					if props.SortComparator != nil {
						cmp = props.SortComparator(d.Column, a, b)
					} else {
						cmp = defaultDataGridCompare(a, b)
					}
					if cmp == 0 {
						continue
					}
					if d.Direction == DataGridSortDescending {
						cmp = -cmp
					}
					return cmp < 0
				}
				return false
			})
		}
		return out
	}
	viewRows = computeViewRows()
	rowCount := len(viewRows)
	viewIndexForOrig := func(orig int) int {
		if orig < 0 {
			return -1
		}
		for i, o := range viewRows {
			if o == orig {
				return i
			}
		}
		return -1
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
	_ = applyScrollbarStyle(scroll, k.scrollbarSpec(), true)
	hscroll := wenyi.NewScrollBar(root, false, 0, 0, 1, metrics.HorizontalScrollbarHeight, wenyi.NewStyle().
		Display(wenyi.DisplayNone).
		WidthPercent(100).
		Height(metrics.HorizontalScrollbarHeight).
		FlexShrink(0))
	setElementDebugName(hscroll, debugChildName(debugRoot, "hscroll"))
	_ = applyScrollbarStyle(hscroll, k.scrollbarSpec(), false)
	_ = hscroll.SetA11y(wenyi.A11yRoleNone, "", "")
	_ = hscroll.SetMany(map[wenyi.Property]wenyi.Value{
		wenyi.PropA11yFlags: wenyi.UintValue(uint64(wenyi.A11yFlagHidden)),
	})
	_ = hscroll.SetVisible(false)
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

	selectedOrig := -1
	selectedRow := -1
	selectedCol := -1
	if props.selectedRowSet && props.SelectedRow >= 0 && props.SelectedRow < allRowCount {
		selectedOrig = props.SelectedRow
		selectedRow = viewIndexForOrig(selectedOrig)
	}
	if selectionMode == DataGridSelectionNone {
		selectedOrig = -1
		selectedRow = -1
		selectedCol = -1
	} else if selectionMode == DataGridSelectionRow {
		selectedCol = -1
	} else if selectedOrig >= 0 {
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
	headerPressedCol := -1
	headerPressX := float32(0)
	headerDragging := false
	pendingTabRow := -1
	pendingTabCol := -1
	pendingEditorFocus := false
	pendingFocusRestore := false
	focusWatchSub := (*wenyi.Subscription)(nil)
	var closeFocusWatch func()
	closeFocusWatch = func() {
		if focusWatchSub != nil {
			_ = focusWatchSub.Close()
			focusWatchSub = nil
		}
	}
	watchPendingFocus := func() {
		if focusWatchSub != nil {
			return
		}
		scene := findSceneRoot(root)
		if scene == nil || !scene.Valid() {
			return
		}
		focusWatchSub, _ = scene.Subscribe(wenyi.EventClassMask(wenyi.EventClassFocus), wenyi.EventFocusChanged, func(ev wenyi.Event) {
			if isCapturePhase(ev) {
				return
			}
			if !root.Valid() {
				pendingFocusRestore = false
				closeFocusWatch()
				return
			}
			if findFocusedElement(scene) == nil {
				return
			}
			// Another control (inside or outside the grid) took native focus;
			// never steal it back when scrolling later brings the old cell in.
			pendingFocusRestore = false
			closeFocusWatch()
		})
	}
	var ensureDragSubs func()
	clientEdit := true
	if props.clientEditSet {
		clientEdit = props.ClientEdit
	}
	editingRow := -1
	editingCol := -1
	editingOrig := -1
	editingValue := ""
	editingError := ""
	var editorHost, editorInput *wenyi.Element
	var staleEditors []*wenyi.Element
	estimatedViewportH := dataGridViewportHeight(root, props, metrics, headerH)

	var (
		rebuildColumnLayout  func(bool)
		recomputeRowHeights  func()
		applyHeaderCell      func(*dataGridHeaderCell)
		applyCellStyle       func(*dataGridRowSlot, *dataGridCellVisual)
		updateFocusable      func()
		updateWindow         func(bool)
		currentViewportH     func() float32
		scrollToOffset       func(float32)
		ensureRowVisible     func(int)
		notifySelection      func()
		setSelection         func(int, int, bool) bool
		updateHeaderCells    func()
		updateStateViews     func()
		moveFocus            func(int, int, bool, bool) bool
		handleCellPointer    func(*dataGridRowSlot, int, wenyi.Event)
		handleCellKey        func(*dataGridRowSlot, int, wenyi.Event)
		handleCellHover      func(*dataGridRowSlot, int, bool)
		handleCellPress      func(*dataGridRowSlot, int, bool)
		handleHeaderPointer  func(*dataGridHeaderCell, wenyi.Event)
		handleHeaderKey      func(*dataGridHeaderCell, wenyi.Event)
		handleHeaderHover    func(*dataGridHeaderCell, bool)
		handleHeaderPress    func(*dataGridHeaderCell, bool)
		ensureSlots          func(int)
		createRowSlot        func(int) *dataGridRowSlot
		setColumnWidth       func(int, float32, bool) bool
		resizeColumnBy       func(int, float32) bool
		applyView            func(bool)
		toggleSort           func(int) bool
		setColumnFilter      func(int, string, bool) bool
		clearAllFilters      func() bool
		setHorizontalOffset  func(float32, bool) bool
		ensureColumnVisible  func(int)
		visualOrderCols      func() []int
		samePinnedGroup      func(int, int) bool
		reorderColumnsVisual func(int, int) bool
		moveColumnBy         func(int, int) bool
		cleanupStaleEditors  func()
		clearDebugTree       func(*wenyi.Element)
		beginEdit            func(int, int) bool
		commitEdit           func(bool) bool
		cancelEdit           func() bool
		applyEditorState     func()
		positionEditor       func()
		focusCellElement     func(int, int)
	)

	notifySelection = func() {
		if props.OnSelectionChange != nil {
			props.OnSelectionChange(selectedRow, selectedCol)
		}
	}

	setSelection = func(row, col int, notify bool) bool {
		if row < 0 || row >= rowCount || row >= len(viewRows) {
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
		orig := viewRows[row]
		changed := orig != selectedOrig || newCol != selectedCol
		selectedOrig = orig
		selectedRow = row
		selectedCol = newCol
		if notify && changed {
			notifySelection()
		}
		return true
	}

	visualOrderCols = func() []int {
		out := make([]int, 0, colCount)
		for _, idx := range order {
			if pins[idx] == DataGridPinLeft {
				out = append(out, idx)
			}
		}
		for _, idx := range order {
			if pins[idx] == DataGridPinNone {
				out = append(out, idx)
			}
		}
		for _, idx := range order {
			if pins[idx] == DataGridPinRight {
				out = append(out, idx)
			}
		}
		return out
	}
	samePinnedGroup = func(a, b int) bool {
		if a < 0 || a >= colCount || b < 0 || b >= colCount {
			return false
		}
		return pins[a] == pins[b]
	}
	rebuildColumnLayout = func(updateVisuals bool) {
		vp := dataGridViewportWidth(root, props, borderW)
		if vp <= 0 {
			vp = 0
			for _, w := range widths {
				vp += w
			}
		}
		viewportW = vp
		pinnedLeftW = 0
		pinnedRightW = 0
		middleTotalW = 0
		x := float32(0)
		for _, idx := range order {
			if pins[idx] == DataGridPinLeft {
				colOffsets[idx] = x
				x += widths[idx]
			}
		}
		pinnedLeftW = x
		x = 0
		for _, idx := range order {
			if pins[idx] == DataGridPinNone {
				colLocalOffsets[idx] = x
				x += widths[idx]
			}
		}
		middleTotalW = x
		x = 0
		for _, idx := range order {
			if pins[idx] == DataGridPinRight {
				colLocalOffsets[idx] = x
				x += widths[idx]
			}
		}
		pinnedRightW = x
		middleViewportW := viewportW - pinnedLeftW - pinnedRightW
		if middleViewportW < 0 {
			middleViewportW = 0
		}
		maxHOffset = middleTotalW - middleViewportW
		if maxHOffset < 0 {
			maxHOffset = 0
		}
		if hOffset < 0 {
			hOffset = 0
		}
		if hOffset > maxHOffset {
			hOffset = maxHOffset
		}
		for _, idx := range order {
			switch pins[idx] {
			case DataGridPinLeft:
				// colOffsets already set
			case DataGridPinRight:
				colOffsets[idx] = viewportW - pinnedRightW + colLocalOffsets[idx]
			default:
				colOffsets[idx] = pinnedLeftW + colLocalOffsets[idx] - hOffset
			}
		}
		if hscroll != nil && hscroll.Valid() {
			if maxHOffset > 0.5 {
				_ = hscroll.SetStyle(wenyi.NewStyle().
					Display(wenyi.DisplayBlock).
					WidthPercent(100).
					Height(metrics.HorizontalScrollbarHeight).
					FlexShrink(0))
				_ = hscroll.SetVisible(true)
				updatingHScroll = true
				_ = hscroll.SetMinimum(0)
				_ = hscroll.SetMaximum(float64(maxHOffset))
				if math.Abs(float64(hscroll.FloatValue())-float64(hOffset)) > 0.001 {
					_ = hscroll.SetValue(float64(hOffset))
				}
				updatingHScroll = false
			} else {
				_ = hscroll.SetStyle(wenyi.NewStyle().
					Display(wenyi.DisplayNone).
					WidthPercent(100).
					Height(metrics.HorizontalScrollbarHeight).
					FlexShrink(0))
				_ = hscroll.SetVisible(false)
			}
		}
		if updateVisuals {
			if updateHeaderCells != nil {
				updateHeaderCells()
			}
			if applyCellStyle != nil {
				for _, slot := range slots {
					if slot == nil || slot.rowIndex < 0 {
						continue
					}
					for _, cell := range slot.cells {
						applyCellStyle(slot, cell)
					}
				}
			}
			if positionEditor != nil {
				positionEditor()
			}
		}
	}
	rebuildColumnLayout(false)

	setHorizontalOffset = func(offset float32, notify bool) bool {
		_ = notify
		if math.IsNaN(float64(offset)) || math.IsInf(float64(offset), 0) {
			return false
		}
		if offset < 0 {
			offset = 0
		}
		if offset > maxHOffset {
			offset = maxHOffset
		}
		if math.Abs(float64(offset-hOffset)) < 0.001 {
			return false
		}
		hOffset = offset
		rebuildColumnLayout(true)
		return true
	}
	ensureColumnVisible = func(col int) {
		if col < 0 || col >= colCount || pins[col] != DataGridPinNone {
			return
		}
		middleViewportW := viewportW - pinnedLeftW - pinnedRightW
		if middleViewportW <= 0 || maxHOffset <= 0 {
			return
		}
		start := colLocalOffsets[col]
		end := start + widths[col]
		target := hOffset
		if start < hOffset {
			target = start
		} else if end > hOffset+middleViewportW {
			target = end - middleViewportW
		}
		if target < 0 {
			target = 0
		}
		if target > maxHOffset {
			target = maxHOffset
		}
		if math.Abs(float64(target-hOffset)) > 0.001 {
			hOffset = target
			rebuildColumnLayout(true)
		}
	}
	reorderColumnsVisual = func(dragCol, targetCol int) bool {
		if dragCol < 0 || dragCol >= colCount || targetCol < 0 || targetCol >= colCount || dragCol == targetCol {
			return false
		}
		if !samePinnedGroup(dragCol, targetCol) {
			return false
		}
		vis := visualOrderCols()
		dragIdx, targetIdx := -1, -1
		for i, c := range vis {
			if c == dragCol {
				dragIdx = i
			}
			if c == targetCol {
				targetIdx = i
			}
		}
		if dragIdx < 0 || targetIdx < 0 {
			return false
		}
		next := append([]int(nil), vis[:dragIdx]...)
		next = append(next, vis[dragIdx+1:]...)
		next = append(next[:targetIdx], append([]int{dragCol}, next[targetIdx:]...)...)
		copy(order, next)
		rebuildColumnLayout(false)
		updateHeaderCells()
		updateWindow(false)
		if positionEditor != nil {
			positionEditor()
		}
		if props.OnColumnReorder != nil {
			props.OnColumnReorder(append([]int(nil), order...))
		}
		return true
	}
	moveColumnBy = func(col, delta int) bool {
		if col < 0 || col >= colCount || delta == 0 {
			return false
		}
		vis := visualOrderCols()
		idx := -1
		for i, c := range vis {
			if c == col {
				idx = i
				break
			}
		}
		if idx < 0 {
			return false
		}
		targetIdx := idx + delta
		if targetIdx < 0 || targetIdx >= len(vis) {
			return false
		}
		return reorderColumnsVisual(col, vis[targetIdx])
	}
	resizeColumnBy = func(col int, delta float32) bool {
		if col < 0 || col >= colCount || !columns[col].Resizable {
			return false
		}
		return setColumnWidth(col, widths[col]+delta, true)
	}
	hscroll.OnValueChange(func(v float64) {
		if updatingHScroll {
			return
		}
		if hscroll != nil && hscroll.Valid() && math.Abs(float64(hscroll.FloatValue())-v) > 0.5 {
			return
		}
		setHorizontalOffset(float32(v), false)
	})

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
					text := viewCellText(r, c)
					lines := 0
					for _, line := range strings.Split(text, "\n") {
						if line == "" {
							lines++
							continue
						}
						estW := estimateTextWidth(line, bodyFontSize)
						n := int(math.Ceil(float64(estW / avail)))
						if n < 1 {
							n = 1
						}
						lines += n
					}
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
		padLeft := metrics.CellPaddingH
		padRight := metrics.CellPaddingH
		if col.Filterable {
			padRight += metrics.FilterButtonSize + 4
		}
		if col.Resizable {
			padRight += metrics.ResizeHandleWidth
		}
		sortDir := DataGridSortNone
		for _, d := range sorts {
			if d.Column == cell.col {
				sortDir = d.Direction
				break
			}
		}
		avail := widths[cell.col] - padLeft - padRight - 2
		if col.Sortable {
			avail -= metrics.SortIconSize + 4
		}
		if avail < 1 {
			avail = 1
		}
		headerZ := int32(1)
		if pins[cell.col] != DataGridPinNone {
			headerZ = 2
		}
		geom := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(justify).
			Gap(0).
			Absolute().
			Left(colOffsets[cell.col]).Top(0).
			Width(widths[cell.col]).Height(headerH).
			PaddingTRBL(0, padRight, 0, padLeft).
			Background(p.Background2).
			BorderWidth(1).
			BorderColor(clearStroke).
			Radius(0).
			FlexShrink(0).
			ZIndex(headerZ).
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
			Gap(4).
			WidthPercent(100).
			FlexGrow(1).
			FlexShrink(1))
		_ = cell.label.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayBlock).Width(avail).FlexShrink(1))
		_ = cell.label.SetText(col.Header)
		_ = cell.label.SetTextStyle(wenyi.NewTextStyle().
			Size(bodyFontSize).LineHeight(lineH).Color(fg).
			Align(textAlign).Wrap(false))
		if cell.sort != nil && cell.sort.Valid() {
			if col.Sortable && sortDir != DataGridSortNone {
				iconName := IconChevronUp
				if sortDir == DataGridSortDescending {
					iconName = IconChevronDown
				}
				resolved := k.resolveIcon(iconName, fonts)
				_ = cell.sort.SetStyle(wenyi.NewStyle().
					Display(wenyi.DisplayBlock).
					Width(metrics.SortIconSize).
					Height(lineH).
					FlexShrink(0))
				_ = cell.sort.SetText(resolved.Text)
				_ = cell.sort.SetTextStyle(wenyi.NewTextStyle().
					Font(resolved.Font).
					Size(metrics.SortIconSize).
					LineHeight(lineH).
					Color(fg).
					Align(wenyi.TextAlignCenter))
				_ = cell.sort.SetVisible(true)
			} else {
				_ = cell.sort.SetVisible(false)
			}
		}
		if cell.handle != nil && cell.handle.Valid() {
			_ = cell.handle.SetVisible(col.Resizable)
		}
		name := col.Header
		if name == "" {
			name = fmt.Sprintf("Column %d", cell.col+1)
		}
		if cell.filterHolder != nil && cell.filterHolder.Valid() {
			if col.Filterable {
				fx := colOffsets[cell.col] + widths[cell.col] - metrics.ResizeHandleWidth - metrics.FilterButtonSize - 2
				if fx < colOffsets[cell.col] {
					fx = colOffsets[cell.col]
				}
				_ = cell.filterHolder.SetStyle(wenyi.NewStyle().
					Display(wenyi.DisplayRow).
					AlignItems(wenyi.AlignCenter).
					JustifyContent(wenyi.JustifyCenter).
					Absolute().
					Left(fx).
					Top((headerH - metrics.FilterButtonSize) * 0.5).
					Width(metrics.FilterButtonSize).
					Height(metrics.FilterButtonSize).
					ZIndex(3))
				_ = cell.filterHolder.SetVisible(true)
				if cell.filterBtn != nil && cell.filterBtn.Valid() {
					query := filters[cell.col]
					desc := ""
					if strings.TrimSpace(query) != "" {
						desc = "Active filter: " + query
					}
					_ = cell.filterBtn.SetA11y(wenyi.A11yRoleButton, "Filter "+name, desc)
					flags := uint32(0)
					if cell.filterOpen {
						flags |= wenyi.A11yFlagExpanded
					}
					setButtonA11yFlags(cell.filterBtn, flags, wenyi.A11yFlagExpanded)
				}
			} else {
				_ = cell.filterHolder.SetVisible(false)
			}
		}
		desc := "Column header"
		if col.Sortable {
			switch sortDir {
			case DataGridSortAscending:
				desc += ", sorted ascending"
			case DataGridSortDescending:
				desc += ", sorted descending"
			}
		}
		if col.Filterable && strings.TrimSpace(filters[cell.col]) != "" {
			desc += ", filtered"
		}
		_ = cell.btn.SetA11y(wenyi.A11yRoleButton, name, desc)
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
		text := viewCellText(rowIdx, colIdx)
		justify := dataGridAlignJustify(col.Align)
		textAlign := dataGridAlignText(col.Align)
		avail := widths[colIdx] - 2*metrics.CellPaddingH - 2
		if avail < 1 {
			avail = 1
		}
		rowSelected := selectionMode == DataGridSelectionRow && selectedRow == rowIdx
		cellSelected := selectionMode == DataGridSelectionCell && selectedRow == rowIdx && selectedCol == colIdx
		isSelected := rowSelected || cellSelected
		restBg := p.Background1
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
		focusedVisible := cell.btn.Focused() && cell.btn.FocusVisible()
		if rowIdx == focusRow && colIdx == focusCol && focusedVisible {
			borderCol = p.StrokeFocus2
		}
		cellZ := int32(1)
		if pins[colIdx] != DataGridPinNone {
			cellZ = 2
		}
		geom := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(justify).
			Gap(0).
			Absolute().
			Left(colOffsets[colIdx]).Top(0).
			Width(widths[colIdx]).Height(rowH).
			PaddingTRBL(metrics.CellPaddingV, metrics.CellPaddingH, metrics.CellPaddingV, metrics.CellPaddingH).
			Background(restBg).
			BorderWidth(1).
			BorderColor(borderCol).
			Radius(0).
			FlexShrink(0).
			ZIndex(cellZ).
			Cursor(wenyi.CursorArrow)
		_ = cell.btn.SetStyle(geom)
		_ = cell.btn.SetHoverStyle(geom.Background(hoverBg))
		_ = cell.btn.SetPressedStyle(geom.Background(pressedBg))
		if focusedVisible {
			_ = cell.btn.SetStateStyle(wenyi.StateFocus, geom.Background(restBg).BorderColor(p.StrokeFocus2))
		} else {
			_ = cell.btn.SetStateStyle(wenyi.StateFocus, geom.Background(restBg))
		}
		_ = cell.btn.SetDisabledStyle(geom.Background(p.Background1))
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
				Gap(0).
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
				if v && pendingEditorFocus {
					pendingEditorFocus = false
					if editorInput != nil && editorInput.Valid() {
						_ = editorInput.Focus()
					}
					return
				}
				if v && pendingTabRow >= 0 {
					row, col := pendingTabRow, pendingTabCol
					pendingTabRow = -1
					pendingTabCol = -1
					moveFocus(row, col, true, true)
					return
				}
				if !v || slot.rowIndex < 0 {
					return
				}
				focusRow = slot.rowIndex
				focusCol = c
				pendingFocusRestore = false
				closeFocusWatch()
				updateFocusable()
				for _, cell := range slot.cells {
					applyCellStyle(slot, cell)
				}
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
		} else if rowCount == 0 || colCount == 0 {
			msg := emptyText
			if colCount == 0 {
				msg = "No columns"
			} else if allRowCount > 0 && hasActiveFilters() {
				msg = filteredEmptyText
			}
			_ = emptyLabel.SetText(msg)
			_ = emptyState.SetA11y(wenyi.A11yRoleStatus, msg, "")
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
		// Reconcile native focus across virtual slot recycling: remember any
		// focused cell button, rebind the window, then focus the logical
		// focused cell's new slot (or blur/restore when it returns).
		hadNativeFocus := false
		var focusedCellBtn *wenyi.Element
		for _, slot := range slots {
			if slot == nil {
				continue
			}
			for _, cell := range slot.cells {
				if cell != nil && cell.btn != nil && cell.btn.Valid() && cell.btn.Focused() {
					hadNativeFocus = true
					focusedCellBtn = cell.btn
					break
				}
			}
			if hadNativeFocus {
				break
			}
		}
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
		if pendingFocusRestore && !hadNativeFocus {
			if focused := findFocusedElement(findSceneRoot(root)); focusedIsExternal(focused, root) {
				pendingFocusRestore = false
				closeFocusWatch()
			}
		}
		if hadNativeFocus || pendingFocusRestore {
			var target *wenyi.Element
			for _, slot := range slots {
				if slot == nil || slot.rowIndex != focusRow {
					continue
				}
				for _, cell := range slot.cells {
					if cell != nil && cell.col == focusCol && cell.btn != nil && cell.btn.Valid() {
						target = cell.btn
						break
					}
				}
				if target != nil {
					break
				}
			}
			if target != nil {
				pendingFocusRestore = false
				closeFocusWatch()
				_ = target.Focus()
			} else {
				if focusedCellBtn != nil && focusedCellBtn.Valid() && focusedCellBtn.Focused() {
					_ = focusedCellBtn.Blur()
				}
				pendingFocusRestore = true
				watchPendingFocus()
			}
		}
		if positionEditor != nil {
			positionEditor()
		}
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

	applyView = func(restoreFocus bool) {
		oldSelectedRow := selectedRow
		viewRows = computeViewRows()
		rowCount = len(viewRows)
		selectedRow = viewIndexForOrig(selectedOrig)
		if editingRow >= 0 {
			if newRow := viewIndexForOrig(editingOrig); newRow >= 0 {
				editingRow = newRow
			} else {
				oldRow, oldCol := editingRow, editingCol
				if editorHost != nil && editorHost.Valid() {
					hideElementTree(editorHost)
					_ = editorHost.SetVisible(false)
					clearDebugTree(editorHost)
					staleEditors = append(staleEditors, editorHost)
				}
				editorHost = nil
				editorInput = nil
				editingRow = -1
				editingCol = -1
				editingOrig = -1
				editingValue = ""
				editingError = ""
				if props.OnCellEditCancel != nil {
					props.OnCellEditCancel(oldRow, oldCol)
				}
			}
		}
		if rowCount == 0 {
			focusRow = 0
		} else {
			if focusRow >= rowCount {
				focusRow = rowCount - 1
			}
			if focusRow < 0 {
				focusRow = 0
			}
			if selectedRow >= 0 && oldSelectedRow < 0 {
				focusRow = selectedRow
			}
		}
		if colCount == 0 {
			focusCol = 0
		} else {
			if focusCol >= colCount {
				focusCol = colCount - 1
			}
			if focusCol < 0 {
				focusCol = 0
			}
		}
		recomputeRowHeights()
		updateHeaderCells()
		updateWindow(false)
		if restoreFocus && selectedRow >= 0 {
			ensureRowVisible(selectedRow)
			updateWindow(false)
		}
	}

	toggleSort = func(col int) bool {
		if col < 0 || col >= colCount || !columns[col].Sortable {
			return false
		}
		idx := -1
		for i, d := range sorts {
			if d.Column == col {
				idx = i
				break
			}
		}
		var next []DataGridSortDescriptor
		if multiSort {
			next = cloneDataGridSorts(sorts)
			if idx >= 0 {
				if next[idx].Direction == DataGridSortAscending {
					next[idx].Direction = DataGridSortDescending
				} else {
					next = append(next[:idx], next[idx+1:]...)
				}
			} else {
				next = append(next, DataGridSortDescriptor{Column: col, ColumnID: columns[col].ID, Direction: DataGridSortAscending})
			}
		} else {
			if idx >= 0 && sorts[idx].Direction == DataGridSortAscending {
				next = []DataGridSortDescriptor{{Column: col, ColumnID: columns[col].ID, Direction: DataGridSortDescending}}
			} else if idx >= 0 && sorts[idx].Direction == DataGridSortDescending {
				next = nil
			} else {
				next = []DataGridSortDescriptor{{Column: col, ColumnID: columns[col].ID, Direction: DataGridSortAscending}}
			}
		}
		next = normalizeDataGridSorts(next, columns, multiSort)
		if dataGridSortsEqual(sorts, next) {
			return false
		}
		sorts = next
		if props.OnSortChange != nil {
			props.OnSortChange(cloneDataGridSorts(sorts))
		}
		if clientSort {
			applyView(false)
		} else {
			updateHeaderCells()
		}
		return true
	}

	setColumnFilter = func(col int, query string, notify bool) bool {
		if col < 0 || col >= colCount || !columns[col].Filterable {
			return false
		}
		old := filters[col]
		if old == query {
			return false
		}
		if strings.TrimSpace(query) == "" {
			delete(filters, col)
		} else {
			filters[col] = query
		}
		if cell := headerCells[col]; cell != nil {
			if cell.filterInput != nil && cell.filterInput.Valid() && cell.filterInput.Text() != query {
				_ = cell.filterInput.SetText(query)
			}
			applyHeaderCell(cell)
		}
		if clientFilter {
			applyView(true)
		} else {
			updateStateViews()
			updateWindow(false)
		}
		if notify && props.OnFilterChange != nil {
			props.OnFilterChange(col, query)
		}
		return true
	}

	clearAllFilters = func() bool {
		changed := false
		for c := 0; c < colCount; c++ {
			if _, ok := filters[c]; ok {
				if setColumnFilter(c, "", true) {
					changed = true
				}
			}
		}
		return changed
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
		ensureColumnVisible(col)
		ensureRowVisible(row)
		updateWindow(false)
		if focusElement {
			focusCellElement(row, col)
		}
		return true
	}

	clearDebugTree = func(el *wenyi.Element) {
		if el == nil || !el.Valid() {
			return
		}
		_ = el.SetDebugName("")
		children, err := el.Children()
		if err != nil {
			return
		}
		for _, child := range children {
			clearDebugTree(child)
		}
	}
	cleanupStaleEditors = func() {
		if len(staleEditors) == 0 {
			return
		}
		kept := staleEditors[:0]
		for _, el := range staleEditors {
			if el == nil || !el.Valid() {
				continue
			}
			if err := el.Destroy(); err != nil {
				hideElementTree(el)
				_ = el.SetVisible(false)
				kept = append(kept, el)
			}
		}
		staleEditors = kept
	}
	focusCellElement = func(row, col int) {
		if row < 0 || row >= rowCount || col < 0 || col >= colCount {
			return
		}
		for _, slot := range slots {
			if slot == nil || slot.rowIndex != row {
				continue
			}
			for _, cell := range slot.cells {
				if cell != nil && cell.col == col && cell.btn != nil && cell.btn.Valid() {
					_ = cell.btn.Focus()
					return
				}
			}
		}
	}
	positionEditor = func() {
		if editorHost == nil || !editorHost.Valid() || editingRow < 0 || editingCol < 0 || editingCol >= colCount {
			return
		}
		rowIdx := editingRow
		if editingOrig >= 0 {
			if idx := viewIndexForOrig(editingOrig); idx >= 0 {
				rowIdx = idx
			}
		}
		if rowIdx < 0 || rowIdx >= rowCount {
			return
		}
		borderCol := p.Stroke2
		if editingError != "" {
			borderCol = p.PaletteRedBorder2
		}
		_ = editorHost.SetStyle(wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			Absolute().
			Left(colOffsets[editingCol]).Top(rowOffsets[rowIdx]).
			Width(widths[editingCol]).Height(rowHeights[rowIdx]).
			Background(p.Background1).
			BorderWidth(1).
			BorderColor(borderCol).
			Radius(2).
			ZIndex(5).
			FlexShrink(0))
		_ = editorHost.SetVisible(true)
	}
	applyEditorState = func() {
		positionEditor()
		if editorInput != nil && editorInput.Valid() && editingCol >= 0 && editingCol < colCount {
			name := columns[editingCol].Header
			if name == "" {
				name = fmt.Sprintf("Column %d", editingCol+1)
			}
			_ = editorInput.SetA11y(wenyi.A11yRoleTextInput, "Edit "+name, editingError)
		}
	}
	beginEdit = func(row, col int) bool {
		if row < 0 || row >= rowCount || row >= len(viewRows) || col < 0 || col >= colCount || loading {
			return false
		}
		editable := columns[col].Editable
		if props.CellEditable != nil {
			editable = props.CellEditable(row, col)
		}
		if !editable {
			return false
		}
		if editingRow >= 0 {
			if editingRow == row && editingCol == col {
				return true
			}
			_ = cancelEdit()
		}
		cleanupStaleEditors()
		orig := viewRows[row]
		value := cellTextOrig(orig, col)
		rowIdx := row
		if rowIdx < 0 || rowIdx >= rowCount {
			return false
		}
		editingRow = rowIdx
		editingCol = col
		editingOrig = orig
		editingValue = value
		editingError = ""
		host := wenyi.NewContainer(content, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			Absolute().
			Left(colOffsets[col]).Top(rowOffsets[rowIdx]).
			Width(widths[col]).Height(rowHeights[rowIdx]).
			Background(p.Background1).
			BorderWidth(1).
			BorderColor(p.Stroke2).
			Radius(2).
			ZIndex(5).
			FlexShrink(0))
		setElementDebugName(host, debugChildName(debugRoot, "editor"))
		_ = host.SetA11y(wenyi.A11yRoleNone, "", "")
		editorHost = host
		inputW := widths[col] - 2
		if inputW < 1 {
			inputW = 1
		}
		input := k.TextBox(host, value,
			Width(inputW), SizeSmall,
			DebugName(debugRoot+".editor.input"),
			OnTextChange(func(v string) {
				editingValue = v
				if editingError != "" {
					editingError = ""
					applyEditorState()
				}
				if props.OnCellEditChange != nil && editingRow >= 0 {
					props.OnCellEditChange(editingRow, editingCol, v)
				}
			}))
		editorInput = input
		applyEditorState()
		_, _ = input.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
			if isCapturePhase(ev) || editingRow < 0 {
				return
			}
			switch ev.Key {
			case 13: // Enter commits and restores cell focus
				commitEdit(true)
			case 27: // Escape cancels and restores cell focus
				cancelEdit()
			case 9: // Tab commits then moves to adjacent cell; Shift+Tab reverses
				rowNow, colNow, origNow := editingRow, editingCol, editingOrig
				if commitEdit(false) {
					newRow := rowNow
					if idx := viewIndexForOrig(origNow); idx >= 0 {
						newRow = idx
					}
					shift := ev.Modifiers&1 != 0
					nextRow, nextCol := newRow, colNow
					moved := false
					if shift {
						if colNow > 0 {
							nextCol = colNow - 1
							moved = true
						} else if newRow > 0 {
							nextRow = newRow - 1
							nextCol = colCount - 1
							moved = true
						}
					} else {
						if colNow+1 < colCount {
							nextCol = colNow + 1
							moved = true
						} else if newRow+1 < rowCount {
							nextRow = newRow + 1
							nextCol = 0
							moved = true
						}
					}
					if moved {
						pendingTabRow = nextRow
						pendingTabCol = nextCol
					} else {
						pendingTabRow = newRow
						pendingTabCol = colNow
					}
				} else {
					pendingEditorFocus = true
				}
			}
		})
		_ = input.Focus()
		_ = input.SetSelectionRange(int64(len(value)), int64(len(value)))
		if props.OnCellEditStart != nil {
			props.OnCellEditStart(row, col)
		}
		return true
	}
	commitEdit = func(restoreFocus bool) bool {
		if editingRow < 0 || editingCol < 0 || editorHost == nil || !editorHost.Valid() {
			return false
		}
		row, col, orig := editingRow, editingCol, editingOrig
		value := editingValue
		if editorInput != nil && editorInput.Valid() {
			value = editorInput.Text()
		}
		editingValue = value
		if props.ValidateCellEdit != nil {
			if msg := props.ValidateCellEdit(row, col, value); msg != "" {
				editingError = msg
				applyEditorState()
				if props.OnCellEditInvalid != nil {
					props.OnCellEditInvalid(row, col, value, msg)
				}
				return false
			}
		}
		editingError = ""
		if editorHost != nil && editorHost.Valid() {
			hideElementTree(editorHost)
			_ = editorHost.SetVisible(false)
			clearDebugTree(editorHost)
			staleEditors = append(staleEditors, editorHost)
		}
		editorHost = nil
		editorInput = nil
		editingRow = -1
		editingCol = -1
		editingOrig = -1
		editingValue = ""
		editingError = ""
		if clientEdit && orig >= 0 && orig < len(allRows) {
			for len(allRows[orig]) <= col {
				allRows[orig] = append(allRows[orig], "")
			}
			allRows[orig][col] = value
		}
		if props.OnCellEditCommit != nil {
			props.OnCellEditCommit(row, col, value)
		}
		applyView(false)
		if restoreFocus {
			newRow := viewIndexForOrig(orig)
			if newRow >= 0 {
				focusRow = newRow
				focusCol = col
				ensureColumnVisible(col)
				ensureRowVisible(newRow)
				updateWindow(false)
				focusCellElement(newRow, col)
			}
		}
		return true
	}
	cancelEdit = func() bool {
		if editingRow < 0 || editingCol < 0 {
			return false
		}
		row, col, orig := editingRow, editingCol, editingOrig
		if editorHost != nil && editorHost.Valid() {
			hideElementTree(editorHost)
			_ = editorHost.SetVisible(false)
			clearDebugTree(editorHost)
			staleEditors = append(staleEditors, editorHost)
		}
		editorHost = nil
		editorInput = nil
		editingRow = -1
		editingCol = -1
		editingOrig = -1
		editingValue = ""
		editingError = ""
		if props.OnCellEditCancel != nil {
			props.OnCellEditCancel(row, col)
		}
		newRow := viewIndexForOrig(orig)
		if newRow >= 0 {
			focusRow = newRow
			focusCol = col
			ensureColumnVisible(col)
			ensureRowVisible(newRow)
			updateWindow(false)
			focusCellElement(newRow, col)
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
		ensureColumnVisible(col)
		ensureRowVisible(row)
		updateWindow(false)
		focusCellElement(row, col)
	}

	handleCellKey = func(slot *dataGridRowSlot, col int, ev wenyi.Event) {
		if isCapturePhase(ev) || slot == nil || slot.rowIndex < 0 || loading {
			return
		}
		row := focusRow
		col = focusCol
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
		case 13: // Enter starts editing on editable cells, else selects/activates
			editable := columns[col].Editable
			if props.CellEditable != nil {
				editable = props.CellEditable(row, col)
			}
			if editable && beginEdit(row, col) {
				return
			}
			setSelection(row, col, true)
			updateWindow(false)
			if props.OnCellActivate != nil {
				props.OnCellActivate(row, col)
			}
		case 32: // Space selects focused cell
			setSelection(row, col, true)
			updateWindow(false)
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
					ensureDragSubs()
					return
				}
			}
		}
		headerPressedCol = cell.col
		headerPressX = ev.PointerX
		headerDragging = false
		ensureDragSubs()
	}

	handleHeaderKey = func(cell *dataGridHeaderCell, ev wenyi.Event) {
		if isCapturePhase(ev) || cell == nil || cell.col < 0 || cell.col >= colCount {
			return
		}
		alt := ev.Modifiers&4 != 0
		shift := ev.Modifiers&1 != 0
		if alt && (ev.Key == 37 || ev.Key == 39) {
			dir := float32(1)
			intDir := 1
			if ev.Key == 37 {
				dir = -1
				intDir = -1
			}
			if shift {
				moveColumnBy(cell.col, intDir)
			} else {
				resizeColumnBy(cell.col, dir*metrics.ColumnResizeStep)
			}
			return
		}
		vis := visualOrderCols()
		visIdx := -1
		for i, c := range vis {
			if c == cell.col {
				visIdx = i
				break
			}
		}
		focusVis := func(idx int) {
			if idx < 0 || idx >= len(vis) {
				return
			}
			if target := headerCells[vis[idx]]; target != nil && target.btn != nil && target.btn.Valid() {
				_ = target.btn.Focus()
			}
		}
		switch ev.Key {
		case 37: // Left
			focusVis(visIdx - 1)
		case 39: // Right
			focusVis(visIdx + 1)
		case 36: // Home
			focusVis(0)
		case 35: // End
			focusVis(len(vis) - 1)
		case 13, 32: // Enter/Space activate sortable header
			if columns[cell.col].Sortable {
				toggleSort(cell.col)
				if props.OnHeaderClick != nil {
					props.OnHeaderClick(cell.col)
				}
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
		recomputeRowHeights()
		rebuildColumnLayout(false)
		updateHeaderCells()
		updateWindow(false)
		if positionEditor != nil {
			positionEditor()
		}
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
			Gap(0).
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
			Gap(4).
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
		sortEl := wenyi.NewText(contentEl, "",
			wenyi.NewStyle().Display(wenyi.DisplayNone).Width(metrics.SortIconSize).Height(lineH).FlexShrink(0),
			wenyi.NewTextStyle().Size(metrics.SortIconSize).LineHeight(lineH).Color(p.Foreground2).Align(wenyi.TextAlignCenter))
		setElementDebugName(sortEl, cellDebug+".sort")
		_ = sortEl.SetA11y(wenyi.A11yRoleNone, "", "")
		_ = sortEl.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yFlags: wenyi.UintValue(uint64(wenyi.A11yFlagHidden)),
		})
		_ = sortEl.SetVisible(false)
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
		cell := &dataGridHeaderCell{col: c, btn: btn, content: contentEl, label: labelEl, sort: sortEl, handle: handle}
		name := col.Header
		if name == "" {
			name = fmt.Sprintf("Column %d", c+1)
		}
		if col.Filterable {
			holder := wenyi.NewContainer(header, wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyCenter).
				Absolute().
				Left(colOffsets[c]).Top(0).
				Width(metrics.FilterButtonSize).Height(metrics.FilterButtonSize).
				ZIndex(2))
			setElementDebugName(holder, cellDebug+".filter")
			filterBtn := k.IconButton(holder, IconFilter, ButtonSubtle, SizeSmall,
				Width(metrics.FilterButtonSize), Height(metrics.FilterButtonSize),
				DebugName(cellDebug+".filter.button"),
				OnClick(func(*wenyi.Element) {
					if cell.filterPopover == nil {
						return
					}
					if cell.filterPopover.Open() {
						_ = cell.filterPopover.Close()
					} else {
						_ = cell.filterPopover.Show()
					}
				}))
			_ = filterBtn.SetA11y(wenyi.A11yRoleButton, "Filter "+name, "")
			cell.filterHolder = holder
			cell.filterBtn = filterBtn
			filterPopover := k.Popover(root,
				PopoverAnchor(filterBtn),
				PopoverPlacement(PopoverBottom),
				PopoverWidth(metrics.FilterPopupWidth),
				PopoverLabel("Filter "+name),
				PopoverContent(func(content *wenyi.Element) {
					input := k.TextBox(content, filters[c],
						Width(metrics.FilterPopupWidth-24),
						Placeholder("Filter "+name),
						DebugName(debugRoot+".filter["+itoa(c)+"].input"),
						OnTextChange(func(v string) { setColumnFilter(c, v, true) }))
					cell.filterInput = input
					k.Button(content, "Clear", ButtonSubtle, SizeSmall,
						DebugName(debugRoot+".filter["+itoa(c)+"].clear"),
						OnClick(func(*wenyi.Element) {
							setColumnFilter(c, "", true)
							if cell.filterInput != nil && cell.filterInput.Valid() {
								_ = cell.filterInput.SetText("")
							}
						}))
				}),
				PopoverOnOpenChange(func(open bool) {
					cell.filterOpen = open
					applyHeaderCell(cell)
				}),
				DebugName(debugRoot+".filter["+itoa(c)+"]"))
			cell.filterPopover = filterPopover
		}
		headerCells[c] = cell
		_, _ = btn.OnFocusChange(func(v bool) {
			if v && pendingEditorFocus {
				pendingEditorFocus = false
				if editorInput != nil && editorInput.Valid() {
					_ = editorInput.Focus()
				}
				return
			}
			if v && pendingTabRow >= 0 {
				row, col := pendingTabRow, pendingTabCol
				pendingTabRow = -1
				pendingTabCol = -1
				moveFocus(row, col, true, true)
			}
		})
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

	// Drag subscriptions are attached lazily to the current scene root when a
	// resize or reorder starts and released on pointer up/cancel (or when the
	// grid is destroyed), so remounted grids rebind correctly and idle/destroyed
	// grids retain no root pointer subscriptions.
	var dragRoot *wenyi.Element
	var dragSubs []*wenyi.Subscription
	detachDragSubs := func() {
		for _, sub := range dragSubs {
			if sub != nil {
				_ = sub.Close()
			}
		}
		dragSubs = nil
		dragRoot = nil
	}
	ensureDragSubs = func() {
		if !root.Valid() {
			detachDragSubs()
			return
		}
		if dragRoot != nil && dragRoot.Valid() && len(dragSubs) > 0 {
			return
		}
		detachDragSubs()
		rootEl := findSceneRoot(root)
		if rootEl == nil || !rootEl.Valid() {
			return
		}
		dragRoot = rootEl
		moveSub, moveErr := rootEl.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerMove, func(ev wenyi.Event) {
			if isCapturePhase(ev) {
				return
			}
			if !root.Valid() {
				detachDragSubs()
				return
			}
			if resizingCol >= 0 && resizingCol < colCount {
				delta := ev.PointerX - resizeStartX
				_ = setColumnWidth(resizingCol, resizeStartWidth+delta, true)
				return
			}
			if headerPressedCol >= 0 && headerPressedCol < colCount &&
				(props.ColumnReorder || columns[headerPressedCol].Reorderable) {
				if !headerDragging && math.Abs(float64(ev.PointerX-headerPressX)) > 6 {
					headerDragging = true
				}
				if headerDragging {
					localX := ev.PointerX
					if rect, err := header.Layout(); err == nil {
						localX -= rect.X
					}
					target := -1
					for _, c := range visualOrderCols() {
						if localX >= colOffsets[c] && localX < colOffsets[c]+widths[c] {
							target = c
							break
						}
					}
					if target >= 0 && target != headerPressedCol && samePinnedGroup(headerPressedCol, target) {
						reorderColumnsVisual(headerPressedCol, target)
					}
				}
			}
		})
		if moveErr == nil {
			dragSubs = append(dragSubs, moveSub)
		}
		upSub, upErr := rootEl.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerUp, func(ev wenyi.Event) {
			if isCapturePhase(ev) {
				return
			}
			if !root.Valid() {
				detachDragSubs()
				return
			}
			if resizingCol >= 0 {
				resizingCol = -1
				detachDragSubs()
				return
			}
			if headerPressedCol >= 0 {
				col := headerPressedCol
				dragged := headerDragging
				headerPressedCol = -1
				headerDragging = false
				if !dragged && col >= 0 && col < colCount && columns[col].Sortable {
					toggleSort(col)
					if props.OnHeaderClick != nil {
						props.OnHeaderClick(col)
					}
				}
			}
			detachDragSubs()
		})
		if upErr == nil {
			dragSubs = append(dragSubs, upSub)
		}
		cancelSub, cancelErr := rootEl.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerCancel, func(ev wenyi.Event) {
			if isCapturePhase(ev) {
				return
			}
			resizingCol = -1
			headerPressedCol = -1
			headerDragging = false
			detachDragSubs()
		})
		if cancelErr == nil {
			dragSubs = append(dragSubs, cancelSub)
		}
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
				if row < 0 || row >= rowCount || row >= len(viewRows) || selectionMode == DataGridSelectionNone {
					return false
				}
				col := -1
				if selectionMode == DataGridSelectionCell && colCount > 0 {
					col = focusCol
					if col < 0 || col >= colCount {
						col = 0
					}
				}
				orig := viewRows[row]
				changed := orig != selectedOrig || col != selectedCol
				selectedOrig = orig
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
				if row < 0 || row >= rowCount || row >= len(viewRows) || col < 0 || col >= colCount || selectionMode == DataGridSelectionNone {
					return false
				}
				if selectionMode == DataGridSelectionRow {
					orig := viewRows[row]
					changed := orig != selectedOrig || selectedCol != -1
					selectedOrig = orig
					selectedRow = row
					selectedCol = -1
					focusRow = row
					ensureRowVisible(row)
					updateWindow(false)
					if changed {
						notifySelection()
					}
					return true
				}
				orig := viewRows[row]
				changed := orig != selectedOrig || col != selectedCol
				selectedOrig = orig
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
				if selectedOrig < 0 && selectedRow < 0 && selectedCol < 0 {
					return false
				}
				selectedOrig = -1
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
				ensureColumnVisible(col)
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
			sortsFn: func() []DataGridSortDescriptor { return cloneDataGridSorts(sorts) },
			setSortsFn: func(next []DataGridSortDescriptor) bool {
				norm := normalizeDataGridSorts(next, columns, multiSort)
				if dataGridSortsEqual(sorts, norm) {
					return false
				}
				sorts = norm
				if props.OnSortChange != nil {
					props.OnSortChange(cloneDataGridSorts(sorts))
				}
				if clientSort {
					applyView(false)
				} else {
					updateHeaderCells()
				}
				return true
			},
			toggleSortFn: func(col int) bool { return toggleSort(col) },
			clearSortFn: func() bool {
				if len(sorts) == 0 {
					return false
				}
				sorts = nil
				if props.OnSortChange != nil {
					props.OnSortChange(nil)
				}
				if clientSort {
					applyView(false)
				} else {
					updateHeaderCells()
				}
				return true
			},
			filterFn: func(col int) string {
				if col < 0 || col >= colCount {
					return ""
				}
				return filters[col]
			},
			setFilterFn:   func(col int, query string) bool { return setColumnFilter(col, query, true) },
			clearFilterFn: func(col int) bool { return setColumnFilter(col, "", true) },
			clearFiltersFn: func() bool {
				return clearAllFilters()
			},
			filterCountFn: func() int {
				count := 0
				for _, query := range filters {
					if strings.TrimSpace(query) != "" {
						count++
					}
				}
				return count
			},
			totalRowCountFn: func() int { return allRowCount },
			isFilteredFn:    func() bool { return hasActiveFilters() },
			setRowsFn: func(rows ...[]string) bool {
				allRows = cloneDataGridRows(rows)
				allRowCount = len(allRows)
				if selectedOrig >= allRowCount {
					selectedOrig = -1
					selectedRow = -1
					selectedCol = -1
				}
				if focusRow >= allRowCount {
					focusRow = 0
				}
				applyView(false)
				return true
			},
			columnOrderFn: func() []int { return append([]int(nil), order...) },
			setColumnOrderFn: func(next []int) bool {
				if len(next) != colCount {
					return false
				}
				seen := make([]bool, colCount)
				for _, idx := range next {
					if idx < 0 || idx >= colCount || seen[idx] {
						return false
					}
					seen[idx] = true
				}
				same := true
				for i := range next {
					if next[i] != order[i] {
						same = false
						break
					}
				}
				if same {
					return false
				}
				copy(order, next)
				rebuildColumnLayout(false)
				updateHeaderCells()
				updateWindow(false)
				if positionEditor != nil {
					positionEditor()
				}
				if props.OnColumnReorder != nil {
					props.OnColumnReorder(append([]int(nil), order...))
				}
				return true
			},
			moveColumnFn:          func(col, delta int) bool { return moveColumnBy(col, delta) },
			horizontalOffsetFn:    func() float32 { return hOffset },
			setHorizontalOffsetFn: func(offset float32) bool { return setHorizontalOffset(offset, true) },
			maxHorizontalOffsetFn: func() float32 { return maxHOffset },
			scrollToColumnFn: func(col int) bool {
				if col < 0 || col >= colCount {
					return false
				}
				ensureColumnVisible(col)
				updateWindow(false)
				return true
			},
			editingCellFn: func() (int, int) {
				if editingRow < 0 || editingCol < 0 {
					return -1, -1
				}
				return editingRow, editingCol
			},
			isEditingFn: func() bool { return editingRow >= 0 && editorHost != nil && editorHost.Valid() },
			beginEditFn: func(row, col int) bool { return beginEdit(row, col) },
			commitEditFn: func() bool {
				return commitEdit(true)
			},
			cancelEditFn: func() bool { return cancelEdit() },
			editValueFn: func() string {
				if editorInput != nil && editorInput.Valid() {
					return editorInput.Text()
				}
				return editingValue
			},
			setEditValueFn: func(value string) bool {
				if editingRow < 0 || editorInput == nil || !editorInput.Valid() {
					return false
				}
				editingValue = value
				if err := editorInput.SetText(value); err != nil {
					return false
				}
				if editingError != "" {
					editingError = ""
					applyEditorState()
				}
				if props.OnCellEditChange != nil {
					props.OnCellEditChange(editingRow, editingCol, value)
				}
				return true
			},
			editErrorFn: func() string { return editingError },
		})
	}
	return root
}
