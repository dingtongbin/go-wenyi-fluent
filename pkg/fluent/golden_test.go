// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// Golden screenshot policy. Baselines are captured with the deterministic
// headless software renderer at 1x scale, 720x520, bundled vector icons and
// fixed Windows Segoe UI fonts. Pixel comparison allows small channel noise
// while still catching layout, color, focus and density regressions.
const (
	goldenWidth             = 720
	goldenHeight            = 520
	goldenMaxChannelDelta   = 2
	goldenMeanChannelError  = 0.05
	goldenUpdateEnv         = "WENYI_GOLDEN_UPDATE"
	goldenBaselineDirectory = "testdata/golden"
)

type goldenScene struct {
	Name         string
	Palette      fluent.Palette
	Density      fluent.Density
	HighContrast bool
	Build        func(t *testing.T, kit *fluent.Kit, root *wenyi.Element)
	PostCommit   func(t *testing.T, kit *fluent.Kit, win *wenyi.Window)
}

func goldenFontDir(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("golden baselines require fixed Windows Segoe UI fonts; see docs/golden-tests.md")
	}
	windir := os.Getenv("WINDIR")
	if windir == "" {
		windir = `C:\Windows`
	}
	fontDir := filepath.Join(windir, "Fonts")
	for _, name := range []string{"SegUIVar.ttf", "seguisb.ttf", "segoeuib.ttf"} {
		if info, err := os.Stat(filepath.Join(fontDir, name)); err != nil || info.IsDir() || info.Size() == 0 {
			t.Skipf("golden baselines require Windows font %s in %s; see docs/golden-tests.md", name, fontDir)
		}
	}
	lib := libraryPath()
	if lib == "" {
		t.Skip("golden baselines require the wenyi shared library; see docs/golden-tests.md")
	}
	if info, err := os.Stat(lib); err != nil || info.IsDir() || info.Size() == 0 {
		t.Skipf("golden baselines require wenyi library %s; see docs/golden-tests.md", lib)
	}
	return fontDir
}

func newGoldenKit(palette fluent.Palette, density fluent.Density, highContrast bool, fontDir string) *fluent.Kit {
	var design fluent.Design
	if highContrast {
		design = fluent.HighContrastDesign()
	} else {
		design = fluent.WinUIDesign(palette)
	}
	design.Metrics = fluent.MetricsForDensity(density)
	design.Icons.UseVectors = true
	design.Fonts = fluent.FontSpec{
		RegularSources: []fluent.FontSource{
			{Name: "SegUIVar.ttf", Path: filepath.Join(fontDir, "SegUIVar.ttf")},
		},
		SemiboldSources: []fluent.FontSource{
			{Name: "seguisb.ttf", Path: filepath.Join(fontDir, "seguisb.ttf")},
		},
		BoldSources: []fluent.FontSource{
			{Name: "segoeuib.ttf", Path: filepath.Join(fontDir, "segoeuib.ttf")},
		},
		RegularFiles:  []string{"SegUIVar.ttf", "segoeui.ttf"},
		SemiboldFiles: []string{"seguisb.ttf"},
		BoldFiles:     []string{"segoeuib.ttf"},
	}
	return fluent.New(fluent.WithDesign(design))
}

func goldenControlsScene(t *testing.T, kit *fluent.Kit, root *wenyi.Element) {
	t.Helper()
	p := kit.Palette()
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	kit.Text(col, "Fluent 2 Golden Controls", fluent.Title2, fluent.TextColor(p.Foreground1))

	row1 := kit.Row(col, fluent.Gap(8), fluent.AlignItems(wenyi.AlignCenter))
	kit.Button(row1, "Primary", fluent.ButtonPrimary, fluent.DebugName("golden.button.primary"))
	kit.Button(row1, "Secondary", fluent.ButtonSecondary)
	kit.Button(row1, "Subtle", fluent.ButtonSubtle)
	kit.Button(row1, "Outline", fluent.ButtonOutline)
	kit.Button(row1, "Transparent", fluent.ButtonTransparent)
	kit.IconButton(row1, fluent.IconAdd, fluent.ButtonSubtle, fluent.DebugName("golden.button.icon"))
	kit.Button(row1, "Disabled", fluent.ButtonPrimary, fluent.Disabled())

	row2 := kit.Row(col, fluent.Gap(8), fluent.AlignItems(wenyi.AlignCenter))
	kit.TextBox(row2, "Hello Fluent", fluent.Width(170), fluent.DebugName("golden.textbox"))
	kit.SearchBox(row2, "Search", fluent.Width(180), fluent.DebugName("golden.searchbox"))
	kit.NumberBox(row2, 42, fluent.Width(140), fluent.DebugName("golden.numberbox"))
	kit.Badge(row2, "12", fluent.BadgeBrand, fluent.BadgeTint)
	kit.Avatar(row2, "Ada")
	kit.PresenceBadge(row2, fluent.PresenceAvailable)

	row3 := kit.Row(col, fluent.Gap(12), fluent.AlignItems(wenyi.AlignCenter))
	kit.Checkbox(row3, "Checked", true, fluent.DebugName("golden.checkbox.checked"))
	kit.Checkbox(row3, "Unchecked", false)
	kit.Radio(row3, "Selected", true, fluent.DebugName("golden.radio.selected"))
	kit.Radio(row3, "Other", false)
	kit.Switch(row3, "On", true, fluent.DebugName("golden.switch.on"))
	kit.Switch(row3, "Off", false)

	row4 := kit.Row(col, fluent.Gap(12), fluent.AlignItems(wenyi.AlignCenter))
	kit.Slider(row4, 40, fluent.Width(140), fluent.DebugName("golden.slider"))
	kit.ProgressBar(row4, 0.65, fluent.Width(140), fluent.DebugName("golden.progress"))
	kit.Rating(row4, 3)
	kit.Tag(row4, "Fluent")
	kit.HyperlinkButton(row4, "Learn more", fluent.Icon(fluent.IconLink))

	row5 := kit.Row(col, fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	kit.TextArea(row5, "Multi-line notes\nsecond line", fluent.Width(320), fluent.Height(72),
		fluent.DebugName("golden.textarea"))
	side := kit.Column(row5, fluent.Width(340), fluent.Gap(8))
	kit.InfoBar(side, "Saved", "All changes stored.", fluent.InfoBarSuccess,
		fluent.Dismissible(), fluent.Width(340), fluent.DebugName("golden.infobar"))
	kit.Field(side, "Display name", func(slot *wenyi.Element) {
		kit.TextBox(slot, "Ada Lovelace", fluent.Width(240))
	}, fluent.Hint("Shown on your profile"))

	row6 := kit.Row(col, fluent.Gap(12), fluent.AlignItems(wenyi.AlignCenter))
	kit.Persona(row6, "Ada Lovelace", "Engineering", fluent.DebugName("golden.persona"))
	kit.Icon(row6, fluent.IconSettings)
	kit.Avatar(row6, "Grace")
	kit.Badge(row6, "New", fluent.BadgeBrand)
	kit.Tag(row6, "WinUI 3")
	kit.ToggleButton(row6, "Toggle", fluent.Icon(fluent.IconCheckmark))
}

func goldenCollectionsScene(t *testing.T, kit *fluent.Kit, root *wenyi.Element) {
	t.Helper()
	p := kit.Palette()
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	kit.Text(col, "Fluent 2 Golden Collections", fluent.Title2, fluent.TextColor(p.Foreground1))

	kit.Tabs(col, []fluent.TabItem{
		{Label: "Preview", Icon: fluent.IconDocument, Content: func(panel *wenyi.Element) {
			kit.Text(panel, "Preview panel content", fluent.Body1)
		}},
		{Label: "Details", Content: func(panel *wenyi.Element) {
			kit.Text(panel, "Details panel content", fluent.Body1)
		}},
		{Label: "Activity", Content: func(panel *wenyi.Element) {
			kit.Text(panel, "Activity panel content", fluent.Body1)
		}},
	}, fluent.SelectTab(0), fluent.Width(688), fluent.DebugName("golden.tabs"))

	kit.ListView(col, fluent.Items("Alpha", "Beta", "Gamma"),
		fluent.SelectItem(1), fluent.Width(688), fluent.Height(70), fluent.DebugName("golden.listview"))
	kit.FileListView(col, fluent.FileListItems([]fluent.FileListItem{
		{Name: "report.docx", Size: "24 KB", Type: "Document", Modified: "Today"},
		{Name: "notes.txt", Size: "2 KB", Type: "Text", Modified: "Yesterday"},
	}), fluent.FileListWidth(688), fluent.FileListHeight(96), fluent.DebugName("golden.filelist"))

	kit.DataGrid(col,
		fluent.DataGridColumns(
			fluent.DataGridColumn{ID: "name", Header: "Name", Width: 260, Sortable: true},
			fluent.DataGridColumn{ID: "size", Header: "Size", Width: 140, Align: wenyi.AlignEnd},
			fluent.DataGridColumn{ID: "status", Header: "Status", Width: 180},
		),
		fluent.DataGridRows(
			[]string{"report.docx", "24 KB", "Synced"},
			[]string{"notes.txt", "2 KB", "Synced"},
		),
		fluent.Width(688), fluent.Height(100), fluent.DebugName("golden.datagrid"))

	kit.InfoBar(col, "Sync complete", "All files are up to date.", fluent.InfoBarSuccess,
		fluent.Dismissible(), fluent.Width(688), fluent.DebugName("golden.collections.infobar"))
}

func goldenDialogScene(t *testing.T, kit *fluent.Kit, root *wenyi.Element) {
	t.Helper()
	p := kit.Palette()
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))
	kit.Text(col, "Fluent 2 Golden Dialog", fluent.Title2, fluent.TextColor(p.Foreground1))
	kit.Button(col, "Open dialog", fluent.ButtonSecondary)
	kit.Text(col, "Background content stays behind the modal scrim.", fluent.Body1, fluent.TextColor(p.Foreground2))
	kit.ContentDialog(root, "Delete file?", "This action removes the selected file from the workspace.",
		fluent.DialogOpen(true),
		fluent.DialogBody(func(body *wenyi.Element) {
			kit.Text(body, "Choose how to continue.", fluent.Body1)
			kit.Field(body, "File name", func(slot *wenyi.Element) {
				kit.TextBox(slot, "report.docx", fluent.Width(280))
			})
			kit.Checkbox(body, "Keep a backup", true)
		}),
		fluent.ConfirmLabel("Delete"), fluent.CancelLabel("Cancel"),
		fluent.DebugName("golden.dialog"))
}

func goldenTooltipScene(t *testing.T, kit *fluent.Kit, root *wenyi.Element) []*wenyi.Element {
	t.Helper()
	p := kit.Palette()
	col := kit.Column(root, fluent.Padding(24), fluent.Gap(16), fluent.AlignItems(wenyi.AlignStart))
	kit.Text(col, "Fluent 2 Golden Tooltip", fluent.Title2, fluent.TextColor(p.Foreground1))
	row := kit.Row(col, fluent.Gap(12), fluent.AlignItems(wenyi.AlignCenter))
	anchor := kit.Button(row, "Hover or focus", fluent.ButtonPrimary, fluent.DebugName("golden.tooltip.anchor"))
	anchor2 := kit.Button(row, "Inverted tip", fluent.ButtonSecondary, fluent.DebugName("golden.tooltip.anchor2"))
	tip := kit.Tooltip(root, "Helpful tooltip", fluent.Anchor(anchor), fluent.DebugName("golden.tooltip"))
	tip2 := kit.Tooltip(root, "Inverted tooltip", fluent.Anchor(anchor2), fluent.Inverted(), fluent.DebugName("golden.tooltip.inverted"))
	kit.Text(col, "Tooltip overlays are positioned from the anchor rect.", fluent.Body1, fluent.TextColor(p.Foreground2))
	return []*wenyi.Element{tip, tip2}
}

func goldenTooltipSceneEntry(name string, palette fluent.Palette) goldenScene {
	var tips []*wenyi.Element
	return goldenScene{
		Name: name, Palette: palette, Density: fluent.ComfortableDensity,
		Build: func(t *testing.T, kit *fluent.Kit, root *wenyi.Element) {
			tips = goldenTooltipScene(t, kit, root)
		},
		PostCommit: func(t *testing.T, kit *fluent.Kit, win *wenyi.Window) {
			t.Helper()
			if len(tips) != 2 {
				t.Fatalf("tooltip scene built %d tooltips, want 2", len(tips))
			}
			for _, tip := range tips {
				if tip == nil || !tip.Valid() {
					t.Fatalf("tooltip missing")
				}
				if err := tip.SetOpen(true); err != nil {
					t.Fatalf("tooltip SetOpen: %v", err)
				}
			}
		},
	}
}

func goldenScrollbarsScene(t *testing.T, kit *fluent.Kit, root *wenyi.Element) {
	t.Helper()
	p := kit.Palette()
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	kit.Text(col, "Fluent 2 Golden Scrollbars", fluent.Title2, fluent.TextColor(p.Foreground1))
	row := kit.Row(col, fluent.Gap(16), fluent.AlignItems(wenyi.AlignStart))
	kit.ScrollArea(row,
		fluent.ScrollAreaWidth(260), fluent.ScrollAreaHeight(140),
		fluent.ScrollAreaContent(func(content *wenyi.Element) {
			for i := 0; i < 12; i++ {
				kit.Text(content, fmt.Sprintf("Scroll row %02d", i+1), fluent.Body1)
			}
		}),
		fluent.DebugName("golden.scrollarea.vertical"))
	barHost := kit.Column(row, fluent.Width(12), fluent.Height(140))
	kit.ScrollBar(barHost,
		fluent.ScrollBarValue(0.35), fluent.ScrollBarMin(0), fluent.ScrollBarMax(1),
		fluent.DebugName("golden.scrollbar.vertical"))
	kit.ScrollArea(col,
		fluent.ScrollAreaHorizontal(true), fluent.ScrollAreaWidth(480), fluent.ScrollAreaHeight(64),
		fluent.ScrollAreaContent(func(content *wenyi.Element) {
			items := kit.Row(content, fluent.Gap(8), fluent.Width(900), fluent.Height(32))
			for i := 0; i < 8; i++ {
				kit.Button(items, fmt.Sprintf("Item %d", i+1), fluent.Width(96))
			}
		}),
		fluent.DebugName("golden.scrollarea.horizontal"))
	horizontalHost := kit.Column(col, fluent.Width(480))
	kit.ScrollBar(horizontalHost,
		fluent.ScrollBarHorizontal(true), fluent.ScrollBarValue(0.6), fluent.ScrollBarMin(0), fluent.ScrollBarMax(1),
		fluent.DebugName("golden.scrollbar.horizontal"))
}

func goldenShowcaseScene(t *testing.T, kit *fluent.Kit, root *wenyi.Element) {
	t.Helper()
	p := kit.Palette()
	col := kit.Column(root, fluent.Padding(14), fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	kit.Text(col, "Fluent 2 Golden Showcase", fluent.Title2, fluent.TextColor(p.Foreground1))

	row1 := kit.Row(col, fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
	kit.DataGrid(row1,
		fluent.DataGridColumns(
			fluent.DataGridColumn{ID: "name", Header: "Name", Width: 150, Sortable: true, Resizable: true, Reorderable: true},
			fluent.DataGridColumn{ID: "team", Header: "Team", Width: 90, Resizable: true, Reorderable: true},
			fluent.DataGridColumn{ID: "status", Header: "Status", Width: 96},
		),
		fluent.DataGridRows(
			[]string{"Item 01", "Team 1", "Active"},
			[]string{"Item 02", "Team 2", "Blocked"},
			[]string{"Item 03", "Team 3", "Active"},
			[]string{"Item 04", "Team 4", "Active"},
		),
		fluent.DataGridSelectedRow(0), fluent.Width(344), fluent.Height(110),
		fluent.DebugName("golden.showcase.grid"))
	kit.TreeView(row1,
		fluent.TreeViewNodes(
			fluent.TreeNode{ID: "root", Label: "Workspace", Icon: fluent.IconFolder, Expanded: true, Children: []fluent.TreeNode{
				{ID: "leaf-1", Label: "Item 01", Icon: fluent.IconDocument, Badge: "2"},
				{ID: "disabled", Label: "Disabled row", Disabled: true},
				{ID: "lazy", Label: "Lazy folder", Icon: fluent.IconFolder, Lazy: true},
			}},
		),
		fluent.Width(344), fluent.Height(110), fluent.DebugName("golden.showcase.tree"))

	row2 := kit.Row(col, fluent.Gap(8), fluent.AlignItems(wenyi.AlignCenter))
	kit.Breadcrumb(row2,
		fluent.BreadcrumbItems(
			fluent.BreadcrumbItem{Label: "Home", Icon: fluent.IconHome},
			fluent.BreadcrumbItem{Label: "Documents", Icon: fluent.IconFolder},
			fluent.BreadcrumbItem{Label: "Design"},
			fluent.BreadcrumbItem{Label: "Reports"},
			fluent.BreadcrumbItem{Label: "Annual report"},
		),
		fluent.Width(344), fluent.DebugName("golden.showcase.breadcrumb"))
	kit.CommandBar(row2,
		fluent.CommandBarItems(
			fluent.CommandBarItem{ID: "save", Label: "Save", Icon: fluent.IconSave, Primary: true},
			fluent.CommandBarItem{ID: "edit", Label: "Edit", Icon: fluent.IconEdit},
			fluent.CommandBarItem{ID: "delete", Label: "Delete", Icon: fluent.IconDelete, Secondary: true},
		),
		fluent.Width(344), fluent.DebugName("golden.showcase.commandbar"))

	row3 := kit.Row(col, fluent.Gap(10), fluent.AlignItems(wenyi.AlignCenter))
	kit.Dropdown(row3,
		fluent.DropdownItems(fluent.DropdownItem{Label: "Option A"}, fluent.DropdownItem{Label: "Option B"}),
		fluent.DropdownSelected(0), fluent.Width(160), fluent.DebugName("golden.showcase.dropdown"))
	kit.NumberBox(row3, 42, fluent.Width(130), fluent.Min(0), fluent.Max(100), fluent.DebugName("golden.showcase.number"))
	kit.Rating(row3, 3, fluent.RatingMax(5), fluent.DebugName("golden.showcase.rating"))
	kit.Badge(row3, "3", fluent.BadgeBrand, fluent.BadgeTint)
	kit.Avatar(row3, "Ada")
	kit.PresenceBadge(row3, fluent.PresenceAvailable)
	kit.Tag(row3, "Fluent 2")

	rows := make([]fluent.ListViewRow, 4)
	for i := range rows {
		idx := i
		rows[i] = fluent.ListViewRow{
			ID:        fmt.Sprintf("row-%d", i),
			Text:      fmt.Sprintf("Item %02d", i+1),
			Secondary: fmt.Sprintf("Secondary line %02d", i+1),
			Icon:      fluent.IconDocument,
			Disabled:  i == 2,
			Trailing: func(host *wenyi.Element) {
				kit.Badge(host, fmt.Sprintf("%d", idx+1), fluent.BadgeBrand, fluent.BadgeTint)
			},
		}
	}
	kit.ListView(col, fluent.ListViewRows(rows...), fluent.Width(688), fluent.Height(96),
		fluent.DebugName("golden.showcase.list"))

	row5 := kit.Row(col, fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))
	kit.Expander(row5, "Expander details", fluent.Width(300), fluent.Expanded(true),
		fluent.ExpanderBody(func(body *wenyi.Element) {
			kit.Text(body, "Expander body content", fluent.Body1, fluent.TextColor(p.Foreground2))
		}), fluent.DebugName("golden.showcase.expander"))
	for _, level := range []int{4, 16} {
		surface := kit.Surface(row5, fluent.Width(160), fluent.Padding(fluent.SpacingM), fluent.Gap(0),
			fluent.Radius(fluent.RadiusLarge), fluent.Background(p.Background2), fluent.Elevation(level))
		kit.Text(surface, fmt.Sprintf("Surface elevation %d", level), fluent.Caption2, fluent.TextColor(p.Foreground2))
	}
}

func goldenScenes() []goldenScene {
	light := fluent.LightPalette()
	dark := fluent.DarkPalette()
	return []goldenScene{
		{Name: "controls_light", Palette: light, Density: fluent.ComfortableDensity, Build: goldenControlsScene},
		{Name: "controls_dark", Palette: dark, Density: fluent.ComfortableDensity, Build: goldenControlsScene},
		{Name: "controls_compact", Palette: light, Density: fluent.CompactDensity, Build: goldenControlsScene},
		{Name: "controls_high_contrast", Palette: light, Density: fluent.ComfortableDensity, HighContrast: true, Build: goldenControlsScene},
		{Name: "collections_light", Palette: light, Density: fluent.ComfortableDensity, Build: goldenCollectionsScene},
		{Name: "collections_dark", Palette: dark, Density: fluent.ComfortableDensity, Build: goldenCollectionsScene},
		{Name: "collections_compact", Palette: light, Density: fluent.CompactDensity, Build: goldenCollectionsScene},
		{Name: "collections_high_contrast", Palette: light, Density: fluent.ComfortableDensity, HighContrast: true, Build: goldenCollectionsScene},
		{Name: "dialog_light", Palette: light, Density: fluent.ComfortableDensity, Build: goldenDialogScene},
		{Name: "dialog_dark", Palette: dark, Density: fluent.ComfortableDensity, Build: goldenDialogScene},
		goldenTooltipSceneEntry("tooltip_light", light),
		goldenTooltipSceneEntry("tooltip_dark", dark),
		{Name: "scrollbars_light", Palette: light, Density: fluent.ComfortableDensity, Build: goldenScrollbarsScene},
		{Name: "scrollbars_dark", Palette: dark, Density: fluent.ComfortableDensity, Build: goldenScrollbarsScene},
		{Name: "scrollbars_compact", Palette: light, Density: fluent.CompactDensity, Build: goldenScrollbarsScene},
		{Name: "scrollbars_high_contrast", Palette: light, Density: fluent.ComfortableDensity, HighContrast: true, Build: goldenScrollbarsScene},
		{Name: "showcase_light", Palette: light, Density: fluent.ComfortableDensity, Build: goldenShowcaseScene},
		{Name: "showcase_dark", Palette: dark, Density: fluent.ComfortableDensity, Build: goldenShowcaseScene},
	}
}

func renderGoldenScene(t *testing.T, scene goldenScene, fontDir string) *image.NRGBA {
	t.Helper()
	app, err := wenyi.NewApp(wenyi.AppOptions{
		Width:        goldenWidth,
		Height:       goldenHeight,
		Headless:     true,
		Renderer:     wenyi.RendererSoftware,
		ContentScale: 1,
		LibraryPath:  libraryPath(),
	})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	t.Cleanup(app.Close)
	kit := newGoldenKit(scene.Palette, scene.Density, scene.HighContrast, fontDir)
	if err := app.Use(kit); err != nil {
		t.Fatalf("app.Use: %v", err)
	}
	loaded := strings.Join(kit.LoadedFontVariants(), ",")
	for _, want := range []string{"regular=SegUIVar.ttf", "semibold=seguisb.ttf", "bold=segoeuib.ttf"} {
		if !strings.Contains(loaded, want) {
			t.Skipf("fixed golden font %s unavailable (loaded: %s); see docs/golden-tests.md", want, loaded)
		}
	}
	win, err := app.NewWindow(wenyi.WindowOptions{
		Title: "fluent-golden", Width: goldenWidth, Height: goldenHeight, Show: true,
	})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	root := win.Root()
	if err := root.SetStyle(wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).HeightPercent(100).
		Padding(0).Gap(0).
		Background(kit.Palette().Background2)); err != nil {
		t.Fatalf("root SetStyle: %v", err)
	}
	scene.Build(t, kit, root)
	commit(t, win)
	if scene.PostCommit != nil {
		scene.PostCommit(t, kit, win)
	}
	// Fixed frame count: commit three times so layout, overlays and focus
	// rings settle deterministically before capture.
	commit(t, win)
	commit(t, win)
	captured, err := win.CaptureImage()
	if err != nil {
		t.Fatalf("CaptureImage: %v", err)
	}
	defer captured.Close()
	data, w, h, stride := captured.Data()
	if w != goldenWidth || h != goldenHeight {
		t.Fatalf("capture size = %dx%d, want %dx%d", w, h, goldenWidth, goldenHeight)
	}
	if stride < w*4 {
		t.Fatalf("capture stride = %d, want >= %d", stride, w*4)
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		copy(img.Pix[y*img.Stride:(y+1)*img.Stride], data[y*stride:y*stride+w*4])
	}
	return img
}

func encodeGoldenPNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

func decodeGoldenPNG(t *testing.T, path string) *image.NRGBA {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open golden %s: %v", path, err)
	}
	defer file.Close()
	img, err := png.Decode(file)
	if err != nil {
		t.Fatalf("decode golden %s: %v", path, err)
	}
	dst := image.NewNRGBA(img.Bounds())
	draw.Draw(dst, dst.Bounds(), img, img.Bounds().Min, draw.Src)
	return dst
}

func writeGoldenFailureArtifacts(t *testing.T, name string, actual, expected *image.NRGBA) (actualPath, diffPath string) {
	t.Helper()
	dir := filepath.Join(goldenBaselineDirectory, "failures")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("create golden failure dir: %v", err)
	}
	actualPath = filepath.Join(dir, name+".actual.png")
	if err := os.WriteFile(actualPath, encodeGoldenPNG(t, actual), 0o644); err != nil {
		t.Fatalf("write actual golden image: %v", err)
	}
	diff := image.NewNRGBA(actual.Bounds())
	for y := 0; y < actual.Bounds().Dy(); y++ {
		for x := 0; x < actual.Bounds().Dx(); x++ {
			ai := actual.PixOffset(x, y)
			ei := expected.PixOffset(x, y)
			changed := actual.Pix[ai] != expected.Pix[ei] ||
				actual.Pix[ai+1] != expected.Pix[ei+1] ||
				actual.Pix[ai+2] != expected.Pix[ei+2] ||
				actual.Pix[ai+3] != expected.Pix[ei+3]
			if changed {
				diff.Pix[ai] = 255
				diff.Pix[ai+1] = 0
				diff.Pix[ai+2] = 255
				diff.Pix[ai+3] = 255
			} else {
				diff.Pix[ai] = expected.Pix[ei] / 4
				diff.Pix[ai+1] = expected.Pix[ei+1] / 4
				diff.Pix[ai+2] = expected.Pix[ei+2] / 4
				diff.Pix[ai+3] = 255
			}
		}
	}
	diffPath = filepath.Join(dir, name+".diff.png")
	if err := os.WriteFile(diffPath, encodeGoldenPNG(t, diff), 0o644); err != nil {
		t.Fatalf("write diff golden image: %v", err)
	}
	return actualPath, diffPath
}

func TestGoldenScreenshots(t *testing.T) {
	fontDir := goldenFontDir(t)
	update := os.Getenv(goldenUpdateEnv) == "1"
	for _, scene := range goldenScenes() {
		scene := scene
		t.Run(scene.Name, func(t *testing.T) {
			actual := renderGoldenScene(t, scene, fontDir)
			baselinePath := filepath.Join(goldenBaselineDirectory, scene.Name+".png")
			if update {
				if err := os.MkdirAll(goldenBaselineDirectory, 0o755); err != nil {
					t.Fatalf("create golden dir: %v", err)
				}
				if err := os.WriteFile(baselinePath, encodeGoldenPNG(t, actual), 0o644); err != nil {
					t.Fatalf("write baseline %s: %v", baselinePath, err)
				}
				t.Logf("updated golden baseline %s (%dx%d)", baselinePath, actual.Bounds().Dx(), actual.Bounds().Dy())
				return
			}
			if _, err := os.Stat(baselinePath); err != nil {
				actualPath, _ := writeGoldenFailureArtifacts(t, scene.Name, actual, actual)
				t.Fatalf("golden baseline %s missing; wrote actual %s; refresh with %s=1 go test ./pkg/fluent -run TestGoldenScreenshots -count=1",
					baselinePath, actualPath, goldenUpdateEnv)
			}
			expected := decodeGoldenPNG(t, baselinePath)
			if actual.Bounds() != expected.Bounds() {
				t.Fatalf("golden %s size = %v, want %v", scene.Name, actual.Bounds(), expected.Bounds())
			}
			var maxDelta int
			var sumDelta float64
			pixels := actual.Bounds().Dx() * actual.Bounds().Dy()
			for y := 0; y < actual.Bounds().Dy(); y++ {
				for x := 0; x < actual.Bounds().Dx(); x++ {
					i := actual.PixOffset(x, y)
					for c := 0; c < 4; c++ {
						d := int(actual.Pix[i+c]) - int(expected.Pix[i+c])
						if d < 0 {
							d = -d
						}
						if d > maxDelta {
							maxDelta = d
						}
						sumDelta += float64(d)
					}
				}
			}
			mean := sumDelta / float64(pixels*4)
			if maxDelta > goldenMaxChannelDelta || mean > goldenMeanChannelError {
				actualPath, diffPath := writeGoldenFailureArtifacts(t, scene.Name, actual, expected)
				t.Fatalf("golden %s mismatch: max channel delta=%d (limit %d), mean channel error=%.4f (limit %.4f); actual=%s diff=%s baseline=%s; refresh with %s=1 go test ./pkg/fluent -run TestGoldenScreenshots -count=1",
					scene.Name, maxDelta, goldenMaxChannelDelta, mean, goldenMeanChannelError,
					actualPath, diffPath, baselinePath, goldenUpdateEnv)
			}
			if math.IsNaN(mean) {
				t.Fatalf("golden %s produced NaN mean error", scene.Name)
			}
		})
	}
}

func TestGoldenScreenshotsDeterministicRepeat(t *testing.T) {
	fontDir := goldenFontDir(t)
	scene := goldenScenes()[0]
	first := renderGoldenScene(t, scene, fontDir)
	second := renderGoldenScene(t, scene, fontDir)
	if !bytes.Equal(encodeGoldenPNG(t, first), encodeGoldenPNG(t, second)) {
		t.Fatalf("golden scene %s is not byte-deterministic across repeated headless runs", scene.Name)
	}
}
