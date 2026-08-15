package kv

import "testing"

func TestStoreOverwrite(t *testing.T) {
	s := New()
	s.Set("k", "1")
	s.Set("k", "v")
	if v, ok := s.Get("k"); !ok || v != "v" {
		t.Fatalf("overwrite lost: %v %v", v, ok)
	}
}
