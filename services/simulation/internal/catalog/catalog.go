package catalog

type Scenario struct {
	ID             string                 `json:"id"`
	Name           string                 `json:"name"`
	Category       string                 `json:"category"`
	Subcategory    string                 `json:"subcategory"`
	Description    string                 `json:"description"`
	Severity       string                 `json:"severity"`
	DefaultParams  map[string]interface{} `json:"defaultParams"`
	AllowedParams  []string               `json:"allowedParams"`
	ExpectedImpact string                 `json:"expectedImpact"`
	Tags           []string               `json:"tags"`
}

var Scenarios = map[string]Scenario{

	// ── Infrastructure ────────────────────────────────────────────────
	"high-cpu": {
		ID:          "high-cpu",
		Name:        "High CPU",
		Category:    "infrastructure",
		Subcategory: "compute",
		Description: "Simulates a CPU utilization spike across one or more cores.",
		Severity:    "high",
		DefaultParams: map[string]interface{}{
			"targetPercent": 90,
			"durationMs":    30000,
		},
		AllowedParams:  []string{"targetPercent", "durationMs"},
		ExpectedImpact: "Degraded response times, potential request timeouts.",
		Tags:           []string{"cpu", "compute", "performance"},
	},

	"disk-full": {
		ID:          "disk-full",
		Name:        "Disk Full",
		Category:    "infrastructure",
		Subcategory: "storage",
		Description: "Simulates disk space exhaustion on the primary volume.",
		Severity:    "critical",
		DefaultParams: map[string]interface{}{
			"targetPercent": 95,
			"durationMs":    60000,
		},
		AllowedParams:  []string{"targetPercent", "durationMs"},
		ExpectedImpact: "Write failures, log rotation failures, service crash.",
		Tags:           []string{"disk", "storage", "infrastructure"},
	},

	"network-packet-loss": {
		ID:          "network-packet-loss",
		Name:        "Network Packet Loss",
		Category:    "infrastructure",
		Subcategory: "network",
		Description: "Injects random packet loss on outbound network traffic.",
		Severity:    "medium",
		DefaultParams: map[string]interface{}{
			"lossPercent": 30,
			"durationMs":  45000,
		},
		AllowedParams:  []string{"lossPercent", "durationMs"},
		ExpectedImpact: "Intermittent connectivity failures, retries, increased latency.",
		Tags:           []string{"network", "packet-loss", "infrastructure"},
	},

	"node-shutdown": {
		ID:          "node-shutdown",
		Name:        "Node Shutdown",
		Category:    "infrastructure",
		Subcategory: "compute",
		Description: "Simulates an unexpected node or VM shutdown.",
		Severity:    "critical",
		DefaultParams: map[string]interface{}{
			"graceful":   false,
			"durationMs": 20000,
		},
		AllowedParams:  []string{"graceful", "durationMs"},
		ExpectedImpact: "Full service unavailability until failover completes.",
		Tags:           []string{"node", "shutdown", "availability"},
	},

	// ── Application ───────────────────────────────────────────────────
	"high-memory": {
		ID:          "high-memory",
		Name:        "High Memory",
		Category:    "application",
		Subcategory: "memory",
		Description: "Simulates a gradual memory leak consuming heap.",
		Severity:    "high",
		DefaultParams: map[string]interface{}{
			"targetPercent": 85,
			"durationMs":    30000,
		},
		AllowedParams:  []string{"targetPercent", "durationMs"},
		ExpectedImpact: "GC pressure, OOMKill, pod restart.",
		Tags:           []string{"memory", "oom", "application"},
	},

	"thread-pool-exhaustion": {
		ID:          "thread-pool-exhaustion",
		Name:        "Thread Pool Exhaustion",
		Category:    "application",
		Subcategory: "concurrency",
		Description: "Exhausts the application thread pool, blocking new requests.",
		Severity:    "high",
		DefaultParams: map[string]interface{}{
			"maxThreads": 0,
			"durationMs": 30000,
		},
		AllowedParams:  []string{"maxThreads", "durationMs"},
		ExpectedImpact: "Request queuing, timeouts, eventual service hang.",
		Tags:           []string{"threads", "concurrency", "application"},
	},

	"exception-storm": {
		ID:          "exception-storm",
		Name:        "Exception Storm",
		Category:    "application",
		Subcategory: "errors",
		Description: "Injects random panics and unhandled exceptions into the app.",
		Severity:    "high",
		DefaultParams: map[string]interface{}{
			"errorRate":  50,
			"durationMs": 30000,
		},
		AllowedParams:  []string{"errorRate", "durationMs"},
		ExpectedImpact: "Elevated 500 error rate, log flooding, alert noise.",
		Tags:           []string{"errors", "exceptions", "application"},
	},

	"config-reload-failure": {
		ID:          "config-reload-failure",
		Name:        "Config Reload Failure",
		Category:    "application",
		Subcategory: "configuration",
		Description: "Simulates a broken config file causing reload failures.",
		Severity:    "medium",
		DefaultParams: map[string]interface{}{
			"durationMs": 45000,
		},
		AllowedParams:  []string{"durationMs"},
		ExpectedImpact: "Service runs on stale config, feature flags broken.",
		Tags:           []string{"config", "reload", "application"},
	},

	// ── Dependency ────────────────────────────────────────────────────
	"service-down": {
		ID:          "service-down",
		Name:        "Service Down",
		Category:    "dependency",
		Subcategory: "external_api",
		Description: "Simulates a complete downstream service outage.",
		Severity:    "critical",
		DefaultParams: map[string]interface{}{
			"errorCode":  503,
			"durationMs": 30000,
		},
		AllowedParams:  []string{"errorCode", "durationMs"},
		ExpectedImpact: "All calls to the dependency fail immediately.",
		Tags:           []string{"service", "outage", "dependency"},
	},

	"db-connection-pool": {
		ID:          "db-connection-pool",
		Name:        "DB Connection Pool Exhausted",
		Category:    "dependency",
		Subcategory: "database",
		Description: "Exhausts the database connection pool, blocking all queries.",
		Severity:    "critical",
		DefaultParams: map[string]interface{}{
			"maxConnections": 0,
			"durationMs":     45000,
		},
		AllowedParams:  []string{"maxConnections", "durationMs"},
		ExpectedImpact: "All DB operations hang or timeout, cascading failures.",
		Tags:           []string{"database", "connections", "dependency"},
	},

	"dns-failure": {
		ID:          "dns-failure",
		Name:        "DNS Resolution Failure",
		Category:    "dependency",
		Subcategory: "network",
		Description: "Simulates DNS lookup failures for external hostnames.",
		Severity:    "critical",
		DefaultParams: map[string]interface{}{
			"durationMs": 30000,
		},
		AllowedParams:  []string{"durationMs"},
		ExpectedImpact: "All external HTTP calls fail with connection errors.",
		Tags:           []string{"dns", "network", "dependency"},
	},

	"message-queue-full": {
		ID:          "message-queue-full",
		Name:        "Message Queue Full",
		Category:    "dependency",
		Subcategory: "messaging",
		Description: "Simulates a full NATS/Kafka queue rejecting new messages.",
		Severity:    "high",
		DefaultParams: map[string]interface{}{
			"queueDepth": 100000,
			"durationMs": 60000,
		},
		AllowedParams:  []string{"queueDepth", "durationMs"},
		ExpectedImpact: "Message drops, producer backpressure, consumer lag.",
		Tags:           []string{"queue", "nats", "messaging", "dependency"},
	},

	// ── Performance ───────────────────────────────────────────────────
	"high-latency": {
		ID:          "high-latency",
		Name:        "High Latency",
		Category:    "performance",
		Subcategory: "latency",
		Description: "Injects artificial latency into all inbound requests.",
		Severity:    "medium",
		DefaultParams: map[string]interface{}{
			"delayMs":    3000,
			"durationMs": 60000,
		},
		AllowedParams:  []string{"delayMs", "durationMs"},
		ExpectedImpact: "SLA breaches, client-side timeouts, cascading slowness.",
		Tags:           []string{"latency", "performance", "slowness"},
	},

	"rate-limit-breach": {
		ID:          "rate-limit-breach",
		Name:        "Rate Limit Breach",
		Category:    "performance",
		Subcategory: "throughput",
		Description: "Floods the service with requests beyond its rate limit.",
		Severity:    "high",
		DefaultParams: map[string]interface{}{
			"requestsPerSec": 10000,
			"durationMs":     30000,
		},
		AllowedParams:  []string{"requestsPerSec", "durationMs"},
		ExpectedImpact: "429 errors, queue buildup, downstream pressure.",
		Tags:           []string{"rate-limit", "throughput", "performance"},
	},

	"slow-query": {
		ID:          "slow-query",
		Name:        "Slow Database Query",
		Category:    "performance",
		Subcategory: "database",
		Description: "Simulates long-running queries locking database rows.",
		Severity:    "medium",
		DefaultParams: map[string]interface{}{
			"queryDelayMs": 5000,
			"durationMs":   45000,
		},
		AllowedParams:  []string{"queryDelayMs", "durationMs"},
		ExpectedImpact: "Row locks, query pileup, transaction timeouts.",
		Tags:           []string{"database", "slow-query", "performance"},
	},
}

func GetAllScenarios() []Scenario {
	result := make([]Scenario, 0, len(Scenarios))
	for _, scenario := range Scenarios {
		result = append(result, scenario)
	}
	return result
}

func GetScenarioByID(id string) (Scenario, bool) {
	scenario, exists := Scenarios[id]
	return scenario, exists
}
