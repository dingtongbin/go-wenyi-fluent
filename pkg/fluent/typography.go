// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// TextRole names one of the official Fluent 2 typography roles from
// @fluentui/tokens typographyStyles (packages/tokens/src/global/typographyStyles.ts).
type TextRole string

// Official Fluent 2 typography roles.
const (
	Body1             TextRole = "body1"
	Body1Strong       TextRole = "body1Strong"
	Body1Stronger     TextRole = "body1Stronger"
	Body2             TextRole = "body2"
	Caption1          TextRole = "caption1"
	Caption1Strong    TextRole = "caption1Strong"
	Caption1Stronger  TextRole = "caption1Stronger"
	Caption2          TextRole = "caption2"
	Caption2Strong    TextRole = "caption2Strong"
	Subtitle1         TextRole = "subtitle1"
	Subtitle2         TextRole = "subtitle2"
	Subtitle2Stronger TextRole = "subtitle2Stronger"
	Title1            TextRole = "title1"
	Title2            TextRole = "title2"
	Title3            TextRole = "title3"
	LargeTitle        TextRole = "largeTitle"
	Display           TextRole = "display"
)

// RoleSpec is the resolved geometry and weight of one typography role.
type RoleSpec struct {
	Role       TextRole
	FontSize   float32
	LineHeight float32
	Weight     int
}

var roleSpecs = map[TextRole]RoleSpec{
	Body1:             {Body1, FontSizeBase300, LineHeightBase300, FontWeightRegular},
	Body1Strong:       {Body1Strong, FontSizeBase300, LineHeightBase300, FontWeightSemibold},
	Body1Stronger:     {Body1Stronger, FontSizeBase300, LineHeightBase300, FontWeightBold},
	Body2:             {Body2, FontSizeBase400, LineHeightBase400, FontWeightRegular},
	Caption1:          {Caption1, FontSizeBase200, LineHeightBase200, FontWeightRegular},
	Caption1Strong:    {Caption1Strong, FontSizeBase200, LineHeightBase200, FontWeightSemibold},
	Caption1Stronger:  {Caption1Stronger, FontSizeBase200, LineHeightBase200, FontWeightBold},
	Caption2:          {Caption2, FontSizeBase100, LineHeightBase100, FontWeightRegular},
	Caption2Strong:    {Caption2Strong, FontSizeBase100, LineHeightBase100, FontWeightSemibold},
	Subtitle1:         {Subtitle1, FontSizeBase500, LineHeightBase500, FontWeightSemibold},
	Subtitle2:         {Subtitle2, FontSizeBase400, LineHeightBase400, FontWeightSemibold},
	Subtitle2Stronger: {Subtitle2Stronger, FontSizeBase400, LineHeightBase400, FontWeightBold},
	Title1:            {Title1, FontSizeHero800, LineHeightHero800, FontWeightSemibold},
	Title2:            {Title2, FontSizeHero700, LineHeightHero700, FontWeightSemibold},
	Title3:            {Title3, FontSizeBase600, LineHeightBase600, FontWeightSemibold},
	LargeTitle:        {LargeTitle, FontSizeHero900, LineHeightHero900, FontWeightSemibold},
	Display:           {Display, FontSizeHero1000, LineHeightHero1000, FontWeightSemibold},
}

// Typography returns the resolved Fluent 2 role specification. Unknown roles
// fall back to Body1.
func Typography(role TextRole) RoleSpec {
	if spec, ok := roleSpecs[role]; ok {
		return spec
	}
	return roleSpecs[Body1]
}

// fontForWeight chooses the loaded Segoe UI Variable / Segoe UI variant for a
// Fluent weight. A missing variant falls back to the next lighter loaded face
// and finally to wenyi's default font (0). wy_text_style has no weight field,
// so the weight is carried by selecting the Regular (SegUIVar.ttf or
// segoeui.ttf), Semibold (seguisb.ttf) or Bold (segoeuib.ttf) face.
func (rf *runtimeFonts) fontForWeight(weight int) wenyi.Font {
	if rf == nil {
		return 0
	}
	switch {
	case weight >= FontWeightBold:
		if rf.bold != 0 {
			return rf.bold
		}
		if rf.semibold != 0 {
			return rf.semibold
		}
		return rf.regular
	case weight >= FontWeightSemibold:
		if rf.semibold != 0 {
			return rf.semibold
		}
		return rf.regular
	default:
		return rf.regular
	}
}

// roleStyle builds a wenyi text style for a Fluent typography role using the
// fonts loaded for the owning App (or the default font when unavailable).
func roleStyle(role TextRole, color wenyi.Color, fonts *runtimeFonts) wenyi.TextStyle {
	spec := Typography(role)
	return wenyi.NewTextStyle().
		Font(fonts.fontForWeight(spec.Weight)).
		Size(spec.FontSize).
		LineHeight(spec.LineHeight).
		Color(color)
}

// TextStyle returns the resolved wenyi text style for a typography role using
// Foreground1 and the fonts loaded for the parent's App. It is useful for
// Canvas DrawText calls and composed widgets.
func (k *Kit) TextStyle(parent *wenyi.Element, role TextRole) wenyi.TextStyle {
	if k == nil {
		return roleStyle(role, LightPalette().Foreground1, nil)
	}
	return roleStyle(role, k.design.Palette.Foreground1, k.fontsFor(parent))
}

// TextStyleColor is TextStyle with an explicit foreground color.
func (k *Kit) TextStyleColor(parent *wenyi.Element, role TextRole, color wenyi.Color) wenyi.TextStyle {
	return roleStyle(role, color, k.fontsFor(parent))
}

// typeIDRow is the public WY_TYPE_ROW component type id from
// include/wenyi/wenyi_components.h. Text directly inside a horizontal Row keeps
// its intrinsic width; elsewhere wrapping Text fills the container width.
const typeIDRow uint32 = 23

// TextProps configures k.Text and the registered "<namespace>.text" factory.
type TextProps struct {
	Text       string
	Role       TextRole
	Color      wenyi.Color
	Wrap       bool
	wrapSet    bool
	NoWrap     bool
	Align      wenyi.TextAlign
	Width      float32
	Grow       bool
	Selectable bool
	// DebugName overrides the component root debug name.
	DebugName string
}

type textSelectableOption bool

func (o textSelectableOption) applyText(p *TextProps) { p.Selectable = bool(o) }

// TextSelectable opts a Text into the native read-only selection/copy mode
// (focusable, drag selection, Ctrl+A/C and the framework default Copy/Select
// All context menu). Plain Text remains non-selectable by default.
func TextSelectable(v bool) textSelectableOption { return textSelectableOption(v) }

// TextOption configures k.Text. Typography role constants (Body1, Title3, ...)
// satisfy TextOption directly, as do RoleOf, TextColor, Wrap and Align.
type TextOption interface{ applyText(*TextProps) }

// RoleOf returns a TextOption selecting a typography role.
func RoleOf(role TextRole) TextOption { return role }
func (r TextRole) applyText(p *TextProps) {
	if _, ok := roleSpecs[r]; ok {
		p.Role = r
	}
}

// Text builds a Fluent typography node using native wenyi.Text.
func (k *Kit) Text(parent *wenyi.Element, text string, opts ...TextOption) *wenyi.Element {
	props := TextProps{Text: text, Role: Body1}
	for _, opt := range opts {
		if opt != nil {
			opt.applyText(&props)
		}
	}
	if text != "" {
		props.Text = text
	}
	return k.buildText(parent, props, k.fontsFor(parent))
}

func (k *Kit) buildText(parent *wenyi.Element, props TextProps, fonts *runtimeFonts) *wenyi.Element {
	p := k.design.Palette
	debugRoot := componentDebugName(k, "text", props.DebugName)
	role := props.Role
	if _, ok := roleSpecs[role]; !ok {
		role = Body1
	}
	color := p.Foreground1
	if props.Color.A != 0 {
		color = props.Color
	}
	wrap := true
	if props.NoWrap {
		wrap = false
	} else if props.wrapSet {
		wrap = props.Wrap
	}
	ts := roleStyle(role, color, fonts)
	ts = ts.Align(props.Align)
	ts = ts.Wrap(wrap)
	style := wenyi.NewStyle().Display(wenyi.DisplayBlock).FlexShrink(0)
	if props.Width > 0 {
		style = style.Width(props.Width)
	} else if wrap && parent != nil && parent.TypeID() != typeIDRow {
		// wenyi's text painter only wraps when the style width is explicit
		// (not LENGTH_AUTO). Vertical containers stretch their children, so a
		// 100% width gives the Text its content-box width for both layout and
		// painting.
		style = style.WidthPercent(100)
	}
	if props.Grow {
		style = style.FlexGrow(1)
		style = style.FlexShrink(1)
	}
	el := wenyi.NewText(parent, props.Text, style, ts)
	setElementDebugName(el, debugRoot)
	if props.Selectable {
		_ = el.SetSelectable(true)
	}
	return el
}
