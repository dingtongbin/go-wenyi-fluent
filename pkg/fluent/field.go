// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// FieldProps configures k.Field and the registered "<namespace>.field"
// factory. Control is invoked with the control-slot column so the caller can
// add inputs before the hint or validation message.
type FieldProps struct {
	Label    string
	Hint     string
	Error    string
	Required bool
	Width    float32
	Grow     bool
	Gap      float32
	Control  func(slot *wenyi.Element)
	// DebugName overrides the component root debug name.
	DebugName string
}

// FieldOption configures k.Field.
type FieldOption interface{ applyField(*FieldProps) }

type fieldErrorOption string

func (o fieldErrorOption) applyField(p *FieldProps) { p.Error = string(o) }

// ErrorText sets a red validation message shown below the control slot.
func ErrorText(text string) fieldErrorOption { return fieldErrorOption(text) }

// Field builds a Fluent 2 field: an optional Body1Strong label (with an
// asterisk for Required), the control slot populated by control, and an
// optional Caption1 hint or error message. Spacing follows
// useFieldStyles.styles.ts.
func (k *Kit) Field(parent *wenyi.Element, label string, control func(slot *wenyi.Element), opts ...FieldOption) *wenyi.Element {
	props := FieldProps{Label: label, Control: control}
	for _, opt := range opts {
		if opt != nil {
			opt.applyField(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	return k.buildField(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildField(parent *wenyi.Element, props FieldProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "field", props.DebugName)
	metrics := k.design.Metrics.Field
	style := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		Gap(props.Gap).
		FlexShrink(0)
	if props.Grow {
		style = style.FlexGrow(1).FlexShrink(1)
	}
	if props.Width > 0 {
		style = style.Width(props.Width)
	}
	root := wenyi.NewColumn(parent, style)
	setElementDebugName(root, debugRoot)
	if props.Label != "" {
		labelText := props.Label
		if props.Required {
			labelText += metrics.RequiredMarker
		}
		label := wenyi.NewText(root, labelText,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100).
				PaddingTRBL(metrics.LabelPadV, 0, metrics.LabelPadV, 0).
				MarginTRBL(0, 0, metrics.LabelMarginB, 0).FlexShrink(0),
			roleStyle(Body1Strong, p.Foreground1, fonts))
		setElementDebugName(label, debugChildName(debugRoot, "label"))
	}
	message := props.Error
	msgColor := p.PaletteRedForeground1
	if message == "" {
		message = props.Hint
		msgColor = p.Foreground3
	}
	if props.Control != nil {
		slot := wenyi.NewColumn(root, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			FlexShrink(0).
			Gap(metrics.SlotGap))
		setElementDebugName(slot, debugChildName(debugRoot, "slot"))
		props.Control(slot)
	}
	if message != "" {
		msg := wenyi.NewText(root, message,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100).
				MarginTRBL(metrics.HintMarginT, 0, 0, 0).FlexShrink(0),
			roleStyle(Caption1, msgColor, fonts))
		setElementDebugName(msg, debugChildName(debugRoot, "message"))
	}
	return root
}
