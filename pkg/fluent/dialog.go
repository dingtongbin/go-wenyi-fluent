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
	// OnConfirm runs once per confirm action: the Primary footer button,
	// Enter on a focused Modal, native Confirm() or an accessibility activate.
	OnConfirm func(*wenyi.Element)
	// OnCancel runs once per cancel action: the Secondary/Close footer button,
	// Escape, a backdrop click, native Cancel() or programmatic Cancel().
	// Programmatic SetOpen(false) closes the dialog and hides the scrim without
	// invoking OnConfirm or OnCancel.
	OnCancel func(*wenyi.Element)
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
	scrimStyle = k.withMotion(scrimStyle, wenyi.StyleTransitionOpacity|wenyi.StyleTransitionBackground,
		k.design.Motion.LongMS, k.design.Motion.Decelerate)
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
	modalStyle = k.withMotion(modalStyle, wenyi.StyleTransitionOpacity|wenyi.StyleTransitionTransform,
		k.design.Motion.LongMS, k.design.Motion.Decelerate)
	el := wenyi.NewModal(parent, "", "", modalStyle, roleStyle(Body1, res.TextPrimary, fonts))
	setElementDebugName(el, debugRoot)
	_ = el.SetA11y(wenyi.A11yRoleDialog, props.Title, props.Message)
	// WinUI 3 ContentDialog dismisses on Escape and on a backdrop click. The
	// native Modal exposes those policies as explicit properties; both route
	// through WY_ACTION_CANCEL and emit WY_EVENT_CANCELED before WY_EVENT_CLOSED.
	_ = el.SetCloseOnEscape(true)
	_ = el.SetCloseOnBackdrop(true)

	// closeHandled prevents a duplicate confirm/cancel activation from firing
	// the Fluent callback twice during one open cycle.
	var closeHandled bool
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
					// Route through the native Modal confirm action so the
					// activation event is the single source for OnConfirm and
					// the footer button can never double-fire the callback.
					if err := el.Confirm(); err != nil {
						_ = el.SetOpen(false)
						if props.OnConfirm != nil {
							props.OnConfirm(el)
						}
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
					// Route through the native Modal cancel action so Escape,
					// backdrop clicks, the footer button and programmatic
					// Cancel share one OnCancel path without double firing.
					if err := el.Cancel(); err != nil {
						_ = el.SetOpen(false)
						if props.OnCancel != nil {
							props.OnCancel(el)
						}
					}
				}))
		}
	}

	lifecycle := wenyi.EventClassMask(eventClassLifecycle)
	activation := wenyi.EventClassMask(wenyi.EventClassActivation)
	var restoreEl *wenyi.Element
	_, _ = el.Subscribe(lifecycle, eventOpened, func(wenyi.Event) {
		closeHandled = false
		if rootEl := findSceneRoot(parent); rootEl != nil && rootEl.Valid() {
			if focused := findFocusedElement(rootEl); focused != nil && focused.Valid() &&
				!popoverSubtreeContains(el, focused.Handle()) {
				restoreEl = focused
			}
		}
		if scrim.Valid() {
			_ = scrim.SetVisible(true)
		}
	})
	_, _ = el.Subscribe(lifecycle, eventClosed, func(wenyi.Event) {
		closeHandled = false
		if scrim.Valid() {
			_ = scrim.SetVisible(false)
		}
		if restoreEl != nil && restoreEl.Valid() && restoreEl.Enabled() {
			_ = restoreEl.Focus()
		}
		restoreEl = nil
	})
	// Native Modal activation events are the single callback source: the
	// confirm/cancel footer buttons invoke WY_ACTION_CONFIRM/WY_ACTION_CANCEL,
	// Escape and backdrop clicks invoke WY_ACTION_CANCEL, Enter or an a11y
	// activate on the modal invokes WY_ACTION_CONFIRM, and programmatic
	// Confirm()/Cancel() invoke the matching action. Programmatic
	// SetOpen(false) emits only WY_EVENT_CLOSED, so it closes and hides the
	// scrim without firing either callback. closeHandled guards duplicate
	// activation delivery for one open cycle.
	_, _ = el.Subscribe(activation, wenyi.EventConfirmed, func(wenyi.Event) {
		if closeHandled || !el.Open() {
			return
		}
		closeHandled = true
		if props.OnConfirm != nil {
			props.OnConfirm(el)
		}
	})
	_, _ = el.Subscribe(activation, wenyi.EventCanceled, func(wenyi.Event) {
		if closeHandled || !el.Open() {
			return
		}
		closeHandled = true
		if props.OnCancel != nil {
			props.OnCancel(el)
		}
	})
	if props.Open {
		_ = el.SetOpen(true)
	}
	return el
}
