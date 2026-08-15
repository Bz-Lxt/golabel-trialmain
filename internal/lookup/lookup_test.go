package lookup

import "testing"

func TestFindHit(t *testing.T) {
	m := map[string]Account{"u1": {ID: "u1", Name: "Ada"}}
	acc, ok := Find(m, "u1")
	if !ok || acc.Name != "Ada" {
		t.Fatalf("%v %v", acc, ok)
	}
}
