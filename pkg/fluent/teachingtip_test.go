// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"math"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestTeachingTipAnchorPlacementFlipClampArrowPointAndCorner(t *testing.T) {
	app := newTestApp(t, 640, 480)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 480)
	root := resetRoot(t, win, p.Background2)

	center := popoverAnchorAt(t, root, "tip.center", 280, 224, 80, 32)
	topAnchor := popoverAnchorAt(t, root, "tip.top", 300, 6, 60, 24)
	bottomAnchor := popoverAnchorAt(t, root, "tip.bottom", 300, 448, 60, 24)
	rightAnchor := popoverAnchorAt(t, root, "tip.right", 590, 220, 40, 32)

	var ctrl *fluent.TeachingTipController
	tip := kit.TeachingTip(root,
		fluent.TeachingTipAnchor(center),
		fluent.TeachingTipTitle("Try this"),
		fluent.TeachingTipBody("This feature helps you get started."),
		fluent.TeachingTipIcon(fluent.IconInfo),
		fluent.TeachingTipPrimaryAction("Got it", nil),
		fluent.TeachingTipControl(func(c *fluent.TeachingTipController) { ctrl = c }),
		fluent.DebugName("tip.main"),
	)
	if ctrl == nil {
		t.Fatal("TeachingTipControl did not receive a controller")
	}
	if got := tip.Element().DebugName(); got != "tip.main" {
		t.Fatalf("tip root debug name = %q, want tip.main", got)
	}
	if tip.Open() {
		t.Fatal("tip should start closed")
	}
	if err := tip.Show(); err == nil {
		t.Fatal("Show before layout should fail with a structured error")
	}
	commit(t, win)
	if debugVisibleByName(t, win, "tip.main.surface") || debugVisibleByName(t, win, "tip.main.arrow") {
		t.Fatal("closed tip surface or arrow is visible")
	}
	hiddenRect := layoutOf(t, elementByDebugName(t, win, "tip.main.surface"))
	if hiddenRect.W != 320 {
		t.Fatalf("hidden surface width = %v, want 320", hiddenRect.W)
	}
	if err := tip.Show(); err != nil {
		t.Fatalf("Show: %v", err)
	}
	commit(t, win)
	if !tip.Open() || !debugVisibleByName(t, win, "tip.main.surface") {
		t.Fatal("Show did not open the tip")
	}
	surface := elementByDebugName(t, win, "tip.main.surface")
	if info, _ := surface.A11y(); info.Role != wenyi.A11yRoleDialog || info.Name != "Try this" ||
		info.Description != "This feature helps you get started." {
		t.Fatalf("surface a11y = %+v, want Dialog/Try this/body description", info)
	}
	if !debugVisibleByName(t, win, "tip.main.arrow") {
		t.Fatal("pointer arrow hidden for anchor placement")
	}
	if !elementByDebugName(t, win, "tip.main.primary").Focused() {
		t.Fatal("auto focus did not focus the primary action")
	}
	anchorRect := layoutOf(t, center)
	rect := layoutOf(t, surface)
	const gap = float32(8 + 10) // default offset + arrow size
	if !popoverNear(rect.X+rect.W/2, anchorRect.X+anchorRect.W/2) ||
		!popoverNear(rect.Y, anchorRect.Y+anchorRect.H+gap) {
		t.Fatalf("bottom tip rect %+v not centered below anchor %+v with gap %v", rect, anchorRect, gap)
	}
	if tip.ResolvedPlacement() != fluent.TeachingTipBottom {
		t.Fatalf("resolved placement = %q, want bottom", tip.ResolvedPlacement())
	}
	arrowRect := layoutOf(t, elementByDebugName(t, win, "tip.main.arrow"))
	if !popoverNear(arrowRect.Y, rect.Y-10+1) || !popoverNear(arrowRect.X+arrowRect.W/2, anchorRect.X+anchorRect.W/2) {
		t.Fatalf("arrow rect %+v not centered above surface %+v", arrowRect, rect)
	}

	// Top placement and flipping/clamping for edge anchors.
	tip.SetPlacement(fluent.TeachingTipTop)
	commit(t, win)
	rect = layoutOf(t, surface)
	if !popoverNear(rect.X+rect.W/2, anchorRect.X+anchorRect.W/2) ||
		!popoverNear(rect.Y+rect.H, anchorRect.Y-gap) {
		t.Fatalf("top tip rect %+v not above anchor %+v", rect, anchorRect)
	}
	if tip.ResolvedPlacement() != fluent.TeachingTipTop || tip.Placement() != fluent.TeachingTipTop {
		t.Fatalf("placement/resolved = %q/%q, want top/top", tip.Placement(), tip.ResolvedPlacement())
	}
	tip.SetPlacement(fluent.TeachingTipRight)
	if err := tip.ShowFor(rightAnchor); err != nil {
		t.Fatalf("ShowFor right: %v", err)
	}
	commit(t, win)
	if tip.ResolvedPlacement() != fluent.TeachingTipLeft {
		t.Fatalf("right edge resolved placement = %q, want flip to left", tip.ResolvedPlacement())
	}
	rr := layoutOf(t, rightAnchor)
	rect = layoutOf(t, surface)
	if !popoverNear(rect.X+rect.W, rr.X-gap) || rect.X < 8-0.5 {
		t.Fatalf("flipped left tip rect %+v for right anchor %+v", rect, rr)
	}
	// Bottom anchor with Bottom preferred flips above.
	tip.SetPlacement(fluent.TeachingTipBottom)
	if err := tip.ShowFor(bottomAnchor); err != nil {
		t.Fatalf("ShowFor bottom: %v", err)
	}
	commit(t, win)
	if tip.ResolvedPlacement() != fluent.TeachingTipTop {
		t.Fatalf("bottom edge resolved placement = %q, want flip to top", tip.ResolvedPlacement())
	}
	br := layoutOf(t, bottomAnchor)
	rect = layoutOf(t, surface)
	if !popoverNear(rect.Y+rect.H, br.Y-gap) || rect.Y < 8-0.5 {
		t.Fatalf("flipped top tip rect %+v for bottom anchor %+v", rect, br)
	}
	// Top anchor with Top preferred flips below.
	tip.SetPlacement(fluent.TeachingTipTop)
	if err := tip.ShowFor(topAnchor); err != nil {
		t.Fatalf("ShowFor top: %v", err)
	}
	commit(t, win)
	if tip.ResolvedPlacement() != fluent.TeachingTipBottom {
		t.Fatalf("top edge resolved placement = %q, want flip to bottom", tip.ResolvedPlacement())
	}

	// Point placement clamps inside the work area.
	if err := tip.ShowAt(520, 300); err != nil {
		t.Fatalf("ShowAt: %v", err)
	}
	commit(t, win)
	rect = layoutOf(t, surface)
	if rect.X+rect.W > 640-8+0.5 || rect.Y < 8-0.5 || rect.Y+rect.H > 480-8+0.5 {
		t.Fatalf("point tip rect %+v escaped 640x480 work area", rect)
	}
	if err := tip.ShowAt(float32(math.NaN()), 0); err == nil {
		t.Fatal("ShowAt NaN did not fail")
	}
	if err := tip.ShowFor(nil); err == nil {
		t.Fatal("ShowFor nil did not fail")
	}

	// Arrow toggle.
	tip.SetArrow(false)
	commit(t, win)
	if debugVisibleByName(t, win, "tip.main.arrow") {
		t.Fatal("arrow still visible after SetArrow(false)")
	}
	tip.SetArrow(true)
	commit(t, win)
	if !debugVisibleByName(t, win, "tip.main.arrow") {
		t.Fatal("arrow not restored after SetArrow(true)")
	}

	// Corner placement hides the arrow and pins inside the viewport margin.
	if err := tip.ShowAtCorner(fluent.TeachingTipBottomRight); err != nil {
		t.Fatalf("ShowAtCorner: %v", err)
	}
	commit(t, win)
	if tip.ResolvedCorner() != fluent.TeachingTipBottomRight {
		t.Fatalf("resolved corner = %q, want bottom-right", tip.ResolvedCorner())
	}
	if debugVisibleByName(t, win, "tip.main.arrow") {
		t.Fatal("corner placement should hide the arrow")
	}
	rect = layoutOf(t, surface)
	if !popoverNear(rect.X+rect.W, 640-8) || !popoverNear(rect.Y+rect.H, 480-8) {
		t.Fatalf("bottom-right corner rect = %+v", rect)
	}
	tip.SetCorner(fluent.TeachingTipTopLeft)
	commit(t, win)
	rect = layoutOf(t, surface)
	if !popoverNear(rect.X, 8) || !popoverNear(rect.Y, 8) {
		t.Fatalf("top-left corner rect = %+v", rect)
	}
	tip.SetCorner(fluent.TeachingTipTopRight)
	commit(t, win)
	rect = layoutOf(t, surface)
	if !popoverNear(rect.X+rect.W, 640-8) || !popoverNear(rect.Y, 8) {
		t.Fatalf("top-right corner rect = %+v", rect)
	}

	// Small-window boundaries: clamp width/height and keep the surface inside
	// the work area after a programmatic resize + Reposition.
	if err := app.Resize(240, 200, 240, 200, 1); err != nil {
		t.Fatalf("Resize small: %v", err)
	}
	commit(t, win)
	if err := tip.Reposition(); err != nil {
		t.Fatalf("Reposition small: %v", err)
	}
	commit(t, win)
	rect = layoutOf(t, surface)
	if rect.W > 224+0.5 || rect.H > 184+0.5 {
		t.Fatalf("small-window tip not clamped: %+v", rect)
	}
	if rect.X < 8-0.5 || rect.Y < 8-0.5 || rect.X+rect.W > 240-8+0.5 || rect.Y+rect.H > 200-8+0.5 {
		t.Fatalf("small-window tip outside work area: %+v", rect)
	}
	tip.SetCorner(fluent.TeachingTipBottomRight)
	if err := tip.Reposition(); err != nil {
		t.Fatalf("Reposition small bottom-right: %v", err)
	}
	commit(t, win)
	rect = layoutOf(t, surface)
	if !popoverNear(rect.X+rect.W, 240-8) || !popoverNear(rect.Y+rect.H, 200-8) {
		t.Fatalf("small-window bottom-right rect = %+v", rect)
	}
	if err := tip.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	commit(t, win)
	if tip.Open() || debugVisibleByName(t, win, "tip.main.surface") || debugVisibleByName(t, win, "tip.main.arrow") {
		t.Fatal("Close did not hide tip surface/arrow")
	}
}

func TestTeachingTipActionsDismissFocusCallbacksAndCoachmarkSteps(t *testing.T) {
	app := newTestApp(t, 760, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 520)
	root := resetRoot(t, win, p.Background2)
	row := kit.Row(root, fluent.Padding(16), fluent.Gap(8), fluent.AlignItems(wenyi.AlignCenter))
	anchor := kit.Button(row, "Target", fluent.Width(120), fluent.DebugName("tip.target"))
	outside := kit.Button(row, "Outside", fluent.Width(120), fluent.DebugName("tip.outside"))
	commit(t, win)

	var events []string
	var dismissReasons []fluent.TeachingTipDismissReason
	var openChanges []bool
	var steps [][2]int
	var nextSteps, prevSteps []int
	primaryCalls, secondaryCalls, dismissCalls := 0, 0, 0
	var ctrl *fluent.TeachingTipController
	var tip *fluent.TeachingTip
	tip = kit.TeachingTip(root,
		fluent.TeachingTipAnchor(anchor),
		fluent.TeachingTipTitle("First run"),
		fluent.TeachingTipBody("Try the primary action."),
		fluent.TeachingTipIcon(fluent.IconInfo),
		fluent.TeachingTipTone(fluent.TeachingTipWarning),
		fluent.TeachingTipPrimaryAction("Next", func() {
			primaryCalls++
			events = append(events, "primary")
			if ctrl != nil {
				ctrl.NextStep()
			}
		}),
		fluent.TeachingTipSecondaryAction("Back", func() {
			secondaryCalls++
			events = append(events, "secondary")
		}),
		fluent.TeachingTipCloseOnPrimary(false),
		fluent.TeachingTipCloseLabel("Dismiss tip"),
		fluent.TeachingTipStep(0, 3),
		fluent.TeachingTipOnOpen(func() { events = append(events, "open") }),
		fluent.TeachingTipOnClose(func() { events = append(events, "close") }),
		fluent.TeachingTipOnOpenChange(func(open bool) {
			openChanges = append(openChanges, open)
			events = append(events, "openchange")
		}),
		fluent.TeachingTipOnDismissed(func(reason fluent.TeachingTipDismissReason) {
			dismissReasons = append(dismissReasons, reason)
			events = append(events, "dismissed:"+string(reason))
		}),
		fluent.TeachingTipOnDismiss(func() {
			dismissCalls++
			events = append(events, "dismiss")
		}),
		fluent.TeachingTipOnStepChange(func(index, count int) {
			steps = append(steps, [2]int{index, count})
			events = append(events, "stepchange")
		}),
		fluent.TeachingTipOnNext(func(index int) { nextSteps = append(nextSteps, index) }),
		fluent.TeachingTipOnPrevious(func(index int) { prevSteps = append(prevSteps, index) }),
		fluent.TeachingTipControl(func(c *fluent.TeachingTipController) { ctrl = c }),
		fluent.DebugName("tip.act"),
	)
	if ctrl == nil {
		t.Fatal("controller missing")
	}
	if err := anchor.Focus(); err != nil {
		t.Fatalf("anchor.Focus: %v", err)
	}
	commit(t, win)
	if err := tip.Show(); err != nil {
		t.Fatalf("Show: %v", err)
	}
	commit(t, win)
	if !tip.Open() || len(openChanges) != 1 || !openChanges[0] {
		t.Fatalf("open state/change = %v/%v", tip.Open(), openChanges)
	}
	if len(events) < 2 || events[len(events)-2] != "open" || events[len(events)-1] != "openchange" {
		t.Fatalf("open callback order = %v", events)
	}
	primary := elementByDebugName(t, win, "tip.act.primary")
	closeBtn := elementByDebugName(t, win, "tip.act.close")
	if !primary.Focused() {
		t.Fatal("primary action not auto-focused")
	}
	if info, _ := closeBtn.A11y(); info.Role != wenyi.A11yRoleButton || info.Name != "Dismiss tip" {
		t.Fatalf("close a11y = %+v, want Button/Dismiss tip", info)
	}
	if info, _ := elementByDebugName(t, win, "tip.act.surface").A11y(); info.Role != wenyi.A11yRoleDialog ||
		info.Name != "First run" || info.Description != "Try the primary action." {
		t.Fatalf("surface dialog a11y = %+v", info)
	}
	if got := debugNodeByName(t, win, "tip.act.step")["text"]; got != "1 of 3" {
		t.Fatalf("step text = %v, want 1 of 3", got)
	}
	// Icon uses the warning tone color.
	wantIcon := p.WinUI().CautionIcon
	if got := debugTextColor(t, win, "tip.act.icon"); got != wantIcon {
		t.Fatalf("warning icon color = %+v, want %+v", got, wantIcon)
	}

	// Primary action advances the coachmark step (CloseOnPrimary=false keeps the
	// tip open) and invokes step callbacks.
	pointerClick(t, win, layoutOf(t, primary))
	commit(t, win)
	if primaryCalls != 1 || !tip.Open() {
		t.Fatalf("primary calls=%d open=%v, want 1/true", primaryCalls, tip.Open())
	}
	if ctrl.StepIndex() != 1 || ctrl.StepCount() != 3 {
		t.Fatalf("step state = %d/%d, want 1/3", ctrl.StepIndex(), ctrl.StepCount())
	}
	if got := debugNodeByName(t, win, "tip.act.step")["text"]; got != "2 of 3" {
		t.Fatalf("step text after NextStep = %v, want 2 of 3", got)
	}
	if len(steps) != 1 || steps[0] != [2]int{1, 3} || len(nextSteps) != 1 || nextSteps[0] != 1 {
		t.Fatalf("step callbacks steps=%v next=%v", steps, nextSteps)
	}
	// Controller step navigation: Next to end, Previous back, bounds false.
	if !ctrl.NextStep() || ctrl.StepIndex() != 2 || ctrl.NextStep() {
		t.Fatalf("NextStep sequence index=%d", ctrl.StepIndex())
	}
	if !ctrl.PreviousStep() || ctrl.StepIndex() != 1 || !ctrl.PreviousStep() || ctrl.StepIndex() != 0 || ctrl.PreviousStep() {
		t.Fatalf("PreviousStep sequence index=%d", ctrl.StepIndex())
	}
	if len(prevSteps) != 2 || prevSteps[0] != 1 || prevSteps[1] != 0 {
		t.Fatalf("previous callbacks = %v, want [1 0]", prevSteps)
	}
	// SetTitle/SetBody update text and dialog semantics; SetStep updates label.
	ctrl.SetTitle("Updated title")
	ctrl.SetBody("Updated body")
	ctrl.SetStep(2, 3)
	commit(t, win)
	if got := debugNodeByName(t, win, "tip.act.title")["text"]; got != "Updated title" {
		t.Fatalf("updated title text = %v", got)
	}
	if got := debugNodeByName(t, win, "tip.act.body")["text"]; got != "Updated body" {
		t.Fatalf("updated body text = %v", got)
	}
	if got := debugNodeByName(t, win, "tip.act.step")["text"]; got != "3 of 3" {
		t.Fatalf("updated step text = %v", got)
	}
	if info, _ := elementByDebugName(t, win, "tip.act.surface").A11y(); info.Name != "Updated title" || info.Description != "Updated body" {
		t.Fatalf("updated dialog a11y = %+v", info)
	}
	// Custom step label override and hiding when count is 0.
	tip.SetStep(0, 0)
	commit(t, win)
	if debugVisibleByName(t, win, "tip.act.step") {
		t.Fatal("step label visible when StepCount is 0")
	}

	// Secondary action closes with reason secondary and restores focus to the
	// previously focused target.
	if err := anchor.Focus(); err != nil {
		t.Fatalf("anchor.Focus reopen: %v", err)
	}
	commit(t, win)
	if err := tip.Show(); err != nil {
		t.Fatalf("Show reopen: %v", err)
	}
	commit(t, win)
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "tip.act.secondary")))
	commit(t, win)
	if tip.Open() || secondaryCalls != 1 {
		t.Fatalf("secondary close open=%v calls=%d", tip.Open(), secondaryCalls)
	}
	if len(dismissReasons) != 1 || dismissReasons[0] != fluent.TeachingTipDismissedBySecondary || dismissCalls != 1 {
		t.Fatalf("secondary dismiss reasons=%v dismissCalls=%d", dismissReasons, dismissCalls)
	}
	if !anchor.Focused() {
		t.Fatal("secondary action did not restore focus to anchor")
	}
	if len(events) < 5 || events[len(events)-5] != "secondary" || events[len(events)-4] != "close" ||
		events[len(events)-3] != "openchange" || events[len(events)-2] != "dismissed:secondary" || events[len(events)-1] != "dismiss" {
		t.Fatalf("secondary event tail = %v", events)
	}

	// Close button closes with reason close and restores focus.
	if err := tip.Show(); err != nil {
		t.Fatalf("Show close: %v", err)
	}
	commit(t, win)
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "tip.act.close")))
	commit(t, win)
	if tip.Open() || len(dismissReasons) != 2 || dismissReasons[1] != fluent.TeachingTipDismissedByClose {
		t.Fatalf("close button open=%v reasons=%v", tip.Open(), dismissReasons)
	}
	if !anchor.Focused() {
		t.Fatal("close button did not restore focus to anchor")
	}

	// Escape closes with reason escape and restores focus.
	if err := tip.Show(); err != nil {
		t.Fatalf("Show escape: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 27, 0)
	commit(t, win)
	if tip.Open() || len(dismissReasons) != 3 || dismissReasons[2] != fluent.TeachingTipDismissedByEscape {
		t.Fatalf("escape open=%v reasons=%v", tip.Open(), dismissReasons)
	}
	if !anchor.Focused() {
		t.Fatal("Escape did not restore focus to anchor")
	}

	// Outside click light-dismisses with reason light-dismiss and leaves focus
	// on the clicked outside control.
	if err := anchor.Focus(); err != nil {
		t.Fatalf("anchor.Focus light: %v", err)
	}
	commit(t, win)
	if err := tip.Show(); err != nil {
		t.Fatalf("Show light: %v", err)
	}
	commit(t, win)
	pointerClick(t, win, layoutOf(t, outside))
	commit(t, win)
	if tip.Open() || len(dismissReasons) != 4 || dismissReasons[3] != fluent.TeachingTipDismissedByLightDismiss {
		t.Fatalf("light dismiss open=%v reasons=%v", tip.Open(), dismissReasons)
	}
	if !outside.Focused() {
		t.Fatal("light dismiss should leave focus on clicked outside control")
	}

	// Programmatic Dismiss emits reason programmatic and restores focus;
	// programmatic Close emits no dismissal.
	if err := anchor.Focus(); err != nil {
		t.Fatalf("anchor.Focus dismiss: %v", err)
	}
	commit(t, win)
	if err := tip.Show(); err != nil {
		t.Fatalf("Show dismiss: %v", err)
	}
	commit(t, win)
	if err := tip.Dismiss(); err != nil {
		t.Fatalf("Dismiss: %v", err)
	}
	commit(t, win)
	if tip.Open() || len(dismissReasons) != 5 || dismissReasons[4] != fluent.TeachingTipDismissedByProgrammatic {
		t.Fatalf("Dismiss open=%v reasons=%v", tip.Open(), dismissReasons)
	}
	if !anchor.Focused() {
		t.Fatal("Dismiss did not restore focus to anchor")
	}
	if err := tip.Show(); err != nil {
		t.Fatalf("Show close programmatic: %v", err)
	}
	commit(t, win)
	if err := tip.Close(); err != nil {
		t.Fatalf("Close programmatic: %v", err)
	}
	commit(t, win)
	if tip.Open() || len(dismissReasons) != 5 {
		t.Fatalf("programmatic Close emitted dismissal: open=%v reasons=%v", tip.Open(), dismissReasons)
	}
	if len(openChanges) == 0 || openChanges[len(openChanges)-1] {
		t.Fatalf("open changes tail = %v, want false", openChanges)
	}

	// Focus policy variants: trap focus disables outside focusables while open
	// and restores them on close; AutoFocus(false) leaves focus on the target;
	// RestoreFocus(false) does not restore on close.
	var trapCtrl *fluent.TeachingTipController
	trapTip := kit.TeachingTip(root,
		fluent.TeachingTipAnchor(anchor),
		fluent.TeachingTipTitle("Trapped"),
		fluent.TeachingTipBody("Focus stays inside."),
		fluent.TeachingTipPrimaryAction("Done", nil),
		fluent.TeachingTipTrapFocus(true),
		fluent.TeachingTipControl(func(c *fluent.TeachingTipController) { trapCtrl = c }),
		fluent.DebugName("tip.trap"),
	)
	_ = trapCtrl
	commit(t, win)
	if err := anchor.Focus(); err != nil {
		t.Fatalf("anchor.Focus trap: %v", err)
	}
	commit(t, win)
	if err := trapTip.Show(); err != nil {
		t.Fatalf("trap Show: %v", err)
	}
	commit(t, win)
	if anchor.Focusable() || outside.Focusable() {
		t.Fatalf("trap focus left outside controls focusable: anchor=%v outside=%v", anchor.Focusable(), outside.Focusable())
	}
	if !elementByDebugName(t, win, "tip.trap.primary").Focused() {
		t.Fatal("trap tip primary action not focused")
	}
	if err := trapTip.Close(); err != nil {
		t.Fatalf("trap Close: %v", err)
	}
	commit(t, win)
	if !anchor.Focusable() || !outside.Focusable() {
		t.Fatal("trap close did not restore outside focusability")
	}
	if !anchor.Focused() {
		t.Fatal("trap close did not restore anchor focus")
	}

	// Use controller Show; focus should remain on anchor because AutoFocus=false.
	noAutoTip := kit.TeachingTip(root,
		fluent.TeachingTipAnchor(anchor),
		fluent.TeachingTipTitle("No auto"),
		fluent.TeachingTipPrimaryAction("Go", nil),
		fluent.TeachingTipAutoFocus(false),
		fluent.TeachingTipRestoreFocus(false),
		fluent.DebugName("tip.noauto2"),
	)
	commit(t, win)
	if err := anchor.Focus(); err != nil {
		t.Fatalf("anchor.Focus noauto2: %v", err)
	}
	commit(t, win)
	if err := noAutoTip.Show(); err != nil {
		t.Fatalf("noAuto Show: %v", err)
	}
	commit(t, win)
	if !anchor.Focused() {
		t.Fatal("AutoFocus(false) changed focus away from anchor")
	}
	noAutoPrimary := elementByDebugName(t, win, "tip.noauto2.primary")
	if err := noAutoPrimary.Focus(); err != nil {
		t.Fatalf("noAuto primary.Focus: %v", err)
	}
	commit(t, win)
	if err := noAutoTip.Close(); err != nil {
		t.Fatalf("noAuto Close: %v", err)
	}
	commit(t, win)
	if anchor.Focused() {
		t.Fatal("RestoreFocus(false) unexpectedly focused anchor after close")
	}

	// Non-dismissible policy keeps the tip open on outside click and Escape.
	noDismiss := kit.TeachingTip(root,
		fluent.TeachingTipAnchor(anchor),
		fluent.TeachingTipTitle("Sticky"),
		fluent.TeachingTipPrimaryAction("OK", nil),
		fluent.TeachingTipLightDismiss(false),
		fluent.DebugName("tip.sticky"),
	)
	commit(t, win)
	if err := noDismiss.Show(); err != nil {
		t.Fatalf("sticky Show: %v", err)
	}
	commit(t, win)
	pointerClick(t, win, layoutOf(t, outside))
	commit(t, win)
	if !noDismiss.Open() {
		t.Fatal("LightDismiss(false) closed on outside click")
	}
	injectKey(t, win, 27, 0)
	commit(t, win)
	if !noDismiss.Open() {
		t.Fatal("LightDismiss(false) closed on Escape")
	}
	_ = noDismiss.Dismiss()
	commit(t, win)

	// CloseButton(false) omits the close button.
	noClose := kit.TeachingTip(root,
		fluent.TeachingTipAnchor(anchor),
		fluent.TeachingTipTitle("No close"),
		fluent.TeachingTipCloseButton(false),
		fluent.DebugName("tip.noclose"),
	)
	commit(t, win)
	if hasDebugName(t, win, "tip.noclose.close") {
		t.Fatal("CloseButton(false) created a close button")
	}
	_ = noClose
}

func TestTeachingTipCoachmarkAliasCompactDensityAndRegistry(t *testing.T) {
	app := newTestApp(t, 800, 600)
	kit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 800, 600)
	root := resetRoot(t, win, p.Background2)

	var ctrl *fluent.TeachingTipController
	coach := kit.Coachmark(root,
		fluent.TeachingTipTitle("Welcome"),
		fluent.TeachingTipBody("Step one of the tour."),
		fluent.TeachingTipIcon(fluent.IconInfo),
		fluent.TeachingTipSecondaryAction("Back", nil),
		fluent.TeachingTipPrimaryAction("Next", nil),
		fluent.TeachingTipStep(0, 4),
		fluent.TeachingTipStepLabel("Step A"),
		fluent.TeachingTipAtCorner(fluent.TeachingTipBottomLeft),
		fluent.TeachingTipControl(func(c *fluent.TeachingTipController) { ctrl = c }),
	)
	if ctrl == nil {
		t.Fatal("Coachmark controller missing")
	}
	if got := coach.Element().DebugName(); got != "fluent.coachmark" {
		t.Fatalf("Coachmark default DebugName = %q, want fluent.coachmark", got)
	}
	commit(t, win)
	if err := coach.Show(); err != nil {
		t.Fatalf("Coachmark Show: %v", err)
	}
	commit(t, win)
	if !coach.Open() || coach.Corner() != fluent.TeachingTipBottomLeft || coach.ResolvedCorner() != fluent.TeachingTipBottomLeft {
		t.Fatalf("coach corner state open=%v corner=%q resolved=%q", coach.Open(), coach.Corner(), coach.ResolvedCorner())
	}
	surface := layoutOf(t, elementByDebugName(t, win, "fluent.coachmark.surface"))
	if surface.W != 280 {
		t.Fatalf("compact coachmark width = %v, want 280", surface.W)
	}
	if got := debugNodeByName(t, win, "fluent.coachmark.step")["text"]; got != "Step A" {
		t.Fatalf("coachmark step label = %v, want Step A", got)
	}
	if !popoverNear(surface.X, 8) || !popoverNear(surface.Y+surface.H, 600-8) {
		t.Fatalf("compact bottom-left corner rect = %+v", surface)
	}
	if debugVisibleByName(t, win, "fluent.coachmark.arrow") {
		t.Fatal("corner coachmark arrow visible")
	}
	// Step label override updates via NextStep.
	coach.NextStep()
	commit(t, win)
	if got := debugNodeByName(t, win, "fluent.coachmark.step")["text"]; got != "Step A" {
		t.Fatalf("custom step label should stay overridden: %v", got)
	}
	comfortable := fluent.WinUIMetrics().TeachingTip
	compact := fluent.CompactMetrics().TeachingTip
	if compact.Width >= comfortable.Width || compact.MaxWidth >= comfortable.MaxWidth ||
		compact.Padding >= comfortable.Padding || compact.Gap >= comfortable.Gap ||
		compact.IconSize >= comfortable.IconSize || compact.ArrowSize >= comfortable.ArrowSize ||
		compact.CloseSize >= comfortable.CloseSize || compact.Offset >= comfortable.Offset {
		t.Fatalf("compact TeachingTip metrics not smaller: compact=%+v comfortable=%+v", compact, comfortable)
	}

	// Registry value/pointer/nil options and deterministic debug names.
	reg, err := app.CreateComponent("fluent.teachingtip", root, fluent.TeachingTipProps{
		Title:       "Registry tip",
		Body:        "Body",
		Icon:        fluent.IconInfo,
		PrimaryText: "OK",
		CloseButton: true,
		DebugName:   "registry.tip",
	})
	if err != nil {
		t.Fatalf("CreateComponent teachingtip: %v", err)
	}
	if got := reg.DebugName(); got != "registry.tip" {
		t.Fatalf("registry tip DebugName = %q", got)
	}
	regPtr, err := app.CreateComponent("fluent.coachmark", root, &fluent.TeachingTipProps{
		Title:     "Registry coach",
		Body:      "Step",
		StepIndex: 0,
		StepCount: 2,
	})
	if err != nil {
		t.Fatalf("CreateComponent coachmark pointer: %v", err)
	}
	if got := regPtr.DebugName(); got != "fluent.coachmark" {
		t.Fatalf("pointer coachmark DebugName = %q, want fluent.coachmark", got)
	}
	if _, err := app.CreateComponent("fluent.teachingtip", root, nil); err != nil {
		t.Fatalf("CreateComponent teachingtip nil: %v", err)
	}
	commit(t, win)
	requireDebugNames(t, readTree(t, win),
		"registry.tip", "registry.tip.surface", "registry.tip.header", "registry.tip.icon",
		"registry.tip.title", "registry.tip.close", "registry.tip.body", "registry.tip.actions",
		"registry.tip.primary", "registry.tip.arrow", "fluent.coachmark",
	)
}
