// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"math"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestButtonDoubleFocusRingLightAndDark(t *testing.T) {
	for _, tc := range []struct {
		name string
		p    fluent.Palette
	}{
		{"light", fluent.LightPalette()},
		{"dark", fluent.DarkPalette()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := newTestApp(t, 520, 360)
			kit := fluent.New(fluent.WithPalette(tc.p))
			if err := app.Use(kit); err != nil {
				t.Fatal(err)
			}
			p := kit.Palette()
			win := newTestWindow(t, app, 520, 360)
			root := resetRoot(t, win, p.Background2)
			col := kit.Column(root, fluent.Padding(20), fluent.Gap(16), fluent.AlignItems(wenyi.AlignStart))
			primary := kit.Button(col, "Primary", fluent.ButtonPrimary)
			secondary := kit.Button(col, "Secondary", fluent.ButtonSecondary)
			commit(t, win)
			before := capture(t, win)
			primaryRect := layoutOf(t, primary)
			secondaryRect := layoutOf(t, secondary)
			treeBefore := readTree(t, win)
			labelBefore := nodeLayout(treeBefore.findTextNode("Primary"))

			if err := primary.Focus(); err != nil {
				t.Fatalf("focus primary: %v", err)
			}
			commit(t, win)
			img := capture(t, win)
			y := int(primaryRect.Y + primaryRect.H/2)
			x := int(primaryRect.X)
			if got := img.at(x, y); !colorNear(got, p.StrokeFocus2, 2) {
				t.Errorf("primary outer focus ring = %+v, want StrokeFocus2 %+v", got, p.StrokeFocus2)
			}
			if got := img.at(x+1, y); !colorNear(got, p.StrokeFocus2, 2) {
				t.Errorf("primary outer focus ring 2px = %+v, want StrokeFocus2", got)
			}
			if got := img.at(x+2, y); !colorNear(got, p.StrokeFocus1, 2) {
				t.Errorf("primary inner focus ring = %+v, want StrokeFocus1 %+v", got, p.StrokeFocus1)
			}
			if got := img.at(x+3, y); !colorNear(got, p.BrandBackground, 2) {
				t.Errorf("primary fill inside focus ring = %+v, want BrandBackground", got)
			}
			if got := before.at(x, y); !colorNear(got, p.BrandBackground, 2) {
				t.Errorf("unfocused primary edge = %+v, want BrandBackground", got)
			}
			// Focus must not shift the button geometry or its label.
			if after := layoutOf(t, primary); after != primaryRect {
				t.Errorf("focus changed primary layout %+v -> %+v", primaryRect, after)
			}
			labelAfter := nodeLayout(readTree(t, win).findTextNode("Primary"))
			if math.Abs(float64(labelAfter.X-labelBefore.X)) > 0.01 || math.Abs(float64(labelAfter.Y-labelBefore.Y)) > 0.01 {
				t.Errorf("focus shifted button label %v -> %v", labelBefore, labelAfter)
			}

			if err := secondary.Focus(); err != nil {
				t.Fatalf("focus secondary: %v", err)
			}
			commit(t, win)
			img = capture(t, win)
			ys := int(secondaryRect.Y + secondaryRect.H/2)
			xs := int(secondaryRect.X)
			if got := img.at(xs, ys); !colorNear(got, p.StrokeFocus2, 2) {
				t.Errorf("secondary outer focus ring = %+v, want StrokeFocus2", got)
			}
			if got := img.at(xs+1, ys); !colorNear(got, p.StrokeFocus2, 2) {
				t.Errorf("secondary outer focus ring 2px = %+v, want StrokeFocus2", got)
			}
			if got := img.at(xs+2, ys); !colorNear(got, p.StrokeFocus1, 2) {
				t.Errorf("secondary inner focus ring = %+v, want StrokeFocus1", got)
			}
			if got := img.at(xs+3, ys); !colorNear(got, p.Background1, 2) {
				t.Errorf("secondary fill inside focus ring = %+v, want Background1", got)
			}
		})
	}
}

func TestChoiceControlsDoubleFocusRing(t *testing.T) {
	app := newTestApp(t, 420, 320)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 420, 320)
	root := resetRoot(t, win, p.Background1)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	checkbox := kit.Checkbox(col, "Check", true)
	commit(t, win)
	if err := checkbox.Focus(); err != nil {
		t.Fatalf("focus checkbox: %v", err)
	}
	commit(t, win)
	img := capture(t, win)
	r := layoutOf(t, checkbox)
	y := int(r.Y + r.H/2)
	x := int(r.X)
	if got := img.at(x, y); !colorNear(got, p.StrokeFocus2, 2) {
		t.Errorf("checkbox outer focus ring = %+v, want %+v", got, p.StrokeFocus2)
	}
	if got := img.at(x+2, y); !colorNear(got, p.StrokeFocus1, 2) {
		t.Errorf("checkbox inner focus ring = %+v, want %+v", got, p.StrokeFocus1)
	}
}

func TestFocusRingOnlyForKeyboardOrProgrammaticFocus(t *testing.T) {
	click := func(t *testing.T, win *wenyi.Window, r wenyi.Rect) {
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
	assertNoRing := func(t *testing.T, img *bmpImage, p fluent.Palette, r wenyi.Rect) {
		t.Helper()
		y := int(r.Y + r.H/2)
		x := int(r.X)
		for dx := 0; dx <= 2; dx++ {
			got := img.at(x+dx, y)
			if colorNear(got, p.StrokeFocus2, 2) || colorNear(got, p.StrokeFocus1, 2) {
				t.Errorf("pointer focus drew ring at edge x+%d = %+v", dx, got)
			}
		}
	}

	for _, tc := range []struct {
		name string
		p    fluent.Palette
	}{
		{"light", fluent.LightPalette()},
		{"dark", fluent.DarkPalette()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := newTestApp(t, 520, 420)
			kit := fluent.New(fluent.WithPalette(tc.p))
			if err := app.Use(kit); err != nil {
				t.Fatal(err)
			}
			p := kit.Palette()
			win := newTestWindow(t, app, 520, 420)
			root := resetRoot(t, win, p.Background2)
			col := kit.Column(root, fluent.Padding(20), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))
			primary := kit.Button(col, "Primary", fluent.ButtonPrimary)
			secondary := kit.Button(col, "Secondary", fluent.ButtonSecondary)
			checkbox := kit.Checkbox(col, "Check", true)
			commit(t, win)

			// Mouse clicks focus the control but must not paint the keyboard ring.
			click(t, win, layoutOf(t, primary))
			commit(t, win)
			if err := app.Frame(0.25); err != nil {
				t.Fatalf("Frame settle primary: %v", err)
			}
			commit(t, win)
			if !primary.Focused() || primary.FocusVisible() {
				t.Fatalf("click focus = focused:%v visible:%v, want true/false", primary.Focused(), primary.FocusVisible())
			}
			assertNoRing(t, capture(t, win), p, layoutOf(t, primary))

			// Keyboard navigation keeps the official double focus ring.
			if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyTab, 0); err != nil {
				t.Fatalf("Tab: %v", err)
			}
			commit(t, win)
			if !secondary.Focused() || !secondary.FocusVisible() {
				t.Fatalf("Tab focus = focused:%v visible:%v, want true/true", secondary.Focused(), secondary.FocusVisible())
			}
			img := capture(t, win)
			sr := layoutOf(t, secondary)
			ys := int(sr.Y + sr.H/2)
			xs := int(sr.X)
			if got := img.at(xs, ys); !colorNear(got, p.StrokeFocus2, 2) {
				t.Errorf("keyboard secondary outer ring = %+v, want StrokeFocus2", got)
			}
			if got := img.at(xs+2, ys); !colorNear(got, p.StrokeFocus1, 2) {
				t.Errorf("keyboard secondary inner ring = %+v, want StrokeFocus1", got)
			}

			// Clicking the keyboard-focused button drops back to pointer modality
			// and removes the ring even though logical focus stays on it.
			click(t, win, sr)
			commit(t, win)
			if err := app.Frame(0.25); err != nil {
				t.Fatalf("Frame settle secondary: %v", err)
			}
			commit(t, win)
			if !secondary.Focused() || secondary.FocusVisible() {
				t.Fatalf("click on visible focus = focused:%v visible:%v, want true/false", secondary.Focused(), secondary.FocusVisible())
			}
			assertNoRing(t, capture(t, win), p, sr)

			// Choice controls follow the same modality rule.
			click(t, win, layoutOf(t, checkbox))
			commit(t, win)
			if err := app.Frame(0.25); err != nil {
				t.Fatalf("Frame settle checkbox: %v", err)
			}
			commit(t, win)
			if !checkbox.Focused() || checkbox.FocusVisible() {
				t.Fatalf("checkbox click focus = focused:%v visible:%v, want true/false", checkbox.Focused(), checkbox.FocusVisible())
			}
			assertNoRing(t, capture(t, win), p, layoutOf(t, checkbox))
		})
	}
}

func TestInfoBarWinUISeverityResources(t *testing.T) {
	tones := []struct {
		name string
		tone fluent.InfoBarTone
	}{
		{"info", fluent.InfoBarInfo},
		{"success", fluent.InfoBarSuccess},
		{"warning", fluent.InfoBarWarning},
		{"danger", fluent.InfoBarDanger},
	}
	for _, pal := range []struct {
		name string
		p    fluent.Palette
	}{
		{"light", fluent.LightPalette()},
		{"dark", fluent.DarkPalette()},
	} {
		t.Run(pal.name, func(t *testing.T) {
			app := newTestApp(t, 520, 560)
			kit := fluent.New(fluent.WithPalette(pal.p))
			if err := app.Use(kit); err != nil {
				t.Fatal(err)
			}
			p := kit.Palette()
			res := p.WinUI()
			win := newTestWindow(t, app, 520, 560)
			root := resetRoot(t, win, p.Background1)
			col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))
			bars := make([]*wenyi.Element, len(tones))
			for i, tone := range tones {
				bars[i] = kit.InfoBar(col, tone.name, "Message copy", tone.tone, fluent.Width(420))
			}
			commit(t, win)
			img := capture(t, win)
			for i, tone := range tones {
				rect := layoutOf(t, bars[i])
				if rect.H < 48 {
					t.Errorf("%s info bar height = %v, want >= 48", tone.name, rect.H)
				}
				wantBg, wantIcon := res.AttentionBackground, p.BrandBackground
				if p.Dark {
					wantIcon = p.CompoundBrandBackground
				}
				switch tone.tone {
				case fluent.InfoBarSuccess:
					wantBg, wantIcon = res.SuccessBackground, res.SuccessIcon
				case fluent.InfoBarWarning:
					wantBg, wantIcon = res.CautionBackground, res.CautionIcon
				case fluent.InfoBarDanger:
					wantBg, wantIcon = res.CriticalBackground, res.CriticalIcon
				}
				bg := blendOver(wantBg, p.Background1)
				if got := img.at(int(rect.X+rect.W-80), int(rect.Y+rect.H-6)); !colorNear(got, bg, 2) {
					t.Errorf("%s info bar background = %+v, want %+v", tone.name, got, bg)
				}
				iconBand := wenyi.Rect{X: rect.X + 12, Y: rect.Y + 8, W: 28, H: 28}
				if _, _, ok := img.findColor(iconBand, wantIcon, 24); !ok {
					t.Errorf("%s info bar icon color %+v missing in %+v", tone.name, wantIcon, iconBand)
				}
			}
		})
	}
}

func TestContentDialogWinUICommandSpaceLayout(t *testing.T) {
	app := newTestApp(t, 640, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 520)
	root := resetRoot(t, win, p.Background2)
	dialog := kit.ContentDialog(root, "Delete file?", "This action cannot be undone.",
		fluent.ConfirmLabel("Delete"), fluent.CancelLabel("Keep"),
		fluent.DialogBody(func(body *wenyi.Element) {
			kit.Field(body, "Item name", func(slot *wenyi.Element) {
				_ = kit.TextBox(slot, "Quarterly report")
			})
		}))
	if err := dialog.SetOpen(true); err != nil {
		t.Fatalf("SetOpen: %v", err)
	}
	commit(t, win)
	rect := layoutOf(t, dialog)
	if rect.W != 480 {
		t.Fatalf("dialog width = %v, want 480", rect.W)
	}
	if got, max := kit.Design().Metrics.Dialog.MaxWidth, float32(548); got != max {
		t.Errorf("dialog max width = %v, want WinUI 3 %v", got, max)
	}
	tree := readTree(t, win)
	confirm := tree.findTextNode("Delete")
	cancel := tree.findTextNode("Keep")
	if confirm == nil || cancel == nil {
		t.Fatalf("dialog action labels missing")
	}
	cr, kr := nodeLayout(confirm), nodeLayout(cancel)
	confirmCenter := cr.X + cr.W/2
	cancelCenter := kr.X + kr.W/2
	// Equal-width stretched buttons: centers sit in the left and right halves
	// of the 480px dialog with 24px padding and an 8px gap.
	wantConfirmCenter := rect.X + 24 + (rect.W-48-8)/4
	wantCancelCenter := rect.X + rect.W - 24 - (rect.W-48-8)/4
	if !near(float64(confirmCenter), float64(wantConfirmCenter), 1.5) {
		t.Errorf("confirm button center = %v, want %v (primary left)", confirmCenter, wantConfirmCenter)
	}
	if !near(float64(cancelCenter), float64(wantCancelCenter), 1.5) {
		t.Errorf("cancel button center = %v, want %v (secondary right)", cancelCenter, wantCancelCenter)
	}
	// The content layer is LayerFillColorAlt over the solid WinUI dialog base,
	// and the footer is the solid base itself.
	img := capture(t, win)
	res := p.WinUI()
	contentBg := blendOver(res.LayerFillAlt, res.SolidBackgroundBase)
	if _, _, ok := img.findColor(wenyi.Rect{X: rect.X + 10, Y: rect.Y + 10, W: rect.W - 20, H: 60}, contentBg, 2); !ok {
		t.Errorf("dialog content layer %+v not painted", contentBg)
	}
	if _, _, ok := img.findColor(wenyi.Rect{X: rect.X + 2, Y: rect.Y + rect.H - 12, W: 20, H: 8}, res.SolidBackgroundBase, 2); !ok {
		t.Errorf("dialog footer SolidBackgroundFillColorBase not painted")
	}
}

func TestTooltipWinUIChrome(t *testing.T) {
	app := newTestApp(t, 420, 280)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	res := p.WinUI()
	win := newTestWindow(t, app, 420, 280)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(24), fluent.Gap(12))
	anchor := kit.Button(col, "Hover", fluent.ButtonSecondary)
	tip := kit.Tooltip(col, "WinUI tooltip", fluent.Anchor(anchor))
	if got := kit.Design().Metrics.Tooltip.MaxWidth; got != 320 {
		t.Errorf("tooltip max width = %v, want 320", got)
	}
	if err := tip.SetOpen(true); err != nil {
		t.Fatalf("open tooltip: %v", err)
	}
	commit(t, win)
	rect := layoutOf(t, tip)
	if rect.H < 26 || rect.H > 40 {
		t.Errorf("tooltip height = %v, want compact WinUI tooltip", rect.H)
	}
	tree := readTree(t, win)
	textNode := tree.findTextNode("WinUI tooltip")
	if textNode == nil {
		t.Fatalf("tooltip text missing")
	}
	parentID := textNode["parent"]
	found := false
	for _, n := range tree.Nodes {
		if n["id"] == parentID {
			found = true
			if got := styleColor(n, "border_color"); got != res.SurfaceStrokeFlyout {
				t.Errorf("tooltip border = %+v, want SurfaceStrokeFlyout %+v", got, res.SurfaceStrokeFlyout)
			}
		}
	}
	if !found {
		t.Fatalf("tooltip host node missing")
	}
}

func TestIndeterminateProgressBarRuntimeTickAnimatesSegment(t *testing.T) {
	_, _, win, kit, rc := newRuntimeKitApp(t)
	p := kit.Palette()
	root := resetRoot(t, win, p.Background2)
	values, err := fluent.RuntimeProps(fluent.RuntimeProgressBar, fluent.ProgressBarProps{
		Progress: 0, Indeterminate: true, Thickness: fluent.ProgressThicknessLarge, Width: 300,
	})
	if err != nil {
		t.Fatalf("RuntimeProps: %v", err)
	}
	inst, err := rc.CreateOn(root, fluent.RuntimeProgressBar, 0x9001, values, fluent.RuntimeHandlers{})
	if err != nil {
		t.Fatalf("CreateOn progressbar: %v", err)
	}
	commit(t, win)
	barRoot, ok := rc.Root(inst)
	if !ok {
		t.Fatalf("progress root missing")
	}
	rect := layoutOf(t, barRoot)
	before := capture(t, win)
	start := brandSpan(before, rect, p.CompoundBrandBackground, 4)
	if start.max <= start.min {
		t.Fatalf("initial indeterminate segment not painted: %+v", start)
	}
	if start.min > int(rect.X)+2 {
		t.Errorf("initial indeterminate segment starts at %d, want left edge %v", start.min, rect.X)
	}
	rc.ResetStats()
	if err := rc.Tick(inst, 0.3); err != nil {
		t.Fatalf("rc.Tick: %v", err)
	}
	commit(t, win)
	if stats := rc.Stats(); stats.Ticks != 1 {
		t.Errorf("coarse tick stats = %+v, want 1 tick", stats)
	}
	after := capture(t, win)
	moved := brandSpan(after, rect, p.CompoundBrandBackground, 4)
	// 0.3s of the 1.2s cycle moves the 32% segment across 25% of the 68%
	// travel distance: 0.25 * 0.68 * 300 = 51px.
	if moved.min < start.min+35 || moved.min > start.min+70 {
		t.Errorf("indeterminate segment min x %d -> %d, want ~+51px", start.min, moved.min)
	}
	if moved.max-moved.min != start.max-start.min && math.Abs(float64((moved.max-moved.min)-(start.max-start.min))) > 2 {
		t.Errorf("indeterminate segment width changed: %d -> %d", start.max-start.min, moved.max-moved.min)
	}
	if regionDiff(before, after, rect) == 0 {
		t.Errorf("ticking indeterminate bar did not change pixels")
	}
}

type pixelSpan struct{ min, max int }

func brandSpan(img *bmpImage, rect wenyi.Rect, want wenyi.Color, tol int) pixelSpan {
	span := pixelSpan{min: math.MaxInt32, max: -1}
	y := int(rect.Y + rect.H/2)
	for x := int(rect.X) - 1; x <= int(rect.X+rect.W)+1; x++ {
		if colorNear(img.at(x, y), want, tol) {
			if x < span.min {
				span.min = x
			}
			if x > span.max {
				span.max = x
			}
		}
	}
	return span
}
