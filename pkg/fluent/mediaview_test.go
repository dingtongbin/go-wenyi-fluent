// SPDX-License-Identifier: Apache-2.0

package fluent_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	fluent "github.com/dingtongbin/go-wenyi-fluent/pkg/fluent"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

const mediaViewTypeID uint32 = 29

func TestFluentMediaViewUnavailableFallbackOptionsAndRegistry(t *testing.T) {
	t.Setenv("WENYI_MEDIA_CORE", "wenyi_media_core_missing_fluent_test.dll")
	app := newTestApp(t, 800, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("install: %v", err)
	}
	win := newTestWindow(t, app, 800, 600)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8))

	var stateChanges, metadataChanges, positionChanges, endedCount, errorCount, bufferingCount, unavailableCount int
	var lastUnavailableStatus wenyi.Status
	var lastUnavailableMessage string
	bg := wenyi.RGB(11, 22, 33)
	control := wenyi.RGB(44, 55, 66)
	track := wenyi.RGB(77, 88, 99)
	accent := wenyi.RGB(111, 122, 133)
	view := kit.MediaView(col,
		fluent.Width(320), fluent.Height(200),
		fluent.MediaSource("test:video"),
		fluent.MediaControlsVisible(false),
		fluent.MediaAutoplay(true),
		fluent.MediaLoop(true),
		fluent.MediaVolume(0.25),
		fluent.MediaMuted(true),
		fluent.MediaPlaybackRate(1.5),
		fluent.MediaAudioOnly(true),
		fluent.MediaBackgroundColor(bg),
		fluent.MediaControlColor(control),
		fluent.MediaTrackColor(track),
		fluent.MediaAccentColor(accent),
		fluent.MediaControlHeight(28),
		fluent.OnMediaStateChanged(func(wenyi.MediaState) { stateChanges++ }),
		fluent.OnMediaMetadataChanged(func(string) { metadataChanges++ }),
		fluent.OnMediaPositionChanged(func(int64) { positionChanges++ }),
		fluent.OnMediaEnded(func() { endedCount++ }),
		fluent.OnMediaError(func(wenyi.Status, string) { errorCount++ }),
		fluent.OnMediaBuffering(func(bool) { bufferingCount++ }),
		fluent.OnMediaBackendUnavailable(func(status wenyi.Status, message string) {
			unavailableCount++
			lastUnavailableStatus = status
			lastUnavailableMessage = message
		}),
		fluent.DebugName("media.player"),
	)
	if view == nil || view.Element() == nil {
		t.Fatal("Kit.MediaView returned nil")
	}
	el := view.Element()
	if !el.Valid() || el.Err() != nil || el.TypeID() != mediaViewTypeID || el.DebugName() != "media.player" {
		t.Fatalf("media view valid=%v err=%v type=%d debug=%q", el.Valid(), el.Err(), el.TypeID(), el.DebugName())
	}
	if source, err := view.Source(); err != nil || source != "test:video" {
		t.Fatalf("Source = %q, %v", source, err)
	}
	if state, err := view.State(); err != nil || state != wenyi.MediaStateError {
		t.Fatalf("State = %v, %v, want error", state, err)
	}
	errorText, err := view.ErrorText()
	if err != nil || !strings.Contains(errorText, "media core") {
		t.Fatalf("ErrorText = %q, %v, want media core diagnostic", errorText, err)
	}
	if available, err := view.BackendAvailable(); err != nil || available {
		t.Fatalf("BackendAvailable = %v, %v, want false", available, err)
	}
	if name, err := view.BackendName(); err != nil || name != "" {
		t.Fatalf("BackendName = %q, %v, want empty", name, err)
	}
	backend, err := view.Backend()
	if err != nil || backend.Available || backend.State != wenyi.MediaStateError ||
		!strings.Contains(backend.Error, "media core") || backend.BackendName != "" {
		t.Fatalf("Backend = %+v, %v", backend, err)
	}
	if width, height, err := view.VideoSize(); err != nil || width != 0 || height != 0 {
		t.Fatalf("VideoSize = %dx%d, %v", width, height, err)
	}
	if title, err := view.Title(); err != nil || title != "" {
		t.Fatalf("Title = %q, %v", title, err)
	}
	if volume, err := view.Volume(); err != nil || volume != 0.25 {
		t.Fatalf("Volume = %v, %v, want 0.25", volume, err)
	}
	if muted, err := view.Muted(); err != nil || !muted {
		t.Fatalf("Muted = %v, %v, want true", muted, err)
	}
	if loop, err := view.Loop(); err != nil || !loop {
		t.Fatalf("Loop = %v, %v, want true", loop, err)
	}
	if autoplay, err := view.Autoplay(); err != nil || !autoplay {
		t.Fatalf("Autoplay = %v, %v, want true", autoplay, err)
	}
	if rate, err := view.PlaybackRate(); err != nil || rate != 1.5 {
		t.Fatalf("PlaybackRate = %v, %v, want 1.5", rate, err)
	}
	if visible, err := view.ControlsVisible(); err != nil || visible {
		t.Fatalf("ControlsVisible = %v, %v, want false", visible, err)
	}
	if audioOnly, err := view.AudioOnly(); err != nil || !audioOnly {
		t.Fatalf("AudioOnly = %v, %v, want true", audioOnly, err)
	}
	if color, err := view.BackgroundColor(); err != nil || color != bg {
		t.Fatalf("BackgroundColor = %v, %v, want %v", color, err, bg)
	}
	if color, err := view.ControlColor(); err != nil || color != control {
		t.Fatalf("ControlColor = %v, %v, want %v", color, err, control)
	}
	if color, err := view.TrackColor(); err != nil || color != track {
		t.Fatalf("TrackColor = %v, %v, want %v", color, err, track)
	}
	if color, err := view.AccentColor(); err != nil || color != accent {
		t.Fatalf("AccentColor = %v, %v, want %v", color, err, accent)
	}
	if height, err := view.ControlHeight(); err != nil || height != 28 {
		t.Fatalf("ControlHeight = %v, %v, want 28", height, err)
	}
	if unavailableCount != 1 || lastUnavailableStatus != wenyi.StatusUnsupported ||
		!strings.Contains(lastUnavailableMessage, "media core") {
		t.Fatalf("backend unavailable callback = %d status %s message %q",
			unavailableCount, lastUnavailableStatus.Name(), lastUnavailableMessage)
	}
	if stateChanges != 0 || metadataChanges != 0 || positionChanges != 0 || endedCount != 0 ||
		errorCount != 0 || bufferingCount != 0 {
		t.Fatalf("unexpected media callbacks state=%d metadata=%d position=%d ended=%d error=%d buffer=%d",
			stateChanges, metadataChanges, positionChanges, endedCount, errorCount, bufferingCount)
	}

	// Actions/queries preserve structured errors with a missing backend.
	if err := view.Play(); err == nil {
		t.Fatal("Play without backend should fail")
	} else {
		requireStatus(t, err, wenyi.StatusUnsupported)
		var structured *wenyi.Error
		if !errors.As(err, &structured) || structured.Domain != wenyi.DomainComponent ||
			structured.Code != 202 || !strings.Contains(err.Error(), "WY_ERR_UNSUPPORTED") {
			t.Fatalf("Play error detail = %v (%+v)", err, structured)
		}
	}
	requireStatus(t, view.Pause(), wenyi.StatusInvalidState)
	requireStatus(t, view.Stop(), wenyi.StatusInvalidState)
	requireStatus(t, view.Toggle(), wenyi.StatusUnsupported)
	requireStatus(t, view.SeekTo(10), wenyi.StatusUnsupported)
	requireStatus(t, view.SeekTo(-1), wenyi.StatusInvalidArgument)
	requireStatus(t, view.SeekRelative(10), wenyi.StatusUnsupported)
	requireStatus(t, view.Reload(), wenyi.StatusUnsupported)
	if unavailableCount != 2 {
		t.Fatalf("reload backend unavailable callbacks = %d, want 2", unavailableCount)
	}
	requireStatus(t, view.SetVolumeAction(0.5), wenyi.StatusOK)
	if volume, _ := view.Volume(); volume != 0.5 {
		t.Fatalf("Volume after action = %v, want 0.5", volume)
	}
	requireStatus(t, view.SetVolumeAction(2), wenyi.StatusInvalidArgument)
	requireStatus(t, view.SetVolume(1.5), wenyi.StatusInvalidArgument)
	requireStatus(t, view.SetPlaybackRate(0.1), wenyi.StatusInvalidArgument)
	requireStatus(t, view.SetControlHeight(10), wenyi.StatusInvalidArgument)
	requireStatus(t, view.Mute(false), wenyi.StatusOK)
	requireStatus(t, view.ToggleMute(), wenyi.StatusOK)
	if muted, _ := view.Muted(); !muted {
		t.Fatal("ToggleMute did not restore muted=true")
	}
	requireStatus(t, view.SetMuted(false), wenyi.StatusOK)
	requireStatus(t, view.SetLoop(false), wenyi.StatusOK)
	requireStatus(t, view.SetAutoplay(false), wenyi.StatusOK)
	requireStatus(t, view.SetControlsVisible(true), wenyi.StatusOK)
	requireStatus(t, view.SetAudioOnly(false), wenyi.StatusOK)
	if state, err := view.QueryState(); err != nil || state != wenyi.MediaStateError {
		t.Fatalf("QueryState = %v, %v", state, err)
	}
	if pos, err := view.QueryPosition(); err != nil || pos != 0 {
		t.Fatalf("QueryPosition = %d, %v", pos, err)
	}
	if dur, err := view.QueryDuration(); err != nil || dur != 0 {
		t.Fatalf("QueryDuration = %d, %v", dur, err)
	}
	if info, err := view.QueryBackend(); err != nil || info.Available || !strings.Contains(info.Error, "media core") {
		t.Fatalf("QueryBackend = %+v, %v", info, err)
	}
	var postUnavailable int
	sub, err := view.OnBackendUnavailable(func(wenyi.Status, string) { postUnavailable++ })
	if err != nil {
		t.Fatalf("OnBackendUnavailable: %v", err)
	}
	defer sub.Close()
	requireStatus(t, view.Reload(), wenyi.StatusUnsupported)
	if postUnavailable != 1 {
		t.Fatalf("post-creation unavailable callback = %d, want 1", postUnavailable)
	}

	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	snap, err := win.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	node := snap.FindByDebugName("media.player")
	if node == nil || node.Kind != "media_view" || node.TypeID != mediaViewTypeID {
		t.Fatalf("media tree node = %+v", node)
	}
	tree := readTree(t, win)
	requireDebugNames(t, tree, "media.player")

	// Default and custom-namespace debug names plus shared Background option.
	def := kit.MediaView(col, fluent.Width(100), fluent.Height(80))
	if def.Element().Err() != nil || def.Element().DebugName() != "fluent.mediaview" {
		t.Fatalf("default MediaView debug=%q err=%v", def.Element().DebugName(), def.Element().Err())
	}
	shared := kit.MediaView(col, fluent.Background(wenyi.RGB(7, 8, 9)), fluent.Padding(4))
	if shared.Element().Err() != nil {
		t.Fatalf("shared-option MediaView: %v", shared.Element().Err())
	}
	if color, err := shared.BackgroundColor(); err != nil || color != wenyi.RGB(7, 8, 9) {
		t.Fatalf("shared Background option color = %v, %v", color, err)
	}
	acme := fluent.New(fluent.WithNamespace("acme"))
	if err := app.Use(acme); err != nil {
		t.Fatalf("install acme: %v", err)
	}
	acmeView := acme.MediaView(col, fluent.Width(100), fluent.Height(80))
	if acmeView.Element().Err() != nil || acmeView.Element().DebugName() != "acme.mediaview" {
		t.Fatalf("acme MediaView debug=%q err=%v", acmeView.Element().DebugName(), acmeView.Element().Err())
	}

	// Registry props value/pointer/nil and unsupported option rejection.
	reg, err := app.CreateComponent("fluent.mediaview", col, &fluent.MediaViewProps{
		Width: 140, Height: 100,
		Source:        "test:video",
		HideControls:  true,
		Autoplay:      true,
		Loop:          true,
		Volume:        0.4,
		Muted:         true,
		PlaybackRate:  2,
		AudioOnly:     true,
		Background:    bg,
		ControlColor:  control,
		TrackColor:    track,
		AccentColor:   accent,
		ControlHeight: 30,
		DebugName:     "registry.media",
	})
	if err != nil {
		t.Fatalf("CreateComponent fluent.mediaview: %v", err)
	}
	if reg == nil || !reg.Valid() || reg.Err() != nil || reg.TypeID() != mediaViewTypeID ||
		reg.DebugName() != "registry.media" {
		t.Fatalf("registry MediaView = %+v err=%v", reg, err)
	}
	if source, _ := reg.MediaSource(); source != "test:video" {
		t.Fatalf("registry source = %q", source)
	}
	if visible, _ := reg.MediaControlsVisible(); visible {
		t.Fatal("registry HideControls not applied")
	}
	if autoplay, _ := reg.MediaAutoplay(); !autoplay {
		t.Fatal("registry autoplay not applied")
	}
	if loop, _ := reg.MediaLoop(); !loop {
		t.Fatal("registry loop not applied")
	}
	if volume, _ := reg.MediaVolume(); volume != 0.4 {
		t.Fatalf("registry volume = %v, want 0.4", volume)
	}
	if muted, _ := reg.MediaMuted(); !muted {
		t.Fatal("registry muted not applied")
	}
	if rate, _ := reg.MediaPlaybackRate(); rate != 2 {
		t.Fatalf("registry rate = %v, want 2", rate)
	}
	if audioOnly, _ := reg.MediaAudioOnly(); !audioOnly {
		t.Fatal("registry audio-only not applied")
	}
	if color, _ := reg.MediaBackgroundColor(); color != bg {
		t.Fatalf("registry background = %v", color)
	}
	if color, _ := reg.MediaControlColor(); color != control {
		t.Fatalf("registry control color = %v", color)
	}
	if color, _ := reg.MediaTrackColor(); color != track {
		t.Fatalf("registry track color = %v", color)
	}
	if color, _ := reg.MediaAccentColor(); color != accent {
		t.Fatalf("registry accent color = %v", color)
	}
	if height, _ := reg.MediaControlHeight(); height != 30 {
		t.Fatalf("registry control height = %v", height)
	}
	regNil, err := app.CreateComponent("fluent.mediaview", col, nil)
	if err != nil {
		t.Fatalf("CreateComponent fluent.mediaview nil: %v", err)
	}
	if regNil == nil || !regNil.Valid() || regNil.DebugName() != "fluent.mediaview" {
		t.Fatalf("registry nil MediaView = %+v err=%v", regNil, err)
	}
	if _, err := app.CreateComponent("fluent.mediaview", col, "bad"); err == nil ||
		!strings.Contains(err.Error(), "unsupported options type") {
		t.Fatalf("unsupported MediaView options error = %v", err)
	}

	// Invalid parent and nil wrappers return structured invalid-handle errors.
	bad := kit.MediaView(nil, fluent.Width(100), fluent.Height(80))
	if bad == nil || bad.Element() == nil || bad.Element().Err() == nil || bad.Element().Valid() {
		t.Fatalf("Kit.MediaView(nil) = %v err=%v valid=%v", bad, bad.Element().Err(), bad.Element().Valid())
	}
	requireStatus(t, bad.Element().Err(), wenyi.StatusInvalidHandle)
	requireStatus(t, bad.Play(), wenyi.StatusInvalidHandle)
	requireStatus(t, bad.SetSource("x"), wenyi.StatusInvalidHandle)
	if _, err := bad.State(); err == nil {
		t.Fatal("invalid MediaView State should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	var nilView *fluent.MediaView
	if nilView.Element() != nil {
		t.Fatal("nil MediaView.Element should be nil")
	}
	requireStatus(t, nilView.Play(), wenyi.StatusInvalidHandle)
	if _, err := nilView.Backend(); err == nil {
		t.Fatal("nil MediaView Backend should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
}

func TestFluentMediaViewFixtureCorePlayback(t *testing.T) {
	fixture := buildFluentMediaFixture(t)
	if fixture == "" {
		t.Skip("media fixture unavailable: set WENYI_MEDIA_CORE_FIXTURE to a built media-core DLL or provide g++ and the wenyi media_core_fixture.cpp source")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	cmd := exec.Command(exe, "-test.run=^TestFluentMediaViewFixtureHelperProcess$", "-test.v")
	env := make([]string, 0, len(os.Environ())+2)
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "WENYI_MEDIA_CORE=") ||
			strings.HasPrefix(entry, "GO_WENYI_FLUENT_MEDIA_HELPER=") {
			continue
		}
		env = append(env, entry)
	}
	env = append(env, "GO_WENYI_FLUENT_MEDIA_HELPER=playback", "WENYI_MEDIA_CORE="+fixture)
	cmd.Env = env
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("fluent media playback helper failed: %v\n%s", err, output)
	}
}

func TestFluentMediaViewFixtureHelperProcess(t *testing.T) {
	if os.Getenv("GO_WENYI_FLUENT_MEDIA_HELPER") != "playback" {
		return
	}
	runFluentMediaPlayback(t)
}

func buildFluentMediaFixture(t *testing.T) string {
	t.Helper()
	if path := os.Getenv("WENYI_MEDIA_CORE_FIXTURE"); path != "" {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
		t.Fatalf("WENYI_MEDIA_CORE_FIXTURE points to a missing file: %q", path)
	}
	candidates := make([]string, 0, 4)
	if root := os.Getenv("WENYI_ROOT"); root != "" {
		candidates = append(candidates, root)
	}
	if lib := os.Getenv("WENYI_LIBRARY"); lib != "" {
		candidates = append(candidates, filepath.Clean(filepath.Join(filepath.Dir(lib), "..", "..")))
	}
	candidates = append(candidates,
		filepath.Join("..", "..", "..", "wenyi"),
		filepath.Join("..", "..", "wenyi"),
	)
	var sourceRoot, source string
	for _, root := range candidates {
		candidate := filepath.Join(root, "media", "tests", "media_core_fixture.cpp")
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			sourceRoot = filepath.Clean(root)
			source = candidate
			break
		}
	}
	if source == "" || runtime.GOOS != "windows" {
		return ""
	}
	compiler := ""
	if env := os.Getenv("CXX"); env != "" {
		if path, err := exec.LookPath(env); err == nil {
			compiler = path
		}
	}
	if compiler == "" {
		if path, err := exec.LookPath("g++"); err == nil {
			compiler = path
		}
	}
	if compiler == "" {
		if info, err := os.Stat(`C:\msys64\ucrt64\bin\g++.exe`); err == nil && !info.IsDir() {
			compiler = `C:\msys64\ucrt64\bin\g++.exe`
		}
	}
	if compiler == "" {
		return ""
	}
	include := filepath.Join(sourceRoot, "include")
	if info, err := os.Stat(filepath.Join(include, "wenyi", "wenyi_media_core.h")); err != nil || info.IsDir() {
		return ""
	}
	out := filepath.Join(t.TempDir(), "wenyi_media_core_fixture.dll")
	cmd := exec.Command(compiler,
		"-std=c++20", "-O2", "-shared", "-static",
		"-DWY_MEDIA_CORE_IMPLEMENTATION=1",
		"-I", include,
		"-o", out, source,
	)
	start := time.Now()
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("compile media core fixture: %v\n%s", err, output)
	}
	t.Logf("compiled test-only media core fixture in %s", time.Since(start))
	return out
}

func runFluentMediaPlayback(t *testing.T) {
	app := newTestApp(t, 800, 600)
	kit := fluent.New()
	if err := app.Use(kit); err != nil {
		t.Fatalf("install: %v", err)
	}
	win := newTestWindow(t, app, 800, 600)
	root := resetRoot(t, win, kit.Palette().Background2)
	col := kit.Column(root, fluent.Padding(12), fluent.Gap(8))

	var stateChanges, metadataChanges, positionChanges, endedCount, errorCount, bufferingCount, unavailableCount int
	var lastState wenyi.MediaState
	var lastMetadata string
	var lastPosition int64 = -1
	var lastErrorStatus wenyi.Status
	var lastErrorMessage string
	var lastBuffering bool
	view := kit.MediaView(col,
		fluent.Width(320), fluent.Height(200),
		fluent.MediaSource("test:video"),
		fluent.MediaVolume(0.5),
		fluent.MediaLoop(true),
		fluent.MediaControlsVisible(false),
		fluent.OnMediaStateChanged(func(state wenyi.MediaState) {
			stateChanges++
			lastState = state
		}),
		fluent.OnMediaMetadataChanged(func(title string) {
			metadataChanges++
			lastMetadata = title
		}),
		fluent.OnMediaPositionChanged(func(position int64) {
			positionChanges++
			lastPosition = position
		}),
		fluent.OnMediaEnded(func() { endedCount++ }),
		fluent.OnMediaError(func(status wenyi.Status, message string) {
			errorCount++
			lastErrorStatus = status
			lastErrorMessage = message
		}),
		fluent.OnMediaBuffering(func(buffering bool) {
			bufferingCount++
			lastBuffering = buffering
		}),
		fluent.OnMediaBackendUnavailable(func(wenyi.Status, string) { unavailableCount++ }),
		fluent.DebugName("media.fixture"),
	)
	if view.Element().Err() != nil {
		t.Fatalf("Kit.MediaView: %v", view.Element().Err())
	}
	if available, _ := view.BackendAvailable(); !available {
		t.Fatal("fixture backend unavailable")
	}
	if name, _ := view.BackendName(); name != "wenyi-media-test-core" {
		t.Fatalf("backend name = %q", name)
	}
	if source, _ := view.Source(); source != "test:video" {
		t.Fatalf("source = %q", source)
	}
	if state, _ := view.State(); state != wenyi.MediaStatePaused {
		t.Fatalf("state after source = %v, want paused", state)
	}
	if duration, _ := view.DurationMS(); duration != 4000 {
		t.Fatalf("duration = %d, want 4000", duration)
	}
	if title, _ := view.Title(); title != "Test Clip" {
		t.Fatalf("title = %q", title)
	}
	if volume, _ := view.Volume(); volume != 0.5 {
		t.Fatalf("volume = %v, want 0.5", volume)
	}
	if loop, _ := view.Loop(); !loop {
		t.Fatal("loop = false, want true")
	}
	if visible, _ := view.ControlsVisible(); visible {
		t.Fatal("controls visible = true, want false")
	}
	if hasAudio, _ := view.HasAudio(); !hasAudio {
		t.Fatal("HasAudio = false")
	}
	if hasVideo, _ := view.HasVideo(); !hasVideo {
		t.Fatal("HasVideo = false")
	}
	if width, height, err := view.VideoSize(); err != nil || width != 64 || height != 48 {
		t.Fatalf("VideoSize = %dx%d, %v", width, height, err)
	}
	if errorText, _ := view.ErrorText(); errorText != "" {
		t.Fatalf("unexpected error %q", errorText)
	}
	if stateChanges < 1 || lastState != wenyi.MediaStatePaused || metadataChanges < 1 ||
		lastMetadata != "Test Clip" {
		t.Fatalf("initial callbacks state=%d/%v metadata=%d/%q",
			stateChanges, lastState, metadataChanges, lastMetadata)
	}

	frameEven := wenyi.Color{R: 200, G: 70, B: 60, A: 255}
	frameOdd := wenyi.Color{R: 60, G: 170, B: 200, A: 255}
	mediaBg := wenyi.Color{R: 20, G: 20, B: 24, A: 255}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	rect := layoutOf(t, view.Element())
	if rect.W != 320 || rect.H != 200 {
		t.Fatalf("media layout = %+v, want 320x200", rect)
	}
	img := capture(t, win)
	if got := img.at(int(rect.X)+160, int(rect.Y)+80); !colorNear(got, frameEven, 1) {
		t.Fatalf("first frame pixel = %+v, want %+v", got, frameEven)
	}

	// Deterministic playback frames and position event throttling.
	if err := view.Play(); err != nil {
		t.Fatalf("Play: %v", err)
	}
	if err := app.Frame(0.1); err != nil {
		t.Fatalf("Frame: %v", err)
	}
	if pos, _ := view.PositionMS(); pos != 100 {
		t.Fatalf("position = %d, want 100", pos)
	}
	img = capture(t, win)
	if got := img.at(int(rect.X)+160, int(rect.Y)+80); !colorNear(got, frameOdd, 1) {
		t.Fatalf("second frame pixel = %+v, want %+v", got, frameOdd)
	}
	if err := view.Pause(); err != nil {
		t.Fatalf("Pause: %v", err)
	}
	if err := view.Play(); err != nil {
		t.Fatalf("Play throttle: %v", err)
	}
	basePosition, _ := view.PositionMS()
	for i := 0; i < 5; i++ {
		if err := app.Frame(0.1); err != nil {
			t.Fatalf("Frame throttle %d: %v", i, err)
		}
	}
	if pos, _ := view.PositionMS(); pos <= basePosition {
		t.Fatalf("position did not advance: %d -> %d", basePosition, pos)
	}
	if positionChanges < 1 || lastPosition < 0 {
		t.Fatalf("position callback count=%d last=%d", positionChanges, lastPosition)
	}
	if err := view.Pause(); err != nil {
		t.Fatalf("Pause throttle: %v", err)
	}

	// Seek, relative seek, rate and loop/ended transitions.
	requireStatus(t, view.SeekTo(1500), wenyi.StatusOK)
	if pos, _ := view.PositionMS(); pos != 1500 {
		t.Fatalf("seek position = %d, want 1500", pos)
	}
	requireStatus(t, view.SeekRelative(-500), wenyi.StatusOK)
	if pos, _ := view.PositionMS(); pos != 1000 {
		t.Fatalf("relative seek = %d, want 1000", pos)
	}
	requireStatus(t, view.SeekRelative(100000), wenyi.StatusOK)
	if pos, _ := view.PositionMS(); pos != 4000 {
		t.Fatalf("clamped seek = %d, want 4000", pos)
	}
	requireStatus(t, view.SeekTo(-1), wenyi.StatusInvalidArgument)
	requireStatus(t, view.SeekTo(0), wenyi.StatusOK)
	requireStatus(t, view.SetPlaybackRate(2), wenyi.StatusOK)
	if rate, _ := view.PlaybackRate(); rate != 2 {
		t.Fatalf("rate = %v, want 2", rate)
	}
	requireStatus(t, view.SetPlaybackRate(0.1), wenyi.StatusInvalidArgument)
	requireStatus(t, view.Play(), wenyi.StatusOK)
	if err := app.Frame(0.1); err != nil {
		t.Fatalf("Frame rate: %v", err)
	}
	if pos, _ := view.PositionMS(); pos != 200 {
		t.Fatalf("rate 2 position = %d, want 200", pos)
	}
	requireStatus(t, view.Pause(), wenyi.StatusOK)
	requireStatus(t, view.SetPlaybackRate(1), wenyi.StatusOK)
	if err := view.SetLoop(false); err != nil {
		t.Fatalf("SetLoop(false): %v", err)
	}
	requireStatus(t, view.SeekTo(3900), wenyi.StatusOK)
	requireStatus(t, view.Play(), wenyi.StatusOK)
	endedBefore := endedCount
	if err := app.Frame(0.2); err != nil {
		t.Fatalf("Frame end: %v", err)
	}
	if state, _ := view.State(); state != wenyi.MediaStateEnded || endedCount != endedBefore+1 {
		t.Fatalf("ended state=%v callbacks=%d want %d", state, endedCount, endedBefore+1)
	}
	requireStatus(t, view.Stop(), wenyi.StatusOK)
	if state, _ := view.State(); state != wenyi.MediaStateStopped {
		t.Fatalf("stopped state = %v", state)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit stop: %v", err)
	}
	img = capture(t, win)
	if got := img.at(int(rect.X)+160, int(rect.Y)+80); !colorNear(got, mediaBg, 1) {
		t.Fatalf("stopped background = %+v, want %+v", got, mediaBg)
	}

	// Volume/mute properties and actions.
	requireStatus(t, view.SetVolume(0.25), wenyi.StatusOK)
	if volume, _ := view.Volume(); volume != 0.25 {
		t.Fatalf("volume = %v, want 0.25", volume)
	}
	requireStatus(t, view.SetVolume(1.5), wenyi.StatusInvalidArgument)
	requireStatus(t, view.SetVolumeAction(0.75), wenyi.StatusOK)
	if volume, _ := view.Volume(); volume != 0.75 {
		t.Fatalf("volume action = %v, want 0.75", volume)
	}
	requireStatus(t, view.Mute(true), wenyi.StatusOK)
	if muted, _ := view.Muted(); !muted {
		t.Fatal("Mute(true) did not mute")
	}
	requireStatus(t, view.ToggleMute(), wenyi.StatusOK)
	if muted, _ := view.Muted(); muted {
		t.Fatal("ToggleMute did not unmute")
	}

	// Controls visibility/pointer transport and keyboard.
	requireStatus(t, view.SetControlsVisible(true), wenyi.StatusOK)
	requireStatus(t, view.SeekTo(0), wenyi.StatusOK)
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit controls: %v", err)
	}
	injectLeftClick(t, win, rect.X+18, rect.Y+182)
	if state, _ := view.State(); state != wenyi.MediaStatePlaying {
		t.Fatalf("play control click state = %v, want playing", state)
	}
	injectLeftClick(t, win, rect.X+18, rect.Y+182)
	if state, _ := view.State(); state != wenyi.MediaStatePaused {
		t.Fatalf("pause control click state = %v, want paused", state)
	}
	mutedBefore := func() bool { v, _ := view.Muted(); return v }()
	injectLeftClick(t, win, rect.X+46, rect.Y+182)
	if muted, _ := view.Muted(); muted == mutedBefore {
		t.Fatal("mute control click did not toggle muted")
	}
	if err := view.Element().Focus(); err != nil {
		t.Fatalf("Focus: %v", err)
	}
	if err := win.InjectKey(wenyi.KeyDown, 32, 0); err != nil {
		t.Fatalf("InjectKey space: %v", err)
	}
	if state, _ := view.State(); state != wenyi.MediaStatePlaying {
		t.Fatalf("space key state = %v, want playing", state)
	}
	if err := win.InjectKey(wenyi.KeyDown, 32, 0); err != nil {
		t.Fatalf("InjectKey space 2: %v", err)
	}
	if state, _ := view.State(); state != wenyi.MediaStatePaused {
		t.Fatalf("space key state = %v, want paused", state)
	}

	// Error and buffering transitions with callbacks.
	errorBefore := errorCount
	requireStatus(t, view.SetSource("test:error"), wenyi.StatusOK)
	if state, _ := view.State(); state != wenyi.MediaStateError {
		t.Fatalf("error source state = %v", state)
	}
	if message, _ := view.ErrorText(); message != "test decode error" {
		t.Fatalf("error text = %q", message)
	}
	if errorCount != errorBefore+1 || lastErrorStatus != wenyi.StatusIO ||
		lastErrorMessage != "test decode error" {
		t.Fatalf("error callbacks count=%d status=%s message=%q",
			errorCount, lastErrorStatus.Name(), lastErrorMessage)
	}
	requireStatus(t, view.Play(), wenyi.StatusInvalidState)
	bufferingBefore := bufferingCount
	requireStatus(t, view.SetSource("test:slow"), wenyi.StatusOK)
	if state, _ := view.State(); state != wenyi.MediaStateLoading {
		t.Fatalf("slow state = %v", state)
	}
	if buffering, _ := view.Buffering(); !buffering {
		t.Fatal("slow buffering = false")
	}
	if bufferingCount != bufferingBefore+1 || !lastBuffering {
		t.Fatalf("buffering callbacks count=%d last=%v", bufferingCount, lastBuffering)
	}
	for i := 0; i < 3; i++ {
		if err := app.Frame(0.1); err != nil {
			t.Fatalf("Frame slow %d: %v", i, err)
		}
	}
	if state, _ := view.State(); state != wenyi.MediaStatePaused {
		t.Fatalf("slow completion state = %v", state)
	}
	if buffering, _ := view.Buffering(); buffering || lastBuffering {
		t.Fatalf("slow completion buffering=%v last=%v", buffering, lastBuffering)
	}

	// Query surface and backend snapshot.
	if state, err := view.QueryState(); err != nil || state != wenyi.MediaStatePaused {
		t.Fatalf("QueryState = %v, %v", state, err)
	}
	if duration, err := view.QueryDuration(); err != nil || duration != 3000 {
		t.Fatalf("QueryDuration = %d, %v", duration, err)
	}
	propPosition, _ := view.PositionMS()
	if position, err := view.QueryPosition(); err != nil || position != propPosition {
		t.Fatalf("QueryPosition = %d, %v, prop=%d", position, err, propPosition)
	}
	info, err := view.QueryBackend()
	if err != nil || !info.Available || info.BackendName != "wenyi-media-test-core" ||
		info.DurationMS != 3000 || info.VideoWidth != 64 || info.VideoHeight != 48 {
		t.Fatalf("QueryBackend = %+v, %v", info, err)
	}
	if unavailableCount != 0 {
		t.Fatalf("fixture emitted %d backend-unavailable callbacks", unavailableCount)
	}
}
