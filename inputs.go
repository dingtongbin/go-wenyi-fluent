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

// TextBox builds a WinUI 3 / Fluent 2 input using native wenyi.Input for
// editing, IME, focus and accessibility. Geometry, typography and states come
// from the Kit's explicit Design InputRecipe: shared control heights 24/32/40,
// radius 4, horizontal padding 8/12/18, outline border/hover/disabled/invalid
// token colors and a 2px bottom brand (or invalid) focus underline.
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

// TextArea builds a WinUI 3 / Fluent 2 multiline text area using native
// wenyi.TextArea. Geometry follows the shared TextArea ramp: minimum heights
// 40/52/64, maximum heights 200/260/320 and padding 4/8, 6/12, 8/14.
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

// addValidationIcon paints the Fluent error indicator inside the field's
// right edge. Absolute children are positioned from the field's content box,
// so right is passed as a negative offset that accounts for the field's right
// padding and border when a wider invalid padding is active.
func addValidationIcon(parent *wenyi.Element, p Palette, top, right float32) {
	const size = float32(16)
	canvas, err := wenyi.NewCanvas(parent, wenyi.NewStyle().
		Absolute().Right(right).Top(top).
		Width(size).Height(size).
		ZIndex(1))
	if err != nil || canvas == nil {
		return
	}
	_ = canvas.Update(func(d *wenyi.CanvasDraw) {
		overlayFillCircle(d, size/2, size/2, size/2, p.PaletteRedBackground3)
		overlayFillRect(d, size/2-1, 3.4, 2, 5.6, 1, p.ForegroundOnBrand)
		overlayFillCircle(d, size/2, 11.7, 0.95, p.ForegroundOnBrand)
	})
}

func (k *Kit) buildTextBox(parent *wenyi.Element, props TextBoxProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	size := normalizeSize(props.Size)
	recipe := k.design.InputRecipe(size)
	colors := recipe.States
	borderColor := colors.Rest.Border
	hoverColor := colors.Hover.Border
	focusColor := colors.Focus.Border
	padRight := recipe.PaddingRight
	if props.Invalid {
		borderColor = colors.Invalid.Border
		hoverColor = colors.Invalid.Border
		focusColor = colors.Invalid.Border
		padRight += 20
	}

	base := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Height(recipe.Height).
		PaddingTRBL(recipe.PaddingTop, padRight, recipe.PaddingBottom, recipe.PaddingLeft).
		MinWidth(recipe.MinWidth).
		Background(colors.Rest.Background).
		BorderWidth(recipe.BorderWidth).
		BorderColor(borderColor).
		Radius(recipe.Radius).
		FlexShrink(0)
	if props.Width > 0 {
		base = base.Width(props.Width)
	}
	if props.MinWidth > 0 {
		base = base.MinWidth(props.MinWidth)
	}
	if props.Grow {
		base = base.FlexGrow(1).FlexShrink(1)
	}

	initialColor := colors.Rest.Foreground
	if props.Disabled {
		initialColor = colors.Disabled.Foreground
	}
	ts := roleStyle(recipe.Role, initialColor, fonts)
	el := wenyi.NewInput(parent, props.Placeholder, props.Value, base, ts)
	_ = el.SetTextStyle(ts)

	_ = el.SetHoverStyle(base.BorderColor(hoverColor))
	_ = el.SetPressedStyle(base.BorderColor(colors.Pressed.Border))
	underline := k.design.Metrics.Input.FocusUnderline
	_ = el.SetStateStyle(wenyi.StateFocus,
		base.BorderWidthTRBL(recipe.BorderWidth, recipe.BorderWidth, underline, recipe.BorderWidth).
			BorderColor(focusColor))
	_ = el.SetDisabledStyle(base.Background(colors.Disabled.Background).BorderColor(colors.Disabled.Border))
	if props.Disabled {
		_ = el.SetEnabled(false)
	}
	if props.ReadOnly {
		_ = el.SetReadOnly(true)
	}
	_, _ = el.OnEnabledChange(func(enabled bool) {
		if enabled {
			_ = el.SetTextStyle(roleStyle(recipe.Role, colors.Rest.Foreground, fonts))
		} else {
			_ = el.SetTextStyle(roleStyle(recipe.Role, colors.Disabled.Foreground, fonts))
		}
	})
	if props.Invalid {
		top := (recipe.Height - 16) / 2
		if top < 0 {
			top = 0
		}
		addValidationIcon(el, p, top, -(padRight + recipe.BorderWidth - 8))
	}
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
	size := normalizeSize(props.Size)
	metrics := k.design.Metrics.TextArea
	spec := metrics.Sizes.For(size)
	states := inputStates(k.design.Palette)
	height := spec.Height
	maxHeight := metrics.MaxHeightMedium
	switch size {
	case SizeSmall:
		maxHeight = metrics.MaxHeightSmall
	case SizeLarge:
		maxHeight = metrics.MaxHeightLarge
	}
	if props.MinHeight > 0 {
		height = props.MinHeight
	}
	if props.MaxHeight > 0 {
		maxHeight = props.MaxHeight
	}
	borderColor := states.Rest.Border
	hoverColor := states.Hover.Border
	focusColor := states.Focus.Border
	if props.Invalid {
		borderColor = states.Invalid.Border
		hoverColor = states.Invalid.Border
		focusColor = states.Invalid.Border
	}
	padRight := spec.PaddingH
	if props.Invalid {
		padRight += 20
	}
	base := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		MinHeight(height).
		MaxHeight(maxHeight).
		PaddingTRBL(spec.PaddingV, padRight, spec.PaddingV, spec.PaddingH).
		MinWidth(metrics.MinWidth).
		Background(states.Rest.Background).
		BorderWidth(metrics.BorderWidth).
		BorderColor(borderColor).
		Radius(spec.Radius).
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
		base = base.FlexGrow(1).FlexShrink(1)
	}
	initialColor := states.Rest.Foreground
	if props.Disabled {
		initialColor = states.Disabled.Foreground
	}
	ts := roleStyle(spec.Role, initialColor, fonts)
	el := wenyi.NewTextArea(parent, props.Placeholder, props.Value, base, ts)
	_ = el.SetTextStyle(ts)

	_ = el.SetHoverStyle(base.BorderColor(hoverColor))
	_ = el.SetPressedStyle(base.BorderColor(states.Pressed.Border))
	_ = el.SetStateStyle(wenyi.StateFocus,
		base.BorderWidthTRBL(metrics.BorderWidth, metrics.BorderWidth, metrics.FocusUnderline, metrics.BorderWidth).
			BorderColor(focusColor))
	_ = el.SetDisabledStyle(base.Background(states.Disabled.Background).BorderColor(states.Disabled.Border))
	if props.Disabled {
		_ = el.SetEnabled(false)
	}
	if props.ReadOnly {
		_ = el.SetReadOnly(true)
	}
	_, _ = el.OnEnabledChange(func(enabled bool) {
		if enabled {
			_ = el.SetTextStyle(roleStyle(spec.Role, states.Rest.Foreground, fonts))
		} else {
			_ = el.SetTextStyle(roleStyle(spec.Role, states.Disabled.Foreground, fonts))
		}
	})
	if props.Invalid {
		addValidationIcon(el, k.design.Palette, 10, -(padRight + metrics.BorderWidth - 8))
	}
	if props.OnChange != nil {
		cb := props.OnChange
		_, _ = el.OnTextInput(func(delta string) {
			cb(el.Text())
		})
	}
	return el
}
