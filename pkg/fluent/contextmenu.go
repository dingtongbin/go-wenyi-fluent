// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// ContextMenuItem describes one row in a Fluent ContextMenu. Disabled rows are
// shown with the native disabled ink and cannot be activated; Separator rows
// render as a thin divider. Height overrides the menu row height for this item
// when positive. A11yName overrides the accessible name when non-empty.
type ContextMenuItem struct {
	Label     string
	A11yName  string
	Disabled  bool
	Separator bool
	Height    float32
}

// ContextMenuProps configures k.ContextMenu and the registered
// "<namespace>.contextmenu" factory. Every color, radius and height is an
// explicit local value for this menu instance; there is no theme or ambient
// palette.
type ContextMenuProps struct {
	Items       []ContextMenuItem
	ItemHeight  float32
	Background  wenyi.Color
	BorderWidth float32
	BorderColor wenyi.Color
	Radius      float32
	TextColor   wenyi.Color
	// OnItemActivated receives the activated row index.
	OnItemActivated func(index int64)
	// OnDismissed runs when the menu is dismissed by Escape or an outside click.
	OnDismissed func()
	// DebugName overrides the component root debug name.
	DebugName string

	borderSet bool
	radiusSet bool
}

// ContextMenuOption configures k.ContextMenu. The shared Background, Border,
// Radius, TextColor, ItemHeight and DebugName options apply to ContextMenu
// with explicit local values.
type ContextMenuOption interface{ applyContextMenu(*ContextMenuProps) }

type contextMenuOptionFunc func(*ContextMenuProps)

func (f contextMenuOptionFunc) applyContextMenu(p *ContextMenuProps) { f(p) }

type contextMenuItemsOption []ContextMenuItem

func (o contextMenuItemsOption) applyContextMenu(p *ContextMenuProps) {
	p.Items = append([]ContextMenuItem(nil), []ContextMenuItem(o)...)
}

// ContextMenuItems seeds the menu rows. The slice is copied.
func ContextMenuItems(items ...ContextMenuItem) contextMenuItemsOption {
	return contextMenuItemsOption(append([]ContextMenuItem(nil), items...))
}

type contextMenuActivateOption struct{ fn func(int64) }

func (o contextMenuActivateOption) applyContextMenu(p *ContextMenuProps) {
	p.OnItemActivated = o.fn
}

// ContextMenuOnItemActivated registers the activated row callback. The index
// is the zero-based row index including separators and disabled rows.
func ContextMenuOnItemActivated(fn func(index int64)) contextMenuActivateOption {
	return contextMenuActivateOption{fn: fn}
}

type contextMenuDismissedOption struct{ fn func() }

func (o contextMenuDismissedOption) applyContextMenu(p *ContextMenuProps) {
	p.OnDismissed = o.fn
}

// ContextMenuOnDismissed registers the dismissal callback (Escape or outside
// click). Activating an item closes the menu without invoking this callback.
func ContextMenuOnDismissed(fn func()) contextMenuDismissedOption {
	return contextMenuDismissedOption{fn: fn}
}

func (o backgroundOption) applyContextMenu(p *ContextMenuProps) {
	p.Background = wenyi.Color(o)
}
func (o borderOption) applyContextMenu(p *ContextMenuProps) {
	p.BorderWidth = o.width
	p.BorderColor = o.color
	p.borderSet = true
}
func (o radiusOption) applyContextMenu(p *ContextMenuProps) {
	p.Radius = float32(o)
	p.radiusSet = true
}
func (o textColorOption) applyContextMenu(p *ContextMenuProps) {
	p.TextColor = wenyi.Color(o)
}
func (o listViewItemHeightOption) applyContextMenu(p *ContextMenuProps) {
	p.ItemHeight = float32(o)
}

var (
	_ ContextMenuOption = backgroundOption(wenyi.Color{})
	_ ContextMenuOption = borderOption{}
	_ ContextMenuOption = radiusOption(0)
	_ ContextMenuOption = textColorOption(wenyi.Color{})
	_ ContextMenuOption = listViewItemHeightOption(0)
)

// ContextMenu is a typed Fluent wrapper around the public wenyi.ContextMenu
// component (type 28). It owns no runtime state of its own: items, open state,
// selection and placement are maintained by the native component.
type ContextMenu struct {
	el *wenyi.Element
}

// Element returns the underlying wenyi ContextMenu element.
func (m *ContextMenu) Element() *wenyi.Element {
	if m == nil {
		return nil
	}
	return m.el
}

func (m *ContextMenu) invalid(op string) error {
	return &wenyi.Error{
		Op:      op,
		Status:  wenyi.StatusInvalidHandle,
		Message: "fluent context menu is not initialized",
	}
}

// OpenAt opens the menu at the scene-space point (x, y).
func (m *ContextMenu) OpenAt(x, y float32) error {
	if m == nil || m.el == nil {
		return m.invalid("fluent.ContextMenu.OpenAt")
	}
	return m.el.OpenAt(x, y)
}

// Close closes the menu without emitting a dismissal.
func (m *ContextMenu) Close() error {
	if m == nil || m.el == nil {
		return m.invalid("fluent.ContextMenu.Close")
	}
	return m.el.Close()
}

// Dismiss closes the menu and emits the dismissal callback/event.
func (m *ContextMenu) Dismiss() error {
	if m == nil || m.el == nil {
		return m.invalid("fluent.ContextMenu.Dismiss")
	}
	return m.el.Dismiss()
}

// AttachTo attaches this menu to target so a right-click on target or its
// descendants opens the menu at the pointer.
func (m *ContextMenu) AttachTo(target *wenyi.Element) error {
	if m == nil || m.el == nil {
		return m.invalid("fluent.ContextMenu.AttachTo")
	}
	return m.el.AttachTo(target)
}

// Open reports whether the menu is currently open.
func (m *ContextMenu) Open() bool {
	if m == nil || m.el == nil {
		return false
	}
	return m.el.Open()
}

// ItemCount returns the native menu row count.
func (m *ContextMenu) ItemCount() int64 {
	if m == nil || m.el == nil {
		return 0
	}
	return m.el.ItemCount()
}

// SelectedIndex returns the highlighted row index or -1.
func (m *ContextMenu) SelectedIndex() int64 {
	if m == nil || m.el == nil {
		return -1
	}
	return m.el.SelectedIndex()
}

// SetItemHeight sets the explicit local row height in logical pixels.
func (m *ContextMenu) SetItemHeight(px float32) error {
	if m == nil || m.el == nil {
		return m.invalid("fluent.ContextMenu.SetItemHeight")
	}
	return m.el.SetItemHeight(px)
}

// SetItems replaces the menu rows with items.
func (m *ContextMenu) SetItems(items []ContextMenuItem) error {
	if m == nil || m.el == nil {
		return m.invalid("fluent.ContextMenu.SetItems")
	}
	return m.el.SetDataItems(contextMenuDataItems(items))
}

func contextMenuDataItems(items []ContextMenuItem) []wenyi.DataItem {
	out := make([]wenyi.DataItem, len(items))
	for i, item := range items {
		flags := uint32(0)
		if item.Disabled {
			flags |= wenyi.DataItemFlagDisabled
		}
		if item.Separator {
			flags |= wenyi.DataItemFlagSeparator
		}
		out[i] = wenyi.DataItem{
			Text:     item.Label,
			A11yName: item.A11yName,
			Flags:    flags,
			Height:   item.Height,
		}
	}
	return out
}

// ContextMenu builds a Fluent context menu over the public wenyi ContextMenu
// component (type 28). By default it uses the Kit's explicit palette
// (Background1 surface, Stroke2 border, Foreground1 text, 4px radius/padding)
// and a 32px row height; Background, Border, Radius, TextColor and ItemHeight
// override those local values.
func (k *Kit) ContextMenu(parent *wenyi.Element, opts ...ContextMenuOption) *ContextMenu {
	props := ContextMenuProps{}
	for _, opt := range opts {
		if opt != nil {
			opt.applyContextMenu(&props)
		}
	}
	return k.buildContextMenu(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildContextMenu(parent *wenyi.Element, props ContextMenuProps, fonts *runtimeFonts) *ContextMenu {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "contextmenu", props.DebugName)
	background := p.Background1
	if props.Background != (wenyi.Color{}) {
		background = props.Background
	}
	borderColor := p.Stroke2
	if props.BorderColor != (wenyi.Color{}) {
		borderColor = props.BorderColor
	}
	textColor := p.Foreground1
	if props.TextColor != (wenyi.Color{}) {
		textColor = props.TextColor
	}
	radius := float32(4)
	if props.radiusSet {
		radius = props.Radius
	}
	itemHeight := props.ItemHeight
	if itemHeight <= 0 {
		itemHeight = 32
	}

	base := wenyi.NewStyle().
		Padding(4).
		Background(background).
		Radius(radius)
	if props.borderSet {
		base = base.Border(props.BorderWidth, borderColor)
	} else {
		base = base.Border(1, borderColor)
	}

	ts := roleStyle(Body1, textColor, fonts)
	el := wenyi.NewContextMenu(parent, base)
	setElementDebugName(el, debugRoot)
	wrapper := &ContextMenu{el: el}
	if el == nil || !el.Valid() || el.Err() != nil {
		return wrapper
	}
	_ = el.SetTextStyle(ts)
	_ = el.SetItemHeight(itemHeight)
	if len(props.Items) > 0 {
		_ = el.SetDataItems(contextMenuDataItems(props.Items))
	}
	if props.OnItemActivated != nil {
		callback := props.OnItemActivated
		_, _ = el.OnItemActivated(func(ev wenyi.Event) { callback(ev.Int64) })
	}
	if props.OnDismissed != nil {
		callback := props.OnDismissed
		_, _ = el.OnDismissed(func(wenyi.Event) { callback() })
	}
	return wrapper
}
