# Fluent 2 design research and fidelity notes

This document records the official Microsoft Fluent 2 sources used by the
`github.com/dingtongbin/go-wenyi-fluent` component kit, the exact values
adopted, and the places where the public wenyi C ABI prevents a literal 1:1
rendering. The target is **Fluent 2 / Fluent UI React v9**
([`microsoft/fluentui`](https://github.com/microsoft/fluentui)), not the older
Fluent 1 / Fabric styling used by the prior-art C++ kit.

## 1. Upstream sources inspected

- Repository: <https://github.com/microsoft/fluentui>
- Branch and commit: `master` at
  [`ec1e636931db09cf6e2138af77e8f6835ce9bc2e`](https://github.com/microsoft/fluentui/commit/ec1e636931db09cf6e2138af77e8f6835ce9bc2e)
  (repository pushed at 2026-12-18T05:42:34Z; retrieved **2026-12-19**).
- Token package: `@fluentui/tokens@1.0.0-alpha.25`
  (`packages/tokens/package.json`, MIT license, verified at the commit above).
- Resolved theme reference copied into `testdata/fluent_theme_ref.json` from
  `D:\code\wenyi\build\fluent_theme_ref.json` (generated from the resolved
  `webLightTheme` and `webDarkTheme` token maps plus the official
  `typographyStyles` role map).

Raw GitHub URLs for the token sources (commit `ec1e6369...`):

| Topic | Upstream path |
| --- | --- |
| Brand ramp `brandWeb` (#061724 … #0F6CBD … #EBF3FC) | `packages/tokens/src/global/brandColors.ts` |
| Color primitives, greys, alpha | `packages/tokens/src/global/colors.ts` |
| Corner radii 0/2/4/6/8/12/16/24/32/40/circular | `packages/tokens/src/global/borderRadius.ts` |
| Spacing scale 0/2/4/6/8/10/12/16/20/24/32 | `packages/tokens/src/global/spacings.ts` |
| Stroke widths 1/2/3/4px | `packages/tokens/src/global/strokeWidths.ts` |
| Font sizes 10–68px, line heights 14–92px, weights 400–700, Segoe UI stack | `packages/tokens/src/global/fonts.ts` |
| Typography roles (`body1`, `body1Strong`, `caption1`, `subtitle1`, `title1`, …) | `packages/tokens/src/global/typographyStyles.ts` |
| Elevation shadow geometry (`shadow2` … `shadow64`, brand variants) | `packages/tokens/src/utils/shadows.ts` |
| Web light / dark themes | `packages/tokens/src/themes/web/lightTheme.ts`, `packages/tokens/src/themes/web/darkTheme.ts` |
| Alias colors (`lightColor.ts`, `darkColor.ts`) | resolved through `testdata/fluent_theme_ref.json` |

Raw URL prefix used for every file:
`https://raw.githubusercontent.com/microsoft/fluentui/ec1e636931db09cf6e2138af77e8f6835ce9bc2e/<path>`.
All paths above were fetched/verified at that commit on 2026-12-19; the
component style files below were fetched the same day and saved to a temporary
research directory (not vendored).

### Component recipe sources

| Fluent 2 component | Upstream style file (under `packages/react-components/`) |
| --- | --- |
| Button / IconButton geometry, appearances, disabled, focus | `react-button/library/src/components/Button/useButtonStyles.styles.ts` |
| TextBox / Input | `react-input/library/src/components/Input/useInputStyles.styles.ts` |
| TextArea | `react-textarea/library/src/components/Textarea/useTextareaStyles.styles.ts` |
| Checkbox (16px / 20px large indicators, label spacing) | `react-checkbox/library/src/components/Checkbox/useCheckboxStyles.styles.ts` |
| Radio | `react-radio/library/src/components/Radio/useRadioStyles.styles.ts` |
| Switch (40×20 medium, 32×16 small, 18/14px thumbs) | `react-switch/library/src/components/Switch/useSwitchStyles.styles.ts` |
| Slider (20px medium / 16px small thumbs, 4px / 2px rails) | `react-slider/library/src/components/Slider/useSliderStyles.styles.ts` |
| ProgressBar (2px medium / 4px large, color tones) | `react-progress/library/src/components/ProgressBar/useProgressBarStyles.styles.ts` |
| Spinner (16–44px sizes, 2/3/4px rings, brand stroke arcs) | `react-spinner/library/src/components/Spinner/useSpinnerStyles.styles.ts` |
| Badge (sizes 16/20/24/32, filled/ghost/outline/tint) | `react-badge/library/src/components/Badge/useBadgeStyles.styles.ts` |
| Card (8/12/16 padding & 2/4/6 radii, filled/filled-alternative/outline/subtle, shadow4→shadow8 hover) | `react-card/library/src/components/Card/useCardStyles.styles.ts` |
| Dialog surface (max-width 600, 24px padding, radius 8, shadow64, overlay scrim) | `react-dialog/library/src/components/DialogSurface/useDialogSurfaceStyles.styles.ts` |
| Dialog title (`subtitle1`) and content (`body1`) | `react-dialog/library/src/components/DialogTitle/useDialogTitleStyles.styles.ts`, `.../DialogContent/useDialogContentStyles.styles.ts` |
| Tabs (small/medium/large heights, underline indicator, transparent slots) | `react-tabs/library/src/components/Tab/useTabStyles.styles.ts`, `.../TabList/useTabListStyles.styles.ts` |
| Divider (default/brand/subtle/strong, 12px inset) | `react-divider/library/src/components/Divider/useDividerStyles.styles.ts` |
| Field (label + hint/validation typography & spacing) | `react-field/library/src/components/Field/useFieldStyles.styles.ts` |
| Tooltip (max-width 240, 4/11/6/11 padding, radius 4, Caption1, inverted variant) | `react-tooltip/library/src/components/Tooltip/useTooltipStyles.styles.ts` |

`InfoBar` is a Fluent 2 **MessageBar-style** composition built from the
official status tokens (`colorStatusSuccess*`, `colorStatusWarning*`,
`colorStatusDanger*`) and the brand tokens for the informational tone. It is
not a line-for-line port of a single MessageBar style file; this is noted so
the claim stays precise.

## 2. Resolved tokens adopted

All resolved values come from `testdata/fluent_theme_ref.json` and are
generated into `palette.go`; `palette_internal_test.go` compares every Palette
field and every geometry/typography/shadow constant against that JSON.

### Key palette values

| Official token | Light `webLightTheme` | Dark `webDarkTheme` |
| --- | --- | --- |
| `colorBrandBackground` | `#0f6cbd` | `#115ea3` |
| `colorBrandBackgroundHover` | `#115ea3` | `#0f6cbd` |
| `colorBrandBackgroundPressed` | `#0c3b5e` | `#0c3b5e` |
| `colorCompoundBrandBackground` | `#0f6cbd` | `#479ef5` |
| `colorCompoundBrandBackgroundHover` | `#115ea3` | `#62abf5` |
| `colorCompoundBrandBackgroundPressed` | `#0f548c` | `#2886de` |
| `colorCompoundBrandStroke` | `#0f6cbd` | `#479ef5` |
| `colorBrandStroke1` / `colorBrandStroke2Contrast` | `#0f6cbd` / `#b4d6fa` | `#479ef5` / `#0e4775` |
| `colorNeutralBackground1` / `2` / `3` / `6` | `#ffffff` / `#fafafa` / `#f5f5f5` / `#e6e6e6` | `#292929` / `#1f1f1f` / `#141414` / `#333333` |
| `colorNeutralCardBackground` | `#fafafa` | `#333333` |
| `colorNeutralForeground1` / `2` / `3` / `4` / `Disabled` | `#242424` / `#424242` / `#616161` / `#707070` / `#bdbdbd` | `#ffffff` / `#d6d6d6` / `#adadad` / `#999999` / `#5c5c5c` |
| `colorNeutralStrokeAccessible` / `1` / `2` / `3` | `#616161` / `#d1d1d1` / `#e0e0e0` / `#f0f0f0` | `#adadad` / `#666666` / `#525252` / `#3d3d3d` |
| `colorNeutralStrokeDisabled` | `#e0e0e0` | `#424242` |
| `colorStrokeFocus2` | `#000000` | `#ffffff` |
| `colorBackgroundOverlay` | `rgba(0,0,0,0.4)` | `rgba(0,0,0,0.5)` |
| `colorStatusSuccessBackground3` | `#107c10` | `#107c10` |
| `colorStatusWarningBackground3` | `#f7630c` | `#f7630c` |
| `colorStatusDangerBackground3` | `#c50f1f` | `#c50f1f` |
| `colorPaletteRedForeground1` | `#bc2f32` | `#e37d80` |
| `shadow4` | `0 0 2px rgba(0,0,0,.12), 0 2px 4px rgba(0,0,0,.14)` | `0 0 2px rgba(0,0,0,.24), 0 2px 4px rgba(0,0,0,.28)` |
| `shadow64` | `0 0 8px rgba(0,0,0,.12), 0 32px 64px rgba(0,0,0,.14)` | `0 0 8px rgba(0,0,0,.24), 0 32px 64px rgba(0,0,0,.28)` |

`Palette` carries 187 official fields (foreground, background, stroke, status
and shadow colors), including transparent/alpha tokens such as
`colorSubtleBackground` (`transparent` = alpha 0) and RGBA literals rounded
half-up to 8-bit alpha (for example `rgba(...,0.7)` → alpha `179`).

### Geometry, spacing, strokes, radii

Official tokens are exported as Go constants in `tokens.go`: radii
`0, 2, 4, 6, 8, 12, 16, 24, 32, 40` and circular, spacing
`0, 2, 4, 6, 8, 10, 12, 16, 20, 24, 32`, stroke widths `1, 2, 3, 4`, and the
font size / line height ladders. Tested against the reference JSON.

### Typography

All 17 official roles are implemented (`Body1` … `Display`). `wy_text_style`
has no numeric weight field, so weights are mapped to Segoe UI files loaded by
`App.LoadFontFile`:

| Weight token | Segoe UI file | Notes |
| --- | --- | --- |
| 400 Regular | `segoeui.ttf` | body and caption regular roles |
| 600 Semibold | `seguisb.ttf` | buttons, titles, strong captions |
| 700 Bold | `segoeuib.ttf` | stronger roles |
| 500 Medium | — | no dedicated face; falls back to Regular (unused by official roles) |

Missing files fall back to the next lighter loaded face and finally to wenyi's
default font (`Font(0)`), so the kit still works without Segoe UI. The gallery
does not bundle Microsoft font binaries.

## 3. Component implementation summary

| Component | wenyi base | Fluent recipe details |
| --- | --- | --- |
| `Text` | native `Text` | Role font size/line height/weight, Foreground1 default, wrap and align options; vertical-container text uses width:100% so painting wraps |
| `Button`, `IconButton` | native `Button` | Heights 24/32/40, min widths 64/96/96, paddings 3/8, 5/12, 8/16, radius 4, 1px border; primary/secondary/subtle/outline/transparent; hover/pressed/focus/disabled state styles; glyph icon prefix |
| `TextBox`, `TextArea` | native `Input`, `TextArea` | TextBox heights 24/32/40, horizontal padding 8/12/18; TextArea min heights 40/52/64, max heights 200/260/320, paddings 4/8, 6/10, 8/14; outline border tokens, invalid `PaletteRedBorder2`, focus bottom 2px brand, disabled tokens |
| `Checkbox`, `Radio` | native `Checkbox`, `Radio` + Canvas overlay | 16px/20px indicators at x=8,y=4; radius 2; check/mixed/radio rings and brand state colors from tokens; label colors Foreground3→Foreground2→Foreground1, disabled ForegroundDisabled |
| `Switch` | native `Toggle` + Canvas overlay | 40×20 track & 18px thumb (32×16 & 14px small), 1px inset, compound brand checked track, hover/pressed/disabled tokens |
| `Slider` | native `Range` + Canvas overlay | 4px rail, 20px thumb with 6px brand core + white ring + 1px stroke for explicit widths (default 240); small 2px rail / 16px thumb / 5px core |
| `ProgressBar` | native `ProgressBar` + absolute fill containers | Track Background6, radius 4, 2/4px thickness, brand/error/warning/success tones, bottom-anchored vertical fill, indeterminate static segment |
| `Spinner` | native `Spinner` + Canvas overlay | Sizes 16–44, 2/3/4px rings, BrandStroke2Contrast track + rotating 235° BrandStroke1 arc driven by tick value events |
| `Badge` | Row + Text composition | Heights 16/20/24/32, pill/rounded/square, filled/tint/outline/ghost × brand/danger/success/warning/severe/important/informative/subtle |
| `Divider` | native `Divider` | 1px NeutralStroke2 / BrandStroke1 / NeutralStroke3 / NeutralStroke1, optional 12px inset wrapper |
| `Card` | Column container | Size padding 8/12/16 and radii 2/4/6; filled bg Background1 shadow4, filled-alternative Background2 shadow4, outline Stroke1, subtle transparent; interactive hover (shadow8) and pressed styles, selected variant, focus border |
| `Surface` | Column container | Background1, radius 8, padding 16, shadow4 defaults |
| `Row`, `Column` | native `Row`, `Column` | Plain flex stacks with spacing/background/border/radius/grow options |
| `Field` | Column composition | Body1Strong label with optional `*`, Caption1 hint, Caption1 `PaletteRedForeground1` error text |
| `InfoBar` | Column composition with absolute stripe/disc/dismiss | Tinted status surface, 1px border, 4px accent stripe, 20px tone disc, Body1Strong title, Body1 message, optional dismiss |
| `Tabs` | native `Button` strip + lazy panel | Underline heights 2/3px, tab heights 28/44/54, insets 6/12, brand underline states, transparent slots, controller and callback |
| `ContentDialog` | native `Modal` + scrim Container | Width 480 (max 600), padding 24, radius 8, shadow64, Subtitle1 title, Body1 message, optional body, right-aligned OK/Cancel, scrim `BackgroundOverlay` synced with open/close events |
| `Tooltip` | native `Tooltip` | Background1/Foreground1 or BackgroundStatic/ForegroundStaticInverted inverted, radius 4, padding 4/11/6/11, Caption1, max-width 240, shadow8 key layer, anchor/delay support |

## 4. Public wenyi core behaviors and documented fidelity gaps

These are observed through the public API and public header/source behavior of
the wenyi shared library (`D:\code\wenyi\build\shared\libwenyi.dll`, built from
`D:\code\wenyi` commit `eb09739`). No private API or core modification is used.

1. **Native choice/range indicator colors are fixed neutral.** The native
   Checkbox, Radio, Toggle and Range nodes paint intrinsic indicators with core
   constants (`#767676`, `#D9D9D9`, `#202020`, `#C9C9C9`). Public style and
   property setters do not recolor those internal nodes. The kit therefore
   places a paint-only `Canvas` child over each indicator/track and draws the
   Fluent visuals there. Hit testing, focus, keyboard activation, pointer
   events and accessibility stay on the native parent control: hit-test
   resolution maps paint-only canvas descendants to the nearest interactive
   component. The `OnSurface(color)` option declares the opaque backdrop
   color used to mask the native intrinsic pixels; it defaults to
   `colorNeutralBackground1`.
2. **Native ProgressBar fill and Spinner dots are fixed neutral.** Spinner
   dots cannot be recolored through public properties, and ProgressBar `Tick`
   does not dispatch an event. ProgressBar accent visuals are absolute child
   containers (an opaque Background6 mask plus brand/toned fill sized with
   percentages) updated from `WY_EVENT_VALUE_CHANGED` (fired by `SetProgress`).
   The Spinner overlay arc redraws on the `WY_EVENT_VALUE_CHANGED` emitted by
   `Spinner.Tick`.
3. **Indeterminate ProgressBar is a deterministic static segment.** It is
   rendered as a 32% horizontal (30% vertical) brand segment on the track
   because the native indeterminate animation emits no event and
   `SetIndeterminate` does not dispatch `WY_EVENT_VALUE_CHANGED`; a Canvas or
   child style cannot be synchronized with tick-only animation through the
   public API. Create the bar with the `Indeterminate()` option; switching an
   existing bar between determinate and indeterminate at runtime is not
   observable and therefore not synchronized.
4. **Native Button label ink is forced at creation.** The core creates Button
   (and IconButton) labels with fixed `#202020` ink regardless of the host text
   style. The kit immediately calls `SetTextStyle` on the created Button to
   propagate the Fluent label color, font and line height to the internal label
   node; hover/pressed/enabled subscriptions update subtle/transparent label
   colors when those events fire.
5. **Button intrinsic defaults.** The core's Button intrinsic style fills a
   browser gray (`#EFEFEF`) when an explicit background has alpha 0, and
   inserts a `#767676` 1px border when all border widths are 0. The kit always
   sets an explicit 1px border (transparent where Fluent has no visible border)
   and uses a 1/255-alpha "clear fill" for transparent appearances. Button
   labels are centered by the core; the kit deliberately exposes no misleading
   start-alignment API.
6. **Per-side border colors and multi-layer effects.** `wy_style` has one
   `border_color` and per-side `border_width` values. TextBox/TextArea outline
   states therefore use a uniform `colorNeutralStroke1` border (the official
   bottom `colorNeutralStrokeAccessible` accent is not separately paintable)
   and focus uses a 2px bottom border (`BorderWidthTRBL(1,1,2,1)`) in
   `colorCompoundBrandStroke` while keeping 1px side borders brand-colored.
   Focus rings for Buttons/Checkbox/Radio/Switch/Cards use a 1px or 2px
   `colorStrokeFocus2` border; the official inset box-shadow double ring
   (notably Primary Button's black outer + white inner ring) cannot be
   expressed as inset shadows. `Style.Shadow` supports one outer shadow layer;
   elevations apply the official key layer, while `ShadowSpec` exposes both
   official ambient and key layers.
7. **Text wrapping requires an explicit style width.** The wenyi text painter
   computes wrap width as zero when `style.width` is `AUTO`, even if layout
   stretched the node. `Kit.Text` therefore applies `width: 100%` inside
   vertical containers (Columns, Cards, Surfaces, root) and keeps intrinsic
   width inside a Row; callers can set `Width(px)` explicitly. InfoBar and
   Dialog texts are direct children of bounded 100%-width containers so their
   wrapped heights grow the surface. The native Tooltip internal label keeps
   its intrinsic width under the 240px max-width; long tooltip copy may not
   wrap — keep tooltips concise.
8. **Segoe UI fonts.** `wy_text_style` has no weight or family field. Weight is
   carried by loading `segoeui.ttf`, `seguisb.ttf` and `segoeuib.ttf` through
   `App.LoadFontFile`; without those files the default font is used and weight
   contrast is lost. No icon font is bundled: `Icon(glyph)` accepts Unicode
   text glyphs rendered with the label font, and glyph availability depends on
   system font fallback.
9. **Native Modal has no built-in scrim or action buttons.** The kit composes
   a scrim Container (`colorBackgroundOverlay`, z-index 38) under the native
   Modal (z-index 40) and toggles the scrim from native opened/closed lifecycle
   events. The scrim fills the dialog's **parent content box**, so dialogs that
   should dim the whole window must be parented to a full-window container
   (the gallery does this). Title/message/body/buttons are composed children of
   the Modal; native Modal provides viewport centering and Escape/cancel
   semantics where supported by the core. The gallery does not claim custom
   focus trapping beyond the native Modal behavior.
10. **Native Badge label ink is fixed dark.** Native Badge's internal label is
    forced to `#202020`, so the Fluent Badge is built from a Row + Text
    composition to allow white-on-brand, tinted and dark-theme labels while
    keeping the exact 16/20/24/32 heights and radii.
11. **Native Divider intrinsic sizing is full-axis.** The core's Divider
    intrinsic style forces width 100% (horizontal) or height 100% (vertical)
    regardless of explicit width/height, and its `Grow` flex behavior cannot
    shrink a horizontal divider placed inline in a Row. The kit exposes no
    fake width option; horizontal dividers span the parent column, and the
    `Inset()` option wraps the line in a 12px padded host. Vertical dividers
    require a bounded-height parent.
12. **Slider overlay width and Spinner size are fixed at creation.** The
    public Canvas draw API exposes no layout-size query. Slider therefore
    computes its overlay geometry from an explicit width (default 240px or the
    `Width` option); a `Grow()` slider without an explicit width keeps the
    native range visuals instead of drawing a misaligned overlay. Calling
    `SetSize` on an existing Spinner resizes the native node but does not
    resize the overlay Canvas (no size event); choose the size at creation
    with `SpinnerSize` or `SizeSmall/Medium/Large`.
13. **Tabs lazily rebuild panels.** The core keeps hidden nodes in layout and
    forces Column/Container display, so inactive tab panels cannot be parked
    with `SetVisible(false)` or `display:none`. `Tabs` destroys the previous
    panel and invokes the selected `TabItem.Content` builder when its tab
    becomes active (and again when re-activated after switching away).
14. **Interactive Card activation uses raw pointer events.** Native pointer
    activation is only generated for Buttons, Checkboxes, Radios, Toggles,
    Lists and Notifications. `Card(..., Interactive(), OnClick(fn))` tracks the
    pressed state and subscribes to the public raw pointer-up event forwarded
    to component subscriptions. Avoid nesting another interactive child inside
    an interactive Card because the public event record does not expose an
    event target for filtering bubbling.
15. **Native Checkbox indeterminate has no change event.** Checkbox supports
    the painting of the mixed dash when created with `Indeterminate()`; later
    programmatic `SetIndeterminate` changes are not observable through a public
    event, so the overlay refreshes on the next checked/hover/focus/enabled
    event.

## 5. Verification

`palette_internal_test.go` verifies every resolved Palette field (light and
dark), the global geometry/token constants, all 17 typography roles, and all
six shadow levels against `testdata/fluent_theme_ref.json`.

The external tests (`kit_test.go`, `registry_test.go`, `components_test.go`)
exercise `wenyi.App` with headless software rendering: kit installation,
duplicate rejection and rollback, per-App isolation, palette isolation and
derived kits, registry value/pointer/nil options and rejections, mixed
composition with a second tiny kit, programmatic callbacks, Canvas overlay
pixel colors in light/dark palettes, slider/progress/spinner updates, tabs
lazy switching, dialog scrim open/close, tooltip styles, headless frame runs
and BMP capture.
