package events

import (
	"sync"
	"testing"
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

func TestManagerNilAndUncomparable(t *testing.T) {
	var m Manager
	var got []int
	l1 := NewListenerFunc(func(e int) { got = append(got, e) })
	l2 := uncomparableListener{fn: func(Event) {}}
	l3 := dynamicUncomparableListener{tag: []int{1}}
	l4 := NewListenerFunc[int](nil)
	if l4 != nil {
		t.Fatalf("NewListenerFunc(nil) = %v, want nil", l4)
	}

	m.AddListeners(nil, l1, l2, l3, l4)
	m.Dispatch(42)
	if len(got) != 1 || got[0] != 42 {
		t.Fatalf("got = %v, want [42]", got)
	}

	// Removing uncomparable listeners (static or dynamic) must not panic.
	m.RemoveListeners(nil, l2, l3, l1)
	m.Dispatch(99)
	if len(got) != 1 {
		t.Fatalf("removed listener still received event: %v", got)
	}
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
