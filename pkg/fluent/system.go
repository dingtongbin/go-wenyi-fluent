// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// OS color scheme values mirrored from wy_system_theme.color_scheme.
const (
	SystemColorSchemeUnknown int32 = 0
	SystemColorSchemeLight   int32 = 1
	SystemColorSchemeDark    int32 = 2
)

// OS appearance flag bits mirrored from WY_SYSTEM_THEME_*.
const (
	SystemFlagHighContrast  uint32 = 1 << 0
	SystemFlagReducedMotion uint32 = 1 << 1
	SystemFlagSystemColors  uint32 = 1 << 2
)

// SystemAppearance is the explicit, value-based OS appearance snapshot used to
// derive a Design. It is platform appearance information (light/dark, high
// contrast, reduced motion, accent and system colors), never a design theme or
// ambient state.
type SystemAppearance struct {
	ColorScheme   int32
	Flags         uint32
	Accent        wenyi.Color
	Background    wenyi.Color
	Surface       wenyi.Color
	Text          wenyi.Color
	HighContrast  bool
	ReducedMotion bool
}

// AppearanceFromSystem converts a wenyi.SystemTheme value into an explicit
// SystemAppearance snapshot.
func AppearanceFromSystem(theme wenyi.SystemTheme) SystemAppearance {
	return SystemAppearance{
		ColorScheme:   theme.ColorScheme,
		Flags:         theme.Flags,
		Accent:        theme.Accent,
		Background:    theme.Background,
		Surface:       theme.Surface,
		Text:          theme.Text,
		HighContrast:  theme.Flags&SystemFlagHighContrast != 0,
		ReducedMotion: theme.Flags&SystemFlagReducedMotion != 0,
	}
}

// PaletteFromSystem maps an explicit wenyi.SystemTheme snapshot to an explicit
// Palette value. High contrast selects HighContrastPaletteFromSystem; otherwise
// the color scheme selects LightPalette or DarkPalette (unknown scheme falls
// back to the background luminance when a background color is present, else
// LightPalette). A non-zero system accent is mapped into the brand ramp.
func PaletteFromSystem(theme wenyi.SystemTheme) Palette {
	if theme.Flags&SystemFlagHighContrast != 0 {
		return HighContrastPaletteFromSystem(theme)
	}
	dark := false
	switch theme.ColorScheme {
	case SystemColorSchemeDark:
		dark = true
	case SystemColorSchemeLight:
		dark = false
	default:
		if theme.Background.A != 0 {
			dark = relativeLuminance(theme.Background) < 0.5
		}
	}
	var p Palette
	if dark {
		p = DarkPalette()
	} else {
		p = LightPalette()
	}
	if theme.Accent.A != 0 {
		p = applySystemAccent(p, theme.Accent)
	}
	return p
}

// DesignFromSystem returns an explicit WinUI 3 / Fluent 2 Design derived from a
// wenyi.SystemTheme snapshot: the mapped Palette plus the standard metrics,
// icons and font preferences, with Appearance preserving the color scheme,
// high-contrast and reduced-motion flags for consumers. The caller owns the
// returned value and decides when to install or swap a Kit; there is no global
// theme state or automatic refresh.
func DesignFromSystem(theme wenyi.SystemTheme) Design {
	d := WinUIDesign(PaletteFromSystem(theme))
	d.Appearance = AppearanceFromSystem(theme)
	return d
}

// applySystemAccent derives the Fluent brand ramp from an explicit system
// accent color using deterministic sRGB blends. The palette remains a value;
// no ambient accent is read or stored.
func applySystemAccent(p Palette, accent wenyi.Color) Palette {
	accent = opaqueColor(accent)
	black := wenyi.RGB(0, 0, 0)
	white := wenyi.RGB(255, 255, 255)
	var hover, pressed, compound, compoundHover, compoundPressed wenyi.Color
	var tint, tintHover, tintPressed wenyi.Color
	if p.Dark {
		hover = mixColor(accent, white, 0.12)
		pressed = mixColor(accent, black, 0.25)
		compound = mixColor(accent, white, 0.25)
		compoundHover = mixColor(compound, white, 0.12)
		compoundPressed = mixColor(compound, black, 0.18)
		tint = mixColor(accent, black, 0.55)
		tintHover = mixColor(accent, black, 0.45)
		tintPressed = mixColor(accent, black, 0.65)
	} else {
		hover = mixColor(accent, black, 0.12)
		pressed = mixColor(accent, black, 0.25)
		compound = accent
		compoundHover = mixColor(accent, black, 0.12)
		compoundPressed = mixColor(accent, black, 0.25)
		tint = mixColor(accent, white, 0.78)
		tintHover = mixColor(accent, white, 0.72)
		tintPressed = mixColor(accent, white, 0.66)
	}
	p.BrandBackground = accent
	p.BrandBackgroundHover = hover
	p.BrandBackgroundPressed = pressed
	p.BrandBackgroundSelected = hover
	p.BrandBackground2 = tint
	p.BrandBackground2Hover = tintHover
	p.BrandBackground2Pressed = tintPressed
	p.BrandForeground1 = compound
	p.BrandForeground2 = compound
	p.BrandForeground2Hover = compoundHover
	p.BrandForeground2Pressed = compoundPressed
	p.BrandStroke1 = compound
	p.BrandStroke2 = tint
	p.BrandStroke2Hover = tintHover
	p.BrandStroke2Pressed = tintPressed
	p.BrandStroke2Contrast = tint
	p.CompoundBrandBackground = compound
	p.CompoundBrandBackgroundHover = compoundHover
	p.CompoundBrandBackgroundPressed = compoundPressed
	p.CompoundBrandStroke = compound
	p.CompoundBrandStrokeHover = compoundHover
	p.CompoundBrandStrokePressed = compoundPressed
	p.CompoundBrandForeground1 = compound
	p.CompoundBrandForeground1Hover = compoundHover
	p.CompoundBrandForeground1Pressed = compoundPressed
	p.ForegroundLink = compound
	p.ForegroundLinkHover = compoundHover
	p.ForegroundLinkPressed = compoundPressed
	p.Foreground2BrandHover = compoundHover
	p.Foreground2BrandPressed = compoundPressed
	p.Foreground2BrandSelected = compoundHover
	p.Foreground3BrandHover = compoundHover
	p.Foreground3BrandPressed = compoundPressed
	p.Foreground3BrandSelected = compoundHover
	return p
}
