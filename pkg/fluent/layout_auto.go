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
