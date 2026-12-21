// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestBreadcrumbItemsSeparatorsCurrentDisabledKeyboardA11y(t *testing.T) {
	app := newTestApp(t, 900, 400)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 900, 400)
	root := resetRoot(t, win, p.Background2)

	var events []string
	var clicked []int
	bc := kit.Breadcrumb(root,
		fluent.BreadcrumbItems(
			fluent.BreadcrumbItem{ID: "home", Label: "Home", Icon: fluent.IconHome, OnClick: func() { events = append(events, "home") }},
			fluent.BreadcrumbItem{ID: "docs", Label: "Documents", OnClick: func() { events = append(events, "docs") }},
			fluent.BreadcrumbItem{ID: "disabled", Label: "Archive", Icon: fluent.IconLock, Disabled: true, OnClick: func() { events = append(events, "disabled") }},
			fluent.BreadcrumbItem{ID: "report", Label: "Annual Report", Current: true, OnClick: func() { events = append(events, "report") }},
		),
		fluent.BreadcrumbLabel("File location"),
		fluent.BreadcrumbOnItemClick(func(index int) {
			clicked = append(clicked, index)
			events = append(events, "callback:"+itoaTest(index))
		}),
		fluent.DebugName("bc.main"),
	)
	if got := bc.DebugName(); got != "bc.main" {
		t.Fatalf("Breadcrumb DebugName = %q, want bc.main", got)
	}
	commit(t, win)
	if bc.Err() != nil {
		t.Fatalf("Breadcrumb error: %v", bc.Err())
	}
	if got := layoutOf(t, bc).H; got != 32 {
		t.Fatalf("comfortable breadcrumb height = %v, want 32", got)
	}
	if info, _ := bc.A11y(); info.Role != wenyi.A11yRoleGroup || info.Name != "File location" {
		t.Fatalf("root a11y = %+v, want Group/File location", info)
	}
	if info, _ := elementByDebugName(t, win, "bc.main.trail").A11y(); info.Role != wenyi.A11yRoleList || info.Name != "File location" {
		t.Fatalf("trail a11y = %+v, want List/File location", info)
	}
	for _, name := range []string{
		"bc.main.trail", "bc.main.item[0]", "bc.main.item[0].content",
		"bc.main.item[0].icon", "bc.main.item[0].label",
		"bc.main.separator[1]", "bc.main.separator[1].icon",
		"bc.main.separator[2]", "bc.main.separator[3]",
		"bc.main.item[1]", "bc.main.item[2]", "bc.main.item[3]",
		"bc.main.item[3].label", "bc.main.overflow", "bc.main.overflow-menu",
		"bc.main.item[0].focusring.outer",
	} {
		if !hasDebugName(t, win, name) {
			t.Errorf("missing debug name %q", name)
		}
	}
	if hasDebugName(t, win, "bc.main.separator[0]") {
		t.Fatal("unexpected separator[0] before first item")
	}
	if debugVisibleByName(t, win, "bc.main.overflow") {
		t.Fatal("overflow button visible without overflow")
	}
	sep := elementByDebugName(t, win, "bc.main.separator[1]")
	if info, _ := sep.A11y(); info.Role != wenyi.A11yRoleNone || info.Flags&wenyi.A11yFlagHidden == 0 {
		t.Fatalf("separator a11y = %+v, want None+Hidden", info)
	}
	item0 := elementByDebugName(t, win, "bc.main.item[0]")
	item1 := elementByDebugName(t, win, "bc.main.item[1]")
	item2 := elementByDebugName(t, win, "bc.main.item[2]")
	item3 := elementByDebugName(t, win, "bc.main.item[3]")
	if info, _ := item0.A11y(); info.Role != wenyi.A11yRoleListItem || info.Name != "Home" ||
		info.Flags&wenyi.A11yFlagSelected != 0 || info.ValueNow != 0 {
		t.Fatalf("item0 a11y = %+v, want ListItem Home unselected/0", info)
	}
	if info, _ := item1.A11y(); info.Role != wenyi.A11yRoleListItem || info.Name != "Documents" || info.ValueNow != 0 {
		t.Fatalf("item1 a11y = %+v, want ListItem Documents/0", info)
	}
	if info, _ := item2.A11y(); info.Role != wenyi.A11yRoleListItem || info.Flags&wenyi.A11yFlagDisabled == 0 || item2.Enabled() {
		t.Fatalf("disabled item a11y = %+v enabled=%v, want ListItem Disabled", info, item2.Enabled())
	}
	if info, _ := item3.A11y(); info.Role != wenyi.A11yRoleListItem || info.Name != "Annual Report" ||
		info.Flags&wenyi.A11yFlagSelected == 0 || info.ValueNow != 1 || info.Description != "Current page" {
		t.Fatalf("current item a11y = %+v, want ListItem Annual Report Selected/1 Current page", info)
	}
	if item3.Focusable() {
		t.Fatalf("current item should not be focusable: focusable=%v", item3.Focusable())
	}
	if !item0.Focusable() || item1.Focusable() || item2.Focusable() || item3.Focusable() {
		t.Fatalf("initial roving focusable item0=%v item1=%v item2=%v item3=%v, want only item0",
			item0.Focusable(), item1.Focusable(), item2.Focusable(), item3.Focusable())
	}

	// Pointer activation calls item OnClick then BreadcrumbOnItemClick; disabled
	// and current items never activate.
	pointerClick(t, win, layoutOf(t, item0))
	commit(t, win)
	if len(clicked) != 1 || clicked[0] != 0 || len(events) != 2 || events[0] != "home" || events[1] != "callback:0" {
		t.Fatalf("home click events=%v clicked=%v", events, clicked)
	}
	pointerClick(t, win, layoutOf(t, item2))
	commit(t, win)
	if len(clicked) != 1 {
		t.Fatalf("disabled item activated: %v", clicked)
	}
	pointerClick(t, win, layoutOf(t, item3))
	commit(t, win)
	if len(clicked) != 1 {
		t.Fatalf("current item activated: %v", clicked)
	}
	pointerClick(t, win, layoutOf(t, item1))
	commit(t, win)
	if len(clicked) != 2 || clicked[1] != 1 || events[len(events)-1] != "callback:1" {
		t.Fatalf("documents click clicked=%v events=%v", clicked, events)
	}

	// Roving keyboard focus wraps across enabled non-current items and skips
	// disabled/current rows; Enter activates the focused item.
	if err := item0.Focus(); err != nil {
		t.Fatalf("item0.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 39, 0) // Right -> Documents
	commit(t, win)
	if !item1.Focused() || !item1.Focusable() || item0.Focusable() {
		t.Fatalf("Right focus item1=%v focusable=%v item0 focusable=%v", item1.Focused(), item1.Focusable(), item0.Focusable())
	}
	injectKey(t, win, 39, 0) // Right -> wrap to Home (skips disabled Archive and current Annual Report)
	commit(t, win)
	if !item0.Focused() {
		t.Fatal("Right did not wrap to Home")
	}
	injectKey(t, win, 37, 0) // Left -> wrap to Documents
	commit(t, win)
	if !item1.Focused() {
		t.Fatal("Left did not wrap to Documents")
	}
	injectKey(t, win, 36, 0) // Home -> Home
	commit(t, win)
	if !item0.Focused() {
		t.Fatal("Home did not focus Home")
	}
	injectKey(t, win, 35, 0) // End -> last interactive Documents
	commit(t, win)
	if !item1.Focused() {
		t.Fatal("End did not focus Documents")
	}
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if len(clicked) != 3 || clicked[2] != 1 {
		t.Fatalf("Enter activation clicked=%v, want third activation index 1", clicked)
	}
	if !item1.Focused() {
		t.Fatal("Enter activation lost focus")
	}

	// Custom literal separator and forced icon separator.
	textBC := kit.Breadcrumb(root,
		fluent.BreadcrumbItems(
			fluent.BreadcrumbItem{Label: "One"},
			fluent.BreadcrumbItem{Label: "Two"},
		),
		fluent.BreadcrumbSeparator("/"),
		fluent.DebugName("bc.textsep"),
	)
	iconBC := kit.Breadcrumb(root,
		fluent.BreadcrumbItems(
			fluent.BreadcrumbItem{Label: "One"},
			fluent.BreadcrumbItem{Label: "Two"},
		),
		fluent.BreadcrumbSeparatorIcon(fluent.IconMore),
		fluent.DebugName("bc.iconsep"),
	)
	commit(t, win)
	if textBC.Err() != nil || iconBC.Err() != nil {
		t.Fatalf("separator breadcrumbs errors: %v %v", textBC.Err(), iconBC.Err())
	}
	if !hasDebugName(t, win, "bc.textsep.separator[1].text") || hasDebugName(t, win, "bc.textsep.separator[1].icon") {
		t.Fatal("literal separator did not render as text")
	}
	if got := debugNodeByName(t, win, "bc.textsep.separator[1].text")["text"]; got != "/" {
		t.Fatalf("literal separator text = %v, want /", got)
	}
	if !hasDebugName(t, win, "bc.iconsep.separator[1].icon") {
		t.Fatal("forced icon separator did not render as icon")
	}

	// Explicit current override and no-current trail semantics.
	var ctrl *fluent.BreadcrumbController
	override := kit.Breadcrumb(root,
		fluent.BreadcrumbItems(
			fluent.BreadcrumbItem{Label: "Root"},
			fluent.BreadcrumbItem{Label: "Middle", Current: true},
			fluent.BreadcrumbItem{Label: "Last"},
		),
		fluent.BreadcrumbCurrent(2),
		fluent.BreadcrumbControl(func(c *fluent.BreadcrumbController) { ctrl = c }),
		fluent.DebugName("bc.override"),
	)
	commit(t, win)
	if override.Err() != nil || ctrl == nil || ctrl.CurrentIndex() != 2 || ctrl.ItemCount() != 3 {
		t.Fatalf("override breadcrumb ctrl=%+v err=%v", ctrl, override.Err())
	}
	if info, _ := elementByDebugName(t, win, "bc.override.item[2]").A11y(); info.Flags&wenyi.A11yFlagSelected == 0 || info.ValueNow != 1 {
		t.Fatalf("override current a11y = %+v, want Selected/1", info)
	}
	var noneCtrl *fluent.BreadcrumbController
	kit.Breadcrumb(root,
		fluent.BreadcrumbItems(
			fluent.BreadcrumbItem{Label: "One"},
			fluent.BreadcrumbItem{Label: "Two"},
		),
		fluent.BreadcrumbCurrent(-1),
		fluent.BreadcrumbControl(func(c *fluent.BreadcrumbController) { noneCtrl = c }),
		fluent.DebugName("bc.none"),
	)
	commit(t, win)
	if noneCtrl == nil || noneCtrl.CurrentIndex() != -1 {
		t.Fatalf("none current index = %+v", noneCtrl)
	}
	if info, _ := elementByDebugName(t, win, "bc.none.item[1]").A11y(); info.Role != wenyi.A11yRoleListItem ||
		info.Flags&wenyi.A11yFlagSelected != 0 || info.ValueNow != 0 {
		t.Fatalf("no-current item a11y = %+v, want ListItem unselected/0", info)
	}
}

func TestBreadcrumbOverflowMenuWidthMaxItemsControllerAndFocus(t *testing.T) {
	app := newTestApp(t, 900, 400)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 900, 400)
	root := resetRoot(t, win, p.Background2)

	items := []fluent.BreadcrumbItem{
		{ID: "home", Label: "Home", Icon: fluent.IconHome},
		{ID: "docs", Label: "Documents", Disabled: true},
		{ID: "projects", Label: "Projects"},
		{ID: "year", Label: "2026", Icon: fluent.IconCalendar},
		{ID: "reports", Label: "Reports", Icon: fluent.IconFolder},
		{ID: "annual", Label: "Annual Report"},
	}
	var clicked []int
	var overflowChanges []bool
	var ctrl *fluent.BreadcrumbController
	bc := kit.Breadcrumb(root,
		fluent.BreadcrumbItems(items...),
		fluent.Width(300),
		fluent.BreadcrumbOverflowLabel("More path items"),
		fluent.BreadcrumbOnItemClick(func(index int) { clicked = append(clicked, index) }),
		fluent.BreadcrumbOnOverflowOpenChange(func(open bool) { overflowChanges = append(overflowChanges, open) }),
		fluent.BreadcrumbControl(func(c *fluent.BreadcrumbController) { ctrl = c }),
		fluent.DebugName("bc.ov"),
	)
	if ctrl == nil {
		t.Fatal("BreadcrumbControl did not receive a controller")
	}
	if ctrl.ItemCount() != 6 || ctrl.Width() != 300 || ctrl.CurrentIndex() != 5 || ctrl.MaxItems() != 0 {
		t.Fatalf("initial controller count=%d width=%v current=%d max=%d",
			ctrl.ItemCount(), ctrl.Width(), ctrl.CurrentIndex(), ctrl.MaxItems())
	}
	commit(t, win)
	if bc.Err() != nil {
		t.Fatalf("Breadcrumb error: %v", bc.Err())
	}
	if got := layoutOf(t, bc).W; got != 300 {
		t.Fatalf("explicit width layout = %v, want 300", got)
	}
	if ctrl.OverflowCount() <= 0 || ctrl.VisibleCount() != 6-ctrl.OverflowCount() || ctrl.VisibleCount() < 1 {
		t.Fatalf("overflow counts overflow=%d visible=%d", ctrl.OverflowCount(), ctrl.VisibleCount())
	}
	if ctrl.OverflowCount() < 3 {
		t.Fatalf("200px width collapsed only %d items, expected earlier prefix including disabled Documents", ctrl.OverflowCount())
	}
	first := ctrl.OverflowCount()
	if !debugVisibleByName(t, win, "bc.ov.overflow") {
		t.Fatal("overflow button not visible")
	}
	for i := 0; i < first; i++ {
		if debugVisibleByName(t, win, "bc.ov.item["+itoaTest(i)+"]") {
			t.Fatalf("collapsed item[%d] is visible", i)
		}
	}
	for i := first; i < 6; i++ {
		if !debugVisibleByName(t, win, "bc.ov.item["+itoaTest(i)+"]") {
			t.Fatalf("visible suffix item[%d] is hidden", i)
		}
	}
	if debugVisibleByName(t, win, "bc.ov.separator["+itoaTest(first)+"]") != true {
		t.Fatalf("separator before first visible item[%d] is hidden", first)
	}
	if first > 1 && debugVisibleByName(t, win, "bc.ov.separator["+itoaTest(first-1)+"]") {
		t.Fatalf("separator inside collapsed prefix[%d] is visible", first-1)
	}
	overflow := elementByDebugName(t, win, "bc.ov.overflow")
	if info, _ := overflow.A11y(); info.Role != wenyi.A11yRoleButton || info.Name != "More path items" ||
		info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Fatalf("overflow a11y = %+v, want Button More path items without Expanded", info)
	}
	if !overflow.Focusable() {
		t.Fatal("overflow button should be the initial roving focus stop")
	}
	for i := first; i < 6; i++ {
		if i == 5 {
			continue
		}
		if elementByDebugName(t, win, "bc.ov.item["+itoaTest(i)+"]").Focusable() {
			t.Fatalf("visible item[%d] should not be focusable until roving focus moves", i)
		}
	}

	// Enter opens the overflow menu listing collapsed items in order, preserving
	// disabled state; Down skips disabled Documents and Enter activates Projects.
	if err := overflow.Focus(); err != nil {
		t.Fatalf("overflow.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if !debugVisibleByName(t, win, "bc.ov.overflow-menu.popup") {
		t.Fatal("overflow menu did not open")
	}
	if len(overflowChanges) != 1 || overflowChanges[0] != true {
		t.Fatalf("overflow open changes = %v, want [true]", overflowChanges)
	}
	if info, _ := overflow.A11y(); info.Flags&wenyi.A11yFlagExpanded == 0 {
		t.Fatalf("open overflow a11y = %+v, want Expanded", info)
	}
	menuFirst := elementByDebugName(t, win, "bc.ov.overflow-menu.item[0]")
	menuDisabled := elementByDebugName(t, win, "bc.ov.overflow-menu.item[1]")
	if info, _ := menuFirst.A11y(); info.Role != wenyi.A11yRoleMenuItem || info.Name != "Home" {
		t.Fatalf("overflow menu item0 a11y = %+v, want MenuItem Home", info)
	}
	if info, _ := menuDisabled.A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Fatalf("overflow menu disabled item a11y = %+v, want Disabled", info)
	}
	if !menuFirst.Focused() {
		t.Fatal("overflow menu first item not focused")
	}
	injectKey(t, win, 40, 0) // Down skips disabled Documents -> Projects
	commit(t, win)
	if !elementByDebugName(t, win, "bc.ov.overflow-menu.item[2]").Focused() {
		t.Fatal("Down did not skip disabled Documents to Projects")
	}
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if len(clicked) != 1 || clicked[0] != 2 {
		t.Fatalf("overflow menu activation clicked=%v, want [2]", clicked)
	}
	if debugVisibleByName(t, win, "bc.ov.overflow-menu.popup") {
		t.Fatal("overflow menu did not close after activation")
	}
	if len(overflowChanges) != 2 || overflowChanges[1] != false {
		t.Fatalf("overflow close changes = %v, want [true false]", overflowChanges)
	}
	if info, _ := overflow.A11y(); info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Fatalf("closed overflow a11y = %+v, want Expanded cleared", info)
	}
	if !overflow.Focused() {
		t.Fatal("overflow menu activation did not restore focus to overflow button")
	}

	// Roving focus moves from overflow to the first enabled visible item.
	injectKey(t, win, 39, 0) // Right -> first visible enabled item
	commit(t, win)
	target := -1
	for i := first; i < 6; i++ {
		if !items[i].Disabled && i != 5 {
			target = i
			break
		}
	}
	if target < 0 {
		t.Fatal("no visible enabled item found")
	}
	if !elementByDebugName(t, win, "bc.ov.item["+itoaTest(target)+"]").Focused() {
		t.Fatalf("Right from overflow did not focus item[%d]", target)
	}

	// Widening via controller reveals every item, hides overflow and keeps
	// focus on the still-visible interactive item.
	ctrl.SetWidth(900)
	commit(t, win)
	if ctrl.OverflowCount() != 0 || ctrl.VisibleCount() != 6 {
		t.Fatalf("wide controller counts overflow=%d visible=%d", ctrl.OverflowCount(), ctrl.VisibleCount())
	}
	if debugVisibleByName(t, win, "bc.ov.overflow") {
		t.Fatal("overflow visible at 900px")
	}
	for i := 0; i < 6; i++ {
		if !debugVisibleByName(t, win, "bc.ov.item["+itoaTest(i)+"]") {
			t.Fatalf("wide item[%d] hidden", i)
		}
	}
	if got := layoutOf(t, bc).W; got != 900 {
		t.Fatalf("wide root width = %v, want 900", got)
	}
	if !elementByDebugName(t, win, "bc.ov.item["+itoaTest(target)+"]").Focused() {
		t.Fatalf("widening lost focus from still-visible item[%d]", target)
	}

	// Narrowing via SetWidth collapses the focused item: focus moves to the
	// overflow button and the menu exposes the collapsed prefix again.
	ctrl.SetWidth(150)
	commit(t, win)
	if ctrl.OverflowCount() == 0 || !debugVisibleByName(t, win, "bc.ov.overflow") {
		t.Fatalf("narrow SetWidth did not collapse: overflow=%d", ctrl.OverflowCount())
	}
	if !elementByDebugName(t, win, "bc.ov.overflow").Focused() {
		t.Fatal("narrowing did not move focus from collapsed item to overflow button")
	}
	if debugVisibleByName(t, win, "bc.ov.item[0]") {
		t.Fatal("Home should be collapsed at 150px")
	}
	// Widening while the overflow button itself is focused moves focus to the
	// first visible interactive item when overflow disappears.
	ctrl.SetWidth(900)
	commit(t, win)
	if !elementByDebugName(t, win, "bc.ov.item[0]").Focused() {
		t.Fatal("widening while overflow focused did not move focus to Home")
	}

	// MaxItems works without an explicit width and keeps the current tail.
	ctrl.SetWidth(0)
	ctrl.SetMaxItems(3)
	commit(t, win)
	if ctrl.MaxItems() != 3 || ctrl.VisibleCount() != 3 || ctrl.OverflowCount() != 3 {
		t.Fatalf("MaxItems(3) counts max=%d visible=%d overflow=%d", ctrl.MaxItems(), ctrl.VisibleCount(), ctrl.OverflowCount())
	}
	for i := 3; i < 6; i++ {
		if !debugVisibleByName(t, win, "bc.ov.item["+itoaTest(i)+"]") {
			t.Fatalf("MaxItems(3) item[%d] hidden", i)
		}
	}
	if debugVisibleByName(t, win, "bc.ov.item[2]") {
		t.Fatal("MaxItems(3) item[2] should be collapsed")
	}
	if ctrl.OverflowCount() != 3 {
		t.Fatalf("MaxItems(3) overflow count = %d, want 3", ctrl.OverflowCount())
	}
	// Open overflow menu at MaxItems(3), then restore all items: menu closes.
	if err := elementByDebugName(t, win, "bc.ov.overflow").Focus(); err != nil {
		t.Fatalf("overflow.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if !debugVisibleByName(t, win, "bc.ov.overflow-menu.popup") {
		t.Fatal("MaxItems overflow menu did not open")
	}
	ctrl.SetMaxItems(0)
	commit(t, win)
	if ctrl.OverflowCount() != 0 || ctrl.VisibleCount() != 6 {
		t.Fatalf("MaxItems(0) counts overflow=%d visible=%d", ctrl.OverflowCount(), ctrl.VisibleCount())
	}
	if debugVisibleByName(t, win, "bc.ov.overflow-menu.popup") || debugVisibleByName(t, win, "bc.ov.overflow") {
		t.Fatal("clearing overflow did not hide overflow or close its menu")
	}
	// SetMaxItems(1) keeps only the current item plus overflow.
	ctrl.SetMaxItems(1)
	commit(t, win)
	if ctrl.VisibleCount() != 1 || ctrl.OverflowCount() != 5 {
		t.Fatalf("MaxItems(1) counts overflow=%d visible=%d", ctrl.OverflowCount(), ctrl.VisibleCount())
	}
	if !debugVisibleByName(t, win, "bc.ov.item[5]") || debugVisibleByName(t, win, "bc.ov.item[4]") {
		t.Fatal("MaxItems(1) did not keep only current item visible")
	}
	if !debugVisibleByName(t, win, "bc.ov.separator[5]") {
		t.Fatal("separator before current item hidden with overflow")
	}
}

func TestBreadcrumbRTLCompactDensityAndRegistry(t *testing.T) {
	app := newTestApp(t, 900, 400)
	kit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 900, 400)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(8), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))

	var ctrl *fluent.BreadcrumbController
	rtl := kit.Breadcrumb(col,
		fluent.BreadcrumbItems(
			fluent.BreadcrumbItem{Label: "Home", Icon: fluent.IconHome},
			fluent.BreadcrumbItem{Label: "Documents"},
			fluent.BreadcrumbItem{Label: "Annual Report"},
		),
		fluent.RTL(),
		fluent.BreadcrumbControl(func(c *fluent.BreadcrumbController) { ctrl = c }),
		fluent.DebugName("bc.rtl"),
	)
	commit(t, win)
	if rtl.Err() != nil || ctrl == nil {
		t.Fatalf("RTL breadcrumb err=%v ctrl=%v", rtl.Err(), ctrl)
	}
	if got := layoutOf(t, rtl).H; got != 28 {
		t.Fatalf("compact breadcrumb height = %v, want 28", got)
	}
	item0 := layoutOf(t, elementByDebugName(t, win, "bc.rtl.item[0]"))
	item1 := layoutOf(t, elementByDebugName(t, win, "bc.rtl.item[1]"))
	item2 := layoutOf(t, elementByDebugName(t, win, "bc.rtl.item[2]"))
	if !(item2.X < item1.X && item1.X < item0.X) {
		t.Fatalf("RTL visual order current=%+v middle=%+v root=%+v, want current < middle < root in X", item2, item1, item0)
	}
	rtlRect := layoutOf(t, rtl)
	if item0.X+item0.W > rtlRect.X+rtlRect.W-2+0.5 {
		t.Fatalf("RTL trail not packed to the right edge: root=%+v item0=%+v", rtlRect, item0)
	}
	// RTL arrows invert: Right moves to the previous logical item, Left to the
	// next logical item.
	if err := elementByDebugName(t, win, "bc.rtl.item[0]").Focus(); err != nil {
		t.Fatalf("RTL item0.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 39, 0) // Right -> previous logical wraps to Documents
	commit(t, win)
	if !elementByDebugName(t, win, "bc.rtl.item[1]").Focused() {
		t.Fatal("RTL Right did not move to previous logical item")
	}
	injectKey(t, win, 37, 0) // Left -> next logical wraps to Home
	commit(t, win)
	if !elementByDebugName(t, win, "bc.rtl.item[0]").Focused() {
		t.Fatal("RTL Left did not move to next logical item")
	}
	// Default RTL separator is the left chevron icon.
	sepNode := debugNodeByName(t, win, "bc.rtl.separator[1].icon")
	if got, ok := sepNode["text"].(string); ok && got != "" {
		leftGlyph := string(rune(kit.Design().Icons.Glyphs["chevronleft"]))
		rightGlyph := string(rune(kit.Design().Icons.Glyphs["chevronright"]))
		if got != leftGlyph || got == rightGlyph {
			t.Fatalf("RTL default separator glyph = %q, want left chevron glyph %q (right=%q)", got, leftGlyph, rightGlyph)
		}
	}
	// Compact RTL overflow sits at the right edge (representing the leading
	// collapsed prefix) while the current item stays leftmost.
	kit.Breadcrumb(col,
		fluent.BreadcrumbItems(
			fluent.BreadcrumbItem{Label: "Home", Icon: fluent.IconHome},
			fluent.BreadcrumbItem{Label: "Documents"},
			fluent.BreadcrumbItem{Label: "Projects"},
			fluent.BreadcrumbItem{Label: "Annual Report"},
		),
		fluent.RTL(),
		fluent.Width(180),
		fluent.DebugName("bc.rtl.ov"),
	)
	commit(t, win)
	if !debugVisibleByName(t, win, "bc.rtl.ov.overflow") {
		t.Fatal("compact RTL overflow button hidden at 180px")
	}
	ov := layoutOf(t, elementByDebugName(t, win, "bc.rtl.ov.overflow"))
	cur := layoutOf(t, elementByDebugName(t, win, "bc.rtl.ov.item[3]"))
	if !(cur.X < ov.X) {
		t.Fatalf("RTL overflow should be right of current item: current=%+v overflow=%+v", cur, ov)
	}

	comfortable := fluent.WinUIMetrics().Breadcrumb
	compact := fluent.CompactMetrics().Breadcrumb
	if compact.SeparatorSize >= comfortable.SeparatorSize || compact.Gap >= comfortable.Gap || compact.PaddingH >= comfortable.PaddingH {
		t.Fatalf("compact Breadcrumb metrics not smaller: compact=%+v comfortable=%+v", compact, comfortable)
	}

	// Registry value/pointer/nil options and deterministic debug names.
	reg, err := app.CreateComponent("fluent.breadcrumb", root, fluent.BreadcrumbProps{
		Items: []fluent.BreadcrumbItem{
			{Label: "Home", Icon: fluent.IconHome},
			{Label: "Report"},
		},
		Label:     "Registry breadcrumb",
		DebugName: "registry.bc",
	})
	if err != nil {
		t.Fatalf("CreateComponent breadcrumb: %v", err)
	}
	if got := reg.DebugName(); got != "registry.bc" {
		t.Fatalf("registry Breadcrumb DebugName = %q", got)
	}
	regPtr, err := app.CreateComponent("fluent.breadcrumb", root, &fluent.BreadcrumbProps{
		Items: []fluent.BreadcrumbItem{{Label: "One"}},
	})
	if err != nil {
		t.Fatalf("CreateComponent breadcrumb pointer: %v", err)
	}
	if got := regPtr.DebugName(); got != "fluent.breadcrumb" {
		t.Fatalf("pointer Breadcrumb DebugName = %q, want fluent.breadcrumb", got)
	}
	if _, err := app.CreateComponent("fluent.breadcrumb", root, nil); err != nil {
		t.Fatalf("CreateComponent breadcrumb nil: %v", err)
	}
	commit(t, win)
	requireDebugNames(t, readTree(t, win),
		"registry.bc", "registry.bc.trail", "registry.bc.item[0]", "registry.bc.item[0].icon",
		"registry.bc.item[0].label", "registry.bc.separator[1]", "registry.bc.item[1]",
		"registry.bc.overflow", "fluent.breadcrumb",
	)
}
