// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"math"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// ProgressBarProps configures k.ProgressBar and the registered
// "<namespace>.progressbar" factory. Progress is a 0..1 fraction matching the
// native WY_PROP_PROGRESS property.
type ProgressBarProps struct {
	Progress      float64
	Vertical      bool
	Indeterminate bool
	Tone          ProgressTone
	Thickness     ProgressThickness
	Width         float32
	MinWidth      float32
	Height        float32
	MinHeight     float32
	Grow          bool
	Surface       wenyi.Color
	OnValueChange func(float64)
	// DebugName overrides the component root debug name.
	DebugName string
}

// ProgressBarOption configures k.ProgressBar.
type ProgressBarOption interface{ applyProgressBar(*ProgressBarProps) }

func clamp01(v float64) float64 {
	if v != v { // NaN
		return 0
	}
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// ProgressBar builds a WinUI 3 / Fluent 2 progress bar on native
// wenyi.ProgressBar. Thickness (2/4px), radius, indeterminate fractions and
// vertical default extent come from the Design ProgressMetrics. The native
// component supplies accessibility progress semantics and value-changed
// events; paint-only child layers draw an opaque surface bleed that fully
// covers the neutral core fill, the rounded Fluent track and the tone fill
// (or indeterminate brand segment) above it.
func (k *Kit) ProgressBar(parent *wenyi.Element, progress float64, opts ...ProgressBarOption) *wenyi.Element {
	props := ProgressBarProps{Progress: progress}
	for _, opt := range opts {
		if opt != nil {
			opt.applyProgressBar(&props)
		}
	}
	props.Progress = progress
	return k.buildProgressBar(parent, props)
}

// progressIndeterminatePeriod is the WinUI 3-style travel cycle of the
// indeterminate segment, matching the native core's 1200ms indeterminate tick.
const progressIndeterminatePeriod = 1.2

// buildProgressBar is shared by k.ProgressBar, the registry factory and the
// runtime definition. It returns the optional coarse ticker used by the
// runtime layer to advance the indeterminate segment; the direct scene API
// keeps the static start phase because it has no frame/tick owner.
func (k *Kit) buildProgressBar(parent *wenyi.Element, props ProgressBarProps) *wenyi.Element {
	el, _ := k.buildProgressBarTicked(parent, props)
	return el
}

func (k *Kit) buildProgressBarTicked(parent *wenyi.Element, props ProgressBarProps) (*wenyi.Element, func(float64)) {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "progressbar", props.DebugName)
	metrics := k.design.Metrics.Progress
	thickness := metrics.ThicknessMedium
	if props.Thickness == ProgressThicknessLarge {
		thickness = metrics.ThicknessLarge
	}
	tone := props.Tone
	if tone == "" {
		tone = ProgressBrand
	}
	fillColor := progressFillColor(p, tone)
	surface := props.Surface
	if surface.A == 0 {
		surface = p.Background1
	}

	// The host is layout and semantics only: it paints no background and does
	// not clip children so the opaque surface bleed can extend past the bar
	// bounds to cover the native fill's anti-aliased boundary at fractional
	// device scales. The track and fill layers paint the rounded Fluent shape.
	base := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		FlexShrink(0)
	if props.Vertical {
		base = base.Width(thickness).Height(metrics.VerticalDefaultHeight)
		if props.Width > 0 {
			base = base.Width(props.Width)
		}
		if props.Height > 0 {
			base = base.Height(props.Height)
		}
		if props.MinHeight > 0 {
			base = base.MinHeight(props.MinHeight)
		}
	} else {
		base = base.Height(thickness)
		if props.Height > 0 {
			base = base.Height(props.Height)
		}
		if props.MinHeight > 0 {
			base = base.MinHeight(props.MinHeight)
		}
		if props.Width > 0 {
			base = base.Width(props.Width)
		} else if !props.Grow {
			base = base.WidthPercent(100)
		}
	}
	if props.MinWidth > 0 {
		base = base.MinWidth(props.MinWidth)
	}
	if props.Grow {
		base = base.FlexGrow(1).FlexShrink(1)
	}
	el := wenyi.NewProgressBar(parent, clamp01(props.Progress), props.Vertical, base)
	setElementDebugName(el, debugRoot)

	// Layer 1: opaque surface bleed covering the native neutral track/fill
	// (including its anti-aliased edges) with the declared backdrop color.
	bleedStyle := wenyi.NewStyle().
		Absolute().
		Left(-overlayMaskBleed).Top(-overlayMaskBleed).
		Right(-overlayMaskBleed).Bottom(-overlayMaskBleed).
		Background(surface).
		ZIndex(1)
	bleed := wenyi.NewContainer(el, bleedStyle)
	setElementDebugName(bleed, debugChildName(debugRoot, "bleed"))
	// Layer 2: opaque rounded Fluent track above the surface bleed.
	trackStyle := wenyi.NewStyle().
		Absolute().Left(0).Top(0).
		WidthPercent(100).HeightPercent(100).
		Background(p.Background6).
		Radius(metrics.Radius).
		ZIndex(2)
	track := wenyi.NewContainer(el, trackStyle)
	setElementDebugName(track, debugChildName(debugRoot, "track"))

	if props.Indeterminate {
		// Layer 3: brand indeterminate segment above the opaque track. The
		// public ProgressBar contract exposes no tick event, so the runtime
		// layer advances the segment through the coarse ticker returned below
		// (rc.Tick / OnFrame) using a paint-only translate; the static scene
		// API keeps the start phase.
		fraction := metrics.IndeterminateFraction
		segBase := wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Absolute().Left(0).Top(0).
			Background(fillColor).
			Radius(metrics.Radius).
			ZIndex(3)
		if props.Vertical {
			fraction = metrics.IndeterminateVerticalFraction
			segBase = segBase.WidthPercent(100).HeightPercent(fraction * 100)
		} else {
			segBase = segBase.WidthPercent(fraction * 100).HeightPercent(100)
		}
		seg := wenyi.NewContainer(el, segBase)
		setElementDebugName(seg, debugChildName(debugRoot, "segment"))
		_ = el.SetIndeterminate(true)
		phase := float64(0)
		tick := func(seconds float64) {
			if seconds <= 0 || seg == nil || !seg.Valid() {
				return
			}
			phase += seconds / progressIndeterminatePeriod
			phase -= math.Floor(phase)
			rect, err := el.Layout()
			if err != nil || rect.W <= 0 || rect.H <= 0 {
				return
			}
			var dx, dy float32
			if props.Vertical {
				dy = float32(phase) * rect.H * (1 - fraction)
			} else {
				dx = float32(phase) * rect.W * (1 - fraction)
			}
			_ = seg.SetStyle(segBase.Translate(dx, dy))
		}
		return el, tick
	}

	// Layer 3: determinate accent fill above the opaque track. Percentage
	// sizing keeps the bar responsive to any parent width without needing a
	// Canvas size query.
	fillBase := wenyi.NewStyle().
		Absolute().Left(0).Background(fillColor).
		Radius(metrics.Radius).
		ZIndex(3)
	if props.Vertical {
		// The native vertical bar's flex column justifies its fill to the
		// bottom, so the accent overlay grows upward from the same edge.
		fillBase = fillBase.Bottom(0)
	} else {
		fillBase = fillBase.Top(0)
	}
	// The initial fill is created once; later updates replace its style so the
	// bar keeps a single fill child.
	var fill *wenyi.Element
	if props.Vertical {
		fill = wenyi.NewContainer(el, fillBase.WidthPercent(100).HeightPercent(float32(clamp01(props.Progress)*100)))
	} else {
		fill = wenyi.NewContainer(el, fillBase.WidthPercent(float32(clamp01(props.Progress)*100)).HeightPercent(100))
	}
	setElementDebugName(fill, debugChildName(debugRoot, "fill"))
	_, _ = el.OnValueChange(func(v float64) {
		pct := float32(clamp01(v) * 100)
		if props.Vertical {
			_ = fill.SetStyle(fillBase.WidthPercent(100).HeightPercent(pct))
		} else {
			_ = fill.SetStyle(fillBase.WidthPercent(pct).HeightPercent(100))
		}
		if props.OnValueChange != nil {
			props.OnValueChange(v)
		}
	})
	return el, nil
}
