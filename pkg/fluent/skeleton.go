// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"math"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// SkeletonShape selects the placeholder silhouette.
type SkeletonShape string

const (
	SkeletonRectangle SkeletonShape = "rectangle"
	SkeletonCircle    SkeletonShape = "circle"
	SkeletonText      SkeletonShape = "text"
)

func (s SkeletonShape) applySkeleton(p *SkeletonProps) { p.Shape = s }

// SkeletonProps configures k.Skeleton and the registered
// "<namespace>.skeleton" factory.
type SkeletonProps struct {
	Shape          SkeletonShape
	Width          float32
	Height         float32
	Radius         float32
	radiusSet      bool
	Shimmer        bool
	Active         bool
	activeSet      bool
	Color          wenyi.Color
	HighlightColor wenyi.Color
	Label          string
	OnReady        func(*SkeletonController)
	DebugName      string
}

// SkeletonOption configures k.Skeleton.
type SkeletonOption interface{ applySkeleton(*SkeletonProps) }

func (o widthOption) applySkeleton(p *SkeletonProps)  { p.Width = float32(o) }
func (o heightOption) applySkeleton(p *SkeletonProps) { p.Height = float32(o) }
func (o radiusOption) applySkeleton(p *SkeletonProps) { p.Radius = float32(o); p.radiusSet = true }

type skeletonShimmerOption struct{}

func (o skeletonShimmerOption) applySkeleton(p *SkeletonProps) { p.Shimmer = true }

// SkeletonShimmer enables the moving highlight-sweep animation (advanced by
// the native frame clock via Window.Run/App.Frame or Animation.Seek). Reduced
// motion keeps a static placeholder.
func SkeletonShimmer() skeletonShimmerOption { return skeletonShimmerOption{} }

type skeletonActiveOption bool

func (o skeletonActiveOption) applySkeleton(p *SkeletonProps) {
	p.Active = bool(o)
	p.activeSet = true
}

// SkeletonActive controls whether the shimmer runs; inactive skeletons stay
// static without a highlight.
func SkeletonActive(v bool) skeletonActiveOption { return skeletonActiveOption(v) }

type skeletonColorOption wenyi.Color

func (o skeletonColorOption) applySkeleton(p *SkeletonProps) { p.Color = wenyi.Color(o) }

// SkeletonColor overrides the placeholder base color.
func SkeletonColor(c wenyi.Color) skeletonColorOption { return skeletonColorOption(c) }

type skeletonHighlightOption wenyi.Color

func (o skeletonHighlightOption) applySkeleton(p *SkeletonProps) {
	p.HighlightColor = wenyi.Color(o)
}

// SkeletonHighlightColor overrides the shimmer highlight color.
func SkeletonHighlightColor(c wenyi.Color) skeletonHighlightOption {
	return skeletonHighlightOption(c)
}

type skeletonLabelOption string

func (o skeletonLabelOption) applySkeleton(p *SkeletonProps) { p.Label = string(o) }

// SkeletonLabel marks the placeholder as a semantic Status ("Loading ...")
// instead of hiding it from the accessibility tree.
func SkeletonLabel(label string) skeletonLabelOption { return skeletonLabelOption(label) }

type skeletonControlOption struct{ fn func(*SkeletonController) }

func (o skeletonControlOption) applySkeleton(p *SkeletonProps) { p.OnReady = o.fn }

// SkeletonControl receives a controller to activate/deactivate shimmer and
// inspect the native animation handle.
func SkeletonControl(fn func(*SkeletonController)) skeletonControlOption {
	return skeletonControlOption{fn: fn}
}

var (
	_ SkeletonOption = SkeletonRectangle
	_ SkeletonOption = SkeletonCircle
	_ SkeletonOption = SkeletonText
	_ SkeletonOption = Width(0)
	_ SkeletonOption = Height(0)
	_ SkeletonOption = Radius(0)
	_ SkeletonOption = SkeletonShimmer()
	_ SkeletonOption = SkeletonActive(true)
	_ SkeletonOption = SkeletonColor(wenyi.Color{})
	_ SkeletonOption = SkeletonHighlightColor(wenyi.Color{})
	_ SkeletonOption = SkeletonLabel("")
	_ SkeletonOption = SkeletonControl(nil)
)

// SkeletonController controls one Skeleton instance's shimmer state.
type SkeletonController struct {
	activeFn func() bool
	setFn    func(bool)
	anim     *wenyi.Animation
}

// Active reports whether shimmer is currently active.
func (c *SkeletonController) Active() bool {
	if c == nil || c.activeFn == nil {
		return false
	}
	return c.activeFn()
}

// SetActive starts or pauses shimmer; inactive skeletons hide the highlight.
func (c *SkeletonController) SetActive(active bool) {
	if c != nil && c.setFn != nil {
		c.setFn(active)
	}
}

// Animation returns the native shimmer animation handle, or nil for static
// or reduced-motion skeletons.
func (c *SkeletonController) Animation() *wenyi.Animation {
	if c == nil {
		return nil
	}
	return c.anim
}

// Skeleton builds a Fluent loading placeholder in rectangle, circle or text
// line shape with explicit sizes/radius, palette-derived base and highlight
// colors, optional native-clock shimmer animation, reduced-motion static
// fallback, and decorative (hidden) or labeled Status accessibility.
func (k *Kit) Skeleton(parent *wenyi.Element, opts ...SkeletonOption) *wenyi.Element {
	props := SkeletonProps{Shape: SkeletonRectangle, Active: true}
	for _, opt := range opts {
		if opt != nil {
			opt.applySkeleton(&props)
		}
	}
	return k.buildSkeleton(parent, props)
}

func (k *Kit) buildSkeleton(parent *wenyi.Element, props SkeletonProps) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "skeleton", props.DebugName)
	metrics := k.design.Metrics.Skeleton
	shape := props.Shape
	if shape == "" {
		shape = SkeletonRectangle
	}
	width, height := props.Width, props.Height
	radius := props.Radius
	switch shape {
	case SkeletonCircle:
		if width <= 0 && height <= 0 {
			width, height = metrics.CircleSize, metrics.CircleSize
		} else if width <= 0 {
			width = height
		} else if height <= 0 {
			height = width
		}
		if !props.radiusSet {
			radius = width * 0.5
			if height < width {
				radius = height * 0.5
			}
		}
	case SkeletonText:
		if width <= 0 {
			width = 240
		}
		if height <= 0 {
			height = metrics.TextHeight
		}
		if !props.radiusSet {
			radius = metrics.Radius
		}
	default:
		if width <= 0 {
			width = 160
		}
		if height <= 0 {
			height = 16
		}
		if !props.radiusSet {
			radius = metrics.Radius
		}
	}
	baseColor := props.Color
	if baseColor.A == 0 {
		baseColor = p.Stroke2
	}
	highlightColor := props.HighlightColor
	if highlightColor.A == 0 {
		highlightColor = p.Background1
	}
	root := wenyi.NewContainer(parent, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Width(width).Height(height).
		Background(baseColor).
		Radius(radius).
		Overflow(wenyi.OverflowHidden).
		FlexShrink(0))
	setElementDebugName(root, debugRoot)
	if props.Label != "" {
		_ = root.SetA11y(wenyi.A11yRoleStatus, props.Label, "")
	} else {
		_ = root.SetA11y(wenyi.A11yRoleNone, "", "")
		_ = root.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yFlags: wenyi.UintValue(uint64(wenyi.A11yFlagHidden)),
		})
	}

	highlight := wenyi.NewContainer(root, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Absolute().Left(0).Top(0).
		WidthPercent(100).HeightPercent(100).
		Background(clearFill).
		ZIndex(1))
	setElementDebugName(highlight, debugChildName(debugRoot, "shimmer"))
	var shimmerCanvas *wenyi.Canvas
	if canvas, err := wenyi.NewCanvas(highlight, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		WidthPercent(100).HeightPercent(100)); err == nil && canvas != nil {
		shimmerCanvas = canvas
	}
	sweepPos := float64(0)
	drawSweep := func(pos float64) {
		if shimmerCanvas == nil {
			return
		}
		sweepPos = pos
		bandHalf := float32(0.22)
		center := -bandHalf + float32(pos)*(1+2*bandHalf)
		start := center - bandHalf
		end := center + bandHalf
		if end <= 0 || start >= 1 {
			_ = shimmerCanvas.Update(func(d *wenyi.CanvasDraw) {})
			return
		}
		clamp01f := func(v float32) float32 {
			if v < 0 {
				return 0
			}
			if v > 1 {
				return 1
			}
			return v
		}
		transparent := highlightColor
		transparent.A = 0
		strong := highlightColor
		strong.A = uint8(math.Round(float64(highlightColor.A) * 0.85))
		if strong.A == 0 && highlightColor.A > 0 {
			strong.A = 1
		}
		stops := []wenyi.GradientStop{
			{Offset: 0, Color: transparent},
			{Offset: clamp01f(start), Color: transparent},
			{Offset: clamp01f(center), Color: strong},
			{Offset: clamp01f(end), Color: transparent},
			{Offset: 1, Color: transparent},
		}
		_ = shimmerCanvas.Update(func(d *wenyi.CanvasDraw) {
			d.BeginPath()
			d.Rect(0, 0, width, height, radius, radius)
			d.FillGradient(wenyi.Gradient{
				Type:   wenyi.GradientLinear,
				Spread: wenyi.GradientPad,
				Start:  wenyi.Point{X: 0, Y: 0},
				End:    wenyi.Point{X: width, Y: 0},
				Stops:  stops,
			}, wenyi.FillNonZero)
		})
	}
	drawSweep(0)

	reducedMotion := k.design.Appearance.ReducedMotion
	active := props.Active || !props.activeSet
	var animation *wenyi.Animation
	animErr := error(nil)
	if props.Shimmer && !reducedMotion {
		if app := parent.App(); app != nil {
			driver := wenyi.NewProgressBar(root, 0, false, wenyi.NewStyle().
				Display(wenyi.DisplayNone).Width(0).Height(0))
			setElementDebugName(driver, debugChildName(debugRoot, "shimmer-driver"))
			_, _ = driver.OnValueChange(func(v float64) {
				drawSweep(v)
			})
			animation, animErr = app.NewAnimation(wenyi.AnimationDesc{
				Target: driver,
				Keys: []wenyi.AnimationKey{
					{Prop: wenyi.PropProgress, Easing: wenyi.EasingLinear, Time: 0, Value: wenyi.FloatValue(0)},
					{Prop: wenyi.PropProgress, Easing: wenyi.EasingLinear, Time: 1, Value: wenyi.FloatValue(1)},
				},
				DurationMS:     1200,
				IterationCount: 0,
				Direction:      wenyi.AnimationDirectionNormal,
				FillMode:       wenyi.AnimationFillNone,
			})
			if animErr != nil {
				animation = nil
			}
		}
	}
	showHighlight := func(show bool) {
		if highlight == nil || !highlight.Valid() {
			return
		}
		_ = highlight.SetVisible(show)
		if show {
			drawSweep(sweepPos)
		}
	}
	applyActive := func(next bool) {
		active = next
		if reducedMotion || !props.Shimmer {
			showHighlight(false)
			return
		}
		if !active {
			if animation != nil {
				_ = animation.Pause()
			}
			showHighlight(false)
			return
		}
		showHighlight(true)
		if animation != nil {
			_ = animation.Play()
		}
	}
	if props.Shimmer && !reducedMotion && active && animation != nil {
		showHighlight(true)
		_ = animation.Play()
	} else if !props.Shimmer || reducedMotion || !active {
		showHighlight(false)
	}
	if props.OnReady != nil {
		props.OnReady(&SkeletonController{
			activeFn: func() bool { return active },
			setFn:    applyActive,
			anim:     animation,
		})
	}
	return root
}

func skeletonDebugRoot(k *Kit, opts []SkeletonOption) string {
	explicit := ""
	for _, opt := range opts {
		if dn, ok := opt.(debugNameOption); ok && string(dn) != "" {
			explicit = string(dn)
		}
	}
	return componentDebugName(k, "skeleton", explicit)
}

// SkeletonText composes a column of text-line placeholders (last line 60%
// width) using the Design skeleton rhythm.
func (k *Kit) SkeletonText(parent *wenyi.Element, lines int, opts ...SkeletonOption) *wenyi.Element {
	if lines <= 0 {
		lines = 1
	}
	if lines > 20 {
		lines = 20
	}
	metrics := k.design.Metrics.Skeleton
	debugRoot := skeletonDebugRoot(k, opts)
	root := wenyi.NewColumn(parent, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		Gap(metrics.LineGap).
		FlexShrink(0))
	setElementDebugName(root, debugRoot)
	baseOpts := append([]SkeletonOption(nil), opts...)
	for i := 0; i < lines; i++ {
		lineOpts := append([]SkeletonOption{}, baseOpts...)
		if i == lines-1 && lines > 1 {
			lineOpts = append(lineOpts, Width(144))
		}
		lineOpts = append(lineOpts, DebugName(debugChildName(debugRoot, "line["+itoa(i)+"]")))
		k.Skeleton(root, append([]SkeletonOption{SkeletonText}, lineOpts...)...)
	}
	return root
}

// SkeletonListRow composes a circle placeholder plus two text lines in a row.
func (k *Kit) SkeletonListRow(parent *wenyi.Element, opts ...SkeletonOption) *wenyi.Element {
	metrics := k.design.Metrics.Skeleton
	debugRoot := skeletonDebugRoot(k, opts)
	root := wenyi.NewRow(parent, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Gap(metrics.LineGap).
		FlexShrink(0))
	setElementDebugName(root, debugRoot)
	baseOpts := append([]SkeletonOption(nil), opts...)
	circleOpts := append([]SkeletonOption{SkeletonCircle}, baseOpts...)
	circleOpts = append(circleOpts, DebugName(debugChildName(debugRoot, "avatar")))
	k.Skeleton(root, circleOpts...)
	col := wenyi.NewColumn(root, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStart).
		Gap(metrics.LineGap).
		FlexShrink(1))
	setElementDebugName(col, debugChildName(debugRoot, "texts"))
	k.Skeleton(col, append([]SkeletonOption{SkeletonText}, append(baseOpts, Width(200), DebugName(debugChildName(debugRoot, "primary")))...)...)
	k.Skeleton(col, append([]SkeletonOption{SkeletonText}, append(baseOpts, Width(120), DebugName(debugChildName(debugRoot, "secondary")))...)...)
	return root
}

// SkeletonCard composes a Fluent card surface with a circle avatar and text
// line placeholders.
func (k *Kit) SkeletonCard(parent *wenyi.Element, opts ...SkeletonOption) *wenyi.Element {
	metrics := k.design.Metrics.Skeleton
	debugRoot := skeletonDebugRoot(k, opts)
	card := k.Card(parent, CardFilled, SizeMedium)
	setElementDebugName(card, debugRoot)
	baseOpts := append([]SkeletonOption(nil), opts...)
	row := wenyi.NewRow(card, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Gap(metrics.LineGap).
		WidthPercent(100).
		FlexShrink(0))
	setElementDebugName(row, debugChildName(debugRoot, "header"))
	k.Skeleton(row, append([]SkeletonOption{SkeletonCircle}, append(baseOpts, DebugName(debugChildName(debugRoot, "avatar")))...)...)
	col := wenyi.NewColumn(row, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStart).
		Gap(metrics.LineGap).
		FlexShrink(1))
	setElementDebugName(col, debugChildName(debugRoot, "texts"))
	k.Skeleton(col, append([]SkeletonOption{SkeletonText}, append(baseOpts, Width(180), DebugName(debugChildName(debugRoot, "title")))...)...)
	k.Skeleton(col, append([]SkeletonOption{SkeletonText}, append(baseOpts, Width(110), DebugName(debugChildName(debugRoot, "subtitle")))...)...)
	k.Skeleton(card, append([]SkeletonOption{SkeletonRectangle}, append(baseOpts, Width(280), Height(12), DebugName(debugChildName(debugRoot, "body")))...)...)
	return card
}
