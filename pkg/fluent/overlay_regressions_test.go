// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"strings"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestOverlaysAcrossIndependentWindowsDismissIndependently(t *testing.T) {
	type env struct {
		app  *wenyi.App
		win  *wenyi.Window
		ctrl *fluent.PopoverController
	}
	makeEnv := func() env {
		app := newTestApp(t, 520, 360)
		kit := fluent.New()
		if err := app.Use(kit); err != nil {
			t.Fatal(err)
		}
		win := newTestWindow(t, app, 520, 360)
		root := resetRoot(t, win, kit.Palette().Background2)
		col := kit.Column(root, fluent.Padding(16), fluent.AlignItems(wenyi.AlignStart))
		anchor := kit.Button(col, "Anchor", fluent.DebugName("reg.ov.anchor"))
		var ctrl *fluent.PopoverController
		kit.Popover(col, fluent.PopoverAnchor(anchor), fluent.PopoverContent(func(content *wenyi.Element) {
			kit.Button(content, "Inside", fluent.DebugName("reg.ov.inside"))
		}), fluent.PopoverControl(func(c *fluent.PopoverController) { ctrl = c }), fluent.DebugName("reg.ov.pop"))
		commit(t, win)
		if err := ctrl.Show(); err != nil {
			t.Fatal(err)
		}
		commit(t, win)
		return env{app: app, win: win, ctrl: ctrl}
	}
	a := makeEnv()
	b := makeEnv()
	if !a.ctrl.Open() || !b.ctrl.Open() {
		t.Fatal("popovers did not open")
	}
	pointerClick(t, a.win, wenyi.Rect{X: 4, Y: 4, W: 8, H: 8})
	commit(t, a.win)
	if a.ctrl.Open() {
		t.Error("window A outside click did not dismiss its popover")
	}
	if !b.ctrl.Open() {
		t.Error("window B popover was dismissed by window A click")
	}
	pointerClick(t, b.win, wenyi.Rect{X: 4, Y: 4, W: 8, H: 8})
	commit(t, b.win)
	if b.ctrl.Open() {
		t.Error("window B outside click did not dismiss its popover")
	}
}

func TestNestedFocusTrapsRestoreOriginalFocusabilityAnyCloseOrder(t *testing.T) {
	app := newTestApp(t, 820, 560)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 820, 560)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	outside := kit.Button(col, "Outside", fluent.DebugName("reg.trap.outside"))
	parentAnchor := kit.Button(col, "Parent", fluent.DebugName("reg.trap.parentAnchor"))
	var childTrigger *wenyi.Element
	var parentCtrl, childCtrl *fluent.PopoverController
	parent := kit.Popover(col, fluent.PopoverAnchor(parentAnchor), fluent.PopoverContent(func(content *wenyi.Element) {
		childTrigger = kit.Button(content, "Open child", fluent.DebugName("reg.trap.childTrigger"))
	}), fluent.PopoverTrapFocus(true),
		fluent.PopoverControl(func(c *fluent.PopoverController) { parentCtrl = c }), fluent.DebugName("reg.trap.parent"))
	child := kit.Popover(col, fluent.PopoverContent(func(content *wenyi.Element) {
		kit.Button(content, "Child", fluent.DebugName("reg.trap.childBtn"))
	}), fluent.PopoverPlacement(fluent.PopoverRight), fluent.PopoverTrapFocus(true),
		fluent.PopoverControl(func(c *fluent.PopoverController) { childCtrl = c }), fluent.DebugName("reg.trap.child"))
	commit(t, win)
	if parentCtrl == nil || childCtrl == nil || childTrigger == nil {
		t.Fatal("trap setup missing")
	}
	_ = parent
	_ = child
	// Parent then child close order.
	if err := parentCtrl.Show(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if err := childCtrl.ShowFor(childTrigger); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if outside.Focusable() {
		t.Error("nested traps did not disable outside control")
	}
	if err := parentCtrl.Close(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if err := childCtrl.Close(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if !outside.Focusable() || !parentAnchor.Focusable() {
		t.Errorf("parent-then-child close lost focusability: outside=%v anchor=%v", outside.Focusable(), parentAnchor.Focusable())
	}
	// Child then parent close order.
	if err := parentCtrl.Show(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if err := childCtrl.ShowFor(childTrigger); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if err := childCtrl.Close(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if err := parentCtrl.Close(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if !outside.Focusable() || !parentAnchor.Focusable() {
		t.Errorf("child-then-parent close lost focusability: outside=%v anchor=%v", outside.Focusable(), parentAnchor.Focusable())
	}
}

func TestOverlayTrapAndVirtualizedFocusWatchersReactToDescendants(t *testing.T) {
	app := newTestApp(t, 820, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 820, 520)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	outside := kit.Button(col, "Outside", fluent.DebugName("reg.desc.outside"))
	anchor := kit.Button(col, "Anchor", fluent.DebugName("reg.desc.anchor"))
	var insideBtn *wenyi.Element
	var popCtrl *fluent.PopoverController
	kit.Popover(col, fluent.PopoverAnchor(anchor), fluent.PopoverContent(func(content *wenyi.Element) {
		insideBtn = kit.Button(content, "Inside", fluent.DebugName("reg.desc.inside"))
	}), fluent.PopoverTrapFocus(true),
		fluent.PopoverControl(func(c *fluent.PopoverController) { popCtrl = c }), fluent.DebugName("reg.desc.pop"))
	commit(t, win)
	if popCtrl == nil || insideBtn == nil {
		t.Fatal("popover setup missing")
	}
	if err := popCtrl.Show(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if err := outside.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if outside.Focused() {
		t.Error("focus trap did not redirect attempted outside focus")
	}
	if !insideBtn.Focused() {
		t.Errorf("focus trap did not keep focus inside surface (inside focused=%v)", insideBtn.Focused())
	}
	if err := popCtrl.Close(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)

	// DataGrid pending restore cancels when outside takes focus and then blurs.
	rows := make([][]string, 2000)
	for i := range rows {
		rows[i] = []string{fmt.Sprintf("R%d", i), "1"}
	}
	var dg *fluent.DataGridController
	kit.DataGrid(col, fluent.DataGridColumns(
		fluent.DataGridColumn{Header: "A", Width: 120}, fluent.DataGridColumn{Header: "B", Width: 120}),
		fluent.DataGridRows(rows...), fluent.Width(280), fluent.Height(120),
		fluent.DataGridControl(func(c *fluent.DataGridController) { dg = c }), fluent.DebugName("reg.desc.dg"))
	nodes := make([]fluent.TreeNode, 4000)
	for i := range nodes {
		nodes[i] = fluent.TreeNode{ID: fmt.Sprintf("n%d", i), Label: fmt.Sprintf("Row %04d", i)}
	}
	var tv *fluent.TreeViewController
	kit.TreeView(col, fluent.TreeViewNodes(nodes...), fluent.Height(120),
		fluent.TreeViewControl(func(c *fluent.TreeViewController) { tv = c }), fluent.DebugName("reg.desc.tv"))
	commit(t, win)
	if dg == nil || tv == nil {
		t.Fatal("controllers missing")
	}
	if !dg.FocusCell(1500, 1) {
		t.Fatal("DataGrid FocusCell failed")
	}
	commit(t, win)
	if !dg.ScrollToCell(100, 0) {
		t.Fatal("DataGrid scroll away failed")
	}
	commit(t, win)
	if err := outside.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	_ = outside.Blur()
	commit(t, win)
	if !dg.ScrollToCell(1500, 1) {
		t.Fatal("DataGrid scroll back failed")
	}
	commit(t, win)
	if outside.Focused() {
		t.Error("DataGrid scroll-back restored focus after outside focus+blur")
	}
	if snap, err := win.TreeSnapshot(); err == nil && snap != nil && snap.Root != nil {
		var gridFocused func(*wenyi.TreeNode) bool
		gridFocused = func(n *wenyi.TreeNode) bool {
			if n == nil {
				return false
			}
			if strings.Contains(n.DebugName, "reg.desc.dg") {
				if el, err := win.Wrap(n.ID); err == nil && el != nil && el.Focused() {
					return true
				}
			}
			for _, child := range n.Children {
				if gridFocused(child) {
					return true
				}
			}
			return false
		}
		if gridFocused(snap.Root) {
			t.Error("DataGrid scroll-back focused a cell after outside focus+blur")
		}
	}
	if !tv.Focus("n1500") {
		t.Fatal("TreeView Focus failed")
	}
	commit(t, win)
	if !tv.ScrollTo("n3200") {
		t.Fatal("TreeView scroll away failed")
	}
	commit(t, win)
	if err := outside.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	_ = outside.Blur()
	commit(t, win)
	if !tv.ScrollTo("n1500") {
		t.Fatal("TreeView scroll back failed")
	}
	commit(t, win)
	if outside.Focused() {
		t.Error("TreeView scroll-back restored focus after outside focus+blur")
	}
}

func TestInlineDrawerDoesNotBlockPopoverOutsideDismissal(t *testing.T) {
	app := newTestApp(t, 820, 560)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 820, 560)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	anchor := kit.Button(col, "Anchor", fluent.DebugName("reg.inline.anchor"))
	var popCtrl *fluent.PopoverController
	kit.Popover(col, fluent.PopoverAnchor(anchor), fluent.PopoverContent(func(content *wenyi.Element) {
		kit.Button(content, "Inside", fluent.DebugName("reg.inline.inside"))
	}), fluent.PopoverControl(func(c *fluent.PopoverController) { popCtrl = c }), fluent.DebugName("reg.inline.pop"))
	var drawerCtrl *fluent.DrawerController
	kit.Drawer(col, fluent.DrawerInline, fluent.DrawerTitle("Inline"),
		fluent.DrawerBody(func(body *wenyi.Element) { kit.Text(body, "Inline body") }),
		fluent.DrawerControl(func(c *fluent.DrawerController) { drawerCtrl = c }), fluent.DebugName("reg.inline.drawer"))
	commit(t, win)
	if popCtrl == nil || drawerCtrl == nil {
		t.Fatal("controllers missing")
	}
	if err := popCtrl.Show(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if err := drawerCtrl.Show(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if !popCtrl.Open() {
		t.Fatal("popover did not stay open")
	}
	pointerClick(t, win, wenyi.Rect{X: 4, Y: 4, W: 8, H: 8})
	commit(t, win)
	if popCtrl.Open() {
		t.Error("inline drawer blocked earlier popover outside-click dismissal")
	}
}

func TestOverlayOutsideDismissDoesNotFocusPlainText(t *testing.T) {
	run := func(t *testing.T, kind string) {
		app := newTestApp(t, 820, 560)
		kit := fluent.New()
		if err := app.Use(kit); err != nil {
			t.Fatal(err)
		}
		win := newTestWindow(t, app, 820, 560)
		root := resetRoot(t, win, kit.Palette().Background2)
		col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
		label := kit.Text(col, "Plain label", fluent.DebugName("reg.ofocus.label"))
		buttonRow := wenyi.NewRow(col, wenyi.NewStyle().Display(wenyi.DisplayRow).WidthPercent(100).JustifyContent(wenyi.JustifyCenter))
		outside := kit.Button(buttonRow, "Outside button", fluent.DebugName("reg.ofocus.button"))
		anchor := kit.Button(col, "Anchor", fluent.DebugName("reg.ofocus.anchor"))
		var show func() error
		var closeFn func() error
		var isOpen func() bool
		switch kind {
		case "popover":
			var ctrl *fluent.PopoverController
			kit.Popover(col, fluent.PopoverAnchor(anchor), fluent.PopoverContent(func(content *wenyi.Element) {
				kit.Button(content, "Inside", fluent.DebugName("reg.ofocus.inside"))
			}), fluent.PopoverControl(func(c *fluent.PopoverController) { ctrl = c }), fluent.DebugName("reg.ofocus.pop"))
			show = ctrl.Show
			closeFn = ctrl.Close
			isOpen = ctrl.Open
		case "drawer":
			var ctrl *fluent.DrawerController
			kit.Drawer(col, fluent.DrawerTitle("Overlay"),
				fluent.DrawerBody(func(body *wenyi.Element) { kit.Button(body, "Inside", fluent.DebugName("reg.ofocus.inside")) }),
				fluent.DrawerControl(func(c *fluent.DrawerController) { ctrl = c }), fluent.DebugName("reg.ofocus.drawer"))
			show = ctrl.Show
			closeFn = ctrl.Close
			isOpen = ctrl.Open
		case "teachingtip":
			var ctrl *fluent.TeachingTipController
			kit.TeachingTip(col, fluent.TeachingTipAnchor(anchor), fluent.TeachingTipTitle("Tip"),
				fluent.TeachingTipBody("Body"), fluent.TeachingTipPrimaryAction("OK", nil),
				fluent.TeachingTipControl(func(c *fluent.TeachingTipController) { ctrl = c }), fluent.DebugName("reg.ofocus.tip"))
			show = ctrl.Show
			closeFn = ctrl.Close
			isOpen = ctrl.Open
		}
		commit(t, win)
		if show == nil || closeFn == nil || isOpen == nil {
			t.Fatalf("%s controller missing", kind)
		}
		if err := show(); err != nil {
			t.Fatalf("%s Show: %v", kind, err)
		}
		commit(t, win)
		if !isOpen() {
			t.Fatalf("%s did not open", kind)
		}
		pointerClick(t, win, layoutOf(t, label))
		commit(t, win)
		if isOpen() {
			t.Fatalf("%s did not dismiss on outside click", kind)
		}
		if label.Focused() || label.FocusVisible() {
			t.Errorf("%s focused non-focusable Text label: focused=%v visible=%v", kind, label.Focused(), label.FocusVisible())
		}
		// Reopen and click a focusable outside control: it receives focus.
		if err := show(); err != nil {
			t.Fatalf("%s second Show: %v", kind, err)
		}
		commit(t, win)
		pointerClick(t, win, layoutOf(t, outside))
		commit(t, win)
		if isOpen() {
			t.Fatalf("%s did not dismiss on outside button click", kind)
		}
		if !outside.Focused() {
			t.Errorf("%s outside click did not focus focusable control", kind)
		}
		_ = closeFn
	}
	for _, kind := range []string{"popover", "drawer", "teachingtip"} {
		t.Run(kind, func(t *testing.T) { run(t, kind) })
	}
}

func TestPopoverModalDefaultTrapCanBeDisabledExplicitly(t *testing.T) {
	app := newTestApp(t, 760, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 760, 520)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	outside := kit.Button(col, "Outside", fluent.DebugName("reg.modal.outside"))
	anchor := kit.Button(col, "Anchor", fluent.DebugName("reg.modal.anchor"))
	var modalCtrl, noTrapCtrl, trapCtrl *fluent.PopoverController
	kit.Popover(col, fluent.PopoverAnchor(anchor), fluent.PopoverContent(func(content *wenyi.Element) {
		kit.Button(content, "Inside", fluent.DebugName("reg.modal.inside"))
	}), fluent.PopoverModal(true),
		fluent.PopoverControl(func(c *fluent.PopoverController) { modalCtrl = c }), fluent.DebugName("reg.modal.def"))
	kit.Popover(col, fluent.PopoverAnchor(anchor), fluent.PopoverContent(func(content *wenyi.Element) {
		kit.Button(content, "Inside", fluent.DebugName("reg.modal.inside2"))
	}), fluent.PopoverModal(true), fluent.PopoverTrapFocus(false),
		fluent.PopoverControl(func(c *fluent.PopoverController) { noTrapCtrl = c }), fluent.DebugName("reg.modal.notrap"))
	kit.Popover(col, fluent.PopoverAnchor(anchor), fluent.PopoverContent(func(content *wenyi.Element) {
		kit.Button(content, "Inside", fluent.DebugName("reg.modal.inside3"))
	}), fluent.PopoverModal(false), fluent.PopoverTrapFocus(true),
		fluent.PopoverControl(func(c *fluent.PopoverController) { trapCtrl = c }), fluent.DebugName("reg.modal.trap"))
	commit(t, win)
	if modalCtrl == nil || noTrapCtrl == nil || trapCtrl == nil {
		t.Fatal("popover controllers missing")
	}
	if err := modalCtrl.Show(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if outside.Focusable() {
		t.Error("PopoverModal(true) alone did not trap focus")
	}
	_ = modalCtrl.Close()
	commit(t, win)
	if !outside.Focusable() {
		t.Error("modal close did not restore outside focusability")
	}
	if err := noTrapCtrl.Show(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if !outside.Focusable() {
		t.Error("PopoverModal(true), PopoverTrapFocus(false) still trapped focus")
	}
	_ = noTrapCtrl.Close()
	commit(t, win)
	if err := trapCtrl.Show(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if outside.Focusable() {
		t.Error("PopoverModal(false), PopoverTrapFocus(true) did not trap focus")
	}
	_ = trapCtrl.Close()
	commit(t, win)
	if !outside.Focusable() {
		t.Error("explicit trap popover close did not restore outside focusability")
	}
}
