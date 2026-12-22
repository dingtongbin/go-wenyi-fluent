// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// ExpanderProps configures k.Expander and the registered
// "<namespace>.expander" factory.
type ExpanderProps struct {
	Header      string
	Icon        string
	Expanded    bool
	Disabled    bool
	Controlled  bool
	Width       float32
	MinWidth    float32
	Grow        bool
	Body        func(body *wenyi.Element)
	HeaderExtra func(header *wenyi.Element)
	OnChange    func(bool)
	OnReady     func(*ExpanderController)
	DebugName   string
}

// ExpanderOption configures k.Expander.
type ExpanderOption interface{ applyExpander(*ExpanderProps) }

func (o disabledOption) applyExpander(p *ExpanderProps) { p.Disabled = true }
func (o iconOption) applyExpander(p *ExpanderProps)     { p.Icon = string(o) }
func (o widthOption) applyExpander(p *ExpanderProps)    { p.Width = float32(o) }
func (o minWidthOption) applyExpander(p *ExpanderProps) { p.MinWidth = float32(o) }
func (o growOption) applyExpander(p *ExpanderProps)     { p.Grow = bool(o) }

type expandedOption bool

func (o expandedOption) applyExpander(p *ExpanderProps) { p.Expanded = bool(o) }

// Expanded sets the initial expanded state of an Expander or Accordion item.
func Expanded(v bool) expandedOption { return expandedOption(v) }

type expanderControlledOption bool

func (o expanderControlledOption) applyExpander(p *ExpanderProps) { p.Controlled = bool(o) }

// ExpanderControlled makes activation request changes through OnChange
// without mutating internal state; callers apply the state with the
// controller's SetExpanded.
func ExpanderControlled(v bool) expanderControlledOption { return expanderControlledOption(v) }

type expanderBodyOption struct{ fn func(*wenyi.Element) }

func (o expanderBodyOption) applyExpander(p *ExpanderProps) { p.Body = o.fn }

// ExpanderBody populates the collapsible body panel.
func ExpanderBody(fn func(*wenyi.Element)) expanderBodyOption { return expanderBodyOption{fn: fn} }

type expanderHeaderExtraOption struct{ fn func(*wenyi.Element) }

func (o expanderHeaderExtraOption) applyExpander(p *ExpanderProps) { p.HeaderExtra = o.fn }

// ExpanderHeaderExtra adds custom content to the header row after the label.
func ExpanderHeaderExtra(fn func(*wenyi.Element)) expanderHeaderExtraOption {
	return expanderHeaderExtraOption{fn: fn}
}

type expanderChangeOption struct{ fn func(bool) }

func (o expanderChangeOption) applyExpander(p *ExpanderProps) { p.OnChange = o.fn }

// OnExpandedChange registers a callback invoked with the requested expanded
// state.
func OnExpandedChange(fn func(bool)) expanderChangeOption { return expanderChangeOption{fn: fn} }

type expanderControlOption struct{ fn func(*ExpanderController) }

func (o expanderControlOption) applyExpander(p *ExpanderProps) { p.OnReady = o.fn }

// ExpanderControl receives a controller for programmatic expand/collapse.
func ExpanderControl(fn func(*ExpanderController)) expanderControlOption {
	return expanderControlOption{fn: fn}
}

var (
	_ ExpanderOption = Disabled()
	_ ExpanderOption = Icon("")
	_ ExpanderOption = Width(0)
	_ ExpanderOption = MinWidth(0)
	_ ExpanderOption = Grow()
	_ ExpanderOption = Expanded(false)
	_ ExpanderOption = ExpanderControlled(false)
	_ ExpanderOption = ExpanderBody(nil)
	_ ExpanderOption = ExpanderHeaderExtra(nil)
	_ ExpanderOption = OnExpandedChange(nil)
	_ ExpanderOption = ExpanderControl(nil)
)

// ExpanderController exposes programmatic control over one Expander.
type ExpanderController struct {
	expandedFn func() bool
	setFn      func(bool)
}

// Expanded reports the current expanded state.
func (c *ExpanderController) Expanded() bool {
	if c == nil || c.expandedFn == nil {
		return false
	}
	return c.expandedFn()
}

// SetExpanded updates the expanded state and rebuilds/removes the body.
func (c *ExpanderController) SetExpanded(v bool) {
	if c != nil && c.setFn != nil {
		c.setFn(v)
	}
}

// Toggle flips the expanded state.
func (c *ExpanderController) Toggle() {
	if c == nil || c.expandedFn == nil || c.setFn == nil {
		return
	}
	c.setFn(!c.expandedFn())
}

// Expander builds a Fluent Expander with a focusable header, optional leading
// icon, rotating chevron, lazy body content, disabled state, controlled or
// uncontrolled expansion, Enter/Space/Left/Right keyboard behavior and
// expanded/collapsed accessibility flags.
func (k *Kit) Expander(parent *wenyi.Element, header string, opts ...ExpanderOption) *wenyi.Element {
	props := ExpanderProps{Header: header}
	for _, opt := range opts {
		if opt != nil {
			opt.applyExpander(&props)
		}
	}
	if header != "" {
		props.Header = header
	}
	return k.buildExpander(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildExpander(parent *wenyi.Element, props ExpanderProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "expander", props.DebugName)
	metrics := k.design.Metrics.Expander
	expanded := props.Expanded
	enabled := !props.Disabled
	rootStyle := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		Background(p.Background1).
		BorderWidth(StrokeThin).
		BorderColor(p.Stroke2).
		Radius(metrics.Radius).
		Overflow(wenyi.OverflowHidden).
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

	headerText := props.Header
	labelColor := p.Foreground1
	iconColor := p.Foreground2
	if !enabled {
		labelColor = p.ForegroundDisabled
		iconColor = p.ForegroundDisabled
	}
	headerBase := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyStart).
		Gap(0).
		WidthPercent(100).
		Height(metrics.HeaderHeight).
		PaddingTRBL(0, metrics.PaddingH, 0, metrics.PaddingH).
		Background(clearFill).
		BorderWidth(StrokeThin).
		BorderColor(clearStroke).
		Radius(0).
		FlexShrink(0)
	if enabled {
		headerBase = headerBase.Cursor(wenyi.CursorHand)
	}
	headerTS := roleStyle(Body1Strong, labelColor, fonts)
	headerBtn := wenyi.NewButton(root, "", headerBase, headerTS)
	setElementDebugName(headerBtn, debugChildName(debugRoot, "header"))
	_ = headerBtn.SetTextStyle(headerTS)
	_ = headerBtn.SetHoverStyle(headerBase.Background(p.SubtleBackgroundHover))
	_ = headerBtn.SetPressedStyle(headerBase.Background(p.SubtleBackgroundPressed))
	_ = headerBtn.SetStateStyle(wenyi.StateFocus, headerBase.BorderColor(p.StrokeFocus2))
	if props.Disabled {
		_ = headerBtn.SetEnabled(false)
		_ = headerBtn.SetDisabledStyle(headerBase)
	}
	attachWinUIFocusRing(headerBtn, p.StrokeFocus2, p.StrokeFocus1, metrics.Radius, -StrokeThin, -StrokeThin, debugChildName(debugRoot, "header"))

	content := wenyi.NewRow(headerBtn, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifySpaceBetween).
		WidthPercent(100).
		FlexGrow(1).FlexShrink(1))
	setElementDebugName(content, debugChildName(debugRoot, "header.content"))
	left := wenyi.NewRow(content, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Gap(SpacingS).
		FlexShrink(1))
	setElementDebugName(left, debugChildName(debugRoot, "header.left"))
	if props.Icon != "" {
		k.newIconElement(left, props.Icon, IconVariantRegular, metrics.IconSize, metrics.IconSize, iconColor,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0), fonts, debugChildName(debugRoot, "header.icon"))
	}
	labelEl := wenyi.NewText(left, headerText,
		wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(1),
		roleStyle(Body1Strong, labelColor, fonts))
	setElementDebugName(labelEl, debugChildName(debugRoot, "header.label"))
	if props.HeaderExtra != nil {
		extra := wenyi.NewRow(left, wenyi.NewStyle().
			Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).Gap(SpacingXS).FlexShrink(0))
		setElementDebugName(extra, debugChildName(debugRoot, "header.extra"))
		props.HeaderExtra(extra)
	}
	chevronHolder := wenyi.NewContainer(content, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Width(metrics.ChevronSize).Height(metrics.ChevronSize).
		FlexShrink(0))
	setElementDebugName(chevronHolder, debugChildName(debugRoot, "header.chevron"))
	k.newIconElement(chevronHolder, IconChevronDown, IconVariantRegular, metrics.ChevronSize, metrics.ChevronSize, iconColor,
		wenyi.NewStyle().Display(wenyi.DisplayBlock).Width(metrics.ChevronSize).Height(metrics.ChevronSize), fonts,
		debugChildName(debugRoot, "header.chevron.icon"))

	var bodyEl *wenyi.Element
	buildBody := func() {
		if bodyEl != nil && bodyEl.Valid() {
			return
		}
		if props.Body == nil {
			return
		}
		bodyEl = wenyi.NewColumn(root, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			PaddingTRBL(0, metrics.BodyPadding, metrics.BodyPadding, metrics.BodyPadding).
			FlexShrink(0))
		setElementDebugName(bodyEl, debugChildName(debugRoot, "body"))
		props.Body(bodyEl)
	}
	destroyBody := func() {
		if bodyEl != nil && bodyEl.Valid() {
			_ = bodyEl.Destroy()
		}
		bodyEl = nil
	}
	updateA11y := func() {
		flags := uint32(0)
		if expanded {
			flags |= wenyi.A11yFlagExpanded
		}
		if props.Disabled {
			flags |= wenyi.A11yFlagDisabled
		}
		_ = headerBtn.SetA11y(wenyi.A11yRoleButton, props.Header, "")
		_ = headerBtn.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yFlags: wenyi.UintValue(uint64(flags)),
		})
	}
	updateVisual := func() {
		transform := [6]float32{1, 0, 0, 1, 0, 0}
		if expanded {
			transform = [6]float32{-1, 0, 0, -1, metrics.ChevronSize, metrics.ChevronSize}
		}
		_ = chevronHolder.SetStyle(wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Width(metrics.ChevronSize).Height(metrics.ChevronSize).
			Transform(transform[0], transform[1], transform[2], transform[3], transform[4], transform[5]).
			FlexShrink(0))
		if expanded {
			buildBody()
		} else {
			destroyBody()
		}
		updateA11y()
	}
	setExpanded := func(next, notify bool) {
		if expanded == next {
			if next {
				buildBody()
			}
			updateVisual()
			return
		}
		expanded = next
		updateVisual()
		if notify && props.OnChange != nil {
			props.OnChange(expanded)
		}
	}
	activate := func() {
		if !enabled {
			return
		}
		next := !expanded
		if props.Controlled {
			if props.OnChange != nil {
				props.OnChange(next)
			}
			return
		}
		setExpanded(next, true)
	}
	_, _ = headerBtn.OnActivate(func(wenyi.Event) { activate() })
	_, _ = headerBtn.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
		if isCapturePhase(ev) || !enabled {
			return
		}
		switch ev.Key {
		case 39: // Right: expand
			if props.Controlled {
				if props.OnChange != nil && !expanded {
					props.OnChange(true)
				}
			} else {
				setExpanded(true, true)
			}
		case 37: // Left: collapse
			if props.Controlled {
				if props.OnChange != nil && expanded {
					props.OnChange(false)
				}
			} else {
				setExpanded(false, true)
			}
		}
	})
	updateVisual()
	if props.OnReady != nil {
		props.OnReady(&ExpanderController{
			expandedFn: func() bool { return expanded },
			setFn:      func(v bool) { setExpanded(v, false) },
		})
	}
	return root
}

// AccordionItem describes one item in an Accordion.
type AccordionItem struct {
	Header   string
	Icon     string
	Body     func(body *wenyi.Element)
	Expanded bool
	Disabled bool
}

// AccordionProps configures k.Accordion and the registered
// "<namespace>.accordion" factory.
type AccordionProps struct {
	Items      []AccordionItem
	Single     bool
	Controlled bool
	Width      float32
	MinWidth   float32
	Grow       bool
	OnChange   func(index int, expanded bool)
	OnReady    func(*AccordionController)
	DebugName  string
}

// AccordionOption configures k.Accordion.
type AccordionOption interface{ applyAccordion(*AccordionProps) }

func (o widthOption) applyAccordion(p *AccordionProps)    { p.Width = float32(o) }
func (o minWidthOption) applyAccordion(p *AccordionProps) { p.MinWidth = float32(o) }
func (o growOption) applyAccordion(p *AccordionProps)     { p.Grow = bool(o) }

type accordionItemsOption []AccordionItem

func (o accordionItemsOption) applyAccordion(p *AccordionProps) {
	p.Items = append([]AccordionItem(nil), []AccordionItem(o)...)
}

// AccordionItems seeds the accordion items. The slice is copied.
func AccordionItems(items ...AccordionItem) AccordionOption {
	return accordionItemsOption(append([]AccordionItem(nil), items...))
}

type accordionSingleOption struct{}

func (o accordionSingleOption) applyAccordion(p *AccordionProps) { p.Single = true }

// AccordionSingle allows at most one expanded item at a time.
func AccordionSingle() accordionSingleOption { return accordionSingleOption{} }

type accordionControlledOption bool

func (o accordionControlledOption) applyAccordion(p *AccordionProps) {
	p.Controlled = bool(o)
}

// AccordionControlled makes item activation request changes through OnChange
// without mutating internal state; apply them with the controller.
func AccordionControlled(v bool) accordionControlledOption {
	return accordionControlledOption(v)
}

type accordionChangeOption struct{ fn func(int, bool) }

func (o accordionChangeOption) applyAccordion(p *AccordionProps) { p.OnChange = o.fn }

// OnAccordionChange registers a callback invoked with the item index and
// requested expanded state.
func OnAccordionChange(fn func(int, bool)) accordionChangeOption {
	return accordionChangeOption{fn: fn}
}

type accordionControlOption struct{ fn func(*AccordionController) }

func (o accordionControlOption) applyAccordion(p *AccordionProps) { p.OnReady = o.fn }

// AccordionControl receives a controller for programmatic item expansion.
func AccordionControl(fn func(*AccordionController)) accordionControlOption {
	return accordionControlOption{fn: fn}
}

var (
	_ AccordionOption = Width(0)
	_ AccordionOption = MinWidth(0)
	_ AccordionOption = Grow()
	_ AccordionOption = AccordionItems()
	_ AccordionOption = AccordionSingle()
	_ AccordionOption = AccordionControlled(false)
	_ AccordionOption = OnAccordionChange(nil)
	_ AccordionOption = AccordionControl(nil)
)

// AccordionController exposes programmatic item control for an Accordion.
type AccordionController struct {
	count    int
	expanded func(int) bool
	set      func(int, bool)
	single   bool
}

// Count returns the number of accordion items.
func (c *AccordionController) Count() int {
	if c == nil {
		return 0
	}
	return c.count
}

// Expanded reports whether the item at index is expanded.
func (c *AccordionController) Expanded(index int) bool {
	if c == nil || c.expanded == nil || index < 0 || index >= c.count {
		return false
	}
	return c.expanded(index)
}

// SetExpanded sets an item's expanded state, enforcing single-expand mode.
func (c *AccordionController) SetExpanded(index int, expanded bool) {
	if c == nil || c.set == nil || index < 0 || index >= c.count {
		return
	}
	c.set(index, expanded)
}

// Toggle flips an item's expanded state.
func (c *AccordionController) Toggle(index int) {
	if c == nil || c.expanded == nil || c.set == nil || index < 0 || index >= c.count {
		return
	}
	c.set(index, !c.expanded(index))
}

// Accordion builds a vertical Fluent accordion of Expander items supporting
// single or multiple expanded modes, controlled or uncontrolled state,
// disabled items, lazy body content and expanded-state accessibility.
func (k *Kit) Accordion(parent *wenyi.Element, items []AccordionItem, opts ...AccordionOption) *wenyi.Element {
	props := AccordionProps{Items: append([]AccordionItem(nil), items...)}
	for _, opt := range opts {
		if opt != nil {
			opt.applyAccordion(&props)
		}
	}
	if len(items) > 0 {
		props.Items = append([]AccordionItem(nil), items...)
	}
	return k.buildAccordion(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildAccordion(parent *wenyi.Element, props AccordionProps, fonts *runtimeFonts) *wenyi.Element {
	debugRoot := componentDebugName(k, "accordion", props.DebugName)
	rootStyle := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		Gap(SpacingXS).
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
	states := make([]bool, len(props.Items))
	controllers := make([]*ExpanderController, len(props.Items))
	for i := range props.Items {
		states[i] = props.Items[i].Expanded
	}
	for i := range props.Items {
		idx := i
		item := props.Items[i]
		itemRoot := debugChildName(debugRoot, "item["+itoa(idx)+"]")
		onToggle := func(next bool) {
			if props.Controlled {
				if props.OnChange != nil {
					props.OnChange(idx, next)
				}
				return
			}
			if next && props.Single {
				for j := range states {
					if j != idx && states[j] {
						states[j] = false
						if controllers[j] != nil {
							controllers[j].SetExpanded(false)
						}
						if props.OnChange != nil {
							props.OnChange(j, false)
						}
					}
				}
			}
			states[idx] = next
			if props.OnChange != nil {
				props.OnChange(idx, next)
			}
		}
		k.buildExpander(root, ExpanderProps{
			Header:     item.Header,
			Icon:       item.Icon,
			Expanded:   item.Expanded,
			Disabled:   item.Disabled,
			Controlled: props.Controlled,
			Body:       item.Body,
			OnChange:   onToggle,
			OnReady:    func(c *ExpanderController) { controllers[idx] = c },
			DebugName:  itemRoot,
		}, fonts)
	}
	if props.OnReady != nil {
		props.OnReady(&AccordionController{
			count:  len(props.Items),
			single: props.Single,
			expanded: func(index int) bool {
				if index < 0 || index >= len(states) {
					return false
				}
				return states[index]
			},
			set: func(index int, expanded bool) {
				if index < 0 || index >= len(states) {
					return
				}
				if expanded && props.Single {
					for j := range states {
						if j != index && states[j] {
							states[j] = false
							if controllers[j] != nil {
								controllers[j].SetExpanded(false)
							}
						}
					}
				}
				states[index] = expanded
				if controllers[index] != nil {
					controllers[index].SetExpanded(expanded)
				}
			},
		})
	}
	return root
}
