// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/i18n"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func loadGalleryCatalog(t *testing.T, locale string) map[string]string {
	t.Helper()
	data, err := galleryCatalogFS.ReadFile("catalogs/" + locale + ".json")
	if err != nil {
		t.Fatalf("read catalog %s: %v", locale, err)
	}
	out := make(map[string]string)
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("decode catalog %s: %v", locale, err)
	}
	return out
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for key := range m {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

func placeholderNames(value string) []string {
	matches := regexp.MustCompile(`\{([A-Za-z0-9_]+)\}`).FindAllStringSubmatch(value, -1)
	out := make([]string, 0, len(matches))
	for _, match := range matches {
		out = append(out, match[1])
	}
	sort.Strings(out)
	return out
}

func TestGalleryI18NCatalogCompletenessAndSourceAudit(t *testing.T) {
	en := loadGalleryCatalog(t, localeEnglish)
	zh := loadGalleryCatalog(t, localeChinese)
	enKeys, zhKeys := sortedKeys(en), sortedKeys(zh)
	if len(enKeys) == 0 {
		t.Fatal("English catalog is empty")
	}
	if strings.Join(enKeys, "\n") != strings.Join(zhKeys, "\n") {
		missingZh, missingEn := make([]string, 0), make([]string, 0)
		zhSet := make(map[string]bool, len(zh))
		for key := range zh {
			zhSet[key] = true
		}
		enSet := make(map[string]bool, len(en))
		for key := range en {
			enSet[key] = true
		}
		for _, key := range enKeys {
			if !zhSet[key] {
				missingZh = append(missingZh, key)
			}
		}
		for _, key := range zhKeys {
			if !enSet[key] {
				missingEn = append(missingEn, key)
			}
		}
		t.Fatalf("catalog key sets differ: missing in zh=%v missing in en=%v", missingZh, missingEn)
	}
	for _, key := range enKeys {
		if strings.TrimSpace(en[key]) == "" || strings.TrimSpace(zh[key]) == "" {
			t.Errorf("catalog key %q has empty translation: en=%q zh=%q", key, en[key], zh[key])
		}
		enPH, zhPH := placeholderNames(en[key]), placeholderNames(zh[key])
		if strings.Join(enPH, ",") != strings.Join(zhPH, ",") {
			t.Errorf("catalog key %q placeholder mismatch: en=%v zh=%v", key, enPH, zhPH)
		}
	}

	// Source audit: UI helpers must never receive hardcoded string literals,
	// and every literal T/P key must exist in both catalogs.
	visibleCalls := map[string][]int{
		"text": {1}, "textInstance": {1},
		"button": {1}, "buttonInstance": {1},
		"badge": {1}, "infoBar": {1, 2}, "field": {1},
		"tooltip": {1}, "tooltipInstance": {1},
		"caption": {1}, "captionStrong": {1}, "bodyMuted": {1}, "rowLabel": {1},
	}
	optionCalls := map[string]int{
		"Placeholder": 0, "ConfirmLabel": 0, "CancelLabel": 0,
		"Hint": 0, "ErrorText": 0,
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	fset := token.NewFileSet()
	checkedFiles := 0
	literalTKeys := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, entry.Name(), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", entry.Name(), err)
		}
		checkedFiles++
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			name := sel.Sel.Name
			if positions, ok := visibleCalls[name]; ok {
				for _, index := range positions {
					if index >= len(call.Args) {
						continue
					}
					if lit, ok := call.Args[index].(*ast.BasicLit); ok && lit.Kind == token.STRING && lit.Value != `""` {
						t.Errorf("%s: %s called with hardcoded visible string literal %s", fset.Position(call.Pos()), name, lit.Value)
					}
				}
			}
			if index, ok := optionCalls[name]; ok && index < len(call.Args) {
				if lit, ok := call.Args[index].(*ast.BasicLit); ok && lit.Kind == token.STRING && lit.Value != `""` {
					t.Errorf("%s: %s called with hardcoded visible string literal %s", fset.Position(call.Pos()), name, lit.Value)
				}
			}
			if (name == "T" || name == "P") && len(call.Args) > 0 {
				lit, ok := call.Args[0].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				var key string
				if err := json.Unmarshal([]byte(lit.Value), &key); err != nil {
					return true
				}
				literalTKeys++
				if name == "T" {
					if _, ok := en[key]; !ok {
						t.Errorf("%s: literal key %q missing from en catalog", fset.Position(call.Pos()), key)
					}
					if _, ok := zh[key]; !ok {
						t.Errorf("%s: literal key %q missing from zh-Hans catalog", fset.Position(call.Pos()), key)
					}
				} else {
					for _, suffix := range []string{".one", ".other"} {
						if _, ok := en[key+suffix]; !ok {
							t.Errorf("%s: plural key %q missing from en catalog", fset.Position(call.Pos()), key+suffix)
						}
						if _, ok := zh[key+suffix]; !ok {
							t.Errorf("%s: plural key %q missing from zh-Hans catalog", fset.Position(call.Pos()), key+suffix)
						}
					}
				}
			}
			return true
		})
	}
	if checkedFiles < 10 || literalTKeys == 0 {
		t.Fatalf("source audit inspected too little: files=%d literalKeys=%d", checkedFiles, literalTKeys)
	}

	// copy.go is structural only: none of its literals may be user-visible
	// English catalog values.
	copyFile, err := parser.ParseFile(fset, "copy.go", nil, 0)
	if err != nil {
		t.Fatalf("parse copy.go: %v", err)
	}
	valueSet := make(map[string]string, len(en))
	for key, value := range en {
		if value != "" {
			valueSet[value] = key
		}
	}
	ast.Inspect(copyFile, func(node ast.Node) bool {
		lit, ok := node.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		var value string
		if err := json.Unmarshal([]byte(lit.Value), &value); err != nil {
			return true
		}
		if key, leaked := valueSet[value]; leaked {
			// Lowercase identifier literals in copy.go are structural keys,
			// IDs or icon names; visible prose is capitalized or multi-word.
			if value != strings.ToLower(value) || strings.ContainsAny(value, " .") {
				t.Errorf("copy.go contains visible English copy %q (catalog key %q)", value, key)
			}
		}
		return true
	})

	g, _ := newGalleryTestEnv(t, options{section: "overview"})
	locales := g.i18n.CatalogLocales()
	if len(locales) != 2 || locales[0] != localeEnglish || locales[1] != localeChinese {
		t.Fatalf("loaded catalog locales = %v, want [en zh-Hans]", locales)
	}
	if got := g.loc.itemCountLabel(1); got != "1 item" {
		t.Fatalf("en singular item count = %q", got)
	}
	if got := g.loc.itemCountLabel(6); got != "6 items" {
		t.Fatalf("en plural item count = %q", got)
	}
	if err := g.i18n.SetLocale(localeChinese); err != nil {
		t.Fatalf("SetLocale zh: %v", err)
	}
	if got := g.loc.itemCountLabel(1); got != "1 个项目" {
		t.Fatalf("zh singular item count = %q", got)
	}
	if got := g.loc.itemCountLabel(6); got != "6 个项目" {
		t.Fatalf("zh plural item count = %q", got)
	}
	if got := g.loc.percent(80); got != "80%" {
		t.Fatalf("percent format = %q", got)
	}
	if got := g.loc.statusText(g.loc.statusToggle("selection.checkEmail", true)); got != "邮件更新：开启" {
		t.Fatalf("zh toggle status = %q", got)
	}
	if got := g.loc.statusText(g.loc.statusViewing(sectionButtons)); got != "正在查看 按钮" {
		t.Fatalf("zh viewing status = %q", got)
	}
	if got := g.loc.statusText(g.loc.statusQuota(80)); got != "存储配额已设置为 80%" {
		t.Fatalf("zh quota status = %q", got)
	}
}

func TestGalleryI18NLanguageSwitchPreservesState(t *testing.T) {
	clearGalleryConfigEnv(t)
	g, win := newGalleryTestEnv(t, options{section: "form"})
	if g.i18n == nil || g.loc == nil {
		t.Fatalf("gallery i18n service/localizer missing")
	}
	if g.localeChanges != 0 {
		t.Fatalf("unexpected initial locale changes: %d", g.localeChanges)
	}
	formIndex := mustSectionIndex(sectionForm)

	g.onNameChanged("Grace Hopper")
	if err := mustRoot(t, g, g.view.quotaSlider).SetFloatValue(80); err != nil {
		t.Fatalf("quota slider SetFloatValue: %v", err)
	}
	if got := g.sliceString(keyStatus); got != "Storage quota set to 80%" {
		t.Fatalf("en status = %q", got)
	}
	if got := mustRoot(t, g, g.view.previewTitle).Text(); got != "Hello, Grace Hopper!" {
		t.Fatalf("en preview = %q", got)
	}
	if got := mustRoot(t, g, g.view.formStateStatus).Text(); got != "Storage quota set to 80%" {
		t.Fatalf("en form state status = %q", got)
	}
	tree := commitTree(t, win)
	if !treeHasText(tree, "Form pattern") || !treeHasText(tree, "Profile form") || !treeHasText(tree, "Live preview") {
		t.Fatalf("English form copy missing before switch")
	}

	oldView := g.view
	if err := mustRoot(t, g, g.view.languageButton).Activate(); err != nil {
		t.Fatalf("language button Activate: %v", err)
	}
	if locale, err := g.i18n.CurrentLocale(); err != nil || locale != localeChinese {
		t.Fatalf("locale after switch = %q err=%v, want zh-Hans", locale, err)
	}
	if g.localeChanges != 1 || !g.pendingLocale {
		t.Fatalf("locale subscription did not stage one rebuild: changes=%d pending=%v", g.localeChanges, g.pendingLocale)
	}
	if g.view != oldView {
		t.Fatalf("language switch rebuilt synchronously before the deferred rebuild")
	}
	nativeLocale, err := winNativeLocale(t, g)
	if err != nil || nativeLocale != localeChinese {
		t.Fatalf("native i18n slice locale = %q err=%v", nativeLocale, err)
	}

	// Locale-bound selectors re-evaluate from the native locale key. The
	// dynamic preview title and status text update on the commit without any
	// Go per-property writes or section rebuild.
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit after SetLocale: %v", err)
	}
	if got := mustRoot(t, g, g.view.previewTitle).Text(); got != g.loc.previewTitle("Grace Hopper") {
		t.Fatalf("dynamic preview before rebuild = %q, want %q", got, g.loc.previewTitle("Grace Hopper"))
	}
	if got := mustRoot(t, g, g.view.formStateStatus).Text(); got != "存储配额已设置为 80%" {
		t.Fatalf("dynamic status selector before rebuild = %q", got)
	}
	if got := mustRoot(t, g, g.view.statusText).Text(); got != "存储配额已设置为 80%" {
		t.Fatalf("appbar status selector before rebuild = %q", got)
	}

	g.advance(1.0 / 60.0)
	if g.pendingLocale {
		t.Fatalf("pendingLocale was not consumed by advance")
	}
	if g.view == oldView {
		t.Fatalf("language switch did not rebuild the view")
	}
	if g.view.section != formIndex || g.sliceInt(keySection) != int64(formIndex) {
		t.Fatalf("language switch changed section: view=%d store=%d want %d", g.view.section, g.sliceInt(keySection), formIndex)
	}
	if g.sliceString(keyName) != "Grace Hopper" || g.sliceFloat(keyQuota) != 80 || g.sliceInt(keyTagCount) != 6 {
		t.Fatalf("language switch lost store state: name=%q quota=%v count=%d",
			g.sliceString(keyName), g.sliceFloat(keyQuota), g.sliceInt(keyTagCount))
	}
	if got := g.sliceString(keyStatus); got != "存储配额已设置为 80%" {
		t.Fatalf("status cache after zh rebuild = %q", got)
	}
	if got := mustRoot(t, g, g.view.formStateQuota).Text(); got != "80%" {
		t.Fatalf("quota percent after switch = %q", got)
	}
	if got := mustRoot(t, g, g.view.previewTitle).Text(); got != "你好，Grace Hopper！" {
		t.Fatalf("zh preview title = %q", got)
	}
	if got := mustRoot(t, g, g.view.formStateDensity).Text(); got != "舒适" {
		t.Fatalf("zh density state = %q", got)
	}
	if got := mustRoot(t, g, g.view.formStatePreview).Text(); got != "显示" {
		t.Fatalf("zh preview state = %q", got)
	}
	tipValue, err := g.rt.Components().GetProp(g.view.languageTip, fluent.RuntimePropText)
	if err != nil || tipValue.String != g.loc.tooltipLanguage() {
		t.Fatalf("zh language tooltip = %q err=%v, want %q", tipValue.String, err, g.loc.tooltipLanguage())
	}
	if g.loc.languageToggleLabel() != "中 / EN" {
		t.Fatalf("language toggle label = %q", g.loc.languageToggleLabel())
	}

	tree = commitTree(t, win)
	for i := range sectionCatalog {
		if label := g.loc.sectionNav(i); !treeHasText(tree, label) {
			t.Errorf("zh navigation missing %q", label)
		}
	}
	for _, want := range []string{
		g.loc.sectionEyebrow(formIndex), g.loc.sectionTitle(formIndex), g.loc.sectionDescription(formIndex),
		g.loc.formProfileTitle(), g.loc.formPreviewTitle(), g.loc.formStateTitle(),
		g.loc.actionReset(), g.loc.actionNewItem(), g.loc.paletteActionLabel(false),
		g.loc.languageToggleLabel(), "存储配额已设置为 80%", "你好，Grace Hopper！",
	} {
		if !treeHasText(tree, want) {
			t.Errorf("zh form tree missing %q", want)
		}
	}
	for _, leaked := range []string{"Form pattern", "Profile form", "Live preview", "Reset", "New item", "Dark mode"} {
		if treeHasText(tree, leaked) {
			t.Errorf("English copy leaked into zh tree: %q", leaked)
		}
	}

	// No per-frame synchronization: idle frames do not re-dispatch locale
	// callbacks or rebuild the view again.
	zhView := g.view
	g.advance(1.0 / 60.0)
	if err := win.Run(wenyi.RunOptions{MaxFrames: 1}); err != nil {
		t.Fatalf("idle frame run: %v", err)
	}
	if g.view != zhView || g.localeChanges != 1 {
		t.Fatalf("idle frames triggered locale sync: viewChanged=%v changes=%d", g.view != zhView, g.localeChanges)
	}

	// Dialog, tooltips, overlay copy and dynamic status all follow the active
	// locale after navigating to the overlays section.
	navTo(t, g, win, sectionOverlays)
	overlaysIndex := mustSectionIndex(sectionOverlays)
	tree = commitTree(t, win)
	for _, want := range []string{
		g.loc.sectionTitle(overlaysIndex), g.loc.overlaysDialogTitle(), g.loc.overlaysTooltipTitle(),
		g.loc.dialogStateClosed(), g.loc.overlaysOpenDialog(), g.loc.overlaysTooltipDefaultText(),
		g.loc.overlaysTooltipDelayedText(), g.loc.overlaysTooltipInvertedText(),
	} {
		if !treeHasText(tree, want) {
			t.Errorf("zh overlays tree missing %q", want)
		}
	}
	tipValue, err = g.rt.Components().GetProp(g.view.tooltipSample, fluent.RuntimePropText)
	if err != nil || tipValue.String != g.loc.overlaysTooltipDefaultText() {
		t.Fatalf("zh tooltip sample = %q err=%v, want %q", tipValue.String, err, g.loc.overlaysTooltipDefaultText())
	}
	if err := mustRoot(t, g, g.view.openDialogBtn).Activate(); err != nil {
		t.Fatalf("Open dialog Activate: %v", err)
	}
	if got := mustRoot(t, g, g.view.dialogStateText).Text(); got != g.loc.dialogStateOpen() {
		t.Fatalf("zh dialog state = %q", got)
	}
	tree = commitTree(t, win)
	for _, want := range []string{
		g.loc.dialogTitle(), g.loc.dialogMessage(), g.loc.dialogConfirm(), g.loc.dialogCancel(),
		g.loc.dialogItemLabel(), g.loc.dialogPinLabel(), g.loc.dialogNotifyLabel(),
	} {
		if !treeHasText(tree, want) {
			t.Errorf("zh dialog tree missing %q", want)
		}
	}
	handlers := g.rtc.Handlers(g.view.dialog)
	handlers.OnCancel(mustRoot(t, g, g.view.dialog))
	if g.sliceBool(keyDialogOpen) {
		t.Fatalf("cancel did not close dialog")
	}
	if got := mustRoot(t, g, g.view.statusText).Text(); got != g.loc.statusText(g.loc.statusDialogCanceled()) {
		t.Fatalf("zh cancel status = %q", got)
	}
	if got := g.sliceString(keyStatus); got != "对话框已取消" {
		t.Fatalf("zh status cache after cancel = %q", got)
	}

	// Switching back to English restores all copy and preserves gallery
	// state, section and status semantics.
	beforeBack := g.view
	if err := mustRoot(t, g, g.view.languageButton).Activate(); err != nil {
		t.Fatalf("language switch back Activate: %v", err)
	}
	g.advance(1.0 / 60.0)
	if locale, _ := g.i18n.CurrentLocale(); locale != localeEnglish {
		t.Fatalf("locale after switching back = %q", locale)
	}
	if g.view == beforeBack || g.view.section != overlaysIndex {
		t.Fatalf("switch back did not rebuild preserving overlay section: view changed=%v section=%d",
			g.view != beforeBack, g.view.section)
	}
	tree = commitTree(t, win)
	for _, want := range []string{
		g.loc.sectionTitle(overlaysIndex), g.loc.overlaysDialogTitle(), g.loc.overlaysTooltipTitle(),
		g.loc.dialogStateClosed(), "Cancel", "Create",
	} {
		if !treeHasText(tree, want) {
			t.Errorf("en overlays tree after switch back missing %q", want)
		}
	}
	if got := g.sliceString(keyStatus); got != "Dialog canceled" {
		t.Fatalf("en status cache after switch back = %q", got)
	}
	if g.sliceString(keyName) != "Grace Hopper" || g.sliceFloat(keyQuota) != 80 {
		t.Fatalf("switch back lost gallery state")
	}
	if g.localeChanges != 2 {
		t.Fatalf("locale changes = %d, want 2", g.localeChanges)
	}
}

func winNativeLocale(t *testing.T, g *gallery) (i18n.Locale, error) {
	t.Helper()
	value, err := g.store.Get(g.i18n.Slice(), i18n.LocaleKey)
	if err != nil {
		return "", err
	}
	return i18n.ParseLocale(value.String)
}

func TestGalleryI18NChineseAllSectionsNoEnglishLeak(t *testing.T) {
	clearGalleryConfigEnv(t)
	en := loadGalleryCatalog(t, localeEnglish)
	zh := loadGalleryCatalog(t, localeChinese)
	enOnly := make(map[string]string)
	for key, enValue := range en {
		if zhValue := zh[key]; enValue != zhValue && !strings.Contains(enValue, "{") {
			enOnly[enValue] = key
		}
	}
	g, win := newGalleryTestEnv(t, options{section: "overview", locale: localeChinese})
	for i, sec := range sectionCatalog {
		navTo(t, g, win, sec.ID)
		tree := commitTree(t, win)
		for _, want := range []string{
			g.loc.sectionNav(i), g.loc.sectionEyebrow(i), g.loc.sectionTitle(i), g.loc.sectionDescription(i),
		} {
			if !treeHasText(tree, want) {
				t.Errorf("%s zh tree missing %q", sec.ID, want)
			}
		}
		for _, text := range collectTexts(tree) {
			if key, leaked := enOnly[text]; leaked {
				t.Errorf("%s zh tree leaked English copy %q (catalog key %q)", sec.ID, text, key)
			}
		}
	}
	if missing := g.loc.missingKeys(); len(missing) != 0 {
		t.Fatalf("zh rendering recorded missing catalog keys: %v", missing)
	}
	// Open the dialog from the zh overview and verify localized copy appears.
	navTo(t, g, win, sectionOverview)
	if err := mustRoot(t, g, g.view.newItemButton).Activate(); err != nil {
		t.Fatalf("New item Activate: %v", err)
	}
	tree := commitTree(t, win)
	for _, want := range []string{
		g.loc.dialogTitle(), g.loc.dialogMessage(), g.loc.dialogConfirm(), g.loc.dialogCancel(),
		g.loc.dialogItemLabel(), g.loc.dialogPinLabel(), g.loc.dialogNotifyLabel(),
	} {
		if !treeHasText(tree, want) {
			t.Errorf("zh dialog missing %q", want)
		}
	}
	// Ensure default dialog name and initial keyed items are localized too.
	if g.sliceString(keyDialogName) != g.loc.dialogDefaultName() {
		t.Fatalf("zh dialog default name = %q, want %q", g.sliceString(keyDialogName), g.loc.dialogDefaultName())
	}
	for i, want := range g.loc.initialTagTexts(g.initialItems) {
		if got := g.sliceString(tagKey(i)); got != want {
			t.Fatalf("zh initial tag %d = %q, want %q", i, got, want)
		}
	}
	if missing := g.loc.missingKeys(); len(missing) != 0 {
		t.Fatalf("zh interactions recorded missing catalog keys: %v", missing)
	}
}
