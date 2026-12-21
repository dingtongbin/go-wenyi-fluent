// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestBundledIconVectorsCoverDefaultIconSet(t *testing.T) {
	icons := fluent.DefaultIconSet()
	if len(icons.Vectors) < len(icons.Glyphs) {
		t.Fatalf("bundled vectors = %d, default glyphs = %d; every default icon needs a vector fallback", len(icons.Vectors), len(icons.Glyphs))
	}
	for name := range icons.Glyphs {
		vector, ok := icons.Vectors[name]
		if !ok {
			t.Errorf("icon %q has no bundled vector fallback", name)
			continue
		}
		if len(vector.Paths) == 0 {
			t.Errorf("icon %q has empty vector geometry", name)
		}
		for pi, path := range vector.Paths {
			if len(path.Points) < 4 || len(path.Points)%2 != 0 {
				t.Errorf("icon %q path %d has invalid point list length %d", name, pi, len(path.Points))
			}
		}
	}
	if icons.UseVectors {
		t.Errorf("default IconSet.UseVectors = true, want system font preference unless forced")
	}
	// Design copies isolate the vector map and point slices from caller
	// mutation.
	design := fluent.WinUIDesign(fluent.LightPalette())
	design.Icons.Vectors["add"].Paths[0].Points[0] = 999
	if fresh := fluent.WinUIDesign(fluent.LightPalette()); fresh.Icons.Vectors["add"].Paths[0].Points[0] == 999 {
		t.Errorf("WinUIDesign shared vector point storage")
	}
	kit := fluent.New(fluent.WithDesign(design))
	returned := kit.Design()
	returned.Icons.Vectors["add"].Paths[0].Points[0] = 777
	if kit.Design().Icons.Vectors["add"].Paths[0].Points[0] == 777 {
		t.Errorf("Kit.Design vector copy shared point storage")
	}
}

func TestBundledIconsRenderWithoutHostIconFont(t *testing.T) {
	for _, tc := range []struct {
		name string
		p    fluent.Palette
	}{
		{"light", fluent.LightPalette()},
		{"dark", fluent.DarkPalette()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := newTestApp(t, 640, 620)
			design := fluent.WinUIDesign(tc.p)
			design.Icons.Files = []string{"missing-icon-font.ttf"}
			kit := fluent.New(fluent.WithDesign(design))
			if err := app.Use(kit); err != nil {
				t.Fatal(err)
			}
			if kit.LoadedIconFont() != "" {
				t.Fatalf("LoadedIconFont = %q, want no host icon font", kit.LoadedIconFont())
			}
			p := kit.Palette()
			win := newTestWindow(t, app, 640, 620)
			root := resetRoot(t, win, p.Background1)
			col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

			small := kit.Icon(col, fluent.IconAdd, fluent.SizeSmall, fluent.IconRole(fluent.IconColorPrimary), fluent.DebugName("vec.small"))
			medium := kit.Icon(col, fluent.IconSearch, fluent.SizeMedium, fluent.IconRole(fluent.IconColorDanger), fluent.DebugName("vec.medium"))
			large := kit.Icon(col, fluent.IconSettings, fluent.SizeLarge, fluent.IconRole(fluent.IconColorBrand), fluent.DebugName("vec.large"))
			btn := kit.Button(col, "Save", fluent.ButtonPrimary, fluent.Icon(fluent.IconSave), fluent.DebugName("vec.button"))
			iconBtn := kit.IconButton(col, fluent.IconMore, fluent.ButtonSecondary, fluent.DebugName("vec.iconbutton"))
			tabs := kit.Tabs(col, []fluent.TabItem{{Label: "One", Icon: fluent.IconEdit}, {Label: "Two"}})
			badge := kit.Badge(col, "New", fluent.BadgeBrand, fluent.Icon(fluent.IconAdd), fluent.DebugName("vec.badge"))
			info := kit.InfoBar(col, "Saved", "Changes stored", fluent.InfoBarSuccess, fluent.Width(360), fluent.DebugName("vec.infobar"))
			commit(t, win)
			if err := col.Err(); err != nil {
				t.Fatalf("layout errors: %v", err)
			}
			_ = tabs

			// Sizes and colors of standalone vector icons.
			for _, item := range []struct {
				name string
				el   *wenyi.Element
				size float32
			}{
				{"small", small, 16}, {"medium", medium, 20}, {"large", large, 24},
			} {
				if r := layoutOf(t, item.el); r.W != item.size || r.H != item.size {
					t.Errorf("%s icon layout = %+v, want %vx%v", item.name, r, item.size, item.size)
				}
			}
			snap, err := win.TreeSnapshot()
			if err != nil {
				t.Fatalf("TreeSnapshot: %v", err)
			}
			for _, name := range []string{"vec.small", "vec.medium", "vec.large", "vec.button.icon", "vec.iconbutton.icon", "vec.badge.icon", "vec.infobar.icon", "fluent.tabs.tab[0].icon"} {
				node := snap.FindByDebugName(name)
				if node == nil {
					t.Errorf("vector node %q missing", name)
					continue
				}
				if node.Kind != "container" || len(node.Children) == 0 || node.Children[0].Kind != "canvas" {
					t.Errorf("vector node %q = kind:%q children:%d, want container with canvas", name, node.Kind, len(node.Children))
				}
			}
			// Vector icons paint their semantic colors in both palettes.
			img := capture(t, win)
			mediumRect := layoutOf(t, medium)
			if _, _, ok := img.findColor(mediumRect, p.PaletteRedForeground1, 6); !ok {
				t.Errorf("medium danger icon did not paint %+v in %+v", p.PaletteRedForeground1, mediumRect)
			}
			largeRect := layoutOf(t, large)
			if _, _, ok := img.findColor(largeRect, p.CompoundBrandForeground1, 6); !ok {
				t.Errorf("large brand icon did not paint %+v in %+v", p.CompoundBrandForeground1, largeRect)
			}
			smallRect := layoutOf(t, small)
			if _, _, ok := img.findColor(smallRect, p.Foreground1, 96); !ok {
				t.Errorf("small primary icon did not paint %+v in %+v", p.Foreground1, smallRect)
			}
			// Button, IconButton, Badge and InfoBar render vector icons without
			// any host icon font or Unicode fallback text glyphs.
			if readTree(t, win).hasText("+") {
				t.Errorf("vector render emitted Unicode fallback glyph text")
			}
			if r := layoutOf(t, iconBtn); r.W != 32 || r.H != 32 {
				t.Errorf("vector icon button layout = %+v, want 32x32", r)
			}
			_ = btn
			_ = badge
			_ = info
		})
	}
}

func TestBundledVectorsForceHostIndependentRendering(t *testing.T) {
	app := newTestApp(t, 360, 220)
	design := fluent.WinUIDesign(fluent.LightPalette())
	design.Icons.UseVectors = true
	kit := fluent.New(fluent.WithDesign(design))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 360, 220)
	root := resetRoot(t, win, p.Background1)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(8))
	icon := kit.Icon(col, fluent.IconAdd, fluent.DebugName("forced.vector"))
	button := kit.Button(col, "Add", fluent.Icon(fluent.IconAdd), fluent.DebugName("forced.button"))
	commit(t, win)
	snap, err := win.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	node := snap.FindByDebugName("forced.vector")
	if node == nil || node.Kind != "container" || len(node.Children) == 0 || node.Children[0].Kind != "canvas" {
		t.Fatalf("forced vector icon = %+v, want container with canvas even with system icon font", node)
	}
	if r := layoutOf(t, icon); r.W != 20 || r.H != 20 {
		t.Errorf("forced vector icon layout = %+v, want 20x20", r)
	}
	if n := snap.FindByDebugName("forced.button.icon"); n == nil || n.Kind != "container" {
		t.Errorf("forced button icon = %+v, want vector container", n)
	}
	if readTree(t, win).hasText("+") {
		t.Errorf("forced vector mode emitted fallback glyph text")
	}
	_ = button
}
