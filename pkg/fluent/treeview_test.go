// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"strings"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func treeViewTestNodes() []fluent.TreeNode {
	return []fluent.TreeNode{
		{
			ID: "docs", Label: "Documents", Icon: fluent.IconFolder, Badge: "3", Expanded: true,
			Children: []fluent.TreeNode{
				{
					ID: "work", Label: "Work", Icon: fluent.IconFolder,
					Children: []fluent.TreeNode{
						{ID: "report", Label: "Report.txt", Icon: fluent.IconDocument, Badge: "New", BadgeColor: fluent.BadgeSuccess},
					},
				},
				{ID: "personal", Label: "Personal", Icon: fluent.IconFolder, Disabled: true},
			},
		},
		{ID: "pics", Label: "Pictures", Icon: fluent.IconFolder, Badge: "12"},
		{ID: "locked", Label: "Locked", Icon: fluent.IconLock, Disabled: true},
	}
}

func TestTreeViewHierarchyPointerKeyboardIconsBadgesAndA11y(t *testing.T) {
	app := newTestApp(t, 760, 480)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 480)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))

	var selections [][]string
	var expandedEvents []string
	var activated []string
	var ctrl *fluent.TreeViewController
	tv := kit.TreeView(col,
		fluent.TreeViewNodes(treeViewTestNodes()...),
		fluent.Height(200),
		fluent.TreeViewLabel("Project tree"),
		fluent.TreeViewOnSelectionChange(func(ids []string) {
			selections = append(selections, append([]string(nil), ids...))
		}),
		fluent.TreeViewOnExpandedChange(func(id string, expanded bool) {
			if expanded {
				expandedEvents = append(expandedEvents, id+":open")
			} else {
				expandedEvents = append(expandedEvents, id+":close")
			}
		}),
		fluent.TreeViewOnActivate(func(id string) { activated = append(activated, id) }),
		fluent.TreeViewControl(func(c *fluent.TreeViewController) { ctrl = c }),
		fluent.DebugName("tv.main"),
	)
	if ctrl == nil {
		t.Fatal("TreeViewControl did not receive a controller")
	}
	commit(t, win)
	if tv.Err() != nil {
		t.Fatalf("TreeView error: %v", tv.Err())
	}
	if got := layoutOf(t, tv); got.W != 760-32 || got.H != 200 {
		t.Fatalf("TreeView rect = %+v, want width %v height 200", got, 760-32)
	}
	if info, _ := tv.A11y(); info.Role != wenyi.A11yRoleList || info.Name != "Project tree" {
		t.Fatalf("TreeView a11y = %+v, want List/Project tree", info)
	}
	if ctrl.VisibleRowCount() != 5 || ctrl.NodeCount() != 6 || ctrl.SelectedID() != "" {
		t.Fatalf("initial controller rows=%d nodes=%d selected=%q", ctrl.VisibleRowCount(), ctrl.NodeCount(), ctrl.SelectedID())
	}
	for _, name := range []string{
		"tv.main.scroll", "tv.main.content", "tv.main.spacer.top", "tv.main.rows",
		"tv.main.spacer.bottom", "tv.main.row[0]", "tv.main.row[0].content",
		"tv.main.row[0].indent", "tv.main.row[0].chevron", "tv.main.row[0].icon",
		"tv.main.row[0].label", "tv.main.row[0].badge", "tv.main.row[0].badge.text",
		"tv.main.row[1]", "tv.main.row[1].label", "tv.main.row[1].chevron",
	} {
		if !hasDebugName(t, win, name) {
			t.Errorf("missing debug name %q", name)
		}
	}
	row0 := elementByDebugName(t, win, "tv.main.row[0]")
	row1 := elementByDebugName(t, win, "tv.main.row[1]")
	row2 := elementByDebugName(t, win, "tv.main.row[2]")
	row3 := elementByDebugName(t, win, "tv.main.row[3]")
	row4 := elementByDebugName(t, win, "tv.main.row[4]")
	if got := layoutOf(t, row0).H; got != 32 {
		t.Fatalf("comfortable row height = %v, want 32", got)
	}
	if got := debugNodeByName(t, win, "tv.main.row[0].label")["text"]; got != "Documents" {
		t.Fatalf("row0 label = %v, want Documents", got)
	}
	if got := debugNodeByName(t, win, "tv.main.row[1].label")["text"]; got != "Work" {
		t.Fatalf("row1 label = %v, want Work", got)
	}
	if got := debugNodeByName(t, win, "tv.main.row[2].label")["text"]; got != "Personal" {
		t.Fatalf("row2 label = %v, want Personal", got)
	}
	if got := debugNodeByName(t, win, "tv.main.row[3].label")["text"]; got != "Pictures" {
		t.Fatalf("row3 label = %v, want Pictures", got)
	}
	if got := debugNodeByName(t, win, "tv.main.row[4].label")["text"]; got != "Locked" {
		t.Fatalf("row4 label = %v, want Locked", got)
	}
	if got := debugNodeByName(t, win, "tv.main.row[0].badge.text")["text"]; got != "3" {
		t.Fatalf("row0 badge = %v, want 3", got)
	}
	if got := debugNodeByName(t, win, "tv.main.row[3].badge.text")["text"]; got != "12" {
		t.Fatalf("row3 badge = %v, want 12", got)
	}
	if !debugVisibleByName(t, win, "tv.main.row[0].chevron") || !debugVisibleByName(t, win, "tv.main.row[0].icon") {
		t.Fatal("row0 chevron/icon hidden")
	}
	if debugVisibleByName(t, win, "tv.main.row[3].chevron") {
		t.Fatal("leaf Pictures shows a chevron")
	}
	if got := styleColor(debugNodeByName(t, win, "tv.main.row[0].badge"), "background"); got != p.BrandBackground2 {
		t.Fatalf("row0 brand tint badge background = %+v, want %+v", got, p.BrandBackground2)
	}
	if info, _ := row0.A11y(); info.Role != wenyi.A11yRoleListItem || info.Name != "Documents" ||
		info.Description != "Level 1" || info.Flags&wenyi.A11yFlagExpanded == 0 ||
		info.Flags&wenyi.A11yFlagSelected != 0 {
		t.Fatalf("row0 a11y = %+v, want ListItem Documents Level 1 Expanded", info)
	}
	if info, _ := row1.A11y(); info.Role != wenyi.A11yRoleListItem || info.Description != "Level 2" ||
		info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Fatalf("row1 a11y = %+v, want ListItem Level 2 collapsed", info)
	}
	if info, _ := row2.A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 || row2.Enabled() {
		t.Fatalf("disabled row2 a11y = %+v enabled=%v", info, row2.Enabled())
	}
	if info, _ := row4.A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 || row4.Enabled() {
		t.Fatalf("disabled row4 a11y = %+v enabled=%v", info, row4.Enabled())
	}
	if !row0.Focusable() || row1.Focusable() || row2.Focusable() || row3.Focusable() || row4.Focusable() {
		t.Fatalf("initial roving focusable = %v/%v/%v/%v/%v, want only row0",
			row0.Focusable(), row1.Focusable(), row2.Focusable(), row3.Focusable(), row4.Focusable())
	}
	if got := debugNodeByName(t, win, "tv.main.row[1].icon")["text"]; got == "" {
		t.Fatal("row1 icon glyph missing")
	}

	// Keyboard Right on expanded Documents moves focus/selection to first
	// enabled child Work.
	if err := row0.Focus(); err != nil {
		t.Fatalf("row0.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 39, 0) // Right -> Work
	commit(t, win)
	if ctrl.FocusedID() != "work" || !row1.Focused() || len(selections) != 1 || selections[0][0] != "work" {
		t.Fatalf("Right child focus=%q focused=%v selections=%v", ctrl.FocusedID(), row1.Focused(), selections)
	}
	// Right on collapsed Work expands it and reveals Report.txt without layout jumps.
	workY := layoutOf(t, row1).Y
	injectKey(t, win, 39, 0)
	commit(t, win)
	if ctrl.VisibleRowCount() != 6 || !ctrl.IsExpanded("work") {
		t.Fatalf("Right expand work rows=%d expanded=%v", ctrl.VisibleRowCount(), ctrl.IsExpanded("work"))
	}
	if len(expandedEvents) != 1 || expandedEvents[0] != "work:open" {
		t.Fatalf("expanded events after work open = %v", expandedEvents)
	}
	if got := layoutOf(t, row1).Y; got != workY {
		t.Fatalf("expanding Work shifted its row from %v to %v", workY, got)
	}
	reportRow := elementByDebugName(t, win, "tv.main.row[2]")
	if got := debugNodeByName(t, win, "tv.main.row[2].label")["text"]; got != "Report.txt" {
		t.Fatalf("row2 label after expand = %v, want Report.txt", got)
	}
	if got := debugNodeByName(t, win, "tv.main.row[2].badge.text")["text"]; got != "New" {
		t.Fatalf("report badge = %v, want New", got)
	}
	if got := styleColor(debugNodeByName(t, win, "tv.main.row[2].badge"), "background"); got != p.PaletteGreenBackground1 {
		t.Fatalf("success tint badge background = %+v, want %+v", got, p.PaletteGreenBackground1)
	}
	if got := layoutOf(t, reportRow).H; got != 32 {
		t.Fatalf("report row height = %v, want 32", got)
	}
	// Right on expanded Work focuses Report.txt and selects it.
	injectKey(t, win, 39, 0)
	commit(t, win)
	if ctrl.FocusedID() != "report" || !reportRow.Focused() || len(selections) != 2 || selections[1][0] != "report" {
		t.Fatalf("Right report focus=%q focused=%v selections=%v", ctrl.FocusedID(), reportRow.Focused(), selections)
	}
	if info, _ := reportRow.A11y(); info.Flags&wenyi.A11yFlagSelected == 0 || info.ValueNow != 1 {
		t.Fatalf("selected report a11y = %+v, want Selected/1", info)
	}
	if got := styleColor(debugNodeByName(t, win, "tv.main.row[2]"), "background"); got != p.SubtleBackgroundSelected {
		t.Fatalf("selected report background = %+v, want %+v", got, p.SubtleBackgroundSelected)
	}
	// Left on leaf Report moves focus/selection to parent Work.
	injectKey(t, win, 37, 0)
	commit(t, win)
	if ctrl.FocusedID() != "work" || !row1.Focused() || len(selections) != 3 || selections[2][0] != "work" {
		t.Fatalf("Left parent focus=%q focused=%v selections=%v", ctrl.FocusedID(), row1.Focused(), selections)
	}
	// Left on expanded Work collapses it.
	injectKey(t, win, 37, 0)
	commit(t, win)
	if ctrl.VisibleRowCount() != 5 || ctrl.IsExpanded("work") || len(expandedEvents) != 2 || expandedEvents[1] != "work:close" {
		t.Fatalf("Left collapse rows=%d expanded=%v events=%v", ctrl.VisibleRowCount(), ctrl.IsExpanded("work"), expandedEvents)
	}
	if debugVisibleByName(t, win, "tv.main.row[2].label") && debugNodeByName(t, win, "tv.main.row[2].label")["text"] == "Report.txt" {
		t.Fatal("collapsed Work child Report.txt still visible")
	}
	// Down skips disabled Personal and selects Pictures; Up skips it back to Work.
	injectKey(t, win, 40, 0)
	commit(t, win)
	if ctrl.FocusedID() != "pics" || !elementByDebugName(t, win, "tv.main.row[3]").Focused() {
		t.Fatalf("Down skip disabled focused=%q", ctrl.FocusedID())
	}
	injectKey(t, win, 38, 0)
	commit(t, win)
	if ctrl.FocusedID() != "work" {
		t.Fatalf("Up skip disabled focused=%q, want work", ctrl.FocusedID())
	}
	injectKey(t, win, 35, 0) // End -> last enabled Pictures (Locked disabled)
	commit(t, win)
	if ctrl.FocusedID() != "pics" {
		t.Fatalf("End focused=%q, want pics", ctrl.FocusedID())
	}
	injectKey(t, win, 36, 0) // Home -> Documents
	commit(t, win)
	if ctrl.FocusedID() != "docs" {
		t.Fatalf("Home focused=%q, want docs", ctrl.FocusedID())
	}
	// Enter on expandable Documents collapses/expands and invokes OnActivate.
	injectKey(t, win, 13, 0)
	commit(t, win)
	if ctrl.IsExpanded("docs") || ctrl.VisibleRowCount() != 3 {
		t.Fatalf("Enter collapse docs expanded=%v rows=%d", ctrl.IsExpanded("docs"), ctrl.VisibleRowCount())
	}
	injectKey(t, win, 13, 0)
	commit(t, win)
	if !ctrl.IsExpanded("docs") || ctrl.VisibleRowCount() != 5 {
		t.Fatalf("Enter expand docs expanded=%v rows=%d", ctrl.IsExpanded("docs"), ctrl.VisibleRowCount())
	}
	if len(activated) != 2 || activated[0] != "docs" || activated[1] != "docs" {
		t.Fatalf("activated after docs Enter = %v", activated)
	}
	// Expand Work, focus Report, Enter leaf selects and activates.
	ctrl.Expand("work")
	ctrl.Focus("report")
	commit(t, win)
	injectKey(t, win, 13, 0)
	commit(t, win)
	if len(activated) != 3 || activated[2] != "report" || ctrl.SelectedID() != "report" {
		t.Fatalf("leaf Enter activated=%v selected=%q", activated, ctrl.SelectedID())
	}

	// Pointer: chevron toggles expansion without selecting; row click selects;
	// disabled row ignores pointer clicks.
	prevSelCount := len(selections)
	chev := layoutOf(t, elementByDebugName(t, win, "tv.main.row[0].chevron"))
	pointerClick(t, win, chev)
	commit(t, win)
	if ctrl.IsExpanded("docs") || ctrl.VisibleRowCount() != 3 || len(selections) != prevSelCount {
		t.Fatalf("chevron click expanded=%v rows=%d selections=%v", ctrl.IsExpanded("docs"), ctrl.VisibleRowCount(), selections)
	}
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "tv.main.row[0].chevron")))
	commit(t, win)
	if !ctrl.IsExpanded("docs") || ctrl.VisibleRowCount() != 6 {
		t.Fatalf("chevron re-expand expanded=%v rows=%d", ctrl.IsExpanded("docs"), ctrl.VisibleRowCount())
	}
	// Click Work row label selects Work (single selection).
	workLabel := layoutOf(t, elementByDebugName(t, win, "tv.main.row[1].label"))
	pointerClick(t, win, workLabel)
	commit(t, win)
	if ctrl.SelectedID() != "work" || ctrl.FocusedID() != "work" || len(selections) != prevSelCount+1 {
		t.Fatalf("row click selected=%q focused=%q selections=%v", ctrl.SelectedID(), ctrl.FocusedID(), selections)
	}
	// Disabled Locked row (index 5 while Work expanded) ignores click.
	lockedRect := layoutOf(t, elementByDebugName(t, win, "tv.main.row[5]"))
	pointerClick(t, win, lockedRect)
	commit(t, win)
	if ctrl.SelectedID() != "work" {
		t.Fatalf("disabled row click changed selection to %q", ctrl.SelectedID())
	}
	// Disabled Personal row (index 3 while Work and Report are expanded) click
	// is ignored too.
	personalRect := layoutOf(t, elementByDebugName(t, win, "tv.main.row[3]"))
	pointerClick(t, win, personalRect)
	commit(t, win)
	if ctrl.SelectedID() != "work" {
		t.Fatalf("disabled Personal click changed selection to %q", ctrl.SelectedID())
	}
}

func TestTreeViewMultiSelectionControllerAndLazyExpansion(t *testing.T) {
	app := newTestApp(t, 760, 480)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 480)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))

	var multiSelections [][]string
	var multiCtrl *fluent.TreeViewController
	kit.TreeView(col,
		fluent.TreeViewNodes(
			fluent.TreeNode{ID: "a", Label: "Alpha"},
			fluent.TreeNode{ID: "b", Label: "Beta", Disabled: true},
			fluent.TreeNode{ID: "c", Label: "Gamma"},
		),
		fluent.Height(160),
		fluent.TreeViewMultiSelect(true),
		fluent.TreeViewOnSelectionChange(func(ids []string) {
			multiSelections = append(multiSelections, append([]string(nil), ids...))
		}),
		fluent.TreeViewControl(func(c *fluent.TreeViewController) { multiCtrl = c }),
		fluent.DebugName("tv.multi"),
	)
	if multiCtrl == nil {
		t.Fatal("multi controller missing")
	}
	commit(t, win)
	rowA := elementByDebugName(t, win, "tv.multi.row[0]")
	rowB := elementByDebugName(t, win, "tv.multi.row[1]")
	rowC := elementByDebugName(t, win, "tv.multi.row[2]")
	pointerClick(t, win, layoutOf(t, rowA))
	commit(t, win)
	if got := multiCtrl.SelectedIDs(); len(got) != 1 || got[0] != "a" {
		t.Fatalf("multi click A selected=%v", got)
	}
	pointerClick(t, win, layoutOf(t, rowC))
	commit(t, win)
	if got := multiCtrl.SelectedIDs(); len(got) != 2 || got[0] != "a" || got[1] != "c" {
		t.Fatalf("multi click C selected=%v, want [a c]", got)
	}
	if info, _ := rowA.A11y(); info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Fatalf("rowA not Selected: %+v", info)
	}
	pointerClick(t, win, layoutOf(t, rowB))
	commit(t, win)
	if got := multiCtrl.SelectedIDs(); len(got) != 2 {
		t.Fatalf("disabled click changed multi selection: %v", got)
	}
	pointerClick(t, win, layoutOf(t, rowA))
	commit(t, win)
	if got := multiCtrl.SelectedIDs(); len(got) != 1 || got[0] != "c" {
		t.Fatalf("multi toggle A off selected=%v, want [c]", got)
	}
	// Controller Select replaces selection; ToggleSelect adds; ClearSelection clears.
	if !multiCtrl.Select("a") || !multiCtrl.IsSelected("a") || len(multiCtrl.SelectedIDs()) != 1 {
		t.Fatalf("controller Select(a) selected=%v", multiCtrl.SelectedIDs())
	}
	if !multiCtrl.ToggleSelect("c") || len(multiCtrl.SelectedIDs()) != 2 || multiCtrl.SelectedIDs()[1] != "c" {
		t.Fatalf("controller ToggleSelect(c) selected=%v", multiCtrl.SelectedIDs())
	}
	// Arrow navigation moves focus without changing multi selection; Space toggles focused.
	if err := rowA.Focus(); err != nil {
		t.Fatalf("rowA.Focus: %v", err)
	}
	commit(t, win)
	before := len(multiSelections)
	injectKey(t, win, 40, 0) // Down -> skips disabled Beta to Gamma
	commit(t, win)
	if multiCtrl.FocusedID() != "c" || len(multiCtrl.SelectedIDs()) != 2 || len(multiSelections) != before {
		t.Fatalf("multi Down focused=%q selected=%v callbacks=%d->%d",
			multiCtrl.FocusedID(), multiCtrl.SelectedIDs(), before, len(multiSelections))
	}
	injectKey(t, win, 32, 0) // Space toggles Gamma off
	commit(t, win)
	if got := multiCtrl.SelectedIDs(); len(got) != 1 || got[0] != "a" {
		t.Fatalf("Space toggle Gamma selected=%v, want [a]", got)
	}
	if !multiCtrl.ClearSelection() || len(multiCtrl.SelectedIDs()) != 0 || multiCtrl.ClearSelection() {
		t.Fatalf("ClearSelection selected=%v", multiCtrl.SelectedIDs())
	}
	if multiCtrl.Select("b") {
		t.Fatal("Select disabled node returned true")
	}
	if multiCtrl.ToggleSelect("missing") || multiCtrl.Select("missing") {
		t.Fatal("missing node selection returned true")
	}

	// Lazy expansion: callback called once, children appear with fixed row
	// geometry and no jump, collapse/re-expand reuses loaded children.
	lazyCalls := 0
	var lazyExpanded []string
	var lazyCtrl *fluent.TreeViewController
	kit.TreeView(col,
		fluent.TreeViewNodes(
			fluent.TreeNode{ID: "lazy", Label: "Lazy root", Lazy: true, Icon: fluent.IconFolder},
			fluent.TreeNode{ID: "empty", Label: "Empty lazy", Lazy: true},
			fluent.TreeNode{ID: "tail", Label: "Tail"},
		),
		fluent.Height(180),
		fluent.TreeViewOnLazyExpand(func(id string) []fluent.TreeNode {
			lazyCalls++
			if id == "lazy" {
				return []fluent.TreeNode{
					{ID: "l1", Label: "Lazy child 1"},
					{ID: "l2", Label: "Lazy child 2", Disabled: true},
					{ID: "l3", Label: "Lazy child 3", Badge: "9"},
				}
			}
			return nil
		}),
		fluent.TreeViewOnExpandedChange(func(id string, expanded bool) {
			if expanded {
				lazyExpanded = append(lazyExpanded, id+":open")
			} else {
				lazyExpanded = append(lazyExpanded, id+":close")
			}
		}),
		fluent.TreeViewControl(func(c *fluent.TreeViewController) { lazyCtrl = c }),
		fluent.DebugName("tv.lazy"),
	)
	if lazyCtrl == nil {
		t.Fatal("lazy controller missing")
	}
	commit(t, win)
	if lazyCtrl.VisibleRowCount() != 3 || lazyCtrl.NodeCount() != 3 || lazyCalls != 0 {
		t.Fatalf("lazy init rows=%d nodes=%d calls=%d", lazyCtrl.VisibleRowCount(), lazyCtrl.NodeCount(), lazyCalls)
	}
	lazyRow0 := elementByDebugName(t, win, "tv.lazy.row[0]")
	tailRow := elementByDebugName(t, win, "tv.lazy.row[2]")
	if !debugVisibleByName(t, win, "tv.lazy.row[0].chevron") {
		t.Fatal("lazy node missing chevron")
	}
	y0 := layoutOf(t, lazyRow0).Y
	tailY := layoutOf(t, tailRow).Y
	// Click chevron to load children.
	chev := layoutOf(t, elementByDebugName(t, win, "tv.lazy.row[0].chevron"))
	pointerClick(t, win, chev)
	commit(t, win)
	if lazyCalls != 1 || lazyCtrl.VisibleRowCount() != 6 || lazyCtrl.NodeCount() != 6 {
		t.Fatalf("lazy expand calls=%d rows=%d nodes=%d", lazyCalls, lazyCtrl.VisibleRowCount(), lazyCtrl.NodeCount())
	}
	if len(lazyExpanded) != 1 || lazyExpanded[0] != "lazy:open" {
		t.Fatalf("lazy expanded events = %v", lazyExpanded)
	}
	if got := layoutOf(t, lazyRow0).Y; got != y0 {
		t.Fatalf("lazy root row shifted from %v to %v", y0, got)
	}
	if got := layoutOf(t, elementByDebugName(t, win, "tv.lazy.row[1]")).H; got != 32 {
		t.Fatalf("lazy child row height = %v, want 32", got)
	}
	if got := debugNodeByName(t, win, "tv.lazy.row[1].label")["text"]; got != "Lazy child 1" {
		t.Fatalf("lazy child1 label = %v", got)
	}
	if got := debugNodeByName(t, win, "tv.lazy.row[3].badge.text")["text"]; got != "9" {
		t.Fatalf("lazy child3 badge = %v, want 9", got)
	}
	if layoutOf(t, elementByDebugName(t, win, "tv.lazy.row[5]")).Y <= tailY {
		t.Fatal("tail row did not move down after lazy children appeared")
	}
	// Collapse and re-expand: callback not called again, children reused.
	if !lazyCtrl.Collapse("lazy") || lazyCtrl.VisibleRowCount() != 3 || len(lazyExpanded) != 2 || lazyExpanded[1] != "lazy:close" {
		t.Fatalf("collapse lazy rows=%d events=%v", lazyCtrl.VisibleRowCount(), lazyExpanded)
	}
	if !lazyCtrl.Expand("lazy") || lazyCalls != 1 || lazyCtrl.VisibleRowCount() != 6 {
		t.Fatalf("re-expand lazy calls=%d rows=%d", lazyCalls, lazyCtrl.VisibleRowCount())
	}
	// Empty lazy node loads once, has no children, hides chevron and does not emit open.
	if lazyCtrl.Expand("empty") {
		t.Fatal("empty lazy Expand returned true")
	}
	if lazyCalls != 2 || lazyCtrl.VisibleRowCount() != 6 {
		t.Fatalf("empty lazy calls=%d rows=%d", lazyCalls, lazyCtrl.VisibleRowCount())
	}
	if lazyCtrl.IsExpanded("empty") {
		t.Fatal("empty lazy node reports expanded")
	}
	if !lazyCtrl.Focus("l3") || lazyCtrl.FocusedID() != "l3" {
		t.Fatalf("Focus l3 focused=%q", lazyCtrl.FocusedID())
	}
	commit(t, win)
	if !debugVisibleByName(t, win, "tv.lazy.row[3]") {
		t.Fatal("focused lazy child row3 not visible")
	}
}

func TestTreeViewVirtualizationScrollingCompactAndRegistry(t *testing.T) {
	app := newTestApp(t, 760, 480)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 480)
	root := resetRoot(t, win, p.Background2)

	const total = 2000
	nodes := make([]fluent.TreeNode, 0, total)
	for i := 0; i < total; i++ {
		nodes = append(nodes, fluent.TreeNode{
			ID:    fmt.Sprintf("n%d", i),
			Label: fmt.Sprintf("Item %d", i+1),
			Badge: fmt.Sprintf("%d", i%10),
		})
	}
	var ctrl *fluent.TreeViewController
	tv := kit.TreeView(root,
		fluent.TreeViewNodes(nodes...),
		fluent.Height(160),
		fluent.TreeViewControl(func(c *fluent.TreeViewController) { ctrl = c }),
		fluent.DebugName("tv.virt"),
	)
	if ctrl == nil {
		t.Fatal("virtual controller missing")
	}
	commit(t, win)
	if tv.Err() != nil {
		t.Fatalf("TreeView error: %v", tv.Err())
	}
	if ctrl.VisibleRowCount() != total || ctrl.NodeCount() != total {
		t.Fatalf("virtual counts rows=%d nodes=%d, want %d", ctrl.VisibleRowCount(), ctrl.NodeCount(), total)
	}
	// Only a bounded row-slot pool exists regardless of the 2000 nodes.
	tree := readTree(t, win)
	rowNodes := 0
	for _, n := range tree.Nodes {
		if name, _ := n["debug_name"].(string); strings.HasPrefix(name, "tv.virt.row[") &&
			!strings.Contains(strings.TrimPrefix(name, "tv.virt.row["), "].") {
			rowNodes++
		}
	}
	if rowNodes == 0 || rowNodes > 14 {
		t.Fatalf("virtualized rendered row slots = %d, want bounded pool <= 14", rowNodes)
	}
	if tree.findTextNode("Item 1") == nil || tree.findTextNode("Item 100") != nil {
		t.Fatalf("initial virtual window wrong: Item 1=%v Item 100=%v",
			tree.findTextNode("Item 1") != nil, tree.findTextNode("Item 100") != nil)
	}
	scroll := elementByDebugName(t, win, "tv.virt.scroll")
	if scroll.MaxOffset() <= 0 {
		t.Fatalf("virtual scroll MaxOffset = %v, want > 0", scroll.MaxOffset())
	}
	// Controller ScrollTo scrolls to the node row and reuses slots.
	if !ctrl.ScrollTo("n1000") {
		t.Fatal("ScrollTo n1000 returned false")
	}
	commit(t, win)
	if scroll.Offset() <= 0 {
		t.Fatalf("scroll offset after ScrollTo = %v, want > 0", scroll.Offset())
	}
	tree = readTree(t, win)
	if tree.findTextNode("Item 1001") == nil || tree.findTextNode("Item 1") != nil {
		t.Fatalf("scrolled virtual window wrong: Item 1001=%v Item 1=%v",
			tree.findTextNode("Item 1001") != nil, tree.findTextNode("Item 1") != nil)
	}
	// Focus scrolls the target into view and focuses its slot.
	if !ctrl.Focus("n1500") {
		t.Fatal("Focus n1500 returned false")
	}
	commit(t, win)
	if ctrl.FocusedID() != "n1500" {
		t.Fatalf("focused id = %q, want n1500", ctrl.FocusedID())
	}
	tree = readTree(t, win)
	if tree.findTextNode("Item 1501") == nil {
		t.Fatal("focused virtual row Item 1501 not rendered")
	}
	rowNodes = 0
	for _, n := range tree.Nodes {
		if name, _ := n["debug_name"].(string); strings.HasPrefix(name, "tv.virt.row[") &&
			!strings.Contains(strings.TrimPrefix(name, "tv.virt.row["), "].") {
			rowNodes++
		}
	}
	if rowNodes > 14 {
		t.Fatalf("virtual pool grew to %d slots after scrolling, want <= 14", rowNodes)
	}
	// Native scroll event updates the rendered window via ScrollTo/ScrollBy.
	if err := scroll.ScrollTo(3200); err != nil {
		t.Fatalf("ScrollTo native: %v", err)
	}
	commit(t, win)
	if scroll.Offset() <= 0 {
		t.Fatalf("native scroll offset = %v after ScrollTo", scroll.Offset())
	}
	tree = readTree(t, win)
	if tree.findTextNode("Item 101") == nil && tree.findTextNode("Item 102") == nil {
		t.Fatalf("native scroll did not render window around row 100")
	}

	// Compact density row/indent/badge geometry.
	app2 := newTestApp(t, 600, 360)
	compactKit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	if err := app2.Use(compactKit); err != nil {
		t.Fatal(err)
	}
	p2 := compactKit.Palette()
	win2 := newTestWindow(t, app2, 600, 360)
	root2 := resetRoot(t, win2, p2.Background2)
	var compactCtrl *fluent.TreeViewController
	compactKit.TreeView(root2,
		fluent.TreeViewNodes(
			fluent.TreeNode{ID: "p", Label: "Parent", Badge: "1", Expanded: true, Children: []fluent.TreeNode{
				{ID: "c", Label: "Child", Icon: fluent.IconDocument},
			}},
		),
		fluent.Height(120),
		fluent.TreeViewControl(func(c *fluent.TreeViewController) { compactCtrl = c }),
		fluent.DebugName("tv.compact"),
	)
	commit(t, win2)
	if compactCtrl == nil || compactCtrl.VisibleRowCount() != 2 {
		t.Fatalf("compact controller=%v", compactCtrl)
	}
	if got := layoutOf(t, elementByDebugName(t, win2, "tv.compact.row[0]")).H; got != 28 {
		t.Fatalf("compact row height = %v, want 28", got)
	}
	if got := layoutOf(t, elementByDebugName(t, win2, "tv.compact.row[0].badge")).H; got != 18 {
		t.Fatalf("compact badge height = %v, want 18", got)
	}
	comfortable := fluent.WinUIMetrics().TreeView
	compact := fluent.CompactMetrics().TreeView
	if compact.RowHeight >= comfortable.RowHeight || compact.Indent >= comfortable.Indent ||
		compact.BadgeHeight >= comfortable.BadgeHeight || compact.PaddingH >= comfortable.PaddingH ||
		compact.IconSize >= comfortable.IconSize || compact.DefaultHeight >= comfortable.DefaultHeight {
		t.Fatalf("compact TreeView metrics not smaller: compact=%+v comfortable=%+v", compact, comfortable)
	}

	// Registry value/pointer/nil options and deterministic debug names.
	reg, err := app.CreateComponent("fluent.treeview", root, fluent.TreeViewProps{
		Nodes: []fluent.TreeNode{
			{ID: "r", Label: "Registry root", Expanded: true, Children: []fluent.TreeNode{{ID: "rc", Label: "Registry child"}}},
		},
		Height:    120,
		DebugName: "registry.tv",
	})
	if err != nil {
		t.Fatalf("CreateComponent treeview: %v", err)
	}
	if got := reg.DebugName(); got != "registry.tv" {
		t.Fatalf("registry TreeView DebugName = %q", got)
	}
	regPtr, err := app.CreateComponent("fluent.treeview", root, &fluent.TreeViewProps{
		Nodes:  []fluent.TreeNode{{Label: "Pointer root"}},
		Height: 100,
	})
	if err != nil {
		t.Fatalf("CreateComponent treeview pointer: %v", err)
	}
	if got := regPtr.DebugName(); got != "fluent.treeview" {
		t.Fatalf("pointer TreeView DebugName = %q, want fluent.treeview", got)
	}
	if _, err := app.CreateComponent("fluent.treeview", root, nil); err != nil {
		t.Fatalf("CreateComponent treeview nil: %v", err)
	}
	commit(t, win)
	requireDebugNames(t, readTree(t, win),
		"registry.tv", "registry.tv.scroll", "registry.tv.content", "registry.tv.spacer.top",
		"registry.tv.rows", "registry.tv.spacer.bottom", "registry.tv.row[0]",
		"registry.tv.row[0].content", "registry.tv.row[0].chevron", "registry.tv.row[0].label",
		"registry.tv.row[1]", "registry.tv.row[1].label", "fluent.treeview",
	)
}
