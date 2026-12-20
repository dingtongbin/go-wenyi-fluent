// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"math"
	"strings"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func expectedIconText(kit *fluent.Kit, name fluent.IconName, fallback string) string {
	file := strings.ToLower(kit.LoadedIconFont())
	if file == "" || strings.Contains(file, "seguisym") {
		return fallback
	}
	switch name {
	case fluent.IconAdd:
		return string(rune(0xE710))
	case fluent.IconEdit:
		return string(rune(0xE70F))
	case fluent.IconMore:
		return string(rune(0xE712))
	case fluent.IconSettings:
		return string(rune(0xE713))
	}
	return fallback
}

func nodeRect(n map[string]any) wenyi.Rect { return nodeLayout(n) }

func unionRect(a, b wenyi.Rect) wenyi.Rect {
	x0 := float32(math.Min(float64(a.X), float64(b.X)))
	y0 := float32(math.Min(float64(a.Y), float64(b.Y)))
	x1 := float32(math.Max(float64(a.X+a.W), float64(b.X+b.W)))
	y1 := float32(math.Max(float64(a.Y+a.H), float64(b.Y+b.H)))
	return wenyi.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

func near(a, b float64, tol float64) bool { return math.Abs(a-b) <= tol }

func TestDesignSharedControlGeometryRamp(t *testing.T) {
	app := newTestApp(t, 900, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	d := kit.Design()
	if d.Palette != fluent.LightPalette() {
		t.Fatalf("default design palette = %v, want LightPalette", d.Palette.Name)
	}
	if d.Metrics.Button.Sizes.Medium.Height != 32 || d.Metrics.Input.Sizes.Medium.Height != 32 {
		t.Fatalf("default design metrics do not use the 32px medium control ramp")
	}
	win := newTestWindow(t, app, 900, 520)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))

	buildRow := func(size fluent.Size) map[string]*wenyi.Element {
		row := kit.Row(col, fluent.Gap(12), fluent.AlignItems(wenyi.AlignCenter))
		els := map[string]*wenyi.Element{}
		var sizeOpts []fluent.ButtonOption
		if size != "" {
			sizeOpts = append(sizeOpts, size)
		}
		els["button"] = kit.Button(row, "Button", sizeOpts...)
		switch size {
		case fluent.SizeSmall:
			els["textbox"] = kit.TextBox(row, "value", fluent.SizeSmall, fluent.Width(140))
			els["checkbox"] = kit.Checkbox(row, "Check", true, fluent.SizeSmall)
			els["radio"] = kit.Radio(row, "Radio", true, fluent.SizeSmall)
			els["switch"] = kit.Switch(row, "Switch", true, fluent.SizeSmall)
			els["slider"] = kit.Slider(row, 40, fluent.SizeSmall, fluent.Width(140))
		case fluent.SizeLarge:
			els["textbox"] = kit.TextBox(row, "value", fluent.SizeLarge, fluent.Width(160))
			els["checkbox"] = kit.Checkbox(row, "Check", true, fluent.SizeLarge)
			els["radio"] = kit.Radio(row, "Radio", true, fluent.SizeLarge)
			els["switch"] = kit.Switch(row, "Switch", true, fluent.SizeLarge)
			els["slider"] = kit.Slider(row, 40, fluent.SizeLarge, fluent.Width(160))
		default:
			els["textbox"] = kit.TextBox(row, "value", fluent.Width(150))
			els["checkbox"] = kit.Checkbox(row, "Check", true)
			els["radio"] = kit.Radio(row, "Radio", true)
			els["switch"] = kit.Switch(row, "Switch", true)
			els["slider"] = kit.Slider(row, 40, fluent.Width(150))
		}
		return els
	}
	small := buildRow(fluent.SizeSmall)
	medium := buildRow("")
	large := buildRow(fluent.SizeLarge)
	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	for name, el := range small {
		if h := layoutOf(t, el).H; h != 24 {
			t.Errorf("small %s height = %v, want 24", name, h)
		}
	}
	for name, el := range medium {
		if h := layoutOf(t, el).H; h != 32 {
			t.Errorf("medium %s height = %v, want 32", name, h)
		}
	}
	for name, el := range large {
		if h := layoutOf(t, el).H; h != 40 {
			t.Errorf("large %s height = %v, want 40", name, h)
		}
	}
	// Shared heights also match y-centers inside a center-aligned row.
	rowCenter := layoutOf(t, medium["button"]).Y + 16
	for name, el := range medium {
		r := layoutOf(t, el)
		if !near(float64(r.Y+r.H/2), float64(rowCenter), 0.6) {
			t.Errorf("medium %s vertical center = %v, want %v", name, r.Y+r.H/2, rowCenter)
		}
	}
}

func TestExplicitDesignCustomMetricsPerKit(t *testing.T) {
	app := newTestApp(t, 560, 260)
	design := fluent.WinUIDesign(fluent.LightPalette())
	design.Metrics.Button.Sizes.Medium.Height = 36
	design.Metrics.Button.Sizes.Medium.PaddingV = 6
	custom := fluent.New(fluent.WithDesign(design))
	if err := app.Use(custom); err != nil {
		t.Fatal(err)
	}
	if got := custom.Design(); got.Metrics.Button.Sizes.Medium.Height != 36 {
		t.Fatalf("custom design height = %v, want 36", got.Metrics.Button.Sizes.Medium.Height)
	}
	win := newTestWindow(t, app, 560, 260)
	root := resetRoot(t, win, custom.Palette().Background2)
	row := custom.Row(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignCenter))
	btn := custom.Button(row, "Custom", fluent.ButtonPrimary)
	box := custom.TextBox(row, "Value", fluent.Width(150))
	commit(t, win)
	if h := layoutOf(t, btn).H; h != 36 {
		t.Errorf("custom button height = %v, want 36", h)
	}
	if h := layoutOf(t, box).H; h != 32 {
		t.Errorf("shared medium textbox height = %v, want 32", h)
	}
	// The original design value was copied at New; mutating caller data later
	// or calling Design() cannot change the Kit.
	design.Metrics.Button.Sizes.Medium.Height = 80
	got := custom.Design()
	got.Metrics.Button.Sizes.Medium.Height = 90
	if again := custom.Design(); again.Metrics.Button.Sizes.Medium.Height != 36 {
		t.Errorf("kit design mutated through returned copy: %v", again.Metrics.Button.Sizes.Medium.Height)
	}
}

func TestTwoKitsDifferentDesignsIsolatedInOneApp(t *testing.T) {
	app := newTestApp(t, 520, 240)
	designA := fluent.WinUIDesign(fluent.LightPalette())
	designA.Metrics.Button.Sizes.Medium.Height = 36
	kitA := fluent.New(fluent.WithNamespace("design-a"), fluent.WithDesign(designA))
	kitB := fluent.New(fluent.WithNamespace("design-b"), fluent.WithPalette(fluent.DarkPalette()))
	if err := app.Use(kitA); err != nil {
		t.Fatal(err)
	}
	if err := app.Use(kitB); err != nil {
		t.Fatal(err)
	}
	win := newTestWindow(t, app, 520, 240)
	root := resetRoot(t, win, fluent.LightPalette().Background2)
	row := kitA.Row(root, fluent.Padding(16), fluent.Gap(16), fluent.AlignItems(wenyi.AlignCenter))
	btnA := kitA.Button(row, "Custom A", fluent.ButtonPrimary)
	btnB := kitB.Button(row, "Dark B", fluent.ButtonPrimary)
	commit(t, win)
	if h := layoutOf(t, btnA).H; h != 36 {
		t.Errorf("kit A button height = %v, want 36", h)
	}
	if h := layoutOf(t, btnB).H; h != 32 {
		t.Errorf("kit B button height = %v, want 32", h)
	}
	img := capture(t, win)
	if _, _, ok := img.findColor(layoutOf(t, btnA), fluent.LightPalette().BrandBackground, 2); !ok {
		t.Errorf("kit A button did not paint light brand background")
	}
	if _, _, ok := img.findColor(layoutOf(t, btnB), fluent.DarkPalette().BrandBackground, 2); !ok {
		t.Errorf("kit B button did not paint dark brand background")
	}
}

func TestButtonIconLabelAlignmentAndDisabledColor(t *testing.T) {
	app := newTestApp(t, 680, 360)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 680, 360)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))
	row := kit.Row(col, fluent.Gap(12), fluent.AlignItems(wenyi.AlignCenter))
	btn := kit.Button(row, "New item", fluent.ButtonPrimary, fluent.Icon(fluent.IconAdd))
	plain := kit.Button(row, "Plain", fluent.ButtonSecondary)
	iconBtn := kit.IconButton(row, fluent.IconMore, fluent.ButtonSubtle)
	large := kit.Button(col, "Large item", fluent.ButtonPrimary, fluent.SizeLarge, fluent.Icon(fluent.IconEdit))
	disabled := kit.Button(col, "Disabled item", fluent.ButtonPrimary, fluent.Disabled(), fluent.Icon(fluent.IconAdd))
	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	if h := layoutOf(t, btn).H; h != 32 {
		t.Errorf("icon+label medium button height = %v, want 32", h)
	}
	if r := layoutOf(t, plain); r.H != 32 {
		t.Errorf("plain medium button height = %v, want 32", r.H)
	}
	if r := layoutOf(t, iconBtn); r.W != 32 || r.H != 32 {
		t.Errorf("icon button layout = %vx%v, want 32x32", r.W, r.H)
	}
	if h := layoutOf(t, large).H; h != 40 {
		t.Errorf("large icon+label button height = %v, want 40", h)
	}
	if h := layoutOf(t, disabled).H; h != 32 {
		t.Errorf("disabled icon+label button height = %v, want 32", h)
	}
	tree := readTree(t, win)
	addGlyph := expectedIconText(kit, fluent.IconAdd, "+")
	iconNode := tree.findTextNode(addGlyph)
	if iconNode == nil {
		t.Fatalf("icon glyph node %q missing from tree (loaded icon font %q)", addGlyph, kit.LoadedIconFont())
	}
	contentNode := tree.findTextNode("New item")
	if contentNode == nil {
		t.Fatalf("button label node missing from tree")
	}
	br := layoutOf(t, btn)
	union := unionRect(nodeRect(iconNode), nodeRect(contentNode))
	if !near(float64(union.X+union.W/2), float64(br.X+br.W/2), 0.75) {
		t.Errorf("icon+label content center X = %v, button center X = %v", union.X+union.W/2, br.X+br.W/2)
	}
	for name, n := range map[string]map[string]any{"icon": iconNode, "label": contentNode} {
		r := nodeRect(n)
		if !near(float64(r.Y+r.H/2), float64(br.Y+br.H/2), 0.75) {
			t.Errorf("%s vertical center = %v, button center = %v", name, r.Y+r.H/2, br.Y+br.H/2)
		}
	}
	// Large icon+label group is also centered.
	largeLabel := tree.findTextNode("Large item")
	largeGlyph := tree.findTextNode(expectedIconText(kit, fluent.IconEdit, "✎"))
	if largeLabel == nil || largeGlyph == nil {
		t.Fatalf("large icon+label nodes missing")
	}
	lr := layoutOf(t, large)
	lunion := unionRect(nodeRect(largeGlyph), nodeRect(largeLabel))
	if !near(float64(lunion.X+lunion.W/2), float64(lr.X+lr.W/2), 0.75) {
		t.Errorf("large icon+label center X = %v, button center X = %v", lunion.X+lunion.W/2, lr.X+lr.W/2)
	}
	// Disabled composed button pushes disabled ink to both icon and label.
	disabledLabel := tree.findTextNode("Disabled item")
	if disabledLabel == nil {
		t.Fatalf("disabled label node missing")
	}
	if got := nodeTextColor(disabledLabel); got != p.ForegroundDisabled {
		t.Errorf("disabled label color = %+v, want ForegroundDisabled %+v", got, p.ForegroundDisabled)
	}
	foundDisabledIcon := false
	for _, n := range tree.Nodes {
		if n["kind"] == "text" && n["text"] == addGlyph && nodeTextColor(n) == p.ForegroundDisabled {
			foundDisabledIcon = true
		}
	}
	if !foundDisabledIcon {
		t.Errorf("disabled icon glyph did not use ForegroundDisabled ink")
	}
}

func TestInputTextCenterAndFocusUnderline(t *testing.T) {
	app := newTestApp(t, 640, 360)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 360)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))
	box := kit.TextBox(col, "Ada Lovelace", fluent.Width(240))
	small := kit.TextBox(col, "Small value", fluent.SizeSmall, fluent.Width(200))
	large := kit.TextBox(col, "Large value", fluent.SizeLarge, fluent.Width(260))
	area := kit.TextArea(col, "Line one", fluent.Width(280))
	invalid := kit.TextBox(col, "bad value", fluent.Invalid(), fluent.Width(240))
	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	tree := readTree(t, win)
	checks := []struct {
		el     *wenyi.Element
		text   string
		offset float32
	}{
		{box, "Ada Lovelace", 13},  // 1px border + 12px horizontal padding
		{small, "Small value", 9},  // 1px border + 8px padding
		{large, "Large value", 19}, // 1px border + 18px padding
	}
	for _, c := range checks {
		node := tree.findTextNode(c.text)
		if node == nil {
			t.Fatalf("input text %q missing from tree", c.text)
		}
		nr := nodeRect(node)
		er := layoutOf(t, c.el)
		if !near(float64(nr.Y+nr.H/2), float64(er.Y+er.H/2), 0.75) {
			t.Errorf("%q text center Y = %v, field center Y = %v", c.text, nr.Y+nr.H/2, er.Y+er.H/2)
		}
		if !near(float64(nr.X), float64(er.X+c.offset), 0.75) {
			t.Errorf("%q text X = %v, want %v (field X %v + %v)", c.text, nr.X, er.X+c.offset, er.X, c.offset)
		}
	}
	areaNode := tree.findTextNode("Line one")
	if areaNode == nil {
		t.Fatalf("textarea text node missing")
	}
	ar := layoutOf(t, area)
	anr := nodeRect(areaNode)
	if h := ar.H; h < 52 {
		t.Errorf("default medium TextArea height = %v, want >= 52", h)
	}
	if !near(float64(anr.X), float64(ar.X+13), 0.75) {
		t.Errorf("textarea text X = %v, want %v", anr.X, ar.X+13)
	}
	if !near(float64(anr.Y), float64(ar.Y+1+6), 0.75) {
		t.Errorf("textarea text Y = %v, want %v (top border+padding)", anr.Y, ar.Y+7)
	}

	// Focus applies the Fluent 2px bottom brand underline without moving text.
	if err := box.Focus(); err != nil {
		t.Fatalf("focus textbox: %v", err)
	}
	commit(t, win)
	br := layoutOf(t, box)
	img := capture(t, win)
	assertInputEdges(t, "focused textbox", img, br, p.Stroke1, p.CompoundBrandStroke, p.Background1, true)
	tree = readTree(t, win)
	if node := tree.findTextNode("Ada Lovelace"); node == nil {
		t.Errorf("focused textbox text node missing")
	} else if nr := nodeRect(node); !near(float64(nr.Y+nr.H/2), float64(br.Y+br.H/2), 1.5) {
		t.Errorf("focused textbox text shifted off center: text center %v field center %v", nr.Y+nr.H/2, br.Y+br.H/2)
	}

	// Invalid fields use the error palette token for the focus underline too.
	if err := invalid.Focus(); err != nil {
		t.Fatalf("focus invalid textbox: %v", err)
	}
	commit(t, win)
	ir := layoutOf(t, invalid)
	img = capture(t, win)
	assertInputEdges(t, "focused invalid textbox", img, ir, p.PaletteRedBorder2, p.PaletteRedBorder2, p.Background1, true)
}

func TestTabsLabelIconAndUnderlineCentering(t *testing.T) {
	app := newTestApp(t, 640, 420)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 640, 420)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16))
	items := []fluent.TabItem{
		{Label: "Overview", Content: func(panel *wenyi.Element) {
			_ = kit.Text(panel, "Overview panel", fluent.Body1)
		}},
		{Label: "Controls", Icon: fluent.IconSettings, Content: func(panel *wenyi.Element) {
			_ = kit.Text(panel, "Controls panel", fluent.Body1)
		}},
		{Label: "Feedback", Content: func(panel *wenyi.Element) {
			_ = kit.Text(panel, "Feedback panel", fluent.Body1)
		}},
	}
	tabs := kit.Tabs(col, items, fluent.SelectTab(1))
	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	tree := readTree(t, win)
	tabsRect := layoutOf(t, tabs)
	labelNode := tree.findTextNode("Controls")
	if labelNode == nil {
		t.Fatalf("selected tab label node missing")
	}
	iconNode := tree.findTextNode(expectedIconText(kit, fluent.IconSettings, "⚙"))
	if iconNode == nil {
		t.Fatalf("selected tab icon node missing")
	}
	labelRect := nodeRect(labelNode)
	iconRect := nodeRect(iconNode)
	// Medium tab height is 44: the label line box is centered in the full tab
	// height (y offset 22) including the underline strip.
	if wantCenter := tabsRect.Y + 22; !near(float64(labelRect.Y+labelRect.H/2), float64(wantCenter), 0.75) {
		t.Errorf("tab label center Y = %v, want %v", labelRect.Y+labelRect.H/2, wantCenter)
	}
	if !near(float64(iconRect.Y+iconRect.H/2), float64(labelRect.Y+labelRect.H/2), 0.75) {
		t.Errorf("tab icon center Y = %v, label center Y = %v", iconRect.Y+iconRect.H/2, labelRect.Y+labelRect.H/2)
	}
	if got := nodeTextColor(labelNode); got != p.Foreground1 {
		t.Errorf("selected tab label color = %+v, want Foreground1", got)
	}
	unselected := tree.findTextNode("Overview")
	if unselected == nil {
		t.Fatalf("unselected tab label missing")
	}
	if got := nodeTextColor(unselected); got != p.Foreground2 {
		t.Errorf("unselected tab label color = %+v, want Foreground2", got)
	}
	// Find the selected underline (3px height, CompoundBrandStroke) and verify
	// it is centered under the icon+label content and sits at the strip bottom.
	var underline map[string]any
	for _, n := range tree.Nodes {
		if n["kind"] == "box" && styleColor(n, "background") == p.CompoundBrandStroke &&
			near(float64(nodeLayout(n).H), 3, 0.01) {
			underline = n
			break
		}
	}
	if underline == nil {
		t.Fatalf("selected tab underline node missing")
	}
	ur := nodeLayout(underline)
	contentCenter := unionRect(iconRect, labelRect)
	if !near(float64(ur.X+ur.W/2), float64(contentCenter.X+contentCenter.W/2), 0.75) {
		t.Errorf("underline center X = %v, icon+label center X = %v", ur.X+ur.W/2, contentCenter.X+contentCenter.W/2)
	}
	if !near(float64(ur.Y+ur.H), float64(tabsRect.Y+44), 0.75) {
		t.Errorf("underline bottom = %v, want strip bottom %v", ur.Y+ur.H, tabsRect.Y+44)
	}
}

func TestButtonAlignStartLeftAlignsComposedContent(t *testing.T) {
	app := newTestApp(t, 520, 260)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 520, 260)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))
	left := kit.Button(col, "Aligned item", fluent.ButtonSubtle,
		fluent.Icon(fluent.IconAdd), fluent.AlignStart(), fluent.Width(280))
	centered := kit.Button(col, "Centered item", fluent.ButtonSubtle,
		fluent.Icon(fluent.IconEdit), fluent.Width(280))
	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	tree := readTree(t, win)
	leftGlyph := tree.findTextNode(expectedIconText(kit, fluent.IconAdd, kit.ResolvedIconText(fluent.IconAdd)))
	leftLabel := tree.findTextNode("Aligned item")
	centerGlyph := tree.findTextNode(expectedIconText(kit, fluent.IconEdit, kit.ResolvedIconText(fluent.IconEdit)))
	centerLabel := tree.findTextNode("Centered item")
	if leftGlyph == nil || leftLabel == nil || centerGlyph == nil || centerLabel == nil {
		t.Fatalf("composed button nodes missing from tree")
	}
	lr := layoutOf(t, left)
	leftContent := unionRect(nodeRect(leftGlyph), nodeRect(leftLabel))
	if off := float64(leftContent.X - lr.X); off < 8 || off > 24 {
		t.Errorf("AlignStart content leading offset = %v, want recipe padding 8..24", off)
	}
	leftLabelRect := nodeRect(leftLabel)
	if leftLabelRect.X >= lr.X+lr.W/2 {
		t.Errorf("AlignStart label X = %v is not in the left half of %v-wide button", leftLabelRect.X, lr.W)
	}
	if !near(float64(leftContent.Y+leftContent.H/2), float64(lr.Y+lr.H/2), 0.75) {
		t.Errorf("AlignStart content center Y = %v, button center Y = %v", leftContent.Y+leftContent.H/2, lr.Y+lr.H/2)
	}
	cr := layoutOf(t, centered)
	centerContent := unionRect(nodeRect(centerGlyph), nodeRect(centerLabel))
	if !near(float64(centerContent.X+centerContent.W/2), float64(cr.X+cr.W/2), 0.75) {
		t.Errorf("default button content center X = %v, button center X = %v", centerContent.X+centerContent.W/2, cr.X+cr.W/2)
	}
}

func TestButtonAlignStartLeftAlignsPlainLabel(t *testing.T) {
	sizes := []struct {
		name        string
		size        fluent.Size
		height      float32
		paddingLeft float32
	}{
		{"small", fluent.SizeSmall, 24, 8},
		{"medium", fluent.SizeMedium, 32, 12},
		{"large", fluent.SizeLarge, 40, 16},
	}
	appearances := []struct {
		name       string
		appearance fluent.ButtonAppearance
	}{
		{"primary", fluent.ButtonPrimary},
		{"secondary", fluent.ButtonSecondary},
		{"subtle", fluent.ButtonSubtle},
		{"outline", fluent.ButtonOutline},
		{"transparent", fluent.ButtonTransparent},
	}
	for _, sz := range sizes {
		t.Run(sz.name, func(t *testing.T) {
			app := newTestApp(t, 720, 420)
			kit := fluent.New()
			if err := app.Use(kit); err != nil {
				t.Fatal(err)
			}
			p := kit.Palette()
			win := newTestWindow(t, app, 720, 420)
			root := resetRoot(t, win, p.Background2)
			row := kit.Row(root, fluent.Padding(16), fluent.Gap(24), fluent.AlignItems(wenyi.AlignStart))
			alignedCol := kit.Column(row, fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
			centeredCol := kit.Column(row, fluent.Gap(8), fluent.AlignItems(wenyi.AlignStart))
			type buttonCase struct {
				appearance  fluent.ButtonAppearance
				aligned     *wenyi.Element
				centered    *wenyi.Element
				label       string
				centerLabel string
				debugRoot   string
				centerRoot  string
			}
			cases := make([]buttonCase, 0, len(appearances))
			for _, ap := range appearances {
				label := "Aligned " + sz.name + " " + ap.name
				centerLabel := "Centered " + sz.name + " " + ap.name
				debugRoot := "align." + sz.name + "." + ap.name
				centerRoot := "center." + sz.name + "." + ap.name
				aligned := kit.Button(alignedCol, label, ap.appearance, sz.size,
					fluent.AlignStart(), fluent.Width(142), fluent.DebugName(debugRoot))
				centered := kit.Button(centeredCol, centerLabel, ap.appearance, sz.size,
					fluent.Width(142), fluent.DebugName(centerRoot))
				cases = append(cases, buttonCase{ap.appearance, aligned, centered, label, centerLabel, debugRoot, centerRoot})
			}
			autoLabel := "Auto " + sz.name
			auto := kit.Button(alignedCol, autoLabel, fluent.ButtonSubtle, sz.size, fluent.AlignStart())
			disabledLabel := "Disabled " + sz.name
			disabled := kit.Button(alignedCol, disabledLabel, fluent.ButtonSecondary, sz.size,
				fluent.Disabled(), fluent.AlignStart(), fluent.Width(142))
			commit(t, win)
			if err := row.Err(); err != nil {
				t.Fatalf("layout errors: %v", err)
			}
			tree := readTree(t, win)
			names := debugNameSet(tree)
			for _, c := range cases {
				br := layoutOf(t, c.aligned)
				if br.W != 142 || !near(float64(br.H), float64(sz.height), 0.01) {
					t.Errorf("%s aligned size = %vx%v, want 142x%v", c.debugRoot, br.W, br.H, sz.height)
				}
				labelNode := tree.findTextNode(c.label)
				if labelNode == nil {
					t.Fatalf("%s label node missing", c.debugRoot)
				}
				lr := nodeRect(labelNode)
				wantX := float64(br.X + 1 + sz.paddingLeft)
				if !near(float64(lr.X), wantX, 0.75) {
					t.Errorf("%s label X = %v, want leading padding X %v (button X %v, padding %v)",
						c.debugRoot, lr.X, wantX, br.X, sz.paddingLeft)
				}
				if lr.X >= br.X+br.W/2 {
					t.Errorf("%s label X = %v is not in the left half of %v-wide button", c.debugRoot, lr.X, br.W)
				}
				if !near(float64(lr.Y+lr.H/2), float64(br.Y+br.H/2), 0.75) {
					t.Errorf("%s label center Y = %v, button center Y = %v", c.debugRoot, lr.Y+lr.H/2, br.Y+br.H/2)
				}
				for _, want := range []string{
					c.debugRoot, c.debugRoot + ".content", c.debugRoot + ".label", c.debugRoot + ".focusring.outer",
				} {
					if !names[want] {
						t.Errorf("%s tree missing debug name %q", c.debugRoot, want)
					}
				}
				if names[c.debugRoot+".icon"] {
					t.Errorf("%s plain label button unexpectedly has an icon node", c.debugRoot)
				}

				cr := layoutOf(t, c.centered)
				if cr.W != 142 || !near(float64(cr.H), float64(sz.height), 0.01) {
					t.Errorf("%s centered size = %vx%v, want 142x%v", c.centerRoot, cr.W, cr.H, sz.height)
				}
				centerNode := tree.findTextNode(c.centerLabel)
				if centerNode == nil {
					t.Fatalf("%s label node missing", c.centerRoot)
				}
				cnr := nodeRect(centerNode)
				if !near(float64(cnr.X+cnr.W/2), float64(cr.X+cr.W/2), 0.75) {
					t.Errorf("%s default label center X = %v, button center X = %v", c.centerRoot, cnr.X+cnr.W/2, cr.X+cr.W/2)
				}
				if !near(float64(cnr.Y+cnr.H/2), float64(cr.Y+cr.H/2), 0.75) {
					t.Errorf("%s default label center Y = %v, button center Y = %v", c.centerRoot, cnr.Y+cnr.H/2, cr.Y+cr.H/2)
				}
			}

			ar := layoutOf(t, auto)
			if !near(float64(ar.H), float64(sz.height), 0.01) {
				t.Errorf("auto aligned height = %v, want %v", ar.H, sz.height)
			}
			autoNode := tree.findTextNode(autoLabel)
			if autoNode == nil {
				t.Fatalf("auto aligned label missing")
			}
			if wantX := float64(ar.X + 1 + sz.paddingLeft); !near(float64(nodeRect(autoNode).X), wantX, 0.75) {
				t.Errorf("auto aligned label X = %v, want %v", nodeRect(autoNode).X, wantX)
			}

			dr := layoutOf(t, disabled)
			if dr.W != 142 || !near(float64(dr.H), float64(sz.height), 0.01) {
				t.Errorf("disabled aligned size = %vx%v, want 142x%v", dr.W, dr.H, sz.height)
			}
			disabledNode := tree.findTextNode(disabledLabel)
			if disabledNode == nil {
				t.Fatalf("disabled aligned label missing")
			}
			dlr := nodeRect(disabledNode)
			if wantX := float64(dr.X + 1 + sz.paddingLeft); !near(float64(dlr.X), wantX, 0.75) {
				t.Errorf("disabled aligned label X = %v, want %v", dlr.X, wantX)
			}
			if got := nodeTextColor(disabledNode); got != p.ForegroundDisabled {
				t.Errorf("disabled aligned label color = %+v, want ForegroundDisabled %+v", got, p.ForegroundDisabled)
			}
		})
	}
}

func TestButtonAlignStartPlainLabelFocusRing(t *testing.T) {
	app := newTestApp(t, 520, 220)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 520, 220)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(20), fluent.Gap(12), fluent.AlignItems(wenyi.AlignStart))
	btn := kit.Button(col, "Focus aligned", fluent.ButtonPrimary, fluent.AlignStart(), fluent.Width(220))
	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	beforeRect := layoutOf(t, btn)
	beforeLabel := nodeRect(readTree(t, win).findTextNode("Focus aligned"))
	if err := btn.Focus(); err != nil {
		t.Fatalf("focus aligned button: %v", err)
	}
	commit(t, win)
	afterRect := layoutOf(t, btn)
	afterLabel := nodeRect(readTree(t, win).findTextNode("Focus aligned"))
	if afterRect != beforeRect {
		t.Errorf("focus changed aligned button layout %+v -> %+v", beforeRect, afterRect)
	}
	if !near(float64(afterLabel.X-beforeLabel.X), 0, 0.01) || !near(float64(afterLabel.Y-beforeLabel.Y), 0, 0.01) {
		t.Errorf("focus shifted aligned label %v -> %v", beforeLabel, afterLabel)
	}
	img := capture(t, win)
	y := int(afterRect.Y + afterRect.H/2)
	x := int(afterRect.X)
	if got := img.at(x, y); !colorNear(got, p.StrokeFocus2, 2) {
		t.Errorf("aligned outer focus ring = %+v, want StrokeFocus2 %+v", got, p.StrokeFocus2)
	}
	if got := img.at(x+1, y); !colorNear(got, p.StrokeFocus2, 2) {
		t.Errorf("aligned outer focus ring 2px = %+v, want StrokeFocus2", got)
	}
	if got := img.at(x+2, y); !colorNear(got, p.StrokeFocus1, 2) {
		t.Errorf("aligned inner focus ring = %+v, want StrokeFocus1 %+v", got, p.StrokeFocus1)
	}
	if got := img.at(x+3, y); !colorNear(got, p.BrandBackground, 2) {
		t.Errorf("aligned fill inside focus ring = %+v, want BrandBackground", got)
	}
}

func TestResolvedIconTextDeterministicFallback(t *testing.T) {
	kit := fluent.New()
	cases := map[string]string{
		fluent.IconAdd:         "+",
		fluent.IconEdit:        "✎",
		fluent.IconChevronDown: "⌄",
		"＋":                    "+",
		"↻":                    "↻",
		"not-an-icon":          "not-an-icon",
	}
	for input, want := range cases {
		if got := kit.ResolvedIconText(input); got != want {
			t.Errorf("ResolvedIconText(%q) = %q, want %q", input, got, want)
		}
	}
}
