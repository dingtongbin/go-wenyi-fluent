// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"math"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// ---- ToggleButton ----

// ToggleButtonProps configures k.ToggleButton and the registered
// "<namespace>.togglebutton" factory. Label may also be supplied by the direct
// method argument; the direct argument wins when both are set.
type ToggleButtonProps struct {
	Label         string
	Appearance    ButtonAppearance
	Size          Size
	Icon          string
	Checked       bool
	Indeterminate bool
	ThreeState    bool
	Loading       bool
	Disabled      bool
	Width         float32
	MinWidth      float32
	MaxWidth      float32
	Height        float32
	Grow          bool
	OnChange      func(bool)
	OnStateChange func(checked, indeterminate bool)
	OnClick       func(*wenyi.Element)
	OnReady       func(*ToggleButtonController)
	DebugName     string
}

// ToggleButtonOption configures k.ToggleButton.
type ToggleButtonOption interface{ applyToggleButton(*ToggleButtonProps) }

// ToggleButtonController exposes programmatic control over a ToggleButton's
// checked and indeterminate states.
type ToggleButtonController struct {
	checkedFn        func() bool
	indeterminateFn  func() bool
	setChecked       func(bool)
	setIndeterminate func(bool)
	setState         func(checked, indeterminate bool)
	toggle           func()
}

// Checked reports whether the button is checked.
func (c *ToggleButtonController) Checked() bool {
	if c == nil || c.checkedFn == nil {
		return false
	}
	return c.checkedFn()
}

// Indeterminate reports whether the button is in the indeterminate state.
func (c *ToggleButtonController) Indeterminate() bool {
	if c == nil || c.indeterminateFn == nil {
		return false
	}
	return c.indeterminateFn()
}

// SetChecked sets the checked state and clears indeterminate.
func (c *ToggleButtonController) SetChecked(checked bool) {
	if c != nil && c.setChecked != nil {
		c.setChecked(checked)
	}
}

// SetIndeterminate sets the indeterminate state (clearing checked when true).
func (c *ToggleButtonController) SetIndeterminate(indeterminate bool) {
	if c != nil && c.setIndeterminate != nil {
		c.setIndeterminate(indeterminate)
	}
}

// SetState sets both checked and indeterminate (indeterminate wins).
func (c *ToggleButtonController) SetState(checked, indeterminate bool) {
	if c != nil && c.setState != nil {
		c.setState(checked, indeterminate)
	}
}

// Toggle cycles the state using the configured two-state or three-state rules.
func (c *ToggleButtonController) Toggle() {
	if c != nil && c.toggle != nil {
		c.toggle()
	}
}

type checkedOption bool

func (o checkedOption) applyToggleButton(p *ToggleButtonProps) { p.Checked = bool(o) }

// Checked sets the initial checked state of a ToggleButton.
func Checked(v bool) checkedOption { return checkedOption(v) }

type toggleButtonThreeStateOption struct{}

func (o toggleButtonThreeStateOption) applyToggleButton(p *ToggleButtonProps) { p.ThreeState = true }

// ToggleButtonThreeState enables unchecked -> checked -> indeterminate cycling
// on activation.
func ToggleButtonThreeState() toggleButtonThreeStateOption { return toggleButtonThreeStateOption{} }

type toggleButtonStateChangeOption struct {
	fn func(checked, indeterminate bool)
}

func (o toggleButtonStateChangeOption) applyToggleButton(p *ToggleButtonProps) {
	p.OnStateChange = o.fn
}

// OnToggleStateChange registers a callback receiving both checked and
// indeterminate state whenever activation changes the ToggleButton state.
func OnToggleStateChange(fn func(checked, indeterminate bool)) toggleButtonStateChangeOption {
	return toggleButtonStateChangeOption{fn: fn}
}

type toggleButtonControlOption struct{ fn func(*ToggleButtonController) }

func (o toggleButtonControlOption) applyToggleButton(p *ToggleButtonProps) { p.OnReady = o.fn }

// ToggleButtonControl receives a controller for programmatic state changes.
func ToggleButtonControl(fn func(*ToggleButtonController)) toggleButtonControlOption {
	return toggleButtonControlOption{fn: fn}
}

// ToggleButton builds a WinUI 3 / Fluent 2 toggle button: a native Button with
// unchecked/checked/indeterminate state styles, optional three-state cycling,
// checked change callbacks, controller access, leading icon or loading arc,
// focus ring, disabled state and compact density support.
func (k *Kit) ToggleButton(parent *wenyi.Element, label string, opts ...ToggleButtonOption) *wenyi.Element {
	props := ToggleButtonProps{Label: label, Appearance: ButtonSecondary, Size: SizeMedium}
	for _, opt := range opts {
		if opt != nil {
			opt.applyToggleButton(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	return k.buildToggleButton(parent, props, k.fontsFor(parent))
}

func toggleButtonStates(p Palette, appearance ButtonAppearance, checked, indeterminate bool) ControlStates {
	base := buttonStates(p, appearance)
	if !checked && !indeterminate {
		return base
	}
	states := base
	states.Disabled = base.Disabled
	if indeterminate {
		states.Rest = StateColors{Background: p.BrandBackground2, Foreground: p.BrandForeground2, Border: p.BrandStroke2}
		states.Hover = StateColors{Background: p.BrandBackground2Hover, Foreground: p.BrandForeground2Hover, Border: p.BrandStroke2Hover}
		states.Pressed = StateColors{Background: p.BrandBackground2Pressed, Foreground: p.BrandForeground2Pressed, Border: p.BrandStroke2Pressed}
	} else {
		restBackground, hoverBackground, pressedBackground := p.BrandBackground, p.BrandBackgroundHover, p.BrandBackgroundPressed
		if appearance == ButtonPrimary {
			restBackground, hoverBackground, pressedBackground = p.BrandBackgroundPressed, p.BrandBackgroundPressed, p.BrandBackgroundPressed
		}
		states.Rest = StateColors{Background: restBackground, Foreground: p.ForegroundOnBrand, Border: clearStroke}
		states.Hover = StateColors{Background: hoverBackground, Foreground: p.ForegroundOnBrand, Border: clearStroke}
		states.Pressed = StateColors{Background: pressedBackground, Foreground: p.ForegroundOnBrand, Border: clearStroke}
	}
	states.Focus = states.Rest
	states.Focus.Border = p.StrokeFocus2
	return states
}

func (k *Kit) buildToggleButton(parent *wenyi.Element, props ToggleButtonProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "togglebutton", props.DebugName)
	size := normalizeSize(props.Size)
	appearance := props.Appearance
	if appearance == "" {
		appearance = ButtonSecondary
	}
	rec := k.design.ButtonRecipe(appearance, size)
	checked := props.Checked
	indeterminate := props.Indeterminate
	if indeterminate {
		checked = false
	}
	blocked := props.Disabled || props.Loading
	states := toggleButtonStates(p, appearance, checked, indeterminate)
	node := newVariantButtonNode(k, parent, fonts, variantButtonOptions{
		debugRoot:         debugRoot,
		label:             props.Label,
		icon:              props.Icon,
		appearance:        appearance,
		size:              size,
		states:            states,
		width:             props.Width,
		minWidth:          props.MinWidth,
		maxWidth:          props.MaxWidth,
		height:            props.Height,
		useRecipeMinWidth: true,
		grow:              props.Grow,
		disabled:          blocked,
		loading:           props.Loading,
		ringRadius:        rec.Radius,
	})
	name := props.Label
	if name == "" {
		name = "Toggle button"
	}
	_ = node.el.SetA11y(wenyi.A11yRoleButton, name, "")
	setA11y := func() {
		set := uint32(0)
		if checked {
			set |= wenyi.A11yFlagChecked
		}
		if blocked {
			set |= wenyi.A11yFlagDisabled
		}
		setButtonA11yFlags(node.el, set, wenyi.A11yFlagChecked|wenyi.A11yFlagDisabled)
		value := 0.0
		switch {
		case checked:
			value = 1
		case indeterminate:
			value = 0.5
		}
		_ = node.el.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yValueNow: wenyi.FloatValue(value),
		})
	}
	refresh := func() {
		node.applyStates(toggleButtonStates(p, appearance, checked, indeterminate))
		setA11y()
	}
	applyState := func(nextChecked, nextIndeterminate bool, notify bool) {
		if nextIndeterminate {
			nextChecked = false
		}
		if nextChecked == checked && nextIndeterminate == indeterminate {
			return
		}
		checked, indeterminate = nextChecked, nextIndeterminate
		refresh()
		if notify {
			if props.OnChange != nil {
				props.OnChange(checked)
			}
			if props.OnStateChange != nil {
				props.OnStateChange(checked, indeterminate)
			}
		}
	}
	cycle := func(notify bool) {
		var nextChecked, nextIndeterminate bool
		if props.ThreeState {
			switch {
			case indeterminate:
				nextChecked, nextIndeterminate = false, false
			case checked:
				nextChecked, nextIndeterminate = false, true
			default:
				nextChecked, nextIndeterminate = true, false
			}
		} else if indeterminate {
			nextChecked, nextIndeterminate = true, false
		} else {
			nextChecked, nextIndeterminate = !checked, false
		}
		applyState(nextChecked, nextIndeterminate, notify)
	}
	setA11y()
	_, _ = node.el.OnActivate(func(wenyi.Event) {
		if blocked {
			return
		}
		cycle(true)
		if props.OnClick != nil {
			props.OnClick(node.el)
		}
	})
	if props.OnReady != nil {
		props.OnReady(&ToggleButtonController{
			checkedFn:       func() bool { return checked },
			indeterminateFn: func() bool { return indeterminate },
			setChecked:      func(v bool) { applyState(v, false, true) },
			setIndeterminate: func(v bool) {
				if v {
					applyState(false, true, true)
				} else if indeterminate {
					applyState(checked, false, true)
				}
			},
			setState: func(c, i bool) { applyState(c, i, true) },
			toggle:   func() { cycle(true) },
		})
	}
	return node.el
}

// ---- MenuButton ----

// MenuButtonProps configures k.MenuButton and the registered
// "<namespace>.menubutton" factory. Label may also be supplied by the direct
// method argument; the direct argument wins when both are set.
type MenuButtonProps struct {
	Label           string
	Appearance      ButtonAppearance
	Size            Size
	Icon            string
	Loading         bool
	Disabled        bool
	Width           float32
	MinWidth        float32
	MaxWidth        float32
	Height          float32
	Grow            bool
	Items           []ContextMenuItem
	OnItemActivated func(index int64)
	OnDismissed     func()
	OnClick         func(*wenyi.Element)
	DebugName       string
}

// MenuButtonOption configures k.MenuButton.
type MenuButtonOption interface{ applyMenuButton(*MenuButtonProps) }

// MenuButton builds a WinUI 3 / Fluent 2 menu button: a native Button with a
// trailing chevron that opens an anchored ContextMenu on activation or Down
// key, closes on Escape or item activation, and exposes Expanded/Disabled
// accessibility flags.
func (k *Kit) MenuButton(parent *wenyi.Element, label string, opts ...MenuButtonOption) *wenyi.Element {
	props := MenuButtonProps{Label: label, Appearance: ButtonSecondary, Size: SizeMedium}
	for _, opt := range opts {
		if opt != nil {
			opt.applyMenuButton(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	return k.buildMenuButton(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildMenuButton(parent *wenyi.Element, props MenuButtonProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "menubutton", props.DebugName)
	size := normalizeSize(props.Size)
	appearance := props.Appearance
	if appearance == "" {
		appearance = ButtonSecondary
	}
	rec := k.design.ButtonRecipe(appearance, size)
	blocked := props.Disabled || props.Loading
	node := newVariantButtonNode(k, parent, fonts, variantButtonOptions{
		debugRoot:         debugRoot,
		label:             props.Label,
		icon:              props.Icon,
		appearance:        appearance,
		size:              size,
		states:            buttonStates(p, appearance),
		width:             props.Width,
		minWidth:          props.MinWidth,
		maxWidth:          props.MaxWidth,
		height:            props.Height,
		useRecipeMinWidth: true,
		grow:              props.Grow,
		disabled:          blocked,
		loading:           props.Loading,
		chevron:           true,
		chevronSize:       variantChevronSize(rec),
		ringRadius:        rec.Radius,
	})
	name := props.Label
	if name == "" {
		name = "Menu"
	}
	_ = node.el.SetA11y(wenyi.A11yRoleButton, name, "")
	expanded := false
	setA11y := func() {
		set := uint32(0)
		if expanded {
			set |= wenyi.A11yFlagExpanded
		}
		if blocked {
			set |= wenyi.A11yFlagDisabled
		}
		setButtonA11yFlags(node.el, set, wenyi.A11yFlagExpanded|wenyi.A11yFlagDisabled)
	}
	setA11y()
	var menu *ContextMenu
	menu = k.ContextMenu(parent,
		ContextMenuItems(props.Items...),
		DebugName(debugChildName(debugRoot, "menu")),
		ContextMenuOnItemActivated(func(index int64) {
			expanded = false
			setA11y()
			if props.OnItemActivated != nil {
				props.OnItemActivated(index)
			}
		}),
		ContextMenuOnDismissed(func() {
			expanded = false
			setA11y()
			if props.OnDismissed != nil {
				props.OnDismissed()
			}
		}))
	openMenu := func() {
		if blocked || menu == nil {
			return
		}
		if menu.Open() {
			_ = menu.Close()
			expanded = false
			setA11y()
			return
		}
		r, err := node.el.Layout()
		if err != nil {
			return
		}
		if err := menu.OpenAt(r.X, r.Y+r.H+2); err == nil {
			expanded = true
			setA11y()
		}
	}
	_, _ = node.el.OnActivate(func(wenyi.Event) {
		if blocked {
			return
		}
		if props.OnClick != nil {
			props.OnClick(node.el)
		}
		openMenu()
	})
	_, _ = node.el.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
		if isCapturePhase(ev) || blocked {
			return
		}
		switch ev.Key {
		case 40: // Down opens the anchored menu
			if menu != nil && !menu.Open() {
				openMenu()
			}
		case 27: // Escape closes the menu
			if menu != nil && menu.Open() {
				_ = menu.Dismiss()
			}
		}
	})
	return node.el
}

// ---- SplitButton ----

// SplitButtonProps configures k.SplitButton and the registered
// "<namespace>.splitbutton" factory. Label may also be supplied by the direct
// method argument; the direct argument wins when both are set.
type SplitButtonProps struct {
	Label           string
	Appearance      ButtonAppearance
	Size            Size
	Icon            string
	MenuLabel       string
	Loading         bool
	Disabled        bool
	Width           float32
	MinWidth        float32
	MaxWidth        float32
	Height          float32
	Grow            bool
	Items           []ContextMenuItem
	OnItemActivated func(index int64)
	OnDismissed     func()
	OnClick         func(*wenyi.Element)
	DebugName       string
}

// SplitButtonOption configures k.SplitButton.
type SplitButtonOption interface{ applySplitButton(*SplitButtonProps) }

type splitButtonMenuLabelOption string

func (o splitButtonMenuLabelOption) applySplitButton(p *SplitButtonProps) { p.MenuLabel = string(o) }

// SplitButtonMenuLabel overrides the dropdown button's accessible name
// ("More options").
func SplitButtonMenuLabel(label string) splitButtonMenuLabelOption {
	return splitButtonMenuLabelOption(label)
}

// SplitButton builds a WinUI 3 / Fluent 2 split button: a primary action
// button joined to a chevron dropdown button that opens an anchored
// ContextMenu. The action fires OnClick; the chevron opens/dismisses the menu
// by pointer, Enter/Space or Down, and Escape/activation close it.
func (k *Kit) SplitButton(parent *wenyi.Element, label string, opts ...SplitButtonOption) *wenyi.Element {
	props := SplitButtonProps{Label: label, Appearance: ButtonSecondary, Size: SizeMedium}
	for _, opt := range opts {
		if opt != nil {
			opt.applySplitButton(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	return k.buildSplitButton(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildSplitButton(parent *wenyi.Element, props SplitButtonProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "splitbutton", props.DebugName)
	size := normalizeSize(props.Size)
	appearance := props.Appearance
	if appearance == "" {
		appearance = ButtonSecondary
	}
	rec := k.design.ButtonRecipe(appearance, size)
	height := props.Height
	if height <= 0 {
		height = rec.Height
	}
	radius := rec.Radius
	blocked := props.Disabled || props.Loading
	rootStyle := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Gap(1).
		Height(height).
		FlexShrink(0)
	if props.Width > 0 {
		rootStyle = rootStyle.Width(props.Width)
	}
	if props.MinWidth > 0 {
		rootStyle = rootStyle.MinWidth(props.MinWidth)
	}
	if props.MaxWidth > 0 {
		rootStyle = rootStyle.MaxWidth(props.MaxWidth)
	}
	if props.Grow {
		rootStyle = rootStyle.FlexGrow(1)
	}
	root := wenyi.NewRow(parent, rootStyle)
	setElementDebugName(root, debugRoot)
	groupName := props.Label
	if groupName == "" {
		groupName = "Split button"
	}
	_ = root.SetA11y(wenyi.A11yRoleGroup, groupName, "")

	states := buttonStates(p, appearance)
	action := newVariantButtonNode(k, root, fonts, variantButtonOptions{
		debugRoot:         debugChildName(debugRoot, "action"),
		label:             props.Label,
		icon:              props.Icon,
		appearance:        appearance,
		size:              size,
		states:            states,
		height:            height,
		useRecipeMinWidth: false,
		grow:              true,
		disabled:          blocked,
		loading:           props.Loading,
		useCorners:        true,
		corners:           [4]float32{radius, 0, 0, radius},
		ringRadius:        radius,
	})
	chevronSize := variantChevronSize(rec)
	chevron := newVariantButtonNode(k, root, fonts, variantButtonOptions{
		debugRoot:         debugChildName(debugRoot, "chevron"),
		icon:              IconChevronDown,
		appearance:        appearance,
		size:              size,
		states:            states,
		width:             height,
		height:            height,
		useRecipeMinWidth: false,
		disabled:          blocked,
		useCorners:        true,
		corners:           [4]float32{0, radius, radius, 0},
		paddingZero:       true,
		iconSize:          chevronSize,
		ringRadius:        radius,
	})
	actionName := props.Label
	if actionName == "" {
		actionName = "Action"
	}
	_ = action.el.SetA11y(wenyi.A11yRoleButton, actionName, "")
	menuLabel := props.MenuLabel
	if menuLabel == "" {
		menuLabel = "More options"
	}
	_ = chevron.el.SetA11y(wenyi.A11yRoleButton, menuLabel, "")
	expanded := false
	setA11y := func() {
		setAction := uint32(0)
		if blocked {
			setAction |= wenyi.A11yFlagDisabled
		}
		setButtonA11yFlags(action.el, setAction, wenyi.A11yFlagDisabled)
		setChevron := uint32(0)
		if expanded {
			setChevron |= wenyi.A11yFlagExpanded
		}
		if blocked {
			setChevron |= wenyi.A11yFlagDisabled
		}
		setButtonA11yFlags(chevron.el, setChevron, wenyi.A11yFlagExpanded|wenyi.A11yFlagDisabled)
	}
	setA11y()
	var menu *ContextMenu
	menu = k.ContextMenu(parent,
		ContextMenuItems(props.Items...),
		DebugName(debugChildName(debugRoot, "menu")),
		ContextMenuOnItemActivated(func(index int64) {
			expanded = false
			setA11y()
			if props.OnItemActivated != nil {
				props.OnItemActivated(index)
			}
		}),
		ContextMenuOnDismissed(func() {
			expanded = false
			setA11y()
			if props.OnDismissed != nil {
				props.OnDismissed()
			}
		}))
	openMenu := func() {
		if blocked || menu == nil {
			return
		}
		if menu.Open() {
			_ = menu.Close()
			expanded = false
			setA11y()
			return
		}
		r, err := root.Layout()
		if err != nil {
			return
		}
		if err := menu.OpenAt(r.X, r.Y+r.H+2); err == nil {
			expanded = true
			setA11y()
		}
	}
	_, _ = action.el.OnActivate(func(wenyi.Event) {
		if blocked {
			return
		}
		if props.OnClick != nil {
			props.OnClick(root)
		}
	})
	_, _ = chevron.el.OnActivate(func(wenyi.Event) {
		if blocked {
			return
		}
		openMenu()
	})
	keyHandler := func(ev wenyi.Event) {
		if isCapturePhase(ev) || blocked {
			return
		}
		switch ev.Key {
		case 40: // Down opens the anchored menu
			if menu != nil && !menu.Open() {
				openMenu()
			}
		case 27: // Escape closes the menu
			if menu != nil && menu.Open() {
				_ = menu.Dismiss()
			}
		}
	}
	_, _ = action.el.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, keyHandler)
	_, _ = chevron.el.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, keyHandler)
	return root
}

// ---- CompoundButton ----

// CompoundButtonProps configures k.CompoundButton and the registered
// "<namespace>.compoundbutton" factory. Label and Secondary may also be
// supplied by the direct method arguments; non-empty direct arguments win.
type CompoundButtonProps struct {
	Label      string
	Secondary  string
	Appearance ButtonAppearance
	Size       Size
	Icon       string
	Loading    bool
	Disabled   bool
	Width      float32
	MinWidth   float32
	MaxWidth   float32
	Height     float32
	Grow       bool
	OnClick    func(*wenyi.Element)
	DebugName  string
}

// CompoundButtonOption configures k.CompoundButton.
type CompoundButtonOption interface{ applyCompoundButton(*CompoundButtonProps) }

// CompoundButton builds a WinUI 3 / Fluent 2 compound button: a native Button
// with a left-aligned leading icon/loading arc and a stacked primary label
// plus secondary description line, shared Button state styles, focus ring and
// compact density sizing.
func (k *Kit) CompoundButton(parent *wenyi.Element, label, secondary string, opts ...CompoundButtonOption) *wenyi.Element {
	props := CompoundButtonProps{Label: label, Secondary: secondary, Appearance: ButtonSecondary, Size: SizeMedium}
	for _, opt := range opts {
		if opt != nil {
			opt.applyCompoundButton(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	if secondary != "" {
		props.Secondary = secondary
	}
	return k.buildCompoundButton(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildCompoundButton(parent *wenyi.Element, props CompoundButtonProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "compoundbutton", props.DebugName)
	size := normalizeSize(props.Size)
	appearance := props.Appearance
	if appearance == "" {
		appearance = ButtonSecondary
	}
	rec := k.design.ButtonRecipe(appearance, size)
	height := props.Height
	if height <= 0 {
		height = rec.Height + 24
	}
	blocked := props.Disabled || props.Loading
	secondaryColors := [4]wenyi.Color{p.Foreground2, p.Foreground2Hover, p.Foreground2Pressed, p.ForegroundDisabled}
	if appearance == ButtonPrimary {
		secondaryColors = [4]wenyi.Color{p.ForegroundOnBrand, p.ForegroundOnBrand, p.ForegroundOnBrand, p.ForegroundDisabled}
	}
	node := newVariantButtonNode(k, parent, fonts, variantButtonOptions{
		debugRoot:         debugRoot,
		label:             props.Label,
		secondary:         props.Secondary,
		icon:              props.Icon,
		appearance:        appearance,
		size:              size,
		states:            buttonStates(p, appearance),
		secondaryColors:   secondaryColors,
		width:             props.Width,
		minWidth:          props.MinWidth,
		maxWidth:          props.MaxWidth,
		height:            height,
		useRecipeMinWidth: true,
		grow:              props.Grow,
		disabled:          blocked,
		loading:           props.Loading,
		compound:          true,
		alignStart:        true,
		ringRadius:        rec.Radius,
	})
	name := props.Label
	if name == "" {
		name = props.Secondary
	}
	if name == "" {
		name = "Compound button"
	}
	_ = node.el.SetA11y(wenyi.A11yRoleButton, name, props.Secondary)
	set := uint32(0)
	if blocked {
		set |= wenyi.A11yFlagDisabled
	}
	setButtonA11yFlags(node.el, set, wenyi.A11yFlagDisabled)
	_, _ = node.el.OnActivate(func(wenyi.Event) {
		if blocked {
			return
		}
		if props.OnClick != nil {
			props.OnClick(node.el)
		}
	})
	return node.el
}

// ---- HyperlinkButton ----

// HyperlinkButtonProps configures k.HyperlinkButton and the registered
// "<namespace>.hyperlinkbutton" factory. Label may also be supplied by the
// direct method argument; the direct argument wins when both are set.
type HyperlinkButtonProps struct {
	Label     string
	Size      Size
	Icon      string
	Loading   bool
	Disabled  bool
	Width     float32
	MinWidth  float32
	MaxWidth  float32
	Height    float32
	Grow      bool
	OnClick   func(*wenyi.Element)
	DebugName string
}

// HyperlinkButtonOption configures k.HyperlinkButton.
type HyperlinkButtonOption interface{ applyHyperlinkButton(*HyperlinkButtonProps) }

func hyperlinkButtonStates(p Palette) ControlStates {
	rest := StateColors{Background: clearFill, Foreground: p.ForegroundLink, Border: clearStroke}
	hover := StateColors{Background: clearFill, Foreground: p.ForegroundLinkHover, Border: clearStroke}
	pressed := StateColors{Background: clearFill, Foreground: p.ForegroundLinkPressed, Border: clearStroke}
	disabled := StateColors{Background: clearFill, Foreground: p.ForegroundDisabled, Border: clearStroke}
	focus := rest
	focus.Border = p.StrokeFocus2
	return ControlStates{Rest: rest, Hover: hover, Pressed: pressed, Disabled: disabled, Focus: focus, Invalid: rest}
}

// HyperlinkButton builds a WinUI 3 / Fluent 2 hyperlink button: a transparent
// native Button with brand link foreground colors, hover/pressed link colors,
// optional leading icon/loading arc, focus ring, disabled state and compact
// density support.
func (k *Kit) HyperlinkButton(parent *wenyi.Element, label string, opts ...HyperlinkButtonOption) *wenyi.Element {
	props := HyperlinkButtonProps{Label: label, Size: SizeMedium}
	for _, opt := range opts {
		if opt != nil {
			opt.applyHyperlinkButton(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	return k.buildHyperlinkButton(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildHyperlinkButton(parent *wenyi.Element, props HyperlinkButtonProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "hyperlinkbutton", props.DebugName)
	size := normalizeSize(props.Size)
	rec := k.design.ButtonRecipe(ButtonTransparent, size)
	blocked := props.Disabled || props.Loading
	node := newVariantButtonNode(k, parent, fonts, variantButtonOptions{
		debugRoot:         debugRoot,
		label:             props.Label,
		icon:              props.Icon,
		appearance:        ButtonTransparent,
		size:              size,
		states:            hyperlinkButtonStates(p),
		width:             props.Width,
		minWidth:          props.MinWidth,
		maxWidth:          props.MaxWidth,
		height:            props.Height,
		useRecipeMinWidth: false,
		grow:              props.Grow,
		disabled:          blocked,
		loading:           props.Loading,
		ringRadius:        rec.Radius,
	})
	name := props.Label
	if name == "" {
		name = "Link"
	}
	_ = node.el.SetA11y(wenyi.A11yRoleButton, name, "")
	set := uint32(0)
	if blocked {
		set |= wenyi.A11yFlagDisabled
	}
	setButtonA11yFlags(node.el, set, wenyi.A11yFlagDisabled)
	_, _ = node.el.OnActivate(func(wenyi.Event) {
		if blocked {
			return
		}
		if props.OnClick != nil {
			props.OnClick(node.el)
		}
	})
	return node.el
}

// ---- Shared variant button plumbing ----

type variantButtonOptions struct {
	debugRoot         string
	label             string
	secondary         string
	icon              string
	appearance        ButtonAppearance
	size              Size
	states            ControlStates
	secondaryColors   [4]wenyi.Color
	width             float32
	minWidth          float32
	maxWidth          float32
	height            float32
	useRecipeMinWidth bool
	grow              bool
	disabled          bool
	loading           bool
	chevron           bool
	chevronSize       float32
	iconSize          float32
	compound          bool
	alignStart        bool
	useCorners        bool
	corners           [4]float32
	paddingZero       bool
	ringRadius        float32
}

type variantButtonNode struct {
	k                 *Kit
	el                *wenyi.Element
	content           *wenyi.Element
	icon              *iconElement
	label             *wenyi.Element
	secondary         *wenyi.Element
	chevron           *iconElement
	loading           *wenyi.Canvas
	loadingSize       float32
	fonts             *runtimeFonts
	rec               ControlRecipe
	labelRole         TextRole
	secondaryRole     TextRole
	secondaryColors   [4]wenyi.Color
	width             float32
	minWidth          float32
	maxWidth          float32
	height            float32
	useRecipeMinWidth bool
	grow              bool
	disabled          bool
	loadingFlag       bool
	hover             bool
	pressed           bool
	enabled           bool
	useCorners        bool
	corners           [4]float32
	padding           [4]float32
}

func variantChevronSize(rec ControlRecipe) float32 {
	size := rec.IconSize - 4
	if size < 12 {
		size = 12
	}
	return size
}

func newVariantButtonNode(k *Kit, parent *wenyi.Element, fonts *runtimeFonts, opts variantButtonOptions) *variantButtonNode {
	p := k.design.Palette
	size := normalizeSize(opts.size)
	appearance := opts.appearance
	if appearance == "" {
		appearance = ButtonSecondary
	}
	rec := k.design.ButtonRecipe(appearance, size)
	rec.States = opts.states
	height := opts.height
	if height <= 0 {
		height = rec.Height
	}
	iconSize := opts.iconSize
	if iconSize <= 0 {
		iconSize = rec.IconSize
	}
	chevronSize := opts.chevronSize
	if chevronSize <= 0 {
		chevronSize = variantChevronSize(rec)
	}
	padding := [4]float32{rec.PaddingTop, rec.PaddingRight, rec.PaddingBottom, rec.PaddingLeft}
	if opts.paddingZero {
		padding = [4]float32{}
	}
	secondaryColors := opts.secondaryColors
	if secondaryColors == ([4]wenyi.Color{}) {
		secondaryColors = [4]wenyi.Color{p.Foreground2, p.Foreground2Hover, p.Foreground2Pressed, p.ForegroundDisabled}
	}
	node := &variantButtonNode{
		k:                 k,
		fonts:             fonts,
		rec:               rec,
		labelRole:         rec.Role,
		secondaryRole:     Caption1,
		secondaryColors:   secondaryColors,
		width:             opts.width,
		minWidth:          opts.minWidth,
		maxWidth:          opts.maxWidth,
		height:            height,
		useRecipeMinWidth: opts.useRecipeMinWidth,
		grow:              opts.grow,
		disabled:          opts.disabled,
		loadingFlag:       opts.loading,
		enabled:           !(opts.disabled || opts.loading),
		useCorners:        opts.useCorners,
		corners:           opts.corners,
		padding:           padding,
	}
	lineHeight := Typography(node.labelRole).LineHeight
	ts := roleStyle(node.labelRole, rec.States.Rest.Foreground, fonts)
	el := wenyi.NewButton(parent, "", node.baseStyle(), ts)
	setElementDebugName(el, opts.debugRoot)
	node.el = el
	_ = el.SetTextStyle(ts)

	contentStyle := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Gap(rec.IconGap)
	if opts.compound || opts.alignStart {
		contentStyle = contentStyle.JustifyContent(wenyi.JustifyStart).FlexGrow(1).FlexShrink(1)
	} else {
		contentStyle = contentStyle.JustifyContent(wenyi.JustifyCenter).FlexShrink(0)
	}
	node.content = wenyi.NewRow(el, contentStyle)
	setElementDebugName(node.content, debugChildName(opts.debugRoot, "content"))

	if opts.loading {
		hostStyle := wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Width(iconSize).Height(iconSize).
			FlexShrink(0)
		node.loading = newNamedCanvas(node.content, hostStyle, debugChildName(opts.debugRoot, "loading"))
		node.loadingSize = iconSize
	} else if opts.icon != "" {
		node.icon = k.newIconElement(node.content, opts.icon, IconVariantRegular, iconSize, lineHeight,
			rec.States.Rest.Foreground,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
			fonts, debugChildName(opts.debugRoot, "icon"))
	}
	if opts.compound {
		column := wenyi.NewColumn(node.content, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStart).
			JustifyContent(wenyi.JustifyCenter).
			FlexShrink(0))
		setElementDebugName(column, debugChildName(opts.debugRoot, "text"))
		if opts.label != "" {
			node.label = wenyi.NewText(column, opts.label,
				wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
				roleStyle(node.labelRole, rec.States.Rest.Foreground, fonts))
			setElementDebugName(node.label, debugChildName(opts.debugRoot, "label"))
		}
		if opts.secondary != "" {
			node.secondary = wenyi.NewText(column, opts.secondary,
				wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
				roleStyle(node.secondaryRole, node.secondaryColors[0], fonts))
			setElementDebugName(node.secondary, debugChildName(opts.debugRoot, "secondary"))
		}
	} else if opts.label != "" {
		node.label = wenyi.NewText(node.content, opts.label,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
			roleStyle(node.labelRole, rec.States.Rest.Foreground, fonts))
		setElementDebugName(node.label, debugChildName(opts.debugRoot, "label"))
	}
	if opts.chevron {
		node.chevron = k.newIconElement(node.content, IconChevronDown, IconVariantRegular, chevronSize, lineHeight,
			rec.States.Rest.Foreground,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
			fonts, debugChildName(opts.debugRoot, "chevron"))
	}

	ringRadius := opts.ringRadius
	if ringRadius <= 0 {
		ringRadius = rec.Radius
	}
	attachWinUIFocusRing(el, rec.States.Focus.Border, p.StrokeFocus1, ringRadius,
		-(padding[3] + rec.BorderWidth), -(padding[0] + rec.BorderWidth), opts.debugRoot)

	_, _ = el.OnHoverChange(func(v bool) {
		node.hover = v
		node.refreshColors()
	})
	_, _ = el.OnPressedChange(func(v bool) {
		node.pressed = v
		node.refreshColors()
	})
	_, _ = el.OnEnabledChange(func(v bool) {
		node.enabled = v
		node.refreshColors()
	})
	node.applyStyles()
	if opts.disabled || opts.loading {
		node.enabled = false
		_ = el.SetEnabled(false)
	}
	node.refreshColors()
	return node
}

func (b *variantButtonNode) baseStyleCore() wenyi.Style {
	colors := b.rec.States
	cursor := wenyi.CursorHand
	if b.disabled || b.loadingFlag {
		cursor = wenyi.CursorArrow
	}
	base := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyCenter).
		Gap(0).
		Height(b.height).
		PaddingTRBL(b.padding[0], b.padding[1], b.padding[2], b.padding[3]).
		Background(colors.Rest.Background).
		BorderWidth(b.rec.BorderWidth).
		BorderColor(colors.Rest.Border).
		FlexShrink(0).
		Cursor(cursor)
	if b.useCorners {
		base = base.RadiusCorners(b.corners[0], b.corners[1], b.corners[2], b.corners[3])
	} else {
		base = base.Radius(b.rec.Radius)
	}
	if b.width > 0 {
		base = base.Width(b.width)
	}
	if b.minWidth > 0 {
		base = base.MinWidth(b.minWidth)
	} else if b.useRecipeMinWidth {
		base = base.MinWidth(b.rec.MinWidth)
	}
	if b.maxWidth > 0 {
		base = base.MaxWidth(b.maxWidth)
	}
	if b.grow {
		base = base.FlexGrow(1)
	}
	return base
}

func (b *variantButtonNode) baseStyle() wenyi.Style {
	return b.k.withMotion(b.baseStyleCore(), wenyi.StyleTransitionBackground,
		b.k.design.Motion.ShortMS, b.k.design.Motion.Standard)
}

func (b *variantButtonNode) applyStyles() { b.applyStylesWith(true) }

func (b *variantButtonNode) applyStylesWith(animate bool) {
	base := b.baseStyleCore()
	colors := b.rec.States
	hoverStyle := base.Background(colors.Hover.Background).BorderColor(colors.Hover.Border)
	pressedStyle := base.Background(colors.Pressed.Background).BorderColor(colors.Pressed.Border)
	if animate {
		base = b.k.withMotion(base, wenyi.StyleTransitionBackground,
			b.k.design.Motion.ShortMS, b.k.design.Motion.Standard)
		hoverStyle = b.k.withMotion(hoverStyle, wenyi.StyleTransitionBackground,
			b.k.design.Motion.ShortMS, b.k.design.Motion.Standard)
		pressedStyle = b.k.withMotion(pressedStyle, wenyi.StyleTransitionBackground,
			b.k.design.Motion.ShortMS, b.k.design.Motion.Standard)
	}
	_ = b.el.SetStyle(base)
	_ = b.el.SetHoverStyle(hoverStyle)
	_ = b.el.SetPressedStyle(pressedStyle)
	_ = b.el.SetStateStyle(wenyi.StateFocus, base.BorderColor(colors.Focus.Border))
	_ = b.el.SetDisabledStyle(b.k.withMotionInstant(base.Background(colors.Disabled.Background).BorderColor(colors.Disabled.Border), wenyi.StyleTransitionBackground))
}

func (b *variantButtonNode) applyStates(states ControlStates) {
	b.rec.States = states
	// Checked/indeterminate state changes apply immediately; install the
	// transition-bearing rest/hover/focus styles after the instant pass so
	// hover/press leave transitions still animate without delaying the state
	// change while the button is focused or hovered.
	b.applyStylesWith(false)
	b.applyStylesWith(true)
	b.refreshColors()
}

func (b *variantButtonNode) refreshColors() {
	colors := b.rec.States
	enabled := b.enabled && !b.disabled && !b.loadingFlag
	foreground := colors.Rest.Foreground
	secondary := b.secondaryColors[0]
	switch {
	case !enabled:
		foreground = colors.Disabled.Foreground
		secondary = b.secondaryColors[3]
	case b.pressed:
		foreground = colors.Pressed.Foreground
		secondary = b.secondaryColors[2]
	case b.hover:
		foreground = colors.Hover.Foreground
		secondary = b.secondaryColors[1]
	}
	if b.label != nil {
		_ = b.label.SetTextStyle(roleStyle(b.labelRole, foreground, b.fonts))
	}
	if b.secondary != nil {
		_ = b.secondary.SetTextStyle(roleStyle(b.secondaryRole, secondary, b.fonts))
	}
	if b.icon != nil {
		b.icon.SetColor(foreground)
	}
	if b.chevron != nil {
		b.chevron.SetColor(foreground)
	}
	if b.loading != nil {
		b.drawLoading(foreground)
	}
}

func (b *variantButtonNode) drawLoading(color wenyi.Color) {
	if b.loading == nil {
		return
	}
	size := b.loadingSize
	stroke := float32(2)
	if size <= 16 {
		stroke = 1.5
	}
	center := size * 0.5
	radius := center - stroke*0.75
	_ = b.loading.Update(func(d *wenyi.CanvasDraw) {
		overlayArc(d, center, center, radius, float32(-math.Pi/2), float32(math.Pi*1.5), stroke, color)
	})
}

func setButtonA11yFlags(el *wenyi.Element, set, clear uint32) {
	if el == nil || !el.Valid() {
		return
	}
	flags := uint64(0)
	if info, err := el.A11y(); err == nil {
		flags = uint64(info.Flags)
	}
	flags &^= uint64(clear)
	flags |= uint64(set)
	_ = el.SetMany(map[wenyi.Property]wenyi.Value{
		wenyi.PropA11yFlags: wenyi.UintValue(flags),
	})
}

// ---- Shared and variant option plumbing ----

func (a ButtonAppearance) applyToggleButton(p *ToggleButtonProps)     { p.Appearance = a }
func (a ButtonAppearance) applyMenuButton(p *MenuButtonProps)         { p.Appearance = a }
func (a ButtonAppearance) applySplitButton(p *SplitButtonProps)       { p.Appearance = a }
func (a ButtonAppearance) applyCompoundButton(p *CompoundButtonProps) { p.Appearance = a }

func (s Size) applyToggleButton(p *ToggleButtonProps)       { p.Size = s }
func (s Size) applyMenuButton(p *MenuButtonProps)           { p.Size = s }
func (s Size) applySplitButton(p *SplitButtonProps)         { p.Size = s }
func (s Size) applyCompoundButton(p *CompoundButtonProps)   { p.Size = s }
func (s Size) applyHyperlinkButton(p *HyperlinkButtonProps) { p.Size = s }

func (o widthOption) applyToggleButton(p *ToggleButtonProps)       { p.Width = float32(o) }
func (o widthOption) applyMenuButton(p *MenuButtonProps)           { p.Width = float32(o) }
func (o widthOption) applySplitButton(p *SplitButtonProps)         { p.Width = float32(o) }
func (o widthOption) applyCompoundButton(p *CompoundButtonProps)   { p.Width = float32(o) }
func (o widthOption) applyHyperlinkButton(p *HyperlinkButtonProps) { p.Width = float32(o) }

func (o heightOption) applyToggleButton(p *ToggleButtonProps)       { p.Height = float32(o) }
func (o heightOption) applyMenuButton(p *MenuButtonProps)           { p.Height = float32(o) }
func (o heightOption) applySplitButton(p *SplitButtonProps)         { p.Height = float32(o) }
func (o heightOption) applyCompoundButton(p *CompoundButtonProps)   { p.Height = float32(o) }
func (o heightOption) applyHyperlinkButton(p *HyperlinkButtonProps) { p.Height = float32(o) }

func (o minWidthOption) applyToggleButton(p *ToggleButtonProps)       { p.MinWidth = float32(o) }
func (o minWidthOption) applyMenuButton(p *MenuButtonProps)           { p.MinWidth = float32(o) }
func (o minWidthOption) applySplitButton(p *SplitButtonProps)         { p.MinWidth = float32(o) }
func (o minWidthOption) applyCompoundButton(p *CompoundButtonProps)   { p.MinWidth = float32(o) }
func (o minWidthOption) applyHyperlinkButton(p *HyperlinkButtonProps) { p.MinWidth = float32(o) }

func (o maxWidthOption) applyToggleButton(p *ToggleButtonProps)       { p.MaxWidth = float32(o) }
func (o maxWidthOption) applyMenuButton(p *MenuButtonProps)           { p.MaxWidth = float32(o) }
func (o maxWidthOption) applySplitButton(p *SplitButtonProps)         { p.MaxWidth = float32(o) }
func (o maxWidthOption) applyCompoundButton(p *CompoundButtonProps)   { p.MaxWidth = float32(o) }
func (o maxWidthOption) applyHyperlinkButton(p *HyperlinkButtonProps) { p.MaxWidth = float32(o) }

func (o growOption) applyToggleButton(p *ToggleButtonProps)       { p.Grow = bool(o) }
func (o growOption) applyMenuButton(p *MenuButtonProps)           { p.Grow = bool(o) }
func (o growOption) applySplitButton(p *SplitButtonProps)         { p.Grow = bool(o) }
func (o growOption) applyCompoundButton(p *CompoundButtonProps)   { p.Grow = bool(o) }
func (o growOption) applyHyperlinkButton(p *HyperlinkButtonProps) { p.Grow = bool(o) }

func (o disabledOption) applyToggleButton(p *ToggleButtonProps)       { p.Disabled = true }
func (o disabledOption) applyMenuButton(p *MenuButtonProps)           { p.Disabled = true }
func (o disabledOption) applySplitButton(p *SplitButtonProps)         { p.Disabled = true }
func (o disabledOption) applyCompoundButton(p *CompoundButtonProps)   { p.Disabled = true }
func (o disabledOption) applyHyperlinkButton(p *HyperlinkButtonProps) { p.Disabled = true }

func (o iconOption) applyToggleButton(p *ToggleButtonProps)       { p.Icon = string(o) }
func (o iconOption) applyMenuButton(p *MenuButtonProps)           { p.Icon = string(o) }
func (o iconOption) applySplitButton(p *SplitButtonProps)         { p.Icon = string(o) }
func (o iconOption) applyCompoundButton(p *CompoundButtonProps)   { p.Icon = string(o) }
func (o iconOption) applyHyperlinkButton(p *HyperlinkButtonProps) { p.Icon = string(o) }

func (o clickOption) applyToggleButton(p *ToggleButtonProps)       { p.OnClick = o.fn }
func (o clickOption) applyMenuButton(p *MenuButtonProps)           { p.OnClick = o.fn }
func (o clickOption) applySplitButton(p *SplitButtonProps)         { p.OnClick = o.fn }
func (o clickOption) applyCompoundButton(p *CompoundButtonProps)   { p.OnClick = o.fn }
func (o clickOption) applyHyperlinkButton(p *HyperlinkButtonProps) { p.OnClick = o.fn }

func (o indeterminateOption) applyToggleButton(p *ToggleButtonProps) { p.Indeterminate = true }

func (o changeBoolOption) applyToggleButton(p *ToggleButtonProps) { p.OnChange = o.fn }

type loadingOption bool

func (o loadingOption) applyToggleButton(p *ToggleButtonProps)       { p.Loading = bool(o) }
func (o loadingOption) applyMenuButton(p *MenuButtonProps)           { p.Loading = bool(o) }
func (o loadingOption) applySplitButton(p *SplitButtonProps)         { p.Loading = bool(o) }
func (o loadingOption) applyCompoundButton(p *CompoundButtonProps)   { p.Loading = bool(o) }
func (o loadingOption) applyHyperlinkButton(p *HyperlinkButtonProps) { p.Loading = bool(o) }

// Loading sets the button's loading state: activation is blocked, the control
// is disabled and a leading loading arc replaces the leading icon.
func Loading(v bool) loadingOption { return loadingOption(v) }

func (o contextMenuItemsOption) applyMenuButton(p *MenuButtonProps) {
	p.Items = append([]ContextMenuItem(nil), []ContextMenuItem(o)...)
}
func (o contextMenuItemsOption) applySplitButton(p *SplitButtonProps) {
	p.Items = append([]ContextMenuItem(nil), []ContextMenuItem(o)...)
}

func (o contextMenuActivateOption) applyMenuButton(p *MenuButtonProps) {
	p.OnItemActivated = o.fn
}
func (o contextMenuActivateOption) applySplitButton(p *SplitButtonProps) {
	p.OnItemActivated = o.fn
}

func (o contextMenuDismissedOption) applyMenuButton(p *MenuButtonProps) {
	p.OnDismissed = o.fn
}
func (o contextMenuDismissedOption) applySplitButton(p *SplitButtonProps) {
	p.OnDismissed = o.fn
}

var (
	_ ToggleButtonOption = ButtonSecondary
	_ ToggleButtonOption = SizeMedium
	_ ToggleButtonOption = Width(0)
	_ ToggleButtonOption = Height(0)
	_ ToggleButtonOption = MinWidth(0)
	_ ToggleButtonOption = MaxWidth(0)
	_ ToggleButtonOption = Grow()
	_ ToggleButtonOption = Disabled()
	_ ToggleButtonOption = Icon("")
	_ ToggleButtonOption = OnClick(nil)
	_ ToggleButtonOption = Indeterminate()
	_ ToggleButtonOption = OnChange(nil)
	_ ToggleButtonOption = Checked(false)
	_ ToggleButtonOption = ToggleButtonThreeState()
	_ ToggleButtonOption = OnToggleStateChange(nil)
	_ ToggleButtonOption = ToggleButtonControl(nil)
	_ ToggleButtonOption = Loading(false)
	_ ToggleButtonOption = debugNameOption("")

	_ MenuButtonOption = ButtonSecondary
	_ MenuButtonOption = SizeMedium
	_ MenuButtonOption = Width(0)
	_ MenuButtonOption = Height(0)
	_ MenuButtonOption = MinWidth(0)
	_ MenuButtonOption = MaxWidth(0)
	_ MenuButtonOption = Grow()
	_ MenuButtonOption = Disabled()
	_ MenuButtonOption = Icon("")
	_ MenuButtonOption = OnClick(nil)
	_ MenuButtonOption = Loading(false)
	_ MenuButtonOption = ContextMenuItems()
	_ MenuButtonOption = ContextMenuOnItemActivated(nil)
	_ MenuButtonOption = ContextMenuOnDismissed(nil)
	_ MenuButtonOption = debugNameOption("")

	_ SplitButtonOption = ButtonSecondary
	_ SplitButtonOption = SizeMedium
	_ SplitButtonOption = Width(0)
	_ SplitButtonOption = Height(0)
	_ SplitButtonOption = MinWidth(0)
	_ SplitButtonOption = MaxWidth(0)
	_ SplitButtonOption = Grow()
	_ SplitButtonOption = Disabled()
	_ SplitButtonOption = Icon("")
	_ SplitButtonOption = OnClick(nil)
	_ SplitButtonOption = Loading(false)
	_ SplitButtonOption = SplitButtonMenuLabel("")
	_ SplitButtonOption = ContextMenuItems()
	_ SplitButtonOption = ContextMenuOnItemActivated(nil)
	_ SplitButtonOption = ContextMenuOnDismissed(nil)
	_ SplitButtonOption = debugNameOption("")

	_ CompoundButtonOption = ButtonSecondary
	_ CompoundButtonOption = SizeMedium
	_ CompoundButtonOption = Width(0)
	_ CompoundButtonOption = Height(0)
	_ CompoundButtonOption = MinWidth(0)
	_ CompoundButtonOption = MaxWidth(0)
	_ CompoundButtonOption = Grow()
	_ CompoundButtonOption = Disabled()
	_ CompoundButtonOption = Icon("")
	_ CompoundButtonOption = OnClick(nil)
	_ CompoundButtonOption = Loading(false)
	_ CompoundButtonOption = debugNameOption("")

	_ HyperlinkButtonOption = SizeMedium
	_ HyperlinkButtonOption = Width(0)
	_ HyperlinkButtonOption = Height(0)
	_ HyperlinkButtonOption = MinWidth(0)
	_ HyperlinkButtonOption = MaxWidth(0)
	_ HyperlinkButtonOption = Grow()
	_ HyperlinkButtonOption = Disabled()
	_ HyperlinkButtonOption = Icon("")
	_ HyperlinkButtonOption = OnClick(nil)
	_ HyperlinkButtonOption = Loading(false)
	_ HyperlinkButtonOption = debugNameOption("")
)
