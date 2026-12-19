// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dingtongbin/go-wenyi"
	fluent "github.com/dingtongbin/go-wenyi-fluent"
)

func galleryTestLibrary() string {
	if p := os.Getenv("WENYI_LIBRARY"); p != "" {
		return p
	}
	const dev = `D:\code\wenyi\build\shared\libwenyi.dll`
	if _, err := os.Stat(dev); err == nil {
		return dev
	}
	return ""
}

func newGalleryTestApp(t *testing.T, width, height int) *wenyi.App {
	t.Helper()
	app, err := wenyi.NewApp(wenyi.AppOptions{
		Width: width, Height: height, Headless: true, Renderer: wenyi.RendererSoftware,
		LibraryPath: galleryTestLibrary(),
	})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	t.Cleanup(app.Close)
	return app
}

func newGalleryTestEnv(t *testing.T, opts options) (*gallery, *wenyi.Window) {
	t.Helper()
	if opts.width <= 0 {
		opts.width = 1200
	}
	if opts.height <= 0 {
		opts.height = 840
	}
	opts.headless = true
	app := newGalleryTestApp(t, opts.width, opts.height)
	g, err := newGallery(app, opts)
	if err != nil {
		t.Fatalf("newGallery: %v", err)
	}
	win, err := app.NewWindow(wenyi.WindowOptions{
		Title: "gallery-test", Width: opts.width, Height: opts.height,
	})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	if err := g.start(win); err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	return g, win
}

type treeDump struct {
	Nodes []map[string]any `json:"nodes"`
}

func dumpTree(t *testing.T, win *wenyi.Window) treeDump {
	t.Helper()
	raw, err := win.DumpTree()
	if err != nil {
		t.Fatalf("DumpTree: %v", err)
	}
	var tree treeDump
	if err := json.Unmarshal([]byte(raw), &tree); err != nil {
		t.Fatalf("decode tree: %v", err)
	}
	return tree
}

func treeHasText(tree treeDump, want string) bool {
	for _, node := range tree.Nodes {
		if text, ok := node["text"].(string); ok && text == want {
			return true
		}
	}
	return false
}

func collectTexts(tree treeDump) []string {
	out := make([]string, 0, 64)
	for _, node := range tree.Nodes {
		if text, ok := node["text"].(string); ok && text != "" {
			out = append(out, text)
		}
	}
	return out
}

func commitTree(t *testing.T, win *wenyi.Window) treeDump {
	t.Helper()
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	return dumpTree(t, win)
}

func mustRoot(t *testing.T, g *gallery, inst wenyi.ComponentInstance) *wenyi.Element {
	t.Helper()
	root, ok := g.rtc.Root(inst)
	if !ok || !root.Valid() {
		t.Fatalf("runtime component %d has no live root", inst)
	}
	return root
}

func capturePixel(t *testing.T, win *wenyi.Window, x, y int) wenyi.Color {
	t.Helper()
	path := filepath.Join(t.TempDir(), "gallery.bmp")
	if err := win.CaptureBMP(path); err != nil {
		t.Fatalf("CaptureBMP: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read capture: %v", err)
	}
	if len(data) < 54 || data[0] != 'B' || data[1] != 'M' {
		t.Fatalf("not a BMP")
	}
	offset := int(binary.LittleEndian.Uint32(data[10:14]))
	width := int(int32(binary.LittleEndian.Uint32(data[18:22])))
	height := int(int32(binary.LittleEndian.Uint32(data[22:26])))
	bpp := int(binary.LittleEndian.Uint16(data[28:30]))
	topDown := false
	if height < 0 {
		topDown = true
		height = -height
	}
	if x < 0 || y < 0 || x >= width || y >= height {
		t.Fatalf("pixel (%d,%d) outside %dx%d", x, y, width, height)
	}
	stride := ((width*bpp + 31) / 32) * 4
	row := y
	if !topDown {
		row = height - 1 - y
	}
	off := offset + row*stride + x*(bpp/8)
	if bpp == 32 {
		return wenyi.RGBA(data[off+2], data[off+1], data[off], data[off+3])
	}
	return wenyi.RGBA(data[off+2], data[off+1], data[off], 255)
}

func colorNear(a, b wenyi.Color, tol int) bool {
	diff := func(x, y uint8) int {
		d := int(x) - int(y)
		if d < 0 {
			return -d
		}
		return d
	}
	return diff(a.R, b.R) <= tol && diff(a.G, b.G) <= tol && diff(a.B, b.B) <= tol && diff(a.A, b.A) <= tol
}

func TestGalleryRuntimeBindingsAndCoarseAudit(t *testing.T) {
	g, win := newGalleryTestEnv(t, options{tab: 0})
	tree := dumpTree(t, win)
	for _, want := range []string{
		"Profile", "Display name *", "Ada Lovelace", "Email",
		"Welcome message", "Comfortable", "Compact", "Notifications", "Small switch",
		"Storage quota", "62%", "Live preview", "Hello, Ada Lovelace!",
		"webLightTheme", "New", "Synced", "Beta", "Alert", "Draft", "8",
	} {
		if !treeHasText(tree, want) {
			t.Errorf("initial tree missing text %q", want)
		}
	}
	info, err := g.rt.Info()
	if err != nil {
		t.Fatalf("Info: %v", err)
	}
	if len(g.view.bindings) == 0 || int(info.BindingCount) != len(g.view.bindings) {
		t.Fatalf("runtime BindingCount=%d, view bindings=%d", info.BindingCount, len(g.view.bindings))
	}
	if _, ok := g.rtc.Definition(fluent.RuntimeButton); !ok {
		t.Fatalf("button runtime definition missing")
	}

	// One transaction updates many keys. Native bindings apply every bound
	// property inside the runtime commit with zero Go SetProps/rebuilds,
	// zero reconciliation and zero binding churn. Bound control events reach
	// their coarse handlers, which observe the committed values and perform no
	// writes (status stays exactly what the transaction set).
	g.rtc.ResetStats()
	if err := g.store.Transaction(func(tx *wenyi.StoreTx) error {
		if err := tx.Set(g.slice, keyName, wenyi.StringValue("Grace Hopper")); err != nil {
			return err
		}
		if err := tx.Set(g.slice, keyQuota, wenyi.FloatValue(75)); err != nil {
			return err
		}
		if err := tx.Set(g.slice, keyWelcome, wenyi.BoolValue(false)); err != nil {
			return err
		}
		if err := tx.Set(g.slice, keyDensity, wenyi.IntValue(1)); err != nil {
			return err
		}
		if err := tx.Set(g.slice, keyNotifications, wenyi.BoolValue(false)); err != nil {
			return err
		}
		if err := tx.Set(g.slice, keyStepProgress, wenyi.FloatValue(0.46)); err != nil {
			return err
		}
		if err := tx.Set(g.slice, keyUpdateProgress, wenyi.FloatValue(0.5)); err != nil {
			return err
		}
		return tx.Set(g.slice, keyStatus, wenyi.StringValue("Synced by test"))
	}); err != nil {
		t.Fatalf("transaction: %v", err)
	}
	stats := g.rtc.Stats()
	if stats.SetProps != 0 || stats.Builds != 0 || stats.ReconcileChildren != 0 ||
		stats.BindSlice != 0 || stats.BindSelector != 0 {
		t.Fatalf("state transaction used Go sync operations: %+v", stats)
	}
	if stats.Callbacks == 0 {
		t.Fatalf("expected bound checkbox/radio/switch/slider native events to reach coarse handlers")
	}
	if got := mustRoot(t, g, g.view.nameInput).Text(); got != "Grace Hopper" {
		t.Fatalf("bound name input = %q", got)
	}
	if got := mustRoot(t, g, g.view.previewTitle).Text(); got != "Hello, Grace Hopper!" {
		t.Fatalf("selector-bound preview title = %q", got)
	}
	if mustRoot(t, g, g.view.previewTitle).Visible() {
		t.Fatalf("preview title should be hidden after welcome=false binding")
	}
	if got := mustRoot(t, g, g.view.quotaSlider).FloatValue(); math.Abs(got-75) > 1e-6 {
		t.Fatalf("bound quota slider = %v, want 75", got)
	}
	if got := mustRoot(t, g, g.view.quotaPctText).Text(); got != "75%" {
		t.Fatalf("bound quota percent = %q", got)
	}
	if got := mustRoot(t, g, g.view.syncProgress).Progress(); math.Abs(got-0.75) > 1e-6 {
		t.Fatalf("bound sync progress = %v, want 0.75", got)
	}
	if mustRoot(t, g, g.view.comfortRadio).Checked() || !mustRoot(t, g, g.view.compactRadio).Checked() {
		t.Fatalf("selector-bound radio state did not follow density=1")
	}
	if mustRoot(t, g, g.view.notifySwitch).Checked() {
		t.Fatalf("bound notifications switch did not follow store false")
	}
	if mustRoot(t, g, g.view.welcomeCheck).Checked() {
		t.Fatalf("bound welcome checkbox did not follow store false")
	}
	if got := mustRoot(t, g, g.view.statusText).Text(); got != "Synced by test" {
		t.Fatalf("status text was overwritten by binding callbacks: %q", got)
	}
	// Feedback panel is not active; its bindings live in the lazily built panel.
	if g.sliceString(keyStatus) != "Synced by test" {
		t.Fatalf("status store changed unexpectedly: %q", g.sliceString(keyStatus))
	}

	// Rendering frames without state changes performs no Go component writes or
	// rebuilds: the runtime loop and bindings own the commit path.
	g.rtc.ResetStats()
	if err := win.Run(wenyi.RunOptions{MaxFrames: 3}); err != nil {
		t.Fatalf("Run frames: %v", err)
	}
	stats = g.rtc.Stats()
	if stats.SetProps != 0 || stats.Builds != 0 || stats.ReconcileChildren != 0 ||
		stats.BindSlice != 0 || stats.BindSelector != 0 {
		t.Fatalf("idle frames performed Go sync operations: %+v", stats)
	}
}

func TestGalleryInteractionsBindingsAndDialog(t *testing.T) {
	g, win := newGalleryTestEnv(t, options{tab: 0})
	comps := g.rt.Components()

	// Slider interaction: native value change -> coarse callback -> store
	// transaction -> native property bindings.
	slider := mustRoot(t, g, g.view.quotaSlider)
	if err := slider.SetFloatValue(80); err != nil {
		t.Fatalf("slider SetFloatValue: %v", err)
	}
	if got := g.sliceFloat(keyQuota); math.Abs(got-80) > 1e-6 {
		t.Fatalf("store quota after slider interaction = %v, want 80", got)
	}
	if got := g.sliceString(keyStatus); got != "Storage quota set to 80%" {
		t.Fatalf("slider status = %q", got)
	}
	if got := mustRoot(t, g, g.view.quotaPctText).Text(); got != "80%" {
		t.Fatalf("quota percent after slider = %q", got)
	}
	if got := mustRoot(t, g, g.view.syncProgress).Progress(); math.Abs(got-0.8) > 1e-6 {
		t.Fatalf("sync progress after slider = %v", got)
	}

	// Checkbox interaction toggles store and visibility binding.
	if err := mustRoot(t, g, g.view.welcomeCheck).Toggle(); err != nil {
		t.Fatalf("welcome Toggle: %v", err)
	}
	if g.sliceBool(keyWelcome) || g.sliceString(keyStatus) != "Welcome message hidden" {
		t.Fatalf("welcome toggle store welcome=%v status=%q", g.sliceBool(keyWelcome), g.sliceString(keyStatus))
	}
	if mustRoot(t, g, g.view.previewTitle).Visible() {
		t.Fatalf("preview title visible after unchecking welcome")
	}

	// Radio interaction updates density through the store and selector bindings.
	if err := mustRoot(t, g, g.view.compactRadio).Toggle(); err != nil {
		t.Fatalf("compact radio Toggle: %v", err)
	}
	if g.sliceInt(keyDensity) != 1 || g.sliceString(keyStatus) != "Density: Compact" {
		t.Fatalf("density=%d status=%q", g.sliceInt(keyDensity), g.sliceString(keyStatus))
	}
	if mustRoot(t, g, g.view.comfortRadio).Checked() || !mustRoot(t, g, g.view.compactRadio).Checked() {
		t.Fatalf("radio group state did not follow store")
	}

	// Switch interaction updates the store.
	if err := mustRoot(t, g, g.view.notifySwitch).Toggle(); err != nil {
		t.Fatalf("notifications Toggle: %v", err)
	}
	if g.sliceBool(keyNotifications) || g.sliceString(keyStatus) != "Notifications muted" {
		t.Fatalf("notifications=%v status=%q", g.sliceBool(keyNotifications), g.sliceString(keyStatus))
	}

	// Button callbacks update status through the store.
	if err := mustRoot(t, g, g.view.saveButton).Activate(); err != nil {
		t.Fatalf("Save Activate: %v", err)
	}
	if got := g.sliceString(keyStatus); got != "Changes saved" {
		t.Fatalf("Save status = %q", got)
	}
	if got := mustRoot(t, g, g.view.statusText).Text(); got != "Changes saved" {
		t.Fatalf("bound status text = %q", got)
	}

	// Text handler writes through the store; selector-bound preview updates.
	g.onNameChanged("Ada Byron")
	if got := g.sliceString(keyName); got != "Ada Byron" {
		t.Fatalf("onNameChanged store = %q", got)
	}
	if got := mustRoot(t, g, g.view.nameInput).Text(); got != "Ada Byron" {
		t.Fatalf("bound name input after handler = %q", got)
	}
	if got := mustRoot(t, g, g.view.previewTitle).Text(); got != "Hello, Ada Byron!" {
		t.Fatalf("preview after handler = %q", got)
	}

	// Dynamic tags: keyed badges start at keys 1..6. Confirm in the dialog
	// creates a new item, commits one transaction and reconciles one keyed
	// child batch; retained child identities survive and key 7 is created.
	ids := make(map[uint64]wenyi.ComponentInstance)
	for key := uint64(1); key <= 6; key++ {
		id, err := comps.FindChild(g.view.tagsRow, key)
		if err != nil || id == 0 {
			t.Fatalf("initial tag child key %d missing: %v", key, err)
		}
		ids[key] = id
	}

	// Open dialog through the button's coarse callback and verify bound open.
	if err := mustRoot(t, g, g.view.openDialogBtn).Activate(); err != nil {
		t.Fatalf("Open dialog Activate: %v", err)
	}
	if !g.sliceBool(keyDialogOpen) {
		t.Fatalf("open dialog did not set store dialogOpen")
	}
	dialogRoot := mustRoot(t, g, g.view.dialog)
	if !dialogRoot.Open() {
		t.Fatalf("bound dialog did not open natively")
	}
	if state, err := g.rtc.GetState(g.view.dialog, fluent.RuntimeStateDialogOpen); err != nil || !state.Bool {
		t.Fatalf("dialog local open state = %+v err=%v", state, err)
	}
	if err := g.store.Transaction(func(tx *wenyi.StoreTx) error {
		return tx.Set(g.slice, keyDialogName, wenyi.StringValue("Quarterly report"))
	}); err != nil {
		t.Fatalf("set dialog name: %v", err)
	}
	if got := mustRoot(t, g, g.view.dialogInput).Text(); got != "Quarterly report" {
		t.Fatalf("bound dialog input = %q", got)
	}
	if err := g.store.Transaction(func(tx *wenyi.StoreTx) error {
		return tx.Set(g.slice, keyDialogPin, wenyi.BoolValue(false))
	}); err != nil {
		t.Fatalf("set dialog pin: %v", err)
	}
	if mustRoot(t, g, g.view.dialogPin).Checked() {
		t.Fatalf("bound dialog pin did not follow store false")
	}

	handlers := g.rtc.Handlers(g.view.dialog)
	if handlers.OnConfirm == nil || handlers.OnCancel == nil {
		t.Fatalf("runtime dialog handlers missing")
	}
	g.rtc.ResetStats()
	handlers.OnConfirm(dialogRoot)
	stats := g.rtc.Stats()
	if stats.ReconcileChildren != 1 {
		t.Fatalf("confirm reconcile calls = %d, want 1 batch call", stats.ReconcileChildren)
	}
	if stats.SetProps != 0 || stats.BindSlice != 0 || stats.BindSelector != 0 {
		t.Fatalf("confirm used unexpected Go sync operations: %+v", stats)
	}
	if g.sliceBool(keyDialogOpen) {
		t.Fatalf("confirm did not close dialog store state")
	}
	if dialogRoot.Open() {
		t.Fatalf("bound dialog still open after confirm")
	}
	if got := g.sliceString(keyStatus); !strings.Contains(got, "Created") || !strings.Contains(got, "Quarterly report") {
		t.Fatalf("confirm status = %q", got)
	}
	if g.sliceInt(keyTagCount) != 7 {
		t.Fatalf("tag count after confirm = %d, want 7", g.sliceInt(keyTagCount))
	}
	for key := uint64(1); key <= 6; key++ {
		got, err := comps.FindChild(g.view.tagsRow, key)
		if err != nil || got != ids[key] {
			t.Fatalf("retained key %d identity changed: got %d want %d err=%v", key, got, ids[key], err)
		}
	}
	id7, err := comps.FindChild(g.view.tagsRow, 7)
	if err != nil || id7 == 0 {
		t.Fatalf("created key 7 missing: %v", err)
	}
	tree := commitTree(t, win)
	if !treeHasText(tree, "Quarterly report") {
		t.Fatalf("created tag text missing from tree")
	}

	// Cancel callback closes the dialog without touching tag children.
	if err := g.store.Transaction(func(tx *wenyi.StoreTx) error {
		return tx.Set(g.slice, keyDialogOpen, wenyi.BoolValue(true))
	}); err != nil {
		t.Fatal(err)
	}
	if !dialogRoot.Open() {
		t.Fatalf("dialog did not reopen through binding")
	}
	handlers.OnCancel(dialogRoot)
	if g.sliceBool(keyDialogOpen) || dialogRoot.Open() {
		t.Fatalf("cancel did not close dialog")
	}
	if got := g.sliceString(keyStatus); got != "Dialog canceled" {
		t.Fatalf("cancel status = %q", got)
	}

	// Reset restores defaults through one transaction and removes the extra
	// keyed child while retaining the original six identities.
	g.rtc.ResetStats()
	if err := mustRoot(t, g, g.view.resetButton).Activate(); err != nil {
		t.Fatalf("Reset Activate: %v", err)
	}
	stats = g.rtc.Stats()
	if stats.ReconcileChildren != 1 || stats.SetProps != 0 {
		t.Fatalf("reset stats = %+v, want 1 reconcile and 0 SetProps", stats)
	}
	if g.sliceString(keyName) != "Ada Lovelace" || g.sliceFloat(keyQuota) != 62 ||
		g.sliceInt(keyTagCount) != 6 || g.sliceString(keyStatus) != "Profile reset" {
		t.Fatalf("reset store state incorrect")
	}
	if got := mustRoot(t, g, g.view.nameInput).Text(); got != "Ada Lovelace" {
		t.Fatalf("reset bound name input = %q", got)
	}
	if got := mustRoot(t, g, g.view.previewTitle).Text(); got != "Hello, Ada Lovelace!" {
		t.Fatalf("reset preview = %q", got)
	}
	if !mustRoot(t, g, g.view.previewTitle).Visible() {
		t.Fatalf("reset preview should be visible")
	}
	if got := mustRoot(t, g, g.view.quotaSlider).FloatValue(); math.Abs(got-62) > 1e-6 {
		t.Fatalf("reset quota slider = %v", got)
	}
	if _, err := comps.FindChild(g.view.tagsRow, 7); err == nil {
		t.Fatalf("reset did not remove created tag key 7")
	}
	for key := uint64(1); key <= 6; key++ {
		got, err := comps.FindChild(g.view.tagsRow, key)
		if err != nil || got != ids[key] {
			t.Fatalf("reset retained key %d identity changed: %d want %d err=%v", key, got, ids[key], err)
		}
	}
}

func TestGalleryTabsTimersPaletteAndCaptures(t *testing.T) {
	g, win := newGalleryTestEnv(t, options{tab: 0})

	// Controls tab: lazy panel switches, panel bindings/instances are released
	// and step progress updates the bound Feedback bar.
	if err := g.rtc.SelectTab(g.view.tabs, 1); err != nil {
		t.Fatalf("SelectTab controls: %v", err)
	}
	if g.sliceInt(keyTabIndex) != 1 || g.sliceString(keyStatus) != "Viewing Controls" {
		t.Fatalf("tab store state index=%d status=%q", g.sliceInt(keyTabIndex), g.sliceString(keyStatus))
	}
	tree := dumpTree(t, win)
	if !treeHasText(tree, "Buttons & sizes") || treeHasText(tree, "Friendly preview") {
		t.Fatalf("controls panel content incorrect")
	}
	if treeHasText(tree, "Storage quota") {
		t.Fatalf("overview panel content was not released on tab switch")
	}
	if info, _ := g.rt.Info(); int(info.BindingCount) != len(g.view.bindings) {
		t.Fatalf("binding count mismatch after panel switch: native=%d view=%d", info.BindingCount, len(g.view.bindings))
	}
	// Store bindings in the Controls panel (name field) still work after switch.
	if err := g.store.Transaction(func(tx *wenyi.StoreTx) error {
		return tx.Set(g.slice, keyName, wenyi.StringValue("Katherine Johnson"))
	}); err != nil {
		t.Fatal(err)
	}

	// Feedback tab: spinner tick helper and progress step button.
	if err := g.rtc.SelectTab(g.view.tabs, 2); err != nil {
		t.Fatalf("SelectTab feedback: %v", err)
	}
	tree = dumpTree(t, win)
	if !treeHasText(tree, "Spinners") || !treeHasText(tree, "Badges & dividers") {
		t.Fatalf("feedback panel missing content")
	}
	g.rtc.ResetStats()
	g.advance(1.0 / 60.0)
	if g.rtc.Stats().Ticks == 0 {
		t.Fatalf("advance did not tick runtime spinners")
	}
	stepRoot := mustRoot(t, g, g.view.stepButton)
	if err := stepRoot.Activate(); err != nil {
		t.Fatalf("Step progress Activate: %v", err)
	}
	if got := g.sliceFloat(keyStepProgress); math.Abs(got-0.46) > 1e-6 {
		t.Fatalf("step progress after first step = %v, want 0.46", got)
	}
	if got := g.sliceString(keyStatus); got != "Storage progress stepped to 46%" {
		t.Fatalf("step status = %q", got)
	}
	if got := mustRoot(t, g, g.view.stepProgress).Progress(); math.Abs(got-0.46) > 1e-6 {
		t.Fatalf("bound feedback bar = %v", got)
	}
	if got := mustRoot(t, g, g.view.stepPctText).Text(); got != "46%" {
		t.Fatalf("bound feedback percent = %q", got)
	}

	// Palette toggle uses an explicit alternate Kit and preserves AppStore
	// state and the active tab while replacing runtime instances/bindings.
	oldView := g.view
	oldInstances := len(oldView.instances)
	if oldInstances == 0 {
		t.Fatalf("expected tracked runtime instances")
	}
	if err := mustRoot(t, g, g.view.paletteButton).Activate(); err != nil {
		t.Fatalf("palette Activate: %v", err)
	}
	if !g.pendingPalette || !g.sliceBool(keyDark) {
		t.Fatalf("palette toggle did not stage dark rebuild")
	}
	g.advance(1.0 / 60.0)
	if g.pendingPalette {
		t.Fatalf("palette rebuild did not consume pending flag")
	}
	if g.rtc != g.alternateRT || g.view.kit != g.alternate || g.view.rtc != g.alternateRT {
		t.Fatalf("palette toggle did not switch to the explicit alternate runtime kit")
	}
	if g.sliceString(keyName) != "Katherine Johnson" || g.sliceInt(keyTabIndex) != 2 {
		t.Fatalf("palette toggle lost store state")
	}
	if err := win.Commit(true); err != nil {
		t.Fatal(err)
	}
	tree = dumpTree(t, win)
	if !strings.Contains(strings.Join(collectTexts(tree), "|"), "webDarkTheme") || !treeHasText(tree, "Spinners") {
		t.Fatalf("dark rebuild did not preserve active Feedback tab or new palette")
	}
	if info, _ := g.rt.Info(); int(info.BindingCount) != len(g.view.bindings) {
		t.Fatalf("binding count mismatch after palette rebuild: native=%d view=%d", info.BindingCount, len(g.view.bindings))
	}
	if err := win.Commit(true); err != nil {
		t.Fatal(err)
	}
	pixel := capturePixel(t, win, 4, 836)
	if !colorNear(pixel, g.alternate.Palette().Background2, 2) {
		t.Fatalf("dark page background pixel = %+v, want %+v", pixel, g.alternate.Palette().Background2)
	}
	// Switch back to light through the rebuilt palette button.
	if err := mustRoot(t, g, g.view.paletteButton).Activate(); err != nil {
		t.Fatalf("palette back Activate: %v", err)
	}
	g.advance(1.0 / 60.0)
	if g.rtc != g.primaryRT || g.view.kit != g.primary {
		t.Fatalf("palette toggle back did not restore primary kit")
	}
	if err := win.Commit(true); err != nil {
		t.Fatal(err)
	}
	pixel = capturePixel(t, win, 4, 836)
	if !colorNear(pixel, g.primary.Palette().Background2, 2) {
		t.Fatalf("light page background pixel = %+v, want %+v", pixel, g.primary.Palette().Background2)
	}
}

func TestGalleryOwnerThreadProgressTimer(t *testing.T) {
	opts := options{headless: true, width: 1200, height: 840, tab: 2}
	app := newGalleryTestApp(t, opts.width, opts.height)
	g, err := newGallery(app, opts)
	if err != nil {
		t.Fatalf("newGallery: %v", err)
	}
	var clockNS uint64
	if err := g.rt.Tasks().SetClock(func() uint64 { return clockNS }); err != nil {
		t.Fatalf("SetClock: %v", err)
	}
	win, err := app.NewWindow(wenyi.WindowOptions{Title: "timer-test", Width: opts.width, Height: opts.height})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	if err := g.start(win); err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := win.Commit(true); err != nil {
		t.Fatal(err)
	}
	// Initial Feedback Update bar is bound to keyUpdateProgress = 0.45.
	if got := mustRoot(t, g, g.view.updateProgress).Progress(); math.Abs(got-0.45) > 1e-6 {
		t.Fatalf("initial update progress = %v", got)
	}
	// Advance the deterministic runtime clock past the page timer deadline and
	// pump the owner-thread task queue. The task writes the store; the binding
	// updates the native progress bar and percent text inside the commit.
	clockNS = uint64(400 * time.Millisecond)
	ran, err := g.rt.Tasks().Pump(4)
	if err != nil || ran < 1 {
		t.Fatalf("Pump timer ran=%d err=%v", ran, err)
	}
	if got := g.sliceFloat(keyUpdateProgress); math.Abs(got-0.50) > 1e-6 {
		t.Fatalf("update progress store after timer = %v, want 0.50", got)
	}
	if got := mustRoot(t, g, g.view.updateProgress).Progress(); math.Abs(got-0.50) > 1e-6 {
		t.Fatalf("bound update progress after timer = %v", got)
	}
	if got := mustRoot(t, g, g.view.updatePctText).Text(); got != "50%" {
		t.Fatalf("bound update percent after timer = %q", got)
	}
	// The task re-posts itself on the page scope; advance the clock again.
	clockNS = uint64(800 * time.Millisecond)
	ran, err = g.rt.Tasks().Pump(4)
	if err != nil || ran < 1 {
		t.Fatalf("second Pump timer ran=%d err=%v", ran, err)
	}
	if got := g.sliceFloat(keyUpdateProgress); math.Abs(got-0.55) > 1e-6 {
		t.Fatalf("update progress store after second timer = %v, want 0.55", got)
	}
}

func TestGallerySourceAvoidsPerPropertyWrites(t *testing.T) {
	forbidden := []string{
		".SetText(", ".SetLabel(", ".SetChecked(", ".SetFloatValue(", ".SetValue(",
		".SetProgress(", ".SetVisible(", ".SetOpen(", ".SetEnabled(", ".SetReadOnly(",
		".SetStringValue(", ".SetPlaceholder(",
	}
	for _, name := range []string{"gallery.go", "gallery_build.go", "main.go"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		source := string(data)
		for _, pattern := range forbidden {
			if strings.Contains(source, pattern) {
				t.Errorf("%s contains direct per-property write %q", name, pattern)
			}
		}
	}
}
