// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"math"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// drawIconVector renders an original bundled/custom vector icon into a Canvas
// draw command in the requested pixel size and color. The 24x24 view box is
// scaled uniformly; at small sizes coordinates and stroke widths are snapped to
// half/whole pixel steps for crisp 16px output and vertex blobs are omitted.
func drawIconVector(d *wenyi.CanvasDraw, vector IconVector, size float32, color wenyi.Color) {
	if d == nil || size <= 0 {
		return
	}
	scale := size / 24
	snap := size <= 20
	snapCoord := func(v float32) float32 {
		if !snap {
			return v
		}
		return float32(math.Round(float64(v*2))) / 2
	}
	for _, path := range vector.Paths {
		if len(path.Points) < 4 {
			continue
		}
		d.BeginPath()
		d.MoveTo(snapCoord(path.Points[0]*scale), snapCoord(path.Points[1]*scale))
		for i := 2; i+1 < len(path.Points); i += 2 {
			d.LineTo(snapCoord(path.Points[i]*scale), snapCoord(path.Points[i+1]*scale))
		}
		if path.Closed {
			d.ClosePath()
		}
		if path.Fill {
			d.Fill(color)
			continue
		}
		width := path.StrokeWidth
		if width <= 0 {
			width = 2
		}
		stroke := width * scale
		if size <= 16 {
			stroke = float32(math.Round(float64(stroke)))
		} else if size <= 20 {
			stroke = float32(math.Round(float64(stroke*2))) / 2
		}
		if stroke < 1 {
			stroke = 1
		}
		d.Stroke(stroke, color)
		// The public CanvasDraw stroke API has no cap/join selector. At normal
		// icon sizes draw round vertex discs so open endpoints and joins stay
		// rounded; 16px keeps the crisp snapped geometry without blobs.
		if size > 16 {
			radius := stroke * 0.5
			for i := 0; i+1 < len(path.Points); i += 2 {
				d.BeginPath()
				d.Circle(snapCoord(path.Points[i]*scale), snapCoord(path.Points[i+1]*scale), radius)
				d.Fill(color)
			}
		}
	}
}

// iconElement is a kit-created icon node: either a native Text glyph (system
// icon font or deterministic symbol fallback) or a paint-only Canvas wrapper
// rendering bundled/custom vector geometry.
type iconElement struct {
	el         *wenyi.Element
	canvas     *wenyi.Canvas
	resolved   resolvedIcon
	size       float32
	lineHeight float32
	color      wenyi.Color
}

// newIconElement creates an icon node with the requested box and typography
// metrics. Vector icons are hosted in a named wrapper container (the public
// Canvas type has no debug-name setter) sized to the icon width and line box
// height and centered on the icon box; text icons keep the native Text node.
func (k *Kit) newIconElement(parent *wenyi.Element, icon string, variant IconVariant, size, lineHeight float32, color wenyi.Color, style wenyi.Style, fonts *runtimeFonts, debugName string) *iconElement {
	if size <= 0 {
		size = 16
	}
	if lineHeight <= 0 {
		lineHeight = size
	}
	resolved := k.resolveIconVariant(icon, variant, fonts)
	if resolved.UseVector {
		wrapStyle := style.
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Width(size).
			Height(lineHeight).
			FlexShrink(0)
		wrapper := wenyi.NewContainer(parent, wrapStyle)
		setElementDebugName(wrapper, debugName)
		node := &iconElement{el: wrapper, resolved: resolved, size: size, lineHeight: lineHeight, color: color}
		if wrapper == nil || !wrapper.Valid() {
			return node
		}
		canvas, err := wenyi.NewCanvas(wrapper, wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Width(size).Height(size))
		if err == nil && canvas != nil {
			node.canvas = canvas
			_ = canvas.Update(func(d *wenyi.CanvasDraw) {
				drawIconVector(d, resolved.Vector, size, color)
			})
		}
		return node
	}
	ts := wenyi.NewTextStyle().
		Font(resolved.Font).
		Size(size).
		LineHeight(lineHeight).
		Color(color).
		Align(wenyi.TextAlignCenter)
	el := wenyi.NewText(parent, resolved.Text, style, ts)
	setElementDebugName(el, debugName)
	return &iconElement{el: el, resolved: resolved, size: size, lineHeight: lineHeight, color: color}
}

// Element returns the root element of the icon node.
func (n *iconElement) Element() *wenyi.Element {
	if n == nil {
		return nil
	}
	return n.el
}

// SetColor updates the icon color without changing layout. Vector icons redraw
// their Canvas; text icons update the native text style.
func (n *iconElement) SetColor(color wenyi.Color) {
	if n == nil || n.el == nil || !n.el.Valid() || n.color == color {
		return
	}
	n.color = color
	if n.canvas != nil {
		_ = n.canvas.Update(func(d *wenyi.CanvasDraw) {
			drawIconVector(d, n.resolved.Vector, n.size, color)
		})
		return
	}
	_ = n.el.SetTextStyle(wenyi.NewTextStyle().
		Font(n.resolved.Font).
		Size(n.size).
		LineHeight(n.lineHeight).
		Color(color).
		Align(wenyi.TextAlignCenter))
}
