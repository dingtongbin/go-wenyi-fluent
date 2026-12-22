// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestTagA11yCheckedFlagClearsOnToggleOff(t *testing.T) {
	app := newTestApp(t, 560, 300)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 560, 300)
	root := resetRoot(t, win, kit.Palette().Background2)
	row := kit.Row(root, fluent.Padding(16), fluent.Gap(8), fluent.AlignItems(wenyi.AlignCenter))
	tag := kit.Tag(row, "Filter", fluent.TagToggle(), fluent.OnChange(func(bool) {}), fluent.DebugName("reg.a11y"))
	disabled := kit.Tag(row, "Locked", fluent.TagToggle(), fluent.Disabled(), fluent.DebugName("reg.a11y.disabled"))
	commit(t, win)
	check := func(label string, el *wenyi.Element, wantChecked, wantDisabled bool) {
		t.Helper()
		info, err := el.A11y()
		if err != nil {
			t.Fatalf("%s A11y: %v", label, err)
		}
		gotChecked := info.Flags&wenyi.A11yFlagChecked != 0
		gotDisabled := info.Flags&wenyi.A11yFlagDisabled != 0
		if gotChecked != wantChecked || gotDisabled != wantDisabled {
			t.Errorf("%s flags checked=%v disabled=%v, want %v/%v (info=%+v)",
				label, gotChecked, gotDisabled, wantChecked, wantDisabled, info)
		}
	}
	check("initial", tag, false, false)
	if err := tag.Focus(); err != nil {
		t.Fatalf("focus tag: %v", err)
	}
	commit(t, win)
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	check("after on", tag, true, false)
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	check("after off", tag, false, false)
	injectKey(t, win, 32, 0)
	commit(t, win)
	check("after on again", tag, true, false)
	check("disabled", disabled, false, true)
}
