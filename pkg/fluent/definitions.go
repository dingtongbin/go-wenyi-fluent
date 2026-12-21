// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"fmt"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// componentNames lists the component suffixes registered by the Fluent kit.
func componentNames() []string {
	return []string{
		"text", "button", "textbox", "textarea",
		"checkbox", "radio", "switch", "toggle",
		"slider", "progressbar", "spinner", "badge", "divider",
		"card", "surface", "row", "column", "field",
		"infobar", "tabs", "dialog", "tooltip", "listview", "term", "contextmenu",
		"view3d", "mediaview", "icon", "searchbox", "numberbox", "rating", "tag",
		"avatar", "persona", "presence", "skeleton", "expander", "accordion",
		"pagination", "togglebutton", "menubutton", "splitbutton", "compoundbutton",
		"hyperlinkbutton", "dropdown", "combobox", "calendar", "datepicker", "timepicker",
		"colorpicker", "tagpicker", "peoplepicker", "menu", "menubar", "commandbar",
		"popover", "flyout", "notificationmanager", "toast", "drawer", "overlaydrawer",
		"navigationview", "breadcrumb", "teachingtip", "coachmark", "treeview", "datagrid",
		"scrollarea", "scrollbar",
	}
}

// decodeProps converts registry options (nil, Props value, or *Props) into the
// concrete props struct, rejecting unsupported values with a clear error.
func decodeProps[T any](namespace, component string, options any) (T, error) {
	var zero T
	switch v := options.(type) {
	case nil:
		return zero, nil
	case T:
		return v, nil
	case *T:
		if v == nil {
			return zero, nil
		}
		return *v, nil
	default:
		return zero, fmt.Errorf("%s.%s: unsupported options type %T (expected %T or *%T)",
			namespace, component, options, zero, zero)
	}
}

// definitions returns the component definitions registered by Install. When
// fonts is non-nil the factories are bound to the App's loaded Segoe UI font
// handles and the Kit's palette snapshot at install time.
func (k *Kit) definitions(fonts *runtimeFonts) []wenyi.ComponentDef {
	ns := k.namespace
	name := func(component string) string { return ns + "." + component }
	def := func(component, summary string, factory func(*wenyi.Element, any) (*wenyi.Element, error)) wenyi.ComponentDef {
		return wenyi.ComponentDef{
			Name:    name(component),
			Summary: "Fluent 2 " + summary,
			Factory: factory,
		}
	}
	mk := func(component, summary string, build func(parent *wenyi.Element, options any) (*wenyi.Element, error)) wenyi.ComponentDef {
		return def(component, summary, build)
	}

	return []wenyi.ComponentDef{
		mk("text", "typography role text", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[TextProps](ns, "text", options)
			if err != nil {
				return nil, err
			}
			if props.Role == "" {
				props.Role = Body1
			}
			return k.buildText(parent, props, fonts), nil
		}),
		mk("button", "button", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[ButtonProps](ns, "button", options)
			if err != nil {
				return nil, err
			}
			if props.Appearance == "" {
				props.Appearance = ButtonSecondary
			}
			return k.buildButton(parent, props, fonts), nil
		}),
		mk("textbox", "text input", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[TextBoxProps](ns, "textbox", options)
			if err != nil {
				return nil, err
			}
			return k.buildTextBox(parent, props, fonts), nil
		}),
		mk("textarea", "multiline text input", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[TextAreaProps](ns, "textarea", options)
			if err != nil {
				return nil, err
			}
			return k.buildTextArea(parent, props, fonts), nil
		}),
		mk("checkbox", "checkbox", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[CheckboxProps](ns, "checkbox", options)
			if err != nil {
				return nil, err
			}
			return k.buildCheckbox(parent, props, fonts), nil
		}),
		mk("radio", "radio button", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[RadioProps](ns, "radio", options)
			if err != nil {
				return nil, err
			}
			return k.buildRadio(parent, props, fonts), nil
		}),
		mk("switch", "toggle switch", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[SwitchProps](ns, "switch", options)
			if err != nil {
				return nil, err
			}
			return k.buildSwitch(parent, props, fonts), nil
		}),
		mk("toggle", "toggle switch alias", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[SwitchProps](ns, "toggle", options)
			if err != nil {
				return nil, err
			}
			props.debugComponent = "toggle"
			return k.buildSwitch(parent, props, fonts), nil
		}),
		mk("slider", "slider", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[SliderProps](ns, "slider", options)
			if err != nil {
				return nil, err
			}
			return k.buildSlider(parent, props, fonts), nil
		}),
		mk("progressbar", "progress bar", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[ProgressBarProps](ns, "progressbar", options)
			if err != nil {
				return nil, err
			}
			return k.buildProgressBar(parent, props), nil
		}),
		mk("spinner", "spinner", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[SpinnerProps](ns, "spinner", options)
			if err != nil {
				return nil, err
			}
			return k.buildSpinner(parent, props), nil
		}),
		mk("badge", "badge", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[BadgeProps](ns, "badge", options)
			if err != nil {
				return nil, err
			}
			return k.buildBadge(parent, props, fonts), nil
		}),
		mk("divider", "divider", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[DividerProps](ns, "divider", options)
			if err != nil {
				return nil, err
			}
			return k.buildDivider(parent, props), nil
		}),
		mk("card", "card container", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[CardProps](ns, "card", options)
			if err != nil {
				return nil, err
			}
			if props.Appearance == "" {
				props.Appearance = CardFilled
			}
			if props.Size == "" {
				props.Size = SizeMedium
			}
			return k.buildCard(parent, props), nil
		}),
		mk("surface", "elevated surface", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[SurfaceProps](ns, "surface", options)
			if err != nil {
				return nil, err
			}
			return k.buildSurface(parent, props), nil
		}),
		mk("row", "flex row", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[StackProps](ns, "row", options)
			if err != nil {
				return nil, err
			}
			return k.buildRow(parent, props), nil
		}),
		mk("column", "flex column", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[StackProps](ns, "column", options)
			if err != nil {
				return nil, err
			}
			return k.buildColumn(parent, props), nil
		}),
		mk("field", "labeled field", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[FieldProps](ns, "field", options)
			if err != nil {
				return nil, err
			}
			return k.buildField(parent, props, fonts), nil
		}),
		mk("infobar", "inline status bar", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[InfoBarProps](ns, "infobar", options)
			if err != nil {
				return nil, err
			}
			return k.buildInfoBar(parent, props, fonts), nil
		}),
		mk("tabs", "underline tabs", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[TabsProps](ns, "tabs", options)
			if err != nil {
				return nil, err
			}
			return k.buildTabs(parent, props, fonts), nil
		}),
		mk("dialog", "content dialog", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[DialogProps](ns, "dialog", options)
			if err != nil {
				return nil, err
			}
			return k.buildDialog(parent, props, fonts), nil
		}),
		mk("tooltip", "tooltip", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[TooltipProps](ns, "tooltip", options)
			if err != nil {
				return nil, err
			}
			return k.buildTooltip(parent, props, fonts), nil
		}),
		mk("listview", "virtualized list", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[ListViewProps](ns, "listview", options)
			if err != nil {
				return nil, err
			}
			return k.buildListView(parent, props, fonts), nil
		}),
		mk("term", "terminal", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[TermProps](ns, "term", options)
			if err != nil {
				return nil, err
			}
			return k.buildTerm(parent, props, fonts), nil
		}),
		mk("contextmenu", "context menu", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[ContextMenuProps](ns, "contextmenu", options)
			if err != nil {
				return nil, err
			}
			return k.buildContextMenu(parent, props, fonts).Element(), nil
		}),
		mk("view3d", "3D viewport", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[View3DProps](ns, "view3d", options)
			if err != nil {
				return nil, err
			}
			return k.buildView3D(parent, props).Element(), nil
		}),
		mk("mediaview", "audio/video player view", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[MediaViewProps](ns, "mediaview", options)
			if err != nil {
				return nil, err
			}
			return k.buildMediaView(parent, props).Element(), nil
		}),
		mk("icon", "standalone icon", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[IconProps](ns, "icon", options)
			if err != nil {
				return nil, err
			}
			return k.buildIcon(parent, props, fonts), nil
		}),
		mk("searchbox", "search input", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[SearchBoxProps](ns, "searchbox", options)
			if err != nil {
				return nil, err
			}
			return k.buildSearchBox(parent, props, fonts), nil
		}),
		mk("numberbox", "numeric input", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[NumberBoxProps](ns, "numberbox", options)
			if err != nil {
				return nil, err
			}
			return k.buildNumberBox(parent, props, fonts), nil
		}),
		mk("rating", "star rating control", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[RatingProps](ns, "rating", options)
			if err != nil {
				return nil, err
			}
			return k.buildRating(parent, props, fonts), nil
		}),
		mk("tag", "tag chip", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[TagProps](ns, "tag", options)
			if err != nil {
				return nil, err
			}
			return k.buildTag(parent, props, fonts), nil
		}),
		mk("avatar", "user avatar", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[AvatarProps](ns, "avatar", options)
			if err != nil {
				return nil, err
			}
			return k.buildAvatar(parent, props, fonts), nil
		}),
		mk("presence", "presence badge", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[PresenceProps](ns, "presence", options)
			if err != nil {
				return nil, err
			}
			return k.buildPresence(parent, props), nil
		}),
		mk("persona", "avatar and text row", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[PersonaProps](ns, "persona", options)
			if err != nil {
				return nil, err
			}
			return k.buildPersona(parent, props, fonts), nil
		}),
		mk("skeleton", "loading placeholder", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[SkeletonProps](ns, "skeleton", options)
			if err != nil {
				return nil, err
			}
			return k.buildSkeleton(parent, props), nil
		}),
		mk("expander", "collapsible section", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[ExpanderProps](ns, "expander", options)
			if err != nil {
				return nil, err
			}
			return k.buildExpander(parent, props, fonts), nil
		}),
		mk("accordion", "accordion group", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[AccordionProps](ns, "accordion", options)
			if err != nil {
				return nil, err
			}
			return k.buildAccordion(parent, props, fonts), nil
		}),
		mk("pagination", "page navigation", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[PaginationProps](ns, "pagination", options)
			if err != nil {
				return nil, err
			}
			return k.buildPagination(parent, props, fonts), nil
		}),
		mk("togglebutton", "toggle button", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[ToggleButtonProps](ns, "togglebutton", options)
			if err != nil {
				return nil, err
			}
			return k.buildToggleButton(parent, props, fonts), nil
		}),
		mk("menubutton", "menu button", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[MenuButtonProps](ns, "menubutton", options)
			if err != nil {
				return nil, err
			}
			return k.buildMenuButton(parent, props, fonts), nil
		}),
		mk("splitbutton", "split button", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[SplitButtonProps](ns, "splitbutton", options)
			if err != nil {
				return nil, err
			}
			return k.buildSplitButton(parent, props, fonts), nil
		}),
		mk("compoundbutton", "compound button", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[CompoundButtonProps](ns, "compoundbutton", options)
			if err != nil {
				return nil, err
			}
			return k.buildCompoundButton(parent, props, fonts), nil
		}),
		mk("hyperlinkbutton", "hyperlink button", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[HyperlinkButtonProps](ns, "hyperlinkbutton", options)
			if err != nil {
				return nil, err
			}
			return k.buildHyperlinkButton(parent, props, fonts), nil
		}),
		mk("dropdown", "dropdown select", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[DropdownProps](ns, "dropdown", options)
			if err != nil {
				return nil, err
			}
			return k.buildDropdown(parent, props, fonts), nil
		}),
		mk("combobox", "editable combobox", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[ComboboxProps](ns, "combobox", options)
			if err != nil {
				return nil, err
			}
			return k.buildCombobox(parent, props, fonts), nil
		}),
		mk("calendar", "month calendar", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[CalendarProps](ns, "calendar", options)
			if err != nil {
				return nil, err
			}
			return k.buildCalendar(parent, props, fonts), nil
		}),
		mk("datepicker", "date picker", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[DatePickerProps](ns, "datepicker", options)
			if err != nil {
				return nil, err
			}
			return k.buildDatePicker(parent, props, fonts), nil
		}),
		mk("timepicker", "time picker", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[TimePickerProps](ns, "timepicker", options)
			if err != nil {
				return nil, err
			}
			return k.buildTimePicker(parent, props, fonts), nil
		}),
		mk("colorpicker", "color picker", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[ColorPickerProps](ns, "colorpicker", options)
			if err != nil {
				return nil, err
			}
			return k.buildColorPicker(parent, props, fonts), nil
		}),
		mk("tagpicker", "tag picker", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[TagPickerProps](ns, "tagpicker", options)
			if err != nil {
				return nil, err
			}
			return k.buildPicker(parent, props, fonts, false), nil
		}),
		mk("peoplepicker", "people picker", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[TagPickerProps](ns, "peoplepicker", options)
			if err != nil {
				return nil, err
			}
			return k.buildPicker(parent, props, fonts, true), nil
		}),
		mk("menu", "popup menu", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[MenuProps](ns, "menu", options)
			if err != nil {
				return nil, err
			}
			return k.buildMenu(parent, props, fonts).Element(), nil
		}),
		mk("menubar", "application menu bar", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[MenuBarProps](ns, "menubar", options)
			if err != nil {
				return nil, err
			}
			return k.buildMenuBar(parent, props, fonts), nil
		}),
		mk("commandbar", "command bar toolbar", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[CommandBarProps](ns, "commandbar", options)
			if err != nil {
				return nil, err
			}
			return k.buildCommandBar(parent, props, fonts), nil
		}),
		mk("popover", "anchored popover", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[PopoverProps](ns, "popover", options)
			if err != nil {
				return nil, err
			}
			return k.buildPopover(parent, props, "popover", "Popover").Element(), nil
		}),
		mk("flyout", "anchored flyout", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[PopoverProps](ns, "flyout", options)
			if err != nil {
				return nil, err
			}
			return k.buildPopover(parent, props, "flyout", "Flyout").Element(), nil
		}),
		mk("notificationmanager", "toast notification host", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[NotificationManagerProps](ns, "notificationmanager", options)
			if err != nil {
				return nil, err
			}
			return k.buildNotificationManager(parent, props, "notificationmanager", "Notifications").Element(), nil
		}),
		mk("toast", "toast notification host alias", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[NotificationManagerProps](ns, "toast", options)
			if err != nil {
				return nil, err
			}
			return k.buildNotificationManager(parent, props, "toast", "Notifications").Element(), nil
		}),
		mk("drawer", "side drawer panel", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[DrawerProps](ns, "drawer", options)
			if err != nil {
				return nil, err
			}
			return k.buildDrawer(parent, props, "drawer", "Drawer").Element(), nil
		}),
		mk("overlaydrawer", "overlay side drawer panel", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[DrawerProps](ns, "overlaydrawer", options)
			if err != nil {
				return nil, err
			}
			return k.buildDrawer(parent, props, "overlaydrawer", "Drawer").Element(), nil
		}),
		mk("navigationview", "left navigation pane", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[NavigationViewProps](ns, "navigationview", options)
			if err != nil {
				return nil, err
			}
			return k.buildNavigationView(parent, props, fonts), nil
		}),
		mk("breadcrumb", "breadcrumb navigation trail", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[BreadcrumbProps](ns, "breadcrumb", options)
			if err != nil {
				return nil, err
			}
			return k.buildBreadcrumb(parent, props, fonts), nil
		}),
		mk("teachingtip", "anchored teaching tip", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[TeachingTipProps](ns, "teachingtip", options)
			if err != nil {
				return nil, err
			}
			return k.buildTeachingTip(parent, props, "teachingtip", "Teaching tip").Element(), nil
		}),
		mk("coachmark", "coachmark tutorial tip", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[TeachingTipProps](ns, "coachmark", options)
			if err != nil {
				return nil, err
			}
			return k.buildTeachingTip(parent, props, "coachmark", "Coachmark").Element(), nil
		}),
		mk("treeview", "hierarchical tree view", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[TreeViewProps](ns, "treeview", options)
			if err != nil {
				return nil, err
			}
			return k.buildTreeView(parent, props, fonts), nil
		}),
		mk("datagrid", "read-only data grid table", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[DataGridProps](ns, "datagrid", options)
			if err != nil {
				return nil, err
			}
			return k.buildDataGrid(parent, props, fonts), nil
		}),
		mk("scrollarea", "styled scroll area", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[ScrollAreaProps](ns, "scrollarea", options)
			if err != nil {
				return nil, err
			}
			opts := []ScrollAreaOption{
				ScrollAreaHorizontal(props.Horizontal),
				ScrollAreaHeight(props.Height),
				ScrollAreaWidth(props.Width),
				ScrollAreaGrow(props.Grow),
				ScrollAreaContent(props.Content),
				ScrollAreaTrackColor(props.TrackColor),
				ScrollAreaThumbColor(props.ThumbColor),
				ScrollAreaThumbHoverColor(props.ThumbHoverColor),
				ScrollAreaThumbPressedColor(props.ThumbPressedColor),
				ScrollAreaThickness(props.Thickness),
				DebugName(props.DebugName),
			}
			if props.Radius > 0 || props.radiusSet {
				opts = append(opts, ScrollAreaRadius(props.Radius))
			}
			return k.ScrollArea(parent, opts...), nil
		}),
		mk("scrollbar", "styled standalone scrollbar", func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, err := decodeProps[ScrollBarProps](ns, "scrollbar", options)
			if err != nil {
				return nil, err
			}
			opts := []ScrollBarOption{
				ScrollBarHorizontal(props.Horizontal),
				ScrollBarValue(props.Value),
				ScrollBarMin(props.Min),
				ScrollBarMax(props.Max),
				ScrollBarThickness(props.Thickness),
				ScrollBarGrow(props.Grow),
				ScrollBarTrackColor(props.TrackColor),
				ScrollBarThumbColor(props.ThumbColor),
				ScrollBarThumbHoverColor(props.ThumbHoverColor),
				ScrollBarThumbPressedColor(props.ThumbPressedColor),
				ScrollBarOnValueChange(props.OnValueChange),
				DebugName(props.DebugName),
			}
			if props.Radius > 0 || props.radiusSet {
				opts = append(opts, ScrollBarRadius(props.Radius))
			}
			return k.ScrollBar(parent, opts...), nil
		}),
	}
}
