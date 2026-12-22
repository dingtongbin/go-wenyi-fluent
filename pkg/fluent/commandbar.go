// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"math"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// CommandBarItem describes one CommandBar action or separator. Actions are
// primary (shown in the bar, collapsing into overflow when the explicit bar
// Width is too narrow) unless Secondary is true (always placed in the overflow
// menu; Primary=true can be used as an explicit primary marker). Separator rows
// render as a thin divider. Toggle rows (Toggle or Checked) flip Checked state
// on activation and expose Button role with Checked/ValueNow semantics. Items
// with a non-empty menu slice render a menu action button (with a trailing
// chevron in icon+label mode) that opens an anchored generic Menu; selecting a
// menu item invokes OnMenuAction with the MenuItem index path. OnClick runs for
// simple and toggle actions (after a toggle state change).
type CommandBarItem struct {
	ID           string
	Label        string
	A11yName     string
	Icon         string
	Disabled     bool
	Primary      bool
	Secondary    bool
	Separator    bool
	Toggle       bool
	Checked      bool
	Items        []MenuItem
	OnClick      func()
	OnMenuAction func(path []int)
}

// CommandBarProps configures k.CommandBar and the registered
// "<namespace>.commandbar" factory. Width is the explicit bar width used for
// overflow computation; zero sizes the bar to its natural content width.
type CommandBarProps struct {
	Items           []CommandBarItem
	Label           string
	Size            Size
	IconOnly        bool
	OverflowLabel   string
	Width           float32
	Background      wenyi.Color
	BorderWidth     float32
	BorderColor     wenyi.Color
	Radius          float32
	RTL             bool
	OnItemActivated func(index int, path []int)
	OnToggle        func(index int, checked bool)
	OnReady         func(*CommandBarController)
	DebugName       string

	borderSet bool
	radiusSet bool
}

// CommandBarOption configures k.CommandBar. Shared Size, Width, Background,
// Border, Radius, RTL and DebugName options apply with explicit local values.
type CommandBarOption interface{ applyCommandBar(*CommandBarProps) }

// CommandBarController exposes programmatic overflow, width and toggle state
// control over a CommandBar.
type CommandBarController struct {
	overflowCountFn func() int
	visibleCountFn  func() int
	widthFn         func() float32
	setWidthFn      func(float32)
	checkedFn       func(int) bool
	setCheckedFn    func(int, bool)
	refreshFn       func()
	itemCountFn     func() int
}

// OverflowCount returns the number of action rows currently placed in the
// overflow menu (secondary actions plus collapsed primary actions).
func (c *CommandBarController) OverflowCount() int {
	if c == nil || c.overflowCountFn == nil {
		return 0
	}
	return c.overflowCountFn()
}

// VisibleActionCount returns the number of primary action buttons currently
// visible in the bar (separators excluded).
func (c *CommandBarController) VisibleActionCount() int {
	if c == nil || c.visibleCountFn == nil {
		return 0
	}
	return c.visibleCountFn()
}

// Width returns the current explicit bar width (0 means natural width).
func (c *CommandBarController) Width() float32 {
	if c == nil || c.widthFn == nil {
		return 0
	}
	return c.widthFn()
}

// SetWidth updates the explicit bar width and recomputes overflow. A
// non-positive width sizes the bar to its natural content width.
func (c *CommandBarController) SetWidth(width float32) {
	if c == nil || c.setWidthFn == nil {
		return
	}
	c.setWidthFn(width)
}

// Checked returns the toggle state for the item index (false for non-toggle or
// invalid indexes).
func (c *CommandBarController) Checked(index int) bool {
	if c == nil || c.checkedFn == nil {
		return false
	}
	return c.checkedFn(index)
}

// SetChecked updates a toggle item's checked state without invoking callbacks.
func (c *CommandBarController) SetChecked(index int, checked bool) {
	if c == nil || c.setCheckedFn == nil {
		return
	}
	c.setCheckedFn(index, checked)
}

// Refresh recomputes overflow visibility from the current width and items.
func (c *CommandBarController) Refresh() {
	if c != nil && c.refreshFn != nil {
		c.refreshFn()
	}
}

// ItemCount returns the total number of items (including separators).
func (c *CommandBarController) ItemCount() int {
	if c == nil || c.itemCountFn == nil {
		return 0
	}
	return c.itemCountFn()
}

type commandBarItemsOption []CommandBarItem

func cloneCommandBarItem(item CommandBarItem) CommandBarItem {
	out := item
	out.Items = cloneMenuItems(item.Items)
	return out
}

func cloneCommandBarItems(items []CommandBarItem) []CommandBarItem {
	if len(items) == 0 {
		return nil
	}
	out := make([]CommandBarItem, len(items))
	for i := range items {
		out[i] = cloneCommandBarItem(items[i])
	}
	return out
}

func (o commandBarItemsOption) applyCommandBar(p *CommandBarProps) {
	p.Items = cloneCommandBarItems([]CommandBarItem(o))
}

// CommandBarItems seeds the CommandBar items. Item and menu slices are copied.
func CommandBarItems(items ...CommandBarItem) commandBarItemsOption {
	return commandBarItemsOption(cloneCommandBarItems(items))
}

type commandBarLabelOption string

func (o commandBarLabelOption) applyCommandBar(p *CommandBarProps) { p.Label = string(o) }

// CommandBarLabel sets the accessible Group name of the bar ("Command bar").
func CommandBarLabel(label string) commandBarLabelOption { return commandBarLabelOption(label) }

type commandBarIconOnlyOption bool

func (o commandBarIconOnlyOption) applyCommandBar(p *CommandBarProps) { p.IconOnly = bool(o) }

// CommandBarIconOnly renders action buttons as square icon-only buttons. When
// true, labels remain available as accessible names/descriptions and in the
// overflow menu.
func CommandBarIconOnly(v bool) commandBarIconOnlyOption {
	return commandBarIconOnlyOption(v)
}

type commandBarOverflowLabelOption string

func (o commandBarOverflowLabelOption) applyCommandBar(p *CommandBarProps) {
	p.OverflowLabel = string(o)
}

// CommandBarOverflowLabel sets the overflow button's accessible name ("More
// options").
func CommandBarOverflowLabel(label string) commandBarOverflowLabelOption {
	return commandBarOverflowLabelOption(label)
}

type commandBarActivateOption struct{ fn func(int, []int) }

func (o commandBarActivateOption) applyCommandBar(p *CommandBarProps) {
	p.OnItemActivated = o.fn
}

// CommandBarOnItemActivated registers the activation callback. index is the
// original item index (separators included); path is nil for simple/toggle
// actions and the MenuItem index path for menu action selections.
func CommandBarOnItemActivated(fn func(index int, path []int)) commandBarActivateOption {
	return commandBarActivateOption{fn: fn}
}

type commandBarToggleOption struct{ fn func(int, bool) }

func (o commandBarToggleOption) applyCommandBar(p *CommandBarProps) {
	p.OnToggle = o.fn
}

// CommandBarOnToggle registers a callback invoked after a toggle action flips
// state.
func CommandBarOnToggle(fn func(index int, checked bool)) commandBarToggleOption {
	return commandBarToggleOption{fn: fn}
}

type commandBarControlOption struct{ fn func(*CommandBarController) }

func (o commandBarControlOption) applyCommandBar(p *CommandBarProps) { p.OnReady = o.fn }

// CommandBarControl receives a controller for overflow/width/toggle control.
func CommandBarControl(fn func(*CommandBarController)) commandBarControlOption {
	return commandBarControlOption{fn: fn}
}

func (s Size) applyCommandBar(p *CommandBarProps)             { p.Size = s }
func (o widthOption) applyCommandBar(p *CommandBarProps)      { p.Width = float32(o) }
func (o backgroundOption) applyCommandBar(p *CommandBarProps) { p.Background = wenyi.Color(o) }
func (o rtlOption) applyCommandBar(p *CommandBarProps)        { p.RTL = bool(o) }
func (o borderOption) applyCommandBar(p *CommandBarProps) {
	p.BorderWidth = o.width
	p.BorderColor = o.color
	p.borderSet = true
}
func (o radiusOption) applyCommandBar(p *CommandBarProps) {
	p.Radius = float32(o)
	p.radiusSet = true
}

var (
	_ CommandBarOption = SizeMedium
	_ CommandBarOption = Width(0)
	_ CommandBarOption = Background(wenyi.Color{})
	_ CommandBarOption = Border(0, wenyi.Color{})
	_ CommandBarOption = Radius(0)
	_ CommandBarOption = RTL()
	_ CommandBarOption = CommandBarItems()
	_ CommandBarOption = CommandBarLabel("")
	_ CommandBarOption = CommandBarIconOnly(false)
	_ CommandBarOption = CommandBarOverflowLabel("")
	_ CommandBarOption = CommandBarOnItemActivated(nil)
	_ CommandBarOption = CommandBarOnToggle(nil)
	_ CommandBarOption = CommandBarControl(nil)
	_ CommandBarOption = debugNameOption("")
)

type commandBarVisual struct {
	btn     *wenyi.Element
	icon    *iconElement
	label   *wenyi.Element
	chevron *iconElement
	hover   bool
	pressed bool
	apply   func()
	setA11y func()
}

// CommandBar builds a WinUI 3 / Fluent 2 command bar: a horizontal toolbar of
// subtle native Button actions (icon+label or icon-only), separators, toggle
// actions, menu actions backed by anchored generic Menus, secondary actions and
// responsive overflow collapsing into an overflow Menu at an explicit Width,
// with roving keyboard focus, RTL ordering/arrow inversion and compact density
// support. Overflow visibility is recomputed from the explicit Width option or
// CommandBarController.SetWidth/Refresh (wenyi exposes no element resize event).
func (k *Kit) CommandBar(parent *wenyi.Element, opts ...CommandBarOption) *wenyi.Element {
	props := CommandBarProps{Label: "Command bar", OverflowLabel: "More options", Size: SizeMedium}
	for _, opt := range opts {
		if opt != nil {
			opt.applyCommandBar(&props)
		}
	}
	return k.buildCommandBar(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildCommandBar(parent *wenyi.Element, props CommandBarProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "commandbar", props.DebugName)
	size := normalizeSize(props.Size)
	recipe := k.design.ButtonRecipe(ButtonSubtle, size)
	metrics := k.design.Metrics.CommandBar
	if metrics.PaddingH < 0 {
		metrics.PaddingH = 0
	}
	if metrics.Gap < 0 {
		metrics.Gap = 0
	}
	if metrics.SeparatorWidth <= 0 {
		metrics.SeparatorWidth = 9
	}
	if metrics.SeparatorHeight <= 0 {
		metrics.SeparatorHeight = 20
	}
	label := props.Label
	if label == "" {
		label = "Command bar"
	}
	overflowLabel := props.OverflowLabel
	if overflowLabel == "" {
		overflowLabel = "More options"
	}
	items := cloneCommandBarItems(props.Items)
	roleSpec := Typography(recipe.Role)
	fontSize := roleSpec.FontSize
	lineHeight := roleSpec.LineHeight
	chevronSize := variantChevronSize(recipe)
	overflowW := recipe.Height

	isSecondary := func(item CommandBarItem) bool {
		return item.Secondary && !item.Primary
	}

	toggle := make([]bool, len(items))
	checked := make([]bool, len(items))
	widths := make([]float32, len(items))
	for i, item := range items {
		if item.Separator {
			widths[i] = metrics.SeparatorWidth
			continue
		}
		toggle[i] = item.Toggle || item.Checked
		checked[i] = item.Checked
		if props.IconOnly || item.Label == "" {
			widths[i] = recipe.Height
			continue
		}
		contentW := float32(0)
		if item.Icon != "" {
			contentW += recipe.IconSize
		}
		if item.Label != "" {
			if contentW > 0 {
				contentW += recipe.IconGap
			}
			contentW += estimateTextWidth(item.Label, fontSize)
		}
		if len(item.Items) > 0 {
			if contentW > 0 {
				contentW += recipe.IconGap
			}
			contentW += chevronSize
		}
		w := 2*recipe.PaddingLeft + contentW + 2*recipe.BorderWidth
		if w < recipe.Height {
			w = recipe.Height
		}
		widths[i] = w
	}

	rootBaseStyle := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyStart).
		Gap(metrics.Gap).
		Height(recipe.Height).
		PaddingTRBL(0, metrics.PaddingH, 0, metrics.PaddingH).
		FlexShrink(0)
	if props.RTL {
		rootBaseStyle = rootBaseStyle.JustifyContent(wenyi.JustifyEnd)
	}
	if props.Background != (wenyi.Color{}) {
		rootBaseStyle = rootBaseStyle.Background(props.Background)
	} else {
		rootBaseStyle = rootBaseStyle.Background(clearFill)
	}
	borderW := float32(0)
	if props.borderSet {
		borderW = props.BorderWidth
	} else if props.BorderWidth > 0 {
		borderW = props.BorderWidth
	}
	if borderW > 0 {
		borderColor := p.Stroke2
		if props.BorderColor != (wenyi.Color{}) {
			borderColor = props.BorderColor
		}
		rootBaseStyle = rootBaseStyle.BorderWidth(borderW).BorderColor(borderColor)
	}
	radius := float32(0)
	if props.radiusSet {
		radius = props.Radius
	} else if props.Radius > 0 {
		radius = props.Radius
	}
	if radius > 0 {
		rootBaseStyle = rootBaseStyle.Radius(radius)
	}
	root := wenyi.NewRow(parent, rootBaseStyle)
	setElementDebugName(root, debugRoot)
	_ = root.SetA11y(wenyi.A11yRoleGroup, label, "")

	actionBtns := make([]*wenyi.Element, len(items))
	sepEls := make([]*wenyi.Element, len(items))
	visuals := make([]*commandBarVisual, len(items))
	actionMenus := make([]*Menu, len(items))
	actionMenuOpen := make([]bool, len(items))
	primaryVisible := make([]bool, len(items))
	overflowSentinel := len(items)

	var (
		overflowBtn       *wenyi.Element
		overflowVisual    *commandBarVisual
		overflowMenu      *Menu
		overflowExpanded  bool
		overflowShown     bool
		overflowActionMap []int
		rovingOrder       []int
		activeFocus       = -1
		currentWidth      float32
		lastFitWidth      float32 = -1
		overflowCount     int
		visibleCount      int
		applyLayout       func(float32)
		buildOverflowMenu func() ([]MenuItem, []int)
		activateAction    func(int)
		invokeMenuAction  func(int, []int)
		setActiveFocus    func(int, bool)
		updateFocusable   func()
		moveFocus         func(int) bool
		focusForIndex     func(int) *wenyi.Element
		handleBarKey      func(int, bool, wenyi.Event)
		toggleOverflow    func()
		handleOverflowAct func([]int)
	)

	actionStates := func(i int) (restBg, hoverBg, pressedBg, restFg, hoverFg, pressedFg wenyi.Color) {
		item := items[i]
		if item.Disabled {
			return clearFill, clearFill, clearFill, p.ForegroundDisabled, p.ForegroundDisabled, p.ForegroundDisabled
		}
		if toggle[i] && checked[i] {
			return p.BrandBackground, p.BrandBackgroundHover, p.BrandBackgroundPressed,
				p.ForegroundOnBrand, p.ForegroundOnBrand, p.ForegroundOnBrand
		}
		return clearFill, p.SubtleBackgroundHover, p.SubtleBackgroundPressed,
			p.Foreground1, p.Foreground1Hover, p.Foreground1Pressed
	}

	buildOverflowButton := func() *wenyi.Element {
		geom := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Gap(0).
			Width(overflowW).Height(recipe.Height).
			Padding(0).
			Background(clearFill).
			BorderWidth(recipe.BorderWidth).
			BorderColor(clearStroke).
			Radius(recipe.Radius).
			FlexShrink(0).
			Cursor(wenyi.CursorHand)
		ts := roleStyle(recipe.Role, p.Foreground1, fonts)
		btn := wenyi.NewButton(root, "", geom, ts)
		debugBtn := debugRoot + ".overflow"
		setElementDebugName(btn, debugBtn)
		_ = btn.SetTextStyle(ts)
		_ = btn.SetHoverStyle(geom.Background(p.SubtleBackgroundHover))
		_ = btn.SetPressedStyle(geom.Background(p.SubtleBackgroundPressed))
		_ = btn.SetStateStyle(wenyi.StateFocus, geom.BorderColor(p.StrokeFocus2))
		_ = btn.SetDisabledStyle(geom.Background(clearFill))
		attachWinUIFocusRing(btn, p.StrokeFocus2, p.StrokeFocus1, recipe.Radius,
			-recipe.BorderWidth, -recipe.BorderWidth, debugBtn)
		content := wenyi.NewRow(btn, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			FlexShrink(0))
		setElementDebugName(content, debugBtn+".content")
		icon := k.newIconElement(content, IconMore, IconVariantRegular, recipe.IconSize, lineHeight,
			p.Foreground1, wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
			fonts, debugBtn+".icon")
		vis := &commandBarVisual{btn: btn, icon: icon}
		apply := func() {
			fg := p.Foreground1
			switch {
			case vis.pressed:
				fg = p.Foreground1Pressed
			case vis.hover:
				fg = p.Foreground1Hover
			}
			_ = btn.SetTextStyle(roleStyle(recipe.Role, fg, fonts))
			if vis.icon != nil {
				vis.icon.SetColor(fg)
			}
		}
		setA11y := func() {
			_ = btn.SetA11y(wenyi.A11yRoleButton, overflowLabel, "")
			flags := uint32(0)
			if overflowExpanded {
				flags |= wenyi.A11yFlagExpanded
			}
			setButtonA11yFlags(btn, flags, wenyi.A11yFlagExpanded)
		}
		vis.apply = apply
		vis.setA11y = setA11y
		overflowVisual = vis
		overflowBtn = btn
		apply()
		setA11y()
		_, _ = btn.OnHoverChange(func(v bool) {
			vis.hover = v
			apply()
		})
		_, _ = btn.OnPressedChange(func(v bool) {
			vis.pressed = v
			apply()
		})
		_, _ = btn.OnFocusChange(func(v bool) {
			if v {
				setActiveFocus(overflowSentinel, false)
			}
		})
		_, _ = btn.OnActivate(func(wenyi.Event) { toggleOverflow() })
		_, _ = btn.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
			if isCapturePhase(ev) {
				return
			}
			setActiveFocus(overflowSentinel, true)
		})
		_, _ = btn.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
			handleBarKey(overflowSentinel, true, ev)
		})
		overflowMenu = k.Menu(root,
			MenuItems(),
			MenuLabel(overflowLabel),
			MenuAnchor(btn),
			MenuOnItemActivated(func(path []int) { handleOverflowAct(path) }),
			MenuOnOpenChange(func(open bool) {
				overflowExpanded = open
				if overflowVisual != nil && overflowVisual.setA11y != nil {
					overflowVisual.setA11y()
				}
			}),
			DebugName(debugRoot+".overflow-menu"),
		)
		return btn
	}

	buildActionButton := func(i int) *wenyi.Element {
		item := items[i]
		iconOnly := props.IconOnly || item.Label == ""
		paddingL, paddingR := recipe.PaddingLeft, recipe.PaddingRight
		paddingT, paddingB := recipe.PaddingTop, recipe.PaddingBottom
		if iconOnly {
			paddingL, paddingR = 0, 0
		}
		restBg, _, _, restFg, _, _ := actionStates(i)
		geom := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Gap(0).
			Width(widths[i]).Height(recipe.Height).
			PaddingTRBL(paddingT, paddingR, paddingB, paddingL).
			Background(restBg).
			BorderWidth(recipe.BorderWidth).
			BorderColor(clearStroke).
			Radius(recipe.Radius).
			FlexShrink(0)
		cursor := wenyi.CursorHand
		if item.Disabled {
			cursor = wenyi.CursorArrow
		}
		geom = geom.Cursor(cursor)
		ts := roleStyle(recipe.Role, restFg, fonts)
		btn := wenyi.NewButton(root, "", geom, ts)
		debugItem := debugRoot + ".item[" + itoa(i) + "]"
		setElementDebugName(btn, debugItem)
		_ = btn.SetTextStyle(ts)
		attachWinUIFocusRing(btn, p.StrokeFocus2, p.StrokeFocus1, recipe.Radius,
			-(paddingL + recipe.BorderWidth), -(paddingT + recipe.BorderWidth), debugItem)
		if item.Disabled {
			_ = btn.SetEnabled(false)
		}
		content := wenyi.NewRow(btn, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Gap(recipe.IconGap).
			FlexShrink(0))
		setElementDebugName(content, debugItem+".content")
		var icon *iconElement
		var labelEl *wenyi.Element
		var chevron *iconElement
		if item.Icon != "" {
			icon = k.newIconElement(content, item.Icon, IconVariantRegular, recipe.IconSize, lineHeight,
				restFg, wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
				fonts, debugItem+".icon")
		}
		if !iconOnly && item.Label != "" {
			labelEl = wenyi.NewText(content, item.Label,
				wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
				roleStyle(recipe.Role, restFg, fonts))
			setElementDebugName(labelEl, debugItem+".label")
		}
		if !iconOnly && len(item.Items) > 0 {
			chevron = k.newIconElement(content, IconChevronDown, IconVariantRegular, chevronSize, lineHeight,
				restFg, wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
				fonts, debugItem+".chevron")
		}
		vis := &commandBarVisual{btn: btn, icon: icon, label: labelEl, chevron: chevron}
		applyStyles := func() {
			restBg, hoverBg, pressedBg, restFg, hoverFg, pressedFg := actionStates(i)
			_ = btn.SetStyle(geom.Background(restBg).BorderColor(clearStroke))
			_ = btn.SetHoverStyle(geom.Background(hoverBg))
			_ = btn.SetPressedStyle(geom.Background(pressedBg))
			_ = btn.SetStateStyle(wenyi.StateFocus, geom.Background(restBg).BorderColor(p.StrokeFocus2))
			_ = btn.SetDisabledStyle(geom.Background(clearFill))
			fg := restFg
			if !item.Disabled {
				switch {
				case vis.pressed:
					fg = pressedFg
				case vis.hover:
					fg = hoverFg
				}
			}
			_ = btn.SetTextStyle(roleStyle(recipe.Role, fg, fonts))
			if labelEl != nil {
				_ = labelEl.SetTextStyle(roleStyle(recipe.Role, fg, fonts))
			}
			if icon != nil {
				icon.SetColor(fg)
			}
			if chevron != nil {
				chevron.SetColor(fg)
			}
		}
		name := item.A11yName
		if name == "" {
			name = item.Label
		}
		if name == "" {
			name = "Command"
		}
		desc := ""
		if iconOnly && item.Label != "" {
			desc = item.Label
		}
		_ = btn.SetA11y(wenyi.A11yRoleButton, name, desc)
		setA11y := func() {
			flags := uint32(0)
			if item.Disabled {
				flags |= wenyi.A11yFlagDisabled
			}
			if toggle[i] && checked[i] {
				flags |= wenyi.A11yFlagChecked
			}
			if actionMenuOpen[i] {
				flags |= wenyi.A11yFlagExpanded
			}
			setButtonA11yFlags(btn, flags, wenyi.A11yFlagDisabled|wenyi.A11yFlagChecked|wenyi.A11yFlagExpanded)
			value := 0.0
			if toggle[i] && checked[i] {
				value = 1
			}
			_ = btn.SetMany(map[wenyi.Property]wenyi.Value{
				wenyi.PropA11yValueNow: wenyi.FloatValue(value),
			})
		}
		vis.apply = applyStyles
		vis.setA11y = setA11y
		visuals[i] = vis
		actionBtns[i] = btn
		applyStyles()
		setA11y()
		_, _ = btn.OnHoverChange(func(v bool) {
			vis.hover = v
			applyStyles()
		})
		_, _ = btn.OnPressedChange(func(v bool) {
			vis.pressed = v
			applyStyles()
		})
		_, _ = btn.OnFocusChange(func(v bool) {
			if v {
				setActiveFocus(i, false)
			}
		})
		_, _ = btn.OnActivate(func(wenyi.Event) {
			if item.Disabled {
				return
			}
			if len(item.Items) > 0 {
				if actionMenuOpen[i] {
					if actionMenus[i] != nil {
						_ = actionMenus[i].Close()
					}
					return
				}
				if actionMenus[i] != nil {
					_ = actionMenus[i].OpenBelow(btn)
				}
				return
			}
			activateAction(i)
		})
		_, _ = btn.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
			if isCapturePhase(ev) || item.Disabled {
				return
			}
			setActiveFocus(i, true)
		})
		_, _ = btn.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
			handleBarKey(i, false, ev)
		})
		if len(item.Items) > 0 {
			actionMenus[i] = k.Menu(root,
				MenuItems(item.Items...),
				MenuLabel(name),
				MenuAnchor(btn),
				MenuOnItemActivated(func(path []int) { invokeMenuAction(i, path) }),
				MenuOnOpenChange(func(open bool) {
					actionMenuOpen[i] = open
					if visuals[i] != nil && visuals[i].setA11y != nil {
						visuals[i].setA11y()
					}
				}),
				DebugName(debugItem+".menu"),
			)
		}
		return btn
	}

	buildSeparator := func(i int) *wenyi.Element {
		wrap := wenyi.NewRow(root, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Width(metrics.SeparatorWidth).
			Height(recipe.Height).
			FlexShrink(0))
		debugSep := debugRoot + ".separator[" + itoa(i) + "]"
		setElementDebugName(wrap, debugSep)
		line := wenyi.NewContainer(wrap, wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Width(StrokeThin).
			Height(metrics.SeparatorHeight).
			Background(p.Stroke2))
		setElementDebugName(line, debugSep+".line")
		_ = wrap.SetA11y(wenyi.A11yRoleNone, "", "")
		_ = wrap.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yFlags: wenyi.UintValue(uint64(wenyi.A11yFlagHidden)),
		})
		return wrap
	}

	buildChildren := func() {
		if props.RTL && overflowBtn == nil {
			buildOverflowButton()
		}
		if props.RTL {
			for i := len(items) - 1; i >= 0; i-- {
				item := items[i]
				if isSecondary(item) {
					continue
				}
				if item.Separator {
					sepEls[i] = buildSeparator(i)
					continue
				}
				actionBtns[i] = buildActionButton(i)
			}
		} else {
			for i, item := range items {
				if isSecondary(item) {
					continue
				}
				if item.Separator {
					sepEls[i] = buildSeparator(i)
					continue
				}
				actionBtns[i] = buildActionButton(i)
			}
		}
		if !props.RTL && overflowBtn == nil {
			buildOverflowButton()
		}
	}
	buildChildren()

	focusForIndex = func(index int) *wenyi.Element {
		if index == overflowSentinel {
			return overflowBtn
		}
		if index >= 0 && index < len(actionBtns) {
			return actionBtns[index]
		}
		return nil
	}

	updateFocusable = func() {
		validActive := false
		for _, idx := range rovingOrder {
			if idx == activeFocus {
				validActive = true
				break
			}
		}
		if !validActive {
			if len(rovingOrder) > 0 {
				activeFocus = rovingOrder[0]
			} else {
				activeFocus = -1
			}
		}
		for i, btn := range actionBtns {
			if btn == nil || !btn.Valid() {
				continue
			}
			_ = btn.SetFocusable(i == activeFocus && primaryVisible[i] && !items[i].Disabled)
		}
		if overflowBtn != nil && overflowBtn.Valid() {
			_ = overflowBtn.SetFocusable(overflowShown && activeFocus == overflowSentinel)
		}
	}

	setActiveFocus = func(index int, focus bool) {
		found := false
		for _, idx := range rovingOrder {
			if idx == index {
				found = true
				break
			}
		}
		if !found {
			return
		}
		activeFocus = index
		updateFocusable()
		if focus {
			if el := focusForIndex(index); el != nil && el.Valid() {
				_ = el.Focus()
			}
		}
	}

	moveFocus = func(direction int) bool {
		if len(rovingOrder) == 0 {
			return false
		}
		pos := -1
		for i, idx := range rovingOrder {
			if idx == activeFocus {
				pos = i
				break
			}
		}
		var next int
		if pos < 0 {
			if direction >= 0 {
				next = rovingOrder[0]
			} else {
				next = rovingOrder[len(rovingOrder)-1]
			}
		} else {
			next = rovingOrder[(pos+direction+len(rovingOrder))%len(rovingOrder)]
		}
		setActiveFocus(next, true)
		return true
	}

	buildOverflowMenu = func() ([]MenuItem, []int) {
		type overflowEntry struct {
			orig int
			sep  bool
		}
		var raw []overflowEntry
		for i, item := range items {
			if isSecondary(item) {
				continue
			}
			if item.Separator {
				if !primaryVisible[i] {
					raw = append(raw, overflowEntry{orig: i, sep: true})
				}
				continue
			}
			if !primaryVisible[i] {
				raw = append(raw, overflowEntry{orig: i})
			}
		}
		for i, item := range items {
			if !isSecondary(item) {
				continue
			}
			raw = append(raw, overflowEntry{orig: i, sep: item.Separator})
		}
		norm := make([]overflowEntry, 0, len(raw))
		for _, e := range raw {
			if e.sep {
				if len(norm) == 0 || norm[len(norm)-1].sep {
					continue
				}
				norm = append(norm, e)
				continue
			}
			norm = append(norm, e)
		}
		for len(norm) > 0 && norm[len(norm)-1].sep {
			norm = norm[:len(norm)-1]
		}
		out := make([]MenuItem, 0, len(norm))
		mapping := make([]int, 0, len(norm))
		for _, e := range norm {
			if e.sep {
				out = append(out, MenuItem{Separator: true})
				mapping = append(mapping, -1)
				continue
			}
			item := items[e.orig]
			mi := MenuItem{
				ID:        item.ID,
				Label:     item.Label,
				A11yName:  item.A11yName,
				Icon:      item.Icon,
				Disabled:  item.Disabled,
				Checkable: toggle[e.orig],
				Checked:   checked[e.orig],
			}
			if len(item.Items) > 0 {
				mi.Submenu = cloneMenuItems(item.Items)
			}
			out = append(out, mi)
			mapping = append(mapping, e.orig)
		}
		return out, mapping
	}

	applyLayout = func(width float32) {
		if math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
			width = currentWidth
		}
		if width < 0 {
			width = 0
		}
		currentWidth = width
		fitWidth := width
		if fitWidth <= 0 {
			fitWidth = naturalAvailableWidth(root)
		}
		lastFitWidth = fitWidth
		for i := range primaryVisible {
			primaryVisible[i] = false
		}
		secondaryHasAction := false
		hasAnyPrimaryAction := false
		for _, item := range items {
			if item.Separator {
				continue
			}
			if isSecondary(item) {
				secondaryHasAction = true
			} else {
				hasAnyPrimaryAction = true
			}
		}
		naturalAll := float32(0)
		primaryChildren := 0
		for i, item := range items {
			if isSecondary(item) {
				continue
			}
			if primaryChildren > 0 {
				naturalAll += metrics.Gap
			}
			naturalAll += widths[i]
			primaryChildren++
		}
		overflowNeeded := false
		if fitWidth > 0 {
			if secondaryHasAction {
				overflowNeeded = true
			} else if 2*metrics.PaddingH+naturalAll > fitWidth+0.01 {
				overflowNeeded = true
			}
		} else if secondaryHasAction {
			overflowNeeded = true
		}

		focusedBefore := -2
		if overflowBtn != nil && overflowBtn.Valid() && overflowBtn.Focused() {
			focusedBefore = overflowSentinel
		}
		for i, btn := range actionBtns {
			if btn != nil && btn.Valid() && btn.Focused() {
				focusedBefore = i
			}
		}

		if !overflowNeeded {
			for i, item := range items {
				if isSecondary(item) {
					continue
				}
				primaryVisible[i] = true
			}
			overflowShown = false
		} else {
			overflowShown = true
			maxContent := float32(-1)
			if fitWidth > 0 {
				maxContent = fitWidth - 2*metrics.PaddingH - overflowW
				if hasAnyPrimaryAction && maxContent > 0 {
					maxContent -= metrics.Gap
				}
				if maxContent < 0 {
					maxContent = 0
				}
			}
			used := float32(0)
			visibleActions := 0
			pendingSep := -1
			stopped := false
			for i, item := range items {
				if isSecondary(item) {
					continue
				}
				if item.Separator {
					if visibleActions > 0 && !stopped && pendingSep < 0 {
						pendingSep = i
					}
					continue
				}
				if stopped {
					continue
				}
				extra := float32(0)
				if visibleActions > 0 {
					extra += metrics.Gap
					if pendingSep >= 0 {
						extra += metrics.SeparatorWidth + metrics.Gap
					}
				}
				if maxContent >= 0 && used+extra+widths[i] > maxContent+0.01 {
					stopped = true
					pendingSep = -1
					continue
				}
				if pendingSep >= 0 && visibleActions > 0 {
					primaryVisible[pendingSep] = true
					used += metrics.SeparatorWidth + metrics.Gap
				}
				pendingSep = -1
				if visibleActions > 0 {
					used += metrics.Gap
				}
				primaryVisible[i] = true
				used += widths[i]
				visibleActions++
			}
		}

		ovItems, _ := buildOverflowMenu()
		if overflowShown && len(ovItems) == 0 {
			overflowShown = false
		}

		for i, item := range items {
			if isSecondary(item) {
				continue
			}
			if item.Separator {
				if sepEls[i] != nil && sepEls[i].Valid() {
					_ = sepEls[i].SetVisible(primaryVisible[i])
				}
				continue
			}
			if actionBtns[i] != nil && actionBtns[i].Valid() {
				_ = actionBtns[i].SetVisible(primaryVisible[i])
			}
			if !primaryVisible[i] && actionMenus[i] != nil && actionMenus[i].Open() {
				_ = actionMenus[i].Close()
			}
		}
		if overflowBtn != nil && overflowBtn.Valid() {
			_ = overflowBtn.SetVisible(overflowShown)
		}
		if !overflowShown && overflowMenu != nil && overflowMenu.Open() {
			_ = overflowMenu.Close()
		}

		visibleW := float32(0)
		visibleChildren := 0
		visibleActionsCount := 0
		for i, item := range items {
			if isSecondary(item) || !primaryVisible[i] {
				continue
			}
			if visibleChildren > 0 {
				visibleW += metrics.Gap
			}
			visibleW += widths[i]
			visibleChildren++
			if !item.Separator {
				visibleActionsCount++
			}
		}
		if overflowShown {
			if visibleChildren > 0 {
				visibleW += metrics.Gap
			}
			visibleW += overflowW
			visibleChildren++
		}
		rootWidth := width
		if rootWidth <= 0 {
			rootWidth = 2*metrics.PaddingH + visibleW
		}
		_ = root.SetStyle(rootBaseStyle.Width(rootWidth))

		rovingOrder = rovingOrder[:0]
		for i, item := range items {
			if isSecondary(item) || item.Separator || !primaryVisible[i] || item.Disabled {
				continue
			}
			rovingOrder = append(rovingOrder, i)
		}
		if overflowShown {
			rovingOrder = append(rovingOrder, overflowSentinel)
		}
		updateFocusable()
		if focusedBefore >= 0 && focusedBefore != activeFocus {
			if el := focusForIndex(activeFocus); el != nil && el.Valid() {
				_ = el.Focus()
			}
		}
		overflowCount = 0
		for _, mi := range ovItems {
			if !mi.Separator {
				overflowCount++
			}
		}
		visibleCount = visibleActionsCount
	}

	activateAction = func(index int) {
		if index < 0 || index >= len(items) {
			return
		}
		item := items[index]
		if item.Disabled || item.Separator {
			return
		}
		if toggle[index] {
			checked[index] = !checked[index]
		}
		if vis := visuals[index]; vis != nil {
			if vis.apply != nil {
				vis.apply()
			}
			if vis.setA11y != nil {
				vis.setA11y()
			}
		}
		if item.OnClick != nil {
			item.OnClick()
		}
		if props.OnItemActivated != nil {
			props.OnItemActivated(index, nil)
		}
		if toggle[index] && props.OnToggle != nil {
			props.OnToggle(index, checked[index])
		}
	}

	invokeMenuAction = func(index int, path []int) {
		if index < 0 || index >= len(items) {
			return
		}
		item := items[index]
		if item.Disabled {
			return
		}
		copied := append([]int(nil), path...)
		if item.OnMenuAction != nil {
			item.OnMenuAction(copied)
		}
		if props.OnItemActivated != nil {
			props.OnItemActivated(index, copied)
		}
	}

	toggleOverflow = func() {
		if !overflowShown || overflowMenu == nil {
			return
		}
		if overflowMenu.Open() {
			_ = overflowMenu.Close()
			return
		}
		menuItems, mapping := buildOverflowMenu()
		if len(menuItems) == 0 {
			return
		}
		overflowActionMap = mapping
		_ = overflowMenu.SetItems(menuItems)
		_ = overflowMenu.OpenBelow(overflowBtn)
	}

	handleOverflowAct = func(path []int) {
		if len(path) == 0 {
			return
		}
		mapIdx := path[0]
		if mapIdx < 0 || mapIdx >= len(overflowActionMap) {
			return
		}
		orig := overflowActionMap[mapIdx]
		if orig < 0 || orig >= len(items) {
			return
		}
		item := items[orig]
		if item.Separator {
			return
		}
		if len(item.Items) > 0 {
			if len(path) > 1 {
				invokeMenuAction(orig, path[1:])
			}
			return
		}
		activateAction(orig)
	}

	handleBarKey = func(index int, isOverflow bool, ev wenyi.Event) {
		if isCapturePhase(ev) {
			return
		}
		switch ev.Key {
		case 37, 39: // Left/Right
			dir := 1
			if ev.Key == 37 {
				dir = -1
			}
			if props.RTL {
				dir = -dir
			}
			moveFocus(dir)
		case 40, 38: // Down/Up
			if isOverflow {
				if overflowShown {
					toggleOverflow()
				}
			} else if index >= 0 && index < len(items) && !items[index].Disabled &&
				len(items[index].Items) > 0 && actionMenus[index] != nil {
				if actionMenus[index].Open() {
					_ = actionMenus[index].Close()
				} else {
					_ = actionMenus[index].OpenBelow(actionBtns[index])
				}
			}
		case 27: // Escape
			if isOverflow && overflowMenu != nil && overflowMenu.Open() {
				_ = overflowMenu.Close()
			} else if !isOverflow && index >= 0 && index < len(items) && actionMenus[index] != nil && actionMenus[index].Open() {
				_ = actionMenus[index].Close()
			}
		}
	}

	applyLayout(props.Width)

	if props.OnReady != nil {
		props.OnReady(&CommandBarController{
			overflowCountFn: func() int { return overflowCount },
			visibleCountFn:  func() int { return visibleCount },
			widthFn:         func() float32 { return currentWidth },
			setWidthFn: func(width float32) {
				if math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
					return
				}
				applyLayout(width)
			},
			checkedFn: func(index int) bool {
				if index < 0 || index >= len(items) || !toggle[index] {
					return false
				}
				return checked[index]
			},
			setCheckedFn: func(index int, value bool) {
				if index < 0 || index >= len(items) || !toggle[index] {
					return
				}
				if checked[index] == value {
					return
				}
				checked[index] = value
				if vis := visuals[index]; vis != nil {
					if vis.apply != nil {
						vis.apply()
					}
					if vis.setA11y != nil {
						vis.setA11y()
					}
				}
			},
			refreshFn:   func() { applyLayout(currentWidth) },
			itemCountFn: func() int { return len(items) },
		})
	}
	_, _ = root.OnLayoutChanged(func(wenyi.Rect) {
		if currentWidth > 0 {
			return
		}
		fit := naturalAvailableWidth(root)
		if math.Abs(float64(fit-lastFitWidth)) > 0.5 {
			applyLayout(0)
		}
	})
	return root
}
