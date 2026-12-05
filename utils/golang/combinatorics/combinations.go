package combinatorics

func Combinations[T any](items []T, k int) [][]T {
	var result [][]T
	n := len(items)
	if k <= 0 || k > n {
		return result
	}

	current := make([]T, k)

	var backtrack func(start, depth int)
	backtrack = func(start, depth int) {
		if depth == k {
			comb := make([]T, k)
			copy(comb, current)
			result = append(result, comb)
			return
		}

		for i := start; i <= n-(k-depth); i++ {
			current[depth] = items[i]
			backtrack(i+1, depth+1)
		}
	}

	backtrack(0, 0)
	return result
}
