// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"sync"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// overlayRegistration identifies an open overlay layer in one scene so nested
// overlays can ignore pointer events targeted at child overlay surfaces.
type overlayRegistration struct {
	scene    uint64
	surfaces []*wenyi.Element
	seq      uint64
}

var overlayRegistry = struct {
	mu      sync.Mutex
	nextSeq uint64
	entries []*overlayRegistration
}{}

func registerOverlay(scene *wenyi.Element, surfaces ...*wenyi.Element) *overlayRegistration {
	if scene == nil || !scene.Valid() {
		return nil
	}
	reg := &overlayRegistration{scene: scene.Handle()}
	for _, s := range surfaces {
		if s != nil && s.Valid() {
			reg.surfaces = append(reg.surfaces, s)
		}
	}
	overlayRegistry.mu.Lock()
	overlayRegistry.nextSeq++
	reg.seq = overlayRegistry.nextSeq
	overlayRegistry.entries = append(overlayRegistry.entries, reg)
	overlayRegistry.mu.Unlock()
	return reg
}

func unregisterOverlay(reg *overlayRegistration) {
	if reg == nil {
		return
	}
	overlayRegistry.mu.Lock()
	for i, e := range overlayRegistry.entries {
		if e == reg {
			overlayRegistry.entries = append(overlayRegistry.entries[:i], overlayRegistry.entries[i+1:]...)
			break
		}
	}
	overlayRegistry.mu.Unlock()
}

func appendOverlaySurface(reg *overlayRegistration, el *wenyi.Element) {
	if reg == nil || el == nil || !el.Valid() {
		return
	}
	overlayRegistry.mu.Lock()
	reg.surfaces = append(reg.surfaces, el)
	overlayRegistry.mu.Unlock()
}

func overlaySurfaceContains(surface *wenyi.Element, target uint64) bool {
	return findElementByHandle(surface, target) != nil
}

func findElementByHandle(root *wenyi.Element, target uint64) *wenyi.Element {
	if target == 0 || root == nil || !root.Valid() {
		return nil
	}
	if root.Handle() == target {
		return root
	}
	children, err := root.Children()
	if err != nil {
		return nil
	}
	for _, child := range children {
		if found := findElementByHandle(child, target); found != nil {
			return found
		}
	}
	return nil
}

func hasNewerOverlay(scene *wenyi.Element, self *overlayRegistration) bool {
	if scene == nil || self == nil {
		return false
	}
	overlayRegistry.mu.Lock()
	defer overlayRegistry.mu.Unlock()
	sceneHandle := scene.Handle()
	for _, e := range overlayRegistry.entries {
		if e != self && e.scene == sceneHandle && e.seq > self.seq {
			return true
		}
	}
	return false
}

// targetInNewerOverlay reports whether target belongs to an overlay registered
// after self in the same scene (a child overlay opened from self).
func targetInNewerOverlay(scene *wenyi.Element, self *overlayRegistration, target uint64) bool {
	if scene == nil || self == nil || target == 0 {
		return false
	}
	overlayRegistry.mu.Lock()
	entries := append([]*overlayRegistration(nil), overlayRegistry.entries...)
	overlayRegistry.mu.Unlock()
	sceneHandle := scene.Handle()
	for _, e := range entries {
		if e == self || e.scene != sceneHandle || e.seq <= self.seq {
			continue
		}
		for _, surface := range e.surfaces {
			if overlaySurfaceContains(surface, target) {
				return true
			}
		}
	}
	return false
}

type focusTrapEntry struct {
	el   *wenyi.Element
	prev bool
}

// focusTrap records the original focusability of every outside element it
// disables, so close restores exact prior states and dynamic focusables added
// while open can be re-trapped without losing original values.
type focusTrap struct {
	entries  []focusTrapEntry
	index    map[uint64]int
	trapping bool
}

func (t *focusTrap) trap(scene, skip *wenyi.Element, self *overlayRegistration) {
	if scene == nil || !scene.Valid() || t.trapping {
		return
	}
	t.trapping = true
	defer func() { t.trapping = false }()
	if t.index == nil {
		t.index = make(map[uint64]int)
	}
	var walk func(*wenyi.Element)
	walk = func(el *wenyi.Element) {
		if el == nil || !el.Valid() {
			return
		}
		if skip != nil && el.Handle() == skip.Handle() {
			return
		}
		if self != nil && targetInNewerOverlay(scene, self, el.Handle()) {
			return
		}
		if !popoverElementVisible(el) {
			return
		}
		if idx, ok := t.index[el.Handle()]; ok {
			entry := &t.entries[idx]
			entry.el = el
			if el.Focusable() {
				_ = el.SetFocusable(false)
			}
		} else {
			prev := el.Focusable()
			t.index[el.Handle()] = len(t.entries)
			t.entries = append(t.entries, focusTrapEntry{el: el, prev: prev})
			if prev {
				_ = el.SetFocusable(false)
			}
		}
		children, err := el.Children()
		if err != nil {
			return
		}
		for _, child := range children {
			walk(child)
		}
	}
	walk(scene)
}

func (t *focusTrap) restore() {
	for i := len(t.entries) - 1; i >= 0; i-- {
		entry := t.entries[i]
		if entry.el != nil && entry.el.Valid() {
			_ = entry.el.SetFocusable(entry.prev)
		}
	}
	t.entries = nil
	t.index = nil
}
