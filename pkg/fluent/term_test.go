// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"strings"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

const termTypeID uint32 = 27

func TestTermCreationTypeAndDebugNames(t *testing.T) {
	app := newTestApp(t, 800, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("install: %v", err)
	}
	win := newTestWindow(t, app, 800, 600)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8))

	term := kit.Term(col,
		fluent.TermCols(20), fluent.TermRows(4),
		fluent.Width(160), fluent.Height(64))
	if term == nil || term.Err() != nil {
		t.Fatalf("Kit.Term: %v", term.Err())
	}
	if !term.Valid() || term.TypeID() != termTypeID {
		t.Fatalf("term valid=%v type=%d, want true/%d", term.Valid(), term.TypeID(), termTypeID)
	}
	info, err := term.Info()
	if err != nil || info.TypeID != termTypeID {
		t.Fatalf("term Info type=%d err=%v, want %d", info.TypeID, err, termTypeID)
	}
	if got := term.DebugName(); got != "fluent.term" {
		t.Fatalf("default term debug name = %q, want fluent.term", got)
	}
	if err := term.Write("hello"); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if got, err := term.RowText(0); err != nil || got != "hello" {
		t.Fatalf("RowText(0) = %q err=%v", got, err)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if r := layoutOf(t, term); r.W != 160 || r.H != 64 {
		t.Fatalf("term layout = %v, want 160x64", r)
	}
	snap, err := win.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	node := snap.FindByDebugName("fluent.term")
	if node == nil || node.Kind != "term" || node.TypeID != termTypeID {
		t.Fatalf("term tree node = %+v", node)
	}

	named := kit.Term(col,
		fluent.TermCols(20), fluent.TermRows(4),
		fluent.Width(160), fluent.Height(64),
		fluent.DebugName("console.output"))
	if named.Err() != nil || named.DebugName() != "console.output" {
		t.Fatalf("named term debug=%q err=%v", named.DebugName(), named.Err())
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit named: %v", err)
	}
	snap, err = win.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot named: %v", err)
	}
	if node := snap.FindByDebugName("console.output"); node == nil || node.Kind != "term" {
		t.Fatalf("named term tree node = %+v", node)
	}

	acme := fluent.New(fluent.WithNamespace("acme"))
	if err := app.Use(acme); err != nil {
		t.Fatalf("install acme: %v", err)
	}
	acmeTerm := acme.Term(col, fluent.Width(160), fluent.Height(64))
	if acmeTerm.Err() != nil || acmeTerm.DebugName() != "acme.term" {
		t.Fatalf("acme term debug=%q err=%v", acmeTerm.DebugName(), acmeTerm.Err())
	}

	// Invalid parents and invalid handles are reported through the existing
	// structured error conventions and never panic.
	bad := kit.Term(nil, fluent.DebugName("bad.term"))
	if bad == nil || bad.Err() == nil || bad.Valid() {
		t.Fatalf("Kit.Term(nil) = %v err=%v valid=%v", bad, bad.Err(), bad.Valid())
	}
	requireStatus(t, bad.Err(), wenyi.StatusInvalidHandle)

	if _, err := app.CreateComponent("fluent.term", nil, fluent.TermProps{}); err == nil {
		t.Fatal("registry term with nil parent expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	deadParent := wenyi.NewContainer(root, wenyi.NewStyle().Width(80).Height(40))
	if err := deadParent.Destroy(); err != nil {
		t.Fatalf("Destroy parent: %v", err)
	}
	badParent := kit.Term(deadParent, fluent.Width(80), fluent.Height(40))
	if badParent == nil || badParent.Err() == nil || badParent.Valid() {
		t.Fatalf("Kit.Term(destroyed parent) = %v err=%v valid=%v", badParent, badParent.Err(), badParent.Valid())
	}
	requireStatus(t, badParent.Err(), wenyi.StatusInvalidHandle)

	if err := term.Destroy(); err != nil {
		t.Fatalf("Destroy term: %v", err)
	}
	if term.Valid() {
		t.Fatal("destroyed term still valid")
	}
	if err := term.Write("x"); err == nil {
		t.Fatal("stale Write expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := term.RowText(0); err == nil {
		t.Fatal("stale RowText expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if err := term.SetBackground(wenyi.RGB(1, 2, 3)); err == nil {
		t.Fatal("stale SetBackground expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := term.OnTermOutput(func(string) {}); err == nil {
		t.Fatal("stale OnTermOutput expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := term.PaletteColor(0); err == nil {
		t.Fatal("stale PaletteColor expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}

	live := kit.Term(root, fluent.Width(160), fluent.Height(64), fluent.TermCols(20), fluent.TermRows(4))
	if live.Err() != nil {
		t.Fatalf("live term: %v", live.Err())
	}
	if err := win.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := live.Write("x"); err == nil {
		t.Fatal("closed-window term Write expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
}

func TestTermANSIOutputAndQueries(t *testing.T) {
	app := newTestApp(t, 640, 480)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("install: %v", err)
	}
	win := newTestWindow(t, app, 640, 480)
	root := resetRoot(t, win, kit.Palette().Background2)

	term := kit.Term(root,
		fluent.TermCols(20), fluent.TermRows(4),
		fluent.TermCellWidth(8), fluent.TermCellHeight(16),
		fluent.TermFontSize(14), fluent.TermScrollbackLimit(32),
		fluent.TermBackground(wenyi.RGB(16, 24, 32)),
		fluent.Width(160), fluent.Height(64),
		fluent.DebugName("term.ansi"))
	if term.Err() != nil {
		t.Fatalf("Kit.Term: %v", term.Err())
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if term.Cols() != 20 || term.Rows() != 4 {
		t.Fatalf("grid = %dx%d, want 20x4", term.Cols(), term.Rows())
	}
	if term.CellWidth() != 8 || term.CellHeight() != 16 || term.FontSize() != 14 {
		t.Fatalf("cell/font props = %vx%v size=%v", term.CellWidth(), term.CellHeight(), term.FontSize())
	}
	if term.ScrollbackLimit() != 32 || !term.AutoFit() || !term.Reflow() ||
		!term.ShowScrollbar() || !term.OSC52Clipboard() || term.SelectionMode() != 0 {
		t.Fatalf("term defaults/options mismatch limit=%d autoFit=%v reflow=%v scrollbar=%v osc52=%v sel=%d",
			term.ScrollbackLimit(), term.AutoFit(), term.Reflow(), term.ShowScrollbar(),
			term.OSC52Clipboard(), term.SelectionMode())
	}
	if term.Background() != wenyi.RGB(16, 24, 32) {
		t.Fatalf("Background = %v", term.Background())
	}

	// ANSI write, rows, cursor and metrics.
	if err := term.Write("hello\r\nworld"); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if got, err := term.RowText(0); err != nil || got != "hello" {
		t.Fatalf("RowText(0) = %q err=%v", got, err)
	}
	if row, err := term.RowAt(1); err != nil || row.Text != "world" || row.CursorCol != 5 {
		t.Fatalf("RowAt(1) = %+v err=%v", row, err)
	}
	if term.CursorRow() != 1 || term.CursorCol() != 5 {
		t.Fatalf("cursor = (%d,%d), want (1,5)", term.CursorRow(), term.CursorCol())
	}
	metrics, err := term.TermMetrics()
	if err != nil {
		t.Fatalf("TermMetrics: %v", err)
	}
	if metrics.Cols != 20 || metrics.Rows != 4 || metrics.CellWidth != 8 ||
		metrics.CellHeight != 16 || metrics.FontSize != 14 || metrics.CursorRow != 1 ||
		metrics.CursorCol != 5 || metrics.BufferRows != 4 {
		t.Fatalf("metrics = %+v", metrics)
	}

	// ANSI SGR attributes and truecolor cells.
	if err := term.Write("\x1b[2J\x1b[H\x1b[1;38;2;10;20;30;48;2;40;50;60mX\x1b[0m"); err != nil {
		t.Fatalf("Write ANSI: %v", err)
	}
	cell, err := term.CellAt(0, 0)
	if err != nil {
		t.Fatalf("CellAt: %v", err)
	}
	if cell.Text != "X" || cell.Flags&wenyi.TermCellBold == 0 ||
		cell.FG != wenyi.RGB(10, 20, 30) || cell.BG != wenyi.RGB(40, 50, 60) ||
		cell.ResolvedFG != wenyi.RGB(10, 20, 30) || cell.ResolvedBG != wenyi.RGB(40, 50, 60) {
		t.Fatalf("ANSI cell = %+v", cell)
	}

	// Selection, search, links and palette.
	if err := term.Write("\x1b[2J\x1b[Halpha beta\r\nsecond line\r\nalpha"); err != nil {
		t.Fatalf("Write body: %v", err)
	}
	if err := term.SetSelection(0, 0, 0, 5); err != nil {
		t.Fatalf("SetSelection: %v", err)
	}
	sel, err := term.Selection()
	if err != nil || sel.Flags&wenyi.TermSelectionActive == 0 ||
		sel.StartRow != 0 || sel.StartCol != 0 || sel.EndRow != 0 || sel.EndCol != 5 {
		t.Fatalf("Selection = %+v err=%v", sel, err)
	}
	if got, err := term.SelectedText(); err != nil || got != "alpha" {
		t.Fatalf("SelectedText = %q err=%v", got, err)
	}
	if err := term.ClearSelection(); err != nil {
		t.Fatalf("ClearSelection: %v", err)
	}
	if got, err := term.SelectedText(); err != nil || got != "" {
		t.Fatalf("SelectedText after clear = %q err=%v", got, err)
	}

	count, err := term.Search("alpha", 0)
	if err != nil || count != 2 {
		t.Fatalf("Search(alpha) = %d err=%v", count, err)
	}
	matches, err := term.SearchMatches()
	if err != nil || len(matches) != 2 || matches[0].Row != 0 || matches[1].Row != 2 {
		t.Fatalf("SearchMatches = %+v err=%v", matches, err)
	}
	if err := term.SearchNext(); err != nil || term.ActiveSearchMatch() != 1 {
		t.Fatalf("SearchNext err=%v active=%d", err, term.ActiveSearchMatch())
	}
	if err := term.SearchPrevious(); err != nil || term.ActiveSearchMatch() != 0 {
		t.Fatalf("SearchPrevious err=%v active=%d", err, term.ActiveSearchMatch())
	}
	if err := term.ScrollToMatch(1); err != nil || term.ActiveSearchMatch() != 1 {
		t.Fatalf("ScrollToMatch err=%v active=%d", err, term.ActiveSearchMatch())
	}
	if err := term.ClearSearch(); err != nil || term.SearchMatchCount() != 0 || term.ActiveSearchMatch() != -1 {
		t.Fatalf("ClearSearch err=%v count=%d active=%d", err, term.SearchMatchCount(), term.ActiveSearchMatch())
	}

	if err := term.Write("\x1b[2J\x1b[H\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\"); err != nil {
		t.Fatalf("Write link: %v", err)
	}
	links, err := term.Links()
	if err != nil || len(links) != 1 || links[0].URI != "https://example.com" {
		t.Fatalf("Links = %+v err=%v", links, err)
	}
	if uri, ok, err := term.LinkAt(0, 0); err != nil || !ok || uri != "https://example.com" {
		t.Fatalf("LinkAt(0,0) = %q,%v err=%v", uri, ok, err)
	}
	if uri, ok, err := term.LinkAt(0, 5); err != nil || ok || uri != "" {
		t.Fatalf("LinkAt(0,5) = %q,%v err=%v", uri, ok, err)
	}

	if def, err := term.PaletteColor(1); err != nil || def != wenyi.RGB(205, 0, 0) {
		t.Fatalf("default palette[1] = %v err=%v", def, err)
	}
	if err := term.SetPaletteColor(1, wenyi.RGB(1, 2, 3)); err != nil {
		t.Fatalf("SetPaletteColor: %v", err)
	}
	if got, err := term.PaletteColor(1); err != nil || got != wenyi.RGB(1, 2, 3) {
		t.Fatalf("palette[1] = %v err=%v", got, err)
	}
	if err := term.ResetPalette(); err != nil {
		t.Fatalf("ResetPalette: %v", err)
	}
	if got, err := term.PaletteColor(1); err != nil || got != wenyi.RGB(205, 0, 0) {
		t.Fatalf("palette[1] after reset = %v err=%v", got, err)
	}
	if _, err := term.PaletteColor(300); err == nil {
		t.Fatal("PaletteColor(300) expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if err := term.SetPaletteColor(-1, wenyi.RGB(1, 2, 3)); err == nil {
		t.Fatal("SetPaletteColor(-1) expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}

	// Accessibility snapshots.
	if err := term.Write("\x1b[2J\x1b[Hhello\r\nworld"); err != nil {
		t.Fatalf("Write a11y: %v", err)
	}
	lines, err := term.AccessibilityLines()
	if err != nil || len(lines) != 4 || lines[0].Text != "hello" || lines[1].Text != "world" {
		t.Fatalf("AccessibilityLines = %+v err=%v", lines, err)
	}
	cells, err := term.AccessibilityCells()
	if err != nil || len(cells) != 80 || cells[0].Text != "h" || cells[20].Text != "w" {
		t.Fatalf("AccessibilityCells len=%d err=%v", len(cells), err)
	}

	// Scrollback and terminal reset.
	if err := term.Write("\x1b[2J\x1b[Hone\r\ntwo\r\nthree\r\nfour\r\nfive"); err != nil {
		t.Fatalf("Write scrollback: %v", err)
	}
	if term.ScrollbackRows() != 1 || term.BufferRows() != 5 {
		t.Fatalf("scrollback=%d buffer=%d", term.ScrollbackRows(), term.BufferRows())
	}
	if got, err := term.RowText(0); err != nil || got != "one" {
		t.Fatalf("RowText(0) = %q err=%v", got, err)
	}
	if err := term.ScrollToOffset(1); err != nil || term.ScrollOffset() != 1 {
		t.Fatalf("ScrollToOffset err=%v offset=%d", err, term.ScrollOffset())
	}
	if err := term.ScrollToBottom(); err != nil || term.ScrollOffset() != 0 {
		t.Fatalf("ScrollToBottom err=%v offset=%d", err, term.ScrollOffset())
	}
	if err := term.ClearScrollback(); err != nil || term.ScrollbackRows() != 0 {
		t.Fatalf("ClearScrollback err=%v rows=%d", err, term.ScrollbackRows())
	}
	if err := term.Reset(); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	if term.Title() != "" || term.ActiveSearchMatch() != -1 {
		t.Fatalf("state after Reset title=%q active=%d", term.Title(), term.ActiveSearchMatch())
	}

	// Explicit local background is painted by the native component.
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit capture: %v", err)
	}
	img := capture(t, win)
	if _, _, ok := img.findColor(layoutOf(t, term), wenyi.RGB(16, 24, 32), 2); !ok {
		t.Fatalf("explicit terminal background was not painted")
	}
}

func TestTermOptionsEventsAndExplicitLocalState(t *testing.T) {
	app := newTestApp(t, 800, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("install: %v", err)
	}
	win := newTestWindow(t, app, 800, 600)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(8), fluent.Gap(4))

	var outputs []string
	var titles []string
	var bells []int64
	type clipboardEvent struct {
		text string
		mask int64
	}
	var clipboards []clipboardEvent
	var resizes [][2]int
	var links []string
	var searches []int64

	term := kit.Term(col,
		fluent.TermCols(20), fluent.TermRows(4),
		fluent.TermCellWidth(8), fluent.TermCellHeight(16),
		fluent.TermFontSize(13), fluent.TermFont(app.DefaultFont()),
		fluent.TermScrollbackLimit(128),
		fluent.TermAutoFit(false), fluent.TermReflow(false),
		fluent.TermShowScrollbar(false), fluent.TermOSC52Clipboard(false),
		fluent.TermSelectionMode(1),
		fluent.TermBackground(wenyi.RGB(1, 2, 3)),
		fluent.TermForeground(wenyi.RGB(4, 5, 6)),
		fluent.TermCursorColor(wenyi.RGB(7, 8, 9)),
		fluent.TermCursorTextColor(wenyi.RGB(10, 11, 12)),
		fluent.TermSelectionColor(wenyi.RGBA(13, 14, 15, 128)),
		fluent.TermSearchColor(wenyi.RGB(16, 17, 18)),
		fluent.TermLinkColor(wenyi.RGB(19, 20, 21)),
		fluent.TermLinkHoverColor(wenyi.RGB(22, 23, 24)),
		fluent.TermLinkHoverBackground(wenyi.RGB(25, 26, 27)),
		fluent.TermScrollbarThumbColor(wenyi.RGB(28, 29, 30)),
		fluent.TermPaletteColor(2, wenyi.RGB(31, 32, 33)),
		fluent.OnTermOutput(func(text string) { outputs = append(outputs, text) }),
		fluent.OnTermTitleChanged(func(title string) { titles = append(titles, title) }),
		fluent.OnTermBell(func(count int64) { bells = append(bells, count) }),
		fluent.OnTermClipboard(func(text string, mask int64) {
			clipboards = append(clipboards, clipboardEvent{text: text, mask: mask})
		}),
		fluent.OnTermResize(func(cols, rows int) { resizes = append(resizes, [2]int{cols, rows}) }),
		fluent.OnTermLinkActivated(func(uri string) { links = append(links, uri) }),
		fluent.OnTermSearchChanged(func(active int64) { searches = append(searches, active) }),
		fluent.Width(160), fluent.Height(64),
		fluent.DebugName("term.options"),
	)
	if term.Err() != nil {
		t.Fatalf("Kit.Term: %v", term.Err())
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if term.Cols() != 20 || term.Rows() != 4 {
		t.Fatalf("grid = %dx%d, want 20x4", term.Cols(), term.Rows())
	}
	if term.CellWidth() != 8 || term.CellHeight() != 16 || term.FontSize() != 13 ||
		term.Font() != app.DefaultFont() {
		t.Fatalf("term metrics cell=%vx%v font=%v/%d", term.CellWidth(), term.CellHeight(), term.FontSize(), term.Font())
	}
	if term.SelectionMode() != 1 {
		t.Fatalf("SelectionMode = %d, want 1", term.SelectionMode())
	}
	if term.ScrollbackLimit() != 128 || term.AutoFit() || term.Reflow() ||
		term.ShowScrollbar() || term.OSC52Clipboard() {
		t.Fatalf("options mismatch limit=%d autoFit=%v reflow=%v scrollbar=%v osc52=%v",
			term.ScrollbackLimit(), term.AutoFit(), term.Reflow(), term.ShowScrollbar(), term.OSC52Clipboard())
	}
	colorChecks := []struct {
		name string
		got  wenyi.Color
		want wenyi.Color
	}{
		{"background", term.Background(), wenyi.RGB(1, 2, 3)},
		{"foreground", term.Foreground(), wenyi.RGB(4, 5, 6)},
		{"cursor", term.CursorColor(), wenyi.RGB(7, 8, 9)},
		{"cursor_text", term.CursorTextColor(), wenyi.RGB(10, 11, 12)},
		{"selection", term.SelectionColor(), wenyi.RGBA(13, 14, 15, 128)},
		{"search", term.SearchColor(), wenyi.RGB(16, 17, 18)},
		{"link", term.LinkColor(), wenyi.RGB(19, 20, 21)},
		{"link_hover", term.LinkHoverColor(), wenyi.RGB(22, 23, 24)},
		{"link_hover_bg", term.LinkHoverBackground(), wenyi.RGB(25, 26, 27)},
		{"scrollbar", term.ScrollbarThumbColor(), wenyi.RGB(28, 29, 30)},
	}
	for _, check := range colorChecks {
		if check.got != check.want {
			t.Errorf("%s = %v, want %v", check.name, check.got, check.want)
		}
	}
	if got, err := term.PaletteColor(2); err != nil || got != wenyi.RGB(31, 32, 33) {
		t.Fatalf("palette[2] = %v err=%v", got, err)
	}
	if got, err := term.PaletteColor(1); err != nil || got != wenyi.RGB(205, 0, 0) {
		t.Fatalf("palette[1] = %v err=%v, want untouched default", got, err)
	}

	// Callback options cover all terminal events.
	if err := term.SendText("hi"); err != nil {
		t.Fatalf("SendText: %v", err)
	}
	if len(outputs) != 1 || outputs[0] != "hi" {
		t.Fatalf("output callbacks = %v", outputs)
	}
	if got, err := term.TakeOutput(); err != nil || got != "hi" {
		t.Fatalf("TakeOutput = %q err=%v", got, err)
	}
	if err := term.Write("\x1b]2;Events Title\x07"); err != nil {
		t.Fatalf("Write title: %v", err)
	}
	if term.Title() != "Events Title" || len(titles) != 1 || titles[0] != "Events Title" {
		t.Fatalf("title=%q callbacks=%v", term.Title(), titles)
	}
	if err := term.Write("\x07"); err != nil {
		t.Fatalf("Write bell: %v", err)
	}
	if term.BellCount() != 1 || len(bells) != 1 || bells[0] != 1 {
		t.Fatalf("bell count=%d callbacks=%v", term.BellCount(), bells)
	}
	if err := term.Write("\x1b]52;c;aGVsbG8=\x07"); err != nil {
		t.Fatalf("Write OSC52: %v", err)
	}
	if len(clipboards) != 1 || clipboards[0].text != "hello" || clipboards[0].mask != 1 {
		t.Fatalf("clipboard callbacks = %+v", clipboards)
	}
	if err := term.Resize(24, 5); err != nil {
		t.Fatalf("Resize: %v", err)
	}
	if term.Cols() != 24 || term.Rows() != 5 || len(resizes) != 1 || resizes[0] != [2]int{24, 5} {
		t.Fatalf("resize grid=%dx%d callbacks=%v", term.Cols(), term.Rows(), resizes)
	}
	if err := term.Write("\x1b[2J\x1b[H\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\"); err != nil {
		t.Fatalf("Write link: %v", err)
	}
	if err := term.ActivateLink(0, 0); err != nil {
		t.Fatalf("ActivateLink: %v", err)
	}
	if len(links) != 1 || links[0] != "https://example.com" {
		t.Fatalf("link callbacks = %v", links)
	}
	if _, err := term.Search("link", 0); err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(searches) != 1 || searches[0] != 0 {
		t.Fatalf("search callbacks = %v", searches)
	}
	if err := term.ClearSearch(); err != nil {
		t.Fatalf("ClearSearch: %v", err)
	}
	if len(searches) != 2 || searches[1] != -1 {
		t.Fatalf("search callbacks after clear = %v", searches)
	}

	// Explicit colors are local to this element; other terms and kits keep
	// their own explicit/default state.
	other := kit.Term(col, fluent.Width(160), fluent.Height(64),
		fluent.TermCols(20), fluent.TermRows(4), fluent.DebugName("term.other"))
	if other.Err() != nil {
		t.Fatalf("second term: %v", other.Err())
	}
	if other.Background() != wenyi.RGB(12, 12, 12) || other.Foreground() != wenyi.RGB(204, 204, 204) {
		t.Fatalf("second term colors leaked: bg=%v fg=%v", other.Background(), other.Foreground())
	}
	if other.ShowScrollbar() != true || other.AutoFit() != true || other.SelectionMode() != 0 {
		t.Fatalf("second term defaults leaked: scrollbar=%v autofit=%v sel=%d",
			other.ShowScrollbar(), other.AutoFit(), other.SelectionMode())
	}
	if got, err := other.PaletteColor(2); err != nil || got != wenyi.RGB(0, 205, 0) {
		t.Fatalf("second term palette[2] = %v err=%v", got, err)
	}
	if other.Title() != "" {
		t.Fatalf("second term title leaked: %q", other.Title())
	}

	darkKit := fluent.New(fluent.WithNamespace("dark-term"), fluent.WithPalette(fluent.DarkPalette()))
	if err := app.Use(darkKit); err != nil {
		t.Fatalf("install dark kit: %v", err)
	}
	darkTerm := darkKit.Term(col, fluent.Width(160), fluent.Height(64), fluent.TermCols(20), fluent.TermRows(4))
	if darkTerm.Err() != nil {
		t.Fatalf("dark term: %v", darkTerm.Err())
	}
	if darkTerm.Background() != wenyi.RGB(12, 12, 12) || darkTerm.Foreground() != wenyi.RGB(204, 204, 204) {
		t.Fatalf("dark kit term unexpectedly derived colors from kit palette: bg=%v fg=%v",
			darkTerm.Background(), darkTerm.Foreground())
	}

	// Shared Background option and TermBackground alias are explicit local
	// overrides; mutating one term never changes the kit's Design palette.
	bgTerm := kit.Term(col, fluent.Background(wenyi.RGB(70, 80, 90)),
		fluent.Width(160), fluent.Height(64), fluent.TermCols(20), fluent.TermRows(4))
	if bgTerm.Err() != nil || bgTerm.Background() != wenyi.RGB(70, 80, 90) {
		t.Fatalf("shared Background term bg=%v err=%v", bgTerm.Background(), bgTerm.Err())
	}
	if err := term.SetBackground(wenyi.RGB(50, 60, 70)); err != nil {
		t.Fatalf("SetBackground: %v", err)
	}
	if other.Background() != wenyi.RGB(12, 12, 12) || darkTerm.Background() != wenyi.RGB(12, 12, 12) ||
		bgTerm.Background() != wenyi.RGB(70, 80, 90) {
		t.Fatalf("background change leaked: other=%v dark=%v bg=%v",
			other.Background(), darkTerm.Background(), bgTerm.Background())
	}
	if kit.Palette() != fluent.LightPalette() || darkKit.Palette() != fluent.DarkPalette() {
		t.Fatalf("kit palette mutated by term options")
	}
}

func TestTermRegistryInvalidInputsAndHandleLifetime(t *testing.T) {
	app := newTestApp(t, 640, 480)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("install: %v", err)
	}
	win := newTestWindow(t, app, 640, 480)
	root := resetRoot(t, win, kit.Palette().Background2)

	var outputs []string
	el, err := app.CreateComponent("fluent.term", root, fluent.TermProps{
		Cols: 12, Rows: 3, CellWidth: 8, CellHeight: 16, FontSize: 13,
		Width: 96, Height: 48, ScrollbackLimit: 24,
		DisableAutoFit: true, DisableReflow: true,
		HideScrollbar: true, DisableOSC52Clipboard: true,
		SelectionMode: 1,
		Background:    wenyi.RGB(21, 22, 23),
		Foreground:    wenyi.RGB(24, 25, 26),
		PaletteColors: map[int]wenyi.Color{4: wenyi.RGB(31, 32, 33)},
		OnOutput:      func(text string) { outputs = append(outputs, text) },
		DebugName:     "registry.term",
	})
	if err != nil {
		t.Fatalf("CreateComponent fluent.term: %v", err)
	}
	if el == nil || !el.Valid() || el.TypeID() != termTypeID || el.DebugName() != "registry.term" {
		t.Fatalf("registry term = %v type=%d debug=%q", el, el.TypeID(), el.DebugName())
	}
	if el.Cols() != 12 || el.Rows() != 3 || el.CellWidth() != 8 || el.CellHeight() != 16 ||
		el.FontSize() != 13 || el.ScrollbackLimit() != 24 || el.AutoFit() ||
		el.Reflow() || el.ShowScrollbar() || el.OSC52Clipboard() || el.SelectionMode() != 1 {
		t.Fatalf("registry term props not applied: cols=%d rows=%d cell=%vx%v font=%v limit=%d autoFit=%v reflow=%v scrollbar=%v osc52=%v sel=%d",
			el.Cols(), el.Rows(), el.CellWidth(), el.CellHeight(), el.FontSize(), el.ScrollbackLimit(),
			el.AutoFit(), el.Reflow(), el.ShowScrollbar(), el.OSC52Clipboard(), el.SelectionMode())
	}
	if el.Background() != wenyi.RGB(21, 22, 23) || el.Foreground() != wenyi.RGB(24, 25, 26) {
		t.Fatalf("registry colors bg=%v fg=%v", el.Background(), el.Foreground())
	}
	if got, err := el.PaletteColor(4); err != nil || got != wenyi.RGB(31, 32, 33) {
		t.Fatalf("registry palette[4] = %v err=%v", got, err)
	}
	if err := el.Write("registry"); err != nil {
		t.Fatalf("registry Write: %v", err)
	}
	if got, err := el.RowText(0); err != nil || got != "registry" {
		t.Fatalf("registry RowText(0) = %q err=%v", got, err)
	}
	if err := el.SendText("pump"); err != nil {
		t.Fatalf("registry SendText: %v", err)
	}
	if len(outputs) != 1 || outputs[0] != "pump" {
		t.Fatalf("registry output callbacks = %v", outputs)
	}

	ptrEl, err := app.CreateComponent("fluent.term", root, &fluent.TermProps{
		Cols: 10, Rows: 2, Width: 80, Height: 32, DebugName: "registry.term.ptr",
	})
	if err != nil || ptrEl == nil || !ptrEl.Valid() || ptrEl.DebugName() != "registry.term.ptr" {
		t.Fatalf("pointer props registry term err=%v el=%v", err, ptrEl)
	}
	nilEl, err := app.CreateComponent("fluent.term", root, nil)
	if err != nil || nilEl == nil || !nilEl.Valid() || nilEl.TypeID() != termTypeID {
		t.Fatalf("nil props registry term err=%v el=%v", err, nilEl)
	}
	if _, err := app.CreateComponent("fluent.term", root, "bad options"); err == nil {
		t.Fatal("unsupported options accepted")
	} else if !strings.Contains(err.Error(), "unsupported options type") {
		t.Fatalf("unsupported options error = %v", err)
	}
	if _, err := app.CreateComponent("fluent.term", nil, nil); err == nil {
		t.Fatal("nil parent accepted")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	deadParent := wenyi.NewContainer(root, wenyi.NewStyle().Width(60).Height(30))
	if err := deadParent.Destroy(); err != nil {
		t.Fatalf("Destroy parent: %v", err)
	}
	if _, err := app.CreateComponent("fluent.term", deadParent, nil); err == nil {
		t.Fatal("destroyed parent accepted")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}

	term := kit.Term(root, fluent.Width(160), fluent.Height(64),
		fluent.TermCols(20), fluent.TermRows(4), fluent.DebugName("term.lifetime"))
	if term.Err() != nil {
		t.Fatalf("Kit.Term lifetime: %v", term.Err())
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if err := term.SetPaletteColor(-1, wenyi.RGB(1, 2, 3)); err == nil {
		t.Fatal("SetPaletteColor(-1) expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if err := term.SetCellSize(-1, 16); err == nil {
		t.Fatal("SetCellSize(-1,16) expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if err := term.Resize(0, 0); err == nil {
		t.Fatal("Resize(0,0) expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if err := term.Destroy(); err != nil {
		t.Fatalf("Destroy: %v", err)
	}
	staleChecks := []struct {
		name string
		err  error
	}{
		{"Write", term.Write("x")},
		{"SendText", term.SendText("x")},
		{"Paste", term.Paste("x")},
		{"Resize", term.Resize(10, 2)},
		{"SetBackground", term.SetBackground(wenyi.RGB(1, 2, 3))},
		{"SetPaletteColor", term.SetPaletteColor(0, wenyi.RGB(1, 2, 3))},
	}
	for _, check := range staleChecks {
		if check.err == nil {
			t.Errorf("stale %s expected error", check.name)
		} else {
			requireStatus(t, check.err, wenyi.StatusInvalidHandle)
		}
	}
	if _, err := term.Search("x", 0); err == nil {
		t.Fatal("stale Search expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := term.CellAt(0, 0); err == nil {
		t.Fatal("stale CellAt expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := term.RowText(0); err == nil {
		t.Fatal("stale RowText expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := term.TermMetrics(); err == nil {
		t.Fatal("stale TermMetrics expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := term.SelectedText(); err == nil {
		t.Fatal("stale SelectedText expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := term.SearchMatches(); err == nil {
		t.Fatal("stale SearchMatches expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := term.Links(); err == nil {
		t.Fatal("stale Links expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, _, err := term.LinkAt(0, 0); err == nil {
		t.Fatal("stale LinkAt expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := term.AccessibilityLines(); err == nil {
		t.Fatal("stale AccessibilityLines expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := term.PaletteColor(0); err == nil {
		t.Fatal("stale PaletteColor expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := term.OnTermOutput(func(string) {}); err == nil {
		t.Fatal("stale OnTermOutput expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
}
