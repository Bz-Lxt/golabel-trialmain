package lookup

type Account struct {
	ID   string
	Name string
}

func Find(m map[string]Account, id string) (Account, bool) {
	acc, ok := m[id]
	return acc, ok
}
