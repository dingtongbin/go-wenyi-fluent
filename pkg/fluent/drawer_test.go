// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestDrawerOverlayCompositionScrimFocusAndDismiss(t *testing.T) {
	app := newTestApp(t, 800, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 800, 600)
	root := resetRoot(t, win, p.Background2)
	row := kit.Row(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignCenter))
	before := kit.Button(row, "Before", fluent.DebugName("dr.before"))
	trigger := kit.Button(row, "Open", fluent.DebugName("dr.trigger"))
	after := kit.Button(row, "After", fluent.DebugName("dr.after"))

	var opens, closes, dismissed int
	var changes []bool
	var ctrl *fluent.DrawerController
	drawer := kit.Drawer(root,
		fluent.DrawerRight,
		fluent.DrawerOverlay,
		fluent.DrawerTitle("Filters"),
		fluent.DrawerLabel("Filter panel"),
		fluent.DrawerHeader(func(header *wenyi.Element) {
			kit.Text(header, "Header subtitle", fluent.Caption1, fluent.DebugName("dr.header.sub"))
		}),
		fluent.DrawerBody(func(body *wenyi.Element) {
			for i := 0; i < 24; i++ {
				kit.Button(body, "Filter option", fluent.Width(240), fluent.DebugName("dr.body.btn["+itoaTest(i)+"]"))
			}
		}),
		fluent.DrawerFooter(func(footer *wenyi.Element) {
			kit.Button(footer, "Apply", fluent.ButtonPrimary, fluent.DebugName("dr.footer.apply"))
		}),
		fluent.Width(340),
		fluent.MinWidth(240),
		fluent.MaxWidth(420),
		fluent.DrawerOnOpen(func() { opens++ }),
		fluent.DrawerOnClose(func() { closes++ }),
		fluent.DrawerOnOpenChange(func(open bool) { changes = append(changes, open) }),
		fluent.DrawerOnDismissed(func() { dismissed++ }),
		fluent.DrawerControl(func(c *fluent.DrawerController) { ctrl = c }),
		fluent.DebugName("dr.main"),
	)
	if ctrl == nil {
		t.Fatal("DrawerControl did not receive a controller")
	}
	if got := drawer.Element().DebugName(); got != "dr.main" {
		t.Fatalf("drawer root debug name = %q, want dr.main", got)
	}
	if drawer.Open() {
		t.Fatal("drawer should start closed")
	}
	commit(t, win)
	if debugVisibleByName(t, win, "dr.main.panel") || debugVisibleByName(t, win, "dr.main.scrim") {
		t.Fatal("closed drawer panel or scrim is visible")
	}
	if !menuNodeExists(t, win, "dr.main.header") || !menuNodeExists(t, win, "dr.main.header.title") ||
		!menuNodeExists(t, win, "dr.main.header.content") || !menuNodeExists(t, win, "dr.main.close") ||
		!menuNodeExists(t, win, "dr.main.body") || !menuNodeExists(t, win, "dr.main.body.content") ||
		!menuNodeExists(t, win, "dr.main.footer") || !menuNodeExists(t, win, "dr.main.footer.content") {
		t.Fatal("drawer composition nodes are missing")
	}

	if err := before.Focus(); err != nil {
		t.Fatalf("before.Focus: %v", err)
	}
	if err := ctrl.Show(); err != nil {
		t.Fatalf("Show: %v", err)
	}
	commit(t, win)
	if !drawer.Open() || opens != 1 || closes != 0 || dismissed != 0 ||
		len(changes) != 1 || !changes[0] {
		t.Fatalf("open state=%v opens=%d closes=%d dismissed=%d changes=%v",
			drawer.Open(), opens, closes, dismissed, changes)
	}
	if !debugVisibleByName(t, win, "dr.main.panel") || !debugVisibleByName(t, win, "dr.main.scrim") {
		t.Fatal("open overlay drawer panel/scrim not visible")
	}
	panelRect := layoutOf(t, elementByDebugName(t, win, "dr.main.panel"))
	if panelRect.W != 340 || panelRect.H != 600 || !popoverNear(panelRect.X, 800-340) || !popoverNear(panelRect.Y, 0) {
		t.Fatalf("right overlay panel rect = %+v, want width 340 height 600 at x=460", panelRect)
	}
	scrimRect := layoutOf(t, elementByDebugName(t, win, "dr.main.scrim"))
	if scrimRect.X != 0 || scrimRect.Y != 0 || scrimRect.W != 800 || scrimRect.H != 600 {
		t.Fatalf("scrim rect = %+v, want full viewport", scrimRect)
	}
	if info, _ := elementByDebugName(t, win, "dr.main.panel").A11y(); info.Role != wenyi.A11yRoleDialog || info.Name != "Filter panel" {
		t.Fatalf("overlay panel a11y = %+v, want Dialog/Filter panel", info)
	}
	if info, _ := elementByDebugName(t, win, "dr.main.close").A11y(); info.Role != wenyi.A11yRoleButton || info.Name != "Close drawer" {
		t.Fatalf("close button a11y = %+v, want Button/Close drawer", info)
	}
	tree := readTree(t, win)
	if !tree.hasText("Filters") || !tree.hasText("Header subtitle") || !tree.hasText("Apply") {
		t.Fatal("drawer header/footer text missing from tree")
	}

	// Header, body and footer stack vertically and the body fills between them.
	headerRect := layoutOf(t, elementByDebugName(t, win, "dr.main.header"))
	bodyRect := layoutOf(t, elementByDebugName(t, win, "dr.main.body"))
	footerRect := layoutOf(t, elementByDebugName(t, win, "dr.main.footer"))
	if !(headerRect.Y < bodyRect.Y && bodyRect.Y+bodyRect.H <= footerRect.Y+0.5) {
		t.Fatalf("header/body/footer layout wrong: header=%+v body=%+v footer=%+v", headerRect, bodyRect, footerRect)
	}
	if bodyRect.H <= 0 || footerRect.Y+footerRect.H > panelRect.Y+panelRect.H+0.5 {
		t.Fatalf("body/footer outside panel: panel=%+v body=%+v footer=%+v", panelRect, bodyRect, footerRect)
	}
	scroll := drawer.Scroll()
	if scroll == nil || !scroll.Valid() {
		t.Fatal("body scroll area missing")
	}
	if scroll.MaxOffset() <= 0 {
		t.Fatalf("body scroll MaxOffset = %v, want scrollable content", scroll.MaxOffset())
	}
	if err := scroll.ScrollBy(100); err != nil {
		t.Fatalf("body ScrollBy: %v", err)
	}
	if scroll.Offset() <= 0 {
		t.Fatalf("body scroll offset = %v after ScrollBy", scroll.Offset())
	}

	// Focus trap: body first control focused, outside controls disabled, Tab
	// stays inside the panel.
	bodyFirst := elementByDebugName(t, win, "dr.body.btn[0]")
	if !bodyFirst.Focused() {
		t.Fatal("drawer did not focus the first body control")
	}
	if before.Focusable() || trigger.Focusable() || after.Focusable() {
		t.Fatalf("focus trap left outside controls focusable: %v/%v/%v",
			before.Focusable(), trigger.Focusable(), after.Focusable())
	}
	if !bodyFirst.Focusable() || !elementByDebugName(t, win, "dr.main.close").Focusable() {
		t.Fatal("focus trap disabled inside controls")
	}
	injectKey(t, win, wenyi.KeyTab, 1) // Shift+Tab -> close button
	commit(t, win)
	if !elementByDebugName(t, win, "dr.main.close").Focused() {
		t.Fatal("Shift+Tab did not move to the close button inside the drawer")
	}
	injectKey(t, win, wenyi.KeyTab, 0) // Tab -> first body control
	commit(t, win)
	if !bodyFirst.Focused() {
		t.Fatal("Tab did not return to the first body control inside the drawer")
	}

	// Escape dismisses, restores focus and outside focusability.
	injectKey(t, win, 27, 0)
	commit(t, win)
	if drawer.Open() || closes != 1 || dismissed != 1 || !before.Focused() {
		t.Fatalf("Escape open=%v closes=%d dismissed=%d focus=%v", drawer.Open(), closes, dismissed, before.Focused())
	}
	if !before.Focusable() || !trigger.Focusable() || !after.Focusable() {
		t.Fatal("Escape did not restore outside focusability")
	}
	if debugVisibleByName(t, win, "dr.main.panel") || debugVisibleByName(t, win, "dr.main.scrim") {
		t.Fatal("Escape left panel or scrim visible")
	}

	// Backdrop (scrim) click dismisses without restoring focus to the old target.
	if err := before.Focus(); err != nil {
		t.Fatalf("before.Focus reopen: %v", err)
	}
	if err := ctrl.Show(); err != nil {
		t.Fatalf("Show backdrop: %v", err)
	}
	commit(t, win)
	dialogClickAt(t, win, 100, 300)
	if drawer.Open() || dismissed != 2 || closes != 2 {
		t.Fatalf("backdrop click open=%v dismissed=%d closes=%d", drawer.Open(), dismissed, closes)
	}
	if !before.Focusable() || !trigger.Focusable() || !after.Focusable() {
		t.Fatal("backdrop close did not restore outside focusability")
	}

	// Close button dismisses and restores focus to the previously focused target.
	if err := before.Focus(); err != nil {
		t.Fatalf("before.Focus close button: %v", err)
	}
	if err := ctrl.Show(); err != nil {
		t.Fatalf("Show close button: %v", err)
	}
	commit(t, win)
	clickElement(t, win, elementByDebugName(t, win, "dr.main.close"))
	if drawer.Open() || dismissed != 3 || closes != 3 || !before.Focused() {
		t.Fatalf("close button open=%v dismissed=%d closes=%d focus=%v",
			drawer.Open(), dismissed, closes, before.Focused())
	}

	// Programmatic Close does not emit dismissal; Dismiss does.
	if err := ctrl.Show(); err != nil {
		t.Fatalf("Show Close: %v", err)
	}
	commit(t, win)
	if err := drawer.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if drawer.Open() || closes != 4 || dismissed != 3 || !before.Focused() {
		t.Fatalf("Close open=%v closes=%d dismissed=%d focus=%v", drawer.Open(), closes, dismissed, before.Focused())
	}
	if err := ctrl.Show(); err != nil {
		t.Fatalf("Show Dismiss: %v", err)
	}
	commit(t, win)
	if err := drawer.Dismiss(); err != nil {
		t.Fatalf("Dismiss: %v", err)
	}
	if drawer.Open() || closes != 5 || dismissed != 4 {
		t.Fatalf("Dismiss open=%v closes=%d dismissed=%d", drawer.Open(), closes, dismissed)
	}
	// Toggle opens and closes without dismissal.
	drawer.Toggle()
	commit(t, win)
	if !drawer.Open() || opens != 6 {
		t.Fatalf("Toggle open=%v opens=%d", drawer.Open(), opens)
	}
	drawer.Toggle()
	commit(t, win)
	if drawer.Open() || dismissed != 4 {
		t.Fatalf("Toggle close open=%v dismissed=%d", drawer.Open(), dismissed)
	}

	// Policy: CloseOnEscape(false) ignores Escape but still allows backdrop.
	var escDismissed int
	var escCtrl *fluent.DrawerController
	noEsc := kit.Drawer(root,
		fluent.DrawerRight,
		fluent.DrawerTitle("No Escape"),
		fluent.DrawerBody(func(body *wenyi.Element) {
			kit.Button(body, "Inside", fluent.DebugName("dr.noesc.btn"))
		}),
		fluent.DrawerCloseOnEscape(false),
		fluent.DrawerOnDismissed(func() { escDismissed++ }),
		fluent.DrawerControl(func(c *fluent.DrawerController) { escCtrl = c }),
		fluent.DebugName("dr.noesc"),
	)
	commit(t, win)
	if err := noEsc.Show(); err != nil {
		t.Fatalf("noEsc Show: %v", err)
	}
	commit(t, win)
	injectKey(t, win, 27, 0)
	commit(t, win)
	if !noEsc.Open() {
		t.Fatal("Escape closed a drawer with CloseOnEscape(false)")
	}
	dialogClickAt(t, win, 80, 300)
	if noEsc.Open() || escDismissed != 1 {
		t.Fatalf("noEsc backdrop open=%v dismissed=%d", noEsc.Open(), escDismissed)
	}
	_ = escCtrl

	// Policy: CloseOnBackdrop(false) ignores backdrop clicks; Escape still closes.
	var backDismissed int
	noBack := kit.Drawer(root,
		fluent.DrawerRight,
		fluent.DrawerTitle("No Backdrop"),
		fluent.DrawerBody(func(body *wenyi.Element) {
			kit.Button(body, "Inside", fluent.DebugName("dr.noback.btn"))
		}),
		fluent.DrawerCloseOnBackdrop(false),
		fluent.DrawerOnDismissed(func() { backDismissed++ }),
		fluent.DebugName("dr.noback"),
	)
	commit(t, win)
	if err := noBack.Show(); err != nil {
		t.Fatalf("noBack Show: %v", err)
	}
	commit(t, win)
	dialogClickAt(t, win, 80, 300)
	if !noBack.Open() {
		t.Fatal("backdrop click closed a drawer with CloseOnBackdrop(false)")
	}
	injectKey(t, win, 27, 0)
	commit(t, win)
	if noBack.Open() || backDismissed != 1 {
		t.Fatalf("noBack Escape open=%v dismissed=%d", noBack.Open(), backDismissed)
	}

	// Policy: Scrim(false) hides the scrim; overlay backdrop still closes by
	// default and CloseButton(false) removes the header close button.
	noScrim := kit.Drawer(root,
		fluent.DrawerLeft,
		fluent.DrawerTitle("No Scrim"),
		fluent.DrawerScrim(false),
		fluent.DrawerCloseButton(false),
		fluent.DrawerBody(func(body *wenyi.Element) {
			kit.Button(body, "Inside", fluent.DebugName("dr.noscrim.btn"))
		}),
		fluent.DebugName("dr.noscrim"),
	)
	commit(t, win)
	if err := noScrim.Show(); err != nil {
		t.Fatalf("noScrim Show: %v", err)
	}
	commit(t, win)
	if debugVisibleByName(t, win, "dr.noscrim.scrim") {
		t.Fatal("Scrim(false) showed the scrim")
	}
	if menuNodeExists(t, win, "dr.noscrim.close") {
		t.Fatal("CloseButton(false) rendered a close button")
	}
	leftRect := layoutOf(t, elementByDebugName(t, win, "dr.noscrim.panel"))
	if !popoverNear(leftRect.X, 0) || leftRect.W != 320 {
		t.Fatalf("left overlay panel rect = %+v, want x=0 width 320", leftRect)
	}
	dialogClickAt(t, win, 700, 300)
	if noScrim.Open() {
		t.Fatal("overlay backdrop click did not close the scrimless drawer")
	}
}

func TestDrawerInlineOverlaySizingResizeCompactAndAlias(t *testing.T) {
	app := newTestApp(t, 800, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 800, 600)
	root := resetRoot(t, win, p.Background2)
	row := kit.Row(root, fluent.Padding(8), fluent.Gap(8), fluent.AlignItems(wenyi.AlignCenter))
	outside := kit.Button(row, "Outside", fluent.DebugName("dr.inline.outside"))

	var inlineCtrl *fluent.DrawerController
	inline := kit.Drawer(root,
		fluent.DrawerInline,
		fluent.DrawerLeft,
		fluent.DrawerTitle("Inline"),
		fluent.DrawerBody(func(body *wenyi.Element) {
			kit.Button(body, "Inline body", fluent.DebugName("dr.inline.body.btn"))
		}),
		fluent.Width(300),
		fluent.DrawerControl(func(c *fluent.DrawerController) { inlineCtrl = c }),
		fluent.DebugName("dr.inline"),
	)
	if inlineCtrl == nil {
		t.Fatal("inline controller missing")
	}
	commit(t, win)
	if debugVisibleByName(t, win, "dr.inline.panel") {
		t.Fatal("closed inline drawer panel is visible")
	}
	if err := inline.Show(); err != nil {
		t.Fatalf("inline Show: %v", err)
	}
	commit(t, win)
	if !debugVisibleByName(t, win, "dr.inline.panel") || debugVisibleByName(t, win, "dr.inline.scrim") {
		t.Fatal("inline panel visibility/scrim wrong")
	}
	panelRect := layoutOf(t, elementByDebugName(t, win, "dr.inline.panel"))
	if panelRect.W != 300 || panelRect.X != 0 || panelRect.H != 600 {
		t.Fatalf("inline left panel rect = %+v, want width 300 x=0 height 600", panelRect)
	}
	if info, _ := elementByDebugName(t, win, "dr.inline.panel").A11y(); info.Role != wenyi.A11yRoleGroup || info.Name != "Drawer" {
		t.Fatalf("inline panel a11y = %+v, want Group/Drawer", info)
	}
	// Inline drawers do not trap focus by default.
	if !outside.Focusable() || !elementByDebugName(t, win, "dr.inline.body.btn").Focusable() {
		t.Fatal("inline drawer disabled outside focusability")
	}
	if !elementByDebugName(t, win, "dr.inline.body.btn").Focused() {
		t.Fatal("inline drawer did not auto-focus its body control")
	}

	// Narrow window: inline width clamps to the viewport; wide window restores
	// the configured width. Reposition follows the new viewport.
	if err := app.Resize(260, 400, 260, 400, 1); err != nil {
		t.Fatalf("Resize narrow: %v", err)
	}
	commit(t, win)
	if err := inline.Reposition(); err != nil {
		t.Fatalf("inline Reposition narrow: %v", err)
	}
	commit(t, win)
	panelRect = layoutOf(t, elementByDebugName(t, win, "dr.inline.panel"))
	if panelRect.W != 260 || panelRect.H != 400 {
		t.Fatalf("narrow inline panel rect = %+v, want width 260 height 400", panelRect)
	}
	if err := app.Resize(1000, 600, 1000, 600, 1); err != nil {
		t.Fatalf("Resize wide: %v", err)
	}
	commit(t, win)
	if err := inline.Reposition(); err != nil {
		t.Fatalf("inline Reposition wide: %v", err)
	}
	commit(t, win)
	panelRect = layoutOf(t, elementByDebugName(t, win, "dr.inline.panel"))
	if panelRect.W != 300 || panelRect.H != 600 {
		t.Fatalf("wide inline panel rect = %+v, want width 300 height 600", panelRect)
	}
	// Switching the side aligns an inline panel to the right edge of the column.
	inline.SetSide(fluent.DrawerRight)
	if inline.Side() != fluent.DrawerRight {
		t.Fatalf("inline side = %q", inline.Side())
	}
	commit(t, win)
	panelRect = layoutOf(t, elementByDebugName(t, win, "dr.inline.panel"))
	if !popoverNear(panelRect.X+panelRect.W, 1000) {
		t.Fatalf("inline right panel rect = %+v, want right-aligned to 1000", panelRect)
	}
	if err := inline.Close(); err != nil {
		t.Fatalf("inline Close: %v", err)
	}
	commit(t, win)
	if debugVisibleByName(t, win, "dr.inline.panel") {
		t.Fatal("closed inline drawer still visible")
	}

	// Overlay sizing clamps between min/max and viewport bounds on resize.
	var overlayCtrl *fluent.DrawerController
	overlay := kit.Drawer(root,
		fluent.DrawerOverlay,
		fluent.DrawerLeft,
		fluent.DrawerTitle("Overlay"),
		fluent.DrawerBody(func(body *wenyi.Element) {
			kit.Button(body, "Overlay body", fluent.DebugName("dr.overlay.body.btn"))
		}),
		fluent.Width(400),
		fluent.MinWidth(240),
		fluent.MaxWidth(420),
		fluent.DrawerControl(func(c *fluent.DrawerController) { overlayCtrl = c }),
		fluent.DebugName("dr.overlay"),
	)
	commit(t, win)
	if overlayCtrl == nil {
		t.Fatal("overlay controller missing")
	}
	if err := overlay.Show(); err != nil {
		t.Fatalf("overlay Show: %v", err)
	}
	commit(t, win)
	overlayRect := layoutOf(t, elementByDebugName(t, win, "dr.overlay.panel"))
	if overlayRect.W != 400 || overlayRect.H != 600 || overlayRect.X != 0 {
		t.Fatalf("overlay wide panel rect = %+v, want width 400 x=0 height 600", overlayRect)
	}
	if err := app.Resize(300, 420, 300, 420, 1); err != nil {
		t.Fatalf("Resize overlay narrow: %v", err)
	}
	commit(t, win)
	if err := overlay.Reposition(); err != nil {
		t.Fatalf("overlay Reposition narrow: %v", err)
	}
	commit(t, win)
	overlayRect = layoutOf(t, elementByDebugName(t, win, "dr.overlay.panel"))
	if overlayRect.W != 300 || overlayRect.H != 420 {
		t.Fatalf("overlay narrow panel rect = %+v, want width 300 height 420", overlayRect)
	}
	if err := app.Resize(1000, 600, 1000, 600, 1); err != nil {
		t.Fatalf("Resize overlay wide: %v", err)
	}
	commit(t, win)
	if err := overlay.Reposition(); err != nil {
		t.Fatalf("overlay Reposition wide: %v", err)
	}
	commit(t, win)
	overlayRect = layoutOf(t, elementByDebugName(t, win, "dr.overlay.panel"))
	if overlayRect.W != 400 {
		t.Fatalf("overlay restored panel rect = %+v, want width 400", overlayRect)
	}
	overlay.SetSide(fluent.DrawerRight)
	commit(t, win)
	overlayRect = layoutOf(t, elementByDebugName(t, win, "dr.overlay.panel"))
	if !popoverNear(overlayRect.X+overlayRect.W, 1000) {
		t.Fatalf("overlay right panel rect = %+v, want right edge 1000", overlayRect)
	}
	if err := overlay.Close(); err != nil {
		t.Fatalf("overlay Close: %v", err)
	}
	_ = overlayCtrl

	// OverlayDrawer alias debug name and behavior.
	alias := kit.OverlayDrawer(root, fluent.DrawerTitle("Alias"), fluent.DrawerBody(func(body *wenyi.Element) {
		kit.Text(body, "Alias body")
	}))
	if alias.Element().DebugName() != "fluent.overlaydrawer" {
		t.Fatalf("overlay alias debug name = %q", alias.Element().DebugName())
	}
	commit(t, win)
	if err := alias.Show(); err != nil {
		t.Fatalf("alias Show: %v", err)
	}
	commit(t, win)
	if !debugVisibleByName(t, win, "fluent.overlaydrawer.panel") {
		t.Fatal("overlay alias panel not visible")
	}
	if err := alias.Close(); err != nil {
		t.Fatalf("alias Close: %v", err)
	}

	// Compact density tightens DrawerMetrics, panel width and close button.
	compactKit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	compact := compactKit.Design().Metrics.Drawer
	comfortable := fluent.WinUIMetrics().Drawer
	if comfortable.Width != 320 || comfortable.MinWidth != 240 || comfortable.MaxWidth != 480 ||
		comfortable.Padding != 16 || comfortable.HeaderMinHeight != 48 || comfortable.FooterPadding != 12 ||
		comfortable.CloseSize != 32 {
		t.Fatalf("comfortable DrawerMetrics = %+v", comfortable)
	}
	if compact.Width != 280 || compact.MinWidth != 200 || compact.MaxWidth != 420 ||
		compact.Padding != 12 || compact.HeaderMinHeight != 40 || compact.FooterPadding != 8 ||
		compact.CloseSize != 28 {
		t.Fatalf("compact DrawerMetrics = %+v", compact)
	}
	if compact.Width >= comfortable.Width || compact.MinWidth >= comfortable.MinWidth ||
		compact.MaxWidth >= comfortable.MaxWidth || compact.Padding >= comfortable.Padding ||
		compact.HeaderMinHeight >= comfortable.HeaderMinHeight || compact.FooterPadding >= comfortable.FooterPadding ||
		compact.CloseSize >= comfortable.CloseSize {
		t.Fatalf("compact DrawerMetrics %+v not tighter than comfortable %+v", compact, comfortable)
	}
	compactDrawer := compactKit.Drawer(root,
		fluent.DrawerOverlay,
		fluent.DrawerRight,
		fluent.DrawerTitle("Compact"),
		fluent.DrawerBody(func(body *wenyi.Element) {
			compactKit.Button(body, "Compact body", fluent.DebugName("dr.compact.body.btn"))
		}),
		fluent.DebugName("dr.compact"),
	)
	commit(t, win)
	if err := compactDrawer.Show(); err != nil {
		t.Fatalf("compact Show: %v", err)
	}
	commit(t, win)
	compactRect := layoutOf(t, elementByDebugName(t, win, "dr.compact.panel"))
	if compactRect.W != 280 || compactRect.H != 600 || !popoverNear(compactRect.X+compactRect.W, 1000) {
		t.Fatalf("compact drawer rect = %+v, want width 280 right-aligned", compactRect)
	}
	closeRect := layoutOf(t, elementByDebugName(t, win, "dr.compact.close"))
	if closeRect.W != 28 || closeRect.H != 28 {
		t.Fatalf("compact close button rect = %+v, want 28x28", closeRect)
	}
	if err := compactDrawer.Close(); err != nil {
		t.Fatalf("compact Close: %v", err)
	}
}
