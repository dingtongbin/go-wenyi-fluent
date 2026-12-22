// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"strings"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestNumberBoxOptionMaxKeepsUnboundedMin(t *testing.T) {
	app := newTestApp(t, 520, 360)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 520, 360)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))

	var direct *fluent.NumberBoxController
	kit.NumberBox(col, -10, fluent.Max(100), fluent.NumberControl(func(c *fluent.NumberBoxController) { direct = c }), fluent.DebugName("reg.nb.direct"))
	var reg *fluent.NumberBoxController
	_, err := app.CreateComponent("fluent.numberbox", col, fluent.NumberBoxProps{
		Value: "-5", Min: 0, Max: 100,
		OnReady:   func(c *fluent.NumberBoxController) { reg = c },
		DebugName: "reg.nb.registry",
	})
	if err != nil {
		t.Fatalf("CreateComponent numberbox: %v", err)
	}
	commit(t, win)
	if direct == nil || reg == nil {
		t.Fatal("numberbox controllers missing")
	}
	if direct.Value() != -10 || direct.Text() != "-10" {
		t.Errorf("direct NumberBox(-10, Max(100)) = %v/%q, want -10/-10", direct.Value(), direct.Text())
	}
	if reg.Value() != 0 || reg.Text() != "0" {
		t.Errorf("registry NumberBox{Min:0, Max:100} with -5 = %v/%q, want 0/0", reg.Value(), reg.Text())
	}
}

func TestVectorIconsRoundCapsAtNormalSizesKeep16Crisp(t *testing.T) {
	design := fluent.WinUIDesign(fluent.LightPalette())
	design.Icons.UseVectors = true
	design.Icons.Vectors = map[string]fluent.IconVector{
		"regline": {Paths: []fluent.IconVectorPath{{Points: []float32{4, 12, 20, 12}, StrokeWidth: 2}}},
	}
	kit := fluent.New(fluent.WithDesign(design))
	app := newTestApp(t, 420, 320)
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 420, 320)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))
	icons := map[float32]*wenyi.Element{}
	for _, size := range []float32{16, 24, 32} {
		icons[size] = kit.Icon(col, "regline", fluent.IconSize(size), fluent.DebugName(fmt.Sprintf("reg.icn.%d", int(size))))
	}
	commit(t, win)
	img := capture(t, win)
	bg := kit.Palette().Background2
	for _, size := range []float32{24, 32} {
		r := layoutOf(t, icons[size])
		// A round endpoint disc fills one pixel column left of the line's
		// butt-cap endpoint.
		x := int(r.X) + int(size/6) - 1
		y := int(r.Y + r.H/2)
		if got := img.at(x, y); colorNear(got, bg, 4) {
			t.Errorf("vector icon %vpx endpoint pixel at (%d,%d) = %+v, want round-cap coverage", size, x, y, got)
		}
	}
	r16 := layoutOf(t, icons[16])
	// 16px stays crisp: no extra vertex blob extends left of the snapped line.
	x16 := int(r16.X) + int(16/6) - 1
	y16 := int(r16.Y + r16.H/2)
	if got := img.at(x16, y16); !colorNear(got, bg, 4) {
		t.Errorf("16px vector icon has endpoint blob at (%d,%d): %+v, want background %+v", x16, y16, got, bg)
	}
}

func TestToastTallClampReappliesOnViewportResize(t *testing.T) {
	app := newTestApp(t, 420, 210)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 420, 210)
	root := resetRoot(t, win, kit.Palette().Background2)
	var ctrl *fluent.NotificationManagerController
	mgr := kit.NotificationManager(root, fluent.NotificationTimeout(-1),
		fluent.NotificationWidth(320), fluent.NotificationMaxVisible(2),
		fluent.NotificationControl(func(c *fluent.NotificationManagerController) { ctrl = c }),
		fluent.DebugName("reg.toast.resize"))
	commit(t, win)
	long := strings.Repeat("Resize this toast body so it must clamp and scroll again. ", 9)
	mgr.Show(fluent.Toast{ID: "r", Title: "Resize", Message: long, ActionLabel: "Retry"})
	commit(t, win)
	card := elementByDebugName(t, win, "reg.toast.resize.toast[r]")
	scroll := elementByDebugName(t, win, "reg.toast.resize.toast[r].body-scroll")
	r1 := layoutOf(t, card)
	if r1.H > 210.5 || scroll.MaxOffset() <= 0 {
		t.Fatalf("initial tall clamp rect=%+v maxOffset=%v, want height<=210 and scrollable", r1, scroll.MaxOffset())
	}
	if err := app.Resize(420, 620, 420, 620, 1); err != nil {
		t.Fatalf("Resize large: %v", err)
	}
	commit(t, win)
	commit(t, win)
	r2 := layoutOf(t, card)
	if r2.H <= r1.H+10 {
		t.Errorf("toast did not unclamp on large viewport: height %v -> %v", r1.H, r2.H)
	}
	if r2.Y < 0 || r2.Y+r2.H > 620.5 {
		t.Errorf("toast escaped large viewport: %+v", r2)
	}
	if scroll.MaxOffset() != 0 {
		t.Errorf("toast body still scrollable after large viewport: maxOffset=%v", scroll.MaxOffset())
	}
	if err := app.Resize(420, 210, 420, 210, 1); err != nil {
		t.Fatalf("Resize small: %v", err)
	}
	commit(t, win)
	commit(t, win)
	r3 := layoutOf(t, card)
	if r3.H > 210.5 || r3.Y < 0 || r3.Y+r3.H > 210.5 {
		t.Errorf("toast not re-clamped on small viewport: %+v", r3)
	}
	if scroll.MaxOffset() <= 0 {
		t.Errorf("toast body not scrollable after re-clamp: maxOffset=%v", scroll.MaxOffset())
	}
	_ = ctrl
}

func TestDropdownWheelUpdatesPopupScrollbar(t *testing.T) {
	app := newTestApp(t, 620, 360)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 620, 360)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	items := make([]fluent.DropdownItem, 30)
	for i := range items {
		items[i] = fluent.DropdownItem{Label: fmt.Sprintf("Item %02d", i)}
	}
	dd := kit.Dropdown(col, fluent.DropdownItems(items...), fluent.Width(200), fluent.DebugName("reg.ddwheel"))
	commit(t, win)
	clickElement(t, win, dd)
	commit(t, win)
	injectCalendarKey(t, win, 35, 0) // End scrolls to bottom
	commit(t, win)
	sb := elementByDebugName(t, win, "reg.ddwheel.scrollbar")
	if sb == nil {
		t.Fatal("dropdown scrollbar missing")
	}
	before := sb.Value().(float64)
	if before <= 0 {
		t.Fatalf("scrollbar value after End = %v, want > 0", before)
	}
	popup := elementByDebugName(t, win, "reg.ddwheel.popup")
	pr := layoutOf(t, popup)
	if err := win.InjectWheel(pr.X+pr.W/2, pr.Y+pr.H/2, 0, -120, 0); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	after := sb.Value().(float64)
	if after == before {
		t.Errorf("dropdown wheel left scrollbar stale at %v", after)
	}
	if after < 0 || after > before {
		t.Errorf("dropdown wheel scrollbar value = %v, want moved toward top from %v", after, before)
	}
}

func TestColorPickerUncommittedPreviewEscapeAndProgrammaticCommit(t *testing.T) {
	app := newTestApp(t, 520, 360)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 520, 360)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	var changes []wenyi.Color
	var recentChanges int
	var ctrl *fluent.ColorPickerController
	cp := kit.ColorPicker(col,
		fluent.ColorPickerValue(wenyi.RGBA(255, 0, 0, 255)),
		fluent.OnColorPickerChange(func(c wenyi.Color) { changes = append(changes, c) }),
		fluent.OnColorPickerRecent(func([]wenyi.Color) { recentChanges++ }),
		fluent.ColorPickerControl(func(c *fluent.ColorPickerController) { ctrl = c }),
		fluent.DebugName("reg.cp.preview"))
	other := kit.Button(col, "Other", fluent.DebugName("reg.cp.other"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("colorpicker controller missing")
	}
	// Typed preview does not emit OnChange or record Recent.
	if err := cp.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	ctrl.SetText("")
	commit(t, win)
	if err := win.InjectText("#00FF00"); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if ctrl.Value() != wenyi.RGBA(0, 255, 0, 255) {
		t.Fatalf("preview value = %v, want green", ctrl.Value())
	}
	if len(changes) != 0 || len(ctrl.Recent()) != 0 || recentChanges != 0 {
		t.Errorf("preview emitted/recorded early: changes=%v recent=%v callbacks=%d", changes, ctrl.Recent(), recentChanges)
	}
	// Blur commits the preview once and records Recent.
	if err := other.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if len(changes) != 1 || changes[0] != wenyi.RGBA(0, 255, 0, 255) || len(ctrl.Recent()) != 1 || recentChanges != 1 {
		t.Errorf("blur commit changes=%v recent=%v callbacks=%d", changes, ctrl.Recent(), recentChanges)
	}
	// Escape discards a new preview and restores committed green; blur after
	// Escape is a silent no-op.
	if err := cp.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	ctrl.SetText("")
	commit(t, win)
	if err := win.InjectText("#0000FF"); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	injectCalendarKey(t, win, 27, 0)
	commit(t, win)
	if cp.Text() != "#00FF00" || ctrl.Value() != wenyi.RGBA(0, 255, 0, 255) {
		t.Errorf("Escape after preview text=%q value=%v, want #00FF00/green", cp.Text(), ctrl.Value())
	}
	if err := other.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	if len(changes) != 1 || len(ctrl.Recent()) != 1 {
		t.Errorf("blur after Escape emitted/recorded: changes=%v recent=%v", changes, ctrl.Recent())
	}
	// Programmatic SetValue after typing commits once and records Recent.
	if err := cp.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	ctrl.SetText("")
	commit(t, win)
	if err := win.InjectText("#0000FF"); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	ctrl.SetValue(wenyi.RGBA(0, 0, 255, 255))
	commit(t, win)
	if len(changes) != 2 || changes[1] != wenyi.RGBA(0, 0, 255, 255) || len(ctrl.Recent()) != 2 || ctrl.Recent()[0] != wenyi.RGBA(0, 0, 255, 255) {
		t.Errorf("SetValue after preview changes=%v recent=%v", changes, ctrl.Recent())
	}
	// Programmatic SetText with the preview text commits once and records Recent.
	ctrl.SetText("")
	commit(t, win)
	if err := win.InjectText("#112233"); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	ctrl.SetText("#112233")
	commit(t, win)
	if len(changes) != 3 || changes[2] != wenyi.RGBA(0x11, 0x22, 0x33, 255) || len(ctrl.Recent()) != 3 || ctrl.Recent()[0] != wenyi.RGBA(0x11, 0x22, 0x33, 255) {
		t.Errorf("SetText after preview changes=%v recent=%v", changes, ctrl.Recent())
	}
}
