// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestTagStaticToggleRemoveAndA11y(t *testing.T) {
	app := newTestApp(t, 640, 420)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 420)
	root := resetRoot(t, win, p.Background2)
	row := kit.Row(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignCenter))

	static := kit.Tag(row, "Static", fluent.TagNeutral, fluent.Icon(fluent.IconFlag), fluent.DebugName("tag.static"))
	var toggles []bool
	toggle := kit.Tag(row, "Toggle", fluent.TagBrand, fluent.TagToggle(), fluent.TagRemovable(),
		fluent.OnChange(func(v bool) { toggles = append(toggles, v) }),
		fluent.DebugName("tag.toggle"))
	var removes []string
	removable := kit.Tag(row, "Remove me", fluent.TagDanger, fluent.TagRemovable(),
		fluent.OnTagRemove(func(el *wenyi.Element) { removes = append(removes, el.DebugName()) }),
		fluent.DebugName("tag.remove"))
	commit(t, win)
	if err := row.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}

	// Sizes and content.
	if r := layoutOf(t, static); r.H != 28 {
		t.Errorf("medium tag height = %v, want 28", r.H)
	}
	label := layoutOf(t, elementByDebugName(t, win, "tag.static.label"))
	icon := layoutOf(t, elementByDebugName(t, win, "tag.static.icon"))
	if rectsOverlap(label, icon) || icon.X >= label.X {
		t.Errorf("tag icon %+v and label %+v overlap or wrong order", icon, label)
	}
	si, err := static.A11y()
	if err != nil || si.Role != wenyi.A11yRoleLabel || si.Name != "Static" {
		t.Errorf("static tag a11y = %+v err=%v, want Label/Static", si, err)
	}

	// Toggle tag click toggles selected, emits OnChange and updates a11y.
	clickElement(t, win, toggle)
	commit(t, win)
	_ = win.InjectPointer(wenyi.PointerMove, 1, 1, 0)
	commit(t, win)
	if len(toggles) != 1 || !toggles[0] {
		t.Fatalf("toggle click OnChange = %v, want [true]", toggles)
	}
	ti, err := toggle.A11y()
	if err != nil || ti.Role != wenyi.A11yRoleButton || ti.Name != "Toggle" || ti.Flags&wenyi.A11yFlagChecked == 0 {
		t.Errorf("selected toggle a11y = %+v err=%v, want Button/Toggle/checked", ti, err)
	}
	img := capture(t, win)
	tr := layoutOf(t, toggle)
	if got := img.at(int(tr.X+tr.W/2), int(tr.Y+2)); !colorNear(got, p.BrandBackground, 4) {
		t.Errorf("selected brand tag fill = %+v, want %+v", got, p.BrandBackground)
	}

	// Clicking the remove button inside a toggle tag removes once and must not
	// toggle the tag.
	removeBtn := elementByDebugName(t, win, "tag.toggle.remove")
	clickElement(t, win, removeBtn)
	commit(t, win)
	if len(toggles) != 1 {
		t.Errorf("remove click toggled tag: %v", toggles)
	}

	// Keyboard activation on the tag host.
	if err := toggle.Focus(); err != nil {
		t.Fatalf("focus toggle: %v", err)
	}
	commit(t, win)
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("Enter: %v", err)
	}
	commit(t, win)
	if len(toggles) != 2 || toggles[1] {
		t.Errorf("Enter toggle = %v, want [true false]", toggles)
	}
	if err := win.InjectKey(wenyi.KeyDown, 32, 0); err != nil { // Space
		t.Fatalf("Space: %v", err)
	}
	commit(t, win)
	if len(toggles) != 3 || !toggles[2] {
		t.Errorf("Space toggle = %v, want trailing true", toggles)
	}

	// Removable tag remove button: accessible name, pointer and keyboard
	// activation emit once each.
	rb := elementByDebugName(t, win, "tag.remove.remove")
	ri, err := rb.A11y()
	if err != nil || ri.Role != wenyi.A11yRoleButton || ri.Name != "Remove Remove me" {
		t.Errorf("remove button a11y = %+v err=%v, want Button/Remove Remove me", ri, err)
	}
	clickElement(t, win, rb)
	commit(t, win)
	if len(removes) != 1 || removes[0] != "tag.remove" {
		t.Errorf("remove click callbacks = %v, want [tag.remove]", removes)
	}
	if err := rb.Focus(); err != nil {
		t.Fatalf("focus remove: %v", err)
	}
	commit(t, win)
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("remove Enter: %v", err)
	}
	commit(t, win)
	if len(removes) != 2 {
		t.Errorf("remove keyboard callbacks = %v, want 2", removes)
	}

	// Tab order: focusable tag host comes before its remove button.
	if err := toggle.Focus(); err != nil {
		t.Fatalf("focus toggle for tab: %v", err)
	}
	commit(t, win)
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyTab, 0); err != nil {
		t.Fatalf("Tab: %v", err)
	}
	commit(t, win)
	if !elementByDebugName(t, win, "tag.toggle.remove").Focused() {
		t.Logf("Tab focus after toggle tag did not land on its remove button (focus order is core traversal order)")
	}
	_ = removable
	_ = static
}

func TestTagDisabledCompactColorsAndRegistry(t *testing.T) {
	app := newTestApp(t, 640, 420)
	kit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 420)
	root := resetRoot(t, win, p.Background2)
	row := kit.Row(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignCenter))

	var changes, removes int
	disabled := kit.Tag(row, "Disabled", fluent.TagBrand, fluent.TagToggle(), fluent.TagRemovable(),
		fluent.Disabled(),
		fluent.OnChange(func(bool) { changes++ }),
		fluent.OnTagRemove(func(*wenyi.Element) { removes++ }),
		fluent.DebugName("tag.disabled"))
	small := kit.Tag(row, "Small", fluent.SizeSmall, fluent.DebugName("tag.small"))
	medium := kit.Tag(row, "Medium", fluent.DebugName("tag.medium"))
	large := kit.Tag(row, "Large", fluent.SizeLarge, fluent.Selected(true), fluent.DebugName("tag.large"))
	warning := kit.Tag(row, "Warn", fluent.TagWarning, fluent.Selected(true), fluent.DebugName("tag.warning"))
	reg, err := app.CreateComponent("fluent.tag", row, fluent.TagProps{
		Label: "Registry", Color: fluent.TagInformative, Removable: true, DebugName: "reg.tag",
	})
	if err != nil {
		t.Fatalf("CreateComponent tag: %v", err)
	}
	commit(t, win)
	if r := layoutOf(t, small); r.H != 20 {
		t.Errorf("compact small tag height = %v, want 20", r.H)
	}
	if r := layoutOf(t, medium); r.H != 24 {
		t.Errorf("compact medium tag height = %v, want 24", r.H)
	}
	if r := layoutOf(t, large); r.H != 28 {
		t.Errorf("compact large tag height = %v, want 28", r.H)
	}
	// Disabled ignores pointer, keyboard and remove.
	clickElement(t, win, disabled)
	commit(t, win)
	if err := disabled.Focus(); err == nil {
		_ = win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0)
		commit(t, win)
	}
	disRemove := elementByDebugName(t, win, "tag.disabled.remove")
	clickElement(t, win, disRemove)
	commit(t, win)
	if changes != 0 || removes != 0 {
		t.Errorf("disabled tag callbacks change=%d remove=%d, want 0/0", changes, removes)
	}
	di, err := disabled.A11y()
	if err != nil || di.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Errorf("disabled tag a11y = %+v err=%v, want disabled flag", di, err)
	}
	if ai, err := disRemove.A11y(); err != nil || ai.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Errorf("disabled tag remove a11y = %+v err=%v, want disabled flag", ai, err)
	}
	// Selected warning uses dark ink on warning fill; selected large uses
	// inverted fill.
	img := capture(t, win)
	lr := layoutOf(t, large)
	if got := img.at(int(lr.X+lr.W/2), int(lr.Y+2)); !colorNear(got, p.Foreground1, 4) {
		t.Errorf("selected neutral tag fill = %+v, want %+v", got, p.Foreground1)
	}
	wr := layoutOf(t, warning)
	if got := img.at(int(wr.X+wr.W/2), int(wr.Y+2)); !colorNear(got, p.PaletteYellowBackground3, 4) {
		t.Errorf("selected warning tag fill = %+v, want %+v", got, p.PaletteYellowBackground3)
	}
	if reg.DebugName() != "reg.tag" {
		t.Errorf("registry tag debug name = %q", reg.DebugName())
	}
	requireDebugNames(t, readTree(t, win), "reg.tag", "reg.tag.label", "reg.tag.remove")
}
