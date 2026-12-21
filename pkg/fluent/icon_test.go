// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"strings"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func dumpNodeByDebugName(t *testing.T, tree *dumpTree, name string) map[string]any {
	t.Helper()
	for _, n := range tree.Nodes {
		if dn, _ := n["debug_name"].(string); dn == name {
			return n
		}
	}
	t.Fatalf("debug_name %q not found in tree", name)
	return nil
}

func TestIconSizesColorsRolesDisabledAndMirror(t *testing.T) {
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
			row := kit.Row(root, fluent.Padding(16), fluent.Gap(8), fluent.AlignItems(wenyi.AlignCenter))

			small := kit.Icon(row, fluent.IconAdd, fluent.SizeSmall, fluent.DebugName("icon.small"))
			medium := kit.Icon(row, fluent.IconSearch, fluent.SizeMedium, fluent.DebugName("icon.medium"))
			large := kit.Icon(row, fluent.IconSettings, fluent.SizeLarge, fluent.DebugName("icon.large"))
			explicit := kit.Icon(row, fluent.IconEdit, fluent.IconSize(32), fluent.DebugName("icon.explicit"))
			secondary := kit.Icon(row, fluent.IconInfo, fluent.IconRole(fluent.IconColorSecondary), fluent.DebugName("icon.secondary"))
			danger := kit.Icon(row, fluent.IconError, fluent.IconRole(fluent.IconColorDanger), fluent.DebugName("icon.danger"))
			brand := kit.Icon(row, fluent.IconFavoriteStar, fluent.IconRole(fluent.IconColorBrand), fluent.DebugName("icon.brand"))
			success := kit.Icon(row, fluent.IconCompleted, fluent.IconRole(fluent.IconColorSuccess), fluent.DebugName("icon.success"))
			warning := kit.Icon(row, fluent.IconWarning, fluent.IconRole(fluent.IconColorWarning), fluent.DebugName("icon.warning"))
			explicitColor := kit.Icon(row, fluent.IconFlag, fluent.IconColor(wenyi.RGB(12, 34, 56)), fluent.DebugName("icon.color"))
			disabled := kit.Icon(row, fluent.IconDelete, fluent.Disabled(), fluent.DebugName("icon.disabled"))
			mirrored := kit.Icon(row, fluent.IconChevronRight, fluent.IconMirror(true), fluent.DebugName("icon.mirror"))
			commit(t, win)
			_ = secondary
			_ = danger
			_ = brand
			_ = success
			_ = warning
			_ = explicitColor
			_ = disabled
			if err := row.Err(); err != nil {
				t.Fatalf("layout errors: %v", err)
			}

			for _, tc := range []struct {
				name string
				el   *wenyi.Element
				size float32
			}{
				{"small", small, 16},
				{"medium", medium, 20},
				{"large", large, 24},
				{"explicit", explicit, 32},
			} {
				r := layoutOf(t, tc.el)
				if r.W != tc.size || r.H != tc.size {
					t.Errorf("%s icon layout = %+v, want %vx%v", tc.name, r, tc.size, tc.size)
				}
			}

			tree := readTree(t, win)
			colors := []struct {
				name string
				want wenyi.Color
			}{
				{"icon.small", p.Foreground1},
				{"icon.secondary", p.Foreground2},
				{"icon.danger", p.PaletteRedForeground1},
				{"icon.brand", p.CompoundBrandForeground1},
				{"icon.success", p.StatusSuccessForeground1},
				{"icon.warning", p.StatusWarningForeground1},
				{"icon.color", wenyi.RGB(12, 34, 56)},
				{"icon.disabled", p.ForegroundDisabled},
			}
			for _, tc := range colors {
				node := dumpNodeByDebugName(t, tree, tc.name)
				if got := nodeTextColor(node); !colorNear(got, tc.want, 1) {
					t.Errorf("%s color = %+v, want %+v", tc.name, got, tc.want)
				}
			}

			// Explicit local color wins over disabled state.
			override := kit.Icon(row, fluent.IconSave, fluent.Disabled(), fluent.IconColor(wenyi.RGB(9, 8, 7)), fluent.DebugName("icon.override"))
			commit(t, win)
			if got := nodeTextColor(dumpNodeByDebugName(t, readTree(t, win), "icon.override")); !colorNear(got, wenyi.RGB(9, 8, 7), 1) {
				t.Errorf("explicit color override = %+v, want 9,8,7", got)
			}
			_ = override

			// RTL mirroring uses a horizontal reflection around the icon box
			// without changing its layout bounds.
			style, err := mirrored.ComputedStyle()
			if err != nil {
				t.Fatalf("mirrored ComputedStyle: %v", err)
			}
			wantTransform := [6]float32{-1, 0, 0, 1, 20, 0}
			if style.Transform != wantTransform {
				t.Errorf("mirrored transform = %v, want %v", style.Transform, wantTransform)
			}
			if r := layoutOf(t, mirrored); r.W != 20 || r.H != 20 {
				t.Errorf("mirrored layout = %+v, want 20x20", r)
			}
			plainStyle, err := medium.ComputedStyle()
			if err != nil {
				t.Fatalf("plain ComputedStyle: %v", err)
			}
			if plainStyle.Transform != [6]float32{1, 0, 0, 1, 0, 0} {
				t.Errorf("plain transform = %v, want identity", plainStyle.Transform)
			}
		})
	}
}

func TestIconVariantsFallbackAndCustomDesign(t *testing.T) {
	// Deterministic fallback without an icon font: regular and filled star
	// resolve to distinct Unicode symbols; names without a filled glyph fall
	// back to their regular symbol.
	app := newTestApp(t, 420, 240)
	design := fluent.WinUIDesign(fluent.LightPalette())
	design.Icons.Files = []string{"missing-icon-font.ttf"}
	kit := fluent.New(fluent.WithDesign(design))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	if kit.LoadedIconFont() != "" {
		t.Fatalf("LoadedIconFont = %q, want empty fallback", kit.LoadedIconFont())
	}
	if got := kit.ResolvedIconVariant(fluent.IconFavoriteStar, fluent.IconVariantRegular); got != "☆" {
		t.Errorf("regular star fallback = %q, want ☆", got)
	}
	if got := kit.ResolvedIconVariant(fluent.IconFavoriteStar, fluent.IconVariantFilled); got != "★" {
		t.Errorf("filled star fallback = %q, want ★", got)
	}
	if got := kit.ResolvedIconVariant(fluent.IconAdd, fluent.IconVariantFilled); got != "+" {
		t.Errorf("filled add fallback = %q, want +", got)
	}

	// Without an icon font the default bundled vector provider renders the
	// icons as original vector assets (no Unicode symbol text nodes); the
	// diagnostic ResolvedIconVariant still reports deterministic symbols.
	p := kit.Palette()
	win := newTestWindow(t, app, 420, 240)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(8))
	regular := kit.Icon(col, fluent.IconFavoriteStar, fluent.DebugName("icon.star.regular"))
	filled := kit.Icon(col, fluent.IconFavoriteStar, fluent.IconFilled(), fluent.DebugName("icon.star.filled"))
	fallback := kit.Icon(col, fluent.IconAdd, fluent.IconFilled(), fluent.DebugName("icon.add.filled"))
	commit(t, win)
	snap, err := win.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	for _, name := range []string{"icon.star.regular", "icon.star.filled", "icon.add.filled"} {
		node := snap.FindByDebugName(name)
		if node == nil {
			t.Fatalf("%s icon node missing", name)
		}
		if node.Kind != "container" || len(node.Children) == 0 || node.Children[0].Kind != "canvas" {
			t.Errorf("%s = kind:%q children:%d, want container with canvas child", name, node.Kind, len(node.Children))
		}
	}
	// Regular and filled vector geometry differ for the star while a name
	// without a distinct filled vector reuses its regular geometry.
	reg := kit.Design().Icons.Vectors["favoritestar"]
	fill := kit.Design().Icons.Vectors["favoritestarfill"]
	if len(reg.Paths) == 0 || len(fill.Paths) == 0 || reg.Paths[0].Fill || !fill.Paths[0].Fill {
		t.Errorf("star vectors regular/filled fill flags = %v/%v, want false/true", reg.Paths, fill.Paths)
	}
	if len(kit.Design().Icons.Vectors["add"].Paths) == 0 {
		t.Errorf("add vector missing for filled fallback")
	}
	_ = regular
	_ = filled
	_ = fallback

	// Custom icon glyphs/symbols/vectors supplied through the Kit Design are
	// honored. A canonical name without a vector falls back to its
	// deterministic symbol text, and a non-nil empty vector map disables the
	// bundled vectors.
	customDesign := fluent.WinUIDesign(fluent.LightPalette())
	customDesign.Icons.Files = []string{"missing-icon-font.ttf"}
	customDesign.Icons.Glyphs["acmelogo"] = 0xE700
	customDesign.Icons.Symbols["acmelogo"] = "A"
	customDesign.Icons.FilledGlyphs["acmelogo"] = 0xE701
	customDesign.Icons.FilledSymbols["acmelogo"] = "★"
	customDesign.Icons.Vectors["acmelogo"] = fluent.IconVector{Paths: []fluent.IconVectorPath{
		{Points: []float32{4, 4, 20, 20}},
	}}
	customKit := fluent.New(fluent.WithDesign(customDesign))
	if got := customKit.ResolvedIconText("acme-logo"); got != "A" {
		t.Errorf("custom regular symbol = %q, want A", got)
	}
	if got := customKit.ResolvedIconVariant("acme-logo", fluent.IconVariantFilled); got != "★" {
		t.Errorf("custom filled symbol = %q, want ★", got)
	}
	customWin := newTestWindow(t, app, 420, 240)
	customRoot := resetRoot(t, customWin, p.Background2)
	customRow := customKit.Row(customRoot, fluent.Padding(8), fluent.Gap(8))
	customIcon := customKit.Icon(customRow, "acme-logo", fluent.DebugName("custom.vector"))
	missingDesign := fluent.WinUIDesign(fluent.LightPalette())
	missingDesign.Icons.Files = []string{"missing-icon-font.ttf"}
	missingDesign.Icons.Symbols["missingglyph"] = "M"
	missingDesign.Icons.Glyphs["missingglyph"] = 0xE7FF
	missingDesign.Icons.Vectors = map[string]fluent.IconVector{}
	missingKit := fluent.New(fluent.WithDesign(missingDesign))
	missingIcon := missingKit.Icon(customRow, "missingglyph", fluent.DebugName("missing.vector"))
	disabledIcon := missingKit.Icon(customRow, fluent.IconAdd, fluent.DebugName("symbol.fallback"))
	commit(t, customWin)
	if r := layoutOf(t, customIcon); r.W != 20 || r.H != 20 {
		t.Errorf("custom vector icon layout = %+v, want 20x20", r)
	}
	if r := layoutOf(t, missingIcon); r.W != 20 || r.H != 20 {
		t.Errorf("missing vector fallback layout = %+v, want 20x20", r)
	}
	if r := layoutOf(t, disabledIcon); r.W != 20 || r.H != 20 {
		t.Errorf("symbol fallback layout = %+v, want 20x20", r)
	}
	missingSnap, err := customWin.TreeSnapshot()
	if err != nil {
		t.Fatalf("custom TreeSnapshot: %v", err)
	}
	if n := missingSnap.FindByDebugName("missing.vector"); n == nil || n.Kind != "text" || n.Text != "M" {
		t.Errorf("missing vector fallback = %+v, want text M", n)
	}
	if n := missingSnap.FindByDebugName("symbol.fallback"); n == nil || n.Kind != "text" || n.Text != "+" {
		t.Errorf("disabled bundled vector fallback = %+v, want text +", n)
	}
	if n := missingSnap.FindByDebugName("custom.vector"); n == nil || n.Kind != "container" {
		t.Errorf("custom vector node = %+v, want container", n)
	}
}

func TestIconAccessibilitySemantics(t *testing.T) {
	app := newTestApp(t, 480, 280)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 480, 280)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(8))
	decorative := kit.Icon(col, fluent.IconAdd, fluent.DebugName("icon.decorative"))
	semantic := kit.Icon(col, fluent.IconSettings, fluent.IconLabel("Settings"), fluent.IconDescription("Open settings"), fluent.DebugName("icon.semantic"))
	forcedDecorative := kit.Icon(col, fluent.IconInfo, fluent.IconLabel("Ignored"), fluent.IconDecorative(), fluent.DebugName("icon.forced-decorative"))
	disabledSemantic := kit.Icon(col, fluent.IconDelete, fluent.IconLabel("Delete item"), fluent.Disabled(), fluent.DebugName("icon.disabled-semantic"))
	commit(t, win)

	decoInfo, err := decorative.A11y()
	if err != nil {
		t.Fatalf("decorative A11y: %v", err)
	}
	if decoInfo.Flags&wenyi.A11yFlagHidden == 0 {
		t.Errorf("decorative icon flags = %#x, want hidden", decoInfo.Flags)
	}
	forcedInfo, err := forcedDecorative.A11y()
	if err != nil {
		t.Fatalf("forced decorative A11y: %v", err)
	}
	if forcedInfo.Flags&wenyi.A11yFlagHidden == 0 {
		t.Errorf("forced decorative icon flags = %#x, want hidden", forcedInfo.Flags)
	}

	semInfo, err := semantic.A11y()
	if err != nil {
		t.Fatalf("semantic A11y: %v", err)
	}
	if semInfo.Role != wenyi.A11yRoleImage || semInfo.Name != "Settings" || semInfo.Description != "Open settings" {
		t.Errorf("semantic a11y = %+v, want Image/Settings/Open settings", semInfo)
	}
	if semInfo.Flags&wenyi.A11yFlagHidden != 0 {
		t.Errorf("semantic icon unexpectedly hidden: %#x", semInfo.Flags)
	}
	disabledInfo, err := disabledSemantic.A11y()
	if err != nil {
		t.Fatalf("disabled semantic A11y: %v", err)
	}
	if disabledInfo.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Errorf("disabled semantic icon flags = %#x, want disabled", disabledInfo.Flags)
	}

	// The a11y tree dump includes the semantic label and omits decorative ones.
	raw, err := win.DumpA11yJSON()
	if err != nil {
		t.Fatalf("DumpA11yJSON: %v", err)
	}
	if !strings.Contains(raw, "Settings") {
		t.Errorf("a11y dump missing semantic icon label")
	}
	if strings.Contains(raw, "Ignored") {
		t.Errorf("a11y dump leaked forced-decorative label")
	}
}

func TestIconRegistryAndDebugName(t *testing.T) {
	app := newTestApp(t, 400, 220)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 400, 220)
	root := resetRoot(t, win, kit.Palette().Background2)
	row := kit.Row(root, fluent.Padding(12), fluent.Gap(8))

	valueEl, err := app.CreateComponent("fluent.icon", row, fluent.IconProps{
		Icon: fluent.IconAdd, Size: fluent.SizeSmall, Role: fluent.IconColorSecondary, Label: "Add",
	})
	if err != nil {
		t.Fatalf("CreateComponent value: %v", err)
	}
	ptrEl, err := app.CreateComponent("fluent.icon", row, &fluent.IconProps{
		Icon: fluent.IconFavoriteStar, Variant: fluent.IconVariantFilled, DebugName: "custom.icon",
	})
	if err != nil {
		t.Fatalf("CreateComponent pointer: %v", err)
	}
	commit(t, win)
	if valueEl.DebugName() != "fluent.icon" {
		t.Errorf("value icon debug name = %q, want fluent.icon", valueEl.DebugName())
	}
	if ptrEl.DebugName() != "custom.icon" {
		t.Errorf("pointer icon debug name = %q, want custom.icon", ptrEl.DebugName())
	}
	if r := layoutOf(t, valueEl); r.W != 16 || r.H != 16 {
		t.Errorf("registry small icon layout = %+v, want 16x16", r)
	}
}
