// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"
	"time"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func dateUTC(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func calendarCellByA11yName(t *testing.T, win *wenyi.Window, debugRoot, name string) *wenyi.Element {
	t.Helper()
	for i := 0; i < 42; i++ {
		el := elementByDebugName(t, win, debugRoot+".day["+itoaTest(i)+"]")
		info, err := el.A11y()
		if err == nil && info.Name == name {
			return el
		}
	}
	t.Fatalf("calendar %s cell %q not found", debugRoot, name)
	return nil
}

func calendarCellDebugIndex(t *testing.T, win *wenyi.Window, debugRoot, name string) int {
	t.Helper()
	for i := 0; i < 42; i++ {
		el := elementByDebugName(t, win, debugRoot+".day["+itoaTest(i)+"]")
		info, err := el.A11y()
		if err == nil && info.Name == name {
			return i
		}
	}
	t.Fatalf("calendar %s cell %q not found", debugRoot, name)
	return -1
}

func TestCalendarGridLeapYearNavigationAndA11y(t *testing.T) {
	app := newTestApp(t, 720, 620)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 720, 620)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var selected []time.Time
	var displays [][2]int
	var ctrl *fluent.CalendarController
	cal := kit.Calendar(col,
		fluent.CalendarValue(dateUTC(2024, time.February, 29)),
		fluent.CalendarToday(dateUTC(2024, time.February, 15)),
		fluent.CalendarLabel("Event date"),
		fluent.OnCalendarSelect(func(date time.Time) { selected = append(selected, date) }),
		fluent.OnCalendarDisplayChange(func(year, month int) { displays = append(displays, [2]int{year, month}) }),
		fluent.CalendarControl(func(c *fluent.CalendarController) { ctrl = c }),
		fluent.DebugName("cal"))
	if ctrl == nil {
		t.Fatalf("CalendarControl missing")
	}
	commit(t, win)
	if r := layoutOf(t, cal); r.W != 268 || r.H != 296 {
		t.Errorf("calendar layout = %vx%v, want 268x296", r.W, r.H)
	}
	if info, err := cal.A11y(); err != nil || info.Role != wenyi.A11yRoleGroup || info.Name != "Event date" {
		t.Errorf("calendar a11y = %+v err=%v, want Group/Event date", info, err)
	}
	for _, name := range []string{
		"cal.header", "cal.header.prev-year", "cal.header.prev-month", "cal.header.label",
		"cal.header.next-month", "cal.header.next-year", "cal.weekdays", "cal.weekday[0]",
		"cal.weekday[6]", "cal.grid", "cal.week[0]", "cal.week[5]", "cal.day[0]", "cal.day[41]",
	} {
		if !hasDebugName(t, win, name) {
			t.Errorf("calendar missing debug child %q", name)
		}
	}
	if got := debugNodeByName(t, win, "cal.header.label")["text"]; got != "February 2024" {
		t.Errorf("header label = %v, want February 2024", got)
	}
	for i, want := range []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"} {
		if got := debugNodeByName(t, win, "cal.weekday["+itoaTest(i)+"]")["text"]; got != want {
			t.Errorf("weekday[%d] = %v, want %s", i, got, want)
		}
	}
	// Feb 1 2024 is Thursday: grid starts Sunday Jan 28 and ends Saturday Mar 9.
	if info, _ := elementByDebugName(t, win, "cal.day[0]").A11y(); info.Name != "January 28, 2024" {
		t.Errorf("day[0] a11y = %+v, want January 28, 2024", info)
	}
	if info, _ := elementByDebugName(t, win, "cal.day[41]").A11y(); info.Name != "March 9, 2024" {
		t.Errorf("day[41] a11y = %+v, want March 9, 2024", info)
	}
	selectedCell := elementByDebugName(t, win, "cal.day[32]")
	info, _ := selectedCell.A11y()
	if info.Role != wenyi.A11yRoleListItem || info.Name != "February 29, 2024" || info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("selected day a11y = %+v, want ListItem/February 29, 2024/Selected", info)
	}
	if got := styleColor(debugNodeByName(t, win, "cal.day[32]"), "background"); got != p.BrandBackground {
		t.Errorf("selected day background = %+v, want BrandBackground", got)
	}
	// Today (Feb 15, index 4+14=18) uses brand ink + stroke.
	if got := styleColor(debugNodeByName(t, win, "cal.day[18]"), "border_color"); got != p.BrandStroke1 {
		t.Errorf("today border = %+v, want BrandStroke1", got)
	}
	if got := debugTextColor(t, win, "cal.day[18]"); got != p.BrandForeground1 {
		t.Errorf("today text color = %+v, want BrandForeground1", got)
	}
	if got := debugTextColor(t, win, "cal.day[0]"); got != p.Foreground3 {
		t.Errorf("outside-month text color = %+v, want Foreground3", got)
	}
	if ctrl.Today() != dateUTC(2024, time.February, 15) {
		t.Errorf("controller Today = %v", ctrl.Today())
	}
	if y, m := ctrl.Display(); y != 2024 || m != 2 {
		t.Errorf("controller Display = %d/%d, want 2024/2", y, m)
	}

	// Pointer click selects a date and emits one callback.
	feb12 := calendarCellByA11yName(t, win, "cal", "February 12, 2024")
	clickElement(t, win, feb12)
	if len(selected) != 1 || !sameTestDate(selected[0], dateUTC(2024, time.February, 12)) {
		t.Errorf("pointer selection = %v, want 2024-02-12", selected)
	}
	if info, _ := calendarCellByA11yName(t, win, "cal", "February 12, 2024").A11y(); info.Flags&wenyi.A11yFlagSelected == 0 {
		t.Errorf("clicked date not marked Selected")
	}
	if !feb12.Focused() {
		t.Errorf("clicked day cell not focused")
	}

	// Keyboard grid: arrows, Home/End, PageUp/PageDown with month rollover.
	checkFocusedDay := func(want string) {
		t.Helper()
		el := calendarCellByA11yName(t, win, "cal", want)
		if !el.Focused() || !el.FocusVisible() {
			t.Errorf("day %q focused=%v visible=%v, want focused focus-visible", want, el.Focused(), el.FocusVisible())
		}
	}
	checkFocusedDay("February 12, 2024")
	injectCalendarKey(t, win, 39, 0) // Right
	commit(t, win)
	checkFocusedDay("February 13, 2024")
	injectCalendarKey(t, win, 40, 0) // Down
	commit(t, win)
	checkFocusedDay("February 20, 2024")
	injectCalendarKey(t, win, 38, 0) // Up
	commit(t, win)
	checkFocusedDay("February 13, 2024")
	injectCalendarKey(t, win, 36, 0) // Home -> Sunday Feb 11
	commit(t, win)
	checkFocusedDay("February 11, 2024")
	injectCalendarKey(t, win, 35, 0) // End -> Saturday Feb 17
	commit(t, win)
	checkFocusedDay("February 17, 2024")
	injectCalendarKey(t, win, 34, 0) // PageDown -> March 17
	commit(t, win)
	checkFocusedDay("March 17, 2024")
	if got := debugNodeByName(t, win, "cal.header.label")["text"]; got != "March 2024" {
		t.Errorf("header after PageDown = %v, want March 2024", got)
	}
	if len(displays) == 0 || displays[len(displays)-1] != [2]int{2024, 3} {
		t.Errorf("display changes = %v, want trailing 2024/3", displays)
	}
	injectCalendarKey(t, win, 33, 0) // PageUp -> February 17
	commit(t, win)
	checkFocusedDay("February 17, 2024")
	if got := debugNodeByName(t, win, "cal.header.label")["text"]; got != "February 2024" {
		t.Errorf("header after PageUp = %v, want February 2024", got)
	}
	// Leap-year rollover: Jan 31 PageDown -> Feb 29 2024.
	ctrl.SetDisplay(2024, 1)
	ctrl.SetSelected(dateUTC(2024, time.January, 31))
	commit(t, win)
	jan31 := calendarCellByA11yName(t, win, "cal", "January 31, 2024")
	if err := jan31.Focus(); err != nil {
		t.Fatalf("focus Jan 31: %v", err)
	}
	commit(t, win)
	injectCalendarKey(t, win, 34, 0) // PageDown
	commit(t, win)
	checkFocusedDay("February 29, 2024")
	if got := debugNodeByName(t, win, "cal.header.label")["text"]; got != "February 2024" {
		t.Errorf("header after leap rollover = %v, want February 2024", got)
	}

	// Header navigation buttons move months and years.
	clickElement(t, win, elementByDebugName(t, win, "cal.header.next-month"))
	if got := debugNodeByName(t, win, "cal.header.label")["text"]; got != "March 2024" {
		t.Errorf("next month header = %v, want March 2024", got)
	}
	clickElement(t, win, elementByDebugName(t, win, "cal.header.next-year"))
	if got := debugNodeByName(t, win, "cal.header.label")["text"]; got != "March 2025" {
		t.Errorf("next year header = %v, want March 2025", got)
	}
	clickElement(t, win, elementByDebugName(t, win, "cal.header.prev-year"))
	clickElement(t, win, elementByDebugName(t, win, "cal.header.prev-month"))
	if got := debugNodeByName(t, win, "cal.header.label")["text"]; got != "February 2024" {
		t.Errorf("prev navigation header = %v, want February 2024", got)
	}
	// Controller navigation helpers.
	ctrl.NextMonth()
	if y, m := ctrl.Display(); y != 2024 || m != 3 {
		t.Errorf("NextMonth display = %d/%d", y, m)
	}
	ctrl.PrevMonth()
	ctrl.NextYear()
	ctrl.PrevYear()
	if y, m := ctrl.Display(); y != 2024 || m != 2 {
		t.Errorf("controller display after round-trip = %d/%d", y, m)
	}
}

func injectCalendarKey(t *testing.T, win *wenyi.Window, key int32, modifiers uint32) {
	t.Helper()
	if err := win.InjectKey(wenyi.KeyDown, key, modifiers); err != nil {
		t.Fatalf("InjectKey(%d, %d): %v", key, modifiers, err)
	}
}

func sameTestDate(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

func TestCalendarRulesRangeLocalizationAndController(t *testing.T) {
	app := newTestApp(t, 720, 620)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 720, 620)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var selected []time.Time
	var ctrl *fluent.CalendarController
	cal := kit.Calendar(col,
		fluent.CalendarValue(dateUTC(2024, time.February, 14)),
		fluent.CalendarToday(dateUTC(2024, time.February, 12)),
		fluent.CalendarMin(dateUTC(2024, time.February, 5)),
		fluent.CalendarMax(dateUTC(2024, time.February, 20)),
		fluent.CalendarDisabledDates(dateUTC(2024, time.February, 10)),
		fluent.CalendarDisabledWeekdays(time.Saturday, time.Sunday),
		fluent.CalendarRangeStart(dateUTC(2024, time.February, 12)),
		fluent.CalendarRangeEnd(dateUTC(2024, time.February, 16)),
		fluent.OnCalendarSelect(func(date time.Time) { selected = append(selected, date) }),
		fluent.CalendarControl(func(c *fluent.CalendarController) { ctrl = c }),
		fluent.DebugName("cal.rules"))
	commit(t, win)
	_ = cal
	for _, tc := range []struct {
		name     string
		disabled bool
	}{
		{"February 4, 2024", true},  // before min
		{"February 5, 2024", false}, // min inclusive
		{"February 10, 2024", true}, // explicit disabled date
		{"February 11, 2024", true}, // Sunday weekday
		{"February 14, 2024", false},
		{"February 17, 2024", true},  // Saturday weekday
		{"February 20, 2024", false}, // max inclusive
		{"February 21, 2024", true},  // after max
	} {
		el := calendarCellByA11yName(t, win, "cal.rules", tc.name)
		info, _ := el.A11y()
		isDisabled := info.Flags&wenyi.A11yFlagDisabled != 0
		if isDisabled != tc.disabled {
			t.Errorf("%s disabled=%v, want %v", tc.name, isDisabled, tc.disabled)
		}
		if el.Enabled() == tc.disabled {
			t.Errorf("%s Enabled() = %v, want %v", tc.name, el.Enabled(), !tc.disabled)
		}
	}
	// Range endpoints use the selected brand fill; interior days use the
	// tinted range fill; selected date Feb 14 is an endpoint/selected cell.
	// Feb 2024 grid starts Jan 28: Feb 12=day[15], Feb 13=day[16], Feb 14=day[17].
	if got := styleColor(debugNodeByName(t, win, "cal.rules.day[15]"), "background"); got != p.BrandBackground {
		t.Errorf("range endpoint Feb 12 background = %+v, want BrandBackground", got)
	}
	if got := styleColor(debugNodeByName(t, win, "cal.rules.day[16]"), "background"); got != p.BrandBackground2 {
		t.Errorf("in-range Feb 13 background = %+v, want BrandBackground2", got)
	}
	if got := styleColor(debugNodeByName(t, win, "cal.rules.day[17]"), "background"); got != p.BrandBackground {
		t.Errorf("selected Feb 14 background = %+v, want BrandBackground", got)
	}
	// Clicking a disabled day does nothing.
	disabledDay := calendarCellByA11yName(t, win, "cal.rules", "February 10, 2024")
	clickElement(t, win, disabledDay)
	if len(selected) != 0 {
		t.Errorf("disabled date click emitted selection: %v", selected)
	}
	// Clicking an enabled day selects it.
	enabledDay := calendarCellByA11yName(t, win, "cal.rules", "February 19, 2024")
	clickElement(t, win, enabledDay)
	if len(selected) != 1 || !sameTestDate(selected[0], dateUTC(2024, time.February, 19)) {
		t.Errorf("enabled click selection = %v, want 2024-02-19", selected)
	}
	// Keyboard arrows skip disabled dates (Feb 9 -> Feb 11 skipping Feb 10).
	feb9 := calendarCellByA11yName(t, win, "cal.rules", "February 9, 2024")
	if err := feb9.Focus(); err != nil {
		t.Fatalf("focus Feb 9: %v", err)
	}
	commit(t, win)
	injectCalendarKey(t, win, 39, 0) // Right skips disabled Feb 10 to Feb 11? Feb 11 is Sunday disabled too -> Feb 12
	commit(t, win)
	if !calendarCellByA11yName(t, win, "cal.rules", "February 12, 2024").Focused() {
		t.Errorf("Right did not skip disabled dates to Feb 12")
	}
	// Controller enforces rules and navigation.
	if ctrl == nil {
		t.Fatalf("CalendarControl missing")
	}
	if !sameTestDate(ctrl.Selected(), dateUTC(2024, time.February, 19)) {
		t.Errorf("controller Selected = %v", ctrl.Selected())
	}
	ctrl.SetSelected(dateUTC(2024, time.February, 10)) // disabled
	if !sameTestDate(ctrl.Selected(), dateUTC(2024, time.February, 19)) {
		t.Errorf("controller accepted disabled date: %v", ctrl.Selected())
	}
	ctrl.SetSelected(dateUTC(2024, time.February, 5))
	if len(selected) != 2 || !sameTestDate(selected[1], dateUTC(2024, time.February, 5)) {
		t.Errorf("controller SetSelected callback = %v", selected)
	}
	ctrl.SetDisplay(2024, 3)
	if y, m := ctrl.Display(); y != 2024 || m != 3 {
		t.Errorf("controller SetDisplay = %d/%d, want 2024/3", y, m)
	}
	ctrl.SetSelected(dateUTC(2024, time.March, 4)) // outside max Feb 20
	if !sameTestDate(ctrl.Selected(), dateUTC(2024, time.February, 5)) {
		t.Errorf("controller accepted out-of-range date: %v", ctrl.Selected())
	}
	if ctrl.Count() != 1 {
		t.Errorf("controller Count disabled dates = %d, want 1", ctrl.Count())
	}
	start, end := ctrl.Range()
	if !sameTestDate(start, dateUTC(2024, time.February, 12)) || !sameTestDate(end, dateUTC(2024, time.February, 16)) {
		t.Errorf("controller Range = %v..%v", start, end)
	}

	// Range mode: two clicks define an ordered range, third starts over.
	var ranges [][2]time.Time
	rangeCal := kit.Calendar(col,
		fluent.CalendarToday(dateUTC(2024, time.June, 1)),
		fluent.CalendarDisplay(2024, 6),
		fluent.CalendarRangeMode(true),
		fluent.OnCalendarRangeChange(func(start, end time.Time) { ranges = append(ranges, [2]time.Time{start, end}) }),
		fluent.DebugName("cal.range"))
	commit(t, win)
	_ = rangeCal
	clickElement(t, win, calendarCellByA11yName(t, win, "cal.range", "June 20, 2024"))
	clickElement(t, win, calendarCellByA11yName(t, win, "cal.range", "June 10, 2024"))
	if len(ranges) != 2 {
		t.Fatalf("range callbacks = %v, want 2 entries", ranges)
	}
	if !sameTestDate(ranges[1][0], dateUTC(2024, time.June, 10)) || !sameTestDate(ranges[1][1], dateUTC(2024, time.June, 20)) {
		t.Errorf("range = %v..%v, want ordered June 10..20", ranges[1][0], ranges[1][1])
	}
	// June 1 2024 is Saturday; firstDay Sunday -> offset 6; interior June 15.
	idx15 := calendarCellDebugIndex(t, win, "cal.range", "June 15, 2024")
	if got := styleColor(debugNodeByName(t, win, "cal.range.day["+itoaTest(idx15)+"]"), "background"); got != p.BrandBackground2 {
		t.Errorf("range interior June 15 background = %+v, want BrandBackground2", got)
	}
	clickElement(t, win, calendarCellByA11yName(t, win, "cal.range", "June 25, 2024"))
	if len(ranges) != 3 || !sameTestDate(ranges[2][0], dateUTC(2024, time.June, 25)) || !ranges[2][1].IsZero() {
		t.Errorf("third range click = %v, want June 25..zero", ranges)
	}

	// Localization hooks: Monday-first week, custom weekday/month labels and
	// custom accessible date format.
	loc := kit.Calendar(col,
		fluent.CalendarDisplay(2024, 2),
		fluent.CalendarFirstDayOfWeek(time.Monday),
		fluent.CalendarWeekdayLabels("Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"),
		fluent.CalendarMonthLabels("M01", "M02", "M03", "M04", "M05", "M06", "M07", "M08", "M09", "M10", "M11", "M12"),
		fluent.CalendarDateFormat(func(d time.Time) string {
			return d.Format("2006/01/02")
		}),
		fluent.DebugName("cal.loc"))
	commit(t, win)
	if got := debugNodeByName(t, win, "cal.loc.header.label")["text"]; got != "M02 2024" {
		t.Errorf("localized header = %v, want M02 2024", got)
	}
	if got := debugNodeByName(t, win, "cal.loc.weekday[0]")["text"]; got != "Mo" {
		t.Errorf("localized weekday[0] = %v, want Mo", got)
	}
	if got := debugNodeByName(t, win, "cal.loc.weekday[6]")["text"]; got != "Su" {
		t.Errorf("localized weekday[6] = %v, want Su", got)
	}
	// Monday-first February 2024 starts Jan 29 (Monday) at day[0].
	if info, _ := elementByDebugName(t, win, "cal.loc.day[0]").A11y(); info.Name != "2024/01/29" {
		t.Errorf("localized day[0] a11y = %+v, want 2024/01/29", info)
	}
	_ = loc
}

func TestDatePickerFormatParseClearInvalidAndPopup(t *testing.T) {
	app := newTestApp(t, 760, 640)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 640)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	var changes []time.Time
	var texts []string
	var ctrl *fluent.DatePickerController
	dp := kit.DatePicker(col,
		fluent.DatePickerValue(dateUTC(2024, time.February, 29)),
		fluent.DatePickerToday(dateUTC(2024, time.February, 15)),
		fluent.DatePickerMin(dateUTC(2024, time.February, 1)),
		fluent.DatePickerMax(dateUTC(2024, time.December, 31)),
		fluent.DatePickerDisabledDates(dateUTC(2024, time.March, 15)),
		fluent.DatePickerLabel("Start date"),
		fluent.DatePickerPlaceholder("Pick a date"),
		fluent.OnDatePickerChange(func(date time.Time) { changes = append(changes, date) }),
		fluent.OnTextChange(func(text string) { texts = append(texts, text) }),
		fluent.DatePickerControl(func(c *fluent.DatePickerController) { ctrl = c }),
		fluent.DebugName("dp.start"))
	next := kit.Button(col, "Next", fluent.DebugName("dp.next"))
	if ctrl == nil {
		t.Fatalf("DatePickerControl missing")
	}
	commit(t, win)
	if r := layoutOf(t, dp); r.H != 32 {
		t.Errorf("datepicker height = %v, want 32", r.H)
	}
	for _, name := range []string{"dp.start.underline", "dp.start.calendar-icon", "dp.start.clear"} {
		if !hasDebugName(t, win, name) {
			t.Errorf("datepicker missing debug child %q", name)
		}
	}
	if dp.Text() != "2024-02-29" || ctrl.Text() != "2024-02-29" {
		t.Errorf("initial text = %q/%q, want 2024-02-29", dp.Text(), ctrl.Text())
	}
	if !sameTestDate(ctrl.Value(), dateUTC(2024, time.February, 29)) {
		t.Errorf("initial value = %v", ctrl.Value())
	}
	if !debugVisibleByName(t, win, "dp.start.clear") {
		t.Errorf("clear button not visible for non-empty date")
	}
	if info, err := dp.A11y(); err != nil || info.Role != wenyi.A11yRoleTextInput || info.Name != "Start date" ||
		info.Flags&wenyi.A11yFlagExpanded != 0 {
		t.Errorf("datepicker a11y = %+v err=%v, want TextInput/Start date/collapsed", info, err)
	}

	// Clear action empties the field, emits zero value and hides clear.
	clickElement(t, win, elementByDebugName(t, win, "dp.start.clear"))
	if dp.Text() != "" || !ctrl.Value().IsZero() || len(changes) != 1 || !changes[0].IsZero() {
		t.Errorf("clear state text=%q value=%v changes=%v", dp.Text(), ctrl.Value(), changes)
	}
	if debugVisibleByName(t, win, "dp.start.clear") {
		t.Errorf("clear button still visible after clear")
	}
	if !dp.Focused() {
		t.Errorf("clear did not restore input focus")
	}

	// Typing a valid formatted date parses and emits OnChange/OnTextChange.
	if err := win.InjectText("2024-03-10"); err != nil {
		t.Fatalf("InjectText valid: %v", err)
	}
	commit(t, win)
	if dp.Text() != "2024-03-10" || !sameTestDate(ctrl.Value(), dateUTC(2024, time.March, 10)) {
		t.Errorf("typed valid text=%q value=%v", dp.Text(), ctrl.Value())
	}
	if len(changes) != 2 || !sameTestDate(changes[1], dateUTC(2024, time.March, 10)) {
		t.Errorf("changes after typing = %v", changes)
	}
	if len(texts) == 0 || texts[len(texts)-1] != "2024-03-10" {
		t.Errorf("text changes = %v, want trailing 2024-03-10", texts)
	}
	if !debugVisibleByName(t, win, "dp.start.clear") {
		t.Errorf("clear button hidden after valid text")
	}

	// Invalid text shows error border/icon, keeps the last valid value and
	// does not emit OnChange.
	ctrl.SetText("not-a-date")
	commit(t, win)
	if got := styleColor(debugNodeByName(t, win, "dp.start"), "border_color"); got != p.PaletteRedBorder2 {
		t.Errorf("invalid text border = %+v, want PaletteRedBorder2", got)
	}
	if !debugVisibleByName(t, win, "dp.start.invalid-icon") {
		t.Errorf("invalid text did not show validation icon")
	}
	if !sameTestDate(ctrl.Value(), dateUTC(2024, time.March, 10)) || len(changes) != 2 {
		t.Errorf("invalid text changed value/changes: value=%v changes=%v", ctrl.Value(), changes)
	}
	// Out-of-range and disabled dates are rejected as invalid.
	for _, bad := range []string{"2024-01-31", "2024-03-15", "2024-02-30", "2025-01-01"} {
		ctrl.SetText(bad)
		commit(t, win)
		if got := styleColor(debugNodeByName(t, win, "dp.start"), "border_color"); got != p.PaletteRedBorder2 {
			t.Errorf("rejected %q border = %+v, want PaletteRedBorder2", bad, got)
		}
		if !sameTestDate(ctrl.Value(), dateUTC(2024, time.March, 10)) {
			t.Errorf("rejected %q changed value to %v", bad, ctrl.Value())
		}
	}
	// A valid date clears the invalid state and updates value.
	ctrl.SetText("2024-02-29")
	commit(t, win)
	if got := styleColor(debugNodeByName(t, win, "dp.start"), "border_color"); got != p.CompoundBrandStroke {
		t.Errorf("valid text border = %+v, want CompoundBrandStroke %+v", got, p.CompoundBrandStroke)
	}
	if debugVisibleByName(t, win, "dp.start.invalid-icon") {
		t.Errorf("valid text kept validation icon visible")
	}
	if !sameTestDate(ctrl.Value(), dateUTC(2024, time.February, 29)) {
		t.Errorf("valid text value = %v", ctrl.Value())
	}

	// Popup calendar opens on Down, anchors inside viewport, Escape closes and
	// restores focus.
	if err := dp.Focus(); err != nil {
		t.Fatalf("focus datepicker: %v", err)
	}
	commit(t, win)
	injectCalendarKey(t, win, 40, 0) // Down opens
	commit(t, win)
	if !ctrl.Open() || !debugVisibleByName(t, win, "dp.start.popup") {
		t.Fatalf("Down did not open datepicker popup")
	}
	if info, _ := dp.A11y(); info.Flags&wenyi.A11yFlagExpanded == 0 {
		t.Errorf("datepicker Expanded flag not set while popup open")
	}
	popup := elementByDebugName(t, win, "dp.start.popup")
	pr := layoutOf(t, popup)
	dr := layoutOf(t, dp)
	if pr.Y < dr.Y+dr.H || pr.X < 0 || pr.X+pr.W > 760 || pr.Y < 0 || pr.Y+pr.H > 640 {
		t.Errorf("datepicker popup %+v not anchored inside viewport below %+v", pr, dr)
	}
	if !hasDebugName(t, win, "dp.start.calendar") {
		t.Errorf("datepicker popup missing calendar")
	}
	injectCalendarKey(t, win, 27, 0) // Escape
	commit(t, win)
	if ctrl.Open() || debugVisibleByName(t, win, "dp.start.popup") {
		t.Errorf("Escape did not close datepicker popup")
	}
	if !dp.Focused() {
		t.Errorf("Escape did not restore input focus")
	}

	// Click the calendar icon, pick a date from the popup, verify text/value
	// and focus restoration.
	icon := elementByDebugName(t, win, "dp.start.calendar-icon")
	clickElement(t, win, icon)
	if !ctrl.Open() {
		t.Fatalf("calendar icon click did not open popup")
	}
	// The popup shows February 2024 (value Feb 29); next month -> March 2024.
	clickElement(t, win, elementByDebugName(t, win, "dp.start.calendar.header.next-month"))
	commit(t, win)
	march10 := calendarCellByA11yName(t, win, "dp.start.calendar", "March 10, 2024")
	clickElement(t, win, march10)
	if ctrl.Open() || dp.Text() != "2024-03-10" || !sameTestDate(ctrl.Value(), dateUTC(2024, time.March, 10)) {
		t.Errorf("popup selection open=%v text=%q value=%v", ctrl.Open(), dp.Text(), ctrl.Value())
	}
	if !dp.Focused() {
		t.Errorf("popup selection did not restore input focus")
	}
	if len(changes) == 0 || !sameTestDate(changes[len(changes)-1], dateUTC(2024, time.March, 10)) {
		t.Errorf("popup selection changes = %v, want trailing 2024-03-10", changes)
	}
	if debugVisibleByName(t, win, "dp.start.popup") {
		t.Errorf("popup still visible after selection")
	}

	// Disabled dates inside the popup calendar are not selectable.
	clickElement(t, win, dp)
	if !ctrl.Open() {
		t.Fatalf("click input did not reopen popup")
	}
	disabledInCal := calendarCellByA11yName(t, win, "dp.start.calendar", "March 15, 2024")
	if info, _ := disabledInCal.A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Errorf("disabled date not marked disabled in popup calendar")
	}
	clickElement(t, win, disabledInCal)
	if !ctrl.Open() || dp.Text() != "2024-03-10" {
		t.Errorf("clicking disabled calendar date closed/changed: open=%v text=%q", ctrl.Open(), dp.Text())
	}
	// Escape from a focused calendar header button closes and restores input.
	clickElement(t, win, elementByDebugName(t, win, "dp.start.calendar.header.next-month"))
	commit(t, win)
	injectCalendarKey(t, win, 27, 0)
	commit(t, win)
	if ctrl.Open() || !dp.Focused() {
		t.Errorf("Escape from calendar open=%v focused=%v", ctrl.Open(), dp.Focused())
	}

	// Outside click dismisses the popup.
	if err := dp.Focus(); err != nil {
		t.Fatalf("focus datepicker 2: %v", err)
	}
	commit(t, win)
	injectCalendarKey(t, win, 40, 0)
	commit(t, win)
	if !ctrl.Open() {
		t.Fatalf("popup did not reopen")
	}
	if err := win.InjectPointer(wenyi.PointerMove, 700, 560, 0); err != nil {
		t.Fatalf("outside move: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerDown, 700, 560, 1); err != nil {
		t.Fatalf("outside down: %v", err)
	}
	if err := win.InjectPointer(wenyi.PointerUp, 700, 560, 1); err != nil {
		t.Fatalf("outside up: %v", err)
	}
	commit(t, win)
	if ctrl.Open() || debugVisibleByName(t, win, "dp.start.popup") {
		t.Errorf("outside click did not close datepicker popup")
	}

	// Tab closes the popup and moves focus to the next control.
	if err := dp.Focus(); err != nil {
		t.Fatalf("focus datepicker 3: %v", err)
	}
	commit(t, win)
	injectCalendarKey(t, win, 40, 0)
	commit(t, win)
	if !ctrl.Open() {
		t.Fatalf("popup did not open before Tab")
	}
	injectCalendarKey(t, win, wenyi.KeyTab, 0)
	commit(t, win)
	if ctrl.Open() {
		t.Errorf("Tab did not close datepicker popup")
	}
	clearFocus := elementByDebugName(t, win, "dp.start.clear")
	if !clearFocus.Focused() {
		t.Errorf("Tab from input did not focus the visible clear action")
	}
	injectCalendarKey(t, win, wenyi.KeyTab, 0)
	commit(t, win)
	if !next.Focused() {
		t.Errorf("Tab from clear action did not focus next control")
	}

	// Controller methods: SetValue/SetSelected behaviors, Open/Close.
	ctrl.SetValue(dateUTC(2024, time.April, 2))
	commit(t, win)
	if dp.Text() != "2024-04-02" || !sameTestDate(ctrl.Value(), dateUTC(2024, time.April, 2)) {
		t.Errorf("controller SetValue text=%q value=%v", dp.Text(), ctrl.Value())
	}
	ctrl.SetValue(dateUTC(2023, time.January, 1)) // out of range ignored
	if !sameTestDate(ctrl.Value(), dateUTC(2024, time.April, 2)) {
		t.Errorf("controller accepted out-of-range value: %v", ctrl.Value())
	}
	ctrl.SetValue(time.Time{})
	if dp.Text() != "" || !ctrl.Value().IsZero() {
		t.Errorf("controller clear value text=%q value=%v", dp.Text(), ctrl.Value())
	}
	ctrl.SetOpen(true)
	commit(t, win)
	if !ctrl.Open() {
		t.Fatalf("controller SetOpen(true) failed")
	}
	ctrl.Close()
	commit(t, win)
	if ctrl.Open() || !dp.Focused() {
		t.Errorf("controller Close open=%v focused=%v", ctrl.Open(), dp.Focused())
	}
}

func TestDatePickerStatesCustomFormatCompactAndRegistry(t *testing.T) {
	app := newTestApp(t, 640, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 520)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))

	empty := kit.DatePicker(col, fluent.DatePickerPlaceholder("No date"), fluent.DebugName("dp.empty"))
	invalid := kit.DatePicker(col, fluent.DatePickerValue(dateUTC(2024, 5, 1)), fluent.Invalid(), fluent.DebugName("dp.invalid"))
	_ = invalid
	disabled := kit.DatePicker(col, fluent.DatePickerValue(dateUTC(2024, 5, 1)), fluent.Disabled(), fluent.DebugName("dp.dis"))
	custom := kit.DatePicker(col, fluent.DatePickerValue(dateUTC(2024, 2, 29)),
		fluent.DatePickerFormat("02/01/2006"), fluent.DatePickerLabel("Custom date"),
		fluent.OnDatePickerChange(func(time.Time) {}), fluent.DebugName("dp.custom"))
	commit(t, win)
	if empty.Text() != "" || debugVisibleByName(t, win, "dp.empty.clear") {
		t.Errorf("empty datepicker text=%q clearVisible=%v", empty.Text(), debugVisibleByName(t, win, "dp.empty.clear"))
	}
	if empty.Placeholder() != "No date" {
		t.Errorf("empty placeholder = %q, want No date", empty.Placeholder())
	}
	if got := styleColor(debugNodeByName(t, win, "dp.invalid"), "border_color"); got != p.PaletteRedBorder2 {
		t.Errorf("Invalid() border = %+v, want PaletteRedBorder2", got)
	}
	if !debugVisibleByName(t, win, "dp.invalid.invalid-icon") {
		t.Errorf("Invalid() datepicker missing validation icon")
	}
	if disabled.Enabled() || debugVisibleByName(t, win, "dp.dis.clear") {
		t.Errorf("disabled datepicker enabled=%v clearVisible=%v, want disabled/hidden clear", disabled.Enabled(), debugVisibleByName(t, win, "dp.dis.clear"))
	}
	if info, _ := disabled.A11y(); info.Flags&wenyi.A11yFlagDisabled == 0 {
		t.Errorf("disabled datepicker flags = %#x, want disabled", info.Flags)
	}
	if custom.Text() != "29/02/2024" {
		t.Errorf("custom format text = %q, want 29/02/2024", custom.Text())
	}
	// Clear the custom field and type a valid custom-layout date.
	if err := custom.Focus(); err != nil {
		t.Fatalf("focus custom datepicker: %v", err)
	}
	commit(t, win)
	clickElement(t, win, elementByDebugName(t, win, "dp.custom.clear"))
	if custom.Text() != "" {
		t.Errorf("custom clear text = %q", custom.Text())
	}
	if err := win.InjectText("10/03/2024"); err != nil {
		t.Fatalf("InjectText custom: %v", err)
	}
	commit(t, win)
	if custom.Text() != "10/03/2024" {
		t.Errorf("custom typed text = %q, want 10/03/2024", custom.Text())
	}
	if got := styleColor(debugNodeByName(t, win, "dp.custom"), "border_color"); got != p.CompoundBrandStroke {
		t.Errorf("custom valid border = %+v, want CompoundBrandStroke", got)
	}

	// Compact sizing for DatePicker and its popup calendar.
	compactKit := fluent.New(fluent.WithNamespace("compact"), fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(compactKit); err != nil {
		t.Fatalf("install compact kit: %v", err)
	}
	small := compactKit.DatePicker(col, fluent.SizeSmall, fluent.DebugName("c.dp.small"))
	medium := compactKit.DatePicker(col, fluent.DatePickerToday(dateUTC(2024, 2, 15)), fluent.DebugName("c.dp.medium"))
	compactCal := compactKit.Calendar(col, fluent.CalendarDisplay(2024, 2), fluent.DebugName("c.cal"))
	commit(t, win)
	if r := layoutOf(t, small); r.H != 24 {
		t.Errorf("compact small datepicker height = %v, want 24", r.H)
	}
	if r := layoutOf(t, medium); r.H != 28 {
		t.Errorf("compact medium datepicker height = %v, want 28", r.H)
	}
	if r := layoutOf(t, compactCal); r.W != 240 || r.H != 268 {
		t.Errorf("compact calendar layout = %vx%v, want 240x268", r.W, r.H)
	}
	clickElement(t, win, medium)
	popup := elementByDebugName(t, win, "c.dp.medium.popup")
	if r := layoutOf(t, popup); r.W != 242 || r.H != 270 {
		t.Errorf("compact datepicker popup = %vx%v, want 242x270", r.W, r.H)
	}
	injectCalendarKey(t, win, 27, 0)
	commit(t, win)

	// Registry factory accepts props/pointers and rejects unsupported types.
	reg, err := app.CreateComponent("fluent.datepicker", col, &fluent.DatePickerProps{
		Value: dateUTC(2024, 2, 29), Label: "Registry date", Format: "2006-01-02", DebugName: "reg.dp",
	})
	if err != nil {
		t.Fatalf("CreateComponent datepicker: %v", err)
	}
	commit(t, win)
	if reg.DebugName() != "reg.dp" || reg.Text() != "2024-02-29" {
		t.Errorf("registry datepicker debug=%q text=%q", reg.DebugName(), reg.Text())
	}
	if _, err := app.CreateComponent("fluent.datepicker", col, fluent.ButtonProps{}); err == nil {
		t.Errorf("fluent.datepicker accepted unsupported options type")
	}
	if _, err := app.CreateComponent("fluent.calendar", col, fluent.ButtonProps{}); err == nil {
		t.Errorf("fluent.calendar accepted unsupported options type")
	}
}
