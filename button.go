// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi"

// ButtonProps configures k.Button and the registered "<namespace>.button"
// factory. Label may also be supplied by the direct method argument; the
// direct argument wins when both are set.
type ButtonProps struct {
	Label      string
	Appearance ButtonAppearance
	Size       Size
	Icon       string
	Width      float32
	MinWidth   float32
	MaxWidth   float32
	Height     float32
	Grow       bool
	Disabled   bool
	OnClick    func(*wenyi.Element)
}

// ButtonOption configures k.Button.
type ButtonOption interface{ applyButton(*ButtonProps) }

// Button builds a Fluent 2 button using native wenyi.Button for input, focus,
// keyboard activation and accessibility. Appearance, size, state styles and
// label weight follow useButtonStyles.styles.ts from Fluent UI React v9.
func (k *Kit) Button(parent *wenyi.Element, label string, opts ...ButtonOption) *wenyi.Element {
	props := ButtonProps{Label: label, Appearance: ButtonSecondary, Size: SizeMedium}
	for _, opt := range opts {
		if opt != nil {
			opt.applyButton(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	return k.buildButton(parent, props, k.fontsFor(parent))
}

// IconButton builds an icon-only square Fluent button. The glyph is rendered
// as the button label (using the Fluent icon-plus-label spacing rules).
func (k *Kit) IconButton(parent *wenyi.Element, glyph string, opts ...ButtonOption) *wenyi.Element {
	props := ButtonProps{Label: glyph, Appearance: ButtonSubtle, Size: SizeMedium}
	for _, opt := range opts {
		if opt != nil {
			opt.applyButton(&props)
		}
	}
	props.Icon = ""
	if props.Label == "" {
		props.Label = glyph
	}
	size := normalizeSize(props.Size)
	square := buttonHeightMedium
	switch size {
	case SizeSmall:
		square = buttonHeightSmall
	case SizeLarge:
		square = buttonHeightLarge
	}
	if props.Width <= 0 {
		props.Width = square
	}
	if props.Height <= 0 {
		props.Height = square
	}
	props.MinWidth = 0
	return k.buildIconButton(parent, props, size, k.fontsFor(parent))
}

// clearFill is a fully transparent fill with alpha 1/255. The public core's
// Button intrinsic style replaces a background whose alpha is exactly zero
// with a browser gray (#EFEFEF); using 1/255 keeps transparent Fluent
// appearances visually transparent while preserving explicit styling.
var clearFill = wenyi.RGBA(0, 0, 0, 1)

// clearStroke is a fully transparent border color.
var clearStroke = wenyi.RGBA(0, 0, 0, 0)

type buttonPalette struct {
	bg, bgHover, bgPressed, bgDisabled                 wenyi.Color
	border, borderHover, borderPressed, borderDisabled wenyi.Color
	fg, fgHover, fgPressed, fgDisabled                 wenyi.Color
}

func buttonColors(p Palette, appearance ButtonAppearance) buttonPalette {
	c := buttonPalette{
		bg:             p.Background1,
		bgHover:        p.Background1Hover,
		bgPressed:      p.Background1Pressed,
		bgDisabled:     p.BackgroundDisabled,
		border:         p.Stroke1,
		borderHover:    p.Stroke1Hover,
		borderPressed:  p.Stroke1Pressed,
		borderDisabled: p.StrokeDisabled,
		fg:             p.Foreground1,
		fgHover:        p.Foreground1Hover,
		fgPressed:      p.Foreground1Pressed,
		fgDisabled:     p.ForegroundDisabled,
	}
	switch appearance {
	case ButtonPrimary:
		c.bg, c.bgHover, c.bgPressed = p.BrandBackground, p.BrandBackgroundHover, p.BrandBackgroundPressed
		c.border, c.borderHover, c.borderPressed, c.borderDisabled = clearStroke, clearStroke, clearStroke, clearStroke
		c.fg, c.fgHover, c.fgPressed = p.ForegroundOnBrand, p.ForegroundOnBrand, p.ForegroundOnBrand
		c.fgDisabled = p.ForegroundDisabled
	case ButtonSubtle:
		c.bg, c.bgHover, c.bgPressed, c.bgDisabled = clearFill, p.SubtleBackgroundHover, p.SubtleBackgroundPressed, clearFill
		c.border, c.borderHover, c.borderPressed, c.borderDisabled = clearStroke, clearStroke, clearStroke, clearStroke
		c.fg, c.fgHover, c.fgPressed, c.fgDisabled = p.Foreground2, p.Foreground2Hover, p.Foreground2Pressed, p.ForegroundDisabled
	case ButtonOutline:
		c.bg, c.bgHover, c.bgPressed, c.bgDisabled = clearFill, clearFill, clearFill, clearFill
		c.border, c.borderHover, c.borderPressed, c.borderDisabled = p.Stroke1, p.Stroke1Hover, p.Stroke1Pressed, p.StrokeDisabled
		c.fg, c.fgHover, c.fgPressed, c.fgDisabled = p.Foreground1, p.Foreground1Hover, p.Foreground1Pressed, p.ForegroundDisabled
	case ButtonTransparent:
		c.bg, c.bgHover, c.bgPressed, c.bgDisabled = clearFill, clearFill, clearFill, clearFill
		c.border, c.borderHover, c.borderPressed, c.borderDisabled = clearStroke, clearStroke, clearStroke, clearStroke
		c.fg, c.fgHover, c.fgPressed, c.fgDisabled = p.Foreground2, p.Foreground2BrandHover, p.Foreground2BrandPressed, p.ForegroundDisabled
	}
	return c
}

func (k *Kit) buttonTypography(size Size) (height, minWidth, padV, padH float32, role TextRole) {
	switch size {
	case SizeSmall:
		return buttonHeightSmall, buttonMinWidthSmall, 3, SpacingS, Caption1
	case SizeLarge:
		return buttonHeightLarge, buttonMinWidthLarge, 8, SpacingL, Subtitle2
	default:
		return buttonHeightMedium, buttonMinWidthMedium, 5, SpacingM, Body1Strong
	}
}

func (k *Kit) buildButton(parent *wenyi.Element, props ButtonProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.palette
	size := normalizeSize(props.Size)
	appearance := props.Appearance
	if appearance == "" {
		appearance = ButtonSecondary
	}
	colors := buttonColors(p, appearance)
	height, minWidth, padV, padH, role := k.buttonTypography(size)
	if props.MinWidth > 0 {
		minWidth = props.MinWidth
	}
	if props.Height > 0 {
		height = props.Height
	}

	base := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyCenter).
		Height(height).
		MinWidth(minWidth).
		PaddingTRBL(padV, padH, padV, padH).
		Background(colors.bg).
		BorderWidth(1).
		BorderColor(colors.border).
		Radius(RadiusMedium).
		FlexShrink(0).
		Cursor(wenyi.CursorHand)
	if props.Width > 0 {
		base = base.Width(props.Width)
	}
	if props.MaxWidth > 0 {
		base = base.MaxWidth(props.MaxWidth)
	}
	if props.Grow {
		base = base.FlexGrow(1)
	}

	label := props.Label
	if props.Icon != "" {
		if label != "" {
			label = props.Icon + "  " + label
		} else {
			label = props.Icon
		}
	}
	initialColor := colors.fg
	if props.Disabled {
		initialColor = colors.fgDisabled
	}
	ts := roleStyle(role, initialColor, fonts)
	el := wenyi.NewButton(parent, label, base, ts)
	// The core creates a Button label with a fixed default ink; pushing the
	// host text style after creation propagates the Fluent label color,
	// loaded font and line height to the internal label node.
	_ = el.SetTextStyle(ts)

	_ = el.SetHoverStyle(base.Background(colors.bgHover).BorderColor(colors.borderHover))
	_ = el.SetPressedStyle(base.Background(colors.bgPressed).BorderColor(colors.borderPressed))
	focus := base.BorderWidth(2).BorderColor(p.StrokeFocus2)
	if appearance == ButtonPrimary {
		// Official primary focus renders a dark outer focus stroke with an
		// inner on-brand stroke; the core keeps one border, so focus uses the
		// high-contrast focus token.
		focus = base.BorderWidth(2).BorderColor(p.StrokeFocus2)
	}
	_ = el.SetStateStyle(wenyi.StateFocus, focus)
	_ = el.SetDisabledStyle(base.Background(colors.bgDisabled).BorderColor(colors.borderDisabled))
	if props.Disabled {
		_ = el.SetEnabled(false)
	}

	if colors.fg != colors.fgHover || colors.fg != colors.fgPressed || colors.fg != colors.fgDisabled {
		hover, pressed, enabled := false, false, !props.Disabled
		update := func() {
			color := colors.fg
			switch {
			case !enabled:
				color = colors.fgDisabled
			case pressed:
				color = colors.fgPressed
			case hover:
				color = colors.fgHover
			}
			_ = el.SetTextStyle(roleStyle(role, color, fonts))
		}
		_, _ = el.OnHoverChange(func(v bool) { hover = v; update() })
		_, _ = el.OnPressedChange(func(v bool) { pressed = v; update() })
		_, _ = el.OnEnabledChange(func(v bool) { enabled = v; update() })
	}
	if props.OnClick != nil {
		cb := props.OnClick
		_, _ = el.OnActivate(func(wenyi.Event) { cb(el) })
	}
	return el
}

func (k *Kit) buildIconButton(parent *wenyi.Element, props ButtonProps, size Size, fonts *runtimeFonts) *wenyi.Element {
	p := k.palette
	appearance := props.Appearance
	if appearance == "" {
		appearance = ButtonSubtle
	}
	colors := buttonColors(p, appearance)
	_, _, _, _, role := k.buttonTypography(size)
	// Fluent icon-only medium buttons use 20px icons; Segoe UI glyphs are
	// rendered at the button's typography size to stay inside the square.
	base := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyCenter).
		Height(props.Height).
		Width(props.Width).
		Padding(0).
		Background(colors.bg).
		BorderWidth(1).
		BorderColor(colors.border).
		Radius(RadiusMedium).
		FlexShrink(0).
		Cursor(wenyi.CursorHand)
	if props.Grow {
		base = base.FlexGrow(1)
	}
	initialColor := colors.fg
	if props.Disabled {
		initialColor = colors.fgDisabled
	}
	ts := roleStyle(role, initialColor, fonts)
	el := wenyi.NewButton(parent, props.Label, base, ts)
	_ = el.SetTextStyle(ts)
	_ = el.SetHoverStyle(base.Background(colors.bgHover).BorderColor(colors.borderHover))
	_ = el.SetPressedStyle(base.Background(colors.bgPressed).BorderColor(colors.borderPressed))
	_ = el.SetStateStyle(wenyi.StateFocus, base.BorderWidth(2).BorderColor(p.StrokeFocus2))
	_ = el.SetDisabledStyle(base.Background(colors.bgDisabled).BorderColor(colors.borderDisabled))
	if props.Disabled {
		_ = el.SetEnabled(false)
	}
	if props.OnClick != nil {
		cb := props.OnClick
		_, _ = el.OnActivate(func(wenyi.Event) { cb(el) })
	}
	return el
}
