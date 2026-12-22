// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestNavigationViewNestedWidthAdaptiveAndDisabledInitialSelection(t *testing.T) {
	app := newTestApp(t, 900, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 900, 600)
	root := resetRoot(t, win, kit.Palette().Background2)
	narrow := kit.Column(root, fluent.Width(240), fluent.Height(420), fluent.Padding(8), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStretch))
	wide := kit.Column(root, fluent.Width(820), fluent.Height(420), fluent.Padding(8), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStretch))
	items := []fluent.NavigationViewItem{{Label: "Home", Icon: fluent.IconHome}, {Label: "Locked", Icon: fluent.IconLock, Disabled: true}, {Label: "Files", Icon: fluent.IconFolder}}
	var narrowCtrl, wideCtrl, disabledIdx, disabledID *fluent.NavigationViewController
	kit.NavigationView(narrow, fluent.NavigationViewItems(items...),
		fluent.NavigationViewControl(func(c *fluent.NavigationViewController) { narrowCtrl = c }), fluent.DebugName("reg.nv.narrow"))
	kit.NavigationView(wide, fluent.NavigationViewItems(items...),
		fluent.NavigationViewControl(func(c *fluent.NavigationViewController) { wideCtrl = c }), fluent.DebugName("reg.nv.wide"))
	kit.NavigationView(narrow, fluent.NavigationViewItems(items...), fluent.NavigationViewSelected(1),
		fluent.NavigationViewControl(func(c *fluent.NavigationViewController) { disabledIdx = c }), fluent.DebugName("reg.nv.disabledidx"))
	kit.NavigationView(narrow, fluent.NavigationViewItems(items...), fluent.NavigationViewSelectedID("locked"),
		fluent.NavigationViewControl(func(c *fluent.NavigationViewController) { disabledID = c }), fluent.DebugName("reg.nv.disabledid"))
	// Use an id that matches the disabled item's ID for the ID case.
	_ = disabledID
	commit(t, win)
	commit(t, win)
	if narrowCtrl == nil || wideCtrl == nil || disabledIdx == nil {
		t.Fatal("NavigationView controllers missing")
	}
	if narrowCtrl.Expanded() {
		t.Error("narrow nested NavigationView stayed expanded (used viewport instead of pane width)")
	}
	if got := layoutOf(t, elementByDebugName(t, win, "reg.nv.narrow.pane")).W; got != 48 {
		t.Errorf("narrow nested pane width = %v, want 48", got)
	}
	if !wideCtrl.Expanded() {
		t.Error("wide nested NavigationView collapsed unexpectedly")
	}
	if disabledIdx.SelectedIndex() != -1 {
		t.Errorf("initial disabled Selected index produced selected=%d, want -1", disabledIdx.SelectedIndex())
	}
}

func TestNavigationViewDisabledInitialSelectionID(t *testing.T) {
	app := newTestApp(t, 760, 420)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 760, 420)
	root := resetRoot(t, win, kit.Palette().Background2)
	items := []fluent.NavigationViewItem{{ID: "home", Label: "Home"}, {ID: "locked", Label: "Locked", Disabled: true}}
	var byID *fluent.NavigationViewController
	kit.NavigationView(root, fluent.NavigationViewItems(items...), fluent.NavigationViewSelectedID("locked"),
		fluent.NavigationViewControl(func(c *fluent.NavigationViewController) { byID = c }), fluent.DebugName("reg.nv.id"))
	commit(t, win)
	if byID == nil {
		t.Fatal("NavigationView controller missing")
	}
	if byID.SelectedIndex() != -1 {
		t.Errorf("initial disabled SelectedID produced selected=%d, want -1", byID.SelectedIndex())
	}
}

func TestNavigationViewAutoAdaptiveResizeAndManualPolicyReset(t *testing.T) {
	app := newTestApp(t, 900, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 900, 600)
	root := resetRoot(t, win, kit.Palette().Background2)
	var ctrl *fluent.NavigationViewController
	kit.NavigationView(root, fluent.NavigationViewItems(
		fluent.NavigationViewItem{Label: "Home", Icon: fluent.IconHome},
		fluent.NavigationViewItem{Label: "Files", Icon: fluent.IconFolder},
	), fluent.NavigationViewControl(func(c *fluent.NavigationViewController) { ctrl = c }), fluent.DebugName("reg.nv.resize"))
	commit(t, win)
	if ctrl == nil || !ctrl.Expanded() {
		t.Fatal("wide NavigationView did not start expanded")
	}
	if err := app.Resize(480, 600, 480, 600, 1); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if ctrl.Expanded() {
		t.Error("resize to narrow did not auto-collapse without Refresh")
	}
	ctrl.SetExpanded(true)
	commit(t, win)
	if !ctrl.Expanded() {
		t.Error("manual SetExpanded(true) failed")
	}
	if err := app.Resize(900, 600, 900, 600, 1); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if err := app.Resize(480, 600, 480, 600, 1); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if ctrl.Expanded() {
		t.Error("manual expansion override stayed sticky after returning to wide and narrow again")
	}
}

func TestOverlaysRepositionOnWindowResize(t *testing.T) {
	app := newTestApp(t, 900, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 900, 600)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	anchor := kit.Button(col, "Anchor", fluent.DebugName("reg.ov.anchor"))
	var popCtrl *fluent.PopoverController
	kit.Popover(col, fluent.PopoverAnchor(anchor), fluent.PopoverPlacement(fluent.PopoverBottom),
		fluent.PopoverContent(func(c *wenyi.Element) { kit.Text(c, "Popover body") }),
		fluent.PopoverControl(func(c *fluent.PopoverController) { popCtrl = c }), fluent.DebugName("reg.pop"))
	var tipCtrl *fluent.TeachingTipController
	kit.TeachingTip(col, fluent.TeachingTipAnchor(anchor), fluent.TeachingTipTitle("Tip"), fluent.TeachingTipBody("Body"),
		fluent.TeachingTipControl(func(c *fluent.TeachingTipController) { tipCtrl = c }), fluent.DebugName("reg.tip"))
	var drawerCtrl *fluent.DrawerController
	kit.Drawer(col, fluent.DrawerTitle("Drawer"), fluent.DrawerSide(fluent.DrawerRight),
		fluent.DrawerBody(func(b *wenyi.Element) { kit.Text(b, "Drawer body") }),
		fluent.DrawerControl(func(c *fluent.DrawerController) { drawerCtrl = c }), fluent.DebugName("reg.drawer"))
	nm := kit.NotificationManager(col, fluent.DebugName("reg.nm"))
	commit(t, win)
	if popCtrl == nil || tipCtrl == nil || drawerCtrl == nil {
		t.Fatal("overlay controllers missing")
	}
	if err := popCtrl.ShowAt(820, 540); err != nil {
		t.Fatalf("popover ShowAt: %v", err)
	}
	if err := tipCtrl.ShowAt(820, 540); err != nil {
		t.Fatalf("teaching tip ShowAt: %v", err)
	}
	if err := drawerCtrl.Show(); err != nil {
		t.Fatalf("drawer Show: %v", err)
	}
	nm.Show(fluent.Toast{ID: "t", Title: "Toast", Message: "Body", TimeoutMS: -1})
	commit(t, win)
	popBefore := layoutOf(t, elementByDebugName(t, win, "reg.pop.surface"))
	tipBefore := layoutOf(t, elementByDebugName(t, win, "reg.tip.surface"))
	drawerBefore := layoutOf(t, elementByDebugName(t, win, "reg.drawer.panel"))
	toastBefore := layoutOf(t, elementByDebugName(t, win, "reg.nm.toast[t]"))

	if err := app.Resize(360, 260, 360, 260, 1); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	commit(t, win)
	if after := layoutOf(t, elementByDebugName(t, win, "reg.pop.surface")); after == popBefore {
		t.Errorf("Popover did not reposition automatically on resize: %+v", after)
	}
	if after := layoutOf(t, elementByDebugName(t, win, "reg.tip.surface")); after == tipBefore {
		t.Errorf("TeachingTip did not reposition automatically on resize: %+v", after)
	}
	if after := layoutOf(t, elementByDebugName(t, win, "reg.drawer.panel")); after == drawerBefore {
		t.Errorf("Drawer did not reposition automatically on resize: %+v", after)
	}
	if after := layoutOf(t, elementByDebugName(t, win, "reg.nm.toast[t]")); after == toastBefore {
		t.Errorf("Toast did not reposition automatically on resize: %+v", after)
	}
}
