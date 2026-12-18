// Package events delivers events to listeners.
//
// The types of the events are defined by the packages that produce them, such
// as xmpp and stomp.
package events

import (
	"fmt"
	"log/slog"
	"reflect"
	"slices"
	"sync"
)

// queueSize is how many events a listener can fall behind before further ones
// are discarded.
const queueSize = 1024

// Event is a pointer to a struct, such as *xmpp.FriendUpdated.
type Event any

// Listener receives events of any type.
type Listener interface {
	OnEvent(event Event)
}

// filter is implemented by listeners that only want some events, so that the
// others neither take up room in their queue nor start goroutines.
type filter interface {
	accepts(event Event) bool
}

func accepts(l Listener, event Event) bool {
	f, ok := l.(filter)
	return !ok || f.accepts(event)
}

type listenerFunc[E Event] struct {
	f func(event E)
}

func (l *listenerFunc[E]) OnEvent(event Event) {
	if e, ok := event.(E); ok {
		l.f(e)
	}
}

func (l *listenerFunc[E]) accepts(event Event) bool {
	_, ok := event.(E)
	return ok
}

// NewListenerFunc returns a Listener that calls f for events of type E. Use
// [Event] as the type to receive all of them. It returns nil if f is nil.
func NewListenerFunc[E Event](f func(event E)) Listener {
	if f == nil {
		return nil
	}
	return &listenerFunc[E]{f}
}

type asyncListener struct {
	l Listener
}

func (a *asyncListener) OnEvent(event Event) {
	go a.l.OnEvent(event)
}

func (a *asyncListener) accepts(event Event) bool {
	return accepts(a.l, event)
}

// Async returns a Listener that handles each event in a new goroutine, so it
// may wait or do slow work without holding up the events after it. Unlike
// other listeners, it can receive events concurrently and in any order. Pass
// the returned value to [Manager.RemoveListeners] to remove it. It returns nil
// if l is nil.
func Async(l Listener) Listener {
	if l == nil {
		return nil
	}
	return &asyncListener{l}
}

// worker delivers events to one listener, one at a time and in order.
type worker struct {
	l     Listener
	queue chan Event
	stop  chan struct{}
}

func (w *worker) run() {
	for {
		select {
		case <-w.stop:
			return
		case event := <-w.queue:
			// Prefer stopping if both are ready.
			select {
			case <-w.stop:
				return
			default:
			}
			w.l.OnEvent(event)
		}
	}
}

// Manager passes events on to its listeners. Each listener has its own queue
// and goroutine, so it receives events one at a time and in the order they were
// dispatched, while a slow listener only holds up itself. The zero value is
// ready to use, and it is safe for concurrent use.
type Manager struct {
	// Logger reports events that were discarded because a listener fell too
	// far behind. If nil, [slog.Default] is used.
	Logger *slog.Logger

	mu      sync.RWMutex
	workers []*worker
}

// AddListeners registers listeners. Nil listeners are ignored.
func (m *Manager) AddListeners(listeners ...Listener) {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Clipping makes append copy, as Dispatch may be iterating over the slice.
	next := slices.Clip(m.workers)
	for _, l := range listeners {
		if l == nil {
			continue
		}
		w := &worker{l: l, queue: make(chan Event, queueSize), stop: make(chan struct{})}
		go w.run()
		next = append(next, w)
	}
	m.workers = next
}

// RemoveListeners removes listeners that were registered before. The same
// values that were passed to AddListeners must be used; listeners must be
// comparable (such as pointers or those returned by [NewListenerFunc] and
// [Async]) to be removed. Events that were not delivered to them yet are
// discarded, but they may still be handling one when this returns.
func (m *Manager) RemoveListeners(listeners ...Listener) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.workers = slices.DeleteFunc(slices.Clone(m.workers), func(w *worker) bool {
		remove := slices.ContainsFunc(listeners, func(target Listener) bool {
			return listenersEqual(w.l, target)
		})
		if remove {
			close(w.stop)
		}
		return remove
	})
}

func listenersEqual(a, b Listener) bool {
	if a == nil || b == nil {
		return a == b
	}
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	if va.Type() != vb.Type() || !va.Comparable() || !vb.Comparable() {
		return false
	}
	return va.Equal(vb)
}

// Dispatch queues an event for all listeners that want it. It does not wait
// for them, and never blocks: if a listener has fallen too far behind, the
// event is discarded for it.
func (m *Manager) Dispatch(event Event) {
	m.mu.RLock()
	workers := m.workers
	m.mu.RUnlock()

	for _, w := range workers {
		if !accepts(w.l, event) {
			continue
		}
		select {
		case w.queue <- event:
		default:
			m.logger().Error("event discarded because a listener is too slow",
				"event", fmt.Sprintf("%T", event))
		}
	}
}

func (m *Manager) logger() *slog.Logger {
	if m.Logger != nil {
		return m.Logger
	}
	return slog.Default()
}
