// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"fmt"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

type runtimeDefSpec struct {
	component RuntimeComponent
	props     []wenyi.FieldSpec
	state     []wenyi.FieldSpec
	slots     []wenyi.SlotSpec
	policy    wenyi.ComponentUpdatePolicy
	build     func(wenyi.ComponentBuildContext, RuntimeHandlers, *RuntimeComponents) (*wenyi.Element, error)
}

func rtStringField(key uint64, name string) wenyi.FieldSpec {
	return wenyi.FieldSpec{Key: key, Kind: wenyi.KindString, Name: name}
}
func rtBoolField(key uint64, name string) wenyi.FieldSpec {
	return wenyi.FieldSpec{Key: key, Kind: wenyi.KindBool, Name: name}
}
func rtI64Field(key uint64, name string) wenyi.FieldSpec {
	return wenyi.FieldSpec{Key: key, Kind: wenyi.KindInt64, Name: name}
}
func rtF64Field(key uint64, name string) wenyi.FieldSpec {
	return wenyi.FieldSpec{Key: key, Kind: wenyi.KindFloat64, Name: name}
}
func rtColorField(key uint64, name string) wenyi.FieldSpec {
	return wenyi.FieldSpec{Key: key, Kind: wenyi.KindColor, Name: name}
}

func rtAString(key uint64, value string) wenyi.AppValue {
	return wenyi.AppValue{Key: key, Value: wenyi.StringValue(value)}
}
func rtABool(key uint64, value bool) wenyi.AppValue {
	return wenyi.AppValue{Key: key, Value: wenyi.BoolValue(value)}
}
func rtAI64(key uint64, value int64) wenyi.AppValue {
	return wenyi.AppValue{Key: key, Value: wenyi.IntValue(value)}
}
func rtAF64(key uint64, value float64) wenyi.AppValue {
	return wenyi.AppValue{Key: key, Value: wenyi.FloatValue(value)}
}
func rtAColor(key uint64, value wenyi.Color) wenyi.AppValue {
	return wenyi.AppValue{Key: key, Value: wenyi.ColorValue(value)}
}

func rtPropString(rc *RuntimeComponents, inst wenyi.ComponentInstance, key uint64) string {
	value, err := rc.comps.GetProp(inst, key)
	if err != nil || value.Kind != wenyi.KindString {
		return ""
	}
	return value.String
}

func rtPropBool(rc *RuntimeComponents, inst wenyi.ComponentInstance, key uint64) bool {
	value, err := rc.comps.GetProp(inst, key)
	if err != nil || value.Kind != wenyi.KindBool {
		return false
	}
	return value.Bool
}

func rtPropi64(rc *RuntimeComponents, inst wenyi.ComponentInstance, key uint64) int64 {
	value, err := rc.comps.GetProp(inst, key)
	if err != nil || value.Kind != wenyi.KindInt64 {
		return 0
	}
	return value.Int64
}

func rtPropF64(rc *RuntimeComponents, inst wenyi.ComponentInstance, key uint64) float64 {
	value, err := rc.comps.GetProp(inst, key)
	if err != nil || value.Kind != wenyi.KindFloat64 {
		return 0
	}
	return value.Float64
}

func rtPropColor(rc *RuntimeComponents, inst wenyi.ComponentInstance, key uint64) wenyi.Color {
	value, err := rc.comps.GetProp(inst, key)
	if err != nil || value.Kind != wenyi.KindColor {
		return wenyi.Color{}
	}
	return value.Color
}

func rtPropF32(rc *RuntimeComponents, inst wenyi.ComponentInstance, key uint64) float32 {
	return float32(rtPropF64(rc, inst, key))
}

// ---------------------------------------------------------------------------
// Prop encoders shared by typed create helpers and RuntimeProps.
// ---------------------------------------------------------------------------

func encodeTextProps(p TextProps) ([]wenyi.AppValue, RuntimeHandlers) {
	wrap := true
	if p.NoWrap {
		wrap = false
	} else if p.wrapSet {
		wrap = p.Wrap
	}
	return []wenyi.AppValue{
		rtAString(RuntimePropText, p.Text),
		rtAString(RuntimePropRole, string(p.Role)),
		rtAColor(RuntimePropColor, p.Color),
		rtABool(RuntimePropWrap, wrap),
		rtABool(RuntimePropSelectable, p.Selectable),
		rtAI64(RuntimePropAlign, int64(p.Align)),
		rtAF64(RuntimePropWidth, float64(p.Width)),
		rtABool(RuntimePropGrow, p.Grow),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{}
}

func encodeButtonProps(p ButtonProps) ([]wenyi.AppValue, RuntimeHandlers) {
	size := p.Size
	if size == "" {
		size = SizeMedium
	}
	return []wenyi.AppValue{
		rtAString(RuntimePropLabel, p.Label),
		rtAString(RuntimePropAppearance, string(p.Appearance)),
		rtAString(RuntimePropSize, string(size)),
		rtAString(RuntimePropIcon, p.Icon),
		rtAF64(RuntimePropWidth, float64(p.Width)),
		rtAF64(RuntimePropMinWidth, float64(p.MinWidth)),
		rtAF64(RuntimePropMaxWidth, float64(p.MaxWidth)),
		rtAF64(RuntimePropHeight, float64(p.Height)),
		rtABool(RuntimePropGrow, p.Grow),
		rtABool(RuntimePropDisabled, p.Disabled),
		rtABool(RuntimePropAlignStart, p.AlignStart),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{OnClick: p.OnClick}
}

func encodeIconButtonProps(p ButtonProps) ([]wenyi.AppValue, RuntimeHandlers) {
	size := p.Size
	if size == "" {
		size = SizeMedium
	}
	return []wenyi.AppValue{
		rtAString(RuntimePropLabel, p.Label),
		rtAString(RuntimePropAppearance, string(p.Appearance)),
		rtAString(RuntimePropSize, string(size)),
		rtAF64(RuntimePropWidth, float64(p.Width)),
		rtAF64(RuntimePropHeight, float64(p.Height)),
		rtABool(RuntimePropGrow, p.Grow),
		rtABool(RuntimePropDisabled, p.Disabled),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{OnClick: p.OnClick}
}

func encodeTextBoxProps(p TextBoxProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return []wenyi.AppValue{
		rtAString(RuntimePropValue, p.Value),
		rtAString(RuntimePropPlaceholder, p.Placeholder),
		rtAString(RuntimePropSize, string(p.Size)),
		rtAF64(RuntimePropWidth, float64(p.Width)),
		rtAF64(RuntimePropMinWidth, float64(p.MinWidth)),
		rtABool(RuntimePropGrow, p.Grow),
		rtABool(RuntimePropDisabled, p.Disabled),
		rtABool(RuntimePropReadOnly, p.ReadOnly),
		rtABool(RuntimePropInvalid, p.Invalid),
		rtAString(RuntimePropLeadingIcon, p.LeadingIcon),
		rtAString(RuntimePropTrailingIcon, p.TrailingIcon),
		rtABool(RuntimePropClearButton, p.ClearButton),
		rtAString(RuntimePropClearLabel, p.ClearLabel),
		rtAString(RuntimePropTrailingActionIcon, p.TrailingActionIcon),
		rtAString(RuntimePropTrailingActionLabel, p.TrailingActionLabel),
		rtABool(RuntimePropRTL, p.RTL),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{OnTextChange: p.OnChange, OnTrailingAction: p.OnTrailingAction}
}

func encodeTextAreaProps(p TextAreaProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return []wenyi.AppValue{
		rtAString(RuntimePropValue, p.Value),
		rtAString(RuntimePropPlaceholder, p.Placeholder),
		rtAString(RuntimePropSize, string(p.Size)),
		rtAF64(RuntimePropWidth, float64(p.Width)),
		rtAF64(RuntimePropMinWidth, float64(p.MinWidth)),
		rtAF64(RuntimePropMinHeight, float64(p.MinHeight)),
		rtAF64(RuntimePropHeight, float64(p.Height)),
		rtAF64(RuntimePropMaxHeight, float64(p.MaxHeight)),
		rtABool(RuntimePropGrow, p.Grow),
		rtABool(RuntimePropDisabled, p.Disabled),
		rtABool(RuntimePropReadOnly, p.ReadOnly),
		rtABool(RuntimePropInvalid, p.Invalid),
		rtAString(RuntimePropLeadingIcon, p.LeadingIcon),
		rtAString(RuntimePropTrailingIcon, p.TrailingIcon),
		rtABool(RuntimePropClearButton, p.ClearButton),
		rtAString(RuntimePropClearLabel, p.ClearLabel),
		rtAString(RuntimePropTrailingActionIcon, p.TrailingActionIcon),
		rtAString(RuntimePropTrailingActionLabel, p.TrailingActionLabel),
		rtABool(RuntimePropRTL, p.RTL),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{OnTextChange: p.OnChange, OnTrailingAction: p.OnTrailingAction}
}

func encodeCheckboxProps(p CheckboxProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return []wenyi.AppValue{
		rtAString(RuntimePropLabel, p.Label),
		rtABool(RuntimePropChecked, p.Checked),
		rtABool(RuntimePropIndeterminate, p.Indeterminate),
		rtAString(RuntimePropSize, string(p.Size)),
		rtABool(RuntimePropDisabled, p.Disabled),
		rtAColor(RuntimePropSurface, p.Surface),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{OnChange: p.OnChange}
}

func encodeRadioProps(p RadioProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return []wenyi.AppValue{
		rtAString(RuntimePropLabel, p.Label),
		rtABool(RuntimePropChecked, p.Checked),
		rtAI64(RuntimePropGroup, p.Group),
		rtAString(RuntimePropSize, string(p.Size)),
		rtABool(RuntimePropDisabled, p.Disabled),
		rtAColor(RuntimePropSurface, p.Surface),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{OnChange: p.OnChange}
}

func encodeSwitchProps(p SwitchProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return []wenyi.AppValue{
		rtAString(RuntimePropLabel, p.Label),
		rtABool(RuntimePropChecked, p.Checked),
		rtAString(RuntimePropSize, string(p.Size)),
		rtABool(RuntimePropDisabled, p.Disabled),
		rtAColor(RuntimePropSurface, p.Surface),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{OnChange: p.OnChange}
}

func encodeSliderProps(p SliderProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return []wenyi.AppValue{
		rtAF64(RuntimePropValue, p.Value),
		rtAF64(RuntimePropMin, p.Min),
		rtAF64(RuntimePropMax, p.Max),
		rtAF64(RuntimePropStep, p.Step),
		rtAString(RuntimePropSize, string(p.Size)),
		rtAF64(RuntimePropWidth, float64(p.Width)),
		rtAF64(RuntimePropMinWidth, float64(p.MinWidth)),
		rtABool(RuntimePropGrow, p.Grow),
		rtABool(RuntimePropDisabled, p.Disabled),
		rtAColor(RuntimePropSurface, p.Surface),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{OnValueChange: p.OnValueChange}
}

func encodeProgressBarProps(p ProgressBarProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return []wenyi.AppValue{
		rtAF64(RuntimePropProgress, p.Progress),
		rtABool(RuntimePropVertical, p.Vertical),
		rtABool(RuntimePropIndeterminate, p.Indeterminate),
		rtAString(RuntimePropTone, string(p.Tone)),
		rtAString(RuntimePropThickness, string(p.Thickness)),
		rtAF64(RuntimePropWidth, float64(p.Width)),
		rtAF64(RuntimePropMinWidth, float64(p.MinWidth)),
		rtAF64(RuntimePropHeight, float64(p.Height)),
		rtAF64(RuntimePropMinHeight, float64(p.MinHeight)),
		rtABool(RuntimePropGrow, p.Grow),
		rtAColor(RuntimePropSurface, p.Surface),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{OnValueChange: p.OnValueChange}
}

func encodeSpinnerProps(p SpinnerProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return []wenyi.AppValue{
		rtAF64(RuntimePropExtent, float64(p.Size)),
		rtAString(RuntimePropSize, string(p.sizeName)),
		rtABool(RuntimePropInverted, p.Inverted),
		rtAColor(RuntimePropSurface, p.Surface),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{}
}

func encodeBadgeProps(p BadgeProps) ([]wenyi.AppValue, RuntimeHandlers) {
	appearance := p.Appearance
	if appearance == "" {
		appearance = BadgeFilled
	}
	color := p.Color
	if color == "" {
		color = BadgeBrand
	}
	return []wenyi.AppValue{
		rtAString(RuntimePropText, p.Text),
		rtAString(RuntimePropSize, string(p.Size)),
		rtAString(RuntimePropColor, string(color)),
		rtAString(RuntimePropAppearance, string(appearance)),
		rtAString(RuntimePropShape, string(p.Shape)),
		rtAString(RuntimePropIcon, p.Icon),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{}
}

func encodeDividerProps(p DividerProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return []wenyi.AppValue{
		rtABool(RuntimePropVertical, p.Vertical),
		rtABool(RuntimePropInset, p.Inset),
		rtAString(RuntimePropAppearance, string(p.Appearance)),
		rtAF64(RuntimePropThickness, float64(p.Thickness)),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{}
}

func encodeCardProps(p CardProps) ([]wenyi.AppValue, RuntimeHandlers) {
	padding := p.Padding
	if p.paddingSet {
		padding = p.paddingBox.top
	}
	elevation := int64(-1)
	if p.elevationSet || p.Elevation > 0 {
		elevation = int64(p.Elevation)
	}
	appearance := p.Appearance
	if appearance == "" {
		appearance = CardFilled
	}
	size := p.Size
	if size == "" {
		size = SizeMedium
	}
	return []wenyi.AppValue{
		rtAString(RuntimePropSize, string(size)),
		rtAString(RuntimePropAppearance, string(appearance)),
		rtAF64(RuntimePropWidth, float64(p.Width)),
		rtAF64(RuntimePropMinWidth, float64(p.MinWidth)),
		rtAF64(RuntimePropMaxWidth, float64(p.MaxWidth)),
		rtAF64(RuntimePropHeight, float64(p.Height)),
		rtAF64(RuntimePropMinHeight, float64(p.MinHeight)),
		rtAF64(RuntimePropMaxHeight, float64(p.MaxHeight)),
		rtABool(RuntimePropGrow, p.Grow),
		rtAF64(RuntimePropPadding, float64(padding)),
		rtAF64(RuntimePropGap, float64(p.Gap)),
		rtAI64(RuntimePropElevation, elevation),
		rtABool(RuntimePropInteractive, p.Interactive),
		rtABool(RuntimePropSelected, p.Selected),
		rtAColor(RuntimePropBackground, p.Background),
		rtAF64(RuntimePropRadius, float64(p.Radius)),
		rtAF64(RuntimePropBorderWidth, float64(p.BorderWidth)),
		rtAColor(RuntimePropBorderColor, p.BorderColor),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{OnClick: p.OnClick}
}

func encodeSurfaceProps(p SurfaceProps) ([]wenyi.AppValue, RuntimeHandlers) {
	padding := p.Padding
	if p.paddingSet {
		padding = p.paddingBox.top
	}
	radius := float64(-1)
	if p.radiusSet || p.Radius > 0 {
		radius = float64(p.Radius)
	}
	elevation := int64(-1)
	if p.elevationSet || p.Elevation > 0 {
		elevation = int64(p.Elevation)
	}
	return []wenyi.AppValue{
		rtAF64(RuntimePropWidth, float64(p.Width)),
		rtAF64(RuntimePropHeight, float64(p.Height)),
		rtAF64(RuntimePropMinWidth, float64(p.MinWidth)),
		rtAF64(RuntimePropMaxWidth, float64(p.MaxWidth)),
		rtAF64(RuntimePropMinHeight, float64(p.MinHeight)),
		rtAF64(RuntimePropMaxHeight, float64(p.MaxHeight)),
		rtABool(RuntimePropGrow, p.Grow),
		rtAF64(RuntimePropPadding, float64(padding)),
		rtAF64(RuntimePropGap, float64(p.Gap)),
		rtAColor(RuntimePropBackground, p.Background),
		rtAF64(RuntimePropRadius, radius),
		rtAF64(RuntimePropBorderWidth, float64(p.BorderWidth)),
		rtAColor(RuntimePropBorderColor, p.BorderColor),
		rtAI64(RuntimePropElevation, elevation),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{}
}

func encodeStackProps(p StackProps, row bool) ([]wenyi.AppValue, RuntimeHandlers) {
	align := p.AlignItems
	if !p.alignSet {
		if row {
			align = wenyi.AlignCenter
		} else {
			align = wenyi.AlignStretch
		}
	}
	justify := p.Justify
	if !p.justifySet {
		justify = wenyi.JustifyStart
	}
	padding := p.Padding
	if p.paddingSet {
		padding = p.paddingBox.top
	}
	return []wenyi.AppValue{
		rtAF64(RuntimePropWidth, float64(p.Width)),
		rtAF64(RuntimePropHeight, float64(p.Height)),
		rtAF64(RuntimePropMinWidth, float64(p.MinWidth)),
		rtAF64(RuntimePropMaxWidth, float64(p.MaxWidth)),
		rtAF64(RuntimePropMinHeight, float64(p.MinHeight)),
		rtAF64(RuntimePropMaxHeight, float64(p.MaxHeight)),
		rtABool(RuntimePropGrow, p.Grow),
		rtAF64(RuntimePropPadding, float64(padding)),
		rtAF64(RuntimePropGap, float64(p.Gap)),
		rtAColor(RuntimePropBackground, p.Background),
		rtAF64(RuntimePropRadius, float64(p.Radius)),
		rtAF64(RuntimePropBorderWidth, float64(p.BorderWidth)),
		rtAColor(RuntimePropBorderColor, p.BorderColor),
		rtAI64(RuntimePropAlignItems, int64(align)),
		rtAI64(RuntimePropJustify, int64(justify)),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{}
}

func encodeFieldProps(p FieldProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return []wenyi.AppValue{
		rtAString(RuntimePropLabel, p.Label),
		rtAString(RuntimePropHint, p.Hint),
		rtAString(RuntimePropError, p.Error),
		rtABool(RuntimePropRequired, p.Required),
		rtAF64(RuntimePropWidth, float64(p.Width)),
		rtABool(RuntimePropGrow, p.Grow),
		rtAF64(RuntimePropGap, float64(p.Gap)),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{Control: p.Control}
}

func encodeInfoBarProps(p InfoBarProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return []wenyi.AppValue{
		rtAString(RuntimePropTitle, p.Title),
		rtAString(RuntimePropMessage, p.Message),
		rtAString(RuntimePropTone, string(p.Tone)),
		rtABool(RuntimePropDismissible, p.Dismissible),
		rtAF64(RuntimePropWidth, float64(p.Width)),
		rtABool(RuntimePropGrow, p.Grow),
		rtAF64(RuntimePropPadding, float64(p.Padding)),
		rtAF64(RuntimePropGap, float64(p.Gap)),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{OnDismiss: p.OnDismiss, OnClick: p.OnClick}
}

func encodeTabsProps(p TabsProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return []wenyi.AppValue{
		rtAI64(RuntimePropSelectedTab, int64(p.Selected)),
		rtAString(RuntimePropSize, string(p.Size)),
		rtAF64(RuntimePropWidth, float64(p.Width)),
		rtAF64(RuntimePropMinWidth, float64(p.MinWidth)),
		rtABool(RuntimePropGrow, p.Grow),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{Tabs: append([]TabItem(nil), p.Tabs...), OnTabSelect: p.OnSelect, OnTabsReady: p.OnReady}
}

func encodeDialogProps(p DialogProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return []wenyi.AppValue{
		rtAString(RuntimePropTitle, p.Title),
		rtAString(RuntimePropMessage, p.Message),
		rtAF64(RuntimePropWidth, float64(p.Width)),
		rtAF64(RuntimePropMaxWidth, float64(p.MaxWidth)),
		rtABool(RuntimePropOpen, p.Open),
		rtABool(RuntimePropHideCancel, p.HideCancel),
		rtABool(RuntimePropHideConfirm, p.HideConfirm),
		rtAString(RuntimePropConfirmLabel, p.ConfirmLabel),
		rtAString(RuntimePropCancelLabel, p.CancelLabel),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{DialogBody: p.Body, OnConfirm: p.OnConfirm, OnCancel: p.OnCancel}
}

func encodeTooltipProps(p TooltipProps) ([]wenyi.AppValue, RuntimeHandlers) {
	elevation := int64(-1)
	if p.elevationSet || p.Elevation > 0 {
		elevation = int64(p.Elevation)
	}
	return []wenyi.AppValue{
		rtAString(RuntimePropText, p.Text),
		rtABool(RuntimePropInverted, p.Inverted),
		rtAI64(RuntimePropDelayMS, p.DelayMS),
		rtAF64(RuntimePropMaxWidth, float64(p.MaxWidth)),
		rtAI64(RuntimePropElevation, elevation),
		rtAColor(RuntimePropBackground, p.Background),
		rtAString(RuntimePropDebugName, p.DebugName),
	}, RuntimeHandlers{Anchor: p.Anchor}
}

// RuntimeProps encodes typed Fluent props for component into keyed runtime
// values accepted by CreateOn and SetProps. props may be the matching props
// struct or a pointer to it.
func RuntimeProps(component RuntimeComponent, props any) ([]wenyi.AppValue, error) {
	pick := func(want string) error {
		if want == "" {
			return nil
		}
		return fmt.Errorf("fluent: RuntimeProps: unsupported props type %T for %s", props, want)
	}
	switch component {
	case RuntimeText:
		if v, ok := props.(TextProps); ok {
			values, _ := encodeTextProps(v)
			return values, nil
		} else if v, ok := props.(*TextProps); ok && v != nil {
			values, _ := encodeTextProps(*v)
			return values, nil
		}
		return nil, pick("text")
	case RuntimeButton:
		if v, ok := props.(ButtonProps); ok {
			values, _ := encodeButtonProps(v)
			return values, nil
		} else if v, ok := props.(*ButtonProps); ok && v != nil {
			values, _ := encodeButtonProps(*v)
			return values, nil
		}
		return nil, pick("button")
	case RuntimeIconButton:
		if v, ok := props.(ButtonProps); ok {
			values, _ := encodeIconButtonProps(v)
			return values, nil
		} else if v, ok := props.(*ButtonProps); ok && v != nil {
			values, _ := encodeIconButtonProps(*v)
			return values, nil
		}
		return nil, pick("iconbutton")
	case RuntimeTextBox:
		if v, ok := props.(TextBoxProps); ok {
			values, _ := encodeTextBoxProps(v)
			return values, nil
		} else if v, ok := props.(*TextBoxProps); ok && v != nil {
			values, _ := encodeTextBoxProps(*v)
			return values, nil
		}
		return nil, pick("textbox")
	case RuntimeTextArea:
		if v, ok := props.(TextAreaProps); ok {
			values, _ := encodeTextAreaProps(v)
			return values, nil
		} else if v, ok := props.(*TextAreaProps); ok && v != nil {
			values, _ := encodeTextAreaProps(*v)
			return values, nil
		}
		return nil, pick("textarea")
	case RuntimeCheckbox:
		if v, ok := props.(CheckboxProps); ok {
			values, _ := encodeCheckboxProps(v)
			return values, nil
		} else if v, ok := props.(*CheckboxProps); ok && v != nil {
			values, _ := encodeCheckboxProps(*v)
			return values, nil
		}
		return nil, pick("checkbox")
	case RuntimeRadio:
		if v, ok := props.(RadioProps); ok {
			values, _ := encodeRadioProps(v)
			return values, nil
		} else if v, ok := props.(*RadioProps); ok && v != nil {
			values, _ := encodeRadioProps(*v)
			return values, nil
		}
		return nil, pick("radio")
	case RuntimeSwitch, RuntimeToggle:
		if v, ok := props.(SwitchProps); ok {
			values, _ := encodeSwitchProps(v)
			return values, nil
		} else if v, ok := props.(*SwitchProps); ok && v != nil {
			values, _ := encodeSwitchProps(*v)
			return values, nil
		}
		return nil, pick("switch")
	case RuntimeSlider:
		if v, ok := props.(SliderProps); ok {
			values, _ := encodeSliderProps(v)
			return values, nil
		} else if v, ok := props.(*SliderProps); ok && v != nil {
			values, _ := encodeSliderProps(*v)
			return values, nil
		}
		return nil, pick("slider")
	case RuntimeProgressBar:
		if v, ok := props.(ProgressBarProps); ok {
			values, _ := encodeProgressBarProps(v)
			return values, nil
		} else if v, ok := props.(*ProgressBarProps); ok && v != nil {
			values, _ := encodeProgressBarProps(*v)
			return values, nil
		}
		return nil, pick("progressbar")
	case RuntimeSpinner:
		if v, ok := props.(SpinnerProps); ok {
			values, _ := encodeSpinnerProps(v)
			return values, nil
		} else if v, ok := props.(*SpinnerProps); ok && v != nil {
			values, _ := encodeSpinnerProps(*v)
			return values, nil
		}
		return nil, pick("spinner")
	case RuntimeBadge:
		if v, ok := props.(BadgeProps); ok {
			values, _ := encodeBadgeProps(v)
			return values, nil
		} else if v, ok := props.(*BadgeProps); ok && v != nil {
			values, _ := encodeBadgeProps(*v)
			return values, nil
		}
		return nil, pick("badge")
	case RuntimeDivider:
		if v, ok := props.(DividerProps); ok {
			values, _ := encodeDividerProps(v)
			return values, nil
		} else if v, ok := props.(*DividerProps); ok && v != nil {
			values, _ := encodeDividerProps(*v)
			return values, nil
		}
		return nil, pick("divider")
	case RuntimeCard:
		if v, ok := props.(CardProps); ok {
			values, _ := encodeCardProps(v)
			return values, nil
		} else if v, ok := props.(*CardProps); ok && v != nil {
			values, _ := encodeCardProps(*v)
			return values, nil
		}
		return nil, pick("card")
	case RuntimeSurface:
		if v, ok := props.(SurfaceProps); ok {
			values, _ := encodeSurfaceProps(v)
			return values, nil
		} else if v, ok := props.(*SurfaceProps); ok && v != nil {
			values, _ := encodeSurfaceProps(*v)
			return values, nil
		}
		return nil, pick("surface")
	case RuntimeRow, RuntimeColumn:
		if v, ok := props.(StackProps); ok {
			values, _ := encodeStackProps(v, component == RuntimeRow)
			return values, nil
		} else if v, ok := props.(*StackProps); ok && v != nil {
			values, _ := encodeStackProps(*v, component == RuntimeRow)
			return values, nil
		}
		return nil, pick("stack")
	case RuntimeField:
		if v, ok := props.(FieldProps); ok {
			values, _ := encodeFieldProps(v)
			return values, nil
		} else if v, ok := props.(*FieldProps); ok && v != nil {
			values, _ := encodeFieldProps(*v)
			return values, nil
		}
		return nil, pick("field")
	case RuntimeInfoBar:
		if v, ok := props.(InfoBarProps); ok {
			values, _ := encodeInfoBarProps(v)
			return values, nil
		} else if v, ok := props.(*InfoBarProps); ok && v != nil {
			values, _ := encodeInfoBarProps(*v)
			return values, nil
		}
		return nil, pick("infobar")
	case RuntimeTabs:
		if v, ok := props.(TabsProps); ok {
			values, _ := encodeTabsProps(v)
			return values, nil
		} else if v, ok := props.(*TabsProps); ok && v != nil {
			values, _ := encodeTabsProps(*v)
			return values, nil
		}
		return nil, pick("tabs")
	case RuntimeDialog:
		if v, ok := props.(DialogProps); ok {
			values, _ := encodeDialogProps(v)
			return values, nil
		} else if v, ok := props.(*DialogProps); ok && v != nil {
			values, _ := encodeDialogProps(*v)
			return values, nil
		}
		return nil, pick("dialog")
	case RuntimeTooltip:
		if v, ok := props.(TooltipProps); ok {
			values, _ := encodeTooltipProps(v)
			return values, nil
		} else if v, ok := props.(*TooltipProps); ok && v != nil {
			values, _ := encodeTooltipProps(*v)
			return values, nil
		}
		return nil, pick("tooltip")
	}
	return nil, fmt.Errorf("fluent: RuntimeProps: unknown component %q", component)
}

// rc encoder adapters.

func (rc *RuntimeComponents) textValues(p TextProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeTextProps(p)
}
func (rc *RuntimeComponents) buttonValues(p ButtonProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeButtonProps(p)
}
func (rc *RuntimeComponents) iconButtonValues(p ButtonProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeIconButtonProps(p)
}
func (rc *RuntimeComponents) textBoxValues(p TextBoxProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeTextBoxProps(p)
}
func (rc *RuntimeComponents) textAreaValues(p TextAreaProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeTextAreaProps(p)
}
func (rc *RuntimeComponents) checkboxValues(p CheckboxProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeCheckboxProps(p)
}
func (rc *RuntimeComponents) radioValues(p RadioProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeRadioProps(p)
}
func (rc *RuntimeComponents) switchValues(p SwitchProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeSwitchProps(p)
}
func (rc *RuntimeComponents) sliderValues(p SliderProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeSliderProps(p)
}
func (rc *RuntimeComponents) progressBarValues(p ProgressBarProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeProgressBarProps(p)
}
func (rc *RuntimeComponents) spinnerValues(p SpinnerProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeSpinnerProps(p)
}
func (rc *RuntimeComponents) badgeValues(p BadgeProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeBadgeProps(p)
}
func (rc *RuntimeComponents) dividerValues(p DividerProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeDividerProps(p)
}
func (rc *RuntimeComponents) cardValues(p CardProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeCardProps(p)
}
func (rc *RuntimeComponents) surfaceValues(p SurfaceProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeSurfaceProps(p)
}
func (rc *RuntimeComponents) fieldValues(p FieldProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeFieldProps(p)
}
func (rc *RuntimeComponents) infoBarValues(p InfoBarProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeInfoBarProps(p)
}
func (rc *RuntimeComponents) tabsValues(p TabsProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeTabsProps(p)
}
func (rc *RuntimeComponents) dialogValues(p DialogProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeDialogProps(p)
}
func (rc *RuntimeComponents) tooltipValues(p TooltipProps) ([]wenyi.AppValue, RuntimeHandlers) {
	return encodeTooltipProps(p)
}

// ---------------------------------------------------------------------------
// Definition schemas and builders.
// ---------------------------------------------------------------------------

func runtimeDefSpecs(rc *RuntimeComponents) []runtimeDefSpec {
	k := rc.kit
	build := func(fn func(wenyi.ComponentBuildContext, RuntimeHandlers, *RuntimeComponents) (*wenyi.Element, error), policy wenyi.ComponentUpdatePolicy, props []wenyi.FieldSpec, state []wenyi.FieldSpec, slots []wenyi.SlotSpec) runtimeDefSpec {
		return runtimeDefSpec{props: props, state: state, slots: slots, policy: policy, build: fn}
	}
	parentOf := func(ctx wenyi.ComponentBuildContext) (*wenyi.Element, error) {
		parent := ctx.ParentElement()
		if !parent.Valid() {
			return nil, parent.Err()
		}
		return parent, nil
	}

	textSpec := build(func(ctx wenyi.ComponentBuildContext, _ RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		wrap := rtPropBool(rc, ctx.Instance, RuntimePropWrap)
		props := TextProps{
			Text:       rtPropString(rc, ctx.Instance, RuntimePropText),
			Role:       TextRole(rtPropString(rc, ctx.Instance, RuntimePropRole)),
			Color:      rtPropColor(rc, ctx.Instance, RuntimePropColor),
			Wrap:       wrap,
			wrapSet:    true,
			Align:      wenyi.TextAlign(rtPropi64(rc, ctx.Instance, RuntimePropAlign)),
			Width:      rtPropF32(rc, ctx.Instance, RuntimePropWidth),
			Grow:       rtPropBool(rc, ctx.Instance, RuntimePropGrow),
			Selectable: rtPropBool(rc, ctx.Instance, RuntimePropSelectable),
			DebugName:  rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		if props.Role == "" {
			props.Role = Body1
		}
		return k.buildText(parent, props, k.fontsFor(parent)), nil
	}, wenyi.ComponentUpdateRebuild, []wenyi.FieldSpec{
		rtStringField(RuntimePropText, "text"), rtStringField(RuntimePropRole, "role"),
		rtColorField(RuntimePropColor, "color"), rtBoolField(RuntimePropWrap, "wrap"),
		rtBoolField(RuntimePropSelectable, "selectable"),
		rtI64Field(RuntimePropAlign, "align"), rtF64Field(RuntimePropWidth, "width"),
		rtBoolField(RuntimePropGrow, "grow"), rtStringField(RuntimePropDebugName, "debug_name"),
	}, nil, nil)
	textSpec.component = RuntimeText

	buttonSpec := build(func(ctx wenyi.ComponentBuildContext, _ RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		props := ButtonProps{
			Label:      rtPropString(rc, ctx.Instance, RuntimePropLabel),
			Appearance: ButtonAppearance(rtPropString(rc, ctx.Instance, RuntimePropAppearance)),
			Size:       Size(rtPropString(rc, ctx.Instance, RuntimePropSize)),
			Icon:       rtPropString(rc, ctx.Instance, RuntimePropIcon),
			Width:      rtPropF32(rc, ctx.Instance, RuntimePropWidth),
			MinWidth:   rtPropF32(rc, ctx.Instance, RuntimePropMinWidth),
			MaxWidth:   rtPropF32(rc, ctx.Instance, RuntimePropMaxWidth),
			Height:     rtPropF32(rc, ctx.Instance, RuntimePropHeight),
			Grow:       rtPropBool(rc, ctx.Instance, RuntimePropGrow),
			Disabled:   rtPropBool(rc, ctx.Instance, RuntimePropDisabled),
			AlignStart: rtPropBool(rc, ctx.Instance, RuntimePropAlignStart),
			DebugName:  rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		if props.Appearance == "" {
			props.Appearance = ButtonSecondary
		}
		props.OnClick = func(el *wenyi.Element) { rc.dispatchClick(ctx.Instance, el) }
		return k.buildButton(parent, props, k.fontsFor(parent)), nil
	}, wenyi.ComponentUpdateRebuild, []wenyi.FieldSpec{
		rtStringField(RuntimePropLabel, "label"), rtStringField(RuntimePropAppearance, "appearance"),
		rtStringField(RuntimePropSize, "size"), rtStringField(RuntimePropIcon, "icon"),
		rtF64Field(RuntimePropWidth, "width"), rtF64Field(RuntimePropMinWidth, "min_width"),
		rtF64Field(RuntimePropMaxWidth, "max_width"), rtF64Field(RuntimePropHeight, "height"),
		rtBoolField(RuntimePropGrow, "grow"), rtBoolField(RuntimePropDisabled, "disabled"),
		rtBoolField(RuntimePropAlignStart, "align_start"), rtStringField(RuntimePropDebugName, "debug_name"),
	}, nil, nil)
	buttonSpec.component = RuntimeButton

	iconButtonSpec := build(func(ctx wenyi.ComponentBuildContext, _ RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		props := ButtonProps{
			Label:      rtPropString(rc, ctx.Instance, RuntimePropLabel),
			Appearance: ButtonAppearance(rtPropString(rc, ctx.Instance, RuntimePropAppearance)),
			Size:       Size(rtPropString(rc, ctx.Instance, RuntimePropSize)),
			Width:      rtPropF32(rc, ctx.Instance, RuntimePropWidth),
			Height:     rtPropF32(rc, ctx.Instance, RuntimePropHeight),
			Grow:       rtPropBool(rc, ctx.Instance, RuntimePropGrow),
			Disabled:   rtPropBool(rc, ctx.Instance, RuntimePropDisabled),
			DebugName:  rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		if props.Appearance == "" {
			props.Appearance = ButtonSubtle
		}
		recipe := k.design.ButtonRecipe(props.Appearance, normalizeSize(props.Size))
		if props.Width <= 0 {
			props.Width = recipe.Height
		}
		if props.Height <= 0 {
			props.Height = recipe.Height
		}
		props.OnClick = func(el *wenyi.Element) { rc.dispatchClick(ctx.Instance, el) }
		return k.buildIconButton(parent, props, recipe, k.fontsFor(parent)), nil
	}, wenyi.ComponentUpdateRebuild, []wenyi.FieldSpec{
		rtStringField(RuntimePropLabel, "label"), rtStringField(RuntimePropAppearance, "appearance"),
		rtStringField(RuntimePropSize, "size"), rtF64Field(RuntimePropWidth, "width"),
		rtF64Field(RuntimePropHeight, "height"), rtBoolField(RuntimePropGrow, "grow"),
		rtBoolField(RuntimePropDisabled, "disabled"), rtStringField(RuntimePropDebugName, "debug_name"),
	}, nil, nil)
	iconButtonSpec.component = RuntimeIconButton

	textBoxSpec := build(func(ctx wenyi.ComponentBuildContext, cfg RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		props := TextBoxProps{
			Value:               rtPropString(rc, ctx.Instance, RuntimePropValue),
			Placeholder:         rtPropString(rc, ctx.Instance, RuntimePropPlaceholder),
			Size:                Size(rtPropString(rc, ctx.Instance, RuntimePropSize)),
			Width:               rtPropF32(rc, ctx.Instance, RuntimePropWidth),
			MinWidth:            rtPropF32(rc, ctx.Instance, RuntimePropMinWidth),
			Grow:                rtPropBool(rc, ctx.Instance, RuntimePropGrow),
			Disabled:            rtPropBool(rc, ctx.Instance, RuntimePropDisabled),
			ReadOnly:            rtPropBool(rc, ctx.Instance, RuntimePropReadOnly),
			Invalid:             rtPropBool(rc, ctx.Instance, RuntimePropInvalid),
			LeadingIcon:         rtPropString(rc, ctx.Instance, RuntimePropLeadingIcon),
			TrailingIcon:        rtPropString(rc, ctx.Instance, RuntimePropTrailingIcon),
			ClearButton:         rtPropBool(rc, ctx.Instance, RuntimePropClearButton),
			ClearLabel:          rtPropString(rc, ctx.Instance, RuntimePropClearLabel),
			TrailingActionIcon:  rtPropString(rc, ctx.Instance, RuntimePropTrailingActionIcon),
			TrailingActionLabel: rtPropString(rc, ctx.Instance, RuntimePropTrailingActionLabel),
			RTL:                 rtPropBool(rc, ctx.Instance, RuntimePropRTL),
			DebugName:           rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		props.OnChange = func(v string) { rc.dispatchTextChange(ctx.Instance, v) }
		if cfg.OnTrailingAction != nil {
			props.OnTrailingAction = cfg.OnTrailingAction
		}
		return k.buildTextBox(parent, props, k.fontsFor(parent)), nil
	}, wenyi.ComponentUpdateBindOnly, []wenyi.FieldSpec{
		rtStringField(RuntimePropValue, "value"), rtStringField(RuntimePropPlaceholder, "placeholder"),
		rtStringField(RuntimePropSize, "size"), rtF64Field(RuntimePropWidth, "width"),
		rtF64Field(RuntimePropMinWidth, "min_width"), rtBoolField(RuntimePropGrow, "grow"),
		rtBoolField(RuntimePropDisabled, "disabled"), rtBoolField(RuntimePropReadOnly, "read_only"),
		rtBoolField(RuntimePropInvalid, "invalid"),
		rtStringField(RuntimePropLeadingIcon, "leading_icon"), rtStringField(RuntimePropTrailingIcon, "trailing_icon"),
		rtBoolField(RuntimePropClearButton, "clear_button"), rtStringField(RuntimePropClearLabel, "clear_label"),
		rtStringField(RuntimePropTrailingActionIcon, "trailing_action_icon"),
		rtStringField(RuntimePropTrailingActionLabel, "trailing_action_label"),
		rtBoolField(RuntimePropRTL, "rtl"), rtStringField(RuntimePropDebugName, "debug_name"),
	}, nil, nil)
	textBoxSpec.component = RuntimeTextBox

	textAreaSpec := build(func(ctx wenyi.ComponentBuildContext, cfg RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		props := TextAreaProps{
			Value:               rtPropString(rc, ctx.Instance, RuntimePropValue),
			Placeholder:         rtPropString(rc, ctx.Instance, RuntimePropPlaceholder),
			Size:                Size(rtPropString(rc, ctx.Instance, RuntimePropSize)),
			Width:               rtPropF32(rc, ctx.Instance, RuntimePropWidth),
			MinWidth:            rtPropF32(rc, ctx.Instance, RuntimePropMinWidth),
			MinHeight:           rtPropF32(rc, ctx.Instance, RuntimePropMinHeight),
			Height:              rtPropF32(rc, ctx.Instance, RuntimePropHeight),
			MaxHeight:           rtPropF32(rc, ctx.Instance, RuntimePropMaxHeight),
			Grow:                rtPropBool(rc, ctx.Instance, RuntimePropGrow),
			Disabled:            rtPropBool(rc, ctx.Instance, RuntimePropDisabled),
			ReadOnly:            rtPropBool(rc, ctx.Instance, RuntimePropReadOnly),
			Invalid:             rtPropBool(rc, ctx.Instance, RuntimePropInvalid),
			LeadingIcon:         rtPropString(rc, ctx.Instance, RuntimePropLeadingIcon),
			TrailingIcon:        rtPropString(rc, ctx.Instance, RuntimePropTrailingIcon),
			ClearButton:         rtPropBool(rc, ctx.Instance, RuntimePropClearButton),
			ClearLabel:          rtPropString(rc, ctx.Instance, RuntimePropClearLabel),
			TrailingActionIcon:  rtPropString(rc, ctx.Instance, RuntimePropTrailingActionIcon),
			TrailingActionLabel: rtPropString(rc, ctx.Instance, RuntimePropTrailingActionLabel),
			RTL:                 rtPropBool(rc, ctx.Instance, RuntimePropRTL),
			DebugName:           rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		props.OnChange = func(v string) { rc.dispatchTextChange(ctx.Instance, v) }
		if cfg.OnTrailingAction != nil {
			props.OnTrailingAction = cfg.OnTrailingAction
		}
		return k.buildTextArea(parent, props, k.fontsFor(parent)), nil
	}, wenyi.ComponentUpdateBindOnly, []wenyi.FieldSpec{
		rtStringField(RuntimePropValue, "value"), rtStringField(RuntimePropPlaceholder, "placeholder"),
		rtStringField(RuntimePropSize, "size"), rtF64Field(RuntimePropWidth, "width"),
		rtF64Field(RuntimePropMinWidth, "min_width"), rtF64Field(RuntimePropMinHeight, "min_height"),
		rtF64Field(RuntimePropHeight, "height"), rtF64Field(RuntimePropMaxHeight, "max_height"),
		rtBoolField(RuntimePropGrow, "grow"), rtBoolField(RuntimePropDisabled, "disabled"),
		rtBoolField(RuntimePropReadOnly, "read_only"), rtBoolField(RuntimePropInvalid, "invalid"),
		rtStringField(RuntimePropLeadingIcon, "leading_icon"), rtStringField(RuntimePropTrailingIcon, "trailing_icon"),
		rtBoolField(RuntimePropClearButton, "clear_button"), rtStringField(RuntimePropClearLabel, "clear_label"),
		rtStringField(RuntimePropTrailingActionIcon, "trailing_action_icon"),
		rtStringField(RuntimePropTrailingActionLabel, "trailing_action_label"),
		rtBoolField(RuntimePropRTL, "rtl"),
		rtStringField(RuntimePropDebugName, "debug_name"),
	}, nil, nil)
	textAreaSpec.component = RuntimeTextArea

	checkboxSpec := build(func(ctx wenyi.ComponentBuildContext, _ RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		props := CheckboxProps{
			Label:         rtPropString(rc, ctx.Instance, RuntimePropLabel),
			Checked:       rtPropBool(rc, ctx.Instance, RuntimePropChecked),
			Indeterminate: rtPropBool(rc, ctx.Instance, RuntimePropIndeterminate),
			Size:          Size(rtPropString(rc, ctx.Instance, RuntimePropSize)),
			Disabled:      rtPropBool(rc, ctx.Instance, RuntimePropDisabled),
			Surface:       rtPropColor(rc, ctx.Instance, RuntimePropSurface),
			DebugName:     rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		props.OnChange = func(v bool) { rc.dispatchChange(ctx.Instance, v) }
		return k.buildCheckbox(parent, props, k.fontsFor(parent)), nil
	}, wenyi.ComponentUpdateBindOnly, []wenyi.FieldSpec{
		rtStringField(RuntimePropLabel, "label"), rtBoolField(RuntimePropChecked, "checked"),
		rtBoolField(RuntimePropIndeterminate, "indeterminate"), rtStringField(RuntimePropSize, "size"),
		rtBoolField(RuntimePropDisabled, "disabled"), rtColorField(RuntimePropSurface, "surface"),
		rtStringField(RuntimePropDebugName, "debug_name"),
	}, nil, nil)
	checkboxSpec.component = RuntimeCheckbox

	radioSpec := build(func(ctx wenyi.ComponentBuildContext, _ RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		props := RadioProps{
			Label:     rtPropString(rc, ctx.Instance, RuntimePropLabel),
			Checked:   rtPropBool(rc, ctx.Instance, RuntimePropChecked),
			Group:     rtPropi64(rc, ctx.Instance, RuntimePropGroup),
			Size:      Size(rtPropString(rc, ctx.Instance, RuntimePropSize)),
			Disabled:  rtPropBool(rc, ctx.Instance, RuntimePropDisabled),
			Surface:   rtPropColor(rc, ctx.Instance, RuntimePropSurface),
			DebugName: rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		props.OnChange = func(v bool) { rc.dispatchChange(ctx.Instance, v) }
		return k.buildRadio(parent, props, k.fontsFor(parent)), nil
	}, wenyi.ComponentUpdateBindOnly, []wenyi.FieldSpec{
		rtStringField(RuntimePropLabel, "label"), rtBoolField(RuntimePropChecked, "checked"),
		rtI64Field(RuntimePropGroup, "group"), rtStringField(RuntimePropSize, "size"),
		rtBoolField(RuntimePropDisabled, "disabled"), rtColorField(RuntimePropSurface, "surface"),
		rtStringField(RuntimePropDebugName, "debug_name"),
	}, nil, nil)
	radioSpec.component = RuntimeRadio

	switchBuilder := func(debugComponent string) func(wenyi.ComponentBuildContext, RuntimeHandlers, *RuntimeComponents) (*wenyi.Element, error) {
		return func(ctx wenyi.ComponentBuildContext, _ RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
			parent, err := parentOf(ctx)
			if err != nil {
				return nil, err
			}
			props := SwitchProps{
				Label:          rtPropString(rc, ctx.Instance, RuntimePropLabel),
				Checked:        rtPropBool(rc, ctx.Instance, RuntimePropChecked),
				Size:           Size(rtPropString(rc, ctx.Instance, RuntimePropSize)),
				Disabled:       rtPropBool(rc, ctx.Instance, RuntimePropDisabled),
				Surface:        rtPropColor(rc, ctx.Instance, RuntimePropSurface),
				DebugName:      rtPropString(rc, ctx.Instance, RuntimePropDebugName),
				debugComponent: debugComponent,
			}
			props.OnChange = func(v bool) { rc.dispatchChange(ctx.Instance, v) }
			return k.buildSwitch(parent, props, k.fontsFor(parent)), nil
		}
	}
	switchFields := []wenyi.FieldSpec{
		rtStringField(RuntimePropLabel, "label"), rtBoolField(RuntimePropChecked, "checked"),
		rtStringField(RuntimePropSize, "size"), rtBoolField(RuntimePropDisabled, "disabled"),
		rtColorField(RuntimePropSurface, "surface"), rtStringField(RuntimePropDebugName, "debug_name"),
	}
	switchSpec := build(switchBuilder("switch"), wenyi.ComponentUpdateBindOnly, switchFields, nil, nil)
	switchSpec.component = RuntimeSwitch
	toggleSpec := build(switchBuilder("toggle"), wenyi.ComponentUpdateBindOnly, switchFields, nil, nil)
	toggleSpec.component = RuntimeToggle

	sliderSpec := build(func(ctx wenyi.ComponentBuildContext, _ RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		props := SliderProps{
			Value:     rtPropF64(rc, ctx.Instance, RuntimePropValue),
			Min:       rtPropF64(rc, ctx.Instance, RuntimePropMin),
			Max:       rtPropF64(rc, ctx.Instance, RuntimePropMax),
			Step:      rtPropF64(rc, ctx.Instance, RuntimePropStep),
			Size:      Size(rtPropString(rc, ctx.Instance, RuntimePropSize)),
			Width:     rtPropF32(rc, ctx.Instance, RuntimePropWidth),
			MinWidth:  rtPropF32(rc, ctx.Instance, RuntimePropMinWidth),
			Grow:      rtPropBool(rc, ctx.Instance, RuntimePropGrow),
			Disabled:  rtPropBool(rc, ctx.Instance, RuntimePropDisabled),
			Surface:   rtPropColor(rc, ctx.Instance, RuntimePropSurface),
			DebugName: rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		props.OnValueChange = func(v float64) { rc.dispatchValueChange(ctx.Instance, v) }
		return k.buildSlider(parent, props, k.fontsFor(parent)), nil
	}, wenyi.ComponentUpdateBindOnly, []wenyi.FieldSpec{
		rtF64Field(RuntimePropValue, "value"), rtF64Field(RuntimePropMin, "min"),
		rtF64Field(RuntimePropMax, "max"), rtF64Field(RuntimePropStep, "step"),
		rtStringField(RuntimePropSize, "size"), rtF64Field(RuntimePropWidth, "width"),
		rtF64Field(RuntimePropMinWidth, "min_width"), rtBoolField(RuntimePropGrow, "grow"),
		rtBoolField(RuntimePropDisabled, "disabled"), rtColorField(RuntimePropSurface, "surface"),
		rtStringField(RuntimePropDebugName, "debug_name"),
	}, nil, nil)
	sliderSpec.component = RuntimeSlider

	progressSpec := build(func(ctx wenyi.ComponentBuildContext, _ RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		props := ProgressBarProps{
			Progress:      rtPropF64(rc, ctx.Instance, RuntimePropProgress),
			Vertical:      rtPropBool(rc, ctx.Instance, RuntimePropVertical),
			Indeterminate: rtPropBool(rc, ctx.Instance, RuntimePropIndeterminate),
			Tone:          ProgressTone(rtPropString(rc, ctx.Instance, RuntimePropTone)),
			Thickness:     ProgressThickness(rtPropString(rc, ctx.Instance, RuntimePropThickness)),
			Width:         rtPropF32(rc, ctx.Instance, RuntimePropWidth),
			MinWidth:      rtPropF32(rc, ctx.Instance, RuntimePropMinWidth),
			Height:        rtPropF32(rc, ctx.Instance, RuntimePropHeight),
			MinHeight:     rtPropF32(rc, ctx.Instance, RuntimePropMinHeight),
			Grow:          rtPropBool(rc, ctx.Instance, RuntimePropGrow),
			Surface:       rtPropColor(rc, ctx.Instance, RuntimePropSurface),
			DebugName:     rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		props.OnValueChange = func(v float64) { rc.dispatchValueChange(ctx.Instance, v) }
		el, tick := k.buildProgressBarTicked(parent, props)
		if tick != nil {
			rc.setInstanceTicker(ctx.Instance, tick)
		}
		return el, nil
	}, wenyi.ComponentUpdateBindOnly, []wenyi.FieldSpec{
		rtF64Field(RuntimePropProgress, "progress"), rtBoolField(RuntimePropVertical, "vertical"),
		rtBoolField(RuntimePropIndeterminate, "indeterminate"), rtStringField(RuntimePropTone, "tone"),
		rtStringField(RuntimePropThickness, "thickness"), rtF64Field(RuntimePropWidth, "width"),
		rtF64Field(RuntimePropMinWidth, "min_width"), rtF64Field(RuntimePropHeight, "height"),
		rtF64Field(RuntimePropMinHeight, "min_height"), rtBoolField(RuntimePropGrow, "grow"),
		rtColorField(RuntimePropSurface, "surface"), rtStringField(RuntimePropDebugName, "debug_name"),
	}, nil, nil)
	progressSpec.component = RuntimeProgressBar

	spinnerSpec := build(func(ctx wenyi.ComponentBuildContext, _ RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		props := SpinnerProps{
			Size:      rtPropF32(rc, ctx.Instance, RuntimePropExtent),
			Inverted:  rtPropBool(rc, ctx.Instance, RuntimePropInverted),
			Surface:   rtPropColor(rc, ctx.Instance, RuntimePropSurface),
			sizeName:  Size(rtPropString(rc, ctx.Instance, RuntimePropSize)),
			DebugName: rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		return k.buildSpinner(parent, props), nil
	}, wenyi.ComponentUpdateBindOnly, []wenyi.FieldSpec{
		rtF64Field(RuntimePropExtent, "extent"), rtStringField(RuntimePropSize, "size"),
		rtBoolField(RuntimePropInverted, "inverted"), rtColorField(RuntimePropSurface, "surface"),
		rtStringField(RuntimePropDebugName, "debug_name"),
	}, nil, nil)
	spinnerSpec.component = RuntimeSpinner

	badgeSpec := build(func(ctx wenyi.ComponentBuildContext, _ RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		props := BadgeProps{
			Text:       rtPropString(rc, ctx.Instance, RuntimePropText),
			Size:       Size(rtPropString(rc, ctx.Instance, RuntimePropSize)),
			Color:      BadgeColor(rtPropString(rc, ctx.Instance, RuntimePropColor)),
			Appearance: BadgeAppearance(rtPropString(rc, ctx.Instance, RuntimePropAppearance)),
			Shape:      BadgeShape(rtPropString(rc, ctx.Instance, RuntimePropShape)),
			Icon:       rtPropString(rc, ctx.Instance, RuntimePropIcon),
			DebugName:  rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		return k.buildBadge(parent, props, k.fontsFor(parent)), nil
	}, wenyi.ComponentUpdateRebuild, []wenyi.FieldSpec{
		rtStringField(RuntimePropText, "text"), rtStringField(RuntimePropSize, "size"),
		rtStringField(RuntimePropColor, "color"), rtStringField(RuntimePropAppearance, "appearance"),
		rtStringField(RuntimePropShape, "shape"), rtStringField(RuntimePropIcon, "icon"),
		rtStringField(RuntimePropDebugName, "debug_name"),
	}, nil, nil)
	badgeSpec.component = RuntimeBadge

	dividerSpec := build(func(ctx wenyi.ComponentBuildContext, _ RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		props := DividerProps{
			Vertical:   rtPropBool(rc, ctx.Instance, RuntimePropVertical),
			Inset:      rtPropBool(rc, ctx.Instance, RuntimePropInset),
			Appearance: DividerAppearance(rtPropString(rc, ctx.Instance, RuntimePropAppearance)),
			Thickness:  rtPropF32(rc, ctx.Instance, RuntimePropThickness),
			DebugName:  rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		return k.buildDivider(parent, props), nil
	}, wenyi.ComponentUpdateRebuild, []wenyi.FieldSpec{
		rtBoolField(RuntimePropVertical, "vertical"), rtBoolField(RuntimePropInset, "inset"),
		rtStringField(RuntimePropAppearance, "appearance"), rtF64Field(RuntimePropThickness, "thickness"),
		rtStringField(RuntimePropDebugName, "debug_name"),
	}, nil, nil)
	dividerSpec.component = RuntimeDivider

	cardSpec := build(func(ctx wenyi.ComponentBuildContext, _ RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		props := CardProps{
			Size:        Size(rtPropString(rc, ctx.Instance, RuntimePropSize)),
			Appearance:  CardAppearance(rtPropString(rc, ctx.Instance, RuntimePropAppearance)),
			Width:       rtPropF32(rc, ctx.Instance, RuntimePropWidth),
			MinWidth:    rtPropF32(rc, ctx.Instance, RuntimePropMinWidth),
			MaxWidth:    rtPropF32(rc, ctx.Instance, RuntimePropMaxWidth),
			Height:      rtPropF32(rc, ctx.Instance, RuntimePropHeight),
			MinHeight:   rtPropF32(rc, ctx.Instance, RuntimePropMinHeight),
			MaxHeight:   rtPropF32(rc, ctx.Instance, RuntimePropMaxHeight),
			Grow:        rtPropBool(rc, ctx.Instance, RuntimePropGrow),
			Padding:     rtPropF32(rc, ctx.Instance, RuntimePropPadding),
			Gap:         rtPropF32(rc, ctx.Instance, RuntimePropGap),
			Interactive: rtPropBool(rc, ctx.Instance, RuntimePropInteractive),
			Selected:    rtPropBool(rc, ctx.Instance, RuntimePropSelected),
			Background:  rtPropColor(rc, ctx.Instance, RuntimePropBackground),
			Radius:      rtPropF32(rc, ctx.Instance, RuntimePropRadius),
			BorderWidth: rtPropF32(rc, ctx.Instance, RuntimePropBorderWidth),
			BorderColor: rtPropColor(rc, ctx.Instance, RuntimePropBorderColor),
			DebugName:   rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		if elevation := rtPropi64(rc, ctx.Instance, RuntimePropElevation); elevation >= 0 {
			props.Elevation = int(elevation)
			props.elevationSet = true
		}
		if props.Interactive {
			props.OnClick = func(el *wenyi.Element) { rc.dispatchClick(ctx.Instance, el) }
		}
		return k.buildCard(parent, props), nil
	}, wenyi.ComponentUpdateRebuild, []wenyi.FieldSpec{
		rtStringField(RuntimePropSize, "size"), rtStringField(RuntimePropAppearance, "appearance"),
		rtF64Field(RuntimePropWidth, "width"), rtF64Field(RuntimePropMinWidth, "min_width"),
		rtF64Field(RuntimePropMaxWidth, "max_width"), rtF64Field(RuntimePropHeight, "height"),
		rtF64Field(RuntimePropMinHeight, "min_height"), rtF64Field(RuntimePropMaxHeight, "max_height"),
		rtBoolField(RuntimePropGrow, "grow"), rtF64Field(RuntimePropPadding, "padding"),
		rtF64Field(RuntimePropGap, "gap"), rtI64Field(RuntimePropElevation, "elevation"),
		rtBoolField(RuntimePropInteractive, "interactive"), rtBoolField(RuntimePropSelected, "selected"),
		rtColorField(RuntimePropBackground, "background"), rtF64Field(RuntimePropRadius, "radius"),
		rtF64Field(RuntimePropBorderWidth, "border_width"), rtColorField(RuntimePropBorderColor, "border_color"),
		rtStringField(RuntimePropDebugName, "debug_name"),
	}, nil, []wenyi.SlotSpec{
		{Key: RuntimeSlotHeader, Name: "header"},
		{Key: RuntimeSlotBody, Name: "body"},
		{Key: RuntimeSlotFooter, Name: "footer"},
	})
	cardSpec.component = RuntimeCard

	surfaceSpec := build(func(ctx wenyi.ComponentBuildContext, _ RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		props := SurfaceProps{
			Width:       rtPropF32(rc, ctx.Instance, RuntimePropWidth),
			Height:      rtPropF32(rc, ctx.Instance, RuntimePropHeight),
			MinWidth:    rtPropF32(rc, ctx.Instance, RuntimePropMinWidth),
			MaxWidth:    rtPropF32(rc, ctx.Instance, RuntimePropMaxWidth),
			MinHeight:   rtPropF32(rc, ctx.Instance, RuntimePropMinHeight),
			MaxHeight:   rtPropF32(rc, ctx.Instance, RuntimePropMaxHeight),
			Grow:        rtPropBool(rc, ctx.Instance, RuntimePropGrow),
			Padding:     rtPropF32(rc, ctx.Instance, RuntimePropPadding),
			Gap:         rtPropF32(rc, ctx.Instance, RuntimePropGap),
			Background:  rtPropColor(rc, ctx.Instance, RuntimePropBackground),
			BorderWidth: rtPropF32(rc, ctx.Instance, RuntimePropBorderWidth),
			BorderColor: rtPropColor(rc, ctx.Instance, RuntimePropBorderColor),
			DebugName:   rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		if radius := rtPropF64(rc, ctx.Instance, RuntimePropRadius); radius >= 0 {
			props.Radius = float32(radius)
			props.radiusSet = true
		}
		if elevation := rtPropi64(rc, ctx.Instance, RuntimePropElevation); elevation >= 0 {
			props.Elevation = int(elevation)
			props.elevationSet = true
		}
		return k.buildSurface(parent, props), nil
	}, wenyi.ComponentUpdateRebuild, []wenyi.FieldSpec{
		rtF64Field(RuntimePropWidth, "width"), rtF64Field(RuntimePropHeight, "height"),
		rtF64Field(RuntimePropMinWidth, "min_width"), rtF64Field(RuntimePropMaxWidth, "max_width"),
		rtF64Field(RuntimePropMinHeight, "min_height"), rtF64Field(RuntimePropMaxHeight, "max_height"),
		rtBoolField(RuntimePropGrow, "grow"), rtF64Field(RuntimePropPadding, "padding"),
		rtF64Field(RuntimePropGap, "gap"), rtColorField(RuntimePropBackground, "background"),
		rtF64Field(RuntimePropRadius, "radius"), rtF64Field(RuntimePropBorderWidth, "border_width"),
		rtColorField(RuntimePropBorderColor, "border_color"), rtI64Field(RuntimePropElevation, "elevation"),
		rtStringField(RuntimePropDebugName, "debug_name"),
	}, nil, nil)
	surfaceSpec.component = RuntimeSurface

	rowSpec := build(func(ctx wenyi.ComponentBuildContext, _ RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		props := StackProps{
			Width:       rtPropF32(rc, ctx.Instance, RuntimePropWidth),
			Height:      rtPropF32(rc, ctx.Instance, RuntimePropHeight),
			MinWidth:    rtPropF32(rc, ctx.Instance, RuntimePropMinWidth),
			MaxWidth:    rtPropF32(rc, ctx.Instance, RuntimePropMaxWidth),
			MinHeight:   rtPropF32(rc, ctx.Instance, RuntimePropMinHeight),
			MaxHeight:   rtPropF32(rc, ctx.Instance, RuntimePropMaxHeight),
			Grow:        rtPropBool(rc, ctx.Instance, RuntimePropGrow),
			Padding:     rtPropF32(rc, ctx.Instance, RuntimePropPadding),
			Gap:         rtPropF32(rc, ctx.Instance, RuntimePropGap),
			Background:  rtPropColor(rc, ctx.Instance, RuntimePropBackground),
			Radius:      rtPropF32(rc, ctx.Instance, RuntimePropRadius),
			BorderWidth: rtPropF32(rc, ctx.Instance, RuntimePropBorderWidth),
			BorderColor: rtPropColor(rc, ctx.Instance, RuntimePropBorderColor),
			AlignItems:  wenyi.Align(rtPropi64(rc, ctx.Instance, RuntimePropAlignItems)),
			Justify:     wenyi.Justify(rtPropi64(rc, ctx.Instance, RuntimePropJustify)),
			alignSet:    true,
			justifySet:  true,
			DebugName:   rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		return k.buildRow(parent, props), nil
	}, wenyi.ComponentUpdateRebuild, []wenyi.FieldSpec{
		rtF64Field(RuntimePropWidth, "width"), rtF64Field(RuntimePropHeight, "height"),
		rtF64Field(RuntimePropMinWidth, "min_width"), rtF64Field(RuntimePropMaxWidth, "max_width"),
		rtF64Field(RuntimePropMinHeight, "min_height"), rtF64Field(RuntimePropMaxHeight, "max_height"),
		rtBoolField(RuntimePropGrow, "grow"), rtF64Field(RuntimePropPadding, "padding"),
		rtF64Field(RuntimePropGap, "gap"), rtColorField(RuntimePropBackground, "background"),
		rtF64Field(RuntimePropRadius, "radius"), rtF64Field(RuntimePropBorderWidth, "border_width"),
		rtColorField(RuntimePropBorderColor, "border_color"), rtI64Field(RuntimePropAlignItems, "align_items"),
		rtI64Field(RuntimePropJustify, "justify"), rtStringField(RuntimePropDebugName, "debug_name"),
	}, nil, nil)
	rowSpec.component = RuntimeRow
	columnSpec := rowSpec
	columnSpec.component = RuntimeColumn
	columnSpec.build = func(ctx wenyi.ComponentBuildContext, _ RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		props := StackProps{
			Width:       rtPropF32(rc, ctx.Instance, RuntimePropWidth),
			Height:      rtPropF32(rc, ctx.Instance, RuntimePropHeight),
			MinWidth:    rtPropF32(rc, ctx.Instance, RuntimePropMinWidth),
			MaxWidth:    rtPropF32(rc, ctx.Instance, RuntimePropMaxWidth),
			MinHeight:   rtPropF32(rc, ctx.Instance, RuntimePropMinHeight),
			MaxHeight:   rtPropF32(rc, ctx.Instance, RuntimePropMaxHeight),
			Grow:        rtPropBool(rc, ctx.Instance, RuntimePropGrow),
			Padding:     rtPropF32(rc, ctx.Instance, RuntimePropPadding),
			Gap:         rtPropF32(rc, ctx.Instance, RuntimePropGap),
			Background:  rtPropColor(rc, ctx.Instance, RuntimePropBackground),
			Radius:      rtPropF32(rc, ctx.Instance, RuntimePropRadius),
			BorderWidth: rtPropF32(rc, ctx.Instance, RuntimePropBorderWidth),
			BorderColor: rtPropColor(rc, ctx.Instance, RuntimePropBorderColor),
			AlignItems:  wenyi.Align(rtPropi64(rc, ctx.Instance, RuntimePropAlignItems)),
			Justify:     wenyi.Justify(rtPropi64(rc, ctx.Instance, RuntimePropJustify)),
			alignSet:    true,
			justifySet:  true,
			DebugName:   rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		return k.buildColumn(parent, props), nil
	}

	fieldSpec := build(func(ctx wenyi.ComponentBuildContext, cfg RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		props := FieldProps{
			Label:     rtPropString(rc, ctx.Instance, RuntimePropLabel),
			Hint:      rtPropString(rc, ctx.Instance, RuntimePropHint),
			Error:     rtPropString(rc, ctx.Instance, RuntimePropError),
			Required:  rtPropBool(rc, ctx.Instance, RuntimePropRequired),
			Width:     rtPropF32(rc, ctx.Instance, RuntimePropWidth),
			Grow:      rtPropBool(rc, ctx.Instance, RuntimePropGrow),
			Gap:       rtPropF32(rc, ctx.Instance, RuntimePropGap),
			Control:   cfg.Control,
			DebugName: rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		return k.buildField(parent, props, k.fontsFor(parent)), nil
	}, wenyi.ComponentUpdateRebuild, []wenyi.FieldSpec{
		rtStringField(RuntimePropLabel, "label"), rtStringField(RuntimePropHint, "hint"),
		rtStringField(RuntimePropError, "error"), rtBoolField(RuntimePropRequired, "required"),
		rtF64Field(RuntimePropWidth, "width"), rtBoolField(RuntimePropGrow, "grow"),
		rtF64Field(RuntimePropGap, "gap"), rtStringField(RuntimePropDebugName, "debug_name"),
	}, nil, nil)
	fieldSpec.component = RuntimeField

	infoBarSpec := build(func(ctx wenyi.ComponentBuildContext, _ RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		props := InfoBarProps{
			Title:       rtPropString(rc, ctx.Instance, RuntimePropTitle),
			Message:     rtPropString(rc, ctx.Instance, RuntimePropMessage),
			Tone:        InfoBarTone(rtPropString(rc, ctx.Instance, RuntimePropTone)),
			Dismissible: rtPropBool(rc, ctx.Instance, RuntimePropDismissible),
			Width:       rtPropF32(rc, ctx.Instance, RuntimePropWidth),
			Grow:        rtPropBool(rc, ctx.Instance, RuntimePropGrow),
			Padding:     rtPropF32(rc, ctx.Instance, RuntimePropPadding),
			Gap:         rtPropF32(rc, ctx.Instance, RuntimePropGap),
			DebugName:   rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		props.OnDismiss = func(el *wenyi.Element) { rc.dispatchDismiss(ctx.Instance, el) }
		return k.buildInfoBar(parent, props, k.fontsFor(parent)), nil
	}, wenyi.ComponentUpdateRebuild, []wenyi.FieldSpec{
		rtStringField(RuntimePropTitle, "title"), rtStringField(RuntimePropMessage, "message"),
		rtStringField(RuntimePropTone, "tone"), rtBoolField(RuntimePropDismissible, "dismissible"),
		rtF64Field(RuntimePropWidth, "width"), rtBoolField(RuntimePropGrow, "grow"),
		rtF64Field(RuntimePropPadding, "padding"), rtF64Field(RuntimePropGap, "gap"),
		rtStringField(RuntimePropDebugName, "debug_name"),
	}, nil, nil)
	infoBarSpec.component = RuntimeInfoBar

	tabsSpec := build(func(ctx wenyi.ComponentBuildContext, cfg RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		selected := int(rtPropi64(rc, ctx.Instance, RuntimePropSelectedTab))
		if state, stateErr := rc.comps.GetState(ctx.Instance, RuntimeStateTabIndex); stateErr == nil && state.Kind == wenyi.KindInt64 {
			selected = int(state.Int64)
		}
		items := append([]TabItem(nil), cfg.Tabs...)
		props := TabsProps{
			Tabs:      items,
			Overflow:  true,
			Selected:  selected,
			Size:      Size(rtPropString(rc, ctx.Instance, RuntimePropSize)),
			Width:     rtPropF32(rc, ctx.Instance, RuntimePropWidth),
			MinWidth:  rtPropF32(rc, ctx.Instance, RuntimePropMinWidth),
			Grow:      rtPropBool(rc, ctx.Instance, RuntimePropGrow),
			DebugName: rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		props.OnSelect = func(index int) {
			_ = rc.comps.SetState(ctx.Instance, RuntimeStateTabIndex, wenyi.IntValue(int64(index)))
			rc.dispatchTabSelect(ctx.Instance, index)
		}
		props.OnReady = func(controller *TabsController) {
			rc.setTabsController(ctx.Instance, controller)
			if h := rc.handlersFor(ctx.Instance); h.OnTabsReady != nil {
				rc.counters.callbacks.Add(1)
				h.OnTabsReady(controller)
			}
		}
		return k.buildTabs(parent, props, k.fontsFor(parent)), nil
	}, wenyi.ComponentUpdateRebuild, []wenyi.FieldSpec{
		rtI64Field(RuntimePropSelectedTab, "selected"), rtStringField(RuntimePropSize, "size"),
		rtF64Field(RuntimePropWidth, "width"), rtF64Field(RuntimePropMinWidth, "min_width"),
		rtBoolField(RuntimePropGrow, "grow"), rtStringField(RuntimePropDebugName, "debug_name"),
	}, []wenyi.FieldSpec{
		rtI64Field(RuntimeStateTabIndex, "selected_tab"),
	}, nil)
	tabsSpec.component = RuntimeTabs

	dialogSpec := build(func(ctx wenyi.ComponentBuildContext, cfg RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		open := rtPropBool(rc, ctx.Instance, RuntimePropOpen)
		if state, stateErr := rc.comps.GetState(ctx.Instance, RuntimeStateDialogOpen); stateErr == nil && state.Kind == wenyi.KindBool {
			open = state.Bool
		}
		props := DialogProps{
			Title:        rtPropString(rc, ctx.Instance, RuntimePropTitle),
			Message:      rtPropString(rc, ctx.Instance, RuntimePropMessage),
			ConfirmLabel: rtPropString(rc, ctx.Instance, RuntimePropConfirmLabel),
			CancelLabel:  rtPropString(rc, ctx.Instance, RuntimePropCancelLabel),
			Width:        rtPropF32(rc, ctx.Instance, RuntimePropWidth),
			MaxWidth:     rtPropF32(rc, ctx.Instance, RuntimePropMaxWidth),
			Open:         open,
			HideCancel:   rtPropBool(rc, ctx.Instance, RuntimePropHideCancel),
			HideConfirm:  rtPropBool(rc, ctx.Instance, RuntimePropHideConfirm),
			DebugName:    rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		if cfg.DialogBody != nil {
			props.Body = cfg.DialogBody
		}
		props.OnConfirm = func(el *wenyi.Element) { rc.dispatchConfirm(ctx.Instance, el) }
		props.OnCancel = func(el *wenyi.Element) { rc.dispatchCancel(ctx.Instance, el) }
		el := k.buildDialog(parent, props, k.fontsFor(parent))
		if el != nil && el.Err() == nil {
			const (
				eventOpened         = uint32(0x0106)
				eventClosed         = uint32(0x0107)
				eventClassLifecycle = uint32(13)
			)
			lifecycle := wenyi.EventClassMask(eventClassLifecycle)
			_, _ = el.Subscribe(lifecycle, eventOpened, func(wenyi.Event) {
				_ = rc.comps.SetState(ctx.Instance, RuntimeStateDialogOpen, wenyi.BoolValue(true))
			})
			_, _ = el.Subscribe(lifecycle, eventClosed, func(wenyi.Event) {
				_ = rc.comps.SetState(ctx.Instance, RuntimeStateDialogOpen, wenyi.BoolValue(false))
			})
		}
		return el, nil
	}, wenyi.ComponentUpdateBindOnly, []wenyi.FieldSpec{
		rtStringField(RuntimePropTitle, "title"), rtStringField(RuntimePropMessage, "message"),
		rtF64Field(RuntimePropWidth, "width"), rtF64Field(RuntimePropMaxWidth, "max_width"),
		rtBoolField(RuntimePropOpen, "open"), rtBoolField(RuntimePropHideCancel, "hide_cancel"),
		rtBoolField(RuntimePropHideConfirm, "hide_confirm"), rtStringField(RuntimePropConfirmLabel, "confirm_label"),
		rtStringField(RuntimePropCancelLabel, "cancel_label"), rtStringField(RuntimePropDebugName, "debug_name"),
	}, []wenyi.FieldSpec{
		rtBoolField(RuntimeStateDialogOpen, "open"),
	}, []wenyi.SlotSpec{
		{Key: RuntimeSlotBody, Name: "body"},
		{Key: RuntimeSlotActions, Name: "actions"},
	})
	dialogSpec.component = RuntimeDialog

	tooltipSpec := build(func(ctx wenyi.ComponentBuildContext, cfg RuntimeHandlers, rc *RuntimeComponents) (*wenyi.Element, error) {
		parent, err := parentOf(ctx)
		if err != nil {
			return nil, err
		}
		props := TooltipProps{
			Text:       rtPropString(rc, ctx.Instance, RuntimePropText),
			Anchor:     cfg.Anchor,
			Inverted:   rtPropBool(rc, ctx.Instance, RuntimePropInverted),
			DelayMS:    rtPropi64(rc, ctx.Instance, RuntimePropDelayMS),
			MaxWidth:   rtPropF32(rc, ctx.Instance, RuntimePropMaxWidth),
			Background: rtPropColor(rc, ctx.Instance, RuntimePropBackground),
			DebugName:  rtPropString(rc, ctx.Instance, RuntimePropDebugName),
		}
		if elevation := rtPropi64(rc, ctx.Instance, RuntimePropElevation); elevation >= 0 {
			props.Elevation = int(elevation)
			props.elevationSet = true
		}
		return k.buildTooltip(parent, props, k.fontsFor(parent)), nil
	}, wenyi.ComponentUpdateRebuild, []wenyi.FieldSpec{
		rtStringField(RuntimePropText, "text"), rtBoolField(RuntimePropInverted, "inverted"),
		rtI64Field(RuntimePropDelayMS, "delay_ms"), rtF64Field(RuntimePropMaxWidth, "max_width"),
		rtI64Field(RuntimePropElevation, "elevation"), rtColorField(RuntimePropBackground, "background"),
		rtStringField(RuntimePropDebugName, "debug_name"),
	}, nil, nil)
	tooltipSpec.component = RuntimeTooltip

	return []runtimeDefSpec{
		textSpec, buttonSpec, iconButtonSpec, textBoxSpec, textAreaSpec, checkboxSpec, radioSpec,
		switchSpec, toggleSpec, sliderSpec, progressSpec, spinnerSpec, badgeSpec,
		dividerSpec, cardSpec, surfaceSpec, rowSpec, columnSpec, fieldSpec,
		infoBarSpec, tabsSpec, dialogSpec, tooltipSpec,
	}
}
