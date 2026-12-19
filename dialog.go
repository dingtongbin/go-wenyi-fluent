// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi"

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

// ContentDialog builds a Fluent 2 modal dialog following
// useDialogSurfaceStyles.styles.ts: centered surface (Background1, 8px radius,
// 24px padding, shadow64, max width 600px), Subtitle1 title, Body1 message,
// optional custom body content and right-aligned OK/Cancel buttons. A
// full-parent scrim uses colorBackgroundOverlay and follows the native Modal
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
	if scrim.Valid() {
		_ = scrim.SetVisible(false)
	}

	modalStyle := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		Width(width).
		MaxWidth(maxWidth).
		Padding(metrics.Padding).
		Background(p.Background1).
		BorderWidth(metrics.BorderWidth).
		BorderColor(clearStroke).
		Radius(metrics.Radius)
	modalStyle = p.applyShadow(modalStyle, metrics.Elevation)
	el := wenyi.NewModal(parent, "", "", modalStyle, roleStyle(Body1, p.Foreground1, fonts))

	content := wenyi.NewColumn(el, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).
		Gap(metrics.ContentGap).
		FlexShrink(0))
	if props.Title != "" {
		_ = wenyi.NewText(content, props.Title,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100).FlexShrink(0),
			roleStyle(metrics.TitleRole, p.Foreground1, fonts))
	}
	if props.Message != "" {
		_ = wenyi.NewText(content, props.Message,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100).FlexShrink(0),
			roleStyle(metrics.MessageRole, p.Foreground1, fonts))
	}
	if props.Body != nil {
		body := wenyi.NewColumn(content, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			FlexShrink(0).
			Gap(SpacingS))
		props.Body(body)
	}
	if !props.HideCancel || !props.HideConfirm {
		actions := wenyi.NewRow(content, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyEnd).
			Gap(metrics.ActionsGap).
			FlexShrink(0).
			MarginTRBL(metrics.ActionsMarginT, 0, 0, 0))
		if !props.HideCancel {
			label := props.CancelLabel
			if label == "" {
				label = "Cancel"
			}
			k.Button(actions, label, ButtonSecondary, OnClick(func(*wenyi.Element) {
				_ = el.SetOpen(false)
				if props.OnCancel != nil {
					props.OnCancel(el)
				}
			}))
		}
		if !props.HideConfirm {
			label := props.ConfirmLabel
			if label == "" {
				label = "OK"
			}
			k.Button(actions, label, ButtonPrimary, OnClick(func(*wenyi.Element) {
				_ = el.SetOpen(false)
				if props.OnConfirm != nil {
					props.OnConfirm(el)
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
