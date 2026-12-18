// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi"

// InfoBarProps configures k.InfoBar and the registered "<namespace>.infobar"
// factory.
type InfoBarProps struct {
	Title       string
	Message     string
	Tone        InfoBarTone
	Dismissible bool
	OnDismiss   func(*wenyi.Element)
	OnClick     func(*wenyi.Element)
	Width       float32
	Grow        bool
	Padding     float32
	paddingSet  bool
	paddingBox  paddingOption
	Gap         float32
}

// InfoBarOption configures k.InfoBar.
type InfoBarOption interface{ applyInfoBar(*InfoBarProps) }

func infoBarColors(p Palette, tone InfoBarTone) (bg, border, accent wenyi.Color, glyph string) {
	switch tone {
	case InfoBarSuccess:
		return p.StatusSuccessBackground1, p.StatusSuccessBorder1, p.StatusSuccessBackground3, "✓"
	case InfoBarWarning:
		return p.StatusWarningBackground1, p.StatusWarningBorder1, p.StatusWarningBackground3, "!"
	case InfoBarDanger:
		return p.StatusDangerBackground1, p.StatusDangerBorder1, p.StatusDangerBackground3, "✕"
	default:
		return p.BrandBackground2, p.BrandStroke2, p.BrandBackground, "i"
	}
}

// InfoBar builds a Fluent MessageBar-style inline status surface: tinted
// background, 1px tone border, 4px accent stripe, tone icon disc, title
// (Body1Strong), message (Body1) and an optional dismiss button. Text children
// are laid out directly in the bounded surface column so wrapped messages grow
// the surface height correctly.
func (k *Kit) InfoBar(parent *wenyi.Element, title, message string, opts ...InfoBarOption) *wenyi.Element {
	props := InfoBarProps{Title: title, Message: message}
	for _, opt := range opts {
		if opt != nil {
			opt.applyInfoBar(&props)
		}
	}
	if title != "" {
		props.Title = title
	}
	if message != "" {
		props.Message = message
	}
	return k.buildInfoBar(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildInfoBar(parent *wenyi.Element, props InfoBarProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.palette
	bg, border, accent, glyph := infoBarColors(p, props.Tone)
	basePadT, basePadB, basePadL := float32(8), float32(8), float32(16)
	padR := float32(12)
	if props.Dismissible {
		padR = 40
	}
	if props.paddingSet {
		basePadT, padR, basePadB, basePadL = props.paddingBox.top, props.paddingBox.right, props.paddingBox.bottom, props.paddingBox.left
		if props.Dismissible {
			padR += 32
		}
	} else if props.Padding > 0 {
		basePadT, basePadB, basePadL = props.Padding, props.Padding, props.Padding
		padR = props.Padding + 4
		if props.Dismissible {
			padR += 32
		}
	}
	textPadL := basePadL + 32
	rootStyle := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		Padding(0).
		MinHeight(40).
		Background(bg).
		BorderWidth(1).
		BorderColor(border).
		Radius(RadiusMedium).
		Overflow(wenyi.OverflowHidden).
		FlexShrink(0)
	if props.Width > 0 {
		rootStyle = rootStyle.Width(props.Width)
	} else if props.Grow {
		rootStyle = rootStyle.FlexGrow(1).FlexShrink(1)
	} else {
		rootStyle = rootStyle.WidthPercent(100)
	}
	root := wenyi.NewColumn(parent, rootStyle)
	// Text flow column; absolute decorations below are positioned against the
	// root's zero-padding content box.
	texts := wenyi.NewColumn(root, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).
		PaddingTRBL(basePadT, padR, basePadB, textPadL).
		Gap(2).
		FlexShrink(0))
	// Accent stripe and tone icon disc are paint-only absolute children.
	_ = wenyi.NewContainer(root, wenyi.NewStyle().
		Absolute().Left(0).Top(0).Bottom(0).
		Width(4).
		Background(accent).
		FlexShrink(0).
		ZIndex(1))
	disc := wenyi.NewRow(root, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyCenter).
		Absolute().Left(basePadL).Top(basePadT).
		Width(20).Height(20).
		Background(accent).
		Radius(RadiusCircular).
		FlexShrink(0).
		ZIndex(1))
	_ = wenyi.NewText(disc, glyph,
		wenyi.NewStyle().Display(wenyi.DisplayBlock),
		roleStyle(Caption1Strong, p.ForegroundOnBrand, fonts))
	if props.Title != "" {
		_ = wenyi.NewText(texts, props.Title,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100).FlexShrink(0),
			roleStyle(Body1Strong, p.Foreground1, fonts))
	}
	if props.Message != "" {
		_ = wenyi.NewText(texts, props.Message,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100).FlexShrink(0),
			roleStyle(Body1, p.Foreground2, fonts))
	}
	if props.Dismissible {
		holder := wenyi.NewContainer(root, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			Absolute().Right(8).Top(basePadT-2).
			Width(24).Height(24).
			ZIndex(1))
		k.IconButton(holder, "✕", ButtonSubtle, SizeSmall, OnClick(func(*wenyi.Element) {
			_ = root.SetVisible(false)
			if props.OnDismiss != nil {
				props.OnDismiss(root)
			}
		}))
	}
	name := props.Title
	if name == "" {
		name = props.Message
	}
	_ = root.SetA11y(wenyi.A11yRoleStatus, name, props.Message)
	return root
}
