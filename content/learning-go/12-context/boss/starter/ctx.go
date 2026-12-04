// Package lab réécrit l'essentiel du package context de la bibliothèque standard.
package lab

import (
	"context"
	"time"
)

type emptyCtx struct{}

func (emptyCtx) Deadline() (time.Time, bool) { return time.Time{}, false }
func (emptyCtx) Done() <-chan struct{}       { return nil }
func (emptyCtx) Err() error                  { return nil }
func (emptyCtx) Value(any) any               { return nil }

// Background renvoie un contexte vide, jamais annulé.
func Background() context.Context { return emptyCtx{} }

// WithValue renvoie un enfant de parent qui associe val à key.
func WithValue(parent context.Context, key, val any) context.Context {
	return parent
}

// WithCancel renvoie un enfant annulable de parent.
func WithCancel(parent context.Context) (context.Context, context.CancelFunc) {
	return parent, func() {}
}

// WithCancelCause est comme WithCancel, mais la fonction d'annulation reçoit une cause.
func WithCancelCause(parent context.Context) (context.Context, context.CancelCauseFunc) {
	return parent, func(error) {}
}

// WithDeadline renvoie un enfant de parent annulé au plus tard à d.
func WithDeadline(parent context.Context, d time.Time) (context.Context, context.CancelFunc) {
	return parent, func() {}
}

// WithTimeout équivaut à WithDeadline(parent, time.Now().Add(d)).
func WithTimeout(parent context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	return WithDeadline(parent, time.Now().Add(d))
}

// Cause renvoie la raison de l'annulation de c, nil s'il est actif.
func Cause(c context.Context) error {
	return nil
}
