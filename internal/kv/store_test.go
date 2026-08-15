package kv

import "testing"

func TestStoreRoundTrip(t *testing.T) {
	s := New()
	s.Set("a", "1")
	v, ok := s.Get("a")
	if !ok || v != "1" {
		t.Fatalf("%v %v", v, ok)
	}
	if len(s.Keys()) != 1 {
		t.Fatal("keys")
	}
}
