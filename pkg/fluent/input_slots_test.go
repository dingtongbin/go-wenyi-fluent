// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func rectsOverlap(a, b wenyi.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

func elementVisible(t *testing.T, win *wenyi.Window, name string) bool {
	t.Helper()
	tree := readTree(t, win)
	for _, n := range tree.Nodes {
		if dn, _ := n["debug_name"].(string); dn == name {
			return nodeVisible(n)
		}
	}
	t.Fatalf("debug name %q not found for visibility check", name)
	return false
}

func clickElement(t *testing.T, win *wenyi.Window, el *wenyi.Element) {
	t.Helper()
	r := layoutOf(t, el)
	dialogClickAt(t, win, r.X+r.W/2, r.Y+r.H/2)
}

func TestInputSlotsLayoutActionsAndAccessibility(t *testing.T) {
	app := newTestApp(t, 760, 760)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 760)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var changes []string
	var trailingCalls int
	box := kit.TextBox(col, "hello", fluent.Width(300),
		fluent.LeadingIcon(fluent.IconSearch), fluent.TrailingIcon(fluent.IconInfo),
		fluent.ClearButton(), fluent.DebugName("slots.box"),
		fluent.OnTextChange(func(v string) { changes = append(changes, v) }))
	actionBox := kit.TextBox(col, "abc", fluent.Width(300),
		fluent.TrailingAction(fluent.IconMore, "More actions", func(*wenyi.Element) { trailingCalls++ }),
		fluent.DebugName("slots.action"))
	invalid := kit.TextBox(col, "bad", fluent.Width(300),
		fluent.Invalid(), fluent.LeadingIcon(fluent.IconSearch), fluent.ClearButton(),
		fluent.DebugName("slots.invalid"))
	disabled := kit.TextBox(col, "locked", fluent.Width(300),
		fluent.Disabled(), fluent.LeadingIcon(fluent.IconSearch), fluent.ClearButton(),
		fluent.TrailingAction(fluent.IconMore, "Disabled action", func(*wenyi.Element) {}),
		fluent.DebugName("slots.disabled"))
	readOnly := kit.TextBox(col, "read", fluent.Width(300),
		fluent.ReadOnly(), fluent.ClearButton(), fluent.DebugName("slots.readonly"))
	empty := kit.TextBox(col, "", fluent.Width(300),
		fluent.ClearButton(), fluent.ClearLabel("Clear field"), fluent.DebugName("slots.empty"))
	rtl := kit.TextBox(col, "rtl", fluent.Width(300),
		fluent.LeadingIcon(fluent.IconSearch), fluent.TrailingIcon(fluent.IconInfo),
		fluent.ClearButton(), fluent.RTL(), fluent.DebugName("slots.rtl"))
	area := kit.TextArea(col, "notes", fluent.Width(300), fluent.Height(96),
		fluent.LeadingIcon(fluent.IconEdit), fluent.TrailingIcon(fluent.IconInfo),
		fluent.ClearButton(), fluent.DebugName("slots.area"))
	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	_ = actionBox
	_ = disabled
	_ = readOnly
	_ = empty

	// Heights remain on the shared input ramp.
	if h := layoutOf(t, box).H; h != 32 {
		t.Errorf("textbox height with slots = %v, want 32", h)
	}
	if h := layoutOf(t, area).H; h != 96 {
		t.Errorf("textarea height with slots = %v, want 96", h)
	}

	// LTR slots: leading icon on the left, trailing icon and clear button on
	// the right, all inside the field with no overlaps.
	boxRect := layoutOf(t, box)
	lead := layoutOf(t, elementByDebugName(t, win, "slots.box.leading-icon"))
	trail := layoutOf(t, elementByDebugName(t, win, "slots.box.trailing-icon"))
	clear := layoutOf(t, elementByDebugName(t, win, "slots.box.clear"))
	if lead.X <= boxRect.X || lead.X+lead.W >= boxRect.X+boxRect.W/2 {
		t.Errorf("LTR leading icon = %+v not in left half of %+v", lead, boxRect)
	}
	if trail.X <= boxRect.X+boxRect.W/2 || trail.X+trail.W >= boxRect.X+boxRect.W {
		t.Errorf("LTR trailing icon = %+v not in right half of %+v", trail, boxRect)
	}
	if clear.X <= trail.X || clear.X+clear.W > boxRect.X+boxRect.W {
		t.Errorf("LTR clear button = %+v not right of trailing icon %+v inside %+v", clear, trail, boxRect)
	}
	if rectsOverlap(lead, trail) || rectsOverlap(trail, clear) || rectsOverlap(lead, clear) {
		t.Errorf("LTR slots overlap: leading=%+v trailing=%+v clear=%+v", lead, trail, clear)
	}
	if lead.Y < boxRect.Y || lead.Y+lead.H > boxRect.Y+boxRect.H {
		t.Errorf("leading icon outside field vertically: %+v vs %+v", lead, boxRect)
	}
	if clear.W < 24 || clear.H < 24 {
		t.Errorf("clear hit target = %vx%v, want >= 24x24", clear.W, clear.H)
	}

	// Conditional clear visibility and accessible names.
	if !elementVisible(t, win, "slots.box.clear") {
		t.Errorf("clear button not visible for non-empty field")
	}
	if elementVisible(t, win, "slots.empty.clear") {
		t.Errorf("clear button visible for empty field")
	}
	if elementVisible(t, win, "slots.disabled.clear") {
		t.Errorf("clear button visible for disabled field")
	}
	if elementVisible(t, win, "slots.readonly.clear") {
		t.Errorf("clear button visible for read-only field")
	}
	clearBtn := elementByDebugName(t, win, "slots.box.clear")
	if info, err := clearBtn.A11y(); err != nil || info.Role != wenyi.A11yRoleButton || info.Name != "Clear text" {
		t.Errorf("clear button a11y = %+v err=%v, want button/Clear text", info, err)
	}
	emptyClear := elementByDebugName(t, win, "slots.empty.clear")
	if info, err := emptyClear.A11y(); err != nil || info.Name != "Clear field" {
		t.Errorf("custom clear label a11y = %+v err=%v, want Clear field", info, err)
	}
	actionBtn := elementByDebugName(t, win, "slots.action.trailing-action")
	if info, err := actionBtn.A11y(); err != nil || info.Role != wenyi.A11yRoleButton || info.Name != "More actions" {
		t.Errorf("trailing action a11y = %+v err=%v, want button/More actions", info, err)
	}
	disabledAction := elementByDebugName(t, win, "slots.disabled.trailing-action")
	if info, err := disabledAction.A11y(); err != nil || info.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Errorf("disabled trailing action a11y = %+v err=%v, want disabled flag", info, err)
	}

	// Invalid box keeps its validation icon clear of the trailing clear button.
	invalidRect := layoutOf(t, invalid)
	invalidIcon := layoutOf(t, elementByDebugName(t, win, "slots.invalid.invalid-icon"))
	invalidClear := layoutOf(t, elementByDebugName(t, win, "slots.invalid.clear"))
	if rectsOverlap(invalidIcon, invalidClear) {
		t.Errorf("invalid indicator %+v overlaps clear button %+v", invalidIcon, invalidClear)
	}
	if invalidIcon.X >= invalidClear.X {
		t.Errorf("LTR invalid icon %+v not left of clear button %+v", invalidIcon, invalidClear)
	}
	if invalidIcon.X+invalidIcon.W > invalidRect.X+invalidRect.W || invalidIcon.X < invalidRect.X {
		t.Errorf("invalid icon %+v outside field %+v", invalidIcon, invalidRect)
	}

	// RTL swaps leading/trailing slot sides: leading on the right, trailing
	// icon and clear action on the left.
	rtlRect := layoutOf(t, rtl)
	rtlLead := layoutOf(t, elementByDebugName(t, win, "slots.rtl.leading-icon"))
	rtlTrail := layoutOf(t, elementByDebugName(t, win, "slots.rtl.trailing-icon"))
	rtlClear := layoutOf(t, elementByDebugName(t, win, "slots.rtl.clear"))
	if rtlLead.X <= rtlRect.X+rtlRect.W/2 || rtlLead.X+rtlLead.W > rtlRect.X+rtlRect.W {
		t.Errorf("RTL leading icon = %+v not in right half of %+v", rtlLead, rtlRect)
	}
	if rtlClear.X >= rtlTrail.X || rtlTrail.X+rtlTrail.W >= rtlLead.X {
		t.Errorf("RTL order clear=%+v trailing=%+v leading=%+v, want clear < trailing < leading", rtlClear, rtlTrail, rtlLead)
	}
	if rectsOverlap(rtlLead, rtlTrail) || rectsOverlap(rtlTrail, rtlClear) || rectsOverlap(rtlLead, rtlClear) {
		t.Errorf("RTL slots overlap: leading=%+v trailing=%+v clear=%+v", rtlLead, rtlTrail, rtlClear)
	}

	// TextArea slots stay inside the field and do not overlap.
	areaRect := layoutOf(t, area)
	areaLead := layoutOf(t, elementByDebugName(t, win, "slots.area.leading-icon"))
	areaTrail := layoutOf(t, elementByDebugName(t, win, "slots.area.trailing-icon"))
	areaClear := layoutOf(t, elementByDebugName(t, win, "slots.area.clear"))
	for name, r := range map[string]wenyi.Rect{"leading": areaLead, "trailing": areaTrail, "clear": areaClear} {
		if r.X < areaRect.X || r.X+r.W > areaRect.X+areaRect.W || r.Y < areaRect.Y || r.Y+r.H > areaRect.Y+areaRect.H {
			t.Errorf("textarea %s slot %+v outside %+v", name, r, areaRect)
		}
	}
	if rectsOverlap(areaLead, areaClear) || rectsOverlap(areaTrail, areaClear) || rectsOverlap(areaLead, areaTrail) {
		t.Errorf("textarea slots overlap: leading=%+v trailing=%+v clear=%+v", areaLead, areaTrail, areaClear)
	}

	// Clear action empties the field, emits OnTextChange("") and restores focus.
	clickElement(t, win, clearBtn)
	commit(t, win)
	if got := box.Text(); got != "" {
		t.Errorf("clear action left text = %q, want empty", got)
	}
	if len(changes) == 0 || changes[len(changes)-1] != "" {
		t.Errorf("clear action changes = %v, want trailing empty value", changes)
	}
	if !box.Focused() {
		t.Errorf("clear action did not restore input focus")
	}
	if elementVisible(t, win, "slots.box.clear") {
		t.Errorf("clear button still visible after clearing")
	}

	// Trailing action click invokes its callback once.
	clickElement(t, win, actionBtn)
	commit(t, win)
	if trailingCalls != 1 {
		t.Errorf("trailing action calls = %d, want 1", trailingCalls)
	}

	// Focus underline still spans the field corners with slots present.
	if err := box.Focus(); err != nil {
		t.Fatalf("focus box: %v", err)
	}
	commit(t, win)
	assertInputEdges(t, "box with slots focus", capture(t, win), layoutOf(t, box),
		p.Stroke1, p.CompoundBrandStroke, p.Background1, true)
}

func TestInputSlotsCompactAndRuntimeProps(t *testing.T) {
	app := newTestApp(t, 560, 420)
	kit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	rc, err := kit.InstallRuntime(app)
	if err != nil {
		t.Fatalf("InstallRuntime: %v", err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 560, 420)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	box := kit.TextBox(col, "compact", fluent.Width(260),
		fluent.LeadingIcon(fluent.IconSearch), fluent.ClearButton(), fluent.DebugName("compact.box"))
	var calls int
	inst, err := rc.TextBox(col, 1, "runtime",
		fluent.Width(260),
		fluent.LeadingIcon(fluent.IconSearch), fluent.TrailingIcon(fluent.IconInfo),
		fluent.ClearButton(), fluent.RTL(),
		fluent.TrailingAction(fluent.IconMore, "Runtime action", func(*wenyi.Element) { calls++ }),
		fluent.DebugName("runtime.box"))
	if err != nil {
		t.Fatalf("rc.TextBox: %v", err)
	}
	commit(t, win)
	if r := layoutOf(t, box); r.H != 28 {
		t.Errorf("compact textbox height = %v, want 28", r.H)
	}
	clear := layoutOf(t, elementByDebugName(t, win, "compact.box.clear"))
	boxRect := layoutOf(t, box)
	if clear.H < 24 || clear.H > boxRect.H {
		t.Errorf("compact clear hit target height = %v, want 24..%v", clear.H, boxRect.H)
	}
	if rectsOverlap(clear, layoutOf(t, elementByDebugName(t, win, "compact.box.leading-icon"))) {
		t.Errorf("compact slots overlap")
	}
	if _, ok := rc.Root(inst); !ok {
		t.Fatalf("runtime textbox root missing")
	}
	requireDebugNames(t, readTree(t, win),
		"runtime.box", "runtime.box.leading-icon", "runtime.box.trailing-icon",
		"runtime.box.clear", "runtime.box.trailing-action")
	clickElement(t, win, elementByDebugName(t, win, "runtime.box.trailing-action"))
	commit(t, win)
	if calls != 1 {
		t.Errorf("runtime trailing action calls = %d, want 1", calls)
	}
}
