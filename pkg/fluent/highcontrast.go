// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"math"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// HighContrastPaletteName is the Palette.Name metadata value used by the
// explicit Windows high-contrast palette.
const HighContrastPaletteName = "highContrast"

// High-contrast default colors: a black background with white ink, yellow
// accent/focus and bright status colors, mirroring the Windows high-contrast
// "night sky" appearance while staying an explicit Palette value.
var (
	hcBackground = wenyi.RGB(0x00, 0x00, 0x00)
	hcText       = wenyi.RGB(0xFF, 0xFF, 0xFF)
	hcAccent     = wenyi.RGB(0xFF, 0xD7, 0x00)
	hcSuccess    = wenyi.RGB(0x00, 0xFF, 0x00)
	hcWarning    = wenyi.RGB(0xFF, 0xFF, 0x00)
	hcDanger     = wenyi.RGB(0xFF, 0x6B, 0x6B)
	hcSuccessBg  = wenyi.RGB(0x00, 0x64, 0x00)
	hcWarningBg  = wenyi.RGB(0x80, 0x60, 0x00)
	hcDangerBg   = wenyi.RGB(0xB0, 0x00, 0x20)
	hcLightBg    = wenyi.RGB(0xFF, 0xFF, 0xFF)
	hcLightText  = wenyi.RGB(0x00, 0x00, 0x00)
	hcLightAcc   = wenyi.RGB(0x00, 0x5A, 0x9E)
)

// HighContrastPalette returns an explicit Windows high-contrast palette that
// can be passed to WithPalette or WinUIDesign. It uses opaque black surfaces,
// white ink and strokes, a yellow brand/focus accent, bright success/warning/
// danger status colors and high-contrast hover/pressed/selected fills. It is a
// pure value; there is no ambient theme or system lookup.
func HighContrastPalette() Palette {
	return buildHighContrastPalette(hcBackground, hcBackground, hcText, hcAccent)
}

// HighContrastPaletteFromSystem derives an explicit high-contrast palette from
// OS high-contrast color facts (for example wenyi.SystemTheme.Background,
// Surface, Text and Accent). Zero fields fall back to a contrasting default
// (white text on a dark background, dark text on a light background, yellow or
// dark-blue accent).
func HighContrastPaletteFromSystem(theme wenyi.SystemTheme) Palette {
	bg := hcBackground
	if theme.Background.A != 0 {
		bg = opaqueColor(theme.Background)
	}
	surface := bg
	if theme.Surface.A != 0 {
		surface = opaqueColor(theme.Surface)
	}
	text := contrastColorFor(bg)
	if theme.Text.A != 0 {
		text = opaqueColor(theme.Text)
	}
	accent := hcAccent
	if relativeLuminance(bg) >= 0.5 {
		accent = hcLightAcc
	}
	if theme.Accent.A != 0 {
		accent = opaqueColor(theme.Accent)
	}
	return buildHighContrastPalette(bg, surface, text, accent)
}

// HighContrastDesign returns WinUIDesign with the explicit high-contrast
// palette.
func HighContrastDesign() Design {
	return WinUIDesign(HighContrastPalette())
}

// IsHighContrast reports whether p is the explicit high-contrast palette.
func (p Palette) IsHighContrast() bool {
	return p.Name == HighContrastPaletteName
}

func opaqueColor(c wenyi.Color) wenyi.Color {
	c.A = 255
	return c
}

func srgbChannel(v uint8) float64 {
	f := float64(v) / 255.0
	if f <= 0.03928 {
		return f / 12.92
	}
	return math.Pow((f+0.055)/1.055, 2.4)
}

// relativeLuminance computes the WCAG 2.x relative luminance of a color.
func relativeLuminance(c wenyi.Color) float64 {
	return 0.2126*srgbChannel(c.R) + 0.7152*srgbChannel(c.G) + 0.0722*srgbChannel(c.B)
}

// contrastRatio computes the WCAG 2.x contrast ratio between two opaque colors.
func contrastRatio(a, b wenyi.Color) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// contrastColorFor picks black or white ink for an opaque background using
// WCAG contrast, preferring the higher-contrast choice.
func contrastColorFor(bg wenyi.Color) wenyi.Color {
	black := wenyi.RGB(0, 0, 0)
	white := wenyi.RGB(255, 255, 255)
	if contrastRatio(black, bg) >= contrastRatio(white, bg) {
		return black
	}
	return white
}

// mixColor linearly blends a toward b by t in [0,1] and returns an opaque
// color with rounded 8-bit channels.
func mixColor(a, b wenyi.Color, t float64) wenyi.Color {
	if t <= 0 {
		return opaqueColor(a)
	}
	if t >= 1 {
		return opaqueColor(b)
	}
	mix := func(x, y uint8) uint8 {
		return uint8(math.Round(float64(x)*(1-t) + float64(y)*t))
	}
	return wenyi.RGBA(mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 255)
}

func buildHighContrastPalette(bg, surface, text, accent wenyi.Color) Palette {
	bg = opaqueColor(bg)
	surface = opaqueColor(surface)
	text = opaqueColor(text)
	accent = opaqueColor(accent)
	dark := relativeLuminance(bg) < 0.5
	base := DarkPalette()
	if !dark {
		base = LightPalette()
	}
	p := base
	p.Name = HighContrastPaletteName
	p.Dark = dark

	disabledText := mixColor(text, bg, 0.35)
	hover := mixColor(bg, text, 0.12)
	pressed := mixColor(bg, text, 0.22)
	selected := mixColor(accent, bg, 0.65)
	onAccent := contrastColorFor(accent)
	brandHover := mixColor(accent, onAccent, 0.10)
	brandPressed := mixColor(accent, onAccent, 0.20)
	brandTint := mixColor(accent, bg, 0.78)
	brandTintHover := mixColor(accent, bg, 0.72)
	brandTintPressed := mixColor(accent, bg, 0.66)
	brandForeground := accent
	if contrastRatio(accent, bg) < 4.5 {
		brandForeground = text
	}
	focus := accent
	if contrastRatio(focus, bg) < 3.0 {
		focus = text
	}
	track := mixColor(bg, text, 0.22)
	// Status fills use bright saturated colors when the on-brand ink is dark,
	// or deep saturated colors when the on-brand ink is white, so the shared
	// ForegroundOnBrand token keeps >= 4.5:1 contrast on every severity fill.
	successFill := hcSuccess
	warningFill := hcWarning
	dangerFill := hcDanger
	if onAccent != wenyi.RGB(0, 0, 0) {
		successFill = hcSuccessBg
		warningFill = hcWarningBg
		dangerFill = hcDangerBg
	}

	// Foregrounds.
	p.Foreground1 = text
	p.Foreground1Hover = text
	p.Foreground1Pressed = text
	p.Foreground1Selected = text
	p.Foreground2 = text
	p.Foreground2Hover = text
	p.Foreground2Pressed = text
	p.Foreground2Selected = text
	p.Foreground2BrandHover = brandForeground
	p.Foreground2BrandPressed = brandForeground
	p.Foreground2BrandSelected = brandForeground
	p.Foreground3 = text
	p.Foreground3Hover = text
	p.Foreground3Pressed = text
	p.Foreground3Selected = text
	p.Foreground3BrandHover = brandForeground
	p.Foreground3BrandPressed = brandForeground
	p.Foreground3BrandSelected = brandForeground
	p.Foreground4 = text
	p.Foreground5 = text
	p.ForegroundDisabled = disabledText
	p.ForegroundOnBrand = onAccent
	p.ForegroundInverted = onAccent
	p.ForegroundInvertedHover = onAccent
	p.ForegroundInvertedPressed = onAccent
	p.ForegroundInvertedDisabled = disabledText
	p.Foreground1Static = contrastColorFor(warningFill)
	p.ForegroundStaticInverted = text
	p.ForegroundLink = brandForeground
	p.ForegroundLinkHover = brandForeground
	p.ForegroundLinkPressed = brandForeground
	p.BrandForeground1 = brandForeground
	p.BrandForeground2 = brandForeground
	p.BrandForeground2Hover = brandForeground
	p.BrandForeground2Pressed = brandForeground
	p.BrandForegroundInverted = onAccent
	p.CompoundBrandForeground1 = brandForeground
	p.CompoundBrandForeground1Hover = brandForeground
	p.CompoundBrandForeground1Pressed = brandForeground

	// Backgrounds.
	p.Background1 = bg
	p.Background1Hover = hover
	p.Background1Pressed = pressed
	p.Background1Selected = selected
	p.Background2 = surface
	p.Background2Hover = hover
	p.Background2Pressed = pressed
	p.Background2Selected = selected
	p.Background3 = bg
	p.Background3Hover = hover
	p.Background3Pressed = pressed
	p.Background3Selected = selected
	p.Background4 = bg
	p.Background4Hover = hover
	p.Background4Pressed = pressed
	p.Background5 = bg
	p.Background5Hover = hover
	p.Background6 = track
	p.BackgroundDisabled = bg
	p.BackgroundDisabled2 = bg
	p.BackgroundInverted = text
	p.BackgroundInvertedHover = text
	p.BackgroundStatic = bg
	p.BackgroundAlpha = bg
	p.BackgroundAlpha2 = bg
	p.SubtleBackground = bg
	p.SubtleBackgroundHover = hover
	p.SubtleBackgroundPressed = pressed
	p.SubtleBackgroundSelected = selected
	p.SubtleBackgroundLightAlphaHover = hover
	p.SubtleBackgroundLightAlphaPressed = pressed
	p.CardBackground = surface
	p.CardBackgroundHover = hover
	p.CardBackgroundPressed = pressed
	p.CardBackgroundSelected = selected
	p.CardBackgroundDisabled = bg
	p.BackgroundOverlay = wenyi.RGBA(bg.R, bg.G, bg.B, 0xBF)
	p.ScrollbarOverlay = text
	p.Stencil1 = track
	p.Stencil1Alpha = track
	p.Stencil2 = hover
	p.Stencil2Alpha = hover
	p.BrandBackground = accent
	p.BrandBackgroundHover = brandHover
	p.BrandBackgroundPressed = brandPressed
	p.BrandBackgroundSelected = brandHover
	p.BrandBackground2 = brandTint
	p.BrandBackground2Hover = brandTintHover
	p.BrandBackground2Pressed = brandTintPressed
	p.BrandBackgroundInverted = brandForeground
	p.BrandBackgroundInvertedHover = brandForeground
	p.BrandBackgroundInvertedPressed = brandForeground
	p.BrandBackgroundInvertedSelected = brandForeground
	p.CompoundBrandBackground = accent
	p.CompoundBrandBackgroundHover = brandHover
	p.CompoundBrandBackgroundPressed = brandPressed

	// Strokes.
	p.StrokeAccessible = text
	p.StrokeAccessibleHover = text
	p.StrokeAccessiblePressed = text
	p.StrokeAccessibleSelected = focus
	p.Stroke1 = text
	p.Stroke1Hover = text
	p.Stroke1Pressed = text
	p.Stroke1Selected = focus
	p.Stroke2 = text
	p.Stroke3 = text
	p.Stroke4 = text
	p.Stroke4Hover = text
	p.Stroke4Pressed = text
	p.StrokeDisabled = disabledText
	p.StrokeDisabled2 = disabledText
	p.StrokeSubtle = text
	p.StrokeOnBrand = onAccent
	p.StrokeOnBrand2 = onAccent
	p.BrandStroke1 = brandForeground
	p.BrandStroke2 = brandForeground
	p.BrandStroke2Hover = brandForeground
	p.BrandStroke2Pressed = brandForeground
	p.BrandStroke2Contrast = brandForeground
	p.CompoundBrandStroke = accent
	p.CompoundBrandStrokeHover = brandHover
	p.CompoundBrandStrokePressed = brandPressed
	p.TransparentStroke = clearStroke
	p.StrokeFocus1 = bg
	p.StrokeFocus2 = focus
	p.StrokeAlpha = text
	p.StrokeAlpha2 = text

	// Status colors.
	p.StatusSuccessBackground1 = bg
	p.StatusSuccessBackground2 = successFill
	p.StatusSuccessBackground3 = successFill
	p.StatusSuccessForeground1 = hcSuccess
	p.StatusSuccessForeground2 = hcSuccess
	p.StatusSuccessForeground3 = hcSuccess
	p.StatusSuccessBorder1 = hcSuccess
	p.StatusSuccessBorder2 = hcSuccess
	p.StatusSuccessBorderActive = hcSuccess
	p.StatusWarningBackground1 = bg
	p.StatusWarningBackground2 = warningFill
	p.StatusWarningBackground3 = warningFill
	p.StatusWarningForeground1 = hcWarning
	p.StatusWarningForeground2 = hcWarning
	p.StatusWarningForeground3 = hcWarning
	p.StatusWarningBorder1 = hcWarning
	p.StatusWarningBorder2 = hcWarning
	p.StatusWarningBorderActive = hcWarning
	p.StatusDangerBackground1 = bg
	p.StatusDangerBackground2 = dangerFill
	p.StatusDangerBackground3 = dangerFill
	p.StatusDangerBackground3Hover = mixColor(dangerFill, onAccent, 0.10)
	p.StatusDangerBackground3Pressed = mixColor(dangerFill, onAccent, 0.20)
	p.StatusDangerForeground1 = hcDanger
	p.StatusDangerForeground2 = hcDanger
	p.StatusDangerForeground3 = hcDanger
	p.StatusDangerBorder1 = hcDanger
	p.StatusDangerBorder2 = hcDanger
	p.StatusDangerBorderActive = hcDanger

	p.PaletteRedBackground1 = bg
	p.PaletteRedBackground3 = dangerFill
	p.PaletteRedForeground1 = hcDanger
	p.PaletteRedForeground3 = hcDanger
	p.PaletteRedBorder1 = hcDanger
	p.PaletteRedBorder2 = hcDanger
	p.PaletteGreenBackground1 = bg
	p.PaletteGreenBackground3 = successFill
	p.PaletteGreenForeground1 = hcSuccess
	p.PaletteGreenForeground3 = hcSuccess
	p.PaletteGreenBorder1 = hcSuccess
	p.PaletteGreenBorder2 = hcSuccess
	p.PaletteDarkOrangeBackground1 = bg
	p.PaletteDarkOrangeBackground3 = warningFill
	p.PaletteDarkOrangeForeground3 = hcWarning
	p.PaletteDarkOrangeBorder1 = hcWarning
	p.PaletteDarkOrangeBorder2 = hcWarning
	p.PaletteYellowBackground1 = bg
	p.PaletteYellowBackground2 = warningFill
	p.PaletteYellowBackground3 = warningFill
	p.PaletteYellowForeground1 = hcWarning
	p.PaletteYellowForeground2 = hcWarning
	p.PaletteYellowBorder1 = hcWarning
	p.PaletteYellowBorder2 = hcWarning

	// Shadows are unused by high-contrast visible borders, but keep the
	// shadow tokens opaque enough for components that reference them.
	p.ShadowAmbient = bg
	p.ShadowKey = bg
	p.ShadowAmbientLighter = bg
	p.ShadowKeyLighter = bg
	p.ShadowAmbientDarker = bg
	p.ShadowKeyDarker = bg
	p.BrandShadowAmbient = bg
	p.BrandShadowKey = bg
	return p
}

// highContrastWinUIResources derives WinUI 3 resource chrome for a
// high-contrast palette: opaque surfaces, visible borders and bright severity
// icon colors instead of the soft light/dark WinUI brushes.
func highContrastWinUIResources(p Palette) WinUIResources {
	return WinUIResources{
		TextPrimary:   p.Foreground1,
		TextSecondary: p.Foreground1,
		TextTertiary:  p.Foreground1,
		TextDisabled:  p.ForegroundDisabled,
		TextInverse:   p.ForegroundInverted,

		LayerFillDefault:     p.Background1,
		LayerFillAlt:         p.Background1,
		CardFillDefault:      p.Background1,
		CardFillSecondary:    p.Background2,
		CardStroke:           p.Stroke1,
		CardStrokeSolid:      p.Stroke1,
		SurfaceStrokeDefault: p.Stroke1,
		SurfaceStrokeFlyout:  p.Stroke1,
		DividerStroke:        p.Stroke1,

		SolidBackgroundBase:      p.Background1,
		SolidBackgroundSecondary: p.Background1,
		SolidBackgroundTertiary:  p.Background1,

		ControlFillDefault:         p.Background1,
		ControlFillSecondary:       p.Background1,
		ControlFillTertiary:        p.Background1,
		ControlFillDisabled:        p.Background1,
		ControlStrokeDefault:       p.Stroke1,
		ControlStrokeSecondary:     p.Stroke1,
		ControlStrongStrokeDefault: p.Stroke1,
		ControlStrongFillDefault:   p.Stroke1,
		SubtleFillSecondary:        p.SubtleBackgroundHover,
		SubtleFillTertiary:         p.SubtleBackgroundPressed,

		FocusStrokeOuter: p.StrokeFocus2,
		FocusStrokeInner: p.StrokeFocus1,

		AttentionBackground: p.Background1,
		SuccessBackground:   p.Background1,
		CautionBackground:   p.Background1,
		CriticalBackground:  p.Background1,
		SuccessIcon:         hcSuccess,
		CautionIcon:         hcWarning,
		CriticalIcon:        hcDanger,
	}
}
