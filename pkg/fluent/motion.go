// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// Fluent 2 motion duration tokens in milliseconds. They are explicit values on
// each Kit's Design.Motion so every Kit can tune or disable motion without
// ambient state.
const (
	MotionShortMS  uint32 = 150
	MotionMediumMS uint32 = 200
	MotionLongMS   uint32 = 300
)

// MotionSpec is the per-Kit motion token set: short/medium/long durations and
// standard/decelerate/accelerate easing curves. Reduced-motion Designs keep
// the tokens available for inspection but suppress non-essential transitions.
type MotionSpec struct {
	ShortMS    uint32
	MediumMS   uint32
	LongMS     uint32
	Standard   wenyi.Easing
	Decelerate wenyi.Easing
	Accelerate wenyi.Easing
}

// DefaultMotionSpec returns the WinUI 3 / Fluent 2 motion token defaults.
func DefaultMotionSpec() MotionSpec {
	return MotionSpec{
		ShortMS:    MotionShortMS,
		MediumMS:   MotionMediumMS,
		LongMS:     MotionLongMS,
		Standard:   wenyi.EasingEaseInOut,
		Decelerate: wenyi.EasingEaseOut,
		Accelerate: wenyi.EasingEaseIn,
	}
}

// Motion returns the Kit's explicit motion token configuration.
func (k *Kit) Motion() MotionSpec {
	if k == nil {
		return DefaultMotionSpec()
	}
	return k.design.Motion
}

// withMotion attaches style transition metadata using the Kit's motion tokens.
// Reduced-motion Designs intentionally return the style unchanged so final
// states are immediate and deterministic.
func (k *Kit) withMotion(style wenyi.Style, properties wenyi.StyleTransition, durationMS uint32, easing wenyi.Easing) wenyi.Style {
	if k == nil || properties == 0 || durationMS == 0 || k.design.Appearance.ReducedMotion {
		return style
	}
	return style.Transition(properties, durationMS, easing)
}

// withMotionInstant records the transition property mask with a zero duration
// so a state such as Disabled resolves its own immediate transition config
// instead of falling back to the NORMAL style's animated transition.
func (k *Kit) withMotionInstant(style wenyi.Style, properties wenyi.StyleTransition) wenyi.Style {
	if k == nil || properties == 0 {
		return style
	}
	return style.Transition(properties, 0, k.design.Motion.Standard)
}
