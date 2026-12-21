# go-wenyi-fluent

A modern **WinUI 3 / Microsoft Fluent 2** component kit for
[`github.com/dingtongbin/go-wenyi/pkg/wenyi`](https://github.com/dingtongbin/go-wenyi),
the public Go binding for the wenyi GUI runtime. It is a standalone, independent Go module
(`github.com/dingtongbin/go-wenyi-fluent`, package `fluent` at `pkg/fluent`,
imported as `github.com/dingtongbin/go-wenyi-fluent/pkg/fluent`) built **only**
on the public Go API of `go-wenyi`.

The design target is **Windows 11 WinUI 3 built on Fluent 2**: official
Fluent 2 color tokens ([`microsoft/fluentui`](https://github.com/microsoft/fluentui)
`@fluentui/tokens@1.0.0-alpha.25`, token sources at commit
`ec1e636931db09cf6e2138af77e8f6835ce9bc2e`, retrieved 2026-12-19), official
Windows 11 WinUI 3 theme resource colors
([`microsoft/microsoft-ui-xaml`](https://github.com/microsoft/microsoft-ui-xaml),
commit `1e1fac1ad0e21fcfe76effc7b2cfe8fc3d3738d9`, retrieved 2026-12-19) for
surfaces, chrome, focus and InfoBar severity brushes, WinUI 3 control geometry
(24/32/40 control ramp, 20px medium check/radio indicators, 40×20 switches,
Segoe Fluent Icons glyphs), Segoe UI Variable typography, and shared control
recipes for geometry and visual states. Exact token values, metric sources and
public-ABI fidelity notes are recorded in
[`docs/fluent-design.md`](docs/fluent-design.md).

- **No `Theme` type, theme switching API, ambient palette, ambient design,
  global registry or global mutable state.** Everything a component needs is
  derived from an explicit per-`Kit` `Design` value (palette + metrics + icon
  map + font preferences). Callers can copy `WinUIDesign(palette)`, adjust
  metrics, and create a locally customized Kit with `WithDesign`.
- **Shared design mechanism, not per-component magic numbers.** Every control
  resolves its height, padding, radius, typography role, icon size, gaps and
  state colors from the `Design` metrics and control recipes
  (`ButtonRecipe`, `InputRecipe`, `TabRecipe`, `ChoiceRecipe`,
  `SwitchRecipe`). Same-size Buttons, TextBoxes, Checkboxes, Radios, Switches
  and Sliders share the exact 24/32/40px height ramp.
- **Real Windows system icon glyphs with a bundled vector fallback.** Icons
  resolve to Segoe Fluent Icons (`SegoeIcons.ttf`, Windows 11) or Segoe MDL2
  Assets (`segmdl2.ttf`) when available; no Microsoft font binary is bundled.
  When no PUA icon font loads (or `Design.Icons.UseVectors` is set), named
  icons render an original Apache-2.0 bundled vector subset through
  `Design.Icons.Vectors` on a paint-only Canvas at the requested size/color;
  missing glyphs and disabled vector maps fall back deterministically to
  Unicode symbols, and checkbox marks fall back to vector drawing. Apps can
  override the vector/glyph/symbol provider per Kit through `Design.Icons`.
- **Typography.** Regular text prefers Segoe UI Variable (`SegUIVar.ttf`) with
  static Segoe UI (`segoeui.ttf`, `seguisb.ttf`, `segoeuib.ttf`) as the
  weight/fallback chain; official Fluent line heights are preserved so text and
  icons center optically inside fixed control heights.
- Every interaction stays on native wenyi controls (hit testing, focus,
  keyboard, IME, accessibility). Paint-only Canvas overlays and child
  containers are used only where the public core cannot express Fluent accent
  indicators directly. Kit-owned `ScrollArea`/`ScrollBar` surfaces use explicit
  per-Kit Fluent scrollbar tokens (track/thumb/hover/pressed, thickness/radius)
  applied through public wenyi properties; raw wenyi scroll surfaces can opt in
  with `Kit.ApplyScrollbarStyle`.
- Pure Go, `CGO_ENABLED=0`, dynamic loading handled by `go-wenyi`
  (`purego`).

## Repository layout

```text
pkg/fluent/                   public package fluent (design, components, runtime, tests and fixtures)
examples/fluent-gallery/      runtime-driven Windows 11 Fluent 2 gallery demo
docs/                         Fluent 2 design research and gallery documentation
.github/                      issue/PR templates, review routing and dependency updates
```

`pkg/fluent/testdata/` holds the resolved Fluent 2 / WinUI 3 reference fixtures
and committed golden screenshot baselines used by package tests; the repository
root stays limited to module metadata, community documents, documentation,
examples and the public package directory. Golden suite policy, tolerance and
refresh instructions are in [`docs/golden-tests.md`](docs/golden-tests.md).

## Design sources

| Source | What was adopted |
| --- | --- |
| `microsoft/fluentui` `packages/tokens/src` (`global/*`, `alias/*`, `themes/web/*`, `utils/shadows.ts`) via the resolved `webLightTheme` / `webDarkTheme` reference | 187 palette color tokens in `Palette`; official radii `0/2/4/6/8/12/16/24/32/40` + circular; spacing `2/4/6/8/10/12/16/20/24/32`; strokes `1/2/3/4px`; font sizes and line heights; 17 typography roles; `shadow2`–`shadow64` |
| `microsoft/microsoft-ui-xaml` WinUI 3 resource dictionaries (`Common_themeresources_any.xaml`, `ContentDialog_themeresources.xaml`, `ToolTip_themeresources.xaml`, `InfoBar_themeresources.xaml` + `InfoBar.xaml`) at commit `1e1fac1ad0e21fcfe76effc7b2cfe8fc3d3738d9` | `Palette.WinUI()` explicit light/dark resource colors (text fills, layers, card fills/strokes, solid backgrounds, control fills/strokes, focus strokes, InfoBar severity backgrounds/icons verified in `pkg/fluent/testdata/winui3_resources_ref.json`); WinUI 3 InfoBar 48px min-height/chrome with 16px layered `F136` + `F13F`/`F13E`/`F13C`/`F13D` icons; ContentDialog `SolidBackgroundFillColorBase` + `LayerFillColorAlt` content layer + equal-width Primary-left/Secondary-right command space (max width 548); Tooltip 320px max width, 9/6/9/8 padding and `SurfaceStrokeColorFlyout` border; 2px outer + 1px inner double focus ring composition |
| `packages/react-components/react-button` `useButtonStyles.styles.ts` | Button heights 24/32/40, min-widths 64/96/96, paddings, radius 4, icon sizes 16/20/24, icon gaps 4/6/6, primary/secondary/subtle/outline/transparent state colors, disabled styles |
| `react-input`, `react-textarea` | Input heights 24/32/40, padding 8/12/18; TextArea min heights 40/52/64, max 200/260/320, padding 4/8, 6/12, 8/14; outline, invalid, focused accent outline and 2px bottom focus underline |
| `react-checkbox`, `react-radio`, `react-switch`, `react-slider` | Shared 24/32/40 control rows; WinUI 3 16/20/24 check/radio indicators; 40×20 medium and 32×16 small switches with 18/14px inset thumbs; 4/2px slider rails with 20/16/24px ringed thumbs; rail progress ends exactly at the thumb center |
| `react-progress`, `react-spinner`, `react-badge` | 2/4px progress bars with brand/error/warning/success tones; 16–44px spinner arcs with 2/3/4px strokes; badge sizes 16/20/24/32 and filled/ghost/outline/tint looks |
| `react-card`, `react-dialog`, `react-tabs`, `react-divider`, `react-field`, `react-tooltip` | Card 8/12/16 padding and 2/4/6 radii, appearance surfaces and shadow4→shadow8 hover; Dialog 480/548 width, 24px padding, radius 8, shadow64, Subtitle1 title, Body1 message (WinUI 3 content layer + equal-width command space); Tabs underline indicators with selected semibold labels; Divider colors/inset; Field label/hint/error; Tooltip radius 4, Caption1, WinUI 3 320px max width / 9/6/9/8 padding / flyout border |
| WinUI 3 InfoBar / Fluent `react-message-bar` | WinUI 3 severity surfaces (`SystemFillColor*Background`) with 1px `CardStrokeColorDefault` border, 4px radius, 48px minimum height, 16px layered filled severity icon (`F136` circle + inverse inner glyph, deterministic outline fallback), Body1Strong title + Body1 primary-ink message that grows to wrap (stacked by default; optional responsive inline horizontal title/message mode with narrow-width stacked fallback), custom action slot before the 28px subtle dismiss IconButton in focus order (WinUI 3 template, not a line-for-line Fluent `MessageBar` port) |
| Microsoft Segoe Fluent Icons glyph table; Segoe UI Variable | Official PUA icon mapping with Segoe MDL2 Assets / Segoe UI Symbol fallback tiers and deterministic Unicode fallback; text prefers `SegUIVar.ttf` with static Segoe UI fallback |

`InfoBar` follows the WinUI 3 InfoBar template resources (severity surfaces and
layered filled glyphs via `Palette.WinUI()`, with the palette brand accent
standing in for the unexposed system accent color; documented in the design
notes).

## Requirements and staging the wenyi DLLs

- Go 1.25+ (module requires `go 1.25.0` because `go-wenyi` does), Windows amd64
  for this local milestone; no cgo.
- `go.mod` uses the concurrent local binding through:

  ```go.mod
  require github.com/dingtongbin/go-wenyi v0.0.0
  replace github.com/dingtongbin/go-wenyi => ../go-wenyi
  ```

- The wenyi shared library and its dependency must be discoverable by
  `go-wenyi`. On this host they live in `D:\code\wenyi\build\shared`:
  `libwenyi.dll`, `SDL3.dll`, `libfreetype-6.dll`, `libharfbuzz-0.dll`.

  Set the environment for commands:

  ```powershell
  $env:CGO_ENABLED = "0"
  $env:WENYI_LIBRARY = "D:\code\wenyi\build\shared\libwenyi.dll"
  $env:PATH = "D:\code\wenyi\build\shared;" + $env:PATH
  ```

  Alternatively stage `libwenyi.dll` and `SDL3.dll` into an ignored `bin/`
  directory (`WENYI_ROOT` or `LibraryPath` resolution in `go-wenyi`), or pass
  `wenyi.AppOptions{LibraryPath: ...}`.

- Fonts: text resolves through an explicit per-Kit chain: app-supplied
  `FontSource` entries (in-memory bytes via `App.LoadFontBytes` or explicit
  paths, no temporary files) first, then configured/system files
  (`SegUIVar.ttf` / `segoeui.ttf` / `seguisb.ttf` / `segoeuib.ttf` on Windows)
  in `WithFontDir` or platform font directories, then platform UI fallbacks
  (macOS `SFNS.ttf`/`Helvetica`, Linux `DejaVu Sans`/`Liberation Sans`/
  `Noto Sans`, Android `Roboto`, HarmonyOS `HarmonyOS Sans`), then wenyi's
  default font. Missing weights fall back to the next lighter loaded face
  (bold → semibold → regular → default) while keeping the official role line
  boxes. Icons try `SegoeIcons.ttf` (Segoe Fluent Icons), then `segmdl2.ttf`
  (Segoe MDL2 Assets), then `seguisym.ttf` (Segoe UI Symbol); when no PUA icon
  font loads, the bundled original vector subset renders on a Canvas (with
  deterministic Unicode symbols only for missing vector geometry) / vector
  checkbox marks. No Microsoft font binaries or third-party icon assets are
  committed to this repository; the bundled vector subset is original
  Apache-2.0 work (see `NOTICE`). Apps can bundle license-compatible open fonts
  with `WithFontSource` or `Design.Fonts` sources.

## Installation and usage

```go
package main

import (
    "github.com/dingtongbin/go-wenyi/pkg/wenyi"
    fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
)

func main() {
    app, err := wenyi.NewApp(wenyi.AppOptions{Width: 1200, Height: 840})
    if err != nil { panic(err) }
    defer app.Close()

    // Explicit palette and fonts for this App. There is no global theme.
    kit := fluent.New(fluent.WithPalette(fluent.LightPalette()))
    if err := app.Use(kit); err != nil { panic(err) } // registers fluent.*

    win, err := app.NewWindow(wenyi.WindowOptions{Title: "My app", Width: 1200, Height: 840, Show: true})
    if err != nil { panic(err) }

    p := kit.Palette()
    _ = win.Root().SetStyle(wenyi.NewStyle().
        Display(wenyi.DisplayColumn).WidthPercent(100).HeightPercent(100).
        Background(p.Background2).Padding(24).Gap(16))

    card := kit.Card(win.Root(), fluent.CardFilled, fluent.SizeMedium, fluent.Gap(12))
    kit.Text(card, "Settings", fluent.Title3)
    kit.Text(card, "This card uses official Fluent 2 tokens.", fluent.Body1)

    row := kit.Row(card, fluent.Gap(8))
    kit.Button(row, "Save", fluent.ButtonPrimary, fluent.OnClick(func(*wenyi.Element) {
        // handle save
    }))
    kit.Button(row, "Cancel", fluent.ButtonSecondary)
    kit.Checkbox(card, "Enable notifications", true)
    kit.Switch(card, "Compact mode", false)
    kit.ProgressBar(card, 0.62, fluent.Width(320))

    // Registered component lookup and creation:
    if _, ok := app.ComponentDef("fluent.button"); ok {
        el, _ := app.CreateComponent("fluent.button", card, fluent.ButtonProps{
            Label: "Created from registry", Appearance: fluent.ButtonOutline,
        })
        _ = el
    }

    _ = win.Commit(true)
    _ = win.Run(wenyi.RunOptions{})
}
```

`Kit` implements `wenyi.Kit`:

- `New(options ...Option) *Kit` — default namespace `"fluent"`, explicit
  `WinUIDesign(LightPalette())`, and system font directory.
- `WithNamespace(string)`, `WithPalette(Palette)`, `WithDesign(Design)`,
  `WithFontDir(string)` options; `Name()`, `Namespace()`, `Palette()`,
  `IsDark()`, `Design()`.
- `Install(app *wenyi.App) error` — loads configured Segoe UI Variable / Segoe
  UI and icon fonts into that App and registers the 69 namespaced scene-factory
  component definitions through `app.RegisterComponent`; fails before registering
  anything if a component name already exists. `app.Use(kit)` wraps this with
  per-App duplicate kit checks and rollback.
- `WithPalette(p Palette) *Kit` — derived Kit with a different explicit
  palette while retaining metrics, icons and App fonts; the original Kit is
  unchanged and no global state is touched.
- `WithDesign(d Design) *Kit` — derived Kit with an explicit copied Design.
- `LoadedFontVariants() []string` — variants loaded during the latest install
  (for example `regular=SegUIVar.ttf`, `semibold=seguisb.ttf`,
  `bold=segoeuib.ttf`, `icons=SegoeIcons.ttf`), or `regular=segoeui.ttf` when
  only static Segoe UI is present.
- `LoadedIconFont() string` — the loaded system icon font file name
  (`SegoeIcons.ttf`, `segmdl2.ttf` or `seguisym.ttf`), or `""` when icons use
  the deterministic fallback.
- `ResolvedIconText(icon string) string` — deterministic fallback text for an
  icon without an installed App (diagnostic helper).

Light and dark palettes are value factories: `LightPalette()` returns
`webLightTheme` values (`BrandBackground #0F6CBD`, background `#FFFFFF`,
foreground `#242424`, …) and `DarkPalette()` returns `webDarkTheme` values
(`BrandBackground #115EA3`, `CompoundBrandBackground #479EF5`, background
`#292929`, …). Passing a modified palette copy to `WithPalette` changes only
that Kit and the components it creates. `HighContrastPalette()` returns an
explicit high-contrast value (opaque black surfaces, white ink and borders,
yellow brand/focus accent, bright success/warning/danger states) and
`HighContrastPaletteFromSystem(theme)` maps fixed `wenyi.SystemTheme`
high-contrast color facts into the same explicit value; `HighContrastDesign()`
wraps the default high-contrast palette in `WinUIDesign`. All are pure values
with no ambient theme.

## Design-system mechanism

The kit is driven by one explicit value, `Design`, owned by each `Kit`:

```go
design := fluent.WinUIDesign(fluent.LightPalette()) // palette + WinUI 3 metrics + icons + fonts
design.Metrics.Button.Sizes.Medium.Height = 36       // optional local adjustment
design.Metrics.Input.Sizes.Medium.Height = 36        // keep matching controls aligned
kit := fluent.New(fluent.WithDesign(design))
```

- `Design{Palette, Metrics, Icons, Fonts}` is a value copied into the Kit
  (`WithDesign`, `Kit.WithDesign`, `Kit.Design`); there is no ambient or global
  design, and no `Theme` abstraction.
- `Metrics` (`WinUIMetrics()`) centralizes the shared ramps: 24/32/40 control
  sizes, paddings, radii, typography roles/line boxes, 16/20/24 icon sizes,
  focus ring width, choice indicator sizes, switch tracks/thumbs, slider
  rails/thumbs, progress/spinner/badge/card/tabs/field/infobar/dialog/tooltip
  recipes and elevation levels. Explicit density profiles are value recipes on
  the same Metrics: `ComfortableDensity` (the default 24/32/40 ramp, 28/32/36
  ListView rows, 240px default viewport) and `CompactDensity` (24/28/32 control
  ramp, 14/16/20 icons, 6/8/10 button paddings, 24/28/32 ListView rows and
  200px viewport, 24/36/44 tabs, 16/20/24/28 badges, 420px default dialog
  width, 40px InfoBar minimum, 6/8/12 card padding). `WithDensity(density)`
  sets the Kit option, `Design.WithDensity`/`Kit.WithDensity` return derived
  values and `MetricsForDensity`/`CompactMetrics`/`ComfortableMetrics` resolve
  the full explicit Metrics; palette, icons, fonts and appearance are preserved
  and existing default metrics are unchanged.
- `ControlRecipe` / `ControlStates` (`Design.ButtonRecipe`, `InputRecipe`,
  `TabRecipe`, `ChoiceRecipe`, `SwitchRecipe`) resolve each component's
  geometry and its rest/hover/pressed/disabled/focus/invalid colors from the
  palette, so components share one geometry and state vocabulary. Focus visuals
  compose the WinUI 3 2px outer `colorStrokeFocus2` + 1px inner
  `colorStrokeFocus1` double ring as a hidden paint-only overlay toggled by
  native focus events; focus keeps the resting border width so layout and
  labels never shift.
- `Palette.WinUI()` returns the explicit Windows 11 WinUI 3 resource colors for
  the palette's light or dark dictionary (surface layers, card strokes, solid
  backgrounds, control fills/strokes, focus strokes, InfoBar severity
  backgrounds/icons). It is a pure value derived from `Palette.Dark`; there is
  no ambient theme or system lookup. WinUI 3's user-configurable system accent
  is approximated by the explicit palette brand accent.
- `IconSet` maps canonical `IconName` constants (for example `IconAdd`,
  `IconEdit`, `IconDelete`, `IconMore`, `IconRefresh`, `IconDismiss`,
  `IconInfo`, `IconWarning`, `IconError`, `IconSettings`, `IconSearch`,
  `IconChevronDown`) to official Segoe Fluent Icons code points with
  deterministic symbol fallbacks, and to the original bundled vector subset in
  `Vectors` (24×24 `IconVector` polyline/fill paths) used when no PUA icon font
  loads or `UseVectors` is true. Apps can replace or extend `Glyphs`,
  `FilledGlyphs`, `Symbols`, `FilledSymbols` and `Vectors` per Kit through
  `Design.Icons`; a non-nil empty `Vectors` map disables bundled vectors.
  `Icon(...)` also accepts legacy symbols (`"＋"`, `"✎"`, `"⋯"`, `"↻"`, `"◐"`,
  `"✕"`, `"⌫"`) and literal text.
- `FontSpec` lists explicit `FontSource` entries (bytes loaded through
  `App.LoadFontBytes` or paths loaded through `App.LoadFontFile`) and the
  system/platform font file preference lists tried during `Install`;
  `WithFontSource(weight, source)` appends an explicit source per weight.
  `Typography` exposes the 17 official Fluent roles and line heights, which
  stay fixed even when a weight face is missing and falls back to the next
  lighter loaded face.

`Palette` and `Design` values are isolated per Kit; two Kits with different
palettes, metrics or namespaces can coexist in one App and render independently.
`Palette.ScrollbarColors()` maps the explicit light/dark Fluent scrollbar
tokens (track `Background3`, thumb `ScrollbarOverlay`, hover/pressed
`StrokeAccessibleHover`/`StrokeAccessiblePressed`), and
`Design.Metrics.Scrollbar` carries comfortable 12/6px and compact 10/5px
thickness/radius values. `Kit.ScrollArea`/`Kit.ScrollBar` and kit-owned
scrolling surfaces apply them through the public wenyi scrollbar color,
thickness and radius properties; `Kit.ApplyScrollbarStyle` applies the same
recipe to raw wenyi ScrollArea/ScrollBar elements.

### System appearance mapping (explicit, app-owned refresh)

`go-wenyi` exposes OS appearance facts as `wenyi.SystemTheme`
(`PlatformInfo().SystemTheme`). The kit maps those values without any global
state or automatic theme switching:

- `PaletteFromSystem(theme)` selects `HighContrastPaletteFromSystem(theme)` when
  `SystemFlagHighContrast` is set, otherwise `LightPalette()`/`DarkPalette()`
  from `ColorScheme` (unknown scheme falls back to background luminance or
  light), and maps a non-zero `theme.Accent` into the brand ramp with
  deterministic sRGB blends.
- `DesignFromSystem(theme)` returns `WinUIDesign(PaletteFromSystem(theme))` with
  `Design.Appearance` preserving the color scheme, flags, accent/system colors,
  `HighContrast` and `ReducedMotion` booleans.
- `Kit.Appearance()`, `Kit.HighContrast()` and `Kit.ReducedMotion()` expose the
  explicit snapshot to consumers; the caller remains responsible for choosing
  and installing a Kit.

The app owns refresh on `wenyi.WindowEventThemeChanged`: query
`app.PlatformInfo()`, derive a new Design/Kit value and swap the explicit kit
used to build or rebuild content. No ambient theme, system lookup or
package-global state is added.

```go
theme := wenyi.SystemTheme{}
if info, err := app.PlatformInfo(); err == nil {
    theme = info.SystemTheme
}
current := fluent.New(fluent.WithDesign(fluent.DesignFromSystem(theme)))

win, err := app.NewWindow(wenyi.WindowOptions{
    Title: "My app", Width: 1200, Height: 840, Show: true,
    OnEvent: func(ev wenyi.WindowEvent) {
        if ev.Type != wenyi.WindowEventThemeChanged {
            return
        }
        info, err := app.PlatformInfo()
        if err != nil {
            return
        }
        // App-owned refresh: derive an explicit Kit value and rebuild with it.
        current = current.WithDesign(fluent.DesignFromSystem(info.SystemTheme))
        rebuildContentWith(current) // caller-owned rebuild; no global state
    },
})
if err != nil {
    panic(err)
}
_ = win
```

## Runtime composition layer

`Kit.InstallRuntime(app)` registers the Fluent components on the native
`wenyi_app.h` application runtime (`app.Runtime().Components()`) and returns a
`*fluent.RuntimeComponents` coarse facade. The legacy scene factories from
`Kit.Install` / `app.Use` stay unchanged; the runtime layer is additive.

- **Runtime component definitions.** 23 definitions are registered with
  `wenyi.Runtime.Components().RegisterDefinition` using deterministic
  `<namespace>.runtime/v1` IDs and props/state/slot schemas:
  `text`, `button`, `iconbutton`, `textbox`, `textarea`, `checkbox`, `radio`,
  `switch`, `toggle`, `slider`, `progressbar`, `spinner`, `badge`, `divider`,
  `card`, `surface`, `row`, `column`, `field`, `infobar`, `tabs`, `dialog` and
  `tooltip`. Builders receive `ComponentBuildContext`, compose native base
  components with the Kit's recipes/icons/fonts, and expose stable prop keys
  (`RuntimePropText`, `RuntimePropLabel`, `RuntimePropValue`,
  `RuntimePropChecked`, `RuntimePropProgress`, `RuntimePropOpen`, …). The 23
  definitions above are the runtime-definition table; `Kit.Term`,
  `Kit.ContextMenu`, `Kit.View3D` and `Kit.MediaView` and their registered
  scene factories (`fluent.term`, `fluent.contextmenu`, `fluent.view3d`,
  `fluent.mediaview`) are available alongside them without changing the
  runtime definition table.
- **Update policies.** Structural definitions (`text`, `button`, `iconbutton`,
  `badge`, `divider`, `card`, `surface`, `row`, `column`, `field`, `infobar`,
  `tabs`, `tooltip`) use `ComponentUpdateRebuild`: a batch `SetProps` rebuilds
  the bounded subtree. Bind-first controls (`textbox`, `textarea`, `checkbox`,
  `radio`, `switch`, `toggle`, `slider`, `progressbar`, `spinner`, `dialog`)
  use `ComponentUpdateBindOnly`: initial props build the native control and
  reactive updates go through native property bindings; explicit
  `RequestRebuild` is still available. Avoid mixing `SetProps` rebuilds with
  active bindings on the same component root.
- **Coarse helpers.** Typed constructors mirror the direct Kit API and accept
  the same option types: `rc.Text`, `rc.Button`, `rc.IconButton`, `rc.TextBox`,
  `rc.TextArea`, `rc.Checkbox`, `rc.Radio`, `rc.Switch`, `rc.Toggle`,
  `rc.Slider`, `rc.ProgressBar`, `rc.Spinner`, `rc.Badge`, `rc.Divider`,
  `rc.Card`, `rc.Surface`, `rc.Row`, `rc.Column`, `rc.Field`, `rc.InfoBar`,
  `rc.Tabs`, `rc.Dialog`, `rc.Tooltip`. `rc.CreateOn` creates from raw
  `[]AppValue` plus `RuntimeHandlers`; `rc.UpdateProps` / `rc.SetProps` apply
  one batch `ComponentSetProps`; `rc.ReconcileChildren` applies one batch
  `ReconcileChildren` with retained keyed identities and new-key handlers in
  creation order; `rc.Destroy`, `rc.Root`, `rc.Tick` and `rc.SelectTab` cover
  coarse lifecycle/animation/controller actions. `rc.Tick(inst, dt)` advances
  native Spinner rotation and indeterminate ProgressBar segment travel with one
  coarse call per frame (no per-property Go writes).
- **Handlers and local state.** Go callbacks live in `RuntimeHandlers`
  (`OnClick`, `OnChange`, `OnTextChange`, `OnValueChange`, `OnTabSelect`,
  `OnDismiss`, `OnConfirm`, `OnCancel`, `Tabs`, `Control`, `DialogBody`,
  `Anchor`). Callback fields are read dynamically from native events;
  configuration fields are snapshotted at build time (`RequestRebuild` after
  `SetHandlers` changes them). `RuntimeStateTabIndex` and
  `RuntimeStateDialogOpen` are schema-declared local-state keys; Tabs keeps its
  selected index across rebuilds and Dialog records native open/close
  lifecycle events. `RuntimeContextDialog` is provided as `true` by Dialog
  instances for descendant definitions using `RequireContext`; Card and Dialog
  declare named slots (`RuntimeSlotHeader/Body/Footer`, `RuntimeSlotBody/Actions`).
- **Native Store bindings.** `rc.BindSlice(inst, prop, slice, key, flags)` and
  `rc.BindSelector(inst, prop, selector, flags)` bind a store slice or lazy
  selector directly to a native property of the instance root (for example
  `PropText`, `PropVisible`, `PropChecked`, `PropValue`, `PropProgress`,
  `PropOpen`). Updates happen inside native C++ store commits, not in Go
  property loops.
- **Lifecycle cleanup.** Every runtime instance gets a zero-dependency cleanup
  effect that removes its Go metadata when destroyed by `Destroy`, keyed
  reconciliation, parent destruction, page disposal or `App.Close`.
  `RuntimeComponents.Stats()` counts coarse layer operations (`Builds`,
  `SetProps`, `ReconcileChildren`, `BindSlice`, `BindSelector`, `Ticks`,
  `Callbacks`) for audits; it is diagnostic only, not a state graph.

```go
rc, err := kit.InstallRuntime(app) // explicit per-App runtime definitions
if err != nil { panic(err) }
col := win.Root()
row, _ := rc.Row(col, 0, fluent.Gap(8), fluent.AlignItems(wenyi.AlignCenter))
rowRoot, _ := rc.Root(row)
box, _ := rc.TextBox(rowRoot, 0, "Ada", fluent.Placeholder("Name"))
slice, _ := app.Runtime().Store().CreateSlice(/* ... */)
_, _ = rc.BindSlice(box, wenyi.PropText, slice, nameKey, 0)
save, _ := rc.Button(rowRoot, 0, "Save", fluent.ButtonPrimary,
    fluent.OnClick(func(*wenyi.Element) { /* coarse action */ }))
_ = save
```

## Components

Direct typed methods are the primary API; the same component types are also
registered under `<namespace>.<component>` and accept the corresponding props
struct (value or pointer) through `App.CreateComponent`.

| Direct method (examples) | Registry name | Props type for registry |
| --- | --- | --- |
| `k.Icon(parent, icon, opts...)` | `fluent.icon` | `IconProps` |
| `k.Text(parent, text, opts...)` | `fluent.text` | `TextProps` |
| `k.Button(parent, label, opts...)`, `k.IconButton(parent, icon, opts...)` | `fluent.button` | `ButtonProps` |
| `k.ToggleButton(parent, label, opts...)` | `fluent.togglebutton` | `ToggleButtonProps` |
| `k.MenuButton(parent, label, opts...)` | `fluent.menubutton` | `MenuButtonProps` |
| `k.SplitButton(parent, label, opts...)` | `fluent.splitbutton` | `SplitButtonProps` |
| `k.CompoundButton(parent, label, secondary, opts...)` | `fluent.compoundbutton` | `CompoundButtonProps` |
| `k.HyperlinkButton(parent, label, opts...)` | `fluent.hyperlinkbutton` | `HyperlinkButtonProps` |
| `k.Dropdown(parent, opts...)` | `fluent.dropdown` | `DropdownProps` |
| `k.Combobox(parent, opts...)` | `fluent.combobox` | `ComboboxProps` |
| `k.Calendar(parent, opts...)` | `fluent.calendar` | `CalendarProps` |
| `k.DatePicker(parent, opts...)` | `fluent.datepicker` | `DatePickerProps` |
| `k.TimePicker(parent, opts...)` | `fluent.timepicker` | `TimePickerProps` |
| `k.ColorPicker(parent, opts...)` | `fluent.colorpicker` | `ColorPickerProps` |
| `k.TagPicker(parent, opts...)` | `fluent.tagpicker` | `TagPickerProps` |
| `k.PeoplePicker(parent, opts...)` | `fluent.peoplepicker` | `PeoplePickerProps` (alias of `TagPickerProps`) |
| `k.TextBox(parent, value, opts...)` | `fluent.textbox` | `TextBoxProps` |
| `k.SearchBox(parent, value, opts...)` | `fluent.searchbox` | `SearchBoxProps` |
| `k.NumberBox(parent, value, opts...)` | `fluent.numberbox` | `NumberBoxProps` |
| `k.Rating(parent, value, opts...)` | `fluent.rating` | `RatingProps` |
| `k.Tag(parent, label, opts...)` | `fluent.tag` | `TagProps` |
| `k.Avatar(parent, name, opts...)` | `fluent.avatar` | `AvatarProps` |
| `k.PresenceBadge(parent, state, opts...)` | `fluent.presence` | `PresenceProps` |
| `k.Persona(parent, name, secondary, opts...)` | `fluent.persona` | `PersonaProps` |
| `k.Skeleton(parent, opts...)` | `fluent.skeleton` | `SkeletonProps` |
| `k.Expander(parent, header, opts...)` | `fluent.expander` | `ExpanderProps` |
| `k.Accordion(parent, items, opts...)` | `fluent.accordion` | `AccordionProps` |
| `k.Pagination(parent, opts...)` | `fluent.pagination` | `PaginationProps` |
| `k.TextArea(parent, value, opts...)` | `fluent.textarea` | `TextAreaProps` |
| `k.Checkbox(parent, label, checked, opts...)` | `fluent.checkbox` | `CheckboxProps` |
| `k.Radio(parent, label, checked, opts...)` | `fluent.radio` | `RadioProps` |
| `k.Switch(parent, label, checked, opts...)`, `k.Toggle(...)` | `fluent.switch`, `fluent.toggle` | `SwitchProps` |
| `k.Slider(parent, value, opts...)` | `fluent.slider` | `SliderProps` |
| `k.ProgressBar(parent, progress, opts...)` | `fluent.progressbar` | `ProgressBarProps` |
| `k.Spinner(parent, opts...)` | `fluent.spinner` | `SpinnerProps` |
| `k.Badge(parent, text, opts...)` | `fluent.badge` | `BadgeProps` |
| `k.Divider(parent, opts...)` | `fluent.divider` | `DividerProps` |
| `k.Card(parent, opts...)` | `fluent.card` | `CardProps` |
| `k.Surface(parent, opts...)` | `fluent.surface` | `SurfaceProps` |
| `k.Row(parent, opts...)` | `fluent.row` | `StackProps` |
| `k.Column(parent, opts...)` | `fluent.column` | `StackProps` |
| `k.Field(parent, label, control, opts...)` | `fluent.field` | `FieldProps` |
| `k.ListView(parent, opts...)` | `fluent.listview` | `ListViewProps` |
| `k.InfoBar(parent, title, message, opts...)` | `fluent.infobar` | `InfoBarProps` |
| `k.Tabs(parent, items, opts...)` | `fluent.tabs` | `TabsProps` |
| `k.ContentDialog(parent, title, message, opts...)` | `fluent.dialog` | `DialogProps` |
| `k.Tooltip(parent, text, opts...)` | `fluent.tooltip` | `TooltipProps` |
| `k.Term(parent, opts...)` | `fluent.term` | `TermProps` |
| `k.ContextMenu(parent, opts...)` | `fluent.contextmenu` | `ContextMenuProps` |
| `k.Menu(parent, opts...)` | `fluent.menu` | `MenuProps` |
| `k.MenuBar(parent, opts...)` | `fluent.menubar` | `MenuBarProps` |
| `k.CommandBar(parent, opts...)` | `fluent.commandbar` | `CommandBarProps` |
| `k.Popover(parent, opts...)` | `fluent.popover` | `PopoverProps` |
| `k.Flyout(parent, opts...)` | `fluent.flyout` | `FlyoutProps` (alias of `PopoverProps`) |
| `k.NotificationManager(parent, opts...)` | `fluent.notificationmanager` | `NotificationManagerProps` |
| `k.Toast(parent, opts...)` | `fluent.toast` | `ToastProps` (alias of `NotificationManagerProps`) |
| `k.Drawer(parent, opts...)` | `fluent.drawer` | `DrawerProps` |
| `k.OverlayDrawer(parent, opts...)` | `fluent.overlaydrawer` | `OverlayDrawerProps` (alias of `DrawerProps`) |
| `k.NavigationView(parent, opts...)` | `fluent.navigationview` | `NavigationViewProps` |
| `k.Breadcrumb(parent, opts...)` | `fluent.breadcrumb` | `BreadcrumbProps` |
| `k.TeachingTip(parent, opts...)` | `fluent.teachingtip` | `TeachingTipProps` |
| `k.Coachmark(parent, opts...)` | `fluent.coachmark` | `CoachmarkProps` (alias of `TeachingTipProps`) |
| `k.TreeView(parent, opts...)` | `fluent.treeview` | `TreeViewProps` |
| `k.DataGrid(parent, opts...)` | `fluent.datagrid` | `DataGridProps` |
| `k.View3D(parent, opts...)` | `fluent.view3d` | `View3DProps` |
| `k.MediaView(parent, opts...)` | `fluent.mediaview` | `MediaViewProps` |

Key options (all explicit value types implementing the relevant option
interfaces):

- Shared: `SizeSmall` / `SizeMedium` / `SizeLarge`,
  `Width(px)`, `Height(px)`, `MinWidth(px)`, `MaxWidth(px)`,
  `MinHeight(px)`, `MaxHeight(px)`, `Grow()`, `Gap(px)`, `Padding(v)`,
  `PaddingHV(v, h)`, `PaddingTRBL(t, r, b, l)`, `Disabled()`, `Icon(name)`,
  `OnSurface(color)`, `Background(color)`, `Border(width, color)`,
  `Radius(px)`, `AlignItems(align)`, `JustifyContent(justify)`,
  `DebugName(name)` (diagnostic tree debug name, see
  `docs/fluent-design.md` §6).
- Button: `ButtonPrimary`, `ButtonSecondary`, `ButtonSubtle`,
  `ButtonOutline`, `ButtonTransparent`, `AlignStart()` (left-align a plain
  label or composed icon+label content for navigation/list rows),
  `OnClick(func(*wenyi.Element))`.
- Button variants: all five share `ButtonAppearance` (`ButtonPrimary` etc. on
  Toggle/Menu/Split/Compound), `SizeSmall`/`SizeMedium`/`SizeLarge`,
  `Icon(name)`, `Width`/`MinWidth`/`MaxWidth`/`Height`, `Grow()`, `Disabled()`,
  `Loading(bool)` (blocks activation, disables the control and replaces the
  leading icon with a loading arc), `OnClick(func(*wenyi.Element))` and
  `DebugName(name)` with compact density support.
  - ToggleButton: `Checked(bool)`, `Indeterminate()`,
    `ToggleButtonThreeState()` (unchecked → checked → indeterminate),
    `OnChange(func(bool))`, `OnToggleStateChange(func(checked, indeterminate
    bool))`, `ToggleButtonControl(func(*ToggleButtonController))` (`Checked`,
    `Indeterminate`, `SetChecked`, `SetIndeterminate`, `SetState`, `Toggle`).
    Unchecked uses the chosen appearance; checked uses the solid brand fill
    (a darker pressed brand fill for primary appearance); indeterminate uses
    the tinted brand recipe; accessibility exposes Button role, Checked flag
    for checked state and ValueNow 1/0.5/0.
  - MenuButton: `ContextMenuItems(items...)`,
    `ContextMenuOnItemActivated(func(index int64))`, `ContextMenuOnDismissed(
    func())`; trailing chevron opens an anchored ContextMenu by pointer,
    Enter/Space or Down key, closes on Escape or item activation, and toggles
    the Expanded accessibility flag.
  - SplitButton: `SplitButtonMenuLabel(label)` (default "More options") plus
    the shared ContextMenu items/callbacks; the primary action button and
    chevron dropdown button are joined with a 1px gap and split corner radii,
    the action fires `OnClick` (receiving the split root), the chevron opens
    the anchored menu by pointer, Enter/Space or Down, and Escape/item
    activation close it; accessible names and Expanded/Disabled flags cover
    both parts, and the root is a named Group.
  - CompoundButton: positional `label`, `secondary` (or props fields) render
    a left-aligned leading icon/loading arc and a stacked primary label +
    Caption1 secondary line (secondary text becomes the a11y description);
    default heights are 48/56/64 comfortable and 48/52/56 compact from the
    shared button ramp + 24px.
  - HyperlinkButton: transparent button using the palette link foreground
    colors (ForegroundLink/Hover/Pressed, ForegroundDisabled when disabled),
    optional leading icon/loading arc and focus ring; width fits content by
    default.
- Dropdown: `DropdownItems(items ...DropdownItem)` with
  `DropdownItem{Label, Description, Icon, Disabled}`, `DropdownSelected(index)`
  (zero-based; -1 shows the placeholder; `Kit.Dropdown` defaults to -1 while a
  zero-valued registry `DropdownProps.Selected` selects the first option when
  items exist), `DropdownPlaceholder(text)` (default "Select an option"),
  `DropdownLabel(label)` (accessible trigger/list name default "Dropdown"),
  `DropdownControlled(bool)`, `OnDropdownChange(func(index int))`,
  `DropdownControl(func(*DropdownController))` (`Selected`, `SetSelected`,
  `Count`, `Open`, `SetOpen`, `Close`), plus shared `Size`,
  `Width`/`MinWidth`/`MaxWidth`/`Height`, `Grow()`, `Disabled()`, `Invalid()`
  (PaletteRedBorder2 error border), `DebugName(name)` and compact density
  support. The trigger is a native Button showing the selected option's
  icon/label or the placeholder with a trailing chevron, Button role with
  Expanded/Disabled flags and ValueNow; the popup is a scene-root absolute
  List container with ListItem options (Selected/Disabled flags, icon,
  description, trailing checkmark for the selected option), clamped/flipped
  inside the window work area, height-limited with wheel/keyboard scrolling,
  opened by pointer, Enter/Space, Down/Up or typeahead, navigated with
  arrows/Home/End and typeahead, selected with Enter/Space/pointer, and closed
  by Escape, Tab, trigger toggle, selection or outside click; focus returns to
  the trigger on Escape/selection/controller close (outside click leaves focus
  on the clicked control).
- Combobox: `ComboboxItems(items ...ComboboxItem)` (`ComboboxItem` is an alias
  of `DropdownItem`), `ComboboxSelected(index)` (zero-based; -1 none;
  `Kit.Combobox` defaults to -1, registry zero props selects the first option
  when items exist), `ComboboxPlaceholder(text)` (default "Type or select"),
  `ComboboxLabel(label)` (accessible input/list name default "Combobox"),
  `ComboboxFreeText(bool)` (default false = selection-only; true allows
  arbitrary committed text), `ComboboxFilter(func(item ComboboxItem, query
  string) bool)` (default case-insensitive label contains), `ComboboxEmptyText(
  text)` (default "No results"), `OnTextChange(func(string))` (every edit),
  `OnComboboxSelect(func(index int))` (option chosen), `OnComboboxCommit(
  func(value string, index int))` (committed value changed), `ComboboxControl(
  func(*ComboboxController))` (`Text`, `SetText`, `Value`, `SetValue`,
  `Selected`, `SetSelected`, `Count`, `Open`, `SetOpen`, `Close`), plus shared
  `Size`, `Width`/`MinWidth`/`MaxWidth`/`Height`, `Grow()`, `Disabled()`,
  `Invalid()`, `Loading(bool)` (trailing loading arc + "Loading…" popup row),
  `DebugName(name)` and compact density support. Typing filters the option
  popup (rebuilt while open); Up/Down move the highlighted option skipping
  disabled rows; Enter selects the active option or commits exact/free text;
  Escape closes and reverts uncommitted text; Tab commits or reverts then moves
  focus to the next control; outside click closes and reverts/commits;
  selection fills the input and restores input focus. The input uses the
  TextInput role with Expanded/Disabled flags and the popup uses List/ListItem
  roles (wenyi has no dedicated combobox role); empty and loading rows use
  Status role; invalid uses PaletteRedBorder2 + validation icon.
- Calendar: `CalendarValue(date)`, `CalendarToday(date)` (deterministic today
  override), `CalendarDisplay(year, month)`, `CalendarMin(date)`,
  `CalendarMax(date)`, `CalendarDisabledDates(dates...)`,
  `CalendarDisabledWeekdays(weekdays...)`, `CalendarFirstDayOfWeek(day)`
  (default Sunday), `CalendarWeekdayLabels(labels...)` (7 labels indexed by
  `time.Weekday`), `CalendarMonthLabels(labels...)` (12 labels),
  `CalendarDateFormat(func(time.Time) string)` (accessible date label
  default "January 2, 2006"), `CalendarRangeStart(date)`,
  `CalendarRangeEnd(date)`, `CalendarRangeMode(bool)`, `OnCalendarSelect(
  func(time.Time))`, `OnCalendarRangeChange(func(start, end time.Time))`,
  `OnCalendarDisplayChange(func(year, month int))`, `CalendarControl(
  func(*CalendarController))` (`Selected`, `SetSelected`, `Display`,
  `SetDisplay`, `NextMonth`, `PrevMonth`, `NextYear`, `PrevYear`, `Today`,
  `Range`, `Count`), `CalendarLabel(label)` (Group name default "Calendar"),
  plus `Width`/`MinWidth`/`Grow()` and `DebugName(name)`. Dates are date-only
  (time-of-day/location ignored, normalized to UTC midnight). The fixed
  six-week grid renders 42 adjacent-month-inclusive day buttons with
  today/selected/range/disabled styling and Selected/Disabled a11y flags under
  a List role with ListItem day roles; header prev/next year and month buttons
  plus roving-focus keyboard grid navigation (arrows, Home/End week bounds,
  PageUp/PageDown month rollover with day clamping including leap years,
  Shift+PageUp/PageDown year) are covered.
- DatePicker: `DatePickerValue(date)`, `DatePickerToday(date)`,
  `DatePickerMin(date)`, `DatePickerMax(date)`,
  `DatePickerDisabledDates(dates...)`, `DatePickerDisabledWeekdays(weekdays...)`,
  `DatePickerFirstDayOfWeek(day)`, `DatePickerWeekdayLabels(...)`,
  `DatePickerMonthLabels(...)`, `DatePickerDateFormat(fn)`,
  `DatePickerFormat(layout)` (Go layout default "2006-01-02"),
  `DatePickerPlaceholder(text)` (default "Select a date"),
  `DatePickerLabel(label)` (default "Date"), `DatePickerClearLabel(label)`
  (default "Clear date"), `OnDatePickerChange(func(time.Time))` (parsed value
  changes including clearing to zero), shared `OnTextChange(func(string))`,
  `DatePickerControl(func(*DatePickerController))` (`Value`, `SetValue`,
  `Text`, `SetText`, `Open`, `SetOpen`, `Close`), plus shared `Size`,
  `Width`/`MinWidth`/`MaxWidth`/`Height`, `Grow()`, `Disabled()`, `Invalid()`,
  `DebugName(name)` and compact density support. Typing parses the formatted
  date live; valid dates update the value and emit `OnDatePickerChange`, empty
  text clears, and invalid text or min/max/disabled-date violations show the
  error border/validation icon without changing the last valid value. The
  conditional clear action empties the field and emits zero; Down/Up/Enter or
  clicking the field/calendar icon opens a clamped/flipped scene-root absolute
  Calendar popup with the same date rules; selection fills the formatted text,
  closes the popup and restores input focus; Escape/Tab/outside click dismiss
  the popup predictably. The input uses the TextInput role with Expanded/
  Disabled flags; the popup calendar uses Group/List/ListItem roles.
- TimePicker: `TimePickerValue(time)`, `TimePickerMin(time)`,
  `TimePickerMax(time)` (inclusive time-of-day bounds, swapped if reversed),
  `TimePickerFormat(layout)` (Go layout override; default follows mode),
  `TimePicker12Hour()` (12-hour formatting with AM/PM), `TimePickerShowSeconds()`,
  `TimePickerMinuteStep(step)` (1-59, default 1), `TimePickerSecondStep(step)`
  (1-59, default 1), `TimePickerAMLabel(label)` / `TimePickerPMLabel(label)`
  (default "AM"/"PM"), `TimePickerPlaceholder(text)` (default "Select a time"),
  `TimePickerLabel(label)` (default "Time"), `TimePickerClearLabel(label)`
  (default "Clear time"), `OnTimePickerChange(func(time.Time))` (parsed value
  changes including clearing to zero), shared `OnTextChange(func(string))`,
  `TimePickerControl(func(*TimePickerController))` (`Value`, `SetValue`,
  `Text`, `SetText`, `Open`, `SetOpen`, `Close`), plus shared `Size`,
  `Width`/`MinWidth`/`MaxWidth`/`Height`, `Grow()`, `Disabled()`, `Invalid()`,
  `DebugName(name)` and compact density support. Values are time-of-day
  values normalized to 2000-01-01 UTC (date ignored; zero means empty).
  Typing parses/validates live (empty clears; invalid or out-of-bounds text
  shows the error border/icon while keeping the last valid value); Up/Down
  step by minuteStep (Ctrl+Up/Down step seconds when seconds are enabled),
  PageUp/PageDown shift hours, wrapping over midnight when unbounded and
  clamping at min/max when bounded. Clicking the field/clock icon or pressing
  Enter opens a clamped/flipped scene-root absolute multi-column popup (hour,
  minute, optional second, optional AM/PM period) with scrolled selected rows
  and List/ListItem/Group a11y roles; clicking an option updates the time and
  keeps the popup open for multi-column editing; Escape reverts uncommitted
  text and closes; Tab closes and moves focus; outside click dismisses; the
  conditional clear action empties the field and emits zero.
- ColorPicker: `ColorPickerValue(color)` (explicit initial color including
  transparent black; default is opaque black), `ColorPickerFormat(format)`
  with `ColorFormatHex` (default, `#RRGGBB` or `#RRGGBBAA` when alpha is on),
  `ColorFormatRGB` (`rgb(r, g, b)` / `rgba(r, g, b, a)`) and `ColorFormatHSV`
  (`hsv(h, s%, v%)` / `hsva(h, s%, v%, a)`); parsing accepts hex (with or
  without `#`, 3/4/6/8 digits), `rgb()`/`rgba()` and `hsv()`/`hsva()` text
  regardless of the display format, while alpha is forced opaque when
  `ColorPickerAlpha(false)` (default); `ColorPickerAlpha(bool)` enables alpha
  formatting/parsing and the popup alpha slider; `ColorPickerPresets(colors...)`
  overrides the default 12-color preset palette; `ColorPickerRecent(colors...)`
  seeds the recent swatch list, `ColorPickerRecentMax(n)` caps it (default 8,
  1-32), `OnColorPickerRecent(func([]wenyi.Color))` reports updates;
  `ColorPickerPlaceholder(text)` (default "Enter a color"),
  `ColorPickerLabel(label)` (default "Color"),
  `ColorPickerSwatchLabel(label)` (default "Choose color"),
  `OnColorPickerChange(func(wenyi.Color))`, shared `OnTextChange(func(string))`,
  `ColorPickerControl(func(*ColorPickerController))` (`Value`, `SetValue`,
  `Text`, `SetText`, `Recent`, `Open`, `SetOpen`, `Close`), plus shared `Size`,
  `Width`/`MinWidth`/`MaxWidth`/`Height`, `Grow()`, `Disabled()`, `Invalid()`,
  `DebugName(name)` and compact density support. The leading swatch trigger
  button shows the current color over a checkerboard (accessible description
  formatted color); the editable input validates live, shows the error border/
  validation icon for invalid text without corrupting the last valid value,
  and Escape reverts uncommitted text. Enter or clicking the field/swatch/
  chevron opens a clamped/flipped scene-root absolute popup with Presets and
  Recent swatch grids (Button role, Selected flags, checkerboard + alpha
  preview), optional Alpha slider (Slider role), arrow-key swatch navigation
  (Left/Right/Up/Down across the 8-column grid), Enter/Space selection with
  focus restored to the input, Escape/Tab dismissal, outside-click close and
  automatic recent-list updates.
- TagPicker / PeoplePicker: `PickerTokens(tokens...)` seeds selected tokens
  (`PickerToken{ID, Label, Description, Icon, Color}`), `PickerItems(items...)`
  seeds suggestion rows (`PickerItem{ID, Label, Description, Icon, Color,
  Disabled}`), `PickerPlaceholder(text)` (default "Add tag" / "Add people"),
  `PickerLabel(label)` (accessible name default "Tag picker" / "People picker"),
  `PickerMaxCount(n)` (0 = unlimited), `PickerAllowCustom(bool)` (default true
  for TagPicker, false for PeoplePicker), `PickerFilter(func(PickerItem, string)
  bool)` (case-insensitive label/description substring default),
  `PickerEmptyText(text)` (default "No results"), `PickerLoadingText(text)`
  (default "Loading…"), `OnPickerChange(func([]PickerToken))`,
  `OnPickerQueryChange(func(string))`, `PickerControl(func(*PickerController))`
  (`Tokens`, `SetTokens`, `AddToken`, `RemoveTokenAt`, `Clear`, `Count`,
  `Query`, `SetQuery`, `Items`, `SetItems`, `Loading`, `SetLoading`, `Open`,
  `SetOpen`, `Close`), plus shared `Size`, `Width`/`MinWidth`/`MaxWidth`/
  `Height`, `Grow()`, `Disabled()`, `Invalid()`, `Loading(bool)`,
  `DebugName(name)` and compact density support. Chips are removable focusable
  buttons (icon or deterministic initials avatar for PeoplePicker) reconciled
  in place; the native input filters suggestions, Backspace removes the last
  token when empty, Enter selects the active suggestion or creates a custom
  token when allowed, duplicate and max-count rules are enforced, disabled
  suggestions are skipped, and the scene-root absolute suggestion popup clamps/
  flips with loading and empty Status rows. Up/Down/Enter/Escape/Tab and
  outside-click dismissal match the other popup inputs; `PeoplePickerProps`,
  `PeoplePickerOption`, `PeoplePickerController`, `TagPickerOption` and
  `TagPickerController` are aliases of the shared picker types.
- Icon: `SizeSmall`/`SizeMedium`/`SizeLarge` (16/20/24px from
  `Design.Metrics.Icon`) or `IconSize(px)`, `IconRole(IconColorPrimary`,
  `IconColorSecondary`, `IconColorTertiary`, `IconColorDisabled`,
  `IconColorBrand`, `IconColorDanger`, `IconColorSuccess`,
  `IconColorWarning`, `IconColorOnBrand`, `IconColorInverted`, `IconColorLink`,
  `IconColorInherit`) or explicit `IconColor(color)`, `IconRegular()` /
  `IconFilled()` glyph variants (filled names without a distinct filled glyph
  fall back to regular), `IconMirror(bool)` horizontal RTL/directional
  mirroring, `Disabled()` (foreground-disabled ink + disabled a11y flag),
  `IconLabel(text)` / `IconDescription(text)` for semantic Image-role icons
  (decorative by default and hidden from the accessibility tree, or forced
  decorative with `IconDecorative()`), and `DebugName(name)`.
- Text: text roles (`Body1`, `Body1Strong`, `Body2`, `Caption1`, …,
  `Title1`–`Title3`, `LargeTitle`, `Display`), `TextColor(color)`,
  `Wrap(bool)`, `Align(wenyi.TextAlign)`, `RoleOf(role)`,
  `TextSelectable(bool)` (native read-only selection/copy mode; default false).
- SearchBox: `Placeholder(text)`, `SearchLabel(label)` (accessible name,
  default "Search"), `ClearLabel(text)` (default "Clear search"),
  `OnTextChange(func(string))` (full field text changes, including clear),
  `OnSearch(func(string))` (Enter submit while focused), plus shared `Size`,
  `Width`, `MinWidth`, `Grow`, `Disabled()`, `ReadOnly()`, `Invalid()`,
  `DebugName(name)` and compact density support. It uses the shared Fluent
  input recipe with a leading search icon, conditional clear action that
  restores focus and emits the change callback, and the native TextInput
  accessibility role (wenyi has no separate search role). Toolbar/filter-bar
  example:

  ```go
  bar := kit.Row(root, fluent.Gap(8), fluent.AlignItems(wenyi.AlignCenter))
  query := kit.SearchBox(bar, "", fluent.Placeholder("Filter items"),
      fluent.Width(280), fluent.OnTextChange(func(v string) { applyFilter(v) }),
      fluent.OnSearch(func(v string) { runSearch(v) }))
  _ = query
  ```

- NumberBox: `Min(v)`, `Max(v)`, `Step(v)`, `NumberPrecision(decimals)`,
  `NumberFormat(func(float64) string)`, `NumberParse(func(string) (float64,
  error))`, `HideSpinButtons()`, `NumberLabel(label)` (accessible name default
  "Number"), `OnValueChange(func(float64))`, `OnTextChange(func(string))`,
  `NumberControl(func(*NumberBoxController))` (`Value`, `Text`, `SetValue`,
  `SetText`, `Increment`, `Decrement`, `Format`), plus shared `Size`, `Width`,
  `MinWidth`, `Grow`, `Placeholder`, `Disabled()`, `ReadOnly()`, `Invalid()`,
  `DebugName(name)` and compact density support. Values clamp to `[Min, Max]`
  and round to the precision (derived from `Step` when unset); spin buttons
  disable at boundaries; Up/Down keys and wheel step the value; invalid or
  empty text during editing marks the field invalid without changing the last
  valid value and restores the formatted value on blur, Enter or a step
  action. The native input uses the TextInput role with accessible value and
  Increment/Decrement button names (wenyi has no separate spinbutton role).

- Expander / Accordion: `Expander(parent, header, opts...)` supports
  `Expanded(bool)`, `ExpanderControlled(bool)` (activation emits
  `OnExpandedChange` without mutating state until the controller applies it),
  `ExpanderBody(func(*wenyi.Element))` (lazy rebuild/destroy),
  `ExpanderHeaderExtra(fn)`, `Icon(name)`, `OnExpandedChange(func(bool))`,
  `ExpanderControl(func(*ExpanderController))` (`Expanded`, `SetExpanded`,
  `Toggle`), shared `Disabled()`, `Width`, `MinWidth`, `Grow`, `DebugName`.
  Headers are native buttons with Enter/Space activation, Left/Right
  collapse/expand, focus ring, rotating chevron and Expanded/Disabled a11y
  flags. `Accordion(parent, items, opts...)` takes `AccordionItem{Header, Icon,
  Body, Expanded, Disabled}` with `AccordionItems(...)`, `AccordionSingle()`
  (closes siblings), `AccordionControlled(bool)`,
  `OnAccordionChange(func(index int, expanded bool))`,
  `AccordionControl(func(*AccordionController))` (`Count`, `Expanded`,
  `SetExpanded`, `Toggle`) and shared geometry/debug options; compact density
  uses 40px headers and 10px padding.

- Pagination: `PageCount(n)` (minimum 1), `CurrentPage(n)` (clamped 1-based),
  `SiblingCount(n)` (default 1), `PaginationCompact()` (small buttons and
  tighter gap), `HideFirstLast()`, `PageSizes(sizes...)` + `PageSize(n)`
  (optional page-size selector menu; an invalid initial size falls back to the
  first configured size), `PageSizeLabel(label)` (default "Rows per page"),
  `PaginationLabel(label)` (accessible group name default "Pagination"),
  `OnPageChange(func(int))`, `OnPageSizeChange(func(int))`,
  `PaginationControl(func(*PaginationController))` (`Page`, `PageCount`,
  `SetPage`, `Next`, `Prev`, `First`, `Last`, `PageSize`, `SetPageSize`), plus
  shared `Size`, `Width`, `Disabled()`, `DebugName(name)` and compact density
  support. The range always shows first/last page numbers with ellipsis
  markers around `siblings` pages on each side of the current page; explicit
  `Width` trims first/last buttons and sibling pages to fit. Previous/next,
  first/last and page buttons are native buttons with focus rings, keyboard
  focus/Enter/Space activation, selected/disabled a11y flags, and boundary
  disabling; page buttons are reconciled in place so focus order stays stable.
  Selecting a new page size emits `OnPageSizeChange` and resets to page 1 with
  `OnPageChange(1)` when needed.

- Skeleton / Shimmer: `SkeletonRectangle`, `SkeletonCircle`, `SkeletonText`
  shapes; shared `Width(px)`, `Height(px)`, `Radius(px)`; `SkeletonShimmer()`
  enables the native-clock pulsing highlight (advanced by `Window.Run` /
  `App.Frame` / `Animation.Seek`), `SkeletonActive(bool)` and
  `SkeletonControl(func(*SkeletonController))` (`Active`, `SetActive`,
  `Animation`) control whether shimmer runs; reduced-motion Designs
  (`Design.Appearance.ReducedMotion`) keep a static placeholder with no
  animation; `SkeletonColor(color)` / `SkeletonHighlightColor(color)` override
  local palette defaults; decorative skeletons are hidden from accessibility by
  default or become Status-role placeholders with `SkeletonLabel(text)`.
  Composition helpers `SkeletonText(parent, lines, opts...)`,
  `SkeletonListRow(parent, opts...)` and `SkeletonCard(parent, opts...)`
  compose common list rows and card placeholders using the Design
  `Metrics.Skeleton` comfortable/compact rhythm (text 12/10px, circle
  32/24px, gap 8/6px).

- Avatar / PresenceBadge / Persona: `Avatar` renders deterministic up-to-two
  rune initials (first/last word; CJK single names keep two runes), a
  deterministic palette fallback color, optional cover-cropped `AvatarImage`
  texture (nil/invalid textures fall back to initials), `AvatarSize(px)`,
  `SizeSmall`/`SizeMedium`/`SizeLarge` (24/32/40; compact 20/24/32),
  `AvatarCircular`/`AvatarSquare`, `AvatarColor(color)`, `Disabled()` and
  Image-role accessibility. `PresenceBadge` supports `PresenceAvailable`,
  `PresenceAway`, `PresenceBusy`, `PresenceOffline`, `PresenceSize(px)`,
  `PresenceRingColor(color)` and `PresenceLabel(text)` with Image-role
  descriptions. `Persona` composes avatar + primary/secondary text with
  `PersonaSecondary(text)`, `PersonaImage(texture)`, `PersonaColor(color)`,
  `PersonaPresence(state)`, `PersonaCompact()`, `Disabled()`, `RTL()` and
  Group-role accessibility; presence badges overlay the avatar bottom-right.

- Tag / Chip: colors `TagNeutral`, `TagBrand`, `TagDanger`, `TagSuccess`,
  `TagWarning`, `TagInformative`; `SizeSmall`/`SizeMedium`/`SizeLarge`
  (24/28/32px comfortable, 20/24/28px compact); `Icon(name)` leading icon;
  `TagRemovable()`, `TagRemoveLabel(label)` (default "Remove <label>"),
  `OnTagRemove(func(*wenyi.Element))`; `TagToggle()`, `Selected(bool)`,
  `OnChange(func(bool))`, `OnClick(func(*wenyi.Element))`; `Disabled()`,
  `DebugName(name)`. Toggle/clickable tags are focusable buttons with
  Enter/Space and pointer activation, selected styling, Checked accessibility
  flags and a WinUI focus ring; the remove button is a separately focusable
  accessible action that emits once and does not toggle the tag.

- Rating: `RatingMax(n)` (default 5), `RatingStep(v)` (default 1; fractional
  steps such as 0.5 supported), `RatingIcons(empty, filled)` (default
  `IconFavoriteStar` / `IconFavoriteStarFill`), `RatingEmptyColor(color)`,
  `RatingFilledColor(color)`, `RatingLabel(text)` (accessible name default
  "Rating"), `OnValueChange(func(float64))`,
  `RatingControl(func(*RatingController))` (`Value`, `SetValue`, `Increment`,
  `Decrement`, `Max`, `Step`), plus shared `Size`, `Disabled()`,
  `DebugName(name)` and compact density sizing. Hover previews without
  committing, pointer click commits the hovered star/step, keyboard
  Left/Down/Right/Up/Home/End adjust by step with clamping, and the host uses
  the Slider accessibility role with live value reporting and focus ring.

- TextBox / TextArea: `Placeholder(text)`, `ReadOnly()`, `Password()` (TextBox
  secure masking), `Invalid()`, `LeadingIcon(name)` / `TrailingIcon(name)`
  (decorative slot icons), `ClearButton()` / `ClearLabel(text)` (conditional
  trailing clear action that clears the value, emits `OnTextChange("")` and
  restores input focus), `TrailingAction(icon, a11yName, func(*wenyi.Element))`
  (accessible trailing action button), `RTL()` (swaps leading/trailing slot
  sides), `OnTextChange(func(string))` (receives the resulting full field
  text). The same fields are exposed as `TextBoxProps`/`TextAreaProps` and
  runtime props (`RuntimePropLeadingIcon`, `RuntimePropTrailingIcon`,
  `RuntimePropClearButton`, `RuntimePropClearLabel`,
  `RuntimePropTrailingActionIcon`, `RuntimePropTrailingActionLabel`,
  `RuntimePropRTL`). Slot padding is reserved so text, icons and the 2px focus
  underline never overlap; invalid indicators move clear of trailing slots in
  both LTR and RTL layouts.
- Checkbox / Radio / Switch: `OnChange(func(bool))`, `RadioGroup(id)`,
  `Indeterminate()` (checkbox mixed indicator at creation).
- Slider: `Min(v)`, `Max(v)`, `Step(v)`, `OnValueChange(func(float64))`.
- ProgressBar: `Indeterminate()`, `Vertical()`, `ProgressThicknessMedium` /
  `ProgressThicknessLarge`, `ProgressBrand` / `ProgressError` /
  `ProgressWarning` / `ProgressSuccess`, `OnSurface(color)`,
  `OnValueChange(func(float64))`.
- Spinner: `SpinnerExtraTiny` (16), `SpinnerTiny` (20), `SpinnerExtraSmall`
  (24), `SpinnerSmall` (28), `SpinnerMedium` (32), `SpinnerLarge` (36),
  `SpinnerExtraLarge` (40), `SpinnerHuge` (44), `Inverted()`.
- Badge: `BadgeBrand` / `BadgeDanger` / `BadgeSuccess` / `BadgeWarning` /
  `BadgeSevere` / `BadgeImportant` / `BadgeInformative` / `BadgeSubtle`,
  `BadgeFilled` / `BadgeTint` / `BadgeOutline` / `BadgeGhost`, shapes
  `BadgeCircular` / `BadgeRounded` / `BadgeSquare`, `Icon(name)` (icons use the
  Design icon set; old symbol glyphs remain accepted).
- Card / Surface: `CardFilled` / `CardFilledAlternative` / `CardOutline` /
  `CardSubtle`, `Elevation(level)` (official shadow levels 2/4/8/16/28/64),
  `Interactive()`, `Selected(bool)`, `OnClick(func(*wenyi.Element))`.
- Divider: `DividerDefault`, `DividerBrand`, `DividerSubtle`,
  `DividerStrong`, `Vertical()`, `Inset()`.
- Field: `Required()`, `Hint(text)`, `ErrorText(text)`.
- ListView: `Items(items ...string)`, `SelectItem(index)`,
  `OnSelect(func(int64))`, `ItemHeight(px)`, plus shared
  `SizeSmall`/`SizeMedium`/`SizeLarge` (28/32/36px fixed row densities),
  `Width`, `Height`, `Grow`, `Padding`, `Background`, `Border`, `Radius`,
  `MinWidth`/`MaxWidth`/`MinHeight`/`MaxHeight`. `ListView` returns the native
  List element (`Background1` default surface, 240px default viewport height,
  full-width, Body1 `Foreground1` row text) so callers can use `AppendItem`,
  `RemoveItem`, `ClearItems`, `SetItemText`, `Select`, `SelectedIndex`,
  `ScrollTo`, `OnSelect` and the other public List methods.
- InfoBar: `InfoBarInfo`, `InfoBarSuccess`, `InfoBarWarning`, `InfoBarDanger`,
  `Dismissible()`, `OnDismiss(func(*wenyi.Element))`,
  `InfoBarHorizontal(bool)` / `InfoBarHorizontalMode()` and
  `InfoBarHorizontalBreakpoint(px)` (responsive inline title/message when wide,
  stacked fallback when narrow), `InfoBarAction(func(*wenyi.Element))` (custom
  action slot before dismiss in focus order), `InfoBarOnModeChange(func(
  InfoBarLayoutMode))`, `InfoBarControl(func(*InfoBarController))`
  (`Mode`, `Horizontal`, `Responsive`, `SetResponsive`/`SetHorizontal`,
  `Width`, `SetWidth`, `Refresh`).
- Tabs: `TabItem{Label, Icon, Content func(panel *wenyi.Element),
  Closable, CloseLabel}`, `SelectTab(index)`, `OnTabSelect(func(int))`,
  `TabsControl(func(*TabsController))`, `TabsClosable(bool)` / `Closable()`
  (all tabs closable), `OnTabClose(func(int))` / `TabsOnClose(func(int))`
  close requests from close buttons/middle-click/Delete, `TabsCloseRemovesTab(
  bool)` (default false; true removes after callback), `TabsOverflow(bool)` /
  `TabsScrollable(bool)` (default true; collapse tabs that do not fit into an
  accessible overflow Menu while keeping the selected tab visible),
  `TabsOverflowLabel(label)` ("More tabs"); `TabsController.Select(i)`,
  `Selected()`, `Count()`, `RemoveTab(i) bool`, `Width()`, `SetWidth(px)`,
  `Refresh()`, `OverflowCount()`, `VisibleCount()`. Tab buttons use roving
  single-Tab-stop focus (selected tab), Left/Right wrap selection/focus, Home/
  End jump, Enter/Space activate and Delete requests close of a closable
  selected tab; close buttons are focusable only for the selected tab and
  activate close without selecting the tab; hidden overflow tabs collapse into
  the overflow Menu and are revealed when selected.
- ContentDialog: `DialogOpen(bool)`, `ConfirmLabel(text)`, `CancelLabel(text)`,
  `HideConfirm()`, `HideCancel()`, `DialogBody(func(body *wenyi.Element))`,
  `OnConfirm(fn)`, `OnCancel(fn)`, plus the `DismissDialog(el)` helper.
  Open/close via the returned element's `SetOpen(bool)` / `Show()` / `Hide()`.
  Escape and backdrop dismissal are enabled; `OnConfirm` fires once on the
  Primary footer button, Enter on a focused Modal, native `Confirm()` or an
  accessibility activate; `OnCancel` fires once on the Secondary/Close footer
  button, Escape, a backdrop click or native `Cancel()`; programmatic
  `SetOpen(false)` closes and hides the scrim without invoking either callback.
- Tooltip: `Anchor(element)`, `TooltipDelay(ms)`, `Inverted()`,
  `MaxWidth(px)`, `Elevation(level)`.
- Term (`wenyi` type 27): `TermCols(cols)`, `TermRows(rows)`,
  `TermCellWidth(px)`, `TermCellHeight(px)`, `TermFont(font)`,
  `TermFontSize(px)`, `TermScrollbackLimit(limit)`, `TermAutoFit(enabled)`,
  `TermReflow(enabled)`, `TermShowScrollbar(visible)`,
  `TermOSC52Clipboard(enabled)`, `TermSelectionMode(mode)`, explicit local
  colors `TermBackground(color)`/`Background(color)`, `TermForeground(color)`,
  `TermCursorColor(color)`, `TermCursorTextColor(color)`,
  `TermSelectionColor(color)`, `TermSearchColor(color)`, `TermLinkColor(color)`,
  `TermLinkHoverColor(color)`, `TermLinkHoverBackground(color)`,
  `TermScrollbarThumbColor(color)`, `TermPaletteColor(index, color)`, and
  callbacks `OnTermOutput(func(string))`,
  `OnTermTitleChanged(func(string))`, `OnTermBell(func(int64))`,
  `OnTermClipboard(func(text string, mask int64))`,
  `OnTermResize(func(cols, rows int))`, `OnTermLinkActivated(func(uri string))`,
  `OnTermSearchChanged(func(active int64))`. Shared `Width`, `Height`,
  `MinWidth`, `MinHeight`, `Grow`, `Padding`, `Background` and `DebugName`
  options apply as well. `Kit.Term` returns the native `*wenyi.Element`, so all
  public Term convenience methods (`Write`, `SendText`, `Paste`, `Resize`,
  `Fit`, `SetCellSize`, scrolling, selection, search, palette, `RowText`,
  `CellAt`, `TermMetrics`, `Selection`, `Links`, `AccessibilityLines/Cells`,
  etc.) are directly available. All colors are explicit local component values:
  zero color fields keep native terminal defaults, and no Kit palette or theme
  is applied automatically.
- ContextMenu (`wenyi` type 28, `Kit.ContextMenu` returns `*fluent.ContextMenu`):
  `ContextMenuItem{Label, A11yName, Disabled, Separator, Height}` with
  `ContextMenuItems(items...)`, `ItemHeight(px)` (default 32px),
  `Background`, `Border(width, color)`, `Radius`, `TextColor` (explicit local
  values; defaults from the Kit palette are Background1, Stroke2, radius 4,
  padding 4, Foreground1), `DebugName`, `ContextMenuOnItemActivated(func(index
  int64))` and `ContextMenuOnDismissed(func())`. The typed wrapper exposes
  `Element`, `OpenAt(x, y)`, `Close`, `Dismiss`, `AttachTo(target)`, `Open`,
  `ItemCount`, `SelectedIndex`, `SetItems` and `SetItemHeight`.
- Menu (`Kit.Menu` returns `*fluent.Menu`): `MenuItem{ID, Label, A11yName,
  Icon, Accelerator, Disabled, Separator, Checkable, Checked, Radio, Submenu}`
  with `MenuItems(items...)`, `MenuLabel(label)` (accessible root Menu name
  default "Menu"), `MenuOnItemActivated(func(path []int))` (index path from the
  root including separators; submenu indexes append per level),
  `MenuOnDismissed(func())` (Escape/Tab/outside click; item activation does not
  emit it), `MenuOnOpenChange(func(bool))`, `MenuOnHorizontalNavigate(func(
  direction int) bool)` (root-panel Left/Right hook for menu-bar composition),
  `MenuAnchor(el)` (default focus return/outside-click anchor), shared
  `SizeSmall`/`SizeMedium`/`SizeLarge`, `Width`/`MinWidth`/`MaxWidth` (popup
  width; Width applies to the root popup), `ItemHeight(px)`, `Background`,
  `Border(width, color)`, `Radius`, `TextColor` (explicit local values; defaults
  Background1, Stroke2, 1px border, radius 4, padding 4, Foreground1,
  MenuMetrics heights 24/32/40 comfortable and 24/28/32 compact),
  `DebugName(name)`, plus `MenuProps` for the registry. The typed wrapper
  exposes `Element`, `OpenAt(x, y)`, `OpenBelow(anchor)`, `OpenBelowLast(anchor)`
  (focus last enabled item for Up-arrow opening), `Close`, `Dismiss`, `Open`,
  `SetItems`, `Items`, `ItemCount`, `ItemAt(path)` and `ActivePath`. Rows
  support leading icons, checkable toggles (a `Checked` item is automatically
  checkable), radio groups with sibling exclusivity, disabled and separator
  rows, right-aligned display accelerators and nested `Submenu` slices;
  keyboard Up/Down/Home/End/Right/Left/Enter/Space/Escape/Tab and typeahead work
  across nested panels, pointer hover/click opens submenus, disabled rows never
  activate, and the scene-root absolute popup fallback (`dingtongbin/wenyi#55`)
  clamps/flips root and submenu placement inside the viewport with height-limited
  scrolling and focus restoration.
- MenuBar (`Kit.MenuBar` returns `*fluent.Element`): `MenuBarItem{Label,
  A11yName, AccessKey, Disabled, Items}` with `MenuBarItems(items...)`,
  `MenuBarLabel(label)` (root Menu accessible name default "Menu bar"),
  `MenuBarOpenOnHover(bool)` (default false; hover switching while a menu is
  already open is always enabled), `MenuBarOnItemActivated(func(item int, path
  []int))`, `MenuBarOnOpenChange(func(index int))` (open top-level index or -1),
  `MenuBarOnDismissed(func())`, `MenuBarControl(func(*MenuBarController))`
  (`OpenIndex`, `Open`, `Close`, `ActiveIndex`, `SetActive`, `ItemCount`,
  `OpenMnemonic`), shared `SizeSmall`/`SizeMedium`/`SizeLarge` and
  `DebugName(name)`, plus `MenuBarProps` for the registry. `&` in a label marks
  its Alt mnemonic (`"&File"` renders "File", Alt+F); `AccessKey` overrides it.
  Top-level triggers are native subtle Buttons with roving focus (only the
  active enabled trigger is Tab-focusable; Left/Right wrap skipping disabled
  items), Enter/Space/click/Down open the anchored Menu, Up opens it with the
  last enabled item focused, and while a menu is open Left/Right switch between
  enabled top-level menus (except inside submenus), Up/Down/Home/End/typeahead
  navigate, Enter activates and Escape/Tab/outside click dismiss and restore
  trigger focus. Alt+mnemonic works while the bar has focus and the controller
  `OpenMnemonic` hook is available for application-level shortcuts. Use
  `Kit.MenuBar` for an in-window Fluent application menu; use native OS window
  menus for the system menu bar, OS-global accelerators or platform-native
  screen-reader menus.
- CommandBar (`Kit.CommandBar` returns `*fluent.Element`): `CommandBarItem{ID,
  Label, A11yName, Icon, Disabled, Primary, Secondary, Separator, Toggle,
  Checked, Items, OnClick, OnMenuAction}` with `CommandBarItems(items...)`,
  `CommandBarLabel(label)` (root Group accessible name default "Command bar"),
  `CommandBarIconOnly(bool)` (square icon-only buttons; labels stay accessible
  and appear in overflow), `CommandBarOverflowLabel(label)` (default "More
  options"), `CommandBarOnItemActivated(func(index int, path []int))` (`path`
  nil for simple/toggle actions, MenuItem path for menu actions),
  `CommandBarOnToggle(func(index int, checked bool))`,
  `CommandBarControl(func(*CommandBarController))` (`OverflowCount`,
  `VisibleActionCount`, `Width`, `SetWidth`, `Checked`, `SetChecked`, `Refresh`,
  `ItemCount`), shared `SizeSmall`/`SizeMedium`/`SizeLarge`, `Width(px)`
  (explicit bar width drives overflow collapsing; 0 sizes to natural content),
  `Background`, `Border(width, color)`, `Radius`, `RTL()`, `DebugName(name)`,
  plus `CommandBarProps` for the registry. Primary actions lay out horizontally
  as subtle native Button actions with optional leading icon/label (or square
  icon-only mode), separators, toggle state (brand checked fill, Button role
  Checked/ValueNow), and menu actions opening anchored generic Menus with
  nested submenus. Secondary actions always live in the overflow menu; trailing
  primary actions collapse into the overflow menu when the explicit width is
  narrow, preserving separators and mapping overflow rows back to original
  item indexes. Roving focus keeps a single Tab stop, Left/Right moves across
  visible actions plus overflow skipping disabled/hidden rows (inverted in
  RTL), Enter/Space activates, Down/Up opens menus, Escape closes and restores
  trigger focus, and overflow visibility recomputes through controller
  `SetWidth`/`Refresh`.
- Popover / Flyout (`Kit.Popover`/`Kit.Flyout` return `*fluent.Popover`):
  `PopoverContent(func(content *wenyi.Element))` hosts arbitrary content,
  `PopoverLabel(label)` sets the accessible Group/Dialog name ("Popover" /
  "Flyout"), `PopoverAnchor(el)` and `PopoverPoint(x, y)` set the default
  anchor, `PopoverPlacement(position)` selects `PopoverTop`/`PopoverBottom`/
  `PopoverLeft`/`PopoverRight` (default Bottom; `FlyoutTop` etc. aliases),
  `PopoverOffset(px)` (default 8, 6 compact), `PopoverArrow(bool)` adds a
  pointer arrow that follows flips, `PopoverWidth`/`PopoverHeight`/
  `PopoverMaxWidth` constrain the surface, `PopoverModal(bool)` adds a blocking
  full-scene scrim and defaults focus trapping on, `PopoverLightDismiss(bool)`
  (default true) gates light dismissal, `PopoverOutsideClick(bool)` (default
  true) and `PopoverCloseOnEscape(bool)` (default true) select dismissal
  triggers, `PopoverTrapFocus(bool)` (defaults to Modal) traps Tab focus inside
  the popover by disabling outside focus targets, `PopoverRestoreFocus(bool)`
  (default true), `PopoverAutoFocus(bool)` (default true), `PopoverOpen(bool)`,
  `PopoverOnOpen`, `PopoverOnClose`, `PopoverOnOpenChange(func(bool))`,
  `PopoverOnDismissed`, `PopoverControl(func(*PopoverController))` (`Open`,
  `Show`, `ShowAt`, `ShowFor`, `Close`, `Dismiss`, `Reposition`, `Placement`,
  `ResolvedPlacement`, `SetPlacement`, `SetArrow`, `SetAnchor`), explicit
  `Background`, `Border(width, color)`, `Radius`, shared `DebugName(name)` and
  `PopoverProps`/`FlyoutProps` for the registry. The wrapper exposes `Element`,
  `Content`, `Surface`, `Show`, `ShowAt`, `ShowFor`, `Close`, `Dismiss`,
  `Reposition`, `Placement`, `ResolvedPlacement`, `SetPlacement`, `SetArrow`,
  `SetAnchor` and `Open`. Placement flips to the opposite side when the
  preferred side lacks room and clamps inside the viewport work area; surfaces
  are measured from hidden layout and use the documented scene-root absolute
  fallback (`dingtongbin/wenyi#55`) with ZIndex 1000, so nested popovers and
  Menus opened later stack above. Scroll events on the anchor or its ancestors
  reposition automatically; call `Reposition()` after programmatic window or
  layout resizes. Escape/selection restore the previously focused element (or
  anchor); outside click dismissal leaves focus on the clicked control and a
  non-dismissible popover keeps focus inside.
- NotificationManager / Toast (`Kit.NotificationManager`/`Kit.Toast` return
  `*fluent.NotificationManager`): `Toast{ID, Title, Message, Tone, Icon,
  ActionLabel, OnAction, HideDismiss, DismissLabel, TimeoutMS, Live,
  OnDismiss}` with `ToastTone` aliases (`ToastInformative`/`ToastSuccess`/
  `ToastWarning`/`ToastError`, also `ToastInfo`/`ToastDanger`; `ToastTone` is an
  alias of `InfoBarTone`), `ToastLive` (`ToastPolite` default, `ToastAssertive`
  default for Warning/Error), `ToastDismissReason` (`ToastDismissTimeout`,
  `ToastDismissManual`, `ToastDismissAction`, `ToastDismissClear`) and
  `ToastCorner` (`ToastTopLeft`, `ToastTopRight` default, `ToastBottomLeft`,
  `ToastBottomRight`; `ToastCorner*` aliases). Manager options:
  `NotificationLabel(label)`, `NotificationCorner(corner)`,
  `NotificationMaxVisible(n)` (default 3; 1 is a strict FIFO queue, larger
  values stack), `NotificationTimeout(ms)` (default 5000; negative persistent),
  `NotificationShowProgress(bool)` (default true), `NotificationPauseOnHover(
  bool)` (default true), `NotificationWidth(px)`, `NotificationDismissLabel(
  label)` (default "Dismiss notification"), `NotificationOnShow(func(id))`,
  `NotificationOnAction(func(id))`, `NotificationOnDismiss(func(id,
  reason))`, `NotificationControl(func(*NotificationManagerController))`
  (`Show`, `Dismiss`, `Clear`, `ActiveCount`, `QueuedCount`, `ActiveIDs`,
  `QueuedIDs`, `Animation`, `Tick`, `Reposition`, `Corner`, `SetCorner`,
  `MaxVisible`) and `DebugName(name)`. The wrapper exposes `Element`, `Show`,
  `Dismiss`, `Clear`, `ActiveCount`, `QueuedCount`, `TotalCount`, `ActiveIDs`,
  `QueuedIDs`, `Animation`, `Tick`, `Reposition`, `Corner` and `SetCorner`.
  `Toast.TimeoutMS` 0 uses the manager default, negative is persistent, positive
  overrides; ids are generated `toast-1`, `toast-2`, ... when empty and
  duplicates receive deterministic `-2` suffixes. Active cards stack from the
  configured corner inward without overlap (oldest to newest within the stack
  block, top corners top-down, bottom corners bottom-anchored), stay inside the
  viewport and leave overflow toasts queued when the next card would not fit.
  Cards use `Background1`/`Stroke2`/shadow16, a severity or custom icon,
  Body1Strong title, Body1 message, optional subtle action button, optional
  dismiss IconButton, and a bottom progress bar whose fill opacity animates
  linearly over the timeout (static with reduced motion); hovering a card
  pauses/resumes the timeout and progress when PauseOnHover is on. Polite
  toasts use the Status role (assertive toasts use Alert) with title/message
  name/description, documented as live-region semantics. Auto-dismiss,
  manual/action/clear dismissal, Toast.OnDismiss and manager OnDismiss reasons
  are deterministic; action clicks call Toast.OnAction then manager OnAction
  then dismiss with `ToastDismissAction`. Timeout animations advance with
  `App.Frame`/`Window.Run`; controller `Tick(seconds)` advances manual fallback
  timeouts when a native animation could not be created.
- Drawer / OverlayDrawer (`Kit.Drawer`/`Kit.OverlayDrawer` return `*fluent.Drawer`):
  `DrawerLeft`/`DrawerRight` side constants implement `DrawerOption` directly;
  `DrawerOverlay`/`DrawerInline` mode constants implement `DrawerOption`
  directly (default Overlay/Left); `DrawerTitle(title)`, `DrawerHeader(
  func(*wenyi.Element))`, `DrawerBody(func(*wenyi.Element))`, `DrawerFooter(
  func(*wenyi.Element))`, `DrawerLabel(label)` (Group/Dialog name default
  "Drawer"), `DrawerCloseLabel(label)` (default "Close drawer"),
  `DrawerScrim(bool)` (default true overlay), `DrawerCloseOnEscape(bool)`
  (default true), `DrawerCloseOnBackdrop(bool)` (default true overlay),
  `DrawerTrapFocus(bool)` (default true overlay/false inline),
  `DrawerRestoreFocus(bool)` (default true), `DrawerAutoFocus(bool)` (default
  true), `DrawerCloseButton(bool)` (default true), `DrawerOpen(bool)`,
  `DrawerOnOpen`, `DrawerOnClose`, `DrawerOnOpenChange(func(bool))`,
  `DrawerOnDismissed`, `DrawerControl(func(*DrawerController))` (`Open`, `Show`,
  `Close`, `Dismiss`, `Toggle`, `Reposition`, `Side`, `SetSide`), shared
  `Width`/`MinWidth`/`MaxWidth` (default 320/240/480 comfortable and
  280/200/420 compact, clamped to the viewport width), `Background`,
  `Border(width, color)`, `Radius`, `DebugName(name)` and
  `DrawerProps`/`OverlayDrawerProps` for the registry. The wrapper exposes
  `Element`, `Panel`, `Header`, `Body`, `Footer`, `Scroll`, `Open`, `Show`,
  `Close`, `Dismiss`, `Toggle`, `Reposition`, `Side` and `SetSide`. Overlay
  panels mount under the scene root (ZIndex 1000, shadow16) flush left/right
  with full viewport height and an optional full-viewport scrim; inline panels
  stay in parent flow (DisplayNone when closed) aligned start/end and sized to
  the clamped width. Header slots compose optional title text, arbitrary header
  content and the close IconButton; body content lives in a native scrolling
  ScrollArea filling the space between header and footer; footer slots compose
  arbitrary actions. Overlay default focus trapping disables outside focus
  targets and restores them on close; Escape/backdrop/close-button dismissal
  and programmatic Close/Dismiss follow configured policy, with focus restored
  to the previously focused element on Escape/close/close-button and left on
  the clicked control for backdrop dismissal. Call `Reposition()` after a
  programmatic window resize to recompute overlay position and inline/overlay
  width clamping.
- NavigationView (`Kit.NavigationView` returns `*wenyi.Element`):
  `NavigationViewGroups(groups ...NavigationViewGroup)` /
  `NavigationViewItems(items ...NavigationViewItem)` (items carry `ID`,
  `Label`, `A11yName`, `Icon`, `Disabled`; groups carry `Title`, `Items`),
  `NavigationViewSelected(index)` (default 0, -1 none),
  `NavigationViewSelectedID(id)`, `NavigationViewExpanded(bool)` (default
  true), `NavigationViewAdaptive(bool)` (default true),
  `NavigationViewBreakpoint(px)` (default 640), `NavigationViewTitle(title)`,
  `NavigationViewLabel(label)` (Group/List name default "Navigation"),
  `NavigationViewHeader(func(*wenyi.Element))` (header actions hidden in
  compact mode), `NavigationViewFooter(func(*wenyi.Element))` (always
  visible), `NavigationViewContent(func(*wenyi.Element))`,
  `NavigationViewOnSelect(func(index int))`,
  `NavigationViewOnExpandedChange(func(bool))`,
  `NavigationViewControl(func(*NavigationViewController))` (`SelectedIndex`,
  `SetSelected`, `Expanded`, `SetExpanded`, `Toggle`, `Refresh`,
  `ItemCount`), `DebugName(name)` and `NavigationViewProps` for the registry.
  The left pane uses `Background2` with a 1px right border and compact
  `NavigationViewMetrics`: 280/240 expanded, 48/40 icon-only collapsed,
  36/28 item rows, 40/32 header, 28/24 group headers and 32/28 toggle. Expanded
  rows show a leading icon and label; collapsed rows hide labels, title, group
  headers and header actions (no clipped labels) while keeping icons, selection
  indicator and footer actions. Grouped items render inside a native scrolling
  ScrollArea; selected rows use `SubtleBackgroundSelected` with a 3px brand
  indicator; disabled rows are non-focusable/non-selectable with disabled ink
  and a11y flags; hover/pressed/selected/focus states and WinUI focus rings are
  applied. Roving single-Tab-stop focus moves and selects with Up/Down/Home/End
  skipping disabled rows; Enter/Space/click select and invoke `OnSelect`.
  Accessibility uses Group root, List items container named by title/label,
  ListItem rows with Selected/Disabled flags and ValueNow 1/0, and Button
  toggle with Expanded flag and Expand/Collapse names. Adaptive mode starts
  collapsed below the breakpoint, restores on `Refresh()` after resizing wide,
  re-collapses below the breakpoint, and explicit SetExpanded/Toggle overrides
  adaptive collapse; expanded pane width clamps to the viewport. The content
  host fills remaining width. No theme or ambient state is added; the
  23-definition runtime table is unchanged.
- Breadcrumb (`Kit.Breadcrumb` returns `*wenyi.Element`):
  `BreadcrumbItems(items ...BreadcrumbItem)` where items carry `ID`, `Label`,
  `A11yName`, `Icon`, `Current`, `Disabled`, `OnClick`; the last item is
  current by default unless an item sets `Current` or
  `BreadcrumbCurrent(index)` overrides it (-1 for none). Options:
  `BreadcrumbSeparator(sep)` (canonical Fluent icon name renders as icon, other
  strings as literal text; default chevron mirrored in RTL),
  `BreadcrumbSeparatorIcon(icon)`, `BreadcrumbSeparatorText(text)`,
  `BreadcrumbOverflowLabel(label)` (default "More breadcrumbs"),
  `BreadcrumbMaxItems(n)` (0 unlimited; earlier items collapse while current
  stays visible), `BreadcrumbLabel(label)` (Group/List name default
  "Breadcrumb"), `BreadcrumbOnItemClick(func(index int))`,
  `BreadcrumbOnOverflowOpenChange(func(open bool))`,
  `BreadcrumbControl(func(*BreadcrumbController))` (`OverflowCount`,
  `VisibleCount`, `Width`, `SetWidth`, `MaxItems`, `SetMaxItems`, `Refresh`,
  `ItemCount`, `CurrentIndex`), shared `Size`, explicit `Width` (drives overflow
  collapse; 0 uses natural width), `RTL()`, `DebugName(name)` and
  `BreadcrumbProps` for the registry. Non-current items are subtle native
  Buttons with leading icon/label, hover/pressed/disabled states, focus rings
  and `List`/`ListItem` a11y roles; current items are non-interactive
  semibold rows with `Selected`/`ValueNow=1` and description "Current page".
  Separators are hidden decorative nodes (`RoleNone` + `Hidden`). Collapsed
  prefix items move into an accessible anchored generic `Menu` opened from the
  overflow button (Button role, Expanded flag, `Menu`/`MenuItem` roles,
  disabled rows preserved, focus restored on close). Roving single-Tab-stop
  Left/Right/Home/End focus skips disabled/hidden/current rows, wraps, and
  inverts in RTL; `SetWidth`/`SetMaxItems` preserve focus or move it to the
  overflow button / first visible interactive item as visibility changes. RTL
  reverses trail order, packs to the right edge, mirrors the default separator
  chevron and keeps overflow before trailing items. Compact toolbar heights
  come from the button size ramp and compact `BreadcrumbMetrics` reduce
  separator size, gap and padding. No theme or ambient state is added; the
  23-definition runtime table is unchanged.
- TeachingTip / Coachmark (`Kit.TeachingTip`/`Kit.Coachmark` return
  `*fluent.TeachingTip`): `TeachingTipTitle(title)`, `TeachingTipBody(body)`,
  `TeachingTipIcon(icon)`, `TeachingTipTone(tone)` (InfoBar tones; default
  informative), `TeachingTipLabel(label)` (fallback Dialog name "Teaching tip"
  / "Coachmark"), `TeachingTipAnchor(el)` or `TeachingTipPoint(x, y)` with
  `TeachingTipPlacement(TeachingTipTop/Bottom/Left/Right)` (aliases of
  `PopoverPosition`), `TeachingTipAtCorner(TeachingTipCorner)` with
  `TeachingTipTopLeft`/`TopRight`/`BottomLeft`/`BottomRight` (default TopRight
  when no anchor/point), `TeachingTipOffset(px)`, `TeachingTipArrow(bool)`
  (default true for anchor/point; corner placement always hides the arrow),
  explicit `Width`/`TeachingTipWidth`, `Height`/`TeachingTipHeight`,
  `MaxWidth`/`TeachingTipMaxWidth` (defaults 320/480 comfortable, 280/420
  compact), `TeachingTipPrimaryAction(label, fn)` /
  `TeachingTipSecondaryAction(label, fn)`, `TeachingTipCloseOnPrimary(bool)` /
  `TeachingTipCloseOnSecondary(bool)` (default true; callbacks run before close),
  `TeachingTipCloseButton(bool)` (default true), `TeachingTipCloseLabel(label)`
  (default "Close"), `TeachingTipStep(index, count)` (zero-based; renders
  "1 of 3"), `TeachingTipStepLabel(text)`, `TeachingTipLightDismiss(bool)`,
  `TeachingTipOutsideClick(bool)`, `TeachingTipCloseOnEscape(bool)`,
  `TeachingTipTrapFocus(bool)` (default false), `TeachingTipRestoreFocus(bool)`
  (default true), `TeachingTipAutoFocus(bool)` (default true; focuses primary,
  then secondary, close or first focusable control), `TeachingTipOpen(bool)`,
  `TeachingTipOnOpen`, `TeachingTipOnClose`, `TeachingTipOnOpenChange(bool)`,
  `TeachingTipOnDismissed(func(reason))` (reasons close/primary/secondary/
  light-dismiss/escape/programmatic), `TeachingTipOnDismiss(func())`,
  `TeachingTipOnStepChange(func(index, count))`, `TeachingTipOnNext(func(index))`,
  `TeachingTipOnPrevious(func(index))`, `TeachingTipControl(
  func(*TeachingTipController))`, shared `Background`, `Border`, `Radius`,
  `DebugName` and `TeachingTipProps`/`CoachmarkProps` for the registry. The
  controller/wrapper expose `Element`, `Surface`, `Arrow`, `Open`, `Show`,
  `ShowFor`, `ShowAt`, `ShowAtCorner`, `Close`, `Dismiss`, `Reposition`,
  `Placement`, `ResolvedPlacement`, `Corner`, `ResolvedCorner`, `SetPlacement`,
  `SetCorner`, `SetArrow`, `SetAnchor`, `StepIndex`, `StepCount`, `NextStep`,
  `PreviousStep`, `SetStep`, `SetTitle` and `SetBody`. The tip mounts a
  scene-root absolute surface (ZIndex 1000, shadow16, background/border/radius)
  with a Dialog role named by title/label and described by body, header
  icon/title/close button, optional step text, body text, right-aligned
  secondary/primary actions and an arrow canvas. Anchor/point placement flips
  and clamps inside the 8px work-area margin and positions the arrow on the
  resolved side; corner placement pins inside the margin without an arrow.
  Light-dismiss outside click leaves focus on the clicked control while
  Escape/close/actions/programmatic close restore focus per policy; optional
  focus trap disables outside focusables until close. `Reposition()` recomputes
  placement and clamping after programmatic resizes (surface width/height are
  clamped to the work area). No theme or ambient state is added; the
  23-definition runtime table is unchanged.
- TreeView (`Kit.TreeView` returns `*wenyi.Element`):
  `TreeViewNodes(nodes ...TreeNode)` where nodes carry `ID`, `Label`,
  `A11yName`, `Icon`, `Badge`, `BadgeColor`, `Children`, `Lazy`, `Expanded`,
  `Disabled`; `TreeViewLabel(label)` (List name default "Tree"),
  `TreeViewSelectionMode(TreeViewSingleSelection/TreeViewMultipleSelection)` or
  `TreeViewMultiSelect(bool)`, `TreeViewExpandedIDs(ids...)`,
  `TreeViewOnSelectionChange(func(ids []string))`,
  `TreeViewOnExpandedChange(func(id string, expanded bool))`,
  `TreeViewOnLazyExpand(func(id string) []TreeNode)`,
  `TreeViewOnActivate(func(id string))`,
  `TreeViewControl(func(*TreeViewController))`, shared `Width`, `Height`,
  `MinWidth`, `MaxWidth`, `MinHeight`, `MaxHeight`, `Grow`, `Background`,
  `Border`, `Radius`, `DebugName` and `TreeViewProps` for the registry. Default
  height is 240 comfortable / 200 compact; rows are 32/28px high with 16/14px
  indentation, 12/10px chevron, 16/14px icon, trailing 20/18px tint badge,
  fixed row height and a bounded virtual row-slot pool inside a native
  scrolling ScrollArea with top/bottom spacers (only viewport rows plus
  overscan exist regardless of tree size; debug names `.row[slot]` identify
  rendered virtual slots). Expansion/collapse and lazy child loading rebuild
  the flattened visible rows without destroying rows; lazy callback runs once
  per lazy node on first expansion and returned children become loaded.
  Disabled nodes render disabled ink, are skipped by pointer/keyboard
  navigation and selection, and keep layout stable. Roving single-Tab-stop
  focus supports Up/Down (skip disabled), Home/End, Left (collapse or parent),
  Right (expand or first enabled child), Enter (toggle expandable / select leaf
  + OnActivate) and Space (select/toggle); single selection follows focus,
  multiple selection toggles on click/Space/Enter. Controller methods:
  `SelectedIDs`, `SelectedID`, `Select`, `ToggleSelect`, `ClearSelection`,
  `IsSelected`, `Expand`, `Collapse`, `ToggleExpanded`, `IsExpanded`, `Focus`,
  `ScrollTo`, `FocusedID`, `VisibleRowCount`, `NodeCount`, `Refresh`. The
  current wenyi core A11yRole enum has no Tree/TreeItem roles, so the root uses
  List and rows use ListItem with Expanded/Selected/Disabled flags, ValueNow
  and a "Level N" description until upstream adds tree roles. No theme or
  ambient state is added; the 23-definition runtime table is unchanged.
- DataGrid (`Kit.DataGrid` returns `*wenyi.Element`):
  `DataGridColumns(cols ...DataGridColumn)` where columns carry `ID`, `Header`,
  `Width`, `MinWidth`, `MaxWidth`, `Align`, `HeaderAlign`, `Wrap`, `Sortable`,
  `Resizable`, `Filterable`, `Editable`, `Reorderable`, `Pinned`
  (`DataGridPinLeft`/`DataGridPinRight`/`DataGridPinNone`); `DataGridRows(rows ...[]string)`;
  `DataGridLabel(label)` (List name default "Data grid");
  `DataGridSelectionRow`/`DataGridSelectionCell`/`DataGridSelectionNone`
  (implement `DataGridOption` directly; default row),
  `DataGridSelectedRow(row)`, `DataGridSelectedCell(row, col)`,
  `DataGridRowHeight(px)`, `DataGridHeaderHeight(px)`, `DataGridLoading(bool)`,
  `DataGridEmptyText(text)` ("No rows"), `DataGridFilteredEmptyText(text)`
  ("No matching rows"), `DataGridLoadingText(text)` ("Loading..."),
  `DataGridSorts(sorts ...DataGridSortDescriptor)` (asc/desc descriptors with
  Column/ColumnID), `DataGridMultiSort(bool)`, `DataGridClientSort(bool)`
  (default true; false keeps app-owned row order), `DataGridClientFilter(bool)`
  (default true; false keeps app-owned rows), `DataGridSortComparator(func(col
  int, a, b string) int)`, `DataGridFilterMatcher(func(col int, cell, query
  string) bool)`, `DataGridFilter(col, query)` / `DataGridFilters(map[int]string)`,
  `DataGridOnSortChange(func([]DataGridSortDescriptor))`,
  `DataGridOnFilterChange(func(col int, query string))`,
  `DataGridColumnOrder(order ...int)`, `DataGridColumnReorder(bool)`,
  `DataGridOnColumnReorder(func(order []int))`,
  `DataGridCellEditable(func(row, col int) bool)`, `DataGridClientEdit(bool)`
  (default true; false leaves persistence to the app),
  `DataGridValidateCellEdit(func(row, col int, value string) string)`,
  `DataGridOnCellEditStart(func(row, col int))`,
  `DataGridOnCellEditCommit(func(row, col int, value string))`,
  `DataGridOnCellEditCancel(func(row, col int))`,
  `DataGridOnCellEditChange(func(row, col int, value string))`,
  `DataGridOnCellEditInvalid(func(row, col int, value, message string))`,
  `DataGridOnSelectionChange(func(row, col int))` / `DataGridOnSelect`,
  `DataGridOnHeaderClick(func(col int))`,
  `DataGridOnColumnResize(func(col int, width float32))`,
  `DataGridOnCellActivate(func(row, col int))`,
  `DataGridControl(func(*DataGridController))`, shared `Width`, `Height`,
  `MinWidth`, `MaxWidth`, `MinHeight`, `MaxHeight`, `Grow`, `Background`,
  `Border`, `Radius`, `DebugName` and `DataGridProps` for the registry. Column
  widths default to 140/120 comfortable/compact and clamp to MinWidth/MaxWidth
  (default min 48/40, max unlimited); non-wrapping cells render single-line
  with ellipsis, wrapping cells grow affected row heights via deterministic
  line estimation (base row height 32/28, header 36/32). The header row contains
  focusable header Buttons (Enter/Space/pointer cycles sort on `Sortable`
  headers, invokes `OnHeaderClick`, and shows asc/desc chevron indicators) and
  Resizable pointer resize handles (drag within min/max, `OnColumnResize`);
  focused resizable headers also resize with Alt+Left/Right (step 16/12px) and
  reorderable headers (column `Reorderable` or `DataGridColumnReorder(true)`)
  reorder by pointer drag or Alt+Shift+Left/Right within their pinned group,
  emitting `OnColumnReorder` and preserving focus. `Pinned` columns stay fixed
  at the leading/trailing edges while middle columns scroll horizontally through
  a native horizontal ScrollBar (shown when needed) with controller
  `HorizontalOffset`/`MaxHorizontalOffset`/`SetHorizontalOffset`/`ScrollToColumn`
  and automatic reveal on cell focus/keyboard navigation. `Filterable` headers
  add a focusable filter button opening an anchored
  Popover with a live TextBox and Clear button (filter button description
  reports active query, header description reports filtered state). Single or
  multi-column sorting uses stable client-side sorting with numeric/lexicographic
  default comparison or a custom comparator, cycling asc -> desc -> none;
  filtering uses case-insensitive substring containment or a custom matcher,
  combines columns with AND and shows `FilteredEmptyText` when no rows match.
  Selection is tracked by original row identity so opening/clearing filter
  popovers and sorting preserve the selected row; filtered-out selections are
  restored when filters clear. The body uses a native vertical ScrollArea with
  top/bottom spacers and a bounded virtual row-slot pool, rendering only
  viewport rows and their cells for large datasets. Selection supports row or
  cell mode with roving single-Tab-stop cell focus, pointer selection,
  arrow/Home/End/Enter/Space grid navigation, selected row/cell fills, hover/
  pressed states and `OnSelectionChange(row, col)` (col -1 for row selection;
  -1/-1 for none). `Editable` columns (or `DataGridCellEditable`) start an
  inline TextBox editor on Enter: Enter commits and restores focus to the cell,
  Escape cancels and restores focus, Tab/Shift+Tab commit and move to the
  adjacent cell, validation failures keep the editor focused with a red border,
  `OnCellEditInvalid`/`EditError`, and callbacks cover start/change/commit/cancel;
  ClientEdit(false) emits commit events while leaving row persistence to the app.
  Loading replaces rows with a Spinner and loading text;
  empty rows show the empty text; toggling loading preserves selection. The
  controller exposes `SelectedRow`, `SelectedCol`, `SelectRow`, `SelectCell`,
  `ClearSelection`, `FocusedCell`, `FocusCell`, `ScrollToCell`, `ColumnWidth`,
  `SetColumnWidth`, `RowCount`, `TotalRowCount`, `ColumnCount`,
  `RenderedRowCount`, `Loading`, `SetLoading`, `Refresh`, `Sorts`, `SetSorts`,
  `ToggleSort`, `ClearSort`, `Filter`, `SetFilter`, `ClearFilter`,
  `ClearFilters`, `FilterCount`, `IsFiltered`, `SetRows`, `ColumnOrder`,
  `SetColumnOrder`, `MoveColumn`, `HorizontalOffset`, `MaxHorizontalOffset`,
  `SetHorizontalOffset`, `ScrollToColumn`, `EditingCell`, `IsEditing`,
  `BeginEdit`, `CommitEdit`, `CancelEdit`, `EditValue`, `SetEditValue` and
  `EditError`. The current wenyi
  core A11yRole enum has no Grid/GridCell/ColumnHeader roles; the root uses
  List, body cells use ListItem with Row/Column descriptions and
  Selected/ValueNow, and header cells use Button roles until upstream adds grid
  roles. No theme or ambient state is added; the 23-definition runtime table is
  unchanged.
- FileListView: `FileListOnContextMenu(func(index int, x, y float32))` fires
  once on a right-button pointer-down on a row in both table and tree modes,
  after updating selection, with scene-space x/y suitable for
  `ContextMenu.OpenAt`. Left-click, double-click, scrolling and keyboard
  behavior are unchanged.
- View3D (`wenyi` type 26, `Kit.View3D` returns `*fluent.View3D`):
  explicit local viewport options `Width`/`Height` (default 320×240),
  `MinWidth`/`MinHeight`, `Grow`, `Padding`, `View3DCamera` (default
  `wenyi.DefaultCamera()`), `View3DClearColor` (or shared `Background`),
  `View3DMSAA` (native 1/4, default 4), `View3DDepth` (default on),
  `View3DPicking` (default on), `View3DRenderScale` (default 1),
  `View3DContinuous` (default off), callbacks `OnView3DCameraChanged`,
  `OnView3DTransformChanged(func(instance uint64))`,
  `OnView3DPicked(func(instance uint64, index int))` and `DebugName`. The
  typed wrapper forwards `SetCamera`/`Camera`, `SetClearColor`/`ClearColor`,
  `SetMSAA`/`MSAA`, `SetDepth`/`Depth`, `SetPicking`/`Picking`,
  `SetRenderScale`/`RenderScale`, `SetContinuous`/`Continuous`,
  `InstanceCount`/`LastInstance`, instance add/remove/clear/set and
  `SetInstanceTransform`, `Repaint`, `PickAt`/`PickInstanceAt`,
  `QueryCamera`/`ViewBounds`/`View3DCaps`, post-creation subscriptions and
  resource helpers `NewMesh`/`NewMaterial`/`NewInstance`/`AddMeshInstance`
  over the public `go-wenyi` App resource API (caller owns resources;
  `AddMeshInstance` destroys the instance if attachment fails). Tree kind is
  `"view3d"`. All state is per-element; no palette/theme derivation and the
  23-definition runtime table is unchanged.
- MediaView (`wenyi` type 29, `Kit.MediaView` returns `*fluent.MediaView`):
  explicit local options `Width`/`Height` (default 320×200),
  `MinWidth`/`MinHeight`, `Grow`, `Padding`, `MediaSource`,
  `MediaControlsVisible` (default on), `MediaAutoplay`, `MediaLoop`,
  `MediaVolume` (default native 1; explicit `MediaVolume(0)` silences),
  `MediaMuted`, `MediaPlaybackRate`, `MediaAudioOnly`,
  `MediaBackgroundColor` (or shared `Background`), `MediaControlColor`,
  `MediaTrackColor`, `MediaAccentColor`, `MediaControlHeight` (native
  `[20,120]`, default 36), callbacks `OnMediaStateChanged`,
  `OnMediaMetadataChanged`, `OnMediaPositionChanged`, `OnMediaEnded`,
  `OnMediaError`, `OnMediaBuffering`, `OnMediaBackendUnavailable` and
  `DebugName`. Colors zero values keep native defaults and are never derived
  from the Kit palette. The typed wrapper forwards source/state/position/
  duration/volume/muted/loop/autoplay/rate/controls/audio-only/backend/
  explicit-color/control-height properties, actions (`Play`, `Pause`, `Stop`,
  `Toggle`, `SeekTo`, `SeekRelative`, `SetVolumeAction`, `Mute`, `ToggleMute`,
  `Reload`), queries (`QueryState`, `QueryPosition`, `QueryDuration`,
  `QueryBackend`/`Backend`) and subscription methods. No codec, audio device
  or media-core export is bound; libwenyi loads the optional external core and
  a missing backend leaves a valid component in `MediaStateError` with
  structured `StatusUnsupported` errors and backend-unavailable diagnostics.
  Tree kind is `"media_view"`; the 23-definition runtime table is unchanged.
- ScrollArea / ScrollBar (`Kit.ScrollArea` returns native `*wenyi.Element`,
  `Kit.ScrollBar` returns native `*wenyi.Element`, registered as
  `fluent.scrollarea`/`fluent.scrollbar`):
  `ScrollAreaProps`/`ScrollAreaOption` and `ScrollBarProps`/`ScrollBarOption`
  with `ScrollAreaHorizontal(bool)`, `ScrollAreaHeight(px)`,
  `ScrollAreaWidth(px)`, `ScrollAreaGrow(bool)`,
  `ScrollAreaContent(func(*wenyi.Element))`,
  `ScrollAreaTrackColor/ThumbColor/ThumbHoverColor/ThumbPressedColor(color)`,
  `ScrollAreaThickness(px)`, `ScrollAreaRadius(px)`; standalone
  `ScrollBarHorizontal(bool)`, `ScrollBarValue/Min/Max`, `ScrollBarThickness`,
  `ScrollBarGrow`, the same color/radius overrides and
  `ScrollBarOnValueChange(func(float64))`. Defaults come from the explicit
  per-Kit `Palette.ScrollbarColors()` and `Design.Metrics.Scrollbar`
  (comfortable 12px/6px, compact 10px/5px); `Kit.ApplyScrollbarStyle` applies
  the same recipe to raw wenyi ScrollArea/ScrollBar elements. Kit-owned
  scrolling surfaces (TreeView, DataGrid including horizontal hscroll,
  NavigationView, Drawer body and gallery shell) use the same recipe. No
  theme or ambient state is added; the 23-definition runtime table is
  unchanged.

Every Fluent component root and kit-composed child carries a deterministic,
language-independent `debug_name` in `Window.DumpTree()` output: roots default
to `<namespace>.<component>` (`fluent.button`, `fluent.textbox`,
`fluent.tabs`, ...), and composed children derive from the root
(`fluent.button.label`, `fluent.button.icon`, `fluent.textbox.underline`,
`fluent.checkbox.overlay`, `fluent.tabs.tab[0]`, `fluent.dialog.scrim`,
`fluent.filelist.canvas`, ...). `DebugName(name)` or the matching
`Props.DebugName` field replaces the root name and scopes child names without
affecting layout, painting, events or accessibility; empty names keep the
default. The same option and prop work through registry props and the 23
runtime definitions (`RuntimePropDebugName`). See
`docs/fluent-design.md` §6 for the full naming scheme.

Registry factories accept `nil`, the props struct value, or a pointer to it;
any other options value returns a clear `unsupported options type` error.
`App.Use` rejects duplicate kit names per App; two differently named Kits with
different palettes can coexist in one App and remain isolated, and additional
third-party kits (for example a `tiny` test kit) compose in the same tree.

## Fidelity notes and limitations

The kit targets official WinUI 3 / Fluent 2 geometry and tokens within the
public wenyi C ABI. Known public-API limits are documented with exact causes in
[`docs/fluent-design.md`](docs/fluent-design.md) §4. Summary:

- Native Checkbox, Radio, Toggle, Range, ProgressBar fill and Spinner dots use
  fixed neutral core colors; the kit paints Fluent accents with paint-only
  Canvas overlays (checkbox/radio/switch/slider/spinner) or child layers
  (progress surface bleed, rounded track and fill), keeping native hit testing,
  focus, keyboard and accessibility on the parent control.
  `OnSurface(color)` declares the opaque backdrop behind overlay-painted
  controls (`Background1` by default), including the ProgressBar surface bleed.
- Checkbox/Radio/Switch rows use the shared 24/32/40px control ramp with 16/20/24
  indicators, 40×20 medium and 32×16 small switches. The WinUI 3 check/mixed
  glyphs come from the loaded icon font; when no icon font is available they
  fall back to vector Canvas marks. Overlay Canvas masks cover the core's fixed
  intrinsic indicator/track nodes and compensate the internal flex gap so the
  visible WinUI 3 geometry determines spacing.
- Indeterminate ProgressBar segment travel (32% horizontal / 30% vertical over
  a 1.2s linear cycle) is advanced by the runtime coarse ticker
  (`rc.Tick`/`OnFrame`), because the core's indeterminate tick emits no event;
  direct scene `Kit.ProgressBar` instances keep the static start phase, and
  `SetIndeterminate` after creation is not observable. Slider overlays assume
  an explicit width (default 240px) and `Grow()` sliders keep native visuals.
  Spinner overlay size is fixed at creation.
- Focus rings for Buttons, IconButtons, Tabs, interactive Cards, Checkbox,
  Radio, Switch and Slider use a kit-composed WinUI 3 double ring (2px outer
  `colorStrokeFocus2` + 1px inner `colorStrokeFocus1`) toggled by native focus
  events, without shifting layout. The ring follows the native focus-visible
  state: mouse clicks keep logical focus without painting the keyboard ring,
  while keyboard/programmatic focus shows it. Inputs paint the host
  top/left/right outline with the brand/invalid focus accent (`SetFocusStyle`)
  and add a paint-only 2px bottom focus underline for pointer, keyboard and
  programmatic focus, so the underline visibly joins the side borders;
  unfocused rest/hover/pressed/disabled/invalid states keep uniform 1px state
  borders (per-side border colors are not expressible in `wy_style`).
- High-contrast palette (`HighContrastPalette()`,
  `HighContrastPaletteFromSystem(theme)`, `HighContrastDesign()`): opaque
  black surfaces, white text/strokes, yellow brand/focus accent, bright
  severity fills/icons and visible borders for buttons, inputs, selection
  controls, tabs, cards, badges, InfoBars, dialogs and tooltips. The palette is
  an explicit value passed to `WithPalette`/`WithDesign`; there is no system
  theme lookup or global state. `Palette.IsHighContrast()` identifies it and
  `Palette.WinUI()` returns matching opaque high-contrast chrome.
- Native Button labels are created with fixed dark ink; the kit pushes Fluent
  text styles after creation. Icon+label Buttons/Tabs compose icon-font and
  label-font children inside the native Button using the recipe leading padding
  directly (the core honors the explicit style gap, zero when unset); icon-only
  Buttons use the icon font directly. Transparent button fills use alpha 1/255
  to avoid the core's browser-gray fallback, and a 1px border is always
  explicit.
- Inputs with `Invalid()` paint a Canvas error indicator (red disc with
  on-brand exclamation) inside the right edge and reserve the right padding;
  TextArea does the same at the top-right. Unfocused inputs keep uniform state
  border colors on top/left/right and paint the 1px bottom stroke (rest/hover/
  pressed/disabled/invalid) with a paint-only absolute container inset by the
  corner radius; focused inputs apply the brand/invalid focus accent to the
  host outline via the native focus style and expand the same bottom overlay to
  2px so the underline joins the focus-colored side and top outline. The host
  reserves the bottom border in padding so the overlay stays inside the clipped
  padding box. Single-layer shadows apply the official key layer.
- InfoBar responsive layout and action (`infobar_test.go`): wide inline
  title/message layout and narrow stacked fallback at explicit widths,
  responsive Refresh after window resize, controller Mode/Horizontal/Responsive/
  SetResponsive/SetWidth/Refresh and custom breakpoint, InfoBarAction slot
  trailing/stacked placement with action-before-dismiss Tab order and no-action
  absence, wrapping messages growing horizontal surface height, overlay
  icon/dismiss alignment to the title line, Dismissible callback/hide, all four
  severity tone backgrounds with actions, compact density responsive metrics
  and horizontal layout;
- InfoBar uses the WinUI 3 severity resource colors, 48px minimum height and
  16px layered filled severity glyphs with a deterministic outline fallback;
  WinUI 3's informational icon normally uses the user's system accent color,
  which the public API does not expose, so the explicit palette brand accent is
  used. `InfoBarHorizontal(true)` lays title and message inline when the
  available width reaches the responsive breakpoint (480 comfortable / 420
  compact) and falls back to the stacked column at narrow widths while
  preserving icon/dismiss overlay alignment and wrapping height; explicit
  widths, `InfoBarController.SetWidth` and `Refresh` recompute the mode, and
  `InfoBarAction` hosts custom action content with action-before-dismiss Tab
  order. ContentDialog uses the WinUI 3 `SolidBackgroundFillColorBase` /
  `LayerFillColorAlt` layers and a 24px padded command space with equal-width
  stretched Primary (left) and Secondary (right) buttons; transition animations
  and Mica/Acrylic backdrop materials are not available in the public style
  API. Tooltip uses the WinUI 3 320px max width, 9/6/9/8 padding and
  `SurfaceStrokeColorFlyout` border.
- ListView is built on the public native List: rows are plain fixed-height text
  (28/32/36px kit density ramp, core 8px horizontal row padding), selection is
  by index/event, and the public Go binding exposes no data/text provider or
  batch item setter. State-style slots are applied per row: hover, pressed and
  selected rows use `SubtleBackgroundHover`, `SubtleBackgroundPressed` and
  `SubtleBackgroundSelected` with 4px radius while the list host keeps its base
  surface; a configured host border follows keyboard/programmatic focus via the
  public focus callback without layout shift. The core materializer retains a
  bounded window relative to the first visible row, so long lists materialize
  visible rows after scrolling past the retention window (regression covered at
  row 500); see `docs/fluent-design.md` §4.
- ListView row text remains plain fixed-height single-line text (no row
  templates/icons), and per-row hover/pressed/selected fills are provided by the
  base List state-style recipe.
- `Kit.FileListView` is a Canvas-backed Fluent file table/tree: aligned
  Name/Size/Type/Modified columns, native Windows system folder icon for
  folders and one generic system file icon for all non-folders (loaded once
  per App through `go-wenyi` `LoadSystemIcon` + `App.NewTexture`; plain neutral
  vector fallback when shell icons are unavailable), selected/hover fills,
  wheel/keyboard/double-click interaction, tree mode with indentation/chevrons,
  right-click row context-menu callback with scene pointer coordinates, and
  one-call bulk `SetItems` for large archives. `FileItemKind` is retained for
  source compatibility; icon selection never parses filenames or extensions,
  and `FileItemFile` names the neutral non-folder kind.
- `Kit.ContextMenu` wraps the public native ContextMenu component (type 28)
  with Fluent local surface/border/radius/typography defaults, provider-backed
  rows (disabled/separator flags, per-item accessibility names), open-at-point,
  close/dismiss, attach-to-target, item updates and activation/dismissal
  callbacks. `fluent.contextmenu` is registered in the scene factory registry;
  the 23-definition runtime table is unchanged (runtime Text now carries the
  selectable prop).
- `Kit.Term` wraps the public native Term component (type 27) built on
  libvterm inside wenyi; the library owns parsing, rendering, scrollback,
  selection, search, input encoding and accessibility. The kit only supplies
  explicit local options: default 80x24 grid at 8x16 cells, 14px font (using
  the Kit's loaded regular font when available), host size derived from
  cols*cellWidth by rows*cellHeight unless `Width`/`Height` are set, and
  explicit per-element color/palette options. Terminal colors are not derived
  from the Kit palette and no theme is introduced; zero colors keep native
  defaults. The native terminal uses the loaded Segoe UI text font (not a
  bundled monospace face), so pass an explicit `TermFont` handle if a
  monospace face is loaded. `fluent.term` is registered in the scene factory
  registry; the 23-definition runtime table is unchanged.
- `Kit.View3D` wraps the public native View3D component (type 26) and the
  public `go-wenyi` 3D resource helpers (`App.NewMesh`, `App.NewMaterial`,
  `App.NewInstance`). Geometry, camera/render state, picking, accessibility,
  software/GPU painting and resource lifetime stay in wenyi/go-wenyi; the kit
  only supplies explicit local options, default 320×240 host geometry,
  callbacks and typed forwarding methods. Instances/resources are created and
  destroyed through the public API, not by kit-owned hidden state. 3D
  animation, GPU/real-device 3D and non-Windows adapters remain outside this
  kit's headless-software verification; `fluent.view3d` is registered in the
  scene factory registry and the 23-definition runtime table is unchanged.
- `Kit.MediaView` wraps the public native MediaView component (type 29) with
  explicit local transport/color options and callbacks. The kit ships no codec,
  audio backend or media-core export and derives no colors from the Kit
  palette; playback is delegated by libwenyi to an optional external media
  core (`WENYI_MEDIA_CORE` or platform default discovery). A missing core
  leaves the component valid in `MediaStateError` with structured errors and a
  backend-unavailable callback. Real codecs, audio devices, real media files
  and real-device GPU playback are not claimed; deterministic Windows headless
  software tests cover the unavailable fallback and the test-only fixture core
  when available. `fluent.mediaview` is registered in the scene factory
  registry and the 23-definition runtime table is unchanged.
- Button variants: `Kit.ToggleButton`, `Kit.MenuButton`, `Kit.SplitButton`,
  `Kit.CompoundButton` and `Kit.HyperlinkButton` compose a native Button (or a
  Row of two native Buttons for SplitButton) with the shared ButtonRecipe
  geometry/state colors, icon+label or stacked label+secondary content,
  WinUI double focus ring, disabled/loading states, compact density and
  ContextMenu-backed anchored menus for MenuButton/SplitButton; the 23-definition
  runtime table is unchanged.
- Dropdown (`Kit.Dropdown` / `fluent.dropdown`) uses the documented public
  absolute-layout fallback until wenyi exposes a generic overlay primitive
  (`dingtongbin/wenyi#55`): the option popup is a scene-root absolute List
  container with ZIndex 1000, viewport-clamped/flipped placement and a
  height-limited clipped list with wheel/keyboard scrolling. Closing from an
  option/key callback hides the popup immediately and destroys it safely before
  the next open; closing from trigger/controller destroys it immediately.
  Options support disabled/icon/description content and ListItem a11y flags;
  the trigger is a Button with Expanded/Disabled flags and ValueNow. No theme
  or ambient state is added; the 23-definition runtime table is unchanged.
- Combobox (`Kit.Combobox` / `fluent.combobox`) uses the same documented
  public absolute-layout popup fallback as Dropdown (`dingtongbin/wenyi#55`):
  the native Input stays focused while the scene-root absolute List popup is
  rebuilt on filter changes and clamped/flipped inside the work area with a
  height-limited scrolling list. Selection-only vs free-text policies,
  case-insensitive default/custom filtering, empty/loading/disabled/invalid
  states, keyboard/outside-click handling and ListItem a11y roles are covered
  by headless tests. No theme or ambient state is added; the 23-definition
  runtime table is unchanged.
- Calendar and DatePicker: `Kit.Calendar` is a fixed six-week month grid of
  native day Buttons with roving focus (one Tab stop, arrows/Home/End/PageUp/
  PageDown/Shift+PageUp/PageDown navigation across months/years), today/
  selected/range/disabled rules and localization hooks; `Kit.DatePicker` is a
  formatted editable native Input with live parse/validation, conditional
  clear action and a scene-root absolute Calendar popup using the same
  documented public absolute-layout fallback as Dropdown/Combobox
  (`dingtongbin/wenyi#55`) with clamped/flipped placement, Escape/Tab/outside
  dismissal and input focus restoration. Dates are normalized to UTC
  midnight date-only values; no theme or ambient state is added and the
  23-definition runtime table is unchanged.
- TimePicker (`Kit.TimePicker` / `fluent.timepicker`) is a formatted editable
  native Input with 12/24-hour and optional seconds formatting, custom AM/PM
  labels, minute/second step, min/max bounds, midnight rollover, clear/invalid/
  disabled states and a scene-root absolute multi-column popup using the same
  documented public absolute-layout fallback (`dingtongbin/wenyi#55`) with
  clamped/flipped placement and Escape/outside dismissal. No theme or ambient
  state is added; the 23-definition runtime table is unchanged.
- ColorPicker (`Kit.ColorPicker` / `fluent.colorpicker`) is a native Input
  with a leading swatch trigger button, trailing chevron, hex/RGB/HSV
  formatting/parsing, optional alpha channel/slider, preset/recent swatch
  palettes and a clamped/flipped scene-root absolute swatch popup using the
  same documented public absolute-layout fallback (`dingtongbin/wenyi#55`)
  with checkerboard alpha previews, arrow-key navigation and Escape/Tab/
  outside-click dismissal. No theme or ambient state is added; the
  23-definition runtime table is unchanged.
- TagPicker / PeoplePicker (`Kit.TagPicker`, `Kit.PeoplePicker` /
  `fluent.tagpicker`, `fluent.peoplepicker`) share a single-line token-input
  primitive with reconciled removable chips, an editable query input, async
  loading/empty suggestion rows, duplicate/max-count enforcement, optional
  custom token creation, a scene-root absolute suggestion popup using the same
  documented public absolute-layout fallback (`dingtongbin/wenyi#55`), and a
  PeoplePicker adapter that renders deterministic initials avatars on chips
  and suggestions. No theme or ambient state is added; the 23-definition
  runtime table is unchanged.
- Menu (`Kit.Menu` / `fluent.menu`) is a generic popup menu with icons,
  display accelerators, separators, disabled rows, checkable/radio states and
  nested submenus, using the same documented scene-root absolute popup fallback
  as the other popup controls (`dingtongbin/wenyi#55`) with viewport clamping/
  flipping for root and submenu panels, keyboard/typeahead navigation, focus
  restoration and Menu/MenuItem accessibility roles. No theme or ambient state
  is added; the 23-definition runtime table is unchanged.
- MenuBar (`Kit.MenuBar` / `fluent.menubar`) composes top-level native Button
  triggers with anchored generic Menu drop-downs, roving horizontal focus
  (single Tab stop, Left/Right wrap skipping disabled items), Down/Up/Enter/
  Space/click opening, open-menu Left/Right switching across top-level menus,
  hover switching and optional `MenuBarOpenOnHover`, Alt+mnemonic parsing
  (`&File` or `AccessKey`) plus a controller `OpenMnemonic` hook, Menu/MenuItem
  roles with Expanded/Disabled/Focusable flags, and reflow/open placement after
  window resizing. Use it for in-window Fluent application menus; native OS
  window menus remain the right choice for the system menu bar, OS-global
  shortcuts or platform screen-reader menus. No theme or ambient state is
  added; the 23-definition runtime table is unchanged.
- CommandBar (`Kit.CommandBar` / `fluent.commandbar`) is a horizontal toolbar
  of subtle Button actions with icon+label or square icon-only modes,
  separators, toggle actions (brand checked state, Checked/ValueNow a11y),
  menu actions backed by anchored generic Menus with nested submenus, secondary
  actions and responsive overflow collapsing into an overflow Menu at an
  explicit `Width` (or controller `SetWidth`/`Refresh`), roving single-Tab-stop
  focus, RTL ordering with inverted arrows, and compact density metrics. No
  theme or ambient state is added; the 23-definition runtime table is
  unchanged.
- Popover / Flyout (`Kit.Popover`, `Kit.Flyout` / `fluent.popover`,
  `fluent.flyout`) host arbitrary content in a styled scene-root absolute
  surface using the documented public absolute-layout fallback
  (`dingtongbin/wenyi#55`) with all four placement sides, viewport flipping/
  clamping, offset, optional arrow, modal scrim, configurable light-dismiss/
  outside-click/Escape policies, focus trap/restore, scroll repositioning and
  controller `Reposition` after resizes. No theme or ambient state is added;
  the 23-definition runtime table is unchanged.
- NotificationManager / Toast (`Kit.NotificationManager`, `Kit.Toast` /
  `fluent.notificationmanager`, `fluent.toast`) host transient toast cards under
  the scene root at a configured corner with severity tones, title/message,
  action and dismiss buttons, timeout/progress animation, FIFO queue/stack
  policy bounded by the viewport, hover pause, reduced-motion static progress,
  deterministic dismiss reasons/callbacks and polite/assertive Status/Alert
  live-region roles. No theme or ambient state is added; the 23-definition
  runtime table is unchanged.
- Drawer / OverlayDrawer (`Kit.Drawer`, `Kit.OverlayDrawer` / `fluent.drawer`,
  `fluent.overlaydrawer`) present a left/right side panel in overlay mode
  (scene-root absolute full-height panel with optional scrim, shadow, backdrop
  and Escape dismissal and default focus trapping/restoration) or inline mode
  (in-flow panel hidden with DisplayNone when closed), with viewport-clamped
  width bounds, header/body/footer slots and a scrolling body ScrollArea,
  close button, callbacks, controller and compact `DrawerMetrics`. No theme or
  ambient state is added; the 23-definition runtime table is unchanged.
- NavigationView (`Kit.NavigationView` / `fluent.navigationview`) renders a
  grouped left navigation pane with leading icons, brand selection indicator,
  title, header/footer action slots, scrolling item ScrollArea, content host,
  adaptive icon-only collapse below the breakpoint (or explicit collapse),
  roving Up/Down/Home/End keyboard focus/selection, List/ListItem a11y
  current/selected state, controller selection/expanded/refresh API and compact
  `NavigationViewMetrics`. No theme or ambient state is added; the
  23-definition runtime table is unchanged.
- Breadcrumb (`Kit.Breadcrumb` / `fluent.breadcrumb`) renders a horizontal
  navigation trail with item labels/icons/disabled/current semantics, icon or
  text separators, overflow collapse of earlier items into an anchored
  accessible Menu at an explicit Width or MaxItems, roving keyboard focus with
  RTL order/arrow inversion, List/ListItem/Selected a11y state, controller
  width/max-items API and compact `BreadcrumbMetrics`. No theme or ambient
  state is added; the 23-definition runtime table is unchanged.
- TeachingTip / Coachmark (`Kit.TeachingTip`, `Kit.Coachmark` /
  `fluent.teachingtip`, `fluent.coachmark`) show anchored first-run guidance
  or tutorial steps at an element, point or viewport corner with title, body,
  tone icon, primary/secondary/close actions, pointer arrow, placement
  flipping/clamping, light-dismiss/Escape/focus policies, dismiss reasons,
  coachmark step state/callbacks, controller content/placement/step control and
  compact `TeachingTipMetrics`. No theme or ambient state is added; the
  23-definition runtime table is unchanged.
- TreeView (`Kit.TreeView` / `fluent.treeview`) renders hierarchical nodes with
  expand/collapse chevrons, leading icons, trailing tint badges, single/multi
  selection, lazy child loading, disabled-node skipping, roving keyboard
  navigation, a bounded virtual row pool over a native scrolling ScrollArea,
  List/ListItem a11y fallback states, controller selection/expansion/focus/
  scroll/refresh API and compact `TreeViewMetrics`. No theme or ambient state
  is added; the 23-definition runtime table is unchanged.
- DataGrid (`Kit.DataGrid` / `fluent.datagrid`) renders read-only or inline-
  editable tabular data with stable/clamped column widths, ellipsis or wrapped
  variable-height rows, sortable/filterable focusable headers with asc/desc
  indicators and anchored filter popovers, pointer/keyboard column resizing and
  reordering, leading/trailing pinned columns under horizontal scroll, inline
  cell editing with validation/focus lifecycle, virtualized rows in a native
  scrolling ScrollArea, row/cell selection with keyboard grid navigation,
  stable single/multi-column client-side sorting with custom comparators,
  AND-combined client-side filtering with custom matchers and filtered-empty
  state, original-row selection preservation across sort/filter, empty/loading
  states, controller width/selection/focus/scroll/sort/filter/rows/order/
  horizontal-offset/editing control and compact `DataGridMetrics`. No theme or
  ambient state is added; the 23-definition runtime table is unchanged.
- Text wraps only when its style width is explicit; `Kit.Text` uses `width:
  100%` in vertical containers. Long native Tooltip copy may still not wrap.
  The gallery uses flat WinUI 3 Settings-style cards (`Background1`, 8px radius,
  1px `CardStrokeColorDefaultSolid` hairline, no resting shadow) rather than
  backdrop materials.
- Windows system icon fonts are loaded per App when present (`SegoeIcons.ttf`,
  `segmdl2.ttf`, `seguisym.ttf`); no Microsoft font binaries are bundled. If no
  PUA icon font loads (or `Design.Icons.UseVectors` forces vector mode), named
  icons render the original bundled vector subset on a Canvas with the resolved
  semantic color at 16/20/24 or explicit sizes; icons missing from the vector
  map fall back to deterministic Unicode symbols with the label font.
- Text prefers Segoe UI Variable (`SegUIVar.ttf`) with static Segoe UI weights
  (`segoeui.ttf`, `seguisb.ttf`, `segoeuib.ttf`) as fallback; without those
  files the kit uses wenyi's default font and weight contrast is lost.
- Dialog scrim covers the dialog's parent content box (parent dialogs to a
  full-window container for a full-window scrim). Tabs destroy/rebuild the
  active panel lazily because hidden nodes still occupy layout in the core.
  Closable Tabs add per-tab close buttons (sized 20/16 comfortable/compact) with
  close requests without activating, middle-click close, Delete-key close and
  controller RemoveTab; reentrant removed-tab element destruction is deferred
  and hidden/unnamed until the next safe operation. Tabs collapse tabs that do
  not fit the explicit or available width into a trailing overflow Menu while
  keeping the selected tab visible, reveal selected tabs on keyboard/controller
  selection, and refresh after programmatic resizes via controller Refresh/
  SetWidth. Native Badge is replaced by a Row+Text composition for correct label ink.
  Native Divider spans the full available axis; use `Inset()` for 12px insets.
- Contextual symbols such as checkbox check marks, radio rings, switch tracks,
  slider rails and spinner arcs are geometric Canvas shapes (with the checkbox
  glyph using the icon font where available); they are not hand-drawn icon
  approximations. Kit-owned ScrollArea/ScrollBar surfaces use the explicit
  per-Kit Fluent scrollbar tokens (track/thumb/hover/pressed, thickness/radius)
  through public wenyi properties; raw scroll surfaces can opt in with
  `Kit.ApplyScrollbarStyle`.

## Demo: `examples/fluent-gallery`

A WinUI 3-style Fluent 2 component gallery driven by the native application
runtime. It is organized as a documentation-style gallery rather than a loose
card wall: a persistent app bar (brand, live AppStore status, Reset, New item,
light/dark palette action and a `中 / EN` language toggle), a 240px left
navigation pane with grouped `GET STARTED` / `COMPONENTS` / `PATTERNS`
sections, scrollable content with page headers and a single shared
example-card template, and a responsive 1/2/3-column grid (breakpoints at
1000px and 1180px; the app bar drops the brand tag and tightens the status
column below 1000px so all actions stay visible). Every page is documented
in [`docs/gallery.md`](docs/gallery.md); its 14 sections are:

| Section (`--section` id) | Content |
| --- | --- |
| `overview` | Purpose page: six interactive quick-entry cards, design principles, and a live workspace tile with bound status, quota value/progress, palette, runtime/font summary and navigation actions. |
| `foundations` | Brand/neutral/status token palettes with live hex, display/body typography samples, icon library with loaded-font note, radii and elevation `Surface` samples. |
| `buttons` | Appearance × size matrix (24/32/40), icon+label and icon-only buttons, disabled appearances. |
| `inputs` | TextBox sizes and states (default, placeholder, read-only, disabled), TextArea sizes, required/invalid Fields with hints and errors. |
| `selection` | Checkbox (checked, unchecked, mixed, disabled, sizes), Radio groups, Switches plus runtime Toggle alias, shared 24/32/40 control ramp. |
| `sliders` | Bound storage-quota slider with selector percentage, size ramp, disabled and stepped ranges. |
| `progress` | Determinate tone/thickness matrix, bound stepped progress, runtime-tick animated indeterminate bar and vertical bars, 16–44px spinner ladder with inverted spinner. |
| `badges` | 7-color × 4-appearance badge matrix, sizes/shapes/icons, horizontal/vertical/inset dividers. |
| `infobars` | WinUI 3 severity surfaces and layered filled icons for info/success/warning/danger tones, wrapping messages, persistent (non-dismissible) status. |
| `collections` | Underline Tabs with lazy panels and scoped bindings, keyed badge collection via `ReconcileChildren` with Add item/Reset flow. |
| `catalog` | Direct public `Kit.*` constructors for every exported component family (actions/inputs/status, pickers/calendars, data/navigation/skeletons, menus/overlays/engine wrappers) plus explicit comfortable and compact density examples with headless layout/geometry assertions. |
| `overlays` | Bound ContentDialog trigger/state (WinUI 3 content layer + equal-width Create/Cancel command space), anchored default/delayed/inverted tooltips. |
| `form` | Form pattern: profile fields, validation, choices, quota slider, Save/Discard/Reset actions, live preview and live form-state summary (2:1 layout on wide windows, stacked below). |
| `status` | Sync & status pattern: bound quota slider/progress, ticking spinners, timer-bound Update channel bar, dismissible InfoBar notice. |

The demo installs explicit primary and alternate-palette kits on the runtime
(`InstallRuntime`), registers a `/gallery` route whose page builder composes
runtime components, and owns visible state in an AppStore slice with
transactions. Native property bindings (`BindSlice`/`BindSelector`) update the
app-bar and workspace status, profile inputs, live preview title/visibility,
checkbox/radio/switch states, quota slider/progress bars, form-state values,
step/update progress and dialog open/body state inside native commits. The
keyed badge collection uses `ReconcileChildren`; dialog Create appends a store
item and reconciles one batch; Reset updates the store and reconciles back; an
owner-thread page task timer advances the Status pattern's Update bar. The
palette action swaps explicit primary/alternate Kit runtime definitions and
rebuilds the view on the next frame while preserving section, tab and store
state. All 23 runtime component definitions are instantiated across the
sections. No theme/global palette is introduced; gallery ScrollAreas use the
explicit per-Kit Fluent scrollbar tokens and update with light/dark palette
rebuilds.

**Config (`github.com/dingtongbin/go-wenyi/config`).** Gallery startup owns a
typed config service whose live values live in its own native AppStore slice
(`config.DefaultSliceID`, distinct from `gallery.state`), with the schema:

| Key | Kind | Default | Validation | Env (`WENYI_GALLERY_` prefix) |
| --- | --- | --- | --- | --- |
| `ui.locale` | string | `en` | `en` or `zh-Hans` | `WENYI_GALLERY_UI_LOCALE` |
| `ui.section` | string | `overview` | known section id | `WENYI_GALLERY_UI_SECTION` |
| `ui.items` | int64 | `6` | `1..32` | `WENYI_GALLERY_UI_ITEMS` |

Layers resolve in ascending precedence: defaults < JSON file (`--config
<file.json>`, flat object keyed by the same keys) < environment < explicit
overrides. CLI flags `--locale`, `--section` and `--tab` are passed as typed
overrides; `--section` wins over `--tab`, and an explicit `--tab 0` overrides
the config file. Invalid files, environment values or flags fail startup with
exit code 2 and leave no service slice behind; `cfg.Reload()` applies all
layers in one native transaction and rolls back completely on invalid input.

**i18n (`github.com/dingtongbin/go-wenyi/i18n`).** The gallery owns one
`i18n.Service` per App (its own native locale slice) and loads embedded
catalogs `catalogs/en.json` and `catalogs/zh-Hans.json` covering every visible
string: shell actions, navigation groups and labels, all 13 section headers,
tile titles/purposes, labels, buttons, hints/errors, dialogs, tooltips, status
messages and formatted/plural output. All prose is accessed through an
instance-owned localizer (`localizer.go`); `copy.go` keeps only structural
IDs/icon/key metadata and there is no package-global locale or copy state.
Interpolation and `TranslatePlural` drive formats such as item counts
(`1 item` / `6 items`, `1 个项目` / `6 个项目`) and dynamic status descriptors.
The app-bar `中 / EN` action calls `SetLocale` in one native transaction; the
service subscription stages one deferred view rebuild that preserves the
gallery store, selected section and tab, while selectors depending on the
native locale slice update bound preview/status/state text inside the commit.
The Windows fallback font chain (`msyh.ttc`) renders Chinese through wenyi's
system fallback discovery; long Chinese descriptions wrap and the responsive
app bar keeps all actions inside the window.

These are Go-side services layered on the public wenyi application runtime;
they add no C ABI symbols and are not part of the wenyi core. Catalog/locale
limits (BCP47-like tag subset, stdlib-only formatting, simplified plural
rules, owner-thread confinement) are documented in
[`go-wenyi/i18n/doc.go`](https://github.com/dingtongbin/go-wenyi/blob/main/i18n/doc.go)
and
[`go-wenyi/config/doc.go`](https://github.com/dingtongbin/go-wenyi/blob/main/config/doc.go).

Headless captures for every section in both palettes and both locales
(software renderer, deterministic 1/60s animation ticks, 6 frames):

```powershell
$env:CGO_ENABLED = "0"
$env:WENYI_LIBRARY = "D:\code\wenyi\build\shared\libwenyi.dll"
$env:PATH = "D:\code\wenyi\build\shared;" + $env:PATH

go build -o artifacts/fluent-gallery.exe ./examples/fluent-gallery
$sections = "overview","foundations","buttons","inputs","selection","sliders",
  "progress","badges","infobars","collections","overlays","form","status"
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

Useful flags: `--config <file.json>`, `--locale en|zh-Hans` (default from
config, else `en`), `--section <id|index>` (initial section; IDs in the table
above or indices 0–12; overrides `--tab` and config), `--tab 0|1|2` (legacy
alias: 0 Overview, 1 Form pattern, 2 Sync & status; explicit value overrides
config), `--palette light|dark`, `--frames N`, `--width`, `--height`,
`--scale`, `--renderer auto|software|gpu`, `--gpu-driver d3d12|vulkan`,
`--capture file.bmp`, `--tree file.json`, `--dialog` (open the ContentDialog
for captures), `--seconds N` (auto-exit in visible mode, 0 runs until closed).
On Windows the visible GPU path defaults to D3D12 to avoid the extra Intel
Vulkan driver memory for full-size retained targets; pass `--gpu-driver
vulkan` to use the framework default backend explicitly. Invalid config/CLI
input exits with status 2 and an error message.

Visible interactive mode (default without `--headless`): opens a native window
titled `Fluent 2 Gallery · wenyi` (localized per active locale) using the auto
renderer; use `--renderer software` or `--renderer gpu` to force one. For a
visible HighDPI window the core window contract uses the monitor's real
display scale for physical pixels and logical layout; `--scale` is intended
for deterministic headless captures or explicit content-scale overrides, not
to force a 1x upscaled desktop window.
Interactions include switching sections from the sidebar, editing
profile/fields (live preview title updates from a store selector), storage
slider (updates the Sync & status pattern percentage/progress), profile
checkbox/radios/switches, buttons updating the app-bar status, lazy Tabs
panels, ContentDialog open/create/cancel (Create appends a keyed item),
dismissible InfoBars, tooltip anchors on hover, spinner rotation, progress
stepping, timer-driven Update channel progress, the `中 / EN` action switching
the owned i18n service in one native transaction and rebuilding all localized
copy while preserving section/tab/store state, responsive reflow on window
resize and a palette action that rebuilds the runtime content with the
explicit alternate Kit (light ↔ dark; no global theme state).

The `artifacts/` directory is ignored; captured screenshots/trees are local
evidence and are not committed.

## Tests

```powershell
$env:CGO_ENABLED = "0"
$env:WENYI_LIBRARY = "D:\code\wenyi\build\shared\libwenyi.dll"
$env:PATH = "D:\code\wenyi\build\shared;" + $env:PATH

go test ./...
go vet ./...
```

The test suite runs headless with the software renderer and covers:

- keyboard/accessibility semantics matrix (`a11y_keyboard_matrix_test.go`,
  [`docs/accessibility-keyboard-matrix.md`](docs/accessibility-keyboard-matrix.md)):
  documented roles, names, descriptions, disabled/selected/checked/expanded
  states and keyboard/focus contracts for every component family, automated
  a11y snapshot/A11yAction/DumpA11yJSON assertions, deterministic key/pointer
  injection, roving single-Tab-stop containers, Tab focus order, overlay focus
  traps and focus restoration, and component/interaction/expected/actual
  failure diagnostics;
- deterministic golden screenshots (`golden_test.go`,
  [`docs/golden-tests.md`](docs/golden-tests.md)): committed 720×520 headless
  software-renderer baselines for controls, Tabs/ListView/FileListView/DataGrid/
  InfoBar collections, open ContentDialog and normal/inverted Tooltip overlays
  across light, dark, compact and high-contrast designs, fixed Segoe UI fonts
  and bundled vector icons, explicit max/mean channel tolerances, readable
  actual/diff failure artifacts, update mode and byte-identical repeatability;
  skipped with a documented reason when the fixed Windows fonts or wenyi
  library are unavailable;
- exact official token conformance (all 187 palette fields light/dark, radii,
  spacing, strokes, font sizes/line heights/weights, 17 typography roles, six
  shadow levels) against `pkg/fluent/testdata/fluent_theme_ref.json`, plus
  `Palette.WinUI()` light/dark resource colors against
  `pkg/fluent/testdata/winui3_resources_ref.json`;
- WinUI 3 polish regressions (`polish_test.go`): double focus-ring pixel colors
  for Buttons/Checkbox without layout or label shifts, InfoBar severity
  surfaces/icons in both palettes, ContentDialog equal-width Primary-left /
  Secondary-right command space and resource layers, Tooltip chrome, and
  indeterminate ProgressBar segment travel under one coarse runtime `rc.Tick`;
- the WinUI 3 design-system mechanism: shared 24/32/40 control ramp across
  Button/TextBox/Checkbox/Radio/Switch/Slider, recipe state colors from both
  palettes, icon map completeness/alias/legacy/PUA resolution, deterministic
  symbol fallbacks, Design normalization, caller-copy isolation, custom metrics
  per Kit and two differently designed Kits coexisting in one App;
- high-contrast palette (`highcontrast_internal_test.go`,
  `highcontrast_test.go`): WCAG contrast ratios for text, disabled ink,
  brand/focus rings, visible borders, button/input states, checkbox/radio/
  switch colors, all badge color/appearance combinations and WinUI InfoBar/
  dialog/tooltip resources; fixed `HighContrastPaletteFromSystem` dark/light/
  fallback fixtures; headless high-contrast rendering of buttons, invalid
  input, selection controls, tabs, cards, InfoBars, focus rings and dialogs;
- system appearance mapping (`system_test.go`): fixed light/dark/unknown/
  background-luminance fallback fixtures, light/dark accent ramp exact values,
  `DesignFromSystem` high-contrast and reduced-motion flag preservation,
  explicit Kit appearance accessors, derived-kit isolation and headless
  accent-brand rendering;
- font strategy (`fonts_internal_test.go`, `fonts_test.go`): platform font
  directory and UI fallback lists for Windows/macOS/Linux/Android/HarmonyOS,
  explicit `FontSource` bytes (via `App.LoadFontBytes`) and paths without temp
  files, `WithFontSource` option and `Design.Fonts` isolation, missing/invalid
  source fallback chain, weight fallback (bold → semibold → regular → default),
  loaded-variant reporting and stable role line boxes with missing fonts;
- density profiles (`density_test.go`): comfortable defaults unchanged,
  compact 24/28/32 control ramp and coherent paddings/icons/tabs/List rows/
  badges/dialog/InfoBar/card/tooltip metrics, `WithDensity` option and derived
  Design/Kit isolation, plus headless geometry and pixel coverage for buttons,
  inputs, selection controls, tabs, list rows, badges, cards and dialogs in
  both densities;
- icon-font loading (`SegoeIcons.ttf` / `segmdl2.ttf` / `seguisym.ttf`),
  Segoe UI Variable preference with static fallback, missing-font fallback;
- structural alignment and centering: icon+label Button group centering and
  disabled ink, Input/TextArea text vertical centering with focused accent
  outline and 2px bottom focus underline (normal, small, large, invalid,
  read-only, secure and disabled fields in light/dark), Tabs icon/label/
  underline centering and selected semibold ink, medium row height/center
  equality;
- Tabs closable/overflow/keyboard (`tabs_test.go`): per-tab/global close
  buttons with accessible names, close requests without selection/panel
  rebuild, unselected close clicks, middle-click and Delete requests,
  non-closable Delete no-op, close-button Enter, focusable selected close
  buttons, CloseRemovesTab removal/nearest selection/lazy panel rebuild,
  controller RemoveTab preserving non-selected panels/out-of-range/last-tab
  removal, roving Left/Right/Home/End selection/focus, Enter/Space activation,
  Width/auto-width overflow counts/visibility, selected-tab reveal across
  hidden tabs, overflow Menu items/activation/focus/Expanded state, controller
  SetWidth/Refresh after resize, TabsOverflow(false), TabsScrollable alias and
  compact close/overflow geometry;
- TreeView (`treeview_test.go`): hierarchical nodes, icons, trailing tint
  badges, disabled rows, List/ListItem a11y roles/flags/ValueNow/Level
  descriptions, roving focus, Up/Down skip-disabled, Home/End, Left collapse/
  parent, Right expand/first-child, Enter expand/leaf activation + OnActivate,
  Space selection, chevron-vs-row pointer clicks, single/multiple selection and
  controller Select/ToggleSelect/ClearSelection, lazy callback once/children
  fixed-row layout/collapse-reuse/empty lazy nodes, controller
  Expand/Collapse/Toggle/Focus/ScrollTo, 2000-node bounded virtual row pool,
  native ScrollArea MaxOffset/ScrollTo/scroll-event window updates, compact
  row/indent/badge metrics and registry value/pointer/nil options/debug names;
- DataGrid (`datagrid_test.go`): column widths/alignment/ellipsis and wrapped
  variable row heights, List/Button a11y fallback roles/descriptions/flags,
  row and cell selection via pointer/keyboard/controller with documented
  callbacks, arrow/Home/End/Enter/Space navigation and OnCellActivate,
  sortable header Enter/pointer activation and non-sortable ignore, pointer
  resize handles/min-max clamping/controller SetColumnWidth/reflow without
  losing selection, empty/loading states with spinner/text and selection
  preservation across loading toggles, 2000-row bounded virtual row/cell
  materialization with ScrollToCell/FocusCell/native ScrollTo, compact
  metrics and registry value/pointer/nil options/debug names;
- DataGrid sorting/filtering (`datagrid_sort_filter_test.go`): single-column
  asc/desc/none header cycling with asc/desc indicator glyphs and sort
  callbacks, stable equal-key sorting, numeric default comparison, multi-column
  add/desc/remove descriptors, SetSorts by ColumnID/ClearSort/ToggleSort,
  custom comparator, ClientSort(false) manual rows/SetRows, keyboard header
  focus/arrow/Enter/Space sorting, filter button/popover/input/clear/Escape
  focus restore, live filtering, AND-combined filters, filtered-empty state and
  a11y, original-row selection preservation when filtered out and restored,
  initial filter options, custom prefix matcher and ClientFilter(false);
- DataGrid column reorder/pin and editing (`datagrid_columns_edit_test.go`):
  Alt+Left/Right keyboard resize with min/max clamping, Alt+Shift+Left/Right
  keyboard reorder, pointer drag reorder without accidental sort, focus
  preservation, ColumnOrder/MoveColumn/SetColumnOrder validation, pinned
  left/right columns under horizontal ScrollBar/controller offsets/clamping/
  ScrollToColumn/keyboard reveal, pinned z-order and reorder, inline editor
  Enter start/live typing/Enter commit focus restore, Escape cancel, validation
  failure red border/EditError/OnCellEditInvalid and recovery, Tab/Shift+Tab
  commit-and-move, invalid Tab refocus, non-editable Enter activation,
  ClientEdit(false) controlled rows/SetRows, CellEditable hook and controller
  BeginEdit/CommitEdit/CancelEdit;
- Fluent ScrollArea/ScrollBar (`scroll_test.go`,
  `examples/fluent-gallery/gallery_scrollbar_test.go`): explicit light/dark
  `Palette.ScrollbarColors()` tokens and comfortable 12/6 vs compact 10/5
  `ScrollbarMetrics`, `Kit.ScrollArea`/`Kit.ScrollBar` constructors and
  explicit local color/thickness/radius overrides, `Kit.ApplyScrollbarStyle`
  for raw wenyi scroll elements, vertical/horizontal ScrollArea overflow and
  ScrollBy/Offset, standalone ScrollBar values/callbacks, TreeView/DataGrid
  (including horizontal hscroll)/NavigationView/Drawer body integration,
  registry value/pointer/nil options, debug names and gallery light/dark/compact
  scrollbar token rebuild checks;
- kit defaults/options, duplicate and partial installation rejection, per-App
  registry isolation, `WithPalette` derivation and palette isolation between
  kits in one App;
- registry creation for all 69 scene-factory components (including
  `fluent.datagrid`, `fluent.treeview`, `fluent.teachingtip`,
  `fluent.coachmark`,
  `fluent.breadcrumb`,
  `fluent.navigationview`, `fluent.drawer`,
  `fluent.overlaydrawer`,
  `fluent.notificationmanager`,
  `fluent.toast`, `fluent.popover`, `fluent.flyout`, `fluent.commandbar`,
  `fluent.menubar`, `fluent.menu`, `fluent.tagpicker`, `fluent.peoplepicker`,
  `fluent.colorpicker`, `fluent.timepicker`, `fluent.calendar`,
  `fluent.datepicker`, `fluent.combobox`, `fluent.dropdown`,
  `fluent.togglebutton`, `fluent.menubutton`, `fluent.splitbutton`,
  `fluent.compoundbutton`, `fluent.hyperlinkbutton`, `fluent.pagination`,
  `fluent.expander`, `fluent.accordion`, `fluent.skeleton`, `fluent.avatar`,
  `fluent.presence`, `fluent.persona`, `fluent.tag`, `fluent.rating`,
  `fluent.numberbox`, `fluent.searchbox`, `fluent.icon`, `fluent.term`,
  `fluent.contextmenu`, `fluent.view3d`, `fluent.mediaview`,
  `fluent.scrollarea` and `fluent.scrollbar`)
  with nil/value/pointer options, rejection of unsupported options and unknown
  names, callbacks, and mixed composition with a second tiny kit in the same
  App;
- input slots (`input_slots_test.go`): leading/trailing icon slots,
  conditional clear button, accessible trailing action button, invalid
  indicator clearance, disabled/read-only/empty states, compact metrics, RTL
  slot swapping, non-overlapping geometry, focus-underline preservation,
  clear/action callbacks + focus restoration and runtime prop creation;
- SearchBox (`searchbox_test.go`): leading search icon and clear action
  non-overlap, clear callback/focus restoration, Enter OnSearch submit,
  TextInput role/accessible name/clear label, disabled/read-only/empty/invalid
  states, compact height, registry props and debug names;
- NumberBox (`numberbox_test.go`): min/max/step clamping, precision/format
  callbacks, spin-button pointer stepping and boundary disabling, Up/Down keys
  and wheel stepping, change callbacks, invalid/empty text commit restore,
  disabled/read-only/compact states, accessibility names/value and registry
  props;
- Rating (`rating_test.go`): hover preview without commit, pointer click
  commit, keyboard arrows/Home/End, fractional steps and half-star clipping,
  disabled state, custom icons/colors, compact sizing, Slider role/name/value,
  registry props and debug names;
- Tag/Chip (`tag_test.go`): static/toggle/removable variants, pointer and
  keyboard activation/removal, removal once without toggling, selected colors,
  disabled state, compact sizes, a11y Label/Button/Checked/Disabled flags,
  icon/label layout, registry props and debug names;
- Avatar/Persona/Presence (`avatar_test.go`): deterministic initials for
  single/long/CJK names, size ramp and explicit/square/custom-color avatars,
  nil/missing-image fallback and texture pixel rendering, presence state
  colors/sizes/ring/labels, Persona primary/secondary text, bottom-right
  presence overlay, compact/disabled/RTL variants, group accessibility and
  registry props;
- Skeleton/Shimmer (`skeleton_test.go`): rectangle/circle/text shapes,
  palette/custom colors, hidden decorative vs labeled Status accessibility,
  native animation phases via `Animation.Seek`/`App.Frame`, active/inactive
  pause/hide, reduced-motion static fallback, compact density rhythm,
  SkeletonText/SkeletonListRow/SkeletonCard helpers, registry props and debug
  names;
- Expander/Accordion (`expander_test.go`): click and Enter/Space/Left/Right
  toggle, lazy body rebuild/destroy, chevron rotation transform, expanded/
  disabled a11y flags, disabled/controlled/compact Expander, single vs
  multiple Accordion modes, disabled items, controlled requests, controller
  methods, registry props and debug names;
- Pagination (`pagination_test.go`): ellipsis range computation and clamping,
  previous/next/first/last/page navigation with one callback per action,
  boundary disabling and a11y flags, keyboard focus/Tab/Enter/Space
  activation, page-size selector menu keyboard activation/reset/Escape,
  controller methods, disabled/compact/narrow-width trimming, registry props
  and debug names;
- Button variants (`button_variants_test.go`): ToggleButton checked/
  indeterminate/three-state states, primary/secondary colors, controller,
  callbacks, ValueNow/Checked a11y flags and keyboard/focus; MenuButton and
  SplitButton anchored ContextMenu opening via pointer/Enter/Down, Escape
  dismissal, item activation, Expanded flags, SplitButton part geometry and
  labels, disabled blocking; CompoundButton stacked primary/secondary layout,
  description a11y, primary/disabled colors and keyboard; HyperlinkButton
  link rest/hover/pressed/disabled colors, transparent fill, keyboard/focus
  and disabled state; compact heights, loading arcs, focus ring and registry
  props/rejection for all five;
- Dropdown (`dropdown_test.go`): pointer/keyboard opening, List/ListItem a11y
  roles/names/descriptions/Selected/Disabled flags and Expanded trigger flag,
  arrow/Home/End navigation skipping disabled options, typeahead selection,
  Enter/Space/pointer selection and change callbacks, Escape/outside-click/
  trigger close with focus restoration, placeholder/disabled/invalid/compact
  states, controlled mode and controller methods, popup horizontal clamping,
  upward flip near the bottom, long-list height limiting/scroll and registry
  props/rejection;
- Combobox (`combobox_test.go`): case-insensitive typing filter and popup
  rebuild, arrow highlight navigation, Enter selection filling the input,
  selected checkmark/a11y ListItem/Selected flags, empty/loading/disabled/
  invalid/custom-filter states, selection-only Escape/Tab/outside-click
  revert and focus restoration/Tab focus move, free-text Enter/Tab/controller
  commits and exact-option selection, controller methods, compact heights and
  registry props/rejection;
- Calendar and DatePicker (`calendar_datepicker_test.go`): six-week grid
  layout, weekday/date a11y labels, today/selected/outside-month colors,
  pointer selection, arrow/Home/End/PageUp/PageDown keyboard grid including
  leap-year Jan 31 -> Feb 29 rollover, header month/year navigation, min/max/
  disabled-date/weekday rules, range highlight and range-mode ordering,
  localization hooks (Monday-first, custom weekday/month/date labels),
  controller methods; DatePicker formatting/parsing, clear action and zero
  value emission, invalid/out-of-range/disabled-date validation styling and
  value preservation, popup open/anchor/clamped placement, Escape/Tab/outside
  click dismissal and focus restoration, calendar selection filling the input,
  disabled calendar dates, custom format, compact sizing and registry props/
  rejection;
- TimePicker (`timepicker_test.go`): 24h Up/Down minute step, PageUp/PageDown
  hour shift, midnight rollover, typing parse/invalid validation preserving
  value, Escape revert, clear/disabled/invalid states; 12h formatting with
  custom AM/PM labels, optional seconds, Ctrl+Up/Down second step, noon and
  midnight boundaries, custom-label parsing; popup column roles/debug names,
  selected flags/scroll, option click updating live while keeping popup open
  and restoring input focus, keyboard stepping while open, Escape/Enter/Tab/
  outside-click dismissal; min/max clamping and rejected out-of-range options;
  custom Go layout; compact sizing and registry props/rejection;
- ColorPicker (`colorpicker_test.go`): hex (3/4/6/8 digit, with/without #),
  rgb/rgba and hsv/hsva parsing and formatting, alpha forcing when disabled,
  alpha hex/rgba/hsva parsing, invalid text error border/icon preserving last
  valid value and Escape revert, default/disabled/invalid states; custom
  preset swatches, recent list seeding/capping/callbacks, popup anchoring and
  a11y roles/flags, selected-swatch auto-focus and arrow navigation, Enter/
  Space selection closing and restoring input focus, pointer swatch click,
  alpha slider live updates, Escape/Tab/outside-click dismissal, popup flip
  above near bottom, compact sizing and registry props/rejection;
- TagPicker / PeoplePicker (`picker_test.go`): initial chips/icons/remove
  buttons/a11y names, popup filtering excluding selected tokens, disabled
  suggestion skipping, typing query callback, Enter selection and custom
  creation, max-count/duplicate enforcement, pointer remove button chip
  reconciliation, chip focus + Delete/Backspace removal, input Backspace last
  token removal, Escape/Tab/outside-click dismissal, disabled/invalid states;
  async Loading/empty/SetItems/SetQuery controller flows, custom filter hook,
  PeoplePicker initials-avatar chips/suggestions and no custom tokens by
  default, compact chip/row sizing and registry props/rejection;
- Menu (`menu_test.go`): item icons/accelerators/checkmarks/radio indicators/
  separators/disabled rows, Menu/MenuItem roles and Checked/Disabled/Expanded/
  Focusable flags, arrow/Home/End/typeahead navigation skipping disabled and
  separator rows, Enter toggle/radio sibling exclusivity and activation paths,
  focus restoration on activation/Escape/Close/Dismiss, outside-click dismissal,
  nested submenu keyboard Right/Left/Escape and pointer hover/click activation,
  screen-boundary root flip and submenu left flip/clamping, compact MenuMetrics
  heights/padding/separator, explicit width/height/colors overrides, OpenAt
  clamping, SetItems/Items/ItemAt deep copies and registry value/pointer props;
- MenuBar (`menubar_test.go`): `&`/AccessKey mnemonic parsing and stripped
  labels, Menu/MenuItem roles with names/descriptions/Expanded/Disabled/
  Focusable flags, single roving Tab stop and Left/Right wrap skipping disabled
  items, Down/Up opening (Up focuses last enabled item), open-menu Left/Right
  switching, nested submenu Right/Left/Enter activation, Escape dismissal and
  trigger focus restoration, Alt+mnemonic opening and disabled no-op, controller
  Open/Close/SetActive/OpenMnemonic hooks, pointer click open/commit/toggle and
  hover switching (including disabled hover no-op and outside-click dismissal),
  `MenuBarOpenOnHover`, and window resize reflow with menu placement inside the
  resized viewport;
- CommandBar (`commandbar_test.go`): primary/secondary actions, icon+label and
  icon-only modes, separators, disabled actions, toggle checked style/Checked
  and ValueNow a11y/callbacks/controller SetChecked, nested menu action
  activation paths and Escape focus restoration, overflow menu disabled rows/
  separator/About activation, roving arrows skipping disabled/separators and
  wrapping, overflow collapsing at wide/medium/narrow widths with original
  index mapping and secondary submenu activation, plain-bar overflow hiding and
  natural width, RTL visual order/packing/inverted arrows, compact
  CommandBarMetrics and 28px bar/action/overflow sizes, and registry value/
  pointer props;
- Popover / Flyout (`popover_test.go`): all four placement sides, flipping at
  all four viewport boundaries, work-area clamping, optional arrow geometry and
  placement flips, point anchor and ShowAt/ShowFor switching, Flyout alias
  debug names, compact PopoverMetrics, content built once, focus auto-focus and
  restore, outside-click/Escape/Close/Dismiss callback counts and focus
  behavior, CloseOnEscape/OutsideClick/LightDismiss/RestoreFocus/AutoFocus
  policies, focus trap cycling/wrapping/Shift+Tab and outside focusable
  restoration, empty-content surface trap, modal scrim/Dialog role/default trap,
  nested popovers with nested traps and single-Escape layering, Reposition
  after window resize and scroll-ancestor repositioning;
- NotificationManager / Toast (`toast_test.go`): top-right stack/queue order,
  max-visible promotion, non-overlap/right-margin/bounds geometry, Status/
  Alert live-region roles and title/description, custom polite override,
  HideDismiss, action/dismiss/progress child nodes, persistent vs auto timeout
  animations, manual dismiss button and controller Dismiss, action callback
  order, Clear active+queued reasons, duplicate/generated ids, bottom-right
  corner reposition, timeout progress opacity animation, hover pause/resume
  with App.Frame, MaxVisible 1 queue timeout promotion, ShowProgress(false),
  persistent timeout, reduced-motion static progress with compact ToastMetrics
  and compact card geometry, small-viewport height-bounded promotion/bounds,
  and Toast alias debug name;
- Drawer / OverlayDrawer (`drawer_test.go`): overlay right/left panel rects and
  scrim bounds, Dialog/Group a11y roles, header/title/body-scroll/footer
  composition and body ScrollArea scrolling, body-first auto-focus, focus trap
  with Shift+Tab/Tab cycling and outside focusable restore, Escape/backdrop/
  close-button/programmatic Close/Dismiss/Toggle callbacks and focus return,
  CloseOnEscape/CloseOnBackdrop/Scrim/CloseButton policies, inline left/right
  sizing with narrow/wide resize Reposition, overlay min/max/viewport width
  clamping with resize Reposition, side switching, OverlayDrawer alias, and
  compact DrawerMetrics/panel width/close button sizing;
- NavigationView (`navigationview_test.go`): grouped items, icons, disabled
  row skipping, selected brand indicator/background and a11y roles/flags/value,
  pointer selection, roving Up/Down/Home/End keyboard selection, controller
  selection/collapse/toggle, collapse/expand widths and hidden labels/title/
  group headers/header actions with visible footer, toggle icon/name/Expanded
  state, adaptive narrow/wide Refresh transitions and manual override,
  viewport width clamping, compact density metrics/widths, scrolling item
  ScrollArea with pinned footer, registry value/pointer/nil options and
  deterministic debug names;
- Breadcrumb (`breadcrumb_test.go`): item icons/labels/separators, current
  Selected/ValueNow semantics and non-interactive current row, disabled row
  skipping, pointer and roving Left/Right/Home/End/Enter keyboard activation,
  literal/icon separators and hidden decorative separator a11y, explicit/absent
  current overrides, Width and MaxItems overflow counts/visibility/separators,
  accessible overflow Menu open/close/Expanded state, disabled menu rows,
  activation callbacks, focus restoration and focus transfer on width changes,
  controller SetWidth/SetMaxItems, RTL order/right packing/arrow inversion/
  default left-chevron separator/overflow placement, compact density metrics and
  registry value/pointer/nil options/debug names;
- TeachingTip / Coachmark (`teachingtip_test.go`): anchor bottom/top/left/right
  placement with offset+arrow gap, edge flip and clamp, point placement
  clamping, arrow toggle, corner placement margins/hidden arrow, small-window
  width/height clamp and bottom-right reposition, Dialog/name/body a11y,
  warning icon tone color, primary/secondary/close/Escape/light-dismiss/
  programmatic dismiss reasons and callback ordering, focus restore and
  outside-click focus behavior, CloseOnPrimary false, trap/restore/auto-focus
  policies, non-dismissible policy, close button omission, coachmark step
  Next/Previous/SetStep/step callbacks/SetTitle/SetBody/step label override and
  hidden step, Coachmark alias/compact density/metrics and registry value/
  pointer/nil options/debug names;
- standalone Icon (`icon_test.go`): 16/20/24px Design ramp and explicit sizes,
  semantic color roles and explicit colors in light/dark palettes, disabled
  ink, regular/filled variants with deterministic fallback symbols, custom
  Design glyphs/symbols, RTL mirror transform without layout change, decorative
  hidden vs semantic Image-role accessibility with labels/descriptions and
  disabled flags, registry props and deterministic debug names;
- bundled icon vectors (`bundled_icons_test.go`): complete original vector
  coverage of all default canonical icons, cloned vector storage, host-font-free
  light/dark 16/20/24 rendering across Icon/Button/IconButton/Tabs/Badge/
  InfoBar with semantic pixel colors, forced `UseVectors` mode, custom
  `Design.Icons.Vectors` override and deterministic symbol fallback for
  missing/disabled vectors;
- View3D and MediaView Fluent wrappers: explicit option/property round-trips,
  default/custom debug names, registry props, typed wrapper resource helpers
  and instance/transform/camera/pick callbacks, headless software View3D pixel
  coverage/clear color/pick/query checks, MediaView unavailable-core fallback
  with structured errors/backend-unavailable callbacks and explicit colors,
  plus deterministic fixture-core playback (frames, position callback/seek/
  loop/ended/error/buffering, pointer transport controls and keyboard) in an
  isolated subprocess. The fixture is compiled test-only from wenyi's
  `media/tests/media_core_fixture.cpp` with `g++`/`CXX` into a temporary DLL or
  supplied through `WENYI_MEDIA_CORE_FIXTURE`; if neither is available the
  fixture test skips explicitly with that requirement documented;
- component geometry, programmatic callbacks/toggles/values, Canvas overlay
  accent pixels in light and dark palettes, slider/progress/spinner updates,
  tabs lazy panel switching, ContentDialog open/close with scrim, tooltip
  styles/open state, card/badge/field/info bar rendering and wrapping,
  ListView geometry/row densities/padding/background selects callbacks and
  light/dark palette captures, host hover/focus states, registry creation and
  bounded large-list virtualization smoke, headless frame runs and BMP capture;
- the Fluent runtime composition layer: definition registration/isolation,
  typed runtime create helpers, update policies (batch `SetProps` rebuild vs
  bind-only), store/slice/selector native bindings updating props inside
  commits with zero Go `SetProps`/rebuild/rebind operations (coarse audit),
  handler dispatch/toggle/slider callbacks, one-call keyed
  `ReconcileChildren` identity/removal/duplicate rejection, Tabs local state
  + effects, Dialog open-state binding/context provider, Card slots and
  cleanup-effect metadata teardown;
- config integration: typed schema validation, defaults < JSON file <
  `WENYI_GALLERY_*` environment < explicit CLI overrides, `--tab 0` tracking +
  `--section` precedence, native config/i18n/gallery slice ID isolation,
  startup locale/section/item-count use, invalid config exit-code-2
  classification, and `Reload` rollback leaving config and gallery state
  untouched;
- i18n integration: embedded en/zh-Hans catalog key/placeholder parity,
  source audit for hardcoded visible literals and literal key coverage,
  `copy.go` structural-only audit, interpolation/plural formats, all 13
  sections in Chinese with no English leak or missing keys, locale toggle
  transaction + native subscription + deferred rebuild preserving store state,
  section/tab selection and dynamic status/preview/dialog/tooltip/state
  updates, selector locale dependencies, idle-frame no-sync audit, and narrow
  app-bar clipping checks; details are recorded in
  [`docs/gallery.md`](docs/gallery.md).
- the redesigned runtime-driven gallery: section catalog/flag mapping, native
  sidebar navigation across all 13 sections, page and tile rendering, runtime
  definition audit (all 23 definitions instantiated), AppStore transactions
  driving bound controls/form state/live preview, Save/Reset/dialog
  Create/Cancel interactions, keyed badge creation/retention/reset, lazy Tabs
  panel binding cleanup, palette switch with the explicit alternate runtime
  kit and dark/light pixel checks, timer-driven Update bar updates,
  indeterminate ProgressBar segment animation through coarse `advance(dt)`
  ticks, responsive 1/2/3-column grid and committed scroll geometry, dialog
  scrim pixels, overlay tooltip metadata, source-level audit forbidding direct
  per-property element writes, and software/both-palette BMP pixel checks;
- invalid TextBox/TextArea validation icons in light/dark palettes;
- Term component (`term_test.go`): type 27 creation and tree kind, ANSI output
  and rows, SGR/truecolor cells, metrics, selection, search, links, palette,
  scrollback/reset, accessibility lines/cells, explicit local colors and
  palette without kit-palette/theme derivation or cross-term leakage, all seven
  callback options, registry props/nil/pointer options, deterministic debug
  names, and invalid-parent/stale-handle errors;
- Text selection, ContextMenu and FileListView right-click
  (`contextmenu_test.go`, `filelist_test.go`): `TextSelectable` default/opt-in
  behavior, drag selection, Ctrl+A, framework default menu ItemText/Select All,
  registry `TextProps.Selectable`; ContextMenu local colors/border/radius,
  disabled/separator rows, item height, OpenAt placement, keyboard skipping,
  activate/dismiss/close, attach-to-target, SetItems update, registry/nil
  options, independent menus and stale/nil handles; table and tree right-click
  selection, single callback invocation, scene coordinates, menu placement and
  preserved left-click/header behavior;
- deterministic component debug names (`debugname_test.go`): default
  `<namespace>.<component>` roots and composed child names for every Fluent
  component in `Window.DumpTree()`, explicit `DebugName(name)` root overrides
  and child scoping, registry `Props.DebugName`, custom namespace defaults and
  runtime `DebugName` / `RuntimePropDebugName` coverage across all 23 runtime
  definitions.

Text typing/keyboard pointer injection is not exposed by `go-wenyi`'s public
Go API at this time; tests exercise the same callbacks through programmatic
actions (`Activate`, `Toggle`, `SetChecked`, `SetValue`, `SetProgress`, `Tick`).
The runtime gallery exercises text callbacks through store handlers because
keystroke injection is unavailable. See `docs/fluent-design.md` §4 for the
public ABI gaps.

## Community

- [Contributing](CONTRIBUTING.md) - development, tests and pull-request process.
- [Governance](GOVERNANCE.md) - roles and decision making.
- [AI contribution policy](AI_POLICY.md) - authorship and merge gates.
- [Maintainers](MAINTAINERS.md) - current maintainers and review routing.
- [Release policy](RELEASES.md) - versioning and compatibility.
- [Security](SECURITY.md) - private vulnerability reporting.
- [Code of conduct](CODE_OF_CONDUCT.md) - community behavior and enforcement.
- [Support](SUPPORT.md) - support scope and issue guidance.
- [Changelog](CHANGELOG.md) - user-visible changes.

## License

Apache-2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE). This is an independent
external project; it is not part of the wenyi repository or an official
Microsoft package. Fluent 2 token values originate from `microsoft/fluentui`
(`@fluentui/tokens`, MIT); see `pkg/fluent/testdata/README.md`.
