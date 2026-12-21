// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"errors"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// ScrollbarMetrics defines the Fluent scrollbar indicator thickness and corner
// radius used by ScrollArea, ScrollBar and the kit-owned scrolling surfaces.
type ScrollbarMetrics struct {
	Thickness float32
	Radius    float32
}

// ScrollbarColors holds the explicit per-palette Fluent scrollbar tokens:
// track, thumb, hover thumb and pressed thumb.
type ScrollbarColors struct {
	Track        wenyi.Color
	Thumb        wenyi.Color
	ThumbHover   wenyi.Color
	ThumbPressed wenyi.Color
}

// ScrollbarColors returns the explicit Fluent scrollbar token recipe for this
// palette. It maps official palette values without ambient state: the track is
// the neutral Background3 surface, the thumb uses colorScrollbarOverlay, and
// the hover/pressed thumb states use the accessible neutral stroke tokens.
func (p Palette) ScrollbarColors() ScrollbarColors {
	return ScrollbarColors{
		Track:        p.Background3,
		Thumb:        p.ScrollbarOverlay,
		ThumbHover:   p.StrokeAccessibleHover,
		ThumbPressed: p.StrokeAccessiblePressed,
	}
}

type scrollbarStyleSpec struct {
	colors       ScrollbarColors
	thickness    float32
	radius       float32
	thicknessSet bool
	radiusSet    bool
}

func (k *Kit) scrollbarSpec() scrollbarStyleSpec {
	m := k.design.Metrics.Scrollbar
	if m.Thickness <= 0 {
		m.Thickness = 12
	}
	if m.Radius <= 0 {
		m.Radius = m.Thickness / 2
	}
	return scrollbarStyleSpec{
		colors:       k.design.Palette.ScrollbarColors(),
		thickness:    m.Thickness,
		radius:       m.Radius,
		thicknessSet: true,
		radiusSet:    true,
	}
}

func (k *Kit) scrollbarSpecWithOverrides(track, thumb, hover, pressed wenyi.Color, thickness, radius float32, radiusSet bool) scrollbarStyleSpec {
	spec := k.scrollbarSpec()
	if track != (wenyi.Color{}) {
		spec.colors.Track = track
	}
	if thumb != (wenyi.Color{}) {
		spec.colors.Thumb = thumb
	}
	if hover != (wenyi.Color{}) {
		spec.colors.ThumbHover = hover
	}
	if pressed != (wenyi.Color{}) {
		spec.colors.ThumbPressed = pressed
	}
	if thickness > 0 {
		spec.thickness = thickness
		spec.thicknessSet = true
	}
	if radiusSet {
		spec.radius = radius
		spec.radiusSet = true
	} else if radius > 0 {
		spec.radius = radius
		spec.radiusSet = true
	}
	return spec
}

func applyScrollbarStyle(el *wenyi.Element, spec scrollbarStyleSpec, setThickness bool) error {
	if el == nil || !el.Valid() {
		return errors.New("fluent: scrollbar style requires a valid ScrollArea or ScrollBar element")
	}
	if setThickness && spec.thicknessSet {
		if err := el.SetThickness(spec.thickness); err != nil {
			return err
		}
	}
	if err := el.SetScrollbarTrackColor(spec.colors.Track); err != nil {
		return err
	}
	if err := el.SetScrollbarThumbColor(spec.colors.Thumb); err != nil {
		return err
	}
	if err := el.SetScrollbarThumbHoverColor(spec.colors.ThumbHover); err != nil {
		return err
	}
	if err := el.SetScrollbarThumbPressedColor(spec.colors.ThumbPressed); err != nil {
		return err
	}
	if spec.radiusSet {
		if err := el.SetScrollbarRadius(spec.radius); err != nil {
			return err
		}
	}
	return nil
}

// ApplyScrollbarStyle applies the Kit's explicit Fluent scrollbar colors,
// thickness and radius to a raw wenyi ScrollArea or ScrollBar element. It is
// intended for callers composing raw wenyi scrolling surfaces inside a Kit
// layout; Kit.ScrollArea and Kit.ScrollBar already apply the same recipe.
func (k *Kit) ApplyScrollbarStyle(el *wenyi.Element) error {
	if k == nil {
		return errors.New("fluent: nil kit")
	}
	return applyScrollbarStyle(el, k.scrollbarSpec(), true)
}

// ScrollAreaProps configures k.ScrollArea and the registered
// "<namespace>.scrollarea" factory. Horizontal switches the native scrolling
// axis from vertical (default) to horizontal; explicit colors, thickness and
// radius override the per-Kit Design defaults.
type ScrollAreaProps struct {
	Horizontal        bool
	Height            float32
	Width             float32
	Grow              bool
	Content           func(*wenyi.Element)
	TrackColor        wenyi.Color
	ThumbColor        wenyi.Color
	ThumbHoverColor   wenyi.Color
	ThumbPressedColor wenyi.Color
	Thickness         float32
	Radius            float32
	radiusSet         bool
	DebugName         string
}

// ScrollAreaOption configures k.ScrollArea.
type ScrollAreaOption interface{ applyScrollArea(*ScrollAreaProps) }

// ScrollArea builds a native wenyi ScrollArea styled with the Kit's explicit
// Fluent scrollbar recipe (track/thumb/hover/pressed colors, thickness and
// radius from Design.Metrics.Scrollbar). It returns the native *wenyi.Element
// so callers can use the public ScrollArea APIs (ScrollBy, ScrollTo, Offset,
// ContentExtent, ViewportExtent, OnScrolled, ...).
func (k *Kit) ScrollArea(parent *wenyi.Element, opts ...ScrollAreaOption) *wenyi.Element {
	props := ScrollAreaProps{}
	for _, opt := range opts {
		if opt != nil {
			opt.applyScrollArea(&props)
		}
	}
	style := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		FlexShrink(0)
	if props.Width > 0 {
		style = style.Width(props.Width)
	}
	if props.Height > 0 {
		style = style.Height(props.Height)
	}
	if props.Grow {
		style = style.FlexGrow(1).FlexShrink(1)
	}
	el := wenyi.NewScrollArea(parent, props.Height, !props.Horizontal, style)
	debugRoot := componentDebugName(k, "scrollarea", props.DebugName)
	setElementDebugName(el, debugRoot)
	spec := k.scrollbarSpecWithOverrides(props.TrackColor, props.ThumbColor,
		props.ThumbHoverColor, props.ThumbPressedColor, props.Thickness, props.Radius, props.radiusSet)
	_ = applyScrollbarStyle(el, spec, true)
	if props.Content != nil {
		props.Content(el)
	}
	return el
}

// ScrollBarProps configures k.ScrollBar and the registered
// "<namespace>.scrollbar" factory. Vertical is the default orientation;
// Horizontal switches to a horizontal bar.
type ScrollBarProps struct {
	Horizontal        bool
	Value             float64
	Min               float64
	Max               float64
	Thickness         float32
	Grow              bool
	TrackColor        wenyi.Color
	ThumbColor        wenyi.Color
	ThumbHoverColor   wenyi.Color
	ThumbPressedColor wenyi.Color
	Radius            float32
	radiusSet         bool
	OnValueChange     func(float64)
	DebugName         string
}

// ScrollBarOption configures k.ScrollBar.
type ScrollBarOption interface{ applyScrollBar(*ScrollBarProps) }

// ScrollBar builds a standalone native wenyi ScrollBar styled with the same
// explicit Fluent scrollbar recipe used by ScrollArea and kit-owned scrolling
// surfaces.
func (k *Kit) ScrollBar(parent *wenyi.Element, opts ...ScrollBarOption) *wenyi.Element {
	props := ScrollBarProps{Min: 0, Max: 1}
	for _, opt := range opts {
		if opt != nil {
			opt.applyScrollBar(&props)
		}
	}
	if props.Max <= props.Min {
		props.Max = props.Min + 1
	}
	spec := k.scrollbarSpecWithOverrides(props.TrackColor, props.ThumbColor,
		props.ThumbHoverColor, props.ThumbPressedColor, props.Thickness, props.Radius, props.radiusSet)
	thickness := spec.thickness
	style := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		FlexShrink(0)
	if props.Grow {
		style = style.FlexGrow(1).FlexShrink(1)
	}
	el := wenyi.NewScrollBar(parent, !props.Horizontal, props.Value, props.Min, props.Max, thickness, style)
	debugRoot := componentDebugName(k, "scrollbar", props.DebugName)
	setElementDebugName(el, debugRoot)
	_ = applyScrollbarStyle(el, spec, false)
	if props.OnValueChange != nil {
		_, _ = el.OnValueChange(props.OnValueChange)
	}
	return el
}

type scrollAreaHorizontalOption bool

func (o scrollAreaHorizontalOption) applyScrollArea(p *ScrollAreaProps) { p.Horizontal = bool(o) }

// ScrollAreaHorizontal selects the horizontal scrolling axis (default is
// vertical).
func ScrollAreaHorizontal(v bool) scrollAreaHorizontalOption {
	return scrollAreaHorizontalOption(v)
}

type scrollAreaHeightOption float32

func (o scrollAreaHeightOption) applyScrollArea(p *ScrollAreaProps) { p.Height = float32(o) }

// ScrollAreaHeight sets an explicit ScrollArea height in pixels.
func ScrollAreaHeight(px float32) scrollAreaHeightOption { return scrollAreaHeightOption(px) }

type scrollAreaWidthOption float32

func (o scrollAreaWidthOption) applyScrollArea(p *ScrollAreaProps) { p.Width = float32(o) }

// ScrollAreaWidth sets an explicit ScrollArea width in pixels.
func ScrollAreaWidth(px float32) scrollAreaWidthOption { return scrollAreaWidthOption(px) }

type scrollAreaGrowOption bool

func (o scrollAreaGrowOption) applyScrollArea(p *ScrollAreaProps) { p.Grow = bool(o) }

// ScrollAreaGrow lets the ScrollArea fill available flex space.
func ScrollAreaGrow(v bool) scrollAreaGrowOption { return scrollAreaGrowOption(v) }

type scrollAreaContentOption struct{ fn func(*wenyi.Element) }

func (o scrollAreaContentOption) applyScrollArea(p *ScrollAreaProps) { p.Content = o.fn }

// ScrollAreaContent populates the scrollable content after the ScrollArea is
// created and styled.
func ScrollAreaContent(fn func(*wenyi.Element)) scrollAreaContentOption {
	return scrollAreaContentOption{fn: fn}
}

type scrollAreaTrackColorOption wenyi.Color

func (o scrollAreaTrackColorOption) applyScrollArea(p *ScrollAreaProps) {
	p.TrackColor = wenyi.Color(o)
}

// ScrollAreaTrackColor overrides the default Fluent scrollbar track color.
func ScrollAreaTrackColor(c wenyi.Color) scrollAreaTrackColorOption {
	return scrollAreaTrackColorOption(c)
}

type scrollAreaThumbColorOption wenyi.Color

func (o scrollAreaThumbColorOption) applyScrollArea(p *ScrollAreaProps) {
	p.ThumbColor = wenyi.Color(o)
}

// ScrollAreaThumbColor overrides the default Fluent scrollbar thumb color.
func ScrollAreaThumbColor(c wenyi.Color) scrollAreaThumbColorOption {
	return scrollAreaThumbColorOption(c)
}

type scrollAreaThumbHoverColorOption wenyi.Color

func (o scrollAreaThumbHoverColorOption) applyScrollArea(p *ScrollAreaProps) {
	p.ThumbHoverColor = wenyi.Color(o)
}

// ScrollAreaThumbHoverColor overrides the scrollbar thumb hover color.
func ScrollAreaThumbHoverColor(c wenyi.Color) scrollAreaThumbHoverColorOption {
	return scrollAreaThumbHoverColorOption(c)
}

type scrollAreaThumbPressedColorOption wenyi.Color

func (o scrollAreaThumbPressedColorOption) applyScrollArea(p *ScrollAreaProps) {
	p.ThumbPressedColor = wenyi.Color(o)
}

// ScrollAreaThumbPressedColor overrides the scrollbar thumb pressed color.
func ScrollAreaThumbPressedColor(c wenyi.Color) scrollAreaThumbPressedColorOption {
	return scrollAreaThumbPressedColorOption(c)
}

type scrollAreaThicknessOption float32

func (o scrollAreaThicknessOption) applyScrollArea(p *ScrollAreaProps) {
	p.Thickness = float32(o)
}

// ScrollAreaThickness overrides the default Fluent scrollbar thickness.
func ScrollAreaThickness(px float32) scrollAreaThicknessOption { return scrollAreaThicknessOption(px) }

type scrollAreaRadiusOption float32

func (o scrollAreaRadiusOption) applyScrollArea(p *ScrollAreaProps) {
	p.Radius = float32(o)
	p.radiusSet = true
}

// ScrollAreaRadius overrides the default Fluent scrollbar radius.
func ScrollAreaRadius(px float32) scrollAreaRadiusOption { return scrollAreaRadiusOption(px) }

type scrollBarHorizontalOption bool

func (o scrollBarHorizontalOption) applyScrollBar(p *ScrollBarProps) { p.Horizontal = bool(o) }

// ScrollBarHorizontal selects the horizontal orientation (default is
// vertical).
func ScrollBarHorizontal(v bool) scrollBarHorizontalOption {
	return scrollBarHorizontalOption(v)
}

type scrollBarValueOption float64

func (o scrollBarValueOption) applyScrollBar(p *ScrollBarProps) { p.Value = float64(o) }

// ScrollBarValue sets the initial scrollbar value.
func ScrollBarValue(v float64) scrollBarValueOption { return scrollBarValueOption(v) }

type scrollBarMinOption float64

func (o scrollBarMinOption) applyScrollBar(p *ScrollBarProps) { p.Min = float64(o) }

// ScrollBarMin sets the scrollbar minimum value.
func ScrollBarMin(v float64) scrollBarMinOption { return scrollBarMinOption(v) }

type scrollBarMaxOption float64

func (o scrollBarMaxOption) applyScrollBar(p *ScrollBarProps) { p.Max = float64(o) }

// ScrollBarMax sets the scrollbar maximum value.
func ScrollBarMax(v float64) scrollBarMaxOption { return scrollBarMaxOption(v) }

type scrollBarThicknessOption float32

func (o scrollBarThicknessOption) applyScrollBar(p *ScrollBarProps) {
	p.Thickness = float32(o)
}

// ScrollBarThickness overrides the default Fluent scrollbar thickness.
func ScrollBarThickness(px float32) scrollBarThicknessOption { return scrollBarThicknessOption(px) }

type scrollBarGrowOption bool

func (o scrollBarGrowOption) applyScrollBar(p *ScrollBarProps) { p.Grow = bool(o) }

// ScrollBarGrow lets the ScrollBar fill available flex space.
func ScrollBarGrow(v bool) scrollBarGrowOption { return scrollBarGrowOption(v) }

type scrollBarTrackColorOption wenyi.Color

func (o scrollBarTrackColorOption) applyScrollBar(p *ScrollBarProps) {
	p.TrackColor = wenyi.Color(o)
}

// ScrollBarTrackColor overrides the default Fluent scrollbar track color.
func ScrollBarTrackColor(c wenyi.Color) scrollBarTrackColorOption {
	return scrollBarTrackColorOption(c)
}

type scrollBarThumbColorOption wenyi.Color

func (o scrollBarThumbColorOption) applyScrollBar(p *ScrollBarProps) {
	p.ThumbColor = wenyi.Color(o)
}

// ScrollBarThumbColor overrides the default Fluent scrollbar thumb color.
func ScrollBarThumbColor(c wenyi.Color) scrollBarThumbColorOption {
	return scrollBarThumbColorOption(c)
}

type scrollBarThumbHoverColorOption wenyi.Color

func (o scrollBarThumbHoverColorOption) applyScrollBar(p *ScrollBarProps) {
	p.ThumbHoverColor = wenyi.Color(o)
}

// ScrollBarThumbHoverColor overrides the scrollbar thumb hover color.
func ScrollBarThumbHoverColor(c wenyi.Color) scrollBarThumbHoverColorOption {
	return scrollBarThumbHoverColorOption(c)
}

type scrollBarThumbPressedColorOption wenyi.Color

func (o scrollBarThumbPressedColorOption) applyScrollBar(p *ScrollBarProps) {
	p.ThumbPressedColor = wenyi.Color(o)
}

// ScrollBarThumbPressedColor overrides the scrollbar thumb pressed color.
func ScrollBarThumbPressedColor(c wenyi.Color) scrollBarThumbPressedColorOption {
	return scrollBarThumbPressedColorOption(c)
}

type scrollBarRadiusOption float32

func (o scrollBarRadiusOption) applyScrollBar(p *ScrollBarProps) {
	p.Radius = float32(o)
	p.radiusSet = true
}

// ScrollBarRadius overrides the default Fluent scrollbar radius.
func ScrollBarRadius(px float32) scrollBarRadiusOption { return scrollBarRadiusOption(px) }

type scrollBarOnValueChangeOption struct{ fn func(float64) }

func (o scrollBarOnValueChangeOption) applyScrollBar(p *ScrollBarProps) {
	p.OnValueChange = o.fn
}

// ScrollBarOnValueChange registers a value-change callback.
func ScrollBarOnValueChange(fn func(float64)) scrollBarOnValueChangeOption {
	return scrollBarOnValueChangeOption{fn: fn}
}

var (
	_ ScrollAreaOption = debugNameOption("")
	_ ScrollAreaOption = ScrollAreaHorizontal(false)
	_ ScrollAreaOption = ScrollAreaHeight(0)
	_ ScrollAreaOption = ScrollAreaWidth(0)
	_ ScrollAreaOption = ScrollAreaGrow(false)
	_ ScrollAreaOption = ScrollAreaContent(nil)
	_ ScrollAreaOption = ScrollAreaTrackColor(wenyi.Color{})
	_ ScrollAreaOption = ScrollAreaThumbColor(wenyi.Color{})
	_ ScrollAreaOption = ScrollAreaThumbHoverColor(wenyi.Color{})
	_ ScrollAreaOption = ScrollAreaThumbPressedColor(wenyi.Color{})
	_ ScrollAreaOption = ScrollAreaThickness(0)
	_ ScrollAreaOption = ScrollAreaRadius(0)

	_ ScrollBarOption = debugNameOption("")
	_ ScrollBarOption = ScrollBarHorizontal(false)
	_ ScrollBarOption = ScrollBarValue(0)
	_ ScrollBarOption = ScrollBarMin(0)
	_ ScrollBarOption = ScrollBarMax(1)
	_ ScrollBarOption = ScrollBarThickness(0)
	_ ScrollBarOption = ScrollBarGrow(false)
	_ ScrollBarOption = ScrollBarTrackColor(wenyi.Color{})
	_ ScrollBarOption = ScrollBarThumbColor(wenyi.Color{})
	_ ScrollBarOption = ScrollBarThumbHoverColor(wenyi.Color{})
	_ ScrollBarOption = ScrollBarThumbPressedColor(wenyi.Color{})
	_ ScrollBarOption = ScrollBarRadius(0)
	_ ScrollBarOption = ScrollBarOnValueChange(nil)
)
