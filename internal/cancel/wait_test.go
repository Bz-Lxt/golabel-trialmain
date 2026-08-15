package cancel

import (
	"context"
	"testing"
	"time"
)

func TestWaitCompletes(t *testing.T) {
	if err := Wait(context.Background(), 5*time.Millisecond); err != nil {
		t.Fatal(err)
	}
}
