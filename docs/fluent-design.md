# Fluent 2 design research and fidelity notes

This document records the official Microsoft WinUI 3 / Fluent 2 sources used
by the `github.com/dingtongbin/go-wenyi-fluent` component kit, the explicit
design-system mechanism built on them, the exact values adopted, and the places
where the public wenyi C ABI prevents a literal 1:1 rendering. The visual
target is **Windows 11 WinUI 3 built on Fluent 2** (official
`@fluentui/tokens`, WinUI 3 control geometry, Segoe Fluent Icons and Segoe UI
Variable), not hand-written approximations or the older Fluent 1 / Fabric
styling used by the prior-art C++ kit. There is no `Theme`, theme token,
theme scope, ambient palette/design or theme switching in any layer.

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
| Checkbox (indicator ramp 16/20/24px, 20px WinUI 3 medium, label spacing, icon-font check mark) | `react-checkbox/library/src/components/Checkbox/useCheckboxStyles.styles.ts` + Microsoft Segoe Fluent Icons |
| Radio (indicator ramp 16/20/24px, 0.625 inner dot) | `react-radio/library/src/components/Radio/useRadioStyles.styles.ts` |
| Switch (40×20 medium, 32×16 small, 48×24 large; 18/14/22px thumbs) | `react-switch/library/src/components/Switch/useSwitchStyles.styles.ts` |
| Slider (20px medium / 16px small / 24px large thumbs, 4px / 2px rails) | `react-slider/library/src/components/Slider/useSliderStyles.styles.ts` |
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
| InfoBar (tinted surface, 1px tone border, 20px semantic icon, growing title/message column, 24px dismiss) | WinUI 3 InfoBar + `react-message-bar/library/src/components/MessageBar/useMessageBarStyles.styles.ts` |
| System icon glyphs (Add/Edit/Delete/More/Refresh/Dismiss/Info/Completed/Warning/Error/...) | Microsoft Segoe Fluent Icons glyph table (`learn.microsoft.com/windows/apps/design/iconography/segoe-fluent-icons-font`) |

`InfoBar` is a WinUI 3 InfoBar-style composition built from the official
status tokens (`colorStatusSuccess*`, `colorStatusWarning*`,
`colorStatusDanger*`) and brand tokens for the informational tone. It is not a
line-for-line port of a single upstream style file; this is noted so the claim
stays precise.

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

| Weight token | System font file on Windows 11 | Notes |
| --- | --- | --- |
| 400 Regular | `SegUIVar.ttf` (Segoe UI Variable), fallback `segoeui.ttf` | body, captions, small button labels and text inputs |
| 600 Semibold | `seguisb.ttf` | medium/large buttons, titles, strong roles, selected tabs |
| 700 Bold | `segoeuib.ttf` | stronger roles |
| 500 Medium | — | no dedicated static face; falls back to Regular (unused by official roles) |

Missing files fall back to the next lighter loaded face and finally to wenyi's
default font (`Font(0)`), so the kit still works without Segoe UI. The gallery
does not bundle Microsoft font binaries.

Icons use the Windows system icon fonts, loaded per App during `Install` in
preference order:

| Tier | File | Rendering |
| --- | --- | --- |
| Segoe Fluent Icons (Windows 11) | `SegoeIcons.ttf` | Official PUA code points from the Microsoft Segoe Fluent Icons glyph table |
| Segoe MDL2 Assets (Windows 10) | `segmdl2.ttf` | Same PUA code points for the listed icons |
| Segoe UI Symbol | `seguisym.ttf` | Unicode symbol fallback (`+`, `✎`, `…`, `↻`, `✓`, `✕`, …) |
| None available | — | Deterministic Unicode symbol with the label font; checkbox check/mixed marks fall back to vector drawing |

No icon font binary is bundled. `IconName` constants (`IconAdd`, `IconEdit`,
`IconDelete`, `IconMore`, `IconRefresh`, `IconDismiss`, `IconInfo`,
`IconWarning`, `IconError`, `IconSettings`, `IconSearch`, `IconChevronDown`, …)
and legacy symbols (`"＋"`, `"✎"`, `"⋯"`, `"↻"`, `"◐"`, `"✕"`, `"⌫"`) resolve
through the Kit's explicit `IconSet`; arbitrary literal text still renders with
the label font.

## 3. Design-system mechanism and component implementation

### Explicit Design mechanism (no Theme)

Every component derives from one explicit per-`Kit` value, `Design`:

```go
type Design struct {
    Palette Palette   // official webLightTheme / webDarkTheme values
    Metrics Metrics   // shared WinUI 3 ramps and recipes
    Icons   IconSet   // system icon mapping + deterministic fallbacks
    Fonts   FontSpec  // Segoe UI Variable / Segoe UI / icon font preferences
}
```

- `WinUIDesign(palette)` builds the default explicit design;
  `WithDesign(Design)` sets it on a Kit; `Kit.Design()` returns a deep copy;
  `Kit.WithDesign` / `Kit.WithPalette` return derived Kits. Maps/slices are
  cloned so caller-owned values can never mutate a Kit after construction, and
  two Kits in one App stay isolated.
- `WinUIMetrics()` centralizes the shared control size ramp (24/32/40 with the
  same height, padding, radius, typography role and 16/20/24 icon sizes),
  button/input/textarea/choice/switch/slider/progress/spinner/badge/card/tabs/
  field/infobar/dialog/tooltip/divider metrics, focus ring width (2px) and
  elevation levels.
- `ControlRecipe` + `ControlStates` resolve geometry and
  rest/hover/pressed/disabled/focus/invalid colors from the Design
  (`ButtonRecipe`, `InputRecipe`, `TabRecipe`, `ChoiceRecipe`, `SwitchRecipe`).
  Components no longer hard-code heights, paddings, radii or state colors.
- Typography uses the official Fluent font sizes 10/12/14/16/20/24/28/32/40/68
  and line boxes 14/16/20/22/28/32/36/40/52/92 with Segoe UI Variable / Segoe
  UI so `EmitText` centers the face's ascent+descent box inside each
  fixed-height control. Icon+label rows share the label line box so text and
  icons center on the same optical axis.
- Icons are real glyph nodes with the loaded icon font. Icon+label Buttons and
  Tabs compose a centered icon-font node and label-font node inside the native
  control (compensating the core's fixed 6px internal Button gap in the leading
  padding). `AlignStart()` switches composed icon+label content to a growing
  leading-justified row for navigation/list rows while keeping the same recipe
  padding and centered vertical metrics; IconButtons use the icon-font label
  directly; Badges/InfoBars use
  separate icon and text nodes. Checkbox check/mixed marks use the icon font
  glyph when loaded and fall back to deterministic vector marks otherwise.
- Core scrollbars are not restyled; they remain on wenyi's unified defaults.
- The runtime composition layer (`Kit.InstallRuntime`) registers the same
  Design-driven components through `wenyi.Runtime.Components().RegisterDefinition`
  with props/state/slot schemas, coarse `RuntimeHandlers`, bind-only vs rebuild
  policies, native `Store` property bindings and keyed reconciliation. The
  gallery page runs on a registered route/AppStore slice rather than manual
  imperative state synchronization; the Design value stays explicit per Kit
  (no global Theme or ambient palette). The gallery's navigation shell,
  section catalog, shared example template, instance-owned config/localizer
  (embedded `en`/`zh-Hans` catalogs) and capture workflow are documented in
  [`gallery.md`](gallery.md).

Formula legend for the geometry table below: `Spec` = `SizeSpec` in the active
Design metrics.

### Component implementation summary

| Component | wenyi base | Fluent recipe details |
| --- | --- | --- |
| `Text` | native `Text` | Role font size/line height/weight from `Typography`, Foreground1 default, wrap and align options; vertical-container text uses width:100% so painting wraps |
| `Button`, `IconButton` | native `Button` | Shared `ButtonRecipe`: heights 24/32/40, min widths 64/96/96, paddings 3/8, 5/12, 8/16, radius 4, 1px border, roles Caption1 / Body1Strong / Subtitle2, icon sizes 16/20/24, icon gaps 4/6/6; primary/secondary/subtle/outline/transparent state recipes; icon+label content composes an icon-font glyph and label node inside the native Button and compensates the core 6px internal gap |
| `TextBox`, `TextArea` | native `Input`, `TextArea` | Shared `InputRecipe` and TextArea ramp: TextBox heights 24/32/40 with horizontal padding 8/12/18; TextArea min heights 40/52/64, max heights 200/260/320, padding 4/8, 6/12, 8/14 and roles Caption1/Body1/Body2; outline border, hover, disabled, invalid and 2px bottom brand/invalid focus underline; `Invalid()` reserves right padding and paints a 16px red validation disc with an on-brand exclamation (top-right for TextArea); text line boxes center vertically inside fixed heights |
| `Checkbox`, `Radio` | native `Checkbox`, `Radio` + Canvas overlay | Shared 24/32/40px control rows, 16/20/24px indicators starting 8px from the edge, 8px visual gap; Checkbox radius 2 with a 14px (medium) icon-font check or minus glyph when an icon font loads (vector fallback otherwise); Radio ring + 0.625 scale brand dot; label colors Foreground3→Foreground2→Foreground1, disabled ForegroundDisabled; 2px transparent focus border reserved in layout |
| `Switch` | native `Toggle` + Canvas overlay | Shared 24/32/40px rows; 40×20 medium (18px thumb), 32×16 small (14px thumb), 48×24 large (22px thumb) tracks, 1px inset, 8px label gap; compound brand checked track, hover/pressed/disabled tokens; Canvas mask covers the core 34×18 intrinsic track including offset |
| `Slider` | native `Range` + Canvas overlay | Shared 24/32/40px heights, 2/4/4px rails and 16/20/24px thumbs with 5/6/7px brand cores + white ring + 1px stroke for explicit widths (default 240px from metrics); rail progress ends exactly at the thumb center; 2px focus border ring reserves layout |
| `ProgressBar` | native `ProgressBar` + absolute fill containers | Track Background6, radius 4, 2/4px thickness, brand/error/warning/success tones from the state recipe, bottom-anchored vertical fill, deterministic static indeterminate segment (32% horizontal / 30% vertical) |
| `Spinner` | native `Spinner` + Canvas overlay | Sizes 16–44, 2/3/4px rings from SpinnerMetrics, BrandStroke2Contrast track + rotating 235° BrandStroke1 arc driven by tick value events |
| `Badge` | Row + Row/Text composition | Metrics heights 16/20/24/32, min widths 16/20/24/32, paddings 4/6/6/8, icon sizes 10/12/16/20; pill/rounded/square; filled/tint/outline/ghost × brand/danger/success/warning/severe/important/informative/subtle; icon and label are separate font nodes |
| `Divider` | native `Divider` | 1px NeutralStroke2 / BrandStroke1 / NeutralStroke3 / NeutralStroke1, optional 12px inset wrapper from DividerMetrics |
| `Card` | Column container | Size padding 8/12/16 and radii 2/4/6; filled bg Background1 shadow4, filled-alternative Background2 shadow4, outline Stroke1, subtle transparent; interactive hover shadow8 and pressed styles, selected variant, 2px focus border |
| `Surface` | Column container | Background1, radius 8, padding 16, shadow4 defaults from CardMetrics |
| `Row`, `Column` | native `Row`, `Column` | Plain flex stacks with spacing/background/border/radius/grow options |
| `Field` | Column composition | Body1Strong label with 2px vertical padding, 2px margin-bottom and optional `*`, Caption1 hint, Caption1 `PaletteRedForeground1` error text, 4px control-slot gap |
| `InfoBar` | Column composition with absolute semantic icon + dismiss | WinUI 3 InfoBar / MessageBar recipe: tinted status surface, 1px tone border, 4px radius, 20px semantic Fluent icon (Info/Completed/Warning/Error) in the tone color, Body1Strong title, Body1 message in a direct stretched text column so wrapping grows the surface, 24px subtle dismiss icon button |
| `Tabs` | native `Button` strip + lazy panel | Tab sizes 28/44/54, padding 6/6, 12/10, 16/10, underline heights 2/3/3px, insets 6/12px, regular→semibold selected roles (Caption1→Caption1Strong, Body1→Body1Strong, Body2→Subtitle2), real icon-font tab icons, 2px focus border, brand underline states, controller and callback |
| `ContentDialog` | native `Modal` + scrim Container | Width 480 (max 600), padding 24, radius 8, shadow64, Subtitle1 title, Body1 message, optional body, right-aligned OK/Cancel buttons, scrim `BackgroundOverlay` synced with open/close events |
| `Tooltip` | native `Tooltip` | Background1/Foreground1 or BackgroundStatic/ForegroundStaticInverted inverted, radius 4, padding 4/11/6/11, Caption1, max-width 240, shadow8 key layer, anchor/delay support |

## 4. Public wenyi core behaviors and documented fidelity gaps

These are observed through the public API and public header/source behavior of
the wenyi shared library (`D:\code\wenyi\build\shared\libwenyi.dll`, built from
`D:\code\wenyi` commit `eb09739`). No private API or core modification is used.

1. **Native choice/range indicator colors and sizes are fixed neutral.** The
   native Checkbox, Radio, Toggle and Range nodes paint intrinsic indicators
   with core constants (`#767676`, `#D9D9D9`, `#202020`, `#C9C9C9`) and fixed
   intrinsic sizes (16px choice indicator, 34×18 switch track, 14px range
   thumb). Public style and property setters do not recolor or resize those
   internal nodes. The kit therefore places a paint-only `Canvas` child over
   each indicator/track and draws the WinUI 3 visuals there (16/20/24 choice
   indicators in 24/32/40 rows, 32×16/40×20/48×24 switch tracks). The Canvas
   mask is sized and offset to cover the larger intrinsic track at small size,
   and the host's internal flex gap is compensated so the visible indicator
   determines the optical label spacing. Hit testing, focus, keyboard
   activation, pointer events and accessibility stay on the native parent
   control: hit-test resolution maps paint-only canvas descendants to the
   nearest interactive component. The `OnSurface(color)` option declares the
   opaque backdrop color used to mask the native intrinsic pixels; it defaults
   to `colorNeutralBackground1`. Checkbox check and mixed marks use the loaded
   icon font's real glyphs (a centered Text layer above the Canvas) with
   deterministic vector drawing when no icon font is loaded.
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
   node; hover/pressed/enabled subscriptions update subtle/transparent/disabled
   label and icon colors when events fire.
5. **Button intrinsic defaults and icon+label composition.** The core's Button
   intrinsic style fills a browser gray (`#EFEFEF`) when an explicit background
   has alpha 0, inserts a `#767676` 1px border when all border widths are 0, and
   injects a 6px flex gap between the internal (empty) label slot and added
   children. The kit always sets an explicit 1px border (transparent where
   Fluent has no visible border) and uses a 1/255-alpha "clear fill" for
   transparent appearances. For icon+label Buttons and Tabs, the native label
   is left empty and a centered content row (icon-font glyph + label-font text)
   is added as a child; the leading padding is reduced by that 6px core gap so
   the visual icon+label group stays exactly centered inside the button box.
   Icon-only buttons and tabs put the icon glyph directly into the native label
   slot using the icon font handle.
6. **Per-side border colors and multi-layer effects.** `wy_style` has one
   `border_color` and per-side `border_width` values. TextBox/TextArea outline
   states therefore use a uniform `colorNeutralStroke1` border (the official
   bottom `colorNeutralStrokeAccessible` hover/pressed accent is not separately
   paintable; hover uses the hover stroke token) and focus uses a 2px bottom
   border (`BorderWidthTRBL(1,1,2,1)`) in `colorCompoundBrandStroke` while
   keeping 1px side borders brand-colored. The `Invalid()` validation disc is a
   paint-only Canvas overlay, while the focus underline stays on the native
   Input. Focus rings for Buttons/Checkbox/Radio/Switch/Cards remain a 1px or
   2px `colorStrokeFocus2` inset border; the official outer/inset box-shadow
   double ring (notably Primary Button's black outer + white inner ring) still
   cannot be expressed as a single `wy_style` border or inset shadow.
   `Style.Shadow` supports one outer shadow layer; elevations apply the official
   key layer, while `ShadowSpec` exposes both official ambient and key layers.
7. **Text wrapping requires an explicit style width.** The wenyi text painter
   computes wrap width as zero when `style.width` is `AUTO`, even if layout
   stretched the node. `Kit.Text` therefore applies `width: 100%` inside
   vertical containers (Columns, Cards, Surfaces, root) and keeps intrinsic
   width inside a Row; callers can set `Width(px)` explicitly. InfoBar and
   Dialog texts are direct children of bounded 100%-width containers so their
   wrapped heights grow the surface. The native Tooltip internal label keeps
   its intrinsic width under the 240px max-width; long tooltip copy may not
   wrap — keep tooltips concise.
8. **Segoe UI Variable / Segoe UI fonts.** `wy_text_style` has no weight or
   family field. Weight is carried by loading `SegUIVar.ttf` (regular, with
   `segoeui.ttf` fallback), `seguisb.ttf` and `segoeuib.ttf` through
   `App.LoadFontFile`; without those files the default font is used and weight
   contrast is lost. The official line heights are kept so the core's
   ascent/descent-centering emits optically centered single-line labels,
   inputs, tabs and composed icon rows.
9. **Windows system icon fonts.** No icon font is bundled. During `Install`
   the kit loads the first available file from `SegoeIcons.ttf` (Segoe Fluent
   Icons), `segmdl2.ttf` (Segoe MDL2 Assets) and `seguisym.ttf` (Segoe UI
   Symbol) into the App and renders canonical `IconName` mappings, legacy
   symbols and PUA code points with that face. Icon+label Buttons/Tabs,
   IconButtons, Badge and InfoBar icons use separate icon-font text nodes, and
   checkbox marks use the icon font glyph where available. When no icon font is
   available, named icons deterministically use the Unicode fallback symbols
   with the label font and checkbox marks use vector drawing. Arbitrary literal
   text passed to `Icon(...)` keeps using the label font.
10. **Native Modal has no built-in scrim or action buttons.** The kit composes
   a scrim Container (`colorBackgroundOverlay`, z-index 38) under the native
   Modal (z-index 40) and toggles the scrim from native opened/closed lifecycle
   events. The scrim fills the dialog's **parent content box**, so dialogs that
   should dim the whole window must be parented to a full-window container
   (the gallery does this). Title/message/body/buttons are composed children of
   the Modal; native Modal provides viewport centering and Escape/cancel
   semantics where supported by the core. The gallery does not claim custom
   focus trapping beyond the native Modal behavior.
11. **Native Badge label ink is fixed dark.** Native Badge's internal label is
    forced to `#202020`, so the Fluent Badge is built from a Row + Text
    composition to allow white-on-brand, tinted and dark-theme labels while
    keeping the exact 16/20/24/32 heights and radii.
12. **Native Divider intrinsic sizing is full-axis.** The core's Divider
    intrinsic style forces width 100% (horizontal) or height 100% (vertical)
    regardless of explicit width/height, and its `Grow` flex behavior cannot
    shrink a horizontal divider placed inline in a Row. The kit exposes no
    fake width option; horizontal dividers span the parent column, and the
    `Inset()` option wraps the line in a 12px padded host. Vertical dividers
    require a bounded-height parent.
13. **Slider overlay width and Spinner size are fixed at creation.** The
    public Canvas draw API exposes no layout-size query. Slider therefore
    computes its overlay geometry from an explicit width (default 240px or the
    `Width` option); a `Grow()` slider without an explicit width keeps the
    native range visuals instead of drawing a misaligned overlay. Calling
    `SetSize` on an existing Spinner resizes the native node but does not
    resize the overlay Canvas (no size event); choose the size at creation
    with `SpinnerSize` or `SizeSmall/Medium/Large`.
14. **Tabs lazily rebuild panels.** The core keeps hidden nodes in layout and
    forces Column/Container display, so inactive tab panels cannot be parked
    with `SetVisible(false)` or `display:none`. `Tabs` destroys the previous
    panel and invokes the selected `TabItem.Content` builder when its tab
    becomes active (and again when re-activated after switching away).
15. **Interactive Card activation uses raw pointer events.** Native pointer
    activation is only generated for Buttons, Checkboxes, Radios, Toggles,
    Lists and Notifications. `Card(..., Interactive(), OnClick(fn))` tracks the
    pressed state and subscribes to the public raw pointer-up event forwarded
    to component subscriptions. Avoid nesting another interactive child inside
    an interactive Card because the public event record does not expose an
    event target for filtering bubbling.
16. **Native Checkbox indeterminate has no change event.** Checkbox supports
    the painting of the mixed dash when created with `Indeterminate()`; later
    programmatic `SetIndeterminate` changes are not observable through a public
    event, so the overlay refreshes on the next checked/hover/focus/enabled
    event.
17. **InfoBar uses a stretched text column.** Because the core measures a
    wrapping Text child inside a flex Row at max-content width, the WinUI 3
    InfoBar keeps its title/message Text nodes as direct children of the
    stretched root column (with left/right padding reserving the icon and
    dismiss slots) and places the semantic 20px icon and 24px dismiss
    IconButton as absolute overlays. Wrapped messages therefore grow the
    surface height correctly; there is no filled accent stripe or icon disc.

## 5. Verification

`palette_internal_test.go` verifies every resolved Palette field (light and
dark), the global geometry/token constants, all 17 typography roles, and all
six shadow levels against `testdata/fluent_theme_ref.json`.
`design_internal_test.go` verifies the shared 24/32/40 control ramp, WinUI 3
choice/switch/progress/card/tabs metrics, official icon map completeness,
alias/legacy/PUA resolution, deterministic symbol fallbacks, Design
normalization/isolation and recipe state colors from both palettes.

The external tests (`kit_test.go`, `registry_test.go`, `components_test.go`,
`design_test.go`, `inputs_validation_test.go`, `runtime_test.go`) and the
gallery integration tests (`examples/fluent-gallery/gallery_test.go`) exercise
`wenyi.App` with headless software rendering: kit installation, recorded Segoe
UI Variable / Segoe UI and icon-font variants, missing-font fallback, duplicate
rejection and rollback, per-App isolation, palette/design isolation and
derived kits, registry value/pointer/nil options and rejections, mixed
composition with a second tiny kit, icon+label Button group centering and
disabled ink, Input/TextArea text centering and 2px focus underlines, invalid
TextBox/TextArea validation discs, Tabs icon/label/underline centering and
selected ink, shared medium-row height/center equality, Canvas overlay pixel
colors in light/dark palettes, slider/progress/spinner updates, tabs lazy
switching, dialog scrim open/close, tooltip styles, InfoBar wrapping/semantic
icon, card/badge/field rendering, headless frame runs and BMP capture.

The runtime layer tests additionally verify deterministic definition
registration/isolation, batch `SetProps` rebuilds vs bind-only props, native
slice/selector property bindings updating controls inside writes with zero Go
`SetProps`/rebuild/rebind calls for state-driven updates, coarse handler
dispatch for toggle/slider events, one-call keyed `ReconcileChildren` identity
retention/removal/duplicate rejection, Tabs local state + effects, Dialog
open-state binding and dialog context provider, Card slots and
cleanup-effect metadata teardown. The gallery tests verify the documentation
architecture and every section's rendered content (`docs/gallery.md`):
navigation shell and responsive grid geometry, store-transaction bindings,
form interactions, dialog create/cancel/reset, keyed tag retention,
cross-page dialog-to-collection creation, lazy tab panel binding cleanup,
palette switching between explicit kits, timer-driven status progress,
tooltip metadata and dialog scrim pixels, the 23-definition runtime audit and
absence of direct per-property element writes in gallery sources. The config
and i18n gallery suites additionally verify typed config precedence/rollback,
native slice isolation, embedded catalog parity/source audits, Chinese
rendering of every section, locale transaction/subscription rebuilds that
preserve gallery state, dynamic selector/status/dialog/tooltip translation
and idle-frame no-sync behavior (`gallery_config_test.go`,
`gallery_i18n_test.go`).

Remaining public-API visual limits are unchanged except for the added
validation disc: multi-layer inset focus rings, per-side input border hover/
pressed color tokens beyond the uniform border, full indeterminate progress
animation (no tick event), and Text tooltip wrapping remain documented gaps in
§4 rather than claimed as fixed.
