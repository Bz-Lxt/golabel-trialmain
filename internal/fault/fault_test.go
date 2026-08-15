package fault

import "testing"

func TestClassifyBare(t *testing.T) {
	if Classify(nil) != "ok" {
		t.Fatal("nil")
	}
	if Classify(ErrExpired) != "expired" {
		t.Fatal("expired")
	}
	if Classify(ErrDenied) != "denied" {
		t.Fatal("denied")
	}
}

func TestAnnotateNil(t *testing.T) {
	if Annotate(nil, "x") != nil {
		t.Fatal("nil annotate")
	}
}
