// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"math"
	"runtime"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

type overlayTestBackend struct {
	name     string
	renderer wenyi.Renderer
	driver   string
}

func overlayTestBackends() []overlayTestBackend {
	driver := ""
	if runtime.GOOS == "windows" {
		driver = "d3d12"
	}
	return []overlayTestBackend{
		{name: "sw", renderer: wenyi.RendererSoftware},
		{name: "gpu", renderer: wenyi.RendererGPU, driver: driver},
	}
}

func newOverlayTestApp(t *testing.T, width, height int, scale float32, backend overlayTestBackend) *wenyi.App {
	t.Helper()
	app, err := wenyi.NewApp(wenyi.AppOptions{
		Width:        width,
		Height:       height,
		Headless:     true,
		Renderer:     backend.renderer,
		GPUDriver:    backend.driver,
		ContentScale: scale,
		LibraryPath:  libraryPath(),
	})
	if err != nil {
		if backend.renderer == wenyi.RendererGPU {
			t.Skipf("GPU renderer unavailable: %v", err)
		}
		t.Fatalf("NewApp: %v", err)
	}
	t.Cleanup(app.Close)
	return app
}

// Reference-overlay drawing primitives mirror the public Canvas commands used
// by the Fluent overlays, without any native control underneath.
func overlayRefFillRect(d *wenyi.CanvasDraw, x, y, w, h, rx float32, c wenyi.Color) {
	d.BeginPath()
	d.Rect(x, y, w, h, rx, rx)
	d.Fill(c)
}

func overlayRefStrokeRect(d *wenyi.CanvasDraw, x, y, w, h, rx, width float32, c wenyi.Color) {
	d.BeginPath()
	d.Rect(x, y, w, h, rx, rx)
	d.Stroke(width, c)
}

func overlayRefFillCircle(d *wenyi.CanvasDraw, cx, cy, r float32, c wenyi.Color) {
	d.BeginPath()
	d.Circle(cx, cy, r)
	d.Fill(c)
}

func overlayRefStrokeCircle(d *wenyi.CanvasDraw, cx, cy, r, width float32, c wenyi.Color) {
	d.BeginPath()
	d.Circle(cx, cy, r)
	d.Stroke(width, c)
}

// overlayReferenceShift moves pure Fluent reference canvases away from the
// real controls by a logical offset that is an integer number of physical
// pixels at every tested scale. This preserves the exact subpixel phase so the
// reference edge pixel must match the real control edge pixel.
const (
	overlayReferenceShift = float32(300)
	overlayReferencePad   = float32(2)
)

func addOverlayReference(t *testing.T, parent *wenyi.Element, x, y, w, h float32, draw func(*wenyi.CanvasDraw)) {
	t.Helper()
	c, err := wenyi.NewCanvas(parent, wenyi.NewStyle().
		Absolute().Left(x+overlayReferenceShift).Top(y).
		Width(w).Height(h))
	if err != nil {
		t.Fatalf("NewCanvas reference: %v", err)
	}
	if err := c.Update(draw); err != nil {
		t.Fatalf("Canvas reference Update: %v", err)
	}
}

func overlayRefPixelX(actualPixel int, scale float32) int {
	return actualPixel + int(math.Round(float64(overlayReferenceShift)*float64(scale)))
}

// overlayBlend composites an opaque foreground over an opaque background with
// the given coverage.
func overlayBlend(fg, bg wenyi.Color, coverage float64) wenyi.Color {
	if coverage < 0 {
		coverage = 0
	} else if coverage > 1 {
		coverage = 1
	}
	mix := func(f, b uint8) uint8 {
		return uint8(math.Round(float64(b) + (float64(f)-float64(b))*coverage))
	}
	return wenyi.RGBA(mix(fg.R, bg.R), mix(fg.G, bg.G), mix(fg.B, bg.B), 255)
}

// overlayEdgeCoverage returns the fraction of the physical pixel containing a
// straight vertical edge. interiorRight is true when the painted shape extends
// to the right of the edge.
func overlayEdgeCoverage(edge, scale float32, interiorRight bool) float64 {
	physical := float64(edge) * float64(scale)
	frac := physical - math.Floor(physical)
	if frac < 1e-4 || frac > 1-1e-4 {
		return 1
	}
	if interiorRight {
		return 1 - frac
	}
	return frac
}

// overlayEdgeTolerance keeps 1x, 1.5x and 2x assertions strict while allowing
// the software stroke supersampler's boundary-sample quantization at 1.25x.
func overlayEdgeTolerance(scale float32) int {
	if math.Abs(float64(scale)-1.25) < 1e-4 {
		return 12
	}
	return 5
}

func overlayColorLabel(c wenyi.Color) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

func assertOverlayColorNear(t *testing.T, label string, got, want wenyi.Color, tol int) {
	t.Helper()
	if !colorNear(got, want, tol) {
		t.Errorf("%s = %s %+v, want %s %+v (+-%d)", label,
			overlayColorLabel(got), got, overlayColorLabel(want), want, tol)
	}
}

// assertOverlayOnBlendLine checks that got lies on the straight sRGB blend
// segment between a and b. Edge pixels from either renderer and any fractional
// coverage remain on this segment; residual native core pixels do not.
func assertOverlayOnBlendLine(t *testing.T, label string, got, a, b wenyi.Color, tol float64) {
	t.Helper()
	ar, ag, ab := float64(a.R), float64(a.G), float64(a.B)
	br, bg, bb := float64(b.R), float64(b.G), float64(b.B)
	dr, dg, db := br-ar, bg-ag, bb-ab
	denom := dr*dr + dg*dg + db*db
	if denom == 0 {
		if math.Abs(float64(got.R)-ar) > tol || math.Abs(float64(got.G)-ag) > tol ||
			math.Abs(float64(got.B)-ab) > tol {
			t.Errorf("%s = %s %+v, want %s %+v", label,
				overlayColorLabel(got), got, overlayColorLabel(a), a)
		}
		return
	}
	gr, gg, gb := float64(got.R), float64(got.G), float64(got.B)
	param := ((gr-ar)*dr + (gg-ag)*dg + (gb-ab)*db) / denom
	if param < -0.05 || param > 1.05 {
		t.Errorf("%s = %s %+v is outside blend of %s and %s (t=%.3f)",
			label, overlayColorLabel(got), got, overlayColorLabel(a), overlayColorLabel(b), param)
		return
	}
	if param < 0 {
		param = 0
	} else if param > 1 {
		param = 1
	}
	er := ar + param*dr
	eg := ag + param*dg
	eb := ab + param*db
	if math.Abs(gr-er) > tol || math.Abs(gg-eg) > tol || math.Abs(gb-eb) > tol {
		t.Errorf("%s = %s %+v off blend line %s..%s (nearest %s, err %.1f/%.1f/%.1f)",
			label, overlayColorLabel(got), got, overlayColorLabel(a), overlayColorLabel(b),
			fmt.Sprintf("#%02x%02x%02x", uint8(math.Round(er)), uint8(math.Round(eg)), uint8(math.Round(eb))),
			math.Abs(gr-er), math.Abs(gg-eg), math.Abs(gb-eb))
	}
}

func TestOverlayMasksOccludeNativeChoiceAndSwitchIndicators(t *testing.T) {
	palettes := []struct {
		name string
		p    fluent.Palette
	}{
		{"light", fluent.LightPalette()},
		{"dark", fluent.DarkPalette()},
	}
	for _, pal := range palettes {
		for _, scale := range []float32{1, 1.25, 1.5, 2} {
			for _, backend := range overlayTestBackends() {
				// The software path covers 1.25x; GPU parity is asserted at
				// 1x, 1.5x and 2x.
				if backend.renderer == wenyi.RendererGPU && scale == 1.25 {
					continue
				}
				t.Run(fmt.Sprintf("%s_s%v_%s", pal.name, scale, backend.name), func(t *testing.T) {
					app := newOverlayTestApp(t, 520, 520, scale, backend)
					kit := fluent.New(fluent.WithPalette(pal.p))
					if err := app.Use(kit); err != nil {
						t.Fatal(err)
					}
					p := kit.Palette()
					win := newTestWindow(t, app, 520, 520)
					root := resetRoot(t, win, p.Background1)
					// Fractional padding keeps control and indicator edges
					// fractional at every tested scale (at 1.5x the same
					// misalignment also occurs for odd integer coordinates).
					col := kit.Column(root, fluent.Padding(21.75), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))
					cbOn := kit.Checkbox(col, "Check on", true)
					cbOff := kit.Checkbox(col, "Check off", false)
					rOn := kit.Radio(col, "Radio on", true, fluent.RadioGroup(1))
					rOff := kit.Radio(col, "Radio off", false, fluent.RadioGroup(2))
					swSOn := kit.Switch(col, "S on", true, fluent.SizeSmall)
					swSOff := kit.Switch(col, "S off", false, fluent.SizeSmall)
					swMOn := kit.Switch(col, "M on", true)
					swMOff := kit.Switch(col, "M off", false)
					spin := kit.Spinner(col, fluent.SpinnerMedium)
					commit(t, win)

					bg := p.Background1
					metrics := kit.Design().Metrics
					choice := metrics.Choice.For(fluent.SizeMedium)
					choiceMaskSize := choice.Indicator + 2*overlayReferencePad

					// Pure Fluent reference canvases for the grayscale states
					// whose partial-coverage edge pixels cannot be judged from
					// a fixed coverage formula across software and GPU AA.
					cbOffRect := layoutOf(t, cbOff)
					cbOffContentX := cbOffRect.X + choice.Inset
					cbOffContentY := cbOffRect.Y + (choice.Height-choice.Indicator)/2
					addOverlayReference(t, root,
						cbOffContentX-overlayReferencePad, cbOffContentY-overlayReferencePad,
						choiceMaskSize, choiceMaskSize,
						func(d *wenyi.CanvasDraw) {
							overlayRefFillRect(d, 0, 0, choiceMaskSize, choiceMaskSize, 0, bg)
							overlayRefFillRect(d, overlayReferencePad, overlayReferencePad,
								choice.Indicator, choice.Indicator, 2, bg)
							overlayRefStrokeRect(d, overlayReferencePad+0.5, overlayReferencePad+0.5,
								choice.Indicator-1, choice.Indicator-1, 2, 1, p.StrokeAccessible)
						})

					rOffRect := layoutOf(t, rOff)
					rOffContentX := rOffRect.X + choice.Inset
					rOffContentY := rOffRect.Y + (choice.Height-choice.Indicator)/2
					addOverlayReference(t, root,
						rOffContentX-overlayReferencePad, rOffContentY-overlayReferencePad,
						choiceMaskSize, choiceMaskSize,
						func(d *wenyi.CanvasDraw) {
							c := overlayReferencePad + choice.Indicator/2
							overlayRefFillCircle(d, c, c, choice.Indicator/2+overlayReferencePad, bg)
							overlayRefStrokeCircle(d, c, c, choice.Indicator/2-0.5, 1, p.StrokeAccessible)
						})

					swMOffRect := layoutOf(t, swMOff)
					swMOffRecipe := kit.Design().SwitchRecipe(fluent.SizeMedium)
					swMOffFocus := swMOffRecipe.FocusRingWidth
					swMOffPadV := (swMOffRecipe.Height - 2*swMOffFocus - swMOffRecipe.TrackHeight) / 2
					if swMOffPadV < 0 {
						swMOffPadV = 0
					}
					swMOffPadH := swMOffRecipe.Inset - swMOffFocus
					if swMOffPadH < 0 {
						swMOffPadH = 0
					}
					swMOffContentX := swMOffRect.X + swMOffFocus + swMOffPadH
					swMOffContentY := swMOffRect.Y + swMOffFocus + swMOffPadV
					swMOffCanvasW := swMOffRecipe.TrackWidth
					if swMOffCanvasW < 34 {
						swMOffCanvasW = 34
					}
					swMOffCanvasH := swMOffRecipe.TrackHeight
					if swMOffCanvasH < 18 {
						swMOffCanvasH = 18
					}
					swMOffMaskW := swMOffCanvasW + 2*overlayReferencePad
					swMOffMaskH := swMOffCanvasH + 2*overlayReferencePad
					swMOffTrackX := (swMOffCanvasW - swMOffRecipe.TrackWidth) / 2
					swMOffTrackY := (swMOffCanvasH - swMOffRecipe.TrackHeight) / 2
					swMOffCanvasTop := (swMOffRecipe.TrackHeight - swMOffCanvasH) / 2
					addOverlayReference(t, root,
						swMOffContentX-overlayReferencePad,
						swMOffContentY+swMOffCanvasTop-overlayReferencePad,
						swMOffMaskW, swMOffMaskH,
						func(d *wenyi.CanvasDraw) {
							tx := overlayReferencePad + swMOffTrackX
							ty := overlayReferencePad + swMOffTrackY
							r := swMOffRecipe.TrackHeight / 2
							overlayRefFillRect(d, 0, 0, swMOffMaskW, swMOffMaskH, 0, bg)
							overlayRefFillRect(d, tx, ty, swMOffRecipe.TrackWidth, swMOffRecipe.TrackHeight, r, bg)
							overlayRefStrokeRect(d, tx+0.5, ty+0.5,
								swMOffRecipe.TrackWidth-1, swMOffRecipe.TrackHeight-1, r-0.5, 1, p.StrokeAccessible)
							thumbRadius := swMOffRecipe.ThumbSize / 2
							overlayRefFillCircle(d, tx+1+thumbRadius, ty+swMOffRecipe.TrackHeight/2,
								thumbRadius, p.StrokeAccessible)
						})

					commit(t, win)
					img := capture(t, win)

					checkChoice := func(name string, el *wenyi.Element, checked bool, accent wenyi.Color, mirrored bool) {
						t.Helper()
						r := layoutOf(t, el)
						edgeX := r.X + choice.Inset
						row := int((r.Y + r.H/2) * scale)
						px := int(math.Floor(float64(edgeX) * float64(scale)))
						got := img.at(px, row)
						label := fmt.Sprintf("%s left edge pixel(%d,%d)", name, px, row)
						if checked {
							assertOverlayOnBlendLine(t, label, got, accent, bg, 6)
							return
						}
						if !mirrored {
							t.Fatalf("%s: unchecked state needs a reference", name)
						}
						want := img.at(overlayRefPixelX(px, scale), row)
						assertOverlayColorNear(t, label, got, want, 2)
					}
					checkChoice("checkbox-checked", cbOn, true, p.CompoundBrandBackground, false)
					checkChoice("checkbox-unchecked", cbOff, false, wenyi.Color{}, true)
					checkChoice("radio-checked", rOn, true, p.CompoundBrandStroke, false)
					checkChoice("radio-unchecked", rOff, false, wenyi.Color{}, true)

					checkSwitch := func(name string, el *wenyi.Element, size fluent.Size, checked bool) {
						t.Helper()
						r := layoutOf(t, el)
						recipe := kit.Design().SwitchRecipe(size)
						focusRing := recipe.FocusRingWidth
						padV := (recipe.Height - 2*focusRing - recipe.TrackHeight) / 2
						if padV < 0 {
							padV = 0
						}
						padH := recipe.Inset - focusRing
						if padH < 0 {
							padH = 0
						}
						contentX := r.X + focusRing + padH
						row := int((r.Y + r.H/2) * scale)
						canvasW := recipe.TrackWidth
						if canvasW < 34 {
							canvasW = 34
						}
						trackX := (canvasW - recipe.TrackWidth) / 2
						trackEdge := contentX + trackX
						if size == fluent.SizeSmall {
							// The native 34x18 track is one logical pixel larger
							// than the 32x16 Fluent track on every side. Both
							// exposed gap edges must be pure surface.
							left := int(math.Floor(float64(contentX) * float64(scale)))
							assertOverlayColorNear(t, fmt.Sprintf("%s left gap pixel(%d,%d)", name, left, row),
								img.at(left, row), bg, 2)
							nativeRight := contentX + 34
							right := int(math.Floor(float64(nativeRight) * float64(scale)))
							assertOverlayColorNear(t, fmt.Sprintf("%s right gap pixel(%d,%d)", name, right, row),
								img.at(right, row), bg, 2)
						}
						px := int(math.Floor(float64(trackEdge) * float64(scale)))
						got := img.at(px, row)
						label := fmt.Sprintf("%s track edge pixel(%d,%d)", name, px, row)
						if checked {
							assertOverlayOnBlendLine(t, label, got, p.CompoundBrandBackground, bg, 6)
							return
						}
						if size == fluent.SizeSmall {
							// Small switch edges are already covered by the pure
							// surface gap assertions above.
							return
						}
						want := img.at(overlayRefPixelX(px, scale), row)
						assertOverlayColorNear(t, label, got, want, 2)
					}
					checkSwitch("switch-small-on", swSOn, fluent.SizeSmall, true)
					checkSwitch("switch-small-off", swSOff, fluent.SizeSmall, false)
					checkSwitch("switch-medium-on", swMOn, fluent.SizeMedium, true)
					checkSwitch("switch-medium-off", swMOff, fluent.SizeMedium, false)

					// Spinner native dots touch all four layout edges; the
					// Fluent ring is inset by 0.5 logical pixels. Any pixel
					// outside the ring must be pure surface.
					spinRect := layoutOf(t, spin)
					centerCol := int((spinRect.X + spinRect.W/2) * scale)
					centerRow := int((spinRect.Y + spinRect.H/2) * scale)
					leftPixel := int(math.Floor(float64(spinRect.X) * float64(scale)))
					if float64(leftPixel+1) <= (float64(spinRect.X)+0.5)*float64(scale)+1e-4 {
						assertOverlayColorNear(t, fmt.Sprintf("spinner left edge pixel(%d,%d)", leftPixel, centerRow),
							img.at(leftPixel, centerRow), bg, 2)
					}
					rightEdge := spinRect.X + spinRect.W
					rightPixel := int(math.Floor(float64(rightEdge) * float64(scale)))
					if float64(rightPixel) >= (float64(rightEdge)-0.5)*float64(scale)-1e-4 {
						assertOverlayColorNear(t, fmt.Sprintf("spinner right edge pixel(%d,%d)", rightPixel, centerRow),
							img.at(rightPixel, centerRow), bg, 2)
					}
					topPixel := int(math.Floor(float64(spinRect.Y) * float64(scale)))
					if float64(topPixel+1) <= (float64(spinRect.Y)+0.5)*float64(scale)+1e-4 {
						assertOverlayColorNear(t, fmt.Sprintf("spinner top edge pixel(%d,%d)", centerCol, topPixel),
							img.at(centerCol, topPixel), bg, 2)
					}
					bottomEdge := spinRect.Y + spinRect.H
					bottomPixel := int(math.Floor(float64(bottomEdge) * float64(scale)))
					if float64(bottomPixel) >= (float64(bottomEdge)-0.5)*float64(scale)-1e-4 {
						assertOverlayColorNear(t, fmt.Sprintf("spinner bottom edge pixel(%d,%d)", centerCol, bottomPixel),
							img.at(centerCol, bottomPixel), bg, 2)
					}
				})
			}
		}
	}
}

func TestOverlayMaskBleedUsesDeclaredSurface(t *testing.T) {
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
				const scale = float32(1.5)
				app := newOverlayTestApp(t, 460, 300, scale, backend)
				kit := fluent.New(fluent.WithPalette(pal.p))
				if err := app.Use(kit); err != nil {
					t.Fatal(err)
				}
				p := kit.Palette()
				win := newTestWindow(t, app, 460, 300)
				root := resetRoot(t, win, p.Background1)
				col := kit.Column(root, fluent.Padding(21.75), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))
				sw := kit.Switch(col, "S", false, fluent.SizeSmall, fluent.OnSurface(pal.surface))
				slider := kit.Slider(col, 50, fluent.Width(300), fluent.OnSurface(pal.surface))
				spin := kit.Spinner(col, fluent.SpinnerMedium, fluent.OnSurface(pal.surface))
				commit(t, win)
				img := capture(t, win)

				// The small switch's 1px gap, slider's rail inset band and
				// spinner's edge are painted only by the opaque mask, which
				// must use the declared surface color rather than the page
				// background.
				swRect := layoutOf(t, sw)
				swRow := int((swRect.Y + swRect.H/2) * scale)
				swGapX := int(math.Floor(float64(swRect.X+8) * float64(scale)))
				assertOverlayColorNear(t, "small switch mask gap",
					img.at(swGapX, swRow), pal.surface, 2)

				slRect := layoutOf(t, slider)
				slRow := int((slRect.Y + slRect.H/2) * scale)
				slMaskX := int(math.Floor(float64(slRect.X+2) * float64(scale)))
				assertOverlayColorNear(t, "slider rail mask left band",
					img.at(slMaskX, slRow), pal.surface, 2)

				spRect := layoutOf(t, spin)
				spRow := int((spRect.Y + spRect.H/2) * scale)
				spMaskX := int(math.Floor(float64(spRect.X) * float64(scale)))
				if float64(spMaskX+1) <= (float64(spRect.X)+0.5)*float64(scale)+1e-4 {
					assertOverlayColorNear(t, "spinner mask edge",
						img.at(spMaskX, spRow), pal.surface, 2)
				}
			})
		}
	}
}

func TestSliderOverlayMaskOccludesNativeRange(t *testing.T) {
	palettes := []struct {
		name string
		p    fluent.Palette
	}{
		{"light", fluent.LightPalette()},
		{"dark", fluent.DarkPalette()},
	}
	for _, pal := range palettes {
		for _, scale := range []float32{1, 1.25, 1.5, 2} {
			for _, backend := range overlayTestBackends() {
				t.Run(fmt.Sprintf("%s_s%v_%s", pal.name, scale, backend.name), func(t *testing.T) {
					app := newOverlayTestApp(t, 520, 260, scale, backend)
					kit := fluent.New(fluent.WithPalette(pal.p))
					if err := app.Use(kit); err != nil {
						t.Fatal(err)
					}
					p := kit.Palette()
					win := newTestWindow(t, app, 520, 260)
					root := resetRoot(t, win, p.Background1)
					col := kit.Column(root, fluent.Padding(21.75), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))
					slider0 := kit.Slider(col, 0, fluent.Min(0), fluent.Max(100), fluent.Step(1), fluent.Width(300))
					slider62 := kit.Slider(col, 62, fluent.Min(0), fluent.Max(100), fluent.Step(1), fluent.Width(300))
					slider100 := kit.Slider(col, 100, fluent.Min(0), fluent.Max(100), fluent.Step(1), fluent.Width(300))
					commit(t, win)
					img := capture(t, win)

					bg := p.Background1
					focusRing := kit.Design().Metrics.FocusRingWidth
					tol := overlayEdgeTolerance(scale)

					geometry := func(el *wenyi.Element) (contentX, cw, centerY float32) {
						r := layoutOf(t, el)
						return r.X + focusRing, r.W - 2*focusRing, r.Y + r.H/2
					}
					// Native range track begins at the content box left edge;
					// the Fluent rail is inset by the thumb radius. The exposed
					// left rail band must be pure surface at every level.
					contentX, _, centerY := geometry(slider62)
					row := int(centerY * scale)
					railLeft := int(math.Floor(float64(contentX) * float64(scale)))
					assertOverlayColorNear(t, fmt.Sprintf("slider rail left pixel(%d,%d)", railLeft, row),
						img.at(railLeft, row), bg, 2)

					// The native thumb touches the Fluent thumb at both travel
					// extremes; those tangent pixels must be pure Fluent outer
					// thumb border over the surface, not native thumb ink.
					checkThumbEdge := func(name string, el *wenyi.Element, atStart bool) {
						t.Helper()
						cx, sliderCW, cy := geometry(el)
						edge := cx
						interiorRight := true
						if !atStart {
							edge = cx + sliderCW
							interiorRight = false
						}
						px := int(math.Floor(float64(edge) * float64(scale)))
						cov := overlayEdgeCoverage(edge, scale, interiorRight)
						want := overlayBlend(p.Stroke1, bg, cov)
						assertOverlayColorNear(t, fmt.Sprintf("%s pixel(%d,%d)", name, px, int(cy*scale)),
							img.at(px, int(cy*scale)), want, tol)
					}
					checkThumbEdge("slider-start thumb edge", slider0, true)
					checkThumbEdge("slider-end thumb edge", slider100, false)

					// Fluent thumb interior remains visibly painted after mask
					// expansion.
					cx, sliderCW, cy := geometry(slider62)
					thumbRadius := kit.Design().Metrics.Slider.For(fluent.SizeMedium).Thumb / 2
					thumbX := cx + thumbRadius + 0.62*(sliderCW-2*thumbRadius)
					thumbPx := int(thumbX * scale)
					thumbPy := int(cy * scale)
					assertOverlayColorNear(t, fmt.Sprintf("slider thumb center pixel(%d,%d)", thumbPx, thumbPy),
						img.at(thumbPx, thumbPy), p.CompoundBrandBackground, 3)
				})
			}
		}
	}
}
