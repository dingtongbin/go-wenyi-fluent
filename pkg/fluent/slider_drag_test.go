// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestSliderDragThroughCanvasOverlay(t *testing.T) {
	app := newTestApp(t, 640, 360)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("app.Use: %v", err)
	}
	win := newTestWindow(t, app, 640, 360)
	root := resetRoot(t, win, kit.Palette().Background2)
	sliders := kit.Column(root, fluent.Padding(20), fluent.Gap(12))
	slider := kit.Slider(sliders, 62, fluent.Min(0), fluent.Max(100), fluent.Step(1), fluent.Width(260))
	if err := slider.SetDebugName("quota-slider"); err != nil {
		t.Fatalf("SetDebugName: %v", err)
	}
	commit(t, win)

	rect := layoutOf(t, slider)
	if rect.W <= 0 || rect.H <= 0 {
		t.Fatalf("slider layout = %+v", rect)
	}
	startX := rect.X + rect.W*0.62
	endX := rect.X + rect.W*0.9
	y := rect.Y + rect.H*0.5
	pointer := func(event int32, x float32, button uint32) {
		t.Helper()
		if err := win.InjectPointer(event, x, y, button); err != nil {
			t.Fatalf("InjectPointer(%d): %v", event, err)
		}
	}
	pointer(wenyi.PointerMove, startX, 0)
	pointer(wenyi.PointerDown, startX, 1)
	for step := 1; step <= 5; step++ {
		pointer(wenyi.PointerMove, startX+(endX-startX)*float32(step)/5, 1)
	}
	pointer(wenyi.PointerUp, endX, 1)
	commit(t, win)

	if got := slider.FloatValue(); got < 70 {
		t.Fatalf("slider drag through Canvas overlay did not move value: got %.2f, want >= 70", got)
	}
}
