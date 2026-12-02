package bind

import (
	"errors"
	"testing"
	"time"
)

// A zero Tag is ready: it reports Bad until published and refuses writes.
func TestTagZeroValue(t *testing.T) {
	var tag Tag[float64]
	r := tag.Snapshot()
	if r.Quality != Bad {
		t.Errorf("unpublished quality = %v, want Bad", r.Quality)
	}
	if tag.Writable() {
		t.Error("a tag without Send is writable")
	}
	if err := tag.Write(1); !errors.Is(err, ErrReadOnly) {
		t.Errorf("Write on a read-only tag = %v, want ErrReadOnly", err)
	}
}

// Publish replaces the reading, and Snapshot returns it unchanged.
func TestTagPublishAndSnapshot(t *testing.T) {
	var tag Tag[float64]
	at := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	tag.Publish(Reading[float64]{Value: 72.5, Quality: Uncertain, At: at})

	got := tag.Snapshot()
	if got.Value != 72.5 || got.Quality != Uncertain || !got.At.Equal(at) {
		t.Errorf("Snapshot = %+v, want 72.5/Uncertain/%v", got, at)
	}
}

// A Tag with a writer writes through it; Local is the writable in-memory form.
func TestTagWrite(t *testing.T) {
	var got float64
	tag := NewTag(func(v float64) error {
		got = v
		return nil
	})
	if !tag.Writable() {
		t.Error("a tag with a writer is not writable")
	}
	if err := tag.Write(12); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if got != 12 {
		t.Errorf("Send got %v, want 12", got)
	}

	local := Local(3.0)
	if !local.Writable() {
		t.Error("Local is not writable")
	}
	if err := local.Write(8.0); err != nil {
		t.Fatalf("Local.Write: %v", err)
	}
	if got := local.Snapshot(); got.Value != 8 || got.Quality != Good {
		t.Errorf("Local snapshot = %+v, want 8/Good", got)
	}
}

// SetSend attaches a writer after construction, and nil takes it away again.
func TestTagSetSend(t *testing.T) {
	var tag Tag[int]
	tag.SetSend(func(v int) error { return nil })
	if !tag.Writable() {
		t.Error("a tag with a setter writer is not writable")
	}
	if err := tag.Write(1); err != nil {
		t.Errorf("Write after SetSend = %v", err)
	}
	tag.SetSend(nil)
	if tag.Writable() {
		t.Error("a tag whose writer was cleared is writable")
	}
	if err := tag.Write(1); !errors.Is(err, ErrReadOnly) {
		t.Errorf("Write after SetSend(nil) = %v, want ErrReadOnly", err)
	}
}

// Notify runs after the cache is updated and outside its lock, so a frame
// request can read the tag it was called for.
func TestTagNotify(t *testing.T) {
	var tag Tag[int]
	calls := 0
	tag.SetNotify(func() {
		calls++
		if got := tag.Snapshot().Value; got != 5 {
			t.Errorf("Notify snapshot = %v, want 5", got)
		}
	})
	tag.PublishValue(5)
	if calls != 1 {
		t.Errorf("Notify calls = %d, want 1", calls)
	}
	tag.Publish(Reading[int]{Value: 5, Quality: Uncertain})
	if calls != 2 {
		t.Errorf("Notify calls = %d, want 2", calls)
	}
}

// PublishValue stamps a Good reading with the current time.
func TestPublishValue(t *testing.T) {
	var tag Tag[bool]
	before := time.Now()
	tag.PublishValue(true)
	after := time.Now()

	got := tag.Snapshot()
	if got.Value != true || got.Quality != Good {
		t.Errorf("PublishValue snapshot = %+v, want true/Good", got)
	}
	if got.At.Before(before) || got.At.After(after) {
		t.Errorf("PublishValue time %v is outside [%v, %v]", got.At, before, after)
	}
}
