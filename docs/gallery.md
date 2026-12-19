# Fluent 2 Gallery — Information Architecture and Verification

`examples/fluent-gallery` is the interactive and headless showcase for
`github.com/dingtongbin/go-wenyi-fluent`. It is organized as an enterprise
WinUI 3 / Fluent 2 component gallery: one navigation model, consistent page
headers, categorized component and pattern pages, one shared example template,
and a single copy layer for later i18n integration.

## 1. Shell and layout model

| Region | Implementation |
| --- | --- |
| Persistent app bar | 48px Fluent surface with brand mark, `Fluent 2` title, `Go` badge, `Component gallery` tag, live AppStore status text (bound to `keyStatus`), `Reset`, `New item` and the `Dark mode` / `Light mode` palette action. Anchored tooltips explain each action. |
| Left navigation pane | 240px pane with `GET STARTED`, `COMPONENTS` and `PATTERNS` groups (13 sections). Every item is a native runtime Button (`Subtle` unselected, `Secondary` selected) with a leading Fluent icon and a 3px compound-brand selection indicator. The pane is a vertical `ScrollArea` and overflows cleanly at short window heights. |
| Content viewport | A raw `wenyi.ScrollArea` (`gallery.content.scroll`) fills the remaining space. Core scrollbar defaults are left untouched. Its content column uses 32px horizontal padding, 24px top padding, 44px bottom padding and a 20px vertical section rhythm. |
| Page header | Consistent eyebrow (`Caption1Strong`, brand foreground), page title (`Title2`) and one-sentence description (`Body1`, secondary foreground). |
| Responsive grid | Equal-width columns with a 16px gutter computed from the actual shell width. Breakpoints: `< 1000px` → 1 column, `1000–1179px` → 2 columns, `≥ 1180px` → 3 columns. A resize settles for two frames before rebuilding; within a breakpoint flex widths are pixel-exact to avoid percentage-width intrinsic-measurement drift. |
| Copy layer | `copy.go` owns the section catalog, navigation labels, page copy, tile titles/purposes, captions and formatted status helpers. Builders never duplicate UI prose; a future i18n package can replace the lookup layer without touching component code. |

### Shared example template

Every example is built through `tileCard` (`shell.go`):

1. Fluent `Card` (`CardFilled`, `SizeLarge`, 16px padding, 12px gap, `Grow()` so
   cards in one row share a height).
2. Header runtime `Column` with a `Subtitle2` title and a `Body1` purpose
   sentence (secondary ink).
3. A controlled demo `Column` with 10px gap. All demo controls, state matrices
   and captions live inside this area.

The Index/Overview quick-entry tiles are intentionally interactive Cards with
the same title/purpose/category hierarchy plus an `Open section →` caption.

## 2. Section catalog

`sectionCatalog` in `copy.go` is the single ordered source for the sidebar,
page headers, `--section` IDs, legacy `--tab` mapping and tests.

| Index | Group | Section ID | Navigation label | Purpose / example tiles |
| --- | --- | --- | --- | --- |
| 0 | GET STARTED | `overview` | Overview | Purpose page, not a random card wall: 6 interactive quick-entry cards; `Design principles` (tokens not themes, native controls, runtime-owned state); `Live workspace` tile with bound status, bound quota value + progress bar, active palette, runtime definition/kit summary, loaded font faces and navigation actions. |
| 1 | GET STARTED | `foundations` | Foundations | Brand, neutral/surface and status token palettes with live hex values; display/heading and body/caption typography roles; icon library (Segoe Fluent Icons, click status) and loaded icon-font note; radii 2–16px and `Surface` elevation 4/16 samples. |
| 2 | COMPONENTS | `buttons` | Buttons | `Appearances & sizes` matrix (Primary, Secondary, Subtle, Outline, Transparent × Small 24 / Medium 32 / Large 40 with click status); `Icons & icon buttons` (icon+label and icon-only appearances); `Disabled states` for all five appearances. |
| 3 | COMPONENTS | `inputs` | Text inputs | `TextBox sizes` (24/32/40); `TextBox states` (default, placeholder, read-only, disabled); `TextArea sizes` (40/52/64 min heights); `Fields & validation` (required Field with hint, invalid Field with error text and validation disc). |
| 4 | COMPONENTS | `selection` | Selection | `Checkbox` (checked, unchecked, mixed, disabled on/off, sizes); `Radio` (channel group, disabled); `Switches & toggles` (Switch, small Switch, runtime Toggle alias, disabled); `Shared control ramp` (Checkbox/Radio/Switch at 24/32/40). |
| 5 | COMPONENTS | `sliders` | Sliders | `Interactive slider` bound to the AppStore quota with selector-projected percentage; `Sizes` (small/medium/large); `States & steps` (disabled, stepped range 0–4). |
| 6 | COMPONENTS | `progress` | Progress & spinners | `Determinate progress` tone/thickness matrix; `Stepped progress` bound bar + step button; `Indeterminate & vertical` (deterministic segment and vertical bars); `Spinners` 16–44px ladder, inverted spinner on brand and tick caption. |
| 7 | COMPONENTS | `badges` | Badges & dividers | `Badge tones & appearances` matrix (filled/tint/outline/ghost × 7 colors); `Badge sizes, shapes & icons`; `Dividers` (default, brand, subtle, strong, inset, vertical) with fixed-height row example. |
| 8 | COMPONENTS | `infobars` | InfoBars | `Tone variants` (info/success/warning/danger, dismissible, dismiss updates status); `Wrapping messages` (long message grows surface); `Persistent status` (non-dismissible success/info). |
| 9 | COMPONENTS | `collections` | Tabs & collections | `Tabs` (Preview/Details/Activity, runtime local state, lazy panel build/release, bindings inside panels); `Keyed collection` (ReconcileChildren badges, bound count, Add item dialog flow, Reset restoration). |
| 10 | COMPONENTS | `overlays` | Dialogs & tooltips | `ContentDialog` (bound open state + live selector state text, Open dialog button, create/cancel behavior); `Tooltips` (anchored default, 400ms delayed, inverted). |
| 11 | PATTERNS | `form` | Form pattern | 2:1 desktop pattern (stacked on narrower widths): `Profile form` (bound name/email/endpoint/release notes, welcome Checkbox, density Radio group, notifications/small Switch, quota Slider, Save/Discard/Reset actions); `Live preview` (selector title, visibility bound to welcome, Continue/Later/What's new tooltip); `Form state` (bound status, quota, density, preview state). |
| 12 | PATTERNS | `status` | Sync & status | 2:1 desktop pattern: `Sync & storage` (shared quota slider + progress bar, ticking spinners, bound badges); `Update channel` (timer-bound progress bar and percentage); `Workspace notice` (dismissible InfoBar reporting into shared status). |

## 3. State and runtime integration

- **AppStore slice**: one scope-app slice (`gallery.state`) holds profile
  fields, preferences, quota, status, dialog fields, palette, active tab,
  section index, step/update progress and 32 keyed tag slots.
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
  welcome visible/hidden text and density text.
- **Keyed reconciliation**: the keyed collection uses runtime Badge children
  through `ReconcileChildren`; creating an item reconciles one batch and keeps
  the identities of keys 1–6; Reset removes the extra key in one batch.
- **Runtime Tabs**: tab panels are built lazily and released on switch. The
  gallery's `tabPanel` wrapper scopes panel bindings/instances so binding
  counts stay exact after switching and after palette rebuilds.
- **Page timer**: an owner-thread task re-posts every 350ms and advances the
  bound Update channel value (0.45 → 0.50 → 0.55 …) while the page is active.
- **Dialog overlay**: one ContentDialog is parented to the shell root so its
  scrim covers the full window. `--dialog` opens it at startup.
- **Explicit palettes, no theme**: two explicit Kits (`fluent` primary and
  `fluent-alt` alternate) own light/dark palettes. The palette action toggles
  `keyDark` and rebuilds the view on the next frame against the alternate
  runtime definitions; it never mutates a global palette or Theme. Core
  scrollbars remain at unified defaults.
- **Runtime definition audit**: all 23 definitions registered by
  `InstallRuntime` (text, button, iconbutton, textbox, textarea, checkbox,
  radio, switch, toggle, slider, progressbar, spinner, badge, divider, card,
  surface, row, column, field, infobar, tabs, dialog, tooltip) are
  instantiated across the gallery; `gallery.usedComponents` records them for
  `TestGallerySectionNavigationRenderingAndRuntimeAudit`.

## 4. CLI flags and captures

```text
--section <id|index>   Initial section (overrides --tab); see section catalog
--tab 0|1|2            Legacy alias: 0 Overview, 1 Form pattern, 2 Sync & status
--palette light|dark   Initial explicit palette
--headless             Render without a visible window
--renderer auto|software|gpu
--gpu-driver d3d12|vulkan   Windows visible GPU default is D3D12
--width N --height N --scale F
--frames N             Headless frames to render
--seconds N            Visible run auto-exit
--capture file.bmp     Headless capture path
--tree file.json       Headless tree/geometry dump
--dialog               Open the ContentDialog at startup
```

Headless captures for every section in both palettes (software renderer,
deterministic 1/60s spinner ticks, 6 frames):

```powershell
$env:CGO_ENABLED = "0"
$env:WENYI_LIBRARY = "D:\code\wenyi\build\shared\libwenyi.dll"
$env:PATH = "D:\code\wenyi\build\shared;" + $env:PATH

go build -o artifacts/fluent-gallery.exe ./examples/fluent-gallery
$sections = "overview","foundations","buttons","inputs","selection","sliders",
  "progress","badges","infobars","collections","overlays","form","status"
foreach ($palette in "light","dark") {
  foreach ($section in $sections) {
    .\artifacts\fluent-gallery.exe --headless --frames 6 --palette $palette `
      --renderer software --section $section `
      --capture "artifacts/gallery-$palette-$section.bmp" `
      --tree "artifacts/gallery-$palette-$section.json"
  }
}
.\artifacts\fluent-gallery.exe --headless --frames 6 --palette light `
  --renderer software --section overlays --dialog `
  --capture artifacts/gallery-light-overlays-dialog.bmp `
  --tree artifacts/gallery-light-overlays-dialog.json
```

`artifacts/` is ignored; BMP/PNG captures and tree JSON files are local
evidence. The default headless size is 1200×840; use `--width 1024` or
`--width 820` to inspect the two-column and one-column responsive layouts.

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
- `TestGalleryStatusPatternTimerAndSpinner` — legacy `--tab 2`, deterministic
  owner-thread page timer updating bound progress/percentage and re-posting.
- `TestGalleryOverlaysTooltipsAndDialogScrim` — anchored tooltip metadata,
  dialog open/close state text and selector, scrim pixel change and restore,
  and `--dialog` startup state.
- `TestGalleryResponsiveGridAndScrollLayout` — 3/2/1-column entry grid
  geometry at 1200/1024/820px, equal widths, 16px gutters, 20px row rhythm,
  scroll viewport rectangle, committed layout scroll delta, fixed shell bars.
- `TestGallerySourceAvoidsPerPropertyWrites` — scans every non-test gallery
  source for direct per-property element writes.

## 6. Remaining limits

- Hover, pressed and focus visuals are native runtime states rather than
  frozen matrix columns; the documentation shows rest/disabled/checked/mixed/
  invalid/read-only/placeholder states and exercises hover/pressed callbacks
  in the kit tests.
- Tooltips open on hover/focus and are therefore not visible in static
  captures; the overlay tests verify their runtime props and anchors.
- Text typing/keyboard pointer injection is not exposed by the public Go API,
  so form text handlers are exercised through the same callbacks directly.
- The keyed badge row is a single horizontal runtime Row; a very large number
  of created items can exceed the available width. Reset restores the six
  default items; the store admits up to 32.
- Navigation item labels are centered inside full-width Buttons because the
  kit's Button recipe centers icon+label content; selection uses the
  Secondary appearance plus the compound-brand indicator bar.
- `copy.go` centralizes the gallery copy, but the parallel i18n/config
  packages are not available yet, so strings are English-only.
