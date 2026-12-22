# Fluent 2 design research and fidelity notes

This document records the official Microsoft WinUI 3 / Fluent 2 sources used
by the `github.com/dingtongbin/go-wenyi-fluent/pkg/fluent` component kit, the explicit
design-system mechanism built on them, the exact values adopted, and the places
where the public wenyi C ABI prevents a literal 1:1 rendering. The visual
target is **Windows 11 WinUI 3 built on Fluent 2** (official
`@fluentui/tokens`, official Windows 11 WinUI 3 theme resource colors, WinUI 3
control geometry, Segoe Fluent Icons and Segoe UI Variable), not hand-written
approximations or the older Fluent 1 / Fabric styling used by the prior-art
C++ kit. There is no `Theme`, theme token, theme scope, ambient palette/design
or theme switching in any layer.

## 1. Upstream sources inspected

- Repository: <https://github.com/microsoft/fluentui>
- Branch and commit: `master` at
  [`ec1e636931db09cf6e2138af77e8f6835ce9bc2e`](https://github.com/microsoft/fluentui/commit/ec1e636931db09cf6e2138af77e8f6835ce9bc2e)
  (repository pushed at 2026-12-18T05:42:34Z; retrieved **2026-12-19**).
- Token package: `@fluentui/tokens@1.0.0-alpha.25`
  (`packages/tokens/package.json`, MIT license, verified at the commit above).
- Resolved theme reference copied into `pkg/fluent/testdata/fluent_theme_ref.json` from
  `D:\code\wenyi\build\fluent_theme_ref.json` (generated from the resolved
  `webLightTheme` and `webDarkTheme` token maps plus the official
  `typographyStyles` role map).
- WinUI 3 repository: <https://github.com/microsoft/microsoft-ui-xaml>,
  `main` at commit
  [`1e1fac1ad0e21fcfe76effc7b2cfe8fc3d3738d9`](https://github.com/microsoft/microsoft-ui-xaml/commit/1e1fac1ad0e21fcfe76effc7b2cfe8fc3d3738d9)
  (retrieved **2026-12-19**). Resolved resource literals are copied into
  `pkg/fluent/testdata/winui3_resources_ref.json` from:
  - `controls/dev/CommonStyles/Common_themeresources_any.xaml` — `TextFillColor*`,
    `LayerFillColor*`, `CardBackgroundFillColor*`, `CardStrokeColor*`,
    `SurfaceStrokeColor*`, `DividerStrokeColorDefault`, `SolidBackgroundFillColor*`,
    `ControlFillColor*`, `ControlStrokeColor*`, `ControlStrong*`, `SubtleFillColor*`,
    `FocusStrokeColor*`, `SystemFillColor*` and `SystemFillColor*Background`.
  - `controls/dev/CommonStyles/ContentDialog_themeresources.xaml` — dialog
    background `SolidBackgroundFillColorBase`, content `LayerFillColorAlt`,
    border `SurfaceStrokeColorDefault`, separator `CardStrokeColorDefault`,
    24px padding, 548px max width, 8px overlay radius, 8px button spacing.
  - `controls/dev/CommonStyles/ToolTip_themeresources.xaml` — 320px max width,
    9/6/9/8 padding, 1px `SurfaceStrokeColorFlyout` border, 12px text.
  - `controls/dev/InfoBar/InfoBar_themeresources.xaml` and `InfoBar.xaml` —
    severity backgrounds (`SystemFillColor*Background`), `CardStrokeColorDefault`
    border, 48px min height, `InfoBarIconBackgroundGlyph` `F136` with
    `F13F`/`F13D`/`F13C`/`F13E` inner glyphs and `TextFillColorInverse`.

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
| Alias colors (`lightColor.ts`, `darkColor.ts`) | resolved through `pkg/fluent/testdata/fluent_theme_ref.json` |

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
| Tooltip (Fluent web radius 4, Caption1, inverted variant; WinUI 3 320px max width, 9/6/9/8 padding, `SurfaceStrokeColorFlyout` border) | `react-tooltip/library/src/components/Tooltip/useTooltipStyles.styles.ts` + `controls/dev/CommonStyles/ToolTip_themeresources.xaml` |
| InfoBar (WinUI 3 severity surfaces, 48px min height, 1px `CardStrokeColorDefault` border, 16px layered filled severity icon, growing title/message column, 28px subtle dismiss) | `controls/dev/InfoBar/InfoBar_themeresources.xaml` + `InfoBar.xaml` (compared with `react-message-bar/library/src/components/MessageBar/useMessageBarStyles.styles.ts`) |
| ListView (WinUI 3 ListViewItem default `MinHeight` 40, compact 32, 16/12px content padding, 4px corner radius, subtle hover/selected fills, 2px+1px focus visual) | `controls/dev/CommonStyles/ListViewItem_themeresources.xaml` (compared with the kit's documented 28/32/36px density ramp and public List behavior) |
| System icon glyphs (Add/Edit/Delete/More/Refresh/Dismiss/Info/Completed/Warning/Error/...) | Microsoft Segoe Fluent Icons glyph table (`learn.microsoft.com/windows/apps/design/iconography/segoe-fluent-icons-font`) |

`InfoBar` follows the WinUI 3 InfoBar template resources (severity
`SystemFillColor*Background` fills, `CardStrokeColorDefault` border, `F136` +
`F13F`/`F13E`/`F13C`/`F13D` layered glyphs, `TextFillColorInverse` inner glyph)
with the kit's stretched text column for wrapping; the informational icon uses
the explicit palette brand accent in place of the user-configurable system
accent. It is not a line-for-line port of a single upstream style file; this is
noted so the claim stays precise.

## 2. Resolved tokens adopted

All resolved values come from `pkg/fluent/testdata/fluent_theme_ref.json` and are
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

### Windows 11 WinUI 3 resource colors

`Palette.WinUI()` exposes the resolved Windows 11 WinUI 3 theme resource colors
for surface, chrome, focus and InfoBar severity rendering. It is a pure
function of the explicit `Palette` value (`Dark == false` selects the WinUI
`Light` dictionary, `Dark == true` selects the `Default`/dark dictionary), so
there is no ambient theme, global lookup or extra mutable state. The web palette
tokens remain the source for brand accents, typography roles, radii, shadows,
control state recipes, status labels and Badges; `Palette.WinUI()` supplies the
official WinUI 3 fills/strokes where the Windows 11 look differs from the web
tokens. Every field is verified against
`pkg/fluent/testdata/winui3_resources_ref.json` by `winui_resources_internal_test.go`.

| WinUI 3 resource | Light | Dark (`Default`) | Used by |
| --- | --- | --- | --- |
| `TextFillColorPrimary` / `Secondary` / `Tertiary` | `#E4000000` / `#9E000000` / `#72000000` | `#FFFFFF` / `#C5FFFFFF` / `#87FFFFFF` | Dialog and InfoBar text |
| `CardBackgroundFillColorDefault` / `Secondary` | `#B3FFFFFF` / `#80F6F6F6` | `#0DFFFFFF` / `#08FFFFFF` | Exposed WinUI card fills |
| `CardStrokeColorDefault` / `CardStrokeColorDefaultSolid` | `#0F000000` / `#EBEBEB` | `#19000000` / `#1C1C1C` | InfoBar border; gallery card hairline |
| `SurfaceStrokeColorDefault` / `SurfaceStrokeColorFlyout` | `#66757575` / `#0F000000` | `#66757575` / `#33000000` | ContentDialog border; Tooltip border |
| `LayerFillColorDefault` / `LayerFillColorAlt` | `#80FFFFFF` / `#FFFFFF` | `#4C3A3A3A` / `#0DFFFFFF` | Dialog content layer |
| `SolidBackgroundFillColorBase` / `Secondary` / `Tertiary` | `#F3F3F3` / `#EEEEEE` / `#F9F9F9` | `#202020` / `#1C1C1C` / `#282828` | Dialog body/footer base |
| `ControlFillColorDefault` / `Secondary` / `Tertiary` / `Disabled` | `#B3FFFFFF` / `#80F9F9F9` / `#4DF9F9F9` / `#4DF9F9F9` | `#0FFFFFFF` / `#15FFFFFF` / `#08FFFFFF` / `#0BFFFFFF` | Exposed WinUI control fills |
| `ControlStrokeColorDefault` / `Secondary` / `Strong*` | `#0F000000` / `#29000000` / `#72000000` | `#12FFFFFF` / `#18FFFFFF` / `#8BFFFFFF` | Exposed WinUI control strokes/fills |
| `SubtleFillColorSecondary` / `Tertiary` | `#09000000` / `#06000000` | `#0FFFFFFF` / `#0AFFFFFF` | Exposed WinUI subtle fills |
| `FocusStrokeColorOuter` / `Inner` | `#E4000000` / `#B3FFFFFF` | `#FFFFFF` / `#B3000000` | Reference for WinUI focus visuals (kit rings use `colorStrokeFocus2` / `colorStrokeFocus1`) |
| `SystemFillColorAttentionBackground` | `#80F6F6F6` | `#08FFFFFF` | InfoBar informational surface |
| `SystemFillColorSuccess/Caution/CriticalBackground` | `#DFF6DD` / `#FFF4CE` / `#FDE7E9` | `#393D1B` / `#433519` / `#442726` | InfoBar severity surfaces |
| `SystemFillColorSuccess/Caution/Critical` | `#0F7B0F` / `#9D5D00` / `#C42B1C` | `#6CCB5F` / `#FCE100` / `#FF99A4` | InfoBar severity icon fills |
| `TextFillColorInverse` | `#FFFFFF` | `#E4000000` | InfoBar inner severity glyph |

WinUI 3's `SystemFillColorAttentionBrush` (InfoBar informational icon) and
`AccentFillColorDefaultBrush` resolve to the user-configurable Windows system
accent color, which the public wenyi API does not expose. The kit therefore
uses its explicit palette brand accent (`BrandBackground` in light,
`CompoundBrandBackground` in dark) for informational icons and controls. This
is documented as a remaining fidelity gap in §4.

### High-contrast palette

`HighContrastPalette()` is an explicit Palette value (Name `highContrast`) with
opaque black surfaces, white `Foreground1`/`Foreground2`/`Foreground3` ink and
white `Stroke1`/`StrokeAccessible` borders, a yellow `#FFD700` brand/focus
accent, `ForegroundOnBrand` chosen for contrast on the accent, high-contrast
hover `#1F1F1F`, pressed `#333333` and selected `#005A9E` fills, disabled ink
`#A6A6A6`, bright success `#00FF00` / warning `#FFFF00` / danger `#FF6B6B`
status foregrounds, and bright or deep severity fills selected so the shared
`ForegroundOnBrand` token stays readable on every badge/status fill.
`HighContrastPaletteFromSystem(theme)` maps fixed `wenyi.SystemTheme`
Background/Surface/Text/Accent values into the same palette shape (choosing
contrasting fallback ink/accent for zero fields and deriving `Dark` from the
background luminance). `HighContrastDesign()` returns `WinUIDesign` with the
default high-contrast palette. `Palette.WinUI()` returns opaque high-contrast
WinUI resource chrome (surfaces/borders/severity icons) when
`Palette.IsHighContrast()` is true. These are pure values passed explicitly to
`WithPalette`/`WithDesign`; no system lookup or ambient theme exists.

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
preference order, with an original bundled vector subset as the deterministic
non-font fallback:

| Tier | File / asset | Rendering |
| --- | --- | --- |
| Segoe Fluent Icons (Windows 11) | `SegoeIcons.ttf` | Official PUA code points from the Microsoft Segoe Fluent Icons glyph table |
| Segoe MDL2 Assets (Windows 10) | `segmdl2.ttf` | Same PUA code points for the listed icons |
| Bundled original vector subset (default when no PUA icon font loads, or when `IconSet.UseVectors` is true) | `IconSet.Vectors` (`bundled_icons.go`) | Original Apache-2.0 24×24 polyline/fill geometry rendered on a paint-only Canvas in the resolved color at any size |
| Segoe UI Symbol | `seguisym.ttf` | Unicode symbol fallback when vector geometry is missing/disabled |
| Missing vector / unknown glyph | — | Deterministic Unicode symbol with the label font; checkbox check/mixed marks fall back to vector drawing |

No icon font binary and no third-party icon asset is bundled. The bundled
vector subset (`pkg/fluent/bundled_icons.go`) is original geometry authored for
this repository under Apache-2.0; see `NOTICE`. Apps can override or extend the
provider per Kit through `Design.Icons.Vectors` (canonical normalized name →
`IconVector` paths in a 24×24 view box), set `Design.Icons.UseVectors = true`
to force host-independent vector rendering, or assign a non-nil empty
`Vectors` map to disable bundled vectors and keep deterministic symbol text.
`IconName` constants (`IconAdd`, `IconEdit`, `IconDelete`, `IconMore`,
`IconRefresh`, `IconDismiss`, `IconInfo`, `IconWarning`, `IconError`,
`IconSettings`, `IconSearch`, `IconChevronDown`, …) and legacy symbols
(`"＋"`, `"✎"`, `"⋯"`, `"↻"`, `"◐"`, `"✕"`, `"⌫"`) resolve through the Kit's
explicit `IconSet`; arbitrary literal text still renders with the label font.
`ResolvedIconText`/`ResolvedIconVariant` remain diagnostic helpers reporting
the deterministic text symbol fallback for an icon name.

Font loading resolves an explicit per-Kit chain (no bundled Microsoft font
binaries, no package-global state):

1. **Explicit sources** from `Design.Fonts.RegularSources`/`SemiboldSources`/
   `BoldSources` or `WithFontSource(weight, FontSource{...})`: in-memory
   `Data` bytes are loaded with `App.LoadFontBytes` (no temporary files), or
   `Path` is loaded with `App.LoadFontFile`. `Data` wins when both are set and
   falls back to `Path` if the bytes are invalid. Sources are tried before
   system files.
2. **Configured/system files** from `FontSpec` (`SegUIVar.ttf` →
   `segoeui.ttf`, `seguisb.ttf`, `segoeuib.ttf` by default) searched in
   `WithFontDir` when set, otherwise in the platform font directories below.
   Entries may be file names or absolute paths.
3. **Platform UI fallback** when no explicit `WithFontDir` is set:
   - Windows: no extra fallback (the default `SegUIVar.ttf` / Segoe UI chain).
   - macOS: `/System/Library/Fonts`, `/Library/Fonts`, `~/Library/Fonts`;
     `SFNS.ttf`, `Helvetica.ttc`, `HelveticaNeue.ttc` (plus `SFNSRounded.ttf`
     for regular).
   - Linux/Unix: `/usr/share/fonts/truetype/{dejavu,liberation,noto}`,
     `/usr/share/fonts/truetype`, `/usr/share/fonts`, `/usr/local/share/fonts`,
     `~/.local/share/fonts`, `~/.fonts`; `DejaVuSans.ttf` /
     `LiberationSans-Regular.ttf` / `NotoSans-Regular.ttf` /
     `NotoSansUI-Regular.ttf` / `FreeSans.ttf`, with bold/semibold variants
     (`DejaVuSans-Bold.ttf`, `LiberationSans-Bold.ttf`, `NotoSans-Bold.ttf`,
     `NotoSans-SemiBold.ttf`).
   - Android: `/system/fonts`; `Roboto-Regular.ttf` /
     `RobotoStatic-Regular.ttf` / `DroidSans.ttf`, medium/bold
     `Roboto-Medium.ttf` / `Roboto-Bold.ttf`.
   - HarmonyOS (`ohos`): `/system/fonts`; `HarmonyOS_Sans_SC_Regular.ttf` /
     `HarmonyOS_Sans_Regular.ttf`, medium/bold
     `HarmonyOS_Sans_SC_Medium.ttf` / `HarmonyOS_Sans_SC_Bold.ttf`.
4. **wenyi default font** (`Font(0)`) when every source/file is missing or
   rejected.

Missing weights fall back predictably to the next lighter loaded face (bold →
semibold → regular → wenyi default) via `fontForWeight`, and official Fluent
role line boxes are preserved so missing faces never break layout or text
centering. `Kit.LoadedFontVariants()` reports each loaded face as
`<variant>=<label>` (source `Name`, basename or `bytes`; configured/platform
file name), and `Kit.LoadedIconFont()` reports the loaded PUA/symbol icon font.

## 3. Design-system mechanism and component implementation

### System appearance mapping (value-based, no ambient theme)

`PaletteFromSystem(wenyi.SystemTheme)` and
`DesignFromSystem(wenyi.SystemTheme)` map the explicit OS appearance snapshot
exposed by `go-wenyi` (`PlatformInfo().SystemTheme`) into explicit values:

- High contrast (`SystemFlagHighContrast`) selects
  `HighContrastPaletteFromSystem(theme)`.
- Otherwise `ColorScheme` selects `LightPalette()` or `DarkPalette()`;
  `SystemColorSchemeUnknown` falls back to background luminance when a
  background color is present, else `LightPalette()`.
- A non-zero `theme.Accent` is blended into the brand ramp with deterministic
  sRGB blends (light: 12% darkened hover, 25% darkened pressed, 78% white tint;
  dark: 12% lightened hover, 25% darkened pressed, 25% lightened compound
  accent).
- `Design.Appearance` records the color scheme, flags, accent/system colors and
  explicit `HighContrast`/`ReducedMotion` booleans; `Kit.Appearance()`,
  `Kit.HighContrast()` and `Kit.ReducedMotion()` expose them. The caller owns
  refresh on `wenyi.WindowEventThemeChanged`, derives a new Kit value with
  `WithDesign(DesignFromSystem(info.SystemTheme))` and rebuilds its content;
  there is no global theme state or automatic kit swap.

### Density profiles

`Density` selects an explicit full `Metrics` recipe (`WithDensity(density)` as
a Kit option, `Design.WithDensity`, `Kit.WithDensity`,
`MetricsForDensity`, `CompactMetrics`, `ComfortableMetrics`). Density changes
geometry only; it is a value on the per-Kit `Design`, never a theme or ambient
setting. `ComfortableDensity` is the unchanged default WinUI 3 ramp
(24/32/40 controls, 16/20/24 icons, 28/32/36 ListView rows, 240px default
viewport, 28/44/54 tabs, 16/20/24/32 badges, 480px dialog width, 48px InfoBar
minimum, 8/12/16 card padding). `CompactDensity` is intended for high-frequency
desktop professional tools (IDEs, terminals, file managers, monitoring
consoles) while keeping 24px minimum interactive heights:

| Token group | Comfortable | Compact |
| --- | --- | --- |
| Button/Input/Choice/Switch/Slider heights | 24/32/40 | 24/28/32 |
| Button min widths | 64/96/96 | 48/64/80 |
| Button horizontal paddings | 8/12/16 | 6/8/10 |
| Icon sizes (standalone/control) | 16/20/24 | 14/16/20 |
| Input min width | 160 | 140 |
| TextArea min heights / max heights | 40/52/64, 200/260/320 | 32/40/48, 160/220/280 |
| Choice indicators | 16/20/24 | 16/18/20 |
| Switch tracks | 32×16 / 40×20 / 48×24 | 32×16 / 36×18 / 40×20 |
| Slider thumb/rail | 16/2, 20/4, 24/4 | 16/2, 18/3, 20/4 |
| ListView rows / default viewport | 28/32/36 / 240 | 24/28/32 / 200 |
| Tabs heights | 28/44/54 | 24/36/44 |
| Badge heights | 16/20/24/32 | 16/20/24/28 |
| Card padding | 8/12/16 | 6/8/12 |
| InfoBar min height / dismiss | 48 / 28 | 40 / 24 |
| Dialog default/max width / padding | 480/548 / 24 | 420/480 / 16 |
| Tooltip padding (T/R/B/L) | 6/9/8/9 | 4/8/6/8 |
| Divider inset | 12 | 8 |
| Scrollbar thickness / radius | 12 / 6 | 10 / 5 |
| Focus ring width | 2 | 2 |

`density_test.go` verifies default metrics stay unchanged, compact metrics are
internally consistent across every existing control recipe, derived
Designs/Kits stay isolated, and headless captures/geometry cover buttons,
inputs, selection controls, tabs, list rows, badges, cards and dialogs in both
profiles.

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
  standalone Icon size ramp (16/20/24), button/input/textarea/choice/switch/slider/progress/spinner/badge/card/tabs/
  field/infobar/dialog/tooltip/divider/listview metrics, focus ring width (2px)
  and elevation levels. The ListView ramp resolves fixed 28/32/36px rows for
  small/medium/large with a 240px default viewport height; 32px is centered on
  WinUI 3's compact `ListViewItemMinHeight` (the WinUI 3 default is 40px) and
  is documented as a kit density recipe rather than an official default.
- Focus visuals compose the Windows 11 WinUI 3 double ring (2px outer
  `colorStrokeFocus2` over a 1px inner `colorStrokeFocus1`) with two nested
  paint-only absolute containers attached to each control. The overlay is
  hidden until the native `OnFocusChange` event fires, resizes itself from the
  control's current layout (refreshed on hover/press release while focused),
  and draws the ring inside the control's border box without changing the
  control's resting border width, layout or label position. Buttons, IconButtons,
  Tabs, interactive Cards, Checkbox, Radio, Switch and Slider use this overlay;
  the native focus state keeps its resting border geometry as a 1px fallback.
- WinUI 3 resource chrome: InfoBar, ContentDialog, Tooltip and the gallery's
  flat example cards use `Palette.WinUI()` values (see §2) for their surfaces,
  borders, severity fills and segmented command space.
- `ControlRecipe` + `ControlStates` resolve geometry and
  rest/hover/pressed/disabled/focus/invalid colors from the Design
  (`ButtonRecipe`, `InputRecipe`, `TabRecipe`, `ChoiceRecipe`, `SwitchRecipe`,
  `ListViewRecipe`). Components no longer hard-code heights, paddings, radii or
  state colors.
- Typography uses the official Fluent font sizes 10/12/14/16/20/24/28/32/40/68
  and line boxes 14/16/20/22/28/32/36/40/52/92 with Segoe UI Variable / Segoe
  UI so `EmitText` centers the face's ascent+descent box inside each
  fixed-height control. Icon+label rows share the label line box so text and
  icons center on the same optical axis.
- Icons are real glyph nodes with the loaded icon font. Icon+label Buttons and
  Tabs compose a centered icon-font node and label-font node inside the native
  control using the recipe's leading padding directly (the public core honors
  the explicit style gap, which is zero when unset). `AlignStart()` switches composed icon+label content and plain
  label-only buttons to a growing leading-justified content row for
  navigation/list rows while keeping the same recipe padding and centered
  vertical metrics; the core always centers the native Button label slot, so a
  plain label with `AlignStart()` composes a `.content` row containing a
  `.label` node. IconButtons use the icon-font label
  directly; Badges/InfoBars use
  separate icon and text nodes. Checkbox check/mixed marks use the icon font
  glyph when loaded and fall back to deterministic vector marks otherwise.
- Kit-owned ScrollArea/ScrollBar surfaces and kit-composed scrolling areas use
  the explicit per-Kit Fluent scrollbar recipe: `Palette.ScrollbarColors()`
  maps track `Background3`, thumb `ScrollbarOverlay`, hover
  `StrokeAccessibleHover` and pressed `StrokeAccessiblePressed`;
  `Design.Metrics.Scrollbar` carries comfortable 12px/6px and compact
  10px/5px thickness/radius. Raw wenyi scroll elements can opt in with
  `Kit.ApplyScrollbarStyle`. No theme or ambient state is involved.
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
| `Icon` | native `Text` | Standalone icon primitive over the explicit Design `IconSet`: sizes 16/20/24 from `Metrics.Icon` or explicit `IconSize`, semantic color roles resolved from the palette (inherit/primary/secondary/tertiary/disabled/brand/danger/success/warning/on-brand/inverted/link) or explicit `IconColor`, disabled ForegroundDisabled ink + a11y disabled flag, regular/filled glyph variants with regular fallback for names without a distinct filled form, deterministic Unicode fallback when no icon font loads, `IconMirror` horizontal RTL reflection around the icon box without layout change, decorative icons hidden from the accessibility tree by default, and `IconLabel`/`IconDescription` semantic Image-role metadata; registered as scene factory `fluent.icon` |
| `Text` | native `Text` | Role font size/line height/weight from `Typography`, Foreground1 default, wrap and align options; vertical-container text uses width:100% so painting wraps; optional `TextSelectable(bool)` enables native read-only selection/copy mode with framework default Copy/Select All menu (plain Text remains non-selectable) |
| `Button`, `IconButton` | native `Button` | Shared `ButtonRecipe`: heights 24/32/40, min widths 64/96/96, paddings 3/8, 5/12, 8/16, radius 4, 1px border, roles Caption1 / Body1Strong / Subtitle2, icon sizes 16/20/24, icon gaps 4/6/6; primary/secondary/subtle/outline/transparent state recipes; icon+label content composes an icon-font glyph and label node inside the native Button at the recipe leading padding (explicit style gap is authoritative and zero); focus keeps the resting border width and adds the WinUI 3 2px+1px double focus ring overlay |
| `ToggleButton` | native `Button` + composed content | Shared `ButtonRecipe` appearance/size states with checked solid brand fill (darker pressed-brand fill for primary appearance) and tinted-brand indeterminate fill, optional three-state cycling, controller, checked/indeterminate change callbacks, leading icon or loading arc, focus ring, compact density, Button role with Checked flag and ValueNow 1/0.5/0; registered as scene factory `fluent.togglebutton` |
| `MenuButton` | native `Button` + trailing chevron + anchored `ContextMenu` | Shared button recipe/state styles, optional leading icon or loading arc, trailing chevron, ContextMenu-backed items opened by pointer/Enter/Space/Down and dismissed by Escape or item activation, Expanded/Disabled a11y flags, focus ring, compact density; registered as scene factory `fluent.menubutton` |
| `SplitButton` | Row + action `Button` + dropdown `Button` + anchored `ContextMenu` | Action button joined to a square chevron dropdown button with 1px gap and split corner radii, shared appearance/size/height, primary action OnClick, ContextMenu items opened by chevron pointer/Enter/Space/Down and dismissed by Escape/activation, Group/Button a11y names and Expanded/Disabled flags, loading/compact support; registered as scene factory `fluent.splitbutton` |
| `CompoundButton` | native `Button` + stacked Text column | Left-aligned leading icon/loading arc plus primary label and Caption1 secondary line (secondary becomes a11y description), shared button appearance/size states, heights 48/56/64 comfortable and 48/52/56 compact, focus ring, disabled/loading states; registered as scene factory `fluent.compoundbutton` |
| `HyperlinkButton` | native `Button` | Transparent fill/stroke with palette ForegroundLink/Hover/Pressed and ForegroundDisabled colors, optional leading icon/loading arc, content-fit width, focus ring and compact density; registered as scene factory `fluent.hyperlinkbutton` |
| `Dropdown` | native `Button` trigger + scene-root absolute List popup | Trigger shows selected option icon/label or placeholder + trailing chevron with Button role, Expanded/Disabled flags and ValueNow; popup uses the documented public absolute-layout fallback until wenyi exposes a generic overlay primitive, clamped/flipped inside the work area with a height-limited clipped/scrolling list; options support disabled/icon/description/checkmark content with ListItem roles and Selected/Disabled flags; pointer/keyboard/typeahead selection, Escape/Tab/outside-click dismissal, focus restoration, controlled mode, controller, invalid border and compact density; registered as scene factory `fluent.dropdown` |
| `Combobox` | native `Input` + trailing chevron/loading arc + scene-root absolute List popup | Editable Fluent input chrome with underline/validation icon, case-insensitive default or custom filter hook, selection-only vs free-text commit policies, filtered popup rebuilt on edits and clamped/flipped/height-limited like Dropdown, empty "No results" and loading rows with Status role, disabled/invalid/compact states, TextInput role with Expanded flag and List/ListItem option roles, keyboard Enter/Escape/Tab/outside-click handling with focus restoration and controller API; registered as scene factory `fluent.combobox` |
| `Calendar` | Column of native Button day cells | Fixed six-week 42-day grid including adjacent-month days, header prev/next year and month buttons, today/selected/range/disabled rules, weekday/month/date-format localization hooks, List/ListItem day a11y with Selected/Disabled flags, roving-focus keyboard grid (arrows/Home/End/PageUp/PageDown month/year rollover with day clamping), range-mode two-click ordering, controller; registered as scene factory `fluent.calendar` |
| `DatePicker` | native `Input` + trailing calendar icon/clear action + scene-root absolute Calendar popup | Editable formatted date field with live parse/validation, min/max/disabled-date/weekday rules, conditional clear action, error border/icon preserving last valid value, clamped/flipped Calendar popup with Escape/Tab/outside-click dismissal and input focus restoration, TextInput role with Expanded flag, controller; registered as scene factory `fluent.datepicker` |
| `TimePicker` | native `Input` + trailing clock icon/clear action + scene-root absolute multi-column popup | Formatted time-of-day field with 12/24-hour modes, optional seconds, configurable AM/PM labels, minute/second steps, min/max bounds with midnight rollover or clamping, live parse/validation preserving last valid value, clear action, clamped/flipped hour/minute/second/period column popup with scrolled selected rows and List/ListItem/Group a11y roles, Escape/Enter/Tab/outside dismissal, controller; registered as scene factory `fluent.timepicker` |
| `ColorPicker` | native `Input` + leading swatch trigger + trailing chevron + scene-root absolute swatch popup | Hex/RGB/HSV formatting and parsing, explicit alpha option with alpha slider, default/custom preset swatches, recent swatch list with cap and callback, checkerboard swatch previews, invalid border/icon preserving last valid value, arrow-key swatch grid navigation, Enter/Space selection, Escape/Tab/outside-click dismissal and clamped/flipped popup placement; registered as scene factory `fluent.colorpicker` |
| `TagPicker` / `PeoplePicker` | Row field + reconciled token chips + native `Input` + scene-root absolute suggestion popup | Single-line composite token field with removable focusable chips, overflow collapsed into a focusable +N Button that opens a collapsed-token Menu with remove actions, RTL mirrored child/chip/input order and right-aligned input text, popup focusable listbox options synced to active/highlight/a11y, keyboard/wheel/scrollbar navigation and Selected state, `RTL()` support, compact density (optional leading icon or deterministic initials avatar for PeoplePicker), editable query input, duplicate and max-count enforcement, optional custom token creation, case-insensitive default/custom filter, loading/empty Status rows, disabled suggestion skipping, keyboard arrow/Enter/Backspace/Delete/Escape/Tab handling, outside-click dismissal and clamped/flipped popup; PeoplePicker renders avatar chips and suggestion avatars; registered as scene factories `fluent.tagpicker` and `fluent.peoplepicker` |
| `Expander` | Column + native Button header + lazy body | Header 48px (compact 40px) with leading icon/extra content, rotating 180° chevron, Enter/Space/Left/Right activation, focus ring, lazy body rebuild/destroy, disabled/controlled/uncontrolled state, Expanded/Disabled a11y flags; registered as scene factory `fluent.expander` |
| `Accordion` | Column of Expanders | Single or multiple expanded modes, controlled/uncontrolled requests, disabled items, controllers, item a11y; registered as scene factory `fluent.accordion` |
| `Pagination` | Row + native Button page/nav slots + native ContextMenu page-size selector | Page count/current page/sibling count with deterministic ellipsis ranges (first/last always shown), first/previous/next/last nav buttons disabled at boundaries, compact small sizing, disabled state, in-place slot reconciliation preserving focus order, WinUI focus rings and keyboard Tab/Enter/Space activation, selected/disabled/hidden a11y flags and group label, optional page-size ContextMenu selector resetting to page 1, explicit Width trimming first/last and sibling pages, controller API; registered as scene factory `fluent.pagination` |
| `Skeleton` | container + clipped gradient shimmer Canvas | Rectangle/circle/text shapes with palette or explicit base/highlight colors, 12/10px text lines and 32/24px circles comfortable/compact, radius defaults, optional soft-edged moving highlight sweep driven by the native animation clock (`Window.Run`/`App.Frame`/`Animation.Seek`) with `SkeletonControl` active/pause/hide and reduced-motion static fallback, hidden decorative or labeled Status accessibility; `SkeletonText`/`SkeletonListRow`/`SkeletonCard` helpers; registered as scene factory `fluent.skeleton` |
| `Avatar` | container + Image/Text | Deterministic initials (first/last word, CJK two-rune), palette fallback color, cover-cropped App texture image with nil/invalid fallback, 24/32/40 (compact 20/24/32) sizes, circular/square shapes, disabled ink and Image-role accessibility; registered as scene factory `fluent.avatar` |
| `PresenceBadge` | container | Circular presence indicator with Available/Away/Busy/Offline Fluent status colors, separation ring color, 10/12/16 (compact 8/10/12) or explicit sizes and Image-role state labels; registered as scene factory `fluent.presence` |
| `Persona` | Row + Avatar + presence overlay + Text column | Avatar + primary/secondary text row, optional bottom-right presence badge, compact/disabled/RTL variants, Group-role accessibility; registered as scene factory `fluent.persona` |
| `Tag` | container + Icon/Text/remove IconButton | Neutral/brand/danger/success/warning/informative palette families, selected filled variants, 24/28/32 (compact 20/24/28) sizes, optional leading icon, toggle/clickable keyboard+pointer activation, removable accessible close button that emits once without toggling, disabled state, focus ring and Label/Button/Checked/Disabled accessibility semantics; registered as scene factory `fluent.tag` |
| `Rating` | container + layered Icon nodes | Star rating with hover preview, whole/fractional step snapping and half-star clipping, pointer click commit, keyboard Left/Down/Right/Up/Home/End, disabled state, customizable empty/filled icons and colors, compact sizing, focus ring and Slider-role accessibility with live value; registered as scene factory `fluent.rating` |
| `NumberBox` | container + native `Input` + spin `IconButton`s | Fluent input chrome with min/max/step clamping, deterministic precision/format/parse callbacks, optional stacked increment/decrement buttons (disabled at bounds), Up/Down and wheel stepping, invalid/empty editing state with commit restore, disabled/read-only/compact sizing, bottom focus underline spanning the full field, TextInput accessibility name/value plus Increment/Decrement buttons; registered as scene factory `fluent.numberbox` |
| `SearchBox` | native `Input` + input slots | Shared `InputRecipe` with leading `search` icon, conditional trailing clear action (accessible name "Clear search", clears value, emits `OnTextChange("")` and restores focus), Enter submit `OnSearch`, TextInput accessibility role with configurable Search label, disabled/read-only/invalid/compact states; registered as scene factory `fluent.searchbox` |
| `TextBox`, `TextArea` | native `Input`, `TextArea` + focus-stroke overlay | Shared `InputRecipe` and TextArea ramp: TextBox heights 24/32/40 with horizontal padding 8/12/18; TextArea min heights 40/52/64, max heights 200/260/320, padding 4/8, 6/12, 8/14 and roles Caption1/Body1/Body2; a native 1px rounded border ring in rest/hover/pressed/disabled/invalid tokens paints the full continuous outline including the rounded bottom corners, focus applies the brand/invalid focus accent to that ring, and a paint-only bottom `.underline` overlay adds the second focus pixel along the full inner bottom edge (clipped to the inner rounded contour, hidden while unfocused or disabled) so the 2px focus underline joins the accent sides without a corner gap; `Invalid()` reserves right padding and paints a 16px red validation disc with an on-brand exclamation (top-right for TextArea); text line boxes center vertically inside fixed heights; optional leading/trailing icons, conditional clear button and accessible trailing action button reserve padding and stay inside the field without overlapping text or the focus underline, with explicit `RTL()` side swapping and invalid-indicator repositioning |
| `Checkbox`, `Radio` | native `Checkbox`, `Radio` + Canvas overlay | Shared 24/32/40px control rows, 16/20/24px indicators starting 8px from the edge, 8px visual gap; Checkbox radius 2 with a 14px (medium) icon-font check or minus glyph when an icon font loads (vector fallback otherwise); Radio ring + 0.625 scale brand dot; label colors Foreground3→Foreground2→Foreground1, disabled ForegroundDisabled; 2px transparent focus border reserved in layout plus the WinUI 3 double focus ring overlay |
| `Switch` | native `Toggle` + Canvas overlay | Shared 24/32/40px rows; 40×20 medium (18px thumb), 32×16 small (14px thumb), 48×24 large (22px thumb) tracks, 1px inset, 8px label gap; compound brand checked track, hover/pressed/disabled tokens; Canvas mask covers the core 34×18 intrinsic track including offset; WinUI 3 double focus ring overlay |
| `Slider` | native `Range` + Canvas overlay | Shared 24/32/40px heights, 2/4/4px rails and 16/20/24px thumbs with 5/6/7px brand cores + white ring + 1px stroke for explicit widths (default 240px from metrics); rail progress ends exactly at the thumb center; 2px transparent focus border plus WinUI 3 double focus ring overlay |
| `ProgressBar` | native `ProgressBar` + surface bleed, track and fill containers | Opaque `OnSurface` bleed (default Background1) fully covers the native neutral fill at fractional scales, then a rounded Background6 track and brand/error/warning/success fill (radius 4, 2/4px thickness from the state recipe, bottom-anchored vertical fill) paint above it; indeterminate 32% horizontal / 30% vertical segment is advanced by the coarse runtime ticker (`RuntimeComponents.Tick`/`rc.Tick(dt)`) with a paint-only translate over a 1.2s linear cycle (direct scene bars keep the static start phase) |
| `Spinner` | native `Spinner` + Canvas overlay | Sizes 16–44, 2/3/4px rings from SpinnerMetrics, BrandStroke2Contrast track + rotating 235° BrandStroke1 arc driven by tick value events |
| `Badge` | Row + Row/Text composition | Metrics heights 16/20/24/32, min widths 16/20/24/32, paddings 4/6/6/8, icon sizes 10/12/16/20; pill/rounded/square; filled/tint/outline/ghost × brand/danger/success/warning/severe/important/informative/subtle; every appearance reserves the same 1px border slot (transparent stroke for filled/ghost and tint-important, visible token stroke for the other tint/outline colors) so identical labels keep identical outer dimensions across appearance rows; icon and label are separate font nodes |
| `Divider` | native `Divider` | 1px NeutralStroke2 / BrandStroke1 / NeutralStroke3 / NeutralStroke1, optional 12px inset wrapper from DividerMetrics |
| `Card` | Column container | Size padding 8/12/16 and radii 2/4/6; filled bg Background1 shadow4, filled-alternative Background2 shadow4, outline Stroke1, subtle transparent; interactive hover shadow8 and pressed styles, selected variant, WinUI 3 double focus ring overlay (focus keeps the resting border width) |
| `Surface` | Column container | Background1, radius 8, padding 16, shadow4 defaults from CardMetrics |
| `Row`, `Column` | native `Row`, `Column` | Plain flex stacks with spacing/background/border/radius/grow options |
| `Field` | Column composition | Body1Strong label with 2px vertical padding, 2px margin-bottom and optional `*`, Caption1 hint, Caption1 `PaletteRedForeground1` error text, 4px control-slot gap |
| `InfoBar` | Column composition with absolute semantic icon + dismiss; optional responsive horizontal title/message row and action slot | Windows 11 WinUI 3 InfoBar: `Palette.WinUI()` severity surface (`SystemFillColor*Background`, informational `SystemFillColorAttentionBackground`), 1px `CardStrokeColorDefault` border, 4px radius, 48px minimum height, 12/16 padding, 16px layered icon (`F136` filled circle in the severity/palette accent color plus `F13F`/`F13E`/`F13C`/`F13D` inner glyph in `TextFillColorInverse`, falling back to the deterministic outline icon without an icon font), Body1Strong title and Body1 message in `TextFillColorPrimary` inside a stretched text column so wrapping grows the surface, optional `InfoBarHorizontal(true)` responsive inline title/message row when the available width reaches the breakpoint (480 comfortable / 420 compact) with stacked fallback below it, optional `InfoBarAction` custom action slot placed before the dismiss button in focus order (trailing in horizontal mode, below right-aligned in stacked mode), 28px subtle dismiss icon button, explicit Width/Grow auto-width and `InfoBarController` Refresh/SetWidth/SetResponsive |
| `Tabs` | native `Button` strip + lazy panel + optional close buttons + overflow `Button` + anchored generic `Menu` | Tab sizes 28/44/54, padding 6/6, 12/10, 16/10, underline heights 2/3/3px, insets 6/12px, regular→semibold selected roles (Caption1→Caption1Strong, Body1→Body1Strong, Body2→Subtitle2), real icon-font tab icons, WinUI 3 double focus ring overlay, brand underline states, controller and callback; optional per-tab/global closable close buttons (20/16 comfortable/compact) with close requests from close buttons, middle-click and Delete without activating/rebuilding, `OnTabClose`, optional `TabsCloseRemovesTab`, controller `RemoveTab`; responsive overflow collapse of tabs exceeding explicit/available width into an accessible trailing overflow Menu keeping the selected tab visible, `TabsOverflow`/`TabsScrollable`/`TabsOverflowLabel`, controller `SetWidth`/`Refresh`/`OverflowCount`/`VisibleCount`; roving single-Tab-stop Left/Right/Home/End selection/focus, Enter/Space activation and Delete close request |
| `ContentDialog` | native `Modal` + scrim Container | Windows 11 WinUI 3 ContentDialog: width 480 (max 548), `SolidBackgroundFillColorBase` body and command space, `LayerFillColorAlt` content layer separated by a 1px `CardStrokeColorDefault` bottom border, 1px `SurfaceStrokeColorDefault` border, radius 8, shadow64, 24px padding, Subtitle1 title, Body1 message/body in `TextFillColorPrimary`, 24px padded command space with equal-width stretched Primary (left) and Secondary (right) 32px buttons separated by 8px, scrim `BackgroundOverlay` synced with open/close events; Escape/backdrop dismissal enabled; `OnConfirm`/`OnCancel` driven once by native Modal Confirmed/Canceled activation events across footer buttons, Escape, backdrop, Enter, accessibility and programmatic Confirm/Cancel (SetOpen(false) closes without callbacks) |
| `Tooltip` | native `Tooltip` | Background1/Foreground1 or BackgroundStatic/ForegroundStaticInverted inverted, radius 4, WinUI 3 padding 6/9/8/9, Caption1, max-width 320, 1px `SurfaceStrokeColorFlyout` border, shadow8 ambient+key layers, anchor/delay support |
| `ListView` | native `List` (plain rows or DataProvider row templates) | Kit density ramp 28/32/36px fixed row heights (medium 32 centered on WinUI 3 compact `ListViewItemMinHeight` 32; default WinUI 3 is 40), Body1 `Foreground1` row text style from explicit palette/fonts, `Background1` surface, 240px default viewport height, full-width (`width:100%`) or explicit `Width`, `Grow` flex fill, `Padding`/`Background`/`Border`/`Radius` options; `Items`, `ListViewRows`/`ListViewItems` custom row templates (`Text`, `Secondary`, `Icon`, `Leading`/`Trailing` builders, `Disabled`, optional `ListViewRowTemplate`), `SelectItem`, `OnSelect`, `ItemHeight` options and public `AppendItem`/`RemoveItem`/`ClearItems`/`SetItemText`/`Select`/`SelectedIndex`/`ScrollTo` on the returned List; per-row hover/pressed/selected fills use `SubtleBackgroundHover`/`SubtleBackgroundPressed`/`SubtleBackgroundSelected` with 4px radius while the host keeps its surface, and a bordered list switches its host border to `StrokeFocus2` on keyboard/programmatic focus without shifting layout; custom rows preserve native virtualization, selection, disabled-row activation rules and two-line variable heights |
| `Term` | native `Term` (type 27) | Explicit local terminal component: default 80x24 grid at 8x16 cells, 14px font using the Kit's loaded regular font when available (`TermFont` overrides with an explicit handle), host size derived from columns*cellWidth x rows*cellHeight unless `Width`/`Height` are set, options for scrollback limit, auto-fit, reflow, scrollbar visibility, OSC 52 clipboard, selection mode, explicit local background/foreground/cursor/cursor-text/selection/search/link/link-hover/link-hover-background/scrollbar-thumb colors, explicit palette entries 0..255, and coarse output/title/bell/clipboard/resize/link/search callbacks. Colors are component-local options only (zero keeps native defaults); they are not derived from the Kit `Palette` and no theme is added. Parsing, grid, scrollback, selection, search, input encoding, rendering and accessibility stay in native Term; `Kit.Term` returns the public `*wenyi.Element` so all Term action/query helpers are available. Registered as scene factory `fluent.term` |
| `ContextMenu` | native `ContextMenu` (type 28) | Plain popup menu over native placement clamping, pointer/keyboard navigation, dismissal and accessibility. Default local style: 4px padding, `Background1` surface, 1px `Stroke2` border, 4px radius, Body1 `Foreground1` text, 32px rows; `Background`/`Border`/`Radius`/`TextColor`/`ItemHeight` override explicit local values. Rows come from `ContextMenuItem` values through the native data-provider contract (disabled/separator flags, per-item accessibility name/height); activation/dismissal callbacks map native events. Registered as scene factory `fluent.contextmenu` |
| `Menu` | scene-root absolute popup panels of native `Button` rows | Generic Fluent popup menu using the documented public absolute-layout fallback until wenyi exposes a generic overlay primitive (`dingtongbin/wenyi#55`): hidden placeholder root, scene-root absolute root/submenu panels with ZIndex 1000+, viewport clamping/flipping (root flips above a bottom anchor, submenus flip left of the parent item), height-limited clipped scrolling, icons, display accelerators, separators, disabled rows, checkable toggles and radio groups with sibling exclusivity, nested submenu slices opened by Right/Enter or pointer hover/click, typeahead and Up/Down/Home/End/Left/Right/Enter/Space/Escape/Tab keyboard handling, root-panel Left/Right `MenuOnHorizontalNavigate` hook for menu bars, `OpenBelowLast`, outside-click dismissal, focus restoration and Menu/MenuItem roles with Checked/Disabled/Expanded/Focusable flags; `MenuMetrics` sizes 24/32/40 comfortable and 24/28/32 compact; registered as scene factory `fluent.menu` |
| `MenuBar` | Row of native `Button` triggers + anchored generic `Menu` drop-downs | In-window Fluent application menu bar with `&`/`AccessKey` mnemonic parsing, roving horizontal focus (only the active enabled trigger is Tab-focusable; Left/Right wrap skipping disabled items), Enter/Space/click/Down open, Up opens with last enabled item focused, open-menu Left/Right switches between enabled top-level menus (skipped inside submenus), hover switching between open menus and optional `MenuBarOpenOnHover`, Alt+mnemonic opening while focused plus controller `OpenMnemonic` hook, trigger ButtonRecipe subtle states with open Selected background and WinUI focus ring, Menu root + MenuItem trigger roles with Expanded/Disabled/Focusable flags, click-commit after hover switch and click-toggle close, Escape/Tab/outside dismissal and focus restoration, viewport-aware placement after window resizing; use native OS window menus for the system menu bar/OS-global accelerators/platform screen-reader menus; registered as scene factory `fluent.menubar` |
| `CommandBar` | Row of native `Button` actions/separators + overflow `Button` + anchored generic `Menu` | Horizontal Fluent command bar using the shared ButtonRecipe subtle states and compact density: primary icon+label or square icon-only actions, separators, disabled rows, toggle actions with brand checked fill and Button role Checked/ValueNow, menu actions opening anchored generic Menus (nested submenus supported), secondary actions always in overflow, trailing primary collapse into the overflow Menu at an explicit `Width` or controller `SetWidth`/`Refresh` with original-index mapping, overflow button with Expanded flag, roving single-Tab-stop focus and Left/Right traversal skipping disabled/hidden rows (inverted in RTL), Enter/Space activation, Down/Up menu opening, Escape/selection focus restoration, RTL child ordering/packing, explicit Background/Border/Radius options and `CommandBarMetrics` padding/gap/separator geometry; registered as scene factory `fluent.commandbar` |
| `Popover` / `Flyout` | hidden content host + scene-root absolute surface, optional scrim and arrow | Generic anchored Fluent Popover/Flyout using the documented public absolute-layout fallback (`dingtongbin/wenyi#55`): arbitrary content builder, anchor element or point, Top/Bottom/Left/Right preferred placement with opposite-side flipping and viewport work-area clamping, offset, optional arrow following the resolved side, hidden-layout surface measurement, modal scrim with Dialog role and default focus trap, configurable LightDismiss/OutsideClick/CloseOnEscape/TrapFocus/RestoreFocus/AutoFocus policies, outside-click/Escape/programmatic close/dismiss callbacks, focus trap by temporarily disabling outside focus targets with restoration, focus return to the previously focused element or anchor, ZIndex 1000 stacking for nested popovers/Menus, scroll-ancestor EventScrolled repositioning and controller Reposition for window/layout resizes, compact `PopoverMetrics`; registered as scene factories `fluent.popover` and `fluent.flyout` |
| `NotificationManager` / `Toast` | scene-root absolute toast cards anchored to a viewport corner | Fluent toast host using the documented public absolute-layout fallback: severity tones/icon colors, title/message Body1Strong/Body1 text, custom or tone icon, subtle action button, dismiss IconButton, bottom progress bar with geometric width depletion driven by the animatable native progress property (static under reduced motion), native timeout animation with OnAnimationCompleted auto-dismiss and manual controller Tick fallback, FIFO queue/stack bounded by MaxVisible and viewport height (cards stack without overlap from the configured corner and respect bounds, with spacing included in promotion, rendered text metrics and real action minimum widths used for sizing, non-clamped text rendered naturally without clipping, and tall cards height-clamped with a viewport-bounded scrollable body), pause-on-hover timeout/progress pause/resume, deterministic Toast/manager action/dismiss callbacks with reasons, generated/unique ids, polite Status vs assertive Alert live-region roles (default polite, assertive for Warning/Error), compact `ToastMetrics`; registered as scene factories `fluent.notificationmanager` and `fluent.toast` |
| `Drawer` / `OverlayDrawer` | overlay scene-root absolute panel + scrim, or inline in-flow panel | Fluent side drawer: Left/Right placement, Overlay (ZIndex 1000 full-height panel with shadow16 and optional full-viewport scrim, Dialog role) or Inline (in-flow panel aligned start/end, hidden with DisplayNone when closed, Group role) modes, width clamped to MinWidth/MaxWidth and viewport width, header slot (title text, Header builder, Close IconButton), body slot inside a native scrolling ScrollArea filling remaining height, footer slot, configurable Scrim/CloseOnEscape/CloseOnBackdrop/TrapFocus/RestoreFocus/AutoFocus/CloseButton policies, outside-focusable trap/restore, Escape/backdrop/close-button/programmatic Close/Dismiss/Toggle callbacks and focus restoration, controller Reposition/SetSide, explicit Background/Border/Radius and compact `DrawerMetrics`; registered as scene factories `fluent.drawer` and `fluent.overlaydrawer` |
| `NavigationView` | Row of left pane Column + content host, native ScrollArea, native Button rows/toggle | Fluent left navigation pane with grouped items, leading icons, brand 3px selection indicator and SubtleBackgroundSelected rows, disabled rows, title, header action/footer slots, arbitrary content host, native scrolling item list, adaptive icon-only collapse below the configurable breakpoint (and explicit expand/collapse/toggle without clipped labels), expanded 280/240 and compact 48/40 widths, 36/28 item rows, roving single-Tab-stop Up/Down/Home/End keyboard selection skipping disabled items, Enter/Space/click selection callbacks, List/ListItem/Selected/Disabled/ValueNow a11y and Button toggle with Expanded flag, controller selection/expanded/refresh API, compact `NavigationViewMetrics`; registered as scene factory `fluent.navigationview` |
| `Breadcrumb` | Row trail of native Button items/current row + separators + overflow Button + anchored generic Menu | Fluent breadcrumb trail with leading icons, disabled rows, non-interactive semibold current item with Selected/ValueNow a11y, icon/text customizable separators hidden from a11y, Width/MaxItems overflow collapse of earlier items into an anchored accessible Menu with disabled rows and focus restoration, roving single-Tab-stop Left/Right/Home/End focus with RTL order/arrow inversion and default mirrored chevron, Group/List/ListItem a11y roles, controller width/max-items/overflow queries, compact toolbar height and compact `BreadcrumbMetrics`; registered as scene factory `fluent.breadcrumb` |
| `TeachingTip` / `Coachmark` | scene-root absolute surface + arrow canvas | Fluent first-run/tutorial tip using the documented public absolute-layout fallback (`dingtongbin/wenyi#55`): anchored element/point or viewport-corner placement, Top/Bottom/Left/Right preferred sides with flipping and 8px work-area clamping, pointer arrow, title/body/tone icon, step label, primary/secondary/close actions, Dialog role with title name and body description, light-dismiss/outside-click/Escape/focus-trap/restore/auto-focus policies, deterministic dismiss reasons, coachmark step/next/previous/content callbacks and controller, compact `TeachingTipMetrics`; registered as scene factories `fluent.teachingtip` and `fluent.coachmark` |
| `TreeView` | native `ScrollArea` + virtual reusable `Button` row slots + spacers | Fluent hierarchical tree with expand/collapse chevrons, leading icons, trailing tint badges, fixed 32/28px rows, 16/14px indentation, single/multiple selection, disabled-node skipping, lazy first-expansion child callback, roving Up/Down/Home/End/Left/Right/Enter/Space keyboard semantics, bounded virtual row pool over top/bottom spacers (large trees render only viewport slots), controller selection/expansion/focus/scroll/refresh, compact `TreeViewMetrics`; core has no Tree/TreeItem a11y roles so root uses List and rows use ListItem with Expanded/Selected/Disabled flags, ValueNow and Level description; registered as scene factory `fluent.treeview` |
| `DataGrid` | native `ScrollArea` + horizontal `ScrollBar` + virtual row-slot cells + header buttons + resize/drag/filter controls + inline editor `TextBox` + anchored filter `Popover` | Fluent DataGrid/Table with stable clamped column widths, ellipsis/wrapped cells and estimated variable row heights, focusable sortable headers cycling asc/desc/none with chevron indicators and OnSortChange, single/multi-column stable client-side sorting with numeric/lexicographic default or custom comparator (or ClientSort false app-owned rows), Filterable headers with anchored Popover live TextBox/Clear filter and AND-combined case-insensitive/custom client filtering plus FilteredEmptyText (or ClientFilter false), original-row selection preservation across sort/filter, pointer and Alt+Left/Right column resizing within min/max and OnColumnResize, pointer drag and Alt+Shift+Left/Right column reordering within pinned groups with ColumnOrder/SetColumnOrder/MoveColumn/OnColumnReorder, leading/trailing pinned columns remaining fixed under middle-column horizontal scrolling via ScrollBar/controller offsets/ScrollToColumn/focus reveal, inline editable cells with Enter start/commit, Escape cancel, Tab/Shift+Tab commit-and-move, validation invalid border/error/callback and ClientEdit(false) controlled persistence, bounded virtual row-slot pool over top/bottom spacers, row/cell selection with roving arrows/Home/End/Enter/Space and OnSelectionChange, empty/loading states (Spinner/loading text) preserving selection, controller selection/focus/scroll/column-width/order/horizontal-offset/editing/sort/filter/rows/loading/refresh API, compact `DataGridMetrics`; core has no Grid/GridCell/ColumnHeader a11y roles so root uses List, cells use ListItem with Row/Column descriptions/Selected/ValueNow, headers use Button roles; registered as scene factory `fluent.datagrid` |
| `ScrollArea` | native `ScrollArea` | Fluent scrolling viewport over the public wenyi ScrollArea API with explicit vertical/horizontal axis, width/height/grow, content builder and per-Kit scrollbar recipe (`Palette.ScrollbarColors()` track/thumb/hover/pressed and `Design.Metrics.Scrollbar` thickness/radius: comfortable 12/6px, compact 10/5px), optional local color/thickness/radius overrides, native ScrollBy/ScrollTo/Offset/ContentExtent/ViewportExtent/OnScrolled APIs preserved; registered as scene factory `fluent.scrollarea` |
| `ScrollBar` | native `ScrollBar` | Standalone Fluent vertical/horizontal scrollbar with value/min/max, thickness/grow, same explicit scrollbar color/radius recipe and optional local overrides, value-change callback, native ScrollBar properties/actions preserved; registered as scene factory `fluent.scrollbar` |
| `View3D` | native `View3D` (type 26) | Explicit local 3D viewport: default 320×240 host (Width/Height/MinWidth/MinHeight/Grow/Padding options), `View3DCamera` (default `wenyi.DefaultCamera()`), `View3DClearColor` or shared `Background`, `View3DMSAA` (native 1/4, default 4), `View3DDepth` (default enabled), `View3DPicking` (default enabled), `View3DRenderScale` (native default 1), `View3DContinuous` (default off) and `OnView3DCameraChanged`/`OnView3DTransformChanged`/`OnView3DPicked` callbacks. `Kit.View3D` returns a typed `*View3D` wrapper forwarding camera/color/MSAA/depth/picking/render-scale/continuous properties, instance add/remove/clear/count/transform helpers, pick/query helpers (`PickAt`, `PickInstanceAt`, `QueryCamera`, `ViewBounds`, `View3DCaps`), subscriptions and public-API resource helpers (`NewMesh`, `NewMaterial`, `NewInstance`, `AddMeshInstance`). No palette/theme derivation; registered as scene factory `fluent.view3d` |
| `MediaView` | native `MediaView` (type 29) | Explicit local audio/video player: default 320×200 host with shared geometry options, `MediaSource`, `MediaControlsVisible` (default on), `MediaAutoplay`, `MediaLoop`, `MediaVolume`, `MediaMuted`, `MediaPlaybackRate`, `MediaAudioOnly`, explicit local `MediaBackgroundColor`/`MediaControlColor`/`MediaTrackColor`/`MediaAccentColor`/`MediaControlHeight` (zero keeps native defaults, never derived from `Palette`), and state/metadata/position/ended/error/buffering/backend-unavailable callbacks. `Kit.MediaView` returns a typed `*MediaView` wrapper with properties, play/pause/stop/toggle/seek/seek-relative/volume/mute/reload actions, property/query/backend helpers and subscription methods. Playback is delegated by libwenyi to an optional external media core; missing cores leave a valid component in `MediaStateError` with structured errors. Registered as scene factory `fluent.mediaview` |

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
   does not dispatch an event. ProgressBar accent visuals are paint-only child
   layers: an opaque surface bleed (2 logical pixels past the host bounds,
   covering the native neutral fill's anti-aliased edges at fractional device
   scales), a rounded Background6 track sized with percentages, and the
   brand/toned fill or indeterminate segment above the track. The host paints
   no background and does not clip children. The `OnSurface(color)` option
   declares the opaque backdrop color for the bleed and defaults to
   `colorNeutralBackground1`. Fill styles update from `WY_EVENT_VALUE_CHANGED`
   (fired by `SetProgress`). The Spinner overlay arc redraws on the
   `WY_EVENT_VALUE_CHANGED` emitted by `Spinner.Tick`.
3. **Indeterminate ProgressBar animation is runtime-tick driven.** The native
   indeterminate animation emits no event and `SetIndeterminate` does not
   dispatch `WY_EVENT_VALUE_CHANGED`, so a child overlay cannot observe the
   native phase through the public API. Runtime ProgressBar instances therefore
   register a coarse ticker with the runtime layer: `rc.Tick(inst, dt)` (and
   the gallery's once-per-frame `advance(dt)`) advances the native root and then
   translates the paint-only 32% horizontal / 30% vertical brand segment across
   the remaining track over a 1.2s linear cycle. The ticker queries the bar's
   committed layout to size the travel, so it stays aligned across resizes; it
   performs one coarse style update per tick and no per-property Go sync. Direct
   scene `Kit.ProgressBar` instances keep the deterministic static start phase
   because the direct element API has no tick owner and ProgressBar emits no
   tick event. Creating with `Indeterminate()` is supported; switching an
   existing bar between determinate and indeterminate at runtime is still not
   observable and not synchronized. WinUI 3's eased/growing indeterminate
   motion is approximated by this linear travel segment.
4. **Native Button label ink is forced at creation.** The core creates Button
   (and IconButton) labels with fixed `#202020` ink regardless of the host text
   style. The kit immediately calls `SetTextStyle` on the created Button to
   propagate the Fluent label color, font and line height to the internal label
   node; hover/pressed/enabled subscriptions update subtle/transparent/disabled
   label and icon colors when events fire.
5. **Button intrinsic defaults and icon+label composition.** The core's Button
   intrinsic style fills a browser gray (`#EFEFEF`) when an explicit background
   has alpha 0, inserts a `#767676` 1px border when all border widths are 0, and
   treats an explicit style gap as authoritative (zero when unset; only a
   default-created Button keeps the intrinsic 6px content gap). The kit always
   sets an explicit 1px border (transparent where Fluent has no visible border)
   and uses a 1/255-alpha "clear fill" for transparent appearances. For
   icon+label Buttons and Tabs, the native label is left empty and a centered
   content row (icon-font glyph + label-font text) is added as a child; the
   explicit zero style gap lets the content row start at the recipe's leading
   padding without core-gap compensation so the visual icon+label group stays
   exactly centered.
   Icon-only buttons and tabs put the icon glyph directly into the native label
   slot using the icon font handle. The core's intrinsic Button style forces
   the host to center its content, so a plain label-only Button with
   `AlignStart()` also composes a growing, shrinking content row (without an
   icon) containing a `.label` node; the row fills the native slot and aligns
   the text to the recipe's leading padding. Plain Buttons without `AlignStart()`
   keep the native centered label slot.
6. **Per-side border colors, double focus rings and multi-layer effects.**
   `wy_style` has one `border_color` and per-side `border_width` values.
   TextBox, TextArea and the other InputRecipe-based fields therefore use a
   native uniform 1px rounded border on all four sides for rest/hover/pressed/
   disabled/invalid (`colorNeutralStroke1` at rest; the official bottom
   `colorNeutralStrokeAccessible` hover/pressed accent is not separately
   paintable, so hover and pressed use the corresponding uniform stroke
   tokens), and apply the same brand/invalid focus accent to the complete
   rounded ring via `SetFocusStyle(base.BorderColor(...))`. The native ring
   paints the full outline continuously around the rounded bottom corners. A
   paint-only absolute `.underline` overlay adds only the extra focus pixel
   (the difference between the 2px `colorCompoundBrandStroke` /
   `colorPaletteRedBorder2` focus underline and the 1px ring), spanning the full
   inner width on the inner bottom edge; the core clips Input/TextArea children
   to the rounded padding box, which trims it to the inner contour and keeps
   the focus stroke continuous through both corners. The overlay is hidden
   while unfocused or disabled, leaving the native 1px state ring as the resting
   outline. The `Invalid()` validation disc is also a paint-only Canvas
   overlay. The WinUI 3 outer/inset double focus
   visual is composed in the kit as a hidden overlay of two nested absolute
   containers (2px outer `colorStrokeFocus2` plus 1px inner `colorStrokeFocus1`)
   toggled by `OnFocusChange` for Buttons, IconButtons, Tabs, interactive Cards,
   Checkbox, Radio, Switch and Slider; the native focus state keeps the resting
   border width so focus never shifts layout. The ring follows the native
   `WY_COMPONENT_STATE_FOCUS_VISIBLE` state (`Element.FocusVisible()`): mouse
   clicks keep logical focus without a keyboard ring, while keyboard and
   programmatic focus paint the double ring. Limits: the ring overlay resizes
   from `Layout()` when focus arrives and refreshes on hover/press while
   focused rather than on a synchronous resize event. Elevation recipes apply
   both the official ambient and key outer shadow layers through
   `Style.ShadowAmbient` and `Style.Shadow`. Motion is explicit per Kit through
   `Design.Motion` (`ShortMS` 150, `MediumMS` 200, `LongMS` 300 with
   standard/decelerate/accelerate easings); Button, IconButton, variant button
   and Tabs button hover/press transitions use the tokens in both directions
   (rest styles carry the same transition metadata, while Disabled resolves a
   zero-duration transition so initial disabled colors stay immediate). Native
   Dialog/Tooltip open-close toggles display/visibility directly, so they and
   ListView row recipes carry no inert transition metadata. Reduced-motion
   Designs suppress transitions deterministically. Overlay layers are keyed by
   app and scene with stale-entry pruning; nested focus traps share
   reference-counted original focusability so any close order restores outside
   controls, and overlay focus enforcement watches descendant focus targets
   directly because component focus events do not bubble to the scene root.
   Inline Drawers do not block outside-click dismissal (they register only as
   passive focus scopes so nested overlays remain exempt from their trap);
   outside-click dismissal only focuses genuine focusable targets, and
   PopoverModal's trap default yields to explicit PopoverTrapFocus(false).
   Focus watchers refresh on layout changes so dynamically created controls are
   trapped and watched.
7. **Text wrapping requires an explicit style width.** The wenyi text painter
   computes wrap width as zero when `style.width` is `AUTO`, even if layout
   stretched the node. `Kit.Text` therefore applies `width: 100%` inside
   vertical containers (Columns, Cards, Surfaces, root) and keeps intrinsic
   width inside a Row; callers can set `Width(px)` explicitly. InfoBar and
   Dialog texts are direct children of bounded 100%-width containers so their
   wrapped heights grow the surface. The native Tooltip internal label keeps
   its intrinsic width under the 320px max-width; long tooltip copy may still
   not wrap because the core's Tooltip label is not exposed as a composable
   wrapping node — keep tooltips concise.
8. **Segoe UI Variable / Segoe UI fonts.** `wy_text_style` has no weight or
   family field. Weight is carried by loading faces through `App.LoadFontFile`
   / `App.LoadFontBytes`: `SegUIVar.ttf` (regular, with `segoeui.ttf`
   fallback), `seguisb.ttf` and `segoeuib.ttf` by default, explicit app
   `FontSource` bytes/paths first, then platform UI font fallbacks on
   non-Windows hosts, then wenyi's default font. Without any face the default
   font is used and weight contrast is lost while the official line heights
   are kept so text stays optically centered. The kit does not bundle Microsoft
   font binaries; apps can supply license-compatible fonts through
   `WithFontSource`/`Design.Fonts`.
9. **Windows system icon fonts and bundled vector fallback.** No icon font is
   bundled. During `Install` the kit loads the first available file from
   `SegoeIcons.ttf` (Segoe Fluent Icons), `segmdl2.ttf` (Segoe MDL2 Assets) and
   `seguisym.ttf` (Segoe UI Symbol) into the App. When a PUA icon font loads and
   `Design.Icons.UseVectors` is false, canonical `IconName` mappings and PUA
   code points render with that face. When no PUA icon font is available (for
   example non-Windows hosts or a missing font directory), or `UseVectors` is
   true, icons resolve to the original bundled Apache-2.0 vector subset in
   `Design.Icons.Vectors` and render on a paint-only Canvas in the resolved
   color at the requested size, independent of host fonts; a name missing from
   the vector map (or a non-nil empty vector map) falls back to the
   deterministic Unicode symbol with the label font. Apps can replace the
   provider per Kit through `Design.Icons` glyphs/symbols/vectors. Icon+label
   Buttons/Tabs, IconButtons, Badges, InfoBars, standalone Icons and checkbox
   marks all use this mechanism; arbitrary literal text passed to `Icon(...)`
   keeps using the label font.
10. **Native Modal has no built-in scrim or action buttons.** The kit composes
   a scrim Container (`colorBackgroundOverlay`, z-index 38) under the native
   Modal (z-index 40) and toggles the scrim from native opened/closed lifecycle
   events. The scrim fills the dialog's **parent content box**, so dialogs that
   should dim the whole window must be parented to a full-window container
   (the gallery does this). Title/message/body, the
   `SolidBackgroundFillColorBase`/`LayerFillColorAlt` layers and the equal-width
   command-space buttons are composed children of the Modal; native Modal
   provides viewport centering and Escape/backdrop/confirm semantics where
   supported by the core. The kit enables the native `close_on_escape` and
   `close_on_backdrop` policies and subscribes to the native Modal
   `WY_EVENT_CONFIRMED` / `WY_EVENT_CANCELED` activation events as the single
   callback source: the Primary footer button, Enter on a focused Modal, native
   `Confirm()` and accessibility activation invoke `OnConfirm` once; the
   Secondary/Close footer button, Escape, backdrop clicks and native
   `Cancel()` invoke `OnCancel` once; programmatic `SetOpen(false)` emits only
   `WY_EVENT_CLOSED`, so it closes and hides the scrim without firing either
   callback. The public Modal substitutes a 12px padding when the style padding
   is exactly zero; the kit sets a 0.01px modal padding so the WinUI 3 content
   layer and footer reach the dialog border with their own 24px padding. The
   gallery does not claim custom focus trapping beyond the native Modal
   behavior, and ContentDialog's WinUI 3 app-scale animation (fade + 1.05→1.0
   scale) is not reproduced because the public style API has no transitions.
11. **Native Badge label ink is fixed dark.** Native Badge's internal label is
    forced to `#202020`, so the Fluent Badge is built from a Row + Text
    composition to allow white-on-brand, tinted and dark-theme labels while
    keeping the exact 16/20/24/32 heights and radii. Fluent's layout-neutral
    `::after` border is represented by a uniform 1px border slot reserved in
    layout for every appearance (transparent stroke where no border is visible,
    including Important tint), so the filled, tint, outline and ghost matrix
    rows keep identical outer widths for identical labels.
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
    Closable tabs request close via close buttons, middle-click and Delete
    without selecting the tab; `TabsCloseRemovesTab` or controller `RemoveTab`
    removes a tab, selects the nearest remaining tab and lazily rebuilds its
    panel while preserving the current panel when a non-selected tab is removed.
    Removed tab elements destroyed reentrantly from a close-button callback are
    hidden, unnamed and destroyed on the next safe operation or runtime task.
    Narrow strips collapse non-fitting tabs into a trailing overflow Menu while
    keeping the selected tab visible and revealing selected hidden tabs on
    keyboard/controller/overflow selection.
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
17. **InfoBar uses a stretched text column and approximates the system accent.**
    Because the core measures a wrapping Text child inside a flex Row at
    max-content width, the default WinUI 3 InfoBar keeps its title/message Text
    nodes as direct children of the stretched root column (with left/right
    padding reserving the 16px icon and 28px dismiss slots) and places the
    layered 16px icon (`F136` circle plus inner severity glyph) and subtle
    dismiss IconButton as absolute overlays. Wrapped messages therefore grow the
    surface height correctly. `InfoBarHorizontal(true)` switches the `.texts`
    container (a generic Container so the explicit DisplayRow can override the
    intrinsic column display) to an inline title/message/action row when the
    available width reaches the responsive breakpoint, and assigns the message
    an explicit wrap width derived from the available inner width, estimated
    title/action widths and gaps so wrapped messages still grow the surface
    height; narrower widths fall back to the stacked column and explicit Width,
    `InfoBarController.SetWidth` and `Refresh` recompute the mode. The optional
    `InfoBarAction` slot is composed in flow before the dismiss overlay so Tab
    order is action then dismiss. WinUI 3's informational icon uses
    `SystemFillColorAttentionBrush` (the user's system accent color), which is
    not exposed by the public wenyi API; the kit uses the explicit palette brand
    accent instead.
18. **WinUI 3 system accent, Mica/Acrylic and app-window chrome are out of
    scope.** The public wenyi style API paints solid fills and one outer shadow
    layer; it exposes no backdrop blur, noise texture, Mica/Acrylic host
    material, window title bar customization or system accent color. The kit
    approximates layered WinUI 3 neutrals with the explicit palette and
    `Palette.WinUI()` resource values (for example the gallery's flat cards use
    `Background1` + 1px `CardStrokeColorDefaultSolid` and no resting shadow) and
    keeps brand fills on the explicit Fluent 2 palette tokens rather than the
    Windows system accent ramp.
19. **ListView is a fixed-height text list over the public core List.**
    `Kit.ListView` builds `wenyi.NewList` with the kit's explicit row height,
    Body1 font/color, `Background1` surface and geometry. The public core's
    List implementation has these observed limits (not fixable in the kit):
    - Rows are internal `WY_NODE_TEXT` nodes with plain text only; there is no
      public item-template, column, icon or leading/trailing content API. The
      core fixes row horizontal padding at 8px
      (`src/core/component_abi.cpp:1199`, `:2275-2276`) versus WinUI 3's 16/12px
      ListViewItem padding, and overrides the row line height to the row height
      for vertical centering (`:2286-2289`). A host `Padding` option insets the
      rows and shrinks the row width (verified in tests).
    - The kit defaults the list host to an opaque `Background1` surface
      (overridable with `Background`). The public core `List` treats state-style
      slots as per-row recipes: hover, pressed and selected styles apply
      `SubtleBackgroundHover`/`SubtleBackgroundPressed`/`SubtleBackgroundSelected`
      with a 4px radius to rows, and the host keeps its base surface. The kit
      applies a configured host border color change (`StrokeFocus2`) on
      keyboard/programmatic focus through the public `OnFocusChange`/`SetStyle`
      API without shifting layout; a full per-row WinUI 3 double focus ring is
      not expressible through the row recipe (background/radius only).
    - Pointer activation selects a row and programmatic `Select(index)` works;
      keyboard focus on the list scrolls with Up/Down/PageUp/PageDown/Home/End
      (`src/core/component_runtime.cpp:1846-1874`) but does not move selection.
      The public Go binding exposes no pointer/keyboard injection hooks in
      production, and tests exercise selection through `Select` plus raw
      `InjectPointer` in headless tests.
    - The public `pkg/wenyi` binding exposes no List data-provider/text-provider
      or batch item setter (`SetDataProvider`, `NotifyData` and similar are not
      wrapped). Seeding uses `AppendItem` per row and edits use `SetItemText`,
      so large-list row data setup is Go-call-per-item while layout/render
      virtualization stays in the native List.
    - **Long-list retention window:** the native List materializer retains at
      most `kMaxMaterializedRows = 256` rows relative to the first visible row
      (`src/core/component_abi.cpp:2237-2243` after the wenyi issue #6 fix).
      A 1000-row list reports correct `ItemCount`/`MaxOffset` and materializes
      the visible window when scrolled to row 500; the kit's large-list smoke
      test asserts row 500 materializes while offscreen rows stay unmaterialized
      so memory remains bounded.
20. **Term uses explicit local terminal options, not design-token colors.**
    `Kit.Term` wraps the plain native Term component (type 27). Unlike
    palette-driven controls, its colors are deliberately explicit local
    component options (`TermBackground`/`Background`, `TermForeground`,
    cursor, selection, search, link, link hover and scrollbar thumb colors,
    plus explicit palette entries via `TermPaletteColor`); zero color values
    keep the native terminal defaults and nothing is derived from the Kit
    `Palette` or a theme/ambient scope. The component defaults to an 80x24
    grid at 8x16 cells with a 14px font and computes its host size from the
    cell metrics unless `Width`/`Height` are supplied; auto-fit remains enabled
    by default so an explicit host size still resizes the grid on commit,
    while `TermAutoFit(false)` keeps an explicit grid. When the Kit's regular
    text font is loaded it is passed through `TermFont`; otherwise the native
    default font is used. The native Term renders with that text face (no
    monospace font is bundled), so callers wanting a monospace face should
    load one and pass its handle with `TermFont`. All parsing, rendering,
    scrollback, selection, search, input encoding and accessibility stay in
    native Term; the kit only maps options and forwards callbacks. The scene
    factory registry includes `fluent.term` (69 definitions); the separate
    runtime definition table (`InstallRuntime`) remains the existing 23
    definitions.
21. **View3D uses explicit local viewport options, not palette/theme colors.**
    `Kit.View3D` wraps the plain native View3D component (type 26) and the
    public go-wenyi resource tier. It supplies a 320×240 default host
    (overridable by Width/Height/MinWidth/MinHeight/Grow/Padding), an explicit
    camera (default `wenyi.DefaultCamera()`), explicit clear color, MSAA,
    depth/picking toggles, render scale, continuous mode and coarse
    camera/transform/picked callbacks. Zero MSAA/render-scale/clear-color
    values keep native defaults rather than deriving from the Kit palette; no
    theme or ambient state is created. Resources are created/destroyed only
    through the public go-wenyi `App.NewMesh`/`NewMaterial`/`NewInstance`
    APIs (forwarded by the wrapper helpers); instance/subtree lifetime and
    rendering stay in wenyi. 3D animation, GPU/real-device 3D and
    non-Windows adapters are not claimed by the kit's headless-software tests.
22. **MediaView uses explicit local player options and an external media core.**
    `Kit.MediaView` wraps the plain native MediaView component (type 29). Its
    320×200 default host, source/controls/autoplay/loop/volume/muted/rate/
    audio-only options, explicit local background/control/track/accent colors
    and control height, and all seven coarse callbacks are component-local
    values; zero colors/control height keep native defaults and nothing is
    derived from the Kit palette or any theme. The kit ships no codec, audio
    device, media-core export or worker threads: libwenyi loads the optional
    external core (`WENYI_MEDIA_CORE` or platform default discovery). A
    missing/mismatched core leaves the component valid in `MediaStateError`,
    surfaces structured `StatusUnsupported` action errors and emits the
    backend-unavailable callback; real codecs/files/audio devices/GPU
    playback remain empirical core work outside this kit. Fixture-core
    playback tests are deterministic and Windows/headless only; when no
    compiler or fixture path is available the fixture subtest skips
    explicitly with the `WENYI_MEDIA_CORE_FIXTURE` requirement documented.

## 5. Verification

`palette_internal_test.go` verifies every resolved Palette field (light and
dark), the global geometry/token constants, all 17 typography roles, and all
six shadow levels against `pkg/fluent/testdata/fluent_theme_ref.json`.
`winui_resources_internal_test.go` verifies every `Palette.WinUI()` field for
both palettes against the official WinUI 3 resource literals in
`pkg/fluent/testdata/winui3_resources_ref.json` (including provenance metadata).
`design_internal_test.go` verifies the shared 24/32/40 control ramp, WinUI 3
choice/switch/progress/card/tabs/listview metrics, official icon map completeness
(including the solid InfoBar severity glyphs), alias/legacy/PUA resolution,
deterministic symbol fallbacks, Design normalization/isolation and recipe state
colors from both palettes.

The external tests (`kit_test.go`, `registry_test.go`, `components_test.go`,
`design_test.go`, `icon_test.go`, `inputs_validation_test.go`,
`input_focus_test.go`, `runtime_test.go`, `polish_test.go`, `listview_test.go`,
`term_test.go`, `view3d_test.go`, `mediaview_test.go`) and the gallery
integration tests
(`examples/fluent-gallery/gallery_test.go`) exercise `wenyi.App` with headless
software rendering: kit installation, recorded Segoe UI Variable / Segoe UI and
icon-font variants, missing-font fallback, duplicate rejection and rollback,
per-App isolation, palette/design isolation and derived kits, registry
value/pointer/nil options and rejections, mixed composition with a second tiny
kit, icon+label Button group centering and disabled ink, `AlignStart()`
plain-label leading alignment across sizes/appearances with centered default
alignment and focus-ring stability, Input/TextArea text
centering with focused accent outlines and 2px bottom focus underlines plus 1px
rest/hover/pressed/disabled/invalid side edges in light/dark palettes
(normal, small, large, invalid, read-only, secure and disabled fields),
invalid TextBox/TextArea validation discs,
Tabs icon/label/underline centering and selected ink, shared medium-row
height/center equality, Canvas overlay pixel colors in light/dark palettes,
slider/progress/spinner updates, tabs lazy switching, dialog scrim open/close,
tooltip styles, InfoBar wrapping/semantic icon, card/badge/field rendering,
badge outer-dimension invariance across every appearance/color/size/shape/icon
combination with uniform reserved borders and centered label/icon content,
ListView metrics/recipe resolution, 28/32/36px row geometry with padding and
custom item-height backgrounds, light/dark surface and row-ink captures, host
hover/focus state colors, `Grow` card fill, registry value/pointer creation,
pointer/programmatic selection callbacks and bounded large-list virtualization,
headless frame runs and BMP capture. `polish_test.go` additionally verifies the
WinUI 3 2px+1px double focus ring pixels for Buttons and Checkbox in light/dark
without focus layout/label shifts, WinUI 3 InfoBar severity surfaces and icon
colors for all four tones in both palettes, the ContentDialog equal-width
command space (Primary left, Secondary right) and content/footer resource
layers, Tooltip border/height/max-width, and indeterminate ProgressBar travel
under a single coarse `rc.Tick` (including the pixel diff and segment travel).

`icon_test.go` verifies the standalone Icon primitive and `fluent.icon`
registry factory: 16/20/24px Design ramp and explicit sizes, semantic color
roles and explicit colors in light/dark palettes, disabled ink, regular/filled
variants with deterministic fallback symbols, custom Design glyphs/symbols, RTL
mirror transform without layout change, decorative-hidden vs semantic Image-role
accessibility metadata, registry props and deterministic debug names.
`highcontrast_internal_test.go` verifies WCAG contrast ratios for the
high-contrast palette, button/input/choice/switch/badge state recipes and
WinUI chrome, fixed `HighContrastPaletteFromSystem` dark/light/zero fallback
fixtures and `HighContrastDesign`; `highcontrast_test.go` renders
representative controls, invalid input, InfoBar severities, focus rings and a
ContentDialog in high contrast and verifies accent fills, visible borders and
bright severity icons. `system_test.go` verifies `PaletteFromSystem` fixed
light/dark/unknown/background fallback and exact accent-ramp fixtures,
`DesignFromSystem` flag preservation, Kit appearance accessors, derived-kit
isolation and accent-brand rendering. `density_test.go` verifies the
comfortable default metrics, the complete compact metrics recipe, derived
Design/Kit isolation, and headless geometry/pixel coverage for buttons, inputs,
selection controls, tabs, list rows, badges, cards and dialogs in both
densities.

`bundled_icons_test.go` verifies the bundled original vector icon subset:
complete coverage of every default canonical icon, cloned vector point storage,
host-font-free rendering at 16/20/24 sizes in light/dark palettes across
standalone Icon, Button, IconButton, Tabs, Badge and InfoBar with semantic
pixel colors, forced host-independent `UseVectors` mode, custom
`Design.Icons.Vectors` override and deterministic symbol text fallback for
missing/disabled vector maps. `fonts_internal_test.go`/`fonts_test.go` verify
platform font directories and UI fallback lists for Windows/macOS/Linux/
Android/HarmonyOS, explicit `FontSource` bytes via `App.LoadFontBytes` and
paths without temporary files, `WithFontSource`/`Design.Fonts` isolation,
missing/invalid source fallback, weight fallback order, loaded variant
reporting and stable role line boxes with missing fonts. `input_slots_test.go`
verifies TextBox/TextArea leading/trailing icons, conditional clear button,
accessible trailing action, invalid-indicator clearance, disabled/read-only/
empty states, compact metrics, RTL slot swapping, non-overlap geometry,
focus-underline preservation, clear/action callbacks, focus restoration and
runtime prop creation. `searchbox_test.go` verifies SearchBox slot layout,
clear callback/focus restoration, Enter submit, TextInput role and accessible
names, disabled/read-only/empty/invalid/compact states, registry props and
debug names. `numberbox_test.go` verifies NumberBox clamping, step/precision/
format callbacks, spin-button and keyboard/wheel stepping, boundary disabling,
invalid/empty text commit restore, disabled/read-only/compact states,
accessibility names/value and registry props. `rating_test.go` verifies Rating
hover preview, pointer/keyboard selection, fractional snapping/rendering,
disabled/custom/compact states, Slider accessibility and registry props.
`tag_test.go` verifies Tag static/toggle/removable variants, pointer/keyboard
activation and removal, selected/disabled/compact/color states, accessibility
roles/flags and registry props. `avatar_test.go` verifies Avatar initials/
colors/sizes/shapes/image fallback and texture rendering, PresenceBadge state
colors/labels, and Persona text/presence/compact/disabled/RTL/accessibility.
`skeleton_test.go` verifies Skeleton shapes/colors/accessibility, native
shimmer animation phases, active/inactive and reduced-motion behavior, compact
metrics, composition helpers and registry props. `expander_test.go` verifies
Expander click/keyboard toggle, lazy body lifecycle, chevron rotation,
disabled/controlled/compact states, and Accordion single/multiple/controlled
modes, disabled items, controllers and registry props. `pagination_test.go`
verifies deterministic ellipsis page ranges and clamping, first/previous/next/
last/page navigation emitting one change per action, boundary disabling and
selected/disabled/hidden a11y flags, keyboard focus/Tab/Enter/Space
activation, page-size selector ContextMenu keyboard activation/reset/Escape,
controller methods, disabled/compact/narrow-width trimming, registry props
and debug names. `button_variants_test.go` verifies ToggleButton checked/
indeterminate/three-state states, primary/secondary colors, controller,
callbacks, Checked flag/ValueNow a11y and keyboard/focus; MenuButton and
SplitButton anchored ContextMenu opening via pointer/Enter/Down, Escape
dismissal, item activation, Expanded flags, SplitButton part geometry/labels
and disabled blocking; CompoundButton stacked layout/description a11y/colors
and keyboard; HyperlinkButton link rest/hover/pressed/disabled colors,
transparent fill, keyboard/focus and disabled state; plus compact heights,
loading arcs, focus ring and registry props/rejection for all five variants.
`dropdown_test.go` verifies Dropdown pointer/keyboard/typeahead selection,
List/ListItem and trigger a11y roles/flags/values, arrow/Home/End navigation
skipping disabled options, Escape/outside-click/trigger close and focus
restoration, placeholder/disabled/invalid/compact states, controlled mode and
controller methods, popup horizontal clamping, upward flip near the bottom,
long-list height limiting/scroll and registry props/rejection.
`combobox_test.go` verifies Combobox case-insensitive typing filtering and
popup rebuild, arrow highlight navigation, Enter selection filling the input,
selected checkmark/ListItem Selected flag, empty/loading/disabled/invalid/
custom-filter states, selection-only Escape/Tab/outside-click revert and focus
restoration/Tab focus move, free-text Enter/Tab/controller commits and exact
option selection, controller methods, compact heights and registry
props/rejection. `calendar_datepicker_test.go` verifies Calendar six-week grid
layout, weekday/date a11y, today/selected/outside-month colors, pointer and
keyboard grid navigation including leap-year month rollover, header/controller
month-year navigation, min/max/disabled-date/weekday rules, range highlight
and range-mode ordering, localization hooks; and DatePicker format/parse,
clear and zero-value emission, invalid/out-of-range/disabled validation
styling and value preservation, popup anchoring/clamping, Escape/Tab/outside
dismissal and focus restoration, calendar selection, custom format, compact
sizing and registry props/rejection. `timepicker_test.go` verifies
TimePicker 24h/12h formatting, custom AM/PM labels, optional seconds,
minute/second stepping, PageUp/PageDown hour shift, midnight/noon rollover,
typing parse and invalid validation, Escape revert, clear/disabled/invalid
states, min/max clamping, popup columns/a11y/selection/scroll, option click
live updates with input focus restoration, keyboard stepping while open,
Escape/Enter/Tab/outside-click dismissal, custom Go layout, compact sizing and
registry props/rejection. `colorpicker_test.go` verifies ColorPicker hex/rgb/
hsv and alpha parsing/formatting, invalid text error styling preserving the
last valid value and Escape revert, default/disabled/invalid states, custom
presets, recent list seeding/capping/callbacks, popup anchoring/a11y/flags,
selected-swatch auto-focus, arrow navigation, Enter selection with focus
restoration, pointer swatch selection, alpha slider live updates, Escape/Tab/
outside-click dismissal, popup flip, compact sizing and registry props/
rejection. `picker_test.go` verifies TagPicker/PeoplePicker token chips/icons/
avatars/remove actions, popup filtering excluding selected tokens, disabled
suggestion skipping, typing query callbacks, Enter selection/custom creation,
duplicate/max-count enforcement, chip pointer/keyboard removal and input
Backspace last-token removal, Escape/Tab/outside dismissal, disabled/invalid
states, async loading/empty/SetItems/SetQuery controller flows, custom filter
hook, PeoplePicker avatar suggestions and default no-custom policy, compact
sizing and registry props/rejection. `menu_test.go` verifies Menu item icons/
accelerators/checkmarks/radio indicators/separators/disabled rows, Menu/
MenuItem roles and Checked/Disabled/Expanded/Focusable flags, arrow/Home/End/
typeahead navigation skipping disabled and separator rows, Enter toggle/radio
sibling exclusivity and activation paths, focus restoration on activation/
Escape/Close/Dismiss, outside-click dismissal, nested submenu keyboard Right/
Left/Escape and pointer hover/click activation, screen-boundary root flip and
submenu left flip/clamping, compact MenuMetrics heights/padding/separator,
explicit width/height/colors overrides, OpenAt clamping, SetItems/Items/ItemAt
deep copies and registry value/pointer props. `menubar_test.go` verifies
MenuBar `&`/AccessKey mnemonic parsing and stripped labels, Menu/MenuItem roles
with names/descriptions/Expanded/Disabled/Focusable flags, single roving Tab
stop and Left/Right wrap skipping disabled items, Down/Up opening (Up focuses
the last enabled item), open-menu Left/Right switching, nested submenu Right/
Left/Enter activation, Escape dismissal and trigger focus restoration,
Alt+mnemonic opening and disabled no-op, controller Open/Close/SetActive/
OpenMnemonic hooks, pointer click open/commit/toggle and hover switching
(including disabled hover no-op and outside-click dismissal),
`MenuBarOpenOnHover`, and window resize reflow with menu placement inside the
resized viewport. `commandbar_test.go` verifies CommandBar primary/secondary
actions, icon+label and icon-only modes, separators, disabled actions, toggle
checked style/Checked and ValueNow a11y/callbacks/controller SetChecked, nested
menu action activation paths and Escape focus restoration, overflow menu
disabled rows/separator/About activation, roving arrows skipping disabled/
separators and wrapping, overflow collapsing at wide/medium/narrow widths with
original index mapping and secondary submenu activation, plain-bar overflow
hiding and natural width, RTL visual order/packing/inverted arrows, compact
CommandBarMetrics and 28px bar/action/overflow sizes, and registry value/pointer
props. `popover_test.go` verifies Popover/Flyout all four placement sides,
flipping at all four viewport boundaries, work-area clamping, optional arrow
geometry and flips, point anchor and ShowAt/ShowFor switching, Flyout alias
debug names, compact PopoverMetrics, content built once, auto-focus and
restore, outside-click/Escape/Close/Dismiss callbacks and focus behavior,
CloseOnEscape/OutsideClick/LightDismiss/RestoreFocus/AutoFocus policies, focus
trap cycling/wrapping/Shift+Tab and outside focusable restoration, empty
content surface trap, modal scrim/Dialog role/default trap, nested popovers
with nested traps and single-Escape layering, Reposition after window resize
and scroll-ancestor repositioning. `toast_test.go` verifies NotificationManager/
Toast top-right stack/queue order, max-visible promotion, non-overlap/bounds
geometry, Status/Alert live-region roles and custom polite override,
HideDismiss, action/dismiss/progress nodes, persistent vs auto timeout
animations, manual dismiss/controller Dismiss, action callback order, Clear
reasons, duplicate/generated ids, corner reposition, progress width depletion
timeout animation, hover pause/resume with App.Frame, queue timeout promotion,
ShowProgress(false), reduced-motion static progress with compact ToastMetrics
and compact geometry, small-viewport height-bounded promotion, and the Toast
alias. `drawer_test.go` verifies Drawer/OverlayDrawer overlay left/right panel
rects and scrim bounds, Dialog/Group roles, header/title/body-scroll/footer
composition and ScrollArea scrolling, body-first auto-focus, focus trap
Tab/Shift+Tab cycling and outside focusable restore, Escape/backdrop/close-
button/Close/Dismiss/Toggle callbacks and focus return, CloseOnEscape/
CloseOnBackdrop/Scrim/CloseButton policies, inline left/right sizing across
narrow/wide resize Reposition, overlay min/max/viewport width clamping across
resizes, side switching, OverlayDrawer alias, and compact DrawerMetrics/panel/
close-button sizing. `navigationview_test.go` verifies NavigationView grouped
items/icons/disabled rows, brand selection indicator/background and a11y
List/ListItem/Selected/ValueNow state, pointer and roving Up/Down/Home/End
keyboard selection, collapse/expand widths with hidden labels/title/group
headers/header actions and visible footer, toggle icon/name/Expanded state,
controller selection/toggle, adaptive narrow/wide Refresh transitions and manual
override, viewport width clamping, compact density metrics, scrolling item
ScrollArea with pinned footer, and registry value/pointer/nil options/debug
names. `breadcrumb_test.go` verifies item icons/labels/separators, current and
disabled states, pointer and roving keyboard activation, literal/icon
separators, explicit/absent current overrides, Width/MaxItems overflow counts
and separators, accessible overflow Menu open/close/disabled rows/activation/
focus restoration, controller SetWidth/SetMaxItems focus transfer, RTL order/
arrow inversion/default left chevron/overflow placement, compact density metrics
and registry value/pointer/nil options/debug names. `teachingtip_test.go`
verifies anchor/point/corner placement, flipping/clamping/arrow geometry,
small-window width/height clamps and Reposition, Dialog/description a11y and
tone icon color, primary/secondary/close/Escape/light-dismiss/programmatic
dismiss reasons and callback ordering, focus restore/outside-click/trap/auto-
focus policies, non-dismissible policy, close button omission, coachmark step
Next/Previous/SetStep/callbacks/SetTitle/SetBody/step label override, Coachmark
alias/compact metrics and registry value/pointer/nil options/debug names.
`infobar_test.go` verifies responsive InfoBar horizontal inline title/message
layout, narrow stacked fallback, controller Mode/Horizontal/Responsive/
SetResponsive/SetWidth/Refresh and custom breakpoints, InfoBarAction
trailing/stacked placement and action-before-dismiss Tab order, wrapping
messages growing horizontal surface height, overlay alignment, dismiss
callback/hide, all severity tones and compact responsive metrics.
`tabs_test.go` verifies per-tab/global close buttons and accessible labels,
close requests from close buttons/middle-click/Delete without activation or
panel rebuild, selected-only close focusability, CloseRemovesTab and controller
RemoveTab selection/panel/out-of-range/last-tab behavior, roving Left/Right/
Home/End selection/focus, Enter/Space activation, explicit/auto-width overflow
counts and selected-tab reveal, overflow Menu items/activation/Expanded state,
controller SetWidth/Refresh after resize, TabsOverflow(false)/TabsScrollable
and compact close/overflow geometry. `treeview_test.go` verifies hierarchical
node expansion/collapse/selection via pointer and keyboard, leading icons,
trailing tint badges, disabled-node skipping, List/ListItem a11y fallback
roles/flags/ValueNow/Level descriptions, roving focus Left/Right/Home/End/
Up/Down/Enter/Space, multi selection and controller select/toggle/clear,
lazy first-expansion loading/fixed-row layout/collapse-reuse/empty lazy nodes,
controller expand/collapse/focus/scroll, bounded virtual row pool over 2000
nodes, native ScrollArea MaxOffset/ScrollTo/scroll-event updates, compact
metrics and registry value/pointer/nil options/debug names.
`datagrid_test.go` verifies column width/alignment/ellipsis and wrapped
variable row heights, List/Button a11y fallback semantics, row/cell selection
and pointer/keyboard/controller callbacks, sortable header activation,
pointer/controller column resize bounds and reflow, empty/loading states and
selection preservation, 2000-row bounded virtual cell materialization with
ScrollToCell/FocusCell/native ScrollTo, compact metrics and registry
value/pointer/nil options/debug names. `datagrid_sort_filter_test.go` verifies
single/multi-column sort cycling, indicators, stable equal-key sorting, numeric
and custom comparators, ColumnID descriptors, keyboard header sorting, filter
button/popover/input/clear/Escape focus handling, live and AND-combined
filtering, filtered-empty state/a11y, original-row selection preservation and
restoration, custom filter matcher and ClientSort/ClientFilter(false) manual
row ownership. `datagrid_columns_edit_test.go` verifies Alt+Left/Right resize
bounds, Alt+Shift+Left/Right and pointer drag reorder without sort activation,
ColumnOrder/MoveColumn/SetColumnOrder validation, pinned left/right columns and
horizontal ScrollBar/offsets/ScrollToColumn/focus reveal, pinned z-order and
reorder, inline editor Enter/Escape/Tab/Shift+Tab lifecycle and focus restore,
invalid red border/error/recovery/Tab refocus, non-editable activation,
ClientEdit(false) rows and CellEditable hook.

`scroll_test.go` verifies the `fluent.scrollarea`/`fluent.scrollbar` registry
factories and public constructors: explicit light/dark `Palette.ScrollbarColors()`
track/thumb/hover/pressed tokens, comfortable 12/6 vs compact 10/5
`ScrollbarMetrics`, explicit local color/thickness/radius overrides,
`Kit.ApplyScrollbarStyle` on raw wenyi scroll elements, vertical/horizontal
ScrollArea overflow and ScrollBy/Offset, standalone ScrollBar value/callback
behavior, and the same recipe on TreeView/DataGrid (including horizontal
hscroll)/NavigationView/Drawer body scrolling surfaces.
`examples/fluent-gallery/gallery_scrollbar_test.go` verifies gallery content
and navigation ScrollAreas use the active palette tokens and update on the
light/dark palette rebuild, plus the catalog compact ScrollBar geometry.

`term_test.go` verifies the Term scene component (type 27) and `fluent.term`
registry factory: default creation and tree kind, ANSI output/rows, SGR and
truecolor cells, metrics, selection, search, hyperlinks, palette, scrollback
reset, accessibility lines/cells, explicit local color/palette options with no
Kit palette/theme derivation or cross-term/global leakage, all seven callback
options, deterministic `fluent.term`/custom debug names, and structured
invalid-parent/stale-handle errors.

`view3d_test.go` verifies the View3D wrapper and `fluent.view3d` registry
factory: explicit camera/clear-color/MSAA/depth/picking/render-scale/continuous
options, wrapper property mutations and native validation errors, default and
custom debug names with tree kind `"view3d"`, registry value/pointer/nil/
rejected options, public resource helpers (mesh/material/instance creation and
cleanup), camera/transform/picked callbacks, headless software pixel coverage
and clear-color capture, read-only vs action picking queries, bounds/caps
queries and instance add/remove/clear helpers.
`mediaview_test.go` verifies the MediaView wrapper and `fluent.mediaview`
registry factory: missing-core fallback with `MediaStateError`, structured
`StatusUnsupported` action errors and backend-unavailable callbacks, all
explicit local options/colors/control height and wrapper property/action/query
forwarding, default/custom debug names and tree kind `"media_view"`, registry
value/pointer/nil/rejected options, and — with the deterministic fixture core
compiled into a temporary DLL from wenyi's test-only `media_core_fixture.cpp`
(or `WENYI_MEDIA_CORE_FIXTURE`) in an isolated subprocess — first/next frame
pixels, seek/relative seek/rate/loop/ended/stop, error and buffering
transitions, all seven callbacks, pointer transport controls and keyboard
shortcuts, and backend query snapshots.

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
tooltip metadata and dialog scrim pixels, badge matrix row/column geometry
alignment across appearances, the 23-definition runtime audit and
absence of direct per-property element writes in gallery sources. The config
and i18n gallery suites additionally verify typed config precedence/rollback,
native slice isolation, embedded catalog parity/source audits, Chinese
rendering of every section, locale transaction/subscription rebuilds that
preserve gallery state, dynamic selector/status/dialog/tooltip translation
and idle-frame no-sync behavior (`gallery_config_test.go`,
`gallery_i18n_test.go`).

This pass closed the validation disc, the WinUI 3 double focus ring (kit
overlay), WinUI 3 resource chrome for InfoBar/ContentDialog/Tooltip, and
runtime-tick indeterminate ProgressBar travel. Remaining public-API visual
limits are recorded in §4 rather than claimed as fixed: per-side input border
colors, direct-scene indeterminate animation (no tick event outside the runtime
layer), native Tooltip wrapping, WinUI 3 system accent/Mica/Acrylic/app-window
chrome, and ContentDialog transition animation.

## 6. Component debug names

Diagnostic `Window.DumpTree()` output names every Fluent component root and
every kit-composed child element deterministically and independently of visible
text or locale. No theme, registry or package-global state is involved: names
are derived from the explicit `Kit` namespace and each component's props/options.

- **Root names.** With no override, a component root is named
  `<namespace>.<component>`; the default namespace is `fluent`, producing
  `fluent.button`, `fluent.iconbutton`, `fluent.textbox`, `fluent.tabs`,
  `fluent.dialog`, `fluent.term`, `fluent.contextmenu`, `fluent.view3d`,
  `fluent.mediaview`, `fluent.filelist`, and so on. `Toggle` uses
  `fluent.toggle`; `IconButton` uses `fluent.iconbutton`. A `Kit` created with
  `WithNamespace("acme")` defaults to `acme.<component>`.
- **Explicit override.** The shared `DebugName(name)` option implements every
  Fluent option interface (including `FileListOption`, `TermOption`,
  `RowOption` and `ColumnOption`); every exported props struct carries a matching `DebugName`
  string field and `RuntimePropDebugName` (key 62) propagates it through the
  runtime layer's `debug_name` schema field. An explicit name replaces the root
  name (`settings.save`) and scopes all composed child names (`settings.save.label`,
  `settings.save.icon`); an empty name keeps the default.
- **Composed child pattern.** Child names are `<root>.<suffix>`:

  | Component | Composed child debug names |
  | --- | --- |
  | `Icon` | (none; the standalone native Text node is the icon root) |
  | `Button` | `.content`, `.icon`, `.label`, `.focusring.outer`, `.focusring.inner` (plain `AlignStart` labels compose `.content` + `.label`; default plain labels stay in the core's unnamed native slot) |
  | `IconButton` | `.focusring.outer`, `.focusring.inner` |
  | `TextBox` / `TextArea` | `.underline`, `.invalid-icon` |
  | `Checkbox` | `.overlay`, `.mark` (icon-font mark), `.focusring.outer`, `.focusring.inner` |
  | `Radio` / `Switch` / `Toggle` | `.overlay`, `.focusring.outer`, `.focusring.inner` |
  | `Slider` | `.overlay`, `.focusring.outer`, `.focusring.inner` |
  | `ProgressBar` | `.bleed`, `.track`, `.fill` (determinate) or `.segment` (indeterminate) |
  | `Spinner` | `.overlay` |
  | `Badge` | `.content`, `.icon`, `.label` (content only when icon and label are both present) |
  | `Divider` | `.host` (inset wrapper; returned divider keeps the root name) |
  | `Card` | `.focusring.outer`, `.focusring.inner` (interactive cards) |
  | `Field` | `.label`, `.slot`, `.message` |
  | `InfoBar` | `.texts`, `.title`, `.message`, `.action`, `.icon` or `.icon.circle`/`.icon.inner`, `.dismiss`, `.dismiss.button` |
  | `Tabs` | `.strip`, `.tab[i]`, `.tab[i].header` (closable), `.tab[i].button`, `.tab[i].close`, `.tab[i].close.content`, `.tab[i].close.icon`, `.tab[i].content`, `.tab[i].icon`, `.tab[i].label`, `.tab[i].underline`, `.panel[i]`, `.overflow`, `.overflow.content`, `.overflow.icon`, `.overflow-menu` (hidden Menu root; open popup derives `.overflow-menu.popup`, `.overflow-menu.item[j]`) |
  | `ContentDialog` | `.scrim`, `.content`, `.title`, `.message`, `.body`, `.actions`, `.confirm`, `.cancel` |
  | `FileListView` | `.canvas` |
  | `Term` | (none; the native Term node owns its internal canvas) |
  | `ContextMenu` | (none; the native popup node owns its item rows) |
  | `Menu` | `.popup`, `.list`, `.item[i]`, `.item[i].content`, `.item[i].icon`/`.check`/`.radio`/`.spacer`, `.item[i].label`, `.item[i].accelerator`, `.item[i].chevron`/`.chevron-spacer`, `.separator[i]`, `.separator[i].line`; submenu panels use `.submenu[path]` (for example `.submenu[0]`, `.submenu[0.1]`) with the same child suffixes |
  | `MenuBar` | `.item[i]` (top-level trigger buttons), `.menu[i]` (hidden Menu roots; open popups derive `.menu[i].popup`, `.menu[i].item[j]`, `.menu[i].submenu[path]` and so on) |
  | `CommandBar` | `.item[i]` (action button), `.item[i].content`, `.item[i].icon`, `.item[i].label`, `.item[i].chevron`, `.item[i].menu` (hidden menu action root; open popup derives `.item[i].menu.popup`), `.separator[i]`, `.separator[i].line`, `.overflow` (overflow button), `.overflow.content`, `.overflow.icon`, `.overflow-menu` (hidden overflow Menu root; open popup derives `.overflow-menu.popup`, `.overflow-menu.item[j]`, `.overflow-menu.separator[j]`, `.overflow-menu.submenu[path]`) |
  | `Popover` / `Flyout` | `.surface`, `.content`, `.scrim`, `.arrow`; content children are named by the content builder (for example `pop.apply`) |
  | `NotificationManager` / `Toast` | `.toast[id]` (card), `.toast[id].content`, `.toast[id].icon`, `.toast[id].texts`, `.toast[id].title`, `.toast[id].message`, `.toast[id].action`, `.toast[id].dismiss`, `.toast[id].progress`, `.toast[id].progress.fill`, `.toast[id].timer` |
  | `Drawer` / `OverlayDrawer` | `.panel`, `.scrim`, `.header`, `.header.content`, `.header.title`, `.close`, `.body` (native ScrollArea), `.body.content`, `.footer`, `.footer.content` |
  | `NavigationView` | `.pane`, `.pane.header`, `.pane.toggle`, `.pane.toggle.content`, `.pane.toggle.open`/`.close`, `.pane.title`, `.pane.header-actions`, `.pane.scroll` (native ScrollArea), `.pane.items`, `.group[i].title`, `.group[i].title.label`, `.item[j]`, `.item[j].content`, `.item[j].indicator`, `.item[j].icon`, `.item[j].label`, `.pane.footer`, `.content` |
  | `Breadcrumb` | `.trail`, `.item[i]`, `.item[i].content`, `.item[i].icon`, `.item[i].label`, `.separator[i]`, `.separator[i].icon`/`.text`, `.overflow`, `.overflow.content`, `.overflow.icon`, `.overflow-menu` (hidden Menu root; open popup derives `.overflow-menu.popup`, `.overflow-menu.item[j]`) |
  | `TeachingTip` / `Coachmark` | `.surface`, `.header`, `.icon`, `.title`, `.close`, `.step`, `.body`, `.actions`, `.primary`, `.secondary`, `.arrow` |
  | `TreeView` | `.scroll` (native ScrollArea), `.content`, `.spacer.top`, `.rows`, `.spacer.bottom`, `.row[slot]`, `.row[slot].content`, `.row[slot].indent`, `.row[slot].chevron`, `.row[slot].icon`, `.row[slot].label`, `.row[slot].spacer`, `.row[slot].badge`, `.row[slot].badge.text`; `slot` is the rendered virtual row slot (0 is the first rendered row, not a stable node index) |
  | `DataGrid` | `.header`, `.header.cell[col]`, `.header.cell[col].content`, `.header.cell[col].label`, `.header.cell[col].sort`, `.header.cell[col].resize`, `.header.cell[col].filter`, `.header.cell[col].filter.button`, `.scroll` (native ScrollArea), `.hscroll` (native horizontal ScrollBar, hidden when no overflow), `.content`, `.spacer.top`, `.rows`, `.spacer.bottom`, `.row[slot]`, `.row[slot].cell[col]`, `.row[slot].cell[col].content`, `.row[slot].cell[col].label`, `.empty`, `.empty.text`, `.loading`, `.loading.content`, `.loading.spinner`, `.loading.text`, `.filter[col]` (hidden Popover root; open popup derives `.filter[col].surface`, `.filter[col].content`, `.filter[col].input`, `.filter[col].clear`), `.editor`, `.editor.input` (while editing); `slot` is the rendered virtual row slot |
  | `ScrollArea` | (root only; native scroll indicators are core-internal) |
  | `ScrollBar` | (root only; native track/thumb indicators are core-internal) |
  | `View3D` | (none; the native View3D node owns its viewport child) |
  | `MediaView` | (none; the native MediaView node owns its internal canvas) |

- **Canvas overlay hosts.** The public `go-wenyi` `Canvas` type has no
  debug-name setter (`Element.SetDebugName` is the only public setter). Each
  kit-created Canvas is therefore hosted in a named paint-only wrapper container
  (`.overlay`, `.invalid-icon`, `.canvas`) with identical geometry, so the tree
  exposes a stable named node for the overlay while the Canvas child remains an
  unnamed paint-only leaf. The wrappers are absolute or fill-sized like their
  prior Canvas nodes and are covered by the pixel, geometry and occlusion tests.
- **Core-internal nodes.** Nodes created internally by native controls (for
  example the native Input/Checkbox/Button label text nodes) are owned by the
  wenyi core and remain unnamed because the public API does not expose those
  internal element handles. The Fluent component root and every child element
  the kit itself composes are named.
- **No behavior impact.** Debug names only set `WY_PROP_DEBUG_NAME` metadata;
  they do not participate in layout, style, painting, hit testing, focus,
  keyboard/IME, accessibility or events. `debugname_test.go` verifies the
  default and explicit names in committed `Window.DumpTree()` output for all
  components, registry props and all 23 runtime definitions.
