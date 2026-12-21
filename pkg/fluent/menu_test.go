// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"math"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func menuNodeExists(t *testing.T, win *wenyi.Window, name string) bool {
	t.Helper()
	snap, err := win.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	return snap.FindByDebugName(name) != nil
}

func TestMenuItemsStatesActivationA11yAndDismissal(t *testing.T) {
	app := newTestApp(t, 760, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 600)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	trigger := kit.Button(col, "Open menu", fluent.DebugName("menu.trigger"))
	var activated [][]int
	var dismissed, openCount int
	menu := kit.Menu(col,
		fluent.MenuItems(
			fluent.MenuItem{Label: "New", Icon: fluent.IconAdd, Accelerator: "Ctrl+N"},
			fluent.MenuItem{Label: "Open", Icon: fluent.IconFolder, Disabled: true},
			fluent.MenuItem{Separator: true},
			fluent.MenuItem{Label: "Word Wrap", Checkable: true, Checked: true, Accelerator: "Alt+Z"},
			fluent.MenuItem{Label: "Compact", Radio: true, Checked: true},
			fluent.MenuItem{Label: "Comfortable", Radio: true},
			fluent.MenuItem{Label: "Recent", Submenu: []fluent.MenuItem{
				{Label: "a.txt"},
				{Label: "b.txt"},
			}},
		),
		fluent.MenuLabel("Edit menu"),
		fluent.MenuOnItemActivated(func(path []int) {
			activated = append(activated, append([]int(nil), path...))
		}),
		fluent.MenuOnDismissed(func() { dismissed++ }),
		fluent.MenuOnOpenChange(func(open bool) {
			if open {
				openCount++
			} else {
				openCount--
			}
		}),
		fluent.DebugName("m.edit"),
	)
	if got := menu.Element().DebugName(); got != "m.edit" {
		t.Fatalf("menu root DebugName = %q, want m.edit", got)
	}
	if menu.Open() || menu.ItemCount() != 7 {
		t.Fatalf("initial menu open=%v count=%d, want false/7", menu.Open(), menu.ItemCount())
	}
	if _, ok := menu.ItemAt([]int{99}); ok {
		t.Fatal("out-of-range ItemAt returned an item")
	}
	if _, ok := menu.ItemAt([]int{0, 0}); ok {
		t.Fatal("leaf ItemAt path returned an item")
	}
	itemsCopy := menu.Items()
	itemsCopy[0].Label = "Mutated"
	if item, ok := menu.ItemAt([]int{0}); !ok || item.Label != "New" {
		t.Fatalf("Items returned an aliased slice: %+v", item)
	}

	commit(t, win)
	if err := trigger.Focus(); err != nil {
		t.Fatalf("trigger.Focus: %v", err)
	}
	if err := menu.OpenBelow(trigger); err != nil {
		t.Fatalf("OpenBelow: %v", err)
	}
	commit(t, win)
	if !menu.Open() || openCount != 1 {
		t.Fatalf("open=%v openCount=%d, want true/1", menu.Open(), openCount)
	}
	if !debugVisibleByName(t, win, "m.edit.popup") {
		t.Fatal("menu popup is not visible")
	}
	if got := menu.ActivePath(); len(got) != 1 || got[0] != 0 {
		t.Fatalf("initial ActivePath = %v, want [0]", got)
	}
	if popupInfo, err := elementByDebugName(t, win, "m.edit.popup").A11y(); err != nil ||
		popupInfo.Role != wenyi.A11yRoleMenu || popupInfo.Name != "Edit menu" {
		t.Fatalf("menu popup a11y = %+v err=%v, want Menu/Edit menu", popupInfo, err)
	}
	first := elementByDebugName(t, win, "m.edit.item[0]")
	if !first.Focused() {
		t.Fatal("first enabled menu item is not focused after open")
	}
	if info, _ := first.A11y(); info.Role != wenyi.A11yRoleMenuItem || info.Name != "New" || info.Description != "Ctrl+N" {
		t.Fatalf("item[0] a11y = %+v, want MenuItem/New/Ctrl+N", info)
	}
	if info, _ := elementByDebugName(t, win, "m.edit.item[0]").A11y(); info.Flags&wenyi.A11yFlagFocusable == 0 {
		t.Fatalf("enabled menu item missing Focusable flag: %+v", info)
	}
	if !menuNodeExists(t, win, "m.edit.item[0].icon") || !menuNodeExists(t, win, "m.edit.item[0].accelerator") {
		t.Fatal("item[0] icon/accelerator nodes are missing")
	}
	disabled := elementByDebugName(t, win, "m.edit.item[1]")
	if disabled.Enabled() {
		t.Fatal("disabled menu item is enabled")
	}
	if info, _ := disabled.A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Fatalf("disabled menu item missing Disabled flag: %+v", info)
	}
	if !debugVisibleByName(t, win, "m.edit.separator[2]") {
		t.Fatal("separator row is not visible")
	}
	if !debugVisibleByName(t, win, "m.edit.item[3].check") {
		t.Fatal("checked toggle item has no checkmark")
	}
	if info, _ := elementByDebugName(t, win, "m.edit.item[3]").A11y(); info.Flags&wenyi.A11yFlagChecked == 0 {
		t.Fatalf("checked toggle missing Checked flag: %+v", info)
	}
	if info, _ := elementByDebugName(t, win, "m.edit.item[4]").A11y(); info.Flags&wenyi.A11yFlagChecked == 0 {
		t.Fatalf("checked radio missing Checked flag: %+v", info)
	}
	if info, _ := elementByDebugName(t, win, "m.edit.item[5]").A11y(); info.Flags&wenyi.A11yFlagChecked != 0 {
		t.Fatalf("unchecked radio has Checked flag: %+v", info)
	}
	if !menuNodeExists(t, win, "m.edit.item[4].radio") || !menuNodeExists(t, win, "m.edit.item[5].radio") {
		t.Fatal("radio indicators are missing")
	}
	if !menuNodeExists(t, win, "m.edit.item[6].chevron") {
		t.Fatal("submenu item chevron is missing")
	}

	// Down/Up/Home/End skip disabled and separator rows.
	injectKey(t, win, 40, 0)
	if got := menu.ActivePath(); len(got) != 1 || got[0] != 3 {
		t.Fatalf("Down ActivePath = %v, want [3]", got)
	}
	if !elementByDebugName(t, win, "m.edit.item[3]").Focused() {
		t.Fatal("Down did not focus item[3]")
	}
	injectKey(t, win, 40, 0)
	if got := menu.ActivePath(); len(got) != 1 || got[0] != 4 {
		t.Fatalf("second Down ActivePath = %v, want [4]", got)
	}
	injectKey(t, win, 38, 0)
	if got := menu.ActivePath(); len(got) != 1 || got[0] != 3 {
		t.Fatalf("Up ActivePath = %v, want [3]", got)
	}
	injectKey(t, win, 36, 0)
	if got := menu.ActivePath(); len(got) != 1 || got[0] != 0 {
		t.Fatalf("Home ActivePath = %v, want [0]", got)
	}
	injectKey(t, win, 35, 0)
	if got := menu.ActivePath(); len(got) != 1 || got[0] != 6 {
		t.Fatalf("End ActivePath = %v, want [6]", got)
	}
	// Typeahead selects the next matching enabled item.
	injectKey(t, win, 'w', 0)
	if got := menu.ActivePath(); len(got) != 1 || got[0] != 3 {
		t.Fatalf("typeahead 'w' ActivePath = %v, want [3]", got)
	}
	// Enter toggles the checkable item, activates it, closes and restores focus.
	injectKey(t, win, wenyi.KeyEnter, 0)
	if menu.Open() {
		t.Fatal("activating an item did not close the menu")
	}
	if len(activated) != 1 || len(activated[0]) != 1 || activated[0][0] != 3 {
		t.Fatalf("activated paths = %v, want [[3]]", activated)
	}
	if dismissed != 0 || openCount != 0 {
		t.Fatalf("dismissed=%d openCount=%d, want 0/0", dismissed, openCount)
	}
	if !trigger.Focused() {
		t.Fatal("focus did not return to the trigger after activation")
	}
	if item, _ := menu.ItemAt([]int{3}); item.Checked {
		t.Fatalf("checkable item did not toggle off: %+v", item)
	}

	// Reopen: the toggled item renders unchecked with no checkmark.
	if err := menu.OpenBelow(trigger); err != nil {
		t.Fatalf("reopen: %v", err)
	}
	commit(t, win)
	if menuNodeExists(t, win, "m.edit.item[3].check") {
		t.Fatal("unchecked toggle still renders a checkmark")
	}
	if info, _ := elementByDebugName(t, win, "m.edit.item[3]").A11y(); info.Flags&wenyi.A11yFlagChecked != 0 {
		t.Fatalf("unchecked toggle still has Checked flag: %+v", info)
	}
	// Move to Comfortable and activate the radio item.
	injectKey(t, win, 36, 0) // Home -> New
	injectKey(t, win, 40, 0) // Word Wrap
	injectKey(t, win, 40, 0) // Compact
	injectKey(t, win, 40, 0) // Comfortable
	if got := menu.ActivePath(); len(got) != 1 || got[0] != 5 {
		t.Fatalf("navigation ActivePath = %v, want [5]", got)
	}
	injectKey(t, win, wenyi.KeyEnter, 0)
	if len(activated) != 2 || len(activated[1]) != 1 || activated[1][0] != 5 {
		t.Fatalf("activated paths = %v, want second [5]", activated)
	}
	if compact, _ := menu.ItemAt([]int{4}); compact.Checked {
		t.Fatalf("radio sibling Compact stayed checked: %+v", compact)
	}
	if comfortable, _ := menu.ItemAt([]int{5}); !comfortable.Checked {
		t.Fatalf("radio Comfortable was not checked: %+v", comfortable)
	}
	if !trigger.Focused() {
		t.Fatal("focus did not return to trigger after radio activation")
	}
	if err := menu.OpenBelow(trigger); err != nil {
		t.Fatalf("reopen radio: %v", err)
	}
	commit(t, win)
	if info, _ := elementByDebugName(t, win, "m.edit.item[4]").A11y(); info.Flags&wenyi.A11yFlagChecked != 0 {
		t.Fatalf("Compact radio still checked: %+v", info)
	}
	if info, _ := elementByDebugName(t, win, "m.edit.item[5]").A11y(); info.Flags&wenyi.A11yFlagChecked == 0 {
		t.Fatalf("Comfortable radio missing Checked flag: %+v", info)
	}
	// Pointer click on a disabled row does not activate or close the menu.
	clickElement(t, win, elementByDebugName(t, win, "m.edit.item[1]"))
	if !menu.Open() || len(activated) != 2 {
		t.Fatalf("disabled row click open=%v activated=%v", menu.Open(), activated)
	}
	// Escape dismisses at the root and restores focus.
	injectKey(t, win, 27, 0)
	if menu.Open() || dismissed != 1 || openCount != 0 {
		t.Fatalf("Escape close=%v dismissed=%d openCount=%d, want closed/1/0", menu.Open(), dismissed, openCount)
	}
	if !trigger.Focused() {
		t.Fatal("focus did not return to trigger after Escape")
	}

	// Outside click dismisses without restoring focus to the anchor.
	if err := menu.OpenBelow(trigger); err != nil {
		t.Fatalf("reopen outside: %v", err)
	}
	commit(t, win)
	dialogClickAt(t, win, 700, 560)
	if menu.Open() || dismissed != 2 {
		t.Fatalf("outside click open=%v dismissed=%d, want false/2", menu.Open(), dismissed)
	}

	// Close does not emit dismissal; Dismiss does.
	if err := menu.OpenBelow(trigger); err != nil {
		t.Fatalf("reopen close: %v", err)
	}
	commit(t, win)
	if err := menu.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if menu.Open() || dismissed != 2 {
		t.Fatalf("Close open=%v dismissed=%d, want false/2", menu.Open(), dismissed)
	}
	if err := menu.OpenBelow(trigger); err != nil {
		t.Fatalf("reopen dismiss: %v", err)
	}
	commit(t, win)
	if err := menu.Dismiss(); err != nil {
		t.Fatalf("Dismiss: %v", err)
	}
	if menu.Open() || dismissed != 3 {
		t.Fatalf("Dismiss open=%v dismissed=%d, want false/3", menu.Open(), dismissed)
	}

	// OpenAt captures the currently focused element for focus restoration.
	if err := trigger.Focus(); err != nil {
		t.Fatalf("trigger.Focus OpenAt: %v", err)
	}
	if err := menu.OpenAt(120, 140); err != nil {
		t.Fatalf("OpenAt: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 27, 0)
	if menu.Open() || dismissed != 4 || !trigger.Focused() {
		t.Fatalf("OpenAt Escape open=%v dismissed=%d focus=%v", menu.Open(), dismissed, trigger.Focused())
	}
	// MenuAnchor sets the default restore target for point-opened menus.
	var anchorDismissed int
	anchored := kit.Menu(col,
		fluent.MenuItems(fluent.MenuItem{Label: "Anchored"}),
		fluent.MenuAnchor(trigger),
		fluent.MenuOnDismissed(func() { anchorDismissed++ }),
		fluent.DebugName("m.anchor"),
	)
	commit(t, win)
	if err := anchored.OpenAt(120, 140); err != nil {
		t.Fatalf("anchored OpenAt: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 27, 0)
	if anchored.Open() || anchorDismissed != 1 || !trigger.Focused() {
		t.Fatalf("MenuAnchor close open=%v dismissed=%d focus=%v", anchored.Open(), anchorDismissed, trigger.Focused())
	}
	// Tab closes and dismisses the menu.
	if err := menu.OpenBelow(trigger); err != nil {
		t.Fatalf("reopen Tab: %v", err)
	}
	commit(t, win)
	injectKey(t, win, wenyi.KeyTab, 0)
	if menu.Open() || dismissed != 5 {
		t.Fatalf("Tab close open=%v dismissed=%d, want false/5", menu.Open(), dismissed)
	}

	// Invalid inputs and nil wrappers return structured errors.
	var nilMenu *fluent.Menu
	if err := nilMenu.OpenAt(0, 0); err == nil {
		t.Fatal("nil menu OpenAt did not fail")
	}
	if err := menu.OpenAt(float32(math.NaN()), 0); err == nil {
		t.Fatal("NaN OpenAt did not fail")
	}
	if err := menu.OpenBelow(nil); err == nil {
		t.Fatal("nil anchor OpenBelow did not fail")
	}
}

func TestMenuSubmenusKeyboardPointerAndPlacement(t *testing.T) {
	app := newTestApp(t, 360, 260)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 360, 260)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root,
		fluent.Grow(),
		fluent.Padding(8),
		fluent.Gap(8),
		fluent.AlignItems(wenyi.AlignEnd),
		fluent.JustifyContent(wenyi.JustifyEnd))
	trigger := kit.Button(col, "Menu", fluent.DebugName("sub.trigger"))
	var activated [][]int
	var dismissed int
	menu := kit.Menu(col,
		fluent.MenuItems(
			fluent.MenuItem{Label: "File", Submenu: []fluent.MenuItem{
				{Label: "New"},
				{Label: "Export", Submenu: []fluent.MenuItem{
					{Label: "PDF"},
					{Label: "PNG"},
				}},
				{Label: "Close"},
			}},
			fluent.MenuItem{Label: "Plain"},
			fluent.MenuItem{Label: "Locked", Disabled: true, Submenu: []fluent.MenuItem{{Label: "Never"}}},
		),
		fluent.MenuLabel("Main menu"),
		fluent.MenuOnItemActivated(func(path []int) {
			activated = append(activated, append([]int(nil), path...))
		}),
		fluent.MenuOnDismissed(func() { dismissed++ }),
		fluent.DebugName("sub.menu"),
	)
	commit(t, win)
	if err := trigger.Focus(); err != nil {
		t.Fatalf("trigger.Focus: %v", err)
	}
	triggerRect := layoutOf(t, trigger)
	if err := menu.OpenBelow(trigger); err != nil {
		t.Fatalf("OpenBelow: %v", err)
	}
	commit(t, win)
	rootPopupRect := layoutOf(t, elementByDebugName(t, win, "sub.menu.popup"))
	// Near the bottom edge the menu must flip above the anchor and stay inside
	// the viewport.
	if rootPopupRect.Y+rootPopupRect.H > triggerRect.Y+1 {
		t.Fatalf("root popup %+v did not flip above trigger %+v", rootPopupRect, triggerRect)
	}
	if rootPopupRect.X < 0 || rootPopupRect.Y < 0 ||
		rootPopupRect.X+rootPopupRect.W > 360.5 || rootPopupRect.Y+rootPopupRect.H > 260.5 {
		t.Fatalf("root popup %+v escaped the viewport", rootPopupRect)
	}

	// Right opens the File submenu; because the root menu is at the right edge
	// the submenu flips to the left of the parent item and stays in bounds.
	injectKey(t, win, 39, 0)
	commit(t, win)
	if !debugVisibleByName(t, win, "sub.menu.submenu[0]") {
		t.Fatal("Right did not open the File submenu")
	}
	if got := menu.ActivePath(); len(got) != 2 || got[0] != 0 || got[1] != 0 {
		t.Fatalf("submenu ActivePath = %v, want [0 0]", got)
	}
	if !elementByDebugName(t, win, "sub.menu.submenu[0].item[0]").Focused() {
		t.Fatal("submenu first item is not focused")
	}
	if info, _ := elementByDebugName(t, win, "sub.menu.item[0]").A11y(); info.Flags&wenyi.A11yFlagExpanded == 0 {
		t.Fatalf("submenu parent missing Expanded flag: %+v", info)
	}
	rootItemRect := layoutOf(t, elementByDebugName(t, win, "sub.menu.item[0]"))
	subRect := layoutOf(t, elementByDebugName(t, win, "sub.menu.submenu[0]"))
	if subRect.X >= rootItemRect.X {
		t.Fatalf("submenu %+v did not flip left of parent item %+v", subRect, rootItemRect)
	}
	if subRect.X < 0 || subRect.X+subRect.W > 360.5 || subRect.Y < 0 || subRect.Y+subRect.H > 260.5 {
		t.Fatalf("submenu %+v escaped the viewport", subRect)
	}

	// Down to Export, Right opens the nested submenu.
	injectKey(t, win, 40, 0)
	if got := menu.ActivePath(); len(got) != 2 || got[0] != 0 || got[1] != 1 {
		t.Fatalf("submenu Down ActivePath = %v, want [0 1]", got)
	}
	injectKey(t, win, 39, 0)
	commit(t, win)
	if !debugVisibleByName(t, win, "sub.menu.submenu[0.1]") {
		t.Fatal("Right did not open the nested submenu")
	}
	if got := menu.ActivePath(); len(got) != 3 || got[0] != 0 || got[1] != 1 || got[2] != 0 {
		t.Fatalf("nested ActivePath = %v, want [0 1 0]", got)
	}
	nestedRect := layoutOf(t, elementByDebugName(t, win, "sub.menu.submenu[0.1]"))
	if nestedRect.X < 0 || nestedRect.X+nestedRect.W > 360.5 || nestedRect.Y < 0 || nestedRect.Y+nestedRect.H > 260.5 {
		t.Fatalf("nested submenu %+v escaped the viewport", nestedRect)
	}
	// Left closes only the nested submenu and returns focus to Export.
	injectKey(t, win, 37, 0)
	commit(t, win)
	if debugVisibleByName(t, win, "sub.menu.submenu[0.1]") {
		t.Fatal("Left did not close the nested submenu")
	}
	if !debugVisibleByName(t, win, "sub.menu.submenu[0]") || !menu.Open() {
		t.Fatal("Left closed more than the nested submenu")
	}
	if got := menu.ActivePath(); len(got) != 2 || got[0] != 0 || got[1] != 1 {
		t.Fatalf("Left ActivePath = %v, want [0 1]", got)
	}
	if !elementByDebugName(t, win, "sub.menu.submenu[0].item[1]").Focused() {
		t.Fatal("Left did not restore focus to the parent item")
	}
	// Escape in a submenu closes only that submenu.
	injectKey(t, win, 27, 0)
	commit(t, win)
	if debugVisibleByName(t, win, "sub.menu.submenu[0]") || !menu.Open() || dismissed != 0 {
		t.Fatalf("submenu Escape closed root=%v dismissed=%d", !menu.Open(), dismissed)
	}
	if got := menu.ActivePath(); len(got) != 1 || got[0] != 0 {
		t.Fatalf("submenu Escape ActivePath = %v, want [0]", got)
	}
	if !elementByDebugName(t, win, "sub.menu.item[0]").Focused() {
		t.Fatal("submenu Escape did not restore focus to the parent item")
	}
	// Escape at the root dismisses and returns focus to the trigger.
	injectKey(t, win, 27, 0)
	if menu.Open() || dismissed != 1 || !trigger.Focused() {
		t.Fatalf("root Escape open=%v dismissed=%d focus=%v", menu.Open(), dismissed, trigger.Focused())
	}

	// Enter on a submenu parent opens the submenu; Escape closes it first.
	if err := menu.OpenBelow(trigger); err != nil {
		t.Fatalf("reopen Enter submenu: %v", err)
	}
	commit(t, win)
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if !debugVisibleByName(t, win, "sub.menu.submenu[0]") || !menu.Open() {
		t.Fatal("Enter on a submenu parent did not open the submenu")
	}
	injectKey(t, win, 27, 0)
	if !menu.Open() || dismissed != 1 || debugVisibleByName(t, win, "sub.menu.submenu[0]") {
		t.Fatalf("Escape after Enter open=%v dismissed=%d", menu.Open(), dismissed)
	}
	injectKey(t, win, 27, 0)
	if menu.Open() || dismissed != 2 || !trigger.Focused() {
		t.Fatalf("second Escape open=%v dismissed=%d focus=%v", menu.Open(), dismissed, trigger.Focused())
	}

	// Hover opens the submenu without closing the menu; clicking a submenu leaf
	// activates its full path and closes everything.
	if err := menu.OpenBelow(trigger); err != nil {
		t.Fatalf("reopen hover: %v", err)
	}
	commit(t, win)
	rootItem := elementByDebugName(t, win, "sub.menu.item[0]")
	itemRect := layoutOf(t, rootItem)
	if err := win.InjectPointer(wenyi.PointerMove, itemRect.X+itemRect.W/2, itemRect.Y+itemRect.H/2, 0); err != nil {
		t.Fatalf("hover pointer: %v", err)
	}
	commit(t, win)
	if !debugVisibleByName(t, win, "sub.menu.submenu[0]") || !menu.Open() {
		t.Fatal("pointer hover did not open the submenu")
	}
	clickElement(t, win, elementByDebugName(t, win, "sub.menu.submenu[0].item[0]"))
	if menu.Open() || len(activated) != 1 || len(activated[0]) != 2 || activated[0][0] != 0 || activated[0][1] != 0 {
		t.Fatalf("submenu click open=%v activated=%v", menu.Open(), activated)
	}
	if dismissed != 2 || !trigger.Focused() {
		t.Fatalf("submenu click dismissed=%d focus=%v, want 2/true", dismissed, trigger.Focused())
	}

	// Pointer click on the submenu parent opens the nested submenu, then a
	// nested leaf click activates the deep path.
	if err := menu.OpenBelow(trigger); err != nil {
		t.Fatalf("reopen nested click: %v", err)
	}
	commit(t, win)
	clickElement(t, win, elementByDebugName(t, win, "sub.menu.item[0]"))
	if !debugVisibleByName(t, win, "sub.menu.submenu[0]") {
		t.Fatal("clicking the submenu parent did not open its submenu")
	}
	clickElement(t, win, elementByDebugName(t, win, "sub.menu.submenu[0].item[1]"))
	if !debugVisibleByName(t, win, "sub.menu.submenu[0.1]") {
		t.Fatal("clicking the nested parent did not open its submenu")
	}
	clickElement(t, win, elementByDebugName(t, win, "sub.menu.submenu[0.1].item[1]"))
	if menu.Open() {
		t.Fatal("nested leaf click did not close the menu")
	}
	if len(activated) != 2 {
		t.Fatalf("activated = %v, want 2 paths", activated)
	}
	got := activated[1]
	if len(got) != 3 || got[0] != 0 || got[1] != 1 || got[2] != 1 {
		t.Fatalf("nested leaf path = %v, want [0 1 1]", got)
	}
	if dismissed != 2 || !trigger.Focused() {
		t.Fatalf("nested leaf click dismissed=%d focus=%v", dismissed, trigger.Focused())
	}

	// Hovering a disabled submenu parent does nothing; outside click closes all
	// open panels and dismisses.
	if err := menu.OpenBelow(trigger); err != nil {
		t.Fatalf("reopen disabled hover: %v", err)
	}
	commit(t, win)
	disabledRect := layoutOf(t, elementByDebugName(t, win, "sub.menu.item[2]"))
	if err := win.InjectPointer(wenyi.PointerMove, disabledRect.X+disabledRect.W/2, disabledRect.Y+disabledRect.H/2, 0); err != nil {
		t.Fatalf("disabled hover pointer: %v", err)
	}
	commit(t, win)
	if debugVisibleByName(t, win, "sub.menu.submenu[2]") {
		t.Fatal("disabled submenu parent opened a submenu")
	}
	fileRect := layoutOf(t, elementByDebugName(t, win, "sub.menu.item[0]"))
	if err := win.InjectPointer(wenyi.PointerMove, fileRect.X+fileRect.W/2, fileRect.Y+fileRect.H/2, 0); err != nil {
		t.Fatalf("hover pointer: %v", err)
	}
	commit(t, win)
	if !debugVisibleByName(t, win, "sub.menu.submenu[0]") {
		t.Fatal("submenu did not reopen for outside click test")
	}
	dialogClickAt(t, win, 8, 8)
	if menu.Open() || dismissed != 3 || debugVisibleByName(t, win, "sub.menu.submenu[0]") {
		t.Fatalf("outside click open=%v dismissed=%d submenuVisible=%v", menu.Open(), dismissed, debugVisibleByName(t, win, "sub.menu.submenu[0]"))
	}
}

func TestMenuCompactMetricsOverridesOpenAtAndRegistry(t *testing.T) {
	app := newTestApp(t, 640, 480)
	kit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 480)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	compact := kit.Design().Metrics.Menu
	comfortable := fluent.WinUIMetrics().Menu
	if comfortable.For(fluent.SizeSmall).ItemHeight != 24 || comfortable.For(fluent.SizeMedium).ItemHeight != 32 ||
		comfortable.For(fluent.SizeLarge).ItemHeight != 40 {
		t.Fatalf("comfortable menu heights = %+v", comfortable)
	}
	if compact.For(fluent.SizeSmall).ItemHeight != 24 || compact.For(fluent.SizeMedium).ItemHeight != 28 ||
		compact.For(fluent.SizeLarge).ItemHeight != 32 {
		t.Fatalf("compact menu heights = %+v", compact)
	}
	if compact.Medium.ItemHeight >= comfortable.Medium.ItemHeight ||
		compact.PopupPadding >= comfortable.PopupPadding ||
		compact.SeparatorHeight >= comfortable.SeparatorHeight {
		t.Fatalf("compact menu metrics %+v are not tighter than comfortable %+v", compact, comfortable)
	}

	menu := kit.Menu(col,
		fluent.MenuItems(
			fluent.MenuItem{Label: "Alpha", Icon: fluent.IconAdd},
			fluent.MenuItem{Separator: true},
			fluent.MenuItem{Label: "Beta", Checked: true},
		),
		fluent.DebugName("c.menu"),
	)
	commit(t, win)
	if err := menu.OpenAt(100, 100); err != nil {
		t.Fatalf("OpenAt: %v", err)
	}
	commit(t, win)
	if got := layoutOf(t, elementByDebugName(t, win, "c.menu.item[0]")).H; got != 28 {
		t.Fatalf("compact menu item height = %v, want 28", got)
	}
	if got := layoutOf(t, elementByDebugName(t, win, "c.menu.separator[1]")).H; got != 7 {
		t.Fatalf("compact separator height = %v, want 7", got)
	}
	if !debugVisibleByName(t, win, "c.menu.item[2].check") {
		t.Fatal("Checked item without explicit Checkable did not render a checkmark")
	}
	if err := menu.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// Explicit local overrides: fixed width, item height and text color.
	textColor := wenyi.RGBA(10, 80, 140, 255)
	override := kit.Menu(col,
		fluent.MenuItems(fluent.MenuItem{Label: "Override", Accelerator: "Ctrl+O"}),
		fluent.Width(220),
		fluent.ItemHeight(36),
		fluent.TextColor(textColor),
		fluent.Background(p.Background1),
		fluent.Border(2, p.Stroke1),
		fluent.Radius(0),
		fluent.DebugName("o.menu"),
	)
	commit(t, win)
	if err := override.OpenAt(600, 460); err != nil {
		t.Fatalf("override OpenAt: %v", err)
	}
	commit(t, win)
	popupRect := layoutOf(t, elementByDebugName(t, win, "o.menu.popup"))
	if popupRect.W != 220 || popupRect.H != 36+2*(compact.PopupPadding+2) {
		t.Fatalf("override popup rect = %+v, want width 220", popupRect)
	}
	if popupRect.X < 0 || popupRect.Y < 0 || popupRect.X+popupRect.W > 640 || popupRect.Y+popupRect.H > 480 {
		t.Fatalf("OpenAt near bottom-right did not clamp inside viewport: %+v", popupRect)
	}
	if got := layoutOf(t, elementByDebugName(t, win, "o.menu.item[0]")).H; got != 36 {
		t.Fatalf("override item height = %v, want 36", got)
	}
	if got := debugTextColor(t, win, "o.menu.item[0].label"); got != textColor {
		t.Fatalf("override label color = %+v, want %+v", got, textColor)
	}
	popupNode := debugNodeByName(t, win, "o.menu.popup")
	if got := styleColor(popupNode, "background"); got != p.Background1 {
		t.Fatalf("override popup background = %+v, want %+v", got, p.Background1)
	}
	if got := styleColor(popupNode, "border_color"); got != p.Stroke1 {
		t.Fatalf("override popup border = %+v, want %+v", got, p.Stroke1)
	}
	if err := override.Close(); err != nil {
		t.Fatalf("override Close: %v", err)
	}

	// SetItems replaces the items and Items/ItemAt stay deep-copied.
	if err := menu.SetItems([]fluent.MenuItem{
		{Label: "One", Submenu: []fluent.MenuItem{{Label: "Nested"}}},
		{Label: "Two"},
	}); err != nil {
		t.Fatalf("SetItems: %v", err)
	}
	if menu.ItemCount() != 2 {
		t.Fatalf("ItemCount after SetItems = %d, want 2", menu.ItemCount())
	}
	items := menu.Items()
	items[0].Label = "Changed"
	items[0].Submenu[0].Label = "Changed nested"
	if item, ok := menu.ItemAt([]int{0}); !ok || item.Label != "One" {
		t.Fatalf("ItemAt after mutation = %+v ok=%v", item, ok)
	}
	if item, ok := menu.ItemAt([]int{0, 0}); !ok || item.Label != "Nested" {
		t.Fatalf("nested ItemAt = %+v ok=%v", item, ok)
	}

	// Registry props value/pointer produce a valid hidden menu root.
	reg, err := app.CreateComponent("fluent.menu", col, fluent.MenuProps{
		Items:     []fluent.MenuItem{{Label: "Reg", Checked: true}},
		Label:     "Registry",
		DebugName: "reg.menu",
	})
	if err != nil {
		t.Fatalf("registry menu: %v", err)
	}
	if reg == nil || !reg.Valid() || reg.DebugName() != "reg.menu" {
		t.Fatalf("registry menu element = %v", reg)
	}
	regPtr, err := app.CreateComponent("fluent.menu", col, &fluent.MenuProps{
		Items:     []fluent.MenuItem{{Label: "Ptr", Radio: true, Checked: true}},
		DebugName: "reg.menu.ptr",
	})
	if err != nil || regPtr == nil || !regPtr.Valid() {
		t.Fatalf("registry pointer menu err=%v el=%v", err, regPtr)
	}
}
