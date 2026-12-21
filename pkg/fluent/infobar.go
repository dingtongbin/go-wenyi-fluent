// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"math"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// InfoBarLayoutMode identifies the current InfoBar title/message layout.
type InfoBarLayoutMode string

const (
	InfoBarLayoutStacked    InfoBarLayoutMode = "stacked"
	InfoBarLayoutHorizontal InfoBarLayoutMode = "horizontal"
)

// InfoBarController exposes responsive layout and explicit width control over
// an InfoBar.
type InfoBarController struct {
	modeFn          func() InfoBarLayoutMode
	responsiveFn    func() bool
	setResponsiveFn func(bool)
	widthFn         func() float32
	setWidthFn      func(float32)
	refreshFn       func()
}

// Mode returns the current layout mode after responsive width evaluation.
func (c *InfoBarController) Mode() InfoBarLayoutMode {
	if c == nil || c.modeFn == nil {
		return InfoBarLayoutStacked
	}
	return c.modeFn()
}

// Horizontal reports whether the InfoBar is currently laid out horizontally.
func (c *InfoBarController) Horizontal() bool {
	return c.Mode() == InfoBarLayoutHorizontal
}

// Responsive reports whether responsive horizontal mode is enabled.
func (c *InfoBarController) Responsive() bool {
	if c == nil || c.responsiveFn == nil {
		return false
	}
	return c.responsiveFn()
}

// SetResponsive enables or disables responsive horizontal layout and
// re-evaluates the current width immediately.
func (c *InfoBarController) SetResponsive(v bool) {
	if c != nil && c.setResponsiveFn != nil {
		c.setResponsiveFn(v)
	}
}

// SetHorizontal is an alias of SetResponsive.
func (c *InfoBarController) SetHorizontal(v bool) {
	c.SetResponsive(v)
}

// Width returns the current explicit width (0 means automatic width).
func (c *InfoBarController) Width() float32 {
	if c == nil || c.widthFn == nil {
		return 0
	}
	return c.widthFn()
}

// SetWidth updates the explicit width and re-evaluates the responsive layout.
// A non-positive width restores the automatic width policy (WidthPercent 100
// or Grow).
func (c *InfoBarController) SetWidth(width float32) {
	if c != nil && c.setWidthFn != nil {
		c.setWidthFn(width)
	}
}

// Refresh re-evaluates responsive horizontal/stacked layout from the current
// laid-out width, parent width or viewport width. Call after a programmatic
// window or parent resize.
func (c *InfoBarController) Refresh() {
	if c != nil && c.refreshFn != nil {
		c.refreshFn()
	}
}

// InfoBarProps configures k.InfoBar and the registered "<namespace>.infobar"
// factory.
type InfoBarProps struct {
	Title                string
	Message              string
	Tone                 InfoBarTone
	Dismissible          bool
	OnDismiss            func(*wenyi.Element)
	OnClick              func(*wenyi.Element)
	Width                float32
	Grow                 bool
	Padding              float32
	paddingSet           bool
	paddingBox           paddingOption
	Gap                  float32
	Horizontal           bool
	HorizontalBreakpoint float32
	Action               func(action *wenyi.Element)
	OnModeChange         func(mode InfoBarLayoutMode)
	OnReady              func(*InfoBarController)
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

type infoBarHorizontalOption bool

func (o infoBarHorizontalOption) applyInfoBar(p *InfoBarProps) {
	p.Horizontal = bool(o)
}

// InfoBarHorizontal enables responsive horizontal title/message layout when
// the InfoBar width is at least HorizontalBreakpoint; narrower widths fall
// back to the stacked layout.
func InfoBarHorizontal(v bool) infoBarHorizontalOption {
	return infoBarHorizontalOption(v)
}

// InfoBarHorizontalMode is an alias of InfoBarHorizontal(true).
func InfoBarHorizontalMode() infoBarHorizontalOption {
	return infoBarHorizontalOption(true)
}

type infoBarHorizontalBreakpointOption float32

func (o infoBarHorizontalBreakpointOption) applyInfoBar(p *InfoBarProps) {
	p.HorizontalBreakpoint = float32(o)
}

// InfoBarHorizontalBreakpoint overrides the responsive width threshold
// (default InfoBarMetrics.HorizontalBreakpoint: 480 comfortable, 420 compact).
func InfoBarHorizontalBreakpoint(px float32) infoBarHorizontalBreakpointOption {
	return infoBarHorizontalBreakpointOption(px)
}

type infoBarActionOption struct{ fn func(*wenyi.Element) }

func (o infoBarActionOption) applyInfoBar(p *InfoBarProps) { p.Action = o.fn }

// InfoBarAction builds custom action content (for example a Button or
// HyperlinkButton) in the flow after the title/message. In stacked layout the
// action sits below the message right-aligned; in horizontal layout it sits at
// the trailing edge. Action controls precede the dismiss button in Tab order.
func InfoBarAction(fn func(action *wenyi.Element)) infoBarActionOption {
	return infoBarActionOption{fn: fn}
}

type infoBarModeChangeOption struct{ fn func(InfoBarLayoutMode) }

func (o infoBarModeChangeOption) applyInfoBar(p *InfoBarProps) {
	p.OnModeChange = o.fn
}

// InfoBarOnModeChange registers a callback when responsive layout switches
// between stacked and horizontal modes.
func InfoBarOnModeChange(fn func(mode InfoBarLayoutMode)) infoBarModeChangeOption {
	return infoBarModeChangeOption{fn: fn}
}

type infoBarControlOption struct{ fn func(*InfoBarController) }

func (o infoBarControlOption) applyInfoBar(p *InfoBarProps) { p.OnReady = o.fn }

// InfoBarControl receives a controller for responsive layout, width and
// Refresh control.
func InfoBarControl(fn func(*InfoBarController)) infoBarControlOption {
	return infoBarControlOption{fn: fn}
}

var (
	_ InfoBarOption = InfoBarHorizontal(true)
	_ InfoBarOption = InfoBarHorizontalMode()
	_ InfoBarOption = InfoBarHorizontalBreakpoint(0)
	_ InfoBarOption = InfoBarAction(nil)
	_ InfoBarOption = InfoBarOnModeChange(nil)
	_ InfoBarOption = InfoBarControl(nil)
)

func infoBarAvailableWidth(root *wenyi.Element, explicit float32, preferParent bool) float32 {
	if explicit > 0 {
		return explicit
	}
	if root == nil || !root.Valid() {
		return 0
	}
	if !preferParent {
		if rect, err := root.Layout(); err == nil && rect.W > 0 {
			return rect.W
		}
	}
	if parent, ok, err := root.Parent(); err == nil && ok && parent != nil && parent.Valid() {
		if rect, err := parent.Layout(); err == nil && rect.W > 0 {
			return rect.W
		}
	}
	scene := findSceneRoot(root)
	if scene != nil && scene.Valid() {
		if rect, err := scene.Layout(); err == nil && rect.W > 0 {
			return rect.W
		}
		app := root.App()
		if app != nil {
			for _, win := range app.Windows() {
				if win == nil {
					continue
				}
				wr := win.Root()
				if wr == nil || !wr.Valid() || wr.Handle() != scene.Handle() {
					continue
				}
				if info, err := win.ScaleInfo(); err == nil && info.LayoutWidth > 0 {
					return float32(info.LayoutWidth)
				}
			}
		}
	}
	if preferParent {
		if rect, err := root.Layout(); err == nil && rect.W > 0 {
			return rect.W
		}
	}
	return 0
}

func estimateInfoBarActionWidth(actionHost *wenyi.Element) float32 {
	if actionHost == nil || !actionHost.Valid() {
		return 0
	}
	fontSize := Typography(Body1).FontSize
	var walk func(el *wenyi.Element, depth int) float32
	walk = func(el *wenyi.Element, depth int) float32 {
		if el == nil || !el.Valid() || depth > 32 {
			return 0
		}
		if label := el.Label(); label != "" {
			w := 2*SpacingM + 2 + estimateTextWidth(label, fontSize)
			if w < 32 {
				w = 32
			}
			return w
		}
		if text := el.Text(); text != "" {
			return estimateTextWidth(text, fontSize)
		}
		children, err := el.Children()
		if err != nil || len(children) == 0 {
			return 0
		}
		total := float32(0)
		count := 0
		for _, child := range children {
			cw := walk(child, depth+1)
			if cw <= 0 {
				continue
			}
			if count > 0 {
				total += SpacingS
			}
			total += cw
			count++
		}
		return total
	}
	children, err := actionHost.Children()
	if err != nil {
		return 0
	}
	total := float32(0)
	count := 0
	for _, child := range children {
		cw := walk(child, 0)
		if cw <= 0 {
			continue
		}
		if count > 0 {
			total += SpacingS
		}
		total += cw
		count++
	}
	if total > 0 {
		total += 8
	}
	return total
}

// InfoBar builds a Windows 11 WinUI 3 InfoBar: a tinted severity surface from
// the WinUI 3 resource dictionary with a 1px card stroke, 48px minimum height,
// a 16px layered severity icon (filled circle plus inner glyph, falling back to
// the deterministic outline icon when no icon font is available), a Body1Strong
// title and Body1 message in primary ink, optional custom action content and an
// optional subtle dismiss IconButton. With InfoBarHorizontal(true) title and
// message render inline when the available width reaches the breakpoint and
// fall back to the stacked column at narrow widths; wrapped messages grow the
// surface height while the icon and dismiss action stay aligned to the title
// line. Use InfoBarController.Refresh after programmatic resizes.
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
	rootBaseStyle := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		MinHeight(metrics.MinHeight).
		Background(look.background).
		BorderWidth(metrics.BorderWidth).
		BorderColor(look.border).
		Radius(metrics.Radius).
		Overflow(wenyi.OverflowHidden).
		FlexShrink(0)
	root := wenyi.NewColumn(parent, rootBaseStyle)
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
	horizontalGap := metrics.HorizontalGap
	if horizontalGap <= 0 {
		horizontalGap = SpacingS
	}
	actionGap := metrics.ActionGap
	if actionGap <= 0 {
		actionGap = SpacingM
	}
	breakpoint := props.HorizontalBreakpoint
	if breakpoint <= 0 {
		breakpoint = metrics.HorizontalBreakpoint
	}
	if breakpoint <= 0 {
		breakpoint = 480
	}

	// Text children are direct children of the stretched root column so their
	// wrap width is definite during layout and wrapped messages grow the
	// surface height. The semantic icon and dismiss button are paint-only
	// absolute overlays inside the rounded surface.
	texts := wenyi.NewContainer(root, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).
		PaddingTRBL(padT, textPadRight, padB, textPadLeft).
		Gap(textGap).
		FlexShrink(0))
	setElementDebugName(texts, debugChildName(debugRoot, "texts"))
	var titleEl, messageEl *wenyi.Element
	if props.Title != "" {
		titleEl = wenyi.NewText(texts, props.Title,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100).FlexShrink(0),
			roleStyle(Body1Strong, res.TextPrimary, fonts))
		setElementDebugName(titleEl, debugChildName(debugRoot, "title"))
	}
	if props.Message != "" {
		messageEl = wenyi.NewText(texts, props.Message,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100).FlexShrink(0),
			roleStyle(Body1, res.TextPrimary, fonts))
		setElementDebugName(messageEl, debugChildName(debugRoot, "message"))
	}
	var actionHost *wenyi.Element
	if props.Action != nil {
		actionHost = wenyi.NewRow(texts, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			Gap(SpacingS).
			FlexShrink(0))
		setElementDebugName(actionHost, debugChildName(debugRoot, "action"))
		props.Action(actionHost)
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

	currentWidth := props.Width
	responsive := props.Horizontal
	layoutMode := InfoBarLayoutStacked
	preferParentWidth := false
	applyRootWidth := func() {
		style := rootBaseStyle
		if currentWidth > 0 {
			style = style.Width(currentWidth)
		} else if props.Grow {
			style = style.FlexGrow(1).FlexShrink(1)
		} else {
			style = style.WidthPercent(100)
		}
		_ = root.SetStyle(style)
	}
	applyLayout := func(notify bool) {
		avail := infoBarAvailableWidth(root, currentWidth, preferParentWidth)
		preferParentWidth = false
		nextMode := InfoBarLayoutStacked
		if responsive && avail > 0 && avail+0.01 >= breakpoint {
			nextMode = InfoBarLayoutHorizontal
		}
		changed := nextMode != layoutMode
		layoutMode = nextMode
		textStyle := wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			WidthPercent(100).
			PaddingTRBL(padT, textPadRight, padB, textPadLeft).
			Gap(textGap).
			FlexShrink(0)
		if layoutMode == InfoBarLayoutHorizontal {
			textStyle = wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignStart).
				WidthPercent(100).
				PaddingTRBL(padT, textPadRight, padB, textPadLeft).
				Gap(horizontalGap).
				FlexShrink(0)
		}
		_ = texts.SetStyle(textStyle)
		titleStyle := wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0)
		if layoutMode == InfoBarLayoutStacked {
			titleStyle = titleStyle.WidthPercent(100)
		} else if messageEl == nil && actionHost != nil {
			titleStyle = titleStyle.FlexGrow(1)
		}
		if titleEl != nil && titleEl.Valid() {
			_ = titleEl.SetStyle(titleStyle)
		}
		if messageEl != nil && messageEl.Valid() {
			messageStyle := wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0)
			if layoutMode == InfoBarLayoutStacked {
				messageStyle = messageStyle.WidthPercent(100)
			} else {
				availInner := avail - 2*metrics.BorderWidth - textPadLeft - textPadRight
				titleW := float32(0)
				if props.Title != "" {
					titleW = estimateTextWidth(props.Title, Typography(Body1Strong).FontSize) + 2
				}
				actionW := float32(0)
				if actionHost != nil {
					actionW = estimateInfoBarActionWidth(actionHost)
				}
				childCount := 1 // message
				if props.Title != "" {
					childCount++
				}
				if actionHost != nil {
					childCount++
				}
				gaps := float32(0)
				if childCount > 1 {
					gaps = float32(childCount-1) * horizontalGap
				}
				messageW := availInner - titleW - actionW - gaps
				if messageW < 20 {
					messageW = 20
				}
				messageStyle = messageStyle.Width(messageW)
			}
			_ = messageEl.SetStyle(messageStyle)
		}
		if actionHost != nil && actionHost.Valid() {
			actionStyle := wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				Gap(SpacingS).
				FlexShrink(0)
			if layoutMode == InfoBarLayoutHorizontal {
				actionStyle = actionStyle.AlignSelf(wenyi.AlignCenter)
			} else {
				actionStyle = actionStyle.
					AlignSelf(wenyi.AlignEnd).
					MarginTRBL(actionGap, 0, 0, 0)
			}
			_ = actionHost.SetStyle(actionStyle)
		}
		applyRootWidth()
		if notify && changed && props.OnModeChange != nil {
			props.OnModeChange(layoutMode)
		}
	}
	applyLayout(false)

	if props.OnReady != nil {
		props.OnReady(&InfoBarController{
			modeFn:       func() InfoBarLayoutMode { return layoutMode },
			responsiveFn: func() bool { return responsive },
			setResponsiveFn: func(v bool) {
				responsive = v
				applyLayout(true)
			},
			widthFn: func() float32 { return currentWidth },
			setWidthFn: func(width float32) {
				if math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
					return
				}
				if width < 0 {
					width = 0
				}
				currentWidth = width
				preferParentWidth = width <= 0
				applyLayout(true)
			},
			refreshFn: func() { applyLayout(true) },
		})
	}
	return root
}
