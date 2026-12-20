// SPDX-License-Identifier: Apache-2.0

// Code generated from the resolved @fluentui/tokens@1.0.0-alpha.25 webLightTheme and webDarkTheme values (testdata/fluent_theme_ref.json); DO NOT EDIT.

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// Palette is an explicit, immutable-by-convention set of resolved official Fluent 2
// (Fluent UI React v9, webLightTheme/webDarkTheme) color tokens. A Palette value is
// copied into the Kit and every component the Kit builds; there is no ambient or global
// palette. Compare and copy Palette values directly (it contains only value fields).
type Palette struct {
	// Name identifies the resolved upstream theme ("webLightTheme" or "webDarkTheme").
	Name string
	// Dark reports whether the palette is the dark web theme.
	Dark bool

	// Foreground colors.
	Foreground1                     wenyi.Color // colorNeutralForeground1
	Foreground1Hover                wenyi.Color // colorNeutralForeground1Hover
	Foreground1Pressed              wenyi.Color // colorNeutralForeground1Pressed
	Foreground1Selected             wenyi.Color // colorNeutralForeground1Selected
	Foreground2                     wenyi.Color // colorNeutralForeground2
	Foreground2Hover                wenyi.Color // colorNeutralForeground2Hover
	Foreground2Pressed              wenyi.Color // colorNeutralForeground2Pressed
	Foreground2Selected             wenyi.Color // colorNeutralForeground2Selected
	Foreground2BrandHover           wenyi.Color // colorNeutralForeground2BrandHover
	Foreground2BrandPressed         wenyi.Color // colorNeutralForeground2BrandPressed
	Foreground2BrandSelected        wenyi.Color // colorNeutralForeground2BrandSelected
	Foreground3                     wenyi.Color // colorNeutralForeground3
	Foreground3Hover                wenyi.Color // colorNeutralForeground3Hover
	Foreground3Pressed              wenyi.Color // colorNeutralForeground3Pressed
	Foreground3Selected             wenyi.Color // colorNeutralForeground3Selected
	Foreground3BrandHover           wenyi.Color // colorNeutralForeground3BrandHover
	Foreground3BrandPressed         wenyi.Color // colorNeutralForeground3BrandPressed
	Foreground3BrandSelected        wenyi.Color // colorNeutralForeground3BrandSelected
	Foreground4                     wenyi.Color // colorNeutralForeground4
	Foreground5                     wenyi.Color // colorNeutralForeground5
	ForegroundDisabled              wenyi.Color // colorNeutralForegroundDisabled
	ForegroundOnBrand               wenyi.Color // colorNeutralForegroundOnBrand
	ForegroundInverted              wenyi.Color // colorNeutralForegroundInverted
	ForegroundInvertedHover         wenyi.Color // colorNeutralForegroundInvertedHover
	ForegroundInvertedPressed       wenyi.Color // colorNeutralForegroundInvertedPressed
	ForegroundInvertedDisabled      wenyi.Color // colorNeutralForegroundInvertedDisabled
	Foreground1Static               wenyi.Color // colorNeutralForeground1Static
	ForegroundStaticInverted        wenyi.Color // colorNeutralForegroundStaticInverted
	ForegroundLink                  wenyi.Color // colorBrandForegroundLink
	ForegroundLinkHover             wenyi.Color // colorBrandForegroundLinkHover
	ForegroundLinkPressed           wenyi.Color // colorBrandForegroundLinkPressed
	BrandForeground1                wenyi.Color // colorBrandForeground1
	BrandForeground2                wenyi.Color // colorBrandForeground2
	BrandForeground2Hover           wenyi.Color // colorBrandForeground2Hover
	BrandForeground2Pressed         wenyi.Color // colorBrandForeground2Pressed
	BrandForegroundInverted         wenyi.Color // colorBrandForegroundInverted
	CompoundBrandForeground1        wenyi.Color // colorCompoundBrandForeground1
	CompoundBrandForeground1Hover   wenyi.Color // colorCompoundBrandForeground1Hover
	CompoundBrandForeground1Pressed wenyi.Color // colorCompoundBrandForeground1Pressed
	// Background colors.
	Background1                       wenyi.Color // colorNeutralBackground1
	Background1Hover                  wenyi.Color // colorNeutralBackground1Hover
	Background1Pressed                wenyi.Color // colorNeutralBackground1Pressed
	Background1Selected               wenyi.Color // colorNeutralBackground1Selected
	Background2                       wenyi.Color // colorNeutralBackground2
	Background2Hover                  wenyi.Color // colorNeutralBackground2Hover
	Background2Pressed                wenyi.Color // colorNeutralBackground2Pressed
	Background2Selected               wenyi.Color // colorNeutralBackground2Selected
	Background3                       wenyi.Color // colorNeutralBackground3
	Background3Hover                  wenyi.Color // colorNeutralBackground3Hover
	Background3Pressed                wenyi.Color // colorNeutralBackground3Pressed
	Background3Selected               wenyi.Color // colorNeutralBackground3Selected
	Background4                       wenyi.Color // colorNeutralBackground4
	Background4Hover                  wenyi.Color // colorNeutralBackground4Hover
	Background4Pressed                wenyi.Color // colorNeutralBackground4Pressed
	Background5                       wenyi.Color // colorNeutralBackground5
	Background5Hover                  wenyi.Color // colorNeutralBackground5Hover
	Background6                       wenyi.Color // colorNeutralBackground6
	BackgroundDisabled                wenyi.Color // colorNeutralBackgroundDisabled
	BackgroundDisabled2               wenyi.Color // colorNeutralBackgroundDisabled2
	BackgroundInverted                wenyi.Color // colorNeutralBackgroundInverted
	BackgroundInvertedHover           wenyi.Color // colorNeutralBackgroundInvertedHover
	BackgroundStatic                  wenyi.Color // colorNeutralBackgroundStatic
	BackgroundAlpha                   wenyi.Color // colorNeutralBackgroundAlpha
	BackgroundAlpha2                  wenyi.Color // colorNeutralBackgroundAlpha2
	SubtleBackground                  wenyi.Color // colorSubtleBackground
	SubtleBackgroundHover             wenyi.Color // colorSubtleBackgroundHover
	SubtleBackgroundPressed           wenyi.Color // colorSubtleBackgroundPressed
	SubtleBackgroundSelected          wenyi.Color // colorSubtleBackgroundSelected
	SubtleBackgroundLightAlphaHover   wenyi.Color // colorSubtleBackgroundLightAlphaHover
	SubtleBackgroundLightAlphaPressed wenyi.Color // colorSubtleBackgroundLightAlphaPressed
	BrandBackground                   wenyi.Color // colorBrandBackground
	BrandBackgroundHover              wenyi.Color // colorBrandBackgroundHover
	BrandBackgroundPressed            wenyi.Color // colorBrandBackgroundPressed
	BrandBackgroundSelected           wenyi.Color // colorBrandBackgroundSelected
	BrandBackground2                  wenyi.Color // colorBrandBackground2
	BrandBackground2Hover             wenyi.Color // colorBrandBackground2Hover
	BrandBackground2Pressed           wenyi.Color // colorBrandBackground2Pressed
	BrandBackgroundInverted           wenyi.Color // colorBrandBackgroundInverted
	BrandBackgroundInvertedHover      wenyi.Color // colorBrandBackgroundInvertedHover
	BrandBackgroundInvertedPressed    wenyi.Color // colorBrandBackgroundInvertedPressed
	BrandBackgroundInvertedSelected   wenyi.Color // colorBrandBackgroundInvertedSelected
	CompoundBrandBackground           wenyi.Color // colorCompoundBrandBackground
	CompoundBrandBackgroundHover      wenyi.Color // colorCompoundBrandBackgroundHover
	CompoundBrandBackgroundPressed    wenyi.Color // colorCompoundBrandBackgroundPressed
	CardBackground                    wenyi.Color // colorNeutralCardBackground
	CardBackgroundHover               wenyi.Color // colorNeutralCardBackgroundHover
	CardBackgroundPressed             wenyi.Color // colorNeutralCardBackgroundPressed
	CardBackgroundSelected            wenyi.Color // colorNeutralCardBackgroundSelected
	CardBackgroundDisabled            wenyi.Color // colorNeutralCardBackgroundDisabled
	BackgroundOverlay                 wenyi.Color // colorBackgroundOverlay
	ScrollbarOverlay                  wenyi.Color // colorScrollbarOverlay
	Stencil1                          wenyi.Color // colorNeutralStencil1
	Stencil1Alpha                     wenyi.Color // colorNeutralStencil1Alpha
	Stencil2                          wenyi.Color // colorNeutralStencil2
	Stencil2Alpha                     wenyi.Color // colorNeutralStencil2Alpha
	// Stroke colors.
	StrokeAccessible           wenyi.Color // colorNeutralStrokeAccessible
	StrokeAccessibleHover      wenyi.Color // colorNeutralStrokeAccessibleHover
	StrokeAccessiblePressed    wenyi.Color // colorNeutralStrokeAccessiblePressed
	StrokeAccessibleSelected   wenyi.Color // colorNeutralStrokeAccessibleSelected
	Stroke1                    wenyi.Color // colorNeutralStroke1
	Stroke1Hover               wenyi.Color // colorNeutralStroke1Hover
	Stroke1Pressed             wenyi.Color // colorNeutralStroke1Pressed
	Stroke1Selected            wenyi.Color // colorNeutralStroke1Selected
	Stroke2                    wenyi.Color // colorNeutralStroke2
	Stroke3                    wenyi.Color // colorNeutralStroke3
	Stroke4                    wenyi.Color // colorNeutralStroke4
	Stroke4Hover               wenyi.Color // colorNeutralStroke4Hover
	Stroke4Pressed             wenyi.Color // colorNeutralStroke4Pressed
	StrokeDisabled             wenyi.Color // colorNeutralStrokeDisabled
	StrokeDisabled2            wenyi.Color // colorNeutralStrokeDisabled2
	StrokeSubtle               wenyi.Color // colorNeutralStrokeSubtle
	StrokeOnBrand              wenyi.Color // colorNeutralStrokeOnBrand
	StrokeOnBrand2             wenyi.Color // colorNeutralStrokeOnBrand2
	BrandStroke1               wenyi.Color // colorBrandStroke1
	BrandStroke2               wenyi.Color // colorBrandStroke2
	BrandStroke2Hover          wenyi.Color // colorBrandStroke2Hover
	BrandStroke2Pressed        wenyi.Color // colorBrandStroke2Pressed
	BrandStroke2Contrast       wenyi.Color // colorBrandStroke2Contrast
	CompoundBrandStroke        wenyi.Color // colorCompoundBrandStroke
	CompoundBrandStrokeHover   wenyi.Color // colorCompoundBrandStrokeHover
	CompoundBrandStrokePressed wenyi.Color // colorCompoundBrandStrokePressed
	TransparentStroke          wenyi.Color // colorTransparentStroke
	StrokeFocus1               wenyi.Color // colorStrokeFocus1
	StrokeFocus2               wenyi.Color // colorStrokeFocus2
	StrokeAlpha                wenyi.Color // colorNeutralStrokeAlpha
	StrokeAlpha2               wenyi.Color // colorNeutralStrokeAlpha2
	// Status colors.
	PaletteRedBackground1          wenyi.Color // colorPaletteRedBackground1
	PaletteRedBackground3          wenyi.Color // colorPaletteRedBackground3
	PaletteRedForeground1          wenyi.Color // colorPaletteRedForeground1
	PaletteRedForeground3          wenyi.Color // colorPaletteRedForeground3
	PaletteRedBorder1              wenyi.Color // colorPaletteRedBorder1
	PaletteRedBorder2              wenyi.Color // colorPaletteRedBorder2
	PaletteGreenBackground1        wenyi.Color // colorPaletteGreenBackground1
	PaletteGreenBackground3        wenyi.Color // colorPaletteGreenBackground3
	PaletteGreenForeground1        wenyi.Color // colorPaletteGreenForeground1
	PaletteGreenForeground3        wenyi.Color // colorPaletteGreenForeground3
	PaletteGreenBorder1            wenyi.Color // colorPaletteGreenBorder1
	PaletteGreenBorder2            wenyi.Color // colorPaletteGreenBorder2
	PaletteDarkOrangeBackground1   wenyi.Color // colorPaletteDarkOrangeBackground1
	PaletteDarkOrangeBackground3   wenyi.Color // colorPaletteDarkOrangeBackground3
	PaletteDarkOrangeForeground3   wenyi.Color // colorPaletteDarkOrangeForeground3
	PaletteDarkOrangeBorder1       wenyi.Color // colorPaletteDarkOrangeBorder1
	PaletteDarkOrangeBorder2       wenyi.Color // colorPaletteDarkOrangeBorder2
	PaletteYellowBackground1       wenyi.Color // colorPaletteYellowBackground1
	PaletteYellowBackground2       wenyi.Color // colorPaletteYellowBackground2
	PaletteYellowBackground3       wenyi.Color // colorPaletteYellowBackground3
	PaletteYellowForeground1       wenyi.Color // colorPaletteYellowForeground1
	PaletteYellowForeground2       wenyi.Color // colorPaletteYellowForeground2
	PaletteYellowBorder1           wenyi.Color // colorPaletteYellowBorder1
	PaletteYellowBorder2           wenyi.Color // colorPaletteYellowBorder2
	StatusSuccessBackground1       wenyi.Color // colorStatusSuccessBackground1
	StatusSuccessBackground2       wenyi.Color // colorStatusSuccessBackground2
	StatusSuccessBackground3       wenyi.Color // colorStatusSuccessBackground3
	StatusSuccessForeground1       wenyi.Color // colorStatusSuccessForeground1
	StatusSuccessForeground2       wenyi.Color // colorStatusSuccessForeground2
	StatusSuccessForeground3       wenyi.Color // colorStatusSuccessForeground3
	StatusSuccessBorder1           wenyi.Color // colorStatusSuccessBorder1
	StatusSuccessBorder2           wenyi.Color // colorStatusSuccessBorder2
	StatusSuccessBorderActive      wenyi.Color // colorStatusSuccessBorderActive
	StatusWarningBackground1       wenyi.Color // colorStatusWarningBackground1
	StatusWarningBackground2       wenyi.Color // colorStatusWarningBackground2
	StatusWarningBackground3       wenyi.Color // colorStatusWarningBackground3
	StatusWarningForeground1       wenyi.Color // colorStatusWarningForeground1
	StatusWarningForeground2       wenyi.Color // colorStatusWarningForeground2
	StatusWarningForeground3       wenyi.Color // colorStatusWarningForeground3
	StatusWarningBorder1           wenyi.Color // colorStatusWarningBorder1
	StatusWarningBorder2           wenyi.Color // colorStatusWarningBorder2
	StatusWarningBorderActive      wenyi.Color // colorStatusWarningBorderActive
	StatusDangerBackground1        wenyi.Color // colorStatusDangerBackground1
	StatusDangerBackground2        wenyi.Color // colorStatusDangerBackground2
	StatusDangerBackground3        wenyi.Color // colorStatusDangerBackground3
	StatusDangerBackground3Hover   wenyi.Color // colorStatusDangerBackground3Hover
	StatusDangerBackground3Pressed wenyi.Color // colorStatusDangerBackground3Pressed
	StatusDangerForeground1        wenyi.Color // colorStatusDangerForeground1
	StatusDangerForeground2        wenyi.Color // colorStatusDangerForeground2
	StatusDangerForeground3        wenyi.Color // colorStatusDangerForeground3
	StatusDangerBorder1            wenyi.Color // colorStatusDangerBorder1
	StatusDangerBorder2            wenyi.Color // colorStatusDangerBorder2
	StatusDangerBorderActive       wenyi.Color // colorStatusDangerBorderActive
	// Shadow color colors.
	ShadowAmbient        wenyi.Color // colorNeutralShadowAmbient
	ShadowKey            wenyi.Color // colorNeutralShadowKey
	ShadowAmbientLighter wenyi.Color // colorNeutralShadowAmbientLighter
	ShadowKeyLighter     wenyi.Color // colorNeutralShadowKeyLighter
	ShadowAmbientDarker  wenyi.Color // colorNeutralShadowAmbientDarker
	ShadowKeyDarker      wenyi.Color // colorNeutralShadowKeyDarker
	BrandShadowAmbient   wenyi.Color // colorBrandShadowAmbient
	BrandShadowKey       wenyi.Color // colorBrandShadowKey
}

// LightPalette returns a fresh copy of the official Fluent 2 webLightTheme palette
// (brandWeb #0F6CBD ramp, neutral web surfaces).
func LightPalette() Palette {
	return Palette{
		Name: "webLightTheme",
		Dark: false,

		// Foreground
		Foreground1:                     wenyi.RGBA(36, 36, 36, 255),    // colorNeutralForeground1
		Foreground1Hover:                wenyi.RGBA(36, 36, 36, 255),    // colorNeutralForeground1Hover
		Foreground1Pressed:              wenyi.RGBA(36, 36, 36, 255),    // colorNeutralForeground1Pressed
		Foreground1Selected:             wenyi.RGBA(36, 36, 36, 255),    // colorNeutralForeground1Selected
		Foreground2:                     wenyi.RGBA(66, 66, 66, 255),    // colorNeutralForeground2
		Foreground2Hover:                wenyi.RGBA(36, 36, 36, 255),    // colorNeutralForeground2Hover
		Foreground2Pressed:              wenyi.RGBA(36, 36, 36, 255),    // colorNeutralForeground2Pressed
		Foreground2Selected:             wenyi.RGBA(36, 36, 36, 255),    // colorNeutralForeground2Selected
		Foreground2BrandHover:           wenyi.RGBA(15, 108, 189, 255),  // colorNeutralForeground2BrandHover
		Foreground2BrandPressed:         wenyi.RGBA(17, 94, 163, 255),   // colorNeutralForeground2BrandPressed
		Foreground2BrandSelected:        wenyi.RGBA(15, 108, 189, 255),  // colorNeutralForeground2BrandSelected
		Foreground3:                     wenyi.RGBA(97, 97, 97, 255),    // colorNeutralForeground3
		Foreground3Hover:                wenyi.RGBA(66, 66, 66, 255),    // colorNeutralForeground3Hover
		Foreground3Pressed:              wenyi.RGBA(66, 66, 66, 255),    // colorNeutralForeground3Pressed
		Foreground3Selected:             wenyi.RGBA(66, 66, 66, 255),    // colorNeutralForeground3Selected
		Foreground3BrandHover:           wenyi.RGBA(15, 108, 189, 255),  // colorNeutralForeground3BrandHover
		Foreground3BrandPressed:         wenyi.RGBA(17, 94, 163, 255),   // colorNeutralForeground3BrandPressed
		Foreground3BrandSelected:        wenyi.RGBA(15, 108, 189, 255),  // colorNeutralForeground3BrandSelected
		Foreground4:                     wenyi.RGBA(112, 112, 112, 255), // colorNeutralForeground4
		Foreground5:                     wenyi.RGBA(97, 97, 97, 255),    // colorNeutralForeground5
		ForegroundDisabled:              wenyi.RGBA(189, 189, 189, 255), // colorNeutralForegroundDisabled
		ForegroundOnBrand:               wenyi.RGBA(255, 255, 255, 255), // colorNeutralForegroundOnBrand
		ForegroundInverted:              wenyi.RGBA(255, 255, 255, 255), // colorNeutralForegroundInverted
		ForegroundInvertedHover:         wenyi.RGBA(255, 255, 255, 255), // colorNeutralForegroundInvertedHover
		ForegroundInvertedPressed:       wenyi.RGBA(255, 255, 255, 255), // colorNeutralForegroundInvertedPressed
		ForegroundInvertedDisabled:      wenyi.RGBA(255, 255, 255, 102), // colorNeutralForegroundInvertedDisabled
		Foreground1Static:               wenyi.RGBA(36, 36, 36, 255),    // colorNeutralForeground1Static
		ForegroundStaticInverted:        wenyi.RGBA(255, 255, 255, 255), // colorNeutralForegroundStaticInverted
		ForegroundLink:                  wenyi.RGBA(17, 94, 163, 255),   // colorBrandForegroundLink
		ForegroundLinkHover:             wenyi.RGBA(15, 84, 140, 255),   // colorBrandForegroundLinkHover
		ForegroundLinkPressed:           wenyi.RGBA(12, 59, 94, 255),    // colorBrandForegroundLinkPressed
		BrandForeground1:                wenyi.RGBA(15, 108, 189, 255),  // colorBrandForeground1
		BrandForeground2:                wenyi.RGBA(17, 94, 163, 255),   // colorBrandForeground2
		BrandForeground2Hover:           wenyi.RGBA(15, 84, 140, 255),   // colorBrandForeground2Hover
		BrandForeground2Pressed:         wenyi.RGBA(10, 46, 74, 255),    // colorBrandForeground2Pressed
		BrandForegroundInverted:         wenyi.RGBA(71, 158, 245, 255),  // colorBrandForegroundInverted
		CompoundBrandForeground1:        wenyi.RGBA(15, 108, 189, 255),  // colorCompoundBrandForeground1
		CompoundBrandForeground1Hover:   wenyi.RGBA(17, 94, 163, 255),   // colorCompoundBrandForeground1Hover
		CompoundBrandForeground1Pressed: wenyi.RGBA(15, 84, 140, 255),   // colorCompoundBrandForeground1Pressed

		// Background
		Background1:                       wenyi.RGBA(255, 255, 255, 255), // colorNeutralBackground1
		Background1Hover:                  wenyi.RGBA(245, 245, 245, 255), // colorNeutralBackground1Hover
		Background1Pressed:                wenyi.RGBA(224, 224, 224, 255), // colorNeutralBackground1Pressed
		Background1Selected:               wenyi.RGBA(235, 235, 235, 255), // colorNeutralBackground1Selected
		Background2:                       wenyi.RGBA(250, 250, 250, 255), // colorNeutralBackground2
		Background2Hover:                  wenyi.RGBA(240, 240, 240, 255), // colorNeutralBackground2Hover
		Background2Pressed:                wenyi.RGBA(219, 219, 219, 255), // colorNeutralBackground2Pressed
		Background2Selected:               wenyi.RGBA(230, 230, 230, 255), // colorNeutralBackground2Selected
		Background3:                       wenyi.RGBA(245, 245, 245, 255), // colorNeutralBackground3
		Background3Hover:                  wenyi.RGBA(235, 235, 235, 255), // colorNeutralBackground3Hover
		Background3Pressed:                wenyi.RGBA(214, 214, 214, 255), // colorNeutralBackground3Pressed
		Background3Selected:               wenyi.RGBA(224, 224, 224, 255), // colorNeutralBackground3Selected
		Background4:                       wenyi.RGBA(240, 240, 240, 255), // colorNeutralBackground4
		Background4Hover:                  wenyi.RGBA(250, 250, 250, 255), // colorNeutralBackground4Hover
		Background4Pressed:                wenyi.RGBA(245, 245, 245, 255), // colorNeutralBackground4Pressed
		Background5:                       wenyi.RGBA(235, 235, 235, 255), // colorNeutralBackground5
		Background5Hover:                  wenyi.RGBA(245, 245, 245, 255), // colorNeutralBackground5Hover
		Background6:                       wenyi.RGBA(230, 230, 230, 255), // colorNeutralBackground6
		BackgroundDisabled:                wenyi.RGBA(240, 240, 240, 255), // colorNeutralBackgroundDisabled
		BackgroundDisabled2:               wenyi.RGBA(255, 255, 255, 255), // colorNeutralBackgroundDisabled2
		BackgroundInverted:                wenyi.RGBA(41, 41, 41, 255),    // colorNeutralBackgroundInverted
		BackgroundInvertedHover:           wenyi.RGBA(61, 61, 61, 255),    // colorNeutralBackgroundInvertedHover
		BackgroundStatic:                  wenyi.RGBA(51, 51, 51, 255),    // colorNeutralBackgroundStatic
		BackgroundAlpha:                   wenyi.RGBA(255, 255, 255, 128), // colorNeutralBackgroundAlpha
		BackgroundAlpha2:                  wenyi.RGBA(255, 255, 255, 204), // colorNeutralBackgroundAlpha2
		SubtleBackground:                  wenyi.RGBA(0, 0, 0, 0),         // colorSubtleBackground
		SubtleBackgroundHover:             wenyi.RGBA(245, 245, 245, 255), // colorSubtleBackgroundHover
		SubtleBackgroundPressed:           wenyi.RGBA(224, 224, 224, 255), // colorSubtleBackgroundPressed
		SubtleBackgroundSelected:          wenyi.RGBA(235, 235, 235, 255), // colorSubtleBackgroundSelected
		SubtleBackgroundLightAlphaHover:   wenyi.RGBA(255, 255, 255, 179), // colorSubtleBackgroundLightAlphaHover
		SubtleBackgroundLightAlphaPressed: wenyi.RGBA(255, 255, 255, 128), // colorSubtleBackgroundLightAlphaPressed
		BrandBackground:                   wenyi.RGBA(15, 108, 189, 255),  // colorBrandBackground
		BrandBackgroundHover:              wenyi.RGBA(17, 94, 163, 255),   // colorBrandBackgroundHover
		BrandBackgroundPressed:            wenyi.RGBA(12, 59, 94, 255),    // colorBrandBackgroundPressed
		BrandBackgroundSelected:           wenyi.RGBA(15, 84, 140, 255),   // colorBrandBackgroundSelected
		BrandBackground2:                  wenyi.RGBA(235, 243, 252, 255), // colorBrandBackground2
		BrandBackground2Hover:             wenyi.RGBA(207, 228, 250, 255), // colorBrandBackground2Hover
		BrandBackground2Pressed:           wenyi.RGBA(150, 198, 250, 255), // colorBrandBackground2Pressed
		BrandBackgroundInverted:           wenyi.RGBA(255, 255, 255, 255), // colorBrandBackgroundInverted
		BrandBackgroundInvertedHover:      wenyi.RGBA(235, 243, 252, 255), // colorBrandBackgroundInvertedHover
		BrandBackgroundInvertedPressed:    wenyi.RGBA(180, 214, 250, 255), // colorBrandBackgroundInvertedPressed
		BrandBackgroundInvertedSelected:   wenyi.RGBA(207, 228, 250, 255), // colorBrandBackgroundInvertedSelected
		CompoundBrandBackground:           wenyi.RGBA(15, 108, 189, 255),  // colorCompoundBrandBackground
		CompoundBrandBackgroundHover:      wenyi.RGBA(17, 94, 163, 255),   // colorCompoundBrandBackgroundHover
		CompoundBrandBackgroundPressed:    wenyi.RGBA(15, 84, 140, 255),   // colorCompoundBrandBackgroundPressed
		CardBackground:                    wenyi.RGBA(250, 250, 250, 255), // colorNeutralCardBackground
		CardBackgroundHover:               wenyi.RGBA(255, 255, 255, 255), // colorNeutralCardBackgroundHover
		CardBackgroundPressed:             wenyi.RGBA(245, 245, 245, 255), // colorNeutralCardBackgroundPressed
		CardBackgroundSelected:            wenyi.RGBA(235, 235, 235, 255), // colorNeutralCardBackgroundSelected
		CardBackgroundDisabled:            wenyi.RGBA(240, 240, 240, 255), // colorNeutralCardBackgroundDisabled
		BackgroundOverlay:                 wenyi.RGBA(0, 0, 0, 102),       // colorBackgroundOverlay
		ScrollbarOverlay:                  wenyi.RGBA(0, 0, 0, 128),       // colorScrollbarOverlay
		Stencil1:                          wenyi.RGBA(230, 230, 230, 255), // colorNeutralStencil1
		Stencil1Alpha:                     wenyi.RGBA(0, 0, 0, 26),        // colorNeutralStencil1Alpha
		Stencil2:                          wenyi.RGBA(250, 250, 250, 255), // colorNeutralStencil2
		Stencil2Alpha:                     wenyi.RGBA(0, 0, 0, 13),        // colorNeutralStencil2Alpha

		// Stroke
		StrokeAccessible:           wenyi.RGBA(97, 97, 97, 255),    // colorNeutralStrokeAccessible
		StrokeAccessibleHover:      wenyi.RGBA(87, 87, 87, 255),    // colorNeutralStrokeAccessibleHover
		StrokeAccessiblePressed:    wenyi.RGBA(77, 77, 77, 255),    // colorNeutralStrokeAccessiblePressed
		StrokeAccessibleSelected:   wenyi.RGBA(15, 108, 189, 255),  // colorNeutralStrokeAccessibleSelected
		Stroke1:                    wenyi.RGBA(209, 209, 209, 255), // colorNeutralStroke1
		Stroke1Hover:               wenyi.RGBA(199, 199, 199, 255), // colorNeutralStroke1Hover
		Stroke1Pressed:             wenyi.RGBA(179, 179, 179, 255), // colorNeutralStroke1Pressed
		Stroke1Selected:            wenyi.RGBA(189, 189, 189, 255), // colorNeutralStroke1Selected
		Stroke2:                    wenyi.RGBA(224, 224, 224, 255), // colorNeutralStroke2
		Stroke3:                    wenyi.RGBA(240, 240, 240, 255), // colorNeutralStroke3
		Stroke4:                    wenyi.RGBA(235, 235, 235, 255), // colorNeutralStroke4
		Stroke4Hover:               wenyi.RGBA(224, 224, 224, 255), // colorNeutralStroke4Hover
		Stroke4Pressed:             wenyi.RGBA(214, 214, 214, 255), // colorNeutralStroke4Pressed
		StrokeDisabled:             wenyi.RGBA(224, 224, 224, 255), // colorNeutralStrokeDisabled
		StrokeDisabled2:            wenyi.RGBA(235, 235, 235, 255), // colorNeutralStrokeDisabled2
		StrokeSubtle:               wenyi.RGBA(224, 224, 224, 255), // colorNeutralStrokeSubtle
		StrokeOnBrand:              wenyi.RGBA(255, 255, 255, 255), // colorNeutralStrokeOnBrand
		StrokeOnBrand2:             wenyi.RGBA(255, 255, 255, 255), // colorNeutralStrokeOnBrand2
		BrandStroke1:               wenyi.RGBA(15, 108, 189, 255),  // colorBrandStroke1
		BrandStroke2:               wenyi.RGBA(180, 214, 250, 255), // colorBrandStroke2
		BrandStroke2Hover:          wenyi.RGBA(119, 183, 247, 255), // colorBrandStroke2Hover
		BrandStroke2Pressed:        wenyi.RGBA(15, 108, 189, 255),  // colorBrandStroke2Pressed
		BrandStroke2Contrast:       wenyi.RGBA(180, 214, 250, 255), // colorBrandStroke2Contrast
		CompoundBrandStroke:        wenyi.RGBA(15, 108, 189, 255),  // colorCompoundBrandStroke
		CompoundBrandStrokeHover:   wenyi.RGBA(17, 94, 163, 255),   // colorCompoundBrandStrokeHover
		CompoundBrandStrokePressed: wenyi.RGBA(15, 84, 140, 255),   // colorCompoundBrandStrokePressed
		TransparentStroke:          wenyi.RGBA(0, 0, 0, 0),         // colorTransparentStroke
		StrokeFocus1:               wenyi.RGBA(255, 255, 255, 255), // colorStrokeFocus1
		StrokeFocus2:               wenyi.RGBA(0, 0, 0, 255),       // colorStrokeFocus2
		StrokeAlpha:                wenyi.RGBA(0, 0, 0, 13),        // colorNeutralStrokeAlpha
		StrokeAlpha2:               wenyi.RGBA(255, 255, 255, 51),  // colorNeutralStrokeAlpha2

		// Status
		PaletteRedBackground1:          wenyi.RGBA(253, 246, 246, 255), // colorPaletteRedBackground1
		PaletteRedBackground3:          wenyi.RGBA(209, 52, 56, 255),   // colorPaletteRedBackground3
		PaletteRedForeground1:          wenyi.RGBA(188, 47, 50, 255),   // colorPaletteRedForeground1
		PaletteRedForeground3:          wenyi.RGBA(209, 52, 56, 255),   // colorPaletteRedForeground3
		PaletteRedBorder1:              wenyi.RGBA(241, 187, 188, 255), // colorPaletteRedBorder1
		PaletteRedBorder2:              wenyi.RGBA(209, 52, 56, 255),   // colorPaletteRedBorder2
		PaletteGreenBackground1:        wenyi.RGBA(241, 250, 241, 255), // colorPaletteGreenBackground1
		PaletteGreenBackground3:        wenyi.RGBA(16, 124, 16, 255),   // colorPaletteGreenBackground3
		PaletteGreenForeground1:        wenyi.RGBA(14, 112, 14, 255),   // colorPaletteGreenForeground1
		PaletteGreenForeground3:        wenyi.RGBA(16, 124, 16, 255),   // colorPaletteGreenForeground3
		PaletteGreenBorder1:            wenyi.RGBA(159, 216, 159, 255), // colorPaletteGreenBorder1
		PaletteGreenBorder2:            wenyi.RGBA(16, 124, 16, 255),   // colorPaletteGreenBorder2
		PaletteDarkOrangeBackground1:   wenyi.RGBA(253, 246, 243, 255), // colorPaletteDarkOrangeBackground1
		PaletteDarkOrangeBackground3:   wenyi.RGBA(218, 59, 1, 255),    // colorPaletteDarkOrangeBackground3
		PaletteDarkOrangeForeground3:   wenyi.RGBA(218, 59, 1, 255),    // colorPaletteDarkOrangeForeground3
		PaletteDarkOrangeBorder1:       wenyi.RGBA(244, 191, 171, 255), // colorPaletteDarkOrangeBorder1
		PaletteDarkOrangeBorder2:       wenyi.RGBA(218, 59, 1, 255),    // colorPaletteDarkOrangeBorder2
		PaletteYellowBackground1:       wenyi.RGBA(255, 254, 245, 255), // colorPaletteYellowBackground1
		PaletteYellowBackground2:       wenyi.RGBA(254, 247, 178, 255), // colorPaletteYellowBackground2
		PaletteYellowBackground3:       wenyi.RGBA(253, 227, 0, 255),   // colorPaletteYellowBackground3
		PaletteYellowForeground1:       wenyi.RGBA(129, 116, 0, 255),   // colorPaletteYellowForeground1
		PaletteYellowForeground2:       wenyi.RGBA(129, 116, 0, 255),   // colorPaletteYellowForeground2
		PaletteYellowBorder1:           wenyi.RGBA(254, 247, 178, 255), // colorPaletteYellowBorder1
		PaletteYellowBorder2:           wenyi.RGBA(253, 227, 0, 255),   // colorPaletteYellowBorder2
		StatusSuccessBackground1:       wenyi.RGBA(241, 250, 241, 255), // colorStatusSuccessBackground1
		StatusSuccessBackground2:       wenyi.RGBA(159, 216, 159, 255), // colorStatusSuccessBackground2
		StatusSuccessBackground3:       wenyi.RGBA(16, 124, 16, 255),   // colorStatusSuccessBackground3
		StatusSuccessForeground1:       wenyi.RGBA(14, 112, 14, 255),   // colorStatusSuccessForeground1
		StatusSuccessForeground2:       wenyi.RGBA(9, 69, 9, 255),      // colorStatusSuccessForeground2
		StatusSuccessForeground3:       wenyi.RGBA(16, 124, 16, 255),   // colorStatusSuccessForeground3
		StatusSuccessBorder1:           wenyi.RGBA(159, 216, 159, 255), // colorStatusSuccessBorder1
		StatusSuccessBorder2:           wenyi.RGBA(16, 124, 16, 255),   // colorStatusSuccessBorder2
		StatusSuccessBorderActive:      wenyi.RGBA(16, 124, 16, 255),   // colorStatusSuccessBorderActive
		StatusWarningBackground1:       wenyi.RGBA(255, 249, 245, 255), // colorStatusWarningBackground1
		StatusWarningBackground2:       wenyi.RGBA(253, 207, 180, 255), // colorStatusWarningBackground2
		StatusWarningBackground3:       wenyi.RGBA(247, 99, 12, 255),   // colorStatusWarningBackground3
		StatusWarningForeground1:       wenyi.RGBA(188, 75, 9, 255),    // colorStatusWarningForeground1
		StatusWarningForeground2:       wenyi.RGBA(138, 55, 7, 255),    // colorStatusWarningForeground2
		StatusWarningForeground3:       wenyi.RGBA(188, 75, 9, 255),    // colorStatusWarningForeground3
		StatusWarningBorder1:           wenyi.RGBA(253, 207, 180, 255), // colorStatusWarningBorder1
		StatusWarningBorder2:           wenyi.RGBA(188, 75, 9, 255),    // colorStatusWarningBorder2
		StatusWarningBorderActive:      wenyi.RGBA(247, 99, 12, 255),   // colorStatusWarningBorderActive
		StatusDangerBackground1:        wenyi.RGBA(253, 243, 244, 255), // colorStatusDangerBackground1
		StatusDangerBackground2:        wenyi.RGBA(238, 172, 178, 255), // colorStatusDangerBackground2
		StatusDangerBackground3:        wenyi.RGBA(197, 15, 31, 255),   // colorStatusDangerBackground3
		StatusDangerBackground3Hover:   wenyi.RGBA(177, 14, 28, 255),   // colorStatusDangerBackground3Hover
		StatusDangerBackground3Pressed: wenyi.RGBA(150, 11, 24, 255),   // colorStatusDangerBackground3Pressed
		StatusDangerForeground1:        wenyi.RGBA(177, 14, 28, 255),   // colorStatusDangerForeground1
		StatusDangerForeground2:        wenyi.RGBA(110, 8, 17, 255),    // colorStatusDangerForeground2
		StatusDangerForeground3:        wenyi.RGBA(197, 15, 31, 255),   // colorStatusDangerForeground3
		StatusDangerBorder1:            wenyi.RGBA(238, 172, 178, 255), // colorStatusDangerBorder1
		StatusDangerBorder2:            wenyi.RGBA(197, 15, 31, 255),   // colorStatusDangerBorder2
		StatusDangerBorderActive:       wenyi.RGBA(197, 15, 31, 255),   // colorStatusDangerBorderActive

		// Shadow color
		ShadowAmbient:        wenyi.RGBA(0, 0, 0, 31), // colorNeutralShadowAmbient
		ShadowKey:            wenyi.RGBA(0, 0, 0, 36), // colorNeutralShadowKey
		ShadowAmbientLighter: wenyi.RGBA(0, 0, 0, 15), // colorNeutralShadowAmbientLighter
		ShadowKeyLighter:     wenyi.RGBA(0, 0, 0, 18), // colorNeutralShadowKeyLighter
		ShadowAmbientDarker:  wenyi.RGBA(0, 0, 0, 51), // colorNeutralShadowAmbientDarker
		ShadowKeyDarker:      wenyi.RGBA(0, 0, 0, 61), // colorNeutralShadowKeyDarker
		BrandShadowAmbient:   wenyi.RGBA(0, 0, 0, 77), // colorBrandShadowAmbient
		BrandShadowKey:       wenyi.RGBA(0, 0, 0, 64), // colorBrandShadowKey
	}
}

// DarkPalette returns a fresh copy of the official Fluent 2 webDarkTheme palette
// (brandWeb #0F6CBD ramp on dark neutral surfaces).
func DarkPalette() Palette {
	return Palette{
		Name: "webDarkTheme",
		Dark: true,

		// Foreground
		Foreground1:                     wenyi.RGBA(255, 255, 255, 255), // colorNeutralForeground1
		Foreground1Hover:                wenyi.RGBA(255, 255, 255, 255), // colorNeutralForeground1Hover
		Foreground1Pressed:              wenyi.RGBA(255, 255, 255, 255), // colorNeutralForeground1Pressed
		Foreground1Selected:             wenyi.RGBA(255, 255, 255, 255), // colorNeutralForeground1Selected
		Foreground2:                     wenyi.RGBA(214, 214, 214, 255), // colorNeutralForeground2
		Foreground2Hover:                wenyi.RGBA(255, 255, 255, 255), // colorNeutralForeground2Hover
		Foreground2Pressed:              wenyi.RGBA(255, 255, 255, 255), // colorNeutralForeground2Pressed
		Foreground2Selected:             wenyi.RGBA(255, 255, 255, 255), // colorNeutralForeground2Selected
		Foreground2BrandHover:           wenyi.RGBA(71, 158, 245, 255),  // colorNeutralForeground2BrandHover
		Foreground2BrandPressed:         wenyi.RGBA(40, 134, 222, 255),  // colorNeutralForeground2BrandPressed
		Foreground2BrandSelected:        wenyi.RGBA(71, 158, 245, 255),  // colorNeutralForeground2BrandSelected
		Foreground3:                     wenyi.RGBA(173, 173, 173, 255), // colorNeutralForeground3
		Foreground3Hover:                wenyi.RGBA(214, 214, 214, 255), // colorNeutralForeground3Hover
		Foreground3Pressed:              wenyi.RGBA(214, 214, 214, 255), // colorNeutralForeground3Pressed
		Foreground3Selected:             wenyi.RGBA(214, 214, 214, 255), // colorNeutralForeground3Selected
		Foreground3BrandHover:           wenyi.RGBA(71, 158, 245, 255),  // colorNeutralForeground3BrandHover
		Foreground3BrandPressed:         wenyi.RGBA(40, 134, 222, 255),  // colorNeutralForeground3BrandPressed
		Foreground3BrandSelected:        wenyi.RGBA(71, 158, 245, 255),  // colorNeutralForeground3BrandSelected
		Foreground4:                     wenyi.RGBA(153, 153, 153, 255), // colorNeutralForeground4
		Foreground5:                     wenyi.RGBA(173, 173, 173, 255), // colorNeutralForeground5
		ForegroundDisabled:              wenyi.RGBA(92, 92, 92, 255),    // colorNeutralForegroundDisabled
		ForegroundOnBrand:               wenyi.RGBA(255, 255, 255, 255), // colorNeutralForegroundOnBrand
		ForegroundInverted:              wenyi.RGBA(36, 36, 36, 255),    // colorNeutralForegroundInverted
		ForegroundInvertedHover:         wenyi.RGBA(36, 36, 36, 255),    // colorNeutralForegroundInvertedHover
		ForegroundInvertedPressed:       wenyi.RGBA(36, 36, 36, 255),    // colorNeutralForegroundInvertedPressed
		ForegroundInvertedDisabled:      wenyi.RGBA(255, 255, 255, 102), // colorNeutralForegroundInvertedDisabled
		Foreground1Static:               wenyi.RGBA(36, 36, 36, 255),    // colorNeutralForeground1Static
		ForegroundStaticInverted:        wenyi.RGBA(255, 255, 255, 255), // colorNeutralForegroundStaticInverted
		ForegroundLink:                  wenyi.RGBA(71, 158, 245, 255),  // colorBrandForegroundLink
		ForegroundLinkHover:             wenyi.RGBA(98, 171, 245, 255),  // colorBrandForegroundLinkHover
		ForegroundLinkPressed:           wenyi.RGBA(40, 134, 222, 255),  // colorBrandForegroundLinkPressed
		BrandForeground1:                wenyi.RGBA(71, 158, 245, 255),  // colorBrandForeground1
		BrandForeground2:                wenyi.RGBA(98, 171, 245, 255),  // colorBrandForeground2
		BrandForeground2Hover:           wenyi.RGBA(150, 198, 250, 255), // colorBrandForeground2Hover
		BrandForeground2Pressed:         wenyi.RGBA(235, 243, 252, 255), // colorBrandForeground2Pressed
		BrandForegroundInverted:         wenyi.RGBA(15, 108, 189, 255),  // colorBrandForegroundInverted
		CompoundBrandForeground1:        wenyi.RGBA(71, 158, 245, 255),  // colorCompoundBrandForeground1
		CompoundBrandForeground1Hover:   wenyi.RGBA(98, 171, 245, 255),  // colorCompoundBrandForeground1Hover
		CompoundBrandForeground1Pressed: wenyi.RGBA(40, 134, 222, 255),  // colorCompoundBrandForeground1Pressed

		// Background
		Background1:                       wenyi.RGBA(41, 41, 41, 255),    // colorNeutralBackground1
		Background1Hover:                  wenyi.RGBA(61, 61, 61, 255),    // colorNeutralBackground1Hover
		Background1Pressed:                wenyi.RGBA(31, 31, 31, 255),    // colorNeutralBackground1Pressed
		Background1Selected:               wenyi.RGBA(56, 56, 56, 255),    // colorNeutralBackground1Selected
		Background2:                       wenyi.RGBA(31, 31, 31, 255),    // colorNeutralBackground2
		Background2Hover:                  wenyi.RGBA(51, 51, 51, 255),    // colorNeutralBackground2Hover
		Background2Pressed:                wenyi.RGBA(20, 20, 20, 255),    // colorNeutralBackground2Pressed
		Background2Selected:               wenyi.RGBA(46, 46, 46, 255),    // colorNeutralBackground2Selected
		Background3:                       wenyi.RGBA(20, 20, 20, 255),    // colorNeutralBackground3
		Background3Hover:                  wenyi.RGBA(41, 41, 41, 255),    // colorNeutralBackground3Hover
		Background3Pressed:                wenyi.RGBA(10, 10, 10, 255),    // colorNeutralBackground3Pressed
		Background3Selected:               wenyi.RGBA(36, 36, 36, 255),    // colorNeutralBackground3Selected
		Background4:                       wenyi.RGBA(10, 10, 10, 255),    // colorNeutralBackground4
		Background4Hover:                  wenyi.RGBA(31, 31, 31, 255),    // colorNeutralBackground4Hover
		Background4Pressed:                wenyi.RGBA(0, 0, 0, 255),       // colorNeutralBackground4Pressed
		Background5:                       wenyi.RGBA(0, 0, 0, 255),       // colorNeutralBackground5
		Background5Hover:                  wenyi.RGBA(20, 20, 20, 255),    // colorNeutralBackground5Hover
		Background6:                       wenyi.RGBA(51, 51, 51, 255),    // colorNeutralBackground6
		BackgroundDisabled:                wenyi.RGBA(20, 20, 20, 255),    // colorNeutralBackgroundDisabled
		BackgroundDisabled2:               wenyi.RGBA(41, 41, 41, 255),    // colorNeutralBackgroundDisabled2
		BackgroundInverted:                wenyi.RGBA(255, 255, 255, 255), // colorNeutralBackgroundInverted
		BackgroundInvertedHover:           wenyi.RGBA(245, 245, 245, 255), // colorNeutralBackgroundInvertedHover
		BackgroundStatic:                  wenyi.RGBA(61, 61, 61, 255),    // colorNeutralBackgroundStatic
		BackgroundAlpha:                   wenyi.RGBA(26, 26, 26, 128),    // colorNeutralBackgroundAlpha
		BackgroundAlpha2:                  wenyi.RGBA(31, 31, 31, 179),    // colorNeutralBackgroundAlpha2
		SubtleBackground:                  wenyi.RGBA(0, 0, 0, 0),         // colorSubtleBackground
		SubtleBackgroundHover:             wenyi.RGBA(56, 56, 56, 255),    // colorSubtleBackgroundHover
		SubtleBackgroundPressed:           wenyi.RGBA(46, 46, 46, 255),    // colorSubtleBackgroundPressed
		SubtleBackgroundSelected:          wenyi.RGBA(51, 51, 51, 255),    // colorSubtleBackgroundSelected
		SubtleBackgroundLightAlphaHover:   wenyi.RGBA(36, 36, 36, 204),    // colorSubtleBackgroundLightAlphaHover
		SubtleBackgroundLightAlphaPressed: wenyi.RGBA(36, 36, 36, 128),    // colorSubtleBackgroundLightAlphaPressed
		BrandBackground:                   wenyi.RGBA(17, 94, 163, 255),   // colorBrandBackground
		BrandBackgroundHover:              wenyi.RGBA(15, 108, 189, 255),  // colorBrandBackgroundHover
		BrandBackgroundPressed:            wenyi.RGBA(12, 59, 94, 255),    // colorBrandBackgroundPressed
		BrandBackgroundSelected:           wenyi.RGBA(15, 84, 140, 255),   // colorBrandBackgroundSelected
		BrandBackground2:                  wenyi.RGBA(8, 35, 56, 255),     // colorBrandBackground2
		BrandBackground2Hover:             wenyi.RGBA(12, 59, 94, 255),    // colorBrandBackground2Hover
		BrandBackground2Pressed:           wenyi.RGBA(6, 23, 36, 255),     // colorBrandBackground2Pressed
		BrandBackgroundInverted:           wenyi.RGBA(255, 255, 255, 255), // colorBrandBackgroundInverted
		BrandBackgroundInvertedHover:      wenyi.RGBA(235, 243, 252, 255), // colorBrandBackgroundInvertedHover
		BrandBackgroundInvertedPressed:    wenyi.RGBA(180, 214, 250, 255), // colorBrandBackgroundInvertedPressed
		BrandBackgroundInvertedSelected:   wenyi.RGBA(207, 228, 250, 255), // colorBrandBackgroundInvertedSelected
		CompoundBrandBackground:           wenyi.RGBA(71, 158, 245, 255),  // colorCompoundBrandBackground
		CompoundBrandBackgroundHover:      wenyi.RGBA(98, 171, 245, 255),  // colorCompoundBrandBackgroundHover
		CompoundBrandBackgroundPressed:    wenyi.RGBA(40, 134, 222, 255),  // colorCompoundBrandBackgroundPressed
		CardBackground:                    wenyi.RGBA(51, 51, 51, 255),    // colorNeutralCardBackground
		CardBackgroundHover:               wenyi.RGBA(61, 61, 61, 255),    // colorNeutralCardBackgroundHover
		CardBackgroundPressed:             wenyi.RGBA(46, 46, 46, 255),    // colorNeutralCardBackgroundPressed
		CardBackgroundSelected:            wenyi.RGBA(56, 56, 56, 255),    // colorNeutralCardBackgroundSelected
		CardBackgroundDisabled:            wenyi.RGBA(20, 20, 20, 255),    // colorNeutralCardBackgroundDisabled
		BackgroundOverlay:                 wenyi.RGBA(0, 0, 0, 128),       // colorBackgroundOverlay
		ScrollbarOverlay:                  wenyi.RGBA(255, 255, 255, 153), // colorScrollbarOverlay
		Stencil1:                          wenyi.RGBA(87, 87, 87, 255),    // colorNeutralStencil1
		Stencil1Alpha:                     wenyi.RGBA(255, 255, 255, 26),  // colorNeutralStencil1Alpha
		Stencil2:                          wenyi.RGBA(51, 51, 51, 255),    // colorNeutralStencil2
		Stencil2Alpha:                     wenyi.RGBA(255, 255, 255, 13),  // colorNeutralStencil2Alpha

		// Stroke
		StrokeAccessible:           wenyi.RGBA(173, 173, 173, 255), // colorNeutralStrokeAccessible
		StrokeAccessibleHover:      wenyi.RGBA(189, 189, 189, 255), // colorNeutralStrokeAccessibleHover
		StrokeAccessiblePressed:    wenyi.RGBA(179, 179, 179, 255), // colorNeutralStrokeAccessiblePressed
		StrokeAccessibleSelected:   wenyi.RGBA(71, 158, 245, 255),  // colorNeutralStrokeAccessibleSelected
		Stroke1:                    wenyi.RGBA(102, 102, 102, 255), // colorNeutralStroke1
		Stroke1Hover:               wenyi.RGBA(117, 117, 117, 255), // colorNeutralStroke1Hover
		Stroke1Pressed:             wenyi.RGBA(107, 107, 107, 255), // colorNeutralStroke1Pressed
		Stroke1Selected:            wenyi.RGBA(112, 112, 112, 255), // colorNeutralStroke1Selected
		Stroke2:                    wenyi.RGBA(82, 82, 82, 255),    // colorNeutralStroke2
		Stroke3:                    wenyi.RGBA(61, 61, 61, 255),    // colorNeutralStroke3
		Stroke4:                    wenyi.RGBA(61, 61, 61, 255),    // colorNeutralStroke4
		Stroke4Hover:               wenyi.RGBA(46, 46, 46, 255),    // colorNeutralStroke4Hover
		Stroke4Pressed:             wenyi.RGBA(36, 36, 36, 255),    // colorNeutralStroke4Pressed
		StrokeDisabled:             wenyi.RGBA(66, 66, 66, 255),    // colorNeutralStrokeDisabled
		StrokeDisabled2:            wenyi.RGBA(61, 61, 61, 255),    // colorNeutralStrokeDisabled2
		StrokeSubtle:               wenyi.RGBA(10, 10, 10, 255),    // colorNeutralStrokeSubtle
		StrokeOnBrand:              wenyi.RGBA(41, 41, 41, 255),    // colorNeutralStrokeOnBrand
		StrokeOnBrand2:             wenyi.RGBA(255, 255, 255, 255), // colorNeutralStrokeOnBrand2
		BrandStroke1:               wenyi.RGBA(71, 158, 245, 255),  // colorBrandStroke1
		BrandStroke2:               wenyi.RGBA(14, 71, 117, 255),   // colorBrandStroke2
		BrandStroke2Hover:          wenyi.RGBA(14, 71, 117, 255),   // colorBrandStroke2Hover
		BrandStroke2Pressed:        wenyi.RGBA(10, 46, 74, 255),    // colorBrandStroke2Pressed
		BrandStroke2Contrast:       wenyi.RGBA(14, 71, 117, 255),   // colorBrandStroke2Contrast
		CompoundBrandStroke:        wenyi.RGBA(71, 158, 245, 255),  // colorCompoundBrandStroke
		CompoundBrandStrokeHover:   wenyi.RGBA(98, 171, 245, 255),  // colorCompoundBrandStrokeHover
		CompoundBrandStrokePressed: wenyi.RGBA(40, 134, 222, 255),  // colorCompoundBrandStrokePressed
		TransparentStroke:          wenyi.RGBA(0, 0, 0, 0),         // colorTransparentStroke
		StrokeFocus1:               wenyi.RGBA(0, 0, 0, 255),       // colorStrokeFocus1
		StrokeFocus2:               wenyi.RGBA(255, 255, 255, 255), // colorStrokeFocus2
		StrokeAlpha:                wenyi.RGBA(255, 255, 255, 26),  // colorNeutralStrokeAlpha
		StrokeAlpha2:               wenyi.RGBA(255, 255, 255, 51),  // colorNeutralStrokeAlpha2

		// Status
		PaletteRedBackground1:          wenyi.RGBA(63, 16, 17, 255),    // colorPaletteRedBackground1
		PaletteRedBackground3:          wenyi.RGBA(209, 52, 56, 255),   // colorPaletteRedBackground3
		PaletteRedForeground1:          wenyi.RGBA(227, 125, 128, 255), // colorPaletteRedForeground1
		PaletteRedForeground3:          wenyi.RGBA(227, 125, 128, 255), // colorPaletteRedForeground3
		PaletteRedBorder1:              wenyi.RGBA(209, 52, 56, 255),   // colorPaletteRedBorder1
		PaletteRedBorder2:              wenyi.RGBA(227, 125, 128, 255), // colorPaletteRedBorder2
		PaletteGreenBackground1:        wenyi.RGBA(5, 37, 5, 255),      // colorPaletteGreenBackground1
		PaletteGreenBackground3:        wenyi.RGBA(16, 124, 16, 255),   // colorPaletteGreenBackground3
		PaletteGreenForeground1:        wenyi.RGBA(84, 176, 84, 255),   // colorPaletteGreenForeground1
		PaletteGreenForeground3:        wenyi.RGBA(159, 216, 159, 255), // colorPaletteGreenForeground3
		PaletteGreenBorder1:            wenyi.RGBA(16, 124, 16, 255),   // colorPaletteGreenBorder1
		PaletteGreenBorder2:            wenyi.RGBA(159, 216, 159, 255), // colorPaletteGreenBorder2
		PaletteDarkOrangeBackground1:   wenyi.RGBA(65, 18, 0, 255),     // colorPaletteDarkOrangeBackground1
		PaletteDarkOrangeBackground3:   wenyi.RGBA(218, 59, 1, 255),    // colorPaletteDarkOrangeBackground3
		PaletteDarkOrangeForeground3:   wenyi.RGBA(233, 131, 94, 255),  // colorPaletteDarkOrangeForeground3
		PaletteDarkOrangeBorder1:       wenyi.RGBA(218, 59, 1, 255),    // colorPaletteDarkOrangeBorder1
		PaletteDarkOrangeBorder2:       wenyi.RGBA(233, 131, 94, 255),  // colorPaletteDarkOrangeBorder2
		PaletteYellowBackground1:       wenyi.RGBA(76, 68, 0, 255),     // colorPaletteYellowBackground1
		PaletteYellowBackground2:       wenyi.RGBA(129, 116, 0, 255),   // colorPaletteYellowBackground2
		PaletteYellowBackground3:       wenyi.RGBA(253, 227, 0, 255),   // colorPaletteYellowBackground3
		PaletteYellowForeground1:       wenyi.RGBA(254, 238, 102, 255), // colorPaletteYellowForeground1
		PaletteYellowForeground2:       wenyi.RGBA(254, 247, 178, 255), // colorPaletteYellowForeground2
		PaletteYellowBorder1:           wenyi.RGBA(253, 227, 0, 255),   // colorPaletteYellowBorder1
		PaletteYellowBorder2:           wenyi.RGBA(253, 234, 61, 255),  // colorPaletteYellowBorder2
		StatusSuccessBackground1:       wenyi.RGBA(5, 37, 5, 255),      // colorStatusSuccessBackground1
		StatusSuccessBackground2:       wenyi.RGBA(9, 69, 9, 255),      // colorStatusSuccessBackground2
		StatusSuccessBackground3:       wenyi.RGBA(16, 124, 16, 255),   // colorStatusSuccessBackground3
		StatusSuccessForeground1:       wenyi.RGBA(84, 176, 84, 255),   // colorStatusSuccessForeground1
		StatusSuccessForeground2:       wenyi.RGBA(159, 216, 159, 255), // colorStatusSuccessForeground2
		StatusSuccessForeground3:       wenyi.RGBA(159, 216, 159, 255), // colorStatusSuccessForeground3
		StatusSuccessBorder1:           wenyi.RGBA(16, 124, 16, 255),   // colorStatusSuccessBorder1
		StatusSuccessBorder2:           wenyi.RGBA(159, 216, 159, 255), // colorStatusSuccessBorder2
		StatusSuccessBorderActive:      wenyi.RGBA(84, 176, 84, 255),   // colorStatusSuccessBorderActive
		StatusWarningBackground1:       wenyi.RGBA(74, 30, 4, 255),     // colorStatusWarningBackground1
		StatusWarningBackground2:       wenyi.RGBA(138, 55, 7, 255),    // colorStatusWarningBackground2
		StatusWarningBackground3:       wenyi.RGBA(247, 99, 12, 255),   // colorStatusWarningBackground3
		StatusWarningForeground1:       wenyi.RGBA(250, 160, 107, 255), // colorStatusWarningForeground1
		StatusWarningForeground2:       wenyi.RGBA(253, 207, 180, 255), // colorStatusWarningForeground2
		StatusWarningForeground3:       wenyi.RGBA(249, 136, 69, 255),  // colorStatusWarningForeground3
		StatusWarningBorder1:           wenyi.RGBA(247, 99, 12, 255),   // colorStatusWarningBorder1
		StatusWarningBorder2:           wenyi.RGBA(249, 136, 69, 255),  // colorStatusWarningBorder2
		StatusWarningBorderActive:      wenyi.RGBA(250, 160, 107, 255), // colorStatusWarningBorderActive
		StatusDangerBackground1:        wenyi.RGBA(59, 5, 9, 255),      // colorStatusDangerBackground1
		StatusDangerBackground2:        wenyi.RGBA(110, 8, 17, 255),    // colorStatusDangerBackground2
		StatusDangerBackground3:        wenyi.RGBA(197, 15, 31, 255),   // colorStatusDangerBackground3
		StatusDangerBackground3Hover:   wenyi.RGBA(177, 14, 28, 255),   // colorStatusDangerBackground3Hover
		StatusDangerBackground3Pressed: wenyi.RGBA(150, 11, 24, 255),   // colorStatusDangerBackground3Pressed
		StatusDangerForeground1:        wenyi.RGBA(220, 98, 109, 255),  // colorStatusDangerForeground1
		StatusDangerForeground2:        wenyi.RGBA(238, 172, 178, 255), // colorStatusDangerForeground2
		StatusDangerForeground3:        wenyi.RGBA(238, 172, 178, 255), // colorStatusDangerForeground3
		StatusDangerBorder1:            wenyi.RGBA(197, 15, 31, 255),   // colorStatusDangerBorder1
		StatusDangerBorder2:            wenyi.RGBA(220, 98, 109, 255),  // colorStatusDangerBorder2
		StatusDangerBorderActive:       wenyi.RGBA(220, 98, 109, 255),  // colorStatusDangerBorderActive

		// Shadow color
		ShadowAmbient:        wenyi.RGBA(0, 0, 0, 61),  // colorNeutralShadowAmbient
		ShadowKey:            wenyi.RGBA(0, 0, 0, 71),  // colorNeutralShadowKey
		ShadowAmbientLighter: wenyi.RGBA(0, 0, 0, 31),  // colorNeutralShadowAmbientLighter
		ShadowKeyLighter:     wenyi.RGBA(0, 0, 0, 36),  // colorNeutralShadowKeyLighter
		ShadowAmbientDarker:  wenyi.RGBA(0, 0, 0, 102), // colorNeutralShadowAmbientDarker
		ShadowKeyDarker:      wenyi.RGBA(0, 0, 0, 122), // colorNeutralShadowKeyDarker
		BrandShadowAmbient:   wenyi.RGBA(0, 0, 0, 77),  // colorBrandShadowAmbient
		BrandShadowKey:       wenyi.RGBA(0, 0, 0, 64),  // colorBrandShadowKey
	}
}
