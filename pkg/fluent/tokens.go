// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// Official Fluent 2 global radius tokens, in logical pixels.
// Source: microsoft/fluentui packages/tokens/src/global/borderRadius.ts
// (@fluentui/tokens 1.0.0-alpha.25).
const (
	RadiusNone     float32 = 0
	RadiusSmall    float32 = 2
	RadiusMedium   float32 = 4
	RadiusLarge    float32 = 6
	RadiusXLarge   float32 = 8
	Radius2XLarge  float32 = 12
	Radius3XLarge  float32 = 16
	Radius4XLarge  float32 = 24
	Radius5XLarge  float32 = 32
	Radius6XLarge  float32 = 40
	RadiusCircular float32 = 10000
)

// Official Fluent 2 spacing tokens, in logical pixels. Horizontal and vertical
// spacing share the same resolved scale in webLightTheme and webDarkTheme.
// Source: microsoft/fluentui packages/tokens/src/global/spacings.ts.
const (
	SpacingNone   float32 = 0
	SpacingXXS    float32 = 2
	SpacingXS     float32 = 4
	SpacingSNudge float32 = 6
	SpacingS      float32 = 8
	SpacingMNudge float32 = 10
	SpacingM      float32 = 12
	SpacingL      float32 = 16
	SpacingXL     float32 = 20
	SpacingXXL    float32 = 24
	SpacingXXXL   float32 = 32
)

// Official Fluent 2 stroke width tokens, in logical pixels.
// Source: microsoft/fluentui packages/tokens/src/global/strokeWidths.ts.
const (
	StrokeThin     float32 = 1
	StrokeThick    float32 = 2
	StrokeThicker  float32 = 3
	StrokeThickest float32 = 4
)

// Official Fluent 2 font size tokens, in logical pixels.
// Source: microsoft/fluentui packages/tokens/src/global/fonts.ts.
const (
	FontSizeBase100  float32 = 10
	FontSizeBase200  float32 = 12
	FontSizeBase300  float32 = 14
	FontSizeBase400  float32 = 16
	FontSizeBase500  float32 = 20
	FontSizeBase600  float32 = 24
	FontSizeHero700  float32 = 28
	FontSizeHero800  float32 = 32
	FontSizeHero900  float32 = 40
	FontSizeHero1000 float32 = 68
)

// Official Fluent 2 line height tokens, in logical pixels.
// Source: microsoft/fluentui packages/tokens/src/global/fonts.ts.
const (
	LineHeightBase100  float32 = 14
	LineHeightBase200  float32 = 16
	LineHeightBase300  float32 = 20
	LineHeightBase400  float32 = 22
	LineHeightBase500  float32 = 28
	LineHeightBase600  float32 = 32
	LineHeightHero700  float32 = 36
	LineHeightHero800  float32 = 40
	LineHeightHero900  float32 = 52
	LineHeightHero1000 float32 = 92
)

// Font weight tokens from @fluentui/tokens. wy_text_style has no numeric weight
// field, so the Kit maps weights to loaded Segoe UI variants instead: Regular to
// segoeui.ttf, Semibold to seguisb.ttf and Bold to segoeuib.ttf. Medium (500)
// has no dedicated Segoe UI file on Windows and is rendered with the Regular
// face with the same size and line height.
const (
	FontWeightRegular  = 400
	FontWeightMedium   = 500
	FontWeightSemibold = 600
	FontWeightBold     = 700
)

// ShadowLayer is one layer of an official Fluent 2 elevation shadow.
type ShadowLayer struct {
	Color   wenyi.Color
	OffsetX float32
	OffsetY float32
	Blur    float32
}

// ShadowSpec is a resolved two-layer Fluent 2 elevation shadow. wenyi paints
// both the ambient (soft, centered) and key (offset) outer shadow layers on
// one node through Style.Shadow and Style.ShadowAmbient.
type ShadowSpec struct {
	Ambient ShadowLayer
	Key     ShadowLayer
}

// Shadow levels from @fluentui/tokens utils/shadows.ts.
const (
	ShadowLevel2  = 2
	ShadowLevel4  = 4
	ShadowLevel8  = 8
	ShadowLevel16 = 16
	ShadowLevel28 = 28
	ShadowLevel64 = 64
)

// Shadow returns the official resolved neutral elevation shadow for the level.
// Light and dark themes differ only in the ambient and key shadow colors.
// Source: packages/tokens/src/utils/shadows.ts and fluent_theme_ref.json.
func (p Palette) Shadow(level int) ShadowSpec {
	ambient, key := p.ShadowAmbient, p.ShadowKey
	if p.Dark {
		ambient, key = p.ShadowAmbient, p.ShadowKey
	}
	var ambientBlur, keyOffsetY, keyBlur float32
	switch level {
	case ShadowLevel2:
		ambientBlur, keyOffsetY, keyBlur = 2, 1, 2
	case ShadowLevel4:
		ambientBlur, keyOffsetY, keyBlur = 2, 2, 4
	case ShadowLevel8:
		ambientBlur, keyOffsetY, keyBlur = 2, 4, 8
	case ShadowLevel16:
		ambientBlur, keyOffsetY, keyBlur = 2, 8, 16
	case ShadowLevel28:
		ambientBlur, keyOffsetY, keyBlur = 8, 14, 28
	case ShadowLevel64:
		ambientBlur, keyOffsetY, keyBlur = 8, 32, 64
	default:
		ambientBlur, keyOffsetY, keyBlur = 2, 2, 4
	}
	return ShadowSpec{
		Ambient: ShadowLayer{Color: ambient, OffsetX: 0, OffsetY: 0, Blur: ambientBlur},
		Key:     ShadowLayer{Color: key, OffsetX: 0, OffsetY: keyOffsetY, Blur: keyBlur},
	}
}

// applyShadow applies both ambient and key layers of the given elevation to a
// style, falling back to whichever layer is defined when only one has alpha.
// Passing level 0 leaves the style untouched.
func (p Palette) applyShadow(style wenyi.Style, level int) wenyi.Style {
	if level <= 0 {
		return style
	}
	spec := p.Shadow(level)
	if spec.Ambient.Color.A > 0 {
		style = style.ShadowAmbient(spec.Ambient.Color, spec.Ambient.OffsetX, spec.Ambient.OffsetY, spec.Ambient.Blur)
	}
	if spec.Key.Color.A > 0 || spec.Ambient.Color.A == 0 {
		style = style.Shadow(spec.Key.Color, spec.Key.OffsetX, spec.Key.OffsetY, spec.Key.Blur)
	}
	return style
}

// ---- Component metrics derived from official Fluent UI React v9 style files ----
//
// Each value cites the upstream component style source listed in
// docs/fluent-design.md. They are collected here so every component reads the
// same measured geometry instead of repeating literals.

const (
	// Button geometry, useButtonStyles.styles.ts (root base, small, large).
	buttonMinWidthSmall  float32 = 64
	buttonMinWidthMedium float32 = 96
	buttonMinWidthLarge  float32 = 96
	buttonHeightSmall    float32 = 24 // 16px line + 2*3px padding + 2*1px border
	buttonHeightMedium   float32 = 32 // 20px line + 2*5px padding + 2*1px border
	buttonHeightLarge    float32 = 40 // 22px line + 2*8px padding + 2*1px border

	// Input / Textarea geometry, useInputStyles.styles.ts fieldHeights and
	// useTextareaStyles.styles.ts min/max heights.
	inputHeightSmall  float32 = 24
	inputHeightMedium float32 = 32
	inputHeightLarge  float32 = 40

	textareaMinHeightSmall  float32 = 40
	textareaMinHeightMedium float32 = 52
	textareaMinHeightLarge  float32 = 64

	// Choice controls, useCheckboxStyles.styles.ts / useRadioStyles.styles.ts /
	// useSwitchStyles.styles.ts.
	checkboxIndicatorMedium float32 = 16
	checkboxIndicatorLarge  float32 = 20
	switchTrackWidthMedium  float32 = 40
	switchTrackHeightMedium float32 = 20
	switchThumbMedium       float32 = 18 // track height minus 2px inset
	switchTrackWidthSmall   float32 = 32
	switchTrackHeightSmall  float32 = 16
	switchThumbSmall        float32 = 14

	// Slider, useSliderStyles.styles.ts (medium size).
	sliderThumbMedium float32 = 20
	sliderRailMedium  float32 = 4
	sliderMinHeight   float32 = 32

	// ProgressBar, useProgressBarStyles.styles.ts.
	progressThicknessMedium float32 = 2
	progressThicknessLarge  float32 = 4

	// ListView density ramp centered on the 32px compact WinUI 3 ListViewItem
	// height; the WinUI 3 default ListViewItemMinHeight is 40px
	// (controls/dev/CommonStyles/ListViewItem_themeresources.xaml at commit
	// 1e1fac1ad0e21fcfe76effc7b2cfe8fc3d3738d9). See docs/fluent-design.md.
	listViewItemHeightSmall  float32 = 28
	listViewItemHeightMedium float32 = 32
	listViewItemHeightLarge  float32 = 36
	listViewDefaultHeight    float32 = 240

	// Spinner, useSpinnerStyles.styles.ts (size ladder in logical pixels).
	spinnerExtraTiny  float32 = 16
	spinnerTiny       float32 = 20
	spinnerExtraSmall float32 = 24
	spinnerSmall      float32 = 28
	spinnerMedium     float32 = 32
	spinnerLarge      float32 = 36
	spinnerExtraLarge float32 = 40
	spinnerHuge       float32 = 44

	// Badge, useBadgeStyles.styles.ts.
	badgeHeightSmall      float32 = 16
	badgeHeightMedium     float32 = 20
	badgeHeightLarge      float32 = 24
	badgeHeightExtraLarge float32 = 32

	// Card, useCardStyles.styles.ts (size -> padding and corner radius).
	cardPaddingSmall  float32 = 8
	cardPaddingMedium float32 = 12
	cardPaddingLarge  float32 = 16

	// DialogSurface geometry (WinUI 3 ContentDialog: 24px padding, 548px max
	// width, 1px border, OverlayCornerRadius 8; see ContentDialog_themeresources.xaml).
	dialogPadding     float32 = 24
	dialogMaxWidth    float32 = 548
	dialogBorderWidth float32 = 1

	// Tooltip geometry (WinUI 3 ToolTip_themeresources.xaml: 9/6/9/8 padding,
	// 320px max width, 1px flyout border, 4px radius).
	tooltipPaddingTop    float32 = 6
	tooltipPaddingRight  float32 = 9
	tooltipPaddingBottom float32 = 8
	tooltipPaddingLeft   float32 = 9
	tooltipMaxWidth      float32 = 320
)
