# Changelog

All notable user-visible changes are documented here.

## Unreleased

### Fluent kit

- Fixed focus-trap regressions (issues #205, #206): inline Drawers with
  DrawerTrapFocus(true) register a passive focus scope so newer nested overlays
  stay focusable/focused without blocking earlier overlays' outside dismissal;
  focus traps and DataGrid/TreeView pending-focus watchers resubscribe and
  re-trap when layout changes introduce dynamically created controls.
- Fixed Toast text clipping regression (issue #204): non-clamped toasts keep
  title/message directly in the content row at natural rendered size without a
  clipping scroll viewport, layout measurement uses rendered text metrics and
  the real small-button minimum width for action sizing, and clamped tall
  toasts bound inner text width to the actual scroll viewport.
- Fixed overlay/focus regressions (#194, #195, #196, #197, #198, #199):
  overlay identity is app/scene scoped with stale pruning, nested focus traps
  reference-count original focusability across any close order, focus watchers
  subscribe to descendant focus targets (overlay traps and DataGrid/TreeView
  pending-restore cancellation), inline Drawers no longer register as overlays,
  outside dismissal only focuses genuine focusable targets (resolving beneath a
  drawer scrim), and PopoverModal's default trap honors explicit
  PopoverTrapFocus(false).
- Fixed picker regressions (#190, #191, #192, #193): TagPicker/PeoplePicker
  RTL mirrors root/chip/input ordering and text alignment, overflow uses the
  tightest Width/MaxWidth/laid-out flex/parent-content width and reflows on
  resize, focusing a suggestion syncs active/highlight/a11y and Enter selects
  the focused option, and the +N chip is a focusable Button that opens an
  accessible collapsed-token menu with keyboard/pointer remove actions.
- Fixed motion transition regressions (issue #187): Button/IconButton/variant
  buttons and Tabs buttons keep transition metadata on rest as well as hover/
  pressed states so leave transitions animate and interrupted transitions
  converge; Dialog modal/scrim and Tooltip drop inert transition metadata whose
  native open/close only toggles display/visibility; ListView row recipes omit
  non-functional transition metadata.
- Fixed regression bugs (#183, #184, #185, #186, #188, #189): NumberBox direct
  Max option keeps unbounded Min, vector icons restore round caps/joins above
  16px, tall Toast clamp/scroll re-applies on viewport resize, IconColorInherit
  uses the parent's own foreground/text role instead of sibling colors, Dropdown
  wheel scrolling syncs the popup ScrollBar, and ColorPicker typed previews stay
  uncommitted until commit/Escape/programmatic SetValue/SetText.
- Added explicit per-Kit motion tokens and transitions (issue #33): Design.Motion
  defines short/medium/long durations and standard/decelerate/accelerate
  easings; Button hover/press, Tabs underline, Dialog modal/scrim and Tooltip
  transitions use the tokens with deterministic reduced-motion suppression and
  interrupted-transition convergence tests.
- Added ListView custom row templates (issue #66): ListViewRows/ListViewItems
  support text, secondary text, icon, leading/trailing builders and disabled
  rows through the native List row builder while preserving virtualization,
  selection, variable two-line heights, compact density and runtime props.
- Fixed picker popup scroll and token layout regressions (issues #159, #161,
  #162): Dropdown/Combobox long popups show a compact Fluent ScrollBar
  synchronized with wheel/keyboard/drag, TagPicker/PeoplePicker suggestions are
  focusable listbox options with keyboard navigation, wheel scrolling, visible
  scrollbar and Selected a11y state, and token rows collapse overflow into a
  visible +N chip while keeping input/remove controls reachable in compact and
  RTL layouts.
- Fixed Toast/Skeleton visual regressions (issues #138, #156, #157): toast
  stack promotion includes inter-card spacing and tall toasts clamp to the
  viewport with a scrollable body; toast countdown progress depletes
  geometrically via the animatable progress property; Skeleton renders a
  soft-edged moving gradient sweep across rectangle/circle/text shapes with
  reduced-motion static fallback.
- Fixed responsive/focus/elevation regressions (issues #163, #175, #176):
  elevation recipes now apply both ambient and key shadow layers, virtualized
  DataGrid/TreeView pending focus restore is cancelled when another control
  takes focus, and autoAvailableWidth uses actual component/parent content
  width rather than parent border-box width.
- Fixed overlay/focus regressions (issues #129, #131, #132, #137, #151):
  nested overlay stack ignores parent outside-click while a child is open,
  exported *Props false values now disable default-true Drawer/Popover/Tabs/
  NavigationView/NotificationManager/TeachingTip behaviors, Menu pointer hover
  no longer focuses/paints keyboard rings, focus traps restore exact original
  focusability and re-trap dynamic focusables, and Popover/TeachingTip arrows
  stroke only outer edges without a base seam.
- Fixed icon regressions (issues #124, #125, #158): IconColorInherit now
  resolves the parent/child foreground role and updates on parent enabled
  changes, custom vector-only icon names render vectors without a glyph entry
  while unknown names keep literal fallback, and 16px bundled vectors use
  pixel-snapped geometry/strokes without vertex blobs.
- Fixed picker regressions (issues #170, #171, #123, #160): registry
  NumberBoxProps with Min: 0 and Max now clamp negative SetValue/typed input
  while omitted bounds stay unbounded; TimePicker Escape cancel paths emit
  restored OnChange/OnTextChange callbacks; ColorPicker typing previews without
  emitting change/recent until Enter/blur/selection commits; ColorPicker popup
  bounds height with an internal scroll area and shows an explicit empty state.
- Fixed NavigationView and overlay responsive regressions (issues #130,
  #139, #140): adaptive collapse uses the control's own/parent width and
  updates automatically on layout changes, manual expansion override resets
  after returning to the expanded policy width, disabled initial
  Selected/SelectedID targets are rejected, and Popover/Drawer/TeachingTip/Toast
  reposition automatically on window/parent layout changes.
- Fixed responsive layout regressions (issues #133–#136): Tabs close
  callbacks resolve the original tab by identity, StripGap is included in
  overflow fit and open overflow menus refresh after removal; CommandBar,
  Breadcrumb, InfoBar and Tabs now defer/recompute auto-width decisions from
  actual laid-out parent width via OnLayoutChanged subscriptions.
- Fixed DataGrid regressions (issues #144–#150): reconciled native focus
  across row/cell slot recycling, enforced row selection mode for controller
  SelectCell and safe zero-column/empty states, counted newline-separated wrap
  lines for variable row heights, limited focus borders to focused focus-visible
  cells, made resize/reorder pointer subscriptions lazy and cancel-safe, and
  added non-pinned horizontal scroll and regression coverage.
- Fixed TreeView regressions (issues #141–#143): slot recycling reconciles
  native focus with the logical focused row (blur/restore when offscreen),
  controller ToggleSelect enforces single-selection mode, and disabled nodes
  are consistently rejected by collapse/expand/select/activate across pointer,
  keyboard and controller paths; added regression tests.
- Fixed NumberBox initial a11y ValueNow and range handling (issues #126,
  #127): initial/programmatic/typed values update ValueNow immediately,
  omitted Min/Max are unbounded so negative values work, explicit Max <= Min
  marks the field invalid with a deterministic Min clamp and accessible
  description; fixed Dropdown invalid focused border to use the error color in
  light/dark palettes (issue #128).
- Opted ListView into `WY_PROP_ROW_STATE_STYLES` after wenyi restored List
  host state styles (issue #165), keeping per-row hover/pressed/selected/focus
  recipes while preserving the host surface and focus border; added explicit
  zero Button gaps across kit Button recipes to preserve Fluent layout with the
  new wenyi gap-presence semantics.
- Fixed TimePicker popup keyboard accessibility (issue #122): popup columns are
  focusable with roving selection, Left/Right switch columns, Up/Down/Home/End/
  PageUp/PageDown change values, Enter/Tab commit and Escape cancels/restores
  input focus; non-step current minutes/seconds remain visibly selected in
  step-limited lists and PageUp/PageDown comments are corrected.
- Fixed DatePicker keyboard-open popup to move focus into the Calendar day grid,
  support arrow/Home/End/PageUp/PageDown/Enter navigation and Escape/Tab close
  with input focus restoration (issue #121).
- Fixed toggle Tag accessibility flags to always clear Checked/Disabled when
  toggled off while preserving unrelated flags (issue #120).
- Fixed Tag remove-button keyboard activation bubbling to the host Tag and
  toggling/activating it (issue #119); Enter/Space on the remove button now
  only emits remove, while Tag host keyboard activation is unchanged.
- Fixed TextBox/TextArea/SearchBox clear button visibility without an
  OnTextChange callback (issue #118): clear visibility now refreshes from text
  input, layout and focus changes independently of callbacks.
- Fluent ScrollArea/scrollbar styling (issue #35): added
  `ScrollbarMetrics` (comfortable 12/6px, compact 10/5px),
  `Palette.ScrollbarColors()` explicit light/dark Fluent track/thumb/hover/
  pressed tokens, `Kit.ScrollArea`/`Kit.ScrollBar` constructors and options,
  `ScrollAreaProps`/`ScrollBarProps` registry factories
  (`fluent.scrollarea`/`fluent.scrollbar`), `Kit.ApplyScrollbarStyle` for raw
  wenyi scroll elements, and applied the recipe to TreeView, DataGrid
  (including horizontal hscroll), NavigationView, Drawer body and gallery
  shell scrolling surfaces. Added scrollbar light/dark/compact/high-contrast
  golden baselines and docs/tests.
- Keyboard and accessibility semantics matrix (issue #72): added
  `pkg/fluent/a11y_keyboard_matrix_test.go` and
  `docs/accessibility-keyboard-matrix.md` covering every component family's
  a11y roles, names, descriptions, disabled/selected/checked/expanded states
  and keyboard/focus contract; automated a11y snapshot, `App.A11yAction` and
  `Window.DumpA11yJSON` assertions; deterministic key/pointer injection; Tab
  focus order and roving single-Tab-stop checks; overlay focus traps and focus
  restoration; component/interaction/expected/actual failure diagnostics.
  Also added `Dialog` role/name/description and pre-open focus restoration to
  ContentDialog, and `Tooltip` role/name metadata to Tooltip.
- Deterministic golden screenshot suite (issue #71): added
  `pkg/fluent/golden_test.go` with committed headless software-renderer
  baselines for controls, Tabs/ListView/FileListView/DataGrid/InfoBar
  collections, open ContentDialog and normal/inverted Tooltip overlays in
  light, dark, compact and high-contrast designs; fixed 720×520 1x geometry,
  explicit Windows Segoe UI fonts and bundled vector icons; max/mean channel
  tolerance; actual/diff PNG failure artifacts; `WENYI_GOLDEN_UPDATE=1`
  refresh mode; documented skip reasons for unavailable fonts/assets; and
  byte-identical repeatability coverage. Added `docs/golden-tests.md`.
- Fluent gallery component catalog (issue #70): added the `catalog` gallery
  section with direct public `Kit.*` constructors for every exported component
  family (base actions/inputs/status, pickers/calendars, data/navigation/
  skeletons, menus/overlays, file/terminal/3D/media engine wrappers), explicit
  comfortable and compact density examples, English/Simplified Chinese catalog
  copy, constructor-coverage and headless layout/geometry/dark-palette tests,
  and updated gallery documentation.
- DataGrid column resizing/reorder/pinned and cell editing (issue #65): added
  `DataGridPin`/`DataGridPinLeft`/`DataGridPinRight`, column `Editable`,
  `Reorderable`, `Pinned`, `DataGridColumnOrder`, `DataGridColumnReorder`,
  `DataGridOnColumnReorder`, `DataGridCellEditable`, `DataGridClientEdit`,
  `DataGridValidateCellEdit`, `DataGridOnCellEditStart`/`Commit`/`Cancel`/
  `Change`/`Invalid`, Alt+Left/Right keyboard resize and Alt+Shift+Left/Right
  keyboard reorder, pointer drag reorder, leading/trailing pinned columns with
  native horizontal ScrollBar and controller `ColumnOrder`/`SetColumnOrder`/
  `MoveColumn`/`HorizontalOffset`/`MaxHorizontalOffset`/`SetHorizontalOffset`/
  `ScrollToColumn`, inline editor TextBox with Enter/Escape/Tab lifecycle,
  validation invalid state, focus restoration, controlled edit persistence,
  controller editing APIs, headless tests and docs.
- DataGrid sorting and filtering (issue #64): added `DataGridSortDirection`/
  `DataGridSortDescriptor`, `Filterable` columns, `DataGridSorts`,
  `DataGridMultiSort`, `DataGridClientSort`, `DataGridClientFilter`,
  `DataGridSortComparator`, `DataGridFilterMatcher`, `DataGridFilter`/
  `DataGridFilters`, `DataGridFilteredEmptyText`, `DataGridOnSortChange`,
  `DataGridOnFilterChange`, controller `Sorts`/`SetSorts`/`ToggleSort`/
  `ClearSort`/`Filter`/`SetFilter`/`ClearFilter`/`ClearFilters`/`FilterCount`/
  `IsFiltered`/`TotalRowCount`/`SetRows`, asc/desc header indicators,
  stable single/multi-column client sorting, anchored filter Popover with live
  input and Clear, filtered-empty state, original-row selection preservation,
  headless tests and docs.
- DataGrid / Table base component (issue #63): added `Kit.DataGrid` /
  `fluent.datagrid` with `DataGridColumn`/`DataGridProps`/`DataGridOption`/
  `DataGridController`/`DataGridSelectionMode` (row/cell/none), stable clamped
  column widths, ellipsis/wrapped cells and variable row heights, focusable
  sortable-ready headers, pointer resize handles with min/max and
  `OnColumnResize`, virtualized rows in native ScrollArea, row/cell selection
  with roving arrow/Home/End/Enter/Space navigation and callbacks,
  empty/loading states, controller selection/focus/scroll/column-width/loading/
  refresh API, compact `DataGridMetrics`, headless tests and docs.
- TreeView component (issue #62): added `Kit.TreeView` / `fluent.treeview` with
  `TreeNode`/`TreeViewProps`/`TreeViewOption`/`TreeViewController` and
  `TreeSelectionMode` (single/multi), hierarchical nodes with icons, trailing
  tint badges, disabled nodes, initial/expanded IDs, lazy expansion callback,
  roving Up/Down/Home/End/Left/Right/Enter/Space keyboard semantics,
  List/ListItem a11y fallback states with Level descriptions, bounded virtual
  row-slot pool over native ScrollArea with top/bottom spacers, controller
  selection/expansion/focus/scroll/refresh API, compact `TreeViewMetrics`,
  headless tests and docs.
- ListView compatibility with wenyi per-row List state styles: hover, pressed
  and selected fills now apply per row (`SubtleBackgroundHover`/
  `SubtleBackgroundPressed`/`SubtleBackgroundSelected`, 4px radius) while the
  list host keeps its base surface; a configured host border follows
  keyboard/programmatic focus via the public focus callback without layout
  shift. Updated tests and docs.
- Tabs closable, overflow and keyboard semantics (issue #61): extended
  `TabItem` with `Closable`/`CloseLabel`, `TabsProps`/options with
  `TabsClosable`/`Closable()`, `OnTabClose`/`TabsOnClose`,
  `TabsCloseRemovesTab`, `TabsOverflow`/`TabsScrollable`,
  `TabsOverflowLabel`, and `TabsController.RemoveTab`, `Width`, `SetWidth`,
  `Refresh`, `OverflowCount`, `VisibleCount`; added per-tab close buttons
  (20/16 comfortable/compact), middle-click and Delete close requests without
  accidental activation, selected-only close focusability, roving Left/Right/
  Home/End selection/focus with Enter/Space activation, overflow Menu collapse
  keeping the selected tab visible, lazy panel preservation/rebuild on removal,
  headless tests and docs.
- InfoBar responsive horizontal layout and action slot (issue #60): added
  `InfoBarHorizontal(bool)` / `InfoBarHorizontalMode()`,
  `InfoBarHorizontalBreakpoint(px)`, `InfoBarAction(func(*wenyi.Element))`,
  `InfoBarOnModeChange(func(InfoBarLayoutMode))`,
  `InfoBarControl(func(*InfoBarController))` (`Mode`, `Horizontal`,
  `Responsive`, `SetResponsive`/`SetHorizontal`, `Width`, `SetWidth`,
  `Refresh`), `InfoBarLayoutMode` (`InfoBarLayoutStacked`/
  `InfoBarLayoutHorizontal`) and `InfoBarMetrics` horizontal gap/action gap/
  breakpoint (480 comfortable, 420 compact), inline wide title/message layout
  with stacked narrow fallback, action slot with action-before-dismiss focus
  order, explicit message wrap width preserving wrapping height, overlay
  alignment, headless tests and docs.
- TeachingTip / Coachmark component (issue #58): added `Kit.TeachingTip` /
  `Kit.Coachmark` / `fluent.teachingtip` / `fluent.coachmark` returning a typed
  `*TeachingTip` wrapper with `TeachingTipProps`/`CoachmarkProps`/
  `TeachingTipOption`/`CoachmarkOption`/`TeachingTipController`/`Coachmark`
  aliases (title/body/tone icon, primary/secondary/close actions, step state,
  anchor/point/corner placement, four-side flipping/clamping/arrow, light-
  dismiss/Escape/focus policies, deterministic dismiss reasons and callbacks,
  controller content/placement/step control), scene-root absolute fallback,
  Dialog role with title/body description, compact `TeachingTipMetrics`,
  headless tests and docs.
- Breadcrumb component (issue #55): added `Kit.Breadcrumb` /
  `fluent.breadcrumb` with `BreadcrumbItem`/`BreadcrumbProps`/
  `BreadcrumbOption`/`BreadcrumbController` (items with label/icon/A11yName/
  current/disabled/onClick, explicit current index, icon/text separators,
  overflow label, MaxItems, label, item-click and overflow-open callbacks,
  controller), non-interactive current page semantics, disabled rows,
  Width/MaxItems overflow collapse into an anchored accessible Menu, roving
  Left/Right/Home/End keyboard focus with RTL ordering/arrows, compact
  `BreadcrumbMetrics`, headless tests and docs.
- NavigationView component (issue #54): added `Kit.NavigationView` /
  `fluent.navigationview` with `NavigationViewItem`/`NavigationViewGroup`/
  `NavigationViewProps`/`NavigationViewOption`/`NavigationViewController`
  (groups/items, selected index/ID, expanded/adaptive/breakpoint, title/label,
  header/footer/content builders, select/expanded-change callbacks,
  controller), grouped icon+label rows with brand selection indicator,
  disabled rows, native scrolling item ScrollArea, header/footer slots,
  adaptive icon-only collapse without clipped labels, roving Up/Down/Home/End
  keyboard focus/selection, List/ListItem/Selected/ValueNow a11y state,
  compact `NavigationViewMetrics`, headless tests and docs.
- Drawer / OverlayDrawer component (issue #53): added `Kit.Drawer`/
  `Kit.OverlayDrawer` / `fluent.drawer`/`fluent.overlaydrawer` returning a
  typed `*Drawer` wrapper with `DrawerProps`/`OverlayDrawerProps`/
  `DrawerOption` (left/right side constants, overlay/inline mode constants,
  title/header/body/footer slots, label/close label, scrim, Escape/backdrop
  dismissal policies, trap/restore/auto focus, close button, initial open,
  open/close/open-change/dismissed callbacks, controller, shared width bounds/
  background/border/radius/debug options), scrolling body ScrollArea,
  viewport-clamped sizing, focus trap/restore, compact `DrawerMetrics`,
  headless tests and docs.
- NotificationManager / Toast component (issue #52): added
  `Kit.NotificationManager`/`Kit.Toast` /
  `fluent.notificationmanager`/`fluent.toast` returning a typed
  `*NotificationManager` wrapper with `Toast`/`ToastProps`/
  `NotificationManagerProps`/`NotificationManagerOption` (corner, max visible
  queue/stack policy, default timeout, progress toggle, pause-on-hover, width,
  dismiss label, show/action/dismiss callbacks, controller), severity tones,
  title/message/action/icon, dismiss button, timeout/progress animation,
  reduced-motion static progress, bounded non-overlapping corner stacking,
  polite/assertive Status/Alert live-region roles, deterministic dismiss
  reasons, compact `ToastMetrics`, headless tests and docs.
- Popover / Flyout component (issue #51): added `Kit.Popover`/`Kit.Flyout` /
  `fluent.popover`/`fluent.flyout` returning a typed `*Popover` wrapper with
  `PopoverProps`/`FlyoutProps`, arbitrary content hosting, anchor element or
  point, four-side placement with flip/clamp, offset, optional arrow, modal
  scrim, configurable light-dismiss/outside-click/Escape/focus-trap/restore/
  auto-focus policies, open/close/open-change/dismissed callbacks, scroll
  repositioning and controller Reposition, nested overlay stacking, compact
  `PopoverMetrics`, headless tests and docs.
- CommandBar component (issue #50): added `Kit.CommandBar` /
  `fluent.commandbar` with `CommandBarItem`/`CommandBarProps`/`CommandBarOption`
  (`CommandBarItems`, `CommandBarLabel`, `CommandBarIconOnly`,
  `CommandBarOverflowLabel`, `CommandBarOnItemActivated`, `CommandBarOnToggle`,
  `CommandBarControl`, shared Size/Width/Background/Border/Radius/RTL/Debug
  options), primary icon+label and icon-only actions, separators, toggle and
  menu actions, secondary overflow items, responsive overflow collapsing at an
  explicit width with original-index mapping, roving keyboard focus, RTL order
  and arrows, compact density `CommandBarMetrics`, controller
  overflow/width/toggle control, headless tests and docs.
- MenuBar component (issue #49): added `Kit.MenuBar` / `fluent.menubar` with
  `MenuBarItem`/`MenuBarProps`/`MenuBarOption` (`MenuBarItems`, `MenuBarLabel`,
  `MenuBarOpenOnHover`, `MenuBarOnItemActivated`, `MenuBarOnOpenChange`,
  `MenuBarOnDismissed`, `MenuBarControl`, shared size/debug options), roving
  horizontal focus, `&`/`AccessKey` mnemonics with Alt+mnemonic and controller
  `OpenMnemonic` hooks, Down/Up/Enter/Space/click opening, open-menu Left/Right
  switching, hover switching, click-commit/toggle semantics, Menu/MenuItem
  accessibility roles, viewport-aware resizing behavior, headless tests and
  docs. Extended `Menu` with `MenuOnHorizontalNavigate` and `OpenBelowLast`.
- Menu component (issue #48): added `Kit.Menu` / `fluent.menu` returning a
  typed `*Menu` wrapper with `MenuItem`/`MenuProps`/`MenuOption` (`MenuItems`,
  `MenuLabel`, `MenuOnItemActivated`, `MenuOnDismissed`, `MenuOnOpenChange`,
  `MenuAnchor`, shared size/width/height/color/border/radius/debug options),
  icons, display accelerators, separators, disabled rows, checkable and radio
  states, nested submenus, keyboard typeahead/arrows/Home/End/Enter/Escape/Tab,
  pointer hover/click submenu opening, outside-click dismissal, focus
  restoration, viewport clamping/flipping and Menu/MenuItem accessibility
  roles. Added `Metrics.Menu` (`MenuMetrics`) comfortable 24/32/40 and compact
  24/28/32 ramps, headless tests and docs.
- TagPicker / PeoplePicker composite inputs (issue #45): added `Kit.TagPicker`
  / `fluent.tagpicker` and `Kit.PeoplePicker` / `fluent.peoplepicker` sharing a
  token-input primitive (`TagPickerProps`/`PeoplePickerProps` alias,
  `PickerOption`, `PickerToken`, `PickerItem`, `PickerController`), with
  reconciled removable focusable chips (icons for tags, deterministic initials
  avatars for people), editable query input, duplicate and max-count
  enforcement, optional custom token creation, default/custom filtering,
  loading/empty suggestion rows, clamped/flipped scene-root absolute
  suggestion popup fallback, keyboard navigation/selection/removal/dismissal,
  controller API and compact sizing. Added headless tests and docs.
- ColorPicker component (issue #44): added `Kit.ColorPicker` /
  `fluent.colorpicker` with `ColorPickerProps`/`ColorPickerOption`
  (`ColorPickerValue`, `ColorPickerFormat` hex/rgb/hsv, `ColorPickerAlpha`,
  `ColorPickerPresets`, `ColorPickerRecent`/`ColorPickerRecentMax`,
  `OnColorPickerRecent`, `ColorPickerPlaceholder`, `ColorPickerLabel`,
  `ColorPickerSwatchLabel`, `OnColorPickerChange`, `OnTextChange`,
  `ColorPickerControl`), native Input with leading swatch trigger and trailing
  chevron, hex/rgb/hsv parsing/formatting, explicit alpha channel and popup
  alpha slider, checkerboard swatch previews, default/custom presets, recent
  swatch list, invalid border/icon preserving last valid value, clamped/
  flipped scene-root absolute swatch popup fallback with arrow-key navigation
  and Escape/Tab/outside-click dismissal, controller and compact sizing.
  Added headless tests and docs.
- TimePicker component (issue #43): added `Kit.TimePicker` /
  `fluent.timepicker` with `TimePickerProps`/`TimePickerOption`
  (`TimePickerValue`, `TimePickerMin`, `TimePickerMax`, `TimePickerFormat`,
  `TimePicker12Hour`, `TimePickerShowSeconds`, `TimePickerMinuteStep`,
  `TimePickerSecondStep`, `TimePickerAMLabel`/`TimePickerPMLabel`,
  `TimePickerPlaceholder`, `TimePickerLabel`, `TimePickerClearLabel`,
  `OnTimePickerChange`, `OnTextChange`, `TimePickerControl`), formatted
  editable native Input chrome with clock icon/clear action/validation
  underline+icon, 12/24-hour and optional seconds formatting, Up/Down minute
  step and Ctrl+Up/Down second step with midnight rollover, PageUp/PageDown
  hour shift, min/max clamping, clamped/flipped scene-root absolute multi-
  column hour/minute/second/period popup fallback, Escape/Enter/Tab/outside
  dismissal, controller and compact sizing. Added headless tests and docs.
- Calendar and DatePicker components (issue #42): added `Kit.Calendar` /
  `fluent.calendar` (`CalendarProps`/`CalendarOption`: fixed six-week 42-day
  grid with adjacent-month dates, today/selected/range/disabled rules,
  weekday/month/date-format localization hooks, header month/year navigation,
  roving keyboard grid with leap-year rollover, range mode and controller) and
  `Kit.DatePicker` / `fluent.datepicker` (`DatePickerProps`/`DatePickerOption`:
  formatted editable native Input with live parse/validation, min/max/
  disabled-date/weekday rules, clear action, invalid border/icon preserving
  last valid value, clamped/flipped scene-root absolute Calendar popup
  fallback, Escape/Tab/outside dismissal, focus restoration, controller).
  Added headless tests and docs.
- Combobox / AutoComplete component (issue #39): added `Kit.Combobox` /
  `fluent.combobox` with `ComboboxProps`/`ComboboxOption`
  (`ComboboxItems` sharing `DropdownItem`, `ComboboxSelected`,
  `ComboboxPlaceholder`, `ComboboxLabel`, `ComboboxFreeText`,
  `ComboboxFilter`, `ComboboxEmptyText`, `OnTextChange`, `OnComboboxSelect`,
  `OnComboboxCommit`, `ComboboxControl`), editable native Input chrome with
  underline/validation icon/chevron/loading arc, filtered scene-root absolute
  List/ListItem popup fallback rebuilt while typing, arrow highlight
  navigation, Enter/Escape/Tab/outside-click selection-only vs free-text
  policies, empty/loading/disabled/invalid/compact states and controller API.
  Added headless tests and docs.
- Dropdown / Select component (issue #38): added `Kit.Dropdown` /
  `fluent.dropdown` with `DropdownProps`/`DropdownOption`
  (`DropdownItems` with `DropdownItem{Label, Description, Icon, Disabled}`,
  `DropdownSelected`, `DropdownPlaceholder`, `DropdownLabel`,
  `DropdownControlled`, `OnDropdownChange`, `DropdownControl`), trigger
  placeholder/selected icon+label/chevron with Button role and Expanded/
  Disabled/ValueNow a11y, scene-root absolute List/ListItem popup fallback
  with viewport clamping/flipping and height-limited scrolling, pointer/
  keyboard/typeahead selection, Escape/Tab/outside-click dismissal, focus
  restoration, invalid/disabled/compact states and controller API. Added
  headless tests and docs.
- Button variants (issue #37): added `Kit.ToggleButton` /
  `fluent.togglebutton` (checked/indeterminate/three-state cycling, controller,
  change callbacks, Checked flag and ValueNow a11y, primary/secondary colors),
  `Kit.MenuButton` / `fluent.menubutton` and `Kit.SplitButton` /
  `fluent.splitbutton` (anchored ContextMenu opened by pointer/Enter/Space/
  Down, Escape/item activation dismissal, Expanded/Disabled a11y flags,
  SplitButton joined action+chevron geometry), `Kit.CompoundButton` /
  `fluent.compoundbutton` (left-aligned icon + stacked primary/secondary
  text with description a11y) and `Kit.HyperlinkButton` /
  `fluent.hyperlinkbutton` (transparent brand link colors), with shared
  appearance/size/compact density, disabled/loading arcs, focus rings,
  headless tests and docs. `ContextMenuItems`/`ContextMenuOnItemActivated`/
  `ContextMenuOnDismissed` now also configure MenuButton and SplitButton.
- Pagination component (issue #56): added `Kit.Pagination` /
  `fluent.pagination` with `PaginationProps`/`PaginationOption`
  (`PageCount`, `CurrentPage`, `SiblingCount`, `PaginationCompact`,
  `HideFirstLast`, `PageSizes`/`PageSize`/`PageSizeLabel`, `PaginationLabel`,
  `OnPageChange`, `OnPageSizeChange`, `PaginationControl`), deterministic
  ellipsis ranges, first/previous/next/last and page buttons disabled at
  boundaries, selected/disabled a11y flags and focus rings, keyboard
  Tab/Enter/Space activation, optional page-size ContextMenu selector that
  resets to page 1, disabled/compact/narrow-width trimming and a controller
  API. Added headless tests and docs.
- Accordion / Expander components (issue #57): added `Kit.Expander` /
  `fluent.expander` (header button, icon/extra content, rotating chevron,
  Enter/Space/Left/Right keyboard behavior, lazy body rebuild/destroy,
  disabled/controlled/uncontrolled state, controller and Expanded/Disabled
  a11y flags) and `Kit.Accordion` / `fluent.accordion` (single/multiple
  expanded modes, controlled requests, disabled items, controller and
  callbacks), with `Metrics.Expander` comfortable/compact geometry. Added
  headless tests and docs.
- Skeleton / Shimmer loading placeholders (issue #67): added `Kit.Skeleton` /
  `fluent.skeleton` with rectangle/circle/text shapes, explicit sizes/radius
  and colors, `SkeletonShimmer` native-clock pulsing animation (Window.Run/
  App.Frame/Animation.Seek), `SkeletonActive`/`SkeletonControl` pause/hide,
  reduced-motion static fallback, decorative-hidden or labeled Status
  accessibility, and `SkeletonText`/`SkeletonListRow`/`SkeletonCard`
  composition helpers using `Metrics.Skeleton` comfortable/compact rhythm.
  Added light/dark animation-phase tests and docs.
- Avatar, Persona and presence badge components (issue #68): added
  `Kit.Avatar` / `fluent.avatar` (deterministic initials/fallback color,
  cover-cropped texture image with fallback, sizes/shapes/colors/disabled),
  `Kit.PresenceBadge` / `fluent.presence` (available/away/busy/offline colors,
  ring/size/labels) and `Kit.Persona` / `fluent.persona` (avatar + primary/
  secondary text + bottom-right presence overlay, compact/disabled/RTL).
  Added `Metrics.Avatar` comfortable/compact ramps, headless tests and docs.
- Tag / Chip component (issue #69): added `Kit.Tag` / `fluent.tag` with
  `TagProps`/`TagOption` (color families, sizes, leading icon, removable close
  action, toggle/selected state, disabled state, click/remove/change
  callbacks), pointer/keyboard activation, accessible remove button and
  selected/disabled a11y flags. Added `Metrics.Tag` comfortable/compact recipes,
  headless tests and docs.
- Rating control (issue #47): added `Kit.Rating` / `fluent.rating` with
  `RatingProps`/`RatingOption` (`RatingMax`, `RatingStep`, `RatingIcons`,
  `RatingEmptyColor`, `RatingFilledColor`, `RatingLabel`, `OnValueChange`,
  `RatingControl`), hover preview, pointer click commit, keyboard
  arrows/Home/End, fractional step snapping and half-star clipping, disabled
  and compact states, Slider-role accessibility with live value and focus ring.
  Added headless tests and docs.
- NumberBox component (issue #41): added `Kit.NumberBox` / `fluent.numberbox`
  with `NumberBoxProps`/`NumberBoxOption` (`Min`/`Max`/`Step`,
  `NumberPrecision`, `NumberFormat`/`NumberParse`, `HideSpinButtons`,
  `NumberLabel`, `OnValueChange`, `OnTextChange`, `NumberControl`), spin
  buttons, Up/Down and wheel stepping, clamping/rounding, invalid/empty commit
  restore, disabled/read-only/invalid/compact states and accessibility
  names/value. Added headless tests and docs.
- SearchBox component (issue #40): added `Kit.SearchBox` / `fluent.searchbox`
  with `SearchBoxProps`/`SearchBoxOption` (`SearchLabel`, `OnSearch`,
  `ClearLabel`, shared input options), leading search icon, conditional clear
  action with accessible name/callback/focus restoration, Enter submit
  callback, TextInput accessibility role, disabled/read-only/invalid/compact
  states and docs toolbar/filter-bar usage. Added headless tests.
- TextBox/TextArea icon slots and clear action (issue #46): added
  `LeadingIcon`, `TrailingIcon`, `ClearButton`, `ClearLabel`, `TrailingAction`
  and `RTL` options/props/runtime props for inputs, with reserved slot padding
  that keeps text, icons and the focus underline clear, conditional clear
  button with accessible name/callback/focus restoration, accessible trailing
  action button, disabled/read-only/compact handling and RTL side swapping
  including invalid-indicator clearance. Added headless geometry, pixel,
  pointer/action and runtime tests; updated docs.
- Cross-platform font loading strategy (issue #34): added `FontSource`
  (`FontSourceFromBytes` via `App.LoadFontBytes` without temporary files,
  `FontSourceFromPath`), `FontSpec` per-weight source lists and
  `WithFontSource(weight, source)`. Text loading now resolves explicit sources
  → configured/system files → platform UI font fallback chain
  (Windows/macOS/Linux/Android/HarmonyOS directories and faces) → wenyi default
  font, with predictable bold → semibold → regular weight fallback, stable role
  line boxes and loaded-variant reporting. Added platform-chain, source,
  missing/invalid fallback and isolation tests; updated docs.
- Bundled icon vector asset set and deterministic fallback (issue #28): added
  an original Apache-2.0 Fluent-style vector subset in `bundled_icons.go`
  covering every default canonical icon (`IconSet.Vectors`), rendered on
  paint-only Canvas nodes when no PUA system icon font is loaded or when
  `IconSet.UseVectors` is true, across standalone Icon, Button, IconButton,
  Tabs, Badge and InfoBar. Apps can override glyphs/symbols/vectors per Kit
  through `Design.Icons`; missing vectors or a non-nil empty vector map fall
  back to deterministic Unicode symbol text. Added NOTICE attribution, docs,
  and light/dark 16/20/24/missing-glyph/non-Windows tests.
- Honor the public core's authoritative explicit Button gap (wenyi issue #44):
  composed icon+label Buttons and Tabs now use the recipe leading padding
  directly without subtracting a fixed 6px core gap, keeping labels, icons and
  focus rings centered and AlignStart rows at the recipe padding with the
  current wenyi core.
- Density profiles (issue #32): added explicit `Density` values
  `ComfortableDensity` (unchanged default) and `CompactDensity` (24/28/32
  control ramp, 14/16/20 icons, tightened paddings/gaps/tabs/List rows/badges/
  dialog/InfoBar/card/tooltip metrics, 24px minimum interactive heights),
  `WithDensity` Kit option, `Design.WithDensity`/`Kit.WithDensity`,
  `MetricsForDensity`/`CompactMetrics`/`ComfortableMetrics`, `Metrics.Density`
  and `Kit.Density()`. Added metric-consistency and headless geometry/pixel
  tests in both densities and docs.
- System appearance mapping (issue #30): added value-based
  `PaletteFromSystem(wenyi.SystemTheme)`, `DesignFromSystem(theme)`,
  `AppearanceFromSystem(theme)`, `SystemAppearance`, OS color-scheme/flag
  constants and `Kit.Appearance()`/`Kit.HighContrast()`/`Kit.ReducedMotion()`.
  Light/dark, high contrast, reduced-motion and system accent ramp facts map
  into explicit per-Kit values with no global theme state; documented the
  app-owned refresh flow on `WindowEventThemeChanged` and added fixed-fixture
  tests.
- High-contrast palette (issue #31): added `HighContrastPalette()`,
  `HighContrastPaletteFromSystem(theme)`, `HighContrastDesign()`,
  `Palette.IsHighContrast()` and high-contrast `Palette.WinUI()` resource
  chrome with opaque surfaces, white ink/borders, yellow brand/focus accent,
  bright status colors and high-contrast hover/pressed/selected/disabled
  states. Added WCAG contrast recipe tests, fixed system-color fixtures and
  headless high-contrast component captures; updated docs.
- Standalone Icon primitive (issue #29): added `Kit.Icon` /
  `fluent.icon` with `IconProps`/`IconOption` (`Size` 16/20/24 ramp or
  `IconSize`, semantic `IconRole` colors or explicit `IconColor`, `Disabled`,
  `IconRegular`/`IconFilled` variants with deterministic fallback symbols,
  `IconMirror` RTL reflection, decorative-hidden vs semantic
  `IconLabel`/`IconDescription` accessibility, custom Design `IconSet`
  glyph/symbol/filled overrides, and `DebugName`). Added `Metrics.Icon` and
  filled glyph/symbol maps in `IconSet`; updated registry/debug-name coverage,
  tests and docs.
- ContentDialog native close paths (issue #59): enabled native Modal
  Escape/backdrop dismissal and routed `OnConfirm`/`OnCancel` through the
  native Modal Confirmed/Canceled activation events so footer buttons, Escape,
  backdrop clicks, Enter, accessibility activation and programmatic
  `Confirm()`/`Cancel()` invoke each callback exactly once per close cycle;
  programmatic `SetOpen(false)` closes and hides the scrim without firing
  callbacks. Added headless coverage for every close path and updated docs.
- Focus rings now follow the native focus-visible state (issue #36): mouse
  clicks keep logical focus without painting the WinUI double ring, while
  keyboard/programmatic focus shows it on Buttons, IconButtons, Tabs,
  interactive Cards, Checkbox, Radio, Switch and Slider; text inputs keep the
  Fluent focus underline for pointer focus as designed. Added light/dark
  pixel/behavior coverage for every interactive control and updated the
  fidelity notes.
- View3D type 26 and MediaView type 29 Fluent components (issue #26):
  added `Kit.View3D` / `fluent.view3d` returning a typed `*fluent.View3D`
  wrapper over the public native View3D component and go-wenyi 3D resource
  helpers, with explicit local options (`View3DCamera`, `View3DClearColor`/
  `Background`, `View3DMSAA`, `View3DDepth`, `View3DPicking`,
  `View3DRenderScale`, `View3DContinuous`, shared geometry/`DebugName`),
  callbacks (`OnView3DCameraChanged`, `OnView3DTransformChanged`,
  `OnView3DPicked`), default 320×240 host, wrapper properties/actions/
  queries/subscriptions and instance/resource helpers (`NewMesh`,
  `NewMaterial`, `NewInstance`, `AddMeshInstance`, add/remove/clear/count/
  transform, `PickAt`, `PickInstanceAt`, `QueryCamera`, `ViewBounds`,
  `View3DCaps`, `Repaint`). Added `Kit.MediaView` / `fluent.mediaview`
  returning a typed `*fluent.MediaView` wrapper over public MediaView with
  explicit local options (`MediaSource`, `MediaControlsVisible`,
  `MediaAutoplay`, `MediaLoop`, `MediaVolume`, `MediaMuted`,
  `MediaPlaybackRate`, `MediaAudioOnly`, `MediaBackgroundColor`/`Background`,
  `MediaControlColor`, `MediaTrackColor`, `MediaAccentColor`,
  `MediaControlHeight`, shared geometry/`DebugName`), all seven coarse
  callbacks (`OnMediaStateChanged`, `OnMediaMetadataChanged`,
  `OnMediaPositionChanged`, `OnMediaEnded`, `OnMediaError`,
  `OnMediaBuffering`, `OnMediaBackendUnavailable`), default 320×200 host,
  typed property/action/query/subscription helpers, and graceful missing-core
  `MediaStateError`/structured `StatusUnsupported` diagnostics. No theme,
  package-global state, codec, audio backend or media-core export is added.
  Added deterministic headless tests for options/debug names/registry,
  View3D software render/pick/events/resources, MediaView unavailable fallback
  and test-only fixture-core playback (compiled into a temporary DLL or
  `WENYI_MEDIA_CORE_FIXTURE`, isolated subprocess; no product dependency), plus
  docs updates.
- Button `AlignStart()` now left-aligns plain label-only buttons (issue #21):
  previously only composed icon+label buttons moved while the native label
  slot stayed centered. Plain labels with `AlignStart()` now compose the same
  growing, shrinking leading-justified content row (without an icon), keeping
  the recipe's leading padding, sizes, appearances, hover/pressed/disabled
  colors, focus ring and deterministic `.content`/`.label` debug names. Default
  plain labels and composed icon+label alignment are unchanged.
- FileListView and interactive Card ignore capture-phase duplicate deliveries
  of raw pointer, wheel and key events (issue #17): each physical event is
  handled once on the target/bubble pass, so a single click records one press
  and no longer satisfies double-click activation, wheel deltas scroll once,
  and pointer toggle/context-menu/keyboard/card activation callbacks fire once.
- Selectable Text, ContextMenu and file-list right-click support (wenyi issue
  #29 / go-wenyi issue #38): `TextSelectable(bool)` / `TextProps.Selectable`
  forwards `WY_PROP_SELECTABLE` (focusable read-only drag selection, Ctrl+A/C
  and the framework default Copy/Select All menu; plain Text stays
  non-selectable). `Kit.ContextMenu(parent, opts...)` and the registered
  `fluent.contextmenu` factory return a typed `ContextMenu` wrapper over
  `WY_TYPE_CONTEXT_MENU = 28` with `ContextMenuItems` (disabled/separator
  flags), `ItemHeight`, explicit local `Background`/`Border`/`Radius`/
  `TextColor`, `DebugName`, `OpenAt`, `Close`, `Dismiss`, `AttachTo`,
  `Open`, `ItemCount`, `SelectedIndex`, `SetItems`, `SetItemHeight`,
  `ContextMenuOnItemActivated` and `ContextMenuOnDismissed`. FileListView adds
  `FileListOnContextMenu(func(index int, x, y float32))`, firing once on a
  right-button pointer down on a row in table or tree mode after selecting the
  row, with scene-space pointer coordinates for `ContextMenu.OpenAt`. Added
  headless tests and docs; no theme or global state.
- Terminal component `Kit.Term` / registered scene factory `fluent.term`
  (wenyi Term type 27): explicit local geometry and cell/font options
  (`TermCols`, `TermRows`, `TermCellWidth`, `TermCellHeight`, `TermFont`,
  `TermFontSize`), behavior options (`TermScrollbackLimit`, `TermAutoFit`,
  `TermReflow`, `TermShowScrollbar`, `TermOSC52Clipboard`,
  `TermSelectionMode`), explicit local terminal colors/palette entries
  (`TermBackground`/`Background`, `TermForeground`, cursor, selection, search,
  link, link-hover, link-hover background, scrollbar thumb,
  `TermPaletteColor`), coarse callbacks (`OnTermOutput`,
  `OnTermTitleChanged`, `OnTermBell`, `OnTermClipboard`, `OnTermResize`,
  `OnTermLinkActivated`, `OnTermSearchChanged`), shared layout/`DebugName`
  options, and the native Term query/action surface returned as
  `*wenyi.Element`. No theme or global palette; colors are explicit local
  values. Added headless tests and docs.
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
- Focused TextBox/TextArea now paint the host outline in the focus accent as
  well as the 2px bottom underline, so the underline connects to the left and
  right borders instead of floating with corner gaps; light/dark edge tests
  cover normal, small, large, invalid, read-only, secure and disabled fields.
- Canvas-backed `Kit.FileListView` component (file table + folder tree):
  aligned columns, native shell icons (Windows system folder icon for folders
  and one generic file icon for all non-folders, cached per App as wenyi
  textures via `LoadSystemIcon`/`App.NewTexture`, with neutral vector fallback),
  selected/hover row fills, scrollbar, wheel/keyboard/double-click interaction,
  tree indentation and chevron toggle, bulk `SetItems` in one call for fast
  large-archive loading. Added `FileItemFile`; legacy `FileItemKind` values
  remain for compatibility but no longer select per-kind icons.
- Secure password input: `TextBoxProps.Secure` and `Password()` option map to
  the public `go-wenyi` Input secure flag (`Element.SetSecure`) so password
  prompts mask input natively.
- Fluent `ListView` component (`Kit.ListView` / `fluent.listview`) over the
  public native List: `ListViewMetrics`/`ListViewRecipe` (28/32/36px row
  densities centered on WinUI 3 compact 32px, Body1 `Foreground1` row text,
  `Background1` surface, 240px default viewport height), full-width/`Grow`
  layout, `Width`/`Height`/`Padding`/`Background`/`Border`/`Radius` options,
  `Items`/`SelectItem`/`OnSelect`/`ItemHeight` options, public List element
  mutation/selection methods, host hover/pressed/focus state styles, and
  documented base List limitations (plain fixed-height text rows, no per-row
  selected/hover fill, no public Go data-provider wrapper; the core retains a
  bounded visible-row window and materializes rows after scrolling past the
  first window).
- Runtime-driven `examples/fluent-gallery` with config/i18n integration,
  headless captures, tree dumps and deterministic light/dark/DPI tests.
- Public package, tests and fixtures organized under `pkg/fluent`; imports
  follow the `go-wenyi` public package at `github.com/dingtongbin/go-wenyi/pkg/wenyi`.
- Deterministic diagnostic tree debug names for Fluent component roots and
  kit-composed children (`fluent.<component>`, `fluent.button.label`,
  `fluent.textbox.underline`, `fluent.checkbox.overlay`, `fluent.tabs.tab[0]`,
  `fluent.dialog.scrim`, `fluent.filelist.canvas`, ...) through the shared
  `DebugName(name)` option and additive `Props.DebugName` fields, including
  registry props and `RuntimePropDebugName` for all 23 runtime definitions.
  Composed `Canvas` overlays and the FileListView Canvas sit in named wrapper
  containers because the public `go-wenyi` Canvas type has no debug-name
  setter; geometry, painting and behavior are unchanged. Naming scheme
  documented in `docs/fluent-design.md` §6.
