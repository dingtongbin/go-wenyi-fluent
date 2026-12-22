// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"
	"time"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestNumberBoxRegistryBoundsAndTypedClamp(t *testing.T) {
	app := newTestApp(t, 640, 420)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 640, 420)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var bounded, unbounded, explicit *fluent.NumberBoxController
	_, err := app.CreateComponent("fluent.numberbox", col, fluent.NumberBoxProps{
		Value: "12", Min: 0, Max: 100, Step: 1, Width: 200,
		OnReady:   func(c *fluent.NumberBoxController) { bounded = c },
		DebugName: "reg.nb.bounded",
	})
	if err != nil {
		t.Fatalf("registry bounded NumberBox: %v", err)
	}
	_, err = app.CreateComponent("fluent.numberbox", col, fluent.NumberBoxProps{
		Value: "12", Width: 200,
		OnReady:   func(c *fluent.NumberBoxController) { unbounded = c },
		DebugName: "reg.nb.unbounded",
	})
	if err != nil {
		t.Fatalf("registry unbounded NumberBox: %v", err)
	}
	_, err = app.CreateComponent("fluent.numberbox", col, fluent.NumberBoxProps{
		Value: "5", Min: 0, MinSet: true, Max: 100, Width: 200,
		OnReady: func(c *fluent.NumberBoxController) { explicit = c }, DebugName: "reg.nb.explicit",
	})
	if err != nil {
		t.Fatalf("registry explicit MinSet NumberBox: %v", err)
	}
	commit(t, win)
	if bounded == nil || unbounded == nil || explicit == nil {
		t.Fatal("NumberBox controllers missing")
	}
	bounded.SetValue(-5)
	if bounded.Value() != 0 || bounded.Text() != "0" {
		t.Errorf("registry Min:0 Max:100 SetValue(-5) = %v/%q, want 0/0", bounded.Value(), bounded.Text())
	}
	bounded.SetText("-5")
	if bounded.Value() != 0 || bounded.Text() != "0" {
		t.Errorf("registry Min:0 Max:100 SetText(-5) = %v/%q, want 0/0", bounded.Value(), bounded.Text())
	}
	input := elementByDebugName(t, win, "reg.nb.bounded.input")
	bounded.SetText("")
	if err := input.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if err := win.InjectText("-7"); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if bounded.Value() != 0 || bounded.Text() != "0" {
		t.Errorf("typed -7 with Min:0 = %v/%q, want 0/0", bounded.Value(), bounded.Text())
	}
	unbounded.SetValue(-5)
	if unbounded.Value() != -5 || unbounded.Text() != "-5" {
		t.Errorf("omitted bounds SetValue(-5) = %v/%q, want -5/-5", unbounded.Value(), unbounded.Text())
	}
	unbounded.SetValue(500)
	if unbounded.Value() != 500 || unbounded.Text() != "500" {
		t.Errorf("omitted bounds SetValue(500) = %v/%q, want 500/500", unbounded.Value(), unbounded.Text())
	}
	explicit.SetValue(-5)
	if explicit.Value() != 0 || explicit.Text() != "0" {
		t.Errorf("MinSet:true Min:0 SetValue(-5) = %v/%q, want 0/0", explicit.Value(), explicit.Text())
	}
}

func TestTimePickerEscapeRestoresCallbacks(t *testing.T) {
	app := newTestApp(t, 640, 460)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 640, 460)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	var changes []time.Time
	var texts []string
	var ctrl *fluent.TimePickerController
	tp := kit.TimePicker(col, fluent.TimePickerValue(time.Date(2026, 1, 2, 15, 0, 0, 0, time.UTC)),
		fluent.Width(220), fluent.OnTimePickerChange(func(v time.Time) { changes = append(changes, v) }),
		fluent.OnTextChange(func(s string) { texts = append(texts, s) }),
		fluent.TimePickerControl(func(c *fluent.TimePickerController) { ctrl = c }), fluent.DebugName("reg.tp.escape"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("TimePicker controller missing")
	}
	input := elementByDebugName(t, win, "reg.tp.escape")
	if err := input.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	injectKey(t, win, 13, 0) // Enter opens popup
	commit(t, win)
	injectKey(t, win, 40, 0) // Down increments hour to 16:00
	commit(t, win)
	if ctrl.Value().Hour() != 16 {
		t.Fatalf("Down did not change hour: %v", ctrl.Value())
	}
	changeCount, textCount := len(changes), len(texts)
	injectKey(t, win, 27, 0) // Escape cancels popup edit
	commit(t, win)
	if ctrl.Value().Hour() != 15 || tp.Text() != "15:00" {
		t.Errorf("Escape restored value/text = %v/%q, want 15:00", ctrl.Value(), tp.Text())
	}
	if len(changes) != changeCount+1 || changes[len(changes)-1].Hour() != 15 {
		t.Errorf("Escape OnChange callbacks = %v, want final 15:00 after %d", changes, changeCount)
	}
	if len(texts) != textCount+1 || texts[len(texts)-1] != "15:00" {
		t.Errorf("Escape OnTextChange callbacks = %v, want final 15:00 after %d", texts, textCount)
	}
	// Escape without edits emits no spurious callbacks.
	changeCount, textCount = len(changes), len(texts)
	injectKey(t, win, 13, 0)
	commit(t, win)
	injectKey(t, win, 27, 0)
	commit(t, win)
	if len(changes) != changeCount || len(texts) != textCount {
		t.Errorf("no-edit Escape emitted callbacks changes=%v texts=%v", changes[changeCount:], texts[textCount:])
	}
	// Input-level Escape follows the same callback behavior while the popup is open.
	injectKey(t, win, 13, 0)
	commit(t, win)
	injectKey(t, win, 40, 0)
	commit(t, win)
	changeCount, textCount = len(changes), len(texts)
	if err := input.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	injectKey(t, win, 27, 0)
	commit(t, win)
	if ctrl.Value().Hour() != 15 || tp.Text() != "15:00" {
		t.Errorf("input Escape restored = %v/%q, want 15:00", ctrl.Value(), tp.Text())
	}
	if len(changes) != changeCount+1 || changes[len(changes)-1].Hour() != 15 ||
		len(texts) != textCount+1 || texts[len(texts)-1] != "15:00" {
		t.Errorf("input Escape callbacks changes=%v texts=%v", changes, texts)
	}
}

func TestColorPickerTypingCommitsOnlyFinalRecent(t *testing.T) {
	app := newTestApp(t, 700, 420)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 700, 420)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	var changes []wenyi.Color
	var recents [][]wenyi.Color
	var ctrl *fluent.ColorPickerController
	cp := kit.ColorPicker(col,
		fluent.ColorPickerValue(wenyi.RGBA(255, 0, 0, 255)),
		fluent.ColorPickerRecentMax(4),
		fluent.OnColorPickerChange(func(c wenyi.Color) { changes = append(changes, c) }),
		fluent.OnColorPickerRecent(func(cs []wenyi.Color) { recents = append(recents, append([]wenyi.Color(nil), cs...)) }),
		fluent.ColorPickerControl(func(c *fluent.ColorPickerController) { ctrl = c }), fluent.DebugName("reg.cp.type"))
	next := kit.Button(col, "Next", fluent.DebugName("reg.cp.type.next"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("ColorPicker controller missing")
	}
	if err := cp.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	ctrl.SetText("") // clear without committing
	commit(t, win)
	if err := win.InjectText("#123"); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if len(changes) != 0 || len(ctrl.Recent()) != 0 {
		t.Fatalf("intermediate valid prefix mutated callbacks/recent: changes=%v recent=%v", changes, ctrl.Recent())
	}
	if err := win.InjectText("456"); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if cp.Text() != "#123456" || ctrl.Value() != wenyi.RGBA(0x12, 0x34, 0x56, 0xFF) {
		t.Errorf("typed final preview text=%q value=%v", cp.Text(), ctrl.Value())
	}
	if len(changes) != 0 || len(ctrl.Recent()) != 0 {
		t.Errorf("typing emitted final callbacks before commit: changes=%v recent=%v", changes, ctrl.Recent())
	}
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	want := wenyi.RGBA(0x12, 0x34, 0x56, 0xFF)
	if len(changes) != 1 || changes[0] != want {
		t.Errorf("Enter commit changes = %v, want one %v", changes, want)
	}
	if got := ctrl.Recent(); len(got) != 1 || got[0] != want {
		t.Errorf("Enter commit recent = %v, want [%v]", got, want)
	}
	if len(recents) != 1 || len(recents[0]) != 1 || recents[0][0] != want {
		t.Errorf("OnColorPickerRecent = %v, want one final commit", recents)
	}
	// Blur commits the final typed color as well.
	if err := cp.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	ctrl.SetText("")
	commit(t, win)
	if err := win.InjectText("#ABCDEF"); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if len(changes) != 1 {
		t.Fatalf("blur setup emitted early changes: %v", changes)
	}
	if err := next.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	want2 := wenyi.RGBA(0xAB, 0xCD, 0xEF, 0xFF)
	if len(changes) != 2 || changes[1] != want2 {
		t.Errorf("blur commit changes = %v, want final %v", changes, want2)
	}
	if got := ctrl.Recent(); len(got) != 2 || got[0] != want2 {
		t.Errorf("blur commit recent = %v, want final first", got)
	}
}

func TestColorPickerPopupScrollAndEmptyState(t *testing.T) {
	app := newTestApp(t, 520, 360)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 520, 360)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	many := make([]wenyi.Color, 200)
	for i := range many {
		many[i] = wenyi.RGBA(uint8(i*3), uint8(255-i*2), uint8(i*5), 255)
	}
	var ctrl *fluent.ColorPickerController
	kit.ColorPicker(col, fluent.ColorPickerPresets(many...), fluent.ColorPickerControl(func(c *fluent.ColorPickerController) { ctrl = c }),
		fluent.DebugName("reg.cp.scroll"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("ColorPicker controller missing")
	}
	ctrl.SetOpen(true)
	commit(t, win)
	popup := elementByDebugName(t, win, "reg.cp.scroll.popup")
	pr := layoutOf(t, popup)
	if pr.Y < 0 || pr.Y+pr.H > 360 {
		t.Errorf("large preset popup %+v escaped viewport", pr)
	}
	scroll := elementByDebugName(t, win, "reg.cp.scroll.swatch-scroll")
	if scroll == nil || scroll.MaxOffset() <= 0 {
		t.Errorf("large preset popup scroll area MaxOffset = %v, want > 0", func() float64 {
			if scroll == nil {
				return 0
			}
			return scroll.MaxOffset()
		}())
	}
	ctrl.SetOpen(false)
	commit(t, win)

	// Empty presets and recent without alpha still open a useful panel.
	var emptyCtrl *fluent.ColorPickerController
	kit.ColorPicker(col, fluent.ColorPickerPresets(), fluent.ColorPickerRecent(),
		fluent.ColorPickerControl(func(c *fluent.ColorPickerController) { emptyCtrl = c }), fluent.DebugName("reg.cp.empty"))
	commit(t, win)
	if emptyCtrl == nil {
		t.Fatal("empty ColorPicker controller missing")
	}
	emptyCtrl.SetOpen(true)
	commit(t, win)
	emptyPopup := elementByDebugName(t, win, "reg.cp.empty.popup")
	er := layoutOf(t, emptyPopup)
	if er.W <= 0 || er.H <= 0 {
		t.Errorf("empty ColorPicker popup rect = %+v, want positive", er)
	}
	if got := debugNodeByName(t, win, "reg.cp.empty.empty")["text"]; got != "No colors available" {
		t.Errorf("empty ColorPicker message = %v, want No colors available", got)
	}
}
