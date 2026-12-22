// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestTreeViewControllerToggleSelectSingleMode(t *testing.T) {
	app := newTestApp(t, 560, 360)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 560, 360)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	nodes := []fluent.TreeNode{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C", Disabled: true}}
	var single, multi *fluent.TreeViewController
	kit.TreeView(col, fluent.TreeViewNodes(nodes...), fluent.Height(160),
		fluent.TreeViewControl(func(c *fluent.TreeViewController) { single = c }), fluent.DebugName("reg.tv.single"))
	kit.TreeView(col, fluent.TreeViewNodes(nodes...), fluent.Height(160),
		fluent.TreeViewSelectionMode(fluent.TreeViewMultipleSelection),
		fluent.TreeViewControl(func(c *fluent.TreeViewController) { multi = c }), fluent.DebugName("reg.tv.multi"))
	commit(t, win)
	if single == nil || multi == nil {
		t.Fatal("TreeView controller missing")
	}
	if !single.ToggleSelect("a") || single.SelectedID() != "a" {
		t.Fatalf("single toggle on a: ids=%v", single.SelectedIDs())
	}
	if !single.ToggleSelect("b") {
		t.Fatal("single toggle b returned false")
	}
	if got := single.SelectedIDs(); len(got) != 1 || got[0] != "b" {
		t.Errorf("single ToggleSelect accumulated selections: %v", got)
	}
	if !single.ToggleSelect("b") {
		t.Fatal("single toggle b off returned false")
	}
	if len(single.SelectedIDs()) != 0 {
		t.Errorf("single toggle off left selection: %v", single.SelectedIDs())
	}
	if single.ToggleSelect("c") {
		t.Error("single ToggleSelect disabled node returned true")
	}
	if !multi.ToggleSelect("a") || !multi.ToggleSelect("b") {
		t.Fatal("multi toggle failed")
	}
	if got := multi.SelectedIDs(); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("multi selections = %v, want [a b]", got)
	}
	if !multi.ToggleSelect("a") {
		t.Fatal("multi toggle off failed")
	}
	if got := multi.SelectedIDs(); len(got) != 1 || got[0] != "b" {
		t.Errorf("multi after toggle off = %v, want [b]", got)
	}
}

func TestTreeViewDisabledPolicyConsistent(t *testing.T) {
	app := newTestApp(t, 620, 420)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 620, 420)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	var expandedEvents []string
	var activated []string
	var ctrl *fluent.TreeViewController
	tv := kit.TreeView(col, fluent.TreeViewNodes(
		fluent.TreeNode{ID: "locked", Label: "Locked", Disabled: true, Expanded: true, Children: []fluent.TreeNode{
			{ID: "child", Label: "Child"},
		}},
		fluent.TreeNode{ID: "open", Label: "Open", Expanded: true, Children: []fluent.TreeNode{
			{ID: "leaf", Label: "Leaf"},
		}},
	), fluent.Height(180),
		fluent.TreeViewOnExpandedChange(func(id string, expanded bool) {
			expandedEvents = append(expandedEvents, fmt.Sprintf("%s:%v", id, expanded))
		}),
		fluent.TreeViewOnActivate(func(id string) { activated = append(activated, id) }),
		fluent.TreeViewControl(func(c *fluent.TreeViewController) { ctrl = c }), fluent.DebugName("reg.tv.disabled"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("TreeView controller missing")
	}
	if ctrl.Collapse("locked") || !ctrl.IsExpanded("locked") {
		t.Error("disabled node collapsed through controller")
	}
	if ctrl.ToggleExpanded("locked") || !ctrl.IsExpanded("locked") {
		t.Error("disabled node toggled through controller")
	}
	if ctrl.Expand("locked") {
		t.Error("disabled node expand returned true")
	}
	if ctrl.Select("locked") || ctrl.ToggleSelect("locked") {
		t.Error("disabled node selection returned true")
	}
	if len(expandedEvents) != 0 {
		t.Errorf("disabled operations emitted expand callbacks: %v", expandedEvents)
	}
	// Pointer click on disabled row does not activate or expand.
	row := elementByDebugName(t, win, "reg.tv.disabled.row[0]")
	clickElement(t, win, row)
	commit(t, win)
	if len(activated) != 0 || len(expandedEvents) != 0 {
		t.Errorf("disabled pointer click callbacks activated=%v expanded=%v", activated, expandedEvents)
	}
	// Enabled node behavior remains unchanged.
	if !ctrl.Collapse("open") || ctrl.IsExpanded("open") {
		t.Error("enabled node collapse failed")
	}
	if len(expandedEvents) != 1 || expandedEvents[0] != "open:false" {
		t.Errorf("enabled expand events = %v", expandedEvents)
	}
	_ = tv
}

func TestTreeViewSlotRecyclingKeepsLogicalFocus(t *testing.T) {
	app := newTestApp(t, 720, 480)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 720, 480)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	nodes := make([]fluent.TreeNode, 4000)
	for i := range nodes {
		nodes[i] = fluent.TreeNode{ID: fmt.Sprintf("n%d", i), Label: fmt.Sprintf("Row %04d", i)}
	}
	var ctrl *fluent.TreeViewController
	kit.TreeView(col, fluent.TreeViewNodes(nodes...), fluent.Height(220),
		fluent.TreeViewControl(func(c *fluent.TreeViewController) { ctrl = c }), fluent.DebugName("reg.tv.scroll"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("TreeView controller missing")
	}
	if !ctrl.Focus("n1500") || ctrl.FocusedID() != "n1500" {
		t.Fatalf("Focus n1500 failed: focused=%q", ctrl.FocusedID())
	}
	commit(t, win)
	if !ctrl.ScrollTo("n3200") {
		t.Fatal("ScrollTo n3200 failed")
	}
	commit(t, win)
	if ctrl.FocusedID() != "n1500" {
		t.Errorf("FocusedID after scroll away = %q, want n1500", ctrl.FocusedID())
	}
	// No recycled slot should remain natively focused for a different row.
	for _, slot := range []int{0, 1, 2, 3, 4} {
		name := fmt.Sprintf("reg.tv.scroll.row[%d]", slot)
		if el := elementByDebugName(t, win, name); el.Focused() {
			t.Errorf("recycled slot %s remained focused", name)
		}
	}
	if !ctrl.ScrollTo("n1500") {
		t.Fatal("ScrollTo n1500 failed")
	}
	commit(t, win)
	focusedRow := -1
	for slot := 0; slot < 8; slot++ {
		name := fmt.Sprintf("reg.tv.scroll.row[%d]", slot)
		if el := elementByDebugName(t, win, name); el.Focused() {
			focusedRow = slot
			if got := debugNodeByName(t, win, name+".label")["text"]; got != "Row 1500" {
				t.Errorf("focused recycled slot %s label = %v, want Row 1500", name, got)
			}
			break
		}
	}
	if focusedRow < 0 {
		t.Fatal("logical focused row n1500 was not refocused after scrolling back")
	}
	injectKey(t, win, 40, 0) // Down -> n1501
	commit(t, win)
	if ctrl.FocusedID() != "n1501" {
		t.Errorf("Down after recycling focused %q, want n1501", ctrl.FocusedID())
	}
}
