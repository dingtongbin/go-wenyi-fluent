// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestTimePickerPopupKeyboardNavigationAndNonStepValue(t *testing.T) {
	app := newTestApp(t, 760, 620)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 760, 620)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var ctrl *fluent.TimePickerController
	tp := kit.TimePicker(col,
		fluent.TimePickerValue(clockAt(14, 7, 0)),
		fluent.TimePickerMinuteStep(15),
		fluent.TimePickerLabel("Start time"),
		fluent.TimePickerControl(func(c *fluent.TimePickerController) { ctrl = c }),
		fluent.DebugName("reg.tp"))
	next := kit.Button(col, "Next", fluent.DebugName("reg.tp.next"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("TimePicker controller missing")
	}
	// Non-step-aligned minute 07 is retained and selected in the step-15 list.
	if err := tp.Focus(); err != nil {
		t.Fatalf("focus timepicker: %v", err)
	}
	commit(t, win)
	injectCalendarKey(t, win, 13, 0) // Enter opens popup and focuses hour column
	commit(t, win)
	if !ctrl.Open() {
		t.Fatal("Enter did not open TimePicker popup")
	}
	hourOpt := elementByDebugName(t, win, "reg.tp.option.hour[14]")
	minuteOpt := elementByDebugName(t, win, "reg.tp.option.minute[1]")
	if !hourOpt.Focused() {
		t.Errorf("keyboard open did not focus selected hour option")
	}
	if info, _ := hourOpt.A11y(); info.Role != wenyi.A11yRoleListItem || info.Name != "Hour 14" ||
		info.Flags&wenyi.A11yFlagSelected == 0 || info.Flags&wenyi.A11yFlagFocusable == 0 {
		t.Errorf("hour option a11y = %+v, want ListItem/Hour 14/Selected/Focusable", info)
	}
	if info, _ := minuteOpt.A11y(); info.Name != "Minute 7" || info.Flags&wenyi.A11yFlagSelected == 0 ||
		info.Flags&wenyi.A11yFlagFocusable == 0 {
		t.Errorf("non-step minute option a11y = %+v, want Minute 7/Selected/Focusable", info)
	}
	// Right moves to minute column, Down selects next list entry (15), Home/End
	// and PageUp/PageDown navigate entries.
	injectCalendarKey(t, win, 39, 0) // Right -> minute column
	commit(t, win)
	if !minuteOpt.Focused() {
		t.Errorf("Right did not focus selected minute option (07)")
	}
	injectCalendarKey(t, win, 40, 0) // Down -> 15
	commit(t, win)
	if ctrl.Value().Minute() != 15 || tp.Text() != "14:15" {
		t.Errorf("Down minute value=%v text=%q, want 14:15", ctrl.Value(), tp.Text())
	}
	if !elementByDebugName(t, win, "reg.tp.option.minute[2]").Focused() {
		t.Errorf("Down did not focus minute 15 option")
	}
	injectCalendarKey(t, win, 38, 0) // Up -> 07
	commit(t, win)
	if ctrl.Value().Minute() != 7 {
		t.Errorf("Up minute value=%v, want 7", ctrl.Value())
	}
	injectCalendarKey(t, win, 35, 0) // End -> last minute 45
	commit(t, win)
	if ctrl.Value().Minute() != 45 {
		t.Errorf("End minute value=%v, want 45", ctrl.Value())
	}
	injectCalendarKey(t, win, 36, 0) // Home -> first minute 0
	commit(t, win)
	if ctrl.Value().Minute() != 0 {
		t.Errorf("Home minute value=%v, want 0", ctrl.Value())
	}
	injectCalendarKey(t, win, 34, 0) // PageDown -> +5 entries (clamped last)
	commit(t, win)
	if ctrl.Value().Minute() != 45 {
		t.Errorf("PageDown minute value=%v, want 45", ctrl.Value())
	}
	injectCalendarKey(t, win, 33, 0) // PageUp -> back 5 entries
	commit(t, win)
	if ctrl.Value().Minute() != 0 {
		t.Errorf("PageUp minute value=%v, want 0", ctrl.Value())
	}
	// Left returns to hour column; Up/Down/Enter commit.
	injectCalendarKey(t, win, 37, 0) // Left -> hour
	commit(t, win)
	injectCalendarKey(t, win, 40, 0) // Down -> hour 15
	commit(t, win)
	if ctrl.Value().Hour() != 15 {
		t.Errorf("hour Down value=%v, want 15", ctrl.Value())
	}
	injectCalendarKey(t, win, 13, 0) // Enter commits/closes
	commit(t, win)
	if ctrl.Open() || !tp.Focused() {
		t.Errorf("Enter commit: open=%v inputFocused=%v, want false/true", ctrl.Open(), tp.Focused())
	}
	if ctrl.Value().Hour() != 15 || ctrl.Value().Minute() != 0 || tp.Text() != "15:00" {
		t.Errorf("committed value=%v text=%q, want 15:00", ctrl.Value(), tp.Text())
	}
	// Escape cancels live popup edits and restores input focus.
	injectCalendarKey(t, win, 13, 0) // reopen
	commit(t, win)
	injectCalendarKey(t, win, 40, 0) // hour 16 live
	commit(t, win)
	if ctrl.Value().Hour() != 16 {
		t.Fatalf("live popup edit hour=%v, want 16", ctrl.Value().Hour())
	}
	injectCalendarKey(t, win, 27, 0) // Escape cancels
	commit(t, win)
	if ctrl.Open() || !tp.Focused() {
		t.Errorf("Escape: open=%v inputFocused=%v, want false/true", ctrl.Open(), tp.Focused())
	}
	if ctrl.Value().Hour() != 15 || tp.Text() != "15:00" {
		t.Errorf("Escape cancel value=%v text=%q, want 15:00", ctrl.Value(), tp.Text())
	}
	// Tab closes/commits and moves focus forward.
	injectCalendarKey(t, win, 13, 0)
	commit(t, win)
	injectCalendarKey(t, win, wenyi.KeyTab, 0)
	commit(t, win)
	if ctrl.Open() {
		t.Errorf("Tab left TimePicker popup open")
	}
	if !tp.Focused() && !elementByDebugName(t, win, "reg.tp.clear").Focused() && !next.Focused() {
		t.Errorf("Tab did not move/restore focus to input or next control")
	}
}

func TestTimePicker12HourPopupColumnsKeyboard(t *testing.T) {
	app := newTestApp(t, 760, 620)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 760, 620)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	var ctrl *fluent.TimePickerController
	tp := kit.TimePicker(col,
		fluent.TimePickerValue(clockAt(14, 15, 30)),
		fluent.TimePicker12Hour(), fluent.TimePickerShowSeconds(), fluent.TimePickerMinuteStep(5),
		fluent.TimePickerLabel("Alarm"),
		fluent.TimePickerControl(func(c *fluent.TimePickerController) { ctrl = c }),
		fluent.DebugName("reg.tp12"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("12h TimePicker controller missing")
	}
	if err := tp.Focus(); err != nil {
		t.Fatal(err)
	}
	commit(t, win)
	injectCalendarKey(t, win, 13, 0)
	commit(t, win)
	if !ctrl.Open() {
		t.Fatal("12h popup did not open")
	}
	// Hour 2 PM -> 14:15:30. Navigate Right through minute, second, period.
	injectCalendarKey(t, win, 39, 0) // minute
	commit(t, win)
	injectCalendarKey(t, win, 40, 0) // minute 20
	commit(t, win)
	injectCalendarKey(t, win, 39, 0) // second
	commit(t, win)
	injectCalendarKey(t, win, 40, 0) // second 31
	commit(t, win)
	injectCalendarKey(t, win, 39, 0) // period
	commit(t, win)
	if info, _ := elementByDebugName(t, win, "reg.tp12.option.period[1]").A11y(); info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("period PM not selected before toggle")
	}
	injectCalendarKey(t, win, 38, 0) // Up -> AM
	commit(t, win)
	if ctrl.Value().Hour() != 2 || ctrl.Value().Minute() != 20 || ctrl.Value().Second() != 31 {
		t.Errorf("12h keyboard selection value=%v, want 02:20:31", ctrl.Value())
	}
	if info, _ := elementByDebugName(t, win, "reg.tp12.option.period[0]").A11y(); info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("period AM not selected after Up")
	}
	injectCalendarKey(t, win, 13, 0)
	commit(t, win)
	if ctrl.Open() || ctrl.Value().Hour() != 2 || tp.Text() != "02:20:31 AM" {
		t.Errorf("12h commit open=%v value=%v text=%q", ctrl.Open(), ctrl.Value(), tp.Text())
	}
}
