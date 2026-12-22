// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func textColorOf(t *testing.T, win *wenyi.Window, name string) wenyi.Color {
	t.Helper()
	tree := readTree(t, win)
	return nodeTextColor(dumpNodeByDebugName(t, tree, name))
}

func TestIconColorInheritFollowsParentForeground(t *testing.T) {
	design := fluent.WinUIDesign(fluent.LightPalette())
	design.Icons.Vectors = map[string]fluent.IconVector{}
	kit := fluent.New(fluent.WithDesign(design))
	app := newTestApp(t, 640, 360)
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 640, 360)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	p := kit.Palette()

	parent := wenyi.NewRow(col, wenyi.NewStyle().Display(wenyi.DisplayRow).Gap(6))
	kit.Text(parent, "Colored sibling", fluent.TextColor(p.Foreground2))
	before := kit.Icon(parent, fluent.IconAdd, fluent.IconRole(fluent.IconColorInherit), fluent.DebugName("reg.icon.before"))
	secondary := kit.Icon(parent, fluent.IconAdd, fluent.IconRole(fluent.IconColorInherit), fluent.DebugName("reg.icon.secondary"))
	after := kit.Icon(parent, fluent.IconAdd, fluent.IconRole(fluent.IconColorInherit), fluent.DebugName("reg.icon.after"))
	_ = before
	_ = after

	explicitParent := wenyi.NewRow(col, wenyi.NewStyle().Display(wenyi.DisplayRow).Gap(6))
	_ = explicitParent.SetTextStyle(wenyi.NewTextStyle().Color(p.Foreground2))
	kit.Text(explicitParent, "Own foreground")
	explicit := kit.Icon(explicitParent, fluent.IconAdd, fluent.IconRole(fluent.IconColorInherit), fluent.DebugName("reg.icon.explicit"))

	brandParent := wenyi.NewRow(col, wenyi.NewStyle().Display(wenyi.DisplayRow).Gap(6))
	_ = brandParent.SetTextStyle(wenyi.NewTextStyle().Color(p.CompoundBrandForeground1))
	kit.Text(brandParent, "Brand", fluent.TextColor(p.Foreground2))
	brand := kit.Icon(brandParent, fluent.IconAdd, fluent.IconRole(fluent.IconColorInherit), fluent.DebugName("reg.icon.brand"))

	disabledParent := wenyi.NewRow(col, wenyi.NewStyle().Display(wenyi.DisplayRow).Gap(6))
	_ = disabledParent.SetTextStyle(wenyi.NewTextStyle().Color(p.Foreground1))
	kit.Text(disabledParent, "Disabled", fluent.TextColor(p.Foreground2))
	disabled := kit.Icon(disabledParent, fluent.IconAdd, fluent.IconRole(fluent.IconColorInherit), fluent.DebugName("reg.icon.disabled"))
	_ = disabledParent.SetEnabled(false)
	commit(t, win)
	_ = secondary
	_ = explicit
	_ = brand
	_ = disabled
	for _, name := range []string{"reg.icon.before", "reg.icon.secondary", "reg.icon.after"} {
		if got := textColorOf(t, win, name); got != p.Foreground1 {
			t.Errorf("%s inherit icon color = %+v, want parent Foreground1 %+v (sibling color must not leak)", name, got, p.Foreground1)
		}
	}
	if got := textColorOf(t, win, "reg.icon.explicit"); got != p.Foreground2 {
		t.Errorf("explicit parent inherit icon color = %+v, want %+v", got, p.Foreground2)
	}
	if got := textColorOf(t, win, "reg.icon.brand"); got != p.CompoundBrandForeground1 {
		t.Errorf("brand inherit icon color = %+v, want %+v", got, p.CompoundBrandForeground1)
	}
	if got := textColorOf(t, win, "reg.icon.disabled"); got != p.ForegroundDisabled {
		t.Errorf("disabled parent inherit icon color = %+v, want %+v", got, p.ForegroundDisabled)
	}

	// Dark palette inherits dark foreground roles as well.
	darkDesign := fluent.WinUIDesign(fluent.DarkPalette())
	darkDesign.Icons.Vectors = map[string]fluent.IconVector{}
	darkKit := fluent.New(fluent.WithDesign(darkDesign))
	darkApp := newTestApp(t, 400, 240)
	if err := darkApp.Use(darkKit); err != nil {
		t.Fatal(err)
	}
	darkWin := newTestWindow(t, darkApp, 400, 240)
	darkRoot := resetRoot(t, darkWin, darkKit.Palette().Background2)
	darkCol := darkKit.Column(darkRoot, fluent.Padding(12))
	darkParent := wenyi.NewRow(darkCol, wenyi.NewStyle().Display(wenyi.DisplayRow))
	_ = darkParent.SetTextStyle(wenyi.NewTextStyle().Color(darkKit.Palette().ForegroundInverted))
	darkKit.Text(darkParent, "Dark", fluent.TextColor(darkKit.Palette().Foreground2))
	darkIcon := darkKit.Icon(darkParent, fluent.IconAdd, fluent.IconRole(fluent.IconColorInherit), fluent.DebugName("reg.icon.dark"))
	_ = darkIcon
	commit(t, darkWin)
	if got := textColorOf(t, darkWin, "reg.icon.dark"); got != darkKit.Palette().ForegroundInverted {
		t.Errorf("dark inherit icon color = %+v, want %+v", got, darkKit.Palette().ForegroundInverted)
	}
}

func TestCustomVectorOnlyIconNameRendersVector(t *testing.T) {
	design := fluent.WinUIDesign(fluent.LightPalette())
	design.Icons.Vectors["acmelogo"] = fluent.IconVector{Paths: []fluent.IconVectorPath{{
		Points: []float32{4, 12, 10, 18, 20, 6}, StrokeWidth: 2,
	}}}
	design.Icons.Vectors["add"] = fluent.IconVector{Paths: []fluent.IconVectorPath{{
		Points: []float32{12, 4, 12, 20}, StrokeWidth: 2,
	}}}
	design.Icons.UseVectors = true
	kit := fluent.New(fluent.WithDesign(design))
	app := newTestApp(t, 420, 240)
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 420, 240)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	custom := kit.Icon(col, "acme-logo", fluent.DebugName("reg.icon.acme"))
	override := kit.Icon(col, fluent.IconAdd, fluent.DebugName("reg.icon.override"))
	unknown := kit.Icon(col, "totally-unknown", fluent.DebugName("reg.icon.unknown"))
	commit(t, win)
	snap, err := win.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	if n := snap.FindByDebugName("reg.icon.acme"); n == nil || n.Kind != "container" || len(n.Children) == 0 {
		t.Errorf("vector-only custom icon = %+v, want container with canvas", n)
	}
	if n := snap.FindByDebugName("reg.icon.override"); n == nil || n.Kind != "container" || len(n.Children) == 0 {
		t.Errorf("custom override of built-in icon = %+v, want container with canvas", n)
	}
	if n := snap.FindByDebugName("reg.icon.unknown"); n == nil || n.Kind != "text" || n.Text != "totally-unknown" {
		t.Errorf("unknown icon fallback = %+v, want literal text", n)
	}
	_ = custom
	_ = override
	_ = unknown
}

func TestBundledVector16pxRendering(t *testing.T) {
	design := fluent.WinUIDesign(fluent.LightPalette())
	design.Icons.UseVectors = true
	kit := fluent.New(fluent.WithDesign(design))
	app := newTestApp(t, 360, 220)
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 360, 220)
	root := resetRoot(t, win, kit.Palette().Background2)
	row := kit.Row(root, fluent.Padding(12), fluent.Gap(12), fluent.AlignItems(wenyi.AlignCenter))
	regular := kit.Icon(row, fluent.IconAdd, fluent.IconSize(16), fluent.DebugName("reg.icon.16.regular"))
	filled := kit.Icon(row, fluent.IconFavoriteStar, fluent.IconFilled(), fluent.IconSize(16), fluent.DebugName("reg.icon.16.filled"))
	commit(t, win)
	if r := layoutOf(t, regular); r.W != 16 || r.H != 16 {
		t.Errorf("16px regular vector layout = %+v, want 16x16", r)
	}
	if r := layoutOf(t, filled); r.W != 16 || r.H != 16 {
		t.Errorf("16px filled vector layout = %+v, want 16x16", r)
	}
	snap, err := win.TreeSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"reg.icon.16.regular", "reg.icon.16.filled"} {
		if n := snap.FindByDebugName(name); n == nil || n.Kind != "container" || len(n.Children) == 0 {
			t.Errorf("%s = %+v, want vector container with canvas", name, n)
		}
	}
}
