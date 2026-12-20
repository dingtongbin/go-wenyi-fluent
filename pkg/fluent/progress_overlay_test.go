// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"math"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

const progressOverlayMaskBleed = float32(2)

// progressTestFill resolves the Fluent progress tone fill from the palette
// independently of the kit implementation.
func progressTestFill(p fluent.Palette, tone fluent.ProgressTone) wenyi.Color {
	switch tone {
	case fluent.ProgressError:
		return p.PaletteRedBackground3
	case fluent.ProgressWarning:
		return p.PaletteDarkOrangeBackground3
	case fluent.ProgressSuccess:
		return p.PaletteGreenBackground3
	default:
		return p.CompoundBrandBackground
	}
}

type progressTestBar struct {
	name          string
	progress      float64
	vertical      bool
	indeterminate bool
	tone          fluent.ProgressTone
	thickness     fluent.ProgressThickness
	surface       wenyi.Color
	opts          []fluent.ProgressBarOption
}

// addProgressPureReference draws the expected Fluent progress visuals from
// plain containers only (no native ProgressBar). The reference stack mirrors
// the intended geometry: an opaque surface bleed that masks the native
// indicator, the rounded track, and the rounded accent fill or indeterminate
// segment. Shifting by overlayReferenceShift logical pixels preserves the
// fractional edge phase at every tested device scale.
func addProgressPureReference(
	t *testing.T,
	parent *wenyi.Element,
	rect wenyi.Rect,
	surface wenyi.Color,
	p fluent.Palette,
	fill wenyi.Color,
	radius float32,
	vertical bool,
	indeterminate bool,
	progress float64,
	horizontalFraction float32,
	verticalFraction float32,
) {
	t.Helper()
	wrapper := wenyi.NewContainer(parent, wenyi.NewStyle().
		Absolute().
		Left(rect.X+overlayReferenceShift).
		Top(rect.Y).
		Width(rect.W).
		Height(rect.H))
	if wrapper == nil || !wrapper.Valid() {
		t.Fatalf("progress reference wrapper is invalid")
	}
	// Opaque surface bleed behind the bar.
	_ = wenyi.NewContainer(wrapper, wenyi.NewStyle().
		Absolute().
		Left(-progressOverlayMaskBleed).Top(-progressOverlayMaskBleed).
		Right(-progressOverlayMaskBleed).Bottom(-progressOverlayMaskBleed).
		Background(surface))
	// Rounded Fluent track.
	_ = wenyi.NewContainer(wrapper, wenyi.NewStyle().
		Absolute().Left(0).Top(0).
		WidthPercent(100).HeightPercent(100).
		Background(p.Background6).
		Radius(radius))
	// Rounded accent fill or indeterminate segment.
	style := wenyi.NewStyle().
		Absolute().Left(0).
		Background(fill).
		Radius(radius)
	switch {
	case indeterminate && vertical:
		style = style.Top(0).WidthPercent(100).HeightPercent(verticalFraction * 100)
	case indeterminate:
		style = style.Top(0).WidthPercent(horizontalFraction * 100).HeightPercent(100)
	case vertical:
		style = style.Bottom(0).WidthPercent(100).HeightPercent(float32(progress) * 100)
	default:
		style = style.Top(0).WidthPercent(float32(progress) * 100).HeightPercent(100)
	}
	_ = wenyi.NewContainer(wrapper, style)
}

func progressOverlayRegionBounds(rect wenyi.Rect, scale float32, width, height int) (x0, y0, x1, y1 int) {
	pad := float64(progressOverlayMaskBleed + 1)
	x0 = int(math.Floor((float64(rect.X) - pad) * float64(scale)))
	y0 = int(math.Floor((float64(rect.Y) - pad) * float64(scale)))
	x1 = int(math.Ceil((float64(rect.X+rect.W) + pad) * float64(scale)))
	y1 = int(math.Ceil((float64(rect.Y+rect.H) + pad) * float64(scale)))
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > width {
		x1 = width
	}
	if y1 > height {
		y1 = height
	}
	return x0, y0, x1, y1
}

func progressOverlayRegionDiff(a, b *bmpImage, rect wenyi.Rect, scale float32) int {
	x0, y0, x1, y1 := progressOverlayRegionBounds(rect, scale, a.width, a.height)
	diff := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if a.at(x, y) != b.at(x, y) {
				diff++
			}
		}
	}
	return diff
}

// compareProgressOverlayRegion asserts that every pixel in the bar plus its
// surface bleed and a one-pixel margin matches the pure Fluent reference at the
// same fractional phase, and that no native #767676 fill pixel remains.
func compareProgressOverlayRegion(
	t *testing.T,
	label string,
	img *bmpImage,
	rect wenyi.Rect,
	scale float32,
	tol int,
) {
	t.Helper()
	shiftPx := int(math.Round(float64(overlayReferenceShift) * float64(scale)))
	x0, y0, x1, y1 := progressOverlayRegionBounds(rect, scale, img.width, img.height)
	mismatches := 0
	var firstMismatch string
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			rx := x + shiftPx
			if rx < 0 || rx >= img.width {
				t.Fatalf("%s: reference column %d out of capture bounds", label, rx)
			}
			got := img.at(x, y)
			want := img.at(rx, y)
			if !colorNear(got, want, tol) {
				mismatches++
				if firstMismatch == "" {
					firstMismatch = fmt.Sprintf("pixel(%d,%d) actual=%s %+v reference=%s %+v",
						x, y, overlayColorLabel(got), got, overlayColorLabel(want), want)
				}
			}
		}
	}
	if mismatches != 0 {
		t.Errorf("%s: %d/%d pixels differ from pure Fluent reference (tol %d); first: %s",
			label, mismatches, (x1-x0)*(y1-y0), tol, firstMismatch)
	}
	native := wenyi.RGBA(0x76, 0x76, 0x76, 255)
	leaks := 0
	var firstLeak string
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			got := img.at(x, y)
			if colorNear(got, native, 2) {
				leaks++
				if firstLeak == "" {
					firstLeak = fmt.Sprintf("pixel(%d,%d)=%s %+v", x, y, overlayColorLabel(got), got)
				}
			}
		}
	}
	if leaks != 0 {
		t.Errorf("%s: %d pixels near native core fill #767676; first: %s", label, leaks, firstLeak)
	}
}

func assertProgressBarInterior(
	t *testing.T,
	label string,
	img *bmpImage,
	rect wenyi.Rect,
	scale float32,
	bar progressTestBar,
	fill, track wenyi.Color,
	metrics fluent.ProgressMetrics,
) {
	t.Helper()
	at := func(fx, fy float32) wenyi.Color {
		x := int(math.Floor(float64(rect.X+rect.W*fx) * float64(scale)))
		y := int(math.Floor(float64(rect.Y+rect.H*fy) * float64(scale)))
		return img.at(x, y)
	}
	if bar.vertical {
		if bar.indeterminate {
			frac := metrics.IndeterminateVerticalFraction
			assertOverlayColorNear(t, label+" indeterminate segment", at(0.5, frac*0.5), fill, 2)
			assertOverlayColorNear(t, label+" indeterminate track", at(0.5, frac+(1-frac)*0.5), track, 2)
			return
		}
		p := float32(bar.progress)
		if p > 0 {
			assertOverlayColorNear(t, label+" vertical fill", at(0.5, 1-p*0.5), fill, 2)
		}
		if p < 1 {
			assertOverlayColorNear(t, label+" vertical track", at(0.5, (1-p)*0.5), track, 2)
		}
		return
	}
	if bar.indeterminate {
		frac := metrics.IndeterminateFraction
		assertOverlayColorNear(t, label+" indeterminate segment", at(frac*0.5, 0.5), fill, 2)
		assertOverlayColorNear(t, label+" indeterminate track", at(frac+(1-frac)*0.5, 0.5), track, 2)
		return
	}
	p := float32(bar.progress)
	if p > 0 {
		assertOverlayColorNear(t, label+" horizontal fill", at(p*0.5, 0.5), fill, 2)
	}
	if p < 1 {
		assertOverlayColorNear(t, label+" horizontal track", at(p+(1-p)*0.5, 0.5), track, 2)
	}
}

func testProgressOverlayCases(t *testing.T, width, height int, scale float32, palName string, pal fluent.Palette, backend overlayTestBackend, bars []progressTestBar, rootBg wenyi.Color) {
	t.Helper()
	app := newOverlayTestApp(t, width, height, scale, backend)
	kit := fluent.New(fluent.WithPalette(pal))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, width, height)
	root := resetRoot(t, win, rootBg)
	col := kit.Column(root, fluent.Padding(21.75), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))
	elements := make(map[string]*wenyi.Element, len(bars))
	for _, bar := range bars {
		opts := append([]fluent.ProgressBarOption{}, bar.opts...)
		if bar.tone != "" {
			opts = append(opts, bar.tone)
		}
		if bar.thickness != "" {
			opts = append(opts, bar.thickness)
		}
		if bar.vertical {
			opts = append(opts, fluent.Vertical())
		}
		if bar.indeterminate {
			opts = append(opts, fluent.Indeterminate())
		}
		if bar.surface.A != 0 {
			opts = append(opts, fluent.OnSurface(bar.surface))
		}
		el := kit.ProgressBar(col, bar.progress, opts...)
		if el == nil || !el.Valid() {
			t.Fatalf("%s: progress bar %q invalid: %v", palName, bar.name, el.Err())
		}
		elements[bar.name] = el
	}
	commit(t, win)
	metrics := kit.Design().Metrics.Progress
	radius := metrics.Radius
	// Build all references after the initial commit so each uses the committed
	// layout geometry of its real bar.
	for _, bar := range bars {
		el := elements[bar.name]
		rect := layoutOf(t, el)
		surface := bar.surface
		if surface.A == 0 {
			surface = p.Background1
		}
		fill := progressTestFill(p, bar.tone)
		if bar.tone == "" {
			fill = p.CompoundBrandBackground
		}
		addProgressPureReference(t, root, rect, surface, p, fill, radius,
			bar.vertical, bar.indeterminate, bar.progress,
			metrics.IndeterminateFraction, metrics.IndeterminateVerticalFraction)
	}
	commit(t, win)
	img := capture(t, win)
	for _, bar := range bars {
		rect := layoutOf(t, elements[bar.name])
		label := fmt.Sprintf("%s/%s", palName, bar.name)
		compareProgressOverlayRegion(t, label, img, rect, scale, 2)
		fill := progressTestFill(p, bar.tone)
		if bar.tone == "" {
			fill = p.CompoundBrandBackground
		}
		assertProgressBarInterior(t, label, img, rect, scale, bar, fill, p.Background6, metrics)
	}
}

func TestProgressBarOverlayOccludesNativeFill(t *testing.T) {
	palettes := []struct {
		name string
		p    fluent.Palette
	}{
		{"light", fluent.LightPalette()},
		{"dark", fluent.DarkPalette()},
	}
	bars := []progressTestBar{
		{name: "horizontal-brand-medium-62", progress: 0.62, tone: fluent.ProgressBrand, thickness: fluent.ProgressThicknessMedium,
			opts: []fluent.ProgressBarOption{fluent.Width(180)}},
		{name: "horizontal-success-large-100", progress: 1, tone: fluent.ProgressSuccess, thickness: fluent.ProgressThicknessLarge,
			opts: []fluent.ProgressBarOption{fluent.Width(180)}},
		{name: "horizontal-warning-medium-45", progress: 0.45, tone: fluent.ProgressWarning, thickness: fluent.ProgressThicknessMedium,
			opts: []fluent.ProgressBarOption{fluent.Width(180)}},
		{name: "horizontal-error-large-30", progress: 0.30, tone: fluent.ProgressError, thickness: fluent.ProgressThicknessLarge,
			opts: []fluent.ProgressBarOption{fluent.Width(180)}},
		{name: "horizontal-brand-large-0", progress: 0, tone: fluent.ProgressBrand, thickness: fluent.ProgressThicknessLarge,
			opts: []fluent.ProgressBarOption{fluent.Width(180)}},
		{name: "vertical-brand-large-62", progress: 0.62, vertical: true, tone: fluent.ProgressBrand, thickness: fluent.ProgressThicknessLarge,
			opts: []fluent.ProgressBarOption{fluent.Width(4), fluent.Height(56)}},
		{name: "vertical-success-large-100", progress: 1, vertical: true, tone: fluent.ProgressSuccess, thickness: fluent.ProgressThicknessLarge,
			opts: []fluent.ProgressBarOption{fluent.Width(4), fluent.Height(56)}},
		{name: "vertical-warning-large-0", progress: 0, vertical: true, tone: fluent.ProgressWarning, thickness: fluent.ProgressThicknessLarge,
			opts: []fluent.ProgressBarOption{fluent.Width(4), fluent.Height(56)}},
		{name: "vertical-error-medium-45", progress: 0.45, vertical: true, tone: fluent.ProgressError, thickness: fluent.ProgressThicknessMedium,
			opts: []fluent.ProgressBarOption{fluent.Width(2), fluent.Height(56)}},
	}
	for _, pal := range palettes {
		for _, scale := range []float32{1, 1.5, 2} {
			for _, backend := range overlayTestBackends() {
				t.Run(fmt.Sprintf("%s_s%v_%s", pal.name, scale, backend.name), func(t *testing.T) {
					testProgressOverlayCases(t, 540, 440, scale, pal.name, pal.p, backend, bars, pal.p.Background1)
				})
			}
		}
	}
}

func TestProgressBarIndeterminateOverlayOccludesNativeFill(t *testing.T) {
	palettes := []struct {
		name string
		p    fluent.Palette
	}{
		{"light", fluent.LightPalette()},
		{"dark", fluent.DarkPalette()},
	}
	bars := []progressTestBar{
		{name: "horizontal-indeterminate-brand-large", indeterminate: true, tone: fluent.ProgressBrand, thickness: fluent.ProgressThicknessLarge,
			opts: []fluent.ProgressBarOption{fluent.Width(180)}},
		{name: "horizontal-indeterminate-warning-medium", indeterminate: true, tone: fluent.ProgressWarning, thickness: fluent.ProgressThicknessMedium,
			opts: []fluent.ProgressBarOption{fluent.Width(180)}},
		{name: "vertical-indeterminate-brand-large", indeterminate: true, vertical: true, tone: fluent.ProgressBrand, thickness: fluent.ProgressThicknessLarge,
			opts: []fluent.ProgressBarOption{fluent.Width(4), fluent.Height(56)}},
		{name: "vertical-indeterminate-error-medium", indeterminate: true, vertical: true, tone: fluent.ProgressError, thickness: fluent.ProgressThicknessMedium,
			opts: []fluent.ProgressBarOption{fluent.Width(2), fluent.Height(56)}},
	}
	for _, pal := range palettes {
		for _, scale := range []float32{1, 1.5, 2} {
			for _, backend := range overlayTestBackends() {
				t.Run(fmt.Sprintf("%s_s%v_%s", pal.name, scale, backend.name), func(t *testing.T) {
					testProgressOverlayCases(t, 540, 240, scale, pal.name, pal.p, backend, bars, pal.p.Background1)
				})
			}
		}
	}
}

func TestProgressBarOverlayMaskUsesDeclaredSurface(t *testing.T) {
	palettes := []struct {
		name    string
		p       fluent.Palette
		surface wenyi.Color
	}{
		{"light", fluent.LightPalette(), wenyi.RGBA(236, 240, 246, 255)},
		{"dark", fluent.DarkPalette(), wenyi.RGBA(48, 60, 72, 255)},
	}
	for _, pal := range palettes {
		for _, backend := range overlayTestBackends() {
			t.Run(fmt.Sprintf("%s_%s", pal.name, backend.name), func(t *testing.T) {
				bars := []progressTestBar{
					{name: "horizontal-determinate", progress: 0.5, tone: fluent.ProgressBrand, thickness: fluent.ProgressThicknessLarge,
						surface: pal.surface, opts: []fluent.ProgressBarOption{fluent.Width(180)}},
					{name: "horizontal-indeterminate", indeterminate: true, tone: fluent.ProgressSuccess, thickness: fluent.ProgressThicknessLarge,
						surface: pal.surface, opts: []fluent.ProgressBarOption{fluent.Width(180)}},
					{name: "vertical-determinate", vertical: true, progress: 0.62, tone: fluent.ProgressWarning, thickness: fluent.ProgressThicknessLarge,
						surface: pal.surface, opts: []fluent.ProgressBarOption{fluent.Width(4), fluent.Height(56)}},
				}
				testProgressOverlayCases(t, 540, 200, 1.5, pal.name, pal.p, backend, bars, pal.surface)
			})
		}
	}
}

func TestProgressBarOverlayUpdatesAndValueEvents(t *testing.T) {
	for _, pal := range []struct {
		name string
		p    fluent.Palette
	}{
		{"light", fluent.LightPalette()},
		{"dark", fluent.DarkPalette()},
	} {
		for _, backend := range overlayTestBackends() {
			t.Run(fmt.Sprintf("%s_%s", pal.name, backend.name), func(t *testing.T) {
				const scale = float32(1.5)
				app := newOverlayTestApp(t, 540, 120, scale, backend)
				kit := fluent.New(fluent.WithPalette(pal.p))
				if err := app.Use(kit); err != nil {
					t.Fatal(err)
				}
				p := kit.Palette()
				win := newTestWindow(t, app, 540, 120)
				root := resetRoot(t, win, p.Background1)
				col := kit.Column(root, fluent.Padding(21.75), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))
				var events []float64
				bar := kit.ProgressBar(col, 0.25,
					fluent.Width(180),
					fluent.ProgressThicknessLarge,
					fluent.ProgressError,
					fluent.OnValueChange(func(v float64) { events = append(events, v) }),
				)
				commit(t, win)
				metrics := kit.Design().Metrics.Progress
				rect := layoutOf(t, bar)
				beforeRef := capture(t, win)
				addProgressPureReference(t, root, rect, p.Background1, p, p.PaletteRedBackground3,
					metrics.Radius, false, false, 0.25,
					metrics.IndeterminateFraction, metrics.IndeterminateVerticalFraction)
				commit(t, win)
				ref25 := capture(t, win)
				compareProgressOverlayRegion(t, pal.name+" initial 25%", ref25, rect, scale, 2)

				if err := bar.SetProgress(0.8); err != nil {
					t.Fatalf("SetProgress: %v", err)
				}
				if len(events) == 0 || math.Abs(events[len(events)-1]-0.8) > 1e-6 {
					t.Fatalf("OnValueChange events = %v, want last 0.8", events)
				}
				commit(t, win)
				after := capture(t, win)
				if progressOverlayRegionDiff(beforeRef, after, rect, scale) == 0 {
					t.Errorf("progress bar pixels did not change after SetProgress(0.8)")
				}
				// The live bar now renders 80% while the existing pure reference
				// still renders 25%; a second reference at 80% provides the
				// updated oracle without touching the native control.
				if got := after.at(int((rect.X+rect.W*0.20)*scale), int((rect.Y+rect.H/2)*scale)); !colorNear(got, p.PaletteRedBackground3, 2) {
					t.Errorf("updated 20%% pixel = %s, want accent", overlayColorLabel(got))
				}
				if got := after.at(int((rect.X+rect.W*0.90)*scale), int((rect.Y+rect.H/2)*scale)); !colorNear(got, p.Background6, 2) {
					t.Errorf("updated 90%% pixel = %s, want track", overlayColorLabel(got))
				}
				addProgressPureReference(t, root, rect, p.Background1, p, p.PaletteRedBackground3,
					metrics.Radius, false, false, 0.80,
					metrics.IndeterminateFraction, metrics.IndeterminateVerticalFraction)
				commit(t, win)
				ref80 := capture(t, win)
				compareProgressOverlayRegion(t, pal.name+" updated 80%", ref80, rect, scale, 2)
				if after80 := layoutOf(t, bar); after80 != rect {
					t.Errorf("SetProgress changed layout %+v -> %+v", rect, after80)
				}
			})
		}
	}
}

func TestRuntimeProgressBarOverlaySurfaceAndGeometry(t *testing.T) {
	for _, pal := range []struct {
		name    string
		p       fluent.Palette
		surface wenyi.Color
	}{
		{"light", fluent.LightPalette(), wenyi.RGBA(236, 240, 246, 255)},
		{"dark", fluent.DarkPalette(), wenyi.RGBA(48, 60, 72, 255)},
	} {
		t.Run(pal.name, func(t *testing.T) {
			const scale = float32(1.5)
			app := newOverlayTestApp(t, 540, 160, scale, overlayTestBackend{name: "sw", renderer: wenyi.RendererSoftware})
			kit := fluent.New(fluent.WithPalette(pal.p))
			rc, err := kit.InstallRuntime(app)
			if err != nil {
				t.Fatalf("InstallRuntime: %v", err)
			}
			p := kit.Palette()
			win := newTestWindow(t, app, 540, 160)
			root := resetRoot(t, win, pal.surface)
			inst, err := rc.ProgressBar(root, 0x9101, 0.62,
				fluent.Width(180),
				fluent.ProgressThicknessLarge,
				fluent.ProgressSuccess,
				fluent.OnSurface(pal.surface),
			)
			if err != nil {
				t.Fatalf("runtime ProgressBar: %v", err)
			}
			bar, ok := rc.Root(inst)
			if !ok {
				t.Fatalf("runtime ProgressBar root missing")
			}
			commit(t, win)
			rect := layoutOf(t, bar)
			metrics := kit.Design().Metrics.Progress
			fill := progressTestFill(p, fluent.ProgressSuccess)
			addProgressPureReference(t, root, rect, pal.surface, p, fill, metrics.Radius,
				false, false, 0.62,
				metrics.IndeterminateFraction, metrics.IndeterminateVerticalFraction)
			commit(t, win)
			img := capture(t, win)
			label := pal.name + "/runtime"
			compareProgressOverlayRegion(t, label, img, rect, scale, 2)
			assertProgressBarInterior(t, label, img, rect, scale,
				progressTestBar{progress: 0.62, tone: fluent.ProgressSuccess},
				fill, p.Background6, metrics)
		})
	}
}
