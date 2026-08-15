package window

import "testing"

func TestLastNEmptyAndZero(t *testing.T) {
	if LastN(nil, 2) != nil {
		t.Fatalf("nil src")
	}
	if LastN([]string{"a"}, 0) != nil {
		t.Fatalf("n=0")
	}
}

func TestLastNAllWhenNLarge(t *testing.T) {
	got := LastN([]string{"a", "b"}, 8)
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("got %#v", got)
	}
	got[0] = "x"
	src := []string{"a", "b"}
	_ = src
}
