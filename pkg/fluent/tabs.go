// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"fmt"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// TabItem describes one tab: its label, optional leading icon name/glyph and a
// content builder invoked once with the tab's content panel column.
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
	// DebugName overrides the component root debug name.
	DebugName string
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
	button     *wenyi.Element
	underline  *wenyi.Element
	labelEl    *wenyi.Element
	iconEl     *wenyi.Element
	iconNode   *iconElement
	icon       string
	nativeIcon bool
	label      string
	hover      bool
	pressed    bool
	selected   bool
	content    func(panel *wenyi.Element)
}

// tabLabelColor resolves tab label ink from the design palette for its
// selected/hover/pressed state.
func tabLabelColor(p Palette, selected, hover, pressed bool) wenyi.Color {
	if selected {
		return pickStateColor(true, pressed, hover, p.Foreground1, p.Foreground1Hover, p.Foreground1Pressed, p.ForegroundDisabled)
	}
	return pickStateColor(true, pressed, hover, p.Foreground2, p.Foreground2Hover, p.Foreground2Pressed, p.ForegroundDisabled)
}

// Tabs builds WinUI 3 / Fluent 2 underline tabs using native wenyi.Button
// elements for every tab (keyboard activation, focus and a11y) above a content
// panel. Tab heights, paddings, icon sizes, selected typography and underline
// geometry come from the Design TabsMetrics / TabRecipe. Icons are resolved
// through the real icon-font mechanism and painted beside the label with the
// recipe icon gap.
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
	p := k.design.Palette
	debugRoot := componentDebugName(k, "tabs", props.DebugName)
	size := normalizeSize(props.Size)
	metrics := k.design.Metrics.Tabs
	spec := metrics.For(size)
	recipe := k.design.TabRecipe(size)

	rootStyle := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		Gap(metrics.ContentGap).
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
	setElementDebugName(root, debugRoot)
	strip := wenyi.NewRow(root, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignStart).
		Gap(metrics.StripGap).
		FlexShrink(0))
	setElementDebugName(strip, debugChildName(debugRoot, "strip"))

	count := len(props.Tabs)
	selected := props.Selected
	if selected < 0 || selected >= count {
		selected = 0
	}
	bindings := make([]*tabBinding, 0, count)

	for i := range props.Tabs {
		item := props.Tabs[i]
		tabRoot := debugChildName(debugRoot, fmt.Sprintf("tab[%d]", i))
		tabCol := wenyi.NewColumn(strip, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			FlexShrink(0))
		setElementDebugName(tabCol, tabRoot)
		label := item.Label
		resolved := resolvedIcon{}
		hasIcon := item.Icon != ""
		if hasIcon {
			resolved = k.resolveIconVariant(item.Icon, IconVariantRegular, fonts)
		}
		composed := hasIcon && (label != "" || resolved.UseVector)
		nativeLabel := label
		if hasIcon {
			if composed {
				nativeLabel = ""
			} else {
				nativeLabel = resolved.Text
			}
		}
		padLeft := recipe.PaddingLeft
		iconStyle := func(role TextRole, color wenyi.Color) wenyi.TextStyle {
			return wenyi.NewTextStyle().
				Font(resolved.Font).
				Size(spec.IconSize).
				LineHeight(Typography(role).LineHeight).
				Color(color)
		}
		initialRole := spec.Role
		if i == selected {
			initialRole = spec.SelectedRole
		}
		initialColor := tabLabelColor(p, i == selected, false, false)
		btnStyle := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Height(recipe.Height).
			PaddingTRBL(recipe.PaddingTop, recipe.PaddingRight, recipe.PaddingBottom, padLeft).
			Background(recipe.States.Rest.Background).
			BorderWidth(recipe.BorderWidth).
			BorderColor(recipe.States.Rest.Border).
			Radius(recipe.Radius).
			FlexShrink(0).
			Cursor(wenyi.CursorHand)
		ts := roleStyle(initialRole, initialColor, fonts)
		nativeTS := ts
		if hasIcon && !composed {
			nativeTS = iconStyle(initialRole, initialColor)
		}
		btn := wenyi.NewButton(tabCol, nativeLabel, btnStyle, nativeTS)
		btnRoot := debugChildName(tabRoot, "button")
		setElementDebugName(btn, btnRoot)
		_ = btn.SetTextStyle(nativeTS)
		_ = btn.SetHoverStyle(btnStyle)
		_ = btn.SetPressedStyle(btnStyle)
		_ = btn.SetStateStyle(wenyi.StateFocus, btnStyle.BorderColor(recipe.States.Focus.Border))
		attachWinUIFocusRing(btn, recipe.States.Focus.Border, p.StrokeFocus1,
			recipe.Radius, -(padLeft + recipe.BorderWidth), -(recipe.PaddingTop + recipe.BorderWidth), btnRoot)
		var labelEl, iconEl *wenyi.Element
		var iconNode *iconElement
		if composed {
			content := wenyi.NewRow(btn, wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyCenter).
				Gap(spec.IconGap).
				FlexShrink(0))
			setElementDebugName(content, debugChildName(tabRoot, "content"))
			if hasIcon {
				if resolved.UseVector {
					iconNode = k.newIconElement(content, item.Icon, IconVariantRegular, spec.IconSize, Typography(initialRole).LineHeight, initialColor,
						wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0), fonts, debugChildName(tabRoot, "icon"))
				} else {
					iconEl = wenyi.NewText(content, resolved.Text,
						wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
						iconStyle(initialRole, initialColor))
					setElementDebugName(iconEl, debugChildName(tabRoot, "icon"))
				}
			}
			if label != "" {
				labelEl = wenyi.NewText(content, label,
					wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
					ts)
				setElementDebugName(labelEl, debugChildName(tabRoot, "label"))
			}
		}
		underline := wenyi.NewContainer(tabCol, wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Height(spec.UnderlineHeight).
			MarginTRBL(0, spec.UnderlineInset, 0, spec.UnderlineInset).
			Background(clearStroke).
			Radius(RadiusCircular).
			FlexShrink(0))
		setElementDebugName(underline, debugChildName(tabRoot, "underline"))
		b := &tabBinding{
			button: btn, underline: underline, labelEl: labelEl, iconEl: iconEl,
			iconNode: iconNode, icon: item.Icon, nativeIcon: hasIcon && !composed,
			label: label, selected: i == selected, content: item.Content,
		}
		bindings = append(bindings, b)
	}

	refreshTab := func(b *tabBinding) {
		role := spec.Role
		if b.selected {
			role = spec.SelectedRole
		}
		color := tabLabelColor(p, b.selected, b.hover, b.pressed)
		labelStyle := roleStyle(role, color, fonts)
		if b.iconNode != nil {
			b.iconNode.SetColor(color)
		}
		if b.iconEl != nil {
			_ = b.iconEl.SetTextStyle(wenyi.NewTextStyle().
				Font(k.resolveIcon(b.icon, fonts).Font).
				Size(spec.IconSize).
				LineHeight(Typography(role).LineHeight).
				Color(color))
			_ = b.iconEl.SetText(k.resolveIcon(b.icon, fonts).Text)
		}
		if b.nativeIcon {
			resolved := k.resolveIcon(b.icon, fonts)
			_ = b.button.SetTextStyle(wenyi.NewTextStyle().
				Font(resolved.Font).
				Size(spec.IconSize).
				LineHeight(Typography(role).LineHeight).
				Color(color))
		} else {
			_ = b.button.SetTextStyle(labelStyle)
		}
		if b.labelEl != nil {
			_ = b.labelEl.SetTextStyle(labelStyle)
		}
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
			Height(spec.UnderlineHeight).
			MarginTRBL(0, spec.UnderlineInset, 0, spec.UnderlineInset).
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
		setElementDebugName(panel, debugChildName(debugRoot, fmt.Sprintf("panel[%d]", index)))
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
