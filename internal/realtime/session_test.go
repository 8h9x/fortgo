package realtime

import (
	"context"
	"testing"
	"testing/synctest"

	"github.com/8h9x/fortgo/events"
)

func TestCloseWaitsForDispatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started, release := make(chan struct{}), make(chan struct{})
		s := &Session{}
		s.Serve = func(ctx context.Context, ready func() bool) error {
			ready()
			s.Emit("event")
			<-ctx.Done()
			return ctx.Err()
		}
		s.Dispatch = func(events.Event) {
			close(started)
			<-release
		}
		if err := s.Open(t.Context()); err != nil {
			t.Fatal(err)
		}
		<-started

		closed := make(chan struct{})
		go func() {
			s.Close()
			close(closed)
		}()
		synctest.Wait()
		select {
		case <-closed:
			t.Fatal("Close returned while Dispatch was running")
		default:
		}

		close(release)
		synctest.Wait()
		select {
		case <-closed:
		default:
			t.Fatal("Close did not return after Dispatch did")
		}

		// The previous dispatcher has ended, so the session can be opened again.
		s.Dispatch = nil
		if err := s.Open(t.Context()); err != nil {
			t.Fatal(err)
		}
		s.Close()
	})
}
