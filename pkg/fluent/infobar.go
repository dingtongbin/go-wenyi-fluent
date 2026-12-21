// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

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
	// DebugName overrides the component root debug name.
	DebugName string
}

// InfoBarOption configures k.InfoBar.
type InfoBarOption interface{ applyInfoBar(*InfoBarProps) }

// infoBarLook is the resolved WinUI 3 InfoBar brush and glyph set for one
// severity tone.
type infoBarLook struct {
	background  wenyi.Color
	border      wenyi.Color
	iconColor   wenyi.Color
	iconInverse wenyi.Color
	circleIcon  string
	innerIcon   string
	fallback    string
}

// infoBarTone resolves the WinUI 3 InfoBar resource colors and Segoe Fluent
// Icons severity glyphs for a tone. The WinUI 3 template layers a filled
// F136 circle in the severity color with the small F13F/F13E/F13C/F13D inner
// glyph in TextFillColorInverse. SystemFillColorAttentionBrush is the
// user-configurable system accent; the explicit palette brand accent is used
// instead so the kit has no ambient system state.
func infoBarTone(p Palette, tone InfoBarTone) infoBarLook {
	res := p.WinUI()
	infoAccent := p.BrandBackground
	if p.Dark {
		infoAccent = p.CompoundBrandBackground
	}
	look := infoBarLook{
		background:  res.AttentionBackground,
		border:      res.CardStroke,
		iconColor:   infoAccent,
		iconInverse: res.TextInverse,
		circleIcon:  IconCircleSolid,
		innerIcon:   IconInfoSolid,
		fallback:    IconInfo,
	}
	switch tone {
	case InfoBarSuccess:
		look.background = res.SuccessBackground
		look.iconColor = res.SuccessIcon
		look.innerIcon = IconCompletedSolid
		look.fallback = IconCompleted
	case InfoBarWarning:
		look.background = res.CautionBackground
		look.iconColor = res.CautionIcon
		look.innerIcon = IconWarningSolid
		look.fallback = IconWarning
	case InfoBarDanger:
		look.background = res.CriticalBackground
		look.iconColor = res.CriticalIcon
		look.innerIcon = IconErrorSolid
		look.fallback = IconError
	}
	return look
}

// InfoBar builds a Windows 11 WinUI 3 InfoBar: a tinted severity surface from
// the WinUI 3 resource dictionary with a 1px card stroke, 48px minimum height,
// a 16px layered severity icon (filled circle plus inner glyph, falling back to
// the deterministic outline icon when no icon font is available), a Body1Strong
// title and Body1 message in primary ink, and an optional subtle dismiss
// IconButton. Layout uses a stretched root column so wrapped messages grow the
// surface height while the icon and dismiss action stay aligned to the title
// line.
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
	debugRoot := componentDebugName(k, "infobar", props.DebugName)
	res := p.WinUI()
	metrics := k.design.Metrics.InfoBar
	look := infoBarTone(p, props.Tone)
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
		Background(look.background).
		BorderWidth(metrics.BorderWidth).
		BorderColor(look.border).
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
	setElementDebugName(root, debugRoot)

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
	setElementDebugName(texts, debugChildName(debugRoot, "texts"))
	if props.Title != "" {
		title := wenyi.NewText(texts, props.Title,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100).FlexShrink(0),
			roleStyle(Body1Strong, res.TextPrimary, fonts))
		setElementDebugName(title, debugChildName(debugRoot, "title"))
	}
	if props.Message != "" {
		message := wenyi.NewText(texts, props.Message,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100).FlexShrink(0),
			roleStyle(Body1, res.TextPrimary, fonts))
		setElementDebugName(message, debugChildName(debugRoot, "message"))
	}

	titleLine := Typography(Body1).LineHeight
	iconTop := padT + (titleLine-metrics.IconSize)/2
	iconStyle := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Absolute().Left(padL).Top(iconTop).
		Width(metrics.IconSize).Height(metrics.IconSize)
	iconGlyphStyle := func(font wenyi.Font, color wenyi.Color) wenyi.TextStyle {
		return wenyi.NewTextStyle().
			Font(font).Size(metrics.IconSize).LineHeight(metrics.IconSize).
			Color(color).Align(wenyi.TextAlignCenter)
	}
	if fonts != nil && fonts.icon != 0 && fonts.iconMode == iconFontPUA && !k.design.Icons.UseVectors {
		// WinUI 3 template: F136 filled circle in the severity color with the
		// small inverse inner glyph drawn on top in the same 16px box.
		circle := k.resolveIcon(look.circleIcon, fonts)
		inner := k.resolveIcon(look.innerIcon, fonts)
		circleEl := wenyi.NewText(root, circle.Text, iconStyle.ZIndex(1), iconGlyphStyle(circle.Font, look.iconColor))
		setElementDebugName(circleEl, debugChildName(debugRoot, "icon.circle"))
		innerEl := wenyi.NewText(root, inner.Text, iconStyle.ZIndex(2), iconGlyphStyle(inner.Font, look.iconInverse))
		setElementDebugName(innerEl, debugChildName(debugRoot, "icon.inner"))
	} else if k.resolveIcon(look.fallback, fonts).UseVector {
		k.newIconElement(root, look.fallback, IconVariantRegular, metrics.IconSize, metrics.IconSize, look.iconColor,
			iconStyle.ZIndex(1), fonts, debugChildName(debugRoot, "icon"))
	} else {
		fallback := k.resolveIcon(look.fallback, fonts)
		iconEl := wenyi.NewText(root, fallback.Text, iconStyle.ZIndex(1), iconGlyphStyle(fallback.Font, look.iconColor))
		setElementDebugName(iconEl, debugChildName(debugRoot, "icon"))
	}

	if props.Dismissible {
		dismissTop := padT + (titleLine-metrics.DismissSize)/2
		if dismissTop < 0 {
			dismissTop = 0
		}
		holder := wenyi.NewContainer(root, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			Absolute().Right(padR-4).Top(dismissTop).
			Width(metrics.DismissSize).Height(metrics.DismissSize).
			ZIndex(1))
		setElementDebugName(holder, debugChildName(debugRoot, "dismiss"))
		k.IconButton(holder, IconDismiss, ButtonSubtle, SizeSmall,
			Width(metrics.DismissSize), Height(metrics.DismissSize),
			DebugName(debugChildName(debugRoot, "dismiss.button")),
			OnClick(func(*wenyi.Element) {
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
