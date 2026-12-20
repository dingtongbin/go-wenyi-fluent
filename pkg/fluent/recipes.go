// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// clearFill is a fully transparent fill with alpha 1/255. The public core's
// Button intrinsic style replaces a background whose alpha is exactly zero
// with a browser gray (#EFEFEF); using 1/255 keeps transparent Fluent
// appearances visually transparent while preserving explicit styling.
var clearFill = wenyi.RGBA(0, 0, 0, 1)

// clearStroke is a fully transparent border color.
var clearStroke = wenyi.RGBA(0, 0, 0, 0)

// StateColors is the resolved foreground, background and border colors of one
// control visual state.
type StateColors struct {
	Background wenyi.Color
	Foreground wenyi.Color
	Border     wenyi.Color
}

// ControlStates is the shared visual-state recipe for a control family:
// rest, hover, pressed, disabled, focus and invalid. Components resolve these
// from the explicit Design palette instead of hard-coding state colors.
type ControlStates struct {
	Rest     StateColors
	Hover    StateColors
	Pressed  StateColors
	Disabled StateColors
	Focus    StateColors
	Invalid  StateColors
}

// ControlRecipe is the resolved geometry, typography and state recipe shared
// by interactive controls. Button, TextBox and Tab components build their
// styles directly from a ControlRecipe so same-size controls keep identical
// heights, paddings, radii, icon sizes and state semantics.
type ControlRecipe struct {
	Size           Size
	Height         float32
	MinWidth       float32
	PaddingTop     float32
	PaddingRight   float32
	PaddingBottom  float32
	PaddingLeft    float32
	Radius         float32
	BorderWidth    float32
	FocusRingWidth float32
	Role           TextRole
	IconSize       float32
	IconGap        float32
	States         ControlStates
}

// ChoiceRecipe is the resolved geometry recipe for Checkbox and Radio.
type ChoiceRecipe struct {
	Size           Size
	Height         float32
	Indicator      float32
	GlyphSize      float32
	Inset          float32
	Gap            float32
	Radius         float32
	Role           TextRole
	FocusRingWidth float32
}

// SwitchRecipe is the resolved geometry recipe for ToggleSwitch.
type SwitchRecipe struct {
	Size           Size
	Height         float32
	TrackWidth     float32
	TrackHeight    float32
	ThumbSize      float32
	Inset          float32
	Gap            float32
	Radius         float32
	Role           TextRole
	FocusRingWidth float32
}

// ButtonRecipe resolves the shared control recipe for a Button appearance and
// size from the explicit Design.
func (d Design) ButtonRecipe(appearance ButtonAppearance, size Size) ControlRecipe {
	if appearance == "" {
		appearance = ButtonSecondary
	}
	spec := d.Metrics.Button.Sizes.For(size)
	states := buttonStates(d.Palette, appearance)
	return ControlRecipe{
		Size:           normalizeSize(size),
		Height:         spec.Height,
		MinWidth:       spec.MinWidth,
		PaddingTop:     spec.PaddingV,
		PaddingRight:   spec.PaddingH,
		PaddingBottom:  spec.PaddingV,
		PaddingLeft:    spec.PaddingH,
		Radius:         spec.Radius,
		BorderWidth:    d.Metrics.Button.BorderWidth,
		FocusRingWidth: d.Metrics.FocusRingWidth,
		Role:           spec.Role,
		IconSize:       spec.IconSize,
		IconGap:        spec.IconGap,
		States:         states,
	}
}

// InputRecipe resolves the shared control recipe for a TextBox size. Invalid
// fields use States.Invalid for their border; focus uses States.Focus.
func (d Design) InputRecipe(size Size) ControlRecipe {
	spec := d.Metrics.Input.Sizes.For(size)
	return ControlRecipe{
		Size:           normalizeSize(size),
		Height:         spec.Height,
		MinWidth:       d.Metrics.Input.MinWidth,
		PaddingTop:     spec.PaddingV,
		PaddingRight:   spec.PaddingH,
		PaddingBottom:  spec.PaddingV,
		PaddingLeft:    spec.PaddingH,
		Radius:         spec.Radius,
		BorderWidth:    d.Metrics.Input.BorderWidth,
		FocusRingWidth: d.Metrics.Input.FocusUnderline,
		Role:           spec.Role,
		States:         inputStates(d.Palette),
	}
}

// TabRecipe resolves the tab button recipe for a size. Height is the button
// height excluding the underline strip; the underline height and insets live
// in Metrics.Tabs.
func (d Design) TabRecipe(size Size) ControlRecipe {
	spec := d.Metrics.Tabs.For(size)
	underline := spec.UnderlineHeight
	return ControlRecipe{
		Size:           normalizeSize(size),
		Height:         spec.Height - underline,
		MinWidth:       0,
		PaddingTop:     spec.PaddingV,
		PaddingRight:   spec.PaddingH,
		PaddingBottom:  spec.PaddingV - underline,
		PaddingLeft:    spec.PaddingH,
		Radius:         d.Metrics.Tabs.Radius,
		BorderWidth:    d.Metrics.Tabs.BorderWidth,
		FocusRingWidth: d.Metrics.FocusRingWidth,
		Role:           spec.Role,
		IconSize:       spec.IconSize,
		IconGap:        spec.IconGap,
		States:         tabStates(d.Palette),
	}
}

// ChoiceRecipe resolves the shared Checkbox/Radio geometry for a size.
func (d Design) ChoiceRecipe(size Size) ChoiceRecipe {
	c := d.Metrics.Choice.For(size)
	return ChoiceRecipe{
		Size:           normalizeSize(size),
		Height:         c.Height,
		Indicator:      c.Indicator,
		GlyphSize:      c.GlyphSize,
		Inset:          c.Inset,
		Gap:            c.Gap,
		Radius:         c.Radius,
		Role:           c.Role,
		FocusRingWidth: d.Metrics.FocusRingWidth,
	}
}

// SwitchRecipe resolves the shared ToggleSwitch geometry for a size.
func (d Design) SwitchRecipe(size Size) SwitchRecipe {
	s := d.Metrics.Switch.For(size)
	return SwitchRecipe{
		Size:           normalizeSize(size),
		Height:         s.Height,
		TrackWidth:     s.TrackWidth,
		TrackHeight:    s.TrackHeight,
		ThumbSize:      s.ThumbSize,
		Inset:          s.Inset,
		Gap:            s.Gap,
		Radius:         d.Metrics.Switch.Radius,
		Role:           s.Role,
		FocusRingWidth: d.Metrics.FocusRingWidth,
	}
}

// ListViewRecipe is the resolved geometry, typography and state-color recipe
// for a Fluent ListView density step. The base List core supports host hover,
// pressed and focus state styles plus a selected item index and selection
// events; it does not paint per-row hover/selection fills (see
// docs/fluent-design.md §4).
type ListViewRecipe struct {
	Size               Size
	ItemHeight         float32
	Role               TextRole
	DefaultHeight      float32
	Foreground         wenyi.Color
	Background         wenyi.Color
	HoverBackground    wenyi.Color
	PressedBackground  wenyi.Color
	SelectedBackground wenyi.Color
	FocusBorder        wenyi.Color
}

// ListViewRecipe resolves the explicit ListView recipe for a size from the
// Design metrics and palette.
func (d Design) ListViewRecipe(size Size) ListViewRecipe {
	spec := d.Metrics.ListView.For(size)
	p := d.Palette
	return ListViewRecipe{
		Size:               normalizeSize(size),
		ItemHeight:         spec.ItemHeight,
		Role:               spec.Role,
		DefaultHeight:      d.Metrics.ListView.DefaultHeight,
		Foreground:         p.Foreground1,
		Background:         p.Background1,
		HoverBackground:    p.SubtleBackgroundHover,
		PressedBackground:  p.SubtleBackgroundPressed,
		SelectedBackground: p.SubtleBackgroundSelected,
		FocusBorder:        p.StrokeFocus2,
	}
}

// buttonStates follows useButtonStyles.styles.ts base, appearance, hover,
// pressed, disabled and focus colors from the official palette.
func buttonStates(p Palette, appearance ButtonAppearance) ControlStates {
	rest := StateColors{
		Background: p.Background1,
		Foreground: p.Foreground1,
		Border:     p.Stroke1,
	}
	hover := StateColors{
		Background: p.Background1Hover,
		Foreground: p.Foreground1Hover,
		Border:     p.Stroke1Hover,
	}
	pressed := StateColors{
		Background: p.Background1Pressed,
		Foreground: p.Foreground1Pressed,
		Border:     p.Stroke1Pressed,
	}
	disabled := StateColors{
		Background: p.BackgroundDisabled,
		Foreground: p.ForegroundDisabled,
		Border:     p.StrokeDisabled,
	}
	switch appearance {
	case ButtonPrimary:
		rest.Background, hover.Background, pressed.Background = p.BrandBackground, p.BrandBackgroundHover, p.BrandBackgroundPressed
		rest.Border, hover.Border, pressed.Border, disabled.Border = clearStroke, clearStroke, clearStroke, clearStroke
		rest.Foreground, hover.Foreground, pressed.Foreground = p.ForegroundOnBrand, p.ForegroundOnBrand, p.ForegroundOnBrand
	case ButtonSubtle:
		rest.Background, hover.Background, pressed.Background, disabled.Background = clearFill, p.SubtleBackgroundHover, p.SubtleBackgroundPressed, clearFill
		rest.Border, hover.Border, pressed.Border, disabled.Border = clearStroke, clearStroke, clearStroke, clearStroke
		rest.Foreground, hover.Foreground, pressed.Foreground = p.Foreground2, p.Foreground2Hover, p.Foreground2Pressed
	case ButtonOutline:
		rest.Background, hover.Background, pressed.Background, disabled.Background = clearFill, clearFill, clearFill, clearFill
		rest.Border, hover.Border, pressed.Border, disabled.Border = p.Stroke1, p.Stroke1Hover, p.Stroke1Pressed, p.StrokeDisabled
		rest.Foreground, hover.Foreground, pressed.Foreground = p.Foreground1, p.Foreground1Hover, p.Foreground1Pressed
	case ButtonTransparent:
		rest.Background, hover.Background, pressed.Background, disabled.Background = clearFill, clearFill, clearFill, clearFill
		rest.Border, hover.Border, pressed.Border, disabled.Border = clearStroke, clearStroke, clearStroke, clearStroke
		rest.Foreground, hover.Foreground, pressed.Foreground = p.Foreground2, p.Foreground2BrandHover, p.Foreground2BrandPressed
	}
	focus := rest
	focus.Border = p.StrokeFocus2
	return ControlStates{
		Rest: rest, Hover: hover, Pressed: pressed, Disabled: disabled, Focus: focus,
		Invalid: rest,
	}
}

// inputStates follows useInputStyles.styles.ts: outline border in
// colorNeutralStroke1, hover in colorNeutralStroke1Hover, focus underline in
// colorCompoundBrandStroke, invalid in colorPaletteRedBorder2 and disabled
// transparent with colorNeutralStrokeDisabled.
func inputStates(p Palette) ControlStates {
	rest := StateColors{Background: p.Background1, Foreground: p.Foreground1, Border: p.Stroke1}
	hover := rest
	hover.Border = p.Stroke1Hover
	pressed := rest
	pressed.Border = p.Stroke1Pressed
	disabled := StateColors{Background: clearFill, Foreground: p.ForegroundDisabled, Border: p.StrokeDisabled}
	focus := rest
	focus.Border = p.CompoundBrandStroke
	invalid := rest
	invalid.Border = p.PaletteRedBorder2
	return ControlStates{Rest: rest, Hover: hover, Pressed: pressed, Disabled: disabled, Focus: focus, Invalid: invalid}
}

func tabStates(p Palette) ControlStates {
	rest := StateColors{Background: clearFill, Foreground: p.Foreground2, Border: clearStroke}
	hover := StateColors{Background: clearFill, Foreground: p.Foreground2Hover, Border: clearStroke}
	pressed := StateColors{Background: clearFill, Foreground: p.Foreground2Pressed, Border: clearStroke}
	focus := rest
	focus.Border = p.StrokeFocus2
	return ControlStates{Rest: rest, Hover: hover, Pressed: pressed, Disabled: rest, Focus: focus, Invalid: rest}
}

// pickStateColor chooses the state color for overlay-painted controls.
func pickStateColor(enabled, pressed, hover bool, rest, hoverC, pressedC, disabledC wenyi.Color) wenyi.Color {
	if !enabled {
		return disabledC
	}
	if pressed {
		return pressedC
	}
	if hover {
		return hoverC
	}
	return rest
}

func choiceLabelColor(p Palette, checked, hover, pressed, enabled bool) wenyi.Color {
	if !enabled {
		return p.ForegroundDisabled
	}
	if checked {
		return pickStateColor(true, pressed, hover, p.Foreground1, p.Foreground1Hover, p.Foreground1Pressed, p.ForegroundDisabled)
	}
	return pickStateColor(true, pressed, hover, p.Foreground3, p.Foreground2, p.Foreground1, p.ForegroundDisabled)
}

func checkboxColors(p Palette, checked, mixed, hover, pressed, enabled bool) (face, border, mark wenyi.Color, drawBorder bool) {
	if checked {
		face = p.CompoundBrandBackground
		if enabled {
			face = pickStateColor(true, pressed, hover, p.CompoundBrandBackground, p.CompoundBrandBackgroundHover, p.CompoundBrandBackgroundPressed, p.CompoundBrandBackground)
			mark = p.ForegroundInverted
		} else {
			mark = p.ForegroundDisabled
		}
		return face, face, mark, false
	}
	face = p.Background1
	if mixed {
		border = pickStateColor(enabled, pressed, hover, p.CompoundBrandStroke, p.CompoundBrandStrokeHover, p.CompoundBrandStrokePressed, p.StrokeDisabled)
		mark = pickStateColor(enabled, pressed, hover, p.CompoundBrandForeground1, p.CompoundBrandForeground1Hover, p.CompoundBrandForeground1Pressed, p.ForegroundDisabled)
		return face, border, mark, true
	}
	border = pickStateColor(enabled, pressed, hover, p.StrokeAccessible, p.StrokeAccessibleHover, p.StrokeAccessiblePressed, p.StrokeDisabled)
	return face, border, mark, true
}

func radioColors(p Palette, checked, hover, pressed, enabled bool) (ring, dot wenyi.Color) {
	if checked {
		ring = pickStateColor(enabled, pressed, hover, p.CompoundBrandStroke, p.CompoundBrandStrokeHover, p.CompoundBrandStrokePressed, p.StrokeDisabled)
		dot = pickStateColor(enabled, pressed, hover, p.CompoundBrandForeground1, p.CompoundBrandForeground1Hover, p.CompoundBrandForeground1Pressed, p.ForegroundDisabled)
		return ring, dot
	}
	return pickStateColor(enabled, pressed, hover, p.StrokeAccessible, p.StrokeAccessibleHover, p.StrokeAccessiblePressed, p.StrokeDisabled), clearStroke
}

func switchColors(p Palette, checked, hover, pressed, enabled bool) (background, border, thumb wenyi.Color, drawBorder bool) {
	if checked {
		background = pickStateColor(enabled, pressed, hover, p.CompoundBrandBackground, p.CompoundBrandBackgroundHover, p.CompoundBrandBackgroundPressed, p.BackgroundDisabled)
		thumb = p.ForegroundInverted
		border = clearStroke
		if !enabled {
			background = p.BackgroundDisabled
			thumb = p.ForegroundDisabled
		}
		return background, border, thumb, false
	}
	border = pickStateColor(enabled, pressed, hover, p.StrokeAccessible, p.StrokeAccessibleHover, p.StrokeAccessiblePressed, p.StrokeDisabled)
	thumb = border
	if !enabled {
		thumb = p.ForegroundDisabled
	}
	return clearStroke, border, thumb, true
}

// activeIndicatorColors resolves ProgressBar tone colors.
func progressFillColor(p Palette, tone ProgressTone) wenyi.Color {
	switch tone {
	case ProgressError:
		return p.PaletteRedBackground3
	case ProgressWarning:
		return p.PaletteDarkOrangeBackground3
	case ProgressSuccess:
		return p.PaletteGreenBackground3
	default:
		return p.CompoundBrandBackground
	}
}
