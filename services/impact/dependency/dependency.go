package dependency

var dependencyMap = map[string][]string{
	"User Service": {
		"Order Service",
		"Payment Service",
		"Notification Service",
	},

	"Order Service": {
		"Inventory Service",
		"Payment Service",
	},

	"Payment Service": {
		"Bank Service",
		"Notification Service",
	},

	"Inventory Service": {
		"Warehouse Service",
	},
}

func FindAffectedComponents(service string) []string {

	visited := make(map[string]bool)
	var affected []string

	var dfs func(string)

	dfs = func(s string) {

		if visited[s] {
			return
		}

		visited[s] = true

		children, ok := dependencyMap[s]
		if !ok {
			return
		}

		for _, child := range children {
			if !visited[child] {
				dfs(child)
				affected = append(affected, child)
			}

		}
	}

	dfs(service)

	return affected
}
