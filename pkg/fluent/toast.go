// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"math"
	"strings"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// ToastTone selects a toast severity tone. It aliases InfoBarTone so existing
// Fluent severity values (InfoBarInfo/Success/Warning/Danger) are accepted;
// ToastInformative/Success/Warning/Error are convenience aliases.
type ToastTone = InfoBarTone

const (
	ToastInformative ToastTone = InfoBarInfo
	ToastSuccess     ToastTone = InfoBarSuccess
	ToastWarning     ToastTone = InfoBarWarning
	ToastError       ToastTone = InfoBarDanger
	ToastInfo        ToastTone = InfoBarInfo
	ToastDanger      ToastTone = InfoBarDanger
)

// ToastLive selects the accessibility live-region politeness of a toast.
type ToastLive string

const (
	ToastPolite    ToastLive = "polite"
	ToastAssertive ToastLive = "assertive"
)

// ToastDismissReason identifies why a toast was removed.
type ToastDismissReason string

const (
	ToastDismissTimeout ToastDismissReason = "timeout"
	ToastDismissManual  ToastDismissReason = "manual"
	ToastDismissAction  ToastDismissReason = "action"
	ToastDismissClear   ToastDismissReason = "clear"
)

// ToastCorner selects the viewport corner where a NotificationManager stacks
// toasts.
type ToastCorner string

const (
	ToastTopLeft     ToastCorner = "top-left"
	ToastTopRight    ToastCorner = "top-right"
	ToastBottomLeft  ToastCorner = "bottom-left"
	ToastBottomRight ToastCorner = "bottom-right"
)

// ToastCornerTopLeft and friends are aliases of the Toast corner constants.
const (
	ToastCornerTopLeft     = ToastTopLeft
	ToastCornerTopRight    = ToastTopRight
	ToastCornerBottomLeft  = ToastBottomLeft
	ToastCornerBottomRight = ToastBottomRight
)

func normalizeToastCorner(c ToastCorner) ToastCorner {
	switch c {
	case ToastTopLeft, ToastBottomLeft, ToastBottomRight:
		return c
	default:
		return ToastTopRight
	}
}

// Toast describes one transient notification card shown by a
// NotificationManager. TimeoutMS 0 uses the manager default timeout, a
// negative value keeps the toast persistent, and a positive value overrides
// the timeout in milliseconds. Title/Message are rendered in Body1Strong/Body1;
// Tone selects the severity icon color; Icon overrides the tone severity glyph;
// ActionLabel adds an action button that runs OnAction and then dismisses the
// toast. HideDismiss hides the manual dismiss button. Live defaults to
// ToastAssertive for Warning/Error tones and ToastPolite otherwise. OnDismiss
// runs once whenever the toast is removed.
type Toast struct {
	ID           string
	Title        string
	Message      string
	Tone         ToastTone
	Icon         string
	ActionLabel  string
	OnAction     func()
	HideDismiss  bool
	DismissLabel string
	TimeoutMS    int
	Live         ToastLive
	OnDismiss    func()
}

// NotificationManagerProps configures k.NotificationManager/k.Toast and the
// registered "<namespace>.notificationmanager"/"<namespace>.toast" factories.
type NotificationManagerProps struct {
	Label           string
	Corner          ToastCorner
	MaxVisible      int
	TimeoutMS       int
	ShowProgress    bool
	showProgressSet bool
	PauseOnHover    bool
	pauseHoverSet   bool
	Width           float32
	DismissLabel    string
	OnShow          func(id string)
	OnDismiss       func(id string, reason ToastDismissReason)
	OnAction        func(id string)
	OnReady         func(*NotificationManagerController)
	DebugName       string
}

// ToastProps is an alias of NotificationManagerProps.
type ToastProps = NotificationManagerProps

// NotificationManagerOption configures k.NotificationManager and k.Toast.
type NotificationManagerOption interface {
	applyNotificationManager(*NotificationManagerProps)
}

// ToastOption is an alias of NotificationManagerOption.
type ToastOption = NotificationManagerOption

type notificationLabelOption string

func (o notificationLabelOption) applyNotificationManager(p *NotificationManagerProps) {
	p.Label = string(o)
}

// NotificationLabel sets the hidden manager Group name ("Notifications").
func NotificationLabel(label string) notificationLabelOption {
	return notificationLabelOption(label)
}

type notificationCornerOption ToastCorner

func (o notificationCornerOption) applyNotificationManager(p *NotificationManagerProps) {
	p.Corner = ToastCorner(o)
}

// NotificationCorner selects the stacking corner (default ToastTopRight).
func NotificationCorner(corner ToastCorner) notificationCornerOption {
	return notificationCornerOption(corner)
}

type notificationMaxVisibleOption int

func (o notificationMaxVisibleOption) applyNotificationManager(p *NotificationManagerProps) {
	p.MaxVisible = int(o)
}

// NotificationMaxVisible sets the queue/stack policy: the maximum number of
// simultaneously visible toasts (default 3; 1 is a strict FIFO queue, larger
// values stack cards from the corner inward without overlap).
func NotificationMaxVisible(n int) notificationMaxVisibleOption {
	return notificationMaxVisibleOption(n)
}

type notificationTimeoutOption int

func (o notificationTimeoutOption) applyNotificationManager(p *NotificationManagerProps) {
	p.TimeoutMS = int(o)
}

// NotificationTimeout sets the default auto-dismiss timeout in milliseconds
// (default 5000; negative keeps toasts persistent unless Toast.TimeoutMS
// overrides).
func NotificationTimeout(ms int) notificationTimeoutOption {
	return notificationTimeoutOption(ms)
}

type notificationShowProgressOption bool

func (o notificationShowProgressOption) applyNotificationManager(p *NotificationManagerProps) {
	p.ShowProgress = bool(o)
	p.showProgressSet = true
}

// NotificationShowProgress shows a progress bar for auto-dismissing toasts
// (default true). With reduced motion the progress bar is static.
func NotificationShowProgress(v bool) notificationShowProgressOption {
	return notificationShowProgressOption(v)
}

type notificationPauseOnHoverOption bool

func (o notificationPauseOnHoverOption) applyNotificationManager(p *NotificationManagerProps) {
	p.PauseOnHover = bool(o)
	p.pauseHoverSet = true
}

// NotificationPauseOnHover pauses timeout/progress while the pointer hovers a
// toast and resumes on leave (default true).
func NotificationPauseOnHover(v bool) notificationPauseOnHoverOption {
	return notificationPauseOnHoverOption(v)
}

type notificationWidthOption float32

func (o notificationWidthOption) applyNotificationManager(p *NotificationManagerProps) {
	p.Width = float32(o)
}

// NotificationWidth overrides the toast card width (default ToastMetrics.Width).
func NotificationWidth(px float32) notificationWidthOption {
	return notificationWidthOption(px)
}

type notificationDismissLabelOption string

func (o notificationDismissLabelOption) applyNotificationManager(p *NotificationManagerProps) {
	p.DismissLabel = string(o)
}

// NotificationDismissLabel sets the manual dismiss button's accessible name
// ("Dismiss notification").
func NotificationDismissLabel(label string) notificationDismissLabelOption {
	return notificationDismissLabelOption(label)
}

type notificationOnShowOption struct{ fn func(string) }

func (o notificationOnShowOption) applyNotificationManager(p *NotificationManagerProps) {
	p.OnShow = o.fn
}

// NotificationOnShow registers a callback invoked with the toast id when a
// toast becomes visible (promoted from the queue).
func NotificationOnShow(fn func(id string)) notificationOnShowOption {
	return notificationOnShowOption{fn: fn}
}

type notificationOnDismissOption struct {
	fn func(string, ToastDismissReason)
}

func (o notificationOnDismissOption) applyNotificationManager(p *NotificationManagerProps) {
	p.OnDismiss = o.fn
}

// NotificationOnDismiss registers a callback invoked with the toast id and
// dismissal reason whenever a toast is removed.
func NotificationOnDismiss(fn func(id string, reason ToastDismissReason)) notificationOnDismissOption {
	return notificationOnDismissOption{fn: fn}
}

type notificationOnActionOption struct{ fn func(string) }

func (o notificationOnActionOption) applyNotificationManager(p *NotificationManagerProps) {
	p.OnAction = o.fn
}

// NotificationOnAction registers a callback invoked when a toast action is
// activated (before the toast is dismissed with ToastDismissAction).
func NotificationOnAction(fn func(id string)) notificationOnActionOption {
	return notificationOnActionOption{fn: fn}
}

type notificationControlOption struct {
	fn func(*NotificationManagerController)
}

func (o notificationControlOption) applyNotificationManager(p *NotificationManagerProps) {
	p.OnReady = o.fn
}

// NotificationControl receives a controller for showing/dismissing toasts,
// querying queue state, animation access, manual ticking and corner control.
func NotificationControl(fn func(*NotificationManagerController)) notificationControlOption {
	return notificationControlOption{fn: fn}
}

var (
	_ NotificationManagerOption = NotificationLabel("")
	_ NotificationManagerOption = NotificationCorner(ToastTopRight)
	_ NotificationManagerOption = NotificationMaxVisible(3)
	_ NotificationManagerOption = NotificationTimeout(5000)
	_ NotificationManagerOption = NotificationShowProgress(true)
	_ NotificationManagerOption = NotificationPauseOnHover(true)
	_ NotificationManagerOption = NotificationWidth(0)
	_ NotificationManagerOption = NotificationDismissLabel("")
	_ NotificationManagerOption = NotificationOnShow(nil)
	_ NotificationManagerOption = NotificationOnDismiss(nil)
	_ NotificationManagerOption = NotificationOnAction(nil)
	_ NotificationManagerOption = NotificationControl(nil)
	_ NotificationManagerOption = debugNameOption("")
)

// NotificationManagerController exposes programmatic toast queue control.
type NotificationManagerController struct {
	showFn          func(Toast) string
	dismissFn       func(string) bool
	clearFn         func()
	activeCountFn   func() int
	queuedCountFn   func() int
	activeIDsFn     func() []string
	queuedIDsFn     func() []string
	animationFn     func(string) *wenyi.Animation
	tickFn          func(float64)
	repositionFn    func()
	cornerFn        func() ToastCorner
	setCornerFn     func(ToastCorner)
	maxVisibleFn    func() int
	activeEntriesFn func() []string
}

// Show enqueues a toast and returns its unique id (generated deterministically
// when Toast.ID is empty). Visible toasts promote immediately up to
// MaxVisible.
func (c *NotificationManagerController) Show(toast Toast) string {
	if c == nil || c.showFn == nil {
		return ""
	}
	return c.showFn(toast)
}

// Dismiss removes the active or queued toast with id and returns whether it
// existed. Active dismissal promotes the next queued toast.
func (c *NotificationManagerController) Dismiss(id string) bool {
	if c == nil || c.dismissFn == nil {
		return false
	}
	return c.dismissFn(id)
}

// Clear removes every active and queued toast.
func (c *NotificationManagerController) Clear() {
	if c != nil && c.clearFn != nil {
		c.clearFn()
	}
}

// ActiveCount returns the number of currently visible toast cards.
func (c *NotificationManagerController) ActiveCount() int {
	if c == nil || c.activeCountFn == nil {
		return 0
	}
	return c.activeCountFn()
}

// QueuedCount returns the number of toasts waiting for a visible slot.
func (c *NotificationManagerController) QueuedCount() int {
	if c == nil || c.queuedCountFn == nil {
		return 0
	}
	return c.queuedCountFn()
}

// ActiveIDs returns visible toast ids in display order.
func (c *NotificationManagerController) ActiveIDs() []string {
	if c == nil || c.activeIDsFn == nil {
		return nil
	}
	return c.activeIDsFn()
}

// QueuedIDs returns queued toast ids in FIFO order.
func (c *NotificationManagerController) QueuedIDs() []string {
	if c == nil || c.queuedIDsFn == nil {
		return nil
	}
	return c.queuedIDsFn()
}

// Animation returns the native timeout/progress animation for an active toast,
// or nil when the toast has no timeout or the animation is unavailable.
func (c *NotificationManagerController) Animation(id string) *wenyi.Animation {
	if c == nil || c.animationFn == nil {
		return nil
	}
	return c.animationFn(id)
}

// Tick advances manual fallback timeouts by seconds for toasts whose native
// timeout animation could not be created (for example when Show runs inside a
// component callback in a headless test that does not pump runtime tasks).
// Animated toasts are driven by App.Frame/Window.Run instead.
func (c *NotificationManagerController) Tick(seconds float64) {
	if c != nil && c.tickFn != nil {
		c.tickFn(seconds)
	}
}

// Reposition recomputes active toast positions for the current viewport.
func (c *NotificationManagerController) Reposition() {
	if c != nil && c.repositionFn != nil {
		c.repositionFn()
	}
}

// Corner returns the active stacking corner.
func (c *NotificationManagerController) Corner() ToastCorner {
	if c == nil || c.cornerFn == nil {
		return ToastTopRight
	}
	return c.cornerFn()
}

// SetCorner changes the stacking corner and repositions active toasts.
func (c *NotificationManagerController) SetCorner(corner ToastCorner) {
	if c != nil && c.setCornerFn != nil {
		c.setCornerFn(corner)
	}
}

// MaxVisible returns the queue/stack visibility limit.
func (c *NotificationManagerController) MaxVisible() int {
	if c == nil || c.maxVisibleFn == nil {
		return 0
	}
	return c.maxVisibleFn()
}

// NotificationManager is a Fluent toast/notification host wrapper. Element
// returns the hidden component root placeholder; toast cards are mounted under
// the scene root using the documented public absolute-layout fallback.
type NotificationManager struct {
	el   *wenyi.Element
	ctrl *NotificationManagerController
}

// ToastManager is an alias of NotificationManager.
type ToastManager = NotificationManager

// Element returns the hidden component placeholder root.
func (m *NotificationManager) Element() *wenyi.Element {
	if m == nil {
		return nil
	}
	return m.el
}

// Show enqueues a toast and returns its id.
func (m *NotificationManager) Show(toast Toast) string {
	if m == nil || m.ctrl == nil {
		return ""
	}
	return m.ctrl.Show(toast)
}

// Dismiss removes the toast with id.
func (m *NotificationManager) Dismiss(id string) bool {
	if m == nil || m.ctrl == nil {
		return false
	}
	return m.ctrl.Dismiss(id)
}

// Clear removes all active and queued toasts.
func (m *NotificationManager) Clear() {
	if m != nil && m.ctrl != nil {
		m.ctrl.Clear()
	}
}

// ActiveCount returns the number of visible toast cards.
func (m *NotificationManager) ActiveCount() int {
	if m == nil || m.ctrl == nil {
		return 0
	}
	return m.ctrl.ActiveCount()
}

// QueuedCount returns the number of queued toasts.
func (m *NotificationManager) QueuedCount() int {
	if m == nil || m.ctrl == nil {
		return 0
	}
	return m.ctrl.QueuedCount()
}

// TotalCount returns active plus queued toast count.
func (m *NotificationManager) TotalCount() int {
	if m == nil || m.ctrl == nil {
		return 0
	}
	return m.ctrl.ActiveCount() + m.ctrl.QueuedCount()
}

// ActiveIDs returns visible toast ids in display order.
func (m *NotificationManager) ActiveIDs() []string {
	if m == nil || m.ctrl == nil {
		return nil
	}
	return m.ctrl.ActiveIDs()
}

// QueuedIDs returns queued toast ids in FIFO order.
func (m *NotificationManager) QueuedIDs() []string {
	if m == nil || m.ctrl == nil {
		return nil
	}
	return m.ctrl.QueuedIDs()
}

// Animation returns the native timeout/progress animation for an active toast.
func (m *NotificationManager) Animation(id string) *wenyi.Animation {
	if m == nil || m.ctrl == nil {
		return nil
	}
	return m.ctrl.Animation(id)
}

// Tick advances manual fallback timeouts by seconds.
func (m *NotificationManager) Tick(seconds float64) {
	if m != nil && m.ctrl != nil {
		m.ctrl.Tick(seconds)
	}
}

// Reposition recomputes active toast positions for the current viewport.
func (m *NotificationManager) Reposition() {
	if m != nil && m.ctrl != nil {
		m.ctrl.Reposition()
	}
}

// Corner returns the stacking corner.
func (m *NotificationManager) Corner() ToastCorner {
	if m == nil || m.ctrl == nil {
		return ToastTopRight
	}
	return m.ctrl.Corner()
}

// SetCorner changes the stacking corner and repositions active toasts.
func (m *NotificationManager) SetCorner(corner ToastCorner) {
	if m != nil && m.ctrl != nil {
		m.ctrl.SetCorner(corner)
	}
}

type toastEntry struct {
	id             string
	toast          Toast
	layout         toastCardLayout
	card           *wenyi.Element
	cardBase       wenyi.Style
	content        *wenyi.Element
	iconEl         *wenyi.Element
	bodyScroll     *wenyi.Element
	texts          *wenyi.Element
	titleEl        *wenyi.Element
	messageEl      *wenyi.Element
	actionEl       *wenyi.Element
	dismissEl      *wenyi.Element
	scrollable     bool
	width          float32
	height         float32
	showProgress   bool
	animation      *wenyi.Animation
	animSub        *wenyi.Subscription
	timerTarget    *wenyi.Element
	progressFill   *wenyi.Element
	progressDriver *wenyi.Element
	hovered        bool
	done           bool
	active         bool
	manual         bool
	remainingMS    float64
	timeoutMS      int
}

type toastCardLayout struct {
	width          float32
	height         float32
	actionWidth    float32
	textWidth      float32
	contentHeight  float32
	hasAction      bool
	hasDismiss     bool
	hasProgress    bool
	hasText        bool
	iconSize       float32
	progressHeight float32
	actionHeight   float32
	scrollable     bool
	viewportH      float32
}

func estimateToastLines(text string, fontSize, maxWidth float32) int {
	if text == "" {
		return 0
	}
	if maxWidth <= 0 {
		return strings.Count(text, "\n") + 1
	}
	lines := 0
	for _, part := range strings.Split(text, "\n") {
		if part == "" {
			lines++
			continue
		}
		w := estimateTextWidth(part, fontSize)
		n := int(math.Ceil(float64(w / maxWidth)))
		if n < 1 {
			n = 1
		}
		lines += n
	}
	if lines < 1 {
		lines = 1
	}
	return lines
}

func measureToastCard(k *Kit, app *wenyi.App, metrics ToastMetrics, fonts *runtimeFonts, toast Toast, width float32, timeoutMS int, showProgress bool) toastCardLayout {
	p := k.design.Palette
	borderW := metrics.BorderWidth
	innerW := width - 2*(borderW+metrics.Padding)
	if innerW < 40 {
		innerW = 40
	}
	measureRendered := func(text string, ts wenyi.TextStyle, maxW float32, fallbackSize, fallbackLine float32) float32 {
		if text == "" {
			return 0
		}
		if app != nil {
			if m, err := app.MeasureText(text, ts, maxW, wenyi.WrapWord); err == nil && m.Height > 0 {
				return m.Height
			}
		}
		lines := estimateToastLines(text, fallbackSize, maxW)
		return float32(lines) * fallbackLine
	}
	measureWidth := func(text string, ts wenyi.TextStyle, fallbackSize float32) float32 {
		if text == "" {
			return 0
		}
		if app != nil {
			if m, err := app.MeasureText(text, ts, 0, wenyi.WrapNone); err == nil && m.Width > 0 {
				return m.Width
			}
		}
		return estimateTextWidth(text, fallbackSize)
	}
	iconSize := metrics.IconSize
	hasAction := toast.ActionLabel != ""
	hasDismiss := !toast.HideDismiss
	hasText := toast.Title != "" || toast.Message != ""
	actionH := metrics.ActionHeight
	actionW := float32(0)
	if hasAction {
		small := k.design.ButtonRecipe(ButtonSubtle, SizeSmall)
		actionH = small.Height
		if metrics.ActionHeight > actionH {
			actionH = metrics.ActionHeight
		}
		actionTS := roleStyle(small.Role, p.Foreground1, fonts)
		labelW := measureWidth(toast.ActionLabel, actionTS, Typography(small.Role).FontSize)
		padH := metrics.ActionPaddingH
		if recipePad := small.PaddingLeft + small.PaddingRight; recipePad > 2*padH {
			padH = recipePad * 0.5
		}
		actionW = 2*padH + labelW + 2*small.BorderWidth
		if actionW < small.MinWidth {
			actionW = small.MinWidth
		}
		if actionW < actionH {
			actionW = actionH
		}
	}
	dismissSize := metrics.DismissSize
	gap := metrics.Gap
	used := iconSize
	if hasAction {
		used += gap + actionW
	}
	if hasDismiss {
		used += gap + dismissSize
	}
	if hasText {
		used += gap
	}
	textW := innerW - used
	if textW < 40 {
		textW = 40
	}
	titleSpec := Typography(Body1Strong)
	msgSpec := Typography(Body1)
	titleH := measureRendered(toast.Title, roleStyle(Body1Strong, p.Foreground1, fonts), textW, titleSpec.FontSize, titleSpec.LineHeight)
	msgH := measureRendered(toast.Message, roleStyle(Body1, p.Foreground2, fonts), textW, msgSpec.FontSize, msgSpec.LineHeight)
	textH := float32(0)
	if titleH > 0 {
		textH += titleH
	}
	if msgH > 0 {
		if titleH > 0 {
			textH += 2
		}
		textH += msgH
	}
	contentH := iconSize
	if textH > contentH {
		contentH = textH
	}
	if hasAction && actionH > contentH {
		contentH = actionH
	}
	if hasDismiss && dismissSize > contentH {
		contentH = dismissSize
	}
	hasProgress := showProgress && timeoutMS > 0
	progressH := float32(0)
	if hasProgress {
		progressH = metrics.ProgressHeight
	}
	height := 2*borderW + 2*metrics.Padding + contentH + progressH
	return toastCardLayout{
		width:          width,
		height:         height,
		actionWidth:    actionW,
		textWidth:      textW,
		contentHeight:  contentH,
		hasAction:      hasAction,
		hasDismiss:     hasDismiss,
		hasProgress:    hasProgress,
		hasText:        hasText,
		iconSize:       iconSize,
		progressHeight: progressH,
		actionHeight:   actionH,
	}
}

// NotificationManager builds a Fluent toast/notification host that mounts
// transient cards under the scene root at the configured corner using the
// documented public absolute-layout fallback. Cards support severity tones,
// title/message, custom or tone icons, an action button, dismiss button,
// timeout with progress animation, FIFO queue/stack policy, hover pause,
// Status (polite) / Alert (assertive) live-region roles, and compact density.
func (k *Kit) NotificationManager(parent *wenyi.Element, opts ...NotificationManagerOption) *NotificationManager {
	props := NotificationManagerProps{Label: "Notifications", Corner: ToastTopRight, MaxVisible: 3, TimeoutMS: 5000, ShowProgress: true, PauseOnHover: true, DismissLabel: "Dismiss notification"}
	for _, opt := range opts {
		if opt != nil {
			opt.applyNotificationManager(&props)
		}
	}
	return k.buildNotificationManager(parent, props, "notificationmanager", "Notifications")
}

// Toast is an alias of NotificationManager with the "toast" component debug
// name and registry factory.
func (k *Kit) Toast(parent *wenyi.Element, opts ...NotificationManagerOption) *NotificationManager {
	props := NotificationManagerProps{Label: "Notifications", Corner: ToastTopRight, MaxVisible: 3, TimeoutMS: 5000, ShowProgress: true, PauseOnHover: true, DismissLabel: "Dismiss notification"}
	for _, opt := range opts {
		if opt != nil {
			opt.applyNotificationManager(&props)
		}
	}
	return k.buildNotificationManager(parent, props, "toast", "Notifications")
}

func (k *Kit) buildNotificationManager(parent *wenyi.Element, props NotificationManagerProps, component, defaultLabel string) *NotificationManager {
	p := k.design.Palette
	debugRoot := componentDebugName(k, component, props.DebugName)
	metrics := k.design.Metrics.Toast
	if metrics.Width <= 0 {
		metrics.Width = 360
	}
	if metrics.Padding < 0 {
		metrics.Padding = 0
	}
	if metrics.Gap < 0 {
		metrics.Gap = 0
	}
	if metrics.BorderWidth < 0 {
		metrics.BorderWidth = 0
	}
	if metrics.IconSize <= 0 {
		metrics.IconSize = 20
	}
	if metrics.DismissSize <= 0 {
		metrics.DismissSize = 28
	}
	if metrics.ActionHeight <= 0 {
		metrics.ActionHeight = 24
	}
	if metrics.ProgressHeight <= 0 {
		metrics.ProgressHeight = 3
	}
	if metrics.Spacing < 0 {
		metrics.Spacing = 0
	}
	if metrics.Margin < 0 {
		metrics.Margin = 0
	}
	label := props.Label
	if label == "" {
		label = defaultLabel
	}
	corner := normalizeToastCorner(props.Corner)
	maxVisible := props.MaxVisible
	if maxVisible <= 0 {
		maxVisible = 3
	}
	defaultTimeout := props.TimeoutMS
	if defaultTimeout == 0 {
		defaultTimeout = 5000
	}
	showProgress := props.ShowProgress
	pauseOnHover := props.PauseOnHover
	cardWidth := props.Width
	if cardWidth <= 0 {
		cardWidth = metrics.Width
	}
	dismissLabel := props.DismissLabel
	if dismissLabel == "" {
		dismissLabel = "Dismiss notification"
	}
	reducedMotion := k.design.Appearance.ReducedMotion
	fonts := k.fontsFor(parent)

	root := wenyi.NewContainer(parent, wenyi.NewStyle().Display(wenyi.DisplayNone))
	setElementDebugName(root, debugRoot)
	_ = root.SetA11y(wenyi.A11yRoleGroup, label, "")
	_ = root.SetMany(map[wenyi.Property]wenyi.Value{
		wenyi.PropA11yFlags: wenyi.UintValue(uint64(wenyi.A11yFlagHidden)),
	})
	manager := &NotificationManager{el: root}
	if root == nil || !root.Valid() || root.Err() != nil {
		manager.ctrl = &NotificationManagerController{
			showFn:        func(Toast) string { return "" },
			dismissFn:     func(string) bool { return false },
			clearFn:       func() {},
			activeCountFn: func() int { return 0 },
			queuedCountFn: func() int { return 0 },
			activeIDsFn:   func() []string { return nil },
			queuedIDsFn:   func() []string { return nil },
			animationFn:   func(string) *wenyi.Animation { return nil },
			tickFn:        func(float64) {},
			repositionFn:  func() {},
			cornerFn:      func() ToastCorner { return ToastTopRight },
			setCornerFn:   func(ToastCorner) {},
			maxVisibleFn:  func() int { return 0 },
		}
		return manager
	}

	var (
		rootEl       *wenyi.Element
		layoutSubs   []*wenyi.Subscription
		active       []*toastEntry
		queue        []*toastEntry
		nextID       = 1
		staleCards   []*wenyi.Element
		staleAnims   []*wenyi.Animation
		staleSubs    []*wenyi.Subscription
		cleanupStale func()
		layoutActive func()
		promote      func()
		dismissEntry func(*toastEntry, ToastDismissReason, bool)
		showToast    func(Toast) string
		dismissToast func(string) bool
		clearToasts  func()
		startTimer   func(*toastEntry, int)
		entryTimeout func(Toast) int
		findEntry    func(string) *toastEntry
		buildCard    func(*toastEntry, toastCardLayout, int) *wenyi.Element
		showCardTree func(*toastEntry)
		reposition   func()
	)

	entryTimeout = func(toast Toast) int {
		if toast.TimeoutMS < 0 {
			return 0
		}
		if toast.TimeoutMS > 0 {
			return toast.TimeoutMS
		}
		if defaultTimeout > 0 {
			return defaultTimeout
		}
		return 0
	}

	findEntry = func(id string) *toastEntry {
		for _, e := range active {
			if e != nil && e.id == id {
				return e
			}
		}
		for _, e := range queue {
			if e != nil && e.id == id {
				return e
			}
		}
		return nil
	}

	cleanupStale = func() {
		if len(staleCards) > 0 {
			kept := staleCards[:0]
			for _, card := range staleCards {
				if card == nil || !card.Valid() {
					continue
				}
				if err := card.Destroy(); err != nil {
					hideElementTree(card)
					kept = append(kept, card)
				}
			}
			staleCards = kept
		}
		if len(staleAnims) > 0 {
			kept := staleAnims[:0]
			for _, anim := range staleAnims {
				if anim == nil || !anim.Valid() {
					continue
				}
				if err := anim.Close(); err != nil {
					kept = append(kept, anim)
				}
			}
			staleAnims = kept
		}
		if len(staleSubs) > 0 {
			for _, sub := range staleSubs {
				if sub != nil {
					_ = sub.Close()
				}
			}
			staleSubs = staleSubs[:0]
		}
	}

	buildCard = func(entry *toastEntry, layout toastCardLayout, timeoutMS int) *wenyi.Element {
		if rootEl == nil || !rootEl.Valid() {
			rootEl = findSceneRoot(root)
		}
		cardParent := rootEl
		if cardParent == nil || !cardParent.Valid() {
			cardParent = root
		}
		toast := entry.toast
		debugCard := debugRoot + ".toast[" + entry.id + "]"
		base := wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			AlignItems(wenyi.AlignStretch).
			Absolute().
			Left(0).Top(0).
			Width(layout.width).
			Height(layout.height).
			Background(p.Background1).
			BorderWidth(metrics.BorderWidth).
			BorderColor(p.Stroke2).
			Radius(metrics.Radius).
			ZIndex(dropdownZIndex).
			FlexShrink(0)
		base = p.applyShadow(base, metrics.Elevation)
		card := wenyi.NewColumn(cardParent, base)
		setElementDebugName(card, debugCard)
		entry.cardBase = base
		entry.layout = layout

		look := infoBarTone(p, toast.Tone)
		live := toast.Live
		if live == "" {
			if toast.Tone == InfoBarDanger || toast.Tone == InfoBarWarning {
				live = ToastAssertive
			} else {
				live = ToastPolite
			}
		}
		role := wenyi.A11yRoleStatus
		if live == ToastAssertive {
			role = wenyi.A11yRoleAlert
		}
		name := toast.Title
		if name == "" {
			name = toast.Message
		}
		desc := ""
		if toast.Title != "" {
			desc = toast.Message
		}
		_ = card.SetA11y(role, name, desc)

		contentH := layout.contentHeight + 2*metrics.Padding
		if layout.scrollable {
			contentH = layout.height - 2*metrics.BorderWidth - layout.progressHeight
			if contentH < 0 {
				contentH = 0
			}
		}
		content := wenyi.NewRow(card, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyStart).
			WidthPercent(100).
			Height(contentH).
			PaddingTRBL(metrics.Padding, metrics.Padding, metrics.Padding, metrics.Padding).
			Gap(metrics.Gap).
			FlexShrink(0))
		setElementDebugName(content, debugCard+".content")
		entry.content = content

		iconName := toast.Icon
		if iconName == "" {
			iconName = look.fallback
		}
		entry.iconEl = k.newIconElement(content, iconName, IconVariantRegular, layout.iconSize, layout.iconSize, look.iconColor,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0), fonts, debugCard+".icon").Element()

		if layout.hasText {
			textsParent := content
			if layout.scrollable {
				scrollH := contentH - 2*metrics.Padding
				if scrollH < 1 {
					scrollH = 1
				}
				scroll := wenyi.NewScrollArea(content, scrollH, true, wenyi.NewStyle().
					Display(wenyi.DisplayBlock).
					Width(layout.textWidth).
					Height(scrollH).
					FlexShrink(1))
				setElementDebugName(scroll, debugCard+".body-scroll")
				_ = applyScrollbarStyle(scroll, k.scrollbarSpec(), true)
				entry.bodyScroll = scroll
				textsParent = scroll
			}
			textsStyle := wenyi.NewStyle().
				Display(wenyi.DisplayColumn).
				AlignItems(wenyi.AlignStart).
				JustifyContent(wenyi.JustifyCenter).
				Gap(2).
				FlexGrow(1).
				FlexShrink(1)
			if layout.scrollable {
				textsStyle = wenyi.NewStyle().
					Display(wenyi.DisplayColumn).
					AlignItems(wenyi.AlignStart).
					JustifyContent(wenyi.JustifyStart).
					Gap(2).
					Width(layout.textWidth).
					FlexShrink(0)
			}
			texts := wenyi.NewColumn(textsParent, textsStyle)
			setElementDebugName(texts, debugCard+".texts")
			entry.texts = texts
			entry.scrollable = layout.scrollable
			if toast.Title != "" {
				title := wenyi.NewText(texts, toast.Title,
					wenyi.NewStyle().Display(wenyi.DisplayBlock).Width(layout.textWidth).FlexShrink(0),
					roleStyle(Body1Strong, p.Foreground1, fonts))
				setElementDebugName(title, debugCard+".title")
				entry.titleEl = title
			}
			if toast.Message != "" {
				message := wenyi.NewText(texts, toast.Message,
					wenyi.NewStyle().Display(wenyi.DisplayBlock).Width(layout.textWidth).FlexShrink(0),
					roleStyle(Body1, p.Foreground2, fonts))
				setElementDebugName(message, debugCard+".message")
				entry.messageEl = message
			}
		}

		if layout.hasAction {
			actionHeight := layout.actionHeight
			if actionHeight <= 0 {
				actionHeight = metrics.ActionHeight
			}
			action := k.Button(content, toast.ActionLabel, ButtonSubtle, SizeSmall,
				Width(layout.actionWidth), Height(actionHeight),
				DebugName(debugCard+".action"),
				OnClick(func(*wenyi.Element) {
					if entry.done {
						return
					}
					if toast.OnAction != nil {
						toast.OnAction()
					}
					if props.OnAction != nil {
						props.OnAction(entry.id)
					}
					if !entry.done {
						dismissEntry(entry, ToastDismissAction, true)
					}
				}))
			if name := toast.ActionLabel; name != "" {
				_ = action.SetA11y(wenyi.A11yRoleButton, name, "")
			}
			entry.actionEl = action
		}

		if layout.hasDismiss {
			dismiss := k.IconButton(content, IconDismiss, ButtonSubtle, SizeSmall,
				Width(metrics.DismissSize), Height(metrics.DismissSize),
				DebugName(debugCard+".dismiss"),
				OnClick(func(*wenyi.Element) {
					if entry.done {
						return
					}
					dismissEntry(entry, ToastDismissManual, true)
				}))
			dl := toast.DismissLabel
			if dl == "" {
				dl = dismissLabel
			}
			_ = dismiss.SetA11y(wenyi.A11yRoleButton, dl, "")
			entry.dismissEl = dismiss
		}

		if layout.hasProgress {
			track := wenyi.NewRow(card, wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignStretch).
				WidthPercent(100).
				Height(layout.progressHeight).
				Background(p.Stroke3).
				FlexShrink(0))
			setElementDebugName(track, debugCard+".progress")
			fillStyle := func(pct float32) wenyi.Style {
				if pct < 0 {
					pct = 0
				}
				if pct > 100 {
					pct = 100
				}
				return wenyi.NewStyle().
					Display(wenyi.DisplayBlock).
					WidthPercent(pct).
					Height(layout.progressHeight).
					Background(p.CompoundBrandBackground)
			}
			fill := wenyi.NewContainer(track, fillStyle(100))
			setElementDebugName(fill, debugCard+".progress.fill")
			entry.progressFill = fill
			if reducedMotion {
				timer := wenyi.NewContainer(card, wenyi.NewStyle().
					Display(wenyi.DisplayBlock).Width(0).Height(0))
				setElementDebugName(timer, debugCard+".timer")
				_ = timer.SetVisible(false)
				entry.timerTarget = timer
			} else {
				// Native ProgressBar supplies the animatable 0..1 progress
				// property; its value-change events drive the visible fill's
				// geometric width depletion.
				driver := wenyi.NewProgressBar(card, 1.0, false, wenyi.NewStyle().
					Display(wenyi.DisplayNone).Width(0).Height(0))
				setElementDebugName(driver, debugCard+".progress.driver")
				entry.progressDriver = driver
				entry.timerTarget = driver
				_, _ = driver.OnValueChange(func(v float64) {
					if entry.progressFill != nil && entry.progressFill.Valid() {
						_ = entry.progressFill.SetStyle(fillStyle(float32(clamp01(v) * 100)))
					}
				})
			}
		} else if timeoutMS > 0 {
			timer := wenyi.NewContainer(card, wenyi.NewStyle().
				Display(wenyi.DisplayBlock).Width(0).Height(0))
			setElementDebugName(timer, debugCard+".timer")
			_ = timer.SetVisible(false)
			entry.timerTarget = timer
		}

		_, _ = card.OnHoverChange(func(v bool) {
			entry.hovered = v
			if !pauseOnHover || entry.done {
				return
			}
			if entry.animation != nil {
				if v {
					_ = entry.animation.Pause()
				} else {
					_ = entry.animation.Play()
				}
			}
		})
		return card
	}

	startTimer = func(entry *toastEntry, timeoutMS int) {
		if entry == nil || entry.done || timeoutMS <= 0 {
			return
		}
		entry.timeoutMS = timeoutMS
		target := entry.timerTarget
		app := root.App()
		if app == nil || target == nil || !target.Valid() {
			entry.manual = true
			entry.remainingMS = float64(timeoutMS)
			return
		}
		var desc wenyi.AnimationDesc
		if entry.progressDriver != nil {
			desc = wenyi.AnimationDesc{
				Target: entry.progressDriver,
				Keys: []wenyi.AnimationKey{
					{Prop: wenyi.PropProgress, Easing: wenyi.EasingLinear, Time: 0, Value: wenyi.FloatValue(1)},
					{Prop: wenyi.PropProgress, Easing: wenyi.EasingLinear, Time: 1, Value: wenyi.FloatValue(0)},
				},
				DurationMS:     uint32(timeoutMS),
				IterationCount: 1,
				Direction:      wenyi.AnimationDirectionNormal,
				FillMode:       wenyi.AnimationFillForwards,
			}
		} else {
			end := float32(1)
			desc = wenyi.AnimationDesc{
				Target: target,
				Keys: []wenyi.AnimationKey{
					{Prop: wenyi.PropOpacity, Easing: wenyi.EasingLinear, Time: 0, Value: wenyi.FloatValue(1)},
					{Prop: wenyi.PropOpacity, Easing: wenyi.EasingLinear, Time: 1, Value: wenyi.FloatValue(float64(end))},
				},
				DurationMS:     uint32(timeoutMS),
				IterationCount: 1,
				Direction:      wenyi.AnimationDirectionNormal,
				FillMode:       wenyi.AnimationFillNone,
			}
		}
		anim, err := app.NewAnimation(desc)
		if err != nil || anim == nil {
			entry.manual = true
			entry.remainingMS = float64(timeoutMS)
			if rt := app.Runtime(); rt != nil && rt.Tasks() != nil {
				_, _ = rt.Tasks().Post(func() {
					if entry.done || entry.animation != nil || entry.card == nil || !entry.card.Valid() {
						return
					}
					startTimer(entry, timeoutMS)
				})
			}
			return
		}
		entry.animation = anim
		entry.manual = false
		entry.remainingMS = 0
		sub, _ := target.OnAnimationCompleted(func(handle uint64) {
			if entry.done || entry.animation == nil || handle != entry.animation.Handle() {
				return
			}
			dismissEntry(entry, ToastDismissTimeout, true)
		})
		entry.animSub = sub
		if entry.active && !(entry.hovered && pauseOnHover) {
			if err := anim.Play(); err != nil {
				entry.animation = nil
				staleAnims = append(staleAnims, anim)
				if sub != nil {
					staleSubs = append(staleSubs, sub)
					entry.animSub = nil
				}
				entry.manual = true
				entry.remainingMS = float64(timeoutMS)
				return
			}
		}
	}

	showCardTree = func(entry *toastEntry) {
		if entry == nil || entry.card == nil || !entry.card.Valid() {
			return
		}
		var walk func(el *wenyi.Element)
		walk = func(el *wenyi.Element) {
			if el == nil || !el.Valid() {
				return
			}
			_ = el.SetVisible(true)
			children, err := el.Children()
			if err != nil {
				return
			}
			for _, child := range children {
				walk(child)
			}
		}
		walk(entry.card)
		if entry.timerTarget != nil && entry.timerTarget.Valid() && entry.timerTarget != entry.progressFill {
			_ = entry.timerTarget.SetVisible(false)
		}
	}

	computeToastLayout := func(entry *toastEntry, vw, vh float32) toastCardLayout {
		w := cardWidth
		availW := vw - 2*metrics.Margin
		if availW > 0 && w > availW {
			w = availW
		}
		layout := measureToastCard(k, root.App(), metrics, fonts, entry.toast, w, entry.timeoutMS, entry.showProgress)
		maxCardH := vh - 2*metrics.Margin
		if maxCardH < 1 {
			maxCardH = 1
		}
		if layout.height > maxCardH {
			layout.height = maxCardH
			layout.scrollable = true
			layout.viewportH = maxCardH - 2*metrics.BorderWidth - layout.progressHeight - 2*metrics.Padding
			if layout.viewportH < 0 {
				layout.viewportH = 0
			}
		}
		return layout
	}
	applyToastLayout := func(entry *toastEntry, layout toastCardLayout) {
		if entry == nil {
			return
		}
		entry.layout = layout
		entry.width = layout.width
		entry.height = layout.height
		if entry.card == nil || !entry.card.Valid() {
			return
		}
		entry.cardBase = entry.cardBase.Width(layout.width).Height(layout.height)
		contentH := layout.contentHeight + 2*metrics.Padding
		if layout.scrollable {
			contentH = layout.height - 2*metrics.BorderWidth - layout.progressHeight
			if contentH < 0 {
				contentH = 0
			}
		}
		if entry.content != nil && entry.content.Valid() {
			_ = entry.content.SetStyle(wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyStart).
				WidthPercent(100).
				Height(contentH).
				PaddingTRBL(metrics.Padding, metrics.Padding, metrics.Padding, metrics.Padding).
				Gap(metrics.Gap).
				FlexShrink(0))
		}
		innerH := contentH - 2*metrics.Padding
		if innerH < 1 {
			innerH = 1
		}
		if entry.texts != nil && layout.scrollable != entry.scrollable {
			if layout.scrollable {
				if entry.bodyScroll == nil || !entry.bodyScroll.Valid() {
					scroll := wenyi.NewScrollArea(entry.content, innerH, true, wenyi.NewStyle().
						Display(wenyi.DisplayBlock).
						Width(layout.textWidth).
						Height(innerH).
						FlexShrink(1))
					setElementDebugName(scroll, debugRoot+".toast["+entry.id+"].body-scroll")
					_ = applyScrollbarStyle(scroll, k.scrollbarSpec(), true)
					entry.bodyScroll = scroll
				}
				if entry.bodyScroll != nil && entry.bodyScroll.Valid() {
					_ = entry.bodyScroll.Add(entry.texts)
				}
				for _, child := range []*wenyi.Element{entry.iconEl, entry.bodyScroll, entry.actionEl, entry.dismissEl} {
					if child != nil && child.Valid() {
						_ = entry.content.Add(child)
					}
				}
			} else {
				if entry.content != nil && entry.content.Valid() {
					_ = entry.content.Add(entry.texts)
				}
				for _, child := range []*wenyi.Element{entry.iconEl, entry.texts, entry.actionEl, entry.dismissEl} {
					if child != nil && child.Valid() {
						_ = entry.content.Add(child)
					}
				}
			}
			entry.scrollable = layout.scrollable
		}
		if layout.scrollable {
			if entry.bodyScroll != nil && entry.bodyScroll.Valid() {
				_ = entry.bodyScroll.SetStyle(wenyi.NewStyle().
					Display(wenyi.DisplayBlock).
					Width(layout.textWidth).
					Height(innerH).
					FlexShrink(1))
				_ = entry.bodyScroll.SetVisible(true)
			}
			if entry.texts != nil && entry.texts.Valid() {
				_ = entry.texts.SetStyle(wenyi.NewStyle().
					Display(wenyi.DisplayColumn).
					AlignItems(wenyi.AlignStart).
					JustifyContent(wenyi.JustifyStart).
					Gap(2).
					Width(layout.textWidth).
					FlexShrink(0))
			}
		} else {
			if entry.bodyScroll != nil && entry.bodyScroll.Valid() {
				_ = entry.bodyScroll.SetVisible(false)
				_ = entry.bodyScroll.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayNone))
			}
			if entry.texts != nil && entry.texts.Valid() {
				_ = entry.texts.SetStyle(wenyi.NewStyle().
					Display(wenyi.DisplayColumn).
					AlignItems(wenyi.AlignStart).
					JustifyContent(wenyi.JustifyCenter).
					Gap(2).
					FlexGrow(1).
					FlexShrink(1))
			}
		}
		textStyle := wenyi.NewStyle().Display(wenyi.DisplayBlock).Width(layout.textWidth).FlexShrink(0)
		if entry.titleEl != nil && entry.titleEl.Valid() {
			_ = entry.titleEl.SetStyle(textStyle)
		}
		if entry.messageEl != nil && entry.messageEl.Valid() {
			_ = entry.messageEl.SetStyle(textStyle)
		}
	}

	layoutActive = func() {
		if rootEl == nil || !rootEl.Valid() {
			rootEl = findSceneRoot(root)
		}
		if rootEl == nil || !rootEl.Valid() {
			return
		}
		viewport, err := rootEl.Layout()
		vw, vh := float32(0), float32(0)
		if err == nil {
			vw, vh = viewport.W, viewport.H
		}
		if vw <= 0 {
			vw = cardWidth + 2*metrics.Margin
		}
		if vh <= 0 {
			vh = 400
		}
		for _, e := range active {
			if e == nil || e.card == nil || !e.card.Valid() {
				continue
			}
			next := computeToastLayout(e, vw, vh)
			if next != e.layout {
				applyToastLayout(e, next)
			}
		}
		total := float32(0)
		for i, e := range active {
			if e == nil {
				continue
			}
			if i > 0 {
				total += metrics.Spacing
			}
			total += e.height
		}
		yStart := metrics.Margin
		if corner == ToastBottomLeft || corner == ToastBottomRight {
			yStart = vh - metrics.Margin - total
			if yStart < metrics.Margin {
				yStart = metrics.Margin
			}
		}
		cursorY := yStart
		for _, e := range active {
			if e == nil {
				continue
			}
			x := metrics.Margin
			if corner == ToastTopRight || corner == ToastBottomRight {
				x = vw - metrics.Margin - e.width
				if x < metrics.Margin {
					x = metrics.Margin
				}
			}
			if e.card != nil && e.card.Valid() {
				_ = e.card.SetStyle(e.cardBase.Left(x - viewport.X).Top(cursorY - viewport.Y))
				_ = e.card.SetVisible(true)
			}
			cursorY += e.height + metrics.Spacing
		}
	}

	dismissEntry = func(entry *toastEntry, reason ToastDismissReason, fromCallback bool) {
		if entry == nil || entry.done {
			return
		}
		entry.done = true
		entry.active = false
		found := false
		for i, e := range active {
			if e == entry {
				active = append(active[:i], active[i+1:]...)
				found = true
				break
			}
		}
		if !found {
			for i, e := range queue {
				if e == entry {
					queue = append(queue[:i], queue[i+1:]...)
					break
				}
			}
		}
		if entry.animSub != nil {
			staleSubs = append(staleSubs, entry.animSub)
			entry.animSub = nil
		}
		if entry.animation != nil {
			staleAnims = append(staleAnims, entry.animation)
			entry.animation = nil
		}
		if entry.card != nil && entry.card.Valid() {
			hideElementTree(entry.card)
			staleCards = append(staleCards, entry.card)
			entry.card = nil
		}
		if entry.toast.OnDismiss != nil {
			entry.toast.OnDismiss()
		}
		if props.OnDismiss != nil {
			props.OnDismiss(entry.id, reason)
		}
		promote()
		layoutActive()
		_ = fromCallback
	}

	promote = func() {
		if rootEl == nil || !rootEl.Valid() {
			rootEl = findSceneRoot(root)
		}
		if rootEl == nil || !rootEl.Valid() {
			return
		}
		viewport, err := rootEl.Layout()
		vw, vh := float32(0), float32(0)
		if err == nil {
			vw, vh = viewport.W, viewport.H
		}
		if vw <= 0 {
			vw = cardWidth + 2*metrics.Margin
		}
		if vh <= 0 {
			vh = 400
		}
		for _, e := range active {
			if e == nil || e.card == nil || !e.card.Valid() {
				continue
			}
			next := computeToastLayout(e, vw, vh)
			if next != e.layout {
				applyToastLayout(e, next)
			}
		}
		for len(queue) > 0 && len(active) < maxVisible {
			entry := queue[0]
			if entry == nil {
				queue = queue[1:]
				continue
			}
			next := computeToastLayout(entry, vw, vh)
			if next != entry.layout {
				applyToastLayout(entry, next)
			}
			total := entry.height
			if len(active) > 0 {
				total += metrics.Spacing
			}
			for i, e := range active {
				if e == nil {
					continue
				}
				if i > 0 {
					total += metrics.Spacing
				}
				total += e.height
			}
			if len(active) > 0 && total > vh-2*metrics.Margin+0.01 {
				break
			}
			queue = queue[1:]
			entry.active = true
			showCardTree(entry)
			active = append(active, entry)
			if entry.animation != nil && !(entry.hovered && pauseOnHover) && !entry.done {
				_ = entry.animation.Play()
			}
			if props.OnShow != nil && !entry.done {
				props.OnShow(entry.id)
			}
		}
		layoutActive()
	}

	showToast = func(toast Toast) string {
		cleanupStale()
		if root == nil || !root.Valid() {
			return ""
		}
		if rootEl == nil || !rootEl.Valid() {
			rootEl = findSceneRoot(root)
		}
		if rootEl == nil || !rootEl.Valid() {
			return ""
		}
		if len(layoutSubs) == 0 {
			layoutSubs = subscribeLayoutAncestors(root, func(wenyi.Rect) {
				if len(active) > 0 {
					reposition()
				}
			})
		}
		id := toast.ID
		if id == "" {
			for {
				id = "toast-" + itoa(nextID)
				nextID++
				if findEntry(id) == nil {
					break
				}
			}
		} else if findEntry(id) != nil {
			for suffix := 2; ; suffix++ {
				candidate := id + "-" + itoa(suffix)
				if findEntry(candidate) == nil {
					id = candidate
					break
				}
			}
		}
		toast.ID = id
		entry := &toastEntry{id: id, toast: toast, showProgress: showProgress}
		viewport, err := rootEl.Layout()
		vw, vh := float32(0), float32(0)
		if err == nil {
			vw, vh = viewport.W, viewport.H
		}
		if vw <= 0 {
			vw = cardWidth + 2*metrics.Margin
		}
		if vh <= 0 {
			vh = 400
		}
		timeoutMS := entryTimeout(toast)
		entry.timeoutMS = timeoutMS
		layout := computeToastLayout(entry, vw, vh)
		entry.layout = layout
		entry.width = layout.width
		entry.height = layout.height
		entry.card = buildCard(entry, layout, timeoutMS)
		if entry.card != nil && entry.card.Valid() {
			hideElementTree(entry.card)
			_ = entry.card.SetVisible(false)
		}
		startTimer(entry, timeoutMS)
		queue = append(queue, entry)
		promote()
		layoutActive()
		return id
	}

	dismissToast = func(id string) bool {
		cleanupStale()
		entry := findEntry(id)
		if entry == nil || entry.done {
			return false
		}
		dismissEntry(entry, ToastDismissManual, false)
		return true
	}

	clearToasts = func() {
		cleanupStale()
		entries := make([]*toastEntry, 0, len(active)+len(queue))
		entries = append(entries, active...)
		entries = append(entries, queue...)
		active = nil
		queue = nil
		for _, entry := range entries {
			if entry == nil || entry.done {
				continue
			}
			entry.done = true
			entry.active = false
			if entry.animSub != nil {
				staleSubs = append(staleSubs, entry.animSub)
				entry.animSub = nil
			}
			if entry.animation != nil {
				staleAnims = append(staleAnims, entry.animation)
				entry.animation = nil
			}
			if entry.card != nil && entry.card.Valid() {
				hideElementTree(entry.card)
				staleCards = append(staleCards, entry.card)
				entry.card = nil
			}
			if entry.toast.OnDismiss != nil {
				entry.toast.OnDismiss()
			}
			if props.OnDismiss != nil {
				props.OnDismiss(entry.id, ToastDismissClear)
			}
		}
		layoutActive()
	}

	reposition = func() {
		cleanupStale()
		layoutActive()
	}

	ctrl := &NotificationManagerController{
		showFn:    showToast,
		dismissFn: dismissToast,
		clearFn:   clearToasts,
		activeCountFn: func() int {
			return len(active)
		},
		queuedCountFn: func() int {
			return len(queue)
		},
		activeIDsFn: func() []string {
			out := make([]string, 0, len(active))
			for _, e := range active {
				if e != nil {
					out = append(out, e.id)
				}
			}
			return out
		},
		queuedIDsFn: func() []string {
			out := make([]string, 0, len(queue))
			for _, e := range queue {
				if e != nil {
					out = append(out, e.id)
				}
			}
			return out
		},
		animationFn: func(id string) *wenyi.Animation {
			if e := findEntry(id); e != nil {
				return e.animation
			}
			return nil
		},
		tickFn: func(seconds float64) {
			cleanupStale()
			if seconds <= 0 || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
				return
			}
			for _, entry := range append([]*toastEntry(nil), active...) {
				if entry == nil || entry.done || entry.animation != nil || !entry.manual {
					continue
				}
				if entry.hovered && pauseOnHover {
					continue
				}
				entry.remainingMS -= seconds * 1000
				if entry.progressDriver != nil && entry.timeoutMS > 0 && entry.progressDriver.Valid() {
					pct := entry.remainingMS / float64(entry.timeoutMS)
					if pct < 0 {
						pct = 0
					}
					_ = entry.progressDriver.SetProgress(pct)
				}
				if entry.remainingMS <= 0 {
					dismissEntry(entry, ToastDismissTimeout, false)
				}
			}
		},
		repositionFn: reposition,
		cornerFn:     func() ToastCorner { return corner },
		setCornerFn: func(next ToastCorner) {
			corner = normalizeToastCorner(next)
			layoutActive()
		},
		maxVisibleFn: func() int { return maxVisible },
	}
	manager.ctrl = ctrl
	if props.OnReady != nil {
		props.OnReady(ctrl)
	}
	return manager
}
