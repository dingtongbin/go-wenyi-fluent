// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"math"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// SpinnerProps configures k.Spinner and the registered "<namespace>.spinner"
// factory. Size is the pixel extent (official Fluent spinner sizes: 16, 20, 24,
// 28, 32, 36, 40, 44); zero selects 32 (medium).
type SpinnerProps struct {
	Size     float32
	Inverted bool
	Surface  wenyi.Color
	sizeName Size
	// DebugName overrides the component root debug name.
	DebugName string
}

// SpinnerOption configures k.Spinner. SpinnerSize constants and SizeSmall,
// SizeMedium, SizeLarge all implement it.
type SpinnerOption interface{ applySpinner(*SpinnerProps) }

// Spinner builds a Fluent 2 ring spinner on native wenyi.Spinner. The native
// component supplies the tick-driven progress events; a paint-only Canvas
// overlay draws the rotating brand arc over the lighter BrandStroke2Contrast
// ring with stroke widths from the Design SpinnerMetrics. Call el.Tick(dt) to
// advance rotation.
func (k *Kit) Spinner(parent *wenyi.Element, opts ...SpinnerOption) *wenyi.Element {
	props := SpinnerProps{}
	for _, opt := range opts {
		if opt != nil {
			opt.applySpinner(&props)
		}
	}
	return k.buildSpinner(parent, props)
}

func (k *Kit) buildSpinner(parent *wenyi.Element, props SpinnerProps) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "spinner", props.DebugName)
	metrics := k.design.Metrics.Spinner
	size := props.Size
	if size <= 0 {
		switch props.sizeName {
		case SizeSmall:
			size = spinnerSmall
		case SizeLarge:
			size = spinnerLarge
		default:
			size = metrics.DefaultSize
		}
	}
	if size < metrics.MinSize {
		size = metrics.MinSize
	}
	if size > metrics.MaxSize {
		size = metrics.MaxSize
	}
	base := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Width(size).Height(size).
		Padding(0).
		FlexShrink(0)
	el := wenyi.NewSpinner(parent, size, base)
	setElementDebugName(el, debugRoot)

	trackColor := p.BrandStroke2Contrast
	arcColor := p.BrandStroke1
	surface := props.Surface
	if props.Inverted {
		trackColor = p.StrokeAlpha2
		arcColor = p.StrokeOnBrand2
		if surface.A == 0 {
			surface = p.BrandBackground
		}
	} else if surface.A == 0 {
		surface = p.Background1
	}
	stroke := metrics.StrokeMedium
	switch {
	case size <= metrics.SizeMediumLimit:
		stroke = metrics.StrokeSmall
	case size <= metrics.SizeLargeLimit:
		stroke = metrics.StrokeMedium
	default:
		stroke = metrics.StrokeLarge
	}

	maskSize := size + 2*overlayMaskBleed
	canvas := newNamedCanvas(el, wenyi.NewStyle().
		Absolute().Left(-overlayMaskBleed).Top(-overlayMaskBleed).
		Width(maskSize).Height(maskSize).
		ZIndex(1), debugChildName(debugRoot, "overlay"))
	phase := float64(0)
	sweep := float32(metrics.SweepDegrees * math.Pi / 180)
	redraw := func() {
		if canvas == nil {
			return
		}
		start := float32(phase*2*math.Pi) - math.Pi/2
		c := overlayMaskBleed + size*0.5
		r := size*0.5 - stroke*0.5 - 0.5
		_ = canvas.Update(func(d *wenyi.CanvasDraw) {
			overlayFillRect(d, 0, 0, maskSize, maskSize, 0, surface)
			overlayStrokeCircle(d, c, c, r, stroke, trackColor)
			overlayArc(d, c, c, r, start, sweep, stroke, arcColor)
		})
	}
	_, _ = el.OnValueChange(func(v float64) {
		phase = v
		redraw()
	})
	redraw()
	return el
}
