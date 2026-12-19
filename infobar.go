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

// infoBarTone resolves the WinUI 3 InfoBar tinted surface, border, semantic
// icon color and Fluent System Icon name for a tone.
func infoBarTone(p Palette, tone InfoBarTone) (bg, border, iconColor wenyi.Color, icon IconName) {
	switch tone {
	case InfoBarSuccess:
		return p.StatusSuccessBackground1, p.StatusSuccessBorder1, p.StatusSuccessForeground1, IconCompleted
	case InfoBarWarning:
		return p.StatusWarningBackground1, p.StatusWarningBorder1, p.StatusWarningForeground1, IconWarning
	case InfoBarDanger:
		return p.StatusDangerBackground1, p.StatusDangerBorder1, p.StatusDangerForeground1, IconError
	default:
		return p.BrandBackground2, p.BrandStroke2, p.BrandForeground1, IconInfo
	}
}

// InfoBar builds a WinUI 3 InfoBar: a tinted status surface with a 1px tone
// border, a 20px semantic icon from the Segoe Fluent Icons gear (info circle,
// completed check, warning triangle or error badge), a Body1Strong title, a
// Body1 message and an optional subtle dismiss IconButton. Layout uses a
// single top-aligned row so wrapped messages grow the surface height while the
// icon stays centered on the title line box.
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
	p := k.design.Palette
	metrics := k.design.Metrics.InfoBar
	bg, border, iconColor, iconName := infoBarTone(p, props.Tone)
	padT, padR, padB, padL := metrics.PaddingV, metrics.PaddingH, metrics.PaddingV, metrics.PaddingH
	if props.paddingSet {
		padT, padR, padB, padL = props.paddingBox.top, props.paddingBox.right, props.paddingBox.bottom, props.paddingBox.left
	} else if props.Padding > 0 {
		padT, padR, padB, padL = props.Padding, props.Padding, props.Padding, props.Padding
	}
	rootStyle := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		MinHeight(metrics.MinHeight).
		Background(bg).
		BorderWidth(metrics.BorderWidth).
		BorderColor(border).
		Radius(metrics.Radius).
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

	textPadLeft := padL + metrics.IconSize + metrics.IconGap
	textPadRight := padR
	if props.Dismissible {
		textPadRight += metrics.DismissSize + SpacingS
	}
	textGap := metrics.TextGap
	if props.Gap > 0 {
		textGap = props.Gap
	}
	// Text children are direct children of the stretched root column so their
	// wrap width is definite during layout and wrapped messages grow the
	// surface height. The semantic icon and dismiss button are paint-only
	// absolute overlays inside the rounded surface.
	texts := wenyi.NewColumn(root, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).
		PaddingTRBL(padT, textPadRight, padB, textPadLeft).
		Gap(textGap).
		FlexShrink(0))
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

	resolved := k.resolveIcon(iconName, fonts)
	iconTS := wenyi.NewTextStyle().
		Font(resolved.Font).
		Size(metrics.IconSize).
		LineHeight(metrics.IconSize).
		Color(iconColor).
		Align(wenyi.TextAlignCenter)
	_ = wenyi.NewText(root, resolved.Text, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Absolute().Left(padL).Top(padT).
		Width(metrics.IconSize).
		Height(metrics.IconSize).
		ZIndex(1), iconTS)

	if props.Dismissible {
		holder := wenyi.NewContainer(root, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			Absolute().Right(padR).Top(padT-(metrics.DismissSize-metrics.IconSize)/2).
			Width(metrics.DismissSize).Height(metrics.DismissSize).
			ZIndex(1))
		k.IconButton(holder, IconDismiss, ButtonSubtle, SizeSmall, OnClick(func(*wenyi.Element) {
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
