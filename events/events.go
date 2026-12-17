// Package events delivers events to listeners.
//
// The types of the events are defined by the packages that produce them, such
// as xmpp and stomp.
package events

import (
	"reflect"
	"slices"
	"sync"
)

// Event is a pointer to a struct, such as *xmpp.FriendUpdated.
type Event any

// Listener receives events of any type.
type Listener interface {
	OnEvent(event Event)
}

type listenerFunc[E Event] struct {
	f func(event E)
}

func (l *listenerFunc[E]) OnEvent(event Event) {
	if e, ok := event.(E); ok {
		l.f(e)
	}
}

// NewListenerFunc returns a Listener that calls f for events of type E. Use
// [Event] as the type to receive all of them. It returns nil if f is nil.
func NewListenerFunc[E Event](f func(event E)) Listener {
	if f == nil {
		return nil
	}
	return &listenerFunc[E]{f}
}

// Manager passes events on to its listeners. The zero value is ready to use,
// and it is safe for concurrent use.
type Manager struct {
	mu        sync.RWMutex
	listeners []Listener
}

// AddListeners registers listeners. Nil listeners are ignored.
func (m *Manager) AddListeners(listeners ...Listener) {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Clipping makes append copy, as Dispatch may be iterating over the slice.
	next := slices.Clip(m.listeners)
	for _, l := range listeners {
		if l != nil {
			next = append(next, l)
		}
	}
	m.listeners = next
}

// RemoveListeners removes listeners that were registered before. The same
// values that were passed to AddListeners must be used; listeners must be
// comparable (such as pointers or those returned by [NewListenerFunc]) to be
// removed.
func (m *Manager) RemoveListeners(listeners ...Listener) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.listeners = slices.DeleteFunc(slices.Clone(m.listeners), func(l Listener) bool {
		return slices.ContainsFunc(listeners, func(target Listener) bool {
			return listenersEqual(l, target)
		})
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

// Dispatch calls all listeners in the order they were added and returns when
// they are done.
func (m *Manager) Dispatch(event Event) {
	m.mu.RLock()
	listeners := m.listeners
	m.mu.RUnlock()

	for _, l := range listeners {
		l.OnEvent(event)
	}
}
