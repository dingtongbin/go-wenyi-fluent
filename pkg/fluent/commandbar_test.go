// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestCommandBarActionsToggleMenuKeyboardAndA11y(t *testing.T) {
	app := newTestApp(t, 900, 560)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 900, 560)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var saveClicks, aboutClicks int
	var toggles []bool
	var activatedIdx []int
	var activatedPaths [][]int
	var menuActions [][]int
	var ctrl *fluent.CommandBarController
	bar := kit.CommandBar(col,
		fluent.CommandBarItems(
			fluent.CommandBarItem{ID: "save", Label: "Save", Icon: fluent.IconSave, OnClick: func() { saveClicks++ }},
			fluent.CommandBarItem{Label: "Undo", Icon: fluent.IconUndo, Disabled: true},
			fluent.CommandBarItem{Separator: true},
			fluent.CommandBarItem{Label: "Word Wrap", Toggle: true, OnClick: func() {}},
			fluent.CommandBarItem{Label: "Export", Icon: fluent.IconUpload, Items: []fluent.MenuItem{
				{Label: "PDF"},
				{Label: "PNG", Disabled: true},
				{Label: "More", Submenu: []fluent.MenuItem{{Label: "CSV"}}},
			}, OnMenuAction: func(path []int) {
				menuActions = append(menuActions, append([]int(nil), path...))
			}},
			fluent.CommandBarItem{Label: "Delete", Icon: fluent.IconDelete, Secondary: true, Disabled: true},
			fluent.CommandBarItem{Separator: true, Secondary: true},
			fluent.CommandBarItem{Label: "About", Secondary: true, OnClick: func() { aboutClicks++ }},
		),
		fluent.CommandBarLabel("Main commands"),
		fluent.CommandBarOverflowLabel("More commands"),
		fluent.Width(760),
		fluent.CommandBarOnItemActivated(func(index int, path []int) {
			activatedIdx = append(activatedIdx, index)
			if path == nil {
				activatedPaths = append(activatedPaths, nil)
			} else {
				activatedPaths = append(activatedPaths, append([]int(nil), path...))
			}
		}),
		fluent.CommandBarOnToggle(func(index int, checked bool) {
			if index != 3 {
				t.Errorf("OnToggle index = %d, want 3", index)
			}
			toggles = append(toggles, checked)
		}),
		fluent.CommandBarControl(func(c *fluent.CommandBarController) { ctrl = c }),
		fluent.DebugName("cb.main"),
	)
	if ctrl == nil {
		t.Fatal("CommandBarControl did not receive a controller")
	}
	if got := bar.DebugName(); got != "cb.main" {
		t.Fatalf("bar DebugName = %q, want cb.main", got)
	}
	if ctrl.ItemCount() != 8 || ctrl.VisibleActionCount() != 4 || ctrl.OverflowCount() != 2 {
		t.Fatalf("initial counts items=%d visible=%d overflow=%d, want 8/4/2",
			ctrl.ItemCount(), ctrl.VisibleActionCount(), ctrl.OverflowCount())
	}
	if ctrl.Width() != 760 {
		t.Fatalf("controller Width = %v, want 760", ctrl.Width())
	}
	commit(t, win)
	if info, _ := bar.A11y(); info.Role != wenyi.A11yRoleGroup || info.Name != "Main commands" {
		t.Fatalf("command bar a11y = %+v, want Group/Main commands", info)
	}
	if got := layoutOf(t, bar); got.W != 760 || got.H != 32 {
		t.Fatalf("bar layout = %+v, want width 760 height 32", got)
	}

	save := elementByDebugName(t, win, "cb.main.item[0]")
	undo := elementByDebugName(t, win, "cb.main.item[1]")
	wrap := elementByDebugName(t, win, "cb.main.item[3]")
	export := elementByDebugName(t, win, "cb.main.item[4]")
	overflow := elementByDebugName(t, win, "cb.main.overflow")
	if !save.Visible() || !undo.Visible() || !wrap.Visible() || !export.Visible() || !overflow.Visible() {
		t.Fatal("primary actions or overflow button are not visible")
	}
	if !debugVisibleByName(t, win, "cb.main.separator[2]") {
		t.Fatal("primary separator is not visible")
	}
	if menuNodeExists(t, win, "cb.main.item[5]") || menuNodeExists(t, win, "cb.main.item[7]") {
		t.Fatal("secondary actions should not create bar buttons")
	}
	if !menuNodeExists(t, win, "cb.main.item[0].icon") || !menuNodeExists(t, win, "cb.main.item[0].label") {
		t.Fatal("icon+label action content nodes are missing")
	}
	if !menuNodeExists(t, win, "cb.main.item[4].chevron") {
		t.Fatal("menu action chevron is missing")
	}
	if info, _ := save.A11y(); info.Role != wenyi.A11yRoleButton || info.Name != "Save" {
		t.Fatalf("Save a11y = %+v, want Button/Save", info)
	}
	if info, _ := undo.A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 || undo.Enabled() {
		t.Fatalf("Undo should be disabled: %+v enabled=%v", info, undo.Enabled())
	}
	if info, _ := overflow.A11y(); info.Role != wenyi.A11yRoleButton || info.Name != "More commands" {
		t.Fatalf("overflow a11y = %+v, want Button/More commands", info)
	}
	if info, _ := wrap.A11y(); info.Flags&wenyi.A11yFlagChecked != 0 || info.ValueNow != 0 {
		t.Fatalf("initial toggle state = %+v, want unchecked/0", info)
	}
	// Roving focus exposes one Tab stop at the first visible enabled action.
	if !save.Focusable() || wrap.Focusable() || export.Focusable() || overflow.Focusable() || undo.Focusable() {
		t.Fatalf("initial roving focusable = save:%v undo:%v wrap:%v export:%v overflow:%v",
			save.Focusable(), undo.Focusable(), wrap.Focusable(), export.Focusable(), overflow.Focusable())
	}

	// Arrow keys traverse visible actions, skipping disabled items and
	// separators, then include the overflow button and wrap.
	if err := save.Focus(); err != nil {
		t.Fatalf("save.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 39, 0) // Right -> Word Wrap (skips disabled Undo)
	if !wrap.Focused() || !wrap.Focusable() || save.Focusable() {
		t.Fatalf("Right did not focus Word Wrap or move roving stop")
	}
	injectKey(t, win, 39, 0) // Right -> Export
	if !export.Focused() {
		t.Fatal("Right did not focus Export")
	}
	injectKey(t, win, 39, 0) // Right -> overflow
	if !overflow.Focused() {
		t.Fatal("Right did not focus the overflow button")
	}
	injectKey(t, win, 39, 0) // wrap -> Save
	if !save.Focused() {
		t.Fatal("Right did not wrap to Save")
	}
	injectKey(t, win, 37, 0) // Left -> overflow
	if !overflow.Focused() {
		t.Fatal("Left did not wrap to the overflow button")
	}
	injectKey(t, win, 37, 0) // Left -> Export
	if !export.Focused() {
		t.Fatal("Left did not move to Export")
	}

	// Enter toggles the toggle action: Checked/ValueNow, brand background and
	// callbacks update without losing focus.
	if err := wrap.Focus(); err != nil {
		t.Fatalf("wrap.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if !ctrl.Checked(3) || len(toggles) != 1 || !toggles[0] {
		t.Fatalf("toggle state=%v toggles=%v, want true/[true]", ctrl.Checked(3), toggles)
	}
	if info, _ := wrap.A11y(); info.Flags&wenyi.A11yFlagChecked == 0 || info.ValueNow != 1 {
		t.Fatalf("checked toggle a11y = %+v, want Checked/1", info)
	}
	if got := styleColor(debugNodeByName(t, win, "cb.main.item[3]"), "background"); got != p.BrandBackground {
		t.Fatalf("checked toggle background = %+v, want %+v", got, p.BrandBackground)
	}
	if len(activatedIdx) != 1 || activatedIdx[0] != 3 || activatedPaths[0] != nil {
		t.Fatalf("toggle activation = idx %v paths %v", activatedIdx, activatedPaths)
	}
	if !wrap.Focused() {
		t.Fatal("toggle activation lost focus")
	}
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if ctrl.Checked(3) || len(toggles) != 2 || toggles[1] {
		t.Fatalf("second toggle state=%v toggles=%v, want false/[true false]", ctrl.Checked(3), toggles)
	}
	if info, _ := wrap.A11y(); info.Flags&wenyi.A11yFlagChecked != 0 || info.ValueNow != 0 {
		t.Fatalf("unchecked toggle a11y = %+v", info)
	}

	// Controller SetChecked updates visual/a11y state without callbacks.
	ctrl.SetChecked(3, true)
	commit(t, win)
	if !ctrl.Checked(3) || len(toggles) != 2 {
		t.Fatalf("SetChecked state=%v toggles=%v, want true/2", ctrl.Checked(3), toggles)
	}
	if info, _ := wrap.A11y(); info.Flags&wenyi.A11yFlagChecked == 0 {
		t.Fatalf("SetChecked did not update Checked flag: %+v", info)
	}
	ctrl.SetChecked(3, false)
	ctrl.SetChecked(1, true) // disabled/non-toggle no-op
	if ctrl.Checked(1) {
		t.Fatal("SetChecked affected a non-toggle item")
	}

	// Menu action opens an anchored nested Menu, activates a nested path,
	// restores focus and clears Expanded.
	if err := export.Focus(); err != nil {
		t.Fatalf("export.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if !debugVisibleByName(t, win, "cb.main.item[4].menu.popup") {
		t.Fatal("Enter did not open the Export menu")
	}
	if info, _ := export.A11y(); info.Flags&wenyi.A11yFlagExpanded == 0 {
		t.Fatalf("open menu action missing Expanded flag: %+v", info)
	}
	if !elementByDebugName(t, win, "cb.main.item[4].menu.item[0]").Focused() {
		t.Fatal("Export menu first item is not focused")
	}
	injectKey(t, win, 40, 0) // Down skips disabled PNG to More
	if !elementByDebugName(t, win, "cb.main.item[4].menu.item[2]").Focused() {
		t.Fatal("Down did not skip disabled PNG to More")
	}
	injectKey(t, win, 39, 0) // Right opens CSV submenu
	commit(t, win)
	if !debugVisibleByName(t, win, "cb.main.item[4].menu.submenu[2]") {
		t.Fatal("Right did not open the CSV submenu")
	}
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if debugVisibleByName(t, win, "cb.main.item[4].menu.popup") {
		t.Fatal("menu selection did not close the Export menu")
	}
	if len(menuActions) != 1 || len(menuActions[0]) != 2 || menuActions[0][0] != 2 || menuActions[0][1] != 0 {
		t.Fatalf("OnMenuAction paths = %v, want [[2 0]]", menuActions)
	}
	if len(activatedIdx) != 3 || activatedIdx[2] != 4 || len(activatedPaths[2]) != 2 ||
		activatedPaths[2][0] != 2 || activatedPaths[2][1] != 0 {
		t.Fatalf("menu activation = idx %v paths %v", activatedIdx, activatedPaths)
	}
	if info, _ := export.A11y(); info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Fatalf("Export trigger stayed Expanded: %+v", info)
	}
	if !export.Focused() {
		t.Fatal("menu selection did not restore focus to Export")
	}
	// Escape closes the menu and restores focus without a callback.
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if !debugVisibleByName(t, win, "cb.main.item[4].menu.popup") {
		t.Fatal("reopen Export menu failed")
	}
	injectKey(t, win, 27, 0)
	commit(t, win)
	if debugVisibleByName(t, win, "cb.main.item[4].menu.popup") || !export.Focused() {
		t.Fatal("Escape did not close Export menu or restore focus")
	}
	if len(activatedIdx) != 3 {
		t.Fatalf("Escape emitted activation: %v", activatedIdx)
	}

	// Overflow menu lists disabled secondary Delete, separator and About.
	if err := overflow.Focus(); err != nil {
		t.Fatalf("overflow.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if !debugVisibleByName(t, win, "cb.main.overflow-menu.popup") {
		t.Fatal("Enter did not open the overflow menu")
	}
	if info, _ := overflow.A11y(); info.Flags&wenyi.A11yFlagExpanded == 0 {
		t.Fatalf("overflow button missing Expanded flag: %+v", info)
	}
	if info, _ := elementByDebugName(t, win, "cb.main.overflow-menu.item[0]").A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Fatalf("overflow Delete item missing Disabled flag: %+v", info)
	}
	if !menuNodeExists(t, win, "cb.main.overflow-menu.separator[1]") {
		t.Fatal("overflow separator missing")
	}
	if !elementByDebugName(t, win, "cb.main.overflow-menu.item[2]").Focused() {
		t.Fatal("overflow first enabled item (About) is not focused")
	}
	injectKey(t, win, 27, 0)
	commit(t, win)
	if debugVisibleByName(t, win, "cb.main.overflow-menu.popup") || !overflow.Focused() {
		t.Fatal("Escape did not close overflow menu or restore overflow focus")
	}
	if info, _ := overflow.A11y(); info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Fatalf("overflow button stayed Expanded: %+v", info)
	}
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	injectKey(t, win, wenyi.KeyEnter, 0) // activate About
	commit(t, win)
	if aboutClicks != 1 || len(activatedIdx) != 4 || activatedIdx[3] != 7 || activatedPaths[3] != nil {
		t.Fatalf("About activation clicks=%d idx=%v paths=%v", aboutClicks, activatedIdx, activatedPaths)
	}
	if !overflow.Focused() {
		t.Fatal("overflow activation did not restore focus to overflow button")
	}
}

func TestCommandBarOverflowWidthsIconOnlyRTLAndCompact(t *testing.T) {
	app := newTestApp(t, 820, 620)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 820, 620)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var activated []int
	var activatedPaths [][]int
	var settingsMenu [][]int
	var ctrl *fluent.CommandBarController
	bar := kit.CommandBar(col,
		fluent.CommandBarItems(
			fluent.CommandBarItem{Label: "Save", Icon: fluent.IconSave},
			fluent.CommandBarItem{Label: "Open", Icon: fluent.IconOpenFile},
			fluent.CommandBarItem{Label: "Print", Icon: fluent.IconPrint},
			fluent.CommandBarItem{Label: "Share", Icon: fluent.IconShare},
			fluent.CommandBarItem{Separator: true},
			fluent.CommandBarItem{Label: "Settings", Icon: fluent.IconSettings, Secondary: true, Items: []fluent.MenuItem{
				{Label: "Appearance"},
				{Label: "Language"},
			}, OnMenuAction: func(path []int) {
				settingsMenu = append(settingsMenu, append([]int(nil), path...))
			}},
			fluent.CommandBarItem{Label: "Help", Icon: fluent.IconHelp, Secondary: true},
		),
		fluent.Width(700),
		fluent.CommandBarOnItemActivated(func(index int, path []int) {
			activated = append(activated, index)
			if path == nil {
				activatedPaths = append(activatedPaths, nil)
			} else {
				activatedPaths = append(activatedPaths, append([]int(nil), path...))
			}
		}),
		fluent.CommandBarControl(func(c *fluent.CommandBarController) { ctrl = c }),
		fluent.DebugName("cb.w"),
	)
	if ctrl == nil {
		t.Fatal("controller missing")
	}
	commit(t, win)
	if ctrl.VisibleActionCount() != 4 || ctrl.OverflowCount() != 2 {
		t.Fatalf("wide counts visible=%d overflow=%d, want 4/2", ctrl.VisibleActionCount(), ctrl.OverflowCount())
	}
	for i := 0; i < 4; i++ {
		if !debugVisibleByName(t, win, "cb.w.item["+itoaTest(i)+"]") {
			t.Fatalf("wide bar hid action %d", i)
		}
	}

	// Medium width collapses trailing primary actions into the overflow menu.
	ctrl.SetWidth(260)
	commit(t, win)
	vis := ctrl.VisibleActionCount()
	if vis <= 0 || vis >= 4 {
		t.Fatalf("medium width visible actions = %d, want partial collapse", vis)
	}
	if ctrl.OverflowCount() != 2+(4-vis) {
		t.Fatalf("medium overflow count = %d, want %d", ctrl.OverflowCount(), 2+(4-vis))
	}
	if got := layoutOf(t, bar); got.W != 260 {
		t.Fatalf("medium bar width = %v, want 260", got.W)
	}
	for i := 0; i < 4; i++ {
		wantVisible := i < vis
		if got := debugVisibleByName(t, win, "cb.w.item["+itoaTest(i)+"]"); got != wantVisible {
			t.Fatalf("medium item[%d] visible=%v, want %v", i, got, wantVisible)
		}
	}
	if !debugVisibleByName(t, win, "cb.w.overflow") {
		t.Fatal("overflow button hidden at medium width")
	}
	// Overflow menu contains collapsed primary actions then secondary actions;
	// the first collapsed primary action activates its original index.
	overflow := elementByDebugName(t, win, "cb.w.overflow")
	clickElement(t, win, overflow)
	if !debugVisibleByName(t, win, "cb.w.overflow-menu.popup") {
		t.Fatal("overflow menu did not open at medium width")
	}
	firstOverflowed := vis // index of first hidden primary action
	if !elementByDebugName(t, win, "cb.w.overflow-menu.item[0]").Focused() {
		t.Fatal("overflow menu first item is not focused")
	}
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if len(activated) != 1 || activated[0] != firstOverflowed {
		t.Fatalf("overflow first activation = %v, want %d", activated, firstOverflowed)
	}
	if !overflow.Focused() {
		t.Fatal("overflow activation did not restore overflow focus")
	}

	// Narrow width collapses every primary action; overflow menu still holds
	// secondary Settings (with its submenu) and Help.
	ctrl.SetWidth(100)
	commit(t, win)
	if ctrl.VisibleActionCount() != 0 || ctrl.OverflowCount() != 6 {
		t.Fatalf("narrow counts visible=%d overflow=%d, want 0/6", ctrl.VisibleActionCount(), ctrl.OverflowCount())
	}
	for i := 0; i < 4; i++ {
		if debugVisibleByName(t, win, "cb.w.item["+itoaTest(i)+"]") {
			t.Fatalf("narrow bar still shows action %d", i)
		}
	}
	if !overflow.Focusable() {
		t.Fatal("overflow button is not the roving focus stop at narrow width")
	}
	// Open overflow menu: items are Save, Open, Print, Share, separator,
	// Settings(submenu), Help.
	injectKey(t, win, 40, 0) // Down opens overflow menu on focused overflow button
	commit(t, win)
	if !debugVisibleByName(t, win, "cb.w.overflow-menu.popup") {
		t.Fatal("Down did not open overflow menu")
	}
	if !elementByDebugName(t, win, "cb.w.overflow-menu.item[0]").Focused() {
		t.Fatal("overflow first item Save is not focused")
	}
	// Navigate to Settings (index 5), open submenu and activate Appearance.
	injectKey(t, win, 35, 0) // End -> Help
	if !elementByDebugName(t, win, "cb.w.overflow-menu.item[6]").Focused() {
		t.Fatal("End did not focus Help in overflow menu")
	}
	injectKey(t, win, 38, 0) // Up -> Settings
	if !elementByDebugName(t, win, "cb.w.overflow-menu.item[5]").Focused() {
		t.Fatal("Up did not focus Settings in overflow menu")
	}
	injectKey(t, win, 39, 0) // Right opens Settings submenu
	commit(t, win)
	if !debugVisibleByName(t, win, "cb.w.overflow-menu.submenu[5]") {
		t.Fatal("overflow menu action submenu did not open")
	}
	injectKey(t, win, wenyi.KeyEnter, 0) // activate Appearance [0]
	commit(t, win)
	if len(activated) != 2 || activated[1] != 5 ||
		len(activatedPaths[1]) != 1 || activatedPaths[1][0] != 0 {
		t.Fatalf("overflow menu action activation idx=%v paths=%v", activated, activatedPaths)
	}
	if len(settingsMenu) != 1 || len(settingsMenu[0]) != 1 || settingsMenu[0][0] != 0 {
		t.Fatalf("OnMenuAction from overflow = %v, want [[0]]", settingsMenu)
	}
	if !overflow.Focused() {
		t.Fatal("overflow submenu activation did not restore overflow focus")
	}

	// Restoring width restores all primary actions and secondary-only overflow.
	ctrl.SetWidth(700)
	commit(t, win)
	if ctrl.VisibleActionCount() != 4 || ctrl.OverflowCount() != 2 {
		t.Fatalf("restored counts visible=%d overflow=%d, want 4/2", ctrl.VisibleActionCount(), ctrl.OverflowCount())
	}

	// A bar without secondary actions hides the overflow button until narrow,
	// and natural width (0) shows everything again.
	var plainCtrl *fluent.CommandBarController
	plain := kit.CommandBar(col,
		fluent.CommandBarItems(
			fluent.CommandBarItem{Label: "Cut", Icon: fluent.IconCut},
			fluent.CommandBarItem{Label: "Copy", Icon: fluent.IconCopy},
			fluent.CommandBarItem{Label: "Paste", Icon: fluent.IconPaste},
		),
		fluent.Width(600),
		fluent.CommandBarControl(func(c *fluent.CommandBarController) { plainCtrl = c }),
		fluent.DebugName("cb.plain"),
	)
	commit(t, win)
	if plainCtrl.OverflowCount() != 0 || plainCtrl.VisibleActionCount() != 3 {
		t.Fatalf("plain wide counts visible=%d overflow=%d", plainCtrl.VisibleActionCount(), plainCtrl.OverflowCount())
	}
	if debugVisibleByName(t, win, "cb.plain.overflow") {
		t.Fatal("plain wide bar shows an overflow button")
	}
	plainCtrl.SetWidth(120)
	commit(t, win)
	if plainCtrl.OverflowCount() == 0 || !debugVisibleByName(t, win, "cb.plain.overflow") {
		t.Fatal("plain narrow bar did not create overflow")
	}
	plainCtrl.SetWidth(0)
	commit(t, win)
	if plainCtrl.OverflowCount() != 0 || plainCtrl.VisibleActionCount() != 3 || debugVisibleByName(t, win, "cb.plain.overflow") {
		t.Fatal("plain natural width did not restore all actions")
	}
	if got := layoutOf(t, plain); got.W <= 0 {
		t.Fatalf("natural width bar layout = %+v", got)
	}

	// Icon-only mode uses square buttons without label nodes; labels remain
	// accessible names/descriptions and overflow menu labels.
	var iconCtrl *fluent.CommandBarController
	iconBar := kit.CommandBar(col,
		fluent.CommandBarItems(
			fluent.CommandBarItem{Label: "Save", Icon: fluent.IconSave},
			fluent.CommandBarItem{Label: "Share", Icon: fluent.IconShare},
			fluent.CommandBarItem{Label: "Settings", Icon: fluent.IconSettings, Secondary: true},
		),
		fluent.CommandBarIconOnly(true),
		fluent.Width(220),
		fluent.CommandBarControl(func(c *fluent.CommandBarController) { iconCtrl = c }),
		fluent.DebugName("cb.icon"),
	)
	commit(t, win)
	if iconCtrl == nil {
		t.Fatal("icon-only controller missing")
	}
	if iconBar.DebugName() != "cb.icon" {
		t.Fatalf("icon bar debug name = %q", iconBar.DebugName())
	}
	saveRect := layoutOf(t, elementByDebugName(t, win, "cb.icon.item[0]"))
	if saveRect.W != 32 || saveRect.H != 32 {
		t.Fatalf("icon-only button rect = %+v, want 32x32", saveRect)
	}
	if menuNodeExists(t, win, "cb.icon.item[0].label") {
		t.Fatal("icon-only action rendered a label node")
	}
	if info, _ := elementByDebugName(t, win, "cb.icon.item[0]").A11y(); info.Name != "Save" || info.Description != "Save" {
		t.Fatalf("icon-only Save a11y = %+v, want name/description Save", info)
	}
	clickElement(t, win, elementByDebugName(t, win, "cb.icon.overflow"))
	if !debugVisibleByName(t, win, "cb.icon.overflow-menu.item[0]") {
		t.Fatal("icon-only overflow menu missing label row")
	}
	injectKey(t, win, 27, 0)
	commit(t, win)

	// RTL reverses visual child order, packs to the right edge and inverts
	// Left/Right roving direction.
	var rtlCtrl *fluent.CommandBarController
	rtlBar := kit.CommandBar(col,
		fluent.CommandBarItems(
			fluent.CommandBarItem{Label: "Save", Icon: fluent.IconSave},
			fluent.CommandBarItem{Label: "Share", Icon: fluent.IconShare},
			fluent.CommandBarItem{Label: "Settings", Icon: fluent.IconSettings, Secondary: true},
		),
		fluent.Width(400),
		fluent.RTL(),
		fluent.CommandBarControl(func(c *fluent.CommandBarController) { rtlCtrl = c }),
		fluent.DebugName("cb.rtl"),
	)
	commit(t, win)
	if rtlCtrl == nil {
		t.Fatal("RTL controller missing")
	}
	rtlRect := layoutOf(t, rtlBar)
	rtlSave := layoutOf(t, elementByDebugName(t, win, "cb.rtl.item[0]"))
	rtlShare := layoutOf(t, elementByDebugName(t, win, "cb.rtl.item[1]"))
	rtlOverflow := layoutOf(t, elementByDebugName(t, win, "cb.rtl.overflow"))
	if !(rtlOverflow.X < rtlShare.X && rtlShare.X < rtlSave.X) {
		t.Fatalf("RTL visual order overflow=%+v share=%+v save=%+v", rtlOverflow, rtlShare, rtlSave)
	}
	if rtlSave.X+rtlSave.W > rtlRect.X+rtlRect.W-8+0.5 {
		t.Fatalf("RTL content not packed to the right edge: bar=%+v save=%+v", rtlRect, rtlSave)
	}
	if err := elementByDebugName(t, win, "cb.rtl.item[0]").Focus(); err != nil {
		t.Fatalf("RTL save.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 37, 0) // RTL Left -> next logical (Share)
	if !elementByDebugName(t, win, "cb.rtl.item[1]").Focused() {
		t.Fatal("RTL Left did not move to Share")
	}
	injectKey(t, win, 37, 0) // RTL Left -> next logical (overflow)
	if !elementByDebugName(t, win, "cb.rtl.overflow").Focused() {
		t.Fatal("RTL Left did not move to overflow")
	}
	injectKey(t, win, 39, 0) // RTL Right -> previous logical (Share)
	if !elementByDebugName(t, win, "cb.rtl.item[1]").Focused() {
		t.Fatal("RTL Right did not move back to Share")
	}

	// Compact density tightens bar metrics, heights, icon-only and overflow
	// buttons.
	compactKit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	compact := compactKit.Design().Metrics.CommandBar
	comfortable := fluent.WinUIMetrics().CommandBar
	if comfortable.PaddingH != 8 || comfortable.Gap != 4 || comfortable.SeparatorWidth != 9 || comfortable.SeparatorHeight != 20 {
		t.Fatalf("comfortable CommandBarMetrics = %+v", comfortable)
	}
	if compact.PaddingH != 6 || compact.Gap != 2 || compact.SeparatorWidth != 7 || compact.SeparatorHeight != 16 {
		t.Fatalf("compact CommandBarMetrics = %+v", compact)
	}
	if compact.PaddingH >= comfortable.PaddingH || compact.Gap >= comfortable.Gap ||
		compact.SeparatorWidth >= comfortable.SeparatorWidth || compact.SeparatorHeight >= comfortable.SeparatorHeight {
		t.Fatalf("compact CommandBarMetrics %+v not tighter than comfortable %+v", compact, comfortable)
	}
	compactBar := compactKit.CommandBar(col,
		fluent.CommandBarItems(
			fluent.CommandBarItem{Label: "Save", Icon: fluent.IconSave},
			fluent.CommandBarItem{Label: "Settings", Icon: fluent.IconSettings, Secondary: true},
		),
		fluent.Width(220),
		fluent.DebugName("cb.compact"),
	)
	commit(t, win)
	if got := layoutOf(t, compactBar); got.H != 28 {
		t.Fatalf("compact bar height = %v, want 28", got.H)
	}
	if got := layoutOf(t, elementByDebugName(t, win, "cb.compact.item[0]")).H; got != 28 {
		t.Fatalf("compact action height = %v, want 28", got)
	}
	if got := layoutOf(t, elementByDebugName(t, win, "cb.compact.overflow")); got.W != 28 || got.H != 28 {
		t.Fatalf("compact overflow rect = %+v, want 28x28", got)
	}

	// A secondary toggle action flips state from the overflow menu and renders
	// its checked state on the next open.
	var ovToggles []bool
	var toggleCtrl *fluent.CommandBarController
	toggleBar := kit.CommandBar(col,
		fluent.CommandBarItems(
			fluent.CommandBarItem{Label: "Bold", Icon: fluent.IconEdit, Toggle: true},
			fluent.CommandBarItem{Label: "Grid", Icon: fluent.IconView, Secondary: true, Toggle: true},
		),
		fluent.Width(80),
		fluent.CommandBarOnToggle(func(index int, checked bool) {
			if index != 1 {
				t.Errorf("secondary toggle index = %d, want 1", index)
			}
			ovToggles = append(ovToggles, checked)
		}),
		fluent.CommandBarControl(func(c *fluent.CommandBarController) { toggleCtrl = c }),
		fluent.DebugName("cb.toggle"),
	)
	commit(t, win)
	if toggleBar.DebugName() != "cb.toggle" || toggleCtrl == nil {
		t.Fatal("secondary toggle bar setup failed")
	}
	if toggleCtrl.Checked(1) || toggleCtrl.OverflowCount() != 2 {
		t.Fatalf("secondary toggle initial checked=%v overflow=%d", toggleCtrl.Checked(1), toggleCtrl.OverflowCount())
	}
	toggleOverflow := elementByDebugName(t, win, "cb.toggle.overflow")
	if err := toggleOverflow.Focus(); err != nil {
		t.Fatalf("toggle overflow Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 40, 0)
	commit(t, win)
	injectKey(t, win, 35, 0) // End -> Grid
	if !elementByDebugName(t, win, "cb.toggle.overflow-menu.item[1]").Focused() {
		t.Fatal("End did not focus secondary toggle Grid")
	}
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if !toggleCtrl.Checked(1) || len(ovToggles) != 1 || !ovToggles[0] {
		t.Fatalf("secondary toggle state=%v toggles=%v", toggleCtrl.Checked(1), ovToggles)
	}
	if !toggleOverflow.Focused() {
		t.Fatal("secondary toggle activation did not restore overflow focus")
	}
	injectKey(t, win, 40, 0)
	commit(t, win)
	if info, _ := elementByDebugName(t, win, "cb.toggle.overflow-menu.item[1]").A11y(); info.Flags&wenyi.A11yFlagChecked == 0 {
		t.Fatalf("reopened overflow toggle missing Checked flag: %+v", info)
	}
	injectKey(t, win, 27, 0)
	commit(t, win)

	// Registry props value and pointer create valid command bar roots.
	reg, err := app.CreateComponent("fluent.commandbar", col, fluent.CommandBarProps{
		Items:     []fluent.CommandBarItem{{Label: "Reg", Icon: fluent.IconAdd}},
		Width:     200,
		DebugName: "reg.commandbar",
	})
	if err != nil || reg == nil || !reg.Valid() || reg.DebugName() != "reg.commandbar" {
		t.Fatalf("registry commandbar err=%v el=%v", err, reg)
	}
	regPtr, err := app.CreateComponent("fluent.commandbar", col, &fluent.CommandBarProps{
		Items:     []fluent.CommandBarItem{{Label: "Ptr", Toggle: true, Checked: true}},
		DebugName: "reg.commandbar.ptr",
	})
	if err != nil || regPtr == nil || !regPtr.Valid() {
		t.Fatalf("registry pointer commandbar err=%v el=%v", err, regPtr)
	}
}
