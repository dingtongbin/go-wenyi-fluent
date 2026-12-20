// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"math"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// Canvas overlay primitives. The overlays draw official Fluent 2 accent
// indicators on top of native wenyi controls whose intrinsic indicator colors
// are fixed in the core. The Canvas nodes are raw paint-only children: hit
// testing, focus, keyboard handling and accessibility remain with the native
// parent control.

// overlayMaskBleed is the logical-pixel margin by which a surface mask extends
// beyond the hidden native indicator. Core indicators are painted underneath
// with anti-aliased edges; sharing their exact boundary lets native pixels
// bleed through the partially covered mask edge at fractional device scales.
// Extending the mask keeps every hidden native pixel inside the opaque mask
// interior from 1x through 2x device scale.
const overlayMaskBleed = float32(2)

// newNamedCanvas creates a named paint-only container with the given style and
// a Canvas child filling its content box. The public go-wenyi Canvas type has no
// debug-name setter, so the host container carries the stable tree debug name
// while the Canvas remains a paint-only child with identical geometry.
func newNamedCanvas(parent *wenyi.Element, hostStyle wenyi.Style, debugName string) *wenyi.Canvas {
	host := wenyi.NewContainer(parent, hostStyle)
	if host == nil || !host.Valid() {
		return nil
	}
	setElementDebugName(host, debugName)
	canvas, err := wenyi.NewCanvas(host, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		WidthPercent(100).HeightPercent(100))
	if err != nil || canvas == nil {
		return nil
	}
	return canvas
}

func overlayFillRect(d *wenyi.CanvasDraw, x, y, w, h, rx float32, c wenyi.Color) {
	if w <= 0 || h <= 0 {
		return
	}
	d.BeginPath()
	d.Rect(x, y, w, h, rx, rx)
	d.Fill(c)
}

func overlayStrokeRect(d *wenyi.CanvasDraw, x, y, w, h, rx, width float32, c wenyi.Color) {
	if w <= 0 || h <= 0 || width <= 0 {
		return
	}
	d.BeginPath()
	d.Rect(x, y, w, h, rx, rx)
	d.Stroke(width, c)
}

func overlayFillCircle(d *wenyi.CanvasDraw, cx, cy, r float32, c wenyi.Color) {
	if r <= 0 {
		return
	}
	d.BeginPath()
	d.Circle(cx, cy, r)
	d.Fill(c)
}

func overlayStrokeCircle(d *wenyi.CanvasDraw, cx, cy, r, width float32, c wenyi.Color) {
	if r <= 0 || width <= 0 {
		return
	}
	d.BeginPath()
	d.Circle(cx, cy, r)
	d.Stroke(width, c)
}

// overlayPolyline draws a connected polyline with round joins and caps. The
// public Canvas stroke has butt caps and miter joins, so round vertex discs and
// end caps are filled explicitly.
func overlayPolyline(d *wenyi.CanvasDraw, pts [][2]float32, width float32, c wenyi.Color) {
	if len(pts) == 0 || width <= 0 {
		return
	}
	if len(pts) >= 2 {
		d.BeginPath()
		d.MoveTo(pts[0][0], pts[0][1])
		for _, pt := range pts[1:] {
			d.LineTo(pt[0], pt[1])
		}
		d.Stroke(width, c)
	}
	r := width * 0.5
	for _, pt := range pts {
		overlayFillCircle(d, pt[0], pt[1], r, c)
	}
}

// overlayArc strokes a clockwise circular arc in radians starting at start.
func overlayArc(d *wenyi.CanvasDraw, cx, cy, r, start, sweep, width float32, c wenyi.Color) {
	if sweep <= 0 || r <= 0 || width <= 0 {
		return
	}
	const minStep = 0.12
	segments := int(sweep/minStep) + 1
	if segments < 8 {
		segments = 8
	}
	if segments > 96 {
		segments = 96
	}
	pts := make([][2]float32, 0, segments+1)
	for i := 0; i <= segments; i++ {
		a := start + sweep*float32(i)/float32(segments)
		sin, cos := sinCos(a)
		pts = append(pts, [2]float32{cx + cos*r, cy + sin*r})
	}
	overlayPolyline(d, pts, width, c)
}

// sinCos computes sine and cosine for overlay arc sampling.
func sinCos(a float32) (float32, float32) {
	s, c := math.Sincos(float64(a))
	return float32(s), float32(c)
}

type overlayState struct {
	hover   bool
	pressed bool
	focused bool
	enabled bool
}

// subscribeOverlayInput wires pointer/focus/enabled state callbacks that redraw
// the overlay and keep overlay state in sync with programmatic changes.
func subscribeOverlayInput(el *wenyi.Element, st *overlayState, redraw func(), onToggle func(bool)) {
	_, _ = el.OnHoverChange(func(v bool) { st.hover = v; redraw() })
	_, _ = el.OnPressedChange(func(v bool) { st.pressed = v; redraw() })
	_, _ = el.OnFocusChange(func(v bool) { st.focused = v; redraw() })
	_, _ = el.OnEnabledChange(func(v bool) { st.enabled = v; redraw() })
	_, _ = el.OnToggle(func(v bool) {
		if onToggle != nil {
			onToggle(v)
		}
		redraw()
	})
}

// drawCheckMarkAt renders the Fluent check mark inside an indicator of size s
// whose top-left corner is at (x, y).
func drawCheckMarkAt(d *wenyi.CanvasDraw, x, y, s float32, c wenyi.Color) {
	w := s * 0.105
	pts := [][2]float32{
		{x + s*0.20, y + s*0.52},
		{x + s*0.41, y + s*0.72},
		{x + s*0.80, y + s*0.29},
	}
	overlayPolyline(d, pts, w, c)
}

// drawMixedDashAt renders the indeterminate dash inside an indicator of size s
// whose top-left corner is at (x, y).
func drawMixedDashAt(d *wenyi.CanvasDraw, x, y, s float32, c wenyi.Color) {
	pts := [][2]float32{{x + s*0.27, y + s*0.5}, {x + s*0.73, y + s*0.5}}
	overlayPolyline(d, pts, s*0.125, c)
}
