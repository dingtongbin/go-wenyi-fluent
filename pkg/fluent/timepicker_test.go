// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"
	"time"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func clockAt(hour, minute, second int) time.Time {
	return time.Date(2000, 1, 1, hour, minute, second, 0, time.UTC)
}

func clickScrolledOption(t *testing.T, win *wenyi.Window, name string, offsetRows int, rowH float32) {
	t.Helper()
	r := layoutOf(t, elementByDebugName(t, win, name))
	dialogClickAt(t, win, r.X+r.W/2, r.Y+r.H/2-float32(offsetRows)*rowH)
}

func TestTimePicker24HourSteppingTypingClearAndStates(t *testing.T) {
	app := newTestApp(t, 720, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 720, 520)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var changes []time.Time
	var texts []string
	var ctrl *fluent.TimePickerController
	tp := kit.TimePicker(col,
		fluent.TimePickerValue(clockAt(14, 30, 0)),
		fluent.TimePickerMinuteStep(15),
		fluent.TimePickerLabel("Start time"),
		fluent.TimePickerPlaceholder("Pick time"),
		fluent.OnTimePickerChange(func(t time.Time) { changes = append(changes, t) }),
		fluent.OnTextChange(func(text string) { texts = append(texts, text) }),
		fluent.TimePickerControl(func(c *fluent.TimePickerController) { ctrl = c }),
		fluent.DebugName("tp.start"))
	if ctrl == nil {
		t.Fatalf("TimePickerControl missing")
	}
	commit(t, win)
	if r := layoutOf(t, tp); r.H != 32 {
		t.Errorf("timepicker height = %v, want 32", r.H)
	}
	for _, name := range []string{"tp.start.underline", "tp.start.clock-icon", "tp.start.clear"} {
		if !hasDebugName(t, win, name) {
			t.Errorf("timepicker missing debug child %q", name)
		}
	}
	if tp.Text() != "14:30" || ctrl.Text() != "14:30" {
		t.Errorf("initial text = %q/%q, want 14:30", tp.Text(), ctrl.Text())
	}
	if !sameTestDate(ctrl.Value(), clockAt(14, 30, 0)) || ctrl.Value().Hour() != 14 || ctrl.Value().Minute() != 30 {
		t.Errorf("initial value = %v, want 14:30", ctrl.Value())
	}
	if info, err := tp.A11y(); err != nil || info.Role != wenyi.A11yRoleTextInput || info.Name != "Start time" ||
		info.Description != "Pick time" || info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Errorf("timepicker a11y = %+v err=%v, want TextInput/Start time/Pick time/collapsed", info, err)
	}
	if !debugVisibleByName(t, win, "tp.start.clear") {
		t.Errorf("clear action not visible for non-empty time")
	}

	// Up/Down step by minuteStep; PageUp/PageDown shift hours.
	if err := tp.Focus(); err != nil {
		t.Fatalf("focus timepicker: %v", err)
	}
	commit(t, win)
	injectCalendarKey(t, win, 38, 0) // Up +15m
	commit(t, win)
	if ctrl.Value().Hour() != 14 || ctrl.Value().Minute() != 45 || tp.Text() != "14:45" {
		t.Errorf("Up value=%v text=%q, want 14:45", ctrl.Value(), tp.Text())
	}
	injectCalendarKey(t, win, 40, 0) // Down -15m
	commit(t, win)
	if ctrl.Value().Minute() != 30 {
		t.Errorf("Down value=%v, want 14:30", ctrl.Value())
	}
	injectCalendarKey(t, win, 33, 0) // PageUp +1h
	commit(t, win)
	if ctrl.Value().Hour() != 15 || ctrl.Value().Minute() != 30 {
		t.Errorf("PageUp value=%v, want 15:30", ctrl.Value())
	}
	injectCalendarKey(t, win, 34, 0) // PageDown -1h
	commit(t, win)
	if ctrl.Value().Hour() != 14 {
		t.Errorf("PageDown value=%v, want 14:30", ctrl.Value())
	}
	if len(changes) < 4 {
		t.Errorf("arrow changes = %v, want at least 4 entries", changes)
	}

	// Midnight rollover wraps without changing date semantics.
	ctrl.SetValue(clockAt(23, 59, 0))
	commit(t, win)
	injectCalendarKey(t, win, 38, 0) // +15m -> 00:14 next day wrap
	commit(t, win)
	if ctrl.Value().Hour() != 0 || ctrl.Value().Minute() != 14 || tp.Text() != "00:14" {
		t.Errorf("midnight Up value=%v text=%q, want 00:14", ctrl.Value(), tp.Text())
	}
	injectCalendarKey(t, win, 40, 0) // -15m -> 23:59
	commit(t, win)
	if ctrl.Value().Hour() != 23 || ctrl.Value().Minute() != 59 || tp.Text() != "23:59" {
		t.Errorf("midnight Down value=%v text=%q, want 23:59", ctrl.Value(), tp.Text())
	}

	// Clear action empties, emits zero and hides the clear button.
	clickElement(t, win, elementByDebugName(t, win, "tp.start.clear"))
	if tp.Text() != "" || !ctrl.Value().IsZero() || len(changes) == 0 || !changes[len(changes)-1].IsZero() {
		t.Errorf("clear text=%q value=%v changes=%v", tp.Text(), ctrl.Value(), changes)
	}
	if debugVisibleByName(t, win, "tp.start.clear") {
		t.Errorf("clear action still visible after clearing")
	}
	if !tp.Focused() {
		t.Errorf("clear action did not restore input focus")
	}
	// Typing a valid 24h time parses and emits OnChange/OnTextChange.
	if err := win.InjectText("09:45"); err != nil {
		t.Fatalf("InjectText valid: %v", err)
	}
	commit(t, win)
	if tp.Text() != "09:45" || ctrl.Value().Hour() != 9 || ctrl.Value().Minute() != 45 {
		t.Errorf("typed valid text=%q value=%v", tp.Text(), ctrl.Value())
	}
	if len(texts) == 0 || texts[len(texts)-1] != "09:45" {
		t.Errorf("text changes = %v, want trailing 09:45", texts)
	}
	beforeChanges := len(changes)
	// Invalid text shows error border/icon and keeps the last valid value.
	for _, bad := range []string{"25:00", "12:60", "abc", "9"} {
		ctrl.SetText(bad)
		commit(t, win)
		if got := styleColor(debugNodeByName(t, win, "tp.start"), "border_color"); got != p.PaletteRedBorder2 {
			t.Errorf("invalid %q border = %+v, want PaletteRedBorder2", bad, got)
		}
		if !debugVisibleByName(t, win, "tp.start.invalid-icon") {
			t.Errorf("invalid %q missing validation icon", bad)
		}
		if ctrl.Value().Hour() != 9 || ctrl.Value().Minute() != 45 || len(changes) != beforeChanges {
			t.Errorf("invalid %q changed value/changes: %v changes=%v", bad, ctrl.Value(), changes)
		}
	}
	// Escape reverts uncommitted invalid text to the committed formatted time.
	if err := tp.Focus(); err != nil {
		t.Fatalf("focus timepicker 2: %v", err)
	}
	commit(t, win)
	injectCalendarKey(t, win, 27, 0)
	commit(t, win)
	if tp.Text() != "09:45" || debugVisibleByName(t, win, "tp.start.invalid-icon") {
		t.Errorf("Escape revert text=%q invalidVisible=%v", tp.Text(), debugVisibleByName(t, win, "tp.start.invalid-icon"))
	}

	// Disabled and Invalid states follow input styling.
	disabled := kit.TimePicker(col, fluent.TimePickerValue(clockAt(8, 0, 0)), fluent.Disabled(),
		fluent.DebugName("tp.dis"))
	invalid := kit.TimePicker(col, fluent.TimePickerValue(clockAt(8, 0, 0)), fluent.Invalid(),
		fluent.DebugName("tp.invalid"))
	commit(t, win)
	if disabled.Enabled() || debugVisibleByName(t, win, "tp.dis.clear") {
		t.Errorf("disabled timepicker enabled=%v clearVisible=%v", disabled.Enabled(), debugVisibleByName(t, win, "tp.dis.clear"))
	}
	clickElement(t, win, disabled)
	if debugVisibleByName(t, win, "tp.dis.popup") {
		t.Errorf("disabled timepicker opened popup")
	}
	if info, _ := disabled.A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Errorf("disabled timepicker flags = %#x, want disabled", info.Flags)
	}
	if got := styleColor(debugNodeByName(t, win, "tp.invalid"), "border_color"); got != p.PaletteRedBorder2 {
		t.Errorf("Invalid() border = %+v, want PaletteRedBorder2", got)
	}
	if !debugVisibleByName(t, win, "tp.invalid.invalid-icon") {
		t.Errorf("Invalid() timepicker missing validation icon")
	}
	_ = invalid
}

func TestTimePicker12HourSecondsAMPMAndPopup(t *testing.T) {
	app := newTestApp(t, 760, 620)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 620)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var changes []time.Time
	var ctrl *fluent.TimePickerController
	tp := kit.TimePicker(col,
		fluent.TimePickerValue(clockAt(14, 5, 30)),
		fluent.TimePicker12Hour(),
		fluent.TimePickerShowSeconds(),
		fluent.TimePickerMinuteStep(5),
		fluent.TimePickerSecondStep(10),
		fluent.TimePickerAMLabel("a.m."),
		fluent.TimePickerPMLabel("p.m."),
		fluent.TimePickerLabel("Alarm"),
		fluent.OnTimePickerChange(func(t time.Time) { changes = append(changes, t) }),
		fluent.TimePickerControl(func(c *fluent.TimePickerController) { ctrl = c }),
		fluent.DebugName("tp.12"))
	next := kit.Button(col, "Next", fluent.DebugName("tp.next"))
	commit(t, win)
	if tp.Text() != "02:05:30 p.m." || ctrl.Text() != "02:05:30 p.m." {
		t.Errorf("12h initial text = %q/%q, want 02:05:30 p.m.", tp.Text(), ctrl.Text())
	}
	// Up/Down step minutes; Ctrl+Up/Down step seconds; PageUp/PageDown hours.
	if err := tp.Focus(); err != nil {
		t.Fatalf("focus 12h timepicker: %v", err)
	}
	commit(t, win)
	injectCalendarKey(t, win, 38, 0) // +5m -> 14:10:30
	commit(t, win)
	if ctrl.Value().Hour() != 14 || ctrl.Value().Minute() != 10 || ctrl.Value().Second() != 30 || tp.Text() != "02:10:30 p.m." {
		t.Errorf("12h Up value=%v text=%q", ctrl.Value(), tp.Text())
	}
	injectCalendarKey(t, win, 38, 2) // Ctrl+Up +10s -> 14:10:40
	commit(t, win)
	if ctrl.Value().Second() != 40 || tp.Text() != "02:10:40 p.m." {
		t.Errorf("12h Ctrl+Up value=%v text=%q", ctrl.Value(), tp.Text())
	}
	injectCalendarKey(t, win, 40, 0) // -5m -> 14:05:40
	commit(t, win)
	injectCalendarKey(t, win, 40, 2) // Ctrl+Down -10s -> 14:05:30
	commit(t, win)
	if ctrl.Value().Minute() != 5 || ctrl.Value().Second() != 30 {
		t.Errorf("12h Ctrl+Down value=%v, want 14:05:30", ctrl.Value())
	}
	// AM/PM and midnight boundaries.
	ctrl.SetValue(clockAt(11, 59, 59))
	commit(t, win)
	if tp.Text() != "11:59:59 a.m." {
		t.Errorf("11:59:59 text = %q, want 11:59:59 a.m.", tp.Text())
	}
	injectCalendarKey(t, win, 38, 0) // +5m -> 12:04:59 p.m.
	commit(t, win)
	if ctrl.Value().Hour() != 12 || ctrl.Value().Minute() != 4 || tp.Text() != "12:04:59 p.m." {
		t.Errorf("noon rollover value=%v text=%q", ctrl.Value(), tp.Text())
	}
	ctrl.SetValue(clockAt(23, 59, 59))
	commit(t, win)
	if tp.Text() != "11:59:59 p.m." {
		t.Errorf("23:59:59 text = %q, want 11:59:59 p.m.", tp.Text())
	}
	injectCalendarKey(t, win, 38, 0) // +5m -> 00:04:59 a.m.
	commit(t, win)
	if ctrl.Value().Hour() != 0 || ctrl.Value().Minute() != 4 || tp.Text() != "12:04:59 a.m." {
		t.Errorf("midnight 12h rollover value=%v text=%q", ctrl.Value(), tp.Text())
	}
	// Typing accepts custom AM/PM labels and standard AM/PM tokens.
	ctrl.SetText("12:00:00 am")
	commit(t, win)
	if ctrl.Value().Hour() != 0 || ctrl.Value().Minute() != 0 || ctrl.Value().Second() != 0 {
		t.Errorf("parse 12:00:00 am = %v", ctrl.Value())
	}
	ctrl.SetText("12:30:15 PM")
	commit(t, win)
	if ctrl.Value().Hour() != 12 || ctrl.Value().Minute() != 30 || ctrl.Value().Second() != 15 {
		t.Errorf("parse 12:30:15 PM = %v", ctrl.Value())
	}
	ctrl.SetText("02:15:00 p.m.")
	commit(t, win)
	if ctrl.Value().Hour() != 14 || ctrl.Value().Minute() != 15 {
		t.Errorf("parse custom pm = %v", ctrl.Value())
	}
	ctrl.SetText("14:00 pm")
	commit(t, win)
	if got := styleColor(debugNodeByName(t, win, "tp.12"), "border_color"); got != p.PaletteRedBorder2 {
		t.Errorf("invalid 12h hour border = %+v, want PaletteRedBorder2", got)
	}
	ctrl.SetText("02:15:00 p.m.")
	commit(t, win)

	// Popup columns: hour/minute/second/period with selected flags.
	clickElement(t, win, elementByDebugName(t, win, "tp.12.clock-icon"))
	if !ctrl.Open() || !debugVisibleByName(t, win, "tp.12.popup") {
		t.Fatalf("clock icon did not open popup")
	}
	popup := elementByDebugName(t, win, "tp.12.popup")
	if info, _ := popup.A11y(); info.Role != wenyi.A11yRoleList || info.Name != "Alarm" {
		t.Errorf("popup a11y = %+v, want List/Alarm", info)
	}
	pr := layoutOf(t, popup)
	tr := layoutOf(t, tp)
	if pr.Y < tr.Y+tr.H || pr.X < 0 || pr.X+pr.W > 760 || pr.Y < 0 || pr.Y+pr.H > 620 {
		t.Errorf("popup rect %+v not anchored inside viewport below %+v", pr, tr)
	}
	for _, name := range []string{
		"tp.12.column.hour", "tp.12.column.minute", "tp.12.column.second", "tp.12.column.period",
		"tp.12.option.hour[0]", "tp.12.option.minute[0]", "tp.12.option.second[0]", "tp.12.option.period[0]",
	} {
		if !hasDebugName(t, win, name) {
			t.Errorf("popup missing debug child %q", name)
		}
	}
	// 14:15 -> hour 2 PM; hour option index 1 (label "2") selected.
	if info, _ := elementByDebugName(t, win, "tp.12.option.hour[1]").A11y(); info.Role != wenyi.A11yRoleListItem ||
		info.Name != "Hour 2" || info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("selected hour option a11y = %+v, want ListItem/Hour 2/Selected", info)
	}
	if got := styleColor(debugNodeByName(t, win, "tp.12.option.hour[1]"), "background"); got != p.SubtleBackgroundSelected {
		t.Errorf("selected hour option background = %+v, want SubtleBackgroundSelected", got)
	}
	// minute 15 -> index 3 (0,5,10,15); second 0 -> index 0; period PM index 1.
	if info, _ := elementByDebugName(t, win, "tp.12.option.minute[3]").A11y(); info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("selected minute option missing Selected flag")
	}
	if info, _ := elementByDebugName(t, win, "tp.12.option.second[0]").A11y(); info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("selected second option missing Selected flag")
	}
	if info, _ := elementByDebugName(t, win, "tp.12.option.period[1]").A11y(); info.Name != "p.m." || info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("selected period option a11y = %+v, want p.m./Selected", info)
	}
	// Pointer option clicks update columns live and keep the popup open.
	// Selected hour 2 (index 1) keeps rows 0..4 visible; pick hour 4 (index 3)
	// PM -> 16:15:00.
	clickScrolledOption(t, win, "tp.12.option.hour[3]", 0, 32)
	if ctrl.Value().Hour() != 16 || ctrl.Value().Minute() != 15 || tp.Text() != "04:15:00 p.m." {
		t.Errorf("hour option click value=%v text=%q", ctrl.Value(), tp.Text())
	}
	if !ctrl.Open() || !debugVisibleByName(t, win, "tp.12.popup") {
		t.Errorf("popup closed after hour option click")
	}
	if !tp.Focused() {
		t.Errorf("option click did not restore input focus")
	}
	// Hour selected index 3 scrolls the hour column by 1 row; the minute
	// column selects index 3 (15) and scrolls by 1 row, so click minute index 4
	// (20) at its visual position.
	clickScrolledOption(t, win, "tp.12.option.minute[4]", 1, 32)
	if ctrl.Value().Minute() != 20 || tp.Text() != "04:20:00 p.m." {
		t.Errorf("minute option click value=%v text=%q", ctrl.Value(), tp.Text())
	}
	clickScrolledOption(t, win, "tp.12.option.second[3]", 0, 32) // second 30
	if ctrl.Value().Second() != 30 || tp.Text() != "04:20:30 p.m." {
		t.Errorf("second option click value=%v text=%q", ctrl.Value(), tp.Text())
	}
	clickScrolledOption(t, win, "tp.12.option.period[0]", 0, 32) // a.m. -> 04:20:30
	if ctrl.Value().Hour() != 4 || tp.Text() != "04:20:30 a.m." {
		t.Errorf("period option click value=%v text=%q", ctrl.Value(), tp.Text())
	}
	if info, _ := elementByDebugName(t, win, "tp.12.option.period[0]").A11y(); info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("period option selected flag did not update")
	}
	// Keyboard while popup is open updates time and popup highlight.
	injectCalendarKey(t, win, 38, 0) // +5m -> 04:25:30 a.m.
	commit(t, win)
	if ctrl.Value().Minute() != 25 || tp.Text() != "04:25:30 a.m." {
		t.Errorf("popup Up value=%v text=%q", ctrl.Value(), tp.Text())
	}
	if info, _ := elementByDebugName(t, win, "tp.12.option.minute[5]").A11y(); info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("minute[5] not selected after Up")
	}
	injectCalendarKey(t, win, 27, 0) // Escape closes popup, focus stays input
	commit(t, win)
	if ctrl.Open() || debugVisibleByName(t, win, "tp.12.popup") {
		t.Errorf("Escape did not close time picker popup")
	}
	if !tp.Focused() {
		t.Errorf("Escape did not restore input focus")
	}
	// Enter toggles popup; Tab closes it and moves focus forward.
	injectCalendarKey(t, win, 13, 0)
	commit(t, win)
	if !ctrl.Open() {
		t.Fatalf("Enter did not open popup")
	}
	injectCalendarKey(t, win, wenyi.KeyTab, 0)
	commit(t, win)
	if ctrl.Open() {
		t.Errorf("Tab did not close popup")
	}
	clearFocus := elementByDebugName(t, win, "tp.12.clear")
	if !clearFocus.Focused() {
		t.Errorf("Tab from input did not focus clear action")
	}
	injectCalendarKey(t, win, wenyi.KeyTab, 0)
	commit(t, win)
	if !next.Focused() {
		t.Errorf("second Tab did not focus next control")
	}
	// Outside click closes the popup.
	if err := tp.Focus(); err != nil {
		t.Fatalf("focus 12h timepicker 2: %v", err)
	}
	commit(t, win)
	clickElement(t, win, elementByDebugName(t, win, "tp.12.clock-icon"))
	if !ctrl.Open() {
		t.Fatalf("clock icon did not reopen popup")
	}
	if err := win.InjectPointer(wenyi.PointerMove, 720, 560, 0); err != nil {
		t.Fatalf("outside move: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerDown, 720, 560, 1); err != nil {
		t.Fatalf("outside down: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerUp, 720, 560, 1); err != nil {
		t.Fatalf("outside up: %v", err)
	}
	commit(t, win)
	if ctrl.Open() || debugVisibleByName(t, win, "tp.12.popup") {
		t.Errorf("outside click did not close time picker popup")
	}

	// Controller methods.
	ctrl.SetValue(clockAt(6, 7, 8))
	commit(t, win)
	if tp.Text() != "06:07:08 a.m." || ctrl.Value().Hour() != 6 || ctrl.Value().Minute() != 7 || ctrl.Value().Second() != 8 {
		t.Errorf("controller SetValue text=%q value=%v", tp.Text(), ctrl.Value())
	}
	ctrl.SetValue(time.Time{})
	commit(t, win)
	if tp.Text() != "" || !ctrl.Value().IsZero() {
		t.Errorf("controller clear text=%q value=%v", tp.Text(), ctrl.Value())
	}
	ctrl.SetOpen(true)
	commit(t, win)
	if !ctrl.Open() {
		t.Fatalf("controller SetOpen(true) failed")
	}
	ctrl.Close()
	commit(t, win)
	if ctrl.Open() || !tp.Focused() {
		t.Errorf("controller Close open=%v focused=%v", ctrl.Open(), tp.Focused())
	}
}

func TestTimePickerMinMaxPopup24hCompactAndRegistry(t *testing.T) {
	app := newTestApp(t, 640, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 520)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))

	var changes []time.Time
	var ctrl *fluent.TimePickerController
	bounded := kit.TimePicker(col,
		fluent.TimePickerValue(clockAt(17, 0, 0)),
		fluent.TimePickerMin(clockAt(9, 0, 0)),
		fluent.TimePickerMax(clockAt(17, 0, 0)),
		fluent.TimePickerMinuteStep(30),
		fluent.OnTimePickerChange(func(t time.Time) { changes = append(changes, t) }),
		fluent.TimePickerControl(func(c *fluent.TimePickerController) { ctrl = c }),
		fluent.DebugName("tp.bound"))
	commit(t, win)
	if err := bounded.Focus(); err != nil {
		t.Fatalf("focus bounded timepicker: %v", err)
	}
	commit(t, win)
	injectCalendarKey(t, win, 38, 0) // +30m at max -> stays 17:00
	commit(t, win)
	if ctrl.Value().Hour() != 17 || ctrl.Value().Minute() != 0 || len(changes) != 0 {
		t.Errorf("bounded Up at max value=%v changes=%v, want 17:00/no change", ctrl.Value(), changes)
	}
	ctrl.SetValue(clockAt(8, 0, 0)) // below min ignored
	if ctrl.Value().Hour() != 17 {
		t.Errorf("controller accepted below-min value: %v", ctrl.Value())
	}
	ctrl.SetText("18:00")
	commit(t, win)
	if got := styleColor(debugNodeByName(t, win, "tp.bound"), "border_color"); got != p.PaletteRedBorder2 {
		t.Errorf("above-max typed border = %+v, want PaletteRedBorder2", got)
	}
	if ctrl.Value().Hour() != 17 {
		t.Errorf("above-max typed changed value: %v", ctrl.Value())
	}
	ctrl.SetText("09:00")
	commit(t, win)
	if ctrl.Value().Hour() != 9 || ctrl.Value().Minute() != 0 {
		t.Errorf("min valid typed value=%v", ctrl.Value())
	}
	injectCalendarKey(t, win, 40, 0) // -30m at min -> stays 09:00
	commit(t, win)
	if ctrl.Value().Hour() != 9 || ctrl.Value().Minute() != 0 {
		t.Errorf("bounded Down at min value=%v, want 09:00", ctrl.Value())
	}
	injectCalendarKey(t, win, 38, 0) // +30m -> 09:30
	commit(t, win)
	if ctrl.Value().Hour() != 9 || ctrl.Value().Minute() != 30 {
		t.Errorf("bounded Up value=%v, want 09:30", ctrl.Value())
	}
	// Popup hour option outside min/max is rejected (hour 8 visible around 09:30;
	// selected hour 9 scrolls the hour column by 7 rows).
	clickElement(t, win, bounded)
	if !ctrl.Open() {
		t.Fatalf("click did not open bounded popup")
	}
	clickScrolledOption(t, win, "tp.bound.option.hour[8]", 7, 32) // 08:30 < min
	if ctrl.Value().Hour() != 9 || ctrl.Value().Minute() != 30 {
		t.Errorf("out-of-range hour option changed value: %v", ctrl.Value())
	}
	if !ctrl.Open() {
		t.Errorf("rejected hour option closed popup")
	}
	clickScrolledOption(t, win, "tp.bound.option.hour[10]", 7, 32) // 10:30 valid
	if ctrl.Value().Hour() != 10 || ctrl.Value().Minute() != 30 || bounded.Text() != "10:30" {
		t.Errorf("hour option click value=%v text=%q", ctrl.Value(), bounded.Text())
	}
	injectCalendarKey(t, win, 27, 0)
	commit(t, win)

	// 24-hour popup columns (hour + minute only) with step minute options.
	var popCtrl *fluent.TimePickerController
	pop := kit.TimePicker(col,
		fluent.TimePickerValue(clockAt(23, 45, 0)),
		fluent.TimePickerMinuteStep(15),
		fluent.TimePickerControl(func(c *fluent.TimePickerController) { popCtrl = c }),
		fluent.DebugName("tp.pop"))
	commit(t, win)
	clickElement(t, win, pop)
	if !popCtrl.Open() {
		t.Fatalf("24h popup did not open")
	}
	if hasDebugName(t, win, "tp.pop.column.second") || hasDebugName(t, win, "tp.pop.column.period") {
		t.Errorf("24h popup should not have second/period columns")
	}
	if info, _ := elementByDebugName(t, win, "tp.pop.option.hour[23]").A11y(); info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("hour 23 not selected")
	}
	if info, _ := elementByDebugName(t, win, "tp.pop.option.minute[3]").A11y(); info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("minute 45 not selected")
	}
	clickScrolledOption(t, win, "tp.pop.option.minute[0]", 0, 32) // 00
	if popCtrl.Value().Hour() != 23 || popCtrl.Value().Minute() != 0 || pop.Text() != "23:00" {
		t.Errorf("minute option click value=%v text=%q", popCtrl.Value(), pop.Text())
	}
	// Selected hour 23 scrolls the hour column by 19 rows; hour 20 is visible.
	clickScrolledOption(t, win, "tp.pop.option.hour[20]", 19, 32) // 20:00
	if popCtrl.Value().Hour() != 20 || pop.Text() != "20:00" {
		t.Errorf("hour option click value=%v text=%q", popCtrl.Value(), pop.Text())
	}
	injectCalendarKey(t, win, 27, 0)
	commit(t, win)

	// Custom Go layout formatting/parsing.
	custom := kit.TimePicker(col,
		fluent.TimePickerValue(clockAt(14, 5, 0)),
		fluent.TimePickerFormat("3:04PM"),
		fluent.DebugName("tp.custom"))
	commit(t, win)
	if custom.Text() != "2:05PM" {
		t.Errorf("custom layout text = %q, want 2:05PM", custom.Text())
	}
	if err := custom.Focus(); err != nil {
		t.Fatalf("focus custom timepicker: %v", err)
	}
	commit(t, win)
	clickElement(t, win, elementByDebugName(t, win, "tp.custom.clear"))
	if err := win.InjectText("9:30AM"); err != nil {
		t.Fatalf("InjectText custom: %v", err)
	}
	commit(t, win)
	if custom.Text() != "9:30AM" || debugVisibleByName(t, win, "tp.custom.invalid-icon") {
		t.Errorf("custom typed text=%q invalid=%v", custom.Text(), debugVisibleByName(t, win, "tp.custom.invalid-icon"))
	}

	// Compact sizing for field and popup.
	compactKit := fluent.New(fluent.WithNamespace("compact"), fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(compactKit); err != nil {
		t.Fatalf("install compact kit: %v", err)
	}
	small := compactKit.TimePicker(col, fluent.SizeSmall, fluent.DebugName("c.tp.small"))
	medium := compactKit.TimePicker(col, fluent.TimePickerValue(clockAt(14, 30, 0)), fluent.DebugName("c.tp.medium"))
	commit(t, win)
	if r := layoutOf(t, small); r.H != 24 {
		t.Errorf("compact small timepicker height = %v, want 24", r.H)
	}
	if r := layoutOf(t, medium); r.H != 28 {
		t.Errorf("compact medium timepicker height = %v, want 28", r.H)
	}
	clickElement(t, win, medium)
	popup := elementByDebugName(t, win, "c.tp.medium.popup")
	// 2 columns * 56 + gap 4 + padding 8 + border 2 = 126; height 5*28 + 8 + 2 = 150.
	if r := layoutOf(t, popup); r.W != 126 || r.H != 150 {
		t.Errorf("compact timepicker popup = %vx%v, want 126x150", r.W, r.H)
	}
	injectCalendarKey(t, win, 27, 0)
	commit(t, win)

	// Registry factory accepts props/pointers and rejects unsupported types.
	reg, err := app.CreateComponent("fluent.timepicker", col, &fluent.TimePickerProps{
		Value: clockAt(14, 30, 0), Label: "Registry time", DebugName: "reg.tp",
	})
	if err != nil {
		t.Fatalf("CreateComponent timepicker: %v", err)
	}
	commit(t, win)
	if reg.DebugName() != "reg.tp" || reg.Text() != "14:30" {
		t.Errorf("registry timepicker debug=%q text=%q", reg.DebugName(), reg.Text())
	}
	if info, _ := reg.A11y(); info.Role != wenyi.A11yRoleTextInput || info.Name != "Registry time" {
		t.Errorf("registry timepicker a11y = %+v, want TextInput/Registry time", info)
	}
	if _, err := app.CreateComponent("fluent.timepicker", col, fluent.ButtonProps{}); err == nil {
		t.Errorf("fluent.timepicker accepted unsupported options type")
	}
}
