// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi"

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
	OnValueChange func(float64)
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
// events; absolute Container children paint the exact Fluent track and tone
// fill (or the indeterminate brand segment) above the neutral core fill.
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

// buildProgressBar is shared by k.ProgressBar and the registry factory.
func (k *Kit) buildProgressBar(parent *wenyi.Element, props ProgressBarProps) *wenyi.Element {
	p := k.design.Palette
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

	base := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Background(p.Background6).
		Radius(metrics.Radius).
		Overflow(wenyi.OverflowHidden).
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

	if props.Indeterminate {
		// Opaque mask over the native track/fill followed by the brand
		// indeterminate segment. The native component still owns animation
		// ticks; the segment is a deterministic static phase because the
		// public API exposes no tick event for ProgressBar.
		maskStyle := wenyi.NewStyle().
			Absolute().Left(0).Top(0).
			WidthPercent(100).HeightPercent(100).
			Background(p.Background6).
			Radius(metrics.Radius).
			ZIndex(1)
		_ = wenyi.NewContainer(el, maskStyle)
		segStyle := wenyi.NewStyle().
			Absolute().Left(0).Bottom(0).
			Background(fillColor).
			Radius(metrics.Radius).
			ZIndex(2)
		if props.Vertical {
			segStyle = segStyle.WidthPercent(100).HeightPercent(metrics.IndeterminateVerticalFraction * 100)
		} else {
			segStyle = segStyle.Top(0).WidthPercent(metrics.IndeterminateFraction * 100).HeightPercent(100)
		}
		_ = wenyi.NewContainer(el, segStyle)
		_ = el.SetIndeterminate(true)
		return el
	}

	// Determinate accent fill. Percentage sizing keeps the bar responsive to
	// any parent width without needing a Canvas size query.
	fillBase := wenyi.NewStyle().
		Absolute().Left(0).Background(fillColor).
		Radius(metrics.Radius).
		ZIndex(1)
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
	return el
}
