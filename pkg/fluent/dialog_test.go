// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func dialogClickAt(t *testing.T, win *wenyi.Window, x, y float32) {
	t.Helper()
	if err := win.InjectPointer(wenyi.PointerMove, x, y, 0); err != nil {
		t.Fatalf("pointer move: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerDown, x, y, 1); err != nil {
		t.Fatalf("pointer down: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerUp, x, y, 1); err != nil {
		t.Fatalf("pointer up: %v", err)
	}
	commit(t, win)
}

// TestContentDialogNativeCloseCallbacks exercises every close path and verifies
// that the Fluent callbacks fire exactly once per native Modal confirm/cancel
// action while the scrim follows the lifecycle events.
func TestContentDialogNativeCloseCallbacks(t *testing.T) {
	app := newTestApp(t, 640, 480)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 480)
	root := resetRoot(t, win, p.Background2)

	var confirms, cancels int
	dialog := kit.ContentDialog(root, "Delete file?", "This action cannot be undone.",
		fluent.ConfirmLabel("Delete"), fluent.CancelLabel("Keep"),
		fluent.OnConfirm(func(*wenyi.Element) { confirms++ }),
		fluent.OnCancel(func(*wenyi.Element) { cancels++ }))
	commit(t, win)

	scrimVisible := func(t *testing.T) bool {
		t.Helper()
		snap, err := win.TreeSnapshot()
		if err != nil {
			t.Fatalf("TreeSnapshot: %v", err)
		}
		node := snap.FindByDebugName("fluent.dialog.scrim")
		if node == nil {
			t.Fatalf("dialog scrim node missing")
		}
		el, err := win.Wrap(node.ID)
		if err != nil {
			t.Fatalf("wrap scrim: %v", err)
		}
		info, err := el.Info()
		if err != nil {
			t.Fatalf("scrim info: %v", err)
		}
		return info.State&wenyi.ComponentStateVisible != 0
	}
	openDialog := func(t *testing.T) {
		t.Helper()
		if err := dialog.SetOpen(true); err != nil {
			t.Fatalf("SetOpen(true): %v", err)
		}
		commit(t, win)
		if !dialog.Open() {
			t.Fatalf("dialog did not open")
		}
		if !scrimVisible(t) {
			t.Fatalf("scrim not visible after open")
		}
	}
	resetCounts := func() { confirms, cancels = 0, 0 }
	checkClosed := func(t *testing.T, label string) {
		t.Helper()
		if dialog.Open() {
			t.Errorf("%s: dialog still open", label)
		}
		if scrimVisible(t) {
			t.Errorf("%s: scrim still visible", label)
		}
	}
	clickLabel := func(t *testing.T, label string) {
		t.Helper()
		tree := readTree(t, win)
		node := tree.findTextNode(label)
		if node == nil {
			t.Fatalf("%q label missing", label)
		}
		r := nodeLayout(node)
		dialogClickAt(t, win, r.X+r.W/2, r.Y+r.H/2)
	}

	// Confirm button.
	resetCounts()
	openDialog(t)
	clickLabel(t, "Delete")
	checkClosed(t, "confirm button")
	if confirms != 1 || cancels != 0 {
		t.Fatalf("confirm button callbacks confirm=%d cancel=%d, want 1/0", confirms, cancels)
	}

	// Cancel button.
	resetCounts()
	openDialog(t)
	clickLabel(t, "Keep")
	checkClosed(t, "cancel button")
	if confirms != 0 || cancels != 1 {
		t.Fatalf("cancel button callbacks confirm=%d cancel=%d, want 0/1", confirms, cancels)
	}

	// Escape.
	resetCounts()
	openDialog(t)
	if err := win.InjectKey(wenyi.KeyDown, 27, 0); err != nil { // Escape
		t.Fatalf("Escape: %v", err)
	}
	commit(t, win)
	checkClosed(t, "escape")
	if confirms != 0 || cancels != 1 {
		t.Fatalf("escape callbacks confirm=%d cancel=%d, want 0/1", confirms, cancels)
	}

	// Backdrop click.
	resetCounts()
	openDialog(t)
	dialogClickAt(t, win, 4, 4)
	checkClosed(t, "backdrop")
	if confirms != 0 || cancels != 1 {
		t.Fatalf("backdrop callbacks confirm=%d cancel=%d, want 0/1", confirms, cancels)
	}

	// Enter on a focused Modal.
	resetCounts()
	openDialog(t)
	if err := dialog.Focus(); err != nil {
		t.Fatalf("focus dialog: %v", err)
	}
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("Enter: %v", err)
	}
	commit(t, win)
	checkClosed(t, "enter")
	if confirms != 1 || cancels != 0 {
		t.Fatalf("enter callbacks confirm=%d cancel=%d, want 1/0", confirms, cancels)
	}

	// Programmatic Confirm/Cancel actions.
	resetCounts()
	openDialog(t)
	if err := dialog.Confirm(); err != nil {
		t.Fatalf("Confirm: %v", err)
	}
	commit(t, win)
	checkClosed(t, "programmatic confirm")
	if confirms != 1 || cancels != 0 {
		t.Fatalf("Confirm callbacks confirm=%d cancel=%d, want 1/0", confirms, cancels)
	}

	resetCounts()
	openDialog(t)
	if err := dialog.Cancel(); err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	commit(t, win)
	checkClosed(t, "programmatic cancel")
	if confirms != 0 || cancels != 1 {
		t.Fatalf("Cancel callbacks confirm=%d cancel=%d, want 0/1", confirms, cancels)
	}

	// Confirm/Cancel on an already closed dialog must not fire callbacks.
	resetCounts()
	if err := dialog.Confirm(); err != nil {
		t.Fatalf("Confirm closed: %v", err)
	}
	if err := dialog.Cancel(); err != nil {
		t.Fatalf("Cancel closed: %v", err)
	}
	if confirms != 0 || cancels != 0 {
		t.Fatalf("closed Confirm/Cancel callbacks confirm=%d cancel=%d, want 0/0", confirms, cancels)
	}

	// Programmatic SetOpen(false) closes and hides the scrim without firing
	// either callback.
	resetCounts()
	openDialog(t)
	if err := dialog.SetOpen(false); err != nil {
		t.Fatalf("SetOpen(false): %v", err)
	}
	commit(t, win)
	checkClosed(t, "SetOpen(false)")
	if confirms != 0 || cancels != 0 {
		t.Fatalf("SetOpen(false) callbacks confirm=%d cancel=%d, want 0/0", confirms, cancels)
	}
}
