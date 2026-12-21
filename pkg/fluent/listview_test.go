// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestListViewGeometryItemsSelectionAndCallbacks(t *testing.T) {
	app := newTestApp(t, 640, 560)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 560)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12))

	var selected []int64
	medium := kit.ListView(col,
		fluent.Items("alpha", "beta", "gamma", "delta"),
		fluent.OnSelect(func(index int64) { selected = append(selected, index) }),
		fluent.SelectItem(2))
	small := kit.ListView(col,
		fluent.SizeSmall,
		fluent.Items("small-0", "small-1", "small-2"),
		fluent.Width(300), fluent.Height(120),
		fluent.Padding(8),
		fluent.Background(wenyi.RGB(10, 20, 30)))
	large := kit.ListView(col,
		fluent.SizeLarge,
		fluent.Items("large-0", "large-1"),
		fluent.Width(320), fluent.Height(72))
	custom := kit.ListView(col,
		fluent.Items("custom-0", "custom-1"),
		fluent.ItemHeight(24),
		fluent.Width(240), fluent.Height(60))

	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}

	// Default medium: 32px rows, 240px metrics default viewport height, and
	// full-width layout inside the padded column.
	mr := layoutOf(t, medium)
	if !near(float64(mr.W), 608, 0.5) || !near(float64(mr.H), 240, 0.5) {
		t.Errorf("medium list layout = %+v, want 608x240", mr)
	}
	if medium.ItemCount() != 4 {
		t.Errorf("medium ItemCount = %d, want 4", medium.ItemCount())
	}
	if medium.SelectedIndex() != 2 {
		t.Errorf("initial SelectedIndex = %d, want 2", medium.SelectedIndex())
	}
	if len(selected) != 0 {
		t.Errorf("initial SelectItem invoked callback: %v", selected)
	}

	// Small rows are 28px, shifted by explicit Padding(8) and full width of the
	// padded content box; the custom background paints through the surface.
	sr := layoutOf(t, small)
	if !near(float64(sr.W), 300, 0.5) || !near(float64(sr.H), 120, 0.5) {
		t.Errorf("small list layout = %+v, want 300x120", sr)
	}
	lr := layoutOf(t, large)
	if !near(float64(lr.W), 320, 0.5) || !near(float64(lr.H), 72, 0.5) {
		t.Errorf("large list layout = %+v, want 320x72", lr)
	}
	cr := layoutOf(t, custom)
	if !near(float64(cr.W), 240, 0.5) || !near(float64(cr.H), 60, 0.5) {
		t.Errorf("custom-height list layout = %+v, want 240x60", cr)
	}

	tree := readTree(t, win)
	row := func(text string) map[string]any {
		t.Helper()
		node := tree.findTextNode(text)
		if node == nil {
			t.Fatalf("missing list row text %q", text)
		}
		return node
	}
	alpha, alphaNext := row("alpha"), row("beta")
	if got := nodeRect(alpha); !near(float64(got.Y), float64(mr.Y), 0.5) ||
		!near(float64(got.W), float64(mr.W), 0.5) || !near(float64(got.H), 32, 0.5) {
		t.Errorf("medium first row = %+v, want full width %v at y %v with height 32", got, mr.W, mr.Y)
	}
	if got := nodeRect(alphaNext); !near(float64(got.Y), float64(mr.Y+32), 0.5) || !near(float64(got.H), 32, 0.5) {
		t.Errorf("medium second row = %+v, want y %v height 32", got, mr.Y+32)
	}
	if got := nodeTextColor(alpha); got != p.Foreground1 {
		t.Errorf("medium row text color = %+v, want Foreground1 %+v", got, p.Foreground1)
	}
	small0, small1 := row("small-0"), row("small-1")
	if got := nodeRect(small0); !near(float64(got.X), float64(sr.X+8), 0.5) ||
		!near(float64(got.Y), float64(sr.Y+8), 0.5) ||
		!near(float64(got.W), 284, 0.5) || !near(float64(got.H), 28, 0.5) {
		t.Errorf("small first row = %+v, want padded full-width row height 28", got)
	}
	if got := nodeRect(small1); !near(float64(got.Y), float64(sr.Y+8+28), 0.5) || !near(float64(got.H), 28, 0.5) {
		t.Errorf("small second row = %+v, want y %v height 28", got, sr.Y+36)
	}
	if got := nodeRect(row("large-1")); !near(float64(got.Y), float64(lr.Y+36), 0.5) || !near(float64(got.H), 36, 0.5) {
		t.Errorf("large second row = %+v, want y %v height 36", got, lr.Y+36)
	}
	if got := nodeRect(row("custom-1")); !near(float64(got.Y), float64(cr.Y+24), 0.5) || !near(float64(got.H), 24, 0.5) {
		t.Errorf("custom second row = %+v, want y %v height 24", got, cr.Y+24)
	}
	if got := nodeRect(small0); got.Y < sr.Y {
		t.Errorf("small row escaped padded list bounds: %+v", got)
	}

	img := capture(t, win)
	if got := img.at(int(sr.X+sr.W-4), int(sr.Y+sr.H-4)); !colorNear(got, wenyi.RGB(10, 20, 30), 2) {
		t.Errorf("custom list background = %+v, want override color", got)
	}
	if got := img.at(int(mr.X+mr.W-4), int(mr.Y+mr.H-4)); !colorNear(got, p.Background1, 2) {
		t.Errorf("default list background = %+v, want Background1 %+v", got, p.Background1)
	}

	// Programmatic selection dispatches OnSelect and updates SelectedIndex.
	if err := medium.Select(1); err != nil {
		t.Fatalf("Select(1): %v", err)
	}
	if err := medium.Select(3); err != nil {
		t.Fatalf("Select(3): %v", err)
	}
	if medium.SelectedIndex() != 3 {
		t.Errorf("SelectedIndex after Select(3) = %d, want 3", medium.SelectedIndex())
	}
	if len(selected) != 2 || selected[0] != 1 || selected[1] != 3 {
		t.Errorf("programmatic OnSelect callbacks = %v, want [1 3]", selected)
	}

	// Pointer activation selects the clicked row through the native List.
	if err := win.InjectPointer(wenyi.PointerMove, mr.X+80, mr.Y+32+16, 0); err != nil {
		t.Fatalf("pointer move: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerDown, mr.X+80, mr.Y+32+16, 1); err != nil {
		t.Fatalf("pointer down: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerUp, mr.X+80, mr.Y+32+16, 1); err != nil {
		t.Fatalf("pointer up: %v", err)
	}
	commit(t, win)
	if medium.SelectedIndex() != 1 {
		t.Errorf("SelectedIndex after clicking row 1 = %d, want 1", medium.SelectedIndex())
	}
	if len(selected) != 3 || selected[2] != 1 {
		t.Errorf("pointer OnSelect callbacks = %v, want third callback 1", selected)
	}

	// The public List element API mutates items in place.
	if err := medium.AppendItem("epsilon"); err != nil {
		t.Fatalf("AppendItem: %v", err)
	}
	if err := medium.SetItemText(0, "alpha-updated"); err != nil {
		t.Fatalf("SetItemText: %v", err)
	}
	commit(t, win)
	if medium.ItemCount() != 5 {
		t.Errorf("ItemCount after AppendItem = %d, want 5", medium.ItemCount())
	}
	tree = readTree(t, win)
	if tree.findTextNode("alpha-updated") == nil || tree.findTextNode("epsilon") == nil {
		t.Errorf("updated/appended rows missing from tree")
	}
	if tree.findTextNode("alpha") != nil {
		t.Errorf("old row text still materialized after SetItemText")
	}
	if err := medium.RemoveItem(0); err != nil {
		t.Fatalf("RemoveItem: %v", err)
	}
	if err := medium.ClearItems(); err != nil {
		t.Fatalf("ClearItems: %v", err)
	}
	commit(t, win)
	if medium.ItemCount() != 0 || medium.SelectedIndex() != -1 {
		t.Errorf("after ClearItems count=%d selected=%d, want 0/-1", medium.ItemCount(), medium.SelectedIndex())
	}
}

func TestListViewLightDarkPalettesHoverAndFocus(t *testing.T) {
	for _, tc := range []struct {
		name string
		pal  fluent.Palette
	}{
		{"light", fluent.LightPalette()},
		{"dark", fluent.DarkPalette()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := newTestApp(t, 520, 380)
			kit := fluent.New(fluent.WithPalette(tc.pal))
			if err := app.Use(kit); err != nil {
				t.Fatal(err)
			}
			win := newTestWindow(t, app, 520, 380)
			root := resetRoot(t, win, tc.pal.Background2)
			col := kit.Column(root, fluent.Padding(16), fluent.Gap(12))
			list := kit.ListView(col, fluent.Items("row-0", "row-1", "row-2"), fluent.Width(260), fluent.Height(120))
			focusList := kit.ListView(col, fluent.Items("focus-0", "focus-1"),
				fluent.Width(260), fluent.Height(64),
				fluent.Border(1, tc.pal.Stroke1),
				fluent.Radius(6),
				fluent.Background(tc.pal.Background2))
			commit(t, win)
			if err := col.Err(); err != nil {
				t.Fatalf("layout errors: %v", err)
			}
			lr := layoutOf(t, list)
			tree := readTree(t, win)
			node := tree.findTextNode("row-0")
			if node == nil {
				t.Fatalf("missing row-0 text node")
			}
			if got := nodeTextColor(node); got != tc.pal.Foreground1 {
				t.Errorf("row ink = %+v, want Foreground1 %+v", got, tc.pal.Foreground1)
			}
			ts, _ := node["text_style"].(map[string]any)
			if ts == nil || ts["size"] != float64(14) || ts["line_height"] != float64(32) {
				t.Errorf("row text style = %v, want Body1 14px size with 32px row line box", ts)
			}
			img := capture(t, win)
			if got := img.at(int(lr.X+lr.W-4), int(lr.Y+lr.H-4)); !colorNear(got, tc.pal.Background1, 2) {
				t.Errorf("list surface = %+v, want Background1 %+v", got, tc.pal.Background1)
			}
			if got := img.at(int(lr.X+lr.W-4), int(lr.Y+lr.H-4)); got == tc.pal.Background2 {
				t.Errorf("list surface did not separate from page background")
			}
			// Selected row paints the Fluent subtle selected fill across the
			// row; unselected rows keep the list surface.
			if err := list.Select(1); err != nil {
				t.Fatalf("Select(1): %v", err)
			}
			commit(t, win)
			selectedImg := capture(t, win)
			if got := selectedImg.at(int(lr.X+lr.W-4), int(lr.Y+32+16)); !colorNear(got, tc.pal.SubtleBackgroundSelected, 2) {
				t.Errorf("selected row fill = %+v, want SubtleBackgroundSelected %+v", got, tc.pal.SubtleBackgroundSelected)
			}
			if got := selectedImg.at(int(lr.X+lr.W-4), int(lr.Y+16)); !colorNear(got, tc.pal.Background1, 2) {
				t.Errorf("unselected row fill = %+v, want Background1 %+v", got, tc.pal.Background1)
			}

			// The base List tracks hover per row; unselected rows use the
			// explicit Fluent subtle hover fill and leaving restores the
			// resting surface. The host surface stays unchanged.
			if err := win.InjectPointer(wenyi.PointerMove, lr.X+40, lr.Y+16, 0); err != nil {
				t.Fatalf("pointer move over list: %v", err)
			}
			commit(t, win)
			hovered := capture(t, win)
			if got := hovered.at(int(lr.X+lr.W-4), int(lr.Y+16)); !colorNear(got, tc.pal.SubtleBackgroundHover, 2) {
				t.Errorf("hovered row surface = %+v, want SubtleBackgroundHover %+v", got, tc.pal.SubtleBackgroundHover)
			}
			if got := hovered.at(int(lr.X+lr.W-4), int(lr.Y+lr.H-4)); !colorNear(got, tc.pal.Background1, 2) {
				t.Errorf("hovered list host surface = %+v, want Background1 %+v", got, tc.pal.Background1)
			}
			if got := hovered.at(int(lr.X+lr.W-4), int(lr.Y+32+16)); !colorNear(got, tc.pal.SubtleBackgroundSelected, 2) {
				t.Errorf("selected row lost selected fill during hover = %+v, want SubtleBackgroundSelected %+v", got, tc.pal.SubtleBackgroundSelected)
			}
			if err := win.InjectPointer(wenyi.PointerMove, 500, 360, 0); err != nil {
				t.Fatalf("pointer move away: %v", err)
			}
			commit(t, win)
			restored := capture(t, win)
			if got := restored.at(int(lr.X+lr.W-4), int(lr.Y+16)); !colorNear(got, tc.pal.Background1, 2) {
				t.Errorf("restored row surface = %+v, want Background1 %+v", got, tc.pal.Background1)
			}

			// Focus updates the host border color when a border is configured,
			// reserving the same border box so nothing shifts.
			before := layoutOf(t, focusList)
			if err := focusList.Focus(); err != nil {
				t.Fatalf("Focus: %v", err)
			}
			commit(t, win)
			after := layoutOf(t, focusList)
			if before != after {
				t.Errorf("focus shifted list layout: %+v -> %+v", before, after)
			}
			focusTree := readTree(t, win)
			focusBox := focusTree.findBoxAt(after)
			if focusBox == nil {
				t.Fatalf("focused list box node missing")
			}
			if got := styleColor(focusBox, "border_color"); got != tc.pal.StrokeFocus2 {
				t.Errorf("focused list border color = %+v, want StrokeFocus2 %+v", got, tc.pal.StrokeFocus2)
			}
			if got := styleColor(focusBox, "background"); got != tc.pal.Background2 {
				t.Errorf("focused list background = %+v, want override %+v", got, tc.pal.Background2)
			}
		})
	}
}

func TestListViewGrowFillsCardAndDesignMetrics(t *testing.T) {
	app := newTestApp(t, 720, 560)
	design := fluent.WinUIDesign(fluent.LightPalette())
	design.Metrics.ListView.Medium.ItemHeight = 40
	design.Metrics.ListView.DefaultHeight = 120
	kit := fluent.New(fluent.WithDesign(design))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 720, 560)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12))

	custom := kit.ListView(col, fluent.Items("metric-0", "metric-1"))
	card := kit.Card(col, fluent.CardFilled, fluent.SizeMedium, fluent.Width(420), fluent.Height(300))
	grown := kit.ListView(card, fluent.Items("card-0", "card-1", "card-2"), fluent.Grow())
	styled := kit.ListView(col, fluent.Items("style-0"),
		fluent.Width(280), fluent.Height(96),
		fluent.MinWidth(100), fluent.MaxWidth(300),
		fluent.MinHeight(40), fluent.MaxHeight(120),
		fluent.Border(1, p.Stroke1), fluent.Radius(6))

	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	cr := layoutOf(t, custom)
	if !near(float64(cr.H), 120, 0.5) {
		t.Errorf("custom metrics default height = %v, want 120", cr.H)
	}
	tree := readTree(t, win)
	firstRow := tree.findTextNode("metric-0")
	secondRow := tree.findTextNode("metric-1")
	if firstRow == nil || secondRow == nil {
		t.Fatalf("custom metric rows missing")
	}
	if got := nodeRect(firstRow).H; !near(float64(got), 40, 0.5) {
		t.Errorf("custom metric row height = %v, want 40", got)
	}
	if got := nodeRect(secondRow).Y - nodeRect(firstRow).Y; !near(float64(got), 40, 0.5) {
		t.Errorf("custom metric row step = %v, want 40", got)
	}

	// Grow inside a fixed card fills the card's padded content box.
	cardRect, grownRect := layoutOf(t, card), layoutOf(t, grown)
	wantX := cardRect.X + 1 + 12
	wantY := cardRect.Y + 1 + 12
	wantW := cardRect.W - 2 - 24
	wantH := cardRect.H - 2 - 24
	if !near(float64(grownRect.X), float64(wantX), 0.5) ||
		!near(float64(grownRect.Y), float64(wantY), 0.5) ||
		!near(float64(grownRect.W), float64(wantW), 0.5) ||
		!near(float64(grownRect.H), float64(wantH), 0.5) {
		t.Errorf("grown list = %+v, want card content box %v,%v %vx%v", grownRect, wantX, wantY, wantW, wantH)
	}

	sr := layoutOf(t, styled)
	if !near(float64(sr.W), 280, 0.5) || !near(float64(sr.H), 96, 0.5) {
		t.Errorf("styled list layout = %+v, want 280x96", sr)
	}
	styledNode := tree.findBoxAt(sr)
	if styledNode == nil {
		t.Fatalf("styled list node missing")
	}
	if got := styleColor(styledNode, "border_color"); got != p.Stroke1 {
		t.Errorf("styled list border color = %+v, want Stroke1 %+v", got, p.Stroke1)
	}
	if got := styleColor(styledNode, "background"); got != p.Background1 {
		t.Errorf("styled list background = %+v, want Background1 %+v", got, p.Background1)
	}
	widths, _ := styledNode["style"].(map[string]any)["border_width"].([]any)
	if len(widths) != 4 || widths[0] != float64(1) || widths[3] != float64(1) {
		t.Errorf("styled list border widths = %v, want uniform 1", widths)
	}
	radii, _ := styledNode["style"].(map[string]any)["border_radius"].([]any)
	if len(radii) != 4 || radii[0] != float64(6) || radii[3] != float64(6) {
		t.Errorf("styled list border radii = %v, want uniform 6", radii)
	}
}

func TestListViewRegistryAndLargeListVirtualization(t *testing.T) {
	app := newTestApp(t, 640, 420)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 420)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12))

	var selected []int64
	registered, err := app.CreateComponent("fluent.listview", col, fluent.ListViewProps{
		Items:         []string{"entry-a", "entry-b", "entry-c"},
		SelectedIndex: 1,
		Width:         300,
		Height:        96,
		OnSelect:      func(index int64) { selected = append(selected, index) },
	})
	if err != nil {
		t.Fatalf("CreateComponent(fluent.listview): %v", err)
	}
	if registered == nil || !registered.Valid() || registered.Err() != nil {
		t.Fatalf("registered listview invalid: %v", registered.Err())
	}
	if registered.ItemCount() != 3 || registered.SelectedIndex() != 1 {
		t.Errorf("registered listview count=%d selected=%d, want 3/1", registered.ItemCount(), registered.SelectedIndex())
	}
	if err := registered.Select(2); err != nil {
		t.Fatalf("registered Select(2): %v", err)
	}
	if len(selected) != 1 || selected[0] != 2 {
		t.Errorf("registered OnSelect = %v, want [2]", selected)
	}
	pointerProps, err := app.CreateComponent("fluent.listview", col, &fluent.ListViewProps{
		Items: []string{"pointer-row"}, Width: 280, Height: 64,
	})
	if err != nil {
		t.Fatalf("CreateComponent pointer props: %v", err)
	}
	if pointerProps.ItemCount() != 1 {
		t.Errorf("pointer-props listview count = %d, want 1", pointerProps.ItemCount())
	}

	// Large list smoke: 1000 rows stay virtualized by the native List; only the
	// visible window materializes, scrolling reveals a distant row.
	items := make([]string, 1000)
	for i := range items {
		items[i] = fmt.Sprintf("entry-%04d", i)
	}
	large := kit.ListView(col, fluent.Items(items...), fluent.Width(320), fluent.Height(160))
	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	if large.ItemCount() != 1000 {
		t.Fatalf("large list ItemCount = %d, want 1000", large.ItemCount())
	}
	if large.MaxOffset() <= 0 {
		t.Errorf("large list maxOffset = %v, want positive", large.MaxOffset())
	}
	tree := readTree(t, win)
	if tree.findTextNode("entry-0000") == nil {
		t.Errorf("large list first row not materialized")
	}
	if tree.findTextNode("entry-0100") != nil {
		t.Errorf("large list materialized an offscreen row before scrolling")
	}
	// Scroll beyond the first 256-row retention window; the core must
	// materialize the visible window relative to the first visible row.
	if err := large.ScrollTo(500 * 32); err != nil {
		t.Fatalf("ScrollTo: %v", err)
	}
	commit(t, win)
	if off := large.Offset(); off < 500*32-1 || off > 500*32+1 {
		t.Errorf("large list offset = %v, want %v", off, 500*32)
	}
	tree = readTree(t, win)
	if tree.findTextNode("entry-0500") == nil {
		t.Errorf("large list did not materialize entry-0500 after ScrollTo past 256")
	}
	if tree.findTextNode("entry-0000") != nil {
		t.Errorf("large list kept the offscreen first row after ScrollTo")
	}
	if len(tree.Nodes) > 120 {
		t.Errorf("large list tree materialized %d nodes, want a bounded visible window", len(tree.Nodes))
	}
}
