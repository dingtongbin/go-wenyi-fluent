// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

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
	// AlignStart left-aligns a Button's icon and label content (plain label or
	// composed icon+label) for navigation rows. The default keeps the WinUI 3
	// centered action-button alignment.
	AlignStart bool
	OnClick    func(*wenyi.Element)
	// DebugName overrides the component root debug name.
	DebugName string
}

// ButtonOption configures k.Button.
type ButtonOption interface{ applyButton(*ButtonProps) }

// Button builds a WinUI 3 / Fluent 2 button using native wenyi.Button for
// input, focus, keyboard activation and accessibility. Geometry, typography
// and state colors come from the Kit's explicit Design ButtonRecipe. An icon
// value is resolved through the Design icon set (Segoe Fluent Icons / Segoe
// MDL2 Assets / Segoe UI Symbol or deterministic fallback) and is rendered in
// its own icon-font node so it never depends on label-font symbol coverage.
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

// IconButton builds an icon-only square Fluent button. The glyph is resolved
// through the Design icon set and rendered with the icon font; Size sets the
// 24/32/40 square and the 16/20/24 icon size from the shared button recipe.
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
	recipe := k.design.ButtonRecipe(props.Appearance, size)
	if props.Width <= 0 {
		props.Width = recipe.Height
	}
	if props.Height <= 0 {
		props.Height = recipe.Height
	}
	props.MinWidth = 0
	return k.buildIconButton(parent, props, recipe, k.fontsFor(parent))
}

func (k *Kit) buildButton(parent *wenyi.Element, props ButtonProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "button", props.DebugName)
	size := normalizeSize(props.Size)
	appearance := props.Appearance
	if appearance == "" {
		appearance = ButtonSecondary
	}
	recipe := k.design.ButtonRecipe(appearance, size)
	colors := recipe.States
	height, minWidth := recipe.Height, recipe.MinWidth
	if props.MinWidth > 0 {
		minWidth = props.MinWidth
	}
	if props.Height > 0 {
		height = props.Height
	}

	icon := props.Icon
	resolved := resolvedIcon{}
	hasIcon := icon != ""
	if hasIcon {
		resolved = k.resolveIcon(icon, fonts)
	}
	vectorOnly := hasIcon && props.Label == "" && resolved.UseVector
	composed := hasIcon && props.Label != ""
	// The core always centers the native Button label slot. A plain label with
	// AlignStart therefore uses the same growing content row as composed
	// icon+label buttons so the text can align to the leading recipe padding.
	contentRow := composed || vectorOnly || (props.AlignStart && props.Label != "" && !hasIcon)
	nativeLabel := props.Label
	if contentRow {
		nativeLabel = ""
	} else if hasIcon {
		nativeLabel = resolved.Text
	}
	// The public core treats an explicit style gap as authoritative (zero when
	// unset), so a composed content row starts at the recipe's leading padding
	// with no core-gap compensation.
	padLeft := recipe.PaddingLeft

	justify := wenyi.JustifyCenter
	if props.AlignStart {
		justify = wenyi.JustifyStart
	}
	base := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(justify).
		Gap(0).
		Height(height).
		MinWidth(minWidth).
		PaddingTRBL(recipe.PaddingTop, recipe.PaddingRight, recipe.PaddingBottom, padLeft).
		Background(colors.Rest.Background).
		BorderWidth(recipe.BorderWidth).
		BorderColor(colors.Rest.Border).
		Radius(recipe.Radius).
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
	base = k.withMotion(base, wenyi.StyleTransitionBackground,
		k.design.Motion.ShortMS, k.design.Motion.Standard)
	initialColor := colors.Rest.Foreground
	if props.Disabled {
		initialColor = colors.Disabled.Foreground
	}
	lineHeight := Typography(recipe.Role).LineHeight
	iconStyle := func(color wenyi.Color) wenyi.TextStyle {
		return wenyi.NewTextStyle().
			Font(resolved.Font).
			Size(recipe.IconSize).
			LineHeight(lineHeight).
			Color(color)
	}
	textStyle := roleStyle(recipe.Role, initialColor, fonts)
	nativeStyle := textStyle
	if hasIcon && !composed {
		nativeStyle = iconStyle(initialColor)
	}
	el := wenyi.NewButton(parent, nativeLabel, base, nativeStyle)
	setElementDebugName(el, debugRoot)
	_ = el.SetTextStyle(nativeStyle)

	var contentIcon, contentLabel *wenyi.Element
	var iconNode *iconElement
	if contentRow {
		contentStyle := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(justify).
			Gap(recipe.IconGap).
			FlexShrink(0)
		if props.AlignStart {
			// Native Button centers its content slot in every state; a
			// growing, leading-justified content row fills that slot so the
			// content aligns to the recipe's leading padding. Shrinking keeps a
			// fixed-width button narrower than its content leading-aligned
			// instead of centering the overflow.
			contentStyle = contentStyle.FlexGrow(1).FlexShrink(1)
		}
		content := wenyi.NewRow(el, contentStyle)
		setElementDebugName(content, debugChildName(debugRoot, "content"))
		if hasIcon {
			if resolved.UseVector {
				iconNode = k.newIconElement(content, icon, IconVariantRegular, recipe.IconSize, lineHeight, initialColor,
					wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0), fonts, debugChildName(debugRoot, "icon"))
			} else {
				contentIcon = wenyi.NewText(content, resolved.Text,
					wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
					iconStyle(initialColor))
				setElementDebugName(contentIcon, debugChildName(debugRoot, "icon"))
			}
		}
		if props.Label != "" {
			contentLabel = wenyi.NewText(content, props.Label,
				wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
				textStyle)
			setElementDebugName(contentLabel, debugChildName(debugRoot, "label"))
		}
	}

	hoverStyle := k.withMotion(base.Background(colors.Hover.Background).BorderColor(colors.Hover.Border),
		wenyi.StyleTransitionBackground, k.design.Motion.ShortMS, k.design.Motion.Standard)
	pressedStyle := k.withMotion(base.Background(colors.Pressed.Background).BorderColor(colors.Pressed.Border),
		wenyi.StyleTransitionBackground, k.design.Motion.ShortMS, k.design.Motion.Standard)
	_ = el.SetHoverStyle(hoverStyle)
	_ = el.SetPressedStyle(pressedStyle)
	// Keep the resting border width in the focus state so focus never shifts
	// layout; the WinUI 3 double ring is painted by the overlay below.
	_ = el.SetStateStyle(wenyi.StateFocus, base.BorderColor(colors.Focus.Border))
	_ = el.SetDisabledStyle(k.withMotionInstant(base.Background(colors.Disabled.Background).BorderColor(colors.Disabled.Border), wenyi.StyleTransitionBackground))
	attachWinUIFocusRing(el, colors.Focus.Border, p.StrokeFocus1,
		recipe.Radius, -(padLeft + recipe.BorderWidth), -(recipe.PaddingTop + recipe.BorderWidth), debugRoot)
	if props.Disabled {
		_ = el.SetEnabled(false)
	}

	hover, pressed, enabled := false, false, !props.Disabled
	update := func() {
		color := colors.Rest.Foreground
		switch {
		case !enabled:
			color = colors.Disabled.Foreground
		case pressed:
			color = colors.Pressed.Foreground
		case hover:
			color = colors.Hover.Foreground
		}
		if contentRow {
			if contentLabel != nil {
				_ = contentLabel.SetTextStyle(roleStyle(recipe.Role, color, fonts))
			}
			if contentIcon != nil {
				_ = contentIcon.SetTextStyle(iconStyle(color))
			}
			if iconNode != nil {
				iconNode.SetColor(color)
			}
			_ = el.SetTextStyle(roleStyle(recipe.Role, color, fonts))
			return
		}
		if hasIcon {
			_ = el.SetTextStyle(iconStyle(color))
			return
		}
		_ = el.SetTextStyle(roleStyle(recipe.Role, color, fonts))
	}
	_, _ = el.OnHoverChange(func(v bool) { hover = v; update() })
	_, _ = el.OnPressedChange(func(v bool) { pressed = v; update() })
	_, _ = el.OnEnabledChange(func(v bool) { enabled = v; update() })
	if props.Disabled {
		update()
	}
	if props.OnClick != nil {
		cb := props.OnClick
		_, _ = el.OnActivate(func(wenyi.Event) { cb(el) })
	}
	return el
}

func (k *Kit) buildIconButton(parent *wenyi.Element, props ButtonProps, recipe ControlRecipe, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "iconbutton", props.DebugName)
	colors := recipe.States
	resolved := k.resolveIcon(props.Label, fonts)
	lineHeight := Typography(recipe.Role).LineHeight
	initialColor := colors.Rest.Foreground
	if props.Disabled {
		initialColor = colors.Disabled.Foreground
	}
	iconStyle := func(color wenyi.Color) wenyi.TextStyle {
		return wenyi.NewTextStyle().
			Font(resolved.Font).
			Size(recipe.IconSize).
			LineHeight(lineHeight).
			Color(color)
	}
	base := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyCenter).
		Gap(0).
		Height(props.Height).
		Width(props.Width).
		Padding(0).
		Background(colors.Rest.Background).
		BorderWidth(recipe.BorderWidth).
		BorderColor(colors.Rest.Border).
		Radius(recipe.Radius).
		FlexShrink(0).
		Cursor(wenyi.CursorHand)
	if props.Grow {
		base = base.FlexGrow(1)
	}
	base = k.withMotion(base, wenyi.StyleTransitionBackground,
		k.design.Motion.ShortMS, k.design.Motion.Standard)
	var ts wenyi.TextStyle
	nativeLabel := resolved.Text
	if resolved.UseVector {
		nativeLabel = ""
		ts = roleStyle(recipe.Role, initialColor, fonts)
	} else {
		ts = iconStyle(initialColor)
	}
	el := wenyi.NewButton(parent, nativeLabel, base, ts)
	setElementDebugName(el, debugRoot)
	_ = el.SetTextStyle(ts)
	var iconNode *iconElement
	if resolved.UseVector {
		// The explicit style gap is zero, so the icon canvas centers directly
		// in the square button without core-gap compensation.
		iconNode = k.newIconElement(el, props.Label, IconVariantRegular, recipe.IconSize, lineHeight, initialColor,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
			fonts, debugChildName(debugRoot, "icon"))
	}
	hoverStyle := k.withMotion(base.Background(colors.Hover.Background).BorderColor(colors.Hover.Border),
		wenyi.StyleTransitionBackground, k.design.Motion.ShortMS, k.design.Motion.Standard)
	pressedStyle := k.withMotion(base.Background(colors.Pressed.Background).BorderColor(colors.Pressed.Border),
		wenyi.StyleTransitionBackground, k.design.Motion.ShortMS, k.design.Motion.Standard)
	_ = el.SetHoverStyle(hoverStyle)
	_ = el.SetPressedStyle(pressedStyle)
	_ = el.SetStateStyle(wenyi.StateFocus, base.BorderColor(colors.Focus.Border))
	_ = el.SetDisabledStyle(k.withMotionInstant(base.Background(colors.Disabled.Background).BorderColor(colors.Disabled.Border), wenyi.StyleTransitionBackground))
	attachWinUIFocusRing(el, colors.Focus.Border, p.StrokeFocus1,
		recipe.Radius, -recipe.BorderWidth, -recipe.BorderWidth, debugRoot)
	if props.Disabled {
		_ = el.SetEnabled(false)
	}
	hover, pressed, enabled := false, false, !props.Disabled
	update := func() {
		color := colors.Rest.Foreground
		switch {
		case !enabled:
			color = colors.Disabled.Foreground
		case pressed:
			color = colors.Pressed.Foreground
		case hover:
			color = colors.Hover.Foreground
		}
		if iconNode != nil {
			iconNode.SetColor(color)
			return
		}
		_ = el.SetTextStyle(iconStyle(color))
	}
	_, _ = el.OnHoverChange(func(v bool) { hover = v; update() })
	_, _ = el.OnPressedChange(func(v bool) { pressed = v; update() })
	_, _ = el.OnEnabledChange(func(v bool) { enabled = v; update() })
	if props.Disabled {
		update()
	}
	if props.OnClick != nil {
		cb := props.OnClick
		_, _ = el.OnActivate(func(wenyi.Event) { cb(el) })
	}
	return el
}
