// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// assertInputEdges verifies the uniform 1px outline on top/left/right and the
// bottom stroke. Focused fields paint the entire outline plus the 2px bottom
// accent in the focus color so the underline visibly meets both side borders;
// unfocused fields paint a 1px bottom stroke in the state border color.
func assertInputEdges(t *testing.T, label string, img *bmpImage, r wenyi.Rect, border, accent, background wenyi.Color, focused bool) {
	t.Helper()
	x0 := int(r.X)
	x1 := int(r.X + r.W - 1)
	y0 := int(r.Y)
	y1 := int(r.Y + r.H - 1)
	cx := int(r.X + r.W/2)
	cy := int(r.Y + r.H/2)
	sx := int(r.X + r.W*0.65)

	edges := []struct {
		name string
		x, y int
	}{
		{"top", cx, y0},
		{"left", x0, cy},
		{"right", x1, cy},
	}
	edgeColor := border
	if focused {
		edgeColor = accent
	}
	for _, edge := range edges {
		if got := img.at(edge.x, edge.y); !colorNear(got, edgeColor, 6) {
			t.Errorf("%s %s edge = %+v, want uniform border %+v", label, edge.name, got, edgeColor)
		}
	}
	inner := []struct {
		name string
		x, y int
	}{
		{"below top", cx, y0 + 1},
		{"inside left", x0 + 1, cy},
		{"inside right", x1 - 1, cy},
	}
	for _, point := range inner {
		if got := img.at(point.x, point.y); !colorNear(got, background, 6) {
			t.Errorf("%s %s pixel = %+v, want background %+v", label, point.name, got, background)
		}
	}
	if focused {
		for i, y := range []int{y1, y1 - 1} {
			if got := img.at(sx, y); !colorNear(got, accent, 6) {
				t.Errorf("%s bottom accent row -%d = %+v, want %+v", label, i+1, got, accent)
			}
		}
		// The 2px bottom stroke must span the inner width on both rows...
		for _, y := range []int{y1, y1 - 1} {
			for x := x0 + 4; x <= x1-4; x++ {
				if got := img.at(x, y); !colorNear(got, accent, 6) {
					t.Errorf("%s bottom accent at (%d,%d) = %+v, want %+v", label, x, y, got, accent)
					break
				}
			}
		}
		// ...and bend continuously through the rounded corners. The old
		// square-cornered overlay left a visible background notch between the
		// side border and the inset underline; these corner pixels must all be
		// inked by the rounded ring/underline instead of showing background.
		for _, y := range []int{y1, y1 - 1} {
			for _, dx := range []int{1, 2, 3} {
				if got := img.at(x0+dx, y); colorNear(got, background, 8) {
					t.Errorf("%s bottom-left corner gap at (%d,%d) = %+v", label, x0+dx, y, got)
				}
				if got := img.at(x1-dx, y); colorNear(got, background, 8) {
					t.Errorf("%s bottom-right corner gap at (%d,%d) = %+v", label, x1-dx, y, got)
				}
			}
		}
		if got := img.at(sx, y1-2); !colorNear(got, background, 6) {
			t.Errorf("%s third row from bottom = %+v, want background %+v", label, got, background)
		}
		return
	}
	if got := img.at(sx, y1); !colorNear(got, border, 6) {
		t.Errorf("%s bottom rest border = %+v, want %+v", label, got, border)
	}
	if got := img.at(sx, y1-1); !colorNear(got, background, 6) {
		t.Errorf("%s row above bottom rest border = %+v, want background %+v", label, got, background)
	}
}

// TestInputFamilyFocusRingContinuity covers every InputRecipe-based field so
// the rounded 1px border ring and focused 2px bottom accent stay continuous on
// TextBox, TextArea, SearchBox, Combobox, DatePicker, TimePicker, ColorPicker,
// NumberBox and TagPicker.
func TestInputFamilyFocusRingContinuity(t *testing.T) {
	for _, tc := range []struct {
		name string
		p    fluent.Palette
	}{
		{"light", fluent.LightPalette()},
		{"dark", fluent.DarkPalette()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := newTestApp(t, 760, 620)
			kit := fluent.New(fluent.WithPalette(tc.p))
			if err := app.Use(kit); err != nil {
				t.Fatal(err)
			}
			p := kit.Palette()
			win := newTestWindow(t, app, 760, 620)
			root := resetRoot(t, win, p.Background2)
			col := kit.Column(root, fluent.Padding(16), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))

			box := kit.TextBox(col, "text", fluent.Width(260), fluent.DebugName("ring.textbox"))
			area := kit.TextArea(col, "notes", fluent.Width(260), fluent.Height(60), fluent.DebugName("ring.textarea"))
			search := kit.SearchBox(col, "find", fluent.Width(260), fluent.DebugName("ring.search"))
			combo := kit.Combobox(col,
				fluent.ComboboxItems(fluent.ComboboxItem{Label: "One"}, fluent.ComboboxItem{Label: "Two"}),
				fluent.Width(260), fluent.DebugName("ring.combo"))
			date := kit.DatePicker(col, fluent.Width(260), fluent.DebugName("ring.date"))
			clock := kit.TimePicker(col, fluent.Width(260), fluent.DebugName("ring.time"))
			color := kit.ColorPicker(col, fluent.Width(260), fluent.DebugName("ring.color"))
			number := kit.NumberBox(col, 5, fluent.Width(260), fluent.DebugName("ring.number"))
			_ = number
			tags := kit.TagPicker(col,
				fluent.PickerTokens(
					fluent.PickerToken{ID: "one", Label: "One"},
					fluent.PickerToken{ID: "two", Label: "Two"},
				),
				fluent.PickerItems(fluent.PickerItem{ID: "three", Label: "Three"}),
				fluent.Width(260), fluent.DebugName("ring.tags"))
			_ = tags
			commit(t, win)
			if err := col.Err(); err != nil {
				t.Fatalf("layout errors: %v", err)
			}

			cases := []struct {
				name  string
				root  *wenyi.Element
				input *wenyi.Element
			}{
				{"textbox", box, box},
				{"textarea", area, area},
				{"searchbox", search, search},
				{"combobox", combo, combo},
				{"datepicker", date, date},
				{"timepicker", clock, clock},
				{"colorpicker", color, color},
				{"numberbox", number, elementByDebugName(t, win, "ring.number.input")},
				{"tagpicker", tags, elementByDebugName(t, win, "ring.tags.input")},
			}
			for _, c := range cases {
				assertInputEdges(t, "rest "+c.name, capture(t, win), layoutOf(t, c.root),
					p.Stroke1, p.CompoundBrandStroke, p.Background1, false)
			}
			for _, c := range cases {
				if err := c.input.Focus(); err != nil {
					t.Fatalf("%s focus: %v", c.name, err)
				}
				commit(t, win)
				if !c.input.Focused() {
					t.Fatalf("%s did not report focused", c.name)
				}
				assertInputEdges(t, "focused "+c.name, capture(t, win), layoutOf(t, c.root),
					p.Stroke1, p.CompoundBrandStroke, p.Background1, true)
			}
		})
	}
}

func TestInputFocusUnderlineEdgesLightAndDark(t *testing.T) {
	for _, tc := range []struct {
		name string
		p    fluent.Palette
	}{
		{"light", fluent.LightPalette()},
		{"dark", fluent.DarkPalette()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := newTestApp(t, 560, 680)
			kit := fluent.New(fluent.WithPalette(tc.p))
			if err := app.Use(kit); err != nil {
				t.Fatal(err)
			}
			p := kit.Palette()
			win := newTestWindow(t, app, 560, 680)
			root := resetRoot(t, win, p.Background2)
			col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
			box := kit.TextBox(col, "valid value", fluent.Width(240))
			small := kit.TextBox(col, "small value", fluent.SizeSmall, fluent.Width(200))
			large := kit.TextBox(col, "large value", fluent.SizeLarge, fluent.Width(260))
			invalidBox := kit.TextBox(col, "bad value", fluent.Invalid(), fluent.Width(240))
			area := kit.TextArea(col, "line one", fluent.Width(280), fluent.Height(90))
			invalidArea := kit.TextArea(col, "bad notes", fluent.Invalid(), fluent.Width(280))
			readOnly := kit.TextBox(col, "read only", fluent.ReadOnly(), fluent.Width(240))
			disabledBox := kit.TextBox(col, "locked", fluent.Disabled(), fluent.Width(240))
			secure := kit.TextBox(col, "s3cr3t", fluent.Password(), fluent.Width(240))
			readOnlyArea := kit.TextArea(col, "read only notes", fluent.ReadOnly(), fluent.Width(280), fluent.Height(70))
			disabledArea := kit.TextArea(col, "locked notes", fluent.Disabled(), fluent.Width(280), fluent.Height(60))
			commit(t, win)
			if err := col.Err(); err != nil {
				t.Fatalf("layout errors: %v", err)
			}

			// Resting fields paint a 1px bottom stroke matching their side
			// border, including the invalid red token and disabled stroke.
			img := capture(t, win)
			assertInputEdges(t, "rest textbox", img, layoutOf(t, box), p.Stroke1, p.CompoundBrandStroke, p.Background1, false)
			assertInputEdges(t, "rest small textbox", img, layoutOf(t, small), p.Stroke1, p.CompoundBrandStroke, p.Background1, false)
			assertInputEdges(t, "rest large textbox", img, layoutOf(t, large), p.Stroke1, p.CompoundBrandStroke, p.Background1, false)
			assertInputEdges(t, "rest invalid textbox", img, layoutOf(t, invalidBox), p.PaletteRedBorder2, p.PaletteRedBorder2, p.Background1, false)
			assertInputEdges(t, "rest textarea", img, layoutOf(t, area), p.Stroke1, p.CompoundBrandStroke, p.Background1, false)
			assertInputEdges(t, "rest invalid textarea", img, layoutOf(t, invalidArea), p.PaletteRedBorder2, p.PaletteRedBorder2, p.Background1, false)
			assertInputEdges(t, "rest readonly textbox", img, layoutOf(t, readOnly), p.Stroke1, p.CompoundBrandStroke, p.Background1, false)
			assertInputEdges(t, "rest secure textbox", img, layoutOf(t, secure), p.Stroke1, p.CompoundBrandStroke, p.Background1, false)
			assertInputEdges(t, "rest readonly textarea", img, layoutOf(t, readOnlyArea), p.Stroke1, p.CompoundBrandStroke, p.Background1, false)
			assertInputEdges(t, "disabled textbox", img, layoutOf(t, disabledBox), p.StrokeDisabled, p.CompoundBrandStroke, p.Background2, false)
			assertInputEdges(t, "disabled textarea", img, layoutOf(t, disabledArea), p.StrokeDisabled, p.CompoundBrandStroke, p.Background2, false)

			// Keyboard focus reaches the first input and shows the bottom-only
			// accent without changing layout.
			boxRect := layoutOf(t, box)
			if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyTab, 0); err != nil {
				t.Fatalf("Tab: %v", err)
			}
			commit(t, win)
			if !box.Focused() {
				t.Fatalf("Tab focus did not reach the first textbox")
			}
			if after := layoutOf(t, box); after != boxRect {
				t.Errorf("keyboard focus shifted textbox layout %+v -> %+v", boxRect, after)
			}
			img = capture(t, win)
			assertInputEdges(t, "keyboard focused textbox", img, boxRect, p.Stroke1, p.CompoundBrandStroke, p.Background1, true)

			// Programmatic focus covers valid/invalid and both input types.
			focusAndCheck := func(label string, el *wenyi.Element, border, accent wenyi.Color, background wenyi.Color) {
				t.Helper()
				before := layoutOf(t, el)
				if err := el.Focus(); err != nil {
					t.Fatalf("%s focus: %v", label, err)
				}
				commit(t, win)
				if !el.Focused() {
					t.Fatalf("%s did not report focused", label)
				}
				if after := layoutOf(t, el); after != before {
					t.Errorf("%s focus shifted layout %+v -> %+v", label, before, after)
				}
				assertInputEdges(t, label, capture(t, win), before, border, accent, background, true)
			}

			focusAndCheck("focused invalid textbox", invalidBox, p.PaletteRedBorder2, p.PaletteRedBorder2, p.Background1)
			// The previously focused box returns to its 1px resting stroke.
			assertInputEdges(t, "unfocused textbox", capture(t, win), boxRect, p.Stroke1, p.CompoundBrandStroke, p.Background1, false)

			focusAndCheck("focused small textbox", small, p.Stroke1, p.CompoundBrandStroke, p.Background1)
			focusAndCheck("focused large textbox", large, p.Stroke1, p.CompoundBrandStroke, p.Background1)
			focusAndCheck("focused textarea", area, p.Stroke1, p.CompoundBrandStroke, p.Background1)
			if h := layoutOf(t, area).H; h != 90 {
				t.Errorf("explicit textarea height = %v, want 90", h)
			}
			focusAndCheck("focused invalid textarea", invalidArea, p.PaletteRedBorder2, p.PaletteRedBorder2, p.Background1)
			focusAndCheck("focused readonly textbox", readOnly, p.Stroke1, p.CompoundBrandStroke, p.Background1)
			if !readOnly.ReadOnly() {
				t.Errorf("focused readonly textbox lost read-only state")
			}
			focusAndCheck("focused secure textbox", secure, p.Stroke1, p.CompoundBrandStroke, p.Background1)
			if !secure.Secure() {
				t.Errorf("focused secure textbox lost secure state")
			}
			focusAndCheck("focused readonly textarea", readOnlyArea, p.Stroke1, p.CompoundBrandStroke, p.Background1)
			if !readOnlyArea.ReadOnly() {
				t.Errorf("focused readonly textarea lost read-only state")
			}

			// Pointer focus paints the bottom accent while the pointer still
			// hovers the field, then keeps it after hover leaves.
			click := func(r wenyi.Rect) {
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
			click(boxRect)
			commit(t, win)
			if !box.Focused() {
				t.Fatalf("pointer click did not focus textbox")
			}
			assertInputEdges(t, "pointer focused hovered textbox", capture(t, win), boxRect, p.Stroke1Hover, p.CompoundBrandStroke, p.Background1, true)
			if err := win.InjectPointer(wenyi.PointerMove, 4, 670, 0); err != nil {
				t.Fatalf("pointer leave move: %v", err)
			}
			commit(t, win)
			if !box.Focused() {
				t.Fatalf("pointer leave cleared textbox focus")
			}
			assertInputEdges(t, "pointer focused textbox after hover", capture(t, win), boxRect, p.Stroke1, p.CompoundBrandStroke, p.Background1, true)

			// Invalid pointer focus keeps the invalid sides and the 2px bottom
			// invalid accent.
			click(layoutOf(t, invalidBox))
			commit(t, win)
			if !invalidBox.Focused() {
				t.Fatalf("pointer click did not focus invalid textbox")
			}
			assertInputEdges(t, "pointer focused invalid textbox", capture(t, win), layoutOf(t, invalidBox),
				p.PaletteRedBorder2, p.PaletteRedBorder2, p.Background1, true)
			if err := win.InjectPointer(wenyi.PointerMove, 4, 670, 0); err != nil {
				t.Fatalf("pointer leave move: %v", err)
			}
			commit(t, win)
			assertInputEdges(t, "pointer focused invalid textbox after hover", capture(t, win), layoutOf(t, invalidBox),
				p.PaletteRedBorder2, p.PaletteRedBorder2, p.Background1, true)

			// Disabling a focused field removes the accent and restores the
			// 1px disabled bottom stroke.
			if err := box.Focus(); err != nil {
				t.Fatalf("refocus textbox: %v", err)
			}
			commit(t, win)
			assertInputEdges(t, "refocused textbox", capture(t, win), boxRect, p.Stroke1, p.CompoundBrandStroke, p.Background1, true)
			if err := box.SetEnabled(false); err != nil {
				t.Fatalf("disable textbox: %v", err)
			}
			commit(t, win)
			assertInputEdges(t, "disabled while focused textbox", capture(t, win), boxRect, p.StrokeDisabled, p.CompoundBrandStroke, p.Background2, false)
		})
	}
}
