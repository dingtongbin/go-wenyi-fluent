// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"time"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// CalendarProps configures k.Calendar and the registered
// "<namespace>.calendar" factory. Dates are date-only values: time-of-day and
// location are ignored and normalized to UTC midnight.
type CalendarProps struct {
	Value            time.Time
	Today            time.Time
	DisplayYear      int
	DisplayMonth     int
	Min              time.Time
	Max              time.Time
	DisabledDates    []time.Time
	DisabledWeekdays []time.Weekday
	FirstDayOfWeek   time.Weekday
	WeekdayLabels    []string
	MonthLabels      []string
	DateFormat       func(time.Time) string
	RangeStart       time.Time
	RangeEnd         time.Time
	RangeMode        bool
	Width            float32
	MinWidth         float32
	Grow             bool
	Label            string
	OnSelect         func(time.Time)
	OnRangeChange    func(start, end time.Time)
	OnDisplayChange  func(year, month int)
	OnReady          func(*CalendarController)
	DebugName        string
}

// CalendarOption configures k.Calendar.
type CalendarOption interface{ applyCalendar(*CalendarProps) }

// CalendarController exposes programmatic control over a Calendar.
type CalendarController struct {
	selectedFn func() time.Time
	setSelFn   func(time.Time)
	displayFn  func() (int, int)
	setDispFn  func(int, int)
	todayFn    func() time.Time
	rangeFn    func() (time.Time, time.Time)
	countFn    func() int
}

// Selected returns the selected date, or the zero time when none is selected.
func (c *CalendarController) Selected() time.Time {
	if c == nil || c.selectedFn == nil {
		return time.Time{}
	}
	return c.selectedFn()
}

// SetSelected selects a date when allowed by the min/max/disabled rules.
func (c *CalendarController) SetSelected(date time.Time) {
	if c != nil && c.setSelFn != nil {
		c.setSelFn(date)
	}
}

// Display returns the displayed year and month (1-12).
func (c *CalendarController) Display() (int, int) {
	if c == nil || c.displayFn == nil {
		return 0, 0
	}
	return c.displayFn()
}

// SetDisplay changes the displayed month and year.
func (c *CalendarController) SetDisplay(year, month int) {
	if c != nil && c.setDispFn != nil {
		c.setDispFn(year, month)
	}
}

// NextMonth advances the displayed month.
func (c *CalendarController) NextMonth() {
	if c != nil && c.setDispFn != nil && c.displayFn != nil {
		y, m := c.displayFn()
		c.setDispFn(addMonths(y, m, 1))
	}
}

// PrevMonth moves the displayed month back.
func (c *CalendarController) PrevMonth() {
	if c != nil && c.setDispFn != nil && c.displayFn != nil {
		y, m := c.displayFn()
		c.setDispFn(addMonths(y, m, -1))
	}
}

// NextYear advances the displayed year.
func (c *CalendarController) NextYear() {
	if c != nil && c.setDispFn != nil && c.displayFn != nil {
		y, m := c.displayFn()
		c.setDispFn(y+1, m)
	}
}

// PrevYear moves the displayed year back.
func (c *CalendarController) PrevYear() {
	if c != nil && c.setDispFn != nil && c.displayFn != nil {
		y, m := c.displayFn()
		c.setDispFn(y-1, m)
	}
}

// Today returns the effective today date.
func (c *CalendarController) Today() time.Time {
	if c == nil || c.todayFn == nil {
		return time.Time{}
	}
	return c.todayFn()
}

// Range returns the configured range start and end dates.
func (c *CalendarController) Range() (time.Time, time.Time) {
	if c == nil || c.rangeFn == nil {
		return time.Time{}, time.Time{}
	}
	return c.rangeFn()
}

// Count returns the number of configured disabled dates.
func (c *CalendarController) Count() int {
	if c == nil || c.countFn == nil {
		return 0
	}
	return c.countFn()
}

type calendarValueOption time.Time

func (o calendarValueOption) applyCalendar(p *CalendarProps) { p.Value = time.Time(o) }

// CalendarValue sets the selected date.
func CalendarValue(date time.Time) calendarValueOption { return calendarValueOption(date) }

type calendarTodayOption time.Time

func (o calendarTodayOption) applyCalendar(p *CalendarProps) { p.Today = time.Time(o) }

// CalendarToday overrides the today date used for today highlighting (default
// time.Now date).
func CalendarToday(date time.Time) calendarTodayOption { return calendarTodayOption(date) }

type calendarDisplayOption struct{ year, month int }

func (o calendarDisplayOption) applyCalendar(p *CalendarProps) {
	p.DisplayYear = o.year
	p.DisplayMonth = o.month
}

// CalendarDisplay sets the initially displayed year and month (1-12).
func CalendarDisplay(year, month int) calendarDisplayOption {
	return calendarDisplayOption{year: year, month: month}
}

type calendarMinOption time.Time

func (o calendarMinOption) applyCalendar(p *CalendarProps) { p.Min = time.Time(o) }

// CalendarMin sets the inclusive minimum selectable date.
func CalendarMin(date time.Time) calendarMinOption { return calendarMinOption(date) }

type calendarMaxOption time.Time

func (o calendarMaxOption) applyCalendar(p *CalendarProps) { p.Max = time.Time(o) }

// CalendarMax sets the inclusive maximum selectable date.
func CalendarMax(date time.Time) calendarMaxOption { return calendarMaxOption(date) }

type calendarDisabledDatesOption []time.Time

func (o calendarDisabledDatesOption) applyCalendar(p *CalendarProps) {
	p.DisabledDates = append([]time.Time(nil), []time.Time(o)...)
}

// CalendarDisabledDates disables specific dates.
func CalendarDisabledDates(dates ...time.Time) calendarDisabledDatesOption {
	return calendarDisabledDatesOption(append([]time.Time(nil), dates...))
}

type calendarDisabledWeekdaysOption []time.Weekday

func (o calendarDisabledWeekdaysOption) applyCalendar(p *CalendarProps) {
	p.DisabledWeekdays = append([]time.Weekday(nil), []time.Weekday(o)...)
}

// CalendarDisabledWeekdays disables every occurrence of the given weekdays.
func CalendarDisabledWeekdays(days ...time.Weekday) calendarDisabledWeekdaysOption {
	return calendarDisabledWeekdaysOption(append([]time.Weekday(nil), days...))
}

type calendarFirstDayOption time.Weekday

func (o calendarFirstDayOption) applyCalendar(p *CalendarProps) { p.FirstDayOfWeek = time.Weekday(o) }

// CalendarFirstDayOfWeek sets the first weekday column (default Sunday).
func CalendarFirstDayOfWeek(day time.Weekday) calendarFirstDayOption {
	return calendarFirstDayOption(day)
}

type calendarWeekdayLabelsOption []string

func (o calendarWeekdayLabelsOption) applyCalendar(p *CalendarProps) {
	p.WeekdayLabels = append([]string(nil), []string(o)...)
}

// CalendarWeekdayLabels overrides the seven weekday column labels indexed by
// time.Weekday (Sunday first).
func CalendarWeekdayLabels(labels ...string) calendarWeekdayLabelsOption {
	return calendarWeekdayLabelsOption(append([]string(nil), labels...))
}

type calendarMonthLabelsOption []string

func (o calendarMonthLabelsOption) applyCalendar(p *CalendarProps) {
	p.MonthLabels = append([]string(nil), []string(o)...)
}

// CalendarMonthLabels overrides the twelve month labels indexed January first.
func CalendarMonthLabels(labels ...string) calendarMonthLabelsOption {
	return calendarMonthLabelsOption(append([]string(nil), labels...))
}

type calendarDateFormatOption struct{ fn func(time.Time) string }

func (o calendarDateFormatOption) applyCalendar(p *CalendarProps) { p.DateFormat = o.fn }

// CalendarDateFormat overrides the accessible date label formatter.
func CalendarDateFormat(fn func(time.Time) string) calendarDateFormatOption {
	return calendarDateFormatOption{fn: fn}
}

type calendarRangeStartOption time.Time

func (o calendarRangeStartOption) applyCalendar(p *CalendarProps) { p.RangeStart = time.Time(o) }

// CalendarRangeStart sets the initial range start date for range highlighting.
func CalendarRangeStart(date time.Time) calendarRangeStartOption {
	return calendarRangeStartOption(date)
}

type calendarRangeEndOption time.Time

func (o calendarRangeEndOption) applyCalendar(p *CalendarProps) { p.RangeEnd = time.Time(o) }

// CalendarRangeEnd sets the initial range end date for range highlighting.
func CalendarRangeEnd(date time.Time) calendarRangeEndOption { return calendarRangeEndOption(date) }

type calendarRangeModeOption bool

func (o calendarRangeModeOption) applyCalendar(p *CalendarProps) { p.RangeMode = bool(o) }

// CalendarRangeMode makes activation pick a start then end date.
func CalendarRangeMode(v bool) calendarRangeModeOption { return calendarRangeModeOption(v) }

type calendarSelectOption struct{ fn func(time.Time) }

func (o calendarSelectOption) applyCalendar(p *CalendarProps) { p.OnSelect = o.fn }

// OnCalendarSelect registers a callback for single-date selection.
func OnCalendarSelect(fn func(time.Time)) calendarSelectOption { return calendarSelectOption{fn: fn} }

type calendarRangeChangeOption struct{ fn func(time.Time, time.Time) }

func (o calendarRangeChangeOption) applyCalendar(p *CalendarProps) { p.OnRangeChange = o.fn }

// OnCalendarRangeChange registers a callback for range selection changes.
func OnCalendarRangeChange(fn func(start, end time.Time)) calendarRangeChangeOption {
	return calendarRangeChangeOption{fn: fn}
}

type calendarDisplayChangeOption struct{ fn func(int, int) }

func (o calendarDisplayChangeOption) applyCalendar(p *CalendarProps) { p.OnDisplayChange = o.fn }

// OnCalendarDisplayChange registers a callback when the displayed month/year
// changes.
func OnCalendarDisplayChange(fn func(year, month int)) calendarDisplayChangeOption {
	return calendarDisplayChangeOption{fn: fn}
}

type calendarControlOption struct{ fn func(*CalendarController) }

func (o calendarControlOption) applyCalendar(p *CalendarProps) { p.OnReady = o.fn }

// CalendarControl receives a controller for programmatic selection/display
// control.
func CalendarControl(fn func(*CalendarController)) calendarControlOption {
	return calendarControlOption{fn: fn}
}

type calendarLabelOption string

func (o calendarLabelOption) applyCalendar(p *CalendarProps) { p.Label = string(o) }

// CalendarLabel sets the accessible group name ("Calendar").
func CalendarLabel(label string) calendarLabelOption { return calendarLabelOption(label) }

func (o widthOption) applyCalendar(p *CalendarProps)    { p.Width = float32(o) }
func (o minWidthOption) applyCalendar(p *CalendarProps) { p.MinWidth = float32(o) }
func (o growOption) applyCalendar(p *CalendarProps)     { p.Grow = bool(o) }

var (
	_ CalendarOption = CalendarValue(time.Time{})
	_ CalendarOption = CalendarToday(time.Time{})
	_ CalendarOption = CalendarDisplay(2024, 1)
	_ CalendarOption = CalendarMin(time.Time{})
	_ CalendarOption = CalendarMax(time.Time{})
	_ CalendarOption = CalendarDisabledDates()
	_ CalendarOption = CalendarDisabledWeekdays()
	_ CalendarOption = CalendarFirstDayOfWeek(time.Sunday)
	_ CalendarOption = CalendarWeekdayLabels()
	_ CalendarOption = CalendarMonthLabels()
	_ CalendarOption = CalendarDateFormat(nil)
	_ CalendarOption = CalendarRangeStart(time.Time{})
	_ CalendarOption = CalendarRangeEnd(time.Time{})
	_ CalendarOption = CalendarRangeMode(false)
	_ CalendarOption = OnCalendarSelect(nil)
	_ CalendarOption = OnCalendarRangeChange(nil)
	_ CalendarOption = OnCalendarDisplayChange(nil)
	_ CalendarOption = CalendarControl(nil)
	_ CalendarOption = CalendarLabel("")
	_ CalendarOption = Width(0)
	_ CalendarOption = MinWidth(0)
	_ CalendarOption = Grow()
	_ CalendarOption = debugNameOption("")
)

const calendarModifierShift uint64 = 1

var defaultCalendarWeekdays = [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
var defaultCalendarMonths = [12]string{
	"January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December",
}

func normalizeCalendarDate(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func sameCalendarDate(a, b time.Time) bool {
	return !a.IsZero() && !b.IsZero() &&
		a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

func calendarDateKey(t time.Time) int {
	return t.Year()*10000 + int(t.Month())*100 + t.Day()
}

func calendarDaysInMonth(year int, month int) int {
	return time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func addMonths(year, month, delta int) (int, int) {
	total := year*12 + (month - 1) + delta
	y := total / 12
	m := total % 12
	if m < 0 {
		m += 12
		y--
	}
	return y, m + 1
}

type calendarMetrics struct {
	cell       float32
	header     float32
	weekday    float32
	pad        float32
	width      float32
	height     float32
	buttonSize Size
}

func calendarLayoutMetrics(k *Kit) calendarMetrics {
	compact := k != nil && k.Density() == CompactDensity
	cell := float32(36)
	header := float32(32)
	weekday := float32(24)
	if compact {
		cell = 32
		header = 28
	}
	pad := float32(8)
	width := 7*cell + 2*pad
	height := 2*pad + header + 4 + weekday + 4 + 6*cell
	return calendarMetrics{
		cell:       cell,
		header:     header,
		weekday:    weekday,
		pad:        pad,
		width:      width,
		height:     height,
		buttonSize: SizeMedium,
	}
}

type calendarCellState struct {
	el       *wenyi.Element
	date     time.Time
	outside  bool
	disabled bool
	selected bool
	inRange  bool
	today    bool
	focused  bool
	hover    bool
	pressed  bool
}

// Calendar builds a Fluent month calendar with a fixed six-week grid of day
// buttons (including adjacent-month dates), today/selected/range/disabled
// states, month/year header navigation, roving-focus keyboard grid navigation
// and localization hooks for weekdays, months and date labels.
func (k *Kit) Calendar(parent *wenyi.Element, opts ...CalendarOption) *wenyi.Element {
	props := CalendarProps{Label: "Calendar"}
	for _, opt := range opts {
		if opt != nil {
			opt.applyCalendar(&props)
		}
	}
	return k.buildCalendar(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildCalendar(parent *wenyi.Element, props CalendarProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "calendar", props.DebugName)
	metrics := calendarLayoutMetrics(k)
	label := props.Label
	if label == "" {
		label = "Calendar"
	}
	weekdayLabels := defaultCalendarWeekdays
	if len(props.WeekdayLabels) > 0 {
		for i := 0; i < 7 && i < len(props.WeekdayLabels); i++ {
			weekdayLabels[i] = props.WeekdayLabels[i]
		}
	}
	monthLabels := defaultCalendarMonths
	if len(props.MonthLabels) > 0 {
		for i := 0; i < 12 && i < len(props.MonthLabels); i++ {
			monthLabels[i] = props.MonthLabels[i]
		}
	}
	dateFormat := props.DateFormat
	if dateFormat == nil {
		dateFormat = func(d time.Time) string {
			if d.IsZero() {
				return ""
			}
			return monthLabels[int(d.Month())-1] + " " + itoa(d.Day()) + ", " + itoa(d.Year())
		}
	}
	firstDay := props.FirstDayOfWeek
	if firstDay < time.Sunday || firstDay > time.Saturday {
		firstDay = time.Sunday
	}
	today := normalizeCalendarDate(props.Today)
	if today.IsZero() {
		today = normalizeCalendarDate(time.Now())
	}
	minDate := normalizeCalendarDate(props.Min)
	maxDate := normalizeCalendarDate(props.Max)
	disabledDates := make(map[int]bool, len(props.DisabledDates))
	for _, d := range props.DisabledDates {
		if nd := normalizeCalendarDate(d); !nd.IsZero() {
			disabledDates[calendarDateKey(nd)] = true
		}
	}
	disabledWeekdays := make(map[time.Weekday]bool, len(props.DisabledWeekdays))
	for _, d := range props.DisabledWeekdays {
		disabledWeekdays[d] = true
	}
	dateAllowed := func(date time.Time) bool {
		if date.IsZero() {
			return false
		}
		if !minDate.IsZero() && date.Before(minDate) {
			return false
		}
		if !maxDate.IsZero() && date.After(maxDate) {
			return false
		}
		if disabledDates[calendarDateKey(date)] {
			return false
		}
		if disabledWeekdays[date.Weekday()] {
			return false
		}
		return true
	}

	selected := normalizeCalendarDate(props.Value)
	rangeStart := normalizeCalendarDate(props.RangeStart)
	rangeEnd := normalizeCalendarDate(props.RangeEnd)
	rangeMode := props.RangeMode
	displayYear := props.DisplayYear
	displayMonth := props.DisplayMonth
	if displayMonth < 1 || displayMonth > 12 || displayYear < 1 || displayYear > 9999 {
		switch {
		case !selected.IsZero():
			displayYear, displayMonth = selected.Year(), int(selected.Month())
		case !today.IsZero():
			displayYear, displayMonth = today.Year(), int(today.Month())
		default:
			displayYear, displayMonth = 2024, 1
		}
	}
	if displayYear < 1 {
		displayYear = 1
	}
	if displayYear > 9999 {
		displayYear = 9999
	}

	rootStyle := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		Width(metrics.width).
		Height(metrics.height).
		Padding(metrics.pad).
		FlexShrink(0)
	if props.Width > 0 {
		rootStyle = rootStyle.Width(props.Width)
	}
	if props.MinWidth > 0 {
		rootStyle = rootStyle.MinWidth(props.MinWidth)
	}
	if props.Grow {
		rootStyle = rootStyle.FlexGrow(1).FlexShrink(1)
	}
	root := wenyi.NewColumn(parent, rootStyle)
	setElementDebugName(root, debugRoot)
	_ = root.SetA11y(wenyi.A11yRoleGroup, label, "")

	header := wenyi.NewRow(root, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Height(metrics.header).
		WidthPercent(100).
		FlexShrink(0))
	setElementDebugName(header, debugChildName(debugRoot, "header"))
	var headerLabel *wenyi.Element
	var navigate func(deltaMonths int)
	prevYear := k.Button(header, "«", ButtonSubtle, SizeSmall,
		Width(metrics.header), Height(metrics.header),
		DebugName(debugChildName(debugRoot, "header.prev-year")))
	prevMonth := k.IconButton(header, IconChevronLeft, ButtonSubtle, metrics.buttonSize,
		Width(metrics.header), Height(metrics.header),
		DebugName(debugChildName(debugRoot, "header.prev-month")))
	headerLabel = wenyi.NewText(header, "", wenyi.NewStyle().
		Display(wenyi.DisplayBlock).FlexGrow(1).FlexShrink(1),
		roleStyle(Body1Strong, p.Foreground1, fonts))
	setElementDebugName(headerLabel, debugChildName(debugRoot, "header.label"))
	nextMonth := k.IconButton(header, IconChevronRight, ButtonSubtle, metrics.buttonSize,
		Width(metrics.header), Height(metrics.header),
		DebugName(debugChildName(debugRoot, "header.next-month")))
	nextYear := k.Button(header, "»", ButtonSubtle, SizeSmall,
		Width(metrics.header), Height(metrics.header),
		DebugName(debugChildName(debugRoot, "header.next-year")))
	_ = prevYear.SetA11y(wenyi.A11yRoleButton, "Previous year", "")
	_ = prevMonth.SetA11y(wenyi.A11yRoleButton, "Previous month", "")
	_ = nextMonth.SetA11y(wenyi.A11yRoleButton, "Next month", "")
	_ = nextYear.SetA11y(wenyi.A11yRoleButton, "Next year", "")
	_ = headerLabel.SetA11y(wenyi.A11yRoleLabel, "", "")

	weekdayRow := wenyi.NewRow(root, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Height(metrics.weekday).
		MarginTRBL(4, 0, 4, 0).
		WidthPercent(100).
		FlexShrink(0))
	setElementDebugName(weekdayRow, debugChildName(debugRoot, "weekdays"))
	for i := 0; i < 7; i++ {
		wd := time.Weekday((int(firstDay) + i) % 7)
		wl := wenyi.NewText(weekdayRow, weekdayLabels[int(wd)],
			wenyi.NewStyle().Display(wenyi.DisplayBlock).Width(metrics.cell).FlexShrink(0),
			roleStyle(Caption1, p.Foreground2, fonts).Align(wenyi.TextAlignCenter))
		setElementDebugName(wl, debugChildName(debugRoot, "weekday["+itoa(i)+"]"))
		_ = wl.SetA11y(wenyi.A11yRoleLabel, weekdayLabels[int(wd)], "")
	}

	grid := wenyi.NewColumn(root, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).
		FlexShrink(0))
	setElementDebugName(grid, debugChildName(debugRoot, "grid"))
	_ = grid.SetA11y(wenyi.A11yRoleList, label, "")

	cellRole := Body1
	cellSelectedRole := Body1Strong
	hoverBg := p.SubtleBackgroundHover
	pressedBg := p.SubtleBackgroundPressed
	clearBg := clearFill

	var applyCalendarCell func(*calendarCellState)
	var activateCalendarDate func(time.Time)
	var updateCells func()
	var focusDate time.Time
	cells := make([]calendarCellState, 0, 42)
	for week := 0; week < 6; week++ {
		row := wenyi.NewRow(grid, wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			Height(metrics.cell).
			WidthPercent(100).
			FlexShrink(0))
		setElementDebugName(row, debugChildName(debugRoot, "week["+itoa(week)+"]"))
		for day := 0; day < 7; day++ {
			idx := week*7 + day
			cellBase := wenyi.NewStyle().
				Display(wenyi.DisplayRow).
				AlignItems(wenyi.AlignCenter).
				JustifyContent(wenyi.JustifyCenter).
				Gap(0).
				Width(metrics.cell).
				Height(metrics.cell).
				Padding(0).
				Background(clearBg).
				BorderWidth(1).
				BorderColor(clearStroke).
				Radius(4).
				FlexShrink(0)
			ts := roleStyle(cellRole, p.Foreground1, fonts)
			btn := wenyi.NewButton(row, "", cellBase, ts)
			cellDebug := debugChildName(debugRoot, "day["+itoa(idx)+"]")
			setElementDebugName(btn, cellDebug)
			_ = btn.SetTextStyle(ts)
			attachWinUIFocusRing(btn, p.StrokeFocus2, p.StrokeFocus1, 4, -1, -1, cellDebug)
			cellIndex := len(cells)
			cells = append(cells, calendarCellState{el: btn})
			_, _ = btn.OnHoverChange(func(v bool) {
				cells[cellIndex].hover = v
				applyCalendarCell(&cells[cellIndex])
			})
			_, _ = btn.OnPressedChange(func(v bool) {
				cells[cellIndex].pressed = v
				applyCalendarCell(&cells[cellIndex])
			})
			_, _ = btn.OnActivate(func(wenyi.Event) {
				if cells[cellIndex].disabled || cells[cellIndex].date.IsZero() {
					return
				}
				activateCalendarDate(cells[cellIndex].date)
			})
			_, _ = btn.OnFocusChange(func(focused bool) {
				if !focused {
					return
				}
				date := cells[cellIndex].date
				if date.IsZero() || sameCalendarDate(date, focusDate) {
					return
				}
				focusDate = date
				if updateCells != nil {
					updateCells()
				}
			})
		}
	}

	focusDate = selected
	if focusDate.IsZero() || !dateAllowed(focusDate) {
		if !today.IsZero() && dateAllowed(today) && today.Year() == displayYear && int(today.Month()) == displayMonth {
			focusDate = today
		} else {
			focusDate = time.Time{}
			for d := 1; d <= calendarDaysInMonth(displayYear, displayMonth); d++ {
				candidate := time.Date(displayYear, time.Month(displayMonth), d, 0, 0, 0, 0, time.UTC)
				if dateAllowed(candidate) {
					focusDate = candidate
					break
				}
			}
		}
	}
	if !focusDate.IsZero() && (focusDate.Year() != displayYear || int(focusDate.Month()) != displayMonth) {
		if selected.IsZero() || selected.Year() != displayYear || int(selected.Month()) != displayMonth {
			if !today.IsZero() && today.Year() == displayYear && int(today.Month()) == displayMonth && dateAllowed(today) {
				focusDate = today
			} else {
				focusDate = time.Time{}
				for d := 1; d <= calendarDaysInMonth(displayYear, displayMonth); d++ {
					candidate := time.Date(displayYear, time.Month(displayMonth), d, 0, 0, 0, 0, time.UTC)
					if dateAllowed(candidate) {
						focusDate = candidate
						break
					}
				}
			}
		}
	}

	applyCalendarCell = func(cell *calendarCellState) {
		if cell == nil || cell.el == nil || !cell.el.Valid() {
			return
		}
		date := cell.date
		disabled := date.IsZero() || !dateAllowed(date)
		selectedCell := !date.IsZero() && sameCalendarDate(date, selected)
		rangeStartCell := !date.IsZero() && sameCalendarDate(date, rangeStart)
		rangeEndCell := !date.IsZero() && sameCalendarDate(date, rangeEnd)
		endpoint := selectedCell || rangeStartCell || rangeEndCell
		inRange := false
		if !rangeStart.IsZero() && !rangeEnd.IsZero() && !date.IsZero() {
			start, end := rangeStart, rangeEnd
			if end.Before(start) {
				start, end = end, start
			}
			if date.After(start) && date.Before(end) {
				inRange = true
			}
		}
		todayCell := !date.IsZero() && sameCalendarDate(date, today)
		cell.disabled = disabled
		cell.selected = endpoint
		cell.inRange = inRange
		cell.today = todayCell
		cell.outside = date.IsZero() || date.Year() != displayYear || int(date.Month()) != displayMonth
		cell.focused = !date.IsZero() && sameCalendarDate(date, focusDate)

		restBg, restFg, restBorder := clearBg, p.Foreground1, clearStroke
		hoverCellBg, pressedCellBg := hoverBg, pressedBg
		role := cellRole
		switch {
		case disabled:
			restFg = p.ForegroundDisabled
			hoverCellBg, pressedCellBg = clearBg, clearBg
		case endpoint:
			restBg, restFg = p.BrandBackground, p.ForegroundOnBrand
			hoverCellBg, pressedCellBg = p.BrandBackgroundHover, p.BrandBackgroundPressed
			role = cellSelectedRole
		case inRange:
			restBg, restFg = p.BrandBackground2, p.BrandForeground2
			hoverCellBg, pressedCellBg = p.BrandBackground2Hover, p.BrandBackground2Pressed
		case todayCell:
			restFg, restBorder = p.BrandForeground1, p.BrandStroke1
			role = cellSelectedRole
		case cell.outside:
			restFg = p.Foreground3
		}
		if !disabled && cell.hover {
			restBg = hoverCellBg
		}
		if !disabled && cell.pressed {
			restBg = pressedCellBg
		}
		base := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			Width(metrics.cell).
			Height(metrics.cell).
			Padding(0).
			Background(restBg).
			BorderWidth(1).
			BorderColor(restBorder).
			Radius(4).
			FlexShrink(0)
		if !disabled {
			base = base.Cursor(wenyi.CursorHand)
		}
		_ = cell.el.SetStyle(base)
		_ = cell.el.SetHoverStyle(base.Background(hoverCellBg).BorderColor(restBorder))
		_ = cell.el.SetPressedStyle(base.Background(pressedCellBg).BorderColor(restBorder))
		_ = cell.el.SetStateStyle(wenyi.StateFocus, base.BorderColor(p.StrokeFocus2))
		_ = cell.el.SetDisabledStyle(base.Background(clearBg).BorderColor(clearStroke))
		if date.IsZero() {
			_ = cell.el.SetLabel("")
		} else {
			_ = cell.el.SetLabel(itoa(date.Day()))
		}
		_ = cell.el.SetTextStyle(roleStyle(role, restFg, fonts))
		_ = cell.el.SetEnabled(!disabled)
		_ = cell.el.SetFocusable(cell.focused && !disabled)
		_ = cell.el.SetA11y(wenyi.A11yRoleListItem, dateFormat(date), "")
		flags := uint32(0)
		if endpoint {
			flags |= wenyi.A11yFlagSelected
		}
		if disabled {
			flags |= wenyi.A11yFlagDisabled
		}
		setButtonA11yFlags(cell.el, flags, wenyi.A11yFlagSelected|wenyi.A11yFlagDisabled)
	}

	updateCells = func() {
		if headerLabel != nil {
			_ = headerLabel.SetText(monthLabels[displayMonth-1] + " " + itoa(displayYear))
			_ = headerLabel.SetA11y(wenyi.A11yRoleLabel, monthLabels[displayMonth-1]+" "+itoa(displayYear), "")
		}
		// The fixed grid starts at the firstDay column before the 1st.
		first := time.Date(displayYear, time.Month(displayMonth), 1, 0, 0, 0, 0, time.UTC)
		offset := (int(first.Weekday()) - int(firstDay) + 7) % 7
		gridStart := first.AddDate(0, 0, -offset)
		for i := range cells {
			cells[i].date = gridStart.AddDate(0, 0, i)
		}
		for i := range cells {
			applyCalendarCell(&cells[i])
		}
	}
	var updateDisplay func(year, month int, notify bool)
	updateDisplay = func(year, month int, notify bool) {
		if year < 1 {
			year = 1
		}
		if year > 9999 {
			year = 9999
		}
		if month < 1 {
			month = 1
		}
		if month > 12 {
			month = 12
		}
		changed := year != displayYear || month != displayMonth
		displayYear, displayMonth = year, month
		if focusDate.IsZero() || focusDate.Year() != displayYear || int(focusDate.Month()) != displayMonth || !dateAllowed(focusDate) {
			focusDate = time.Time{}
			if !selected.IsZero() && selected.Year() == displayYear && int(selected.Month()) == displayMonth && dateAllowed(selected) {
				focusDate = selected
			} else if !today.IsZero() && today.Year() == displayYear && int(today.Month()) == displayMonth && dateAllowed(today) {
				focusDate = today
			} else {
				for d := 1; d <= calendarDaysInMonth(displayYear, displayMonth); d++ {
					candidate := time.Date(displayYear, time.Month(displayMonth), d, 0, 0, 0, 0, time.UTC)
					if dateAllowed(candidate) {
						focusDate = candidate
						break
					}
				}
			}
		}
		updateCells()
		if changed && notify && props.OnDisplayChange != nil {
			props.OnDisplayChange(displayYear, displayMonth)
		}
	}
	navigate = func(deltaMonths int) {
		y, m := addMonths(displayYear, displayMonth, deltaMonths)
		updateDisplay(y, m, true)
	}
	_, _ = prevYear.OnActivate(func(wenyi.Event) { navigate(-12) })
	_, _ = prevMonth.OnActivate(func(wenyi.Event) { navigate(-1) })
	_, _ = nextMonth.OnActivate(func(wenyi.Event) { navigate(1) })
	_, _ = nextYear.OnActivate(func(wenyi.Event) { navigate(12) })

	focusCellForDate := func(date time.Time) *wenyi.Element {
		if date.IsZero() {
			return nil
		}
		for i := range cells {
			if sameCalendarDate(cells[i].date, date) {
				return cells[i].el
			}
		}
		return nil
	}
	moveFocus := func(date time.Time) {
		date = normalizeCalendarDate(date)
		if date.IsZero() {
			return
		}
		if !dateAllowed(date) {
			return
		}
		if date.Year() != displayYear || int(date.Month()) != displayMonth {
			updateDisplay(date.Year(), int(date.Month()), true)
		}
		focusDate = date
		updateCells()
		if el := focusCellForDate(date); el != nil && el.Valid() {
			_ = el.Focus()
		}
	}
	stepFocus := func(days int) {
		base := focusDate
		if base.IsZero() {
			if !selected.IsZero() {
				base = selected
			} else if !today.IsZero() {
				base = today
			} else {
				base = time.Date(displayYear, time.Month(displayMonth), 1, 0, 0, 0, 0, time.UTC)
			}
		}
		next := base.AddDate(0, 0, days)
		for tries := 0; tries < 400 && !dateAllowed(next); tries++ {
			next = next.AddDate(0, 0, days)
		}
		if dateAllowed(next) {
			moveFocus(next)
		}
	}

	activateCalendarDate = func(date time.Time) {
		date = normalizeCalendarDate(date)
		if date.IsZero() || !dateAllowed(date) {
			return
		}
		if date.Year() != displayYear || int(date.Month()) != displayMonth {
			updateDisplay(date.Year(), int(date.Month()), true)
		}
		focusDate = date
		if rangeMode {
			if rangeStart.IsZero() || (!rangeStart.IsZero() && !rangeEnd.IsZero()) {
				rangeStart, rangeEnd = date, time.Time{}
			} else if date.Before(rangeStart) {
				rangeEnd = rangeStart
				rangeStart = date
			} else {
				rangeEnd = date
			}
			updateCells()
			if el := focusCellForDate(date); el != nil && el.Valid() {
				_ = el.Focus()
			}
			if props.OnRangeChange != nil {
				props.OnRangeChange(rangeStart, rangeEnd)
			}
		} else {
			changed := !sameCalendarDate(selected, date)
			selected = date
			updateCells()
			if el := focusCellForDate(date); el != nil && el.Valid() {
				_ = el.Focus()
			}
			if changed && props.OnSelect != nil {
				props.OnSelect(date)
			}
		}
	}

	_, _ = root.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
		if isCapturePhase(ev) {
			return
		}
		switch ev.Key {
		case 37: // Left
			stepFocus(-1)
		case 39: // Right
			stepFocus(1)
		case 38: // Up
			stepFocus(-7)
		case 40: // Down
			stepFocus(7)
		case 36: // Home
			if !focusDate.IsZero() {
				offset := (int(focusDate.Weekday()) - int(firstDay) + 7) % 7
				stepFocus(-offset)
			}
		case 35: // End
			if !focusDate.IsZero() {
				offset := (int(focusDate.Weekday()) - int(firstDay) + 7) % 7
				stepFocus(6 - offset)
			}
		case 33: // PageUp
			if !focusDate.IsZero() {
				delta := -1
				if ev.Modifiers&calendarModifierShift != 0 {
					delta = -12
				}
				y, m := addMonths(focusDate.Year(), int(focusDate.Month()), delta)
				day := focusDate.Day()
				if max := calendarDaysInMonth(y, m); day > max {
					day = max
				}
				moveFocus(time.Date(y, time.Month(m), day, 0, 0, 0, 0, time.UTC))
			}
		case 34: // PageDown
			if !focusDate.IsZero() {
				delta := 1
				if ev.Modifiers&calendarModifierShift != 0 {
					delta = 12
				}
				y, m := addMonths(focusDate.Year(), int(focusDate.Month()), delta)
				day := focusDate.Day()
				if max := calendarDaysInMonth(y, m); day > max {
					day = max
				}
				moveFocus(time.Date(y, time.Month(m), day, 0, 0, 0, 0, time.UTC))
			}
		}
	})
	updateCells()

	if props.OnReady != nil {
		props.OnReady(&CalendarController{
			selectedFn: func() time.Time { return selected },
			setSelFn: func(date time.Time) {
				date = normalizeCalendarDate(date)
				if date.IsZero() {
					return
				}
				if !dateAllowed(date) {
					return
				}
				if sameCalendarDate(selected, date) {
					return
				}
				selected = date
				if date.Year() != displayYear || int(date.Month()) != displayMonth {
					updateDisplay(date.Year(), int(date.Month()), true)
				}
				focusDate = date
				updateCells()
				if props.OnSelect != nil {
					props.OnSelect(date)
				}
			},
			displayFn: func() (int, int) { return displayYear, displayMonth },
			setDispFn: func(year, month int) { updateDisplay(year, month, true) },
			todayFn:   func() time.Time { return today },
			rangeFn:   func() (time.Time, time.Time) { return rangeStart, rangeEnd },
			countFn:   func() int { return len(disabledDates) },
		})
	}
	return root
}
