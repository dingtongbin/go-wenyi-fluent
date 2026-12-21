// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func hasDebugName(t *testing.T, win *wenyi.Window, name string) bool {
	t.Helper()
	snap, err := win.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	return snap.FindByDebugName(name) != nil
}

func TestPaginationNavigationKeyboardAndA11y(t *testing.T) {
	app := newTestApp(t, 760, 560)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 560)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))

	var changes []int
	var ctrl *fluent.PaginationController
	pg := kit.Pagination(col,
		fluent.PageCount(10), fluent.CurrentPage(5), fluent.SiblingCount(1),
		fluent.PaginationLabel("Results pages"),
		fluent.OnPageChange(func(page int) { changes = append(changes, page) }),
		fluent.PaginationControl(func(c *fluent.PaginationController) { ctrl = c }),
		fluent.DebugName("pg"))
	if ctrl == nil {
		t.Fatalf("PaginationControl controller missing")
	}
	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	if r := layoutOf(t, pg); r.H != 32 {
		t.Errorf("pagination height = %v, want 32", r.H)
	}
	if r := layoutOf(t, elementByDebugName(t, win, "pg.page[0]")); r.W != 32 || r.H != 32 {
		t.Errorf("page button size = %vx%v, want 32x32", r.W, r.H)
	}
	if info, err := pg.A11y(); err != nil || info.Role != wenyi.A11yRoleGroup || info.Name != "Results pages" {
		t.Errorf("pagination a11y = %+v err=%v, want Group/Results pages", info, err)
	}
	for name, want := range map[string]string{
		"pg.first":    "First page",
		"pg.previous": "Previous page",
		"pg.next":     "Next page",
		"pg.last":     "Last page",
	} {
		info, err := elementByDebugName(t, win, name).A11y()
		if err != nil || info.Role != wenyi.A11yRoleButton || info.Name != want {
			t.Errorf("%s a11y = %+v err=%v, want Button/%q", name, info, err, want)
		}
	}

	// Initial range: 1 … 4 5 6 … 10.
	for _, name := range []string{"pg.page[0]", "pg.ellipsis[1]", "pg.page[2]", "pg.page[3]", "pg.page[4]", "pg.ellipsis[5]", "pg.page[6]"} {
		if !hasDebugName(t, win, name) {
			t.Errorf("initial pagination missing %q", name)
		}
	}
	if hasDebugName(t, win, "pg.page[1]") || hasDebugName(t, win, "pg.page[5]") {
		t.Errorf("initial pagination has stale page buttons")
	}
	for idx, want := range map[int]string{0: "Page 1", 2: "Page 4", 3: "Page 5", 4: "Page 6", 6: "Page 10"} {
		info, err := elementByDebugName(t, win, "pg.page["+itoaTest(idx)+"]").A11y()
		if err != nil || info.Name != want {
			t.Errorf("page[%d] a11y name = %q err=%v, want %q", idx, info.Name, err, want)
		}
		selected := info.Flags&wenyi.A11yFlagSelected != 0
		if selected != (want == "Page 5") {
			t.Errorf("page[%d] selected = %v, want %v", idx, selected, want == "Page 5")
		}
	}
	if info, err := elementByDebugName(t, win, "pg.ellipsis[1]").A11y(); err != nil || info.Flags&wenyi.A11yFlagHidden == 0 {
		t.Errorf("ellipsis a11y = %+v err=%v, want hidden flag", info, err)
	}

	// Pointer next advances one page and rebuilds the range.
	clickElement(t, win, elementByDebugName(t, win, "pg.next"))
	if len(changes) != 1 || changes[0] != 6 {
		t.Fatalf("next changes = %v, want [6]", changes)
	}
	if info, _ := elementByDebugName(t, win, "pg.page[3]").A11y(); info.Name != "Page 6" || info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("after next page[3] a11y = %+v, want selected Page 6", info)
	}
	if info, _ := elementByDebugName(t, win, "pg.page[2]").A11y(); info.Name != "Page 5" || info.Flags&wenyi.A11yFlagSelected != 0 {
		t.Errorf("after next page[2] a11y = %+v, want unselected Page 5", info)
	}

	// Clicking a page button emits exactly one change.
	clickElement(t, win, elementByDebugName(t, win, "pg.page[4]"))
	if len(changes) != 2 || changes[1] != 7 {
		t.Fatalf("page click changes = %v, want [6 7]", changes)
	}
	if info, _ := elementByDebugName(t, win, "pg.page[3]").A11y(); info.Name != "Page 7" || info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("after page click page[3] a11y = %+v, want selected Page 7", info)
	}

	// Previous, first and last navigation.
	clickElement(t, win, elementByDebugName(t, win, "pg.previous"))
	clickElement(t, win, elementByDebugName(t, win, "pg.first"))
	if len(changes) != 4 || changes[2] != 6 || changes[3] != 1 {
		t.Fatalf("prev/first changes = %v, want [6 7 6 1]", changes)
	}
	for _, name := range []string{"pg.first", "pg.previous"} {
		info, _ := elementByDebugName(t, win, name).A11y()
		if info.Flags&wenyi.A11yFlagDisabled == 0 {
			t.Errorf("%s a11y flags = %#x, want disabled at page 1", name, info.Flags)
		}
	}
	if info, _ := elementByDebugName(t, win, "pg.next").A11y(); info.Flags&wenyi.A11yFlagDisabled != 0 {
		t.Errorf("next disabled at page 1: %#x", info.Flags)
	}
	// Boundary actions are no-ops and emit no callbacks.
	clickElement(t, win, elementByDebugName(t, win, "pg.previous"))
	clickElement(t, win, elementByDebugName(t, win, "pg.first"))
	if len(changes) != 4 {
		t.Fatalf("disabled boundary clicks changed pages: %v", changes)
	}
	clickElement(t, win, elementByDebugName(t, win, "pg.next"))
	clickElement(t, win, elementByDebugName(t, win, "pg.last"))
	if len(changes) != 6 || changes[4] != 2 || changes[5] != 10 {
		t.Fatalf("next/last changes = %v, want trailing [2 10]", changes)
	}
	for _, name := range []string{"pg.next", "pg.last"} {
		info, _ := elementByDebugName(t, win, name).A11y()
		if info.Flags&wenyi.A11yFlagDisabled == 0 {
			t.Errorf("%s a11y flags = %#x, want disabled at last page", name, info.Flags)
		}
	}
	if info, _ := elementByDebugName(t, win, "pg.previous").A11y(); info.Flags&wenyi.A11yFlagDisabled != 0 {
		t.Errorf("previous disabled at last page: %#x", info.Flags)
	}
	clickElement(t, win, elementByDebugName(t, win, "pg.next"))
	clickElement(t, win, elementByDebugName(t, win, "pg.last"))
	if len(changes) != 6 {
		t.Fatalf("disabled end boundary clicks changed pages: %v", changes)
	}

	// Controller mirrors state, clamps bounds and suppresses duplicates.
	if ctrl.Page() != 10 || ctrl.PageCount() != 10 {
		t.Fatalf("controller state = page %d/%d, want 10/10", ctrl.Page(), ctrl.PageCount())
	}
	ctrl.First()
	ctrl.Next()
	ctrl.Prev()
	ctrl.Last()
	ctrl.SetPage(4)
	ctrl.SetPage(4)
	ctrl.SetPage(99)
	ctrl.SetPage(-7)
	wantChanges := []int{1, 2, 1, 10, 4, 10, 1}
	if len(changes) != 6+len(wantChanges) {
		t.Fatalf("controller changes = %v, want trailing %v", changes, wantChanges)
	}
	for i, want := range wantChanges {
		if got := changes[6+i]; got != want {
			t.Errorf("controller change[%d] = %d, want %d", i, got, want)
		}
	}
	if ctrl.Page() != 1 {
		t.Errorf("controller page after clamping = %d, want 1", ctrl.Page())
	}
	ctrl.SetPage(4)
	if info, _ := elementByDebugName(t, win, "pg.page[3]").A11y(); info.Name != "Page 4" || info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("after controller SetPage(4) page[3] = %+v, want selected Page 4", info)
	}

	// Keyboard activation: Enter on next, Space on a page button, and Tab focus
	// traversal with focus-visible.
	ctrl.SetPage(1)
	next := elementByDebugName(t, win, "pg.next")
	if err := next.Focus(); err != nil {
		t.Fatalf("focus next: %v", err)
	}
	commit(t, win)
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("Enter next: %v", err)
	}
	commit(t, win)
	if ctrl.Page() != 2 {
		t.Fatalf("Enter on next = page %d, want 2", ctrl.Page())
	}
	page3 := elementByDebugName(t, win, "pg.page[2]")
	if info, _ := page3.A11y(); info.Name != "Page 3" {
		t.Fatalf("page[2] = %q, want Page 3", info.Name)
	}
	if err := page3.Focus(); err != nil {
		t.Fatalf("focus page 3: %v", err)
	}
	commit(t, win)
	if err := win.InjectKey(wenyi.KeyDown, 32, 0); err != nil { // Space
		t.Fatalf("Space page 3: %v", err)
	}
	commit(t, win)
	if ctrl.Page() != 3 {
		t.Fatalf("Space on page 3 = page %d, want 3", ctrl.Page())
	}
	// Current range at page 3: 1 2 3 4 … 10. Tab from Page 4 moves to Page 10
	// (ellipsis is not focusable), then to the next button.
	page4 := elementByDebugName(t, win, "pg.page[3]")
	if err := page4.Focus(); err != nil {
		t.Fatalf("focus page 4: %v", err)
	}
	commit(t, win)
	if !page4.Focused() {
		t.Fatalf("programmatic focus page 4 failed: focused=%v", page4.Focused())
	}
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyTab, 0); err != nil {
		t.Fatalf("Tab: %v", err)
	}
	commit(t, win)
	page10 := elementByDebugName(t, win, "pg.page[5]")
	if !page10.Focused() || !page10.FocusVisible() {
		t.Errorf("Tab from Page 4: page10 focused=%v visible=%v, want true/true", page10.Focused(), page10.FocusVisible())
	}
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyTab, 0); err != nil {
		t.Fatalf("Tab 2: %v", err)
	}
	commit(t, win)
	nextAfterTab := elementByDebugName(t, win, "pg.next")
	if !nextAfterTab.Focused() || !nextAfterTab.FocusVisible() {
		t.Errorf("Tab from Page 10: next focused=%v visible=%v, want true/true", nextAfterTab.Focused(), nextAfterTab.FocusVisible())
	}
}

func TestPaginationPageSizeSelectorAndController(t *testing.T) {
	app := newTestApp(t, 760, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 520)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))

	var changes []int
	var sizes []int
	var ctrl *fluent.PaginationController
	kit.Pagination(col,
		fluent.PageCount(20), fluent.CurrentPage(7),
		fluent.PageSizes(10, 20, 50), fluent.PageSize(10),
		fluent.PageSizeLabel("Rows per page"),
		fluent.OnPageChange(func(page int) { changes = append(changes, page) }),
		fluent.OnPageSizeChange(func(size int) { sizes = append(sizes, size) }),
		fluent.PaginationControl(func(c *fluent.PaginationController) { ctrl = c }),
		fluent.DebugName("pg.size"))
	if ctrl == nil {
		t.Fatalf("PaginationControl controller missing")
	}
	commit(t, win)

	sizeBtn := elementByDebugName(t, win, "pg.size.pagesize")
	if info, err := sizeBtn.A11y(); err != nil || info.Name != "Rows per page: 10" {
		t.Errorf("page-size button a11y = %+v err=%v, want Rows per page: 10", info, err)
	}
	if ctrl.PageSize() != 10 || ctrl.Page() != 7 {
		t.Errorf("initial controller = page %d size %d, want 7/10", ctrl.Page(), ctrl.PageSize())
	}
	menu := elementByDebugName(t, win, "pg.size.pagesize.menu")
	if menu.Open() || menu.ItemCount() != 3 {
		t.Fatalf("page-size menu open=%v items=%d, want false/3", menu.Open(), menu.ItemCount())
	}
	clickElement(t, win, sizeBtn)
	if !menu.Open() {
		t.Fatalf("click page-size button did not open the menu")
	}
	// Keyboard selects the last size (50), which resets the page to 1.
	if err := win.InjectKey(wenyi.KeyDown, 35, 0); err != nil { // End
		t.Fatalf("End: %v", err)
	}
	if got := menu.SelectedIndex(); got != 2 {
		t.Fatalf("End selected index = %d, want 2", got)
	}
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("Enter: %v", err)
	}
	commit(t, win)
	if menu.Open() {
		t.Errorf("page-size menu still open after activation")
	}
	if len(sizes) != 1 || sizes[0] != 50 {
		t.Errorf("OnPageSizeChange = %v, want [50]", sizes)
	}
	if len(changes) != 1 || changes[0] != 1 {
		t.Errorf("OnPageChange after size reset = %v, want [1]", changes)
	}
	if ctrl.Page() != 1 || ctrl.PageSize() != 50 {
		t.Errorf("controller after menu select = page %d size %d, want 1/50", ctrl.Page(), ctrl.PageSize())
	}
	if info, _ := sizeBtn.A11y(); info.Name != "Rows per page: 50" {
		t.Errorf("page-size button a11y after select = %q, want Rows per page: 50", info.Name)
	}
	if !readTree(t, win).hasText("50 / page") {
		t.Errorf("page-size button label did not update to 50 / page")
	}

	// Controller page-size changes reset to page 1 only when the page differs.
	ctrl.SetPageSize(20)
	if len(sizes) != 2 || sizes[1] != 20 || len(changes) != 1 {
		t.Errorf("SetPageSize(20) sizes=%v changes=%v, want sizes [50 20] changes [1]", sizes, changes)
	}
	ctrl.SetPageSize(20)
	ctrl.SetPageSize(77)
	if len(sizes) != 2 || ctrl.PageSize() != 20 {
		t.Errorf("duplicate/invalid SetPageSize changed state: sizes=%v size=%d", sizes, ctrl.PageSize())
	}
	ctrl.SetPage(4)
	ctrl.SetPageSize(10)
	if len(changes) != 3 || changes[1] != 4 || changes[2] != 1 {
		t.Errorf("changes after SetPage(4)+SetPageSize(10) = %v, want [1 4 1]", changes)
	}
	if len(sizes) != 3 || sizes[2] != 10 {
		t.Errorf("sizes after SetPageSize(10) = %v, want [50 20 10]", sizes)
	}
	if info, _ := elementByDebugName(t, win, "pg.size.page[0]").A11y(); info.Name != "Page 1" || info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("after page reset page[0] = %+v, want selected Page 1", info)
	}

	// Keyboard activation opens the menu from the focused page-size button and
	// Escape dismisses it without a change.
	if err := sizeBtn.Focus(); err != nil {
		t.Fatalf("focus page-size button: %v", err)
	}
	commit(t, win)
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("Enter page-size button: %v", err)
	}
	commit(t, win)
	if !menu.Open() {
		t.Fatalf("Enter on page-size button did not open the menu")
	}
	if err := win.InjectKey(wenyi.KeyDown, 27, 0); err != nil { // Escape
		t.Fatalf("Escape: %v", err)
	}
	commit(t, win)
	if menu.Open() {
		t.Errorf("Escape did not dismiss the page-size menu")
	}
	if len(sizes) != 3 || len(changes) != 3 {
		t.Errorf("dismissing menu emitted callbacks: sizes=%v changes=%v", sizes, changes)
	}

	// Invalid initial page size falls back to the first configured size.
	kit.Pagination(col, fluent.PageCount(3), fluent.PageSizes(25, 50), fluent.PageSize(99),
		fluent.PageSizeLabel("Items per page"), fluent.DebugName("pg.invalidsize"))
	commit(t, win)
	invalidSize := elementByDebugName(t, win, "pg.invalidsize.pagesize")
	if info, _ := invalidSize.A11y(); info.Name != "Items per page: 25" {
		t.Errorf("invalid initial size a11y = %q, want Items per page: 25", info.Name)
	}
}

func TestPaginationDisabledCompactNarrowAndRegistry(t *testing.T) {
	app := newTestApp(t, 760, 620)
	kit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 620)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))

	var disabledChanges []int
	var disabledSizes []int
	var disabledCtrl *fluent.PaginationController
	disabled := kit.Pagination(col,
		fluent.PageCount(6), fluent.CurrentPage(3),
		fluent.PageSizes(10, 20), fluent.Disabled(),
		fluent.OnPageChange(func(page int) { disabledChanges = append(disabledChanges, page) }),
		fluent.OnPageSizeChange(func(size int) { disabledSizes = append(disabledSizes, size) }),
		fluent.PaginationControl(func(c *fluent.PaginationController) { disabledCtrl = c }),
		fluent.DebugName("pg.dis"))
	commit(t, win)
	if disabledCtrl == nil {
		t.Fatalf("disabled PaginationControl missing")
	}
	if r := layoutOf(t, disabled); r.H != 28 {
		t.Errorf("compact medium pagination height = %v, want 28", r.H)
	}
	if r := layoutOf(t, elementByDebugName(t, win, "pg.dis.page[0]")); r.W != 28 || r.H != 28 {
		t.Errorf("compact medium page button = %vx%v, want 28x28", r.W, r.H)
	}
	for _, name := range []string{
		"pg.dis.first", "pg.dis.previous", "pg.dis.page[0]", "pg.dis.page[2]", "pg.dis.page[5]",
		"pg.dis.next", "pg.dis.last", "pg.dis.pagesize",
	} {
		el := elementByDebugName(t, win, name)
		info, err := el.A11y()
		if err != nil || info.Flags&wenyi.A11yFlagDisabled == 0 {
			t.Errorf("disabled %s a11y = %+v err=%v, want disabled flag", name, info, err)
		}
		if el.Enabled() {
			t.Errorf("disabled %s reports Enabled() true", name)
		}
	}
	for _, name := range []string{"pg.dis.first", "pg.dis.previous", "pg.dis.page[0]", "pg.dis.page[5]", "pg.dis.next", "pg.dis.last", "pg.dis.pagesize"} {
		clickElement(t, win, elementByDebugName(t, win, name))
	}
	menu := elementByDebugName(t, win, "pg.dis.pagesize.menu")
	if menu.Open() {
		t.Errorf("disabled page-size button opened its menu")
	}
	disabledCtrl.SetPage(5)
	disabledCtrl.SetPageSize(20)
	if len(disabledChanges) != 0 || len(disabledSizes) != 0 {
		t.Errorf("disabled callbacks fired: changes=%v sizes=%v", disabledChanges, disabledSizes)
	}
	if disabledCtrl.Page() != 3 || disabledCtrl.PageSize() != 10 {
		t.Errorf("disabled controller state = page %d size %d, want 3/10", disabledCtrl.Page(), disabledCtrl.PageSize())
	}

	// PaginationCompact forces the small size and tighter gap even in a
	// comfortable kit; compact density yields the 24px small ramp.
	compact := kit.Pagination(col, fluent.PageCount(8), fluent.CurrentPage(4),
		fluent.PaginationCompact(), fluent.DebugName("pg.compact"))
	commit(t, win)
	if r := layoutOf(t, compact); r.H != 24 {
		t.Errorf("compact pagination height = %v, want 24", r.H)
	}
	if r := layoutOf(t, elementByDebugName(t, win, "pg.compact.page[0]")); r.W != 24 || r.H != 24 {
		t.Errorf("compact page button = %vx%v, want 24x24", r.W, r.H)
	}
	compactPages := elementByDebugName(t, win, "pg.compact.pages")
	compactChildren, err := compactPages.Children()
	if err != nil {
		t.Fatalf("compact pages children: %v", err)
	}
	if len(compactChildren) < 2 {
		t.Fatalf("compact pages children = %d, want at least 2", len(compactChildren))
	}
	firstGap := layoutOf(t, compactChildren[1]).X - (layoutOf(t, compactChildren[0]).X + layoutOf(t, compactChildren[0]).W)
	if firstGap != 2 {
		t.Errorf("compact gap = %v, want 2", firstGap)
	}

	// Narrow width trims first/last buttons and sibling pages so the control
	// fits inside the requested width.
	narrow := kit.Pagination(col, fluent.PageCount(50), fluent.CurrentPage(25),
		fluent.Width(220), fluent.DebugName("pg.narrow"))
	commit(t, win)
	narrowRect := layoutOf(t, narrow)
	if narrowRect.W != 220 {
		t.Errorf("narrow pagination width = %v, want 220", narrowRect.W)
	}
	if hasDebugName(t, win, "pg.narrow.first") || hasDebugName(t, win, "pg.narrow.last") {
		t.Errorf("narrow pagination kept first/last buttons")
	}
	for _, name := range []string{"pg.narrow.page[0]", "pg.narrow.ellipsis[1]", "pg.narrow.page[2]", "pg.narrow.ellipsis[3]", "pg.narrow.page[4]"} {
		if !hasDebugName(t, win, name) {
			t.Errorf("narrow pagination missing %q", name)
		}
	}
	if info, _ := elementByDebugName(t, win, "pg.narrow.page[2]").A11y(); info.Name != "Page 25" || info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("narrow current page = %+v, want selected Page 25", info)
	}
	if info, _ := elementByDebugName(t, win, "pg.narrow.page[4]").A11y(); info.Name != "Page 50" {
		t.Errorf("narrow last page = %+v, want Page 50", info)
	}
	if hasDebugName(t, win, "pg.narrow.page[1]") || hasDebugName(t, win, "pg.narrow.page[3]") {
		t.Errorf("narrow pagination did not trim sibling pages")
	}
	children, err := narrow.Children()
	if err != nil {
		t.Fatalf("narrow children: %v", err)
	}
	for _, child := range children {
		r := layoutOf(t, child)
		if r.X+r.W > narrowRect.X+narrowRect.W+0.5 {
			t.Errorf("narrow child %q overflows: child right=%v root right=%v", child.DebugName(), r.X+r.W, narrowRect.X+narrowRect.W)
		}
	}
	// A wide enough width keeps first/last.
	kit.Pagination(col, fluent.PageCount(5), fluent.CurrentPage(3),
		fluent.Width(420), fluent.DebugName("pg.wide"))
	commit(t, win)
	if !hasDebugName(t, win, "pg.wide.first") || !hasDebugName(t, win, "pg.wide.last") {
		t.Errorf("wide pagination dropped first/last buttons")
	}

	// Zero/negative page counts clamp to a single page with disabled navigation.
	kit.Pagination(col, fluent.PageCount(0), fluent.CurrentPage(9), fluent.DebugName("pg.single"))
	commit(t, win)
	if info, _ := elementByDebugName(t, win, "pg.single.page[0]").A11y(); info.Name != "Page 1" || info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("single page a11y = %+v, want selected Page 1", info)
	}
	for _, name := range []string{"pg.single.previous", "pg.single.next", "pg.single.first", "pg.single.last"} {
		info, _ := elementByDebugName(t, win, name).A11y()
		if info.Flags&wenyi.A11yFlagDisabled == 0 {
			t.Errorf("single page %s flags = %#x, want disabled", name, info.Flags)
		}
	}

	// Registry factory accepts props values and rejects unsupported option types.
	reg, err := app.CreateComponent("fluent.pagination", col, fluent.PaginationProps{
		PageCount: 5, Current: 2, SiblingCount: 1, DebugName: "reg.pg",
	})
	if err != nil {
		t.Fatalf("CreateComponent fluent.pagination: %v", err)
	}
	if reg.DebugName() != "reg.pg" {
		t.Errorf("registry pagination debug name = %q", reg.DebugName())
	}
	commit(t, win)
	if info, _ := elementByDebugName(t, win, "reg.pg.page[1]").A11y(); info.Name != "Page 2" || info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("registry pagination page[1] = %+v, want selected Page 2", info)
	}
	if _, err := app.CreateComponent("fluent.pagination", col, fluent.ButtonProps{}); err == nil {
		t.Errorf("fluent.pagination accepted unsupported options type")
	}
}
