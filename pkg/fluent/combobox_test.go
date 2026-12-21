// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"strings"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func comboboxTestItems() []fluent.ComboboxItem {
	return []fluent.ComboboxItem{
		{Label: "Apple", Icon: fluent.IconFavoriteStar},
		{Label: "Apricot", Description: "Orange fruit", Icon: fluent.IconInfo},
		{Label: "Banana"},
		{Label: "Cherry", Disabled: true},
		{Label: "Date"},
	}
}

func TestComboboxFilteringSelectionKeyboardAndA11y(t *testing.T) {
	app := newTestApp(t, 720, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 720, 520)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var texts []string
	var selected []int
	var commits [][2]any
	var ctrl *fluent.ComboboxController
	cb := kit.Combobox(col,
		fluent.ComboboxItems(comboboxTestItems()...),
		fluent.ComboboxPlaceholder("Search fruit"),
		fluent.ComboboxLabel("Fruit"),
		fluent.ComboboxSelected(-1),
		fluent.OnTextChange(func(text string) { texts = append(texts, text) }),
		fluent.OnComboboxSelect(func(index int) { selected = append(selected, index) }),
		fluent.OnComboboxCommit(func(value string, index int) {
			commits = append(commits, [2]any{value, index})
		}),
		fluent.ComboboxControl(func(c *fluent.ComboboxController) { ctrl = c }),
		fluent.DebugName("cb.fruit"))
	if ctrl == nil {
		t.Fatalf("ComboboxControl controller missing")
	}
	commit(t, win)
	if r := layoutOf(t, cb); r.H != 32 {
		t.Errorf("combobox height = %v, want 32", r.H)
	}
	for _, name := range []string{"cb.fruit.underline", "cb.fruit.chevron"} {
		if !hasDebugName(t, win, name) {
			t.Errorf("combobox missing debug child %q", name)
		}
	}
	info, err := cb.A11y()
	if err != nil || info.Role != wenyi.A11yRoleTextInput || info.Name != "Fruit" ||
		info.Description != "Search fruit" || info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Errorf("initial combobox a11y = %+v err=%v, want TextInput/Fruit/placeholder/collapsed", info, err)
	}
	if cb.Placeholder() != "Search fruit" {
		t.Errorf("combobox placeholder = %q", cb.Placeholder())
	}
	if ctrl.Text() != "" || ctrl.Value() != "" || ctrl.Selected() != -1 || ctrl.Count() != 5 || ctrl.Open() {
		t.Errorf("initial controller text=%q value=%q selected=%d count=%d open=%v",
			ctrl.Text(), ctrl.Value(), ctrl.Selected(), ctrl.Count(), ctrl.Open())
	}

	// Clicking the field opens the filtered popup with all options; the first
	// enabled option is highlighted.
	clickElement(t, win, cb)
	if !ctrl.Open() {
		t.Fatalf("click did not open combobox popup")
	}
	popup := elementByDebugName(t, win, "cb.fruit.popup")
	if info, _ := popup.A11y(); info.Role != wenyi.A11yRoleList || info.Name != "Fruit" {
		t.Errorf("combobox popup a11y = %+v, want List/Fruit", info)
	}
	if info, _ := cb.A11y(); info.Flags&wenyi.A11yFlagExpanded == 0 {
		t.Errorf("combobox input Expanded flag not set while open")
	}
	tr := layoutOf(t, cb)
	pr := layoutOf(t, popup)
	if pr.Y < tr.Y+tr.H || pr.X < 0 || pr.X+pr.W > 720 || pr.Y < 0 || pr.Y+pr.H > 520 {
		t.Errorf("popup rect %+v not anchored inside viewport below input %+v", pr, tr)
	}
	if info, _ := elementByDebugName(t, win, "cb.fruit.option[0]").A11y(); info.Role != wenyi.A11yRoleListItem || info.Name != "Apple" {
		t.Errorf("option[0] a11y = %+v, want ListItem/Apple", info)
	}
	if info, _ := elementByDebugName(t, win, "cb.fruit.option[1]").A11y(); info.Description != "Orange fruit" {
		t.Errorf("option[1] description = %q", info.Description)
	}
	if info, _ := elementByDebugName(t, win, "cb.fruit.option[3]").A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Errorf("disabled option[3] missing disabled flag")
	}
	if got := styleColor(debugNodeByName(t, win, "cb.fruit.option[0]"), "background"); got != p.SubtleBackgroundHover {
		t.Errorf("initial active option background = %+v, want SubtleBackgroundHover %+v", got, p.SubtleBackgroundHover)
	}

	// Typing filters case-insensitively; "ap" matches Apple and Apricot.
	if err := win.InjectText("ap"); err != nil {
		t.Fatalf("InjectText: %v", err)
	}
	commit(t, win)
	if cb.Text() != "ap" || ctrl.Text() != "ap" {
		t.Errorf("text after typing = %q/%q, want ap", cb.Text(), ctrl.Text())
	}
	if len(texts) == 0 || texts[len(texts)-1] != "ap" {
		t.Errorf("OnTextChange = %v, want trailing ap", texts)
	}
	if !ctrl.Open() || !debugVisibleByName(t, win, "cb.fruit.popup") {
		t.Fatalf("typing did not open/rebuild popup")
	}
	for _, name := range []string{"cb.fruit.option[0]", "cb.fruit.option[1]"} {
		if !hasDebugName(t, win, name) {
			t.Errorf("filtered popup missing %q", name)
		}
	}
	for _, name := range []string{"cb.fruit.option[2]", "cb.fruit.option[3]", "cb.fruit.option[4]"} {
		if debugVisibleByName(t, win, name) {
			t.Errorf("filtered popup still shows %q", name)
		}
	}
	if got := styleColor(debugNodeByName(t, win, "cb.fruit.option[0]"), "background"); got != p.SubtleBackgroundHover {
		t.Errorf("filtered active option background = %+v, want SubtleBackgroundHover", got)
	}

	// Down/Up move the active highlight across filtered enabled options; Enter
	// selects and fills the input.
	if err := win.InjectKey(wenyi.KeyDown, 40, 0); err != nil {
		t.Fatalf("Down: %v", err)
	}
	commit(t, win)
	if got := styleColor(debugNodeByName(t, win, "cb.fruit.option[1]"), "background"); got != p.SubtleBackgroundHover {
		t.Errorf("Down active option[1] background = %+v, want SubtleBackgroundHover", got)
	}
	if got := styleColor(debugNodeByName(t, win, "cb.fruit.option[0]"), "background"); got != wenyi.RGBA(0, 0, 0, 1) {
		t.Errorf("Down inactive option[0] background = %+v, want clearFill", got)
	}
	if err := win.InjectKey(wenyi.KeyDown, 38, 0); err != nil {
		t.Fatalf("Up: %v", err)
	}
	commit(t, win)
	if got := styleColor(debugNodeByName(t, win, "cb.fruit.option[0]"), "background"); got != p.SubtleBackgroundHover {
		t.Errorf("Up active option[0] background = %+v, want SubtleBackgroundHover", got)
	}
	if err := win.InjectKey(wenyi.KeyDown, 40, 0); err != nil {
		t.Fatalf("Down 2: %v", err)
	}
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("Enter: %v", err)
	}
	commit(t, win)
	if ctrl.Open() || debugVisibleByName(t, win, "cb.fruit.popup") {
		t.Errorf("Enter selection left popup open")
	}
	if cb.Text() != "Apricot" || ctrl.Text() != "Apricot" || ctrl.Value() != "Apricot" || ctrl.Selected() != 1 {
		t.Errorf("selection state text=%q ctrlText=%q value=%q selected=%d, want Apricot/1",
			cb.Text(), ctrl.Text(), ctrl.Value(), ctrl.Selected())
	}
	if len(selected) != 1 || selected[0] != 1 {
		t.Errorf("OnComboboxSelect = %v, want [1]", selected)
	}
	if len(commits) != 1 || commits[0] != [2]any{"Apricot", 1} {
		t.Errorf("OnComboboxCommit = %v, want [[Apricot 1]]", commits)
	}
	if len(texts) == 0 || texts[len(texts)-1] != "Apricot" {
		t.Errorf("OnTextChange after selection = %v, want trailing Apricot", texts)
	}
	if !cb.Focused() {
		t.Errorf("focus not restored to input after selection")
	}
	if info, _ := cb.A11y(); info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Errorf("Expanded flag not cleared after selection")
	}

	// Reopen with Down: filtered to the current text; the selected option is
	// highlighted/checked and Enter closes without duplicate callbacks.
	if err := win.InjectKey(wenyi.KeyDown, 40, 0); err != nil {
		t.Fatalf("Down reopen: %v", err)
	}
	commit(t, win)
	if !ctrl.Open() || !hasDebugName(t, win, "cb.fruit.option[1].check") {
		t.Fatalf("reopen did not show selected option check")
	}
	if info, _ := elementByDebugName(t, win, "cb.fruit.option[1]").A11y(); info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("selected option missing Selected flag")
	}
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("Enter same: %v", err)
	}
	commit(t, win)
	if ctrl.Open() || len(selected) != 1 || len(commits) != 1 {
		t.Errorf("re-selecting same option emitted callbacks: selected=%v commits=%v open=%v", selected, commits, ctrl.Open())
	}

	// Empty state: no match shows the empty row; Escape reverts the text to the
	// committed value and restores input focus.
	ctrl.SetText("zz")
	commit(t, win)
	if !ctrl.Open() || !debugVisibleByName(t, win, "cb.fruit.popup-empty") {
		t.Fatalf("empty filter did not show empty state")
	}
	if got := debugNodeByName(t, win, "cb.fruit.popup-empty.label")["text"]; got != "No results" {
		t.Errorf("empty label = %v, want No results", got)
	}
	if info, _ := elementByDebugName(t, win, "cb.fruit.popup-empty").A11y(); info.Role != wenyi.A11yRoleStatus {
		t.Errorf("empty row a11y = %+v, want Status", info)
	}
	if debugVisibleByName(t, win, "cb.fruit.option[0]") {
		t.Errorf("empty state still shows options")
	}
	if err := win.InjectKey(wenyi.KeyDown, 27, 0); err != nil {
		t.Fatalf("Escape: %v", err)
	}
	commit(t, win)
	if ctrl.Open() || cb.Text() != "Apricot" || ctrl.Text() != "Apricot" {
		t.Errorf("Escape did not close/revert: open=%v text=%q ctrlText=%q", ctrl.Open(), cb.Text(), ctrl.Text())
	}
	if !cb.Focused() {
		t.Errorf("Escape did not restore input focus")
	}
}

func TestComboboxSelectionOnlyAndFreeTextPolicies(t *testing.T) {
	app := newTestApp(t, 720, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 720, 520)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	items := []fluent.ComboboxItem{{Label: "Alpha"}, {Label: "Beta"}, {Label: "Gamma"}}
	var selects []int
	var commits [][2]any
	var ctrl *fluent.ComboboxController
	cb := kit.Combobox(col,
		fluent.ComboboxItems(items...),
		fluent.ComboboxSelected(0),
		fluent.ComboboxLabel("Letter"),
		fluent.OnComboboxSelect(func(index int) { selects = append(selects, index) }),
		fluent.OnComboboxCommit(func(value string, index int) {
			commits = append(commits, [2]any{value, index})
		}),
		fluent.ComboboxControl(func(c *fluent.ComboboxController) { ctrl = c }),
		fluent.DebugName("cb.sel"))
	next := kit.Button(col, "Next", fluent.DebugName("cb.next"))
	commit(t, win)
	if cb.Text() != "Alpha" || ctrl.Selected() != 0 || ctrl.Value() != "Alpha" {
		t.Fatalf("initial selection-only state text=%q selected=%d value=%q", cb.Text(), ctrl.Selected(), ctrl.Value())
	}
	// Down opens at selected, second Down moves to Beta, Enter selects.
	if err := cb.Focus(); err != nil {
		t.Fatalf("focus combobox: %v", err)
	}
	commit(t, win)
	if err := win.InjectKey(wenyi.KeyDown, 40, 0); err != nil {
		t.Fatalf("Down open: %v", err)
	}
	if err := win.InjectKey(wenyi.KeyDown, 40, 0); err != nil {
		t.Fatalf("Down move: %v", err)
	}
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("Enter: %v", err)
	}
	commit(t, win)
	if cb.Text() != "Beta" || ctrl.Selected() != 1 || len(selects) != 1 || selects[0] != 1 {
		t.Errorf("Down/Enter selection text=%q selected=%d selects=%v", cb.Text(), ctrl.Selected(), selects)
	}
	if len(commits) != 1 || commits[0] != [2]any{"Beta", 1} {
		t.Errorf("commits = %v, want [[Beta 1]]", commits)
	}
	// Up opens at selected, Up moves to Alpha, Enter selects.
	if err := win.InjectKey(wenyi.KeyDown, 38, 0); err != nil {
		t.Fatalf("Up open: %v", err)
	}
	if err := win.InjectKey(wenyi.KeyDown, 38, 0); err != nil {
		t.Fatalf("Up move: %v", err)
	}
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("Enter 2: %v", err)
	}
	commit(t, win)
	if cb.Text() != "Alpha" || ctrl.Selected() != 0 || len(selects) != 2 || selects[1] != 0 {
		t.Errorf("Up/Enter selection text=%q selected=%d selects=%v", cb.Text(), ctrl.Selected(), selects)
	}
	// Type a filter (selection-only): "ga" filters to Gamma; Enter selects it.
	ctrl.SetText("")
	commit(t, win)
	if err := win.InjectText("ga"); err != nil {
		t.Fatalf("InjectText ga: %v", err)
	}
	commit(t, win)
	if cb.Text() != "ga" || !ctrl.Open() {
		t.Fatalf("typing state text=%q open=%v", cb.Text(), ctrl.Open())
	}
	if !hasDebugName(t, win, "cb.sel.option[2]") || debugVisibleByName(t, win, "cb.sel.option[0]") {
		t.Errorf("filter ga did not isolate Gamma")
	}
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("Enter Gamma: %v", err)
	}
	commit(t, win)
	if cb.Text() != "Gamma" || ctrl.Selected() != 2 || len(selects) != 3 || selects[2] != 2 {
		t.Errorf("Gamma selection text=%q selected=%d selects=%v", cb.Text(), ctrl.Selected(), selects)
	}
	// Escape reverts uncommitted selection-only text and keeps focus.
	ctrl.SetText("bet")
	commit(t, win)
	if cb.Text() != "bet" || !ctrl.Open() {
		t.Fatalf("uncommitted text state text=%q open=%v", cb.Text(), ctrl.Open())
	}
	if err := win.InjectKey(wenyi.KeyDown, 27, 0); err != nil {
		t.Fatalf("Escape: %v", err)
	}
	commit(t, win)
	if cb.Text() != "Gamma" || ctrl.Value() != "Gamma" || ctrl.Open() || !cb.Focused() {
		t.Errorf("Escape revert text=%q value=%q open=%v focused=%v", cb.Text(), ctrl.Value(), ctrl.Open(), cb.Focused())
	}
	if len(selects) != 3 || len(commits) != 3 {
		t.Errorf("Escape emitted callbacks selects=%v commits=%v", selects, commits)
	}
	// Tab in selection-only mode reverts uncommitted text and moves focus to
	// the next control.
	ctrl.SetText("bet")
	commit(t, win)
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyTab, 0); err != nil {
		t.Fatalf("Tab: %v", err)
	}
	commit(t, win)
	if cb.Text() != "Gamma" || ctrl.Open() {
		t.Errorf("Tab revert text=%q open=%v", cb.Text(), ctrl.Open())
	}
	if !next.Focused() {
		t.Errorf("Tab did not move focus to next control")
	}
	// Outside click closes and reverts uncommitted selection-only text.
	if err := cb.Focus(); err != nil {
		t.Fatalf("focus combobox 2: %v", err)
	}
	commit(t, win)
	ctrl.SetText("al")
	commit(t, win)
	if !ctrl.Open() {
		t.Fatalf("SetText did not open popup")
	}
	if err := win.InjectPointer(wenyi.PointerMove, 620, 420, 0); err != nil {
		t.Fatalf("outside move: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerDown, 620, 420, 1); err != nil {
		t.Fatalf("outside down: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerUp, 620, 420, 1); err != nil {
		t.Fatalf("outside up: %v", err)
	}
	commit(t, win)
	if ctrl.Open() || cb.Text() != "Gamma" {
		t.Errorf("outside click open=%v text=%q, want closed/Gamma", ctrl.Open(), cb.Text())
	}

	// Controller methods update state and emit callbacks.
	beforeSelects := len(selects)
	ctrl.SetSelected(1)
	commit(t, win)
	if cb.Text() != "Beta" || ctrl.Value() != "Beta" || ctrl.Selected() != 1 || len(selects) != beforeSelects+1 {
		t.Errorf("controller SetSelected text=%q value=%q selected=%d selects=%v", cb.Text(), ctrl.Value(), ctrl.Selected(), selects)
	}
	ctrl.SetValue("Alpha")
	commit(t, win)
	if cb.Text() != "Alpha" || ctrl.Selected() != 0 {
		t.Errorf("controller SetValue Alpha text=%q selected=%d", cb.Text(), ctrl.Selected())
	}
	ctrl.SetValue("Not an option")
	if cb.Text() != "Alpha" || ctrl.Selected() != 0 {
		t.Errorf("selection-only SetValue accepted non-matching value: text=%q selected=%d", cb.Text(), ctrl.Selected())
	}
	ctrl.SetSelected(-1)
	commit(t, win)
	if cb.Text() != "" || ctrl.Selected() != -1 || ctrl.Value() != "" {
		t.Errorf("SetSelected(-1) text=%q selected=%d value=%q", cb.Text(), ctrl.Selected(), ctrl.Value())
	}
	ctrl.SetOpen(true)
	commit(t, win)
	if !ctrl.Open() || !debugVisibleByName(t, win, "cb.sel.popup") {
		t.Fatalf("controller SetOpen(true) failed")
	}
	ctrl.Close()
	commit(t, win)
	if ctrl.Open() || !cb.Focused() {
		t.Errorf("controller Close open=%v focused=%v", ctrl.Open(), cb.Focused())
	}

	// Free-text combobox: typing, Enter commit, selection, Tab commit and
	// controller SetValue allow arbitrary values.
	var freeSelects []int
	var freeCommits [][2]any
	var freeTexts []string
	var freeCtrl *fluent.ComboboxController
	free := kit.Combobox(col,
		fluent.ComboboxItems(items...),
		fluent.ComboboxLabel("Free"),
		fluent.ComboboxFreeText(true),
		fluent.OnTextChange(func(text string) { freeTexts = append(freeTexts, text) }),
		fluent.OnComboboxSelect(func(index int) { freeSelects = append(freeSelects, index) }),
		fluent.OnComboboxCommit(func(value string, index int) {
			freeCommits = append(freeCommits, [2]any{value, index})
		}),
		fluent.ComboboxControl(func(c *fluent.ComboboxController) { freeCtrl = c }),
		fluent.DebugName("cb.free"))
	freeNext := kit.Button(col, "Free next", fluent.DebugName("cb.free.next"))
	commit(t, win)
	if err := free.Focus(); err != nil {
		t.Fatalf("focus free combobox: %v", err)
	}
	commit(t, win)
	if err := win.InjectText("custom"); err != nil {
		t.Fatalf("InjectText custom: %v", err)
	}
	commit(t, win)
	if free.Text() != "custom" || !freeCtrl.Open() || !debugVisibleByName(t, win, "cb.free.popup-empty") {
		t.Errorf("free typing text=%q open=%v empty=%v", free.Text(), freeCtrl.Open(), debugVisibleByName(t, win, "cb.free.popup-empty"))
	}
	if len(freeTexts) == 0 || freeTexts[len(freeTexts)-1] != "custom" {
		t.Errorf("free OnTextChange = %v, want trailing custom", freeTexts)
	}
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("free Enter: %v", err)
	}
	commit(t, win)
	if freeCtrl.Open() || freeCtrl.Value() != "custom" || freeCtrl.Selected() != -1 || freeCtrl.Text() != "custom" {
		t.Errorf("free Enter commit open=%v value=%q selected=%d text=%q",
			freeCtrl.Open(), freeCtrl.Value(), freeCtrl.Selected(), freeCtrl.Text())
	}
	if len(freeCommits) != 1 || freeCommits[0] != [2]any{"custom", -1} {
		t.Errorf("free commits = %v, want [[custom -1]]", freeCommits)
	}
	// Typing an exact option and pressing Enter selects it.
	freeCtrl.SetText("")
	commit(t, win)
	if err := win.InjectText("Beta"); err != nil {
		t.Fatalf("InjectText Beta: %v", err)
	}
	commit(t, win)
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("free Enter Beta: %v", err)
	}
	commit(t, win)
	if free.Text() != "Beta" || freeCtrl.Selected() != 1 || len(freeSelects) != 1 || freeSelects[0] != 1 {
		t.Errorf("free exact select text=%q selected=%d selects=%v", free.Text(), freeCtrl.Selected(), freeSelects)
	}
	if len(freeCommits) != 2 || freeCommits[1] != [2]any{"Beta", 1} {
		t.Errorf("free commits after Beta = %v", freeCommits)
	}
	// Tab commits free text and moves focus to the next control.
	freeCtrl.SetText("free text")
	commit(t, win)
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyTab, 0); err != nil {
		t.Fatalf("free Tab: %v", err)
	}
	commit(t, win)
	if freeCtrl.Value() != "free text" || freeCtrl.Selected() != -1 || freeCtrl.Open() {
		t.Errorf("free Tab commit value=%q selected=%d open=%v", freeCtrl.Value(), freeCtrl.Selected(), freeCtrl.Open())
	}
	if !freeNext.Focused() {
		t.Errorf("free Tab did not move focus to next control")
	}
	if len(freeCommits) != 3 || freeCommits[2] != [2]any{"free text", -1} {
		t.Errorf("free commits after Tab = %v", freeCommits)
	}
	// Controller SetValue commits arbitrary free text.
	freeCtrl.SetValue("controller text")
	commit(t, win)
	if freeCtrl.Value() != "controller text" || freeCtrl.Selected() != -1 || free.Text() != "controller text" {
		t.Errorf("free SetValue value=%q selected=%d text=%q", freeCtrl.Value(), freeCtrl.Selected(), free.Text())
	}
}

func TestComboboxStatesFilterHookCompactAndRegistry(t *testing.T) {
	app := newTestApp(t, 640, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 520)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))

	// Empty items + custom empty message.
	empty := kit.Combobox(col, fluent.ComboboxItems(), fluent.ComboboxEmptyText("Nothing found"),
		fluent.ComboboxLabel("Empty"), fluent.DebugName("cb.empty"))
	// Loading state shows a trailing arc and a loading popup row.
	loading := kit.Combobox(col, fluent.ComboboxItems(comboboxTestItems()...), fluent.Loading(true),
		fluent.ComboboxLabel("Loading"), fluent.DebugName("cb.load"))
	// Disabled state blocks interaction and reports disabled a11y.
	disabled := kit.Combobox(col, fluent.ComboboxItems(comboboxTestItems()...), fluent.Disabled(),
		fluent.ComboboxLabel("Disabled"), fluent.DebugName("cb.dis"))
	// Invalid state paints the error border and validation icon.
	invalid := kit.Combobox(col, fluent.ComboboxItems(comboboxTestItems()...), fluent.Invalid(),
		fluent.ComboboxLabel("Invalid"), fluent.DebugName("cb.invalid"))
	// Custom filter matches descriptions only.
	customFilter := kit.Combobox(col, fluent.ComboboxItems(
		fluent.ComboboxItem{Label: "Apple", Description: "Red fruit"},
		fluent.ComboboxItem{Label: "Banana", Description: "Yellow fruit"},
	), fluent.ComboboxFilter(func(item fluent.ComboboxItem, query string) bool {
		return strings.HasPrefix(strings.ToLower(item.Description), strings.ToLower(query))
	}), fluent.ComboboxLabel("Filtered"), fluent.DebugName("cb.filter"))
	commit(t, win)
	for _, name := range []string{"cb.load.loading", "cb.invalid.invalid-icon", "cb.dis.underline"} {
		if !hasDebugName(t, win, name) {
			t.Errorf("combobox state missing debug child %q", name)
		}
	}
	if hasDebugName(t, win, "cb.load.chevron") {
		t.Errorf("loading combobox kept chevron instead of loading arc")
	}
	if got := styleColor(debugNodeByName(t, win, "cb.invalid"), "border_color"); got != p.PaletteRedBorder2 {
		t.Errorf("invalid combobox border = %+v, want PaletteRedBorder2", got)
	}
	_ = invalid

	// Empty state popup.
	clickElement(t, win, empty)
	if !debugVisibleByName(t, win, "cb.empty.popup") || !debugVisibleByName(t, win, "cb.empty.popup-empty") {
		t.Fatalf("empty combobox did not show empty row")
	}
	if got := debugNodeByName(t, win, "cb.empty.popup-empty.label")["text"]; got != "Nothing found" {
		t.Errorf("custom empty label = %v, want Nothing found", got)
	}
	if err := win.InjectKey(wenyi.KeyDown, 27, 0); err != nil {
		t.Fatalf("Escape empty: %v", err)
	}
	commit(t, win)

	// Loading popup row.
	clickElement(t, win, loading)
	if !debugVisibleByName(t, win, "cb.load.popup") || !debugVisibleByName(t, win, "cb.load.popup-loading") {
		t.Fatalf("loading combobox did not show loading row")
	}
	if got := debugNodeByName(t, win, "cb.load.popup-loading.label")["text"]; got != "Loading…" {
		t.Errorf("loading label = %v, want Loading…", got)
	}
	if info, _ := elementByDebugName(t, win, "cb.load.popup-loading").A11y(); info.Role != wenyi.A11yRoleStatus {
		t.Errorf("loading row a11y = %+v, want Status", info)
	}
	if debugVisibleByName(t, win, "cb.load.option[0]") {
		t.Errorf("loading state shows options")
	}
	if err := win.InjectKey(wenyi.KeyDown, 27, 0); err != nil {
		t.Fatalf("Escape loading: %v", err)
	}
	commit(t, win)

	// Disabled combobox ignores pointer and keyboard.
	clickElement(t, win, disabled)
	if err := disabled.Focus(); err == nil {
		_ = win.InjectKey(wenyi.KeyDown, 40, 0)
		commit(t, win)
	}
	if debugVisibleByName(t, win, "cb.dis.popup") {
		t.Errorf("disabled combobox opened popup")
	}
	if info, _ := disabled.A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Errorf("disabled combobox flags = %#x, want disabled", info.Flags)
	}

	// Custom filter hook filters by description.
	if err := customFilter.Focus(); err != nil {
		t.Fatalf("focus filtered combobox: %v", err)
	}
	commit(t, win)
	if err := win.InjectText("yellow"); err != nil {
		t.Fatalf("InjectText yellow: %v", err)
	}
	commit(t, win)
	if !debugVisibleByName(t, win, "cb.filter.option[1]") || debugVisibleByName(t, win, "cb.filter.option[0]") {
		t.Errorf("custom description filter did not isolate Banana")
	}
	if err := win.InjectKey(wenyi.KeyDown, 27, 0); err != nil {
		t.Fatalf("Escape custom filter: %v", err)
	}
	commit(t, win)

	// Compact sizing: separate compact Kit with its own namespace.
	compactKit := fluent.New(fluent.WithNamespace("compact"), fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(compactKit); err != nil {
		t.Fatalf("install compact kit: %v", err)
	}
	small := compactKit.Combobox(col, fluent.ComboboxItems(fluent.ComboboxItem{Label: "One"}),
		fluent.SizeSmall, fluent.DebugName("c.cb.small"))
	medium := compactKit.Combobox(col, fluent.ComboboxItems(
		fluent.ComboboxItem{Label: "One", Description: "First"},
		fluent.ComboboxItem{Label: "Two"},
	), fluent.DebugName("c.cb.medium"))
	commit(t, win)
	if r := layoutOf(t, small); r.H != 24 {
		t.Errorf("compact small combobox height = %v, want 24", r.H)
	}
	if r := layoutOf(t, medium); r.H != 28 {
		t.Errorf("compact medium combobox height = %v, want 28", r.H)
	}
	clickElement(t, win, medium)
	if r := layoutOf(t, elementByDebugName(t, win, "c.cb.medium.option[0]")); r.H != 52 {
		t.Errorf("compact description option height = %v, want 52", r.H)
	}
	if r := layoutOf(t, elementByDebugName(t, win, "c.cb.medium.option[1]")); r.H != 28 {
		t.Errorf("compact option height = %v, want 28", r.H)
	}
	if err := win.InjectKey(wenyi.KeyDown, 27, 0); err != nil {
		t.Fatalf("Escape compact: %v", err)
	}
	commit(t, win)

	// Registry factory accepts props/pointers, selects matching Value and
	// rejects unsupported option types.
	reg, err := app.CreateComponent("fluent.combobox", col, &fluent.ComboboxProps{
		Items: []fluent.ComboboxItem{{Label: "Alpha"}, {Label: "Beta"}},
		Value: "beta", Label: "Registry", DebugName: "reg.cb",
	})
	if err != nil {
		t.Fatalf("CreateComponent combobox: %v", err)
	}
	commit(t, win)
	if reg.DebugName() != "reg.cb" || reg.Text() != "Beta" {
		t.Errorf("registry combobox debug=%q text=%q, want reg.cb/Beta", reg.DebugName(), reg.Text())
	}
	if info, _ := reg.A11y(); info.Role != wenyi.A11yRoleTextInput || info.Name != "Registry" {
		t.Errorf("registry combobox a11y = %+v, want TextInput/Registry", info)
	}
	if _, err := app.CreateComponent("fluent.combobox", col, fluent.ButtonProps{}); err == nil {
		t.Errorf("fluent.combobox accepted unsupported options type")
	}
}
