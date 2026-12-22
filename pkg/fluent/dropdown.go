// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"strings"
	"time"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// DropdownItem describes one selectable option in a Dropdown.
type DropdownItem struct {
	Label       string
	Description string
	Icon        string
	Disabled    bool
}

// DropdownProps configures k.Dropdown and the registered
// "<namespace>.dropdown" factory. Selected is a zero-based option index; -1
// shows the placeholder. The Kit.Dropdown constructor defaults to -1 unless
// DropdownSelected is supplied; a zero-valued registry props value selects the
// first option when Items is non-empty.
type DropdownProps struct {
	Items       []DropdownItem
	Selected    int
	Placeholder string
	Label       string
	Size        Size
	Invalid     bool
	Disabled    bool
	Controlled  bool
	Width       float32
	MinWidth    float32
	MaxWidth    float32
	Height      float32
	Grow        bool
	OnChange    func(index int)
	OnReady     func(*DropdownController)
	DebugName   string
}

// DropdownOption configures k.Dropdown.
type DropdownOption interface{ applyDropdown(*DropdownProps) }

// DropdownController exposes programmatic control over a Dropdown.
type DropdownController struct {
	selectedFn func() int
	setFn      func(int)
	openFn     func() bool
	setOpenFn  func(bool)
	count      int
}

// Selected returns the current zero-based selected index, or -1 for none.
func (c *DropdownController) Selected() int {
	if c == nil || c.selectedFn == nil {
		return -1
	}
	return c.selectedFn()
}

// SetSelected updates the selected option index (-1 clears selection) without
// invoking OnChange.
func (c *DropdownController) SetSelected(index int) {
	if c != nil && c.setFn != nil {
		c.setFn(index)
	}
}

// Count returns the number of options.
func (c *DropdownController) Count() int {
	if c == nil {
		return 0
	}
	return c.count
}

// Open reports whether the option popup is open.
func (c *DropdownController) Open() bool {
	if c == nil || c.openFn == nil {
		return false
	}
	return c.openFn()
}

// SetOpen opens or closes the option popup programmatically.
func (c *DropdownController) SetOpen(open bool) {
	if c != nil && c.setOpenFn != nil {
		c.setOpenFn(open)
	}
}

// Close closes the option popup and restores focus to the trigger.
func (c *DropdownController) Close() {
	if c != nil && c.setOpenFn != nil {
		c.setOpenFn(false)
	}
}

type dropdownItemsOption []DropdownItem

func (o dropdownItemsOption) applyDropdown(p *DropdownProps) {
	p.Items = append([]DropdownItem(nil), []DropdownItem(o)...)
}

// DropdownItems seeds the selectable options. The slice is copied.
func DropdownItems(items ...DropdownItem) dropdownItemsOption {
	return dropdownItemsOption(append([]DropdownItem(nil), items...))
}

type dropdownSelectedOption int

func (o dropdownSelectedOption) applyDropdown(p *DropdownProps) { p.Selected = int(o) }

// DropdownSelected sets the initial zero-based selected option index; -1
// selects none and shows the placeholder.
func DropdownSelected(index int) dropdownSelectedOption { return dropdownSelectedOption(index) }

type dropdownPlaceholderOption string

func (o dropdownPlaceholderOption) applyDropdown(p *DropdownProps) { p.Placeholder = string(o) }

// DropdownPlaceholder overrides the placeholder text shown without a selection
// ("Select an option").
func DropdownPlaceholder(text string) dropdownPlaceholderOption {
	return dropdownPlaceholderOption(text)
}

type dropdownLabelOption string

func (o dropdownLabelOption) applyDropdown(p *DropdownProps) { p.Label = string(o) }

// DropdownLabel sets the accessible name of the dropdown trigger and list
// ("Dropdown").
func DropdownLabel(label string) dropdownLabelOption { return dropdownLabelOption(label) }

type dropdownControlledOption bool

func (o dropdownControlledOption) applyDropdown(p *DropdownProps) { p.Controlled = bool(o) }

// DropdownControlled makes option selection request changes through OnChange
// without mutating internal state; apply the selection with the controller's
// SetSelected.
func DropdownControlled(v bool) dropdownControlledOption { return dropdownControlledOption(v) }

type dropdownChangeOption struct{ fn func(int) }

func (o dropdownChangeOption) applyDropdown(p *DropdownProps) { p.OnChange = o.fn }

// OnDropdownChange registers a callback invoked with the requested zero-based
// option index when the user selects an option.
func OnDropdownChange(fn func(int)) dropdownChangeOption { return dropdownChangeOption{fn: fn} }

type dropdownControlOption struct{ fn func(*DropdownController) }

func (o dropdownControlOption) applyDropdown(p *DropdownProps) { p.OnReady = o.fn }

// DropdownControl receives a controller for programmatic selection and
// popup control.
func DropdownControl(fn func(*DropdownController)) dropdownControlOption {
	return dropdownControlOption{fn: fn}
}

var (
	_ DropdownOption = SizeMedium
	_ DropdownOption = Width(0)
	_ DropdownOption = MinWidth(0)
	_ DropdownOption = MaxWidth(0)
	_ DropdownOption = Height(0)
	_ DropdownOption = Grow()
	_ DropdownOption = Disabled()
	_ DropdownOption = Invalid()
	_ DropdownOption = DropdownItems()
	_ DropdownOption = DropdownSelected(-1)
	_ DropdownOption = DropdownPlaceholder("")
	_ DropdownOption = DropdownLabel("")
	_ DropdownOption = DropdownControlled(false)
	_ DropdownOption = OnDropdownChange(nil)
	_ DropdownOption = DropdownControl(nil)
	_ DropdownOption = debugNameOption("")
)

const (
	dropdownPopupMargin float32 = 4
	dropdownPopupPad    float32 = 4
	dropdownPopupBorder float32 = 1
	dropdownPopupGap    float32 = 2
	dropdownZIndex      int32   = 1000
)

func (s Size) applyDropdown(p *DropdownProps)           { p.Size = s }
func (o widthOption) applyDropdown(p *DropdownProps)    { p.Width = float32(o) }
func (o minWidthOption) applyDropdown(p *DropdownProps) { p.MinWidth = float32(o) }
func (o maxWidthOption) applyDropdown(p *DropdownProps) { p.MaxWidth = float32(o) }
func (o heightOption) applyDropdown(p *DropdownProps)   { p.Height = float32(o) }
func (o growOption) applyDropdown(p *DropdownProps)     { p.Grow = bool(o) }
func (o disabledOption) applyDropdown(p *DropdownProps) { p.Disabled = true }
func (o invalidOption) applyDropdown(p *DropdownProps)  { p.Invalid = true }

// Dropdown builds a WinUI 3 / Fluent 2 dropdown/select control: a native
// Button trigger with placeholder or selected option content and a trailing
// chevron, opening a scene-root absolute listbox popup with clamped/flipped
// placement, disabled/icon/description option rows, pointer/keyboard selection,
// typeahead, Escape/outside-click dismissal, focus restoration and List/
// ListItem accessibility roles. wenyi has no generic overlay primitive yet, so
// the popup uses the documented public absolute-layout fallback.
func (k *Kit) Dropdown(parent *wenyi.Element, opts ...DropdownOption) *wenyi.Element {
	props := DropdownProps{Selected: -1, Placeholder: "Select an option", Label: "Dropdown", Size: SizeMedium}
	for _, opt := range opts {
		if opt != nil {
			opt.applyDropdown(&props)
		}
	}
	return k.buildDropdown(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildDropdown(parent *wenyi.Element, props DropdownProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "dropdown", props.DebugName)
	size := normalizeSize(props.Size)
	recipe := k.design.ButtonRecipe(ButtonSecondary, size)
	states := buttonStates(p, ButtonSecondary)
	if props.Invalid {
		states.Rest.Border = p.PaletteRedBorder2
		states.Hover.Border = p.PaletteRedBorder2
		states.Pressed.Border = p.PaletteRedBorder2
		states.Focus.Border = p.PaletteRedBorder2
	}
	items := append([]DropdownItem(nil), props.Items...)
	selected := props.Selected
	if len(items) == 0 {
		selected = -1
	} else if selected < 0 {
		selected = -1
	} else if selected >= len(items) {
		selected = len(items) - 1
	}
	placeholder := props.Placeholder
	if placeholder == "" {
		placeholder = "Select an option"
	}
	label := props.Label
	if label == "" {
		label = "Dropdown"
	}
	enabled := !props.Disabled
	hover, pressed := false, false
	open := false

	triggerBase := func() wenyi.Style {
		cursor := wenyi.CursorHand
		if !enabled {
			cursor = wenyi.CursorArrow
		}
		base := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Gap(0).
			Height(recipe.Height).
			PaddingTRBL(recipe.PaddingTop, recipe.PaddingRight, recipe.PaddingBottom, recipe.PaddingLeft).
			Background(states.Rest.Background).
			BorderWidth(recipe.BorderWidth).
			BorderColor(states.Rest.Border).
			Radius(recipe.Radius).
			FlexShrink(0).
			Cursor(cursor)
		if props.Width > 0 {
			base = base.Width(props.Width)
		}
		if props.MinWidth > 0 {
			base = base.MinWidth(props.MinWidth)
		} else {
			base = base.MinWidth(recipe.MinWidth)
		}
		if props.MaxWidth > 0 {
			base = base.MaxWidth(props.MaxWidth)
		}
		if props.Grow {
			base = base.FlexGrow(1)
		}
		return base
	}
	triggerTS := roleStyle(recipe.Role, states.Rest.Foreground, fonts)
	root := wenyi.NewButton(parent, "", triggerBase(), triggerTS)
	setElementDebugName(root, debugRoot)
	_ = root.SetTextStyle(triggerTS)
	applyTriggerStyles := func() {
		base := triggerBase()
		_ = root.SetStyle(base)
		_ = root.SetHoverStyle(base.Background(states.Hover.Background).BorderColor(states.Hover.Border))
		_ = root.SetPressedStyle(base.Background(states.Pressed.Background).BorderColor(states.Pressed.Border))
		_ = root.SetStateStyle(wenyi.StateFocus, base.BorderColor(states.Focus.Border))
		_ = root.SetDisabledStyle(base.Background(states.Disabled.Background).BorderColor(states.Disabled.Border))
	}
	attachWinUIFocusRing(root, states.Focus.Border, p.StrokeFocus1, recipe.Radius,
		-(recipe.PaddingLeft + recipe.BorderWidth), -(recipe.PaddingTop + recipe.BorderWidth), debugRoot)

	var (
		contentEl *wenyi.Element
		iconNode  *iconElement
		labelEl   *wenyi.Element
		chevron   *iconElement
	)
	chevronSize := variantChevronSize(recipe)
	lineHeight := Typography(recipe.Role).LineHeight
	refreshTriggerColors := func() {
		foreground := states.Rest.Foreground
		placeholderColor := p.Foreground3
		chevronColor := p.Foreground2
		switch {
		case !enabled:
			foreground = states.Disabled.Foreground
			placeholderColor = p.ForegroundDisabled
			chevronColor = p.ForegroundDisabled
		case pressed:
			foreground = states.Pressed.Foreground
			placeholderColor = p.Foreground3Pressed
			chevronColor = p.Foreground2Pressed
		case hover:
			foreground = states.Hover.Foreground
			placeholderColor = p.Foreground3Hover
			chevronColor = p.Foreground2Hover
		}
		labelColor := foreground
		if selected < 0 || selected >= len(items) {
			labelColor = placeholderColor
		}
		if labelEl != nil {
			_ = labelEl.SetTextStyle(roleStyle(recipe.Role, labelColor, fonts))
		}
		if iconNode != nil {
			iconNode.SetColor(foreground)
		}
		if chevron != nil {
			chevron.SetColor(chevronColor)
		}
	}
	updateTriggerA11y := func() {
		desc := placeholder
		value := 0.0
		if selected >= 0 && selected < len(items) {
			desc = items[selected].Label
			value = float64(selected + 1)
		}
		_ = root.SetA11y(wenyi.A11yRoleButton, label, desc)
		set := uint32(0)
		if open {
			set |= wenyi.A11yFlagExpanded
		}
		if props.Disabled {
			set |= wenyi.A11yFlagDisabled
		}
		setButtonA11yFlags(root, set, wenyi.A11yFlagExpanded|wenyi.A11yFlagDisabled)
		_ = root.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yValueNow: wenyi.FloatValue(value),
		})
	}
	buildTriggerContent := func() {
		if contentEl != nil && contentEl.Valid() {
			_ = contentEl.Destroy()
		}
		iconNode = nil
		labelEl = nil
		chevron = nil
		contentEl = wenyi.NewRow(root, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Gap(recipe.IconGap).
			FlexShrink(0))
		setElementDebugName(contentEl, debugChildName(debugRoot, "content"))
		text := placeholder
		iconName := ""
		if selected >= 0 && selected < len(items) {
			text = items[selected].Label
			iconName = items[selected].Icon
		}
		if iconName != "" {
			iconNode = k.newIconElement(contentEl, iconName, IconVariantRegular, recipe.IconSize, lineHeight,
				states.Rest.Foreground,
				wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
				fonts, debugChildName(debugRoot, "icon"))
		}
		labelEl = wenyi.NewText(contentEl, text,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
			roleStyle(recipe.Role, states.Rest.Foreground, fonts))
		setElementDebugName(labelEl, debugChildName(debugRoot, "label"))
		chevron = k.newIconElement(contentEl, IconChevronDown, IconVariantRegular, chevronSize, lineHeight,
			p.Foreground2,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
			fonts, debugChildName(debugRoot, "chevron"))
		refreshTriggerColors()
	}
	buildTriggerContent()
	applyTriggerStyles()
	if props.Disabled {
		_ = root.SetEnabled(false)
	}
	updateTriggerA11y()
	_, _ = root.OnHoverChange(func(v bool) {
		hover = v
		refreshTriggerColors()
	})
	_, _ = root.OnPressedChange(func(v bool) {
		pressed = v
		refreshTriggerColors()
	})
	_, _ = root.OnEnabledChange(func(v bool) {
		enabled = v && !props.Disabled
		refreshTriggerColors()
	})

	var (
		popup          *wenyi.Element
		popupList      *wenyi.Element
		popupScrollbar *wenyi.Element
		popupOptions   []*wenyi.Element
		rowHeights     []float32
		rowTops        []float32
		activeIndex    = -1
		listHeight     float32
		scrollOffset   float32
		typeBuffer     string
		typeAt         time.Time
		outsideSub     *wenyi.Subscription
		rootEl         *wenyi.Element
		stalePopups    []*wenyi.Element
	)

	applyPopupScroll := func(offset float32) {
		total := float32(0)
		if len(rowTops) > 0 && len(rowHeights) > 0 {
			total = rowTops[len(rowTops)-1] + rowHeights[len(rowHeights)-1]
		}
		maxOffset := total - listHeight
		if maxOffset < 0 {
			maxOffset = 0
		}
		if offset < 0 {
			offset = 0
		}
		if offset > maxOffset {
			offset = maxOffset
		}
		scrollOffset = offset
		if popupList != nil && popupList.Valid() {
			style := wenyi.NewStyle().
				Display(wenyi.DisplayColumn).
				AlignItems(wenyi.AlignStretch).
				WidthPercent(100).
				FlexShrink(0)
			if total > listHeight {
				style = style.Height(total)
			}
			_ = popupList.SetStyle(style.Transform(1, 0, 0, 1, 0, -scrollOffset))
		}
		syncPopupScrollbar(popupScrollbar, scrollOffset, maxOffset)
	}

	enabledOption := func(index int) bool {
		return index >= 0 && index < len(items) && !items[index].Disabled
	}
	firstEnabled := func() int {
		for i := range items {
			if !items[i].Disabled {
				return i
			}
		}
		return -1
	}
	lastEnabled := func() int {
		for i := len(items) - 1; i >= 0; i-- {
			if !items[i].Disabled {
				return i
			}
		}
		return -1
	}
	nextEnabled := func(from, direction int) int {
		for i := from + direction; i >= 0 && i < len(items); i += direction {
			if !items[i].Disabled {
				return i
			}
		}
		return -1
	}
	setActive := func(index int, focus bool) {
		if index < 0 || index >= len(popupOptions) {
			return
		}
		activeIndex = index
		option := popupOptions[index]
		if option == nil || !option.Valid() {
			return
		}
		if focus {
			_ = option.Focus()
		}
		if listHeight > 0 && len(rowTops) == len(items) {
			top := rowTops[index]
			bottom := top + rowHeights[index]
			if top < scrollOffset {
				scrollOffset = top
			}
			if bottom > scrollOffset+listHeight {
				scrollOffset = bottom - listHeight
			}
			maxOffset := rowTops[len(rowTops)-1] + rowHeights[len(rowHeights)-1] - listHeight
			if maxOffset < 0 {
				maxOffset = 0
			}
			if scrollOffset > maxOffset {
				scrollOffset = maxOffset
			}
			if scrollOffset < 0 {
				scrollOffset = 0
			}
			applyPopupScroll(scrollOffset)
		}
	}
	typeahead := func(r rune) {
		now := time.Now()
		if now.Sub(typeAt) > 700*time.Millisecond {
			typeBuffer = ""
		}
		typeAt = now
		typeBuffer += string(r)
		query := strings.ToLower(typeBuffer)
		search := func(q string) int {
			if q == "" || len(items) == 0 {
				return -1
			}
			start := activeIndex
			if start < 0 || start >= len(items) {
				start = -1
			}
			for step := 1; step <= len(items); step++ {
				idx := (start + step) % len(items)
				if items[idx].Disabled {
					continue
				}
				if strings.HasPrefix(strings.ToLower(items[idx].Label), q) {
					return idx
				}
			}
			return -1
		}
		match := search(query)
		if match < 0 && len(query) > 1 {
			typeBuffer = string(r)
			query = strings.ToLower(typeBuffer)
			match = search(query)
		}
		if match >= 0 {
			setActive(match, true)
		}
	}

	var (
		closePopup   func(restoreFocus, fromCallback bool)
		openPopup    func(preferLast bool)
		chooseOption func(index int)
	)

	buildPopup := func(triggerRect, viewport wenyi.Rect) {
		if rootEl == nil || !rootEl.Valid() {
			return
		}
		popupW := triggerRect.W
		if popupW < 120 {
			popupW = 120
		}
		maxW := viewport.W - 2*dropdownPopupMargin
		if maxW > 0 && popupW > maxW {
			popupW = maxW
		}
		x := triggerRect.X
		if x+popupW > viewport.X+viewport.W-dropdownPopupMargin {
			x = viewport.X + viewport.W - dropdownPopupMargin - popupW
		}
		if x < viewport.X+dropdownPopupMargin {
			x = viewport.X + dropdownPopupMargin
		}
		rowHeights = make([]float32, len(items))
		rowTops = make([]float32, len(items))
		totalRows := float32(0)
		for i, item := range items {
			h := recipe.Height
			if item.Description != "" {
				h += 24
			}
			rowHeights[i] = h
			rowTops[i] = totalRows
			totalRows += h
		}
		contentOuter := totalRows + 2*dropdownPopupPad + 2*dropdownPopupBorder
		spaceBelow := viewport.Y + viewport.H - (triggerRect.Y + triggerRect.H) - dropdownPopupGap - dropdownPopupMargin
		spaceAbove := triggerRect.Y - viewport.Y - dropdownPopupGap - dropdownPopupMargin
		placeBelow := contentOuter <= spaceBelow || spaceBelow >= spaceAbove
		available := spaceBelow
		if !placeBelow {
			available = spaceAbove
		}
		minPopupH := recipe.Height + 2*dropdownPopupPad + 2*dropdownPopupBorder
		if available < minPopupH {
			available = minPopupH
		}
		maxListH := available - 2*dropdownPopupPad - 2*dropdownPopupBorder
		if maxListH < recipe.Height {
			maxListH = recipe.Height
		}
		listHeight = totalRows
		if listHeight > maxListH {
			listHeight = maxListH
		}
		outerH := listHeight + 2*dropdownPopupPad + 2*dropdownPopupBorder
		y := triggerRect.Y + triggerRect.H + dropdownPopupGap
		if !placeBelow {
			y = triggerRect.Y - dropdownPopupGap - outerH
		}
		if y < viewport.Y+dropdownPopupMargin {
			y = viewport.Y + dropdownPopupMargin
		}
		if y+outerH > viewport.Y+viewport.H-dropdownPopupMargin {
			y = viewport.Y + viewport.H - dropdownPopupMargin - outerH
			if y < viewport.Y {
				y = viewport.Y
			}
		}
		popupStyle := wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			Absolute().
			Left(x - viewport.X).
			Top(y - viewport.Y).
			Width(popupW).
			Height(outerH).
			Padding(dropdownPopupPad).
			Background(p.Background1).
			BorderWidth(dropdownPopupBorder).
			BorderColor(p.Stroke2).
			Radius(4).
			Clip().
			ZIndex(dropdownZIndex)
		popupStyle = p.applyShadow(popupStyle, 4)
		popup = wenyi.NewColumn(rootEl, popupStyle)
		setElementDebugName(popup, debugChildName(debugRoot, "popup"))
		_ = popup.SetA11y(wenyi.A11yRoleList, label, "")
		popupList = wenyi.NewColumn(popup, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			WidthPercent(100).
			FlexShrink(0))
		setElementDebugName(popupList, debugChildName(debugRoot, "list"))
		popupOptions = make([]*wenyi.Element, len(items))
		for i, item := range items {
			idx := i
			isSelected := idx == selected
			optionEnabled := !item.Disabled
			restBackground := clearFill
			if isSelected {
				restBackground = p.SubtleBackgroundSelected
			}
			hoverBackground := p.SubtleBackgroundHover
			pressedBackground := p.SubtleBackgroundPressed
			disabledBackground := clearFill
			if isSelected {
				disabledBackground = p.SubtleBackgroundSelected
			}
			optionStyle := wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyStart).
				Gap(0).
				WidthPercent(100).
				Height(rowHeights[i]).
				PaddingTRBL(0, 10, 0, 10).
				Background(restBackground).
				BorderWidth(1).
				BorderColor(clearStroke).
				Radius(4).
				FlexShrink(0)
			if optionEnabled {
				optionStyle = optionStyle.Cursor(wenyi.CursorHand)
			}
			fg := p.Foreground1
			secondaryFg := p.Foreground2
			checkFg := p.CompoundBrandForeground1
			if !optionEnabled {
				fg = p.ForegroundDisabled
				secondaryFg = p.ForegroundDisabled
				checkFg = p.ForegroundDisabled
			}
			optionTS := roleStyle(recipe.Role, fg, fonts)
			option := wenyi.NewButton(popupList, "", optionStyle, optionTS)
			setElementDebugName(option, debugChildName(debugRoot, "option["+itoa(idx)+"]"))
			_ = option.SetTextStyle(optionTS)
			_ = option.SetHoverStyle(optionStyle.Background(hoverBackground))
			_ = option.SetPressedStyle(optionStyle.Background(pressedBackground))
			_ = option.SetStateStyle(wenyi.StateFocus, optionStyle.BorderColor(p.StrokeFocus2))
			_ = option.SetDisabledStyle(optionStyle.Background(disabledBackground))
			attachWinUIFocusRing(option, p.StrokeFocus2, p.StrokeFocus1, 4, -11, -1,
				debugChildName(debugRoot, "option["+itoa(idx)+"]"))
			if item.Disabled {
				_ = option.SetEnabled(false)
			}
			optionContent := wenyi.NewRow(option, wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyStart).
				Gap(8).
				FlexGrow(1).
				FlexShrink(1))
			setElementDebugName(optionContent, debugChildName(debugRoot, "option["+itoa(idx)+"].content"))
			optionIconSize := variantChevronSize(recipe)
			optionLineHeight := Typography(recipe.Role).LineHeight
			var optionIcon *iconElement
			if item.Icon != "" {
				optionIcon = k.newIconElement(optionContent, item.Icon, IconVariantRegular, optionIconSize, optionLineHeight,
					fg,
					wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
					fonts, debugChildName(debugRoot, "option["+itoa(idx)+"].icon"))
			}
			var optionLabel, optionSecondary *wenyi.Element
			if item.Description != "" {
				column := wenyi.NewColumn(optionContent, wenyi.NewStyle().
					Display(wenyi.DisplayColumn).
					AlignItems(wenyi.AlignStart).
					JustifyContent(wenyi.JustifyCenter).
					FlexGrow(1).
					FlexShrink(1))
				setElementDebugName(column, debugChildName(debugRoot, "option["+itoa(idx)+"].text"))
				optionLabel = wenyi.NewText(column, item.Label,
					wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
					roleStyle(recipe.Role, fg, fonts))
				setElementDebugName(optionLabel, debugChildName(debugRoot, "option["+itoa(idx)+"].label"))
				optionSecondary = wenyi.NewText(column, item.Description,
					wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
					roleStyle(Caption1, secondaryFg, fonts))
				setElementDebugName(optionSecondary, debugChildName(debugRoot, "option["+itoa(idx)+"].secondary"))
			} else {
				optionLabel = wenyi.NewText(optionContent, item.Label,
					wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexGrow(1).FlexShrink(1),
					roleStyle(recipe.Role, fg, fonts))
				setElementDebugName(optionLabel, debugChildName(debugRoot, "option["+itoa(idx)+"].label"))
			}
			var optionCheck *iconElement
			if isSelected {
				optionCheck = k.newIconElement(optionContent, IconCheckmark, IconVariantRegular, optionIconSize, optionLineHeight,
					checkFg,
					wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
					fonts, debugChildName(debugRoot, "option["+itoa(idx)+"].check"))
			}
			updateOptionColors := func(hovered, isPressed bool) {
				textColor := fg
				descColor := secondaryFg
				iconColor := fg
				checkColor := checkFg
				if optionEnabled {
					switch {
					case isPressed:
						textColor = p.Foreground1Pressed
						descColor = p.Foreground2Pressed
						iconColor = p.Foreground1Pressed
						checkColor = p.CompoundBrandForeground1Pressed
					case hovered:
						textColor = p.Foreground1Hover
						descColor = p.Foreground2Hover
						iconColor = p.Foreground1Hover
						checkColor = p.CompoundBrandForeground1Hover
					}
				}
				if optionLabel != nil {
					_ = optionLabel.SetTextStyle(roleStyle(recipe.Role, textColor, fonts))
				}
				if optionSecondary != nil {
					_ = optionSecondary.SetTextStyle(roleStyle(Caption1, descColor, fonts))
				}
				if optionIcon != nil {
					optionIcon.SetColor(iconColor)
				}
				if optionCheck != nil {
					optionCheck.SetColor(checkColor)
				}
			}
			_, _ = option.OnHoverChange(func(v bool) {
				updateOptionColors(v, false)
			})
			_, _ = option.OnPressedChange(func(v bool) {
				updateOptionColors(false, v)
			})
			_ = option.SetA11y(wenyi.A11yRoleListItem, item.Label, item.Description)
			flags := uint32(0)
			if isSelected {
				flags |= wenyi.A11yFlagSelected
			}
			if item.Disabled {
				flags |= wenyi.A11yFlagDisabled
			}
			setButtonA11yFlags(option, flags, wenyi.A11yFlagSelected|wenyi.A11yFlagDisabled)
			_, _ = option.OnActivate(func(wenyi.Event) {
				if item.Disabled {
					return
				}
				chooseOption(idx)
			})
			popupOptions[i] = option
		}
		// Keep the list clipped to the computed viewport height.
		_ = popupList.SetStyle(wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			WidthPercent(100).
			FlexShrink(0))
		if len(items) > 0 && listHeight < totalRows {
			// The popup Clip plus the bounded Height keeps overflowing rows
			// inside the work area; the list transform scrolls on navigation.
			_ = popupList.SetStyle(wenyi.NewStyle().
				Display(wenyi.DisplayColumn).
				AlignItems(wenyi.AlignStretch).
				WidthPercent(100).
				FlexShrink(0).
				Height(totalRows))
			maxOffset := totalRows - listHeight
			if maxOffset < 0 {
				maxOffset = 0
			}
			popupScrollbar = k.popupScrollbar(popup, debugChildName(debugRoot, "scrollbar"),
				listHeight, dropdownPopupPad, 2, maxOffset, scrollOffset, func(v float32) {
					applyPopupScroll(v)
				})
		} else {
			popupScrollbar = nil
		}
		_ = popup
	}

	handlePopupKey := func(ev wenyi.Event) {
		if isCapturePhase(ev) || !open {
			return
		}
		switch ev.Key {
		case 40: // Down
			if activeIndex < 0 {
				setActive(firstEnabled(), true)
			} else if next := nextEnabled(activeIndex, 1); next >= 0 {
				setActive(next, true)
			}
		case 38: // Up
			if activeIndex < 0 {
				setActive(lastEnabled(), true)
			} else if prev := nextEnabled(activeIndex, -1); prev >= 0 {
				setActive(prev, true)
			}
		case 36: // Home
			setActive(firstEnabled(), true)
		case 35: // End
			setActive(lastEnabled(), true)
		case 27: // Escape
			closePopup(true, true)
		case wenyi.KeyTab:
			closePopup(true, true)
		default:
			if r := typeaheadRune(ev.Key); r != 0 {
				typeahead(r)
			}
		}
	}

	openPopup = func(preferLast bool) {
		if open || props.Disabled || len(items) == 0 {
			return
		}
		for _, stale := range stalePopups {
			if stale != nil && stale.Valid() {
				_ = stale.Destroy()
			}
		}
		stalePopups = stalePopups[:0]
		rootEl = findSceneRoot(root)
		if rootEl == nil {
			return
		}
		triggerRect, err := root.Layout()
		if err != nil {
			return
		}
		viewport, err := rootEl.Layout()
		if err != nil {
			return
		}
		buildPopup(triggerRect, viewport)
		if popup == nil || !popup.Valid() {
			return
		}
		open = true
		activeIndex = -1
		scrollOffset = 0
		typeBuffer = ""
		updateTriggerA11y()
		_, _ = popup.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, handlePopupKey)
		_, _ = popup.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventWheel, func(ev wenyi.Event) {
			if isCapturePhase(ev) || listHeight <= 0 || len(rowHeights) == 0 {
				return
			}
			total := rowTops[len(rowTops)-1] + rowHeights[len(rowHeights)-1]
			maxOffset := total - listHeight
			if maxOffset <= 0 {
				return
			}
			scrollOffset += ev.DeltaY * 24
			if scrollOffset < 0 {
				scrollOffset = 0
			}
			if scrollOffset > maxOffset {
				scrollOffset = maxOffset
			}
			if popupList != nil && popupList.Valid() {
				_ = popupList.SetStyle(wenyi.NewStyle().
					Display(wenyi.DisplayColumn).
					AlignItems(wenyi.AlignStretch).
					WidthPercent(100).
					FlexShrink(0).
					Height(total).
					Transform(1, 0, 0, 1, 0, -scrollOffset))
			}
		})
		// Outside clicks close the popup without stealing focus from the
		// clicked control.
		outsideSub, _ = rootEl.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
			if ev.Phase == wenyi.EventPhaseBubble || !open {
				return
			}
			if pointInRect(ev.PointerX, ev.PointerY, triggerRect) {
				return
			}
			if popup != nil && popup.Valid() {
				if pr, err := popup.Layout(); err == nil && pointInRect(ev.PointerX, ev.PointerY, pr) {
					return
				}
			}
			closePopup(false, true)
		})
		active := selected
		if !enabledOption(active) {
			if preferLast {
				active = lastEnabled()
			} else {
				active = firstEnabled()
			}
		}
		if active >= 0 {
			setActive(active, true)
		}
	}

	closePopup = func(restoreFocus, fromCallback bool) {
		if !open && popup == nil {
			return
		}
		open = false
		if outsideSub != nil {
			_ = outsideSub.Close()
			outsideSub = nil
		}
		if popup != nil && popup.Valid() {
			if fromCallback {
				// Destroying an ancestor of the dispatching popup option from
				// its own callback is rejected as reentrant; hide the popup
				// and its focusable rows now and destroy it safely before the
				// next open.
				_ = popup.SetVisible(false)
				if popupList != nil && popupList.Valid() {
					_ = popupList.SetVisible(false)
				}
				if popupScrollbar != nil && popupScrollbar.Valid() {
					_ = popupScrollbar.SetVisible(false)
				}
				for _, opt := range popupOptions {
					if opt != nil && opt.Valid() {
						_ = opt.SetVisible(false)
					}
				}
				stalePopups = append(stalePopups, popup)
			} else if err := popup.Destroy(); err != nil {
				_ = popup.SetVisible(false)
				if popupList != nil && popupList.Valid() {
					_ = popupList.SetVisible(false)
				}
				if popupScrollbar != nil && popupScrollbar.Valid() {
					_ = popupScrollbar.SetVisible(false)
				}
				for _, opt := range popupOptions {
					if opt != nil && opt.Valid() {
						_ = opt.SetVisible(false)
					}
				}
				stalePopups = append(stalePopups, popup)
			}
		}
		popup = nil
		popupList = nil
		popupScrollbar = nil
		popupOptions = nil
		rowHeights = nil
		rowTops = nil
		activeIndex = -1
		listHeight = 0
		scrollOffset = 0
		typeBuffer = ""
		updateTriggerA11y()
		if restoreFocus && root.Valid() {
			_ = root.Focus()
		}
	}

	chooseOption = func(index int) {
		if index < 0 || index >= len(items) || items[index].Disabled {
			return
		}
		changed := index != selected
		if props.Controlled {
			if changed && props.OnChange != nil {
				props.OnChange(index)
			}
			closePopup(true, true)
			return
		}
		if changed {
			selected = index
			buildTriggerContent()
			updateTriggerA11y()
			if props.OnChange != nil {
				props.OnChange(index)
			}
		}
		closePopup(true, true)
	}
	_ = chooseOption

	_, _ = root.OnActivate(func(wenyi.Event) {
		if props.Disabled {
			return
		}
		if open {
			closePopup(true, false)
		} else {
			openPopup(false)
		}
	})
	_, _ = root.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
		if isCapturePhase(ev) || props.Disabled {
			return
		}
		if open {
			if ev.Key == 27 {
				closePopup(true, false)
			}
			return
		}
		switch ev.Key {
		case 40: // Down opens at the selected/first option
			openPopup(false)
		case 38: // Up opens at the selected/last option
			openPopup(true)
		default:
			if r := typeaheadRune(ev.Key); r != 0 {
				openPopup(false)
				typeahead(r)
			}
		}
	})

	if props.OnReady != nil {
		props.OnReady(&DropdownController{
			selectedFn: func() int { return selected },
			setFn: func(index int) {
				if index < 0 {
					index = -1
				} else if index >= len(items) {
					if len(items) == 0 {
						index = -1
					} else {
						index = len(items) - 1
					}
				}
				if index == selected {
					return
				}
				selected = index
				buildTriggerContent()
				updateTriggerA11y()
			},
			openFn: func() bool { return open },
			setOpenFn: func(v bool) {
				if v {
					openPopup(false)
				} else {
					closePopup(true, false)
				}
			},
			count: len(items),
		})
	}
	return root
}

// findSceneRoot climbs the public parent chain to the scene root element.
func findSceneRoot(el *wenyi.Element) *wenyi.Element {
	if el == nil || !el.Valid() {
		return nil
	}
	current := el
	for i := 0; i < 256; i++ {
		parent, ok, err := current.Parent()
		if err != nil || !ok || parent == nil || !parent.Valid() {
			break
		}
		current = parent
	}
	return current
}

func pointInRect(x, y float32, r wenyi.Rect) bool {
	return x >= r.X && y >= r.Y && x <= r.X+r.W && y <= r.Y+r.H
}

func typeaheadRune(key int32) rune {
	switch {
	case key >= 'a' && key <= 'z':
		return rune(key)
	case key >= 'A' && key <= 'Z':
		return rune(key - 'A' + 'a')
	case key >= '0' && key <= '9':
		return rune(key)
	default:
		return 0
	}
}
