// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func navigationViewTestGroups() []fluent.NavigationViewGroup {
	return []fluent.NavigationViewGroup{
		{
			Title: "Main",
			Items: []fluent.NavigationViewItem{
				{ID: "home", Label: "Home", Icon: fluent.IconHome},
				{ID: "library", Label: "Library", A11yName: "Library section", Icon: fluent.IconFolder},
				{ID: "disabled", Label: "Disabled", Icon: fluent.IconDelete, Disabled: true},
				{ID: "settings", Label: "Settings", Icon: fluent.IconSettings},
			},
		},
		{
			Title: "Account",
			Items: []fluent.NavigationViewItem{
				{ID: "account", Label: "Account", Icon: fluent.IconPerson},
				{ID: "signout", Label: "Sign out", Icon: fluent.IconLock},
			},
		},
	}
}

func TestNavigationViewSelectionGroupsIconsKeyboardA11y(t *testing.T) {
	app := newTestApp(t, 900, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 900, 600)
	root := resetRoot(t, win, p.Background2)

	var selections []int
	var expandedChanges []bool
	var ctrl *fluent.NavigationViewController
	nv := kit.NavigationView(root,
		fluent.NavigationViewGroups(navigationViewTestGroups()...),
		fluent.NavigationViewTitle("Contoso"),
		fluent.NavigationViewLabel("Main navigation"),
		fluent.NavigationViewHeader(func(actions *wenyi.Element) {
			kit.Button(actions, "Add", fluent.DebugName("nv.header.add"))
		}),
		fluent.NavigationViewFooter(func(footer *wenyi.Element) {
			kit.Button(footer, "Settings", fluent.DebugName("nv.footer.settings"))
		}),
		fluent.NavigationViewContent(func(content *wenyi.Element) {
			kit.Text(content, "Page content", fluent.DebugName("nv.content.text"))
		}),
		fluent.NavigationViewOnSelect(func(index int) { selections = append(selections, index) }),
		fluent.NavigationViewOnExpandedChange(func(expanded bool) { expandedChanges = append(expandedChanges, expanded) }),
		fluent.NavigationViewControl(func(c *fluent.NavigationViewController) { ctrl = c }),
		fluent.DebugName("nv.main"),
	)
	if ctrl == nil {
		t.Fatal("NavigationViewControl did not receive a controller")
	}
	if got := nv.DebugName(); got != "nv.main" {
		t.Fatalf("NavigationView DebugName = %q, want nv.main", got)
	}
	if ctrl.ItemCount() != 6 || ctrl.SelectedIndex() != 0 || !ctrl.Expanded() {
		t.Fatalf("initial controller state count=%d selected=%d expanded=%v", ctrl.ItemCount(), ctrl.SelectedIndex(), ctrl.Expanded())
	}
	commit(t, win)

	if got := layoutOf(t, nv); got.W != 900 || got.H != 600 {
		t.Fatalf("NavigationView layout = %+v, want 900x600", got)
	}
	pane := elementByDebugName(t, win, "nv.main.pane")
	paneRect := layoutOf(t, pane)
	if paneRect.W != 280 || paneRect.H != 600 || paneRect.X != 0 {
		t.Fatalf("expanded pane rect = %+v, want width 280 height 600 at x=0", paneRect)
	}
	content := elementByDebugName(t, win, "nv.main.content")
	contentRect := layoutOf(t, content)
	if contentRect.W != 620 || contentRect.H != 600 || contentRect.X != 280 {
		t.Fatalf("content rect = %+v, want width 620 height 600 at x=280", contentRect)
	}
	if info, _ := nv.A11y(); info.Role != wenyi.A11yRoleGroup || info.Name != "Main navigation" {
		t.Fatalf("root a11y = %+v, want Group/Main navigation", info)
	}
	if info, _ := elementByDebugName(t, win, "nv.main.pane.items").A11y(); info.Role != wenyi.A11yRoleList || info.Name != "Contoso" {
		t.Fatalf("items a11y = %+v, want List/Contoso", info)
	}
	for _, name := range []string{
		"nv.main.pane.header", "nv.main.pane.toggle", "nv.main.pane.toggle.open",
		"nv.main.pane.toggle.close", "nv.main.pane.title", "nv.main.pane.header-actions",
		"nv.main.pane.scroll", "nv.main.pane.items", "nv.main.group[0].title",
		"nv.main.group[0].title.label", "nv.main.group[1].title", "nv.main.pane.footer",
		"nv.main.item[0]", "nv.main.item[0].content", "nv.main.item[0].icon",
		"nv.main.item[0].label", "nv.main.item[0].indicator", "nv.main.item[5]",
		"nv.content.text", "nv.header.add", "nv.footer.settings",
	} {
		if !hasDebugName(t, win, name) {
			t.Errorf("missing debug name %q", name)
		}
	}
	if !debugVisibleByName(t, win, "nv.main.item[0].indicator") || debugVisibleByName(t, win, "nv.main.item[1].indicator") {
		t.Fatal("initial selection indicator visibility wrong")
	}
	if got := styleColor(debugNodeByName(t, win, "nv.main.item[0].indicator"), "background"); got != p.BrandBackground {
		t.Fatalf("selection indicator background = %+v, want brand %+v", got, p.BrandBackground)
	}
	if got := styleColor(debugNodeByName(t, win, "nv.main.item[0]"), "background"); got != p.SubtleBackgroundSelected {
		t.Fatalf("selected row background = %+v, want %+v", got, p.SubtleBackgroundSelected)
	}
	if got := layoutOf(t, elementByDebugName(t, win, "nv.main.item[0]")).H; got != 36 {
		t.Fatalf("comfortable item height = %v, want 36", got)
	}
	item0 := elementByDebugName(t, win, "nv.main.item[0]")
	item1 := elementByDebugName(t, win, "nv.main.item[1]")
	item2 := elementByDebugName(t, win, "nv.main.item[2]")
	item3 := elementByDebugName(t, win, "nv.main.item[3]")
	item4 := elementByDebugName(t, win, "nv.main.item[4]")
	item5 := elementByDebugName(t, win, "nv.main.item[5]")
	if info, _ := item0.A11y(); info.Role != wenyi.A11yRoleListItem || info.Name != "Home" ||
		info.Flags&wenyi.A11yFlagSelected == 0 || info.ValueNow != 1 {
		t.Fatalf("selected item a11y = %+v, want ListItem Home Selected/1", info)
	}
	if info, _ := item1.A11y(); info.Role != wenyi.A11yRoleListItem || info.Name != "Library section" ||
		info.Flags&wenyi.A11yFlagSelected != 0 || info.ValueNow != 0 {
		t.Fatalf("unselected item a11y = %+v, want ListItem Library section unselected/0", info)
	}
	if info, _ := item2.A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 || item2.Enabled() {
		t.Fatalf("disabled item a11y = %+v enabled=%v, want Disabled", info, item2.Enabled())
	}
	if !item0.Focusable() || item1.Focusable() || item2.Focusable() || item3.Focusable() || item4.Focusable() || item5.Focusable() {
		t.Fatalf("initial roving focusable = %v %v %v %v %v %v, want only selected item 0",
			item0.Focusable(), item1.Focusable(), item2.Focusable(), item3.Focusable(), item4.Focusable(), item5.Focusable())
	}
	if !elementByDebugName(t, win, "nv.main.pane.toggle").Focusable() {
		t.Fatal("pane toggle is not focusable")
	}

	// Pointer selection on an enabled item updates indicator, a11y and roving
	// focus. Disabled items ignore activation.
	pointerClick(t, win, layoutOf(t, item1))
	commit(t, win)
	if ctrl.SelectedIndex() != 1 || len(selections) != 1 || selections[0] != 1 {
		t.Fatalf("after click Library selected=%d selections=%v, want 1/[1]", ctrl.SelectedIndex(), selections)
	}
	if debugVisibleByName(t, win, "nv.main.item[0].indicator") || !debugVisibleByName(t, win, "nv.main.item[1].indicator") {
		t.Fatal("selection indicator did not move to item 1")
	}
	if info, _ := item1.A11y(); info.Flags&wenyi.A11yFlagSelected == 0 || info.ValueNow != 1 {
		t.Fatalf("Library a11y after selection = %+v, want Selected/1", info)
	}
	if info, _ := item0.A11y(); info.Flags&wenyi.A11yFlagSelected != 0 || info.ValueNow != 0 {
		t.Fatalf("Home a11y after deselection = %+v, want unselected/0", info)
	}
	if !item1.Focusable() || item0.Focusable() {
		t.Fatal("roving focusable did not move to item 1")
	}
	pointerClick(t, win, layoutOf(t, item2))
	commit(t, win)
	if ctrl.SelectedIndex() != 1 || len(selections) != 1 {
		t.Fatalf("disabled click changed selection: selected=%d selections=%v", ctrl.SelectedIndex(), selections)
	}

	// Down skips the disabled item and selects the next enabled row; Up, Home
	// and End move selection and focus with a single roving Tab stop.
	if err := item1.Focus(); err != nil {
		t.Fatalf("item1.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 40, 0) // Down -> Settings (skips disabled item 2)
	commit(t, win)
	if ctrl.SelectedIndex() != 3 || !item3.Focused() || !item3.Focusable() || item1.Focusable() {
		t.Fatalf("Down selection=%d item3 focused=%v focusable=%v item1 focusable=%v",
			ctrl.SelectedIndex(), item3.Focused(), item3.Focusable(), item1.Focusable())
	}
	if len(selections) != 2 || selections[1] != 3 {
		t.Fatalf("selections after Down = %v, want [1 3]", selections)
	}
	injectKey(t, win, 36, 0) // Home -> item 0
	commit(t, win)
	if ctrl.SelectedIndex() != 0 || !item0.Focused() {
		t.Fatalf("Home selected=%d focused0=%v", ctrl.SelectedIndex(), item0.Focused())
	}
	injectKey(t, win, 35, 0) // End -> item 5
	commit(t, win)
	if ctrl.SelectedIndex() != 5 || !item5.Focused() {
		t.Fatalf("End selected=%d focused5=%v", ctrl.SelectedIndex(), item5.Focused())
	}
	injectKey(t, win, 38, 0) // Up -> item 4
	commit(t, win)
	if ctrl.SelectedIndex() != 4 || !item4.Focused() {
		t.Fatalf("Up selected=%d focused4=%v", ctrl.SelectedIndex(), item4.Focused())
	}
	injectKey(t, win, 38, 0) // Up -> item 3
	commit(t, win)
	if ctrl.SelectedIndex() != 3 || !item3.Focused() {
		t.Fatalf("second Up selected=%d focused3=%v", ctrl.SelectedIndex(), item3.Focused())
	}
	if len(selections) != 6 || selections[0] != 1 || selections[1] != 3 ||
		selections[2] != 0 || selections[3] != 5 || selections[4] != 4 || selections[5] != 3 {
		t.Fatalf("selection callback sequence = %v, want [1 3 0 5 4 3]", selections)
	}

	// Programmatic SetSelected does not invoke OnSelect and ignores disabled or
	// invalid indices.
	ctrl.SetSelected(1)
	commit(t, win)
	if ctrl.SelectedIndex() != 1 || len(selections) != 6 {
		t.Fatalf("SetSelected(1) selected=%d callbacks=%v", ctrl.SelectedIndex(), selections)
	}
	ctrl.SetSelected(2)
	ctrl.SetSelected(99)
	ctrl.SetSelected(-1)
	if ctrl.SelectedIndex() != -1 {
		t.Fatalf("SetSelected(-1) selected=%d, want -1", ctrl.SelectedIndex())
	}
	if len(selections) != 6 {
		t.Fatalf("SetSelected invoked OnSelect: %v", selections)
	}
	ctrl.SetSelected(0)
	commit(t, win)

	// Pane collapse/expand: title, group headers, header actions and item
	// labels hide (no clipped labels), pane shrinks to icon-only width and the
	// content region grows; footer actions stay visible.
	toggle := elementByDebugName(t, win, "nv.main.pane.toggle")
	pointerClick(t, win, layoutOf(t, toggle))
	commit(t, win)
	if ctrl.Expanded() || len(expandedChanges) != 1 || expandedChanges[0] != false {
		t.Fatalf("collapse expanded=%v changes=%v", ctrl.Expanded(), expandedChanges)
	}
	if got := layoutOf(t, pane).W; got != 48 {
		t.Fatalf("collapsed pane width = %v, want 48", got)
	}
	if got := layoutOf(t, content).W; got != 852 {
		t.Fatalf("collapsed content width = %v, want 852", got)
	}
	for _, name := range []string{"nv.main.pane.title", "nv.main.pane.header-actions", "nv.main.group[0].title", "nv.main.item[0].label"} {
		if debugVisibleByName(t, win, name) {
			t.Errorf("%s is still visible in compact mode", name)
		}
	}
	for _, name := range []string{"nv.main.item[0].icon", "nv.main.pane.footer", "nv.footer.settings"} {
		if !debugVisibleByName(t, win, name) {
			t.Errorf("%s hidden in compact mode", name)
		}
	}
	if info, _ := toggle.A11y(); info.Role != wenyi.A11yRoleButton || info.Name != "Expand navigation pane" ||
		info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Fatalf("collapsed toggle a11y = %+v, want Expand navigation pane without Expanded", info)
	}
	if !debugVisibleByName(t, win, "nv.main.pane.toggle.open") || debugVisibleByName(t, win, "nv.main.pane.toggle.close") {
		t.Fatal("collapsed toggle icons wrong")
	}
	if info, _ := item0.A11y(); info.Name != "Home" || info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Fatalf("compact item a11y = %+v, want Home Selected", info)
	}
	if !debugVisibleByName(t, win, "nv.main.item[0].indicator") {
		t.Fatal("compact mode lost selection indicator")
	}
	pointerClick(t, win, layoutOf(t, toggle))
	commit(t, win)
	if !ctrl.Expanded() || len(expandedChanges) != 2 || expandedChanges[1] != true {
		t.Fatalf("expand expanded=%v changes=%v", ctrl.Expanded(), expandedChanges)
	}
	if got := layoutOf(t, pane).W; got != 280 {
		t.Fatalf("re-expanded pane width = %v, want 280", got)
	}
	if !debugVisibleByName(t, win, "nv.main.pane.title") || !debugVisibleByName(t, win, "nv.main.item[0].label") {
		t.Fatal("labels not restored after expand")
	}
	if info, _ := toggle.A11y(); info.Flags&wenyi.A11yFlagExpanded == 0 {
		t.Fatalf("expanded toggle a11y = %+v, want Expanded", info)
	}
	if !debugVisibleByName(t, win, "nv.main.pane.toggle.close") {
		t.Fatal("expanded toggle close icon not visible")
	}
	ctrl.Toggle()
	commit(t, win)
	if ctrl.Expanded() || len(expandedChanges) != 3 || expandedChanges[2] != false {
		t.Fatalf("controller Toggle expanded=%v changes=%v", ctrl.Expanded(), expandedChanges)
	}
	ctrl.SetExpanded(true)
	commit(t, win)
	if !ctrl.Expanded() || len(expandedChanges) != 4 || expandedChanges[3] != true {
		t.Fatalf("controller SetExpanded expanded=%v changes=%v", ctrl.Expanded(), expandedChanges)
	}
}

func TestNavigationViewAdaptiveCollapseResizeAndCompactDensity(t *testing.T) {
	t.Run("adaptive", func(t *testing.T) {
		app := newTestApp(t, 480, 600)
		kit := fluent.New()
		if err := app.Use(kit); err != nil {
			t.Fatal(err)
		}
		p := kit.Palette()
		win := newTestWindow(t, app, 480, 600)
		root := resetRoot(t, win, p.Background2)
		var changes []bool
		var ctrl *fluent.NavigationViewController
		kit.NavigationView(root,
			fluent.NavigationViewGroups(navigationViewTestGroups()...),
			fluent.NavigationViewTitle("Narrow"),
			fluent.NavigationViewOnExpandedChange(func(v bool) { changes = append(changes, v) }),
			fluent.NavigationViewControl(func(c *fluent.NavigationViewController) { ctrl = c }),
			fluent.DebugName("nv.adapt"),
		)
		if ctrl == nil {
			t.Fatal("controller missing")
		}
		if ctrl.Expanded() {
			t.Fatal("adaptive NavigationView did not start collapsed below the 640px breakpoint")
		}
		commit(t, win)
		pane := elementByDebugName(t, win, "nv.adapt.pane")
		content := elementByDebugName(t, win, "nv.adapt.content")
		if got := layoutOf(t, pane).W; got != 48 {
			t.Fatalf("narrow adaptive pane width = %v, want 48", got)
		}
		if got := layoutOf(t, content).W; got != 432 {
			t.Fatalf("narrow adaptive content width = %v, want 432", got)
		}
		if debugVisibleByName(t, win, "nv.adapt.item[0].label") || debugVisibleByName(t, win, "nv.adapt.pane.title") {
			t.Fatal("narrow adaptive pane shows labels/title in compact mode")
		}

		// Resize wide and Refresh: restores expanded pane and labels.
		if err := app.Resize(900, 600, 900, 600, 1); err != nil {
			t.Fatalf("Resize wide: %v", err)
		}
		commit(t, win)
		ctrl.Refresh()
		commit(t, win)
		if !ctrl.Expanded() || layoutOf(t, pane).W != 280 || layoutOf(t, content).W != 620 {
			t.Fatalf("wide Refresh expanded=%v paneW=%v contentW=%v", ctrl.Expanded(), layoutOf(t, pane).W, layoutOf(t, content).W)
		}
		if !debugVisibleByName(t, win, "nv.adapt.item[0].label") || !debugVisibleByName(t, win, "nv.adapt.pane.title") {
			t.Fatal("wide Refresh did not restore labels/title")
		}
		if len(changes) != 1 || changes[0] != true {
			t.Fatalf("wide adaptive callback = %v, want [true]", changes)
		}

		// Resize narrow and Refresh: auto-collapses again.
		if err := app.Resize(500, 600, 500, 600, 1); err != nil {
			t.Fatalf("Resize narrow: %v", err)
		}
		commit(t, win)
		ctrl.Refresh()
		commit(t, win)
		if ctrl.Expanded() || layoutOf(t, pane).W != 48 || layoutOf(t, content).W != 452 {
			t.Fatalf("narrow Refresh expanded=%v paneW=%v contentW=%v", ctrl.Expanded(), layoutOf(t, pane).W, layoutOf(t, content).W)
		}
		if len(changes) != 2 || changes[1] != false {
			t.Fatalf("narrow adaptive callback = %v, want [true false]", changes)
		}

		// Explicit SetExpanded(true) overrides adaptive collapse; expanded pane
		// width is clamped to the viewport if it is narrower than the pane.
		ctrl.SetExpanded(true)
		commit(t, win)
		if !ctrl.Expanded() || layoutOf(t, pane).W != 280 {
			t.Fatalf("manual expand expanded=%v paneW=%v, want true/280", ctrl.Expanded(), layoutOf(t, pane).W)
		}
		if err := app.Resize(240, 400, 240, 400, 1); err != nil {
			t.Fatalf("Resize tiny: %v", err)
		}
		commit(t, win)
		ctrl.Refresh()
		commit(t, win)
		if !ctrl.Expanded() || layoutOf(t, pane).W != 240 {
			t.Fatalf("tiny manual expand expanded=%v paneW=%v, want true/240", ctrl.Expanded(), layoutOf(t, pane).W)
		}
	})

	t.Run("adaptive-disabled", func(t *testing.T) {
		app := newTestApp(t, 480, 600)
		kit := fluent.New()
		if err := app.Use(kit); err != nil {
			t.Fatal(err)
		}
		p := kit.Palette()
		win := newTestWindow(t, app, 480, 600)
		root := resetRoot(t, win, p.Background2)
		var ctrl *fluent.NavigationViewController
		kit.NavigationView(root,
			fluent.NavigationViewItems(fluent.NavigationViewItem{Label: "Home", Icon: fluent.IconHome}),
			fluent.NavigationViewAdaptive(false),
			fluent.NavigationViewControl(func(c *fluent.NavigationViewController) { ctrl = c }),
			fluent.DebugName("nv.fixed"),
		)
		commit(t, win)
		if ctrl == nil || !ctrl.Expanded() || layoutOf(t, elementByDebugName(t, win, "nv.fixed.pane")).W != 280 {
			t.Fatalf("adaptive-disabled pane should stay expanded at 480px")
		}
		if err := app.Resize(200, 400, 200, 400, 1); err != nil {
			t.Fatalf("Resize: %v", err)
		}
		commit(t, win)
		ctrl.Refresh()
		commit(t, win)
		if layoutOf(t, elementByDebugName(t, win, "nv.fixed.pane")).W != 200 {
			t.Fatalf("adaptive-disabled pane width not clamped to viewport: %v", layoutOf(t, elementByDebugName(t, win, "nv.fixed.pane")).W)
		}
	})

	t.Run("compact-density", func(t *testing.T) {
		app := newTestApp(t, 800, 600)
		kit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
		if err := app.Use(kit); err != nil {
			t.Fatal(err)
		}
		p := kit.Palette()
		win := newTestWindow(t, app, 800, 600)
		root := resetRoot(t, win, p.Background2)
		var ctrl *fluent.NavigationViewController
		kit.NavigationView(root,
			fluent.NavigationViewItems(
				fluent.NavigationViewItem{Label: "Home", Icon: fluent.IconHome},
				fluent.NavigationViewItem{Label: "Settings", Icon: fluent.IconSettings},
			),
			fluent.NavigationViewTitle("Compact"),
			fluent.NavigationViewControl(func(c *fluent.NavigationViewController) { ctrl = c }),
			fluent.DebugName("nv.compact"),
		)
		commit(t, win)
		pane := elementByDebugName(t, win, "nv.compact.pane")
		item := elementByDebugName(t, win, "nv.compact.item[0]")
		if got := layoutOf(t, pane).W; got != 240 {
			t.Fatalf("compact expanded pane width = %v, want 240", got)
		}
		if got := layoutOf(t, item).H; got != 28 {
			t.Fatalf("compact item height = %v, want 28", got)
		}
		ctrl.SetExpanded(false)
		commit(t, win)
		if got := layoutOf(t, pane).W; got != 40 {
			t.Fatalf("compact collapsed pane width = %v, want 40", got)
		}
		if got := layoutOf(t, elementByDebugName(t, win, "nv.compact.content")).W; got != 760 {
			t.Fatalf("compact collapsed content width = %v, want 760", got)
		}
		comfortable := fluent.WinUIMetrics().NavigationView
		compact := fluent.CompactMetrics().NavigationView
		if compact.PaneWidth >= comfortable.PaneWidth || compact.CompactWidth >= comfortable.CompactWidth ||
			compact.ItemHeight >= comfortable.ItemHeight || compact.HeaderHeight >= comfortable.HeaderHeight ||
			compact.ToggleSize >= comfortable.ToggleSize {
			t.Fatalf("compact NavigationView metrics are not smaller: compact=%+v comfortable=%+v", compact, comfortable)
		}
	})
}

func TestNavigationViewScrollAndRegistry(t *testing.T) {
	app := newTestApp(t, 800, 320)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 800, 320)
	root := resetRoot(t, win, p.Background2)
	items := make([]fluent.NavigationViewItem, 0, 24)
	for i := 0; i < 24; i++ {
		items = append(items, fluent.NavigationViewItem{
			Label: fmt.Sprintf("Destination %02d", i+1),
			Icon:  fluent.IconHome,
		})
	}
	nv := kit.NavigationView(root,
		fluent.NavigationViewItems(items...),
		fluent.NavigationViewFooter(func(footer *wenyi.Element) {
			kit.Button(footer, "Footer", fluent.DebugName("nv.scroll.footer.btn"))
		}),
		fluent.DebugName("nv.scroll"),
	)
	commit(t, win)
	if nv.Err() != nil {
		t.Fatalf("NavigationView error: %v", nv.Err())
	}
	scroll := elementByDebugName(t, win, "nv.scroll.pane.scroll")
	if scroll.MaxOffset() <= 0 {
		t.Fatalf("pane scroll MaxOffset = %v, want scrollable item list", scroll.MaxOffset())
	}
	footerBefore := layoutOf(t, elementByDebugName(t, win, "nv.scroll.pane.footer"))
	if err := scroll.ScrollBy(120); err != nil {
		t.Fatalf("ScrollBy: %v", err)
	}
	commit(t, win)
	if scroll.Offset() <= 0 {
		t.Fatalf("pane scroll offset = %v after ScrollBy", scroll.Offset())
	}
	footerAfter := layoutOf(t, elementByDebugName(t, win, "nv.scroll.pane.footer"))
	if footerBefore != footerAfter {
		t.Fatalf("footer moved during item scrolling: before=%+v after=%+v", footerBefore, footerAfter)
	}
	if footerAfter.Y+footerAfter.H != 320 {
		t.Fatalf("footer bottom = %v, want pinned at viewport bottom 320", footerAfter.Y+footerAfter.H)
	}
	// Last item exists beyond the initial viewport and becomes reachable by
	// scrolling; its a11y name remains intact.
	last := elementByDebugName(t, win, "nv.scroll.item[23]")
	if info, _ := last.A11y(); info.Name != "Destination 24" {
		t.Fatalf("last item a11y = %+v, want Destination 24", info)
	}
	if err := scroll.ScrollBy(2000); err != nil {
		t.Fatalf("ScrollBy large: %v", err)
	}
	commit(t, win)
	if scroll.Offset() <= 120 {
		t.Fatalf("scroll offset did not advance to end: %v", scroll.Offset())
	}

	// Registry creation supports value/pointer/nil options and deterministic
	// debug names with explicit override scoping.
	reg, err := app.CreateComponent("fluent.navigationview", root, fluent.NavigationViewProps{
		Groups:    navigationViewTestGroups(),
		Title:     "Registry nav",
		DebugName: "registry.nav",
	})
	if err != nil {
		t.Fatalf("CreateComponent navigationview: %v", err)
	}
	if got := reg.DebugName(); got != "registry.nav" {
		t.Fatalf("registry NavigationView DebugName = %q", got)
	}
	regPtr, err := app.CreateComponent("fluent.navigationview", root, &fluent.NavigationViewProps{
		Items: []fluent.NavigationViewItem{{Label: "One", Icon: fluent.IconHome}},
	})
	if err != nil {
		t.Fatalf("CreateComponent navigationview pointer: %v", err)
	}
	if got := regPtr.DebugName(); got != "fluent.navigationview" {
		t.Fatalf("registry pointer NavigationView DebugName = %q, want fluent.navigationview", got)
	}
	if _, err := app.CreateComponent("fluent.navigationview", root, nil); err != nil {
		t.Fatalf("CreateComponent navigationview nil: %v", err)
	}
	commit(t, win)
	requireDebugNames(t, readTree(t, win),
		"registry.nav", "registry.nav.pane", "registry.nav.pane.header", "registry.nav.pane.toggle",
		"registry.nav.pane.title", "registry.nav.pane.scroll", "registry.nav.pane.items",
		"registry.nav.group[0].title", "registry.nav.item[0]", "registry.nav.item[0].icon",
		"registry.nav.item[0].label", "registry.nav.item[0].indicator", "registry.nav.content",
		"fluent.navigationview",
	)
}
