// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestSearchBoxSlotsClearSubmitAndStates(t *testing.T) {
	app := newTestApp(t, 640, 560)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 560)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var changes []string
	var searches []string
	search := kit.SearchBox(col, "hello", fluent.Width(320), fluent.Placeholder("Search files"),
		fluent.OnTextChange(func(v string) { changes = append(changes, v) }),
		fluent.OnSearch(func(v string) { searches = append(searches, v) }))
	disabled := kit.SearchBox(col, "locked", fluent.Width(320), fluent.Disabled())
	readOnly := kit.SearchBox(col, "read", fluent.Width(320), fluent.ReadOnly())
	invalid := kit.SearchBox(col, "bad", fluent.Width(320), fluent.Invalid())
	empty := kit.SearchBox(col, "", fluent.Width(320), fluent.Placeholder("Find"))
	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	_ = disabled
	_ = readOnly
	_ = invalid
	_ = empty

	// Search icon and clear action reserve their slots without overlapping.
	rect := layoutOf(t, search)
	iconRect := layoutOf(t, elementByDebugName(t, win, "fluent.searchbox.leading-icon"))
	clearRect := layoutOf(t, elementByDebugName(t, win, "fluent.searchbox.clear"))
	if iconRect.X <= rect.X || iconRect.X+iconRect.W >= rect.X+rect.W/2 {
		t.Errorf("search icon %+v not in left half of %+v", iconRect, rect)
	}
	if clearRect.X <= rect.X+rect.W/2 || clearRect.X+clearRect.W > rect.X+rect.W {
		t.Errorf("clear button %+v not in right half of %+v", clearRect, rect)
	}
	if rectsOverlap(iconRect, clearRect) {
		t.Errorf("search icon %+v overlaps clear button %+v", iconRect, clearRect)
	}
	if !elementVisible(t, win, "fluent.searchbox.clear") {
		t.Errorf("clear button not visible for non-empty SearchBox")
	}

	// Accessibility: TextInput role with configurable search label and clear
	// action accessible name.
	info, err := search.A11y()
	if err != nil {
		t.Fatalf("search A11y: %v", err)
	}
	if info.Role != wenyi.A11yRoleTextInput || info.Name != "Search" {
		t.Errorf("search a11y = %+v, want TextInput/Search", info)
	}
	clearBtn := elementByDebugName(t, win, "fluent.searchbox.clear")
	if ci, err := clearBtn.A11y(); err != nil || ci.Role != wenyi.A11yRoleButton || ci.Name != "Clear search" {
		t.Errorf("clear a11y = %+v err=%v, want button/Clear search", ci, err)
	}

	// Enter invokes OnSearch with the current value.
	if err := search.Focus(); err != nil {
		t.Fatalf("focus search: %v", err)
	}
	commit(t, win)
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("Enter: %v", err)
	}
	commit(t, win)
	if len(searches) != 1 || searches[0] != "hello" {
		t.Errorf("OnSearch calls = %v, want [hello]", searches)
	}

	// Clear action empties the field, emits change and restores focus.
	clickElement(t, win, clearBtn)
	commit(t, win)
	if got := search.Text(); got != "" {
		t.Errorf("cleared SearchBox text = %q, want empty", got)
	}
	if len(changes) == 0 || changes[len(changes)-1] != "" {
		t.Errorf("OnTextChange = %v, want trailing empty value", changes)
	}
	if !search.Focused() {
		t.Errorf("clear action did not restore focus")
	}
	if elementVisible(t, win, "fluent.searchbox.clear") {
		t.Errorf("clear button still visible after clearing")
	}

	// Disabled, read-only and empty fields hide the clear action; each uses
	// an explicit debug name in the next test to verify visibility directly.
	commit(t, win)

	// Custom label and debug name.
	custom := kit.SearchBox(col, "x", fluent.Width(260), fluent.SearchLabel("Filter results"),
		fluent.ClearLabel("Clear filter"), fluent.DebugName("toolbar.search"))
	commit(t, win)
	ci, err := custom.A11y()
	if err != nil || ci.Name != "Filter results" {
		t.Errorf("custom search label a11y = %+v err=%v", ci, err)
	}
	cc := elementByDebugName(t, win, "toolbar.search.clear")
	if ai, err := cc.A11y(); err != nil || ai.Name != "Clear filter" {
		t.Errorf("custom clear label a11y = %+v err=%v", ai, err)
	}
	requireDebugNames(t, readTree(t, win), "toolbar.search", "toolbar.search.leading-icon", "toolbar.search.clear")
}

func TestSearchBoxDisabledReadOnlyInvalidCompactAndRegistry(t *testing.T) {
	app := newTestApp(t, 560, 520)
	kit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 560, 520)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))

	var searches int
	disabled := kit.SearchBox(col, "locked", fluent.Width(260), fluent.Disabled(),
		fluent.OnSearch(func(string) { searches++ }), fluent.DebugName("disabled.search"))
	readOnly := kit.SearchBox(col, "read", fluent.Width(260), fluent.ReadOnly(), fluent.DebugName("readonly.search"))
	invalid := kit.SearchBox(col, "bad", fluent.Width(260), fluent.Invalid(), fluent.DebugName("invalid.search"))
	empty := kit.SearchBox(col, "", fluent.Width(260), fluent.DebugName("empty.search"))
	valueEl, err := app.CreateComponent("fluent.searchbox", col, fluent.SearchBoxProps{
		Value: "registry", Placeholder: "Search", Label: "Registry search",
	})
	if err != nil {
		t.Fatalf("CreateComponent searchbox value: %v", err)
	}
	ptrEl, err := app.CreateComponent("fluent.searchbox", col, &fluent.SearchBoxProps{
		Value: "pointer", DebugName: "registry.search",
	})
	if err != nil {
		t.Fatalf("CreateComponent searchbox pointer: %v", err)
	}
	commit(t, win)
	_ = readOnly
	_ = empty
	if r := layoutOf(t, disabled); r.H != 28 {
		t.Errorf("compact SearchBox height = %v, want 28", r.H)
	}
	if elementVisible(t, win, "disabled.search.clear") {
		t.Errorf("disabled SearchBox clear visible")
	}
	if elementVisible(t, win, "readonly.search.clear") {
		t.Errorf("read-only SearchBox clear visible")
	}
	if elementVisible(t, win, "empty.search.clear") {
		t.Errorf("empty SearchBox clear visible")
	}
	if !elementVisible(t, win, "invalid.search.clear") {
		t.Errorf("invalid non-empty SearchBox clear hidden")
	}
	// Disabled field keeps search icon/clear layout but ignores Enter.
	if err := disabled.Focus(); err == nil {
		_ = win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0)
		commit(t, win)
	}
	if searches != 0 {
		t.Errorf("disabled SearchBox OnSearch calls = %d, want 0", searches)
	}
	// Invalid SearchBox keeps its validation indicator clear of the clear
	// button.
	invRect := layoutOf(t, invalid)
	invIcon := layoutOf(t, elementByDebugName(t, win, "invalid.search.invalid-icon"))
	invClear := layoutOf(t, elementByDebugName(t, win, "invalid.search.clear"))
	if rectsOverlap(invIcon, invClear) {
		t.Errorf("invalid search indicator %+v overlaps clear %+v", invIcon, invClear)
	}
	if invIcon.X+invIcon.W > invRect.X+invRect.W {
		t.Errorf("invalid search indicator outside field: %+v vs %+v", invIcon, invRect)
	}
	if valueEl.DebugName() != "fluent.searchbox" || ptrEl.DebugName() != "registry.search" {
		t.Errorf("registry searchbox debug names = %q / %q", valueEl.DebugName(), ptrEl.DebugName())
	}
	if ai, err := valueEl.A11y(); err != nil || ai.Name != "Registry search" {
		t.Errorf("registry searchbox a11y = %+v err=%v", ai, err)
	}
	requireDebugNames(t, readTree(t, win), "registry.search.leading-icon", "registry.search.clear")
}
