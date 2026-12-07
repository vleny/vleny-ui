package vlenyui

import (
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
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
	RenderConflict func(c *ui.Context, check ShortcutCheck) ui.Element
	// ConflictActions builds actions in the default conflict bar, such as a
	// button that overrides the conflicting binding. It runs only while the
	// bar shows.
	ConflictActions func()
	// RenderKeycap replaces the kit's keycap. text is the modifier's or key's
	// display name, and chord is the chord it belongs to.
	RenderKeycap func(c *ui.Context, chord KeyChord, text string) ui.Element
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
	lastModsText  string
}

// shortcutRecorderKey keys the state on the recorder's root element.
type shortcutRecorderKey struct{}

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
func ShortcutRecorder(value *Shortcut, p ShortcutRecorderProps) ui.Element {
	c := ui.Current()
	tk := theme.Of()
	plat := p.Platform.platform()

	maxChords := p.MaxChords
	if maxChords <= 0 {
		maxChords = 1
	}
	timeout := p.ChordTimeout
	if timeout <= 0 {
		timeout = shortcutDefaultChordTimeout
	}

	outer := ui.Column().Style(style.Gap(shortcutConflictGap), style.NoShrink(true)).Disabled(p.Disabled)
	outer.Children(func() {
		root := ui.Row().Style(style.Gap(shortcutKeyGap), style.Align(style.Center))
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		st := ui.Local(root, shortcutRecorderKey{}, func() shortcutRecorderState {
			return shortcutRecorderState{value: cloneShortcut(p.Default)}
		})
		if value != nil && !st.recording {
			st.value = cloneShortcut(*value)
		}
		if p.Disabled && st.recording {
			stopRecording(st, p)
		}

		finish := func(chords Shortcut) {
			v := cloneShortcut(chords)
			st.value = v
			st.recording = false
			st.pending = nil
			st.waiting = false
			st.deadline = time.Time{}
			st.previewed = false
			if value != nil {
				*value = cloneShortcut(v)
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
			if !st.recording {
				return
			}
			st.recording = false
			st.pending = nil
			st.waiting = false
			st.deadline = time.Time{}
			st.previewed = false
			if p.OnRecordingChange != nil {
				p.OnRecordingChange(false)
			}
		}
		start := func() {
			if st.recording || p.Disabled {
				return
			}
			st.recording = true
			st.pending = nil
			st.waiting = false
			st.deadline = time.Time{}
			st.previewed = false
			st.lastModsText = ""
			if p.OnRecordingChange != nil {
				p.OnRecordingChange(true)
			}
			c.Announce(p.RecordingText)
		}

		// A chord that waits past its deadline ends with the chords it has.
		if st.recording && st.waiting {
			now := c.Now()
			switch {
			case st.deadline.IsZero():
				st.deadline = now.Add(timeout)
				// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
				c.After(timeout)
			case !now.Before(st.deadline):
				finish(st.pending)
			default:
				// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
				c.After(st.deadline.Sub(now))
			}
		}

		// The preview reports what is held and what is already captured, not
		// every frame: a caller drawing a hint should not rebuild for nothing.
		if st.recording {
			mods := c.Modifiers() & shortcutModMask
			if !st.previewed || st.previewMods != mods || !shortcutEqual(st.previewChords, st.pending) {
				st.previewed = true
				st.previewMods = mods
				st.previewChords = cloneShortcut(st.pending)
				if p.OnPreview != nil {
					p.OnPreview(cloneShortcut(st.pending), mods)
				}
				if text := shortcutModifierText(mods, plat); text != "" && text != st.lastModsText {
					st.lastModsText = text
					c.Announce(text)
				}
			}
		}

		// The conflict bar belongs to a completed value; recording hides it.
		var check ShortcutCheck
		if !st.recording && len(st.value) > 0 && p.Validate != nil {
			check = p.Validate(cloneShortcut(st.value))
		}

		clear := func() {
			st.value = nil
			if value != nil {
				*value = nil
			}
			if p.OnChange != nil {
				p.OnChange(nil)
			}
		}
		reset := func() {
			v := cloneShortcut(p.Default)
			st.value = v
			if value != nil {
				*value = cloneShortcut(v)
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
		root.Children(func() {
			// A button centers its content; this one reads as a field, so the
			// keycaps and the placeholder start at the leading edge.
			// TODO(mygo 1.0): InputMethod is gone: el.TextInputClient(client), or el.TextClient(tc)
			body := ui.ButtonBase().Style(style.Height(InlineHeight), style.Padding(0, shortcutPadX, 0, shortcutPadX), style.Align(style.Center), style.Justify(style.Start), style.Gap(shortcutFaceGap), style.Cursor(style.CursorPointer)).FocusRing(false).InputMethod(false).
				Disabled(p.Disabled)
			withLabel(body, p.Label)
			// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
			body.HandleInput(func(ev ui.InputEvent) bool {
				if !st.recording {
					return false
				}
				switch ev.Kind {
				case ui.InputKeyUp:
					return true
				case ui.InputText, ui.InputCompose, ui.InputCommand:
					// Nothing may type while a shortcut is being recorded, even
					// when an input method is on: the keys are binding input,
					// not text.
					return true
				case ui.InputKeyDown:
					if ev.Repeat {
						return true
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
					// VS Code's chord prompt does; a modified Enter still
					// records.
					if st.waiting && code == ui.CodeEnter && mods == 0 {
						finish(st.pending)
						return true
					}
					if mods == 0 && !p.AllowSingleKey && shortcutCharacterCode(code) {
						return true
					}
					st.pending = append(st.pending, KeyChord{Mods: mods, Code: code})
					st.waiting = len(st.pending) < maxChords
					st.deadline = time.Time{}
					if text := st.pending.Text(plat); text != "" {
						c.Announce(text)
					}
					if !st.waiting {
						finish(st.pending)
					}
					return true
				}
				return false
			})

			// A click starts recording; Enter and Space reach it through the
			// button.
			body.OnClick(func() {
				start()
			})
			// Losing the focus cancels, as does the element being disabled or
			// removed from the focus chain.
			// TODO(mygo 1.0): FocusLeft() is gone: run the code in .OnFocusLeave(func() { … })
			if st.recording && body.FocusLeft() {
				cancel()
			}

			body.Value(shortcutRecorderValue(st, plat))
			body.Description(shortcutRecorderDescription(st, p, check))
			if p.Disabled {
				body.AccessDisabled(true)
			}
			body.Children(func() {
				shortcutFace(tk, st, p, plat)
			})

			bg, border := shortcutSurface(tk, body, st.recording)
			controlBox(root, tk, inputMetric{InlineHeight, 0, 0, tk.RadiusSM}, bg, border, tk.TextPrimary).
				Style(style.Height(InlineHeight), style.Padding(0, 0), style.PaddingEnd(4))
			shortcutEdge(root, tk, st.recording || body.FocusVisible())

			// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
			body.Grow(1)
			// Actions stay out of the row until the recorder is hovered or
			// focused, so keycaps get the room when the field is idle.
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			show := !p.Disabled && !st.recording && (body.Hovered() || root.FocusWithin())
			if show {
				recordButton := ActionIcon(Icon("pencil"), ActionIconProps{
					Title: p.RecordLabel, GlyphSize: 14, BlockSize: shortcutActionSize,
				})
				recordButton.OnClick(func() {
					start()
				})
			}
			if show && p.Clearable && len(st.value) > 0 {
				clearButton := ActionIcon(Icon("x"), ActionIconProps{
					Title: p.ClearLabel, GlyphSize: 14, BlockSize: shortcutActionSize,
				})
				clearButton.OnClick(func() {
					clear()
				})
			}
			if show && p.Resettable && !shortcutEqual(st.value, p.Default) {
				resetButton := ActionIcon(Icon("rotate-ccw"), ActionIconProps{
					Title: p.ResetLabel, GlyphSize: 14, BlockSize: shortcutActionSize,
				})
				resetButton.OnClick(func() {
					reset()
				})
			}
		})

		if check.Status != ShortcutValid && check.Message != "" {
			shortcutConflict(tk, p, check)
		}
	})
	return withWidth(outer, p.Width)
}

// shortcutFace builds the recorder body's content: the committed keycaps, the
// recording's partial keycaps, or the placeholder.
func shortcutFace(tk *theme.Tokens, st *shortcutRecorderState, p ShortcutRecorderProps, plat ShortcutPlatform) {
	c := ui.Current()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if !st.recording {
		if len(st.value) > 0 {
			shortcutKeycaps(tk, st.value, p, plat)
			return
		}
		if p.Placeholder != "" {
			// TODO(mygo 1.0): .FontSize(tk.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(tk.TextPlaceholder) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(p.Placeholder).Style(style.FontSize(tk.FontSize), style.FixedLineHeight(ControlTextLine), style.SingleLine(true), style.TextColor(tk.TextPlaceholder))
		}
		return
	}
	mods := c.Modifiers() & shortcutModMask
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch {
	case len(st.pending) > 0:
		shortcutKeycaps(tk, st.pending, p, plat)
		if st.waiting {
			shortcutSeparator(tk, ",")
			if mods != 0 {
				shortcutModifierKeycaps(tk, mods, st.pending[len(st.pending)-1], p, plat)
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
			// TODO(mygo 1.0): .FontSize(tk.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(tk.TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(p.RecordingText).Style(style.FontSize(tk.FontSize), style.FixedLineHeight(ControlTextLine), style.SingleLine(true), style.TextColor(tk.TextSecondary))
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
	// TODO(mygo 1.0): .TextColor(tk.TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text("+").Style(style.FontSize(keycapSize), style.FixedLineHeight(keycapHeight), style.TextColor(tk.TextSecondary))
}

// shortcutPending marks the key the recorder still waits for. It sits on the
// keycap metrics so the row keeps one baseline.
func shortcutPending(tk *theme.Tokens) {
	// TODO(mygo 1.0): .TextColor(tk.TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text("…").Style(style.FontSize(keycapSize), style.FixedLineHeight(keycapHeight), style.TextColor(tk.TextSecondary), style.MarginStart(shortcutFaceGap))
}

// shortcutSeparator draws the comma between two chords in a shortcut.
func shortcutSeparator(tk *theme.Tokens, text string) {
	// TODO(mygo 1.0): .TextColor(tk.TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(text).Style(style.FontSize(keycapSize), style.FixedLineHeight(keycapHeight), style.TextColor(tk.TextSecondary), style.MarginStart(2))
}

// shortcutSurface is the recorder's fill and edge: the field's fill while
// recording, a control's fill otherwise, and the accent edge while recording
// or when the keyboard focus is on it.
func shortcutSurface(tk *theme.Tokens, body ui.Element, recording bool) (bg, border style.Color) {
	switch {
	case recording:
		bg = tk.SurfaceInput
	case body.Hovered() || body.Pressed():
		bg = triggerFill(tk, body)
	default:
		bg = tk.ControlFill
	}
	switch {
	case recording || body.FocusVisible():
		border = tk.Accent
	case body.Hovered():
		border = tk.ControlStrokeStrong
	default:
		border = tk.ControlStroke
	}
	return bg, border
}

// shortcutEdge gathers the recorder's bottom edge to the stronger stroke while
// it is idle, and paints it accent while it records or holds the keyboard
// focus. It is the field edge the kit's other single-line controls draw, so a
// recorder sits beside an Input without one of them looking raised.
func shortcutEdge(e ui.Element, tk *theme.Tokens, active bool) ui.Element {
	return e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		bar := ui.Rect{X: r.X, Y: r.Y + r.H - fieldEdgeBottom, W: r.W, H: fieldEdgeBottom}
		p.Clip(r, tk.RadiusSM, func() {
			if active {
				p.Fill(bar, tk.Accent, 0)
				return
			}
			p.FillGradient(bar, edgeGradient(tk.ControlStroke, tk.ControlStrokeStrong, 0, 1), 0)
		})
	})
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
	}, func(fg style.Color) {
		ui.Text(check.Message).Style(style.FontSize(MetaSize), style.FixedLineHeight(MetaLine), style.Grow(1), style.TextColor(fg))
		if p.ConflictActions != nil {
			ui.Row().Style(style.NoShrink(true), style.Gap(4)).Children(p.ConflictActions)
		}
	})
	bar.Role(ui.RoleStatus)
}

// shortcutRecorderValue is what assistive technology reads as the recorder's
// value: the committed shortcut, or what has been captured so far.
func shortcutRecorderValue(st *shortcutRecorderState, plat ShortcutPlatform) string {
	if st.recording {
		return st.pending.Text(plat)
	}
	return st.value.Text(plat)
}

// shortcutRecorderDescription is the state line assistive technology reads
// after the value: the recording prompt or the conflict.
func shortcutRecorderDescription(st *shortcutRecorderState, p ShortcutRecorderProps, check ShortcutCheck) string {
	if st.recording {
		return p.RecordingText
	}
	if check.Status != ShortcutValid {
		return check.Message
	}
	return ""
}

// stopRecording ends a recording without a change, for an element disabled
// while it records.
func stopRecording(st *shortcutRecorderState, p ShortcutRecorderProps) {
	st.recording = false
	st.pending = nil
	st.waiting = false
	st.deadline = time.Time{}
	st.previewed = false
	if p.OnRecordingChange != nil {
		p.OnRecordingChange(false)
	}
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
func shortcutEventCode(ev ui.InputEvent) ui.KeyCode {
	if ev.Code != ui.CodeUnknown {
		return ev.Code
	}
	if ev.PhysicalKey != ui.KeyUnknown {
		if code := shortcutKeyCode(ev.PhysicalKey); code != ui.CodeUnknown {
			return code
		}
	}
	return shortcutKeyCode(ev.Key)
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

// shortcutEqual compares two shortcuts by their chords.
func shortcutEqual(a, b Shortcut) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
