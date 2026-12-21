// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestHighContrastComponentsRenderWithVisibleChrome(t *testing.T) {
	app := newTestApp(t, 640, 760)
	kit := fluent.New(fluent.WithPalette(fluent.HighContrastPalette()))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	if !p.IsHighContrast() {
		t.Fatalf("kit palette is not high contrast")
	}
	win := newTestWindow(t, app, 640, 760)
	root := resetRoot(t, win, p.Background1)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	primary := kit.Button(col, "Primary", fluent.ButtonPrimary)
	secondary := kit.Button(col, "Secondary", fluent.ButtonSecondary)
	disabled := kit.Button(col, "Disabled", fluent.ButtonPrimary, fluent.Disabled())
	box := kit.TextBox(col, "invalid", fluent.Invalid(), fluent.Width(220))
	checkbox := kit.Checkbox(col, "Check", true)
	radio := kit.Radio(col, "Radio", true)
	sw := kit.Switch(col, "Switch", true)
	slider := kit.Slider(col, 60, fluent.Width(200))
	tabs := kit.Tabs(col, []fluent.TabItem{{Label: "One"}, {Label: "Two"}})
	card := kit.Card(col, fluent.Interactive(), fluent.OnClick(func(*wenyi.Element) {}), fluent.Padding(8))
	kit.Text(card, "Card")
	successBar := kit.InfoBar(col, "Saved", "Changes stored", fluent.InfoBarSuccess, fluent.Width(420))
	dangerBar := kit.InfoBar(col, "Failed", "Changes rejected", fluent.InfoBarDanger, fluent.Width(420))
	dialog := kit.ContentDialog(root, "Confirm", "Apply high contrast changes?")
	commit(t, win)
	_ = secondary
	_ = disabled
	_ = checkbox
	_ = radio
	_ = sw
	_ = slider
	_ = tabs

	img := capture(t, win)
	// Primary button uses the yellow accent fill; secondary keeps a visible
	// white border; disabled text uses the high-contrast disabled ink.
	pr := layoutOf(t, primary)
	if got := img.at(int(pr.X+pr.W/2), int(pr.Y+3)); !colorNear(got, p.BrandBackground, 4) {
		t.Errorf("primary fill = %+v, want accent %+v", got, p.BrandBackground)
	}
	sr := layoutOf(t, secondary)
	if got := img.at(int(sr.X), int(sr.Y+sr.H/2)); !colorNear(got, p.Stroke1, 4) {
		t.Errorf("secondary border = %+v, want visible %+v", got, p.Stroke1)
	}
	// Invalid input paints the bright red error border.
	br := layoutOf(t, box)
	if got := img.at(int(br.X), int(br.Y+br.H/2)); !colorNear(got, p.PaletteRedBorder2, 4) {
		t.Errorf("invalid input border = %+v, want %+v", got, p.PaletteRedBorder2)
	}
	// InfoBar severity surfaces stay black with a visible white border and a
	// bright severity icon.
	for _, bar := range []*wenyi.Element{successBar, dangerBar} {
		r := layoutOf(t, bar)
		if got := img.at(int(r.X+r.W-60), int(r.Y+r.H-6)); !colorNear(got, p.Background1, 4) {
			t.Errorf("info bar surface = %+v, want high contrast background %+v", got, p.Background1)
		}
		if got := img.at(int(r.X), int(r.Y+r.H/2)); !colorNear(got, p.Stroke1, 4) {
			t.Errorf("info bar border = %+v, want visible %+v", got, p.Stroke1)
		}
	}
	sr = layoutOf(t, successBar)
	iconBand := wenyi.Rect{X: sr.X + 10, Y: sr.Y + 8, W: 28, H: 28}
	if _, _, ok := img.findColor(iconBand, p.WinUI().SuccessIcon, 16); !ok {
		t.Errorf("success icon color %+v missing in %+v", p.WinUI().SuccessIcon, iconBand)
	}

	// Focus ring on the primary button uses the high-contrast outer/inner
	// strokes without shifting layout.
	if err := primary.Focus(); err != nil {
		t.Fatalf("focus primary: %v", err)
	}
	commit(t, win)
	img = capture(t, win)
	pr = layoutOf(t, primary)
	y := int(pr.Y + pr.H/2)
	if got := img.at(int(pr.X), y); !colorNear(got, p.StrokeFocus2, 4) {
		t.Errorf("focus outer ring = %+v, want %+v", got, p.StrokeFocus2)
	}
	if got := img.at(int(pr.X)+2, y); !colorNear(got, p.StrokeFocus1, 4) {
		t.Errorf("focus inner ring = %+v, want %+v", got, p.StrokeFocus1)
	}

	// Dialog uses the high-contrast WinUI chrome: opaque black body and white
	// border.
	if err := dialog.SetOpen(true); err != nil {
		t.Fatalf("open dialog: %v", err)
	}
	commit(t, win)
	img = capture(t, win)
	dr := layoutOf(t, dialog)
	if got := img.at(int(dr.X+dr.W/2), int(dr.Y+4)); !colorNear(got, p.Background1, 4) {
		t.Errorf("dialog body = %+v, want %+v", got, p.Background1)
	}
	if got := img.at(int(dr.X), int(dr.Y+dr.H/2)); !colorNear(got, p.Stroke1, 4) {
		t.Errorf("dialog border = %+v, want %+v", got, p.Stroke1)
	}
}
