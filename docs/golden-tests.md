# Golden screenshot tests

`pkg/fluent/golden_test.go` owns the deterministic headless screenshot
regression suite for Fluent 2 components. Baselines live in
`pkg/fluent/testdata/golden/`.

## Deterministic setup

Every scene is rendered by the headless software renderer at:

- fixed geometry `720×520`, `ContentScale = 1`, `HighDPI = false`;
- bundled vector icons (`Design.Icons.UseVectors = true`) so icon rendering
  does not depend on a host icon font;
- explicit fixed Windows fonts loaded through `FontSpec`/`FontSource`:
  `SegUIVar.ttf` (regular), `seguisb.ttf` (semibold) and `segoeuib.ttf`
  (bold) from `%WINDIR%\Fonts`;
- deterministic component state (no animations, spinners or timers) with three
  forced commits before `Window.CaptureImage` so layout, overlays and focus
  rings settle.

The suite runs only when `runtime.GOOS == "windows"`, the three fixed Segoe UI
font files exist and the configured wenyi shared library exists. On other hosts
or when any of those assets is unavailable, every golden test skips with an
explicit reason. Baselines are captured and refreshed on a Windows reference
host with those exact fonts and the staged wenyi DLL.

`TestGoldenScreenshotsDeterministicRepeat` renders `controls_light` twice in
fresh headless apps and requires byte-identical PNG output.

## Baseline coverage

| Baseline | Palette / density | Coverage |
| --- | --- | --- |
| `controls_light` | light / comfortable | Button appearances and disabled state, IconButton, ToggleButton, TextBox, SearchBox, NumberBox, TextArea, Field, Checkbox, Radio, Switch, Slider, Rating, ProgressBar, Tag, Badge, Avatar, PresenceBadge, Persona, HyperlinkButton, Icon, InfoBar. |
| `controls_dark` | dark / comfortable | Same control set in the explicit dark palette. |
| `controls_compact` | light / compact | Same control set with the explicit compact density recipe. |
| `controls_high_contrast` | high contrast / comfortable | Same control set with `HighContrastDesign()`. |
| `collections_light` | light / comfortable | Tabs, ListView with selection, FileListView, DataGrid and InfoBar. |
| `collections_dark` | dark / comfortable | Same collection set in the explicit dark palette. |
| `collections_compact` | light / compact | Same collection set with compact metrics. |
| `collections_high_contrast` | high contrast / comfortable | Same collection set with `HighContrastDesign()`. |
| `dialog_light` | light / comfortable | Open ContentDialog with scrim, title, message, body Field/TextBox/Checkbox and equal-width Confirm/Cancel actions. |
| `dialog_dark` | dark / comfortable | Same open dialog in the explicit dark palette. |
| `tooltip_light` | light / comfortable | Open normal and inverted anchored Tooltip overlays. |
| `tooltip_dark` | dark / comfortable | Same tooltip overlays in the explicit dark palette. |
| `scrollbars_light` | light / comfortable | Vertical/horizontal ScrollArea and standalone ScrollBar with explicit Fluent track/thumb/hover/pressed tokens and 12/6px thickness/radius. |
| `scrollbars_dark` | dark / comfortable | Same scrollbar scenes in the explicit dark palette. |
| `scrollbars_compact` | light / compact | Same scrollbar scenes with compact 10/5px thickness/radius. |
| `scrollbars_high_contrast` | high contrast / comfortable | Same scrollbar scenes with `HighContrastDesign()`. |
| `showcase_light` | light / comfortable | New interactive gallery showcase coverage: DataGrid, TreeView, Breadcrumb, CommandBar, Dropdown, NumberBox, Rating, Badge, Avatar, PresenceBadge, Tag, custom-row ListView, Expander and elevation 4/16 surfaces. |
| `showcase_dark` | dark / comfortable | Same showcase scene in the explicit dark palette. |

## Tolerance

Comparison requires identical image dimensions and compares all RGBA channels
(0–255):

- maximum per-channel delta: `2` (`goldenMaxChannelDelta`);
- mean channel error over all pixels/channels: `0.05`
  (`goldenMeanChannelError`).

The tolerance absorbs insignificant raster noise while still detecting layout,
color, focus, density, typography and overlay regressions.

## Refreshing baselines

Run from the repository root with the staged wenyi library environment:

```powershell
$env:CGO_ENABLED = "0"
$env:WENYI_LIBRARY = "D:\code\wenyi\build\shared\libwenyi.dll"
$env:PATH = "D:\code\wenyi\build\shared;" + $env:PATH

$env:WENYI_GOLDEN_UPDATE = "1"
go test ./pkg/fluent -run TestGoldenScreenshots -count=1
Remove-Item Env:WENYI_GOLDEN_UPDATE

go test ./pkg/fluent -run "TestGoldenScreenshots" -count=1
```

Review every changed PNG in `pkg/fluent/testdata/golden/` before committing.
When adding a scene, add it to `goldenScenes()` in `golden_test.go`, update the
baselines with the commands above, and extend this table.

## Failure artifacts

On a mismatch the test prints the scene name, maximum channel delta, mean
channel error, tolerance limits and artifact paths, and writes readable PNGs to
`pkg/fluent/testdata/golden/failures/` (gitignored):

- `<scene>.actual.png` — the captured render;
- `<scene>.diff.png` — unchanged pixels dimmed to grayscale, differing pixels
  highlighted in magenta.

The failing test message also includes the baseline path and the exact refresh
command. A missing baseline writes `<scene>.actual.png` and fails with the same
refresh instruction.
