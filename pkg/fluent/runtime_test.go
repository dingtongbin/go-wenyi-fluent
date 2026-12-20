// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"errors"
	"fmt"
	"math"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func newRuntimeKitApp(t *testing.T) (*wenyi.App, *wenyi.Runtime, *wenyi.Window, *fluent.Kit, *fluent.RuntimeComponents) {
	t.Helper()
	app := newTestApp(t, 720, 480)
	kit := fluent.New()
	rc, err := kit.InstallRuntime(app)
	if err != nil {
		t.Fatalf("InstallRuntime: %v", err)
	}
	win := newTestWindow(t, app, 720, 480)
	return app, app.Runtime(), win, kit, rc
}

func requireStatus(t *testing.T, err error, want wenyi.Status) {
	t.Helper()
	if want == wenyi.StatusOK {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("expected status %s, got nil", want.Name())
	}
	var structured *wenyi.Error
	if errors.As(err, &structured) && structured.Status == want {
		return
	}
	var runtimeErr wenyi.RuntimeError
	if errors.As(err, &runtimeErr) && runtimeErr.Status == want {
		return
	}
	t.Fatalf("error %v is not status %s", err, want.Name())
}

func TestRuntimeInstallDefinitionsAndIsolation(t *testing.T) {
	app := newTestApp(t, 480, 320)
	kit := fluent.New()
	rc, err := kit.InstallRuntime(app)
	if err != nil {
		t.Fatalf("InstallRuntime: %v", err)
	}
	if rc.Kit() != kit || rc.Namespace() != "fluent" || rc.App() != app || rc.Runtime() != app.Runtime() {
		t.Fatalf("runtime components identity mismatch")
	}
	want := []fluent.RuntimeComponent{
		fluent.RuntimeText, fluent.RuntimeButton, fluent.RuntimeIconButton, fluent.RuntimeTextBox, fluent.RuntimeTextArea,
		fluent.RuntimeCheckbox, fluent.RuntimeRadio, fluent.RuntimeSwitch, fluent.RuntimeToggle,
		fluent.RuntimeSlider, fluent.RuntimeProgressBar, fluent.RuntimeSpinner, fluent.RuntimeBadge,
		fluent.RuntimeDivider, fluent.RuntimeCard, fluent.RuntimeSurface, fluent.RuntimeRow,
		fluent.RuntimeColumn, fluent.RuntimeField, fluent.RuntimeInfoBar, fluent.RuntimeTabs,
		fluent.RuntimeDialog, fluent.RuntimeTooltip,
	}
	defs := rc.Definitions()
	if len(defs) != len(want) {
		t.Fatalf("registered %d runtime definitions, want %d", len(defs), len(want))
	}
	seen := make(map[wenyi.ComponentDefID]fluent.RuntimeComponent, len(want))
	for _, component := range want {
		def, ok := rc.Definition(component)
		if !ok || def == 0 {
			t.Fatalf("definition %q missing", component)
		}
		if prior, dup := seen[def]; dup {
			t.Fatalf("definition IDs collide: %q and %q -> %d", prior, component, def)
		}
		seen[def] = component
	}
	info, err := app.Runtime().Info()
	if err != nil {
		t.Fatalf("Info: %v", err)
	}
	if int(info.ComponentDefCount) != len(want) {
		t.Fatalf("ComponentDefCount = %d, want %d", info.ComponentDefCount, len(want))
	}
	if _, err := kit.InstallRuntime(app); err == nil {
		t.Fatalf("duplicate InstallRuntime must fail")
	}
	alt := fluent.New(fluent.WithNamespace("fluent-alt"), fluent.WithPalette(fluent.DarkPalette()))
	altRC, err := alt.InstallRuntime(app)
	if err != nil {
		t.Fatalf("alt InstallRuntime: %v", err)
	}
	if altRC.Namespace() != "fluent-alt" {
		t.Fatalf("alt namespace = %q", altRC.Namespace())
	}
	info, _ = app.Runtime().Info()
	if int(info.ComponentDefCount) != len(want)*2 {
		t.Fatalf("ComponentDefCount after alt = %d, want %d", info.ComponentDefCount, len(want)*2)
	}
	dup := fluent.New(fluent.WithNamespace("fluent-alt"))
	if _, err := dup.InstallRuntime(app); err == nil {
		t.Fatalf("duplicate namespace InstallRuntime must fail")
	}
	info, _ = app.Runtime().Info()
	if int(info.ComponentDefCount) != len(want)*2 {
		t.Fatalf("failed duplicate registration changed def count to %d", info.ComponentDefCount)
	}
}

func TestRuntimePropsUpdatePoliciesAndHandlers(t *testing.T) {
	_, rt, win, _, rc := newRuntimeKitApp(t)
	root := win.Root()
	comps := rt.Components()

	clicks := 0
	button, err := rc.Button(root, 1, "Initial",
		fluent.ButtonSecondary,
		fluent.OnClick(func(*wenyi.Element) { clicks++ }))
	if err != nil {
		t.Fatalf("runtime Button: %v", err)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	tree := readTree(t, win)
	if !tree.hasText("Initial") {
		t.Fatalf("initial button label missing from tree")
	}
	btnRoot, ok := rc.Root(button)
	if !ok || !btnRoot.Valid() {
		t.Fatalf("runtime Button root is not live")
	}
	if err := btnRoot.Activate(); err != nil {
		t.Fatalf("Activate: %v", err)
	}
	if clicks != 1 {
		t.Fatalf("clicks = %d, want 1", clicks)
	}
	rc.ResetStats()
	if err := rc.UpdateProps(button, fluent.RuntimeButton, fluent.ButtonProps{
		Label: "Updated", Appearance: fluent.ButtonPrimary, Size: fluent.SizeMedium,
	}); err != nil {
		t.Fatalf("UpdateProps button: %v", err)
	}
	stats := rc.Stats()
	if stats.SetProps != 1 || stats.Builds != 1 {
		t.Fatalf("batch update stats = %+v, want 1 SetProps and 1 rebuild", stats)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit after update: %v", err)
	}
	tree = readTree(t, win)
	if tree.hasText("Initial") || !tree.hasText("Updated") {
		t.Fatalf("button label did not update through SetProps rebuild")
	}
	newRoot, ok := rc.Root(button)
	if !ok || newRoot == btnRoot || !newRoot.Valid() {
		t.Fatalf("rebuilt Button root was not refreshed")
	}
	if err := newRoot.Activate(); err != nil {
		t.Fatalf("Activate rebuilt: %v", err)
	}
	if clicks != 2 {
		t.Fatalf("rebuilt button handler clicks = %d, want 2", clicks)
	}
	if h := rc.Handlers(button); h.OnClick == nil {
		t.Fatalf("handlers not retained across rebuild")
	}

	// Runtime ButtonProps.AlignStart left-aligns a plain label through the same
	// buildButton path as the direct API.
	aligned, err := rc.Button(root, 100, "Aligned runtime", fluent.ButtonSubtle,
		fluent.AlignStart(), fluent.Width(160))
	if err != nil {
		t.Fatalf("runtime aligned Button: %v", err)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit aligned: %v", err)
	}
	alignedRoot, ok := rc.Root(aligned)
	if !ok || !alignedRoot.Valid() {
		t.Fatalf("runtime aligned Button root is not live")
	}
	alignedRect := layoutOf(t, alignedRoot)
	alignedNode := readTree(t, win).findTextNode("Aligned runtime")
	if alignedNode == nil {
		t.Fatalf("runtime aligned button label missing")
	}
	if wantX := float64(alignedRect.X + 1 + 12); !near(float64(nodeRect(alignedNode).X), wantX, 0.75) {
		t.Errorf("runtime aligned label X = %v, want %v", nodeRect(alignedNode).X, wantX)
	}

	// Text rebuilds with multiple props in one SetProps call.
	textInst, err := rc.Text(root, 2, "Alpha", fluent.Body1)
	if err != nil {
		t.Fatalf("runtime Text: %v", err)
	}
	rc.ResetStats()
	if err := rc.SetProps(textInst, []wenyi.AppValue{
		{Key: fluent.RuntimePropText, Value: wenyi.StringValue("Beta")},
		{Key: fluent.RuntimePropRole, Value: wenyi.StringValue(string(fluent.Subtitle1))},
	}); err != nil {
		t.Fatalf("SetProps text: %v", err)
	}
	stats = rc.Stats()
	if stats.SetProps != 1 || stats.Builds != 1 {
		t.Fatalf("text update stats = %+v, want 1 SetProps and 1 rebuild", stats)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit text: %v", err)
	}
	tree = readTree(t, win)
	if tree.hasText("Alpha") || !tree.hasText("Beta") {
		t.Fatalf("text visual did not update after SetProps rebuild")
	}
	if v, err := comps.GetProp(textInst, fluent.RuntimePropText); err != nil || v.String != "Beta" {
		t.Fatalf("Text prop = %+v err=%v", v, err)
	}

	// TextBox is bind-only: SetProps stores the value without rebuilding; its
	// native root stays stable so a property binding remains attached.
	box, err := rc.TextBox(root, 3, "typed", fluent.Placeholder("Type here"))
	if err != nil {
		t.Fatalf("runtime TextBox: %v", err)
	}
	boxRoot, _ := rc.Root(box)
	rc.ResetStats()
	if err := rc.SetProps(box, []wenyi.AppValue{{Key: fluent.RuntimePropValue, Value: wenyi.StringValue("stored")}}); err != nil {
		t.Fatalf("SetProps bind-only textbox: %v", err)
	}
	stats = rc.Stats()
	if stats.SetProps != 1 || stats.Builds != 0 {
		t.Fatalf("bind-only update stats = %+v, want SetProps 1 and no rebuild", stats)
	}
	if after, _ := rc.Root(box); after != boxRoot || !after.Valid() {
		t.Fatalf("bind-only SetProps replaced the native root")
	}
	if v, _ := comps.GetProp(box, fluent.RuntimePropValue); v.String != "stored" {
		t.Fatalf("bind-only stored prop = %q", v.String)
	}
	if boxRoot.Text() != "typed" {
		t.Fatalf("bind-only SetProps unexpectedly changed native text to %q", boxRoot.Text())
	}

	// RuntimeProps encodes typed props for SetProps/CreateOn and rejects a
	// mismatched struct type.
	values, err := fluent.RuntimeProps(fluent.RuntimeBadge, fluent.BadgeProps{Text: "Hi", Color: fluent.BadgeSuccess})
	if err != nil || len(values) == 0 {
		t.Fatalf("RuntimeProps badge = %d err=%v", len(values), err)
	}
	if _, err := fluent.RuntimeProps(fluent.RuntimeBadge, fluent.ButtonProps{}); err == nil {
		t.Fatalf("RuntimeProps accepted mismatched props type")
	}
	if err := rc.SetProps(textInst, values); err == nil {
		t.Fatalf("SetProps accepted badge keys on a Text instance")
	}
}

func TestRuntimeStoreBindingsTransactionsAndCoarseAudit(t *testing.T) {
	_, rt, win, _, rc := newRuntimeKitApp(t)
	root := win.Root()
	store := rt.Store()

	const (
		keyName     uint64 = 1
		keyWelcome  uint64 = 2
		keyQuota    uint64 = 3
		keyProgress uint64 = 4
	)
	slice, err := store.CreateSlice(wenyi.SliceDesc{
		ID: 0x7001, Scope: wenyi.StoreScopeApp, Name: "fluent.runtime.audit",
		Fields: []wenyi.FieldSpec{
			{Key: keyName, Kind: wenyi.KindString, Name: "name"},
			{Key: keyWelcome, Kind: wenyi.KindBool, Name: "welcome"},
			{Key: keyQuota, Kind: wenyi.KindFloat64, Name: "quota"},
			{Key: keyProgress, Kind: wenyi.KindFloat64, Name: "progress"},
		},
	})
	if err != nil {
		t.Fatalf("CreateSlice: %v", err)
	}
	for _, entry := range []wenyi.AppValue{
		{Key: keyName, Value: wenyi.StringValue("Ada")},
		{Key: keyWelcome, Value: wenyi.BoolValue(true)},
		{Key: keyQuota, Value: wenyi.FloatValue(62)},
		{Key: keyProgress, Value: wenyi.FloatValue(0.25)},
	} {
		if err := store.Set(slice, entry.Key, entry.Value); err != nil {
			t.Fatalf("store init: %v", err)
		}
	}

	box, err := rc.TextBox(root, 11, "seed")
	if err != nil {
		t.Fatalf("runtime TextBox: %v", err)
	}
	boxRoot, _ := rc.Root(box)
	if _, err := rc.BindSlice(box, wenyi.PropText, slice, keyName, 0); err != nil {
		t.Fatalf("BindSlice textbox: %v", err)
	}
	if got := boxRoot.Text(); got != "Ada" {
		t.Fatalf("initial bound input text = %q, want Ada", got)
	}

	summarySel, err := store.CreateSelector(wenyi.SelectorDesc{
		ID: 0x7002, Name: "fluent.runtime.summary",
		Dependencies: []wenyi.SelectorDep{{Slice: slice, Key: keyName}, {Slice: slice, Key: keyWelcome}},
		Compute: func() (wenyi.Value, error) {
			name, err := store.Get(slice, keyName)
			if err != nil {
				return wenyi.Value{}, err
			}
			welcome, err := store.Get(slice, keyWelcome)
			if err != nil {
				return wenyi.Value{}, err
			}
			return wenyi.StringValue(fmt.Sprintf("Hello, %s (welcome=%v)", name.String, welcome.Bool)), nil
		},
	})
	if err != nil {
		t.Fatalf("CreateSelector: %v", err)
	}
	summary, err := rc.Text(root, 12, "stale")
	if err != nil {
		t.Fatalf("runtime summary Text: %v", err)
	}
	summaryRoot, _ := rc.Root(summary)
	if _, err := rc.BindSelector(summary, wenyi.PropText, summarySel, 0); err != nil {
		t.Fatalf("BindSelector: %v", err)
	}
	if got := summaryRoot.Text(); got != "Hello, Ada (welcome=true)" {
		t.Fatalf("initial bound summary = %q", got)
	}

	onChangeCalls, onChangeWrites := 0, 0
	check, err := rc.Checkbox(root, 13, "Welcome", false, fluent.OnChange(func(v bool) {
		onChangeCalls++
		stored, err := store.Get(slice, keyWelcome)
		if err != nil || stored.Bool == v {
			return
		}
		onChangeWrites++
		_ = store.Transaction(func(tx *wenyi.StoreTx) error {
			return tx.Set(slice, keyWelcome, wenyi.BoolValue(v))
		})
	}))
	if err != nil {
		t.Fatalf("runtime Checkbox: %v", err)
	}
	checkRoot, _ := rc.Root(check)
	if _, err := rc.BindSlice(check, wenyi.PropChecked, slice, keyWelcome, 0); err != nil {
		t.Fatalf("BindSlice checkbox: %v", err)
	}
	if !checkRoot.Checked() {
		t.Fatalf("bound checkbox not checked")
	}

	progress, err := rc.ProgressBar(root, 14, 0.01, fluent.ProgressThicknessLarge)
	if err != nil {
		t.Fatalf("runtime ProgressBar: %v", err)
	}
	progressRoot, _ := rc.Root(progress)
	if _, err := rc.BindSlice(progress, wenyi.PropProgress, slice, keyProgress, 0); err != nil {
		t.Fatalf("BindSlice progressbar: %v", err)
	}
	if got := progressRoot.Progress(); math.Abs(got-0.25) > 1e-6 {
		t.Fatalf("initial bound progress = %v, want 0.25", got)
	}

	sliderCalls, sliderWrites := 0, 0
	slider, err := rc.Slider(root, 15, 1, fluent.Min(0), fluent.Max(100), fluent.Step(1), fluent.Width(200),
		fluent.OnValueChange(func(v float64) {
			sliderCalls++
			stored, err := store.Get(slice, keyQuota)
			if err != nil || stored.Float64 == v {
				return
			}
			sliderWrites++
			_ = store.Transaction(func(tx *wenyi.StoreTx) error {
				return tx.Set(slice, keyQuota, wenyi.FloatValue(v))
			})
		}))
	if err != nil {
		t.Fatalf("runtime Slider: %v", err)
	}
	sliderRoot, _ := rc.Root(slider)
	if _, err := rc.BindSlice(slider, wenyi.PropValue, slice, keyQuota, 0); err != nil {
		t.Fatalf("BindSlice slider: %v", err)
	}
	if got := sliderRoot.FloatValue(); math.Abs(got-62) > 1e-6 {
		t.Fatalf("initial bound slider = %v, want 62", got)
	}
	// Initial bindings applied 62/false -> true and fired native change events
	// once; reset counters before measuring the store transaction commit.
	onChangeCalls, onChangeWrites, sliderCalls, sliderWrites = 0, 0, 0, 0

	// One transaction updates all four store keys. Native bindings apply the
	// new properties inside the commit: zero Go SetProps calls, zero rebuilds,
	// zero reconciliation, zero rebinding. The checkbox and slider native
	// value/toggle events reach their coarse handlers, which observe that the
	// store already holds the committed values and perform no mutation.
	rc.ResetStats()
	if err := store.Transaction(func(tx *wenyi.StoreTx) error {
		if err := tx.Set(slice, keyName, wenyi.StringValue("Grace")); err != nil {
			return err
		}
		if err := tx.Set(slice, keyWelcome, wenyi.BoolValue(false)); err != nil {
			return err
		}
		if err := tx.Set(slice, keyQuota, wenyi.FloatValue(75)); err != nil {
			return err
		}
		return tx.Set(slice, keyProgress, wenyi.FloatValue(0.5))
	}); err != nil {
		t.Fatalf("transaction: %v", err)
	}
	if got := boxRoot.Text(); got != "Grace" {
		t.Fatalf("bound input after transaction = %q", got)
	}
	if got := summaryRoot.Text(); got != "Hello, Grace (welcome=false)" {
		t.Fatalf("selector-bound summary = %q", got)
	}
	if checkRoot.Checked() {
		t.Fatalf("bound checkbox did not uncheck")
	}
	if got := progressRoot.Progress(); math.Abs(got-0.5) > 1e-6 {
		t.Fatalf("bound progress = %v, want 0.5", got)
	}
	if got := sliderRoot.FloatValue(); math.Abs(got-75) > 1e-6 {
		t.Fatalf("bound slider = %v, want 75", got)
	}
	stats := rc.Stats()
	if stats.SetProps != 0 || stats.Builds != 0 || stats.ReconcileChildren != 0 ||
		stats.BindSlice != 0 || stats.BindSelector != 0 {
		t.Fatalf("state-driven binding commit used Go sync ops: %+v", stats)
	}
	if stats.Callbacks != 2 {
		t.Fatalf("native bound checkbox/slider events reached %d callbacks, want 2", stats.Callbacks)
	}
	if onChangeCalls != 1 || onChangeWrites != 0 || sliderCalls != 1 || sliderWrites != 0 {
		t.Fatalf("bound events caused writes: checkbox calls=%d writes=%d slider calls=%d writes=%d",
			onChangeCalls, onChangeWrites, sliderCalls, sliderWrites)
	}

	// User toggles: native action flips checked; the handler writes the store,
	// and the binding re-applies the same value without a feedback loop.
	rc.ResetStats()
	if err := checkRoot.Toggle(); err != nil {
		t.Fatalf("checkbox Toggle: %v", err)
	}
	if got, _ := store.Get(slice, keyWelcome); !got.Bool {
		t.Fatalf("toggle did not update store welcome")
	}
	if onChangeWrites != 1 || rc.Stats().SetProps != 0 || rc.Stats().BindSlice != 0 {
		t.Fatalf("toggle transaction path = writes %d stats %+v", onChangeWrites, rc.Stats())
	}
	// User slider change: the coarse handler writes the store in a transaction.
	if err := sliderRoot.SetFloatValue(80); err != nil {
		t.Fatalf("slider SetFloatValue: %v", err)
	}
	if got, _ := store.Get(slice, keyQuota); math.Abs(got.Float64-80) > 1e-6 {
		t.Fatalf("slider handler store quota = %v", got.Float64)
	}
	if sliderWrites != 1 {
		t.Fatalf("slider writes = %d, want 1", sliderWrites)
	}
}

func TestRuntimeKeyedReconcileBatch(t *testing.T) {
	_, rt, win, _, rc := newRuntimeKitApp(t)
	root := win.Root()
	comps := rt.Components()

	row, err := rc.Row(root, 1, fluent.Gap(4), fluent.AlignItems(wenyi.AlignCenter))
	if err != nil {
		t.Fatalf("runtime Row: %v", err)
	}
	badgeProps := func(text string) []wenyi.AppValue {
		values, err := fluent.RuntimeProps(fluent.RuntimeBadge, fluent.BadgeProps{
			Text: text, Color: fluent.BadgeBrand, Appearance: fluent.BadgeTint,
		})
		if err != nil {
			t.Fatalf("RuntimeProps badge: %v", err)
		}
		return values
	}
	rc.ResetStats()
	if err := rc.ReconcileChildren(row, []fluent.RuntimeChild{
		{Component: fluent.RuntimeBadge, Key: 11, Props: badgeProps("Eleven")},
		{Component: fluent.RuntimeBadge, Key: 22, Props: badgeProps("TwentyTwo")},
		{Component: fluent.RuntimeBadge, Key: 33, Props: badgeProps("ThirtyThree")},
	}); err != nil {
		t.Fatalf("ReconcileChildren create: %v", err)
	}
	static := rc.Stats()
	if static.ReconcileChildren != 1 || static.Builds != 3 {
		t.Fatalf("initial reconcile stats = %+v, want 1 call and 3 builds", static)
	}
	id11, err := comps.FindChild(row, 11)
	if err != nil || id11 == 0 {
		t.Fatalf("FindChild 11: %v", err)
	}
	id22, _ := comps.FindChild(row, 22)
	id33, _ := comps.FindChild(row, 33)
	if id11 == id22 || id22 == id33 || id11 == id33 {
		t.Fatalf("keyed children share identity")
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	tree := readTree(t, win)
	for _, want := range []string{"Eleven", "TwentyTwo", "ThirtyThree"} {
		if !tree.hasText(want) {
			t.Fatalf("tree missing reconciled badge %q", want)
		}
	}

	// Reorder retained keys, update props, add key 44 and remove key 22 in one
	// native batch call.
	rc.ResetStats()
	if err := rc.ReconcileChildren(row, []fluent.RuntimeChild{
		{Component: fluent.RuntimeBadge, Key: 33, Props: badgeProps("ThirtyThree2")},
		{Component: fluent.RuntimeBadge, Key: 11, Props: badgeProps("Eleven2")},
		{Component: fluent.RuntimeBadge, Key: 44, Props: badgeProps("FortyFour")},
	}); err != nil {
		t.Fatalf("ReconcileChildren update: %v", err)
	}
	stats := rc.Stats()
	if stats.ReconcileChildren != 1 {
		t.Fatalf("reconcile calls = %d, want 1", stats.ReconcileChildren)
	}
	if got, err := comps.FindChild(row, 11); err != nil || got != id11 {
		t.Fatalf("retained key 11 identity changed: %d err=%v", got, err)
	}
	if got, err := comps.FindChild(row, 33); err != nil || got != id33 {
		t.Fatalf("retained key 33 identity changed: %d err=%v", got, err)
	}
	id44, err := comps.FindChild(row, 44)
	if err != nil || id44 == 0 {
		t.Fatalf("new key 44 missing: %v", err)
	}
	if _, err := comps.FindChild(row, 22); err == nil {
		t.Fatalf("removed key 22 still found")
	} else {
		requireStatus(t, err, wenyi.StatusNotFound)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit updated: %v", err)
	}
	tree = readTree(t, win)
	for _, want := range []string{"Eleven2", "ThirtyThree2", "FortyFour"} {
		if !tree.hasText(want) {
			t.Fatalf("tree missing updated badge %q", want)
		}
	}
	if tree.findTextNode("TwentyTwo") != nil || tree.findTextNode("Eleven") != nil ||
		tree.findTextNode("ThirtyThree") != nil {
		t.Fatalf("tree retained stale badge text")
	}

	// Duplicate keys reject with ALREADY_EXISTS and do not increment the
	// ReconcileChildren counter or mutate identities.
	rc.ResetStats()
	dup := []fluent.RuntimeChild{
		{Component: fluent.RuntimeBadge, Key: 44, Props: badgeProps("A")},
		{Component: fluent.RuntimeBadge, Key: 44, Props: badgeProps("B")},
	}
	requireStatus(t, rc.ReconcileChildren(row, dup), wenyi.StatusAlreadyExists)
	if stats := rc.Stats(); stats.ReconcileChildren != 0 {
		t.Fatalf("failed reconcile counted as a call: %+v", stats)
	}
	if got, _ := comps.FindChild(row, 44); got != id44 {
		t.Fatalf("failed reconcile mutated key 44: %d", got)
	}

	// Destroying the parent destroys keyed children and their Go metadata.
	if err := rc.Destroy(row); err != nil {
		t.Fatalf("Destroy row: %v", err)
	}
	if _, ok := rc.Root(id11); ok {
		t.Fatalf("destroyed child still has runtime metadata")
	}
	if _, err := comps.FindChild(row, 11); err == nil {
		t.Fatalf("destroyed parent still resolves child")
	}
}

func TestRuntimeTabsStateEffectsDialogContextAndSlots(t *testing.T) {
	_, rt, win, kit, rc := newRuntimeKitApp(t)
	root := win.Root()
	comps := rt.Components()
	store := rt.Store()

	// Tabs: local state preserves the selected index and owner-thread effects
	// run from dependent state changes.
	var selected []int
	var builds int
	items := []fluent.TabItem{
		{Label: "One", Content: func(panel *wenyi.Element) {
			builds++
			_ = kit.Text(panel, "Panel one", fluent.Body1)
		}},
		{Label: "Two", Content: func(panel *wenyi.Element) {
			builds++
			_ = kit.Text(panel, "Panel two", fluent.Body1)
		}},
	}
	tabs, err := rc.Tabs(root, 3, items,
		fluent.SelectTab(0),
		fluent.OnTabSelect(func(i int) { selected = append(selected, i) }))
	if err != nil {
		t.Fatalf("runtime Tabs: %v", err)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit tabs: %v", err)
	}
	if !readTree(t, win).hasText("Panel one") {
		t.Fatalf("initial tab panel missing")
	}
	var effectEvents []string
	effect, err := comps.AddEffect(tabs, []uint64{fluent.RuntimeStateTabIndex},
		func(_ wenyi.ComponentInstance, phase wenyi.EffectPhase, _ wenyi.Effect) error {
			if phase == wenyi.EffectPhaseCleanup {
				effectEvents = append(effectEvents, "cleanup")
			} else {
				effectEvents = append(effectEvents, "run")
			}
			return nil
		})
	if err != nil {
		t.Fatalf("AddEffect: %v", err)
	}
	if len(effectEvents) != 1 || effectEvents[0] != "run" {
		t.Fatalf("initial effect events = %v", effectEvents)
	}
	if err := rc.SelectTab(tabs, 1); err != nil {
		t.Fatalf("SelectTab: %v", err)
	}
	if len(selected) != 1 || selected[0] != 1 {
		t.Fatalf("OnTabSelect calls = %v, want [1]", selected)
	}
	if v, err := rc.GetState(tabs, fluent.RuntimeStateTabIndex); err != nil || v.Int64 != 1 {
		t.Fatalf("Tabs local state = %+v err=%v, want 1", v, err)
	}
	if len(effectEvents) != 3 || effectEvents[1] != "cleanup" || effectEvents[2] != "run" {
		t.Fatalf("effect events after SelectTab = %v, want run cleanup run", effectEvents)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit tab switch: %v", err)
	}
	tree := readTree(t, win)
	if !tree.hasText("Panel two") || tree.hasText("Panel one") {
		t.Fatalf("tab panel did not switch lazily")
	}
	// Explicit rebuild preserves local state and effects.
	rc.ResetStats()
	if err := rc.RequestRebuild(tabs); err != nil {
		t.Fatalf("RequestRebuild tabs: %v", err)
	}
	if rc.Stats().Builds < 1 {
		t.Fatalf("RequestRebuild did not rebuild")
	}
	if v, err := rc.GetState(tabs, fluent.RuntimeStateTabIndex); err != nil || v.Int64 != 1 {
		t.Fatalf("Tabs state lost on rebuild: %+v err=%v", v, err)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit rebuilt tabs: %v", err)
	}
	if !readTree(t, win).hasText("Panel two") {
		t.Fatalf("rebuilt tabs lost selected panel")
	}
	if err := comps.RemoveEffect(tabs, effect); err != nil {
		t.Fatalf("RemoveEffect: %v", err)
	}
	if effectEvents[len(effectEvents)-1] != "cleanup" {
		t.Fatalf("RemoveEffect did not run cleanup: %v", effectEvents)
	}

	// Dialog: context provider for descendants and open state bound to a store
	// slice.
	var confirmCalls, cancelCalls int
	dialog, err := rc.Dialog(root, 4, "Title", "Message",
		fluent.DialogBody(func(body *wenyi.Element) {
			_ = kit.Text(body, "Dialog body copy", fluent.Body1)
		}),
		fluent.OnConfirm(func(*wenyi.Element) { confirmCalls++ }),
		fluent.OnCancel(func(*wenyi.Element) { cancelCalls++ }),
	)
	if err != nil {
		t.Fatalf("runtime Dialog: %v", err)
	}
	ctxVal, err := comps.GetContext(dialog, fluent.RuntimeContextDialog)
	if err != nil || ctxVal.Kind != wenyi.KindBool || !ctxVal.Bool {
		t.Fatalf("dialog context = %+v err=%v, want true", ctxVal, err)
	}
	dialogRoot, ok := rc.Root(dialog)
	if !ok || !dialogRoot.Valid() {
		t.Fatalf("dialog root missing")
	}
	if dialogRoot.Open() {
		t.Fatalf("dialog should start closed")
	}
	openSlice, err := store.CreateSlice(wenyi.SliceDesc{
		ID: 0x7101, Scope: wenyi.StoreScopeApp, Name: "fluent.runtime.dialog-open",
		Fields: []wenyi.FieldSpec{{Key: 1, Kind: wenyi.KindBool, Name: "open"}},
	})
	if err != nil {
		t.Fatalf("CreateSlice dialog: %v", err)
	}
	if err := store.Set(openSlice, 1, wenyi.BoolValue(false)); err != nil {
		t.Fatal(err)
	}
	if _, err := rc.BindSlice(dialog, wenyi.PropOpen, openSlice, 1, 0); err != nil {
		t.Fatalf("BindSlice dialog open: %v", err)
	}
	if err := store.Set(openSlice, 1, wenyi.BoolValue(true)); err != nil {
		t.Fatalf("store open true: %v", err)
	}
	if !dialogRoot.Open() {
		t.Fatalf("bound dialog did not open")
	}
	if state, err := rc.GetState(dialog, fluent.RuntimeStateDialogOpen); err != nil || !state.Bool {
		t.Fatalf("dialog local open state = %+v err=%v, want true", state, err)
	}
	if err := store.Set(openSlice, 1, wenyi.BoolValue(false)); err != nil {
		t.Fatalf("store open false: %v", err)
	}
	if dialogRoot.Open() {
		t.Fatalf("bound dialog did not close")
	}
	if state, err := rc.GetState(dialog, fluent.RuntimeStateDialogOpen); err != nil || state.Bool {
		t.Fatalf("dialog local open state = %+v err=%v, want false", state, err)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit dialog: %v", err)
	}
	if !readTree(t, win).hasText("Dialog body copy") {
		t.Fatalf("dialog body content missing")
	}
	// Coarse dialog handlers remain reachable through the runtime handlers and
	// native confirm/cancel buttons dispatch through them.
	handlers := rc.Handlers(dialog)
	if handlers.OnConfirm == nil || handlers.OnCancel == nil {
		t.Fatalf("dialog handlers missing")
	}
	handlers.OnConfirm(dialogRoot)
	handlers.OnCancel(dialogRoot)
	if confirmCalls != 1 || cancelCalls != 1 {
		t.Fatalf("dialog callbacks confirm=%d cancel=%d", confirmCalls, cancelCalls)
	}

	// Descendant definition requiring RuntimeContextDialog resolves the
	// ancestor dialog provider.
	consumerDef, err := comps.RegisterDefinition(wenyi.ComponentDefDesc{
		ID: 0x7102, Name: "test.dialog-consumer",
		Build: func(ctx wenyi.ComponentBuildContext) (*wenyi.Element, error) {
			v, err := comps.GetContext(ctx.Instance, fluent.RuntimeContextDialog)
			if err != nil {
				return nil, err
			}
			parent := ctx.ParentElement()
			if !parent.Valid() {
				return nil, parent.Err()
			}
			el := wenyi.NewText(parent, fmt.Sprintf("in-dialog=%v", v.Bool),
				wenyi.NewStyle().Width(160).Height(20), wenyi.NewTextStyle().Size(12))
			return el, el.Err()
		},
	})
	if err != nil {
		t.Fatalf("RegisterDefinition consumer: %v", err)
	}
	if err := comps.RequireContext(consumerDef, []wenyi.FieldSpec{
		{Key: fluent.RuntimeContextDialog, Kind: wenyi.KindBool, Name: "in_dialog"},
	}); err != nil {
		t.Fatalf("RequireContext consumer: %v", err)
	}
	consumer, err := comps.CreateInstance(wenyi.ComponentInstanceDesc{
		Definition: consumerDef, ParentInstance: dialog, SceneContext: rt.Context(),
	})
	if err != nil {
		t.Fatalf("create context consumer: %v", err)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit consumer: %v", err)
	}
	if !readTree(t, win).hasText("in-dialog=true") {
		t.Fatalf("dialog context consumer did not resolve true")
	}
	if err := comps.DestroyInstance(consumer); err != nil {
		t.Fatalf("destroy consumer: %v", err)
	}

	// Card declares header/body/footer slots; attach/get/detach operate on a
	// native component handle in the card scene context.
	card, err := rc.Card(root, 5, fluent.CardFilled, fluent.SizeMedium, fluent.Padding(12), fluent.Gap(4))
	if err != nil {
		t.Fatalf("runtime Card: %v", err)
	}
	cardRoot, _ := rc.Root(card)
	badge := wenyi.NewBadge(cardRoot, "slot-node", wenyi.NewStyle().Height(20), wenyi.NewTextStyle().Size(12))
	if badge.Err() != nil {
		t.Fatalf("NewBadge: %v", badge.Err())
	}
	if err := comps.AttachSlot(card, fluent.RuntimeSlotHeader, badge.Handle()); err != nil {
		t.Fatalf("AttachSlot header: %v", err)
	}
	if got, err := comps.GetSlot(card, fluent.RuntimeSlotHeader); err != nil || got != badge.Handle() {
		t.Fatalf("GetSlot header = %d err=%v", got, err)
	}
	if err := comps.DetachSlot(card, fluent.RuntimeSlotHeader); err != nil {
		t.Fatalf("DetachSlot header: %v", err)
	}
	requireStatus(t, func() error { _, err := comps.GetSlot(card, fluent.RuntimeSlotHeader); return err }(), wenyi.StatusNotFound)

	// Destroy cleans runtime metadata and rejects stale roots.
	if err := rc.Destroy(tabs); err != nil {
		t.Fatalf("Destroy tabs: %v", err)
	}
	if _, ok := rc.Root(tabs); ok {
		t.Fatalf("destroyed tabs instance still has root metadata")
	}
	requireStatus(t, func() error {
		_, err := comps.FindChild(0, 0)
		return err
	}(), wenyi.StatusInvalidArgument)
}
