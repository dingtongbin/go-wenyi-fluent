// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestNestedOverlaysKeepParentOpenOnChildPointer(t *testing.T) {
	app := newTestApp(t, 820, 560)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 820, 560)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	trigger := kit.Button(col, "Parent trigger", fluent.DebugName("reg.nest.trigger"))
	var childTrigger *wenyi.Element
	var parentCtrl, childCtrl *fluent.PopoverController
	kit.Popover(col, fluent.PopoverAnchor(trigger), fluent.PopoverContent(func(content *wenyi.Element) {
		childTrigger = kit.Button(content, "Open child", fluent.DebugName("reg.nest.childbtn"))
	}), fluent.PopoverControl(func(c *fluent.PopoverController) { parentCtrl = c }), fluent.DebugName("reg.nest.parent"))
	kit.Popover(col, fluent.PopoverAnchor(childTrigger), fluent.PopoverContent(func(content *wenyi.Element) {
		kit.Button(content, "Child action", fluent.DebugName("reg.nest.childaction"))
	}), fluent.PopoverControl(func(c *fluent.PopoverController) { childCtrl = c }), fluent.DebugName("reg.nest.child"))
	commit(t, win)
	if parentCtrl == nil || childCtrl == nil || childTrigger == nil {
		t.Fatal("nested popover setup missing")
	}
	if err := parentCtrl.Show(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if err := childCtrl.ShowFor(childTrigger); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if !parentCtrl.Open() || !childCtrl.Open() {
		t.Fatal("nested popovers did not both open")
	}
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "reg.nest.childaction")))
	commit(t, win)
	if !parentCtrl.Open() || !childCtrl.Open() {
		t.Errorf("click inside child overlay dismissed parent/child: parent=%v child=%v", parentCtrl.Open(), childCtrl.Open())
	}
	// Outside click dismisses the top-most child first, then the parent.
	pointerClick(t, win, wenyi.Rect{X: 4, Y: 4, W: 8, H: 8})
	commit(t, win)
	if childCtrl.Open() || !parentCtrl.Open() {
		t.Errorf("outside click child=%v parent=%v, want false/true", childCtrl.Open(), parentCtrl.Open())
	}
	pointerClick(t, win, wenyi.Rect{X: 4, Y: 4, W: 8, H: 8})
	commit(t, win)
	if parentCtrl.Open() {
		t.Error("second outside click did not dismiss parent")
	}

	// Drawer containing a Menu: clicking a menu row must not dismiss the drawer.
	var drawerCtrl *fluent.DrawerController
	var menuBtn *wenyi.Element
	kit.Drawer(col, fluent.DrawerTitle("Nested menu drawer"), fluent.DrawerBody(func(body *wenyi.Element) {
		menuBtn = kit.Button(body, "Open menu", fluent.DebugName("reg.nest.menubtn"))
	}), fluent.DrawerControl(func(c *fluent.DrawerController) { drawerCtrl = c }), fluent.DebugName("reg.nest.drawer"))
	menu := kit.Menu(col, fluent.MenuItems(fluent.MenuItem{Label: "First"}, fluent.MenuItem{Label: "Second"}),
		fluent.DebugName("reg.nest.menu"))
	commit(t, win)
	if drawerCtrl == nil || menuBtn == nil {
		t.Fatal("nested drawer/menu setup missing")
	}
	if err := drawerCtrl.Show(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if err := menu.OpenBelow(menuBtn); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "reg.nest.menu.item[0]")))
	commit(t, win)
	if menu.Open() {
		t.Error("menu item click did not activate/close menu")
	}
	if !drawerCtrl.Open() {
		t.Error("clicking nested menu dismissed parent drawer")
	}
	_ = drawerCtrl.Close()
}

func TestExportedPropsFalseDisablesDefaults(t *testing.T) {
	app := newTestApp(t, 820, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 820, 600)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	outside := kit.Button(col, "Outside", fluent.DebugName("reg.props.outside"))
	commit(t, win)

	// DrawerProps explicit false disables scrim, close button, focus trap and Escape.
	var drawerCtrl *fluent.DrawerController
	if _, err := app.CreateComponent("fluent.drawer", col, fluent.DrawerProps{
		Title: "No chrome", Scrim: false, TrapFocus: false, CloseButton: false, CloseOnEscape: false,
		CloseOnBackdrop: false, RestoreFocus: false, AutoFocus: false,
		Body:    func(body *wenyi.Element) { kit.Text(body, "Drawer body") },
		OnReady: func(c *fluent.DrawerController) { drawerCtrl = c }, DebugName: "reg.props.drawer",
	}); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if drawerCtrl == nil {
		t.Fatal("drawer controller missing")
	}
	if err := drawerCtrl.Show(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if debugVisibleByName(t, win, "reg.props.drawer.scrim") {
		t.Error("DrawerProps{Scrim:false} still showed scrim")
	}
	if hasDebugName(t, win, "reg.props.drawer.close") {
		t.Error("DrawerProps{CloseButton:false} still built close button")
	}
	if !outside.Focusable() {
		t.Error("DrawerProps{TrapFocus:false} disabled outside focus")
	}
	injectKey(t, win, 27, 0)
	commit(t, win)
	if !drawerCtrl.Open() {
		t.Error("DrawerProps{CloseOnEscape:false} closed on Escape")
	}
	_ = drawerCtrl.Close()

	// PopoverProps explicit false disables light dismiss/outside click/trap.
	var popCtrl *fluent.PopoverController
	if _, err := app.CreateComponent("fluent.popover", col, fluent.PopoverProps{
		Anchor: outside, LightDismiss: false, OutsideClick: false, TrapFocus: false,
		Content: func(content *wenyi.Element) { kit.Text(content, "Sticky popover") },
		OnReady: func(c *fluent.PopoverController) { popCtrl = c }, DebugName: "reg.props.popover",
	}); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if popCtrl == nil {
		t.Fatal("popover controller missing")
	}
	if err := popCtrl.Show(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	pointerClick(t, win, wenyi.Rect{X: 4, Y: 4, W: 8, H: 8})
	commit(t, win)
	if !popCtrl.Open() {
		t.Error("PopoverProps{LightDismiss/OutsideClick:false} dismissed on outside click")
	}
	if !outside.Focusable() {
		t.Error("PopoverProps{TrapFocus:false} disabled outside focus")
	}
	_ = popCtrl.Close()

	// TabsProps zero Overflow disables overflow collapse.
	var tabsCtrl *fluent.TabsController
	if _, err := app.CreateComponent("fluent.tabs", col, fluent.TabsProps{
		Tabs:  []fluent.TabItem{{Label: "One"}, {Label: "Two"}, {Label: "Three"}, {Label: "Four"}},
		Width: 160, OnReady: func(c *fluent.TabsController) { tabsCtrl = c }, DebugName: "reg.props.tabs",
	}); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if tabsCtrl == nil || tabsCtrl.OverflowCount() != 0 {
		t.Errorf("TabsProps zero Overflow collapsed tabs: %+v", tabsCtrl)
	}

	// NavigationViewProps explicit false disables Adaptive/Expanded.
	narrow := kit.Column(col, fluent.Width(200), fluent.Height(320), fluent.AlignItems(wenyi.AlignStretch))
	var nvExpanded, nvCollapsed *fluent.NavigationViewController
	items := []fluent.NavigationViewItem{{Label: "Home"}, {Label: "Files"}}
	if _, err := app.CreateComponent("fluent.navigationview", narrow, fluent.NavigationViewProps{
		Items: items, Expanded: true, Adaptive: false,
		OnReady: func(c *fluent.NavigationViewController) { nvExpanded = c }, DebugName: "reg.props.nv1",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.CreateComponent("fluent.navigationview", narrow, fluent.NavigationViewProps{
		Items: items, Expanded: false, Adaptive: true,
		OnReady: func(c *fluent.NavigationViewController) { nvCollapsed = c }, DebugName: "reg.props.nv2",
	}); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if nvExpanded == nil || !nvExpanded.Expanded() {
		t.Error("NavigationViewProps{Adaptive:false} collapsed in narrow width")
	}
	if nvCollapsed == nil || nvCollapsed.Expanded() {
		t.Error("NavigationViewProps{Expanded:false} started expanded")
	}

	// NotificationManagerProps explicit false disables progress and hover pause.
	var nmCtrl *fluent.NotificationManagerController
	if _, err := app.CreateComponent("fluent.notificationmanager", col, fluent.NotificationManagerProps{
		TimeoutMS: 1000, ShowProgress: false, PauseOnHover: false,
		OnReady: func(c *fluent.NotificationManagerController) { nmCtrl = c }, DebugName: "reg.props.nm",
	}); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if nmCtrl == nil {
		t.Fatal("notification controller missing")
	}
	nmCtrl.Show(fluent.Toast{ID: "t", Title: "T", Message: "M"})
	commit(t, win)
	if hasDebugName(t, win, "reg.props.nm.toast[t].progress") {
		t.Error("NotificationManagerProps{ShowProgress:false} still built progress bar")
	}
	cardRect := layoutOf(t, elementByDebugName(t, win, "reg.props.nm.toast[t]"))
	if err := win.InjectPointer(wenyi.PointerMove, cardRect.X+cardRect.W/2, cardRect.Y+cardRect.H/2, 0); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if anim := nmCtrl.Animation("t"); anim != nil {
		if info, err := anim.Info(); err == nil && info.State == wenyi.AnimationStatePaused {
			t.Error("NotificationManagerProps{PauseOnHover:false} paused animation on hover")
		}
	}
	if err := app.Frame(1.2); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if nmCtrl.ActiveCount() != 0 {
		t.Error("toast did not time out while hovered with PauseOnHover:false")
	}

	// TeachingTipProps zero defaults disable close/arrow/light dismiss/escape.
	var tipCtrl *fluent.TeachingTipController
	if _, err := app.CreateComponent("fluent.teachingtip", col, fluent.TeachingTipProps{
		Title: "Minimal", Body: "Body", Anchor: outside,
		OnReady: func(c *fluent.TeachingTipController) { tipCtrl = c }, DebugName: "reg.props.tip",
	}); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if tipCtrl == nil {
		t.Fatal("teaching tip controller missing")
	}
	if err := tipCtrl.Show(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if hasDebugName(t, win, "reg.props.tip.close") || debugVisibleByName(t, win, "reg.props.tip.arrow") {
		t.Error("zero TeachingTipProps still built close button/visible arrow")
	}
	pointerClick(t, win, wenyi.Rect{X: 4, Y: 4, W: 8, H: 8})
	commit(t, win)
	if !tipCtrl.Open() {
		t.Error("zero TeachingTipProps dismissed on outside click")
	}
}

func TestFocusTrapRestoresOriginalStatesAndRetrapsDynamic(t *testing.T) {
	app := newTestApp(t, 820, 560)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 820, 560)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	trigger := kit.Button(col, "Trigger", fluent.DebugName("reg.trap.trigger"))
	outA := kit.Button(col, "A", fluent.DebugName("reg.trap.a"))
	outB := kit.Button(col, "B", fluent.DebugName("reg.trap.b"))
	_ = outB.SetFocusable(false)
	outC := kit.Button(col, "C", fluent.DebugName("reg.trap.c"))
	var ctrl *fluent.PopoverController
	kit.Popover(col, fluent.PopoverAnchor(trigger), fluent.PopoverTrapFocus(true),
		fluent.PopoverContent(func(content *wenyi.Element) {
			kit.Button(content, "Inside", fluent.DebugName("reg.trap.inside"))
		}), fluent.PopoverControl(func(c *fluent.PopoverController) { ctrl = c }), fluent.DebugName("reg.trap.pop"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("popover controller missing")
	}
	if err := ctrl.Show(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if outA.Focusable() || outC.Focusable() || outB.Focusable() {
		t.Errorf("focus trap did not disable outside elements: a=%v b=%v c=%v", outA.Focusable(), outB.Focusable(), outC.Focusable())
	}
	// A previously unfocusable outside element made focusable during open must
	// be re-trapped and remain unfocusable after close.
	_ = outB.SetFocusable(true)
	inside := elementByDebugName(t, win, "reg.trap.inside")
	if err := inside.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	injectKey(t, win, wenyi.KeyTab, 0)
	commit(t, win)
	if outB.Focusable() {
		t.Error("element made focusable during open was not re-trapped")
	}
	// A newly added outside focusable is trapped and restored to its original
	// true focusability on close.
	outD := kit.Button(col, "D", fluent.DebugName("reg.trap.d"))
	commit(t, win)
	injectKey(t, win, wenyi.KeyTab, 0)
	commit(t, win)
	if outD.Focusable() {
		t.Error("newly added outside focusable was not trapped")
	}
	_ = outC.Destroy()
	_ = ctrl.Close()
	commit(t, win)
	if !outA.Focusable() {
		t.Error("originally focusable outside element was not restored")
	}
	if outB.Focusable() {
		t.Error("originally unfocusable outside element became focusable after close")
	}
	if !outD.Focusable() {
		t.Error("newly added outside element was not restored to focusable")
	}
}

func TestMenuPointerHoverDoesNotFocusOrShowRing(t *testing.T) {
	app := newTestApp(t, 640, 440)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 640, 440)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	trigger := kit.Button(col, "Menu trigger", fluent.DebugName("reg.menu.trigger"))
	menu := kit.Menu(col, fluent.MenuItems(
		fluent.MenuItem{Label: "Copy"}, fluent.MenuItem{Label: "Cut"}, fluent.MenuItem{Label: "Paste"},
	), fluent.DebugName("reg.menu.hover"))
	commit(t, win)
	if err := menu.OpenBelow(trigger); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	item0 := elementByDebugName(t, win, "reg.menu.hover.item[0]")
	item1 := elementByDebugName(t, win, "reg.menu.hover.item[1]")
	if !item0.Focused() {
		t.Fatal("programmatic menu open did not focus first item")
	}
	if err := win.InjectPointer(wenyi.PointerMove, layoutOf(t, item1).X+10, layoutOf(t, item1).Y+10, 0); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if item1.Focused() || item1.FocusVisible() {
		t.Errorf("pointer hover focused item: focused=%v focusVisible=%v", item1.Focused(), item1.FocusVisible())
	}
	if !item0.Focused() {
		t.Error("pointer hover moved keyboard focus away from active keyboard item")
	}
	injectKey(t, win, 40, 0) // Down from active item1 -> item2
	commit(t, win)
	if !item0.Focused() && !item1.Focused() && !elementByDebugName(t, win, "reg.menu.hover.item[2]").Focused() {
		t.Error("arrow navigation did not focus any menu item")
	}
	focused := elementByDebugName(t, win, "reg.menu.hover.item[2]")
	if !focused.Focused() || !focused.FocusVisible() {
		t.Errorf("arrow navigation did not focus ring item: focused=%v visible=%v", focused.Focused(), focused.FocusVisible())
	}
}

func TestPopoverArrowAllPlacementsAttached(t *testing.T) {
	app := newTestApp(t, 640, 480)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 640, 480)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignCenter))
	anchor := kit.Button(col, "Anchor", fluent.DebugName("reg.arrow.anchor"))
	var ctrl *fluent.PopoverController
	kit.Popover(col, fluent.PopoverAnchor(anchor), fluent.PopoverArrow(true), fluent.PopoverWidth(160),
		fluent.PopoverContent(func(content *wenyi.Element) { kit.Text(content, "Arrow body") }),
		fluent.PopoverControl(func(c *fluent.PopoverController) { ctrl = c }), fluent.DebugName("reg.arrow.pop"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("popover controller missing")
	}
	if err := ctrl.Show(); err != nil {
		t.Fatal(err)
	}
	for _, placement := range []fluent.PopoverPosition{fluent.PopoverBottom, fluent.PopoverTop, fluent.PopoverLeft, fluent.PopoverRight} {
		ctrl.SetPlacement(placement)
		commit(t, win)
		if !debugVisibleByName(t, win, "reg.arrow.pop.arrow") {
			t.Errorf("arrow not visible for placement %q", placement)
		}
		arrowRect := layoutOf(t, elementByDebugName(t, win, "reg.arrow.pop.arrow"))
		surfaceRect := layoutOf(t, elementByDebugName(t, win, "reg.arrow.pop.surface"))
		if arrowRect.W <= 0 || arrowRect.H <= 0 {
			t.Errorf("placement %q arrow rect = %+v", placement, arrowRect)
		}
		if placement == fluent.PopoverBottom || placement == fluent.PopoverTop {
			if !popoverNear(arrowRect.X+arrowRect.W/2, surfaceRect.X+surfaceRect.W/2) &&
				!(arrowRect.X >= surfaceRect.X && arrowRect.X+arrowRect.W <= surfaceRect.X+surfaceRect.W) {
				t.Errorf("placement %q arrow detached horizontally: arrow=%+v surface=%+v", placement, arrowRect, surfaceRect)
			}
		}
	}
}
