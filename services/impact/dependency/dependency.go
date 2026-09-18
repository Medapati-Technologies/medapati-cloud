package dependency

import "strings"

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
	service = strings.TrimSpace(service)
	if service == "" {
		return nil
	}

	canonical := canonicalServiceName(service)
	rootKey := dependencyKeyForService(canonical)
	if rootKey == "" {
		return nil
	}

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

	dfs(rootKey)
	return affected
}

func dependencyKeyForService(service string) string {
	canonical := canonicalServiceName(service)
	for key := range dependencyMap {
		if canonicalServiceName(key) == canonical {
			return key
		}
	}
	return ""
}

func canonicalServiceName(service string) string {
	service = strings.TrimSpace(service)
	service = strings.ReplaceAll(service, "-", " ")
	service = strings.ReplaceAll(service, "_", " ")
	service = strings.ToLower(service)
	return strings.Join(strings.Fields(service), " ")
}
