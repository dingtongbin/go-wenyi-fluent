// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func showcaseActivate(t *testing.T, g *gallery, win *wenyi.Window, name string) {
	t.Helper()
	el := galleryElementByDebugName(t, win, name)
	if err := el.Activate(); err != nil {
		t.Fatalf("Activate %s: %v", name, err)
	}
	_ = g
}

func showcaseStatusKey(g *gallery) string {
	return g.sliceString(keyStatusMsg)
}

func showcaseVisible(t *testing.T, win *wenyi.Window, name string) bool {
	t.Helper()
	snap, err := win.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	node := snap.FindByDebugName(name)
	if node == nil {
		return false
	}
	el, err := win.Wrap(node.ID)
	if err != nil {
		return false
	}
	return el.Visible()
}

func TestGalleryShowcaseSidebarOverflowAndNewSections(t *testing.T) {
	g, win := newGalleryTestEnv(t, options{})
	_ = commitTree(t, win)
	if g.view.navScroll == nil {
		t.Fatal("navigation ScrollArea missing")
	}
	if g.view.navScroll.MaxOffset() <= 0 {
		t.Fatalf("navigation ScrollArea max offset = %v, want overflow for 19 sections", g.view.navScroll.MaxOffset())
	}
	if err := g.view.navScroll.ScrollBy(10000); err != nil {
		t.Fatalf("nav ScrollBy: %v", err)
	}
	_ = commitTree(t, win)
	sidebar := mustRect(t, dumpTree(t, win), "gallery.sidebar")
	last := mustRect(t, dumpTree(t, win), "nav.item."+sectionEngine)
	if last.Y < sidebar.Y-1 || last.Y+last.H > sidebar.Y+sidebar.H+1 {
		t.Fatalf("last navigation item %+v outside scrolled sidebar %+v", last, sidebar)
	}
	for _, id := range []string{sectionData, sectionNavigation, sectionPickers, sectionFeedback, sectionEngine} {
		navTo(t, g, win, id)
		tree := commitTree(t, win)
		if !treeHasText(tree, g.loc.sectionTitle(mustSectionIndex(id))) {
			t.Errorf("%s missing localized title", id)
		}
		if g.err != nil {
			t.Errorf("%s gallery error: %v", id, g.err)
		}
		if missing := g.loc.missingKeys(); len(missing) != 0 {
			t.Errorf("%s missing catalog keys: %v", id, missing)
		}
	}
}

func TestGalleryShowcaseDataAndNavigationInteractions(t *testing.T) {
	g, win := newGalleryTestEnv(t, options{})
	navTo(t, g, win, sectionData)
	_ = commitTree(t, win)
	for _, name := range []string{"gallery.data.grid", "gallery.data.tree"} {
		galleryElementByDebugName(t, win, name)
	}
	for _, tc := range []struct {
		button string
		status string
	}{
		{"gallery.data.grid.action.sort", "status.showcase.grid"},
		{"gallery.data.grid.action.filter", "status.showcase.grid"},
		{"gallery.data.grid.action.edit", "status.showcase.grid"},
		{"gallery.data.grid.action.scroll", "status.showcase.grid"},
		{"gallery.data.grid.action.clear", "status.showcase.grid"},
	} {
		showcaseActivate(t, g, win, tc.button)
		if got := showcaseStatusKey(g); got != tc.status {
			t.Errorf("%s status = %q, want %q", tc.button, got, tc.status)
		}
	}
	showcaseActivate(t, g, win, "gallery.data.tree.expandLazy")
	_ = commitTree(t, win)
	if got := showcaseStatusKey(g); got != "status.showcase.tree" {
		t.Errorf("tree expandLazy status = %q", got)
	}
	if !treeHasText(dumpTree(t, win), g.showcaseT("showcase.data.tree.lazyChild")+" 1") {
		t.Error("tree lazy expand did not render lazy children")
	}
	showcaseActivate(t, g, win, "gallery.data.tree.selectLeaf")
	showcaseActivate(t, g, win, "gallery.data.tree.focusLeaf")
	showcaseActivate(t, g, win, "gallery.data.tree.toggleRoot")
	_ = commitTree(t, win)

	navTo(t, g, win, sectionNavigation)
	_ = commitTree(t, win)
	for _, name := range []string{
		"gallery.navigation.view", "gallery.navigation.commandbar", "gallery.navigation.menubar",
		"gallery.navigation.menu", "gallery.navigation.breadcrumb", "gallery.navigation.pagination",
		"gallery.navigation.expander", "gallery.navigation.accordion",
	} {
		galleryElementByDebugName(t, win, name)
	}
	showcaseActivate(t, g, win, "gallery.navigation.view.toggle")
	showcaseActivate(t, g, win, "gallery.navigation.view.next")
	if got := showcaseStatusKey(g); got != "status.showcase.nav" {
		t.Errorf("navigation view status = %q", got)
	}
	showcaseActivate(t, g, win, "gallery.navigation.menubar.open")
	_ = commitTree(t, win)
	if got := showcaseStatusKey(g); got != "status.showcase.menu" {
		t.Errorf("menubar open status = %q", got)
	}
	_ = win.InjectKey(wenyi.KeyDown, 27, 0)
	_ = commitTree(t, win)
	showcaseActivate(t, g, win, "gallery.navigation.menu.open")
	_ = commitTree(t, win)
	if got := showcaseStatusKey(g); got != "status.showcase.menu" {
		t.Errorf("menu open status = %q", got)
	}
	_ = win.InjectKey(wenyi.KeyDown, 27, 0)
	_ = commitTree(t, win)
	showcaseActivate(t, g, win, "gallery.navigation.breadcrumb.narrow")
	if got := showcaseStatusKey(g); got != "status.showcase.breadcrumb" {
		t.Errorf("breadcrumb narrow status = %q", got)
	}
	showcaseActivate(t, g, win, "gallery.navigation.breadcrumb.wide")
	showcaseActivate(t, g, win, "gallery.navigation.pagination.next")
	if got := showcaseStatusKey(g); got != "status.showcase.page" {
		t.Errorf("pagination next status = %q", got)
	}
	showcaseActivate(t, g, win, "gallery.navigation.expander.toggle")
	showcaseActivate(t, g, win, "gallery.navigation.accordion.toggle")
	if got := showcaseStatusKey(g); got != "status.showcase.expand" {
		t.Errorf("expand/accordion status = %q", got)
	}
}

func TestGalleryShowcasePickerInteractions(t *testing.T) {
	g, win := newGalleryTestEnv(t, options{})
	navTo(t, g, win, sectionPickers)
	_ = commitTree(t, win)
	for _, name := range []string{
		"gallery.pickers.dropdown", "gallery.pickers.combobox", "gallery.pickers.number",
		"gallery.pickers.search", "gallery.pickers.rating", "gallery.pickers.calendar",
		"gallery.pickers.date", "gallery.pickers.time", "gallery.pickers.color",
		"gallery.pickers.tags.tag", "gallery.pickers.tags.people",
	} {
		galleryElementByDebugName(t, win, name)
	}
	showcaseActivate(t, g, win, "gallery.pickers.selectSecond")
	if got := showcaseStatusKey(g); got != "status.showcase.picker" {
		t.Errorf("select second status = %q", got)
	}
	showcaseActivate(t, g, win, "gallery.pickers.increment")
	showcaseActivate(t, g, win, "gallery.pickers.decrement")
	showcaseActivate(t, g, win, "gallery.pickers.rateUp")
	showcaseActivate(t, g, win, "gallery.pickers.rateDown")
	if got := showcaseStatusKey(g); got != "status.showcase.picker" {
		t.Errorf("number/rating status = %q", got)
	}
	showcaseActivate(t, g, win, "gallery.pickers.calendar.prev")
	showcaseActivate(t, g, win, "gallery.pickers.calendar.next")
	if got := showcaseStatusKey(g); got != "status.showcase.datetime" {
		t.Errorf("calendar status = %q", got)
	}
	showcaseActivate(t, g, win, "gallery.pickers.tags.add")
	if got := showcaseStatusKey(g); got != "status.showcase.tokens" {
		t.Errorf("tag add status = %q", got)
	}
	_ = commitTree(t, win)
	showcaseActivate(t, g, win, "gallery.pickers.tags.clear")
	showcaseActivate(t, g, win, "gallery.pickers.tags.addPerson")
	showcaseActivate(t, g, win, "gallery.pickers.tags.peopleClear")
	if got := showcaseStatusKey(g); got != "status.showcase.tokens" {
		t.Errorf("tag clear status = %q", got)
	}
	_ = commitTree(t, win)
	if !strings.Contains(g.showcaseT("showcase.pickers.tags.caption"), "+N") {
		t.Error("picker caption missing overflow hint")
	}
}

func TestGalleryShowcaseFeedbackAndEngineInteractions(t *testing.T) {
	g, win := newGalleryTestEnv(t, options{})
	navTo(t, g, win, sectionFeedback)
	_ = commitTree(t, win)
	for _, name := range []string{
		"gallery.feedback.popover", "gallery.feedback.flyout", "gallery.feedback.tip",
		"gallery.feedback.coachmark", "gallery.feedback.drawer", "gallery.feedback.overlayDrawer",
		"gallery.feedback.toast", "gallery.feedback.skeleton", "gallery.feedback.motion.tabs",
		"gallery.feedback.list", "gallery.feedback.persona",
	} {
		galleryElementByDebugName(t, win, name)
	}
	showcaseActivate(t, g, win, "gallery.feedback.openPopover")
	_ = commitTree(t, win)
	if !showcaseVisible(t, win, "gallery.feedback.popover.surface") {
		t.Error("popover did not open")
	}
	_ = win.InjectKey(wenyi.KeyDown, 27, 0)
	_ = commitTree(t, win)
	if showcaseVisible(t, win, "gallery.feedback.popover.surface") {
		t.Error("popover did not close on Escape")
	}
	showcaseActivate(t, g, win, "gallery.feedback.openFlyout")
	_ = commitTree(t, win)
	if !showcaseVisible(t, win, "gallery.feedback.flyout.surface") {
		t.Error("flyout did not open")
	}
	_ = win.InjectKey(wenyi.KeyDown, 27, 0)
	_ = commitTree(t, win)
	showcaseActivate(t, g, win, "gallery.feedback.openTip")
	_ = commitTree(t, win)
	if !showcaseVisible(t, win, "gallery.feedback.tip.surface") {
		t.Error("teaching tip did not open")
	}
	_ = win.InjectKey(wenyi.KeyDown, 27, 0)
	_ = commitTree(t, win)
	showcaseActivate(t, g, win, "gallery.feedback.openDrawer")
	_ = commitTree(t, win)
	if !showcaseVisible(t, win, "gallery.feedback.drawer.panel") {
		t.Error("drawer did not open")
	}
	_ = win.InjectKey(wenyi.KeyDown, 27, 0)
	_ = commitTree(t, win)
	showcaseActivate(t, g, win, "gallery.feedback.showToast")
	_ = commitTree(t, win)
	if !showcaseVisible(t, win, "gallery.feedback.toast.toast[gallery-showcase-toast]") {
		t.Error("toast did not show")
	}
	if got := showcaseStatusKey(g); got != "status.showcase.toast" {
		t.Errorf("toast status = %q", got)
	}
	showcaseActivate(t, g, win, "gallery.feedback.toggleShimmer")
	if got := showcaseStatusKey(g); got != "status.showcase.shimmer" {
		t.Errorf("shimmer toggle status = %q", got)
	}
	showcaseActivate(t, g, win, "gallery.feedback.motion.button")
	if got := showcaseStatusKey(g); got != "status.showcase.motion" {
		t.Errorf("motion status = %q", got)
	}
	showcaseActivate(t, g, win, "gallery.feedback.list.select")
	showcaseActivate(t, g, win, "gallery.feedback.list.scroll")
	if got := showcaseStatusKey(g); got != "status.showcase.list" {
		t.Errorf("list status = %q", got)
	}
	showcaseActivate(t, g, win, "gallery.feedback.presence.status.showcase.presence")
	if got := showcaseStatusKey(g); got != "status.showcase.presence" {
		t.Errorf("presence status = %q", got)
	}

	// Palette toggle rebuilds the new showcase section in the explicit dark kit.
	if err := mustRoot(t, g, g.view.paletteButton).Activate(); err != nil {
		t.Fatalf("palette Activate: %v", err)
	}
	g.advance(1.0 / 60.0)
	_ = commitTree(t, win)
	if !g.sliceBool(keyDark) || g.view.section != mustSectionIndex(sectionFeedback) {
		t.Fatalf("palette toggle did not preserve feedback section: dark=%v section=%d", g.sliceBool(keyDark), g.view.section)
	}
	galleryElementByDebugName(t, win, "gallery.feedback.skeleton")

	navTo(t, g, win, sectionEngine)
	_ = commitTree(t, win)
	for _, name := range []string{
		"gallery.engine.contextmenu", "gallery.engine.term", "gallery.engine.view3d",
		"gallery.engine.media", "gallery.engine.files",
	} {
		galleryElementByDebugName(t, win, name)
	}
	showcaseActivate(t, g, win, "gallery.engine.contextmenu.open")
	_ = commitTree(t, win)
	if got := showcaseStatusKey(g); got != "status.showcase.engine" {
		t.Errorf("context menu status = %q", got)
	}
	_ = win.InjectKey(wenyi.KeyDown, 27, 0)
	_ = commitTree(t, win)
	showcaseActivate(t, g, win, "gallery.engine.term.write")
	_ = commitTree(t, win)
	if got := showcaseStatusKey(g); got != "status.showcase.term" {
		t.Errorf("term write status = %q", got)
	}
	term := galleryElementByDebugName(t, win, "gallery.engine.term")
	if row, err := term.RowText(1); err != nil || !strings.Contains(row, g.showcaseT("showcase.engine.terminal.line")) {
		t.Errorf("term row 1 = %q err=%v, want written line", row, err)
	}
	showcaseActivate(t, g, win, "gallery.engine.view3d.probe")
	showcaseActivate(t, g, win, "gallery.engine.media.check")
	showcaseActivate(t, g, win, "gallery.engine.files.select")
	showcaseActivate(t, g, win, "gallery.engine.files.activate")
	if got := showcaseStatusKey(g); got != "status.showcase.engine" && got != "status.showcase.mediaUnavailable" {
		t.Errorf("engine action status = %q", got)
	}
}
