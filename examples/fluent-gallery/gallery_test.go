// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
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
	if g.err != nil {
		t.Fatalf("gallery build error: %v", g.err)
	}
	t.Cleanup(g.close)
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

type rect struct {
	X, Y, W, H float64
}

func nodeRect(node map[string]any) (rect, bool) {
	raw, ok := node["layout"].([]any)
	if !ok || len(raw) != 4 {
		return rect{}, false
	}
	vals := make([]float64, 4)
	for i, v := range raw {
		f, ok := v.(float64)
		if !ok {
			return rect{}, false
		}
		vals[i] = f
	}
	return rect{vals[0], vals[1], vals[2], vals[3]}, true
}

func treeRects(tree treeDump) map[string]rect {
	out := make(map[string]rect)
	for _, node := range tree.Nodes {
		name, _ := node["debug_name"].(string)
		if name == "" {
			continue
		}
		if r, ok := nodeRect(node); ok {
			out[name] = r
		}
	}
	return out
}

func mustRect(t *testing.T, tree treeDump, name string) rect {
	t.Helper()
	r, ok := treeRects(tree)[name]
	if !ok {
		t.Fatalf("tree missing debug node %q", name)
	}
	return r
}

func near(t *testing.T, label string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1.0 {
		t.Fatalf("%s = %.2f, want %.2f", label, got, want)
	}
}

func assertBindingCount(t *testing.T, g *gallery) {
	t.Helper()
	info, err := g.rt.Info()
	if err != nil {
		t.Fatalf("Runtime.Info: %v", err)
	}
	if len(g.view.bindings) == 0 || int(info.BindingCount) != len(g.view.bindings) {
		t.Fatalf("runtime BindingCount=%d, view bindings=%d", info.BindingCount, len(g.view.bindings))
	}
}

func navTo(t *testing.T, g *gallery, win *wenyi.Window, id string) {
	t.Helper()
	index := mustSectionIndex(id)
	if int(g.sliceInt(keySection)) == index && g.view != nil && g.view.section == index {
		return
	}
	btn, ok := g.view.navButtons[index]
	if !ok || btn == 0 {
		t.Fatalf("nav button for %q missing", id)
	}
	if err := mustRoot(t, g, btn).Activate(); err != nil {
		t.Fatalf("activate nav %q: %v", id, err)
	}
	if !g.pendingSection {
		t.Fatalf("nav click %q did not stage a section rebuild", id)
	}
	g.advance(1.0 / 60.0)
	if g.pendingSection {
		t.Fatalf("nav rebuild flag not consumed for %q", id)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("commit after nav %q: %v", id, err)
	}
	if g.err != nil {
		t.Fatalf("gallery error after nav %q: %v", id, g.err)
	}
	if g.sliceInt(keySection) != int64(index) || g.view.section != index {
		t.Fatalf("nav %q ended at store=%d view=%d, want %d", id, g.sliceInt(keySection), g.view.section, index)
	}
}

var allRuntimeComponents = []fluent.RuntimeComponent{
	fluent.RuntimeText, fluent.RuntimeButton, fluent.RuntimeIconButton,
	fluent.RuntimeTextBox, fluent.RuntimeTextArea, fluent.RuntimeCheckbox,
	fluent.RuntimeRadio, fluent.RuntimeSwitch, fluent.RuntimeToggle,
	fluent.RuntimeSlider, fluent.RuntimeProgressBar, fluent.RuntimeSpinner,
	fluent.RuntimeBadge, fluent.RuntimeDivider, fluent.RuntimeCard,
	fluent.RuntimeSurface, fluent.RuntimeRow, fluent.RuntimeColumn,
	fluent.RuntimeField, fluent.RuntimeInfoBar, fluent.RuntimeTabs,
	fluent.RuntimeDialog, fluent.RuntimeTooltip,
}

func TestGalleryCatalogFlagsAndRuntimeDefinitions(t *testing.T) {
	g, _ := newGalleryTestEnv(t, options{section: "overview"})
	if len(sectionCatalog) != 19 {
		t.Fatalf("section catalog = %d entries, want 19", len(sectionCatalog))
	}
	seen := make(map[string]bool)
	groups := make([]string, 0, 4)
	lastGroup := ""
	for i, sec := range sectionCatalog {
		if sec.ID == "" || sec.Icon == "" || sec.GroupKey == "" {
			t.Fatalf("section %d has empty metadata: %+v", i, sec)
		}
		if g.loc.sectionNav(i) == "" || g.loc.sectionTitle(i) == "" ||
			g.loc.sectionEyebrow(i) == "" || g.loc.sectionDescription(i) == "" {
			t.Fatalf("section %d has empty localized copy", i)
		}
		if seen[sec.ID] {
			t.Fatalf("duplicate section id %q", sec.ID)
		}
		seen[sec.ID] = true
		if sec.GroupKey != lastGroup {
			groups = append(groups, sec.GroupKey)
			lastGroup = sec.GroupKey
		}
		if got, ok := resolveSectionArg(sec.ID); !ok || got != i {
			t.Fatalf("resolveSectionArg(%q) = %d,%v want %d,true", sec.ID, got, ok, i)
		}
	}
	if strings.Join(groups, "|") != "nav.group.getStarted|nav.group.components|nav.group.patterns|nav.group.showcases" {
		t.Fatalf("navigation groups = %v", groups)
	}
	if got, ok := resolveSectionArg("3"); !ok || got != 3 {
		t.Fatalf("numeric section resolution failed: %d %v", got, ok)
	}
	if _, ok := resolveSectionArg("missing"); ok {
		t.Fatalf("unknown section resolved")
	}
	if _, ok := resolveSectionArg("99"); ok {
		t.Fatalf("out of range section index resolved")
	}

	flagCases := []struct {
		opts    options
		want    int
		wantErr bool
	}{
		{options{tab: 0}, mustSectionIndex(sectionOverview), false},
		{options{tab: 1}, mustSectionIndex(sectionForm), false},
		{options{tab: 2}, mustSectionIndex(sectionStatus), false},
		{options{tab: 1, section: "buttons"}, mustSectionIndex(sectionButtons), false},
		{options{section: " collections "}, mustSectionIndex(sectionCollections), false},
		{options{section: "missing"}, 0, true},
		{options{tab: 7}, 0, true},
	}
	for _, tc := range flagCases {
		got, err := resolveInitialSection(tc.opts)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("resolveInitialSection(%+v) expected error, got %d", tc.opts, got)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Fatalf("resolveInitialSection(%+v) = %d,%v want %d", tc.opts, got, err, tc.want)
		}
	}

	for _, tc := range []struct {
		width float32
		want  int
	}{{1200, 3}, {1180, 3}, {1179, 2}, {1024, 2}, {1000, 2}, {999, 1}, {820, 1}} {
		if got := maxColumnsForWidth(tc.width); got != tc.want {
			t.Fatalf("maxColumnsForWidth(%v) = %d, want %d", tc.width, got, tc.want)
		}
	}

	if len(g.rtc.Definitions()) != 23 {
		t.Fatalf("runtime definitions = %d, want 23", len(g.rtc.Definitions()))
	}
	for _, component := range allRuntimeComponents {
		if _, ok := g.rtc.Definition(component); !ok {
			t.Errorf("primary runtime definition %q missing", component)
		}
		if _, ok := g.primaryRT.Definition(component); !ok {
			t.Errorf("primary kit definition %q missing", component)
		}
		if _, ok := g.alternateRT.Definition(component); !ok {
			t.Errorf("alternate kit definition %q missing", component)
		}
	}
}

func TestSidebarNavigationLayoutAndSelection(t *testing.T) {
	g, win := newGalleryTestEnv(t, options{})
	tree := commitTree(t, win)
	p := g.primary.Palette()
	sidebar := mustRect(t, tree, "gallery.sidebar")
	near(t, "sidebar X", sidebar.X, 0)
	near(t, "sidebar W", sidebar.W, 240)
	near(t, "sidebar Y", sidebar.Y, 48)
	if got := capturePixel(t, win, 4, 300); !colorNear(got, p.Background1, 2) {
		t.Fatalf("sidebar chrome surface = %+v, want Background1 %+v", got, p.Background1)
	}
	bgColor := func(node map[string]any) wenyi.Color {
		style, _ := node["style"].(map[string]any)
		raw, _ := style["background"].([]any)
		if len(raw) != 4 {
			return wenyi.Color{}
		}
		return wenyi.RGBA(uint8(raw[0].(float64)), uint8(raw[1].(float64)),
			uint8(raw[2].(float64)), uint8(raw[3].(float64)))
	}
	findDebug := func(name string) map[string]any {
		for _, node := range tree.Nodes {
			if node["debug_name"] == name {
				return node
			}
		}
		return nil
	}
	findText := func(text string) map[string]any {
		for _, node := range tree.Nodes {
			if node["kind"] == "text" && node["text"] == text {
				return node
			}
		}
		return nil
	}
	var itemX, itemW, btnX, btnW, labelOffset float64
	for i, sec := range sectionCatalog {
		item := mustRect(t, tree, "nav.item."+sec.ID)
		btn := mustRect(t, tree, "nav."+sec.ID)
		ind := mustRect(t, tree, "nav.indicator."+sec.ID)
		if i == 0 {
			itemX, itemW, btnX, btnW = item.X, item.W, btn.X, btn.W
		} else {
			near(t, sec.ID+" item X", item.X, itemX)
			near(t, sec.ID+" item W", item.W, itemW)
			near(t, sec.ID+" button X", btn.X, btnX)
			near(t, sec.ID+" button W", btn.W, btnW)
		}
		near(t, sec.ID+" item height", item.H, 36)
		near(t, sec.ID+" button height", btn.H, 36)
		near(t, sec.ID+" indicator X", ind.X, item.X)
		near(t, sec.ID+" indicator W", ind.W, 3)
		near(t, sec.ID+" indicator H", ind.H, 16)
		near(t, sec.ID+" indicator center Y", ind.Y+ind.H/2, item.Y+item.H/2)
		near(t, sec.ID+" button fills row after indicator", btn.X, item.X+3)
		near(t, sec.ID+" button right edge", btn.X+btn.W, item.X+item.W)
		labelNode := findText(g.loc.sectionNav(i))
		if labelNode == nil {
			t.Fatalf("nav label %q missing", g.loc.sectionNav(i))
		}
		label, ok := nodeRect(labelNode)
		if !ok {
			t.Fatalf("%s nav label has invalid layout", sec.ID)
		}
		off := float64(label.X - btn.X)
		if i == 0 {
			labelOffset = off
		} else if math.Abs(off-labelOffset) > 0.8 {
			t.Errorf("%s label offset = %v, want consistent %v", sec.ID, off, labelOffset)
		}
		if off > btn.W*0.5 {
			t.Errorf("%s label starts at %v, not left-aligned in %v button", sec.ID, off, btn.W)
		}
		itemNode := findDebug("nav.item." + sec.ID)
		indNode := findDebug("nav.indicator." + sec.ID)
		if itemNode == nil || indNode == nil {
			t.Fatalf("%s nav item/indicator nodes missing", sec.ID)
		}
		itemBG := bgColor(itemNode)
		indBG := bgColor(indNode)
		if i == 0 {
			if itemBG != p.SubtleBackgroundSelected {
				t.Errorf("selected nav fill = %+v, want %+v", itemBG, p.SubtleBackgroundSelected)
			}
			if indBG != p.CompoundBrandBackground {
				t.Errorf("selected indicator = %+v, want %+v", indBG, p.CompoundBrandBackground)
			}
		} else {
			if itemBG.A != 0 || indBG.A != 0 {
				t.Errorf("unselected %s nav fill/indicator must be transparent: fill=%+v indicator=%+v", sec.ID, itemBG, indBG)
			}
		}
	}
}

func TestGallerySectionNavigationRenderingAndRuntimeAudit(t *testing.T) {
	g, win := newGalleryTestEnv(t, options{section: "overview"})
	assertBindingCount(t, g)
	if g.view.section != mustSectionIndex(sectionOverview) {
		t.Fatalf("initial section = %d", g.view.section)
	}
	if len(g.view.navButtons) != len(sectionCatalog) {
		t.Fatalf("nav buttons = %d, want %d", len(g.view.navButtons), len(sectionCatalog))
	}
	if len(g.view.overviewEntryCards) != len(overviewEntrySections) {
		t.Fatalf("overview entry cards = %d, want %d", len(g.view.overviewEntryCards), len(overviewEntrySections))
	}
	for _, field := range []wenyi.ComponentInstance{
		g.view.statusText, g.view.paletteButton, g.view.resetButton, g.view.newItemButton,
		g.view.languageButton, g.view.workspaceStatus, g.view.workspaceQuotaPct, g.view.workspaceQuotaBar,
	} {
		if field == 0 {
			t.Fatalf("overview shell/workspace component missing")
		}
	}

	tree := dumpTree(t, win)
	for _, want := range []string{
		g.loc.appBrandTitle(), g.loc.appBrandBadge(), g.loc.appBrandTag(),
		g.loc.T("status.ready", nil), g.loc.actionReset(), g.loc.actionNewItem(),
		g.loc.paletteActionLabel(false), g.loc.languageToggleLabel(),
		g.loc.sectionGroup(mustSectionIndex(sectionOverview)), "COMPONENTS", "PATTERNS",
		g.loc.overviewPrinciplesTitle(), g.loc.overviewWorkspaceTitle(),
		g.loc.paletteName(false), g.loc.runtimeSummary(23, 2), g.loc.overviewEntryOpen(),
	} {
		if !treeHasText(tree, want) {
			t.Errorf("overview tree missing text %q", want)
		}
	}
	for i := range sectionCatalog {
		if label := g.loc.sectionNav(i); !treeHasText(tree, label) {
			t.Errorf("navigation missing label %q", label)
		}
	}
	appbar := mustRect(t, tree, "gallery.appbar")
	near(t, "appbar x", appbar.X, 0)
	near(t, "appbar y", appbar.Y, 0)
	near(t, "appbar w", appbar.W, 1200)
	near(t, "appbar h", appbar.H, 48)
	sidebar := mustRect(t, tree, "gallery.sidebar")
	near(t, "sidebar w", sidebar.W, 240)
	near(t, "sidebar h", sidebar.H, 792)
	scroll := mustRect(t, tree, mainScrollName)
	near(t, "scroll x", scroll.X, 240)
	near(t, "scroll y", scroll.Y, 48)
	near(t, "scroll w", scroll.W, 960)
	near(t, "scroll h", scroll.H, 792)

	expected := map[string][]string{
		sectionOverview: {
			"Design principles", "Live workspace", "Foundations", "Open section →",
		},
		sectionFoundations: {
			"Brand palette", "Neutral & surface palette", "Status palette",
			"Display & heading roles", "Body & caption roles", "Icon library",
			"Shape & elevation", "Surface · elevation 4", "Surface · elevation 16",
		},
		sectionButtons: {
			"Appearances & sizes", "Icons & icon buttons", "Disabled states",
			"Icon + label", "Icon only", "Hover, pressed and focus visuals remain native.",
		},
		sectionInputs: {
			"TextBox sizes", "TextBox states", "TextArea sizes", "Fields & validation",
			"Display name *", "Enter a valid HTTPS URL.", "Read-only", "Disabled field",
		},
		sectionSelection: {
			"Checkbox", "Radio", "Switches & toggles", "Shared control ramp",
			"Auto-save drafts", "Stable", "Disabled on", "Check", "Radio", "Switch",
		},
		sectionSliders: {
			"Interactive slider", "Sizes", "States & steps", "0–4 in steps of 1", "Stepped",
		},
		sectionProgress: {
			"Determinate progress", "Stepped progress", "Indeterminate & vertical",
			"Spinners", "Step progress", "Inverted spinner on a brand surface",
		},
		sectionBadges: {
			"Badge tones & appearances", "Badge sizes, shapes & icons", "Dividers",
			"Informative", "Section A", "2 pending", "Horizontal dividers span the container; vertical dividers require a fixed-height row.",
		},
		sectionInfoBars: {
			"Tone variants", "Wrapping messages", "Persistent status",
			"Deployment failed", "Runtime connected", "Workspace sync paused",
		},
		sectionCollections: {
			"Tabs", "Keyed collection", "Preview", "Details", "Activity", "6 items", "Add item",
		},
		sectionCatalogPage: {
			"Actions, inputs & status", "Pickers & calendars", "Data, navigation & skeletons",
			"Menus, overlays & engine wrappers", "Comfortable & compact density",
			"Compact density uses the 24/28/32 control ramp and tighter rows, headers and gaps.",
		},
		sectionOverlays: {
			"ContentDialog", "Tooltips", "Closed", "Open dialog", "Delayed 400ms", "Inverted", "Default",
		},
		sectionForm: {
			"Profile form", "Live preview", "Form state", "Display name *",
			"Hello, Ada Lovelace!", "Comfortable", "Shown",
		},
		sectionStatus: {
			"Sync & storage", "Update channel", "Workspace notice",
			"Syncing files with OneDrive…", "Sync in progress", "2 pending",
		},
		sectionData: {
			"Interactive DataGrid", "Interactive TreeView", "Sort by name", "Expand lazy node",
		},
		sectionNavigation: {
			"Adaptive NavigationView", "CommandBar, MenuBar & Menu", "Breadcrumb & Pagination",
			"Expander & Accordion", "Toggle pane", "Open File menu",
		},
		sectionPickers: {
			"Dropdown, Combobox, SearchBox, NumberBox & Rating", "Calendar, DatePicker & TimePicker",
			"ColorPicker", "TagPicker & PeoplePicker", "Increment", "Add token",
		},
		sectionFeedback: {
			"Drawers, Popovers, Tips & Toasts", "Skeleton shimmer & elevation", "Motion transitions",
			"ListView custom rows", "Badges, tags, avatars & presence", "Show toast", "Open popover",
		},
		sectionEngine: {
			"ContextMenu", "Term", "View3D & MediaView", "FileListView",
			"Open context menu", "Write line", "Check media backend",
		},
	}

	for i, sec := range sectionCatalog {
		navTo(t, g, win, sec.ID)
		assertBindingCount(t, g)
		if g.view.scrollArea == nil || g.view.navScroll == nil || g.view.content == nil {
			t.Fatalf("%s missing shell scroll/content elements", sec.ID)
		}
		tree = dumpTree(t, win)
		for _, want := range append([]string{g.loc.sectionEyebrow(i), g.loc.sectionTitle(i)}, expected[sec.ID]...) {
			if !treeHasText(tree, want) {
				t.Errorf("%s tree missing text %q", sec.ID, want)
			}
		}
		rects := treeRects(tree)
		for name, r := range rects {
			if strings.HasPrefix(name, "tile.") && !strings.HasSuffix(name, ".demo") {
				if r.X < 272-1 || r.X+r.W > 1168+1 {
					t.Errorf("%s tile %s out of content bounds: x=%.1f w=%.1f right=%.1f", sec.ID, name, r.X, r.W, r.X+r.W)
				}
			}
		}
		if sec.ID == sectionFoundations || sec.ID == sectionButtons {
			content, viewport := g.view.scrollArea.ContentExtent(), g.view.scrollArea.ViewportExtent()
			if content <= viewport {
				t.Fatalf("%s expected vertical overflow: content=%.1f viewport=%.1f", sec.ID, content, viewport)
			}
			if err := g.view.scrollArea.ScrollBy(80); err != nil {
				t.Fatalf("%s ScrollBy: %v", sec.ID, err)
			}
			if g.view.scrollArea.Offset() <= 0 {
				t.Fatalf("%s scroll offset did not advance", sec.ID)
			}
			if err := g.view.scrollArea.ScrollTo(0); err != nil {
				t.Fatalf("%s ScrollTo: %v", sec.ID, err)
			}
		}
	}

	for _, component := range allRuntimeComponents {
		if !g.usedComponents[component] {
			t.Errorf("runtime definition %q was not exercised across gallery sections", component)
		}
	}

	// Foundations palette and icon notes track the active kit.
	navTo(t, g, win, sectionFoundations)
	tree = dumpTree(t, win)
	if !treeHasText(tree, "#0F6CBD") {
		t.Fatalf("foundations light palette missing brand hex #0F6CBD")
	}
	if file := g.kit.LoadedIconFont(); file != "" {
		if !treeHasText(tree, g.loc.foundationIconFontPrefix()+file) {
			t.Fatalf("foundations missing loaded icon note for %s", file)
		}
	} else if !treeHasText(tree, g.loc.foundationIconFallbackNote()) {
		t.Fatalf("foundations missing deterministic icon fallback note")
	}
}

func TestGalleryBadgeMatrixRowsAlignAcrossAppearances(t *testing.T) {
	g, win := newGalleryTestEnv(t, options{section: "badges"})
	tree := dumpTree(t, win)
	index := make(map[uint64]map[string]any, len(tree.Nodes))
	for _, n := range tree.Nodes {
		if id, ok := n["id"].(float64); ok {
			index[uint64(id)] = n
		}
	}
	numbers := func(n map[string]any, field string) []float64 {
		style, _ := n["style"].(map[string]any)
		raw, _ := style[field].([]any)
		out := make([]float64, len(raw))
		for i, v := range raw {
			out[i], _ = v.(float64)
		}
		return out
	}
	equalNumbers := func(got []float64, want ...float64) bool {
		if len(got) != len(want) {
			return false
		}
		for i := range want {
			if math.Abs(got[i]-want[i]) > 0.01 {
				return false
			}
		}
		return true
	}
	labels := make(map[string]bool, len(badgeColorColumns))
	for _, col := range badgeColorColumns {
		labels[g.loc.badgeColorLabel(col.Key)] = true
	}
	type badgeEntry struct {
		label string
		rect  rect
		node  map[string]any
	}
	var entries []badgeEntry
	for _, n := range tree.Nodes {
		if n["kind"] != "text" {
			continue
		}
		text, _ := n["text"].(string)
		if !labels[text] {
			continue
		}
		parentID, _ := n["parent"].(float64)
		parent := index[uint64(parentID)]
		if parent == nil || parent["kind"] != "box" {
			continue
		}
		style, _ := parent["style"].(map[string]any)
		display, _ := style["display"].(float64)
		if display != 1 ||
			!equalNumbers(numbers(parent, "height"), 1, 20) ||
			!equalNumbers(numbers(parent, "min_width"), 1, 20) ||
			!equalNumbers(numbers(parent, "padding"), 0, 6, 0, 6) ||
			!equalNumbers(numbers(parent, "border_radius"), 10, 10, 10, 10) {
			continue
		}
		r, ok := nodeRect(parent)
		if !ok {
			t.Fatalf("badge row for %q has no layout", text)
		}
		entries = append(entries, badgeEntry{label: text, rect: r, node: parent})
	}
	wantBadges := len(badgeAppearanceRows) * len(badgeColorColumns)
	if len(entries) != wantBadges {
		t.Fatalf("matrix badges = %d, want %d", len(entries), wantBadges)
	}
	for _, entry := range entries {
		widths := numbers(entry.node, "border_width")
		if !equalNumbers(widths, 1, 1, 1, 1) {
			t.Errorf("%q badge border width = %v, want reserved [1 1 1 1]", entry.label, widths)
		}
		if math.Abs(entry.rect.H-20) > 0.01 {
			t.Errorf("%q badge height = %.2f, want 20", entry.label, entry.rect.H)
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		if math.Abs(entries[i].rect.Y-entries[j].rect.Y) > 0.5 {
			return entries[i].rect.Y < entries[j].rect.Y
		}
		return entries[i].rect.X < entries[j].rect.X
	})
	rows := make([][]badgeEntry, 0, len(badgeAppearanceRows))
	for _, entry := range entries {
		if len(rows) == 0 || math.Abs(entry.rect.Y-rows[len(rows)-1][0].rect.Y) > 0.5 {
			rows = append(rows, []badgeEntry{entry})
		} else {
			rows[len(rows)-1] = append(rows[len(rows)-1], entry)
		}
	}
	if len(rows) != len(badgeAppearanceRows) {
		t.Fatalf("matrix rows = %d, want %d", len(rows), len(badgeAppearanceRows))
	}
	wantOrder := make([]string, len(badgeColorColumns))
	for i, col := range badgeColorColumns {
		wantOrder[i] = g.loc.badgeColorLabel(col.Key)
	}
	rowWidth := func(row []badgeEntry) float64 {
		left := row[0].rect.X
		right := row[len(row)-1].rect.X + row[len(row)-1].rect.W
		return right - left
	}
	byLabel := make(map[string][]badgeEntry, len(badgeColorColumns))
	for _, row := range rows {
		if len(row) != len(badgeColorColumns) {
			t.Fatalf("matrix row at y=%.2f has %d badges, want %d", row[0].rect.Y, len(row), len(badgeColorColumns))
		}
		for i, entry := range row {
			if entry.label != wantOrder[i] {
				t.Errorf("row y=%.2f column %d label = %q, want %q", row[0].rect.Y, i, entry.label, wantOrder[i])
			}
			if i > 0 {
				gap := entry.rect.X - (row[i-1].rect.X + row[i-1].rect.W)
				if math.Abs(gap-4) > 0.01 {
					t.Errorf("row y=%.2f column gap %d = %.2f, want 4", row[0].rect.Y, i, gap)
				}
			}
			byLabel[entry.label] = append(byLabel[entry.label], entry)
		}
	}
	firstRowWidth := rowWidth(rows[0])
	firstRowX := rows[0][0].rect.X
	for i, row := range rows[1:] {
		if w := rowWidth(row); math.Abs(w-firstRowWidth) > 0.01 {
			t.Errorf("row %d width = %.2f, want %.2f (filled row)", i+1, w, firstRowWidth)
		}
		if math.Abs(row[0].rect.X-firstRowX) > 0.01 {
			t.Errorf("row %d first badge X = %.2f, want %.2f", i+1, row[0].rect.X, firstRowX)
		}
	}
	for _, col := range badgeColorColumns {
		label := g.loc.badgeColorLabel(col.Key)
		colEntries := byLabel[label]
		if len(colEntries) != len(badgeAppearanceRows) {
			t.Fatalf("column %q has %d badges, want %d", label, len(colEntries), len(badgeAppearanceRows))
		}
		first := colEntries[0]
		for _, entry := range colEntries[1:] {
			if math.Abs(entry.rect.W-first.rect.W) > 0.01 {
				t.Errorf("column %q width = %.2f, want %.2f (filled row)", label, entry.rect.W, first.rect.W)
			}
			if math.Abs(entry.rect.X-first.rect.X) > 0.01 {
				t.Errorf("column %q X = %.2f, want %.2f (filled row)", label, entry.rect.X, first.rect.X)
			}
			if math.Abs(entry.rect.H-first.rect.H) > 0.01 {
				t.Errorf("column %q height = %.2f, want %.2f", label, entry.rect.H, first.rect.H)
			}
		}
	}
}

func TestGalleryFormBindingsAndCoarseAudit(t *testing.T) {
	g, win := newGalleryTestEnv(t, options{section: "form"})
	tree := dumpTree(t, win)
	for _, want := range []string{
		g.loc.appBrandTitle(), "Profile form", "Display name *", g.loc.formNameValue(), g.loc.formEmailValue(),
		"Email", "Welcome message", "Comfortable", "Compact", "Notifications", "Small switch",
		"Storage quota", "62%", "Live preview", g.loc.previewTitle(g.loc.formNameValue()), "Form state",
	} {
		if !treeHasText(tree, want) {
			t.Errorf("form tree missing text %q", want)
		}
	}
	if treeHasText(tree, g.loc.previewTitle(g.loc.formNameValue())) == false {
		t.Fatalf("form preview title missing")
	}
	assertBindingCount(t, g)
	info, err := g.rt.Info()
	if err != nil {
		t.Fatalf("Info: %v", err)
	}
	if info.BindingCount == 0 {
		t.Fatalf("expected runtime bindings")
	}
	if mustRoot(t, g, g.view.formStateStatus).Text() != g.loc.T("status.ready", nil) {
		t.Fatalf("form state status = %q", mustRoot(t, g, g.view.formStateStatus).Text())
	}

	// One transaction writes many keys. Native bindings apply every bound
	// property inside the runtime commit with zero Go SetProps/rebuilds,
	// zero reconciliation and zero binding churn.
	g.rtc.ResetStats()
	if err := g.store.Transaction(func(tx *wenyi.StoreTx) error {
		for _, entry := range []wenyi.AppValue{
			{Key: keyName, Value: wenyi.StringValue("Grace Hopper")},
			{Key: keyQuota, Value: wenyi.FloatValue(75)},
			{Key: keyWelcome, Value: wenyi.BoolValue(false)},
			{Key: keyDensity, Value: wenyi.IntValue(1)},
			{Key: keyNotifications, Value: wenyi.BoolValue(false)},
			{Key: keySmallSwitch, Value: wenyi.BoolValue(true)},
			{Key: keyStepProgress, Value: wenyi.FloatValue(0.46)},
			{Key: keyUpdateProgress, Value: wenyi.FloatValue(0.5)},
			{Key: keyStatus, Value: wenyi.StringValue("Changes saved")},
			{Key: keyStatusMsg, Value: wenyi.StringValue("status.saved")},
			{Key: keyStatusArg1, Value: wenyi.StringValue("")},
			{Key: keyStatusArg2, Value: wenyi.StringValue("")},
			{Key: keyStatusNum, Value: wenyi.FloatValue(0)},
		} {
			if err := tx.Set(g.slice, entry.Key, entry.Value); err != nil {
				return err
			}
		}
		return nil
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
	if got := mustRoot(t, g, g.view.previewTitle).Text(); got != g.loc.previewTitle("Grace Hopper") {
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
	if got := mustRoot(t, g, g.view.formStateQuota).Text(); got != "75%" {
		t.Fatalf("bound form state quota = %q", got)
	}
	if got := mustRoot(t, g, g.view.formStateDensity).Text(); got != g.loc.formDensityCompact() {
		t.Fatalf("bound form state density = %q", got)
	}
	if got := mustRoot(t, g, g.view.formStatePreview).Text(); got != g.loc.formPreviewHidden() {
		t.Fatalf("bound form state preview = %q", got)
	}
	if mustRoot(t, g, g.view.comfortRadio).Checked() || !mustRoot(t, g, g.view.compactRadio).Checked() {
		t.Fatalf("selector-bound radio state did not follow density=1")
	}
	if mustRoot(t, g, g.view.notifySwitch).Checked() {
		t.Fatalf("bound notifications switch did not follow store false")
	}
	if !mustRoot(t, g, g.view.smallSwitch).Checked() {
		t.Fatalf("bound small switch did not follow store true")
	}
	if mustRoot(t, g, g.view.welcomeCheck).Checked() {
		t.Fatalf("bound welcome checkbox did not follow store false")
	}
	if got := mustRoot(t, g, g.view.statusText).Text(); got != "Changes saved" {
		t.Fatalf("status text was overwritten by binding callbacks: %q", got)
	}
	if got := mustRoot(t, g, g.view.formStateStatus).Text(); got != "Changes saved" {
		t.Fatalf("form state status = %q", got)
	}
	if g.sliceString(keyStatus) != "Changes saved" {
		t.Fatalf("status store changed unexpectedly: %q", g.sliceString(keyStatus))
	}

	// The status pattern binds the same store values on its own controls.
	navTo(t, g, win, sectionStatus)
	assertBindingCount(t, g)
	if got := mustRoot(t, g, g.view.quotaSlider).FloatValue(); math.Abs(got-75) > 1e-6 {
		t.Fatalf("status quota slider = %v, want 75", got)
	}
	if got := mustRoot(t, g, g.view.quotaPctText).Text(); got != "75%" {
		t.Fatalf("status quota percent = %q", got)
	}
	if got := mustRoot(t, g, g.view.syncProgress).Progress(); math.Abs(got-0.75) > 1e-6 {
		t.Fatalf("bound sync progress = %v, want 0.75", got)
	}
	if got := mustRoot(t, g, g.view.updateProgress).Progress(); math.Abs(got-0.50) > 1e-6 {
		t.Fatalf("bound update progress = %v, want 0.50", got)
	}
	if got := mustRoot(t, g, g.view.updatePctText).Text(); got != "50%" {
		t.Fatalf("bound update percent = %q", got)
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

func TestGalleryInteractionsDialogAndKeyedCollection(t *testing.T) {
	g, win := newGalleryTestEnv(t, options{section: "form"})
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
	if got := mustRoot(t, g, g.view.formStateQuota).Text(); got != "80%" {
		t.Fatalf("form state quota after slider = %q", got)
	}

	// Checkbox interaction toggles store and preview visibility binding.
	if err := mustRoot(t, g, g.view.welcomeCheck).Toggle(); err != nil {
		t.Fatalf("welcome Toggle: %v", err)
	}
	if g.sliceBool(keyWelcome) || g.sliceString(keyStatus) != "Welcome message hidden" {
		t.Fatalf("welcome toggle store welcome=%v status=%q", g.sliceBool(keyWelcome), g.sliceString(keyStatus))
	}
	if mustRoot(t, g, g.view.previewTitle).Visible() {
		t.Fatalf("preview title visible after unchecking welcome")
	}
	if got := mustRoot(t, g, g.view.formStatePreview).Text(); got != g.loc.formPreviewHidden() {
		t.Fatalf("form state preview after toggle = %q", got)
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
	if got := mustRoot(t, g, g.view.formStateDensity).Text(); got != g.loc.formDensityCompact() {
		t.Fatalf("form state density = %q", got)
	}

	// Switch interactions update the store.
	if err := mustRoot(t, g, g.view.notifySwitch).Toggle(); err != nil {
		t.Fatalf("notifications Toggle: %v", err)
	}
	if g.sliceBool(keyNotifications) || g.sliceString(keyStatus) != "Notifications muted" {
		t.Fatalf("notifications=%v status=%q", g.sliceBool(keyNotifications), g.sliceString(keyStatus))
	}
	if err := mustRoot(t, g, g.view.smallSwitch).Toggle(); err != nil {
		t.Fatalf("small switch Toggle: %v", err)
	}
	if !g.sliceBool(keySmallSwitch) || g.sliceString(keyStatus) != "Small switch on" {
		t.Fatalf("small switch=%v status=%q", g.sliceBool(keySmallSwitch), g.sliceString(keyStatus))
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
	if got := mustRoot(t, g, g.view.formStateStatus).Text(); got != "Changes saved" {
		t.Fatalf("bound form state status = %q", got)
	}

	// Text handler writes through the store; selector-bound preview updates.
	g.onNameChanged("Ada Byron")
	if got := g.sliceString(keyName); got != "Ada Byron" {
		t.Fatalf("onNameChanged store = %q", got)
	}
	if got := mustRoot(t, g, g.view.nameInput).Text(); got != "Ada Byron" {
		t.Fatalf("bound name input after handler = %q", got)
	}
	if got := mustRoot(t, g, g.view.previewTitle).Text(); got != g.loc.previewTitle("Ada Byron") {
		t.Fatalf("preview after handler = %q", got)
	}

	// Status pattern reflects the quota set on the form page.
	navTo(t, g, win, sectionStatus)
	if got := mustRoot(t, g, g.view.syncProgress).Progress(); math.Abs(got-0.80) > 1e-6 {
		t.Fatalf("bound sync progress after nav = %v, want 0.80", got)
	}
	if got := mustRoot(t, g, g.view.quotaSlider).FloatValue(); math.Abs(got-80) > 1e-6 {
		t.Fatalf("bound status quota slider after nav = %v, want 80", got)
	}

	// Keyed collection + dialog interactions.
	navTo(t, g, win, sectionCollections)
	assertBindingCount(t, g)
	if g.view.tabs == 0 || g.view.tagsRow == 0 || g.view.addItemButton == 0 || g.view.tagCountText == 0 {
		t.Fatalf("collections controls missing")
	}
	if got := mustRoot(t, g, g.view.tagCountText).Text(); got != "6 items" {
		t.Fatalf("initial tag count text = %q", got)
	}
	ids := make(map[uint64]wenyi.ComponentInstance)
	for key := uint64(1); key <= 6; key++ {
		id, err := comps.FindChild(g.view.tagsRow, key)
		if err != nil || id == 0 {
			t.Fatalf("initial tag child key %d missing: %v", key, err)
		}
		ids[key] = id
	}

	// Open dialog through the app-bar New item button and verify bound open.
	if err := mustRoot(t, g, g.view.newItemButton).Activate(); err != nil {
		t.Fatalf("New item Activate: %v", err)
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
	if got := mustRoot(t, g, g.view.tagCountText).Text(); got != "7 items" {
		t.Fatalf("tag count text after confirm = %q", got)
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
	if got := g.sliceString(keyStatus); got != g.loc.statusText(g.loc.statusDialogCanceled()) {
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
	if g.sliceString(keyName) != g.loc.formNameValue() || g.sliceFloat(keyQuota) != 62 ||
		g.sliceInt(keyTagCount) != 6 || g.sliceString(keyStatus) != g.loc.statusText(g.loc.statusReset()) {
		t.Fatalf("reset store state incorrect")
	}
	if got := mustRoot(t, g, g.view.tagCountText).Text(); got != "6 items" {
		t.Fatalf("tag count text after reset = %q", got)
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
	tree = commitTree(t, win)
	if treeHasText(tree, "Quarterly report") {
		t.Fatalf("removed tag text still in tree after reset")
	}

	// Cross-page dialog flow: open from the Overlays tile, confirm with the
	// default name, then navigate to the collection and see the new badge.
	navTo(t, g, win, sectionOverlays)
	if got := mustRoot(t, g, g.view.dialogStateText).Text(); got != g.loc.dialogStateClosed() {
		t.Fatalf("overlay dialog state = %q", got)
	}
	if err := mustRoot(t, g, g.view.openDialogBtn).Activate(); err != nil {
		t.Fatalf("Open dialog Activate: %v", err)
	}
	if !g.sliceBool(keyDialogOpen) || !mustRoot(t, g, g.view.dialog).Open() {
		t.Fatalf("overlay Open dialog did not open")
	}
	if got := mustRoot(t, g, g.view.dialogStateText).Text(); got != g.loc.dialogStateOpen() {
		t.Fatalf("overlay dialog state after open = %q", got)
	}
	overlayHandlers := g.rtc.Handlers(g.view.dialog)
	overlayHandlers.OnConfirm(mustRoot(t, g, g.view.dialog))
	if g.sliceBool(keyDialogOpen) || g.sliceInt(keyTagCount) != 7 {
		t.Fatalf("overlay confirm state open=%v count=%d", g.sliceBool(keyDialogOpen), g.sliceInt(keyTagCount))
	}
	if got := mustRoot(t, g, g.view.dialogStateText).Text(); got != g.loc.dialogStateClosed() {
		t.Fatalf("overlay dialog state after confirm = %q", got)
	}
	navTo(t, g, win, sectionCollections)
	tree = commitTree(t, win)
	if !treeHasText(tree, "Fluent 2 workspace") {
		t.Fatalf("cross-page created item missing from collection")
	}
	if got := mustRoot(t, g, g.view.tagCountText).Text(); got != "7 items" {
		t.Fatalf("cross-page tag count text = %q", got)
	}

	// Restored form values appear again after navigating back to the pattern.
	navTo(t, g, win, sectionForm)
	if got := mustRoot(t, g, g.view.nameInput).Text(); got != g.loc.formNameValue() {
		t.Fatalf("reset bound name input = %q", got)
	}
	if got := mustRoot(t, g, g.view.quotaSlider).FloatValue(); math.Abs(got-62) > 1e-6 {
		t.Fatalf("reset bound quota slider = %v", got)
	}
	if got := mustRoot(t, g, g.view.previewTitle).Text(); got != g.loc.previewTitle(g.loc.formNameValue()) {
		t.Fatalf("reset preview = %q", got)
	}
	if !mustRoot(t, g, g.view.previewTitle).Visible() {
		t.Fatalf("reset preview should be visible")
	}
}

func TestGalleryTabsPaletteSwitchAndProgressInteractions(t *testing.T) {
	g, win := newGalleryTestEnv(t, options{section: "collections"})
	assertBindingCount(t, g)
	if g.view.tabs == 0 || g.view.tabOwnerText == 0 {
		t.Fatalf("tabs demo missing")
	}
	if got := mustRoot(t, g, g.view.tabOwnerText).Text(); got != g.loc.formNameValue() {
		t.Fatalf("preview tab owner = %q", got)
	}
	if err := g.store.Transaction(func(tx *wenyi.StoreTx) error {
		return tx.Set(g.slice, keyName, wenyi.StringValue("Katherine Johnson"))
	}); err != nil {
		t.Fatal(err)
	}
	if got := mustRoot(t, g, g.view.tabOwnerText).Text(); got != "Katherine Johnson" {
		t.Fatalf("tab panel binding after tx = %q", got)
	}

	// Details tab: lazy panel switch updates store/status and releases the
	// previous panel's tracked bindings and instances.
	if err := g.rtc.SelectTab(g.view.tabs, 1); err != nil {
		t.Fatalf("SelectTab details: %v", err)
	}
	if g.sliceInt(keyTabIndex) != 1 || g.sliceString(keyStatus) != "Viewing Details" {
		t.Fatalf("details tab store index=%d status=%q", g.sliceInt(keyTabIndex), g.sliceString(keyStatus))
	}
	assertBindingCount(t, g)
	tree := commitTree(t, win)
	if treeHasText(tree, g.loc.tabPreviewHint()) || !treeHasText(tree, g.loc.tabDetailsHint()) || !treeHasText(tree, "62%") {
		t.Fatalf("details panel content incorrect")
	}
	if err := g.store.Transaction(func(tx *wenyi.StoreTx) error {
		return tx.Set(g.slice, keyQuota, wenyi.FloatValue(80))
	}); err != nil {
		t.Fatal(err)
	}
	tree = commitTree(t, win)
	if !treeHasText(tree, "80%") || treeHasText(tree, "62%") {
		t.Fatalf("details panel selector binding did not update to 80%%")
	}

	// Activity tab: panel binding tracks the keyed item count.
	if err := g.rtc.SelectTab(g.view.tabs, 2); err != nil {
		t.Fatalf("SelectTab activity: %v", err)
	}
	if g.sliceInt(keyTabIndex) != 2 || g.sliceString(keyStatus) != "Viewing Activity" {
		t.Fatalf("activity tab store index=%d status=%q", g.sliceInt(keyTabIndex), g.sliceString(keyStatus))
	}
	assertBindingCount(t, g)
	tree = commitTree(t, win)
	if !treeHasText(tree, g.loc.tabLifecycleTitle()) || !treeHasText(tree, "6 items") {
		t.Fatalf("activity panel content incorrect")
	}
	if treeHasText(tree, g.loc.tabDetailsHint()) {
		t.Fatalf("details panel was not released after tab switch")
	}

	// Creating an item updates both the keyed collection header and the
	// activity panel binding inside the transaction commit.
	if err := mustRoot(t, g, g.view.newItemButton).Activate(); err != nil {
		t.Fatalf("New item Activate: %v", err)
	}
	handlers := g.rtc.Handlers(g.view.dialog)
	handlers.OnConfirm(mustRoot(t, g, g.view.dialog))
	tree = commitTree(t, win)
	if !treeHasText(tree, "7 items") {
		t.Fatalf("activity panel / collection count did not update to 7 items")
	}
	if g.sliceInt(keyTagCount) != 7 {
		t.Fatalf("tag count after create = %d", g.sliceInt(keyTagCount))
	}
	statusBeforePalette := g.sliceString(keyStatus)

	// Palette toggle swaps the explicit alternate Kit runtime definitions and
	// rebuilds the view while preserving section, tab, store data and status.
	oldView := g.view
	if err := mustRoot(t, g, g.view.paletteButton).Activate(); err != nil {
		t.Fatalf("palette Activate: %v", err)
	}
	if !g.pendingPalette || !g.sliceBool(keyDark) {
		t.Fatalf("palette toggle did not stage dark rebuild (pending=%v dark=%v)", g.pendingPalette, g.sliceBool(keyDark))
	}
	g.advance(1.0 / 60.0)
	if g.pendingPalette {
		t.Fatalf("palette rebuild did not consume pending flag")
	}
	if g.view == oldView {
		t.Fatalf("palette toggle did not rebuild the view")
	}
	if g.rtc != g.alternateRT || g.kit != g.alternate || g.view.kit != g.alternate || g.view.rtc != g.alternateRT {
		t.Fatalf("palette toggle did not switch to the explicit alternate runtime kit")
	}
	if g.view.section != mustSectionIndex(sectionCollections) || g.sliceInt(keyTabIndex) != 2 {
		t.Fatalf("palette toggle lost section/tab store state: view section=%d tab=%d", g.view.section, g.sliceInt(keyTabIndex))
	}
	if g.sliceString(keyName) != "Katherine Johnson" || g.sliceFloat(keyQuota) != 80 || g.sliceInt(keyTagCount) != 7 {
		t.Fatalf("palette toggle lost store data")
	}
	if got := g.sliceString(keyStatus); got != statusBeforePalette {
		t.Fatalf("palette toggle changed status: %q want %q", got, statusBeforePalette)
	}
	assertBindingCount(t, g)
	tree = commitTree(t, win)
	if !treeHasText(tree, g.loc.tabLifecycleTitle()) || !treeHasText(tree, "7 items") || !treeHasText(tree, g.loc.paletteActionLabel(true)) {
		t.Fatalf("dark rebuild did not preserve active Activity tab and palette button label")
	}
	if treeHasText(tree, g.loc.paletteActionLabel(false)) {
		t.Fatalf("dark rebuild still shows old palette action label")
	}
	// The sidebar is chrome (Background1) while the content canvas keeps
	// Background2; sample the content gutter after the palette toggle.
	pixel := capturePixel(t, win, 260, 836)
	if !colorNear(pixel, g.alternate.Palette().Background2, 2) {
		t.Fatalf("dark content background pixel = %+v, want %+v", pixel, g.alternate.Palette().Background2)
	}

	// Navigate in the dark palette and verify token-dependent content.
	navTo(t, g, win, sectionFoundations)
	tree = commitTree(t, win)
	if !treeHasText(tree, hexColor(g.alternate.Palette().BrandBackground)) {
		t.Fatalf("dark foundations missing dark brand hex %s", hexColor(g.alternate.Palette().BrandBackground))
	}
	if !treeHasText(tree, g.loc.paletteActionLabel(true)) {
		t.Fatalf("dark nav palette label missing")
	}

	// Toggle back to light through the rebuilt palette button.
	if err := mustRoot(t, g, g.view.paletteButton).Activate(); err != nil {
		t.Fatalf("palette back Activate: %v", err)
	}
	if !g.pendingPalette || g.sliceBool(keyDark) {
		t.Fatalf("palette toggle back did not stage light rebuild")
	}
	g.advance(1.0 / 60.0)
	if g.rtc != g.primaryRT || g.kit != g.primary || g.view.kit != g.primary {
		t.Fatalf("palette toggle back did not restore primary kit")
	}
	assertBindingCount(t, g)
	commitTree(t, win)
	pixel = capturePixel(t, win, 260, 836)
	if !colorNear(pixel, g.primary.Palette().Background2, 2) {
		t.Fatalf("light content background pixel = %+v, want %+v", pixel, g.primary.Palette().Background2)
	}
	if !treeHasText(commitTree(t, win), hexColor(g.primary.Palette().BrandBackground)) {
		t.Fatalf("light foundations missing light brand hex")
	}

	// Progress page: spinners tick through advance and the stepped bar is
	// bound to the store.
	navTo(t, g, win, sectionProgress)
	assertBindingCount(t, g)
	g.rtc.ResetStats()
	g.advance(1.0 / 60.0)
	if g.rtc.Stats().Ticks == 0 {
		t.Fatalf("advance did not tick runtime spinners on progress page")
	}
	if err := mustRoot(t, g, g.view.stepButton).Activate(); err != nil {
		t.Fatalf("Step progress Activate: %v", err)
	}
	if got := g.sliceFloat(keyStepProgress); math.Abs(got-0.46) > 1e-6 {
		t.Fatalf("step progress after first step = %v, want 0.46", got)
	}
	if got := g.sliceString(keyStatus); got != "Progress stepped to 46%" {
		t.Fatalf("step status = %q", got)
	}
	if got := mustRoot(t, g, g.view.stepProgress).Progress(); math.Abs(got-0.46) > 1e-6 {
		t.Fatalf("bound progress bar = %v", got)
	}
	if got := mustRoot(t, g, g.view.stepPctText).Text(); got != "46%" {
		t.Fatalf("bound progress percent = %q", got)
	}
}

func TestGalleryIndeterminateProgressAnimatesOnAdvance(t *testing.T) {
	g, win := newGalleryTestEnv(t, options{section: "progress"})
	if g.view.indeterminateBar == 0 {
		t.Fatalf("progress page indeterminate bar missing")
	}
	barRect, err := g.rootOf(g.view.indeterminateBar).Layout()
	if err != nil || barRect.W <= 40 {
		t.Fatalf("indeterminate bar layout = %+v err=%v", barRect, err)
	}
	sampleX := int(barRect.X) + 5
	sampleY := int(barRect.Y) + 2
	before := capturePixel(t, win, sampleX, sampleY)
	if !colorNear(before, g.kit.Palette().CompoundBrandBackground, 4) {
		t.Fatalf("indeterminate segment start pixel = %+v, want brand fill", before)
	}
	g.rtc.ResetStats()
	for i := 0; i < 9; i++ { // 0.15s -> 12.5% of the 1.2s cycle (~26px travel)
		g.advance(1.0 / 60.0)
	}
	if stats := g.rtc.Stats(); stats.Ticks == 0 {
		t.Fatalf("advance did not tick the indeterminate progress bar")
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit after ticks: %v", err)
	}
	after := capturePixel(t, win, sampleX, sampleY)
	if !colorNear(after, g.kit.Palette().Background6, 4) {
		t.Fatalf("indeterminate segment did not move: pixel %d = %+v, want track %+v", sampleX, after, g.kit.Palette().Background6)
	}
}

func TestGalleryStatusPatternTimerAndSpinner(t *testing.T) {
	opts := options{headless: true, width: 1200, height: 840, tab: 2}
	app := newGalleryTestApp(t, opts.width, opts.height)
	g, err := newGallery(app, opts)
	if err != nil {
		t.Fatalf("newGallery: %v", err)
	}
	var clockNS uint64
	if err := g.tasks.SetClock(func() uint64 { return clockNS }); err != nil {
		t.Fatalf("SetClock: %v", err)
	}
	win, err := app.NewWindow(wenyi.WindowOptions{Title: "timer-test", Width: opts.width, Height: opts.height})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	if err := g.start(win); err != nil {
		t.Fatalf("start: %v", err)
	}
	// Legacy --tab 2 maps to the Sync & status pattern.
	if g.view.section != mustSectionIndex(sectionStatus) {
		t.Fatalf("legacy tab 2 section = %d, want %d", g.view.section, mustSectionIndex(sectionStatus))
	}
	if err := win.Commit(true); err != nil {
		t.Fatal(err)
	}
	assertBindingCount(t, g)
	if got := mustRoot(t, g, g.view.syncProgress).Progress(); math.Abs(got-0.62) > 1e-6 {
		t.Fatalf("initial sync progress = %v, want 0.62", got)
	}
	if got := mustRoot(t, g, g.view.updateProgress).Progress(); math.Abs(got-0.45) > 1e-6 {
		t.Fatalf("initial update progress = %v, want 0.45", got)
	}
	g.rtc.ResetStats()
	g.advance(1.0 / 60.0)
	if g.rtc.Stats().Ticks == 0 {
		t.Fatalf("status pattern spinner did not tick")
	}

	// Advance the deterministic runtime clock past the page timer deadline and
	// pump the owner-thread task queue. The task writes the store; the binding
	// updates the native progress bar and percent text inside the commit.
	clockNS = uint64(400 * time.Millisecond)
	ran, err := g.tasks.Pump(4)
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
	ran, err = g.tasks.Pump(4)
	if err != nil || ran < 1 {
		t.Fatalf("second Pump timer ran=%d err=%v", ran, err)
	}
	if got := g.sliceFloat(keyUpdateProgress); math.Abs(got-0.55) > 1e-6 {
		t.Fatalf("update progress store after second timer = %v, want 0.55", got)
	}
	if got := mustRoot(t, g, g.view.updatePctText).Text(); got != "55%" {
		t.Fatalf("bound update percent after second timer = %q", got)
	}
}

func TestGalleryOverlaysTooltipsAndDialogScrim(t *testing.T) {
	g, win := newGalleryTestEnv(t, options{section: "overlays"})
	assertBindingCount(t, g)
	if g.view.dialogStateText == 0 || g.view.openDialogBtn == 0 || g.view.tooltipSample == 0 {
		t.Fatalf("overlay controls missing")
	}
	if got := mustRoot(t, g, g.view.dialogStateText).Text(); got != g.loc.dialogStateClosed() {
		t.Fatalf("initial dialog state = %q", got)
	}
	tipValue, err := g.rt.Components().GetProp(g.view.tooltipSample, fluent.RuntimePropText)
	if err != nil || tipValue.String != g.loc.overlaysTooltipDefaultText() {
		t.Fatalf("tooltip sample text = %q err=%v", tipValue.String, err)
	}
	if _, ok := g.rtc.Root(g.view.tooltipSample); !ok {
		t.Fatalf("tooltip sample has no live root")
	}
	tree := dumpTree(t, win)
	for _, want := range []string{"ContentDialog", "Tooltips", "Default", "Delayed 400ms", "Inverted", "Closed"} {
		if !treeHasText(tree, want) {
			t.Errorf("overlays tree missing %q", want)
		}
	}

	if err := win.Commit(true); err != nil {
		t.Fatal(err)
	}
	closedPx := capturePixel(t, win, 20, 300)

	if err := mustRoot(t, g, g.view.openDialogBtn).Activate(); err != nil {
		t.Fatalf("Open dialog Activate: %v", err)
	}
	if !g.sliceBool(keyDialogOpen) || !mustRoot(t, g, g.view.dialog).Open() {
		t.Fatalf("dialog did not open")
	}
	if got := mustRoot(t, g, g.view.dialogStateText).Text(); got != g.loc.dialogStateOpen() {
		t.Fatalf("dialog state after open = %q", got)
	}
	tree = commitTree(t, win)
	if !treeHasText(tree, g.loc.dialogTitle()) {
		t.Fatalf("dialog title missing from tree")
	}
	openPx := capturePixel(t, win, 20, 300)
	if colorNear(openPx, closedPx, 2) {
		t.Fatalf("dialog scrim did not dim window: open=%+v closed=%+v", openPx, closedPx)
	}

	handlers := g.rtc.Handlers(g.view.dialog)
	handlers.OnCancel(mustRoot(t, g, g.view.dialog))
	if g.sliceBool(keyDialogOpen) || mustRoot(t, g, g.view.dialog).Open() {
		t.Fatalf("cancel did not close dialog")
	}
	if got := mustRoot(t, g, g.view.dialogStateText).Text(); got != g.loc.dialogStateClosed() {
		t.Fatalf("dialog state after cancel = %q", got)
	}
	commitTree(t, win)
	backPx := capturePixel(t, win, 20, 300)
	if !colorNear(backPx, closedPx, 2) {
		t.Fatalf("scrim remained after dialog closed: %+v want %+v", backPx, closedPx)
	}

	// The --dialog startup option opens the dialog before the first capture.
	g2, win2 := newGalleryTestEnv(t, options{section: "overlays", dialog: true})
	if !g2.sliceBool(keyDialogOpen) || !mustRoot(t, g2, g2.view.dialog).Open() {
		t.Fatalf("startup --dialog did not open ContentDialog")
	}
	if got := mustRoot(t, g2, g2.view.dialogStateText).Text(); got != g2.loc.dialogStateOpen() {
		t.Fatalf("startup dialog state = %q", got)
	}
	commitTree(t, win2)
	startupPx := capturePixel(t, win2, 20, 300)
	if colorNear(startupPx, closedPx, 2) {
		t.Fatalf("startup dialog scrim not visible")
	}
}

func TestGalleryResponsiveGridAndScrollLayout(t *testing.T) {
	for _, tc := range []struct {
		width      int
		wantCols   int
		contentW   float64
		entryCellW float64
		entriesRow int
	}{
		{1200, 3, 896, 288, 3},
		{1024, 2, 720, 352, 2},
		{820, 1, 516, 516, 1},
	} {
		g, win := newGalleryTestEnv(t, options{section: "overview", width: tc.width, height: 840})
		if g.activeCols != tc.wantCols || g.view.builtCols != tc.wantCols {
			t.Fatalf("width %d activeCols=%d builtCols=%d want %d", tc.width, g.activeCols, g.view.builtCols, tc.wantCols)
		}
		near(t, "content width", float64(g.contentWidth), tc.contentW)
		tree := dumpTree(t, win)
		scroll := mustRect(t, tree, mainScrollName)
		near(t, "scroll x", scroll.X, 240)
		near(t, "scroll y", scroll.Y, 48)
		near(t, "scroll w", scroll.W, float64(tc.width-240))
		near(t, "scroll h", scroll.H, 792)

		rects := treeRects(tree)
		for _, inst := range []wenyi.ComponentInstance{
			g.view.statusText, g.view.resetButton, g.view.newItemButton,
			g.view.paletteButton, g.view.languageButton,
		} {
			r, err := g.rootOf(inst).Layout()
			if err != nil {
				t.Fatalf("width %d shell control layout: %v", tc.width, err)
			}
			if r.X < -0.5 || r.X+r.W > float32(tc.width)+0.5 {
				t.Fatalf("width %d shell control clipped: x=%.1f w=%.1f right=%.1f", tc.width, r.X, r.W, r.X+r.W)
			}
		}
		entryRects := make([]rect, 0, len(overviewEntrySections))
		for _, section := range overviewEntrySections {
			name := "overview.entry." + section
			r, ok := rects[name]
			if !ok {
				t.Fatalf("width %d missing entry card %s", tc.width, name)
			}
			near(t, name+" width", r.W, tc.entryCellW)
			if r.X < 272-1 || r.X+r.W > float64(tc.width-32)+1 {
				t.Fatalf("width %d entry %s out of content bounds: x=%.1f w=%.1f", tc.width, name, r.X, r.W)
			}
			entryRects = append(entryRects, r)
		}
		// Row rhythm: cards in a row share y; the next row starts below.
		firstY := entryRects[0].Y
		rowGap := 0.0
		for i := 1; i < len(entryRects); i++ {
			if i%tc.entriesRow == 0 {
				if entryRects[i].Y <= firstY {
					t.Fatalf("width %d entry row %d did not advance y: %v", tc.width, i/tc.entriesRow, entryRects[i])
				}
				rowGap = entryRects[i].Y - (entryRects[i-1].Y + entryRects[i-1].H)
				firstY = entryRects[i].Y
			} else {
				near(t, "entry row y", entryRects[i].Y, entryRects[i-1].Y)
				gap := entryRects[i].X - (entryRects[i-1].X + entryRects[i-1].W)
				near(t, "entry column gap", gap, float64(gridGap))
			}
		}
		if tc.wantCols > 1 && math.Abs(rowGap-float64(sectionGap)) > 1.0 {
			t.Fatalf("width %d entry row gap = %.2f, want %.2f", tc.width, rowGap, sectionGap)
		}
	}

	// Scrollable content: a long page overflows vertically and scrolls the
	// committed layout without affecting the fixed app bar/sidebar.
	g, win := newGalleryTestEnv(t, options{section: "foundations"})
	content, viewport := g.view.scrollArea.ContentExtent(), g.view.scrollArea.ViewportExtent()
	if content <= viewport || viewport <= 0 {
		t.Fatalf("foundations scroll metrics content=%.1f viewport=%.1f", content, viewport)
	}
	before := mustRect(t, dumpTree(t, win), "tile.foundations.headings")
	if g.view.scrollArea.MaxOffset() < 60 {
		t.Fatalf("foundations max offset = %.1f", g.view.scrollArea.MaxOffset())
	}
	if err := g.view.scrollArea.ScrollBy(60); err != nil {
		t.Fatalf("ScrollBy: %v", err)
	}
	commitTree(t, win)
	after := mustRect(t, dumpTree(t, win), "tile.foundations.headings")
	near(t, "scrolled tile y delta", before.Y-after.Y, 60)
	appbar := mustRect(t, dumpTree(t, win), "gallery.appbar")
	sidebar := mustRect(t, dumpTree(t, win), "gallery.sidebar")
	near(t, "appbar stays fixed", appbar.Y, 0)
	near(t, "sidebar stays fixed", sidebar.Y, 48)
}

func TestGallerySourceAvoidsPerPropertyWrites(t *testing.T) {
	forbidden := []string{
		".SetText(", ".SetLabel(", ".SetChecked(", ".SetFloatValue(", ".SetValue(",
		".SetProgress(", ".SetVisible(", ".SetOpen(", ".SetEnabled(", ".SetReadOnly(",
		".SetStringValue(", ".SetPlaceholder(",
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	checked := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		data, err := os.ReadFile(entry.Name())
		if err != nil {
			t.Fatalf("read %s: %v", entry.Name(), err)
		}
		checked++
		source := string(data)
		for _, pattern := range forbidden {
			if strings.Contains(source, pattern) {
				t.Errorf("%s contains direct per-property write %q", entry.Name(), pattern)
			}
		}
	}
	if checked < 8 {
		t.Fatalf("source audit inspected only %d gallery files", checked)
	}
}
