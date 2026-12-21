// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestRatingPointerHoverKeyboardAndA11y(t *testing.T) {
	app := newTestApp(t, 560, 320)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 560, 320)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var values []float64
	var ctrl *fluent.RatingController
	rating := kit.Rating(col, 3, fluent.RatingLabel("Quality"), fluent.RatingMax(5), fluent.RatingStep(1),
		fluent.OnValueChange(func(v float64) { values = append(values, v) }),
		fluent.RatingControl(func(c *fluent.RatingController) { ctrl = c }),
		fluent.DebugName("rating.control"))
	if ctrl == nil {
		t.Fatalf("RatingControl controller missing")
	}
	commit(t, win)
	r := layoutOf(t, rating)
	if r.W != 112 || r.H != 24 {
		t.Errorf("rating layout = %+v, want 112x24", r)
	}
	if ctrl.Value() != 3 || ctrl.Max() != 5 || ctrl.Step() != 1 {
		t.Errorf("rating controller = value %v max %d step %v", ctrl.Value(), ctrl.Max(), ctrl.Step())
	}
	info, err := rating.A11y()
	if err != nil {
		t.Fatalf("rating a11y: %v", err)
	}
	if info.Role != wenyi.A11yRoleSlider || info.Name != "Quality" || info.ValueNow != 3 {
		t.Errorf("rating a11y = %+v, want Slider/Quality/value 3", info)
	}

	// Fill clips reflect the current value.
	for i := 0; i < 5; i++ {
		clip := elementByDebugName(t, win, "rating.control.star["+itoaTest(i)+"].fill")
		want := float32(0)
		if i < 3 {
			want = 20
		}
		if got := layoutOf(t, clip).W; got != want && !(want == 0 && !elementVisible(t, win, "rating.control.star["+itoaTest(i)+"].fill")) {
			t.Errorf("star %d fill width = %v, want %v", i, got, want)
		}
	}

	// Hover previews five stars without committing, then clears on leave.
	star4 := layoutOf(t, elementByDebugName(t, win, "rating.control.star[4]"))
	if err := win.InjectPointer(wenyi.PointerMove, star4.X+star4.W/2, star4.Y+star4.H/2, 0); err != nil {
		t.Fatalf("pointer move: %v", err)
	}
	commit(t, win)
	if got := layoutOf(t, elementByDebugName(t, win, "rating.control.star[4].fill")).W; got != 20 {
		t.Errorf("hover preview star 4 fill width = %v, want 20", got)
	}
	if ctrl.Value() != 3 {
		t.Errorf("hover preview committed value %v, want 3", ctrl.Value())
	}
	if err := win.InjectPointer(wenyi.PointerLeave, star4.X+star4.W/2, star4.Y+star4.H/2, 0); err != nil {
		t.Fatalf("pointer leave: %v", err)
	}
	commit(t, win)
	if elementVisible(t, win, "rating.control.star[4].fill") {
		t.Errorf("hover preview did not clear on pointer leave")
	}

	// Pointer click commits the star value and emits one change.
	clickElement(t, win, elementByDebugName(t, win, "rating.control.star[4]"))
	commit(t, win)
	if ctrl.Value() != 5 {
		t.Errorf("click rating value = %v, want 5", ctrl.Value())
	}
	if len(values) == 0 || values[len(values)-1] != 5 {
		t.Errorf("rating callbacks = %v, want trailing 5", values)
	}

	// Keyboard arrows/Home/End adjust by step with clamping.
	if err := rating.Focus(); err != nil {
		t.Fatalf("focus rating: %v", err)
	}
	commit(t, win)
	for _, tc := range []struct {
		key  int32
		want float64
	}{
		{37, 4}, // Left
		{40, 3}, // Down
		{39, 4}, // Right
		{38, 5}, // Up (clamped)
		{36, 0}, // Home
		{35, 5}, // End
	} {
		if err := win.InjectKey(wenyi.KeyDown, tc.key, 0); err != nil {
			t.Fatalf("key %d: %v", tc.key, err)
		}
		commit(t, win)
		if ctrl.Value() != tc.want {
			t.Errorf("key %d value = %v, want %v", tc.key, ctrl.Value(), tc.want)
		}
	}
	if info, err := rating.A11y(); err != nil || info.ValueNow != 5 {
		t.Errorf("a11y value after keyboard = %+v err=%v, want 5", info, err)
	}
}

func TestRatingFractionalDisabledCustomAndCompact(t *testing.T) {
	app := newTestApp(t, 560, 420)
	kit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 560, 420)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var fracCtrl *fluent.RatingController
	frac := kit.Rating(col, 2.5, fluent.RatingMax(5), fluent.RatingStep(0.5),
		fluent.RatingControl(func(c *fluent.RatingController) { fracCtrl = c }), fluent.DebugName("frac.rating"))
	var disabledCtrl *fluent.RatingController
	disabled := kit.Rating(col, 3, fluent.Disabled(),
		fluent.RatingControl(func(c *fluent.RatingController) { disabledCtrl = c }), fluent.DebugName("disabled.rating"))
	filledColor := wenyi.RGB(200, 10, 20)
	emptyColor := wenyi.RGB(30, 120, 200)
	custom := kit.Rating(col, 1, fluent.RatingMax(3), fluent.RatingFilledColor(filledColor),
		fluent.RatingEmptyColor(emptyColor), fluent.RatingIcons(fluent.IconFavoriteStar, fluent.IconFavoriteStarFill),
		fluent.DebugName("custom.rating"))
	commit(t, win)
	if r := layoutOf(t, frac); r.H != 20 || r.W != 5*16+4*2+4 {
		t.Errorf("compact rating layout = %+v, want 92x20", r)
	}
	// Fractional 2.5: stars 0 and 1 full, star 2 half width (8px at 16px star).
	for i, want := range []float32{16, 16, 8, 0, 0} {
		name := "frac.rating.star[" + itoaTest(i) + "].fill"
		got := float32(0)
		if elementVisible(t, win, name) {
			got = layoutOf(t, elementByDebugName(t, win, name)).W
		}
		if got != want {
			t.Errorf("fractional star %d fill width = %v, want %v", i, got, want)
		}
	}
	// Fractional stepping snaps to 0.5 and clamps.
	fracCtrl.SetValue(3.24)
	if fracCtrl.Value() != 3.0 {
		t.Errorf("3.24 snapped to %v, want 3.0", fracCtrl.Value())
	}
	fracCtrl.Increment()
	if fracCtrl.Value() != 3.5 {
		t.Errorf("increment 0.5 from 3.0 = %v, want 3.5", fracCtrl.Value())
	}
	fracCtrl.SetValue(99)
	if fracCtrl.Value() != 5 {
		t.Errorf("fractional clamp max = %v, want 5", fracCtrl.Value())
	}

	// Disabled rating ignores pointer/keyboard/controller and reports disabled.
	disabledCtrl.SetValue(1)
	disabledCtrl.Increment()
	if disabledCtrl.Value() != 3 {
		t.Errorf("disabled rating value = %v, want 3", disabledCtrl.Value())
	}
	if ai, err := disabled.A11y(); err != nil || ai.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Errorf("disabled rating a11y = %+v err=%v, want disabled flag", ai, err)
	}
	if err := disabled.Focus(); err == nil {
		_ = win.InjectKey(wenyi.KeyDown, 39, 0)
		commit(t, win)
		if disabledCtrl.Value() != 3 {
			t.Errorf("disabled keyboard changed value to %v", disabledCtrl.Value())
		}
	}

	// Custom colors paint in the star boxes.
	img := capture(t, win)
	star0 := layoutOf(t, elementByDebugName(t, win, "custom.rating.star[0]"))
	if _, _, ok := img.findColor(star0, filledColor, 24); !ok {
		t.Errorf("custom filled color %+v missing in %+v", filledColor, star0)
	}
	star2 := layoutOf(t, elementByDebugName(t, win, "custom.rating.star[2]"))
	if _, _, ok := img.findColor(star2, emptyColor, 24); !ok {
		t.Errorf("custom empty color %+v missing in %+v", emptyColor, star2)
	}
	_ = custom

	// Registry creation.
	reg, err := app.CreateComponent("fluent.rating", col, fluent.RatingProps{Value: 2, Max: 4, Step: 1, DebugName: "reg.rating"})
	if err != nil {
		t.Fatalf("CreateComponent rating: %v", err)
	}
	commit(t, win)
	if reg.DebugName() != "reg.rating" {
		t.Errorf("registry rating debug name = %q", reg.DebugName())
	}
	requireDebugNames(t, readTree(t, win), "reg.rating", "reg.rating.star[0]", "reg.rating.star[0].fill", "reg.rating.star[3].empty")
}

func itoaTest(v int) string {
	if v == 0 {
		return "0"
	}
	out := ""
	for v > 0 {
		out = string(rune('0'+v%10)) + out
		v /= 10
	}
	return out
}
