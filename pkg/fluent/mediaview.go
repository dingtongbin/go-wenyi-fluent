// SPDX-License-Identifier: Apache-2.0

package fluent

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// MediaViewProps configures k.MediaView and the registered
// "<namespace>.mediaview" factory. All colors and style values are explicit
// local MediaView properties; zero color/height values keep native defaults
// and nothing is derived from the Kit palette or a theme/ambient scope.
type MediaViewProps struct {
	// Layout. The host defaults to a 320x200 viewport when Width/Height are
	// zero.
	Width     float32
	Height    float32
	MinWidth  float32
	MinHeight float32
	Grow      bool
	Padding   float32

	Source        string
	HideControls  bool
	Autoplay      bool
	Loop          bool
	Volume        float64
	Muted         bool
	PlaybackRate  float64
	AudioOnly     bool
	Background    wenyi.Color
	ControlColor  wenyi.Color
	TrackColor    wenyi.Color
	AccentColor   wenyi.Color
	ControlHeight float32

	// Coarse MediaView event callbacks.
	OnStateChanged       func(state wenyi.MediaState)
	OnMetadataChanged    func(title string)
	OnPositionChanged    func(positionMS int64)
	OnEnded              func()
	OnError              func(status wenyi.Status, message string)
	OnBuffering          func(buffering bool)
	OnBackendUnavailable func(status wenyi.Status, message string)

	// DebugName overrides the component root debug name.
	DebugName string

	paddingBox paddingOption
	paddingSet bool
	volumeSet  bool
	rateSet    bool
}

// MediaViewOption configures k.MediaView.
type MediaViewOption interface{ applyMediaView(*MediaViewProps) }

type mediaViewOptionFunc func(*MediaViewProps)

func (f mediaViewOptionFunc) applyMediaView(p *MediaViewProps) { f(p) }

// MediaSource sets the initial media source URI/path string. Playback is
// delegated by libwenyi to the optional external media core; when no core is
// available the component remains valid in MediaStateError with actionable
// error/backend diagnostics.
func MediaSource(source string) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) { p.Source = source })
}

// MediaControlsVisible shows or hides the built-in transport controls (shown
// by default).
func MediaControlsVisible(visible bool) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) { p.HideControls = !visible })
}

// MediaAutoplay starts playback automatically when a source is set.
func MediaAutoplay(autoplay bool) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) { p.Autoplay = autoplay })
}

// MediaLoop enables or disables looping at end of playback.
func MediaLoop(loop bool) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) { p.Loop = loop })
}

// MediaVolume sets the initial volume in [0, 1]. Calling MediaVolume(0)
// explicitly silences the component; zero props without this option keep the
// native default volume of 1.
func MediaVolume(volume float64) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) {
		p.Volume = volume
		p.volumeSet = true
	})
}

// MediaMuted sets the initial muted state.
func MediaMuted(muted bool) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) { p.Muted = muted })
}

// MediaPlaybackRate sets the initial playback rate in [0.25, 4.0]. Zero keeps
// the native default rate of 1.
func MediaPlaybackRate(rate float64) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) {
		p.PlaybackRate = rate
		p.rateSet = true
	})
}

// MediaAudioOnly suppresses video rendering while still playing audio.
func MediaAudioOnly(audioOnly bool) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) { p.AudioOnly = audioOnly })
}

// MediaBackgroundColor sets the explicit local video background color (zero
// keeps the native default).
func MediaBackgroundColor(color wenyi.Color) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) { p.Background = color })
}

// MediaControlColor sets the explicit local control icon/time color (zero
// keeps the native default).
func MediaControlColor(color wenyi.Color) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) { p.ControlColor = color })
}

// MediaTrackColor sets the explicit local track/duration color (zero keeps the
// native default).
func MediaTrackColor(color wenyi.Color) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) { p.TrackColor = color })
}

// MediaAccentColor sets the explicit local accent/progress color (zero keeps
// the native default).
func MediaAccentColor(color wenyi.Color) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) { p.AccentColor = color })
}

// MediaControlHeight sets the explicit local transport bar height in logical
// pixels (native accepts [20, 120]; zero keeps the native default of 36).
func MediaControlHeight(px float32) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) { p.ControlHeight = px })
}

// OnMediaStateChanged registers a callback for playback state changes.
func OnMediaStateChanged(fn func(state wenyi.MediaState)) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) { p.OnStateChanged = fn })
}

// OnMediaMetadataChanged registers a callback for metadata/title changes.
func OnMediaMetadataChanged(fn func(title string)) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) { p.OnMetadataChanged = fn })
}

// OnMediaPositionChanged registers a callback for throttled position updates
// in milliseconds.
func OnMediaPositionChanged(fn func(positionMS int64)) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) { p.OnPositionChanged = fn })
}

// OnMediaEnded registers a callback for end-of-playback.
func OnMediaEnded(fn func()) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) { p.OnEnded = fn })
}

// OnMediaError registers a callback for playback errors with the negative
// status payload and copied error message.
func OnMediaError(fn func(status wenyi.Status, message string)) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) { p.OnError = fn })
}

// OnMediaBuffering registers a callback for buffering state transitions.
func OnMediaBuffering(fn func(buffering bool)) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) { p.OnBuffering = fn })
}

// OnMediaBackendUnavailable registers a callback for missing/unavailable
// external media-core backend diagnostics.
func OnMediaBackendUnavailable(fn func(status wenyi.Status, message string)) MediaViewOption {
	return mediaViewOptionFunc(func(p *MediaViewProps) { p.OnBackendUnavailable = fn })
}

var (
	_ MediaViewOption = debugNameOption("")
	_ MediaViewOption = widthOption(0)
	_ MediaViewOption = heightOption(0)
	_ MediaViewOption = minWidthOption(0)
	_ MediaViewOption = minHeightOption(0)
	_ MediaViewOption = growOption(false)
	_ MediaViewOption = paddingOption{}
	_ MediaViewOption = backgroundOption(wenyi.Color{})
)

// MediaView is a typed Fluent wrapper around the public wenyi MediaView
// component (type 29). The native library owns painting, transport controls,
// input, accessibility, layout and external media-core loading; this wrapper
// forwards explicit local options, callbacks, properties, actions, queries and
// subscriptions.
type MediaView struct {
	el *wenyi.Element
}

// Element returns the underlying public wenyi MediaView element.
func (m *MediaView) Element() *wenyi.Element {
	if m == nil {
		return nil
	}
	return m.el
}

func (m *MediaView) invalid(op string) error {
	return &wenyi.Error{
		Op:      op,
		Status:  wenyi.StatusInvalidHandle,
		Message: "fluent media view is not initialized",
	}
}

func (m *MediaView) element(op string) (*wenyi.Element, error) {
	if m == nil || m.el == nil {
		return nil, m.invalid(op)
	}
	return m.el, nil
}

func (k *Kit) buildMediaView(parent *wenyi.Element, props MediaViewProps) *MediaView {
	width := props.Width
	if width <= 0 {
		width = 320
	}
	height := props.Height
	if height <= 0 {
		height = 200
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
	debugRoot := componentDebugName(k, "mediaview", props.DebugName)
	el := wenyi.NewMediaView(parent, base)
	setElementDebugName(el, debugRoot)
	view := &MediaView{el: el}
	if el == nil || !el.Valid() || el.Err() != nil {
		return view
	}
	if props.HideControls {
		_ = el.SetMediaControlsVisible(false)
	}
	if props.Autoplay {
		_ = el.SetMediaAutoplay(true)
	}
	if props.Loop {
		_ = el.SetMediaLoop(true)
	}
	if props.Muted {
		_ = el.SetMediaMuted(true)
	}
	if props.volumeSet || props.Volume > 0 {
		_ = el.SetMediaVolume(props.Volume)
	}
	if props.rateSet || props.PlaybackRate > 0 {
		_ = el.SetMediaPlaybackRate(props.PlaybackRate)
	}
	if props.AudioOnly {
		_ = el.SetMediaAudioOnly(true)
	}
	if props.Background != (wenyi.Color{}) {
		_ = el.SetMediaBackgroundColor(props.Background)
	}
	if props.ControlColor != (wenyi.Color{}) {
		_ = el.SetMediaControlColor(props.ControlColor)
	}
	if props.TrackColor != (wenyi.Color{}) {
		_ = el.SetMediaTrackColor(props.TrackColor)
	}
	if props.AccentColor != (wenyi.Color{}) {
		_ = el.SetMediaAccentColor(props.AccentColor)
	}
	if props.ControlHeight > 0 {
		_ = el.SetMediaControlHeight(props.ControlHeight)
	}
	// Subscribe before opening the source so initial state/metadata/backend
	// diagnostics reach the configured callbacks.
	if props.OnStateChanged != nil {
		_, _ = el.OnMediaStateChanged(props.OnStateChanged)
	}
	if props.OnMetadataChanged != nil {
		_, _ = el.OnMediaMetadataChanged(props.OnMetadataChanged)
	}
	if props.OnPositionChanged != nil {
		_, _ = el.OnMediaPositionChanged(props.OnPositionChanged)
	}
	if props.OnEnded != nil {
		_, _ = el.OnMediaEnded(props.OnEnded)
	}
	if props.OnError != nil {
		_, _ = el.OnMediaError(props.OnError)
	}
	if props.OnBuffering != nil {
		_, _ = el.OnMediaBuffering(props.OnBuffering)
	}
	if props.OnBackendUnavailable != nil {
		_, _ = el.OnMediaBackendUnavailable(props.OnBackendUnavailable)
	}
	if props.Source != "" {
		_ = el.SetMediaSource(props.Source)
	}
	return view
}

// MediaView builds a Fluent-styled audio/video player over the public wenyi
// MediaView component (type 29). The kit supplies explicit local layout,
// source, transport/visibility/playback options, explicit local colors and
// coarse callbacks; codecs/audio devices remain in an optional external
// media-core plugin loaded by libwenyi. Missing cores leave the component in
// MediaStateError with structured diagnostics instead of failing creation.
func (k *Kit) MediaView(parent *wenyi.Element, opts ...MediaViewOption) *MediaView {
	props := MediaViewProps{}
	for _, opt := range opts {
		if opt != nil {
			opt.applyMediaView(&props)
		}
	}
	return k.buildMediaView(parent, props)
}

// SetSource sets WY_PROP_MEDIA_SOURCE.
func (m *MediaView) SetSource(source string) error {
	el, err := m.element("fluent.MediaView.SetSource")
	if err != nil {
		return err
	}
	return el.SetMediaSource(source)
}

// Source returns WY_PROP_MEDIA_SOURCE.
func (m *MediaView) Source() (string, error) {
	el, err := m.element("fluent.MediaView.Source")
	if err != nil {
		return "", err
	}
	return el.MediaSource()
}

// State returns WY_PROP_MEDIA_STATE.
func (m *MediaView) State() (wenyi.MediaState, error) {
	el, err := m.element("fluent.MediaView.State")
	if err != nil {
		return wenyi.MediaStateIdle, err
	}
	return el.MediaState()
}

// PositionMS returns WY_PROP_MEDIA_POSITION_MS.
func (m *MediaView) PositionMS() (int64, error) {
	el, err := m.element("fluent.MediaView.PositionMS")
	if err != nil {
		return 0, err
	}
	return el.MediaPositionMS()
}

// DurationMS returns WY_PROP_MEDIA_DURATION_MS.
func (m *MediaView) DurationMS() (int64, error) {
	el, err := m.element("fluent.MediaView.DurationMS")
	if err != nil {
		return 0, err
	}
	return el.MediaDurationMS()
}

// Volume returns WY_PROP_MEDIA_VOLUME.
func (m *MediaView) Volume() (float64, error) {
	el, err := m.element("fluent.MediaView.Volume")
	if err != nil {
		return 0, err
	}
	return el.MediaVolume()
}

// SetVolume sets WY_PROP_MEDIA_VOLUME (range [0, 1]).
func (m *MediaView) SetVolume(volume float64) error {
	el, err := m.element("fluent.MediaView.SetVolume")
	if err != nil {
		return err
	}
	return el.SetMediaVolume(volume)
}

// SetVolumeAction invokes WY_ACTION_MEDIA_SET_VOLUME with a volume in [0, 1].
func (m *MediaView) SetVolumeAction(volume float64) error {
	el, err := m.element("fluent.MediaView.SetVolumeAction")
	if err != nil {
		return err
	}
	return el.MediaSetVolume(volume)
}

// Muted returns WY_PROP_MEDIA_MUTED.
func (m *MediaView) Muted() (bool, error) {
	el, err := m.element("fluent.MediaView.Muted")
	if err != nil {
		return false, err
	}
	return el.MediaMuted()
}

// SetMuted sets WY_PROP_MEDIA_MUTED.
func (m *MediaView) SetMuted(muted bool) error {
	el, err := m.element("fluent.MediaView.SetMuted")
	if err != nil {
		return err
	}
	return el.SetMediaMuted(muted)
}

// Mute invokes WY_ACTION_MEDIA_MUTE with an explicit bool argument.
func (m *MediaView) Mute(muted bool) error {
	el, err := m.element("fluent.MediaView.Mute")
	if err != nil {
		return err
	}
	return el.MediaMute(muted)
}

// ToggleMute invokes WY_ACTION_MEDIA_MUTE without arguments.
func (m *MediaView) ToggleMute() error {
	el, err := m.element("fluent.MediaView.ToggleMute")
	if err != nil {
		return err
	}
	return el.MediaToggleMute()
}

// Loop returns WY_PROP_MEDIA_LOOP.
func (m *MediaView) Loop() (bool, error) {
	el, err := m.element("fluent.MediaView.Loop")
	if err != nil {
		return false, err
	}
	return el.MediaLoop()
}

// SetLoop sets WY_PROP_MEDIA_LOOP.
func (m *MediaView) SetLoop(loop bool) error {
	el, err := m.element("fluent.MediaView.SetLoop")
	if err != nil {
		return err
	}
	return el.SetMediaLoop(loop)
}

// Autoplay returns WY_PROP_MEDIA_AUTOPLAY.
func (m *MediaView) Autoplay() (bool, error) {
	el, err := m.element("fluent.MediaView.Autoplay")
	if err != nil {
		return false, err
	}
	return el.MediaAutoplay()
}

// SetAutoplay sets WY_PROP_MEDIA_AUTOPLAY.
func (m *MediaView) SetAutoplay(autoplay bool) error {
	el, err := m.element("fluent.MediaView.SetAutoplay")
	if err != nil {
		return err
	}
	return el.SetMediaAutoplay(autoplay)
}

// PlaybackRate returns WY_PROP_MEDIA_PLAYBACK_RATE.
func (m *MediaView) PlaybackRate() (float64, error) {
	el, err := m.element("fluent.MediaView.PlaybackRate")
	if err != nil {
		return 0, err
	}
	return el.MediaPlaybackRate()
}

// SetPlaybackRate sets WY_PROP_MEDIA_PLAYBACK_RATE (range [0.25, 4.0]).
func (m *MediaView) SetPlaybackRate(rate float64) error {
	el, err := m.element("fluent.MediaView.SetPlaybackRate")
	if err != nil {
		return err
	}
	return el.SetMediaPlaybackRate(rate)
}

// ControlsVisible returns WY_PROP_MEDIA_CONTROLS_VISIBLE.
func (m *MediaView) ControlsVisible() (bool, error) {
	el, err := m.element("fluent.MediaView.ControlsVisible")
	if err != nil {
		return false, err
	}
	return el.MediaControlsVisible()
}

// SetControlsVisible sets WY_PROP_MEDIA_CONTROLS_VISIBLE.
func (m *MediaView) SetControlsVisible(visible bool) error {
	el, err := m.element("fluent.MediaView.SetControlsVisible")
	if err != nil {
		return err
	}
	return el.SetMediaControlsVisible(visible)
}

// HasAudio returns WY_PROP_MEDIA_HAS_AUDIO.
func (m *MediaView) HasAudio() (bool, error) {
	el, err := m.element("fluent.MediaView.HasAudio")
	if err != nil {
		return false, err
	}
	return el.MediaHasAudio()
}

// HasVideo returns WY_PROP_MEDIA_HAS_VIDEO.
func (m *MediaView) HasVideo() (bool, error) {
	el, err := m.element("fluent.MediaView.HasVideo")
	if err != nil {
		return false, err
	}
	return el.MediaHasVideo()
}

// VideoWidth returns WY_PROP_MEDIA_VIDEO_WIDTH.
func (m *MediaView) VideoWidth() (int, error) {
	el, err := m.element("fluent.MediaView.VideoWidth")
	if err != nil {
		return 0, err
	}
	return el.MediaVideoWidth()
}

// VideoHeight returns WY_PROP_MEDIA_VIDEO_HEIGHT.
func (m *MediaView) VideoHeight() (int, error) {
	el, err := m.element("fluent.MediaView.VideoHeight")
	if err != nil {
		return 0, err
	}
	return el.MediaVideoHeight()
}

// VideoSize returns WY_PROP_MEDIA_VIDEO_WIDTH and WY_PROP_MEDIA_VIDEO_HEIGHT.
func (m *MediaView) VideoSize() (width, height int, err error) {
	width, err = m.VideoWidth()
	if err != nil {
		return 0, 0, err
	}
	height, err = m.VideoHeight()
	if err != nil {
		return 0, 0, err
	}
	return width, height, nil
}

// Title returns WY_PROP_MEDIA_TITLE.
func (m *MediaView) Title() (string, error) {
	el, err := m.element("fluent.MediaView.Title")
	if err != nil {
		return "", err
	}
	return el.MediaTitle()
}

// ErrorText returns WY_PROP_MEDIA_ERROR.
func (m *MediaView) ErrorText() (string, error) {
	el, err := m.element("fluent.MediaView.ErrorText")
	if err != nil {
		return "", err
	}
	return el.MediaError()
}

// Buffering returns WY_PROP_MEDIA_BUFFERING.
func (m *MediaView) Buffering() (bool, error) {
	el, err := m.element("fluent.MediaView.Buffering")
	if err != nil {
		return false, err
	}
	return el.MediaBuffering()
}

// AudioOnly returns WY_PROP_MEDIA_AUDIO_ONLY.
func (m *MediaView) AudioOnly() (bool, error) {
	el, err := m.element("fluent.MediaView.AudioOnly")
	if err != nil {
		return false, err
	}
	return el.MediaAudioOnly()
}

// SetAudioOnly sets WY_PROP_MEDIA_AUDIO_ONLY.
func (m *MediaView) SetAudioOnly(audioOnly bool) error {
	el, err := m.element("fluent.MediaView.SetAudioOnly")
	if err != nil {
		return err
	}
	return el.SetMediaAudioOnly(audioOnly)
}

// BackendAvailable returns WY_PROP_MEDIA_BACKEND_AVAILABLE.
func (m *MediaView) BackendAvailable() (bool, error) {
	el, err := m.element("fluent.MediaView.BackendAvailable")
	if err != nil {
		return false, err
	}
	return el.MediaBackendAvailable()
}

// BackendName returns WY_PROP_MEDIA_BACKEND_NAME.
func (m *MediaView) BackendName() (string, error) {
	el, err := m.element("fluent.MediaView.BackendName")
	if err != nil {
		return "", err
	}
	return el.MediaBackendName()
}

// BackgroundColor returns WY_PROP_MEDIA_BACKGROUND_COLOR.
func (m *MediaView) BackgroundColor() (wenyi.Color, error) {
	el, err := m.element("fluent.MediaView.BackgroundColor")
	if err != nil {
		return wenyi.Color{}, err
	}
	return el.MediaBackgroundColor()
}

// SetBackgroundColor sets the explicit local video background color.
func (m *MediaView) SetBackgroundColor(color wenyi.Color) error {
	el, err := m.element("fluent.MediaView.SetBackgroundColor")
	if err != nil {
		return err
	}
	return el.SetMediaBackgroundColor(color)
}

// ControlColor returns WY_PROP_MEDIA_CONTROL_COLOR.
func (m *MediaView) ControlColor() (wenyi.Color, error) {
	el, err := m.element("fluent.MediaView.ControlColor")
	if err != nil {
		return wenyi.Color{}, err
	}
	return el.MediaControlColor()
}

// SetControlColor sets the explicit local control icon/time color.
func (m *MediaView) SetControlColor(color wenyi.Color) error {
	el, err := m.element("fluent.MediaView.SetControlColor")
	if err != nil {
		return err
	}
	return el.SetMediaControlColor(color)
}

// TrackColor returns WY_PROP_MEDIA_TRACK_COLOR.
func (m *MediaView) TrackColor() (wenyi.Color, error) {
	el, err := m.element("fluent.MediaView.TrackColor")
	if err != nil {
		return wenyi.Color{}, err
	}
	return el.MediaTrackColor()
}

// SetTrackColor sets the explicit local track/duration color.
func (m *MediaView) SetTrackColor(color wenyi.Color) error {
	el, err := m.element("fluent.MediaView.SetTrackColor")
	if err != nil {
		return err
	}
	return el.SetMediaTrackColor(color)
}

// AccentColor returns WY_PROP_MEDIA_ACCENT_COLOR.
func (m *MediaView) AccentColor() (wenyi.Color, error) {
	el, err := m.element("fluent.MediaView.AccentColor")
	if err != nil {
		return wenyi.Color{}, err
	}
	return el.MediaAccentColor()
}

// SetAccentColor sets the explicit local accent/progress color.
func (m *MediaView) SetAccentColor(color wenyi.Color) error {
	el, err := m.element("fluent.MediaView.SetAccentColor")
	if err != nil {
		return err
	}
	return el.SetMediaAccentColor(color)
}

// ControlHeight returns WY_PROP_MEDIA_CONTROL_HEIGHT.
func (m *MediaView) ControlHeight() (float32, error) {
	el, err := m.element("fluent.MediaView.ControlHeight")
	if err != nil {
		return 0, err
	}
	return el.MediaControlHeight()
}

// SetControlHeight sets WY_PROP_MEDIA_CONTROL_HEIGHT (range [20, 120]).
func (m *MediaView) SetControlHeight(height float32) error {
	el, err := m.element("fluent.MediaView.SetControlHeight")
	if err != nil {
		return err
	}
	return el.SetMediaControlHeight(height)
}

// Play invokes WY_ACTION_MEDIA_PLAY.
func (m *MediaView) Play() error {
	el, err := m.element("fluent.MediaView.Play")
	if err != nil {
		return err
	}
	return el.MediaPlay()
}

// Pause invokes WY_ACTION_MEDIA_PAUSE.
func (m *MediaView) Pause() error {
	el, err := m.element("fluent.MediaView.Pause")
	if err != nil {
		return err
	}
	return el.MediaPause()
}

// Stop invokes WY_ACTION_MEDIA_STOP.
func (m *MediaView) Stop() error {
	el, err := m.element("fluent.MediaView.Stop")
	if err != nil {
		return err
	}
	return el.MediaStop()
}

// Toggle invokes WY_ACTION_MEDIA_TOGGLE.
func (m *MediaView) Toggle() error {
	el, err := m.element("fluent.MediaView.Toggle")
	if err != nil {
		return err
	}
	return el.MediaToggle()
}

// SeekTo invokes WY_ACTION_MEDIA_SEEK with an absolute millisecond position.
func (m *MediaView) SeekTo(positionMS int64) error {
	el, err := m.element("fluent.MediaView.SeekTo")
	if err != nil {
		return err
	}
	return el.MediaSeek(positionMS)
}

// SeekRelative invokes WY_ACTION_MEDIA_SEEK_RELATIVE with a signed millisecond
// delta.
func (m *MediaView) SeekRelative(deltaMS int64) error {
	el, err := m.element("fluent.MediaView.SeekRelative")
	if err != nil {
		return err
	}
	return el.MediaSeekRelative(deltaMS)
}

// Reload invokes WY_ACTION_MEDIA_RELOAD.
func (m *MediaView) Reload() error {
	el, err := m.element("fluent.MediaView.Reload")
	if err != nil {
		return err
	}
	return el.MediaReload()
}

// QueryState returns WY_QUERY_MEDIA_STATE.
func (m *MediaView) QueryState() (wenyi.MediaState, error) {
	el, err := m.element("fluent.MediaView.QueryState")
	if err != nil {
		return wenyi.MediaStateIdle, err
	}
	return el.MediaQueryState()
}

// QueryPosition returns WY_QUERY_MEDIA_POSITION.
func (m *MediaView) QueryPosition() (int64, error) {
	el, err := m.element("fluent.MediaView.QueryPosition")
	if err != nil {
		return 0, err
	}
	return el.MediaQueryPosition()
}

// QueryDuration returns WY_QUERY_MEDIA_DURATION.
func (m *MediaView) QueryDuration() (int64, error) {
	el, err := m.element("fluent.MediaView.QueryDuration")
	if err != nil {
		return 0, err
	}
	return el.MediaQueryDuration()
}

// Backend returns the WY_QUERY_MEDIA_BACKEND snapshot.
func (m *MediaView) Backend() (wenyi.MediaBackendInfo, error) {
	el, err := m.element("fluent.MediaView.Backend")
	if err != nil {
		return wenyi.MediaBackendInfo{}, err
	}
	return el.MediaBackend()
}

// QueryBackend is an alias for Backend.
func (m *MediaView) QueryBackend() (wenyi.MediaBackendInfo, error) {
	return m.Backend()
}

// OnStateChanged subscribes to media state changes.
func (m *MediaView) OnStateChanged(fn func(state wenyi.MediaState)) (*wenyi.Subscription, error) {
	el, err := m.element("fluent.MediaView.OnStateChanged")
	if err != nil {
		return nil, err
	}
	return el.OnMediaStateChanged(fn)
}

// OnMetadataChanged subscribes to metadata/title changes.
func (m *MediaView) OnMetadataChanged(fn func(title string)) (*wenyi.Subscription, error) {
	el, err := m.element("fluent.MediaView.OnMetadataChanged")
	if err != nil {
		return nil, err
	}
	return el.OnMediaMetadataChanged(fn)
}

// OnPositionChanged subscribes to throttled position updates.
func (m *MediaView) OnPositionChanged(fn func(positionMS int64)) (*wenyi.Subscription, error) {
	el, err := m.element("fluent.MediaView.OnPositionChanged")
	if err != nil {
		return nil, err
	}
	return el.OnMediaPositionChanged(fn)
}

// OnEnded subscribes to end-of-playback events.
func (m *MediaView) OnEnded(fn func()) (*wenyi.Subscription, error) {
	el, err := m.element("fluent.MediaView.OnEnded")
	if err != nil {
		return nil, err
	}
	return el.OnMediaEnded(fn)
}

// OnError subscribes to playback error events.
func (m *MediaView) OnError(fn func(status wenyi.Status, message string)) (*wenyi.Subscription, error) {
	el, err := m.element("fluent.MediaView.OnError")
	if err != nil {
		return nil, err
	}
	return el.OnMediaError(fn)
}

// OnBuffering subscribes to buffering state transitions.
func (m *MediaView) OnBuffering(fn func(buffering bool)) (*wenyi.Subscription, error) {
	el, err := m.element("fluent.MediaView.OnBuffering")
	if err != nil {
		return nil, err
	}
	return el.OnMediaBuffering(fn)
}

// OnBackendUnavailable subscribes to backend-unavailable diagnostics.
func (m *MediaView) OnBackendUnavailable(fn func(status wenyi.Status, message string)) (*wenyi.Subscription, error) {
	el, err := m.element("fluent.MediaView.OnBackendUnavailable")
	if err != nil {
		return nil, err
	}
	return el.OnMediaBackendUnavailable(fn)
}
