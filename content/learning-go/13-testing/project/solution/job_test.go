package relay

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name string
		job  Job
		err  error
	}{
		{"email", Job{Kind: "email"}, nil},
		{"resize", Job{Kind: "resize"}, nil},
		{"webhook", Job{Kind: "webhook"}, nil},
		{"unknown kind", Job{Kind: "sms"}, ErrKind},
		{"empty kind", Job{}, ErrKind},
		{"payload at the limit", Job{Kind: "email", Payload: strings.Repeat("x", MaxPayload)}, nil},
		{"payload one byte too large", Job{Kind: "email", Payload: strings.Repeat("x", MaxPayload+1)}, ErrPayload},
		{"priority 0", Job{Kind: "email", Priority: 0}, nil},
		{"priority 9", Job{Kind: "email", Priority: 9}, nil},
		{"priority -1", Job{Kind: "email", Priority: -1}, ErrPriority},
		{"priority 10", Job{Kind: "email", Priority: 10}, ErrPriority},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := Validate(tt.job)
			if !errors.Is(err, tt.err) || (tt.err == nil && err != nil) {
				t.Errorf("Validate(%+v) = %v, want %v", tt.job, err, tt.err)
			}
		})
	}
}

func TestBackoff(t *testing.T) {
	tests := []struct {
		attempt int
		want    time.Duration
	}{
		{-1, 0},
		{0, 0},
		{1, 100 * time.Millisecond},
		{2, 200 * time.Millisecond},
		{3, 400 * time.Millisecond},
		{7, 6400 * time.Millisecond},
		{8, 10 * time.Second},
		{100, 10 * time.Second},
	}
	for _, tt := range tests {
		if got := Backoff(tt.attempt); got != tt.want {
			t.Errorf("Backoff(%d) = %v, want %v", tt.attempt, got, tt.want)
		}
	}
}
