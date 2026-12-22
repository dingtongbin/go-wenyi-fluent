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
// token colors, a rounded 1px focus accent ring and a 2px bottom brand (or
// invalid) focus stroke that continues through the rounded corners.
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
// styling matches TextBox: the host rounded outline switches to the focus
// accent and the underline overlay completes the continuous 2px bottom stroke.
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

// inputFocusUnderline paints the extra bottom pixel of the Fluent input focus
// stroke. The host field keeps a uniform 1px rounded border on all four sides,
// so the native border ring paints the resting/hover/pressed/disabled/invalid
// outline and the first focus-accent pixel continuously around the rounded
// corners. The paint-only .underline overlay adds the remaining focus stroke
// (2px total) along the inner bottom edge while focused, spanning the full
// inner width so it meets the rounded side borders without a gap. It is hidden
// while unfocused or disabled, and the host's rounded padding-box clip trims
// the overlay to the inner contour.
type inputFocusUnderline struct {
	bar       *wenyi.Element
	extra     float32
	border    float32
	padLeft   float32
	padRight  float32
	padBottom float32
	shown     bool
	lastColor wenyi.Color
}

func newInputFocusUnderline(
	parent *wenyi.Element,
	stroke, underline, border, padLeft, padRight, padBottom float32,
	debugName string,
) *inputFocusUnderline {
	if parent == nil || !parent.Valid() {
		return nil
	}
	bar := wenyi.NewContainer(parent, wenyi.NewStyle().
		Display(wenyi.DisplayNone).
		Absolute())
	if bar == nil || !bar.Valid() {
		return nil
	}
	setElementDebugName(bar, debugName)
	extra := underline - stroke
	if extra < 0 {
		extra = 0
	}
	return &inputFocusUnderline{
		bar:       bar,
		extra:     extra,
		border:    border,
		padLeft:   padLeft,
		padRight:  padRight,
		padBottom: padBottom,
	}
}

// update shows the extra focus stroke at full inner width when active, or
// hides it so the native 1px rounded border ring remains the only bottom
// stroke.
func (u *inputFocusUnderline) update(active bool, color wenyi.Color) {
	if u == nil || u.bar == nil || !u.bar.Valid() {
		return
	}
	if !active || u.extra <= 0 {
		if u.shown {
			_ = u.bar.SetStyle(wenyi.NewStyle().
				Display(wenyi.DisplayNone).
				Absolute())
			u.shown = false
		}
		return
	}
	if u.shown && color == u.lastColor {
		return
	}
	style := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Absolute().
		Left(-(u.border + u.padLeft)).
		Right(-(u.border + u.padRight)).
		Bottom(-u.padBottom).
		Height(u.extra).
		Background(color).
		ZIndex(1)
	if err := u.bar.SetStyle(style); err != nil {
		return
	}
	u.shown = true
	u.lastColor = color
}

func (u *inputFocusUnderline) updateFromElement(el *wenyi.Element, focusColor wenyi.Color) {
	if u == nil || el == nil || !el.Valid() {
		return
	}
	info, err := el.Info()
	if err != nil {
		return
	}
	state := info.State
	active := state&wenyi.ComponentStateEnabled != 0 &&
		state&wenyi.ComponentStateFocused != 0
	u.update(active, focusColor)
}

func attachInputFocusUnderline(
	el *wenyi.Element,
	focusColor wenyi.Color,
	stroke, underline, border, padLeft, padRight, padBottom float32,
	debugName string,
) *inputFocusUnderline {
	u := newInputFocusUnderline(el, stroke, underline, border,
		padLeft, padRight, padBottom, debugName)
	if u == nil {
		return nil
	}
	sync := func() { u.updateFromElement(el, focusColor) }
	_, _ = el.OnFocusChange(func(bool) { sync() })
	_, _ = el.OnEnabledChange(func(bool) { sync() })
	sync()
	return u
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
		PaddingTRBL(recipe.PaddingTop, padRight, recipe.PaddingBottom, padLeft).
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
	setElementDebugName(el, debugRoot)
	_ = el.SetTextStyle(ts)

	_ = el.SetHoverStyle(base.BorderColor(hoverColor))
	_ = el.SetPressedStyle(base.BorderColor(colors.Pressed.Border))
	// Focus paints the full rounded 1px accent ring; the underline overlay
	// below adds the second focus bottom pixel along the inner edge.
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
	attachInputFocusUnderline(el, focusColor,
		recipe.BorderWidth, k.design.Metrics.Input.FocusUnderline,
		recipe.BorderWidth, padLeft, padRight, recipe.PaddingBottom,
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
	base := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		MinHeight(height).
		MaxHeight(maxHeight).
		PaddingTRBL(spec.PaddingV, padRight, spec.PaddingV, padLeft).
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
	setElementDebugName(el, debugRoot)
	_ = el.SetTextStyle(ts)

	_ = el.SetHoverStyle(base.BorderColor(hoverColor))
	_ = el.SetPressedStyle(base.BorderColor(states.Pressed.Border))
	// Focus paints the full rounded 1px accent ring; the underline overlay
	// below adds the second focus bottom pixel along the inner edge.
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
	attachInputFocusUnderline(el, focusColor,
		metrics.BorderWidth, metrics.FocusUnderline,
		metrics.BorderWidth, padLeft, padRight, spec.PaddingV,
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
