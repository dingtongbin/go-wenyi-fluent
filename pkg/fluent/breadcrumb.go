// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"math"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// BreadcrumbItem describes one step in a Breadcrumb trail. Current marks the
// current page when no explicit BreadcrumbCurrent option is supplied (the last
// item is current by default). Current items are non-interactive ListItems
// with Selected/ValueNow state. Disabled non-current items cannot be focused or
// activated. Icon is an optional leading Fluent icon name; OnClick runs before
// BreadcrumbOnItemClick when the item is activated.
type BreadcrumbItem struct {
	ID       string
	Label    string
	A11yName string
	Icon     string
	Current  bool
	Disabled bool
	OnClick  func()
}

// BreadcrumbProps configures k.Breadcrumb and the registered
// "<namespace>.breadcrumb" factory. Width is the explicit trail width used for
// overflow collapse; zero sizes the trail to its natural visible content.
type BreadcrumbProps struct {
	Items                []BreadcrumbItem
	CurrentIndex         int
	currentSet           bool
	Separator            string
	separatorForceIcon   bool
	separatorForceText   bool
	OverflowLabel        string
	MaxItems             int
	Size                 Size
	Width                float32
	RTL                  bool
	Label                string
	OnItemClick          func(index int)
	OnOverflowOpenChange func(open bool)
	OnReady              func(*BreadcrumbController)
	DebugName            string
}

// BreadcrumbOption configures k.Breadcrumb. Shared Size, Width, RTL and
// DebugName options apply with explicit local values.
type BreadcrumbOption interface{ applyBreadcrumb(*BreadcrumbProps) }

// BreadcrumbController exposes programmatic width, max-item and overflow
// state queries over a Breadcrumb.
type BreadcrumbController struct {
	overflowCountFn func() int
	visibleCountFn  func() int
	widthFn         func() float32
	setWidthFn      func(float32)
	maxItemsFn      func() int
	setMaxItemsFn   func(int)
	refreshFn       func()
	itemCountFn     func() int
	currentIndexFn  func() int
}

// OverflowCount returns the number of leading items currently collapsed into
// the overflow menu.
func (c *BreadcrumbController) OverflowCount() int {
	if c == nil || c.overflowCountFn == nil {
		return 0
	}
	return c.overflowCountFn()
}

// VisibleCount returns the number of breadcrumb items currently rendered in
// the trail (the overflow button is not counted).
func (c *BreadcrumbController) VisibleCount() int {
	if c == nil || c.visibleCountFn == nil {
		return 0
	}
	return c.visibleCountFn()
}

// Width returns the current explicit trail width (0 means natural width).
func (c *BreadcrumbController) Width() float32 {
	if c == nil || c.widthFn == nil {
		return 0
	}
	return c.widthFn()
}

// SetWidth updates the explicit trail width and recomputes overflow collapse.
// A non-positive width sizes the trail to its natural content width.
func (c *BreadcrumbController) SetWidth(width float32) {
	if c != nil && c.setWidthFn != nil {
		c.setWidthFn(width)
	}
}

// MaxItems returns the configured maximum visible item count (0 means
// unlimited).
func (c *BreadcrumbController) MaxItems() int {
	if c == nil || c.maxItemsFn == nil {
		return 0
	}
	return c.maxItemsFn()
}

// SetMaxItems updates the maximum visible item count (0 or less is unlimited)
// and recomputes overflow collapse while preserving the current item.
func (c *BreadcrumbController) SetMaxItems(maxItems int) {
	if c != nil && c.setMaxItemsFn != nil {
		c.setMaxItemsFn(maxItems)
	}
}

// Refresh recomputes overflow collapse from the current width, max items and
// item set.
func (c *BreadcrumbController) Refresh() {
	if c != nil && c.refreshFn != nil {
		c.refreshFn()
	}
}

// ItemCount returns the total number of breadcrumb items.
func (c *BreadcrumbController) ItemCount() int {
	if c == nil || c.itemCountFn == nil {
		return 0
	}
	return c.itemCountFn()
}

// CurrentIndex returns the current item index, or -1 when none is current.
func (c *BreadcrumbController) CurrentIndex() int {
	if c == nil || c.currentIndexFn == nil {
		return -1
	}
	return c.currentIndexFn()
}

type breadcrumbItemsOption []BreadcrumbItem

func cloneBreadcrumbItems(items []BreadcrumbItem) []BreadcrumbItem {
	if len(items) == 0 {
		return nil
	}
	out := make([]BreadcrumbItem, len(items))
	copy(out, items)
	return out
}

func (o breadcrumbItemsOption) applyBreadcrumb(p *BreadcrumbProps) {
	p.Items = cloneBreadcrumbItems([]BreadcrumbItem(o))
}

// BreadcrumbItems seeds the trail items in logical order (first/root first,
// current page last by default).
func BreadcrumbItems(items ...BreadcrumbItem) breadcrumbItemsOption {
	return breadcrumbItemsOption(cloneBreadcrumbItems(items))
}

type breadcrumbCurrentOption int

func (o breadcrumbCurrentOption) applyBreadcrumb(p *BreadcrumbProps) {
	p.CurrentIndex = int(o)
	p.currentSet = true
}

// BreadcrumbCurrent overrides which item is current (-1 for none; default is
// the last item unless an item sets Current).
func BreadcrumbCurrent(index int) breadcrumbCurrentOption {
	return breadcrumbCurrentOption(index)
}

type breadcrumbSeparatorOption struct {
	value     string
	forceIcon bool
	forceText bool
}

func (o breadcrumbSeparatorOption) applyBreadcrumb(p *BreadcrumbProps) {
	p.Separator = o.value
	p.separatorForceIcon = o.forceIcon
	p.separatorForceText = o.forceText
}

// BreadcrumbSeparator customizes the separator between items. Values matching
// a canonical Fluent icon name render as an icon; other strings render as
// literal text. The default is a chevron (mirrored in RTL).
func BreadcrumbSeparator(separator string) breadcrumbSeparatorOption {
	return breadcrumbSeparatorOption{value: separator}
}

// BreadcrumbSeparatorIcon forces the separator to render as an icon glyph even
// when the name is custom.
func BreadcrumbSeparatorIcon(icon string) breadcrumbSeparatorOption {
	return breadcrumbSeparatorOption{value: icon, forceIcon: true}
}

// BreadcrumbSeparatorText forces the separator to render as literal text.
func BreadcrumbSeparatorText(text string) breadcrumbSeparatorOption {
	return breadcrumbSeparatorOption{value: text, forceText: true}
}

type breadcrumbOverflowLabelOption string

func (o breadcrumbOverflowLabelOption) applyBreadcrumb(p *BreadcrumbProps) {
	p.OverflowLabel = string(o)
}

// BreadcrumbOverflowLabel sets the overflow button's accessible name ("More
// breadcrumbs").
func BreadcrumbOverflowLabel(label string) breadcrumbOverflowLabelOption {
	return breadcrumbOverflowLabelOption(label)
}

type breadcrumbMaxItemsOption int

func (o breadcrumbMaxItemsOption) applyBreadcrumb(p *BreadcrumbProps) {
	p.MaxItems = int(o)
}

// BreadcrumbMaxItems limits the visible item count (0 unlimited). Earlier
// items collapse into the overflow menu while the current item stays visible.
func BreadcrumbMaxItems(maxItems int) breadcrumbMaxItemsOption {
	return breadcrumbMaxItemsOption(maxItems)
}

type breadcrumbLabelOption string

func (o breadcrumbLabelOption) applyBreadcrumb(p *BreadcrumbProps) {
	p.Label = string(o)
}

// BreadcrumbLabel sets the accessible navigation/List name ("Breadcrumb").
func BreadcrumbLabel(label string) breadcrumbLabelOption {
	return breadcrumbLabelOption(label)
}

type breadcrumbItemClickOption struct{ fn func(int) }

func (o breadcrumbItemClickOption) applyBreadcrumb(p *BreadcrumbProps) {
	p.OnItemClick = o.fn
}

// BreadcrumbOnItemClick registers a callback with the original item index
// whenever an enabled non-current item is activated from the trail or overflow
// menu.
func BreadcrumbOnItemClick(fn func(index int)) breadcrumbItemClickOption {
	return breadcrumbItemClickOption{fn: fn}
}

type breadcrumbOverflowChangeOption struct{ fn func(bool) }

func (o breadcrumbOverflowChangeOption) applyBreadcrumb(p *BreadcrumbProps) {
	p.OnOverflowOpenChange = o.fn
}

// BreadcrumbOnOverflowOpenChange registers a callback when the overflow menu
// opens or closes.
func BreadcrumbOnOverflowOpenChange(fn func(open bool)) breadcrumbOverflowChangeOption {
	return breadcrumbOverflowChangeOption{fn: fn}
}

type breadcrumbControlOption struct{ fn func(*BreadcrumbController) }

func (o breadcrumbControlOption) applyBreadcrumb(p *BreadcrumbProps) {
	p.OnReady = o.fn
}

// BreadcrumbControl receives a controller for width/max-items/overflow control.
func BreadcrumbControl(fn func(*BreadcrumbController)) breadcrumbControlOption {
	return breadcrumbControlOption{fn: fn}
}

func (s Size) applyBreadcrumb(p *BreadcrumbProps)            { p.Size = s }
func (o widthOption) applyBreadcrumb(p *BreadcrumbProps)     { p.Width = float32(o) }
func (o rtlOption) applyBreadcrumb(p *BreadcrumbProps)       { p.RTL = bool(o) }
func (o debugNameOption) applyBreadcrumb(p *BreadcrumbProps) { p.DebugName = string(o) }

var (
	_ BreadcrumbOption = BreadcrumbItems()
	_ BreadcrumbOption = BreadcrumbCurrent(0)
	_ BreadcrumbOption = BreadcrumbSeparator("")
	_ BreadcrumbOption = BreadcrumbSeparatorIcon("")
	_ BreadcrumbOption = BreadcrumbSeparatorText("")
	_ BreadcrumbOption = BreadcrumbOverflowLabel("")
	_ BreadcrumbOption = BreadcrumbMaxItems(0)
	_ BreadcrumbOption = BreadcrumbLabel("")
	_ BreadcrumbOption = BreadcrumbOnItemClick(nil)
	_ BreadcrumbOption = BreadcrumbOnOverflowOpenChange(nil)
	_ BreadcrumbOption = BreadcrumbControl(nil)
	_ BreadcrumbOption = SizeMedium
	_ BreadcrumbOption = Width(0)
	_ BreadcrumbOption = RTL()
	_ BreadcrumbOption = debugNameOption("")
)

type breadcrumbVisual struct {
	item      BreadcrumbItem
	index     int
	isCurrent bool
	btn       *wenyi.Element
	root      *wenyi.Element
	content   *wenyi.Element
	icon      *iconElement
	label     *wenyi.Element
	hover     bool
	pressed   bool
	apply     func()
}

// Breadcrumb builds a Fluent 2 breadcrumb navigation trail: grouped item
// buttons with optional leading icons, disabled and current-page semantics,
// customizable icon/text separators, overflow collapse of earlier items into
// an accessible Menu at an explicit Width or MaxItems (and controller
// SetWidth/SetMaxItems/Refresh), roving Left/Right/Home/End keyboard focus
// skipping disabled/hidden items with RTL ordering/arrow inversion, Group/List/
// ListItem/Selected/ValueNow a11y semantics, compact toolbar sizing and compact
// density metrics.
func (k *Kit) Breadcrumb(parent *wenyi.Element, opts ...BreadcrumbOption) *wenyi.Element {
	props := BreadcrumbProps{
		Label:         "Breadcrumb",
		OverflowLabel: "More breadcrumbs",
		Size:          SizeMedium,
	}
	for _, opt := range opts {
		if opt != nil {
			opt.applyBreadcrumb(&props)
		}
	}
	return k.buildBreadcrumb(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildBreadcrumb(parent *wenyi.Element, props BreadcrumbProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "breadcrumb", props.DebugName)
	size := normalizeSize(props.Size)
	recipe := k.design.ButtonRecipe(ButtonSubtle, size)
	metrics := k.design.Metrics.Breadcrumb
	if metrics.SeparatorSize <= 0 {
		metrics.SeparatorSize = 16
	}
	if metrics.Gap < 0 {
		metrics.Gap = 0
	}
	if metrics.PaddingH < 0 {
		metrics.PaddingH = 0
	}
	label := props.Label
	if label == "" {
		label = "Breadcrumb"
	}
	overflowLabel := props.OverflowLabel
	if overflowLabel == "" {
		overflowLabel = "More breadcrumbs"
	}
	items := cloneBreadcrumbItems(props.Items)
	n := len(items)
	currentIndex := -1
	if n > 0 {
		if props.currentSet {
			currentIndex = props.CurrentIndex
		} else {
			currentIndex = n - 1
			for i := range items {
				if items[i].Current {
					currentIndex = i
					break
				}
			}
		}
		if currentIndex < -1 || currentIndex >= n {
			currentIndex = -1
		}
	}

	sepValue := props.Separator
	sepIsText := false
	if sepValue == "" {
		if props.RTL {
			sepValue = IconChevronLeft
		} else {
			sepValue = IconChevronRight
		}
	} else if props.separatorForceIcon {
		sepIsText = false
	} else if props.separatorForceText {
		sepIsText = true
	} else if _, mapped, _ := k.design.Icons.iconCanonical(sepValue); mapped {
		sepIsText = false
	} else {
		sepIsText = true
	}

	roleSpec := Typography(recipe.Role)
	fontSize := roleSpec.FontSize
	lineHeight := roleSpec.LineHeight
	overflowSentinel := n

	widths := make([]float32, n)
	for i, item := range items {
		contentW := float32(0)
		if item.Icon != "" {
			contentW += recipe.IconSize
		}
		if item.Label != "" {
			if contentW > 0 {
				contentW += recipe.IconGap
			}
			contentW += estimateTextWidth(item.Label, fontSize)
		}
		w := 2*recipe.PaddingLeft + contentW + 2*recipe.BorderWidth
		if w < recipe.Height {
			w = recipe.Height
		}
		widths[i] = w
	}

	rootBaseStyle := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyStart).
		Gap(metrics.Gap).
		Height(recipe.Height).
		PaddingTRBL(0, metrics.PaddingH, 0, metrics.PaddingH).
		FlexShrink(0)
	if props.RTL {
		rootBaseStyle = rootBaseStyle.JustifyContent(wenyi.JustifyEnd)
	}
	root := wenyi.NewRow(parent, rootBaseStyle)
	setElementDebugName(root, debugRoot)
	_ = root.SetA11y(wenyi.A11yRoleGroup, label, "")

	trail := wenyi.NewRow(root, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyStart).
		Gap(metrics.Gap).
		Height(recipe.Height).
		FlexShrink(0))
	setElementDebugName(trail, debugRoot+".trail")
	_ = trail.SetA11y(wenyi.A11yRoleList, label, "")

	visuals := make([]*breadcrumbVisual, n)
	itemEls := make([]*wenyi.Element, n)
	sepEls := make([]*wenyi.Element, n)
	var overflowBtn *wenyi.Element
	var overflowIcon *iconElement
	var overflowHover, overflowPressed bool
	var overflowMenu *Menu
	var overflowExpanded bool
	var overflowShown bool
	overflowActionMap := []int{}
	activeFocus := -1
	rovingOrder := []int{}
	firstVisible := 0
	overflowCount := 0
	visibleCount := 0
	currentWidth := props.Width
	lastFitWidth := float32(-1)
	maxItems := props.MaxItems
	var (
		applyLayout       func(float32)
		updateFocusable   func()
		moveFocus         func(int)
		setActiveFocus    func(int, bool)
		toggleOverflow    func()
		activateItem      func(int)
		buildOverflowMenu func() ([]MenuItem, []int)
		handleKey         func(int, bool, wenyi.Event)
	)

	itemName := func(item BreadcrumbItem) string {
		name := item.A11yName
		if name == "" {
			name = item.Label
		}
		if name == "" {
			name = "Breadcrumb item"
		}
		return name
	}

	buildSeparator := func(index int) *wenyi.Element {
		sep := wenyi.NewRow(trail, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Width(metrics.SeparatorSize).
			Height(recipe.Height).
			FlexShrink(0))
		setElementDebugName(sep, debugRoot+".separator["+itoa(index)+"]")
		_ = sep.SetA11y(wenyi.A11yRoleNone, "", "")
		_ = sep.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yFlags: wenyi.UintValue(uint64(wenyi.A11yFlagHidden)),
		})
		if sepIsText {
			text := wenyi.NewText(sep, sepValue,
				wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
				roleStyle(Caption1, p.Foreground3, fonts))
			setElementDebugName(text, debugRoot+".separator["+itoa(index)+"].text")
		} else {
			_ = k.newIconElement(sep, sepValue, IconVariantRegular, metrics.SeparatorSize, lineHeight,
				p.Foreground3, wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
				fonts, debugRoot+".separator["+itoa(index)+"].icon")
		}
		_ = sep.SetVisible(false)
		return sep
	}

	buildItem := func(index int) *wenyi.Element {
		item := items[index]
		debugItem := debugRoot + ".item[" + itoa(index) + "]"
		isCurrent := index == currentIndex
		width := widths[index]
		if isCurrent {
			geom := wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyCenter).
				Width(width).
				Height(recipe.Height).
				PaddingTRBL(recipe.PaddingTop, recipe.PaddingRight, recipe.PaddingBottom, recipe.PaddingLeft).
				FlexShrink(0)
			cur := wenyi.NewRow(trail, geom)
			setElementDebugName(cur, debugItem)
			content := wenyi.NewRow(cur, wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyCenter).
				Gap(recipe.IconGap).
				FlexShrink(0))
			setElementDebugName(content, debugItem+".content")
			var icon *iconElement
			if item.Icon != "" {
				icon = k.newIconElement(content, item.Icon, IconVariantRegular, recipe.IconSize, lineHeight,
					p.Foreground1, wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
					fonts, debugItem+".icon")
			}
			var labelEl *wenyi.Element
			if item.Label != "" {
				labelEl = wenyi.NewText(content, item.Label,
					wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
					roleStyle(Body1Strong, p.Foreground1, fonts))
				setElementDebugName(labelEl, debugItem+".label")
			}
			_ = cur.SetA11y(wenyi.A11yRoleListItem, itemName(item), "Current page")
			flags := uint64(wenyi.A11yFlagSelected)
			if item.Disabled {
				flags |= uint64(wenyi.A11yFlagDisabled)
			}
			_ = cur.SetMany(map[wenyi.Property]wenyi.Value{
				wenyi.PropA11yFlags:    wenyi.UintValue(flags),
				wenyi.PropA11yValueNow: wenyi.FloatValue(1),
			})
			vis := &breadcrumbVisual{
				item: item, index: index, isCurrent: true, root: cur,
				content: content, icon: icon, label: labelEl,
			}
			visuals[index] = vis
			itemEls[index] = cur
			return cur
		}
		cursor := wenyi.CursorHand
		if item.Disabled {
			cursor = wenyi.CursorArrow
		}
		geom := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Gap(0).
			Width(width).
			Height(recipe.Height).
			PaddingTRBL(recipe.PaddingTop, recipe.PaddingRight, recipe.PaddingBottom, recipe.PaddingLeft).
			Background(clearFill).
			BorderWidth(recipe.BorderWidth).
			BorderColor(clearStroke).
			Radius(recipe.Radius).
			FlexShrink(0).
			Cursor(cursor)
		restFg := p.Foreground1
		if item.Disabled {
			restFg = p.ForegroundDisabled
		}
		ts := roleStyle(recipe.Role, restFg, fonts)
		btn := wenyi.NewButton(trail, "", geom, ts)
		setElementDebugName(btn, debugItem)
		_ = btn.SetTextStyle(ts)
		_ = btn.SetHoverStyle(geom.Background(p.SubtleBackgroundHover))
		_ = btn.SetPressedStyle(geom.Background(p.SubtleBackgroundPressed))
		_ = btn.SetStateStyle(wenyi.StateFocus, geom.BorderColor(p.StrokeFocus2))
		_ = btn.SetDisabledStyle(geom.Background(clearFill))
		attachWinUIFocusRing(btn, p.StrokeFocus2, p.StrokeFocus1, recipe.Radius,
			-(recipe.PaddingLeft + recipe.BorderWidth), -(recipe.PaddingTop + recipe.BorderWidth), debugItem)
		if item.Disabled {
			_ = btn.SetEnabled(false)
		}
		content := wenyi.NewRow(btn, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Gap(recipe.IconGap).
			FlexShrink(0))
		setElementDebugName(content, debugItem+".content")
		var icon *iconElement
		if item.Icon != "" {
			icon = k.newIconElement(content, item.Icon, IconVariantRegular, recipe.IconSize, lineHeight,
				restFg, wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
				fonts, debugItem+".icon")
		}
		var labelEl *wenyi.Element
		if item.Label != "" {
			labelEl = wenyi.NewText(content, item.Label,
				wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
				roleStyle(recipe.Role, restFg, fonts))
			setElementDebugName(labelEl, debugItem+".label")
		}
		_ = btn.SetA11y(wenyi.A11yRoleListItem, itemName(item), "")
		flags := uint32(0)
		if item.Disabled {
			flags |= wenyi.A11yFlagDisabled
		}
		setButtonA11yFlags(btn, flags, wenyi.A11yFlagDisabled)
		_ = btn.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yValueNow: wenyi.FloatValue(0),
		})
		vis := &breadcrumbVisual{
			item: item, index: index, btn: btn, root: btn,
			content: content, icon: icon, label: labelEl,
		}
		applyVisual := func() {
			fg := p.Foreground1
			if item.Disabled {
				fg = p.ForegroundDisabled
			} else {
				switch {
				case vis.pressed:
					fg = p.Foreground1Pressed
				case vis.hover:
					fg = p.Foreground1Hover
				}
			}
			_ = btn.SetTextStyle(roleStyle(recipe.Role, fg, fonts))
			if labelEl != nil {
				_ = labelEl.SetTextStyle(roleStyle(recipe.Role, fg, fonts))
			}
			if icon != nil {
				icon.SetColor(fg)
			}
		}
		vis.apply = applyVisual
		visuals[index] = vis
		itemEls[index] = btn
		applyVisual()
		_, _ = btn.OnHoverChange(func(v bool) {
			vis.hover = v
			applyVisual()
		})
		_, _ = btn.OnPressedChange(func(v bool) {
			vis.pressed = v
			applyVisual()
		})
		_, _ = btn.OnFocusChange(func(v bool) {
			if v {
				setActiveFocus(index, false)
			}
		})
		_, _ = btn.OnActivate(func(wenyi.Event) {
			activateItem(index)
		})
		_, _ = btn.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
			if isCapturePhase(ev) {
				return
			}
			setActiveFocus(index, false)
		})
		_, _ = btn.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
			handleKey(index, false, ev)
		})
		return btn
	}

	buildOverflowButton := func() *wenyi.Element {
		geom := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Gap(0).
			Width(recipe.Height).
			Height(recipe.Height).
			Padding(0).
			Background(clearFill).
			BorderWidth(recipe.BorderWidth).
			BorderColor(clearStroke).
			Radius(recipe.Radius).
			FlexShrink(0).
			Cursor(wenyi.CursorHand)
		ts := roleStyle(recipe.Role, p.Foreground1, fonts)
		btn := wenyi.NewButton(trail, "", geom, ts)
		debugBtn := debugRoot + ".overflow"
		setElementDebugName(btn, debugBtn)
		_ = btn.SetTextStyle(ts)
		_ = btn.SetHoverStyle(geom.Background(p.SubtleBackgroundHover))
		_ = btn.SetPressedStyle(geom.Background(p.SubtleBackgroundPressed))
		_ = btn.SetStateStyle(wenyi.StateFocus, geom.BorderColor(p.StrokeFocus2))
		_ = btn.SetDisabledStyle(geom.Background(clearFill))
		attachWinUIFocusRing(btn, p.StrokeFocus2, p.StrokeFocus1, recipe.Radius,
			-recipe.BorderWidth, -recipe.BorderWidth, debugBtn)
		content := wenyi.NewRow(btn, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			FlexShrink(0))
		setElementDebugName(content, debugBtn+".content")
		overflowIcon = k.newIconElement(content, IconMore, IconVariantRegular, recipe.IconSize, lineHeight,
			p.Foreground1, wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
			fonts, debugBtn+".icon")
		applyOverflowVisual := func() {
			fg := p.Foreground1
			switch {
			case overflowPressed:
				fg = p.Foreground1Pressed
			case overflowHover:
				fg = p.Foreground1Hover
			}
			_ = btn.SetTextStyle(roleStyle(recipe.Role, fg, fonts))
			if overflowIcon != nil {
				overflowIcon.SetColor(fg)
			}
		}
		setOverflowA11y := func() {
			_ = btn.SetA11y(wenyi.A11yRoleButton, overflowLabel, "")
			flags := uint32(0)
			if overflowExpanded {
				flags |= wenyi.A11yFlagExpanded
			}
			setButtonA11yFlags(btn, flags, wenyi.A11yFlagExpanded)
		}
		applyOverflowVisual()
		setOverflowA11y()
		_, _ = btn.OnHoverChange(func(v bool) {
			overflowHover = v
			applyOverflowVisual()
		})
		_, _ = btn.OnPressedChange(func(v bool) {
			overflowPressed = v
			applyOverflowVisual()
		})
		_, _ = btn.OnFocusChange(func(v bool) {
			if v {
				setActiveFocus(overflowSentinel, true)
			}
		})
		_, _ = btn.OnActivate(func(wenyi.Event) { toggleOverflow() })
		_, _ = btn.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
			if isCapturePhase(ev) {
				return
			}
			setActiveFocus(overflowSentinel, true)
		})
		_, _ = btn.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
			handleKey(overflowSentinel, true, ev)
		})
		overflowBtn = btn
		overflowShown = false
		_ = btn.SetVisible(false)
		return btn
	}

	// Build trail children in logical order for LTR and reverse logical order
	// for RTL so the reading order starts at the right edge.
	if props.RTL {
		for i := n - 1; i >= 0; i-- {
			itemEls[i] = buildItem(i)
			if i > 0 {
				sepEls[i] = buildSeparator(i)
			}
		}
		buildOverflowButton()
	} else {
		buildOverflowButton()
		for i := 0; i < n; i++ {
			if i > 0 {
				sepEls[i] = buildSeparator(i)
			}
			itemEls[i] = buildItem(i)
		}
	}

	overflowMenu = k.Menu(root,
		MenuItems(),
		MenuLabel(overflowLabel),
		MenuAnchor(overflowBtn),
		MenuOnItemActivated(func(path []int) {
			if len(path) == 0 {
				return
			}
			mapIdx := path[0]
			if mapIdx < 0 || mapIdx >= len(overflowActionMap) {
				return
			}
			orig := overflowActionMap[mapIdx]
			if orig < 0 || orig >= n {
				return
			}
			activateItem(orig)
		}),
		MenuOnOpenChange(func(open bool) {
			overflowExpanded = open
			if overflowBtn != nil && overflowBtn.Valid() {
				_ = overflowBtn.SetA11y(wenyi.A11yRoleButton, overflowLabel, "")
				flags := uint32(0)
				if open {
					flags |= wenyi.A11yFlagExpanded
				}
				setButtonA11yFlags(overflowBtn, flags, wenyi.A11yFlagExpanded)
			}
			if props.OnOverflowOpenChange != nil {
				props.OnOverflowOpenChange(open)
			}
		}),
		DebugName(debugRoot+".overflow-menu"),
	)

	activateItem = func(index int) {
		if index < 0 || index >= n || index == currentIndex {
			return
		}
		item := items[index]
		if item.Disabled {
			return
		}
		if item.OnClick != nil {
			item.OnClick()
		}
		if props.OnItemClick != nil {
			props.OnItemClick(index)
		}
	}

	buildOverflowMenu = func() ([]MenuItem, []int) {
		var menuItems []MenuItem
		var mapping []int
		for i := 0; i < firstVisible; i++ {
			if i == currentIndex {
				continue
			}
			item := items[i]
			menuItems = append(menuItems, MenuItem{
				ID: item.ID, Label: item.Label, A11yName: item.A11yName,
				Icon: item.Icon, Disabled: item.Disabled,
			})
			mapping = append(mapping, i)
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
		overflowActionMap = mapping
		_ = overflowMenu.SetItems(menuItems)
		_ = overflowMenu.OpenBelow(overflowBtn)
	}

	focusForIndex := func(index int) *wenyi.Element {
		if index == overflowSentinel {
			return overflowBtn
		}
		if index >= 0 && index < n && itemEls[index] != nil {
			return itemEls[index]
		}
		return nil
	}

	updateFocusable = func() {
		valid := false
		for _, idx := range rovingOrder {
			if idx == activeFocus {
				valid = true
				break
			}
		}
		if !valid {
			if len(rovingOrder) > 0 {
				activeFocus = rovingOrder[0]
			} else {
				activeFocus = -1
			}
		}
		for i, vis := range visuals {
			if vis == nil || vis.btn == nil || !vis.btn.Valid() {
				continue
			}
			_ = vis.btn.SetFocusable(i == activeFocus && i >= firstVisible && !items[i].Disabled && i != currentIndex)
		}
		if overflowBtn != nil && overflowBtn.Valid() {
			_ = overflowBtn.SetFocusable(overflowShown && activeFocus == overflowSentinel)
		}
	}

	setActiveFocus = func(index int, isOverflow bool) {
		found := false
		for _, idx := range rovingOrder {
			if idx == index {
				found = true
				break
			}
		}
		if !found {
			return
		}
		if isOverflow && !overflowShown {
			return
		}
		activeFocus = index
		updateFocusable()
	}

	moveFocus = func(direction int) {
		if len(rovingOrder) == 0 {
			return
		}
		pos := 0
		for i, idx := range rovingOrder {
			if idx == activeFocus {
				pos = i
				break
			}
		}
		next := (pos + direction) % len(rovingOrder)
		if next < 0 {
			next += len(rovingOrder)
		}
		activeFocus = rovingOrder[next]
		updateFocusable()
		if el := focusForIndex(activeFocus); el != nil && el.Valid() {
			_ = el.Focus()
		}
	}

	handleKey = func(index int, isOverflow bool, ev wenyi.Event) {
		if isCapturePhase(ev) {
			return
		}
		switch ev.Key {
		case 37, 39: // Left/Right
			dir := 1
			if ev.Key == 37 {
				dir = -1
			}
			if props.RTL {
				dir = -dir
			}
			moveFocus(dir)
		case 36: // Home
			if len(rovingOrder) > 0 {
				activeFocus = rovingOrder[0]
				updateFocusable()
				if el := focusForIndex(activeFocus); el != nil && el.Valid() {
					_ = el.Focus()
				}
			}
		case 35: // End
			if len(rovingOrder) > 0 {
				activeFocus = rovingOrder[len(rovingOrder)-1]
				updateFocusable()
				if el := focusForIndex(activeFocus); el != nil && el.Valid() {
					_ = el.Focus()
				}
			}
		case 27: // Escape
			if isOverflow && overflowMenu != nil && overflowMenu.Open() {
				_ = overflowMenu.Close()
			}
		case 40, 38: // Down/Up opens overflow menu when focused
			if isOverflow && overflowShown && overflowMenu != nil && !overflowMenu.Open() {
				toggleOverflow()
			}
		}
	}

	totalFor := func(first int, overflow bool) float32 {
		if n == 0 || first >= n {
			return 0
		}
		kVisible := n - first
		sepCount := kVisible - 1
		nodeCount := kVisible + sepCount
		contentW := float32(0)
		for i := first; i < n; i++ {
			contentW += widths[i]
		}
		if overflow {
			contentW += recipe.Height
			sepCount++
			nodeCount++
		}
		contentW += float32(sepCount) * metrics.SeparatorSize
		if nodeCount > 1 {
			contentW += float32(nodeCount-1) * metrics.Gap
		}
		return 2*metrics.PaddingH + contentW
	}

	applyLayout = func(width float32) {
		if math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
			width = currentWidth
		}
		if width < 0 {
			width = 0
		}
		currentWidth = width
		fitWidth := width
		if fitWidth <= 0 {
			fitWidth = naturalAvailableWidth(root)
		}
		lastFitWidth = fitWidth
		if n == 0 {
			firstVisible = 0
			overflowShown = false
			visibleCount = 0
			overflowCount = 0
		} else {
			minK := 1
			if currentIndex >= 0 {
				minK = n - currentIndex
			}
			if minK < 1 {
				minK = 1
			}
			if minK > n {
				minK = n
			}
			maxK := n
			if maxItems > 0 && maxItems < maxK {
				maxK = maxItems
			}
			if maxK < minK {
				maxK = minK
			}
			chosen := minK
			for k := maxK; k >= minK; k-- {
				first := n - k
				overflow := first > 0
				if fitWidth <= 0 || totalFor(first, overflow) <= fitWidth+0.01 {
					chosen = k
					break
				}
			}
			firstVisible = n - chosen
			overflowShown = firstVisible > 0
			visibleCount = chosen
			overflowCount = firstVisible
		}
		focusedBefore := -2
		if overflowBtn != nil && overflowBtn.Valid() && overflowBtn.Focused() {
			focusedBefore = overflowSentinel
		}
		for i, vis := range visuals {
			if vis != nil && vis.btn != nil && vis.btn.Valid() && vis.btn.Focused() {
				focusedBefore = i
			}
		}

		for i := 0; i < n; i++ {
			if itemEls[i] != nil && itemEls[i].Valid() {
				_ = itemEls[i].SetVisible(i >= firstVisible)
			}
		}
		for i := 1; i < n; i++ {
			if sepEls[i] != nil && sepEls[i].Valid() {
				show := i >= firstVisible && (overflowShown || i > firstVisible)
				_ = sepEls[i].SetVisible(show)
			}
		}
		if overflowBtn != nil && overflowBtn.Valid() {
			_ = overflowBtn.SetVisible(overflowShown)
		}
		if overflowMenu != nil && overflowMenu.Open() {
			if !overflowShown {
				_ = overflowMenu.Close()
			} else {
				// Keep the menu contents aligned with the collapsed prefix.
				menuItems, mapping := buildOverflowMenu()
				if len(menuItems) == 0 {
					_ = overflowMenu.Close()
				} else {
					overflowActionMap = mapping
					_ = overflowMenu.SetItems(menuItems)
				}
			}
		}

		visibleW := float32(0)
		if overflowShown {
			visibleW += recipe.Height
		}
		visibleItems := 0
		if n > 0 && firstVisible < n {
			visibleItems = n - firstVisible
		}
		contentW := float32(0)
		if visibleItems > 0 {
			for i := firstVisible; i < n; i++ {
				contentW += widths[i]
			}
			sepCount := visibleItems - 1
			nodeCount := visibleItems + sepCount
			if overflowShown {
				sepCount++
				nodeCount++
				contentW += recipe.Height
			}
			contentW += float32(sepCount) * metrics.SeparatorSize
			if nodeCount > 1 {
				contentW += float32(nodeCount-1) * metrics.Gap
			}
			visibleW = 2*metrics.PaddingH + contentW
		}
		rootWidth := width
		if rootWidth <= 0 {
			rootWidth = visibleW
		}
		_ = root.SetStyle(rootBaseStyle.Width(rootWidth))

		rovingOrder = rovingOrder[:0]
		if overflowShown {
			rovingOrder = append(rovingOrder, overflowSentinel)
		}
		for i := firstVisible; i < n; i++ {
			if i == currentIndex || items[i].Disabled {
				continue
			}
			rovingOrder = append(rovingOrder, i)
		}
		updateFocusable()
		if focusedBefore >= 0 && focusedBefore != activeFocus {
			if el := focusForIndex(activeFocus); el != nil && el.Valid() {
				_ = el.Focus()
			}
		}
	}

	applyLayout(props.Width)

	if props.OnReady != nil {
		props.OnReady(&BreadcrumbController{
			overflowCountFn: func() int { return overflowCount },
			visibleCountFn:  func() int { return visibleCount },
			widthFn:         func() float32 { return currentWidth },
			setWidthFn: func(width float32) {
				if math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
					return
				}
				applyLayout(width)
			},
			maxItemsFn: func() int { return maxItems },
			setMaxItemsFn: func(v int) {
				if v < 0 {
					v = 0
				}
				maxItems = v
				applyLayout(currentWidth)
			},
			refreshFn:      func() { applyLayout(currentWidth) },
			itemCountFn:    func() int { return n },
			currentIndexFn: func() int { return currentIndex },
		})
	}
	_, _ = root.OnLayoutChanged(func(wenyi.Rect) {
		if currentWidth > 0 {
			return
		}
		fit := naturalAvailableWidth(root)
		if math.Abs(float64(fit-lastFitWidth)) > 0.5 {
			applyLayout(0)
		}
	})
	return root
}
