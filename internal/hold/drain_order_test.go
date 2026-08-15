package hold

import (
	"errors"
	"io"
	"testing"
)

type recCloser struct {
	closed int
	err    error
}

func (c *recCloser) Close() error {
	c.closed++
	return c.err
}

func TestDrainClosesNowAndKeepsFirstError(t *testing.T) {
	a := &recCloser{err: errors.New("a")}
	b := &recCloser{}
	err := Drain([]io.Closer{a, b})
	if err == nil || err.Error() != "a" {
		t.Fatalf("first err = %v", err)
	}
	if a.closed != 1 || b.closed != 1 {
		t.Fatalf("close counts %d %d (must close immediately, once)", a.closed, b.closed)
	}
}
