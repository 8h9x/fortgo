// Package realtime contains what the XMPP and STOMP clients have in common: it
// keeps a connection open and delivers its events.
package realtime

import (
	"context"
	"errors"
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/8h9x/fortgo/events"
)

const (
	minRetryDelay = time.Second
	maxRetryDelay = time.Minute
	// A connection that lasted this long is considered to have been stable.
	stableAfter = time.Minute
	// A connection that takes longer than this to become ready is given up.
	readyTimeout = 30 * time.Second

	eventQueueSize = 1024
)

var (
	// ErrAlreadyOpen is returned when opening a session that is already open.
	ErrAlreadyOpen = errors.New("connection is already open")
	// ErrNotOpen is returned when an operation requires an open connection.
	ErrNotOpen = errors.New("connection is not open")

	errReadyTimeout = errors.New("timed out waiting for the connection to become ready")
)

// ServeFunc opens a connection, calls ready once it can be used and serves it
// until it is lost or ctx is done. ready reports whether the connection became
// ready before the startup timeout elapsed. ServeFunc must not return before
// the connection is closed, and must call ready on the goroutine it was called
// on.
type ServeFunc func(ctx context.Context, ready func() bool) error

// Session keeps a connection open by calling Serve again whenever it returns.
// The fields must be set before it is opened.
type Session struct {
	Serve ServeFunc
	// Dispatch is called with each event, one at a time. It must not call
	// Close, which waits for it to return.
	Dispatch func(event events.Event)
	Logger   *slog.Logger

	mu     sync.Mutex
	cancel context.CancelFunc
	done   chan struct{} // closed once the connection and dispatcher ended, nil if never opened
	queue  chan events.Event
}

// Open opens the connection and returns once it is ready. If that fails, the
// error is returned and no further attempts are made. Afterwards the session
// is independent of ctx and lasts until Close is called.
func (s *Session) Open(ctx context.Context) error {
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}

	s.mu.Lock()
	if s.done != nil {
		select {
		case <-s.done:
		default:
			s.mu.Unlock()
			return ErrAlreadyOpen
		}
	}
	runCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	done := make(chan struct{})
	queue := make(chan events.Event, eventQueueSize)
	s.cancel, s.done, s.queue = cancel, done, queue
	s.mu.Unlock()

	opened := make(chan error, 1)
	var wg sync.WaitGroup
	wg.Go(func() { s.dispatch(runCtx, queue) })
	wg.Go(func() {
		defer cancel() // also ends the dispatcher
		s.run(runCtx, opened)
	})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case err := <-opened:
		if err != nil {
			<-done
		}
		return err
	case <-ctx.Done():
		cancel()
		<-done
		return context.Cause(ctx)
	}
}

// Close closes the connection and waits until that is done and Dispatch has
// returned. Events that were not dispatched yet are discarded.
func (s *Session) Close() {
	s.mu.Lock()
	cancel, done := s.cancel, s.done
	s.mu.Unlock()

	if done == nil {
		return
	}
	cancel()
	<-done
}

func (s *Session) logger() *slog.Logger {
	if s.Logger != nil {
		return s.Logger
	}
	return slog.Default()
}

// Emit queues an event. It never blocks, so that slow listeners do not stop the
// connection from being read, which would cause it to be lost.
func (s *Session) Emit(event events.Event) {
	s.mu.Lock()
	queue := s.queue
	s.mu.Unlock()
	if queue == nil {
		return
	}

	select {
	case queue <- event:
	default:
		s.logger().Error("event discarded because listeners are too slow")
	}
}

func (s *Session) dispatch(ctx context.Context, queue <-chan events.Event) {
	for {
		select {
		case <-ctx.Done():
			return
		case event := <-queue:
			if ctx.Err() != nil {
				return
			}
			if s.Dispatch != nil {
				s.Dispatch(event)
			}
		}
	}
}

func (s *Session) run(ctx context.Context, opened chan<- error) {
	delay := minRetryDelay
	for first := true; ; first = false {
		readyAt, err := s.serveOnce(ctx, func() {
			if first {
				opened <- nil
			}
		})
		if first && readyAt.IsZero() {
			opened <- err
			return
		}
		if ctx.Err() != nil {
			return
		}

		if !readyAt.IsZero() && time.Since(readyAt) >= stableAfter {
			delay = minRetryDelay
		}
		// Up to 50% jitter spreads the attempts of many clients.
		wait := delay + rand.N(delay/2)
		delay = min(delay*2, maxRetryDelay)

		s.logger().Warn("connection lost, reconnecting", "error", err, "wait", wait)
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func (s *Session) serveOnce(ctx context.Context, onReady func()) (readyAt time.Time, err error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	timeout := time.AfterFunc(readyTimeout, func() { cancel(errReadyTimeout) })
	defer timeout.Stop()

	var readyOnce sync.Once
	err = s.Serve(ctx, func() bool {
		ok := false
		readyOnce.Do(func() {
			if ctx.Err() != nil || !timeout.Stop() {
				return
			}
			ok = true
			readyAt = time.Now()
			onReady()
		})
		return ok
	})
	if cause := context.Cause(ctx); cause != nil {
		err = cause
	} else if err == nil {
		err = errors.New("connection closed")
	}
	return readyAt, err
}
