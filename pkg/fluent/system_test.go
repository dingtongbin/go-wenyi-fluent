// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestPaletteFromSystemLightDarkAccentAndFallback(t *testing.T) {
	// Explicit light and dark schemes map to the official palettes when no
	// accent override is present.
	if got := fluent.PaletteFromSystem(wenyi.SystemTheme{ColorScheme: fluent.SystemColorSchemeLight}); got != fluent.LightPalette() {
		t.Errorf("light system theme did not map to LightPalette")
	}
	if got := fluent.PaletteFromSystem(wenyi.SystemTheme{ColorScheme: fluent.SystemColorSchemeDark}); got != fluent.DarkPalette() {
		t.Errorf("dark system theme did not map to DarkPalette")
	}
	// Unknown scheme falls back to LightPalette when no background is present,
	// and to background luminance when a background color is supplied.
	if got := fluent.PaletteFromSystem(wenyi.SystemTheme{}); got != fluent.LightPalette() {
		t.Errorf("zero system theme did not fall back to LightPalette")
	}
	darkBG := wenyi.SystemTheme{Background: wenyi.RGB(16, 16, 16)}
	if got := fluent.PaletteFromSystem(darkBG); got != fluent.DarkPalette() {
		t.Errorf("unknown scheme with dark background did not map to DarkPalette")
	}
	lightBG := wenyi.SystemTheme{Background: wenyi.RGB(250, 250, 250)}
	if got := fluent.PaletteFromSystem(lightBG); got != fluent.LightPalette() {
		t.Errorf("unknown scheme with light background did not map to LightPalette")
	}

	// Fixed accent fixture (Windows accent blue) maps the light brand ramp
	// deterministically.
	accent := wenyi.RGB(0x00, 0x78, 0xD4)
	light := fluent.PaletteFromSystem(wenyi.SystemTheme{ColorScheme: fluent.SystemColorSchemeLight, Accent: accent})
	if light.BrandBackground != accent || light.CompoundBrandBackground != accent || light.BrandForeground1 != accent {
		t.Errorf("light accent not mapped: brand=%+v compound=%+v fg=%+v", light.BrandBackground, light.CompoundBrandBackground, light.BrandForeground1)
	}
	if want := wenyi.HexColor("#006ABB"); light.BrandBackgroundHover != want {
		t.Errorf("light accent hover = %+v, want %+v", light.BrandBackgroundHover, want)
	}
	if want := wenyi.HexColor("#005A9F"); light.BrandBackgroundPressed != want {
		t.Errorf("light accent pressed = %+v, want %+v", light.BrandBackgroundPressed, want)
	}
	if want := wenyi.HexColor("#C7E1F6"); light.BrandBackground2 != want {
		t.Errorf("light accent tint = %+v, want %+v", light.BrandBackground2, want)
	}

	// Dark palette maps a lighter compound accent and dark hover/pressed ramp.
	dark := fluent.PaletteFromSystem(wenyi.SystemTheme{ColorScheme: fluent.SystemColorSchemeDark, Accent: accent})
	if dark.BrandBackground != accent {
		t.Errorf("dark brand background = %+v, want %+v", dark.BrandBackground, accent)
	}
	if want := wenyi.HexColor("#1F88D9"); dark.BrandBackgroundHover != want {
		t.Errorf("dark accent hover = %+v, want %+v", dark.BrandBackgroundHover, want)
	}
	if want := wenyi.HexColor("#005A9F"); dark.BrandBackgroundPressed != want {
		t.Errorf("dark accent pressed = %+v, want %+v", dark.BrandBackgroundPressed, want)
	}
	if want := wenyi.HexColor("#409ADF"); dark.CompoundBrandBackground != want {
		t.Errorf("dark compound accent = %+v, want %+v", dark.CompoundBrandBackground, want)
	}
	if want := wenyi.HexColor("#57A6E3"); dark.CompoundBrandBackgroundHover != want {
		t.Errorf("dark compound hover = %+v, want %+v", dark.CompoundBrandBackgroundHover, want)
	}
	if want := wenyi.HexColor("#347EB7"); dark.CompoundBrandBackgroundPressed != want {
		t.Errorf("dark compound pressed = %+v, want %+v", dark.CompoundBrandBackgroundPressed, want)
	}
}

func TestDesignFromSystemFlagsAndHighContrast(t *testing.T) {
	theme := wenyi.SystemTheme{
		ColorScheme: fluent.SystemColorSchemeDark,
		Flags:       fluent.SystemFlagHighContrast | fluent.SystemFlagReducedMotion | fluent.SystemFlagSystemColors,
		Accent:      wenyi.RGB(0, 255, 255),
		Background:  wenyi.RGB(0, 0, 0),
		Surface:     wenyi.RGB(16, 16, 16),
		Text:        wenyi.RGB(255, 255, 255),
	}
	design := fluent.DesignFromSystem(theme)
	if !design.Appearance.HighContrast || !design.Appearance.ReducedMotion {
		t.Fatalf("design appearance flags = %+v, want high contrast + reduced motion", design.Appearance)
	}
	if design.Appearance.ColorScheme != fluent.SystemColorSchemeDark || design.Appearance.Flags != theme.Flags ||
		design.Appearance.Accent != theme.Accent || design.Appearance.Background != theme.Background ||
		design.Appearance.Surface != theme.Surface || design.Appearance.Text != theme.Text {
		t.Errorf("design appearance did not preserve system facts: %+v", design.Appearance)
	}
	if !design.Palette.IsHighContrast() || design.Palette != fluent.HighContrastPaletteFromSystem(theme) {
		t.Errorf("high contrast system theme did not select the explicit high-contrast palette")
	}
	if design.Metrics != fluent.WinUIMetrics() || len(design.Icons.Glyphs) == 0 || len(design.Fonts.RegularFiles) == 0 {
		t.Errorf("DesignFromSystem did not retain standard metrics/icons/fonts")
	}

	// The Kit exposes the explicit flags without any global state.
	app := newTestApp(t, 520, 320)
	kit := fluent.New(fluent.WithDesign(design))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	if !kit.HighContrast() || !kit.ReducedMotion() {
		t.Errorf("kit flags highContrast=%v reducedMotion=%v, want true/true", kit.HighContrast(), kit.ReducedMotion())
	}
	if kit.Appearance() != design.Appearance {
		t.Errorf("kit appearance = %+v, want %+v", kit.Appearance(), design.Appearance)
	}
	if kit.Design().Appearance != design.Appearance {
		t.Errorf("kit design appearance = %+v, want %+v", kit.Design().Appearance, design.Appearance)
	}

	// A derived kit from a light non-high-contrast theme stays independent.
	lightTheme := wenyi.SystemTheme{ColorScheme: fluent.SystemColorSchemeLight}
	lightKit := kit.WithDesign(fluent.DesignFromSystem(lightTheme))
	if lightKit.HighContrast() || lightKit.ReducedMotion() || lightKit.IsDark() {
		t.Errorf("light derived kit flags highContrast=%v reducedMotion=%v dark=%v, want false/false/false",
			lightKit.HighContrast(), lightKit.ReducedMotion(), lightKit.IsDark())
	}
	if kit.Appearance().ReducedMotion != true || !kit.Design().Palette.IsHighContrast() {
		t.Errorf("derived kit mutated source kit appearance")
	}
}

func TestSystemAccentDesignRenders(t *testing.T) {
	theme := wenyi.SystemTheme{
		ColorScheme: fluent.SystemColorSchemeDark,
		Accent:      wenyi.RGB(0x00, 0x78, 0xD4),
	}
	app := newTestApp(t, 480, 260)
	kit := fluent.New(fluent.WithDesign(fluent.DesignFromSystem(theme)))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 480, 260)
	root := resetRoot(t, win, p.Background1)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(8))
	primary := kit.Button(col, "Accent", fluent.ButtonPrimary)
	commit(t, win)
	img := capture(t, win)
	r := layoutOf(t, primary)
	if got := img.at(int(r.X+r.W/2), int(r.Y+3)); !colorNear(got, p.BrandBackground, 4) {
		t.Errorf("primary fill = %+v, want system accent %+v", got, p.BrandBackground)
	}
}
