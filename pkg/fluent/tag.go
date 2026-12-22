// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// TagColor selects the palette color family of a Tag/Chip.
type TagColor string

const (
	TagNeutral     TagColor = "neutral"
	TagBrand       TagColor = "brand"
	TagDanger      TagColor = "danger"
	TagSuccess     TagColor = "success"
	TagWarning     TagColor = "warning"
	TagInformative TagColor = "informative"
)

func (c TagColor) applyTag(p *TagProps) { p.Color = c }

// TagProps configures k.Tag and the registered "<namespace>.tag" factory.
type TagProps struct {
	Label       string
	Color       TagColor
	Size        Size
	Icon        string
	Removable   bool
	RemoveLabel string
	Selected    bool
	Toggle      bool
	Disabled    bool
	OnClick     func(*wenyi.Element)
	OnRemove    func(*wenyi.Element)
	OnChange    func(bool)
	DebugName   string
}

// TagOption configures k.Tag.
type TagOption interface{ applyTag(*TagProps) }

func (s Size) applyTag(p *TagProps)             { p.Size = s }
func (o disabledOption) applyTag(p *TagProps)   { p.Disabled = true }
func (o selectedOption) applyTag(p *TagProps)   { p.Selected = bool(o) }
func (o clickOption) applyTag(p *TagProps)      { p.OnClick = o.fn }
func (o changeBoolOption) applyTag(p *TagProps) { p.OnChange = o.fn }
func (o iconOption) applyTag(p *TagProps)       { p.Icon = string(o) }

type tagRemovableOption struct{}

func (o tagRemovableOption) applyTag(p *TagProps) { p.Removable = true }

// TagRemovable adds a trailing accessible remove button.
func TagRemovable() tagRemovableOption { return tagRemovableOption{} }

type tagRemoveLabelOption string

func (o tagRemoveLabelOption) applyTag(p *TagProps) { p.RemoveLabel = string(o) }

// TagRemoveLabel overrides the remove button's accessible name ("Remove
// <label>" by default).
func TagRemoveLabel(label string) tagRemoveLabelOption { return tagRemoveLabelOption(label) }

type tagRemoveOption struct{ fn func(*wenyi.Element) }

func (o tagRemoveOption) applyTag(p *TagProps) { p.OnRemove = o.fn }

// OnTagRemove registers a callback invoked once when the remove button is
// activated by pointer or keyboard.
func OnTagRemove(fn func(*wenyi.Element)) tagRemoveOption { return tagRemoveOption{fn: fn} }

type tagToggleOption struct{}

func (o tagToggleOption) applyTag(p *TagProps) { p.Toggle = true }

// TagToggle makes the Tag an interactive toggle with selected state and
// Enter/Space/pointer activation.
func TagToggle() tagToggleOption { return tagToggleOption{} }

var (
	_ TagOption = TagNeutral
	_ TagOption = SizeMedium
	_ TagOption = Disabled()
	_ TagOption = Selected(false)
	_ TagOption = OnClick(nil)
	_ TagOption = OnChange(nil)
	_ TagOption = Icon("")
	_ TagOption = TagRemovable()
	_ TagOption = TagRemoveLabel("")
	_ TagOption = OnTagRemove(nil)
	_ TagOption = TagToggle()
)

// Tag builds a Fluent Tag/Chip with neutral/brand/colored palette families,
// sizes, optional leading icon, removable close action, selected/toggle mode,
// disabled state, keyboard activation and button/removal accessibility
// semantics.
func (k *Kit) Tag(parent *wenyi.Element, label string, opts ...TagOption) *wenyi.Element {
	props := TagProps{Label: label}
	for _, opt := range opts {
		if opt != nil {
			opt.applyTag(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	return k.buildTag(parent, props, k.fontsFor(parent))
}

func tagColors(p Palette, color TagColor, selected bool) (bg, fg, border wenyi.Color) {
	if color == "" {
		color = TagNeutral
	}
	if selected {
		switch color {
		case TagBrand:
			return p.BrandBackground, p.ForegroundOnBrand, clearStroke
		case TagDanger:
			return p.PaletteRedBackground3, p.ForegroundOnBrand, clearStroke
		case TagSuccess:
			return p.PaletteGreenBackground3, p.ForegroundOnBrand, clearStroke
		case TagWarning:
			return p.PaletteYellowBackground3, p.Foreground1Static, clearStroke
		case TagInformative:
			return p.Foreground1, p.Background1, clearStroke
		default:
			return p.Foreground1, p.Background1, clearStroke
		}
	}
	switch color {
	case TagBrand:
		return p.BrandBackground2, p.BrandForeground2, p.BrandStroke2
	case TagDanger:
		return p.PaletteRedBackground1, p.PaletteRedForeground1, p.PaletteRedBorder1
	case TagSuccess:
		return p.PaletteGreenBackground1, p.PaletteGreenForeground1, p.PaletteGreenBorder1
	case TagWarning:
		return p.PaletteYellowBackground1, p.PaletteYellowForeground1, p.PaletteYellowBorder1
	case TagInformative:
		return p.Background4, p.Foreground3, p.Stroke2
	default:
		return p.Background2, p.Foreground1, p.Stroke2
	}
}

func (k *Kit) buildTag(parent *wenyi.Element, props TagProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "tag", props.DebugName)
	size := normalizeSize(props.Size)
	metrics := k.design.Metrics.Tag
	spec := metrics.For(size)
	interactive := props.Toggle || props.OnClick != nil
	selected := props.Selected
	enabled := !props.Disabled
	hovered, pressed := false, false

	var bg, fg, border wenyi.Color
	refreshColors := func() {
		bg, fg, border = tagColors(p, props.Color, selected)
	}
	refreshColors()
	style := func() wenyi.Style {
		b := bg
		bd := border
		if !enabled {
			b, bd = p.BackgroundDisabled, p.StrokeDisabled
		} else if interactive {
			switch {
			case pressed:
				if selected || props.Color == TagBrand {
					b = p.BrandBackgroundPressed
				} else {
					b = p.Background1Pressed
				}
			case hovered:
				if selected || props.Color == TagBrand {
					b = p.BrandBackgroundHover
				} else {
					b = p.Background1Hover
				}
			}
		}
		s := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			Height(spec.Height).
			PaddingTRBL(0, spec.PaddingH, 0, spec.PaddingH).
			Gap(metrics.IconGap).
			Background(b).
			BorderWidth(metrics.BorderWidth).
			BorderColor(bd).
			Radius(spec.Radius).
			FlexShrink(0)
		if interactive && enabled {
			s = s.Cursor(wenyi.CursorHand)
		}
		return s
	}
	host := wenyi.NewContainer(parent, style())
	setElementDebugName(host, debugRoot)
	if interactive {
		_ = host.SetFocusable(true)
		if props.Disabled {
			_ = host.SetEnabled(false)
		}
		_ = host.SetA11y(wenyi.A11yRoleButton, props.Label, "")
		syncA11y := func() {
			flags := uint32(0)
			if info, err := host.A11y(); err == nil {
				flags = info.Flags &^ (wenyi.A11yFlagChecked | wenyi.A11yFlagDisabled)
			}
			if selected {
				flags |= wenyi.A11yFlagChecked
			}
			if props.Disabled {
				flags |= wenyi.A11yFlagDisabled
			}
			_ = host.SetMany(map[wenyi.Property]wenyi.Value{
				wenyi.PropA11yFlags: wenyi.UintValue(uint64(flags)),
			})
		}
		syncA11y()
		attachWinUIFocusRing(host, p.StrokeFocus2, p.StrokeFocus1, spec.Radius, -(metrics.BorderWidth + spec.PaddingH), -metrics.BorderWidth, debugRoot)
	} else if props.Label != "" {
		_ = host.SetA11y(wenyi.A11yRoleLabel, props.Label, "")
	}

	var iconNode *iconElement
	if props.Icon != "" {
		iconNode = k.newIconElement(host, props.Icon, IconVariantRegular, spec.IconSize, Typography(spec.Role).LineHeight, fg,
			wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0), fonts, debugChildName(debugRoot, "icon"))
	}
	labelEl := wenyi.NewText(host, props.Label,
		wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0),
		roleStyle(spec.Role, fg, fonts))
	setElementDebugName(labelEl, debugChildName(debugRoot, "label"))

	var removeBtn *wenyi.Element
	removeSize := spec.Height - 2*metrics.BorderWidth - 2
	if removeSize < 16 {
		removeSize = 16
	}
	updateColors := func() {
		_, f, _ := tagColors(p, props.Color, selected)
		if !enabled {
			f = p.ForegroundDisabled
		} else if interactive && (hovered || pressed) {
			if selected {
				if props.Color == TagWarning {
					f = p.Foreground1Static
				} else {
					f = p.ForegroundOnBrand
				}
			} else if props.Color == TagBrand {
				f = p.ForegroundOnBrand
			}
		}
		_ = labelEl.SetTextStyle(roleStyle(spec.Role, f, fonts))
		if iconNode != nil {
			iconNode.SetColor(f)
		}
	}
	refresh := func() {
		refreshColors()
		_ = host.SetStyle(style())
		updateColors()
		if interactive {
			flags := uint32(0)
			if info, err := host.A11y(); err == nil {
				flags = info.Flags &^ (wenyi.A11yFlagChecked | wenyi.A11yFlagDisabled)
			}
			if selected {
				flags |= wenyi.A11yFlagChecked
			}
			if props.Disabled {
				flags |= wenyi.A11yFlagDisabled
			}
			_ = host.SetMany(map[wenyi.Property]wenyi.Value{
				wenyi.PropA11yFlags: wenyi.UintValue(uint64(flags)),
			})
		}
	}
	if props.Removable {
		removeLabel := props.RemoveLabel
		if removeLabel == "" {
			if props.Label != "" {
				removeLabel = "Remove " + props.Label
			} else {
				removeLabel = "Remove"
			}
		}
		opts := []ButtonOption{
			ButtonSubtle,
			SizeSmall,
			Width(removeSize),
			Height(removeSize),
			DebugName(debugChildName(debugRoot, "remove")),
			OnClick(func(*wenyi.Element) {
				if props.Disabled {
					return
				}
				if props.OnRemove != nil {
					props.OnRemove(host)
				}
			}),
		}
		if props.Disabled {
			opts = append(opts, Disabled())
		}
		removeBtn = k.IconButton(host, IconDismiss, opts...)
		_ = removeBtn.SetA11y(wenyi.A11yRoleButton, removeLabel, "")
		if props.Disabled {
			if info, err := removeBtn.A11y(); err == nil {
				_ = removeBtn.SetMany(map[wenyi.Property]wenyi.Value{
					wenyi.PropA11yFlags: wenyi.UintValue(uint64(info.Flags | wenyi.A11yFlagDisabled)),
				})
			}
		}
	}

	activate := func() {
		if !enabled {
			return
		}
		if props.Toggle {
			selected = !selected
			refresh()
			if props.OnChange != nil {
				props.OnChange(selected)
			}
		}
		if props.OnClick != nil {
			props.OnClick(host)
		}
	}
	if interactive {
		_, _ = host.OnHoverChange(func(v bool) { hovered = v; refresh() })
		_, _ = host.OnPressedChange(func(v bool) { pressed = v; refresh() })
		_, _ = host.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
			if isCapturePhase(ev) || props.Disabled {
				return
			}
			if ev.Button == wenyi.PointerButtonRight || ev.Button == wenyi.PointerButtonMiddle {
				return
			}
			if removeBtn != nil && removeBtn.Valid() {
				if r, err := removeBtn.Layout(); err == nil &&
					ev.PointerX >= r.X && ev.PointerX <= r.X+r.W &&
					ev.PointerY >= r.Y && ev.PointerY <= r.Y+r.H {
					return
				}
			}
			activate()
		})
		_, _ = host.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
			if isCapturePhase(ev) || props.Disabled {
				return
			}
			if removeBtn != nil && removeBtn.Valid() && popoverSubtreeContains(removeBtn, ev.Target) {
				return
			}
			if ev.Key == 13 || ev.Key == 32 { // Enter or Space
				activate()
			}
		})
	}
	return host
}
