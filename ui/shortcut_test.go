package vlenyui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// shortcutView shows one recorder, with reduced motion so every frame settles
// at its target.
func shortcutView(build func(c *ui.Context)) *ui.Tester {
	tt := ui.NewTester(build, 420, 240)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	tt.Frame()
	return tt
}

// A click on the body starts recording, and the next chord completes the value
// and reports both the change and the end of the recording.
func TestShortcutRecorderRecordsChord(t *testing.T) {
	var value Shortcut
	var changes []Shortcut
	var recording []bool
	tt := shortcutView(func(c *ui.Context) {
		ShortcutRecorder(c, &value, ShortcutRecorderProps{
			Label:             "Open file",
			Placeholder:       "Unbound",
			RecordingText:     "Press keys",
			OnChange:          func(s Shortcut) { changes = append(changes, s) },
			OnRecordingChange: func(on bool) { recording = append(recording, on) },
		})
	})

	if !tt.HasText("Unbound") {
		t.Fatalf("the recorder shows %q, want its placeholder", tt.Texts())
	}
	if err := tt.Click("Open file"); err != nil {
		t.Fatal(err)
	}
	if len(recording) != 1 || !recording[0] {
		t.Fatalf("recording states = %v, want one start", recording)
	}
	// Entering recording hides the placeholder and shows the prompt.
	if !tt.HasText("Press keys") || tt.HasText("Unbound") {
		t.Fatalf("recording shows %q", tt.Texts())
	}

	tt.Key(ui.Ctrl, ui.KeyK)
	if len(value) != 1 {
		t.Fatalf("value = %+v, want one chord", value)
	}
	if value[0].Mods != ui.Ctrl || value[0].Code != ui.CodeKeyK {
		t.Errorf("chord = %+v, want Ctrl+KeyK", value[0])
	}
	if len(changes) != 1 || !shortcutEqual(changes[0], value) {
		t.Errorf("changes = %+v, want the committed value once", changes)
	}
	if len(recording) != 2 || recording[1] {
		t.Fatalf("recording states = %v, want start then stop", recording)
	}
	if !tt.HasText("Ctrl") || !tt.HasText("K") {
		t.Errorf("the committed keycaps are not shown: %q", tt.Texts())
	}
}

// Escape cancels and leaves the value the recorder had, without a change.
func TestShortcutRecorderEscapeCancels(t *testing.T) {
	value := Shortcut{{Mods: ui.Ctrl, Code: ui.CodeKeyS}}
	changes := 0
	tt := shortcutView(func(c *ui.Context) {
		ShortcutRecorder(c, &value, ShortcutRecorderProps{
			Label:    "Save",
			OnChange: func(Shortcut) { changes++ },
		})
	})

	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if changes != 0 {
		t.Errorf("Escape changed the value %d times", changes)
	}
	if len(value) != 1 || value[0].Code != ui.CodeKeyS || value[0].Mods != ui.Ctrl {
		t.Errorf("value = %+v, want the original Ctrl+S", value)
	}
	// Recording ended: a key typed now is not the new binding.
	tt.Key(ui.Ctrl, ui.KeyP)
	if len(value) != 1 || value[0].Code != ui.CodeKeyS {
		t.Errorf("value after the next key = %+v, want Ctrl+S", value)
	}
}

// AllowEscape records Escape itself instead of cancelling.
func TestShortcutRecorderAllowsEscapeAsKey(t *testing.T) {
	var value Shortcut
	tt := shortcutView(func(c *ui.Context) {
		ShortcutRecorder(c, &value, ShortcutRecorderProps{
			Label:       "Dismiss",
			AllowEscape: true,
		})
	})
	if err := tt.Click("Dismiss"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if len(value) != 1 || value[0].Code != ui.CodeEscape {
		t.Fatalf("value = %+v, want one Escape chord", value)
	}
}

// Losing the focus cancels a recording and restores the value the recorder
// showed before it.
func TestShortcutRecorderBlurCancels(t *testing.T) {
	value := Shortcut{{Mods: ui.Alt, Code: ui.CodeF4}}
	var recording []bool
	tt := shortcutView(func(c *ui.Context) {
		ShortcutRecorder(c, &value, ShortcutRecorderProps{
			Label:             "Close window",
			OnRecordingChange: func(on bool) { recording = append(recording, on) },
		})
		ui.Button(c, "Elsewhere")
	})
	if err := tt.Click("Close window"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Elsewhere"); err != nil {
		t.Fatal(err)
	}
	if len(recording) != 2 || recording[1] {
		t.Fatalf("recording states = %v, want start then stop", recording)
	}
	if len(value) != 1 || value[0].Code != ui.CodeF4 || value[0].Mods != ui.Alt {
		t.Errorf("value = %+v, want the original Alt+F4", value)
	}
}

// A character key with no modifier is refused unless AllowSingleKey is set,
// while a function key is always a complete shortcut.
func TestShortcutRecorderSingleKeyRule(t *testing.T) {
	var value Shortcut
	tt := shortcutView(func(c *ui.Context) {
		ShortcutRecorder(c, &value, ShortcutRecorderProps{Label: "Run"})
	})
	if err := tt.Click("Run"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyK)
	if len(value) != 0 {
		t.Fatalf("a bare K was recorded: %+v", value)
	}
	tt.Key(0, ui.KeyF5)
	if len(value) != 1 || value[0].Code != ui.CodeF5 || value[0].Mods != 0 {
		t.Fatalf("F5 = %+v, want one unmodified chord", value)
	}

	value = nil
	tt = shortcutView(func(c *ui.Context) {
		ShortcutRecorder(c, &value, ShortcutRecorderProps{
			Label: "Run", AllowSingleKey: true,
		})
	})
	if err := tt.Click("Run"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyK)
	if len(value) != 1 || value[0].Code != ui.CodeKeyK {
		t.Fatalf("AllowSingleKey did not record K: %+v", value)
	}
}

// With MaxChords two, the first chord waits; the second completes the
// shortcut, and Enter or the timeout finishes it as one chord.
func TestShortcutRecorderChords(t *testing.T) {
	t.Run("second chord", func(t *testing.T) {
		var value Shortcut
		tt := shortcutView(func(c *ui.Context) {
			ShortcutRecorder(c, &value, ShortcutRecorderProps{
				Label: "Open recent", MaxChords: 2,
			})
		})
		if err := tt.Click("Open recent"); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Ctrl, ui.KeyK)
		if len(value) != 0 {
			t.Fatalf("the first chord committed alone: %+v", value)
		}
		tt.Key(ui.Ctrl, ui.KeyC)
		if len(value) != 2 || value[1].Code != ui.CodeKeyC {
			t.Fatalf("value = %+v, want Ctrl+K, Ctrl+C", value)
		}
	})

	t.Run("Enter confirms one", func(t *testing.T) {
		var value Shortcut
		tt := shortcutView(func(c *ui.Context) {
			ShortcutRecorder(c, &value, ShortcutRecorderProps{
				Label: "Open recent", MaxChords: 2,
			})
		})
		if err := tt.Click("Open recent"); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Ctrl, ui.KeyK)
		tt.Key(0, ui.KeyEnter)
		if len(value) != 1 || value[0].Code != ui.CodeKeyK {
			t.Fatalf("value = %+v, want one Ctrl+K chord", value)
		}
	})

	t.Run("timeout confirms one", func(t *testing.T) {
		var value Shortcut
		tt := shortcutView(func(c *ui.Context) {
			ShortcutRecorder(c, &value, ShortcutRecorderProps{
				Label: "Open recent", MaxChords: 2, ChordTimeout: time.Second,
			})
		})
		if err := tt.Click("Open recent"); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Ctrl, ui.KeyK)
		tt.Advance(1100 * time.Millisecond)
		if len(value) != 1 || value[0].Code != ui.CodeKeyK {
			t.Fatalf("value after the timeout = %+v, want one Ctrl+K chord", value)
		}
	})
}

// Key repeat is ignored, so holding a key records one chord and ends the
// recording at the first press.
func TestShortcutRecorderIgnoresRepeat(t *testing.T) {
	var value Shortcut
	tt := shortcutView(func(c *ui.Context) {
		ShortcutRecorder(c, &value, ShortcutRecorderProps{Label: "Find"})
	})
	if err := tt.Click("Find"); err != nil {
		t.Fatal(err)
	}
	tt.KeyRepeat(ui.Ctrl, ui.KeyF)
	tt.KeyRepeat(ui.Ctrl, ui.KeyF)
	if len(value) != 0 {
		t.Fatalf("a repeat recorded a value: %+v", value)
	}
	tt.Key(ui.Ctrl, ui.KeyF)
	if len(value) != 1 {
		t.Fatalf("value = %+v, want one chord", value)
	}
}

// A key reported by position alone is recorded by that position, so a layout
// that types another character keeps the binding.
func TestShortcutRecorderUsesPhysicalCode(t *testing.T) {
	var value Shortcut
	tt := shortcutView(func(c *ui.Context) {
		ShortcutRecorder(c, &value, ShortcutRecorderProps{Label: "Search"})
	})
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	tt.CodeDown(ui.Ctrl, ui.CodeKeyK)
	tt.CodeUp(ui.Ctrl, ui.CodeKeyK)
	if len(value) != 1 || value[0].Code != ui.CodeKeyK || value[0].Mods != ui.Ctrl {
		t.Fatalf("value = %+v, want Ctrl at the K position", value)
	}
}

// The clear and reset actions show on hover and change the value.
func TestShortcutRecorderClearAndReset(t *testing.T) {
	defaults := Shortcut{{Mods: ui.Ctrl, Code: ui.CodeKeyS}}
	value := Shortcut{{Mods: ui.Ctrl, Code: ui.CodeKeyP}}
	var changes []Shortcut
	tt := shortcutView(func(c *ui.Context) {
		ShortcutRecorder(c, &value, ShortcutRecorderProps{
			Label:      "Print",
			Clearable:  true,
			Resettable: true,
			Default:    defaults,
			ClearLabel: "Clear shortcut",
			ResetLabel: "Reset shortcut",
			OnChange:   func(s Shortcut) { changes = append(changes, s) },
		})
	})

	body, ok := tt.Find("Print")
	if !ok {
		t.Fatal("the recorder body is not placed")
	}
	tt.Move(body.X+body.W/2, body.Y+body.H/2)
	tt.Frame()
	if err := tt.Click("Clear shortcut"); err != nil {
		t.Fatal(err)
	}
	if value != nil {
		t.Fatalf("clear left %+v", value)
	}
	if len(changes) != 1 || changes[0] != nil {
		t.Errorf("clear changes = %+v, want one nil", changes)
	}

	// The pointer still hovers the recorder, so the reset action is there.
	if err := tt.Click("Reset shortcut"); err != nil {
		t.Fatal(err)
	}
	if !shortcutEqual(value, defaults) {
		t.Fatalf("reset left %+v, want %+v", value, defaults)
	}
	if len(changes) != 2 || !shortcutEqual(changes[1], defaults) {
		t.Errorf("reset changes = %+v, want the default once", changes)
	}
}

// A validator's warning shows under the recorder without blocking the value,
// and the caller's actions render in the bar.
func TestShortcutRecorderConflict(t *testing.T) {
	var value Shortcut
	overrides := 0
	tt := shortcutView(func(c *ui.Context) {
		ShortcutRecorder(c, &value, ShortcutRecorderProps{
			Label: "Duplicate line",
			Validate: func(s Shortcut) ShortcutCheck {
				if len(s) == 1 && s[0].Mods == ui.Ctrl && s[0].Code == ui.CodeKeyD {
					return ShortcutCheck{Status: ShortcutWarning, Message: "Already used by Delete"}
				}
				return ShortcutCheck{}
			},
			ConflictActions: func() {
				if ui.Button(c, "Use anyway").Clicked() {
					overrides++
				}
			},
		})
	})
	if err := tt.Click("Duplicate line"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyD)
	if len(value) != 1 || value[0].Code != ui.CodeKeyD {
		t.Fatalf("the conflicting value was not kept: %+v", value)
	}
	if !tt.HasText("Already used by Delete") {
		t.Fatalf("the conflict is not shown: %q", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, ""); !ok {
		t.Error("the conflict bar is not a status for assistive technology")
	}
	if err := tt.Click("Use anyway"); err != nil {
		t.Fatal(err)
	}
	if overrides != 1 {
		t.Errorf("the caller's conflict action ran %d times", overrides)
	}
}

// The keycap slot replaces every keycap, and a caller's conflict element
// replaces the default bar.
func TestShortcutRecorderSlots(t *testing.T) {
	value := Shortcut{{Mods: ui.Ctrl, Code: ui.CodeKeyK}}
	tt := shortcutView(func(c *ui.Context) {
		ShortcutRecorder(c, &value, ShortcutRecorderProps{
			Label: "Slot",
			RenderKeycap: func(c *ui.Context, chord KeyChord, text string) ui.Element {
				return ui.Text(c, "cap:"+text)
			},
			Validate: func(Shortcut) ShortcutCheck {
				return ShortcutCheck{Status: ShortcutError, Message: "ignored"}
			},
			RenderConflict: func(c *ui.Context, check ShortcutCheck) ui.Element {
				return ui.Text(c, "custom:"+check.Message)
			},
		})
	})
	if !tt.HasText("cap:Ctrl") || !tt.HasText("cap:K") {
		t.Errorf("the keycap slot did not run: %q", tt.Texts())
	}
	if !tt.HasText("custom:ignored") {
		t.Errorf("the conflict slot did not run: %q", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, ""); ok {
		t.Error("the default conflict bar was built beside the caller's element")
	}
}

// The preview reports the captured chords and the modifiers held.
func TestShortcutRecorderPreview(t *testing.T) {
	var value Shortcut
	var previews []ui.Modifiers
	var chords []Shortcut
	tt := shortcutView(func(c *ui.Context) {
		ShortcutRecorder(c, &value, ShortcutRecorderProps{
			Label: "Zoom", MaxChords: 2,
			OnPreview: func(s Shortcut, mods ui.Modifiers) {
				chords = append(chords, s)
				previews = append(previews, mods)
			},
		})
	})
	if err := tt.Click("Zoom"); err != nil {
		t.Fatal(err)
	}
	tt.HoldModifiers(ui.Ctrl | ui.Shift)
	tt.Frame()
	if len(previews) == 0 || previews[len(previews)-1] != ui.Ctrl|ui.Shift {
		t.Fatalf("previews = %v, want Ctrl+Shift held", previews)
	}
	tt.HoldModifiers(0)
	tt.Key(ui.Ctrl, ui.KeyK)
	last := chords[len(chords)-1]
	if len(last) != 1 || last[0].Code != ui.CodeKeyK {
		t.Fatalf("preview chords = %+v, want the first chord", last)
	}
}

// The committed value's text follows the platform's spelling and the fixed
// modifier order, whatever order the modifiers were pressed in.
func TestShortcutText(t *testing.T) {
	s := Shortcut{
		{Mods: ui.Shift | ui.Super | ui.Alt | ui.Ctrl, Code: ui.CodeKeyP},
		{Mods: ui.Ctrl | ui.Shift, Code: ui.CodeDigit1},
	}
	cases := []struct {
		platform ShortcutPlatform
		want     string
	}{
		{ShortcutPlatformWindows, "Ctrl+Alt+Shift+Win+P, Ctrl+Shift+!"},
		{ShortcutPlatformLinux, "Ctrl+Alt+Shift+Super+P, Ctrl+Shift+!"},
		{ShortcutPlatformMac, "⌃⌥⇧⌘P, ⌃⇧!"},
	}
	for _, tc := range cases {
		if got := s.Text(tc.platform); got != tc.want {
			t.Errorf("%v: Text = %q, want %q", tc.platform, got, tc.want)
		}
	}
	if got := (Shortcut(nil)).Text(ShortcutPlatformWindows); got != "" {
		t.Errorf("empty Text = %q, want empty", got)
	}
	if got := s[0].KeyName(); got != "P" {
		t.Errorf("KeyName = %q, want P", got)
	}
}

// A disabled recorder neither records nor takes the focus.
func TestShortcutRecorderDisabled(t *testing.T) {
	var value Shortcut
	changing := false
	tt := shortcutView(func(c *ui.Context) {
		ShortcutRecorder(c, &value, ShortcutRecorderProps{
			Label: "Locked", Disabled: true,
			OnRecordingChange: func(bool) { changing = true },
		})
	})
	_ = tt.Click("Locked")
	tt.Key(ui.Ctrl, ui.KeyK)
	if changing || len(value) != 0 {
		t.Errorf("a disabled recorder started: changing=%v value=%+v", changing, value)
	}
	if tt.Focused("Locked") {
		t.Error("a disabled recorder took the focus")
	}
}

// The body is a 32-high control and a conflict bar sits below it.
func TestShortcutRecorderGeometry(t *testing.T) {
	value := Shortcut{{Mods: ui.Ctrl, Code: ui.CodeKeyK}}
	tt := shortcutView(func(c *ui.Context) {
		ShortcutRecorder(c, &value, ShortcutRecorderProps{
			Label: "Geometry",
			Validate: func(Shortcut) ShortcutCheck {
				return ShortcutCheck{Status: ShortcutWarning, Message: "Below the field"}
			},
		})
	})
	body, ok := tt.Find("Geometry")
	if !ok {
		t.Fatal("the recorder body is not placed")
	}
	if body.H < InlineHeight {
		t.Errorf("recorder is %v high, want at least %v", body.H, InlineHeight)
	}
	hint, ok := tt.Find("Below the field")
	if !ok {
		t.Fatal("the conflict line is not placed")
	}
	if hint.Y < body.Y+body.H {
		t.Errorf("the conflict line at Y %v starts inside the recorder ending at %v", hint.Y, body.Y+body.H)
	}
}
