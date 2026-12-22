// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"sync"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

var popupScrollbarSync = struct {
	mu     sync.Mutex
	active map[uint64]int
}{active: map[uint64]int{}}

func beginPopupScrollbarSync(el *wenyi.Element) {
	if el == nil || !el.Valid() {
		return
	}
	popupScrollbarSync.mu.Lock()
	popupScrollbarSync.active[el.Handle()]++
	popupScrollbarSync.mu.Unlock()
}

func endPopupScrollbarSync(el *wenyi.Element) {
	if el == nil || !el.Valid() {
		return
	}
	popupScrollbarSync.mu.Lock()
	if n := popupScrollbarSync.active[el.Handle()]; n <= 1 {
		delete(popupScrollbarSync.active, el.Handle())
	} else {
		popupScrollbarSync.active[el.Handle()] = n - 1
	}
	popupScrollbarSync.mu.Unlock()
}

func popupScrollbarIsSyncing(el *wenyi.Element) bool {
	if el == nil || !el.Valid() {
		return false
	}
	popupScrollbarSync.mu.Lock()
	defer popupScrollbarSync.mu.Unlock()
	return popupScrollbarSync.active[el.Handle()] > 0
}

// popupScrollbar composes a compact Fluent ScrollBar overlay inside a popup
// list viewport. The bar is only created when the list actually overflows.
func (k *Kit) popupScrollbar(parent *wenyi.Element, debugName string, listHeight, top, right, maxOffset, value float32, onChange func(float32)) *wenyi.Element {
	if parent == nil || !parent.Valid() || listHeight <= 0 || maxOffset <= 0 {
		return nil
	}
	thickness := k.scrollbarSpec().thickness
	if thickness > 8 {
		thickness = 8
	}
	if k.Density() == CompactDensity && thickness > 6 {
		thickness = 6
	}
	if thickness < 4 {
		thickness = 4
	}
	var bar *wenyi.Element
	bar = k.ScrollBar(parent,
		ScrollBarThickness(thickness),
		ScrollBarRadius(thickness*0.5),
		ScrollBarMin(0),
		ScrollBarMax(float64(maxOffset)),
		ScrollBarValue(float64(value)),
		ScrollBarOnValueChange(func(v float64) {
			if popupScrollbarIsSyncing(bar) || onChange == nil {
				return
			}
			onChange(float32(v))
		}),
		DebugName(debugName))
	if bar == nil || !bar.Valid() {
		return nil
	}
	_ = bar.SetStyle(wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Absolute().
		Top(top).
		Right(right).
		Width(thickness).
		Height(listHeight).
		ZIndex(2))
	return bar
}

func syncPopupScrollbar(bar *wenyi.Element, value, maxOffset float32) {
	if bar == nil || !bar.Valid() {
		return
	}
	if maxOffset < 0 {
		maxOffset = 0
	}
	if value < 0 {
		value = 0
	}
	if value > maxOffset {
		value = maxOffset
	}
	beginPopupScrollbarSync(bar)
	_ = bar.SetMaximum(float64(maxOffset))
	_ = bar.SetValue(float64(value))
	endPopupScrollbarSync(bar)
}
