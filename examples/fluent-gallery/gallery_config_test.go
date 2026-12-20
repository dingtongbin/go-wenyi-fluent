// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dingtongbin/go-wenyi/config"
	"github.com/dingtongbin/go-wenyi/i18n"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func clearGalleryConfigEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"WENYI_GALLERY_UI_LOCALE",
		"WENYI_GALLERY_UI_SECTION",
		"WENYI_GALLERY_UI_ITEMS",
	} {
		previous, existed := os.LookupEnv(name)
		if err := os.Unsetenv(name); err != nil {
			t.Fatalf("unset %s: %v", name, err)
		}
		t.Cleanup(func() {
			if existed {
				_ = os.Setenv(name, previous)
			} else {
				_ = os.Unsetenv(name)
			}
		})
	}
}

func writeConfigFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "gallery.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func requireUsageError(t *testing.T, err error, wantSubstring string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error containing %q, got nil", wantSubstring)
	}
	if code := exitCodeForError(err); code != 2 {
		t.Fatalf("exit code = %d, want 2 (err: %v)", code, err)
	}
	if wantSubstring != "" && !strings.Contains(err.Error(), wantSubstring) {
		t.Fatalf("error %q does not contain %q", err, wantSubstring)
	}
}

func TestGalleryConfigDefaultsNativeSliceAndValidation(t *testing.T) {
	clearGalleryConfigEnv(t)
	app := newGalleryTestApp(t, 1200, 840)
	g, err := newGallery(app, options{width: 1200, height: 840, headless: true})
	if err != nil {
		t.Fatalf("newGallery defaults: %v", err)
	}
	t.Cleanup(g.close)

	if g.cfg == nil || g.cfg.Slice() == 0 || g.cfg.SliceID() != config.DefaultSliceID {
		t.Fatalf("config service slice = %v id=%d, want default %d", g.cfg.Slice(), g.cfg.SliceID(), config.DefaultSliceID)
	}
	if g.i18n == nil || g.i18n.Slice() == 0 || g.i18n.SliceID() != i18n.DefaultSliceID {
		t.Fatalf("i18n service slice = %v id=%d, want default %d", g.i18n.Slice(), g.i18n.SliceID(), i18n.DefaultSliceID)
	}
	if config.DefaultSliceID == gallerySliceID || i18n.DefaultSliceID == gallerySliceID || config.DefaultSliceID == i18n.DefaultSliceID {
		t.Fatalf("slice IDs collide: config=%#x i18n=%#x gallery=%#x", config.DefaultSliceID, i18n.DefaultSliceID, gallerySliceID)
	}
	if g.initialSection != mustSectionIndex(sectionOverview) || g.initialItems != 6 {
		t.Fatalf("defaults section=%d items=%d, want overview/6", g.initialSection, g.initialItems)
	}
	if locale, err := g.i18n.CurrentLocale(); err != nil || locale != localeEnglish {
		t.Fatalf("default locale = %q err=%v, want en", locale, err)
	}
	for key, want := range map[string]string{"ui.locale": "en", "ui.section": "overview"} {
		got, err := g.cfg.String(key)
		if err != nil || got != want {
			t.Fatalf("config %s = %q err=%v, want %q", key, got, err, want)
		}
	}
	if items, err := g.cfg.Int64("ui.items"); err != nil || items != 6 {
		t.Fatalf("config ui.items = %d err=%v, want 6", items, err)
	}
	// Values live in the config service's native AppStore slice.
	storeKey, err := g.cfg.StoreKey("ui.locale")
	if err != nil {
		t.Fatalf("StoreKey: %v", err)
	}
	nativeLocale, err := app.Runtime().Store().Get(g.cfg.Slice(), storeKey)
	if err != nil || nativeLocale.Kind != wenyi.KindString || nativeLocale.String != "en" {
		t.Fatalf("native config locale = %+v err=%v", nativeLocale, err)
	}
	if g.sliceInt(keyTagCount) != 6 {
		t.Fatalf("initial tag count = %d, want 6", g.sliceInt(keyTagCount))
	}
	for i, want := range g.loc.initialTagTexts(6) {
		if got := g.sliceString(tagKey(i)); got != want {
			t.Fatalf("initial tag %d = %q, want %q", i, got, want)
		}
	}
	if g.view != nil {
		t.Fatalf("newGallery without start should not build a view yet")
	}

	// Invalid config files fail with exit code 2 and leave no service/slice
	// behind. The same fresh app can still create a valid gallery afterwards.
	app2 := newGalleryTestApp(t, 1200, 840)
	invalidCases := []struct {
		name    string
		content string
		want    string
	}{
		{"malformed json", `{"ui.locale":`, "config"},
		{"unknown key", `{"ui.unknown": 1}`, "ui.unknown"},
		{"invalid locale", `{"ui.locale": "fr"}`, "ui.locale"},
		{"invalid section", `{"ui.section": "missing"}`, "ui.section"},
		{"items too small", `{"ui.items": 0}`, "ui.items"},
		{"items too large", `{"ui.items": 33}`, "ui.items"},
		{"wrong type", `{"ui.items": "six"}`, "ui.items"},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfigFile(t, tc.content)
			bad, err := newGallery(app2, options{width: 1200, height: 840, headless: true, configFile: path})
			if bad != nil {
				t.Fatalf("newGallery returned gallery on invalid config")
			}
			requireUsageError(t, err, tc.want)
		})
	}
	if _, err := openGalleryConfig(app2, options{width: 1200, height: 840, locale: "fr"}); err == nil {
		t.Fatalf("invalid CLI locale accepted")
	} else {
		requireUsageError(t, err, "locale")
	}
	if _, err := openGalleryConfig(app2, options{width: 1200, height: 840, section: "missing"}); err == nil {
		t.Fatalf("invalid CLI section accepted")
	} else {
		requireUsageError(t, err, "section")
	}
	if _, err := openGalleryConfig(app2, options{width: 1200, height: 840, tabSet: true, tab: 7}); err == nil {
		t.Fatalf("invalid CLI tab accepted")
	} else {
		requireUsageError(t, err, "tab")
	}
	// Default slice was not consumed by the failed attempts: a valid service
	// can still be created on the same App.
	g2, err := newGallery(app2, options{width: 1200, height: 840, headless: true})
	if err != nil {
		t.Fatalf("newGallery after invalid config attempts: %v", err)
	}
	t.Cleanup(g2.close)
}

func TestGalleryConfigPrecedenceCLIOverrideAndStartup(t *testing.T) {
	clearGalleryConfigEnv(t)

	t.Run("file overrides defaults and drives startup", func(t *testing.T) {
		path := writeConfigFile(t, `{"ui.locale":"zh-Hans","ui.section":"buttons","ui.items":4}`)
		g, win := newGalleryTestEnv(t, options{configFile: path})
		if g.view.section != mustSectionIndex(sectionButtons) || g.initialSection != mustSectionIndex(sectionButtons) {
			t.Fatalf("file section not applied: view=%d initial=%d", g.view.section, g.initialSection)
		}
		if locale, err := g.i18n.CurrentLocale(); err != nil || locale != localeChinese {
			t.Fatalf("file locale = %q err=%v, want %s", locale, err, localeChinese)
		}
		if g.initialItems != 4 || g.sliceInt(keyTagCount) != 4 {
			t.Fatalf("file items not applied: initial=%d count=%d", g.initialItems, g.sliceInt(keyTagCount))
		}
		for i, want := range g.loc.initialTagTexts(4) {
			if got := g.sliceString(tagKey(i)); got != want {
				t.Fatalf("file startup tag %d = %q, want %q", i, got, want)
			}
		}
		tree := commitTree(t, win)
		if !treeHasText(tree, g.loc.sectionTitle(mustSectionIndex(sectionButtons))) {
			t.Fatalf("zh buttons page title missing")
		}
		if !treeHasText(tree, g.loc.sectionNav(mustSectionIndex(sectionButtons))) {
			t.Fatalf("zh buttons nav label missing")
		}
		if treeHasText(tree, "Appearances & sizes") {
			t.Fatalf("English copy leaked into zh startup tree")
		}
	})

	t.Run("environment overrides file", func(t *testing.T) {
		path := writeConfigFile(t, `{"ui.locale":"zh-Hans","ui.section":"buttons","ui.items":4}`)
		t.Setenv("WENYI_GALLERY_UI_LOCALE", "en")
		t.Setenv("WENYI_GALLERY_UI_SECTION", "sliders")
		t.Setenv("WENYI_GALLERY_UI_ITEMS", "9")
		g, _ := newGalleryTestEnv(t, options{configFile: path})
		if locale, _ := g.i18n.CurrentLocale(); locale != localeEnglish {
			t.Fatalf("env locale = %q, want en", locale)
		}
		if g.view.section != mustSectionIndex(sectionSliders) {
			t.Fatalf("env section = %d, want sliders (%d)", g.view.section, mustSectionIndex(sectionSliders))
		}
		if g.initialItems != 9 || g.sliceInt(keyTagCount) != 9 {
			t.Fatalf("env items = %d/%d, want 9", g.initialItems, g.sliceInt(keyTagCount))
		}
		wantTags := g.loc.initialTagTexts(9)
		for i, want := range wantTags {
			if got := g.sliceString(tagKey(i)); got != want {
				t.Fatalf("env tag %d = %q, want %q", i, got, want)
			}
		}
		if !strings.Contains(wantTags[8], "9") {
			t.Fatalf("generated tag for item 9 = %q", wantTags[8])
		}
	})

	t.Run("CLI flags override environment and file", func(t *testing.T) {
		path := writeConfigFile(t, `{"ui.locale":"en","ui.section":"buttons","ui.items":4}`)
		t.Setenv("WENYI_GALLERY_UI_LOCALE", "en")
		t.Setenv("WENYI_GALLERY_UI_SECTION", "sliders")
		t.Setenv("WENYI_GALLERY_UI_ITEMS", "9")
		g, _ := newGalleryTestEnv(t, options{
			configFile: path,
			locale:     localeChinese,
			section:    "overlays",
		})
		if locale, _ := g.i18n.CurrentLocale(); locale != localeChinese {
			t.Fatalf("CLI locale = %q, want zh-Hans", locale)
		}
		if g.view.section != mustSectionIndex(sectionOverlays) {
			t.Fatalf("CLI section = %d, want overlays", g.view.section)
		}
		if g.initialItems != 9 {
			t.Fatalf("CLI should keep env items 9, got %d", g.initialItems)
		}
	})

	t.Run("explicit legacy tab overrides config and section beats tab", func(t *testing.T) {
		path := writeConfigFile(t, `{"ui.section":"buttons"}`)
		g, _ := newGalleryTestEnv(t, options{configFile: path, tabSet: true, tab: 0})
		if g.view.section != mustSectionIndex(sectionOverview) {
			t.Fatalf("explicit --tab 0 did not override config buttons: %d", g.view.section)
		}
		g2, _ := newGalleryTestEnv(t, options{configFile: path, tabSet: true, tab: 2})
		if g2.view.section != mustSectionIndex(sectionStatus) {
			t.Fatalf("explicit --tab 2 did not override config buttons: %d", g2.view.section)
		}
		g3, _ := newGalleryTestEnv(t, options{configFile: path, tabSet: true, tab: 2, section: "overlays"})
		if g3.view.section != mustSectionIndex(sectionOverlays) {
			t.Fatalf("--section did not beat --tab: %d", g3.view.section)
		}
	})

	t.Run("invalid lower layer is not hidden by a higher override", func(t *testing.T) {
		path := writeConfigFile(t, `{"ui.locale":"fr"}`)
		_, err := newGallery(newGalleryTestApp(t, 1200, 840), options{
			width: 1200, height: 840, headless: true, configFile: path, locale: "en",
		})
		requireUsageError(t, err, "ui.locale")
	})

	t.Run("invalid environment fails cleanly", func(t *testing.T) {
		t.Setenv("WENYI_GALLERY_UI_ITEMS", "99")
		_, err := newGallery(newGalleryTestApp(t, 1200, 840), options{
			width: 1200, height: 840, headless: true,
		})
		requireUsageError(t, err, "WENYI_GALLERY_UI_ITEMS")
	})
}

func TestGalleryParseOptionsConfigAndLocaleFlags(t *testing.T) {
	opts, err := parseOptions([]string{
		"--headless", "--renderer", "software", "--frames", "2",
		"--config", "config.json", "--locale", "zh-Hans",
		"--section", "overlays", "--tab", "0",
	})
	if err != nil {
		t.Fatalf("parseOptions: %v", err)
	}
	if !opts.headless || opts.renderer != wenyi.RendererSoftware || opts.frames != 2 {
		t.Fatalf("basic flags parsed incorrectly: %+v", opts)
	}
	if opts.configFile != "config.json" || opts.locale != "zh-Hans" || opts.section != "overlays" {
		t.Fatalf("config/locale/section flags parsed incorrectly: %+v", opts)
	}
	if !opts.tabSet || opts.tab != 0 {
		t.Fatalf("explicit --tab 0 not tracked: tab=%d set=%v", opts.tab, opts.tabSet)
	}
	sources, err := galleryConfigSources(opts)
	if err != nil {
		t.Fatalf("galleryConfigSources: %v", err)
	}
	if sources.File != "config.json" || sources.EnvPrefix != galleryConfigEnvPrefix {
		t.Fatalf("config sources = %+v", sources)
	}
	if got := sources.Overrides["ui.locale"].String; got != "zh-Hans" {
		t.Fatalf("ui.locale override = %q, want zh-Hans", got)
	}
	// --section wins over --tab in the typed override layer.
	if got := sources.Overrides["ui.section"].String; got != "overlays" {
		t.Fatalf("ui.section override = %q, want overlays", got)
	}

	onlyTab, err := parseOptions([]string{"--tab", "0"})
	if err != nil {
		t.Fatalf("parseOptions --tab 0: %v", err)
	}
	if !onlyTab.tabSet || onlyTab.tab != 0 {
		t.Fatalf("explicit --tab 0 not tracked: %+v", onlyTab)
	}
	tabSources, err := galleryConfigSources(onlyTab)
	if err != nil {
		t.Fatalf("galleryConfigSources tab: %v", err)
	}
	if got := tabSources.Overrides["ui.section"].String; got != sectionOverview {
		t.Fatalf("explicit --tab 0 override = %q, want overview", got)
	}
	if _, err := parseOptions([]string{"--tab", "7"}); err == nil {
		t.Fatalf("invalid --tab accepted")
	}
	if _, err := parseOptions([]string{"--locale", "fr"}); err == nil {
		t.Fatalf("invalid --locale accepted")
	}
	if _, err := parseOptions([]string{"--section", "missing"}); err == nil {
		t.Fatalf("invalid --section accepted")
	}
	if _, err := parseOptions([]string{"--unknown-flag"}); err == nil {
		t.Fatalf("unknown flag accepted")
	}

	// End-to-end startup with parsed flags overriding config/environment.
	clearGalleryConfigEnv(t)
	path := writeConfigFile(t, `{"ui.locale":"en","ui.section":"buttons","ui.items":5}`)
	t.Setenv("WENYI_GALLERY_UI_LOCALE", "en")
	t.Setenv("WENYI_GALLERY_UI_SECTION", "sliders")
	parsed, err := parseOptions([]string{
		"--headless", "--renderer", "software", "--config", path,
		"--locale", "zh-Hans", "--section", "overlays", "--tab", "1",
	})
	if err != nil {
		t.Fatalf("parseOptions e2e: %v", err)
	}
	g, _ := newGalleryTestEnv(t, parsed)
	if locale, _ := g.i18n.CurrentLocale(); locale != localeChinese {
		t.Fatalf("parsed CLI locale = %q, want zh-Hans", locale)
	}
	if g.view.section != mustSectionIndex(sectionOverlays) {
		t.Fatalf("parsed CLI section = %d, want overlays", g.view.section)
	}
	if g.initialItems != 5 {
		t.Fatalf("config items not inherited under CLI locale/section overrides: %d", g.initialItems)
	}
}

func TestGalleryConfigReloadRollback(t *testing.T) {
	clearGalleryConfigEnv(t)
	path := writeConfigFile(t, `{"ui.locale":"en","ui.section":"overview","ui.items":4}`)
	app := newGalleryTestApp(t, 1200, 840)
	g, err := newGallery(app, options{width: 1200, height: 840, headless: true, configFile: path})
	if err != nil {
		t.Fatalf("newGallery: %v", err)
	}
	t.Cleanup(g.close)
	if g.sliceInt(keyTagCount) != 4 || g.initialItems != 4 {
		t.Fatalf("startup items = %d/%d, want 4", g.sliceInt(keyTagCount), g.initialItems)
	}
	beforeTag := g.sliceString(tagKey(0))
	beforeStatus := g.sliceString(keyStatus)
	beforeLocale := g.sliceString(keyStatus)

	// Invalid reload rolls back every layer result and leaves the native
	// config/store and gallery state untouched.
	if err := os.WriteFile(path, []byte(`{"ui.items":99,"ui.section":"missing"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := g.cfg.Reload(); err == nil {
		t.Fatalf("Reload with invalid file succeeded")
	}
	if items, err := g.cfg.Int64("ui.items"); err != nil || items != 4 {
		t.Fatalf("config items after failed reload = %d err=%v, want 4", items, err)
	}
	if section, err := g.cfg.String("ui.section"); err != nil || section != "overview" {
		t.Fatalf("config section after failed reload = %q err=%v", section, err)
	}
	if locale, err := g.cfg.String("ui.locale"); err != nil || locale != "en" {
		t.Fatalf("config locale after failed reload = %q err=%v", locale, err)
	}
	if g.sliceString(tagKey(0)) != beforeTag || g.sliceString(keyStatus) != beforeStatus ||
		g.sliceString(keyStatus) != beforeLocale || g.sliceInt(keyTagCount) != 4 {
		t.Fatalf("failed config reload mutated gallery state")
	}
	if locale, _ := g.i18n.CurrentLocale(); locale != localeEnglish {
		t.Fatalf("failed config reload changed locale: %q", locale)
	}

	// A valid reload updates the config service's native slice atomically but
	// does not implicitly reset the live gallery store; startup values are
	// applied only when a new gallery is constructed.
	if err := os.WriteFile(path, []byte(`{"ui.locale":"zh-Hans","ui.section":"buttons","ui.items":7}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := g.cfg.Reload(); err != nil {
		t.Fatalf("valid Reload: %v", err)
	}
	if items, _ := g.cfg.Int64("ui.items"); items != 7 {
		t.Fatalf("config items after reload = %d, want 7", items)
	}
	if section, _ := g.cfg.String("ui.section"); section != "buttons" {
		t.Fatalf("config section after reload = %q, want buttons", section)
	}
	if locale, _ := g.cfg.String("ui.locale"); locale != localeChinese {
		t.Fatalf("config locale after reload = %q, want zh-Hans", locale)
	}
	if g.sliceInt(keyTagCount) != 4 || g.initialItems != 4 {
		t.Fatalf("config reload mutated live gallery items: count=%d initial=%d", g.sliceInt(keyTagCount), g.initialItems)
	}
	if locale, _ := g.i18n.CurrentLocale(); locale != localeEnglish {
		t.Fatalf("config reload mutated gallery locale: %q", locale)
	}
}
