// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func iconRegion(t *testing.T, el *wenyi.Element) wenyi.Rect {
	t.Helper()
	r := layoutOf(t, el)
	// 16x16 indicator positioned 8px from the right and vertically centered.
	return wenyi.Rect{X: r.X + r.W - 24, Y: r.Y + (r.H-16)/2, W: 16, H: 16}
}

func TestInvalidInputValidationIcon(t *testing.T) {
	app := newTestApp(t, 420, 320)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 420, 320)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	valid := kit.TextBox(col, "ada@example.com", fluent.Width(240))
	invalid := kit.TextBox(col, "not-a-url", fluent.Invalid(), fluent.Width(240))
	area := kit.TextArea(col, "invalid notes", fluent.Invalid(), fluent.Width(260))
	commit(t, win)

	img := capture(t, win)
	checkIcon := func(label string, rect wenyi.Rect, palette fluent.Palette) {
		t.Helper()
		if _, _, ok := img.findColor(rect, palette.PaletteRedBackground3, 6); !ok {
			t.Errorf("%s missing red validation indicator in %+v", label, rect)
		}
		if _, _, ok := img.findColor(rect, palette.ForegroundOnBrand, 8); !ok {
			t.Errorf("%s missing on-brand exclamation mark in %+v", label, rect)
		}
	}
	checkIcon("invalid TextBox", iconRegion(t, invalid), p)
	validRect := layoutOf(t, valid)
	if _, _, ok := img.findColor(wenyi.Rect{X: validRect.X + validRect.W - 26, Y: validRect.Y, W: 24, H: validRect.H}, p.PaletteRedBackground3, 12); ok {
		t.Errorf("valid TextBox unexpectedly painted a validation icon")
	}
	areaRect := layoutOf(t, area)
	areaIcon := wenyi.Rect{X: areaRect.X + areaRect.W - 24, Y: areaRect.Y + 10, W: 16, H: 16}
	if _, _, ok := img.findColor(areaIcon, p.PaletteRedBackground3, 6); !ok {
		t.Errorf("invalid TextArea missing red validation indicator in %+v", areaIcon)
	}
	// Dark palette uses the same explicit Design token for the indicator.
	app.Close()
	appDark := newTestApp(t, 420, 320)
	dark := fluent.New(fluent.WithPalette(fluent.DarkPalette()))
	if err := appDark.Use(dark); err != nil {
		t.Fatal(err)
	}
	winDark := newTestWindow(t, appDark, 420, 320)
	rootDark := resetRoot(t, winDark, dark.Palette().Background2)
	invalidDark := dark.TextBox(rootDark, "bad", fluent.Invalid(), fluent.Width(240))
	commit(t, winDark)
	imgDark := capture(t, winDark)
	dr := layoutOf(t, invalidDark)
	darkIcon := wenyi.Rect{X: dr.X + dr.W - 24, Y: dr.Y + (dr.H-16)/2, W: 16, H: 16}
	if _, _, ok := imgDark.findColor(darkIcon, dark.Palette().PaletteRedBackground3, 6); !ok {
		t.Errorf("dark invalid TextBox missing validation indicator in %+v", darkIcon)
	}
}
