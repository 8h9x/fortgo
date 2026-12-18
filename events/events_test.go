package events

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type uncomparableListener struct {
	fn func(Event)
}

func (u uncomparableListener) OnEvent(e Event) {
	u.fn(e)
}

type dynamicUncomparableListener struct {
	tag any
}

func (dynamicUncomparableListener) OnEvent(Event) {}

// countingHandler counts the records that are logged.
type countingHandler struct{ n atomic.Int32 }

func (h *countingHandler) Enabled(context.Context, slog.Level) bool  { return true }
func (h *countingHandler) Handle(context.Context, slog.Record) error { h.n.Add(1); return nil }
func (h *countingHandler) WithAttrs([]slog.Attr) slog.Handler        { return h }
func (h *countingHandler) WithGroup(string) slog.Handler             { return h }

func receive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for event")
		panic("unreachable")
	}
}

func nothing[T any](t *testing.T, ch <-chan T) {
	t.Helper()
	select {
	case v := <-ch:
		t.Fatalf("unexpected event %v", v)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestManagerNilAndUncomparable(t *testing.T) {
	var m Manager
	got := make(chan int, 10)
	l1 := NewListenerFunc(func(e int) { got <- e })
	l2 := uncomparableListener{fn: func(Event) {}}
	l3 := dynamicUncomparableListener{tag: []int{1}}
	l4 := NewListenerFunc[int](nil)
	if l4 != nil {
		t.Fatalf("NewListenerFunc(nil) = %v, want nil", l4)
	}
	if Async(nil) != nil {
		t.Fatal("Async(nil) is not nil")
	}

	m.AddListeners(nil, l1, l2, l3, l4)
	m.Dispatch(42)
	if e := receive(t, got); e != 42 {
		t.Fatalf("got %d, want 42", e)
	}

	// Removing uncomparable listeners (static or dynamic) must not panic.
	m.RemoveListeners(nil, l2, l3, l1)
	m.Dispatch(99)
	nothing(t, got)
}

func TestManagerOrder(t *testing.T) {
	var m Manager
	got := make(chan int, 100)
	m.AddListeners(NewListenerFunc(func(e int) { got <- e }))
	for i := range 100 {
		m.Dispatch(i)
	}
	for i := range 100 {
		if e := receive(t, got); e != i {
			t.Fatalf("event %d is %d", i, e)
		}
	}
}

func TestManagerSlowListenerOnlyHoldsUpItself(t *testing.T) {
	var m Manager
	release := make(chan struct{})
	slow := make(chan int, 10)
	fast := make(chan int, 10)
	m.AddListeners(
		NewListenerFunc(func(e int) { <-release; slow <- e }),
		NewListenerFunc(func(e int) { fast <- e }),
	)

	done := make(chan struct{})
	go func() {
		m.Dispatch(1)
		m.Dispatch(2)
		close(done)
	}()
	receive(t, done) // Dispatch does not wait for listeners
	if receive(t, fast) != 1 || receive(t, fast) != 2 {
		t.Fatal("fast listener got events out of order")
	}
	nothing(t, slow)

	close(release)
	if receive(t, slow) != 1 || receive(t, slow) != 2 {
		t.Fatal("slow listener got events out of order")
	}
}

func TestManagerDiscardsWhenFull(t *testing.T) {
	logs := &countingHandler{}
	m := Manager{Logger: slog.New(logs)}
	release := make(chan struct{})
	defer close(release)
	started := make(chan struct{}, 1)
	m.AddListeners(NewListenerFunc(func(int) {
		select {
		case started <- struct{}{}:
		default:
		}
		<-release
	}))

	m.Dispatch(0)
	receive(t, started) // the first event is out of the queue
	for i := range queueSize {
		m.Dispatch(i)
	}
	if n := logs.n.Load(); n != 0 {
		t.Fatalf("%d events discarded before the queue was full", n)
	}
	// Events the listener does not want take no room.
	for range 10 {
		m.Dispatch("ignored")
	}
	m.Dispatch(-1)
	if n := logs.n.Load(); n != 1 {
		t.Fatalf("%d events discarded, want 1", n)
	}
}

func TestManagerRemoveDiscardsQueued(t *testing.T) {
	var m Manager
	release := make(chan struct{})
	started := make(chan int, 10)
	got := make(chan int, 10)
	l := NewListenerFunc(func(e int) { started <- e; <-release; got <- e })
	m.AddListeners(l)
	m.Dispatch(1)
	m.Dispatch(2)
	receive(t, started)
	m.RemoveListeners(l)
	close(release)

	// The event being handled is finished, the queued one is not delivered.
	if e := receive(t, got); e != 1 {
		t.Fatalf("got %d, want 1", e)
	}
	nothing(t, got)
}

func TestAsync(t *testing.T) {
	var m Manager
	second := make(chan struct{})
	got := make(chan int, 10)
	l := Async(NewListenerFunc(func(e int) {
		if e == 1 {
			<-second // would never finish if events were handled one at a time
		} else {
			close(second)
		}
		got <- e
	}))
	m.AddListeners(l)
	m.Dispatch(1)
	m.Dispatch("ignored")
	m.Dispatch(2)
	a, b := receive(t, got), receive(t, got)
	if a+b != 3 {
		t.Fatalf("got %d and %d", a, b)
	}

	m.RemoveListeners(l)
	m.Dispatch(3)
	nothing(t, got)
}

func TestManagerConcurrent(t *testing.T) {
	var m Manager
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			l := NewListenerFunc(func(int) {})
			m.AddListeners(l)
			m.Dispatch(1)
			m.RemoveListeners(l)
		})
	}
	wg.Wait()
}
