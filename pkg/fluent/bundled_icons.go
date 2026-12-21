// SPDX-License-Identifier: Apache-2.0

package fluent

import "math"

// IconVectorPath is one original vector primitive in a 24x24 icon view box.
// Points holds x,y coordinate pairs in view-box units. Open paths and closed
// outlines are stroked with round joins/caps (StrokeWidth defaults to 2);
// Fill paths are filled polygons.
type IconVectorPath struct {
	Points      []float32
	Closed      bool
	Fill        bool
	StrokeWidth float32
}

// IconVector is the bundled or caller-supplied vector geometry for one icon.
// Design.IconSet.Vectors maps canonical icon names to IconVector values; the
// bundled set is original Apache-2.0 geometry authored for this project (no
// Microsoft font binaries or third-party icon assets are bundled).
type IconVector struct {
	Paths []IconVectorPath
}

// defaultBundledIconVectors returns a fresh copy of the original bundled
// Fluent-style vector icon subset. Every default canonical icon name has a
// deterministic vector fallback used when no system icon font is available (or
// when IconSet.UseVectors forces vector rendering).
func defaultBundledIconVectors() map[string]IconVector {
	v := func(paths ...IconVectorPath) IconVector { return IconVector{Paths: paths} }
	m := map[string]IconVector{
		"add":              v(iconStroke(5, 12, 19, 12), iconStroke(12, 5, 12, 19)),
		"edit":             v(iconClosed(5, 19, 7, 13.5, 16, 4.5, 19.5, 8, 10.5, 17)),
		"delete":           v(iconStroke(5, 7, 19, 7), iconStroke(9, 7, 9, 5, 15, 5, 15, 7), iconClosed(7, 7, 8, 19, 16, 19, 17, 7), iconStroke(10, 11, 10, 16), iconStroke(14, 11, 14, 16)),
		"save":             v(iconClosed(5, 5, 19, 5, 19, 19, 5, 19), iconStroke(9, 5, 9, 10, 15, 10, 15, 5), iconStroke(8, 14, 16, 14, 16, 19, 8, 19, 8, 14)),
		"more":             v(iconCircleFill(6, 12, 1.7), iconCircleFill(12, 12, 1.7), iconCircleFill(18, 12, 1.7)),
		"settings":         v(append([]IconVectorPath{iconCircleStroke(12, 12, 4), iconCircleFill(12, 12, 1.4)}, iconSpokes(12, 12, 5.8, 8.6, 8)...)...),
		"search":           v(iconCircleStroke(10.5, 10.5, 5.5), iconStroke(14.5, 14.5, 19, 19)),
		"dismiss":          v(iconStroke(6, 6, 18, 18), iconStroke(18, 6, 6, 18)),
		"checkmark":        v(iconStroke(5, 12.5, 10, 17.5, 19, 7)),
		"accept":           v(iconCircleStroke(12, 12, 8), iconStroke(8, 12.5, 11, 15.5, 16, 9)),
		"completed":        v(iconCircleStroke(12, 12, 8), iconStroke(8, 12.5, 11, 15.5, 16, 9)),
		"info":             v(iconCircleStroke(12, 12, 8), iconStroke(12, 11, 12, 16), iconCircleFill(12, 8, 1.2)),
		"warning":          v(iconClosed(12, 4, 21, 20, 3, 20), iconStroke(12, 9, 12, 14), iconCircleFill(12, 17, 1)),
		"error":            v(iconCircleStroke(12, 12, 8), iconStroke(8.5, 8.5, 15.5, 15.5), iconStroke(15.5, 8.5, 8.5, 15.5)),
		"circlesolid":      v(iconCircleFill(12, 12, 8)),
		"infosolid":        v(iconCircleStroke(12, 12, 8), iconStroke(12, 11, 12, 16), iconCircleFill(12, 8, 1.2)),
		"warningsolid":     v(iconClosed(12, 4, 21, 20, 3, 20), iconStroke(12, 9, 12, 14), iconCircleFill(12, 17, 1)),
		"errorsolid":       v(iconCircleStroke(12, 12, 8), iconStroke(8.5, 8.5, 15.5, 15.5), iconStroke(15.5, 8.5, 8.5, 15.5)),
		"completedsolid":   v(iconCircleStroke(12, 12, 8), iconStroke(8, 12.5, 11, 15.5, 16, 9)),
		"refresh":          v(iconArcStroke(12, 12, 7, -55, 300), iconStroke(16.5, 5, 19.5, 8.5, 15.5, 9.5)),
		"share":            v(iconCircleStroke(6, 12, 2.2), iconCircleStroke(18, 7, 2.2), iconCircleStroke(18, 17, 2.2), iconStroke(8, 11, 16, 8), iconStroke(8, 13, 16, 16)),
		"mail":             v(iconClosed(4, 6, 20, 6, 20, 18, 4, 18), iconStroke(4, 7, 12, 13, 20, 7)),
		"people":           v(iconCircleStroke(9, 8, 3), iconStroke(4, 19, 4, 16, 6, 14, 12, 14, 14, 16, 14, 19), iconCircleStroke(16.5, 9, 2.5), iconStroke(16, 14, 19, 16, 19, 19)),
		"person":           v(iconCircleStroke(12, 8, 3.5), iconStroke(5, 20, 5, 17, 8, 14, 16, 14, 19, 17, 19, 20)),
		"phone":            v(iconClosed(6, 4, 10, 4, 11.5, 8, 9, 10, 10.5, 13.5, 14, 15, 16, 12.5, 20, 14, 20, 18, 17, 20, 12, 19, 6, 13, 4, 8)),
		"home":             v(iconStroke(3, 11, 12, 4, 21, 11), iconStroke(5, 10, 5, 20, 19, 20, 19, 10), iconStroke(10, 14, 14, 14, 14, 20, 10, 20, 10, 14)),
		"document":         v(iconClosed(6, 3, 15, 3, 19, 7, 19, 21, 6, 21), iconStroke(15, 3, 15, 7, 19, 7), iconStroke(9, 12, 16, 12), iconStroke(9, 16, 16, 16)),
		"folder":           v(iconClosed(3, 7, 9, 7, 11, 9, 21, 9, 21, 19, 3, 19)),
		"openfile":         v(iconClosed(6, 3, 15, 3, 19, 7, 19, 21, 6, 21), iconStroke(15, 3, 15, 7, 19, 7), iconStroke(10, 15, 16, 9), iconStroke(12, 9, 16, 9, 16, 13)),
		"upload":           v(iconStroke(12, 19, 12, 5), iconStroke(7, 10, 12, 5, 17, 10), iconStroke(4, 16, 4, 20, 20, 20, 20, 16)),
		"download":         v(iconStroke(12, 5, 12, 19), iconStroke(7, 14, 12, 19, 17, 14), iconStroke(4, 16, 4, 20, 20, 20, 20, 16)),
		"sync":             v(iconArcStroke(12, 12, 7, -65, 140), iconStroke(15.5, 5.5, 18.5, 9, 14.5, 10), iconArcStroke(12, 12, 7, 115, 140), iconStroke(8.5, 18.5, 5.5, 15, 9.5, 14)),
		"copy":             v(iconClosed(8, 8, 20, 8, 20, 20, 8, 20), iconStroke(4, 16, 4, 4, 16, 4, 16, 8)),
		"cut":              v(iconCircleStroke(6, 18, 2.2), iconCircleStroke(6, 6, 2.2), iconStroke(8, 7.5, 19, 18), iconStroke(8, 16.5, 19, 6)),
		"paste":            v(iconClosed(5, 5, 19, 5, 19, 21, 5, 21), iconClosed(9, 3, 15, 3, 15, 6, 9, 6), iconStroke(9, 11, 16, 11), iconStroke(9, 15, 16, 15)),
		"undo":             v(iconStroke(8, 5, 4, 9, 8, 13), iconStroke(4, 9, 14, 9, 18, 12, 19, 16, 17, 19, 13, 20)),
		"redo":             v(iconStroke(16, 5, 20, 9, 16, 13), iconStroke(20, 9, 10, 9, 6, 12, 5, 16, 7, 19, 11, 20)),
		"backspace":        v(iconClosed(8, 6, 21, 6, 21, 18, 8, 18, 3, 12), iconStroke(11, 9, 17, 15), iconStroke(17, 9, 11, 15)),
		"chevrondown":      v(iconStroke(6, 9, 12, 15, 18, 9)),
		"chevronup":        v(iconStroke(6, 15, 12, 9, 18, 15)),
		"chevronleft":      v(iconStroke(15, 6, 9, 12, 15, 18)),
		"chevronright":     v(iconStroke(9, 6, 15, 12, 9, 18)),
		"play":             v(iconFill(8, 5, 19, 12, 8, 19)),
		"pause":            v(iconRectFill(7, 5, 3, 14), iconRectFill(14, 5, 3, 14)),
		"stop":             v(iconRectFill(6, 6, 12, 12)),
		"favoritestar":     v(iconStar(12, 12.5, 8, 3.4, false)),
		"favoritestarfill": v(iconStar(12, 12.5, 8, 3.4, true)),
		"pin":              v(iconClosed(9, 4, 15, 4, 15, 9, 18, 12, 6, 12, 9, 9), iconStroke(12, 12, 12, 20)),
		"unpin":            v(iconClosed(9, 4, 15, 4, 15, 9, 18, 12, 6, 12, 9, 9), iconStroke(12, 12, 12, 20), iconStroke(4, 4, 20, 20)),
		"filter":           v(iconClosed(4, 5, 20, 5, 14, 12, 14, 19, 10, 17, 10, 12)),
		"link":             v(iconStroke(9, 15, 15, 9), iconStroke(10, 8, 7, 8, 4, 11, 4, 14, 7, 17, 10, 17), iconStroke(14, 7, 17, 7, 20, 10, 20, 13, 17, 16, 14, 16)),
		"attach":           v(iconStroke(7, 15, 15, 7, 18, 7, 18, 10, 9, 19, 5, 19, 5, 15, 13, 7)),
		"camera":           v(iconClosed(3, 7, 21, 7, 21, 19, 3, 19), iconCircleStroke(12, 13, 3.5), iconStroke(8, 7, 9, 5, 15, 5, 16, 7)),
		"microphone":       v(iconClosed(9, 5, 9, 12, 10, 15, 12, 16, 14, 15, 15, 12, 15, 5), iconStroke(6, 12, 6, 15, 8, 18, 12, 20, 16, 18, 18, 15, 18, 12), iconStroke(12, 20, 12, 22)),
		"contrast":         v(iconCircleStroke(12, 12, 8), iconFill(12, 4, 17, 6, 20, 12, 17, 18, 12, 20)),
		"brightness":       v(append([]IconVectorPath{iconCircleStroke(12, 12, 3.5)}, iconSpokes(12, 12, 5.5, 8, 8)...)...),
		"clear":            v(iconCircleStroke(12, 12, 8), iconStroke(8.5, 8.5, 15.5, 15.5), iconStroke(15.5, 8.5, 8.5, 15.5)),
		"remove":           v(iconStroke(5, 12, 19, 12)),
		"globe":            v(iconCircleStroke(12, 12, 8), iconEllipseStroke(12, 12, 3.5, 8), iconStroke(4, 12, 20, 12)),
		"calendar":         v(iconClosed(4, 6, 20, 6, 20, 20, 4, 20), iconStroke(4, 10, 20, 10), iconStroke(8, 4, 8, 7), iconStroke(16, 4, 16, 7)),
		"clock":            v(iconCircleStroke(12, 12, 8), iconStroke(12, 7, 12, 12, 16, 14)),
		"help":             v(iconCircleStroke(12, 12, 8), iconStroke(9, 9, 10, 7, 12, 6, 14, 7, 15, 9, 14, 11, 12, 12, 12, 14), iconCircleFill(12, 17, 1)),
		"lock":             v(iconClosed(5, 10, 19, 10, 19, 20, 5, 20), iconStroke(8, 10, 8, 7, 9, 5, 12, 4, 15, 5, 16, 7, 16, 10), iconCircleFill(12, 14, 1.2), iconStroke(12, 15, 12, 17)),
		"unlock":           v(iconClosed(5, 10, 19, 10, 19, 20, 5, 20), iconStroke(8, 10, 8, 7, 9, 5, 12, 4, 15, 5, 16, 7), iconCircleFill(12, 14, 1.2), iconStroke(12, 15, 12, 17)),
		"print":            v(iconClosed(6, 8, 18, 8, 18, 16, 6, 16), iconClosed(8, 4, 16, 4, 16, 8, 8, 8), iconClosed(8, 16, 16, 16, 16, 20, 8, 20), iconCircleFill(16, 12, 0.9)),
		"flag":             v(iconStroke(6, 4, 6, 20), iconClosed(6, 5, 18, 5, 15, 9, 18, 13, 6, 13)),
		"page":             v(iconClosed(6, 3, 18, 3, 18, 21, 6, 21), iconStroke(9, 9, 15, 9), iconStroke(9, 13, 15, 13), iconStroke(9, 17, 13, 17)),
		"openpane":         v(iconClosed(4, 5, 20, 5, 20, 19, 4, 19), iconStroke(10, 5, 10, 19), iconStroke(13, 10, 17, 12, 13, 14)),
		"closepane":        v(iconClosed(4, 5, 20, 5, 20, 19, 4, 19), iconStroke(14, 5, 14, 19), iconStroke(7, 10, 11, 12, 7, 14)),
		"send":             v(iconClosed(3, 11, 21, 3, 14, 21, 11, 14), iconStroke(11, 14, 21, 3)),
		"code":             v(iconStroke(8, 7, 3, 12, 8, 17), iconStroke(16, 7, 21, 12, 16, 17), iconStroke(13, 5, 11, 19)),
		"lightning":        v(iconFill(13, 3, 5, 13, 11, 13, 9, 21, 19, 10, 13, 10)),
		"switch":           v(iconStroke(4, 8, 16, 8, 13, 5), iconStroke(20, 16, 8, 16, 11, 19)),
		"rename":           v(iconClosed(5, 16, 7, 11.5, 14, 4.5, 17, 7.5, 10, 14.5), iconStroke(4, 20, 10, 20)),
		"view":             v(iconClosed(3, 12, 8, 7, 12, 6, 16, 7, 21, 12, 16, 17, 12, 18, 8, 17), iconCircleStroke(12, 12, 3)),
		"zoomin":           v(iconCircleStroke(10.5, 10.5, 6), iconStroke(15, 15, 20, 20), iconStroke(7.5, 10.5, 13.5, 10.5), iconStroke(10.5, 7.5, 10.5, 13.5)),
		"zoomout":          v(iconCircleStroke(10.5, 10.5, 6), iconStroke(15, 15, 20, 20), iconStroke(7.5, 10.5, 13.5, 10.5)),
		"favoritelist":     v(iconStar(6.5, 7.5, 3.2, 1.4, false), iconStroke(12, 7, 20, 7), iconStroke(12, 12, 20, 12), iconStroke(12, 17, 20, 17)),
		"blocked":          v(iconCircleStroke(12, 12, 8), iconStroke(6, 6, 18, 18)),
		"newfolder":        v(iconClosed(3, 7, 9, 7, 11, 9, 21, 9, 21, 19, 3, 19), iconStroke(17, 12, 17, 17), iconStroke(14.5, 14.5, 19.5, 14.5)),
		"preview":          v(iconClosed(3, 12, 8, 7, 12, 6, 16, 7, 21, 12, 16, 17, 12, 18, 8, 17), iconCircleStroke(12, 12, 3)),
		"postupdate":       v(iconCircleStroke(12, 12, 8), iconStroke(12, 7, 12, 12, 15, 14), iconStroke(17, 5, 19, 8, 15, 8)),
		"syncfolder":       v(iconClosed(3, 7, 9, 7, 11, 9, 21, 9, 21, 19, 3, 19), iconArcStroke(12, 14, 3.2, -60, 150), iconArcStroke(12, 14, 3.2, 120, 150)),
		"important":        v(iconCircleStroke(12, 12, 8), iconStroke(12, 7, 12, 13), iconCircleFill(12, 16.5, 1)),
		"sort":             v(iconStroke(4, 6, 16, 6), iconStroke(4, 12, 13, 12), iconStroke(4, 18, 10, 18), iconStroke(18, 6, 18, 19, 15, 16), iconStroke(18, 19, 21, 16)),
		"font":             v(iconStroke(5, 19, 12, 5, 19, 19), iconStroke(8, 14, 16, 14)),
		"fontcolor":        v(iconStroke(5, 17, 12, 4, 19, 17), iconStroke(8, 12, 16, 12), iconRectFill(5, 20, 14, 2)),
	}
	return m
}

func iconStroke(pts ...float32) IconVectorPath {
	return IconVectorPath{Points: pts}
}

func iconClosed(pts ...float32) IconVectorPath {
	return IconVectorPath{Points: pts, Closed: true}
}

func iconFill(pts ...float32) IconVectorPath {
	return IconVectorPath{Points: pts, Closed: true, Fill: true}
}

func iconCircleFill(cx, cy, r float32) IconVectorPath {
	return IconVectorPath{Points: circlePoints(cx, cy, r, 24), Closed: true, Fill: true}
}

func iconCircleStroke(cx, cy, r float32) IconVectorPath {
	return IconVectorPath{Points: circlePoints(cx, cy, r, 24), Closed: true}
}

func iconEllipseStroke(cx, cy, rx, ry float32) IconVectorPath {
	pts := make([]float32, 0, 48)
	for i := 0; i < 24; i++ {
		a := float64(i) * 2 * math.Pi / 24
		pts = append(pts, cx+float32(math.Cos(a))*rx, cy+float32(math.Sin(a))*ry)
	}
	return IconVectorPath{Points: pts, Closed: true}
}

func iconRectFill(x, y, w, h float32) IconVectorPath {
	return IconVectorPath{Points: []float32{x, y, x + w, y, x + w, y + h, x, y + h}, Closed: true, Fill: true}
}

func iconArcStroke(cx, cy, r, startDeg, sweepDeg float32) IconVectorPath {
	steps := 20
	if sweepDeg < 0 {
		sweepDeg = -sweepDeg
	}
	pts := make([]float32, 0, (steps+1)*2)
	for i := 0; i <= steps; i++ {
		a := float64(startDeg+sweepDeg*float32(i)/float32(steps)) * math.Pi / 180
		pts = append(pts, cx+float32(math.Cos(a))*r, cy+float32(math.Sin(a))*r)
	}
	return IconVectorPath{Points: pts}
}

func iconSpokes(cx, cy, r0, r1 float32, count int) []IconVectorPath {
	out := make([]IconVectorPath, 0, count)
	for i := 0; i < count; i++ {
		a := float64(i) * 2 * math.Pi / float64(count)
		sin, cos := float32(math.Sin(a)), float32(math.Cos(a))
		out = append(out, iconStroke(cx+cos*r0, cy+sin*r0, cx+cos*r1, cy+sin*r1))
	}
	return out
}

func iconStar(cx, cy, outer, inner float32, fill bool) IconVectorPath {
	pts := make([]float32, 0, 20)
	for i := 0; i < 10; i++ {
		a := -math.Pi/2 + float64(i)*math.Pi/5
		r := outer
		if i%2 == 1 {
			r = inner
		}
		pts = append(pts, cx+float32(math.Cos(a))*r, cy+float32(math.Sin(a))*r)
	}
	return IconVectorPath{Points: pts, Closed: true, Fill: fill}
}

func circlePoints(cx, cy, r float32, steps int) []float32 {
	pts := make([]float32, 0, steps*2)
	for i := 0; i < steps; i++ {
		a := float64(i) * 2 * math.Pi / float64(steps)
		pts = append(pts, cx+float32(math.Cos(a))*r, cy+float32(math.Sin(a))*r)
	}
	return pts
}
