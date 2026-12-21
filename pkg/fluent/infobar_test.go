// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"math"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestInfoBarHorizontalActionResponsiveAndWrapping(t *testing.T) {
	app := newTestApp(t, 800, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 800, 600)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))

	var actionClicks, dismissCalls int
	var modes []fluent.InfoBarLayoutMode
	var ctrl *fluent.InfoBarController
	wide := kit.InfoBar(col, "Update ready", "Restart when convenient.", fluent.InfoBarSuccess,
		fluent.InfoBarHorizontal(true),
		fluent.Dismissible(),
		fluent.Width(600),
		fluent.InfoBarAction(func(action *wenyi.Element) {
			kit.Button(action, "Update now", fluent.ButtonPrimary, fluent.DebugName("ib.action.btn"),
				fluent.OnClick(func(*wenyi.Element) { actionClicks++ }))
		}),
		fluent.InfoBarOnModeChange(func(mode fluent.InfoBarLayoutMode) { modes = append(modes, mode) }),
		fluent.OnDismiss(func(*wenyi.Element) { dismissCalls++ }),
		fluent.InfoBarControl(func(c *fluent.InfoBarController) { ctrl = c }),
		fluent.DebugName("ib.wide"),
	)
	if ctrl == nil {
		t.Fatal("InfoBarControl did not receive a controller")
	}
	commit(t, win)
	if wide.Err() != nil {
		t.Fatalf("InfoBar error: %v", wide.Err())
	}
	if ctrl.Mode() != fluent.InfoBarLayoutHorizontal || !ctrl.Horizontal() || !ctrl.Responsive() || ctrl.Width() != 600 {
		t.Fatalf("wide controller mode=%q horizontal=%v responsive=%v width=%v",
			ctrl.Mode(), ctrl.Horizontal(), ctrl.Responsive(), ctrl.Width())
	}
	if len(modes) != 0 {
		t.Fatalf("initial layout should not emit mode change: %v", modes)
	}
	wideRect := layoutOf(t, wide)
	if wideRect.W != 600 || wideRect.H < 48 {
		t.Fatalf("wide InfoBar rect = %+v, want width 600 height >= 48", wideRect)
	}
	title := elementByDebugName(t, win, "ib.wide.title")
	message := elementByDebugName(t, win, "ib.wide.message")
	actionBtn := elementByDebugName(t, win, "ib.action.btn")
	dismiss := elementByDebugName(t, win, "ib.wide.dismiss")
	dismissBtn := elementByDebugName(t, win, "ib.wide.dismiss.button")
	titleRect := layoutOf(t, title)
	messageRect := layoutOf(t, message)
	actionRect := layoutOf(t, actionBtn)
	dismissRect := layoutOf(t, dismiss)
	if !popoverNear(titleRect.Y, messageRect.Y) {
		t.Fatalf("horizontal title/message not inline: title=%+v message=%+v texts=%+v action=%+v root=%+v",
			titleRect, messageRect, layoutOf(t, elementByDebugName(t, win, "ib.wide.texts")),
			layoutOf(t, actionBtn), wideRect)
	}
	if !(titleRect.X < messageRect.X) {
		t.Fatalf("horizontal message not after title: title=%+v message=%+v", titleRect, messageRect)
	}
	if gap := messageRect.X - (titleRect.X + titleRect.W); gap < 7 || gap > 10 {
		t.Fatalf("horizontal title/message gap = %v, want ~8", gap)
	}
	if !(actionRect.X > messageRect.X && actionRect.X+actionRect.W <= dismissRect.X+0.5) {
		t.Fatalf("action not at trailing edge before dismiss: action=%+v dismiss=%+v message=%+v", actionRect, dismissRect, messageRect)
	}
	if !debugVisibleByName(t, win, "ib.wide.action") {
		t.Fatal("action host hidden")
	}
	// Icon and dismiss overlay alignment remain pinned to the title line.
	iconRect := layoutOf(t, elementByDebugName(t, win, "ib.wide.icon.circle"))
	if !popoverNear(iconRect.Y, titleRect.Y+2) || !popoverNear(dismissRect.Y, titleRect.Y-4) {
		t.Fatalf("overlay alignment shifted: icon=%+v dismiss=%+v title=%+v", iconRect, dismissRect, titleRect)
	}
	if info, _ := wide.A11y(); info.Role != wenyi.A11yRoleStatus || info.Name != "Update ready" || info.Description != "Restart when convenient." {
		t.Fatalf("InfoBar a11y = %+v", info)
	}
	// Action activates, and Tab focus order moves from action to dismiss.
	pointerClick(t, win, layoutOf(t, actionBtn))
	commit(t, win)
	if actionClicks != 1 {
		t.Fatalf("action clicks = %d, want 1", actionClicks)
	}
	if err := actionBtn.Focus(); err != nil {
		t.Fatalf("action.Focus: %v", err)
	}
	commit(t, win)
	injectKey(t, win, wenyi.KeyTab, 0)
	commit(t, win)
	if !dismissBtn.Focused() {
		t.Fatal("Tab did not move from action content to the dismiss button")
	}

	// Narrow explicit width falls back to stacked layout; title above message,
	// action below right-aligned, overlays still aligned to title line.
	ctrl.SetWidth(300)
	commit(t, win)
	if ctrl.Mode() != fluent.InfoBarLayoutStacked || ctrl.Horizontal() {
		t.Fatalf("narrow controller mode = %q", ctrl.Mode())
	}
	if len(modes) != 1 || modes[0] != fluent.InfoBarLayoutStacked {
		t.Fatalf("mode changes = %v, want [stacked]", modes)
	}
	if got := layoutOf(t, wide).W; got != 300 {
		t.Fatalf("narrow width = %v, want 300", got)
	}
	titleRect = layoutOf(t, title)
	messageRect = layoutOf(t, message)
	actionRect = layoutOf(t, actionBtn)
	dismissRect = layoutOf(t, dismiss)
	if !(titleRect.Y < messageRect.Y) {
		t.Fatalf("stacked title/message not vertical: title=%+v message=%+v", titleRect, messageRect)
	}
	if !(actionRect.Y > messageRect.Y) {
		t.Fatalf("stacked action not below message: action=%+v message=%+v", actionRect, messageRect)
	}
	if actionRect.X+actionRect.W > wideRect.X+300+0.5 {
		t.Fatalf("stacked action escaped InfoBar width: action=%+v", actionRect)
	}
	if !popoverNear(layoutOf(t, elementByDebugName(t, win, "ib.wide.icon.circle")).Y, titleRect.Y+2) {
		t.Fatal("stacked icon alignment shifted")
	}
	// Widen again: horizontal restored and callback fires.
	ctrl.SetWidth(600)
	commit(t, win)
	if ctrl.Mode() != fluent.InfoBarLayoutHorizontal || len(modes) != 2 || modes[1] != fluent.InfoBarLayoutHorizontal {
		t.Fatalf("restored mode=%q changes=%v", ctrl.Mode(), modes)
	}
	if !popoverNear(layoutOf(t, title).Y, layoutOf(t, message).Y) {
		t.Fatal("restored horizontal layout is not inline")
	}
	// SetResponsive(false) forces stacked; SetResponsive(true) restores.
	ctrl.SetResponsive(false)
	commit(t, win)
	if ctrl.Mode() != fluent.InfoBarLayoutStacked || ctrl.Responsive() {
		t.Fatalf("SetResponsive(false) mode=%q responsive=%v", ctrl.Mode(), ctrl.Responsive())
	}
	if len(modes) != 3 || modes[2] != fluent.InfoBarLayoutStacked {
		t.Fatalf("mode changes after SetResponsive(false) = %v", modes)
	}
	ctrl.SetResponsive(true)
	commit(t, win)
	if ctrl.Mode() != fluent.InfoBarLayoutHorizontal || !ctrl.Responsive() {
		t.Fatalf("SetResponsive(true) mode=%q responsive=%v", ctrl.Mode(), ctrl.Responsive())
	}
	// Dismiss hides the bar and invokes OnDismiss.
	pointerClick(t, win, layoutOf(t, dismissBtn))
	commit(t, win)
	if dismissCalls != 1 || wide.Visible() {
		t.Fatalf("dismiss calls=%d visible=%v", dismissCalls, wide.Visible())
	}

	// Horizontal wrapping message still grows the surface height.
	long := "This message is intentionally long enough to wrap across several lines inside a wide horizontal Fluent InfoBar so the surface grows instead of clipping the copy or overflowing its bounds."
	longBar := kit.InfoBar(col, "Heads up", long, fluent.InfoBarInfo,
		fluent.InfoBarHorizontalMode(),
		fluent.Dismissible(),
		fluent.Width(520),
		fluent.InfoBarAction(func(action *wenyi.Element) {
			kit.Button(action, "Details", fluent.DebugName("ib.long.action"))
		}),
		fluent.DebugName("ib.long"),
	)
	commit(t, win)
	if longBar.Err() != nil {
		t.Fatalf("long InfoBar error: %v", longBar.Err())
	}
	longRect := layoutOf(t, longBar)
	longTitle := layoutOf(t, elementByDebugName(t, win, "ib.long.title"))
	longMessage := layoutOf(t, elementByDebugName(t, win, "ib.long.message"))
	if !popoverNear(longTitle.Y, longMessage.Y) {
		t.Fatalf("long horizontal layout is not inline: title=%+v message=%+v", longTitle, longMessage)
	}
	if longMessage.H < 40 {
		t.Fatalf("horizontal wrapped message height = %v, want >= 2 lines (title=%+v message=%+v bar=%+v)",
			longMessage.H, longTitle, longMessage, longRect)
	}
	if longRect.H <= 48 {
		t.Fatalf("horizontal wrapped InfoBar height = %v, want > 48", longRect.H)
	}

	// No action slot: no .action node; layout still works with dismiss only.
	plain := kit.InfoBar(col, "Saved", "All changes are stored.", fluent.InfoBarSuccess,
		fluent.InfoBarHorizontal(true), fluent.Width(500), fluent.DebugName("ib.plain"))
	commit(t, win)
	if plain.Err() != nil {
		t.Fatalf("plain InfoBar error: %v", plain.Err())
	}
	if hasDebugName(t, win, "ib.plain.action") {
		t.Fatal("InfoBar without Action created an .action node")
	}
	if !popoverNear(layoutOf(t, elementByDebugName(t, win, "ib.plain.title")).Y,
		layoutOf(t, elementByDebugName(t, win, "ib.plain.message")).Y) {
		t.Fatal("plain horizontal InfoBar title/message not inline")
	}
	if got := layoutOf(t, plain).H; got < 48 {
		t.Fatalf("plain InfoBar height = %v, want >= 48", got)
	}
}

func TestInfoBarResponsiveRefreshCompactAndTones(t *testing.T) {
	app := newTestApp(t, 800, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	res := p.WinUI()
	win := newTestWindow(t, app, 800, 600)
	root := resetRoot(t, win, p.Background2)

	var modes []fluent.InfoBarLayoutMode
	var ctrl *fluent.InfoBarController
	bar := kit.InfoBar(root, "Notice", "Responsive width", fluent.InfoBarWarning,
		fluent.InfoBarHorizontal(true),
		fluent.Dismissible(),
		fluent.InfoBarOnModeChange(func(mode fluent.InfoBarLayoutMode) { modes = append(modes, mode) }),
		fluent.InfoBarControl(func(c *fluent.InfoBarController) { ctrl = c }),
		fluent.DebugName("ib.resp"),
	)
	if ctrl == nil {
		t.Fatal("controller missing")
	}
	commit(t, win)
	if ctrl.Mode() != fluent.InfoBarLayoutHorizontal {
		t.Fatalf("wide root InfoBar mode = %q, want horizontal", ctrl.Mode())
	}
	if got := layoutOf(t, bar).W; got != 800 {
		t.Fatalf("auto-width InfoBar width = %v, want 800", got)
	}
	// Resize narrow and Refresh: falls back to stacked.
	if err := app.Resize(360, 600, 360, 600, 1); err != nil {
		t.Fatalf("Resize narrow: %v", err)
	}
	commit(t, win)
	ctrl.Refresh()
	commit(t, win)
	if ctrl.Mode() != fluent.InfoBarLayoutStacked || len(modes) != 1 || modes[0] != fluent.InfoBarLayoutStacked {
		t.Fatalf("narrow Refresh mode=%q modes=%v", ctrl.Mode(), modes)
	}
	if got := layoutOf(t, bar).W; got != 360 {
		t.Fatalf("narrow auto-width InfoBar width = %v, want 360", got)
	}
	if !(layoutOf(t, elementByDebugName(t, win, "ib.resp.title")).Y <
		layoutOf(t, elementByDebugName(t, win, "ib.resp.message")).Y) {
		t.Fatal("narrow refreshed InfoBar not stacked")
	}
	// Resize wide and Refresh: horizontal again.
	if err := app.Resize(800, 600, 800, 600, 1); err != nil {
		t.Fatalf("Resize wide: %v", err)
	}
	commit(t, win)
	ctrl.Refresh()
	commit(t, win)
	if ctrl.Mode() != fluent.InfoBarLayoutHorizontal || len(modes) != 2 || modes[1] != fluent.InfoBarLayoutHorizontal {
		t.Fatalf("wide Refresh mode=%q modes=%v", ctrl.Mode(), modes)
	}
	if !popoverNear(layoutOf(t, elementByDebugName(t, win, "ib.resp.title")).Y,
		layoutOf(t, elementByDebugName(t, win, "ib.resp.message")).Y) {
		t.Fatal("wide refreshed InfoBar not horizontal")
	}
	// Explicit width can be cleared to restore automatic width; NaN ignored.
	ctrl.SetWidth(300)
	commit(t, win)
	if ctrl.Width() != 300 || ctrl.Mode() != fluent.InfoBarLayoutStacked {
		t.Fatalf("SetWidth(300) width=%v mode=%q", ctrl.Width(), ctrl.Mode())
	}
	ctrl.SetWidth(float32(math.NaN()))
	if ctrl.Width() != 300 {
		t.Fatalf("NaN SetWidth changed width to %v", ctrl.Width())
	}
	ctrl.SetWidth(0)
	commit(t, win)
	if ctrl.Width() != 0 || ctrl.Mode() != fluent.InfoBarLayoutHorizontal {
		t.Fatalf("cleared width width=%v mode=%q", ctrl.Width(), ctrl.Mode())
	}
	// Custom breakpoint.
	ctrl.SetResponsive(true)
	custom := kit.InfoBar(root, "T", "M", fluent.InfoBarHorizontal(true),
		fluent.InfoBarHorizontalBreakpoint(200), fluent.Width(260), fluent.DebugName("ib.custom"))
	commit(t, win)
	if custom.Err() != nil {
		t.Fatal(custom.Err())
	}
	if !popoverNear(layoutOf(t, elementByDebugName(t, win, "ib.custom.title")).Y,
		layoutOf(t, elementByDebugName(t, win, "ib.custom.message")).Y) {
		t.Fatal("custom 200px breakpoint did not enable horizontal at 260px")
	}

	// Severity tones retain their WinUI backgrounds in horizontal layout with
	// action content, and compact density uses smaller horizontal geometry.
	toneBars := make([]*wenyi.Element, 0, 4)
	tones := []struct {
		name string
		tone fluent.InfoBarTone
		bg   wenyi.Color
	}{
		{"info", fluent.InfoBarInfo, res.AttentionBackground},
		{"success", fluent.InfoBarSuccess, res.SuccessBackground},
		{"warning", fluent.InfoBarWarning, res.CautionBackground},
		{"danger", fluent.InfoBarDanger, res.CriticalBackground},
	}
	for _, tone := range tones {
		el := kit.InfoBar(root, tone.name, "Message", tone.tone,
			fluent.InfoBarHorizontal(true), fluent.Width(500), fluent.Dismissible(),
			fluent.InfoBarAction(func(action *wenyi.Element) {
				kit.Button(action, "Act", fluent.DebugName("ib.tone."+tone.name+".action"))
			}),
			fluent.DebugName("ib.tone."+tone.name))
		toneBars = append(toneBars, el)
	}
	commit(t, win)
	for i, tone := range tones {
		el := toneBars[i]
		if el.Err() != nil {
			t.Fatalf("%s InfoBar error: %v", tone.name, el.Err())
		}
		if got := styleColor(debugNodeByName(t, win, "ib.tone."+tone.name), "background"); got != tone.bg {
			t.Errorf("%s background = %+v, want %+v", tone.name, got, tone.bg)
		}
		if !debugVisibleByName(t, win, "ib.tone."+tone.name+".action") {
			t.Errorf("%s action missing", tone.name)
		}
	}

	// Compact density metrics.
	compactKit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	app2 := newTestApp(t, 800, 400)
	if err := app2.Use(compactKit); err != nil {
		t.Fatal(err)
	}
	p2 := compactKit.Palette()
	win2 := newTestWindow(t, app2, 800, 400)
	root2 := resetRoot(t, win2, p2.Background2)
	compactBar := compactKit.InfoBar(root2, "Compact", "Inline compact message", fluent.InfoBarInfo,
		fluent.InfoBarHorizontal(true), fluent.Width(450), fluent.Dismissible(),
		fluent.InfoBarAction(func(action *wenyi.Element) {
			compactKit.Button(action, "Go", fluent.SizeSmall, fluent.DebugName("ib.compact.action"))
		}),
		fluent.DebugName("ib.compact"))
	commit(t, win2)
	if compactBar.Err() != nil {
		t.Fatalf("compact InfoBar error: %v", compactBar.Err())
	}
	if !popoverNear(layoutOf(t, elementByDebugName(t, win2, "ib.compact.title")).Y,
		layoutOf(t, elementByDebugName(t, win2, "ib.compact.message")).Y) {
		t.Fatal("compact 450px InfoBar not horizontal at 420px compact breakpoint")
	}
	if got := layoutOf(t, compactBar).H; got < 40 {
		t.Fatalf("compact InfoBar height = %v, want >= 40", got)
	}
	comfortable := fluent.WinUIMetrics().InfoBar
	compact := fluent.CompactMetrics().InfoBar
	if compact.HorizontalGap >= comfortable.HorizontalGap || compact.ActionGap >= comfortable.ActionGap ||
		compact.HorizontalBreakpoint >= comfortable.HorizontalBreakpoint {
		t.Fatalf("compact InfoBar responsive metrics not smaller: compact=%+v comfortable=%+v", compact, comfortable)
	}
}
