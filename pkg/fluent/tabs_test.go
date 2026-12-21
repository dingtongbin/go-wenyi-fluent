// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"math"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestTabsClosableButtonsMiddleClickDeleteAndRemove(t *testing.T) {
	app := newTestApp(t, 760, 480)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 480)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))

	builds := [3]int{}
	var selected []int
	var closes []int
	var ctrl *fluent.TabsController
	items := []fluent.TabItem{
		{Label: "One", Closable: true, Content: func(panel *wenyi.Element) {
			builds[0]++
			kit.Text(panel, "One body", fluent.DebugName("tabs.close.one.body"))
		}},
		{Label: "Two", Content: func(panel *wenyi.Element) {
			builds[1]++
			kit.Text(panel, "Two body", fluent.DebugName("tabs.close.two.body"))
		}},
		{Label: "Three", Closable: true, CloseLabel: "Close third", Content: func(panel *wenyi.Element) {
			builds[2]++
			kit.Text(panel, "Three body", fluent.DebugName("tabs.close.three.body"))
		}},
	}
	tabsEl := kit.Tabs(col, items,
		fluent.SelectTab(0),
		fluent.OnTabSelect(func(i int) { selected = append(selected, i) }),
		fluent.OnTabClose(func(i int) { closes = append(closes, i) }),
		fluent.TabsControl(func(c *fluent.TabsController) { ctrl = c }),
		fluent.DebugName("tabs.close"),
	)
	if ctrl == nil {
		t.Fatal("TabsControl did not receive a controller")
	}
	commit(t, win)
	if tabsEl.Err() != nil {
		t.Fatalf("Tabs error: %v", tabsEl.Err())
	}
	if builds != [3]int{1, 0, 0} || len(selected) != 0 || len(closes) != 0 {
		t.Fatalf("initial state builds=%v selected=%v closes=%v", builds, selected, closes)
	}
	for _, name := range []string{
		"tabs.close.tab[0].header", "tabs.close.tab[0].close",
		"tabs.close.tab[0].close.content", "tabs.close.tab[0].close.icon",
		"tabs.close.tab[2].close", "tabs.close.one.body",
	} {
		if !hasDebugName(t, win, name) {
			t.Errorf("missing debug name %q", name)
		}
	}
	if hasDebugName(t, win, "tabs.close.tab[1].close") {
		t.Fatal("non-closable tab created a close button")
	}
	close0 := elementByDebugName(t, win, "tabs.close.tab[0].close")
	close2 := elementByDebugName(t, win, "tabs.close.tab[2].close")
	if info, _ := close0.A11y(); info.Role != wenyi.A11yRoleButton || info.Name != "Close One" {
		t.Fatalf("close0 a11y = %+v, want Button/Close One", info)
	}
	if info, _ := close2.A11y(); info.Role != wenyi.A11yRoleButton || info.Name != "Close third" {
		t.Fatalf("close2 a11y = %+v, want Button/Close third", info)
	}
	tab0 := elementByDebugName(t, win, "tabs.close.tab[0].button")
	tab1 := elementByDebugName(t, win, "tabs.close.tab[1].button")
	tab2 := elementByDebugName(t, win, "tabs.close.tab[2].button")
	if !tab0.Focusable() || tab1.Focusable() || tab2.Focusable() {
		t.Fatalf("roving tab focusable = %v/%v/%v, want only selected tab0", tab0.Focusable(), tab1.Focusable(), tab2.Focusable())
	}
	if !close0.Focusable() || close2.Focusable() {
		t.Fatalf("close focusable = close0:%v close2:%v, want only selected close0", close0.Focusable(), close2.Focusable())
	}

	// Close button click emits a close request without activating or rebuilding.
	pointerClick(t, win, layoutOf(t, close0))
	commit(t, win)
	if len(closes) != 1 || closes[0] != 0 || ctrl.Selected() != 0 || len(selected) != 0 || builds != [3]int{1, 0, 0} {
		t.Fatalf("close0 click closes=%v selected=%v callback=%v builds=%v", closes, ctrl.Selected(), selected, builds)
	}
	// Unselected tab close button is still clickable and does not select it.
	pointerClick(t, win, layoutOf(t, close2))
	commit(t, win)
	if len(closes) != 2 || closes[1] != 2 || ctrl.Selected() != 0 || len(selected) != 0 || builds != [3]int{1, 0, 0} {
		t.Fatalf("close2 click closes=%v selected=%v callback=%v builds=%v", closes, ctrl.Selected(), selected, builds)
	}

	// Select Three: close focusability moves with the selected tab.
	pointerClick(t, win, layoutOf(t, tab2))
	commit(t, win)
	if ctrl.Selected() != 2 || len(selected) != 1 || selected[0] != 2 || builds != [3]int{1, 0, 1} {
		t.Fatalf("select Three selected=%d callbacks=%v builds=%v", ctrl.Selected(), selected, builds)
	}
	if close0.Focusable() || !close2.Focusable() {
		t.Fatalf("close focusable after select = close0:%v close2:%v", close0.Focusable(), close2.Focusable())
	}

	// Middle-click requests close without activating the middle-clicked tab.
	middle := layoutOf(t, tab0)
	injectPointerEvent(t, win, wenyi.PointerDown, middle.X+middle.W/2, middle.Y+middle.H/2, wenyi.PointerButtonMiddle)
	injectPointerEvent(t, win, wenyi.PointerUp, middle.X+middle.W/2, middle.Y+middle.H/2, wenyi.PointerButtonMiddle)
	commit(t, win)
	if len(closes) != 3 || closes[2] != 0 || ctrl.Selected() != 2 || len(selected) != 1 {
		t.Fatalf("middle click closes=%v selected=%d callbacks=%v", closes, ctrl.Selected(), selected)
	}

	// Delete on the selected closable tab requests close without changing
	// selection; Delete on a non-closable tab does nothing.
	if err := tab2.Focus(); err != nil {
		t.Fatalf("tab2.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 46, 0) // Delete
	commit(t, win)
	if len(closes) != 4 || closes[3] != 2 || ctrl.Selected() != 2 || len(selected) != 1 {
		t.Fatalf("Delete selected closes=%v selected=%d callbacks=%v", closes, ctrl.Selected(), selected)
	}
	pointerClick(t, win, layoutOf(t, tab1))
	commit(t, win)
	if ctrl.Selected() != 1 || len(selected) != 2 || selected[1] != 1 {
		t.Fatalf("select Two selected=%d callbacks=%v", ctrl.Selected(), selected)
	}
	if err := tab1.Focus(); err != nil {
		t.Fatalf("tab1.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 46, 0)
	commit(t, win)
	if len(closes) != 4 {
		t.Fatalf("Delete on non-closable tab requested close: %v", closes)
	}

	// Close button keyboard activation emits close without selecting its tab.
	ctrl.Select(0)
	commit(t, win)
	if err := close0.Focus(); err != nil {
		t.Fatalf("close0.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if len(closes) != 5 || closes[4] != 0 || ctrl.Selected() != 0 {
		t.Fatalf("close button Enter closes=%v selected=%d", closes, ctrl.Selected())
	}

	// Global TabsClosable/Closable options add close buttons to all tabs.
	var allCloses []int
	globalTabs := kit.Tabs(col, []fluent.TabItem{
		{Label: "A"}, {Label: "B"},
	}, fluent.TabsClosable(true), fluent.OnTabClose(func(i int) { allCloses = append(allCloses, i) }),
		fluent.DebugName("tabs.global"))
	commit(t, win)
	if globalTabs.Err() != nil || !hasDebugName(t, win, "tabs.global.tab[0].close") || !hasDebugName(t, win, "tabs.global.tab[1].close") {
		t.Fatalf("global closable tabs missing close buttons (err=%v)", globalTabs.Err())
	}
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "tabs.global.tab[1].close")))
	commit(t, win)
	if len(allCloses) != 1 || allCloses[0] != 1 {
		t.Fatalf("global close request = %v, want [1]", allCloses)
	}

	// CloseRemovesTab removes the tab after the close callback, selects the
	// nearest remaining tab and lazily builds its panel; controller RemoveTab
	// preserves the current panel when removing a non-selected tab.
	builds2 := [3]int{}
	var closes2, selected2 []int
	var ctrl2 *fluent.TabsController
	removeItems := []fluent.TabItem{
		{Label: "R1", Closable: true, Content: func(panel *wenyi.Element) {
			builds2[0]++
			kit.Text(panel, "R1 body", fluent.DebugName("tabs.rm.r1.body"))
		}},
		{Label: "R2", Closable: true, Content: func(panel *wenyi.Element) {
			builds2[1]++
			kit.Text(panel, "R2 body", fluent.DebugName("tabs.rm.r2.body"))
		}},
		{Label: "R3", Closable: true, Content: func(panel *wenyi.Element) {
			builds2[2]++
			kit.Text(panel, "R3 body", fluent.DebugName("tabs.rm.r3.body"))
		}},
	}
	rmTabs := kit.Tabs(col, removeItems,
		fluent.SelectTab(0),
		fluent.TabsCloseRemovesTab(true),
		fluent.OnTabClose(func(i int) { closes2 = append(closes2, i) }),
		fluent.OnTabSelect(func(i int) { selected2 = append(selected2, i) }),
		fluent.TabsControl(func(c *fluent.TabsController) { ctrl2 = c }),
		fluent.DebugName("tabs.rm"),
	)
	commit(t, win)
	if rmTabs.Err() != nil || ctrl2 == nil || ctrl2.Count() != 3 || builds2 != [3]int{1, 0, 0} {
		t.Fatalf("remove tabs init err=%v ctrl=%v builds=%v", rmTabs.Err(), ctrl2, builds2)
	}
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "tabs.rm.tab[0].close")))
	commit(t, win)
	if ctrl2.Count() != 2 || ctrl2.Selected() != 0 || builds2 != [3]int{1, 1, 0} {
		t.Fatalf("after removing selected R1 count=%d selected=%d builds=%v", ctrl2.Count(), ctrl2.Selected(), builds2)
	}
	if len(closes2) != 1 || closes2[0] != 0 || len(selected2) != 1 || selected2[0] != 0 {
		t.Fatalf("remove callbacks closes=%v selected=%v", closes2, selected2)
	}
	if hasDebugName(t, win, "tabs.rm.tab[0]") {
		t.Fatal("removed tab0 element still exists")
	}
	if !hasDebugName(t, win, "tabs.rm.r2.body") || hasDebugName(t, win, "tabs.rm.r1.body") {
		t.Fatal("panel did not switch from removed R1 to R2")
	}
	// Remove non-selected R3 (now at logical index 1): current R2 panel is not rebuilt.
	if !ctrl2.RemoveTab(1) {
		t.Fatal("RemoveTab(1) returned false")
	}
	commit(t, win)
	if ctrl2.Count() != 1 || ctrl2.Selected() != 0 || builds2 != [3]int{1, 1, 0} || len(selected2) != 1 {
		t.Fatalf("after removing non-selected R3 count=%d selected=%d builds=%v selectedCb=%v",
			ctrl2.Count(), ctrl2.Selected(), builds2, selected2)
	}
	if !hasDebugName(t, win, "tabs.rm.r2.body") || hasDebugName(t, win, "tabs.rm.r3.body") {
		t.Fatal("removing non-selected tab changed the current panel")
	}
	if ctrl2.RemoveTab(5) || ctrl2.RemoveTab(-1) {
		t.Fatal("out-of-range RemoveTab returned true")
	}
	if !ctrl2.RemoveTab(0) {
		t.Fatal("RemoveTab(0) last tab returned false")
	}
	commit(t, win)
	if ctrl2.Count() != 0 || len(selected2) != 2 || selected2[1] != -1 {
		t.Fatalf("after removing last tab count=%d selectedCb=%v", ctrl2.Count(), selected2)
	}
	if hasDebugName(t, win, "tabs.rm.r2.body") {
		t.Fatal("panel remained after removing last tab")
	}
}

func TestTabsKeyboardOverflowRevealMenuAndController(t *testing.T) {
	app := newTestApp(t, 760, 480)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 480)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))

	items := make([]fluent.TabItem, 0, 8)
	builds := make([]int, 8)
	for i := 0; i < 8; i++ {
		idx := i
		items = append(items, fluent.TabItem{
			Label: fmt.Sprintf("Document %d", i+1),
			Content: func(panel *wenyi.Element) {
				builds[idx]++
				kit.Text(panel, fmt.Sprintf("Document %d body", idx+1))
			},
		})
	}
	var selected []int
	var closes []int
	var ctrl *fluent.TabsController
	tabsEl := kit.Tabs(col, items,
		fluent.SelectTab(0),
		fluent.Width(260),
		fluent.TabsOverflowLabel("More documents"),
		fluent.OnTabSelect(func(i int) { selected = append(selected, i) }),
		fluent.OnTabClose(func(i int) { closes = append(closes, i) }),
		fluent.TabsControl(func(c *fluent.TabsController) { ctrl = c }),
		fluent.DebugName("tabs.ov"),
	)
	if ctrl == nil {
		t.Fatal("controller missing")
	}
	commit(t, win)
	if tabsEl.Err() != nil {
		t.Fatalf("Tabs error: %v", tabsEl.Err())
	}
	if ctrl.Count() != 8 || ctrl.Width() != 260 || ctrl.OverflowCount() == 0 || ctrl.VisibleCount() != 8-ctrl.OverflowCount() {
		t.Fatalf("overflow init count=%d width=%v overflow=%d visible=%d",
			ctrl.Count(), ctrl.Width(), ctrl.OverflowCount(), ctrl.VisibleCount())
	}
	if got := layoutOf(t, tabsEl).W; got != 260 {
		t.Fatalf("explicit Tabs width = %v, want 260", got)
	}
	if !debugVisibleByName(t, win, "tabs.ov.overflow") {
		t.Fatal("overflow button not visible")
	}
	if !debugVisibleByName(t, win, "tabs.ov.tab[0]") {
		t.Fatal("selected tab0 is not visible")
	}
	overflow := elementByDebugName(t, win, "tabs.ov.overflow")
	if info, _ := overflow.A11y(); info.Role != wenyi.A11yRoleButton || info.Name != "More documents" ||
		info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Fatalf("overflow a11y = %+v, want Button/More documents without Expanded", info)
	}
	if !overflow.Focusable() {
		t.Fatal("visible overflow button is not focusable")
	}
	for _, name := range []string{"tabs.ov.overflow.content", "tabs.ov.overflow.icon", "tabs.ov.overflow-menu"} {
		if !hasDebugName(t, win, name) {
			t.Errorf("missing debug name %q", name)
		}
	}

	// Roving keyboard selection: Left/Right wrap, Home/End jump, and selecting
	// a hidden tab reveals it while keeping the selected tab visible.
	tab0 := elementByDebugName(t, win, "tabs.ov.tab[0].button")
	if !tab0.Focusable() {
		t.Fatal("selected tab0 button not focusable")
	}
	if elementByDebugName(t, win, "tabs.ov.tab[1].button").Focusable() {
		t.Fatal("unselected tab1 button should not be a Tab stop")
	}
	if err := tab0.Focus(); err != nil {
		t.Fatalf("tab0.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 39, 0) // Right -> 1
	commit(t, win)
	if ctrl.Selected() != 1 || !elementByDebugName(t, win, "tabs.ov.tab[1].button").Focused() {
		t.Fatalf("Right selected=%d focused=%v", ctrl.Selected(), elementByDebugName(t, win, "tabs.ov.tab[1].button").Focused())
	}
	injectKey(t, win, 39, 0) // Right -> 2
	commit(t, win)
	injectKey(t, win, 37, 0) // Left -> 1
	commit(t, win)
	injectKey(t, win, 36, 0) // Home -> 0
	commit(t, win)
	if ctrl.Selected() != 0 || !elementByDebugName(t, win, "tabs.ov.tab[0].button").Focused() {
		t.Fatalf("Home selected=%d", ctrl.Selected())
	}
	injectKey(t, win, 35, 0) // End -> 7 (reveals hidden tab)
	commit(t, win)
	if ctrl.Selected() != 7 || !elementByDebugName(t, win, "tabs.ov.tab[7].button").Focused() {
		t.Fatalf("End selected=%d focused=%v", ctrl.Selected(), elementByDebugName(t, win, "tabs.ov.tab[7].button").Focused())
	}
	if !debugVisibleByName(t, win, "tabs.ov.tab[7]") {
		t.Fatal("selected hidden tab7 was not revealed")
	}
	wantSelected := []int{1, 2, 1, 0, 7}
	if len(selected) != len(wantSelected) {
		t.Fatalf("selection callbacks = %v, want %v", selected, wantSelected)
	}
	for i := range wantSelected {
		if selected[i] != wantSelected[i] {
			t.Fatalf("selection callbacks = %v, want %v", selected, wantSelected)
		}
	}
	if builds[7] != 1 {
		t.Fatalf("selected tab7 build count = %d, want 1", builds[7])
	}
	// Enter/Space activate the selected tab through the native Button without
	// duplicating the selection callback or rebuilding the panel.
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	injectKey(t, win, 32, 0)
	commit(t, win)
	if len(selected) != len(wantSelected) || builds[7] != 1 {
		t.Fatalf("Enter/Space changed selection callbacks=%v builds7=%d", selected, builds[7])
	}
	// Delete on a non-closable tab emits no close request.
	injectKey(t, win, 46, 0)
	commit(t, win)
	if len(closes) != 0 {
		t.Fatalf("Delete on non-closable tab requested close: %v", closes)
	}

	// Overflow menu lists hidden tabs; activation selects the original tab,
	// reveals it and closes the menu.
	if err := overflow.Focus(); err != nil {
		t.Fatalf("overflow.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if !debugVisibleByName(t, win, "tabs.ov.overflow-menu.popup") {
		t.Fatal("overflow menu did not open")
	}
	if info, _ := overflow.A11y(); info.Flags&wenyi.A11yFlagExpanded == 0 {
		t.Fatalf("open overflow a11y = %+v, want Expanded", info)
	}
	firstHidden := -1
	for i := 0; i < 8; i++ {
		if !debugVisibleByName(t, win, fmt.Sprintf("tabs.ov.tab[%d]", i)) {
			firstHidden = i
			break
		}
	}
	if firstHidden < 0 {
		t.Fatal("no hidden tab found while overflow menu open")
	}
	if ctrl.OverflowCount() != countHiddenTabs(t, win, "tabs.ov", 8) {
		t.Fatalf("controller overflow count %d != hidden tabs", ctrl.OverflowCount())
	}
	menuFirst := elementByDebugName(t, win, "tabs.ov.overflow-menu.item[0]")
	if info, _ := menuFirst.A11y(); info.Role != wenyi.A11yRoleMenuItem || info.Name != items[firstHidden].Label {
		t.Fatalf("overflow menu first item a11y = %+v, want MenuItem %q", info, items[firstHidden].Label)
	}
	if !menuFirst.Focused() {
		t.Fatal("overflow menu first item not focused")
	}
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if ctrl.Selected() != firstHidden || !debugVisibleByName(t, win, fmt.Sprintf("tabs.ov.tab[%d]", firstHidden)) {
		t.Fatalf("overflow activation selected=%d want %d visible=%v",
			ctrl.Selected(), firstHidden, debugVisibleByName(t, win, fmt.Sprintf("tabs.ov.tab[%d]", firstHidden)))
	}
	if debugVisibleByName(t, win, "tabs.ov.overflow-menu.popup") {
		t.Fatal("overflow menu remained open after activation")
	}
	if info, _ := overflow.A11y(); info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Fatalf("closed overflow a11y = %+v, want Expanded cleared", info)
	}
	if len(selected) != len(wantSelected)+1 || selected[len(selected)-1] != firstHidden {
		t.Fatalf("overflow selection callbacks = %v", selected)
	}

	// Controller Select of a hidden tab reveals it; SetWidth/Refresh toggle
	// overflow while keeping the selected tab visible.
	hidden := -1
	for i := 0; i < 8; i++ {
		if !debugVisibleByName(t, win, fmt.Sprintf("tabs.ov.tab[%d]", i)) {
			hidden = i
			break
		}
	}
	if hidden < 0 {
		t.Fatal("no hidden tab found for controller selection")
	}
	ctrl.Select(hidden)
	commit(t, win)
	if ctrl.Selected() != hidden || !debugVisibleByName(t, win, fmt.Sprintf("tabs.ov.tab[%d]", hidden)) {
		t.Fatalf("controller select hidden=%d selected=%d", hidden, ctrl.Selected())
	}
	ctrl.SetWidth(900)
	commit(t, win)
	if ctrl.Width() != 900 || ctrl.OverflowCount() != 0 || ctrl.VisibleCount() != 8 {
		t.Fatalf("wide SetWidth width=%v overflow=%d visible=%d", ctrl.Width(), ctrl.OverflowCount(), ctrl.VisibleCount())
	}
	if debugVisibleByName(t, win, "tabs.ov.overflow") {
		t.Fatal("overflow button visible at 900px")
	}
	for i := 0; i < 8; i++ {
		if !debugVisibleByName(t, win, fmt.Sprintf("tabs.ov.tab[%d]", i)) {
			t.Fatalf("wide tab[%d] hidden", i)
		}
	}
	ctrl.SetWidth(200)
	commit(t, win)
	if ctrl.OverflowCount() == 0 || !debugVisibleByName(t, win, "tabs.ov.overflow") ||
		!debugVisibleByName(t, win, fmt.Sprintf("tabs.ov.tab[%d]", hidden)) {
		t.Fatalf("narrow SetWidth overflow=%d selected visible=%v",
			ctrl.OverflowCount(), debugVisibleByName(t, win, fmt.Sprintf("tabs.ov.tab[%d]", hidden)))
	}
	ctrl.SetWidth(float32(math.NaN()))
	if ctrl.Width() != 200 {
		t.Fatalf("NaN SetWidth changed width to %v", ctrl.Width())
	}

	// TabsOverflow(false) keeps all tabs visible even at narrow width.
	noOverflow := kit.Tabs(col, []fluent.TabItem{
		{Label: "Alpha One"}, {Label: "Beta Two"}, {Label: "Gamma Three"}, {Label: "Delta Four"},
	}, fluent.Width(160), fluent.TabsOverflow(false), fluent.DebugName("tabs.noov"))
	commit(t, win)
	if noOverflow.Err() != nil {
		t.Fatalf("no-overflow tabs error: %v", noOverflow.Err())
	}
	for i := 0; i < 4; i++ {
		if !debugVisibleByName(t, win, fmt.Sprintf("tabs.noov.tab[%d]", i)) {
			t.Fatalf("TabsOverflow(false) hid tab[%d]", i)
		}
	}
	if debugVisibleByName(t, win, "tabs.noov.overflow") {
		t.Fatal("TabsOverflow(false) showed overflow button")
	}

	// Auto-width Refresh after a programmatic window resize.
	app2 := newTestApp(t, 800, 420)
	kit2 := fluent.New()
	if err := app2.Use(kit2); err != nil {
		t.Fatal(err)
	}
	p2 := kit2.Palette()
	win2 := newTestWindow(t, app2, 800, 420)
	root2 := resetRoot(t, win2, p2.Background2)
	var respCtrl *fluent.TabsController
	kit2.Tabs(root2, []fluent.TabItem{
		{Label: "Workspace Alpha"}, {Label: "Workspace Beta"},
		{Label: "Workspace Gamma"}, {Label: "Workspace Delta"},
	}, fluent.TabsScrollable(true), fluent.SelectTab(2),
		fluent.TabsControl(func(c *fluent.TabsController) { respCtrl = c }),
		fluent.DebugName("tabs.resp"))
	if respCtrl == nil {
		t.Fatal("responsive controller missing")
	}
	commit(t, win2)
	if respCtrl.OverflowCount() != 0 || respCtrl.VisibleCount() != 4 {
		t.Fatalf("wide auto tabs overflow=%d visible=%d", respCtrl.OverflowCount(), respCtrl.VisibleCount())
	}
	if err := app2.Resize(300, 420, 300, 420, 1); err != nil {
		t.Fatalf("Resize narrow: %v", err)
	}
	commit(t, win2)
	respCtrl.Refresh()
	commit(t, win2)
	if respCtrl.OverflowCount() == 0 || !debugVisibleByName(t, win2, "tabs.resp.tab[2]") ||
		!debugVisibleByName(t, win2, "tabs.resp.overflow") {
		t.Fatalf("narrow Refresh overflow=%d selected visible=%v",
			respCtrl.OverflowCount(), debugVisibleByName(t, win2, "tabs.resp.tab[2]"))
	}
	if err := app2.Resize(800, 420, 800, 420, 1); err != nil {
		t.Fatalf("Resize wide: %v", err)
	}
	commit(t, win2)
	respCtrl.Refresh()
	commit(t, win2)
	if respCtrl.OverflowCount() != 0 || debugVisibleByName(t, win2, "tabs.resp.overflow") {
		t.Fatalf("wide Refresh overflow=%d overflowVisible=%v",
			respCtrl.OverflowCount(), debugVisibleByName(t, win2, "tabs.resp.overflow"))
	}

	// Compact density close/overflow geometry.
	app3 := newTestApp(t, 500, 360)
	compactKit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	if err := app3.Use(compactKit); err != nil {
		t.Fatal(err)
	}
	p3 := compactKit.Palette()
	win3 := newTestWindow(t, app3, 500, 360)
	root3 := resetRoot(t, win3, p3.Background2)
	compactKit.Tabs(root3, []fluent.TabItem{
		{Label: "One", Closable: true}, {Label: "Two"}, {Label: "Three"},
	}, fluent.Width(180), fluent.DebugName("tabs.compact"))
	commit(t, win3)
	if got := layoutOf(t, elementByDebugName(t, win3, "tabs.compact.tab[0].close")); got.W != 16 || got.H != 16 {
		t.Fatalf("compact close button = %+v, want 16x16", got)
	}
	if got := layoutOf(t, elementByDebugName(t, win3, "tabs.compact.overflow")); got.W != 34 {
		t.Fatalf("compact overflow button width = %v, want 34", got.W)
	}
	comfortable := fluent.WinUIMetrics().Tabs
	compact := fluent.CompactMetrics().Tabs
	if compact.CloseSize >= comfortable.CloseSize {
		t.Fatalf("compact Tabs CloseSize = %v, comfortable = %v", compact.CloseSize, comfortable.CloseSize)
	}
}

func countHiddenTabs(t *testing.T, win *wenyi.Window, root string, count int) int {
	t.Helper()
	hidden := 0
	for i := 0; i < count; i++ {
		if !debugVisibleByName(t, win, fmt.Sprintf("%s.tab[%d]", root, i)) {
			hidden++
		}
	}
	return hidden
}
