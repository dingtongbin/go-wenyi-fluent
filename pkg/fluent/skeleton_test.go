// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestSkeletonShapesColorsA11yAndShimmerPhases(t *testing.T) {
	for _, tc := range []struct {
		name string
		p    fluent.Palette
	}{
		{"light", fluent.LightPalette()},
		{"dark", fluent.DarkPalette()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := newTestApp(t, 640, 420)
			kit := fluent.New(fluent.WithPalette(tc.p))
			if err := app.Use(kit); err != nil {
				t.Fatal(err)
			}
			p := kit.Palette()
			win := newTestWindow(t, app, 640, 420)
			root := resetRoot(t, win, p.Background2)
			col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

			rect := kit.Skeleton(col, fluent.SkeletonRectangle, fluent.Width(180), fluent.Height(20), fluent.DebugName("sk.rect"))
			circle := kit.Skeleton(col, fluent.SkeletonCircle, fluent.DebugName("sk.circle"))
			text := kit.Skeleton(col, fluent.SkeletonText, fluent.DebugName("sk.text"))
			custom := kit.Skeleton(col, fluent.SkeletonRectangle, fluent.Width(120), fluent.Height(12),
				fluent.SkeletonColor(wenyi.RGB(40, 50, 60)), fluent.SkeletonHighlightColor(wenyi.RGB(200, 210, 220)),
				fluent.SkeletonLabel("Loading records"), fluent.DebugName("sk.custom"))
			var ctrl *fluent.SkeletonController
			shimmer := kit.Skeleton(col, fluent.SkeletonRectangle, fluent.Width(200), fluent.Height(24),
				fluent.SkeletonShimmer(), fluent.SkeletonControl(func(c *fluent.SkeletonController) { ctrl = c }),
				fluent.DebugName("sk.shimmer"))
			commit(t, win)
			if err := col.Err(); err != nil {
				t.Fatalf("layout errors: %v", err)
			}

			if r := layoutOf(t, rect); r.W != 180 || r.H != 20 {
				t.Errorf("rect skeleton = %+v, want 180x20", r)
			}
			if r := layoutOf(t, circle); r.W != 32 || r.H != 32 {
				t.Errorf("circle skeleton = %+v, want 32x32", r)
			}
			if r := layoutOf(t, text); r.W != 240 || r.H != 12 {
				t.Errorf("text skeleton = %+v, want 240x12", r)
			}
			if r := layoutOf(t, custom); r.W != 120 || r.H != 12 {
				t.Errorf("custom skeleton = %+v, want 120x12", r)
			}
			// Shapes use palette-derived base color.
			img := capture(t, win)
			rr := layoutOf(t, rect)
			if got := img.at(int(rr.X+4), int(rr.Y+4)); !colorNear(got, p.Stroke2, 4) {
				t.Errorf("skeleton base pixel = %+v, want %+v", got, p.Stroke2)
			}
			cr := layoutOf(t, custom)
			if got := img.at(int(cr.X+4), int(cr.Y+3)); !colorNear(got, wenyi.RGB(40, 50, 60), 4) {
				t.Errorf("custom skeleton color = %+v, want 40,50,60", got)
			}

			// Accessibility: decorative hidden by default; labeled status.
			di, err := rect.A11y()
			if err != nil || di.Flags&wenyi.A11yFlagHidden == 0 {
				t.Errorf("decorative skeleton a11y = %+v err=%v, want hidden", di, err)
			}
			si, err := custom.A11y()
			if err != nil || si.Role != wenyi.A11yRoleStatus || si.Name != "Loading records" || si.Flags&wenyi.A11yFlagHidden != 0 {
				t.Errorf("labeled skeleton a11y = %+v err=%v, want Status/Loading records", si, err)
			}

			// Shimmer animation exists, advances deterministically with Seek
			// and paints different phases.
			if ctrl == nil || ctrl.Animation() == nil {
				t.Fatalf("shimmer animation missing")
			}
			if !ctrl.Active() {
				t.Errorf("shimmer not active by default")
			}
			info, err := ctrl.Animation().Info()
			if err != nil || info.State != wenyi.AnimationStatePlaying {
				t.Errorf("shimmer animation info = %+v err=%v, want playing", info, err)
			}
			if err := ctrl.Animation().Seek(0); err != nil {
				t.Fatalf("Seek(0): %v", err)
			}
			commit(t, win)
			phase0 := capture(t, win)
			sr := layoutOf(t, shimmer)
			base0 := phase0.at(int(sr.X+4), int(sr.Y+4))
			if !colorNear(base0, p.Stroke2, 6) {
				t.Errorf("phase 0 pixel = %+v, want base %+v", base0, p.Stroke2)
			}
			if err := ctrl.Animation().Seek(600); err != nil {
				t.Fatalf("Seek(600): %v", err)
			}
			commit(t, win)
			phase600 := capture(t, win)
			mid := phase600.at(int(sr.X+sr.W/2), int(sr.Y+sr.H/2))
			if colorNear(mid, base0, 4) {
				t.Errorf("phase 600 band pixel = %+v did not change from phase 0 %+v", mid, base0)
			}
			// The sweep travels: an early phase highlights the left side while a
			// later phase highlights the right side of the same placeholder.
			if err := ctrl.Animation().Seek(250); err != nil {
				t.Fatalf("Seek(250): %v", err)
			}
			commit(t, win)
			early := capture(t, win)
			leftHit := !colorNear(early.at(int(sr.X+sr.W*0.10), int(sr.Y+sr.H/2)), base0, 4)
			if err := ctrl.Animation().Seek(950); err != nil {
				t.Fatalf("Seek(950): %v", err)
			}
			commit(t, win)
			late := capture(t, win)
			rightHit := !colorNear(late.at(int(sr.X+sr.W*0.90), int(sr.Y+sr.H/2)), base0, 4)
			if !leftHit || !rightHit {
				t.Errorf("shimmer sweep did not travel: earlyLeft=%v lateRight=%v", leftHit, rightHit)
			}
			// Inactive hides the highlight and pauses animation.
			ctrl.SetActive(false)
			commit(t, win)
			if ctrl.Active() {
				t.Errorf("shimmer still active after SetActive(false)")
			}
			info, _ = ctrl.Animation().Info()
			if info.State != wenyi.AnimationStatePaused {
				t.Errorf("inactive animation state = %v, want paused", info.State)
			}
			inactive := capture(t, win)
			if got := inactive.at(int(sr.X+4), int(sr.Y+4)); !colorNear(got, p.Stroke2, 6) {
				t.Errorf("inactive shimmer pixel = %+v, want base %+v", got, p.Stroke2)
			}
			ctrl.SetActive(true)
			commit(t, win)
			info, _ = ctrl.Animation().Info()
			if !ctrl.Active() || info.State != wenyi.AnimationStatePlaying {
				t.Errorf("reactivated shimmer active=%v state=%v, want true/playing", ctrl.Active(), info.State)
			}
			// App.Frame advances the native timeline as well.
			if err := ctrl.Animation().Seek(0); err != nil {
				t.Fatalf("Seek(0) again: %v", err)
			}
			if err := app.Frame(0.3); err != nil {
				t.Fatalf("App.Frame: %v", err)
			}
			info, _ = ctrl.Animation().Info()
			if info.CurrentTimeMS == 0 {
				t.Errorf("App.Frame did not advance shimmer timeline: %+v", info)
			}
		})
	}
}

func TestSkeletonReducedMotionCompactHelpersAndRegistry(t *testing.T) {
	// Reduced-motion Design keeps a static placeholder with no animation.
	app := newTestApp(t, 640, 480)
	design := fluent.WinUIDesign(fluent.LightPalette())
	design.Appearance.ReducedMotion = true
	kit := fluent.New(fluent.WithDesign(design), fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 480)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStretch))

	var ctrl *fluent.SkeletonController
	reduced := kit.Skeleton(col, fluent.SkeletonRectangle, fluent.Width(180), fluent.Height(16),
		fluent.SkeletonShimmer(), fluent.SkeletonControl(func(c *fluent.SkeletonController) { ctrl = c }),
		fluent.DebugName("sk.reduced"))
	circle := kit.Skeleton(col, fluent.SkeletonCircle, fluent.DebugName("sk.compact.circle"))
	text := kit.Skeleton(col, fluent.SkeletonText, fluent.DebugName("sk.compact.text"))
	lines := kit.SkeletonText(col, 3, fluent.DebugName("sk.lines"))
	row := kit.SkeletonListRow(col, fluent.DebugName("sk.row"))
	card := kit.SkeletonCard(col, fluent.DebugName("sk.card"))
	reg, err := app.CreateComponent("fluent.skeleton", col, fluent.SkeletonProps{Shape: fluent.SkeletonCircle, DebugName: "reg.skeleton"})
	if err != nil {
		t.Fatalf("CreateComponent skeleton: %v", err)
	}
	commit(t, win)
	if ctrl == nil || ctrl.Animation() != nil {
		t.Errorf("reduced-motion skeleton animation = %v, want nil", ctrl)
	}
	if r := layoutOf(t, circle); r.W != 24 || r.H != 24 {
		t.Errorf("compact circle skeleton = %+v, want 24x24", r)
	}
	if r := layoutOf(t, text); r.H != 10 {
		t.Errorf("compact text skeleton height = %v, want 10", r.H)
	}
	img := capture(t, win)
	rr := layoutOf(t, reduced)
	if got := img.at(int(rr.X+4), int(rr.Y+4)); !colorNear(got, p.Stroke2, 4) {
		t.Errorf("reduced-motion skeleton pixel = %+v, want static base %+v", got, p.Stroke2)
	}
	if elementVisible(t, win, "sk.reduced.shimmer") {
		t.Errorf("reduced-motion shimmer highlight visible")
	}
	// Composition helpers.
	requireDebugNames(t, readTree(t, win),
		"sk.lines", "sk.lines.line[0]", "sk.lines.line[1]", "sk.lines.line[2]",
		"sk.row", "sk.row.avatar", "sk.row.texts", "sk.row.primary", "sk.row.secondary",
		"sk.card", "sk.card.header", "sk.card.avatar", "sk.card.texts", "sk.card.title", "sk.card.subtitle", "sk.card.body",
		"reg.skeleton",
	)
	if reg.DebugName() != "reg.skeleton" {
		t.Errorf("registry skeleton debug name = %q", reg.DebugName())
	}
	_ = lines
	_ = row
	_ = card
}
