// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestPickerRTLMirrorsLayoutAndChipContent(t *testing.T) {
	app := newTestApp(t, 760, 480)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 760, 480)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))
	tokens := []fluent.PickerToken{
		{ID: "a", Label: "Alpha", Icon: fluent.IconCode},
		{ID: "b", Label: "Beta", Icon: fluent.IconCode},
	}
	ltr := kit.TagPicker(col, fluent.PickerTokens(tokens...), fluent.PickerItems(fluent.PickerItem{Label: "More"}),
		fluent.Width(360), fluent.Invalid(), fluent.DebugName("reg.pick.ltr"))
	rtl := kit.TagPicker(col, fluent.PickerTokens(tokens...), fluent.PickerItems(fluent.PickerItem{Label: "More"}),
		fluent.Width(360), fluent.RTL(), fluent.Invalid(), fluent.DebugName("reg.pick.rtl"))
	commit(t, win)
	ltrRoot := layoutOf(t, ltr)
	rtlRoot := layoutOf(t, rtl)
	ltrChips := layoutOf(t, elementByDebugName(t, win, "reg.pick.ltr.chips"))
	rtlChips := layoutOf(t, elementByDebugName(t, win, "reg.pick.rtl.chips"))
	ltrInput := layoutOf(t, elementByDebugName(t, win, "reg.pick.ltr.input"))
	rtlInput := layoutOf(t, elementByDebugName(t, win, "reg.pick.rtl.input"))
	ltrTok0 := layoutOf(t, elementByDebugName(t, win, "reg.pick.ltr.token[0]"))
	rtlTok0 := layoutOf(t, elementByDebugName(t, win, "reg.pick.rtl.token[0]"))
	ltrTok1 := layoutOf(t, elementByDebugName(t, win, "reg.pick.ltr.token[1]"))
	rtlTok1 := layoutOf(t, elementByDebugName(t, win, "reg.pick.rtl.token[1]"))
	if !(ltrChips.X < ltrInput.X && ltrTok0.X < ltrTok1.X) {
		t.Errorf("LTR layout not left-to-right: chips=%+v input=%+v token0=%+v token1=%+v", ltrChips, ltrInput, ltrTok0, ltrTok1)
	}
	if !(rtlInput.X < rtlChips.X) {
		t.Errorf("RTL input X=%v is not left of chips X=%v (LTR input=%v chips=%v)", rtlInput.X, rtlChips.X, ltrInput.X, ltrChips.X)
	}
	if !(rtlTok0.X > rtlTok1.X) {
		t.Errorf("RTL token order not mirrored: token0=%+v token1=%+v", rtlTok0, rtlTok1)
	}
	if rtlInput.X >= ltrInput.X {
		t.Errorf("RTL input did not move to the left side: ltr=%+v rtl=%+v", ltrInput, rtlInput)
	}
	ltrInvalid := layoutOf(t, elementByDebugName(t, win, "reg.pick.ltr.invalid-icon"))
	rtlInvalid := layoutOf(t, elementByDebugName(t, win, "reg.pick.rtl.invalid-icon"))
	if !(ltrInvalid.X > ltrInput.X && rtlInvalid.X < rtlInput.X) {
		t.Errorf("invalid icon not mirrored: ltrInvalid=%+v ltrInput=%+v rtlInvalid=%+v rtlInput=%+v", ltrInvalid, ltrInput, rtlInvalid, rtlInput)
	}
	// Chip internal leading/remove sides swap in RTL.
	ltrIcon := layoutOf(t, elementByDebugName(t, win, "reg.pick.ltr.token[0].icon"))
	rtlIcon := layoutOf(t, elementByDebugName(t, win, "reg.pick.rtl.token[0].icon"))
	ltrRemove := layoutOf(t, elementByDebugName(t, win, "reg.pick.ltr.token[0].remove"))
	rtlRemove := layoutOf(t, elementByDebugName(t, win, "reg.pick.rtl.token[0].remove"))
	if !(ltrIcon.X < ltrRemove.X) {
		t.Errorf("LTR chip leading icon=%+v not left of remove=%+v", ltrIcon, ltrRemove)
	}
	if !(rtlIcon.X > rtlRemove.X) {
		t.Errorf("RTL chip leading icon=%+v not right of remove=%+v", rtlIcon, rtlRemove)
	}
	if ltrRoot.W != 360 || rtlRoot.W != 360 {
		t.Errorf("picker widths ltr=%v rtl=%v, want 360", ltrRoot.W, rtlRoot.W)
	}
}

func TestPickerOverflowUsesMaxWidthAndGrowAndResize(t *testing.T) {
	app := newTestApp(t, 760, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 760, 520)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	tokens := make([]fluent.PickerToken, 12)
	for i := range tokens {
		tokens[i] = fluent.PickerToken{ID: fmt.Sprintf("t%d", i), Label: fmt.Sprintf("Token %02d", i)}
	}
	maxPicker := kit.TagPicker(col, fluent.PickerTokens(tokens...), fluent.PickerItems(fluent.PickerItem{Label: "More"}),
		fluent.MaxWidth(220), fluent.DebugName("reg.pick.max"))
	commit(t, win)
	commit(t, win)
	maxRoot := layoutOf(t, maxPicker)
	maxChips := layoutOf(t, elementByDebugName(t, win, "reg.pick.max.chips"))
	maxInput := layoutOf(t, elementByDebugName(t, win, "reg.pick.max.input"))
	if maxRoot.W > 220.5 {
		t.Errorf("MaxWidth picker width = %v, want <= 220", maxRoot.W)
	}
	if maxChips.X+maxChips.W > maxRoot.X+maxRoot.W+0.5 || maxInput.X+maxInput.W > maxRoot.X+maxRoot.W+0.5 {
		t.Errorf("MaxWidth overflow escaped root: root=%+v chips=%+v input=%+v", maxRoot, maxChips, maxInput)
	}
	if !debugVisibleByName(t, win, "reg.pick.max.overflow") {
		t.Error("MaxWidth picker did not show overflow chip")
	}

	// Grow picker in a fixed row with a sibling computes its flex share.
	row := kit.Row(col, fluent.Width(500), fluent.Gap(0), fluent.AlignItems(wenyi.AlignCenter))
	kit.Button(row, "Sibling", fluent.Width(120), fluent.DebugName("reg.pick.sib"))
	growPicker := kit.TagPicker(row, fluent.PickerTokens(tokens...), fluent.PickerItems(fluent.PickerItem{Label: "More"}),
		fluent.Grow(), fluent.DebugName("reg.pick.grow"))
	commit(t, win)
	commit(t, win)
	growRoot := layoutOf(t, growPicker)
	growChips := layoutOf(t, elementByDebugName(t, win, "reg.pick.grow.chips"))
	growInput := layoutOf(t, elementByDebugName(t, win, "reg.pick.grow.input"))
	if growRoot.W > 381 || growRoot.W < 370 {
		t.Errorf("Grow picker width = %v, want ~380 flex share", growRoot.W)
	}
	if growChips.X+growChips.W > growRoot.X+growRoot.W+0.5 || growInput.X+growInput.W > growRoot.X+growRoot.W+0.5 {
		t.Errorf("Grow overflow escaped root: root=%+v chips=%+v input=%+v", growRoot, growChips, growInput)
	}

	// Ancestor resize reflows Grow overflow: wider row shows more chips.
	wideRow := wenyi.NewRow(col, wenyi.NewStyle().Display(wenyi.DisplayRow).WidthPercent(100).Gap(0).AlignItems(wenyi.AlignCenter))
	kit.Button(wideRow, "Fixed", fluent.Width(120), fluent.DebugName("reg.pick.resize.sib"))
	resizePicker := kit.TagPicker(wideRow, fluent.PickerTokens(tokens...), fluent.PickerItems(fluent.PickerItem{Label: "More"}),
		fluent.Grow(), fluent.DebugName("reg.pick.resize"))
	commit(t, win)
	commit(t, win)
	countVisible := func(prefix string) int {
		n := 0
		for i := range tokens {
			if debugVisibleByName(t, win, fmt.Sprintf("%s.token[%d]", prefix, i)) {
				n++
			}
		}
		return n
	}
	before := countVisible("reg.pick.resize")
	if err := app.Resize(1100, 520, 1100, 520, 1); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	commit(t, win)
	after := countVisible("reg.pick.resize")
	if after <= before {
		t.Errorf("resize did not reveal more chips: visible %d -> %d", before, after)
	}
	resizeRoot := layoutOf(t, resizePicker)
	resizeInput := layoutOf(t, elementByDebugName(t, win, "reg.pick.resize.input"))
	if resizeInput.X+resizeInput.W > resizeRoot.X+resizeRoot.W+0.5 {
		t.Errorf("resized Grow picker input clipped: input=%+v root=%+v", resizeInput, resizeRoot)
	}
}

func TestPickerFocusedSuggestionDrivesActiveAndEnterSelection(t *testing.T) {
	app := newTestApp(t, 640, 420)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 640, 420)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	items := make([]fluent.PickerItem, 10)
	for i := range items {
		items[i] = fluent.PickerItem{ID: fmt.Sprintf("i%d", i), Label: fmt.Sprintf("Suggestion %02d", i), Disabled: i == 1}
	}
	var ctrl *fluent.PickerController
	kit.TagPicker(col, fluent.PickerItems(items...), fluent.Width(280),
		fluent.PickerControl(func(c *fluent.PickerController) { ctrl = c }), fluent.DebugName("reg.pick.focus"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("picker controller missing")
	}
	input := elementByDebugName(t, win, "reg.pick.focus.input")
	clickElement(t, win, input)
	commit(t, win)
	if opt1 := elementByDebugName(t, win, "reg.pick.focus.option[1]"); opt1 != nil && opt1.Focusable() {
		t.Fatal("disabled suggestion option[1] should not be focusable")
	}
	opt2 := elementByDebugName(t, win, "reg.pick.focus.option[2]")
	if !opt2.Focusable() {
		t.Fatal("option[2] is not focusable")
	}
	if err := opt2.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	info, _ := opt2.A11y()
	if info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("focused option[2] missing Selected flag: %+v", info)
	}
	if got := styleColor(debugNodeByName(t, win, "reg.pick.focus.option[2]"), "background"); got != kit.Palette().SubtleBackgroundHover {
		t.Errorf("focused option[2] background = %+v, want hover highlight", got)
	}
	// Arrow Down continues from the focused index.
	injectCalendarKey(t, win, 40, 0)
	commit(t, win)
	if !elementByDebugName(t, win, "reg.pick.focus.option[3]").Focused() {
		t.Error("Down from focused option[2] did not focus option[3]")
	}
	// Focus option[2] again and Enter adds Suggestion 02, not stale active 0.
	if err := opt2.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	injectCalendarKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	got := ctrl.Tokens()
	if len(got) != 1 || got[0].Label != "Suggestion 02" {
		t.Errorf("Enter on focused option[2] added %v, want Suggestion 02", got)
	}
	// Disabled option[1] cannot be focused.
	disabled := elementByDebugName(t, win, "reg.pick.focus.option[1]")
	if disabled != nil && disabled.Focusable() {
		t.Error("disabled suggestion option is focusable")
	}
}

func TestPickerOverflowMenuExposesAndRemovesCollapsedTokens(t *testing.T) {
	app := newTestApp(t, 700, 480)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 700, 480)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	tokens := make([]fluent.PickerToken, 12)
	for i := range tokens {
		tokens[i] = fluent.PickerToken{ID: fmt.Sprintf("t%d", i), Label: fmt.Sprintf("Token %02d", i)}
	}
	var ctrl *fluent.PickerController
	kit.TagPicker(col, fluent.PickerTokens(tokens...), fluent.PickerItems(fluent.PickerItem{Label: "More"}),
		fluent.Width(220), fluent.PickerControl(func(c *fluent.PickerController) { ctrl = c }), fluent.DebugName("reg.pick.ov"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("picker controller missing")
	}
	overflow := elementByDebugName(t, win, "reg.pick.ov.overflow")
	if overflow == nil || !overflow.Focusable() {
		t.Fatal("+N overflow chip is missing or not focusable")
	}
	if info, _ := overflow.A11y(); info.Role != wenyi.A11yRoleButton || info.Name == "" {
		t.Errorf("overflow chip a11y = %+v, want actionable Button with name", info)
	}
	if err := overflow.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if !overflow.FocusVisible() {
		t.Error("overflow chip focus ring not visible")
	}
	injectCalendarKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if !debugVisibleByName(t, win, "reg.pick.ov.overflow-menu.popup") {
		t.Fatal("Enter on +N chip did not open collapsed-token menu")
	}
	if info, _ := overflow.A11y(); info.Flags&wenyi.A11yFlagExpanded == 0 {
		t.Errorf("overflow chip missing Expanded flag while menu open: %+v", info)
	}
	hiddenBefore := 0
	for i := range tokens {
		if !debugVisibleByName(t, win, fmt.Sprintf("reg.pick.ov.token[%d]", i)) {
			hiddenBefore++
		}
	}
	if hiddenBefore == 0 {
		t.Fatal("no collapsed tokens to expose")
	}
	firstItem := elementByDebugName(t, win, "reg.pick.ov.overflow-menu.item[0]")
	if firstItem == nil || !firstItem.Focused() {
		t.Fatal("collapsed-token menu did not focus first item")
	}
	itemInfo, _ := firstItem.A11y()
	if itemInfo.Role != wenyi.A11yRoleMenuItem || itemInfo.Name == "" {
		t.Errorf("collapsed-token menu item a11y = %+v, want named MenuItem", itemInfo)
	}
	// Activate first hidden token item with Enter; it removes that token.
	firstHiddenIdx := -1
	for i := range tokens {
		if !debugVisibleByName(t, win, fmt.Sprintf("reg.pick.ov.token[%d]", i)) {
			firstHiddenIdx = i
			break
		}
	}
	hiddenLabel := tokens[firstHiddenIdx].Label
	injectCalendarKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if ctrl.Count() != len(tokens)-1 {
		t.Errorf("token count after removing collapsed item = %d, want %d", ctrl.Count(), len(tokens)-1)
	}
	for _, tok := range ctrl.Tokens() {
		if tok.Label == hiddenLabel {
			t.Errorf("collapsed token %q still present after menu removal", hiddenLabel)
		}
	}
	if !debugVisibleByName(t, win, "reg.pick.ov.input") {
		t.Error("input became hidden after removing collapsed token")
	}
	// Compact RTL overflow remains keyboard-accessible and keeps input bounds.
	compactKit := fluent.New(fluent.WithNamespace("compactov"), fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(compactKit); err != nil {
		t.Fatal(err)
	}
	rtl := compactKit.TagPicker(col, fluent.PickerTokens(tokens[:6]...), fluent.PickerItems(fluent.PickerItem{Label: "More"}),
		fluent.RTL(), fluent.Width(170), fluent.DebugName("reg.pick.ov.rtl"))
	commit(t, win)
	rtlOverflow := elementByDebugName(t, win, "reg.pick.ov.rtl.overflow")
	if rtlOverflow == nil || !rtlOverflow.Focusable() {
		t.Fatal("compact RTL overflow chip is not focusable")
	}
	if err := rtlOverflow.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	injectCalendarKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if !debugVisibleByName(t, win, "reg.pick.ov.rtl.overflow-menu.popup") {
		t.Fatal("compact RTL overflow menu did not open from keyboard")
	}
	rtlRoot := layoutOf(t, rtl)
	rtlInput := layoutOf(t, elementByDebugName(t, win, "reg.pick.ov.rtl.input"))
	if rtlInput.X < rtlRoot.X-0.5 || rtlInput.X+rtlInput.W > rtlRoot.X+rtlRoot.W+0.5 {
		t.Errorf("compact RTL input clipped: input=%+v root=%+v", rtlInput, rtlRoot)
	}
}
