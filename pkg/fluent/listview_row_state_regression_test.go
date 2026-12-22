// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestListViewOptsIntoRowStateStyles(t *testing.T) {
	app := newTestApp(t, 560, 360)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 560, 360)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	list := kit.ListView(col, fluent.Items("One", "Two", "Three"), fluent.Width(240), fluent.Height(120),
		fluent.SelectItem(1), fluent.DebugName("reg.list"))
	commit(t, win)
	if !list.RowStateStyles() {
		t.Fatal("ListView did not opt into WY_PROP_ROW_STATE_STYLES")
	}
}
