// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestInputClearButtonVisibilityWithoutChangeCallback(t *testing.T) {
	app := newTestApp(t, 640, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 520)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	box := kit.TextBox(col, "", fluent.Width(240), fluent.ClearButton(), fluent.DebugName("reg.box"))
	area := kit.TextArea(col, "", fluent.Width(240), fluent.Height(80), fluent.ClearButton(), fluent.DebugName("reg.area"))
	search := kit.SearchBox(col, "", fluent.Width(240), fluent.DebugName("reg.search"))
	other := kit.Button(col, "Other")
	commit(t, win)
	if elementVisible(t, win, "reg.box.clear") || elementVisible(t, win, "reg.area.clear") || elementVisible(t, win, "reg.search.clear") {
		t.Fatal("clear button visible on empty fields")
	}
	for _, tc := range []struct {
		name string
		el   interface {
			Focus() error
			Text() string
			SetText(string) error
		}
	}{
		{"TextBox", box},
		{"TextArea", area},
		{"SearchBox", search},
	} {
		if err := tc.el.Focus(); err != nil {
			t.Fatalf("%s Focus: %v", tc.name, err)
		}
		commit(t, win)
		if err := win.InjectText("typed"); err != nil {
			t.Fatalf("%s InjectText: %v", tc.name, err)
		}
		commit(t, win)
		clearName := "reg.box.clear"
		switch tc.name {
		case "TextArea":
			clearName = "reg.area.clear"
		case "SearchBox":
			clearName = "reg.search.clear"
		}
		if !elementVisible(t, win, clearName) {
			t.Errorf("%s clear button not visible after typing without callback", tc.name)
		}
		clickElement(t, win, elementByDebugName(t, win, clearName))
		commit(t, win)
		if tc.el.Text() != "" {
			t.Errorf("%s text after clear = %q, want empty", tc.name, tc.el.Text())
		}
		if elementVisible(t, win, clearName) {
			t.Errorf("%s clear button still visible after clearing", tc.name)
		}
		// Programmatic SetText refreshes on the next focus/layout refresh.
		_ = other.Focus()
		commit(t, win)
		if err := tc.el.SetText("programmatic"); err != nil {
			t.Fatalf("%s SetText: %v", tc.name, err)
		}
		if err := tc.el.Focus(); err != nil {
			t.Fatalf("%s Focus after SetText: %v", tc.name, err)
		}
		commit(t, win)
		if !elementVisible(t, win, clearName) {
			t.Errorf("%s clear button not visible after programmatic SetText", tc.name)
		}
		_ = other.Focus()
		commit(t, win)
		if err := tc.el.SetText(""); err != nil {
			t.Fatalf("%s SetText empty: %v", tc.name, err)
		}
		if err := tc.el.Focus(); err != nil {
			t.Fatalf("%s Focus after SetText empty: %v", tc.name, err)
		}
		commit(t, win)
		if elementVisible(t, win, clearName) {
			t.Errorf("%s clear button visible after programmatic clear", tc.name)
		}
	}

	// Callback path still emits exactly once per clear and does not duplicate
	// on layout refresh.
	var values []string
	withCB := kit.TextBox(col, "seed", fluent.Width(240), fluent.ClearButton(),
		fluent.OnTextChange(func(v string) { values = append(values, v) }), fluent.DebugName("reg.cb"))
	commit(t, win)
	clickElement(t, win, elementByDebugName(t, win, "reg.cb.clear"))
	commit(t, win)
	if len(values) != 1 || values[0] != "" {
		t.Errorf("OnTextChange after clear = %v, want [\"\"]", values)
	}
	if withCB.Text() != "" {
		t.Errorf("callback TextBox text = %q, want empty", withCB.Text())
	}
}
