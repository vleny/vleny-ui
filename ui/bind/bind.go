// Package bind defines the contract between a display and a plant value.
//
// A source returns the latest cached reading, never a device read while the
// interface builds a frame. A sink accepts a new value and is expected to
// enqueue it. Tag is the ready-made implementation: an adapter publishes
// readings from a subscription or poll loop, and a display takes snapshots.
//
// Protocol clients (OPC UA, Modbus, PLC, DAQ) stay outside this module. An
// adapter implements Source or writes into a Tag; the kit never imports it.
package bind

import (
	"errors"
	"sync"
	"time"
)

// Quality says how much a reading can be trusted.
type Quality uint8

const (
	// Good is a fresh value with no known problem. It is the zero value.
	Good Quality = iota
	// Uncertain is a value that may be stale or degraded.
	Uncertain
	// Bad is a value that must not be read as a measurement.
	Bad
)

// Reading is one value with its quality and source time.
type Reading[T any] struct {
	Value   T
	Quality Quality
	At      time.Time
}

// Source yields the latest cached reading. Snapshot must not block or do I/O:
// the interface calls it while building a frame.
type Source[T any] interface {
	Snapshot() Reading[T]
}

// Sink accepts a new value. Write should enqueue it for the adapter and return
// without waiting for the device, because controls call it from the UI thread.
type Sink[T any] interface {
	Write(T) error
}

// Binding is a value that can be read and written.
type Binding[T any] interface {
	Source[T]
	Sink[T]
	Writable() bool
}

// ErrReadOnly is returned by a Tag whose Send is nil.
var ErrReadOnly = errors.New("bind: read-only tag")

// Tag is the kit's default binding: a thread-safe cache of the latest reading
// plus an optional writer.
//
// Adapters call Publish from a subscription or poll loop. Displays call
// Snapshot while building a frame. Pass a *Tag: it contains a mutex and must
// not be copied after first use. The zero value is ready: Snapshot reports Bad
// until Publish sets a reading, and Write returns ErrReadOnly.
type Tag[T any] struct {
	// Name and Unit describe the plant point for the application's own use.
	// Displays do not read them; they take visible copy from their Props.
	Name string
	Unit string

	mu     sync.RWMutex
	send   func(T) error
	notify func()
	last   Reading[T]
	has    bool
}

// NewTag returns a writable tag whose Write calls send. A nil send makes a
// read-only tag, as the zero value is.
func NewTag[T any](send func(T) error) *Tag[T] {
	return &Tag[T]{send: send}
}

// SetSend replaces the function Write calls; nil makes the tag read-only. It
// is safe to call from any goroutine, and an adapter may attach a writer after
// construction. A Write already running keeps the function it took.
func (t *Tag[T]) SetSend(send func(T) error) {
	t.mu.Lock()
	t.send = send
	t.mu.Unlock()
}

// SetNotify replaces the function Publish runs after it stores a reading. It
// must return quickly and must not block, because it runs on the publishing
// goroutine. An adapter sets it to the interface's frame request, such as
// Context.Invalidate, so a reading from a poll loop reaches the screen without
// waiting for the user to touch something. It is safe to call from any
// goroutine, so the function may arrive after the tag is shared.
func (t *Tag[T]) SetNotify(notify func()) {
	t.mu.Lock()
	t.notify = notify
	t.mu.Unlock()
}

// Publish replaces the cached reading and then calls Notify. It is safe to
// call from any goroutine.
func (t *Tag[T]) Publish(r Reading[T]) {
	t.mu.Lock()
	t.last = r
	t.has = true
	notify := t.notify
	t.mu.Unlock()
	if notify != nil {
		notify()
	}
}

// PublishValue publishes v as a Good reading stamped now. It is a convenience
// for adapters that have no device status to map.
func (t *Tag[T]) PublishValue(v T) {
	t.Publish(Reading[T]{Value: v, Quality: Good, At: time.Now()})
}

// Snapshot returns the latest reading, or a Bad reading before the first
// Publish. It never waits on a device.
func (t *Tag[T]) Snapshot() Reading[T] {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if !t.has {
		return Reading[T]{Quality: Bad}
	}
	return t.last
}

// Write sends v through the writer SetSend installed. It returns ErrReadOnly
// when no writer is set.
func (t *Tag[T]) Write(v T) error {
	t.mu.RLock()
	send := t.send
	t.mu.RUnlock()
	if send == nil {
		return ErrReadOnly
	}
	return send(v)
}

// Writable reports whether Write sends a value.
func (t *Tag[T]) Writable() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.send != nil
}

// Local returns a writable in-memory tag. It is for gallery examples, tests
// and interface-only values, not for plant data.
func Local[T any](v T) *Tag[T] {
	t := &Tag[T]{}
	t.SetSend(func(v T) error {
		t.PublishValue(v)
		return nil
	})
	t.PublishValue(v)
	return t
}
