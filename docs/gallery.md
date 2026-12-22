# Fluent 2 Gallery — Information Architecture and Verification

`examples/fluent-gallery` is the interactive and headless showcase for
`github.com/dingtongbin/go-wenyi-fluent/pkg/fluent`. It is organized as an enterprise
WinUI 3 / Fluent 2 component gallery: one navigation model, consistent page
headers, categorized component and pattern pages, one shared example template,
an instance-owned config service and i18n localizer with embedded English and
Simplified Chinese catalogs, and a responsive shell.

## 1. Shell and layout model

| Region | Implementation |
| --- | --- |
| Persistent app bar | 48px Fluent surface with brand mark, `Fluent 2` title, `Go` badge, `Component gallery` tag, live AppStore status text (bound to the locale-aware status selector), a 1px hairline separator, quiet `Subtle` `Reset` / palette / `中 / EN` commands and one accent `Primary` `New item` action (WinUI 3 CommandBar-style hierarchy). Anchored tooltips explain each action. Below 1000px the brand tag is hidden and the status column narrows to 150px so every action stays inside the window in both locales. |
| Left navigation pane | 240px `Background1` chrome pane with a `Stroke2` trailing divider and `GET STARTED`, `COMPONENTS`, `PATTERNS` and `SHOWCASES` groups (19 sections). Every item is one 36px full-width row: an integrated 3×16px compound-brand indicator at the leading edge, a selected `SubtleBackgroundSelected` pill fill (transparent when unselected, with a faint hover fill), and a `Subtle` runtime Button whose icon and label are left-aligned via `AlignStart()` with identical icon/label indents across all rows. The pane is a vertical `ScrollArea` and overflows cleanly at short window heights so every new showcase remains reachable. |
| Content viewport | A `wenyi.ScrollArea` (`gallery.content.scroll`) fills the remaining space and receives the active Kit's explicit Fluent scrollbar tokens through `Kit.ApplyScrollbarStyle`. Its content column uses 32px horizontal padding, 24px top padding, 44px bottom padding and a 20px vertical section rhythm. |
| Page header | Consistent eyebrow (`Caption1Strong`, brand foreground), page title (`Title2`) and one-sentence description (`Body1`, secondary foreground). |
| Responsive grid | Equal-width columns with a 16px gutter computed from the actual shell width. Breakpoints: `< 1000px` → 1 column, `1000–1179px` → 2 columns, `≥ 1180px` → 3 columns. A resize settles for two frames before rebuilding; within a breakpoint flex widths are pixel-exact to avoid percentage-width intrinsic-measurement drift. |
| Copy layer | `copy.go` keeps only structural metadata (section IDs, icon/key assignments, option keys and sample-key references). All user-visible prose lives in embedded `catalogs/en.json` and `catalogs/zh-Hans.json`, accessed through the gallery's owned `i18n.Service` and `localizer.go`; no package-global locale or copy state exists. |

### Shared example template

Every example is built through `tileCard` (`shell.go`):

1. Fluent `Card` (`CardFilled`, `SizeLarge`, 16px padding, 12px gap, 8px
   overlay radius, 1px `Palette.WinUI().CardStrokeSolid` hairline, resting
   elevation 0, `Grow()` so cards in one row share a height): a flat Windows 11
   Settings-style card on the `Background2` page with `Background1` fill.
2. Header runtime `Column` with a `Subtitle2` title and a `Body1` purpose
   sentence (secondary ink).
3. A controlled demo `Column` with 10px gap. All demo controls, state matrices
   and captions live inside this area.

The Index/Overview quick-entry tiles are intentionally interactive Cards with
the same title/purpose/category hierarchy plus an `Open section →` caption.

## 2. Section catalog

`sectionCatalog` in `copy.go` is the single ordered structural source (ID,
group key, icon) for the sidebar, page headers, `--section` IDs, legacy
`--tab` mapping and tests. The localized group, eyebrow, title, description and
nav labels come from `section.<id>.*` catalog keys; the table below shows the
default `en` copy (the `zh-Hans` catalog provides a complete translation).

| Index | Group | Section ID | Navigation label | Purpose / example tiles |
| --- | --- | --- | --- | --- |
| 0 | GET STARTED | `overview` | Overview | Purpose page, not a random card wall: 6 interactive quick-entry cards; `Design principles` (tokens not themes, native controls, runtime-owned state); `Live workspace` tile with bound status, bound quota value + progress bar, active palette, runtime definition/kit summary, loaded font faces and navigation actions. |
| 1 | GET STARTED | `foundations` | Foundations | Brand, neutral/surface and status token palettes with 40px swatches, stronger token labels and live hex values; display/heading and body/caption typography roles; icon library (Segoe Fluent Icons, click status) and loaded icon-font note; radii 2–16px and `Surface` elevation 4/16 samples. |
| 2 | COMPONENTS | `buttons` | Buttons | `Appearances & sizes` matrix (Primary, Secondary, Subtle, Outline, Transparent × Small 24 / Medium 32 / Large 40 with click status); `Icons & icon buttons` (icon+label and icon-only appearances); `Disabled states` for all five appearances. |
| 3 | COMPONENTS | `inputs` | Text inputs | `TextBox sizes` (24/32/40); `TextBox states` (default, placeholder, read-only, disabled); `TextArea sizes` (40/52/64 min heights); `Fields & validation` (required Field with hint, invalid Field with error text and validation disc). |
| 4 | COMPONENTS | `selection` | Selection | `Checkbox` (checked, unchecked, mixed, disabled on/off, sizes); `Radio` (channel group, disabled); `Switches & toggles` (Switch, small Switch, runtime Toggle alias, disabled); `Shared control ramp` (Checkbox/Radio/Switch at 24/32/40). |
| 5 | COMPONENTS | `sliders` | Sliders | `Interactive slider` bound to the AppStore quota with selector-projected percentage; `Sizes` (small/medium/large); `States & steps` (disabled, stepped range 0–4). |
| 6 | COMPONENTS | `progress` | Progress & spinners | `Determinate progress` tone/thickness matrix; `Stepped progress` bound bar + step button; `Indeterminate & vertical` (32% brand segment advanced by the gallery's coarse per-frame `rc.Tick`, vertical bars); `Spinners` 16–44px ladder, inverted spinner on brand and tick caption. |
| 7 | COMPONENTS | `badges` | Badges & dividers | `Badge tones & appearances` matrix (filled/tint/outline/ghost × 7 colors); `Badge sizes, shapes & icons`; `Dividers` (default, brand, subtle, strong, inset, vertical) with fixed-height row example. |
| 8 | COMPONENTS | `infobars` | InfoBars | `Tone variants` (WinUI 3 severity surfaces, 16px layered filled severity icons, info/success/warning/danger, dismissible, dismiss updates status); `Wrapping messages` (long message grows surface); `Persistent status` (non-dismissible success/info). |
| 9 | COMPONENTS | `collections` | Tabs & collections | `Tabs` (Preview/Details/Activity, runtime local state, lazy panel build/release, bindings inside panels); `Keyed collection` (ReconcileChildren badges, bound count, Add item dialog flow, Reset restoration). |
| 10 | COMPONENTS | `catalog` | Component catalog | Direct public `Kit.*` constructors for every exported component family: `Actions, inputs & status` (buttons, text, badge, tag, icon, avatar, presence, rating, persona, search/number/text/textarea, checkbox/radio/switch/toggle, slider, progress, spinner, divider, field, surface, card, row/column, infobar, tabs, list); `Pickers & calendars` (dropdown, combobox, calendar, date/time/color pickers, tag/people pickers); `Data, navigation & skeletons` (list, tree, grid, breadcrumb, command bar, menu bar, expander, accordion, pagination, navigation view, skeleton variants); `Menus, overlays & engine wrappers` (context menu, menu, popover, flyout, teaching tip, coachmark, notifications/toast, drawers, dialog, tooltip, file list, terminal, 3D and media); `Comfortable & compact density` (explicit comfortable and compact kits side by side). Engine wrappers are included, not excluded; utility/non-visual `Kit` methods are not components. |
| 11 | COMPONENTS | `overlays` | Dialogs & tooltips | `ContentDialog` (bound open state + live selector state text, Open dialog button, create/cancel behavior, opened dialog uses the WinUI 3 content layer + equal-width Create/Cancel command space); `Tooltips` (anchored default, 400ms delayed, inverted). |
| 12 | PATTERNS | `form` | Form pattern | 2:1 desktop pattern (stacked on narrower widths): `Profile form` (bound name/email/endpoint/release notes, welcome Checkbox, density Radio group, notifications/small Switch, quota Slider, Save/Discard/Reset actions); `Live preview` (selector title, visibility bound to welcome, Continue/Later/What's new tooltip); `Form state` (bound status, quota, density, preview state). |
| 13 | PATTERNS | `status` | Sync & status | 2:1 desktop pattern: `Sync & storage` (shared quota slider + progress bar, ticking spinners, bound badges); `Update channel` (timer-bound progress bar and percentage); `Workspace notice` (dismissible InfoBar reporting into shared status). |
| 14 | SHOWCASES | `data` | Data & trees | Interactive `DataGrid` (40 virtualized rows, client sort/filter, cell editing, column resize/reorder, horizontal scroll, selection, keyboard/focus, action buttons) and `TreeView` (expand/collapse, lazy-loaded children, disabled row, selection, focus, keyboard recycling, controller actions). |
| 15 | SHOWCASES | `navigation` | Navigation & commands | Adaptive collapsible `NavigationView` with content; `CommandBar`, `MenuBar` (mnemonic opening), generic `Menu` with submenu; `Breadcrumb` width/overflow toggle; `Pagination` page/size callbacks; controlled `Expander` and single-expand `Accordion`. |
| 16 | SHOWCASES | `pickers` | Pickers & inputs | Interactive `Dropdown`, `Combobox`, `SearchBox`, bounded `NumberBox`, `Rating`; `Calendar` month navigation, `DatePicker`, `TimePicker`; `ColorPicker` presets/recent/alpha/typed preview; overflow `TagPicker` and RTL `PeoplePicker` with add/clear actions and suggestion lists. |
| 17 | SHOWCASES | `feedback` | Overlays & feedback | Open/dismiss `Drawer`, `OverlayDrawer`, `Popover`, `Flyout`, `TeachingTip`, `Coachmark` and timed `Toast` with action; shimmering `Skeleton` variants with pause/resume and reduced-motion note; ambient+key elevation surfaces; motion token hover/press/tab transitions; custom `ListView` rows with variable heights and scroll/select actions; badges, tags, avatars, presence and persona identity tokens. |
| 18 | SHOWCASES | `engine` | Engine wrappers | `ContextMenu` open/activate/dismiss; `Term` with explicit colors, scrollback and interactive writes; `View3D` probe; `MediaView` graceful unavailable-backend state with backend check; tree-mode `FileListView` with select/activate/toggle/context-menu callbacks. |

## 3. State and runtime integration

- **AppStore slice**: one scope-app slice (`gallery.state`) holds profile
  fields, preferences, quota, status cache + status descriptor (`status_msg`,
  `status_arg1`, `status_arg2`, `status_num`), dialog fields, palette, active
  tab, section index, step/update progress and 32 keyed tag slots. The owned
  config service uses `config.DefaultSliceID` and the owned i18n service uses
  `i18n.DefaultSliceID`; all three slice IDs are distinct.
- **Config layers**: startup creates a typed `config.Config` with fields
  `ui.locale` (`en`/`zh-Hans`, default `en`), `ui.section` (known id, default
  `overview`) and `ui.items` (1..32, default 6) with env prefix
  `WENYI_GALLERY_`. Precedence is defaults < `--config` JSON file < environment
  < explicit CLI overrides (`--locale`, `--section`, `--tab`). Startup reads
  locale, section and initial item count from the resolved native slice;
  invalid startup config exits with code 2 and leaves no slice behind;
  `Config.Reload` is transactional and rolls back on invalid input.
- **Native property bindings**: runtime `BindSlice` / `BindSelector` keep
  `statusText`, `workspaceStatus`, `workspaceQuotaPct`, `workspaceQuotaBar`,
  `quotaSlider`, `quotaPctText`, `previewTitle`, `syncProgress`,
  `updateProgress`, `updatePctText`, `stepProgress`, `stepPctText`,
  `tagCountText`, `dialog`, `dialogInput`, `dialogPin`, `dialogNotify`,
  `dialogStateText`, tab panel values and form fields in sync inside native
  commits. No gallery source performs direct per-property element writes
  (enforced by `TestGallerySourceAvoidsPerPropertyWrites`).
- **Selectors**: preview title, quota percent, quota progress, step percent,
  update percent, density booleans, tag count text, dialog open/closed text,
  welcome visible/hidden text, density text and the localized status text.
  Localized selectors depend on both the gallery slice keys and the i18n
  service's native locale key, so dynamic preview/status/state strings update
  inside the `SetLocale` commit without a Go callback or frame polling.
- **Locale switch**: the app-bar `中 / EN` button calls
  `i18n.Service.SetLocale` in one native transaction. The owned native locale
  subscription stages a single deferred rebuild (`pendingLocale`) consumed by
  the next advance; the rebuild preserves section, tab and gallery store
  state while refreshing every static string, tooltip, dialog and nav label.
  Borrowed defaults (default dialog name and initial keyed tags) are
  re-localized in one deferred transaction; user-entered names/quota/profile
  values are preserved. Locale changes do not run per frame.
- **Keyed reconciliation**: the keyed collection uses runtime Badge children
  through `ReconcileChildren`; creating an item reconciles one batch and keeps
  the identities of keys 1–6; Reset removes the extra key in one batch.
- **Runtime Tabs**: tab panels are built lazily and released on switch. The
  gallery's `tabPanel` wrapper scopes panel bindings/instances so binding
  counts stay exact after switching and after palette rebuilds.
- **Page timer**: an owner-thread task re-posts every 350ms and advances the
  bound Update channel value (0.45 → 0.50 → 0.55 …) while the page is active.
- **Frame tickers**: `advance(dt)` calls one coarse `rc.Tick` per registered
  ticker instance — every Spinner and every indeterminate ProgressBar (the
  runtime ProgressBar ticker translates its paint-only brand segment). One
  frame performs no per-property Go writes; determinate progress updates still
  arrive through native bindings inside store commits.
- **Dialog overlay**: one ContentDialog is parented to the shell root so its
  scrim covers the full window. `--dialog` opens it at startup.
- **Explicit palettes, no theme**: two explicit Kits (`fluent` primary and
  `fluent-alt` alternate) own light/dark palettes. The palette action toggles
  `keyDark` and rebuilds the view on the next frame against the alternate
  runtime definitions; it never mutates a global palette or Theme. Gallery
  ScrollAreas use the active Kit's explicit Fluent scrollbar tokens (track,
  thumb, hover/pressed, thickness/radius) and rebuild with the palette.
- **Runtime definition audit**: all 23 definitions registered by
  `InstallRuntime` (text, button, iconbutton, textbox, textarea, checkbox,
  radio, switch, toggle, slider, progressbar, spinner, badge, divider, card,
  surface, row, column, field, infobar, tabs, dialog, tooltip) are
  instantiated across the gallery; `gallery.usedComponents` records them for
  `TestGallerySectionNavigationRenderingAndRuntimeAudit`.

## 4. CLI flags and captures

```text
--config file.json     Optional flat JSON config keyed by ui.locale/ui.section/ui.items
--locale en|zh-Hans    UI locale (overrides config; default from config, else en)
--section <id|index>   Initial section (overrides --tab and config); see section catalog
--tab 0|1|2            Legacy alias: 0 Overview, 1 Form pattern, 2 Sync & status
                       (explicit --tab, including --tab 0, overrides config)
--palette light|dark   Initial explicit palette
--headless             Render without a visible window
--renderer auto|software|gpu
--gpu-driver d3d12|vulkan   Windows visible GPU default is D3D12
--width N --height N --scale F
                       Logical size and content scale; visible HighDPI windows
                       use the monitor display scale for physical pixels
--frames N             Headless frames to render
--seconds N            Visible run auto-exit
--capture file.bmp     Headless capture path
--tree file.json       Headless tree/geometry dump
--dialog               Open the ContentDialog at startup
```

Environment variables use the `WENYI_GALLERY_` prefix:
`WENYI_GALLERY_UI_LOCALE`, `WENYI_GALLERY_UI_SECTION`,
`WENYI_GALLERY_UI_ITEMS`. Config layers are validated even when a higher layer
overrides them; parse/validation errors and invalid config files print a
message and exit with status 2.

Headless captures for every section in both palettes and locales (software
renderer, deterministic 1/60s spinner ticks, 6 frames):

```powershell
$env:CGO_ENABLED = "0"
$env:WENYI_LIBRARY = "D:\code\wenyi\build\shared\libwenyi.dll"
$env:PATH = "D:\code\wenyi\build\shared;" + $env:PATH

go build -o artifacts/fluent-gallery.exe ./examples/fluent-gallery
$sections = "overview","foundations","buttons","inputs","selection","sliders",
  "progress","badges","infobars","collections","catalog","overlays","form","status",
  "data","navigation","pickers","feedback","engine"
foreach ($locale in "en","zh-Hans") {
  foreach ($palette in "light","dark") {
    foreach ($section in $sections) {
      .\artifacts\fluent-gallery.exe --headless --frames 6 --palette $palette `
        --renderer software --locale $locale --section $section `
        --capture "artifacts/gallery-$locale-$palette-$section.bmp" `
        --tree "artifacts/gallery-$locale-$palette-$section.json"
    }
  }
}
.\artifacts\fluent-gallery.exe --headless --frames 6 --palette light `
  --renderer software --locale zh-Hans --section overlays --dialog `
  --capture artifacts/gallery-zh-Hans-light-overlays-dialog.bmp `
  --tree artifacts/gallery-zh-Hans-light-overlays-dialog.json
```

`artifacts/` is ignored; BMP/PNG captures and tree JSON files are local
evidence. The default headless size is 1200×840; use `--width 1024` or
`--width 820` to inspect the two-column and one-column responsive layouts
(the shell hides the brand tag and tightens status width below 1000px so the
language/palette actions are not clipped). The refreshed capture set covers
all 19 sections for `en` and `zh-Hans` in light and dark palettes, plus
light/dark dialog overlays for both locales; Chinese glyphs render through
wenyi's system fallback discovery (`msyh.ttc`) without clipping or overflow.

## 5. Tests

`examples/fluent-gallery/gallery_test.go` runs headless software rendering and
covers:

- `TestGalleryCatalogFlagsAndRuntimeDefinitions` — section catalog integrity,
  legacy `--tab` mapping, `--section` resolution, responsive breakpoints, all
  23 runtime definitions present on both explicit kits.
- `TestGallerySectionNavigationRenderingAndRuntimeAudit` — every section via
  native navigation button activation, page/tile content, layout bounds,
  scrollable overflow, binding counts, dark/light palette tokens and icons,
  and that all 23 runtime definitions were instantiated across the gallery.
- `TestGalleryCatalogCoversAllKitComponentConstructors` and
  `TestGalleryCatalogRendersDensityLayoutAndPalette` — every exported `Kit.*`
  component constructor appears in a gallery page, all catalog components and
  wrappers render with expected debug names, comfortable/compact density
  geometry is asserted, no visible catalog node overflows the content viewport
  horizontally, and the dark-palette rebuild preserves catalog density and
  copy.
- `TestGalleryShowcaseSidebarOverflowAndNewSections` — verifies the navigation
  `ScrollArea` overflows for all 19 sections, scrolls to the final item, and
  every new showcase section renders its localized title with no missing keys.
- `TestGalleryShowcaseDataAndNavigationInteractions` — activates DataGrid
  sort/filter/edit/scroll/clear, TreeView lazy expansion/selection/focus/root
  toggle, NavigationView toggle/selection, MenuBar/Menu open, Breadcrumb width,
  Pagination next, Expander and Accordion toggles and checks shared status.
- `TestGalleryShowcasePickerInteractions` — exercises Dropdown/Combobox
  selection, NumberBox increment/decrement, Rating steps, Calendar navigation,
  TagPicker/PeoplePicker add/clear and suggestion/overflow controls.
- `TestGalleryShowcaseFeedbackAndEngineInteractions` — opens/dismisses
  Popover, Flyout, TeachingTip and Drawer, shows Toast, toggles Skeleton
  shimmer, exercises motion/list/presence actions, verifies dark palette
  rebuild, then probes ContextMenu, Term writes, View3D/MediaView backend
  checks and FileListView select/activate.
- `TestGalleryFormBindingsAndCoarseAudit` — single transaction updating many
  keys with zero Go `SetProps`/rebuild/reconcile/binding calls, native callback
  dispatch, selector/binding projections on Form and Status pages, and zero
  sync operations on idle rendered frames.
- `TestGalleryInteractionsDialogAndKeyedCollection` — slider/checkbox/radio/
  switch/button interactions, status updates, dialog open/body binding,
  confirm/cancel, one-batch keyed reconciliation, identity retention, reset,
  and cross-page dialog-to-collection creation.
- `TestGalleryTabsPaletteSwitchAndProgressInteractions` — lazy Tabs panels and
  binding cleanup, panel selector bindings, item creation while on Activity,
  palette switch to the alternate Kit preserving section/tab/store data and
  backgrounds, dark token rendering, and progress stepping + spinner ticks.
- `TestGalleryIndeterminateProgressAnimatesOnAdvance` — the progress page's
  indeterminate bar moves its brand segment across the track through coarse
  `advance(dt)` ticks (pixel checks before/after and tick stats).
- `TestGalleryStatusPatternTimerAndSpinner` — legacy `--tab 2`, deterministic
  owner-thread page timer updating bound progress/percentage and re-posting.
- `TestGalleryOverlaysTooltipsAndDialogScrim` — anchored tooltip metadata,
  dialog open/close state text and selector, scrim pixel change and restore,
  and `--dialog` startup state.
- `TestGalleryResponsiveGridAndScrollLayout` — 3/2/1-column entry grid
  geometry at 1200/1024/820px, equal widths, 16px gutters, 20px row rhythm,
  scroll viewport rectangle, committed layout scroll delta, fixed shell bars
  and shell-control clipping checks.
- `TestGallerySourceAvoidsPerPropertyWrites` — scans every non-test gallery
  source for direct per-property element writes.

Additional gallery test files cover config and i18n:

- `gallery_config_test.go` — default schema/service/native slice isolation,
  invalid config/CLI exit-code-2 classification and clean failure (no slice
  left behind), file < environment < CLI precedence, explicit `--tab 0`
  handling and `--section` precedence, parsed CLI flags, startup
  locale/section/item-count usage, and `Config.Reload` rollback on invalid
  files leaving config and gallery state untouched.
- `gallery_i18n_test.go` — catalog key/placeholder completeness across `en`
  and `zh-Hans`, source audit rejecting hardcoded visible literals in UI
  helpers and missing literal keys, `copy.go` structural-only audit, plural
  and interpolation formats, language switch transaction + subscription +
  deferred single rebuild preserving store state/section/tab, dynamic
  selector/status/preview/dialog/tooltip updates, no per-frame sync on idle
  frames, all 19 Chinese sections rendered without missing keys or leaked
  English copy, and app-bar tooltip localization.

## 6. Remaining limits

- Hover, pressed and focus visuals are native runtime states rather than
  frozen matrix columns; the documentation shows rest/disabled/checked/mixed/
  invalid/read-only/placeholder states and exercises hover/pressed callbacks
  in the kit tests. Focus events do not distinguish keyboard focus from
  pointer focus in the public API, so the gallery relies on the native focus
  pipeline just like any other wenyi app.
- The gallery approximates Windows 11 Mica/Acrylic with flat WinUI 3 resource
  surfaces (opaque `Background2` page, `Background1` cards with the official
  `CardStrokeColorDefaultSolid` hairline) because the public style API exposes
  no backdrop materials; brand fills remain on the explicit Fluent 2 palette
  tokens rather than the user-configurable Windows system accent.
- Direct-scene indefinite ProgressBar instances stay at the static start phase
  (no tick event); animated indeterminate bars require the runtime layer
  (`rc.Tick(dt)`, used by the gallery's frame tickers).
- Tooltips open on hover/focus and are therefore not visible in static
  captures; the overlay tests verify their runtime props, anchors, WinUI 3
  chrome and max-width. Long native Tooltip text may still not wrap.
- Text typing/keyboard pointer injection is not exposed by the public Go API,
  so form text handlers are exercised through the same callbacks directly.
- The keyed badge row is a single horizontal runtime Row; a very large number
  of created items can exceed the available width. Reset restores the
  configured initial item count (default six); the store admits up to 32.
- Navigation rows use the kit's `AlignStart()` Button option to left-align
  icon+label content inside the full-width row; selection is one integrated
  neutral pill fill plus the leading compound-brand indicator bar instead of
  an outlined Secondary button.
- Config and i18n are Go-side services layered on the public wenyi
  application runtime; they add no core C ABI symbols and are not part of the
  wenyi core contract. See `../../go-wenyi/config/doc.go` and
  `../../go-wenyi/i18n/doc.go` for their documented limits (flat JSON config,
  explicit `Reload`, BCP47-like locale subset, stdlib-only number/date hooks,
  simplified English/Chinese plural rules, owner-thread confinement). The
  gallery's runtime language toggle changes the live i18n service store and
  does not rewrite the config file; `ui.items`/`ui.section`/`ui.locale`
  startup values are read when the gallery is constructed and `Config.Reload`
  updates the config service slice only.
