// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/config"
	"github.com/dingtongbin/go-wenyi/i18n"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

const (
	galleryRouteID uint64 = 0x6700
	gallerySliceID uint64 = 0x6701

	selectorPreviewID        uint64 = 0x6710
	selectorQuotaPctID       uint64 = 0x6711
	selectorQuotaProgressID  uint64 = 0x6712
	selectorStepPctID        uint64 = 0x6713
	selectorUpdatePctID      uint64 = 0x6714
	selectorDensityComfortID uint64 = 0x6715
	selectorDensityCompactID uint64 = 0x6716
	selectorTagCountID       uint64 = 0x6717
	selectorDialogStateID    uint64 = 0x6718
	selectorWelcomeStateID   uint64 = 0x6719
	selectorDensityStateID   uint64 = 0x671A
	selectorStatusID         uint64 = 0x671B

	maxGalleryTags = 32
)

// AppStore slice keys. All UI-visible gallery state lives in the native store;
// native property bindings project it into controls inside runtime commits.
const (
	keyName           uint64 = 1
	keyEmail          uint64 = 2
	keyEndpoint       uint64 = 3
	keyReleaseNotes   uint64 = 4
	keyWelcome        uint64 = 5
	keyNotifications  uint64 = 6
	keySmallSwitch    uint64 = 7
	keyDensity        uint64 = 8
	keyQuota          uint64 = 9
	keyStatus         uint64 = 10
	keyDialogOpen     uint64 = 11
	keyDialogName     uint64 = 12
	keyDialogPin      uint64 = 13
	keyDialogNotify   uint64 = 14
	keyDark           uint64 = 15
	keyTabIndex       uint64 = 16
	keyStepIndex      uint64 = 17
	keyStepProgress   uint64 = 18
	keyUpdateProgress uint64 = 19
	keyTagCount       uint64 = 20
	keySection        uint64 = 21
	keyStatusMsg      uint64 = 22
	keyStatusArg1     uint64 = 23
	keyStatusArg2     uint64 = 24
	keyStatusNum      uint64 = 25
	keyTagBase        uint64 = 1000
)

func tagKey(index int) uint64 { return keyTagBase + uint64(index) }

// galleryView is the runtime component instance/binding scope for one built
// content tree. It is resource bookkeeping for teardown and tests, not state:
// every piece of UI-visible state lives in the AppStore slice.
type galleryView struct {
	kit  *fluent.Kit
	rtc  *fluent.RuntimeComponents
	root *wenyi.Element

	scrollArea *wenyi.Element
	navScroll  *wenyi.Element
	content    *wenyi.Element

	builtCols  int
	builtWidth float32
	section    int

	instances      []wenyi.ComponentInstance
	panelInstances []wenyi.ComponentInstance
	bindings       []wenyi.Binding
	panelBindings  []wenyi.Binding
	// tickers are runtime instances advanced by one coarse rc.Tick per frame:
	// spinners and indeterminate progress bars (native root tick + overlay).
	tickers []wenyi.ComponentInstance

	navButtons map[int]wenyi.ComponentInstance

	// Persistent shell controls.
	statusText     wenyi.ComponentInstance
	paletteButton  wenyi.ComponentInstance
	resetButton    wenyi.ComponentInstance
	newItemButton  wenyi.ComponentInstance
	languageButton wenyi.ComponentInstance
	languageTip    wenyi.ComponentInstance

	// Overview: quick entry cards and live workspace status.
	overviewEntryCards map[string]wenyi.ComponentInstance
	workspaceStatus    wenyi.ComponentInstance
	workspaceQuotaPct  wenyi.ComponentInstance
	workspaceQuotaBar  wenyi.ComponentInstance

	// Form pattern (also reused on the standalone inputs/selection/sliders
	// pages where the same controls are demonstrated as components).
	nameInput        wenyi.ComponentInstance
	emailInput       wenyi.ComponentInstance
	endpointInput    wenyi.ComponentInstance
	releaseNotesIn   wenyi.ComponentInstance
	welcomeCheck     wenyi.ComponentInstance
	comfortRadio     wenyi.ComponentInstance
	compactRadio     wenyi.ComponentInstance
	notifySwitch     wenyi.ComponentInstance
	smallSwitch      wenyi.ComponentInstance
	quotaSlider      wenyi.ComponentInstance
	quotaPctText     wenyi.ComponentInstance
	previewTitle     wenyi.ComponentInstance
	previewBody      wenyi.ComponentInstance
	saveButton       wenyi.ComponentInstance
	formStateStatus  wenyi.ComponentInstance
	formStateQuota   wenyi.ComponentInstance
	formStateDensity wenyi.ComponentInstance
	formStatePreview wenyi.ComponentInstance

	// Progress & spinners.
	stepProgress     wenyi.ComponentInstance
	stepPctText      wenyi.ComponentInstance
	stepButton       wenyi.ComponentInstance
	indeterminateBar wenyi.ComponentInstance

	// Tabs & collections (inside the runtime Tabs panels too).
	tabs          wenyi.ComponentInstance
	tagsRow       wenyi.ComponentInstance
	tagCountText  wenyi.ComponentInstance
	addItemButton wenyi.ComponentInstance
	tabOwnerText  wenyi.ComponentInstance

	// Overlays.
	openDialogBtn   wenyi.ComponentInstance
	dialogStateText wenyi.ComponentInstance
	tooltipSample   wenyi.ComponentInstance

	// Sync & status pattern.
	syncProgress   wenyi.ComponentInstance
	updateProgress wenyi.ComponentInstance
	updatePctText  wenyi.ComponentInstance

	// ContentDialog overlay built on every page.
	dialog       wenyi.ComponentInstance
	dialogInput  wenyi.ComponentInstance
	dialogPin    wenyi.ComponentInstance
	dialogNotify wenyi.ComponentInstance
}

type gallery struct {
	app    *wenyi.App
	rt     *wenyi.Runtime
	store  *wenyi.StoreAPI
	comps  *wenyi.ComponentsAPI
	tasks  *wenyi.TasksAPI
	window *wenyi.Window

	cfg           *config.Config
	i18n          *i18n.Service
	loc           *localizer
	localeSub     *i18n.Subscription
	initialItems  int
	localeChanges int
	defaultDialog string

	runtimeWindow wenyi.AppWindow
	router        *wenyi.RouterAPI
	route         wenyi.Route
	opts          options
	headless      bool

	initialSection int
	activeCols     int
	activeWidth    float32
	contentWidth   float32
	resizeWidth    float32
	resizeFrames   int

	primary, alternate     *fluent.Kit
	primaryRT, alternateRT *fluent.RuntimeComponents
	primaryIsDark          bool
	kit                    *fluent.Kit
	rtc                    *fluent.RuntimeComponents
	dark                   bool
	slice                  wenyi.StoreSlice
	previewSel             wenyi.Selector
	quotaPctSel            wenyi.Selector
	quotaProgressSel       wenyi.Selector
	stepPctSel             wenyi.Selector
	updatePctSel           wenyi.Selector
	densityComfortSel      wenyi.Selector
	densityCompactSel      wenyi.Selector
	tagCountSel            wenyi.Selector
	dialogStateSel         wenyi.Selector
	welcomeStateSel        wenyi.Selector
	densityStateSel        wenyi.Selector
	statusSel              wenyi.Selector

	host           *wenyi.Element
	view           *galleryView
	inPanel        bool
	err            error
	pendingPalette bool
	pendingSection bool
	pendingReflow  bool
	pendingLocale  bool
	usedComponents map[fluent.RuntimeComponent]bool
}

func gallerySliceFields() []wenyi.FieldSpec {
	fields := []wenyi.FieldSpec{
		{Key: keyName, Kind: wenyi.KindString, Name: "name"},
		{Key: keyEmail, Kind: wenyi.KindString, Name: "email"},
		{Key: keyEndpoint, Kind: wenyi.KindString, Name: "endpoint"},
		{Key: keyReleaseNotes, Kind: wenyi.KindString, Name: "release_notes"},
		{Key: keyWelcome, Kind: wenyi.KindBool, Name: "welcome"},
		{Key: keyNotifications, Kind: wenyi.KindBool, Name: "notifications"},
		{Key: keySmallSwitch, Kind: wenyi.KindBool, Name: "small_switch"},
		{Key: keyDensity, Kind: wenyi.KindInt64, Name: "density"},
		{Key: keyQuota, Kind: wenyi.KindFloat64, Name: "quota"},
		{Key: keyStatus, Kind: wenyi.KindString, Name: "status"},
		{Key: keyDialogOpen, Kind: wenyi.KindBool, Name: "dialog_open"},
		{Key: keyDialogName, Kind: wenyi.KindString, Name: "dialog_name"},
		{Key: keyDialogPin, Kind: wenyi.KindBool, Name: "dialog_pin"},
		{Key: keyDialogNotify, Kind: wenyi.KindBool, Name: "dialog_notify"},
		{Key: keyDark, Kind: wenyi.KindBool, Name: "dark"},
		{Key: keyTabIndex, Kind: wenyi.KindInt64, Name: "tab_index"},
		{Key: keyStepIndex, Kind: wenyi.KindInt64, Name: "step_index"},
		{Key: keyStepProgress, Kind: wenyi.KindFloat64, Name: "step_progress"},
		{Key: keyUpdateProgress, Kind: wenyi.KindFloat64, Name: "update_progress"},
		{Key: keyTagCount, Kind: wenyi.KindInt64, Name: "tag_count"},
		{Key: keySection, Kind: wenyi.KindInt64, Name: "section_index"},
		{Key: keyStatusMsg, Kind: wenyi.KindString, Name: "status_msg"},
		{Key: keyStatusArg1, Kind: wenyi.KindString, Name: "status_arg1"},
		{Key: keyStatusArg2, Kind: wenyi.KindString, Name: "status_arg2"},
		{Key: keyStatusNum, Kind: wenyi.KindFloat64, Name: "status_num"},
	}
	for i := 0; i < maxGalleryTags; i++ {
		fields = append(fields, wenyi.FieldSpec{
			Key: tagKey(i), Kind: wenyi.KindString, Name: fmt.Sprintf("tag%d", i),
		})
	}
	return fields
}

func (g *gallery) initialStatus() (statusValue, string) {
	st := g.loc.statusReady()
	return st, truncateStatus(g.loc.statusText(st))
}

func truncateStatus(text string) string {
	runes := []rune(text)
	if len(runes) <= 74 {
		return text
	}
	return string(runes[:73]) + "…"
}

func (g *gallery) galleryInitialValues(section int) []wenyi.AppValue {
	status, statusText := g.initialStatus()
	tags := g.loc.initialTagTexts(g.initialItems)
	values := []wenyi.AppValue{
		{Key: keyName, Value: wenyi.StringValue(g.loc.formNameValue())},
		{Key: keyEmail, Value: wenyi.StringValue(g.loc.formEmailValue())},
		{Key: keyEndpoint, Value: wenyi.StringValue(g.loc.formEndpointValue())},
		{Key: keyReleaseNotes, Value: wenyi.StringValue("")},
		{Key: keyWelcome, Value: wenyi.BoolValue(true)},
		{Key: keyNotifications, Value: wenyi.BoolValue(true)},
		{Key: keySmallSwitch, Value: wenyi.BoolValue(false)},
		{Key: keyDensity, Value: wenyi.IntValue(0)},
		{Key: keyQuota, Value: wenyi.FloatValue(62)},
		{Key: keyStatus, Value: wenyi.StringValue(statusText)},
		{Key: keyStatusMsg, Value: wenyi.StringValue(status.Key)},
		{Key: keyStatusArg1, Value: wenyi.StringValue(status.Arg1)},
		{Key: keyStatusArg2, Value: wenyi.StringValue(status.Arg2)},
		{Key: keyStatusNum, Value: wenyi.FloatValue(status.Num)},
		{Key: keyDialogOpen, Value: wenyi.BoolValue(g.opts.dialog)},
		{Key: keyDialogName, Value: wenyi.StringValue(g.defaultDialog)},
		{Key: keyDialogPin, Value: wenyi.BoolValue(true)},
		{Key: keyDialogNotify, Value: wenyi.BoolValue(false)},
		{Key: keyDark, Value: wenyi.BoolValue(g.opts.dark)},
		{Key: keyTabIndex, Value: wenyi.IntValue(0)},
		{Key: keyStepIndex, Value: wenyi.IntValue(0)},
		{Key: keyStepProgress, Value: wenyi.FloatValue(0.62)},
		{Key: keyUpdateProgress, Value: wenyi.FloatValue(0.45)},
		{Key: keyTagCount, Value: wenyi.IntValue(int64(len(tags)))},
		{Key: keySection, Value: wenyi.IntValue(int64(section))},
	}
	for i, text := range tags {
		values = append(values, wenyi.AppValue{Key: tagKey(i), Value: wenyi.StringValue(text)})
	}
	return values
}

func newGallery(app *wenyi.App, opts options) (*gallery, error) {
	if app == nil {
		return nil, errors.New("fluent-gallery: nil app")
	}
	rt := app.Runtime()
	if rt == nil || rt.Store() == nil || rt.Components() == nil {
		return nil, errors.New("fluent-gallery: application runtime is unavailable")
	}
	g := &gallery{
		app:            app,
		rt:             rt,
		store:          rt.Store(),
		comps:          rt.Components(),
		tasks:          rt.Tasks(),
		opts:           opts,
		headless:       opts.headless,
		primaryIsDark:  opts.dark,
		dark:           opts.dark,
		usedComponents: make(map[fluent.RuntimeComponent]bool),
	}
	// The config service owns its own native slice (default config ID) and
	// resolves defaults < file < environment < explicit CLI overrides.
	cfg, err := openGalleryConfig(app, opts)
	if err != nil {
		return nil, err
	}
	g.cfg = cfg
	locale, err := cfg.String("ui.locale")
	if err != nil {
		g.close()
		return nil, &usageError{Err: fmt.Errorf("config: %w", err)}
	}
	sectionIDValue, err := cfg.String("ui.section")
	if err != nil {
		g.close()
		return nil, &usageError{Err: fmt.Errorf("config: %w", err)}
	}
	items, err := cfg.Int64("ui.items")
	if err != nil {
		g.close()
		return nil, &usageError{Err: fmt.Errorf("config: %w", err)}
	}
	section, ok := resolveSectionArg(sectionIDValue)
	if !ok {
		g.close()
		return nil, &usageError{Err: fmt.Errorf("config: unknown section %q", sectionIDValue)}
	}
	g.initialSection = section
	g.initialItems = int(items)

	i18nSvc, err := i18n.New(app, i18n.Options{
		DefaultLocale: localeEnglish,
		InitialLocale: locale,
	})
	if err != nil {
		g.close()
		return nil, fmt.Errorf("create i18n service: %w", err)
	}
	g.i18n = i18nSvc
	if err := installGalleryCatalogs(i18nSvc); err != nil {
		g.close()
		return nil, err
	}
	g.loc = newLocalizer(i18nSvc)
	g.defaultDialog = g.loc.dialogDefaultName()
	localeSub, err := i18nSvc.Subscribe(func(i18n.LocaleChange) {
		g.localeChanges++
		g.pendingLocale = true
	})
	if err != nil {
		g.close()
		return nil, fmt.Errorf("subscribe locale changes: %w", err)
	}
	g.localeSub = localeSub
	if g.activeCols = maxColumnsForWidth(rightWidthOr(opts)); g.activeCols < 1 {
		g.activeCols = 1
	}
	primaryPalette := fluent.LightPalette()
	alternatePalette := fluent.DarkPalette()
	if opts.dark {
		primaryPalette = fluent.DarkPalette()
		alternatePalette = fluent.LightPalette()
	}
	g.primary = fluent.New(fluent.WithPalette(primaryPalette))
	g.alternate = fluent.New(fluent.WithNamespace("fluent-alt"), fluent.WithPalette(alternatePalette))
	if g.primaryRT, err = g.primary.InstallRuntime(app); err != nil {
		g.close()
		return nil, fmt.Errorf("install primary runtime components: %w", err)
	}
	if g.alternateRT, err = g.alternate.InstallRuntime(app); err != nil {
		g.close()
		return nil, fmt.Errorf("install alternate runtime components: %w", err)
	}
	g.kit, g.rtc = g.activeKit(g.dark)

	slice, err := g.store.CreateSlice(wenyi.SliceDesc{
		ID: gallerySliceID, Scope: wenyi.StoreScopeApp, Name: "gallery.state",
		Fields: gallerySliceFields(),
	})
	if err != nil {
		g.close()
		return nil, fmt.Errorf("create gallery store slice: %w", err)
	}
	g.slice = slice
	if err := g.store.Transaction(func(tx *wenyi.StoreTx) error {
		for _, entry := range g.galleryInitialValues(section) {
			if err := tx.Set(g.slice, entry.Key, entry.Value); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		g.close()
		return nil, fmt.Errorf("seed gallery store slice: %w", err)
	}
	if err := g.createSelectors(); err != nil {
		g.close()
		return nil, err
	}
	return g, nil
}

// close releases the owned locale subscription and both Go-side services.
// It is idempotent and safe before or after App.Close.
func (g *gallery) close() {
	if g == nil {
		return
	}
	if g.localeSub != nil {
		_ = g.localeSub.Close()
		g.localeSub = nil
	}
	if g.cfg != nil {
		_ = g.cfg.Close()
		g.cfg = nil
	}
	if g.i18n != nil {
		_ = g.i18n.Close()
		g.i18n = nil
	}
}

func rightWidthOr(opts options) float32 {
	if opts.width > 0 {
		return float32(opts.width)
	}
	return 1200
}

func (g *gallery) activeKit(dark bool) (*fluent.Kit, *fluent.RuntimeComponents) {
	if dark == g.primaryIsDark {
		return g.primary, g.primaryRT
	}
	return g.alternate, g.alternateRT
}

func (g *gallery) localizedDeps(deps ...wenyi.SelectorDep) []wenyi.SelectorDep {
	out := make([]wenyi.SelectorDep, 0, len(deps)+1)
	out = append(out, deps...)
	if g.i18n != nil && g.i18n.Slice() != 0 {
		out = append(out, wenyi.SelectorDep{Slice: g.i18n.Slice(), Key: i18n.LocaleKey})
	}
	return out
}

func (g *gallery) statusFromStore() statusValue {
	msg, err := g.store.Get(g.slice, keyStatusMsg)
	if err != nil || msg.Kind != wenyi.KindString {
		return g.loc.statusReady()
	}
	arg1, _ := g.store.Get(g.slice, keyStatusArg1)
	arg2, _ := g.store.Get(g.slice, keyStatusArg2)
	num, _ := g.store.Get(g.slice, keyStatusNum)
	return statusValue{Key: msg.String, Arg1: arg1.String, Arg2: arg2.String, Num: num.Float64}
}

func (g *gallery) statusDisplayText(s statusValue) string {
	return truncateStatus(g.loc.statusText(s))
}

func (g *gallery) createSelectors() error {
	store, slice := g.store, g.slice
	var err error
	if g.previewSel, err = store.CreateSelector(wenyi.SelectorDesc{
		ID: selectorPreviewID, Name: "gallery.preview-title",
		Dependencies: g.localizedDeps(wenyi.SelectorDep{Slice: slice, Key: keyName}),
		Compute: func() (wenyi.Value, error) {
			v, err := store.Get(slice, keyName)
			if err != nil {
				return wenyi.Value{}, err
			}
			return wenyi.StringValue(g.loc.previewTitle(v.String)), nil
		},
	}); err != nil {
		return fmt.Errorf("create preview selector: %w", err)
	}
	if g.quotaPctSel, err = store.CreateSelector(wenyi.SelectorDesc{
		ID: selectorQuotaPctID, Name: "gallery.quota-percent",
		Dependencies: g.localizedDeps(wenyi.SelectorDep{Slice: slice, Key: keyQuota}),
		Compute: func() (wenyi.Value, error) {
			v, err := store.Get(slice, keyQuota)
			if err != nil {
				return wenyi.Value{}, err
			}
			return wenyi.StringValue(g.loc.percent(int(math.Round(v.Float64)))), nil
		},
	}); err != nil {
		return fmt.Errorf("create quota percent selector: %w", err)
	}
	if g.quotaProgressSel, err = store.CreateSelector(wenyi.SelectorDesc{
		ID: selectorQuotaProgressID, Name: "gallery.quota-progress",
		Dependencies: []wenyi.SelectorDep{{Slice: slice, Key: keyQuota}},
		Compute: func() (wenyi.Value, error) {
			v, err := store.Get(slice, keyQuota)
			if err != nil {
				return wenyi.Value{}, err
			}
			return wenyi.FloatValue(clampFraction(v.Float64 / 100)), nil
		},
	}); err != nil {
		return fmt.Errorf("create quota progress selector: %w", err)
	}
	if g.stepPctSel, err = store.CreateSelector(wenyi.SelectorDesc{
		ID: selectorStepPctID, Name: "gallery.step-percent",
		Dependencies: g.localizedDeps(wenyi.SelectorDep{Slice: slice, Key: keyStepProgress}),
		Compute: func() (wenyi.Value, error) {
			v, err := store.Get(slice, keyStepProgress)
			if err != nil {
				return wenyi.Value{}, err
			}
			return wenyi.StringValue(g.loc.percent(int(math.Round(v.Float64 * 100)))), nil
		},
	}); err != nil {
		return fmt.Errorf("create step percent selector: %w", err)
	}
	if g.updatePctSel, err = store.CreateSelector(wenyi.SelectorDesc{
		ID: selectorUpdatePctID, Name: "gallery.update-percent",
		Dependencies: g.localizedDeps(wenyi.SelectorDep{Slice: slice, Key: keyUpdateProgress}),
		Compute: func() (wenyi.Value, error) {
			v, err := store.Get(slice, keyUpdateProgress)
			if err != nil {
				return wenyi.Value{}, err
			}
			return wenyi.StringValue(g.loc.percent(int(math.Round(v.Float64 * 100)))), nil
		},
	}); err != nil {
		return fmt.Errorf("create update percent selector: %w", err)
	}
	if g.densityComfortSel, err = store.CreateSelector(wenyi.SelectorDesc{
		ID: selectorDensityComfortID, Name: "gallery.density-comfortable",
		Dependencies: []wenyi.SelectorDep{{Slice: slice, Key: keyDensity}},
		Compute: func() (wenyi.Value, error) {
			v, err := store.Get(slice, keyDensity)
			if err != nil {
				return wenyi.Value{}, err
			}
			return wenyi.BoolValue(v.Int64 == 0), nil
		},
	}); err != nil {
		return fmt.Errorf("create comfortable selector: %w", err)
	}
	if g.densityCompactSel, err = store.CreateSelector(wenyi.SelectorDesc{
		ID: selectorDensityCompactID, Name: "gallery.density-compact",
		Dependencies: []wenyi.SelectorDep{{Slice: slice, Key: keyDensity}},
		Compute: func() (wenyi.Value, error) {
			v, err := store.Get(slice, keyDensity)
			if err != nil {
				return wenyi.Value{}, err
			}
			return wenyi.BoolValue(v.Int64 == 1), nil
		},
	}); err != nil {
		return fmt.Errorf("create compact selector: %w", err)
	}
	if g.tagCountSel, err = store.CreateSelector(wenyi.SelectorDesc{
		ID: selectorTagCountID, Name: "gallery.tag-count",
		Dependencies: g.localizedDeps(wenyi.SelectorDep{Slice: slice, Key: keyTagCount}),
		Compute: func() (wenyi.Value, error) {
			v, err := store.Get(slice, keyTagCount)
			if err != nil {
				return wenyi.Value{}, err
			}
			return wenyi.StringValue(g.loc.itemCountLabel(int(v.Int64))), nil
		},
	}); err != nil {
		return fmt.Errorf("create tag count selector: %w", err)
	}
	if g.dialogStateSel, err = store.CreateSelector(wenyi.SelectorDesc{
		ID: selectorDialogStateID, Name: "gallery.dialog-state",
		Dependencies: g.localizedDeps(wenyi.SelectorDep{Slice: slice, Key: keyDialogOpen}),
		Compute: func() (wenyi.Value, error) {
			v, err := store.Get(slice, keyDialogOpen)
			if err != nil {
				return wenyi.Value{}, err
			}
			if v.Bool {
				return wenyi.StringValue(g.loc.dialogStateOpen()), nil
			}
			return wenyi.StringValue(g.loc.dialogStateClosed()), nil
		},
	}); err != nil {
		return fmt.Errorf("create dialog state selector: %w", err)
	}
	if g.welcomeStateSel, err = store.CreateSelector(wenyi.SelectorDesc{
		ID: selectorWelcomeStateID, Name: "gallery.welcome-state",
		Dependencies: g.localizedDeps(wenyi.SelectorDep{Slice: slice, Key: keyWelcome}),
		Compute: func() (wenyi.Value, error) {
			v, err := store.Get(slice, keyWelcome)
			if err != nil {
				return wenyi.Value{}, err
			}
			if v.Bool {
				return wenyi.StringValue(g.loc.formPreviewShown()), nil
			}
			return wenyi.StringValue(g.loc.formPreviewHidden()), nil
		},
	}); err != nil {
		return fmt.Errorf("create welcome state selector: %w", err)
	}
	if g.densityStateSel, err = store.CreateSelector(wenyi.SelectorDesc{
		ID: selectorDensityStateID, Name: "gallery.density-state",
		Dependencies: g.localizedDeps(wenyi.SelectorDep{Slice: slice, Key: keyDensity}),
		Compute: func() (wenyi.Value, error) {
			v, err := store.Get(slice, keyDensity)
			if err != nil {
				return wenyi.Value{}, err
			}
			if v.Int64 == 1 {
				return wenyi.StringValue(g.loc.formDensityCompact()), nil
			}
			return wenyi.StringValue(g.loc.formDensityComfort()), nil
		},
	}); err != nil {
		return fmt.Errorf("create density state selector: %w", err)
	}
	if g.statusSel, err = store.CreateSelector(wenyi.SelectorDesc{
		ID: selectorStatusID, Name: "gallery.status-text",
		Dependencies: g.localizedDeps(
			wenyi.SelectorDep{Slice: slice, Key: keyStatusMsg},
			wenyi.SelectorDep{Slice: slice, Key: keyStatusArg1},
			wenyi.SelectorDep{Slice: slice, Key: keyStatusArg2},
			wenyi.SelectorDep{Slice: slice, Key: keyStatusNum},
		),
		Compute: func() (wenyi.Value, error) {
			return wenyi.StringValue(g.statusDisplayText(g.statusFromStore())), nil
		},
	}); err != nil {
		return fmt.Errorf("create status selector: %w", err)
	}
	return nil
}

func clampFraction(v float64) float64 {
	if v != v { // NaN
		return 0
	}
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (g *gallery) sliceString(key uint64) string {
	v, err := g.store.Get(g.slice, key)
	if err != nil {
		return ""
	}
	return v.String
}

func (g *gallery) sliceBool(key uint64) bool {
	v, err := g.store.Get(g.slice, key)
	return err == nil && v.Bool
}

func (g *gallery) sliceInt(key uint64) int64 {
	v, err := g.store.Get(g.slice, key)
	if err != nil {
		return 0
	}
	return v.Int64
}

func (g *gallery) sliceFloat(key uint64) float64 {
	v, err := g.store.Get(g.slice, key)
	if err != nil {
		return 0
	}
	return v.Float64
}

func (g *gallery) transaction(fn func(*wenyi.StoreTx) error) {
	if err := g.store.Transaction(fn); err != nil && g.err == nil {
		g.err = err
	}
}

func (g *gallery) statusValues(st statusValue, text string) []wenyi.AppValue {
	return []wenyi.AppValue{
		{Key: keyStatus, Value: wenyi.StringValue(text)},
		{Key: keyStatusMsg, Value: wenyi.StringValue(st.Key)},
		{Key: keyStatusArg1, Value: wenyi.StringValue(st.Arg1)},
		{Key: keyStatusArg2, Value: wenyi.StringValue(st.Arg2)},
		{Key: keyStatusNum, Value: wenyi.FloatValue(st.Num)},
	}
}

func (g *gallery) setStatus(st statusValue) {
	text := g.statusDisplayText(st)
	g.transaction(func(tx *wenyi.StoreTx) error {
		return g.setStatusTx(tx, st, text)
	})
}

func (g *gallery) setStatusTx(tx *wenyi.StoreTx, st statusValue, text string) error {
	for _, entry := range g.statusValues(st, text) {
		if err := tx.Set(g.slice, entry.Key, entry.Value); err != nil {
			return err
		}
	}
	return nil
}

func (g *gallery) sectionIndex() int {
	index := int(g.sliceInt(keySection))
	if index < 0 || index >= len(sectionCatalog) {
		index = 0
	}
	return index
}

// requestSection switches sections through the store. The rebuild is deferred
// to the next advance/frame so the native event that triggered it is not
// destroyed while it is still being dispatched.
func (g *gallery) requestSection(index int) {
	if index < 0 || index >= len(sectionCatalog) {
		return
	}
	if index == g.sectionIndex() {
		return
	}
	id := sectionID(index)
	st := g.loc.statusViewing(id)
	text := g.statusDisplayText(st)
	g.transaction(func(tx *wenyi.StoreTx) error {
		if err := tx.Set(g.slice, keySection, wenyi.IntValue(int64(index))); err != nil {
			return err
		}
		return g.setStatusTx(tx, st, text)
	})
	g.pendingSection = true
}

// start registers the runtime window/router and the gallery page route, then
// navigates so the page builder creates the runtime-driven view.
func (g *gallery) start(win *wenyi.Window) error {
	if win == nil {
		return errors.New("fluent-gallery: nil window")
	}
	g.window = win
	if g.headless {
		g.router = g.rt.Router()
	} else {
		aw, err := g.rt.Windows().Register(wenyi.AppWindowDesc{
			Name: "gallery", NativeWindow: win,
		})
		if err != nil {
			return fmt.Errorf("register runtime window: %w", err)
		}
		g.runtimeWindow = aw
		g.router = g.rt.RouterFor(aw)
	}
	route, err := g.router.Register(wenyi.RouteDesc{
		ID: galleryRouteID, Path: "/gallery", Name: "gallery",
		Ops: wenyi.RouteOps{
			Build: func(ctx wenyi.PageContext) (*wenyi.Element, error) {
				return g.buildPage(ctx)
			},
			Dispose: func(wenyi.PageContext) error {
				g.releaseView()
				return nil
			},
		},
	})
	if err != nil {
		return fmt.Errorf("register gallery route: %w", err)
	}
	g.route = route
	if err := g.router.Navigate(route); err != nil {
		return fmt.Errorf("navigate gallery route: %w", err)
	}
	if g.err != nil {
		return g.err
	}
	return nil
}

func (g *gallery) buildPage(ctx wenyi.PageContext) (*wenyi.Element, error) {
	g.err = nil
	g.releaseView()
	dark := g.sliceBool(keyDark)
	g.kit, g.rtc = g.activeKit(dark)
	g.dark = dark
	parent := ctx.ParentElement()
	if !parent.Valid() {
		return nil, parent.Err()
	}
	g.applyRootStyle()
	host := g.newRawColumn(parent, fullColumnStyle(g.kit.Palette()))
	if host.Err() != nil {
		return nil, host.Err()
	}
	g.host = host
	g.buildView(host)
	if g.err != nil {
		return nil, g.err
	}
	g.scheduleUpdateTimer(ctx.Page)
	return host, nil
}

func fullColumnStyle(p fluent.Palette) wenyi.Style {
	return wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).HeightPercent(100).
		FlexGrow(1).FlexShrink(1).
		Padding(0).Gap(0).
		Background(p.Background2)
}

func (g *gallery) applyRootStyle() {
	if g.window == nil || g.window.Root() == nil {
		return
	}
	p := g.kit.Palette()
	style := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).HeightPercent(100).
		Padding(0).Gap(0).
		Background(p.Background2)
	_ = g.window.Root().SetStyle(style)
}

func (g *gallery) scheduleUpdateTimer(page wenyi.Page) {
	if page == 0 {
		return
	}
	_, _ = g.tasks.PostForPage(page, 350*time.Millisecond, func() {
		g.tickUpdateProgress()
		g.scheduleUpdateTimer(page)
	})
}

func (g *gallery) tickUpdateProgress() {
	cur, err := g.store.Get(g.slice, keyUpdateProgress)
	if err != nil {
		return
	}
	next := cur.Float64 + 0.05
	if next > 0.9501 {
		next = 0.45
	}
	next = math.Round(next*100) / 100
	_ = g.store.Transaction(func(tx *wenyi.StoreTx) error {
		return tx.Set(g.slice, keyUpdateProgress, wenyi.FloatValue(next))
	})
}

// ---- Responsive width ------------------------------------------------------

func maxColumnsForWidth(width float32) int {
	switch {
	case width < 1000:
		return 1
	case width < 1180:
		return 2
	default:
		return 3
	}
}

func (g *gallery) layoutWidth() float32 {
	if g.window != nil && g.window.Root() != nil && g.window.Root().Valid() {
		if rect, err := g.window.Root().Layout(); err == nil && rect.W > 0 {
			return rect.W
		}
	}
	if g.opts.width > 0 {
		return float32(g.opts.width)
	}
	return 1200
}

func (g *gallery) buildView(host *wenyi.Element) {
	g.releaseView()
	dark := g.sliceBool(keyDark)
	kit, rtc := g.activeKit(dark)
	g.kit, g.rtc = kit, rtc
	g.dark = dark
	g.applyRootStyle()
	section := g.sectionIndex()
	g.activeWidth = g.layoutWidth()
	g.activeCols = maxColumnsForWidth(g.activeWidth)
	g.contentWidth = g.activeWidth - sidebarWidth - 2*contentPadH
	if g.contentWidth < 200 {
		g.contentWidth = 200
	}
	root := g.newRawColumn(host, fullColumnStyle(kit.Palette()))
	if root.Err() != nil {
		g.record(root.Err())
		return
	}
	g.view = &galleryView{
		kit: kit, rtc: rtc, root: root,
		builtCols: g.activeCols, builtWidth: g.activeWidth, section: section,
		navButtons:         make(map[int]wenyi.ComponentInstance),
		overviewEntryCards: make(map[string]wenyi.ComponentInstance),
	}
	_ = root.SetDebugName("gallery.root")
	g.inPanel = false
	g.buildShell(root, section)
	g.buildDialog(root)
	if g.err != nil {
		return
	}
	g.view.section = section
}

func (g *gallery) releaseView() {
	v := g.view
	if v == nil {
		return
	}
	g.releasePanelOf(v)
	for i := len(v.bindings) - 1; i >= 0; i-- {
		_ = v.rtc.Unbind(v.bindings[i])
	}
	v.bindings = nil
	for _, inst := range v.instances {
		_ = v.rtc.Destroy(inst)
	}
	v.instances = nil
	if v.root != nil && v.root.Valid() {
		_ = v.root.Destroy()
	}
	g.view = nil
	g.inPanel = false
}

// releasePanel drops the bookkeeping for the previous runtime Tabs panel. The
// Tabs implementation has already destroyed its native panel tree; stale
// handles are ignored here and the recorded wrappers are simply forgotten.
func (g *gallery) releasePanel() {
	if g.view != nil {
		g.releasePanelOf(g.view)
	}
}

func (g *gallery) releasePanelOf(v *galleryView) {
	if len(v.panelBindings) > 0 {
		drop := make(map[wenyi.Binding]bool, len(v.panelBindings))
		for i := len(v.panelBindings) - 1; i >= 0; i-- {
			drop[v.panelBindings[i]] = true
			_ = v.rtc.Unbind(v.panelBindings[i])
		}
		live := v.bindings[:0]
		for _, b := range v.bindings {
			if !drop[b] {
				live = append(live, b)
			}
		}
		v.bindings = live
		v.panelBindings = nil
	}
	if len(v.panelInstances) > 0 {
		drop := make(map[wenyi.ComponentInstance]bool, len(v.panelInstances))
		for _, inst := range v.panelInstances {
			drop[inst] = true
			_ = v.rtc.Destroy(inst)
		}
		live := v.instances[:0]
		for _, inst := range v.instances {
			if !drop[inst] {
				live = append(live, inst)
			}
		}
		v.instances = live
		liveTickers := v.tickers[:0]
		for _, inst := range v.tickers {
			if !drop[inst] {
				liveTickers = append(liveTickers, inst)
			}
		}
		v.tickers = liveTickers
		if drop[v.tagsRow] {
			v.tagsRow = 0
		}
		v.panelInstances = nil
	}
}

func (g *gallery) advance(dt float64) {
	if g.headless {
		dt = 1.0 / 60.0
	}
	if dt <= 0 || dt > 0.1 || dt != dt {
		dt = 1.0 / 60.0
	}
	if v := g.view; v != nil {
		for _, ticker := range v.tickers {
			_ = v.rtc.Tick(ticker, dt)
		}
		width := g.layoutWidth()
		if width > 0 && absFloat(width-v.builtWidth) > 0.5 {
			if absFloat(width-g.resizeWidth) > 0.5 {
				g.resizeWidth = width
				g.resizeFrames = 0
			} else {
				g.resizeFrames++
				if g.resizeFrames >= 2 {
					g.pendingReflow = true
				}
			}
		} else {
			g.resizeWidth = width
			g.resizeFrames = 0
		}
	}
	rebuild := false
	if g.pendingLocale {
		g.pendingLocale = false
		g.applyLocaleState()
		rebuild = true
	}
	if g.pendingPalette {
		g.pendingPalette = false
		rebuild = true
	}
	if g.pendingSection {
		g.pendingSection = false
		rebuild = true
	}
	if g.pendingReflow {
		g.pendingReflow = false
		g.resizeFrames = 0
		rebuild = true
	}
	if rebuild {
		g.rebuildView()
	}
}

// applyLocaleState refreshes store fields that cache translated defaults
// (status text, default dialog name, default keyed items) after a locale
// switch. It runs from the deferred advance step, never from inside the native
// subscription callback, so the locale transaction stays a single commit.
func (g *gallery) applyLocaleState() {
	updates := make([]wenyi.AppValue, 0, g.initialItems+2)
	status := g.statusDisplayText(g.statusFromStore())
	if status != g.sliceString(keyStatus) {
		updates = append(updates, wenyi.AppValue{Key: keyStatus, Value: wenyi.StringValue(status)})
	}
	newDefault := g.loc.dialogDefaultName()
	if g.defaultDialog != newDefault {
		if g.sliceString(keyDialogName) == g.defaultDialog {
			updates = append(updates, wenyi.AppValue{Key: keyDialogName, Value: wenyi.StringValue(newDefault)})
		}
		g.defaultDialog = newDefault
	}
	tags := g.loc.initialTagTexts(g.initialItems)
	for i := 0; i < len(tags); i++ {
		if g.sliceString(tagKey(i)) != tags[i] {
			updates = append(updates, wenyi.AppValue{Key: tagKey(i), Value: wenyi.StringValue(tags[i])})
		}
	}
	if len(updates) == 0 {
		return
	}
	g.transaction(func(tx *wenyi.StoreTx) error {
		for _, entry := range updates {
			if err := tx.Set(g.slice, entry.Key, entry.Value); err != nil {
				return err
			}
		}
		return nil
	})
}

func absFloat(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func (g *gallery) rebuildView() {
	if g.host == nil || !g.host.Valid() {
		return
	}
	g.releaseView()
	g.buildView(g.host)
}

func (g *gallery) record(err error) {
	if err != nil && g.err == nil {
		g.err = err
	}
}

func (g *gallery) add(inst wenyi.ComponentInstance, err error) wenyi.ComponentInstance {
	if err != nil {
		g.record(err)
		return 0
	}
	if g.view != nil && inst != 0 {
		g.view.instances = append(g.view.instances, inst)
		if g.inPanel {
			g.view.panelInstances = append(g.view.panelInstances, inst)
		}
	}
	return inst
}

func (g *gallery) rootOf(inst wenyi.ComponentInstance) *wenyi.Element {
	if inst == 0 {
		return &wenyi.Element{}
	}
	root, ok := g.rtc.Root(inst)
	if !ok {
		return &wenyi.Element{}
	}
	return root
}

// tabPanel scopes runtime components/bindings created inside a runtime Tabs
// content builder so switching panels can release the previous bookkeeping.
func (g *gallery) tabPanel(fn func(panel *wenyi.Element)) func(panel *wenyi.Element) {
	return func(panel *wenyi.Element) {
		g.releasePanel()
		prev := g.inPanel
		g.inPanel = true
		defer func() { g.inPanel = prev }()
		fn(panel)
	}
}

// ---- Runtime component constructor helpers ---------------------------------

// noteComponent records which coarse Fluent runtime definitions the gallery
// has instantiated across pages. It is an audit helper for tests, not state.
func (g *gallery) noteComponent(component fluent.RuntimeComponent) {
	if g.usedComponents != nil {
		g.usedComponents[component] = true
	}
}

func (g *gallery) rowInstance(parent *wenyi.Element, opts ...fluent.RowOption) (wenyi.ComponentInstance, *wenyi.Element) {
	g.noteComponent(fluent.RuntimeRow)
	inst, err := g.rtc.Row(parent, 0, opts...)
	id := g.add(inst, err)
	return id, g.rootOf(id)
}

func (g *gallery) row(parent *wenyi.Element, opts ...fluent.RowOption) *wenyi.Element {
	_, root := g.rowInstance(parent, opts...)
	return root
}

func (g *gallery) column(parent *wenyi.Element, opts ...fluent.ColumnOption) *wenyi.Element {
	g.noteComponent(fluent.RuntimeColumn)
	inst, err := g.rtc.Column(parent, 0, opts...)
	return g.rootOf(g.add(inst, err))
}

func (g *gallery) text(parent *wenyi.Element, text string, opts ...fluent.TextOption) *wenyi.Element {
	g.noteComponent(fluent.RuntimeText)
	inst, err := g.rtc.Text(parent, 0, text, opts...)
	return g.rootOf(g.add(inst, err))
}

func (g *gallery) textInstance(parent *wenyi.Element, text string, opts ...fluent.TextOption) wenyi.ComponentInstance {
	g.noteComponent(fluent.RuntimeText)
	inst, err := g.rtc.Text(parent, 0, text, opts...)
	return g.add(inst, err)
}

func (g *gallery) button(parent *wenyi.Element, label string, opts ...fluent.ButtonOption) *wenyi.Element {
	g.noteComponent(fluent.RuntimeButton)
	inst, err := g.rtc.Button(parent, 0, label, opts...)
	return g.rootOf(g.add(inst, err))
}

func (g *gallery) buttonInstance(parent *wenyi.Element, label string, opts ...fluent.ButtonOption) wenyi.ComponentInstance {
	g.noteComponent(fluent.RuntimeButton)
	inst, err := g.rtc.Button(parent, 0, label, opts...)
	return g.add(inst, err)
}

func (g *gallery) iconButton(parent *wenyi.Element, glyph string, opts ...fluent.ButtonOption) *wenyi.Element {
	g.noteComponent(fluent.RuntimeIconButton)
	inst, err := g.rtc.IconButton(parent, 0, glyph, opts...)
	return g.rootOf(g.add(inst, err))
}

func (g *gallery) textBox(parent *wenyi.Element, value string, opts ...fluent.TextBoxOption) *wenyi.Element {
	g.noteComponent(fluent.RuntimeTextBox)
	inst, err := g.rtc.TextBox(parent, 0, value, opts...)
	return g.rootOf(g.add(inst, err))
}

func (g *gallery) textBoxInstance(parent *wenyi.Element, value string, opts ...fluent.TextBoxOption) wenyi.ComponentInstance {
	g.noteComponent(fluent.RuntimeTextBox)
	inst, err := g.rtc.TextBox(parent, 0, value, opts...)
	return g.add(inst, err)
}

func (g *gallery) textArea(parent *wenyi.Element, value string, opts ...fluent.TextAreaOption) *wenyi.Element {
	g.noteComponent(fluent.RuntimeTextArea)
	inst, err := g.rtc.TextArea(parent, 0, value, opts...)
	return g.rootOf(g.add(inst, err))
}

func (g *gallery) checkboxInstance(parent *wenyi.Element, label string, checked bool, opts ...fluent.CheckboxOption) wenyi.ComponentInstance {
	g.noteComponent(fluent.RuntimeCheckbox)
	inst, err := g.rtc.Checkbox(parent, 0, label, checked, opts...)
	return g.add(inst, err)
}

func (g *gallery) checkbox(parent *wenyi.Element, label string, checked bool, opts ...fluent.CheckboxOption) *wenyi.Element {
	return g.rootOf(g.checkboxInstance(parent, label, checked, opts...))
}

func (g *gallery) radioInstance(parent *wenyi.Element, label string, checked bool, opts ...fluent.RadioOption) wenyi.ComponentInstance {
	g.noteComponent(fluent.RuntimeRadio)
	inst, err := g.rtc.Radio(parent, 0, label, checked, opts...)
	return g.add(inst, err)
}

func (g *gallery) radio(parent *wenyi.Element, label string, checked bool, opts ...fluent.RadioOption) *wenyi.Element {
	return g.rootOf(g.radioInstance(parent, label, checked, opts...))
}

func (g *gallery) switchInstance(parent *wenyi.Element, label string, checked bool, opts ...fluent.SwitchOption) wenyi.ComponentInstance {
	g.noteComponent(fluent.RuntimeSwitch)
	inst, err := g.rtc.Switch(parent, 0, label, checked, opts...)
	return g.add(inst, err)
}

func (g *gallery) switchControl(parent *wenyi.Element, label string, checked bool, opts ...fluent.SwitchOption) *wenyi.Element {
	return g.rootOf(g.switchInstance(parent, label, checked, opts...))
}

func (g *gallery) toggleInstance(parent *wenyi.Element, label string, checked bool, opts ...fluent.SwitchOption) wenyi.ComponentInstance {
	g.noteComponent(fluent.RuntimeToggle)
	inst, err := g.rtc.Toggle(parent, 0, label, checked, opts...)
	return g.add(inst, err)
}

func (g *gallery) sliderInstance(parent *wenyi.Element, value float64, opts ...fluent.SliderOption) wenyi.ComponentInstance {
	g.noteComponent(fluent.RuntimeSlider)
	inst, err := g.rtc.Slider(parent, 0, value, opts...)
	return g.add(inst, err)
}

func (g *gallery) slider(parent *wenyi.Element, value float64, opts ...fluent.SliderOption) *wenyi.Element {
	return g.rootOf(g.sliderInstance(parent, value, opts...))
}

func (g *gallery) progressBarInstance(parent *wenyi.Element, progress float64, opts ...fluent.ProgressBarOption) wenyi.ComponentInstance {
	g.noteComponent(fluent.RuntimeProgressBar)
	inst, err := g.rtc.ProgressBar(parent, 0, progress, opts...)
	id := g.add(inst, err)
	if id != 0 && g.view != nil {
		if root := g.rootOf(id); root.Valid() && root.Indeterminate() {
			g.view.tickers = append(g.view.tickers, id)
		}
	}
	return id
}

func (g *gallery) progressBar(parent *wenyi.Element, progress float64, opts ...fluent.ProgressBarOption) *wenyi.Element {
	return g.rootOf(g.progressBarInstance(parent, progress, opts...))
}

func (g *gallery) spinnerInstance(parent *wenyi.Element, opts ...fluent.SpinnerOption) wenyi.ComponentInstance {
	g.noteComponent(fluent.RuntimeSpinner)
	inst, err := g.rtc.Spinner(parent, 0, opts...)
	id := g.add(inst, err)
	if id != 0 && g.view != nil {
		g.view.tickers = append(g.view.tickers, id)
	}
	return id
}

func (g *gallery) spinner(parent *wenyi.Element, opts ...fluent.SpinnerOption) *wenyi.Element {
	return g.rootOf(g.spinnerInstance(parent, opts...))
}

func (g *gallery) badge(parent *wenyi.Element, text string, opts ...fluent.BadgeOption) *wenyi.Element {
	g.noteComponent(fluent.RuntimeBadge)
	inst, err := g.rtc.Badge(parent, 0, text, opts...)
	return g.rootOf(g.add(inst, err))
}

func (g *gallery) divider(parent *wenyi.Element, opts ...fluent.DividerOption) *wenyi.Element {
	g.noteComponent(fluent.RuntimeDivider)
	inst, err := g.rtc.Divider(parent, 0, opts...)
	return g.rootOf(g.add(inst, err))
}

func (g *gallery) cardInstance(parent *wenyi.Element, opts ...fluent.CardOption) (wenyi.ComponentInstance, *wenyi.Element) {
	g.noteComponent(fluent.RuntimeCard)
	inst, err := g.rtc.Card(parent, 0, opts...)
	id := g.add(inst, err)
	return id, g.rootOf(id)
}

func (g *gallery) surface(parent *wenyi.Element, opts ...fluent.SurfaceOption) *wenyi.Element {
	g.noteComponent(fluent.RuntimeSurface)
	inst, err := g.rtc.Surface(parent, 0, opts...)
	return g.rootOf(g.add(inst, err))
}

func (g *gallery) field(parent *wenyi.Element, label string, control func(*wenyi.Element), opts ...fluent.FieldOption) *wenyi.Element {
	g.noteComponent(fluent.RuntimeField)
	inst, err := g.rtc.Field(parent, 0, label, control, opts...)
	return g.rootOf(g.add(inst, err))
}

func (g *gallery) infoBar(parent *wenyi.Element, title, message string, opts ...fluent.InfoBarOption) *wenyi.Element {
	g.noteComponent(fluent.RuntimeInfoBar)
	inst, err := g.rtc.InfoBar(parent, 0, title, message, opts...)
	return g.rootOf(g.add(inst, err))
}

func (g *gallery) tooltip(parent *wenyi.Element, text string, opts ...fluent.TooltipOption) *wenyi.Element {
	inst := g.tooltipInstance(parent, text, opts...)
	return g.rootOf(inst)
}

func (g *gallery) tooltipInstance(parent *wenyi.Element, text string, opts ...fluent.TooltipOption) wenyi.ComponentInstance {
	g.noteComponent(fluent.RuntimeTooltip)
	inst, err := g.rtc.Tooltip(parent, 0, text, opts...)
	return g.add(inst, err)
}

// ---- Native Store property bindings ---------------------------------------

func (g *gallery) bindSlice(inst wenyi.ComponentInstance, prop wenyi.Property, key uint64) {
	if inst == 0 {
		return
	}
	binding, err := g.rtc.BindSlice(inst, prop, g.slice, key, 0)
	if err != nil {
		g.record(err)
		return
	}
	g.view.bindings = append(g.view.bindings, binding)
	if g.inPanel {
		g.view.panelBindings = append(g.view.panelBindings, binding)
	}
}

func (g *gallery) bindSelector(inst wenyi.ComponentInstance, prop wenyi.Property, selector wenyi.Selector) {
	if inst == 0 {
		return
	}
	binding, err := g.rtc.BindSelector(inst, prop, selector, 0)
	if err != nil {
		g.record(err)
		return
	}
	g.view.bindings = append(g.view.bindings, binding)
	if g.inPanel {
		g.view.panelBindings = append(g.view.panelBindings, binding)
	}
}

// ---- Store-driven actions (coarse callbacks) -------------------------------

func (g *gallery) onNameChanged(value string) {
	cur, err := g.store.Get(g.slice, keyName)
	if err != nil || cur.String == value {
		return
	}
	st := g.loc.statusProfileUpdated()
	text := g.statusDisplayText(st)
	g.transaction(func(tx *wenyi.StoreTx) error {
		if err := tx.Set(g.slice, keyName, wenyi.StringValue(value)); err != nil {
			return err
		}
		return g.setStatusTx(tx, st, text)
	})
}

func (g *gallery) onEmailChanged(value string) {
	cur, err := g.store.Get(g.slice, keyEmail)
	if err != nil || cur.String == value {
		return
	}
	st := g.loc.statusProfileUpdated()
	text := g.statusDisplayText(st)
	g.transaction(func(tx *wenyi.StoreTx) error {
		if err := tx.Set(g.slice, keyEmail, wenyi.StringValue(value)); err != nil {
			return err
		}
		return g.setStatusTx(tx, st, text)
	})
}

func (g *gallery) onEndpointChanged(value string) {
	cur, err := g.store.Get(g.slice, keyEndpoint)
	if err != nil || cur.String == value {
		return
	}
	st := g.loc.statusEndpointUpdated()
	text := g.statusDisplayText(st)
	g.transaction(func(tx *wenyi.StoreTx) error {
		if err := tx.Set(g.slice, keyEndpoint, wenyi.StringValue(value)); err != nil {
			return err
		}
		return g.setStatusTx(tx, st, text)
	})
}

func (g *gallery) onReleaseNotesChanged(value string) {
	cur, err := g.store.Get(g.slice, keyReleaseNotes)
	if err != nil || cur.String == value {
		return
	}
	st := g.loc.statusReleaseNotesUpdated()
	text := g.statusDisplayText(st)
	g.transaction(func(tx *wenyi.StoreTx) error {
		if err := tx.Set(g.slice, keyReleaseNotes, wenyi.StringValue(value)); err != nil {
			return err
		}
		return g.setStatusTx(tx, st, text)
	})
}

func (g *gallery) onWelcomeChanged(v bool) {
	cur, err := g.store.Get(g.slice, keyWelcome)
	if err != nil || cur.Bool == v {
		return
	}
	st := g.loc.statusWelcomeHidden()
	if v {
		st = g.loc.statusWelcomeShown()
	}
	text := g.statusDisplayText(st)
	g.transaction(func(tx *wenyi.StoreTx) error {
		if err := tx.Set(g.slice, keyWelcome, wenyi.BoolValue(v)); err != nil {
			return err
		}
		return g.setStatusTx(tx, st, text)
	})
}

func (g *gallery) onDensityChanged(v bool, density int64, labelKey string) {
	if !v {
		return
	}
	cur, err := g.store.Get(g.slice, keyDensity)
	if err != nil || cur.Int64 == density {
		return
	}
	st := g.loc.statusDensity(labelKey)
	text := g.statusDisplayText(st)
	g.transaction(func(tx *wenyi.StoreTx) error {
		if err := tx.Set(g.slice, keyDensity, wenyi.IntValue(density)); err != nil {
			return err
		}
		return g.setStatusTx(tx, st, text)
	})
}

func (g *gallery) onNotificationsChanged(v bool) {
	cur, err := g.store.Get(g.slice, keyNotifications)
	if err != nil || cur.Bool == v {
		return
	}
	st := g.loc.statusNotifications(v)
	text := g.statusDisplayText(st)
	g.transaction(func(tx *wenyi.StoreTx) error {
		if err := tx.Set(g.slice, keyNotifications, wenyi.BoolValue(v)); err != nil {
			return err
		}
		return g.setStatusTx(tx, st, text)
	})
}

func (g *gallery) onSmallSwitchChanged(v bool) {
	cur, err := g.store.Get(g.slice, keySmallSwitch)
	if err != nil || cur.Bool == v {
		return
	}
	st := g.loc.statusSmallSwitch(v)
	text := g.statusDisplayText(st)
	g.transaction(func(tx *wenyi.StoreTx) error {
		if err := tx.Set(g.slice, keySmallSwitch, wenyi.BoolValue(v)); err != nil {
			return err
		}
		return g.setStatusTx(tx, st, text)
	})
}

func (g *gallery) onQuotaChanged(v float64) {
	if v < 0 {
		v = 0
	}
	if v > 100 {
		v = 100
	}
	cur, err := g.store.Get(g.slice, keyQuota)
	if err != nil || math.Abs(cur.Float64-v) < 1e-9 {
		return
	}
	st := g.loc.statusQuota(int(math.Round(v)))
	text := g.statusDisplayText(st)
	g.transaction(func(tx *wenyi.StoreTx) error {
		if err := tx.Set(g.slice, keyQuota, wenyi.FloatValue(v)); err != nil {
			return err
		}
		return g.setStatusTx(tx, st, text)
	})
}

func (g *gallery) togglePalette() {
	cur, err := g.store.Get(g.slice, keyDark)
	if err != nil {
		return
	}
	next := !cur.Bool
	g.transaction(func(tx *wenyi.StoreTx) error {
		return tx.Set(g.slice, keyDark, wenyi.BoolValue(next))
	})
	g.pendingPalette = true
}

// toggleLanguage switches the owned i18n service in one native transaction.
// The native locale subscription stages a deferred rebuild of all static copy;
// selectors and bindings observe the locale store key directly.
func (g *gallery) toggleLanguage() {
	if g.i18n == nil {
		return
	}
	current, err := g.i18n.CurrentLocale()
	if err != nil {
		g.record(err)
		return
	}
	target := localeChinese
	if current.Language() == "zh" {
		target = localeEnglish
	}
	if err := g.i18n.SetLocale(target); err != nil {
		g.record(err)
	}
}

func (g *gallery) openDialog() {
	cur, err := g.store.Get(g.slice, keyDialogOpen)
	if err == nil && cur.Bool {
		return
	}
	g.transaction(func(tx *wenyi.StoreTx) error {
		return tx.Set(g.slice, keyDialogOpen, wenyi.BoolValue(true))
	})
}

func (g *gallery) onDialogNativeClosed() {
	if g.slice == 0 {
		return
	}
	cur, err := g.store.Get(g.slice, keyDialogOpen)
	if err != nil || !cur.Bool {
		return
	}
	g.transaction(func(tx *wenyi.StoreTx) error {
		return tx.Set(g.slice, keyDialogOpen, wenyi.BoolValue(false))
	})
}

func (g *gallery) confirmCreate() {
	name := strings.TrimSpace(g.sliceString(keyDialogName))
	if name == "" {
		name = g.loc.dialogFallbackName()
	}
	count := int(g.sliceInt(keyTagCount))
	if count < 0 {
		count = 0
	}
	st := g.loc.statusCreated(name)
	text := g.statusDisplayText(st)
	g.transaction(func(tx *wenyi.StoreTx) error {
		if err := tx.Set(g.slice, keyDialogOpen, wenyi.BoolValue(false)); err != nil {
			return err
		}
		if err := g.setStatusTx(tx, st, text); err != nil {
			return err
		}
		if count < maxGalleryTags {
			if err := tx.Set(g.slice, keyTagCount, wenyi.IntValue(int64(count+1))); err != nil {
				return err
			}
			if err := tx.Set(g.slice, tagKey(count), wenyi.StringValue(name)); err != nil {
				return err
			}
		}
		return nil
	})
	g.reconcileTags()
}

func (g *gallery) cancelDialog() {
	st := g.loc.statusDialogCanceled()
	text := g.statusDisplayText(st)
	g.transaction(func(tx *wenyi.StoreTx) error {
		if err := tx.Set(g.slice, keyDialogOpen, wenyi.BoolValue(false)); err != nil {
			return err
		}
		return g.setStatusTx(tx, st, text)
	})
}

func (g *gallery) onTabSelected(index int) {
	st := g.loc.statusTab(index)
	text := g.statusDisplayText(st)
	g.transaction(func(tx *wenyi.StoreTx) error {
		if err := tx.Set(g.slice, keyTabIndex, wenyi.IntValue(int64(index))); err != nil {
			return err
		}
		return g.setStatusTx(tx, st, text)
	})
}

var stepValues = []float64{0.20, 0.46, 0.72, 0.94}

func (g *gallery) stepProgress() {
	index := int(g.sliceInt(keyStepIndex))
	nextIndex := (index + 1) % len(stepValues)
	next := stepValues[nextIndex]
	st := g.loc.statusStep(int(math.Round(next * 100)))
	text := g.statusDisplayText(st)
	g.transaction(func(tx *wenyi.StoreTx) error {
		if err := tx.Set(g.slice, keyStepIndex, wenyi.IntValue(int64(nextIndex))); err != nil {
			return err
		}
		if err := tx.Set(g.slice, keyStepProgress, wenyi.FloatValue(next)); err != nil {
			return err
		}
		return g.setStatusTx(tx, st, text)
	})
}

func (g *gallery) resetAll() {
	tags := g.loc.initialTagTexts(g.initialItems)
	st := g.loc.statusReset()
	text := g.statusDisplayText(st)
	dialogDefault := g.loc.dialogDefaultName()
	g.transaction(func(tx *wenyi.StoreTx) error {
		sets := []wenyi.AppValue{
			{Key: keyName, Value: wenyi.StringValue(g.loc.formNameValue())},
			{Key: keyEmail, Value: wenyi.StringValue(g.loc.formEmailValue())},
			{Key: keyEndpoint, Value: wenyi.StringValue(g.loc.formEndpointValue())},
			{Key: keyReleaseNotes, Value: wenyi.StringValue("")},
			{Key: keyWelcome, Value: wenyi.BoolValue(true)},
			{Key: keyNotifications, Value: wenyi.BoolValue(true)},
			{Key: keySmallSwitch, Value: wenyi.BoolValue(false)},
			{Key: keyDensity, Value: wenyi.IntValue(0)},
			{Key: keyQuota, Value: wenyi.FloatValue(62)},
			{Key: keyDialogOpen, Value: wenyi.BoolValue(false)},
			{Key: keyDialogName, Value: wenyi.StringValue(dialogDefault)},
			{Key: keyDialogPin, Value: wenyi.BoolValue(true)},
			{Key: keyDialogNotify, Value: wenyi.BoolValue(false)},
			{Key: keyStepIndex, Value: wenyi.IntValue(0)},
			{Key: keyStepProgress, Value: wenyi.FloatValue(0.62)},
			{Key: keyUpdateProgress, Value: wenyi.FloatValue(0.45)},
			{Key: keyTagCount, Value: wenyi.IntValue(int64(len(tags)))},
		}
		for _, entry := range sets {
			if err := tx.Set(g.slice, entry.Key, entry.Value); err != nil {
				return err
			}
		}
		if err := g.setStatusTx(tx, st, text); err != nil {
			return err
		}
		for i := 0; i < maxGalleryTags; i++ {
			text := ""
			if i < len(tags) {
				text = tags[i]
			}
			if err := tx.Set(g.slice, tagKey(i), wenyi.StringValue(text)); err != nil {
				return err
			}
		}
		return nil
	})
	g.defaultDialog = dialogDefault
	g.reconcileTags()
}

// ---- Dynamic keyed badge children -----------------------------------------

type tagLook struct {
	color      fluent.BadgeColor
	appearance fluent.BadgeAppearance
	shape      fluent.BadgeShape
}

var tagLooks = []tagLook{
	{color: fluent.BadgeBrand, appearance: fluent.BadgeFilled},
	{color: fluent.BadgeSuccess, appearance: fluent.BadgeTint},
	{color: fluent.BadgeWarning, appearance: fluent.BadgeFilled},
	{color: fluent.BadgeDanger, appearance: fluent.BadgeGhost},
	{color: fluent.BadgeInformative, appearance: fluent.BadgeOutline},
	{color: fluent.BadgeBrand, appearance: fluent.BadgeTint, shape: fluent.BadgeRounded},
}

func tagBadgeProps(text string, index int) fluent.BadgeProps {
	look := tagLooks[index%len(tagLooks)]
	return fluent.BadgeProps{
		Text:       text,
		Size:       fluent.SizeMedium,
		Color:      look.color,
		Appearance: look.appearance,
		Shape:      look.shape,
	}
}

func (g *gallery) reconcileTags() {
	if g.slice == 0 || g.view == nil || g.view.tagsRow == 0 {
		return
	}
	if _, ok := g.view.rtc.Root(g.view.tagsRow); !ok {
		return
	}
	g.noteComponent(fluent.RuntimeBadge)
	count := int(g.sliceInt(keyTagCount))
	if count < 0 {
		count = 0
	}
	if count > maxGalleryTags {
		count = maxGalleryTags
	}
	children := make([]fluent.RuntimeChild, 0, count)
	for i := 0; i < count; i++ {
		text := g.sliceString(tagKey(i))
		if text == "" {
			continue
		}
		props, err := fluent.RuntimeProps(fluent.RuntimeBadge, tagBadgeProps(text, i))
		if err != nil {
			g.record(err)
			return
		}
		children = append(children, fluent.RuntimeChild{
			Component: fluent.RuntimeBadge,
			Key:       uint64(i + 1),
			Props:     props,
		})
	}
	if err := g.view.rtc.ReconcileChildren(g.view.tagsRow, children); err != nil {
		g.record(err)
	}
}
