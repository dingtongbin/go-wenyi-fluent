// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// WinUIResources carries the resolved Windows 11 WinUI 3 theme resource colors
// used for surface, chrome and severity brushes. They are derived explicitly
// from the active Palette's dark flag (LightPalette -> Light dictionary,
// DarkPalette -> Default/Dark dictionary); no ambient or global state is read.
//
// Source: microsoft/microsoft-ui-xaml at commit
// 1e1fac1ad0e21fcfe76effc7b2cfe8fc3d3738d9 (retrieved 2026-12-19):
//
//	controls/dev/CommonStyles/Common_themeresources_any.xaml
//	controls/dev/CommonStyles/ContentDialog_themeresources.xaml
//	controls/dev/CommonStyles/ToolTip_themeresources.xaml
//	controls/dev/InfoBar/InfoBar_themeresources.xaml
//
// testdata/winui3_resources_ref.json stores the resolved literals and
// winui_resources_internal_test.go verifies every field against them.
type WinUIResources struct {
	// Text fills.
	TextPrimary   wenyi.Color // TextFillColorPrimary
	TextSecondary wenyi.Color // TextFillColorSecondary
	TextTertiary  wenyi.Color // TextFillColorTertiary
	TextDisabled  wenyi.Color // TextFillColorDisabled
	TextInverse   wenyi.Color // TextFillColorInverse

	// Layers, cards and strokes.
	LayerFillDefault     wenyi.Color // LayerFillColorDefault
	LayerFillAlt         wenyi.Color // LayerFillColorAlt
	CardFillDefault      wenyi.Color // CardBackgroundFillColorDefault
	CardFillSecondary    wenyi.Color // CardBackgroundFillColorSecondary
	CardStroke           wenyi.Color // CardStrokeColorDefault
	CardStrokeSolid      wenyi.Color // CardStrokeColorDefaultSolid
	SurfaceStrokeDefault wenyi.Color // SurfaceStrokeColorDefault
	SurfaceStrokeFlyout  wenyi.Color // SurfaceStrokeColorFlyout
	DividerStroke        wenyi.Color // DividerStrokeColorDefault

	// Solid backgrounds used by dialogs and flyouts.
	SolidBackgroundBase      wenyi.Color // SolidBackgroundFillColorBase
	SolidBackgroundSecondary wenyi.Color // SolidBackgroundFillColorSecondary
	SolidBackgroundTertiary  wenyi.Color // SolidBackgroundFillColorTertiary

	// Control fills and strokes.
	ControlFillDefault         wenyi.Color // ControlFillColorDefault
	ControlFillSecondary       wenyi.Color // ControlFillColorSecondary
	ControlFillTertiary        wenyi.Color // ControlFillColorTertiary
	ControlFillDisabled        wenyi.Color // ControlFillColorDisabled
	ControlStrokeDefault       wenyi.Color // ControlStrokeColorDefault
	ControlStrokeSecondary     wenyi.Color // ControlStrokeColorSecondary
	ControlStrongStrokeDefault wenyi.Color // ControlStrongStrokeColorDefault
	ControlStrongFillDefault   wenyi.Color // ControlStrongFillColorDefault
	SubtleFillSecondary        wenyi.Color // SubtleFillColorSecondary
	SubtleFillTertiary         wenyi.Color // SubtleFillColorTertiary

	// Focus visuals.
	FocusStrokeOuter wenyi.Color // FocusStrokeColorOuter
	FocusStrokeInner wenyi.Color // FocusStrokeColorInner

	// InfoBar severity brushes (SystemFillColor* and *Background resources).
	AttentionBackground wenyi.Color // SystemFillColorAttentionBackground
	SuccessBackground   wenyi.Color // SystemFillColorSuccessBackground
	CautionBackground   wenyi.Color // SystemFillColorCautionBackground
	CriticalBackground  wenyi.Color // SystemFillColorCriticalBackground
	SuccessIcon         wenyi.Color // SystemFillColorSuccess
	CautionIcon         wenyi.Color // SystemFillColorCaution
	CriticalIcon        wenyi.Color // SystemFillColorCritical
}

// WinUI returns the official Windows 11 WinUI 3 resource colors for the
// palette's light or dark dictionary. The system accent color is user
// configurable and therefore stays on the explicit palette brand tokens.
func (p Palette) WinUI() WinUIResources {
	if p.IsHighContrast() {
		return highContrastWinUIResources(p)
	}
	if p.Dark {
		return darkWinUIResources()
	}
	return lightWinUIResources()
}

func lightWinUIResources() WinUIResources {
	return WinUIResources{
		TextPrimary:   wenyi.RGBA(0, 0, 0, 0xE4),
		TextSecondary: wenyi.RGBA(0, 0, 0, 0x9E),
		TextTertiary:  wenyi.RGBA(0, 0, 0, 0x72),
		TextDisabled:  wenyi.RGBA(0, 0, 0, 0x5C),
		TextInverse:   wenyi.RGBA(255, 255, 255, 0xFF),

		LayerFillDefault:     wenyi.RGBA(255, 255, 255, 0x80),
		LayerFillAlt:         wenyi.RGBA(255, 255, 255, 0xFF),
		CardFillDefault:      wenyi.RGBA(255, 255, 255, 0xB3),
		CardFillSecondary:    wenyi.RGBA(246, 246, 246, 0x80),
		CardStroke:           wenyi.RGBA(0, 0, 0, 0x0F),
		CardStrokeSolid:      wenyi.RGBA(0xEB, 0xEB, 0xEB, 0xFF),
		SurfaceStrokeDefault: wenyi.RGBA(0x75, 0x75, 0x75, 0x66),
		SurfaceStrokeFlyout:  wenyi.RGBA(0, 0, 0, 0x0F),
		DividerStroke:        wenyi.RGBA(0, 0, 0, 0x0F),

		SolidBackgroundBase:      wenyi.RGBA(0xF3, 0xF3, 0xF3, 0xFF),
		SolidBackgroundSecondary: wenyi.RGBA(0xEE, 0xEE, 0xEE, 0xFF),
		SolidBackgroundTertiary:  wenyi.RGBA(0xF9, 0xF9, 0xF9, 0xFF),

		ControlFillDefault:         wenyi.RGBA(255, 255, 255, 0xB3),
		ControlFillSecondary:       wenyi.RGBA(0xF9, 0xF9, 0xF9, 0x80),
		ControlFillTertiary:        wenyi.RGBA(0xF9, 0xF9, 0xF9, 0x4D),
		ControlFillDisabled:        wenyi.RGBA(0xF9, 0xF9, 0xF9, 0x4D),
		ControlStrokeDefault:       wenyi.RGBA(0, 0, 0, 0x0F),
		ControlStrokeSecondary:     wenyi.RGBA(0, 0, 0, 0x29),
		ControlStrongStrokeDefault: wenyi.RGBA(0, 0, 0, 0x72),
		ControlStrongFillDefault:   wenyi.RGBA(0, 0, 0, 0x72),
		SubtleFillSecondary:        wenyi.RGBA(0, 0, 0, 0x09),
		SubtleFillTertiary:         wenyi.RGBA(0, 0, 0, 0x06),

		FocusStrokeOuter: wenyi.RGBA(0, 0, 0, 0xE4),
		FocusStrokeInner: wenyi.RGBA(255, 255, 255, 0xB3),

		AttentionBackground: wenyi.RGBA(0xF6, 0xF6, 0xF6, 0x80),
		SuccessBackground:   wenyi.RGBA(0xDF, 0xF6, 0xDD, 0xFF),
		CautionBackground:   wenyi.RGBA(0xFF, 0xF4, 0xCE, 0xFF),
		CriticalBackground:  wenyi.RGBA(0xFD, 0xE7, 0xE9, 0xFF),
		SuccessIcon:         wenyi.RGBA(0x0F, 0x7B, 0x0F, 0xFF),
		CautionIcon:         wenyi.RGBA(0x9D, 0x5D, 0x00, 0xFF),
		CriticalIcon:        wenyi.RGBA(0xC4, 0x2B, 0x1C, 0xFF),
	}
}

func darkWinUIResources() WinUIResources {
	return WinUIResources{
		TextPrimary:   wenyi.RGBA(255, 255, 255, 0xFF),
		TextSecondary: wenyi.RGBA(255, 255, 255, 0xC5),
		TextTertiary:  wenyi.RGBA(255, 255, 255, 0x87),
		TextDisabled:  wenyi.RGBA(255, 255, 255, 0x5D),
		TextInverse:   wenyi.RGBA(0, 0, 0, 0xE4),

		LayerFillDefault:     wenyi.RGBA(0x3A, 0x3A, 0x3A, 0x4C),
		LayerFillAlt:         wenyi.RGBA(255, 255, 255, 0x0D),
		CardFillDefault:      wenyi.RGBA(255, 255, 255, 0x0D),
		CardFillSecondary:    wenyi.RGBA(255, 255, 255, 0x08),
		CardStroke:           wenyi.RGBA(0, 0, 0, 0x19),
		CardStrokeSolid:      wenyi.RGBA(0x1C, 0x1C, 0x1C, 0xFF),
		SurfaceStrokeDefault: wenyi.RGBA(0x75, 0x75, 0x75, 0x66),
		SurfaceStrokeFlyout:  wenyi.RGBA(0, 0, 0, 0x33),
		DividerStroke:        wenyi.RGBA(255, 255, 255, 0x15),

		SolidBackgroundBase:      wenyi.RGBA(0x20, 0x20, 0x20, 0xFF),
		SolidBackgroundSecondary: wenyi.RGBA(0x1C, 0x1C, 0x1C, 0xFF),
		SolidBackgroundTertiary:  wenyi.RGBA(0x28, 0x28, 0x28, 0xFF),

		ControlFillDefault:         wenyi.RGBA(255, 255, 255, 0x0F),
		ControlFillSecondary:       wenyi.RGBA(255, 255, 255, 0x15),
		ControlFillTertiary:        wenyi.RGBA(255, 255, 255, 0x08),
		ControlFillDisabled:        wenyi.RGBA(255, 255, 255, 0x0B),
		ControlStrokeDefault:       wenyi.RGBA(255, 255, 255, 0x12),
		ControlStrokeSecondary:     wenyi.RGBA(255, 255, 255, 0x18),
		ControlStrongStrokeDefault: wenyi.RGBA(255, 255, 255, 0x8B),
		ControlStrongFillDefault:   wenyi.RGBA(255, 255, 255, 0x8B),
		SubtleFillSecondary:        wenyi.RGBA(255, 255, 255, 0x0F),
		SubtleFillTertiary:         wenyi.RGBA(255, 255, 255, 0x0A),

		FocusStrokeOuter: wenyi.RGBA(255, 255, 255, 0xFF),
		FocusStrokeInner: wenyi.RGBA(0, 0, 0, 0xB3),

		AttentionBackground: wenyi.RGBA(255, 255, 255, 0x08),
		SuccessBackground:   wenyi.RGBA(0x39, 0x3D, 0x1B, 0xFF),
		CautionBackground:   wenyi.RGBA(0x43, 0x35, 0x19, 0xFF),
		CriticalBackground:  wenyi.RGBA(0x44, 0x27, 0x26, 0xFF),
		SuccessIcon:         wenyi.RGBA(0x6C, 0xCB, 0x5F, 0xFF),
		CautionIcon:         wenyi.RGBA(0xFC, 0xE1, 0x00, 0xFF),
		CriticalIcon:        wenyi.RGBA(0xFF, 0x99, 0xA4, 0xFF),
	}
}
