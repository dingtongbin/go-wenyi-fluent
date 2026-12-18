// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi"

// BadgeProps configures k.Badge and the registered "<namespace>.badge" factory.
type BadgeProps struct {
	Text       string
	Size       Size
	Color      BadgeColor
	Appearance BadgeAppearance
	Shape      BadgeShape
	Icon       string
}

// BadgeOption configures k.Badge.
type BadgeOption interface{ applyBadge(*BadgeProps) }

// Badge builds a Fluent 2 badge as a plain composition of native Row and Text
// (the native Badge forces dark indicator ink, which would lose the required
// white on-brand label). Geometry and colors follow useBadgeStyles.styles.ts.
func (k *Kit) Badge(parent *wenyi.Element, text string, opts ...BadgeOption) *wenyi.Element {
	props := BadgeProps{Text: text}
	for _, opt := range opts {
		if opt != nil {
			opt.applyBadge(&props)
		}
	}
	if text != "" {
		props.Text = text
	}
	return k.buildBadge(parent, props, k.fontsFor(parent))
}

func badgeColors(p Palette, appearance BadgeAppearance, color BadgeColor) (bg, fg, border wenyi.Color) {
	if appearance == "" {
		appearance = BadgeFilled
	}
	if color == "" {
		color = BadgeBrand
	}
	bg = clearFill
	fg = p.Foreground1
	border = clearStroke
	switch appearance {
	case BadgeFilled:
		border = clearStroke
		switch color {
		case BadgeBrand:
			bg, fg = p.BrandBackground, p.ForegroundOnBrand
		case BadgeDanger:
			bg, fg = p.PaletteRedBackground3, p.ForegroundOnBrand
		case BadgeSuccess:
			bg, fg = p.PaletteGreenBackground3, p.ForegroundOnBrand
		case BadgeWarning:
			bg, fg = p.PaletteYellowBackground3, p.Foreground1Static // dark ink on yellow in both themes
		case BadgeImportant:
			bg, fg = p.Foreground1, p.Background1
		case BadgeInformative:
			bg, fg = p.Background5, p.Foreground3
		case BadgeSevere:
			bg, fg = p.PaletteDarkOrangeBackground3, p.ForegroundOnBrand
		case BadgeSubtle:
			bg, fg = p.Background1, p.Foreground1
		}
	case BadgeGhost:
		bg = clearFill
		border = clearStroke
		switch color {
		case BadgeBrand:
			fg = p.BrandForeground1
		case BadgeDanger:
			fg = p.PaletteRedForeground3
		case BadgeSuccess:
			fg = p.PaletteGreenForeground3
		case BadgeWarning:
			fg = p.PaletteYellowForeground2
		case BadgeImportant:
			fg = p.Foreground1
		case BadgeInformative:
			fg = p.Foreground3
		case BadgeSevere:
			fg = p.PaletteDarkOrangeForeground3
		case BadgeSubtle:
			fg = p.ForegroundStaticInverted
		}
	case BadgeOutline:
		bg = clearFill
		switch color {
		case BadgeBrand:
			fg, border = p.BrandForeground1, p.BrandStroke1
		case BadgeDanger:
			fg, border = p.PaletteRedForeground3, p.PaletteRedBorder2
		case BadgeSuccess:
			fg, border = p.PaletteGreenForeground3, p.PaletteGreenBorder2
		case BadgeWarning:
			fg, border = p.PaletteYellowForeground2, p.PaletteYellowBorder2
		case BadgeImportant:
			fg, border = p.Foreground3, p.StrokeAccessible
		case BadgeInformative:
			fg, border = p.Foreground3, p.Stroke2
		case BadgeSevere:
			fg, border = p.PaletteDarkOrangeForeground3, p.PaletteDarkOrangeBorder2
		case BadgeSubtle:
			fg, border = p.ForegroundStaticInverted, p.ForegroundStaticInverted
		}
	case BadgeTint:
		switch color {
		case BadgeBrand:
			bg, fg, border = p.BrandBackground2, p.BrandForeground2, p.BrandStroke2
		case BadgeDanger:
			bg, fg, border = p.PaletteRedBackground1, p.PaletteRedForeground1, p.PaletteRedBorder1
		case BadgeSuccess:
			bg, fg, border = p.PaletteGreenBackground1, p.PaletteGreenForeground1, p.PaletteGreenBorder1
		case BadgeWarning:
			bg, fg, border = p.PaletteYellowBackground1, p.PaletteYellowForeground1, p.PaletteYellowBorder1
		case BadgeImportant:
			bg, fg, border = p.Foreground3, p.Background1, clearStroke
		case BadgeInformative:
			bg, fg, border = p.Background4, p.Foreground3, p.Stroke2
		case BadgeSevere:
			bg, fg, border = p.PaletteDarkOrangeBackground1, p.PaletteDarkOrangeForeground3, p.PaletteDarkOrangeBorder1
		case BadgeSubtle:
			bg, fg, border = p.Background1, p.Foreground3, p.Stroke2
		}
	}
	return bg, fg, border
}

func (k *Kit) buildBadge(parent *wenyi.Element, props BadgeProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.palette
	rawSize := props.Size
	size := normalizeSize(rawSize)
	height, minWidth, padH, role := badgeHeightMedium, float32(20), float32(6), Caption1Strong
	switch size {
	case SizeSmall:
		height, minWidth, padH, role = badgeHeightSmall, 16, 4, Caption2Strong
	case SizeLarge:
		height, minWidth, padH = badgeHeightLarge, 24, 6
	}
	if rawSize == SizeExtraLarge {
		height, minWidth, padH = badgeHeightExtraLarge, 32, 8
	}
	radius := height * 0.5
	switch props.Shape {
	case BadgeRounded:
		radius = RadiusMedium
		if size == SizeSmall {
			radius = RadiusSmall
		}
	case BadgeSquare:
		radius = RadiusNone
	}
	bg, fg, border := badgeColors(p, props.Appearance, props.Color)
	borderWidth := float32(1)
	if props.Appearance == BadgeFilled || props.Appearance == BadgeGhost || props.Appearance == "" {
		borderWidth = 0
		border = clearStroke
	}
	if props.Appearance == BadgeTint && props.Color == BadgeImportant {
		borderWidth = 0
	}
	rowStyle := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyCenter).
		Height(height).
		MinWidth(minWidth).
		PaddingTRBL(0, padH, 0, padH).
		Background(bg).
		BorderWidth(borderWidth).
		BorderColor(border).
		Radius(radius).
		FlexShrink(0)
	row := wenyi.NewRow(parent, rowStyle)
	label := props.Text
	if props.Icon != "" {
		if label != "" {
			label = props.Icon + " " + label
		} else {
			label = props.Icon
		}
	}
	textStyleNode := wenyi.NewText(row, label, wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0), roleStyle(role, fg, fonts))
	_ = textStyleNode
	_ = row.SetA11y(wenyi.A11yRoleLabel, props.Text, "")
	return row
}
