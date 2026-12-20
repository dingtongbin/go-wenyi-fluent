// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func libraryPath() string {
	if p := os.Getenv("WENYI_LIBRARY"); p != "" {
		return p
	}
	const dev = `D:\code\wenyi\build\shared\libwenyi.dll`
	if _, err := os.Stat(dev); err == nil {
		return dev
	}
	return ""
}

func newTestApp(t *testing.T, width, height int) *wenyi.App {
	t.Helper()
	app, err := wenyi.NewApp(wenyi.AppOptions{
		Width:       width,
		Height:      height,
		Headless:    true,
		Renderer:    wenyi.RendererSoftware,
		LibraryPath: libraryPath(),
	})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	t.Cleanup(app.Close)
	return app
}

func newTestWindow(t *testing.T, app *wenyi.App, width, height int) *wenyi.Window {
	t.Helper()
	win, err := app.NewWindow(wenyi.WindowOptions{Title: "fluent-test", Width: width, Height: height, Show: true})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	return win
}

func resetRoot(t *testing.T, win *wenyi.Window, bg wenyi.Color) *wenyi.Element {
	t.Helper()
	root := win.Root()
	style := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		AlignItems(wenyi.AlignStretch).
		WidthPercent(100).HeightPercent(100).
		Padding(0).Gap(0).
		Background(bg)
	if err := root.SetStyle(style); err != nil {
		t.Fatalf("root SetStyle: %v", err)
	}
	return root
}

func commit(t *testing.T, win *wenyi.Window) {
	t.Helper()
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
}

func layoutOf(t *testing.T, el *wenyi.Element) wenyi.Rect {
	t.Helper()
	if el == nil || !el.Valid() {
		t.Fatalf("element is invalid")
	}
	rect, err := el.Layout()
	if err != nil {
		t.Fatalf("Layout: %v", err)
	}
	return rect
}

// bmpImage is a minimal decoder for the uncompressed 24/32-bit BMP files
// written by wenyi capture.
type bmpImage struct {
	width, height int
	topDown       bool
	bpp           int
	stride        int
	pixels        []byte
}

func readBMP(t *testing.T, path string) *bmpImage {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read bmp: %v", err)
	}
	if len(data) < 54 || data[0] != 'B' || data[1] != 'M' {
		t.Fatalf("not a BMP file: %s", path)
	}
	offset := int(binary.LittleEndian.Uint32(data[10:14]))
	width := int(int32(binary.LittleEndian.Uint32(data[18:22])))
	height := int(int32(binary.LittleEndian.Uint32(data[22:26])))
	bpp := int(binary.LittleEndian.Uint16(data[28:30]))
	compression := binary.LittleEndian.Uint32(data[30:34])
	if compression != 0 || (bpp != 24 && bpp != 32) || width <= 0 || height == 0 {
		t.Fatalf("unsupported BMP format: width=%d height=%d bpp=%d compression=%d", width, height, bpp, compression)
	}
	topDown := false
	if height < 0 {
		topDown = true
		height = -height
	}
	stride := ((width*bpp + 31) / 32) * 4
	if offset+stride*height > len(data) {
		t.Fatalf("truncated BMP: need %d bytes, have %d", offset+stride*height, len(data))
	}
	return &bmpImage{width: width, height: height, topDown: topDown, bpp: bpp, stride: stride, pixels: data[offset:]}
}

func (b *bmpImage) at(x, y int) wenyi.Color {
	if x < 0 || y < 0 || x >= b.width || y >= b.height {
		return wenyi.Color{}
	}
	row := y
	if !b.topDown {
		row = b.height - 1 - y
	}
	off := row*b.stride + x*(b.bpp/8)
	c := b.pixels
	if b.bpp == 32 {
		return wenyi.RGBA(c[off+2], c[off+1], c[off], c[off+3])
	}
	return wenyi.RGBA(c[off+2], c[off+1], c[off], 255)
}

func colorNear(a, b wenyi.Color, tol int) bool {
	d := func(x, y uint8) int {
		v := int(x) - int(y)
		if v < 0 {
			return -v
		}
		return v
	}
	return d(a.R, b.R) <= tol && d(a.G, b.G) <= tol && d(a.B, b.B) <= tol && d(a.A, b.A) <= tol
}

// blendOver composites a source-over color onto an opaque background and
// returns the opaque captured pixel value.
func blendOver(fg, bg wenyi.Color) wenyi.Color {
	a := float64(fg.A) / 255.0
	mix := func(f, b uint8) uint8 {
		return uint8(math.Round(float64(f)*a + float64(b)*(1-a)))
	}
	return wenyi.RGBA(mix(fg.R, bg.R), mix(fg.G, bg.G), mix(fg.B, bg.B), 255)
}

// findColor searches a rectangle in the captured image for a pixel within tol
// of want and returns its coordinates.
func (b *bmpImage) findColor(rect wenyi.Rect, want wenyi.Color, tol int) (int, int, bool) {
	x0 := int(math.Floor(float64(rect.X))) - 1
	y0 := int(math.Floor(float64(rect.Y))) - 1
	x1 := int(math.Ceil(float64(rect.X+rect.W))) + 1
	y1 := int(math.Ceil(float64(rect.Y+rect.H))) + 1
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > b.width {
		x1 = b.width
	}
	if y1 > b.height {
		y1 = b.height
	}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if colorNear(b.at(x, y), want, tol) {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

func capture(t *testing.T, win *wenyi.Window) *bmpImage {
	t.Helper()
	path := filepath.Join(t.TempDir(), "capture.bmp")
	if err := win.CaptureBMP(path); err != nil {
		t.Fatalf("CaptureBMP: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Size() < 54 {
		t.Fatalf("capture missing or too small: %v", err)
	}
	return readBMP(t, path)
}

type dumpTree struct {
	Root  any              `json:"root"`
	Frame any              `json:"frame"`
	Nodes []map[string]any `json:"nodes"`
}

func readTree(t *testing.T, win *wenyi.Window) *dumpTree {
	t.Helper()
	raw, err := win.DumpTree()
	if err != nil {
		t.Fatalf("DumpTree: %v", err)
	}
	var tree dumpTree
	if err := json.Unmarshal([]byte(raw), &tree); err != nil {
		t.Fatalf("decode tree JSON: %v", err)
	}
	if len(tree.Nodes) == 0 {
		t.Fatalf("tree has no nodes")
	}
	return &tree
}

func (d *dumpTree) texts() []string {
	out := make([]string, 0, len(d.Nodes))
	for _, n := range d.Nodes {
		if s, ok := n["text"].(string); ok && s != "" {
			out = append(out, s)
		}
		out = append(out, fmt.Sprint(n["debug_name"]))
	}
	return out
}

func (d *dumpTree) hasText(substr string) bool {
	for _, text := range d.texts() {
		if strings.Contains(text, substr) {
			return true
		}
	}
	return false
}

func (d *dumpTree) findNodes(pred func(map[string]any) bool) []map[string]any {
	var out []map[string]any
	for _, n := range d.Nodes {
		if pred(n) {
			out = append(out, n)
		}
	}
	return out
}

// nodeLayout extracts the layout array of a dumped node.
func nodeLayout(n map[string]any) wenyi.Rect {
	arr, _ := n["layout"].([]any)
	var r wenyi.Rect
	if len(arr) == 4 {
		r.X = float32(arr[0].(float64))
		r.Y = float32(arr[1].(float64))
		r.W = float32(arr[2].(float64))
		r.H = float32(arr[3].(float64))
	}
	return r
}

func nodeVisible(n map[string]any) bool {
	v, _ := n["visible"].(bool)
	return v
}

func nodeTextColor(n map[string]any) wenyi.Color {
	ts, _ := n["text_style"].(map[string]any)
	arr, _ := ts["color"].([]any)
	if len(arr) != 4 {
		return wenyi.Color{}
	}
	return wenyi.RGBA(
		uint8(arr[0].(float64)), uint8(arr[1].(float64)), uint8(arr[2].(float64)), uint8(arr[3].(float64)),
	)
}

func (d *dumpTree) findTextNode(text string) map[string]any {
	for _, n := range d.Nodes {
		if n["kind"] == "text" && n["text"] == text {
			return n
		}
	}
	return nil
}

func (d *dumpTree) findBoxAt(rect wenyi.Rect) map[string]any {
	for _, n := range d.Nodes {
		if n["kind"] != "box" {
			continue
		}
		l := nodeLayout(n)
		if math.Abs(float64(l.X-rect.X)) < 0.6 && math.Abs(float64(l.Y-rect.Y)) < 0.6 &&
			math.Abs(float64(l.W-rect.W)) < 0.6 && math.Abs(float64(l.H-rect.H)) < 0.6 {
			return n
		}
	}
	return nil
}

func regionDiff(a, b *bmpImage, rect wenyi.Rect) int {
	x0 := int(rect.X) - 1
	y0 := int(rect.Y) - 1
	x1 := int(rect.X+rect.W) + 2
	y1 := int(rect.Y+rect.H) + 2
	diff := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			ca, cb := a.at(x, y), b.at(x, y)
			if ca != cb {
				diff++
			}
		}
	}
	return diff
}

func styleColor(n map[string]any, field string) wenyi.Color {
	style, _ := n["style"].(map[string]any)
	arr, _ := style[field].([]any)
	if len(arr) != 4 {
		return wenyi.Color{}
	}
	return wenyi.RGBA(
		uint8(arr[0].(float64)), uint8(arr[1].(float64)), uint8(arr[2].(float64)), uint8(arr[3].(float64)),
	)
}
