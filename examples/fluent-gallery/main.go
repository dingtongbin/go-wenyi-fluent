// SPDX-License-Identifier: Apache-2.0

// Command fluent-gallery is the interactive and headless showcase for the
// independent github.com/dingtongbin/go-wenyi-fluent component kit. It
// installs the WinUI 3 / Fluent 2 Design into a wenyi App, creates components
// through both the public App registry and the typed Kit builders, and renders
// a polished WinUI 3-style gallery page with working interactions.
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/dingtongbin/go-wenyi"
	fluent "github.com/dingtongbin/go-wenyi-fluent"
)

type options struct {
	headless bool
	dark     bool
	width    int
	height   int
	scale    float64
	renderer wenyi.Renderer
	frames   int
	seconds  float64
	capture  string
	tree     string
	dialog   bool
	tab      int
}

type gallery struct {
	app       *wenyi.App
	root      *wenyi.Element
	host      *wenyi.Element
	primary   *fluent.Kit
	alternate *fluent.Kit
	kit       *fluent.Kit
	ns        string
	headless  bool
	dark      bool

	status       *wenyi.Element
	tabs         *fluent.TabsController
	previewTitle *wenyi.Element
	previewBody  *wenyi.Element
	welcomeCheck *wenyi.Element
	syncBar      *wenyi.Element
	pctText      *wenyi.Element
	dialog       *wenyi.Element
	dialogInput  *wenyi.Element
	tickers      []*wenyi.Element
	stepBars     []*wenyi.Element
	stepPcts     []*wenyi.Element
	stepIndex    int
	stepValues   []float64

	pendingRebuild bool
	togglePalette  bool
	dialogOnStart  bool
	initialTab     int
}

func main() {
	opts := parseFlags()
	if err := run(opts); err != nil {
		fmt.Fprintln(os.Stderr, "fluent-gallery:", err)
		os.Exit(1)
	}
}

func parseFlags() options {
	var opts options
	var paletteName, rendererName string
	flag.BoolVar(&opts.headless, "headless", false, "render without a visible native window")
	flag.StringVar(&paletteName, "palette", "light", "palette: light or dark")
	flag.IntVar(&opts.width, "width", 1200, "logical window width")
	flag.IntVar(&opts.height, "height", 840, "logical window height")
	flag.Float64Var(&opts.scale, "scale", 1, "content scale")
	flag.StringVar(&rendererName, "renderer", "auto", "renderer: auto, software or gpu")
	flag.IntVar(&opts.frames, "frames", 8, "headless frames to render")
	flag.Float64Var(&opts.seconds, "seconds", 0, "auto-exit after this many seconds (0 = run until closed)")
	flag.StringVar(&opts.capture, "capture", "", "output BMP path (headless mode)")
	flag.StringVar(&opts.tree, "tree", "", "output tree/geometry JSON path")
	flag.BoolVar(&opts.dialog, "dialog", false, "open the ContentDialog on startup")
	flag.IntVar(&opts.tab, "tab", 0, "initial tab index (0 Overview, 1 Controls, 2 Feedback)")
	flag.Parse()
	if opts.tab < 0 || opts.tab > 2 {
		opts.tab = 0
	}

	switch strings.ToLower(paletteName) {
	case "dark":
		opts.dark = true
	case "light", "":
		opts.dark = false
	default:
		fatalf("unknown palette %q (want light or dark)", paletteName)
	}
	switch strings.ToLower(rendererName) {
	case "gpu":
		opts.renderer = wenyi.RendererGPU
	case "software":
		opts.renderer = wenyi.RendererSoftware
	case "auto", "":
		if opts.headless {
			// Deterministic software rendering is the default for captures.
			opts.renderer = wenyi.RendererSoftware
		} else {
			opts.renderer = wenyi.RendererAuto
		}
	default:
		fatalf("unknown renderer %q (want auto, software or gpu)", rendererName)
	}
	if opts.width <= 0 || opts.height <= 0 {
		fatalf("width and height must be positive")
	}
	if opts.frames <= 0 {
		opts.frames = 1
	}
	return opts
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "fluent-gallery: "+format+"\n", args...)
	os.Exit(2)
}

func run(opts options) error {
	pal := fluent.LightPalette()
	if opts.dark {
		pal = fluent.DarkPalette()
	}
	app, err := wenyi.NewApp(wenyi.AppOptions{
		Width:        opts.width,
		Height:       opts.height,
		Headless:     opts.headless,
		Renderer:     opts.renderer,
		ContentScale: float32(opts.scale),
	})
	if err != nil {
		return fmt.Errorf("create app: %w", err)
	}
	defer app.Close()

	primary := fluent.New(fluent.WithPalette(pal))
	if err := app.Use(primary); err != nil {
		return fmt.Errorf("install fluent kit: %w", err)
	}
	g := &gallery{
		app:           app,
		primary:       primary,
		kit:           primary,
		ns:            primary.Name(),
		headless:      opts.headless,
		dark:          opts.dark,
		dialogOnStart: opts.dialog,
		initialTab:    opts.tab,
	}
	if !opts.headless {
		other := fluent.DarkPalette()
		if opts.dark {
			other = fluent.LightPalette()
		}
		alt := fluent.New(fluent.WithNamespace("fluent-alt"), fluent.WithPalette(other))
		if err := app.Use(alt); err != nil {
			return fmt.Errorf("install alternate palette kit: %w", err)
		}
		g.alternate = alt
	}

	win, err := app.NewWindow(wenyi.WindowOptions{
		Title:     "Fluent 2 Gallery · wenyi",
		Width:     opts.width,
		Height:    opts.height,
		Show:      !opts.headless,
		Resizable: true,
		HighDPI:   true,
	})
	if err != nil {
		return fmt.Errorf("create window: %w", err)
	}
	g.root = win.Root()
	if err := g.applyRootStyle(); err != nil {
		return err
	}
	g.build()

	if opts.headless {
		for i := 0; i < opts.frames; i++ {
			g.advance(1.0 / 60.0)
			if err := win.Run(wenyi.RunOptions{MaxFrames: 1}); err != nil {
				return fmt.Errorf("render frame %d: %w", i+1, err)
			}
		}
		if opts.capture != "" {
			if err := os.MkdirAll(filepath.Dir(absOrDot(opts.capture)), 0o755); err != nil {
				return err
			}
			if err := win.CaptureBMP(opts.capture); err != nil {
				return fmt.Errorf("capture %s: %w", opts.capture, err)
			}
		}
		if opts.tree != "" {
			tree, err := win.DumpTree()
			if err != nil {
				return fmt.Errorf("dump tree: %w", err)
			}
			if err := os.MkdirAll(filepath.Dir(absOrDot(opts.tree)), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(opts.tree, []byte(tree), 0o644); err != nil {
				return fmt.Errorf("write tree %s: %w", opts.tree, err)
			}
		}
		return nil
	}

	frameCount := 0
	err = win.Run(wenyi.RunOptions{
		MaxSeconds: opts.seconds,
		Present:    true,
		OnFrame: func(dt float64) {
			frameCount++
			if frameCount == 2 && opts.dialog {
				g.openDialog()
			}
			g.advance(dt)
		},
	})
	if err != nil {
		return fmt.Errorf("run window: %w", err)
	}
	return nil
}

func absOrDot(path string) string {
	if path == "" {
		return "."
	}
	return path
}

func (g *gallery) applyRootStyle() error {
	p := g.kit.Palette()
	style := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).
		HeightPercent(100).
		Padding(0).
		Gap(0).
		Background(p.Background2)
	return g.root.SetStyle(style)
}

func (g *gallery) setStatus(text string) {
	if len(text) > 74 {
		text = text[:71] + "..."
	}
	if g.status != nil && g.status.Valid() {
		_ = g.status.SetText(text)
	}
}

func (g *gallery) advance(dt float64) {
	if g.headless {
		dt = 1.0 / 60.0
	}
	if dt <= 0 || dt > 0.1 {
		dt = 1.0 / 60.0
	}
	for _, t := range g.tickers {
		if t != nil && t.Valid() {
			_ = t.Tick(dt)
		}
	}
	if g.pendingRebuild {
		g.rebuild()
	}
}

func (g *gallery) openDialog() {
	if g.dialog != nil && g.dialog.Valid() {
		if err := g.dialog.SetOpen(true); err != nil {
			g.setStatus("Dialog error: " + err.Error())
		}
	}
}

func (g *gallery) resetRefs() {
	g.status = nil
	g.tabs = nil
	g.previewTitle = nil
	g.previewBody = nil
	g.welcomeCheck = nil
	g.syncBar = nil
	g.pctText = nil
	g.dialog = nil
	g.dialogInput = nil
	g.tickers = nil
	g.stepBars = nil
	g.stepPcts = nil
	g.stepIndex = 0
}

func (g *gallery) rebuild() {
	if g.togglePalette {
		g.togglePalette = false
		if g.alternate != nil {
			if g.kit == g.primary {
				g.kit = g.alternate
			} else {
				g.kit = g.primary
			}
			g.dark = g.kit.Palette().Dark
			g.ns = g.kit.Name()
		}
	}
	if g.host != nil && g.host.Valid() {
		_ = g.host.Destroy()
	}
	g.resetRefs()
	g.build()
}

func (g *gallery) build() {
	p := g.kit.Palette()
	_ = g.applyRootStyle()
	host := wenyi.NewColumn(g.root, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).
		HeightPercent(100).
		FlexGrow(1).FlexShrink(1).
		Background(p.Background2))
	g.host = host
	g.buildAppBar(host)
	_ = g.kit.Divider(host)
	main := wenyi.NewColumn(host, wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		PaddingTRBL(fluent.SpacingL, fluent.SpacingXXL, fluent.SpacingL, fluent.SpacingXXL).
		Gap(fluent.SpacingL).
		FlexGrow(1).FlexShrink(1))
	g.buildHeading(main)
	g.buildTabs(main)
	g.buildDialog(host)
	if g.dialogOnStart {
		g.openDialog()
	}
}

func (g *gallery) buildAppBar(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	bar := wenyi.NewRow(parent, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Height(48).
		PaddingTRBL(0, fluent.SpacingXXL, 0, fluent.SpacingXXL).
		Gap(fluent.SpacingM).
		Background(p.Background1).
		FlexShrink(0))
	logo := wenyi.NewRow(bar, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyCenter).
		Width(28).Height(28).
		Background(p.BrandBackground).
		Radius(fluent.RadiusMedium).
		FlexShrink(0))
	g.kit.Text(logo, "F", fluent.Body1Strong, fluent.TextColor(p.ForegroundOnBrand), fluent.Wrap(false))
	g.kit.Text(bar, "Fluent 2", fluent.Subtitle2, fluent.TextColor(p.Foreground1), fluent.Wrap(false))
	if badge, err := g.app.CreateComponent(g.ns+".badge", bar, fluent.BadgeProps{
		Text: "Go", Size: fluent.SizeSmall, Color: fluent.BadgeBrand, Appearance: fluent.BadgeTint,
	}); err == nil {
		_ = badge
	}
	g.kit.Text(bar, "design kit for wenyi", fluent.Caption1, fluent.TextColor(p.Foreground3), fluent.Wrap(false))
	_ = g.kit.Row(bar, fluent.Grow())
	g.status = g.kit.Text(bar, "Ready", fluent.Caption1, fluent.TextColor(p.Foreground3), fluent.Wrap(false))
	label := "Dark mode"
	if g.dark {
		label = "Light mode"
	}
	toggle := g.kit.Button(bar, label, fluent.ButtonSecondary, fluent.Icon(fluent.IconContrast), fluent.OnClick(func(*wenyi.Element) {
		if g.alternate == nil {
			g.setStatus("Palette switching requires a visible window")
			return
		}
		g.togglePalette = true
		g.pendingRebuild = true
	}))
	_ = g.kit.Tooltip(g.host, "Switch between the official webLightTheme and webDarkTheme palettes", fluent.Anchor(toggle))
	return bar
}

func (g *gallery) buildHeading(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	row := g.kit.Row(parent, fluent.Gap(fluent.SpacingL), fluent.AlignItems(wenyi.AlignCenter))
	texts := g.kit.Column(row, fluent.Grow(), fluent.Gap(2))
	g.kit.Text(texts, "Fluent 2 component gallery", fluent.Title2, fluent.TextColor(p.Foreground1), fluent.Wrap(false))
	themeName := "webLightTheme"
	if g.dark {
		themeName = "webDarkTheme"
	}
	g.kit.Text(texts, "Official Microsoft Fluent tokens ("+themeName+"), WinUI 3 control geometry, Segoe UI Variable and Segoe Fluent Icons.", fluent.Body1, fluent.TextColor(p.Foreground2), fluent.Wrap(false))
	actions := g.kit.Row(row, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Button(actions, "Reset", fluent.ButtonOutline, fluent.Icon(fluent.IconRefresh), fluent.OnClick(func(*wenyi.Element) {
		g.pendingRebuild = true
	}))
	// Demonstrate registry lookup and factory creation alongside direct Kit
	// constructors, falling back to the direct builder if unavailable.
	var createBtn *wenyi.Element
	if _, ok := g.app.ComponentDef(g.ns + ".button"); ok {
		if el, err := g.app.CreateComponent(g.ns+".button", actions, fluent.ButtonProps{
			Label:      "New item",
			Appearance: fluent.ButtonPrimary,
			Icon:       fluent.IconAdd,
			OnClick: func(*wenyi.Element) {
				g.openDialog()
			},
		}); err == nil {
			createBtn = el
		}
	}
	if createBtn == nil {
		createBtn = g.kit.Button(actions, "New item", fluent.ButtonPrimary, fluent.Icon(fluent.IconAdd), fluent.OnClick(func(*wenyi.Element) { g.openDialog() }))
	}
	_ = createBtn
	return row
}

func (g *gallery) buildTabs(parent *wenyi.Element) *wenyi.Element {
	items := []fluent.TabItem{
		{Label: "Overview", Content: g.buildOverview},
		{Label: "Controls", Content: g.buildControlsTab},
		{Label: "Feedback", Content: g.buildFeedbackTab},
	}
	return g.kit.Tabs(parent, items,
		fluent.SelectTab(g.initialTab),
		fluent.OnTabSelect(func(i int) {
			names := []string{"Overview", "Controls", "Feedback"}
			if i >= 0 && i < len(names) {
				g.setStatus("Viewing " + names[i])
			}
		}),
		fluent.TabsControl(func(c *fluent.TabsController) { g.tabs = c }),
	)
}

func (g *gallery) card(parent *wenyi.Element, gap float32) *wenyi.Element {
	return g.kit.Card(parent, fluent.CardFilled, fluent.SizeLarge, fluent.Gap(gap))
}

func (g *gallery) cardHeader(card *wenyi.Element, title string) *wenyi.Element {
	p := g.kit.Palette()
	head := g.kit.Row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Text(head, title, fluent.Subtitle2, fluent.TextColor(p.Foreground1), fluent.Wrap(false))
	return head
}

func (g *gallery) registryBadge(parent *wenyi.Element, text string, size fluent.Size, color fluent.BadgeColor, appearance fluent.BadgeAppearance) {
	if _, ok := g.app.ComponentDef(g.ns + ".badge"); !ok {
		g.kit.Badge(parent, text, size, color, appearance)
		return
	}
	if el, err := g.app.CreateComponent(g.ns+".badge", parent, fluent.BadgeProps{
		Text: text, Size: size, Color: color, Appearance: appearance,
	}); err != nil || el == nil || !el.Valid() {
		g.kit.Badge(parent, text, size, color, appearance)
	}
}

// ---- Overview tab -----------------------------------------------------------

func (g *gallery) buildOverview(panel *wenyi.Element) {
	row := g.kit.Row(panel, fluent.Gap(fluent.SpacingL), fluent.AlignItems(wenyi.AlignStart))
	left := g.kit.Column(row, fluent.Grow(), fluent.Gap(fluent.SpacingL))
	right := g.kit.Column(row, fluent.Width(380), fluent.Gap(fluent.SpacingL))
	g.buildProfileCard(left)
	g.buildActionsCard(left)
	g.buildTypographyCard(left)
	_ = g.kit.InfoBar(left, "Fluent 2 in Go", "Every control on this page uses the public go-wenyi API with official Microsoft Fluent tokens.", fluent.InfoBarInfo, fluent.Dismissible(), fluent.OnDismiss(func(*wenyi.Element) {
		g.setStatus("Info bar dismissed")
	}))
	g.buildStorageCard(right)
	g.buildPreviewCard(right)
	g.buildTokensCard(right)
}

func hexColor(c wenyi.Color) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

func (g *gallery) buildTokensCard(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingMNudge)
	head := g.cardHeader(card, "Fluent tokens")
	_ = g.kit.Row(head, fluent.Grow())
	themeName := "webLightTheme"
	if g.dark {
		themeName = "webDarkTheme"
	}
	g.kit.Badge(head, themeName, fluent.BadgeTint, fluent.BadgeInformative, fluent.SizeSmall)

	swatch := func(parent *wenyi.Element, c wenyi.Color, name string, swatchH float32) {
		col := wenyi.NewColumn(parent, wenyi.NewStyle().
			Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).Gap(4).FlexGrow(1).FlexShrink(1))
		_ = wenyi.NewRow(col, wenyi.NewStyle().
			Display(wenyi.DisplayRow).WidthPercent(100).Height(swatchH).
			Background(c).Radius(fluent.RadiusMedium).
			BorderWidth(1).BorderColor(p.Stroke2).FlexShrink(0))
		g.kit.Text(col, name, fluent.Caption2, fluent.TextColor(p.Foreground3), fluent.Wrap(false))
	}
	brandRow := g.kit.Row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignStart))
	swatch(brandRow, p.BrandBackground, "Brand "+hexColor(p.BrandBackground), 28)
	swatch(brandRow, p.BrandBackgroundHover, "Hover "+hexColor(p.BrandBackgroundHover), 28)
	swatch(brandRow, p.BrandBackgroundPressed, "Pressed "+hexColor(p.BrandBackgroundPressed), 28)
	statusRow := g.kit.Row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignStart))
	swatch(statusRow, p.Background1, "Bg 1", 20)
	swatch(statusRow, p.Stroke1, "Stroke 1", 20)
	swatch(statusRow, p.StatusSuccessBackground3, "Success", 20)
	swatch(statusRow, p.StatusWarningBackground3, "Warning", 20)
	swatch(statusRow, p.StatusDangerBackground3, "Danger", 20)
	iconText := "deterministic symbol fallback"
	if file := g.kit.LoadedIconFont(); file != "" {
		iconText = file
	}
	g.kit.Text(card, "Radii 2 / 4 / 6 / 8 / 12 · Strokes 1–4px · Segoe UI Variable / Segoe UI · "+iconText, fluent.Caption1, fluent.TextColor(p.Foreground3))
	return card
}

func (g *gallery) buildProfileCard(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingM)
	head := g.cardHeader(card, "Profile")
	g.registryBadge(head, "Live", fluent.SizeSmall, fluent.BadgeSuccess, fluent.BadgeTint)

	fields := g.kit.Row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignStart))
	g.kit.Field(fields, "Display name", func(slot *wenyi.Element) {
		props := fluent.TextBoxProps{
			Value:       "Ada Lovelace",
			Placeholder: "Your name",
			OnChange:    g.onNameChanged,
		}
		if _, ok := g.app.ComponentDef(g.ns + ".textbox"); ok {
			if _, err := g.app.CreateComponent(g.ns+".textbox", slot, props); err == nil {
				return
			}
		}
		g.kit.TextBox(slot, props.Value, fluent.Placeholder(props.Placeholder), fluent.OnTextChange(props.OnChange))
	}, fluent.Required(), fluent.Grow())
	g.kit.Field(fields, "Email", func(slot *wenyi.Element) {
		g.kit.TextBox(slot, "ada@example.com", fluent.Placeholder("name@example.com"))
	}, fluent.Hint("We'll never share your address."), fluent.Grow())

	choices := g.kit.Row(card, fluent.Gap(fluent.SpacingL), fluent.AlignItems(wenyi.AlignCenter))
	g.welcomeCheck = g.kit.Checkbox(choices, "Welcome message", true, fluent.OnChange(func(v bool) {
		if g.previewTitle != nil && g.previewTitle.Valid() {
			_ = g.previewTitle.SetVisible(v)
		}
		if v {
			g.setStatus("Welcome message shown")
		} else {
			g.setStatus("Welcome message hidden")
		}
	}))
	g.kit.Radio(choices, "Comfortable", true, fluent.RadioGroup(7), fluent.OnChange(func(v bool) {
		if v {
			g.setStatus("Density: Comfortable")
		}
	}))
	g.kit.Radio(choices, "Compact", false, fluent.RadioGroup(7), fluent.OnChange(func(v bool) {
		if v {
			g.setStatus("Density: Compact")
		}
	}))

	switches := g.kit.Row(card, fluent.Gap(fluent.SpacingL), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Switch(switches, "Notifications", true, fluent.OnChange(func(v bool) {
		if v {
			g.setStatus("Notifications enabled")
		} else {
			g.setStatus("Notifications muted")
		}
	}))
	g.kit.Switch(switches, "Small switch", false, fluent.SizeSmall, fluent.OnChange(func(v bool) {
		if v {
			g.setStatus("Small switch on")
		} else {
			g.setStatus("Small switch off")
		}
	}))

	sliderRow := g.kit.Row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Text(sliderRow, "Storage quota", fluent.Body1Strong, fluent.TextColor(p.Foreground1), fluent.Wrap(false))
	g.kit.Slider(sliderRow, 62, fluent.Min(0), fluent.Max(100), fluent.Step(1), fluent.Width(220), fluent.OnValueChange(g.onQuotaChanged))
	g.pctText = g.kit.Text(sliderRow, "62%", fluent.Caption1Strong, fluent.TextColor(p.BrandForeground1), fluent.Wrap(false))
	return card
}

func (g *gallery) buildActionsCard(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingM)
	row := g.kit.Row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Button(row, "Save", fluent.ButtonPrimary, fluent.OnClick(func(*wenyi.Element) { g.setStatus("Changes saved") }))
	g.kit.Button(row, "Cancel", fluent.ButtonSecondary, fluent.OnClick(func(*wenyi.Element) { g.setStatus("Changes discarded") }))
	g.kit.Button(row, "Learn more", fluent.ButtonSubtle, fluent.OnClick(func(*wenyi.Element) { g.setStatus("Opening documentation") }))
	g.kit.Button(row, "Open dialog", fluent.ButtonOutline, fluent.OnClick(func(*wenyi.Element) { g.openDialog() }))
	g.kit.Button(row, "Dismiss", fluent.ButtonTransparent, fluent.OnClick(func(*wenyi.Element) { g.setStatus("Dismissed") }))
	g.kit.Button(row, "Disabled", fluent.ButtonSecondary, fluent.Disabled())
	badges := g.kit.Row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Text(badges, "Badges", fluent.Caption1, fluent.TextColor(p.Foreground3), fluent.Wrap(false))
	g.kit.Badge(badges, "New", fluent.BadgeBrand)
	g.kit.Badge(badges, "Synced", fluent.BadgeTint, fluent.BadgeSuccess)
	g.kit.Badge(badges, "Beta", fluent.BadgeFilled, fluent.BadgeWarning)
	g.kit.Badge(badges, "Alert", fluent.BadgeGhost, fluent.BadgeDanger)
	g.kit.Badge(badges, "Draft", fluent.BadgeOutline, fluent.BadgeInformative)
	g.kit.Badge(badges, "8", fluent.BadgeTint, fluent.BadgeBrand, fluent.BadgeRounded)
	return card
}

func (g *gallery) buildTypographyCard(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingXS)
	g.kit.Text(card, "Fluent 2 typography on Segoe UI Variable", fluent.Subtitle1, fluent.TextColor(p.Foreground1))
	g.kit.Text(card, "Body 1 · 14/20 regular — interface copy stays crisp, calm and optically centered in every control.", fluent.Body1, fluent.TextColor(p.Foreground2))
	g.kit.Text(card, "CAPTION 1 · 12/16 SEMIBOLD · SECONDARY METADATA", fluent.Caption1Strong, fluent.TextColor(p.Foreground3))
	return card
}

func (g *gallery) buildStorageCard(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingM)
	head := g.cardHeader(card, "Sync & storage")
	_ = g.kit.Row(head, fluent.Grow())
	g.registryBadge(head, "Live", fluent.SizeSmall, fluent.BadgeBrand, fluent.BadgeTint)
	g.syncBar = g.kit.ProgressBar(card, 0.62, fluent.ProgressThicknessLarge, fluent.Grow())
	row := g.kit.Row(card, fluent.Gap(fluent.SpacingMNudge), fluent.AlignItems(wenyi.AlignCenter))
	spinA := g.kit.Spinner(row, fluent.SizeMedium)
	g.tickers = append(g.tickers, spinA)
	g.kit.Text(row, "Syncing files with OneDrive…", fluent.Body1, fluent.TextColor(p.Foreground2), fluent.Wrap(false))
	_ = g.kit.Row(row, fluent.Grow())
	chip := wenyi.NewRow(row, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyCenter).
		Width(36).Height(36).
		Background(p.BrandBackground).
		Radius(fluent.RadiusLarge).
		Overflow(wenyi.OverflowHidden).
		FlexShrink(0))
	spinB := g.kit.Spinner(chip, fluent.SpinnerSmall, fluent.Inverted(), fluent.OnSurface(p.BrandBackground))
	g.tickers = append(g.tickers, spinB)
	badges := g.kit.Row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Badge(badges, "Up to date", fluent.BadgeTint, fluent.BadgeSuccess)
	g.kit.Badge(badges, "2 pending", fluent.BadgeTint, fluent.BadgeWarning)
	return card
}

func (g *gallery) buildPreviewCard(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingMNudge)
	head := g.cardHeader(card, "Live preview")
	_ = g.kit.Row(head, fluent.Grow())
	g.kit.Badge(head, "Fluent 2", fluent.BadgeTint, fluent.BadgeBrand)
	g.previewTitle = g.kit.Text(card, "Hello, Ada Lovelace!", fluent.Subtitle1, fluent.TextColor(p.Foreground1))
	g.previewBody = g.kit.Text(card, "Edit the profile form and this preview updates immediately.", fluent.Body1, fluent.TextColor(p.Foreground2))
	_ = g.kit.Divider(card)
	footer := g.kit.Row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Button(footer, "Continue", fluent.ButtonPrimary, fluent.SizeSmall, fluent.OnClick(func(*wenyi.Element) {
		g.setStatus("Preview continued")
	}))
	g.kit.Button(footer, "Later", fluent.ButtonSecondary, fluent.SizeSmall, fluent.OnClick(func(*wenyi.Element) {
		g.setStatus("Remind me later")
	}))
	_ = g.kit.Row(footer, fluent.Grow())
	help := g.kit.Button(footer, "What's new?", fluent.ButtonSubtle, fluent.SizeSmall)
	_ = g.kit.Tooltip(g.host, "Fluent 2 uses shared metrics, typography, icons and color tokens across every component.", fluent.Anchor(help))
	return card
}

func (g *gallery) onNameChanged(value string) {
	name := strings.TrimSpace(value)
	title := "Hello!"
	if name != "" {
		title = "Hello, " + name + "!"
	}
	if g.previewTitle != nil && g.previewTitle.Valid() {
		_ = g.previewTitle.SetText(title)
	}
	if g.welcomeCheck != nil && g.welcomeCheck.Valid() {
		_ = g.previewTitle.SetVisible(g.welcomeCheck.Checked())
	}
	g.setStatus("Profile updated")
}

func (g *gallery) onQuotaChanged(v float64) {
	if v < 0 {
		v = 0
	}
	if v > 100 {
		v = 100
	}
	if g.syncBar != nil && g.syncBar.Valid() {
		_ = g.syncBar.SetProgress(v / 100.0)
	}
	if g.pctText != nil && g.pctText.Valid() {
		_ = g.pctText.SetText(fmt.Sprintf("%d%%", int(math.Round(v))))
	}
	g.setStatus(fmt.Sprintf("Storage quota set to %d%%", int(math.Round(v))))
}

// ---- Controls tab -----------------------------------------------------------

func (g *gallery) buildControlsTab(panel *wenyi.Element) {
	row := g.kit.Row(panel, fluent.Gap(fluent.SpacingL), fluent.AlignItems(wenyi.AlignStart))
	left := g.kit.Column(row, fluent.Grow(), fluent.Gap(fluent.SpacingL))
	right := g.kit.Column(row, fluent.Width(380), fluent.Gap(fluent.SpacingL))
	g.buildFieldsCard(left)
	g.buildButtonsShowcaseCard(left)
	g.buildSelectionCard(right)
	g.buildSlidersCard(right)
}

func (g *gallery) buildFieldsCard(parent *wenyi.Element) *wenyi.Element {
	card := g.card(parent, fluent.SpacingM)
	g.cardHeader(card, "Text fields")
	names := g.kit.Row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignStart))
	g.kit.Field(names, "Full name", func(slot *wenyi.Element) {
		g.kit.TextBox(slot, "Ada Lovelace", fluent.Placeholder("Full name"))
	}, fluent.Required(), fluent.Grow())
	g.kit.Field(names, "Email address", func(slot *wenyi.Element) {
		g.kit.TextBox(slot, "ada@example.com", fluent.Placeholder("name@example.com"))
	}, fluent.Hint("Used for account notifications."), fluent.Grow())
	g.kit.Field(card, "API endpoint", func(slot *wenyi.Element) {
		g.kit.TextBox(slot, "http://localhost:8080", fluent.Invalid(), fluent.OnTextChange(func(v string) {
			g.setStatus("Endpoint: " + v)
		}))
	}, fluent.ErrorText("Enter a valid HTTPS URL."))
	readOnlyRow := g.kit.Row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	_ = g.kit.TextBox(readOnlyRow, "wenyi-fluent-2", fluent.ReadOnly(), fluent.Width(170))
	_ = g.kit.TextBox(readOnlyRow, "Disabled field", fluent.Disabled(), fluent.Width(170))
	_ = g.kit.TextBox(readOnlyRow, "", fluent.Placeholder("Placeholder"), fluent.Width(170))
	g.kit.Field(card, "Release notes", func(slot *wenyi.Element) {
		g.kit.TextArea(slot, "", fluent.Placeholder("Describe what changed in this release…"))
	}, fluent.Gap(0))
	return card
}

func (g *gallery) buildButtonsShowcaseCard(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingM)
	g.cardHeader(card, "Buttons & sizes")
	r1 := g.kit.Row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Button(r1, "Primary", fluent.ButtonPrimary, fluent.OnClick(func(*wenyi.Element) { g.setStatus("Primary action") }))
	g.kit.Button(r1, "Secondary", fluent.ButtonSecondary)
	g.kit.Button(r1, "Subtle", fluent.ButtonSubtle)
	g.kit.Button(r1, "Outline", fluent.ButtonOutline)
	g.kit.Button(r1, "Transparent", fluent.ButtonTransparent)
	g.kit.Button(r1, "Disabled", fluent.ButtonPrimary, fluent.Disabled())
	r2 := g.kit.Row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Button(r2, "Small", fluent.ButtonPrimary, fluent.SizeSmall)
	g.kit.Button(r2, "Medium", fluent.ButtonPrimary)
	g.kit.Button(r2, "Large", fluent.ButtonPrimary, fluent.SizeLarge)
	g.kit.Text(r2, "Sizes 24 · 32 · 40", fluent.Caption1, fluent.TextColor(p.Foreground3), fluent.Wrap(false))
	r3 := g.kit.Row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Button(r3, "New item", fluent.ButtonPrimary, fluent.Icon(fluent.IconAdd))
	g.kit.Button(r3, "Edit", fluent.ButtonSecondary, fluent.Icon(fluent.IconEdit))
	g.kit.Button(r3, "Delete", fluent.ButtonOutline, fluent.Icon(fluent.IconDelete))
	g.kit.Text(r3, "With icons", fluent.Caption1, fluent.TextColor(p.Foreground3), fluent.Wrap(false))
	r4 := g.kit.Row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.IconButton(r4, fluent.IconAdd, fluent.ButtonSubtle)
	g.kit.IconButton(r4, fluent.IconEdit, fluent.ButtonSubtle)
	g.kit.IconButton(r4, fluent.IconMore, fluent.ButtonSubtle)
	g.kit.IconButton(r4, fluent.IconDelete, fluent.ButtonOutline)
	g.kit.Text(r4, "Icon buttons", fluent.Caption1, fluent.TextColor(p.Foreground3), fluent.Wrap(false))
	return card
}

func (g *gallery) buildSelectionCard(parent *wenyi.Element) *wenyi.Element {
	card := g.card(parent, fluent.SpacingMNudge)
	head := g.cardHeader(card, "Selection controls")
	_ = g.kit.Row(head, fluent.Grow())
	g.registryBadge(head, "Registry", fluent.SizeSmall, fluent.BadgeInformative, fluent.BadgeTint)
	checks := g.kit.Row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Checkbox(checks, "Checked", true, fluent.OnChange(func(v bool) { g.setStatus(fmt.Sprintf("Checkbox: %v", v)) }))
	g.kit.Checkbox(checks, "Unchecked", false)
	checks2 := g.kit.Row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Checkbox(checks2, "Disabled", true, fluent.Disabled())
	g.kit.Checkbox(checks2, "Mixed", false, fluent.Indeterminate())
	radios := g.kit.Column(card, fluent.Gap(2))
	g.kit.Radio(radios, "Light appearance", true, fluent.RadioGroup(11), fluent.OnChange(func(v bool) {
		if v {
			g.setStatus("Appearance: Light")
		}
	}))
	g.kit.Radio(radios, "Dark appearance", false, fluent.RadioGroup(11), fluent.OnChange(func(v bool) {
		if v {
			g.setStatus("Appearance: Dark")
		}
	}))
	g.kit.Radio(radios, "High contrast", false, fluent.RadioGroup(11))
	switches := g.kit.Row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Switch(switches, "On", true, fluent.OnChange(func(v bool) { g.setStatus(fmt.Sprintf("Switch: %v", v)) }))
	g.kit.Switch(switches, "Small", false, fluent.SizeSmall)
	switches2 := g.kit.Row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Switch(switches2, "Disabled", true, fluent.Disabled())
	return card
}

func (g *gallery) buildSlidersCard(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingMNudge)
	g.cardHeader(card, "Sliders")
	row := g.kit.Row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Text(row, "Volume", fluent.Caption1, fluent.TextColor(p.Foreground2), fluent.Width(56), fluent.Wrap(false))
	g.kit.Slider(row, 35, fluent.Width(210), fluent.OnValueChange(func(v float64) {
		g.setStatus(fmt.Sprintf("Volume %d", int(math.Round(v))))
	}))
	row2 := g.kit.Row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Text(row2, "Small", fluent.Caption1, fluent.TextColor(p.Foreground2), fluent.Width(56), fluent.Wrap(false))
	g.kit.Slider(row2, 70, fluent.SizeSmall, fluent.Width(210))
	row3 := g.kit.Row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Text(row3, "Disabled", fluent.Caption1, fluent.TextColor(p.Foreground2), fluent.Width(56), fluent.Wrap(false))
	g.kit.Slider(row3, 40, fluent.Disabled(), fluent.Width(210))
	return card
}

// ---- Feedback tab -----------------------------------------------------------

func (g *gallery) buildFeedbackTab(panel *wenyi.Element) {
	row := g.kit.Row(panel, fluent.Gap(fluent.SpacingL), fluent.AlignItems(wenyi.AlignStart))
	left := g.kit.Column(row, fluent.Grow(), fluent.Gap(fluent.SpacingL))
	right := g.kit.Column(row, fluent.Width(380), fluent.Gap(fluent.SpacingL))
	g.buildProgressCard(left)
	g.buildBadgeGallery(left)
	g.buildSpinnerCard(right)
	g.buildInfoBarsCard(right)
}

func (g *gallery) buildProgressCard(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingM)
	g.cardHeader(card, "Progress")
	barRow := func(label string, value float64, tone fluent.ProgressTone, thickness fluent.ProgressThickness) (*wenyi.Element, *wenyi.Element) {
		r := g.kit.Row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
		g.kit.Text(r, label, fluent.Body1, fluent.TextColor(p.Foreground2), fluent.Width(96), fluent.Wrap(false))
		bar := g.kit.ProgressBar(r, value, tone, thickness, fluent.Grow())
		pct := g.kit.Text(r, fmt.Sprintf("%d%%", int(math.Round(value*100))), fluent.Caption1Strong, fluent.TextColor(p.Foreground3), fluent.Width(40), fluent.Wrap(false))
		return bar, pct
	}
	g.stepValues = []float64{0.20, 0.46, 0.72, 0.94}
	for _, spec := range []struct {
		label     string
		value     float64
		tone      fluent.ProgressTone
		thickness fluent.ProgressThickness
	}{
		{"Storage", 0.62, fluent.ProgressBrand, fluent.ProgressThicknessLarge},
		{"Update", 0.45, fluent.ProgressWarning, fluent.ProgressThicknessMedium},
		{"Backup", 1.0, fluent.ProgressSuccess, fluent.ProgressThicknessMedium},
		{"Upload", 0.30, fluent.ProgressError, fluent.ProgressThicknessLarge},
	} {
		bar, pct := barRow(spec.label, spec.value, spec.tone, spec.thickness)
		g.stepBars = append(g.stepBars, bar)
		g.stepPcts = append(g.stepPcts, pct)
	}
	indRow := g.kit.Row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Text(indRow, "Indeterminate", fluent.Body1, fluent.TextColor(p.Foreground2), fluent.Width(96), fluent.Wrap(false))
	_ = g.kit.ProgressBar(indRow, 0, fluent.Indeterminate(), fluent.ProgressThicknessLarge, fluent.Grow())
	_ = g.kit.Divider(card)

	actions := g.kit.Row(card, fluent.Gap(fluent.SpacingL), fluent.AlignItems(wenyi.AlignCenter))
	g.kit.Button(actions, "Step progress", fluent.ButtonSecondary, fluent.Icon(fluent.IconChevronRight), fluent.OnClick(func(*wenyi.Element) {
		g.stepIndex = (g.stepIndex + 1) % len(g.stepValues)
		next := g.stepValues[g.stepIndex]
		if len(g.stepBars) > 0 && g.stepBars[0] != nil && g.stepBars[0].Valid() {
			_ = g.stepBars[0].SetProgress(next)
		}
		if len(g.stepPcts) > 0 && g.stepPcts[0] != nil && g.stepPcts[0].Valid() {
			_ = g.stepPcts[0].SetText(fmt.Sprintf("%d%%", int(math.Round(next*100))))
		}
		g.setStatus(fmt.Sprintf("Storage progress stepped to %d%%", int(math.Round(next*100))))
	}))
	verticalGroup := func(label string, value float64, tone fluent.ProgressTone) {
		col := g.kit.Column(actions, fluent.Gap(fluent.SpacingXS), fluent.AlignItems(wenyi.AlignCenter))
		g.kit.Text(col, label, fluent.Caption1, fluent.TextColor(p.Foreground3), fluent.Wrap(false))
		_ = g.kit.ProgressBar(col, value, fluent.Vertical(), fluent.Width(4), fluent.Height(56), fluent.ProgressThicknessLarge, tone)
	}
	verticalGroup("40%", 0.4, fluent.ProgressBrand)
	verticalGroup("75%", 0.75, fluent.ProgressSuccess)
	g.kit.Text(actions, "Vertical bars share the 4px thickness and grow upward from the bottom edge.", fluent.Caption1, fluent.TextColor(p.Foreground3))
	return card
}

func (g *gallery) buildBadgeGallery(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingMNudge)
	g.cardHeader(card, "Badges & dividers")
	tones := []struct {
		text  string
		color fluent.BadgeColor
	}{
		{"Brand", fluent.BadgeBrand},
		{"Danger", fluent.BadgeDanger},
		{"Success", fluent.BadgeSuccess},
		{"Warning", fluent.BadgeWarning},
		{"Severe", fluent.BadgeSevere},
		{"Important", fluent.BadgeImportant},
		{"Informative", fluent.BadgeInformative},
	}
	for _, look := range []fluent.BadgeAppearance{fluent.BadgeFilled, fluent.BadgeTint, fluent.BadgeOutline, fluent.BadgeGhost} {
		r := g.kit.Row(card, fluent.Gap(fluent.SpacingS), fluent.AlignItems(wenyi.AlignCenter))
		g.kit.Text(r, string(look), fluent.Caption1, fluent.TextColor(p.Foreground3), fluent.Width(72), fluent.Wrap(false))
		for _, tone := range tones {
			g.kit.Badge(r, tone.text, tone.color, look)
		}
	}
	_ = g.kit.Divider(card)
	g.kit.Text(card, "Dividers · default · brand · subtle · strong", fluent.Caption1, fluent.TextColor(p.Foreground3))
	_ = g.kit.Divider(card)
	_ = g.kit.Divider(card, fluent.DividerBrand)
	_ = g.kit.Divider(card, fluent.DividerSubtle)
	_ = g.kit.Divider(card, fluent.DividerStrong)
	return card
}

func (g *gallery) buildSpinnerCard(parent *wenyi.Element) *wenyi.Element {
	p := g.kit.Palette()
	card := g.card(parent, fluent.SpacingM)
	g.cardHeader(card, "Spinners")
	row := g.kit.Row(card, fluent.Gap(fluent.SpacingL), fluent.AlignItems(wenyi.AlignCenter))
	for _, size := range []fluent.SpinnerSize{
		fluent.SpinnerExtraTiny, fluent.SpinnerTiny, fluent.SpinnerExtraSmall,
		fluent.SpinnerSmall, fluent.SpinnerMedium, fluent.SpinnerLarge, fluent.SpinnerExtraLarge,
	} {
		spin := g.kit.Spinner(row, size)
		g.tickers = append(g.tickers, spin)
	}
	r2 := g.kit.Row(card, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
	chip := wenyi.NewRow(r2, wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyCenter).
		Width(44).Height(44).
		Background(p.BrandBackground).
		Radius(fluent.RadiusLarge).
		FlexShrink(0))
	invSpin := g.kit.Spinner(chip, fluent.SpinnerMedium, fluent.Inverted(), fluent.OnSurface(p.BrandBackground))
	g.tickers = append(g.tickers, invSpin)
	g.kit.Text(r2, "Inverted spinner on a brand surface", fluent.Body1, fluent.TextColor(p.Foreground2))
	g.kit.Text(card, "Spinner sizes 16 / 20 / 24 / 28 / 32 / 36 / 40px with brand stroke arcs. Call Tick(dt) to advance rotation.", fluent.Caption1, fluent.TextColor(p.Foreground3))
	return card
}

func (g *gallery) buildInfoBarsCard(parent *wenyi.Element) *wenyi.Element {
	card := g.card(parent, fluent.SpacingMNudge)
	g.cardHeader(card, "Info bars")
	_ = g.kit.InfoBar(card, "Heads up", "A new Fluent 2 kit version is available to install.", fluent.InfoBarInfo, fluent.Dismissible(), fluent.OnDismiss(func(*wenyi.Element) {
		g.setStatus("Info bar dismissed")
	}))
	_ = g.kit.InfoBar(card, "Saved", "Your workspace changes were saved successfully.", fluent.InfoBarSuccess, fluent.Dismissible())
	_ = g.kit.InfoBar(card, "Storage almost full", "Only 200 MB remains on this device.", fluent.InfoBarWarning, fluent.Dismissible())
	_ = g.kit.InfoBar(card, "Deployment failed", "Build 42 exited with an error. Review the logs and retry.", fluent.InfoBarDanger, fluent.Dismissible())
	return card
}

// ---- Dialog -----------------------------------------------------------------

func (g *gallery) buildDialog(parent *wenyi.Element) {
	g.dialog = g.kit.ContentDialog(parent, "Create a new item",
		"Add this Fluent 2 component to your workspace. You can change the details at any time.",
		fluent.ConfirmLabel("Create"),
		fluent.CancelLabel("Cancel"),
		fluent.DialogBody(func(body *wenyi.Element) {
			g.kit.Field(body, "Item name", func(slot *wenyi.Element) {
				g.dialogInput = g.kit.TextBox(slot, "Fluent 2 workspace", fluent.Placeholder("Item name"))
			})
			row := g.kit.Row(body, fluent.Gap(fluent.SpacingM), fluent.AlignItems(wenyi.AlignCenter))
			_ = g.kit.Checkbox(row, "Pin to sidebar", true)
			_ = g.kit.Switch(row, "Notify team", false, fluent.SizeSmall)
		}),
		fluent.OnConfirm(func(*wenyi.Element) {
			name := "Untitled item"
			if g.dialogInput != nil && g.dialogInput.Valid() {
				if v := strings.TrimSpace(g.dialogInput.Text()); v != "" {
					name = v
				}
			}
			g.setStatus("Created “" + name + "”")
		}),
		fluent.OnCancel(func(*wenyi.Element) {
			g.setStatus("Dialog canceled")
		}),
	)
}
