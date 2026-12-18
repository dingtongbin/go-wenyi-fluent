// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi"

// TabItem describes one tab: its label, optional leading glyph and a content
// builder invoked once with the tab's content panel column.
type TabItem struct {
	Label   string
	Icon    string
	Content func(panel *wenyi.Element)
}

// TabsProps configures k.Tabs and the registered "<namespace>.tabs" factory.
type TabsProps struct {
	Tabs     []TabItem
	Selected int
	Size     Size
	Width    float32
	MinWidth float32
	Grow     bool
	OnSelect func(int)
	OnReady  func(*TabsController)
}

// TabsOption configures k.Tabs.
type TabsOption interface{ applyTabs(*TabsProps) }

// TabsController selects tabs programmatically after creation.
type TabsController struct {
	selectFn   func(int)
	selectedFn func() int
	count      int
}

// Select activates the tab at index (clamped to the valid range) and updates
// the panels, underline and OnSelect callback.
func (c *TabsController) Select(index int) {
	if c == nil || c.selectFn == nil {
		return
	}
	c.selectFn(index)
}

// Selected returns the active tab index.
func (c *TabsController) Selected() int {
	if c == nil || c.selectedFn == nil {
		return 0
	}
	return c.selectedFn()
}

// Count returns the number of tabs.
func (c *TabsController) Count() int {
	if c == nil {
		return 0
	}
	return c.count
}

type tabBinding struct {
	button    *wenyi.Element
	underline *wenyi.Element
	role      TextRole
	label     string
	content   func(panel *wenyi.Element)
	hover     bool
	pressed   bool
	selected  bool
}

// Tabs builds Fluent 2 underline tabs using native wenyi.Button elements for
// every tab (keyboard activation, focus and a11y) above a content panel.
// Geometry follows useTabStyles.styles.ts: small 28px, medium 44px and large
// 54px tab heights with a 2px (small) or 3px rounded brand underline inset
// 6px/12px at the bottom.
//
// The current core does not remove hidden nodes from layout, so inactive panel
// content is not retained in the tree: the selected TabItem.Content builder is
// invoked lazily when its tab becomes active and again if it is re-activated
// after switching away.
func (k *Kit) Tabs(parent *wenyi.Element, items []TabItem, opts ...TabsOption) *wenyi.Element {
	props := TabsProps{Tabs: items}
	for _, opt := range opts {
		if opt != nil {
			opt.applyTabs(&props)
		}
	}
	if len(items) > 0 {
		props.Tabs = items
	}
	return k.buildTabs(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildTabs(parent *wenyi.Element, props TabsProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.palette
	size := normalizeSize(props.Size)
	var tabHeight, padV, padH, underlineH, underlineInset float32
	var role TextRole
	switch size {
	case SizeSmall:
		tabHeight, padV, padH, underlineH, underlineInset, role = 28, 6, 6, 2, 6, Caption1
	case SizeLarge:
		tabHeight, padV, padH, underlineH, underlineInset, role = 54, 16, 10, 3, 12, Body2
	default:
		tabHeight, padV, padH, underlineH, underlineInset, role = 44, 12, 10, 3, 12, Body1
	}

	rootStyle := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		Gap(SpacingM).
		FlexShrink(0)
	if props.Width > 0 {
		rootStyle = rootStyle.Width(props.Width)
	}
	if props.MinWidth > 0 {
		rootStyle = rootStyle.MinWidth(props.MinWidth)
	}
	if props.Grow {
		rootStyle = rootStyle.FlexGrow(1).FlexShrink(1)
	}
	root := wenyi.NewColumn(parent, rootStyle)
	strip := wenyi.NewRow(root, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignStart).
		Gap(0).
		FlexShrink(0))

	count := len(props.Tabs)
	selected := props.Selected
	if selected < 0 || selected >= count {
		selected = 0
	}
	bindings := make([]*tabBinding, 0, count)
	buttonH := tabHeight - underlineH
	tabPadBottom := padV - underlineH

	for i := range props.Tabs {
		item := props.Tabs[i]
		tabCol := wenyi.NewColumn(strip, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			FlexShrink(0))
		label := item.Label
		if item.Icon != "" {
			if label != "" {
				label = item.Icon + "  " + label
			} else {
				label = item.Icon
			}
		}
		btnStyle := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Height(buttonH).
			PaddingTRBL(padV, padH, tabPadBottom, padH).
			Background(clearFill).
			BorderWidth(1).
			BorderColor(clearStroke).
			Radius(RadiusMedium).
			FlexShrink(0).
			Cursor(wenyi.CursorHand)
		ts := roleStyle(role, p.Foreground2, fonts)
		btn := wenyi.NewButton(tabCol, label, btnStyle, ts)
		_ = btn.SetTextStyle(ts)
		_ = btn.SetHoverStyle(btnStyle)
		_ = btn.SetPressedStyle(btnStyle)
		_ = btn.SetStateStyle(wenyi.StateFocus, btnStyle.BorderColor(p.StrokeFocus2))
		underline := wenyi.NewContainer(tabCol, wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Height(underlineH).
			MarginTRBL(0, underlineInset, 0, underlineInset).
			Background(clearStroke).
			Radius(RadiusCircular).
			FlexShrink(0))
		b := &tabBinding{button: btn, underline: underline, role: role, label: label, content: item.Content}
		bindings = append(bindings, b)
	}

	refreshTab := func(b *tabBinding) {
		color := p.Foreground2
		switch {
		case b.selected && b.pressed:
			color = p.Foreground1Pressed
		case b.selected && b.hover:
			color = p.Foreground1Hover
		case b.selected:
			color = p.Foreground1
		case b.pressed:
			color = p.Foreground2Pressed
		case b.hover:
			color = p.Foreground2Hover
		}
		_ = b.button.SetTextStyle(roleStyle(b.role, color, fonts))
		underlineColor := clearStroke
		if b.selected {
			underlineColor = p.CompoundBrandStroke
			if b.hover {
				underlineColor = p.CompoundBrandStrokeHover
			}
			if b.pressed {
				underlineColor = p.CompoundBrandStrokePressed
			}
		}
		_ = b.underline.SetStyle(wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Height(underlineH).
			MarginTRBL(0, underlineInset, 0, underlineInset).
			Background(underlineColor).
			Radius(RadiusCircular).
			FlexShrink(0))
	}

	current := selected
	var currentPanel *wenyi.Element
	buildPanel := func(index int) {
		panelStyle := wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			WidthPercent(100).
			Gap(SpacingM).
			FlexShrink(0)
		panel := wenyi.NewColumn(root, panelStyle)
		if index >= 0 && index < len(bindings) && bindings[index].content != nil {
			bindings[index].content(panel)
		}
		currentPanel = panel
	}
	applySelection := func(index int, notify bool) {
		if count == 0 {
			return
		}
		if index < 0 {
			index = 0
		}
		if index >= count {
			index = count - 1
		}
		changed := index != current
		if !changed && currentPanel != nil && currentPanel.Valid() {
			return
		}
		current = index
		for i, b := range bindings {
			b.selected = i == current
			refreshTab(b)
		}
		if currentPanel != nil && currentPanel.Valid() {
			_ = currentPanel.Destroy()
		}
		currentPanel = nil
		buildPanel(current)
		if notify && changed && props.OnSelect != nil {
			props.OnSelect(current)
		}
	}

	for i, b := range bindings {
		index := i
		tab := b
		_, _ = tab.button.OnActivate(func(wenyi.Event) {
			applySelection(index, true)
		})
		_, _ = tab.button.OnHoverChange(func(v bool) { tab.hover = v; refreshTab(tab) })
		_, _ = tab.button.OnPressedChange(func(v bool) { tab.pressed = v; refreshTab(tab) })
	}
	applySelection(selected, false)
	if props.OnReady != nil {
		props.OnReady(&TabsController{
			selectFn:   func(index int) { applySelection(index, true) },
			selectedFn: func() int { return current },
			count:      count,
		})
	}
	return root
}
