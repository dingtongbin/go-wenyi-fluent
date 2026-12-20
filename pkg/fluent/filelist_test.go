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

	selected, activated := -2, -2
	view := kit.FileListView(col,
		fluent.FileListItems(testFileItems()),
		fluent.FileListWidth(760),
		fluent.FileListHeight(320),
		fluent.FileListOnSelect(func(i int) { selected = i }),
		fluent.FileListOnActivate(func(i int) { activated = i }),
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

	// Pointer select row 1 and double click to activate.
	click := func(index int, twice bool) {
		t.Helper()
		x := rect.X + 120
		y := rect.Y + 32 + float32(index)*32 + 16
		for n := 0; n < 1; n++ {
			if twice {
				n = 0
			}
			_ = win.InjectPointer(wenyi.PointerMove, x, y, 0)
			_ = win.InjectPointer(wenyi.PointerDown, x, y, 1)
			_ = win.InjectPointer(wenyi.PointerUp, x, y, 1)
			if !twice {
				break
			}
			_ = win.InjectPointer(wenyi.PointerDown, x, y, 1)
			_ = win.InjectPointer(wenyi.PointerUp, x, y, 1)
			break
		}
		commit(t, win)
	}
	click(1, false)
	if selected != 1 || view.SelectedIndex() != 1 {
		t.Fatalf("click select=%d selectedIndex=%d", selected, view.SelectedIndex())
	}
	click(1, true)
	if activated != 1 {
		t.Fatalf("double click activated=%d want 1", activated)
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
	toggled, selected := -1, -1
	view := kit.FileListView(col,
		fluent.FileListTree(true),
		fluent.FileListWidth(300),
		fluent.FileListHeight(260),
		fluent.FileListItems([]fluent.FileListItem{
			{Name: "archive", Kind: fluent.FileItemFolder, IsDir: true, Expandable: true, Expanded: true},
			{Name: "docs", Kind: fluent.FileItemFolder, IsDir: true, Depth: 1, Expandable: true},
			{Name: "src", Kind: fluent.FileItemFolder, IsDir: true, Depth: 2},
		}),
		fluent.FileListOnToggle(func(i int) { toggled = i }),
		fluent.FileListOnSelect(func(i int) { selected = i }),
	)
	commit(t, win)
	rect := layoutOf(t, view.Element())
	// Click chevron zone of the first row.
	x := rect.X + 12
	y := rect.Y + 16
	_ = win.InjectPointer(wenyi.PointerDown, x, y, 1)
	_ = win.InjectPointer(wenyi.PointerUp, x, y, 1)
	commit(t, win)
	if toggled != 0 {
		t.Fatalf("toggle callback = %d, want 0", toggled)
	}
	// Select second row body.
	_ = win.InjectPointer(wenyi.PointerDown, rect.X+120, rect.Y+32+16, 1)
	_ = win.InjectPointer(wenyi.PointerUp, rect.X+120, rect.Y+32+16, 1)
	commit(t, win)
	if selected != 1 || view.SelectedIndex() != 1 {
		t.Fatalf("tree selection=%d selectedIndex=%d want 1", selected, view.SelectedIndex())
	}
}
