// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func toastStyleOpacity(t *testing.T, win *wenyi.Window, name string) float64 {
	t.Helper()
	node := debugNodeByName(t, win, name)
	style, _ := node["style"].(map[string]any)
	v, _ := style["opacity"].(float64)
	return v
}

func toastStyleWidthPercent(t *testing.T, win *wenyi.Window, name string) float64 {
	t.Helper()
	node := debugNodeByName(t, win, name)
	style, _ := node["style"].(map[string]any)
	arr, _ := style["width"].([]any)
	if len(arr) != 2 {
		return 0
	}
	v, _ := arr[1].(float64)
	return v
}

func toastRectsOverlap(a, b wenyi.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

func TestNotificationManagerStackQueueCallbacksAndA11y(t *testing.T) {
	app := newTestApp(t, 760, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 600)
	root := resetRoot(t, win, p.Background2)

	var events []string
	var shown []string
	var ctrl *fluent.NotificationManagerController
	mgr := kit.NotificationManager(root,
		fluent.NotificationCorner(fluent.ToastTopRight),
		fluent.NotificationMaxVisible(2),
		fluent.NotificationTimeout(5000),
		fluent.NotificationLabel("App notifications"),
		fluent.NotificationDismissLabel("Close toast"),
		fluent.NotificationOnShow(func(id string) { shown = append(shown, id) }),
		fluent.NotificationOnAction(func(id string) { events = append(events, "action:"+id) }),
		fluent.NotificationOnDismiss(func(id string, reason fluent.ToastDismissReason) {
			events = append(events, "dismiss:"+id+":"+string(reason))
		}),
		fluent.NotificationControl(func(c *fluent.NotificationManagerController) { ctrl = c }),
		fluent.DebugName("nm.main"),
	)
	if ctrl == nil {
		t.Fatal("NotificationControl did not receive a controller")
	}
	if got := mgr.Element().DebugName(); got != "nm.main" {
		t.Fatalf("manager root debug name = %q, want nm.main", got)
	}
	if info, _ := mgr.Element().A11y(); info.Role != wenyi.A11yRoleGroup || info.Name != "App notifications" {
		t.Fatalf("manager a11y = %+v", info)
	}
	commit(t, win)

	idA := mgr.Show(fluent.Toast{
		ID:          "a",
		Title:       "Saved",
		Message:     "All changes stored",
		Tone:        fluent.ToastSuccess,
		ActionLabel: "Undo",
		OnAction:    func() { events = append(events, "toast-action:a") },
		OnDismiss:   func() { events = append(events, "toast-dismiss:a") },
	})
	idB := mgr.Show(fluent.Toast{
		ID:        "b",
		Title:     "Upload failed",
		Message:   "Network unavailable",
		Tone:      fluent.ToastError,
		TimeoutMS: -1,
		OnDismiss: func() { events = append(events, "toast-dismiss:b") },
	})
	idC := mgr.Show(fluent.Toast{
		ID:          "c",
		Title:       "Update ready",
		Message:     "Restart to install",
		Tone:        fluent.ToastWarning,
		ActionLabel: "Restart",
		OnAction:    func() { events = append(events, "toast-action:c") },
		OnDismiss:   func() { events = append(events, "toast-dismiss:c") },
	})
	if idA != "a" || idB != "b" || idC != "c" {
		t.Fatalf("show ids = %q/%q/%q", idA, idB, idC)
	}
	if ctrl.ActiveCount() != 2 || ctrl.QueuedCount() != 1 {
		t.Fatalf("counts active=%d queued=%d, want 2/1", ctrl.ActiveCount(), ctrl.QueuedCount())
	}
	if got := ctrl.ActiveIDs(); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("ActiveIDs = %v, want [a b]", got)
	}
	if got := ctrl.QueuedIDs(); len(got) != 1 || got[0] != "c" {
		t.Fatalf("QueuedIDs = %v, want [c]", got)
	}
	if len(shown) != 2 || shown[0] != "a" || shown[1] != "b" {
		t.Fatalf("OnShow order = %v, want [a b]", shown)
	}
	commit(t, win)
	if !debugVisibleByName(t, win, "nm.main.toast[a]") || !debugVisibleByName(t, win, "nm.main.toast[b]") {
		t.Fatal("active toast cards are not visible")
	}
	if debugVisibleByName(t, win, "nm.main.toast[c]") {
		t.Fatal("queued toast card is visible")
	}
	rectA := layoutOf(t, elementByDebugName(t, win, "nm.main.toast[a]"))
	rectB := layoutOf(t, elementByDebugName(t, win, "nm.main.toast[b]"))
	if rectA.W != 360 || rectB.W != 360 {
		t.Fatalf("toast widths = %v/%v, want 360", rectA.W, rectB.W)
	}
	if toastRectsOverlap(rectA, rectB) {
		t.Fatalf("stacked toasts overlap: %+v / %+v", rectA, rectB)
	}
	if rectA.Y >= rectB.Y || rectA.Y < 0 || rectB.Y+rectB.H > 600 || rectA.X+rectA.W > 760 {
		t.Fatalf("top-right stack bounds wrong: %+v / %+v", rectA, rectB)
	}
	if !popoverNear(rectA.X+rectA.W, 760-16) {
		t.Fatalf("top-right stack not aligned to right margin: %+v", rectA)
	}

	// A11y live-region roles: Success defaults polite/Status, Error defaults
	// assertive/Alert with title/description.
	if info, _ := elementByDebugName(t, win, "nm.main.toast[a]").A11y(); info.Role != wenyi.A11yRoleStatus ||
		info.Name != "Saved" || info.Description != "All changes stored" {
		t.Fatalf("toast a a11y = %+v, want Status/Saved/All changes stored", info)
	}
	if info, _ := elementByDebugName(t, win, "nm.main.toast[b]").A11y(); info.Role != wenyi.A11yRoleAlert ||
		info.Name != "Upload failed" || info.Description != "Network unavailable" {
		t.Fatalf("toast b a11y = %+v, want Alert/Upload failed/Network unavailable", info)
	}
	if info, _ := elementByDebugName(t, win, "nm.main.toast[a].dismiss").A11y(); info.Role != wenyi.A11yRoleButton || info.Name != "Close toast" {
		t.Fatalf("toast dismiss a11y = %+v, want Button/Close toast", info)
	}
	if info, _ := elementByDebugName(t, win, "nm.main.toast[a].action").A11y(); info.Role != wenyi.A11yRoleButton || info.Name != "Undo" {
		t.Fatalf("toast action a11y = %+v, want Button/Undo", info)
	}
	if !menuNodeExists(t, win, "nm.main.toast[a].icon") || !menuNodeExists(t, win, "nm.main.toast[a].texts") ||
		!menuNodeExists(t, win, "nm.main.toast[a].title") || !menuNodeExists(t, win, "nm.main.toast[a].message") ||
		!menuNodeExists(t, win, "nm.main.toast[a].progress.fill") {
		t.Fatal("toast card child nodes are missing")
	}
	if menuNodeExists(t, win, "nm.main.toast[b].progress") {
		t.Fatal("persistent toast rendered a progress bar")
	}
	if ctrl.Animation("a") == nil {
		t.Fatal("auto-dismiss toast has no timeout animation")
	}
	if ctrl.Animation("b") != nil {
		t.Fatal("persistent toast has a timeout animation")
	}
	if an := ctrl.Animation("c"); an != nil {
		if info, err := an.Info(); err != nil || info.State == wenyi.AnimationStatePlaying {
			t.Fatalf("queued toast animation state = %+v err=%v, want not playing", info, err)
		}
	}

	// Dismissing b promotes c FIFO without overlap.
	if !ctrl.Dismiss("b") {
		t.Fatal("Dismiss(b) returned false")
	}
	if ctrl.Dismiss("missing") {
		t.Fatal("Dismiss(missing) returned true")
	}
	if got := ctrl.ActiveIDs(); len(got) != 2 || got[0] != "a" || got[1] != "c" {
		t.Fatalf("after promote ActiveIDs = %v, want [a c]", got)
	}
	if ctrl.QueuedCount() != 0 || len(shown) != 3 || shown[2] != "c" {
		t.Fatalf("promotion state queued=%d shown=%v", ctrl.QueuedCount(), shown)
	}
	if len(events) != 2 || events[0] != "toast-dismiss:b" || events[1] != "dismiss:b:manual" {
		t.Fatalf("events after Dismiss(b) = %v", events)
	}
	commit(t, win)
	if debugVisibleByName(t, win, "nm.main.toast[b]") {
		t.Fatal("dismissed toast b is still visible")
	}
	rectC := layoutOf(t, elementByDebugName(t, win, "nm.main.toast[c]"))
	rectA = layoutOf(t, elementByDebugName(t, win, "nm.main.toast[a]"))
	if toastRectsOverlap(rectA, rectC) || rectC.Y+rectC.H > 600 || rectC.X+rectC.W > 760 {
		t.Fatalf("promoted toast overlaps or escapes: a=%+v c=%+v", rectA, rectC)
	}

	// Action button invokes Toast.OnAction, manager OnAction, then dismisses with
	// reason action in deterministic order.
	clickElement(t, win, elementByDebugName(t, win, "nm.main.toast[c].action"))
	wantTail := []string{"toast-action:c", "action:c", "toast-dismiss:c", "dismiss:c:action"}
	if len(events) < 1+len(wantTail) {
		t.Fatalf("events after action = %v", events)
	}
	tail := events[len(events)-len(wantTail):]
	for i := range wantTail {
		if tail[i] != wantTail[i] {
			t.Fatalf("action event order tail = %v, want %v", tail, wantTail)
		}
	}
	if got := ctrl.ActiveIDs(); len(got) != 1 || got[0] != "a" {
		t.Fatalf("active after action = %v, want [a]", got)
	}

	// Bottom-right corner repositions the remaining card within bounds.
	ctrl.SetCorner(fluent.ToastBottomRight)
	if ctrl.Corner() != fluent.ToastBottomRight {
		t.Fatalf("corner = %q", ctrl.Corner())
	}
	commit(t, win)
	rectA = layoutOf(t, elementByDebugName(t, win, "nm.main.toast[a]"))
	if !popoverNear(rectA.Y+rectA.H, 600-16) || !popoverNear(rectA.X+rectA.W, 760-16) {
		t.Fatalf("bottom-right toast rect = %+v", rectA)
	}

	// Manual dismiss button on an active toast.
	idE := mgr.Show(fluent.Toast{
		ID:        "e",
		Title:     "Manual",
		Message:   "Close me",
		OnDismiss: func() { events = append(events, "toast-dismiss:e") },
	})
	if idE != "e" {
		t.Fatalf("show e id = %q", idE)
	}
	commit(t, win)
	clickElement(t, win, elementByDebugName(t, win, "nm.main.toast[e].dismiss"))
	if ctrl.Dismiss("e") {
		t.Fatal("manual dismiss left e active")
	}
	if len(events) == 0 || events[len(events)-1] != "dismiss:e:manual" {
		t.Fatalf("manual dismiss events = %v", events)
	}

	// Explicit polite override on an error tone uses Status role.
	idD := mgr.Show(fluent.Toast{
		ID:          "d",
		Title:       "Polite warning",
		Message:     "Still visible to assistive tech",
		Tone:        fluent.ToastWarning,
		Live:        fluent.ToastPolite,
		HideDismiss: true,
	})
	if idD != "d" {
		t.Fatalf("show d id = %q", idD)
	}
	commit(t, win)
	if info, _ := elementByDebugName(t, win, "nm.main.toast[d]").A11y(); info.Role != wenyi.A11yRoleStatus {
		t.Fatalf("explicit polite toast role = %v, want Status", info.Role)
	}
	if menuNodeExists(t, win, "nm.main.toast[d].dismiss") {
		t.Fatal("HideDismiss toast rendered a dismiss button")
	}
	// Duplicate ids are made unique deterministically.
	idDup := mgr.Show(fluent.Toast{ID: "d", Title: "Duplicate"})
	if idDup == "d" || idDup != "d-2" {
		t.Fatalf("duplicate id = %q, want d-2", idDup)
	}

	// Clear removes active and queued toasts with reason clear.
	mgr.Show(fluent.Toast{ID: "f", Title: "F"})
	mgr.Show(fluent.Toast{ID: "g", Title: "G"})
	beforeClear := len(events)
	ctrl.Clear()
	if ctrl.ActiveCount() != 0 || ctrl.QueuedCount() != 0 {
		t.Fatalf("Clear left active=%d queued=%d", ctrl.ActiveCount(), ctrl.QueuedCount())
	}
	clearReasons := 0
	for _, ev := range events[beforeClear:] {
		if len(ev) >= 6 && ev[len(ev)-6:] == ":clear" {
			clearReasons++
		}
	}
	if clearReasons != 5 {
		t.Fatalf("Clear dismiss events = %v", events[beforeClear:])
	}
	commit(t, win)
	for _, id := range []string{"a", "d", "d-2", "f", "g"} {
		if debugVisibleByName(t, win, "nm.main.toast["+id+"]") {
			t.Fatalf("toast %s still visible after Clear", id)
		}
	}
}

func TestNotificationManagerTimeoutProgressHoverPauseAndReducedMotion(t *testing.T) {
	app := newTestApp(t, 760, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 600)
	root := resetRoot(t, win, p.Background2)

	var dismissed []string
	var dismissedReasons []fluent.ToastDismissReason
	var shown []string
	var ctrl *fluent.NotificationManagerController
	mgr := kit.NotificationManager(root,
		fluent.NotificationCorner(fluent.ToastBottomLeft),
		fluent.NotificationTimeout(1000),
		fluent.NotificationShowProgress(true),
		fluent.NotificationPauseOnHover(true),
		fluent.NotificationOnShow(func(id string) { shown = append(shown, id) }),
		fluent.NotificationOnDismiss(func(id string, reason fluent.ToastDismissReason) {
			dismissed = append(dismissed, id)
			dismissedReasons = append(dismissedReasons, reason)
		}),
		fluent.NotificationControl(func(c *fluent.NotificationManagerController) { ctrl = c }),
		fluent.DebugName("nm.time"),
	)
	if ctrl == nil {
		t.Fatal("controller missing")
	}
	commit(t, win)
	id := mgr.Show(fluent.Toast{ID: "t1", Title: "Auto", Message: "Times out"})
	if id != "t1" {
		t.Fatalf("show id = %q", id)
	}
	commit(t, win)
	if ctrl.ActiveCount() != 1 || !debugVisibleByName(t, win, "nm.time.toast[t1]") {
		t.Fatal("auto toast not visible")
	}
	anim := ctrl.Animation("t1")
	if anim == nil {
		t.Fatal("auto toast animation missing")
	}
	if pct := toastStyleWidthPercent(t, win, "nm.time.toast[t1].progress.fill"); !popoverNear(float32(pct), 100) {
		t.Fatalf("initial progress width = %v, want 100", pct)
	}
	rect := layoutOf(t, elementByDebugName(t, win, "nm.time.toast[t1]"))
	if rect.X < 0 || rect.Y < 0 || rect.X+rect.W > 760 || rect.Y+rect.H > 600 {
		t.Fatalf("bottom-left toast rect %+v outside viewport", rect)
	}
	if !popoverNear(rect.X, 16) || !popoverNear(rect.Y+rect.H, 600-16) {
		t.Fatalf("bottom-left toast rect %+v not at corner", rect)
	}

	// Progress fill width depletes linearly while playing.
	if err := app.Frame(0.4); err != nil {
		t.Fatalf("App.Frame(0.4): %v", err)
	}
	commit(t, win)
	if ctrl.ActiveCount() != 1 {
		t.Fatal("toast dismissed before timeout")
	}
	pct := toastStyleWidthPercent(t, win, "nm.time.toast[t1].progress.fill")
	if pct >= 95 || pct <= 25 {
		t.Fatalf("progress width after 0.4s = %v, want between 25 and 95", pct)
	}

	// Hover pauses the timeout/progress animation.
	rect = layoutOf(t, elementByDebugName(t, win, "nm.time.toast[t1]"))
	if err := win.InjectPointer(wenyi.PointerMove, rect.X+rect.W/2, rect.Y+rect.H/2, 0); err != nil {
		t.Fatalf("hover toast: %v", err)
	}
	commit(t, win)
	if info, err := anim.Info(); err != nil || info.State != wenyi.AnimationStatePaused {
		t.Fatalf("hover animation info = %+v err=%v, want paused", info, err)
	}
	pctPaused := toastStyleWidthPercent(t, win, "nm.time.toast[t1].progress.fill")
	if err := app.Frame(1.2); err != nil {
		t.Fatalf("App.Frame paused: %v", err)
	}
	commit(t, win)
	if ctrl.ActiveCount() != 1 {
		t.Fatal("paused toast auto-dismissed while hovered")
	}
	if got := toastStyleWidthPercent(t, win, "nm.time.toast[t1].progress.fill"); !popoverNear(float32(got), float32(pctPaused)) {
		t.Fatalf("paused progress width changed: %v -> %v", pctPaused, got)
	}
	// Leave: animation resumes and completes at the remaining timeout.
	if err := win.InjectPointer(wenyi.PointerMove, 1, 1, 0); err != nil {
		t.Fatalf("leave toast: %v", err)
	}
	commit(t, win)
	if info, err := anim.Info(); err != nil || info.State != wenyi.AnimationStatePlaying {
		t.Fatalf("resumed animation info = %+v err=%v, want playing", info, err)
	}
	if err := app.Frame(0.3); err != nil {
		t.Fatalf("App.Frame resume 0.3: %v", err)
	}
	commit(t, win)
	if ctrl.ActiveCount() != 1 {
		t.Fatal("toast dismissed before remaining timeout elapsed")
	}
	if err := app.Frame(0.4); err != nil {
		t.Fatalf("App.Frame complete: %v", err)
	}
	commit(t, win)
	if ctrl.ActiveCount() != 0 {
		t.Fatalf("toast still active after timeout: %d", ctrl.ActiveCount())
	}
	if len(dismissed) != 1 || dismissed[0] != "t1" || dismissedReasons[0] != fluent.ToastDismissTimeout {
		t.Fatalf("timeout dismiss = %v/%v", dismissed, dismissedReasons)
	}

	// Queue with MaxVisible 1: queued toast starts its timer only after the
	// first auto-dismisses, and auto-dismisses in turn.
	var qCtrl *fluent.NotificationManagerController
	var qShown, qDismissed []string
	queueMgr := kit.NotificationManager(root,
		fluent.NotificationMaxVisible(1),
		fluent.NotificationTimeout(1000),
		fluent.NotificationOnShow(func(id string) { qShown = append(qShown, id) }),
		fluent.NotificationOnDismiss(func(id string, reason fluent.ToastDismissReason) {
			qDismissed = append(qDismissed, id+":"+string(reason))
		}),
		fluent.NotificationControl(func(c *fluent.NotificationManagerController) { qCtrl = c }),
		fluent.DebugName("nm.queue"),
	)
	commit(t, win)
	queueMgr.Show(fluent.Toast{ID: "q1", Title: "One", Message: "First"})
	queueMgr.Show(fluent.Toast{ID: "q2", Title: "Two", Message: "Second"})
	commit(t, win)
	if qCtrl.ActiveCount() != 1 || qCtrl.QueuedCount() != 1 || len(qShown) != 1 || qShown[0] != "q1" {
		t.Fatalf("queue initial active=%d queued=%d shown=%v", qCtrl.ActiveCount(), qCtrl.QueuedCount(), qShown)
	}
	if an := qCtrl.Animation("q2"); an != nil {
		if info, err := an.Info(); err != nil || info.State == wenyi.AnimationStatePlaying {
			t.Fatalf("queued q2 animation state = %+v err=%v, want not playing", info, err)
		}
	}
	if err := app.Frame(1.1); err != nil {
		t.Fatalf("App.Frame q1: %v", err)
	}
	commit(t, win)
	if len(qDismissed) != 1 || qDismissed[0] != "q1:timeout" {
		t.Fatalf("q1 dismiss = %v", qDismissed)
	}
	if qCtrl.ActiveCount() != 1 || qCtrl.QueuedCount() != 0 || len(qShown) != 2 || qShown[1] != "q2" {
		t.Fatalf("queue promote active=%d queued=%d shown=%v", qCtrl.ActiveCount(), qCtrl.QueuedCount(), qShown)
	}
	if qCtrl.Animation("q2") == nil {
		t.Fatal("promoted q2 has no animation")
	}
	if err := app.Frame(1.1); err != nil {
		t.Fatalf("App.Frame q2: %v", err)
	}
	commit(t, win)
	if qCtrl.ActiveCount() != 0 || len(qDismissed) != 2 || qDismissed[1] != "q2:timeout" {
		t.Fatalf("q2 auto-dismiss active=%d dismissed=%v", qCtrl.ActiveCount(), qDismissed)
	}

	// Persistent toast never times out and has no progress bar; ShowProgress(false)
	// hides the bar while keeping timeout behavior.
	var persistCtrl *fluent.NotificationManagerController
	persistMgr := kit.NotificationManager(root,
		fluent.NotificationTimeout(300),
		fluent.NotificationShowProgress(false),
		fluent.NotificationControl(func(c *fluent.NotificationManagerController) { persistCtrl = c }),
		fluent.DebugName("nm.persist"),
	)
	commit(t, win)
	persistMgr.Show(fluent.Toast{ID: "p", Title: "Persistent", TimeoutMS: -1})
	persistMgr.Show(fluent.Toast{ID: "n", Title: "No progress", TimeoutMS: 300})
	commit(t, win)
	if menuNodeExists(t, win, "nm.persist.toast[n].progress") || menuNodeExists(t, win, "nm.persist.toast[p].progress") {
		t.Fatal("ShowProgress(false) rendered progress bars")
	}
	if persistCtrl.Animation("p") != nil || persistCtrl.Animation("n") == nil {
		t.Fatal("persistent/no-progress animation state wrong")
	}
	if err := app.Frame(0.4); err != nil {
		t.Fatalf("App.Frame no-progress: %v", err)
	}
	commit(t, win)
	if got := persistCtrl.ActiveIDs(); len(got) != 1 || got[0] != "p" {
		t.Fatalf("no-progress active = %v, want [p]", got)
	}
	if err := app.Frame(2.0); err != nil {
		t.Fatalf("App.Frame persistent: %v", err)
	}
	commit(t, win)
	if got := persistCtrl.ActiveIDs(); len(got) != 1 || got[0] != "p" {
		t.Fatalf("persistent toast timed out: %v", got)
	}
	persistCtrl.Dismiss("p")

	// Reduced-motion Design keeps the progress bar static while timeout still
	// completes; compact density tightens card geometry.
	rmApp := newTestApp(t, 640, 480)
	design := fluent.WinUIDesign(fluent.LightPalette())
	design.Appearance.ReducedMotion = true
	rmKit := fluent.New(fluent.WithDesign(design), fluent.WithDensity(fluent.CompactDensity))
	if err := rmApp.Use(rmKit); err != nil {
		t.Fatal(err)
	}
	rmPal := rmKit.Palette()
	rmWin := newTestWindow(t, rmApp, 640, 480)
	rmRoot := resetRoot(t, rmWin, rmPal.Background2)
	compact := rmKit.Design().Metrics.Toast
	comfortable := fluent.WinUIMetrics().Toast
	if comfortable.Width != 360 || comfortable.Padding != 12 || comfortable.Margin != 16 || comfortable.DismissSize != 28 {
		t.Fatalf("comfortable ToastMetrics = %+v", comfortable)
	}
	if compact.Width != 320 || compact.Padding != 8 || compact.Margin != 12 || compact.DismissSize != 24 {
		t.Fatalf("compact ToastMetrics = %+v", compact)
	}
	var rmCtrl *fluent.NotificationManagerController
	var rmDismissed []fluent.ToastDismissReason
	rmMgr := rmKit.NotificationManager(rmRoot,
		fluent.NotificationCorner(fluent.ToastTopLeft),
		fluent.NotificationTimeout(1000),
		fluent.NotificationOnDismiss(func(id string, reason fluent.ToastDismissReason) {
			rmDismissed = append(rmDismissed, reason)
		}),
		fluent.NotificationControl(func(c *fluent.NotificationManagerController) { rmCtrl = c }),
		fluent.DebugName("nm.rm"),
	)
	commit(t, rmWin)
	rmMgr.Show(fluent.Toast{ID: "r", Title: "Reduced", Message: "No motion"})
	commit(t, rmWin)
	if rmCtrl.ActiveCount() != 1 {
		t.Fatal("reduced-motion toast not active")
	}
	rmRect := layoutOf(t, elementByDebugName(t, rmWin, "nm.rm.toast[r]"))
	if rmRect.W != 320 || !popoverNear(rmRect.X, 12) || !popoverNear(rmRect.Y, 12) {
		t.Fatalf("compact reduced-motion toast rect = %+v, want width 320 at 12,12", rmRect)
	}
	if rmRect.H >= 100 {
		t.Fatalf("compact toast height = %v, expected compact card height", rmRect.H)
	}
	if err := rmApp.Frame(0.4); err != nil {
		t.Fatalf("reduced App.Frame(0.4): %v", err)
	}
	commit(t, rmWin)
	if rmCtrl.ActiveCount() != 1 {
		t.Fatal("reduced-motion toast dismissed early")
	}
	if op := toastStyleOpacity(t, rmWin, "nm.rm.toast[r].progress.fill"); !popoverNear(float32(op), 1) {
		t.Fatalf("reduced-motion progress opacity = %v, want static 1", op)
	}
	if err := rmApp.Frame(0.7); err != nil {
		t.Fatalf("reduced App.Frame(0.7): %v", err)
	}
	commit(t, rmWin)
	if rmCtrl.ActiveCount() != 0 || len(rmDismissed) != 1 || rmDismissed[0] != fluent.ToastDismissTimeout {
		t.Fatalf("reduced-motion timeout active=%d reasons=%v", rmCtrl.ActiveCount(), rmDismissed)
	}
}

func TestNotificationManagerSmallViewportBoundsAndAlias(t *testing.T) {
	app := newTestApp(t, 360, 200)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 360, 200)
	root := resetRoot(t, win, p.Background2)

	var ctrl *fluent.NotificationManagerController
	toastMgr := kit.Toast(root,
		fluent.NotificationCorner(fluent.ToastTopLeft),
		fluent.NotificationMaxVisible(3),
		fluent.NotificationWidth(300),
		fluent.NotificationTimeout(5000),
		fluent.NotificationControl(func(c *fluent.NotificationManagerController) { ctrl = c }),
		fluent.DebugName("toast.alias"),
	)
	if toastMgr.Element().DebugName() != "toast.alias" {
		t.Fatalf("toast alias debug name = %q", toastMgr.Element().DebugName())
	}
	commit(t, win)
	toastMgr.Show(fluent.Toast{ID: "s1", Title: "One", Message: "First toast"})
	toastMgr.Show(fluent.Toast{ID: "s2", Title: "Two", Message: "Second toast"})
	toastMgr.Show(fluent.Toast{ID: "s3", Title: "Three", Message: "Third toast"})
	commit(t, win)
	if ctrl == nil {
		t.Fatal("controller missing")
	}
	// Only the toasts that fit inside the 200px viewport height are promoted;
	// the rest stay queued and hidden.
	if ctrl.ActiveCount() != 2 || ctrl.QueuedCount() != 1 {
		t.Fatalf("small viewport active=%d queued=%d, want 2/1", ctrl.ActiveCount(), ctrl.QueuedCount())
	}
	rect1 := layoutOf(t, elementByDebugName(t, win, "toast.alias.toast[s1]"))
	rect2 := layoutOf(t, elementByDebugName(t, win, "toast.alias.toast[s2]"))
	if toastRectsOverlap(rect1, rect2) {
		t.Fatalf("small viewport toasts overlap: %+v / %+v", rect1, rect2)
	}
	for _, r := range []wenyi.Rect{rect1, rect2} {
		if r.X < 0 || r.Y < 0 || r.X+r.W > 360 || r.Y+r.H > 200 {
			t.Fatalf("small viewport toast %+v escaped bounds", r)
		}
	}
	if debugVisibleByName(t, win, "toast.alias.toast[s3]") {
		t.Fatal("queued third toast is visible in small viewport")
	}
	ctrl.Dismiss("s1")
	commit(t, win)
	if ctrl.ActiveCount() != 2 || ctrl.QueuedCount() != 0 || !debugVisibleByName(t, win, "toast.alias.toast[s3]") {
		t.Fatalf("after dismiss active=%d queued=%d s3Visible=%v",
			ctrl.ActiveCount(), ctrl.QueuedCount(), debugVisibleByName(t, win, "toast.alias.toast[s3]"))
	}
	rect2 = layoutOf(t, elementByDebugName(t, win, "toast.alias.toast[s2]"))
	rect3 := layoutOf(t, elementByDebugName(t, win, "toast.alias.toast[s3]"))
	if toastRectsOverlap(rect2, rect3) || rect3.Y+rect3.H > 200 {
		t.Fatalf("promoted small toast overlap/bounds: %+v / %+v", rect2, rect3)
	}
}
