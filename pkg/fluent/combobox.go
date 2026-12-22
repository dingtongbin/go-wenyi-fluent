// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"math"
	"strings"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// ComboboxItem describes one option in a Combobox. It is an alias of
// DropdownItem so option data is shared between the two select controls.
type ComboboxItem = DropdownItem

// ComboboxProps configures k.Combobox and the registered
// "<namespace>.combobox" factory. Value seeds the editable text; Selected is a
// zero-based initial selected option index (-1 for none). A non-empty Value
// that matches an enabled item selects it; otherwise Selected is used. The
// Kit.Combobox constructor defaults Selected to -1, while a zero-valued
// registry props value selects the first option when Items is non-empty.
type ComboboxProps struct {
	Items        []ComboboxItem
	Value        string
	Selected     int
	Placeholder  string
	Label        string
	Size         Size
	Invalid      bool
	Disabled     bool
	Loading      bool
	FreeText     bool
	EmptyText    string
	Filter       func(item ComboboxItem, query string) bool
	Width        float32
	MinWidth     float32
	MaxWidth     float32
	Height       float32
	Grow         bool
	OnTextChange func(text string)
	OnSelect     func(index int)
	OnCommit     func(value string, index int)
	OnReady      func(*ComboboxController)
	DebugName    string
}

// ComboboxOption configures k.Combobox.
type ComboboxOption interface{ applyCombobox(*ComboboxProps) }

type comboboxPopupRow struct {
	itemIndex int
	el        *wenyi.Element
	baseStyle wenyi.Style
	selected  bool
	active    bool
}

// ComboboxController exposes programmatic control over a Combobox.
type ComboboxController struct {
	textFn        func() string
	setTextFn     func(string)
	valueFn       func() string
	setValueFn    func(string)
	selectedFn    func() int
	setSelectedFn func(int)
	openFn        func() bool
	setOpenFn     func(bool)
	count         int
}

// Text returns the current editable input text.
func (c *ComboboxController) Text() string {
	if c == nil || c.textFn == nil {
		return ""
	}
	return c.textFn()
}

// SetText updates the editable input text, refreshes filtering and emits
// OnTextChange when the text changes.
func (c *ComboboxController) SetText(text string) {
	if c != nil && c.setTextFn != nil {
		c.setTextFn(text)
	}
}

// Value returns the last committed value.
func (c *ComboboxController) Value() string {
	if c == nil || c.valueFn == nil {
		return ""
	}
	return c.valueFn()
}

// SetValue commits a value: a matching enabled option is selected, or in
// free-text mode arbitrary text is committed; selection-only mode ignores a
// non-matching value.
func (c *ComboboxController) SetValue(value string) {
	if c != nil && c.setValueFn != nil {
		c.setValueFn(value)
	}
}

// Selected returns the committed zero-based option index, or -1 for none.
func (c *ComboboxController) Selected() int {
	if c == nil || c.selectedFn == nil {
		return -1
	}
	return c.selectedFn()
}

// SetSelected selects an option (or -1 clears selection) and fills the input.
func (c *ComboboxController) SetSelected(index int) {
	if c != nil && c.setSelectedFn != nil {
		c.setSelectedFn(index)
	}
}

// Count returns the number of configured options.
func (c *ComboboxController) Count() int {
	if c == nil {
		return 0
	}
	return c.count
}

// Open reports whether the filtered option popup is open.
func (c *ComboboxController) Open() bool {
	if c == nil || c.openFn == nil {
		return false
	}
	return c.openFn()
}

// SetOpen opens or closes the filtered option popup.
func (c *ComboboxController) SetOpen(open bool) {
	if c != nil && c.setOpenFn != nil {
		c.setOpenFn(open)
	}
}

// Close closes the popup and returns focus to the input.
func (c *ComboboxController) Close() {
	if c != nil && c.setOpenFn != nil {
		c.setOpenFn(false)
	}
}

type comboboxItemsOption []ComboboxItem

func (o comboboxItemsOption) applyCombobox(p *ComboboxProps) {
	p.Items = append([]ComboboxItem(nil), []ComboboxItem(o)...)
}

// ComboboxItems seeds the selectable options. The slice is copied.
func ComboboxItems(items ...ComboboxItem) comboboxItemsOption {
	return comboboxItemsOption(append([]ComboboxItem(nil), items...))
}

type comboboxSelectedOption int

func (o comboboxSelectedOption) applyCombobox(p *ComboboxProps) { p.Selected = int(o) }

// ComboboxSelected sets the initial zero-based selected option index; -1
// selects none.
func ComboboxSelected(index int) comboboxSelectedOption { return comboboxSelectedOption(index) }

type comboboxPlaceholderOption string

func (o comboboxPlaceholderOption) applyCombobox(p *ComboboxProps) { p.Placeholder = string(o) }

// ComboboxPlaceholder overrides the input placeholder text ("Type or select").
func ComboboxPlaceholder(text string) comboboxPlaceholderOption {
	return comboboxPlaceholderOption(text)
}

type comboboxLabelOption string

func (o comboboxLabelOption) applyCombobox(p *ComboboxProps) { p.Label = string(o) }

// ComboboxLabel sets the accessible name of the input and option list
// ("Combobox").
func ComboboxLabel(label string) comboboxLabelOption { return comboboxLabelOption(label) }

type comboboxFreeTextOption bool

func (o comboboxFreeTextOption) applyCombobox(p *ComboboxProps) { p.FreeText = bool(o) }

// ComboboxFreeText allows arbitrary committed text; selection-only mode
// (default false) reverts non-matching text to the committed value.
func ComboboxFreeText(v bool) comboboxFreeTextOption { return comboboxFreeTextOption(v) }

type comboboxFilterOption struct {
	fn func(ComboboxItem, string) bool
}

func (o comboboxFilterOption) applyCombobox(p *ComboboxProps) { p.Filter = o.fn }

// ComboboxFilter overrides the default case-insensitive label-contains filter.
func ComboboxFilter(fn func(item ComboboxItem, query string) bool) comboboxFilterOption {
	return comboboxFilterOption{fn: fn}
}

type comboboxEmptyTextOption string

func (o comboboxEmptyTextOption) applyCombobox(p *ComboboxProps) { p.EmptyText = string(o) }

// ComboboxEmptyText overrides the empty-results message ("No results").
func ComboboxEmptyText(text string) comboboxEmptyTextOption {
	return comboboxEmptyTextOption(text)
}

type comboboxSelectOption struct{ fn func(int) }

func (o comboboxSelectOption) applyCombobox(p *ComboboxProps) { p.OnSelect = o.fn }

// OnComboboxSelect registers a callback invoked with the selected option index
// when an option is chosen by pointer or Enter.
func OnComboboxSelect(fn func(index int)) comboboxSelectOption {
	return comboboxSelectOption{fn: fn}
}

type comboboxCommitOption struct{ fn func(string, int) }

func (o comboboxCommitOption) applyCombobox(p *ComboboxProps) { p.OnCommit = o.fn }

// OnComboboxCommit registers a callback invoked when the committed value
// changes (selection or committed free text).
func OnComboboxCommit(fn func(value string, index int)) comboboxCommitOption {
	return comboboxCommitOption{fn: fn}
}

type comboboxControlOption struct{ fn func(*ComboboxController) }

func (o comboboxControlOption) applyCombobox(p *ComboboxProps) { p.OnReady = o.fn }

// ComboboxControl receives a controller for programmatic text, value,
// selection and popup control.
func ComboboxControl(fn func(*ComboboxController)) comboboxControlOption {
	return comboboxControlOption{fn: fn}
}

func (s Size) applyCombobox(p *ComboboxProps)             { p.Size = s }
func (o widthOption) applyCombobox(p *ComboboxProps)      { p.Width = float32(o) }
func (o minWidthOption) applyCombobox(p *ComboboxProps)   { p.MinWidth = float32(o) }
func (o maxWidthOption) applyCombobox(p *ComboboxProps)   { p.MaxWidth = float32(o) }
func (o heightOption) applyCombobox(p *ComboboxProps)     { p.Height = float32(o) }
func (o growOption) applyCombobox(p *ComboboxProps)       { p.Grow = bool(o) }
func (o disabledOption) applyCombobox(p *ComboboxProps)   { p.Disabled = true }
func (o invalidOption) applyCombobox(p *ComboboxProps)    { p.Invalid = true }
func (o textChangeOption) applyCombobox(p *ComboboxProps) { p.OnTextChange = o.fn }
func (o loadingOption) applyCombobox(p *ComboboxProps)    { p.Loading = bool(o) }

var (
	_ ComboboxOption = SizeMedium
	_ ComboboxOption = Width(0)
	_ ComboboxOption = MinWidth(0)
	_ ComboboxOption = MaxWidth(0)
	_ ComboboxOption = Height(0)
	_ ComboboxOption = Grow()
	_ ComboboxOption = Disabled()
	_ ComboboxOption = Invalid()
	_ ComboboxOption = OnTextChange(nil)
	_ ComboboxOption = Loading(false)
	_ ComboboxOption = ComboboxItems()
	_ ComboboxOption = ComboboxSelected(-1)
	_ ComboboxOption = ComboboxPlaceholder("")
	_ ComboboxOption = ComboboxLabel("")
	_ ComboboxOption = ComboboxFreeText(false)
	_ ComboboxOption = ComboboxFilter(nil)
	_ ComboboxOption = ComboboxEmptyText("")
	_ ComboboxOption = OnComboboxSelect(nil)
	_ ComboboxOption = OnComboboxCommit(nil)
	_ ComboboxOption = ComboboxControl(nil)
	_ ComboboxOption = debugNameOption("")
)

// Combobox builds a WinUI 3 / Fluent 2 editable combobox: a native Input with
// Fluent input chrome, trailing chevron/loading indicator and a filtered
// scene-root absolute List/ListItem popup (the documented public
// absolute-layout fallback until wenyi exposes a generic overlay primitive).
// Typing filters options case-insensitively (or through ComboboxFilter);
// selection fills the input, Enter/Tab/Escape/outside click follow explicit
// selection vs free-text policies, and empty/loading/disabled/invalid/compact
// states are supported.
func (k *Kit) Combobox(parent *wenyi.Element, opts ...ComboboxOption) *wenyi.Element {
	props := ComboboxProps{
		Selected:    -1,
		Placeholder: "Type or select",
		Label:       "Combobox",
		Size:        SizeMedium,
		EmptyText:   "No results",
	}
	for _, opt := range opts {
		if opt != nil {
			opt.applyCombobox(&props)
		}
	}
	return k.buildCombobox(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildCombobox(parent *wenyi.Element, props ComboboxProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "combobox", props.DebugName)
	size := normalizeSize(props.Size)
	recipe := k.design.InputRecipe(size)
	spec := k.design.Metrics.Input.Sizes.For(size)
	iconSize := spec.IconSize
	if iconSize <= 0 {
		iconSize = k.design.Metrics.Icon.For(size)
	}
	items := append([]ComboboxItem(nil), props.Items...)
	placeholder := props.Placeholder
	if placeholder == "" {
		placeholder = "Type or select"
	}
	label := props.Label
	if label == "" {
		label = "Combobox"
	}
	emptyText := props.EmptyText
	if emptyText == "" {
		emptyText = "No results"
	}
	filterFn := props.Filter
	if filterFn == nil {
		filterFn = func(item ComboboxItem, query string) bool {
			return strings.Contains(strings.ToLower(item.Label), strings.ToLower(query))
		}
	}
	invalid := props.Invalid
	states := recipe.States
	borderColor := states.Rest.Border
	hoverColor := states.Hover.Border
	focusColor := states.Focus.Border
	if invalid {
		borderColor = states.Invalid.Border
		hoverColor = states.Invalid.Border
		focusColor = states.Invalid.Border
	}

	// Input geometry with a trailing chevron/loading reserve and optional
	// invalid indicator clearance.
	baseRight := recipe.PaddingRight
	trailingReserve := iconSize + 6
	padLeft := recipe.PaddingLeft
	padRight := baseRight + trailingReserve
	if invalid {
		padRight += 20
	}
	base := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Height(recipe.Height).
		PaddingTRBL(recipe.PaddingTop, padRight, recipe.PaddingBottom+recipe.BorderWidth, padLeft).
		MinWidth(recipe.MinWidth).
		Background(states.Rest.Background).
		BorderWidthTRBL(recipe.BorderWidth, recipe.BorderWidth, 0, recipe.BorderWidth).
		BorderColor(borderColor).
		Radius(recipe.Radius).
		FlexShrink(0)
	if props.Width > 0 {
		base = base.Width(props.Width)
	}
	if props.MinWidth > 0 {
		base = base.MinWidth(props.MinWidth)
	}
	if props.MaxWidth > 0 {
		base = base.MaxWidth(props.MaxWidth)
	}
	if props.Grow {
		base = base.FlexGrow(1).FlexShrink(1)
	}
	initialColor := states.Rest.Foreground
	if props.Disabled {
		initialColor = states.Disabled.Foreground
	}
	ts := roleStyle(recipe.Role, initialColor, fonts)
	input := wenyi.NewInput(parent, placeholder, props.Value, base, ts)
	setElementDebugName(input, debugRoot)
	_ = input.SetTextStyle(ts)
	_ = input.SetHoverStyle(base.BorderColor(hoverColor))
	_ = input.SetPressedStyle(base.BorderColor(states.Pressed.Border))
	_ = input.SetFocusStyle(base.BorderColor(focusColor))
	_ = input.SetDisabledStyle(base.Background(states.Disabled.Background).BorderColor(states.Disabled.Border))
	if props.Disabled {
		_ = input.SetEnabled(false)
	}
	_, _ = input.OnEnabledChange(func(v bool) {
		if v {
			_ = input.SetTextStyle(roleStyle(recipe.Role, states.Rest.Foreground, fonts))
		} else {
			_ = input.SetTextStyle(roleStyle(recipe.Role, states.Disabled.Foreground, fonts))
		}
	})
	attachInputFocusUnderline(input, borderColor, hoverColor, states.Pressed.Border, focusColor, states.Disabled.Border,
		recipe.BorderWidth, k.design.Metrics.Input.FocusUnderline, recipe.Radius, recipe.BorderWidth,
		padLeft, padRight, recipe.PaddingBottom, debugChildName(debugRoot, "underline"))
	slotTop := (recipe.Height-iconSize)/2 - recipe.BorderWidth - recipe.PaddingTop
	if slotTop < 0 {
		slotTop = 0
	}
	trailingColor := p.Foreground3
	if props.Disabled {
		trailingColor = p.ForegroundDisabled
	}
	var chevron *iconElement
	var loadingArc *wenyi.Canvas
	if props.Loading {
		hostStyle := wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Absolute().Top(slotTop).
			Right(8 - padRight).
			Width(iconSize).Height(iconSize).
			ZIndex(1)
		loadingArc = newNamedCanvas(input, hostStyle, debugChildName(debugRoot, "loading"))
		if loadingArc != nil {
			center := iconSize * 0.5
			stroke := float32(2)
			if iconSize <= 16 {
				stroke = 1.5
			}
			radius := center - stroke*0.75
			arcColor := p.BrandForeground1
			if props.Disabled {
				arcColor = p.ForegroundDisabled
			}
			_ = loadingArc.Update(func(d *wenyi.CanvasDraw) {
				overlayArc(d, center, center, radius, float32(-math.Pi/2), float32(math.Pi*1.5), stroke, arcColor)
			})
		}
	} else {
		style := wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Absolute().Top(slotTop).
			Right(8 - padRight).
			Width(iconSize).Height(iconSize).
			ZIndex(1)
		chevron = k.newIconElement(input, IconChevronDown, IconVariantRegular, iconSize, iconSize, trailingColor,
			style, fonts, debugChildName(debugRoot, "chevron"))
	}
	if invalid {
		outerDist := 8 + iconSize
		invalidRight := (outerDist + 4) - padRight
		top := (recipe.Height - 16) / 2
		if top < 0 {
			top = 0
		}
		addValidationIcon(input, p, top, 0, invalidRight, false, debugChildName(debugRoot, "invalid-icon"))
	}

	// Initial selection/value normalization.
	selected := props.Selected
	text := props.Value
	committed := props.Value
	if text != "" {
		match := -1
		for i, item := range items {
			if !item.Disabled && strings.EqualFold(item.Label, text) {
				match = i
				break
			}
		}
		if match >= 0 {
			selected = match
			text = items[match].Label
			committed = text
			if input.Text() != text {
				_ = input.SetText(text)
			}
		} else {
			selected = -1
			committed = text
		}
	} else if selected >= 0 && selected < len(items) {
		text = items[selected].Label
		committed = text
		if input.Text() != text {
			_ = input.SetText(text)
		}
	} else {
		selected = -1
		text = ""
		committed = ""
	}

	var (
		open           bool
		popup          *wenyi.Element
		popupList      *wenyi.Element
		popupScrollbar *wenyi.Element
		popupRows      []comboboxPopupRow
		rowItemIndex   []int
		rowHeights     []float32
		rowTops        []float32
		activeIndex    = -1
		listHeight     float32
		scrollOffset   float32
		outsideSub     *wenyi.Subscription
		rootEl         *wenyi.Element
		stalePopups    []*wenyi.Element
		suppressText   bool
	)

	filteredIndices := func() []int {
		query := ""
		if text != committed {
			query = strings.TrimSpace(text)
		}
		out := make([]int, 0, len(items))
		for i, item := range items {
			if query == "" || filterFn(item, query) {
				out = append(out, i)
			}
		}
		return out
	}
	enabledOption := func(index int) bool {
		return index >= 0 && index < len(items) && !items[index].Disabled
	}
	setInputA11y := func() {
		_ = input.SetA11y(wenyi.A11yRoleTextInput, label, placeholder)
		set := uint32(0)
		if open {
			set |= wenyi.A11yFlagExpanded
		}
		if props.Disabled {
			set |= wenyi.A11yFlagDisabled
		}
		setButtonA11yFlags(input, set, wenyi.A11yFlagExpanded|wenyi.A11yFlagDisabled)
	}
	setInputA11y()

	updateRowHighlight := func() {
		for i := range popupRows {
			row := &popupRows[i]
			if row.el == nil || !row.el.Valid() {
				continue
			}
			active := row.itemIndex == activeIndex
			if row.active == active {
				continue
			}
			row.active = active
			background := clearFill
			if row.selected {
				background = p.SubtleBackgroundSelected
			} else if active {
				background = p.SubtleBackgroundHover
			}
			_ = row.el.SetStyle(row.baseStyle.Background(background))
		}
	}
	applyListScroll := func() {
		total := float32(0)
		if len(rowTops) > 0 && len(rowHeights) > 0 {
			total = rowTops[len(rowTops)-1] + rowHeights[len(rowHeights)-1]
		}
		maxOffset := total - listHeight
		if maxOffset < 0 {
			maxOffset = 0
		}
		if scrollOffset < 0 {
			scrollOffset = 0
		}
		if scrollOffset > maxOffset {
			scrollOffset = maxOffset
		}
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
	setActive := func(index int) {
		if index != -1 && !enabledOption(index) {
			return
		}
		activeIndex = index
		updateRowHighlight()
		if index < 0 {
			return
		}
		pos := -1
		for i, itemIndex := range rowItemIndex {
			if itemIndex == index {
				pos = i
				break
			}
		}
		if pos < 0 || len(rowTops) != len(rowItemIndex) {
			return
		}
		top := rowTops[pos]
		bottom := top + rowHeights[pos]
		if top < scrollOffset {
			scrollOffset = top
		}
		if bottom > scrollOffset+listHeight {
			scrollOffset = bottom - listHeight
		}
		total := rowTops[len(rowTops)-1] + rowHeights[len(rowHeights)-1]
		maxOffset := total - listHeight
		if maxOffset < 0 {
			maxOffset = 0
		}
		if scrollOffset > maxOffset {
			scrollOffset = maxOffset
		}
		if scrollOffset < 0 {
			scrollOffset = 0
		}
		applyListScroll()
	}
	moveActive := func(direction int) {
		if len(rowItemIndex) == 0 {
			return
		}
		pos := -1
		for i, itemIndex := range rowItemIndex {
			if itemIndex == activeIndex {
				pos = i
				break
			}
		}
		if pos < 0 {
			start := 0
			if direction < 0 {
				start = len(rowItemIndex) - 1
			}
			for i := start; i >= 0 && i < len(rowItemIndex); i += direction {
				if enabledOption(rowItemIndex[i]) {
					setActive(rowItemIndex[i])
					return
				}
			}
			return
		}
		for i := pos + direction; i >= 0 && i < len(rowItemIndex); i += direction {
			if enabledOption(rowItemIndex[i]) {
				setActive(rowItemIndex[i])
				return
			}
		}
	}

	var (
		closePopup   func(fromCallback bool)
		openPopup    func(preferLast bool)
		chooseItem   func(index int, fromOption bool)
		commitValue  func(fromCallback bool)
		revertText   func(fromCallback bool)
		setInputText func(value string)
	)

	setInputText = func(value string) {
		suppressText = true
		_ = input.SetText(value)
		suppressText = false
		text = value
	}

	buildPopup := func(inputRect, viewport wenyi.Rect) {
		if rootEl == nil || !rootEl.Valid() {
			return
		}
		popupW := inputRect.W
		if popupW < 160 {
			popupW = 160
		}
		maxW := viewport.W - 2*dropdownPopupMargin
		if maxW > 0 && popupW > maxW {
			popupW = maxW
		}
		x := inputRect.X
		if x+popupW > viewport.X+viewport.W-dropdownPopupMargin {
			x = viewport.X + viewport.W - dropdownPopupMargin - popupW
		}
		if x < viewport.X+dropdownPopupMargin {
			x = viewport.X + dropdownPopupMargin
		}
		var filtered []int
		if !props.Loading {
			filtered = filteredIndices()
		}
		rowCount := len(filtered)
		showEmpty := !props.Loading && rowCount == 0
		showLoading := props.Loading
		if showEmpty || showLoading {
			rowCount = 1
		}
		rowHeights = make([]float32, rowCount)
		rowTops = make([]float32, rowCount)
		totalRows := float32(0)
		for i := 0; i < rowCount; i++ {
			h := recipe.Height
			if !showEmpty && !showLoading {
				if items[filtered[i]].Description != "" {
					h += 24
				}
			}
			rowHeights[i] = h
			rowTops[i] = totalRows
			totalRows += h
		}
		contentOuter := totalRows + 2*dropdownPopupPad + 2*dropdownPopupBorder
		spaceBelow := viewport.Y + viewport.H - (inputRect.Y + inputRect.H) - dropdownPopupGap - dropdownPopupMargin
		spaceAbove := inputRect.Y - viewport.Y - dropdownPopupGap - dropdownPopupMargin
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
		y := inputRect.Y + inputRect.H + dropdownPopupGap
		if !placeBelow {
			y = inputRect.Y - dropdownPopupGap - outerH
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
		if showLoading || showEmpty {
			rowStyle := wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyStart).
				WidthPercent(100).
				Height(recipe.Height).
				PaddingTRBL(0, 10, 0, 10).
				Gap(8).
				FlexShrink(0)
			row := wenyi.NewRow(popupList, rowStyle)
			if showLoading {
				setElementDebugName(row, debugChildName(debugRoot, "popup-loading"))
				arc := newNamedCanvas(row, wenyi.NewStyle().
					Display(wenyi.DisplayBlock).Width(iconSize).Height(iconSize).FlexShrink(0),
					debugChildName(debugRoot, "popup-loading.arc"))
				if arc != nil {
					center := iconSize * 0.5
					stroke := float32(2)
					if iconSize <= 16 {
						stroke = 1.5
					}
					radius := center - stroke*0.75
					_ = arc.Update(func(d *wenyi.CanvasDraw) {
						overlayArc(d, center, center, radius, float32(-math.Pi/2), float32(math.Pi*1.5), stroke, p.BrandForeground1)
					})
				}
				loadingText := wenyi.NewText(row, "Loading…",
					wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
					roleStyle(recipe.Role, p.Foreground3, fonts))
				setElementDebugName(loadingText, debugChildName(debugRoot, "popup-loading.label"))
				_ = row.SetA11y(wenyi.A11yRoleStatus, "Loading", "")
			} else {
				setElementDebugName(row, debugChildName(debugRoot, "popup-empty"))
				emptyLabel := wenyi.NewText(row, emptyText,
					wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
					roleStyle(recipe.Role, p.Foreground3, fonts))
				setElementDebugName(emptyLabel, debugChildName(debugRoot, "popup-empty.label"))
				_ = row.SetA11y(wenyi.A11yRoleStatus, emptyText, "")
			}
			applyListScroll()
			return
		}
		popupRows = make([]comboboxPopupRow, 0, len(filtered))
		rowItemIndex = append([]int(nil), filtered...)
		for pos, itemIdx := range filtered {
			item := items[itemIdx]
			idx := itemIdx
			isSelected := idx == selected
			optionEnabled := !item.Disabled
			restBackground := clearFill
			if isSelected {
				restBackground = p.SubtleBackgroundSelected
			}
			optionStyle := wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyStart).
				Gap(0).
				WidthPercent(100).
				Height(rowHeights[pos]).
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
			_ = option.SetHoverStyle(optionStyle.Background(p.SubtleBackgroundHover))
			_ = option.SetPressedStyle(optionStyle.Background(p.SubtleBackgroundPressed))
			_ = option.SetStateStyle(wenyi.StateFocus, optionStyle.BorderColor(p.StrokeFocus2))
			_ = option.SetDisabledStyle(optionStyle.Background(clearFill))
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
			if optionIconSize < 12 {
				optionIconSize = 12
			}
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
			_, _ = option.OnHoverChange(func(v bool) { updateOptionColors(v, false) })
			_, _ = option.OnPressedChange(func(v bool) { updateOptionColors(false, v) })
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
				chooseItem(idx, true)
			})
			popupRows = append(popupRows, comboboxPopupRow{
				itemIndex: idx,
				el:        option,
				baseStyle: optionStyle,
				selected:  isSelected,
			})
		}
		if len(filtered) > 0 && listHeight < totalRows {
			maxOffset := totalRows - listHeight
			if maxOffset < 0 {
				maxOffset = 0
			}
			popupScrollbar = k.popupScrollbar(popup, debugChildName(debugRoot, "scrollbar"),
				listHeight, dropdownPopupPad, 2, maxOffset, scrollOffset, func(v float32) {
					scrollOffset = v
					applyListScroll()
				})
		} else {
			popupScrollbar = nil
		}
		applyListScroll()
	}

	openPopup = func(preferLast bool) {
		if open || props.Disabled {
			return
		}
		for _, stale := range stalePopups {
			if stale != nil && stale.Valid() {
				_ = stale.Destroy()
			}
		}
		stalePopups = stalePopups[:0]
		rootEl = findSceneRoot(input)
		if rootEl == nil {
			return
		}
		inputRect, err := input.Layout()
		if err != nil {
			return
		}
		viewport, err := rootEl.Layout()
		if err != nil {
			return
		}
		popupRows = nil
		rowItemIndex = nil
		activeIndex = -1
		scrollOffset = 0
		buildPopup(inputRect, viewport)
		if popup == nil || !popup.Valid() {
			return
		}
		open = true
		setInputA11y()
		outsideSub, _ = rootEl.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
			if ev.Phase == wenyi.EventPhaseBubble || !open {
				return
			}
			if pointInRect(ev.PointerX, ev.PointerY, inputRect) {
				return
			}
			if popup != nil && popup.Valid() {
				if pr, err := popup.Layout(); err == nil && pointInRect(ev.PointerX, ev.PointerY, pr) {
					return
				}
			}
			if !props.FreeText && text != committed {
				revertText(true)
			} else if props.FreeText && text != committed {
				commitValue(true)
			} else {
				closePopup(true)
			}
		})
		_, _ = popup.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventWheel, func(ev wenyi.Event) {
			if isCapturePhase(ev) || listHeight <= 0 || len(rowHeights) == 0 {
				return
			}
			scrollOffset += ev.DeltaY * 24
			applyListScroll()
		})
		// Initial active option: selected if visible and enabled, else first or
		// last enabled visible option.
		if len(rowItemIndex) > 0 {
			active := -1
			if enabledOption(selected) {
				for _, itemIndex := range rowItemIndex {
					if itemIndex == selected {
						active = selected
						break
					}
				}
			}
			if active < 0 {
				if preferLast {
					for i := len(rowItemIndex) - 1; i >= 0; i-- {
						if enabledOption(rowItemIndex[i]) {
							active = rowItemIndex[i]
							break
						}
					}
				} else {
					for _, itemIndex := range rowItemIndex {
						if enabledOption(itemIndex) {
							active = itemIndex
							break
						}
					}
				}
			}
			setActive(active)
		}
	}

	closePopup = func(fromCallback bool) {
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
				_ = popup.SetVisible(false)
				if popupList != nil && popupList.Valid() {
					_ = popupList.SetVisible(false)
				}
				if popupScrollbar != nil && popupScrollbar.Valid() {
					_ = popupScrollbar.SetVisible(false)
				}
				for _, row := range popupRows {
					if row.el != nil && row.el.Valid() {
						_ = row.el.SetVisible(false)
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
				for _, row := range popupRows {
					if row.el != nil && row.el.Valid() {
						_ = row.el.SetVisible(false)
					}
				}
				stalePopups = append(stalePopups, popup)
			}
		}
		popup = nil
		popupList = nil
		popupScrollbar = nil
		popupRows = nil
		rowItemIndex = nil
		rowHeights = nil
		rowTops = nil
		activeIndex = -1
		listHeight = 0
		scrollOffset = 0
		setInputA11y()
	}

	chooseItem = func(index int, fromOption bool) {
		if index < 0 || index >= len(items) || items[index].Disabled {
			return
		}
		changed := index != selected
		labelText := items[index].Label
		textChanged := labelText != text
		selected = index
		committed = labelText
		setInputText(labelText)
		closePopup(fromOption)
		_ = input.Focus()
		if textChanged && props.OnTextChange != nil {
			props.OnTextChange(labelText)
		}
		if changed && props.OnSelect != nil {
			props.OnSelect(index)
		}
		if changed || textChanged {
			if props.OnCommit != nil {
				props.OnCommit(committed, selected)
			}
		}
	}

	revertText = func(fromCallback bool) {
		setInputText(committed)
		closePopup(fromCallback)
	}

	commitValue = func(fromCallback bool) {
		current := input.Text()
		if current != text {
			text = current
		}
		exact := -1
		for i, item := range items {
			if !item.Disabled && strings.EqualFold(item.Label, current) {
				exact = i
				break
			}
		}
		if exact >= 0 {
			chooseItem(exact, fromCallback)
			return
		}
		if props.FreeText {
			changed := current != committed || selected != -1
			selected = -1
			committed = current
			text = current
			closePopup(fromCallback)
			_ = input.Focus()
			if changed && props.OnCommit != nil {
				props.OnCommit(committed, -1)
			}
			return
		}
		// Selection-only mode reverts non-matching text to the committed value.
		setInputText(committed)
		closePopup(fromCallback)
		_ = input.Focus()
	}

	// Typing updates the text, filters options and opens/rebuilds the popup.
	_, _ = input.OnTextInput(func(string) {
		if suppressText {
			return
		}
		current := input.Text()
		if current == text {
			return
		}
		text = current
		if props.OnTextChange != nil {
			props.OnTextChange(current)
		}
		if props.Disabled {
			return
		}
		if open {
			closePopup(false)
		}
		openPopup(false)
	})
	_, _ = input.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
		if isCapturePhase(ev) || props.Disabled {
			return
		}
		if ev.Button == wenyi.PointerButtonRight || ev.Button == wenyi.PointerButtonMiddle {
			return
		}
		clickedTrailing := false
		if chevron != nil && chevron.el != nil && chevron.el.Valid() {
			if cr, err := chevron.el.Layout(); err == nil && pointInRect(ev.PointerX, ev.PointerY, cr) {
				clickedTrailing = true
			}
		}
		if props.Loading {
			if r, err := input.Layout(); err == nil {
				hit := wenyi.Rect{
					X: r.X + r.W - recipe.BorderWidth - 8 - iconSize,
					Y: r.Y + recipe.BorderWidth,
					W: iconSize + 8,
					H: r.H - 2*recipe.BorderWidth,
				}
				if pointInRect(ev.PointerX, ev.PointerY, hit) {
					clickedTrailing = true
				}
			}
		}
		if clickedTrailing {
			if open {
				closePopup(false)
			} else {
				openPopup(false)
			}
			return
		}
		if !open {
			openPopup(false)
		}
	})
	_, _ = input.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
		if isCapturePhase(ev) || props.Disabled {
			return
		}
		switch ev.Key {
		case 40: // Down
			if !open {
				openPopup(false)
			} else {
				moveActive(1)
			}
		case 38: // Up
			if !open {
				openPopup(true)
			} else {
				moveActive(-1)
			}
		case 13: // Enter
			if open && enabledOption(activeIndex) {
				chooseItem(activeIndex, false)
			} else {
				commitValue(false)
			}
		case 27: // Escape
			if open {
				revertText(false)
				_ = input.Focus()
			} else if text != committed {
				setInputText(committed)
			}
		case wenyi.KeyTab:
			if open || text != committed {
				commitValue(false)
			}
		}
	})

	if props.OnReady != nil {
		props.OnReady(&ComboboxController{
			textFn: func() string { return input.Text() },
			setTextFn: func(value string) {
				if value == input.Text() {
					text = value
					return
				}
				setInputText(value)
				if props.OnTextChange != nil {
					props.OnTextChange(value)
				}
				if props.Disabled {
					return
				}
				if open {
					closePopup(false)
				}
				openPopup(false)
			},
			valueFn: func() string { return committed },
			setValueFn: func(value string) {
				exact := -1
				for i, item := range items {
					if !item.Disabled && strings.EqualFold(item.Label, value) {
						exact = i
						break
					}
				}
				if exact >= 0 {
					chooseItem(exact, false)
					return
				}
				if !props.FreeText {
					return
				}
				changed := value != committed || selected != -1
				selected = -1
				committed = value
				textChanged := value != input.Text()
				setInputText(value)
				closePopup(false)
				if textChanged && props.OnTextChange != nil {
					props.OnTextChange(value)
				}
				if changed && props.OnCommit != nil {
					props.OnCommit(value, -1)
				}
			},
			selectedFn: func() int { return selected },
			setSelectedFn: func(index int) {
				if index < 0 || index >= len(items) {
					if index < 0 {
						changed := selected != -1 || committed != ""
						selected = -1
						if props.FreeText {
							committed = input.Text()
							closePopup(false)
							if changed && props.OnCommit != nil {
								props.OnCommit(committed, -1)
							}
						} else {
							committed = ""
							textChanged := input.Text() != ""
							setInputText("")
							closePopup(false)
							if textChanged && props.OnTextChange != nil {
								props.OnTextChange("")
							}
							if changed && props.OnCommit != nil {
								props.OnCommit("", -1)
							}
						}
					}
					return
				}
				chooseItem(index, false)
			},
			openFn: func() bool { return open },
			setOpenFn: func(v bool) {
				if v {
					openPopup(false)
				} else {
					closePopup(false)
					_ = input.Focus()
				}
			},
			count: len(items),
		})
	}
	return input
}
