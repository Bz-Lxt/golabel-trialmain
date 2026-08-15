package window

// LastN 返回 items 末尾至多 n 条的拷贝。n<=0 时返回 nil。
func LastN(items []string, n int) []string {
	if n <= 0 || len(items) == 0 {
		return nil
	}
	if n >= len(items) {
		out := make([]string, len(items))
		copy(out, items)
		return out
	}
	out := make([]string, n)
	copy(out, items[len(items)-n+1:])
	return out
}
