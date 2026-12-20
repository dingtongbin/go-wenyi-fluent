// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// DividerProps configures k.Divider and the registered "<namespace>.divider"
// factory. The native wenyi.Divider intrinsic size spans the full available
// axis (width 100% horizontal, height 100% vertical); vertical dividers
// therefore need a bounded-height parent such as a fixed-height Row.
type DividerProps struct {
	Vertical   bool
	Inset      bool
	Appearance DividerAppearance
	Thickness  float32
	// DebugName overrides the component root debug name.
	DebugName string
}

// DividerOption configures k.Divider.
type DividerOption interface{ applyDivider(*DividerProps) }

// Divider builds a Fluent 2 divider with native wenyi.Divider. Line colors
// follow useDividerStyles.styles.ts: default NeutralStroke2, brand
// BrandStroke1, subtle NeutralStroke3 and strong NeutralStroke1. Inset
// horizontal dividers wrap the native line in a 12px padded host so the line
// is shortened by insetSpacing without relying on margin plus 100% width.
func (k *Kit) Divider(parent *wenyi.Element, opts ...DividerOption) *wenyi.Element {
	props := DividerProps{Appearance: DividerDefault}
	for _, opt := range opts {
		if opt != nil {
			opt.applyDivider(&props)
		}
	}
	return k.buildDivider(parent, props)
}

func (k *Kit) buildDivider(parent *wenyi.Element, props DividerProps) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "divider", props.DebugName)
	metrics := k.design.Metrics.Divider
	color := p.Stroke2
	switch props.Appearance {
	case DividerBrand:
		color = p.BrandStroke1
	case DividerSubtle:
		color = p.Stroke3
	case DividerStrong:
		color = p.Stroke1
	}
	thickness := props.Thickness
	if thickness <= 0 {
		thickness = metrics.Thickness
	}
	if !props.Inset {
		el := wenyi.NewDivider(parent, props.Vertical, thickness, color, wenyi.NewStyle().FlexShrink(0))
		setElementDebugName(el, debugRoot)
		return el
	}
	if props.Vertical {
		wrapStyle := wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			PaddingTRBL(metrics.Inset, 0, metrics.Inset, 0).
			AlignSelf(wenyi.AlignStretch).
			FlexShrink(0)
		wrap := wenyi.NewColumn(parent, wrapStyle)
		setElementDebugName(wrap, debugChildName(debugRoot, "host"))
		el := wenyi.NewDivider(wrap, true, thickness, color, wenyi.NewStyle().FlexShrink(0))
		setElementDebugName(el, debugRoot)
		return el
	}
	wrapStyle := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).
		PaddingTRBL(0, metrics.Inset, 0, metrics.Inset).
		FlexShrink(0)
	wrap := wenyi.NewColumn(parent, wrapStyle)
	setElementDebugName(wrap, debugChildName(debugRoot, "host"))
	el := wenyi.NewDivider(wrap, false, thickness, color, wenyi.NewStyle().FlexShrink(0))
	setElementDebugName(el, debugRoot)
	return el
}
