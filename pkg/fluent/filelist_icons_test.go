// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
)

func TestFileListViewFolderAndGenericFileIcons(t *testing.T) {
	app := newTestApp(t, 620, 380)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 620, 380)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16))
	view := kit.FileListView(col,
		fluent.FileListWidth(540),
		fluent.FileListHeight(280),
		fluent.FileListItems([]fluent.FileListItem{
			{Name: "docs", Type: "文件夹", Kind: fluent.FileItemFolder, IsDir: true},
			{Name: "archive.zip", Type: "ZIP 归档", Kind: fluent.FileItemArchive},
			{Name: "photo.png", Type: "图片", Kind: fluent.FileItemImage},
			{Name: "notes.txt", Type: "文本文件", Kind: fluent.FileItemText},
			{Name: "blob.bin", Type: "文件", Kind: fluent.FileItemFile},
		}),
	)
	commit(t, win)
	rect := layoutOf(t, view.Element())
	img := capture(t, win)

	iconPatch := func(row int) [18 * 18]struct{ r, g, b, a uint8 } {
		var patch [18 * 18]struct{ r, g, b, a uint8 }
		x0 := int(rect.X) + 9
		y0 := int(rect.Y) + 32 + row*32 + 7
		idx := 0
		for dy := 0; dy < 18; dy++ {
			for dx := 0; dx < 18; dx++ {
				c := img.at(x0+dx, y0+dy)
				patch[idx] = struct{ r, g, b, a uint8 }{c.R, c.G, c.B, c.A}
				idx++
			}
		}
		return patch
	}

	folderPatch := iconPatch(0)
	generic := iconPatch(1)
	if folderPatch == generic {
		t.Fatal("folder icon patch matches generic file icon patch")
	}
	for row := 2; row <= 4; row++ {
		if got := iconPatch(row); got != generic {
			t.Fatalf("row %d non-folder icon differs from generic file icon (legacy kinds must not classify icons)", row)
		}
	}
	// Both patches must contain pixels that differ from the surrounding row
	// background; an empty draw or clipped-away texture would fail.
	bg := img.at(int(rect.X)+9, int(rect.Y)+32+7)
	nonBackground := func(patch [18 * 18]struct{ r, g, b, a uint8 }) int {
		count := 0
		for _, p := range patch {
			if p.r != bg.R || p.g != bg.G || p.b != bg.B {
				count++
			}
		}
		return count
	}
	if nonBackground(folderPatch) < 40 || nonBackground(generic) < 40 {
		t.Fatalf("icon patches look empty: folder=%d file=%d", nonBackground(folderPatch), nonBackground(generic))
	}
}
