// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"math"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// TeachingTipPosition selects the preferred side of the anchor where a
// TeachingTip surface is placed. It aliases PopoverPosition; when the preferred
// side lacks room the tip flips to the opposite side and clamps inside the
// work area.
type TeachingTipPosition = PopoverPosition

// TeachingTip placement constants alias the shared four-side positions.
const (
	TeachingTipTop    = PopoverTop
	TeachingTipBottom = PopoverBottom
	TeachingTipLeft   = PopoverLeft
	TeachingTipRight  = PopoverRight
)

// TeachingTipCorner selects a viewport corner for a TeachingTip that has no
// anchor element or point. Corner placement hides the pointer arrow.
type TeachingTipCorner string

const (
	TeachingTipTopLeft     TeachingTipCorner = "top-left"
	TeachingTipTopRight    TeachingTipCorner = "top-right"
	TeachingTipBottomLeft  TeachingTipCorner = "bottom-left"
	TeachingTipBottomRight TeachingTipCorner = "bottom-right"

	TeachingTipCornerTopLeft     = TeachingTipTopLeft
	TeachingTipCornerTopRight    = TeachingTipTopRight
	TeachingTipCornerBottomLeft  = TeachingTipBottomLeft
	TeachingTipCornerBottomRight = TeachingTipBottomRight
)

func normalizeTeachingTipCorner(corner TeachingTipCorner) TeachingTipCorner {
	switch corner {
	case TeachingTipTopLeft, TeachingTipTopRight, TeachingTipBottomLeft, TeachingTipBottomRight:
		return corner
	default:
		return TeachingTipTopRight
	}
}

// TeachingTip tone constants alias InfoBarTone for the icon color.
const (
	TeachingTipInformative = InfoBarInfo
	TeachingTipSuccess     = InfoBarSuccess
	TeachingTipWarning     = InfoBarWarning
	TeachingTipError       = InfoBarDanger
	TeachingTipInfo        = InfoBarInfo
	TeachingTipDanger      = InfoBarDanger
)

// TeachingTipDismissReason identifies why a TeachingTip dismissed. Close is
// the close button, Primary/Secondary are action buttons configured to close,
// LightDismiss is an outside pointer click, Escape is the Escape key and
// Programmatic is controller Dismiss (Close reports no dismissal).
type TeachingTipDismissReason string

const (
	TeachingTipDismissedByClose        TeachingTipDismissReason = "close"
	TeachingTipDismissedByPrimary      TeachingTipDismissReason = "primary"
	TeachingTipDismissedBySecondary    TeachingTipDismissReason = "secondary"
	TeachingTipDismissedByLightDismiss TeachingTipDismissReason = "light-dismiss"
	TeachingTipDismissedByEscape       TeachingTipDismissReason = "escape"
	TeachingTipDismissedByProgrammatic TeachingTipDismissReason = "programmatic"

	TeachingTipDismissClose        = TeachingTipDismissedByClose
	TeachingTipDismissPrimary      = TeachingTipDismissedByPrimary
	TeachingTipDismissSecondary    = TeachingTipDismissedBySecondary
	TeachingTipDismissLightDismiss = TeachingTipDismissedByLightDismiss
	TeachingTipDismissEscape       = TeachingTipDismissedByEscape
	TeachingTipDismissProgrammatic = TeachingTipDismissedByProgrammatic
)

// TeachingTipProps configures k.TeachingTip/k.Coachmark and the registered
// "<namespace>.teachingtip"/"<namespace>.coachmark" factories. Anchor/point
// targets take precedence over Corner placement; when neither is configured
// the tip is placed at Corner (default TopRight). Zero boolean fields use the
// documented defaults: Arrow, CloseOnPrimary, CloseOnSecondary, CloseButton,
// LightDismiss, OutsideClick, CloseOnEscape, RestoreFocus and AutoFocus are on;
// TrapFocus is off.
type TeachingTipProps struct {
	Title string
	Body  string
	Icon  string
	Tone  InfoBarTone
	Label string

	Anchor    *wenyi.Element
	PointX    float32
	PointY    float32
	hasPoint  bool
	Placement TeachingTipPosition
	Corner    TeachingTipCorner
	cornerSet bool
	Offset    float32
	offsetSet bool
	Arrow     bool
	arrowSet  bool
	Width     float32
	Height    float32
	MaxWidth  float32

	PrimaryText         string
	SecondaryText       string
	OnPrimary           func()
	OnSecondary         func()
	CloseOnPrimary      bool
	closeOnPrimarySet   bool
	CloseOnSecondary    bool
	closeOnSecondarySet bool
	CloseButton         bool
	closeButtonSet      bool
	CloseLabel          string

	StepIndex int
	StepCount int
	StepLabel string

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
	OnDismissed  func(reason TeachingTipDismissReason)
	OnDismiss    func()
	OnStepChange func(index, count int)
	OnNext       func(index int)
	OnPrevious   func(index int)
	OnReady      func(*TeachingTipController)
	DebugName    string
}

// CoachmarkProps is an alias of TeachingTipProps.
type CoachmarkProps = TeachingTipProps

// TeachingTipOption configures k.TeachingTip and k.Coachmark. Shared Width,
// Height, MaxWidth, Background, Border, Radius and DebugName options apply
// with explicit local values.
type TeachingTipOption interface{ applyTeachingTip(*TeachingTipProps) }

// CoachmarkOption is an alias of TeachingTipOption.
type CoachmarkOption = TeachingTipOption

// TeachingTipController exposes programmatic open/close, anchor/point/corner,
// placement, arrow, title/body and coachmark step control over a TeachingTip.
type TeachingTipController struct {
	openFn           func() bool
	showFn           func() error
	showForFn        func(*wenyi.Element) error
	showAtFn         func(float32, float32) error
	showAtCornerFn   func(TeachingTipCorner) error
	closeFn          func() error
	dismissFn        func() error
	repositionFn     func() error
	placementFn      func() TeachingTipPosition
	resolvedFn       func() TeachingTipPosition
	cornerFn         func() TeachingTipCorner
	resolvedCornerFn func() TeachingTipCorner
	setPlacementFn   func(TeachingTipPosition)
	setCornerFn      func(TeachingTipCorner)
	setArrowFn       func(bool)
	setAnchorFn      func(*wenyi.Element)
	stepIndexFn      func() int
	stepCountFn      func() int
	nextStepFn       func() bool
	previousStepFn   func() bool
	setStepFn        func(int, int)
	setTitleFn       func(string)
	setBodyFn        func(string)
}

// Open reports whether the tip is open.
func (c *TeachingTipController) Open() bool {
	if c == nil || c.openFn == nil {
		return false
	}
	return c.openFn()
}

// Show opens the tip using its configured anchor, point or corner.
func (c *TeachingTipController) Show() error {
	if c == nil || c.showFn == nil {
		return nil
	}
	return c.showFn()
}

// ShowFor opens the tip anchored to anchor.
func (c *TeachingTipController) ShowFor(anchor *wenyi.Element) error {
	if c == nil || c.showForFn == nil {
		return nil
	}
	return c.showForFn(anchor)
}

// ShowAt opens the tip anchored at the scene-space point (x, y).
func (c *TeachingTipController) ShowAt(x, y float32) error {
	if c == nil || c.showAtFn == nil {
		return nil
	}
	return c.showAtFn(x, y)
}

// ShowAtCorner opens the tip at a viewport corner.
func (c *TeachingTipController) ShowAtCorner(corner TeachingTipCorner) error {
	if c == nil || c.showAtCornerFn == nil {
		return nil
	}
	return c.showAtCornerFn(corner)
}

// Close closes the tip without emitting the dismissal callback.
func (c *TeachingTipController) Close() error {
	if c == nil || c.closeFn == nil {
		return nil
	}
	return c.closeFn()
}

// Dismiss closes the tip and emits the dismissal callback with the
// programmatic reason.
func (c *TeachingTipController) Dismiss() error {
	if c == nil || c.dismissFn == nil {
		return nil
	}
	return c.dismissFn()
}

// Reposition recomputes placement, flipping, clamping and arrow geometry from
// the current target, surface size and viewport (call after a programmatic
// window/layout resize).
func (c *TeachingTipController) Reposition() error {
	if c == nil || c.repositionFn == nil {
		return nil
	}
	return c.repositionFn()
}

// Placement returns the configured preferred anchor placement.
func (c *TeachingTipController) Placement() TeachingTipPosition {
	if c == nil || c.placementFn == nil {
		return TeachingTipBottom
	}
	return c.placementFn()
}

// ResolvedPlacement returns the side selected after flipping/clamping.
func (c *TeachingTipController) ResolvedPlacement() TeachingTipPosition {
	if c == nil || c.resolvedFn == nil {
		return TeachingTipBottom
	}
	return c.resolvedFn()
}

// Corner returns the configured viewport corner.
func (c *TeachingTipController) Corner() TeachingTipCorner {
	if c == nil || c.cornerFn == nil {
		return TeachingTipTopRight
	}
	return c.cornerFn()
}

// ResolvedCorner returns the corner used by the current open tip, or an empty
// value when the tip is anchor/point placed.
func (c *TeachingTipController) ResolvedCorner() TeachingTipCorner {
	if c == nil || c.resolvedCornerFn == nil {
		return ""
	}
	return c.resolvedCornerFn()
}

// SetPlacement updates the preferred anchor placement and repositions an open
// tip.
func (c *TeachingTipController) SetPlacement(placement TeachingTipPosition) {
	if c != nil && c.setPlacementFn != nil {
		c.setPlacementFn(placement)
	}
}

// SetCorner updates the viewport corner and repositions an open corner-placed
// tip.
func (c *TeachingTipController) SetCorner(corner TeachingTipCorner) {
	if c != nil && c.setCornerFn != nil {
		c.setCornerFn(corner)
	}
}

// SetArrow toggles the optional pointer arrow.
func (c *TeachingTipController) SetArrow(v bool) {
	if c != nil && c.setArrowFn != nil {
		c.setArrowFn(v)
	}
}

// SetAnchor sets the default anchor element for subsequent Show calls.
func (c *TeachingTipController) SetAnchor(anchor *wenyi.Element) {
	if c != nil && c.setAnchorFn != nil {
		c.setAnchorFn(anchor)
	}
}

// StepIndex returns the zero-based coachmark step index.
func (c *TeachingTipController) StepIndex() int {
	if c == nil || c.stepIndexFn == nil {
		return 0
	}
	return c.stepIndexFn()
}

// StepCount returns the coachmark step count (0 means no step indicator).
func (c *TeachingTipController) StepCount() int {
	if c == nil || c.stepCountFn == nil {
		return 0
	}
	return c.stepCountFn()
}

// NextStep advances the coachmark step when possible, updating the step label
// and invoking OnStepChange/OnNext. It reports whether the step changed.
func (c *TeachingTipController) NextStep() bool {
	if c == nil || c.nextStepFn == nil {
		return false
	}
	return c.nextStepFn()
}

// PreviousStep moves to the previous coachmark step when possible, updating the
// step label and invoking OnStepChange/OnPrevious. It reports whether the step
// changed.
func (c *TeachingTipController) PreviousStep() bool {
	if c == nil || c.previousStepFn == nil {
		return false
	}
	return c.previousStepFn()
}

// SetStep sets the zero-based step index and count (count 0 hides the step
// indicator) and invokes OnStepChange when the state changes.
func (c *TeachingTipController) SetStep(index, count int) {
	if c != nil && c.setStepFn != nil {
		c.setStepFn(index, count)
	}
}

// SetTitle updates the tip title and dialog accessible name.
func (c *TeachingTipController) SetTitle(title string) {
	if c != nil && c.setTitleFn != nil {
		c.setTitleFn(title)
	}
}

// SetBody updates the tip body and dialog accessible description.
func (c *TeachingTipController) SetBody(body string) {
	if c != nil && c.setBodyFn != nil {
		c.setBodyFn(body)
	}
}

// TeachingTip is an anchored Fluent TeachingTip/Coachmark wrapper. Element
// returns the hidden component placeholder root, Surface returns the styled
// tip surface and Arrow returns the pointer arrow host.
type TeachingTip struct {
	el      *wenyi.Element
	surface *wenyi.Element
	arrow   *wenyi.Element
	ctrl    *TeachingTipController
}

// Coachmark is an alias of TeachingTip.
type Coachmark = TeachingTip

// CoachmarkController is an alias of TeachingTipController.
type CoachmarkController = TeachingTipController

// Element returns the hidden component placeholder root.
func (t *TeachingTip) Element() *wenyi.Element {
	if t == nil {
		return nil
	}
	return t.el
}

// Surface returns the styled tip surface.
func (t *TeachingTip) Surface() *wenyi.Element {
	if t == nil {
		return nil
	}
	return t.surface
}

// Arrow returns the pointer arrow host.
func (t *TeachingTip) Arrow() *wenyi.Element {
	if t == nil {
		return nil
	}
	return t.arrow
}

// Open reports whether the tip is open.
func (t *TeachingTip) Open() bool {
	if t == nil || t.ctrl == nil {
		return false
	}
	return t.ctrl.Open()
}

// Show opens the tip using its configured anchor, point or corner.
func (t *TeachingTip) Show() error {
	if t == nil || t.ctrl == nil {
		return teachingTipInvalidError("fluent.TeachingTip.Show")
	}
	return t.ctrl.Show()
}

// ShowFor opens the tip anchored to anchor.
func (t *TeachingTip) ShowFor(anchor *wenyi.Element) error {
	if t == nil || t.ctrl == nil {
		return teachingTipInvalidError("fluent.TeachingTip.ShowFor")
	}
	return t.ctrl.ShowFor(anchor)
}

// ShowAt opens the tip anchored at the scene-space point (x, y).
func (t *TeachingTip) ShowAt(x, y float32) error {
	if t == nil || t.ctrl == nil {
		return teachingTipInvalidError("fluent.TeachingTip.ShowAt")
	}
	return t.ctrl.ShowAt(x, y)
}

// ShowAtCorner opens the tip at a viewport corner.
func (t *TeachingTip) ShowAtCorner(corner TeachingTipCorner) error {
	if t == nil || t.ctrl == nil {
		return teachingTipInvalidError("fluent.TeachingTip.ShowAtCorner")
	}
	return t.ctrl.ShowAtCorner(corner)
}

// Close closes the tip without emitting the dismissal callback.
func (t *TeachingTip) Close() error {
	if t == nil || t.ctrl == nil {
		return teachingTipInvalidError("fluent.TeachingTip.Close")
	}
	return t.ctrl.Close()
}

// Dismiss closes the tip and emits the dismissal callback.
func (t *TeachingTip) Dismiss() error {
	if t == nil || t.ctrl == nil {
		return teachingTipInvalidError("fluent.TeachingTip.Dismiss")
	}
	return t.ctrl.Dismiss()
}

// Reposition recomputes placement, flipping, clamping and arrow geometry.
func (t *TeachingTip) Reposition() error {
	if t == nil || t.ctrl == nil {
		return teachingTipInvalidError("fluent.TeachingTip.Reposition")
	}
	return t.ctrl.Reposition()
}

// Placement returns the configured preferred anchor placement.
func (t *TeachingTip) Placement() TeachingTipPosition {
	if t == nil || t.ctrl == nil {
		return TeachingTipBottom
	}
	return t.ctrl.Placement()
}

// ResolvedPlacement returns the side selected after flipping/clamping.
func (t *TeachingTip) ResolvedPlacement() TeachingTipPosition {
	if t == nil || t.ctrl == nil {
		return TeachingTipBottom
	}
	return t.ctrl.ResolvedPlacement()
}

// Corner returns the configured viewport corner.
func (t *TeachingTip) Corner() TeachingTipCorner {
	if t == nil || t.ctrl == nil {
		return TeachingTipTopRight
	}
	return t.ctrl.Corner()
}

// ResolvedCorner returns the corner used by the current open tip, or empty for
// anchor/point placement.
func (t *TeachingTip) ResolvedCorner() TeachingTipCorner {
	if t == nil || t.ctrl == nil {
		return ""
	}
	return t.ctrl.ResolvedCorner()
}

// SetPlacement updates the preferred anchor placement and repositions an open
// tip.
func (t *TeachingTip) SetPlacement(placement TeachingTipPosition) {
	if t != nil && t.ctrl != nil {
		t.ctrl.SetPlacement(placement)
	}
}

// SetCorner updates the viewport corner and repositions an open tip.
func (t *TeachingTip) SetCorner(corner TeachingTipCorner) {
	if t != nil && t.ctrl != nil {
		t.ctrl.SetCorner(corner)
	}
}

// SetArrow toggles the optional pointer arrow.
func (t *TeachingTip) SetArrow(v bool) {
	if t != nil && t.ctrl != nil {
		t.ctrl.SetArrow(v)
	}
}

// SetAnchor sets the default anchor element for subsequent Show calls.
func (t *TeachingTip) SetAnchor(anchor *wenyi.Element) {
	if t != nil && t.ctrl != nil {
		t.ctrl.SetAnchor(anchor)
	}
}

// StepIndex returns the zero-based coachmark step index.
func (t *TeachingTip) StepIndex() int {
	if t == nil || t.ctrl == nil {
		return 0
	}
	return t.ctrl.StepIndex()
}

// StepCount returns the coachmark step count (0 means no step indicator).
func (t *TeachingTip) StepCount() int {
	if t == nil || t.ctrl == nil {
		return 0
	}
	return t.ctrl.StepCount()
}

// NextStep advances the coachmark step when possible.
func (t *TeachingTip) NextStep() bool {
	if t == nil || t.ctrl == nil {
		return false
	}
	return t.ctrl.NextStep()
}

// PreviousStep moves to the previous coachmark step when possible.
func (t *TeachingTip) PreviousStep() bool {
	if t == nil || t.ctrl == nil {
		return false
	}
	return t.ctrl.PreviousStep()
}

// SetStep sets the zero-based step index and count.
func (t *TeachingTip) SetStep(index, count int) {
	if t != nil && t.ctrl != nil {
		t.ctrl.SetStep(index, count)
	}
}

// SetTitle updates the tip title and dialog accessible name.
func (t *TeachingTip) SetTitle(title string) {
	if t != nil && t.ctrl != nil {
		t.ctrl.SetTitle(title)
	}
}

// SetBody updates the tip body and dialog accessible description.
func (t *TeachingTip) SetBody(body string) {
	if t != nil && t.ctrl != nil {
		t.ctrl.SetBody(body)
	}
}

func teachingTipInvalidError(op string) error {
	return &wenyi.Error{Op: op, Status: wenyi.StatusInvalidHandle, Message: "fluent teaching tip is not initialized"}
}

// ---- Options ----

type teachingTipTitleOption string

func (o teachingTipTitleOption) applyTeachingTip(p *TeachingTipProps) { p.Title = string(o) }

// TeachingTipTitle sets the tip title (also the dialog accessible name when
// non-empty).
func TeachingTipTitle(title string) teachingTipTitleOption {
	return teachingTipTitleOption(title)
}

type teachingTipBodyOption string

func (o teachingTipBodyOption) applyTeachingTip(p *TeachingTipProps) { p.Body = string(o) }

// TeachingTipBody sets the tip body text (also the dialog accessible
// description).
func TeachingTipBody(body string) teachingTipBodyOption {
	return teachingTipBodyOption(body)
}

type teachingTipIconOption string

func (o teachingTipIconOption) applyTeachingTip(p *TeachingTipProps) { p.Icon = string(o) }

// TeachingTipIcon sets an optional leading Fluent icon name.
func TeachingTipIcon(icon string) teachingTipIconOption {
	return teachingTipIconOption(icon)
}

type teachingTipToneOption InfoBarTone

func (o teachingTipToneOption) applyTeachingTip(p *TeachingTipProps) {
	p.Tone = InfoBarTone(o)
}

// TeachingTipTone sets the icon tone (default informative).
func TeachingTipTone(tone InfoBarTone) teachingTipToneOption {
	return teachingTipToneOption(tone)
}

type teachingTipLabelOption string

func (o teachingTipLabelOption) applyTeachingTip(p *TeachingTipProps) { p.Label = string(o) }

// TeachingTipLabel sets the fallback dialog accessible name ("Teaching tip").
func TeachingTipLabel(label string) teachingTipLabelOption {
	return teachingTipLabelOption(label)
}

type teachingTipAnchorOption struct{ el *wenyi.Element }

func (o teachingTipAnchorOption) applyTeachingTip(p *TeachingTipProps) { p.Anchor = o.el }

// TeachingTipAnchor sets the target element around which the tip is placed.
func TeachingTipAnchor(el *wenyi.Element) teachingTipAnchorOption {
	return teachingTipAnchorOption{el: el}
}

type teachingTipPointOption struct{ x, y float32 }

func (o teachingTipPointOption) applyTeachingTip(p *TeachingTipProps) {
	p.PointX = o.x
	p.PointY = o.y
	p.hasPoint = true
}

// TeachingTipPoint sets a scene-space point anchor.
func TeachingTipPoint(x, y float32) teachingTipPointOption {
	return teachingTipPointOption{x: x, y: y}
}

type teachingTipPlacementOption TeachingTipPosition

func (o teachingTipPlacementOption) applyTeachingTip(p *TeachingTipProps) {
	p.Placement = TeachingTipPosition(o)
}

// TeachingTipPlacement sets the preferred side around the anchor (default
// Bottom).
func TeachingTipPlacement(placement TeachingTipPosition) teachingTipPlacementOption {
	return teachingTipPlacementOption(placement)
}

type teachingTipAtCornerOption TeachingTipCorner

func (o teachingTipAtCornerOption) applyTeachingTip(p *TeachingTipProps) {
	p.Corner = TeachingTipCorner(o)
	p.cornerSet = true
}

// TeachingTipAtCorner sets the viewport corner used when no anchor or point is
// configured (default TopRight).
func TeachingTipAtCorner(corner TeachingTipCorner) teachingTipAtCornerOption {
	return teachingTipAtCornerOption(corner)
}

type teachingTipOffsetOption float32

func (o teachingTipOffsetOption) applyTeachingTip(p *TeachingTipProps) {
	p.Offset = float32(o)
	p.offsetSet = true
}

// TeachingTipOffset sets the gap between the anchor edge and the surface (or
// arrow tip when Arrow is enabled).
func TeachingTipOffset(px float32) teachingTipOffsetOption {
	return teachingTipOffsetOption(px)
}

type teachingTipArrowOption bool

func (o teachingTipArrowOption) applyTeachingTip(p *TeachingTipProps) {
	p.Arrow = bool(o)
	p.arrowSet = true
}

// TeachingTipArrow toggles the pointer arrow (default true for anchor/point
// placement; corner placement always hides it).
func TeachingTipArrow(v bool) teachingTipArrowOption {
	return teachingTipArrowOption(v)
}

type teachingTipWidthOption float32

func (o teachingTipWidthOption) applyTeachingTip(p *TeachingTipProps) { p.Width = float32(o) }

// TeachingTipWidth sets an explicit surface width (default metrics.Width).
func TeachingTipWidth(px float32) teachingTipWidthOption {
	return teachingTipWidthOption(px)
}

type teachingTipHeightOption float32

func (o teachingTipHeightOption) applyTeachingTip(p *TeachingTipProps) { p.Height = float32(o) }

// TeachingTipHeight sets an explicit surface height.
func TeachingTipHeight(px float32) teachingTipHeightOption {
	return teachingTipHeightOption(px)
}

type teachingTipMaxWidthOption float32

func (o teachingTipMaxWidthOption) applyTeachingTip(p *TeachingTipProps) {
	p.MaxWidth = float32(o)
}

// TeachingTipMaxWidth sets the maximum surface width (default metrics.MaxWidth).
func TeachingTipMaxWidth(px float32) teachingTipMaxWidthOption {
	return teachingTipMaxWidthOption(px)
}

type teachingTipPrimaryActionOption struct {
	label string
	fn    func()
}

func (o teachingTipPrimaryActionOption) applyTeachingTip(p *TeachingTipProps) {
	p.PrimaryText = o.label
	p.OnPrimary = o.fn
}

// TeachingTipPrimaryAction adds a primary action button with label and callback.
func TeachingTipPrimaryAction(label string, fn func()) teachingTipPrimaryActionOption {
	return teachingTipPrimaryActionOption{label: label, fn: fn}
}

type teachingTipSecondaryActionOption struct {
	label string
	fn    func()
}

func (o teachingTipSecondaryActionOption) applyTeachingTip(p *TeachingTipProps) {
	p.SecondaryText = o.label
	p.OnSecondary = o.fn
}

// TeachingTipSecondaryAction adds a secondary action button with label and
// callback.
func TeachingTipSecondaryAction(label string, fn func()) teachingTipSecondaryActionOption {
	return teachingTipSecondaryActionOption{label: label, fn: fn}
}

type teachingTipCloseOnPrimaryOption bool

func (o teachingTipCloseOnPrimaryOption) applyTeachingTip(p *TeachingTipProps) {
	p.CloseOnPrimary = bool(o)
	p.closeOnPrimarySet = true
}

// TeachingTipCloseOnPrimary controls whether activating the primary action
// closes the tip after its callback (default true).
func TeachingTipCloseOnPrimary(v bool) teachingTipCloseOnPrimaryOption {
	return teachingTipCloseOnPrimaryOption(v)
}

type teachingTipCloseOnSecondaryOption bool

func (o teachingTipCloseOnSecondaryOption) applyTeachingTip(p *TeachingTipProps) {
	p.CloseOnSecondary = bool(o)
	p.closeOnSecondarySet = true
}

// TeachingTipCloseOnSecondary controls whether activating the secondary action
// closes the tip after its callback (default true).
func TeachingTipCloseOnSecondary(v bool) teachingTipCloseOnSecondaryOption {
	return teachingTipCloseOnSecondaryOption(v)
}

type teachingTipCloseButtonOption bool

func (o teachingTipCloseButtonOption) applyTeachingTip(p *TeachingTipProps) {
	p.CloseButton = bool(o)
	p.closeButtonSet = true
}

// TeachingTipCloseButton toggles the close IconButton (default true).
func TeachingTipCloseButton(v bool) teachingTipCloseButtonOption {
	return teachingTipCloseButtonOption(v)
}

type teachingTipCloseLabelOption string

func (o teachingTipCloseLabelOption) applyTeachingTip(p *TeachingTipProps) {
	p.CloseLabel = string(o)
}

// TeachingTipCloseLabel sets the close button accessible name ("Close").
func TeachingTipCloseLabel(label string) teachingTipCloseLabelOption {
	return teachingTipCloseLabelOption(label)
}

type teachingTipStepOption struct{ index, count int }

func (o teachingTipStepOption) applyTeachingTip(p *TeachingTipProps) {
	p.StepIndex = o.index
	p.StepCount = o.count
}

// TeachingTipStep sets the zero-based coachmark step index and total count
// (count 0 hides the step indicator; label renders as "1 of 3").
func TeachingTipStep(index, count int) teachingTipStepOption {
	return teachingTipStepOption{index: index, count: count}
}

type teachingTipStepLabelOption string

func (o teachingTipStepLabelOption) applyTeachingTip(p *TeachingTipProps) {
	p.StepLabel = string(o)
}

// TeachingTipStepLabel overrides the rendered step text.
func TeachingTipStepLabel(label string) teachingTipStepLabelOption {
	return teachingTipStepLabelOption(label)
}

type teachingTipLightDismissOption bool

func (o teachingTipLightDismissOption) applyTeachingTip(p *TeachingTipProps) {
	p.LightDismiss = bool(o)
	p.lightDismissSet = true
}

// TeachingTipLightDismiss enables light dismissal policies (default true).
func TeachingTipLightDismiss(v bool) teachingTipLightDismissOption {
	return teachingTipLightDismissOption(v)
}

type teachingTipOutsideClickOption bool

func (o teachingTipOutsideClickOption) applyTeachingTip(p *TeachingTipProps) {
	p.OutsideClick = bool(o)
	p.outsideClickSet = true
}

// TeachingTipOutsideClick controls outside-click dismissal (default true).
func TeachingTipOutsideClick(v bool) teachingTipOutsideClickOption {
	return teachingTipOutsideClickOption(v)
}

type teachingTipCloseOnEscapeOption bool

func (o teachingTipCloseOnEscapeOption) applyTeachingTip(p *TeachingTipProps) {
	p.CloseOnEscape = bool(o)
	p.closeOnEscapeSet = true
}

// TeachingTipCloseOnEscape controls Escape dismissal (default true).
func TeachingTipCloseOnEscape(v bool) teachingTipCloseOnEscapeOption {
	return teachingTipCloseOnEscapeOption(v)
}

type teachingTipTrapFocusOption bool

func (o teachingTipTrapFocusOption) applyTeachingTip(p *TeachingTipProps) {
	p.TrapFocus = bool(o)
	p.trapFocusSet = true
}

// TeachingTipTrapFocus traps keyboard focus inside the tip by disabling outside
// focus targets until close (default false).
func TeachingTipTrapFocus(v bool) teachingTipTrapFocusOption {
	return teachingTipTrapFocusOption(v)
}

type teachingTipRestoreFocusOption bool

func (o teachingTipRestoreFocusOption) applyTeachingTip(p *TeachingTipProps) {
	p.RestoreFocus = bool(o)
	p.restoreFocusSet = true
}

// TeachingTipRestoreFocus restores focus on close/action/Escape (default true;
// outside light-dismiss leaves focus on the clicked control).
func TeachingTipRestoreFocus(v bool) teachingTipRestoreFocusOption {
	return teachingTipRestoreFocusOption(v)
}

type teachingTipAutoFocusOption bool

func (o teachingTipAutoFocusOption) applyTeachingTip(p *TeachingTipProps) {
	p.AutoFocus = bool(o)
	p.autoFocusSet = true
}

// TeachingTipAutoFocus focuses the primary action (then secondary, close or
// first focusable control) when opening (default true).
func TeachingTipAutoFocus(v bool) teachingTipAutoFocusOption {
	return teachingTipAutoFocusOption(v)
}

type teachingTipOpenOption bool

func (o teachingTipOpenOption) applyTeachingTip(p *TeachingTipProps) { p.Open = bool(o) }

// TeachingTipOpen opens the tip during construction using the configured
// target or corner.
func TeachingTipOpen(v bool) teachingTipOpenOption {
	return teachingTipOpenOption(v)
}

type teachingTipOnOpenOption struct{ fn func() }

func (o teachingTipOnOpenOption) applyTeachingTip(p *TeachingTipProps) { p.OnOpen = o.fn }

// TeachingTipOnOpen registers the open callback.
func TeachingTipOnOpen(fn func()) teachingTipOnOpenOption {
	return teachingTipOnOpenOption{fn: fn}
}

type teachingTipOnCloseOption struct{ fn func() }

func (o teachingTipOnCloseOption) applyTeachingTip(p *TeachingTipProps) { p.OnClose = o.fn }

// TeachingTipOnClose registers the close callback.
func TeachingTipOnClose(fn func()) teachingTipOnCloseOption {
	return teachingTipOnCloseOption{fn: fn}
}

type teachingTipOnOpenChangeOption struct{ fn func(bool) }

func (o teachingTipOnOpenChangeOption) applyTeachingTip(p *TeachingTipProps) {
	p.OnOpenChange = o.fn
}

// TeachingTipOnOpenChange registers the open-state callback.
func TeachingTipOnOpenChange(fn func(bool)) teachingTipOnOpenChangeOption {
	return teachingTipOnOpenChangeOption{fn: fn}
}

type teachingTipOnDismissedOption struct {
	fn func(TeachingTipDismissReason)
}

func (o teachingTipOnDismissedOption) applyTeachingTip(p *TeachingTipProps) {
	p.OnDismissed = o.fn
}

// TeachingTipOnDismissed registers the dismissal callback with reason.
func TeachingTipOnDismissed(fn func(TeachingTipDismissReason)) teachingTipOnDismissedOption {
	return teachingTipOnDismissedOption{fn: fn}
}

type teachingTipOnDismissOption struct{ fn func() }

func (o teachingTipOnDismissOption) applyTeachingTip(p *TeachingTipProps) { p.OnDismiss = o.fn }

// TeachingTipOnDismiss registers a no-argument dismissal callback invoked after
// OnDismissed for any dismissed close (not programmatic Close).
func TeachingTipOnDismiss(fn func()) teachingTipOnDismissOption {
	return teachingTipOnDismissOption{fn: fn}
}

type teachingTipOnStepChangeOption struct{ fn func(int, int) }

func (o teachingTipOnStepChangeOption) applyTeachingTip(p *TeachingTipProps) {
	p.OnStepChange = o.fn
}

// TeachingTipOnStepChange registers a callback receiving the zero-based step
// index and count when the step state changes.
func TeachingTipOnStepChange(fn func(index, count int)) teachingTipOnStepChangeOption {
	return teachingTipOnStepChangeOption{fn: fn}
}

type teachingTipOnNextOption struct{ fn func(int) }

func (o teachingTipOnNextOption) applyTeachingTip(p *TeachingTipProps) { p.OnNext = o.fn }

// TeachingTipOnNext registers a callback receiving the new step index when
// NextStep advances.
func TeachingTipOnNext(fn func(index int)) teachingTipOnNextOption {
	return teachingTipOnNextOption{fn: fn}
}

type teachingTipOnPreviousOption struct{ fn func(int) }

func (o teachingTipOnPreviousOption) applyTeachingTip(p *TeachingTipProps) {
	p.OnPrevious = o.fn
}

// TeachingTipOnPrevious registers a callback receiving the new step index when
// PreviousStep moves back.
func TeachingTipOnPrevious(fn func(index int)) teachingTipOnPreviousOption {
	return teachingTipOnPreviousOption{fn: fn}
}

type teachingTipControlOption struct{ fn func(*TeachingTipController) }

func (o teachingTipControlOption) applyTeachingTip(p *TeachingTipProps) {
	p.OnReady = o.fn
}

// TeachingTipControl receives a controller for programmatic open/close,
// placement, step and content control.
func TeachingTipControl(fn func(*TeachingTipController)) teachingTipControlOption {
	return teachingTipControlOption{fn: fn}
}

func (o widthOption) applyTeachingTip(p *TeachingTipProps)    { p.Width = float32(o) }
func (o heightOption) applyTeachingTip(p *TeachingTipProps)   { p.Height = float32(o) }
func (o maxWidthOption) applyTeachingTip(p *TeachingTipProps) { p.MaxWidth = float32(o) }
func (o backgroundOption) applyTeachingTip(p *TeachingTipProps) {
	p.Background = wenyi.Color(o)
}
func (o borderOption) applyTeachingTip(p *TeachingTipProps) {
	p.BorderWidth = o.width
	p.BorderColor = o.color
	p.borderSet = true
}
func (o radiusOption) applyTeachingTip(p *TeachingTipProps) {
	p.Radius = float32(o)
	p.radiusSet = true
}

var (
	_ TeachingTipOption = TeachingTipTitle("")
	_ TeachingTipOption = TeachingTipBody("")
	_ TeachingTipOption = TeachingTipIcon("")
	_ TeachingTipOption = TeachingTipTone(TeachingTipInfo)
	_ TeachingTipOption = TeachingTipLabel("")
	_ TeachingTipOption = TeachingTipAnchor(nil)
	_ TeachingTipOption = TeachingTipPoint(0, 0)
	_ TeachingTipOption = TeachingTipPlacement(TeachingTipBottom)
	_ TeachingTipOption = TeachingTipAtCorner(TeachingTipTopRight)
	_ TeachingTipOption = TeachingTipOffset(0)
	_ TeachingTipOption = TeachingTipArrow(true)
	_ TeachingTipOption = TeachingTipWidth(0)
	_ TeachingTipOption = TeachingTipHeight(0)
	_ TeachingTipOption = TeachingTipMaxWidth(0)
	_ TeachingTipOption = TeachingTipPrimaryAction("", nil)
	_ TeachingTipOption = TeachingTipSecondaryAction("", nil)
	_ TeachingTipOption = TeachingTipCloseOnPrimary(true)
	_ TeachingTipOption = TeachingTipCloseOnSecondary(true)
	_ TeachingTipOption = TeachingTipCloseButton(true)
	_ TeachingTipOption = TeachingTipCloseLabel("")
	_ TeachingTipOption = TeachingTipStep(0, 0)
	_ TeachingTipOption = TeachingTipStepLabel("")
	_ TeachingTipOption = TeachingTipLightDismiss(true)
	_ TeachingTipOption = TeachingTipOutsideClick(true)
	_ TeachingTipOption = TeachingTipCloseOnEscape(true)
	_ TeachingTipOption = TeachingTipTrapFocus(false)
	_ TeachingTipOption = TeachingTipRestoreFocus(true)
	_ TeachingTipOption = TeachingTipAutoFocus(true)
	_ TeachingTipOption = TeachingTipOpen(false)
	_ TeachingTipOption = TeachingTipOnOpen(nil)
	_ TeachingTipOption = TeachingTipOnClose(nil)
	_ TeachingTipOption = TeachingTipOnOpenChange(nil)
	_ TeachingTipOption = TeachingTipOnDismissed(nil)
	_ TeachingTipOption = TeachingTipOnDismiss(nil)
	_ TeachingTipOption = TeachingTipOnStepChange(nil)
	_ TeachingTipOption = TeachingTipOnNext(nil)
	_ TeachingTipOption = TeachingTipOnPrevious(nil)
	_ TeachingTipOption = TeachingTipControl(nil)
	_ TeachingTipOption = Width(0)
	_ TeachingTipOption = Height(0)
	_ TeachingTipOption = MaxWidth(0)
	_ TeachingTipOption = Background(wenyi.Color{})
	_ TeachingTipOption = Border(0, wenyi.Color{})
	_ TeachingTipOption = Radius(0)
	_ TeachingTipOption = debugNameOption("")
)

// TeachingTip builds a Fluent TeachingTip/Coachmark using the documented
// public scene-root absolute-layout fallback until wenyi exposes a generic
// overlay primitive. It supports anchored element/point placement with four
// sides, flipping, viewport clamping and pointer arrow; viewport corner
// placement without an arrow; title/body/icon/actions/close button; light
// dismiss, outside-click, Escape, focus trap/restore and auto-focus policies;
// deterministic dismiss reasons; coachmark step state/callbacks; controller
// control and compact TeachingTipMetrics.
func (k *Kit) TeachingTip(parent *wenyi.Element, opts ...TeachingTipOption) *TeachingTip {
	props := TeachingTipProps{
		Label: "Teaching tip", Placement: TeachingTipBottom, Corner: TeachingTipTopRight,
		Arrow: true, LightDismiss: true, OutsideClick: true, CloseOnEscape: true,
		RestoreFocus: true, AutoFocus: true, CloseOnPrimary: true, CloseOnSecondary: true, CloseButton: true,
	}
	for _, opt := range opts {
		if opt != nil {
			opt.applyTeachingTip(&props)
		}
	}
	return k.buildTeachingTip(parent, props, "teachingtip", "Teaching tip")
}

// Coachmark is an alias of TeachingTip with the "coachmark" component debug
// name and registry factory.
func (k *Kit) Coachmark(parent *wenyi.Element, opts ...TeachingTipOption) *TeachingTip {
	props := TeachingTipProps{
		Label: "Coachmark", Placement: TeachingTipBottom, Corner: TeachingTipTopRight,
		Arrow: true, LightDismiss: true, OutsideClick: true, CloseOnEscape: true,
		RestoreFocus: true, AutoFocus: true, CloseOnPrimary: true, CloseOnSecondary: true, CloseButton: true,
	}
	for _, opt := range opts {
		if opt != nil {
			opt.applyTeachingTip(&props)
		}
	}
	return k.buildTeachingTip(parent, props, "coachmark", "Coachmark")
}

func (k *Kit) buildTeachingTip(parent *wenyi.Element, props TeachingTipProps, component, defaultLabel string) *TeachingTip {
	p := k.design.Palette
	fonts := k.fontsFor(parent)
	debugRoot := componentDebugName(k, component, props.DebugName)
	metrics := k.design.Metrics.TeachingTip
	if metrics.Width <= 0 {
		metrics.Width = 320
	}
	if metrics.MaxWidth <= 0 {
		metrics.MaxWidth = 480
	}
	if metrics.Padding < 0 {
		metrics.Padding = 0
	}
	if metrics.Gap < 0 {
		metrics.Gap = 0
	}
	if metrics.Radius <= 0 {
		metrics.Radius = 8
	}
	if metrics.BorderWidth < 0 {
		metrics.BorderWidth = 0
	}
	if metrics.IconSize <= 0 {
		metrics.IconSize = 20
	}
	if metrics.ArrowSize <= 0 {
		metrics.ArrowSize = 10
	}
	if metrics.CloseSize <= 0 {
		metrics.CloseSize = 32
	}
	label := props.Label
	if label == "" {
		label = defaultLabel
	}
	placement := normalizePopoverPosition(props.Placement)
	corner := normalizeTeachingTipCorner(props.Corner)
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
	arrowSize := metrics.ArrowSize
	offset := metrics.Offset
	if props.offsetSet {
		offset = props.Offset
	}
	if offset < 0 {
		offset = 0
	}
	lightDismiss := props.LightDismiss
	outsideClick := props.OutsideClick
	closeOnEscape := props.CloseOnEscape
	trapFocus := props.TrapFocus
	restoreFocus := props.RestoreFocus
	autoFocus := props.AutoFocus
	arrowEnabled := props.Arrow
	closeOnPrimary := props.CloseOnPrimary
	closeOnSecondary := props.CloseOnSecondary
	closeButton := props.CloseButton
	closeLabel := props.CloseLabel
	if closeLabel == "" {
		closeLabel = "Close"
	}
	width := props.Width
	if width <= 0 {
		width = metrics.Width
	}
	maxWidth := props.MaxWidth
	if maxWidth <= 0 {
		maxWidth = metrics.MaxWidth
	}
	stepIndex := props.StepIndex
	stepCount := props.StepCount
	if stepCount < 0 {
		stepCount = 0
	}
	if stepCount > 0 {
		if stepIndex < 0 {
			stepIndex = 0
		}
		if stepIndex >= stepCount {
			stepIndex = stepCount - 1
		}
	} else {
		stepIndex = 0
	}

	root := wenyi.NewContainer(parent, wenyi.NewStyle().Display(wenyi.DisplayNone))
	setElementDebugName(root, debugRoot)
	wrapper := &TeachingTip{el: root}
	if root == nil || !root.Valid() || root.Err() != nil {
		wrapper.ctrl = &TeachingTipController{
			openFn:           func() bool { return false },
			showFn:           func() error { return teachingTipInvalidError("fluent.TeachingTip.Show") },
			showForFn:        func(*wenyi.Element) error { return teachingTipInvalidError("fluent.TeachingTip.ShowFor") },
			showAtFn:         func(float32, float32) error { return teachingTipInvalidError("fluent.TeachingTip.ShowAt") },
			showAtCornerFn:   func(TeachingTipCorner) error { return teachingTipInvalidError("fluent.TeachingTip.ShowAtCorner") },
			closeFn:          func() error { return teachingTipInvalidError("fluent.TeachingTip.Close") },
			dismissFn:        func() error { return teachingTipInvalidError("fluent.TeachingTip.Dismiss") },
			repositionFn:     func() error { return teachingTipInvalidError("fluent.TeachingTip.Reposition") },
			placementFn:      func() TeachingTipPosition { return TeachingTipBottom },
			resolvedFn:       func() TeachingTipPosition { return TeachingTipBottom },
			cornerFn:         func() TeachingTipCorner { return TeachingTipTopRight },
			resolvedCornerFn: func() TeachingTipCorner { return "" },
			setPlacementFn:   func(TeachingTipPosition) {},
			setCornerFn:      func(TeachingTipCorner) {},
			setArrowFn:       func(bool) {},
			setAnchorFn:      func(*wenyi.Element) {},
			stepIndexFn:      func() int { return 0 },
			stepCountFn:      func() int { return 0 },
			nextStepFn:       func() bool { return false },
			previousStepFn:   func() bool { return false },
			setStepFn:        func(int, int) {},
			setTitleFn:       func(string) {},
			setBodyFn:        func(string) {},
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
		Width(width).
		MaxWidth(maxWidth).
		Padding(metrics.Padding).
		Background(background).
		BorderWidth(borderW).
		BorderColor(borderColor).
		Radius(radius).
		ZIndex(dropdownZIndex).
		FlexShrink(0)
	if props.Height > 0 {
		surfaceBaseStyle = surfaceBaseStyle.Height(props.Height)
	}
	surfaceBaseStyle = p.applyShadow(surfaceBaseStyle, metrics.Elevation)

	surface := wenyi.NewColumn(surfaceHost, surfaceBaseStyle)
	setElementDebugName(surface, debugRoot+".surface")
	_ = surface.SetFocusable(false)
	_ = surface.SetVisible(false)

	var open bool
	var closeInternal func(dismissed bool, reason TeachingTipDismissReason, restore bool, clickedTarget uint64)

	currentTitle := props.Title
	currentBody := props.Body
	updateSurfaceA11y := func() {
		if surface == nil || !surface.Valid() {
			return
		}
		name := currentTitle
		if name == "" {
			name = label
		}
		_ = surface.SetA11y(wenyi.A11yRoleDialog, name, currentBody)
	}

	header := wenyi.NewRow(surface, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyStart).
		Gap(SpacingS).
		WidthPercent(100).
		FlexShrink(0))
	setElementDebugName(header, debugRoot+".header")

	if props.Icon != "" {
		look := infoBarTone(p, props.Tone)
		iconLine := Typography(Body2).LineHeight
		_ = k.newIconElement(header, props.Icon, IconVariantRegular, metrics.IconSize, iconLine,
			look.iconColor, wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
			fonts, debugRoot+".icon")
	}

	titleEl := wenyi.NewText(header, currentTitle,
		wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexGrow(1).FlexShrink(1),
		roleStyle(Subtitle2, p.Foreground1, fonts))
	setElementDebugName(titleEl, debugRoot+".title")
	_ = titleEl.SetVisible(currentTitle != "")

	var closeBtn *wenyi.Element
	if closeButton {
		closeBtn = k.IconButton(header, IconDismiss, ButtonSubtle, SizeSmall,
			Width(metrics.CloseSize), Height(metrics.CloseSize),
			DebugName(debugRoot+".close"),
			OnClick(func(*wenyi.Element) {
				closeInternal(true, TeachingTipDismissedByClose, true, 0)
			}))
		_ = closeBtn.SetA11y(wenyi.A11yRoleButton, closeLabel, "")
	}

	stepEl := wenyi.NewText(surface, "",
		wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100),
		roleStyle(Caption1, p.Foreground2, fonts))
	setElementDebugName(stepEl, debugRoot+".step")
	_ = stepEl.SetVisible(false)

	bodyEl := wenyi.NewText(surface, currentBody,
		wenyi.NewStyle().Display(wenyi.DisplayBlock).WidthPercent(100),
		roleStyle(Body1, p.Foreground1, fonts))
	setElementDebugName(bodyEl, debugRoot+".body")
	_ = bodyEl.SetVisible(currentBody != "")

	var primaryBtn, secondaryBtn *wenyi.Element
	if props.PrimaryText != "" || props.SecondaryText != "" {
		actions := wenyi.NewRow(surface, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyEnd).
			Gap(SpacingS).
			WidthPercent(100).
			FlexShrink(0))
		setElementDebugName(actions, debugRoot+".actions")
		if props.SecondaryText != "" {
			secondaryBtn = k.Button(actions, props.SecondaryText, ButtonSecondary, SizeMedium,
				DebugName(debugRoot+".secondary"),
				OnClick(func(*wenyi.Element) {
					if !open {
						return
					}
					if props.OnSecondary != nil {
						props.OnSecondary()
					}
					if open && closeOnSecondary {
						closeInternal(true, TeachingTipDismissedBySecondary, true, 0)
					}
				}))
		}
		if props.PrimaryText != "" {
			primaryBtn = k.Button(actions, props.PrimaryText, ButtonPrimary, SizeMedium,
				DebugName(debugRoot+".primary"),
				OnClick(func(*wenyi.Element) {
					if !open {
						return
					}
					if props.OnPrimary != nil {
						props.OnPrimary()
					}
					if open && closeOnPrimary {
						closeInternal(true, TeachingTipDismissedByPrimary, true, 0)
					}
				}))
		}
	}

	stepText := func() string {
		if props.StepLabel != "" {
			return props.StepLabel
		}
		if stepCount > 0 {
			return itoa(stepIndex+1) + " of " + itoa(stepCount)
		}
		return ""
	}
	updateStepVisual := func() {
		if stepEl == nil || !stepEl.Valid() {
			return
		}
		text := stepText()
		_ = stepEl.SetText(text)
		_ = stepEl.SetVisible(text != "")
	}
	updateStepVisual()
	updateSurfaceA11y()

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
		rootEl           *wenyi.Element
		currentAnchor    = props.Anchor
		pointX           = props.PointX
		pointY           = props.PointY
		hasPoint         = props.hasPoint
		preferredPlace   = placement
		resolvedPlace    = placement
		cornerValue      = corner
		resolvedCorner   TeachingTipCorner
		arrowEnabledCur  = arrowEnabled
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
		onDismissCb      = props.OnDismiss
		reposition       func() error
		repositioning    bool
		enforcingFocus   bool
		trapRefreshing   bool
		showInternal     func(anchor *wenyi.Element, usePoint bool, px, py float32, useCorner bool, corner TeachingTipCorner, op string) error
		setupScrollSubs  func()
		clearSubs        func()
		trapOutside      func()
		focusInside      func()
		drawArrow        func(placement TeachingTipPosition)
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

	drawArrow = func(finalPlacement TeachingTipPosition) {
		if arrowCanvas == nil {
			return
		}
		var p0, p1, p2 [2]float32
		switch finalPlacement {
		case TeachingTipTop:
			p0 = [2]float32{0, 0}
			p1 = [2]float32{arrowSize * 0.5, arrowSize}
			p2 = [2]float32{arrowSize, 0}
		case TeachingTipLeft:
			p0 = [2]float32{arrowSize, 0}
			p1 = [2]float32{0, arrowSize * 0.5}
			p2 = [2]float32{arrowSize, arrowSize}
		case TeachingTipRight:
			p0 = [2]float32{0, arrowSize * 0.5}
			p1 = [2]float32{arrowSize, 0}
			p2 = [2]float32{arrowSize, arrowSize}
		default: // Bottom arrow on top edge points up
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
				d.BeginPath()
				if finalPlacement == TeachingTipRight {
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
		for _, preferred := range []*wenyi.Element{primaryBtn, secondaryBtn, closeBtn} {
			if preferred != nil && preferred.Valid() && preferred.Focusable() && preferred.Enabled() && popoverElementVisible(preferred) {
				_ = preferred.Focus()
				return
			}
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
			rootEl = findSceneRoot(root)
		}
		if rootEl == nil || !rootEl.Valid() {
			return &wenyi.Error{Op: "fluent.TeachingTip.Reposition", Status: wenyi.StatusInvalidState, Message: "teaching tip is not attached to a scene"}
		}
		viewport, err := rootEl.Layout()
		if err != nil || viewport.W <= 0 || viewport.H <= 0 {
			return &wenyi.Error{Op: "fluent.TeachingTip.Reposition", Status: wenyi.StatusInvalidState, Message: "teaching tip scene is not laid out"}
		}
		cornerMode := !(currentAnchor != nil && currentAnchor.Valid()) && !hasPoint
		var anchorRect wenyi.Rect
		if !cornerMode {
			if currentAnchor != nil && currentAnchor.Valid() {
				rect, err := currentAnchor.Layout()
				if err != nil {
					return err
				}
				anchorRect = rect
			} else {
				anchorRect = wenyi.Rect{X: pointX, Y: pointY}
			}
		}
		surfaceW := width
		if maxWidth > 0 && surfaceW > maxWidth {
			surfaceW = maxWidth
		}
		surfaceH := float32(0)
		if props.Height > 0 {
			surfaceH = props.Height
		} else if rect, err := surface.Layout(); err == nil {
			surfaceH = rect.H
		}
		if surfaceH <= 0 {
			surfaceH = 120
		}
		availW := viewport.W - 2*popoverViewportMargin
		availH := viewport.H - 2*popoverViewportMargin
		constrainH := false
		if availW > 0 && surfaceW > availW {
			surfaceW = availW
		}
		if availH > 0 && surfaceH > availH {
			surfaceH = availH
			constrainH = true
		}
		var x, y float32
		if cornerMode {
			resolvedCorner = normalizeTeachingTipCorner(cornerValue)
			resolvedPlace = preferredPlace
			switch resolvedCorner {
			case TeachingTipTopLeft:
				x = viewport.X + popoverViewportMargin
				y = viewport.Y + popoverViewportMargin
			case TeachingTipBottomLeft:
				x = viewport.X + popoverViewportMargin
				y = viewport.Y + viewport.H - popoverViewportMargin - surfaceH
			case TeachingTipBottomRight:
				x = viewport.X + viewport.W - popoverViewportMargin - surfaceW
				y = viewport.Y + viewport.H - popoverViewportMargin - surfaceH
			default: // TopRight
				x = viewport.X + viewport.W - popoverViewportMargin - surfaceW
				y = viewport.Y + popoverViewportMargin
			}
			x = popoverClamp(x, viewport.X+popoverViewportMargin, viewport.X+viewport.W-popoverViewportMargin-surfaceW)
			y = popoverClamp(y, viewport.Y+popoverViewportMargin, viewport.Y+viewport.H-popoverViewportMargin-surfaceH)
		} else {
			resolvedCorner = ""
			gap := offset
			if arrowEnabledCur {
				gap += arrowSize
			}
			topSpace := anchorRect.Y - viewport.Y - popoverViewportMargin
			bottomSpace := viewport.Y + viewport.H - (anchorRect.Y + anchorRect.H) - popoverViewportMargin
			leftSpace := anchorRect.X - viewport.X - popoverViewportMargin
			rightSpace := viewport.X + viewport.W - (anchorRect.X + anchorRect.W) - popoverViewportMargin
			finalPlacement := preferredPlace
			switch preferredPlace {
			case TeachingTipTop:
				if topSpace < gap+surfaceH && bottomSpace > topSpace {
					finalPlacement = TeachingTipBottom
				}
			case TeachingTipBottom:
				if bottomSpace < gap+surfaceH && topSpace > bottomSpace {
					finalPlacement = TeachingTipTop
				}
			case TeachingTipLeft:
				if leftSpace < gap+surfaceW && rightSpace > leftSpace {
					finalPlacement = TeachingTipRight
				}
			case TeachingTipRight:
				if rightSpace < gap+surfaceW && leftSpace > rightSpace {
					finalPlacement = TeachingTipLeft
				}
			}
			resolvedPlace = finalPlacement
			switch finalPlacement {
			case TeachingTipTop:
				x = anchorRect.X + anchorRect.W*0.5 - surfaceW*0.5
				y = anchorRect.Y - gap - surfaceH
			case TeachingTipLeft:
				x = anchorRect.X - gap - surfaceW
				y = anchorRect.Y + anchorRect.H*0.5 - surfaceH*0.5
			case TeachingTipRight:
				x = anchorRect.X + anchorRect.W + gap
				y = anchorRect.Y + anchorRect.H*0.5 - surfaceH*0.5
			default:
				x = anchorRect.X + anchorRect.W*0.5 - surfaceW*0.5
				y = anchorRect.Y + anchorRect.H + gap
			}
			x = popoverClamp(x, viewport.X+popoverViewportMargin, viewport.X+viewport.W-popoverViewportMargin-surfaceW)
			y = popoverClamp(y, viewport.Y+popoverViewportMargin, viewport.Y+viewport.H-popoverViewportMargin-surfaceH)
		}
		style := surfaceBaseStyle.Left(x - viewport.X).Top(y - viewport.Y).Width(surfaceW)
		if props.Height > 0 || constrainH {
			style = style.Height(surfaceH)
		}
		_ = surface.SetStyle(style)
		placedRect = wenyi.Rect{X: x, Y: y, W: surfaceW, H: surfaceH}

		if !cornerMode && arrowEnabledCur && arrowCanvas != nil {
			arrowX, arrowY := x, y
			inset := radius + 2
			switch resolvedPlace {
			case TeachingTipTop:
				center := anchorRect.X + anchorRect.W*0.5 - x - arrowSize*0.5
				center = popoverClamp(center, inset, surfaceW-inset-arrowSize)
				arrowX = x + center
				arrowY = y + surfaceH - 1
			case TeachingTipLeft:
				center := anchorRect.Y + anchorRect.H*0.5 - y - arrowSize*0.5
				center = popoverClamp(center, inset, surfaceH-inset-arrowSize)
				arrowX = x + surfaceW - 1
				arrowY = y + center
			case TeachingTipRight:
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
			drawArrow(resolvedPlace)
			_ = arrow.SetVisible(true)
		} else if arrow != nil && arrow.Valid() {
			_ = arrow.SetVisible(false)
		}
		return nil
	}

	closeInternal = func(dismissed bool, reason TeachingTipDismissReason, restore bool, clickedTarget uint64) {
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
		if arrow != nil && arrow.Valid() {
			_ = arrow.SetVisible(false)
		}
		placedRect = wenyi.Rect{}
		resolvedCorner = ""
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
		if dismissed {
			if onDismissedCb != nil {
				onDismissedCb(reason)
			}
			if onDismissCb != nil {
				onDismissCb()
			}
		}
	}

	showInternal = func(anchor *wenyi.Element, usePoint bool, px, py float32, useCorner bool, corner TeachingTipCorner, op string) error {
		if open {
			if useCorner {
				currentAnchor = nil
				hasPoint = false
				cornerValue = normalizeTeachingTipCorner(corner)
			} else if anchor != nil && anchor.Valid() {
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
		if useCorner {
			currentAnchor = nil
			hasPoint = false
			cornerValue = normalizeTeachingTipCorner(corner)
		} else if anchor != nil && anchor.Valid() {
			currentAnchor = anchor
			hasPoint = false
		} else if usePoint {
			currentAnchor = nil
			pointX = px
			pointY = py
			hasPoint = true
		}
		rootEl = findSceneRoot(root)
		if rootEl == nil || !rootEl.Valid() {
			return &wenyi.Error{Op: op, Status: wenyi.StatusInvalidState, Message: "teaching tip is not attached to a scene"}
		}
		viewport, err := rootEl.Layout()
		if err != nil || viewport.W <= 0 || viewport.H <= 0 {
			return &wenyi.Error{Op: op, Status: wenyi.StatusInvalidState, Message: "teaching tip scene is not laid out"}
		}
		restoreEl = findFocusedElement(rootEl)
		if restoreEl == nil && currentAnchor != nil && currentAnchor.Valid() {
			restoreEl = currentAnchor
		}
		_ = rootEl.Add(surface)
		_ = rootEl.Add(arrow)
		restoreVisibility(surfaceVis)
		_ = surface.SetVisible(true)
		open = true
		if err := reposition(); err != nil {
			open = false
			surfaceVis = captureVisibility()
			hideElementTree(surface)
			_ = surface.SetVisible(false)
			_ = arrow.SetVisible(false)
			restoreEl = nil
			return err
		}
		overlayReg = registerOverlay(rootEl, surface)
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
			if currentAnchor != nil && currentAnchor.Valid() {
				if ar, err := currentAnchor.Layout(); err == nil && pointInRect(ev.PointerX, ev.PointerY, ar) {
					return
				}
			}
			if targetInNewerOverlay(rootEl, overlayReg, ev.Target) || hasNewerOverlay(rootEl, overlayReg) {
				return
			}
			if lightDismiss && outsideClick {
				closeInternal(true, TeachingTipDismissedByLightDismiss, false, ev.Target)
				return
			}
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
				closeInternal(true, TeachingTipDismissedByEscape, true, 0)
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

	updateStepCallbacks := func(prevIndex, prevCount int) {
		if stepIndex != prevIndex || stepCount != prevCount {
			if props.OnStepChange != nil {
				props.OnStepChange(stepIndex, stepCount)
			}
		}
	}

	ctrl := &TeachingTipController{
		openFn: func() bool { return open },
		showFn: func() error {
			return showInternal(nil, false, 0, 0, false, cornerValue, "fluent.TeachingTip.Show")
		},
		showForFn: func(anchor *wenyi.Element) error {
			if anchor == nil || !anchor.Valid() {
				return &wenyi.Error{Op: "fluent.TeachingTip.ShowFor", Status: wenyi.StatusInvalidArgument, Message: "anchor element is required"}
			}
			return showInternal(anchor, false, 0, 0, false, cornerValue, "fluent.TeachingTip.ShowFor")
		},
		showAtFn: func(x, y float32) error {
			if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) || math.IsNaN(float64(y)) || math.IsInf(float64(y), 0) {
				return &wenyi.Error{Op: "fluent.TeachingTip.ShowAt", Status: wenyi.StatusInvalidArgument, Message: "point coordinates must be finite"}
			}
			return showInternal(nil, true, x, y, false, cornerValue, "fluent.TeachingTip.ShowAt")
		},
		showAtCornerFn: func(c TeachingTipCorner) error {
			return showInternal(nil, false, 0, 0, true, normalizeTeachingTipCorner(c), "fluent.TeachingTip.ShowAtCorner")
		},
		closeFn: func() error {
			closeInternal(false, "", true, 0)
			return nil
		},
		dismissFn: func() error {
			closeInternal(true, TeachingTipDismissedByProgrammatic, true, 0)
			return nil
		},
		repositionFn: func() error { return reposition() },
		placementFn:  func() TeachingTipPosition { return preferredPlace },
		resolvedFn:   func() TeachingTipPosition { return resolvedPlace },
		cornerFn:     func() TeachingTipCorner { return cornerValue },
		resolvedCornerFn: func() TeachingTipCorner {
			return resolvedCorner
		},
		setPlacementFn: func(next TeachingTipPosition) {
			preferredPlace = normalizePopoverPosition(next)
			if open {
				_ = reposition()
			}
		},
		setCornerFn: func(next TeachingTipCorner) {
			cornerValue = normalizeTeachingTipCorner(next)
			if open {
				_ = reposition()
			}
		},
		setArrowFn: func(v bool) {
			arrowEnabledCur = v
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
		stepIndexFn: func() int { return stepIndex },
		stepCountFn: func() int { return stepCount },
		nextStepFn: func() bool {
			if stepCount <= 0 || stepIndex >= stepCount-1 {
				return false
			}
			prevIndex, prevCount := stepIndex, stepCount
			stepIndex++
			updateStepVisual()
			updateStepCallbacks(prevIndex, prevCount)
			if props.OnNext != nil {
				props.OnNext(stepIndex)
			}
			return true
		},
		previousStepFn: func() bool {
			if stepCount <= 0 || stepIndex <= 0 {
				return false
			}
			prevIndex, prevCount := stepIndex, stepCount
			stepIndex--
			updateStepVisual()
			updateStepCallbacks(prevIndex, prevCount)
			if props.OnPrevious != nil {
				props.OnPrevious(stepIndex)
			}
			return true
		},
		setStepFn: func(index, count int) {
			if count < 0 {
				count = 0
			}
			if count == 0 {
				index = 0
			} else {
				if index < 0 {
					index = 0
				}
				if index >= count {
					index = count - 1
				}
			}
			prevIndex, prevCount := stepIndex, stepCount
			stepIndex, stepCount = index, count
			updateStepVisual()
			updateStepCallbacks(prevIndex, prevCount)
		},
		setTitleFn: func(title string) {
			currentTitle = title
			if titleEl != nil && titleEl.Valid() {
				_ = titleEl.SetText(title)
				_ = titleEl.SetVisible(title != "")
			}
			updateSurfaceA11y()
		},
		setBodyFn: func(body string) {
			currentBody = body
			if bodyEl != nil && bodyEl.Valid() {
				_ = bodyEl.SetText(body)
				_ = bodyEl.SetVisible(body != "")
			}
			updateSurfaceA11y()
		},
	}
	wrapper.surface = surface
	wrapper.arrow = arrow
	wrapper.ctrl = ctrl
	if props.OnReady != nil {
		props.OnReady(ctrl)
	}
	if props.Open {
		_ = showInternal(nil, false, 0, 0, false, cornerValue, "fluent.TeachingTip.Open")
	}
	return wrapper
}
