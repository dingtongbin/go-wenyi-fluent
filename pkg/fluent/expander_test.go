// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestExpanderToggleBodyKeyboardChevronAndA11y(t *testing.T) {
	app := newTestApp(t, 640, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 520)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStretch))

	builds := 0
	var changes []bool
	exp := kit.Expander(col, "Advanced settings", fluent.Icon(fluent.IconSettings), fluent.Width(360),
		fluent.ExpanderBody(func(body *wenyi.Element) {
			builds++
			kit.Text(body, "Body content", fluent.Body1)
		}),
		fluent.ExpanderHeaderExtra(func(header *wenyi.Element) {
			kit.Text(header, "Beta", fluent.Caption1)
		}),
		fluent.OnExpandedChange(func(v bool) { changes = append(changes, v) }),
		fluent.DebugName("exp.settings"))
	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	header := elementByDebugName(t, win, "exp.settings.header")
	if r := layoutOf(t, exp); r.W != 360 {
		t.Errorf("expander width = %v, want 360", r.W)
	}
	if r := layoutOf(t, header); r.H != 48 {
		t.Errorf("expander header height = %v, want 48", r.H)
	}
	if builds != 0 || readTree(t, win).hasText("Body content") {
		t.Errorf("collapsed expander built body eagerly (builds=%d)", builds)
	}
	hi, err := header.A11y()
	if err != nil || hi.Role != wenyi.A11yRoleButton || hi.Name != "Advanced settings" || hi.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Errorf("collapsed header a11y = %+v err=%v, want Button/collapsed", hi, err)
	}
	chevron := elementByDebugName(t, win, "exp.settings.header.chevron")
	if got := mustTransform(t, chevron); got != [6]float32{1, 0, 0, 1, 0, 0} {
		t.Errorf("collapsed chevron transform = %v, want identity", got)
	}

	// Pointer click expands, builds body, rotates chevron and updates a11y.
	clickElement(t, win, header)
	commit(t, win)
	if builds != 1 || !readTree(t, win).hasText("Body content") {
		t.Errorf("expanded expander body missing (builds=%d)", builds)
	}
	if len(changes) != 1 || !changes[0] {
		t.Errorf("OnExpandedChange = %v, want [true]", changes)
	}
	hi, _ = header.A11y()
	if hi.Flags&wenyi.A11yFlagExpanded == 0 {
		t.Errorf("expanded header a11y flags = %#x, want expanded", hi.Flags)
	}
	if got := mustTransform(t, chevron); got != [6]float32{-1, 0, 0, -1, 16, 16} {
		t.Errorf("expanded chevron transform = %v, want 180-degree rotation", got)
	}

	// Clicking again collapses and destroys the body.
	clickElement(t, win, header)
	commit(t, win)
	if readTree(t, win).hasText("Body content") {
		t.Errorf("collapsed expander body still present")
	}
	if len(changes) != 2 || changes[1] {
		t.Errorf("OnExpandedChange = %v, want [true false]", changes)
	}

	// Keyboard Enter/Space toggle; Right expands, Left collapses.
	if err := header.Focus(); err != nil {
		t.Fatalf("focus header: %v", err)
	}
	commit(t, win)
	if err := win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0); err != nil {
		t.Fatalf("Enter: %v", err)
	}
	commit(t, win)
	if len(changes) != 3 || !changes[2] {
		t.Errorf("Enter toggle changes = %v, want trailing true", changes)
	}
	if err := win.InjectKey(wenyi.KeyDown, 32, 0); err != nil { // Space
		t.Fatalf("Space: %v", err)
	}
	commit(t, win)
	if len(changes) != 4 || changes[3] {
		t.Errorf("Space toggle changes = %v, want trailing false", changes)
	}
	if err := win.InjectKey(wenyi.KeyDown, 39, 0); err != nil { // Right
		t.Fatalf("Right: %v", err)
	}
	commit(t, win)
	if len(changes) != 5 || !changes[4] {
		t.Errorf("Right key changes = %v, want trailing true", changes)
	}
	if err := win.InjectKey(wenyi.KeyDown, 37, 0); err != nil { // Left
		t.Fatalf("Left: %v", err)
	}
	commit(t, win)
	if len(changes) != 6 || changes[5] {
		t.Errorf("Left key changes = %v, want trailing false", changes)
	}
}

func TestExpanderDisabledControlledAndCompact(t *testing.T) {
	app := newTestApp(t, 640, 520)
	kit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 520)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStretch))

	var disabledChanges int
	disabled := kit.Expander(col, "Locked", fluent.Disabled(), fluent.Width(320),
		fluent.OnExpandedChange(func(bool) { disabledChanges++ }), fluent.DebugName("exp.disabled"))
	var controlledCtrl *fluent.ExpanderController
	var controlledChanges []bool
	controlled := kit.Expander(col, "Controlled", fluent.ExpanderControlled(true), fluent.Width(320),
		fluent.OnExpandedChange(func(v bool) { controlledChanges = append(controlledChanges, v) }),
		fluent.ExpanderControl(func(c *fluent.ExpanderController) { controlledCtrl = c }),
		fluent.ExpanderBody(func(body *wenyi.Element) { kit.Text(body, "Controlled body", fluent.Body1) }),
		fluent.DebugName("exp.controlled"))
	expanded := kit.Expander(col, "Initially open", fluent.Expanded(true), fluent.Width(320),
		fluent.ExpanderBody(func(body *wenyi.Element) { kit.Text(body, "Open body", fluent.Body1) }),
		fluent.DebugName("exp.open"))
	commit(t, win)
	if r := layoutOf(t, elementByDebugName(t, win, "exp.open.header")); r.H != 40 {
		t.Errorf("compact expander header height = %v, want 40", r.H)
	}
	if !readTree(t, win).hasText("Open body") {
		t.Errorf("initially expanded body missing")
	}
	// Disabled ignores click/keyboard and reports disabled.
	disHeader := elementByDebugName(t, win, "exp.disabled.header")
	clickElement(t, win, disHeader)
	commit(t, win)
	if err := disHeader.Focus(); err == nil {
		_ = win.InjectKey(wenyi.KeyDown, wenyi.KeyEnter, 0)
		commit(t, win)
	}
	if disabledChanges != 0 {
		t.Errorf("disabled expander changes = %d, want 0", disabledChanges)
	}
	if ai, err := disHeader.A11y(); err != nil || ai.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Errorf("disabled header a11y = %+v err=%v, want disabled flag", ai, err)
	}
	// Controlled click requests change but state stays until controller sets it.
	ctrlHeader := elementByDebugName(t, win, "exp.controlled.header")
	clickElement(t, win, ctrlHeader)
	commit(t, win)
	if controlledCtrl.Expanded() || len(controlledChanges) != 1 || !controlledChanges[0] {
		t.Errorf("controlled click expanded=%v changes=%v, want false/[true]", controlledCtrl.Expanded(), controlledChanges)
	}
	if readTree(t, win).hasText("Controlled body") {
		t.Errorf("controlled body built before state update")
	}
	controlledCtrl.SetExpanded(true)
	commit(t, win)
	if !controlledCtrl.Expanded() || !readTree(t, win).hasText("Controlled body") {
		t.Errorf("controlled SetExpanded(true) did not expand/build body")
	}
	clickElement(t, win, ctrlHeader)
	commit(t, win)
	if !controlledCtrl.Expanded() || len(controlledChanges) != 2 || controlledChanges[1] {
		t.Errorf("controlled second click expanded=%v changes=%v, want true/[true false]", controlledCtrl.Expanded(), controlledChanges)
	}
	_ = disabled
	_ = controlled
	_ = expanded
}

func TestAccordionSingleMultipleControlledAndRegistry(t *testing.T) {
	app := newTestApp(t, 640, 620)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 620)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStretch))

	var singleCtrl *fluent.AccordionController
	var singleChanges []string
	items := []fluent.AccordionItem{
		{Header: "One", Body: func(b *wenyi.Element) { kit.Text(b, "Body one", fluent.Body1) }},
		{Header: "Two", Body: func(b *wenyi.Element) { kit.Text(b, "Body two", fluent.Body1) }},
		{Header: "Three", Disabled: true, Body: func(b *wenyi.Element) { kit.Text(b, "Body three", fluent.Body1) }},
	}
	single := kit.Accordion(col, items, fluent.AccordionSingle(), fluent.Width(360),
		fluent.OnAccordionChange(func(index int, expanded bool) {
			if expanded {
				singleChanges = append(singleChanges, "open:"+itoaTest(index))
			} else {
				singleChanges = append(singleChanges, "close:"+itoaTest(index))
			}
		}),
		fluent.AccordionControl(func(c *fluent.AccordionController) { singleCtrl = c }),
		fluent.DebugName("acc.single"))
	multiple := kit.Accordion(col, []fluent.AccordionItem{
		{Header: "A", Expanded: true, Body: func(b *wenyi.Element) { kit.Text(b, "Body A", fluent.Body1) }},
		{Header: "B", Body: func(b *wenyi.Element) { kit.Text(b, "Body B", fluent.Body1) }},
	}, fluent.Width(360), fluent.DebugName("acc.multi"))
	var controlledChanges []string
	controlled := kit.Accordion(col, []fluent.AccordionItem{{Header: "C1"}, {Header: "C2"}},
		fluent.AccordionSingle(), fluent.AccordionControlled(true), fluent.Width(360),
		fluent.OnAccordionChange(func(index int, expanded bool) {
			controlledChanges = append(controlledChanges, itoaTest(index)+":"+boolStr(expanded))
		}),
		fluent.DebugName("acc.controlled"))
	reg, err := app.CreateComponent("fluent.accordion", col, fluent.AccordionProps{
		Items: []fluent.AccordionItem{{Header: "Reg1"}, {Header: "Reg2"}}, DebugName: "reg.accordion",
	})
	if err != nil {
		t.Fatalf("CreateComponent accordion: %v", err)
	}
	commit(t, win)
	if singleCtrl == nil || singleCtrl.Count() != 3 {
		t.Fatalf("single accordion controller = %+v", singleCtrl)
	}
	// Disabled item cannot expand.
	clickElement(t, win, elementByDebugName(t, win, "acc.single.item[2].header"))
	commit(t, win)
	if singleCtrl.Expanded(2) {
		t.Errorf("disabled accordion item expanded")
	}
	// Single mode: opening Two then One closes Two.
	clickElement(t, win, elementByDebugName(t, win, "acc.single.item[1].header"))
	commit(t, win)
	if !singleCtrl.Expanded(1) || !readTree(t, win).hasText("Body two") {
		t.Errorf("single accordion item 1 did not expand")
	}
	clickElement(t, win, elementByDebugName(t, win, "acc.single.item[0].header"))
	commit(t, win)
	if !singleCtrl.Expanded(0) || singleCtrl.Expanded(1) {
		t.Errorf("single accordion expanded = %v/%v, want true/false", singleCtrl.Expanded(0), singleCtrl.Expanded(1))
	}
	tree := readTree(t, win)
	if !tree.hasText("Body one") || tree.hasText("Body two") {
		t.Errorf("single accordion body visibility wrong")
	}
	if len(singleChanges) != 3 || singleChanges[0] != "open:1" || singleChanges[1] != "close:1" || singleChanges[2] != "open:0" {
		t.Errorf("single accordion changes = %v, want [open:1 close:1 open:0]", singleChanges)
	}
	// Multiple mode allows both expanded.
	clickElement(t, win, elementByDebugName(t, win, "acc.multi.item[1].header"))
	commit(t, win)
	tree = readTree(t, win)
	if !tree.hasText("Body A") || !tree.hasText("Body B") {
		t.Errorf("multiple accordion did not keep both bodies open")
	}
	// Controlled accordion click only requests change.
	clickElement(t, win, elementByDebugName(t, win, "acc.controlled.item[0].header"))
	commit(t, win)
	if len(controlledChanges) != 1 || controlledChanges[0] != "0:true" {
		t.Errorf("controlled accordion changes = %v, want [0:true]", controlledChanges)
	}
	if ai, err := elementByDebugName(t, win, "acc.controlled.item[0].header").A11y(); err != nil || ai.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Errorf("controlled accordion item unexpectedly expanded: %+v", ai)
	}
	requireDebugNames(t, readTree(t, win),
		"acc.single", "acc.single.item[0]", "acc.single.item[0].header",
		"acc.multi", "acc.multi.item[0].body", "acc.controlled", "reg.accordion", "reg.accordion.item[1].header")
	if reg.DebugName() != "reg.accordion" {
		t.Errorf("registry accordion debug name = %q", reg.DebugName())
	}
	_ = controlled
	_ = multiple
	_ = single
}

func boolStr(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

func mustTransform(t *testing.T, el *wenyi.Element) [6]float32 {
	t.Helper()
	style, err := el.ComputedStyle()
	if err != nil {
		t.Fatalf("ComputedStyle: %v", err)
	}
	return style.Transform
}
