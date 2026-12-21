// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// View3DProps configures k.View3D and the registered "<namespace>.view3d"
// factory. All options are explicit local values for this viewport; there is
// no theme, ambient palette or package-global state. Zero MSAA, RenderScale
// and ClearColor keep the native defaults (4x, 1.0 and transparent).
type View3DProps struct {
	// Layout. The host defaults to a 320x240 viewport when Width/Height are
	// zero.
	Width     float32
	Height    float32
	MinWidth  float32
	MinHeight float32
	Grow      bool
	Padding   float32

	// Camera and rendering options. A zero Camera uses wenyi.DefaultCamera().
	Camera         wenyi.Camera
	ClearColor     wenyi.Color
	MSAA           int
	DisableDepth   bool
	DisablePicking bool
	RenderScale    float32
	Continuous     bool

	// Coarse View3D event callbacks.
	OnCameraChanged    func()
	OnTransformChanged func(instance uint64)
	OnPicked           func(instance uint64, index int)

	// DebugName overrides the component root debug name.
	DebugName string

	paddingBox paddingOption
	paddingSet bool
}

// View3DOption configures k.View3D.
type View3DOption interface{ applyView3D(*View3DProps) }

type view3DOptionFunc func(*View3DProps)

func (f view3DOptionFunc) applyView3D(p *View3DProps) { f(p) }

// View3DCamera sets the initial perspective/orthographic camera. Use
// wenyi.DefaultCamera() as a starting point; zero keeps that default.
func View3DCamera(camera wenyi.Camera) View3DOption {
	return view3DOptionFunc(func(p *View3DProps) { p.Camera = camera })
}

// View3DClearColor sets the explicit local viewport clear color. A zero alpha
// keeps the native transparent clear (or use Background as an alias).
func View3DClearColor(color wenyi.Color) View3DOption {
	return view3DOptionFunc(func(p *View3DProps) { p.ClearColor = color })
}

// View3DMSAA sets the MSAA sample count (native accepts 1 or 4; zero leaves
// the native default of 4).
func View3DMSAA(samples int) View3DOption {
	return view3DOptionFunc(func(p *View3DProps) { p.MSAA = samples })
}

// View3DDepth enables or disables depth testing (default enabled).
func View3DDepth(enabled bool) View3DOption {
	return view3DOptionFunc(func(p *View3DProps) { p.DisableDepth = !enabled })
}

// View3DPicking enables or disables pointer/pick processing (default enabled).
func View3DPicking(enabled bool) View3DOption {
	return view3DOptionFunc(func(p *View3DProps) { p.DisablePicking = !enabled })
}

// View3DRenderScale sets the render scale in the native [0.1, 4.0] range; zero
// leaves the native default of 1.0.
func View3DRenderScale(scale float32) View3DOption {
	return view3DOptionFunc(func(p *View3DProps) { p.RenderScale = scale })
}

// View3DContinuous enables continuous frame requests until disabled (default
// disabled).
func View3DContinuous(enabled bool) View3DOption {
	return view3DOptionFunc(func(p *View3DProps) { p.Continuous = enabled })
}

// OnView3DCameraChanged registers a callback for camera changes.
func OnView3DCameraChanged(fn func()) View3DOption {
	return view3DOptionFunc(func(p *View3DProps) { p.OnCameraChanged = fn })
}

// OnView3DTransformChanged registers a callback for instance transform action
// changes and receives the affected instance handle.
func OnView3DTransformChanged(fn func(instance uint64)) View3DOption {
	return view3DOptionFunc(func(p *View3DProps) { p.OnTransformChanged = fn })
}

// OnView3DPicked registers a callback for pick events and receives the hit
// instance handle (0 on a miss) and zero-based instance slot (-1 on a miss).
func OnView3DPicked(fn func(instance uint64, index int)) View3DOption {
	return view3DOptionFunc(func(p *View3DProps) { p.OnPicked = fn })
}

var (
	_ View3DOption = debugNameOption("")
	_ View3DOption = widthOption(0)
	_ View3DOption = heightOption(0)
	_ View3DOption = minWidthOption(0)
	_ View3DOption = minHeightOption(0)
	_ View3DOption = growOption(false)
	_ View3DOption = paddingOption{}
	_ View3DOption = backgroundOption(wenyi.Color{})
)

// View3D is a typed Fluent wrapper around the public wenyi View3D component
// (type 26). Feature state, picking, layout and painting stay in the native
// component; this wrapper forwards typed calls and exposes the owning public
// resource helpers.
type View3D struct {
	el *wenyi.Element
}

// Element returns the underlying public wenyi View3D element.
func (v *View3D) Element() *wenyi.Element {
	if v == nil {
		return nil
	}
	return v.el
}

func (v *View3D) invalid(op string) error {
	return &wenyi.Error{
		Op:      op,
		Status:  wenyi.StatusInvalidHandle,
		Message: "fluent view3d is not initialized",
	}
}

func (v *View3D) element(op string) (*wenyi.Element, error) {
	if v == nil || v.el == nil {
		return nil, v.invalid(op)
	}
	return v.el, nil
}

func (k *Kit) buildView3D(parent *wenyi.Element, props View3DProps) *View3D {
	width := props.Width
	if width <= 0 {
		width = 320
	}
	height := props.Height
	if height <= 0 {
		height = 240
	}
	base := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Width(width).
		Height(height).
		FlexShrink(0)
	if props.MinWidth > 0 {
		base = base.MinWidth(props.MinWidth)
	}
	if props.MinHeight > 0 {
		base = base.MinHeight(props.MinHeight)
	}
	if props.Grow {
		base = base.FlexGrow(1).FlexShrink(1)
	}
	if props.paddingSet {
		base = base.PaddingTRBL(props.paddingBox.top, props.paddingBox.right,
			props.paddingBox.bottom, props.paddingBox.left)
	} else if props.Padding > 0 {
		base = base.Padding(props.Padding)
	}
	debugRoot := componentDebugName(k, "view3d", props.DebugName)
	el := wenyi.NewView3D(parent, base)
	setElementDebugName(el, debugRoot)
	view := &View3D{el: el}
	if el == nil || !el.Valid() || el.Err() != nil {
		return view
	}
	camera := props.Camera
	if camera == (wenyi.Camera{}) {
		camera = wenyi.DefaultCamera()
	}
	_ = el.SetCamera(camera)
	if props.ClearColor != (wenyi.Color{}) {
		_ = el.SetClearColor(props.ClearColor)
	}
	if props.MSAA > 0 {
		_ = el.SetMSAA(props.MSAA)
	}
	if props.DisableDepth {
		_ = el.SetDepth(false)
	}
	if props.DisablePicking {
		_ = el.SetPicking(false)
	}
	if props.RenderScale > 0 {
		_ = el.SetRenderScale(props.RenderScale)
	}
	if props.Continuous {
		_ = el.SetContinuous(true)
	}
	if props.OnCameraChanged != nil {
		_, _ = el.OnView3DCameraChanged(props.OnCameraChanged)
	}
	if props.OnTransformChanged != nil {
		_, _ = el.OnView3DTransformChanged(props.OnTransformChanged)
	}
	if props.OnPicked != nil {
		_, _ = el.OnView3DPicked(props.OnPicked)
	}
	return view
}

// View3D builds a Fluent-styled viewport over the public wenyi View3D
// component (type 26). The native library owns the 3D view node, camera,
// resources, picking, layout, accessibility and software/GPU painting; the kit
// only maps explicit local options, default host geometry (320x240) and
// callbacks, and returns a typed wrapper for properties, actions, queries,
// events and resource helpers.
func (k *Kit) View3D(parent *wenyi.Element, opts ...View3DOption) *View3D {
	props := View3DProps{}
	for _, opt := range opts {
		if opt != nil {
			opt.applyView3D(&props)
		}
	}
	return k.buildView3D(parent, props)
}

// SetCamera replaces the camera through WY_PROP_CAMERA/WY_ACTION_CAMERA_SET.
func (v *View3D) SetCamera(camera wenyi.Camera) error {
	el, err := v.element("fluent.View3D.SetCamera")
	if err != nil {
		return err
	}
	return el.SetCamera(camera)
}

// Camera returns the current camera property.
func (v *View3D) Camera() (wenyi.Camera, error) {
	el, err := v.element("fluent.View3D.Camera")
	if err != nil {
		return wenyi.Camera{}, err
	}
	return el.Camera()
}

// SetClearColor sets WY_PROP_CLEAR_COLOR.
func (v *View3D) SetClearColor(color wenyi.Color) error {
	el, err := v.element("fluent.View3D.SetClearColor")
	if err != nil {
		return err
	}
	return el.SetClearColor(color)
}

// ClearColor returns WY_PROP_CLEAR_COLOR.
func (v *View3D) ClearColor() (wenyi.Color, error) {
	el, err := v.element("fluent.View3D.ClearColor")
	if err != nil {
		return wenyi.Color{}, err
	}
	return el.ClearColor()
}

// SetMSAA sets WY_PROP_MSAA (native accepts 1 or 4).
func (v *View3D) SetMSAA(samples int) error {
	el, err := v.element("fluent.View3D.SetMSAA")
	if err != nil {
		return err
	}
	return el.SetMSAA(samples)
}

// MSAA returns WY_PROP_MSAA.
func (v *View3D) MSAA() (int, error) {
	el, err := v.element("fluent.View3D.MSAA")
	if err != nil {
		return 0, err
	}
	return el.MSAA()
}

// SetDepth enables or disables depth testing.
func (v *View3D) SetDepth(enabled bool) error {
	el, err := v.element("fluent.View3D.SetDepth")
	if err != nil {
		return err
	}
	return el.SetDepth(enabled)
}

// Depth returns WY_PROP_DEPTH.
func (v *View3D) Depth() (bool, error) {
	el, err := v.element("fluent.View3D.Depth")
	if err != nil {
		return false, err
	}
	return el.Depth()
}

// SetPicking enables or disables pointer/pick processing.
func (v *View3D) SetPicking(enabled bool) error {
	el, err := v.element("fluent.View3D.SetPicking")
	if err != nil {
		return err
	}
	return el.SetPicking(enabled)
}

// Picking returns WY_PROP_PICKING.
func (v *View3D) Picking() (bool, error) {
	el, err := v.element("fluent.View3D.Picking")
	if err != nil {
		return false, err
	}
	return el.Picking()
}

// SetRenderScale sets WY_PROP_RENDER_SCALE.
func (v *View3D) SetRenderScale(scale float32) error {
	el, err := v.element("fluent.View3D.SetRenderScale")
	if err != nil {
		return err
	}
	return el.SetRenderScale(scale)
}

// RenderScale returns WY_PROP_RENDER_SCALE.
func (v *View3D) RenderScale() (float32, error) {
	el, err := v.element("fluent.View3D.RenderScale")
	if err != nil {
		return 0, err
	}
	return el.RenderScale()
}

// SetContinuous enables or disables continuous frame requests.
func (v *View3D) SetContinuous(enabled bool) error {
	el, err := v.element("fluent.View3D.SetContinuous")
	if err != nil {
		return err
	}
	return el.SetContinuous(enabled)
}

// Continuous returns WY_PROP_CONTINUOUS.
func (v *View3D) Continuous() (bool, error) {
	el, err := v.element("fluent.View3D.Continuous")
	if err != nil {
		return false, err
	}
	return el.Continuous()
}

// InstanceCount returns the number of attached view instances.
func (v *View3D) InstanceCount() (int64, error) {
	el, err := v.element("fluent.View3D.InstanceCount")
	if err != nil {
		return 0, err
	}
	return el.InstanceCount()
}

// LastInstance returns the most recently added instance handle, or 0.
func (v *View3D) LastInstance() (uint64, error) {
	el, err := v.element("fluent.View3D.LastInstance")
	if err != nil {
		return 0, err
	}
	return el.LastInstance()
}

// AddInstance attaches a live public wenyi instance resource to this view.
func (v *View3D) AddInstance(instance *wenyi.Instance) error {
	el, err := v.element("fluent.View3D.AddInstance")
	if err != nil {
		return err
	}
	return el.AddInstance(instance)
}

// AddInstanceHandle attaches a raw wy_instance handle to this view.
func (v *View3D) AddInstanceHandle(handle uint64) error {
	el, err := v.element("fluent.View3D.AddInstanceHandle")
	if err != nil {
		return err
	}
	return el.AddInstanceHandle(handle)
}

// RemoveInstance detaches a live public wenyi instance resource.
func (v *View3D) RemoveInstance(instance *wenyi.Instance) error {
	el, err := v.element("fluent.View3D.RemoveInstance")
	if err != nil {
		return err
	}
	return el.RemoveInstance(instance)
}

// RemoveInstanceHandle detaches a raw wy_instance handle.
func (v *View3D) RemoveInstanceHandle(handle uint64) error {
	el, err := v.element("fluent.View3D.RemoveInstanceHandle")
	if err != nil {
		return err
	}
	return el.RemoveInstanceHandle(handle)
}

// ClearInstances removes all attached instances.
func (v *View3D) ClearInstances() error {
	el, err := v.element("fluent.View3D.ClearInstances")
	if err != nil {
		return err
	}
	return el.ClearInstances()
}

// SetInstance appends an instance (or clears when nil).
func (v *View3D) SetInstance(instance *wenyi.Instance) error {
	el, err := v.element("fluent.View3D.SetInstance")
	if err != nil {
		return err
	}
	return el.SetInstance(instance)
}

// SetInstanceHandle appends a raw instance handle, or clears when 0.
func (v *View3D) SetInstanceHandle(handle uint64) error {
	el, err := v.element("fluent.View3D.SetInstanceHandle")
	if err != nil {
		return err
	}
	return el.SetInstanceHandle(handle)
}

// SetInstanceTransform sets an attached instance transform and emits the
// transform-changed event.
func (v *View3D) SetInstanceTransform(instance *wenyi.Instance, transform [16]float32) error {
	el, err := v.element("fluent.View3D.SetInstanceTransform")
	if err != nil {
		return err
	}
	return el.SetInstanceTransform(instance, transform)
}

// Repaint requests a repaint on the next commit.
func (v *View3D) Repaint() error {
	el, err := v.element("fluent.View3D.Repaint")
	if err != nil {
		return err
	}
	return el.Repaint()
}

// PickAt performs a read-only triangle pick in viewport-local logical units.
func (v *View3D) PickAt(x, y float32) (wenyi.View3DPick, error) {
	el, err := v.element("fluent.View3D.PickAt")
	if err != nil {
		return wenyi.View3DPick{}, err
	}
	return el.PickAt(x, y)
}

// PickInstanceAt invokes the pick action and returns the hit instance handle
// (0 on a miss) while emitting the picked event.
func (v *View3D) PickInstanceAt(x, y float32) (uint64, error) {
	el, err := v.element("fluent.View3D.PickInstanceAt")
	if err != nil {
		return 0, err
	}
	return el.PickInstanceAt(x, y)
}

// QueryCamera returns the camera query record.
func (v *View3D) QueryCamera() (wenyi.Camera, error) {
	el, err := v.element("fluent.View3D.QueryCamera")
	if err != nil {
		return wenyi.Camera{}, err
	}
	return el.QueryCamera()
}

// ViewBounds returns the viewport layout bounds query.
func (v *View3D) ViewBounds() (wenyi.Rect, error) {
	el, err := v.element("fluent.View3D.ViewBounds")
	if err != nil {
		return wenyi.Rect{}, err
	}
	return el.ViewBounds()
}

// View3DCaps returns the implemented View3D capability mask query.
func (v *View3D) View3DCaps() (uint64, error) {
	el, err := v.element("fluent.View3D.View3DCaps")
	if err != nil {
		return 0, err
	}
	return el.View3DCaps()
}

// NewMesh creates an app-shared mesh through the owning App's public wenyi
// resource API. The caller owns the returned resource and destroys it.
func (v *View3D) NewMesh(desc wenyi.MeshDesc) (*wenyi.Mesh, error) {
	el, err := v.element("fluent.View3D.NewMesh")
	if err != nil {
		return nil, err
	}
	app := el.App()
	if app == nil {
		return nil, v.invalid("fluent.View3D.NewMesh")
	}
	return app.NewMesh(desc)
}

// NewMaterial creates an app-shared material through the owning App's public
// wenyi resource API. The caller owns the returned resource.
func (v *View3D) NewMaterial(desc wenyi.MaterialDesc) (*wenyi.Material, error) {
	el, err := v.element("fluent.View3D.NewMaterial")
	if err != nil {
		return nil, err
	}
	app := el.App()
	if app == nil {
		return nil, v.invalid("fluent.View3D.NewMaterial")
	}
	return app.NewMaterial(desc)
}

// NewInstance creates an app-shared instance through the owning App's public
// wenyi resource API. The caller owns the returned resource.
func (v *View3D) NewInstance(desc wenyi.InstanceDesc) (*wenyi.Instance, error) {
	el, err := v.element("fluent.View3D.NewInstance")
	if err != nil {
		return nil, err
	}
	app := el.App()
	if app == nil {
		return nil, v.invalid("fluent.View3D.NewInstance")
	}
	return app.NewInstance(desc)
}

// AddMeshInstance creates a wenyi instance from public mesh/material resources
// and attaches it to the view in one call. On attachment failure the newly
// created instance is destroyed; the caller still owns the mesh and material.
func (v *View3D) AddMeshInstance(mesh *wenyi.Mesh, material *wenyi.Material, transform [16]float32) (*wenyi.Instance, error) {
	const op = "fluent.View3D.AddMeshInstance"
	el, err := v.element(op)
	if err != nil {
		return nil, err
	}
	app := el.App()
	if app == nil {
		return nil, v.invalid(op)
	}
	var meshHandle, materialHandle uint64
	if mesh != nil {
		meshHandle = mesh.Handle()
	}
	if material != nil {
		materialHandle = material.Handle()
	}
	instance, err := app.NewInstance(wenyi.InstanceDesc{
		Mesh: meshHandle, Material: materialHandle, Transform: transform,
	})
	if err != nil {
		return nil, err
	}
	if err := el.AddInstance(instance); err != nil {
		_ = instance.Destroy()
		return nil, err
	}
	return instance, nil
}

// OnCameraChanged subscribes to camera-changed events on this view.
func (v *View3D) OnCameraChanged(fn func()) (*wenyi.Subscription, error) {
	el, err := v.element("fluent.View3D.OnCameraChanged")
	if err != nil {
		return nil, err
	}
	return el.OnView3DCameraChanged(fn)
}

// OnTransformChanged subscribes to transform-changed events on this view.
func (v *View3D) OnTransformChanged(fn func(instance uint64)) (*wenyi.Subscription, error) {
	el, err := v.element("fluent.View3D.OnTransformChanged")
	if err != nil {
		return nil, err
	}
	return el.OnView3DTransformChanged(fn)
}

// OnPicked subscribes to picked events on this view.
func (v *View3D) OnPicked(fn func(instance uint64, index int)) (*wenyi.Subscription, error) {
	el, err := v.element("fluent.View3D.OnPicked")
	if err != nil {
		return nil, err
	}
	return el.OnView3DPicked(fn)
}
