// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestColorPickerParsingFormattingInvalidAndStates(t *testing.T) {
	app := newTestApp(t, 760, 560)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 560)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var changes []wenyi.Color
	var texts []string
	var ctrl *fluent.ColorPickerController
	cp := kit.ColorPicker(col,
		fluent.ColorPickerValue(wenyi.RGBA(255, 0, 0, 255)),
		fluent.ColorPickerLabel("Accent color"),
		fluent.ColorPickerPlaceholder("Enter a color"),
		fluent.OnColorPickerChange(func(c wenyi.Color) { changes = append(changes, c) }),
		fluent.OnTextChange(func(text string) { texts = append(texts, text) }),
		fluent.ColorPickerControl(func(c *fluent.ColorPickerController) { ctrl = c }),
		fluent.DebugName("cp.hex"))
	if ctrl == nil {
		t.Fatalf("ColorPickerControl missing")
	}
	commit(t, win)
	if r := layoutOf(t, cp); r.H != 32 {
		t.Errorf("colorpicker height = %v, want 32", r.H)
	}
	for _, name := range []string{"cp.hex.underline", "cp.hex.swatch", "cp.hex.chevron"} {
		if !hasDebugName(t, win, name) {
			t.Errorf("colorpicker missing debug child %q", name)
		}
	}
	if cp.Text() != "#FF0000" || ctrl.Text() != "#FF0000" {
		t.Errorf("initial text = %q/%q, want #FF0000", cp.Text(), ctrl.Text())
	}
	if info, err := cp.A11y(); err != nil || info.Role != wenyi.A11yRoleTextInput || info.Name != "Accent color" ||
		info.Description != "Enter a color" || info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Errorf("colorpicker a11y = %+v err=%v, want TextInput/Accent color/Enter a color/collapsed", info, err)
	}
	swatch := elementByDebugName(t, win, "cp.hex.swatch")
	if info, err := swatch.A11y(); err != nil || info.Role != wenyi.A11yRoleButton || info.Name != "Choose color" ||
		info.Description != "#FF0000" {
		t.Errorf("swatch trigger a11y = %+v err=%v, want Button/Choose color/#FF0000", info, err)
	}

	// Valid typed hex (with or without #) parses, updates value and emits.
	if err := cp.Focus(); err != nil {
		t.Fatalf("focus colorpicker: %v", err)
	}
	commit(t, win)
	ctrl.SetText("00FF00")
	commit(t, win)
	if got := ctrl.Value(); got != wenyi.RGBA(0, 255, 0, 255) {
		t.Errorf("hex parse value = %+v, want green", got)
	}
	if len(changes) != 1 || changes[0] != wenyi.RGBA(0, 255, 0, 255) {
		t.Errorf("hex change callbacks = %v", changes)
	}
	if info, _ := swatch.A11y(); info.Description != "#00FF00" {
		t.Errorf("swatch description after typed hex = %q, want #00FF00", info.Description)
	}
	// Empty/invalid text shows error styling and keeps the last valid value.
	ctrl.SetText("")
	commit(t, win)
	if got := styleColor(debugNodeByName(t, win, "cp.hex"), "border_color"); got != p.PaletteRedBorder2 {
		t.Errorf("empty text border = %+v, want PaletteRedBorder2", got)
	}
	if !debugVisibleByName(t, win, "cp.hex.invalid-icon") {
		t.Errorf("empty text missing validation icon")
	}
	if ctrl.Value() != wenyi.RGBA(0, 255, 0, 255) || len(changes) != 1 {
		t.Errorf("empty text corrupted value/changes: %v %v", ctrl.Value(), changes)
	}
	if err := win.InjectText("#0000FF"); err != nil {
		t.Fatalf("InjectText hex: %v", err)
	}
	commit(t, win)
	if cp.Text() != "#0000FF" || ctrl.Value() != wenyi.RGBA(0, 0, 255, 255) {
		t.Errorf("typed hex text=%q value=%v", cp.Text(), ctrl.Value())
	}
	if debugVisibleByName(t, win, "cp.hex.invalid-icon") {
		t.Errorf("valid typed hex kept validation icon")
	}
	before := len(changes)
	for _, bad := range []string{"#12", "#GGGGGG", "rgb(300, 0, 0)", "rgba(1, 2, 3, 2)", "hsv(400, 50%, 50%)", "hsv(120, 101%, 50%)", "nope"} {
		ctrl.SetText(bad)
		commit(t, win)
		if got := styleColor(debugNodeByName(t, win, "cp.hex"), "border_color"); got != p.PaletteRedBorder2 {
			t.Errorf("invalid %q border = %+v, want PaletteRedBorder2", bad, got)
		}
		if ctrl.Value() != wenyi.RGBA(0, 0, 255, 255) || len(changes) != before {
			t.Errorf("invalid %q corrupted value/changes: %v %v", bad, ctrl.Value(), changes)
		}
	}
	// Escape discards the uncommitted typed preview and reverts to the last
	// committed value (#00FF00), not the preview (#0000FF).
	if err := cp.Focus(); err != nil {
		t.Fatalf("focus colorpicker 2: %v", err)
	}
	commit(t, win)
	injectCalendarKey(t, win, 27, 0)
	commit(t, win)
	if cp.Text() != "#00FF00" || debugVisibleByName(t, win, "cp.hex.invalid-icon") {
		t.Errorf("Escape revert text=%q invalidVisible=%v", cp.Text(), debugVisibleByName(t, win, "cp.hex.invalid-icon"))
	}

	// RGB format and parsing.
	var rgbCtrl *fluent.ColorPickerController
	rgb := kit.ColorPicker(col,
		fluent.ColorPickerValue(wenyi.RGBA(255, 128, 0, 255)),
		fluent.ColorPickerFormat(fluent.ColorFormatRGB),
		fluent.ColorPickerLabel("RGB"),
		fluent.ColorPickerControl(func(c *fluent.ColorPickerController) { rgbCtrl = c }),
		fluent.DebugName("cp.rgb"))
	commit(t, win)
	if rgb.Text() != "rgb(255, 128, 0)" {
		t.Errorf("rgb format text = %q, want rgb(255, 128, 0)", rgb.Text())
	}
	rgbCtrl.SetText("rgb(0, 255, 0)")
	commit(t, win)
	if rgbCtrl.Value() != wenyi.RGBA(0, 255, 0, 255) {
		t.Errorf("rgb parse value = %+v", rgbCtrl.Value())
	}
	rgbCtrl.SetText("rgba(10, 20, 30, 0.5)") // alpha ignored when Alpha is off
	commit(t, win)
	if rgbCtrl.Value() != wenyi.RGBA(10, 20, 30, 255) {
		t.Errorf("rgb rgba parse without alpha = %+v, want opaque 10/20/30", rgbCtrl.Value())
	}
	rgbCtrl.SetValue(wenyi.RGBA(1, 2, 3, 0))
	commit(t, win)
	if rgb.Text() != "rgb(1, 2, 3)" || rgbCtrl.Value() != wenyi.RGBA(1, 2, 3, 255) {
		t.Errorf("rgb SetValue text=%q value=%v", rgb.Text(), rgbCtrl.Value())
	}
	_ = rgb

	// HSV format and parsing.
	var hsvCtrl *fluent.ColorPickerController
	hsv := kit.ColorPicker(col,
		fluent.ColorPickerValue(wenyi.RGBA(255, 0, 0, 255)),
		fluent.ColorPickerFormat(fluent.ColorFormatHSV),
		fluent.ColorPickerControl(func(c *fluent.ColorPickerController) { hsvCtrl = c }),
		fluent.DebugName("cp.hsv"))
	commit(t, win)
	if hsv.Text() != "hsv(0, 100%, 100%)" {
		t.Errorf("hsv format red = %q, want hsv(0, 100%%, 100%%)", hsv.Text())
	}
	hsvCtrl.SetValue(wenyi.RGBA(0, 255, 0, 255))
	commit(t, win)
	if hsv.Text() != "hsv(120, 100%, 100%)" {
		t.Errorf("hsv format green = %q", hsv.Text())
	}
	hsvCtrl.SetText("hsv(240, 100, 100)")
	commit(t, win)
	if hsvCtrl.Value() != wenyi.RGBA(0, 0, 255, 255) {
		t.Errorf("hsv parse blue = %+v", hsvCtrl.Value())
	}
	hsvCtrl.SetText("hsv(120, 100%, 50%)")
	commit(t, win)
	if hsvCtrl.Value() != wenyi.RGBA(0, 128, 0, 255) {
		t.Errorf("hsv 50%% value = %+v, want 0/128/0", hsvCtrl.Value())
	}
	_ = hsv

	// Alpha-enabled hex formatting/parsing and opacity forcing.
	var alphaCtrl *fluent.ColorPickerController
	alpha := kit.ColorPicker(col,
		fluent.ColorPickerValue(wenyi.RGBA(255, 0, 0, 128)),
		fluent.ColorPickerAlpha(true),
		fluent.ColorPickerControl(func(c *fluent.ColorPickerController) { alphaCtrl = c }),
		fluent.DebugName("cp.alpha"))
	commit(t, win)
	if alpha.Text() != "#FF000080" {
		t.Errorf("alpha hex text = %q, want #FF000080", alpha.Text())
	}
	alphaCtrl.SetText("#F008")
	commit(t, win)
	if alphaCtrl.Value() != wenyi.RGBA(255, 0, 0, 136) {
		t.Errorf("short alpha hex value = %+v, want FF000088", alphaCtrl.Value())
	}
	alphaCtrl.SetText("#F00")
	commit(t, win)
	if alphaCtrl.Value() != wenyi.RGBA(255, 0, 0, 255) {
		t.Errorf("short hex without alpha = %+v, want opaque red", alphaCtrl.Value())
	}
	alphaCtrl.SetValue(wenyi.RGBA(0, 255, 0, 64))
	commit(t, win)
	if alpha.Text() != "#00FF0040" {
		t.Errorf("alpha SetValue text = %q, want #00FF0040", alpha.Text())
	}
	var alphaHSVCtrl *fluent.ColorPickerController
	alphaHSV := kit.ColorPicker(col,
		fluent.ColorPickerValue(wenyi.RGBA(255, 0, 0, 128)),
		fluent.ColorPickerFormat(fluent.ColorFormatHSV),
		fluent.ColorPickerAlpha(true),
		fluent.ColorPickerControl(func(c *fluent.ColorPickerController) { alphaHSVCtrl = c }),
		fluent.DebugName("cp.ahsv"))
	commit(t, win)
	if alphaHSV.Text() != "hsva(0, 100%, 100%, 0.502)" {
		t.Errorf("hsva text = %q, want hsva(0, 100%%, 100%%, 0.502)", alphaHSV.Text())
	}
	alphaHSVCtrl.SetText("hsva(120, 100%, 100%, 0.5)")
	commit(t, win)
	if alphaHSVCtrl.Value() != wenyi.RGBA(0, 255, 0, 128) {
		t.Errorf("hsva parse value = %+v, want 0/255/0/128", alphaHSVCtrl.Value())
	}
	_ = alpha
	_ = alphaHSV

	// Default value is opaque black; Disabled/Invalid states follow input styling.
	defaulted := kit.ColorPicker(col, fluent.DebugName("cp.default"))
	disabled := kit.ColorPicker(col, fluent.ColorPickerValue(wenyi.RGBA(1, 2, 3, 255)), fluent.Disabled(),
		fluent.DebugName("cp.dis"))
	invalid := kit.ColorPicker(col, fluent.ColorPickerValue(wenyi.RGBA(1, 2, 3, 255)), fluent.Invalid(),
		fluent.DebugName("cp.invalid"))
	commit(t, win)
	if defaulted.Text() != "#000000" {
		t.Errorf("default color text = %q, want #000000", defaulted.Text())
	}
	if disabled.Enabled() || elementByDebugName(t, win, "cp.dis.swatch").Enabled() {
		t.Errorf("disabled colorpicker input/swatch still enabled")
	}
	clickElement(t, win, disabled)
	if debugVisibleByName(t, win, "cp.dis.popup") {
		t.Errorf("disabled colorpicker opened popup")
	}
	if info, _ := disabled.A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Errorf("disabled colorpicker flags = %#x, want disabled", info.Flags)
	}
	if got := styleColor(debugNodeByName(t, win, "cp.invalid"), "border_color"); got != p.PaletteRedBorder2 {
		t.Errorf("Invalid() border = %+v, want PaletteRedBorder2", got)
	}
	if !debugVisibleByName(t, win, "cp.invalid.invalid-icon") {
		t.Errorf("Invalid() colorpicker missing validation icon")
	}
	_ = invalid
}

func TestColorPickerPresetsRecentAlphaPopupAndKeyboard(t *testing.T) {
	app := newTestApp(t, 760, 640)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 640)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	presets := []wenyi.Color{
		wenyi.RGBA(255, 0, 0, 255),
		wenyi.RGBA(0, 255, 0, 255),
		wenyi.RGBA(0, 0, 255, 255),
		wenyi.RGBA(0, 0, 0, 255),
		wenyi.RGBA(255, 255, 255, 255),
		wenyi.RGBA(255, 255, 0, 255),
	}
	var changes []wenyi.Color
	var recents [][]wenyi.Color
	var ctrl *fluent.ColorPickerController
	cp := kit.ColorPicker(col,
		fluent.ColorPickerValue(wenyi.RGBA(0, 0, 255, 255)),
		fluent.ColorPickerAlpha(true),
		fluent.ColorPickerPresets(presets...),
		fluent.ColorPickerRecent(wenyi.RGBA(10, 20, 30, 255)),
		fluent.ColorPickerRecentMax(3),
		fluent.ColorPickerLabel("Accent color"),
		fluent.OnColorPickerChange(func(c wenyi.Color) { changes = append(changes, c) }),
		fluent.OnColorPickerRecent(func(colors []wenyi.Color) {
			recents = append(recents, append([]wenyi.Color(nil), colors...))
		}),
		fluent.ColorPickerControl(func(c *fluent.ColorPickerController) { ctrl = c }),
		fluent.DebugName("cp.pop"))
	next := kit.Button(col, "Next", fluent.DebugName("cp.next"))
	commit(t, win)
	if cp.Text() != "#0000FFFF" || ctrl.Value() != wenyi.RGBA(0, 0, 255, 255) {
		t.Errorf("initial alpha hex text=%q value=%v", cp.Text(), ctrl.Value())
	}
	if got := ctrl.Recent(); len(got) != 1 || got[0] != wenyi.RGBA(10, 20, 30, 255) {
		t.Errorf("initial recent = %v", got)
	}

	// Enter on the swatch trigger opens popup and focuses the selected preset
	// (blue index 2).
	swatchTrigger := elementByDebugName(t, win, "cp.pop.swatch")
	if err := swatchTrigger.Focus(); err != nil {
		t.Fatalf("focus swatch trigger: %v", err)
	}
	commit(t, win)
	injectCalendarKey(t, win, 13, 0) // Enter opens
	commit(t, win)
	if !ctrl.Open() || !debugVisibleByName(t, win, "cp.pop.popup") {
		t.Fatalf("Enter did not open colorpicker popup")
	}
	popup := elementByDebugName(t, win, "cp.pop.popup")
	if info, _ := popup.A11y(); info.Role != wenyi.A11yRoleGroup || info.Name != "Accent color" {
		t.Errorf("popup a11y = %+v, want Group/Accent color", info)
	}
	pr := layoutOf(t, popup)
	tr := layoutOf(t, cp)
	if pr.Y < tr.Y+tr.H || pr.X < 0 || pr.X+pr.W > 760 || pr.Y < 0 || pr.Y+pr.H > 640 {
		t.Errorf("popup rect %+v not anchored inside viewport below %+v", pr, tr)
	}
	for _, name := range []string{
		"cp.pop.presets", "cp.pop.presets.header", "cp.pop.presets.grid",
		"cp.pop.preset[0]", "cp.pop.preset[5]", "cp.pop.recent", "cp.pop.recent.header",
		"cp.pop.recent[0]", "cp.pop.alpha-row", "cp.pop.alpha-label", "cp.pop.alpha",
	} {
		if !hasDebugName(t, win, name) {
			t.Errorf("popup missing debug child %q", name)
		}
	}
	blue := elementByDebugName(t, win, "cp.pop.preset[2]")
	if info, _ := blue.A11y(); info.Role != wenyi.A11yRoleButton || info.Name != "Presets #0000FF" ||
		info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("blue preset a11y = %+v, want Button/Presets #0000FF/Selected", info)
	}
	if !blue.Focused() || !blue.FocusVisible() {
		t.Errorf("selected preset not focused on open: focused=%v visible=%v", blue.Focused(), blue.FocusVisible())
	}
	if info, _ := elementByDebugName(t, win, "cp.pop.recent[0]").A11y(); info.Name != "Recent #0A141E" {
		t.Errorf("recent swatch a11y = %+v, want Recent #0A141E", info)
	}
	if info, _ := elementByDebugName(t, win, "cp.pop.alpha").A11y(); info.Role != wenyi.A11yRoleSlider || info.Name != "Alpha" {
		t.Errorf("alpha slider a11y = %+v, want Slider/Alpha", info)
	}

	// Arrow keys navigate swatches; Enter selects the focused swatch, updates
	// recent colors, closes popup and restores input focus.
	injectCalendarKey(t, win, 39, 0) // Right -> black preset index 3
	commit(t, win)
	if !elementByDebugName(t, win, "cp.pop.preset[3]").Focused() {
		t.Errorf("Right did not focus preset[3]")
	}
	injectCalendarKey(t, win, 39, 0) // Right -> white index 4
	injectCalendarKey(t, win, 37, 0) // Left -> black index 3
	commit(t, win)
	if !elementByDebugName(t, win, "cp.pop.preset[3]").Focused() {
		t.Errorf("Left did not return focus to preset[3]")
	}
	injectCalendarKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if ctrl.Open() || debugVisibleByName(t, win, "cp.pop.popup") {
		t.Errorf("Enter on swatch did not close popup")
	}
	if ctrl.Value() != wenyi.RGBA(0, 0, 0, 255) || cp.Text() != "#000000FF" {
		t.Errorf("swatch selection value=%v text=%q, want black", ctrl.Value(), cp.Text())
	}
	if len(changes) != 1 || changes[0] != wenyi.RGBA(0, 0, 0, 255) {
		t.Errorf("swatch changes = %v", changes)
	}
	if !cp.Focused() {
		t.Errorf("swatch selection did not restore input focus")
	}
	gotRecent := ctrl.Recent()
	if len(gotRecent) != 2 || gotRecent[0] != wenyi.RGBA(0, 0, 0, 255) || gotRecent[1] != wenyi.RGBA(10, 20, 30, 255) {
		t.Errorf("recent after black = %v", gotRecent)
	}
	if len(recents) == 0 || len(recents[len(recents)-1]) != 2 || recents[len(recents)-1][0] != wenyi.RGBA(0, 0, 0, 255) {
		t.Errorf("OnColorPickerRecent = %v", recents)
	}

	// Pointer swatch click selects green; recent grows to 3 and caps there.
	clickElement(t, win, elementByDebugName(t, win, "cp.pop.swatch"))
	commit(t, win)
	if !ctrl.Open() {
		t.Fatalf("swatch trigger click did not open popup")
	}
	if !hasDebugName(t, win, "cp.pop.recent[1]") {
		t.Errorf("reopened popup missing updated recent swatches")
	}
	clickElement(t, win, elementByDebugName(t, win, "cp.pop.preset[1]"))
	if ctrl.Open() || ctrl.Value() != wenyi.RGBA(0, 255, 0, 255) || cp.Text() != "#00FF00FF" {
		t.Errorf("green preset selection open=%v value=%v text=%q", ctrl.Open(), ctrl.Value(), cp.Text())
	}
	if !cp.Focused() {
		t.Errorf("pointer swatch selection did not restore input focus")
	}
	if got := ctrl.Recent(); len(got) != 3 || got[0] != wenyi.RGBA(0, 255, 0, 255) || got[1] != wenyi.RGBA(0, 0, 0, 255) {
		t.Errorf("recent after green = %v", got)
	}
	// Selecting red caps recent at RecentMax 3.
	clickElement(t, win, elementByDebugName(t, win, "cp.pop.swatch"))
	commit(t, win)
	clickElement(t, win, elementByDebugName(t, win, "cp.pop.preset[0]"))
	if got := ctrl.Recent(); len(got) != 3 || got[0] != wenyi.RGBA(255, 0, 0, 255) || got[2] != wenyi.RGBA(0, 0, 0, 255) {
		t.Errorf("capped recent = %v", got)
	}

	// Alpha slider updates alpha live without closing the popup.
	clickElement(t, win, elementByDebugName(t, win, "cp.pop.swatch"))
	commit(t, win)
	if !ctrl.Open() {
		t.Fatalf("popup did not reopen for alpha slider")
	}
	alphaSlider := elementByDebugName(t, win, "cp.pop.alpha")
	if err := alphaSlider.SetValue(50); err != nil {
		t.Fatalf("alpha SetValue: %v", err)
	}
	commit(t, win)
	if !ctrl.Open() {
		t.Errorf("alpha slider closed popup")
	}
	if ctrl.Value() != wenyi.RGBA(255, 0, 0, 128) || cp.Text() != "#FF000080" {
		t.Errorf("alpha 50%% value=%v text=%q, want FF000080", ctrl.Value(), cp.Text())
	}
	if len(changes) == 0 || changes[len(changes)-1] != wenyi.RGBA(255, 0, 0, 128) {
		t.Errorf("alpha change callback = %v", changes)
	}
	if err := alphaSlider.SetValue(100); err != nil {
		t.Fatalf("alpha SetValue 100: %v", err)
	}
	commit(t, win)
	if ctrl.Value() != wenyi.RGBA(255, 0, 0, 255) || cp.Text() != "#FF0000FF" {
		t.Errorf("alpha 100%% value=%v text=%q", ctrl.Value(), cp.Text())
	}

	// Escape from focused alpha slider closes and restores input focus.
	if err := alphaSlider.Focus(); err != nil {
		t.Fatalf("focus alpha slider: %v", err)
	}
	commit(t, win)
	injectCalendarKey(t, win, 27, 0)
	commit(t, win)
	if ctrl.Open() || !cp.Focused() {
		t.Errorf("Escape from alpha slider open=%v focused=%v", ctrl.Open(), cp.Focused())
	}
	// Tab from swatch closes popup.
	injectCalendarKey(t, win, 13, 0)
	commit(t, win)
	if !ctrl.Open() {
		t.Fatalf("popup did not reopen for Tab")
	}
	injectCalendarKey(t, win, wenyi.KeyTab, 0)
	commit(t, win)
	if ctrl.Open() {
		t.Errorf("Tab did not close popup")
	}
	// Outside click closes popup.
	if err := cp.Focus(); err != nil {
		t.Fatalf("focus colorpicker 2: %v", err)
	}
	commit(t, win)
	injectCalendarKey(t, win, 13, 0)
	commit(t, win)
	if !ctrl.Open() {
		t.Fatalf("popup did not reopen for outside click")
	}
	if err := win.InjectPointer(wenyi.PointerMove, 720, 600, 0); err != nil {
		t.Fatalf("outside move: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerDown, 720, 600, 1); err != nil {
		t.Fatalf("outside down: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerUp, 720, 600, 1); err != nil {
		t.Fatalf("outside up: %v", err)
	}
	commit(t, win)
	if ctrl.Open() || debugVisibleByName(t, win, "cp.pop.popup") {
		t.Errorf("outside click did not close popup")
	}
	_ = next

	// Controller methods.
	ctrl.SetValue(wenyi.RGBA(1, 2, 3, 64))
	commit(t, win)
	if ctrl.Value() != wenyi.RGBA(1, 2, 3, 64) || cp.Text() != "#01020340" {
		t.Errorf("controller SetValue value=%v text=%q", ctrl.Value(), cp.Text())
	}
	ctrl.SetOpen(true)
	commit(t, win)
	if !ctrl.Open() {
		t.Fatalf("controller SetOpen(true) failed")
	}
	ctrl.Close()
	commit(t, win)
	if ctrl.Open() || !cp.Focused() {
		t.Errorf("controller Close open=%v focused=%v", ctrl.Open(), cp.Focused())
	}
}

func TestColorPickerPopupFlipCompactAndRegistry(t *testing.T) {
	app := newTestApp(t, 480, 300)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 480, 300)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Height(280),
		fluent.AlignItems(wenyi.AlignEnd), fluent.JustifyContent(wenyi.JustifyEnd))

	var ctrl *fluent.ColorPickerController
	cp := kit.ColorPicker(col,
		fluent.ColorPickerValue(wenyi.RGBA(255, 0, 0, 255)),
		fluent.ColorPickerPresets(wenyi.RGBA(255, 0, 0, 255), wenyi.RGBA(0, 255, 0, 255)),
		fluent.ColorPickerControl(func(c *fluent.ColorPickerController) { ctrl = c }),
		fluent.Width(80), fluent.DebugName("cp.flip"))
	commit(t, win)
	if r := layoutOf(t, cp); r.W != 160 {
		t.Errorf("narrow colorpicker width = %v, want input min 160", r.W)
	}
	clickElement(t, win, cp)
	if !ctrl.Open() {
		t.Fatalf("click did not open popup")
	}
	pr := layoutOf(t, elementByDebugName(t, win, "cp.flip.popup"))
	tr := layoutOf(t, cp)
	if pr.Y+pr.H > tr.Y {
		t.Errorf("popup rect %+v did not flip above trigger %+v", pr, tr)
	}
	if pr.X < 4 || pr.X+pr.W > 480-4 || pr.Y < 4 || pr.Y+pr.H > 300-4 {
		t.Errorf("flipped popup %+v outside 480x300 viewport", pr)
	}
	injectCalendarKey(t, win, 27, 0)
	commit(t, win)

	// Compact sizing for field and popup.
	compactKit := fluent.New(fluent.WithNamespace("compact"), fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(compactKit); err != nil {
		t.Fatalf("install compact kit: %v", err)
	}
	small := compactKit.ColorPicker(col, fluent.SizeSmall, fluent.DebugName("c.cp.small"))
	medium := compactKit.ColorPicker(col,
		fluent.ColorPickerPresets(wenyi.RGBA(255, 0, 0, 255), wenyi.RGBA(0, 255, 0, 255)),
		fluent.DebugName("c.cp.medium"))
	commit(t, win)
	if r := layoutOf(t, small); r.H != 24 {
		t.Errorf("compact small colorpicker height = %v, want 24", r.H)
	}
	if r := layoutOf(t, medium); r.H != 28 {
		t.Errorf("compact medium colorpicker height = %v, want 28", r.H)
	}
	clickElement(t, win, medium)
	if !debugVisibleByName(t, win, "c.cp.medium.popup") {
		t.Fatalf("compact colorpicker popup did not open")
	}
	// Compact popup width: 8 cols * 20 + 7 * 4 gap + 16 pad + 2 border = 206.
	if r := layoutOf(t, elementByDebugName(t, win, "c.cp.medium.popup")); r.W != 206 {
		t.Errorf("compact colorpicker popup width = %v, want 206", r.W)
	}
	injectCalendarKey(t, win, 27, 0)
	commit(t, win)

	// Registry factory accepts props/pointers and rejects unsupported types.
	reg, err := app.CreateComponent("fluent.colorpicker", col, &fluent.ColorPickerProps{
		Value: wenyi.RGBA(255, 0, 0, 255), Format: fluent.ColorFormatHex, Label: "Registry color",
		DebugName: "reg.cp",
	})
	if err != nil {
		t.Fatalf("CreateComponent colorpicker: %v", err)
	}
	commit(t, win)
	if reg.DebugName() != "reg.cp" || reg.Text() != "#FF0000" {
		t.Errorf("registry colorpicker debug=%q text=%q", reg.DebugName(), reg.Text())
	}
	if info, _ := reg.A11y(); info.Role != wenyi.A11yRoleTextInput || info.Name != "Registry color" {
		t.Errorf("registry colorpicker a11y = %+v, want TextInput/Registry color", info)
	}
	if _, err := app.CreateComponent("fluent.colorpicker", col, fluent.ButtonProps{}); err == nil {
		t.Errorf("fluent.colorpicker accepted unsupported options type")
	}
}
