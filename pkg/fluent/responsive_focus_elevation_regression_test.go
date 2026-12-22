// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestVirtualizedFocusDoesNotStealFromExternalControl(t *testing.T) {
	app := newTestApp(t, 820, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 820, 520)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	outside := kit.Button(col, "Outside", fluent.DebugName("reg.focus.outside"))

	const rows = 2000
	data := make([][]string, rows)
	for i := range data {
		data[i] = []string{fmt.Sprintf("R%d", i), "1"}
	}
	var dg *fluent.DataGridController
	kit.DataGrid(col, fluent.DataGridColumns(
		fluent.DataGridColumn{Header: "A", Width: 120}, fluent.DataGridColumn{Header: "B", Width: 120}),
		fluent.DataGridRows(data...), fluent.Width(300), fluent.Height(140),
		fluent.DataGridControl(func(c *fluent.DataGridController) { dg = c }), fluent.DebugName("reg.focus.dg"))

	nodes := make([]fluent.TreeNode, 4000)
	for i := range nodes {
		nodes[i] = fluent.TreeNode{ID: fmt.Sprintf("n%d", i), Label: fmt.Sprintf("Row %04d", i)}
	}
	var tv *fluent.TreeViewController
	kit.TreeView(col, fluent.TreeViewNodes(nodes...), fluent.Height(140),
		fluent.TreeViewControl(func(c *fluent.TreeViewController) { tv = c }), fluent.DebugName("reg.focus.tv"))
	commit(t, win)
	if dg == nil || tv == nil {
		t.Fatal("controllers missing")
	}

	if !dg.FocusCell(1500, 1) {
		t.Fatal("FocusCell failed")
	}
	commit(t, win)
	if !dg.ScrollToCell(100, 0) {
		t.Fatal("ScrollToCell away failed")
	}
	commit(t, win)
	if err := outside.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if !outside.Focused() {
		t.Fatal("outside button did not take focus")
	}
	if !dg.ScrollToCell(1500, 1) {
		t.Fatal("ScrollToCell back failed")
	}
	commit(t, win)
	if !outside.Focused() {
		t.Error("DataGrid scroll-back stole focus from external control")
	}

	if !tv.Focus("n1500") {
		t.Fatal("TreeView Focus failed")
	}
	commit(t, win)
	if !tv.ScrollTo("n3200") {
		t.Fatal("TreeView ScrollTo away failed")
	}
	commit(t, win)
	if err := outside.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if !outside.Focused() {
		t.Fatal("outside button did not take focus after TreeView scroll")
	}
	if !tv.ScrollTo("n1500") {
		t.Fatal("TreeView ScrollTo back failed")
	}
	commit(t, win)
	if !outside.Focused() {
		t.Error("TreeView scroll-back stole focus from external control")
	}
}

func TestAutoAvailableWidthUsesActualComponentWidth(t *testing.T) {
	app := newTestApp(t, 900, 700)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 900, 700)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	// Flex-share sibling case from #176: InfoBar actual width 260 < 480.
	row := kit.Row(col, fluent.Width(760), fluent.Gap(0), fluent.AlignItems(wenyi.AlignCenter))
	kit.Button(row, "Fixed sibling", fluent.Width(500))
	var ibCtrl *fluent.InfoBarController
	ib := kit.InfoBar(row, "Update ready", "Restart when convenient.", fluent.InfoBarSuccess,
		fluent.InfoBarHorizontal(true), fluent.Grow(),
		fluent.InfoBarControl(func(c *fluent.InfoBarController) { ibCtrl = c }), fluent.DebugName("reg.width.ib.flex"))

	// Padded parent case: border-box 300 vs content width 260 with breakpoint 280.
	padded := kit.Column(col, fluent.Width(300), fluent.Padding(20), fluent.AlignItems(wenyi.AlignStretch))
	var paddedCtrl *fluent.InfoBarController
	kit.InfoBar(padded, "Padded", "Content width is 260.", fluent.InfoBarSuccess,
		fluent.InfoBarHorizontal(true), fluent.InfoBarHorizontalBreakpoint(280),
		fluent.InfoBarControl(func(c *fluent.InfoBarController) { paddedCtrl = c }), fluent.DebugName("reg.width.ib.padded"))

	// Padded parent Tabs/CommandBar/Breadcrumb overflow based on content width.
	var tabsCtrl *fluent.TabsController
	kit.Tabs(padded, []fluent.TabItem{
		{Label: "Alpha"}, {Label: "Beta"}, {Label: "Gamma"}, {Label: "Delta"}, {Label: "Epsilon"}, {Label: "Zeta"},
	}, fluent.TabsControl(func(c *fluent.TabsController) { tabsCtrl = c }), fluent.DebugName("reg.width.tabs"))
	var cbCtrl *fluent.CommandBarController
	kit.CommandBar(padded, fluent.CommandBarItems(
		fluent.CommandBarItem{Label: "Save", Icon: fluent.IconSave, OnClick: func() {}},
		fluent.CommandBarItem{Label: "Undo", Icon: fluent.IconUndo, OnClick: func() {}},
		fluent.CommandBarItem{Label: "Redo", Icon: fluent.IconRedo, OnClick: func() {}},
		fluent.CommandBarItem{Label: "Export", Icon: fluent.IconUpload, OnClick: func() {}},
	), fluent.CommandBarControl(func(c *fluent.CommandBarController) { cbCtrl = c }), fluent.DebugName("reg.width.cb"))
	var bcCtrl *fluent.BreadcrumbController
	kit.Breadcrumb(padded, fluent.BreadcrumbItems(
		fluent.BreadcrumbItem{ID: "home", Label: "Home"},
		fluent.BreadcrumbItem{ID: "docs", Label: "Documents"},
		fluent.BreadcrumbItem{ID: "work", Label: "Projects and Workspaces"},
		fluent.BreadcrumbItem{ID: "report", Label: "Annual Report", Current: true},
	), fluent.BreadcrumbControl(func(c *fluent.BreadcrumbController) { bcCtrl = c }), fluent.DebugName("reg.width.bc"))
	commit(t, win)
	commit(t, win)
	if ibCtrl == nil || paddedCtrl == nil || tabsCtrl == nil || cbCtrl == nil || bcCtrl == nil {
		t.Fatal("controllers missing")
	}
	if got := layoutOf(t, ib).W; !popoverNear(got, 260) {
		t.Errorf("flex-share InfoBar width = %v, want 260", got)
	}
	if ibCtrl.Mode() != fluent.InfoBarLayoutStacked {
		t.Errorf("flex-share InfoBar mode = %q, want stacked", ibCtrl.Mode())
	}
	if paddedCtrl.Mode() != fluent.InfoBarLayoutStacked {
		t.Errorf("padded InfoBar mode = %q, want stacked (content 260 < 280)", paddedCtrl.Mode())
	}
	if tabsCtrl.OverflowCount() == 0 {
		t.Error("padded-parent Tabs did not overflow at content width")
	}
	if cbCtrl.OverflowCount() == 0 {
		t.Error("padded-parent CommandBar did not overflow at content width")
	}
	if bcCtrl.OverflowCount() == 0 {
		t.Error("padded-parent Breadcrumb did not collapse at content width")
	}
}

func TestElevationAppliesAmbientAndKeyShadowLayers(t *testing.T) {
	app := newTestApp(t, 760, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 760, 520)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))
	card := kit.Card(col, fluent.Padding(12), fluent.DebugName("reg.shadow.card"))
	kit.Text(card, "Card")
	anchor := kit.Button(col, "Anchor", fluent.DebugName("reg.shadow.anchor"))
	var popCtrl *fluent.PopoverController
	kit.Popover(col, fluent.PopoverAnchor(anchor), fluent.PopoverContent(func(content *wenyi.Element) {
		kit.Text(content, "Shadow popover")
	}), fluent.PopoverControl(func(c *fluent.PopoverController) { popCtrl = c }), fluent.DebugName("reg.shadow.pop"))
	commit(t, win)
	if popCtrl == nil {
		t.Fatal("popover controller missing")
	}
	if err := popCtrl.Show(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	p := kit.Palette()
	check := func(name string, el *wenyi.Element, level int) {
		t.Helper()
		style, err := el.ComputedStyle()
		if err != nil {
			t.Fatalf("%s ComputedStyle: %v", name, err)
		}
		want := p.Shadow(level)
		if style.ShadowAmbientColor.A == 0 || style.ShadowAmbientBlur != want.Ambient.Blur {
			t.Errorf("%s ambient shadow = color:%+v blur:%v, want color:%+v blur:%v",
				name, style.ShadowAmbientColor, style.ShadowAmbientBlur, want.Ambient.Color, want.Ambient.Blur)
		}
		if style.ShadowColor.A == 0 || style.ShadowOffsetY != want.Key.OffsetY || style.ShadowBlur != want.Key.Blur {
			t.Errorf("%s key shadow = color:%+v offsetY:%v blur:%v, want color:%+v offsetY:%v blur:%v",
				name, style.ShadowColor, style.ShadowOffsetY, style.ShadowBlur, want.Key.Color, want.Key.OffsetY, want.Key.Blur)
		}
	}
	check("card", card, fluent.ShadowLevel4)
	check("popover", elementByDebugName(t, win, "reg.shadow.pop.surface"), fluent.ShadowLevel16)
}
