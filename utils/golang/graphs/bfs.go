package graphs

func BfsWithDistances(graph map[string][]string, start string) map[int][]string {
	result := make(map[int][]string)
	visited := make(map[string]bool)

	type node struct {
		name string
		dist int
	}

	queue := []node{{name: start, dist: 0}}
	visited[start] = true

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		result[current.dist] = append(result[current.dist], current.name)

		for _, neighbor := range graph[current.name] {
			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, node{name: neighbor, dist: current.dist + 1})
			}
		}
	}

	return result
}
