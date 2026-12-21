# Keyboard and accessibility semantics matrix

This document is the component-by-component accessibility and keyboard contract
for the Fluent kit. The executable companion is
`pkg/fluent/a11y_keyboard_matrix_test.go` (`TestA11yKeyboardMatrix*` and
`TestA11yActionAndSnapshot`), which uses wenyi's public a11y snapshot queries,
`App.A11yAction`, `Window.DumpA11yJSON` and deterministic key/pointer injection.

## Shared conventions

- A11y records come from `Element.A11y()` / `Window.DumpA11yJSON()` and use
  wenyi's roles (`Button`, `Checkbox`, `Radio`, `Switch`, `Slider`,
  `TextInput`, `Label`, `Image`, `List`, `ListItem`, `Dialog`, `Progress`,
  `Group`, `Tooltip`, `Status`, `Alert`, `Menu`, `MenuItem`). There are no
  core Tree/Grid roles; TreeView, DataGrid, NavigationView and Breadcrumb use
  the documented List/ListItem fallbacks with Expanded/Selected/Disabled flags,
  ValueNow and Row/Column/Level descriptions.
- Native controls expose checked state through `ValueNow` (Checkbox, Radio,
  Switch: `1`/`0`) while kit-managed toggles/checkable menu items expose
  `Checked` and `ValueNow`. Disabled native buttons remain focusable in the
  current core snapshot but ignore activation; kit-managed items expose the
  `Disabled` flag and are removed from roving order. Slider/Range keyboard
  changes are verified through value callbacks because core Range does not
  populate `ValueNow`.
- Roving containers expose exactly one Tab stop; arrow/Home/End navigation
  moves focus and selection within the container and Tab leaves it. Overlay
  focus traps disable outside focus targets while open and restore focus and
  outside focusability on close.
- Failures in the matrix tests name the component, interaction, expected
  contract and actual role/flags/name/focus/value.

## Component matrix

| Component | A11y role, name and state | Keyboard and focus contract |
| --- | --- | --- |
| `Icon` | Decorative: `None` + `Hidden`; semantic `IconLabel`: `Image` name label, description `IconDescription`; disabled exposes Disabled. | Not focusable; pointer/hover pass through. |
| `Text` | Native text content; selectable Text remains readable text. | Not focusable unless `TextSelectable(true)`; selection copy menu uses framework defaults. |
| `Button` | `Button` name label, Focusable; disabled button reports `Enabled=false` and ignores activation. | Focusable; Enter/Space activate `OnClick`; disabled activation is blocked. |
| `IconButton` | `Button` with glyph/label accessible name, Focusable. | Focusable; Enter/Space activate. |
| `ToggleButton` | `Button` name label, Checked + ValueNow 0/1/0.5, Disabled when disabled. | Focusable; Enter/Space toggle; three-state cycling when configured. |
| `MenuButton` | `Button` name label, Expanded while menu open, Disabled when disabled. | Focusable; Enter/Space/Down open anchored menu, Escape/selection closes and restores focus. |
| `SplitButton` | Root `Group` name label; action `Button` name label; chevron `Button` name "More options" (overridable), Expanded/Disabled. | Both buttons focusable; action activates, chevron Enter/Space/Down opens menu; Escape restores chevron focus. |
| `CompoundButton` | `Button` name primary label, Description secondary line, Disabled. | Focusable; Enter/Space activate. |
| `HyperlinkButton` | `Button` name label, Disabled. | Focusable; Enter/Space activate. |
| `Dropdown` | Trigger `Button` name label, Description placeholder/value, Expanded, ValueNow selected index; popup `List` name label; options `ListItem` with Selected/Disabled and descriptions. | Trigger focusable; Enter/Space/Down open; Up/Down/Home/End move through enabled options skipping disabled; Enter selects; Escape/Tab/outside close and restore trigger focus. |
| `Combobox` | `TextInput` name label, Description placeholder, Expanded; popup `List`, options `ListItem` Selected/Disabled, empty/loading `Status`. | Input focusable; Down/Up open and move; typing filters; Enter selects/commits; Escape/Tab/outside close and restore input focus. |
| `Calendar` | Root `Group` name label; day cells `ListItem` with full localized date names, Selected/Disabled flags; header buttons `Button`. | Roving day focus; arrows move days, Home/End week bounds, PageUp/PageDown month/year rollover with day clamping; Enter/Space selects; header buttons navigate months/years. |
| `DatePicker` | Input `TextInput` name label, Description placeholder, Expanded; clear button `Button`; popup calendar uses Calendar roles. | Input focusable; Down opens calendar, Up/Down/typing parse/validate, Enter commits; Escape/Tab/outside close and restore input focus. |
| `TimePicker` | Input `TextInput` name label, Description placeholder, Expanded; clear button `Button`; popup `List`/`ListItem` Selected/Disabled columns. | Input focusable; Up/Down step minutes, PageUp/PageDown hours, typing parses; Enter commits; Escape closes and restores input focus. |
| `ColorPicker` | Input `TextInput` name label, Description placeholder, Expanded; swatch trigger `Button` name "Choose color" with hex description; popup `Group` with preset/recent `Button` swatches and Alpha `Slider`. | Input focusable; swatch Enter/Space opens; arrow grid moves swatches, Enter/Space selects; Escape/Tab/outside closes and restores input focus. |
| `TagPicker` | Root `Group` name label; input `TextInput` name label/Description placeholder/Expanded; token chips `Group` with remove `Button` name "Remove <label>"; popup `List`/`ListItem`, empty/loading `Status`. | Input focusable; Down opens suggestions, typing filters, Enter adds active/custom token, Backspace/Delete removes chips, Escape/Tab closes and restores input focus. |
| `PeoplePicker` | Same roles as TagPicker with deterministic initials avatars in chips/suggestions. | Same keyboard contract as TagPicker. |
| `Expander` | Header `Button` name header, Expanded/Disabled flags. | Header focusable; Enter/Space toggle, Left/Right collapse/expand; lazy body builds on first expand. |
| `Accordion` | Item headers use Expander `Button` roles/flags. | Each enabled header follows Expander keyboard; single/multiple modes control expansion. |
| `Pagination` | Root `Group` name label; nav/page buttons `Button` names ("First/Previous/Next/Last page", "Page N"), Selected on current page, Disabled at bounds; ellipsis `None`+Hidden. | Tab/Enter/Space activate page/nav buttons; in-place reconciliation preserves focus order; optional page-size ContextMenu. |
| `Skeleton` | Decorative shapes `Hidden`; labeled skeleton `Status` name label. | Not focusable; shimmer is decorative and static under reduced motion. |
| `Avatar` | `Image` name person name; disabled state/ink. | Not focusable. |
| `PresenceBadge` | `Image` name state label ("Available", etc.). | Not focusable. |
| `Persona` | `Group` name primary name, Description secondary text. | Not focusable. |
| `Tag` | Static `Label` name label; toggle/clickable `Button` with Checked/Disabled; remove `Button` name "Remove <label>". | Toggle tag focusable with Enter/Space activation; remove button focusable after host in Tab order; disabled blocks activation. |
| `Rating` | `Slider` name label, ValueNow current value. | Focusable; Left/Down decrement, Right/Up increment, Home/End bounds; pointer/hover preview; disabled blocks changes. |
| `NumberBox` | Input `TextInput` name label, ValueNow; increment/decrement `Button` names "Increment"/"Decrement" with Disabled at bounds. | Input focusable; Up/Down step, wheel steps, typing commits on blur/Enter; invalid restores last valid; spin buttons keyboard activate. |
| `SearchBox` | Input `TextInput` name label; clear action `Button` name "Clear search" (customizable); invalid/disabled states. | Input focusable; Enter submits `OnSearch`; clear button clears, emits change and restores input focus. |
| `TextBox` | Native `TextInput` with placeholder/name, disabled/read-only/invalid states. | Focusable; text editing, selection/copy/paste, trailing action/clear focus behavior per options. |
| `TextArea` | Native multiline `TextInput` with placeholder/name, disabled/read-only/invalid states. | Focusable; multiline editing and framework text keys. |
| `Checkbox` | `Checkbox` name label, checked via ValueNow 1/0, Focusable. | Focusable; Space toggles checked. |
| `Radio` | `Radio` name label, selected via ValueNow 1/0, Focusable; RadioGroup option groups. | Focusable; Space selects; arrow group navigation follows native Radio group. |
| `Switch` / `Toggle` | `Switch` name label, checked via ValueNow 1/0, Focusable. | Focusable; Space toggles checked. |
| `Slider` | `Slider` role, Focusable; value updates verified through `OnValueChange` callbacks. | Focusable; Left/Down decrement, Right/Up increment; disabled blocks changes. |
| `ProgressBar` | `Progress` role. | Not focusable; determinate/indeterminate/vertical visuals. |
| `Spinner` | `Progress` role. | Not focusable; animation driven by tick/runtime. |
| `Badge` | `Label` name content. | Not focusable. |
| `Divider` | `None` + `Hidden`. | Not focusable. |
| `Card` | Container `Group`/native metadata; interactive variant focusable with focus ring. | Interactive cards focusable; Enter/Space/pointer activation follow Button behavior when interactive. |
| `Surface` | Container metadata. | Not focusable. |
| `Row` / `Column` | Plain flex container metadata (`Group`/`Generic`/`None` as exposed by core). | Not focusable themselves; children follow document order. |
| `Field` | Label/hint/error text associated around the control slot. | Label/control focus follows child control; required/error text visible. |
| `InfoBar` | `Status` name title, Description message; dismiss/action `Button`s. | Action before dismiss in Tab order; dismiss button focusable and keyboard activates; Escape not required. |
| `Tabs` | Tab buttons `Button` names tab labels; selected tab is the single roving Tab stop; optional close `Button` name "Close <label>"; overflow `Button` name overflow label with Expanded; overflow menu `Menu`/`MenuItem`. | Focus selected tab; Left/Right/Home/End move focus/selection, Enter/Space activate, Delete/middle-click requests close; Tab leaves the tab strip; overflow menu Escape restores focus. |
| `ContentDialog` | Native modal `Dialog` name title, Description message; confirm/cancel `Button`s; scrim hidden from interaction when closed. | Modal focus trap keeps Tab within dialog controls; Enter confirms, Escape/backdrop cancels, callbacks fire once; close restores focus to the previously focused element. |
| `Tooltip` | `Tooltip` name tooltip text when open; hidden/non-focusable. | Not focusable; native hover-delay or `SetOpen(true)` display; Escape/pointer leave dismisses per native flow. |
| `ListView` | Native `List` role. | Focusable; Up/Down moves selection, Home/End bounds, Enter/Space selection/activation per native List; row virtualization stays native. |
| `Term` | Native Term accessibility (text/grid semantics owned by wenyi Term). | Focusable; terminal input keys, selection, search and scrollback handled by native Term. |
| `ContextMenu` | Native `Menu`/`MenuItem` semantics with disabled/separator flags and item names. | Up/Down/Home/End move selection, Enter activates, Escape dismisses, typeahead selects; pointer placement clamped by native ContextMenu. |
| `Menu` | Popup `Menu` name label; rows `MenuItem` with Checked/Disabled/Expanded/Focusable and accelerator descriptions. | Focused item roving Up/Down/Home/End skip disabled/separators; Right/Enter opens submenu; Left closes submenu; Enter/Space activate; typeahead; Escape/Tab/outside dismiss and restore focus. |
| `MenuBar` | Root `Menu` name label; triggers `MenuItem` names with Alt+mnemonic descriptions, Expanded/Disabled/Focusable. | Single roving Tab stop; Left/Right wrap skipping disabled; Enter/Space/Down open, Up opens last item; open Left/Right switches top-level menus; Alt+mnemonic opens; Escape/Tab/outside restore trigger focus. |
| `CommandBar` | Root `Group` name label; actions `Button` names, Disabled/Checked/ValueNow; menu actions Expanded; overflow `Button` name overflow label with Expanded. | Roving single Tab stop Left/Right skips disabled/hidden; Enter/Space activate/toggle; Down/Up open menu; Escape/selection restores focus; RTL reverses traversal. |
| `Popover` / `Flyout` | Surface `Group` by default or `Dialog` with `PopoverModal(true)`, name label; content controls keep their own roles. | Auto-focus first content control; modal/trap mode disables outside focus and keeps Tab inside; Escape/outside/programmatic close restores previous focus (configurable policies). |
| `NotificationManager` / `Toast` | Manager `Group` name label; success/info toast `Status`, warning/error `Alert`, name title/Description message; action/dismiss `Button`s. | Action and dismiss buttons keyboard activate; timeout/hover-pause and queued toasts preserve deterministic callbacks; not a focus trap. |
| `Drawer` / `OverlayDrawer` | Overlay panel `Dialog` name label with close `Button` name close label; inline panel `Group` name label. | Overlay traps focus, auto-focuses first body control, Tab/Shift+Tab cycles inside; Escape/backdrop/close dismisses and restores previous focus/outside focusability. Inline panel follows normal flow. |
| `NavigationView` | Root `Group` name label; items list `List` name title; items `ListItem` names, Selected/Disabled flags, ValueNow; pane toggle `Button` Expanded. | Single roving Tab stop; Up/Down/Home/End move selection skipping disabled; Enter/Space/click select; toggle collapses/expands pane. |
| `Breadcrumb` | Root `Group` name label; trail `List` name label; items `ListItem` names, Disabled, current Selected/ValueNow 1/Description "Current page"; separators `None`+Hidden; overflow `Button` Expanded + menu. | Single roving Tab stop Left/Right/Home/End skipping disabled/current (RTL inverted); Enter/Space activates enabled items; overflow menu Escape restores focus. |
| `TeachingTip` | Surface `Dialog` name title, Description body; primary/secondary/close `Button`s; close name "Close" (overridable). | Auto-focus primary action; Tab cycles inside trap; Escape/close/action dismisses with reason and restores previous focus. |
| `Coachmark` | Same TeachingTip roles plus step label ("N of M"). | Same keyboard/focus contract plus primary/secondary advance step callbacks. |
| `TreeView` | Root `List` name label; rows `ListItem` names, Description "Level N", Expanded/Selected/Disabled flags, ValueNow. | Single roving Tab stop; Up/Down skip disabled, Home/End, Right expands or enters child, Left collapses or returns parent, Enter/Space activate/select; lazy expansion on first open. |
| `DataGrid` | Root `List` name label; sortable headers `Button` names with sort/filter descriptions; cells `ListItem` names, Description "Row R, Column C", Selected/ValueNow; empty/loading `Status`. | Header focus/Enter/Space sort, Alt+Left/Right resize, Alt+Shift+Left/Right reorder; cell roving arrows/Home/End/Enter/Space, editable Enter editor with Escape cancel/Tab commit; one cell Tab stop; headers/cells reveal horizontally. |
| `ScrollArea` | Native ScrollArea accessibility owned by wenyi; explicit vertical/horizontal axis and Fluent scrollbar recipe (track/thumb/hover/pressed, thickness/radius). | Native scrolling keys/wheel/focus behavior; `ScrollBy`/`ScrollTo`/`Offset`/extent APIs preserved; no theme/ambient state. |
| `ScrollBar` | Native ScrollBar accessibility owned by wenyi; vertical/horizontal standalone bar with explicit value/min/max and Fluent scrollbar recipe. | Native ScrollBar focus/pointer/keyboard stepping and `OnValueChange`; explicit local color/thickness/radius overrides. |
| `View3D` | Native View3D accessibility owned by wenyi (explicit local viewport). | Focusable native 3D viewport; camera/pick callbacks follow public View3D wrapper; no palette/theme derivation. |
| `MediaView` | Native MediaView accessibility owned by wenyi (explicit local player). | Focusable native player; Space play/pause and player keys follow public MediaView wrapper; no palette/theme derivation. |

## Runtime wrappers

The 23 definitions installed by `InstallRuntime` (`text`, `button`,
`iconbutton`, `textbox`, `textarea`, `checkbox`, `radio`, `switch`, `toggle`,
`slider`, `progressbar`, `spinner`, `badge`, `divider`, `card`, `surface`,
`row`, `column`, `field`, `infobar`, `tabs`, `dialog`, `tooltip`) wrap the
same component implementations above and inherit their roles, states and
keyboard contracts. Runtime props such as `label`, `placeholder`, `disabled`,
`checked`, `selected` and `open` project into those same a11y records.

## Verification

Run the matrix and related tests with:

```powershell
$env:CGO_ENABLED = "0"
$env:WENYI_LIBRARY = "D:\code\wenyi\build\shared\libwenyi.dll"
$env:PATH = "D:\code\wenyi\build\shared;" + $env:PATH

go test ./pkg/fluent -run "TestA11y|TestA11yKeyboardMatrix|TestA11yActionAndSnapshot" -count=1
```

The matrix covers a11y roles/names/descriptions/flags/values, disabled,
selected, checked and expanded states, deterministic key and pointer
injection, A11yAction focus/activation and `DumpA11yJSON` snapshots, Tab focus
order and roving single-Tab-stop behavior, overlay focus traps/restoration,
and component/interaction/expected/actual failure diagnostics.
