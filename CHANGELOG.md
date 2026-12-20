# Changelog

All notable user-visible changes are documented here.

## Unreleased

### Fluent kit

- Initial public import of the Fluent 2 / WinUI 3 component kit built on the
  public `go-wenyi` API: explicit per-`Kit` `Design` values (official resolved
  Fluent 2 palette tokens, WinUI 3 resource colors, metrics and recipes), no
  theme/global state, and no package-global registry.
- Components and runtime definitions covering layout, surfaces, buttons, cards,
  inputs, choice controls, sliders, progress, spinners, tabs, badges, dividers,
  fields, dialogs, tooltips and InfoBars, with Windows font/icon resolution and
  deterministic fallback behavior.
- Bottom-only TextBox/TextArea focus underline, Canvas overlay mask bleed for
  native indicators and ProgressBar fill masking, slider drag retention, and
  rounded ContentDialog corner coverage.
- Uniform 1px badge border slot across Filled/Tint/Outline/Ghost appearances so
  identical labels keep identical outer dimensions and matrix columns align.
- Runtime-driven `examples/fluent-gallery` with config/i18n integration,
  headless captures, tree dumps and deterministic light/dark/DPI tests.
- Public package, tests and fixtures organized under `pkg/fluent`; imports
  follow the `go-wenyi` public package at `github.com/dingtongbin/go-wenyi/pkg/wenyi`.
