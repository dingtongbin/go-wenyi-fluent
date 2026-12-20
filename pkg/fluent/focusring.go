// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

const (
	focusRingOuterWidth float32 = 2
	focusRingInnerWidth float32 = 1
	focusRingZIndex     int32   = 8
)

// winUIFocusRing is a paint-only overlay that draws the Windows 11 WinUI 3
// double focus visual inside a control's border box: a 2px outer ring in
// colorStrokeFocus2 plus a 1px inner ring in colorStrokeFocus1. The public
// wy_style ABI has one border color and no inset shadow, so a single native
// state border cannot render both concentric rings; composing two nested
// absolute containers achieves the official outer/inset treatment without
// touching native hit testing, focus, keyboard handling or layout.
type winUIFocusRing struct {
	el       *wenyi.Element
	outer    *wenyi.Element
	inner    *wenyi.Element
	outerCol wenyi.Color
	innerCol wenyi.Color
	radius   float32
	originX  float32
	originY  float32
	visible  bool
}

// attachWinUIFocusRing installs the double focus ring on a native control.
// originX and originY are the control's content-box origin relative to its
// outer border box (normally -(borderWidth + paddingLeft),
// -(borderWidth + paddingTop)). debugRoot is the owning control's root debug
// name; the two ring layers are named "<debugRoot>.focusring.outer" and
// "<debugRoot>.focusring.inner".
func attachWinUIFocusRing(el *wenyi.Element, outer, inner wenyi.Color, radius, originX, originY float32, debugRoot string) *winUIFocusRing {
	if el == nil || !el.Valid() {
		return nil
	}
	ring := &winUIFocusRing{
		el:       el,
		outerCol: outer,
		innerCol: inner,
		radius:   radius,
		originX:  originX,
		originY:  originY,
	}
	ring.outer = wenyi.NewContainer(el, ring.outerStyle(1, 1))
	if ring.outer == nil || !ring.outer.Valid() {
		return nil
	}
	setElementDebugName(ring.outer, debugChildName(debugRoot, "focusring.outer"))
	_ = ring.outer.SetVisible(false)
	innerRadius := radius - focusRingOuterWidth
	if innerRadius < 0 {
		innerRadius = 0
	}
	ring.inner = wenyi.NewContainer(ring.outer, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Absolute().Left(0).Top(0).
		WidthPercent(100).HeightPercent(100).
		BorderWidth(focusRingInnerWidth).
		BorderColor(inner).
		Radius(innerRadius).
		ZIndex(focusRingZIndex+1))
	setElementDebugName(ring.inner, debugChildName(debugRoot, "focusring.inner"))
	_, _ = el.OnFocusChange(func(bool) { ring.sync() })
	// Refresh the overlay extents after layout-affecting interactions while
	// focused (for example a Grow button whose parent resized).
	_, _ = el.OnHoverChange(func(bool) {
		if ring.visible {
			ring.refresh()
		}
	})
	// Pointer activation switches core focus modality to focus-visible=false
	// before the pressed event fires, so re-evaluate on both edges to hide a
	// keyboard ring on click and preserve it for keyboard activation.
	_, _ = el.OnPressedChange(func(bool) { ring.sync() })
	ring.sync()
	return ring
}

func (r *winUIFocusRing) outerStyle(width, height float32) wenyi.Style {
	return wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Absolute().Left(r.originX).Top(r.originY).
		Width(width).Height(height).
		BorderWidth(focusRingOuterWidth).
		BorderColor(r.outerCol).
		Radius(r.radius).
		ZIndex(focusRingZIndex)
}

// sync reconciles the overlay with the core's logical-focus and
// focus-visible state. Mouse clicks logically focus controls but must not
// paint the keyboard focus ring; keyboard/programmatic focus sets both bits.
func (r *winUIFocusRing) sync() {
	if r == nil || r.el == nil || !r.el.Valid() || r.outer == nil || !r.outer.Valid() {
		return
	}
	info, err := r.el.Info()
	if err != nil || info.State&wenyi.ComponentStateFocused == 0 ||
		info.State&wenyi.ComponentStateFocusVisible == 0 {
		r.hide()
		return
	}
	r.refresh()
}

func (r *winUIFocusRing) hide() {
	if r == nil || !r.visible {
		return
	}
	_ = r.outer.SetVisible(false)
	r.visible = false
}

func (r *winUIFocusRing) refresh() {
	if r == nil || r.el == nil || !r.el.Valid() || r.outer == nil || !r.outer.Valid() {
		return
	}
	rect, err := r.el.Layout()
	if err != nil || rect.W <= 0 || rect.H <= 0 {
		r.hide()
		return
	}
	if err := r.outer.SetStyle(r.outerStyle(rect.W, rect.H)); err != nil {
		r.hide()
		return
	}
	if err := r.outer.SetVisible(true); err != nil {
		return
	}
	r.visible = true
}
