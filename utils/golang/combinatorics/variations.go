package combinatorics

import "strings"

// VariationsWithRepetition input: []string{"+", "*"}, 3, []string{}
// produces:
// [[+ + +] [+ + *] [+ * +] [+ * *] [* + +] [* + *] [* * +] [* * *]]
func VariationsWithRepetition(input []string, depth int, product []string) [][]string {
	if depth == len(product) {
		tmp := make([]string, len(product))
		copy(tmp, product)
		return [][]string{tmp}
	} else {
		var resp [][]string
		for _, i := range input {
			resp = append(resp, VariationsWithRepetition(input, depth, append(product, i))...)
		}
		return resp
	}
}

func VariationsStringWithRepetition(input []string, depth int, product []string) []string {
	if depth == len(product) {
		return []string{strings.Join(product, "")}
	}

	var resp []string
	for _, i := range input {
		resp = append(resp, VariationsStringWithRepetition(input, depth, append(product, i))...)
	}
	return resp
}

func VariationsStringWithoutRepetition(input []string, depth int) []string {
	used := make([]bool, len(input))
	var resp []string

	var backtrack func(product []string)
	backtrack = func(product []string) {
		if len(product) == depth {
			resp = append(resp, strings.Join(product, ""))
			return
		}

		for idx, val := range input {
			if used[idx] {
				continue
			}
			used[idx] = true
			backtrack(append(product, val))
			used[idx] = false
		}
	}

	backtrack(nil)
	return resp
}
