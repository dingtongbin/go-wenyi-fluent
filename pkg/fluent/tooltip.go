// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// TooltipProps configures k.Tooltip and the registered "<namespace>.tooltip"
// factory.
type TooltipProps struct {
	Text         string
	Anchor       *wenyi.Element
	Inverted     bool
	DelayMS      int64
	MaxWidth     float32
	Elevation    int
	elevationSet bool
	Background   wenyi.Color
	// DebugName overrides the component root debug name.
	DebugName string
}

// TooltipOption configures k.Tooltip.
type TooltipOption interface{ applyTooltip(*TooltipProps) }

// Tooltip builds a Fluent 2 tooltip on native wenyi.Tooltip. The native
// overlay owns hover-delay open/close via the anchor property; colors, 4px
// radius, 4/11/6/11 padding and Caption1 typography follow
// useTooltipStyles.styles.ts. Use Anchor(btn) to attach it and el.Tick or the
// native hover flow to drive visibility; el.SetOpen(true) opens it directly.
func (k *Kit) Tooltip(parent *wenyi.Element, text string, opts ...TooltipOption) *wenyi.Element {
	props := TooltipProps{Text: text}
	for _, opt := range opts {
		if opt != nil {
			opt.applyTooltip(&props)
		}
	}
	if text != "" {
		props.Text = text
	}
	return k.buildTooltip(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildTooltip(parent *wenyi.Element, props TooltipProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "tooltip", props.DebugName)
	res := p.WinUI()
	metrics := k.design.Metrics.Tooltip
	maxWidth := props.MaxWidth
	if maxWidth <= 0 {
		maxWidth = metrics.MaxWidth
	}
	bg := p.Background1
	fg := p.Foreground1
	if props.Inverted {
		bg = p.BackgroundStatic
		fg = p.ForegroundStaticInverted
	}
	if props.Background.A != 0 {
		bg = props.Background
	}
	level := metrics.Elevation
	if props.elevationSet {
		level = props.Elevation
	}
	// WinUI 3 ToolTip chrome: 4px radius, 9/6/9/8 padding, 320px max width,
	// 1px SurfaceStrokeColorFlyout border and shadow8 elevation.
	style := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		PaddingTRBL(metrics.PaddingTop, metrics.PaddingRight, metrics.PaddingBottom, metrics.PaddingLeft).
		Background(bg).
		BorderWidth(metrics.BorderWidth).
		BorderColor(res.SurfaceStrokeFlyout).
		Radius(metrics.Radius).
		MaxWidth(maxWidth)
	style = p.applyShadow(style, level)
	style = k.withMotion(style, wenyi.StyleTransitionOpacity|wenyi.StyleTransitionBackground,
		k.design.Motion.MediumMS, k.design.Motion.Decelerate)
	ts := roleStyle(Caption1, fg, fonts)
	el := wenyi.NewTooltip(parent, props.Text, style, ts)
	setElementDebugName(el, debugRoot)
	_ = el.SetA11y(wenyi.A11yRoleTooltip, props.Text, "")
	// Native Tooltip labels are created with fixed light ink; push the Fluent
	// tooltip text style (palette foreground, Caption1, loaded font).
	_ = el.SetTextStyle(ts)
	if props.Anchor != nil && props.Anchor.Valid() {
		if err := el.SetAnchor(props.Anchor); err != nil && el.Err() != nil {
			// The anchor remains optional; rejections surface through Err().
			_ = err
		}
	}
	if props.DelayMS > 0 {
		_ = el.SetDelayMS(props.DelayMS)
	}
	return el
}
