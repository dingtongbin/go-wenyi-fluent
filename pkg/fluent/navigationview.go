// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// NavigationViewItem describes one navigation row in a NavigationView group.
// Disabled rows cannot be selected or focused. Icon is an optional leading
// Fluent icon name; Label is shown in expanded mode and remains the accessible
// name in compact icon-only mode (A11yName overrides it).
type NavigationViewItem struct {
	ID       string
	Label    string
	A11yName string
	Icon     string
	Disabled bool
}

// NavigationViewGroup describes one titled group of navigation rows.
type NavigationViewGroup struct {
	Title string
	Items []NavigationViewItem
}

// NavigationViewProps configures k.NavigationView and the registered
// "<namespace>.navigationview" factory.
type NavigationViewProps struct {
	Groups           []NavigationViewGroup
	Items            []NavigationViewItem
	Selected         int
	SelectedID       string
	Expanded         bool
	expandedSet      bool
	Adaptive         bool
	adaptiveSet      bool
	Breakpoint       float32
	Title            string
	Label            string
	Header           func(actions *wenyi.Element)
	Footer           func(footer *wenyi.Element)
	Content          func(content *wenyi.Element)
	OnSelect         func(index int)
	OnExpandedChange func(expanded bool)
	OnReady          func(*NavigationViewController)
	DebugName        string
}

// NavigationViewOption configures k.NavigationView.
type NavigationViewOption interface{ applyNavigationView(*NavigationViewProps) }

// NavigationViewController exposes programmatic selection and pane state
// control over a NavigationView.
type NavigationViewController struct {
	selectedFn    func() int
	setSelectedFn func(int)
	expandedFn    func() bool
	setExpandedFn func(bool)
	toggleFn      func()
	refreshFn     func()
	itemCountFn   func() int
}

// SelectedIndex returns the selected flattened item index, or -1 when none.
func (c *NavigationViewController) SelectedIndex() int {
	if c == nil || c.selectedFn == nil {
		return -1
	}
	return c.selectedFn()
}

// SetSelected updates the selected item without invoking OnSelect.
func (c *NavigationViewController) SetSelected(index int) {
	if c != nil && c.setSelectedFn != nil {
		c.setSelectedFn(index)
	}
}

// Expanded reports whether the pane is currently expanded.
func (c *NavigationViewController) Expanded() bool {
	if c == nil || c.expandedFn == nil {
		return false
	}
	return c.expandedFn()
}

// SetExpanded expands or collapses the pane. While below the adaptive
// breakpoint the manual choice overrides automatic collapse until the pane
// returns to the expanded policy width or an explicit toggle changes it.
func (c *NavigationViewController) SetExpanded(expanded bool) {
	if c != nil && c.setExpandedFn != nil {
		c.setExpandedFn(expanded)
	}
}

// Toggle flips the pane expanded state.
func (c *NavigationViewController) Toggle() {
	if c != nil && c.toggleFn != nil {
		c.toggleFn()
	}
}

// Refresh recomputes adaptive collapse and pane width from the current viewport
// (call after a programmatic window resize).
func (c *NavigationViewController) Refresh() {
	if c != nil && c.refreshFn != nil {
		c.refreshFn()
	}
}

// ItemCount returns the flattened item count across all groups.
func (c *NavigationViewController) ItemCount() int {
	if c == nil || c.itemCountFn == nil {
		return 0
	}
	return c.itemCountFn()
}

type navigationViewGroupsOption []NavigationViewGroup

func cloneNavigationViewItem(item NavigationViewItem) NavigationViewItem {
	return item
}

func cloneNavigationViewItems(items []NavigationViewItem) []NavigationViewItem {
	if len(items) == 0 {
		return nil
	}
	out := make([]NavigationViewItem, len(items))
	for i := range items {
		out[i] = cloneNavigationViewItem(items[i])
	}
	return out
}

func cloneNavigationViewGroups(groups []NavigationViewGroup) []NavigationViewGroup {
	if len(groups) == 0 {
		return nil
	}
	out := make([]NavigationViewGroup, len(groups))
	for i := range groups {
		out[i] = NavigationViewGroup{Title: groups[i].Title, Items: cloneNavigationViewItems(groups[i].Items)}
	}
	return out
}

func (o navigationViewGroupsOption) applyNavigationView(p *NavigationViewProps) {
	p.Groups = cloneNavigationViewGroups([]NavigationViewGroup(o))
}

// NavigationViewGroups seeds the grouped navigation items.
func NavigationViewGroups(groups ...NavigationViewGroup) navigationViewGroupsOption {
	return navigationViewGroupsOption(cloneNavigationViewGroups(groups))
}

type navigationViewItemsOption []NavigationViewItem

func (o navigationViewItemsOption) applyNavigationView(p *NavigationViewProps) {
	p.Items = cloneNavigationViewItems([]NavigationViewItem(o))
}

// NavigationViewItems seeds one untitled group of navigation items.
func NavigationViewItems(items ...NavigationViewItem) navigationViewItemsOption {
	return navigationViewItemsOption(cloneNavigationViewItems(items))
}

type navigationViewSelectedOption int

func (o navigationViewSelectedOption) applyNavigationView(p *NavigationViewProps) {
	p.Selected = int(o)
}

// NavigationViewSelected sets the selected flattened item index (default 0;
// -1 selects none).
func NavigationViewSelected(index int) navigationViewSelectedOption {
	return navigationViewSelectedOption(index)
}

type navigationViewSelectedIDOption string

func (o navigationViewSelectedIDOption) applyNavigationView(p *NavigationViewProps) {
	p.SelectedID = string(o)
}

// NavigationViewSelectedID selects the item with the matching ID when present.
func NavigationViewSelectedID(id string) navigationViewSelectedIDOption {
	return navigationViewSelectedIDOption(id)
}

type navigationViewExpandedOption bool

func (o navigationViewExpandedOption) applyNavigationView(p *NavigationViewProps) {
	p.Expanded = bool(o)
	p.expandedSet = true
}

// NavigationViewExpanded sets the preferred expanded state (default true).
func NavigationViewExpanded(expanded bool) navigationViewExpandedOption {
	return navigationViewExpandedOption(expanded)
}

type navigationViewAdaptiveOption bool

func (o navigationViewAdaptiveOption) applyNavigationView(p *NavigationViewProps) {
	p.Adaptive = bool(o)
	p.adaptiveSet = true
}

// NavigationViewAdaptive enables automatic icon-only collapse when the viewport
// width is below Breakpoint (default true).
func NavigationViewAdaptive(v bool) navigationViewAdaptiveOption {
	return navigationViewAdaptiveOption(v)
}

type navigationViewBreakpointOption float32

func (o navigationViewBreakpointOption) applyNavigationView(p *NavigationViewProps) {
	p.Breakpoint = float32(o)
}

// NavigationViewBreakpoint overrides the adaptive collapse width (default 640).
func NavigationViewBreakpoint(px float32) navigationViewBreakpointOption {
	return navigationViewBreakpointOption(px)
}

type navigationViewTitleOption string

func (o navigationViewTitleOption) applyNavigationView(p *NavigationViewProps) {
	p.Title = string(o)
}

// NavigationViewTitle sets the pane header title text.
func NavigationViewTitle(title string) navigationViewTitleOption {
	return navigationViewTitleOption(title)
}

type navigationViewLabelOption string

func (o navigationViewLabelOption) applyNavigationView(p *NavigationViewProps) {
	p.Label = string(o)
}

// NavigationViewLabel sets the accessible Group/List name ("Navigation").
func NavigationViewLabel(label string) navigationViewLabelOption {
	return navigationViewLabelOption(label)
}

type navigationViewHeaderOption struct{ fn func(*wenyi.Element) }

func (o navigationViewHeaderOption) applyNavigationView(p *NavigationViewProps) {
	p.Header = o.fn
}

// NavigationViewHeader builds header actions beside the pane title (hidden in
// compact icon-only mode).
func NavigationViewHeader(fn func(actions *wenyi.Element)) navigationViewHeaderOption {
	return navigationViewHeaderOption{fn: fn}
}

type navigationViewFooterOption struct{ fn func(*wenyi.Element) }

func (o navigationViewFooterOption) applyNavigationView(p *NavigationViewProps) {
	p.Footer = o.fn
}

// NavigationViewFooter builds footer actions at the bottom of the pane.
func NavigationViewFooter(fn func(footer *wenyi.Element)) navigationViewFooterOption {
	return navigationViewFooterOption{fn: fn}
}

type navigationViewContentOption struct{ fn func(*wenyi.Element) }

func (o navigationViewContentOption) applyNavigationView(p *NavigationViewProps) {
	p.Content = o.fn
}

// NavigationViewContent builds arbitrary content in the pane's content region.
func NavigationViewContent(fn func(content *wenyi.Element)) navigationViewContentOption {
	return navigationViewContentOption{fn: fn}
}

type navigationViewSelectOption struct{ fn func(int) }

func (o navigationViewSelectOption) applyNavigationView(p *NavigationViewProps) {
	p.OnSelect = o.fn
}

// NavigationViewOnSelect registers the selection callback with the flattened
// item index.
func NavigationViewOnSelect(fn func(index int)) navigationViewSelectOption {
	return navigationViewSelectOption{fn: fn}
}

type navigationViewExpandedChangeOption struct{ fn func(bool) }

func (o navigationViewExpandedChangeOption) applyNavigationView(p *NavigationViewProps) {
	p.OnExpandedChange = o.fn
}

// NavigationViewOnExpandedChange registers a callback when the pane expands or
// collapses.
func NavigationViewOnExpandedChange(fn func(bool)) navigationViewExpandedChangeOption {
	return navigationViewExpandedChangeOption{fn: fn}
}

type navigationViewControlOption struct {
	fn func(*NavigationViewController)
}

func (o navigationViewControlOption) applyNavigationView(p *NavigationViewProps) {
	p.OnReady = o.fn
}

// NavigationViewControl receives a controller for selection/collapse/refresh.
func NavigationViewControl(fn func(*NavigationViewController)) navigationViewControlOption {
	return navigationViewControlOption{fn: fn}
}

var (
	_ NavigationViewOption = NavigationViewGroups()
	_ NavigationViewOption = NavigationViewItems()
	_ NavigationViewOption = NavigationViewSelected(0)
	_ NavigationViewOption = NavigationViewSelectedID("")
	_ NavigationViewOption = NavigationViewExpanded(true)
	_ NavigationViewOption = NavigationViewAdaptive(true)
	_ NavigationViewOption = NavigationViewBreakpoint(0)
	_ NavigationViewOption = NavigationViewTitle("")
	_ NavigationViewOption = NavigationViewLabel("")
	_ NavigationViewOption = NavigationViewHeader(nil)
	_ NavigationViewOption = NavigationViewFooter(nil)
	_ NavigationViewOption = NavigationViewContent(nil)
	_ NavigationViewOption = NavigationViewOnSelect(nil)
	_ NavigationViewOption = NavigationViewOnExpandedChange(nil)
	_ NavigationViewOption = NavigationViewControl(nil)
	_ NavigationViewOption = debugNameOption("")
)

type navigationViewVisual struct {
	item       NavigationViewItem
	groupIndex int
	btn        *wenyi.Element
	content    *wenyi.Element
	indicator  *wenyi.Element
	icon       *iconElement
	label      *wenyi.Element
	hover      bool
	pressed    bool
}

func navigationViewViewportWidth(root *wenyi.Element) float32 {
	if root == nil || !root.Valid() {
		return 0
	}
	if parent, ok, err := root.Parent(); err == nil && ok && parent != nil && parent.Valid() {
		if rect, err := parent.Layout(); err == nil && rect.W > 0 {
			return rect.W
		}
	}
	if rect, err := root.Layout(); err == nil && rect.W > 0 {
		return rect.W
	}
	rootEl := findSceneRoot(root)
	if rootEl == nil || !rootEl.Valid() {
		return 0
	}
	if rect, err := rootEl.Layout(); err == nil && rect.W > 0 {
		return rect.W
	}
	app := root.App()
	if app == nil {
		return 0
	}
	for _, win := range app.Windows() {
		if win == nil {
			continue
		}
		wr := win.Root()
		if wr == nil || !wr.Valid() || wr.Handle() != rootEl.Handle() {
			continue
		}
		if info, err := win.ScaleInfo(); err == nil && info.LayoutWidth > 0 {
			return float32(info.LayoutWidth)
		}
	}
	return 0
}

// NavigationView builds a Fluent left navigation pane with grouped items,
// leading icons and a brand selection indicator, title/header actions/footer
// slots, a scrolling item ScrollArea, adaptive expand/collapse (compact
// icon-only mode below the breakpoint without clipping labels), roving Up/Down/
// Home/End keyboard focus with selection, List/ListItem/Selected a11y state,
// controller selection/expanded/refresh methods, arbitrary content hosting and
// compact density metrics.
func (k *Kit) NavigationView(parent *wenyi.Element, opts ...NavigationViewOption) *wenyi.Element {
	props := NavigationViewProps{
		Label:    "Navigation",
		Expanded: true,
		Adaptive: true,
		Selected: 0,
	}
	for _, opt := range opts {
		if opt != nil {
			opt.applyNavigationView(&props)
		}
	}
	return k.buildNavigationView(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildNavigationView(parent *wenyi.Element, props NavigationViewProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "navigationview", props.DebugName)
	metrics := k.design.Metrics.NavigationView
	if metrics.PaneWidth <= 0 {
		metrics.PaneWidth = 280
	}
	if metrics.CompactWidth <= 0 {
		metrics.CompactWidth = 48
	}
	if metrics.ItemHeight <= 0 {
		metrics.ItemHeight = 36
	}
	if metrics.ItemRadius <= 0 {
		metrics.ItemRadius = RadiusMedium
	}
	if metrics.ItemPaddingH < 0 {
		metrics.ItemPaddingH = 0
	}
	if metrics.IconSize <= 0 {
		metrics.IconSize = 16
	}
	if metrics.IconGap < 0 {
		metrics.IconGap = 0
	}
	if metrics.PanePadding < 0 {
		metrics.PanePadding = 0
	}
	if metrics.HeaderHeight <= 0 {
		metrics.HeaderHeight = 40
	}
	if metrics.GroupHeaderHeight <= 0 {
		metrics.GroupHeaderHeight = 28
	}
	if metrics.IndicatorWidth <= 0 {
		metrics.IndicatorWidth = 3
	}
	if metrics.ToggleSize <= 0 {
		metrics.ToggleSize = 32
	}
	if metrics.Breakpoint <= 0 {
		metrics.Breakpoint = 640
	}
	label := props.Label
	if label == "" {
		label = "Navigation"
	}
	title := props.Title
	breakpoint := props.Breakpoint
	if breakpoint <= 0 {
		breakpoint = metrics.Breakpoint
	}
	expanded := true
	if props.expandedSet {
		expanded = props.Expanded
	}
	adaptive := true
	if props.adaptiveSet {
		adaptive = props.Adaptive
	}

	groups := cloneNavigationViewGroups(props.Groups)
	if len(props.Items) > 0 {
		groups = append(groups, NavigationViewGroup{Items: cloneNavigationViewItems(props.Items)})
	}
	var flat []NavigationViewItem
	for _, g := range groups {
		flat = append(flat, g.Items...)
	}
	selected := props.Selected
	if props.SelectedID != "" {
		for i := range flat {
			if flat[i].ID == props.SelectedID {
				selected = i
				break
			}
		}
	}
	if len(flat) == 0 {
		selected = -1
	} else if selected < -1 || selected >= len(flat) || (selected >= 0 && flat[selected].Disabled) {
		selected = -1
	}

	root := wenyi.NewRow(parent, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignStretch).
		JustifyContent(wenyi.JustifyStart).
		WidthPercent(100).
		HeightPercent(100).
		FlexShrink(0))
	setElementDebugName(root, debugRoot)
	_ = root.SetA11y(wenyi.A11yRoleGroup, label, "")

	pane := wenyi.NewColumn(root, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		Width(metrics.PaneWidth).
		HeightPercent(100).
		Background(p.Background2).
		BorderWidthTRBL(0, StrokeThin, 0, 0).
		BorderColor(p.Stroke2).
		FlexShrink(0))
	setElementDebugName(pane, debugRoot+".pane")

	header := wenyi.NewRow(pane, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyStart).
		WidthPercent(100).
		MinHeight(metrics.HeaderHeight).
		PaddingTRBL(0, metrics.PanePadding, 0, metrics.PanePadding).
		Gap(SpacingXS).
		FlexShrink(0))
	setElementDebugName(header, debugRoot+".pane.header")

	// Toggle button with open/close icons toggled by pane state.
	toggleDebug := debugRoot + ".pane.toggle"
	toggleGeom := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyCenter).
		Gap(0).
		Width(metrics.ToggleSize).Height(metrics.ToggleSize).
		Padding(0).
		Background(clearFill).
		BorderWidth(1).
		BorderColor(clearStroke).
		Radius(metrics.ItemRadius).
		FlexShrink(0).
		Cursor(wenyi.CursorHand)
	toggleTS := roleStyle(Body1, p.Foreground1, fonts)
	toggle := wenyi.NewButton(header, "", toggleGeom, toggleTS)
	setElementDebugName(toggle, toggleDebug)
	_ = toggle.SetTextStyle(toggleTS)
	_ = toggle.SetHoverStyle(toggleGeom.Background(p.SubtleBackgroundHover))
	_ = toggle.SetPressedStyle(toggleGeom.Background(p.SubtleBackgroundPressed))
	_ = toggle.SetStateStyle(wenyi.StateFocus, toggleGeom.BorderColor(p.StrokeFocus2))
	_ = toggle.SetDisabledStyle(toggleGeom.Background(clearFill))
	attachWinUIFocusRing(toggle, p.StrokeFocus2, p.StrokeFocus1, metrics.ItemRadius, -1, -1, toggleDebug)
	toggleContent := wenyi.NewRow(toggle, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyCenter).
		FlexShrink(0))
	setElementDebugName(toggleContent, toggleDebug+".content")
	lineHeight := Typography(Body1).LineHeight
	iconOpen := k.newIconElement(toggleContent, IconOpenPane, IconVariantRegular, metrics.IconSize, lineHeight,
		p.Foreground1, wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
		fonts, toggleDebug+".open")
	iconClose := k.newIconElement(toggleContent, IconClosePane, IconVariantRegular, metrics.IconSize, lineHeight,
		p.Foreground1, wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
		fonts, toggleDebug+".close")

	var titleEl *wenyi.Element
	if title != "" {
		titleEl = wenyi.NewText(header, title,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexGrow(1).FlexShrink(1),
			roleStyle(Subtitle2, p.Foreground1, fonts))
		setElementDebugName(titleEl, debugRoot+".pane.title")
	}
	var headerActions *wenyi.Element
	if props.Header != nil {
		headerActions = wenyi.NewRow(header, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyEnd).
			Gap(SpacingXS).
			FlexShrink(0))
		setElementDebugName(headerActions, debugRoot+".pane.header-actions")
		props.Header(headerActions)
	}

	itemsScroll := wenyi.NewScrollArea(pane, 0, true, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		WidthPercent(100).
		FlexGrow(1).
		FlexShrink(1))
	setElementDebugName(itemsScroll, debugRoot+".pane.scroll")
	_ = applyScrollbarStyle(itemsScroll, k.scrollbarSpec(), true)
	itemsCol := wenyi.NewColumn(itemsScroll, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).
		Padding(metrics.PanePadding).
		FlexShrink(0))
	setElementDebugName(itemsCol, debugRoot+".pane.items")
	listLabel := label
	if title != "" {
		listLabel = title
	}
	_ = itemsCol.SetA11y(wenyi.A11yRoleList, listLabel, "")

	if props.Footer != nil {
		footer := wenyi.NewColumn(pane, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			WidthPercent(100).
			Padding(metrics.PanePadding).
			Gap(SpacingXXS).
			BorderWidthTRBL(StrokeThin, 0, 0, 0).
			BorderColor(p.Stroke2).
			FlexShrink(0))
		setElementDebugName(footer, debugRoot+".pane.footer")
		props.Footer(footer)
	}

	content := wenyi.NewColumn(root, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		FlexGrow(1).
		FlexShrink(1).
		HeightPercent(100))
	setElementDebugName(content, debugRoot+".content")
	if props.Content != nil {
		props.Content(content)
	}

	visuals := make([]*navigationViewVisual, len(flat))
	groupHeaders := make([]*wenyi.Element, len(groups))
	activeFocus := -1
	currentExpanded := expanded
	autoCollapsed := false
	manualExpanded := false
	lastPolicyWidth := float32(0)

	var (
		updateFocusable   func()
		updateItemVisual  func(int)
		updateAllItems    func()
		applyPaneState    func(notify bool)
		selectItem        func(int, bool)
		ensureActiveFocus func()
	)

	ensureActiveFocus = func() {
		if activeFocus >= 0 && activeFocus < len(flat) && !flat[activeFocus].Disabled {
			return
		}
		activeFocus = -1
		if selected >= 0 && selected < len(flat) && !flat[selected].Disabled {
			activeFocus = selected
			return
		}
		for i := range flat {
			if !flat[i].Disabled {
				activeFocus = i
				return
			}
		}
	}

	updateFocusable = func() {
		ensureActiveFocus()
		for i, vis := range visuals {
			if vis == nil || vis.btn == nil || !vis.btn.Valid() {
				continue
			}
			_ = vis.btn.SetFocusable(i == activeFocus && !flat[i].Disabled)
		}
	}

	updateItemVisual = func(index int) {
		if index < 0 || index >= len(visuals) || visuals[index] == nil {
			return
		}
		vis := visuals[index]
		item := vis.item
		isSelected := index == selected
		enabled := !item.Disabled
		paddingH := metrics.ItemPaddingH
		justify := wenyi.JustifyStart
		gap := metrics.IconGap
		if !currentExpanded {
			paddingH = 0
			justify = wenyi.JustifyCenter
			gap = 0
		}
		restBg := clearFill
		if isSelected {
			restBg = p.SubtleBackgroundSelected
		}
		hoverBg := p.SubtleBackgroundHover
		if isSelected {
			hoverBg = p.SubtleBackgroundSelected
		}
		pressedBg := p.SubtleBackgroundPressed
		if isSelected {
			pressedBg = p.SubtleBackgroundSelected
		}
		cursor := wenyi.CursorHand
		if !enabled {
			cursor = wenyi.CursorArrow
		}
		rowStyle := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(justify).
			WidthPercent(100).
			Height(metrics.ItemHeight).
			PaddingTRBL(0, paddingH, 0, paddingH).
			BorderWidth(1).
			BorderColor(clearStroke).
			Radius(metrics.ItemRadius).
			FlexShrink(0).
			Cursor(cursor)
		_ = vis.btn.SetStyle(rowStyle.Background(restBg))
		_ = vis.btn.SetHoverStyle(rowStyle.Background(hoverBg))
		_ = vis.btn.SetPressedStyle(rowStyle.Background(pressedBg))
		_ = vis.btn.SetStateStyle(wenyi.StateFocus, rowStyle.Background(restBg).BorderColor(p.StrokeFocus2))
		_ = vis.btn.SetDisabledStyle(rowStyle.Background(clearFill))
		_ = vis.content.SetStyle(wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(justify).
			Gap(gap).
			FlexGrow(1).
			FlexShrink(1))
		fg := p.Foreground1
		if !enabled {
			fg = p.ForegroundDisabled
		} else {
			switch {
			case vis.pressed:
				fg = p.Foreground1Pressed
			case vis.hover:
				fg = p.Foreground1Hover
			}
		}
		if vis.icon != nil {
			vis.icon.SetColor(fg)
		}
		if vis.label != nil {
			_ = vis.label.SetVisible(currentExpanded)
			_ = vis.label.SetTextStyle(roleStyle(Body1, fg, fonts))
		}
		if vis.indicator != nil {
			_ = vis.indicator.SetVisible(isSelected)
		}
		name := item.A11yName
		if name == "" {
			name = item.Label
		}
		if name == "" {
			name = "Navigation item"
		}
		_ = vis.btn.SetA11y(wenyi.A11yRoleListItem, name, "")
		flags := uint32(0)
		if isSelected {
			flags |= wenyi.A11yFlagSelected
		}
		if item.Disabled {
			flags |= wenyi.A11yFlagDisabled
		}
		setButtonA11yFlags(vis.btn, flags, wenyi.A11yFlagSelected|wenyi.A11yFlagDisabled)
		value := 0.0
		if isSelected {
			value = 1
		}
		_ = vis.btn.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yValueNow: wenyi.FloatValue(value),
		})
	}

	updateAllItems = func() {
		for i := range visuals {
			updateItemVisual(i)
		}
	}

	applyPaneState = func(notify bool) {
		width := navigationViewViewportWidth(root)
		if adaptive && width > 0 {
			// A manual expansion overrides adaptive collapse while the pane
			// remains below the breakpoint. Returning to the expanded policy
			// width (or an explicit toggle) ends the override so later narrow
			// layouts auto-collapse again.
			if manualExpanded && width >= breakpoint && lastPolicyWidth > 0 && lastPolicyWidth < breakpoint {
				manualExpanded = false
				autoCollapsed = false
			}
			lastPolicyWidth = width
			if width < breakpoint && !manualExpanded && currentExpanded {
				currentExpanded = false
				autoCollapsed = true
			} else if width >= breakpoint && autoCollapsed && !manualExpanded && !currentExpanded {
				currentExpanded = true
				autoCollapsed = false
			}
		}
		changed := currentExpanded != expanded
		expanded = currentExpanded
		paneWidth := metrics.CompactWidth
		if expanded {
			paneWidth = metrics.PaneWidth
			if width > 0 && paneWidth > width {
				paneWidth = width
			}
		}
		if paneWidth < 0 {
			paneWidth = 0
		}
		_ = pane.SetStyle(wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			Width(paneWidth).
			HeightPercent(100).
			Background(p.Background2).
			BorderWidthTRBL(0, StrokeThin, 0, 0).
			BorderColor(p.Stroke2).
			FlexShrink(0))
		if titleEl != nil && titleEl.Valid() {
			_ = titleEl.SetVisible(expanded)
		}
		if headerActions != nil && headerActions.Valid() {
			_ = headerActions.SetVisible(expanded)
		}
		for _, gh := range groupHeaders {
			if gh != nil && gh.Valid() {
				_ = gh.SetVisible(expanded)
			}
		}
		if expanded {
			_ = iconOpen.Element().SetVisible(false)
			_ = iconClose.Element().SetVisible(true)
			_ = toggle.SetA11y(wenyi.A11yRoleButton, "Collapse navigation pane", "")
			setButtonA11yFlags(toggle, wenyi.A11yFlagExpanded, 0)
		} else {
			_ = iconOpen.Element().SetVisible(true)
			_ = iconClose.Element().SetVisible(false)
			_ = toggle.SetA11y(wenyi.A11yRoleButton, "Expand navigation pane", "")
			setButtonA11yFlags(toggle, 0, wenyi.A11yFlagExpanded)
		}
		updateAllItems()
		updateFocusable()
		if notify && changed && props.OnExpandedChange != nil {
			props.OnExpandedChange(expanded)
		}
	}

	selectItem = func(index int, notify bool) {
		if index < 0 || index >= len(flat) || flat[index].Disabled {
			return
		}
		if index == selected {
			updateFocusable()
			return
		}
		selected = index
		activeFocus = index
		updateAllItems()
		updateFocusable()
		if notify && props.OnSelect != nil {
			props.OnSelect(index)
		}
	}

	nextEnabled := func(from, direction int) int {
		for i := from + direction; i >= 0 && i < len(flat); i += direction {
			if !flat[i].Disabled {
				return i
			}
		}
		return -1
	}
	firstEnabled := func() int {
		for i := range flat {
			if !flat[i].Disabled {
				return i
			}
		}
		return -1
	}
	lastEnabled := func() int {
		for i := len(flat) - 1; i >= 0; i-- {
			if !flat[i].Disabled {
				return i
			}
		}
		return -1
	}
	moveFocusSelect := func(target int) {
		if target < 0 || target >= len(flat) || flat[target].Disabled {
			return
		}
		selectItem(target, true)
		activeFocus = target
		updateFocusable()
		if visuals[target] != nil && visuals[target].btn != nil && visuals[target].btn.Valid() {
			_ = visuals[target].btn.Focus()
		}
	}

	flatIndex := 0
	for gi, group := range groups {
		if group.Title != "" {
			gh := wenyi.NewRow(itemsCol, wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				WidthPercent(100).
				Height(metrics.GroupHeaderHeight).
				PaddingTRBL(0, metrics.ItemPaddingH, 0, metrics.ItemPaddingH).
				FlexShrink(0))
			setElementDebugName(gh, debugRoot+".group["+itoa(gi)+"].title")
			gl := wenyi.NewText(gh, group.Title,
				wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
				roleStyle(Caption1Strong, p.Foreground2, fonts))
			setElementDebugName(gl, debugRoot+".group["+itoa(gi)+"].title.label")
			groupHeaders[gi] = gh
		}
		for _, item := range group.Items {
			idx := flatIndex
			flatIndex++
			itemDebug := debugRoot + ".item[" + itoa(idx) + "]"
			rowGeom := wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyStart).
				Gap(0).
				WidthPercent(100).
				Height(metrics.ItemHeight).
				PaddingTRBL(0, metrics.ItemPaddingH, 0, metrics.ItemPaddingH).
				Background(clearFill).
				BorderWidth(1).
				BorderColor(clearStroke).
				Radius(metrics.ItemRadius).
				FlexShrink(0)
			cursor := wenyi.CursorHand
			if item.Disabled {
				cursor = wenyi.CursorArrow
			}
			rowGeom = rowGeom.Cursor(cursor)
			ts := roleStyle(Body1, p.Foreground1, fonts)
			if item.Disabled {
				ts = roleStyle(Body1, p.ForegroundDisabled, fonts)
			}
			btn := wenyi.NewButton(itemsCol, "", rowGeom, ts)
			setElementDebugName(btn, itemDebug)
			_ = btn.SetTextStyle(ts)
			attachWinUIFocusRing(btn, p.StrokeFocus2, p.StrokeFocus1, metrics.ItemRadius,
				-(metrics.ItemPaddingH + 1), -1, itemDebug)
			if item.Disabled {
				_ = btn.SetEnabled(false)
			}
			indicatorH := metrics.ItemHeight - 16
			if indicatorH < 8 {
				indicatorH = 8
			}
			indicator := wenyi.NewContainer(btn, wenyi.NewStyle().
				Display(wenyi.DisplayBlock).
				Absolute().
				Left(metrics.IndicatorInset-(metrics.ItemPaddingH+1)).
				Top((metrics.ItemHeight-indicatorH)/2-1).
				Width(metrics.IndicatorWidth).Height(indicatorH).
				Background(p.BrandBackground).
				Radius(metrics.IndicatorWidth*0.5).
				ZIndex(1))
			setElementDebugName(indicator, itemDebug+".indicator")
			_ = indicator.SetVisible(false)
			navContent := wenyi.NewRow(btn, wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyStart).
				Gap(metrics.IconGap).
				FlexGrow(1).
				FlexShrink(1))
			setElementDebugName(navContent, itemDebug+".content")
			var icon *iconElement
			if item.Icon != "" {
				icon = k.newIconElement(navContent, item.Icon, IconVariantRegular, metrics.IconSize, lineHeight,
					p.Foreground1, wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
					fonts, itemDebug+".icon")
			}
			var labelEl *wenyi.Element
			if item.Label != "" {
				labelEl = wenyi.NewText(navContent, item.Label,
					wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(1),
					roleStyle(Body1, p.Foreground1, fonts))
				setElementDebugName(labelEl, itemDebug+".label")
			}
			vis := &navigationViewVisual{
				item:       item,
				groupIndex: gi,
				btn:        btn,
				content:    navContent,
				indicator:  indicator,
				icon:       icon,
				label:      labelEl,
			}
			visuals[idx] = vis
			_, _ = btn.OnHoverChange(func(v bool) {
				vis.hover = v
				updateItemVisual(idx)
			})
			_, _ = btn.OnPressedChange(func(v bool) {
				vis.pressed = v
				updateItemVisual(idx)
			})
			_, _ = btn.OnFocusChange(func(v bool) {
				if v {
					activeFocus = idx
					updateFocusable()
				}
			})
			_, _ = btn.OnActivate(func(wenyi.Event) {
				if item.Disabled {
					return
				}
				activeFocus = idx
				selectItem(idx, true)
			})
			_, _ = btn.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
				if isCapturePhase(ev) || item.Disabled {
					return
				}
				switch ev.Key {
				case 40: // Down
					if next := nextEnabled(idx, 1); next >= 0 {
						moveFocusSelect(next)
					}
				case 38: // Up
					if prev := nextEnabled(idx, -1); prev >= 0 {
						moveFocusSelect(prev)
					}
				case 36: // Home
					if first := firstEnabled(); first >= 0 {
						moveFocusSelect(first)
					}
				case 35: // End
					if last := lastEnabled(); last >= 0 {
						moveFocusSelect(last)
					}
				}
			})
		}
	}

	_, _ = toggle.OnActivate(func(wenyi.Event) {
		manualExpanded = true
		autoCollapsed = false
		currentExpanded = !currentExpanded
		applyPaneState(true)
	})
	_, _ = toggle.OnHoverChange(func(v bool) {
		if v {
			iconOpen.SetColor(p.Foreground1Hover)
			iconClose.SetColor(p.Foreground1Hover)
		} else {
			iconOpen.SetColor(p.Foreground1)
			iconClose.SetColor(p.Foreground1)
		}
	})
	_, _ = toggle.OnPressedChange(func(v bool) {
		if v {
			iconOpen.SetColor(p.Foreground1Pressed)
			iconClose.SetColor(p.Foreground1Pressed)
		} else {
			iconOpen.SetColor(p.Foreground1)
			iconClose.SetColor(p.Foreground1)
		}
	})

	if adaptive {
		width := navigationViewViewportWidth(root)
		if width > 0 && width < breakpoint && currentExpanded {
			currentExpanded = false
			autoCollapsed = true
		}
	}
	applyPaneState(false)

	if props.OnReady != nil {
		props.OnReady(&NavigationViewController{
			selectedFn: func() int { return selected },
			setSelectedFn: func(index int) {
				if index < -1 || index >= len(flat) || (index >= 0 && flat[index].Disabled) {
					return
				}
				selected = index
				if index >= 0 {
					activeFocus = index
				}
				updateAllItems()
				updateFocusable()
			},
			expandedFn: func() bool { return expanded },
			setExpandedFn: func(v bool) {
				manualExpanded = true
				autoCollapsed = false
				changed := currentExpanded != v
				currentExpanded = v
				applyPaneState(changed)
			},
			toggleFn: func() {
				manualExpanded = true
				autoCollapsed = false
				currentExpanded = !currentExpanded
				applyPaneState(true)
			},
			refreshFn:   func() { applyPaneState(true) },
			itemCountFn: func() int { return len(flat) },
		})
	}
	_, _ = root.OnLayoutChanged(func(wenyi.Rect) {
		applyPaneState(true)
	})
	return root
}
