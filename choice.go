// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi"

// CheckboxProps configures k.Checkbox and the registered
// "<namespace>.checkbox" factory.
type CheckboxProps struct {
	Label         string
	Checked       bool
	Indeterminate bool
	Size          Size
	Disabled      bool
	Surface       wenyi.Color
	OnChange      func(bool)
}

// CheckboxOption configures k.Checkbox.
type CheckboxOption interface{ applyCheckbox(*CheckboxProps) }

// RadioProps configures k.Radio and the registered "<namespace>.radio"
// factory.
type RadioProps struct {
	Label    string
	Checked  bool
	Group    int64
	Size     Size
	Disabled bool
	Surface  wenyi.Color
	OnChange func(bool)
}

// RadioOption configures k.Radio.
type RadioOption interface{ applyRadio(*RadioProps) }

// SwitchProps configures k.Switch / k.Toggle and the registered
// "<namespace>.switch" and "<namespace>.toggle" factories.
type SwitchProps struct {
	Label    string
	Checked  bool
	Size     Size
	Disabled bool
	Surface  wenyi.Color
	OnChange func(bool)
}

// SwitchOption configures k.Switch and k.Toggle.
type SwitchOption interface{ applySwitch(*SwitchProps) }

// choiceHostStyle is the shared native host row. A permanent 1px transparent
// border keeps layout stable when the focus state recolors it, matching the
// Fluent checkbox/radio/switch focus indicator without moving the overlay.
func choiceHostStyle(height, gap float32) wenyi.Style {
	return wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Height(height).
		PaddingTRBL(3, 7, 3, 7).
		Gap(gap).
		BorderWidth(1).
		BorderColor(clearStroke).
		Radius(RadiusMedium).
		FlexShrink(0).
		Cursor(wenyi.CursorHand)
}

func choiceLabelColor(p Palette, checked, hover, pressed, enabled bool) wenyi.Color {
	if !enabled {
		return p.ForegroundDisabled
	}
	if checked {
		switch {
		case pressed:
			return p.Foreground1Pressed
		case hover:
			return p.Foreground1Hover
		default:
			return p.Foreground1
		}
	}
	switch {
	case pressed:
		return p.Foreground1
	case hover:
		return p.Foreground2
	default:
		return p.Foreground3
	}
}

func checkboxColors(p Palette, checked, mixed, hover, pressed, enabled bool) (face, border, mark wenyi.Color, drawBorder bool) {
	if checked {
		face = p.CompoundBrandBackground
		if enabled {
			if pressed {
				face = p.CompoundBrandBackgroundPressed
			} else if hover {
				face = p.CompoundBrandBackgroundHover
			}
			mark = p.ForegroundInverted
		} else {
			mark = p.ForegroundDisabled
		}
		return face, face, mark, false
	}
	face = p.Background1 // replaced with surface by caller for the mask
	if mixed {
		border = p.CompoundBrandStroke
		mark = p.CompoundBrandForeground1
		if enabled {
			if pressed {
				border = p.CompoundBrandStrokePressed
				mark = p.CompoundBrandForeground1Pressed
			} else if hover {
				border = p.CompoundBrandStrokeHover
				mark = p.CompoundBrandForeground1Hover
			}
		} else {
			border = p.StrokeDisabled
			mark = p.ForegroundDisabled
		}
		return face, border, mark, true
	}
	border = p.StrokeAccessible
	if enabled {
		if pressed {
			border = p.StrokeAccessiblePressed
		} else if hover {
			border = p.StrokeAccessibleHover
		}
	} else {
		border = p.StrokeDisabled
	}
	return face, border, mark, true
}

// Checkbox builds a Fluent 2 checkbox: a native wenyi.Checkbox for hit
// testing, keyboard toggling, focus and accessibility, plus a paint-only
// Canvas overlay that renders the official 16px (20px large) accent indicator.
func (k *Kit) Checkbox(parent *wenyi.Element, label string, checked bool, opts ...CheckboxOption) *wenyi.Element {
	props := CheckboxProps{Label: label, Checked: checked}
	for _, opt := range opts {
		if opt != nil {
			opt.applyCheckbox(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	return k.buildCheckbox(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildCheckbox(parent *wenyi.Element, props CheckboxProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.palette
	size := normalizeSize(props.Size)
	indicator, hostHeight := checkboxIndicatorMedium, float32(24)
	if size == SizeLarge {
		indicator, hostHeight = checkboxIndicatorLarge, 28
	}
	surface := props.Surface
	if surface.A == 0 {
		surface = p.Background1
	}
	base := choiceHostStyle(hostHeight, SpacingM)
	ts := roleStyle(Body1, p.Foreground3, fonts)
	el := wenyi.NewCheckbox(parent, props.Label, props.Checked, base, ts)
	if props.Indeterminate {
		_ = el.SetIndeterminate(true)
	}
	_ = el.SetStateStyle(wenyi.StateFocus, base.BorderColor(p.StrokeFocus2))
	if props.Disabled {
		_ = el.SetEnabled(false)
	}

	canvas, _ := wenyi.NewCanvas(el, wenyi.NewStyle().
		Absolute().Left(0).Top(0).
		Width(indicator).Height(indicator).
		ZIndex(1))
	st := overlayState{enabled: !props.Disabled}
	redraw := func() {
		checked := el.Checked()
		mixed := !checked && el.Indeterminate()
		color := choiceLabelColor(p, checked || mixed, st.hover, st.pressed, st.enabled)
		_ = el.SetTextStyle(roleStyle(Body1, color, fonts))
		if canvas == nil {
			return
		}
		_ = canvas.Update(func(d *wenyi.CanvasDraw) {
			overlayFillRect(d, 0, 0, indicator, indicator, RadiusSmall, surface)
			face, border, mark, drawBorder := checkboxColors(p, checked, mixed, st.hover, st.pressed, st.enabled)
			if !checked && !mixed {
				face = surface
			}
			overlayFillRect(d, 0, 0, indicator, indicator, RadiusSmall, face)
			if drawBorder {
				overlayStrokeRect(d, 0.5, 0.5, indicator-1, indicator-1, RadiusSmall, 1, border)
			}
			if checked {
				drawCheckMark(d, indicator, mark)
			} else if mixed {
				drawMixedDash(d, indicator, mark)
			}
		})
	}
	subscribeOverlayInput(el, &st, redraw, props.OnChange)
	redraw()
	return el
}

// Radio builds a Fluent 2 radio button using native wenyi.Radio for group
// selection, keyboard navigation, focus and accessibility, with a Canvas
// overlay for the official brand ring and inner dot.
func (k *Kit) Radio(parent *wenyi.Element, label string, checked bool, opts ...RadioOption) *wenyi.Element {
	props := RadioProps{Label: label, Checked: checked}
	for _, opt := range opts {
		if opt != nil {
			opt.applyRadio(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	return k.buildRadio(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildRadio(parent *wenyi.Element, props RadioProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.palette
	indicator := checkboxIndicatorMedium
	if normalizeSize(props.Size) == SizeLarge {
		indicator = checkboxIndicatorLarge
	}
	hostHeight := float32(24)
	if indicator > checkboxIndicatorMedium {
		hostHeight = 28
	}
	surface := props.Surface
	if surface.A == 0 {
		surface = p.Background1
	}
	base := choiceHostStyle(hostHeight, SpacingM)
	ts := roleStyle(Body1, p.Foreground3, fonts)
	el := wenyi.NewRadio(parent, props.Label, props.Checked, props.Group, base, ts)
	_ = el.SetStateStyle(wenyi.StateFocus, base.BorderColor(p.StrokeFocus2))
	if props.Disabled {
		_ = el.SetEnabled(false)
	}

	canvas, _ := wenyi.NewCanvas(el, wenyi.NewStyle().
		Absolute().Left(0).Top(0).
		Width(indicator).Height(indicator).
		ZIndex(1))
	st := overlayState{enabled: !props.Disabled}
	redraw := func() {
		checked := el.Checked()
		color := choiceLabelColor(p, checked, st.hover, st.pressed, st.enabled)
		_ = el.SetTextStyle(roleStyle(Body1, color, fonts))
		if canvas == nil {
			return
		}
		_ = canvas.Update(func(d *wenyi.CanvasDraw) {
			c := indicator * 0.5
			overlayFillCircle(d, c, c, c, surface)
			ring := p.StrokeAccessible
			dot := p.CompoundBrandForeground1
			if checked {
				ring = p.CompoundBrandStroke
				dot = p.CompoundBrandForeground1
				if st.enabled {
					if st.pressed {
						ring = p.CompoundBrandStrokePressed
						dot = p.CompoundBrandForeground1Pressed
					} else if st.hover {
						ring = p.CompoundBrandStrokeHover
						dot = p.CompoundBrandForeground1Hover
					}
				}
			} else if st.enabled {
				if st.pressed {
					ring = p.StrokeAccessiblePressed
				} else if st.hover {
					ring = p.StrokeAccessibleHover
				}
			}
			if !st.enabled {
				ring = p.StrokeDisabled
				dot = p.ForegroundDisabled
			}
			overlayStrokeCircle(d, c, c, c-0.5, 1, ring)
			if checked {
				inner := indicator * 0.3125 // 5px for the 16px official indicator
				overlayFillCircle(d, c, c, inner, dot)
			}
		})
	}
	subscribeOverlayInput(el, &st, redraw, props.OnChange)
	redraw()
	return el
}

// Switch builds a Fluent 2 toggle switch using native wenyi.Toggle for hit
// testing, keyboard toggling, focus and accessibility, with a Canvas overlay
// that paints the official 40x20 (32x16 small) track and inset thumb.
func (k *Kit) Switch(parent *wenyi.Element, label string, checked bool, opts ...SwitchOption) *wenyi.Element {
	props := SwitchProps{Label: label, Checked: checked}
	for _, opt := range opts {
		if opt != nil {
			opt.applySwitch(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	return k.buildSwitch(parent, props, k.fontsFor(parent))
}

// Toggle is an alias for Switch using the native control's name.
func (k *Kit) Toggle(parent *wenyi.Element, label string, checked bool, opts ...SwitchOption) *wenyi.Element {
	return k.Switch(parent, label, checked, opts...)
}

func (k *Kit) buildSwitch(parent *wenyi.Element, props SwitchProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.palette
	size := normalizeSize(props.Size)
	trackW, trackH := switchTrackWidthMedium, switchTrackHeightMedium
	hostHeight, gap, topOffset, role := float32(28), float32(18), float32(0), Body1
	if size == SizeSmall {
		trackW, trackH = switchTrackWidthSmall, switchTrackHeightSmall
		hostHeight, gap, topOffset, role = 24, 10, -1, Caption1
	}
	surface := props.Surface
	if surface.A == 0 {
		surface = p.Background1
	}
	base := choiceHostStyle(hostHeight, gap)
	ts := roleStyle(role, p.Foreground1, fonts)
	el := wenyi.NewToggle(parent, props.Label, props.Checked, base, ts)
	_ = el.SetStateStyle(wenyi.StateFocus, base.BorderColor(p.StrokeFocus2))
	if props.Disabled {
		_ = el.SetEnabled(false)
	}

	canvas, _ := wenyi.NewCanvas(el, wenyi.NewStyle().
		Absolute().Left(0).Top(topOffset).
		Width(switchTrackWidthMedium).Height(switchTrackHeightMedium).
		ZIndex(1))
	st := overlayState{enabled: !props.Disabled}
	redraw := func() {
		labelColor := p.Foreground1
		if !st.enabled {
			labelColor = p.ForegroundDisabled
		}
		_ = el.SetTextStyle(roleStyle(role, labelColor, fonts))
		if canvas == nil {
			return
		}
		checked := el.Checked()
		_ = canvas.Update(func(d *wenyi.CanvasDraw) {
			y := float32(0)
			if size == SizeSmall {
				y = 1 // canvas is placed 1px above the content origin
			}
			r := trackH * 0.5
			thumbD := trackH - 2
			radius := thumbD * 0.5
			bg := surface
			border := p.StrokeAccessible
			thumb := p.StrokeAccessible
			drawBorder := true
			if checked {
				bg = p.CompoundBrandBackground
				thumb = p.ForegroundInverted
				border = clearStroke
				drawBorder = false
				if st.enabled {
					if st.pressed {
						bg = p.CompoundBrandBackgroundPressed
					} else if st.hover {
						bg = p.CompoundBrandBackgroundHover
					}
				} else {
					bg = p.BackgroundDisabled
					thumb = p.ForegroundDisabled
				}
			} else if st.enabled {
				if st.pressed {
					border = p.StrokeAccessiblePressed
				} else if st.hover {
					border = p.StrokeAccessibleHover
				}
				thumb = border
			} else {
				border = p.StrokeDisabled
				thumb = p.ForegroundDisabled
			}
			overlayFillRect(d, 0, y, trackW, trackH, r, bg)
			if drawBorder {
				overlayStrokeRect(d, 0.5, y+0.5, trackW-1, trackH-1, r-0.5, 1, border)
			}
			thumbX := float32(1) + radius
			if checked {
				thumbX = trackW - 1 - radius
			}
			overlayFillCircle(d, thumbX, y+trackH*0.5, radius, thumb)
		})
	}
	subscribeOverlayInput(el, &st, redraw, props.OnChange)
	redraw()
	return el
}
