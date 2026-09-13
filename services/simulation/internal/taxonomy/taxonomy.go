package taxonomy

type Subcategory struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	ScenarioIDs []string `json:"scenarioIds"`
}

type Category struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Description   string        `json:"description"`
	Subcategories []Subcategory `json:"subcategories"`
}


var Categories = []Category{
	{
		ID:          "infrastructure",
		Name:        "Infrastructure Failures",
		Description: "Compute, network and storage failures that affect the underlying platform.",
		Subcategories: []Subcategory{
			{
				ID:          "compute",
				Name:        "Compute",
				Description: "CPU and node-level failures.",
				ScenarioIDs: []string{"high-cpu", "node-shutdown"},
			},
			{
				ID:          "storage",
				Name:        "Storage",
				Description: "Disk and volume exhaustion failures.",
				ScenarioIDs: []string{"disk-full"},
			},
			{
				ID:          "network",
				Name:        "Network",
				Description: "Packet loss and network-level disruptions.",
				ScenarioIDs: []string{"network-packet-loss"},
			},
		},
	},
	{
		ID:          "application",
		Name:        "Application Failures",
		Description: "In-process failures including memory, concurrency and configuration issues.",
		Subcategories: []Subcategory{
			{
				ID:          "memory",
				Name:        "Memory",
				Description: "Memory leaks and heap exhaustion.",
				ScenarioIDs: []string{"high-memory"},
			},
			{
				ID:          "concurrency",
				Name:        "Concurrency",
				Description: "Thread pool and goroutine exhaustion.",
				ScenarioIDs: []string{"thread-pool-exhaustion"},
			},
			{
				ID:          "errors",
				Name:        "Errors",
				Description: "Unhandled exceptions and panic storms.",
				ScenarioIDs: []string{"exception-storm"},
			},
			{
				ID:          "configuration",
				Name:        "Configuration",
				Description: "Config reload and runtime configuration failures.",
				ScenarioIDs: []string{"config-reload-failure"},
			},
		},
	},
	{
		ID:          "dependency",
		Name:        "Dependency Failures",
		Description: "Failures in external services, databases, DNS and messaging systems.",
		Subcategories: []Subcategory{
			{
				ID:          "external_api",
				Name:        "External API",
				Description: "Downstream service outages returning errors.",
				ScenarioIDs: []string{"service-down"},
			},
			{
				ID:          "database",
				Name:        "Database",
				Description: "Connection pool exhaustion and database unavailability.",
				ScenarioIDs: []string{"db-connection-pool"},
			},
			{
				ID:          "network",
				Name:        "Network / DNS",
				Description: "DNS resolution failures blocking all outbound calls.",
				ScenarioIDs: []string{"dns-failure"},
			},
			{
				ID:          "messaging",
				Name:        "Messaging",
				Description: "Message queue backpressure and capacity failures.",
				ScenarioIDs: []string{"message-queue-full"},
			},
		},
	},
	{
		ID:          "performance",
		Name:        "Performance Failures",
		Description: "Latency, throughput and slow query issues that degrade user experience.",
		Subcategories: []Subcategory{
			{
				ID:          "latency",
				Name:        "Latency",
				Description: "Artificial delays injected into request handling.",
				ScenarioIDs: []string{"high-latency"},
			},
			{
				ID:          "throughput",
				Name:        "Throughput",
				Description: "Rate limit breaches and traffic floods.",
				ScenarioIDs: []string{"rate-limit-breach"},
			},
			{
				ID:          "database",
				Name:        "Database Performance",
				Description: "Slow queries causing row locks and transaction timeouts.",
				ScenarioIDs: []string{"slow-query"},
			},
		},
	},
}

func GetAllCategories() []Category {
	return Categories
}

func GetCategoryByID(id string) (Category, bool) {
	for _, category := range Categories {
		if category.ID == id {
			return category, true
		}
	}
	return Category{}, false
}

func GetSubcategoryByID(categoryID, subcategoryID string) (Subcategory, bool) {
	category, exists := GetCategoryByID(categoryID)
	if !exists {
		return Subcategory{}, false
	}
	for _, sub := range category.Subcategories {
		if sub.ID == subcategoryID {
			return sub, true
		}
	}
	return Subcategory{}, false
}
