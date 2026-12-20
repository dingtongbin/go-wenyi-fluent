// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// CardProps configures k.Card and the registered "<namespace>.card" factory.
// Direct callers add children to the returned container.
type CardProps struct {
	Size         Size
	Appearance   CardAppearance
	Width        float32
	MinWidth     float32
	MaxWidth     float32
	Height       float32
	MinHeight    float32
	MaxHeight    float32
	Grow         bool
	Padding      float32
	paddingSet   bool
	paddingBox   paddingOption
	paddingAll   float32
	Gap          float32
	Elevation    int
	elevationSet bool
	Interactive  bool
	Selected     bool
	OnClick      func(*wenyi.Element)
	Background   wenyi.Color
	Radius       float32
	BorderWidth  float32
	BorderColor  wenyi.Color
	// DebugName overrides the component root debug name.
	DebugName string
}

// CardOption configures k.Card.
type CardOption interface{ applyCard(*CardProps) }

// Card builds a Fluent 2 Card container following useCardStyles.styles.ts:
// size-dependent padding (8/12/16) and radius (2/4/6), appearance surfaces
// (filled, filled-alternative, outline, subtle), shadow4/shadow8 elevation and
// interactive hover/pressed state styles.
func (k *Kit) Card(parent *wenyi.Element, opts ...CardOption) *wenyi.Element {
	props := CardProps{Appearance: CardFilled, Size: SizeMedium}
	for _, opt := range opts {
		if opt != nil {
			opt.applyCard(&props)
		}
	}
	return k.buildCard(parent, props)
}

func (k *Kit) buildCard(parent *wenyi.Element, props CardProps) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "card", props.DebugName)
	metrics := k.design.Metrics.Card
	size := normalizeSize(props.Size)
	spec := metrics.For(size)
	padding, radius := spec.Padding, spec.Radius
	if props.Radius > 0 {
		radius = props.Radius
	}
	appearance := props.Appearance
	if appearance == "" {
		appearance = CardFilled
	}

	bg := p.Background1
	border := clearStroke
	shadowLevel := metrics.DefaultElevation
	switch appearance {
	case CardFilledAlternative:
		bg = p.Background2
	case CardOutline:
		bg = clearFill
		border = p.Stroke1
		shadowLevel = 0
	case CardSubtle:
		bg = clearFill
		shadowLevel = 0
	}
	if props.Background.A != 0 {
		bg = props.Background
	}
	borderWidth := metrics.BorderWidth
	if props.BorderWidth > 0 {
		borderWidth = props.BorderWidth
		border = props.BorderColor
	}
	if props.elevationSet || props.Elevation > 0 {
		shadowLevel = props.Elevation
	}

	type cardLook struct {
		bg, border wenyi.Color
		shadow     int
	}
	selectedLook := cardLook{bg: bg, border: border, shadow: shadowLevel}
	switch appearance {
	case CardFilled:
		selectedLook.bg, selectedLook.border, selectedLook.shadow = p.Background1Selected, p.Stroke1Selected, shadowLevel
	case CardFilledAlternative:
		selectedLook.bg, selectedLook.border, selectedLook.shadow = p.Background2Selected, p.Stroke1Selected, shadowLevel
	case CardOutline:
		selectedLook.border = p.Stroke1Selected
	case CardSubtle:
		selectedLook.bg = p.SubtleBackgroundSelected
	}
	baseLook := cardLook{bg: bg, border: border, shadow: shadowLevel}
	if props.Selected {
		baseLook = selectedLook
	}

	padT, padR, padB, padL := padding, padding, padding, padding
	if props.paddingSet {
		padT, padR, padB, padL = props.paddingBox.top, props.paddingBox.right, props.paddingBox.bottom, props.paddingBox.left
	} else if props.Padding > 0 {
		padT, padR, padB, padL = props.Padding, props.Padding, props.Padding, props.Padding
	}
	gap := padding
	if props.paddingSet && padT > 0 {
		gap = padT
	} else if props.Padding > 0 {
		gap = props.Padding
	}
	if props.Gap > 0 {
		gap = props.Gap
	}

	makeStyle := func(look cardLook) wenyi.Style {
		s := wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			PaddingTRBL(padT, padR, padB, padL).
			Gap(gap).
			Background(look.bg).
			BorderWidth(borderWidth).
			BorderColor(look.border).
			Radius(radius).
			FlexShrink(0)
		s = p.applyShadow(s, look.shadow)
		if props.Width > 0 {
			s = s.Width(props.Width)
		}
		if props.Height > 0 {
			s = s.Height(props.Height)
		}
		if props.MinWidth > 0 {
			s = s.MinWidth(props.MinWidth)
		}
		if props.MaxWidth > 0 {
			s = s.MaxWidth(props.MaxWidth)
		}
		if props.MinHeight > 0 {
			s = s.MinHeight(props.MinHeight)
		}
		if props.MaxHeight > 0 {
			s = s.MaxHeight(props.MaxHeight)
		}
		if props.Grow {
			s = s.FlexGrow(1).FlexShrink(1)
		}
		if props.Interactive {
			s = s.Cursor(wenyi.CursorHand)
		}
		return s
	}

	base := makeStyle(baseLook)
	el := wenyi.NewContainer(parent, base)
	setElementDebugName(el, debugRoot)
	if props.Interactive {
		hoverLook := baseLook
		pressedLook := baseLook
		hoverShadow := shadowLevel
		if shadowLevel > 0 {
			hoverShadow = metrics.HoverElevation
		}
		switch appearance {
		case CardFilled:
			hoverLook.bg, hoverLook.shadow = p.Background1Hover, hoverShadow
			pressedLook.bg = p.Background1Pressed
		case CardFilledAlternative:
			hoverLook.bg, hoverLook.shadow = p.Background2Hover, hoverShadow
			pressedLook.bg = p.Background2Pressed
		case CardOutline:
			hoverLook.border = p.Stroke1Hover
			pressedLook.border = p.Stroke1Pressed
		case CardSubtle:
			hoverLook.bg = p.SubtleBackgroundHover
			pressedLook.bg = p.SubtleBackgroundPressed
		}
		if !props.Selected {
			hover := makeStyle(hoverLook)
			pressed := makeStyle(pressedLook)
			_ = el.SetHoverStyle(hover)
			_ = el.SetPressedStyle(pressed)
		} else {
			hover := makeStyle(selectedLook)
			if hoverShadow > shadowLevel && shadowLevel > 0 {
				hover = p.applyShadow(makeStyle(cardLook{bg: selectedLook.bg, border: selectedLook.border, shadow: 0}), hoverShadow)
			}
			_ = el.SetHoverStyle(hover)
			_ = el.SetPressedStyle(hover)
		}
		// The WinUI 3 double focus ring is painted by the overlay below; the
		// native focus state keeps the resting border width so focus never
		// shifts card content.
		_ = el.SetStateStyle(wenyi.StateFocus, makeStyle(baseLook))
		attachWinUIFocusRing(el, p.StrokeFocus2, p.StrokeFocus1,
			radius, -(borderWidth + padL), -(borderWidth + padT), debugRoot)
		if props.OnClick != nil {
			cb := props.OnClick
			pressed := false
			_, _ = el.OnPressedChange(func(v bool) { pressed = v })
			_, _ = el.Subscribe(wenyi.EventClassMask(0), 0x0021, func(ev wenyi.Event) {
				if isCapturePhase(ev) {
					return
				}
				if pressed && ev.Flags&4 != 0 { // raw pointer event, not the derived semantic event
					pressed = false
					cb(el)
				}
			})
			_ = el.SetFocusable(true)
			_ = el.SetA11y(wenyi.A11yRoleButton, "", "")
			_, _ = el.Subscribe(wenyi.EventClassMask(1), 0x0030, func(ev wenyi.Event) {
				if isCapturePhase(ev) {
					return
				}
				if ev.Key == 13 || ev.Key == 32 { // Enter or Space
					cb(el)
				}
			})
		}
	}
	return el
}

// SurfaceProps configures k.Surface and the registered "<namespace>.surface"
// factory: an elevated plain Fluent container for custom panels.
type SurfaceProps struct {
	Width        float32
	Height       float32
	MinWidth     float32
	MaxWidth     float32
	MinHeight    float32
	MaxHeight    float32
	Grow         bool
	Padding      float32
	paddingSet   bool
	paddingBox   paddingOption
	Gap          float32
	Background   wenyi.Color
	Radius       float32
	BorderWidth  float32
	BorderColor  wenyi.Color
	Elevation    int
	elevationSet bool
	radiusSet    bool
	// DebugName overrides the component root debug name.
	DebugName string
}

// SurfaceOption configures k.Surface.
type SurfaceOption interface{ applySurface(*SurfaceProps) }

// Surface builds a neutral elevated Fluent surface container (Background1,
// 8px radius, 16px padding, shadow4 by default).
func (k *Kit) Surface(parent *wenyi.Element, opts ...SurfaceOption) *wenyi.Element {
	props := SurfaceProps{}
	for _, opt := range opts {
		if opt != nil {
			opt.applySurface(&props)
		}
	}
	return k.buildSurface(parent, props)
}

func (k *Kit) buildSurface(parent *wenyi.Element, props SurfaceProps) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "surface", props.DebugName)
	metrics := k.design.Metrics.Card
	bg := p.Background1
	if props.Background.A != 0 {
		bg = props.Background
	}
	padding := metrics.SurfacePadding
	padT, padR, padB, padL := padding, padding, padding, padding
	if props.paddingSet {
		padT, padR, padB, padL = props.paddingBox.top, props.paddingBox.right, props.paddingBox.bottom, props.paddingBox.left
	} else if props.Padding > 0 {
		padT, padR, padB, padL = props.Padding, props.Padding, props.Padding, props.Padding
	}
	radius := metrics.SurfaceRadius
	if props.radiusSet || props.Radius > 0 {
		radius = props.Radius
	}
	s := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		PaddingTRBL(padT, padR, padB, padL).
		Gap(props.Gap).
		Background(bg).
		Radius(radius).
		FlexShrink(0)
	borderWidth := props.BorderWidth
	if borderWidth <= 0 {
		borderWidth = metrics.BorderWidth
	}
	borderColor := props.BorderColor
	if props.BorderWidth <= 0 && borderColor.A == 0 {
		borderColor = clearStroke
	}
	s = s.BorderWidth(borderWidth).BorderColor(borderColor)
	shadowLevel := metrics.SurfaceElevation
	if props.elevationSet {
		shadowLevel = props.Elevation
	} else if props.Elevation > 0 {
		shadowLevel = props.Elevation
	}
	s = p.applyShadow(s, shadowLevel)
	if props.Width > 0 {
		s = s.Width(props.Width)
	}
	if props.Height > 0 {
		s = s.Height(props.Height)
	}
	if props.MinWidth > 0 {
		s = s.MinWidth(props.MinWidth)
	}
	if props.MaxWidth > 0 {
		s = s.MaxWidth(props.MaxWidth)
	}
	if props.MinHeight > 0 {
		s = s.MinHeight(props.MinHeight)
	}
	if props.MaxHeight > 0 {
		s = s.MaxHeight(props.MaxHeight)
	}
	if props.Grow {
		s = s.FlexGrow(1).FlexShrink(1)
	}
	el := wenyi.NewContainer(parent, s)
	setElementDebugName(el, debugRoot)
	return el
}
