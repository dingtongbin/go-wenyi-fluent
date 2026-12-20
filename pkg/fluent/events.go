// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// isCapturePhase reports whether ev is delivered in wenyi's capture phase.
// Raw component events propagate through capture, target and bubble phases;
// a host with hit-testable children receives both capture and bubble for one
// physical event, so raw handlers skip capture and act once on target/bubble.
func isCapturePhase(ev wenyi.Event) bool {
	return ev.Phase == wenyi.EventPhaseCapture
}
