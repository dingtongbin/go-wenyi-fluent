// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestDropdownAndComboboxPopupScrollbarAffordance(t *testing.T) {
	app := newTestApp(t, 620, 360)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 620, 360)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	items := make([]fluent.DropdownItem, 30)
	for i := range items {
		items[i] = fluent.DropdownItem{Label: fmt.Sprintf("Item %02d", i)}
	}
	dd := kit.Dropdown(col, fluent.DropdownItems(items...), fluent.Width(200), fluent.DebugName("reg.scroll.dd"))
	short := kit.Dropdown(col, fluent.DropdownItems(fluent.DropdownItem{Label: "One"}, fluent.DropdownItem{Label: "Two"}),
		fluent.Width(200), fluent.DebugName("reg.scroll.ddshort"))
	cbItems := make([]fluent.ComboboxItem, 30)
	for i := range cbItems {
		cbItems[i] = fluent.ComboboxItem{Label: fmt.Sprintf("Value %02d", i)}
	}
	cb := kit.Combobox(col, fluent.ComboboxItems(cbItems...), fluent.Width(200), fluent.DebugName("reg.scroll.cb"))
	commit(t, win)

	clickElement(t, win, dd)
	commit(t, win)
	if !debugVisibleByName(t, win, "reg.scroll.dd.scrollbar") {
		t.Error("long Dropdown popup has no visible scrollbar")
	}
	sb := elementByDebugName(t, win, "reg.scroll.dd.scrollbar")
	maxV := sb.Maximum()
	if maxV <= 0 {
		t.Errorf("Dropdown scrollbar Max = %v, want > 0", maxV)
	}
	if err := sb.SetValue(maxV * 0.5); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if v, _ := sb.Value().(float64); v <= 0 {
		t.Errorf("Dropdown scrollbar value after drag-style set = %v, want > 0", v)
	}
	injectKey(t, win, 27, 0)
	commit(t, win)

	clickElement(t, win, short)
	commit(t, win)
	if debugVisibleByName(t, win, "reg.scroll.ddshort.scrollbar") || hasDebugName(t, win, "reg.scroll.ddshort.scrollbar") {
		t.Error("short Dropdown popup showed a scrollbar")
	}
	injectKey(t, win, 27, 0)
	commit(t, win)

	clickElement(t, win, cb)
	commit(t, win)
	if !debugVisibleByName(t, win, "reg.scroll.cb.scrollbar") {
		t.Error("long Combobox popup has no visible scrollbar")
	}
	csb := elementByDebugName(t, win, "reg.scroll.cb.scrollbar")
	cmax := csb.Maximum()
	if cmax <= 0 {
		t.Errorf("Combobox scrollbar Max = %v, want > 0", cmax)
	}
	if err := csb.SetValue(cmax * 0.5); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if v, _ := csb.Value().(float64); v <= 0 {
		t.Errorf("Combobox scrollbar value after drag-style set = %v, want > 0", v)
	}
}

func TestPickerSuggestionListKeyboardFocusWheelAndScrollbar(t *testing.T) {
	app := newTestApp(t, 640, 380)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 640, 380)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	items := make([]fluent.PickerItem, 30)
	for i := range items {
		items[i] = fluent.PickerItem{ID: fmt.Sprintf("i%d", i), Label: fmt.Sprintf("Suggestion %02d", i)}
	}
	var ctrl *fluent.PickerController
	picker := kit.TagPicker(col, fluent.PickerItems(items...), fluent.Width(260),
		fluent.PickerControl(func(c *fluent.PickerController) { ctrl = c }), fluent.DebugName("reg.pick.scroll"))
	_ = picker
	commit(t, win)
	if ctrl == nil {
		t.Fatal("picker controller missing")
	}
	input := elementByDebugName(t, win, "reg.pick.scroll.input")
	clickElement(t, win, input)
	commit(t, win)
	if !debugVisibleByName(t, win, "reg.pick.scroll.popup") {
		t.Fatal("picker popup did not open")
	}
	if !debugVisibleByName(t, win, "reg.pick.scroll.scrollbar") {
		t.Error("long picker suggestion list has no visible scrollbar")
	}
	opt0 := elementByDebugName(t, win, "reg.pick.scroll.option[0]")
	if !opt0.Focusable() {
		t.Error("suggestion option is not focusable")
	}
	// Keyboard PageDown/End scroll and move the active option.
	injectKey(t, win, 34, 0) // PageDown
	commit(t, win)
	injectKey(t, win, 35, 0) // End
	commit(t, win)
	if info, _ := elementByDebugName(t, win, "reg.pick.scroll.option[29]").A11y(); info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("active last option missing Selected flag: %+v", info)
	}
	sb := elementByDebugName(t, win, "reg.pick.scroll.scrollbar")
	if v, _ := sb.Value().(float64); v <= 0 {
		t.Errorf("picker scrollbar value after End = %v, want > 0", v)
	}
	// Wheel over the popup scrolls and updates the highlighted option.
	popupRect := layoutOf(t, elementByDebugName(t, win, "reg.pick.scroll.popup"))
	beforeWheel, _ := sb.Value().(float64)
	if err := win.InjectWheel(popupRect.X+popupRect.W/2, popupRect.Y+popupRect.H/2, 0, -120, 0); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if v, _ := sb.Value().(float64); v == beforeWheel {
		t.Errorf("wheel did not update picker scrollbar: %v", v)
	}
	// Focusing an option and pressing Enter selects it and restores input focus.
	opt2 := elementByDebugName(t, win, "reg.pick.scroll.option[2]")
	if err := opt2.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if ctrl.Count() != 1 {
		t.Errorf("Enter on focused option count = %d, want 1", ctrl.Count())
	}
	if !input.Focused() {
		t.Error("selection did not restore input focus")
	}
}

func TestPickerTokenOverflowAffordanceCompactAndRTL(t *testing.T) {
	app := newTestApp(t, 700, 420)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 700, 420)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	tokens := make([]fluent.PickerToken, 12)
	for i := range tokens {
		tokens[i] = fluent.PickerToken{ID: fmt.Sprintf("t%d", i), Label: fmt.Sprintf("Token %02d", i)}
	}
	var ctrl *fluent.PickerController
	picker := kit.TagPicker(col, fluent.PickerTokens(tokens...), fluent.PickerItems(fluent.PickerItem{Label: "More"}),
		fluent.Width(220), fluent.PickerControl(func(c *fluent.PickerController) { ctrl = c }), fluent.DebugName("reg.pick.overflow"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("picker controller missing")
	}
	rootRect := layoutOf(t, picker)
	input := elementByDebugName(t, win, "reg.pick.overflow.input")
	inRect := layoutOf(t, input)
	if inRect.X < rootRect.X || inRect.X+inRect.W > rootRect.X+rootRect.W+0.5 || inRect.W < 40 {
		t.Errorf("input clipped after token overflow: input=%+v root=%+v", inRect, rootRect)
	}
	overflow := elementByDebugName(t, win, "reg.pick.overflow.overflow")
	if !overflow.Visible() {
		t.Fatal("token overflow chip is not visible")
	}
	label := debugNodeByName(t, win, "reg.pick.overflow.overflow.label")["text"]
	if s, _ := label.(string); len(s) < 2 || s[0] != '+' {
		t.Errorf("overflow chip text = %q, want +N", label)
	}
	hidden := 0
	for i := range tokens {
		if !debugVisibleByName(t, win, fmt.Sprintf("reg.pick.overflow.token[%d]", i)) {
			hidden++
		}
	}
	if hidden == 0 {
		t.Error("no tokens collapsed into overflow chip")
	}
	// Removing a visible token reveals a hidden one and updates the +N count.
	if !debugVisibleByName(t, win, "reg.pick.overflow.token[0]") {
		t.Fatal("token[0] should be visible")
	}
	clickElement(t, win, elementByDebugName(t, win, "reg.pick.overflow.token[0].remove"))
	commit(t, win)
	if ctrl.Count() != len(tokens)-1 {
		t.Errorf("token count after remove = %d, want %d", ctrl.Count(), len(tokens)-1)
	}
	if got := debugNodeByName(t, win, "reg.pick.overflow.overflow.label")["text"]; got == label {
		t.Errorf("overflow chip count did not update after removal: %v", got)
	}

	// Compact density and RTL preserve overflow/input bounds.
	compactKit := fluent.New(fluent.WithNamespace("compact"), fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(compactKit); err != nil {
		t.Fatal(err)
	}
	rtl := compactKit.TagPicker(col, fluent.PickerTokens(tokens[:6]...), fluent.RTL(), fluent.Width(170),
		fluent.DebugName("reg.pick.rtl"))
	commit(t, win)
	if r := layoutOf(t, rtl); r.H != 28 {
		t.Errorf("compact RTL picker height = %v, want 28", r.H)
	}
	rtlInput := layoutOf(t, elementByDebugName(t, win, "reg.pick.rtl.input"))
	rtlRoot := layoutOf(t, rtl)
	if rtlInput.X < rtlRoot.X-0.5 || rtlInput.X+rtlInput.W > rtlRoot.X+rtlRoot.W+0.5 {
		t.Errorf("RTL input clipped: input=%+v root=%+v", rtlInput, rtlRoot)
	}
	if !debugVisibleByName(t, win, "reg.pick.rtl.overflow") {
		t.Error("compact RTL picker did not show overflow chip")
	}
}
