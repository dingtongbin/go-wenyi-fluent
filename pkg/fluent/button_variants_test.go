// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func debugNodeByName(t *testing.T, win *wenyi.Window, name string) map[string]any {
	t.Helper()
	tree := readTree(t, win)
	for _, node := range tree.Nodes {
		if dn, _ := node["debug_name"].(string); dn == name {
			return node
		}
	}
	t.Fatalf("debug node %q not found", name)
	return nil
}

func debugTextColor(t *testing.T, win *wenyi.Window, name string) wenyi.Color {
	t.Helper()
	return nodeTextColor(debugNodeByName(t, win, name))
}

func movePointerAway(t *testing.T, win *wenyi.Window) {
	t.Helper()
	if err := win.InjectPointer(wenyi.PointerMove, 1, 1, 0); err != nil {
		t.Fatalf("pointer move away: %v", err)
	}
	commit(t, win)
}

func TestToggleButtonStatesControllerAndA11y(t *testing.T) {
	app := newTestApp(t, 760, 680)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 680)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var changes []bool
	var states [][2]bool
	var clicks int
	var ctrl *fluent.ToggleButtonController
	toggle := kit.ToggleButton(col, "Bold", fluent.Icon(fluent.IconCheckmark),
		fluent.OnChange(func(v bool) { changes = append(changes, v) }),
		fluent.OnToggleStateChange(func(checked, indeterminate bool) {
			states = append(states, [2]bool{checked, indeterminate})
		}),
		fluent.OnClick(func(*wenyi.Element) { clicks++ }),
		fluent.ToggleButtonControl(func(c *fluent.ToggleButtonController) { ctrl = c }),
		fluent.DebugName("tb.bold"))
	if ctrl == nil {
		t.Fatalf("ToggleButtonControl controller missing")
	}
	commit(t, win)
	if r := layoutOf(t, toggle); r.H != 32 {
		t.Errorf("toggle height = %v, want 32", r.H)
	}
	for _, name := range []string{"tb.bold.content", "tb.bold.icon", "tb.bold.label", "tb.bold.focusring.outer"} {
		if !hasDebugName(t, win, name) {
			t.Errorf("toggle missing debug child %q", name)
		}
	}
	if ctrl.Checked() || ctrl.Indeterminate() {
		t.Errorf("initial toggle state = checked %v indeterminate %v, want false/false", ctrl.Checked(), ctrl.Indeterminate())
	}
	info, err := toggle.A11y()
	if err != nil || info.Role != wenyi.A11yRoleButton || info.Name != "Bold" ||
		info.Flags&wenyi.A11yFlagChecked != 0 || info.ValueNow != 0 {
		t.Errorf("initial toggle a11y = %+v err=%v, want Button/Bold/unchecked/value 0", info, err)
	}
	if got := debugTextColor(t, win, "tb.bold.label"); got != p.Foreground1 {
		t.Errorf("unchecked label color = %+v, want Foreground1 %+v", got, p.Foreground1)
	}
	img := capture(t, win)
	r := layoutOf(t, toggle)
	if got := img.at(int(r.X+4), int(r.Y+r.H/2)); !colorNear(got, p.Background1, 3) {
		t.Errorf("unchecked background = %+v, want Background1 %+v", got, p.Background1)
	}

	// Pointer click toggles checked, updates colors and emits callbacks once.
	clickElement(t, win, toggle)
	movePointerAway(t, win)
	if err := app.Frame(0.25); err != nil {
		t.Fatalf("Frame settle toggle hover: %v", err)
	}
	commit(t, win)
	if len(changes) != 1 || !changes[0] || len(states) != 1 || states[0] != [2]bool{true, false} {
		t.Fatalf("click toggle callbacks changes=%v states=%v, want [true]/[true false]", changes, states)
	}
	if clicks != 1 {
		t.Errorf("toggle OnClick = %d, want 1", clicks)
	}
	if !ctrl.Checked() || ctrl.Indeterminate() {
		t.Errorf("after click controller = %v/%v, want true/false", ctrl.Checked(), ctrl.Indeterminate())
	}
	info, _ = toggle.A11y()
	if info.Flags&wenyi.A11yFlagChecked == 0 || info.ValueNow != 1 {
		t.Errorf("checked a11y = %+v, want Checked flag and value 1", info)
	}
	if got := debugTextColor(t, win, "tb.bold.label"); got != p.ForegroundOnBrand {
		t.Errorf("checked label color = %+v, want ForegroundOnBrand %+v", got, p.ForegroundOnBrand)
	}
	img = capture(t, win)
	if got := img.at(int(r.X+4), int(r.Y+r.H/2)); !colorNear(got, p.BrandBackground, 3) {
		t.Errorf("checked background = %+v, want BrandBackground %+v", got, p.BrandBackground)
	}
	// Toggle again returns to unchecked.
	clickElement(t, win, toggle)
	movePointerAway(t, win)
	if len(changes) != 2 || changes[1] || len(states) != 2 || states[1] != [2]bool{false, false} {
		t.Errorf("second click callbacks changes=%v states=%v, want trailing false/[false false]", changes, states)
	}

	// Keyboard Enter/Space activation and focus-visible.
	if err := toggle.Focus(); err != nil {
		t.Fatalf("focus toggle: %v", err)
	}
	commit(t, win)
	if !toggle.FocusVisible() {
		t.Errorf("focused toggle not focus-visible")
	}
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("Enter: %v", err)
	}
	commit(t, win)
	if !ctrl.Checked() || len(changes) != 3 || !changes[2] {
		t.Errorf("Enter toggle checked=%v changes=%v, want true/trailing true", ctrl.Checked(), changes)
	}
	if err := win.InjectKey(wenyi.KeyDown, 32, 0); err != nil { // Space
		t.Fatalf("Space: %v", err)
	}
	commit(t, win)
	if ctrl.Checked() || len(changes) != 4 || changes[3] {
		t.Errorf("Space toggle checked=%v changes=%v, want false/trailing false", ctrl.Checked(), changes)
	}

	// Controller indeterminate state uses tinted brand colors and value 0.5.
	movePointerAway(t, win)
	ctrl.SetIndeterminate(true)
	if ctrl.Checked() || !ctrl.Indeterminate() {
		t.Fatalf("controller indeterminate = %v/%v, want false/true", ctrl.Checked(), ctrl.Indeterminate())
	}
	info, _ = toggle.A11y()
	if info.Flags&wenyi.A11yFlagChecked != 0 || info.ValueNow != 0.5 {
		t.Errorf("indeterminate a11y = %+v, want unchecked flag and value 0.5", info)
	}
	if got := debugTextColor(t, win, "tb.bold.label"); got != p.BrandForeground2 {
		t.Errorf("indeterminate label color = %+v, want BrandForeground2 %+v", got, p.BrandForeground2)
	}
	img = capture(t, win)
	if got := img.at(int(r.X+4), int(r.Y+r.H/2)); !colorNear(got, p.BrandBackground2, 3) {
		t.Errorf("indeterminate background = %+v, want BrandBackground2 %+v", got, p.BrandBackground2)
	}
	if len(changes) != 5 || changes[4] || len(states) != 5 || states[4] != [2]bool{false, true} {
		t.Errorf("controller indeterminate callbacks changes=%v states=%v", changes, states)
	}
	ctrl.SetIndeterminate(false)
	ctrl.SetChecked(true)
	ctrl.Toggle()
	if ctrl.Checked() || ctrl.Indeterminate() {
		t.Errorf("controller two-state toggle = %v/%v, want false/false", ctrl.Checked(), ctrl.Indeterminate())
	}
	ctrl.SetState(false, true)
	ctrl.Toggle()
	if !ctrl.Checked() || ctrl.Indeterminate() {
		t.Errorf("two-state toggle from indeterminate = %v/%v, want true/false", ctrl.Checked(), ctrl.Indeterminate())
	}

	// Three-state cycling: unchecked -> checked -> indeterminate -> unchecked.
	var triChanges [][2]bool
	tri := kit.ToggleButton(col, "Tri-state", fluent.Checked(false), fluent.ToggleButtonThreeState(),
		fluent.OnToggleStateChange(func(checked, indeterminate bool) {
			triChanges = append(triChanges, [2]bool{checked, indeterminate})
		}),
		fluent.DebugName("tb.tri"))
	commit(t, win)
	clickElement(t, win, tri)
	clickElement(t, win, tri)
	clickElement(t, win, tri)
	wantTri := [][2]bool{{true, false}, {false, true}, {false, false}}
	if len(triChanges) != len(wantTri) {
		t.Fatalf("three-state changes = %v, want %v", triChanges, wantTri)
	}
	for i := range wantTri {
		if triChanges[i] != wantTri[i] {
			t.Errorf("three-state change[%d] = %v, want %v", i, triChanges[i], wantTri[i])
		}
	}

	// Initial indeterminate and primary/secondary checked appearance colors.
	ind := kit.ToggleButton(col, "Partial", fluent.Indeterminate(), fluent.DebugName("tb.ind"))
	primaryUnchecked := kit.ToggleButton(col, "Primary off", fluent.ButtonPrimary, fluent.DebugName("tb.primary.off"))
	primaryChecked := kit.ToggleButton(col, "Primary on", fluent.ButtonPrimary, fluent.Checked(true), fluent.DebugName("tb.primary.on"))
	commit(t, win)
	if info, _ := ind.A11y(); info.ValueNow != 0.5 {
		t.Errorf("initial indeterminate a11y value = %v, want 0.5", info.ValueNow)
	}
	img = capture(t, win)
	pr := layoutOf(t, primaryUnchecked)
	if got := img.at(int(pr.X+4), int(pr.Y+pr.H/2)); !colorNear(got, p.BrandBackground, 3) {
		t.Errorf("primary unchecked background = %+v, want BrandBackground %+v", got, p.BrandBackground)
	}
	pc := layoutOf(t, primaryChecked)
	if got := img.at(int(pc.X+4), int(pc.Y+pc.H/2)); !colorNear(got, p.BrandBackgroundPressed, 3) {
		t.Errorf("primary checked background = %+v, want BrandBackgroundPressed %+v", got, p.BrandBackgroundPressed)
	}
}

func TestMenuButtonPointerKeyboardMenuAndDisabled(t *testing.T) {
	app := newTestApp(t, 760, 560)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 560)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	items := []fluent.ContextMenuItem{{Label: "Open"}, {Label: "Save"}, {Label: "Delete"}}
	var activated []int64
	var dismissed int
	var clicks int
	menuBtn := kit.MenuButton(col, "File", fluent.Icon(fluent.IconDocument),
		fluent.ContextMenuItems(items...),
		fluent.ContextMenuOnItemActivated(func(index int64) { activated = append(activated, index) }),
		fluent.ContextMenuOnDismissed(func() { dismissed++ }),
		fluent.OnClick(func(*wenyi.Element) { clicks++ }),
		fluent.DebugName("mb.file"))
	commit(t, win)
	if r := layoutOf(t, menuBtn); r.H != 32 {
		t.Errorf("menu button height = %v, want 32", r.H)
	}
	for _, name := range []string{"mb.file.content", "mb.file.label", "mb.file.icon", "mb.file.chevron", "mb.file.menu"} {
		if !hasDebugName(t, win, name) {
			t.Errorf("menu button missing debug child %q", name)
		}
	}
	info, err := menuBtn.A11y()
	if err != nil || info.Role != wenyi.A11yRoleButton || info.Name != "File" || info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Errorf("menu button a11y = %+v err=%v, want Button/File/collapsed", info, err)
	}
	menu := elementByDebugName(t, win, "mb.file.menu")
	if menu.Open() || menu.ItemCount() != 3 {
		t.Fatalf("initial menu open=%v items=%d, want false/3", menu.Open(), menu.ItemCount())
	}

	// Pointer activation opens the anchored menu and sets the Expanded flag.
	clickElement(t, win, menuBtn)
	if !menu.Open() {
		t.Fatalf("click menu button did not open menu")
	}
	if clicks != 1 {
		t.Errorf("menu button OnClick = %d, want 1", clicks)
	}
	if info, _ := menuBtn.A11y(); info.Flags&wenyi.A11yFlagExpanded == 0 {
		t.Errorf("open menu button a11y flags = %#x, want Expanded", info.Flags)
	}
	if mr := layoutOf(t, menu); mr.H > 0 {
		br := layoutOf(t, menuBtn)
		if mr.X < br.X-1 || mr.Y < br.Y+br.H-1 {
			t.Errorf("menu anchored at %+v, want below button %+v", mr, br)
		}
	}
	if err := win.InjectKey(wenyi.KeyDown, 35, 0); err != nil { // End
		t.Fatalf("End: %v", err)
	}
	if got := menu.SelectedIndex(); got != 2 {
		t.Fatalf("End selected index = %d, want 2", got)
	}
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("Enter: %v", err)
	}
	commit(t, win)
	if menu.Open() {
		t.Errorf("menu still open after item activation")
	}
	if len(activated) != 1 || activated[0] != 2 || dismissed != 0 {
		t.Errorf("item activation activated=%v dismissed=%d, want [2]/0", activated, dismissed)
	}
	if info, _ := menuBtn.A11y(); info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Errorf("Expanded flag not cleared after item activation")
	}

	// Keyboard Enter opens, Escape dismisses with OnDismissed once.
	if err := menuBtn.Focus(); err != nil {
		t.Fatalf("focus menu button: %v", err)
	}
	commit(t, win)
	if !menuBtn.FocusVisible() {
		t.Errorf("menu button not focus-visible")
	}
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("Enter open: %v", err)
	}
	commit(t, win)
	if !menu.Open() {
		t.Fatalf("Enter did not open menu")
	}
	if err := win.InjectKey(wenyi.KeyDown, 27, 0); err != nil { // Escape
		t.Fatalf("Escape: %v", err)
	}
	commit(t, win)
	if menu.Open() || dismissed != 1 {
		t.Errorf("Escape dismiss open=%v dismissed=%d, want false/1", menu.Open(), dismissed)
	}
	if info, _ := menuBtn.A11y(); info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Errorf("Expanded flag not cleared after Escape")
	}

	// Down key opens without firing OnClick; second activation closes.
	if err := menuBtn.Focus(); err != nil {
		t.Fatalf("focus menu button 2: %v", err)
	}
	commit(t, win)
	if err := win.InjectKey(wenyi.KeyDown, 40, 0); err != nil { // Down
		t.Fatalf("Down: %v", err)
	}
	commit(t, win)
	if !menu.Open() {
		t.Fatalf("Down did not open menu")
	}
	if clicks != 2 {
		t.Errorf("Down key OnClick = %d, want 2 (only Enter)", clicks)
	}
	if err := win.InjectKey(wenyi.KeyDown, 27, 0); err != nil {
		t.Fatalf("Escape 2: %v", err)
	}
	commit(t, win)
	if dismissed != 2 {
		t.Errorf("second Escape dismissed = %d, want 2", dismissed)
	}

	// Disabled menu button ignores pointer/keyboard and reports disabled.
	var disabledClicks int
	disabled := kit.MenuButton(col, "Locked", fluent.Disabled(),
		fluent.ContextMenuItems(items...),
		fluent.OnClick(func(*wenyi.Element) { disabledClicks++ }),
		fluent.DebugName("mb.dis"))
	commit(t, win)
	clickElement(t, win, disabled)
	if err := disabled.Focus(); err == nil {
		_ = win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0)
		_ = win.InjectKey(wenyi.KeyDown, 40, 0)
		commit(t, win)
	}
	disMenu := elementByDebugName(t, win, "mb.dis.menu")
	if disMenu.Open() || disabledClicks != 0 {
		t.Errorf("disabled menu button opened=%v clicks=%d, want false/0", disMenu.Open(), disabledClicks)
	}
	if info, _ := disabled.A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Errorf("disabled menu button a11y flags = %#x, want disabled", info.Flags)
	}
}

func TestSplitButtonActionMenuKeyboardDisabled(t *testing.T) {
	app := newTestApp(t, 760, 560)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 560)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	items := []fluent.ContextMenuItem{{Label: "Save"}, {Label: "Save as"}, {Label: "Discard"}}
	var clicks int
	var activated []int64
	var dismissed int
	split := kit.SplitButton(col, "Send", fluent.Icon(fluent.IconSend),
		fluent.Width(220), fluent.SplitButtonMenuLabel("Send options"),
		fluent.ContextMenuItems(items...),
		fluent.ContextMenuOnItemActivated(func(index int64) { activated = append(activated, index) }),
		fluent.ContextMenuOnDismissed(func() { dismissed++ }),
		fluent.OnClick(func(*wenyi.Element) { clicks++ }),
		fluent.DebugName("sb.send"))
	commit(t, win)
	if r := layoutOf(t, split); r.W != 220 || r.H != 32 {
		t.Errorf("split root layout = %+v, want 220x32", r)
	}
	action := elementByDebugName(t, win, "sb.send.action")
	chevron := elementByDebugName(t, win, "sb.send.chevron")
	ar := layoutOf(t, action)
	cr := layoutOf(t, chevron)
	if ar.H != 32 || cr.H != 32 || cr.W != 32 {
		t.Errorf("split parts action=%+v chevron=%+v, want heights 32 and chevron 32x32", ar, cr)
	}
	if ar.W != 187 {
		t.Errorf("split action width = %v, want 187 (220 - 1 - 32)", ar.W)
	}
	if gap := cr.X - (ar.X + ar.W); gap != 1 {
		t.Errorf("split gap = %v, want 1", gap)
	}
	for _, name := range []string{"sb.send.action.content", "sb.send.action.label", "sb.send.action.icon", "sb.send.chevron.icon", "sb.send.menu"} {
		if !hasDebugName(t, win, name) {
			t.Errorf("split button missing debug child %q", name)
		}
	}
	if info, err := split.A11y(); err != nil || info.Role != wenyi.A11yRoleGroup || info.Name != "Send" {
		t.Errorf("split root a11y = %+v err=%v, want Group/Send", info, err)
	}
	if info, _ := action.A11y(); info.Role != wenyi.A11yRoleButton || info.Name != "Send" {
		t.Errorf("split action a11y = %+v, want Button/Send", info)
	}
	if info, _ := chevron.A11y(); info.Role != wenyi.A11yRoleButton || info.Name != "Send options" {
		t.Errorf("split chevron a11y = %+v, want Button/Send options", info)
	}
	menu := elementByDebugName(t, win, "sb.send.menu")
	if menu.Open() || menu.ItemCount() != 3 {
		t.Fatalf("split menu initial open=%v items=%d, want false/3", menu.Open(), menu.ItemCount())
	}

	// Primary action click does not open the menu.
	clickElement(t, win, action)
	if clicks != 1 || menu.Open() {
		t.Errorf("action click clicks=%d menuOpen=%v, want 1/false", clicks, menu.Open())
	}
	// Chevron click opens the menu anchored below the root.
	clickElement(t, win, chevron)
	if !menu.Open() {
		t.Fatalf("chevron click did not open menu")
	}
	if info, _ := chevron.A11y(); info.Flags&wenyi.A11yFlagExpanded == 0 {
		t.Errorf("split chevron expanded flag not set while open")
	}
	if mr := layoutOf(t, menu); mr.H > 0 {
		sr := layoutOf(t, split)
		if mr.X < sr.X-1 || mr.Y < sr.Y+sr.H-1 {
			t.Errorf("split menu anchored at %+v, want below root %+v", mr, sr)
		}
	}
	if err := win.InjectKey(wenyi.KeyDown, 35, 0); err != nil { // End
		t.Fatalf("End: %v", err)
	}
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("Enter: %v", err)
	}
	commit(t, win)
	if menu.Open() || len(activated) != 1 || activated[0] != 2 || dismissed != 0 {
		t.Errorf("split item activation open=%v activated=%v dismissed=%d, want closed/[2]/0", menu.Open(), activated, dismissed)
	}
	if info, _ := chevron.A11y(); info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Errorf("split chevron expanded flag not cleared after activation")
	}

	// Keyboard: action Enter clicks; chevron Enter opens; Escape dismisses.
	if err := action.Focus(); err != nil {
		t.Fatalf("focus action: %v", err)
	}
	commit(t, win)
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("action Enter: %v", err)
	}
	commit(t, win)
	if clicks != 2 || menu.Open() {
		t.Errorf("action Enter clicks=%d menuOpen=%v, want 2/false", clicks, menu.Open())
	}
	if err := chevron.Focus(); err != nil {
		t.Fatalf("focus chevron: %v", err)
	}
	commit(t, win)
	if !chevron.FocusVisible() {
		t.Errorf("chevron not focus-visible")
	}
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("chevron Enter: %v", err)
	}
	commit(t, win)
	if !menu.Open() {
		t.Fatalf("chevron Enter did not open menu")
	}
	if err := win.InjectKey(wenyi.KeyDown, 27, 0); err != nil {
		t.Fatalf("Escape: %v", err)
	}
	commit(t, win)
	if menu.Open() || dismissed != 1 {
		t.Errorf("Escape open=%v dismissed=%d, want false/1", menu.Open(), dismissed)
	}
	// Down on the chevron opens the menu.
	if err := chevron.Focus(); err != nil {
		t.Fatalf("focus chevron 2: %v", err)
	}
	commit(t, win)
	if err := win.InjectKey(wenyi.KeyDown, 40, 0); err != nil {
		t.Fatalf("Down: %v", err)
	}
	commit(t, win)
	if !menu.Open() {
		t.Fatalf("Down on chevron did not open menu")
	}
	if err := win.InjectKey(wenyi.KeyDown, 27, 0); err != nil {
		t.Fatalf("Escape 2: %v", err)
	}
	commit(t, win)
	if dismissed != 2 {
		t.Errorf("second Escape dismissed = %d, want 2", dismissed)
	}

	// Disabled split button blocks action and menu.
	var disClicks int
	disabled := kit.SplitButton(col, "Locked", fluent.Disabled(),
		fluent.ContextMenuItems(items...),
		fluent.OnClick(func(*wenyi.Element) { disClicks++ }),
		fluent.DebugName("sb.dis"))
	commit(t, win)
	if info, _ := disabled.A11y(); info.Role != wenyi.A11yRoleGroup || info.Name != "Locked" {
		t.Errorf("disabled split root a11y = %+v, want Group/Locked", info)
	}
	disAction := elementByDebugName(t, win, "sb.dis.action")
	disChevron := elementByDebugName(t, win, "sb.dis.chevron")
	clickElement(t, win, disAction)
	clickElement(t, win, disChevron)
	if err := disChevron.Focus(); err == nil {
		_ = win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0)
		_ = win.InjectKey(wenyi.KeyDown, 40, 0)
		commit(t, win)
	}
	disMenu := elementByDebugName(t, win, "sb.dis.menu")
	if disClicks != 0 || disMenu.Open() {
		t.Errorf("disabled split clicks=%d menuOpen=%v, want 0/false", disClicks, disMenu.Open())
	}
	for _, el := range []*wenyi.Element{disAction, disChevron} {
		if info, _ := el.A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 {
			t.Errorf("disabled split part %q flags=%#x, want disabled", el.DebugName(), info.Flags)
		}
	}
}

func TestCompoundButtonAndHyperlinkButton(t *testing.T) {
	app := newTestApp(t, 760, 620)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 620)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var compoundClicks int
	compound := kit.CompoundButton(col, "Save changes", "Keep your edits in the cloud",
		fluent.Icon(fluent.IconSave),
		fluent.OnClick(func(*wenyi.Element) { compoundClicks++ }),
		fluent.DebugName("cb.save"))
	commit(t, win)
	if r := layoutOf(t, compound); r.H != 56 {
		t.Errorf("compound height = %v, want 56", r.H)
	}
	for _, name := range []string{"cb.save.content", "cb.save.text", "cb.save.label", "cb.save.secondary", "cb.save.icon", "cb.save.focusring.outer"} {
		if !hasDebugName(t, win, name) {
			t.Errorf("compound missing debug child %q", name)
		}
	}
	labelRect := layoutOf(t, elementByDebugName(t, win, "cb.save.label"))
	secondaryRect := layoutOf(t, elementByDebugName(t, win, "cb.save.secondary"))
	iconRect := layoutOf(t, elementByDebugName(t, win, "cb.save.icon"))
	if !(labelRect.Y < secondaryRect.Y) {
		t.Errorf("compound label Y %v not above secondary Y %v", labelRect.Y, secondaryRect.Y)
	}
	if !(iconRect.X < labelRect.X) {
		t.Errorf("compound icon X %v not left of label X %v", iconRect.X, labelRect.X)
	}
	if got := debugTextColor(t, win, "cb.save.label"); got != p.Foreground1 {
		t.Errorf("compound label color = %+v, want Foreground1", got)
	}
	if got := debugTextColor(t, win, "cb.save.secondary"); got != p.Foreground2 {
		t.Errorf("compound secondary color = %+v, want Foreground2", got)
	}
	if info, err := compound.A11y(); err != nil || info.Role != wenyi.A11yRoleButton ||
		info.Name != "Save changes" || info.Description != "Keep your edits in the cloud" {
		t.Errorf("compound a11y = %+v err=%v, want Button/Save changes/description", info, err)
	}
	clickElement(t, win, compound)
	if compoundClicks != 1 {
		t.Errorf("compound click = %d, want 1", compoundClicks)
	}
	if err := compound.Focus(); err != nil {
		t.Fatalf("focus compound: %v", err)
	}
	commit(t, win)
	if !compound.FocusVisible() {
		t.Errorf("compound not focus-visible")
	}
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("compound Enter: %v", err)
	}
	commit(t, win)
	if err := win.InjectKey(wenyi.KeyDown, 32, 0); err != nil {
		t.Fatalf("compound Space: %v", err)
	}
	commit(t, win)
	if compoundClicks != 3 {
		t.Errorf("compound keyboard clicks = %d, want 3", compoundClicks)
	}

	// Primary compound uses on-brand ink; disabled uses disabled ink and blocks activation.
	var primaryClicks int
	primary := kit.CompoundButton(col, "Primary", "Brand surface", fluent.ButtonPrimary,
		fluent.OnClick(func(*wenyi.Element) { primaryClicks++ }), fluent.DebugName("cb.primary"))
	disabled := kit.CompoundButton(col, "Disabled", "No edits", fluent.Disabled(),
		fluent.OnClick(func(*wenyi.Element) { primaryClicks++ }), fluent.DebugName("cb.dis"))
	commit(t, win)
	if got := debugTextColor(t, win, "cb.primary.secondary"); got != p.ForegroundOnBrand {
		t.Errorf("primary compound secondary color = %+v, want ForegroundOnBrand", got)
	}
	img := capture(t, win)
	pr := layoutOf(t, primary)
	if got := img.at(int(pr.X+4), int(pr.Y+pr.H/2)); !colorNear(got, p.BrandBackground, 3) {
		t.Errorf("primary compound background = %+v, want BrandBackground", got)
	}
	if got := debugTextColor(t, win, "cb.dis.label"); got != p.ForegroundDisabled {
		t.Errorf("disabled compound label color = %+v, want ForegroundDisabled", got)
	}
	if got := debugTextColor(t, win, "cb.dis.secondary"); got != p.ForegroundDisabled {
		t.Errorf("disabled compound secondary color = %+v, want ForegroundDisabled", got)
	}
	clickElement(t, win, disabled)
	if primaryClicks != 0 {
		t.Errorf("disabled compound click fired callbacks")
	}
	if info, _ := disabled.A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Errorf("disabled compound flags = %#x, want disabled", info.Flags)
	}

	// HyperlinkButton: transparent brand link colors, hover/pressed states,
	// keyboard activation and disabled state.
	var linkClicks int
	link := kit.HyperlinkButton(col, "Learn more", fluent.Icon(fluent.IconLink),
		fluent.OnClick(func(*wenyi.Element) { linkClicks++ }), fluent.DebugName("hb.learn"))
	disabledLink := kit.HyperlinkButton(col, "Disabled link", fluent.Disabled(),
		fluent.OnClick(func(*wenyi.Element) { linkClicks++ }), fluent.DebugName("hb.dis"))
	commit(t, win)
	if r := layoutOf(t, link); r.H != 32 {
		t.Errorf("hyperlink height = %v, want 32", r.H)
	}
	if info, err := link.A11y(); err != nil || info.Role != wenyi.A11yRoleButton || info.Name != "Learn more" {
		t.Errorf("hyperlink a11y = %+v err=%v, want Button/Learn more", info, err)
	}
	if got := debugTextColor(t, win, "hb.learn.label"); got != p.ForegroundLink {
		t.Errorf("hyperlink rest color = %+v, want ForegroundLink %+v", got, p.ForegroundLink)
	}
	// Transparent fill shows the page background.
	img = capture(t, win)
	lr := layoutOf(t, link)
	if got := img.at(int(lr.X+4), int(lr.Y+lr.H/2)); !colorNear(got, p.Background2, 3) {
		t.Errorf("hyperlink background = %+v, want transparent over Background2", got)
	}
	clickElement(t, win, link)
	if linkClicks != 1 {
		t.Errorf("hyperlink click = %d, want 1", linkClicks)
	}
	if err := link.Focus(); err != nil {
		t.Fatalf("focus hyperlink: %v", err)
	}
	commit(t, win)
	if !link.FocusVisible() {
		t.Errorf("hyperlink not focus-visible")
	}
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("hyperlink Enter: %v", err)
	}
	commit(t, win)
	if err := win.InjectKey(wenyi.KeyDown, 32, 0); err != nil {
		t.Fatalf("hyperlink Space: %v", err)
	}
	commit(t, win)
	if linkClicks != 3 {
		t.Errorf("hyperlink keyboard clicks = %d, want 3", linkClicks)
	}
	// Hover and pressed colors follow the link palette.
	lr = layoutOf(t, link)
	if err := win.InjectPointer(wenyi.PointerMove, lr.X+lr.W/2, lr.Y+lr.H/2, 0); err != nil {
		t.Fatalf("pointer move: %v", err)
	}
	commit(t, win)
	if got := debugTextColor(t, win, "hb.learn.label"); got != p.ForegroundLinkHover {
		t.Errorf("hyperlink hover color = %+v, want ForegroundLinkHover %+v", got, p.ForegroundLinkHover)
	}
	if err := win.InjectPointer(wenyi.PointerDown, lr.X+lr.W/2, lr.Y+lr.H/2, 1); err != nil {
		t.Fatalf("pointer down: %v", err)
	}
	commit(t, win)
	if got := debugTextColor(t, win, "hb.learn.label"); got != p.ForegroundLinkPressed {
		t.Errorf("hyperlink pressed color = %+v, want ForegroundLinkPressed %+v", got, p.ForegroundLinkPressed)
	}
	if err := win.InjectPointer(wenyi.PointerUp, lr.X+lr.W/2, lr.Y+lr.H/2, 1); err != nil {
		t.Fatalf("pointer up: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerLeave, lr.X+lr.W/2, lr.Y+lr.H/2, 0); err != nil {
		t.Fatalf("pointer leave: %v", err)
	}
	commit(t, win)
	if got := debugTextColor(t, win, "hb.dis.label"); got != p.ForegroundDisabled {
		t.Errorf("disabled hyperlink color = %+v, want ForegroundDisabled", got)
	}
	before := linkClicks
	clickElement(t, win, disabledLink)
	if linkClicks != before {
		t.Errorf("disabled hyperlink click fired callback")
	}
	if info, _ := disabledLink.A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Errorf("disabled hyperlink flags = %#x, want disabled", info.Flags)
	}
}

func TestButtonVariantsCompactLoadingFocusAndRegistry(t *testing.T) {
	app := newTestApp(t, 760, 680)
	kit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 680)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))

	toggleSmall := kit.ToggleButton(col, "Small", fluent.SizeSmall, fluent.DebugName("c.toggle.small"))
	toggleMedium := kit.ToggleButton(col, "Medium", fluent.DebugName("c.toggle.medium"))
	menuMedium := kit.MenuButton(col, "Menu", fluent.ContextMenuItems(fluent.ContextMenuItem{Label: "One"}),
		fluent.DebugName("c.menu.medium"))
	splitMedium := kit.SplitButton(col, "Split", fluent.Width(180),
		fluent.ContextMenuItems(fluent.ContextMenuItem{Label: "One"}), fluent.DebugName("c.split.medium"))
	compoundMedium := kit.CompoundButton(col, "Compound", "Secondary", fluent.DebugName("c.compound.medium"))
	linkSmall := kit.HyperlinkButton(col, "Small link", fluent.SizeSmall, fluent.DebugName("c.link.small"))
	linkMedium := kit.HyperlinkButton(col, "Medium link", fluent.DebugName("c.link.medium"))
	kit.MenuButton(col, "Primary menu", fluent.ButtonPrimary,
		fluent.ContextMenuItems(fluent.ContextMenuItem{Label: "One"}), fluent.DebugName("c.menu.primary"))
	kit.SplitButton(col, "Primary split", fluent.ButtonPrimary,
		fluent.ContextMenuItems(fluent.ContextMenuItem{Label: "One"}), fluent.DebugName("c.split.primary"))
	commit(t, win)
	for _, tc := range []struct {
		el   *wenyi.Element
		want float32
	}{
		{toggleSmall, 24},
		{toggleMedium, 28},
		{menuMedium, 28},
		{splitMedium, 28},
		{compoundMedium, 52},
		{linkSmall, 24},
		{linkMedium, 28},
	} {
		if got := layoutOf(t, tc.el).H; got != tc.want {
			t.Errorf("compact %s height = %v, want %v", tc.el.DebugName(), got, tc.want)
		}
	}
	if r := layoutOf(t, elementByDebugName(t, win, "c.split.medium.chevron")); r.W != 28 || r.H != 28 {
		t.Errorf("compact split chevron = %+v, want 28x28", r)
	}
	if r := layoutOf(t, elementByDebugName(t, win, "c.split.medium.action")); r.W != 151 {
		t.Errorf("compact split action width = %v, want 151 (180 - 1 - 28)", r.W)
	}
	// Primary appearance uses the brand fill on MenuButton and SplitButton.
	img := capture(t, win)
	for _, name := range []string{"c.menu.primary", "c.split.primary.action"} {
		r := layoutOf(t, elementByDebugName(t, win, name))
		if got := img.at(int(r.X+4), int(r.Y+r.H/2)); !colorNear(got, p.BrandBackground, 3) {
			t.Errorf("primary %s background = %+v, want BrandBackground %+v", name, got, p.BrandBackground)
		}
	}

	// Focus ring on a variant button paints the WinUI double ring at the
	// control's border box.
	if err := toggleMedium.Focus(); err != nil {
		t.Fatalf("focus compact toggle: %v", err)
	}
	commit(t, win)
	tr := layoutOf(t, toggleMedium)
	img = capture(t, win)
	if got := img.at(int(tr.X), int(tr.Y+tr.H/2)); !colorNear(got, p.StrokeFocus2, 3) {
		t.Errorf("variant outer focus ring = %+v, want StrokeFocus2 %+v", got, p.StrokeFocus2)
	}
	if got := img.at(int(tr.X+2), int(tr.Y+tr.H/2)); !colorNear(got, p.StrokeFocus1, 3) {
		t.Errorf("variant inner focus ring = %+v, want StrokeFocus1 %+v", got, p.StrokeFocus1)
	}

	// Loading state shows a leading loading arc, disables interaction and
	// blocks activation for every variant.
	var loadingClicks int
	loadingToggle := kit.ToggleButton(col, "Loading toggle", fluent.Loading(true), fluent.Icon(fluent.IconAdd),
		fluent.OnClick(func(*wenyi.Element) { loadingClicks++ }), fluent.DebugName("l.toggle"))
	loadingMenu := kit.MenuButton(col, "Loading menu", fluent.Loading(true),
		fluent.ContextMenuItems(fluent.ContextMenuItem{Label: "One"}),
		fluent.OnClick(func(*wenyi.Element) { loadingClicks++ }), fluent.DebugName("l.menu"))
	loadingSplit := kit.SplitButton(col, "Loading split", fluent.Loading(true),
		fluent.ContextMenuItems(fluent.ContextMenuItem{Label: "One"}),
		fluent.OnClick(func(*wenyi.Element) { loadingClicks++ }), fluent.DebugName("l.split"))
	loadingCompound := kit.CompoundButton(col, "Loading compound", "Secondary", fluent.Loading(true),
		fluent.OnClick(func(*wenyi.Element) { loadingClicks++ }), fluent.DebugName("l.compound"))
	loadingLink := kit.HyperlinkButton(col, "Loading link", fluent.Loading(true),
		fluent.OnClick(func(*wenyi.Element) { loadingClicks++ }), fluent.DebugName("l.link"))
	commit(t, win)
	for _, tc := range []struct {
		el          *wenyi.Element
		loadingName string
		clickName   string
	}{
		{loadingToggle, "l.toggle.loading", "l.toggle"},
		{loadingMenu, "l.menu.loading", "l.menu"},
		{loadingSplit, "l.split.action.loading", "l.split.action"},
		{loadingCompound, "l.compound.loading", "l.compound"},
		{loadingLink, "l.link.loading", "l.link"},
	} {
		if !hasDebugName(t, win, tc.loadingName) {
			t.Errorf("loading variant missing %q", tc.loadingName)
		}
		if hasDebugName(t, win, tc.loadingName) {
			if r := layoutOf(t, elementByDebugName(t, win, tc.loadingName)); r.W <= 0 || r.H <= 0 {
				t.Errorf("loading arc %q layout = %+v, want visible box", tc.loadingName, r)
			}
		}
		if tc.el == loadingSplit {
			for _, part := range []string{"l.split.action", "l.split.chevron"} {
				if info, _ := elementByDebugName(t, win, part).A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 {
					t.Errorf("loading split part %q flags=%#x, want disabled", part, info.Flags)
				}
			}
			clickElement(t, win, elementByDebugName(t, win, "l.split.chevron"))
		} else if info, _ := tc.el.A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 {
			t.Errorf("loading variant %q flags=%#x, want disabled", tc.el.DebugName(), info.Flags)
		}
		clickElement(t, win, elementByDebugName(t, win, tc.clickName))
	}
	if loadingClicks != 0 {
		t.Errorf("loading variants fired %d click callbacks, want 0", loadingClicks)
	}
	if elementByDebugName(t, win, "l.menu.menu").Open() || elementByDebugName(t, win, "l.split.menu").Open() {
		t.Errorf("loading menu variant opened its menu")
	}
	if hasDebugName(t, win, "l.toggle.icon") {
		t.Errorf("loading toggle should replace the leading icon with the loading arc")
	}

	// Registry factories accept props values/pointers and reject wrong types.
	regToggle, err := app.CreateComponent("fluent.togglebutton", col, &fluent.ToggleButtonProps{
		Label: "Registry toggle", Checked: true, DebugName: "reg.toggle",
	})
	if err != nil {
		t.Fatalf("CreateComponent togglebutton: %v", err)
	}
	if info, _ := regToggle.A11y(); info.Name != "Registry toggle" || info.Flags&wenyi.A11yFlagChecked == 0 {
		t.Errorf("registry toggle a11y = %+v, want checked Registry toggle", info)
	}
	if _, err := app.CreateComponent("fluent.menubutton", col, fluent.MenuButtonProps{
		Label: "Registry menu", Items: []fluent.ContextMenuItem{{Label: "One"}}, DebugName: "reg.menu",
	}); err != nil {
		t.Fatalf("CreateComponent menubutton: %v", err)
	}
	if _, err := app.CreateComponent("fluent.splitbutton", col, fluent.SplitButtonProps{
		Label: "Registry split", Items: []fluent.ContextMenuItem{{Label: "One"}}, DebugName: "reg.split",
	}); err != nil {
		t.Fatalf("CreateComponent splitbutton: %v", err)
	}
	if _, err := app.CreateComponent("fluent.compoundbutton", col, &fluent.CompoundButtonProps{
		Label: "Registry compound", Secondary: "Second", DebugName: "reg.compound",
	}); err != nil {
		t.Fatalf("CreateComponent compoundbutton: %v", err)
	}
	if _, err := app.CreateComponent("fluent.hyperlinkbutton", col, fluent.HyperlinkButtonProps{
		Label: "Registry link", DebugName: "reg.link",
	}); err != nil {
		t.Fatalf("CreateComponent hyperlinkbutton: %v", err)
	}
	commit(t, win)
	for _, name := range []string{"reg.toggle", "reg.menu", "reg.split", "reg.compound", "reg.link"} {
		if !hasDebugName(t, win, name) {
			t.Errorf("registry variant %q missing from tree", name)
		}
	}
	if info, _ := elementByDebugName(t, win, "reg.compound").A11y(); info.Description != "Second" {
		t.Errorf("registry compound description = %q, want Second", info.Description)
	}
	if _, err := app.CreateComponent("fluent.togglebutton", col, fluent.ButtonProps{}); err == nil {
		t.Errorf("fluent.togglebutton accepted unsupported options type")
	}
	if _, err := app.CreateComponent("fluent.menubutton", col, fluent.ButtonProps{}); err == nil {
		t.Errorf("fluent.menubutton accepted unsupported options type")
	}
	if _, err := app.CreateComponent("fluent.splitbutton", col, fluent.ButtonProps{}); err == nil {
		t.Errorf("fluent.splitbutton accepted unsupported options type")
	}
	if _, err := app.CreateComponent("fluent.compoundbutton", col, fluent.ButtonProps{}); err == nil {
		t.Errorf("fluent.compoundbutton accepted unsupported options type")
	}
	if _, err := app.CreateComponent("fluent.hyperlinkbutton", col, fluent.ButtonProps{}); err == nil {
		t.Errorf("fluent.hyperlinkbutton accepted unsupported options type")
	}
}
