// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
)

func readWindowsFont(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join(`C:\Windows\Fonts`, name)
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		t.Skipf("Windows font %s unavailable: %v", path, err)
	}
	return data
}

func TestFontSourceBytesAndPathWithoutTempFiles(t *testing.T) {
	regularData := readWindowsFont(t, "segoeui.ttf")
	semiboldPath := filepath.Join(`C:\Windows\Fonts`, "seguisb.ttf")

	app := newTestApp(t, 520, 320)
	design := fluent.WinUIDesign(fluent.LightPalette())
	design.Icons.Files = []string{"missing-icon-font.ttf"}
	// Only explicit sources are configured: regular from bytes, semibold from
	// a path, bold intentionally missing so it falls back to semibold/regular.
	design.Fonts = fluent.FontSpec{
		RegularSources:  []fluent.FontSource{fluent.FontSourceFromBytes("app-regular.ttf", regularData)},
		SemiboldSources: []fluent.FontSource{fluent.FontSourceFromPath(semiboldPath)},
		BoldSources: []fluent.FontSource{
			fluent.FontSourceFromBytes("invalid-bold.ttf", []byte("not a font")),
			{Name: "missing-bold.ttf", Path: filepath.Join(t.TempDir(), "missing.ttf")},
		},
	}
	kit := fluent.New(fluent.WithDesign(design))
	// Caller-owned source bytes cannot mutate the Kit's copy.
	design.Fonts.RegularSources[0].Data[0] = 0
	if err := app.Use(kit); err != nil {
		t.Fatalf("App.Use: %v", err)
	}
	variants := kit.LoadedFontVariants()
	if !containsString(variants, "regular=app-regular.ttf") {
		t.Errorf("loaded variants = %v, want regular=app-regular.ttf", variants)
	}
	if !containsString(variants, "semibold=seguisb.ttf") {
		t.Errorf("loaded variants = %v, want semibold=seguisb.ttf", variants)
	}
	for _, v := range variants {
		if strings.HasPrefix(v, "bold=") {
			t.Errorf("invalid/missing bold source unexpectedly loaded: %v", variants)
		}
	}
	if kit.LoadedIconFont() != "" {
		t.Errorf("icon font unexpectedly loaded: %q", kit.LoadedIconFont())
	}

	p := kit.Palette()
	win := newTestWindow(t, app, 520, 320)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(8))
	kit.Text(col, "Regular text from bytes", fluent.Body1)
	kit.Text(col, "Semibold text from path", fluent.Body1Strong)
	kit.Text(col, "Bold falls back predictably", fluent.Body1Stronger)
	kit.Button(col, "Save", fluent.ButtonPrimary)
	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	tree := readTree(t, win)
	for _, marker := range []string{"Regular text from bytes", "Semibold text from path", "Bold falls back predictably", "Save"} {
		if !tree.hasText(marker) {
			t.Errorf("tree missing %q", marker)
		}
	}
}

func TestWithFontSourceOptionAndFallbackChain(t *testing.T) {
	regularData := readWindowsFont(t, "segoeui.ttf")
	app := newTestApp(t, 460, 280)
	kit := fluent.New(
		fluent.WithFontDir(t.TempDir()),
		fluent.WithFontSource(fluent.FontWeightRegular, fluent.FontSourceFromBytes("opt-regular.ttf", regularData)),
		fluent.WithFontSource(fluent.FontWeightSemibold, fluent.FontSource{Name: "missing.ttf", Path: filepath.Join(t.TempDir(), "missing.ttf")}),
	)
	if err := app.Use(kit); err != nil {
		t.Fatalf("App.Use: %v", err)
	}
	variants := kit.LoadedFontVariants()
	if !containsString(variants, "regular=opt-regular.ttf") {
		t.Errorf("loaded variants = %v, want regular=opt-regular.ttf", variants)
	}
	for _, v := range variants {
		if strings.HasPrefix(v, "semibold=") || strings.HasPrefix(v, "bold=") {
			t.Errorf("missing semibold/bold source unexpectedly loaded: %v", variants)
		}
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 460, 280)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(8))
	body := kit.Text(col, "Body", fluent.Body1)
	strong := kit.Text(col, "Strong", fluent.Body1Strong)
	commit(t, win)
	// Missing semibold falls back to regular without breaking role line boxes.
	if got, want := layoutOf(t, body).H, fluent.Typography(fluent.Body1).LineHeight; got != want {
		t.Errorf("body line box = %v, want %v", got, want)
	}
	if got, want := layoutOf(t, strong).H, fluent.Typography(fluent.Body1Strong).LineHeight; got != want {
		t.Errorf("strong line box = %v, want %v", got, want)
	}
}

func TestMissingFontsFallbackPredictably(t *testing.T) {
	app := newTestApp(t, 460, 280)
	kit := fluent.New(fluent.WithFontDir(t.TempDir()))
	if err := app.Use(kit); err != nil {
		t.Fatalf("App.Use: %v", err)
	}
	if variants := kit.LoadedFontVariants(); len(variants) != 0 {
		t.Errorf("missing font dir loaded variants: %v", variants)
	}
	if got := kit.LoadedIconFont(); got != "" {
		t.Errorf("missing font dir loaded icon font: %q", got)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 460, 280)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(16), fluent.Gap(8))
	for _, role := range []fluent.TextRole{fluent.Body1, fluent.Body1Strong, fluent.Body1Stronger, fluent.Caption1, fluent.Title3} {
		el := kit.Text(col, "Fallback "+string(role), role)
		commit(t, win)
		if got, want := layoutOf(t, el).H, fluent.Typography(role).LineHeight; got != want {
			t.Errorf("%s line box = %v, want %v", role, got, want)
		}
	}
	// Missing fonts still render text and bundled vector icons.
	img := capture(t, win)
	if img == nil {
		t.Fatalf("capture failed")
	}
}

func TestFontSourcePathDesignValueIsolation(t *testing.T) {
	regularData := readWindowsFont(t, "segoeui.ttf")
	design := fluent.WinUIDesign(fluent.LightPalette())
	design.Fonts.RegularSources = []fluent.FontSource{fluent.FontSourceFromBytes("isolation.ttf", regularData)}
	kit := fluent.New(fluent.WithDesign(design))
	design.Fonts.RegularSources[0].Data[0] ^= 0xFF
	copied := kit.Design()
	if len(copied.Fonts.RegularSources) != 1 || copied.Fonts.RegularSources[0].Name != "isolation.ttf" {
		t.Fatalf("design font source copy = %+v", copied.Fonts.RegularSources)
	}
	if copied.Fonts.RegularSources[0].Data[0] == design.Fonts.RegularSources[0].Data[0] {
		t.Errorf("Kit Design font source data was mutated through caller slice")
	}
	// Verify the Kit can still install the copied bytes.
	app := newTestApp(t, 320, 200)
	if err := app.Use(kit); err != nil {
		t.Fatalf("install isolation kit: %v", err)
	}
	if !containsString(kit.LoadedFontVariants(), "regular=isolation.ttf") {
		t.Errorf("loaded variants = %v, want regular=isolation.ttf", kit.LoadedFontVariants())
	}
}

func containsString(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}
