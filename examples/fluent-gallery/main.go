// SPDX-License-Identifier: Apache-2.0

// Command fluent-gallery is the interactive and headless showcase for the
// independent github.com/dingtongbin/go-wenyi-fluent component kit. Its
// stateful page is driven by the native application runtime: a registered
// route/page builds the gallery, AppStore slices and transactions own visible
// state, native property bindings update component properties inside native
// commits, and keyed child reconciliation projects the dynamic badge list.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/dingtongbin/go-wenyi"
)

type options struct {
	headless  bool
	dark      bool
	width     int
	height    int
	scale     float64
	renderer  wenyi.Renderer
	gpuDriver string
	frames    int
	seconds   float64
	capture   string
	tree      string
	dialog    bool
	tab       int
	section   string
}

func main() {
	opts := parseFlags()
	if err := run(opts); err != nil {
		fmt.Fprintln(os.Stderr, "fluent-gallery:", err)
		os.Exit(1)
	}
}

func parseFlags() options {
	var opts options
	var paletteName, rendererName string
	flag.BoolVar(&opts.headless, "headless", false, "render without a visible native window")
	flag.StringVar(&paletteName, "palette", "light", "palette: light or dark")
	flag.IntVar(&opts.width, "width", 1200, "logical window width")
	flag.IntVar(&opts.height, "height", 840, "logical window height")
	flag.Float64Var(&opts.scale, "scale", 1, "content scale")
	flag.StringVar(&rendererName, "renderer", "auto", "renderer: auto, software or gpu")
	defaultDriver := ""
	if runtime.GOOS == "windows" {
		// The Windows Fluent desktop demo uses the native D3D12 backend by
		// default: the Intel Vulkan driver on Windows adds well over 100 MiB of
		// process/GPU memory for a full-size retained target compared with
		// D3D12. Pass --gpu-driver vulkan to exercise the framework default.
		defaultDriver = "d3d12"
	}
	flag.StringVar(&opts.gpuDriver, "gpu-driver", defaultDriver,
		"GPU backend override (d3d12, vulkan; empty uses the framework default)")
	flag.IntVar(&opts.frames, "frames", 8, "headless frames to render")
	flag.Float64Var(&opts.seconds, "seconds", 0, "auto-exit after this many seconds (0 = run until closed)")
	flag.StringVar(&opts.capture, "capture", "", "output BMP path (headless mode)")
	flag.StringVar(&opts.tree, "tree", "", "output tree/geometry JSON path")
	flag.BoolVar(&opts.dialog, "dialog", false, "open the ContentDialog on startup")
	flag.IntVar(&opts.tab, "tab", 0, "legacy section alias: 0 Overview, 1 Form pattern, 2 Sync & status")
	flag.StringVar(&opts.section, "section", "", "initial section id or index (overrides --tab); see gallery navigation")
	flag.Parse()
	if opts.tab < 0 || opts.tab > 2 {
		opts.tab = 0
	}
	if opts.section != "" {
		if _, ok := resolveSectionArg(opts.section); !ok {
			fatalf("unknown section %q (want an id or index 0..%d)", opts.section, len(sectionCatalog)-1)
		}
	}
	switch strings.ToLower(paletteName) {
	case "dark":
		opts.dark = true
	case "light", "":
		opts.dark = false
	default:
		fatalf("unknown palette %q (want light or dark)", paletteName)
	}
	switch strings.ToLower(rendererName) {
	case "gpu":
		opts.renderer = wenyi.RendererGPU
	case "software":
		opts.renderer = wenyi.RendererSoftware
	case "auto", "":
		if opts.headless {
			// Deterministic software rendering is the default for captures.
			opts.renderer = wenyi.RendererSoftware
		} else {
			opts.renderer = wenyi.RendererAuto
		}
	default:
		fatalf("unknown renderer %q (want auto, software or gpu)", rendererName)
	}
	if strings.EqualFold(opts.gpuDriver, "default") || strings.EqualFold(opts.gpuDriver, "framework") {
		opts.gpuDriver = ""
	}
	if opts.width <= 0 || opts.height <= 0 {
		fatalf("width and height must be positive")
	}
	if opts.frames <= 0 {
		opts.frames = 1
	}
	return opts
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "fluent-gallery: "+format+"\n", args...)
	os.Exit(2)
}

func run(opts options) error {
	app, err := wenyi.NewApp(wenyi.AppOptions{
		Width:        opts.width,
		Height:       opts.height,
		Headless:     opts.headless,
		Renderer:     opts.renderer,
		GPUDriver:    opts.gpuDriver,
		ContentScale: float32(opts.scale),
	})
	if err != nil {
		return fmt.Errorf("create app: %w", err)
	}
	defer app.Close()

	g, err := newGallery(app, opts)
	if err != nil {
		return err
	}
	win, err := app.NewWindow(wenyi.WindowOptions{
		Title:     windowTitle,
		Width:     opts.width,
		Height:    opts.height,
		Show:      !opts.headless,
		Resizable: true,
		HighDPI:   true,
	})
	if err != nil {
		return fmt.Errorf("create window: %w", err)
	}
	if err := g.start(win); err != nil {
		return err
	}
	if opts.headless {
		for i := 0; i < opts.frames; i++ {
			g.advance(1.0 / 60.0)
			if err := win.Run(wenyi.RunOptions{MaxFrames: 1}); err != nil {
				return fmt.Errorf("render frame %d: %w", i+1, err)
			}
		}
		if opts.capture != "" {
			if err := os.MkdirAll(filepath.Dir(absOrDot(opts.capture)), 0o755); err != nil {
				return err
			}
			if err := win.CaptureBMP(opts.capture); err != nil {
				return fmt.Errorf("capture %s: %w", opts.capture, err)
			}
		}
		if opts.tree != "" {
			tree, err := win.DumpTree()
			if err != nil {
				return fmt.Errorf("dump tree: %w", err)
			}
			if err := os.MkdirAll(filepath.Dir(absOrDot(opts.tree)), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(opts.tree, []byte(tree), 0o644); err != nil {
				return fmt.Errorf("write tree %s: %w", opts.tree, err)
			}
		}
		return nil
	}
	frameCount := 0
	err = win.Run(wenyi.RunOptions{
		MaxSeconds: opts.seconds,
		Present:    true,
		OnFrame: func(dt float64) {
			frameCount++
			if frameCount == 2 && opts.dialog {
				g.openDialog()
			}
			g.advance(dt)
		},
	})
	if err != nil {
		return fmt.Errorf("run window: %w", err)
	}
	return nil
}

func absOrDot(path string) string {
	if path == "" {
		return "."
	}
	return path
}
