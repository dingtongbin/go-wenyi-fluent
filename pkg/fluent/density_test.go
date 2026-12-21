// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestDensityMetricsPresets(t *testing.T) {
	if got := fluent.ComfortableMetrics(); got != fluent.WinUIMetrics() || got.Density != fluent.ComfortableDensity {
		t.Fatalf("ComfortableMetrics differs from WinUIMetrics or has wrong density")
	}
	defaults := fluent.WinUIMetrics()
	if defaults.Density != fluent.ComfortableDensity {
		t.Errorf("default WinUIMetrics density = %q, want comfortable", defaults.Density)
	}
	if got := fluent.MetricsForDensity("unknown"); got != defaults {
		t.Errorf("unknown density did not fall back to comfortable metrics")
	}
	if got := fluent.MetricsForDensity(fluent.ComfortableDensity); got != defaults {
		t.Errorf("comfortable density metrics differ from defaults")
	}

	c := fluent.CompactMetrics()
	if c.Density != fluent.CompactDensity {
		t.Fatalf("compact density tag = %q", c.Density)
	}
	if c.FocusRingWidth != fluent.StrokeThick {
		t.Errorf("compact focus ring = %v, want 2", c.FocusRingWidth)
	}
	if c.Icon != (fluent.IconMetrics{Small: 14, Medium: 16, Large: 20}) {
		t.Errorf("compact icon ramp = %+v, want 14/16/20", c.Icon)
	}
	wantHeights := map[fluent.Size]float32{fluent.SizeSmall: 24, fluent.SizeMedium: 28, fluent.SizeLarge: 32}
	for size, want := range wantHeights {
		for name, got := range map[string]float32{
			"button": c.Button.Sizes.For(size).Height,
			"input":  c.Input.Sizes.For(size).Height,
			"choice": c.Choice.For(size).Height,
			"switch": c.Switch.For(size).Height,
			"slider": c.Slider.For(size).Height,
		} {
			if got != want {
				t.Errorf("compact %s %s height = %v, want %v", size, name, got, want)
			}
		}
		if got := c.Input.Sizes.For(size).Height; got != c.Button.Sizes.For(size).Height {
			t.Errorf("compact %s input height %v != button height %v", size, got, c.Button.Sizes.For(size).Height)
		}
	}
	if c.Button.Sizes.Medium.MinWidth != 64 || c.Button.Sizes.Medium.PaddingH != 8 || c.Button.Sizes.Medium.IconSize != 16 {
		t.Errorf("compact medium button recipe = %+v", c.Button.Sizes.Medium)
	}
	if c.Input.MinWidth != 140 || c.TextArea.MinWidth != 140 {
		t.Errorf("compact input/textarea min width = %v/%v, want 140", c.Input.MinWidth, c.TextArea.MinWidth)
	}
	if c.TextArea.Sizes.Small.Height != 32 || c.TextArea.Sizes.Medium.Height != 40 || c.TextArea.Sizes.Large.Height != 48 {
		t.Errorf("compact textarea min heights = %v/%v/%v, want 32/40/48",
			c.TextArea.Sizes.Small.Height, c.TextArea.Sizes.Medium.Height, c.TextArea.Sizes.Large.Height)
	}
	if c.TextArea.MaxHeightSmall >= c.TextArea.MaxHeightMedium || c.TextArea.MaxHeightMedium >= c.TextArea.MaxHeightLarge {
		t.Errorf("compact textarea max heights not increasing: %v/%v/%v",
			c.TextArea.MaxHeightSmall, c.TextArea.MaxHeightMedium, c.TextArea.MaxHeightLarge)
	}
	if c.ListView.Small.ItemHeight != 24 || c.ListView.Medium.ItemHeight != 28 ||
		c.ListView.Large.ItemHeight != 32 || c.ListView.DefaultHeight != 200 {
		t.Errorf("compact listview metrics = %+v, want 24/28/32 rows and 200 default height", c.ListView)
	}
	if c.Badge.Small.Height != 16 || c.Badge.Medium.Height != 20 ||
		c.Badge.Large.Height != 24 || c.Badge.ExtraLarge.Height != 28 {
		t.Errorf("compact badge heights = %v/%v/%v/%v, want 16/20/24/28",
			c.Badge.Small.Height, c.Badge.Medium.Height, c.Badge.Large.Height, c.Badge.ExtraLarge.Height)
	}
	if c.Tabs.Small.Height != 24 || c.Tabs.Medium.Height != 36 || c.Tabs.Large.Height != 44 {
		t.Errorf("compact tab heights = %v/%v/%v, want 24/36/44",
			c.Tabs.Small.Height, c.Tabs.Medium.Height, c.Tabs.Large.Height)
	}
	for _, size := range []fluent.Size{fluent.SizeSmall, fluent.SizeMedium, fluent.SizeLarge} {
		spec := c.Tabs.For(size)
		if spec.PaddingV < spec.UnderlineHeight {
			t.Errorf("compact tab %s paddingV %v < underline %v", size, spec.PaddingV, spec.UnderlineHeight)
		}
	}
	if c.Dialog.DefaultWidth != 420 || c.Dialog.MaxWidth != 480 || c.Dialog.Padding != 16 {
		t.Errorf("compact dialog metrics = %+v", c.Dialog)
	}
	if c.InfoBar.MinHeight != 40 || c.InfoBar.DismissSize != 24 || c.InfoBar.PaddingV != 8 {
		t.Errorf("compact infobar metrics = %+v", c.InfoBar)
	}
	if c.Card.Small.Padding != 6 || c.Card.Medium.Padding != 8 || c.Card.Large.Padding != 12 {
		t.Errorf("compact card padding = %+v", c.Card)
	}
	if c.Tooltip.PaddingTop != 4 || c.Tooltip.PaddingBottom != 6 || c.Divider.Inset != 8 {
		t.Errorf("compact tooltip/divider metrics = %+v / %+v", c.Tooltip, c.Divider)
	}

	// Compact metrics flow through Design/Kit values without touching palette,
	// icons, fonts or other Kits.
	base := fluent.WinUIDesign(fluent.LightPalette())
	compact := base.WithDensity(fluent.CompactDensity)
	if compact.Metrics != c || compact.Palette != base.Palette ||
		len(compact.Icons.Glyphs) != len(base.Icons.Glyphs) ||
		len(compact.Fonts.RegularFiles) != len(base.Fonts.RegularFiles) {
		t.Errorf("WithDensity(compact) did not preserve design sections or metrics")
	}
	if base.Metrics != defaults {
		t.Errorf("WithDensity mutated the source Design metrics")
	}
	if restored := compact.WithDensity(fluent.ComfortableDensity); restored.Metrics != defaults {
		t.Errorf("WithDensity(comfortable) did not restore default metrics")
	}
	kit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	if kit.Density() != fluent.CompactDensity || kit.Design().Metrics != c {
		t.Errorf("WithDensity kit density=%q metrics mismatch", kit.Density())
	}
	comfortableKit := kit.WithDensity(fluent.ComfortableDensity)
	if comfortableKit.Density() != fluent.ComfortableDensity || comfortableKit.Design().Metrics != defaults {
		t.Errorf("derived comfortable kit did not restore defaults")
	}
	if kit.Design().Metrics != c {
		t.Errorf("derived kit mutated compact kit")
	}
}

func TestDensityRendersControls(t *testing.T) {
	for _, tc := range []struct {
		name    string
		density fluent.Density
	}{
		{"comfortable", fluent.ComfortableDensity},
		{"compact", fluent.CompactDensity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := newTestApp(t, 680, 900)
			kit := fluent.New(fluent.WithDensity(tc.density))
			if err := app.Use(kit); err != nil {
				t.Fatal(err)
			}
			m := kit.Design().Metrics
			p := kit.Palette()
			win := newTestWindow(t, app, 680, 900)
			root := resetRoot(t, win, p.Background2)
			col := kit.Column(root, fluent.Padding(16), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))

			smallBtn := kit.Button(col, "Small", fluent.ButtonPrimary, fluent.SizeSmall)
			mediumBtn := kit.Button(col, "Medium", fluent.ButtonPrimary, fluent.SizeMedium)
			largeBtn := kit.Button(col, "Large", fluent.ButtonPrimary, fluent.SizeLarge)
			box := kit.TextBox(col, "value", fluent.Width(220))
			area := kit.TextArea(col, "notes", fluent.Width(220))
			checkbox := kit.Checkbox(col, "Check", true)
			radio := kit.Radio(col, "Radio", true)
			sw := kit.Switch(col, "Switch", true)
			slider := kit.Slider(col, 50, fluent.Width(180))
			tabs := kit.Tabs(col, []fluent.TabItem{{Label: "One"}, {Label: "Two"}})
			list := kit.ListView(col, fluent.Items("Row A", "Row B", "Row C"))
			badgeMedium := kit.Badge(col, "New", fluent.BadgeBrand)
			badgeLarge := kit.Badge(col, "Large", fluent.BadgeBrand, fluent.SizeLarge)
			card := kit.Card(col, fluent.Padding(4))
			kit.Text(card, "Card")
			dialog := kit.ContentDialog(root, "Confirm", "Apply density?")
			commit(t, win)
			if err := col.Err(); err != nil {
				t.Fatalf("layout errors: %v", err)
			}

			// Control heights follow the density ramp exactly.
			for _, item := range []struct {
				name string
				el   *wenyi.Element
				want float32
			}{
				{"small button", smallBtn, m.Button.Sizes.For(fluent.SizeSmall).Height},
				{"medium button", mediumBtn, m.Button.Sizes.For(fluent.SizeMedium).Height},
				{"large button", largeBtn, m.Button.Sizes.For(fluent.SizeLarge).Height},
				{"textbox", box, m.Input.Sizes.For(fluent.SizeMedium).Height},
				{"textarea", area, m.TextArea.Sizes.For(fluent.SizeMedium).Height},
				{"checkbox", checkbox, m.Choice.For(fluent.SizeMedium).Height},
				{"radio", radio, m.Choice.For(fluent.SizeMedium).Height},
				{"switch", sw, m.Switch.For(fluent.SizeMedium).Height},
				{"slider", slider, m.Slider.For(fluent.SizeMedium).Height},
				{"badge medium", badgeMedium, m.Badge.Medium.Height},
				{"badge large", badgeLarge, m.Badge.Large.Height},
			} {
				if r := layoutOf(t, item.el); r.H != item.want {
					t.Errorf("%s height = %v, want %v", item.name, r.H, item.want)
				}
			}
			if r := layoutOf(t, list); r.H != m.ListView.DefaultHeight {
				t.Errorf("listview height = %v, want %v", r.H, m.ListView.DefaultHeight)
			}
			// Native List rows use the density item height.
			tree := readTree(t, win)
			if row := tree.findTextNode("Row A"); row != nil {
				if got := nodeLayout(row).H; got != m.ListView.Medium.ItemHeight {
					t.Errorf("list row height = %v, want %v", got, m.ListView.Medium.ItemHeight)
				}
			} else {
				t.Errorf("list row text node missing")
			}

			// Tab button height and underline height come from the Tabs recipe.
			snap, err := win.TreeSnapshot()
			if err != nil {
				t.Fatalf("TreeSnapshot: %v", err)
			}
			tabButtonNode := snap.FindByDebugName("fluent.tabs.tab[0].button")
			tabUnderlineNode := snap.FindByDebugName("fluent.tabs.tab[0].underline")
			if tabButtonNode == nil || tabUnderlineNode == nil {
				t.Fatalf("tab debug nodes missing")
			}
			tabSpec := m.Tabs.For(fluent.SizeMedium)
			if tabButtonNode.Layout.H != tabSpec.Height-tabSpec.UnderlineHeight {
				t.Errorf("tab button height = %v, want %v", tabButtonNode.Layout.H, tabSpec.Height-tabSpec.UnderlineHeight)
			}
			if tabUnderlineNode.Layout.H != tabSpec.UnderlineHeight {
				t.Errorf("tab underline height = %v, want %v", tabUnderlineNode.Layout.H, tabSpec.UnderlineHeight)
			}

			// Deterministic pixel checks for fills/borders/selection chrome.
			img := capture(t, win)
			mr := layoutOf(t, mediumBtn)
			if got := img.at(int(mr.X+mr.W/2), int(mr.Y+2)); !colorNear(got, p.BrandBackground, 4) {
				t.Errorf("medium button fill = %+v, want %+v", got, p.BrandBackground)
			}
			br := layoutOf(t, box)
			if got := img.at(int(br.X), int(br.Y+br.H/2)); !colorNear(got, p.Stroke1, 4) {
				t.Errorf("textbox border = %+v, want %+v", got, p.Stroke1)
			}
			ur := tabUnderlineNode.Layout
			if got := img.at(int(ur.X+ur.W/2), int(ur.Y+ur.H/2)); !colorNear(got, p.CompoundBrandStroke, 6) {
				t.Errorf("selected tab underline = %+v, want %+v", got, p.CompoundBrandStroke)
			}
			badgeRect := layoutOf(t, badgeMedium)
			if got := img.at(int(badgeRect.X+badgeRect.W/2), int(badgeRect.Y+1)); !colorNear(got, p.BrandBackground, 4) {
				t.Errorf("badge fill = %+v, want %+v", got, p.BrandBackground)
			}
			listRect := layoutOf(t, list)
			if got := img.at(int(listRect.X+listRect.W-8), int(listRect.Y+listRect.H-8)); !colorNear(got, p.Background1, 4) {
				t.Errorf("list surface = %+v, want %+v", got, p.Background1)
			}

			// Dialog width and action button height follow the density.
			if err := dialog.SetOpen(true); err != nil {
				t.Fatalf("SetOpen(true): %v", err)
			}
			commit(t, win)
			dr := layoutOf(t, dialog)
			if dr.W != m.Dialog.DefaultWidth {
				t.Errorf("dialog width = %v, want %v", dr.W, m.Dialog.DefaultWidth)
			}
			if err := dialog.Focus(); err != nil {
				t.Fatalf("focus dialog: %v", err)
			}
			commit(t, win)
			confirmNode := readTree(t, win).findNodes(func(n map[string]any) bool {
				dn, _ := n["debug_name"].(string)
				return dn == "fluent.dialog.confirm"
			})
			if len(confirmNode) == 0 {
				t.Fatalf("dialog confirm node missing")
			}
			if got := nodeLayout(confirmNode[0]).H; got != m.Button.Sizes.For(fluent.SizeMedium).Height {
				t.Errorf("dialog confirm button height = %v, want %v", got, m.Button.Sizes.For(fluent.SizeMedium).Height)
			}
			_ = tabs
		})
	}
}
