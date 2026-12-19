// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi"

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
	focused  bool
	visible  bool
}

// attachWinUIFocusRing installs the double focus ring on a native control.
// originX and originY are the control's content-box origin relative to its
// outer border box (normally -(borderWidth + paddingLeft),
// -(borderWidth + paddingTop)).
func attachWinUIFocusRing(el *wenyi.Element, outer, inner wenyi.Color, radius, originX, originY float32) *winUIFocusRing {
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
	_, _ = el.OnFocusChange(func(focused bool) { ring.setFocused(focused) })
	// Refresh the overlay extents after layout-affecting interactions while
	// focused (for example a Grow button whose parent resized).
	_, _ = el.OnHoverChange(func(bool) {
		if ring.focused {
			ring.refresh()
		}
	})
	_, _ = el.OnPressedChange(func(pressed bool) {
		if ring.focused && !pressed {
			ring.refresh()
		}
	})
	if el.Focused() {
		ring.setFocused(true)
	}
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

func (r *winUIFocusRing) setFocused(focused bool) {
	if r == nil {
		return
	}
	r.focused = focused
	if !focused {
		if r.visible {
			_ = r.outer.SetVisible(false)
			r.visible = false
		}
		return
	}
	r.refresh()
}

func (r *winUIFocusRing) refresh() {
	if r == nil || !r.focused || r.el == nil || !r.el.Valid() || r.outer == nil || !r.outer.Valid() {
		return
	}
	rect, err := r.el.Layout()
	if err != nil || rect.W <= 0 || rect.H <= 0 {
		return
	}
	if err := r.outer.SetStyle(r.outerStyle(rect.W, rect.H)); err != nil {
		return
	}
	_ = r.outer.SetVisible(true)
	r.visible = true
}
