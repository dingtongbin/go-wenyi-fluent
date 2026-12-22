// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"unicode"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// MenuBarItem describes one top-level entry in a Fluent MenuBar. Label may
// contain a single '&' mnemonic marker ("&File" renders "File" and binds Alt+F);
// AccessKey overrides the mnemonic with an explicit key character. Items seeds
// the drop-down menu and supports the full MenuItem model including nested
// submenus. Disabled entries cannot be opened or focused.
type MenuBarItem struct {
	Label     string
	A11yName  string
	AccessKey string
	Disabled  bool
	Items     []MenuItem
}

// MenuBarProps configures k.MenuBar and the registered "<namespace>.menubar"
// factory. Every color and metric comes from the Kit's explicit Design; no
// theme or ambient state is used.
type MenuBarProps struct {
	Items           []MenuBarItem
	Label           string
	Size            Size
	OpenOnHover     bool
	OnItemActivated func(item int, path []int)
	OnOpenChange    func(index int)
	OnDismissed     func()
	OnReady         func(*MenuBarController)
	DebugName       string
}

// MenuBarOption configures k.MenuBar. Shared Size and DebugName options apply.
type MenuBarOption interface{ applyMenuBar(*MenuBarProps) }

// MenuBarController exposes programmatic control over a MenuBar.
type MenuBarController struct {
	openIndexFn    func() int
	openFn         func(int) bool
	closeFn        func()
	activeIndexFn  func() int
	setActiveFn    func(int) bool
	itemCountFn    func() int
	openMnemonicFn func(rune) bool
}

// OpenIndex returns the open top-level menu index, or -1 when closed.
func (c *MenuBarController) OpenIndex() int {
	if c == nil || c.openIndexFn == nil {
		return -1
	}
	return c.openIndexFn()
}

// Open opens the menu for the top-level item index. It returns false for
// invalid, disabled or empty items.
func (c *MenuBarController) Open(index int) bool {
	if c == nil || c.openFn == nil {
		return false
	}
	return c.openFn(index)
}

// Close closes the open menu without emitting the dismissal callback.
func (c *MenuBarController) Close() {
	if c != nil && c.closeFn != nil {
		c.closeFn()
	}
}

// ActiveIndex returns the roving-focus top-level item index, or -1 when no
// item is enabled.
func (c *MenuBarController) ActiveIndex() int {
	if c == nil || c.activeIndexFn == nil {
		return -1
	}
	return c.activeIndexFn()
}

// SetActive moves roving focus to the enabled top-level item index and focuses
// its trigger.
func (c *MenuBarController) SetActive(index int) bool {
	if c == nil || c.setActiveFn == nil {
		return false
	}
	return c.setActiveFn(index)
}

// ItemCount returns the number of top-level items.
func (c *MenuBarController) ItemCount() int {
	if c == nil || c.itemCountFn == nil {
		return 0
	}
	return c.itemCountFn()
}

// OpenMnemonic opens the enabled top-level item whose mnemonic matches r
// (case-insensitive). It is the hook for application-level Alt+key bindings.
func (c *MenuBarController) OpenMnemonic(r rune) bool {
	if c == nil || c.openMnemonicFn == nil {
		return false
	}
	return c.openMnemonicFn(r)
}

type menuBarItemsOption []MenuBarItem

func cloneMenuBarItem(item MenuBarItem) MenuBarItem {
	out := item
	out.Items = cloneMenuItems(item.Items)
	return out
}

func cloneMenuBarItems(items []MenuBarItem) []MenuBarItem {
	if len(items) == 0 {
		return nil
	}
	out := make([]MenuBarItem, len(items))
	for i := range items {
		out[i] = cloneMenuBarItem(items[i])
	}
	return out
}

func (o menuBarItemsOption) applyMenuBar(p *MenuBarProps) {
	p.Items = cloneMenuBarItems([]MenuBarItem(o))
}

// MenuBarItems seeds the top-level menu bar entries. Item and submenu slices
// are copied.
func MenuBarItems(items ...MenuBarItem) menuBarItemsOption {
	return menuBarItemsOption(cloneMenuBarItems(items))
}

type menuBarLabelOption string

func (o menuBarLabelOption) applyMenuBar(p *MenuBarProps) { p.Label = string(o) }

// MenuBarLabel sets the accessible Menu name of the menu bar ("Menu bar").
func MenuBarLabel(label string) menuBarLabelOption { return menuBarLabelOption(label) }

type menuBarOpenOnHoverOption bool

func (o menuBarOpenOnHoverOption) applyMenuBar(p *MenuBarProps) {
	p.OpenOnHover = bool(o)
}

// MenuBarOpenOnHover opens a top-level menu when the pointer hovers its trigger
// even while no menu is open. Hover switching while a menu is already open is
// always enabled.
func MenuBarOpenOnHover(v bool) menuBarOpenOnHoverOption {
	return menuBarOpenOnHoverOption(v)
}

type menuBarActivateOption struct{ fn func(int, []int) }

func (o menuBarActivateOption) applyMenuBar(p *MenuBarProps) {
	p.OnItemActivated = o.fn
}

// MenuBarOnItemActivated registers the item activation callback. item is the
// top-level index; path is the MenuItem index path within that menu.
func MenuBarOnItemActivated(fn func(item int, path []int)) menuBarActivateOption {
	return menuBarActivateOption{fn: fn}
}

type menuBarOpenChangeOption struct{ fn func(int) }

func (o menuBarOpenChangeOption) applyMenuBar(p *MenuBarProps) {
	p.OnOpenChange = o.fn
}

// MenuBarOnOpenChange registers a callback invoked with the open top-level item
// index, or -1 when closed.
func MenuBarOnOpenChange(fn func(index int)) menuBarOpenChangeOption {
	return menuBarOpenChangeOption{fn: fn}
}

type menuBarDismissedOption struct{ fn func() }

func (o menuBarDismissedOption) applyMenuBar(p *MenuBarProps) {
	p.OnDismissed = o.fn
}

// MenuBarOnDismissed registers the menu dismissal callback.
func MenuBarOnDismissed(fn func()) menuBarDismissedOption {
	return menuBarDismissedOption{fn: fn}
}

type menuBarControlOption struct{ fn func(*MenuBarController) }

func (o menuBarControlOption) applyMenuBar(p *MenuBarProps) { p.OnReady = o.fn }

// MenuBarControl receives a controller for programmatic open/close, roving
// focus and mnemonic activation.
func MenuBarControl(fn func(*MenuBarController)) menuBarControlOption {
	return menuBarControlOption{fn: fn}
}

func (s Size) applyMenuBar(p *MenuBarProps) { p.Size = s }

var (
	_ MenuBarOption = SizeMedium
	_ MenuBarOption = MenuBarItems()
	_ MenuBarOption = MenuBarLabel("")
	_ MenuBarOption = MenuBarOpenOnHover(false)
	_ MenuBarOption = MenuBarOnItemActivated(nil)
	_ MenuBarOption = MenuBarOnOpenChange(nil)
	_ MenuBarOption = MenuBarOnDismissed(nil)
	_ MenuBarOption = MenuBarControl(nil)
	_ MenuBarOption = debugNameOption("")
)

func parseMenuBarMnemonic(label, accessKey string) (string, rune) {
	runes := []rune(label)
	out := make([]rune, 0, len(runes))
	mnemonic := rune(0)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r != '&' {
			out = append(out, r)
			continue
		}
		if i+1 < len(runes) && runes[i+1] == '&' {
			out = append(out, '&')
			i++
			continue
		}
		if i+1 < len(runes) && mnemonic == 0 {
			next := runes[i+1]
			if next != ' ' {
				mnemonic = unicode.ToLower(next)
				out = append(out, next)
				i++
				continue
			}
		}
	}
	if len(out) == 0 && label != "" {
		out = []rune(label)
	}
	if accessKey != "" {
		for _, r := range accessKey {
			mnemonic = unicode.ToLower(r)
			break
		}
	}
	return string(out), mnemonic
}

type menuBarEntry struct {
	label    string
	a11yName string
	mnemonic rune
	disabled bool
	items    []MenuItem
	trigger  *wenyi.Element
	menu     *Menu
	hover    bool
	pressed  bool
}

const menuBarModifierAlt uint64 = 1 << 2

// MenuBar builds an in-window Fluent MenuBar composed from top-level native
// Button triggers and anchored generic Menu drop-downs. It supports roving
// horizontal Left/Right focus, Down/Up/Enter/Space opening, Left/Right/Up/Down/
// Escape navigation while a menu is open, hover/click switching between open
// menus, optional hover-to-open, Alt+mnemonic activation while focused and a
// controller OpenMnemonic hook for app-level shortcuts. For native OS window
// menus (system menu bar, global accelerators, platform screen-reader menus)
// apps should use the platform/native menu facilities instead; Kit.MenuBar is
// an in-window application menu for the self-drawn scene.
func (k *Kit) MenuBar(parent *wenyi.Element, opts ...MenuBarOption) *wenyi.Element {
	props := MenuBarProps{Label: "Menu bar", Size: SizeMedium}
	for _, opt := range opts {
		if opt != nil {
			opt.applyMenuBar(&props)
		}
	}
	return k.buildMenuBar(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildMenuBar(parent *wenyi.Element, props MenuBarProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "menubar", props.DebugName)
	size := normalizeSize(props.Size)
	recipe := k.design.ButtonRecipe(ButtonSubtle, size)
	label := props.Label
	if label == "" {
		label = "Menu bar"
	}
	root := wenyi.NewRow(parent, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyStart).
		Gap(0).
		FlexShrink(0))
	setElementDebugName(root, debugRoot)
	_ = root.SetA11y(wenyi.A11yRoleMenu, label, "")

	entries := make([]*menuBarEntry, len(props.Items))
	var (
		openIndex    = -1
		activeIndex  = -1
		switching    bool
		openByHover  bool
		refresh      func(int)
		refreshAll   func()
		setActive    func(int, bool) bool
		adjacent     func(int, int) int
		findMnemonic func(rune) int
		openMenu     func(int, bool) bool
		switchMenu   func(int) bool
	)

	refresh = func(i int) {
		if i < 0 || i >= len(entries) || entries[i] == nil || entries[i].trigger == nil || !entries[i].trigger.Valid() {
			return
		}
		entry := entries[i]
		trigger := entry.trigger
		bg := clearFill
		if openIndex == i {
			bg = p.SubtleBackgroundSelected
		}
		cursor := wenyi.CursorHand
		if entry.disabled {
			cursor = wenyi.CursorArrow
		}
		geom := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Gap(0).
			Height(recipe.Height).
			PaddingTRBL(recipe.PaddingTop, recipe.PaddingRight, recipe.PaddingBottom, recipe.PaddingLeft).
			BorderWidth(1).
			BorderColor(clearStroke).
			Radius(recipe.Radius).
			FlexShrink(0).
			Cursor(cursor)
		_ = trigger.SetStyle(geom.Background(bg))
		color := p.Foreground1
		switch {
		case entry.disabled:
			color = p.ForegroundDisabled
		case entry.pressed:
			color = p.Foreground1Pressed
		case entry.hover:
			color = p.Foreground1Hover
		}
		_ = trigger.SetTextStyle(roleStyle(recipe.Role, color, fonts))
		if openIndex == i {
			setButtonA11yFlags(trigger, wenyi.A11yFlagExpanded, 0)
		} else {
			setButtonA11yFlags(trigger, 0, wenyi.A11yFlagExpanded)
		}
	}
	refreshAll = func() {
		for i := range entries {
			refresh(i)
		}
	}
	setActive = func(index int, focus bool) bool {
		if index < 0 || index >= len(entries) || entries[index] == nil || entries[index].disabled {
			return false
		}
		activeIndex = index
		for i, entry := range entries {
			if entry == nil || entry.trigger == nil || !entry.trigger.Valid() {
				continue
			}
			_ = entry.trigger.SetFocusable(i == activeIndex && !entry.disabled)
		}
		if focus && entries[index].trigger != nil && entries[index].trigger.Valid() {
			_ = entries[index].trigger.Focus()
		}
		return true
	}
	adjacent = func(from, direction int) int {
		n := len(entries)
		if n == 0 {
			return -1
		}
		start := from
		if start < 0 || start >= n {
			if direction > 0 {
				start = -1
			} else {
				start = n
			}
		}
		for step := 1; step <= n; step++ {
			idx := ((start+direction*step)%n + n) % n
			if entries[idx] != nil && !entries[idx].disabled {
				return idx
			}
		}
		return -1
	}
	findMnemonic = func(r rune) int {
		target := unicode.ToLower(r)
		if target == 0 {
			return -1
		}
		for i, entry := range entries {
			if entry != nil && !entry.disabled && entry.mnemonic == target {
				return i
			}
		}
		return -1
	}

	for i, item := range props.Items {
		display, mnemonic := parseMenuBarMnemonic(item.Label, item.AccessKey)
		a11yName := item.A11yName
		if a11yName == "" {
			a11yName = display
		}
		if a11yName == "" {
			a11yName = "Menu item"
		}
		entry := &menuBarEntry{
			label:    display,
			a11yName: a11yName,
			mnemonic: mnemonic,
			disabled: item.Disabled,
			items:    cloneMenuItems(item.Items),
		}
		triggerDebug := debugRoot + ".item[" + itoa(i) + "]"
		geom := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Gap(0).
			Height(recipe.Height).
			PaddingTRBL(recipe.PaddingTop, recipe.PaddingRight, recipe.PaddingBottom, recipe.PaddingLeft).
			Background(clearFill).
			BorderWidth(1).
			BorderColor(clearStroke).
			Radius(recipe.Radius).
			FlexShrink(0).
			Cursor(wenyi.CursorHand)
		if entry.disabled {
			geom = geom.Cursor(wenyi.CursorArrow)
		}
		ts := roleStyle(recipe.Role, p.Foreground1, fonts)
		if entry.disabled {
			ts = roleStyle(recipe.Role, p.ForegroundDisabled, fonts)
		}
		trigger := wenyi.NewButton(root, display, geom, ts)
		setElementDebugName(trigger, triggerDebug)
		_ = trigger.SetTextStyle(ts)
		_ = trigger.SetHoverStyle(geom.Background(p.SubtleBackgroundHover))
		_ = trigger.SetPressedStyle(geom.Background(p.SubtleBackgroundPressed))
		_ = trigger.SetStateStyle(wenyi.StateFocus, geom.BorderColor(p.StrokeFocus2))
		_ = trigger.SetDisabledStyle(geom.Background(clearFill))
		attachWinUIFocusRing(trigger, p.StrokeFocus2, p.StrokeFocus1, recipe.Radius,
			-(recipe.PaddingLeft + 1), -(recipe.PaddingTop + 1), triggerDebug)
		if entry.disabled {
			_ = trigger.SetEnabled(false)
		}
		desc := ""
		if mnemonic != 0 {
			desc = "Alt+" + string(unicode.ToUpper(mnemonic))
		}
		_ = trigger.SetA11y(wenyi.A11yRoleMenuItem, a11yName, desc)
		flags := uint32(0)
		if entry.disabled {
			flags |= wenyi.A11yFlagDisabled
		}
		setButtonA11yFlags(trigger, flags, wenyi.A11yFlagDisabled|wenyi.A11yFlagExpanded)
		entry.trigger = trigger
		entries[i] = entry

		idx := i
		_, _ = trigger.OnHoverChange(func(v bool) {
			if idx < 0 || idx >= len(entries) || entries[idx] == nil {
				return
			}
			entries[idx].hover = v
			refresh(idx)
			if !v || entries[idx].disabled {
				return
			}
			if openIndex >= 0 && openIndex != idx {
				if switchMenu(idx) {
					openByHover = true
				}
			} else if openIndex < 0 && props.OpenOnHover {
				if openMenu(idx, false) {
					openByHover = true
				}
			}
		})
		_, _ = trigger.OnPressedChange(func(v bool) {
			if idx < 0 || idx >= len(entries) || entries[idx] == nil {
				return
			}
			entries[idx].pressed = v
			refresh(idx)
		})
		_, _ = trigger.OnFocusChange(func(v bool) {
			if !v || idx < 0 || idx >= len(entries) || entries[idx] == nil || entries[idx].disabled {
				return
			}
			if activeIndex != idx {
				setActive(idx, false)
			}
		})
		_, _ = trigger.OnActivate(func(wenyi.Event) {
			if idx < 0 || idx >= len(entries) || entries[idx] == nil || entries[idx].disabled {
				return
			}
			if openIndex == idx {
				// A click on a hover-switched menu commits it as the active
				// click-opened menu; a second click toggles it closed.
				if openByHover {
					openByHover = false
					return
				}
				if entries[idx].menu != nil {
					_ = entries[idx].menu.Close()
				}
				return
			}
			openMenu(idx, false)
		})
		_, _ = trigger.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
			if isCapturePhase(ev) || idx < 0 || idx >= len(entries) || entries[idx] == nil || entries[idx].disabled {
				return
			}
			if ev.Modifiers&menuBarModifierAlt != 0 {
				if r := typeaheadRune(ev.Key); r != 0 {
					if target := findMnemonic(r); target >= 0 {
						openMenu(target, false)
						return
					}
				}
			}
			switch ev.Key {
			case 37: // Left
				if prev := adjacent(idx, -1); prev >= 0 && prev != idx {
					setActive(prev, true)
				}
			case 39: // Right
				if next := adjacent(idx, 1); next >= 0 && next != idx {
					setActive(next, true)
				}
			case 40: // Down
				openMenu(idx, false)
			case 38: // Up
				openMenu(idx, true)
			case 27: // Escape
				if openIndex >= 0 && openIndex < len(entries) && entries[openIndex] != nil && entries[openIndex].menu != nil {
					_ = entries[openIndex].menu.Close()
				}
			}
		})

		menuDebug := debugRoot + ".menu[" + itoa(i) + "]"
		menu := k.Menu(root,
			MenuItems(entry.items...),
			MenuLabel(entry.label),
			MenuAnchor(trigger),
			MenuOnItemActivated(func(path []int) {
				if props.OnItemActivated != nil {
					props.OnItemActivated(idx, append([]int(nil), path...))
				}
			}),
			MenuOnDismissed(func() {
				if props.OnDismissed != nil {
					props.OnDismissed()
				}
			}),
			MenuOnOpenChange(func(open bool) {
				if open {
					openIndex = idx
					refreshAll()
					if !switching && props.OnOpenChange != nil {
						props.OnOpenChange(idx)
					}
					return
				}
				if openIndex == idx {
					openIndex = -1
					openByHover = false
					refreshAll()
					if !switching && props.OnOpenChange != nil {
						props.OnOpenChange(-1)
					}
				}
			}),
			MenuOnHorizontalNavigate(func(direction int) bool {
				from := openIndex
				if from < 0 {
					from = idx
				}
				target := adjacent(from, direction)
				if target < 0 || target == from {
					return false
				}
				return switchMenu(target)
			}),
			DebugName(menuDebug),
		)
		entry.menu = menu
	}

	openMenu = func(index int, preferLast bool) bool {
		if index < 0 || index >= len(entries) {
			return false
		}
		entry := entries[index]
		if entry == nil || entry.disabled || entry.menu == nil || len(entry.items) == 0 {
			return false
		}
		if openIndex == index {
			return true
		}
		openByHover = false
		if openIndex >= 0 && openIndex < len(entries) && entries[openIndex] != nil && entries[openIndex].menu != nil {
			switching = true
			_ = entries[openIndex].menu.Close()
			switching = false
			openIndex = -1
			refreshAll()
		}
		setActive(index, false)
		var err error
		if preferLast {
			err = entry.menu.OpenBelowLast(entry.trigger)
		} else {
			err = entry.menu.OpenBelow(entry.trigger)
		}
		if err != nil {
			openIndex = -1
			refreshAll()
			return false
		}
		openIndex = index
		refreshAll()
		return true
	}

	switchMenu = func(index int) bool {
		if index < 0 || index >= len(entries) {
			return false
		}
		entry := entries[index]
		if entry == nil || entry.disabled || entry.menu == nil || len(entry.items) == 0 {
			return false
		}
		if openIndex == index {
			return true
		}
		prev := openIndex
		openByHover = false
		switching = true
		if prev >= 0 && prev < len(entries) && entries[prev] != nil && entries[prev].menu != nil {
			_ = entries[prev].menu.Close()
		}
		openIndex = -1
		refreshAll()
		setActive(index, false)
		err := entry.menu.OpenBelow(entry.trigger)
		switching = false
		if err != nil {
			openIndex = -1
			refreshAll()
			if props.OnOpenChange != nil && prev >= 0 {
				props.OnOpenChange(-1)
			}
			return false
		}
		openIndex = index
		refreshAll()
		if props.OnOpenChange != nil {
			props.OnOpenChange(index)
		}
		return true
	}

	for i := range entries {
		if entries[i] != nil && !entries[i].disabled {
			activeIndex = i
			break
		}
	}
	if activeIndex >= 0 {
		setActive(activeIndex, false)
	}
	refreshAll()

	if props.OnReady != nil {
		props.OnReady(&MenuBarController{
			openIndexFn: func() int { return openIndex },
			openFn:      func(index int) bool { return openMenu(index, false) },
			closeFn: func() {
				if openIndex >= 0 && openIndex < len(entries) && entries[openIndex] != nil && entries[openIndex].menu != nil {
					_ = entries[openIndex].menu.Close()
				}
			},
			activeIndexFn: func() int { return activeIndex },
			setActiveFn:   func(index int) bool { return setActive(index, true) },
			itemCountFn:   func() int { return len(entries) },
			openMnemonicFn: func(r rune) bool {
				target := findMnemonic(r)
				if target < 0 {
					return false
				}
				return openMenu(target, false)
			},
		})
	}
	return root
}
