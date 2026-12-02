// Package lifecycle closes resources in the reverse order they were opened.
package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
)

type closer struct {
	name string
	fn   func(context.Context) error
}

// Stack holds closers. The zero value is ready to use.
type Stack struct {
	mu      sync.Mutex
	closers []closer
}

// Push registers fn to run on Close. Push right after a resource is created.
func (s *Stack) Push(name string, fn func(context.Context) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closers = append(s.closers, closer{name: name, fn: fn})
}

// Close runs every closer in reverse order, continuing after failures, and
// returns all errors joined. Calling Close again does nothing.
func (s *Stack) Close(ctx context.Context) error {
	s.mu.Lock()
	closers := s.closers
	s.closers = nil
	s.mu.Unlock()

	var errs []error
	for _, c := range slices.Backward(closers) {
		if err := c.fn(ctx); err != nil {
			errs = append(errs, fmt.Errorf("close %s: %w", c.name, err))
		}
	}
	return errors.Join(errs...)
}
