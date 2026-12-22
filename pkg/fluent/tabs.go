// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"fmt"
	"math"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// TabItem describes one tab: its label, optional leading icon name/glyph,
// content builder invoked once with the tab's content panel column, and
// optional per-tab closable/close-label behavior.
type TabItem struct {
	Label      string
	Icon       string
	Content    func(panel *wenyi.Element)
	Closable   bool
	CloseLabel string
}

// TabsProps configures k.Tabs and the registered "<namespace>.tabs" factory.
// Closable makes every tab closable unless per-item Closable is used. OnClose
// receives close requests from close buttons, middle-clicks and Delete; when
// CloseRemovesTab is true the tab is also removed after the callback. Overflow
// collapses tabs that do not fit the explicit/available width into an anchored
// overflow Menu while keeping the selected tab visible.
type TabsProps struct {
	Tabs            []TabItem
	Selected        int
	Size            Size
	Width           float32
	MinWidth        float32
	Grow            bool
	Closable        bool
	OnClose         func(index int)
	CloseRemovesTab bool
	closeRemovesSet bool
	Overflow        bool
	overflowSet     bool
	OverflowLabel   string
	OnSelect        func(int)
	OnReady         func(*TabsController)
	// DebugName overrides the component root debug name.
	DebugName string
}

// TabsOption configures k.Tabs.
type TabsOption interface{ applyTabs(*TabsProps) }

// TabsController selects tabs, removes closable tabs and controls overflow
// width programmatically after creation.
type TabsController struct {
	selectFn        func(int)
	selectedFn      func() int
	countFn         func() int
	removeFn        func(int) bool
	widthFn         func() float32
	setWidthFn      func(float32)
	refreshFn       func()
	overflowCountFn func() int
	visibleCountFn  func() int
}

// Select activates the tab at index (clamped to the valid range) and updates
// the panels, underline and OnSelect callback.
func (c *TabsController) Select(index int) {
	if c == nil || c.selectFn == nil {
		return
	}
	c.selectFn(index)
}

// Selected returns the active tab index (0 when there are no tabs).
func (c *TabsController) Selected() int {
	if c == nil || c.selectedFn == nil {
		return 0
	}
	return c.selectedFn()
}

// Count returns the number of active tabs.
func (c *TabsController) Count() int {
	if c == nil || c.countFn == nil {
		return 0
	}
	return c.countFn()
}

// RemoveTab removes the active tab at index, destroys its tab elements and
// lazy panel, selects the nearest remaining tab (same index if available,
// otherwise the previous tab) and rebuilds the panel. It reports whether a tab
// was removed.
func (c *TabsController) RemoveTab(index int) bool {
	if c == nil || c.removeFn == nil {
		return false
	}
	return c.removeFn(index)
}

// Width returns the current explicit/overflow width (0 means automatic width).
func (c *TabsController) Width() float32 {
	if c == nil || c.widthFn == nil {
		return 0
	}
	return c.widthFn()
}

// SetWidth updates the explicit tab strip width and recomputes overflow. A
// non-positive width restores automatic width.
func (c *TabsController) SetWidth(width float32) {
	if c != nil && c.setWidthFn != nil {
		c.setWidthFn(width)
	}
}

// Refresh recomputes overflow visibility from the current width, parent width
// or viewport. Call after a programmatic window resize.
func (c *TabsController) Refresh() {
	if c != nil && c.refreshFn != nil {
		c.refreshFn()
	}
}

// OverflowCount returns the number of tabs currently collapsed into the
// overflow menu.
func (c *TabsController) OverflowCount() int {
	if c == nil || c.overflowCountFn == nil {
		return 0
	}
	return c.overflowCountFn()
}

// VisibleCount returns the number of tabs currently rendered in the strip
// (the overflow button is not counted).
func (c *TabsController) VisibleCount() int {
	if c == nil || c.visibleCountFn == nil {
		return 0
	}
	return c.visibleCountFn()
}

// ---- Tabs options ----

type tabsClosableOption bool

func (o tabsClosableOption) applyTabs(p *TabsProps) { p.Closable = bool(o) }

// TabsClosable enables or disables close buttons for every tab.
func TabsClosable(v bool) tabsClosableOption { return tabsClosableOption(v) }

type closableOption struct{}

func (o closableOption) applyTabs(p *TabsProps) { p.Closable = true }

// Closable enables close buttons for every tab (alias of TabsClosable(true)).
func Closable() closableOption { return closableOption{} }

type tabsOnCloseOption struct{ fn func(int) }

func (o tabsOnCloseOption) applyTabs(p *TabsProps) { p.OnClose = o.fn }

// OnTabClose registers the close-request callback with the tab index. Close
// buttons, middle-click and Delete request a close without activating the tab.
func OnTabClose(fn func(int)) tabsOnCloseOption { return tabsOnCloseOption{fn: fn} }

// TabsOnClose is an alias of OnTabClose.
func TabsOnClose(fn func(int)) tabsOnCloseOption { return tabsOnCloseOption{fn: fn} }

type tabsCloseRemovesOption bool

func (o tabsCloseRemovesOption) applyTabs(p *TabsProps) {
	p.CloseRemovesTab = bool(o)
	p.closeRemovesSet = true
}

// TabsCloseRemovesTab controls whether a close request removes the tab after
// OnClose runs (default false: emit close request only).
func TabsCloseRemovesTab(v bool) tabsCloseRemovesOption {
	return tabsCloseRemovesOption(v)
}

type tabsOverflowOption bool

func (o tabsOverflowOption) applyTabs(p *TabsProps) {
	p.Overflow = bool(o)
	p.overflowSet = true
}

// TabsOverflow enables or disables overflow collapse of tabs that do not fit
// (default true).
func TabsOverflow(v bool) tabsOverflowOption { return tabsOverflowOption(v) }

// TabsScrollable is an alias of TabsOverflow: narrow strips collapse excess
// tabs into an accessible overflow menu and reveal the selected tab.
func TabsScrollable(v bool) tabsOverflowOption { return tabsOverflowOption(v) }

type tabsOverflowLabelOption string

func (o tabsOverflowLabelOption) applyTabs(p *TabsProps) {
	p.OverflowLabel = string(o)
}

// TabsOverflowLabel sets the overflow button accessible name ("More tabs").
func TabsOverflowLabel(label string) tabsOverflowLabelOption {
	return tabsOverflowLabelOption(label)
}

var (
	_ TabsOption = TabsClosable(true)
	_ TabsOption = Closable()
	_ TabsOption = OnTabClose(nil)
	_ TabsOption = TabsOnClose(nil)
	_ TabsOption = TabsCloseRemovesTab(true)
	_ TabsOption = TabsOverflow(true)
	_ TabsOption = TabsScrollable(true)
	_ TabsOption = TabsOverflowLabel("")
)

type tabBinding struct {
	col            *wenyi.Element
	button         *wenyi.Element
	closeBtn       *wenyi.Element
	closeIcon      *iconElement
	underline      *wenyi.Element
	labelEl        *wenyi.Element
	iconEl         *wenyi.Element
	iconNode       *iconElement
	icon           string
	nativeIcon     bool
	label          string
	closable       bool
	closeLabel     string
	hover          bool
	pressed        bool
	selected       bool
	underlineReady bool
	content        func(panel *wenyi.Element)
	estWidth       float32
	hidden         bool
	active         bool
}

// tabLabelColor resolves tab label ink from the design palette for its
// selected/hover/pressed state.
func tabLabelColor(p Palette, selected, hover, pressed bool) wenyi.Color {
	if selected {
		return pickStateColor(true, pressed, hover, p.Foreground1, p.Foreground1Hover, p.Foreground1Pressed, p.ForegroundDisabled)
	}
	return pickStateColor(true, pressed, hover, p.Foreground2, p.Foreground2Hover, p.Foreground2Pressed, p.ForegroundDisabled)
}

func tabsAvailableWidth(root *wenyi.Element, explicit float32) float32 {
	if explicit > 0 {
		return explicit
	}
	return autoAvailableWidth(root)
}

func setTreeVisibleTrue(el *wenyi.Element) {
	if el == nil || !el.Valid() {
		return
	}
	_ = el.SetVisible(true)
	children, err := el.Children()
	if err != nil {
		return
	}
	for _, child := range children {
		setTreeVisibleTrue(child)
	}
}

// Tabs builds WinUI 3 / Fluent 2 underline tabs using native wenyi.Button
// elements for every tab (keyboard activation, focus and a11y) above a content
// panel. Tab heights, paddings, icon sizes, selected typography and underline
// geometry come from the Design TabsMetrics / TabRecipe. Icons are resolved
// through the real icon-font mechanism and painted beside the label with the
// recipe icon gap.
//
// Tabs supports optional close buttons (per item or global) with close-request
// callbacks without accidental activation, middle-click close, Delete-key close
// requests, roving Left/Right/Home/End selection/focus, Enter/Space activation,
// overflow collapse of tabs that do not fit the explicit/available width into
// an accessible overflow Menu while keeping the selected tab visible, and
// controller RemoveTab/SetWidth/Refresh control.
//
// The current core does not remove hidden nodes from layout, so inactive panel
// content is not retained in the tree: the selected TabItem.Content builder is
// invoked lazily when its tab becomes active and again if it is re-activated
// after switching away.
func (k *Kit) Tabs(parent *wenyi.Element, items []TabItem, opts ...TabsOption) *wenyi.Element {
	props := TabsProps{Tabs: items, Overflow: true}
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
	closeSize := metrics.CloseSize
	if closeSize <= 0 {
		closeSize = 20
	}
	overflowLabel := props.OverflowLabel
	if overflowLabel == "" {
		overflowLabel = "More tabs"
	}
	overflowEnabled := props.Overflow
	overflowWidth := recipe.Height

	rootBaseStyle := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		Gap(metrics.ContentGap).
		FlexShrink(0)
	if props.MinWidth > 0 {
		rootBaseStyle = rootBaseStyle.MinWidth(props.MinWidth)
	}
	if props.Grow {
		rootBaseStyle = rootBaseStyle.FlexGrow(1).FlexShrink(1)
	}
	root := wenyi.NewColumn(parent, rootBaseStyle)
	setElementDebugName(root, debugRoot)
	stripBaseStyle := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignStart).
		Gap(metrics.StripGap).
		FlexShrink(0)
	strip := wenyi.NewRow(root, stripBaseStyle)
	setElementDebugName(strip, debugChildName(debugRoot, "strip"))

	tabs := append([]TabItem(nil), props.Tabs...)
	bindings := make([]*tabBinding, 0, len(tabs))
	var (
		currentBinding  *tabBinding
		currentPanel    *wenyi.Element
		overflowButton  *wenyi.Element
		overflowIcon    *iconElement
		overflowMenu    *Menu
		overflowMap     []*tabBinding
		overflowShown   bool
		overflowExpand  bool
		overflowHover   bool
		overflowPress   bool
		overflowCount   int
		visibleCount    int
		currentWidth            = props.Width
		lastAutoAvail   float32 = -1
		requestClose    func(*tabBinding)
		moveSelection   func(int)
		selectBoundary  func(int)
		toggleOverflow  func()
		selectBinding   func(*tabBinding, bool)
		applyLayout     func(bool)
		updateFocusable func()
		removeTab       func(int) bool
		staleTabs       []*wenyi.Element
		cleanupStale    func()
		scheduleStale   func()
	)

	bindingIndex := func(target *tabBinding) int {
		if target == nil {
			return -1
		}
		for i, b := range bindings {
			if b == target {
				return i
			}
		}
		return -1
	}
	var clearDebugTree func(*wenyi.Element)
	clearDebugTree = func(el *wenyi.Element) {
		if el == nil || !el.Valid() {
			return
		}
		_ = el.SetDebugName("")
		children, err := el.Children()
		if err != nil {
			return
		}
		for _, child := range children {
			clearDebugTree(child)
		}
	}
	cleanupStale = func() {
		if len(staleTabs) == 0 {
			return
		}
		kept := staleTabs[:0]
		for _, el := range staleTabs {
			if el == nil || !el.Valid() {
				continue
			}
			if err := el.Destroy(); err != nil {
				hideElementTree(el)
				_ = el.SetVisible(false)
				kept = append(kept, el)
			}
		}
		staleTabs = kept
	}
	staleScheduled := false
	scheduleStale = func() {
		if staleScheduled {
			return
		}
		app := root.App()
		if app == nil {
			return
		}
		rt := app.Runtime()
		if rt == nil || rt.Tasks() == nil {
			return
		}
		staleScheduled = true
		if _, err := rt.Tasks().Post(func() {
			staleScheduled = false
			cleanupStale()
		}); err != nil {
			staleScheduled = false
		}
	}
	destroyTabElement := func(el *wenyi.Element) {
		if el == nil || !el.Valid() {
			return
		}
		if err := el.Destroy(); err != nil {
			hideElementTree(el)
			_ = el.SetVisible(false)
			clearDebugTree(el)
			staleTabs = append(staleTabs, el)
			scheduleStale()
		}
	}

	for i := range tabs {
		item := tabs[i]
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
		if i == props.Selected {
			initialRole = spec.SelectedRole
		}
		initialColor := tabLabelColor(p, i == props.Selected, false, false)
		btnStyle := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Gap(0).
			Height(recipe.Height).
			PaddingTRBL(recipe.PaddingTop, recipe.PaddingRight, recipe.PaddingBottom, padLeft).
			Background(recipe.States.Rest.Background).
			BorderWidth(recipe.BorderWidth).
			BorderColor(recipe.States.Rest.Border).
			Radius(recipe.Radius).
			FlexShrink(0).
			Cursor(wenyi.CursorHand)
		btnStyle = k.withMotion(btnStyle, wenyi.StyleTransitionBackground,
			k.design.Motion.ShortMS, k.design.Motion.Standard)
		ts := roleStyle(initialRole, initialColor, fonts)
		nativeTS := ts
		if hasIcon && !composed {
			nativeTS = iconStyle(initialRole, initialColor)
		}
		closable := props.Closable || item.Closable
		var buttonParent *wenyi.Element = tabCol
		var header *wenyi.Element
		if closable {
			header = wenyi.NewRow(tabCol, wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyStart).
				Gap(SpacingXXS).
				FlexShrink(0))
			setElementDebugName(header, debugChildName(tabRoot, "header"))
			buttonParent = header
		}
		btn := wenyi.NewButton(buttonParent, nativeLabel, btnStyle, nativeTS)
		btnRoot := debugChildName(tabRoot, "button")
		setElementDebugName(btn, btnRoot)
		_ = btn.SetTextStyle(nativeTS)
		_ = btn.SetHoverStyle(k.withMotion(btnStyle, wenyi.StyleTransitionBackground,
			k.design.Motion.ShortMS, k.design.Motion.Standard))
		_ = btn.SetPressedStyle(k.withMotion(btnStyle, wenyi.StyleTransitionBackground,
			k.design.Motion.ShortMS, k.design.Motion.Standard))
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
			col: tabCol, button: btn, underline: underline, labelEl: labelEl, iconEl: iconEl,
			iconNode: iconNode, icon: item.Icon, nativeIcon: hasIcon && !composed,
			label: label, closable: closable, content: item.Content, selected: i == props.Selected, active: true,
		}
		if closable {
			closeLabel := item.CloseLabel
			if closeLabel == "" {
				if label != "" {
					closeLabel = "Close " + label
				} else {
					closeLabel = "Close tab"
				}
			}
			b.closeLabel = closeLabel
			closeGeom := wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyCenter).
				Gap(0).
				Width(closeSize).Height(closeSize).
				Padding(0).
				Background(clearFill).
				BorderWidth(1).
				BorderColor(clearStroke).
				Radius(recipe.Radius).
				FlexShrink(0).
				Cursor(wenyi.CursorHand)
			closeTS := roleStyle(spec.Role, p.Foreground2, fonts)
			closeBtn := wenyi.NewButton(header, "", closeGeom, closeTS)
			closeDebug := debugChildName(tabRoot, "close")
			setElementDebugName(closeBtn, closeDebug)
			_ = closeBtn.SetTextStyle(closeTS)
			_ = closeBtn.SetHoverStyle(closeGeom.Background(p.SubtleBackgroundHover))
			_ = closeBtn.SetPressedStyle(closeGeom.Background(p.SubtleBackgroundPressed))
			_ = closeBtn.SetStateStyle(wenyi.StateFocus, closeGeom.BorderColor(p.StrokeFocus2))
			attachWinUIFocusRing(closeBtn, p.StrokeFocus2, p.StrokeFocus1, recipe.Radius, -1, -1, closeDebug)
			closeContent := wenyi.NewRow(closeBtn, wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyCenter).
				FlexShrink(0))
			setElementDebugName(closeContent, debugChildName(tabRoot, "close.content"))
			closeIconSize := closeSize * 0.6
			if closeIconSize < 8 {
				closeIconSize = 8
			}
			closeIcon := k.newIconElement(closeContent, IconDismiss, IconVariantRegular, closeIconSize, closeSize,
				p.Foreground2, wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
				fonts, debugChildName(tabRoot, "close.icon"))
			_ = closeBtn.SetA11y(wenyi.A11yRoleButton, closeLabel, "")
			b.closeBtn = closeBtn
			b.closeIcon = closeIcon
			_, _ = closeBtn.OnHoverChange(func(v bool) {
				if v {
					closeIcon.SetColor(p.Foreground1Hover)
				} else {
					closeIcon.SetColor(p.Foreground2)
				}
			})
			_, _ = closeBtn.OnPressedChange(func(v bool) {
				if v {
					closeIcon.SetColor(p.Foreground1Pressed)
				} else {
					closeIcon.SetColor(p.Foreground2)
				}
			})
			_, _ = closeBtn.OnActivate(func(wenyi.Event) {
				requestClose(b)
			})
			_, _ = closeBtn.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
				if isCapturePhase(ev) || ev.Key != 46 {
					return
				}
				requestClose(b)
			})
		}
		// Estimate width for overflow layout.
		est := recipe.PaddingLeft + recipe.PaddingRight + 2*recipe.BorderWidth + 6
		if hasIcon {
			est += spec.IconSize
			if label != "" {
				est += spec.IconGap
			}
		}
		if label != "" {
			est += estimateTextWidth(label, Typography(spec.Role).FontSize)
		}
		if closable {
			est += closeSize + SpacingXXS
		}
		b.estWidth = est
		bindings = append(bindings, b)
	}
	selected := props.Selected
	if selected < 0 || selected >= len(bindings) {
		selected = 0
	}
	if len(bindings) > 0 {
		currentBinding = bindings[selected]
	}

	// Overflow button and anchored menu.
	overflowGeom := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyCenter).
		Gap(0).
		Width(overflowWidth).Height(recipe.Height).
		Padding(0).
		Background(clearFill).
		BorderWidth(recipe.BorderWidth).
		BorderColor(clearStroke).
		Radius(recipe.Radius).
		FlexShrink(0).
		Cursor(wenyi.CursorHand)
	overflowTS := roleStyle(spec.Role, p.Foreground1, fonts)
	overflowButton = wenyi.NewButton(strip, "", overflowGeom, overflowTS)
	overflowDebug := debugChildName(debugRoot, "overflow")
	setElementDebugName(overflowButton, overflowDebug)
	_ = overflowButton.SetTextStyle(overflowTS)
	_ = overflowButton.SetHoverStyle(overflowGeom.Background(p.SubtleBackgroundHover))
	_ = overflowButton.SetPressedStyle(overflowGeom.Background(p.SubtleBackgroundPressed))
	_ = overflowButton.SetStateStyle(wenyi.StateFocus, overflowGeom.BorderColor(p.StrokeFocus2))
	attachWinUIFocusRing(overflowButton, p.StrokeFocus2, p.StrokeFocus1, recipe.Radius,
		-recipe.BorderWidth, -recipe.BorderWidth, overflowDebug)
	overflowContent := wenyi.NewRow(overflowButton, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyCenter).
		FlexShrink(0))
	setElementDebugName(overflowContent, overflowDebug+".content")
	overflowIcon = k.newIconElement(overflowContent, IconMore, IconVariantRegular, spec.IconSize, Typography(spec.Role).LineHeight,
		p.Foreground1, wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0), fonts, overflowDebug+".icon")
	applyOverflowVisual := func() {
		fg := p.Foreground1
		switch {
		case overflowPress:
			fg = p.Foreground1Pressed
		case overflowHover:
			fg = p.Foreground1Hover
		}
		_ = overflowButton.SetTextStyle(roleStyle(spec.Role, fg, fonts))
		if overflowIcon != nil {
			overflowIcon.SetColor(fg)
		}
	}
	setOverflowA11y := func() {
		_ = overflowButton.SetA11y(wenyi.A11yRoleButton, overflowLabel, "")
		flags := uint32(0)
		if overflowExpand {
			flags |= wenyi.A11yFlagExpanded
		}
		setButtonA11yFlags(overflowButton, flags, wenyi.A11yFlagExpanded)
	}
	applyOverflowVisual()
	setOverflowA11y()
	_ = overflowButton.SetVisible(false)
	_, _ = overflowButton.OnHoverChange(func(v bool) {
		overflowHover = v
		applyOverflowVisual()
	})
	_, _ = overflowButton.OnPressedChange(func(v bool) {
		overflowPress = v
		applyOverflowVisual()
	})
	_, _ = overflowButton.OnActivate(func(wenyi.Event) { toggleOverflow() })
	_, _ = overflowButton.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
		if isCapturePhase(ev) {
			return
		}
		switch ev.Key {
		case 40, 38: // Down/Up open overflow
			if !overflowExpand {
				toggleOverflow()
			}
		case 37, 39: // Left/Right focus the selected tab
			if currentBinding != nil && currentBinding.active && currentBinding.button != nil && currentBinding.button.Valid() {
				_ = currentBinding.button.Focus()
			}
		case 27:
			if overflowMenu != nil && overflowMenu.Open() {
				_ = overflowMenu.Close()
			}
		}
	})
	overflowMenu = k.Menu(root,
		MenuItems(),
		MenuLabel(overflowLabel),
		MenuAnchor(overflowButton),
		MenuOnItemActivated(func(path []int) {
			if len(path) == 0 {
				return
			}
			idx := path[0]
			if idx < 0 || idx >= len(overflowMap) {
				return
			}
			target := overflowMap[idx]
			if target == nil || !target.active {
				return
			}
			selectBinding(target, true)
			applyLayout(false)
		}),
		MenuOnOpenChange(func(open bool) {
			overflowExpand = open
			setOverflowA11y()
		}),
		DebugName(debugChildName(debugRoot, "overflow-menu")),
	)

	buildOverflowMenu := func() ([]MenuItem, []*tabBinding) {
		var menuItems []MenuItem
		var mapping []*tabBinding
		for _, b := range bindings {
			if b == nil || !b.active || !b.hidden {
				continue
			}
			menuItems = append(menuItems, MenuItem{Label: b.label, Icon: b.icon})
			mapping = append(mapping, b)
		}
		return menuItems, mapping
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
		overflowMap = mapping
		_ = overflowMenu.SetItems(menuItems)
		_ = overflowMenu.OpenBelow(overflowButton)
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
		underlineStyle := wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Height(spec.UnderlineHeight).
			MarginTRBL(0, spec.UnderlineInset, 0, spec.UnderlineInset).
			Background(underlineColor).
			Radius(RadiusCircular).
			FlexShrink(0)
		if !b.underlineReady {
			// First paint is immediate; subsequent color changes animate.
			_ = b.underline.SetStyle(underlineStyle)
			b.underlineReady = true
		}
		_ = b.underline.SetStyle(k.withMotion(underlineStyle, wenyi.StyleTransitionBackground,
			k.design.Motion.MediumMS, k.design.Motion.Standard))
	}
	refreshAllTabs := func() {
		for _, b := range bindings {
			if b != nil && b.active {
				b.selected = b == currentBinding
				refreshTab(b)
			}
		}
	}

	buildPanel := func(target *tabBinding) {
		panelStyle := wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			WidthPercent(100).
			Gap(SpacingM).
			FlexShrink(0)
		panel := wenyi.NewColumn(root, panelStyle)
		idx := bindingIndex(target)
		setElementDebugName(panel, debugChildName(debugRoot, fmt.Sprintf("panel[%d]", idx)))
		if target != nil && target.content != nil {
			target.content(panel)
		}
		currentPanel = panel
	}

	updateFocusable = func() {
		for _, b := range bindings {
			if b == nil || !b.active {
				continue
			}
			show := !b.hidden
			if b.button != nil && b.button.Valid() {
				_ = b.button.SetFocusable(show && b == currentBinding)
			}
			if b.closeBtn != nil && b.closeBtn.Valid() {
				_ = b.closeBtn.SetFocusable(show && b == currentBinding && b.closable)
			}
		}
		if overflowButton != nil && overflowButton.Valid() {
			_ = overflowButton.SetFocusable(overflowShown)
		}
	}

	applyLayout = func(notify bool) {
		_ = notify
		cleanupStale()
		avail := tabsAvailableWidth(root, currentWidth)
		lastAutoAvail = avail
		visible := make([]bool, len(bindings))
		for i := range visible {
			visible[i] = true
		}
		nextOverflow := false
		nextOverflowCount := 0
		nextVisibleCount := len(bindings)
		if overflowEnabled && avail > 0 && len(bindings) > 0 {
			gap := metrics.StripGap
			total := float32(0)
			for _, b := range bindings {
				total += b.estWidth
			}
			visibleNow := len(bindings)
			if visibleNow > 1 {
				total += gap * float32(visibleNow-1)
			}
			if total > avail+0.01 {
				nextOverflow = true
				total += overflowWidth
				if visibleNow > 0 {
					total += gap
				}
				selectedIdx := bindingIndex(currentBinding)
				for total > avail+0.01 {
					remove := -1
					if selectedIdx >= 0 {
						for i := len(bindings) - 1; i > selectedIdx; i-- {
							if visible[i] {
								remove = i
								break
							}
						}
						if remove < 0 {
							for i := 0; i < selectedIdx; i++ {
								if visible[i] {
									remove = i
									break
								}
							}
						}
					} else {
						for i := len(bindings) - 1; i >= 0; i-- {
							if visible[i] {
								remove = i
								break
							}
						}
					}
					if remove < 0 {
						break
					}
					visible[remove] = false
					total -= bindings[remove].estWidth
					visibleNow--
					if visibleNow > 0 {
						total -= gap
					}
					nextOverflowCount++
				}
				if nextOverflowCount == 0 {
					nextOverflow = false
				}
			}
			nextVisibleCount = len(bindings) - nextOverflowCount
		}
		focusedTab := (*tabBinding)(nil)
		for _, b := range bindings {
			if b == nil || !b.active {
				continue
			}
			if (b.button != nil && b.button.Focused()) || (b.closeBtn != nil && b.closeBtn.Focused()) {
				focusedTab = b
				break
			}
		}
		focusedOverflow := overflowButton != nil && overflowButton.Visible() && overflowButton.Focused()
		for i, b := range bindings {
			if b == nil || !b.active {
				continue
			}
			show := visible[i]
			if show {
				setTreeVisibleTrue(b.col)
				_ = b.col.SetVisible(true)
				b.hidden = false
			} else {
				hideElementTree(b.col)
				_ = b.col.SetVisible(false)
				b.hidden = true
			}
		}
		overflowShown = nextOverflow && nextOverflowCount > 0
		overflowCount = nextOverflowCount
		visibleCount = nextVisibleCount
		if overflowButton != nil && overflowButton.Valid() {
			_ = overflowButton.SetVisible(overflowShown)
		}
		if overflowMenu != nil && overflowMenu.Open() {
			if !overflowShown {
				_ = overflowMenu.Close()
			} else {
				menuItems, mapping := buildOverflowMenu()
				if len(menuItems) == 0 {
					_ = overflowMenu.Close()
				} else {
					overflowMap = mapping
					_ = overflowMenu.SetItems(menuItems)
				}
			}
		}
		rootStyle := rootBaseStyle
		stripStyle := stripBaseStyle
		if currentWidth > 0 {
			rootStyle = rootStyle.Width(currentWidth)
			stripStyle = stripStyle.Width(currentWidth)
		} else if overflowShown && avail > 0 {
			rootStyle = rootStyle.WidthPercent(100)
			stripStyle = stripStyle.WidthPercent(100)
		}
		_ = root.SetStyle(rootStyle)
		_ = strip.SetStyle(stripStyle)
		updateFocusable()
		if focusedTab != nil && focusedTab.hidden && currentBinding != nil && currentBinding.active {
			_ = currentBinding.button.Focus()
		} else if focusedOverflow && !overflowShown && currentBinding != nil && currentBinding.active {
			_ = currentBinding.button.Focus()
		}
	}

	selectBinding = func(target *tabBinding, notify bool) {
		if target == nil || !target.active {
			return
		}
		cleanupStale()
		changed := target != currentBinding
		if !changed && currentPanel != nil && currentPanel.Valid() {
			return
		}
		currentBinding = target
		refreshAllTabs()
		if currentPanel != nil && currentPanel.Valid() {
			_ = currentPanel.Destroy()
		}
		currentPanel = nil
		buildPanel(target)
		applyLayout(false)
		if notify && changed && props.OnSelect != nil {
			props.OnSelect(bindingIndex(target))
		}
	}

	selectAndFocus := func(target *tabBinding) {
		if target == nil || !target.active {
			return
		}
		selectBinding(target, true)
		applyLayout(false)
		if target.button != nil && target.button.Valid() {
			_ = target.button.Focus()
		}
	}

	moveSelection = func(delta int) {
		if len(bindings) == 0 {
			return
		}
		cur := bindingIndex(currentBinding)
		if cur < 0 {
			cur = 0
		}
		next := (cur + delta) % len(bindings)
		if next < 0 {
			next += len(bindings)
		}
		selectAndFocus(bindings[next])
	}

	selectBoundary = func(index int) {
		if len(bindings) == 0 {
			return
		}
		if index < 0 {
			index = 0
		}
		if index >= len(bindings) {
			index = len(bindings) - 1
		}
		selectAndFocus(bindings[index])
	}

	requestClose = func(b *tabBinding) {
		if b == nil || !b.active || !b.closable {
			return
		}
		idx := bindingIndex(b)
		if idx < 0 {
			return
		}
		if props.OnClose != nil {
			props.OnClose(idx)
		}
		if props.CloseRemovesTab && b.active {
			if cur := bindingIndex(b); cur >= 0 && removeTab != nil {
				_ = removeTab(cur)
			}
		}
	}

	removeTab = func(index int) bool {
		cleanupStale()
		if index < 0 || index >= len(bindings) {
			return false
		}
		target := bindings[index]
		if target == nil || !target.active {
			return false
		}
		oldSelected := bindingIndex(currentBinding)
		wasSelected := target == currentBinding
		hadFocus := (target.button != nil && target.button.Focused()) ||
			(target.closeBtn != nil && target.closeBtn.Focused())
		target.active = false
		destroyTabElement(target.col)
		copy(bindings[index:], bindings[index+1:])
		bindings[len(bindings)-1] = nil
		bindings = bindings[:len(bindings)-1]
		if len(bindings) == 0 {
			if currentPanel != nil && currentPanel.Valid() {
				_ = currentPanel.Destroy()
			}
			currentPanel = nil
			currentBinding = nil
			if overflowMenu != nil && overflowMenu.Open() {
				_ = overflowMenu.Close()
			}
			applyLayout(false)
			if props.OnSelect != nil && oldSelected != -1 {
				props.OnSelect(-1)
			}
			return true
		}
		if wasSelected {
			newIdx := index
			if newIdx >= len(bindings) {
				newIdx = len(bindings) - 1
			}
			newBinding := bindings[newIdx]
			currentBinding = nil
			if currentPanel != nil && currentPanel.Valid() {
				_ = currentPanel.Destroy()
			}
			currentPanel = nil
			selectBinding(newBinding, false)
			applyLayout(false)
			if hadFocus && newBinding.button != nil && newBinding.button.Valid() {
				_ = newBinding.button.Focus()
			}
			if props.OnSelect != nil {
				props.OnSelect(newIdx)
			}
			return true
		}
		newSelected := bindingIndex(currentBinding)
		if currentPanel != nil && currentPanel.Valid() {
			setElementDebugName(currentPanel, debugChildName(debugRoot, fmt.Sprintf("panel[%d]", newSelected)))
		}
		applyLayout(false)
		if hadFocus && currentBinding != nil && currentBinding.button != nil && currentBinding.button.Valid() {
			_ = currentBinding.button.Focus()
		}
		if props.OnSelect != nil && oldSelected != newSelected {
			props.OnSelect(newSelected)
		}
		return true
	}

	for _, b := range bindings {
		tab := b
		_, _ = tab.button.OnActivate(func(wenyi.Event) {
			selectBinding(tab, true)
		})
		_, _ = tab.button.OnHoverChange(func(v bool) { tab.hover = v; refreshTab(tab) })
		_, _ = tab.button.OnPressedChange(func(v bool) { tab.pressed = v; refreshTab(tab) })
		_, _ = tab.button.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
			if isCapturePhase(ev) {
				return
			}
			if ev.Button == wenyi.PointerButtonMiddle && tab.closable {
				requestClose(tab)
			}
		})
		_, _ = tab.button.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
			if isCapturePhase(ev) {
				return
			}
			switch ev.Key {
			case 37: // Left
				moveSelection(-1)
			case 39: // Right
				moveSelection(1)
			case 36: // Home
				selectBoundary(0)
			case 35: // End
				selectBoundary(len(bindings) - 1)
			case 46: // Delete requests close of the focused tab
				requestClose(tab)
			}
		})
	}

	refreshAllTabs()
	if currentBinding != nil {
		buildPanel(currentBinding)
	}
	applyLayout(false)

	if props.OnReady != nil {
		props.OnReady(&TabsController{
			selectFn: func(index int) {
				if len(bindings) == 0 {
					return
				}
				if index < 0 {
					index = 0
				}
				if index >= len(bindings) {
					index = len(bindings) - 1
				}
				selectBinding(bindings[index], true)
			},
			selectedFn: func() int {
				idx := bindingIndex(currentBinding)
				if idx < 0 {
					return 0
				}
				return idx
			},
			countFn:  func() int { return len(bindings) },
			removeFn: func(index int) bool { return removeTab(index) },
			widthFn:  func() float32 { return currentWidth },
			setWidthFn: func(width float32) {
				if math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
					return
				}
				if width < 0 {
					width = 0
				}
				currentWidth = width
				applyLayout(false)
			},
			refreshFn:       func() { applyLayout(false) },
			overflowCountFn: func() int { return overflowCount },
			visibleCountFn:  func() int { return visibleCount },
		})
	}
	_, _ = root.OnLayoutChanged(func(wenyi.Rect) {
		if currentWidth > 0 {
			return
		}
		avail := tabsAvailableWidth(root, 0)
		if math.Abs(float64(avail-lastAutoAvail)) > 0.5 {
			applyLayout(false)
		}
	})
	return root
}
