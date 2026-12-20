// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"fmt"
	"testing"
	"time"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func testFileItems() []fluent.FileListItem {
	return []fluent.FileListItem{
		{Name: "docs", Type: "文件夹", Modified: "2026-12-20 10:00", Kind: fluent.FileItemFolder, IsDir: true},
		{Name: "README.md", Size: "2.7 KB", Type: "Markdown", Modified: "2026-12-20 10:01", Kind: fluent.FileItemText},
		{Name: "archive.zip", Size: "15.6 MB", Type: "ZIP 归档", Modified: "2026-12-20 10:02", Kind: fluent.FileItemArchive},
		{Name: "photo.png", Size: "420 KB", Type: "PNG 图片", Modified: "2026-12-20 10:03", Kind: fluent.FileItemImage},
		{Name: "tool.exe", Size: "43.8 MB", Type: "应用程序", Modified: "2026-12-20 10:04", Kind: fluent.FileItemExecutable},
		{Name: "manual.pdf", Size: "1.1 MB", Type: "PDF 文档", Modified: "2026-12-20 10:05", Kind: fluent.FileItemPDF},
		{Name: "sheet.xlsx", Size: "12 KB", Type: "电子表格", Modified: "2026-12-20 10:06", Kind: fluent.FileItemSpreadsheet},
		{Name: "track.mp3", Size: "5 MB", Type: "音频", Modified: "2026-12-20 10:07", Kind: fluent.FileItemAudio},
		{Name: "clip.mp4", Size: "42 MB", Type: "视频", Modified: "2026-12-20 10:08", Kind: fluent.FileItemVideo},
		{Name: "blob.bin", Size: "1 KB", Type: "文件", Modified: "2026-12-20 10:09", Kind: fluent.FileItemUnknown},
	}
}

func TestFileListViewColumnsSelectionActivationAndBulk(t *testing.T) {
	app := newTestApp(t, 900, 620)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 900, 620)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12))

	selected, selectedCalls := -2, 0
	activated, activations := -2, 0
	view := kit.FileListView(col,
		fluent.FileListItems(testFileItems()),
		fluent.FileListWidth(760),
		fluent.FileListHeight(320),
		fluent.FileListOnSelect(func(i int) { selected = i; selectedCalls++ }),
		fluent.FileListOnActivate(func(i int) { activated = i; activations++ }),
	)
	commit(t, win)
	if view.Element().Err() != nil {
		t.Fatalf("FileListView element error: %v", view.Element().Err())
	}
	if view.SelectedIndex() != -1 || len(view.Items()) != 10 {
		t.Fatalf("initial selected=%d items=%d", view.SelectedIndex(), len(view.Items()))
	}
	rect := layoutOf(t, view.Element())
	if rect.W < 700 || rect.H < 300 {
		t.Fatalf("list layout = %+v", rect)
	}
	_ = capture(t, win)

	// One physical click selects row 1 and must not activate it. A second click
	// on the same row within the double-click interval activates it once.
	click := func(index int) {
		t.Helper()
		x := rect.X + 120
		y := rect.Y + 32 + float32(index)*32 + 16
		injectPointerEvent(t, win, wenyi.PointerMove, x, y, 0)
		injectPointerEvent(t, win, wenyi.PointerDown, x, y, wenyi.PointerButtonLeft)
		injectPointerEvent(t, win, wenyi.PointerUp, x, y, wenyi.PointerButtonLeft)
		commit(t, win)
	}
	click(1)
	if selected != 1 || view.SelectedIndex() != 1 || selectedCalls != 1 {
		t.Fatalf("single click select=%d selectedIndex=%d calls=%d, want 1/1/1",
			selected, view.SelectedIndex(), selectedCalls)
	}
	if activations != 0 || activated != -2 {
		t.Fatalf("single click activated=%d activations=%d, want none", activated, activations)
	}
	click(1)
	if selected != 1 || view.SelectedIndex() != 1 || selectedCalls != 2 {
		t.Fatalf("second click select=%d selectedIndex=%d calls=%d, want 1/1/2",
			selected, view.SelectedIndex(), selectedCalls)
	}
	if activations != 1 || activated != 1 {
		t.Fatalf("second click activated=%d activations=%d, want 1/1", activated, activations)
	}

	// Bulk 10k rows is one Go call and one visible-window repaint.
	big := make([]fluent.FileListItem, 10000)
	for i := range big {
		big[i] = fluent.FileListItem{Name: fmt.Sprintf("file-%05d.txt", i), Size: "1 KB", Type: "文本", Modified: "2026-12-20", Kind: fluent.FileItemText}
	}
	start := time.Now()
	view.SetItems(big)
	view.Select(9000)
	commit(t, win)
	elapsed := time.Since(start)
	if elapsed > 2*time.Second {
		t.Fatalf("10k SetItems+Select took %v", elapsed)
	}
	if view.SelectedIndex() != 9000 {
		t.Fatalf("selected = %d, want 9000", view.SelectedIndex())
	}
}

func TestFileListViewRightClickContextMenuCallback(t *testing.T) {
	app := newTestApp(t, 900, 620)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 900, 620)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12))

	contextCalls := 0
	contextIndex := -2
	var contextX, contextY float32
	selected := -2
	activated := -2
	view := kit.FileListView(col,
		fluent.FileListItems(testFileItems()),
		fluent.FileListWidth(760),
		fluent.FileListHeight(320),
		fluent.FileListOnSelect(func(i int) { selected = i }),
		fluent.FileListOnActivate(func(i int) { activated = i }),
		fluent.FileListOnContextMenu(func(index int, x, y float32) {
			contextCalls++
			contextIndex = index
			contextX = x
			contextY = y
		}),
	)
	commit(t, win)
	rect := layoutOf(t, view.Element())

	// Right-button pointer down on a table row selects it and reports the
	// scene-space pointer coordinates for ContextMenu.OpenAt.
	x := rect.X + 120
	y := rect.Y + 32 + 2*32 + 16
	injectPointerEvent(t, win, wenyi.PointerMove, x, y, 0)
	injectPointerEvent(t, win, wenyi.PointerDown, x, y, wenyi.PointerButtonRight)
	injectPointerEvent(t, win, wenyi.PointerUp, x, y, wenyi.PointerButtonRight)
	commit(t, win)
	if contextCalls != 1 || contextIndex != 2 || selected != 2 || view.SelectedIndex() != 2 {
		t.Fatalf("table right-click calls=%d index=%d selected=%d viewSelected=%d, want 1/2/2/2",
			contextCalls, contextIndex, selected, view.SelectedIndex())
	}
	if contextX != x || contextY != y {
		t.Fatalf("table right-click coords = (%v,%v), want (%v,%v)", contextX, contextY, x, y)
	}
	if activated != -2 {
		t.Fatalf("right-click must not activate row: activated=%d", activated)
	}
	// A menu opened at the callback coordinates lands at the pointer.
	menu := kit.ContextMenu(root, fluent.ContextMenuItems(fluent.ContextMenuItem{Label: "打开"}))
	if err := menu.OpenAt(contextX, contextY); err != nil {
		t.Fatalf("menu.OpenAt: %v", err)
	}
	commit(t, win)
	if !menu.Open() {
		t.Fatal("ContextMenu.OpenAt did not open the menu")
	}
	menuRect := layoutOf(t, menu.Element())
	if diff := menuRect.X - x; diff < -1 || diff > 1 {
		t.Fatalf("menu x = %v, want %v", menuRect.X, x)
	}
	if diff := menuRect.Y - y; diff < -1 || diff > 1 {
		t.Fatalf("menu y = %v, want %v", menuRect.Y, y)
	}
	if err := menu.Close(); err != nil {
		t.Fatalf("menu.Close: %v", err)
	}
	// Left-click selection behavior is preserved after a right-click.
	lx := rect.X + 120
	ly := rect.Y + 32 + 1*32 + 16
	injectPointerEvent(t, win, wenyi.PointerMove, lx, ly, 0)
	injectPointerEvent(t, win, wenyi.PointerDown, lx, ly, wenyi.PointerButtonLeft)
	injectPointerEvent(t, win, wenyi.PointerUp, lx, ly, wenyi.PointerButtonLeft)
	commit(t, win)
	if selected != 1 || view.SelectedIndex() != 1 {
		t.Fatalf("left-click after right-click selected=%d viewSelected=%d, want 1", selected, view.SelectedIndex())
	}
	// Right-click on the header does not report a row or change selection.
	contextIndex = -2
	hx := rect.X + 120
	hy := rect.Y + 12
	injectPointerEvent(t, win, wenyi.PointerDown, hx, hy, wenyi.PointerButtonRight)
	injectPointerEvent(t, win, wenyi.PointerUp, hx, hy, wenyi.PointerButtonRight)
	if contextIndex != -2 || view.SelectedIndex() != 1 {
		t.Fatalf("header right-click index=%d selected=%d, want unchanged", contextIndex, view.SelectedIndex())
	}

	// Tree mode uses the same row lookup and callback (no header offset).
	treeWin := newTestWindow(t, app, 520, 520)
	treeRoot := resetRoot(t, treeWin, p.Background2)
	treeCol := kit.Column(treeRoot, fluent.Padding(16))
	treeIndex := -2
	treeCalls := 0
	var treeX, treeY float32
	treeSelected := -2
	toggled := -2
	tree := kit.FileListView(treeCol,
		fluent.FileListTree(true),
		fluent.FileListWidth(300),
		fluent.FileListHeight(260),
		fluent.FileListItems([]fluent.FileListItem{
			{Name: "archive", Kind: fluent.FileItemFolder, IsDir: true, Expandable: true, Expanded: true},
			{Name: "docs", Kind: fluent.FileItemFolder, IsDir: true, Depth: 1, Expandable: true},
			{Name: "src", Kind: fluent.FileItemFolder, IsDir: true, Depth: 2},
		}),
		fluent.FileListOnSelect(func(i int) { treeSelected = i }),
		fluent.FileListOnToggle(func(i int) { toggled = i }),
		fluent.FileListOnContextMenu(func(index int, x, y float32) {
			treeCalls++
			treeIndex = index
			treeX = x
			treeY = y
		}),
	)
	commit(t, treeWin)
	treeRect := layoutOf(t, tree.Element())
	tx := treeRect.X + 140
	ty := treeRect.Y + 1*32 + 16
	injectPointerEvent(t, treeWin, wenyi.PointerMove, tx, ty, 0)
	injectPointerEvent(t, treeWin, wenyi.PointerDown, tx, ty, wenyi.PointerButtonRight)
	injectPointerEvent(t, treeWin, wenyi.PointerUp, tx, ty, wenyi.PointerButtonRight)
	commit(t, treeWin)
	if treeCalls != 1 || treeIndex != 1 || treeSelected != 1 || tree.SelectedIndex() != 1 {
		t.Fatalf("tree right-click calls=%d index=%d selected=%d viewSelected=%d, want 1/1/1/1",
			treeCalls, treeIndex, treeSelected, tree.SelectedIndex())
	}
	if treeX != tx || treeY != ty {
		t.Fatalf("tree right-click coords = (%v,%v), want (%v,%v)", treeX, treeY, tx, ty)
	}
	if toggled != -2 {
		t.Fatalf("tree right-click toggled row: toggled=%d", toggled)
	}
}

func TestFileListViewTreeModeToggleAndSelection(t *testing.T) {
	app := newTestApp(t, 520, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 520, 520)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16))
	toggled, toggleCalls := -1, 0
	selected, selectCalls := -1, 0
	view := kit.FileListView(col,
		fluent.FileListTree(true),
		fluent.FileListWidth(300),
		fluent.FileListHeight(260),
		fluent.FileListItems([]fluent.FileListItem{
			{Name: "archive", Kind: fluent.FileItemFolder, IsDir: true, Expandable: true, Expanded: true},
			{Name: "docs", Kind: fluent.FileItemFolder, IsDir: true, Depth: 1, Expandable: true},
			{Name: "src", Kind: fluent.FileItemFolder, IsDir: true, Depth: 2},
		}),
		fluent.FileListOnToggle(func(i int) { toggled = i; toggleCalls++ }),
		fluent.FileListOnSelect(func(i int) { selected = i; selectCalls++ }),
	)
	commit(t, win)
	rect := layoutOf(t, view.Element())
	// Click chevron zone of the first row.
	x := rect.X + 12
	y := rect.Y + 16
	_ = win.InjectPointer(wenyi.PointerDown, x, y, 1)
	_ = win.InjectPointer(wenyi.PointerUp, x, y, 1)
	commit(t, win)
	if toggled != 0 || toggleCalls != 1 {
		t.Fatalf("toggle callback = %d calls=%d, want 0/1", toggled, toggleCalls)
	}
	// Select second row body.
	injectPointerEvent(t, win, wenyi.PointerDown, rect.X+120, rect.Y+32+16, wenyi.PointerButtonLeft)
	injectPointerEvent(t, win, wenyi.PointerUp, rect.X+120, rect.Y+32+16, wenyi.PointerButtonLeft)
	commit(t, win)
	if selected != 1 || view.SelectedIndex() != 1 || selectCalls != 1 {
		t.Fatalf("tree selection=%d selectedIndex=%d calls=%d, want 1/1/1", selected, view.SelectedIndex(), selectCalls)
	}
}

func TestFileListViewWheelScrollsOncePerEvent(t *testing.T) {
	app := newTestApp(t, 620, 360)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 620, 360)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16))
	view := kit.FileListView(col,
		fluent.FileListItems(testFileItems()),
		fluent.FileListWidth(420),
		fluent.FileListHeight(200),
	)
	commit(t, win)
	view.Select(3)
	commit(t, win)
	rect := layoutOf(t, view.Element())

	checkSelectedRow := func(label string, offset float64) {
		t.Helper()
		img := capture(t, win)
		// Row 3's selected fill starts at 32 (header) + 3*32 + 2 - offset.
		top := 32 + 3*32 + 2 - offset
		x := int(rect.X) + 8
		insideY := int(rect.Y) + int(top+14)
		aboveY := int(rect.Y) + int(top-12)
		if got := img.at(x, insideY); !colorNear(got, p.BrandBackground2, 2) {
			t.Fatalf("%s: selected fill at offset %.0f = %+v, want %+v", label, offset, got, p.BrandBackground2)
		}
		if got := img.at(x, aboveY); !colorNear(got, p.Background1, 2) {
			t.Fatalf("%s: row background at offset %.0f = %+v, want %+v", label, offset, got, p.Background1)
		}
	}
	checkSelectedRow("initial", 0)

	if err := win.InjectWheel(rect.X+rect.W/2, rect.Y+80, 0, 24, 0); err != nil {
		t.Fatalf("InjectWheel: %v", err)
	}
	commit(t, win)
	// One physical wheel event must apply its delta once; a duplicated
	// capture/bubble delivery would shift the row twice (offset 48).
	checkSelectedRow("after one wheel event", 24)
	if view.SelectedIndex() != 3 {
		t.Fatalf("wheel changed selection to %d, want 3", view.SelectedIndex())
	}
}

func TestFileListViewPointerHoverAndScrollbarDrag(t *testing.T) {
	app := newTestApp(t, 620, 360)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 620, 360)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16))
	view := kit.FileListView(col,
		fluent.FileListItems(testFileItems()),
		fluent.FileListWidth(420),
		fluent.FileListHeight(200),
	)
	commit(t, win)
	rect := layoutOf(t, view.Element())

	// Hover row 1 through a single physical pointer move, then move to the
	// header to clear it.
	hoverY := int(rect.Y) + 32 + 32 + 16
	injectPointerEvent(t, win, wenyi.PointerMove, rect.X+120, rect.Y+32+32+16, 0)
	commit(t, win)
	img := capture(t, win)
	if got := img.at(int(rect.X)+8, hoverY); !colorNear(got, p.SubtleBackgroundHover, 2) {
		t.Fatalf("hover fill = %+v, want %+v", got, p.SubtleBackgroundHover)
	}
	injectPointerEvent(t, win, wenyi.PointerMove, rect.X+120, rect.Y+12, 0)
	commit(t, win)
	img = capture(t, win)
	if got := img.at(int(rect.X)+8, hoverY); !colorNear(got, p.Background1, 2) {
		t.Fatalf("cleared hover fill = %+v, want %+v", got, p.Background1)
	}
	// Hover row 1 again, then leave the host to clear it through PointerLeave.
	injectPointerEvent(t, win, wenyi.PointerMove, rect.X+120, rect.Y+32+32+16, 0)
	commit(t, win)
	injectPointerEvent(t, win, wenyi.PointerMove, 600, 340, 0)
	commit(t, win)
	img = capture(t, win)
	if got := img.at(int(rect.X)+8, hoverY); !colorNear(got, p.Background1, 2) {
		t.Fatalf("pointer leave hover fill = %+v, want %+v", got, p.Background1)
	}

	// The scrollbar thumb moves from the top of the track to the bottom once
	// per physical drag event.
	thumbX := rect.X + 412
	thumbTopY := int(rect.Y) + 50
	thumbBottomY := int(rect.Y) + 170
	img = capture(t, win)
	if got := img.at(int(thumbX), thumbTopY); !colorNear(got, p.Stroke2, 2) {
		t.Fatalf("initial thumb top = %+v, want %+v", got, p.Stroke2)
	}
	if got := img.at(int(thumbX), thumbBottomY); !colorNear(got, p.Background1, 2) {
		t.Fatalf("initial track bottom = %+v, want %+v", got, p.Background1)
	}
	injectPointerEvent(t, win, wenyi.PointerMove, thumbX, rect.Y+60, 0)
	injectPointerEvent(t, win, wenyi.PointerDown, thumbX, rect.Y+60, wenyi.PointerButtonLeft)
	injectPointerEvent(t, win, wenyi.PointerMove, thumbX, rect.Y+170, wenyi.PointerButtonLeft)
	injectPointerEvent(t, win, wenyi.PointerUp, thumbX, rect.Y+170, wenyi.PointerButtonLeft)
	commit(t, win)
	img = capture(t, win)
	if got := img.at(int(thumbX), thumbTopY); !colorNear(got, p.Background1, 2) {
		t.Fatalf("dragged thumb top = %+v, want %+v", got, p.Background1)
	}
	if got := img.at(int(thumbX), thumbBottomY); !colorNear(got, p.Stroke2, 2) {
		t.Fatalf("dragged thumb bottom = %+v, want %+v", got, p.Stroke2)
	}
	// Pointer up ends the drag: moving the pointer back to the top leaves the
	// scrolled thumb in place.
	injectPointerEvent(t, win, wenyi.PointerMove, thumbX, rect.Y+60, 0)
	commit(t, win)
	img = capture(t, win)
	if got := img.at(int(thumbX), thumbBottomY); !colorNear(got, p.Stroke2, 2) {
		t.Fatalf("thumb after drag release = %+v, want %+v", got, p.Stroke2)
	}
}

func TestFileListViewKeyboardNavigationAndActivationOnce(t *testing.T) {
	app := newTestApp(t, 620, 360)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 620, 360)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16))
	selected, activations := -2, 0
	view := kit.FileListView(col,
		fluent.FileListItems(testFileItems()),
		fluent.FileListWidth(420),
		fluent.FileListHeight(200),
		fluent.FileListOnSelect(func(i int) { selected = i }),
		fluent.FileListOnActivate(func(i int) { activations++ }),
	)
	commit(t, win)
	if err := view.Element().Focus(); err != nil {
		t.Fatalf("focus file list: %v", err)
	}
	commit(t, win)
	// One Down moves from no selection to row 0 only once.
	injectKey(t, win, 40, 0)
	commit(t, win)
	if selected != 0 || view.SelectedIndex() != 0 {
		t.Fatalf("first Down selected=%d viewSelected=%d, want 0/0", selected, view.SelectedIndex())
	}
	injectKey(t, win, 40, 0)
	commit(t, win)
	if selected != 1 || view.SelectedIndex() != 1 {
		t.Fatalf("second Down selected=%d viewSelected=%d, want 1/1", selected, view.SelectedIndex())
	}
	injectKey(t, win, 13, 0)
	commit(t, win)
	if activations != 1 {
		t.Fatalf("Enter activations=%d, want 1", activations)
	}
}
