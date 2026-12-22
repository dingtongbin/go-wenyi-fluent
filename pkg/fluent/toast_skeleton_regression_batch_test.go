// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"math"
	"strings"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestToastPromotionSpacingAndTallBodyClamp(t *testing.T) {
	// Measure a standard card height first.
	app := newTestApp(t, 480, 420)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 480, 420)
	root := resetRoot(t, win, kit.Palette().Background2)
	var ctrl *fluent.NotificationManagerController
	mgr := kit.NotificationManager(root, fluent.NotificationTimeout(-1),
		fluent.NotificationControl(func(c *fluent.NotificationManagerController) { ctrl = c }), fluent.DebugName("reg.toast.measure"))
	commit(t, win)
	mgr.Show(fluent.Toast{ID: "m", Title: "Title", Message: "Body"})
	commit(t, win)
	cardH := layoutOf(t, elementByDebugName(t, win, "reg.toast.measure.toast[m]")).H
	ctrl.Dismiss("m")
	commit(t, win)
	metrics := kit.Design().Metrics.Toast
	// Height where two cards fit only if inter-card spacing is omitted.
	tightH := int(math.Ceil(float64(2*metrics.Margin + 2*cardH + metrics.Spacing - 2)))
	app2 := newTestApp(t, 480, tightH)
	kit2 := fluent.New()
	if err := app2.Use(kit2); err != nil {
		t.Fatal(err)
	}
	win2 := newTestWindow(t, app2, 480, tightH)
	root2 := resetRoot(t, win2, kit2.Palette().Background2)
	var ctrl2 *fluent.NotificationManagerController
	mgr2 := kit2.NotificationManager(root2, fluent.NotificationTimeout(-1),
		fluent.NotificationMaxVisible(3),
		fluent.NotificationControl(func(c *fluent.NotificationManagerController) { ctrl2 = c }), fluent.DebugName("reg.toast.tight"))
	commit(t, win2)
	mgr2.Show(fluent.Toast{ID: "a", Title: "A", Message: "Body A"})
	mgr2.Show(fluent.Toast{ID: "b", Title: "B", Message: "Body B"})
	commit(t, win2)
	if ctrl2.ActiveCount() != 1 || ctrl2.QueuedCount() != 1 {
		t.Errorf("tight stack active=%d queued=%d, want 1/1 (spacing included in promotion)", ctrl2.ActiveCount(), ctrl2.QueuedCount())
	}

	// Very tall toast clamps to the viewport and scrolls its body while keeping
	// dismiss/action reachable.
	app3 := newTestApp(t, 420, 210)
	kit3 := fluent.New()
	if err := app3.Use(kit3); err != nil {
		t.Fatal(err)
	}
	win3 := newTestWindow(t, app3, 420, 210)
	root3 := resetRoot(t, win3, kit3.Palette().Background2)
	var ctrl3 *fluent.NotificationManagerController
	mgr3 := kit3.NotificationManager(root3, fluent.NotificationTimeout(-1),
		fluent.NotificationWidth(320), fluent.NotificationMaxVisible(2),
		fluent.NotificationControl(func(c *fluent.NotificationManagerController) { ctrl3 = c }), fluent.DebugName("reg.toast.tall"))
	commit(t, win3)
	long := strings.Repeat("This is a very tall toast body that must scroll inside the bounded card. ", 40)
	mgr3.Show(fluent.Toast{ID: "tall", Title: "Tall", Message: long, ActionLabel: "Retry"})
	commit(t, win3)
	rect := layoutOf(t, elementByDebugName(t, win3, "reg.toast.tall.toast[tall]"))
	if rect.Y < 0 || rect.Y+rect.H > 210.5 {
		t.Errorf("tall toast rect %+v escaped viewport height 210", rect)
	}
	scroll := elementByDebugName(t, win3, "reg.toast.tall.toast[tall].body-scroll")
	if scroll == nil || scroll.MaxOffset() <= 0 {
		t.Errorf("tall toast body scroll MaxOffset = %v, want > 0", func() float64 {
			if scroll == nil {
				return 0
			}
			return scroll.MaxOffset()
		}())
	}
	dismiss := elementByDebugName(t, win3, "reg.toast.tall.toast[tall].dismiss")
	if !dismiss.Focusable() {
		t.Error("tall toast dismiss button is not reachable/focusable")
	}
	clickElement(t, win3, dismiss)
	commit(t, win3)
	if ctrl3.ActiveCount() != 0 {
		t.Error("tall toast dismiss button did not dismiss")
	}
}

func TestSkeletonShimmerSweepAllShapes(t *testing.T) {
	app := newTestApp(t, 640, 420)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 640, 420)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	var rectCtrl, circleCtrl, textCtrl *fluent.SkeletonController
	rect := kit.Skeleton(col, fluent.SkeletonRectangle, fluent.Width(200), fluent.Height(20),
		fluent.SkeletonShimmer(), fluent.SkeletonControl(func(c *fluent.SkeletonController) { rectCtrl = c }), fluent.DebugName("reg.sk.rect"))
	circle := kit.Skeleton(col, fluent.SkeletonCircle, fluent.SkeletonShimmer(),
		fluent.SkeletonControl(func(c *fluent.SkeletonController) { circleCtrl = c }), fluent.DebugName("reg.sk.circle"))
	text := kit.Skeleton(col, fluent.SkeletonText, fluent.Width(220), fluent.SkeletonShimmer(),
		fluent.SkeletonControl(func(c *fluent.SkeletonController) { textCtrl = c }), fluent.DebugName("reg.sk.text"))
	commit(t, win)
	if rectCtrl == nil || circleCtrl == nil || textCtrl == nil {
		t.Fatal("skeleton controllers missing")
	}
	p := kit.Palette()
	for _, tc := range []struct {
		name string
		el   *wenyi.Element
		ctrl *fluent.SkeletonController
	}{
		{"rect", rect, rectCtrl},
		{"circle", circle, circleCtrl},
		{"text", text, textCtrl},
	} {
		if err := tc.ctrl.Animation().Seek(0); err != nil {
			t.Fatal(err)
		}
		commit(t, win)
		before := capture(t, win)
		r := layoutOf(t, tc.el)
		base := before.at(int(r.X+2), int(r.Y+r.H/2))
		if err := tc.ctrl.Animation().Seek(600); err != nil {
			t.Fatal(err)
		}
		commit(t, win)
		mid := capture(t, win)
		if got := mid.at(int(r.X+r.W/2), int(r.Y+r.H/2)); colorNear(got, base, 3) {
			t.Errorf("%s skeleton sweep did not change center pixel: base=%+v mid=%+v", tc.name, base, got)
		}
	}
	_ = p
}
