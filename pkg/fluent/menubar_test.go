// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestMenuBarKeyboardMnemonicAndA11y(t *testing.T) {
	app := newTestApp(t, 760, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 520)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	before := kit.Button(col, "Before", fluent.DebugName("mb.before"))

	var activatedItems []int
	var activatedPaths [][]int
	var openChanges []int
	var dismissed int
	var ctrl *fluent.MenuBarController
	bar := kit.MenuBar(col,
		fluent.MenuBarItems(
			fluent.MenuBarItem{Label: "&File", Items: []fluent.MenuItem{
				{Label: "New", Accelerator: "Ctrl+N"},
				{Label: "Open Recent", Submenu: []fluent.MenuItem{
					{Label: "a.txt"},
					{Label: "b.txt"},
				}},
			}},
			fluent.MenuBarItem{Label: "&Edit", Items: []fluent.MenuItem{
				{Label: "Copy", Accelerator: "Ctrl+C"},
				{Label: "Paste", Disabled: true},
				{Label: "Cut", Accelerator: "Ctrl+X"},
			}},
			fluent.MenuBarItem{Label: "&View", AccessKey: "w", Disabled: true, Items: []fluent.MenuItem{
				{Label: "Zoom"},
			}},
			fluent.MenuBarItem{Label: "&Help", A11yName: "Help topics", Items: []fluent.MenuItem{
				{Label: "About"},
			}},
		),
		fluent.MenuBarLabel("Main menu"),
		fluent.MenuBarOnItemActivated(func(item int, path []int) {
			activatedItems = append(activatedItems, item)
			activatedPaths = append(activatedPaths, append([]int(nil), path...))
		}),
		fluent.MenuBarOnOpenChange(func(index int) { openChanges = append(openChanges, index) }),
		fluent.MenuBarOnDismissed(func() { dismissed++ }),
		fluent.MenuBarControl(func(c *fluent.MenuBarController) { ctrl = c }),
		fluent.DebugName("mb.main"),
	)
	after := kit.Button(col, "After", fluent.DebugName("mb.after"))
	if ctrl == nil {
		t.Fatal("MenuBarControl did not receive a controller")
	}
	if got := bar.DebugName(); got != "mb.main" {
		t.Fatalf("bar DebugName = %q, want mb.main", got)
	}
	if ctrl.ItemCount() != 4 || ctrl.ActiveIndex() != 0 || ctrl.OpenIndex() != -1 {
		t.Fatalf("initial controller state count=%d active=%d open=%d", ctrl.ItemCount(), ctrl.ActiveIndex(), ctrl.OpenIndex())
	}
	commit(t, win)

	if info, _ := bar.A11y(); info.Role != wenyi.A11yRoleMenu || info.Name != "Main menu" {
		t.Fatalf("menubar a11y = %+v, want Menu/Main menu", info)
	}
	tree := readTree(t, win)
	if !tree.hasText("File") || tree.hasText("&File") {
		t.Fatal("mnemonic marker was not stripped from the File label")
	}
	trigger0 := elementByDebugName(t, win, "mb.main.item[0]")
	trigger1 := elementByDebugName(t, win, "mb.main.item[1]")
	trigger2 := elementByDebugName(t, win, "mb.main.item[2]")
	trigger3 := elementByDebugName(t, win, "mb.main.item[3]")
	if info, _ := trigger0.A11y(); info.Role != wenyi.A11yRoleMenuItem || info.Name != "File" || info.Description != "Alt+F" {
		t.Fatalf("File trigger a11y = %+v", info)
	}
	if info, _ := trigger1.A11y(); info.Name != "Edit" || info.Description != "Alt+E" {
		t.Fatalf("Edit trigger a11y = %+v", info)
	}
	if info, _ := trigger2.A11y(); info.Name != "View" || info.Description != "Alt+W" || info.Flags&wenyi.A11yFlagDisabled == 0 || trigger2.Enabled() {
		t.Fatalf("View trigger should be disabled: %+v enabled=%v", info, trigger2.Enabled())
	}
	if info, _ := trigger3.A11y(); info.Name != "Help topics" || info.Description != "Alt+H" {
		t.Fatalf("Help trigger a11y = %+v", info)
	}
	if !trigger0.Focusable() || trigger1.Focusable() || trigger2.Focusable() || trigger3.Focusable() {
		t.Fatalf("initial roving focusable = %v/%v/%v/%v, want only File",
			trigger0.Focusable(), trigger1.Focusable(), trigger2.Focusable(), trigger3.Focusable())
	}
	if info, _ := trigger0.A11y(); info.Flags&wenyi.A11yFlagFocusable == 0 {
		t.Fatalf("active File trigger missing Focusable a11y flag: %+v", info)
	}
	if info, _ := trigger1.A11y(); info.Flags&wenyi.A11yFlagFocusable != 0 {
		t.Fatalf("inactive Edit trigger has Focusable a11y flag: %+v", info)
	}

	// Tab enters the bar at the active item and skips the other top-level
	// triggers.
	if err := before.Focus(); err != nil {
		t.Fatalf("before.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, wenyi.KeyTab, 0)
	commit(t, win)
	if !trigger0.Focused() {
		t.Fatalf("Tab from before did not focus the active File trigger")
	}
	injectKey(t, win, wenyi.KeyTab, 0)
	commit(t, win)
	if !after.Focused() {
		t.Fatalf("Tab from the bar did not move to the next control")
	}

	// Roving Left/Right skips the disabled View item and wraps.
	if err := trigger0.Focus(); err != nil {
		t.Fatalf("trigger0.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 39, 0) // Right -> Edit
	if ctrl.ActiveIndex() != 1 || !trigger1.Focused() {
		t.Fatalf("Right active=%d editFocused=%v, want 1/true", ctrl.ActiveIndex(), trigger1.Focused())
	}
	if trigger0.Focusable() || !trigger1.Focusable() {
		t.Fatalf("roving focusable flags did not move to Edit")
	}
	injectKey(t, win, 39, 0) // Right -> skips disabled View -> Help
	if ctrl.ActiveIndex() != 3 || !trigger3.Focused() {
		t.Fatalf("Right skip active=%d helpFocused=%v, want 3/true", ctrl.ActiveIndex(), trigger3.Focused())
	}
	injectKey(t, win, 39, 0) // Right wraps -> File
	if ctrl.ActiveIndex() != 0 || !trigger0.Focused() {
		t.Fatalf("Right wrap active=%d fileFocused=%v, want 0/true", ctrl.ActiveIndex(), trigger0.Focused())
	}
	injectKey(t, win, 37, 0) // Left wraps -> Help
	if ctrl.ActiveIndex() != 3 || !trigger3.Focused() {
		t.Fatalf("Left wrap active=%d helpFocused=%v, want 3/true", ctrl.ActiveIndex(), trigger3.Focused())
	}
	injectKey(t, win, 37, 0) // Left -> skips disabled View -> Edit
	if ctrl.ActiveIndex() != 1 || !trigger1.Focused() {
		t.Fatalf("Left skip active=%d editFocused=%v, want 1/true", ctrl.ActiveIndex(), trigger1.Focused())
	}

	// Down opens the Edit menu and focuses its first item.
	injectKey(t, win, 40, 0)
	commit(t, win)
	if ctrl.OpenIndex() != 1 || len(openChanges) == 0 || openChanges[len(openChanges)-1] != 1 {
		t.Fatalf("Down open=%d changes=%v, want 1", ctrl.OpenIndex(), openChanges)
	}
	if !debugVisibleByName(t, win, "mb.main.menu[1].popup") || debugVisibleByName(t, win, "mb.main.menu[0].popup") {
		t.Fatal("Down did not open only the Edit menu popup")
	}
	if info, _ := trigger1.A11y(); info.Flags&wenyi.A11yFlagExpanded == 0 {
		t.Fatalf("open Edit trigger missing Expanded flag: %+v", info)
	}
	if !elementByDebugName(t, win, "mb.main.menu[1].item[0]").Focused() {
		t.Fatal("Edit menu first item is not focused")
	}
	// Down skips disabled Paste to Cut; Up returns to Copy.
	injectKey(t, win, 40, 0)
	if !elementByDebugName(t, win, "mb.main.menu[1].item[2]").Focused() {
		t.Fatal("Down did not skip disabled Paste to Cut")
	}
	injectKey(t, win, 38, 0)
	if !elementByDebugName(t, win, "mb.main.menu[1].item[0]").Focused() {
		t.Fatal("Up did not return to Copy")
	}
	// Right on a root leaf switches to the next enabled top-level menu (Help).
	injectKey(t, win, 39, 0)
	commit(t, win)
	if ctrl.OpenIndex() != 3 {
		t.Fatalf("Right while menu open openIndex=%d, want 3", ctrl.OpenIndex())
	}
	if debugVisibleByName(t, win, "mb.main.menu[1].popup") || !debugVisibleByName(t, win, "mb.main.menu[3].popup") {
		t.Fatal("Right did not switch from Edit to Help popup")
	}
	if info, _ := trigger1.A11y(); info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Fatalf("Edit trigger stayed Expanded after switching: %+v", info)
	}
	if info, _ := trigger3.A11y(); info.Flags&wenyi.A11yFlagExpanded == 0 {
		t.Fatalf("Help trigger missing Expanded flag after switching: %+v", info)
	}
	if !elementByDebugName(t, win, "mb.main.menu[3].item[0]").Focused() {
		t.Fatal("Help menu first item is not focused after switching")
	}
	// Left switches back to Edit (skipping disabled View).
	injectKey(t, win, 37, 0)
	commit(t, win)
	if ctrl.OpenIndex() != 1 || !debugVisibleByName(t, win, "mb.main.menu[1].popup") {
		t.Fatalf("Left switch openIndex=%d, want 1", ctrl.OpenIndex())
	}
	// Escape closes the menu, emits dismissal once and restores trigger focus.
	injectKey(t, win, 27, 0)
	commit(t, win)
	if ctrl.OpenIndex() != -1 || dismissed != 1 || !trigger1.Focused() {
		t.Fatalf("Escape open=%d dismissed=%d focus=%v", ctrl.OpenIndex(), dismissed, trigger1.Focused())
	}
	if info, _ := trigger1.A11y(); info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Fatalf("Edit trigger stayed Expanded after Escape: %+v", info)
	}

	// Up opens the Edit menu with its last enabled item focused.
	injectKey(t, win, 38, 0)
	commit(t, win)
	if ctrl.OpenIndex() != 1 || !elementByDebugName(t, win, "mb.main.menu[1].item[2]").Focused() {
		t.Fatalf("Up open=%d cutFocused=%v, want 1/true", ctrl.OpenIndex(), elementByDebugName(t, win, "mb.main.menu[1].item[2]").Focused())
	}
	// Enter activates Cut, closes without dismissal and restores focus.
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if ctrl.OpenIndex() != -1 || dismissed != 1 || !trigger1.Focused() {
		t.Fatalf("Enter open=%d dismissed=%d focus=%v", ctrl.OpenIndex(), dismissed, trigger1.Focused())
	}
	if len(activatedItems) != 1 || activatedItems[0] != 1 || len(activatedPaths[0]) != 1 || activatedPaths[0][0] != 2 {
		t.Fatalf("activation = items %v paths %v, want item 1 path [2]", activatedItems, activatedPaths)
	}

	// File menu nested submenu: Down to Open Recent, Right opens submenu, Enter
	// activates the nested item path.
	if err := trigger0.Focus(); err != nil {
		t.Fatalf("trigger0.Focus file: %v", err)
	}
	commit(t, win)
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if ctrl.OpenIndex() != 0 || !elementByDebugName(t, win, "mb.main.menu[0].item[0]").Focused() {
		t.Fatalf("Enter did not open File menu: open=%d", ctrl.OpenIndex())
	}
	injectKey(t, win, 40, 0)
	injectKey(t, win, 39, 0)
	commit(t, win)
	if !debugVisibleByName(t, win, "mb.main.menu[0].submenu[1]") {
		t.Fatal("Right did not open the Open Recent submenu")
	}
	injectKey(t, win, 39, 0) // leaf in submenu: does not switch top-level
	if ctrl.OpenIndex() != 0 {
		t.Fatalf("Right on submenu leaf switched top-level menu: %d", ctrl.OpenIndex())
	}
	injectKey(t, win, 37, 0) // closes submenu, stays in File
	commit(t, win)
	if debugVisibleByName(t, win, "mb.main.menu[0].submenu[1]") || ctrl.OpenIndex() != 0 {
		t.Fatal("Left did not close only the nested submenu")
	}
	injectKey(t, win, 39, 0) // reopen submenu
	commit(t, win)
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if len(activatedItems) != 2 || activatedItems[1] != 0 ||
		len(activatedPaths[1]) != 2 || activatedPaths[1][0] != 1 || activatedPaths[1][1] != 0 {
		t.Fatalf("nested activation = items %v paths %v", activatedItems, activatedPaths)
	}
	if dismissed != 1 || !trigger0.Focused() {
		t.Fatalf("nested activation dismissed=%d focus=%v", dismissed, trigger0.Focused())
	}

	// Alt+mnemonic opens the matching enabled menu while the bar has focus;
	// disabled mnemonics do nothing.
	injectKey(t, win, 'h', 4) // Alt+H -> Help
	commit(t, win)
	if ctrl.OpenIndex() != 3 || !debugVisibleByName(t, win, "mb.main.menu[3].popup") {
		t.Fatalf("Alt+H open=%d, want Help menu", ctrl.OpenIndex())
	}
	injectKey(t, win, 27, 0)
	commit(t, win)
	injectKey(t, win, 'w', 4) // Alt+W -> disabled View: no-op
	commit(t, win)
	if ctrl.OpenIndex() != -1 {
		t.Fatalf("Alt+W opened disabled View menu: %d", ctrl.OpenIndex())
	}
	injectKey(t, win, 'v', 4) // Alt+V is not bound after AccessKey override
	commit(t, win)
	if ctrl.OpenIndex() != -1 {
		t.Fatalf("Alt+V opened a menu after AccessKey override: %d", ctrl.OpenIndex())
	}

	// Controller Open/Close/SetActive/OpenMnemonic hooks.
	if ctrl.Open(2) {
		t.Fatal("controller opened disabled View menu")
	}
	if !ctrl.Open(1) || ctrl.OpenIndex() != 1 {
		t.Fatalf("controller Open(1) failed: %d", ctrl.OpenIndex())
	}
	commit(t, win)
	if !debugVisibleByName(t, win, "mb.main.menu[1].popup") {
		t.Fatal("controller Open(1) did not show Edit popup")
	}
	ctrl.Close()
	commit(t, win)
	if ctrl.OpenIndex() != -1 {
		t.Fatalf("controller Close left openIndex=%d", ctrl.OpenIndex())
	}
	if !ctrl.SetActive(0) || ctrl.ActiveIndex() != 0 || !trigger0.Focused() {
		t.Fatalf("controller SetActive(0) active=%d focus=%v", ctrl.ActiveIndex(), trigger0.Focused())
	}
	if ctrl.SetActive(2) {
		t.Fatal("controller SetActive accepted disabled View")
	}
	if !ctrl.OpenMnemonic('f') || ctrl.OpenIndex() != 0 {
		t.Fatalf("controller OpenMnemonic('f') open=%d", ctrl.OpenIndex())
	}
	commit(t, win)
	injectKey(t, win, 27, 0)
	commit(t, win)

	// Pointer click opens the Edit menu; moving the pointer to File switches the
	// open menu on hover and clicking File commits that switched menu instead of
	// toggling it closed.
	clickElement(t, win, trigger1)
	if ctrl.OpenIndex() != 1 || !debugVisibleByName(t, win, "mb.main.menu[1].popup") {
		t.Fatalf("pointer click Edit open=%d", ctrl.OpenIndex())
	}
	clickElement(t, win, trigger0)
	if ctrl.OpenIndex() != 0 || !debugVisibleByName(t, win, "mb.main.menu[0].popup") || debugVisibleByName(t, win, "mb.main.menu[1].popup") {
		t.Fatalf("click switch open=%d editVisible=%v fileVisible=%v",
			ctrl.OpenIndex(), debugVisibleByName(t, win, "mb.main.menu[1].popup"), debugVisibleByName(t, win, "mb.main.menu[0].popup"))
	}
	// Clicking the committed open trigger closes it without dismissal.
	clickElement(t, win, trigger0)
	if ctrl.OpenIndex() != -1 || dismissed != 3 {
		t.Fatalf("click open trigger open=%d dismissed=%d", ctrl.OpenIndex(), dismissed)
	}
}

func TestMenuBarHoverOpenSwitchDisabledAndResize(t *testing.T) {
	app := newTestApp(t, 640, 360)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 360)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(8), fluent.Gap(8), fluent.AlignItems(wenyi.AlignEnd))

	var openChanges []int
	var dismissed int
	var ctrl *fluent.MenuBarController
	bar := kit.MenuBar(col,
		fluent.MenuBarItems(
			fluent.MenuBarItem{Label: "File", Items: []fluent.MenuItem{{Label: "New"}, {Label: "Exit"}}},
			fluent.MenuBarItem{Label: "Edit", Items: []fluent.MenuItem{{Label: "Copy"}, {Label: "Paste"}}},
			fluent.MenuBarItem{Label: "View", Disabled: true, Items: []fluent.MenuItem{{Label: "Zoom"}}},
			fluent.MenuBarItem{Label: "Help", Items: []fluent.MenuItem{{Label: "About"}}},
		),
		fluent.MenuBarLabel("Window menu"),
		fluent.MenuBarOnOpenChange(func(index int) { openChanges = append(openChanges, index) }),
		fluent.MenuBarOnDismissed(func() { dismissed++ }),
		fluent.MenuBarControl(func(c *fluent.MenuBarController) { ctrl = c }),
		fluent.DebugName("mb.win"),
	)
	var hoverChanges []int
	var hoverCtrl *fluent.MenuBarController
	hoverBar := kit.MenuBar(col,
		fluent.MenuBarItems(
			fluent.MenuBarItem{Label: "Hover", Items: []fluent.MenuItem{{Label: "One"}}},
			fluent.MenuBarItem{Label: "Other", Items: []fluent.MenuItem{{Label: "Two"}}},
		),
		fluent.MenuBarOpenOnHover(true),
		fluent.MenuBarOnOpenChange(func(index int) { hoverChanges = append(hoverChanges, index) }),
		fluent.MenuBarControl(func(c *fluent.MenuBarController) { hoverCtrl = c }),
		fluent.DebugName("mb.hover"),
	)
	if ctrl == nil || hoverCtrl == nil {
		t.Fatal("controllers not received")
	}
	if bar.DebugName() != "mb.win" || hoverBar.DebugName() != "mb.hover" {
		t.Fatalf("bar debug names = %q/%q", bar.DebugName(), hoverBar.DebugName())
	}
	commit(t, win)

	trigger := func(name string) *wenyi.Element { return elementByDebugName(t, win, name) }
	fileTrigger := trigger("mb.win.item[0]")
	editTrigger := trigger("mb.win.item[1]")
	viewTrigger := trigger("mb.win.item[2]")
	helpTrigger := trigger("mb.win.item[3]")

	// Open File, then hover Edit -> switch to Edit with one clean open change.
	if err := fileTrigger.Focus(); err != nil {
		t.Fatalf("fileTrigger.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 40, 0)
	commit(t, win)
	if ctrl.OpenIndex() != 0 || !debugVisibleByName(t, win, "mb.win.menu[0].popup") {
		t.Fatalf("File menu not open: %d", ctrl.OpenIndex())
	}
	editRect := layoutOf(t, editTrigger)
	if err := win.InjectPointer(wenyi.PointerMove, editRect.X+editRect.W/2, editRect.Y+editRect.H/2, 0); err != nil {
		t.Fatalf("hover Edit: %v", err)
	}
	commit(t, win)
	if ctrl.OpenIndex() != 1 || debugVisibleByName(t, win, "mb.win.menu[0].popup") ||
		!debugVisibleByName(t, win, "mb.win.menu[1].popup") {
		t.Fatalf("hover switch open=%d fileVisible=%v editVisible=%v",
			ctrl.OpenIndex(), debugVisibleByName(t, win, "mb.win.menu[0].popup"), debugVisibleByName(t, win, "mb.win.menu[1].popup"))
	}
	if !elementByDebugName(t, win, "mb.win.menu[1].item[0]").Focused() {
		t.Fatal("hover switch did not focus the Edit menu first item")
	}
	lastOpen := openChanges[len(openChanges)-1]
	if lastOpen != 1 {
		t.Fatalf("hover switch openChanges = %v, want last 1", openChanges)
	}
	// Hovering the disabled View item leaves Edit open and active.
	viewRect := layoutOf(t, viewTrigger)
	if err := win.InjectPointer(wenyi.PointerMove, viewRect.X+viewRect.W/2, viewRect.Y+viewRect.H/2, 0); err != nil {
		t.Fatalf("hover disabled View: %v", err)
	}
	commit(t, win)
	if ctrl.OpenIndex() != 1 || !debugVisibleByName(t, win, "mb.win.menu[1].popup") {
		t.Fatalf("hover disabled View changed openIndex=%d", ctrl.OpenIndex())
	}
	if ctrl.ActiveIndex() != 1 {
		t.Fatalf("hover disabled View changed activeIndex=%d, want 1", ctrl.ActiveIndex())
	}
	// Hover Help switches from Edit to Help.
	helpRect := layoutOf(t, helpTrigger)
	if err := win.InjectPointer(wenyi.PointerMove, helpRect.X+helpRect.W/2, helpRect.Y+helpRect.H/2, 0); err != nil {
		t.Fatalf("hover Help: %v", err)
	}
	commit(t, win)
	if ctrl.OpenIndex() != 3 || !debugVisibleByName(t, win, "mb.win.menu[3].popup") {
		t.Fatalf("hover Help open=%d", ctrl.OpenIndex())
	}
	// Outside click dismisses.
	dialogClickAt(t, win, 12, 340)
	if ctrl.OpenIndex() != -1 || dismissed != 1 {
		t.Fatalf("outside click open=%d dismissed=%d", ctrl.OpenIndex(), dismissed)
	}

	// OpenOnHover bar: hovering its first trigger opens the menu without click.
	hoverTrigger := trigger("mb.hover.item[0]")
	hoverRect := layoutOf(t, hoverTrigger)
	if err := win.InjectPointer(wenyi.PointerMove, hoverRect.X+hoverRect.W/2, hoverRect.Y+hoverRect.H/2, 0); err != nil {
		t.Fatalf("hover open trigger: %v", err)
	}
	commit(t, win)
	if hoverCtrl.OpenIndex() != 0 || !debugVisibleByName(t, win, "mb.hover.menu[0].popup") {
		t.Fatalf("OpenOnHover open=%d", hoverCtrl.OpenIndex())
	}
	if len(hoverChanges) == 0 || hoverChanges[len(hoverChanges)-1] != 0 {
		t.Fatalf("OpenOnHover changes = %v", hoverChanges)
	}
	injectKey(t, win, 27, 0)
	commit(t, win)
	if hoverCtrl.OpenIndex() != -1 {
		t.Fatalf("OpenOnHover Escape left open=%d", hoverCtrl.OpenIndex())
	}

	// Resize the window smaller: the right-aligned bar reflows and a menu opened
	// afterwards stays inside the new work area.
	oldHelp := layoutOf(t, helpTrigger)
	if err := app.Resize(320, 240, 320, 240, 1); err != nil {
		t.Fatalf("App.Resize smaller: %v", err)
	}
	commit(t, win)
	newHelp := layoutOf(t, helpTrigger)
	if newHelp.X >= oldHelp.X || newHelp.X+newHelp.W > 320.5 {
		t.Fatalf("bar did not reflow after resize: old=%+v new=%+v", oldHelp, newHelp)
	}
	if err := helpTrigger.Focus(); err != nil {
		t.Fatalf("helpTrigger.Focus after resize: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 40, 0)
	commit(t, win)
	if ctrl.OpenIndex() != 3 {
		t.Fatalf("Help menu did not open after resize: %d", ctrl.OpenIndex())
	}
	popup := layoutOf(t, elementByDebugName(t, win, "mb.win.menu[3].popup"))
	if popup.X < 0 || popup.Y < 0 || popup.X+popup.W > 320.5 || popup.Y+popup.H > 240.5 {
		t.Fatalf("menu popup %+v escaped the resized viewport", popup)
	}
	injectKey(t, win, 27, 0)
	commit(t, win)

	// Resize larger again: a new open uses the larger viewport and trigger layout.
	if err := app.Resize(640, 480, 640, 480, 1); err != nil {
		t.Fatalf("App.Resize larger: %v", err)
	}
	commit(t, win)
	largeHelp := layoutOf(t, helpTrigger)
	if largeHelp.X <= newHelp.X || largeHelp.X+largeHelp.W > 640.5 {
		t.Fatalf("bar did not reflow after growing: new=%+v large=%+v", newHelp, largeHelp)
	}
	if !ctrl.Open(3) {
		t.Fatal("controller Open(3) after grow failed")
	}
	commit(t, win)
	popup = layoutOf(t, elementByDebugName(t, win, "mb.win.menu[3].popup"))
	if popup.X < 0 || popup.Y < 0 || popup.X+popup.W > 640.5 || popup.Y+popup.H > 480.5 {
		t.Fatalf("menu popup %+v escaped the grown viewport", popup)
	}
	ctrl.Close()
	commit(t, win)
}
