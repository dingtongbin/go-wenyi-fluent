// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func pointerClick(t *testing.T, win *wenyi.Window, r wenyi.Rect) {
	t.Helper()
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	if err := win.InjectPointer(wenyi.PointerMove, cx, cy, 0); err != nil {
		t.Fatalf("pointer move: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerDown, cx, cy, 1); err != nil {
		t.Fatalf("pointer down: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerUp, cx, cy, 1); err != nil {
		t.Fatalf("pointer up: %v", err)
	}
}

func elementByDebugName(t *testing.T, win *wenyi.Window, name string) *wenyi.Element {
	t.Helper()
	snap, err := win.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	node := snap.FindByDebugName(name)
	if node == nil {
		t.Fatalf("debug name %q not found", name)
	}
	el, err := win.Wrap(node.ID)
	if err != nil {
		t.Fatalf("Wrap(%q): %v", name, err)
	}
	return el
}

// TestFocusVisibleInteractiveControls verifies that every interactive Fluent
// control with a WinUI double focus ring follows the native focus-visible
// state: pointer clicks keep logical focus without painting the ring, while
// programmatic/keyboard focus paints the 2px outer + 1px inner ring.
func TestFocusVisibleInteractiveControls(t *testing.T) {
	for _, tc := range []struct {
		name string
		p    fluent.Palette
	}{
		{"light", fluent.LightPalette()},
		{"dark", fluent.DarkPalette()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := newTestApp(t, 560, 760)
			kit := fluent.New(fluent.WithPalette(tc.p))
			if err := app.Use(kit); err != nil {
				t.Fatal(err)
			}
			p := kit.Palette()
			win := newTestWindow(t, app, 560, 760)
			root := resetRoot(t, win, p.Background2)
			col := kit.Column(root, fluent.Padding(20), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
			anchor := kit.Button(col, "Anchor", fluent.ButtonSecondary, fluent.DebugName("test.anchor"))
			button := kit.Button(col, "Target", fluent.ButtonSecondary)
			iconButton := kit.IconButton(col, fluent.IconAdd)
			checkbox := kit.Checkbox(col, "Check", true)
			radio := kit.Radio(col, "Radio", true)
			sw := kit.Switch(col, "Switch", false)
			slider := kit.Slider(col, 50, fluent.Width(200))
			kit.Tabs(col, []fluent.TabItem{{Label: "One"}, {Label: "Two"}})
			card := kit.Card(col, fluent.Interactive(), fluent.OnClick(func(*wenyi.Element) {}), fluent.Padding(8))
			kit.Text(card, "Card")
			commit(t, win)
			tabButton := elementByDebugName(t, win, "fluent.tabs.tab[0].button")

			controls := []struct {
				name string
				el   *wenyi.Element
			}{
				{"button", button},
				{"iconbutton", iconButton},
				{"checkbox", checkbox},
				{"radio", radio},
				{"switch", sw},
				{"slider", slider},
				{"tabs", tabButton},
				{"card", card},
			}
			assertRing := func(t *testing.T, el *wenyi.Element, want bool) {
				t.Helper()
				img := capture(t, win)
				r := layoutOf(t, el)
				x := int(r.X)
				y := int(r.Y + r.H/2)
				outer := colorNear(img.at(x, y), p.StrokeFocus2, 2)
				inner := colorNear(img.at(x+2, y), p.StrokeFocus1, 2)
				if want && (!outer || !inner) {
					t.Errorf("expected focus ring at (%d,%d)/(%d,%d): outer=%v inner=%v", x, y, x+2, y, outer, inner)
				}
				if !want && outer {
					t.Errorf("unexpected focus ring at (%d,%d): outer=%v inner=%v", x, y, outer, inner)
				}
			}
			for _, control := range controls {
				// Pointer click focuses the control without a keyboard ring.
				pointerClick(t, win, layoutOf(t, control.el))
				commit(t, win)
				if err := app.Frame(0.25); err != nil {
					t.Fatalf("Frame settle %s click: %v", control.name, err)
				}
				commit(t, win)
				if !control.el.Focused() || control.el.FocusVisible() {
					t.Fatalf("%s click focus = focused:%v visible:%v, want true/false",
						control.name, control.el.Focused(), control.el.FocusVisible())
				}
				assertRing(t, control.el, false)

				// Programmatic focus on an unfocused control uses keyboard
				// modality and shows the ring.
				if err := anchor.Focus(); err != nil {
					t.Fatalf("anchor focus: %v", err)
				}
				if err := control.el.Focus(); err != nil {
					t.Fatalf("%s focus: %v", control.name, err)
				}
				commit(t, win)
				if !control.el.Focused() || !control.el.FocusVisible() {
					t.Fatalf("%s programmatic focus = focused:%v visible:%v, want true/true",
						control.name, control.el.Focused(), control.el.FocusVisible())
				}
				assertRing(t, control.el, true)

				// Clicking again drops back to pointer modality and hides the ring.
				pointerClick(t, win, layoutOf(t, control.el))
				commit(t, win)
				if err := app.Frame(0.25); err != nil {
					t.Fatalf("Frame settle %s re-click: %v", control.name, err)
				}
				commit(t, win)
				if !control.el.Focused() || control.el.FocusVisible() {
					t.Fatalf("%s re-click focus = focused:%v visible:%v, want true/false",
						control.name, control.el.Focused(), control.el.FocusVisible())
				}
				assertRing(t, control.el, false)
			}
		})
	}
}

// TestFocusVisibleKeyboardTabAndInputs verifies Tab navigation paints the
// keyboard ring and that text inputs keep their Fluent focus underline for
// pointer focus without a double focus ring.
func TestFocusVisibleKeyboardTabAndInputs(t *testing.T) {
	for _, tc := range []struct {
		name string
		p    fluent.Palette
	}{
		{"light", fluent.LightPalette()},
		{"dark", fluent.DarkPalette()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := newTestApp(t, 520, 520)
			kit := fluent.New(fluent.WithPalette(tc.p))
			if err := app.Use(kit); err != nil {
				t.Fatal(err)
			}
			p := kit.Palette()
			win := newTestWindow(t, app, 520, 520)
			root := resetRoot(t, win, p.Background2)
			col := kit.Column(root, fluent.Padding(20), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))
			button := kit.Button(col, "Start", fluent.ButtonSecondary)
			checkbox := kit.Checkbox(col, "Next", true)
			box := kit.TextBox(col, "text", fluent.Width(240))
			area := kit.TextArea(col, "notes", fluent.Width(240), fluent.Height(80))
			commit(t, win)

			// Click the button, then Tab to the checkbox: keyboard focus paints the ring.
			pointerClick(t, win, layoutOf(t, button))
			commit(t, win)
			if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyTab, 0); err != nil {
				t.Fatalf("Tab: %v", err)
			}
			commit(t, win)
			if !checkbox.Focused() || !checkbox.FocusVisible() {
				t.Fatalf("Tab focus = focused:%v visible:%v, want true/true",
					checkbox.Focused(), checkbox.FocusVisible())
			}
			img := capture(t, win)
			r := layoutOf(t, checkbox)
			if got := img.at(int(r.X), int(r.Y+r.H/2)); !colorNear(got, p.StrokeFocus2, 2) {
				t.Errorf("keyboard checkbox outer ring = %+v, want %+v", got, p.StrokeFocus2)
			}
			if got := img.at(int(r.X)+2, int(r.Y+r.H/2)); !colorNear(got, p.StrokeFocus1, 2) {
				t.Errorf("keyboard checkbox inner ring = %+v, want %+v", got, p.StrokeFocus1)
			}

			// Pointer clicks on inputs keep the Fluent focus accent underline.
			for _, input := range []struct {
				name string
				el   *wenyi.Element
			}{{"textbox", box}, {"textarea", area}} {
				before := layoutOf(t, input.el)
				pointerClick(t, win, before)
				commit(t, win)
				if !input.el.Focused() {
					t.Fatalf("%s click did not focus", input.name)
				}
				if after := layoutOf(t, input.el); after != before {
					t.Errorf("%s click shifted layout %+v -> %+v", input.name, before, after)
				}
				img := capture(t, win)
				assertInputEdges(t, input.name+" pointer focus", img, before,
					p.Stroke1, p.CompoundBrandStroke, p.Background1, true)
				// Inputs paint the outline/underline accent, not the double ring.
				x := int(before.X)
				y := int(before.Y + before.H/2)
				if colorNear(img.at(x, y), p.StrokeFocus2, 2) && !colorNear(p.StrokeFocus2, p.CompoundBrandStroke, 2) {
					t.Errorf("%s pointer focus painted a double ring at left edge", input.name)
				}
			}
		})
	}
}
