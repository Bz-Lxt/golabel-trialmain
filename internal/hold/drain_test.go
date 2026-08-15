package hold

import (
	"io"
	"testing"
)

type nopCloser struct{}

func (nopCloser) Close() error { return nil }

func TestDrainEmpty(t *testing.T) {
	if err := Drain(nil); err != nil {
		t.Fatal(err)
	}
	if err := Drain([]io.Closer{nopCloser{}}); err != nil {
		t.Fatal(err)
	}
}
