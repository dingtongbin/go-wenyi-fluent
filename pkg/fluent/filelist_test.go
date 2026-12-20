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
