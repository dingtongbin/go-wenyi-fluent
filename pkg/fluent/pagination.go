// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"fmt"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// PaginationProps configures k.Pagination and the registered
// "<namespace>.pagination" factory.
type PaginationProps struct {
	PageCount     int
	Current       int
	SiblingCount  int
	Size          Size
	Compact       bool
	Disabled      bool
	HideFirstLast bool
	Width         float32
	PageSizes     []int
	PageSize      int
	PageSizeLabel string
	Label         string
	OnChange      func(int)
	OnPageSize    func(int)
	OnReady       func(*PaginationController)
	DebugName     string
}

// PaginationOption configures k.Pagination.
type PaginationOption interface{ applyPagination(*PaginationProps) }

func (s Size) applyPagination(p *PaginationProps)           { p.Size = s }
func (o disabledOption) applyPagination(p *PaginationProps) { p.Disabled = true }
func (o widthOption) applyPagination(p *PaginationProps)    { p.Width = float32(o) }

type pageCountOption int

func (o pageCountOption) applyPagination(p *PaginationProps) { p.PageCount = int(o) }

// PageCount sets the total number of pages (minimum 1).
func PageCount(n int) pageCountOption { return pageCountOption(n) }

type currentPageOption int

func (o currentPageOption) applyPagination(p *PaginationProps) { p.Current = int(o) }

// CurrentPage sets the initial 1-based current page.
func CurrentPage(n int) currentPageOption { return currentPageOption(n) }

type siblingCountOption int

func (o siblingCountOption) applyPagination(p *PaginationProps) { p.SiblingCount = int(o) }

// SiblingCount sets how many pages are shown on each side of the current page.
func SiblingCount(n int) siblingCountOption { return siblingCountOption(n) }

type paginationCompactOption struct{}

func (o paginationCompactOption) applyPagination(p *PaginationProps) { p.Compact = true }

// PaginationCompact uses compact square buttons and tighter spacing.
func PaginationCompact() paginationCompactOption { return paginationCompactOption{} }

type hideFirstLastOption struct{}

func (o hideFirstLastOption) applyPagination(p *PaginationProps) { p.HideFirstLast = true }

// HideFirstLast omits the first/last page buttons.
func HideFirstLast() hideFirstLastOption { return hideFirstLastOption{} }

type pageSizesOption []int

func (o pageSizesOption) applyPagination(p *PaginationProps) {
	p.PageSizes = append([]int(nil), []int(o)...)
}

// PageSizes enables the page-size selector with the given sizes.
func PageSizes(sizes ...int) pageSizesOption {
	return pageSizesOption(append([]int(nil), sizes...))
}

type pageSizeOption int

func (o pageSizeOption) applyPagination(p *PaginationProps) { p.PageSize = int(o) }

// PageSize sets the initial page size for the selector.
func PageSize(n int) pageSizeOption { return pageSizeOption(n) }

type paginationLabelOption string

func (o paginationLabelOption) applyPagination(p *PaginationProps) { p.Label = string(o) }

// PaginationLabel sets the accessible navigation group label ("Pagination").
func PaginationLabel(label string) paginationLabelOption { return paginationLabelOption(label) }

type pageSizeLabelOption string

func (o pageSizeLabelOption) applyPagination(p *PaginationProps) { p.PageSizeLabel = string(o) }

// PageSizeLabel overrides the page-size selector accessible name ("Rows per
// page").
func PageSizeLabel(label string) pageSizeLabelOption { return pageSizeLabelOption(label) }

type pageChangeOption struct{ fn func(int) }

func (o pageChangeOption) applyPagination(p *PaginationProps) { p.OnChange = o.fn }

// OnPageChange registers a callback invoked with the new 1-based page number
// when it changes.
func OnPageChange(fn func(int)) pageChangeOption { return pageChangeOption{fn: fn} }

type pageSizeChangeOption struct{ fn func(int) }

func (o pageSizeChangeOption) applyPagination(p *PaginationProps) { p.OnPageSize = o.fn }

// OnPageSizeChange registers a callback invoked with the selected page size.
func OnPageSizeChange(fn func(int)) pageSizeChangeOption { return pageSizeChangeOption{fn: fn} }

type paginationControlOption struct{ fn func(*PaginationController) }

func (o paginationControlOption) applyPagination(p *PaginationProps) { p.OnReady = o.fn }

// PaginationControl receives a controller for programmatic page/page-size
// changes.
func PaginationControl(fn func(*PaginationController)) paginationControlOption {
	return paginationControlOption{fn: fn}
}

var (
	_ PaginationOption = SizeMedium
	_ PaginationOption = Disabled()
	_ PaginationOption = Width(0)
	_ PaginationOption = PageCount(1)
	_ PaginationOption = CurrentPage(1)
	_ PaginationOption = SiblingCount(1)
	_ PaginationOption = PaginationCompact()
	_ PaginationOption = HideFirstLast()
	_ PaginationOption = PageSizes()
	_ PaginationOption = PageSize(0)
	_ PaginationOption = PaginationLabel("")
	_ PaginationOption = PageSizeLabel("")
	_ PaginationOption = OnPageChange(nil)
	_ PaginationOption = OnPageSizeChange(nil)
	_ PaginationOption = PaginationControl(nil)
)

// PaginationController exposes programmatic control over a Pagination.
type PaginationController struct {
	pageFn  func() int
	countFn func() int
	setPage func(int)
	next    func()
	prev    func()
	first   func()
	last    func()
	sizeFn  func() int
	setSize func(int)
}

// Page returns the current 1-based page.
func (c *PaginationController) Page() int {
	if c == nil || c.pageFn == nil {
		return 0
	}
	return c.pageFn()
}

// PageCount returns the total number of pages.
func (c *PaginationController) PageCount() int {
	if c == nil || c.countFn == nil {
		return 0
	}
	return c.countFn()
}

// SetPage changes the current page (clamped to 1..PageCount) and emits change
// callbacks when it changes.
func (c *PaginationController) SetPage(page int) {
	if c != nil && c.setPage != nil {
		c.setPage(page)
	}
}

// Next advances one page if possible.
func (c *PaginationController) Next() {
	if c != nil && c.next != nil {
		c.next()
	}
}

// Prev moves one page back if possible.
func (c *PaginationController) Prev() {
	if c != nil && c.prev != nil {
		c.prev()
	}
}

// First jumps to page 1.
func (c *PaginationController) First() {
	if c != nil && c.first != nil {
		c.first()
	}
}

// Last jumps to the final page.
func (c *PaginationController) Last() {
	if c != nil && c.last != nil {
		c.last()
	}
}

// PageSize returns the selected page size (0 when no selector is configured).
func (c *PaginationController) PageSize() int {
	if c == nil || c.sizeFn == nil {
		return 0
	}
	return c.sizeFn()
}

// SetPageSize selects a page size, emits callbacks and resets to page 1 when
// the size changes.
func (c *PaginationController) SetPageSize(size int) {
	if c != nil && c.setSize != nil {
		c.setSize(size)
	}
}

type paginationItem struct {
	page     int
	ellipsis bool
}

// paginationSlot is one reconciled button slot in the page strip. Slots are
// updated in place when the page range changes so focus order and node
// identity stay stable across navigation.
type paginationSlot struct {
	el       *wenyi.Element
	rec      ControlRecipe
	ellipsis bool
	page     int
	hover    bool
	pressed  bool
	enabled  bool
}

// paginationRange computes the deterministic page list with ellipsis markers
// for the given page count, current page and sibling count.
func paginationRange(pageCount, current, siblings int) []paginationItem {
	if pageCount < 1 {
		pageCount = 1
	}
	if current < 1 {
		current = 1
	}
	if current > pageCount {
		current = pageCount
	}
	if siblings < 0 {
		siblings = 0
	}
	start := current - siblings
	end := current + siblings
	if start < 1 {
		start = 1
		end = start + 2*siblings
	}
	if end > pageCount {
		end = pageCount
		start = end - 2*siblings
	}
	if start < 1 {
		start = 1
	}
	items := make([]paginationItem, 0, pageCount)
	items = append(items, paginationItem{page: 1})
	if start > 2 {
		items = append(items, paginationItem{ellipsis: true})
	}
	loopStart := start
	if loopStart < 2 {
		loopStart = 2
	}
	loopEnd := end
	if loopEnd > pageCount-1 {
		loopEnd = pageCount - 1
	}
	for p := loopStart; p <= loopEnd; p++ {
		items = append(items, paginationItem{page: p})
	}
	if end < pageCount-1 {
		items = append(items, paginationItem{ellipsis: true})
	}
	if pageCount > 1 {
		items = append(items, paginationItem{page: pageCount})
	}
	return items
}

// Pagination builds a Fluent pagination control with page-number buttons,
// ellipsis ranges, first/previous/next/last navigation, disabled boundary
// states, optional page-size selector menu, compact sizing, keyboard focus,
// accessible labels and change callbacks.
func (k *Kit) Pagination(parent *wenyi.Element, opts ...PaginationOption) *wenyi.Element {
	props := PaginationProps{PageCount: 1, Current: 1, SiblingCount: 1}
	for _, opt := range opts {
		if opt != nil {
			opt.applyPagination(&props)
		}
	}
	return k.buildPagination(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildPagination(parent *wenyi.Element, props PaginationProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "pagination", props.DebugName)
	pageCount := props.PageCount
	if pageCount < 1 {
		pageCount = 1
	}
	current := props.Current
	if current < 1 {
		current = 1
	}
	if current > pageCount {
		current = pageCount
	}
	siblings := props.SiblingCount
	if siblings < 0 {
		siblings = 0
	}
	size := normalizeSize(props.Size)
	if props.Compact {
		size = SizeSmall
	}
	recipe := k.design.ButtonRecipe(ButtonSubtle, size)
	square := recipe.Height
	gap := SpacingXS
	if props.Compact {
		gap = SpacingXXS
	}
	rootStyle := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Gap(gap).
		FlexShrink(1)
	if props.Width > 0 {
		rootStyle = rootStyle.Width(props.Width)
	}
	root := wenyi.NewRow(parent, rootStyle)
	setElementDebugName(root, debugRoot)
	label := props.Label
	if label == "" {
		label = "Pagination"
	}
	_ = root.SetA11y(wenyi.A11yRoleGroup, label, "")

	showFirstLast := !props.HideFirstLast
	effectiveSiblings := siblings
	if props.Width > 0 {
		fits := func(sib int, firstLast bool) bool {
			items := paginationRange(pageCount, current, sib)
			buttons := len(items) + 2 // previous/next plus page/ellipsis items
			if firstLast {
				buttons += 2
			}
			needed := float32(buttons)*square + float32(buttons-1)*gap
			return needed <= props.Width
		}
		if showFirstLast && !fits(effectiveSiblings, true) {
			showFirstLast = false
		}
		for effectiveSiblings > 0 && !fits(effectiveSiblings, showFirstLast) {
			effectiveSiblings--
		}
	}
	if len(props.PageSizes) > 0 {
		valid := false
		for _, candidate := range props.PageSizes {
			if candidate == props.PageSize {
				valid = true
				break
			}
		}
		if !valid {
			props.PageSize = props.PageSizes[0]
		}
	}
	pageSize := props.PageSize

	var (
		rebuildPages func()
		updateNav    func()
		changePage   func(int)
		firstBtn     *wenyi.Element
		prevBtn      *wenyi.Element
		nextBtn      *wenyi.Element
		lastBtn      *wenyi.Element
		strip        *wenyi.Element
		slots        []*paginationSlot
	)

	makeTextButton := func(parent *wenyi.Element, text, a11yName string, width float32, primary, selected, disabled bool, debug string) *wenyi.Element {
		appearance := ButtonSubtle
		if primary {
			appearance = ButtonPrimary
		}
		rec := k.design.ButtonRecipe(appearance, size)
		colors := rec.States
		initialColor := colors.Rest.Foreground
		if disabled {
			initialColor = colors.Disabled.Foreground
		}
		base := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Gap(0).
			Height(rec.Height).
			Width(width).
			MinWidth(0).
			Padding(0).
			Background(colors.Rest.Background).
			BorderWidth(rec.BorderWidth).
			BorderColor(colors.Rest.Border).
			Radius(rec.Radius).
			FlexShrink(0)
		if !disabled {
			base = base.Cursor(wenyi.CursorHand)
		}
		ts := roleStyle(rec.Role, initialColor, fonts)
		btn := wenyi.NewButton(parent, text, base, ts)
		setElementDebugName(btn, debug)
		_ = btn.SetTextStyle(ts)
		_ = btn.SetHoverStyle(base.Background(colors.Hover.Background).BorderColor(colors.Hover.Border))
		_ = btn.SetPressedStyle(base.Background(colors.Pressed.Background).BorderColor(colors.Pressed.Border))
		_ = btn.SetStateStyle(wenyi.StateFocus, base.BorderColor(colors.Focus.Border))
		_ = btn.SetDisabledStyle(base.Background(colors.Disabled.Background).BorderColor(colors.Disabled.Border))
		attachWinUIFocusRing(btn, colors.Focus.Border, p.StrokeFocus1, rec.Radius, -rec.BorderWidth, -rec.BorderWidth, debug)
		if disabled {
			_ = btn.SetEnabled(false)
		}
		hover, pressed, enabled := false, false, !disabled
		updateText := func() {
			color := colors.Rest.Foreground
			switch {
			case !enabled:
				color = colors.Disabled.Foreground
			case pressed:
				color = colors.Pressed.Foreground
			case hover:
				color = colors.Hover.Foreground
			}
			_ = btn.SetTextStyle(roleStyle(rec.Role, color, fonts))
		}
		_, _ = btn.OnHoverChange(func(v bool) { hover = v; updateText() })
		_, _ = btn.OnPressedChange(func(v bool) { pressed = v; updateText() })
		_, _ = btn.OnEnabledChange(func(v bool) { enabled = v; updateText() })
		if disabled {
			updateText()
		}
		_ = btn.SetA11y(wenyi.A11yRoleButton, a11yName, "")
		flags := uint64(0)
		if info, err := btn.A11y(); err == nil {
			flags = uint64(info.Flags)
		}
		flags &^= uint64(wenyi.A11yFlagSelected | wenyi.A11yFlagDisabled)
		if selected {
			flags |= uint64(wenyi.A11yFlagSelected)
		}
		if disabled {
			flags |= uint64(wenyi.A11yFlagDisabled)
		}
		_ = btn.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yFlags: wenyi.UintValue(flags),
		})
		return btn
	}

	navButton := func(icon, name string, disabled bool, debug string, onClick func()) *wenyi.Element {
		opts := []ButtonOption{
			ButtonSubtle, size, Width(square), Height(square),
			DebugName(debug), OnClick(func(*wenyi.Element) {
				if !props.Disabled {
					onClick()
				}
			}),
		}
		if disabled || props.Disabled {
			opts = append(opts, Disabled())
		}
		btn := k.IconButton(root, icon, opts...)
		_ = btn.SetA11y(wenyi.A11yRoleButton, name, "")
		if disabled || props.Disabled {
			if info, err := btn.A11y(); err == nil {
				_ = btn.SetMany(map[wenyi.Property]wenyi.Value{
					wenyi.PropA11yFlags: wenyi.UintValue(uint64(info.Flags | wenyi.A11yFlagDisabled)),
				})
			}
		}
		return btn
	}

	prevDisabled := props.Disabled || current <= 1
	nextDisabled := props.Disabled || current >= pageCount
	if showFirstLast {
		firstBtn = makeTextButton(root, "«", "First page", square, false, false, prevDisabled, debugChildName(debugRoot, "first"))
	}
	prevBtn = navButton(IconChevronLeft, "Previous page", prevDisabled, debugChildName(debugRoot, "previous"), func() {
		changePage(current - 1)
	})
	strip = wenyi.NewRow(root, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Gap(gap).
		FlexShrink(1))
	setElementDebugName(strip, debugChildName(debugRoot, "pages"))

	slotBaseStyle := func(rec ControlRecipe, ellipsis, disabled bool) wenyi.Style {
		colors := rec.States
		background := colors.Rest.Background
		border := colors.Rest.Border
		cursor := wenyi.CursorHand
		if ellipsis {
			background = clearFill
			border = clearStroke
			cursor = wenyi.CursorArrow
		} else if disabled {
			cursor = wenyi.CursorArrow
		}
		return wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Gap(0).
			Height(square).
			Width(square).
			MinWidth(0).
			Padding(0).
			Background(background).
			BorderWidth(rec.BorderWidth).
			BorderColor(border).
			Radius(rec.Radius).
			FlexShrink(0).
			Cursor(cursor)
	}
	updateSlotText := func(slot *paginationSlot) {
		colors := slot.rec.States
		color := colors.Rest.Foreground
		switch {
		case slot.ellipsis:
			color = p.Foreground3
		case !slot.enabled:
			color = colors.Disabled.Foreground
		case slot.pressed:
			color = colors.Pressed.Foreground
		case slot.hover:
			color = colors.Hover.Foreground
		}
		_ = slot.el.SetTextStyle(roleStyle(slot.rec.Role, color, fonts))
	}
	applySlotStyles := func(slot *paginationSlot, ellipsis, disabled bool) {
		colors := slot.rec.States
		base := slotBaseStyle(slot.rec, ellipsis, disabled)
		hoverBackground, hoverBorder := colors.Hover.Background, colors.Hover.Border
		pressedBackground, pressedBorder := colors.Pressed.Background, colors.Pressed.Border
		disabledBackground, disabledBorder := colors.Disabled.Background, colors.Disabled.Border
		focusBorder := colors.Focus.Border
		if ellipsis {
			hoverBackground, hoverBorder = clearFill, clearStroke
			pressedBackground, pressedBorder = clearFill, clearStroke
			disabledBackground, disabledBorder = clearFill, clearStroke
			focusBorder = clearStroke
		}
		_ = slot.el.SetStyle(base)
		_ = slot.el.SetHoverStyle(base.Background(hoverBackground).BorderColor(hoverBorder))
		_ = slot.el.SetPressedStyle(base.Background(pressedBackground).BorderColor(pressedBorder))
		_ = slot.el.SetStateStyle(wenyi.StateFocus, base.BorderColor(focusBorder))
		_ = slot.el.SetDisabledStyle(base.Background(disabledBackground).BorderColor(disabledBorder))
	}
	newSlot := func(index int) *paginationSlot {
		rec := k.design.ButtonRecipe(ButtonSubtle, size)
		colors := rec.States
		base := slotBaseStyle(rec, false, false)
		ts := roleStyle(rec.Role, colors.Rest.Foreground, fonts)
		btn := wenyi.NewButton(strip, "", base, ts)
		slot := &paginationSlot{el: btn, rec: rec, enabled: true}
		_ = btn.SetTextStyle(ts)
		attachWinUIFocusRing(btn, colors.Focus.Border, p.StrokeFocus1, rec.Radius, -rec.BorderWidth, -rec.BorderWidth,
			debugChildName(debugRoot, "page["+itoa(index)+"]"))
		_, _ = btn.OnHoverChange(func(v bool) { slot.hover = v; updateSlotText(slot) })
		_, _ = btn.OnPressedChange(func(v bool) { slot.pressed = v; updateSlotText(slot) })
		_, _ = btn.OnEnabledChange(func(v bool) { slot.enabled = v; updateSlotText(slot) })
		_, _ = btn.OnActivate(func(wenyi.Event) {
			if props.Disabled || slot.ellipsis {
				return
			}
			changePage(slot.page)
		})
		return slot
	}
	applySlot := func(slot *paginationSlot, item paginationItem, index int) {
		if item.ellipsis {
			slot.ellipsis = true
			slot.page = 0
			slot.rec = k.design.ButtonRecipe(ButtonSubtle, size)
			slot.enabled = false
			setElementDebugName(slot.el, debugChildName(debugRoot, "ellipsis["+itoa(index)+"]"))
			_ = slot.el.SetLabel("…")
			applySlotStyles(slot, true, true)
			_ = slot.el.SetEnabled(false)
			_ = slot.el.SetA11y(wenyi.A11yRoleNone, "", "")
			flags := uint64(wenyi.A11yFlagHidden | wenyi.A11yFlagDisabled)
			if info, err := slot.el.A11y(); err == nil {
				flags |= uint64(info.Flags) &^ uint64(wenyi.A11yFlagFocusable|wenyi.A11yFlagSelected|wenyi.A11yFlagHidden|wenyi.A11yFlagDisabled)
			}
			_ = slot.el.SetMany(map[wenyi.Property]wenyi.Value{
				wenyi.PropA11yFlags: wenyi.UintValue(flags),
			})
			updateSlotText(slot)
			return
		}
		selected := item.page == current
		appearance := ButtonSubtle
		if selected {
			appearance = ButtonPrimary
		}
		slot.ellipsis = false
		slot.page = item.page
		slot.rec = k.design.ButtonRecipe(appearance, size)
		slot.enabled = !props.Disabled
		setElementDebugName(slot.el, debugChildName(debugRoot, "page["+itoa(index)+"]"))
		_ = slot.el.SetLabel(itoa(item.page))
		applySlotStyles(slot, false, props.Disabled)
		_ = slot.el.SetEnabled(!props.Disabled)
		_ = slot.el.SetA11y(wenyi.A11yRoleButton, fmt.Sprintf("Page %d", item.page), "")
		flags := uint64(wenyi.A11yFlagFocusable)
		if info, err := slot.el.A11y(); err == nil {
			flags |= uint64(info.Flags) &^ uint64(wenyi.A11yFlagSelected|wenyi.A11yFlagDisabled|wenyi.A11yFlagHidden)
		}
		if selected {
			flags |= uint64(wenyi.A11yFlagSelected)
		}
		if props.Disabled {
			flags |= uint64(wenyi.A11yFlagDisabled)
		}
		_ = slot.el.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yFlags: wenyi.UintValue(flags),
		})
		updateSlotText(slot)
	}

	rebuildPages = func() {
		items := paginationRange(pageCount, current, effectiveSiblings)
		for len(slots) > len(items) {
			last := slots[len(slots)-1]
			_ = last.el.Destroy()
			slots = slots[:len(slots)-1]
		}
		for i, item := range items {
			if i >= len(slots) {
				slots = append(slots, newSlot(i))
			}
			applySlot(slots[i], item, i)
		}
	}
	updateNav = func() {
		prevDisabled := props.Disabled || current <= 1
		nextDisabled := props.Disabled || current >= pageCount
		setNavEnabled(prevBtn, !prevDisabled)
		setNavEnabled(nextBtn, !nextDisabled)
		if firstBtn != nil {
			setNavEnabled(firstBtn, !prevDisabled)
		}
		if lastBtn != nil {
			setNavEnabled(lastBtn, !nextDisabled)
		}
	}
	changePage = func(page int) {
		if props.Disabled {
			return
		}
		if page < 1 {
			page = 1
		}
		if page > pageCount {
			page = pageCount
		}
		if page == current {
			return
		}
		current = page
		rebuildPages()
		updateNav()
		if props.OnChange != nil {
			props.OnChange(current)
		}
	}
	rebuildPages()
	nextBtn = navButton(IconChevronRight, "Next page", nextDisabled, debugChildName(debugRoot, "next"), func() {
		changePage(current + 1)
	})
	if showFirstLast {
		lastBtn = makeTextButton(root, "»", "Last page", square, false, false, nextDisabled, debugChildName(debugRoot, "last"))
	}
	if firstBtn != nil {
		_, _ = firstBtn.OnActivate(func(wenyi.Event) { changePage(1) })
	}
	if lastBtn != nil {
		_, _ = lastBtn.OnActivate(func(wenyi.Event) { changePage(pageCount) })
	}
	updateNav()

	var sizeBtn *wenyi.Element
	var sizeMenu *ContextMenu
	sizeLabel := props.PageSizeLabel
	if sizeLabel == "" {
		sizeLabel = "Rows per page"
	}
	setPageSize := func(size int) {
		found := false
		for _, candidate := range props.PageSizes {
			if candidate == size {
				found = true
				break
			}
		}
		if !found || props.Disabled || size == pageSize {
			return
		}
		pageSize = size
		if sizeBtn != nil {
			_ = sizeBtn.SetLabel(fmt.Sprintf("%d / page", pageSize))
			_ = sizeBtn.SetA11y(wenyi.A11yRoleButton, fmt.Sprintf("%s: %d", sizeLabel, pageSize), "")
		}
		if props.OnPageSize != nil {
			props.OnPageSize(pageSize)
		}
		if current != 1 {
			current = 1
			rebuildPages()
			updateNav()
			if props.OnChange != nil {
				props.OnChange(1)
			}
		}
	}
	if len(props.PageSizes) > 0 {
		if pageSize == 0 {
			pageSize = props.PageSizes[0]
		}
		sizeWidth := float32(96)
		if props.Compact {
			sizeWidth = 80
		}
		sizeBtn = makeTextButton(root, fmt.Sprintf("%d / page", pageSize), fmt.Sprintf("%s: %d", sizeLabel, pageSize),
			sizeWidth, false, false, props.Disabled, debugChildName(debugRoot, "pagesize"))
		menuItems := make([]ContextMenuItem, len(props.PageSizes))
		for i, s := range props.PageSizes {
			menuItems[i] = ContextMenuItem{Label: fmt.Sprintf("%d / page", s)}
		}
		sizeMenu = k.ContextMenu(root,
			ContextMenuItems(menuItems...),
			ContextMenuOnItemActivated(func(index int64) {
				if index >= 0 && int(index) < len(props.PageSizes) {
					setPageSize(props.PageSizes[index])
				}
			}),
			DebugName(debugChildName(debugRoot, "pagesize.menu")))
		_, _ = sizeBtn.OnActivate(func(wenyi.Event) {
			if props.Disabled || sizeMenu == nil {
				return
			}
			r, err := sizeBtn.Layout()
			if err != nil {
				return
			}
			_ = sizeMenu.OpenAt(r.X, r.Y+r.H+2)
		})
	}

	if props.OnReady != nil {
		props.OnReady(&PaginationController{
			pageFn:  func() int { return current },
			countFn: func() int { return pageCount },
			setPage: func(page int) { changePage(page) },
			next:    func() { changePage(current + 1) },
			prev:    func() { changePage(current - 1) },
			first:   func() { changePage(1) },
			last:    func() { changePage(pageCount) },
			sizeFn:  func() int { return pageSize },
			setSize: setPageSize,
		})
	}
	return root
}

func setNavEnabled(btn *wenyi.Element, enabled bool) {
	if btn == nil || !btn.Valid() {
		return
	}
	_ = btn.SetEnabled(enabled)
	if info, err := btn.A11y(); err == nil {
		flags := info.Flags
		if enabled {
			flags &^= wenyi.A11yFlagDisabled
		} else {
			flags |= wenyi.A11yFlagDisabled
		}
		_ = btn.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yFlags: wenyi.UintValue(uint64(flags)),
		})
	}
}
