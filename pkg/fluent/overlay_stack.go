// SPDX-License-Identifier: Apache-2.0

package fluent

import (
	"sync"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

type overlaySceneKey struct {
	app    *wenyi.App
	handle uint64
}

func sceneKey(scene *wenyi.Element) overlaySceneKey {
	if scene == nil || !scene.Valid() {
		return overlaySceneKey{}
	}
	return overlaySceneKey{app: scene.App(), handle: scene.Handle()}
}

// overlayRegistration identifies an open overlay layer in one app/scene so
// nested overlays can ignore pointer events targeted at child overlay surfaces
// without cross-app handle collisions.
type overlayRegistration struct {
	scene         overlaySceneKey
	sceneEl       *wenyi.Element
	surfaces      []*wenyi.Element
	seq           uint64
	blocksOutside bool
}

var overlayRegistry = struct {
	mu      sync.Mutex
	nextSeq uint64
	entries []*overlayRegistration
}{}

func registerOverlay(scene *wenyi.Element, surfaces ...*wenyi.Element) *overlayRegistration {
	return registerOverlayLayer(scene, true, surfaces...)
}

// registerOverlayFocusScope registers a layer that participates in nested
// focus-trap exemption ordering but never blocks earlier overlays' outside
// dismissal (used by inline Drawers).
func registerOverlayFocusScope(scene *wenyi.Element, surfaces ...*wenyi.Element) *overlayRegistration {
	return registerOverlayLayer(scene, false, surfaces...)
}

func registerOverlayLayer(scene *wenyi.Element, blocksOutside bool, surfaces ...*wenyi.Element) *overlayRegistration {
	if scene == nil || !scene.Valid() {
		return nil
	}
	reg := &overlayRegistration{scene: sceneKey(scene), sceneEl: scene, blocksOutside: blocksOutside}
	for _, s := range surfaces {
		if s != nil && s.Valid() {
			reg.surfaces = append(reg.surfaces, s)
		}
	}
	overlayRegistry.mu.Lock()
	pruneStaleOverlaysLocked()
	overlayRegistry.nextSeq++
	reg.seq = overlayRegistry.nextSeq
	overlayRegistry.entries = append(overlayRegistry.entries, reg)
	overlayRegistry.mu.Unlock()
	return reg
}

func pruneStaleOverlaysLocked() {
	kept := overlayRegistry.entries[:0]
	for _, e := range overlayRegistry.entries {
		if e == nil {
			continue
		}
		if e.sceneEl == nil || !e.sceneEl.Valid() {
			continue
		}
		kept = append(kept, e)
	}
	overlayRegistry.entries = kept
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
	if scene == nil || !scene.Valid() || self == nil {
		return false
	}
	key := sceneKey(scene)
	overlayRegistry.mu.Lock()
	defer overlayRegistry.mu.Unlock()
	pruneStaleOverlaysLocked()
	for _, e := range overlayRegistry.entries {
		if e != self && e.blocksOutside && e.scene == key && e.seq > self.seq {
			return true
		}
	}
	return false
}

// targetInNewerOverlay reports whether target belongs to an overlay registered
// after self in the same app/scene (a child overlay opened from self).
func targetInNewerOverlay(scene *wenyi.Element, self *overlayRegistration, target uint64) bool {
	if scene == nil || !scene.Valid() || self == nil || target == 0 {
		return false
	}
	key := sceneKey(scene)
	overlayRegistry.mu.Lock()
	pruneStaleOverlaysLocked()
	entries := append([]*overlayRegistration(nil), overlayRegistry.entries...)
	overlayRegistry.mu.Unlock()
	for _, e := range entries {
		if e == self || e.scene != key || e.seq <= self.seq {
			continue
		}
		if self.blocksOutside && !e.blocksOutside {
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

// focusTrapEntry records an element this trap disabled. Original focusability
// is shared per scene/element across nested traps so close order never loses
// the pre-trap value.
type focusTrapEntry struct {
	el     *wenyi.Element
	handle uint64
}

type focusTrapStateKey struct {
	scene  overlaySceneKey
	handle uint64
}

type focusTrapState struct {
	orig  bool
	count int
}

var focusTrapRegistry = struct {
	mu     sync.Mutex
	states map[focusTrapStateKey]*focusTrapState
}{states: map[focusTrapStateKey]*focusTrapState{}}

type focusTrap struct {
	entries    []focusTrapEntry
	index      map[uint64]int
	trapping   bool
	sceneKey   overlaySceneKey
	focusSubs  map[uint64]*wenyi.Subscription
	layoutSubs map[uint64]*wenyi.Subscription
}

func (t *focusTrap) trap(scene, skip *wenyi.Element, self *overlayRegistration) {
	if scene == nil || !scene.Valid() || t.trapping {
		return
	}
	t.trapping = true
	defer func() { t.trapping = false }()
	key := sceneKey(scene)
	t.sceneKey = key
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
		handle := el.Handle()
		if _, ok := t.index[handle]; ok {
			if el.Focusable() {
				_ = el.SetFocusable(false)
			}
		} else {
			stateKey := focusTrapStateKey{scene: key, handle: handle}
			focusTrapRegistry.mu.Lock()
			st := focusTrapRegistry.states[stateKey]
			if st == nil {
				st = &focusTrapState{orig: el.Focusable()}
				focusTrapRegistry.states[stateKey] = st
			}
			st.count++
			focusTrapRegistry.mu.Unlock()
			t.index[handle] = len(t.entries)
			t.entries = append(t.entries, focusTrapEntry{el: el, handle: handle})
			if el.Focusable() {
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

func (t *focusTrap) subscribe(scene *wenyi.Element, cb func(wenyi.Event), layoutCb func()) {
	if scene == nil || !scene.Valid() || cb == nil {
		return
	}
	if t.focusSubs == nil {
		t.focusSubs = make(map[uint64]*wenyi.Subscription)
	}
	if t.layoutSubs == nil {
		t.layoutSubs = make(map[uint64]*wenyi.Subscription)
	}
	var walk func(*wenyi.Element)
	walk = func(el *wenyi.Element) {
		if el == nil || !el.Valid() {
			return
		}
		handle := el.Handle()
		if _, ok := t.focusSubs[handle]; !ok {
			if sub, err := el.Subscribe(wenyi.EventClassMask(wenyi.EventClassFocus), wenyi.EventFocusChanged, cb); err == nil && sub != nil {
				t.focusSubs[handle] = sub
			}
		}
		if _, ok := t.layoutSubs[handle]; !ok && layoutCb != nil {
			if sub, err := el.OnLayoutChanged(func(wenyi.Rect) {
				layoutCb()
			}); err == nil && sub != nil {
				t.layoutSubs[handle] = sub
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

func (t *focusTrap) clearFocusSubs() {
	for _, sub := range t.focusSubs {
		if sub != nil {
			_ = sub.Close()
		}
	}
	t.focusSubs = nil
	for _, sub := range t.layoutSubs {
		if sub != nil {
			_ = sub.Close()
		}
	}
	t.layoutSubs = nil
}

func (t *focusTrap) restore() {
	for i := len(t.entries) - 1; i >= 0; i-- {
		entry := t.entries[i]
		stateKey := focusTrapStateKey{scene: t.sceneKey, handle: entry.handle}
		focusTrapRegistry.mu.Lock()
		st := focusTrapRegistry.states[stateKey]
		if st == nil {
			focusTrapRegistry.mu.Unlock()
			continue
		}
		st.count--
		remaining := st.count
		orig := st.orig
		if remaining <= 0 {
			delete(focusTrapRegistry.states, stateKey)
		}
		focusTrapRegistry.mu.Unlock()
		if entry.el != nil && entry.el.Valid() {
			if remaining <= 0 {
				_ = entry.el.SetFocusable(orig)
			} else {
				_ = entry.el.SetFocusable(false)
			}
		}
	}
	t.clearFocusSubs()
	t.entries = nil
	t.index = nil
}

type sceneFocusWatch struct {
	scene      *wenyi.Element
	cb         func(wenyi.Event)
	focusSubs  map[uint64]*wenyi.Subscription
	layoutSubs map[uint64]*wenyi.Subscription
	closed     bool
	rescanning bool
}

func subscribeSceneFocus(scene *wenyi.Element, cb func(wenyi.Event)) *sceneFocusWatch {
	if scene == nil || !scene.Valid() || cb == nil {
		return nil
	}
	w := &sceneFocusWatch{
		scene:      scene,
		cb:         cb,
		focusSubs:  make(map[uint64]*wenyi.Subscription),
		layoutSubs: make(map[uint64]*wenyi.Subscription),
	}
	w.rescan()
	return w
}

func (w *sceneFocusWatch) rescan() {
	if w == nil || w.closed || w.rescanning || w.scene == nil || !w.scene.Valid() {
		return
	}
	w.rescanning = true
	defer func() { w.rescanning = false }()
	var walk func(*wenyi.Element)
	walk = func(el *wenyi.Element) {
		if el == nil || !el.Valid() {
			return
		}
		handle := el.Handle()
		if _, ok := w.focusSubs[handle]; !ok {
			if sub, err := el.Subscribe(wenyi.EventClassMask(wenyi.EventClassFocus), wenyi.EventFocusChanged, w.cb); err == nil && sub != nil {
				w.focusSubs[handle] = sub
			}
		}
		if _, ok := w.layoutSubs[handle]; !ok {
			if sub, err := el.OnLayoutChanged(func(wenyi.Rect) {
				if !w.closed {
					w.rescan()
				}
			}); err == nil && sub != nil {
				w.layoutSubs[handle] = sub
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
	walk(w.scene)
}

func (w *sceneFocusWatch) Close() {
	if w == nil || w.closed {
		return
	}
	w.closed = true
	for _, sub := range w.focusSubs {
		if sub != nil {
			_ = sub.Close()
		}
	}
	for _, sub := range w.layoutSubs {
		if sub != nil {
			_ = sub.Close()
		}
	}
	w.focusSubs = nil
	w.layoutSubs = nil
}

// elementAtPoint finds the deepest visible, non-skipped element whose layout
// contains the point. Used to resolve the real outside target beneath a scrim.
func elementAtPoint(root *wenyi.Element, x, y float32, skip ...*wenyi.Element) *wenyi.Element {
	if root == nil || !root.Valid() || !popoverElementVisible(root) {
		return nil
	}
	for _, s := range skip {
		if s != nil && s.Valid() && s.Handle() == root.Handle() {
			return nil
		}
	}
	rect, err := root.Layout()
	if err != nil || !pointInRect(x, y, rect) {
		return nil
	}
	children, err := root.Children()
	if err == nil {
		for i := len(children) - 1; i >= 0; i-- {
			if found := elementAtPoint(children[i], x, y, skip...); found != nil {
				return found
			}
		}
	}
	return root
}

// focusableOutsideTarget resolves the clicked outside target or its nearest
// focusable ancestor. Non-focusable text/background nodes are never focused.
func focusableOutsideTarget(el *wenyi.Element) *wenyi.Element {
	for cur := el; cur != nil && cur.Valid(); {
		if cur.Focusable() {
			return cur
		}
		parent, ok, err := cur.Parent()
		if err != nil || !ok || parent == nil || !parent.Valid() {
			break
		}
		cur = parent
	}
	return nil
}
