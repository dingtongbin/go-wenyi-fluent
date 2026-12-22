// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// DrawerSide selects the side of the viewport/parent where a Drawer panel is
// placed. DrawerLeft and DrawerRight implement DrawerOption directly.
type DrawerSide string

const (
	DrawerLeft  DrawerSide = "left"
	DrawerRight DrawerSide = "right"
)

func (s DrawerSide) applyDrawer(p *DrawerProps) { p.Side = s }

func normalizeDrawerSide(s DrawerSide) DrawerSide {
	if s == DrawerRight {
		return DrawerRight
	}
	return DrawerLeft
}

// DrawerMode selects overlay (scene-root absolute with optional scrim) or
// inline (in-flow panel) behavior. DrawerOverlay and DrawerInline implement
// DrawerOption directly.
type DrawerMode string

const (
	DrawerOverlay DrawerMode = "overlay"
	DrawerInline  DrawerMode = "inline"
)

func (m DrawerMode) applyDrawer(p *DrawerProps) {
	p.Mode = m
	if m == DrawerInline && !p.trapFocusSet {
		p.TrapFocus = false
	}
}

func normalizeDrawerMode(m DrawerMode) DrawerMode {
	if m == DrawerInline {
		return DrawerInline
	}
	return DrawerOverlay
}

// DrawerProps configures k.Drawer/k.OverlayDrawer and the registered
// "<namespace>.drawer"/"<namespace>.overlaydrawer" factories.
type DrawerProps struct {
	Side             DrawerSide
	Mode             DrawerMode
	Title            string
	Header           func(header *wenyi.Element)
	Body             func(body *wenyi.Element)
	Footer           func(footer *wenyi.Element)
	Label            string
	CloseLabel       string
	Width            float32
	MinWidth         float32
	MaxWidth         float32
	Scrim            bool
	scrimSet         bool
	CloseOnEscape    bool
	closeEscapeSet   bool
	CloseOnBackdrop  bool
	closeBackdropSet bool
	TrapFocus        bool
	trapFocusSet     bool
	RestoreFocus     bool
	restoreFocusSet  bool
	AutoFocus        bool
	autoFocusSet     bool
	CloseButton      bool
	closeButtonSet   bool
	Open             bool
	Background       wenyi.Color
	BorderWidth      float32
	BorderColor      wenyi.Color
	Radius           float32
	borderSet        bool
	radiusSet        bool
	OnOpen           func()
	OnClose          func()
	OnOpenChange     func(open bool)
	OnDismissed      func()
	OnReady          func(*DrawerController)
	DebugName        string
}

// OverlayDrawerProps is an alias of DrawerProps.
type OverlayDrawerProps = DrawerProps

// DrawerOption configures k.Drawer and k.OverlayDrawer. Shared Width, MinWidth,
// MaxWidth, Background, Border, Radius and DebugName options apply with
// explicit local values.
type DrawerOption interface{ applyDrawer(*DrawerProps) }

// OverlayDrawerOption is an alias of DrawerOption.
type OverlayDrawerOption = DrawerOption

// DrawerController exposes programmatic open/close, side and sizing control
// over a Drawer.
type DrawerController struct {
	openFn       func() bool
	showFn       func() error
	closeFn      func() error
	dismissFn    func() error
	toggleFn     func()
	repositionFn func() error
	sideFn       func() DrawerSide
	setSideFn    func(DrawerSide)
}

// Open reports whether the drawer is open.
func (c *DrawerController) Open() bool {
	if c == nil || c.openFn == nil {
		return false
	}
	return c.openFn()
}

// Show opens the drawer.
func (c *DrawerController) Show() error {
	if c == nil || c.showFn == nil {
		return nil
	}
	return c.showFn()
}

// Close closes the drawer without invoking the dismissal callback.
func (c *DrawerController) Close() error {
	if c == nil || c.closeFn == nil {
		return nil
	}
	return c.closeFn()
}

// Dismiss closes the drawer and invokes the dismissal callback.
func (c *DrawerController) Dismiss() error {
	if c == nil || c.dismissFn == nil {
		return nil
	}
	return c.dismissFn()
}

// Toggle opens a closed drawer or closes an open drawer without dismissal.
func (c *DrawerController) Toggle() {
	if c != nil && c.toggleFn != nil {
		c.toggleFn()
	}
}

// Reposition recomputes panel width/side placement from the current viewport
// (call after a programmatic window resize).
func (c *DrawerController) Reposition() error {
	if c == nil || c.repositionFn == nil {
		return nil
	}
	return c.repositionFn()
}

// Side returns the configured side.
func (c *DrawerController) Side() DrawerSide {
	if c == nil || c.sideFn == nil {
		return DrawerLeft
	}
	return c.sideFn()
}

// SetSide updates the side and repositions an open drawer.
func (c *DrawerController) SetSide(side DrawerSide) {
	if c != nil && c.setSideFn != nil {
		c.setSideFn(side)
	}
}

// Drawer is a Fluent side drawer wrapper. Element returns the hidden component
// placeholder root; Panel/Header/Body/Footer/Scroll expose the composed nodes.
type Drawer struct {
	el     *wenyi.Element
	panel  *wenyi.Element
	header *wenyi.Element
	body   *wenyi.Element
	footer *wenyi.Element
	scroll *wenyi.Element
	ctrl   *DrawerController
}

// Element returns the hidden component placeholder root.
func (d *Drawer) Element() *wenyi.Element {
	if d == nil {
		return nil
	}
	return d.el
}

// Panel returns the drawer panel surface.
func (d *Drawer) Panel() *wenyi.Element {
	if d == nil {
		return nil
	}
	return d.panel
}

// Header returns the header content container (nil when no header exists).
func (d *Drawer) Header() *wenyi.Element {
	if d == nil {
		return nil
	}
	return d.header
}

// Body returns the body content container inside the scrolling viewport.
func (d *Drawer) Body() *wenyi.Element {
	if d == nil {
		return nil
	}
	return d.body
}

// Footer returns the footer content container (nil when no footer exists).
func (d *Drawer) Footer() *wenyi.Element {
	if d == nil {
		return nil
	}
	return d.footer
}

// Scroll returns the native ScrollArea hosting the body content.
func (d *Drawer) Scroll() *wenyi.Element {
	if d == nil {
		return nil
	}
	return d.scroll
}

// Open reports whether the drawer is open.
func (d *Drawer) Open() bool {
	if d == nil || d.ctrl == nil {
		return false
	}
	return d.ctrl.Open()
}

// Show opens the drawer.
func (d *Drawer) Show() error {
	if d == nil || d.ctrl == nil {
		return drawerInvalidError("fluent.Drawer.Show")
	}
	return d.ctrl.Show()
}

// Close closes the drawer without invoking the dismissal callback.
func (d *Drawer) Close() error {
	if d == nil || d.ctrl == nil {
		return drawerInvalidError("fluent.Drawer.Close")
	}
	return d.ctrl.Close()
}

// Dismiss closes the drawer and invokes the dismissal callback.
func (d *Drawer) Dismiss() error {
	if d == nil || d.ctrl == nil {
		return drawerInvalidError("fluent.Drawer.Dismiss")
	}
	return d.ctrl.Dismiss()
}

// Toggle opens a closed drawer or closes an open drawer without dismissal.
func (d *Drawer) Toggle() {
	if d != nil && d.ctrl != nil {
		d.ctrl.Toggle()
	}
}

// Reposition recomputes panel width/side placement from the current viewport.
func (d *Drawer) Reposition() error {
	if d == nil || d.ctrl == nil {
		return drawerInvalidError("fluent.Drawer.Reposition")
	}
	return d.ctrl.Reposition()
}

// Side returns the configured side.
func (d *Drawer) Side() DrawerSide {
	if d == nil || d.ctrl == nil {
		return DrawerLeft
	}
	return d.ctrl.Side()
}

// SetSide updates the side and repositions an open drawer.
func (d *Drawer) SetSide(side DrawerSide) {
	if d != nil && d.ctrl != nil {
		d.ctrl.SetSide(side)
	}
}

func drawerInvalidError(op string) error {
	return &wenyi.Error{
		Op:      op,
		Status:  wenyi.StatusInvalidHandle,
		Message: "fluent drawer is not initialized",
	}
}

type drawerTitleOption string

func (o drawerTitleOption) applyDrawer(p *DrawerProps) { p.Title = string(o) }

// DrawerTitle sets optional header title text rendered before the Header slot.
func DrawerTitle(title string) drawerTitleOption { return drawerTitleOption(title) }

type drawerHeaderOption struct{ fn func(*wenyi.Element) }

func (o drawerHeaderOption) applyDrawer(p *DrawerProps) { p.Header = o.fn }

// DrawerHeader builds arbitrary header content beside the close button.
func DrawerHeader(fn func(header *wenyi.Element)) drawerHeaderOption {
	return drawerHeaderOption{fn: fn}
}

type drawerBodyOption struct{ fn func(*wenyi.Element) }

func (o drawerBodyOption) applyDrawer(p *DrawerProps) { p.Body = o.fn }

// DrawerBody builds arbitrary scrolling body content.
func DrawerBody(fn func(body *wenyi.Element)) drawerBodyOption {
	return drawerBodyOption{fn: fn}
}

type drawerFooterOption struct{ fn func(*wenyi.Element) }

func (o drawerFooterOption) applyDrawer(p *DrawerProps) { p.Footer = o.fn }

// DrawerFooter builds arbitrary footer content.
func DrawerFooter(fn func(footer *wenyi.Element)) drawerFooterOption {
	return drawerFooterOption{fn: fn}
}

type drawerLabelOption string

func (o drawerLabelOption) applyDrawer(p *DrawerProps) { p.Label = string(o) }

// DrawerLabel sets the accessible Group/Dialog name ("Drawer").
func DrawerLabel(label string) drawerLabelOption { return drawerLabelOption(label) }

type drawerCloseLabelOption string

func (o drawerCloseLabelOption) applyDrawer(p *DrawerProps) { p.CloseLabel = string(o) }

// DrawerCloseLabel sets the close button's accessible name ("Close drawer").
func DrawerCloseLabel(label string) drawerCloseLabelOption {
	return drawerCloseLabelOption(label)
}

type drawerScrimOption bool

func (o drawerScrimOption) applyDrawer(p *DrawerProps) {
	p.Scrim = bool(o)
	p.scrimSet = true
}

// DrawerScrim toggles the overlay scrim (default true in overlay mode).
func DrawerScrim(v bool) drawerScrimOption { return drawerScrimOption(v) }

type drawerCloseOnEscapeOption bool

func (o drawerCloseOnEscapeOption) applyDrawer(p *DrawerProps) {
	p.CloseOnEscape = bool(o)
	p.closeEscapeSet = true
}

// DrawerCloseOnEscape toggles Escape dismissal (default true).
func DrawerCloseOnEscape(v bool) drawerCloseOnEscapeOption {
	return drawerCloseOnEscapeOption(v)
}

type drawerCloseOnBackdropOption bool

func (o drawerCloseOnBackdropOption) applyDrawer(p *DrawerProps) {
	p.CloseOnBackdrop = bool(o)
	p.closeBackdropSet = true
}

// DrawerCloseOnBackdrop toggles outside/backdrop dismissal in overlay mode
// (default true; ignored in inline mode).
func DrawerCloseOnBackdrop(v bool) drawerCloseOnBackdropOption {
	return drawerCloseOnBackdropOption(v)
}

type drawerTrapFocusOption bool

func (o drawerTrapFocusOption) applyDrawer(p *DrawerProps) {
	p.TrapFocus = bool(o)
	p.trapFocusSet = true
}

// DrawerTrapFocus traps Tab focus inside the panel by disabling outside focus
// targets while open. Defaults to true for overlay mode and false for inline.
func DrawerTrapFocus(v bool) drawerTrapFocusOption { return drawerTrapFocusOption(v) }

type drawerRestoreFocusOption bool

func (o drawerRestoreFocusOption) applyDrawer(p *DrawerProps) {
	p.RestoreFocus = bool(o)
	p.restoreFocusSet = true
}

// DrawerRestoreFocus restores the previously focused element on close
// (default true).
func DrawerRestoreFocus(v bool) drawerRestoreFocusOption {
	return drawerRestoreFocusOption(v)
}

type drawerAutoFocusOption bool

func (o drawerAutoFocusOption) applyDrawer(p *DrawerProps) {
	p.AutoFocus = bool(o)
	p.autoFocusSet = true
}

// DrawerAutoFocus focuses the first body control (or first panel control / the
// panel itself) on open (default true).
func DrawerAutoFocus(v bool) drawerAutoFocusOption { return drawerAutoFocusOption(v) }

type drawerCloseButtonOption bool

func (o drawerCloseButtonOption) applyDrawer(p *DrawerProps) {
	p.CloseButton = bool(o)
	p.closeButtonSet = true
}

// DrawerCloseButton toggles the header close button (default true).
func DrawerCloseButton(v bool) drawerCloseButtonOption {
	return drawerCloseButtonOption(v)
}

type drawerOpenOption bool

func (o drawerOpenOption) applyDrawer(p *DrawerProps) { p.Open = bool(o) }

// DrawerOpen opens the drawer during construction when the scene is laid out.
func DrawerOpen(v bool) drawerOpenOption { return drawerOpenOption(v) }

type drawerOnOpenOption struct{ fn func() }

func (o drawerOnOpenOption) applyDrawer(p *DrawerProps) { p.OnOpen = o.fn }

// DrawerOnOpen registers the open callback.
func DrawerOnOpen(fn func()) drawerOnOpenOption { return drawerOnOpenOption{fn: fn} }

type drawerOnCloseOption struct{ fn func() }

func (o drawerOnCloseOption) applyDrawer(p *DrawerProps) { p.OnClose = o.fn }

// DrawerOnClose registers the close callback (any close reason).
func DrawerOnClose(fn func()) drawerOnCloseOption { return drawerOnCloseOption{fn: fn} }

type drawerOnOpenChangeOption struct{ fn func(bool) }

func (o drawerOnOpenChangeOption) applyDrawer(p *DrawerProps) { p.OnOpenChange = o.fn }

// DrawerOnOpenChange registers an open-state callback.
func DrawerOnOpenChange(fn func(bool)) drawerOnOpenChangeOption {
	return drawerOnOpenChangeOption{fn: fn}
}

type drawerOnDismissedOption struct{ fn func() }

func (o drawerOnDismissedOption) applyDrawer(p *DrawerProps) { p.OnDismissed = o.fn }

// DrawerOnDismissed registers the dismissal callback (Escape/backdrop/close
// button).
func DrawerOnDismissed(fn func()) drawerOnDismissedOption {
	return drawerOnDismissedOption{fn: fn}
}

type drawerControlOption struct{ fn func(*DrawerController) }

func (o drawerControlOption) applyDrawer(p *DrawerProps) { p.OnReady = o.fn }

// DrawerControl receives a controller for programmatic open/close/side/sizing.
func DrawerControl(fn func(*DrawerController)) drawerControlOption {
	return drawerControlOption{fn: fn}
}

func (o widthOption) applyDrawer(p *DrawerProps)      { p.Width = float32(o) }
func (o minWidthOption) applyDrawer(p *DrawerProps)   { p.MinWidth = float32(o) }
func (o maxWidthOption) applyDrawer(p *DrawerProps)   { p.MaxWidth = float32(o) }
func (o backgroundOption) applyDrawer(p *DrawerProps) { p.Background = wenyi.Color(o) }
func (o borderOption) applyDrawer(p *DrawerProps) {
	p.BorderWidth = o.width
	p.BorderColor = o.color
	p.borderSet = true
}
func (o radiusOption) applyDrawer(p *DrawerProps) {
	p.Radius = float32(o)
	p.radiusSet = true
}

var (
	_ DrawerOption = DrawerLeft
	_ DrawerOption = DrawerRight
	_ DrawerOption = DrawerOverlay
	_ DrawerOption = DrawerInline
	_ DrawerOption = DrawerTitle("")
	_ DrawerOption = DrawerHeader(nil)
	_ DrawerOption = DrawerBody(nil)
	_ DrawerOption = DrawerFooter(nil)
	_ DrawerOption = DrawerLabel("")
	_ DrawerOption = DrawerCloseLabel("")
	_ DrawerOption = DrawerScrim(true)
	_ DrawerOption = DrawerCloseOnEscape(true)
	_ DrawerOption = DrawerCloseOnBackdrop(true)
	_ DrawerOption = DrawerTrapFocus(false)
	_ DrawerOption = DrawerRestoreFocus(true)
	_ DrawerOption = DrawerAutoFocus(true)
	_ DrawerOption = DrawerCloseButton(true)
	_ DrawerOption = DrawerOpen(false)
	_ DrawerOption = DrawerOnOpen(nil)
	_ DrawerOption = DrawerOnClose(nil)
	_ DrawerOption = DrawerOnOpenChange(nil)
	_ DrawerOption = DrawerOnDismissed(nil)
	_ DrawerOption = DrawerControl(nil)
	_ DrawerOption = Width(0)
	_ DrawerOption = MinWidth(0)
	_ DrawerOption = MaxWidth(0)
	_ DrawerOption = Background(wenyi.Color{})
	_ DrawerOption = Border(0, wenyi.Color{})
	_ DrawerOption = Radius(0)
	_ DrawerOption = debugNameOption("")
)

func captureDrawerVisibility(root *wenyi.Element) map[uint64]bool {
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
	walk(root)
	return vis
}

func restoreDrawerVisibility(root *wenyi.Element, vis map[uint64]bool) {
	if root == nil || !root.Valid() {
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
	walk(root)
	_ = root.SetVisible(true)
}

// Drawer builds a WinUI 3 / Fluent 2 side drawer with left/right placement,
// overlay (scene-root absolute panel + optional scrim) or inline (in-flow
// panel) modes, width/min/max clamping to the viewport, header/body/footer
// slots with a scrolling body ScrollArea, optional close button, configurable
// Escape/backdrop/focus-trap/focus-restore/auto-focus policies and compact
// density metrics. Overlay panels use the documented public absolute-layout
// fallback until wenyi exposes a generic overlay primitive.
func (k *Kit) Drawer(parent *wenyi.Element, opts ...DrawerOption) *Drawer {
	props := DrawerProps{Label: "Drawer", CloseLabel: "Close drawer", Mode: DrawerOverlay, Side: DrawerLeft,
		Scrim: true, CloseOnEscape: true, CloseOnBackdrop: true, TrapFocus: true, RestoreFocus: true, AutoFocus: true, CloseButton: true}
	for _, opt := range opts {
		if opt != nil {
			opt.applyDrawer(&props)
		}
	}
	return k.buildDrawer(parent, props, "drawer", "Drawer")
}

// OverlayDrawer is an alias of Drawer with the "overlaydrawer" component debug
// name and registry factory.
func (k *Kit) OverlayDrawer(parent *wenyi.Element, opts ...DrawerOption) *Drawer {
	props := DrawerProps{Label: "Drawer", CloseLabel: "Close drawer", Mode: DrawerOverlay, Side: DrawerLeft,
		Scrim: true, CloseOnEscape: true, CloseOnBackdrop: true, TrapFocus: true, RestoreFocus: true, AutoFocus: true, CloseButton: true}
	for _, opt := range opts {
		if opt != nil {
			opt.applyDrawer(&props)
		}
	}
	return k.buildDrawer(parent, props, "overlaydrawer", "Drawer")
}

func (k *Kit) buildDrawer(parent *wenyi.Element, props DrawerProps, component, defaultLabel string) *Drawer {
	p := k.design.Palette
	fonts := k.fontsFor(parent)
	debugRoot := componentDebugName(k, component, props.DebugName)
	metrics := k.design.Metrics.Drawer
	if metrics.Width <= 0 {
		metrics.Width = 320
	}
	if metrics.MinWidth <= 0 {
		metrics.MinWidth = 240
	}
	if metrics.MaxWidth <= 0 {
		metrics.MaxWidth = 480
	}
	if metrics.Padding < 0 {
		metrics.Padding = 0
	}
	if metrics.HeaderMinHeight < 0 {
		metrics.HeaderMinHeight = 0
	}
	if metrics.FooterPadding < 0 {
		metrics.FooterPadding = 0
	}
	if metrics.BorderWidth < 0 {
		metrics.BorderWidth = 0
	}
	if metrics.CloseSize <= 0 {
		metrics.CloseSize = 32
	}
	side := normalizeDrawerSide(props.Side)
	mode := normalizeDrawerMode(props.Mode)
	label := props.Label
	if label == "" {
		label = defaultLabel
	}
	closeLabel := props.CloseLabel
	if closeLabel == "" {
		closeLabel = "Close drawer"
	}
	showScrim := props.Scrim
	closeOnEscape := props.CloseOnEscape
	closeOnBackdrop := props.CloseOnBackdrop
	trapFocus := props.TrapFocus
	restoreFocus := props.RestoreFocus
	autoFocus := props.AutoFocus
	closeButton := props.CloseButton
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
	onOpenCb := props.OnOpen
	onCloseCb := props.OnClose
	onOpenChangeCb := props.OnOpenChange
	onDismissedCb := props.OnDismissed

	root := wenyi.NewContainer(parent, wenyi.NewStyle().Display(wenyi.DisplayNone))
	setElementDebugName(root, debugRoot)
	wrapper := &Drawer{el: root}
	if root == nil || !root.Valid() || root.Err() != nil {
		wrapper.ctrl = &DrawerController{
			openFn:       func() bool { return false },
			showFn:       func() error { return drawerInvalidError("fluent.Drawer.Show") },
			closeFn:      func() error { return drawerInvalidError("fluent.Drawer.Close") },
			dismissFn:    func() error { return drawerInvalidError("fluent.Drawer.Dismiss") },
			toggleFn:     func() {},
			repositionFn: func() error { return drawerInvalidError("fluent.Drawer.Reposition") },
			sideFn:       func() DrawerSide { return DrawerLeft },
			setSideFn:    func(DrawerSide) {},
		}
		return wrapper
	}

	sceneRoot := findSceneRoot(root)
	chromeBase := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		Background(background).
		BorderWidth(borderW).
		BorderColor(borderColor).
		Radius(radius).
		FlexShrink(0)
	var panelParent *wenyi.Element
	if mode == DrawerOverlay {
		if sceneRoot != nil && sceneRoot.Valid() {
			panelParent = sceneRoot
		} else {
			panelParent = root
		}
	} else {
		panelParent = parent
	}
	if panelParent == nil || !panelParent.Valid() {
		panelParent = root
	}
	panel := wenyi.NewColumn(panelParent, chromeBase.Display(wenyi.DisplayNone))
	setElementDebugName(panel, debugRoot+".panel")
	panelRole := wenyi.A11yRoleGroup
	if mode == DrawerOverlay {
		panelRole = wenyi.A11yRoleDialog
	}
	_ = panel.SetA11y(panelRole, label, "")
	_ = panel.SetFocusable(false)

	scrimParent := root
	if sceneRoot != nil && sceneRoot.Valid() {
		scrimParent = sceneRoot
	}
	scrim := wenyi.NewContainer(scrimParent, wenyi.NewStyle().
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

	var (
		headerContent  *wenyi.Element
		bodyContent    *wenyi.Element
		footerContent  *wenyi.Element
		bodyScroll     *wenyi.Element
		closeBtn       *wenyi.Element
		open           bool
		rootEl         *wenyi.Element
		restoreEl      *wenyi.Element
		currentSide    = side
		panelOpenStyle wenyi.Style
		placedRect     wenyi.Rect
		panelVis       map[uint64]bool
		outsideSub     *wenyi.Subscription
		keySub         *wenyi.Subscription
		focusSub       *wenyi.Subscription
		overlayReg     *overlayRegistration
		layoutSubs     []*wenyi.Subscription
		repositioning  bool
		enforcingFocus bool
		trapRefreshing bool
		trap           focusTrap
		panelFocusSet  bool
		panelPrevFocus bool
		reposition     func() error
		closeInternal  func(dismissed bool, restore bool, clickedTarget uint64)
		showInternal   func() error
		trapOutside    func()
		focusInside    func()
	)

	hasHeader := props.Title != "" || props.Header != nil || closeButton
	if hasHeader {
		header := wenyi.NewRow(panel, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyStart).
			WidthPercent(100).
			MinHeight(metrics.HeaderMinHeight).
			PaddingTRBL(metrics.Padding, metrics.Padding, metrics.Padding, metrics.Padding).
			Gap(SpacingS).
			BorderWidthTRBL(0, 0, StrokeThin, 0).
			BorderColor(p.Stroke2).
			FlexShrink(0))
		setElementDebugName(header, debugRoot+".header")
		headerContent = wenyi.NewColumn(header, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStart).
			JustifyContent(wenyi.JustifyCenter).
			Gap(SpacingXXS).
			FlexGrow(1).
			FlexShrink(1))
		setElementDebugName(headerContent, debugRoot+".header.content")
		if props.Title != "" {
			title := wenyi.NewText(headerContent, props.Title,
				wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
				roleStyle(Subtitle2, p.Foreground1, fonts))
			setElementDebugName(title, debugRoot+".header.title")
		}
		if props.Header != nil {
			props.Header(headerContent)
		}
		if closeButton {
			closeBtn = k.IconButton(header, IconDismiss, ButtonSubtle, SizeSmall,
				Width(metrics.CloseSize), Height(metrics.CloseSize),
				DebugName(debugRoot+".close"),
				OnClick(func(*wenyi.Element) {
					closeInternal(true, true, 0)
				}))
			_ = closeBtn.SetA11y(wenyi.A11yRoleButton, closeLabel, "")
		}
	}

	bodyScroll = wenyi.NewScrollArea(panel, 0, true, wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		WidthPercent(100).
		FlexGrow(1).
		FlexShrink(1))
	setElementDebugName(bodyScroll, debugRoot+".body")
	_ = applyScrollbarStyle(bodyScroll, k.scrollbarSpec(), true)
	bodyContent = wenyi.NewColumn(bodyScroll, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).
		Padding(metrics.Padding).
		FlexShrink(0))
	setElementDebugName(bodyContent, debugRoot+".body.content")
	if props.Body != nil {
		props.Body(bodyContent)
	}

	if props.Footer != nil {
		footer := wenyi.NewColumn(panel, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			WidthPercent(100).
			Padding(metrics.FooterPadding).
			BorderWidthTRBL(StrokeThin, 0, 0, 0).
			BorderColor(p.Stroke2).
			FlexShrink(0))
		setElementDebugName(footer, debugRoot+".footer")
		footerContent = wenyi.NewColumn(footer, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			FlexShrink(0))
		setElementDebugName(footerContent, debugRoot+".footer.content")
		props.Footer(footerContent)
	}

	panelVis = captureDrawerVisibility(panel)
	hideElementTree(panel)
	_ = panel.SetStyle(chromeBase.Display(wenyi.DisplayNone))
	_ = panel.SetVisible(false)

	trapOutside = func() {
		if rootEl == nil || !rootEl.Valid() || trapRefreshing {
			return
		}
		trapRefreshing = true
		defer func() { trapRefreshing = false }()
		trap.trap(rootEl, panel, overlayReg)
		trap.subscribe(rootEl, func(ev wenyi.Event) {
			if isCapturePhase(ev) || !open || enforcingFocus {
				return
			}
			focused := findFocusedElement(rootEl)
			if focused == nil {
				return
			}
			if panel != nil && panel.Valid() && popoverSubtreeContains(panel, focused.Handle()) {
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
		if panel == nil || !panel.Valid() {
			return
		}
		if bodyContent != nil && bodyContent.Valid() {
			var bodyFocus []*wenyi.Element
			popoverCollectFocusables(bodyContent, nil, &bodyFocus)
			if len(bodyFocus) > 0 {
				_ = bodyFocus[0].Focus()
				return
			}
		}
		var panelFocus []*wenyi.Element
		popoverCollectFocusables(panel, nil, &panelFocus)
		if len(panelFocus) > 0 {
			_ = panelFocus[0].Focus()
			return
		}
		if !panelFocusSet {
			panelPrevFocus = panel.Focusable()
			panelFocusSet = true
		}
		_ = panel.SetFocusable(true)
		_ = panel.Focus()
	}

	reposition = func() error {
		if rootEl == nil || !rootEl.Valid() {
			rootEl = findSceneRoot(root)
		}
		if rootEl == nil || !rootEl.Valid() {
			return &wenyi.Error{Op: "fluent.Drawer.Reposition", Status: wenyi.StatusInvalidState, Message: "drawer is not attached to a scene"}
		}
		viewport, err := rootEl.Layout()
		if err != nil || viewport.W <= 0 || viewport.H <= 0 {
			return &wenyi.Error{Op: "fluent.Drawer.Reposition", Status: wenyi.StatusInvalidState, Message: "drawer scene is not laid out"}
		}
		width := props.Width
		if width <= 0 {
			width = metrics.Width
		}
		minW := props.MinWidth
		if minW <= 0 {
			minW = metrics.MinWidth
		}
		maxW := props.MaxWidth
		if maxW <= 0 {
			maxW = metrics.MaxWidth
		}
		if minW > 0 && width < minW {
			width = minW
		}
		if maxW > 0 && width > maxW {
			width = maxW
		}
		if viewport.W > 0 && width > viewport.W {
			width = viewport.W
		}
		if width < 0 {
			width = 0
		}
		chrome := chromeBase.Width(width)
		if mode == DrawerOverlay {
			x := viewport.X
			if currentSide == DrawerRight {
				x = viewport.X + viewport.W - width
			}
			style := chrome.Absolute().Left(x - viewport.X).Top(0).Height(viewport.H).ZIndex(dropdownZIndex)
			style = p.applyShadow(style, metrics.Elevation)
			panelOpenStyle = style
			placedRect = wenyi.Rect{X: x, Y: viewport.Y, W: width, H: viewport.H}
		} else {
			align := wenyi.AlignStart
			if currentSide == DrawerRight {
				align = wenyi.AlignEnd
			}
			panelOpenStyle = chrome.HeightPercent(100).AlignSelf(align)
			placedRect = wenyi.Rect{X: viewport.X, Y: viewport.Y, W: width, H: viewport.H}
		}
		if open {
			_ = panel.SetStyle(panelOpenStyle)
		} else {
			_ = panel.SetStyle(panelOpenStyle.Display(wenyi.DisplayNone))
		}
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
		for _, sub := range layoutSubs {
			if sub != nil {
				_ = sub.Close()
			}
		}
		layoutSubs = layoutSubs[:0]
		trap.restore()
		unregisterOverlay(overlayReg)
		overlayReg = nil
		if panelFocusSet && panel != nil && panel.Valid() {
			_ = panel.SetFocusable(panelPrevFocus)
			panelFocusSet = false
		}
		if panel != nil && panel.Valid() {
			panelVis = captureDrawerVisibility(panel)
			hideElementTree(panel)
			_ = panel.SetVisible(false)
			_ = panel.SetStyle(panelOpenStyle.Display(wenyi.DisplayNone))
		}
		if scrim != nil && scrim.Valid() {
			_ = scrim.SetVisible(false)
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

	showInternal = func() error {
		if open {
			return reposition()
		}
		rootEl = findSceneRoot(root)
		if rootEl == nil || !rootEl.Valid() {
			return &wenyi.Error{Op: "fluent.Drawer.Show", Status: wenyi.StatusInvalidState, Message: "drawer is not attached to a scene"}
		}
		viewport, err := rootEl.Layout()
		if err != nil || viewport.W <= 0 || viewport.H <= 0 {
			return &wenyi.Error{Op: "fluent.Drawer.Show", Status: wenyi.StatusInvalidState, Message: "drawer scene is not laid out"}
		}
		restoreEl = findFocusedElement(rootEl)
		if mode == DrawerOverlay {
			_ = rootEl.Add(scrim)
			_ = rootEl.Add(panel)
			if showScrim {
				_ = scrim.SetVisible(true)
			} else {
				_ = scrim.SetVisible(false)
			}
		}
		restoreDrawerVisibility(panel, panelVis)
		_ = panel.SetVisible(true)
		open = true
		if err := reposition(); err != nil {
			open = false
			panelVis = captureDrawerVisibility(panel)
			hideElementTree(panel)
			_ = panel.SetVisible(false)
			_ = panel.SetStyle(chromeBase.Display(wenyi.DisplayNone))
			_ = scrim.SetVisible(false)
			restoreEl = nil
			return err
		}
		if mode == DrawerOverlay {
			overlayReg = registerOverlay(rootEl, panel, scrim)
		} else {
			overlayReg = registerOverlayFocusScope(rootEl, panel, scrim)
		}
		if trapFocus {
			trapOutside()
		}
		if autoFocus || trapFocus {
			enforcingFocus = true
			focusInside()
			enforcingFocus = false
		}
		if len(layoutSubs) == 0 {
			layoutSubs = subscribeLayoutAncestors(root, func(wenyi.Rect) {
				if open && !repositioning {
					repositioning = true
					_ = reposition()
					repositioning = false
				}
			})
		}
		keySub, _ = rootEl.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
			if isCapturePhase(ev) || !open {
				return
			}
			if trapFocus && ev.Key == wenyi.KeyTab {
				trapOutside()
				return
			}
			if ev.Key != 27 || !closeOnEscape {
				return
			}
			inside := panel != nil && panel.Valid() && popoverSubtreeContains(panel, ev.Target)
			if !inside && restoreEl != nil && restoreEl.Valid() && ev.Target == restoreEl.Handle() {
				inside = true
			}
			if inside {
				closeInternal(true, true, 0)
			}
		})
		if mode == DrawerOverlay {
			outsideSub, _ = rootEl.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
				if ev.Phase == wenyi.EventPhaseBubble || !open {
					return
				}
				_ = reposition()
				if pointInRect(ev.PointerX, ev.PointerY, placedRect) {
					return
				}
				if targetInNewerOverlay(rootEl, overlayReg, ev.Target) || hasNewerOverlay(rootEl, overlayReg) {
					return
				}
				if closeOnBackdrop {
					target := ev.Target
					if el := elementAtPoint(rootEl, ev.PointerX, ev.PointerY, scrim, panel); el != nil {
						target = el.Handle()
					}
					closeInternal(true, false, target)
					return
				}
				focused := findFocusedElement(rootEl)
				if focused == nil || panel == nil || !panel.Valid() || !popoverSubtreeContains(panel, focused.Handle()) {
					focusInside()
				}
			})
		}
		if onOpenCb != nil {
			onOpenCb()
		}
		if onOpenChangeCb != nil {
			onOpenChangeCb(true)
		}
		return nil
	}

	ctrl := &DrawerController{
		openFn: func() bool { return open },
		showFn: showInternal,
		closeFn: func() error {
			closeInternal(false, true, 0)
			return nil
		},
		dismissFn: func() error {
			closeInternal(true, true, 0)
			return nil
		},
		toggleFn: func() {
			if open {
				closeInternal(false, true, 0)
			} else {
				_ = showInternal()
			}
		},
		repositionFn: reposition,
		sideFn:       func() DrawerSide { return currentSide },
		setSideFn: func(next DrawerSide) {
			currentSide = normalizeDrawerSide(next)
			if open {
				_ = reposition()
			}
		},
	}
	wrapper.panel = panel
	wrapper.header = headerContent
	wrapper.body = bodyContent
	wrapper.footer = footerContent
	wrapper.scroll = bodyScroll
	wrapper.ctrl = ctrl
	if props.OnReady != nil {
		props.OnReady(ctrl)
	}
	if props.Open {
		_ = showInternal()
	}
	return wrapper
}
