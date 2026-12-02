package lifecycle

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStack_ClosesInReverseOrder(t *testing.T) {
	var order []string
	var s Stack
	for _, name := range []string{"a", "b", "c"} {
		s.Push(name, func(context.Context) error { order = append(order, name); return nil })
	}
	require.NoError(t, s.Close(t.Context()))
	assert.Equal(t, []string{"c", "b", "a"}, order)
}

func TestStack_JoinsErrorsAndContinues(t *testing.T) {
	var closedA bool
	var s Stack
	s.Push("a", func(context.Context) error { closedA = true; return nil })
	s.Push("b", func(context.Context) error { return errors.New("boom") })

	err := s.Close(t.Context())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "b")
	assert.Contains(t, err.Error(), "boom")
	assert.True(t, closedA)
}

func TestStack_CloseTwiceIsNoop(t *testing.T) {
	calls := 0
	var s Stack
	s.Push("a", func(context.Context) error { calls++; return nil })
	require.NoError(t, s.Close(t.Context()))
	require.NoError(t, s.Close(t.Context()))
	assert.Equal(t, 1, calls)
}
