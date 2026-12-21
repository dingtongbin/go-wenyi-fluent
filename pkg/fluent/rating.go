// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"math"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// RatingProps configures k.Rating and the registered "<namespace>.rating"
// factory.
type RatingProps struct {
	Value       float64
	Max         int
	Step        float64
	Size        Size
	Disabled    bool
	EmptyIcon   string
	FilledIcon  string
	EmptyColor  wenyi.Color
	FilledColor wenyi.Color
	Label       string
	OnValue     func(float64)
	OnReady     func(*RatingController)
	DebugName   string
}

// RatingOption configures k.Rating.
type RatingOption interface{ applyRating(*RatingProps) }

func (s Size) applyRating(p *RatingProps)              { p.Size = s }
func (o disabledOption) applyRating(p *RatingProps)    { p.Disabled = true }
func (o valueChangeOption) applyRating(p *RatingProps) { p.OnValue = o.fn }

type ratingMaxOption int

func (o ratingMaxOption) applyRating(p *RatingProps) { p.Max = int(o) }

// RatingMax sets the number of stars (default 5).
func RatingMax(max int) ratingMaxOption { return ratingMaxOption(max) }

type ratingStepOption float64

func (o ratingStepOption) applyRating(p *RatingProps) { p.Step = float64(o) }

// RatingStep sets the rating increment (default 1; fractional values such as
// 0.5 are supported).
func RatingStep(step float64) ratingStepOption { return ratingStepOption(step) }

type ratingIconsOption struct{ empty, filled string }

func (o ratingIconsOption) applyRating(p *RatingProps) {
	p.EmptyIcon = o.empty
	p.FilledIcon = o.filled
}

// RatingIcons overrides the empty and filled star icon names.
func RatingIcons(empty, filled string) ratingIconsOption {
	return ratingIconsOption{empty: empty, filled: filled}
}

type ratingEmptyColorOption wenyi.Color

func (o ratingEmptyColorOption) applyRating(p *RatingProps) { p.EmptyColor = wenyi.Color(o) }

// RatingEmptyColor overrides the empty star color.
func RatingEmptyColor(c wenyi.Color) ratingEmptyColorOption { return ratingEmptyColorOption(c) }

type ratingFilledColorOption wenyi.Color

func (o ratingFilledColorOption) applyRating(p *RatingProps) { p.FilledColor = wenyi.Color(o) }

// RatingFilledColor overrides the filled/hover star color.
func RatingFilledColor(c wenyi.Color) ratingFilledColorOption { return ratingFilledColorOption(c) }

type ratingLabelOption string

func (o ratingLabelOption) applyRating(p *RatingProps) { p.Label = string(o) }

// RatingLabel sets the accessible name ("Rating" by default).
func RatingLabel(label string) ratingLabelOption { return ratingLabelOption(label) }

type ratingControlOption struct{ fn func(*RatingController) }

func (o ratingControlOption) applyRating(p *RatingProps) { p.OnReady = o.fn }

// RatingControl receives a controller for programmatic rating access.
func RatingControl(fn func(*RatingController)) ratingControlOption {
	return ratingControlOption{fn: fn}
}

var (
	_ RatingOption = SizeMedium
	_ RatingOption = Disabled()
	_ RatingOption = OnValueChange(nil)
	_ RatingOption = RatingMax(5)
	_ RatingOption = RatingStep(1)
	_ RatingOption = RatingIcons("", "")
	_ RatingOption = RatingEmptyColor(wenyi.Color{})
	_ RatingOption = RatingFilledColor(wenyi.Color{})
	_ RatingOption = RatingLabel("")
	_ RatingOption = RatingControl(nil)
)

// RatingController exposes programmatic access to a Rating value.
type RatingController struct {
	valueFn func() float64
	setFn   func(float64)
	inc     func()
	dec     func()
	max     int
	step    float64
}

// Value returns the current rating.
func (c *RatingController) Value() float64 {
	if c == nil || c.valueFn == nil {
		return 0
	}
	return c.valueFn()
}

// SetValue clamps and snaps v to Step, emitting OnValueChange when it changes.
func (c *RatingController) SetValue(v float64) {
	if c != nil && c.setFn != nil {
		c.setFn(v)
	}
}

// Increment raises the rating by one Step.
func (c *RatingController) Increment() {
	if c != nil && c.inc != nil {
		c.inc()
	}
}

// Decrement lowers the rating by one Step.
func (c *RatingController) Decrement() {
	if c != nil && c.dec != nil {
		c.dec()
	}
}

// Max returns the number of stars.
func (c *RatingController) Max() int {
	if c == nil {
		return 0
	}
	return c.max
}

// Step returns the rating increment.
func (c *RatingController) Step() float64 {
	if c == nil {
		return 0
	}
	return c.step
}

// Rating builds a WinUI 3 / Fluent 2 star rating control with hover preview,
// fractional or whole steps, pointer and keyboard selection (arrows/Home/End),
// disabled state, customizable icons/colors, compact density sizing and
// Slider-role accessibility with live value reporting.
func (k *Kit) Rating(parent *wenyi.Element, value float64, opts ...RatingOption) *wenyi.Element {
	props := RatingProps{Value: value}
	for _, opt := range opts {
		if opt != nil {
			opt.applyRating(&props)
		}
	}
	props.Value = value
	return k.buildRating(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildRating(parent *wenyi.Element, props RatingProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "rating", props.DebugName)
	maxStars := props.Max
	if maxStars <= 0 {
		maxStars = 5
	}
	if maxStars > 20 {
		maxStars = 20
	}
	step := props.Step
	if step <= 0 {
		step = 1
	}
	if step > float64(maxStars) {
		step = float64(maxStars)
	}
	stepPrecision := decimalPlaces(step)
	stepScale := math.Pow10(stepPrecision)
	snap := func(v float64) float64 {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			v = 0
		}
		v = math.Round(v/step) * step
		v = math.Round(v*stepScale) / stepScale
		if v < 0 {
			v = 0
		}
		if v > float64(maxStars) {
			v = float64(maxStars)
		}
		return v
	}
	size := normalizeSize(props.Size)
	starSize := k.design.Metrics.Icon.For(size)
	if starSize <= 0 {
		starSize = 20
	}
	const gap float32 = 2
	const padding float32 = 2
	emptyIcon := props.EmptyIcon
	if emptyIcon == "" {
		emptyIcon = IconFavoriteStar
	}
	filledIcon := props.FilledIcon
	if filledIcon == "" {
		filledIcon = IconFavoriteStarFill
	}
	emptyColor := props.EmptyColor
	if emptyColor.A == 0 {
		emptyColor = p.Foreground3
	}
	filledColor := props.FilledColor
	if filledColor.A == 0 {
		filledColor = p.CompoundBrandForeground1
	}
	if props.Disabled {
		emptyColor = p.ForegroundDisabled
		filledColor = p.ForegroundDisabled
	}

	hostStyle := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Padding(padding).
		Gap(gap).
		FlexShrink(0).
		Radius(RadiusMedium)
	if !props.Disabled {
		hostStyle = hostStyle.Cursor(wenyi.CursorHand)
	}
	host := wenyi.NewContainer(parent, hostStyle)
	setElementDebugName(host, debugRoot)
	_ = host.SetFocusable(true)
	if props.Disabled {
		_ = host.SetEnabled(false)
	}
	label := props.Label
	if label == "" {
		label = "Rating"
	}
	_ = host.SetA11y(wenyi.A11yRoleSlider, label, "")
	if props.Disabled {
		if info, err := host.A11y(); err == nil {
			_ = host.SetMany(map[wenyi.Property]wenyi.Value{
				wenyi.PropA11yFlags: wenyi.UintValue(uint64(info.Flags | wenyi.A11yFlagDisabled)),
			})
		}
	}
	attachWinUIFocusRing(host, p.StrokeFocus2, p.StrokeFocus1, RadiusMedium, -padding, -padding, debugRoot)

	value := snap(props.Value)
	hoverActive := false
	hoverValue := 0.0

	type starNode struct {
		empty *iconElement
		fill  *iconElement
		clip  *wenyi.Element
	}
	stars := make([]starNode, maxStars)
	for i := 0; i < maxStars; i++ {
		star := wenyi.NewContainer(host, wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Width(starSize).Height(starSize).
			FlexShrink(0))
		starRoot := debugChildName(debugRoot, "star["+itoa(i)+"]")
		setElementDebugName(star, starRoot)
		empty := k.newIconElement(star, emptyIcon, IconVariantRegular, starSize, starSize, emptyColor,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0), fonts, debugChildName(starRoot, "empty"))
		clip := wenyi.NewContainer(star, wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Absolute().Left(0).Top(0).
			Width(0).Height(starSize).
			Overflow(wenyi.OverflowHidden).
			ZIndex(1))
		setElementDebugName(clip, debugChildName(starRoot, "fill"))
		_ = clip.SetVisible(false)
		fill := k.newIconElement(clip, filledIcon, IconVariantFilled, starSize, starSize, filledColor,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).Absolute().Left(0).Top(0).FlexShrink(0), fonts,
			debugChildName(starRoot, "fill.icon"))
		stars[i] = starNode{empty: empty, fill: fill, clip: clip}
	}

	updateStars := func() {
		shown := value
		if hoverActive {
			shown = hoverValue
		}
		for i, s := range stars {
			frac := shown - float64(i)
			if frac < 0 {
				frac = 0
			}
			if frac > 1 {
				frac = 1
			}
			if s.empty != nil {
				s.empty.SetColor(emptyColor)
			}
			if s.fill != nil {
				s.fill.SetColor(filledColor)
			}
			if s.clip == nil || !s.clip.Valid() {
				continue
			}
			if frac <= 0 {
				_ = s.clip.SetVisible(false)
				continue
			}
			_ = s.clip.SetStyle(wenyi.NewStyle().
				Display(wenyi.DisplayBlock).
				Absolute().Left(0).Top(0).
				Width(float32(frac) * starSize).Height(starSize).
				Overflow(wenyi.OverflowHidden).
				ZIndex(1))
			_ = s.clip.SetVisible(true)
		}
		_ = host.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yValueNow: wenyi.FloatValue(value),
		})
	}
	emit := func() {
		if props.OnValue != nil {
			props.OnValue(value)
		}
	}
	setValue := func(v float64, notify bool) {
		if props.Disabled {
			return
		}
		next := snap(v)
		if next == value {
			return
		}
		value = next
		updateStars()
		if notify {
			emit()
		}
	}
	stepBy := func(direction float64) {
		if props.Disabled {
			return
		}
		setValue(value+direction*step, true)
	}
	pointerValue := func(ev wenyi.Event) (float64, bool) {
		r, err := host.Layout()
		if err != nil || r.W <= 0 || r.H <= 0 {
			return 0, false
		}
		x := ev.PointerX - r.X - padding
		if x < 0 {
			x = 0
		}
		total := float32(maxStars)*starSize + float32(maxStars-1)*gap
		if x > total {
			x = total
		}
		stride := starSize + gap
		index := int(x / stride)
		if index >= maxStars {
			index = maxStars - 1
		}
		if index < 0 {
			index = 0
		}
		if step >= 1 {
			return float64(index + 1), true
		}
		frac := (x - float32(index)*stride) / starSize
		if frac < 0 {
			frac = 0
		}
		if frac > 1 {
			frac = 1
		}
		return snap(float64(index) + float64(frac)), true
	}

	_, _ = host.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerMove, func(ev wenyi.Event) {
		if isCapturePhase(ev) || props.Disabled {
			return
		}
		if v, ok := pointerValue(ev); ok {
			hoverActive = true
			hoverValue = v
			updateStars()
		}
	})
	_, _ = host.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerLeave, func(ev wenyi.Event) {
		if isCapturePhase(ev) || !hoverActive {
			return
		}
		hoverActive = false
		updateStars()
	})
	_, _ = host.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
		if isCapturePhase(ev) || props.Disabled {
			return
		}
		if ev.Button == wenyi.PointerButtonRight || ev.Button == wenyi.PointerButtonMiddle {
			return
		}
		if v, ok := pointerValue(ev); ok {
			hoverActive = false
			setValue(v, true)
			updateStars()
		}
	})
	_, _ = host.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
		if isCapturePhase(ev) || props.Disabled {
			return
		}
		switch ev.Key {
		case 37, 40: // Left, Down
			stepBy(-1)
		case 39, 38: // Right, Up
			stepBy(1)
		case 36: // Home
			setValue(0, true)
		case 35: // End
			setValue(float64(maxStars), true)
		}
	})

	updateStars()
	if props.OnReady != nil {
		props.OnReady(&RatingController{
			valueFn: func() float64 { return value },
			setFn:   func(v float64) { setValue(v, true) },
			inc:     func() { stepBy(1) },
			dec:     func() { stepBy(-1) },
			max:     maxStars,
			step:    step,
		})
	}
	return host
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
