// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"math"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func popoverAnchorAt(t *testing.T, root *wenyi.Element, label string, x, y, w, h float32) *wenyi.Element {
	t.Helper()
	el := wenyi.NewButton(root, label,
		wenyi.NewStyle().Absolute().Left(x).Top(y).Width(w).Height(h),
		wenyi.NewTextStyle())
	if el == nil || !el.Valid() {
		t.Fatalf("anchor %s is invalid", label)
	}
	_ = el.SetDebugName("anchor." + label)
	return el
}

func popoverNear(a, b float32) bool {
	return math.Abs(float64(a-b)) <= 0.75
}

func TestPopoverPlacementsArrowPointAndFlyoutAlias(t *testing.T) {
	app := newTestApp(t, 640, 480)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 480)
	root := resetRoot(t, win, p.Background2)

	center := popoverAnchorAt(t, root, "center", 280, 224, 80, 32)
	topAnchor := popoverAnchorAt(t, root, "top", 300, 6, 60, 24)
	bottomAnchor := popoverAnchorAt(t, root, "bottom", 300, 448, 60, 24)
	rightAnchor := popoverAnchorAt(t, root, "right", 590, 220, 40, 32)
	leftAnchor := popoverAnchorAt(t, root, "left", 6, 220, 40, 32)

	contentCalls := 0
	var ctrl *fluent.PopoverController
	pop := kit.Popover(root,
		fluent.PopoverAnchor(center),
		fluent.PopoverContent(func(content *wenyi.Element) {
			contentCalls++
			kit.Button(content, "Apply", fluent.Width(140), fluent.DebugName("pop.apply"))
		}),
		fluent.PopoverLabel("Details"),
		fluent.PopoverOffset(8),
		fluent.PopoverControl(func(c *fluent.PopoverController) { ctrl = c }),
		fluent.DebugName("pop.main"),
	)
	if ctrl == nil {
		t.Fatal("PopoverControl did not receive a controller")
	}
	if contentCalls != 1 {
		t.Fatalf("content builder called %d times, want 1", contentCalls)
	}
	if got := pop.Element().DebugName(); got != "pop.main" {
		t.Fatalf("popover root debug name = %q, want pop.main", got)
	}
	if pop.Open() {
		t.Fatal("popover should start closed")
	}
	if err := pop.Show(); err == nil {
		t.Fatal("Show before layout should fail with a structured error")
	}
	commit(t, win)
	if debugVisibleByName(t, win, "pop.main.surface") {
		t.Fatal("closed popover surface is visible")
	}
	// The hidden surface is still laid out for intrinsic measurement.
	hiddenRect := layoutOf(t, elementByDebugName(t, win, "pop.main.surface"))
	if hiddenRect.W != 166 || hiddenRect.H != 58 {
		t.Fatalf("hidden surface measured %+v, want 166x58", hiddenRect)
	}
	if err := pop.Show(); err != nil {
		t.Fatalf("Show: %v", err)
	}
	commit(t, win)
	if !pop.Open() || !debugVisibleByName(t, win, "pop.main.surface") {
		t.Fatal("Show did not open the popover surface")
	}
	if contentCalls != 1 {
		t.Fatalf("Show rebuilt content: %d calls", contentCalls)
	}
	anchorRect := layoutOf(t, center)
	surface := elementByDebugName(t, win, "pop.main.surface")
	if info, _ := surface.A11y(); info.Role != wenyi.A11yRoleGroup || info.Name != "Details" {
		t.Fatalf("surface a11y = %+v, want Group/Details", info)
	}
	if !elementByDebugName(t, win, "pop.apply").Focused() {
		t.Fatal("auto focus did not focus the first content control")
	}

	// Bottom placement: centered below the anchor with the configured offset.
	rect := layoutOf(t, surface)
	if !popoverNear(rect.X+rect.W/2, anchorRect.X+anchorRect.W/2) ||
		!popoverNear(rect.Y, anchorRect.Y+anchorRect.H+8) {
		t.Fatalf("bottom rect %+v not centered below anchor %+v", rect, anchorRect)
	}
	if pop.ResolvedPlacement() != fluent.PopoverBottom {
		t.Fatalf("resolved placement = %q, want bottom", pop.ResolvedPlacement())
	}
	// Top placement.
	pop.SetPlacement(fluent.PopoverTop)
	commit(t, win)
	rect = layoutOf(t, surface)
	if !popoverNear(rect.X+rect.W/2, anchorRect.X+anchorRect.W/2) ||
		!popoverNear(rect.Y+rect.H, anchorRect.Y-8) {
		t.Fatalf("top rect %+v not centered above anchor %+v", rect, anchorRect)
	}
	if pop.ResolvedPlacement() != fluent.PopoverTop || pop.Placement() != fluent.PopoverTop {
		t.Fatalf("placement/resolved = %q/%q", pop.Placement(), pop.ResolvedPlacement())
	}
	// Left placement.
	pop.SetPlacement(fluent.PopoverLeft)
	commit(t, win)
	rect = layoutOf(t, surface)
	if !popoverNear(rect.X+rect.W, anchorRect.X-8) ||
		!popoverNear(rect.Y+rect.H/2, anchorRect.Y+anchorRect.H/2) {
		t.Fatalf("left rect %+v not centered left of anchor %+v", rect, anchorRect)
	}
	// Right placement.
	pop.SetPlacement(fluent.PopoverRight)
	commit(t, win)
	rect = layoutOf(t, surface)
	if !popoverNear(rect.X, anchorRect.X+anchorRect.W+8) ||
		!popoverNear(rect.Y+rect.H/2, anchorRect.Y+anchorRect.H/2) {
		t.Fatalf("right rect %+v not centered right of anchor %+v", rect, anchorRect)
	}

	// Flips at all four viewport boundaries.
	pop.SetPlacement(fluent.PopoverTop)
	if err := pop.ShowFor(topAnchor); err != nil {
		t.Fatalf("ShowFor topAnchor: %v", err)
	}
	commit(t, win)
	topRect := layoutOf(t, topAnchor)
	rect = layoutOf(t, surface)
	if pop.ResolvedPlacement() != fluent.PopoverBottom || !popoverNear(rect.Y, topRect.Y+topRect.H+8) {
		t.Fatalf("top flip resolved=%q rect=%+v anchor=%+v", pop.ResolvedPlacement(), rect, topRect)
	}
	pop.SetPlacement(fluent.PopoverBottom)
	if err := pop.ShowFor(bottomAnchor); err != nil {
		t.Fatalf("ShowFor bottomAnchor: %v", err)
	}
	commit(t, win)
	bottomRect := layoutOf(t, bottomAnchor)
	rect = layoutOf(t, surface)
	if pop.ResolvedPlacement() != fluent.PopoverTop || !popoverNear(rect.Y+rect.H, bottomRect.Y-8) {
		t.Fatalf("bottom flip resolved=%q rect=%+v anchor=%+v", pop.ResolvedPlacement(), rect, bottomRect)
	}
	pop.SetPlacement(fluent.PopoverRight)
	if err := pop.ShowFor(rightAnchor); err != nil {
		t.Fatalf("ShowFor rightAnchor: %v", err)
	}
	commit(t, win)
	rightRect := layoutOf(t, rightAnchor)
	rect = layoutOf(t, surface)
	if pop.ResolvedPlacement() != fluent.PopoverLeft || !popoverNear(rect.X+rect.W, rightRect.X-8) {
		t.Fatalf("right flip resolved=%q rect=%+v anchor=%+v", pop.ResolvedPlacement(), rect, rightRect)
	}
	pop.SetPlacement(fluent.PopoverLeft)
	if err := pop.ShowFor(leftAnchor); err != nil {
		t.Fatalf("ShowFor leftAnchor: %v", err)
	}
	commit(t, win)
	leftRect := layoutOf(t, leftAnchor)
	rect = layoutOf(t, surface)
	if pop.ResolvedPlacement() != fluent.PopoverRight || !popoverNear(rect.X, leftRect.X+leftRect.W+8) {
		t.Fatalf("left flip resolved=%q rect=%+v anchor=%+v", pop.ResolvedPlacement(), rect, leftRect)
	}
	// All flipped surfaces remain inside the work area.
	if rect.X < 8 || rect.Y < 8 || rect.X+rect.W > 640-8+0.5 || rect.Y+rect.H > 480-8+0.5 {
		t.Fatalf("flipped popover %+v escaped work area", rect)
	}
	if err := pop.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// Optional arrow sits between the anchor and the surface and follows flips.
	var arrowCtrl *fluent.PopoverController
	arrowPop := kit.Popover(root,
		fluent.PopoverAnchor(center),
		fluent.PopoverContent(func(content *wenyi.Element) {
			kit.Text(content, "Arrow body", fluent.Width(120))
		}),
		fluent.PopoverArrow(true),
		fluent.PopoverOffset(8),
		fluent.PopoverPlacement(fluent.PopoverBottom),
		fluent.PopoverControl(func(c *fluent.PopoverController) { arrowCtrl = c }),
		fluent.DebugName("pop.arrow"),
	)
	commit(t, win)
	if arrowCtrl == nil {
		t.Fatal("arrow controller missing")
	}
	if err := arrowPop.Show(); err != nil {
		t.Fatalf("arrow Show: %v", err)
	}
	commit(t, win)
	if !debugVisibleByName(t, win, "pop.arrow.arrow") {
		t.Fatal("arrow is not visible")
	}
	arrowSurface := layoutOf(t, elementByDebugName(t, win, "pop.arrow.surface"))
	arrowRect := layoutOf(t, elementByDebugName(t, win, "pop.arrow.arrow"))
	if !popoverNear(arrowSurface.Y, anchorRect.Y+anchorRect.H+8+10) {
		t.Fatalf("arrow surface Y=%v, want %v", arrowSurface.Y, anchorRect.Y+anchorRect.H+8+10)
	}
	if !popoverNear(arrowRect.X+arrowRect.W/2, anchorRect.X+anchorRect.W/2) ||
		!popoverNear(arrowRect.Y, arrowSurface.Y-10+1) {
		t.Fatalf("bottom arrow rect %+v not attached to surface %+v", arrowRect, arrowSurface)
	}
	arrowPop.SetPlacement(fluent.PopoverTop)
	commit(t, win)
	arrowSurface = layoutOf(t, elementByDebugName(t, win, "pop.arrow.surface"))
	arrowRect = layoutOf(t, elementByDebugName(t, win, "pop.arrow.arrow"))
	if !popoverNear(arrowSurface.Y+arrowSurface.H, anchorRect.Y-8-10) ||
		!popoverNear(arrowRect.Y, arrowSurface.Y+arrowSurface.H-1) {
		t.Fatalf("top arrow surface=%+v arrow=%+v anchor=%+v", arrowSurface, arrowRect, anchorRect)
	}
	arrowPop.SetArrow(false)
	commit(t, win)
	if debugVisibleByName(t, win, "pop.arrow.arrow") {
		t.Fatal("SetArrow(false) did not hide the arrow")
	}
	if err := arrowPop.Close(); err != nil {
		t.Fatalf("arrow Close: %v", err)
	}

	// Point anchor and ShowAt/ShowFor switching.
	var pointCtrl *fluent.PopoverController
	pointPop := kit.Popover(root,
		fluent.PopoverPoint(120, 160),
		fluent.PopoverContent(func(content *wenyi.Element) {
			kit.Button(content, "Point", fluent.Width(100))
		}),
		fluent.PopoverControl(func(c *fluent.PopoverController) { pointCtrl = c }),
		fluent.DebugName("pop.point"),
	)
	commit(t, win)
	if pointCtrl == nil {
		t.Fatal("point controller missing")
	}
	if err := pointPop.Show(); err != nil {
		t.Fatalf("point Show: %v", err)
	}
	commit(t, win)
	pointSurface := layoutOf(t, elementByDebugName(t, win, "pop.point.surface"))
	if !popoverNear(pointSurface.Y, 160+8) || !popoverNear(pointSurface.X+pointSurface.W/2, 120) {
		t.Fatalf("point surface %+v, want centered at x=120 y=168", pointSurface)
	}
	if err := pointPop.ShowAt(520, 300); err != nil {
		t.Fatalf("ShowAt: %v", err)
	}
	commit(t, win)
	pointSurface = layoutOf(t, elementByDebugName(t, win, "pop.point.surface"))
	if !popoverNear(pointSurface.Y, 308) || pointSurface.X+pointSurface.W > 640-8+0.5 {
		t.Fatalf("ShowAt surface %+v, want y=308 clamped inside viewport", pointSurface)
	}
	if err := pointPop.ShowFor(center); err != nil {
		t.Fatalf("ShowFor center: %v", err)
	}
	commit(t, win)
	pointSurface = layoutOf(t, elementByDebugName(t, win, "pop.point.surface"))
	if !popoverNear(pointSurface.Y, anchorRect.Y+anchorRect.H+8) {
		t.Fatalf("ShowFor center surface %+v, want below center anchor", pointSurface)
	}
	if err := pointPop.ShowAt(float32(math.NaN()), 0); err == nil {
		t.Fatal("ShowAt NaN did not fail")
	}
	if err := pointPop.Close(); err != nil {
		t.Fatalf("point Close: %v", err)
	}

	// Flyout is an alias with its own component debug name.
	var flyoutCtrl *fluent.PopoverController
	flyout := kit.Flyout(root,
		fluent.PopoverAnchor(center),
		fluent.PopoverContent(func(content *wenyi.Element) {
			kit.Text(content, "Flyout text")
		}),
		fluent.PopoverPlacement(fluent.FlyoutTop),
		fluent.PopoverControl(func(c *fluent.PopoverController) { flyoutCtrl = c }),
	)
	if flyout.Element().DebugName() != "fluent.flyout" {
		t.Fatalf("flyout default debug name = %q, want fluent.flyout", flyout.Element().DebugName())
	}
	commit(t, win)
	if flyoutCtrl == nil {
		t.Fatal("flyout controller missing")
	}
	if err := flyout.Show(); err != nil {
		t.Fatalf("flyout Show: %v", err)
	}
	commit(t, win)
	if !debugVisibleByName(t, win, "fluent.flyout.surface") {
		t.Fatal("flyout surface not visible")
	}
	if flyout.ResolvedPlacement() != fluent.FlyoutTop {
		t.Fatalf("flyout placement = %q, want top", flyout.ResolvedPlacement())
	}
	_ = flyout.Close()

	// Compact PopoverMetrics tighten chrome/offset/arrow geometry.
	compactKit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	compact := compactKit.Design().Metrics.Popover
	comfortable := fluent.WinUIMetrics().Popover
	if comfortable.Padding != 12 || comfortable.Radius != 8 || comfortable.Offset != 8 || comfortable.ArrowSize != 10 {
		t.Fatalf("comfortable PopoverMetrics = %+v", comfortable)
	}
	if compact.Padding != 8 || compact.Radius != 6 || compact.Offset != 6 || compact.ArrowSize != 8 {
		t.Fatalf("compact PopoverMetrics = %+v", compact)
	}
	if compact.Padding >= comfortable.Padding || compact.Radius >= comfortable.Radius ||
		compact.Offset >= comfortable.Offset || compact.ArrowSize >= comfortable.ArrowSize {
		t.Fatalf("compact PopoverMetrics %+v not tighter than comfortable %+v", compact, comfortable)
	}
}

func TestPopoverPoliciesFocusTrapModalNestedResizeAndScroll(t *testing.T) {
	app := newTestApp(t, 760, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 600)
	root := resetRoot(t, win, p.Background2)
	row := kit.Row(root, fluent.Padding(16), fluent.Gap(8), fluent.AlignItems(wenyi.AlignCenter))
	before := kit.Button(row, "Before", fluent.DebugName("pol.before"))
	trigger := kit.Button(row, "Trigger", fluent.DebugName("pol.trigger"))
	after := kit.Button(row, "After", fluent.DebugName("pol.after"))

	var opens, closes, dismissed int
	var openChanges []bool
	var ctrl *fluent.PopoverController
	pop := kit.Popover(row,
		fluent.PopoverAnchor(trigger),
		fluent.PopoverContent(func(content *wenyi.Element) {
			kit.Button(content, "First", fluent.Width(120), fluent.DebugName("pol.first"))
			kit.Button(content, "Second", fluent.Width(120), fluent.DebugName("pol.second"))
		}),
		fluent.PopoverLabel("Policies"),
		fluent.PopoverOnOpen(func() { opens++ }),
		fluent.PopoverOnClose(func() { closes++ }),
		fluent.PopoverOnOpenChange(func(open bool) { openChanges = append(openChanges, open) }),
		fluent.PopoverOnDismissed(func() { dismissed++ }),
		fluent.PopoverControl(func(c *fluent.PopoverController) { ctrl = c }),
		fluent.DebugName("pop.pol"),
	)
	if ctrl == nil {
		t.Fatal("controller missing")
	}
	commit(t, win)
	if err := trigger.Focus(); err != nil {
		t.Fatalf("trigger.Focus: %v", err)
	}
	commit(t, win)
	if err := ctrl.Show(); err != nil {
		t.Fatalf("Show: %v", err)
	}
	commit(t, win)
	if !pop.Open() || opens != 1 || closes != 0 || dismissed != 0 ||
		len(openChanges) != 1 || !openChanges[0] {
		t.Fatalf("open state=%v opens=%d closes=%d dismissed=%d changes=%v",
			pop.Open(), opens, closes, dismissed, openChanges)
	}
	if !debugVisibleByName(t, win, "pop.pol.surface") || debugVisibleByName(t, win, "pop.pol.scrim") {
		t.Fatal("non-modal surface/scrim visibility wrong")
	}
	if !elementByDebugName(t, win, "pol.first").Focused() {
		t.Fatal("first content control is not focused")
	}
	if info, _ := elementByDebugName(t, win, "pop.pol.surface").A11y(); info.Role != wenyi.A11yRoleGroup {
		t.Fatalf("non-modal surface role = %v, want Group", info.Role)
	}

	// Outside click on the After control dismisses and leaves focus on it.
	clickElement(t, win, after)
	if pop.Open() || closes != 1 || dismissed != 1 || openChanges[len(openChanges)-1] {
		t.Fatalf("outside click open=%v closes=%d dismissed=%d changes=%v", pop.Open(), closes, dismissed, openChanges)
	}
	if !after.Focused() {
		t.Fatal("outside click did not leave focus on the clicked control")
	}

	// Reopen and Escape: dismisses and restores focus to the trigger.
	if err := trigger.Focus(); err != nil {
		t.Fatalf("trigger.Focus reopen: %v", err)
	}
	if err := ctrl.Show(); err != nil {
		t.Fatalf("Show reopen: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 27, 0)
	commit(t, win)
	if pop.Open() || closes != 2 || dismissed != 2 || !trigger.Focused() {
		t.Fatalf("Escape open=%v closes=%d dismissed=%d focus=%v", pop.Open(), closes, dismissed, trigger.Focused())
	}

	// Close() emits close/open-change but not dismissed; Dismiss() emits all.
	if err := ctrl.Show(); err != nil {
		t.Fatalf("Show close: %v", err)
	}
	commit(t, win)
	if err := pop.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if pop.Open() || closes != 3 || dismissed != 2 || !trigger.Focused() {
		t.Fatalf("Close open=%v closes=%d dismissed=%d focus=%v", pop.Open(), closes, dismissed, trigger.Focused())
	}
	if err := ctrl.Show(); err != nil {
		t.Fatalf("Show dismiss: %v", err)
	}
	commit(t, win)
	if err := pop.Dismiss(); err != nil {
		t.Fatalf("Dismiss: %v", err)
	}
	if pop.Open() || closes != 4 || dismissed != 3 {
		t.Fatalf("Dismiss open=%v closes=%d dismissed=%d", pop.Open(), closes, dismissed)
	}

	// Escape disabled: Escape keeps it open; outside click still dismisses.
	var escCtrl *fluent.PopoverController
	var escDismissed int
	noEsc := kit.Popover(row,
		fluent.PopoverAnchor(trigger),
		fluent.PopoverContent(func(content *wenyi.Element) {
			kit.Button(content, "NoEsc", fluent.Width(110), fluent.DebugName("pol.noesc.btn"))
		}),
		fluent.PopoverCloseOnEscape(false),
		fluent.PopoverOnDismissed(func() { escDismissed++ }),
		fluent.PopoverControl(func(c *fluent.PopoverController) { escCtrl = c }),
		fluent.DebugName("pop.noesc"),
	)
	commit(t, win)
	if err := trigger.Focus(); err != nil {
		t.Fatalf("trigger.Focus noEsc: %v", err)
	}
	if err := noEsc.Show(); err != nil {
		t.Fatalf("noEsc Show: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 27, 0)
	commit(t, win)
	if !noEsc.Open() {
		t.Fatal("Escape closed a popover with CloseOnEscape(false)")
	}
	dialogClickAt(t, win, 730, 570)
	if noEsc.Open() || escDismissed != 1 {
		t.Fatalf("noEsc outside click open=%v dismissed=%d", noEsc.Open(), escDismissed)
	}
	_ = escCtrl

	// Outside click disabled: outside click keeps it open; Escape closes.
	var outDismissed int
	noOutside := kit.Popover(row,
		fluent.PopoverAnchor(trigger),
		fluent.PopoverContent(func(content *wenyi.Element) {
			kit.Button(content, "NoOut", fluent.Width(110), fluent.DebugName("pol.noout.btn"))
		}),
		fluent.PopoverOutsideClick(false),
		fluent.PopoverOnDismissed(func() { outDismissed++ }),
		fluent.DebugName("pop.noout"),
	)
	commit(t, win)
	if err := trigger.Focus(); err != nil {
		t.Fatalf("trigger.Focus noOut: %v", err)
	}
	if err := noOutside.Show(); err != nil {
		t.Fatalf("noOutside Show: %v", err)
	}
	commit(t, win)
	dialogClickAt(t, win, 730, 570)
	if !noOutside.Open() {
		t.Fatal("outside click closed a popover with OutsideClick(false)")
	}
	injectKey(t, win, 27, 0)
	commit(t, win)
	if noOutside.Open() || outDismissed != 1 {
		t.Fatalf("noOutside Escape open=%v dismissed=%d", noOutside.Open(), outDismissed)
	}

	// Light dismiss disabled: neither outside click nor Escape closes; Close
	// closes without dismissal.
	var lightCloses, lightDismissed int
	var lightCtrl *fluent.PopoverController
	noLight := kit.Popover(row,
		fluent.PopoverAnchor(trigger),
		fluent.PopoverContent(func(content *wenyi.Element) {
			kit.Button(content, "NoLight", fluent.Width(110), fluent.DebugName("pol.nolight.btn"))
		}),
		fluent.PopoverLightDismiss(false),
		fluent.PopoverOnClose(func() { lightCloses++ }),
		fluent.PopoverOnDismissed(func() { lightDismissed++ }),
		fluent.PopoverControl(func(c *fluent.PopoverController) { lightCtrl = c }),
		fluent.DebugName("pop.nolight"),
	)
	commit(t, win)
	if err := trigger.Focus(); err != nil {
		t.Fatalf("trigger.Focus noLight: %v", err)
	}
	if err := noLight.Show(); err != nil {
		t.Fatalf("noLight Show: %v", err)
	}
	commit(t, win)
	dialogClickAt(t, win, 730, 570)
	if !noLight.Open() {
		t.Fatal("outside click closed a LightDismiss(false) popover")
	}
	injectKey(t, win, 27, 0)
	commit(t, win)
	if !noLight.Open() {
		t.Fatal("Escape closed a LightDismiss(false) popover")
	}
	if err := lightCtrl.Close(); err != nil {
		t.Fatalf("noLight Close: %v", err)
	}
	if noLight.Open() || lightCloses != 1 || lightDismissed != 0 {
		t.Fatalf("noLight Close open=%v closes=%d dismissed=%d", noLight.Open(), lightCloses, lightDismissed)
	}

	// RestoreFocus(false) does not return focus to the trigger.
	noRestore := kit.Popover(row,
		fluent.PopoverAnchor(trigger),
		fluent.PopoverContent(func(content *wenyi.Element) {
			kit.Button(content, "NoRestore", fluent.Width(110), fluent.DebugName("pol.norestore.btn"))
		}),
		fluent.PopoverRestoreFocus(false),
		fluent.DebugName("pop.norestore"),
	)
	commit(t, win)
	if err := trigger.Focus(); err != nil {
		t.Fatalf("trigger.Focus noRestore: %v", err)
	}
	if err := noRestore.Show(); err != nil {
		t.Fatalf("noRestore Show: %v", err)
	}
	commit(t, win)
	if err := noRestore.Close(); err != nil {
		t.Fatalf("noRestore Close: %v", err)
	}
	commit(t, win)
	if trigger.Focused() {
		t.Fatal("RestoreFocus(false) returned focus to the trigger")
	}

	// AutoFocus(false) leaves focus on the trigger.
	autoOff := kit.Popover(row,
		fluent.PopoverAnchor(trigger),
		fluent.PopoverContent(func(content *wenyi.Element) {
			kit.Button(content, "AutoOff", fluent.Width(110), fluent.DebugName("pol.autooff.btn"))
		}),
		fluent.PopoverAutoFocus(false),
		fluent.DebugName("pop.autooff"),
	)
	commit(t, win)
	if err := trigger.Focus(); err != nil {
		t.Fatalf("trigger.Focus autoOff: %v", err)
	}
	if err := autoOff.Show(); err != nil {
		t.Fatalf("autoOff Show: %v", err)
	}
	commit(t, win)
	if !trigger.Focused() {
		t.Fatal("AutoFocus(false) moved focus into the popover")
	}
	if err := autoOff.Close(); err != nil {
		t.Fatalf("autoOff Close: %v", err)
	}

	// Focus trap: outside focus targets are disabled while open, Tab cycles
	// inside, and Escape restores outside focusability and trigger focus.
	var trapDismissed int
	var trapCtrl *fluent.PopoverController
	trapPop := kit.Popover(row,
		fluent.PopoverAnchor(trigger),
		fluent.PopoverContent(func(content *wenyi.Element) {
			kit.Button(content, "Trap First", fluent.Width(120), fluent.DebugName("pol.trap.first"))
			kit.Button(content, "Trap Second", fluent.Width(120), fluent.DebugName("pol.trap.second"))
		}),
		fluent.PopoverTrapFocus(true),
		fluent.PopoverOnDismissed(func() { trapDismissed++ }),
		fluent.PopoverControl(func(c *fluent.PopoverController) { trapCtrl = c }),
		fluent.DebugName("pop.trap"),
	)
	commit(t, win)
	if !before.Focusable() || !trigger.Focusable() || !after.Focusable() {
		t.Fatal("outside controls should start focusable")
	}
	if err := trigger.Focus(); err != nil {
		t.Fatalf("trigger.Focus trap: %v", err)
	}
	if err := trapPop.Show(); err != nil {
		t.Fatalf("trap Show: %v", err)
	}
	commit(t, win)
	trapFirst := elementByDebugName(t, win, "pol.trap.first")
	trapSecond := elementByDebugName(t, win, "pol.trap.second")
	if !trapFirst.Focused() {
		t.Fatal("trap did not focus first content control")
	}
	if before.Focusable() || trigger.Focusable() || after.Focusable() {
		t.Fatalf("trap left outside controls focusable: %v/%v/%v", before.Focusable(), trigger.Focusable(), after.Focusable())
	}
	if !trapFirst.Focusable() || !trapSecond.Focusable() {
		t.Fatal("trap disabled inside content controls")
	}
	injectKey(t, win, wenyi.KeyTab, 0)
	commit(t, win)
	if !trapSecond.Focused() {
		t.Fatal("Tab did not move to the second trapped control")
	}
	injectKey(t, win, wenyi.KeyTab, 0)
	commit(t, win)
	if !trapFirst.Focused() {
		t.Fatal("Tab did not wrap inside the focus trap")
	}
	injectKey(t, win, wenyi.KeyTab, 1) // Shift+Tab
	commit(t, win)
	if !trapSecond.Focused() {
		t.Fatal("Shift+Tab did not move backwards inside the focus trap")
	}
	injectKey(t, win, 27, 0)
	commit(t, win)
	if trapPop.Open() || trapDismissed != 1 || !trigger.Focused() {
		t.Fatalf("trap Escape open=%v dismissed=%d focus=%v", trapPop.Open(), trapDismissed, trigger.Focused())
	}
	if !before.Focusable() || !trigger.Focusable() || !after.Focusable() {
		t.Fatal("trap close did not restore outside focusability")
	}
	_ = trapCtrl

	// Trap with no focusable content focuses the surface and keeps Tab there.
	var emptyCtrl *fluent.PopoverController
	emptyTrap := kit.Popover(row,
		fluent.PopoverAnchor(trigger),
		fluent.PopoverContent(func(content *wenyi.Element) {
			kit.Text(content, "No controls", fluent.Width(100))
		}),
		fluent.PopoverTrapFocus(true),
		fluent.PopoverControl(func(c *fluent.PopoverController) { emptyCtrl = c }),
		fluent.DebugName("pop.emptytrap"),
	)
	commit(t, win)
	if err := trigger.Focus(); err != nil {
		t.Fatalf("trigger.Focus emptyTrap: %v", err)
	}
	if err := emptyTrap.Show(); err != nil {
		t.Fatalf("emptyTrap Show: %v", err)
	}
	commit(t, win)
	emptySurface := elementByDebugName(t, win, "pop.emptytrap.surface")
	if !emptySurface.Focusable() || !emptySurface.Focused() {
		t.Fatalf("empty trap surface focusable=%v focused=%v", emptySurface.Focusable(), emptySurface.Focused())
	}
	injectKey(t, win, wenyi.KeyTab, 0)
	commit(t, win)
	if !emptySurface.Focused() {
		t.Fatal("Tab escaped an empty focus trap")
	}
	if err := emptyTrap.Close(); err != nil {
		t.Fatalf("emptyTrap Close: %v", err)
	}
	commit(t, win)
	if emptySurface.Focusable() {
		t.Fatal("empty trap left the surface focusable after close")
	}
	_ = emptyCtrl

	// Modal: scrim, Dialog role, default focus trap, outside scrim dismiss.
	var modalDismissed int
	var modalCtrl *fluent.PopoverController
	modalPop := kit.Popover(row,
		fluent.PopoverAnchor(trigger),
		fluent.PopoverContent(func(content *wenyi.Element) {
			kit.Button(content, "Modal action", fluent.Width(120), fluent.DebugName("pol.modal.btn"))
		}),
		fluent.PopoverModal(true),
		fluent.PopoverLabel("Modal details"),
		fluent.PopoverOnDismissed(func() { modalDismissed++ }),
		fluent.PopoverControl(func(c *fluent.PopoverController) { modalCtrl = c }),
		fluent.DebugName("pop.modal"),
	)
	commit(t, win)
	if err := trigger.Focus(); err != nil {
		t.Fatalf("trigger.Focus modal: %v", err)
	}
	if err := modalPop.Show(); err != nil {
		t.Fatalf("modal Show: %v", err)
	}
	commit(t, win)
	if !debugVisibleByName(t, win, "pop.modal.scrim") {
		t.Fatal("modal scrim is not visible")
	}
	if info, _ := elementByDebugName(t, win, "pop.modal.surface").A11y(); info.Role != wenyi.A11yRoleDialog || info.Name != "Modal details" {
		t.Fatalf("modal surface a11y = %+v, want Dialog/Modal details", info)
	}
	if before.Focusable() || trigger.Focusable() || after.Focusable() {
		t.Fatal("modal default focus trap did not disable outside controls")
	}
	if !elementByDebugName(t, win, "pol.modal.btn").Focused() {
		t.Fatal("modal did not focus its content")
	}
	dialogClickAt(t, win, 730, 570)
	if modalPop.Open() || modalDismissed != 1 || debugVisibleByName(t, win, "pop.modal.scrim") {
		t.Fatalf("modal scrim click open=%v dismissed=%d", modalPop.Open(), modalDismissed)
	}
	if !before.Focusable() || !trigger.Focusable() || !after.Focusable() {
		t.Fatal("modal close did not restore outside focusability")
	}
	_ = modalCtrl

	// Nested overlays with nested focus traps: Escape closes only the top
	// popover and returns focus to its anchor inside the parent.
	var child *fluent.Popover
	var parentCtrl, childCtrl *fluent.PopoverController
	var parentDismissed, childDismissed int
	parent := kit.Popover(row,
		fluent.PopoverAnchor(trigger),
		fluent.PopoverContent(func(content *wenyi.Element) {
			var btn *wenyi.Element
			btn = kit.Button(content, "Open child", fluent.Width(130),
				fluent.DebugName("pop.parent.childbtn"),
				fluent.OnClick(func(*wenyi.Element) {
					_ = child.ShowFor(btn)
				}))
		}),
		fluent.PopoverTrapFocus(true),
		fluent.PopoverOnDismissed(func() { parentDismissed++ }),
		fluent.PopoverControl(func(c *fluent.PopoverController) { parentCtrl = c }),
		fluent.DebugName("pop.parent"),
	)
	child = kit.Popover(row,
		fluent.PopoverContent(func(content *wenyi.Element) {
			kit.Button(content, "Child action", fluent.Width(120), fluent.DebugName("pop.child.btn"))
		}),
		fluent.PopoverPlacement(fluent.PopoverRight),
		fluent.PopoverTrapFocus(true),
		fluent.PopoverOnDismissed(func() { childDismissed++ }),
		fluent.PopoverControl(func(c *fluent.PopoverController) { childCtrl = c }),
		fluent.DebugName("pop.child"),
	)
	commit(t, win)
	if parentCtrl == nil || childCtrl == nil {
		t.Fatal("nested controllers missing")
	}
	if err := trigger.Focus(); err != nil {
		t.Fatalf("trigger.Focus parent: %v", err)
	}
	if err := parent.Show(); err != nil {
		t.Fatalf("parent Show: %v", err)
	}
	commit(t, win)
	childBtn := elementByDebugName(t, win, "pop.parent.childbtn")
	if !childBtn.Focused() {
		t.Fatal("parent trap did not focus the child trigger button")
	}
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if !child.Open() || !debugVisibleByName(t, win, "pop.child.surface") {
		t.Fatal("nested child popover did not open")
	}
	if !elementByDebugName(t, win, "pop.child.btn").Focused() {
		t.Fatal("child popover did not focus its content")
	}
	if childBtn.Focusable() {
		t.Fatal("child trap did not disable the parent button")
	}
	injectKey(t, win, 27, 0)
	commit(t, win)
	if child.Open() || !parent.Open() || childDismissed != 1 || parentDismissed != 0 {
		t.Fatalf("child Escape childOpen=%v parentOpen=%v childDismissed=%d parentDismissed=%d",
			child.Open(), parent.Open(), childDismissed, parentDismissed)
	}
	if !childBtn.Focused() || !childBtn.Focusable() {
		t.Fatalf("child Escape did not restore parent button focus=%v focusable=%v", childBtn.Focused(), childBtn.Focusable())
	}
	injectKey(t, win, 27, 0)
	commit(t, win)
	if parent.Open() || parentDismissed != 1 || !trigger.Focused() {
		t.Fatalf("parent Escape open=%v dismissed=%d focus=%v", parent.Open(), parentDismissed, trigger.Focused())
	}
	if !before.Focusable() || !trigger.Focusable() || !after.Focusable() {
		t.Fatal("nested close did not restore outside focusability")
	}

	// Window resize: Reposition flips/clamps the open popover inside the new
	// work area.
	resizeAnchor := popoverAnchorAt(t, root, "resize", 660, 440, 60, 32)
	var resizeCtrl *fluent.PopoverController
	resizePop := kit.Popover(root,
		fluent.PopoverAnchor(resizeAnchor),
		fluent.PopoverContent(func(content *wenyi.Element) {
			kit.Button(content, "Resize", fluent.Width(120), fluent.DebugName("pop.resize.btn"))
		}),
		fluent.PopoverPlacement(fluent.PopoverRight),
		fluent.PopoverControl(func(c *fluent.PopoverController) { resizeCtrl = c }),
		fluent.DebugName("pop.resize"),
	)
	commit(t, win)
	if resizeCtrl == nil {
		t.Fatal("resize controller missing")
	}
	if err := resizePop.Show(); err != nil {
		t.Fatalf("resize Show: %v", err)
	}
	commit(t, win)
	if err := app.Resize(360, 260, 360, 260, 1); err != nil {
		t.Fatalf("App.Resize: %v", err)
	}
	commit(t, win)
	if err := resizePop.Reposition(); err != nil {
		t.Fatalf("Reposition: %v", err)
	}
	commit(t, win)
	resizedSurface := layoutOf(t, elementByDebugName(t, win, "pop.resize.surface"))
	if resizedSurface.X < 8 || resizedSurface.Y < 8 ||
		resizedSurface.X+resizedSurface.W > 360-8+0.5 || resizedSurface.Y+resizedSurface.H > 260-8+0.5 {
		t.Fatalf("repositioned popover %+v escaped resized work area", resizedSurface)
	}
	if err := resizePop.Close(); err != nil {
		t.Fatalf("resize Close: %v", err)
	}
	if err := app.Resize(760, 600, 760, 600, 1); err != nil {
		t.Fatalf("App.Resize restore: %v", err)
	}
	commit(t, win)

	// Scroll: a scrollable anchor ancestor repositions the open popover when it
	// scrolls.
	scroll := wenyi.NewScrollArea(root, 120, true, wenyi.NewStyle().Width(240))
	if scroll == nil || !scroll.Valid() {
		t.Fatal("scroll area is invalid")
	}
	if err := scroll.SetMaxOffset(120); err != nil {
		t.Fatalf("SetMaxOffset: %v", err)
	}
	scrollBody := wenyi.NewColumn(scroll, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStart).Height(400))
	scrollAnchor := kit.Button(scrollBody, "Scroll anchor", fluent.Width(140), fluent.DebugName("pop.scroll.anchor"))
	commit(t, win)
	var scrollCtrl *fluent.PopoverController
	scrollPop := kit.Popover(scrollBody,
		fluent.PopoverAnchor(scrollAnchor),
		fluent.PopoverContent(func(content *wenyi.Element) {
			kit.Text(content, "Scroll body", fluent.Width(100))
		}),
		fluent.PopoverControl(func(c *fluent.PopoverController) { scrollCtrl = c }),
		fluent.DebugName("pop.scroll"),
	)
	commit(t, win)
	if scrollCtrl == nil {
		t.Fatal("scroll controller missing")
	}
	if err := scrollPop.Show(); err != nil {
		t.Fatalf("scroll Show: %v", err)
	}
	commit(t, win)
	scrollAnchorBefore := layoutOf(t, scrollAnchor)
	scrollSurfaceBefore := layoutOf(t, elementByDebugName(t, win, "pop.scroll.surface"))
	if err := scroll.ScrollBy(40); err != nil {
		t.Fatalf("ScrollBy: %v", err)
	}
	commit(t, win)
	scrollAnchorAfter := layoutOf(t, scrollAnchor)
	scrollSurfaceAfter := layoutOf(t, elementByDebugName(t, win, "pop.scroll.surface"))
	if !popoverNear(scrollAnchorAfter.Y, scrollAnchorBefore.Y-40) {
		t.Fatalf("scroll anchor did not move: before=%+v after=%+v", scrollAnchorBefore, scrollAnchorAfter)
	}
	if !popoverNear(scrollSurfaceAfter.Y, scrollSurfaceBefore.Y-40) ||
		!popoverNear(scrollSurfaceAfter.Y, scrollAnchorAfter.Y+scrollAnchorAfter.H+8) {
		t.Fatalf("scroll did not reposition popover: before=%+v after=%+v anchor=%+v",
			scrollSurfaceBefore, scrollSurfaceAfter, scrollAnchorAfter)
	}
	_ = scrollCtrl
	if err := scrollPop.Close(); err != nil {
		t.Fatalf("scroll Close: %v", err)
	}
}
