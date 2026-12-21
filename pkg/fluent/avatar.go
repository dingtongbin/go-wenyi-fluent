// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"hash/fnv"
	"strings"
	"unicode"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// AvatarShape selects the Avatar silhouette.
type AvatarShape string

const (
	AvatarCircular AvatarShape = "circular"
	AvatarSquare   AvatarShape = "square"
)

func (s AvatarShape) applyAvatar(p *AvatarProps) { p.Shape = s }

// AvatarProps configures k.Avatar and the registered "<namespace>.avatar"
// factory.
type AvatarProps struct {
	Name      string
	Image     *wenyi.Texture
	Size      Size
	SizePx    float32
	Shape     AvatarShape
	Color     wenyi.Color
	Disabled  bool
	DebugName string
}

// AvatarOption configures k.Avatar.
type AvatarOption interface{ applyAvatar(*AvatarProps) }

func (s Size) applyAvatar(p *AvatarProps)           { p.Size = s }
func (o disabledOption) applyAvatar(p *AvatarProps) { p.Disabled = true }

type avatarImageOption struct{ texture *wenyi.Texture }

func (o avatarImageOption) applyAvatar(p *AvatarProps) { p.Image = o.texture }

// AvatarImage supplies an optional App texture rendered cover-cropped in the
// avatar; nil or invalid textures fall back deterministically to initials.
func AvatarImage(texture *wenyi.Texture) avatarImageOption {
	return avatarImageOption{texture: texture}
}

type avatarSizeOption float32

func (o avatarSizeOption) applyAvatar(p *AvatarProps) { p.SizePx = float32(o) }

// AvatarSize sets an explicit avatar diameter in logical pixels.
func AvatarSize(px float32) avatarSizeOption { return avatarSizeOption(px) }

type avatarColorOption wenyi.Color

func (o avatarColorOption) applyAvatar(p *AvatarProps) { p.Color = wenyi.Color(o) }

// AvatarColor overrides the deterministic initials background color.
func AvatarColor(c wenyi.Color) avatarColorOption { return avatarColorOption(c) }

var (
	_ AvatarOption = AvatarCircular
	_ AvatarOption = AvatarSquare
	_ AvatarOption = SizeMedium
	_ AvatarOption = Disabled()
	_ AvatarOption = AvatarImage(nil)
	_ AvatarOption = AvatarSize(0)
	_ AvatarOption = AvatarColor(wenyi.Color{})
)

// PresenceState selects a presence badge state.
type PresenceState string

const (
	PresenceNone      PresenceState = ""
	PresenceAvailable PresenceState = "available"
	PresenceAway      PresenceState = "away"
	PresenceBusy      PresenceState = "busy"
	PresenceOffline   PresenceState = "offline"
)

func (s PresenceState) applyPresence(p *PresenceProps) { p.State = s }

// PresenceProps configures k.PresenceBadge and the registered
// "<namespace>.presence" factory.
type PresenceProps struct {
	State     PresenceState
	Size      Size
	SizePx    float32
	RingColor wenyi.Color
	Label     string
	DebugName string
}

// PresenceOption configures k.PresenceBadge.
type PresenceOption interface{ applyPresence(*PresenceProps) }

func (s Size) applyPresence(p *PresenceProps) { p.Size = s }

type presenceSizeOption float32

func (o presenceSizeOption) applyPresence(p *PresenceProps) { p.SizePx = float32(o) }

// PresenceSize sets an explicit presence badge diameter in logical pixels.
func PresenceSize(px float32) presenceSizeOption { return presenceSizeOption(px) }

type presenceRingOption wenyi.Color

func (o presenceRingOption) applyPresence(p *PresenceProps) { p.RingColor = wenyi.Color(o) }

// PresenceRingColor sets the outer separation ring color (defaults to
// Background1).
func PresenceRingColor(c wenyi.Color) presenceRingOption { return presenceRingOption(c) }

type presenceLabelOption string

func (o presenceLabelOption) applyPresence(p *PresenceProps) { p.Label = string(o) }

// PresenceLabel overrides the accessible presence description ("Available",
// "Away", "Busy", "Offline" by default).
func PresenceLabel(label string) presenceLabelOption { return presenceLabelOption(label) }

var (
	_ PresenceOption = PresenceNone
	_ PresenceOption = PresenceAvailable
	_ PresenceOption = PresenceAway
	_ PresenceOption = PresenceBusy
	_ PresenceOption = PresenceOffline
	_ PresenceOption = SizeMedium
	_ PresenceOption = PresenceSize(0)
	_ PresenceOption = PresenceRingColor(wenyi.Color{})
	_ PresenceOption = PresenceLabel("")
)

// PersonaProps configures k.Persona and the registered "<namespace>.persona"
// factory.
type PersonaProps struct {
	Name          string
	Secondary     string
	Size          Size
	Compact       bool
	Image         *wenyi.Texture
	Color         wenyi.Color
	Presence      PresenceState
	PresenceLabel string
	PresenceRing  wenyi.Color
	Disabled      bool
	RTL           bool
	DebugName     string
}

// PersonaOption configures k.Persona.
type PersonaOption interface{ applyPersona(*PersonaProps) }

func (s Size) applyPersona(p *PersonaProps)           { p.Size = s }
func (o disabledOption) applyPersona(p *PersonaProps) { p.Disabled = true }
func (o rtlOption) applyPersona(p *PersonaProps)      { p.RTL = bool(o) }

type personaSecondaryOption string

func (o personaSecondaryOption) applyPersona(p *PersonaProps) { p.Secondary = string(o) }

// PersonaSecondary sets the secondary text line.
func PersonaSecondary(text string) personaSecondaryOption { return personaSecondaryOption(text) }

type personaImageOption struct{ texture *wenyi.Texture }

func (o personaImageOption) applyPersona(p *PersonaProps) { p.Image = o.texture }

// PersonaImage supplies an optional avatar texture.
func PersonaImage(texture *wenyi.Texture) personaImageOption { return personaImageOption{texture} }

type personaColorOption wenyi.Color

func (o personaColorOption) applyPersona(p *PersonaProps) { p.Color = wenyi.Color(o) }

// PersonaColor overrides the avatar initials background color.
func PersonaColor(c wenyi.Color) personaColorOption { return personaColorOption(c) }

type personaPresenceOption PresenceState

func (o personaPresenceOption) applyPersona(p *PersonaProps) { p.Presence = PresenceState(o) }

// PersonaPresence adds a presence badge in the given state.
func PersonaPresence(state PresenceState) personaPresenceOption {
	return personaPresenceOption(state)
}

type personaCompactOption struct{}

func (o personaCompactOption) applyPersona(p *PersonaProps) { p.Compact = true }

// PersonaCompact selects the compact avatar/text variant.
func PersonaCompact() personaCompactOption { return personaCompactOption{} }

func (o presenceLabelOption) applyPersona(p *PersonaProps) { p.PresenceLabel = string(o) }
func (o presenceRingOption) applyPersona(p *PersonaProps)  { p.PresenceRing = wenyi.Color(o) }

var (
	_ PersonaOption = SizeMedium
	_ PersonaOption = Disabled()
	_ PersonaOption = RTL()
	_ PersonaOption = PersonaSecondary("")
	_ PersonaOption = PersonaImage(nil)
	_ PersonaOption = PersonaColor(wenyi.Color{})
	_ PersonaOption = PersonaPresence(PresenceAvailable)
	_ PersonaOption = PersonaCompact()
	_ PersonaOption = PresenceLabel("")
	_ PersonaOption = PresenceRingColor(wenyi.Color{})
)

// avatarInitials derives deterministic up-to-two-rune initials from a name.
func avatarInitials(name string) string {
	fields := strings.FieldsFunc(name, func(r rune) bool {
		return unicode.IsSpace(r) || r == '-' || r == '_' || r == '.' || r == '/'
	})
	if len(fields) == 0 {
		return "?"
	}
	first := []rune(fields[0])
	last := first
	if len(fields) > 1 {
		last = []rune(fields[len(fields)-1])
	}
	if len(first) == 0 {
		return "?"
	}
	a := unicode.ToUpper(first[0])
	if len(fields) > 1 && len(last) > 0 {
		return string([]rune{a, unicode.ToUpper(last[0])})
	}
	if len(first) > 1 && unicode.Is(unicode.Han, first[0]) {
		return string(first[:minInt(2, len(first))])
	}
	return string(a)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func avatarFallbackColor(p Palette, name string, explicit wenyi.Color) wenyi.Color {
	if explicit.A != 0 {
		return explicit
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(name))
	choices := []wenyi.Color{
		p.BrandBackground,
		p.PaletteRedBackground3,
		p.PaletteGreenBackground3,
		p.PaletteDarkOrangeBackground3,
		p.PaletteYellowBackground3,
	}
	return choices[int(h.Sum32())%len(choices)]
}

// Avatar builds a Fluent avatar with deterministic initials and fallback color,
// optional cover-cropped App texture image, size/shape options, disabled ink
// and Image-role accessibility.
func (k *Kit) Avatar(parent *wenyi.Element, name string, opts ...AvatarOption) *wenyi.Element {
	props := AvatarProps{Name: name}
	for _, opt := range opts {
		if opt != nil {
			opt.applyAvatar(&props)
		}
	}
	if name != "" {
		props.Name = name
	}
	return k.buildAvatar(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildAvatar(parent *wenyi.Element, props AvatarProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "avatar", props.DebugName)
	size := props.SizePx
	if size <= 0 {
		size = k.design.Metrics.Avatar.For(normalizeSize(props.Size))
	}
	if size <= 0 {
		size = 32
	}
	shape := props.Shape
	if shape == "" {
		shape = AvatarCircular
	}
	radius := size * 0.5
	if shape == AvatarSquare {
		radius = RadiusMedium
		if size <= 24 {
			radius = RadiusSmall
		}
	}
	bg := avatarFallbackColor(p, props.Name, props.Color)
	fg := contrastColorFor(bg)
	if props.Disabled {
		bg = p.ForegroundDisabled
		fg = p.Background1
	}
	root := wenyi.NewContainer(parent, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyCenter).
		Width(size).Height(size).
		Background(bg).
		Radius(radius).
		Overflow(wenyi.OverflowHidden).
		FlexShrink(0))
	setElementDebugName(root, debugRoot)
	label := props.Name
	if label == "" {
		label = "Avatar"
	}
	_ = root.SetA11y(wenyi.A11yRoleImage, label, "")
	if props.Disabled {
		if info, err := root.A11y(); err == nil {
			_ = root.SetMany(map[wenyi.Property]wenyi.Value{
				wenyi.PropA11yFlags: wenyi.UintValue(uint64(info.Flags | wenyi.A11yFlagDisabled)),
			})
		}
	}

	renderedImage := false
	if props.Image != nil {
		if _, err := wenyi.NewImage(root, props.Image, wenyi.ImageOptions{
			Style: wenyi.NewStyle().Display(wenyi.DisplayBlock).Width(size).Height(size),
			Fit:   wenyi.ImageFitCover,
		}); err == nil {
			renderedImage = true
		}
	}
	if !renderedImage {
		role := Body1Strong
		switch {
		case size <= 24:
			role = Caption1Strong
		case size >= 40:
			role = Subtitle2
		}
		initials := avatarInitials(props.Name)
		ts := roleStyle(role, fg, fonts)
		ts = ts.Size(roleFontSize(role, size)).LineHeight(size).Align(wenyi.TextAlignCenter)
		el := wenyi.NewText(root, initials, wenyi.NewStyle().Display(wenyi.DisplayBlock), ts)
		setElementDebugName(el, debugChildName(debugRoot, "initials"))
	}
	return root
}

func roleFontSize(role TextRole, avatarSize float32) float32 {
	spec := Typography(role)
	if spec.FontSize > avatarSize*0.5 {
		return avatarSize * 0.5
	}
	return spec.FontSize
}

// PresenceBadge builds a circular presence indicator with Fluent state colors,
// separation ring, size options and an accessible state description.
func (k *Kit) PresenceBadge(parent *wenyi.Element, state PresenceState, opts ...PresenceOption) *wenyi.Element {
	props := PresenceProps{State: state}
	for _, opt := range opts {
		if opt != nil {
			opt.applyPresence(&props)
		}
	}
	if state != "" {
		props.State = state
	}
	return k.buildPresence(parent, props)
}

func presenceLabel(state PresenceState) string {
	switch state {
	case PresenceAvailable:
		return "Available"
	case PresenceAway:
		return "Away"
	case PresenceBusy:
		return "Busy"
	case PresenceOffline:
		return "Offline"
	default:
		return "Presence"
	}
}

func (k *Kit) buildPresence(parent *wenyi.Element, props PresenceProps) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "presence", props.DebugName)
	size := props.SizePx
	if size <= 0 {
		size = k.design.Metrics.Avatar.PresenceFor(normalizeSize(props.Size))
	}
	if size <= 0 {
		size = 12
	}
	var bg wenyi.Color
	switch props.State {
	case PresenceAvailable:
		bg = p.StatusSuccessBackground3
	case PresenceAway:
		bg = p.StatusWarningBackground3
	case PresenceBusy:
		bg = p.StatusDangerBackground3
	case PresenceOffline:
		bg = p.StrokeAccessible
	default:
		bg = p.StrokeAccessible
	}
	ring := props.RingColor
	if ring.A == 0 {
		ring = p.Background1
	}
	ringWidth := float32(2)
	if size <= 10 {
		ringWidth = 1.5
	}
	root := wenyi.NewContainer(parent, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Width(size).Height(size).
		Background(bg).
		BorderWidth(ringWidth).
		BorderColor(ring).
		Radius(size*0.5).
		FlexShrink(0))
	setElementDebugName(root, debugRoot)
	label := props.Label
	if label == "" {
		label = presenceLabel(props.State)
	}
	_ = root.SetA11y(wenyi.A11yRoleImage, label, "")
	return root
}

// Persona builds an avatar + primary/secondary text row with optional presence
// badge, compact and disabled variants and explicit RTL ordering.
func (k *Kit) Persona(parent *wenyi.Element, name, secondary string, opts ...PersonaOption) *wenyi.Element {
	props := PersonaProps{Name: name, Secondary: secondary}
	for _, opt := range opts {
		if opt != nil {
			opt.applyPersona(&props)
		}
	}
	if name != "" {
		props.Name = name
	}
	if secondary != "" {
		props.Secondary = secondary
	}
	return k.buildPersona(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildPersona(parent *wenyi.Element, props PersonaProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "persona", props.DebugName)
	size := normalizeSize(props.Size)
	avatarSize := k.design.Metrics.Avatar.For(size)
	nameRole := Body1Strong
	secondaryRole := Caption1
	if props.Compact || size == SizeSmall {
		avatarSize = k.design.Metrics.Avatar.Small
		nameRole = Caption1Strong
		secondaryRole = Caption2
	} else if size == SizeLarge {
		nameRole = Subtitle2
		secondaryRole = Body1
	}
	nameColor := p.Foreground1
	secondaryColor := p.Foreground3
	if props.Disabled {
		nameColor = p.ForegroundDisabled
		secondaryColor = p.ForegroundDisabled
	}
	root := wenyi.NewRow(parent, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Gap(SpacingS).
		FlexShrink(0))
	setElementDebugName(root, debugRoot)
	_ = root.SetA11y(wenyi.A11yRoleGroup, props.Name, props.Secondary)

	avatarOpts := []AvatarOption{AvatarSize(avatarSize), DebugName(debugChildName(debugRoot, "avatar"))}
	if props.Image != nil {
		avatarOpts = append(avatarOpts, AvatarImage(props.Image))
	}
	if props.Color.A != 0 {
		avatarOpts = append(avatarOpts, AvatarColor(props.Color))
	}
	if props.Disabled {
		avatarOpts = append(avatarOpts, Disabled())
	}
	buildTexts := func() *wenyi.Element {
		texts := wenyi.NewColumn(root, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStart).
			FlexShrink(1))
		setElementDebugName(texts, debugChildName(debugRoot, "texts"))
		primary := wenyi.NewText(texts, props.Name,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(1),
			roleStyle(nameRole, nameColor, fonts))
		setElementDebugName(primary, debugChildName(debugRoot, "primary"))
		if props.Secondary != "" {
			secondary := wenyi.NewText(texts, props.Secondary,
				wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(1),
				roleStyle(secondaryRole, secondaryColor, fonts))
			setElementDebugName(secondary, debugChildName(debugRoot, "secondary"))
		}
		return texts
	}
	buildAvatar := func() *wenyi.Element {
		holder := wenyi.NewContainer(root, wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Width(avatarSize).Height(avatarSize).
			FlexShrink(0))
		setElementDebugName(holder, debugChildName(debugRoot, "avatar-holder"))
		avatar := k.buildAvatar(holder, AvatarProps{
			Name: props.Name, Image: props.Image, SizePx: avatarSize,
			Color: props.Color, Disabled: props.Disabled,
			DebugName: debugChildName(debugRoot, "avatar"),
		}, fonts)
		_ = avatar
		if props.Presence != PresenceNone {
			presenceSize := k.design.Metrics.Avatar.PresenceFor(size)
			if props.Compact || size == SizeSmall {
				presenceSize = k.design.Metrics.Avatar.PresenceSmall
			}
			badge := k.buildPresence(holder, PresenceProps{
				State: props.Presence, SizePx: presenceSize,
				RingColor: props.PresenceRing, Label: props.PresenceLabel,
				DebugName: debugChildName(debugRoot, "presence"),
			})
			_ = badge.SetStyle(wenyi.NewStyle().
				Display(wenyi.DisplayBlock).
				Absolute().Right(0).Bottom(0).
				Width(presenceSize).Height(presenceSize).
				Background(badgeColor(p, props.Presence)).
				BorderWidth(2).BorderColor(presenceRingColor(p, props.PresenceRing)).
				Radius(presenceSize * 0.5).
				ZIndex(1))
		}
		return holder
	}
	if props.RTL {
		buildTexts()
		buildAvatar()
	} else {
		buildAvatar()
		buildTexts()
	}
	return root
}

func badgeColor(p Palette, state PresenceState) wenyi.Color {
	switch state {
	case PresenceAvailable:
		return p.StatusSuccessBackground3
	case PresenceAway:
		return p.StatusWarningBackground3
	case PresenceBusy:
		return p.StatusDangerBackground3
	default:
		return p.StrokeAccessible
	}
}

func presenceRingColor(p Palette, c wenyi.Color) wenyi.Color {
	if c.A != 0 {
		return c
	}
	return p.Background1
}
