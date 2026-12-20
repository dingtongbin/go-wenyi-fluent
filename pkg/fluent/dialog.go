// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// DialogProps configures k.ContentDialog and the registered
// "<namespace>.dialog" factory.
type DialogProps struct {
	Title        string
	Message      string
	ConfirmLabel string
	CancelLabel  string
	Width        float32
	MaxWidth     float32
	Open         bool
	HideCancel   bool
	HideConfirm  bool
	Body         func(body *wenyi.Element)
	OnConfirm    func(*wenyi.Element)
	OnCancel     func(*wenyi.Element)
	// DebugName overrides the component root debug name.
	DebugName string
}

// DialogOption configures k.ContentDialog.
type DialogOption interface{ applyDialog(*DialogProps) }

// Public lifecycle event ids used for the scrim sync, from the public
// wenyi_components.h header (WY_EVENT_OPENED / WY_EVENT_CLOSED, class 13).
const (
	eventOpened         uint32 = 0x0106
	eventClosed         uint32 = 0x0107
	eventClassLifecycle uint32 = 13
)

// ContentDialog builds a Windows 11 WinUI 3 ContentDialog: a centered surface
// using the WinUI 3 ContentDialog resource colors (SolidBackgroundFillColorBase
// body and footer, LayerFillColorAlt content layer, SurfaceStrokeColorDefault
// 1px border, OverlayCornerRadius 8, shadow64), a 24px padded title/message/
// body region with Subtitle1 title and Body1 content, and a 24px padded command
// space with equal-width Primary (left) and Secondary/Close (right) buttons.
// A full-parent scrim uses colorBackgroundOverlay and follows the native Modal
// open/close lifecycle events. Use el.SetOpen(true/false) or el.Show()/Hide().
func (k *Kit) ContentDialog(parent *wenyi.Element, title, message string, opts ...DialogOption) *wenyi.Element {
	props := DialogProps{Title: title, Message: message}
	for _, opt := range opts {
		if opt != nil {
			opt.applyDialog(&props)
		}
	}
	if title != "" {
		props.Title = title
	}
	if message != "" {
		props.Message = message
	}
	return k.buildDialog(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildDialog(parent *wenyi.Element, props DialogProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "dialog", props.DebugName)
	res := p.WinUI()
	metrics := k.design.Metrics.Dialog
	width := props.Width
	if width <= 0 {
		width = metrics.DefaultWidth
	}
	maxWidth := props.MaxWidth
	if maxWidth <= 0 {
		maxWidth = metrics.MaxWidth
	}

	// Scrim sits below the native modal (z-index 40) and above page content.
	scrimStyle := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Absolute().Left(0).Top(0).
		WidthPercent(100).HeightPercent(100).
		Background(p.BackgroundOverlay).
		ZIndex(38)
	scrim := wenyi.NewContainer(parent, scrimStyle)
	setElementDebugName(scrim, debugChildName(debugRoot, "scrim"))
	if scrim.Valid() {
		_ = scrim.SetVisible(false)
	}

	// The public Modal substitutes a 12px padding when the style padding is
	// exactly zero. A 0.01px inset avoids that fallback so the WinUI 3 content
	// layer and command space reach the dialog border with their own 24px
	// padding (no visible inner frame or layout shift).
	const modalZeroPaddingInset float32 = 0.01
	modalStyle := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		Width(width).
		MaxWidth(maxWidth).
		Padding(modalZeroPaddingInset).
		Background(res.SolidBackgroundBase).
		BorderWidth(metrics.BorderWidth).
		BorderColor(res.SurfaceStrokeDefault).
		Radius(metrics.Radius).
		Overflow(wenyi.OverflowHidden)
	modalStyle = p.applyShadow(modalStyle, metrics.Elevation)
	el := wenyi.NewModal(parent, "", "", modalStyle, roleStyle(Body1, res.TextPrimary, fonts))
	setElementDebugName(el, debugRoot)

	// Top content layer: LayerFillColorAlt over the dialog base with a 1px
	// bottom separator (CardStrokeColorDefault) like the WinUI 3 template.
	content := wenyi.NewColumn(el, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).
		Padding(metrics.Padding).
		Gap(metrics.ContentGap).
		Background(res.LayerFillAlt).
		BorderWidthTRBL(0, 0, metrics.BorderWidth, 0).
		BorderColor(res.CardStroke).
		FlexShrink(0))
	setElementDebugName(content, debugChildName(debugRoot, "content"))
	if props.Title != "" {
		title := wenyi.NewText(content, props.Title,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100).FlexShrink(0),
			roleStyle(metrics.TitleRole, res.TextPrimary, fonts))
		setElementDebugName(title, debugChildName(debugRoot, "title"))
	}
	if props.Message != "" {
		message := wenyi.NewText(content, props.Message,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100).FlexShrink(0),
			roleStyle(metrics.MessageRole, res.TextPrimary, fonts))
		setElementDebugName(message, debugChildName(debugRoot, "message"))
	}
	if props.Body != nil {
		body := wenyi.NewColumn(content, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			FlexShrink(0).
			Gap(SpacingS))
		setElementDebugName(body, debugChildName(debugRoot, "body"))
		props.Body(body)
	}
	if !props.HideCancel || !props.HideConfirm {
		actions := wenyi.NewRow(el, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			WidthPercent(100).
			Padding(metrics.Padding).
			Gap(metrics.ActionsGap).
			Background(res.SolidBackgroundBase).
			FlexShrink(0))
		setElementDebugName(actions, debugChildName(debugRoot, "actions"))
		// WinUI 3 ContentDialog command space: equal-width stretched buttons,
		// Primary on the left and Secondary/Close on the right. The outer
		// dialog width is explicit, so each button gets the exact column width
		// instead of relying on intrinsic content widths.
		buttonCount := float32(1)
		if !props.HideConfirm && !props.HideCancel {
			buttonCount = 2
		}
		innerWidth := width - 2*metrics.BorderWidth - 2*modalZeroPaddingInset - 2*metrics.Padding
		buttonWidth := innerWidth
		if buttonCount > 1 {
			buttonWidth = (innerWidth - metrics.ActionsGap*(buttonCount-1)) / buttonCount
		}
		if !props.HideConfirm {
			label := props.ConfirmLabel
			if label == "" {
				label = "OK"
			}
			k.Button(actions, label, ButtonPrimary, Width(buttonWidth),
				DebugName(debugChildName(debugRoot, "confirm")),
				OnClick(func(*wenyi.Element) {
					_ = el.SetOpen(false)
					if props.OnConfirm != nil {
						props.OnConfirm(el)
					}
				}))
		}
		if !props.HideCancel {
			label := props.CancelLabel
			if label == "" {
				label = "Cancel"
			}
			k.Button(actions, label, ButtonSecondary, Width(buttonWidth),
				DebugName(debugChildName(debugRoot, "cancel")),
				OnClick(func(*wenyi.Element) {
					_ = el.SetOpen(false)
					if props.OnCancel != nil {
						props.OnCancel(el)
					}
				}))
		}
	}

	if scrim.Valid() {
		lifecycle := wenyi.EventClassMask(eventClassLifecycle)
		_, _ = el.Subscribe(lifecycle, eventOpened, func(wenyi.Event) { _ = scrim.SetVisible(true) })
		_, _ = el.Subscribe(lifecycle, eventClosed, func(wenyi.Event) { _ = scrim.SetVisible(false) })
	}
	if props.Open {
		_ = el.SetOpen(true)
	}
	return el
}
