// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"math"
	"strings"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestButtonsAppearanceSizeColorAndStates(t *testing.T) {
	app := newTestApp(t, 640, 320)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 320)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10))
	row := kit.Row(col, fluent.Gap(8), fluent.AlignItems(wenyi.AlignCenter))

	clicks := 0
	primary := kit.Button(row, "Save", fluent.ButtonPrimary, fluent.OnClick(func(*wenyi.Element) { clicks++ }))
	secondary := kit.Button(row, "Cancel", fluent.ButtonSecondary)
	subtle := kit.Button(row, "Learn more", fluent.ButtonSubtle)
	outline := kit.Button(row, "Open", fluent.ButtonOutline)
	transparent := kit.Button(row, "Skip", fluent.ButtonTransparent)
	disabled := kit.Button(row, "Off", fluent.ButtonSecondary, fluent.Disabled())

	sizeRow := kit.Row(col, fluent.Gap(8), fluent.AlignItems(wenyi.AlignCenter))
	small := kit.Button(sizeRow, "Small", fluent.ButtonPrimary, fluent.SizeSmall)
	medium := kit.Button(sizeRow, "Medium", fluent.ButtonPrimary)
	large := kit.Button(sizeRow, "Large", fluent.ButtonPrimary, fluent.SizeLarge)
	iconBtn := kit.IconButton(sizeRow, "＋", fluent.ButtonSubtle)

	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	h := func(el *wenyi.Element) float32 { return layoutOf(t, el).H }
	if h(small) != 24 || h(medium) != 32 || h(large) != 40 {
		t.Fatalf("button heights small/medium/large = %v/%v/%v, want 24/32/40", h(small), h(medium), h(large))
	}
	if h(iconBtn) != 32 || layoutOf(t, iconBtn).W != 32 {
		t.Errorf("icon button layout = %+v, want 32x32", layoutOf(t, iconBtn))
	}
	if w := layoutOf(t, small).W; w < 64 {
		t.Errorf("small button width = %v, want >= 64", w)
	}
	if w := layoutOf(t, medium).W; w < 96 {
		t.Errorf("medium button width = %v, want >= 96", w)
	}
	if w := layoutOf(t, large).W; w < 96 {
		t.Errorf("large button width = %v, want >= 96", w)
	}
	if disabled.Enabled() {
		t.Errorf("disabled button reports enabled")
	}
	if err := primary.Activate(); err != nil {
		t.Fatalf("Activate: %v", err)
	}
	if clicks != 1 {
		t.Fatalf("click count = %d, want 1", clicks)
	}

	img := capture(t, win)
	at := func(el *wenyi.Element) wenyi.Color {
		r := layoutOf(t, el)
		return img.at(int(r.X)+8, int(r.Y+r.H/2))
	}
	if got := at(primary); !colorNear(got, p.BrandBackground, 2) {
		t.Errorf("primary background = %+v, want %+v", got, p.BrandBackground)
	}
	if got := at(secondary); !colorNear(got, p.Background1, 2) {
		t.Errorf("secondary background = %+v, want %+v", got, p.Background1)
	}
	if got := at(subtle); !colorNear(got, p.Background2, 3) {
		t.Errorf("subtle background = %+v, want page background %+v", got, p.Background2)
	}
	if got := at(outline); !colorNear(got, p.Background2, 3) {
		t.Errorf("outline background = %+v, want transparent/page %+v", got, p.Background2)
	}
	if got := at(transparent); !colorNear(got, p.Background2, 3) {
		t.Errorf("transparent background = %+v, want page %+v", got, p.Background2)
	}
	if got := at(disabled); !colorNear(got, p.BackgroundDisabled, 2) {
		t.Errorf("disabled background = %+v, want %+v", got, p.BackgroundDisabled)
	}

	// Label colors: the kit pushes Fluent text styles onto native Button labels.
	tree := readTree(t, win)
	saveNode := tree.findTextNode("Save")
	if saveNode == nil {
		t.Fatalf("Save label node missing from tree")
	}
	if got := nodeTextColor(saveNode); got != p.ForegroundOnBrand {
		t.Errorf("primary label color = %+v, want %+v", got, p.ForegroundOnBrand)
	}
	cancelNode := tree.findTextNode("Cancel")
	if cancelNode == nil {
		t.Fatalf("Cancel label node missing from tree")
	}
	if got := nodeTextColor(cancelNode); got != p.Foreground1 {
		t.Errorf("secondary label color = %+v, want %+v", got, p.Foreground1)
	}
	// Semantic ordering of the row.
	if layoutOf(t, primary).X >= layoutOf(t, secondary).X {
		t.Errorf("buttons are not laid out left to right")
	}
}

func TestButtonsDarkPalette(t *testing.T) {
	app := newTestApp(t, 420, 220)
	kit := fluent.New(fluent.WithPalette(fluent.DarkPalette()))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 420, 220)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(8))
	primary := kit.Button(col, "Dark Primary", fluent.ButtonPrimary)
	secondary := kit.Button(col, "Dark Secondary", fluent.ButtonSecondary)
	subtle := kit.Button(col, "Dark Subtle", fluent.ButtonSubtle)
	commit(t, win)
	img := capture(t, win)
	sample := func(el *wenyi.Element) wenyi.Color {
		r := layoutOf(t, el)
		return img.at(int(r.X)+8, int(r.Y+r.H/2))
	}
	if got := sample(primary); !colorNear(got, p.BrandBackground, 2) {
		t.Errorf("dark primary bg = %+v, want %+v", got, p.BrandBackground)
	}
	if got := sample(secondary); !colorNear(got, p.Background1, 2) {
		t.Errorf("dark secondary bg = %+v, want %+v", got, p.Background1)
	}
	if got := sample(subtle); !colorNear(got, p.Background2, 3) {
		t.Errorf("dark subtle bg = %+v, want page %+v", got, p.Background2)
	}
	tree := readTree(t, win)
	for _, label := range []string{"Dark Primary", "Dark Secondary"} {
		node := tree.findTextNode(label)
		if node == nil {
			t.Fatalf("missing %q label", label)
		}
		if got := nodeTextColor(node); got != p.ForegroundOnBrand && got != p.Foreground1 {
			t.Errorf("%s label color = %+v, want light ink", label, got)
		}
		if layoutOf(t, primary).X < 0 {
			t.Errorf("invalid primary layout")
		}
	}
}

func TestTextBoxAndTextArea(t *testing.T) {
	app := newTestApp(t, 560, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 560, 520)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(8))

	box := kit.TextBox(col, "hello", fluent.Placeholder("Name"), fluent.Width(240))
	small := kit.TextBox(col, "small", fluent.SizeSmall, fluent.Width(200))
	large := kit.TextBox(col, "large", fluent.SizeLarge, fluent.Width(260))
	invalid := kit.TextBox(col, "http://bad", fluent.Invalid(), fluent.Width(240))
	disabled := kit.TextBox(col, "locked", fluent.Disabled(), fluent.Width(240))
	readOnly := kit.TextBox(col, "read only", fluent.ReadOnly(), fluent.Width(240))
	password := kit.TextBox(col, "secret", fluent.Password(), fluent.Width(240))
	area := kit.TextArea(col, "", fluent.Placeholder("Notes"), fluent.Width(280), fluent.Height(90))
	areaDefault := kit.TextArea(col, "multi\nline", fluent.Width(280))

	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	h := func(el *wenyi.Element) float32 { return layoutOf(t, el).H }
	if h(box) != 32 || h(small) != 24 || h(large) != 40 {
		t.Errorf("textbox heights = %v/%v/%v, want 32/24/40", h(box), h(small), h(large))
	}
	if h(area) != 90 {
		t.Errorf("explicit textarea height = %v, want 90", h(area))
	}
	if h(areaDefault) < 52 {
		t.Errorf("default textarea height = %v, want >= 52", h(areaDefault))
	}
	if disabled.Enabled() {
		t.Errorf("disabled textbox reports enabled")
	}
	if !readOnly.ReadOnly() {
		t.Errorf("read-only textbox does not report read-only")
	}
	if !password.Secure() {
		t.Errorf("password textbox does not report secure")
	}
	if box.Secure() {
		t.Errorf("plain textbox unexpectedly reports secure")
	}
	if box.Text() != "hello" || box.Placeholder() != "Name" {
		t.Errorf("textbox value/placeholder = %q/%q", box.Text(), box.Placeholder())
	}
	if err := box.SetText("world"); err != nil {
		t.Fatalf("SetText: %v", err)
	}
	if box.Text() != "world" {
		t.Errorf("after SetText value = %q", box.Text())
	}
	if err := box.SetPlaceholder("Full name"); err != nil {
		t.Fatalf("SetPlaceholder: %v", err)
	}
	if box.Placeholder() != "Full name" {
		t.Errorf("after SetPlaceholder = %q", box.Placeholder())
	}
	if err := box.SetReadOnly(true); err != nil || !box.ReadOnly() {
		t.Errorf("SetReadOnly failed: %v", err)
	}
	if err := box.SetReadOnly(false); err != nil {
		t.Fatal(err)
	}
	if err := box.SetValue("typed value"); err != nil || box.Text() != "typed value" {
		t.Errorf("SetValue on textbox failed: %v (%q)", err, box.Text())
	}

	tree := readTree(t, win)
	boxNode := tree.findBoxAt(layoutOf(t, invalid))
	if boxNode == nil {
		t.Fatalf("invalid textbox node not found in tree")
	}
	if got := styleColor(boxNode, "border_color"); got != p.PaletteRedBorder2 {
		t.Errorf("invalid textbox border color = %+v, want %+v", got, p.PaletteRedBorder2)
	}
	boxNode = tree.findBoxAt(layoutOf(t, box))
	if boxNode == nil {
		t.Fatalf("textbox node not found in tree")
	}
	if got := styleColor(boxNode, "border_color"); got != p.Stroke1 {
		t.Errorf("textbox border color = %+v, want Stroke1 %+v", got, p.Stroke1)
	}
	if !tree.hasText("typed value") {
		t.Errorf("updated value not reflected in tree")
	}

	if err := box.Clear(); err != nil || box.Text() != "" {
		t.Errorf("Clear failed: %v (%q)", err, box.Text())
	}
	commit(t, win)
	img := capture(t, win)
	r := layoutOf(t, box)
	if got := img.at(int(r.X)+12, int(r.Y+6)); !colorNear(got, p.Background1, 2) {
		t.Errorf("textbox interior = %+v, want Background1 %+v", got, p.Background1)
	}
}

func TestChoiceControlsOverlayAndCallbacks(t *testing.T) {
	app := newTestApp(t, 620, 420)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 620, 420)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(20), fluent.Gap(12))

	var toggles []bool
	row := kit.Row(col, fluent.Gap(16), fluent.AlignItems(wenyi.AlignCenter))
	cbChecked := kit.Checkbox(row, "Checked", true, fluent.OnChange(func(v bool) { toggles = append(toggles, v) }))
	cbUnchecked := kit.Checkbox(row, "Unchecked", false, fluent.OnChange(func(v bool) { toggles = append(toggles, v) }))
	cbLarge := kit.Checkbox(row, "Large", true, fluent.SizeLarge)
	cbDisabled := kit.Checkbox(row, "Disabled", true, fluent.Disabled())

	switchRow := kit.Row(col, fluent.Gap(16), fluent.AlignItems(wenyi.AlignCenter))
	swOn := kit.Switch(switchRow, "On", true, fluent.OnChange(func(v bool) { toggles = append(toggles, v) }))
	swOff := kit.Switch(switchRow, "Off", false, fluent.OnChange(func(v bool) { toggles = append(toggles, v) }))
	swSmall := kit.Switch(switchRow, "Small", true, fluent.SizeSmall)

	var radios []bool
	radioRow := kit.Row(col, fluent.Gap(16), fluent.AlignItems(wenyi.AlignCenter))
	rA := kit.Radio(radioRow, "A", true, fluent.RadioGroup(42), fluent.OnChange(func(v bool) { radios = append(radios, v) }))
	rB := kit.Radio(radioRow, "B", false, fluent.RadioGroup(42), fluent.OnChange(func(v bool) { radios = append(radios, v) }))
	rDisabled := kit.Radio(radioRow, "Disabled", false, fluent.RadioGroup(43), fluent.Disabled())

	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	if layoutOf(t, cbChecked).H != 32 || layoutOf(t, cbLarge).H != 40 {
		t.Errorf("checkbox heights = %v / %v, want 32 / 40", layoutOf(t, cbChecked).H, layoutOf(t, cbLarge).H)
	}
	if layoutOf(t, swOn).H != 32 || layoutOf(t, swSmall).H != 24 {
		t.Errorf("switch heights = %v / %v, want 32 / 24", layoutOf(t, swOn).H, layoutOf(t, swSmall).H)
	}
	if layoutOf(t, rA).H != 32 {
		t.Errorf("radio height = %v, want 32", layoutOf(t, rA).H)
	}
	if cbDisabled.Enabled() {
		t.Errorf("disabled checkbox reports enabled")
	}
	if rDisabled.Enabled() {
		t.Errorf("disabled radio reports enabled")
	}

	img := capture(t, win)
	indicatorRegion := func(el *wenyi.Element, width float32) wenyi.Rect {
		r := layoutOf(t, el)
		return wenyi.Rect{X: r.X, Y: r.Y, W: width, H: r.H}
	}
	if _, _, ok := img.findColor(indicatorRegion(cbChecked, 28), p.CompoundBrandBackground, 2); !ok {
		t.Errorf("checked checkbox has no brand indicator overlay")
	}
	if _, _, ok := img.findColor(indicatorRegion(cbUnchecked, 28), p.CompoundBrandBackground, 2); ok {
		t.Errorf("unchecked checkbox unexpectedly paints brand indicator")
	}
	if _, _, ok := img.findColor(layoutOf(t, cbLarge), p.CompoundBrandBackground, 2); !ok {
		t.Errorf("large checked checkbox has no brand indicator overlay")
	}
	if _, _, ok := img.findColor(layoutOf(t, swOn), p.CompoundBrandBackground, 2); !ok {
		t.Errorf("checked switch has no brand track overlay")
	}
	if _, _, ok := img.findColor(indicatorRegion(swOff, 56), p.CompoundBrandBackground, 2); ok {
		t.Errorf("unchecked switch unexpectedly paints brand track")
	}
	if _, _, ok := img.findColor(layoutOf(t, swSmall), p.CompoundBrandBackground, 2); !ok {
		t.Errorf("small checked switch has no brand track overlay")
	}
	if _, _, ok := img.findColor(indicatorRegion(rA, 28), p.CompoundBrandForeground1, 2); !ok {
		t.Errorf("checked radio has no brand dot overlay")
	}

	// Toggle and programmatic updates flow through the native events and redraw
	// the Canvas overlays.
	if err := cbChecked.Toggle(); err != nil {
		t.Fatalf("checkbox Toggle: %v", err)
	}
	if cbChecked.Checked() {
		t.Errorf("checkbox still checked after Toggle")
	}
	if err := swOff.Toggle(); err != nil {
		t.Fatalf("switch Toggle: %v", err)
	}
	if !swOff.Checked() {
		t.Errorf("switch not checked after Toggle")
	}
	if err := rB.SetChecked(true); err != nil {
		t.Fatalf("radio SetChecked: %v", err)
	}
	if rA.Checked() || !rB.Checked() {
		t.Errorf("radio group exclusivity failed: A=%v B=%v", rA.Checked(), rB.Checked())
	}
	if len(toggles) == 0 {
		t.Errorf("toggle callbacks not invoked")
	}
	foundRadioTrue := false
	for _, v := range radios {
		if v {
			foundRadioTrue = true
		}
	}
	if !foundRadioTrue {
		t.Errorf("radio callbacks never reported checked=true: %v", radios)
	}
	commit(t, win)
	img2 := capture(t, win)
	if _, _, ok := img2.findColor(indicatorRegion(cbChecked, 28), p.CompoundBrandBackground, 2); ok {
		t.Errorf("unchecked checkbox still paints brand after toggle")
	}
	if _, _, ok := img2.findColor(layoutOf(t, swOff), p.CompoundBrandBackground, 2); !ok {
		t.Errorf("toggled-on switch did not paint brand track")
	}
	if _, _, ok := img2.findColor(indicatorRegion(rA, 28), p.CompoundBrandForeground1, 2); ok {
		t.Errorf("deselected radio still paints brand dot")
	}
	if _, _, ok := img2.findColor(indicatorRegion(rB, 28), p.CompoundBrandForeground1, 2); !ok {
		t.Errorf("newly selected radio did not paint brand dot")
	}
	// Controlled / disabled styling runtime check.
	if err := cbUnchecked.SetChecked(true); err != nil {
		t.Fatal(err)
	}
	if !cbUnchecked.Checked() {
		t.Errorf("SetChecked(true) failed")
	}
}

func TestChoiceOverlayOnSurfaceAndDarkAccent(t *testing.T) {
	// Custom surface masking: the Canvas overlay must cover the native white
	// indicator with the declared OnSurface color.
	app := newTestApp(t, 360, 240)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 360, 240)
	root := resetRoot(t, win, wenyi.RGB(255, 255, 255))
	surface := wenyi.RGB(240, 240, 240)
	cb := kit.Checkbox(root, "On surface", false, fluent.OnSurface(surface))
	commit(t, win)
	img := capture(t, win)
	r := layoutOf(t, cb)
	choice := kit.Design().Metrics.Choice.Medium
	cx := int(r.X) + int(choice.Inset+choice.Indicator/2)
	cy := int(r.Y) + int((choice.Height-choice.Indicator)/2+choice.Indicator/2)
	// The rounded indicator covers the native white box face; its center pixel
	// must be the declared surface color, not the native white.
	px := img.at(cx, cy)
	if !colorNear(px, surface, 1) {
		t.Errorf("checkbox overlay center = %+v, want OnSurface %+v (native indicator not masked)", px, surface)
	}

	// Checkbox mixed state renders the brand dash instead of a check mark.
	cbm := kit.Checkbox(root, "Mixed", false, fluent.Indeterminate())
	commit(t, win)
	imgMixed := capture(t, win)
	if _, _, ok := imgMixed.findColor(layoutOf(t, cbm), kit.Palette().CompoundBrandStroke, 2); !ok {
		t.Errorf("indeterminate checkbox did not render brand mixed indicator")
	}

	// Dark palette accent: checked indicator uses colorCompoundBrandBackground
	// (#479ef5) from webDarkTheme, not the light brand blue.
	app2 := newTestApp(t, 360, 240)
	dk := fluent.New(fluent.WithPalette(fluent.DarkPalette()))
	if err := app2.Use(dk); err != nil {
		t.Fatal(err)
	}
	dp := dk.Palette()
	win2 := newTestWindow(t, app2, 360, 240)
	root2 := resetRoot(t, win2, dp.Background1)
	col := dk.Column(root2, fluent.Padding(16), fluent.Gap(10))
	dcb := dk.Checkbox(col, "Dark check", true)
	dsw := dk.Switch(col, "Dark switch", true)
	commit(t, win2)
	img2 := capture(t, win2)
	if _, _, ok := img2.findColor(layoutOf(t, dcb), dp.CompoundBrandBackground, 2); !ok {
		t.Errorf("dark checked checkbox lacks dark CompoundBrandBackground %+v", dp.CompoundBrandBackground)
	}
	if _, _, ok := img2.findColor(layoutOf(t, dsw), dp.CompoundBrandBackground, 2); !ok {
		t.Errorf("dark switch lacks dark CompoundBrandBackground %+v", dp.CompoundBrandBackground)
	}
	if dp.CompoundBrandBackground == kit.Palette().CompoundBrandBackground {
		t.Fatalf("test setup: dark and light compound brand colors should differ")
	}
}

func TestSliderOverlayGeometryAndUpdates(t *testing.T) {
	app := newTestApp(t, 440, 260)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 440, 260)
	root := resetRoot(t, win, p.Background1)
	col := kit.Column(root, fluent.Padding(20), fluent.Gap(12))

	var values []float64
	slider := kit.Slider(col, 62, fluent.Min(0), fluent.Max(100), fluent.Step(1), fluent.Width(300), fluent.OnValueChange(func(v float64) { values = append(values, v) }))
	small := kit.Slider(col, 20, fluent.SizeSmall, fluent.Width(300))
	disabled := kit.Slider(col, 50, fluent.Width(300), fluent.Disabled())

	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	r := layoutOf(t, slider)
	if r.W != 300 || r.H != 32 {
		t.Errorf("slider layout = %vx%v, want 300x32", r.W, r.H)
	}
	if h := layoutOf(t, small).H; h != 24 {
		t.Errorf("small slider height = %v, want 24", h)
	}
	if disabled.Enabled() {
		t.Errorf("disabled slider reports enabled")
	}
	img := capture(t, win)
	// Canvas content origin is inset by the 1px transparent host border.
	if got := img.at(int(r.X)+30, int(r.Y)+16); !colorNear(got, p.CompoundBrandBackground, 2) {
		t.Errorf("slider progress pixel = %+v, want brand %+v", got, p.CompoundBrandBackground)
	}
	if got := img.at(int(r.X)+260, int(r.Y)+16); !colorNear(got, p.StrokeAccessible, 2) {
		t.Errorf("slider rail pixel = %+v, want StrokeAccessible %+v", got, p.StrokeAccessible)
	}
	rs := layoutOf(t, small)
	if got := img.at(int(rs.X)+20, int(rs.Y)+12); !colorNear(got, p.CompoundBrandBackground, 2) {
		t.Errorf("small slider progress pixel = %+v, want brand", got)
	}
	if got := img.at(int(rs.X)+260, int(rs.Y)+12); !colorNear(got, p.StrokeAccessible, 2) {
		t.Errorf("small slider rail pixel = %+v, want StrokeAccessible", got)
	}

	if err := slider.SetValue(10.0); err != nil {
		t.Fatalf("SetValue: %v", err)
	}
	if len(values) == 0 || values[len(values)-1] != 10 {
		t.Errorf("slider callback values = %v, want last 10", values)
	}
	if v := slider.FloatValue(); v != 10 {
		t.Errorf("slider FloatValue = %v, want 10", v)
	}
	commit(t, win)
	img2 := capture(t, win)
	if got := img2.at(int(r.X)+100, int(r.Y)+16); !colorNear(got, p.StrokeAccessible, 2) {
		t.Errorf("slider rail at 33%% after value=10 = %+v, want rail %+v", got, p.StrokeAccessible)
	}
	if got := img2.at(int(r.X)+15, int(r.Y)+16); !colorNear(got, p.CompoundBrandBackground, 2) {
		t.Errorf("slider progress near start = %+v, want brand", got)
	}

	// Increment/Decrement adjust the value and notify.
	before := slider.FloatValue()
	if err := slider.Increment(); err != nil {
		t.Fatalf("Increment: %v", err)
	}
	if got := slider.FloatValue(); got <= before {
		t.Errorf("Increment did not increase slider value: %v -> %v", before, got)
	}
	if err := slider.Decrement(); err != nil {
		t.Fatalf("Decrement: %v", err)
	}
}

func TestProgressBarAndSpinnerOverlays(t *testing.T) {
	app := newTestApp(t, 480, 380)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 480, 380)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(20), fluent.Gap(12))

	var progressEvents []float64
	bar := kit.ProgressBar(col, 0.5, fluent.Width(300), fluent.ProgressThicknessLarge, fluent.OnValueChange(func(v float64) { progressEvents = append(progressEvents, v) }))
	ind := kit.ProgressBar(col, 0, fluent.Width(300), fluent.Indeterminate(), fluent.ProgressThicknessLarge)
	warn := kit.ProgressBar(col, 0.5, fluent.Width(200), fluent.ProgressThicknessLarge, fluent.ProgressWarning)
	vert := kit.ProgressBar(col, 0.5, fluent.Vertical(), fluent.Width(4), fluent.Height(80), fluent.ProgressThicknessLarge)
	spin := kit.Spinner(col, fluent.SpinnerMedium)

	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	rb := layoutOf(t, bar)
	if rb.W != 300 || rb.H != 4 {
		t.Errorf("progressbar layout = %vx%v, want 300x4", rb.W, rb.H)
	}
	rv := layoutOf(t, vert)
	if rv.W != 4 || rv.H != 80 {
		t.Errorf("vertical progressbar layout = %vx%v, want 4x80", rv.W, rv.H)
	}
	rs := layoutOf(t, spin)
	if rs.W != 32 || rs.H != 32 {
		t.Errorf("spinner layout = %vx%v, want 32x32", rs.W, rs.H)
	}

	img := capture(t, win)
	if got := img.at(int(rb.X)+75, int(rb.Y)+2); !colorNear(got, p.CompoundBrandBackground, 2) {
		t.Errorf("progress fill pixel = %+v, want brand", got)
	}
	if got := img.at(int(rb.X)+230, int(rb.Y)+2); !colorNear(got, p.Background6, 2) {
		t.Errorf("progress track pixel = %+v, want Background6 %+v", got, p.Background6)
	}
	ri := layoutOf(t, ind)
	if got := img.at(int(ri.X)+30, int(ri.Y)+2); !colorNear(got, p.CompoundBrandBackground, 2) {
		t.Errorf("indeterminate segment pixel = %+v, want brand", got)
	}
	if got := img.at(int(ri.X)+240, int(ri.Y)+2); !colorNear(got, p.Background6, 2) {
		t.Errorf("indeterminate track pixel = %+v, want Background6", got)
	}
	rw := layoutOf(t, warn)
	if got := img.at(int(rw.X)+40, int(rw.Y)+2); !colorNear(got, p.PaletteDarkOrangeBackground3, 2) {
		t.Errorf("warning progress pixel = %+v, want %+v", got, p.PaletteDarkOrangeBackground3)
	}
	if got := img.at(int(rv.X)+2, int(rv.Y)+20); !colorNear(got, p.Background6, 2) {
		t.Errorf("vertical progress track pixel = %+v, want Background6", got)
	}
	if got := img.at(int(rv.X)+2, int(rv.Y)+60); !colorNear(got, p.CompoundBrandBackground, 2) {
		t.Errorf("vertical progress fill pixel = %+v, want brand", got)
	}

	// Spinner renders the brand arc via Canvas and rotates on Tick.
	if _, _, ok := img.findColor(rs, p.BrandStroke1, 6); !ok {
		t.Errorf("spinner region has no BrandStroke1 arc pixels")
	}
	if _, _, ok := img.findColor(rs, p.BrandStroke2Contrast, 4); !ok {
		t.Errorf("spinner region has no BrandStroke2Contrast track ring pixels")
	}
	if spin.Err() != nil {
		t.Fatalf("spinner error: %v", spin.Err())
	}
	for i := 0; i < 3; i++ {
		if err := spin.Tick(0.03); err != nil {
			t.Fatalf("spinner Tick: %v", err)
		}
	}
	commit(t, win)
	img2 := capture(t, win)
	if diff := regionDiff(img, img2, rs); diff == 0 {
		t.Errorf("spinner pixels did not change after Tick")
	}

	// SetProgress updates the fill via WY_EVENT_VALUE_CHANGED.
	if err := bar.SetProgress(0.8); err != nil {
		t.Fatalf("SetProgress: %v", err)
	}
	if len(progressEvents) == 0 || math.Abs(progressEvents[len(progressEvents)-1]-0.8) > 1e-6 {
		t.Errorf("progress events = %v, want last 0.8", progressEvents)
	}
	commit(t, win)
	img3 := capture(t, win)
	if got := img3.at(int(rb.X)+210, int(rb.Y)+2); !colorNear(got, p.CompoundBrandBackground, 2) {
		t.Errorf("progress bar at 70%% after SetProgress(0.8) = %+v, want brand", got)
	}
	if got := img3.at(int(rb.X)+285, int(rb.Y)+2); !colorNear(got, p.Background6, 2) {
		t.Errorf("progress bar at 95%% after SetProgress(0.8) = %+v, want Background6", got)
	}
}

func TestBadgeDividerCardFieldInfoBar(t *testing.T) {
	app := newTestApp(t, 660, 640)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 660, 640)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10))

	badge := kit.Badge(col, "New", fluent.BadgeBrand)
	badgeSmall := kit.Badge(col, "Tint", fluent.BadgeTint, fluent.BadgeSuccess, fluent.SizeSmall)
	badgeOutline := kit.Badge(col, "Outline", fluent.BadgeOutline, fluent.BadgeInformative)
	div := kit.Divider(col, fluent.DividerBrand)
	card := kit.Card(col, fluent.CardFilled, fluent.Width(360), fluent.Gap(8))
	_ = kit.Text(card, "Card title", fluent.Subtitle2)
	_ = kit.Text(card, "Card body copy that describes the surface.", fluent.Body1)

	var input *wenyi.Element
	field := kit.Field(col, "Display name", func(slot *wenyi.Element) {
		input = kit.TextBox(slot, "Ada Lovelace")
	}, fluent.Required(), fluent.Hint("Shown on your profile."), fluent.Width(320))

	long := "This message is intentionally long so that it must wrap across several lines inside a narrow Fluent InfoBar and grow the surface height instead of overflowing its bounds."
	info := kit.InfoBar(col, "Heads up", long, fluent.InfoBarInfo, fluent.Dismissible(), fluent.Width(260))

	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	if layoutOf(t, badge).H != 20 {
		t.Errorf("badge height = %v, want 20", layoutOf(t, badge).H)
	}
	if layoutOf(t, badgeSmall).H != 16 {
		t.Errorf("small badge height = %v, want 16", layoutOf(t, badgeSmall).H)
	}
	if layoutOf(t, badgeOutline).H != 20 {
		t.Errorf("outline badge height = %v, want 20", layoutOf(t, badgeOutline).H)
	}
	if layoutOf(t, div).H != 1 {
		t.Errorf("divider height = %v, want 1", layoutOf(t, div).H)
	}
	if w := layoutOf(t, card).W; w != 360 {
		t.Errorf("card width = %v, want 360", w)
	}
	if layoutOf(t, card).H < 60 {
		t.Errorf("card height = %v, want >= 60", layoutOf(t, card).H)
	}
	if input == nil || layoutOf(t, input).Y <= layoutOf(t, field).Y {
		t.Errorf("field control was not placed below the field label")
	}
	infoRect := layoutOf(t, info)
	if infoRect.H < 80 {
		t.Errorf("wrapped InfoBar height = %v, want it to grow across multiple lines", infoRect.H)
	}

	img := capture(t, win)
	if _, _, ok := img.findColor(layoutOf(t, badge), p.BrandBackground, 2); !ok {
		t.Errorf("brand badge background not painted")
	}
	if _, _, ok := img.findColor(layoutOf(t, badgeSmall), p.PaletteGreenBackground1, 1); !ok {
		t.Errorf("tint success badge background not painted")
	}
	if got := img.at(int(layoutOf(t, div).X)+30, int(layoutOf(t, div).Y)); !colorNear(got, p.BrandStroke1, 2) {
		t.Errorf("brand divider pixel = %+v, want %+v", got, p.BrandStroke1)
	}
	cardRect := layoutOf(t, card)
	if got := img.at(int(cardRect.X)+16, int(cardRect.Y)+16); !colorNear(got, p.Background1, 2) {
		t.Errorf("card surface pixel = %+v, want Background1", got)
	}
	// InfoBar interior and semantic WinUI 3 icon: the official WinUI 3
	// informational surface (SystemFillColorAttentionBackground composited over
	// the page) with the severity icon in the palette accent color.
	res := p.WinUI()
	infoBg := blendOver(res.AttentionBackground, p.Background2)
	if _, _, ok := img.findColor(infoRect, infoBg, 2); !ok {
		t.Errorf("info bar background %+v not found", infoBg)
	}
	iconBand := wenyi.Rect{X: infoRect.X + 12, Y: infoRect.Y + 8, W: 28, H: 28}
	if _, _, ok := img.findColor(iconBand, p.BrandBackground, 24); !ok {
		t.Errorf("info bar semantic icon color %+v not found in icon slot", p.BrandBackground)
	}
	// The long message must be laid out over multiple lines inside the bar.
	tree := readTree(t, win)
	textNode := tree.findTextNode(long)
	if textNode == nil {
		t.Fatalf("info bar message node missing")
	}
	if msgRect := nodeLayout(textNode); msgRect.H < 40 {
		t.Errorf("wrapped message height = %v, want at least two lines", msgRect.H)
	}
	if !tree.hasText("Display name *") || !tree.hasText("Shown on your profile.") {
		t.Errorf("field label/hint text missing from tree")
	}
	if !tree.hasText("Card title") || !tree.hasText("Card body copy that describes the surface.") {
		t.Errorf("card text missing from tree")
	}

	// A dismissed InfoBar hides its whole subtree from painting.
	if err := info.SetVisible(false); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	img2 := capture(t, win)
	if _, _, ok := img2.findColor(infoRect, p.BrandBackground2, 2); ok {
		t.Errorf("hidden info bar is still painted")
	}
}

func TestBadgeAppearanceGeometryInvariant(t *testing.T) {
	app := newTestApp(t, 1100, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 1100, 520)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))

	appearances := []struct {
		key        string
		appearance fluent.BadgeAppearance
	}{
		{"default", ""},
		{"filled", fluent.BadgeFilled},
		{"tint", fluent.BadgeTint},
		{"outline", fluent.BadgeOutline},
		{"ghost", fluent.BadgeGhost},
	}
	colors := []struct {
		key   string
		color fluent.BadgeColor
	}{
		{"default", ""},
		{"brand", fluent.BadgeBrand},
		{"danger", fluent.BadgeDanger},
		{"success", fluent.BadgeSuccess},
		{"warning", fluent.BadgeWarning},
		{"important", fluent.BadgeImportant},
		{"informative", fluent.BadgeInformative},
		{"severe", fluent.BadgeSevere},
		{"subtle", fluent.BadgeSubtle},
	}
	elements := make(map[string]*wenyi.Element)
	for _, ac := range appearances {
		row := kit.Row(col, fluent.Gap(fluent.SpacingXS), fluent.AlignItems(wenyi.AlignCenter))
		for _, cc := range colors {
			opts := make([]fluent.BadgeOption, 0, 2)
			if ac.appearance != "" {
				opts = append(opts, ac.appearance)
			}
			if cc.color != "" {
				opts = append(opts, cc.color)
			}
			el := kit.Badge(row, "New", opts...)
			name := "badge." + ac.key + "." + cc.key
			if err := el.SetDebugName(name); err != nil {
				t.Fatalf("SetDebugName(%s): %v", name, err)
			}
			elements[name] = el
		}
	}
	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}

	base := layoutOf(t, elements["badge.default.default"])
	if base.H != 20 {
		t.Fatalf("badge height = %v, want 20", base.H)
	}
	tree := readTree(t, win)
	byName := namedTreeNodes(tree)
	index := badgeTreeIndex(tree)
	for _, ac := range appearances {
		for _, cc := range colors {
			name := "badge." + ac.key + "." + cc.key
			el := elements[name]
			rect := layoutOf(t, el)
			if !near(float64(rect.W), float64(base.W), 0.01) {
				t.Errorf("%s width = %v, want %v (same label across appearances/colors)", name, rect.W, base.W)
			}
			if !near(float64(rect.H), 20, 0.01) {
				t.Errorf("%s height = %v, want 20", name, rect.H)
			}
			node := byName[name]
			if node == nil {
				t.Fatalf("tree missing badge %s", name)
			}
			assertBadgeBorderSlot(t, name, node)
			radius := badgeStyleNumbers(node, "border_radius")
			if len(radius) != 4 || !near(radius[0], 10, 0.01) || !near(radius[1], 10, 0.01) ||
				!near(radius[2], 10, 0.01) || !near(radius[3], 10, 0.01) {
				t.Errorf("%s border radius = %v, want circular 10", name, radius)
			}
			padding := badgeStyleNumbers(node, "padding")
			if len(padding) != 4 || padding[0] != 0 || padding[1] != 6 || padding[2] != 0 || padding[3] != 6 {
				t.Errorf("%s padding = %v, want [0 6 0 6]", name, padding)
			}
			border := styleColor(node, "border_color")
			transparentBorder := ac.key == "filled" || ac.key == "ghost" || ac.key == "default" ||
				(ac.key == "tint" && cc.key == "important")
			if transparentBorder && border.A != 0 {
				t.Errorf("%s border color = %+v, want transparent reserved slot", name, border)
			}
			if !transparentBorder && border.A == 0 {
				t.Errorf("%s visible border color = %+v, want a token stroke", name, border)
			}
			if ac.key == "tint" && cc.key == "brand" && border != p.BrandStroke2 {
				t.Errorf("%s border color = %+v, want BrandStroke2 %+v", name, border, p.BrandStroke2)
			}
			if ac.key == "outline" && cc.key == "brand" && border != p.BrandStroke1 {
				t.Errorf("%s border color = %+v, want BrandStroke1 %+v", name, border, p.BrandStroke1)
			}
			if ac.key == "outline" && cc.key == "important" && border != p.StrokeAccessible {
				t.Errorf("%s border color = %+v, want StrokeAccessible %+v", name, border, p.StrokeAccessible)
			}
			texts := badgeDescendantTextRects(index, badgeTreeID(node))
			if len(texts) != 1 {
				t.Fatalf("%s text nodes = %d, want 1", name, len(texts))
			}
			assertContentCentered(t, name, rect, texts)
			if !near(float64(texts[0].X-rect.X), 7, 0.01) {
				t.Errorf("%s label X offset = %v, want 7 (1px border + 6px padding)", name, texts[0].X-rect.X)
			}
		}
	}
}

func TestBadgeSizesShapesAndIconGeometry(t *testing.T) {
	app := newTestApp(t, 1100, 760)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 1100, 760)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))

	appearances := []struct {
		key        string
		appearance fluent.BadgeAppearance
	}{
		{"filled", fluent.BadgeFilled},
		{"tint", fluent.BadgeTint},
		{"outline", fluent.BadgeOutline},
		{"ghost", fluent.BadgeGhost},
	}
	sizes := []struct {
		key    string
		size   fluent.Size
		height float32
	}{
		{"small", fluent.SizeSmall, 16},
		{"medium", "", 20},
		{"large", fluent.SizeLarge, 24},
		{"xl", fluent.SizeExtraLarge, 32},
	}
	caseEls := make(map[string]*wenyi.Element)
	addCase := func(parent *wenyi.Element, text, name string, opts ...fluent.BadgeOption) *wenyi.Element {
		el := kit.Badge(parent, text, opts...)
		if err := el.SetDebugName(name); err != nil {
			t.Fatalf("SetDebugName(%s): %v", name, err)
		}
		caseEls[name] = el
		return el
	}

	sizeRows := make(map[string]map[string]*wenyi.Element)
	for _, sc := range sizes {
		row := kit.Row(col, fluent.Gap(fluent.SpacingXS), fluent.AlignItems(wenyi.AlignCenter))
		sizeRows[sc.key] = make(map[string]*wenyi.Element)
		for _, ac := range appearances {
			opts := []fluent.BadgeOption{fluent.BadgeImportant, ac.appearance}
			if sc.size != "" {
				opts = append([]fluent.BadgeOption{sc.size}, opts...)
			}
			name := "size." + sc.key + "." + ac.key
			sizeRows[sc.key][ac.key] = addCase(row, "New", name, opts...)
		}
	}

	shapes := []struct {
		key   string
		shape fluent.BadgeShape
	}{
		{"circular", ""},
		{"rounded", fluent.BadgeRounded},
		{"square", fluent.BadgeSquare},
	}
	shapeSizes := []struct {
		key      string
		size     fluent.Size
		height   float32
		circular float32
		rounded  float32
	}{
		{"small", fluent.SizeSmall, 16, 8, fluent.RadiusSmall},
		{"medium", "", 20, 10, fluent.RadiusMedium},
	}
	radiusByName := make(map[string]float32)
	for _, sh := range shapes {
		for _, ss := range shapeSizes {
			row := kit.Row(col, fluent.Gap(fluent.SpacingXS), fluent.AlignItems(wenyi.AlignCenter))
			wantRadius := ss.circular
			if sh.key == "rounded" {
				wantRadius = ss.rounded
			} else if sh.key == "square" {
				wantRadius = 0
			}
			for _, ac := range appearances {
				opts := []fluent.BadgeOption{fluent.BadgeBrand, ac.appearance}
				if ss.size != "" {
					opts = append([]fluent.BadgeOption{ss.size}, opts...)
				}
				if sh.shape != "" {
					opts = append(opts, sh.shape)
				}
				name := "shape." + sh.key + "." + ss.key + "." + ac.key
				addCase(row, "New", name, opts...)
				radiusByName[name] = wantRadius
			}
		}
	}

	iconModes := []struct {
		key      string
		text     string
		icon     fluent.IconName
		wantText int
	}{
		{"label", "New", fluent.IconCheckmark, 2},
		{"icon", "", fluent.IconCheckmark, 1},
	}
	iconRows := make(map[string]map[string]*wenyi.Element)
	for _, mode := range iconModes {
		row := kit.Row(col, fluent.Gap(fluent.SpacingXS), fluent.AlignItems(wenyi.AlignCenter))
		iconRows[mode.key] = make(map[string]*wenyi.Element)
		for _, ac := range appearances {
			opts := []fluent.BadgeOption{fluent.BadgeBrand, ac.appearance, fluent.Icon(mode.icon)}
			name := "icon." + mode.key + "." + ac.key
			iconRows[mode.key][ac.key] = addCase(row, mode.text, name, opts...)
		}
	}

	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	tree := readTree(t, win)
	byName := namedTreeNodes(tree)
	index := badgeTreeIndex(tree)

	for _, sc := range sizes {
		base := layoutOf(t, sizeRows[sc.key]["filled"])
		for _, ac := range appearances {
			name := "size." + sc.key + "." + ac.key
			rect := layoutOf(t, sizeRows[sc.key][ac.key])
			if !near(float64(rect.W), float64(base.W), 0.01) {
				t.Errorf("%s width = %v, want %v", name, rect.W, base.W)
			}
			if !near(float64(rect.H), float64(sc.height), 0.01) {
				t.Errorf("%s height = %v, want %v", name, rect.H, sc.height)
			}
			node := byName[name]
			if node == nil {
				t.Fatalf("tree missing badge %s", name)
			}
			assertBadgeBorderSlot(t, name, node)
			assertContentCentered(t, name, rect, badgeDescendantTextRects(index, badgeTreeID(node)))
		}
	}

	for _, sh := range shapes {
		for _, ss := range shapeSizes {
			base := layoutOf(t, caseEls["shape."+sh.key+"."+ss.key+".filled"])
			for _, ac := range appearances {
				name := "shape." + sh.key + "." + ss.key + "." + ac.key
				rect := layoutOf(t, caseEls[name])
				if !near(float64(rect.W), float64(base.W), 0.01) {
					t.Errorf("%s width = %v, want %v", name, rect.W, base.W)
				}
				if !near(float64(rect.H), float64(ss.height), 0.01) {
					t.Errorf("%s height = %v, want %v", name, rect.H, ss.height)
				}
				node := byName[name]
				if node == nil {
					t.Fatalf("tree missing badge %s", name)
				}
				assertBadgeBorderSlot(t, name, node)
				wantRadius := radiusByName[name]
				radius := badgeStyleNumbers(node, "border_radius")
				if len(radius) != 4 {
					t.Fatalf("%s border radius = %v, want 4 corners", name, radius)
				}
				for i, r := range radius {
					if !near(r, float64(wantRadius), 0.01) {
						t.Errorf("%s corner %d radius = %v, want %v", name, i, r, wantRadius)
					}
				}
				assertContentCentered(t, name, rect, badgeDescendantTextRects(index, badgeTreeID(node)))
			}
		}
	}

	for _, mode := range iconModes {
		base := layoutOf(t, iconRows[mode.key]["filled"])
		for _, ac := range appearances {
			name := "icon." + mode.key + "." + ac.key
			rect := layoutOf(t, iconRows[mode.key][ac.key])
			if !near(float64(rect.W), float64(base.W), 0.01) {
				t.Errorf("%s width = %v, want %v", name, rect.W, base.W)
			}
			if !near(float64(rect.H), 20, 0.01) {
				t.Errorf("%s height = %v, want 20", name, rect.H)
			}
			node := byName[name]
			if node == nil {
				t.Fatalf("tree missing badge %s", name)
			}
			assertBadgeBorderSlot(t, name, node)
			texts := badgeDescendantTextRects(index, badgeTreeID(node))
			if len(texts) != mode.wantText {
				t.Errorf("%s content nodes = %d, want %d", name, len(texts), mode.wantText)
			}
			assertContentCentered(t, name, rect, texts)
		}
	}
}

func assertBadgeBorderSlot(t *testing.T, name string, node map[string]any) {
	t.Helper()
	widths := badgeStyleNumbers(node, "border_width")
	if len(widths) != 4 || widths[0] != 1 || widths[1] != 1 || widths[2] != 1 || widths[3] != 1 {
		t.Errorf("%s border width = %v, want [1 1 1 1] reserved slot", name, widths)
	}
}

func assertContentCentered(t *testing.T, name string, rect wenyi.Rect, content []wenyi.Rect) {
	t.Helper()
	if len(content) == 0 {
		t.Errorf("%s has no content nodes", name)
		return
	}
	x0, y0 := content[0].X, content[0].Y
	x1, y1 := content[0].X+content[0].W, content[0].Y+content[0].H
	for _, r := range content[1:] {
		if r.X < x0 {
			x0 = r.X
		}
		if r.Y < y0 {
			y0 = r.Y
		}
		if r.X+r.W > x1 {
			x1 = r.X + r.W
		}
		if r.Y+r.H > y1 {
			y1 = r.Y + r.H
		}
	}
	if !near(float64((x0+x1)/2), float64(rect.X+rect.W/2), 0.75) {
		t.Errorf("%s content center X = %v, badge center X = %v", name, (x0+x1)/2, rect.X+rect.W/2)
	}
	if !near(float64((y0+y1)/2), float64(rect.Y+rect.H/2), 0.75) {
		t.Errorf("%s content center Y = %v, badge center Y = %v", name, (y0+y1)/2, rect.Y+rect.H/2)
	}
}

func namedTreeNodes(tree *dumpTree) map[string]map[string]any {
	out := make(map[string]map[string]any)
	for _, n := range tree.Nodes {
		if name, _ := n["debug_name"].(string); name != "" {
			out[name] = n
		}
	}
	return out
}

func badgeStyleNumbers(n map[string]any, field string) []float64 {
	style, _ := n["style"].(map[string]any)
	raw, _ := style[field].([]any)
	out := make([]float64, len(raw))
	for i, v := range raw {
		out[i], _ = v.(float64)
	}
	return out
}

func badgeTreeID(n map[string]any) uint64 {
	id, _ := n["id"].(float64)
	return uint64(id)
}

func badgeTreeIndex(tree *dumpTree) map[uint64]map[string]any {
	out := make(map[uint64]map[string]any, len(tree.Nodes))
	for _, n := range tree.Nodes {
		if id, ok := n["id"].(float64); ok {
			out[uint64(id)] = n
		}
	}
	return out
}

func badgeDescendantTextRects(index map[uint64]map[string]any, root uint64) []wenyi.Rect {
	var out []wenyi.Rect
	var visit func(uint64)
	visit = func(id uint64) {
		n := index[id]
		if n == nil {
			return
		}
		if n["kind"] == "text" {
			if text, _ := n["text"].(string); text != "" {
				out = append(out, nodeLayout(n))
			}
		}
		children, _ := n["children"].([]any)
		for _, raw := range children {
			if cid, ok := raw.(float64); ok {
				visit(uint64(cid))
			}
		}
	}
	visit(root)
	return out
}

func TestTabsLazyPanelsAndController(t *testing.T) {
	app := newTestApp(t, 600, 360)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 600, 360)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16))

	builds := [3]int{}
	selected := -1
	var ctl *fluent.TabsController
	items := []fluent.TabItem{
		{Label: "Overview", Content: func(panel *wenyi.Element) {
			builds[0]++
			_ = kit.Text(panel, "Overview panel body", fluent.Body1)
		}},
		{Label: "Controls", Content: func(panel *wenyi.Element) {
			builds[1]++
			_ = kit.Text(panel, "Controls panel body", fluent.Body1)
		}},
		{Label: "Feedback", Content: func(panel *wenyi.Element) {
			builds[2]++
			_ = kit.Text(panel, "Feedback panel body", fluent.Body1)
		}},
	}
	tabsEl := kit.Tabs(col, items,
		fluent.SelectTab(0),
		fluent.OnTabSelect(func(i int) { selected = i }),
		fluent.TabsControl(func(c *fluent.TabsController) { ctl = c }),
	)
	if ctl == nil {
		t.Fatalf("TabsControl callback was not invoked")
	}
	if ctl.Count() != 3 || ctl.Selected() != 0 {
		t.Fatalf("controller state count=%d selected=%d", ctl.Count(), ctl.Selected())
	}
	if builds != [3]int{1, 0, 0} {
		t.Fatalf("initial lazy builds = %v, want [1 0 0]", builds)
	}
	if selected != -1 {
		t.Fatalf("OnSelect fired during initial build: %d", selected)
	}
	commit(t, win)
	tree := readTree(t, win)
	if !tree.hasText("Overview panel body") || tree.hasText("Controls panel body") || tree.hasText("Feedback panel body") {
		t.Errorf("selected panel tree state is wrong")
	}

	ctl.Select(2)
	if ctl.Selected() != 2 || selected != 2 {
		t.Errorf("Select(2): controller=%d callback=%d", ctl.Selected(), selected)
	}
	if builds != [3]int{1, 0, 1} {
		t.Errorf("builds after Select(2) = %v", builds)
	}
	commit(t, win)
	tree = readTree(t, win)
	if !tree.hasText("Feedback panel body") || tree.hasText("Overview panel body") || tree.hasText("Controls panel body") {
		t.Errorf("panel content did not switch to Feedback")
	}
	// Selecting the active tab again is a no-op (no rebuild, no callback).
	ctl.Select(2)
	if builds != [3]int{1, 0, 1} || selected != 2 {
		t.Errorf("re-selecting active tab rebuilt content: %v selected=%d", builds, selected)
	}
	// Out-of-range index clamps.
	ctl.Select(-5)
	if ctl.Selected() != 0 || selected != 0 {
		t.Errorf("Select(-5) clamped to %d (callback %d)", ctl.Selected(), selected)
	}
	if builds[0] != 2 {
		t.Errorf("expected Overview rebuild count 2, got %d", builds[0])
	}
	commit(t, win)
	tree = readTree(t, win)
	if !tree.hasText("Overview panel body") || tree.hasText("Feedback panel body") {
		t.Errorf("tree after clamping does not show Overview panel")
	}
	if tabsEl.Err() != nil {
		t.Errorf("tabs element error: %v", tabsEl.Err())
	}
	if layoutOf(t, tabsEl).W <= 0 || layoutOf(t, tabsEl).H <= 0 {
		t.Errorf("tabs root has invalid layout %+v", layoutOf(t, tabsEl))
	}
}

func TestContentDialogOpenCloseAndScrim(t *testing.T) {
	app := newTestApp(t, 640, 460)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 460)
	root := resetRoot(t, win, p.Background2)

	dialog := kit.ContentDialog(root, "Delete file?",
		"This action cannot be undone. The file will be permanently removed from this device.",
		fluent.ConfirmLabel("Delete"), fluent.CancelLabel("Keep"),
		fluent.DialogBody(func(body *wenyi.Element) {
			kit.Field(body, "Item name", func(slot *wenyi.Element) {
				_ = kit.TextBox(slot, "Quarterly report")
			})
		}),
	)
	if dialog.Open() {
		t.Fatalf("dialog should start closed")
	}
	commit(t, win)
	before := capture(t, win)
	if got := before.at(4, 4); !colorNear(got, p.Background2, 2) {
		t.Fatalf("closed dialog background pixel = %+v, want %+v", got, p.Background2)
	}
	if err := dialog.SetOpen(true); err != nil {
		t.Fatalf("SetOpen(true): %v", err)
	}
	if !dialog.Open() {
		t.Fatalf("dialog Open() false after SetOpen(true)")
	}
	commit(t, win)
	rect := layoutOf(t, dialog)
	if rect.W != 480 || rect.H < 120 {
		t.Errorf("dialog layout = %+v, want width 480 and height >= 120", rect)
	}
	opened := capture(t, win)
	// Scrim composites colorBackgroundOverlay rgba(0,0,0,0.4) over the page.
	got := opened.at(4, 4)
	if colorNear(got, p.Background2, 10) {
		t.Errorf("scrim did not darken the background (pixel %+v)", got)
	}
	expected := uint8(math.Round(float64(p.Background2.R) * 0.6))
	if int(got.R) < int(expected)-4 || int(got.R) > int(expected)+4 {
		t.Errorf("scrim pixel red = %d, want about %d", got.R, expected)
	}
	// Dialog surface uses the WinUI 3 SolidBackgroundFillColorBase chrome; the
	// content layer above it uses LayerFillColorAlt.
	if _, _, ok := opened.findColor(rect, p.WinUI().SolidBackgroundBase, 2); !ok {
		t.Errorf("dialog surface SolidBackgroundFillColorBase not painted")
	}
	contentLayer := blendOver(p.WinUI().LayerFillAlt, p.WinUI().SolidBackgroundBase)
	if _, _, ok := opened.findColor(wenyi.Rect{X: rect.X + 12, Y: rect.Y + 12, W: rect.W - 24, H: 80}, contentLayer, 2); !ok {
		t.Errorf("dialog content layer LayerFillColorAlt (%+v) not painted", contentLayer)
	}
	// The square content layer must be clipped to the rounded inner padding
	// shape; on 1x the 8px corner arc leaves pixel (x+1, y+1) outside the
	// dialog, so it must not show the opaque white content layer.
	corner := opened.at(int(math.Round(float64(rect.X)))+1, int(math.Round(float64(rect.Y)))+1)
	if corner.R > 220 {
		t.Errorf("dialog rounded corner leaked content layer: pixel %+v", corner)
	}
	tree := readTree(t, win)
	for _, marker := range []string{"Delete file?", "permanently removed", "Item name", "Delete", "Keep"} {
		if !tree.hasText(marker) {
			t.Errorf("open dialog tree missing %q", marker)
		}
	}

	if err := dialog.SetOpen(false); err != nil {
		t.Fatalf("SetOpen(false): %v", err)
	}
	if dialog.Open() {
		t.Errorf("dialog still open")
	}
	commit(t, win)
	closed := capture(t, win)
	if got := closed.at(4, 4); !colorNear(got, p.Background2, 2) {
		t.Errorf("after close background pixel = %+v, want %+v", got, p.Background2)
	}

	// DialogOpen option opens initially and DismissDialog closes.
	openedDialog := kit.ContentDialog(root, "Initially open", "Opened at creation.", fluent.DialogOpen(true))
	commit(t, win)
	if !openedDialog.Open() {
		t.Errorf("DialogOpen(true) did not open dialog")
	}
	rect2 := layoutOf(t, openedDialog)
	if rect2.W != 480 {
		t.Errorf("default dialog width = %v, want 480", rect2.W)
	}
	if err := openedDialog.SetOpen(false); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if openedDialog.Open() {
		t.Errorf("second dialog still open after close")
	}
	// DismissDialog helper.
	if err := openedDialog.SetOpen(true); err != nil {
		t.Fatal(err)
	}
	fluent.DismissDialog(openedDialog)
	if openedDialog.Open() {
		t.Errorf("DismissDialog did not close the dialog")
	}
}

func TestTooltipAnchorColorsAndOpenState(t *testing.T) {
	app := newTestApp(t, 560, 380)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 560, 380)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(24), fluent.Gap(16))
	anchor := kit.Button(col, "Hover me", fluent.ButtonSecondary)
	tip := kit.Tooltip(col, "Helpful tooltip", fluent.Anchor(anchor))
	anchor2 := kit.Button(col, "Inverted", fluent.ButtonSecondary)
	tip2 := kit.Tooltip(col, "Inverted tip", fluent.Anchor(anchor2), fluent.Inverted())

	commit(t, win)
	tree := readTree(t, win)
	normal := tree.findTextNode("Helpful tooltip")
	if normal == nil {
		t.Fatalf("tooltip text node missing")
	}
	if got := nodeTextColor(normal); got != p.Foreground1 {
		t.Errorf("normal tooltip text color = %+v, want Foreground1 %+v", got, p.Foreground1)
	}
	invertedText := tree.findTextNode("Inverted tip")
	if invertedText == nil {
		t.Fatalf("inverted tooltip text node missing")
	}
	if got := nodeTextColor(invertedText); got != p.ForegroundStaticInverted {
		t.Errorf("inverted tooltip text color = %+v, want %+v", got, p.ForegroundStaticInverted)
	}
	// Locate the inverted tooltip host surface through its text node parent.
	parentID := invertedText["parent"]
	for _, n := range tree.Nodes {
		if n["id"] == parentID {
			if got := styleColor(n, "background"); got != p.BackgroundStatic {
				t.Errorf("inverted tooltip background = %+v, want BackgroundStatic %+v", got, p.BackgroundStatic)
			}
		}
	}

	if err := tip.SetOpen(true); err != nil {
		t.Fatalf("tooltip SetOpen(true): %v", err)
	}
	commit(t, win)
	tipRect := layoutOf(t, tip)
	if tipRect.W <= 0 || tipRect.H <= 0 {
		t.Fatalf("open tooltip has empty layout %+v", tipRect)
	}
	if tipRect.H < 26 || tipRect.H > 40 {
		t.Errorf("tooltip height = %v, want compact single-line tooltip", tipRect.H)
	}
	img := capture(t, win)
	if _, _, ok := img.findColor(tipRect, p.Background1, 2); !ok {
		t.Errorf("tooltip surface Background1 not painted")
	}
	if err := tip.SetOpen(false); err != nil {
		t.Fatalf("tooltip SetOpen(false): %v", err)
	}
	commit(t, win)
	closedTree := readTree(t, win)
	closedText := closedTree.findTextNode("Helpful tooltip")
	if closedText == nil {
		t.Fatalf("closed tooltip text node missing")
	}
	foundHidden := false
	for _, n := range closedTree.Nodes {
		if n["id"] == closedText["parent"] {
			if st, ok := n["style"].(map[string]any); ok {
				if disp, ok := st["display"].(float64); ok && int(disp) == 3 {
					foundHidden = true
				}
			}
		}
	}
	if !foundHidden {
		t.Errorf("closed tooltip host is not display:none")
	}
	if tip2.Err() != nil || tip.Err() != nil {
		t.Errorf("tooltip errors: %v / %v", tip.Err(), tip2.Err())
	}
}

func TestCardsSurfacesStacksAndTypography(t *testing.T) {
	app := newTestApp(t, 700, 460)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 700, 460)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12))

	row := kit.Row(col, fluent.Gap(12), fluent.AlignItems(wenyi.AlignCenter))
	c1 := kit.Card(row, fluent.CardFilled, fluent.SizeSmall)
	_ = kit.Text(c1, "Small card", fluent.Body1)
	c2 := kit.Card(row, fluent.CardFilledAlternative, fluent.SizeLarge)
	_ = kit.Text(c2, "Large card", fluent.Body1)
	c3 := kit.Card(row, fluent.CardOutline, fluent.Selected(true))
	_ = kit.Text(c3, "Outline selected", fluent.Body1)
	c4 := kit.Card(row, fluent.CardSubtle)
	_ = kit.Text(c4, "Subtle card", fluent.Body1)
	clicked := 0
	c5 := kit.Card(row, fluent.CardOutline, fluent.Interactive(), fluent.Selected(true),
		fluent.OnClick(func(*wenyi.Element) { clicked++ }))
	_ = kit.Text(c5, "Interactive card", fluent.Body1)

	surface := kit.Surface(col, fluent.Width(240), fluent.Padding(12))
	_ = kit.Text(surface, "Surface panel", fluent.Body1)

	textCol := kit.Column(col, fluent.Gap(2))
	longPara := strings.Repeat("Fluent typography wraps inside its container. ", 6)
	wrapped := kit.Text(textCol, longPara, fluent.Body1)
	title := kit.Text(textCol, "Display", fluent.Title2)
	caption := kit.Text(textCol, "CAPTION", fluent.Caption1Strong)
	roleText := kit.Text(textCol, "Role selected", fluent.Subtitle1)

	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	r1, r2, r3, r4 := layoutOf(t, c1), layoutOf(t, c2), layoutOf(t, c3), layoutOf(t, c4)
	if r1.H >= r2.H {
		t.Errorf("small card (%v) should be shorter than large card (%v)", r1.H, r2.H)
	}
	if r3.X <= r1.X || r4.X <= r3.X || r2.X <= r1.X {
		t.Errorf("cards are not laid out left to right: %v %v %v %v", r1.X, r2.X, r3.X, r4.X)
	}
	wr := layoutOf(t, wrapped)
	if wr.W <= 0 || wr.H < 40 {
		t.Errorf("wrapped paragraph layout = %+v, want multiple wrapped lines", wr)
	}
	if layoutOf(t, title).H != 36 {
		t.Errorf("Title2 height = %v, want lineHeight 36", layoutOf(t, title).H)
	}
	if layoutOf(t, caption).H != 16 {
		t.Errorf("Caption1Strong height = %v, want lineHeight 16", layoutOf(t, caption).H)
	}
	if r4.H <= 0 || layoutOf(t, surface).W != 240 {
		t.Errorf("surface layout = %+v", layoutOf(t, surface))
	}
	img := capture(t, win)
	if got := img.at(int(r1.X)+6, int(r1.Y)+6); !colorNear(got, p.Background1, 2) {
		t.Errorf("filled card background = %+v, want Background1", got)
	}
	if got := img.at(int(r2.X)+6, int(r2.Y)+6); !colorNear(got, p.Background2, 2) {
		t.Errorf("filled-alternative card background = %+v, want Background2", got)
	}
	if _, _, ok := img.findColor(layoutOf(t, surface), p.Background1, 2); !ok {
		t.Errorf("surface Background1 not painted")
	}
	// Typography role metadata.
	bodySpec := fluent.Typography(fluent.Body1)
	titleSpec := fluent.Typography(fluent.Title2)
	if bodySpec.FontSize != 14 || bodySpec.LineHeight != 20 || bodySpec.Weight != 400 {
		t.Errorf("Body1 spec = %+v", bodySpec)
	}
	if titleSpec.FontSize != 28 || titleSpec.LineHeight != 36 || titleSpec.Weight != 600 {
		t.Errorf("Title2 spec = %+v", titleSpec)
	}
	_ = clicked
	_ = roleText
}

func TestInteractiveCardActivatesOncePerEvent(t *testing.T) {
	app := newTestApp(t, 520, 340)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 520, 340)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16))
	clicks := 0
	card := kit.Card(col, fluent.CardFilled, fluent.Interactive(), fluent.Width(260),
		fluent.OnClick(func(*wenyi.Element) { clicks++ }))
	_ = kit.Text(card, "Interactive card", fluent.Body1)
	focusChild := wenyi.NewContainer(card, wenyi.NewStyle().Width(120).Height(20))
	if err := focusChild.SetFocusable(true); err != nil {
		t.Fatalf("focusable child: %v", err)
	}
	commit(t, win)
	rect := layoutOf(t, card)

	// Clicking card content targets a child node; the card callback runs once.
	cx, cy := rect.X+20, rect.Y+20
	injectPointerEvent(t, win, wenyi.PointerMove, cx, cy, 0)
	injectPointerEvent(t, win, wenyi.PointerDown, cx, cy, wenyi.PointerButtonLeft)
	injectPointerEvent(t, win, wenyi.PointerUp, cx, cy, wenyi.PointerButtonLeft)
	commit(t, win)
	if clicks != 1 {
		t.Fatalf("card click calls = %d, want 1", clicks)
	}

	// Enter and Space activate a focused card once each.
	if err := card.Focus(); err != nil {
		t.Fatalf("focus card: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 13, 0)
	commit(t, win)
	if clicks != 2 {
		t.Fatalf("card Enter calls = %d, want 2", clicks)
	}
	injectKey(t, win, 32, 0)
	commit(t, win)
	if clicks != 3 {
		t.Fatalf("card Space calls = %d, want 3", clicks)
	}

	// A key event targeting a focused descendant bubbles to the card once, not
	// once in capture and again in bubble.
	if err := focusChild.Focus(); err != nil {
		t.Fatalf("focus card child: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 13, 0)
	commit(t, win)
	if clicks != 4 {
		t.Fatalf("card bubbled Enter calls = %d, want 4", clicks)
	}
}

func TestHeadlessRunFramesAndCapture(t *testing.T) {
	app := newTestApp(t, 400, 260)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 400, 260)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(8))
	_ = kit.Text(col, "Headless frame test", fluent.Title3)
	_ = kit.Button(col, "Primary", fluent.ButtonPrimary)

	frames := 0
	if err := win.Run(wenyi.RunOptions{
		MaxFrames: 3,
		OnFrame:   func(float64) { frames++ },
	}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if frames != 3 {
		t.Errorf("OnFrame called %d times, want 3", frames)
	}
	img := capture(t, win)
	if img.width != 400 || img.height != 260 {
		t.Errorf("capture size = %dx%d, want 400x260", img.width, img.height)
	}
	if got := img.at(2, 2); !colorNear(got, kit.Palette().Background2, 2) {
		t.Errorf("background pixel = %+v, want %+v", got, kit.Palette().Background2)
	}
	// Image must not be a uniform blank frame.
	first := img.at(0, 0)
	nonUniform := false
	for y := 0; y < img.height && !nonUniform; y += 3 {
		for x := 0; x < img.width; x += 3 {
			if img.at(x, y) != first {
				nonUniform = true
				break
			}
		}
	}
	if !nonUniform {
		t.Errorf("headless capture is a uniform blank frame")
	}
	tree := readTree(t, win)
	if !tree.hasText("Headless frame test") || !tree.hasText("Primary") {
		t.Errorf("tree dump missing expected text")
	}
}
