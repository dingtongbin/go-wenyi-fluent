// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func dropdownTestItems() []fluent.DropdownItem {
	return []fluent.DropdownItem{
		{Label: "Apple", Icon: fluent.IconFavoriteStar},
		{Label: "Banana", Description: "Yellow fruit", Icon: fluent.IconInfo},
		{Label: "Cherry", Disabled: true},
		{Label: "Date"},
		{Label: "Elderberry"},
	}
}

func debugVisibleByName(t *testing.T, win *wenyi.Window, name string) bool {
	t.Helper()
	snap, err := win.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	node := snap.FindByDebugName(name)
	if node == nil {
		return false
	}
	el, err := win.Wrap(node.ID)
	if err != nil {
		return false
	}
	return el.Visible()
}

func TestDropdownPointerKeyboardTypeaheadAndA11y(t *testing.T) {
	app := newTestApp(t, 720, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 720, 520)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var changes []int
	var ctrl *fluent.DropdownController
	dd := kit.Dropdown(col,
		fluent.DropdownItems(dropdownTestItems()...),
		fluent.DropdownPlaceholder("Pick a fruit"),
		fluent.DropdownLabel("Fruit"),
		fluent.DropdownSelected(-1),
		fluent.OnDropdownChange(func(index int) { changes = append(changes, index) }),
		fluent.DropdownControl(func(c *fluent.DropdownController) { ctrl = c }),
		fluent.DebugName("dd.fruit"))
	if ctrl == nil {
		t.Fatalf("DropdownControl controller missing")
	}
	commit(t, win)
	if r := layoutOf(t, dd); r.H != 32 {
		t.Errorf("dropdown height = %v, want 32", r.H)
	}
	for _, name := range []string{"dd.fruit.content", "dd.fruit.label", "dd.fruit.chevron", "dd.fruit.focusring.outer"} {
		if !hasDebugName(t, win, name) {
			t.Errorf("dropdown missing debug child %q", name)
		}
	}
	if got := debugTextColor(t, win, "dd.fruit.label"); got != p.Foreground3 {
		t.Errorf("placeholder label color = %+v, want Foreground3 %+v", got, p.Foreground3)
	}
	if got := debugNodeByName(t, win, "dd.fruit.label")["text"]; got != "Pick a fruit" {
		t.Errorf("placeholder label text = %v, want Pick a fruit", got)
	}
	info, err := dd.A11y()
	if err != nil || info.Role != wenyi.A11yRoleButton || info.Name != "Fruit" ||
		info.Description != "Pick a fruit" || info.Flags&wenyi.A11yFlagExpanded != 0 || info.ValueNow != 0 {
		t.Errorf("initial dropdown a11y = %+v err=%v, want Button/Fruit/placeholder/collapsed/0", info, err)
	}
	if ctrl.Selected() != -1 || ctrl.Count() != 5 || ctrl.Open() {
		t.Errorf("initial controller = selected %d count %d open %v", ctrl.Selected(), ctrl.Count(), ctrl.Open())
	}

	// Pointer opens the listbox popup anchored below the trigger.
	clickElement(t, win, dd)
	if !ctrl.Open() {
		t.Fatalf("click did not open dropdown popup")
	}
	popup := elementByDebugName(t, win, "dd.fruit.popup")
	if r := layoutOf(t, popup); r.W <= 0 || r.H <= 0 {
		t.Fatalf("popup layout = %+v, want visible box", r)
	}
	if info, err := popup.A11y(); err != nil || info.Role != wenyi.A11yRoleList || info.Name != "Fruit" {
		t.Errorf("popup a11y = %+v err=%v, want List/Fruit", info, err)
	}
	tr := layoutOf(t, dd)
	pr := layoutOf(t, popup)
	if pr.Y < tr.Y+tr.H {
		t.Errorf("popup Y %v above trigger bottom %v", pr.Y, tr.Y+tr.H)
	}
	if pr.X < 0 || pr.X+pr.W > 720 || pr.Y < 0 || pr.Y+pr.H > 520 {
		t.Errorf("popup rect %+v outside viewport", pr)
	}
	if info, _ := dd.A11y(); info.Flags&wenyi.A11yFlagExpanded == 0 {
		t.Errorf("trigger expanded flag not set while popup open")
	}
	opt0 := elementByDebugName(t, win, "dd.fruit.option[0]")
	opt1 := elementByDebugName(t, win, "dd.fruit.option[1]")
	opt2 := elementByDebugName(t, win, "dd.fruit.option[2]")
	opt3 := elementByDebugName(t, win, "dd.fruit.option[3]")
	opt4 := elementByDebugName(t, win, "dd.fruit.option[4]")
	for _, name := range []string{"dd.fruit.list", "dd.fruit.option[0].content", "dd.fruit.option[0].icon", "dd.fruit.option[0].label", "dd.fruit.option[1].secondary", "dd.fruit.option[1].icon"} {
		if !hasDebugName(t, win, name) {
			t.Errorf("popup missing debug child %q", name)
		}
	}
	if info, err := opt0.A11y(); err != nil || info.Role != wenyi.A11yRoleListItem || info.Name != "Apple" || info.Flags&wenyi.A11yFlagSelected != 0 {
		t.Errorf("option[0] a11y = %+v err=%v, want ListItem/Apple/unselected", info, err)
	}
	if info, _ := opt1.A11y(); info.Description != "Yellow fruit" {
		t.Errorf("option[1] description = %q, want Yellow fruit", info.Description)
	}
	if info, _ := opt2.A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 || opt2.Enabled() {
		t.Errorf("disabled option[2] a11y=%+v enabled=%v, want disabled", info, opt2.Enabled())
	}
	if !opt0.Focused() || !opt0.FocusVisible() {
		t.Errorf("initial active option focused=%v visible=%v, want option[0]", opt0.Focused(), opt0.FocusVisible())
	}

	// Arrow navigation skips disabled options; Home/End jump to bounds.
	if err := win.InjectKey(wenyi.KeyDown, 40, 0); err != nil { // Down
		t.Fatalf("Down: %v", err)
	}
	commit(t, win)
	if !elementByDebugName(t, win, "dd.fruit.option[1]").Focused() {
		t.Errorf("Down did not focus option[1]")
	}
	if err := win.InjectKey(wenyi.KeyDown, 40, 0); err != nil { // Down skips disabled Cherry
		t.Fatalf("Down 2: %v", err)
	}
	commit(t, win)
	if !elementByDebugName(t, win, "dd.fruit.option[3]").Focused() {
		t.Errorf("Down did not skip disabled option to option[3]")
	}
	if err := win.InjectKey(wenyi.KeyDown, 38, 0); err != nil { // Up
		t.Fatalf("Up: %v", err)
	}
	commit(t, win)
	if !elementByDebugName(t, win, "dd.fruit.option[1]").Focused() {
		t.Errorf("Up did not focus option[1]")
	}
	if err := win.InjectKey(wenyi.KeyDown, 35, 0); err != nil { // End
		t.Fatalf("End: %v", err)
	}
	commit(t, win)
	if !elementByDebugName(t, win, "dd.fruit.option[4]").Focused() {
		t.Errorf("End did not focus option[4]")
	}
	if err := win.InjectKey(wenyi.KeyDown, 36, 0); err != nil { // Home
		t.Fatalf("Home: %v", err)
	}
	commit(t, win)
	if !elementByDebugName(t, win, "dd.fruit.option[0]").Focused() {
		t.Errorf("Home did not focus option[0]")
	}

	// Typeahead jumps to the next matching option and Enter selects it.
	if err := win.InjectKey(wenyi.KeyDown, 'b', 0); err != nil {
		t.Fatalf("typeahead b: %v", err)
	}
	commit(t, win)
	if !elementByDebugName(t, win, "dd.fruit.option[1]").Focused() {
		t.Errorf("typeahead b did not focus Banana")
	}
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("Enter select: %v", err)
	}
	commit(t, win)
	if ctrl.Open() || len(changes) != 1 || changes[0] != 1 {
		t.Errorf("Enter selection open=%v changes=%v, want closed/[1]", ctrl.Open(), changes)
	}
	if ctrl.Selected() != 1 {
		t.Errorf("controller selected = %d, want 1", ctrl.Selected())
	}
	if debugVisibleByName(t, win, "dd.fruit.popup") {
		t.Errorf("popup still visible after selection")
	}
	if got := debugNodeByName(t, win, "dd.fruit.label")["text"]; got != "Banana" {
		t.Errorf("trigger label = %v, want Banana", got)
	}
	if !hasDebugName(t, win, "dd.fruit.icon") {
		t.Errorf("trigger missing selected option icon")
	}
	if info, _ := dd.A11y(); info.Description != "Banana" || info.Flags&wenyi.A11yFlagExpanded != 0 || info.ValueNow != 2 {
		t.Errorf("trigger a11y after select = %+v, want Banana/collapsed/value 2", info)
	}
	if !dd.Focused() {
		t.Errorf("focus not restored to trigger after selection")
	}
	_ = opt0
	_ = opt1
	_ = opt2
	_ = opt3
	_ = opt4

	// Reopen by keyboard Enter: selected option is active and checked; Escape
	// closes and restores trigger focus without a change callback.
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("Enter open: %v", err)
	}
	commit(t, win)
	if !ctrl.Open() {
		t.Fatalf("Enter did not reopen dropdown")
	}
	selectedOpt := elementByDebugName(t, win, "dd.fruit.option[1]")
	if !selectedOpt.Focused() {
		t.Errorf("selected option not focused on reopen")
	}
	if info, _ := selectedOpt.A11y(); info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("selected option missing Selected flag")
	}
	if !hasDebugName(t, win, "dd.fruit.option[1].check") {
		t.Errorf("selected option missing checkmark")
	}
	if err := win.InjectKey(wenyi.KeyDown, 27, 0); err != nil { // Escape
		t.Fatalf("Escape: %v", err)
	}
	commit(t, win)
	if ctrl.Open() || len(changes) != 1 {
		t.Errorf("Escape open=%v changes=%v, want closed/[1]", ctrl.Open(), changes)
	}
	if !dd.Focused() {
		t.Errorf("focus not restored to trigger after Escape")
	}

	// Down opens, disabled option click is ignored, and enabled option click
	// selects and closes.
	if err := win.InjectKey(wenyi.KeyDown, 40, 0); err != nil {
		t.Fatalf("Down open: %v", err)
	}
	commit(t, win)
	if !ctrl.Open() {
		t.Fatalf("Down did not open dropdown")
	}
	clickElement(t, win, elementByDebugName(t, win, "dd.fruit.option[2]"))
	if !ctrl.Open() || len(changes) != 1 {
		t.Errorf("disabled option click open=%v changes=%v, want open/[1]", ctrl.Open(), changes)
	}
	clickElement(t, win, elementByDebugName(t, win, "dd.fruit.option[4]"))
	if ctrl.Open() || len(changes) != 2 || changes[1] != 4 {
		t.Errorf("option click open=%v changes=%v, want closed/[1 4]", ctrl.Open(), changes)
	}
	if got := debugNodeByName(t, win, "dd.fruit.label")["text"]; got != "Elderberry" {
		t.Errorf("trigger label after option click = %v, want Elderberry", got)
	}
	if !dd.Focused() {
		t.Errorf("focus not restored after option click")
	}

	// Outside click closes the popup.
	clickElement(t, win, dd)
	if !ctrl.Open() {
		t.Fatalf("click did not reopen dropdown")
	}
	if err := win.InjectPointer(wenyi.PointerMove, 600, 420, 0); err != nil {
		t.Fatalf("outside move: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerDown, 600, 420, 1); err != nil {
		t.Fatalf("outside down: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerUp, 600, 420, 1); err != nil {
		t.Fatalf("outside up: %v", err)
	}
	commit(t, win)
	if ctrl.Open() || debugVisibleByName(t, win, "dd.fruit.popup") {
		t.Errorf("outside click did not close popup (open=%v)", ctrl.Open())
	}

	// Disabled dropdown ignores pointer and keyboard.
	disabled := kit.Dropdown(col, fluent.DropdownItems(dropdownTestItems()...),
		fluent.Disabled(), fluent.DebugName("dd.dis"))
	commit(t, win)
	clickElement(t, win, disabled)
	if err := disabled.Focus(); err == nil {
		_ = win.InjectKey(wenyi.KeyDown, 40, 0)
		commit(t, win)
	}
	if debugVisibleByName(t, win, "dd.dis.popup") {
		t.Errorf("disabled dropdown opened popup")
	}
	if info, _ := disabled.A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Errorf("disabled dropdown flags = %#x, want disabled", info.Flags)
	}

	// Invalid state paints the error border.
	invalid := kit.Dropdown(col, fluent.DropdownItems(fluent.DropdownItem{Label: "One"}),
		fluent.Invalid(), fluent.DebugName("dd.invalid"))
	commit(t, win)
	if got := styleColor(debugNodeByName(t, win, "dd.invalid"), "border_color"); got != p.PaletteRedBorder2 {
		t.Errorf("invalid dropdown border = %+v, want PaletteRedBorder2 %+v", got, p.PaletteRedBorder2)
	}
	_ = invalid
}

func TestDropdownControlledControllerAndPlaceholder(t *testing.T) {
	app := newTestApp(t, 640, 420)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 420)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var changes []int
	var ctrl *fluent.DropdownController
	dd := kit.Dropdown(col,
		fluent.DropdownItems(
			fluent.DropdownItem{Label: "Alpha"},
			fluent.DropdownItem{Label: "Beta"},
			fluent.DropdownItem{Label: "Gamma"},
		),
		fluent.DropdownSelected(0),
		fluent.DropdownControlled(true),
		fluent.OnDropdownChange(func(index int) { changes = append(changes, index) }),
		fluent.DropdownControl(func(c *fluent.DropdownController) { ctrl = c }),
		fluent.DebugName("dd.ctrl"))
	if ctrl == nil {
		t.Fatalf("DropdownControl missing")
	}
	commit(t, win)
	if got := debugNodeByName(t, win, "dd.ctrl.label")["text"]; got != "Alpha" {
		t.Errorf("initial controlled label = %v, want Alpha", got)
	}
	if info, _ := dd.A11y(); info.ValueNow != 1 {
		t.Errorf("initial controlled value = %v, want 1", info.ValueNow)
	}
	// Controlled selection requests change without mutating state.
	clickElement(t, win, dd)
	clickElement(t, win, elementByDebugName(t, win, "dd.ctrl.option[1]"))
	if len(changes) != 1 || changes[0] != 1 {
		t.Fatalf("controlled changes = %v, want [1]", changes)
	}
	if ctrl.Selected() != 0 {
		t.Errorf("controlled selection mutated to %d before SetSelected", ctrl.Selected())
	}
	if got := debugNodeByName(t, win, "dd.ctrl.label")["text"]; got != "Alpha" {
		t.Errorf("controlled label changed before SetSelected: %v", got)
	}
	// Controller applies the selection without emitting another change.
	ctrl.SetSelected(1)
	if ctrl.Selected() != 1 || len(changes) != 1 {
		t.Errorf("SetSelected selected=%d changes=%v, want 1/[1]", ctrl.Selected(), changes)
	}
	if got := debugNodeByName(t, win, "dd.ctrl.label")["text"]; got != "Beta" {
		t.Errorf("controller label = %v, want Beta", got)
	}
	if info, _ := dd.A11y(); info.Description != "Beta" || info.ValueNow != 2 {
		t.Errorf("controller a11y = %+v, want Beta/value 2", info)
	}
	ctrl.SetSelected(99)
	if ctrl.Selected() != 2 {
		t.Errorf("SetSelected(99) = %d, want clamped 2", ctrl.Selected())
	}
	ctrl.SetSelected(-1)
	if ctrl.Selected() != -1 {
		t.Errorf("SetSelected(-1) = %d, want -1", ctrl.Selected())
	}
	if got := debugNodeByName(t, win, "dd.ctrl.label")["text"]; got != "Select an option" {
		t.Errorf("placeholder label = %v, want default Select an option", got)
	}
	if info, _ := dd.A11y(); info.ValueNow != 0 || info.Description != "Select an option" {
		t.Errorf("placeholder a11y = %+v, want value 0/default placeholder", info)
	}
	// Controller open/close drives the popup and restores focus on close.
	ctrl.SetOpen(true)
	commit(t, win)
	if !ctrl.Open() || !hasDebugName(t, win, "dd.ctrl.popup") {
		t.Fatalf("controller SetOpen(true) did not open popup")
	}
	ctrl.SetOpen(false)
	commit(t, win)
	if ctrl.Open() || debugVisibleByName(t, win, "dd.ctrl.popup") {
		t.Errorf("controller SetOpen(false) did not close popup")
	}
	if !dd.Focused() {
		t.Errorf("controller close did not restore trigger focus")
	}

	// Registry props create a dropdown and select the first option by default.
	reg, err := app.CreateComponent("fluent.dropdown", col, fluent.DropdownProps{
		Items: []fluent.DropdownItem{{Label: "First"}, {Label: "Second"}},
		Label: "Registry", DebugName: "reg.dd",
	})
	if err != nil {
		t.Fatalf("CreateComponent dropdown: %v", err)
	}
	commit(t, win)
	if reg.DebugName() != "reg.dd" {
		t.Errorf("registry debug name = %q", reg.DebugName())
	}
	if got := debugNodeByName(t, win, "reg.dd.label")["text"]; got != "First" {
		t.Errorf("registry default label = %v, want First", got)
	}
	if _, err := app.CreateComponent("fluent.dropdown", col, fluent.ButtonProps{}); err == nil {
		t.Errorf("fluent.dropdown accepted unsupported options type")
	}
}

func TestDropdownPopupPlacementClampingFlipAndLongList(t *testing.T) {
	app := newTestApp(t, 520, 320)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 520, 320)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Height(296),
		fluent.AlignItems(wenyi.AlignEnd), fluent.JustifyContent(wenyi.JustifyEnd))

	items := dropdownTestItems()
	dd := kit.Dropdown(col, fluent.DropdownItems(items...), fluent.DropdownSelected(-1),
		fluent.Width(80), fluent.DebugName("dd.flip"))
	commit(t, win)
	tr := layoutOf(t, dd)
	// The dropdown min-width is 96 and the popup min-width is 120, so the
	// popup must clamp horizontally inside the 520px viewport.
	if tr.W != 96 {
		t.Errorf("narrow dropdown width = %v, want recipe min 96", tr.W)
	}
	clickElement(t, win, dd)
	popup := elementByDebugName(t, win, "dd.flip.popup")
	pr := layoutOf(t, popup)
	if pr.W < 120 {
		t.Errorf("popup width = %v, want at least 120", pr.W)
	}
	if pr.X < 4 || pr.X+pr.W > 520-4 {
		t.Errorf("popup X=%v W=%v not clamped inside 520px viewport", pr.X, pr.W)
	}
	// Near the bottom of the window the popup flips above the trigger.
	if pr.Y+pr.H > tr.Y {
		t.Errorf("popup rect %+v did not flip above trigger %+v", pr, tr)
	}
	if pr.Y < 4 || pr.Y+pr.H > 320-4 {
		t.Errorf("flipped popup rect %+v outside vertical viewport", pr)
	}
	if err := win.InjectKey(wenyi.KeyDown, 27, 0); err != nil {
		t.Fatalf("Escape: %v", err)
	}
	commit(t, win)
}

func TestDropdownLongListStaysInViewport(t *testing.T) {
	app := newTestApp(t, 520, 260)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 520, 260)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.AlignItems(wenyi.AlignStart))
	many := make([]fluent.DropdownItem, 10)
	for i := range many {
		many[i] = fluent.DropdownItem{Label: "Item " + itoaTest(i+1)}
	}
	dd := kit.Dropdown(col, fluent.DropdownItems(many...), fluent.DropdownSelected(-1),
		fluent.Width(180), fluent.DebugName("dd.long"))
	commit(t, win)
	clickElement(t, win, dd)
	longPopup := elementByDebugName(t, win, "dd.long.popup")
	lpr := layoutOf(t, longPopup)
	if lpr.Y < 4 || lpr.Y+lpr.H > 260-4 || lpr.X < 4 || lpr.X+lpr.W > 520-4 {
		t.Errorf("long popup rect %+v outside 520x260 viewport", lpr)
	}
	if lpr.H > 260-8 {
		t.Errorf("long popup height = %v exceeds viewport", lpr.H)
	}
	if err := win.InjectKey(wenyi.KeyDown, 35, 0); err != nil { // End
		t.Fatalf("End long: %v", err)
	}
	commit(t, win)
	if !elementByDebugName(t, win, "dd.long.option[9]").Focused() {
		t.Errorf("End did not focus last option in long list")
	}
	if err := win.InjectPointer(wenyi.PointerMove, lpr.X+lpr.W/2, lpr.Y+lpr.H/2, 0); err != nil {
		t.Fatalf("long pointer move: %v", err)
	}
	if err := win.InjectWheel(lpr.X+lpr.W/2, lpr.Y+lpr.H/2, 0, -120, 0); err != nil {
		t.Fatalf("long wheel: %v", err)
	}
	commit(t, win)
	if !debugVisibleByName(t, win, "dd.long.popup") {
		t.Errorf("wheel closed long popup")
	}
	if lpr2 := layoutOf(t, longPopup); lpr2 != lpr {
		t.Errorf("wheel changed popup layout %+v -> %+v", lpr, lpr2)
	}
}

func TestDropdownCompactAndRegistry(t *testing.T) {
	app := newTestApp(t, 640, 480)
	kit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 480)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))

	small := kit.Dropdown(col, fluent.DropdownItems(fluent.DropdownItem{Label: "One"}),
		fluent.SizeSmall, fluent.DebugName("c.dd.small"))
	medium := kit.Dropdown(col, fluent.DropdownItems(
		fluent.DropdownItem{Label: "One", Description: "First"},
		fluent.DropdownItem{Label: "Two"},
	), fluent.DebugName("c.dd.medium"))
	commit(t, win)
	if r := layoutOf(t, small); r.H != 24 {
		t.Errorf("compact small dropdown height = %v, want 24", r.H)
	}
	if r := layoutOf(t, medium); r.H != 28 {
		t.Errorf("compact medium dropdown height = %v, want 28", r.H)
	}
	clickElement(t, win, medium)
	popup := elementByDebugName(t, win, "c.dd.medium.popup")
	if r := layoutOf(t, popup); r.H <= 0 {
		t.Fatalf("compact popup layout = %+v", r)
	}
	// Description rows add 24px to the compact medium 28px row height.
	if r := layoutOf(t, elementByDebugName(t, win, "c.dd.medium.option[0]")); r.H != 52 {
		t.Errorf("compact description option height = %v, want 52", r.H)
	}
	if r := layoutOf(t, elementByDebugName(t, win, "c.dd.medium.option[1]")); r.H != 28 {
		t.Errorf("compact option height = %v, want 28", r.H)
	}
	// Focus ring paints the WinUI double ring on the trigger.
	if err := win.InjectKey(wenyi.KeyDown, 27, 0); err != nil {
		t.Fatalf("Escape: %v", err)
	}
	commit(t, win)
	if err := medium.Focus(); err != nil {
		t.Fatalf("focus dropdown: %v", err)
	}
	commit(t, win)
	if !medium.FocusVisible() {
		t.Errorf("focused dropdown not focus-visible")
	}
	mr := layoutOf(t, medium)
	img := capture(t, win)
	if got := img.at(int(mr.X), int(mr.Y+mr.H/2)); !colorNear(got, p.StrokeFocus2, 3) {
		t.Errorf("dropdown outer focus ring = %+v, want StrokeFocus2 %+v", got, p.StrokeFocus2)
	}
	if got := img.at(int(mr.X+2), int(mr.Y+mr.H/2)); !colorNear(got, p.StrokeFocus1, 3) {
		t.Errorf("dropdown inner focus ring = %+v, want StrokeFocus1 %+v", got, p.StrokeFocus1)
	}
}
