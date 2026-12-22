// SPDX-License-Identifier: Apache-2.0

package fluent

// This file is the Fluent runtime composition layer: definitions registered
// through wenyi.Runtime.Components().RegisterDefinition, coarse instance
// helpers, native Store property bindings, batch prop updates, keyed child
// reconciliation and owner-thread lifecycle bookkeeping. It is a thin consumer
// of the go-wenyi application runtime; it owns no state graph, router, page
// stack, scheduler or per-frame synchronization loop.

import (
	"errors"
	"fmt"
	"hash/fnv"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// RuntimeComponent names one Fluent component definition registered on the
// wenyi application runtime. The definition names are "<namespace>.<suffix>"
// in the runtime component-definition table (separate from the legacy
// App.RegisterComponent scene factory table used by Kit.Install).
type RuntimeComponent string

const (
	RuntimeText        RuntimeComponent = "text"
	RuntimeButton      RuntimeComponent = "button"
	RuntimeIconButton  RuntimeComponent = "iconbutton"
	RuntimeTextBox     RuntimeComponent = "textbox"
	RuntimeTextArea    RuntimeComponent = "textarea"
	RuntimeCheckbox    RuntimeComponent = "checkbox"
	RuntimeRadio       RuntimeComponent = "radio"
	RuntimeSwitch      RuntimeComponent = "switch"
	RuntimeToggle      RuntimeComponent = "toggle"
	RuntimeSlider      RuntimeComponent = "slider"
	RuntimeProgressBar RuntimeComponent = "progressbar"
	RuntimeSpinner     RuntimeComponent = "spinner"
	RuntimeBadge       RuntimeComponent = "badge"
	RuntimeDivider     RuntimeComponent = "divider"
	RuntimeCard        RuntimeComponent = "card"
	RuntimeSurface     RuntimeComponent = "surface"
	RuntimeRow         RuntimeComponent = "row"
	RuntimeColumn      RuntimeComponent = "column"
	RuntimeField       RuntimeComponent = "field"
	RuntimeInfoBar     RuntimeComponent = "infobar"
	RuntimeTabs        RuntimeComponent = "tabs"
	RuntimeDialog      RuntimeComponent = "dialog"
	RuntimeTooltip     RuntimeComponent = "tooltip"
)

// Stable runtime component prop keys. Each definition validates the listed
// keys and kinds through its ComponentDefDesc props schema; helpers in this
// package encode the same keys from typed Fluent props. Keys never carry Go
// callbacks: callbacks live in RuntimeHandlers and are invoked as coarse
// native events.
const (
	RuntimePropText          uint64 = 1
	RuntimePropLabel         uint64 = 2
	RuntimePropRole          uint64 = 3
	RuntimePropColor         uint64 = 4
	RuntimePropWrap          uint64 = 5
	RuntimePropAlign         uint64 = 6
	RuntimePropWidth         uint64 = 7
	RuntimePropGrow          uint64 = 8
	RuntimePropAppearance    uint64 = 9
	RuntimePropSize          uint64 = 10
	RuntimePropIcon          uint64 = 11
	RuntimePropMinWidth      uint64 = 12
	RuntimePropMaxWidth      uint64 = 13
	RuntimePropHeight        uint64 = 14
	RuntimePropDisabled      uint64 = 15
	RuntimePropPlaceholder   uint64 = 16
	RuntimePropValue         uint64 = 17
	RuntimePropReadOnly      uint64 = 18
	RuntimePropInvalid       uint64 = 19
	RuntimePropChecked       uint64 = 20
	RuntimePropIndeterminate uint64 = 21
	RuntimePropSurface       uint64 = 22
	RuntimePropGroup         uint64 = 23
	RuntimePropMin           uint64 = 24
	RuntimePropMax           uint64 = 25
	RuntimePropStep          uint64 = 26
	RuntimePropProgress      uint64 = 27
	RuntimePropVertical      uint64 = 28
	RuntimePropTone          uint64 = 29
	RuntimePropThickness     uint64 = 30
	RuntimePropMinHeight     uint64 = 31
	RuntimePropMaxHeight     uint64 = 32
	RuntimePropInverted      uint64 = 33
	RuntimePropShape         uint64 = 34
	RuntimePropPadding       uint64 = 35
	RuntimePropGap           uint64 = 36
	RuntimePropElevation     uint64 = 37
	RuntimePropInteractive   uint64 = 38
	RuntimePropSelected      uint64 = 39
	RuntimePropBackground    uint64 = 40
	RuntimePropRadius        uint64 = 41
	RuntimePropBorderWidth   uint64 = 42
	RuntimePropBorderColor   uint64 = 43
	RuntimePropAlignItems    uint64 = 44
	RuntimePropJustify       uint64 = 45
	RuntimePropRequired      uint64 = 46
	RuntimePropHint          uint64 = 47
	RuntimePropError         uint64 = 48
	RuntimePropTitle         uint64 = 49
	RuntimePropMessage       uint64 = 50
	RuntimePropDismissible   uint64 = 51
	RuntimePropOpen          uint64 = 52
	RuntimePropHideConfirm   uint64 = 53
	RuntimePropHideCancel    uint64 = 54
	RuntimePropConfirmLabel  uint64 = 55
	RuntimePropCancelLabel   uint64 = 56
	RuntimePropDelayMS       uint64 = 57
	RuntimePropExtent        uint64 = 58
	RuntimePropInset         uint64 = 59
	RuntimePropSelectedTab   uint64 = 60
	RuntimePropAlignStart    uint64 = 61
	// RuntimePropDebugName overrides a component root's debug name.
	RuntimePropDebugName uint64 = 62

	// RuntimePropLeadingIcon and RuntimePropTrailingIcon reserve input icon
	// slots; RuntimePropClearButton/ ClearLabel configure the conditional
	// clear action; RuntimePropTrailingActionIcon/TrailingActionLabel add a
	// trailing action button; RuntimePropRTL swaps slot sides.
	RuntimePropLeadingIcon         uint64 = 64
	RuntimePropTrailingIcon        uint64 = 65
	RuntimePropClearButton         uint64 = 66
	RuntimePropClearLabel          uint64 = 67
	RuntimePropTrailingActionIcon  uint64 = 68
	RuntimePropTrailingActionLabel uint64 = 69
	RuntimePropRTL                 uint64 = 70
	// RuntimePropSelectable opts Text into read-only selection/copy mode.
	RuntimePropSelectable uint64 = 63
)

// Component-local state keys declared by runtime definitions.
const (
	// RuntimeStateTabIndex is the Tabs definition's local selected index.
	RuntimeStateTabIndex uint64 = 1
	// RuntimeStateDialogOpen is the Dialog definition's observed open state.
	RuntimeStateDialogOpen uint64 = 2
)

// Slot keys declared by runtime definitions.
const (
	RuntimeSlotHeader  uint64 = 1
	RuntimeSlotBody    uint64 = 2
	RuntimeSlotFooter  uint64 = 3
	RuntimeSlotActions uint64 = 4
)

// RuntimeContextDialog is provided (true) by a RuntimeDialog instance and may
// be required by descendant component definitions that need to know they are
// hosted inside a modal dialog. It is structural context, not a theme token.
const RuntimeContextDialog uint64 = 0x0F1D1A106

// RuntimeHandlers holds coarse callbacks and build-time configuration for one
// runtime component instance. Callback fields are read dynamically on native
// events; configuration fields (Tabs, Control, DialogBody, Anchor) are
// snapshotted when the component builds, so call RequestRebuild after changing
// them with SetHandlers.
type RuntimeHandlers struct {
	OnClick          func(*wenyi.Element)
	OnChange         func(bool)
	OnTextChange     func(string)
	OnValueChange    func(float64)
	OnTabSelect      func(int)
	OnTabsReady      func(*TabsController)
	OnDismiss        func(*wenyi.Element)
	OnConfirm        func(*wenyi.Element)
	OnCancel         func(*wenyi.Element)
	OnTrailingAction func(*wenyi.Element)

	Tabs       []TabItem
	Control    func(slot *wenyi.Element)
	DialogBody func(body *wenyi.Element)
	Anchor     *wenyi.Element
}

// RuntimeChild is one keyed child requested from ReconcileChildren.
type RuntimeChild struct {
	Component RuntimeComponent
	Key       uint64
	Props     []wenyi.AppValue
	Handlers  RuntimeHandlers
}

// RuntimeStats counts coarse operations performed through one
// RuntimeComponents instance. It is an audit and diagnostic snapshot, not a
// runtime state source.
type RuntimeStats struct {
	Builds            int64
	SetProps          int64
	ReconcileChildren int64
	BindSlice         int64
	BindSelector      int64
	Ticks             int64
	Callbacks         int64
}

type runtimeCounters struct {
	builds            atomic.Int64
	setProps          atomic.Int64
	reconcileChildren atomic.Int64
	bindSlice         atomic.Int64
	bindSelector      atomic.Int64
	ticks             atomic.Int64
	callbacks         atomic.Int64
}

type runtimeInstance struct {
	component    RuntimeComponent
	handlers     RuntimeHandlers
	root         *wenyi.Element
	sceneContext unsafe.Pointer
	tabs         *TabsController
	tick         func(seconds float64)
}

type runtimePendingBuild struct {
	handlers RuntimeHandlers
}

// RuntimeComponents owns the Fluent runtime component definitions registered
// for one Kit on one App and tracks only the coarse metadata needed for roots,
// handlers and teardown. All state, child identity, effects, bindings and page
// lifetimes stay in the native wenyi runtime.
type RuntimeComponents struct {
	app   *wenyi.App
	rt    *wenyi.Runtime
	comps *wenyi.ComponentsAPI
	store *wenyi.StoreAPI
	kit   *Kit
	ns    string

	mu        sync.Mutex
	defs      map[RuntimeComponent]wenyi.ComponentDefID
	instances map[wenyi.ComponentInstance]*runtimeInstance
	pending   []*runtimePendingBuild

	counters runtimeCounters
}

// InstallRuntime registers this Kit's Fluent runtime component definitions on
// app's wenyi application runtime. It ensures the Kit's typography and icon
// fonts are loaded into app, registers the 23 definitions through
// wenyi.Runtime.Components().RegisterDefinition, and returns the coarse
// runtime facade. Installing the same Kit twice on one App is rejected.
func (k *Kit) InstallRuntime(app *wenyi.App) (*RuntimeComponents, error) {
	if k == nil {
		return nil, errors.New("fluent: nil kit")
	}
	if app == nil {
		return nil, errors.New("fluent: InstallRuntime requires an App")
	}
	if !validNamespace(k.namespace) {
		return nil, fmt.Errorf("fluent: invalid namespace %q", k.namespace)
	}
	rt := app.Runtime()
	if rt == nil || rt.Components() == nil || rt.Store() == nil {
		return nil, errors.New("fluent: application runtime is unavailable")
	}
	k.runtimeMu.Lock()
	if k.runtimeByApp != nil {
		if existing := k.runtimeByApp[app]; existing != nil {
			k.runtimeMu.Unlock()
			return nil, fmt.Errorf("fluent: runtime components %q are already installed", k.namespace)
		}
	}
	k.runtimeMu.Unlock()

	k.ensureFonts(app)
	rc := &RuntimeComponents{
		app:       app,
		rt:        rt,
		comps:     rt.Components(),
		store:     rt.Store(),
		kit:       k,
		ns:        k.namespace,
		defs:      make(map[RuntimeComponent]wenyi.ComponentDefID),
		instances: make(map[wenyi.ComponentInstance]*runtimeInstance),
	}
	specs := runtimeDefSpecs(rc)
	registered := make([]wenyi.ComponentDefID, 0, len(specs))
	for _, spec := range specs {
		id := runtimeDefinitionID(k.namespace, string(spec.component))
		desc := wenyi.ComponentDefDesc{
			ID:           id,
			Name:         k.namespace + "." + string(spec.component),
			Props:        spec.props,
			State:        spec.state,
			Slots:        spec.slots,
			UpdatePolicy: spec.policy,
			Build:        rc.buildWrapper(spec),
		}
		def, err := rc.comps.RegisterDefinition(desc)
		if err != nil {
			for _, prior := range registered {
				_ = rc.comps.UnregisterDefinition(prior)
			}
			return nil, err
		}
		rc.defs[spec.component] = def
		registered = append(registered, def)
	}
	k.runtimeMu.Lock()
	if k.runtimeByApp == nil {
		k.runtimeByApp = make(map[*wenyi.App]*RuntimeComponents)
	}
	k.runtimeByApp[app] = rc
	k.runtimeMu.Unlock()
	return rc, nil
}

func runtimeDefinitionID(namespace, component string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte("go-wenyi-fluent/runtime/v1/" + namespace + "/" + component))
	id := h.Sum64()
	if id == 0 {
		id = 1
	}
	// Keep runtime definition IDs clear of small hand-written test IDs while
	// remaining deterministic per namespace and component.
	return id | (1 << 63)
}

// ensureFonts loads this Kit's system fonts into app once. InstallRuntime uses
// the same font registry as Kit.Install so either order resolves the same
// handles.
func (k *Kit) ensureFonts(app *wenyi.App) *runtimeFonts {
	if k == nil || app == nil {
		return nil
	}
	if k.fonts == nil {
		k.mu.Lock()
		if k.fonts == nil {
			k.fonts = newFontRegistry()
		}
		k.mu.Unlock()
	}
	if fonts := k.fonts.get(app); fonts != nil {
		return fonts
	}
	fonts := loadRuntimeFonts(app, k.fontDir, k.design)
	k.fonts.set(app, fonts)
	k.mu.Lock()
	k.lastFonts = fonts
	k.mu.Unlock()
	return fonts
}

// Kit returns the Kit whose explicit Design, fonts and recipes the runtime
// definitions use.
func (rc *RuntimeComponents) Kit() *Kit {
	if rc == nil {
		return nil
	}
	return rc.kit
}

// Namespace returns the component namespace ("fluent" by default).
func (rc *RuntimeComponents) Namespace() string {
	if rc == nil {
		return ""
	}
	return rc.ns
}

// App returns the owning App.
func (rc *RuntimeComponents) App() *wenyi.App {
	if rc == nil {
		return nil
	}
	return rc.app
}

// Runtime returns the owning application runtime facade.
func (rc *RuntimeComponents) Runtime() *wenyi.Runtime {
	if rc == nil {
		return nil
	}
	return rc.rt
}

// Definition looks up one registered runtime component definition handle.
func (rc *RuntimeComponents) Definition(component RuntimeComponent) (wenyi.ComponentDefID, bool) {
	if rc == nil {
		return 0, false
	}
	def, ok := rc.defs[component]
	return def, ok
}

// Definitions returns a copy of the component-to-definition map.
func (rc *RuntimeComponents) Definitions() map[RuntimeComponent]wenyi.ComponentDefID {
	if rc == nil {
		return nil
	}
	out := make(map[RuntimeComponent]wenyi.ComponentDefID, len(rc.defs))
	for k, v := range rc.defs {
		out[k] = v
	}
	return out
}

// Stats returns a snapshot of coarse operations performed through rc.
func (rc *RuntimeComponents) Stats() RuntimeStats {
	if rc == nil {
		return RuntimeStats{}
	}
	return RuntimeStats{
		Builds:            rc.counters.builds.Load(),
		SetProps:          rc.counters.setProps.Load(),
		ReconcileChildren: rc.counters.reconcileChildren.Load(),
		BindSlice:         rc.counters.bindSlice.Load(),
		BindSelector:      rc.counters.bindSelector.Load(),
		Ticks:             rc.counters.ticks.Load(),
		Callbacks:         rc.counters.callbacks.Load(),
	}
}

// ResetStats clears the coarse operation counters.
func (rc *RuntimeComponents) ResetStats() {
	if rc == nil {
		return
	}
	rc.counters.builds.Store(0)
	rc.counters.setProps.Store(0)
	rc.counters.reconcileChildren.Store(0)
	rc.counters.bindSlice.Store(0)
	rc.counters.bindSelector.Store(0)
	rc.counters.ticks.Store(0)
	rc.counters.callbacks.Store(0)
}

func (rc *RuntimeComponents) valid(op string) error {
	if rc == nil || rc.app == nil || rc.rt == nil || rc.comps == nil || rc.store == nil {
		return &wenyi.Error{Op: op, Status: wenyi.StatusInvalidHandle, Message: "fluent runtime components are not live"}
	}
	return nil
}

// buildWrapper adapts one Fluent definition builder to wenyi's
// ComponentBuildContext callback. The pending entry supplies per-instance
// handlers for a new instance; retained instances keep their existing entry
// across structural rebuilds.
func (rc *RuntimeComponents) buildWrapper(spec runtimeDefSpec) func(wenyi.ComponentBuildContext) (*wenyi.Element, error) {
	return func(ctx wenyi.ComponentBuildContext) (*wenyi.Element, error) {
		if err := rc.valid("fluent.RuntimeComponents.Build"); err != nil {
			return nil, err
		}
		rc.mu.Lock()
		inst := rc.instances[ctx.Instance]
		created := false
		if inst == nil {
			var cfg RuntimeHandlers
			if len(rc.pending) > 0 {
				cfg = rc.pending[0].handlers
				rc.pending = rc.pending[1:]
			}
			inst = &runtimeInstance{component: spec.component, handlers: cfg}
			rc.instances[ctx.Instance] = inst
			created = true
		}
		// A rebuild replaces the subtree root; any previous coarse ticker is
		// stale and must be re-registered by the builder if still needed.
		inst.tick = nil
		cfg := inst.handlers
		rc.mu.Unlock()

		rc.counters.builds.Add(1)
		el, err := spec.build(ctx, cfg, rc)
		if err != nil {
			if created {
				rc.forget(ctx.Instance)
			}
			return nil, err
		}
		if el == nil {
			if created {
				rc.forget(ctx.Instance)
			}
			return nil, &wenyi.Error{Op: "fluent.RuntimeComponents.Build", Status: wenyi.StatusInvalidState, Message: "component builder returned a nil root"}
		}
		if el.Err() != nil {
			if created {
				rc.forget(ctx.Instance)
			}
			return nil, el.Err()
		}
		rc.mu.Lock()
		current := rc.instances[ctx.Instance]
		if current == nil {
			current = &runtimeInstance{component: spec.component, handlers: cfg}
			rc.instances[ctx.Instance] = current
		}
		current.root = el
		current.sceneContext = ctx.SceneContext
		if current.sceneContext == nil {
			current.sceneContext = rc.rt.Context()
		}
		rc.mu.Unlock()
		if created {
			// The cleanup effect removes the Go metadata entry when the native
			// instance is destroyed by any path (Destroy, keyed reconcile,
			// parent destruction, page teardown or App.Close).
			if _, err := rc.comps.AddEffect(ctx.Instance, nil, func(_ wenyi.ComponentInstance, phase wenyi.EffectPhase, _ wenyi.Effect) error {
				if phase == wenyi.EffectPhaseCleanup {
					rc.forget(ctx.Instance)
				}
				return nil
			}); err != nil {
				rc.forget(ctx.Instance)
				return nil, err
			}
		}
		return el, nil
	}
}

func (rc *RuntimeComponents) handlersFor(inst wenyi.ComponentInstance) RuntimeHandlers {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	if meta := rc.instances[inst]; meta != nil {
		return meta.handlers
	}
	return RuntimeHandlers{}
}

func (rc *RuntimeComponents) dispatchClick(inst wenyi.ComponentInstance, el *wenyi.Element) {
	if h := rc.handlersFor(inst); h.OnClick != nil {
		rc.counters.callbacks.Add(1)
		h.OnClick(el)
	}
}

func (rc *RuntimeComponents) dispatchChange(inst wenyi.ComponentInstance, v bool) {
	if h := rc.handlersFor(inst); h.OnChange != nil {
		rc.counters.callbacks.Add(1)
		h.OnChange(v)
	}
}

func (rc *RuntimeComponents) dispatchTextChange(inst wenyi.ComponentInstance, v string) {
	if h := rc.handlersFor(inst); h.OnTextChange != nil {
		rc.counters.callbacks.Add(1)
		h.OnTextChange(v)
	}
}

func (rc *RuntimeComponents) dispatchValueChange(inst wenyi.ComponentInstance, v float64) {
	if h := rc.handlersFor(inst); h.OnValueChange != nil {
		rc.counters.callbacks.Add(1)
		h.OnValueChange(v)
	}
}

func (rc *RuntimeComponents) dispatchTabSelect(inst wenyi.ComponentInstance, index int) {
	if h := rc.handlersFor(inst); h.OnTabSelect != nil {
		rc.counters.callbacks.Add(1)
		h.OnTabSelect(index)
	}
}

func (rc *RuntimeComponents) dispatchDismiss(inst wenyi.ComponentInstance, el *wenyi.Element) {
	if h := rc.handlersFor(inst); h.OnDismiss != nil {
		rc.counters.callbacks.Add(1)
		h.OnDismiss(el)
	}
}

func (rc *RuntimeComponents) dispatchConfirm(inst wenyi.ComponentInstance, el *wenyi.Element) {
	if h := rc.handlersFor(inst); h.OnConfirm != nil {
		rc.counters.callbacks.Add(1)
		h.OnConfirm(el)
	}
}

func (rc *RuntimeComponents) dispatchCancel(inst wenyi.ComponentInstance, el *wenyi.Element) {
	if h := rc.handlersFor(inst); h.OnCancel != nil {
		rc.counters.callbacks.Add(1)
		h.OnCancel(el)
	}
}

// CreateOn creates one runtime component instance under an existing native
// element using explicit props and coarse handlers. It is the generic entry
// point behind the typed Create* helpers.
func (rc *RuntimeComponents) CreateOn(parent *wenyi.Element, component RuntimeComponent, key uint64, props []wenyi.AppValue, handlers RuntimeHandlers) (wenyi.ComponentInstance, error) {
	if err := rc.valid("fluent.RuntimeComponents.CreateOn"); err != nil {
		return 0, err
	}
	def, ok := rc.defs[component]
	if !ok {
		return 0, &wenyi.Error{Op: "fluent.RuntimeComponents.CreateOn", Status: wenyi.StatusNotFound, Message: "runtime component definition is not registered: " + string(component)}
	}
	pending := &runtimePendingBuild{handlers: handlers}
	rc.mu.Lock()
	rc.pending = append(rc.pending, pending)
	rc.mu.Unlock()
	cleanupPending := func() {
		rc.mu.Lock()
		for i, p := range rc.pending {
			if p == pending {
				rc.pending = append(rc.pending[:i], rc.pending[i+1:]...)
				break
			}
		}
		rc.mu.Unlock()
	}
	inst, err := rc.comps.CreateOn(parent, def, key, props...)
	if err != nil {
		cleanupPending()
		return 0, err
	}
	// CreateOn consumed the pending entry when the builder ran. If the build
	// failed after popping, nothing remains to clean.
	cleanupPending()
	rc.mu.Lock()
	meta := rc.instances[inst]
	rc.mu.Unlock()
	if meta == nil {
		// A definition returned without invoking our wrapper cannot happen for
		// this kit, but keep failure explicit.
		_ = rc.comps.DestroyInstance(inst)
		return 0, &wenyi.Error{Op: "fluent.RuntimeComponents.CreateOn", Status: wenyi.StatusInvalidState, Message: "runtime component builder did not record instance metadata"}
	}
	if component == RuntimeDialog {
		if err := rc.comps.SetContext(inst, RuntimeContextDialog, wenyi.BoolValue(true)); err != nil {
			_ = rc.Destroy(inst)
			return 0, err
		}
	}
	return inst, nil
}

// setInstanceTicker registers an optional coarse tick callback for an instance
// being built (for example an indeterminate ProgressBar overlay). The callback
// runs after the native root's own Tick so paint-only overlays stay in sync
// with native animation state.
func (rc *RuntimeComponents) setInstanceTicker(inst wenyi.ComponentInstance, fn func(seconds float64)) {
	if rc == nil {
		return
	}
	rc.mu.Lock()
	if meta := rc.instances[inst]; meta != nil {
		meta.tick = fn
	}
	rc.mu.Unlock()
}

func (rc *RuntimeComponents) forget(inst wenyi.ComponentInstance) {
	rc.mu.Lock()
	delete(rc.instances, inst)
	rc.mu.Unlock()
}

// Destroy destroys one runtime component instance and drops its Go metadata.
func (rc *RuntimeComponents) Destroy(inst wenyi.ComponentInstance) error {
	if err := rc.valid("fluent.RuntimeComponents.Destroy"); err != nil {
		return err
	}
	err := rc.comps.DestroyInstance(inst)
	rc.forget(inst)
	return err
}

// Root returns the non-owning Element view of the instance's current native
// root. The view becomes stale when the component rebuilds or is destroyed;
// fetch it again after SetProps/RequestRebuild.
func (rc *RuntimeComponents) Root(inst wenyi.ComponentInstance) (*wenyi.Element, bool) {
	if rc == nil {
		return nil, false
	}
	rc.mu.Lock()
	meta := rc.instances[inst]
	root := (*wenyi.Element)(nil)
	if meta != nil {
		root = meta.root
	}
	rc.mu.Unlock()
	if root == nil {
		return nil, false
	}
	return root, true
}

// SetHandlers replaces the coarse handlers associated with an instance.
// Callback fields take effect on the next native event; build-time
// configuration fields (Tabs, Control, DialogBody, Anchor) require
// RequestRebuild to be observed.
func (rc *RuntimeComponents) SetHandlers(inst wenyi.ComponentInstance, handlers RuntimeHandlers) error {
	if err := rc.valid("fluent.RuntimeComponents.SetHandlers"); err != nil {
		return err
	}
	rc.mu.Lock()
	meta := rc.instances[inst]
	if meta == nil {
		rc.mu.Unlock()
		return &wenyi.Error{Op: "fluent.RuntimeComponents.SetHandlers", Status: wenyi.StatusInvalidHandle, Message: "unknown runtime component instance"}
	}
	meta.handlers = handlers
	rc.mu.Unlock()
	return nil
}

// Handlers returns a copy of the current coarse handlers for an instance.
func (rc *RuntimeComponents) Handlers(inst wenyi.ComponentInstance) RuntimeHandlers {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	if meta := rc.instances[inst]; meta != nil {
		return meta.handlers
	}
	return RuntimeHandlers{}
}

// SetProps applies a batch of prop updates in one native
// wy_app_component_set_props call. Definitions with the Rebuild policy rebuild
// their bounded subtree; bind-only definitions store and validate the values
// without rebuilding their native root.
func (rc *RuntimeComponents) SetProps(inst wenyi.ComponentInstance, props []wenyi.AppValue) error {
	if err := rc.valid("fluent.RuntimeComponents.SetProps"); err != nil {
		return err
	}
	err := rc.comps.SetProps(inst, props)
	if err == nil {
		rc.counters.setProps.Add(1)
	}
	return err
}

// UpdateProps encodes typed Fluent props for component and applies them in one
// batch SetProps call.
func (rc *RuntimeComponents) UpdateProps(inst wenyi.ComponentInstance, component RuntimeComponent, props any) error {
	values, err := RuntimeProps(component, props)
	if err != nil {
		return err
	}
	return rc.SetProps(inst, values)
}

// SetState writes one local-state key.
func (rc *RuntimeComponents) SetState(inst wenyi.ComponentInstance, key uint64, value wenyi.Value) error {
	if err := rc.valid("fluent.RuntimeComponents.SetState"); err != nil {
		return err
	}
	return rc.comps.SetState(inst, key, value)
}

// GetState reads one local-state key.
func (rc *RuntimeComponents) GetState(inst wenyi.ComponentInstance, key uint64) (wenyi.Value, error) {
	if err := rc.valid("fluent.RuntimeComponents.GetState"); err != nil {
		return wenyi.Value{}, err
	}
	return rc.comps.GetState(inst, key)
}

// BindSlice binds a store slice key to a native property of the instance's
// current root. Updates are applied by the native runtime inside store commits.
func (rc *RuntimeComponents) BindSlice(inst wenyi.ComponentInstance, prop wenyi.Property, slice wenyi.StoreSlice, key uint64, flags uint32) (wenyi.Binding, error) {
	if err := rc.valid("fluent.RuntimeComponents.BindSlice"); err != nil {
		return 0, err
	}
	root, scene, err := rc.bindingTarget(inst, "BindSlice")
	if err != nil {
		return 0, err
	}
	binding, err := rc.store.Bind(wenyi.BindingDesc{
		SourceKind: wenyi.BindingSourceSlice,
		Flags:      flags,
		Property:   prop,
		Slice:      slice,
		Key:        key,
		Context:    scene,
		Component:  root.Handle(),
	})
	if err != nil {
		return 0, err
	}
	rc.counters.bindSlice.Add(1)
	return binding, nil
}

// BindSelector binds a selector result to a native property of the instance's
// current root. Updates are applied by the native runtime inside store commits.
func (rc *RuntimeComponents) BindSelector(inst wenyi.ComponentInstance, prop wenyi.Property, selector wenyi.Selector, flags uint32) (wenyi.Binding, error) {
	if err := rc.valid("fluent.RuntimeComponents.BindSelector"); err != nil {
		return 0, err
	}
	root, scene, err := rc.bindingTarget(inst, "BindSelector")
	if err != nil {
		return 0, err
	}
	binding, err := rc.store.Bind(wenyi.BindingDesc{
		SourceKind: wenyi.BindingSourceSelector,
		Flags:      flags,
		Property:   prop,
		Selector:   selector,
		Context:    scene,
		Component:  root.Handle(),
	})
	if err != nil {
		return 0, err
	}
	rc.counters.bindSelector.Add(1)
	return binding, nil
}

func (rc *RuntimeComponents) bindingTarget(inst wenyi.ComponentInstance, op string) (*wenyi.Element, unsafe.Pointer, error) {
	rc.mu.Lock()
	meta := rc.instances[inst]
	root := (*wenyi.Element)(nil)
	var scene unsafe.Pointer
	if meta != nil {
		root = meta.root
		scene = meta.sceneContext
	}
	rc.mu.Unlock()
	if meta == nil || root == nil || !root.Valid() {
		return nil, nil, &wenyi.Error{Op: "fluent.RuntimeComponents." + op, Status: wenyi.StatusInvalidHandle, Message: "runtime component root is not live"}
	}
	if scene == nil {
		scene = rc.rt.Context()
	}
	return root, scene, nil
}

// Unbind removes one native property binding.
func (rc *RuntimeComponents) Unbind(binding wenyi.Binding) error {
	if err := rc.valid("fluent.RuntimeComponents.Unbind"); err != nil {
		return err
	}
	return rc.store.Unbind(binding)
}

// ReconcileChildren reconciles parent's keyed child collection in one native
// wy_app_component_reconcile_children call. New keys receive their queued
// handler configuration in creation order; retained keys keep identity, local
// state and effects.
func (rc *RuntimeComponents) ReconcileChildren(parent wenyi.ComponentInstance, children []RuntimeChild) error {
	if err := rc.valid("fluent.RuntimeComponents.ReconcileChildren"); err != nil {
		return err
	}
	compChildren := make([]wenyi.ComponentChild, len(children))
	queued := make([]*runtimePendingBuild, 0, len(children))
	for i, child := range children {
		def, ok := rc.defs[child.Component]
		if !ok {
			return &wenyi.Error{Op: "fluent.RuntimeComponents.ReconcileChildren", Status: wenyi.StatusNotFound, Message: "runtime component definition is not registered: " + string(child.Component)}
		}
		if child.Key == 0 {
			return &wenyi.Error{Op: "fluent.RuntimeComponents.ReconcileChildren", Status: wenyi.StatusInvalidArgument, Message: "reconciled child key must be nonzero"}
		}
		compChildren[i] = wenyi.ComponentChild{Definition: def, Key: child.Key, Props: child.Props}
		existing, err := rc.comps.FindChild(parent, child.Key)
		if err != nil || existing == 0 {
			// Existing keys keep their stored metadata; only new keys consume a
			// queued handler configuration in creation order.
			queued = append(queued, &runtimePendingBuild{handlers: child.Handlers})
		}
	}
	if len(queued) > 0 {
		rc.mu.Lock()
		rc.pending = append(rc.pending, queued...)
		rc.mu.Unlock()
	}
	err := rc.comps.ReconcileChildren(parent, compChildren)
	if len(queued) > 0 {
		rc.mu.Lock()
		for _, q := range queued {
			for i, p := range rc.pending {
				if p == q {
					rc.pending = append(rc.pending[:i], rc.pending[i+1:]...)
					break
				}
			}
		}
		rc.mu.Unlock()
	}
	if err == nil {
		rc.counters.reconcileChildren.Add(1)
	}
	return err
}

// Tick advances one native tick-driven component (for example Spinner) by
// seconds. It is a coarse animation step, not a per-frame state sync.
func (rc *RuntimeComponents) Tick(inst wenyi.ComponentInstance, seconds float64) error {
	if err := rc.valid("fluent.RuntimeComponents.Tick"); err != nil {
		return err
	}
	root, ok := rc.Root(inst)
	if !ok || !root.Valid() {
		return &wenyi.Error{Op: "fluent.RuntimeComponents.Tick", Status: wenyi.StatusInvalidHandle, Message: "runtime component root is not live"}
	}
	if err := root.Tick(seconds); err != nil {
		return err
	}
	rc.mu.Lock()
	meta := rc.instances[inst]
	var tick func(float64)
	if meta != nil {
		tick = meta.tick
	}
	rc.mu.Unlock()
	if tick != nil {
		tick(seconds)
	}
	rc.counters.ticks.Add(1)
	return nil
}

// SelectTab selects a tab on a RuntimeTabs instance through its captured
// controller and updates the Tabs local state.
func (rc *RuntimeComponents) SelectTab(inst wenyi.ComponentInstance, index int) error {
	if err := rc.valid("fluent.RuntimeComponents.SelectTab"); err != nil {
		return err
	}
	rc.mu.Lock()
	meta := rc.instances[inst]
	var controller *TabsController
	if meta != nil {
		controller = meta.tabs
	}
	rc.mu.Unlock()
	if controller == nil {
		return &wenyi.Error{Op: "fluent.RuntimeComponents.SelectTab", Status: wenyi.StatusNotFound, Message: "instance has no tabs controller"}
	}
	controller.Select(index)
	return nil
}

// RequestRebuild asks the native runtime to rebuild this instance's bounded
// subtree while preserving keyed child identities and local state.
func (rc *RuntimeComponents) RequestRebuild(inst wenyi.ComponentInstance) error {
	if err := rc.valid("fluent.RuntimeComponents.RequestRebuild"); err != nil {
		return err
	}
	return rc.comps.RequestRebuild(inst)
}

func (rc *RuntimeComponents) setTabsController(inst wenyi.ComponentInstance, controller *TabsController) {
	rc.mu.Lock()
	if meta := rc.instances[inst]; meta != nil {
		meta.tabs = controller
	}
	rc.mu.Unlock()
}

// ---- Typed creation helpers ------------------------------------------------

// Text creates a runtime Text instance.
func (rc *RuntimeComponents) Text(parent *wenyi.Element, key uint64, text string, opts ...TextOption) (wenyi.ComponentInstance, error) {
	props := TextProps{Text: text, Role: Body1}
	for _, opt := range opts {
		if opt != nil {
			opt.applyText(&props)
		}
	}
	if text != "" {
		props.Text = text
	}
	values, handlers := rc.textValues(props)
	return rc.CreateOn(parent, RuntimeText, key, values, handlers)
}

// Button creates a runtime Button instance.
func (rc *RuntimeComponents) Button(parent *wenyi.Element, key uint64, label string, opts ...ButtonOption) (wenyi.ComponentInstance, error) {
	props := ButtonProps{Label: label, Appearance: ButtonSecondary, Size: SizeMedium}
	for _, opt := range opts {
		if opt != nil {
			opt.applyButton(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	values, handlers := rc.buttonValues(props)
	return rc.CreateOn(parent, RuntimeButton, key, values, handlers)
}

// IconButton creates an icon-only runtime Button instance backed by the
// "<namespace>.iconbutton" definition.
func (rc *RuntimeComponents) IconButton(parent *wenyi.Element, key uint64, glyph string, opts ...ButtonOption) (wenyi.ComponentInstance, error) {
	props := ButtonProps{Label: glyph, Appearance: ButtonSubtle, Size: SizeMedium}
	for _, opt := range opts {
		if opt != nil {
			opt.applyButton(&props)
		}
	}
	if glyph != "" {
		props.Label = glyph
	}
	props.Icon = ""
	values, handlers := rc.iconButtonValues(props)
	return rc.CreateOn(parent, RuntimeIconButton, key, values, handlers)
}

// TextBox creates a runtime Input instance.
func (rc *RuntimeComponents) TextBox(parent *wenyi.Element, key uint64, value string, opts ...TextBoxOption) (wenyi.ComponentInstance, error) {
	props := TextBoxProps{Value: value}
	for _, opt := range opts {
		if opt != nil {
			opt.applyTextBox(&props)
		}
	}
	if value != "" {
		props.Value = value
	}
	values, handlers := rc.textBoxValues(props)
	return rc.CreateOn(parent, RuntimeTextBox, key, values, handlers)
}

// TextArea creates a runtime multiline input instance.
func (rc *RuntimeComponents) TextArea(parent *wenyi.Element, key uint64, value string, opts ...TextAreaOption) (wenyi.ComponentInstance, error) {
	props := TextAreaProps{Value: value}
	for _, opt := range opts {
		if opt != nil {
			opt.applyTextArea(&props)
		}
	}
	if value != "" {
		props.Value = value
	}
	values, handlers := rc.textAreaValues(props)
	return rc.CreateOn(parent, RuntimeTextArea, key, values, handlers)
}

// Checkbox creates a runtime Checkbox instance.
func (rc *RuntimeComponents) Checkbox(parent *wenyi.Element, key uint64, label string, checked bool, opts ...CheckboxOption) (wenyi.ComponentInstance, error) {
	props := CheckboxProps{Label: label, Checked: checked}
	for _, opt := range opts {
		if opt != nil {
			opt.applyCheckbox(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	values, handlers := rc.checkboxValues(props)
	return rc.CreateOn(parent, RuntimeCheckbox, key, values, handlers)
}

// Radio creates a runtime Radio instance.
func (rc *RuntimeComponents) Radio(parent *wenyi.Element, key uint64, label string, checked bool, opts ...RadioOption) (wenyi.ComponentInstance, error) {
	props := RadioProps{Label: label, Checked: checked}
	for _, opt := range opts {
		if opt != nil {
			opt.applyRadio(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	values, handlers := rc.radioValues(props)
	return rc.CreateOn(parent, RuntimeRadio, key, values, handlers)
}

// Switch creates a runtime Toggle control using the "<namespace>.switch"
// definition.
func (rc *RuntimeComponents) Switch(parent *wenyi.Element, key uint64, label string, checked bool, opts ...SwitchOption) (wenyi.ComponentInstance, error) {
	props := SwitchProps{Label: label, Checked: checked}
	for _, opt := range opts {
		if opt != nil {
			opt.applySwitch(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	values, handlers := rc.switchValues(props)
	return rc.CreateOn(parent, RuntimeSwitch, key, values, handlers)
}

// Toggle creates a runtime Toggle instance using the "<namespace>.toggle"
// definition (an alias of switch).
func (rc *RuntimeComponents) Toggle(parent *wenyi.Element, key uint64, label string, checked bool, opts ...SwitchOption) (wenyi.ComponentInstance, error) {
	props := SwitchProps{Label: label, Checked: checked}
	for _, opt := range opts {
		if opt != nil {
			opt.applySwitch(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	values, handlers := rc.switchValues(props)
	return rc.CreateOn(parent, RuntimeToggle, key, values, handlers)
}

// Slider creates a runtime Range (slider) instance.
func (rc *RuntimeComponents) Slider(parent *wenyi.Element, key uint64, value float64, opts ...SliderOption) (wenyi.ComponentInstance, error) {
	props := SliderProps{Value: value}
	for _, opt := range opts {
		if opt != nil {
			opt.applySlider(&props)
		}
	}
	props.Value = value
	values, handlers := rc.sliderValues(props)
	return rc.CreateOn(parent, RuntimeSlider, key, values, handlers)
}

// ProgressBar creates a runtime ProgressBar instance.
func (rc *RuntimeComponents) ProgressBar(parent *wenyi.Element, key uint64, progress float64, opts ...ProgressBarOption) (wenyi.ComponentInstance, error) {
	props := ProgressBarProps{Progress: progress}
	for _, opt := range opts {
		if opt != nil {
			opt.applyProgressBar(&props)
		}
	}
	props.Progress = progress
	values, handlers := rc.progressBarValues(props)
	return rc.CreateOn(parent, RuntimeProgressBar, key, values, handlers)
}

// Spinner creates a runtime Spinner instance.
func (rc *RuntimeComponents) Spinner(parent *wenyi.Element, key uint64, opts ...SpinnerOption) (wenyi.ComponentInstance, error) {
	props := SpinnerProps{}
	for _, opt := range opts {
		if opt != nil {
			opt.applySpinner(&props)
		}
	}
	values, handlers := rc.spinnerValues(props)
	return rc.CreateOn(parent, RuntimeSpinner, key, values, handlers)
}

// Badge creates a runtime Badge instance.
func (rc *RuntimeComponents) Badge(parent *wenyi.Element, key uint64, text string, opts ...BadgeOption) (wenyi.ComponentInstance, error) {
	props := BadgeProps{Text: text}
	for _, opt := range opts {
		if opt != nil {
			opt.applyBadge(&props)
		}
	}
	if text != "" {
		props.Text = text
	}
	values, handlers := rc.badgeValues(props)
	return rc.CreateOn(parent, RuntimeBadge, key, values, handlers)
}

// Divider creates a runtime Divider instance.
func (rc *RuntimeComponents) Divider(parent *wenyi.Element, key uint64, opts ...DividerOption) (wenyi.ComponentInstance, error) {
	props := DividerProps{Appearance: DividerDefault}
	for _, opt := range opts {
		if opt != nil {
			opt.applyDivider(&props)
		}
	}
	values, handlers := rc.dividerValues(props)
	return rc.CreateOn(parent, RuntimeDivider, key, values, handlers)
}

// Card creates a runtime Card instance.
func (rc *RuntimeComponents) Card(parent *wenyi.Element, key uint64, opts ...CardOption) (wenyi.ComponentInstance, error) {
	props := CardProps{Appearance: CardFilled, Size: SizeMedium}
	for _, opt := range opts {
		if opt != nil {
			opt.applyCard(&props)
		}
	}
	values, handlers := rc.cardValues(props)
	return rc.CreateOn(parent, RuntimeCard, key, values, handlers)
}

// Surface creates a runtime Surface instance.
func (rc *RuntimeComponents) Surface(parent *wenyi.Element, key uint64, opts ...SurfaceOption) (wenyi.ComponentInstance, error) {
	props := SurfaceProps{}
	for _, opt := range opts {
		if opt != nil {
			opt.applySurface(&props)
		}
	}
	values, handlers := rc.surfaceValues(props)
	return rc.CreateOn(parent, RuntimeSurface, key, values, handlers)
}

// Row creates a runtime flex Row instance.
func (rc *RuntimeComponents) Row(parent *wenyi.Element, key uint64, opts ...RowOption) (wenyi.ComponentInstance, error) {
	props := StackProps{}
	for _, opt := range opts {
		if opt != nil {
			opt.applyRow(&props)
		}
	}
	values, handlers := encodeStackProps(props, true)
	return rc.CreateOn(parent, RuntimeRow, key, values, handlers)
}

// Column creates a runtime flex Column instance.
func (rc *RuntimeComponents) Column(parent *wenyi.Element, key uint64, opts ...ColumnOption) (wenyi.ComponentInstance, error) {
	props := StackProps{}
	for _, opt := range opts {
		if opt != nil {
			opt.applyColumn(&props)
		}
	}
	values, handlers := encodeStackProps(props, false)
	return rc.CreateOn(parent, RuntimeColumn, key, values, handlers)
}

// Field creates a runtime Field instance. control is invoked when the field
// builds; passing nil omits the control slot.
func (rc *RuntimeComponents) Field(parent *wenyi.Element, key uint64, label string, control func(slot *wenyi.Element), opts ...FieldOption) (wenyi.ComponentInstance, error) {
	props := FieldProps{Label: label, Control: control}
	for _, opt := range opts {
		if opt != nil {
			opt.applyField(&props)
		}
	}
	if label != "" {
		props.Label = label
	}
	values, handlers := rc.fieldValues(props)
	return rc.CreateOn(parent, RuntimeField, key, values, handlers)
}

// InfoBar creates a runtime InfoBar instance.
func (rc *RuntimeComponents) InfoBar(parent *wenyi.Element, key uint64, title, message string, opts ...InfoBarOption) (wenyi.ComponentInstance, error) {
	props := InfoBarProps{Title: title, Message: message}
	for _, opt := range opts {
		if opt != nil {
			opt.applyInfoBar(&props)
		}
	}
	if title != "" {
		props.Title = title
	}
	if message != "" {
		props.Message = message
	}
	values, handlers := rc.infoBarValues(props)
	return rc.CreateOn(parent, RuntimeInfoBar, key, values, handlers)
}

// Tabs creates a runtime Tabs instance. The tab definitions are snapshotted
// into the instance's handlers; the selected index is kept in local state.
func (rc *RuntimeComponents) Tabs(parent *wenyi.Element, key uint64, items []TabItem, opts ...TabsOption) (wenyi.ComponentInstance, error) {
	props := TabsProps{Tabs: items, Overflow: true}
	for _, opt := range opts {
		if opt != nil {
			opt.applyTabs(&props)
		}
	}
	if len(items) > 0 {
		props.Tabs = items
	}
	values, handlers := rc.tabsValues(props)
	return rc.CreateOn(parent, RuntimeTabs, key, values, handlers)
}

// Dialog creates a runtime Dialog (native Modal) instance.
func (rc *RuntimeComponents) Dialog(parent *wenyi.Element, key uint64, title, message string, opts ...DialogOption) (wenyi.ComponentInstance, error) {
	props := DialogProps{Title: title, Message: message}
	for _, opt := range opts {
		if opt != nil {
			opt.applyDialog(&props)
		}
	}
	if title != "" {
		props.Title = title
	}
	if message != "" {
		props.Message = message
	}
	values, handlers := rc.dialogValues(props)
	return rc.CreateOn(parent, RuntimeDialog, key, values, handlers)
}

// Tooltip creates a runtime Tooltip instance.
func (rc *RuntimeComponents) Tooltip(parent *wenyi.Element, key uint64, text string, opts ...TooltipOption) (wenyi.ComponentInstance, error) {
	props := TooltipProps{Text: text}
	for _, opt := range opts {
		if opt != nil {
			opt.applyTooltip(&props)
		}
	}
	if text != "" {
		props.Text = text
	}
	values, handlers := rc.tooltipValues(props)
	return rc.CreateOn(parent, RuntimeTooltip, key, values, handlers)
}
