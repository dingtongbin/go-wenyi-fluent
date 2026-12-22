// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestTabsCloseCallbackMutationAndGapOverflow(t *testing.T) {
	app := newTestApp(t, 900, 560)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 900, 560)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))
	mkItems := func(prefix string) []fluent.TabItem {
		return []fluent.TabItem{
			{Label: prefix + " A", Closable: true, Content: func(panel *wenyi.Element) { kit.Text(panel, "A") }},
			{Label: prefix + " B", Closable: true, Content: func(panel *wenyi.Element) { kit.Text(panel, "B") }},
			{Label: prefix + " C", Closable: true, Content: func(panel *wenyi.Element) { kit.Text(panel, "C") }},
		}
	}
	var ctrl *fluent.TabsController
	kit.Tabs(col, mkItems("M"), fluent.SelectTab(0), fluent.TabsCloseRemovesTab(true),
		fluent.OnTabClose(func(i int) { _ = ctrl.RemoveTab(0) }),
		fluent.TabsControl(func(c *fluent.TabsController) { ctrl = c }), fluent.DebugName("tabs.mut"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("Tabs controller missing")
	}
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "tabs.mut.tab[1].close")))
	commit(t, win)
	if ctrl.Count() != 1 {
		t.Errorf("OnClose removing earlier tab + auto remove closing left count=%d, want 1 (original C)", ctrl.Count())
	}

	var ctrl2 *fluent.TabsController
	kit.Tabs(col, mkItems("D"), fluent.SelectTab(0), fluent.TabsCloseRemovesTab(true),
		fluent.OnTabClose(func(i int) { _ = ctrl2.RemoveTab(i) }),
		fluent.TabsControl(func(c *fluent.TabsController) { ctrl2 = c }), fluent.DebugName("tabs.mut2"))
	commit(t, win)
	if ctrl2 == nil {
		t.Fatal("Tabs controller missing")
	}
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "tabs.mut2.tab[1].close")))
	commit(t, win)
	if ctrl2.Count() != 2 {
		t.Errorf("OnClose removing closing tab double-removed: count=%d, want 2", ctrl2.Count())
	}

	baseDesign := fluent.WinUIDesign(fluent.LightPalette())
	gapDesign := baseDesign
	gapDesign.Metrics.Tabs.StripGap = 24
	gapKit := kit.WithDesign(gapDesign)
	items := []fluent.TabItem{{Label: "Alpha"}, {Label: "Beta"}, {Label: "Gamma"}, {Label: "Delta"}, {Label: "Epsilon"}}
	var baseCtrl, gapCtrl *fluent.TabsController
	kit.Tabs(col, items, fluent.Width(360), fluent.SelectTab(0),
		fluent.TabsControl(func(c *fluent.TabsController) { baseCtrl = c }), fluent.DebugName("tabs.gap.base"))
	gapKit.Tabs(col, items, fluent.Width(360), fluent.SelectTab(0),
		fluent.TabsControl(func(c *fluent.TabsController) { gapCtrl = c }), fluent.DebugName("tabs.gap.custom"))
	commit(t, win)
	if baseCtrl == nil || gapCtrl == nil {
		t.Fatal("Tabs controllers missing")
	}
	if gapCtrl.OverflowCount() <= baseCtrl.OverflowCount() {
		t.Errorf("StripGap=24 overflow=%d, want > default overflow=%d", gapCtrl.OverflowCount(), baseCtrl.OverflowCount())
	}
	// Removing tabs while the overflow menu is open keeps menu entries current.
	overflow := elementByDebugName(t, win, "tabs.gap.custom.overflow")
	if err := overflow.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if !debugVisibleByName(t, win, "tabs.gap.custom.overflow-menu.popup") {
		t.Fatal("overflow menu did not open")
	}
	hiddenBefore := gapCtrl.OverflowCount()
	if hiddenBefore < 1 {
		t.Fatalf("overflow count = %d", hiddenBefore)
	}
	if !gapCtrl.RemoveTab(0) {
		t.Fatal("RemoveTab(0) failed")
	}
	commit(t, win)
	if gapCtrl.Count() != 4 {
		t.Errorf("tab count after removal = %d, want 4", gapCtrl.Count())
	}
	if debugVisibleByName(t, win, "tabs.gap.custom.overflow-menu.popup") {
		menuItems := 0
		for i := 0; i < 6; i++ {
			if hasDebugName(t, win, "tabs.gap.custom.overflow-menu.item["+itoaTest(i)+"]") {
				menuItems++
			}
		}
		if menuItems != gapCtrl.OverflowCount() {
			t.Errorf("open overflow menu stale after removal: items=%d overflow=%d", menuItems, gapCtrl.OverflowCount())
		}
	}
}

func TestNestedAutoWidthResponsiveFirstCommit(t *testing.T) {
	app := newTestApp(t, 900, 700)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 900, 700)
	root := resetRoot(t, win, kit.Palette().Background2)
	narrow := kit.Column(root, fluent.Width(230), fluent.Padding(8), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	wide := kit.Column(root, fluent.Width(820), fluent.Padding(8), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))

	var tabsCtrl *fluent.TabsController
	kit.Tabs(narrow, []fluent.TabItem{
		{Label: "One"}, {Label: "Two"}, {Label: "Three"}, {Label: "Four"}, {Label: "Five"}, {Label: "Six"},
	}, fluent.TabsControl(func(c *fluent.TabsController) { tabsCtrl = c }), fluent.DebugName("auto.tabs.narrow"))

	var ibCtrl *fluent.InfoBarController
	kit.InfoBar(narrow, "Update ready", "Restart when convenient.", fluent.InfoBarSuccess,
		fluent.InfoBarHorizontal(true),
		fluent.InfoBarControl(func(c *fluent.InfoBarController) { ibCtrl = c }), fluent.DebugName("auto.ib.narrow"))

	var cbNarrow, cbWide *fluent.CommandBarController
	cbItems := []fluent.CommandBarItem{
		{Label: "Save", Icon: fluent.IconSave, OnClick: func() {}},
		{Label: "Undo", Icon: fluent.IconUndo, OnClick: func() {}},
		{Label: "Redo", Icon: fluent.IconRedo, OnClick: func() {}},
		{Label: "Export", Icon: fluent.IconUpload, OnClick: func() {}},
	}
	kit.CommandBar(narrow, fluent.CommandBarItems(cbItems...),
		fluent.CommandBarControl(func(c *fluent.CommandBarController) { cbNarrow = c }), fluent.DebugName("auto.cb.narrow"))
	kit.CommandBar(wide, fluent.CommandBarItems(cbItems...),
		fluent.CommandBarControl(func(c *fluent.CommandBarController) { cbWide = c }), fluent.DebugName("auto.cb.wide"))

	var bcNarrow, bcWide *fluent.BreadcrumbController
	bcItems := []fluent.BreadcrumbItem{
		{ID: "home", Label: "Home"}, {ID: "docs", Label: "Documents"},
		{ID: "work", Label: "Projects"}, {ID: "report", Label: "Annual Report", Current: true},
	}
	kit.Breadcrumb(narrow, fluent.BreadcrumbItems(bcItems...),
		fluent.BreadcrumbControl(func(c *fluent.BreadcrumbController) { bcNarrow = c }), fluent.DebugName("auto.bc.narrow"))
	kit.Breadcrumb(wide, fluent.BreadcrumbItems(bcItems...),
		fluent.BreadcrumbControl(func(c *fluent.BreadcrumbController) { bcWide = c }), fluent.DebugName("auto.bc.wide"))

	commit(t, win)
	if tabsCtrl == nil || ibCtrl == nil || cbNarrow == nil || cbWide == nil || bcNarrow == nil || bcWide == nil {
		t.Fatal("controllers missing")
	}
	if tabsCtrl.OverflowCount() == 0 {
		t.Error("Tabs in narrow column did not overflow on first commit")
	}
	if ibCtrl.Mode() != fluent.InfoBarLayoutStacked {
		t.Errorf("InfoBar in narrow column first commit mode = %q, want stacked", ibCtrl.Mode())
	}
	if cbNarrow.OverflowCount() == 0 {
		t.Error("CommandBar in narrow column did not overflow automatically")
	}
	if cbWide.OverflowCount() != 0 {
		t.Errorf("CommandBar in wide column overflowed: %d", cbWide.OverflowCount())
	}
	if bcNarrow.OverflowCount() == 0 {
		t.Error("Breadcrumb in narrow column did not collapse automatically")
	}
	if bcWide.OverflowCount() != 0 {
		t.Errorf("Breadcrumb in wide column overflowed: %d", bcWide.OverflowCount())
	}
}
