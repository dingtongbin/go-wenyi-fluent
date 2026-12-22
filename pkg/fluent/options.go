// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// Size is the shared WinUI 3 / Fluent control size token (small, medium,
// large). The shared control ramp is 24/32/40px for Buttons, TextBoxes,
// Checkbox, Radio, Switch and Slider; Cards, Tabs, Badges, Spinners and
// ListView map the same size names to their component-specific ramps from the
// Design metrics.
type Size string

const (
	SizeSmall      Size = "small"
	SizeMedium     Size = "medium"
	SizeLarge      Size = "large"
	SizeExtraLarge Size = "extra-large"
)

// ButtonAppearance selects a Fluent UI React v9 Button appearance.
type ButtonAppearance string

const (
	ButtonPrimary     ButtonAppearance = "primary"
	ButtonSecondary   ButtonAppearance = "secondary"
	ButtonSubtle      ButtonAppearance = "subtle"
	ButtonOutline     ButtonAppearance = "outline"
	ButtonTransparent ButtonAppearance = "transparent"
)

func (a ButtonAppearance) applyButton(p *ButtonProps) { p.Appearance = a }

// ---- Shared geometry and state modifiers ----

type widthOption float32

func (o widthOption) applyButton(p *ButtonProps)           { p.Width = float32(o) }
func (o widthOption) applyText(p *TextProps)               { p.Width = float32(o) }
func (o widthOption) applyTextBox(p *TextBoxProps)         { p.Width = float32(o) }
func (o widthOption) applyTextArea(p *TextAreaProps)       { p.Width = float32(o) }
func (o widthOption) applySlider(p *SliderProps)           { p.Width = float32(o) }
func (o widthOption) applyProgressBar(p *ProgressBarProps) { p.Width = float32(o) }
func (o widthOption) applyCard(p *CardProps)               { p.Width = float32(o) }
func (o widthOption) applySurface(p *SurfaceProps)         { p.Width = float32(o) }
func (o widthOption) applyRow(p *StackProps)               { p.Width = float32(o) }
func (o widthOption) applyColumn(p *StackProps)            { p.Width = float32(o) }
func (o widthOption) applyField(p *FieldProps)             { p.Width = float32(o) }
func (o widthOption) applyInfoBar(p *InfoBarProps)         { p.Width = float32(o) }
func (o widthOption) applyTabs(p *TabsProps)               { p.Width = float32(o) }
func (o widthOption) applyDialog(p *DialogProps)           { p.Width = float32(o) }
func (o widthOption) applyListView(p *ListViewProps)       { p.Width = float32(o) }
func (o widthOption) applyTerm(p *TermProps)               { p.Width = float32(o) }
func (o widthOption) applyView3D(p *View3DProps)           { p.Width = float32(o) }
func (o widthOption) applyMediaView(p *MediaViewProps)     { p.Width = float32(o) }

// Width sets a fixed width in logical pixels.
func Width(px float32) widthOption { return widthOption(px) }

type heightOption float32

func (o heightOption) applyButton(p *ButtonProps)           { p.Height = float32(o) }
func (o heightOption) applyTextArea(p *TextAreaProps)       { p.Height = float32(o) }
func (o heightOption) applyProgressBar(p *ProgressBarProps) { p.Height = float32(o) }
func (o heightOption) applyCard(p *CardProps)               { p.Height = float32(o) }
func (o heightOption) applySurface(p *SurfaceProps)         { p.Height = float32(o) }
func (o heightOption) applyRow(p *StackProps)               { p.Height = float32(o) }
func (o heightOption) applyColumn(p *StackProps)            { p.Height = float32(o) }
func (o heightOption) applyListView(p *ListViewProps)       { p.Height = float32(o) }
func (o heightOption) applyTerm(p *TermProps)               { p.Height = float32(o) }
func (o heightOption) applyView3D(p *View3DProps)           { p.Height = float32(o) }
func (o heightOption) applyMediaView(p *MediaViewProps)     { p.Height = float32(o) }

// Height sets a fixed height in logical pixels. On a ListView it sets the
// fixed viewport height; without it the ListView uses the metrics default
// height unless Grow fills available flex space.
func Height(px float32) heightOption { return heightOption(px) }

type minWidthOption float32

func (o minWidthOption) applyButton(p *ButtonProps)       { p.MinWidth = float32(o) }
func (o minWidthOption) applyTextBox(p *TextBoxProps)     { p.MinWidth = float32(o) }
func (o minWidthOption) applyTextArea(p *TextAreaProps)   { p.MinWidth = float32(o) }
func (o minWidthOption) applySlider(p *SliderProps)       { p.MinWidth = float32(o) }
func (o minWidthOption) applyCard(p *CardProps)           { p.MinWidth = float32(o) }
func (o minWidthOption) applySurface(p *SurfaceProps)     { p.MinWidth = float32(o) }
func (o minWidthOption) applyRow(p *StackProps)           { p.MinWidth = float32(o) }
func (o minWidthOption) applyColumn(p *StackProps)        { p.MinWidth = float32(o) }
func (o minWidthOption) applyTabs(p *TabsProps)           { p.MinWidth = float32(o) }
func (o minWidthOption) applyListView(p *ListViewProps)   { p.MinWidth = float32(o) }
func (o minWidthOption) applyTerm(p *TermProps)           { p.MinWidth = float32(o) }
func (o minWidthOption) applyView3D(p *View3DProps)       { p.MinWidth = float32(o) }
func (o minWidthOption) applyMediaView(p *MediaViewProps) { p.MinWidth = float32(o) }

// MinWidth sets a minimum width in logical pixels.
func MinWidth(px float32) minWidthOption { return minWidthOption(px) }

type maxWidthOption float32

func (o maxWidthOption) applyButton(p *ButtonProps)     { p.MaxWidth = float32(o) }
func (o maxWidthOption) applyCard(p *CardProps)         { p.MaxWidth = float32(o) }
func (o maxWidthOption) applySurface(p *SurfaceProps)   { p.MaxWidth = float32(o) }
func (o maxWidthOption) applyRow(p *StackProps)         { p.MaxWidth = float32(o) }
func (o maxWidthOption) applyColumn(p *StackProps)      { p.MaxWidth = float32(o) }
func (o maxWidthOption) applyDialog(p *DialogProps)     { p.MaxWidth = float32(o) }
func (o maxWidthOption) applyTooltip(p *TooltipProps)   { p.MaxWidth = float32(o) }
func (o maxWidthOption) applyListView(p *ListViewProps) { p.MaxWidth = float32(o) }

// MaxWidth sets a maximum width in logical pixels.
func MaxWidth(px float32) maxWidthOption { return maxWidthOption(px) }

type minHeightOption float32

func (o minHeightOption) applyProgressBar(p *ProgressBarProps) { p.MinHeight = float32(o) }
func (o minHeightOption) applyTextArea(p *TextAreaProps)       { p.MinHeight = float32(o) }
func (o minHeightOption) applyCard(p *CardProps)               { p.MinHeight = float32(o) }
func (o minHeightOption) applySurface(p *SurfaceProps)         { p.MinHeight = float32(o) }
func (o minHeightOption) applyRow(p *StackProps)               { p.MinHeight = float32(o) }
func (o minHeightOption) applyColumn(p *StackProps)            { p.MinHeight = float32(o) }
func (o minHeightOption) applyListView(p *ListViewProps)       { p.MinHeight = float32(o) }
func (o minHeightOption) applyTerm(p *TermProps)               { p.MinHeight = float32(o) }
func (o minHeightOption) applyView3D(p *View3DProps)           { p.MinHeight = float32(o) }
func (o minHeightOption) applyMediaView(p *MediaViewProps)     { p.MinHeight = float32(o) }

// MinHeight sets a minimum height in logical pixels.
func MinHeight(px float32) minHeightOption { return minHeightOption(px) }

type maxHeightOption float32

func (o maxHeightOption) applyTextArea(p *TextAreaProps) { p.MaxHeight = float32(o) }
func (o maxHeightOption) applyCard(p *CardProps)         { p.MaxHeight = float32(o) }
func (o maxHeightOption) applySurface(p *SurfaceProps)   { p.MaxHeight = float32(o) }
func (o maxHeightOption) applyRow(p *StackProps)         { p.MaxHeight = float32(o) }
func (o maxHeightOption) applyColumn(p *StackProps)      { p.MaxHeight = float32(o) }
func (o maxHeightOption) applyListView(p *ListViewProps) { p.MaxHeight = float32(o) }

// MaxHeight sets a maximum height in logical pixels.
func MaxHeight(px float32) maxHeightOption { return maxHeightOption(px) }

type growOption bool

func (o growOption) applyButton(p *ButtonProps)           { p.Grow = bool(o) }
func (o growOption) applyText(p *TextProps)               { p.Grow = bool(o) }
func (o growOption) applyTextBox(p *TextBoxProps)         { p.Grow = bool(o) }
func (o growOption) applyTextArea(p *TextAreaProps)       { p.Grow = bool(o) }
func (o growOption) applySlider(p *SliderProps)           { p.Grow = bool(o) }
func (o growOption) applyProgressBar(p *ProgressBarProps) { p.Grow = bool(o) }
func (o growOption) applyCard(p *CardProps)               { p.Grow = bool(o) }
func (o growOption) applySurface(p *SurfaceProps)         { p.Grow = bool(o) }
func (o growOption) applyRow(p *StackProps)               { p.Grow = bool(o) }
func (o growOption) applyColumn(p *StackProps)            { p.Grow = bool(o) }
func (o growOption) applyField(p *FieldProps)             { p.Grow = bool(o) }
func (o growOption) applyInfoBar(p *InfoBarProps)         { p.Grow = bool(o) }
func (o growOption) applyTabs(p *TabsProps)               { p.Grow = bool(o) }
func (o growOption) applyListView(p *ListViewProps)       { p.Grow = bool(o) }
func (o growOption) applyTerm(p *TermProps)               { p.Grow = bool(o) }
func (o growOption) applyView3D(p *View3DProps)           { p.Grow = bool(o) }
func (o growOption) applyMediaView(p *MediaViewProps)     { p.Grow = bool(o) }

// Grow sets flex-grow to 1 so the element fills available main-axis space.
func Grow() growOption { return growOption(true) }

type gapOption float32

func (o gapOption) applyCard(p *CardProps)       { p.Gap = float32(o) }
func (o gapOption) applySurface(p *SurfaceProps) { p.Gap = float32(o) }
func (o gapOption) applyRow(p *StackProps)       { p.Gap = float32(o) }
func (o gapOption) applyColumn(p *StackProps)    { p.Gap = float32(o) }
func (o gapOption) applyField(p *FieldProps)     { p.Gap = float32(o) }
func (o gapOption) applyInfoBar(p *InfoBarProps) { p.Gap = float32(o) }

// Gap sets the flex container gap in logical pixels.
func Gap(px float32) gapOption { return gapOption(px) }

type paddingOption struct{ top, right, bottom, left float32 }

func (o paddingOption) applyCard(p *CardProps) {
	p.Padding = o.top
	p.paddingSet = true
	p.paddingAll = o.top
	p.paddingBox = o
}
func (o paddingOption) applySurface(p *SurfaceProps) {
	p.Padding = o.top
	p.paddingSet = true
	p.paddingBox = o
}
func (o paddingOption) applyRow(p *StackProps) {
	p.Padding = o.top
	p.paddingSet = true
	p.paddingBox = o
}
func (o paddingOption) applyColumn(p *StackProps) {
	p.Padding = o.top
	p.paddingSet = true
	p.paddingBox = o
}
func (o paddingOption) applyInfoBar(p *InfoBarProps) {
	p.Padding = o.top
	p.paddingSet = true
	p.paddingBox = o
}
func (o paddingOption) applyListView(p *ListViewProps) {
	p.Padding = o.top
	p.paddingSet = true
	p.paddingBox = o
}
func (o paddingOption) applyTerm(p *TermProps) {
	p.Padding = o.top
	p.paddingSet = true
	p.paddingBox = o
}
func (o paddingOption) applyView3D(p *View3DProps) {
	p.Padding = o.top
	p.paddingSet = true
	p.paddingBox = o
}
func (o paddingOption) applyMediaView(p *MediaViewProps) {
	p.Padding = o.top
	p.paddingSet = true
	p.paddingBox = o
}

// Padding sets uniform padding in logical pixels.
func Padding(v float32) paddingOption {
	return paddingOption{top: v, right: v, bottom: v, left: v}
}

// PaddingHV sets vertical and horizontal padding in logical pixels.
func PaddingHV(vertical, horizontal float32) paddingOption {
	return paddingOption{top: vertical, right: horizontal, bottom: vertical, left: horizontal}
}

// PaddingTRBL sets top, right, bottom and left padding in logical pixels.
func PaddingTRBL(top, right, bottom, left float32) paddingOption {
	return paddingOption{top: top, right: right, bottom: bottom, left: left}
}

type disabledOption struct{}

func (o disabledOption) applyButton(p *ButtonProps)     { p.Disabled = true }
func (o disabledOption) applyTextBox(p *TextBoxProps)   { p.Disabled = true }
func (o disabledOption) applyTextArea(p *TextAreaProps) { p.Disabled = true }
func (o disabledOption) applyCheckbox(p *CheckboxProps) { p.Disabled = true }
func (o disabledOption) applyRadio(p *RadioProps)       { p.Disabled = true }
func (o disabledOption) applySwitch(p *SwitchProps)     { p.Disabled = true }
func (o disabledOption) applySlider(p *SliderProps)     { p.Disabled = true }

// Disabled marks the control disabled.
func Disabled() disabledOption { return disabledOption{} }

type alignStartOption struct{}

func (o alignStartOption) applyButton(p *ButtonProps) { p.AlignStart = true }

// AlignStart left-aligns a Button's label (and leading icon, when present)
// inside the button instead of optically centering it. Leading padding and
// state colors still come from the shared Button recipe; this is intended for
// full-width navigation rows and list-style actions.
func AlignStart() alignStartOption { return alignStartOption{} }

type clickOption struct{ fn func(*wenyi.Element) }

func (o clickOption) applyButton(p *ButtonProps)   { p.OnClick = o.fn }
func (o clickOption) applyCard(p *CardProps)       { p.OnClick = o.fn }
func (o clickOption) applyInfoBar(p *InfoBarProps) { p.OnClick = o.fn }

// OnClick registers an activation callback. Buttons receive WY_EVENT_ACTIVATED;
// interactive cards receive pointer activation through the same helper.
func OnClick(fn func(*wenyi.Element)) clickOption { return clickOption{fn: fn} }

type iconOption string

func (o iconOption) applyButton(p *ButtonProps) { p.Icon = string(o) }
func (o iconOption) applyBadge(p *BadgeProps)   { p.Icon = string(o) }

// Icon sets a leading icon before a button, badge or tab label. glyph may be a
// canonical IconName constant (for example IconAdd or "chevron-down"), one of
// the legacy symbols ("＋", "✎", "⋯", "↻", "◐", "✕", "⌫"), a Segoe Fluent Icons
// PUA code point, or arbitrary literal text. Named icons are rendered with the
// Windows system icon font selected by the Kit's Design (Segoe Fluent Icons,
// Segoe MDL2 Assets, or Segoe UI Symbol) and fall back deterministically to a
// Unicode symbol when no icon font is available.
func Icon(glyph string) iconOption { return iconOption(glyph) }

type surfaceOption wenyi.Color

func (o surfaceOption) applyCheckbox(p *CheckboxProps)       { p.Surface = wenyi.Color(o) }
func (o surfaceOption) applyRadio(p *RadioProps)             { p.Surface = wenyi.Color(o) }
func (o surfaceOption) applySwitch(p *SwitchProps)           { p.Surface = wenyi.Color(o) }
func (o surfaceOption) applySlider(p *SliderProps)           { p.Surface = wenyi.Color(o) }
func (o surfaceOption) applyProgressBar(p *ProgressBarProps) { p.Surface = wenyi.Color(o) }
func (o surfaceOption) applySpinner(p *SpinnerProps)         { p.Surface = wenyi.Color(o) }

// OnSurface informs overlay-painted controls (checkbox, radio, switch, slider,
// progress bar, spinner) of the opaque background color behind them so the
// overlay can mask the neutral intrinsic core visuals. It defaults to the
// palette's colorNeutralBackground1.
func OnSurface(c wenyi.Color) surfaceOption { return surfaceOption(c) }

type backgroundOption wenyi.Color

func (o backgroundOption) applyCard(p *CardProps)       { p.Background = wenyi.Color(o) }
func (o backgroundOption) applySurface(p *SurfaceProps) { p.Background = wenyi.Color(o) }
func (o backgroundOption) applyRow(p *StackProps)       { p.Background = wenyi.Color(o) }
func (o backgroundOption) applyColumn(p *StackProps)    { p.Background = wenyi.Color(o) }
func (o backgroundOption) applyTooltip(p *TooltipProps) { p.Background = wenyi.Color(o) }
func (o backgroundOption) applyListView(p *ListViewProps) {
	p.Background = wenyi.Color(o)
}
func (o backgroundOption) applyTerm(p *TermProps) { p.Background = wenyi.Color(o) }
func (o backgroundOption) applyView3D(p *View3DProps) {
	p.ClearColor = wenyi.Color(o)
}
func (o backgroundOption) applyMediaView(p *MediaViewProps) {
	p.Background = wenyi.Color(o)
}

// Background overrides a surface/container background with an explicit color.
func Background(c wenyi.Color) backgroundOption { return backgroundOption(c) }

type borderOption struct {
	width float32
	color wenyi.Color
}

func (o borderOption) applyCard(p *CardProps)       { p.BorderWidth = o.width; p.BorderColor = o.color }
func (o borderOption) applySurface(p *SurfaceProps) { p.BorderWidth = o.width; p.BorderColor = o.color }
func (o borderOption) applyRow(p *StackProps)       { p.BorderWidth = o.width; p.BorderColor = o.color }
func (o borderOption) applyColumn(p *StackProps)    { p.BorderWidth = o.width; p.BorderColor = o.color }
func (o borderOption) applyListView(p *ListViewProps) {
	p.BorderWidth = o.width
	p.BorderColor = o.color
}

// Border sets a stroke width and color on containers and cards.
func Border(width float32, color wenyi.Color) borderOption {
	return borderOption{width: width, color: color}
}

type radiusOption float32

func (o radiusOption) applyCard(p *CardProps)         { p.Radius = float32(o) }
func (o radiusOption) applySurface(p *SurfaceProps)   { p.Radius = float32(o); p.radiusSet = true }
func (o radiusOption) applyRow(p *StackProps)         { p.Radius = float32(o) }
func (o radiusOption) applyColumn(p *StackProps)      { p.Radius = float32(o) }
func (o radiusOption) applyListView(p *ListViewProps) { p.Radius = float32(o) }

// Radius overrides a container corner radius in logical pixels.
func Radius(v float32) radiusOption { return radiusOption(v) }

type alignItemsOption wenyi.Align

func (o alignItemsOption) applyRow(p *StackProps) { p.AlignItems = wenyi.Align(o); p.alignSet = true }
func (o alignItemsOption) applyColumn(p *StackProps) {
	p.AlignItems = wenyi.Align(o)
	p.alignSet = true
}

// AlignItems sets cross-axis alignment on Row and Column containers.
func AlignItems(a wenyi.Align) alignItemsOption { return alignItemsOption(a) }

type justifyContentOption wenyi.Justify

func (o justifyContentOption) applyRow(p *StackProps) {
	p.Justify = wenyi.Justify(o)
	p.justifySet = true
}
func (o justifyContentOption) applyColumn(p *StackProps) {
	p.Justify = wenyi.Justify(o)
	p.justifySet = true
}

// JustifyContent sets main-axis distribution on Row and Column containers.
func JustifyContent(j wenyi.Justify) justifyContentOption { return justifyContentOption(j) }

// ---- Size option plumbing ----

func (s Size) applyButton(p *ButtonProps)     { p.Size = s }
func (s Size) applyTextBox(p *TextBoxProps)   { p.Size = s }
func (s Size) applyTextArea(p *TextAreaProps) { p.Size = s }
func (s Size) applyCheckbox(p *CheckboxProps) { p.Size = s }
func (s Size) applyRadio(p *RadioProps)       { p.Size = s }
func (s Size) applySwitch(p *SwitchProps)     { p.Size = s }
func (s Size) applySlider(p *SliderProps)     { p.Size = s }
func (s Size) applyBadge(p *BadgeProps)       { p.Size = s }
func (s Size) applyCard(p *CardProps)         { p.Size = s }
func (s Size) applySpinner(p *SpinnerProps)   { p.sizeName = s }
func (s Size) applyTabs(p *TabsProps)         { p.Size = s }
func (s Size) applyListView(p *ListViewProps) { p.Size = s }

// normalizeSize maps the zero value to SizeMedium.
func normalizeSize(s Size) Size {
	switch s {
	case SizeSmall, SizeMedium, SizeLarge:
		return s
	default:
		return SizeMedium
	}
}

// ---- Typography options ----

type textColorOption wenyi.Color

func (o textColorOption) applyText(p *TextProps) { p.Color = wenyi.Color(o) }

// TextColor sets an explicit foreground color on Text.
func TextColor(c wenyi.Color) textColorOption { return textColorOption(c) }

type wrapOption bool

func (o wrapOption) applyText(p *TextProps) { p.Wrap = bool(o); p.wrapSet = true }

// Wrap controls line wrapping on Text.
func Wrap(v bool) wrapOption { return wrapOption(v) }

type textAlignOption wenyi.TextAlign

func (o textAlignOption) applyText(p *TextProps) { p.Align = wenyi.TextAlign(o) }

// Align sets horizontal text alignment on Text.
func Align(a wenyi.TextAlign) textAlignOption { return textAlignOption(a) }

// ---- Text input options ----

type placeholderOption string

func (o placeholderOption) applyTextBox(p *TextBoxProps)   { p.Placeholder = string(o) }
func (o placeholderOption) applyTextArea(p *TextAreaProps) { p.Placeholder = string(o) }

// Placeholder sets the input placeholder text.
func Placeholder(text string) placeholderOption { return placeholderOption(text) }

type readOnlyOption struct{}

func (o readOnlyOption) applyTextBox(p *TextBoxProps)   { p.ReadOnly = true }
func (o readOnlyOption) applyTextArea(p *TextAreaProps) { p.ReadOnly = true }

// ReadOnly makes a TextBox or TextArea read-only.
func ReadOnly() readOnlyOption { return readOnlyOption{} }

type passwordOption struct{}

func (o passwordOption) applyTextBox(p *TextBoxProps) { p.Secure = true }

// Password masks TextBox input using the native secure input flag. It is meant
// for password prompts and should not be combined with TextArea.
func Password() passwordOption { return passwordOption{} }

type invalidOption struct{}

func (o invalidOption) applyTextBox(p *TextBoxProps)   { p.Invalid = true }
func (o invalidOption) applyTextArea(p *TextAreaProps) { p.Invalid = true }

// Invalid marks a TextBox or TextArea with the Fluent error border and
// accessible invalid state.
func Invalid() invalidOption { return invalidOption{} }

type textChangeOption struct{ fn func(string) }

func (o textChangeOption) applyTextBox(p *TextBoxProps)   { p.OnChange = o.fn }
func (o textChangeOption) applyTextArea(p *TextAreaProps) { p.OnChange = o.fn }

// OnTextChange registers a callback for committed text input changes.
func OnTextChange(fn func(string)) textChangeOption { return textChangeOption{fn: fn} }

type leadingIconOption string

func (o leadingIconOption) applyTextBox(p *TextBoxProps)   { p.LeadingIcon = string(o) }
func (o leadingIconOption) applyTextArea(p *TextAreaProps) { p.LeadingIcon = string(o) }

// LeadingIcon renders a decorative Fluent icon in the input's leading slot
// (right side in RTL) and reserves padding so text never overlaps it.
func LeadingIcon(icon string) leadingIconOption { return leadingIconOption(icon) }

type trailingIconOption string

func (o trailingIconOption) applyTextBox(p *TextBoxProps)   { p.TrailingIcon = string(o) }
func (o trailingIconOption) applyTextArea(p *TextAreaProps) { p.TrailingIcon = string(o) }

// TrailingIcon renders a decorative Fluent icon in the input's trailing slot
// (left side in RTL) and reserves padding so text never overlaps it.
func TrailingIcon(icon string) trailingIconOption { return trailingIconOption(icon) }

type clearButtonOption struct{}

func (o clearButtonOption) applyTextBox(p *TextBoxProps)   { p.ClearButton = true }
func (o clearButtonOption) applyTextArea(p *TextAreaProps) { p.ClearButton = true }

// ClearButton adds a subtle trailing clear action shown while the field has
// text. Activating it clears the value, emits the change callback and restores
// input focus.
func ClearButton() clearButtonOption { return clearButtonOption{} }

type clearLabelOption string

func (o clearLabelOption) applyTextBox(p *TextBoxProps)   { p.ClearLabel = string(o) }
func (o clearLabelOption) applyTextArea(p *TextAreaProps) { p.ClearLabel = string(o) }

// ClearLabel overrides the clear button's accessible name ("Clear text").
func ClearLabel(label string) clearLabelOption { return clearLabelOption(label) }

type trailingActionOption struct {
	icon  string
	label string
	fn    func(*wenyi.Element)
}

func (o trailingActionOption) applyTextBox(p *TextBoxProps) {
	p.TrailingActionIcon = o.icon
	p.TrailingActionLabel = o.label
	p.OnTrailingAction = o.fn
}
func (o trailingActionOption) applyTextArea(p *TextAreaProps) {
	p.TrailingActionIcon = o.icon
	p.TrailingActionLabel = o.label
	p.OnTrailingAction = o.fn
}

// TrailingAction adds an accessible trailing action button with the supplied
// icon, accessible name and click callback.
func TrailingAction(icon, label string, fn func(*wenyi.Element)) trailingActionOption {
	return trailingActionOption{icon: icon, label: label, fn: fn}
}

type rtlOption bool

func (o rtlOption) applyTextBox(p *TextBoxProps)   { p.RTL = bool(o) }
func (o rtlOption) applyTextArea(p *TextAreaProps) { p.RTL = bool(o) }
func (o rtlOption) applyPicker(p *TagPickerProps)  { p.RTL = bool(o) }

// RTL swaps the leading/trailing input slot sides for right-to-left layouts.
func RTL() rtlOption { return rtlOption(true) }

// ---- Choice control options ----

type changeBoolOption struct{ fn func(bool) }

func (o changeBoolOption) applyCheckbox(p *CheckboxProps) { p.OnChange = o.fn }
func (o changeBoolOption) applyRadio(p *RadioProps)       { p.OnChange = o.fn }
func (o changeBoolOption) applySwitch(p *SwitchProps)     { p.OnChange = o.fn }

// OnChange registers a callback for a choice control's checked-state changes.
func OnChange(fn func(bool)) changeBoolOption { return changeBoolOption{fn: fn} }

type radioGroupOption int64

func (o radioGroupOption) applyRadio(p *RadioProps) { p.Group = int64(o) }

// RadioGroup assigns a radio button to a group id. Radios in the same group
// are mutually exclusive in the native runtime.
func RadioGroup(id int64) radioGroupOption { return radioGroupOption(id) }

// ---- Slider options ----

type sliderMinOption float64

func (o sliderMinOption) applySlider(p *SliderProps) { p.Min = float64(o) }

// Min sets the slider minimum value.
func Min(v float64) sliderMinOption { return sliderMinOption(v) }

type sliderMaxOption float64

func (o sliderMaxOption) applySlider(p *SliderProps) { p.Max = float64(o) }

// Max sets the slider maximum value.
func Max(v float64) sliderMaxOption { return sliderMaxOption(v) }

type sliderStepOption float64

func (o sliderStepOption) applySlider(p *SliderProps) { p.Step = float64(o) }

// Step sets the slider step increment.
func Step(v float64) sliderStepOption { return sliderStepOption(v) }

type valueChangeOption struct{ fn func(float64) }

func (o valueChangeOption) applySlider(p *SliderProps)           { p.OnValueChange = o.fn }
func (o valueChangeOption) applyProgressBar(p *ProgressBarProps) { p.OnValueChange = o.fn }

// OnValueChange registers a callback for slider or progress value changes.
func OnValueChange(fn func(float64)) valueChangeOption { return valueChangeOption{fn: fn} }

// ---- ProgressBar / Divider options ----

type indeterminateOption struct{}

func (o indeterminateOption) applyProgressBar(p *ProgressBarProps) { p.Indeterminate = true }
func (o indeterminateOption) applyCheckbox(p *CheckboxProps)       { p.Indeterminate = true }

// Indeterminate creates an indeterminate progress bar.
func Indeterminate() indeterminateOption { return indeterminateOption{} }

type verticalOption struct{}

func (o verticalOption) applyProgressBar(p *ProgressBarProps) { p.Vertical = true }
func (o verticalOption) applyDivider(p *DividerProps)         { p.Vertical = true }

// Vertical selects vertical orientation for progress bars and dividers.
func Vertical() verticalOption { return verticalOption{} }

type insetOption struct{}

func (o insetOption) applyDivider(p *DividerProps) { p.Inset = true }

// Inset applies the Fluent divider inset spacing.
func Inset() insetOption { return insetOption{} }

// ProgressTone selects the ProgressBar indicator color.
type ProgressTone string

const (
	ProgressBrand   ProgressTone = "brand"
	ProgressError   ProgressTone = "error"
	ProgressWarning ProgressTone = "warning"
	ProgressSuccess ProgressTone = "success"
)

func (t ProgressTone) applyProgressBar(p *ProgressBarProps) { p.Tone = t }

// ProgressThickness selects the Fluent ProgressBar thickness.
type ProgressThickness string

const (
	ProgressThicknessMedium ProgressThickness = "medium"
	ProgressThicknessLarge  ProgressThickness = "large"
)

func (t ProgressThickness) applyProgressBar(p *ProgressBarProps) { p.Thickness = t }

// ---- Badge options ----

// BadgeColor selects one of the official Fluent Badge colors.
type BadgeColor string

const (
	BadgeBrand       BadgeColor = "brand"
	BadgeDanger      BadgeColor = "danger"
	BadgeSuccess     BadgeColor = "success"
	BadgeWarning     BadgeColor = "warning"
	BadgeImportant   BadgeColor = "important"
	BadgeInformative BadgeColor = "informative"
	BadgeSevere      BadgeColor = "severe"
	BadgeSubtle      BadgeColor = "subtle"
)

func (c BadgeColor) applyBadge(p *BadgeProps) { p.Color = c }

// BadgeAppearance selects filled, ghost, outline or tint.
type BadgeAppearance string

const (
	BadgeFilled  BadgeAppearance = "filled"
	BadgeGhost   BadgeAppearance = "ghost"
	BadgeOutline BadgeAppearance = "outline"
	BadgeTint    BadgeAppearance = "tint"
)

func (a BadgeAppearance) applyBadge(p *BadgeProps) { p.Appearance = a }

// BadgeShape selects the badge corner shape.
type BadgeShape string

const (
	BadgeCircular BadgeShape = "circular"
	BadgeRounded  BadgeShape = "rounded"
	BadgeSquare   BadgeShape = "square"
)

func (s BadgeShape) applyBadge(p *BadgeProps) { p.Shape = s }

// ---- Card options ----

// CardAppearance matches the Fluent UI React v9 Card appearance prop.
type CardAppearance string

const (
	CardFilled            CardAppearance = "filled"
	CardFilledAlternative CardAppearance = "filled-alternative"
	CardOutline           CardAppearance = "outline"
	CardSubtle            CardAppearance = "subtle"
)

func (a CardAppearance) applyCard(p *CardProps) { p.Appearance = a }

type elevationOption int

func (o elevationOption) applyCard(p *CardProps)       { p.Elevation = int(o); p.elevationSet = true }
func (o elevationOption) applySurface(p *SurfaceProps) { p.Elevation = int(o); p.elevationSet = true }
func (o elevationOption) applyTooltip(p *TooltipProps) { p.Elevation = int(o); p.elevationSet = true }

// Elevation selects an official Fluent shadow level (2, 4, 8, 16, 28 or 64).
func Elevation(level int) elevationOption { return elevationOption(level) }

type interactiveOption struct{}

func (o interactiveOption) applyCard(p *CardProps) { p.Interactive = true }

// Interactive makes a Card respond to pointer hover/pressed and activation.
func Interactive() interactiveOption { return interactiveOption{} }

type selectedOption bool

func (o selectedOption) applyCard(p *CardProps) { p.Selected = bool(o) }

// Selected marks a selectable card as selected.
func Selected(v bool) selectedOption { return selectedOption(v) }

// ---- Spinner options ----

// SpinnerSize is an explicit official Fluent Spinner pixel size.
type SpinnerSize float32

const (
	SpinnerExtraTiny  SpinnerSize = SpinnerSize(spinnerExtraTiny)
	SpinnerTiny       SpinnerSize = SpinnerSize(spinnerTiny)
	SpinnerExtraSmall SpinnerSize = SpinnerSize(spinnerExtraSmall)
	SpinnerSmall      SpinnerSize = SpinnerSize(spinnerSmall)
	SpinnerMedium     SpinnerSize = SpinnerSize(spinnerMedium)
	SpinnerLarge      SpinnerSize = SpinnerSize(spinnerLarge)
	SpinnerExtraLarge SpinnerSize = SpinnerSize(spinnerExtraLarge)
	SpinnerHuge       SpinnerSize = SpinnerSize(spinnerHuge)
)

func (s SpinnerSize) applySpinner(p *SpinnerProps) { p.Size = float32(s) }

type invertedOption struct{}

func (o invertedOption) applySpinner(p *SpinnerProps) { p.Inverted = true }
func (o invertedOption) applyTooltip(p *TooltipProps) { p.Inverted = true }

// Inverted selects the inverted appearance for a Spinner or Tooltip.
func Inverted() invertedOption { return invertedOption{} }

// ---- Divider options ----

// DividerAppearance selects the Fluent Divider appearance.
type DividerAppearance string

const (
	DividerDefault DividerAppearance = "default"
	DividerBrand   DividerAppearance = "brand"
	DividerSubtle  DividerAppearance = "subtle"
	DividerStrong  DividerAppearance = "strong"
)

func (a DividerAppearance) applyDivider(p *DividerProps) { p.Appearance = a }

// ---- Field / InfoBar / Tabs / Dialog / Tooltip options ----

type requiredOption struct{}

func (o requiredOption) applyField(p *FieldProps) { p.Required = true }

// Required marks a Field label with a trailing asterisk.
func Required() requiredOption { return requiredOption{} }

type hintOption string

func (o hintOption) applyField(p *FieldProps) { p.Hint = string(o) }

// Hint sets secondary helper text below a Field's control slot.
func Hint(text string) hintOption { return hintOption(text) }

// InfoBarTone selects the Fluent MessageBar-style tone of an InfoBar.
type InfoBarTone string

const (
	InfoBarInfo    InfoBarTone = "info"
	InfoBarSuccess InfoBarTone = "success"
	InfoBarWarning InfoBarTone = "warning"
	InfoBarDanger  InfoBarTone = "danger"
)

func (t InfoBarTone) applyInfoBar(p *InfoBarProps) { p.Tone = t }

type dismissibleOption struct{}

func (o dismissibleOption) applyInfoBar(p *InfoBarProps) { p.Dismissible = true }

// Dismissible adds a close action to an InfoBar.
func Dismissible() dismissibleOption { return dismissibleOption{} }

type dismissOption struct{ fn func(*wenyi.Element) }

func (o dismissOption) applyInfoBar(p *InfoBarProps) { p.OnDismiss = o.fn }

// OnDismiss registers a callback invoked when an InfoBar is closed.
func OnDismiss(fn func(*wenyi.Element)) dismissOption { return dismissOption{fn: fn} }

type tabsControlOption struct{ fn func(*TabsController) }

func (o tabsControlOption) applyTabs(p *TabsProps) { p.OnReady = o.fn }

// TabsControl receives a controller for programmatic tab selection.
func TabsControl(fn func(*TabsController)) tabsControlOption { return tabsControlOption{fn: fn} }

type tabSelectOption struct{ fn func(int) }

func (o tabSelectOption) applyTabs(p *TabsProps) { p.OnSelect = o.fn }

// OnTabSelect registers a callback for tab selection changes.
func OnTabSelect(fn func(int)) tabSelectOption { return tabSelectOption{fn: fn} }

type tabInitialOption int

func (o tabInitialOption) applyTabs(p *TabsProps) { p.Selected = int(o) }

// SelectTab selects the initial tab index.
func SelectTab(index int) tabInitialOption { return tabInitialOption(index) }

type dialogOpenOption bool

func (o dialogOpenOption) applyDialog(p *DialogProps) { p.Open = bool(o) }

// DialogOpen sets the initial open state of a ContentDialog.
func DialogOpen(v bool) dialogOpenOption { return dialogOpenOption(v) }

type dialogBodyOption struct{ fn func(*wenyi.Element) }

func (o dialogBodyOption) applyDialog(p *DialogProps) { p.Body = o.fn }

// DialogBody populates the dialog's content slot (between message and actions).
func DialogBody(fn func(*wenyi.Element)) dialogBodyOption { return dialogBodyOption{fn: fn} }

type dialogConfirmOption struct{ fn func(*wenyi.Element) }

func (o dialogConfirmOption) applyDialog(p *DialogProps) { p.OnConfirm = o.fn }

// OnConfirm registers a callback invoked once per confirm action: the primary
// footer button, Enter on a focused Modal, native Confirm() or an
// accessibility activate.
func OnConfirm(fn func(*wenyi.Element)) dialogConfirmOption { return dialogConfirmOption{fn: fn} }

type dialogCancelOption struct{ fn func(*wenyi.Element) }

func (o dialogCancelOption) applyDialog(p *DialogProps) { p.OnCancel = o.fn }

// OnCancel registers a callback invoked once per cancel action: the
// secondary/close footer button, Escape, a backdrop click, native Cancel() or
// programmatic Cancel(). Programmatic SetOpen(false) closes without invoking
// OnConfirm or OnCancel.
func OnCancel(fn func(*wenyi.Element)) dialogCancelOption { return dialogCancelOption{fn: fn} }

type hideCancelOption struct{}

type confirmLabelOption string

func (o confirmLabelOption) applyDialog(p *DialogProps) { p.ConfirmLabel = string(o) }

// ConfirmLabel overrides the dialog's primary action label ("OK" by default).
func ConfirmLabel(label string) confirmLabelOption { return confirmLabelOption(label) }

type cancelLabelOption string

func (o cancelLabelOption) applyDialog(p *DialogProps) { p.CancelLabel = string(o) }

// CancelLabel overrides the dialog's cancel action label ("Cancel" by default).
func CancelLabel(label string) cancelLabelOption { return cancelLabelOption(label) }

func (o hideCancelOption) applyDialog(p *DialogProps) { p.HideCancel = true }

// HideCancel omits the dialog's cancel (Close) button.
func HideCancel() hideCancelOption { return hideCancelOption{} }

type hideConfirmOption struct{}

func (o hideConfirmOption) applyDialog(p *DialogProps) { p.HideConfirm = true }

// HideConfirm omits the dialog's confirm button.
func HideConfirm() hideConfirmOption { return hideConfirmOption{} }

type tooltipAnchorOption struct{ anchor *wenyi.Element }

func (o tooltipAnchorOption) applyTooltip(p *TooltipProps) { p.Anchor = o.anchor }

// Anchor attaches a Tooltip to the target element so the core shows it while
// the anchor is hovered and positions it next to the anchor.
func Anchor(anchor *wenyi.Element) tooltipAnchorOption { return tooltipAnchorOption{anchor: anchor} }

type tooltipDelayOption int64

func (o tooltipDelayOption) applyTooltip(p *TooltipProps) { p.DelayMS = int64(o) }

// TooltipDelay sets the hover delay in milliseconds before the tooltip opens.
func TooltipDelay(ms int64) tooltipDelayOption { return tooltipDelayOption(ms) }

// DismissDialog is a handler helper that hides the dialog element.
func DismissDialog(el *wenyi.Element) {
	if el != nil && el.Valid() {
		_ = el.SetOpen(false)
	}
}

// ---- ListView options ----

type listViewItemsOption []string

func (o listViewItemsOption) applyListView(p *ListViewProps) {
	p.Items = append([]string(nil), []string(o)...)
}

// Items seeds a ListView with fixed-height text rows by calling the public
// List AppendItem API once per string. Callers can still mutate the returned
// element with AppendItem, SetItemText, RemoveItem or ClearItems.
func Items(items ...string) listViewItemsOption {
	return listViewItemsOption(append([]string(nil), items...))
}

type listViewRowsOption []ListViewRow

func (o listViewRowsOption) applyListView(p *ListViewProps) {
	p.Rows = append([]ListViewRow(nil), []ListViewRow(o)...)
}

// ListViewRows seeds ListView with custom row templates (leading/trailing
// builders, icon, secondary text and disabled rows) through the native List
// row builder while preserving virtualization, selection and scrolling.
func ListViewRows(rows ...ListViewRow) listViewRowsOption {
	return listViewRowsOption(append([]ListViewRow(nil), rows...))
}

// ListViewItems is an alias of ListViewRows using the ListViewItem name.
func ListViewItems(rows ...ListViewItem) listViewRowsOption {
	return listViewRowsOption(append([]ListViewRow(nil), rows...))
}

type listViewRowTemplateOption func(row ListViewRow, index int, host *wenyi.Element)

func (o listViewRowTemplateOption) applyListView(p *ListViewProps) {
	p.RowTemplate = o
}

// ListViewRowTemplate overrides the default custom row composition for each
// materialized row.
func ListViewRowTemplate(fn func(row ListViewRow, index int, host *wenyi.Element)) listViewRowTemplateOption {
	return listViewRowTemplateOption(fn)
}

type listViewItemHeightOption float32

func (o listViewItemHeightOption) applyListView(p *ListViewProps) {
	p.ItemHeight = float32(o)
}

// ItemHeight overrides the ListView row height in logical pixels. Without it
// the row height comes from the Kit's explicit ListViewMetrics size ramp.
func ItemHeight(px float32) listViewItemHeightOption {
	return listViewItemHeightOption(px)
}

type listViewSelectOption int

func (o listViewSelectOption) applyListView(p *ListViewProps) {
	p.SelectedIndex = int(o)
	p.selectedSet = true
}

// SelectItem selects an initial ListView row index (clamped to the available
// rows). It accepts index 0 explicitly; an unset ListView has no selection.
func SelectItem(index int) listViewSelectOption { return listViewSelectOption(index) }

type listViewSelectCallbackOption struct{ fn func(int64) }

func (o listViewSelectCallbackOption) applyListView(p *ListViewProps) {
	p.OnSelect = o.fn
}

// OnSelect registers a callback invoked with the selected ListView row index
// on pointer or programmatic selection changes (WY_EVENT_ITEM_SELECTED).
func OnSelect(fn func(int64)) listViewSelectCallbackOption {
	return listViewSelectCallbackOption{fn: fn}
}
