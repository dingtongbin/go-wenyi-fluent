// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestTagRemoveKeyboardDoesNotActivateHost(t *testing.T) {
	app := newTestApp(t, 640, 360)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 640, 360)
	root := resetRoot(t, win, kit.Palette().Background2)
	row := kit.Row(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignCenter))

	var toggles []bool
	var clicks, removes int
	tag := kit.Tag(row, "Deploy", fluent.TagBrand, fluent.TagToggle(), fluent.TagRemovable(),
		fluent.OnChange(func(v bool) { toggles = append(toggles, v) }),
		fluent.OnClick(func(*wenyi.Element) { clicks++ }),
		fluent.OnTagRemove(func(*wenyi.Element) { removes++ }),
		fluent.DebugName("reg.tag"))
	commit(t, win)
	removeBtn := elementByDebugName(t, win, "reg.tag.remove")
	if err := removeBtn.Focus(); err != nil {
		t.Fatalf("focus remove: %v", err)
	}
	commit(t, win)
	for _, key := range []int32{wenyi.KeyEnter, 32} {
		injectKey(t, win, key, 0)
		commit(t, win)
	}
	if removes != 2 {
		t.Errorf("remove keyboard count = %d, want 2", removes)
	}
	if len(toggles) != 0 || clicks != 0 {
		t.Errorf("remove keyboard toggled/activated host: toggles=%v clicks=%d", toggles, clicks)
	}
	// The Tag itself still toggles with Enter and Space.
	if err := tag.Focus(); err != nil {
		t.Fatalf("focus tag: %v", err)
	}
	commit(t, win)
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	injectKey(t, win, 32, 0)
	commit(t, win)
	if len(toggles) != 2 || !toggles[0] || toggles[1] || clicks != 2 {
		t.Errorf("tag keyboard toggles=%v clicks=%d, want [true false]/2", toggles, clicks)
	}
}
