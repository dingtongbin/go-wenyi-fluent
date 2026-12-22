// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestInlineDrawerTrapExemptsNestedPopover(t *testing.T) {
	app := newTestApp(t, 820, 560)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 820, 560)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	outside := kit.Button(col, "Outside", fluent.DebugName("reg.idtrap.outside"))
	var trigger, popBtn *wenyi.Element
	var drawerCtrl *fluent.DrawerController
	var popCtrl *fluent.PopoverController
	kit.Drawer(col, fluent.DrawerInline, fluent.DrawerTrapFocus(true), fluent.DrawerTitle("Inline"),
		fluent.DrawerBody(func(body *wenyi.Element) {
			trigger = kit.Button(body, "Open popover", fluent.DebugName("reg.idtrap.trigger"))
		}), fluent.DrawerControl(func(c *fluent.DrawerController) { drawerCtrl = c }), fluent.DebugName("reg.idtrap.drawer"))
	kit.Popover(col, fluent.PopoverContent(func(content *wenyi.Element) {
		popBtn = kit.Button(content, "Popup action", fluent.DebugName("reg.idtrap.popbtn"))
	}), fluent.PopoverTrapFocus(true),
		fluent.PopoverControl(func(c *fluent.PopoverController) { popCtrl = c }), fluent.DebugName("reg.idtrap.pop"))
	commit(t, win)
	if drawerCtrl == nil || popCtrl == nil || trigger == nil || popBtn == nil {
		t.Fatal("inline drawer/popover setup missing")
	}
	if err := drawerCtrl.Show(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if outside.Focusable() {
		t.Error("inline drawer trap did not disable outside control")
	}
	if err := popCtrl.ShowFor(trigger); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	commit(t, win)
	if !popCtrl.Open() {
		t.Fatal("nested popover did not stay open")
	}
	if !popBtn.Focusable() {
		t.Error("inline drawer trap disabled nested popover control")
	}
	if !popBtn.Focused() {
		t.Errorf("nested popover control not focused (trigger focused=%v popBtn focused=%v)", trigger.Focused(), popBtn.Focused())
	}
	if err := popBtn.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if !popBtn.Focused() {
		t.Error("nested popover control could not take focus")
	}
	if err := popCtrl.Close(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if !drawerCtrl.Open() {
		t.Error("closing nested popover closed inline drawer")
	}
	if outside.Focusable() {
		t.Error("inline drawer trap did not remain active after nested popover close")
	}
	if err := drawerCtrl.Close(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if !outside.Focusable() {
		t.Error("closing inline drawer did not restore outside focusability")
	}
}

func TestFocusTrapsAdoptDynamicallyCreatedControls(t *testing.T) {
	runPopover := func(t *testing.T) {
		app := newTestApp(t, 820, 560)
		kit := fluent.New()
		if err := app.Use(kit); err != nil {
			t.Fatal(err)
		}
		win := newTestWindow(t, app, 820, 560)
		root := resetRoot(t, win, kit.Palette().Background2)
		col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
		outside := kit.Button(col, "Outside", fluent.DebugName("reg.dyn.outside"))
		anchor := kit.Button(col, "Anchor", fluent.DebugName("reg.dyn.anchor"))
		var inside *wenyi.Element
		var ctrl *fluent.PopoverController
		kit.Popover(col, fluent.PopoverAnchor(anchor), fluent.PopoverContent(func(content *wenyi.Element) {
			inside = kit.Button(content, "Inside", fluent.DebugName("reg.dyn.inside"))
		}), fluent.PopoverTrapFocus(true),
			fluent.PopoverControl(func(c *fluent.PopoverController) { ctrl = c }), fluent.DebugName("reg.dyn.pop"))
		commit(t, win)
		if ctrl == nil || inside == nil {
			t.Fatal("popover setup missing")
		}
		if err := ctrl.Show(); err != nil {
			t.Fatal(err)
		}
		commit(t, win)
		late := kit.Button(col, "Late", fluent.DebugName("reg.dyn.late"))
		commit(t, win)
		if late.Focusable() {
			t.Error("popover trap did not trap late-created outside button")
		}
		if err := late.Focus(); err != nil {
			t.Fatal(err)
		}
		commit(t, win)
		commit(t, win)
		if late.Focused() {
			t.Error("late-created outside button kept focus while popover trap open")
		}
		if !inside.Focused() {
			t.Errorf("focus not kept inside popover after late.Focus (inside focused=%v)", inside.Focused())
		}
		_ = ctrl.Close()
		commit(t, win)
		if !late.Focusable() || !outside.Focusable() {
			t.Errorf("popover close did not restore late/outside focusability: late=%v outside=%v", late.Focusable(), outside.Focusable())
		}
	}
	runDrawer := func(t *testing.T) {
		app := newTestApp(t, 820, 560)
		kit := fluent.New()
		if err := app.Use(kit); err != nil {
			t.Fatal(err)
		}
		win := newTestWindow(t, app, 820, 560)
		root := resetRoot(t, win, kit.Palette().Background2)
		col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
		outside := kit.Button(col, "Outside", fluent.DebugName("reg.dynd.outside"))
		var inside *wenyi.Element
		var ctrl *fluent.DrawerController
		kit.Drawer(col, fluent.DrawerTitle("Overlay"),
			fluent.DrawerBody(func(body *wenyi.Element) {
				inside = kit.Button(body, "Inside", fluent.DebugName("reg.dynd.inside"))
			}), fluent.DrawerTrapFocus(true),
			fluent.DrawerControl(func(c *fluent.DrawerController) { ctrl = c }), fluent.DebugName("reg.dynd.drawer"))
		commit(t, win)
		if ctrl == nil || inside == nil {
			t.Fatal("drawer setup missing")
		}
		if err := ctrl.Show(); err != nil {
			t.Fatal(err)
		}
		commit(t, win)
		late := kit.Button(col, "Late", fluent.DebugName("reg.dynd.late"))
		commit(t, win)
		if late.Focusable() {
			t.Error("drawer trap did not trap late-created outside button")
		}
		if err := late.Focus(); err != nil {
			t.Fatal(err)
		}
		commit(t, win)
		commit(t, win)
		if late.Focused() {
			t.Error("late-created outside button kept focus while drawer trap open")
		}
		if !inside.Focused() {
			t.Errorf("focus not kept inside drawer after late.Focus (inside focused=%v)", inside.Focused())
		}
		_ = ctrl.Close()
		commit(t, win)
		if !late.Focusable() || !outside.Focusable() {
			t.Errorf("drawer close did not restore late/outside focusability: late=%v outside=%v", late.Focusable(), outside.Focusable())
		}
	}
	runTeachingTip := func(t *testing.T) {
		app := newTestApp(t, 820, 560)
		kit := fluent.New()
		if err := app.Use(kit); err != nil {
			t.Fatal(err)
		}
		win := newTestWindow(t, app, 820, 560)
		root := resetRoot(t, win, kit.Palette().Background2)
		col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
		outside := kit.Button(col, "Outside", fluent.DebugName("reg.dynt.outside"))
		anchor := kit.Button(col, "Anchor", fluent.DebugName("reg.dynt.anchor"))
		var ctrl *fluent.TeachingTipController
		kit.TeachingTip(col, fluent.TeachingTipAnchor(anchor), fluent.TeachingTipTitle("Tip"),
			fluent.TeachingTipBody("Body"), fluent.TeachingTipPrimaryAction("OK", nil),
			fluent.TeachingTipTrapFocus(true),
			fluent.TeachingTipControl(func(c *fluent.TeachingTipController) { ctrl = c }), fluent.DebugName("reg.dynt.tip"))
		commit(t, win)
		if ctrl == nil {
			t.Fatal("teaching tip setup missing")
		}
		if err := ctrl.Show(); err != nil {
			t.Fatal(err)
		}
		commit(t, win)
		late := kit.Button(col, "Late", fluent.DebugName("reg.dynt.late"))
		commit(t, win)
		if late.Focusable() {
			t.Error("teaching tip trap did not trap late-created outside button")
		}
		if err := late.Focus(); err != nil {
			t.Fatal(err)
		}
		commit(t, win)
		commit(t, win)
		if late.Focused() {
			t.Error("late-created outside button kept focus while teaching tip trap open")
		}
		if !debugVisibleByName(t, win, "reg.dynt.tip") {
			t.Error("teaching tip closed unexpectedly")
		}
		_ = ctrl.Close()
		commit(t, win)
		if !late.Focusable() || !outside.Focusable() {
			t.Errorf("teaching tip close did not restore late/outside focusability: late=%v outside=%v", late.Focusable(), outside.Focusable())
		}
	}
	t.Run("popover", runPopover)
	t.Run("drawer", runDrawer)
	t.Run("teachingtip", runTeachingTip)
}
