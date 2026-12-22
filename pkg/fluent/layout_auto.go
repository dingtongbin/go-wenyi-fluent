// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// autoAvailableWidth resolves the laid-out horizontal space available to an
// auto-width component from the component's own laid-out width. Before layout
// it returns 0 when a valid parent exists so the component defers its
// responsive decision until OnLayoutChanged fires instead of using the
// parent's border-box width (which overestimates flex shares and padded
// parents). Only parentless roots fall back to the scene/viewport size.
func parentContentWidth(root *wenyi.Element) float32 {
	if root == nil || !root.Valid() {
		return 0
	}
	parent, ok, err := root.Parent()
	if err != nil || !ok || parent == nil || !parent.Valid() {
		return 0
	}
	rect, err := parent.Layout()
	if err != nil || rect.W <= 0 {
		return 0
	}
	padL, padR := float32(0), float32(0)
	if snap, err := parent.ComputedStyle(); err == nil {
		padL, padR = snap.Padding[3], snap.Padding[1]
	}
	w := rect.W - padL - padR
	if w < 0 {
		w = 0
	}
	return w
}

// naturalAvailableWidth resolves the available width for components whose root
// is sized to natural content width (CommandBar/Breadcrumb): use the parent's
// content width after padding while a parent exists, falling back to the
// viewport only for parentless roots.
func naturalAvailableWidth(root *wenyi.Element) float32 {
	if root == nil || !root.Valid() {
		return 0
	}
	if parent, ok, err := root.Parent(); err == nil && ok && parent != nil && parent.Valid() {
		return parentContentWidth(root)
	}
	return autoAvailableWidth(root)
}

func autoAvailableWidth(root *wenyi.Element) float32 {
	if root == nil || !root.Valid() {
		return 0
	}
	rootW := float32(0)
	if rect, err := root.Layout(); err == nil && rect.W > 0 {
		rootW = rect.W
	}
	parentContentW := float32(0)
	if parent, ok, err := root.Parent(); err == nil && ok && parent != nil && parent.Valid() {
		if rect, err := parent.Layout(); err == nil && rect.W > 0 {
			padL, padR := float32(0), float32(0)
			if snap, err := parent.ComputedStyle(); err == nil {
				padL, padR = snap.Padding[3], snap.Padding[1]
			}
			parentContentW = rect.W - padL - padR
			if parentContentW < 0 {
				parentContentW = 0
			}
		}
		if rootW > 0 {
			if parentContentW > 0 && rootW > parentContentW {
				return parentContentW
			}
			return rootW
		}
		return 0
	}
	if rootW > 0 {
		return rootW
	}
	scene := findSceneRoot(root)
	if scene != nil && scene.Valid() {
		if rect, err := scene.Layout(); err == nil && rect.W > 0 {
			return rect.W
		}
		if app := root.App(); app != nil {
			for _, win := range app.Windows() {
				if win == nil {
					continue
				}
				wr := win.Root()
				if wr == nil || !wr.Valid() || wr.Handle() != scene.Handle() {
					continue
				}
				if info, err := win.ScaleInfo(); err == nil && info.LayoutWidth > 0 {
					return float32(info.LayoutWidth)
				}
			}
		}
	}
	return 0
}

// focusedIsExternal reports whether focused belongs to another control outside
// root (ignoring root itself and its ancestors, which may receive fallback
// focus when a virtualized child is blurred).
func focusedIsExternal(focused, root *wenyi.Element) bool {
	if focused == nil || !focused.Valid() || root == nil || !root.Valid() {
		return false
	}
	if popoverSubtreeContains(root, focused.Handle()) {
		return false
	}
	for cur := root; cur != nil && cur.Valid(); {
		if cur.Handle() == focused.Handle() {
			return false
		}
		parent, ok, err := cur.Parent()
		if err != nil || !ok || parent == nil || !parent.Valid() {
			break
		}
		cur = parent
	}
	return true
}

// subscribeLayoutAncestors subscribes cb to OnLayoutChanged on el and every
// ancestor up to the scene root so parent or window resizes trigger reflow.
func subscribeLayoutAncestors(el *wenyi.Element, cb func(wenyi.Rect)) []*wenyi.Subscription {
	var subs []*wenyi.Subscription
	cur := el
	for i := 0; i < 256 && cur != nil && cur.Valid(); i++ {
		if sub, err := cur.OnLayoutChanged(cb); err == nil && sub != nil {
			subs = append(subs, sub)
		}
		parent, ok, err := cur.Parent()
		if err != nil || !ok || parent == nil || !parent.Valid() {
			break
		}
		cur = parent
	}
	return subs
}
