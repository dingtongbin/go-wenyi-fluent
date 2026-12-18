// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi"

// TextBoxProps configures k.TextBox and the registered "<namespace>.textbox"
// factory. The direct method's value argument wins when non-empty.
type TextBoxProps struct {
	Value       string
	Placeholder string
	Size        Size
	Width       float32
	MinWidth    float32
	Grow        bool
	Disabled    bool
	ReadOnly    bool
	Invalid     bool
	OnChange    func(string)
}

// TextBoxOption configures k.TextBox.
type TextBoxOption interface{ applyTextBox(*TextBoxProps) }

// TextAreaProps configures k.TextArea and the registered "<namespace>.textarea"
// factory.
type TextAreaProps struct {
	Value       string
	Placeholder string
	Size        Size
	Width       float32
	MinWidth    float32
	MinHeight   float32
	Height      float32
	MaxHeight   float32
	Grow        bool
	Disabled    bool
	ReadOnly    bool
	Invalid     bool
	OnChange    func(string)
}

// TextAreaOption configures k.TextArea.
type TextAreaOption interface{ applyTextArea(*TextAreaProps) }

// TextBox builds a Fluent 2 input using native wenyi.Input for editing, IME,
// focus and accessibility. Geometry follows useInputStyles.styles.ts:
// heights 24/32/40, radii 4px, padding 8/12/18px, outline border tokens and a
// 2px brand focus underline expressed through the bottom border width.
func (k *Kit) TextBox(parent *wenyi.Element, value string, opts ...TextBoxOption) *wenyi.Element {
	props := TextBoxProps{Value: value}
	for _, opt := range opts {
		if opt != nil {
			opt.applyTextBox(&props)
		}
	}
	if value != "" {
		props.Value = value
	}
	return k.buildTextBox(parent, props, k.fontsFor(parent))
}

// TextArea builds a Fluent 2 multiline text area using native wenyi.TextArea.
// Geometry follows useTextareaStyles.styles.ts: minimum heights 40/52/64 and
// maximum heights 200/260/320 for small/medium/large.
func (k *Kit) TextArea(parent *wenyi.Element, value string, opts ...TextAreaOption) *wenyi.Element {
	props := TextAreaProps{Value: value}
	for _, opt := range opts {
		if opt != nil {
			opt.applyTextArea(&props)
		}
	}
	if value != "" {
		props.Value = value
	}
	return k.buildTextArea(parent, props, k.fontsFor(parent))
}

type fieldTypography struct {
	height, padV, padH float32
	role               TextRole
}

func inputTypography(size Size) fieldTypography {
	switch size {
	case SizeSmall:
		return fieldTypography{height: inputHeightSmall, padV: 0, padH: SpacingS, role: Caption1}
	case SizeLarge:
		return fieldTypography{height: inputHeightLarge, padV: 0, padH: 18, role: Body2}
	default:
		return fieldTypography{height: inputHeightMedium, padV: 0, padH: SpacingM, role: Body1}
	}
}

func (k *Kit) buildTextBox(parent *wenyi.Element, props TextBoxProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.palette
	size := normalizeSize(props.Size)
	ty := inputTypography(size)
	border := p.Stroke1
	borderHover := p.Stroke1Hover
	if props.Invalid {
		border = p.PaletteRedBorder2
		borderHover = p.PaletteRedBorder2
	}
	bg := p.Background1
	fg := p.Foreground1
	bgDisabled, fgDisabled := clearFill, p.ForegroundDisabled

	base := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Height(ty.height).
		PaddingTRBL(ty.padV, ty.padH, ty.padV, ty.padH).
		MinWidth(160).
		Background(bg).
		BorderWidth(1).
		BorderColor(border).
		Radius(RadiusMedium).
		FlexShrink(0)
	if props.Width > 0 {
		base = base.Width(props.Width)
	}
	if props.MinWidth > 0 {
		base = base.MinWidth(props.MinWidth)
	}
	if props.Grow {
		base = base.FlexGrow(1)
		base = base.FlexShrink(1)
	}

	initialColor := fg
	if props.Disabled {
		initialColor = fgDisabled
	}
	ts := roleStyle(ty.role, initialColor, fonts)
	el := wenyi.NewInput(parent, props.Placeholder, props.Value, base, ts)
	_ = el.SetTextStyle(ts)

	_ = el.SetHoverStyle(base.BorderColor(borderHover))
	_ = el.SetStateStyle(wenyi.StateFocus, base.BorderWidthTRBL(1, 1, 2, 1).BorderColor(p.CompoundBrandStroke))
	disabledStyle := base.Background(bgDisabled).BorderColor(p.StrokeDisabled)
	_ = el.SetDisabledStyle(disabledStyle)
	if props.Disabled {
		_ = el.SetEnabled(false)
	}
	if props.ReadOnly {
		_ = el.SetReadOnly(true)
	}
	_, _ = el.OnEnabledChange(func(enabled bool) {
		if enabled {
			_ = el.SetTextStyle(roleStyle(ty.role, fg, fonts))
		} else {
			_ = el.SetTextStyle(roleStyle(ty.role, fgDisabled, fonts))
		}
	})
	if props.OnChange != nil {
		cb := props.OnChange
		_, _ = el.OnTextInput(func(delta string) {
			// The native event carries the committed insertion delta; Fluent's
			// OnTextChange reports the resulting full field value.
			cb(el.Text())
		})
	}
	return el
}

func (k *Kit) buildTextArea(parent *wenyi.Element, props TextAreaProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.palette
	size := normalizeSize(props.Size)
	var height, padV, padH, maxHeight float32
	var role TextRole
	switch size {
	case SizeSmall:
		height, padV, padH, maxHeight, role = textareaMinHeightSmall, 4, 8, 200, Caption1
	case SizeLarge:
		height, padV, padH, maxHeight, role = textareaMinHeightLarge, 8, 14, 320, Body2
	default:
		height, padV, padH, maxHeight, role = textareaMinHeightMedium, 6, 10, 260, Body1
	}
	if props.MinHeight > 0 {
		height = props.MinHeight
	}
	if props.MaxHeight > 0 {
		maxHeight = props.MaxHeight
	}
	border := p.Stroke1
	borderHover := p.Stroke1Hover
	if props.Invalid {
		border = p.PaletteRedBorder2
		borderHover = p.PaletteRedBorder2
	}
	base := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		MinHeight(height).
		MaxHeight(maxHeight).
		PaddingTRBL(padV, padH, padV, padH).
		MinWidth(160).
		Background(p.Background1).
		BorderWidth(1).
		BorderColor(border).
		Radius(RadiusMedium).
		FlexShrink(0)
	if props.Height > 0 {
		base = base.Height(props.Height)
	}
	if props.Width > 0 {
		base = base.Width(props.Width)
	}
	if props.MinWidth > 0 {
		base = base.MinWidth(props.MinWidth)
	}
	if props.Grow {
		base = base.FlexGrow(1)
		base = base.FlexShrink(1)
	}
	initialColor := p.Foreground1
	if props.Disabled {
		initialColor = p.ForegroundDisabled
	}
	ts := roleStyle(role, initialColor, fonts)
	el := wenyi.NewTextArea(parent, props.Placeholder, props.Value, base, ts)
	_ = el.SetTextStyle(ts)

	_ = el.SetHoverStyle(base.BorderColor(borderHover))
	_ = el.SetStateStyle(wenyi.StateFocus, base.BorderWidthTRBL(1, 1, 2, 1).BorderColor(p.CompoundBrandStroke))
	_ = el.SetDisabledStyle(base.Background(clearFill).BorderColor(p.StrokeDisabled))
	if props.Disabled {
		_ = el.SetEnabled(false)
	}
	if props.ReadOnly {
		_ = el.SetReadOnly(true)
	}
	_, _ = el.OnEnabledChange(func(enabled bool) {
		if enabled {
			_ = el.SetTextStyle(roleStyle(role, p.Foreground1, fonts))
		} else {
			_ = el.SetTextStyle(roleStyle(role, p.ForegroundDisabled, fonts))
		}
	})
	if props.OnChange != nil {
		cb := props.OnChange
		_, _ = el.OnTextInput(func(delta string) {
			cb(el.Text())
		})
	}
	return el
}
