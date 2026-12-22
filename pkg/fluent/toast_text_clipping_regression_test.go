// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestToastTextIsNotClippedByScrollViewport(t *testing.T) {
	app := newTestApp(t, 520, 420)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 520, 420)
	root := resetRoot(t, win, kit.Palette().Background2)
	var ctrl *fluent.NotificationManagerController
	mgr := kit.NotificationManager(root,
		fluent.NotificationWidth(320), fluent.NotificationTimeout(-1),
		fluent.NotificationControl(func(c *fluent.NotificationManagerController) { ctrl = c }),
		fluent.DebugName("reg.toast.clip"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("notification controller missing")
	}
	checkInside := func(t *testing.T, name string, child, parent wenyi.Rect) {
		t.Helper()
		if child.X < parent.X-0.5 || child.Y < parent.Y-0.5 ||
			child.X+child.W > parent.X+parent.W+0.5 || child.Y+child.H > parent.Y+parent.H+0.5 {
			t.Errorf("%s rect %+v escapes %s rect %+v", name, child, name, parent)
		}
	}
	showAndCheck := func(t *testing.T, id string, toast fluent.Toast, expectAction bool) {
		t.Helper()
		mgr.Show(toast)
		commit(t, win)
		card := elementByDebugName(t, win, "reg.toast.clip.toast["+id+"]")
		cardRect := layoutOf(t, card)
		if debugVisibleByName(t, win, "reg.toast.clip.toast["+id+"].body-scroll") {
			t.Errorf("%s non-clamped toast unexpectedly has visible body-scroll", id)
		}
		title := elementByDebugName(t, win, "reg.toast.clip.toast["+id+"].title")
		titleRect := layoutOf(t, title)
		checkInside(t, id+".title", titleRect, cardRect)
		if toast.Message != "" {
			msg := elementByDebugName(t, win, "reg.toast.clip.toast["+id+"].message")
			msgRect := layoutOf(t, msg)
			checkInside(t, id+".message", msgRect, cardRect)
		}
		if expectAction {
			action := elementByDebugName(t, win, "reg.toast.clip.toast["+id+"].action")
			actionRect := layoutOf(t, action)
			checkInside(t, id+".action", actionRect, cardRect)
			if actionRect.W < 64 {
				t.Errorf("%s action width = %v, want at least small button MinWidth 64", id, actionRect.W)
			}
		}
		ctrl.Dismiss(id)
		commit(t, win)
	}

	// Reproduction 1: heuristic previously estimated the message as one line.
	showAndCheck(t, "v", fluent.Toast{
		ID:      "v",
		Title:   "WWWWWWWWWWWW",
		Message: "MMMMMMMMMMWW MMMMMM",
	}, false)
	// Reproduction 2: action button wider than the old actionWidth estimate.
	showAndCheck(t, "a", fluent.Toast{
		ID:          "a",
		Title:       "Update available",
		Message:     "A new version of the application is ready to install.",
		ActionLabel: "Install",
	}, true)
	// Reproduction 3: horizontal title clip with an action button.
	showAndCheck(t, "h", fluent.Toast{
		ID:          "h",
		Title:       "WWWWWWWWWWWW",
		ActionLabel: "Retry",
	}, true)

	// A genuinely tall toast still clamps and scrolls; its inner text width is
	// bounded by the real scroll viewport so no horizontal content is unreachable.
	tall := ""
	for i := 0; i < 40; i++ {
		tall += "This is a very tall toast body that must scroll inside the bounded card. "
	}
	mgr.Show(fluent.Toast{ID: "tall", Title: "Tall", Message: tall})
	commit(t, win)
	scroll := elementByDebugName(t, win, "reg.toast.clip.toast[tall].body-scroll")
	if !scroll.Visible() {
		t.Fatal("tall toast body-scroll is not visible")
	}
	if scroll.MaxOffset() <= 0 {
		t.Errorf("tall toast MaxOffset = %v, want > 0", scroll.MaxOffset())
	}
	scrollRect := layoutOf(t, scroll)
	titleRect := layoutOf(t, elementByDebugName(t, win, "reg.toast.clip.toast[tall].title"))
	msgRect := layoutOf(t, elementByDebugName(t, win, "reg.toast.clip.toast[tall].message"))
	if titleRect.X < scrollRect.X-0.5 || titleRect.X+titleRect.W > scrollRect.X+scrollRect.W+0.5 {
		t.Errorf("tall toast title horizontally exceeds scroll viewport: title=%+v scroll=%+v", titleRect, scrollRect)
	}
	if msgRect.X < scrollRect.X-0.5 || msgRect.X+msgRect.W > scrollRect.X+scrollRect.W+0.5 {
		t.Errorf("tall toast message horizontally exceeds scroll viewport: message=%+v scroll=%+v", msgRect, scrollRect)
	}
	cardRect := layoutOf(t, elementByDebugName(t, win, "reg.toast.clip.toast[tall]"))
	if cardRect.Y < 0 || cardRect.Y+cardRect.H > 420.5 {
		t.Errorf("tall toast escaped viewport: %+v", cardRect)
	}
}
