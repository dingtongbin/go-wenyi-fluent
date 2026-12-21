// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// SearchBoxProps configures k.SearchBox and the registered
// "<namespace>.searchbox" factory.
type SearchBoxProps struct {
	Value       string
	Placeholder string
	Size        Size
	Width       float32
	MinWidth    float32
	Grow        bool
	Disabled    bool
	ReadOnly    bool
	Invalid     bool
	// Label is the accessible name for the search field ("Search" by default).
	Label string
	// ClearLabel overrides the clear action's accessible name ("Clear search").
	ClearLabel string
	// OnChange receives the full field text after committed input changes,
	// including a trailing empty value from the clear action.
	OnChange func(string)
	// OnSearch receives the field text when Enter is pressed while the search
	// field is focused.
	OnSearch func(string)
	// DebugName overrides the component root debug name.
	DebugName string
}

// SearchBoxOption configures k.SearchBox. Shared input options such as Size,
// Width, MinWidth, Grow, Placeholder, Disabled, ReadOnly, Invalid,
// OnTextChange, ClearLabel and DebugName apply.
type SearchBoxOption interface{ applySearchBox(*SearchBoxProps) }

func (s Size) applySearchBox(p *SearchBoxProps)              { p.Size = s }
func (o widthOption) applySearchBox(p *SearchBoxProps)       { p.Width = float32(o) }
func (o minWidthOption) applySearchBox(p *SearchBoxProps)    { p.MinWidth = float32(o) }
func (o growOption) applySearchBox(p *SearchBoxProps)        { p.Grow = bool(o) }
func (o disabledOption) applySearchBox(p *SearchBoxProps)    { p.Disabled = true }
func (o readOnlyOption) applySearchBox(p *SearchBoxProps)    { p.ReadOnly = true }
func (o invalidOption) applySearchBox(p *SearchBoxProps)     { p.Invalid = true }
func (o placeholderOption) applySearchBox(p *SearchBoxProps) { p.Placeholder = string(o) }
func (o textChangeOption) applySearchBox(p *SearchBoxProps)  { p.OnChange = o.fn }
func (o clearLabelOption) applySearchBox(p *SearchBoxProps)  { p.ClearLabel = string(o) }

type searchLabelOption string

func (o searchLabelOption) applySearchBox(p *SearchBoxProps) { p.Label = string(o) }

// SearchLabel sets the search field's accessible name ("Search" by default).
func SearchLabel(label string) searchLabelOption { return searchLabelOption(label) }

type searchSubmitOption struct{ fn func(string) }

func (o searchSubmitOption) applySearchBox(p *SearchBoxProps) { p.OnSearch = o.fn }

// OnSearch registers a callback invoked with the current field text when
// Enter is pressed while the SearchBox is focused.
func OnSearch(fn func(string)) searchSubmitOption { return searchSubmitOption{fn: fn} }

var (
	_ SearchBoxOption = SizeMedium
	_ SearchBoxOption = Width(0)
	_ SearchBoxOption = MinWidth(0)
	_ SearchBoxOption = Grow()
	_ SearchBoxOption = Disabled()
	_ SearchBoxOption = ReadOnly()
	_ SearchBoxOption = Invalid()
	_ SearchBoxOption = Placeholder("")
	_ SearchBoxOption = OnTextChange(nil)
	_ SearchBoxOption = ClearLabel("")
	_ SearchBoxOption = DebugName("")
	_ SearchBoxOption = SearchLabel("")
	_ SearchBoxOption = OnSearch(nil)
)

// SearchBox builds a Fluent SearchBox over the shared TextBox recipe: a
// leading search icon, conditional clear action with accessible name,
// disabled/read-only/invalid states, compact density support and Enter submit
// callback. The native field carries the TextInput accessibility role with the
// configurable Search label (wenyi has no separate search role).
func (k *Kit) SearchBox(parent *wenyi.Element, value string, opts ...SearchBoxOption) *wenyi.Element {
	props := SearchBoxProps{Value: value}
	for _, opt := range opts {
		if opt != nil {
			opt.applySearchBox(&props)
		}
	}
	if value != "" {
		props.Value = value
	}
	return k.buildSearchBox(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildSearchBox(parent *wenyi.Element, props SearchBoxProps, fonts *runtimeFonts) *wenyi.Element {
	clearLabel := props.ClearLabel
	if clearLabel == "" {
		clearLabel = "Clear search"
	}
	tbProps := TextBoxProps{
		Value:          props.Value,
		Placeholder:    props.Placeholder,
		Size:           props.Size,
		Width:          props.Width,
		MinWidth:       props.MinWidth,
		Grow:           props.Grow,
		Disabled:       props.Disabled,
		ReadOnly:       props.ReadOnly,
		Invalid:        props.Invalid,
		LeadingIcon:    IconSearch,
		ClearButton:    true,
		ClearLabel:     clearLabel,
		OnChange:       props.OnChange,
		DebugName:      props.DebugName,
		debugComponent: "searchbox",
	}
	el := k.buildTextBox(parent, tbProps, fonts)
	if el == nil || !el.Valid() {
		return el
	}
	label := props.Label
	if label == "" {
		label = "Search"
	}
	_ = el.SetA11y(wenyi.A11yRoleTextInput, label, "")
	if props.OnSearch != nil && !props.Disabled {
		cb := props.OnSearch
		_, _ = el.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
			if isCapturePhase(ev) {
				return
			}
			if ev.Key == 13 { // Enter
				cb(el.Text())
			}
		})
	}
	return el
}
