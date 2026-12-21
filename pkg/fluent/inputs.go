// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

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
	Secure      bool
	Invalid     bool
	// LeadingIcon/TrailingIcon render decorative icons inside the field's
	// reserved leading/trailing slots.
	LeadingIcon  string
	TrailingIcon string
	// ClearButton shows a subtle clear action while the field has text.
	ClearButton bool
	ClearLabel  string
	// TrailingActionIcon/TrailingActionLabel add an accessible trailing action
	// button (label is the accessible name; defaults to the icon name).
	TrailingActionIcon  string
	TrailingActionLabel string
	OnTrailingAction    func(*wenyi.Element)
	// RTL swaps leading/trailing slot sides for right-to-left layouts.
	RTL      bool
	OnChange func(string)
	// DebugName overrides the component root debug name.
	DebugName string
	// debugComponent distinguishes SearchBox from TextBox in debug names.
	debugComponent string
}

// TextBoxOption configures k.TextBox.
type TextBoxOption interface{ applyTextBox(*TextBoxProps) }

// TextAreaProps configures k.TextArea and the registered "<namespace>.textarea"
// factory.
type TextAreaProps struct {
	Value               string
	Placeholder         string
	Size                Size
	Width               float32
	MinWidth            float32
	MinHeight           float32
	Height              float32
	MaxHeight           float32
	Grow                bool
	Disabled            bool
	ReadOnly            bool
	Invalid             bool
	LeadingIcon         string
	TrailingIcon        string
	ClearButton         bool
	ClearLabel          string
	TrailingActionIcon  string
	TrailingActionLabel string
	OnTrailingAction    func(*wenyi.Element)
	RTL                 bool
	OnChange            func(string)
	// DebugName overrides the component root debug name.
	DebugName string
}

// TextAreaOption configures k.TextArea.
type TextAreaOption interface{ applyTextArea(*TextAreaProps) }

// TextBox builds a WinUI 3 / Fluent 2 input using native wenyi.Input for
// editing, IME, focus and accessibility. Geometry, typography and states come
// from the Kit's explicit Design InputRecipe: shared control heights 24/32/40,
// radius 4, horizontal padding 8/12/18, outline border/hover/disabled/invalid
// token colors, a focus accent host outline and a 2px bottom brand (or
// invalid) focus underline that joins the outline.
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
// 40/52/64, maximum heights 200/260/320 and padding 4/8, 6/12, 8/14. Focus
// styling matches TextBox: the host outline switches to the focus accent and
// the 2px bottom overlay joins the side borders.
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
// leading/trailing edge. Absolute children are positioned from the field's
// content box; left/right offsets are computed by buildInputSlots so the
// indicator never overlaps trailing action slots in LTR or RTL layouts.
func addValidationIcon(parent *wenyi.Element, p Palette, top, left, right float32, onLeft bool, debugName string) {
	const size = float32(16)
	style := wenyi.NewStyle().
		Absolute().Top(top).
		Width(size).Height(size).
		ZIndex(1)
	if onLeft {
		style = style.Left(left)
	} else {
		style = style.Right(right)
	}
	canvas := newNamedCanvas(parent, style, debugName)
	if canvas == nil {
		return
	}
	_ = canvas.Update(func(d *wenyi.CanvasDraw) {
		overlayFillCircle(d, size/2, size/2, size/2, p.PaletteRedBackground3)
		overlayFillRect(d, size/2-1, 3.4, 2, 5.6, 1, p.ForegroundOnBrand)
		overlayFillCircle(d, size/2, 11.7, 0.95, p.ForegroundOnBrand)
	})
}

// inputFocusUnderline paints the Fluent bottom stroke as a paint-only overlay
// while the host state styles paint the top/left/right outline (rest/hover/
// pressed/disabled/invalid tokens and the brand/invalid focus accent). The
// host reserves its bottom border inside the bottom padding (bottom border
// width 0), because the core clips input and text-area children to the padding
// box; the overlay draws the 1px resting/hover/pressed/disabled/invalid bottom
// stroke and expands to the 2px brand or invalid focus accent while focused,
// matching the focus-styled host outline so the underline joins the side
// borders. Absolute offsets resolve against the host content box; extending
// left, right and bottom into that inset places the stroke on the field's
// bottom edge, inset by the corner radius, and keeps it outside the editor
// content box so input hit testing never targets it.
type inputFocusUnderline struct {
	el         *wenyi.Element
	bar        *wenyi.Element
	restColor  wenyi.Color
	hoverColor wenyi.Color
	pressColor wenyi.Color
	focusColor wenyi.Color
	disColor   wenyi.Color
	stroke     float32
	underline  float32
	radius     float32
	border     float32
	padLeft    float32
	padRight   float32
	padBottom  float32
	lastColor  wenyi.Color
	lastHeight float32
}

func attachInputFocusUnderline(
	el *wenyi.Element,
	restColor, hoverColor, pressColor, focusColor, disColor wenyi.Color,
	stroke, underline, radius, border, padLeft, padRight, padBottom float32,
	debugName string,
) {
	if el == nil || !el.Valid() {
		return
	}
	bar := wenyi.NewContainer(el, wenyi.NewStyle())
	if bar == nil || !bar.Valid() {
		return
	}
	setElementDebugName(bar, debugName)
	u := &inputFocusUnderline{
		el:         el,
		bar:        bar,
		restColor:  restColor,
		hoverColor: hoverColor,
		pressColor: pressColor,
		focusColor: focusColor,
		disColor:   disColor,
		stroke:     stroke,
		underline:  underline,
		radius:     radius,
		border:     border,
		padLeft:    padLeft,
		padRight:   padRight,
		padBottom:  padBottom,
	}
	_, _ = el.OnHoverChange(func(bool) { u.sync() })
	_, _ = el.OnPressedChange(func(bool) { u.sync() })
	_, _ = el.OnFocusChange(func(bool) { u.sync() })
	_, _ = el.OnEnabledChange(func(bool) { u.sync() })
	u.sync()
}

// sync reconciles the bottom stroke with the component's logical state. A
// focused enabled field always expands to the 2px accent regardless of hover
// or press; unfocused fields keep the uniform state border color at 1px.
func (u *inputFocusUnderline) sync() {
	if u == nil || u.el == nil || !u.el.Valid() || u.bar == nil || !u.bar.Valid() {
		return
	}
	info, err := u.el.Info()
	if err != nil {
		return
	}
	state := info.State
	color := u.restColor
	height := u.stroke
	switch {
	case state&wenyi.ComponentStateEnabled == 0:
		color = u.disColor
	case state&wenyi.ComponentStateFocused != 0:
		color = u.focusColor
		height = u.underline
	case state&wenyi.ComponentStatePressed != 0:
		color = u.pressColor
	case state&wenyi.ComponentStateHovered != 0:
		color = u.hoverColor
	}
	if color == u.lastColor && height == u.lastHeight {
		return
	}
	style := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Absolute().
		Left(u.radius - u.border - u.padLeft).
		Right(u.radius - u.border - u.padRight).
		Bottom(-(u.border + u.padBottom)).
		Height(height).
		Background(color).
		ZIndex(1)
	if err := u.bar.SetStyle(style); err != nil {
		return
	}
	u.lastColor = color
	u.lastHeight = height
}

func (k *Kit) buildTextBox(parent *wenyi.Element, props TextBoxProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	component := props.debugComponent
	if component == "" {
		component = "textbox"
	}
	debugRoot := componentDebugName(k, component, props.DebugName)
	size := normalizeSize(props.Size)
	recipe := k.design.InputRecipe(size)
	colors := recipe.States
	borderColor := colors.Rest.Border
	hoverColor := colors.Hover.Border
	focusColor := colors.Focus.Border
	if props.Invalid {
		borderColor = colors.Invalid.Border
		hoverColor = colors.Invalid.Border
		focusColor = colors.Invalid.Border
	}
	slotCfg := inputSlotConfig{
		leadingIcon: props.LeadingIcon, trailingIcon: props.TrailingIcon,
		clearButton: props.ClearButton, clearLabel: props.ClearLabel,
		trailingActionIcon: props.TrailingActionIcon, trailingActionLabel: props.TrailingActionLabel,
		onTrailingAction: props.OnTrailingAction,
		rtl:              props.RTL,
		disabled:         props.Disabled, readOnly: props.ReadOnly, invalid: props.Invalid,
		debugRoot: debugRoot, size: size, height: recipe.Height,
		paddingTop: recipe.PaddingTop, paddingLeft: recipe.PaddingLeft, paddingRight: recipe.PaddingRight,
		borderWidth: recipe.BorderWidth, role: recipe.Role,
	}
	slots := computeInputSlotGeometry(k, slotCfg)
	padLeft, padRight := slots.padLeft, slots.padRight
	base := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Height(recipe.Height).
		PaddingTRBL(recipe.PaddingTop, padRight, recipe.PaddingBottom+recipe.BorderWidth, padLeft).
		MinWidth(recipe.MinWidth).
		Background(colors.Rest.Background).
		BorderWidthTRBL(recipe.BorderWidth, recipe.BorderWidth, 0, recipe.BorderWidth).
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
	setElementDebugName(el, debugRoot)
	_ = el.SetTextStyle(ts)

	_ = el.SetHoverStyle(base.BorderColor(hoverColor))
	_ = el.SetPressedStyle(base.BorderColor(colors.Pressed.Border))
	// Focus paints the host top/left/right outline with the accent so the
	// 2px bottom overlay below meets the side borders instead of floating
	// against the resting stroke color.
	_ = el.SetFocusStyle(base.BorderColor(focusColor))
	_ = el.SetDisabledStyle(base.Background(colors.Disabled.Background).BorderColor(colors.Disabled.Border))
	if props.Disabled {
		_ = el.SetEnabled(false)
	}
	if props.ReadOnly {
		_ = el.SetReadOnly(true)
	}
	if props.Secure {
		_ = el.SetSecure(true)
	}
	_, _ = el.OnEnabledChange(func(enabled bool) {
		if enabled {
			_ = el.SetTextStyle(roleStyle(recipe.Role, colors.Rest.Foreground, fonts))
		} else {
			_ = el.SetTextStyle(roleStyle(recipe.Role, colors.Disabled.Foreground, fonts))
		}
	})
	attachInputFocusUnderline(el, borderColor, hoverColor, colors.Pressed.Border,
		focusColor, colors.Disabled.Border, recipe.BorderWidth,
		k.design.Metrics.Input.FocusUnderline, recipe.Radius, recipe.BorderWidth,
		padLeft, padRight, recipe.PaddingBottom,
		debugChildName(debugRoot, "underline"))
	if props.Invalid {
		top := (recipe.Height - 16) / 2
		if top < 0 {
			top = 0
		}
		addValidationIcon(el, p, top, slots.invalidLeft, slots.invalidRight, slots.invalidOnLeft,
			debugChildName(debugRoot, "invalid-icon"))
	}
	slotCfg.onClear = func() {
		if props.OnChange != nil {
			props.OnChange("")
		}
	}
	syncClear := attachInputSlots(k, el, slotCfg, slots, fonts)
	_, _ = el.OnTextInput(func(delta string) {
		// The native event carries the committed insertion delta; Fluent's
		// OnTextChange reports the resulting full field value.
		if props.OnChange != nil {
			props.OnChange(el.Text())
		}
		syncClear()
	})
	_, _ = el.OnLayoutChanged(func(wenyi.Rect) { syncClear() })
	_, _ = el.OnFocusChange(func(bool) { syncClear() })
	syncClear()
	return el
}

func (k *Kit) buildTextArea(parent *wenyi.Element, props TextAreaProps, fonts *runtimeFonts) *wenyi.Element {
	debugRoot := componentDebugName(k, "textarea", props.DebugName)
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
	slotCfg := inputSlotConfig{
		leadingIcon: props.LeadingIcon, trailingIcon: props.TrailingIcon,
		clearButton: props.ClearButton, clearLabel: props.ClearLabel,
		trailingActionIcon: props.TrailingActionIcon, trailingActionLabel: props.TrailingActionLabel,
		onTrailingAction: props.OnTrailingAction,
		rtl:              props.RTL,
		disabled:         props.Disabled, readOnly: props.ReadOnly, invalid: props.Invalid,
		debugRoot: debugRoot, size: size, height: height,
		paddingTop: spec.PaddingV, paddingLeft: spec.PaddingH, paddingRight: spec.PaddingH,
		borderWidth: metrics.BorderWidth, role: spec.Role, textArea: true,
	}
	slots := computeInputSlotGeometry(k, slotCfg)
	padLeft, padRight := slots.padLeft, slots.padRight
	// Keep the bottom 1px border inside the padding so the paint-only bottom
	// stroke overlay can paint it within the TextArea padding-box clip.
	base := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		MinHeight(height).
		MaxHeight(maxHeight).
		PaddingTRBL(spec.PaddingV, padRight, spec.PaddingV+metrics.BorderWidth, padLeft).
		MinWidth(metrics.MinWidth).
		Background(states.Rest.Background).
		BorderWidthTRBL(metrics.BorderWidth, metrics.BorderWidth, 0, metrics.BorderWidth).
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
	setElementDebugName(el, debugRoot)
	_ = el.SetTextStyle(ts)

	_ = el.SetHoverStyle(base.BorderColor(hoverColor))
	_ = el.SetPressedStyle(base.BorderColor(states.Pressed.Border))
	// Focus paints the host top/left/right outline with the accent so the
	// 2px bottom overlay below meets the side borders instead of floating
	// against the resting stroke color.
	_ = el.SetFocusStyle(base.BorderColor(focusColor))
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
	attachInputFocusUnderline(el, borderColor, hoverColor, states.Pressed.Border,
		focusColor, states.Disabled.Border, metrics.BorderWidth,
		metrics.FocusUnderline, spec.Radius, metrics.BorderWidth,
		padLeft, padRight, spec.PaddingV,
		debugChildName(debugRoot, "underline"))
	if props.Invalid {
		addValidationIcon(el, k.design.Palette, 10, slots.invalidLeft, slots.invalidRight, slots.invalidOnLeft,
			debugChildName(debugRoot, "invalid-icon"))
	}
	slotCfg.onClear = func() {
		if props.OnChange != nil {
			props.OnChange("")
		}
	}
	syncClear := attachInputSlots(k, el, slotCfg, slots, fonts)
	_, _ = el.OnTextInput(func(delta string) {
		if props.OnChange != nil {
			props.OnChange(el.Text())
		}
		syncClear()
	})
	_, _ = el.OnLayoutChanged(func(wenyi.Rect) { syncClear() })
	_, _ = el.OnFocusChange(func(bool) { syncClear() })
	syncClear()
	return el
}
