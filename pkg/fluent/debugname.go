// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// debugNameOption implements the shared DebugName option for every Fluent
// component option interface, including FileListView.
type debugNameOption string

func (o debugNameOption) applyButton(p *ButtonProps)                   { p.DebugName = string(o) }
func (o debugNameOption) applyText(p *TextProps)                       { p.DebugName = string(o) }
func (o debugNameOption) applyTextBox(p *TextBoxProps)                 { p.DebugName = string(o) }
func (o debugNameOption) applyTextArea(p *TextAreaProps)               { p.DebugName = string(o) }
func (o debugNameOption) applyCheckbox(p *CheckboxProps)               { p.DebugName = string(o) }
func (o debugNameOption) applyRadio(p *RadioProps)                     { p.DebugName = string(o) }
func (o debugNameOption) applySwitch(p *SwitchProps)                   { p.DebugName = string(o) }
func (o debugNameOption) applySlider(p *SliderProps)                   { p.DebugName = string(o) }
func (o debugNameOption) applyProgressBar(p *ProgressBarProps)         { p.DebugName = string(o) }
func (o debugNameOption) applySpinner(p *SpinnerProps)                 { p.DebugName = string(o) }
func (o debugNameOption) applyBadge(p *BadgeProps)                     { p.DebugName = string(o) }
func (o debugNameOption) applyDivider(p *DividerProps)                 { p.DebugName = string(o) }
func (o debugNameOption) applyCard(p *CardProps)                       { p.DebugName = string(o) }
func (o debugNameOption) applySurface(p *SurfaceProps)                 { p.DebugName = string(o) }
func (o debugNameOption) applyRow(p *StackProps)                       { p.DebugName = string(o) }
func (o debugNameOption) applyColumn(p *StackProps)                    { p.DebugName = string(o) }
func (o debugNameOption) applyField(p *FieldProps)                     { p.DebugName = string(o) }
func (o debugNameOption) applyInfoBar(p *InfoBarProps)                 { p.DebugName = string(o) }
func (o debugNameOption) applyTabs(p *TabsProps)                       { p.DebugName = string(o) }
func (o debugNameOption) applyDialog(p *DialogProps)                   { p.DebugName = string(o) }
func (o debugNameOption) applyTooltip(p *TooltipProps)                 { p.DebugName = string(o) }
func (o debugNameOption) applyListView(p *ListViewProps)               { p.DebugName = string(o) }
func (o debugNameOption) applyFileList(p *fileListOptions)             { p.debugName = string(o) }
func (o debugNameOption) applyTerm(p *TermProps)                       { p.DebugName = string(o) }
func (o debugNameOption) applyContextMenu(p *ContextMenuProps)         { p.DebugName = string(o) }
func (o debugNameOption) applyView3D(p *View3DProps)                   { p.DebugName = string(o) }
func (o debugNameOption) applyMediaView(p *MediaViewProps)             { p.DebugName = string(o) }
func (o debugNameOption) applyIcon(p *IconProps)                       { p.DebugName = string(o) }
func (o debugNameOption) applySearchBox(p *SearchBoxProps)             { p.DebugName = string(o) }
func (o debugNameOption) applyNumberBox(p *NumberBoxProps)             { p.DebugName = string(o) }
func (o debugNameOption) applyRating(p *RatingProps)                   { p.DebugName = string(o) }
func (o debugNameOption) applyTag(p *TagProps)                         { p.DebugName = string(o) }
func (o debugNameOption) applyAvatar(p *AvatarProps)                   { p.DebugName = string(o) }
func (o debugNameOption) applyPresence(p *PresenceProps)               { p.DebugName = string(o) }
func (o debugNameOption) applyPersona(p *PersonaProps)                 { p.DebugName = string(o) }
func (o debugNameOption) applySkeleton(p *SkeletonProps)               { p.DebugName = string(o) }
func (o debugNameOption) applyExpander(p *ExpanderProps)               { p.DebugName = string(o) }
func (o debugNameOption) applyAccordion(p *AccordionProps)             { p.DebugName = string(o) }
func (o debugNameOption) applyPagination(p *PaginationProps)           { p.DebugName = string(o) }
func (o debugNameOption) applyToggleButton(p *ToggleButtonProps)       { p.DebugName = string(o) }
func (o debugNameOption) applyMenuButton(p *MenuButtonProps)           { p.DebugName = string(o) }
func (o debugNameOption) applySplitButton(p *SplitButtonProps)         { p.DebugName = string(o) }
func (o debugNameOption) applyCompoundButton(p *CompoundButtonProps)   { p.DebugName = string(o) }
func (o debugNameOption) applyHyperlinkButton(p *HyperlinkButtonProps) { p.DebugName = string(o) }
func (o debugNameOption) applyDropdown(p *DropdownProps)               { p.DebugName = string(o) }
func (o debugNameOption) applyCombobox(p *ComboboxProps)               { p.DebugName = string(o) }
func (o debugNameOption) applyCalendar(p *CalendarProps)               { p.DebugName = string(o) }
func (o debugNameOption) applyDatePicker(p *DatePickerProps)           { p.DebugName = string(o) }
func (o debugNameOption) applyTimePicker(p *TimePickerProps)           { p.DebugName = string(o) }
func (o debugNameOption) applyColorPicker(p *ColorPickerProps)         { p.DebugName = string(o) }
func (o debugNameOption) applyPicker(p *TagPickerProps)                { p.DebugName = string(o) }
func (o debugNameOption) applyMenu(p *MenuProps)                       { p.DebugName = string(o) }
func (o debugNameOption) applyMenuBar(p *MenuBarProps)                 { p.DebugName = string(o) }
func (o debugNameOption) applyCommandBar(p *CommandBarProps)           { p.DebugName = string(o) }
func (o debugNameOption) applyPopover(p *PopoverProps)                 { p.DebugName = string(o) }
func (o debugNameOption) applyNotificationManager(p *NotificationManagerProps) {
	p.DebugName = string(o)
}
func (o debugNameOption) applyDrawer(p *DrawerProps) { p.DebugName = string(o) }
func (o debugNameOption) applyNavigationView(p *NavigationViewProps) {
	p.DebugName = string(o)
}
func (o debugNameOption) applyTeachingTip(p *TeachingTipProps) { p.DebugName = string(o) }
func (o debugNameOption) applyTreeView(p *TreeViewProps)       { p.DebugName = string(o) }
func (o debugNameOption) applyDataGrid(p *DataGridProps)       { p.DebugName = string(o) }
func (o debugNameOption) applyScrollArea(p *ScrollAreaProps)   { p.DebugName = string(o) }
func (o debugNameOption) applyScrollBar(p *ScrollBarProps)     { p.DebugName = string(o) }

var (
	_ ButtonOption              = debugNameOption("")
	_ TextOption                = debugNameOption("")
	_ TextBoxOption             = debugNameOption("")
	_ TextAreaOption            = debugNameOption("")
	_ CheckboxOption            = debugNameOption("")
	_ RadioOption               = debugNameOption("")
	_ SwitchOption              = debugNameOption("")
	_ SliderOption              = debugNameOption("")
	_ ProgressBarOption         = debugNameOption("")
	_ SpinnerOption             = debugNameOption("")
	_ BadgeOption               = debugNameOption("")
	_ DividerOption             = debugNameOption("")
	_ CardOption                = debugNameOption("")
	_ SurfaceOption             = debugNameOption("")
	_ RowOption                 = debugNameOption("")
	_ ColumnOption              = debugNameOption("")
	_ FieldOption               = debugNameOption("")
	_ ListViewOption            = debugNameOption("")
	_ InfoBarOption             = debugNameOption("")
	_ TabsOption                = debugNameOption("")
	_ DialogOption              = debugNameOption("")
	_ TooltipOption             = debugNameOption("")
	_ FileListOption            = debugNameOption("")
	_ TermOption                = debugNameOption("")
	_ ContextMenuOption         = debugNameOption("")
	_ View3DOption              = debugNameOption("")
	_ MediaViewOption           = debugNameOption("")
	_ IconOption                = debugNameOption("")
	_ SearchBoxOption           = debugNameOption("")
	_ NumberBoxOption           = debugNameOption("")
	_ RatingOption              = debugNameOption("")
	_ TagOption                 = debugNameOption("")
	_ AvatarOption              = debugNameOption("")
	_ PresenceOption            = debugNameOption("")
	_ PersonaOption             = debugNameOption("")
	_ SkeletonOption            = debugNameOption("")
	_ ExpanderOption            = debugNameOption("")
	_ AccordionOption           = debugNameOption("")
	_ PaginationOption          = debugNameOption("")
	_ ToggleButtonOption        = debugNameOption("")
	_ MenuButtonOption          = debugNameOption("")
	_ SplitButtonOption         = debugNameOption("")
	_ CompoundButtonOption      = debugNameOption("")
	_ HyperlinkButtonOption     = debugNameOption("")
	_ DropdownOption            = debugNameOption("")
	_ ComboboxOption            = debugNameOption("")
	_ CalendarOption            = debugNameOption("")
	_ DatePickerOption          = debugNameOption("")
	_ TimePickerOption          = debugNameOption("")
	_ ColorPickerOption         = debugNameOption("")
	_ PickerOption              = debugNameOption("")
	_ MenuOption                = debugNameOption("")
	_ MenuBarOption             = debugNameOption("")
	_ CommandBarOption          = debugNameOption("")
	_ PopoverOption             = debugNameOption("")
	_ NotificationManagerOption = debugNameOption("")
	_ DrawerOption              = debugNameOption("")
	_ NavigationViewOption      = debugNameOption("")
	_ TeachingTipOption         = debugNameOption("")
	_ TreeViewOption            = debugNameOption("")
	_ DataGridOption            = debugNameOption("")
)

// DebugName overrides the deterministic debug name of a Fluent component's
// root element. The root defaults to "<namespace>.<component>" (for example
// "fluent.button") and composed child elements derive their names from that
// root (for example "fluent.button.label"). Passing an explicit name replaces
// the root name and scopes its composed child names (for example
// "settings.save" and "settings.save.label"). An empty name keeps the default.
// Debug names are diagnostic metadata for tree dumps and automation; they do
// not affect layout, painting, events or accessibility.
func DebugName(name string) debugNameOption { return debugNameOption(name) }

// componentDebugName resolves a component root debug name from the explicit
// override or the Kit namespace and component suffix.
func componentDebugName(kit *Kit, component, explicit string) string {
	if explicit != "" {
		return explicit
	}
	namespace := DefaultNamespace
	if kit != nil && kit.namespace != "" {
		namespace = kit.namespace
	}
	return namespace + "." + component
}

// debugChildName derives a stable child debug name from its component root.
func debugChildName(root, child string) string {
	if root == "" {
		return child
	}
	if child == "" {
		return root
	}
	return root + "." + child
}

// setElementDebugName assigns a debug name to a valid element. Debug names are
// diagnostic metadata, so failures are ignored and never change construction.
func setElementDebugName(el *wenyi.Element, name string) {
	if el == nil || !el.Valid() || name == "" {
		return
	}
	_ = el.SetDebugName(name)
}
