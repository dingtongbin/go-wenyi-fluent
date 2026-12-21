// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestTagPickerTokensPointerKeyboardFilteringAndA11y(t *testing.T) {
	app := newTestApp(t, 760, 620)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 620)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	items := []fluent.PickerItem{
		{ID: "react", Label: "React", Description: "UI library", Icon: fluent.IconCode},
		{ID: "rust", Label: "Rust", Description: "Systems language", Icon: fluent.IconLightning},
		{ID: "go", Label: "Go", Description: "Cloud language", Icon: fluent.IconCode},
		{ID: "python", Label: "Python", Description: "Scripting language", Icon: fluent.IconCode},
		{ID: "java", Label: "Java", Description: "Legacy runtime", Disabled: true},
	}
	var changes [][]fluent.PickerToken
	var queries []string
	var ctrl *fluent.PickerController
	picker := kit.TagPicker(col,
		fluent.PickerTokens(fluent.PickerToken{ID: "react", Label: "React", Icon: fluent.IconCode}, fluent.PickerToken{ID: "go", Label: "Go"}),
		fluent.PickerItems(items...),
		fluent.PickerMaxCount(4),
		fluent.PickerAllowCustom(true),
		fluent.PickerLabel("Tags"),
		fluent.PickerPlaceholder("Add tag"),
		fluent.OnPickerChange(func(tokens []fluent.PickerToken) {
			changes = append(changes, append([]fluent.PickerToken(nil), tokens...))
		}),
		fluent.OnPickerQueryChange(func(query string) { queries = append(queries, query) }),
		fluent.PickerControl(func(c *fluent.PickerController) { ctrl = c }),
		fluent.DebugName("tp.tags"))
	next := kit.Button(col, "Next", fluent.DebugName("tp.next"))
	if ctrl == nil {
		t.Fatalf("PickerControl missing")
	}
	commit(t, win)
	if r := layoutOf(t, picker); r.H != 32 {
		t.Errorf("tagpicker height = %v, want 32", r.H)
	}
	for _, name := range []string{
		"tp.tags.chips", "tp.tags.token[0]", "tp.tags.token[0].label", "tp.tags.token[0].remove",
		"tp.tags.token[0].icon", "tp.tags.token[1]", "tp.tags.token[1].label",
		"tp.tags.input", "tp.tags.underline",
	} {
		if !hasDebugName(t, win, name) {
			t.Errorf("tagpicker missing debug child %q", name)
		}
	}
	if info, err := picker.A11y(); err != nil || info.Role != wenyi.A11yRoleGroup || info.Name != "Tags" {
		t.Errorf("tagpicker root a11y = %+v err=%v, want Group/Tags", info, err)
	}
	input := elementByDebugName(t, win, "tp.tags.input")
	if info, err := input.A11y(); err != nil || info.Role != wenyi.A11yRoleTextInput || info.Name != "Tags" ||
		info.Description != "Add tag" || info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Errorf("tagpicker input a11y = %+v err=%v, want TextInput/Tags/Add tag/collapsed", info, err)
	}
	if got := debugNodeByName(t, win, "tp.tags.token[0].label")["text"]; got != "React" {
		t.Errorf("token[0] label = %v, want React", got)
	}
	if got := debugNodeByName(t, win, "tp.tags.token[1].label")["text"]; got != "Go" {
		t.Errorf("token[1] label = %v, want Go", got)
	}
	if info, _ := elementByDebugName(t, win, "tp.tags.token[0]").A11y(); info.Role != wenyi.A11yRoleGroup || info.Name != "React" {
		t.Errorf("token[0] a11y = %+v, want Group/React", info)
	}
	if info, _ := elementByDebugName(t, win, "tp.tags.token[0].remove").A11y(); info.Role != wenyi.A11yRoleButton || info.Name != "Remove React" {
		t.Errorf("token remove a11y = %+v, want Button/Remove React", info)
	}
	if ctrl.Count() != 2 || len(ctrl.Tokens()) != 2 || ctrl.Tokens()[0].Label != "React" {
		t.Errorf("controller tokens = %v", ctrl.Tokens())
	}

	// Clicking the input opens the popup with already-selected items excluded.
	clickElement(t, win, input)
	if !ctrl.Open() || !debugVisibleByName(t, win, "tp.tags.popup") {
		t.Fatalf("click input did not open popup")
	}
	popup := elementByDebugName(t, win, "tp.tags.popup")
	if info, _ := popup.A11y(); info.Role != wenyi.A11yRoleList || info.Name != "Tags" {
		t.Errorf("popup a11y = %+v, want List/Tags", info)
	}
	rootRect := layoutOf(t, picker)
	popRect := layoutOf(t, popup)
	if popRect.Y < rootRect.Y+rootRect.H || popRect.X < 0 || popRect.X+popRect.W > 760 || popRect.Y < 0 || popRect.Y+popRect.H > 620 {
		t.Errorf("popup rect %+v not anchored inside viewport below %+v", popRect, rootRect)
	}
	if hasDebugName(t, win, "tp.tags.option[0]") || hasDebugName(t, win, "tp.tags.option[2]") {
		t.Errorf("popup shows already-selected suggestions")
	}
	for _, name := range []string{"tp.tags.option[1]", "tp.tags.option[3]", "tp.tags.option[4]"} {
		if !hasDebugName(t, win, name) {
			t.Errorf("popup missing suggestion %q", name)
		}
	}
	if got := styleColor(debugNodeByName(t, win, "tp.tags.option[1]"), "background"); got != p.SubtleBackgroundHover {
		t.Errorf("initial active suggestion background = %+v, want SubtleBackgroundHover", got)
	}
	if info, _ := elementByDebugName(t, win, "tp.tags.option[1]").A11y(); info.Role != wenyi.A11yRoleListItem || info.Name != "Rust" || info.Description != "Systems language" {
		t.Errorf("option[1] a11y = %+v, want ListItem/Rust/description", info)
	}
	if info, _ := elementByDebugName(t, win, "tp.tags.option[4]").A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Errorf("disabled option missing Disabled flag")
	}

	// Typing filters suggestions; Enter adds the active suggestion, clears the
	// query and keeps the popup open with remaining suggestions.
	if err := win.InjectText("py"); err != nil {
		t.Fatalf("InjectText py: %v", err)
	}
	commit(t, win)
	if len(queries) == 0 || queries[len(queries)-1] != "py" {
		t.Errorf("OnPickerQueryChange = %v, want trailing py", queries)
	}
	if !ctrl.Open() || !debugVisibleByName(t, win, "tp.tags.option[3]") {
		t.Fatalf("filter py did not show Python suggestion")
	}
	if debugVisibleByName(t, win, "tp.tags.option[1]") || debugVisibleByName(t, win, "tp.tags.option[4]") {
		t.Errorf("filter py did not hide non-matching suggestions")
	}
	injectCalendarKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if ctrl.Count() != 3 || ctrl.Tokens()[2].Label != "Python" {
		t.Fatalf("Enter suggestion tokens = %v", ctrl.Tokens())
	}
	if len(changes) != 1 || len(changes[0]) != 3 || changes[0][2].Label != "Python" {
		t.Errorf("OnPickerChange = %v", changes)
	}
	if input.Text() != "" || ctrl.Query() != "" {
		t.Errorf("query after add = %q/%q, want empty", input.Text(), ctrl.Query())
	}
	if !ctrl.Open() || !debugVisibleByName(t, win, "tp.tags.popup") {
		t.Errorf("popup closed after keyboard suggestion add")
	}
	if !debugVisibleByName(t, win, "tp.tags.option[1]") || debugVisibleByName(t, win, "tp.tags.option[3]") {
		t.Errorf("popup suggestions did not refresh after add")
	}
	if !input.Focused() {
		t.Errorf("input not focused after adding suggestion")
	}

	// Down/Up navigation skips disabled rows; Enter adds Rust reaching max 4.
	injectCalendarKey(t, win, 40, 0) // Down -> Java disabled skipped; stays Rust
	commit(t, win)
	if got := styleColor(debugNodeByName(t, win, "tp.tags.option[1]"), "background"); got != p.SubtleBackgroundHover {
		t.Errorf("Down skipped disabled and lost Rust highlight: %+v", got)
	}
	injectCalendarKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if ctrl.Count() != 4 || ctrl.Tokens()[3].Label != "Rust" {
		t.Fatalf("max count tokens = %v", ctrl.Tokens())
	}
	if got := debugNodeByName(t, win, "tp.tags.token[3].label")["text"]; got != "Rust" {
		t.Errorf("token[3] label = %v, want Rust", got)
	}
	// Max count blocks custom creation beyond 4; Escape closes and clears query.
	if err := win.InjectText("extra"); err != nil {
		t.Fatalf("InjectText extra: %v", err)
	}
	commit(t, win)
	injectCalendarKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if ctrl.Count() != 4 {
		t.Errorf("max count exceeded: %v", ctrl.Tokens())
	}
	injectCalendarKey(t, win, 27, 0) // Escape
	commit(t, win)
	if ctrl.Open() || input.Text() != "" || ctrl.Query() != "" {
		t.Errorf("Escape state open=%v text=%q query=%q", ctrl.Open(), input.Text(), ctrl.Query())
	}
	if !input.Focused() {
		t.Errorf("Escape did not restore input focus")
	}

	// Pointer remove button removes a middle token and reconciles chips.
	clickElement(t, win, elementByDebugName(t, win, "tp.tags.token[1].remove"))
	if ctrl.Count() != 3 || ctrl.Tokens()[0].Label != "React" || ctrl.Tokens()[1].Label != "Python" || ctrl.Tokens()[2].Label != "Rust" {
		t.Errorf("after remove token[1] = %v", ctrl.Tokens())
	}
	if got := debugNodeByName(t, win, "tp.tags.token[1].label")["text"]; got != "Python" {
		t.Errorf("reconciled token[1] label = %v, want Python", got)
	}
	if got := debugNodeByName(t, win, "tp.tags.token[2].label")["text"]; got != "Rust" {
		t.Errorf("reconciled token[2] label = %v, want Rust", got)
	}
	if debugVisibleByName(t, win, "tp.tags.token[3]") {
		t.Errorf("extra chip slot still visible after removal")
	}
	if !input.Focused() {
		t.Errorf("remove button did not restore input focus")
	}
	// Chip keyboard focus + Delete removes the focused chip.
	chip0 := elementByDebugName(t, win, "tp.tags.token[0]")
	if err := chip0.Focus(); err != nil {
		t.Fatalf("focus chip: %v", err)
	}
	commit(t, win)
	if !chip0.Focused() || !chip0.FocusVisible() {
		t.Errorf("chip focus = focused:%v visible:%v, want true/true", chip0.Focused(), chip0.FocusVisible())
	}
	injectCalendarKey(t, win, 46, 0) // Delete
	commit(t, win)
	if ctrl.Count() != 2 || ctrl.Tokens()[0].Label != "Python" || ctrl.Tokens()[1].Label != "Rust" {
		t.Errorf("after chip Delete = %v", ctrl.Tokens())
	}
	if got := debugNodeByName(t, win, "tp.tags.token[0].label")["text"]; got != "Python" {
		t.Errorf("chip[0] after Delete label = %v, want Python", got)
	}
	if !input.Focused() {
		t.Errorf("chip Delete did not focus input")
	}
	// Backspace with empty query removes the last token.
	injectCalendarKey(t, win, 8, 0) // Backspace
	commit(t, win)
	if ctrl.Count() != 1 || ctrl.Tokens()[0].Label != "Python" {
		t.Errorf("after Backspace tokens = %v", ctrl.Tokens())
	}
	// Custom token creation via Enter on non-matching query.
	if err := win.InjectText("custom"); err != nil {
		t.Fatalf("InjectText custom: %v", err)
	}
	commit(t, win)
	if !debugVisibleByName(t, win, "tp.tags.popup-empty") {
		t.Errorf("no-match query did not show empty state")
	}
	injectCalendarKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if ctrl.Count() != 2 || ctrl.Tokens()[1].Label != "custom" {
		t.Errorf("custom token tokens = %v", ctrl.Tokens())
	}
	if got := debugNodeByName(t, win, "tp.tags.token[1].label")["text"]; got != "custom" {
		t.Errorf("custom token label = %v", got)
	}
	// Outside click closes popup and clears query.
	if err := win.InjectText("ru"); err != nil {
		t.Fatalf("InjectText ru: %v", err)
	}
	commit(t, win)
	if !ctrl.Open() {
		t.Fatalf("typing did not open popup")
	}
	if err := win.InjectPointer(wenyi.PointerMove, 700, 560, 0); err != nil {
		t.Fatalf("outside move: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerDown, 700, 560, 1); err != nil {
		t.Fatalf("outside down: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerUp, 700, 560, 1); err != nil {
		t.Fatalf("outside up: %v", err)
	}
	commit(t, win)
	if ctrl.Open() || input.Text() != "" {
		t.Errorf("outside click open=%v text=%q, want closed/empty", ctrl.Open(), input.Text())
	}
	// Tab closes the popup.
	clickElement(t, win, input)
	if !ctrl.Open() {
		t.Fatalf("click input did not reopen popup")
	}
	injectCalendarKey(t, win, wenyi.KeyTab, 0)
	commit(t, win)
	if ctrl.Open() {
		t.Errorf("Tab did not close popup")
	}

	// Disabled and Invalid states.
	disabled := kit.TagPicker(col,
		fluent.PickerTokens(fluent.PickerToken{Label: "Locked"}),
		fluent.PickerItems(items...),
		fluent.Disabled(),
		fluent.DebugName("tp.dis"))
	invalid := kit.TagPicker(col,
		fluent.PickerItems(items...),
		fluent.Invalid(),
		fluent.DebugName("tp.invalid"))
	commit(t, win)
	if disabled.Enabled() || elementByDebugName(t, win, "tp.dis.token[0].remove").Enabled() {
		t.Errorf("disabled tagpicker input/remove still enabled")
	}
	clickElement(t, win, elementByDebugName(t, win, "tp.dis.input"))
	if debugVisibleByName(t, win, "tp.dis.popup") {
		t.Errorf("disabled tagpicker opened popup")
	}
	if info, _ := elementByDebugName(t, win, "tp.dis.input").A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Errorf("disabled tagpicker input flags = %#x, want disabled", info.Flags)
	}
	if got := styleColor(debugNodeByName(t, win, "tp.invalid"), "border_color"); got != p.PaletteRedBorder2 {
		t.Errorf("invalid tagpicker border = %+v, want PaletteRedBorder2", got)
	}
	if !debugVisibleByName(t, win, "tp.invalid.invalid-icon") {
		t.Errorf("invalid tagpicker missing validation icon")
	}
	_ = invalid
	_ = next
}

func TestTagPickerAsyncLoadingFilterPeoplePickerAndController(t *testing.T) {
	app := newTestApp(t, 760, 620)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 620)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var queries []string
	var changes [][]fluent.PickerToken
	var ctrl *fluent.PickerController
	async := kit.TagPicker(col,
		fluent.Loading(true),
		fluent.PickerMaxCount(2),
		fluent.PickerEmptyText("Nothing found"),
		fluent.PickerLoadingText("Fetching…"),
		fluent.PickerLabel("Async tags"),
		fluent.OnPickerQueryChange(func(query string) { queries = append(queries, query) }),
		fluent.OnPickerChange(func(tokens []fluent.PickerToken) {
			changes = append(changes, append([]fluent.PickerToken(nil), tokens...))
		}),
		fluent.PickerControl(func(c *fluent.PickerController) { ctrl = c }),
		fluent.DebugName("tp.async"))
	if ctrl == nil {
		t.Fatalf("PickerControl missing")
	}
	commit(t, win)
	input := elementByDebugName(t, win, "tp.async.input")
	clickElement(t, win, input)
	if !ctrl.Open() || !debugVisibleByName(t, win, "tp.async.popup-loading") {
		t.Fatalf("loading picker did not show loading row")
	}
	if got := debugNodeByName(t, win, "tp.async.popup-loading.label")["text"]; got != "Fetching…" {
		t.Errorf("loading label = %v, want Fetching…", got)
	}
	if info, _ := elementByDebugName(t, win, "tp.async.popup-loading").A11y(); info.Role != wenyi.A11yRoleStatus {
		t.Errorf("loading row a11y = %+v, want Status", info)
	}
	ctrl.SetLoading(false)
	commit(t, win)
	if !debugVisibleByName(t, win, "tp.async.popup-empty") {
		t.Fatalf("empty state not shown after loading false")
	}
	if got := debugNodeByName(t, win, "tp.async.popup-empty.label")["text"]; got != "Nothing found" {
		t.Errorf("empty label = %v, want Nothing found", got)
	}
	ctrl.SetItems([]fluent.PickerItem{
		{ID: "alpha", Label: "Alpha", Description: "First"},
		{ID: "beta", Label: "Beta", Description: "Second"},
		{ID: "gamma", Label: "Gamma", Description: "Third"},
	})
	commit(t, win)
	if !debugVisibleByName(t, win, "tp.async.option[0]") {
		t.Fatalf("SetItems did not refresh popup suggestions")
	}
	ctrl.SetQuery("be")
	commit(t, win)
	if len(queries) == 0 || queries[len(queries)-1] != "be" {
		t.Errorf("SetQuery queries = %v, want trailing be", queries)
	}
	if !debugVisibleByName(t, win, "tp.async.option[1]") || debugVisibleByName(t, win, "tp.async.option[0]") {
		t.Errorf("SetQuery be did not isolate Beta")
	}
	injectCalendarKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if ctrl.Count() != 1 || ctrl.Tokens()[0].Label != "Beta" {
		t.Fatalf("async Enter tokens = %v", ctrl.Tokens())
	}
	// Duplicate and max-count controller policies.
	if ctrl.AddToken(fluent.PickerToken{ID: "beta", Label: "Beta"}) {
		t.Errorf("controller accepted duplicate Beta")
	}
	if !ctrl.AddToken(fluent.PickerToken{ID: "gamma", Label: "Gamma"}) {
		t.Errorf("controller rejected Gamma")
	}
	if ctrl.AddToken(fluent.PickerToken{ID: "alpha", Label: "Alpha"}) {
		t.Errorf("controller exceeded max count 2")
	}
	if ctrl.Count() != 2 {
		t.Errorf("count = %d, want 2", ctrl.Count())
	}
	if !ctrl.RemoveTokenAt(0) || ctrl.Tokens()[0].Label != "Gamma" {
		t.Errorf("RemoveTokenAt(0) tokens = %v", ctrl.Tokens())
	}
	if ctrl.RemoveTokenAt(5) {
		t.Errorf("RemoveTokenAt out of range succeeded")
	}
	ctrl.SetTokens([]fluent.PickerToken{
		{ID: "alpha", Label: "Alpha"},
		{ID: "alpha", Label: "Alpha duplicate"},
		{ID: "beta", Label: "Beta"},
		{ID: "gamma", Label: "Gamma"},
	})
	if got := ctrl.Tokens(); len(got) != 2 || got[0].Label != "Alpha" || got[1].Label != "Beta" {
		t.Errorf("SetTokens policies = %v, want [Alpha Beta]", got)
	}
	ctrl.Clear()
	if ctrl.Count() != 0 {
		t.Errorf("Clear left %d tokens", ctrl.Count())
	}
	if len(changes) == 0 {
		t.Errorf("OnPickerChange never fired")
	}
	ctrl.Close()
	commit(t, win)

	// Custom filter hook.
	var filterCtrl *fluent.PickerController
	filtered := kit.TagPicker(col,
		fluent.PickerItems(
			fluent.PickerItem{Label: "Ada Lovelace", Description: "Engineer"},
			fluent.PickerItem{Label: "Grace Hopper", Description: "Admiral"},
		),
		fluent.PickerFilter(func(item fluent.PickerItem, query string) bool {
			return len(query) > 0 && len(item.Description) >= len(query) &&
				item.Description[:len(query)] == query
		}),
		fluent.PickerControl(func(c *fluent.PickerController) { filterCtrl = c }),
		fluent.DebugName("tp.filter"))
	commit(t, win)
	filterInput := elementByDebugName(t, win, "tp.filter.input")
	if err := filterInput.Focus(); err != nil {
		t.Fatalf("focus filter input: %v", err)
	}
	commit(t, win)
	if err := win.InjectText("Eng"); err != nil {
		t.Fatalf("InjectText Eng: %v", err)
	}
	commit(t, win)
	if !filterCtrl.Open() || !debugVisibleByName(t, win, "tp.filter.option[0]") || debugVisibleByName(t, win, "tp.filter.option[1]") {
		t.Errorf("custom filter did not isolate Ada Lovelace")
	}
	injectCalendarKey(t, win, 27, 0)
	commit(t, win)

	// PeoplePicker renders initials-avatar chips and suggestions.
	var peopleCtrl *fluent.PickerController
	people := kit.PeoplePicker(col,
		fluent.PickerTokens(fluent.PickerToken{Label: "Ada Lovelace"}),
		fluent.PickerItems(
			fluent.PickerItem{Label: "Grace Hopper", Description: "grace@example.com"},
			fluent.PickerItem{Label: "Alan Turing", Description: "alan@example.com"},
		),
		fluent.PickerLabel("People"),
		fluent.PickerControl(func(c *fluent.PickerController) { peopleCtrl = c }),
		fluent.DebugName("pp.people"))
	commit(t, win)
	for _, name := range []string{
		"pp.people.token[0].avatar", "pp.people.token[0].label", "pp.people.token[0].remove",
	} {
		if !hasDebugName(t, win, name) {
			t.Errorf("people picker missing %q", name)
		}
	}
	if got := debugNodeByName(t, win, "pp.people.token[0].avatar")["debug_name"]; got == "" {
		t.Errorf("people token avatar missing debug name")
	}
	if info, _ := elementByDebugName(t, win, "pp.people.token[0]").A11y(); info.Name != "Ada Lovelace" {
		t.Errorf("people token a11y = %+v, want Ada Lovelace", info)
	}
	peopleInput := elementByDebugName(t, win, "pp.people.input")
	clickElement(t, win, peopleInput)
	if !peopleCtrl.Open() {
		t.Fatalf("people picker popup did not open")
	}
	if !hasDebugName(t, win, "pp.people.option[0].avatar") || !hasDebugName(t, win, "pp.people.option[0].secondary") {
		t.Errorf("people suggestion missing avatar/secondary")
	}
	injectCalendarKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if peopleCtrl.Count() != 2 || peopleCtrl.Tokens()[1].Label != "Grace Hopper" {
		t.Errorf("people keyboard selection = %v", peopleCtrl.Tokens())
	}
	if got := debugNodeByName(t, win, "pp.people.token[1].label")["text"]; got != "Grace Hopper" {
		t.Errorf("people token[1] label = %v", got)
	}
	if info, _ := elementByDebugName(t, win, "pp.people.token[1]").A11y(); info.Name != "Grace Hopper" {
		t.Errorf("people token[1] a11y = %+v", info)
	}
	// PeoplePicker default does not allow custom tokens.
	clickElement(t, win, peopleInput)
	commit(t, win)
	if err := win.InjectText("nobody"); err != nil {
		t.Fatalf("InjectText nobody: %v", err)
	}
	commit(t, win)
	injectCalendarKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if peopleCtrl.Count() != 2 {
		t.Errorf("people picker created custom token by default: %v", peopleCtrl.Tokens())
	}
	injectCalendarKey(t, win, 27, 0)
	commit(t, win)

	// Compact sizing and registry factories.
	compactKit := fluent.New(fluent.WithNamespace("compact"), fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(compactKit); err != nil {
		t.Fatalf("install compact kit: %v", err)
	}
	compact := compactKit.TagPicker(col,
		fluent.PickerTokens(fluent.PickerToken{Label: "One"}),
		fluent.PickerItems(fluent.PickerItem{Label: "Two"}),
		fluent.DebugName("c.tp.compact"))
	commit(t, win)
	if r := layoutOf(t, compact); r.H != 28 {
		t.Errorf("compact tagpicker height = %v, want 28", r.H)
	}
	if r := layoutOf(t, elementByDebugName(t, win, "c.tp.compact.token[0]")); r.H != 20 {
		t.Errorf("compact chip height = %v, want 20", r.H)
	}
	clickElement(t, win, elementByDebugName(t, win, "c.tp.compact.input"))
	if r := layoutOf(t, elementByDebugName(t, win, "c.tp.compact.option[0]")); r.H != 28 {
		t.Errorf("compact suggestion row height = %v, want 28", r.H)
	}
	injectCalendarKey(t, win, 27, 0)
	commit(t, win)

	regTag, err := app.CreateComponent("fluent.tagpicker", col, &fluent.TagPickerProps{
		Tokens:    []fluent.PickerToken{{Label: "Registry"}},
		Items:     []fluent.PickerItem{{Label: "Suggestion"}},
		DebugName: "reg.tp",
	})
	if err != nil {
		t.Fatalf("CreateComponent tagpicker: %v", err)
	}
	commit(t, win)
	if regTag.DebugName() != "reg.tp" || !hasDebugName(t, win, "reg.tp.token[0]") {
		t.Errorf("registry tagpicker debug=%q missing token", regTag.DebugName())
	}
	if _, err := app.CreateComponent("fluent.peoplepicker", col, fluent.PeoplePickerProps{
		Tokens:    []fluent.PickerToken{{Label: "Ada Lovelace"}},
		DebugName: "reg.pp",
	}); err != nil {
		t.Fatalf("CreateComponent peoplepicker: %v", err)
	}
	if _, err := app.CreateComponent("fluent.tagpicker", col, fluent.ButtonProps{}); err == nil {
		t.Errorf("fluent.tagpicker accepted unsupported options type")
	}
	if _, err := app.CreateComponent("fluent.peoplepicker", col, fluent.ButtonProps{}); err == nil {
		t.Errorf("fluent.peoplepicker accepted unsupported options type")
	}
	_ = async
	_ = filtered
	_ = people
}
