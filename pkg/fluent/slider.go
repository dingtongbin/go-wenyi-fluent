// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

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
	// DebugName overrides the component root debug name.
	DebugName string
}

// SliderOption configures k.Slider.
type SliderOption interface{ applySlider(*SliderProps) }

// Slider builds a WinUI 3 / Fluent 2 slider using native wenyi.Range for
// dragging, keyboard adjustment, focus and accessibility. Geometry comes from
// the Design SliderMetrics (24/32/40 heights, 16/20/24 thumbs, 2/4/4 rails).
// For explicit widths (default from SliderMetrics) a paint-only Canvas overlay
// renders the aligned rail, brand progress ending exactly at the thumb center,
// and the ringed thumb. Grow sliders without an explicit overlay width keep the
// native range visuals because the public Canvas API exposes no layout size.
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
	p := k.design.Palette
	debugRoot := componentDebugName(k, "slider", props.DebugName)
	size := normalizeSize(props.Size)
	metrics := k.design.Metrics.Slider
	sz := metrics.For(size)
	focusRing := k.design.Metrics.FocusRingWidth
	minV, maxV, step := props.Min, props.Max, props.Step
	if maxV <= minV {
		maxV = minV + 100
	}
	if step <= 0 {
		step = 1
	}
	width := props.Width
	overlayOK := !props.Grow
	if width <= 0 {
		width = metrics.DefaultWidth
	}
	surface := props.Surface
	if surface.A == 0 {
		surface = p.Background1
	}

	base := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Height(sz.Height).
		Padding(0).
		BorderWidth(focusRing).
		BorderColor(clearStroke).
		Radius(metrics.Radius).
		Background(clearStroke).
		FlexShrink(0)
	if props.Grow {
		base = base.FlexGrow(1).FlexShrink(1)
		if props.MinWidth > 0 {
			base = base.MinWidth(props.MinWidth)
		} else {
			base = base.MinWidth(metrics.MinWidth)
		}
	} else {
		base = base.Width(width)
		if props.MinWidth > 0 {
			base = base.MinWidth(props.MinWidth)
		}
	}
	el := wenyi.NewRange(parent, props.Value, minV, maxV, step, base)
	setElementDebugName(el, debugRoot)
	_ = el.SetStateStyle(wenyi.StateFocus, base.BorderColor(p.StrokeFocus2))
	attachWinUIFocusRing(el, p.StrokeFocus2, p.StrokeFocus1, metrics.Radius, -focusRing, -focusRing, debugRoot)
	_ = el.SetDisabledStyle(base)
	if props.Disabled {
		_ = el.SetEnabled(false)
	}

	cw := width - 2*focusRing
	ch := sz.Height - 2*focusRing
	maskW := cw + 2*focusRing
	maskH := ch + 2*focusRing
	var canvas *wenyi.Canvas
	if overlayOK && cw > 0 && ch > 0 {
		// Cover the full host border box so the native track and thumb stay at
		// least one logical pixel inside the opaque surface mask.
		canvas = newNamedCanvas(el, wenyi.NewStyle().
			Absolute().Left(-focusRing).Top(-focusRing).
			Width(maskW).Height(maskH).
			ZIndex(1), debugChildName(debugRoot, "overlay"))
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
		frac := float32(f)
		_ = canvas.Update(func(d *wenyi.CanvasDraw) {
			overlayFillRect(d, 0, 0, maskW, maskH, 0, surface)
			cy := focusRing + ch*0.5
			thumbRadius := sz.Thumb * 0.5
			railX := focusRing + thumbRadius
			railW := cw - sz.Thumb
			if railW < 0 {
				railW = 0
			}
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
			} else if st.pressed {
				progColor = p.CompoundBrandBackgroundPressed
				thumbColor = p.CompoundBrandBackgroundPressed
			} else if st.hover {
				progColor = p.CompoundBrandBackgroundHover
				thumbColor = p.CompoundBrandBackgroundHover
			}
			railRadius := sz.Rail * 0.5
			overlayFillRect(d, railX, cy-railRadius, railW, sz.Rail, railRadius, railColor)
			// The thumb center travels the full rail length; progress ends at
			// that exact center so the brand fill never leads or lags the thumb.
			tx := railX + frac*railW
			if fillW := tx - railX; fillW > 0 {
				r := railRadius
				if fillW*0.5 < r {
					r = fillW * 0.5
				}
				overlayFillRect(d, railX, cy-railRadius, fillW, sz.Rail, r, progColor)
			}
			overlayFillCircle(d, tx, cy, thumbRadius, borderColor)
			overlayFillCircle(d, tx, cy, thumbRadius-1, ringColor)
			overlayFillCircle(d, tx, cy, sz.InnerRadius, thumbColor)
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
