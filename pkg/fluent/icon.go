// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// IconVariant selects the regular or filled glyph for a standalone Icon. Names
// without a distinct filled mapping in the Design IconSet fall back to their
// regular glyph and deterministic symbol.
type IconVariant string

const (
	IconVariantRegular IconVariant = "regular"
	IconVariantFilled  IconVariant = "filled"
)

// IconColorRole selects a semantic foreground role from the Kit's explicit
// palette. IconColorInherit resolves to the palette's default foreground
// (Foreground1), matching inherited body text.
type IconColorRole string

const (
	IconColorInherit   IconColorRole = ""
	IconColorPrimary   IconColorRole = "primary"
	IconColorSecondary IconColorRole = "secondary"
	IconColorTertiary  IconColorRole = "tertiary"
	IconColorDisabled  IconColorRole = "disabled"
	IconColorBrand     IconColorRole = "brand"
	IconColorDanger    IconColorRole = "danger"
	IconColorSuccess   IconColorRole = "success"
	IconColorWarning   IconColorRole = "warning"
	IconColorOnBrand   IconColorRole = "on-brand"
	IconColorInverted  IconColorRole = "inverted"
	IconColorLink      IconColorRole = "link"
)

// IconProps configures k.Icon and the registered "<namespace>.icon" factory.
// The direct method argument wins when both Icon and the argument are set.
type IconProps struct {
	Icon        string
	Size        Size
	SizePx      float32
	Variant     IconVariant
	Role        IconColorRole
	Color       wenyi.Color
	Disabled    bool
	Mirror      bool
	Label       string
	Description string
	Decorative  bool
	// DebugName overrides the component root debug name.
	DebugName string
}

// IconOption configures k.Icon.
type IconOption interface{ applyIcon(*IconProps) }

type iconSizeOption float32

func (o iconSizeOption) applyIcon(p *IconProps) { p.SizePx = float32(o) }

// IconSize sets an explicit standalone icon pixel size. Without it the Size
// ramp (SizeSmall/Medium/Large -> 16/20/24px) from Design.Icon applies.
func IconSize(px float32) iconSizeOption { return iconSizeOption(px) }

type iconRoleOption IconColorRole

func (o iconRoleOption) applyIcon(p *IconProps) { p.Role = IconColorRole(o) }

// IconRole selects a semantic palette foreground role for an Icon.
func IconRole(role IconColorRole) iconRoleOption { return iconRoleOption(role) }

type iconColorOption wenyi.Color

func (o iconColorOption) applyIcon(p *IconProps) { p.Color = wenyi.Color(o) }

// IconColor sets an explicit local color on an Icon, overriding the semantic
// role and disabled color.
func IconColor(c wenyi.Color) iconColorOption { return iconColorOption(c) }

type iconVariantOption IconVariant

func (o iconVariantOption) applyIcon(p *IconProps) { p.Variant = IconVariant(o) }

// IconRegular selects the regular glyph variant (the default).
func IconRegular() iconVariantOption { return iconVariantOption(IconVariantRegular) }

// IconFilled selects the filled glyph variant when the Design IconSet has one;
// otherwise the regular glyph/symbol is used.
func IconFilled() iconVariantOption { return iconVariantOption(IconVariantFilled) }

type iconMirrorOption bool

func (o iconMirrorOption) applyIcon(p *IconProps) { p.Mirror = bool(o) }

// IconMirror mirrors the icon horizontally around its own box for RTL or
// directional layouts without changing layout bounds.
func IconMirror(v bool) iconMirrorOption { return iconMirrorOption(v) }

type iconLabelOption string

func (o iconLabelOption) applyIcon(p *IconProps) { p.Label = string(o) }

// IconLabel marks an Icon as semantic: it gets the Image accessibility role
// with the supplied accessible name instead of being hidden as decorative.
func IconLabel(label string) iconLabelOption { return iconLabelOption(label) }

type iconDescriptionOption string

func (o iconDescriptionOption) applyIcon(p *IconProps) { p.Description = string(o) }

// IconDescription sets the accessibility description of a semantic Icon.
func IconDescription(text string) iconDescriptionOption { return iconDescriptionOption(text) }

type iconDecorativeOption struct{}

func (o iconDecorativeOption) applyIcon(p *IconProps) {
	p.Decorative = true
	p.Label = ""
	p.Description = ""
}

// IconDecorative forces an Icon to be decorative and hidden from the
// accessibility tree even if a label was supplied.
func IconDecorative() iconDecorativeOption { return iconDecorativeOption{} }

// Shared option plumbing for standalone Icons.
func (s Size) applyIcon(p *IconProps)           { p.Size = s }
func (o disabledOption) applyIcon(p *IconProps) { p.Disabled = true }

var (
	_ IconOption = iconSizeOption(0)
	_ IconOption = iconRoleOption("")
	_ IconOption = iconColorOption(wenyi.Color{})
	_ IconOption = iconVariantOption("")
	_ IconOption = iconMirrorOption(false)
	_ IconOption = iconLabelOption("")
	_ IconOption = iconDescriptionOption("")
	_ IconOption = iconDecorativeOption{}
	_ IconOption = SizeMedium
	_ IconOption = disabledOption{}
	_ IconOption = debugNameOption("")
)

// IconColor resolves a semantic icon color role against the explicit palette.
// Disabled icons use ForegroundDisabled unless an explicit local color was set.
func (k *Kit) iconColor(role IconColorRole, disabled bool, explicit wenyi.Color) wenyi.Color {
	if explicit.A != 0 {
		return explicit
	}
	p := k.design.Palette
	if disabled {
		return p.ForegroundDisabled
	}
	switch role {
	case IconColorPrimary, IconColorInherit:
		return p.Foreground1
	case IconColorSecondary:
		return p.Foreground2
	case IconColorTertiary:
		return p.Foreground3
	case IconColorDisabled:
		return p.ForegroundDisabled
	case IconColorBrand:
		return p.CompoundBrandForeground1
	case IconColorDanger:
		return p.PaletteRedForeground1
	case IconColorSuccess:
		return p.StatusSuccessForeground1
	case IconColorWarning:
		return p.StatusWarningForeground1
	case IconColorOnBrand:
		return p.ForegroundOnBrand
	case IconColorInverted:
		return p.ForegroundInverted
	case IconColorLink:
		return p.ForegroundLink
	default:
		return p.Foreground1
	}
}

// Icon builds a standalone WinUI 3 / Fluent 2 icon primitive in any container
// without abusing Text or Button. The glyph comes from the Kit's explicit
// Design IconSet (regular or filled variant, deterministic fallback symbols)
// and the square box comes from Design.Icon metrics or IconSize. Icons are
// decorative and hidden from the accessibility tree by default; pass IconLabel
// for semantic icons (Image role) and IconMirror for RTL/directional layouts.
func (k *Kit) Icon(parent *wenyi.Element, icon string, opts ...IconOption) *wenyi.Element {
	props := IconProps{Icon: icon}
	for _, opt := range opts {
		if opt != nil {
			opt.applyIcon(&props)
		}
	}
	if icon != "" {
		props.Icon = icon
	}
	return k.buildIcon(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildIcon(parent *wenyi.Element, props IconProps, fonts *runtimeFonts) *wenyi.Element {
	debugRoot := componentDebugName(k, "icon", props.DebugName)
	size := props.SizePx
	if size <= 0 {
		size = k.design.Metrics.Icon.For(normalizeSize(props.Size))
	}
	if size <= 0 {
		size = 20
	}
	variant := props.Variant
	if variant == "" {
		variant = IconVariantRegular
	}
	resolved := k.resolveIconVariant(props.Icon, variant, fonts)
	color := k.iconColor(props.Role, props.Disabled, props.Color)
	style := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Width(size).
		Height(size).
		FlexShrink(0)
	if props.Mirror {
		// Mirror around the square box center: x' = size - x.
		style = style.Transform(-1, 0, 0, 1, size, 0)
	}
	ts := wenyi.NewTextStyle().
		Font(resolved.Font).
		Size(size).
		LineHeight(size).
		Color(color).
		Align(wenyi.TextAlignCenter)
	el := wenyi.NewText(parent, resolved.Text, style, ts)
	setElementDebugName(el, debugRoot)
	if props.Disabled {
		_ = el.SetEnabled(false)
	}

	flags := uint32(0)
	if props.Disabled {
		flags |= wenyi.A11yFlagDisabled
	}
	if props.Label != "" && !props.Decorative {
		_ = el.SetA11y(wenyi.A11yRoleImage, props.Label, props.Description)
	} else {
		flags |= wenyi.A11yFlagHidden
	}
	if flags != 0 {
		_ = el.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yFlags: wenyi.UintValue(uint64(flags)),
		})
	}
	return el
}
