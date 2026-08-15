package lookup

import "testing"

func TestFindMissIsNotFound(t *testing.T) {
	m := map[string]Account{"u1": {ID: "u1", Name: "Ada"}}
	acc, ok := Find(m, "missing")
	if ok {
		t.Fatalf("missing must not report found, got %#v", acc)
	}
}
