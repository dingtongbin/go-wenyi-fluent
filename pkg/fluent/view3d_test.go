// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"math"
	"strings"
	"testing"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

const view3DTypeID uint32 = 26

func fluentCubeMesh() wenyi.MeshDesc {
	faces := [][4][3]float32{
		{{-1, -1, 1}, {1, -1, 1}, {1, 1, 1}, {-1, 1, 1}},
		{{1, -1, -1}, {-1, -1, -1}, {-1, 1, -1}, {1, 1, -1}},
		{{1, -1, 1}, {1, -1, -1}, {1, 1, -1}, {1, 1, 1}},
		{{-1, -1, -1}, {-1, -1, 1}, {-1, 1, 1}, {-1, 1, -1}},
		{{-1, 1, 1}, {1, 1, 1}, {1, 1, -1}, {-1, 1, -1}},
		{{-1, -1, -1}, {1, -1, -1}, {1, -1, 1}, {-1, -1, 1}},
	}
	normals := [][3]float32{
		{0, 0, 1}, {0, 0, -1}, {1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0},
	}
	uvs := [4][2]float32{{0, 1}, {1, 1}, {1, 0}, {0, 0}}
	var vertices []wenyi.Vertex
	var indices []uint32
	for faceIndex, face := range faces {
		base := uint32(len(vertices))
		for corner := 0; corner < 4; corner++ {
			vertices = append(vertices, wenyi.Vertex{
				Position: [3]float32{
					face[corner][0] * 0.65,
					face[corner][1] * 0.65,
					face[corner][2] * 0.65,
				},
				Normal: normals[faceIndex],
				UV:     uvs[corner],
			})
		}
		indices = append(indices, base, base+1, base+2, base, base+2, base+3)
	}
	return wenyi.MeshDesc{Vertices: vertices, Indices: indices}
}

func fluentRotationTransform(rotationY, rotationX, scale float32) [16]float32 {
	const pi = 3.14159265358979323846
	cy := float32(math.Cos(float64(rotationY) * pi / 180))
	sy := float32(math.Sin(float64(rotationY) * pi / 180))
	cx := float32(math.Cos(float64(rotationX) * pi / 180))
	sx := float32(math.Sin(float64(rotationX) * pi / 180))
	ry := [16]float32{cy, 0, -sy, 0, 0, 1, 0, 0, sy, 0, cy, 0, 0, 0, 0, 1}
	rx := [16]float32{1, 0, 0, 0, 0, cx, sx, 0, 0, -sx, cx, 0, 0, 0, 0, 1}
	var out [16]float32
	for column := 0; column < 4; column++ {
		for row := 0; row < 4; row++ {
			var value float32
			for k := 0; k < 4; k++ {
				value += ry[k*4+row] * rx[column*4+k]
			}
			out[column*4+row] = value * scale
		}
	}
	out[15] = 1
	return out
}

func TestFluentView3DOptionsDebugNameAndRegistry(t *testing.T) {
	app := newTestApp(t, 800, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("install: %v", err)
	}
	win := newTestWindow(t, app, 800, 600)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8))

	camera := wenyi.DefaultCamera()
	camera.Position = [3]float32{0, 0.5, 4}
	camera.FovYDegrees = 50
	clear := wenyi.RGB(10, 20, 30)
	view := kit.View3D(col,
		fluent.Width(300), fluent.Height(200),
		fluent.View3DCamera(camera),
		fluent.View3DClearColor(clear),
		fluent.View3DMSAA(1),
		fluent.View3DDepth(false),
		fluent.View3DPicking(false),
		fluent.View3DRenderScale(0.5),
		fluent.View3DContinuous(true),
		fluent.DebugName("scene.view"),
	)
	if view == nil || view.Element() == nil {
		t.Fatal("Kit.View3D returned nil")
	}
	el := view.Element()
	if !el.Valid() || el.Err() != nil {
		t.Fatalf("view invalid: valid=%v err=%v", el.Valid(), el.Err())
	}
	if el.TypeID() != view3DTypeID || el.DebugName() != "scene.view" {
		t.Fatalf("view type=%d debug=%q", el.TypeID(), el.DebugName())
	}
	if got, err := view.Camera(); err != nil || got != camera {
		t.Fatalf("Camera = %+v, %v, want %+v", got, err, camera)
	}
	if got, err := view.ClearColor(); err != nil || got != clear {
		t.Fatalf("ClearColor = %v, %v, want %v", got, err, clear)
	}
	if got, err := view.MSAA(); err != nil || got != 1 {
		t.Fatalf("MSAA = %d, %v, want 1", got, err)
	}
	if got, err := view.Depth(); err != nil || got {
		t.Fatalf("Depth = %v, %v, want false", got, err)
	}
	if got, err := view.Picking(); err != nil || got {
		t.Fatalf("Picking = %v, %v, want false", got, err)
	}
	if got, err := view.RenderScale(); err != nil || got != 0.5 {
		t.Fatalf("RenderScale = %v, %v, want 0.5", got, err)
	}
	if got, err := view.Continuous(); err != nil || !got {
		t.Fatalf("Continuous = %v, %v, want true", got, err)
	}
	if got, err := view.InstanceCount(); err != nil || got != 0 {
		t.Fatalf("InstanceCount = %d, %v", got, err)
	}
	if got, err := view.LastInstance(); err != nil || got != 0 {
		t.Fatalf("LastInstance = %d, %v", got, err)
	}
	if got, err := view.View3DCaps(); err != nil || got&wenyi.View3DCapView3DComponent == 0 {
		t.Fatalf("View3DCaps = %#x, %v", got, err)
	}

	// Wrapper mutations and native validation errors.
	requireStatus(t, view.SetContinuous(false), wenyi.StatusOK)
	if got, _ := view.Continuous(); got {
		t.Fatal("Continuous remained true")
	}
	requireStatus(t, view.SetDepth(true), wenyi.StatusOK)
	if got, _ := view.Depth(); !got {
		t.Fatal("Depth remained false")
	}
	requireStatus(t, view.SetPicking(true), wenyi.StatusOK)
	if got, _ := view.Picking(); !got {
		t.Fatal("Picking remained false")
	}
	requireStatus(t, view.SetMSAA(4), wenyi.StatusOK)
	if got, _ := view.MSAA(); got != 4 {
		t.Fatalf("MSAA = %d, want 4", got)
	}
	requireStatus(t, view.SetRenderScale(1), wenyi.StatusOK)
	if got, _ := view.RenderScale(); got != 1 {
		t.Fatalf("RenderScale = %v, want 1", got)
	}
	requireStatus(t, view.SetClearColor(wenyi.RGB(1, 2, 3)), wenyi.StatusOK)
	if got, _ := view.ClearColor(); got != wenyi.RGB(1, 2, 3) {
		t.Fatalf("ClearColor = %v", got)
	}
	defaultCamera := wenyi.DefaultCamera()
	requireStatus(t, view.SetCamera(defaultCamera), wenyi.StatusOK)
	if got, _ := view.Camera(); got != defaultCamera {
		t.Fatalf("Camera = %+v", got)
	}
	if got, err := view.QueryCamera(); err != nil || got != defaultCamera {
		t.Fatalf("QueryCamera = %+v, %v", got, err)
	}
	requireStatus(t, view.SetMSAA(2), wenyi.StatusInvalidArgument)
	requireStatus(t, view.SetRenderScale(0), wenyi.StatusInvalidArgument)
	requireStatus(t, view.Repaint(), wenyi.StatusOK)

	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if bounds, err := view.ViewBounds(); err != nil || bounds.W != 300 || bounds.H != 200 {
		t.Fatalf("ViewBounds = %+v, %v, want 300x200 after committed layout", bounds, err)
	}
	snap, err := win.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	node := snap.FindByDebugName("scene.view")
	if node == nil || node.Kind != "view3d" || node.TypeID != view3DTypeID {
		t.Fatalf("view tree node = %+v", node)
	}
	tree := readTree(t, win)
	requireDebugNames(t, tree, "scene.view")

	// Default debug name and custom namespace.
	def := kit.View3D(col, fluent.Width(100), fluent.Height(80))
	if def.Element().Err() != nil || def.Element().DebugName() != "fluent.view3d" {
		t.Fatalf("default View3D debug=%q err=%v", def.Element().DebugName(), def.Element().Err())
	}
	acme := fluent.New(fluent.WithNamespace("acme"))
	if err := app.Use(acme); err != nil {
		t.Fatalf("install acme: %v", err)
	}
	acmeView := acme.View3D(col, fluent.Width(100), fluent.Height(80))
	if acmeView.Element().Err() != nil || acmeView.Element().DebugName() != "acme.view3d" {
		t.Fatalf("acme View3D debug=%q err=%v", acmeView.Element().DebugName(), acmeView.Element().Err())
	}

	// Registry value/pointer/nil options and unsupported option rejection.
	camera.Position = [3]float32{1, 2, 5}
	reg, err := app.CreateComponent("fluent.view3d", col, &fluent.View3DProps{
		Width: 140, Height: 100,
		Camera:       camera,
		ClearColor:   clear,
		MSAA:         1,
		DisableDepth: true, DisablePicking: true,
		RenderScale: 0.5,
		Continuous:  true,
		DebugName:   "registry.view3d",
	})
	if err != nil {
		t.Fatalf("CreateComponent fluent.view3d: %v", err)
	}
	if reg == nil || !reg.Valid() || reg.Err() != nil || reg.TypeID() != view3DTypeID ||
		reg.DebugName() != "registry.view3d" {
		t.Fatalf("registry View3D = %+v err=%v", reg, err)
	}
	if got, err := reg.Camera(); err != nil || got != camera {
		t.Fatalf("registry camera = %+v, %v", got, err)
	}
	if got, err := reg.ClearColor(); err != nil || got != clear {
		t.Fatalf("registry clear = %v, %v", got, err)
	}
	if got, _ := reg.MSAA(); got != 1 {
		t.Fatalf("registry MSAA = %d", got)
	}
	if got, _ := reg.Depth(); got {
		t.Fatal("registry depth = true, want false")
	}
	if got, _ := reg.Picking(); got {
		t.Fatal("registry picking = true, want false")
	}
	if got, _ := reg.RenderScale(); got != 0.5 {
		t.Fatalf("registry render scale = %v", got)
	}
	if got, _ := reg.Continuous(); !got {
		t.Fatal("registry continuous = false")
	}
	regNil, err := app.CreateComponent("fluent.view3d", col, nil)
	if err != nil {
		t.Fatalf("CreateComponent fluent.view3d nil: %v", err)
	}
	if regNil == nil || !regNil.Valid() || regNil.DebugName() != "fluent.view3d" {
		t.Fatalf("registry nil View3D = %+v err=%v", regNil, err)
	}
	if _, err := app.CreateComponent("fluent.view3d", col, "bad"); err == nil ||
		!strings.Contains(err.Error(), "unsupported options type") {
		t.Fatalf("unsupported View3D options error = %v", err)
	}

	// Invalid parent is recorded through the public Element error and wrapper
	// methods return structured invalid-handle errors.
	bad := kit.View3D(nil, fluent.Width(100), fluent.Height(80))
	if bad == nil || bad.Element() == nil || bad.Element().Err() == nil || bad.Element().Valid() {
		t.Fatalf("Kit.View3D(nil) = %v err=%v valid=%v", bad, bad.Element().Err(), bad.Element().Valid())
	}
	requireStatus(t, bad.Element().Err(), wenyi.StatusInvalidHandle)
	requireStatus(t, bad.SetCamera(wenyi.DefaultCamera()), wenyi.StatusInvalidHandle)
	if _, err := bad.PickAt(0, 0); err == nil {
		t.Fatal("invalid View3D PickAt should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := bad.NewMesh(fluentCubeMesh()); err == nil {
		t.Fatal("invalid View3D NewMesh should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	var nilView *fluent.View3D
	if nilView.Element() != nil {
		t.Fatal("nil View3D.Element should be nil")
	}
	requireStatus(t, nilView.SetCamera(wenyi.DefaultCamera()), wenyi.StatusInvalidHandle)
}

func TestFluentView3DRenderPickEventsAndResources(t *testing.T) {
	app := newTestApp(t, 800, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("install: %v", err)
	}
	win := newTestWindow(t, app, 800, 600)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8))

	camera := wenyi.DefaultCamera()
	camera.Position = [3]float32{0, 0.25, 3.2}
	camera.FovYDegrees = 42
	clear := wenyi.RGB(10, 34, 68)
	cameraEvents, transformEvents, pickEvents := 0, 0, 0
	var lastTransform uint64
	var lastPick uint64
	lastPickIndex := -99
	view := kit.View3D(col,
		fluent.Width(320), fluent.Height(240),
		fluent.View3DClearColor(clear),
		fluent.View3DCamera(camera),
		fluent.OnView3DCameraChanged(func() { cameraEvents++ }),
		fluent.OnView3DTransformChanged(func(instance uint64) {
			transformEvents++
			lastTransform = instance
		}),
		fluent.OnView3DPicked(func(instance uint64, index int) {
			pickEvents++
			lastPick = instance
			lastPickIndex = index
		}),
		fluent.DebugName("scene.render"),
	)
	if view.Element().Err() != nil {
		t.Fatalf("Kit.View3D: %v", view.Element().Err())
	}

	// Resource helpers forward to the public wenyi App resource API.
	mesh, err := view.NewMesh(fluentCubeMesh())
	if err != nil {
		t.Fatalf("View3D.NewMesh: %v", err)
	}
	defer mesh.Destroy()
	material, err := view.NewMaterial(wenyi.MaterialDesc{
		Model:         wenyi.MaterialLambert,
		BaseColor:     wenyi.RGBA(235, 128, 48, 255),
		CullBackfaces: false,
	})
	if err != nil {
		t.Fatalf("View3D.NewMaterial: %v", err)
	}
	defer material.Destroy()
	transform := fluentRotationTransform(32, -20, 1.25)
	instance, err := view.AddMeshInstance(mesh, material, transform)
	if err != nil {
		t.Fatalf("View3D.AddMeshInstance: %v", err)
	}
	if !instance.Valid() || instance.Handle() == 0 {
		t.Fatalf("instance invalid: %v/%d", instance.Valid(), instance.Handle())
	}
	if count, err := view.InstanceCount(); err != nil || count != 1 {
		t.Fatalf("InstanceCount = %d, %v, want 1", count, err)
	}
	if last, err := view.LastInstance(); err != nil || last != instance.Handle() {
		t.Fatalf("LastInstance = %d, %v, want %d", last, err, instance.Handle())
	}

	// Instance helpers and event payloads.
	newCamera := camera
	newCamera.Position[2] = 3.4
	if err := view.SetCamera(newCamera); err != nil {
		t.Fatalf("SetCamera: %v", err)
	}
	if cameraEvents != 1 {
		t.Fatalf("camera events = %d, want 1", cameraEvents)
	}
	updated := fluentRotationTransform(10, 5, 1.2)
	if err := view.SetInstanceTransform(instance, updated); err != nil {
		t.Fatalf("SetInstanceTransform: %v", err)
	}
	if transformEvents != 1 || lastTransform != instance.Handle() {
		t.Fatalf("transform events = %d last=%d, want 1/%d", transformEvents, lastTransform, instance.Handle())
	}
	if got, err := instance.Transform(); err != nil || got != updated {
		t.Fatalf("instance transform = %v, %v", got, err)
	}

	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	rect := layoutOf(t, view.Element())
	if rect.W != 320 || rect.H != 240 {
		t.Fatalf("view layout = %+v, want 320x240", rect)
	}

	// Headless software rendering paints the clear color and the mesh.
	img := capture(t, win)
	corner := img.at(int(rect.X)+3, int(rect.Y)+3)
	if !colorNear(corner, clear, 1) {
		t.Fatalf("corner pixel = %+v, want clear %+v", corner, clear)
	}
	center := img.at(int(rect.X)+160, int(rect.Y)+120)
	if colorNear(center, clear, 20) {
		t.Fatalf("center pixel %+v did not render mesh over clear %+v", center, clear)
	}
	covered := 0
	for y := int(rect.Y); y < int(rect.Y+rect.H); y++ {
		for x := int(rect.X); x < int(rect.X+rect.W); x++ {
			if !colorNear(img.at(x, y), clear, 0) {
				covered++
			}
		}
	}
	if covered < 4000 {
		t.Fatalf("View3D mesh covered %d pixels, want >= 4000", covered)
	}

	// Picking queries/actions and picked events.
	pick, err := view.PickAt(160, 120)
	if err != nil {
		t.Fatalf("PickAt: %v", err)
	}
	if !pick.Hit || pick.Instance != instance.Handle() || pick.InstanceIndex != 0 ||
		pick.InstanceID != 1 || pick.Depth < 0 || pick.Depth > 1 ||
		pick.Distance <= 1 || pick.Distance >= 10 {
		t.Fatalf("center pick = %+v", pick)
	}
	if pickEvents != 0 {
		t.Fatalf("read-only PickAt emitted %d events", pickEvents)
	}
	miss, err := view.PickAt(2, 2)
	if err != nil || miss.Hit || miss.Instance != 0 {
		t.Fatalf("miss pick = %+v, %v", miss, err)
	}
	hitHandle, err := view.PickInstanceAt(160, 120)
	if err != nil || hitHandle != instance.Handle() {
		t.Fatalf("PickInstanceAt = %#x, %v, want %#x", hitHandle, err, instance.Handle())
	}
	if pickEvents != 1 || lastPick != instance.Handle() || lastPickIndex != 0 {
		t.Fatalf("picked event count=%d instance=%#x index=%d", pickEvents, lastPick, lastPickIndex)
	}
	missHandle, err := view.PickInstanceAt(2, 2)
	if err != nil || missHandle != 0 {
		t.Fatalf("PickInstanceAt miss = %#x, %v", missHandle, err)
	}
	if pickEvents != 2 || lastPick != 0 || lastPickIndex != -1 {
		t.Fatalf("miss picked event count=%d instance=%#x index=%d", pickEvents, lastPick, lastPickIndex)
	}
	bounds, err := view.ViewBounds()
	if err != nil || bounds.W != 320 || bounds.H != 240 {
		t.Fatalf("ViewBounds = %+v, %v", bounds, err)
	}

	// Wrapper instance removal/clear helpers and invalid handles.
	if err := view.RemoveInstance(instance); err != nil {
		t.Fatalf("RemoveInstance: %v", err)
	}
	if count, _ := view.InstanceCount(); count != 0 {
		t.Fatalf("InstanceCount after remove = %d", count)
	}
	requireStatus(t, view.RemoveInstanceHandle(0xDEADBEEF), wenyi.StatusInvalidHandle)
	requireStatus(t, view.AddInstanceHandle(0xDEADBEEF), wenyi.StatusInvalidHandle)
	requireStatus(t, view.AddInstance(instance), wenyi.StatusOK)
	if err := view.ClearInstances(); err != nil {
		t.Fatalf("ClearInstances: %v", err)
	}
	if count, _ := view.InstanceCount(); count != 0 {
		t.Fatalf("InstanceCount after clear = %d", count)
	}
	if err := view.AddInstance(instance); err != nil {
		t.Fatalf("re-add instance: %v", err)
	}
	if err := view.SetInstance(nil); err != nil {
		t.Fatalf("SetInstance(nil): %v", err)
	}

	// Wrapper subscription helper after creation.
	var postPick int
	sub, err := view.OnPicked(func(instance uint64, index int) {
		if instance == 0 && index == -1 {
			postPick++
		}
	})
	if err != nil {
		t.Fatalf("OnPicked: %v", err)
	}
	defer sub.Close()
	if _, err := view.PickInstanceAt(2, 2); err != nil {
		t.Fatalf("post-subscribe miss pick: %v", err)
	}
	if postPick != 1 {
		t.Fatalf("post-creation picked callback count = %d, want 1", postPick)
	}
}
