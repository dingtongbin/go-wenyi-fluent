// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"math"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// PopoverPosition selects the preferred side of the anchor where a Popover or
// Flyout surface is placed. When the preferred side lacks room the popover
// flips to the opposite side and clamps inside the work area.
type PopoverPosition string

const (
	PopoverTop    PopoverPosition = "top"
	PopoverBottom PopoverPosition = "bottom"
	PopoverLeft   PopoverPosition = "left"
	PopoverRight  PopoverPosition = "right"
)

// FlyoutPlacement and FlyoutPosition are aliases of PopoverPosition.
type FlyoutPlacement = PopoverPosition
type FlyoutPosition = PopoverPosition

const (
	FlyoutTop    = PopoverTop
	FlyoutBottom = PopoverBottom
	FlyoutLeft   = PopoverLeft
	FlyoutRight  = PopoverRight
)

func normalizePopoverPosition(p PopoverPosition) PopoverPosition {
	switch p {
	case PopoverTop, PopoverBottom, PopoverLeft, PopoverRight:
		return p
	default:
		return PopoverBottom
	}
}

// PopoverProps configures k.Popover/k.Flyout and the registered
// "<namespace>.popover"/"<namespace>.flyout" factories. Content builds
// arbitrary child content inside the popover content host. Zero boolean fields
// use the defaults documented on the matching options (light dismiss, outside
// click, Escape, restore focus and auto focus on; trap focus defaults to Modal).
type PopoverProps struct {
	Content   func(content *wenyi.Element)
	Label     string
	Anchor    *wenyi.Element
	PointX    float32
	PointY    float32
	hasPoint  bool
	Placement PopoverPosition
	Offset    float32
	offsetSet bool
	Arrow     bool
	Width     float32
	Height    float32
	MaxWidth  float32

	Modal            bool
	LightDismiss     bool
	lightDismissSet  bool
	OutsideClick     bool
	outsideClickSet  bool
	CloseOnEscape    bool
	closeOnEscapeSet bool
	TrapFocus        bool
	trapFocusSet     bool
	RestoreFocus     bool
	restoreFocusSet  bool
	AutoFocus        bool
	autoFocusSet     bool
	Open             bool

	Background  wenyi.Color
	BorderWidth float32
	BorderColor wenyi.Color
	Radius      float32
	borderSet   bool
	radiusSet   bool

	OnOpen       func()
	OnClose      func()
	OnOpenChange func(open bool)
	OnDismissed  func()
	OnReady      func(*PopoverController)
	DebugName    string
}

// FlyoutProps is an alias of PopoverProps.
type FlyoutProps = PopoverProps

// PopoverOption configures k.Popover and k.Flyout. Shared Background, Border,
// Radius and DebugName options apply with explicit local values.
type PopoverOption interface{ applyPopover(*PopoverProps) }

// FlyoutOption is an alias of PopoverOption.
type FlyoutOption = PopoverOption

// PopoverController exposes programmatic open/close, anchor/point switching,
// placement and reposition control over a Popover or Flyout.
type PopoverController struct {
	openFn         func() bool
	showFn         func() error
	showAtFn       func(float32, float32) error
	showForFn      func(*wenyi.Element) error
	closeFn        func() error
	dismissFn      func() error
	repositionFn   func() error
	placementFn    func() PopoverPosition
	resolvedFn     func() PopoverPosition
	setPlacementFn func(PopoverPosition)
	setArrowFn     func(bool)
	setAnchorFn    func(*wenyi.Element)
}

// Open reports whether the popover is open.
func (c *PopoverController) Open() bool {
	if c == nil || c.openFn == nil {
		return false
	}
	return c.openFn()
}

// Show opens the popover using its configured anchor element or point.
func (c *PopoverController) Show() error {
	if c == nil || c.showFn == nil {
		return nil
	}
	return c.showFn()
}

// ShowAt opens the popover anchored at the scene-space point (x, y).
func (c *PopoverController) ShowAt(x, y float32) error {
	if c == nil || c.showAtFn == nil {
		return nil
	}
	return c.showAtFn(x, y)
}

// ShowFor opens the popover anchored to anchor.
func (c *PopoverController) ShowFor(anchor *wenyi.Element) error {
	if c == nil || c.showForFn == nil {
		return nil
	}
	return c.showForFn(anchor)
}

// Close closes the popover without emitting the dismissal callback.
func (c *PopoverController) Close() error {
	if c == nil || c.closeFn == nil {
		return nil
	}
	return c.closeFn()
}

// Dismiss closes the popover and emits the dismissal callback.
func (c *PopoverController) Dismiss() error {
	if c == nil || c.dismissFn == nil {
		return nil
	}
	return c.dismissFn()
}

// Reposition recomputes placement, flipping, clamping and arrow geometry from
// the current anchor, surface size and viewport (call after a programmatic
// window/layout resize).
func (c *PopoverController) Reposition() error {
	if c == nil || c.repositionFn == nil {
		return nil
	}
	return c.repositionFn()
}

// Placement returns the configured preferred placement.
func (c *PopoverController) Placement() PopoverPosition {
	if c == nil || c.placementFn == nil {
		return PopoverBottom
	}
	return c.placementFn()
}

// ResolvedPlacement returns the side selected after flipping/clamping.
func (c *PopoverController) ResolvedPlacement() PopoverPosition {
	if c == nil || c.resolvedFn == nil {
		return PopoverBottom
	}
	return c.resolvedFn()
}

// SetPlacement updates the preferred placement and repositions an open
// popover.
func (c *PopoverController) SetPlacement(placement PopoverPosition) {
	if c != nil && c.setPlacementFn != nil {
		c.setPlacementFn(placement)
	}
}

// SetArrow toggles the optional pointer arrow.
func (c *PopoverController) SetArrow(v bool) {
	if c != nil && c.setArrowFn != nil {
		c.setArrowFn(v)
	}
}

// SetAnchor sets the default anchor element for subsequent Show calls.
func (c *PopoverController) SetAnchor(anchor *wenyi.Element) {
	if c != nil && c.setAnchorFn != nil {
		c.setAnchorFn(anchor)
	}
}

// Popover is a generic anchored Fluent Popover/Flyout wrapper. Element returns
// the hidden component root placeholder, Content returns the arbitrary content
// host and Surface returns the styled popover surface. Popups use the
// documented public scene-root absolute-layout fallback until wenyi exposes a
// generic overlay primitive.
type Popover struct {
	el      *wenyi.Element
	content *wenyi.Element
	surface *wenyi.Element
	ctrl    *PopoverController
}

// Element returns the hidden component placeholder root.
func (p *Popover) Element() *wenyi.Element {
	if p == nil {
		return nil
	}
	return p.el
}

// Content returns the content host inside the popover surface.
func (p *Popover) Content() *wenyi.Element {
	if p == nil {
		return nil
	}
	return p.content
}

// Surface returns the styled popover surface element.
func (p *Popover) Surface() *wenyi.Element {
	if p == nil {
		return nil
	}
	return p.surface
}

// Open reports whether the popover is open.
func (p *Popover) Open() bool {
	if p == nil || p.ctrl == nil {
		return false
	}
	return p.ctrl.Open()
}

// Show opens the popover using its configured anchor element or point.
func (p *Popover) Show() error {
	if p == nil || p.ctrl == nil {
		return popoverInvalidError("fluent.Popover.Show")
	}
	return p.ctrl.Show()
}

// ShowAt opens the popover anchored at the scene-space point (x, y).
func (p *Popover) ShowAt(x, y float32) error {
	if p == nil || p.ctrl == nil {
		return popoverInvalidError("fluent.Popover.ShowAt")
	}
	if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) ||
		math.IsNaN(float64(y)) || math.IsInf(float64(y), 0) {
		return &wenyi.Error{
			Op:      "fluent.Popover.ShowAt",
			Status:  wenyi.StatusInvalidArgument,
			Message: "popover point must be finite",
		}
	}
	return p.ctrl.ShowAt(x, y)
}

// ShowFor opens the popover anchored to anchor.
func (p *Popover) ShowFor(anchor *wenyi.Element) error {
	if p == nil || p.ctrl == nil {
		return popoverInvalidError("fluent.Popover.ShowFor")
	}
	if anchor == nil || !anchor.Valid() {
		return &wenyi.Error{
			Op:      "fluent.Popover.ShowFor",
			Status:  wenyi.StatusInvalidArgument,
			Message: "popover anchor is required",
		}
	}
	return p.ctrl.ShowFor(anchor)
}

// Close closes the popover without emitting the dismissal callback.
func (p *Popover) Close() error {
	if p == nil || p.ctrl == nil {
		return popoverInvalidError("fluent.Popover.Close")
	}
	return p.ctrl.Close()
}

// Dismiss closes the popover and emits the dismissal callback.
func (p *Popover) Dismiss() error {
	if p == nil || p.ctrl == nil {
		return popoverInvalidError("fluent.Popover.Dismiss")
	}
	return p.ctrl.Dismiss()
}

// Reposition recomputes placement, flipping, clamping and arrow geometry.
func (p *Popover) Reposition() error {
	if p == nil || p.ctrl == nil {
		return popoverInvalidError("fluent.Popover.Reposition")
	}
	return p.ctrl.Reposition()
}

// Placement returns the configured preferred placement.
func (p *Popover) Placement() PopoverPosition {
	if p == nil || p.ctrl == nil {
		return PopoverBottom
	}
	return p.ctrl.Placement()
}

// ResolvedPlacement returns the side selected after flipping/clamping.
func (p *Popover) ResolvedPlacement() PopoverPosition {
	if p == nil || p.ctrl == nil {
		return PopoverBottom
	}
	return p.ctrl.ResolvedPlacement()
}

// SetPlacement updates the preferred placement and repositions an open popover.
func (p *Popover) SetPlacement(placement PopoverPosition) {
	if p != nil && p.ctrl != nil {
		p.ctrl.SetPlacement(placement)
	}
}

// SetArrow toggles the optional pointer arrow.
func (p *Popover) SetArrow(v bool) {
	if p != nil && p.ctrl != nil {
		p.ctrl.SetArrow(v)
	}
}

// SetAnchor sets the default anchor element for subsequent Show calls.
func (p *Popover) SetAnchor(anchor *wenyi.Element) {
	if p != nil && p.ctrl != nil {
		p.ctrl.SetAnchor(anchor)
	}
}

func popoverInvalidError(op string) error {
	return &wenyi.Error{
		Op:      op,
		Status:  wenyi.StatusInvalidHandle,
		Message: "fluent popover is not initialized",
	}
}

type popoverContentOption struct{ fn func(*wenyi.Element) }

func (o popoverContentOption) applyPopover(p *PopoverProps) { p.Content = o.fn }

// PopoverContent builds arbitrary content inside the popover content host.
func PopoverContent(fn func(content *wenyi.Element)) popoverContentOption {
	return popoverContentOption{fn: fn}
}

type popoverLabelOption string

func (o popoverLabelOption) applyPopover(p *PopoverProps) { p.Label = string(o) }

// PopoverLabel sets the accessible Group/Dialog name ("Popover"/"Flyout").
func PopoverLabel(label string) popoverLabelOption { return popoverLabelOption(label) }

type popoverAnchorOption struct{ el *wenyi.Element }

func (o popoverAnchorOption) applyPopover(p *PopoverProps) { p.Anchor = o.el }

// PopoverAnchor sets the default anchor element.
func PopoverAnchor(el *wenyi.Element) popoverAnchorOption { return popoverAnchorOption{el: el} }

type popoverPointOption struct {
	x, y float32
}

func (o popoverPointOption) applyPopover(p *PopoverProps) {
	p.PointX = o.x
	p.PointY = o.y
	p.hasPoint = true
}

// PopoverPoint sets the default scene-space anchor point.
func PopoverPoint(x, y float32) popoverPointOption { return popoverPointOption{x: x, y: y} }

type popoverPlacementOption PopoverPosition

func (o popoverPlacementOption) applyPopover(p *PopoverProps) {
	p.Placement = PopoverPosition(o)
}

// PopoverPlacement sets the preferred placement side (default Bottom).
func PopoverPlacement(placement PopoverPosition) popoverPlacementOption {
	return popoverPlacementOption(placement)
}

// PopoverPositionOption and PopoverSetPlacement are aliases of PopoverPlacement.
func PopoverPositionOption(placement PopoverPosition) popoverPlacementOption {
	return popoverPlacementOption(placement)
}

func PopoverSetPlacement(placement PopoverPosition) popoverPlacementOption {
	return popoverPlacementOption(placement)
}

type popoverOffsetOption float32

func (o popoverOffsetOption) applyPopover(p *PopoverProps) {
	p.Offset = float32(o)
	p.offsetSet = true
}

// PopoverOffset sets the gap between the anchor edge and the surface (or arrow
// tip when Arrow is enabled).
func PopoverOffset(px float32) popoverOffsetOption { return popoverOffsetOption(px) }

type popoverArrowOption bool

func (o popoverArrowOption) applyPopover(p *PopoverProps) { p.Arrow = bool(o) }

// PopoverArrow toggles the optional pointer arrow.
func PopoverArrow(v bool) popoverArrowOption { return popoverArrowOption(v) }

type popoverWidthOption float32

func (o popoverWidthOption) applyPopover(p *PopoverProps) { p.Width = float32(o) }

// PopoverWidth sets an explicit surface width.
func PopoverWidth(px float32) popoverWidthOption { return popoverWidthOption(px) }

type popoverHeightOption float32

func (o popoverHeightOption) applyPopover(p *PopoverProps) { p.Height = float32(o) }

// PopoverHeight sets an explicit surface height.
func PopoverHeight(px float32) popoverHeightOption { return popoverHeightOption(px) }

type popoverMaxWidthOption float32

func (o popoverMaxWidthOption) applyPopover(p *PopoverProps) { p.MaxWidth = float32(o) }

// PopoverMaxWidth caps the intrinsic surface width.
func PopoverMaxWidth(px float32) popoverMaxWidthOption { return popoverMaxWidthOption(px) }

type popoverModalOption bool

func (o popoverModalOption) applyPopover(p *PopoverProps) { p.Modal = bool(o) }

// PopoverModal enables a blocking full-scene scrim and defaults focus trapping
// on unless PopoverTrapFocus is set explicitly.
func PopoverModal(v bool) popoverModalOption { return popoverModalOption(v) }

type popoverLightDismissOption bool

func (o popoverLightDismissOption) applyPopover(p *PopoverProps) {
	p.LightDismiss = bool(o)
	p.lightDismissSet = true
}

// PopoverLightDismiss enables light-dismiss behavior (outside click and
// Escape, subject to their individual options). Default true.
func PopoverLightDismiss(v bool) popoverLightDismissOption {
	return popoverLightDismissOption(v)
}

type popoverOutsideClickOption bool

func (o popoverOutsideClickOption) applyPopover(p *PopoverProps) {
	p.OutsideClick = bool(o)
	p.outsideClickSet = true
}

// PopoverOutsideClick enables dismissal on pointer-down outside the surface
// (and outside the non-modal anchor). Default true.
func PopoverOutsideClick(v bool) popoverOutsideClickOption {
	return popoverOutsideClickOption(v)
}

type popoverCloseOnEscapeOption bool

func (o popoverCloseOnEscapeOption) applyPopover(p *PopoverProps) {
	p.CloseOnEscape = bool(o)
	p.closeOnEscapeSet = true
}

// PopoverCloseOnEscape enables Escape dismissal while focus is inside the
// popover. Default true.
func PopoverCloseOnEscape(v bool) popoverCloseOnEscapeOption {
	return popoverCloseOnEscapeOption(v)
}

type popoverTrapFocusOption bool

func (o popoverTrapFocusOption) applyPopover(p *PopoverProps) {
	p.TrapFocus = bool(o)
	p.trapFocusSet = true
}

// PopoverTrapFocus traps Tab focus inside the popover by temporarily disabling
// outside focus targets while open. Defaults to the Modal value.
func PopoverTrapFocus(v bool) popoverTrapFocusOption { return popoverTrapFocusOption(v) }

type popoverRestoreFocusOption bool

func (o popoverRestoreFocusOption) applyPopover(p *PopoverProps) {
	p.RestoreFocus = bool(o)
	p.restoreFocusSet = true
}

// PopoverRestoreFocus restores focus to the previously focused element (or
// anchor) on close. Default true.
func PopoverRestoreFocus(v bool) popoverRestoreFocusOption {
	return popoverRestoreFocusOption(v)
}

type popoverAutoFocusOption bool

func (o popoverAutoFocusOption) applyPopover(p *PopoverProps) {
	p.AutoFocus = bool(o)
	p.autoFocusSet = true
}

// PopoverAutoFocus focuses the first focusable content element (or the surface
// when content has none) on open. Default true.
func PopoverAutoFocus(v bool) popoverAutoFocusOption { return popoverAutoFocusOption(v) }

type popoverOpenOption bool

func (o popoverOpenOption) applyPopover(p *PopoverProps) { p.Open = bool(o) }

// PopoverOpen opens the popover during construction using the configured
// anchor or point.
func PopoverOpen(v bool) popoverOpenOption { return popoverOpenOption(v) }

type popoverOnOpenOption struct{ fn func() }

func (o popoverOnOpenOption) applyPopover(p *PopoverProps) { p.OnOpen = o.fn }

// PopoverOnOpen registers the open callback.
func PopoverOnOpen(fn func()) popoverOnOpenOption { return popoverOnOpenOption{fn: fn} }

type popoverOnCloseOption struct{ fn func() }

func (o popoverOnCloseOption) applyPopover(p *PopoverProps) { p.OnClose = o.fn }

// PopoverOnClose registers the close callback (any close reason).
func PopoverOnClose(fn func()) popoverOnCloseOption { return popoverOnCloseOption{fn: fn} }

type popoverOnOpenChangeOption struct{ fn func(bool) }

func (o popoverOnOpenChangeOption) applyPopover(p *PopoverProps) {
	p.OnOpenChange = o.fn
}

// PopoverOnOpenChange registers an open-state callback.
func PopoverOnOpenChange(fn func(bool)) popoverOnOpenChangeOption {
	return popoverOnOpenChangeOption{fn: fn}
}

type popoverOnDismissedOption struct{ fn func() }

func (o popoverOnDismissedOption) applyPopover(p *PopoverProps) { p.OnDismissed = o.fn }

// PopoverOnDismissed registers the light-dismiss/Escape/outside-click dismissal
// callback (not invoked by programmatic Close).
func PopoverOnDismissed(fn func()) popoverOnDismissedOption {
	return popoverOnDismissedOption{fn: fn}
}

type popoverControlOption struct{ fn func(*PopoverController) }

func (o popoverControlOption) applyPopover(p *PopoverProps) { p.OnReady = o.fn }

// PopoverControl receives a controller for programmatic open/close,
// placement, arrow and reposition control.
func PopoverControl(fn func(*PopoverController)) popoverControlOption {
	return popoverControlOption{fn: fn}
}

func (o backgroundOption) applyPopover(p *PopoverProps) { p.Background = wenyi.Color(o) }
func (o borderOption) applyPopover(p *PopoverProps) {
	p.BorderWidth = o.width
	p.BorderColor = o.color
	p.borderSet = true
}
func (o radiusOption) applyPopover(p *PopoverProps) {
	p.Radius = float32(o)
	p.radiusSet = true
}

var (
	_ PopoverOption = PopoverContent(nil)
	_ PopoverOption = PopoverLabel("")
	_ PopoverOption = PopoverAnchor(nil)
	_ PopoverOption = PopoverPoint(0, 0)
	_ PopoverOption = PopoverPlacement(PopoverBottom)
	_ PopoverOption = PopoverOffset(0)
	_ PopoverOption = PopoverArrow(false)
	_ PopoverOption = PopoverWidth(0)
	_ PopoverOption = PopoverHeight(0)
	_ PopoverOption = PopoverMaxWidth(0)
	_ PopoverOption = PopoverModal(false)
	_ PopoverOption = PopoverLightDismiss(true)
	_ PopoverOption = PopoverOutsideClick(true)
	_ PopoverOption = PopoverCloseOnEscape(true)
	_ PopoverOption = PopoverTrapFocus(false)
	_ PopoverOption = PopoverRestoreFocus(true)
	_ PopoverOption = PopoverAutoFocus(true)
	_ PopoverOption = PopoverOpen(false)
	_ PopoverOption = PopoverOnOpen(nil)
	_ PopoverOption = PopoverOnClose(nil)
	_ PopoverOption = PopoverOnOpenChange(nil)
	_ PopoverOption = PopoverOnDismissed(nil)
	_ PopoverOption = PopoverControl(nil)
	_ PopoverOption = Background(wenyi.Color{})
	_ PopoverOption = Border(0, wenyi.Color{})
	_ PopoverOption = Radius(0)
	_ PopoverOption = debugNameOption("")
)

const popoverViewportMargin float32 = 8

func popoverElementVisible(el *wenyi.Element) bool {
	if el == nil || !el.Valid() {
		return false
	}
	cur := el
	for i := 0; i < 256 && cur != nil && cur.Valid(); i++ {
		if !cur.Visible() {
			return false
		}
		parent, ok, err := cur.Parent()
		if err != nil || !ok || parent == nil || !parent.Valid() {
			break
		}
		cur = parent
	}
	return true
}

func popoverCollectFocusables(root, skip *wenyi.Element, out *[]*wenyi.Element) {
	if root == nil || !root.Valid() {
		return
	}
	if skip != nil && root.Handle() == skip.Handle() {
		return
	}
	if root.Focusable() && root.Enabled() && popoverElementVisible(root) {
		*out = append(*out, root)
	}
	children, err := root.Children()
	if err != nil {
		return
	}
	for _, child := range children {
		popoverCollectFocusables(child, skip, out)
	}
}

func popoverSubtreeContains(root *wenyi.Element, target uint64) bool {
	if root == nil || !root.Valid() || target == 0 {
		return false
	}
	if root.Handle() == target {
		return true
	}
	children, err := root.Children()
	if err != nil {
		return false
	}
	for _, child := range children {
		if popoverSubtreeContains(child, target) {
			return true
		}
	}
	return false
}

func popoverClamp(v, minV, maxV float32) float32 {
	if maxV < minV {
		return minV
	}
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

// Popover builds a generic Fluent anchored Popover using the documented public
// scene-root absolute-layout fallback until wenyi exposes a generic overlay
// primitive. It hosts arbitrary content, supports anchor elements or points,
// all four placement sides with flipping/clamping, offset and optional arrow,
// modal scrim, light-dismiss/outside-click/Escape policies, focus trap/restore
// and open/close/dismiss callbacks.
func (k *Kit) Popover(parent *wenyi.Element, opts ...PopoverOption) *Popover {
	props := PopoverProps{Label: "Popover", Placement: PopoverBottom,
		LightDismiss: true, OutsideClick: true, CloseOnEscape: true, RestoreFocus: true, AutoFocus: true}
	for _, opt := range opts {
		if opt != nil {
			opt.applyPopover(&props)
		}
	}
	return k.buildPopover(parent, props, "popover", "Popover")
}

// Flyout is an alias of Popover with the "flyout" component debug name and
// registry factory.
func (k *Kit) Flyout(parent *wenyi.Element, opts ...PopoverOption) *Popover {
	props := PopoverProps{Label: "Flyout", Placement: PopoverBottom,
		LightDismiss: true, OutsideClick: true, CloseOnEscape: true, RestoreFocus: true, AutoFocus: true}
	for _, opt := range opts {
		if opt != nil {
			opt.applyPopover(&props)
		}
	}
	return k.buildPopover(parent, props, "flyout", "Flyout")
}

func (k *Kit) buildPopover(parent *wenyi.Element, props PopoverProps, component, defaultLabel string) *Popover {
	p := k.design.Palette
	debugRoot := componentDebugName(k, component, props.DebugName)
	metrics := k.design.Metrics.Popover
	if metrics.Padding < 0 {
		metrics.Padding = 0
	}
	if metrics.ArrowSize <= 0 {
		metrics.ArrowSize = 10
	}
	if metrics.BorderWidth < 0 {
		metrics.BorderWidth = 0
	}
	label := props.Label
	if label == "" {
		label = defaultLabel
	}
	placement := normalizePopoverPosition(props.Placement)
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
	lightDismiss := props.LightDismiss
	outsideClick := props.OutsideClick
	closeOnEscape := props.CloseOnEscape
	trapFocus := props.TrapFocus
	if !props.trapFocusSet && props.Modal {
		trapFocus = true
	}
	restoreFocus := props.RestoreFocus
	autoFocus := props.AutoFocus
	offset := metrics.Offset
	if props.offsetSet {
		offset = props.Offset
	}
	if offset < 0 {
		offset = 0
	}
	arrowSize := metrics.ArrowSize

	root := wenyi.NewContainer(parent, wenyi.NewStyle().Display(wenyi.DisplayNone))
	setElementDebugName(root, debugRoot)
	wrapper := &Popover{el: root}
	if root == nil || !root.Valid() || root.Err() != nil {
		wrapper.ctrl = &PopoverController{
			openFn:         func() bool { return false },
			showFn:         func() error { return popoverInvalidError("fluent.Popover.Show") },
			showAtFn:       func(float32, float32) error { return popoverInvalidError("fluent.Popover.ShowAt") },
			showForFn:      func(*wenyi.Element) error { return popoverInvalidError("fluent.Popover.ShowFor") },
			closeFn:        func() error { return popoverInvalidError("fluent.Popover.Close") },
			dismissFn:      func() error { return popoverInvalidError("fluent.Popover.Dismiss") },
			repositionFn:   func() error { return popoverInvalidError("fluent.Popover.Reposition") },
			placementFn:    func() PopoverPosition { return PopoverBottom },
			resolvedFn:     func() PopoverPosition { return PopoverBottom },
			setPlacementFn: func(PopoverPosition) {},
			setArrowFn:     func(bool) {},
			setAnchorFn:    func(*wenyi.Element) {},
		}
		return wrapper
	}

	surfaceHost := findSceneRoot(root)
	if surfaceHost == nil {
		surfaceHost = root
	}
	surfaceBaseStyle := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		Absolute().
		Left(0).Top(0).
		Padding(metrics.Padding).
		Background(background).
		BorderWidth(borderW).
		BorderColor(borderColor).
		Radius(radius).
		ZIndex(dropdownZIndex).
		FlexShrink(0)
	if props.Width > 0 {
		surfaceBaseStyle = surfaceBaseStyle.Width(props.Width)
	}
	if props.Height > 0 {
		surfaceBaseStyle = surfaceBaseStyle.Height(props.Height)
	}
	if props.MaxWidth > 0 {
		surfaceBaseStyle = surfaceBaseStyle.MaxWidth(props.MaxWidth)
	}
	surfaceBaseStyle = p.applyShadow(surfaceBaseStyle, metrics.Elevation)

	scrim := wenyi.NewContainer(surfaceHost, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Absolute().Left(0).Top(0).
		WidthPercent(100).HeightPercent(100).
		Background(p.BackgroundOverlay).
		ZIndex(dropdownZIndex))
	setElementDebugName(scrim, debugRoot+".scrim")
	_ = scrim.SetA11y(wenyi.A11yRoleNone, "", "")
	_ = scrim.SetMany(map[wenyi.Property]wenyi.Value{
		wenyi.PropA11yFlags: wenyi.UintValue(uint64(wenyi.A11yFlagHidden)),
	})
	_ = scrim.SetVisible(false)

	surface := wenyi.NewColumn(surfaceHost, surfaceBaseStyle)
	setElementDebugName(surface, debugRoot+".surface")
	a11yRole := wenyi.A11yRoleGroup
	if props.Modal {
		a11yRole = wenyi.A11yRoleDialog
	}
	_ = surface.SetA11y(a11yRole, label, "")
	_ = surface.SetFocusable(false)
	_ = surface.SetVisible(false)

	content := wenyi.NewColumn(surface, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		FlexShrink(0))
	setElementDebugName(content, debugRoot+".content")
	if props.Content != nil {
		props.Content(content)
	}
	captureVisibility := func() map[uint64]bool {
		vis := make(map[uint64]bool)
		var walk func(el *wenyi.Element)
		walk = func(el *wenyi.Element) {
			if el == nil || !el.Valid() {
				return
			}
			vis[el.Handle()] = el.Visible()
			children, err := el.Children()
			if err != nil {
				return
			}
			for _, child := range children {
				walk(child)
			}
		}
		walk(surface)
		return vis
	}
	restoreVisibility := func(vis map[uint64]bool) {
		if surface == nil || !surface.Valid() {
			return
		}
		var walk func(el *wenyi.Element)
		walk = func(el *wenyi.Element) {
			if el == nil || !el.Valid() {
				return
			}
			if v, ok := vis[el.Handle()]; ok {
				_ = el.SetVisible(v)
			}
			children, err := el.Children()
			if err != nil {
				return
			}
			for _, child := range children {
				walk(child)
			}
		}
		walk(surface)
		_ = surface.SetVisible(true)
	}
	surfaceVis := captureVisibility()
	hideElementTree(surface)
	_ = surface.SetVisible(false)

	arrow := wenyi.NewContainer(surfaceHost, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Absolute().Left(0).Top(0).
		Width(arrowSize).Height(arrowSize).
		ZIndex(dropdownZIndex))
	setElementDebugName(arrow, debugRoot+".arrow")
	_ = arrow.SetA11y(wenyi.A11yRoleNone, "", "")
	_ = arrow.SetMany(map[wenyi.Property]wenyi.Value{
		wenyi.PropA11yFlags: wenyi.UintValue(uint64(wenyi.A11yFlagHidden)),
	})
	_ = arrow.SetVisible(false)
	var arrowCanvas *wenyi.Canvas
	if canvas, err := wenyi.NewCanvas(arrow, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		WidthPercent(100).HeightPercent(100)); err == nil && canvas != nil {
		arrowCanvas = canvas
	}

	var (
		open             bool
		rootEl           *wenyi.Element
		currentAnchor    = props.Anchor
		pointX           = props.PointX
		pointY           = props.PointY
		hasPoint         = props.hasPoint
		preferredPlace   = placement
		resolvedPlace    = placement
		arrowEnabled     = props.Arrow
		placedRect       wenyi.Rect
		restoreEl        *wenyi.Element
		outsideSub       *wenyi.Subscription
		keySub           *wenyi.Subscription
		focusSub         *wenyi.Subscription
		overlayReg       *overlayRegistration
		scrollSubs       []*wenyi.Subscription
		trap             focusTrap
		surfaceFocusSet  bool
		surfacePrevFocus bool
		onOpenCb         = props.OnOpen
		onCloseCb        = props.OnClose
		onOpenChangeCb   = props.OnOpenChange
		onDismissedCb    = props.OnDismissed
		reposition       func() error
		repositioning    bool
		enforcingFocus   bool
		trapRefreshing   bool
		closeInternal    func(dismissed bool, restore bool, clickedTarget uint64)
		showInternal     func(anchor *wenyi.Element, usePoint bool, px, py float32, op string) error
		setupScrollSubs  func()
		clearSubs        func()
		trapOutside      func()
		focusInside      func()
		drawArrow        func(placement PopoverPosition)
	)

	clearSubs = func() {
		if outsideSub != nil {
			_ = outsideSub.Close()
			outsideSub = nil
		}
		if keySub != nil {
			_ = keySub.Close()
			keySub = nil
		}
		if focusSub != nil {
			_ = focusSub.Close()
			focusSub = nil
		}
		for _, sub := range scrollSubs {
			if sub != nil {
				_ = sub.Close()
			}
		}
		scrollSubs = scrollSubs[:0]
	}

	setupScrollSubs = func() {
		for _, sub := range scrollSubs {
			if sub != nil {
				_ = sub.Close()
			}
		}
		scrollSubs = scrollSubs[:0]
		if rootEl == nil || !rootEl.Valid() {
			return
		}
		layoutCallback := func(wenyi.Rect) {
			if open && !repositioning {
				repositioning = true
				_ = reposition()
				repositioning = false
			}
		}
		if sub, err := rootEl.OnLayoutChanged(layoutCallback); err == nil && sub != nil {
			scrollSubs = append(scrollSubs, sub)
		}
		if currentAnchor == nil || !currentAnchor.Valid() {
			return
		}
		cur := currentAnchor
		for i := 0; i < 256 && cur != nil && cur.Valid(); i++ {
			anchorEl := cur
			if sub, err := anchorEl.Subscribe(wenyi.EventClassMask(wenyi.EventClassScroll), wenyi.EventScrolled, func(wenyi.Event) {
				if open && !repositioning {
					repositioning = true
					_ = reposition()
					repositioning = false
				}
			}); err == nil && sub != nil {
				scrollSubs = append(scrollSubs, sub)
			}
			if cur.Handle() != rootEl.Handle() {
				if sub, err := anchorEl.OnLayoutChanged(layoutCallback); err == nil && sub != nil {
					scrollSubs = append(scrollSubs, sub)
				}
			}
			if cur.Handle() == rootEl.Handle() {
				break
			}
			parent, ok, err := cur.Parent()
			if err != nil || !ok || parent == nil || !parent.Valid() {
				break
			}
			cur = parent
		}
	}

	drawArrow = func(finalPlacement PopoverPosition) {
		if arrowCanvas == nil {
			return
		}
		var p0, p1, p2 [2]float32
		switch finalPlacement {
		case PopoverTop:
			p0 = [2]float32{0, 0}
			p1 = [2]float32{arrowSize * 0.5, arrowSize}
			p2 = [2]float32{arrowSize, 0}
		case PopoverLeft:
			p0 = [2]float32{arrowSize, 0}
			p1 = [2]float32{0, arrowSize * 0.5}
			p2 = [2]float32{arrowSize, arrowSize}
		case PopoverRight:
			p0 = [2]float32{0, arrowSize * 0.5}
			p1 = [2]float32{arrowSize, 0}
			p2 = [2]float32{arrowSize, arrowSize}
		default: // PopoverBottom arrow on top edge points up
			p0 = [2]float32{0, arrowSize}
			p1 = [2]float32{arrowSize * 0.5, 0}
			p2 = [2]float32{arrowSize, arrowSize}
		}
		_ = arrowCanvas.Update(func(d *wenyi.CanvasDraw) {
			d.BeginPath()
			d.MoveTo(p0[0], p0[1])
			d.LineTo(p1[0], p1[1])
			d.LineTo(p2[0], p2[1])
			d.ClosePath()
			d.Fill(background)
			if borderW > 0 {
				// Stroke only the two outer edges; the base merges into the
				// surface fill so no seam line crosses the attachment edge.
				d.BeginPath()
				if finalPlacement == PopoverRight {
					d.MoveTo(p1[0], p1[1])
					d.LineTo(p0[0], p0[1])
					d.LineTo(p2[0], p2[1])
				} else {
					d.MoveTo(p0[0], p0[1])
					d.LineTo(p1[0], p1[1])
					d.LineTo(p2[0], p2[1])
				}
				d.Stroke(borderW, borderColor)
			}
		})
	}

	trapOutside = func() {
		if rootEl == nil || !rootEl.Valid() || trapRefreshing {
			return
		}
		trapRefreshing = true
		defer func() { trapRefreshing = false }()
		trap.trap(rootEl, surface, overlayReg)
		trap.subscribe(rootEl, func(ev wenyi.Event) {
			if isCapturePhase(ev) || !open || enforcingFocus {
				return
			}
			focused := findFocusedElement(rootEl)
			if focused == nil {
				return
			}
			if surface != nil && surface.Valid() && popoverSubtreeContains(surface, focused.Handle()) {
				return
			}
			if targetInNewerOverlay(rootEl, overlayReg, focused.Handle()) {
				return
			}
			enforcingFocus = true
			trapOutside()
			focusInside()
			enforcingFocus = false
		}, func() {
			if open {
				trapOutside()
			}
		})
	}

	focusInside = func() {
		if surface == nil || !surface.Valid() {
			return
		}
		var inside []*wenyi.Element
		popoverCollectFocusables(surface, nil, &inside)
		if len(inside) > 0 {
			_ = inside[0].Focus()
			return
		}
		if !surfaceFocusSet {
			surfacePrevFocus = surface.Focusable()
			surfaceFocusSet = true
		}
		_ = surface.SetFocusable(true)
		_ = surface.Focus()
	}

	reposition = func() error {
		if rootEl == nil || !rootEl.Valid() {
			return &wenyi.Error{Op: "fluent.Popover.Reposition", Status: wenyi.StatusInvalidState, Message: "popover is not attached to a scene"}
		}
		viewport, err := rootEl.Layout()
		if err != nil || viewport.W <= 0 || viewport.H <= 0 {
			return &wenyi.Error{Op: "fluent.Popover.Reposition", Status: wenyi.StatusInvalidState, Message: "popover scene is not laid out"}
		}
		var anchorRect wenyi.Rect
		hasAnchorEl := false
		if currentAnchor != nil && currentAnchor.Valid() {
			rect, err := currentAnchor.Layout()
			if err != nil {
				return err
			}
			anchorRect = rect
			hasAnchorEl = true
		} else if hasPoint {
			anchorRect = wenyi.Rect{X: pointX, Y: pointY}
		} else {
			return &wenyi.Error{Op: "fluent.Popover.Reposition", Status: wenyi.StatusInvalidArgument, Message: "popover anchor or point is required"}
		}
		surfaceW, surfaceH := float32(0), float32(0)
		if rect, err := surface.Layout(); err == nil {
			surfaceW, surfaceH = rect.W, rect.H
		}
		if surfaceW <= 0 {
			if props.Width > 0 {
				surfaceW = props.Width
			} else {
				surfaceW = 160
			}
		}
		if surfaceH <= 0 {
			if props.Height > 0 {
				surfaceH = props.Height
			} else {
				surfaceH = 48
			}
		}
		if props.MaxWidth > 0 && surfaceW > props.MaxWidth {
			surfaceW = props.MaxWidth
		}
		availW := viewport.W - 2*popoverViewportMargin
		availH := viewport.H - 2*popoverViewportMargin
		constrainW := false
		constrainH := false
		if availW > 0 && surfaceW > availW {
			surfaceW = availW
			constrainW = true
		}
		if availH > 0 && surfaceH > availH {
			surfaceH = availH
			constrainH = true
		}
		gap := offset
		if arrowEnabled {
			gap += arrowSize
		}
		topSpace := anchorRect.Y - viewport.Y - popoverViewportMargin
		bottomSpace := viewport.Y + viewport.H - (anchorRect.Y + anchorRect.H) - popoverViewportMargin
		leftSpace := anchorRect.X - viewport.X - popoverViewportMargin
		rightSpace := viewport.X + viewport.W - (anchorRect.X + anchorRect.W) - popoverViewportMargin
		finalPlacement := preferredPlace
		switch preferredPlace {
		case PopoverTop:
			if topSpace < gap+surfaceH && bottomSpace > topSpace {
				finalPlacement = PopoverBottom
			}
		case PopoverBottom:
			if bottomSpace < gap+surfaceH && topSpace > bottomSpace {
				finalPlacement = PopoverTop
			}
		case PopoverLeft:
			if leftSpace < gap+surfaceW && rightSpace > leftSpace {
				finalPlacement = PopoverRight
			}
		case PopoverRight:
			if rightSpace < gap+surfaceW && leftSpace > rightSpace {
				finalPlacement = PopoverLeft
			}
		}
		resolvedPlace = finalPlacement
		var x, y float32
		switch finalPlacement {
		case PopoverTop:
			x = anchorRect.X + anchorRect.W*0.5 - surfaceW*0.5
			y = anchorRect.Y - gap - surfaceH
		case PopoverLeft:
			x = anchorRect.X - gap - surfaceW
			y = anchorRect.Y + anchorRect.H*0.5 - surfaceH*0.5
		case PopoverRight:
			x = anchorRect.X + anchorRect.W + gap
			y = anchorRect.Y + anchorRect.H*0.5 - surfaceH*0.5
		default:
			x = anchorRect.X + anchorRect.W*0.5 - surfaceW*0.5
			y = anchorRect.Y + anchorRect.H + gap
		}
		x = popoverClamp(x, viewport.X+popoverViewportMargin, viewport.X+viewport.W-popoverViewportMargin-surfaceW)
		y = popoverClamp(y, viewport.Y+popoverViewportMargin, viewport.Y+viewport.H-popoverViewportMargin-surfaceH)
		style := surfaceBaseStyle.Left(x - viewport.X).Top(y - viewport.Y)
		if props.Width > 0 || constrainW {
			style = style.Width(surfaceW)
		}
		if props.Height > 0 || constrainH {
			style = style.Height(surfaceH)
		}
		_ = surface.SetStyle(style)
		placedRect = wenyi.Rect{X: x, Y: y, W: surfaceW, H: surfaceH}

		if arrowEnabled && arrowCanvas != nil {
			arrowX, arrowY := x, y
			inset := radius + 2
			switch finalPlacement {
			case PopoverTop:
				center := anchorRect.X + anchorRect.W*0.5 - x - arrowSize*0.5
				center = popoverClamp(center, inset, surfaceW-inset-arrowSize)
				arrowX = x + center
				arrowY = y + surfaceH - 1
			case PopoverLeft:
				center := anchorRect.Y + anchorRect.H*0.5 - y - arrowSize*0.5
				center = popoverClamp(center, inset, surfaceH-inset-arrowSize)
				arrowX = x + surfaceW - 1
				arrowY = y + center
			case PopoverRight:
				center := anchorRect.Y + anchorRect.H*0.5 - y - arrowSize*0.5
				center = popoverClamp(center, inset, surfaceH-inset-arrowSize)
				arrowX = x - arrowSize + 1
				arrowY = y + center
			default:
				center := anchorRect.X + anchorRect.W*0.5 - x - arrowSize*0.5
				center = popoverClamp(center, inset, surfaceW-inset-arrowSize)
				arrowX = x + center
				arrowY = y - arrowSize + 1
			}
			_ = arrow.SetStyle(wenyi.NewStyle().
				Display(wenyi.DisplayBlock).
				Absolute().
				Left(arrowX - viewport.X).Top(arrowY - viewport.Y).
				Width(arrowSize).Height(arrowSize).
				ZIndex(dropdownZIndex))
			drawArrow(finalPlacement)
			_ = arrow.SetVisible(true)
		} else if arrow != nil && arrow.Valid() {
			_ = arrow.SetVisible(false)
		}
		_ = hasAnchorEl
		return nil
	}

	closeInternal = func(dismissed bool, restore bool, clickedTarget uint64) {
		if !open {
			return
		}
		open = false
		var clickedOutside *wenyi.Element
		if clickedTarget != 0 && rootEl != nil && rootEl.Valid() {
			clickedOutside = findElementByHandle(rootEl, clickedTarget)
		}
		clearSubs()
		trap.restore()
		unregisterOverlay(overlayReg)
		overlayReg = nil
		if surfaceFocusSet && surface != nil && surface.Valid() {
			_ = surface.SetFocusable(surfacePrevFocus)
			surfaceFocusSet = false
		}
		if surface != nil && surface.Valid() {
			surfaceVis = captureVisibility()
			hideElementTree(surface)
			_ = surface.SetVisible(false)
			_ = surface.SetStyle(surfaceBaseStyle)
		}
		if scrim != nil && scrim.Valid() {
			_ = scrim.SetVisible(false)
		}
		if arrow != nil && arrow.Valid() {
			_ = arrow.SetVisible(false)
		}
		placedRect = wenyi.Rect{}
		if restore && restoreFocus && restoreEl != nil && restoreEl.Valid() {
			_ = restoreEl.Focus()
		} else if !restore && dismissed {
			if target := focusableOutsideTarget(clickedOutside); target != nil {
				_ = target.Focus()
			}
		}
		restoreEl = nil
		if onCloseCb != nil {
			onCloseCb()
		}
		if onOpenChangeCb != nil {
			onOpenChangeCb(false)
		}
		if dismissed && onDismissedCb != nil {
			onDismissedCb()
		}
	}

	showInternal = func(anchor *wenyi.Element, usePoint bool, px, py float32, op string) error {
		if open {
			if anchor != nil && anchor.Valid() {
				currentAnchor = anchor
				hasPoint = false
			} else if usePoint {
				currentAnchor = nil
				pointX = px
				pointY = py
				hasPoint = true
			}
			setupScrollSubs()
			return reposition()
		}
		if anchor != nil && anchor.Valid() {
			currentAnchor = anchor
			hasPoint = false
		} else if usePoint {
			currentAnchor = nil
			pointX = px
			pointY = py
			hasPoint = true
		}
		if (currentAnchor == nil || !currentAnchor.Valid()) && !hasPoint {
			return &wenyi.Error{Op: op, Status: wenyi.StatusInvalidArgument, Message: "popover anchor or point is required"}
		}
		rootEl = findSceneRoot(root)
		if rootEl == nil || !rootEl.Valid() {
			return &wenyi.Error{Op: op, Status: wenyi.StatusInvalidState, Message: "popover is not attached to a scene"}
		}
		viewport, err := rootEl.Layout()
		if err != nil || viewport.W <= 0 || viewport.H <= 0 {
			return &wenyi.Error{Op: op, Status: wenyi.StatusInvalidState, Message: "popover scene is not laid out"}
		}
		restoreEl = findFocusedElement(rootEl)
		if restoreEl == nil && currentAnchor != nil && currentAnchor.Valid() {
			restoreEl = currentAnchor
		}
		_ = rootEl.Add(scrim)
		_ = rootEl.Add(surface)
		_ = rootEl.Add(arrow)
		restoreVisibility(surfaceVis)
		_ = surface.SetVisible(true)
		if props.Modal {
			_ = scrim.SetVisible(true)
		} else {
			_ = scrim.SetVisible(false)
		}
		open = true
		if err := reposition(); err != nil {
			open = false
			surfaceVis = captureVisibility()
			hideElementTree(surface)
			_ = surface.SetVisible(false)
			_ = scrim.SetVisible(false)
			_ = arrow.SetVisible(false)
			restoreEl = nil
			return err
		}
		overlayReg = registerOverlay(rootEl, surface, scrim)
		if trapFocus {
			trapOutside()
		}
		if autoFocus || trapFocus {
			enforcingFocus = true
			focusInside()
			enforcingFocus = false
		}
		setupScrollSubs()
		outsideSub, _ = rootEl.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
			if ev.Phase == wenyi.EventPhaseBubble || !open {
				return
			}
			_ = reposition()
			if pointInRect(ev.PointerX, ev.PointerY, placedRect) {
				return
			}
			if !props.Modal && currentAnchor != nil && currentAnchor.Valid() {
				if ar, err := currentAnchor.Layout(); err == nil && pointInRect(ev.PointerX, ev.PointerY, ar) {
					return
				}
			}
			if targetInNewerOverlay(rootEl, overlayReg, ev.Target) || hasNewerOverlay(rootEl, overlayReg) {
				return
			}
			if lightDismiss && outsideClick {
				closeInternal(true, false, ev.Target)
				return
			}
			// A non-dismissible popover keeps keyboard focus inside so Escape and
			// content navigation remain reachable after an ignored outside click.
			focused := findFocusedElement(rootEl)
			if focused == nil || surface == nil || !surface.Valid() || !popoverSubtreeContains(surface, focused.Handle()) {
				focusInside()
			}
		})
		keySub, _ = rootEl.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
			if isCapturePhase(ev) || !open {
				return
			}
			if trapFocus && ev.Key == wenyi.KeyTab {
				trapOutside()
				return
			}
			if ev.Key != 27 || !lightDismiss || !closeOnEscape {
				return
			}
			inside := surface != nil && surface.Valid() && popoverSubtreeContains(surface, ev.Target)
			if !inside && restoreEl != nil && restoreEl.Valid() && ev.Target == restoreEl.Handle() {
				inside = true
			}
			if inside {
				closeInternal(true, true, 0)
			}
		})
		if onOpenCb != nil {
			onOpenCb()
		}
		if onOpenChangeCb != nil {
			onOpenChangeCb(true)
		}
		return nil
	}

	ctrl := &PopoverController{
		openFn: func() bool { return open },
		showFn: func() error {
			return showInternal(nil, false, 0, 0, "fluent.Popover.Show")
		},
		showAtFn: func(x, y float32) error {
			return showInternal(nil, true, x, y, "fluent.Popover.ShowAt")
		},
		showForFn: func(anchor *wenyi.Element) error {
			return showInternal(anchor, false, 0, 0, "fluent.Popover.ShowFor")
		},
		closeFn: func() error {
			closeInternal(false, true, 0)
			return nil
		},
		dismissFn: func() error {
			closeInternal(true, true, 0)
			return nil
		},
		repositionFn: func() error { return reposition() },
		placementFn:  func() PopoverPosition { return preferredPlace },
		resolvedFn:   func() PopoverPosition { return resolvedPlace },
		setPlacementFn: func(next PopoverPosition) {
			preferredPlace = normalizePopoverPosition(next)
			if open {
				_ = reposition()
			}
		},
		setArrowFn: func(v bool) {
			arrowEnabled = v
			if open {
				_ = reposition()
			}
		},
		setAnchorFn: func(anchor *wenyi.Element) {
			currentAnchor = anchor
			if anchor != nil && anchor.Valid() {
				hasPoint = false
			}
			if open {
				setupScrollSubs()
				_ = reposition()
			}
		},
	}
	wrapper.content = content
	wrapper.surface = surface
	wrapper.ctrl = ctrl
	if props.OnReady != nil {
		props.OnReady(ctrl)
	}
	if props.Open {
		_ = showInternal(nil, false, 0, 0, "fluent.Popover.Open")
	}
	return wrapper
}
