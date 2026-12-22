// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"
	"time"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestDatePickerKeyboardOpenNavigatesAndSelectsCalendar(t *testing.T) {
	app := newTestApp(t, 760, 640)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 760, 640)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	var ctrl *fluent.DatePickerController
	dp := kit.DatePicker(col,
		fluent.DatePickerValue(dateUTC(2024, time.February, 29)),
		fluent.DatePickerToday(dateUTC(2024, time.February, 15)),
		fluent.DatePickerLabel("Start date"),
		fluent.DatePickerControl(func(c *fluent.DatePickerController) { ctrl = c }),
		fluent.DebugName("reg.dp"))
	next := kit.Button(col, "Next", fluent.DebugName("reg.dp.next"))
	commit(t, win)
	if ctrl == nil {
		t.Fatal("DatePicker controller missing")
	}
	if err := dp.Focus(); err != nil {
		t.Fatalf("focus datepicker: %v", err)
	}
	commit(t, win)
	injectCalendarKey(t, win, 40, 0) // Down opens
	commit(t, win)
	if !ctrl.Open() {
		t.Fatal("Down did not open DatePicker popup")
	}
	checkFocusedDay := func(want string) {
		t.Helper()
		el := calendarCellByA11yName(t, win, "reg.dp.calendar", want)
		if !el.Focused() {
			t.Errorf("expected calendar day %q focused, actual not focused", want)
		}
	}
	checkFocusedDay("February 29, 2024")
	injectCalendarKey(t, win, 39, 0) // Right -> March 1
	commit(t, win)
	checkFocusedDay("March 1, 2024")
	injectCalendarKey(t, win, 40, 0) // Down -> March 8
	commit(t, win)
	checkFocusedDay("March 8, 2024")
	injectCalendarKey(t, win, 36, 0) // Home -> Sunday March 3
	commit(t, win)
	checkFocusedDay("March 3, 2024")
	injectCalendarKey(t, win, 35, 0) // End -> Saturday March 9
	commit(t, win)
	checkFocusedDay("March 9, 2024")
	injectCalendarKey(t, win, 33, 0) // PageUp -> February 9
	commit(t, win)
	checkFocusedDay("February 9, 2024")
	injectCalendarKey(t, win, 34, 0) // PageDown -> March 9
	commit(t, win)
	checkFocusedDay("March 9, 2024")
	injectCalendarKey(t, win, wenyi.KeyEnter, 0)
	commit(t, win)
	if ctrl.Open() || !dp.Focused() {
		t.Errorf("Enter selection: open=%v inputFocused=%v, want false/true", ctrl.Open(), dp.Focused())
	}
	if !sameTestDate(ctrl.Value(), dateUTC(2024, time.March, 9)) || dp.Text() != "2024-03-09" {
		t.Errorf("Enter selection value=%v text=%q, want 2024-03-09", ctrl.Value(), dp.Text())
	}
	// Up opens and focuses the grid; Escape closes and restores input focus.
	injectCalendarKey(t, win, 38, 0)
	commit(t, win)
	if !ctrl.Open() {
		t.Fatal("Up did not open DatePicker popup")
	}
	checkFocusedDay("March 9, 2024")
	injectCalendarKey(t, win, 27, 0)
	commit(t, win)
	if ctrl.Open() || !dp.Focused() {
		t.Errorf("Escape: open=%v inputFocused=%v, want false/true", ctrl.Open(), dp.Focused())
	}
	// Tab closes and returns focus to the input's next focusable control.
	injectCalendarKey(t, win, 40, 0)
	commit(t, win)
	if !ctrl.Open() {
		t.Fatal("Down did not reopen DatePicker popup")
	}
	injectCalendarKey(t, win, wenyi.KeyTab, 0)
	commit(t, win)
	if ctrl.Open() {
		t.Errorf("Tab left DatePicker popup open")
	}
	if !dp.Focused() && !elementByDebugName(t, win, "reg.dp.clear").Focused() && !next.Focused() {
		t.Errorf("Tab did not restore/move focus to an input/next control")
	}
}
