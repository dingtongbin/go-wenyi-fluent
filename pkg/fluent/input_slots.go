// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// inputSlotConfig describes the optional leading/trailing slots of a TextBox
// or TextArea. All geometry is resolved from the Kit's explicit Design; no
// ambient direction or theme state is consulted.
type inputSlotConfig struct {
	leadingIcon         string
	trailingIcon        string
	clearButton         bool
	clearLabel          string
	trailingActionIcon  string
	trailingActionLabel string
	onTrailingAction    func(*wenyi.Element)
	onClear             func()
	rtl                 bool
	disabled            bool
	readOnly            bool
	invalid             bool
	debugRoot           string
	size                Size
	height              float32
	paddingTop          float32
	paddingLeft         float32
	paddingRight        float32
	borderWidth         float32
	role                TextRole
	textArea            bool
}

type inputSlotGeometry struct {
	padLeft             float32
	padRight            float32
	iconSize            float32
	actionSize          float32
	leadingReserve      float32
	actionCount         int
	trailingIconReserve float32
	invalidLeft         float32
	invalidRight        float32
	invalidOnLeft       bool
}

// computeInputSlotGeometry reserves horizontal padding for leading/trailing
// icons and action buttons and resolves the invalid-indicator offsets. It is
// pure geometry so the native input can be constructed with the final padding
// before the slot children are attached.
func computeInputSlotGeometry(k *Kit, cfg inputSlotConfig) inputSlotGeometry {
	inputRecipe := k.design.InputRecipe(cfg.size)
	iconSize := inputRecipe.IconSize
	if iconSize <= 0 {
		iconSize = k.design.Metrics.Icon.For(normalizeSize(cfg.size))
	}
	actionSize := inputRecipe.Height - 2*inputRecipe.BorderWidth
	if actionSize < 20 {
		actionSize = 20
	}
	baseLeft := cfg.paddingLeft
	baseRight := cfg.paddingRight
	if cfg.invalid {
		baseRight += 20
	}
	leadingReserve := float32(0)
	if cfg.leadingIcon != "" {
		leadingReserve = iconSize + 6
	}
	actionCount := 0
	if cfg.clearButton {
		actionCount++
	}
	if cfg.trailingActionIcon != "" {
		actionCount++
	}
	actionReserve := float32(actionCount) * (actionSize + 4)
	trailingIconReserve := float32(0)
	if cfg.trailingIcon != "" {
		trailingIconReserve = iconSize + 6
	}
	padLeft := baseLeft
	padRight := baseRight
	if cfg.rtl {
		padLeft += actionReserve + trailingIconReserve
		padRight += leadingReserve
	} else {
		padLeft += leadingReserve
		padRight += actionReserve + trailingIconReserve
	}
	g := inputSlotGeometry{
		padLeft: padLeft, padRight: padRight,
		iconSize: iconSize, actionSize: actionSize,
		leadingReserve: leadingReserve, actionCount: actionCount,
		trailingIconReserve: trailingIconReserve,
	}
	// Distance from the inner padding-box edge (end side) to the invalid
	// indicator's end edge, then converted to an absolute Left/Right offset.
	outerDist := float32(0)
	hasOuter := false
	if actionCount > 0 {
		last := actionCount - 1
		outerDist = 2 + float32(last)*(actionSize+4) + actionSize
		hasOuter = true
	}
	if cfg.trailingIcon != "" {
		if hasOuter {
			outerDist += 6
		} else {
			outerDist = 8
		}
		outerDist += iconSize
		hasOuter = true
	}
	if cfg.invalid {
		invalidDist := float32(8)
		if hasOuter {
			invalidDist = outerDist + 4
		}
		if cfg.rtl {
			g.invalidOnLeft = true
			g.invalidLeft = invalidDist - padLeft
		} else {
			g.invalidRight = invalidDist - padRight
		}
	}
	return g
}

// attachInputSlots creates the leading/trailing icon and action children on
// the native input and returns a syncClear callback that updates conditional
// clear-button visibility.
func attachInputSlots(k *Kit, el *wenyi.Element, cfg inputSlotConfig, g inputSlotGeometry, fonts *runtimeFonts) func() {
	p := k.design.Palette
	iconSize := g.iconSize
	actionSize := g.actionSize
	padLeft, padRight := g.padLeft, g.padRight
	actionCount := g.actionCount
	slotTop := func(sz float32) float32 {
		if cfg.textArea {
			top := (Typography(cfg.role).LineHeight - sz) / 2
			if top < 0 {
				top = 0
			}
			return top
		}
		return (cfg.height-sz)/2 - cfg.borderWidth - cfg.paddingTop
	}
	iconColor := p.Foreground3
	if cfg.disabled {
		iconColor = p.ForegroundDisabled
	}
	if cfg.leadingIcon != "" {
		style := wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Absolute().Top(slotTop(iconSize)).
			Width(iconSize).Height(iconSize).
			ZIndex(1)
		if cfg.rtl {
			style = style.Right(-g.leadingReserve)
		} else {
			style = style.Left(-g.leadingReserve)
		}
		k.newIconElement(el, cfg.leadingIcon, IconVariantRegular, iconSize, iconSize, iconColor, style, fonts,
			debugChildName(cfg.debugRoot, "leading-icon"))
	}
	if cfg.trailingIcon != "" {
		style := wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Absolute().Top(slotTop(iconSize)).
			Width(iconSize).Height(iconSize).
			ZIndex(1)
		dist := float32(8)
		if actionCount > 0 {
			last := actionCount - 1
			lastActionOuter := 2 + float32(last)*(actionSize+4) + actionSize
			dist = lastActionOuter + 6 + iconSize
		} else {
			dist += iconSize
		}
		if cfg.rtl {
			style = style.Left(dist - padLeft)
		} else {
			style = style.Right(dist - padRight)
		}
		k.newIconElement(el, cfg.trailingIcon, IconVariantRegular, iconSize, iconSize, iconColor, style, fonts,
			debugChildName(cfg.debugRoot, "trailing-icon"))
	}

	var clearSlot, clearButton *wenyi.Element
	syncClear := func() {}
	type actionHit struct {
		slot *wenyi.Element
		kind string
		fn   func()
	}
	var hits []actionHit
	makeActionSlot := func(icon, label, debug string, index int, onClick func()) (*wenyi.Element, *wenyi.Element) {
		slotStyle := wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Absolute().Top(slotTop(actionSize)).
			Width(actionSize).Height(actionSize).
			ZIndex(2)
		dist := 2 + float32(index)*(actionSize+4)
		if cfg.rtl {
			slotStyle = slotStyle.Left(dist - padLeft)
		} else {
			slotStyle = slotStyle.Right(dist - padRight)
		}
		slot := wenyi.NewContainer(el, slotStyle)
		setElementDebugName(slot, debugChildName(cfg.debugRoot, debug+".slot"))
		buttonSize := SizeSmall
		if actionSize >= 28 {
			buttonSize = SizeMedium
		}
		buttonOpts := []ButtonOption{
			ButtonSubtle,
			buttonSize,
			Width(actionSize),
			Height(actionSize),
			DebugName(debugChildName(cfg.debugRoot, debug)),
			OnClick(func(*wenyi.Element) { onClick() }),
		}
		if cfg.disabled {
			buttonOpts = append(buttonOpts, Disabled())
		}
		button := k.IconButton(slot, icon, buttonOpts...)
		_ = button.SetA11y(wenyi.A11yRoleButton, label, "")
		if cfg.disabled {
			if info, err := button.A11y(); err == nil {
				_ = button.SetMany(map[wenyi.Property]wenyi.Value{
					wenyi.PropA11yFlags: wenyi.UintValue(uint64(info.Flags | wenyi.A11yFlagDisabled)),
				})
			}
		}
		hits = append(hits, actionHit{slot: slot, kind: debug, fn: onClick})
		return slot, button
	}
	// Action order from the end side: clear button first (rightmost in LTR),
	// then the custom trailing action.
	actionIndex := 0
	if cfg.clearButton {
		label := cfg.clearLabel
		if label == "" {
			label = "Clear text"
		}
		slot, button := makeActionSlot(IconDismiss, label, "clear", actionIndex, func() {
			_ = el.SetText("")
			if cfg.onClear != nil {
				cfg.onClear()
			}
			if clearSlot != nil && clearSlot.Valid() {
				_ = clearSlot.SetVisible(false)
			}
			if clearButton != nil && clearButton.Valid() {
				_ = clearButton.SetVisible(false)
			}
			_ = el.Focus()
		})
		actionIndex++
		clearSlot, clearButton = slot, button
		syncClear = func() {
			visible := !cfg.disabled && !cfg.readOnly && el.Text() != ""
			if clearSlot != nil && clearSlot.Valid() {
				_ = clearSlot.SetVisible(visible)
			}
			if clearButton != nil && clearButton.Valid() {
				_ = clearButton.SetVisible(visible)
			}
		}
		syncClear()
	}
	if cfg.trailingActionIcon != "" {
		label := cfg.trailingActionLabel
		if label == "" {
			label = cfg.trailingActionIcon
		}
		makeActionSlot(cfg.trailingActionIcon, label, "trailing-action", actionIndex, func() {
			if cfg.onTrailingAction != nil {
				cfg.onTrailingAction(el)
			}
		})
		actionIndex++
	}
	if len(hits) > 0 {
		// Native Input intercepts hit testing for child nodes, so pointer
		// activation of the visible action slots is resolved from the raw
		// pointer event coordinates against each slot's committed layout.
		_, _ = el.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), wenyi.EventPointerDown, func(ev wenyi.Event) {
			if isCapturePhase(ev) {
				return
			}
			if ev.Button == wenyi.PointerButtonRight || ev.Button == wenyi.PointerButtonMiddle {
				return
			}
			for _, hit := range hits {
				if hit.slot == nil || !hit.slot.Valid() {
					continue
				}
				if hit.kind == "clear" {
					if cfg.disabled || cfg.readOnly || el.Text() == "" {
						continue
					}
				} else if cfg.disabled {
					continue
				}
				r, err := hit.slot.Layout()
				if err != nil {
					continue
				}
				if ev.PointerX >= r.X && ev.PointerX <= r.X+r.W && ev.PointerY >= r.Y && ev.PointerY <= r.Y+r.H {
					hit.fn()
					return
				}
			}
		})
	}
	return syncClear
}
