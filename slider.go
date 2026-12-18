// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi"

// SliderProps configures k.Slider and the registered "<namespace>.slider"
// factory. A zero Max/Min pair defaults to 0..100 with step 1.
type SliderProps struct {
	Value         float64
	Min           float64
	Max           float64
	Step          float64
	Size          Size
	Width         float32
	MinWidth      float32
	Grow          bool
	Disabled      bool
	Surface       wenyi.Color
	OnValueChange func(float64)
}

// SliderOption configures k.Slider.
type SliderOption interface{ applySlider(*SliderProps) }

// Slider builds a Fluent 2 slider using native wenyi.Range for dragging,
// keyboard adjustment, focus and accessibility. When a fixed width is known
// (the default is 240px), a paint-only Canvas overlay renders the official
// 4px rail, brand progress and ringed thumb. Grow sliders without an explicit
// overlay width keep the native range visuals because the public Canvas draw
// API exposes no layout-size query.
func (k *Kit) Slider(parent *wenyi.Element, value float64, opts ...SliderOption) *wenyi.Element {
	props := SliderProps{Value: value}
	for _, opt := range opts {
		if opt != nil {
			opt.applySlider(&props)
		}
	}
	props.Value = value
	return k.buildSlider(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildSlider(parent *wenyi.Element, props SliderProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.palette
	size := normalizeSize(props.Size)
	minV, maxV, step := props.Min, props.Max, props.Step
	if maxV <= minV {
		maxV = minV + 100
	}
	if step <= 0 {
		step = 1
	}
	height, railH, thumbD, innerR := float32(sliderMinHeight), float32(sliderRailMedium), float32(sliderThumbMedium), float32(6)
	if size == SizeSmall {
		height, railH, thumbD, innerR = 24, 2, 16, 5
	}
	width := props.Width
	overlayOK := !props.Grow
	if width <= 0 {
		width = 240
	}
	surface := props.Surface
	if surface.A == 0 {
		surface = p.Background1
	}

	base := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Height(height).
		Padding(0).
		BorderWidth(1).
		BorderColor(clearStroke).
		Radius(RadiusMedium).
		Background(clearStroke).
		FlexShrink(0)
	if props.Grow {
		base = base.FlexGrow(1).FlexShrink(1)
		if props.MinWidth > 0 {
			base = base.MinWidth(props.MinWidth)
		} else {
			base = base.MinWidth(120)
		}
	} else {
		base = base.Width(width)
		if props.MinWidth > 0 {
			base = base.MinWidth(props.MinWidth)
		}
	}
	el := wenyi.NewRange(parent, props.Value, minV, maxV, step, base)
	_ = el.SetStateStyle(wenyi.StateFocus, base.BorderColor(p.StrokeFocus2))
	if props.Disabled {
		_ = el.SetEnabled(false)
	}

	var canvas *wenyi.Canvas
	if overlayOK {
		canvas, _ = wenyi.NewCanvas(el, wenyi.NewStyle().
			Absolute().Left(0).Top(0).
			Width(width-2).Height(height-2).
			ZIndex(1))
	}
	st := overlayState{enabled: !props.Disabled}
	redraw := func() {
		if canvas == nil {
			return
		}
		v := el.FloatValue()
		f := float64(0)
		if maxV > minV {
			f = (v - minV) / (maxV - minV)
			if f < 0 {
				f = 0
			} else if f > 1 {
				f = 1
			}
		}
		f32 := float32(f)
		cw, ch := width-2, height-2
		_ = canvas.Update(func(d *wenyi.CanvasDraw) {
			overlayFillRect(d, 0, 0, cw, ch, 0, surface)
			cy := ch * 0.5
			railX := thumbD * 0.5
			railW := cw - thumbD
			railColor := p.StrokeAccessible
			progColor := p.CompoundBrandBackground
			thumbColor := p.CompoundBrandBackground
			borderColor := p.Stroke1
			ringColor := p.Background1
			if !st.enabled {
				railColor = p.BackgroundDisabled
				progColor = p.ForegroundDisabled
				thumbColor = p.ForegroundDisabled
				borderColor = p.ForegroundDisabled
			} else if st.enabled {
				if st.pressed {
					progColor = p.CompoundBrandBackgroundPressed
					thumbColor = p.CompoundBrandBackgroundPressed
				} else if st.hover {
					progColor = p.CompoundBrandBackgroundHover
					thumbColor = p.CompoundBrandBackgroundHover
				}
			}
			overlayFillRect(d, railX, cy-railH*0.5, railW, railH, railH*0.5, railColor)
			railEnd := railX + railW*f32
			if railEnd > railX+railH*0.5 {
				overlayFillRect(d, railX, cy-railH*0.5, railEnd-railX, railH, railH*0.5, progColor)
			}
			tx := f32 * cw
			if tx < innerR {
				tx = innerR
			}
			if tx > cw-innerR {
				tx = cw - innerR
			}
			tr := thumbD * 0.5
			overlayFillCircle(d, tx, cy, tr, borderColor)
			overlayFillCircle(d, tx, cy, tr-1, ringColor)
			overlayFillCircle(d, tx, cy, innerR, thumbColor)
		})
	}
	_, _ = el.OnValueChange(func(v float64) {
		redraw()
		if props.OnValueChange != nil {
			props.OnValueChange(v)
		}
	})
	_, _ = el.OnEnabledChange(func(v bool) { st.enabled = v; redraw() })
	_, _ = el.OnHoverChange(func(v bool) { st.hover = v; redraw() })
	_, _ = el.OnPressedChange(func(v bool) { st.pressed = v; redraw() })
	_, _ = el.OnFocusChange(func(v bool) { st.focused = v; redraw() })
	redraw()
	return el
}
