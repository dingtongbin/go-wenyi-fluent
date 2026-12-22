// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"math"
	"strings"
	"time"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// MenuItem describes one row in a generic Fluent Menu. Separator rows render
// as a thin divider and are not focusable. Checkable rows render a checkmark
// when Checked and toggle Checked on activation; an item with Checked set is
// treated as checkable even when Checkable is false. Radio rows render a radio
// indicator and selecting one clears the other Radio siblings in the same
// submenu. Submenu rows open a nested menu on Right/Enter or pointer hover.
// Accelerator is display-only right-aligned shortcut text. A11yName overrides
// the accessible name when non-empty.
type MenuItem struct {
	ID          string
	Label       string
	A11yName    string
	Icon        string
	Accelerator string
	Disabled    bool
	Separator   bool
	Checkable   bool
	Checked     bool
	Radio       bool
	Submenu     []MenuItem
}

// MenuProps configures k.Menu and the registered "<namespace>.menu" factory.
// Every color, radius and height is an explicit local value for this menu
// instance; there is no theme or ambient palette.
type MenuProps struct {
	Items           []MenuItem
	Label           string
	Size            Size
	Width           float32
	MinWidth        float32
	MaxWidth        float32
	ItemHeight      float32
	Background      wenyi.Color
	BorderWidth     float32
	BorderColor     wenyi.Color
	Radius          float32
	TextColor       wenyi.Color
	Anchor          *wenyi.Element
	OnItemActivated func(path []int)
	OnDismissed     func()
	OnOpenChange    func(open bool)
	// OnHorizontalNavigate is called for Left/Right at the root panel when the
	// active item has no submenu (or is on a leaf) and no submenu is open. It is
	// intended for menu-bar composition; returning true means the caller handled
	// the navigation.
	OnHorizontalNavigate func(direction int) bool
	DebugName            string

	borderSet bool
	radiusSet bool
}

// MenuOption configures k.Menu. Shared Size, Width/MinWidth/MaxWidth,
// ItemHeight, Background, Border, Radius, TextColor and DebugName options apply
// with explicit local values.
type MenuOption interface{ applyMenu(*MenuProps) }

// Menu is a generic Fluent popup menu with icons, accelerators, checkable and
// radio rows, nested submenus, keyboard typeahead/navigation, focus
// restoration, viewport clamping/flipping and Menu/MenuItem accessibility
// roles. The menu root is a hidden placeholder; popups are mounted under the
// scene root using the documented public absolute-layout fallback until wenyi
// exposes a generic overlay primitive.
type Menu struct {
	el *wenyi.Element

	openFn             func() bool
	openAtFn           func(float32, float32) error
	openAtNoFocusFn    func(float32, float32) error
	openBelowFn        func(*wenyi.Element) error
	openBelowNoFocusFn func(*wenyi.Element) error
	openBelowLastFn    func(*wenyi.Element) error
	closeFn            func() error
	dismissFn          func() error
	setItemsFn         func([]MenuItem) error
	itemsFn            func() []MenuItem
	itemCountFn        func() int
	itemAtFn           func([]int) (MenuItem, bool)
	activePathFn       func() []int
}

// Element returns the menu's hidden placeholder root element.
func (m *Menu) Element() *wenyi.Element {
	if m == nil {
		return nil
	}
	return m.el
}

func (m *Menu) invalid(op string) error {
	return &wenyi.Error{
		Op:      op,
		Status:  wenyi.StatusInvalidHandle,
		Message: "fluent menu is not initialized",
	}
}

// Open reports whether the menu is currently open.
func (m *Menu) Open() bool {
	if m == nil || m.openFn == nil {
		return false
	}
	return m.openFn()
}

// OpenAt opens the root menu at the scene-space point (x, y), flipping and
// clamping inside the viewport when needed.
func (m *Menu) OpenAt(x, y float32) error {
	if m == nil || m.openAtFn == nil {
		return m.invalid("fluent.Menu.OpenAt")
	}
	if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) ||
		math.IsNaN(float64(y)) || math.IsInf(float64(y), 0) {
		return &wenyi.Error{
			Op:      "fluent.Menu.OpenAt",
			Status:  wenyi.StatusInvalidArgument,
			Message: "menu point must be finite",
		}
	}
	return m.openAtFn(x, y)
}

// OpenBelow opens the root menu below anchor, flipping above when there is not
// enough room below and clamping inside the viewport. Focus returns to anchor
// when the menu closes.
func (m *Menu) OpenBelow(anchor *wenyi.Element) error {
	if m == nil || m.openBelowFn == nil {
		return m.invalid("fluent.Menu.OpenBelow")
	}
	if anchor == nil || !anchor.Valid() {
		return &wenyi.Error{
			Op:      "fluent.Menu.OpenBelow",
			Status:  wenyi.StatusInvalidArgument,
			Message: "menu anchor is required",
		}
	}
	return m.openBelowFn(anchor)
}

// OpenBelowLast opens the root menu below anchor like OpenBelow but focuses
// the last enabled item (for Up-arrow opening).
func (m *Menu) openBelowNoFocus(anchor *wenyi.Element) error {
	if m == nil || m.openBelowNoFocusFn == nil {
		return m.invalid("fluent.Menu.OpenBelow")
	}
	return m.openBelowNoFocusFn(anchor)
}

func (m *Menu) openAtNoFocus(x, y float32) error {
	if m == nil || m.openAtNoFocusFn == nil {
		return m.invalid("fluent.Menu.OpenAt")
	}
	return m.openAtNoFocusFn(x, y)
}

func (m *Menu) OpenBelowLast(anchor *wenyi.Element) error {
	if m == nil || m.openBelowLastFn == nil {
		return m.invalid("fluent.Menu.OpenBelowLast")
	}
	if anchor == nil || !anchor.Valid() {
		return &wenyi.Error{
			Op:      "fluent.Menu.OpenBelowLast",
			Status:  wenyi.StatusInvalidArgument,
			Message: "menu anchor is required",
		}
	}
	return m.openBelowLastFn(anchor)
}

// Close closes the menu without emitting the dismissal callback and restores
// focus to the anchor or previously focused element.
func (m *Menu) Close() error {
	if m == nil || m.closeFn == nil {
		return m.invalid("fluent.Menu.Close")
	}
	return m.closeFn()
}

// Dismiss closes the menu and emits the dismissal callback.
func (m *Menu) Dismiss() error {
	if m == nil || m.dismissFn == nil {
		return m.invalid("fluent.Menu.Dismiss")
	}
	return m.dismissFn()
}

// SetItems replaces the menu items. If the menu is open it closes without
// emitting the dismissal callback.
func (m *Menu) SetItems(items []MenuItem) error {
	if m == nil || m.setItemsFn == nil {
		return m.invalid("fluent.Menu.SetItems")
	}
	return m.setItemsFn(items)
}

// Items returns a deep copy of the current menu items.
func (m *Menu) Items() []MenuItem {
	if m == nil || m.itemsFn == nil {
		return nil
	}
	return m.itemsFn()
}

// ItemCount returns the number of root-level menu items (including separators).
func (m *Menu) ItemCount() int {
	if m == nil || m.itemCountFn == nil {
		return 0
	}
	return m.itemCountFn()
}

// ItemAt returns a copy of the item at the index path from the root menu.
// Submenu indexes append one element per nesting level.
func (m *Menu) ItemAt(path []int) (MenuItem, bool) {
	if m == nil || m.itemAtFn == nil {
		return MenuItem{}, false
	}
	return m.itemAtFn(path)
}

// ActivePath returns the index path of the currently highlighted item, or nil
// when the menu is closed or has no enabled item.
func (m *Menu) ActivePath() []int {
	if m == nil || m.activePathFn == nil {
		return nil
	}
	return m.activePathFn()
}

type menuItemsOption []MenuItem

func (o menuItemsOption) applyMenu(p *MenuProps) {
	p.Items = cloneMenuItems([]MenuItem(o))
}

// MenuItems seeds the root menu items. The slice and nested submenu slices are
// copied.
func MenuItems(items ...MenuItem) menuItemsOption {
	return menuItemsOption(cloneMenuItems(items))
}

type menuLabelOption string

func (o menuLabelOption) applyMenu(p *MenuProps) { p.Label = string(o) }

// MenuLabel sets the accessible name of the root Menu container ("Menu").
func MenuLabel(label string) menuLabelOption { return menuLabelOption(label) }

type menuActivateOption struct{ fn func([]int) }

func (o menuActivateOption) applyMenu(p *MenuProps) { p.OnItemActivated = o.fn }

// MenuOnItemActivated registers the activation callback. The path is the
// zero-based index path from the root menu including separators and disabled
// rows; submenu indexes append one element per nesting level.
func MenuOnItemActivated(fn func(path []int)) menuActivateOption {
	return menuActivateOption{fn: fn}
}

type menuDismissedOption struct{ fn func() }

func (o menuDismissedOption) applyMenu(p *MenuProps) { p.OnDismissed = o.fn }

// MenuOnDismissed registers the dismissal callback for Escape, Tab and
// outside-click dismissal. Activating an item closes the menu without
// invoking this callback.
func MenuOnDismissed(fn func()) menuDismissedOption {
	return menuDismissedOption{fn: fn}
}

type menuOpenChangeOption struct{ fn func(bool) }

func (o menuOpenChangeOption) applyMenu(p *MenuProps) { p.OnOpenChange = o.fn }

// MenuOnOpenChange registers a callback invoked after the menu opens or
// closes.
func MenuOnOpenChange(fn func(open bool)) menuOpenChangeOption {
	return menuOpenChangeOption{fn: fn}
}

type menuHorizontalNavigateOption struct{ fn func(int) bool }

func (o menuHorizontalNavigateOption) applyMenu(p *MenuProps) {
	p.OnHorizontalNavigate = o.fn
}

// MenuOnHorizontalNavigate registers a hook for Left/Right navigation at the
// root menu panel when the active item has no submenu and no submenu is open.
// It is used by MenuBar to switch between top-level menus.
func MenuOnHorizontalNavigate(fn func(direction int) bool) menuHorizontalNavigateOption {
	return menuHorizontalNavigateOption{fn: fn}
}

type menuAnchorOption struct{ el *wenyi.Element }

func (o menuAnchorOption) applyMenu(p *MenuProps) { p.Anchor = o.el }

// MenuAnchor sets the default element that receives focus when the menu closes
// and is treated as the anchor region for outside-click dismissal.
func MenuAnchor(el *wenyi.Element) menuAnchorOption {
	return menuAnchorOption{el: el}
}

func (s Size) applyMenu(p *MenuProps)             { p.Size = s }
func (o widthOption) applyMenu(p *MenuProps)      { p.Width = float32(o) }
func (o minWidthOption) applyMenu(p *MenuProps)   { p.MinWidth = float32(o) }
func (o maxWidthOption) applyMenu(p *MenuProps)   { p.MaxWidth = float32(o) }
func (o backgroundOption) applyMenu(p *MenuProps) { p.Background = wenyi.Color(o) }
func (o textColorOption) applyMenu(p *MenuProps)  { p.TextColor = wenyi.Color(o) }
func (o listViewItemHeightOption) applyMenu(p *MenuProps) {
	p.ItemHeight = float32(o)
}
func (o borderOption) applyMenu(p *MenuProps) {
	p.BorderWidth = o.width
	p.BorderColor = o.color
	p.borderSet = true
}
func (o radiusOption) applyMenu(p *MenuProps) {
	p.Radius = float32(o)
	p.radiusSet = true
}

var (
	_ MenuOption = SizeMedium
	_ MenuOption = Width(0)
	_ MenuOption = MinWidth(0)
	_ MenuOption = MaxWidth(0)
	_ MenuOption = ItemHeight(0)
	_ MenuOption = Background(wenyi.Color{})
	_ MenuOption = Border(0, wenyi.Color{})
	_ MenuOption = Radius(0)
	_ MenuOption = TextColor(wenyi.Color{})
	_ MenuOption = MenuItems()
	_ MenuOption = MenuLabel("")
	_ MenuOption = MenuOnItemActivated(nil)
	_ MenuOption = MenuOnDismissed(nil)
	_ MenuOption = MenuOnOpenChange(nil)
	_ MenuOption = MenuOnHorizontalNavigate(nil)
	_ MenuOption = MenuAnchor(nil)
	_ MenuOption = debugNameOption("")
)

type menuRow struct {
	el        *wenyi.Element
	itemIndex int
	disabled  bool
	separator bool
}

type menuPanel struct {
	level        int
	itemsPath    []int
	parent       *menuPanel
	parentIndex  int
	popup        *wenyi.Element
	list         *wenyi.Element
	rows         []*menuRow
	rowHeights   []float32
	rowTops      []float32
	totalRows    float32
	listHeight   float32
	scrollOffset float32
	popupW       float32
	outerH       float32
	rect         wenyi.Rect
	active       int
	submenu      *menuPanel
	submenuIndex int
}

type menuLayoutInfo struct {
	rowHeights []float32
	rowTops    []float32
	total      float32
	hasLeading bool
	hasSubmenu bool
}

func cloneMenuItem(item MenuItem) MenuItem {
	out := item
	if out.Checked && !out.Radio {
		out.Checkable = true
	}
	if len(item.Submenu) > 0 {
		out.Submenu = make([]MenuItem, len(item.Submenu))
		for i := range item.Submenu {
			out.Submenu[i] = cloneMenuItem(item.Submenu[i])
		}
	} else {
		out.Submenu = nil
	}
	return out
}

func cloneMenuItems(items []MenuItem) []MenuItem {
	if len(items) == 0 {
		return nil
	}
	out := make([]MenuItem, len(items))
	for i := range items {
		out[i] = cloneMenuItem(items[i])
	}
	return out
}

func menuSliceAt(items []MenuItem, path []int) []MenuItem {
	cur := items
	for _, idx := range path {
		if idx < 0 || idx >= len(cur) {
			return nil
		}
		if len(cur[idx].Submenu) == 0 {
			return nil
		}
		cur = cur[idx].Submenu
	}
	return cur
}

func menuItemAt(items []MenuItem, path []int) (MenuItem, bool) {
	if len(path) == 0 {
		return MenuItem{}, false
	}
	slice := menuSliceAt(items, path[:len(path)-1])
	idx := path[len(path)-1]
	if idx < 0 || idx >= len(slice) {
		return MenuItem{}, false
	}
	return slice[idx], true
}

func applyMenuActivation(items []MenuItem, path []int) {
	if len(path) == 0 {
		return
	}
	slice := menuSliceAt(items, path[:len(path)-1])
	idx := path[len(path)-1]
	if idx < 0 || idx >= len(slice) {
		return
	}
	item := &slice[idx]
	if item.Disabled || item.Separator {
		return
	}
	if item.Radio {
		for i := range slice {
			if slice[i].Radio {
				slice[i].Checked = i == idx
			}
		}
		return
	}
	if item.Checkable {
		item.Checked = !item.Checked
	}
}

func menuItemInteractive(item MenuItem) bool {
	return !item.Separator && !item.Disabled
}

func menuItemLabel(item MenuItem) string {
	if item.Label != "" {
		return item.Label
	}
	return item.A11yName
}

func menuItemPathKey(path []int) string {
	if len(path) == 0 {
		return ""
	}
	parts := make([]string, len(path))
	for i, idx := range path {
		parts[i] = itoa(idx)
	}
	return strings.Join(parts, ".")
}

func measureMenuItems(items []MenuItem, itemSpec MenuSize, metrics MenuMetrics, itemHeight, fontSize, captionSize, borderW float32) (float32, menuLayoutInfo) {
	hasLeading := false
	hasSubmenu := false
	for _, item := range items {
		if item.Separator {
			continue
		}
		if item.Radio || item.Checkable || item.Checked || item.Icon != "" {
			hasLeading = true
		}
		if len(item.Submenu) > 0 {
			hasSubmenu = true
		}
	}
	info := menuLayoutInfo{
		rowHeights: make([]float32, len(items)),
		rowTops:    make([]float32, len(items)),
		hasLeading: hasLeading,
		hasSubmenu: hasSubmenu,
	}
	maxContent := float32(0)
	total := float32(0)
	for i, item := range items {
		h := itemHeight
		if item.Separator {
			h = metrics.SeparatorHeight
			if h <= 0 {
				h = 9
			}
		} else {
			w := 2 * itemSpec.PaddingH
			if hasLeading {
				w += itemSpec.IconSize + itemSpec.IconGap
			}
			w += estimateTextWidth(menuItemLabel(item), fontSize)
			if item.Accelerator != "" {
				w += itemSpec.IconGap + estimateTextWidth(item.Accelerator, captionSize)
			}
			if hasSubmenu {
				w += itemSpec.IconGap + metrics.SubmenuChevronSize
			}
			if w > maxContent {
				maxContent = w
			}
		}
		info.rowHeights[i] = h
		info.rowTops[i] = total
		total += h
	}
	if maxContent <= 0 {
		maxContent = 2 * itemSpec.PaddingH
	}
	info.total = total
	naturalW := maxContent + 2*(metrics.PopupPadding+borderW)
	return naturalW, info
}

func findFocusedElement(root *wenyi.Element) *wenyi.Element {
	if root == nil || !root.Valid() {
		return nil
	}
	if root.Focused() {
		return root
	}
	children, err := root.Children()
	if err != nil {
		return nil
	}
	for _, child := range children {
		if found := findFocusedElement(child); found != nil {
			return found
		}
	}
	return nil
}

// Menu builds a generic WinUI 3 / Fluent 2 popup menu with icons, display
// accelerators, separators, disabled rows, checkable and radio rows, nested
// submenus, typeahead and arrow/Home/End/Enter/Escape navigation, focus
// restoration and viewport clamping/flipping. Popups are mounted under the
// scene root with the documented public absolute-layout fallback until wenyi
// exposes a generic overlay primitive.
func (k *Kit) Menu(parent *wenyi.Element, opts ...MenuOption) *Menu {
	props := MenuProps{Label: "Menu", Size: SizeMedium}
	for _, opt := range opts {
		if opt != nil {
			opt.applyMenu(&props)
		}
	}
	return k.buildMenu(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildMenu(parent *wenyi.Element, props MenuProps, fonts *runtimeFonts) *Menu {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "menu", props.DebugName)
	root := wenyi.NewContainer(parent, wenyi.NewStyle().Display(wenyi.DisplayNone))
	setElementDebugName(root, debugRoot)
	wrapper := &Menu{el: root}
	if root == nil || !root.Valid() || root.Err() != nil {
		wrapper.openFn = func() bool { return false }
		wrapper.openAtFn = func(float32, float32) error { return wrapper.invalid("fluent.Menu.OpenAt") }
		wrapper.openAtNoFocusFn = func(float32, float32) error { return wrapper.invalid("fluent.Menu.OpenAt") }
		wrapper.openBelowFn = func(*wenyi.Element) error { return wrapper.invalid("fluent.Menu.OpenBelow") }
		wrapper.openBelowNoFocusFn = func(*wenyi.Element) error { return wrapper.invalid("fluent.Menu.OpenBelow") }
		wrapper.openBelowLastFn = func(*wenyi.Element) error { return wrapper.invalid("fluent.Menu.OpenBelowLast") }
		wrapper.closeFn = func() error { return wrapper.invalid("fluent.Menu.Close") }
		wrapper.dismissFn = func() error { return wrapper.invalid("fluent.Menu.Dismiss") }
		wrapper.setItemsFn = func([]MenuItem) error { return wrapper.invalid("fluent.Menu.SetItems") }
		wrapper.itemsFn = func() []MenuItem { return nil }
		wrapper.itemCountFn = func() int { return 0 }
		wrapper.itemAtFn = func([]int) (MenuItem, bool) { return MenuItem{}, false }
		wrapper.activePathFn = func() []int { return nil }
		return wrapper
	}

	size := normalizeSize(props.Size)
	metrics := k.design.Metrics.Menu
	itemSpec := metrics.For(size)
	itemRoleSpec := Typography(itemSpec.Role)
	fontSize := itemRoleSpec.FontSize
	lineHeight := itemRoleSpec.LineHeight
	captionSize := Typography(Caption1).FontSize
	if metrics.SubmenuChevronSize <= 0 {
		metrics.SubmenuChevronSize = 12
	}
	if metrics.SeparatorHeight <= 0 {
		metrics.SeparatorHeight = 9
	}
	if metrics.PopupPadding < 0 {
		metrics.PopupPadding = 0
	}

	label := props.Label
	if label == "" {
		label = "Menu"
	}
	background := p.Background1
	if props.Background != (wenyi.Color{}) {
		background = props.Background
	}
	borderColor := p.Stroke2
	if props.BorderColor != (wenyi.Color{}) {
		borderColor = props.BorderColor
	}
	borderW := metrics.BorderWidth
	if props.borderSet {
		borderW = props.BorderWidth
	} else if props.BorderWidth > 0 {
		borderW = props.BorderWidth
	}
	if borderW < 0 {
		borderW = 0
	}
	radius := metrics.Radius
	if props.radiusSet {
		radius = props.Radius
	} else if props.Radius > 0 {
		radius = props.Radius
	}
	itemHeight := itemSpec.ItemHeight
	if props.ItemHeight > 0 {
		itemHeight = props.ItemHeight
	}
	baseTextColor := p.Foreground1
	hoverTextColor := p.Foreground1Hover
	pressedTextColor := p.Foreground1Pressed
	if props.TextColor != (wenyi.Color{}) {
		baseTextColor = props.TextColor
		hoverTextColor = props.TextColor
		pressedTextColor = props.TextColor
	}
	activateCb := props.OnItemActivated
	dismissCb := props.OnDismissed
	openCb := props.OnOpenChange
	horizontalCb := props.OnHorizontalNavigate

	rootItems := cloneMenuItems(props.Items)

	var (
		open            bool
		rootEl          *wenyi.Element
		panels          []*menuPanel
		stalePopups     []*wenyi.Element
		outsideSub      *wenyi.Subscription
		keySub          *wenyi.Subscription
		overlayReg      *overlayRegistration
		focusItemOnOpen bool
		restoreEl       *wenyi.Element
		activePath      []int
		typeBuffer      string
		typeAt          time.Time
		closeAll        func(restoreFocus, dismiss, fromCallback bool)
		closeSubmenu    func(panel *menuPanel, restoreParentFocus, fromCallback bool)
		openSubmenu     func(panel *menuPanel, idx int, focus bool)
		activateItem    func(panel *menuPanel, idx int)
		setActive       func(panel *menuPanel, idx int, focus bool)
		ensureVisible   func(panel *menuPanel, idx int)
		applyScroll     func(panel *menuPanel)
		focusFirst      func(panel *menuPanel)
		focusLast       func(panel *menuPanel)
		buildPanel      func(panel *menuPanel, viewport wenyi.Rect, x, y, w, outerH, listH float32)
		retirePopup     func(popup *wenyi.Element, fromCallback bool)
		handleKey       func(panel *menuPanel, ev wenyi.Event)
		runTypeahead    func(panel *menuPanel, r rune)
	)

	cleanupStale := func() {
		if len(stalePopups) == 0 {
			return
		}
		kept := stalePopups[:0]
		for _, popup := range stalePopups {
			if popup == nil || !popup.Valid() {
				continue
			}
			if err := popup.Destroy(); err != nil {
				hideElementTree(popup)
				kept = append(kept, popup)
			}
		}
		stalePopups = kept
	}

	retirePopup = func(popup *wenyi.Element, fromCallback bool) {
		if popup == nil || !popup.Valid() {
			return
		}
		if fromCallback {
			hideElementTree(popup)
			stalePopups = append(stalePopups, popup)
			return
		}
		if err := popup.Destroy(); err != nil {
			hideElementTree(popup)
			stalePopups = append(stalePopups, popup)
		}
	}

	popupWidth := func(naturalW float32, viewport wenyi.Rect, isRoot bool) float32 {
		minW := metrics.MinWidth
		if props.MinWidth > 0 {
			minW = props.MinWidth
		}
		maxW := metrics.MaxWidth
		if props.MaxWidth > 0 {
			maxW = props.MaxWidth
		}
		w := naturalW
		if isRoot && props.Width > 0 {
			w = props.Width
		} else {
			if w < minW {
				w = minW
			}
			if maxW > 0 && w > maxW {
				w = maxW
			}
		}
		avail := viewport.W - 2*dropdownPopupMargin
		if avail > 0 && w > avail {
			w = avail
		}
		if w < 0 {
			w = 0
		}
		return w
	}

	placeRoot := func(viewport wenyi.Rect, w, outerH float32, anchorRect *wenyi.Rect, pointX, pointY float32) (float32, float32) {
		margin := dropdownPopupMargin
		gap := metrics.SubmenuGap
		clampX := func(x float32) float32 {
			if x+w > viewport.X+viewport.W-margin {
				x = viewport.X + viewport.W - margin - w
			}
			if x < viewport.X+margin {
				x = viewport.X + margin
			}
			return x
		}
		clampY := func(y float32) float32 {
			if y+outerH > viewport.Y+viewport.H-margin {
				y = viewport.Y + viewport.H - margin - outerH
			}
			if y < viewport.Y+margin {
				y = viewport.Y + margin
			}
			return y
		}
		if anchorRect != nil {
			ar := *anchorRect
			spaceBelow := viewport.Y + viewport.H - (ar.Y + ar.H) - gap - margin
			spaceAbove := ar.Y - viewport.Y - gap - margin
			placeBelow := outerH <= spaceBelow || spaceBelow >= spaceAbove
			x := clampX(ar.X)
			y := ar.Y + ar.H + gap
			if !placeBelow {
				y = ar.Y - gap - outerH
			}
			return x, clampY(y)
		}
		x := pointX
		y := pointY
		if x+w > viewport.X+viewport.W-margin {
			x = pointX - w
		}
		x = clampX(x)
		if y+outerH > viewport.Y+viewport.H-margin {
			y = pointY - outerH
		}
		y = clampY(y)
		return x, y
	}

	setRowExpanded := func(panel *menuPanel, idx int, expanded bool) {
		if panel == nil || idx < 0 || idx >= len(panel.rows) {
			return
		}
		row := panel.rows[idx]
		if row == nil || row.el == nil || !row.el.Valid() || row.separator {
			return
		}
		if expanded {
			setButtonA11yFlags(row.el, wenyi.A11yFlagExpanded, 0)
		} else {
			setButtonA11yFlags(row.el, 0, wenyi.A11yFlagExpanded)
		}
	}

	applyScroll = func(panel *menuPanel) {
		if panel == nil || panel.list == nil || !panel.list.Valid() {
			return
		}
		style := wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			WidthPercent(100).
			FlexShrink(0).
			Height(panel.totalRows)
		if panel.scrollOffset != 0 {
			style = style.Transform(1, 0, 0, 1, 0, -panel.scrollOffset)
		}
		_ = panel.list.SetStyle(style)
	}

	ensureVisible = func(panel *menuPanel, idx int) {
		if panel == nil || panel.listHeight <= 0 || len(panel.rowHeights) == 0 || idx < 0 || idx >= len(panel.rowTops) {
			return
		}
		if panel.totalRows <= panel.listHeight {
			if panel.scrollOffset != 0 {
				panel.scrollOffset = 0
				applyScroll(panel)
			}
			return
		}
		top := panel.rowTops[idx]
		bottom := top + panel.rowHeights[idx]
		off := panel.scrollOffset
		if top < off {
			off = top
		}
		if bottom > off+panel.listHeight {
			off = bottom - panel.listHeight
		}
		maxOff := panel.totalRows - panel.listHeight
		if off > maxOff {
			off = maxOff
		}
		if off < 0 {
			off = 0
		}
		if off != panel.scrollOffset {
			panel.scrollOffset = off
			applyScroll(panel)
		}
	}

	setActive = func(panel *menuPanel, idx int, focus bool) {
		if panel == nil || idx < 0 || idx >= len(panel.rows) {
			return
		}
		row := panel.rows[idx]
		if row == nil || row.separator || row.disabled {
			return
		}
		panel.active = idx
		if focus && row.el != nil && row.el.Valid() {
			_ = row.el.Focus()
		}
		activePath = append(append([]int(nil), panel.itemsPath...), idx)
		ensureVisible(panel, idx)
	}

	focusFirst = func(panel *menuPanel) {
		if panel == nil {
			return
		}
		items := menuSliceAt(rootItems, panel.itemsPath)
		for i := range items {
			if menuItemInteractive(items[i]) {
				setActive(panel, i, true)
				return
			}
		}
		panel.active = -1
		activePath = nil
		if panel.popup != nil && panel.popup.Valid() {
			_ = panel.popup.SetFocusable(true)
			_ = panel.popup.Focus()
		}
	}

	focusLast = func(panel *menuPanel) {
		if panel == nil {
			return
		}
		items := menuSliceAt(rootItems, panel.itemsPath)
		for i := len(items) - 1; i >= 0; i-- {
			if menuItemInteractive(items[i]) {
				setActive(panel, i, true)
				return
			}
		}
		focusFirst(panel)
	}

	runTypeahead = func(panel *menuPanel, r rune) {
		if panel == nil {
			return
		}
		now := time.Now()
		if now.Sub(typeAt) > 700*time.Millisecond {
			typeBuffer = ""
		}
		typeAt = now
		typeBuffer += string(r)
		items := menuSliceAt(rootItems, panel.itemsPath)
		search := func(q string) int {
			if q == "" || len(items) == 0 {
				return -1
			}
			start := panel.active
			if start < 0 || start >= len(items) {
				start = -1
			}
			for step := 1; step <= len(items); step++ {
				idx := (start + step) % len(items)
				if !menuItemInteractive(items[idx]) {
					continue
				}
				if strings.HasPrefix(strings.ToLower(menuItemLabel(items[idx])), q) {
					return idx
				}
			}
			return -1
		}
		query := strings.ToLower(typeBuffer)
		match := search(query)
		if match < 0 && len(query) > 1 {
			typeBuffer = string(r)
			query = strings.ToLower(typeBuffer)
			match = search(query)
		}
		if match >= 0 {
			setActive(panel, match, true)
		}
	}

	buildPanel = func(panel *menuPanel, viewport wenyi.Rect, x, y, w, outerH, listH float32) {
		if panel == nil || rootEl == nil || !rootEl.Valid() {
			return
		}
		items := menuSliceAt(rootItems, panel.itemsPath)
		_, info := measureMenuItems(items, itemSpec, metrics, itemHeight, fontSize, captionSize, borderW)
		panelPrefix := debugRoot
		popupDebug := debugRoot + ".popup"
		if len(panel.itemsPath) > 0 {
			panelPrefix = debugRoot + ".submenu[" + menuItemPathKey(panel.itemsPath) + "]"
			popupDebug = panelPrefix
		}
		popupStyle := wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			Absolute().
			Left(x - viewport.X).
			Top(y - viewport.Y).
			Width(w).
			Height(outerH).
			Padding(metrics.PopupPadding).
			Background(background).
			BorderWidth(borderW).
			BorderColor(borderColor).
			Radius(radius).
			Clip().
			ZIndex(dropdownZIndex + int32(panel.level))
		popupStyle = p.applyShadow(popupStyle, metrics.Elevation)
		popup := wenyi.NewColumn(rootEl, popupStyle)
		setElementDebugName(popup, popupDebug)
		// Keeping the popup itself focusable gives clicks on disabled rows,
		// separators or surface padding a valid focus target inside the menu so
		// Escape/arrow keys keep working instead of clearing focus to the scene.
		_ = popup.SetFocusable(true)
		panelLabel := label
		if len(panel.itemsPath) > 0 {
			if parentItem, ok := menuItemAt(rootItems, panel.itemsPath); ok {
				if name := menuItemLabel(parentItem); name != "" {
					panelLabel = name
				}
			}
		}
		_ = popup.SetA11y(wenyi.A11yRoleMenu, panelLabel, "")
		list := wenyi.NewColumn(popup, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			WidthPercent(100).
			FlexShrink(0).
			Height(info.total))
		setElementDebugName(list, panelPrefix+".list")

		rows := make([]*menuRow, len(items))
		chevronLineHeight := lineHeight
		for idx, item := range items {
			idx := idx
			item := item
			debugItem := panelPrefix + ".item[" + itoa(idx) + "]"
			if item.Separator {
				wrap := wenyi.NewRow(list, wenyi.NewStyle().
					Display(wenyi.DisplayRow).
					AlignItems(wenyi.AlignCenter).
					WidthPercent(100).
					Height(info.rowHeights[idx]).
					PaddingTRBL(0, metrics.SeparatorInset, 0, metrics.SeparatorInset).
					FlexShrink(0))
				sepDebug := panelPrefix + ".separator[" + itoa(idx) + "]"
				setElementDebugName(wrap, sepDebug)
				line := wenyi.NewContainer(wrap, wenyi.NewStyle().
					Display(wenyi.DisplayBlock).
					FlexGrow(1).
					Height(StrokeThin).
					Background(p.Stroke2))
				setElementDebugName(line, sepDebug+".line")
				_ = wrap.SetA11y(wenyi.A11yRoleNone, "", "")
				_ = wrap.SetMany(map[wenyi.Property]wenyi.Value{
					wenyi.PropA11yFlags: wenyi.UintValue(uint64(wenyi.A11yFlagHidden)),
				})
				rows[idx] = &menuRow{el: wrap, itemIndex: idx, separator: true}
				continue
			}

			itemEnabled := !item.Disabled
			isRadio := item.Radio
			isCheckable := item.Checkable || item.Radio
			checked := isCheckable && item.Checked
			hasSub := len(item.Submenu) > 0
			rowStyle := wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyStart).
				Gap(0).
				WidthPercent(100).
				Height(info.rowHeights[idx]).
				PaddingTRBL(0, itemSpec.PaddingH, 0, itemSpec.PaddingH).
				Background(clearFill).
				BorderWidth(1).
				BorderColor(clearStroke).
				Radius(RadiusMedium).
				FlexShrink(0)
			if itemEnabled {
				rowStyle = rowStyle.Cursor(wenyi.CursorHand)
			}
			fg := baseTextColor
			secondaryFg := p.Foreground2
			checkFg := p.CompoundBrandForeground1
			if !itemEnabled {
				fg = p.ForegroundDisabled
				secondaryFg = p.ForegroundDisabled
				checkFg = p.ForegroundDisabled
			}
			rowTS := roleStyle(itemSpec.Role, fg, fonts)
			itemBtn := wenyi.NewButton(list, "", rowStyle, rowTS)
			setElementDebugName(itemBtn, debugItem)
			_ = itemBtn.SetTextStyle(rowTS)
			_ = itemBtn.SetHoverStyle(rowStyle.Background(p.SubtleBackgroundHover))
			_ = itemBtn.SetPressedStyle(rowStyle.Background(p.SubtleBackgroundPressed))
			_ = itemBtn.SetStateStyle(wenyi.StateFocus, rowStyle.BorderColor(p.StrokeFocus2))
			_ = itemBtn.SetDisabledStyle(rowStyle.Background(clearFill))
			attachWinUIFocusRing(itemBtn, p.StrokeFocus2, p.StrokeFocus1, RadiusMedium,
				-(itemSpec.PaddingH + 1), -1, debugItem)
			if item.Disabled {
				_ = itemBtn.SetEnabled(false)
			}
			content := wenyi.NewRow(itemBtn, wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyStart).
				Gap(itemSpec.IconGap).
				FlexGrow(1).
				FlexShrink(1))
			setElementDebugName(content, debugItem+".content")

			var (
				leadingIcon *iconElement
				checkIcon   *iconElement
				radioCanvas *wenyi.Canvas
				chevron     *iconElement
				labelEl     *wenyi.Element
				accelEl     *wenyi.Element
			)
			if info.hasLeading {
				switch {
				case isRadio:
					radioCanvas = newNamedCanvas(content, wenyi.NewStyle().
						Display(wenyi.DisplayBlock).
						Width(itemSpec.IconSize).Height(itemSpec.IconSize).
						FlexShrink(0), debugItem+".radio")
				case checked:
					checkIcon = k.newIconElement(content, IconCheckmark, IconVariantRegular,
						itemSpec.IconSize, lineHeight, checkFg,
						wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
						fonts, debugItem+".check")
				case item.Icon != "":
					leadingIcon = k.newIconElement(content, item.Icon, IconVariantRegular,
						itemSpec.IconSize, lineHeight, fg,
						wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
						fonts, debugItem+".icon")
				default:
					spacer := wenyi.NewContainer(content, wenyi.NewStyle().
						Display(wenyi.DisplayBlock).
						Width(itemSpec.IconSize).Height(itemSpec.IconSize).
						FlexShrink(0))
					setElementDebugName(spacer, debugItem+".spacer")
				}
			}
			labelEl = wenyi.NewText(content, menuItemLabel(item),
				wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexGrow(1).FlexShrink(1),
				roleStyle(itemSpec.Role, fg, fonts))
			setElementDebugName(labelEl, debugItem+".label")
			if item.Accelerator != "" {
				accelEl = wenyi.NewText(content, item.Accelerator,
					wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
					roleStyle(Caption1, secondaryFg, fonts))
				setElementDebugName(accelEl, debugItem+".accelerator")
			}
			if info.hasSubmenu {
				if hasSub {
					chevron = k.newIconElement(content, IconChevronRight, IconVariantRegular,
						metrics.SubmenuChevronSize, chevronLineHeight, secondaryFg,
						wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
						fonts, debugItem+".chevron")
				} else {
					chevSpacer := wenyi.NewContainer(content, wenyi.NewStyle().
						Display(wenyi.DisplayBlock).
						Width(metrics.SubmenuChevronSize).Height(metrics.SubmenuChevronSize).
						FlexShrink(0))
					setElementDebugName(chevSpacer, debugItem+".chevron-spacer")
				}
			}

			hovered, pressed := false, false
			updateColors := func() {
				textC := fg
				secC := secondaryFg
				iconC := fg
				checkC := checkFg
				if itemEnabled {
					switch {
					case pressed:
						textC = pressedTextColor
						secC = p.Foreground2Pressed
						iconC = pressedTextColor
						checkC = p.CompoundBrandForeground1Pressed
					case hovered:
						textC = hoverTextColor
						secC = p.Foreground2Hover
						iconC = hoverTextColor
						checkC = p.CompoundBrandForeground1Hover
					}
				}
				_ = labelEl.SetTextStyle(roleStyle(itemSpec.Role, textC, fonts))
				if accelEl != nil {
					_ = accelEl.SetTextStyle(roleStyle(Caption1, secC, fonts))
				}
				if leadingIcon != nil {
					leadingIcon.SetColor(iconC)
				}
				if checkIcon != nil {
					checkIcon.SetColor(checkC)
				}
				if chevron != nil {
					chevron.SetColor(secC)
				}
				if radioCanvas != nil {
					ring, dot := radioColors(p, checked, hovered, pressed, itemEnabled)
					_ = radioCanvas.Update(func(d *wenyi.CanvasDraw) {
						c := itemSpec.IconSize * 0.5
						radius := c - 0.75
						if radius < 1 {
							radius = 1
						}
						overlayStrokeCircle(d, c, c, radius, 1.5, ring)
						if checked {
							overlayFillCircle(d, c, c, itemSpec.IconSize*0.3125, dot)
						}
					})
				}
			}
			updateColors()

			_, _ = itemBtn.OnHoverChange(func(v bool) {
				hovered = v
				updateColors()
				if v && itemEnabled {
					if panel.active != idx {
						setActive(panel, idx, false)
					}
					if hasSub {
						openSubmenu(panel, idx, false)
					} else if panel.submenu != nil {
						closeSubmenu(panel, true, true)
					}
				}
			})
			_, _ = itemBtn.OnPressedChange(func(v bool) {
				pressed = v
				updateColors()
			})
			_, _ = itemBtn.OnActivate(func(wenyi.Event) {
				if !open || item.Disabled {
					return
				}
				if hasSub {
					openSubmenu(panel, idx, true)
					return
				}
				activateItem(panel, idx)
			})

			a11yName := item.A11yName
			if a11yName == "" {
				a11yName = item.Label
			}
			if a11yName == "" {
				a11yName = "Menu item"
			}
			_ = itemBtn.SetA11y(wenyi.A11yRoleMenuItem, a11yName, item.Accelerator)
			flags := uint32(0)
			if itemEnabled {
				flags |= wenyi.A11yFlagFocusable
			} else {
				flags |= wenyi.A11yFlagDisabled
			}
			if isCheckable && checked {
				flags |= wenyi.A11yFlagChecked
			}
			setButtonA11yFlags(itemBtn, flags,
				wenyi.A11yFlagDisabled|wenyi.A11yFlagChecked|wenyi.A11yFlagExpanded|wenyi.A11yFlagFocusable)

			rows[idx] = &menuRow{el: itemBtn, itemIndex: idx, disabled: item.Disabled}
		}

		panel.popup = popup
		panel.list = list
		panel.rows = rows
		panel.rowHeights = info.rowHeights
		panel.rowTops = info.rowTops
		panel.totalRows = info.total
		panel.listHeight = listH
		if panel.listHeight > info.total {
			panel.listHeight = info.total
		}
		panel.popupW = w
		panel.outerH = outerH
		panel.rect = wenyi.Rect{X: x, Y: y, W: w, H: outerH}
		panel.scrollOffset = 0
		panel.active = -1
		panel.submenu = nil
		panel.submenuIndex = -1
		applyScroll(panel)
		_, _ = popup.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventWheel, func(ev wenyi.Event) {
			if isCapturePhase(ev) || panel.listHeight <= 0 || panel.totalRows <= panel.listHeight {
				return
			}
			maxOff := panel.totalRows - panel.listHeight
			panel.scrollOffset += ev.DeltaY * 24
			if panel.scrollOffset < 0 {
				panel.scrollOffset = 0
			}
			if panel.scrollOffset > maxOff {
				panel.scrollOffset = maxOff
			}
			applyScroll(panel)
		})
	}

	handleKey = func(panel *menuPanel, ev wenyi.Event) {
		if isCapturePhase(ev) || !open || panel == nil {
			return
		}
		items := menuSliceAt(rootItems, panel.itemsPath)
		firstEnabled := func() int {
			for i := range items {
				if menuItemInteractive(items[i]) {
					return i
				}
			}
			return -1
		}
		lastEnabled := func() int {
			for i := len(items) - 1; i >= 0; i-- {
				if menuItemInteractive(items[i]) {
					return i
				}
			}
			return -1
		}
		nextEnabled := func(from, dir int) int {
			for i := from + dir; i >= 0 && i < len(items); i += dir {
				if menuItemInteractive(items[i]) {
					return i
				}
			}
			return -1
		}
		switch ev.Key {
		case 40: // Down
			if panel.submenu != nil {
				closeSubmenu(panel, false, true)
			}
			if panel.active < 0 {
				if first := firstEnabled(); first >= 0 {
					setActive(panel, first, true)
				}
			} else if next := nextEnabled(panel.active, 1); next >= 0 {
				setActive(panel, next, true)
			}
		case 38: // Up
			if panel.submenu != nil {
				closeSubmenu(panel, false, true)
			}
			if panel.active < 0 {
				if last := lastEnabled(); last >= 0 {
					setActive(panel, last, true)
				}
			} else if prev := nextEnabled(panel.active, -1); prev >= 0 {
				setActive(panel, prev, true)
			}
		case 36: // Home
			if panel.submenu != nil {
				closeSubmenu(panel, false, true)
			}
			if first := firstEnabled(); first >= 0 {
				setActive(panel, first, true)
			}
		case 35: // End
			if panel.submenu != nil {
				closeSubmenu(panel, false, true)
			}
			if last := lastEnabled(); last >= 0 {
				setActive(panel, last, true)
			}
		case 39: // Right
			if panel.active >= 0 && panel.active < len(items) {
				item := items[panel.active]
				if menuItemInteractive(item) && len(item.Submenu) > 0 {
					openSubmenu(panel, panel.active, true)
				} else if panel.parent == nil && horizontalCb != nil {
					horizontalCb(1)
				}
			} else if panel.parent == nil && horizontalCb != nil {
				horizontalCb(1)
			}
		case 37: // Left
			if panel.parent != nil {
				closeSubmenu(panel.parent, true, true)
			} else if panel.submenu != nil {
				closeSubmenu(panel, true, true)
			} else if horizontalCb != nil {
				horizontalCb(-1)
			}
		case 27: // Escape
			if panel.parent != nil {
				closeSubmenu(panel.parent, true, true)
			} else if panel.submenu != nil {
				closeSubmenu(panel, true, true)
			} else {
				closeAll(true, true, true)
			}
		case wenyi.KeyTab:
			closeAll(true, true, true)
		default:
			if r := typeaheadRune(ev.Key); r != 0 {
				if panel.submenu != nil {
					closeSubmenu(panel, false, true)
				}
				runTypeahead(panel, r)
			}
		}
	}

	closeSubmenu = func(panel *menuPanel, restoreParentFocus, fromCallback bool) {
		if panel == nil || panel.submenu == nil {
			return
		}
		sub := panel.submenu
		for i, p := range panels {
			if p == sub {
				panels = panels[:i]
				break
			}
		}
		var retireTree func(p *menuPanel)
		retireTree = func(p *menuPanel) {
			if p == nil {
				return
			}
			if p.submenu != nil {
				retireTree(p.submenu)
				p.submenu = nil
				p.submenuIndex = -1
			}
			if p.popup != nil {
				retirePopup(p.popup, fromCallback)
				p.popup = nil
			}
		}
		retireTree(sub)
		idx := panel.submenuIndex
		panel.submenu = nil
		panel.submenuIndex = -1
		if idx >= 0 {
			setRowExpanded(panel, idx, false)
		}
		typeBuffer = ""
		if restoreParentFocus && panel.active >= 0 && panel.active < len(panel.rows) {
			row := panel.rows[panel.active]
			if row != nil && row.el != nil && row.el.Valid() && !row.disabled && !row.separator {
				_ = row.el.Focus()
				activePath = append(append([]int(nil), panel.itemsPath...), panel.active)
			}
		}
	}

	openSubmenu = func(panel *menuPanel, idx int, focus bool) {
		if !open || panel == nil || panel.popup == nil || !panel.popup.Valid() {
			return
		}
		items := menuSliceAt(rootItems, panel.itemsPath)
		if idx < 0 || idx >= len(items) {
			return
		}
		item := items[idx]
		if !menuItemInteractive(item) || len(item.Submenu) == 0 {
			return
		}
		if panel.submenu != nil {
			if panel.submenuIndex == idx {
				if focus {
					focusFirst(panel.submenu)
				}
				return
			}
			closeSubmenu(panel, false, true)
		}
		if rootEl == nil || !rootEl.Valid() {
			return
		}
		viewport, err := rootEl.Layout()
		if err != nil || viewport.W <= 0 || viewport.H <= 0 {
			return
		}
		naturalW, subInfo := measureMenuItems(item.Submenu, itemSpec, metrics, itemHeight, fontSize, captionSize, borderW)
		w := popupWidth(naturalW, viewport, false)
		chrome := 2 * (metrics.PopupPadding + borderW)
		maxOuter := viewport.H - 2*dropdownPopupMargin
		if maxOuter < 0 {
			maxOuter = 0
		}
		outerH := subInfo.total + chrome
		if outerH > maxOuter {
			outerH = maxOuter
		}
		listH := outerH - chrome
		if listH < 0 {
			listH = 0
		}
		if listH > subInfo.total {
			listH = subInfo.total
		}
		rowH := itemHeight
		if idx < len(panel.rowHeights) {
			rowH = panel.rowHeights[idx]
		}
		rowTop := float32(0)
		if idx < len(panel.rowTops) {
			rowTop = panel.rowTops[idx]
		}
		itemRect := wenyi.Rect{
			X: panel.rect.X + metrics.PopupPadding + borderW,
			Y: panel.rect.Y + metrics.PopupPadding + borderW + rowTop - panel.scrollOffset,
			W: panel.rect.W - 2*(metrics.PopupPadding+borderW),
			H: rowH,
		}
		if itemRect.W < 0 {
			itemRect.W = 0
		}
		gap := metrics.SubmenuGap
		margin := dropdownPopupMargin
		x := itemRect.X + itemRect.W + gap
		if x+w > viewport.X+viewport.W-margin {
			x = itemRect.X - gap - w
		}
		if x < viewport.X+margin {
			x = viewport.X + margin
		}
		if x+w > viewport.X+viewport.W-margin {
			x = viewport.X + viewport.W - margin - w
		}
		if x < viewport.X+margin {
			x = viewport.X + margin
		}
		y := itemRect.Y - (metrics.PopupPadding + borderW)
		if y+outerH > viewport.Y+viewport.H-margin {
			y = viewport.Y + viewport.H - margin - outerH
		}
		if y < viewport.Y+margin {
			y = viewport.Y + margin
		}
		if y+outerH > viewport.Y+viewport.H-margin {
			y = viewport.Y + viewport.H - margin - outerH
		}
		if y < viewport.Y {
			y = viewport.Y
		}
		subPanel := &menuPanel{
			level:        panel.level + 1,
			itemsPath:    append(append([]int(nil), panel.itemsPath...), idx),
			parent:       panel,
			parentIndex:  idx,
			active:       -1,
			submenuIndex: -1,
		}
		buildPanel(subPanel, viewport, x, y, w, outerH, listH)
		if subPanel.popup == nil || !subPanel.popup.Valid() {
			return
		}
		panel.submenu = subPanel
		panel.submenuIndex = idx
		panels = append(panels, subPanel)
		appendOverlaySurface(overlayReg, subPanel.popup)
		setRowExpanded(panel, idx, true)
		typeBuffer = ""
		if focus {
			focusFirst(subPanel)
		} else if panel.active != idx {
			setActive(panel, idx, false)
		}
	}

	closeAll = func(restoreFocus, dismiss, fromCallback bool) {
		if !open && len(panels) == 0 {
			return
		}
		wasOpen := open
		open = false
		unregisterOverlay(overlayReg)
		overlayReg = nil
		if outsideSub != nil {
			_ = outsideSub.Close()
			outsideSub = nil
		}
		if keySub != nil {
			_ = keySub.Close()
			keySub = nil
		}
		for i := len(panels) - 1; i >= 0; i-- {
			panel := panels[i]
			if panel == nil {
				continue
			}
			if panel.popup != nil {
				retirePopup(panel.popup, fromCallback)
				panel.popup = nil
			}
			panel.submenu = nil
			panel.submenuIndex = -1
		}
		panels = nil
		activePath = nil
		typeBuffer = ""
		if restoreFocus && restoreEl != nil && restoreEl.Valid() {
			_ = restoreEl.Focus()
		}
		restoreEl = nil
		if wasOpen && openCb != nil {
			openCb(false)
		}
		if wasOpen && dismiss && dismissCb != nil {
			dismissCb()
		}
	}

	activateItem = func(panel *menuPanel, idx int) {
		if !open || panel == nil {
			return
		}
		path := append(append([]int(nil), panel.itemsPath...), idx)
		applyMenuActivation(rootItems, path)
		closeAll(true, false, true)
		if activateCb != nil {
			activateCb(path)
		}
	}

	openRoot := func(anchor *wenyi.Element, pointX, pointY float32, op string, preferLast bool, focusItem bool) error {
		cleanupStale()
		if open {
			closeAll(false, false, false)
		}
		rootEl = findSceneRoot(root)
		if rootEl == nil || !rootEl.Valid() {
			return &wenyi.Error{
				Op:      op,
				Status:  wenyi.StatusInvalidState,
				Message: "fluent menu is not attached to a scene",
			}
		}
		viewport, err := rootEl.Layout()
		if err != nil || viewport.W <= 0 || viewport.H <= 0 {
			return &wenyi.Error{
				Op:      op,
				Status:  wenyi.StatusInvalidState,
				Message: "fluent menu scene is not laid out",
			}
		}
		if anchor != nil && anchor.Valid() {
			restoreEl = anchor
		} else if props.Anchor != nil && props.Anchor.Valid() {
			restoreEl = props.Anchor
		} else {
			restoreEl = findFocusedElement(rootEl)
		}
		naturalW, info := measureMenuItems(rootItems, itemSpec, metrics, itemHeight, fontSize, captionSize, borderW)
		w := popupWidth(naturalW, viewport, true)
		chrome := 2 * (metrics.PopupPadding + borderW)
		maxOuter := viewport.H - 2*dropdownPopupMargin
		if maxOuter < 0 {
			maxOuter = 0
		}
		outerH := info.total + chrome
		if outerH > maxOuter {
			outerH = maxOuter
		}
		listH := outerH - chrome
		if listH < 0 {
			listH = 0
		}
		if listH > info.total {
			listH = info.total
		}
		var anchorRect *wenyi.Rect
		if anchor != nil {
			rect, err := anchor.Layout()
			if err != nil {
				return err
			}
			rr := rect
			anchorRect = &rr
		}
		x, y := placeRoot(viewport, w, outerH, anchorRect, pointX, pointY)
		rootPanel := &menuPanel{
			level:        0,
			active:       -1,
			submenuIndex: -1,
		}
		buildPanel(rootPanel, viewport, x, y, w, outerH, listH)
		if rootPanel.popup == nil || !rootPanel.popup.Valid() {
			return &wenyi.Error{
				Op:      op,
				Status:  wenyi.StatusInvalidState,
				Message: "fluent menu popup could not be created",
			}
		}
		open = true
		panels = []*menuPanel{rootPanel}
		overlayReg = registerOverlay(rootEl, rootPanel.popup)
		focusItemOnOpen = focusItem
		activePath = nil
		typeBuffer = ""
		if focusItem {
			if preferLast {
				focusLast(rootPanel)
			} else {
				focusFirst(rootPanel)
			}
		}
		outsideSub, _ = rootEl.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
			if ev.Phase == wenyi.EventPhaseBubble || !open {
				return
			}
			for _, panel := range panels {
				if panel == nil {
					continue
				}
				if panel.popup != nil && panel.popup.Valid() {
					if pr, err := panel.popup.Layout(); err == nil && pointInRect(ev.PointerX, ev.PointerY, pr) {
						return
					}
				}
				if pointInRect(ev.PointerX, ev.PointerY, panel.rect) {
					return
				}
			}
			if restoreEl != nil && restoreEl.Valid() {
				if rr, err := restoreEl.Layout(); err == nil && pointInRect(ev.PointerX, ev.PointerY, rr) {
					return
				}
			}
			if targetInNewerOverlay(rootEl, overlayReg, ev.Target) || hasNewerOverlay(rootEl, overlayReg) {
				return
			}
			closeAll(false, true, true)
		})
		keySub, _ = rootEl.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
			if isCapturePhase(ev) || !open || len(panels) == 0 {
				return
			}
			var panel *menuPanel
			if ev.Target != 0 {
				for _, candidate := range panels {
					if candidate == nil {
						continue
					}
					if candidate.popup != nil && candidate.popup.Valid() && candidate.popup.Handle() == ev.Target {
						panel = candidate
						break
					}
					for _, row := range candidate.rows {
						if row != nil && row.el != nil && row.el.Valid() && row.el.Handle() == ev.Target {
							panel = candidate
							break
						}
					}
					if panel != nil {
						break
					}
				}
			}
			if panel == nil {
				// Key events that opened the menu (Down/Up/Alt+mnemonic) keep
				// targeting the trigger while the same event bubbles here; route
				// navigation keys so pointer-opened menus gain keyboard focus on
				// the first arrow press, and close on Escape/Tab.
				if restoreEl != nil && restoreEl.Valid() && ev.Target == restoreEl.Handle() {
					if focusItemOnOpen {
						if ev.Key == 27 || ev.Key == wenyi.KeyTab {
							panel = panels[len(panels)-1]
						} else {
							return
						}
					} else {
						switch ev.Key {
						case 27, wenyi.KeyTab, 13, 32, 35, 36, 37, 38, 39, 40:
							panel = panels[len(panels)-1]
						default:
							return
						}
					}
				} else {
					return
				}
			}
			handleKey(panel, ev)
		})
		if openCb != nil {
			openCb(true)
		}
		return nil
	}

	wrapper.openFn = func() bool { return open }
	wrapper.openAtFn = func(x, y float32) error {
		return openRoot(nil, x, y, "fluent.Menu.OpenAt", false, true)
	}
	wrapper.openAtNoFocusFn = func(x, y float32) error {
		return openRoot(nil, x, y, "fluent.Menu.OpenAt", false, false)
	}
	wrapper.openBelowFn = func(anchor *wenyi.Element) error {
		return openRoot(anchor, 0, 0, "fluent.Menu.OpenBelow", false, true)
	}
	wrapper.openBelowNoFocusFn = func(anchor *wenyi.Element) error {
		return openRoot(anchor, 0, 0, "fluent.Menu.OpenBelow", false, false)
	}
	wrapper.openBelowLastFn = func(anchor *wenyi.Element) error {
		return openRoot(anchor, 0, 0, "fluent.Menu.OpenBelowLast", true, true)
	}
	wrapper.closeFn = func() error {
		closeAll(true, false, false)
		return nil
	}
	wrapper.dismissFn = func() error {
		closeAll(true, true, false)
		return nil
	}
	wrapper.setItemsFn = func(items []MenuItem) error {
		rootItems = cloneMenuItems(items)
		if open {
			closeAll(true, false, false)
		}
		return nil
	}
	wrapper.itemsFn = func() []MenuItem { return cloneMenuItems(rootItems) }
	wrapper.itemCountFn = func() int { return len(rootItems) }
	wrapper.itemAtFn = func(path []int) (MenuItem, bool) {
		item, ok := menuItemAt(rootItems, path)
		if !ok {
			return MenuItem{}, false
		}
		return cloneMenuItem(item), true
	}
	wrapper.activePathFn = func() []int { return append([]int(nil), activePath...) }
	return wrapper
}
