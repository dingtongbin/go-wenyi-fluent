// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestNumberBoxClampingStepPrecisionCallbacks(t *testing.T) {
	app := newTestApp(t, 640, 420)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 420)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var values []float64
	var texts []string
	var ctrl *fluent.NumberBoxController
	num := kit.NumberBox(col, 5, fluent.Width(240), fluent.Min(0), fluent.Max(10), fluent.Step(1),
		fluent.NumberLabel("Quantity"),
		fluent.OnValueChange(func(v float64) { values = append(values, v) }),
		fluent.OnTextChange(func(v string) { texts = append(texts, v) }),
		fluent.NumberControl(func(c *fluent.NumberBoxController) { ctrl = c }),
		fluent.DebugName("num.box"))
	if ctrl == nil {
		t.Fatalf("NumberControl controller missing")
	}
	commit(t, win)
	if r := layoutOf(t, num); r.H != 32 || r.W != 240 {
		t.Errorf("numberbox layout = %+v, want 240x32", r)
	}
	if got := ctrl.Value(); got != 5 {
		t.Errorf("initial value = %v, want 5", got)
	}
	if got := ctrl.Text(); got != "5" {
		t.Errorf("initial text = %q, want 5", got)
	}

	// Spin buttons step and clamp; disabled at boundaries.
	inc := elementByDebugName(t, win, "num.box.increment")
	dec := elementByDebugName(t, win, "num.box.decrement")
	clickElement(t, win, inc)
	commit(t, win)
	if ctrl.Value() != 6 {
		t.Errorf("after increment = %v, want 6", ctrl.Value())
	}
	clickElement(t, win, dec)
	commit(t, win)
	if ctrl.Value() != 5 {
		t.Errorf("after decrement = %v, want 5", ctrl.Value())
	}
	ctrl.SetValue(100)
	if ctrl.Value() != 10 || ctrl.Text() != "10" {
		t.Errorf("clamp max = %v/%q, want 10/10", ctrl.Value(), ctrl.Text())
	}
	ctrl.Increment()
	if ctrl.Value() != 10 {
		t.Errorf("increment past max = %v, want 10", ctrl.Value())
	}
	ctrl.SetValue(-50)
	if ctrl.Value() != 0 || ctrl.Text() != "0" {
		t.Errorf("clamp min = %v/%q, want 0/0", ctrl.Value(), ctrl.Text())
	}
	ctrl.Decrement()
	if ctrl.Value() != 0 {
		t.Errorf("decrement past min = %v, want 0", ctrl.Value())
	}
	if len(values) == 0 || len(texts) == 0 {
		t.Errorf("change callbacks not invoked: values=%v texts=%v", values, texts)
	}
	if last := values[len(values)-1]; last != 0 {
		t.Errorf("last value callback = %v, want 0", last)
	}

	// Keyboard Up/Down updates value and emits callbacks.
	ctrl.SetValue(4)
	values = nil
	input := elementByDebugName(t, win, "num.box.input")
	if err := input.Focus(); err != nil {
		t.Fatalf("focus number input: %v", err)
	}
	commit(t, win)
	if err := win.InjectKey(wenyi.KeyDown, 38, 0); err != nil { // Up
		t.Fatalf("Up: %v", err)
	}
	commit(t, win)
	if ctrl.Value() != 5 || ctrl.Text() != "5" {
		t.Errorf("Up key = %v/%q, want 5/5", ctrl.Value(), ctrl.Text())
	}
	if len(values) == 0 || values[len(values)-1] != 5 {
		t.Errorf("Up key value callbacks = %v", values)
	}
	if err := win.InjectKey(wenyi.KeyDown, 40, 0); err != nil { // Down
		t.Fatalf("Down: %v", err)
	}
	commit(t, win)
	if ctrl.Value() != 4 {
		t.Errorf("Down key = %v, want 4", ctrl.Value())
	}

	// Accessibility: TextInput name, value now, increment/decrement buttons.
	info, err := input.A11y()
	if err != nil {
		t.Fatalf("number input a11y: %v", err)
	}
	if info.Role != wenyi.A11yRoleTextInput || info.Name != "Quantity" || info.ValueNow != 4 {
		t.Errorf("number input a11y = %+v, want TextInput/Quantity/value 4", info)
	}
	for name, want := range map[string]string{
		"num.box.increment": "Increment",
		"num.box.decrement": "Decrement",
	} {
		ai, err := elementByDebugName(t, win, name).A11y()
		if err != nil || ai.Role != wenyi.A11yRoleButton || ai.Name != want {
			t.Errorf("%s a11y = %+v err=%v, want button/%s", name, ai, err, want)
		}
	}

	// Wheel over the NumberBox steps the value (positive dy decrements).
	if err := win.InjectWheel(layoutOf(t, num).X+20, layoutOf(t, num).Y+16, 0, 1, 0); err != nil {
		t.Fatalf("wheel injection: %v", err)
	}
	commit(t, win)
	if ctrl.Value() != 3 {
		t.Errorf("wheel down value = %v, want 3", ctrl.Value())
	}
	if err := win.InjectWheel(layoutOf(t, num).X+20, layoutOf(t, num).Y+16, 0, -1, 0); err != nil {
		t.Fatalf("wheel up injection: %v", err)
	}
	commit(t, win)
	if ctrl.Value() != 4 {
		t.Errorf("wheel up value = %v, want 4", ctrl.Value())
	}
}

func TestNumberBoxPrecisionFormatInvalidAndCommit(t *testing.T) {
	app := newTestApp(t, 640, 480)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 480)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var ctrl *fluent.NumberBoxController
	decimal := kit.NumberBox(col, 1.25, fluent.Width(240), fluent.Min(0), fluent.Max(10), fluent.Step(0.25),
		fluent.NumberControl(func(c *fluent.NumberBoxController) { ctrl = c }), fluent.DebugName("dec.box"))
	if ctrl.Text() != "1.25" {
		t.Errorf("step-derived precision text = %q, want 1.25", ctrl.Text())
	}
	one := kit.NumberBox(col, 1.25, fluent.Width(240), fluent.Min(0), fluent.Max(10), fluent.Step(0.25),
		fluent.NumberPrecision(1), fluent.DebugName("one.box"))
	formatted := kit.NumberBox(col, 1.25, fluent.Width(240), fluent.Min(0), fluent.Max(10), fluent.Step(0.25),
		fluent.NumberFormat(func(v float64) string { return fmt.Sprintf("%.0f units", v) }),
		fluent.DebugName("fmt.box"))
	invalid := kit.NumberBox(col, 3, fluent.Width(240), fluent.Invalid(), fluent.DebugName("invalid.box"))
	disabled := kit.NumberBox(col, 3, fluent.Width(240), fluent.Disabled(), fluent.DebugName("disabled.box"))
	readOnly := kit.NumberBox(col, 3, fluent.Width(240), fluent.ReadOnly(), fluent.DebugName("readonly.box"))
	noSpin := kit.NumberBox(col, 3, fluent.Width(240), fluent.HideSpinButtons(), fluent.DebugName("nospin.box"))
	commit(t, win)
	if ctrl.Text() != "1.25" {
		t.Errorf("decimal text = %q, want 1.25", ctrl.Text())
	}
	oneCtrl := elementByDebugName(t, win, "one.box.input")
	_ = oneCtrl
	// Format callback output visible in input tree text.
	tree := readTree(t, win)
	if !tree.hasText("1 units") {
		t.Errorf("custom NumberFormat output missing from tree")
	}
	if !tree.hasText("1.3") {
		t.Errorf("NumberPrecision(1) output 1.3 missing from tree")
	}
	_ = decimal
	_ = one
	_ = formatted
	_ = invalid
	_ = disabled
	_ = readOnly
	_ = noSpin

	// Invalid text marks the field invalid and leaves the last valid value
	// unchanged; committing restores the formatted value.
	valuesBefore := ctrl.Value()
	ctrl.SetText("abc")
	commit(t, win)
	if ctrl.Value() != valuesBefore {
		t.Errorf("invalid text changed value %v -> %v", valuesBefore, ctrl.Value())
	}
	if got := ctrl.Text(); got != "abc" {
		t.Errorf("invalid editing text = %q, want abc", got)
	}
	// Focus loss commits and restores formatted last value.
	input := elementByDebugName(t, win, "dec.box.input")
	other := elementByDebugName(t, win, "one.box.input")
	if err := input.Focus(); err != nil {
		t.Fatalf("focus dec input: %v", err)
	}
	if err := other.Focus(); err != nil {
		t.Fatalf("focus other input: %v", err)
	}
	commit(t, win)
	if got := ctrl.Text(); got != "1.25" {
		t.Errorf("committed text after invalid = %q, want 1.25", got)
	}
	if got := ctrl.Value(); got != 1.25 {
		t.Errorf("value after invalid commit = %v, want 1.25", got)
	}
	// Empty text also marks invalid and commits back.
	ctrl.SetText("")
	if got := ctrl.Value(); got != 1.25 {
		t.Errorf("empty text changed value to %v", got)
	}
	ctrl.SetValue(2)
	if ctrl.Text() != "2.00" {
		t.Errorf("SetValue formatted text = %q, want 2.00", ctrl.Text())
	}
}

func TestNumberBoxDisabledReadOnlyCompactAndRegistry(t *testing.T) {
	app := newTestApp(t, 560, 420)
	kit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 560, 420)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))

	var disabledCtrl, readonlyCtrl *fluent.NumberBoxController
	disabled := kit.NumberBox(col, 4, fluent.Width(220), fluent.Disabled(),
		fluent.NumberControl(func(c *fluent.NumberBoxController) { disabledCtrl = c }), fluent.DebugName("disabled.num"))
	readonly := kit.NumberBox(col, 4, fluent.Width(220), fluent.ReadOnly(),
		fluent.NumberControl(func(c *fluent.NumberBoxController) { readonlyCtrl = c }), fluent.DebugName("readonly.num"))
	compact := kit.NumberBox(col, 4, fluent.Width(220), fluent.DebugName("compact.num"))
	regEl, err := app.CreateComponent("fluent.numberbox", col, fluent.NumberBoxProps{
		Value: "12", Min: 0, Max: 100, Step: 5, DebugName: "reg.num",
	})
	if err != nil {
		t.Fatalf("CreateComponent numberbox: %v", err)
	}
	commit(t, win)
	if r := layoutOf(t, compact); r.H != 28 {
		t.Errorf("compact numberbox height = %v, want 28", r.H)
	}
	spin := layoutOf(t, elementByDebugName(t, win, "compact.num.spin"))
	if spin.W <= 0 || spin.H <= 0 || spin.X+spin.W > layoutOf(t, compact).X+layoutOf(t, compact).W {
		t.Errorf("compact spin column %+v outside numberbox %+v", spin, layoutOf(t, compact))
	}
	// Disabled/read-only ignore programmatic and step changes.
	disabledCtrl.SetValue(9)
	disabledCtrl.Increment()
	readonlyCtrl.SetValue(9)
	readonlyCtrl.Increment()
	if disabledCtrl.Value() != 4 || readonlyCtrl.Value() != 4 {
		t.Errorf("disabled/readonly values = %v/%v, want 4/4", disabledCtrl.Value(), readonlyCtrl.Value())
	}
	_ = disabled
	_ = readonly
	if regEl.DebugName() != "reg.num" {
		t.Errorf("registry numberbox debug name = %q, want reg.num", regEl.DebugName())
	}
	requireDebugNames(t, readTree(t, win), "reg.num", "reg.num.input", "reg.num.spin", "reg.num.increment", "reg.num.decrement")
}
