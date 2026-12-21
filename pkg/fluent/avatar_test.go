// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestAvatarInitialsSizesColorsImageAndPresence(t *testing.T) {
	app := newTestApp(t, 680, 520)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 680, 520)
	root := resetRoot(t, win, p.Background2)
	row := kit.Row(root, fluent.Padding(16), fluent.Gap(12), fluent.AlignItems(wenyi.AlignCenter))

	ada := kit.Avatar(row, "Ada Lovelace", fluent.DebugName("avatar.ada"))
	single := kit.Avatar(row, "Ada", fluent.DebugName("avatar.single"))
	long := kit.Avatar(row, "Ada Augusta King Lovelace", fluent.DebugName("avatar.long"))
	small := kit.Avatar(row, "Small", fluent.SizeSmall, fluent.DebugName("avatar.small"))
	medium := kit.Avatar(row, "Medium", fluent.SizeMedium, fluent.DebugName("avatar.medium"))
	large := kit.Avatar(row, "Large", fluent.SizeLarge, fluent.DebugName("avatar.large"))
	explicit := kit.Avatar(row, "Explicit", fluent.AvatarSize(48), fluent.AvatarSquare, fluent.AvatarColor(wenyi.RGB(10, 20, 30)), fluent.DebugName("avatar.explicit"))
	// Same name produces the same deterministic fallback color.
	adaTwin := kit.Avatar(row, "Ada Lovelace", fluent.DebugName("avatar.twin"))
	commit(t, win)
	if err := row.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}

	for _, tc := range []struct {
		name     string
		el       *wenyi.Element
		size     float32
		initials string
	}{
		{"ada", ada, 32, "AL"},
		{"single", single, 32, "A"},
		{"long", long, 32, "AL"},
		{"small", small, 24, "S"},
		{"medium", medium, 32, "M"},
		{"large", large, 40, "L"},
		{"explicit", explicit, 48, "E"},
	} {
		if r := layoutOf(t, tc.el); r.W != tc.size || r.H != tc.size {
			t.Errorf("%s avatar layout = %+v, want %vx%v", tc.name, r, tc.size, tc.size)
		}
		tree := readTree(t, win)
		initials := tree.findNodes(func(n map[string]any) bool {
			dn, _ := n["debug_name"].(string)
			return dn == "avatar."+tc.name+".initials"
		})
		if len(initials) != 1 || initials[0]["text"] != tc.initials {
			t.Errorf("%s initials = %+v, want %q", tc.name, initials, tc.initials)
		}
	}
	ai, err := ada.A11y()
	if err != nil || ai.Role != wenyi.A11yRoleImage || ai.Name != "Ada Lovelace" {
		t.Errorf("avatar a11y = %+v err=%v, want Image/Ada Lovelace", ai, err)
	}
	// Deterministic color and explicit color.
	img := capture(t, win)
	ar := layoutOf(t, ada)
	twin := layoutOf(t, adaTwin)
	// Sample the top-left interior away from initials text.
	if a, b := img.at(int(ar.X+3), int(ar.Y+3)), img.at(int(twin.X+3), int(twin.Y+3)); !colorNear(a, b, 2) {
		t.Errorf("same-name avatars differ in color: %+v vs %+v", a, b)
	}
	er := layoutOf(t, explicit)
	if got := img.at(int(er.X+3), int(er.Y+3)); !colorNear(got, wenyi.RGB(10, 20, 30), 4) {
		t.Errorf("explicit avatar color = %+v, want 10,20,30", got)
	}

	// Missing/nil image falls back to initials; a valid texture renders as an
	// Image node and paints the texture pixels.
	fallback := kit.Avatar(row, "Nil Image", fluent.AvatarImage(nil), fluent.DebugName("avatar.nil"))
	tex, err := app.NewTexture(wenyi.TextureDesc{Width: 2, Height: 2, Pixels: []byte{255, 0, 0, 255, 255, 0, 0, 255, 255, 0, 0, 255, 255, 0, 0, 255}})
	if err != nil {
		t.Fatalf("NewTexture: %v", err)
	}
	withImage := kit.Avatar(row, "Photo", fluent.AvatarImage(tex), fluent.DebugName("avatar.photo"))
	commit(t, win)
	if n := elementByDebugName(t, win, "avatar.nil.initials"); n == nil {
		t.Errorf("nil image avatar missing initials fallback")
	}
	img = capture(t, win)
	pr := layoutOf(t, withImage)
	if got := img.at(int(pr.X+pr.W/2), int(pr.Y+pr.H/2)); !colorNear(got, wenyi.RGB(255, 0, 0), 8) {
		t.Errorf("image avatar pixel = %+v, want red texture", got)
	}
	_ = fallback
	_ = tex

	// Presence badges: state colors, ring, sizes and accessible labels.
	states := []struct {
		state fluent.PresenceState
		want  wenyi.Color
		label string
	}{
		{fluent.PresenceAvailable, p.StatusSuccessBackground3, "Available"},
		{fluent.PresenceAway, p.StatusWarningBackground3, "Away"},
		{fluent.PresenceBusy, p.StatusDangerBackground3, "Busy"},
		{fluent.PresenceOffline, p.StrokeAccessible, "Offline"},
	}
	presenceEls := make([]*wenyi.Element, len(states))
	for i, s := range states {
		presenceEls[i] = kit.PresenceBadge(row, s.state, fluent.DebugName("presence."+string(s.state)))
	}
	ring := wenyi.RGB(240, 240, 240)
	customPresence := kit.PresenceBadge(row, fluent.PresenceBusy, fluent.PresenceSize(20), fluent.PresenceRingColor(ring), fluent.PresenceLabel("In a meeting"), fluent.DebugName("presence.custom"))
	commit(t, win)
	img = capture(t, win)
	for i, s := range states {
		r := layoutOf(t, presenceEls[i])
		if r.W != 12 || r.H != 12 {
			t.Errorf("%s presence size = %+v, want 12x12", s.state, r)
		}
		if got := img.at(int(r.X+r.W/2), int(r.Y+r.H/2)); !colorNear(got, s.want, 6) {
			t.Errorf("%s presence color = %+v, want %+v", s.state, got, s.want)
		}
		ai, err := presenceEls[i].A11y()
		if err != nil || ai.Role != wenyi.A11yRoleImage || ai.Name != s.label {
			t.Errorf("%s presence a11y = %+v err=%v, want Image/%s", s.state, ai, err, s.label)
		}
	}
	if r := layoutOf(t, customPresence); r.W != 20 || r.H != 20 {
		t.Errorf("custom presence size = %+v, want 20x20", r)
	}
	if ai, err := customPresence.A11y(); err != nil || ai.Name != "In a meeting" {
		t.Errorf("custom presence a11y = %+v err=%v", ai, err)
	}
}

func TestPersonaTextPresenceCompactDisabledRTLAndRegistry(t *testing.T) {
	app := newTestApp(t, 760, 560)
	kit := fluent.New(fluent.WithDensity(fluent.CompactDensity))
	if err := app.Use(kit); err != nil {
		t.Fatal(err)
	}
	p := kit.Palette()
	win := newTestWindow(t, app, 760, 560)
	root := resetRoot(t, win, p.Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(10), fluent.AlignItems(wenyi.AlignStart))

	persona := kit.Persona(col, "Ada Lovelace", "Engineering", fluent.PersonaPresence(fluent.PresenceAvailable),
		fluent.DebugName("persona.ada"))
	compact := kit.Persona(col, "Grace Hopper", "Compilers", fluent.PersonaCompact(),
		fluent.PersonaPresence(fluent.PresenceBusy), fluent.DebugName("persona.compact"))
	disabled := kit.Persona(col, "Disabled User", "Offline", fluent.Disabled(),
		fluent.PersonaPresence(fluent.PresenceOffline), fluent.DebugName("persona.disabled"))
	rtl := kit.Persona(col, "RTL User", "Secondary", fluent.RTL(), fluent.DebugName("persona.rtl"))
	long := kit.Persona(col, "A Very Long Display Name That Should Still Render Cleanly", "A long secondary role description", fluent.DebugName("persona.long"))
	reg, err := app.CreateComponent("fluent.persona", col, fluent.PersonaProps{
		Name: "Registry User", Secondary: "Role", Presence: fluent.PresenceAway, DebugName: "reg.persona",
	})
	if err != nil {
		t.Fatalf("CreateComponent persona: %v", err)
	}
	commit(t, win)
	if err := col.Err(); err != nil {
		t.Fatalf("layout errors: %v", err)
	}
	tree := readTree(t, win)
	for _, marker := range []string{"Ada Lovelace", "Engineering", "Grace Hopper", "Compilers", "Disabled User", "RTL User", "A Very Long Display Name"} {
		if !tree.hasText(marker) {
			t.Errorf("persona tree missing %q", marker)
		}
	}
	requireDebugNames(t, tree, "persona.ada", "persona.ada.avatar", "persona.ada.avatar.initials",
		"persona.ada.presence", "persona.ada.texts", "persona.ada.primary", "persona.ada.secondary",
		"persona.compact.avatar", "persona.disabled.primary", "persona.rtl.avatar-holder", "reg.persona")

	// Compact density + PersonaCompact uses the small avatar (20px) and
	// primary/secondary text; normal compact density medium avatar is 24px.
	if r := layoutOf(t, elementByDebugName(t, win, "persona.compact.avatar-holder")); r.W != 20 || r.H != 20 {
		t.Errorf("persona compact avatar holder = %+v, want 20x20", r)
	}
	if r := layoutOf(t, elementByDebugName(t, win, "persona.ada.avatar-holder")); r.W != 24 || r.H != 24 {
		t.Errorf("compact-density persona avatar holder = %+v, want 24x24", r)
	}
	// Presence badge is inside the avatar holder bottom-right corner.
	holder := layoutOf(t, elementByDebugName(t, win, "persona.ada.avatar-holder"))
	presence := layoutOf(t, elementByDebugName(t, win, "persona.ada.presence"))
	if presence.X < holder.X || presence.X+presence.W > holder.X+holder.W ||
		presence.Y < holder.Y || presence.Y+presence.H > holder.Y+holder.H {
		t.Errorf("persona presence %+v outside avatar holder %+v", presence, holder)
	}
	if presence.X < holder.X+holder.W/2 || presence.Y < holder.Y+holder.H/2 {
		t.Errorf("persona presence %+v not at bottom-right of %+v", presence, holder)
	}
	// Disabled persona uses disabled ink.
	primary := elementByDebugName(t, win, "persona.disabled.primary")
	if got := nodeTextColor(dumpNodeByDebugName(t, tree, "persona.disabled.primary")); !colorNear(got, p.ForegroundDisabled, 2) {
		t.Errorf("disabled persona primary color = %+v, want %+v", got, p.ForegroundDisabled)
	}
	if ai, err := primary.A11y(); err == nil && ai.Name != "" {
		// Text nodes expose their text as a11y name; just ensure element exists.
	}
	// RTL places text before avatar horizontally.
	rtlTexts := layoutOf(t, elementByDebugName(t, win, "persona.rtl.texts"))
	rtlAvatar := layoutOf(t, elementByDebugName(t, win, "persona.rtl.avatar-holder"))
	if rtlTexts.X >= rtlAvatar.X {
		t.Errorf("RTL persona texts X=%v not left of avatar X=%v", rtlTexts.X, rtlAvatar.X)
	}
	// Persona group accessibility.
	pi, err := persona.A11y()
	if err != nil || pi.Role != wenyi.A11yRoleGroup || pi.Name != "Ada Lovelace" || pi.Description != "Engineering" {
		t.Errorf("persona a11y = %+v err=%v, want Group/Ada Lovelace/Engineering", pi, err)
	}
	if reg.DebugName() != "reg.persona" {
		t.Errorf("registry persona debug name = %q", reg.DebugName())
	}
	_ = compact
	_ = disabled
	_ = rtl
	_ = long
}
