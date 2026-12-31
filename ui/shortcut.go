package vlenyui

import (
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// KeyChord is one chord of a shortcut: the modifiers held and the key pressed
// with them. The key is a position on the keyboard, not the character the
// layout types there, so a chord recorded on one layout keeps working on
// another; the display name comes from the position instead.
type KeyChord struct {
	// Mods are the modifiers held with the key. Rendering always puts them in
	// one order, whatever order the user pressed them in.
	Mods ui.Modifiers
	// Code is the key by position, as ui.KeyCode names it.
	Code ui.KeyCode
}

// Shortcut is a keybinding: one chord for a plain shortcut, or several for a
// chorded one such as Ctrl+K Ctrl+C. A nil Shortcut is unbound.
type Shortcut []KeyChord

// Equal reports whether s and o hold the same chords in the same order.
func (s Shortcut) Equal(o Shortcut) bool { return slices.Equal(s, o) }

// ShortcutPlatform picks how a shortcut is written: the Mac's symbols or the
// text of the other systems.
type ShortcutPlatform int

const (
	// ShortcutPlatformAuto follows the window's system and its shortcut
	// modifier: Mac symbols where Command is the shortcut modifier, else
	// Ctrl, Alt, Shift and Win or Super.
	ShortcutPlatformAuto ShortcutPlatform = iota
	ShortcutPlatformMac
	ShortcutPlatformWindows
	ShortcutPlatformLinux
)

// platform resolves the automatic choice.
func (p ShortcutPlatform) platform() ShortcutPlatform {
	switch p {
	case ShortcutPlatformMac, ShortcutPlatformWindows, ShortcutPlatformLinux:
		return p
	}
	if ui.Cmd == ui.Super {
		return ShortcutPlatformMac
	}
	if runtime.GOOS == "windows" {
		return ShortcutPlatformWindows
	}
	return ShortcutPlatformLinux
}

// ShortcutStatus is what a validator says about a shortcut.
type ShortcutStatus int

const (
	// ShortcutValid means the shortcut may be used.
	ShortcutValid ShortcutStatus = iota
	// ShortcutWarning means it can be used but competes with something else,
	// as another command that shares it.
	ShortcutWarning
	// ShortcutError means it cannot be used as it is.
	ShortcutError
)

// ShortcutCheck is a validator's answer: a status and, when it is not valid,
// the line the control shows under itself.
type ShortcutCheck struct {
	Status  ShortcutStatus
	Message string
}

// ShortcutRecorderProps is a recorder's rules, text and callbacks. The zero
// value records one chord, allows no unmodified character key and no Escape,
// shows no placeholder, and offers no clear or reset action.
type ShortcutRecorderProps struct {
	// MaxChords is how many chords one shortcut may have. Zero and negative
	// take one; two gives the VS Code style Ctrl+K Ctrl+C.
	MaxChords int
	// ChordTimeout is how long the recorder waits for the next chord. Zero and
	// negative take 1500 ms.
	ChordTimeout time.Duration
	// AllowSingleKey records a character key with no modifier, such as K or 1.
	// Function, navigation and editing keys need no modifier either way.
	AllowSingleKey bool
	// AllowEscape records Escape itself. Off, Escape cancels the recording, and
	// only losing the focus or a click outside leaves it.
	AllowEscape bool
	// Clearable offers the clear action while the recorder has a value.
	Clearable bool
	// Resettable offers the reset action while the value differs from Default.
	Resettable bool
	// Default is the reset target and, without a value pointer, the initial
	// value.
	Default Shortcut
	// Platform picks how keycaps are written. Auto follows the system.
	Platform ShortcutPlatform
	// Placeholder shows while the recorder has no value. Empty draws nothing.
	Placeholder string
	// RecordingText shows while the recorder waits for the first key. Empty
	// draws nothing; the idle keycaps stay hidden either way.
	RecordingText string
	// Label names the recorder for assistive technology. The kit draws no
	// visible label of its own; empty leaves the button unnamed.
	Label string
	// RecordLabel names the record action for assistive technology and shows as
	// its tooltip. Empty leaves it unnamed, which a screen reader user cannot
	// find.
	RecordLabel string
	// ClearLabel names the clear action for assistive technology and shows as
	// its tooltip. Empty leaves it unnamed, which a screen reader user cannot
	// find.
	ClearLabel string
	// ResetLabel names the reset action for assistive technology and shows as
	// its tooltip. Empty leaves it unnamed.
	ResetLabel string
	// Width sets the recorder's width in DIPs. Zero leaves it to the parent
	// layout.
	Width float32
	// Disabled blocks the recorder and its actions.
	Disabled bool
	// OnChange runs when a recording completes, and when the clear or reset
	// action changes the value. It gets a copy of the new value.
	OnChange func(Shortcut)
	// OnRecordingChange reports entering and leaving the recording state. A
	// host app stops its global shortcut dispatcher while true: the keys a
	// recorder must see are the ones a shortcut would otherwise take first.
	OnRecordingChange func(recording bool)
	// OnPreview reports the recording's partial value and the modifiers held
	// right now. The kit calls it when either changes, not every frame.
	OnPreview func(chords Shortcut, mods ui.Modifiers)
	// Validate checks a completed value. The kit calls it on the render path
	// while a value is set, so keep it cheap and free of side effects. A
	// warning or error whose Message is not empty draws a non-blocking bar.
	Validate func(Shortcut) ShortcutCheck
	// RenderConflict replaces the default conflict bar. It gets the check the
	// validator returned; nil draws the default bar, with ConflictActions in
	// it.
	RenderConflict func(check ShortcutCheck) ui.Element
	// ConflictActions builds actions in the default conflict bar, such as a
	// button that overrides the conflicting binding. It runs only while the
	// bar shows.
	ConflictActions func()
	// RenderKeycap replaces the kit's keycap. text is the modifier's or key's
	// display name, and chord is the chord it belongs to.
	RenderKeycap func(chord KeyChord, text string) ui.Element
}

// shortcutRecorderState is what a recorder keeps between frames. The value
// stays out of the app when the caller passes a nil value pointer.
type shortcutRecorderState struct {
	value     Shortcut
	recording bool
	pending   Shortcut
	waiting   bool
	deadline  time.Time

	previewed     bool
	previewChords Shortcut
	previewMods   ui.Modifiers
}

// Equal reports whether x and y hold the same recorder state. The chord
// deadline and the last announced modifier text stay out: no binding reads
// them, and a write that only moves the deadline wakes nothing.
func (x shortcutRecorderState) Equal(y shortcutRecorderState) bool {
	return x.recording == y.recording && x.waiting == y.waiting &&
		x.previewed == y.previewed && x.previewMods == y.previewMods &&
		x.value.Equal(y.value) && x.pending.Equal(y.pending) &&
		x.previewChords.Equal(y.previewChords)
}

// shortcutFaceKey is what the recorder's face draws: the committed or pending
// chords, the waiting mark, and the modifiers held while recording.
type shortcutFaceKey struct {
	recording bool
	value     Shortcut
	pending   Shortcut
	waiting   bool
	mods      ui.Modifiers
}

// Equal reports whether k and o draw the same face.
func (k shortcutFaceKey) Equal(o shortcutFaceKey) bool {
	return k.recording == o.recording && k.waiting == o.waiting && k.mods == o.mods &&
		k.value.Equal(o.value) && k.pending.Equal(o.pending)
}

// shortcutPadX is the recorder's inner inset at the start. It matches the
// single-line control inset so a recorder lines up with an Input in a form.
const shortcutPadX = controlPadX

// shortcutActionSize is the clear and reset action's box, smaller than a field
// so it sits inside the 32-high row without padding it.
const shortcutActionSize float32 = 24

// shortcutKeyGap is the air between the recorder's body and its action
// buttons.
const shortcutKeyGap float32 = 4

// shortcutFaceGap is the air between keycaps, the plus signs and the waiting
// marker inside the body. Keycaps carry their own padding, so this only has to
// keep the punctuation from touching them.
const shortcutFaceGap float32 = 2

// shortcutConflictGap is the air between the recorder and its conflict bar.
const shortcutConflictGap float32 = 6

// shortcutDefaultChordTimeout is the wait between chords when the caller sets
// none, the span VS Code uses for its chorded shortcuts.
const shortcutDefaultChordTimeout = 1500 * time.Millisecond

// shortcutModMask is the modifiers a chord stores.
const shortcutModMask = ui.Ctrl | ui.Alt | ui.Shift | ui.Super

// ShortcutRecorder edits *value as a VS Code keybinding input. A click on the
// body, or Enter or Space while it has the focus, starts recording: the next
// key with its modifiers becomes the shortcut, and a second chord waits
// ChordTimeout for its partner when MaxChords is more than one. Escape cancels
// and leaves the previous value, and losing the focus does the same. While
// recording, every key goes to the recorder rather than the focus's page.
//
// The body is a button, so it takes the focus by Tab and assistive technology
// reads its value and state. The clear and reset actions appear on hover or
// while the recorder has the focus; they are named by ClearLabel and
// ResetLabel. The conflict bar under the recorder is non-blocking.
//
// A nil value lets the recorder own its value from Default and report every
// change through OnChange. A non-nil value is the caller's: the recorder syncs
// from it, writes a completed recording into it, and leaves it alone while a
// recording is in progress.
//
// The recorder sees the keys the focus's page and the elements around it leave.
// A window shortcut registered before the recorder, or a system shortcut, is
// taken before the recorder sees it; OnRecordingChange is how a host app stops
// its own dispatcher while the recorder works, and a host that records
// shortcuts it also handles must do so. Escape is the exception: when it is
// allowed as a key, only a blur or a click outside leaves recording.
func ShortcutRecorder(value *ui.Signal[Shortcut], p ShortcutRecorderProps) ui.Element {
	c := ui.Current()
	tk := theme.Snapshot()
	plat := p.Platform.platform()

	maxChords := p.MaxChords
	if maxChords <= 0 {
		maxChords = 1
	}
	timeout := p.ChordTimeout
	if timeout <= 0 {
		timeout = shortcutDefaultChordTimeout
	}

	outer := ui.Column().Style(s.Width(s.Fill), s.Gap(shortcutConflictGap), s.NoShrink(true)).Disabled(p.Disabled)
	outer.Children(func() {
		root := ui.Row().Style(s.Width(s.Fill), s.Gap(shortcutKeyGap), s.Align(s.Center))
		// The state starts from the caller's value when it has one; the
		// Watch below follows later changes. A build only reads, so the
		// initial value is taken with Peek.
		initial := cloneShortcut(p.Default)
		if value != nil {
			initial = cloneShortcut(value.Peek())
		}
		st := ui.NewSignalFunc(shortcutRecorderState{value: initial}, shortcutRecorderState.Equal)
		hovered := ui.NewSignal(false)
		focused := ui.NewSignal(false)
		var timerCancel func()
		ui.OnCleanup(func() {
			if timerCancel != nil {
				timerCancel()
			}
		})
		// A recorder that goes away while it records ends the recording, as
		// one disabled under it does: report it so the host resumes the
		// shortcuts it paused. A rebuild starts from a fresh, stopped state.
		if p.OnRecordingChange != nil {
			ui.OnCleanup(func() {
				if st.Peek().recording {
					p.OnRecordingChange(false)
				}
			})
		}
		if value != nil {
			ui.WatchFunc(func() Shortcut { return value.Get() }, func(v, _ Shortcut) {
				st.Update(func(x shortcutRecorderState) shortcutRecorderState {
					if !x.recording {
						x.value = cloneShortcut(v)
					}
					return x
				})
			}, Shortcut.Equal)
		}
		// Modifier changes arrive as their own event, not as a key: report
		// them to OnPreview while recording, as the held keycaps show them.
		ui.Watch(func() ui.Modifiers { return c.Modifiers() & shortcutModMask }, func(mods, _ ui.Modifiers) {
			x := st.Peek()
			if !x.recording {
				return
			}
			if x.previewed && x.previewMods == mods && x.previewChords.Equal(x.pending) {
				return
			}
			st.Update(func(v shortcutRecorderState) shortcutRecorderState {
				v.previewed = true
				v.previewChords = cloneShortcut(v.pending)
				v.previewMods = mods
				return v
			})
			if p.OnPreview != nil {
				p.OnPreview(cloneShortcut(x.pending), mods)
			}
		})

		stopTimer := func() {
			if timerCancel != nil {
				timerCancel()
				timerCancel = nil
			}
		}
		finish := func(chords Shortcut) {
			stopTimer()
			v := cloneShortcut(chords)
			st.Update(func(x shortcutRecorderState) shortcutRecorderState {
				x.value = v
				x.recording = false
				x.pending = nil
				x.waiting = false
				x.deadline = time.Time{}
				x.previewed = false
				return x
			})
			if value != nil {
				value.Set(cloneShortcut(v))
			}
			if p.OnChange != nil {
				p.OnChange(cloneShortcut(v))
			}
			if p.OnRecordingChange != nil {
				p.OnRecordingChange(false)
			}
			if text := v.Text(plat); text != "" {
				c.Announce(text)
			}
		}
		cancel := func() {
			if !st.Peek().recording {
				return
			}
			stopTimer()
			st.Update(func(x shortcutRecorderState) shortcutRecorderState {
				x.recording = false
				x.pending = nil
				x.waiting = false
				x.deadline = time.Time{}
				x.previewed = false
				if value != nil {
					x.value = cloneShortcut(value.Peek())
				}
				return x
			})
			if p.OnRecordingChange != nil {
				p.OnRecordingChange(false)
			}
		}
		start := func() {
			if st.Peek().recording || p.Disabled {
				return
			}
			st.Update(func(x shortcutRecorderState) shortcutRecorderState {
				x.recording = true
				x.pending = nil
				x.waiting = false
				x.deadline = time.Time{}
				x.previewed = false
				return x
			})
			if p.OnRecordingChange != nil {
				p.OnRecordingChange(true)
			}
			c.Announce(p.RecordingText)
		}
		// A chord that waits past its deadline ends with the chords it has.
		schedule := func(d time.Duration) {
			stopTimer()
			timerCancel = c.After(d, func() {
				timerCancel = nil
				x := st.Peek()
				if x.recording && x.waiting {
					finish(x.pending)
				}
			})
		}

		clear := func() {
			st.Update(func(x shortcutRecorderState) shortcutRecorderState {
				x.value = nil
				return x
			})
			if value != nil {
				value.Set(nil)
			}
			if p.OnChange != nil {
				p.OnChange(nil)
			}
		}
		reset := func() {
			v := cloneShortcut(p.Default)
			st.Update(func(x shortcutRecorderState) shortcutRecorderState {
				x.value = v
				return x
			})
			if value != nil {
				value.Set(cloneShortcut(v))
			}
			if p.OnChange != nil {
				p.OnChange(cloneShortcut(v))
			}
			if text := v.Text(plat); text != "" {
				c.Announce(text)
			}
		}

		// MyGo mounts a base on the parent that is current when it is built,
		// so the body lives in the row's Children closure: building it beside
		// the row would make it a sibling below the box.
		look := ui.NewSignal(shortcutFieldOf(tk))
		// The field's colors are captured as a plain value: the style below
		// runs outside a window when a signal changes, where theme.Of cannot
		// run. A theme change is read here, in a watch that does run in the
		// window, and the new colors restyle the field.
		ui.Watch(func() *theme.Tokens { return theme.Of() }, func(next, _ *theme.Tokens) {
			look.Set(shortcutFieldOf(next))
		})
		root.Style(
			s.Height(InlineHeight), s.Padding(0, shortcutPadX), s.PaddingEnd(4),
			s.Radius(tk.RadiusSM), s.BorderWidth(1),
			s.FontSize(theme.FontSize),
			s.TextColor(s.Palette.Text),
			s.Dynamic(func() s.Attr {
				cur := look.Get()
				if st.Get().recording {
					return s.Of(s.Background(cur.recordingBG), s.BorderColor(cur.recordingBorder))
				}
				attrs := []s.Attr{s.Background(cur.restBG), s.BorderColor(cur.restBorder)}
				if hovered.Get() {
					attrs = append(attrs, s.Background(cur.hoverBG), s.BorderColor(cur.hoverBorder))
				}
				if focused.Get() {
					attrs = append(attrs, s.BorderColor(cur.focusBorder))
				}
				return s.Of(attrs...)
			}),
		)
		active := ui.NewMemo(func() bool { return st.Get().recording || focused.Get() })
		shortcutEdge(root, active)
		// The whole field hovers, actions included: moving from the body onto
		// an action must not hide the actions under the pointer.
		root.OnHover(func(in bool) { hovered.Set(in) })
		root.Children(func() {
			body := ui.ButtonBase().Style(
				s.Grow(1), s.Height(InlineHeight), s.Align(s.Center), s.Justify(s.Start), s.Gap(shortcutFaceGap),
				s.Background(s.Transparent),
			).FocusRing(false).Disabled(p.Disabled)
			withLabel(body, p.Label)
			body.OnKey(func(ev ui.KeyEvent) bool {
				x := st.Peek()
				// A held key repeats; the recorder hears each repeat as a new
				// press, so swallow them and keep the first chord.
				if shortcutHeldKey(x.recording, ev.Repeat) {
					return true
				}
				if !x.recording {
					return false
				}
				code := shortcutEventCode(ev)
				if !shortcutRecordableCode(code) {
					return true
				}
				mods := ev.Mods & shortcutModMask
				if code == ui.CodeEscape && !p.AllowEscape {
					cancel()
					return true
				}
				// Enter ends a chorded recording with the chords so far, as
				// VS Code's chord prompt does; a modified Enter still records.
				if x.waiting && code == ui.CodeEnter && mods == 0 {
					finish(x.pending)
					return true
				}
				if mods == 0 && !p.AllowSingleKey && shortcutCharacterCode(code) {
					return true
				}
				pending := append(cloneShortcut(x.pending), KeyChord{Mods: mods, Code: code})
				waiting := len(pending) < maxChords
				st.Update(func(v shortcutRecorderState) shortcutRecorderState {
					v.pending = pending
					v.waiting = waiting
					v.deadline = time.Time{}
					return v
				})
				if text := pending.Text(plat); text != "" {
					c.Announce(text)
				}
				if p.OnPreview != nil {
					p.OnPreview(cloneShortcut(pending), mods)
				}
				if text := shortcutModifierText(mods, plat); text != "" {
					c.Announce(text)
				}
				if waiting {
					schedule(timeout)
				} else {
					finish(pending)
				}
				return true
			})
			body.OnKeyUp(func(ev ui.KeyEvent) bool {
				return st.Peek().recording
			})
			body.OnFocus(func(on bool) { focused.Set(on) })
			body.OnFocusLeave(func() {
				if st.Peek().recording {
					cancel()
				}
			})

			// A click starts recording; Enter and Space reach it through the
			// button.
			body.OnClick(func() { start() })
			body.Value(func() string { return shortcutRecorderValue(st.Get(), plat) })
			body.Description(func() string {
				x := st.Get()
				return shortcutRecorderDescription(x, p, shortcutRecorderCheck(x, p))
			})
			if p.Disabled {
				body.AccessDisabled(true)
			}
			body.Children(func() {
				ui.DynamicOnFunc(func() shortcutFaceKey {
					x := st.Get()
					k := shortcutFaceKey{recording: x.recording, value: x.value, pending: x.pending, waiting: x.waiting}
					if x.recording {
						k.mods = c.Modifiers() & shortcutModMask
					}
					return k
				}, func(k shortcutFaceKey) {
					shortcutFace(tk, k, p, plat)
				}, shortcutFaceKey.Equal)
			})

			// Actions stay out of the row until the recorder is hovered or
			// focused, so keycaps get the room when the field is idle. They
			// sit in a row of their own: a Show's group alone measures no
			// width, and the body would take the room they show in.
			actions := ui.Row().Style(s.NoShrink(true), s.Gap(shortcutKeyGap))
			actions.Children(func() {
				ui.Show(func() bool {
					x := st.Get()
					return !p.Disabled && !x.recording && (hovered.Get() || focused.Get())
				}, func() {
					ActionIcon(Icon("pencil"), ActionIconProps{
						Title: p.RecordLabel, GlyphSize: 14, BlockSize: shortcutActionSize,
					}).OnClick(func() { start() })
					if p.Clearable {
						ui.Show(func() bool { return len(st.Get().value) > 0 }, func() {
							ActionIcon(Icon("x"), ActionIconProps{
								Title: p.ClearLabel, GlyphSize: 14, BlockSize: shortcutActionSize,
							}).OnClick(func() { clear() })
						})
					}
					if p.Resettable {
						ui.Show(func() bool { return !st.Get().value.Equal(p.Default) }, func() {
							ActionIcon(Icon("rotate-ccw"), ActionIconProps{
								Title: p.ResetLabel, GlyphSize: 14, BlockSize: shortcutActionSize,
							}).OnClick(func() { reset() })
						})
					}
				})
			})
		})

		// The conflict bar belongs to a completed value; recording hides it.
		ui.DynamicOn(func() ShortcutCheck {
			return shortcutRecorderCheck(st.Get(), p)
		}, func(check ShortcutCheck) {
			if check.Status != ShortcutValid && check.Message != "" {
				shortcutConflict(tk, p, check)
			}
		})
	})
	return withWidth(outer, p.Width)
}

// shortcutRecorderCheck validates a completed value, if the caller gave a
// validator and the recorder is not recording.
func shortcutRecorderCheck(x shortcutRecorderState, p ShortcutRecorderProps) ShortcutCheck {
	if !x.recording && len(x.value) > 0 && p.Validate != nil {
		return p.Validate(cloneShortcut(x.value))
	}
	return ShortcutCheck{}
}

// shortcutFace builds the recorder body's content: the committed keycaps, the
// recording's partial keycaps, or the placeholder.
func shortcutFace(tk *theme.Tokens, k shortcutFaceKey, p ShortcutRecorderProps, plat ShortcutPlatform) {
	if !k.recording {
		if len(k.value) > 0 {
			shortcutKeycaps(tk, k.value, p, plat)
			return
		}
		if p.Placeholder != "" {
			ui.Text(p.Placeholder).Style(
				s.FontSize(theme.FontSize),
				s.FixedLineHeight(ControlTextLine), s.SingleLine(true),
				s.TextColor(theme.TextPlaceholder),
			)
		}
		return
	}
	mods := k.mods
	switch {
	case len(k.pending) > 0:
		shortcutKeycaps(tk, k.pending, p, plat)
		if k.waiting {
			shortcutSeparator(tk, ",")
			if mods != 0 {
				shortcutModifierKeycaps(tk, mods, k.pending[len(k.pending)-1], p, plat)
				shortcutPlus(tk)
			}
			shortcutPending(tk)
		}
	case mods != 0:
		shortcutModifierKeycaps(tk, mods, KeyChord{}, p, plat)
		shortcutPlus(tk)
		shortcutPending(tk)
	default:
		if p.RecordingText != "" {
			ui.Text(p.RecordingText).Style(
				s.FontSize(theme.FontSize),
				s.FixedLineHeight(ControlTextLine), s.SingleLine(true),
				s.TextColor(s.Palette.TextMuted),
			)
		}
	}
}

// shortcutKeycaps builds s's chords as keycaps, separated by commas.
func shortcutKeycaps(tk *theme.Tokens, s Shortcut, p ShortcutRecorderProps, plat ShortcutPlatform) {
	for i, chord := range s {
		if i > 0 {
			shortcutSeparator(tk, ",")
		}
		shortcutChordKeycaps(tk, chord, p, plat)
	}
}

// shortcutChordKeycaps builds one chord's modifier keycaps, the plus signs
// between them, and the keycap itself.
func shortcutChordKeycaps(tk *theme.Tokens, chord KeyChord, p ShortcutRecorderProps, plat ShortcutPlatform) {
	first := true
	for _, m := range shortcutModifierOrder {
		if chord.Mods&m.mod == 0 {
			continue
		}
		if !first {
			shortcutPlus(tk)
		}
		shortcutKeycap(p, chord, shortcutModifierName(m, plat))
		first = false
	}
	if !first {
		shortcutPlus(tk)
	}
	shortcutKeycap(p, chord, chord.KeyName())
}

// shortcutModifierKeycaps builds the keycaps of the modifiers mods holds.
func shortcutModifierKeycaps(tk *theme.Tokens, mods ui.Modifiers, chord KeyChord, p ShortcutRecorderProps, plat ShortcutPlatform) {
	first := true
	for _, m := range shortcutModifierOrder {
		if mods&m.mod == 0 {
			continue
		}
		if !first {
			shortcutPlus(tk)
		}
		shortcutKeycap(p, chord, shortcutModifierName(m, plat))
		first = false
	}
}

// shortcutKeycap mounts one keycap through the caller's slot or the kit's.
func shortcutKeycap(p ShortcutRecorderProps, chord KeyChord, text string) {
	if p.RenderKeycap != nil {
		p.RenderKeycap(chord, text)
		return
	}
	Keycap(text)
}

// shortcutPlus draws the plus between keycaps.
func shortcutPlus(tk *theme.Tokens) {
	ui.Text("+").Style(s.FontSize(keycapSize), s.FixedLineHeight(keycapHeight), s.TextColor(s.Palette.TextMuted))
}

// shortcutPending marks the key the recorder still waits for. It sits on the
// keycap metrics so the row keeps one baseline.
func shortcutPending(tk *theme.Tokens) {
	ui.Text("…").Style(s.FontSize(keycapSize), s.FixedLineHeight(keycapHeight), s.TextColor(s.Palette.TextMuted), s.MarginStart(shortcutFaceGap))
}

// shortcutSeparator draws the comma between two chords in a shortcut.
func shortcutSeparator(tk *theme.Tokens, text string) {
	ui.Text(text).Style(s.FontSize(keycapSize), s.FixedLineHeight(keycapHeight), s.TextColor(s.Palette.TextMuted), s.MarginStart(2))
}

// shortcutField is the recorder's surface and edge colors in every state, kept
// as a plain value so a style binding can use it outside a window.
type shortcutField struct {
	restBG, restBorder       s.Color
	hoverBG, hoverBorder     s.Color
	focusBorder, recordingBG s.Color
	recordingBorder          s.Color
}

// shortcutFieldOf reads the recorder's colors from the tokens.
func shortcutFieldOf(tk *theme.Tokens) shortcutField {
	return shortcutField{
		restBG: tk.ControlFill, restBorder: tk.ControlStroke,
		hoverBG: tk.ControlFillHover, hoverBorder: tk.ControlStrokeStrong,
		focusBorder: tk.Accent, recordingBG: tk.SurfaceInput, recordingBorder: tk.Accent,
	}
}

// shortcutEdge gathers the recorder's bottom edge to the stronger stroke while
// it is idle, and paints it accent while it records or holds the keyboard
// focus. It is the field edge the kit's other single-line controls draw, so a
// recorder sits beside an Input without one of them looking raised.
func shortcutEdge(e ui.Element, active *ui.Memo[bool]) ui.Element {
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		bar := ui.Rect{X: r.X, Y: r.Y + r.H - fieldEdgeBottom, W: r.W, H: fieldEdgeBottom}
		p.Clip(r, theme.RadiusSM, func() {
			if active.Peek() {
				p.Fill(bar, s.Palette.Accent, 0)
				return
			}
			p.FillGradient(bar, edgeGradient(theme.ControlStroke, theme.ControlStrokeStrong, 0, 1), 0)
		})
	})
	ui.Effect(func() {
		active.Get()
		e.Repaint()
	})
	return e
}

// shortcutConflict builds the default conflict bar under the recorder.
func shortcutConflict(tk *theme.Tokens, p ShortcutRecorderProps, check ShortcutCheck) {
	if p.RenderConflict != nil {
		p.RenderConflict(check)
		return
	}
	tone := ToneWarning
	if check.Status == ShortcutError {
		tone = ToneError
	}
	bar := MessageBar(MessageBarProps{
		Tone: tone, PadX: 10, PadY: 6, Radius: tk.RadiusSM,
	}, func(fg s.Color) {
		ui.Text(check.Message).Style(s.FontSize(MetaSize), s.FixedLineHeight(MetaLine), s.Grow(1), s.TextColor(fg))
		if p.ConflictActions != nil {
			ui.Row().Style(s.NoShrink(true), s.Gap(4)).Children(p.ConflictActions)
		}
	})
	bar.Role(ui.RoleStatus)
}

// shortcutRecorderValue is what assistive technology reads as the recorder's
// value: the committed shortcut, or what has been captured so far.
func shortcutRecorderValue(st shortcutRecorderState, plat ShortcutPlatform) string {
	if st.recording {
		return st.pending.Text(plat)
	}
	return st.value.Text(plat)
}

// shortcutRecorderDescription is the state line assistive technology reads
// after the value: the recording prompt or the conflict.
func shortcutRecorderDescription(st shortcutRecorderState, p ShortcutRecorderProps, check ShortcutCheck) string {
	if st.recording {
		return p.RecordingText
	}
	if check.Status != ShortcutValid {
		return check.Message
	}
	return ""
}

// shortcutModifier is one modifier's bit and names. The order is the one every
// shortcut renders in, whatever order the user pressed the keys.
type shortcutModifier struct {
	mod          ui.Modifiers
	name, symbol string
}

var shortcutModifierOrder = [...]shortcutModifier{
	{ui.Ctrl, "Ctrl", "⌃"},
	{ui.Alt, "Alt", "⌥"},
	{ui.Shift, "Shift", "⇧"},
	{ui.Super, "Win", "⌘"},
}

// shortcutModifierName is a modifier's name on the platform: the Mac's symbols,
// Windows' Win, or Linux's Super.
func shortcutModifierName(m shortcutModifier, plat ShortcutPlatform) string {
	if plat == ShortcutPlatformMac {
		return m.symbol
	}
	if plat == ShortcutPlatformLinux && m.mod == ui.Super {
		return "Super"
	}
	return m.name
}

// shortcutModifierText writes the modifiers held as one line, in the order
// keycaps show them.
func shortcutModifierText(mods ui.Modifiers, plat ShortcutPlatform) string {
	var names []string
	for _, m := range shortcutModifierOrder {
		if mods&m.mod != 0 {
			names = append(names, shortcutModifierName(m, plat))
		}
	}
	return strings.Join(names, "+")
}

// Text writes a shortcut as a hint: one chord per comma, each chord's
// modifiers in the kit's fixed order and then its key. The Mac uses the
// system's symbols with no plus signs; the other systems spell the modifiers
// and join them with plus signs. An empty shortcut writes nothing.
func (s Shortcut) Text(p ShortcutPlatform) string {
	plat := p.platform()
	var chords []string
	for _, chord := range s {
		var parts []string
		for _, m := range shortcutModifierOrder {
			if chord.Mods&m.mod != 0 {
				parts = append(parts, shortcutModifierName(m, plat))
			}
		}
		if key := chord.KeyName(); key != "" {
			parts = append(parts, key)
		}
		if len(parts) == 0 {
			continue
		}
		if plat == ShortcutPlatformMac {
			chords = append(chords, strings.Join(parts, ""))
		} else {
			chords = append(chords, strings.Join(parts, "+"))
		}
	}
	return strings.Join(chords, ", ")
}

// KeyName is a chord's key as the kit writes it, on the US key positions.
// Shift turns the punctuation and digits into the characters above them; the
// other layouts' characters are not guessed, because the chord stores a
// position.
func (k KeyChord) KeyName() string {
	return shortcutKeyName(k.Code, k.Mods&ui.Shift != 0)
}

// shortcutKeyName is a key's display name, with the shifted glyph when shift
// is set.
func shortcutKeyName(code ui.KeyCode, shift bool) string {
	if shift {
		if name := shortcutShiftedKeyName(code); name != "" {
			return name
		}
	}
	switch {
	case code >= ui.CodeKeyA && code <= ui.CodeKeyZ:
		return string(rune('A' + code - ui.CodeKeyA))
	case code == ui.CodeDigit0:
		return "0"
	case code >= ui.CodeDigit1 && code <= ui.CodeDigit9:
		return string(rune('1' + code - ui.CodeDigit1))
	case code >= ui.CodeF1 && code <= ui.CodeF12:
		return "F" + strconv.Itoa(int(code-ui.CodeF1)+1)
	case code >= ui.CodeF13 && code <= ui.CodeF24:
		return "F" + strconv.Itoa(int(code-ui.CodeF13)+13)
	case code == ui.CodeNumpad0:
		return "Num 0"
	case code >= ui.CodeNumpad1 && code <= ui.CodeNumpad9:
		return "Num " + strconv.Itoa(int(code-ui.CodeNumpad1)+1)
	}
	switch code {
	case ui.CodeEnter:
		return "Enter"
	case ui.CodeNumpadEnter:
		return "Num Enter"
	case ui.CodeEscape:
		return "Esc"
	case ui.CodeBackspace:
		return "Backspace"
	case ui.CodeTab:
		return "Tab"
	case ui.CodeSpace:
		return "Space"
	case ui.CodeMinus:
		return "-"
	case ui.CodeEqual:
		return "="
	case ui.CodeBracketLeft:
		return "["
	case ui.CodeBracketRight:
		return "]"
	case ui.CodeBackslash, ui.CodeIntlBackslash, ui.CodeIntlRo:
		return "\\"
	case ui.CodeSemicolon:
		return ";"
	case ui.CodeQuote:
		return "'"
	case ui.CodeBackquote:
		return "`"
	case ui.CodeComma:
		return ","
	case ui.CodePeriod:
		return "."
	case ui.CodeSlash:
		return "/"
	case ui.CodeNumpadDivide:
		return "Num /"
	case ui.CodeNumpadMultiply:
		return "Num *"
	case ui.CodeNumpadSubtract:
		return "Num -"
	case ui.CodeNumpadAdd:
		return "Num +"
	case ui.CodeNumpadDecimal:
		return "Num ."
	case ui.CodeNumpadComma:
		return "Num ,"
	case ui.CodeNumpadEqual:
		return "Num ="
	case ui.CodePrintScreen:
		return "PrtSc"
	case ui.CodeScrollLock:
		return "ScrLk"
	case ui.CodePause:
		return "Pause"
	case ui.CodeInsert:
		return "Insert"
	case ui.CodeHome:
		return "Home"
	case ui.CodePageUp:
		return "PgUp"
	case ui.CodeDelete:
		return "Del"
	case ui.CodeEnd:
		return "End"
	case ui.CodePageDown:
		return "PgDn"
	case ui.CodeArrowLeft:
		return "←"
	case ui.CodeArrowRight:
		return "→"
	case ui.CodeArrowUp:
		return "↑"
	case ui.CodeArrowDown:
		return "↓"
	case ui.CodeContextMenu:
		return "Menu"
	case ui.CodeIntlYen:
		return "¥"
	case ui.CodeKanaMode:
		return "Kana"
	case ui.CodeConvert:
		return "Convert"
	case ui.CodeNonConvert:
		return "NonConvert"
	case ui.CodeAudioVolumeMute:
		return "Mute"
	case ui.CodeAudioVolumeUp:
		return "Vol +"
	case ui.CodeAudioVolumeDown:
		return "Vol -"
	case ui.CodePower:
		return "Power"
	}
	return ""
}

// shortcutShiftedKeyName is the US layout's shifted glyph for a key, or empty
// for a key Shift does not change.
func shortcutShiftedKeyName(code ui.KeyCode) string {
	switch code {
	case ui.CodeDigit1:
		return "!"
	case ui.CodeDigit2:
		return "@"
	case ui.CodeDigit3:
		return "#"
	case ui.CodeDigit4:
		return "$"
	case ui.CodeDigit5:
		return "%"
	case ui.CodeDigit6:
		return "^"
	case ui.CodeDigit7:
		return "&"
	case ui.CodeDigit8:
		return "*"
	case ui.CodeDigit9:
		return "("
	case ui.CodeDigit0:
		return ")"
	case ui.CodeMinus:
		return "_"
	case ui.CodeEqual:
		return "+"
	case ui.CodeBracketLeft:
		return "{"
	case ui.CodeBracketRight:
		return "}"
	case ui.CodeBackslash, ui.CodeIntlBackslash, ui.CodeIntlRo:
		return "|"
	case ui.CodeSemicolon:
		return ":"
	case ui.CodeQuote:
		return "\""
	case ui.CodeBackquote:
		return "~"
	case ui.CodeComma:
		return "<"
	case ui.CodePeriod:
		return ">"
	case ui.CodeSlash:
		return "?"
	}
	return ""
}

// shortcutEventCode reads the key an event names, by position. Code is the
// position on any keyboard; PhysicalKey is the ANSI US position on layouts that
// report no Code, and Key the last resort for a plain US layout.
func shortcutEventCode(ev ui.KeyEvent) ui.KeyCode {
	if ev.Code != ui.CodeUnknown {
		return ev.Code
	}
	if ev.Physical != ui.KeyUnknown {
		if code := shortcutKeyCode(ev.Physical); code != ui.CodeUnknown {
			return code
		}
	}
	return shortcutKeyCode(ev.Key)
}

// shortcutHeldKey reports whether a key event is a repeat the recorder must
// swallow: a held key repeats while recording, and each repeat must not add
// another chord. Outside recording nothing repeats into the recorder.
func shortcutHeldKey(recording, repeat bool) bool {
	return recording && repeat
}

// shortcutRecordableCode says whether a key can end a chord: modifiers and the
// lock keys cannot, and a key the kit cannot name is not recorded.
func shortcutRecordableCode(code ui.KeyCode) bool {
	if code == ui.CodeUnknown || shortcutModifierCode(code) {
		return false
	}
	switch code {
	case ui.CodeCapsLock, ui.CodeNumLock, ui.CodeScrollLock:
		return false
	}
	return shortcutKeyName(code, false) != ""
}

// shortcutModifierCode says whether code is a modifier key held on its own.
func shortcutModifierCode(code ui.KeyCode) bool {
	switch code {
	case ui.CodeControlLeft, ui.CodeControlRight,
		ui.CodeAltLeft, ui.CodeAltRight,
		ui.CodeShiftLeft, ui.CodeShiftRight,
		ui.CodeSuperLeft, ui.CodeSuperRight:
		return true
	}
	return false
}

// shortcutCharacterCode says whether code is a character key: one a plain
// letter, digit or punctuation press would type. A recorder that does not
// allow single keys refuses these without a modifier, while function,
// navigation and editing keys stay usable.
func shortcutCharacterCode(code ui.KeyCode) bool {
	switch {
	case code >= ui.CodeKeyA && code <= ui.CodeKeyZ,
		code >= ui.CodeDigit1 && code <= ui.CodeDigit0,
		code >= ui.CodeNumpad1 && code <= ui.CodeNumpad0:
		return true
	}
	switch code {
	case ui.CodeSpace, ui.CodeMinus, ui.CodeEqual, ui.CodeBracketLeft,
		ui.CodeBracketRight, ui.CodeBackslash, ui.CodeSemicolon, ui.CodeQuote,
		ui.CodeBackquote, ui.CodeComma, ui.CodePeriod, ui.CodeSlash,
		ui.CodeIntlBackslash, ui.CodeIntlRo, ui.CodeIntlYen,
		ui.CodeNumpadDivide, ui.CodeNumpadMultiply, ui.CodeNumpadSubtract,
		ui.CodeNumpadAdd, ui.CodeNumpadDecimal, ui.CodeNumpadComma,
		ui.CodeNumpadEqual:
		return true
	}
	return false
}

// shortcutKeyCode maps a layout Key, or a physical ANSI US Key, to its KeyCode.
func shortcutKeyCode(key ui.Key) ui.KeyCode {
	switch {
	case key >= ui.KeyA && key <= ui.KeyZ:
		return ui.CodeKeyA + ui.KeyCode(key-ui.KeyA)
	case key == ui.Key0:
		return ui.CodeDigit0
	case key >= ui.Key1 && key <= ui.Key9:
		return ui.CodeDigit1 + ui.KeyCode(key-ui.Key1)
	case key >= ui.KeyF1 && key <= ui.KeyF12:
		return ui.CodeF1 + ui.KeyCode(key-ui.KeyF1)
	}
	switch key {
	case ui.KeyEnter:
		return ui.CodeEnter
	case ui.KeyEscape:
		return ui.CodeEscape
	case ui.KeyBackspace:
		return ui.CodeBackspace
	case ui.KeyTab:
		return ui.CodeTab
	case ui.KeySpace:
		return ui.CodeSpace
	case ui.KeyDelete:
		return ui.CodeDelete
	case ui.KeyInsert:
		return ui.CodeInsert
	case ui.KeyHome:
		return ui.CodeHome
	case ui.KeyEnd:
		return ui.CodeEnd
	case ui.KeyPageUp:
		return ui.CodePageUp
	case ui.KeyPageDown:
		return ui.CodePageDown
	case ui.KeyLeft:
		return ui.CodeArrowLeft
	case ui.KeyRight:
		return ui.CodeArrowRight
	case ui.KeyUp:
		return ui.CodeArrowUp
	case ui.KeyDown:
		return ui.CodeArrowDown
	case ui.KeyMinus:
		return ui.CodeMinus
	case ui.KeyEqual:
		return ui.CodeEqual
	case ui.KeyComma:
		return ui.CodeComma
	case ui.KeyPeriod:
		return ui.CodePeriod
	case ui.KeySlash:
		return ui.CodeSlash
	case ui.KeySemicolon:
		return ui.CodeSemicolon
	case ui.KeyQuote:
		return ui.CodeQuote
	case ui.KeyBracketLeft:
		return ui.CodeBracketLeft
	case ui.KeyBracketRight:
		return ui.CodeBracketRight
	case ui.KeyBackslash:
		return ui.CodeBackslash
	case ui.KeyBackquote:
		return ui.CodeBackquote
	case ui.KeyContextMenu:
		return ui.CodeContextMenu
	}
	return ui.CodeUnknown
}

// cloneShortcut copies s's chords, so a caller and the recorder never share a
// backing array. An empty shortcut is nil.
func cloneShortcut(s Shortcut) Shortcut {
	if len(s) == 0 {
		return nil
	}
	return append(Shortcut(nil), s...)
}
