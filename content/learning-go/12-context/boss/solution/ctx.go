// Package lab réécrit l'essentiel du package context de la bibliothèque standard.
package lab

import (
	"context"
	"sync"
	"time"
)

type emptyCtx struct{}

func (emptyCtx) Deadline() (time.Time, bool) { return time.Time{}, false }
func (emptyCtx) Done() <-chan struct{}       { return nil }
func (emptyCtx) Err() error                  { return nil }
func (emptyCtx) Value(any) any               { return nil }

// Background renvoie un contexte vide, jamais annulé.
func Background() context.Context { return emptyCtx{} }

type valueCtx struct {
	context.Context
	key, val any
}

func (c *valueCtx) Value(key any) any {
	if c.key == key {
		return c.val
	}
	return c.Context.Value(key)
}

// WithValue renvoie un enfant de parent qui associe val à key.
func WithValue(parent context.Context, key, val any) context.Context {
	if key == nil {
		panic("nil key")
	}
	return &valueCtx{parent, key, val}
}

// cancelKey permet à un enfant de retrouver le cancelCtx le plus proche parmi ses ancêtres.
type cancelKeyType struct{}

var cancelKey cancelKeyType

type cancelCtx struct {
	context.Context // le parent

	mu       sync.Mutex
	done     chan struct{}
	err      error
	cause    error
	children map[*cancelCtx]struct{}
	parentCC *cancelCtx    // parent de notre package, si c'en est un
	stop     chan struct{} // arrête la goroutine qui surveille un parent étranger
	timer    *time.Timer
	deadline time.Time
	hasDL    bool
}

func (c *cancelCtx) Value(key any) any {
	if key == cancelKey {
		return c
	}
	return c.Context.Value(key)
}

func (c *cancelCtx) Done() <-chan struct{} { return c.done }

func (c *cancelCtx) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.err
}

func (c *cancelCtx) Deadline() (time.Time, bool) {
	if c.hasDL {
		return c.deadline, true
	}
	return c.Context.Deadline()
}

// cancel annule c et ses enfants ; remove retire c de son parent.
func (c *cancelCtx) cancel(remove bool, err, cause error) {
	if cause == nil {
		cause = err
	}
	c.mu.Lock()
	if c.err != nil {
		c.mu.Unlock()
		return
	}
	c.err, c.cause = err, cause
	close(c.done)
	children := c.children
	c.children = nil
	if c.timer != nil {
		c.timer.Stop()
	}
	if c.stop != nil {
		close(c.stop)
	}
	c.mu.Unlock()
	for child := range children {
		child.cancel(false, err, cause)
	}
	if remove && c.parentCC != nil {
		p := c.parentCC
		p.mu.Lock()
		delete(p.children, c)
		p.mu.Unlock()
	}
}

func newCancelCtx(parent context.Context) *cancelCtx {
	if parent == nil {
		panic("nil parent")
	}
	c := &cancelCtx{Context: parent, done: make(chan struct{})}
	if parent.Done() == nil {
		return c // le parent ne sera jamais annulé
	}
	if p, ok := parent.Value(cancelKey).(*cancelCtx); ok && p.done == parent.Done() {
		p.mu.Lock()
		if p.err != nil {
			err, cause := p.err, p.cause
			p.mu.Unlock()
			c.cancel(false, err, cause)
			return c
		}
		if p.children == nil {
			p.children = map[*cancelCtx]struct{}{}
		}
		p.children[c] = struct{}{}
		c.parentCC = p
		p.mu.Unlock()
		return c
	}
	// Parent étranger : une goroutine le surveille jusqu'à ce que l'un des deux soit annulé.
	select {
	case <-parent.Done():
		c.cancel(false, parent.Err(), context.Cause(parent))
		return c
	default:
	}
	c.stop = make(chan struct{})
	go func() {
		select {
		case <-parent.Done():
			c.cancel(false, parent.Err(), context.Cause(parent))
		case <-c.stop:
		}
	}()
	return c
}

// WithCancel renvoie un enfant annulable de parent.
func WithCancel(parent context.Context) (context.Context, context.CancelFunc) {
	c := newCancelCtx(parent)
	return c, func() { c.cancel(true, context.Canceled, nil) }
}

// WithCancelCause est comme WithCancel, mais la fonction d'annulation reçoit une cause.
func WithCancelCause(parent context.Context) (context.Context, context.CancelCauseFunc) {
	c := newCancelCtx(parent)
	return c, func(cause error) { c.cancel(true, context.Canceled, cause) }
}

// WithDeadline renvoie un enfant de parent annulé au plus tard à d.
func WithDeadline(parent context.Context, d time.Time) (context.Context, context.CancelFunc) {
	if cur, ok := parent.Deadline(); ok && cur.Before(d) {
		return WithCancel(parent)
	}
	c := newCancelCtx(parent)
	c.deadline, c.hasDL = d, true
	cancel := func() { c.cancel(true, context.Canceled, nil) }
	dur := time.Until(d)
	if dur <= 0 {
		c.cancel(true, context.DeadlineExceeded, nil)
		return c, cancel
	}
	c.mu.Lock()
	if c.err == nil {
		c.timer = time.AfterFunc(dur, func() { c.cancel(true, context.DeadlineExceeded, nil) })
	}
	c.mu.Unlock()
	return c, cancel
}

// WithTimeout équivaut à WithDeadline(parent, time.Now().Add(d)).
func WithTimeout(parent context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	return WithDeadline(parent, time.Now().Add(d))
}

// Cause renvoie la raison de l'annulation de c, nil s'il est actif.
func Cause(c context.Context) error {
	if cc, ok := c.Value(cancelKey).(*cancelCtx); ok && cc.done == c.Done() {
		cc.mu.Lock()
		defer cc.mu.Unlock()
		if cc.err != nil {
			return cc.cause
		}
		return nil
	}
	return context.Cause(c)
}
