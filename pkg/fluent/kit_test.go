// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"os"
	"sort"
	"strings"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestKitIdentityAndOptions(t *testing.T) {
	k := fluent.New()
	if k.Name() != "fluent" || k.Namespace() != "fluent" {
		t.Fatalf("default name/namespace = %q/%q", k.Name(), k.Namespace())
	}
	if k.Palette() != fluent.LightPalette() {
		t.Fatalf("default palette is not the official light palette")
	}
	if k.IsDark() {
		t.Fatalf("default kit reports dark")
	}
	custom := fluent.New(
		fluent.WithNamespace("acme"),
		fluent.WithPalette(fluent.DarkPalette()),
		fluent.WithFontDir("Z:\\missing-font-dir"),
	)
	if custom.Name() != "acme" || custom.Namespace() != "acme" {
		t.Fatalf("custom namespace = %q", custom.Name())
	}
	if custom.Palette() != fluent.DarkPalette() || !custom.IsDark() {
		t.Fatalf("custom palette was not copied into the kit")
	}
	// Nil options are ignored.
	withNil := fluent.New(nil, fluent.WithPalette(fluent.DarkPalette()), nil)
	if withNil.Palette() != fluent.DarkPalette() {
		t.Fatalf("nil option affected kit construction")
	}
	// A nil receiver is safe for read-only accessors.
	var nilKit *fluent.Kit
	if nilKit.Name() != "" || nilKit.Namespace() != "" {
		t.Fatalf("nil kit name should be empty")
	}
	if nilKit.Palette() != fluent.LightPalette() {
		t.Fatalf("nil kit palette should fall back to light")
	}
	if nilKit.IsDark() {
		t.Fatalf("nil kit should not report dark")
	}
}

func TestKitImplementsWenyiKit(t *testing.T) {
	var _ wenyi.Kit = fluent.New()
}

func TestInstallRegistersNamespacedComponents(t *testing.T) {
	app := newTestApp(t, 640, 480)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("App.Use: %v", err)
	}
	if installed := app.InstalledKits(); len(installed) != 1 || installed[0] != "fluent" {
		t.Fatalf("InstalledKits = %v", installed)
	}
	expected := []string{
		"fluent.badge", "fluent.button", "fluent.card", "fluent.checkbox", "fluent.column",
		"fluent.contextmenu", "fluent.dialog", "fluent.divider", "fluent.field", "fluent.icon", "fluent.infobar",
		"fluent.listview", "fluent.mediaview", "fluent.progressbar", "fluent.radio",
		"fluent.row", "fluent.slider", "fluent.spinner", "fluent.surface", "fluent.switch",
		"fluent.searchbox", "fluent.numberbox", "fluent.rating", "fluent.tag",
		"fluent.avatar", "fluent.presence", "fluent.persona", "fluent.skeleton",
		"fluent.expander", "fluent.accordion", "fluent.pagination",
		"fluent.togglebutton", "fluent.menubutton", "fluent.splitbutton",
		"fluent.compoundbutton", "fluent.hyperlinkbutton", "fluent.dropdown", "fluent.combobox",
		"fluent.calendar", "fluent.datepicker", "fluent.timepicker", "fluent.colorpicker",
		"fluent.tagpicker", "fluent.peoplepicker", "fluent.menu", "fluent.menubar", "fluent.commandbar",
		"fluent.popover", "fluent.flyout", "fluent.notificationmanager", "fluent.toast", "fluent.drawer", "fluent.overlaydrawer",
		"fluent.navigationview", "fluent.breadcrumb", "fluent.teachingtip", "fluent.coachmark", "fluent.treeview", "fluent.datagrid",
		"fluent.scrollarea", "fluent.scrollbar",
		"fluent.tabs", "fluent.term", "fluent.text", "fluent.textarea", "fluent.textbox",
		"fluent.toggle", "fluent.tooltip", "fluent.view3d",
	}
	names := app.ComponentNames()
	if len(names) != len(expected) {
		t.Fatalf("registered %d components, want %d: %v", len(names), len(expected), names)
	}
	for _, name := range expected {
		def, ok := app.ComponentDef(name)
		if !ok {
			t.Errorf("component %q is not registered", name)
			continue
		}
		if def.Factory == nil {
			t.Errorf("component %q has nil factory", name)
		}
		if !strings.HasPrefix(def.Summary, "Fluent 2 ") {
			t.Errorf("component %q summary = %q", name, def.Summary)
		}
	}
	if _, ok := app.ComponentDef("fluent.missing"); ok {
		t.Errorf("unexpected component fluent.missing")
	}
	if _, ok := app.ComponentDef("other.button"); ok {
		t.Errorf("unregistered namespace resolved")
	}
}

func TestFontVariantsLoadedFromSystemFonts(t *testing.T) {
	fontDir := `C:\Windows\Fonts`
	exists := func(name string) bool {
		_, err := os.Stat(fontDir + `\` + name)
		return err == nil
	}
	regular := ""
	switch {
	case exists("SegUIVar.ttf"):
		regular = "SegUIVar.ttf"
	case exists("segoeui.ttf"):
		regular = "segoeui.ttf"
	}
	iconFont := ""
	for _, candidate := range []string{"SegoeIcons.ttf", "segmdl2.ttf", "seguisym.ttf"} {
		if exists(candidate) {
			iconFont = candidate
			break
		}
	}
	app := newTestApp(t, 320, 200)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("install: %v", err)
	}
	variants := strings.Join(kit.LoadedFontVariants(), ",")
	if regular != "" {
		if want := "regular=" + regular; !strings.Contains(variants, want) {
			t.Errorf("LoadedFontVariants = %q, missing %q", variants, want)
		}
	}
	for _, want := range []string{"semibold=seguisb.ttf", "bold=segoeuib.ttf"} {
		name := strings.TrimPrefix(want, strings.SplitN(want, "=", 2)[0]+"=")
		if exists(name) && !strings.Contains(variants, want) {
			t.Errorf("LoadedFontVariants = %q, missing %q", variants, want)
		}
	}
	if iconFont != "" {
		if want := "icons=" + iconFont; !strings.Contains(variants, want) {
			t.Errorf("LoadedFontVariants = %q, missing %q", variants, want)
		}
		if got := kit.LoadedIconFont(); got != iconFont {
			t.Errorf("LoadedIconFont = %q, want %q", got, iconFont)
		}
	} else if got := kit.LoadedIconFont(); got != "" {
		t.Errorf("LoadedIconFont = %q without system icon fonts", got)
	}
	// A kit with a missing font directory degrades to the default font and
	// deterministic icon fallback while still registering and rendering.
	fallback := fluent.New(fluent.WithNamespace("fallback"), fluent.WithFontDir(t.TempDir()))
	if err := app.Use(fallback); err != nil {
		t.Fatalf("install fallback kit: %v", err)
	}
	if got := fallback.LoadedFontVariants(); len(got) != 0 {
		t.Errorf("fallback kit unexpectedly loaded fonts: %v", got)
	}
	if got := fallback.LoadedIconFont(); got != "" {
		t.Errorf("fallback kit unexpectedly loaded icon font: %q", got)
	}
	if got := fallback.ResolvedIconText(fluent.IconAdd); got == "" {
		t.Errorf("fallback icon resolution returned empty text")
	}
	win := newTestWindow(t, app, 320, 200)
	root := resetRoot(t, win, fallback.Palette().Background2)
	btn := fallback.Button(root, "No fonts", fluent.ButtonPrimary, fluent.Icon(fluent.IconAdd))
	commit(t, win)
	if btn.Err() != nil {
		t.Fatalf("button with fallback fonts has error: %v", btn.Err())
	}
	if layoutOf(t, btn).H < 31 {
		t.Fatalf("fallback-font button height = %v", layoutOf(t, btn).H)
	}
	tree := readTree(t, win)
	if !tree.hasText("No fonts") {
		t.Errorf("fallback icon+label button did not render label")
	}
	requireDebugNames(t, tree, "fallback.button.icon")
	if tree.hasText("+") {
		t.Errorf("fallback icon unexpectedly used Unicode symbol text instead of bundled vector")
	}
}

func TestInstallDuplicateDetectedBeforePartialRegistration(t *testing.T) {
	app := newTestApp(t, 320, 200)
	if err := app.Use(fluent.New()); err != nil {
		t.Fatalf("first install: %v", err)
	}
	if err := app.Use(fluent.New()); err == nil {
		t.Fatalf("expected duplicate kit error")
	}
	// Direct Install on a fresh kit must reject an already-registered namespace
	// without adding any components.
	before := app.ComponentNames()
	if err := fluent.New().Install(app); err == nil {
		t.Fatalf("expected Install error for already registered namespace")
	}
	after := app.ComponentNames()
	if len(before) != len(after) {
		t.Fatalf("failed Install changed registry: %d -> %d", len(before), len(after))
	}

	// A partially conflicting namespace is rejected up front.
	partial := fluent.New(fluent.WithNamespace("partial"))
	if err := app.RegisterComponent(wenyi.ComponentDef{
		Name: "partial.button",
		Factory: func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			return wenyi.NewText(parent, "conflict", wenyi.NewStyle(), wenyi.NewTextStyle()), nil
		},
	}); err != nil {
		t.Fatalf("seed component: %v", err)
	}
	if err := app.Use(partial); err == nil {
		t.Fatalf("expected conflict error for partial namespace")
	}
	names := app.ComponentNames()
	for _, name := range names {
		if strings.HasPrefix(name, "partial.") && name != "partial.button" {
			t.Fatalf("partial Install left component behind: %s", name)
		}
	}
	// Invalid namespace is rejected by App.Use via the kit Name contract.
	bad := fluent.New(fluent.WithNamespace("bad name"))
	if err := app.Use(bad); err == nil {
		t.Fatalf("expected invalid namespace error")
	}
	// An invalid namespace set directly is also rejected by Install.
	badDot := fluent.New(fluent.WithNamespace("bad.name"))
	if err := badDot.Install(app); err == nil {
		t.Fatalf("expected Install to reject dotted namespace")
	}
}

func TestPerAppRegistryIsolation(t *testing.T) {
	app1 := newTestApp(t, 320, 200)
	kit1 := fluent.New(fluent.WithNamespace("alpha"))
	if err := app1.Use(kit1); err != nil {
		t.Fatalf("app1 install: %v", err)
	}
	if _, ok := app1.ComponentDef("alpha.button"); !ok {
		t.Fatalf("alpha.button missing on app1")
	}
	app1.Close()

	app2 := newTestApp(t, 320, 200)
	kit2 := fluent.New(fluent.WithNamespace("beta"), fluent.WithPalette(fluent.DarkPalette()))
	if err := app2.Use(kit2); err != nil {
		t.Fatalf("app2 install: %v", err)
	}
	if _, ok := app2.ComponentDef("alpha.button"); ok {
		t.Fatalf("alpha.button leaked into app2")
	}
	if _, ok := app2.ComponentDef("beta.button"); !ok {
		t.Fatalf("beta.button missing on app2")
	}
	if got := app2.ComponentNames(); len(got) == 0 {
		t.Fatalf("app2 has no components")
	}
	// Ordering sanity for registry names.
	names := append([]string(nil), app2.ComponentNames()...)
	if !sort.StringsAreSorted(names) {
		t.Fatalf("ComponentNames is not sorted: %v", names)
	}
}

func TestWithPaletteDerivedKitKeepsFontsAndOriginalUnchanged(t *testing.T) {
	app := newTestApp(t, 320, 200)
	light := fluent.New()
	if err := app.Use(light); err != nil {
		t.Fatalf("install: %v", err)
	}
	dark := light.WithPalette(fluent.DarkPalette())
	if light.Palette() != fluent.LightPalette() {
		t.Fatalf("WithPalette mutated original palette")
	}
	if dark.Palette() != fluent.DarkPalette() || !dark.IsDark() {
		t.Fatalf("derived kit palette = %v", dark.Palette().Name)
	}
	if dark.Name() != "fluent" {
		t.Fatalf("derived kit namespace = %q", dark.Name())
	}
	win := newTestWindow(t, app, 320, 200)
	root := resetRoot(t, win, fluent.LightPalette().Background2)
	btn := dark.Button(root, "Dark", fluent.ButtonPrimary)
	if btn.Err() != nil {
		t.Fatalf("derived kit button error: %v", btn.Err())
	}
	commit(t, win)
	img := capture(t, win)
	// Dark palette brand background (#115ea3) is used by the derived kit even
	// though the original kit was installed with the light palette.
	if _, _, ok := img.findColor(layoutOf(t, btn), fluent.DarkPalette().BrandBackground, 2); !ok {
		t.Fatalf("derived kit primary button did not paint dark brand background")
	}
	if _, _, ok := img.findColor(layoutOf(t, btn), fluent.LightPalette().BrandBackground, 2); ok {
		t.Fatalf("derived kit painted light brand background")
	}
}

func TestPaletteIsolationBetweenKitsInOneApp(t *testing.T) {
	app := newTestApp(t, 520, 240)
	light := fluent.New(fluent.WithNamespace("light-kit"), fluent.WithPalette(fluent.LightPalette()))
	dark := fluent.New(fluent.WithNamespace("dark-kit"), fluent.WithPalette(fluent.DarkPalette()))
	if err := app.Use(light); err != nil {
		t.Fatalf("install light: %v", err)
	}
	if err := app.Use(dark); err != nil {
		t.Fatalf("install dark: %v", err)
	}
	if len(app.InstalledKits()) != 2 {
		t.Fatalf("InstalledKits = %v", app.InstalledKits())
	}
	win := newTestWindow(t, app, 520, 240)
	root := resetRoot(t, win, fluent.LightPalette().Background2)
	row := light.Row(root, fluent.Padding(16), fluent.Gap(16))
	lightBtn := light.Button(row, "Light", fluent.ButtonPrimary)
	darkBtn := dark.Button(row, "Dark", fluent.ButtonPrimary)
	lightCard := light.Card(row, fluent.Padding(12))
	_ = light.Text(lightCard, "Light card", fluent.Body1)
	darkCard := dark.Card(row, fluent.Padding(12))
	_ = dark.Text(darkCard, "Dark card", fluent.Body1)
	commit(t, win)
	img := capture(t, win)
	if _, _, ok := img.findColor(layoutOf(t, lightBtn), fluent.LightPalette().BrandBackground, 2); !ok {
		t.Errorf("light kit button lacks light brand background")
	}
	if _, _, ok := img.findColor(layoutOf(t, darkBtn), fluent.DarkPalette().BrandBackground, 2); !ok {
		t.Errorf("dark kit button lacks dark brand background")
	}
	if _, _, ok := img.findColor(layoutOf(t, darkCard), fluent.DarkPalette().Background1, 2); !ok {
		t.Errorf("dark kit card lacks dark Background1")
	}
	// The light root background stays light around the controls.
	if px := img.at(2, 2); !colorNear(px, fluent.LightPalette().Background2, 2) {
		t.Errorf("root background = %+v, want light Background2", px)
	}
}
