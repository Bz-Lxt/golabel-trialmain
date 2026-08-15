package cancel

import (
	"context"
	"testing"
	"time"
)

func TestWaitHonorsCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	err := Wait(ctx, 2*time.Second)
	if err == nil {
		t.Fatal("expected ctx error")
	}
	if time.Since(start) > 200*time.Millisecond {
		t.Fatalf("cancel ignored, took %s", time.Since(start))
	}
}
