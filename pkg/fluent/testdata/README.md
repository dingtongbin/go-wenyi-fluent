# testdata provenance

`fluent_theme_ref.json` in this directory is a copy of the resolved Fluent 2
theme reference used to generate `palette.go` and to verify the kit's tokens in
tests.

- Upstream project: [`microsoft/fluentui`](https://github.com/microsoft/fluentui)
- Upstream package: `@fluentui/tokens@1.0.0-alpha.25` (MIT license)
- Upstream commit inspected: `ec1e636931db09cf6e2138af77e8f6835ce9bc2e`
  (master branch, retrieved 2026-12-19)
- Resolved source: `D:\code\wenyi\build\fluent_theme_ref.json`, generated from
  `@fluentui/tokens` resolved `webLightTheme` and `webDarkTheme` token values
  plus the official `typographyStyles` role map.
- Local copy: `testdata/fluent_theme_ref.json`

The JSON file retains upstream token names and resolved CSS color/geometry
literals. It contains no Microsoft source code beyond the resolved token values
and the official OpenAPI-style token names; `@fluentui/tokens` is distributed
under the MIT license. The `fluent` Go module itself is Apache-2.0.

`winui3_resources_ref.json` in this directory holds the Windows 11 WinUI 3
theme resource colors used by `Palette.WinUI()` (surface, chrome, focus and
InfoBar severity brushes):

- Upstream project: [`microsoft/microsoft-ui-xaml`](https://github.com/microsoft/microsoft-ui-xaml)
- Upstream commit inspected: `1e1fac1ad0e21fcfe76effc7b2cfe8fc3d3738d9`
  (main branch, retrieved 2026-12-19)
- Upstream files: `controls/dev/CommonStyles/Common_themeresources_any.xaml`,
  `controls/dev/CommonStyles/ContentDialog_themeresources.xaml`,
  `controls/dev/CommonStyles/ToolTip_themeresources.xaml` and
  `controls/dev/InfoBar/InfoBar_themeresources.xaml` (MIT license)
- Values keep the XAML `#AARRGGBB` literal form so tests parse alpha-first
  directly. `winui_resources_internal_test.go` verifies every
  `WinUIResources` field for both palettes against this file.

`golden/` holds the committed deterministic headless golden PNG baselines for
`pkg/fluent/golden_test.go`. They are rendered with the software renderer at
720×520, 1x scale, bundled vector icons and fixed Windows Segoe UI fonts. See
`docs/golden-tests.md` for coverage, tolerance, skip conditions and refresh
instructions. Failure artifacts are written to `golden/failures/` (gitignored).
