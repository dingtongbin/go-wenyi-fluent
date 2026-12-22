// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestNumberBoxInitialA11yAndUnboundedRange(t *testing.T) {
	app := newTestApp(t, 640, 460)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 640, 460)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var ctrl *fluent.NumberBoxController
	box := kit.NumberBox(col, 7, fluent.NumberLabel("Count"), fluent.Width(200),
		fluent.NumberControl(func(c *fluent.NumberBoxController) { ctrl = c }), fluent.DebugName("reg.num"))
	neg := kit.NumberBox(col, -10, fluent.Width(200), fluent.DebugName("reg.num.neg"))
	var maxCtrl *fluent.NumberBoxController
	maxBox := kit.NumberBox(col, 10, fluent.Max(-5), fluent.Width(200),
		fluent.NumberControl(func(c *fluent.NumberBoxController) { maxCtrl = c }), fluent.DebugName("reg.num.max"))
	bad := kit.NumberBox(col, 3, fluent.Min(0), fluent.Max(-5), fluent.Width(200), fluent.DebugName("reg.num.bad"))
	_ = bad
	_ = neg
	_ = maxBox
	commit(t, win)
	if ctrl == nil || maxCtrl == nil {
		t.Fatal("NumberBox controller missing")
	}
	input := elementByDebugName(t, win, "reg.num.input")
	info, _ := input.A11y()
	if info.Role != wenyi.A11yRoleTextInput || info.Name != "Count" || info.ValueNow != 7 {
		t.Errorf("initial NumberBox a11y = %+v, want TextInput/Count/ValueNow 7", info)
	}
	ctrl.SetValue(9)
	commit(t, win)
	if info, _ := input.A11y(); info.ValueNow != 9 {
		t.Errorf("after SetValue a11y ValueNow = %v, want 9", info.ValueNow)
	}
	if got := elementByDebugName(t, win, "reg.num.neg.input").Text(); got != "-10" {
		t.Errorf("default unbounded negative value text = %q, want -10", got)
	}
	if maxCtrl.Value() != -5 || elementByDebugName(t, win, "reg.num.max.input").Text() != "-5" {
		t.Errorf("Max(-5) without Min value/text = %v/%q, want -5/-5", maxCtrl.Value(), elementByDebugName(t, win, "reg.num.max.input").Text())
	}
	if got := styleColor(debugNodeByName(t, win, "reg.num.bad"), "border_color"); got != kit.Palette().PaletteRedBorder2 {
		t.Errorf("invalid Min/Max border = %+v, want red %+v", got, kit.Palette().PaletteRedBorder2)
	}
	if info, _ := elementByDebugName(t, win, "reg.num.bad.input").A11y(); info.Description == "" {
		t.Errorf("invalid range did not expose an accessible description: %+v", info)
	}
	_ = box
}

func TestDropdownInvalidFocusedBorderLightDark(t *testing.T) {
	for _, dark := range []bool{false, true} {
		kit := fluent.New()
		if dark {
			kit = fluent.New(fluent.WithPalette(fluent.DarkPalette()))
		}
		app := newTestApp(t, 560, 320)
		if err := app.Use(kit); err != nil {
			t.Fatal(err)
		}
		win := newTestWindow(t, app, 560, 320)
		root := resetRoot(t, win, kit.Palette().Background2)
		col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
		invalid := kit.Dropdown(col, fluent.DropdownItems(fluent.DropdownItem{Label: "One"}), fluent.Invalid(),
			fluent.Width(200), fluent.DebugName("reg.dd.invalid"))
		valid := kit.Dropdown(col, fluent.DropdownItems(fluent.DropdownItem{Label: "One"}),
			fluent.Width(200), fluent.DebugName("reg.dd.valid"))
		commit(t, win)
		if err := invalid.Focus(); err != nil {
			t.Fatal(err)
		}
		commit(t, win)
		p := kit.Palette()
		if got := styleColor(debugNodeByName(t, win, "reg.dd.invalid"), "border_color"); got != p.PaletteRedBorder2 {
			t.Errorf("dark=%v invalid focused border = %+v, want red %+v", dark, got, p.PaletteRedBorder2)
		}
		if err := valid.Focus(); err != nil {
			t.Fatal(err)
		}
		commit(t, win)
		if got := styleColor(debugNodeByName(t, win, "reg.dd.valid"), "border_color"); got != p.StrokeFocus2 {
			t.Errorf("dark=%v valid focused border = %+v, want focus %+v", dark, got, p.StrokeFocus2)
		}
	}
}
