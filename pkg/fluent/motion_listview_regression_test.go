// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"testing"
	"time"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestMotionTokensPerKitAndReducedMotion(t *testing.T) {
	design := fluent.WinUIDesign(fluent.LightPalette())
	design.Motion.ShortMS = 80
	design.Motion.MediumMS = 160
	design.Motion.LongMS = 320
	design.Motion.Standard = wenyi.EasingLinear
	design.Motion.Decelerate = wenyi.EasingEaseOut
	design.Motion.Accelerate = wenyi.EasingEaseIn
	kit := fluent.New(fluent.WithDesign(design))
	if got := kit.Motion(); got != design.Motion {
		t.Errorf("Kit.Motion = %+v, want %+v", got, design.Motion)
	}
	if got := kit.Design().Motion; got != design.Motion {
		t.Errorf("Design.Motion = %+v, want %+v", got, design.Motion)
	}
	def := fluent.DefaultMotionSpec()
	if def.ShortMS == 0 || def.MediumMS == 0 || def.LongMS == 0 ||
		def.Standard == 0 || def.Decelerate == 0 || def.Accelerate == 0 {
		t.Errorf("default motion tokens incomplete: %+v", def)
	}

	app := newTestApp(t, 760, 560)
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 760, 560)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))
	btn := kit.Button(col, "Animate", fluent.ButtonPrimary, fluent.DebugName("reg.motion.btn"))
	kit.Tabs(col, []fluent.TabItem{{Label: "One"}, {Label: "Two"}}, fluent.SelectTab(0), fluent.DebugName("reg.motion.tabs"))
	anchor := kit.Button(col, "Tip anchor", fluent.DebugName("reg.motion.anchor"))
	tip := kit.Tooltip(col, "Animated tip", fluent.Anchor(anchor), fluent.DebugName("reg.motion.tip"))
	dialog := kit.ContentDialog(col, "Motion dialog", "Body", fluent.DebugName("reg.motion.dialog"))
	commit(t, win)

	// Button hover/press state uses short standard motion.
	br := layoutOf(t, btn)
	if err := win.InjectPointer(wenyi.PointerMove, br.X+br.W/2, br.Y+br.H/2, 0); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	bstyle, err := btn.ComputedStyle()
	if err != nil {
		t.Fatal(err)
	}
	if bstyle.TransitionDurationMS != design.Motion.ShortMS ||
		bstyle.TransitionProperties&wenyi.StyleTransitionBackground == 0 ||
		bstyle.TransitionEasing != design.Motion.Standard {
		t.Errorf("button hover transition = duration:%d props:%#x easing:%d, want %d/bg/%d",
			bstyle.TransitionDurationMS, bstyle.TransitionProperties, bstyle.TransitionEasing,
			design.Motion.ShortMS, design.Motion.Standard)
	}

	// Tabs buttons also carry two-way rest transition metadata.
	tabBtn, err := elementByDebugName(t, win, "reg.motion.tabs.tab[0].button").ComputedStyle()
	if err != nil {
		t.Fatal(err)
	}
	if tabBtn.TransitionDurationMS != design.Motion.ShortMS ||
		tabBtn.TransitionProperties&wenyi.StyleTransitionBackground == 0 {
		t.Errorf("tab button rest transition = %+v, want short %d/bg", tabBtn, design.Motion.ShortMS)
	}

	// Tabs underline uses medium standard motion.
	ul := elementByDebugName(t, win, "reg.motion.tabs.tab[0].underline")
	ustyle, err := ul.ComputedStyle()
	if err != nil {
		t.Fatal(err)
	}
	if ustyle.TransitionDurationMS != design.Motion.MediumMS ||
		ustyle.TransitionProperties&wenyi.StyleTransitionBackground == 0 ||
		ustyle.TransitionEasing != design.Motion.Standard {
		t.Errorf("tab underline transition = %+v, want medium %d/bg/standard", ustyle, design.Motion.MediumMS)
	}

	// Native Tooltip/Modal open/close toggles display/visibility directly, so
	// Fluent must not leave inert transition metadata on them.
	tstyle, err := tip.ComputedStyle()
	if err != nil {
		t.Fatal(err)
	}
	if tstyle.TransitionDurationMS != 0 || tstyle.TransitionProperties != 0 {
		t.Errorf("tooltip has inert transition metadata: duration=%d props=%#x", tstyle.TransitionDurationMS, tstyle.TransitionProperties)
	}
	dstyle, err := dialog.ComputedStyle()
	if err != nil {
		t.Fatal(err)
	}
	if dstyle.TransitionDurationMS != 0 || dstyle.TransitionProperties != 0 {
		t.Errorf("dialog modal has inert transition metadata: duration=%d props=%#x", dstyle.TransitionDurationMS, dstyle.TransitionProperties)
	}
	scrimStyle, err := elementByDebugName(t, win, "reg.motion.dialog.scrim").ComputedStyle()
	if err != nil {
		t.Fatal(err)
	}
	if scrimStyle.TransitionDurationMS != 0 || scrimStyle.TransitionProperties != 0 {
		t.Errorf("dialog scrim has inert transition metadata: duration=%d props=%#x", scrimStyle.TransitionDurationMS, scrimStyle.TransitionProperties)
	}

	// Interrupted hover transition converges to the final rest state, and the
	// leave transition still carries the motion metadata.
	rest := kit.Palette().BrandBackground
	if err := app.Frame(0.04); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	mid, _ := btn.ComputedStyle()
	if colorNear(mid.Background, rest, 1) {
		t.Errorf("button background did not start transitioning: %+v", mid.Background)
	}
	if err := win.InjectPointer(wenyi.PointerMove, 2, 2, 0); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	leaveStyle, _ := btn.ComputedStyle()
	if leaveStyle.TransitionDurationMS != design.Motion.ShortMS ||
		leaveStyle.TransitionProperties&wenyi.StyleTransitionBackground == 0 {
		t.Errorf("button leave hover lost transition metadata: duration=%d props=%#x",
			leaveStyle.TransitionDurationMS, leaveStyle.TransitionProperties)
	}
	if err := app.Frame(0.04); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	leaveMid, _ := btn.ComputedStyle()
	if colorNear(leaveMid.Background, rest, 1) {
		t.Errorf("button leave snapped to rest instead of animating: %+v", leaveMid.Background)
	}
	if err := app.Frame(0.5); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	final, _ := btn.ComputedStyle()
	if !colorNear(final.Background, rest, 1) {
		t.Errorf("interrupted transition final background = %+v, want rest %+v", final.Background, rest)
	}

	// Reduced motion suppresses non-essential transitions deterministically.
	rmDesign := fluent.WinUIDesign(fluent.LightPalette())
	rmDesign.Appearance.ReducedMotion = true
	rmKit := fluent.New(fluent.WithNamespace("rmotion"), fluent.WithDesign(rmDesign))
	if err := app.Use(rmKit); err != nil {
		t.Fatal(err)
	}
	rmRoot := kit.Column(root, fluent.Padding(16), fluent.Gap(8))
	rmBtn := rmKit.Button(rmRoot, "Reduced", fluent.ButtonPrimary, fluent.DebugName("rm.btn"))
	rmKit.Tabs(rmRoot, []fluent.TabItem{{Label: "One"}, {Label: "Two"}}, fluent.DebugName("rm.tabs"))
	rmAnchor := rmKit.Button(rmRoot, "Anchor", fluent.DebugName("rm.anchor"))
	rmTip := rmKit.Tooltip(rmRoot, "Reduced tip", fluent.Anchor(rmAnchor), fluent.DebugName("rm.tip"))
	rmDialog := rmKit.ContentDialog(rmRoot, "Reduced dialog", "Body", fluent.DebugName("rm.dialog"))
	commit(t, win)
	rmr := layoutOf(t, rmBtn)
	_ = win.InjectPointer(wenyi.PointerMove, rmr.X+rmr.W/2, rmr.Y+rmr.H/2, 0)
	commit(t, win)
	for name, el := range map[string]*wenyi.Element{
		"button":    rmBtn,
		"tip":       rmTip,
		"dialog":    rmDialog,
		"underline": elementByDebugName(t, win, "rm.tabs.tab[0].underline"),
	} {
		st, err := el.ComputedStyle()
		if err != nil {
			t.Fatal(err)
		}
		if st.TransitionDurationMS != 0 || st.TransitionProperties != 0 {
			t.Errorf("reduced-motion %s kept transition: duration=%d props=%#x", name, st.TransitionDurationMS, st.TransitionProperties)
		}
	}
	_ = time.Millisecond
}

func TestListViewCustomRowTemplatesVirtualizationAndRegistry(t *testing.T) {
	app := newTestApp(t, 760, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 760, 520)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	rows := make([]fluent.ListViewRow, 1000)
	for i := range rows {
		row := fluent.ListViewRow{
			ID:        fmt.Sprintf("row-%d", i),
			Text:      fmt.Sprintf("Entry %04d", i),
			Secondary: fmt.Sprintf("Secondary line %04d", i),
			Disabled:  i == 1,
		}
		if i == 0 {
			row.Leading = func(host *wenyi.Element) {
				kit.Badge(host, "L", fluent.DebugName("reg.lv.leading.badge"))
			}
			row.Trailing = func(host *wenyi.Element) {
				kit.Icon(host, fluent.IconMore, fluent.DebugName("reg.lv.trailing.icon"))
			}
		} else {
			row.Icon = fluent.IconDocument
		}
		rows[i] = row
	}
	var selected []int64
	lv := kit.ListView(col, fluent.ListViewRows(rows...), fluent.Width(420), fluent.Height(180),
		fluent.OnSelect(func(i int64) { selected = append(selected, i) }), fluent.DebugName("reg.lv"))
	commit(t, win)
	if lv.Err() != nil {
		t.Fatalf("ListView error: %v", lv.Err())
	}
	if lv.ItemCount() != 1000 {
		t.Fatalf("custom ListView count = %d, want 1000", lv.ItemCount())
	}
	tree := readTree(t, win)
	if tree.findTextNode("Entry 0000") == nil || tree.findTextNode("Secondary line 0000") == nil {
		t.Error("first custom row primary/secondary text not materialized")
	}
	if tree.findTextNode("Entry 0500") != nil {
		t.Error("offscreen custom row was materialized")
	}
	missing := []string{}
	for _, name := range []string{
		"reg.lv.row[0].content", "reg.lv.row[0].texts",
		"reg.lv.row[0].primary", "reg.lv.row[0].secondary",
		"reg.lv.row[0].leading", "reg.lv.row[0].trailing",
		"reg.lv.row[1].icon",
	} {
		if !hasDebugName(t, win, name) {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		t.Errorf("custom row template debug nodes missing: %v", missing)
	}
	if len(tree.Nodes) > 180 {
		t.Errorf("custom ListView materialized %d nodes, want bounded visible window", len(tree.Nodes))
	}
	rowStyle, err := elementByDebugName(t, win, "reg.lv.row[0]").ComputedStyle()
	if err != nil {
		t.Fatal(err)
	}
	if rowStyle.TransitionDurationMS != 0 || rowStyle.TransitionProperties != 0 {
		t.Errorf("ListView row carries non-functional transition metadata: duration=%d props=%#x",
			rowStyle.TransitionDurationMS, rowStyle.TransitionProperties)
	}
	// Two-line rows are taller than the single-line item height.
	rowRect := layoutOf(t, elementByDebugName(t, win, "reg.lv.row[0]"))
	if rowRect.H <= kit.Design().Metrics.ListView.Medium.ItemHeight {
		t.Errorf("two-line row height = %v, want > item height", rowRect.H)
	}
	// Selection and scroll-to-index remain native/virtualized.
	if err := lv.Select(2); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if len(selected) != 1 || selected[0] != 2 {
		t.Errorf("custom ListView selection callbacks = %v, want [2]", selected)
	}
	if err := lv.ScrollTo(500 * float64(rowRect.H)); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	tree = readTree(t, win)
	if tree.findTextNode("Entry 0500") == nil {
		t.Error("ScrollTo did not materialize custom row 500")
	}
	if tree.findTextNode("Entry 0000") != nil {
		t.Error("custom ListView kept offscreen row 0 after scroll")
	}
	// Disabled row cannot be selected by pointer activation.
	if err := lv.ScrollTo(0); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	before := len(selected)
	pointerClick(t, win, layoutOf(t, elementByDebugName(t, win, "reg.lv.row[1]")))
	commit(t, win)
	if len(selected) != before {
		t.Errorf("disabled custom row pointer selection changed callbacks: %v", selected)
	}

	// Runtime registry props rebuild custom row content declaratively.
	reg, err := app.CreateComponent("fluent.listview", col, fluent.ListViewProps{
		Rows: []fluent.ListViewRow{
			{Text: "Registry primary", Secondary: "Registry secondary", Icon: fluent.IconInfo},
			{Text: "Registry second"},
		},
		Width: 320, Height: 120, DebugName: "reg.lv.registry",
	})
	if err != nil {
		t.Fatalf("CreateComponent custom listview: %v", err)
	}
	commit(t, win)
	if reg.ItemCount() != 2 || !hasDebugName(t, win, "reg.lv.registry.row[0].primary") ||
		!hasDebugName(t, win, "reg.lv.registry.row[0].secondary") {
		t.Errorf("registry custom ListView rows not rebuilt: count=%d", reg.ItemCount())
	}
	// Compact density uses smaller rows.
	compactKit := fluent.New(fluent.WithNamespace("compactlv"), fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(compactKit); err != nil {
		t.Fatal(err)
	}
	compact := compactKit.ListView(col, fluent.ListViewRows(compactKitRows()), fluent.Width(300), fluent.Height(100), fluent.DebugName("reg.lv.compact"))
	commit(t, win)
	if r := layoutOf(t, elementByDebugName(t, win, "reg.lv.compact.row[0]")); r.H != 28 {
		t.Errorf("compact custom row height = %v, want 28", r.H)
	}
	_ = compact
}

func compactKitRows() fluent.ListViewRow {
	return fluent.ListViewRow{Text: "Compact"}
}
