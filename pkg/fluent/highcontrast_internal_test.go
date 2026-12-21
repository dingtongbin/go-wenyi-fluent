// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func effectiveOver(fg, bg wenyi.Color) wenyi.Color {
	if fg.A == 255 {
		return fg
	}
	if fg.A == 0 {
		return bg
	}
	return mixColor(fg, bg, float64(fg.A)/255.0)
}

func requireContrast(t *testing.T, label string, fg, bg wenyi.Color, minimum float64) {
	t.Helper()
	fg = effectiveOver(fg, bg)
	ratio := contrastRatio(fg, bg)
	if ratio < minimum {
		t.Errorf("%s contrast = %.2f:1 (fg=%+v bg=%+v), want >= %.2f:1", label, ratio, fg, bg, minimum)
	}
}

func TestHighContrastPaletteContrast(t *testing.T) {
	p := HighContrastPalette()
	if !p.IsHighContrast() || p.Name != HighContrastPaletteName || !p.Dark {
		t.Fatalf("high contrast metadata = name:%q dark:%v highContrast:%v", p.Name, p.Dark, p.IsHighContrast())
	}
	if p.Background1 != hcBackground || p.Foreground1 != hcText || p.BrandBackground != hcAccent {
		t.Fatalf("default high contrast colors changed: bg=%+v fg=%+v accent=%+v", p.Background1, p.Foreground1, p.BrandBackground)
	}
	bgs := map[string]wenyi.Color{
		"Background1":         p.Background1,
		"Background2":         p.Background2,
		"Background1Hover":    p.Background1Hover,
		"Background1Pressed":  p.Background1Pressed,
		"Background1Selected": p.Background1Selected,
		"SubtleSelected":      p.SubtleBackgroundSelected,
	}
	for name, bg := range bgs {
		requireContrast(t, "Foreground1 on "+name, p.Foreground1, bg, 4.5)
	}
	requireContrast(t, "ForegroundDisabled on Background1", p.ForegroundDisabled, p.Background1, 4.5)
	requireContrast(t, "ForegroundOnBrand on BrandBackground", p.ForegroundOnBrand, p.BrandBackground, 4.5)
	requireContrast(t, "ForegroundOnBrand on BrandBackgroundHover", p.ForegroundOnBrand, p.BrandBackgroundHover, 4.5)
	requireContrast(t, "ForegroundOnBrand on BrandBackgroundPressed", p.ForegroundOnBrand, p.BrandBackgroundPressed, 4.5)
	requireContrast(t, "BrandForeground1 on Background1", p.BrandForeground1, p.Background1, 4.5)
	requireContrast(t, "ForegroundLink on Background1", p.ForegroundLink, p.Background1, 4.5)
	requireContrast(t, "Success foreground", p.StatusSuccessForeground1, p.Background1, 4.5)
	requireContrast(t, "Warning foreground", p.StatusWarningForeground1, p.Background1, 4.5)
	requireContrast(t, "Danger foreground", p.StatusDangerForeground1, p.Background1, 4.5)
	requireContrast(t, "PaletteRedForeground1", p.PaletteRedForeground1, p.Background1, 4.5)

	// Visible focus rings and borders.
	requireContrast(t, "Focus outer vs Background1", p.StrokeFocus2, p.Background1, 3.0)
	requireContrast(t, "Focus inner vs Focus outer", p.StrokeFocus1, p.StrokeFocus2, 3.0)
	requireContrast(t, "Stroke1 border vs Background1", p.Stroke1, p.Background1, 3.0)
	requireContrast(t, "StrokeAccessible vs Background1", p.StrokeAccessible, p.Background1, 3.0)
	requireContrast(t, "StrokeDisabled vs Background1", p.StrokeDisabled, p.Background1, 3.0)
	requireContrast(t, "Input invalid border", p.PaletteRedBorder2, p.Background1, 3.0)

	// Button recipe states.
	for _, appearance := range []ButtonAppearance{ButtonPrimary, ButtonSecondary, ButtonSubtle, ButtonOutline, ButtonTransparent} {
		states := buttonStates(p, appearance)
		for stateName, state := range map[string]StateColors{
			"rest": states.Rest, "hover": states.Hover, "pressed": states.Pressed,
			"disabled": states.Disabled, "focus": states.Focus,
		} {
			bg := effectiveOver(state.Background, p.Background1)
			requireContrast(t, "Button "+string(appearance)+" "+stateName+" foreground", state.Foreground, bg, 4.5)
			if stateName == "rest" || stateName == "hover" || stateName == "pressed" || stateName == "focus" {
				if appearance == ButtonSecondary || appearance == ButtonOutline {
					requireContrast(t, "Button "+string(appearance)+" "+stateName+" border", state.Border, bg, 3.0)
				}
			}
			if appearance == ButtonPrimary && stateName == "focus" {
				requireContrast(t, "Button primary focus border", state.Border, p.Background1, 3.0)
			}
		}
	}

	// Input recipe states.
	in := inputStates(p)
	for stateName, state := range map[string]StateColors{
		"rest": in.Rest, "hover": in.Hover, "pressed": in.Pressed,
		"disabled": in.Disabled, "focus": in.Focus, "invalid": in.Invalid,
	} {
		bg := effectiveOver(state.Background, p.Background1)
		requireContrast(t, "Input "+stateName+" foreground", state.Foreground, bg, 4.5)
		requireContrast(t, "Input "+stateName+" border", state.Border, p.Background1, 3.0)
	}

	// Choice/switch colors.
	face, _, mark, _ := checkboxColors(p, true, false, false, false, true)
	requireContrast(t, "Checkbox checked mark", mark, face, 4.5)
	requireContrast(t, "Checkbox checked face", face, p.Background1, 3.0)
	uncheckedFace, border, _, _ := checkboxColors(p, false, false, false, false, true)
	requireContrast(t, "Checkbox rest border", border, uncheckedFace, 3.0)
	ring, dot := radioColors(p, true, false, false, true)
	requireContrast(t, "Radio checked ring", ring, p.Background1, 3.0)
	requireContrast(t, "Radio checked dot", dot, p.Background1, 3.0)
	track, _, thumb, _ := switchColors(p, true, false, false, true)
	requireContrast(t, "Switch checked thumb", thumb, track, 4.5)
	_, swBorder, swThumb, _ := switchColors(p, false, false, false, true)
	requireContrast(t, "Switch unchecked thumb", swThumb, p.Background1, 3.0)
	requireContrast(t, "Switch unchecked border", swBorder, p.Background1, 3.0)

	// Badge colors across all colors and appearances.
	for _, appearance := range []BadgeAppearance{BadgeFilled, BadgeGhost, BadgeOutline, BadgeTint} {
		for _, color := range []BadgeColor{BadgeBrand, BadgeDanger, BadgeSuccess, BadgeWarning, BadgeImportant, BadgeInformative, BadgeSevere, BadgeSubtle} {
			bg, fg, bd := badgeColors(p, appearance, color)
			effectiveBg := effectiveOver(bg, p.Background1)
			requireContrast(t, "Badge "+string(appearance)+"/"+string(color)+" ink", fg, effectiveBg, 4.5)
			if bd.A != 0 {
				requireContrast(t, "Badge "+string(appearance)+"/"+string(color)+" border", bd, effectiveBg, 3.0)
			}
		}
	}

	// InfoBar WinUI resources use opaque black surfaces with visible borders
	// and bright severity icon colors.
	res := p.WinUI()
	if res.SolidBackgroundBase != p.Background1 || res.CardStroke != p.Stroke1 {
		t.Errorf("high contrast WinUI chrome = base %+v stroke %+v", res.SolidBackgroundBase, res.CardStroke)
	}
	requireContrast(t, "InfoBar text", res.TextPrimary, res.AttentionBackground, 4.5)
	requireContrast(t, "InfoBar success icon", res.SuccessIcon, p.Background1, 4.5)
	requireContrast(t, "InfoBar caution icon", res.CautionIcon, p.Background1, 4.5)
	requireContrast(t, "InfoBar critical icon", res.CriticalIcon, p.Background1, 4.5)
	requireContrast(t, "InfoBar inverse inner glyph", res.TextInverse, res.SuccessIcon, 4.5)
	requireContrast(t, "Dialog text", res.TextPrimary, res.SolidBackgroundBase, 4.5)
	requireContrast(t, "Tooltip text", res.TextPrimary, res.CardFillDefault, 4.5)
}

func TestHighContrastPaletteFromSystemFixtures(t *testing.T) {
	if got := HighContrastPaletteFromSystem(wenyi.SystemTheme{}); got != HighContrastPalette() {
		t.Errorf("zero system theme fallback differs from HighContrastPalette")
	}
	darkTheme := wenyi.SystemTheme{
		ColorScheme: 2,
		Flags:       1,
		Background:  wenyi.RGB(0, 0, 0),
		Surface:     wenyi.RGB(16, 16, 16),
		Text:        wenyi.RGB(255, 255, 255),
		Accent:      wenyi.RGB(0, 255, 255),
	}
	dark := HighContrastPaletteFromSystem(darkTheme)
	if !dark.IsHighContrast() || !dark.Dark {
		t.Fatalf("dark system HC metadata = name:%q dark:%v", dark.Name, dark.Dark)
	}
	if dark.Background1 != darkTheme.Background || dark.Background2 != darkTheme.Surface ||
		dark.Foreground1 != darkTheme.Text || dark.BrandBackground != darkTheme.Accent {
		t.Errorf("dark system colors not mapped: %+v", dark)
	}
	requireContrast(t, "system accent on-brand", dark.ForegroundOnBrand, dark.BrandBackground, 4.5)
	requireContrast(t, "system focus ring", dark.StrokeFocus2, dark.Background1, 3.0)

	lightTheme := wenyi.SystemTheme{
		ColorScheme: 1,
		Flags:       1,
		Background:  wenyi.RGB(255, 255, 255),
		Surface:     wenyi.RGB(240, 240, 240),
		Text:        wenyi.RGB(0, 0, 0),
		Accent:      wenyi.RGB(0, 0, 0),
	}
	light := HighContrastPaletteFromSystem(lightTheme)
	if !light.IsHighContrast() || light.Dark {
		t.Fatalf("light system HC metadata = name:%q dark:%v", light.Name, light.Dark)
	}
	if light.Background1 != lightTheme.Background || light.Foreground1 != lightTheme.Text {
		t.Errorf("light system colors not mapped: %+v", light)
	}
	requireContrast(t, "light system accent on-brand", light.ForegroundOnBrand, light.BrandBackground, 4.5)
	requireContrast(t, "light system focus ring", light.StrokeFocus2, light.Background1, 3.0)
	requireContrast(t, "light system border", light.Stroke1, light.Background1, 3.0)
}

func TestHighContrastDesign(t *testing.T) {
	d := HighContrastDesign()
	if !d.Palette.IsHighContrast() {
		t.Fatalf("HighContrastDesign palette is not high contrast")
	}
	if d.Metrics != WinUIMetrics() {
		t.Errorf("HighContrastDesign metrics differ from WinUIMetrics")
	}
	if len(d.Icons.Glyphs) == 0 || len(d.Fonts.RegularFiles) == 0 {
		t.Errorf("HighContrastDesign did not retain icons/fonts")
	}
}
