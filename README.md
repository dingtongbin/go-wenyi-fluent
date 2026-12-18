# go-wenyi-fluent

A modern **Microsoft Fluent 2** component kit and beautification library for
[`github.com/dingtongbin/go-wenyi`](../go-wenyi), the public Go binding for the
wenyi GUI runtime. It is a standalone, independent Go module
(`github.com/dingtongbin/go-wenyi-fluent`, package `fluent`) built **only** on
the public Go API of `go-wenyi`.

The design target is **Fluent 2 / Fluent UI React v9**
([`microsoft/fluentui`](https://github.com/microsoft/fluentui),
`@fluentui/tokens@1.0.0-alpha.25`, token sources at commit
`ec1e636931db09cf6e2138af77e8f6835ce9bc2e`, retrieved 2026-12-19). Exact token
values, component style sources, and public-ABI fidelity notes are recorded in
[`docs/fluent-design.md`](docs/fluent-design.md).

- No `Theme` type, theme switching API, ambient palette, global registry or
  global mutable state. A `Palette` is an explicit value copied into a `Kit`
  and its components; no package-global component registry exists.
- Every interaction stays on native wenyi controls (hit testing, focus,
  keyboard, IME, accessibility). Paint-only Canvas overlays and child
  containers are used only where the public core cannot express Fluent accent
  indicators directly.
- Pure Go, `CGO_ENABLED=0`, dynamic loading handled by `go-wenyi`
  (`purego`).

## Design sources

| Source | What was adopted |
| --- | --- |
| `microsoft/fluentui` `packages/tokens/src` (`global/*`, `alias/*`, `themes/web/*`, `utils/shadows.ts`) via the resolved `webLightTheme` / `webDarkTheme` reference | 187 palette color tokens in `Palette`; official radii `0/2/4/6/8/12/16/24/32/40` + circular; spacing `2/4/6/8/10/12/16/20/24/32`; strokes `1/2/3/4px`; font sizes and line heights; 17 typography roles; `shadow2`–`shadow64` |
| `packages/react-components/react-button` `useButtonStyles.styles.ts` | Button heights 24/32/40, min-widths 64/96/96, paddings, radius 4, primary/secondary/subtle/outline/transparent state colors, disabled styles |
| `react-input`, `react-textarea` | Input heights 24/32/40, padding 8/12/18; TextArea min heights 40/52/64 / max 200/260/320; outline, invalid and focus underline behaviors |
| `react-checkbox`, `react-radio`, `react-switch`, `react-slider` | 16/20px check/radio indicators, 40×20 and 32×16 switches (18/14px thumbs), 4/2px slider rails with 20/16px ringed thumbs |
| `react-progress`, `react-spinner`, `react-badge` | 2/4px progress bars with brand/error/warning/success tones; 16–44px spinner arcs with 2/3/4px strokes; badge sizes 16/20/24/32 and filled/ghost/outline/tint looks |
| `react-card`, `react-dialog`, `react-tabs`, `react-divider`, `react-field`, `react-tooltip` | Card 8/12/16 padding and 2/4/6 radii, appearance surfaces and shadow4→shadow8 hover; Dialog 480/600 width, 24px padding, radius 8, shadow64, Subtitle1 title, Body1 message; Tabs underline indicators; Divider colors/inset; Field label/hint/error; Tooltip 4/11/6/11 padding, radius 4, Caption1 |

`InfoBar` is a Fluent MessageBar-style composition from the official status
color tokens (documented as such in the design notes).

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

- Fonts: the kit loads `segoeui.ttf` (400 Regular), `seguisb.ttf` (600
  Semibold) and `segoeuib.ttf` (700 Bold) from `C:\Windows\Fonts` by default
  via `App.LoadFontFile`, or from the directory given to `WithFontDir`. If a
  file is missing the kit falls back to the default wenyi font; no Microsoft
  font binaries are committed to this repository.

## Installation and usage

```go
package main

import (
    "github.com/dingtongbin/go-wenyi"
    fluent "github.com/dingtongbin/go-wenyi-fluent"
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

- `New(options ...Option) *Kit` — default namespace `"fluent"`, default palette
  `LightPalette()`, default system Fonts directory.
- `WithNamespace(string)`, `WithPalette(Palette)`, `WithFontDir(string)`
  options; `Name()`, `Namespace()`, `Palette()`, `IsDark()`.
- `Install(app *wenyi.App) error` — loads optional Segoe UI variants into that
  App and registers the 22 namespaced component definitions through
  `app.RegisterComponent`; fails before registering anything if a component
  name already exists. `app.Use(kit)` wraps this with per-App duplicate kit
  checks and rollback.
- `WithPalette(p Palette) *Kit` — returns a derived Kit value with a different
  explicit palette while retaining fonts; the original Kit is unchanged and no
  global state is touched.
- `LoadedFontVariants() []string` — variants loaded during the latest install
  (for example `regular=segoeui.ttf`, `semibold=seguisb.ttf`,
  `bold=segoeuib.ttf`).

Light and dark palettes are value factories: `LightPalette()` returns
`webLightTheme` values (`BrandBackground #0F6CBD`, background `#FFFFFF`,
foreground `#242424`, …) and `DarkPalette()` returns `webDarkTheme` values
(`BrandBackground #115EA3`, `CompoundBrandBackground #479EF5`, background
`#292929`, …). Passing a modified palette copy to `WithPalette` changes only
that Kit and the components it creates.

## Components

Direct typed methods are the primary API; the same component types are also
registered under `<namespace>.<component>` and accept the corresponding props
struct (value or pointer) through `App.CreateComponent`.

| Direct method (examples) | Registry name | Props type for registry |
| --- | --- | --- |
| `k.Text(parent, text, opts...)` | `fluent.text` | `TextProps` |
| `k.Button(parent, label, opts...)`, `k.IconButton(parent, glyph, opts...)` | `fluent.button` | `ButtonProps` |
| `k.TextBox(parent, value, opts...)` | `fluent.textbox` | `TextBoxProps` |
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
| `k.InfoBar(parent, title, message, opts...)` | `fluent.infobar` | `InfoBarProps` |
| `k.Tabs(parent, items, opts...)` | `fluent.tabs` | `TabsProps` |
| `k.ContentDialog(parent, title, message, opts...)` | `fluent.dialog` | `DialogProps` |
| `k.Tooltip(parent, text, opts...)` | `fluent.tooltip` | `TooltipProps` |

Key options (all explicit value types implementing the relevant option
interfaces):

- Shared: `Small()`, `Medium()`, `Large()` via `SizeSmall` / `SizeMedium` /
  `SizeLarge`, `Width(px)`, `Height(px)`, `MinWidth(px)`, `MaxWidth(px)`,
  `MinHeight(px)`, `MaxHeight(px)`, `Grow()`, `Gap(px)`, `Padding(v)`,
  `PaddingHV(v, h)`, `PaddingTRBL(t, r, b, l)`, `Disabled()`, `Icon(glyph)`,
  `OnSurface(color)`, `Background(color)`, `Border(width, color)`,
  `Radius(px)`, `AlignItems(align)`, `JustifyContent(justify)`.
- Button: `ButtonPrimary`, `ButtonSecondary`, `ButtonSubtle`,
  `ButtonOutline`, `ButtonTransparent`, `OnClick(func(*wenyi.Element))`.
- Text: text roles (`Body1`, `Body1Strong`, `Body2`, `Caption1`, …,
  `Title1`–`Title3`, `LargeTitle`, `Display`), `TextColor(color)`,
  `Wrap(bool)`, `Align(wenyi.TextAlign)`, `RoleOf(role)`.
- TextBox / TextArea: `Placeholder(text)`, `ReadOnly()`, `Invalid()`,
  `OnTextChange(func(string))` (receives the resulting full field text).
- Checkbox / Radio / Switch: `OnChange(func(bool))`, `RadioGroup(id)`,
  `Indeterminate()` (checkbox mixed indicator at creation).
- Slider: `Min(v)`, `Max(v)`, `Step(v)`, `OnValueChange(func(float64))`.
- ProgressBar: `Indeterminate()`, `Vertical()`, `ProgressThicknessMedium` /
  `ProgressThicknessLarge`, `ProgressBrand` / `ProgressError` /
  `ProgressWarning` / `ProgressSuccess`, `OnValueChange(func(float64))`.
- Spinner: `SpinnerExtraTiny` (16), `SpinnerTiny` (20), `SpinnerExtraSmall`
  (24), `SpinnerSmall` (28), `SpinnerMedium` (32), `SpinnerLarge` (36),
  `SpinnerExtraLarge` (40), `SpinnerHuge` (44), `Inverted()`.
- Badge: `BadgeBrand` / `BadgeDanger` / `BadgeSuccess` / `BadgeWarning` /
  `BadgeSevere` / `BadgeImportant` / `BadgeInformative` / `BadgeSubtle`,
  `BadgeFilled` / `BadgeTint` / `BadgeOutline` / `BadgeGhost`, shapes
  `BadgeCircular` / `BadgeRounded` / `BadgeSquare`, `Icon(glyph)`.
- Card / Surface: `CardFilled` / `CardFilledAlternative` / `CardOutline` /
  `CardSubtle`, `Elevation(level)` (official shadow levels 2/4/8/16/28/64),
  `Interactive()`, `Selected(bool)`, `OnClick(func(*wenyi.Element))`.
- Divider: `DividerDefault`, `DividerBrand`, `DividerSubtle`,
  `DividerStrong`, `Vertical()`, `Inset()`.
- Field: `Required()`, `Hint(text)`, `ErrorText(text)`.
- InfoBar: `InfoBarInfo`, `InfoBarSuccess`, `InfoBarWarning`, `InfoBarDanger`,
  `Dismissible()`, `OnDismiss(func(*wenyi.Element))`.
- Tabs: `TabItem{Label, Icon, Content func(panel *wenyi.Element)}`,
  `SelectTab(index)`, `OnTabSelect(func(int))`,
  `TabsControl(func(*TabsController))`; `TabsController.Select(i)`,
  `Selected()`, `Count()`.
- ContentDialog: `DialogOpen(bool)`, `ConfirmLabel(text)`, `CancelLabel(text)`,
  `HideConfirm()`, `HideCancel()`, `DialogBody(func(body *wenyi.Element))`,
  `OnConfirm(fn)`, `OnCancel(fn)`, plus the `DismissDialog(el)` helper.
  Open/close via the returned element's `SetOpen(bool)` / `Show()` / `Hide()`.
- Tooltip: `Anchor(element)`, `TooltipDelay(ms)`, `Inverted()`,
  `MaxWidth(px)`, `Elevation(level)`.

Registry factories accept `nil`, the props struct value, or a pointer to it;
any other options value returns a clear `unsupported options type` error.
`App.Use` rejects duplicate kit names per App; two differently named Kits with
different palettes can coexist in one App and remain isolated, and additional
third-party kits (for example a `tiny` test kit) compose in the same tree.

## Fidelity notes and limitations

The kit targets official Fluent 2 values within the public wenyi C ABI. Known
public-API limits are documented with exact causes in
[`docs/fluent-design.md`](docs/fluent-design.md) §4. Summary:

- Native Checkbox, Radio, Toggle, Range, ProgressBar fill and Spinner dots use
  fixed neutral core colors; the kit paints Fluent accents with paint-only
  Canvas overlays (checkbox/radio/switch/slider/spinner) or absolute child
  containers (progress fill), keeping native hit testing, focus, keyboard and
  accessibility on the parent control. `OnSurface(color)` declares the opaque
  backdrop behind overlay-painted controls (`Background1` by default).
- Indeterminate ProgressBar is a deterministic static brand segment because
  core tick animation emits no event; `SetIndeterminate` after creation is not
  observable. Slider overlays assume an explicit width (default 240px) and
  `Grow()` sliders keep native visuals. Spinner overlay size is fixed at
  creation. Switch/Checkbox/Radio visual state relies on native toggle, hover,
  pressed, focus and enabled events.
- Native Button labels are created with fixed dark ink; the kit calls
  `SetTextStyle` after creation. Transparent button fills use alpha 1/255 to
  avoid the core's browser-gray fallback, and a 1px border is always explicit.
- Uniform border colors and 1px/2px border-width focus rings replace Fluent's
  per-side bottom border accents and inset box-shadow focus rings; single-layer
  shadows apply the official key layer.
- Text wraps only when its style width is explicit; `Kit.Text` uses `width:
  100%` in vertical containers. Long native Tooltip copy may not wrap.
- No icon font is bundled; `Icon(glyph)` uses Unicode text glyphs.
- Segoe UI weights come from system font files; without them weights fall back
  to the default face.
- Dialog scrim covers the dialog's parent content box (parent dialogs to a
  full-window container for a full-window scrim). Tabs destroy/rebuild the
  active panel lazily because hidden nodes still occupy layout in the core.
  Native Badge is replaced by a Row+Text composition for correct label ink.
  Native Divider spans the full available axis; use `Inset()` for 12px insets.

## Demo: `examples/fluent-gallery`

A polished Fluent 2 gallery that installs the kit with `app.Use(kit)`,
demonstrates registry lookup/creation (`app.ComponentDef`,
`app.CreateComponent` for `fluent.badge`, `fluent.button` and
`fluent.textbox`) alongside direct typed constructors, and renders an app
shell with an app bar, status text, palette toggle, tabs
(Overview / Controls / Feedback), cards, inputs, choice controls, sliders,
progress, spinners, badges, dividers, typography, info bars, tooltips and an
interactive ContentDialog.

Headless capture (software renderer, deterministic 1/60s animation ticks):

```powershell
$env:CGO_ENABLED = "0"
$env:WENYI_LIBRARY = "D:\code\wenyi\build\shared\libwenyi.dll"
$env:PATH = "D:\code\wenyi\build\shared;" + $env:PATH

go run ./examples/fluent-gallery --headless --frames 8 --palette light --renderer software --capture artifacts/gallery-light.bmp --tree artifacts/gallery-light.json
go run ./examples/fluent-gallery --headless --frames 8 --palette dark  --renderer software --capture artifacts/gallery-dark.bmp  --tree artifacts/gallery-dark.json
```

Useful flags: `--palette light|dark`, `--frames N`, `--width`, `--height`,
`--scale`, `--renderer auto|software|gpu`, `--capture file.bmp`,
`--tree file.json`, `--tab 0|1|2`, `--dialog` (open the ContentDialog for
captures), `--seconds N` (auto-exit in visible mode, 0 runs until closed).

Visible interactive mode (default without `--headless`): opens a native window
titled `Fluent 2 Gallery · wenyi` using the auto renderer; use
`--renderer software` or `--renderer gpu` to force one. Interactions include
editing the Display name (live preview title updates), storage slider (updates
the Sync & storage progress bar and percentage), profile checkbox/radios/
switches, buttons updating the app-bar status, tabs switching lazily built
panels, ContentDialog open/confirm/cancel, dismissible info bars, tooltip
anchors on hover, spinner rotation, progress stepping and a working palette
toggle that rebuilds the UI with an explicit alternate `Kit` (light ↔ dark; no
global theme state).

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

- exact official token conformance (all 187 palette fields light/dark, radii,
  spacing, strokes, font sizes/line heights/weights, 17 typography roles, six
  shadow levels) against `testdata/fluent_theme_ref.json`;
- kit defaults/options, font loading and fallback, duplicate and partial
  installation rejection, per-App registry isolation, `WithPalette` derivation
  and palette isolation between kits in one App;
- registry creation for all 22 components with nil/value/pointer options,
  rejection of unsupported options and unknown names, callbacks, and mixed
  composition with a second tiny kit in the same App;
- component geometry, programmatic callbacks/toggles/values, Canvas overlay
  accent pixels in light and dark palettes, slider/progress/spinner updates,
  tabs lazy panel switching, ContentDialog open/close with scrim, tooltip
  styles/open state, card/badge/field/info bar rendering, headless frame runs
  and BMP capture.

Text typing/keyboard pointer injection is not exposed by `go-wenyi`'s public
Go API at this time; tests exercise the same callbacks through programmatic
actions (`Activate`, `Toggle`, `SetChecked`, `SetValue`, `SetProgress`, `Tick`).
See `docs/fluent-design.md` §4 for the public ABI gaps.

## License

Apache-2.0. See [`LICENSE`](LICENSE). This is an independent external project;
it is not part of the wenyi repository or an official Microsoft package.
Fluent 2 token values originate from `microsoft/fluentui` (`@fluentui/tokens`,
MIT); see `testdata/README.md`.
