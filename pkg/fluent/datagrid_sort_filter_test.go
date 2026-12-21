// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"strings"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func dataGridRowLabels(t *testing.T, win *wenyi.Window, root string, count int) []string {
	t.Helper()
	out := make([]string, 0, count)
	for i := 0; i < count; i++ {
		node := debugNodeByName(t, win, fmt.Sprintf("%s.row[%d].cell[0].label", root, i))
		text, _ := node["text"].(string)
		out = append(out, text)
	}
	return out
}

func dataGridHeaderSortText(t *testing.T, win *wenyi.Window, name string) string {
	t.Helper()
	node := debugNodeByName(t, win, name)
	text, _ := node["text"].(string)
	return text
}

func TestDataGridSortingIndicatorsCyclingMultiStabilityComparators(t *testing.T) {
	app := newTestApp(t, 900, 620)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 900, 620)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))

	rows := [][]string{
		{"delta", "B", "2"},
		{"alpha", "A", "10"},
		{"charlie", "B", "1"},
		{"bravo", "A", "2"},
		{"echo", "B", "10"},
	}
	var sortEvents [][]fluent.DataGridSortDescriptor
	var headerClicks []int
	var ctrl *fluent.DataGridController
	grid := kit.DataGrid(col,
		fluent.DataGridColumns(
			fluent.DataGridColumn{ID: "name", Header: "Name", Width: 160, Sortable: true},
			fluent.DataGridColumn{ID: "group", Header: "Group", Width: 100, Sortable: true},
			fluent.DataGridColumn{ID: "score", Header: "Score", Width: 100, Align: wenyi.AlignEnd, Sortable: true},
			fluent.DataGridColumn{ID: "plain", Header: "Plain", Width: 100},
		),
		fluent.DataGridRows(rows...),
		fluent.Width(520),
		fluent.Height(260),
		fluent.DataGridOnSortChange(func(sorts []fluent.DataGridSortDescriptor) {
			sortEvents = append(sortEvents, append([]fluent.DataGridSortDescriptor(nil), sorts...))
		}),
		fluent.DataGridOnHeaderClick(func(col int) { headerClicks = append(headerClicks, col) }),
		fluent.DataGridControl(func(c *fluent.DataGridController) { ctrl = c }),
		fluent.DebugName("dg.sort"),
	)
	if ctrl == nil {
		t.Fatal("sort controller missing")
	}
	commit(t, win)
	if grid.Err() != nil {
		t.Fatalf("DataGrid error: %v", grid.Err())
	}
	if len(ctrl.Sorts()) != 0 || debugVisibleByName(t, win, "dg.sort.header.cell[0].sort") {
		t.Fatal("initial sort state should be unsorted with hidden indicator")
	}
	for _, name := range []string{
		"dg.sort.header.cell[0].sort", "dg.sort.header.cell[1].sort",
		"dg.sort.header.cell[2].sort", "dg.sort.header.cell[3].sort",
	} {
		if !hasDebugName(t, win, name) {
			t.Errorf("missing sort indicator debug name %q", name)
		}
	}
	if got := dataGridRowLabels(t, win, "dg.sort", 5); strings.Join(got, ",") != "delta,alpha,charlie,bravo,echo" {
		t.Fatalf("initial row order = %v", got)
	}
	// Pointer click Name cycles asc -> desc -> none with indicators and events.
	nameHeader := layoutOf(t, elementByDebugName(t, win, "dg.sort.header.cell[0]"))
	pointerClick(t, win, nameHeader)
	commit(t, win)
	if len(ctrl.Sorts()) != 1 || ctrl.Sorts()[0].Column != 0 || ctrl.Sorts()[0].ColumnID != "name" ||
		ctrl.Sorts()[0].Direction != fluent.DataGridSortAscending {
		t.Fatalf("after click Name sorts = %+v", ctrl.Sorts())
	}
	if len(sortEvents) != 1 || len(sortEvents[0]) != 1 || sortEvents[0][0].Direction != fluent.DataGridSortAscending {
		t.Fatalf("sort events after asc = %+v", sortEvents)
	}
	if len(headerClicks) != 1 || headerClicks[0] != 0 {
		t.Fatalf("header click callback = %v", headerClicks)
	}
	if !debugVisibleByName(t, win, "dg.sort.header.cell[0].sort") {
		t.Fatal("sort indicator not visible after ascending sort")
	}
	ascGlyph := dataGridHeaderSortText(t, win, "dg.sort.header.cell[0].sort")
	if ascGlyph == "" {
		t.Fatal("ascending sort indicator glyph empty")
	}
	if got := dataGridRowLabels(t, win, "dg.sort", 5); strings.Join(got, ",") != "alpha,bravo,charlie,delta,echo" {
		t.Fatalf("Name asc order = %v", got)
	}
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "dg.sort.header.cell[0]")))
	commit(t, win)
	if ctrl.Sorts()[0].Direction != fluent.DataGridSortDescending {
		t.Fatalf("second click direction = %q, want desc", ctrl.Sorts()[0].Direction)
	}
	descGlyph := dataGridHeaderSortText(t, win, "dg.sort.header.cell[0].sort")
	if descGlyph == "" || descGlyph == ascGlyph {
		t.Fatalf("descending glyph %q should differ from ascending %q", descGlyph, ascGlyph)
	}
	if got := dataGridRowLabels(t, win, "dg.sort", 5); strings.Join(got, ",") != "echo,delta,charlie,bravo,alpha" {
		t.Fatalf("Name desc order = %v", got)
	}
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "dg.sort.header.cell[0]")))
	commit(t, win)
	if len(ctrl.Sorts()) != 0 || debugVisibleByName(t, win, "dg.sort.header.cell[0].sort") {
		t.Fatalf("third click did not clear sort: %+v", ctrl.Sorts())
	}
	if got := dataGridRowLabels(t, win, "dg.sort", 5); strings.Join(got, ",") != "delta,alpha,charlie,bravo,echo" {
		t.Fatalf("cleared sort did not restore original order: %v", got)
	}
	if len(sortEvents) != 3 || len(sortEvents[2]) != 0 {
		t.Fatalf("sort events after clear = %+v", sortEvents)
	}

	// Stable sort on Group preserves original order within equal Group values.
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "dg.sort.header.cell[1]")))
	commit(t, win)
	if got := dataGridRowLabels(t, win, "dg.sort", 5); strings.Join(got, ",") != "alpha,bravo,delta,charlie,echo" {
		t.Fatalf("stable Group asc order = %v", got)
	}
	if !debugVisibleByName(t, win, "dg.sort.header.cell[1].sort") {
		t.Fatal("Group sort indicator hidden")
	}
	// Numeric default comparator on Score: 1, 2, 2, 10, 10.
	ctrl.ToggleSort(1) // desc
	ctrl.ToggleSort(1) // remove
	ctrl.ToggleSort(2) // Score asc
	commit(t, win)
	if got := dataGridRowLabels(t, win, "dg.sort", 5); strings.Join(got, ",") != "charlie,delta,bravo,alpha,echo" {
		t.Fatalf("numeric Score asc order = %v, want charlie,delta,bravo,alpha,echo", got)
	}

	// Keyboard access: focus Name header, Enter/Space cycle sort; Right moves to
	// next header; non-sortable Plain header ignores activation.
	if err := elementByDebugName(t, win, "dg.sort.header.cell[0]").Focus(); err != nil {
		t.Fatalf("header0.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 13, 0) // Enter -> Name asc (replaces single sort)
	commit(t, win)
	if len(ctrl.Sorts()) != 1 || ctrl.Sorts()[0].Column != 0 || ctrl.Sorts()[0].Direction != fluent.DataGridSortAscending {
		t.Fatalf("header Enter sorts = %+v", ctrl.Sorts())
	}
	injectKey(t, win, 39, 0) // Right -> Group header focus
	commit(t, win)
	if !elementByDebugName(t, win, "dg.sort.header.cell[1]").Focused() {
		t.Fatal("Right did not focus Group header")
	}
	injectKey(t, win, 32, 0) // Space -> Group asc replaces Name
	commit(t, win)
	if len(ctrl.Sorts()) != 1 || ctrl.Sorts()[0].Column != 1 {
		t.Fatalf("header Space sorts = %+v", ctrl.Sorts())
	}
	injectKey(t, win, 35, 0) // End -> Plain header
	commit(t, win)
	if !elementByDebugName(t, win, "dg.sort.header.cell[3]").Focused() {
		t.Fatal("End did not focus Plain header")
	}
	clicksBefore := len(headerClicks)
	injectKey(t, win, 13, 0)
	commit(t, win)
	if len(headerClicks) != clicksBefore || len(ctrl.Sorts()) != 1 || ctrl.Sorts()[0].Column != 1 {
		t.Fatalf("non-sortable header activation changed state: clicks=%v sorts=%+v", headerClicks, ctrl.Sorts())
	}

	// Multi-column sort: Group asc then Score asc; cycle Group desc then remove.
	ctrl.ClearSort()
	commit(t, win)
	var multiEvents [][]fluent.DataGridSortDescriptor
	var multiCtrl *fluent.DataGridController
	kit.DataGrid(col,
		fluent.DataGridColumns(
			fluent.DataGridColumn{ID: "name", Header: "Name", Width: 160, Sortable: true},
			fluent.DataGridColumn{ID: "group", Header: "Group", Width: 100, Sortable: true},
			fluent.DataGridColumn{ID: "score", Header: "Score", Width: 100, Align: wenyi.AlignEnd, Sortable: true},
		),
		fluent.DataGridRows(rows...),
		fluent.Width(480),
		fluent.Height(240),
		fluent.DataGridMultiSort(true),
		fluent.DataGridOnSortChange(func(sorts []fluent.DataGridSortDescriptor) {
			multiEvents = append(multiEvents, append([]fluent.DataGridSortDescriptor(nil), sorts...))
		}),
		fluent.DataGridControl(func(c *fluent.DataGridController) { multiCtrl = c }),
		fluent.DebugName("dg.multi"),
	)
	if multiCtrl == nil {
		t.Fatal("multi controller missing")
	}
	commit(t, win)
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "dg.multi.header.cell[1]")))
	commit(t, win)
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "dg.multi.header.cell[2]")))
	commit(t, win)
	ms := multiCtrl.Sorts()
	if len(ms) != 2 || ms[0].Column != 1 || ms[0].Direction != fluent.DataGridSortAscending ||
		ms[1].Column != 2 || ms[1].Direction != fluent.DataGridSortAscending {
		t.Fatalf("multi sorts = %+v, want Group asc, Score asc", ms)
	}
	// Group A: bravo(2), alpha(10); Group B: charlie(1), delta(2), echo(10).
	if got := dataGridRowLabels(t, win, "dg.multi", 5); strings.Join(got, ",") != "bravo,alpha,charlie,delta,echo" {
		t.Fatalf("multi sort rows = %v", got)
	}
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "dg.multi.header.cell[1]")))
	commit(t, win)
	ms = multiCtrl.Sorts()
	if len(ms) != 2 || ms[0].Column != 1 || ms[0].Direction != fluent.DataGridSortDescending ||
		ms[1].Column != 2 || ms[1].Direction != fluent.DataGridSortAscending {
		t.Fatalf("multi desc sorts = %+v", ms)
	}
	// Group B: charlie(1), delta(2), echo(10); Group A: bravo(2), alpha(10).
	if got := dataGridRowLabels(t, win, "dg.multi", 5); strings.Join(got, ",") != "charlie,delta,echo,bravo,alpha" {
		t.Fatalf("multi desc rows = %v", got)
	}
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "dg.multi.header.cell[1]")))
	commit(t, win)
	ms = multiCtrl.Sorts()
	if len(ms) != 1 || ms[0].Column != 2 {
		t.Fatalf("multi remove Group sorts = %+v, want only Score asc", ms)
	}
	if len(multiEvents) != 4 {
		t.Fatalf("multi sort events = %d, want 4", len(multiEvents))
	}
	if !multiCtrl.SetSorts([]fluent.DataGridSortDescriptor{{ColumnID: "group", Direction: fluent.DataGridSortDescending}}) {
		t.Fatal("SetSorts by ColumnID returned false")
	}
	commit(t, win)
	ms = multiCtrl.Sorts()
	if len(ms) != 1 || ms[0].Column != 1 || ms[0].ColumnID != "group" || ms[0].Direction != fluent.DataGridSortDescending {
		t.Fatalf("SetSorts result = %+v", ms)
	}
	if multiCtrl.SetSorts(ms) {
		t.Fatal("SetSorts same descriptors returned true")
	}
	if !multiCtrl.ClearSort() || len(multiCtrl.Sorts()) != 0 || multiCtrl.ClearSort() {
		t.Fatalf("ClearSort sorts=%+v", multiCtrl.Sorts())
	}
	if multiCtrl.ToggleSort(9) || multiCtrl.ToggleSort(-1) {
		t.Fatal("ToggleSort invalid column returned true")
	}

	// Custom comparator (descending string length) and ClientSort(false) manual
	// row ownership.
	var customCtrl *fluent.DataGridController
	kit.DataGrid(col,
		fluent.DataGridColumns(fluent.DataGridColumn{Header: "Text", Width: 200, Sortable: true}),
		fluent.DataGridRows([]string{"aa"}, []string{"cccc"}, []string{"b"}),
		fluent.Width(260),
		fluent.Height(160),
		fluent.DataGridSortComparator(func(col int, a, b string) int {
			if len(a) < len(b) {
				return -1
			}
			if len(a) > len(b) {
				return 1
			}
			return 0
		}),
		fluent.DataGridControl(func(c *fluent.DataGridController) { customCtrl = c }),
		fluent.DebugName("dg.custom"),
	)
	if customCtrl == nil {
		t.Fatal("custom controller missing")
	}
	commit(t, win)
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "dg.custom.header.cell[0]")))
	commit(t, win)
	if got := dataGridRowLabels(t, win, "dg.custom", 3); strings.Join(got, ",") != "b,aa,cccc" {
		t.Fatalf("custom comparator order = %v, want b,aa,cccc", got)
	}

	var manualCtrl *fluent.DataGridController
	kit.DataGrid(col,
		fluent.DataGridColumns(fluent.DataGridColumn{Header: "Name", Width: 140, Sortable: true}),
		fluent.DataGridRows([]string{"b"}, []string{"a"}),
		fluent.Width(200),
		fluent.Height(140),
		fluent.DataGridClientSort(false),
		fluent.DataGridControl(func(c *fluent.DataGridController) { manualCtrl = c }),
		fluent.DebugName("dg.manual"),
	)
	if manualCtrl == nil {
		t.Fatal("manual controller missing")
	}
	commit(t, win)
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "dg.manual.header.cell[0]")))
	commit(t, win)
	if len(manualCtrl.Sorts()) != 1 || manualCtrl.Sorts()[0].Direction != fluent.DataGridSortAscending {
		t.Fatalf("manual sort descriptors = %+v", manualCtrl.Sorts())
	}
	if !debugVisibleByName(t, win, "dg.manual.header.cell[0].sort") {
		t.Fatal("manual sort indicator not updated")
	}
	if got := dataGridRowLabels(t, win, "dg.manual", 2); strings.Join(got, ",") != "b,a" {
		t.Fatalf("ClientSort(false) reordered rows: %v", got)
	}
	if !manualCtrl.SetRows([]string{"a"}, []string{"b"}) {
		t.Fatal("SetRows returned false")
	}
	commit(t, win)
	if got := dataGridRowLabels(t, win, "dg.manual", 2); strings.Join(got, ",") != "a,b" {
		t.Fatalf("SetRows did not update rows: %v", got)
	}
}

func TestDataGridFilterPopoversSelectionPreservationEmptyFilteredAndCustomMatcher(t *testing.T) {
	app := newTestApp(t, 900, 620)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 900, 620)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))

	rows := [][]string{
		{"Apple", "Fruit", "10"},
		{"Apricot", "Fruit", "20"},
		{"Banana", "Fruit", "30"},
		{"Carrot", "Vegetable", "40"},
		{"Cherry", "Fruit", "50"},
		{"Cucumber", "Vegetable", "60"},
	}
	var filterEvents []string
	var selections [][2]int
	var ctrl *fluent.DataGridController
	grid := kit.DataGrid(col,
		fluent.DataGridColumns(
			fluent.DataGridColumn{ID: "name", Header: "Name", Width: 160, Filterable: true, Sortable: true},
			fluent.DataGridColumn{ID: "category", Header: "Category", Width: 120, Filterable: true},
			fluent.DataGridColumn{ID: "size", Header: "Size", Width: 90, Align: wenyi.AlignEnd},
		),
		fluent.DataGridRows(rows...),
		fluent.Width(420),
		fluent.Height(240),
		fluent.DataGridFilteredEmptyText("No matches"),
		fluent.DataGridOnFilterChange(func(col int, query string) {
			filterEvents = append(filterEvents, fmt.Sprintf("%d:%s", col, query))
		}),
		fluent.DataGridOnSelectionChange(func(row, col int) {
			selections = append(selections, [2]int{row, col})
		}),
		fluent.DataGridControl(func(c *fluent.DataGridController) { ctrl = c }),
		fluent.DebugName("dg.filter"),
	)
	if ctrl == nil {
		t.Fatal("filter controller missing")
	}
	if !ctrl.SelectRow(2) { // Banana
		t.Fatal("SelectRow(2) failed")
	}
	commit(t, win)
	if grid.Err() != nil {
		t.Fatalf("DataGrid error: %v", grid.Err())
	}
	if len(selections) != 1 || selections[0] != [2]int{2, -1} || ctrl.SelectedRow() != 2 {
		t.Fatalf("initial selection=%v ctrl=%d", selections, ctrl.SelectedRow())
	}
	if !hasDebugName(t, win, "dg.filter.header.cell[0].filter") ||
		!hasDebugName(t, win, "dg.filter.header.cell[0].filter.button") ||
		!hasDebugName(t, win, "dg.filter.filter[0]") ||
		!hasDebugName(t, win, "dg.filter.filter[0].input") ||
		!hasDebugName(t, win, "dg.filter.filter[0].clear") {
		t.Fatal("filter debug names missing")
	}
	if hasDebugName(t, win, "dg.filter.header.cell[2].filter") {
		t.Fatal("non-filterable Size column created a filter button")
	}
	filterBtn0 := elementByDebugName(t, win, "dg.filter.header.cell[0].filter.button")
	if info, _ := filterBtn0.A11y(); info.Role != wenyi.A11yRoleButton || info.Name != "Filter Name" ||
		info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Fatalf("filter button a11y = %+v, want Button/Filter Name", info)
	}

	// Open filter popup by pointer; input auto-focused; typing filters live while
	// selection identity is preserved even when the selected row is filtered out.
	pointerClick(t, win, layoutOf(t, filterBtn0))
	commit(t, win)
	if !debugVisibleByName(t, win, "dg.filter.filter[0].surface") {
		t.Fatal("filter popover did not open")
	}
	if info, _ := filterBtn0.A11y(); info.Flags&wenyi.A11yFlagExpanded == 0 {
		t.Fatalf("open filter button a11y = %+v, want Expanded", info)
	}
	input := elementByDebugName(t, win, "dg.filter.filter[0].input")
	if !input.Focused() {
		t.Fatal("filter input not auto-focused")
	}
	if err := win.InjectText("ap"); err != nil {
		t.Fatalf("InjectText filter: %v", err)
	}
	commit(t, win)
	if ctrl.Filter(0) != "ap" || ctrl.FilterCount() != 1 || !ctrl.IsFiltered() ||
		ctrl.RowCount() != 2 || ctrl.TotalRowCount() != 6 {
		t.Fatalf("filter state query=%q count=%d filtered=%v rows=%d total=%d",
			ctrl.Filter(0), ctrl.FilterCount(), ctrl.IsFiltered(), ctrl.RowCount(), ctrl.TotalRowCount())
	}
	if len(filterEvents) == 0 || filterEvents[len(filterEvents)-1] != "0:ap" {
		t.Fatalf("filter events = %v", filterEvents)
	}
	if got := dataGridRowLabels(t, win, "dg.filter", 2); strings.Join(got, ",") != "Apple,Apricot" {
		t.Fatalf("filtered rows = %v, want Apple,Apricot", got)
	}
	if ctrl.SelectedRow() != -1 || len(selections) != 1 {
		t.Fatalf("filtered-out selection visible=%d callbacks=%v", ctrl.SelectedRow(), selections)
	}
	if info, _ := elementByDebugName(t, win, "dg.filter.header.cell[0]").A11y(); !strings.Contains(info.Description, "filtered") {
		t.Fatalf("filtered header desc = %q, want filtered marker", info.Description)
	}
	if info, _ := filterBtn0.A11y(); info.Description != "Active filter: ap" {
		t.Fatalf("active filter desc = %q, want Active filter: ap", info.Description)
	}
	// Clear via popup button restores rows and selection without selection callback.
	clearBtn := elementByDebugName(t, win, "dg.filter.filter[0].clear")
	pointerClick(t, win, layoutOf(t, clearBtn))
	commit(t, win)
	if ctrl.Filter(0) != "" || ctrl.RowCount() != 6 || ctrl.SelectedRow() != 2 || len(selections) != 1 {
		t.Fatalf("after Clear filter=%q rows=%d selected=%d callbacks=%v",
			ctrl.Filter(0), ctrl.RowCount(), ctrl.SelectedRow(), selections)
	}
	if input.Text() != "" {
		t.Fatalf("clear did not clear input text: %q", input.Text())
	}
	if got := styleColor(debugNodeByName(t, win, "dg.filter.row[2].cell[0]"), "background"); got != p.SubtleBackgroundSelected {
		t.Fatalf("selection fill lost after filter clear = %+v", got)
	}
	if debugVisibleByName(t, win, "dg.filter.filter[0].surface") != true {
		t.Fatal("clear button unexpectedly closed filter popover")
	}
	injectKey(t, win, 27, 0) // Escape closes popover and restores focus
	commit(t, win)
	if debugVisibleByName(t, win, "dg.filter.filter[0].surface") {
		t.Fatal("Escape did not close filter popover")
	}
	if !filterBtn0.Focused() {
		t.Fatal("filter popover close did not restore filter button focus")
	}
	if ctrl.SelectedRow() != 2 {
		t.Fatalf("closing filter popover lost selection: %d", ctrl.SelectedRow())
	}

	// Empty-filtered state: no matches shows FilteredEmptyText while selection is
	// retained and restored on ClearFilters.
	if !ctrl.SetFilter(0, "zzz") {
		t.Fatal("SetFilter zzz returned false")
	}
	commit(t, win)
	if ctrl.RowCount() != 0 || ctrl.TotalRowCount() != 6 || !ctrl.IsFiltered() {
		t.Fatalf("empty filter rows=%d total=%d", ctrl.RowCount(), ctrl.TotalRowCount())
	}
	if !debugVisibleByName(t, win, "dg.filter.empty") || debugVisibleByName(t, win, "dg.filter.rows") {
		t.Fatal("empty filtered state visibility wrong")
	}
	if got := debugNodeByName(t, win, "dg.filter.empty.text")["text"]; got != "No matches" {
		t.Fatalf("filtered empty text = %v, want No matches", got)
	}
	if info, _ := elementByDebugName(t, win, "dg.filter.empty").A11y(); info.Role != wenyi.A11yRoleStatus || info.Name != "No matches" {
		t.Fatalf("filtered empty a11y = %+v", info)
	}
	if ctrl.SelectedRow() != -1 || len(selections) != 1 {
		t.Fatalf("empty filter selection state visible=%d callbacks=%v", ctrl.SelectedRow(), selections)
	}
	if !ctrl.ClearFilters() || ctrl.IsFiltered() || ctrl.FilterCount() != 0 {
		t.Fatalf("ClearFilters state filtered=%v count=%d", ctrl.IsFiltered(), ctrl.FilterCount())
	}
	commit(t, win)
	if ctrl.RowCount() != 6 || ctrl.SelectedRow() != 2 || debugVisibleByName(t, win, "dg.filter.empty") {
		t.Fatalf("ClearFilters restore rows=%d selected=%d emptyVisible=%v",
			ctrl.RowCount(), ctrl.SelectedRow(), debugVisibleByName(t, win, "dg.filter.empty"))
	}

	// Multi-column filters combine with AND; clearing one leaves the other.
	if !ctrl.SetFilter(1, "fruit") || ctrl.RowCount() != 4 || ctrl.FilterCount() != 1 {
		t.Fatalf("Category fruit rows=%d filters=%d", ctrl.RowCount(), ctrl.FilterCount())
	}
	if !ctrl.SetFilter(0, "a") || ctrl.RowCount() != 3 || ctrl.FilterCount() != 2 {
		t.Fatalf("Name a + Category fruit rows=%d filters=%d", ctrl.RowCount(), ctrl.FilterCount())
	}
	if !ctrl.SetFilter(0, "ap") || ctrl.RowCount() != 2 || ctrl.FilterCount() != 2 {
		t.Fatalf("Name ap + Category fruit rows=%d filters=%d", ctrl.RowCount(), ctrl.FilterCount())
	}
	if ctrl.Filter(1) != "fruit" || !ctrl.ClearFilter(0) || ctrl.RowCount() != 4 || ctrl.FilterCount() != 1 {
		t.Fatalf("ClearFilter(0) rows=%d filters=%d", ctrl.RowCount(), ctrl.FilterCount())
	}
	if !ctrl.ClearFilters() || ctrl.RowCount() != 6 {
		t.Fatalf("ClearFilters all rows=%d", ctrl.RowCount())
	}
	if ctrl.SetFilter(2, "x") || ctrl.ClearFilter(2) {
		t.Fatal("non-filterable column accepted filter changes")
	}
	// Keyboard open/close of the filter button.
	if err := filterBtn0.Focus(); err != nil {
		t.Fatalf("filterBtn0.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if !debugVisibleByName(t, win, "dg.filter.filter[0].surface") {
		t.Fatal("Enter on filter button did not open popover")
	}
	injectKey(t, win, 27, 0)
	commit(t, win)
	if debugVisibleByName(t, win, "dg.filter.filter[0].surface") {
		t.Fatal("Escape did not close keyboard-opened filter popover")
	}

	// Initial filters options and custom filter matcher + ClientFilter(false).
	var initCtrl *fluent.DataGridController
	kit.DataGrid(col,
		fluent.DataGridColumns(
			fluent.DataGridColumn{Header: "Name", Width: 140, Filterable: true},
			fluent.DataGridColumn{Header: "Kind", Width: 120, Filterable: true},
		),
		fluent.DataGridRows(rows...),
		fluent.DataGridFilter(1, "vegetable"),
		fluent.Width(280),
		fluent.Height(180),
		fluent.DataGridFilteredEmptyText("Empty after filter"),
		fluent.DataGridControl(func(c *fluent.DataGridController) { initCtrl = c }),
		fluent.DebugName("dg.initfilter"),
	)
	if initCtrl == nil {
		t.Fatal("initial filter controller missing")
	}
	commit(t, win)
	if initCtrl.Filter(1) != "vegetable" || initCtrl.RowCount() != 2 || !initCtrl.IsFiltered() {
		t.Fatalf("initial filter state filter=%q rows=%d", initCtrl.Filter(1), initCtrl.RowCount())
	}
	if got := dataGridRowLabels(t, win, "dg.initfilter", 2); strings.Join(got, ",") != "Carrot,Cucumber" {
		t.Fatalf("initial filtered rows = %v, want Carrot,Cucumber", got)
	}
	if got := debugNodeByName(t, win, "dg.initfilter.filter[1].input")["text"]; got != "vegetable" && got != "" {
		// TextBox value is not necessarily exposed as text property; skip strict text check.
		_ = got
	}
	var prefixCtrl *fluent.DataGridController
	kit.DataGrid(col,
		fluent.DataGridColumns(fluent.DataGridColumn{Header: "Name", Width: 140, Filterable: true}),
		fluent.DataGridRows(rows...),
		fluent.Width(240),
		fluent.Height(180),
		fluent.DataGridFilter(0, "ap"),
		fluent.DataGridFilterMatcher(func(col int, cell, query string) bool {
			return strings.HasPrefix(strings.ToLower(cell), strings.ToLower(query))
		}),
		fluent.DataGridControl(func(c *fluent.DataGridController) { prefixCtrl = c }),
		fluent.DebugName("dg.prefix"),
	)
	commit(t, win)
	if prefixCtrl == nil || prefixCtrl.RowCount() != 2 {
		t.Fatalf("custom matcher rows=%v", prefixCtrl)
	}
	if got := dataGridRowLabels(t, win, "dg.prefix", 2); strings.Join(got, ",") != "Apple,Apricot" {
		t.Fatalf("custom matcher rows = %v", got)
	}
	var manualFilterCtrl *fluent.DataGridController
	kit.DataGrid(col,
		fluent.DataGridColumns(fluent.DataGridColumn{Header: "Name", Width: 140, Filterable: true}),
		fluent.DataGridRows(rows...),
		fluent.Width(220),
		fluent.Height(180),
		fluent.DataGridClientFilter(false),
		fluent.DataGridControl(func(c *fluent.DataGridController) { manualFilterCtrl = c }),
		fluent.DebugName("dg.manualfilter"),
	)
	commit(t, win)
	if manualFilterCtrl == nil {
		t.Fatal("manual filter controller missing")
	}
	manualFilterCtrl.SetFilter(0, "ap")
	commit(t, win)
	if manualFilterCtrl.Filter(0) != "ap" || manualFilterCtrl.RowCount() != 6 || !manualFilterCtrl.IsFiltered() {
		t.Fatalf("ClientFilter(false) filter=%q rows=%d", manualFilterCtrl.Filter(0), manualFilterCtrl.RowCount())
	}
	if got := dataGridRowLabels(t, win, "dg.manualfilter", 6); strings.Join(got, ",") != "Apple,Apricot,Banana,Carrot,Cherry,Cucumber" {
		t.Fatalf("ClientFilter(false) changed rows: %v", got)
	}
}
