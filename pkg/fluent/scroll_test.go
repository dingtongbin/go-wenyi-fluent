// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func assertScrollbarStyle(t *testing.T, label string, el *wenyi.Element, colors fluent.ScrollbarColors, thickness, radius float32) {
	t.Helper()
	if el == nil || !el.Valid() {
		t.Fatalf("%s: invalid scrollbar element", label)
	}
	if got := el.ScrollbarTrackColor(); got != colors.Track {
		t.Errorf("%s track color = %+v, want %+v", label, got, colors.Track)
	}
	if got := el.ScrollbarThumbColor(); got != colors.Thumb {
		t.Errorf("%s thumb color = %+v, want %+v", label, got, colors.Thumb)
	}
	if got := el.ScrollbarThumbHoverColor(); got != colors.ThumbHover {
		t.Errorf("%s thumb hover color = %+v, want %+v", label, got, colors.ThumbHover)
	}
	if got := el.ScrollbarThumbPressedColor(); got != colors.ThumbPressed {
		t.Errorf("%s thumb pressed color = %+v, want %+v", label, got, colors.ThumbPressed)
	}
	if got := el.Thickness(); got != thickness {
		t.Errorf("%s thickness = %v, want %v", label, got, thickness)
	}
	if got := el.ScrollbarRadius(); got != radius {
		t.Errorf("%s radius = %v, want %v", label, got, radius)
	}
}

func TestScrollAreaScrollbarFluentTokensLightDarkCompact(t *testing.T) {
	// Explicit palette token mapping: light and dark palettes produce distinct
	// Fluent track/thumb/hover/pressed recipes without any ambient state.
	lightPalette := fluent.LightPalette()
	darkPalette := fluent.DarkPalette()
	lightColors := lightPalette.ScrollbarColors()
	darkColors := darkPalette.ScrollbarColors()
	wantLight := fluent.ScrollbarColors{
		Track:        lightPalette.Background3,
		Thumb:        lightPalette.ScrollbarOverlay,
		ThumbHover:   lightPalette.StrokeAccessibleHover,
		ThumbPressed: lightPalette.StrokeAccessiblePressed,
	}
	wantDark := fluent.ScrollbarColors{
		Track:        darkPalette.Background3,
		Thumb:        darkPalette.ScrollbarOverlay,
		ThumbHover:   darkPalette.StrokeAccessibleHover,
		ThumbPressed: darkPalette.StrokeAccessiblePressed,
	}
	if lightColors != wantLight || darkColors != wantDark {
		t.Fatalf("scrollbar palette colors light=%+v dark=%+v, want %+v/%+v",
			lightColors, darkColors, wantLight, wantDark)
	}
	if lightColors == darkColors {
		t.Fatalf("light/dark scrollbar colors must be distinct: %+v", lightColors)
	}
	if got := fluent.WinUIMetrics().Scrollbar; got != (fluent.ScrollbarMetrics{Thickness: 12, Radius: 6}) {
		t.Fatalf("comfortable scrollbar metrics = %+v, want 12/6", got)
	}
	if got := fluent.CompactMetrics().Scrollbar; got != (fluent.ScrollbarMetrics{Thickness: 10, Radius: 5}) {
		t.Fatalf("compact scrollbar metrics = %+v, want 10/5", got)
	}

	type variant struct {
		name      string
		kit       *fluent.Kit
		colors    fluent.ScrollbarColors
		thickness float32
		radius    float32
	}
	variants := []variant{
		{name: "light", kit: fluent.New(fluent.WithPalette(lightPalette)), colors: wantLight, thickness: 12, radius: 6},
		{name: "dark", kit: fluent.New(fluent.WithPalette(darkPalette)), colors: wantDark, thickness: 12, radius: 6},
		{name: "compact", kit: fluent.New(fluent.WithDensity(fluent.CompactDensity)), colors: wantLight, thickness: 10, radius: 5},
	}
	for _, v := range variants {
		t.Run(v.name, func(t *testing.T) {
			app := newTestApp(t, 640, 420)
			if err := app.Use(v.kit); err != nil {
				t.Fatalf("app.Use: %v", err)
			}
			win := newTestWindow(t, app, 640, 420)
			root := resetRoot(t, win, v.kit.Palette().Background2)
			col := v.kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

			area := v.kit.ScrollArea(col,
				fluent.ScrollAreaWidth(220), fluent.ScrollAreaHeight(96),
				fluent.ScrollAreaContent(func(content *wenyi.Element) {
					for i := 0; i < 8; i++ {
						v.kit.Text(content, "Scroll row", fluent.Body1)
					}
				}),
				fluent.DebugName("scroll.area"))
			barHost := v.kit.Column(col, fluent.Width(220))
			bar := v.kit.ScrollBar(barHost,
				fluent.ScrollBarHorizontal(true),
				fluent.ScrollBarValue(0.5), fluent.ScrollBarMin(0), fluent.ScrollBarMax(1),
				fluent.DebugName("scroll.bar"))
			commit(t, win)
			if area.Err() != nil || bar.Err() != nil {
				t.Fatalf("scroll elements error: %v / %v", area.Err(), bar.Err())
			}
			if got := area.DebugName(); got != "scroll.area" {
				t.Errorf("ScrollArea debug name = %q, want scroll.area", got)
			}
			if got := bar.DebugName(); got != "scroll.bar" {
				t.Errorf("ScrollBar debug name = %q, want scroll.bar", got)
			}
			assertScrollbarStyle(t, "ScrollArea", area, v.colors, v.thickness, v.radius)
			assertScrollbarStyle(t, "ScrollBar", bar, v.colors, v.thickness, v.radius)
			if r := layoutOf(t, area); r.W != 220 || r.H != 96 {
				t.Errorf("ScrollArea rect = %+v, want 220x96", r)
			}
			if r := layoutOf(t, bar); r.W != 220 || r.H != v.thickness {
				t.Errorf("ScrollBar rect = %+v, want 220x%v", r, v.thickness)
			}
		})
	}

	t.Run("explicit local overrides and raw style helper", func(t *testing.T) {
		kit := fluent.New(fluent.WithPalette(lightPalette))
		app := newTestApp(t, 640, 420)
		if err := app.Use(kit); err != nil {
			t.Fatalf("app.Use: %v", err)
		}
		win := newTestWindow(t, app, 640, 420)
		root := resetRoot(t, win, kit.Palette().Background2)
		col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

		custom := fluent.ScrollbarColors{
			Track:        wenyi.RGBA(1, 2, 3, 255),
			Thumb:        wenyi.RGBA(4, 5, 6, 255),
			ThumbHover:   wenyi.RGBA(7, 8, 9, 255),
			ThumbPressed: wenyi.RGBA(10, 11, 12, 255),
		}
		area := kit.ScrollArea(col,
			fluent.ScrollAreaWidth(180), fluent.ScrollAreaHeight(64),
			fluent.ScrollAreaTrackColor(custom.Track),
			fluent.ScrollAreaThumbColor(custom.Thumb),
			fluent.ScrollAreaThumbHoverColor(custom.ThumbHover),
			fluent.ScrollAreaThumbPressedColor(custom.ThumbPressed),
			fluent.ScrollAreaThickness(16),
			fluent.ScrollAreaRadius(4))
		barHost := kit.Column(col, fluent.Width(180))
		bar := kit.ScrollBar(barHost,
			fluent.ScrollBarHorizontal(true),
			fluent.ScrollBarTrackColor(custom.Track),
			fluent.ScrollBarThumbColor(custom.Thumb),
			fluent.ScrollBarThumbHoverColor(custom.ThumbHover),
			fluent.ScrollBarThumbPressedColor(custom.ThumbPressed),
			fluent.ScrollBarThickness(16),
			fluent.ScrollBarRadius(4))

		rawArea := wenyi.NewScrollArea(col, 64, true, wenyi.NewStyle().Width(180).Height(64))
		rawBar := wenyi.NewScrollBar(col, false, 0.25, 0, 1, 12, wenyi.NewStyle())
		if err := kit.ApplyScrollbarStyle(rawArea); err != nil {
			t.Fatalf("ApplyScrollbarStyle(raw ScrollArea): %v", err)
		}
		if err := kit.ApplyScrollbarStyle(rawBar); err != nil {
			t.Fatalf("ApplyScrollbarStyle(raw ScrollBar): %v", err)
		}
		commit(t, win)
		assertScrollbarStyle(t, "custom ScrollArea", area, custom, 16, 4)
		assertScrollbarStyle(t, "custom ScrollBar", bar, custom, 16, 4)
		assertScrollbarStyle(t, "raw styled ScrollArea", rawArea, wantLight, 12, 6)
		assertScrollbarStyle(t, "raw styled ScrollBar", rawBar, wantLight, 12, 6)
		if err := kit.ApplyScrollbarStyle(nil); err == nil {
			t.Error("ApplyScrollbarStyle(nil) returned nil error")
		}
	})
}

func TestScrollAreaScrollbarVerticalHorizontalAndKitIntegration(t *testing.T) {
	app := newTestApp(t, 900, 640)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("app.Use: %v", err)
	}
	p := kit.Palette()
	colors := p.ScrollbarColors()
	win := newTestWindow(t, app, 900, 640)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))

	vertical := kit.ScrollArea(col,
		fluent.ScrollAreaWidth(220), fluent.ScrollAreaHeight(96),
		fluent.ScrollAreaContent(func(content *wenyi.Element) {
			inner := kit.Column(content, fluent.Gap(0))
			for i := 0; i < 12; i++ {
				kit.Text(inner, "Vertical row", fluent.Body1)
			}
		}),
		fluent.DebugName("scroll.vertical"))
	horizontal := kit.ScrollArea(col,
		fluent.ScrollAreaHorizontal(true), fluent.ScrollAreaWidth(200), fluent.ScrollAreaHeight(56),
		fluent.ScrollAreaContent(func(content *wenyi.Element) {
			row := kit.Row(content, fluent.Gap(8), fluent.Width(640), fluent.Height(32))
			for i := 0; i < 8; i++ {
				kit.Button(row, "Column", fluent.Width(72))
			}
		}),
		fluent.DebugName("scroll.horizontal"))

	var barValues []float64
	barHost := kit.Column(col, fluent.Width(12), fluent.Height(96))
	bar := kit.ScrollBar(barHost,
		fluent.ScrollBarValue(0.25), fluent.ScrollBarMin(0), fluent.ScrollBarMax(1),
		fluent.ScrollBarOnValueChange(func(v float64) { barValues = append(barValues, v) }),
		fluent.DebugName("scroll.standalone"))
	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	if vertical.MaxOffset() <= 0 {
		t.Fatalf("vertical ScrollArea MaxOffset = %v, want > 0", vertical.MaxOffset())
	}
	if err := vertical.ScrollBy(40); err != nil {
		t.Fatalf("vertical ScrollBy: %v", err)
	}
	commit(t, win)
	if vertical.Offset() <= 0 {
		t.Fatalf("vertical ScrollArea Offset = %v after ScrollBy, want > 0", vertical.Offset())
	}
	if horizontal.MaxOffset() <= 0 {
		t.Fatalf("horizontal ScrollArea MaxOffset = %v, want > 0", horizontal.MaxOffset())
	}
	if err := horizontal.ScrollBy(32); err != nil {
		t.Fatalf("horizontal ScrollBy: %v", err)
	}
	commit(t, win)
	if horizontal.Offset() <= 0 {
		t.Fatalf("horizontal ScrollArea Offset = %v after ScrollBy, want > 0", horizontal.Offset())
	}
	if !bar.Vertical() || bar.Thickness() != 12 || bar.Minimum() != 0 || bar.Maximum() != 1 || bar.FloatValue() != 0.25 {
		t.Fatalf("standalone ScrollBar props vertical=%v thickness=%v min=%v max=%v value=%v",
			bar.Vertical(), bar.Thickness(), bar.Minimum(), bar.Maximum(), bar.FloatValue())
	}
	if err := bar.Increment(); err != nil {
		t.Fatalf("standalone ScrollBar Increment: %v", err)
	}
	commit(t, win)
	if len(barValues) == 0 || barValues[len(barValues)-1] <= 0.25 {
		t.Errorf("ScrollBar OnValueChange values = %v, want increment above 0.25", barValues)
	}
	if r := layoutOf(t, bar); r.W != 12 || r.H != 96 {
		t.Errorf("vertical ScrollBar rect = %+v, want 12x96", r)
	}
	assertScrollbarStyle(t, "vertical ScrollArea", vertical, colors, 12, 6)
	assertScrollbarStyle(t, "horizontal ScrollArea", horizontal, colors, 12, 6)
	assertScrollbarStyle(t, "standalone ScrollBar", bar, colors, 12, 6)

	// Kit-owned scrolling surfaces use the same per-Kit Fluent recipe.
	grid := kit.DataGrid(col,
		fluent.DataGridColumns(
			fluent.DataGridColumn{Header: "A", Width: 220},
			fluent.DataGridColumn{Header: "B", Width: 220},
			fluent.DataGridColumn{Header: "C", Width: 220},
		),
		fluent.DataGridRows([]string{"a1", "b1", "c1"}, []string{"a2", "b2", "c2"}),
		fluent.Width(320), fluent.Height(160), fluent.DebugName("scroll.grid"))
	tree := kit.TreeView(col,
		fluent.TreeViewNodes(
			fluent.TreeNode{ID: "root", Label: "Root", Expanded: true, Children: []fluent.TreeNode{
				{ID: "child", Label: "Child"},
			}},
		),
		fluent.Height(140), fluent.DebugName("scroll.tree"))
	nav := kit.NavigationView(root,
		fluent.NavigationViewItems(
			fluent.NavigationViewItem{ID: "home", Label: "Home"},
			fluent.NavigationViewItem{ID: "settings", Label: "Settings"},
		),
		fluent.NavigationViewTitle("Nav"), fluent.DebugName("scroll.nav"))
	drawer := kit.Drawer(root, fluent.DrawerOverlay, fluent.DrawerTitle("Drawer"),
		fluent.DrawerBody(func(body *wenyi.Element) {
			kit.Text(body, "Body", fluent.Body1)
		}), fluent.DebugName("scroll.drawer"))
	commit(t, win)
	if grid.Err() != nil || tree.Err() != nil || nav.Err() != nil || drawer.Element().Err() != nil {
		t.Fatalf("kit integration errors: grid=%v tree=%v nav=%v drawer=%v",
			grid.Err(), tree.Err(), nav.Err(), drawer.Element().Err())
	}
	assertScrollbarStyle(t, "DataGrid scroll", elementByDebugName(t, win, "scroll.grid.scroll"), colors, 12, 6)
	assertScrollbarStyle(t, "DataGrid hscroll", elementByDebugName(t, win, "scroll.grid.hscroll"), colors, 12, 6)
	assertScrollbarStyle(t, "TreeView scroll", elementByDebugName(t, win, "scroll.tree.scroll"), colors, 12, 6)
	assertScrollbarStyle(t, "NavigationView scroll", elementByDebugName(t, win, "scroll.nav.pane.scroll"), colors, 12, 6)
	assertScrollbarStyle(t, "Drawer body scroll", elementByDebugName(t, win, "scroll.drawer.body"), colors, 12, 6)
}

func TestScrollAreaScrollbarCompactKitIntegration(t *testing.T) {
	app := newTestApp(t, 720, 480)
	kit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(kit); err != nil {
		t.Fatalf("app.Use: %v", err)
	}
	p := kit.Palette()
	colors := p.ScrollbarColors()
	win := newTestWindow(t, app, 720, 480)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	area := kit.ScrollArea(col, fluent.ScrollAreaWidth(180), fluent.ScrollAreaHeight(80))
	barHost := kit.Column(col, fluent.Width(180))
	bar := kit.ScrollBar(barHost, fluent.ScrollBarHorizontal(true))
	grid := kit.DataGrid(col,
		fluent.DataGridColumns(
			fluent.DataGridColumn{Header: "A", Width: 200},
			fluent.DataGridColumn{Header: "B", Width: 200},
		),
		fluent.DataGridRows([]string{"a", "b"}),
		fluent.Width(260), fluent.Height(140), fluent.DebugName("scroll.compact.grid"))
	commit(t, win)
	if grid.Err() != nil {
		t.Fatalf("compact DataGrid error: %v", grid.Err())
	}
	assertScrollbarStyle(t, "compact ScrollArea", area, colors, 10, 5)
	assertScrollbarStyle(t, "compact ScrollBar", bar, colors, 10, 5)
	assertScrollbarStyle(t, "compact DataGrid scroll", elementByDebugName(t, win, "scroll.compact.grid.scroll"), colors, 10, 5)
	assertScrollbarStyle(t, "compact DataGrid hscroll", elementByDebugName(t, win, "scroll.compact.grid.hscroll"), colors, 10, 5)
}
