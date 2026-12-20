// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// StackProps configures k.Row and k.Column (and their registered factories
// "<namespace>.row" and "<namespace>.column").
type StackProps struct {
	Width       float32
	Height      float32
	MinWidth    float32
	MaxWidth    float32
	MinHeight   float32
	MaxHeight   float32
	Grow        bool
	Padding     float32
	paddingSet  bool
	paddingBox  paddingOption
	Gap         float32
	Background  wenyi.Color
	Radius      float32
	BorderWidth float32
	BorderColor wenyi.Color
	AlignItems  wenyi.Align
	alignSet    bool
	Justify     wenyi.Justify
	justifySet  bool
	// DebugName overrides the component root debug name.
	DebugName string
}

// RowOption configures k.Row.
type RowOption interface{ applyRow(*StackProps) }

// ColumnOption configures k.Column.
type ColumnOption interface{ applyColumn(*StackProps) }

func stackStyle(props StackProps, row bool) wenyi.Style {
	s := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		Gap(props.Gap).
		FlexShrink(0)
	if row {
		s = s.Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter)
	} else {
		s = s.AlignItems(wenyi.AlignStretch)
	}
	if props.alignSet {
		s = s.AlignItems(props.AlignItems)
	}
	if props.justifySet {
		s = s.JustifyContent(props.Justify)
	}
	if props.paddingSet {
		s = s.PaddingTRBL(props.paddingBox.top, props.paddingBox.right, props.paddingBox.bottom, props.paddingBox.left)
	} else if props.Padding > 0 {
		s = s.Padding(props.Padding)
	}
	if props.Width > 0 {
		s = s.Width(props.Width)
	}
	if props.Height > 0 {
		s = s.Height(props.Height)
	}
	if props.MinWidth > 0 {
		s = s.MinWidth(props.MinWidth)
	}
	if props.MaxWidth > 0 {
		s = s.MaxWidth(props.MaxWidth)
	}
	if props.MinHeight > 0 {
		s = s.MinHeight(props.MinHeight)
	}
	if props.MaxHeight > 0 {
		s = s.MaxHeight(props.MaxHeight)
	}
	if props.Background.A != 0 {
		s = s.Background(props.Background)
	}
	if props.Radius > 0 {
		s = s.Radius(props.Radius)
	}
	if props.BorderWidth > 0 {
		s = s.BorderWidth(props.BorderWidth).BorderColor(props.BorderColor)
	}
	if props.Grow {
		s = s.FlexGrow(1).FlexShrink(1)
	}
	return s
}

func (k *Kit) buildRow(parent *wenyi.Element, props StackProps) *wenyi.Element {
	el := wenyi.NewRow(parent, stackStyle(props, true))
	setElementDebugName(el, componentDebugName(k, "row", props.DebugName))
	return el
}

func (k *Kit) buildColumn(parent *wenyi.Element, props StackProps) *wenyi.Element {
	el := wenyi.NewColumn(parent, stackStyle(props, false))
	setElementDebugName(el, componentDebugName(k, "column", props.DebugName))
	return el
}

// Row builds a Fluent layout row (flex row container) from native wenyi
// primitives. It has no intrinsic visual styling: gap, padding, background,
// border, radius and sizing come from explicit options.
func (k *Kit) Row(parent *wenyi.Element, opts ...RowOption) *wenyi.Element {
	props := StackProps{}
	for _, opt := range opts {
		if opt != nil {
			opt.applyRow(&props)
		}
	}
	return k.buildRow(parent, props)
}

// Column builds a Fluent layout column (flex column container).
func (k *Kit) Column(parent *wenyi.Element, opts ...ColumnOption) *wenyi.Element {
	props := StackProps{}
	for _, opt := range opts {
		if opt != nil {
			opt.applyColumn(&props)
		}
	}
	return k.buildColumn(parent, props)
}
