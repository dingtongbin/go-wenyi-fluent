// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// autoAvailableWidth resolves the laid-out horizontal space available to an
// auto-width component. A valid parent that has not been laid out yet yields 0
// so the component defers its responsive decision until its OnLayoutChanged
// subscription fires instead of classifying against the whole viewport.
func autoAvailableWidth(root *wenyi.Element) float32 {
	if root == nil || !root.Valid() {
		return 0
	}
	if parent, ok, err := root.Parent(); err == nil && ok && parent != nil && parent.Valid() {
		if rect, err := parent.Layout(); err == nil && rect.W > 0 {
			return rect.W
		}
		return 0
	}
	if rect, err := root.Layout(); err == nil && rect.W > 0 {
		return rect.W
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
