// SPDX-License-Identifier: Apache-2.0

package main

import (
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func galleryElementByDebugName(t *testing.T, win *wenyi.Window, name string) *wenyi.Element {
	t.Helper()
	snap, err := win.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	node := snap.FindByDebugName(name)
	if node == nil {
		t.Fatalf("gallery tree missing debug name %q", name)
	}
	el, err := win.Wrap(node.ID)
	if err != nil {
		t.Fatalf("wrap %q: %v", name, err)
	}
	return el
}

func checkGalleryScrollbar(t *testing.T, label string, el *wenyi.Element, colors [4]wenyi.Color, thickness, radius float32) {
	t.Helper()
	if el == nil || !el.Valid() {
		t.Fatalf("%s: invalid scroll element", label)
	}
	if got := el.ScrollbarTrackColor(); got != colors[0] {
		t.Errorf("%s track color = %+v, want %+v", label, got, colors[0])
	}
	if got := el.ScrollbarThumbColor(); got != colors[1] {
		t.Errorf("%s thumb color = %+v, want %+v", label, got, colors[1])
	}
	if got := el.ScrollbarThumbHoverColor(); got != colors[2] {
		t.Errorf("%s thumb hover color = %+v, want %+v", label, got, colors[2])
	}
	if got := el.ScrollbarThumbPressedColor(); got != colors[3] {
		t.Errorf("%s thumb pressed color = %+v, want %+v", label, got, colors[3])
	}
	if got := el.Thickness(); got != thickness {
		t.Errorf("%s thickness = %v, want %v", label, got, thickness)
	}
	if got := el.ScrollbarRadius(); got != radius {
		t.Errorf("%s radius = %v, want %v", label, got, radius)
	}
}

func TestGalleryScrollAreasUseFluentScrollbarTokens(t *testing.T) {
	g, win := newGalleryTestEnv(t, options{section: "overview"})
	_ = commitTree(t, win)
	colors := g.kit.Palette()
	want := [4]wenyi.Color{colors.Background3, colors.ScrollbarOverlay, colors.StrokeAccessibleHover, colors.StrokeAccessiblePressed}
	checkGalleryScrollbar(t, "content ScrollArea", g.view.scrollArea, want, 12, 6)
	checkGalleryScrollbar(t, "navigation ScrollArea", g.view.navScroll, want, 12, 6)
	if g.view.scrollArea.MaxOffset() <= 0 {
		t.Fatalf("gallery content ScrollArea lacks overflow: max=%v", g.view.scrollArea.MaxOffset())
	}

	// Switch to the explicit alternate dark palette: rebuilt scroll areas use
	// the dark scrollbar tokens while keeping thickness/radius metrics.
	if err := mustRoot(t, g, g.view.paletteButton).Activate(); err != nil {
		t.Fatalf("palette Activate: %v", err)
	}
	g.advance(1.0 / 60.0)
	_ = commitTree(t, win)
	dark := g.alternate.Palette()
	wantDark := [4]wenyi.Color{dark.Background3, dark.ScrollbarOverlay, dark.StrokeAccessibleHover, dark.StrokeAccessiblePressed}
	if wantDark == want {
		t.Fatalf("light/dark scrollbar tokens are identical: %+v", want)
	}
	checkGalleryScrollbar(t, "dark content ScrollArea", g.view.scrollArea, wantDark, 12, 6)
	checkGalleryScrollbar(t, "dark navigation ScrollArea", g.view.navScroll, wantDark, 12, 6)

	// Catalog compact ScrollBar uses compact metrics (10/5).
	navTo(t, g, win, sectionCatalogPage)
	_ = commitTree(t, win)
	compact := galleryElementByDebugName(t, win, "gallery.catalog.compact.scrollbar")
	compactWant := [4]wenyi.Color{dark.Background3, dark.ScrollbarOverlay, dark.StrokeAccessibleHover, dark.StrokeAccessiblePressed}
	checkGalleryScrollbar(t, "compact catalog ScrollBar", compact, compactWant, 10, 5)
}
