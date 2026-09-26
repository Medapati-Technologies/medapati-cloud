//go:build integration

// Package integration_test exercises the full Workflow Service stack
// -- real HTTP server, real PostgreSQL, real NATS -- rather than
// mocks. It requires a running Postgres and NATS instance (e.g. via
// `docker compose up postgres nats` from the repo root) and is
// gated behind the "integration" build tag so a plain `go test ./...`
// never requires that infrastructure to be present:
//
//	go test -tags=integration ./tests/integration/...
//
// Configure DB_URL / NATS_URL to point at the test instance;
// defaults assume the standard Docker Compose service names/ports.
package integration_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"

	sharednats "github.com/medapati-cloud/medapati-cloud/pkg/nats"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/consumer"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/controller"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/database"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/dto/response"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/producer"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/repository"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/router"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/service"
)

type testEnv struct {
	server *httptest.Server
	db     *sql.DB
	nats   *nats.Conn
}

// setupTestEnv builds the entire real stack -- DB, NATS, consumer,
// HTTP server -- exactly the way cmd/main.go does, so these tests
// catch wiring bugs main.go itself could introduce, not just
// per-layer bugs the unit tests already cover.
func setupTestEnv(t *testing.T) *testEnv {
	t.Helper()

	dbURL := getEnvOrDefault("DB_URL", "postgres://medapati:secret@localhost:5432/medapati_cloud_test?sslmode=disable")
	natsURL := getEnvOrDefault("NATS_URL", "nats://localhost:4222")

	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		t.Skipf("skipping integration test: cannot open database handle: %v", err)
	}
	pingCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		t.Skipf("skipping integration test: database not reachable at %s: %v", dbURL, err)
	}

	migCtx, migCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer migCancel()
	if err := database.RunMigrations(migCtx, db, "../../../../migrations/workflow_service"); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	natsClient, err := sharednats.Connect(natsURL)
	if err != nil {
		t.Skipf("skipping integration test: nats not reachable at %s: %v", natsURL, err)
	}
	natsConn, err := nats.Connect(natsURL)
	if err != nil {
		_ = natsClient.Close()
		t.Skipf("skipping integration test: raw NATS test connection failed: %v", err)
	}

	repo := repository.NewPostgresWorkflowRepository(db)
	eventProducer := producer.NewNATSProducer(natsClient, "workflow-service-test")
	workflowService := service.NewWorkflowService(repo, eventProducer)

	impactConsumer := consumer.NewImpactConsumer(natsClient, workflowService)
	if err := impactConsumer.Start(); err != nil {
		t.Fatalf("failed to start event consumer: %v", err)
	}

	workflowController := controller.NewWorkflowController(workflowService)
	healthController := controller.NewHealthController(db, "workflow-service-test")
	handler := router.NewRouter(workflowController, healthController)

	server := httptest.NewServer(handler)

	t.Cleanup(func() {
		_ = impactConsumer.Stop()
		server.Close()
		natsConn.Close()
		_ = natsClient.Close()
		db.Close()
	})

	return &testEnv{server: server, db: db, nats: natsConn}
}

func getEnvOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// createWorkflow is a shared helper: POSTs a minimal valid workflow
// and returns the decoded response, failing the test on any error so
// individual test bodies can stay focused on what they're actually
// verifying.
func createWorkflow(t *testing.T, env *testEnv, incidentID string) response.WorkflowResponse {
	t.Helper()

	body := map[string]interface{}{
		"incidentId": incidentID,
		"name":       "Integration test workflow",
		"steps": []map[string]interface{}{
			{
				"stepOrder":   1,
				"actionType":  "trigger_recovery",
				"description": "Restart the integration test service.",
				"target":      "integration-test-service",
				"input":       map[string]string{"action": "restart_service", "target": "integration-test-service"},
			},
		},
	}
	raw, _ := json.Marshal(body)

	resp, err := http.Post(env.server.URL+"/api/v1/workflows", "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("POST /workflows failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 creating workflow, got %d", resp.StatusCode)
	}

	var wf response.WorkflowResponse
	if err := json.NewDecoder(resp.Body).Decode(&wf); err != nil {
		t.Fatalf("failed to decode create response: %v", err)
	}
	return wf
}

func TestHealthEndpoint(t *testing.T) {
	env := setupTestEnv(t)

	resp, err := http.Get(env.server.URL + "/health")
	if err != nil {
		t.Fatalf("GET /health failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 with real DB+NATS reachable, got %d", resp.StatusCode)
	}
}

func TestWorkflowLifecycle_CreateGetExecute(t *testing.T) {
	env := setupTestEnv(t)
	incidentID := "inc-" + uuid.New().String()

	created := createWorkflow(t, env, incidentID)
	if created.Status != "pending" {
		t.Errorf("newly created status = %s, want pending", created.Status)
	}

	getResp, err := http.Get(env.server.URL + "/api/v1/workflows/" + created.ID)
	if err != nil {
		t.Fatalf("GET /workflows/{id} failed: %v", err)
	}
	defer getResp.Body.Close()
	if getResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 fetching workflow, got %d", getResp.StatusCode)
	}

	execResp, err := http.Post(env.server.URL+"/api/v1/workflows/"+created.ID+"/execute", "application/json", nil)
	if err != nil {
		t.Fatalf("POST /execute failed: %v", err)
	}
	defer execResp.Body.Close()
	if execResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 executing workflow, got %d", execResp.StatusCode)
	}

	var executed response.WorkflowResponse
	if err := json.NewDecoder(execResp.Body).Decode(&executed); err != nil {
		t.Fatalf("failed to decode execute response: %v", err)
	}

	// Per the Sprint 03 scaffold behavior documented on
	// WorkflowService.ExecuteWorkflow, execution synchronously
	// completes -- this is the real, end-to-end confirmation of that
	// contract, not just the unit test's mocked version of it.
	if executed.Status != "completed" {
		t.Errorf("status after execute = %s, want completed", executed.Status)
	}
	if executed.StartedAt == nil || executed.CompletedAt == nil {
		t.Error("expected both startedAt and completedAt to be set")
	}
	if len(executed.Steps) == 0 {
		t.Fatal("expected workflow to contain at least one step")
	}

	step := executed.Steps[0]

	if step.Status != "completed" {
		t.Errorf("step status = %s, want completed", step.Status)
	}

	if step.StartedAt == nil || step.CompletedAt == nil {
		t.Error("expected step startedAt and completedAt to be set")
	}

	// Verify directly against the database too -- catches a bug where
	// the API response looks right but the repository never actually
	// persisted the change.
	var dbStatus string
	if err := env.db.QueryRow(`SELECT status FROM workflows WHERE id = $1`, created.ID).Scan(&dbStatus); err != nil {
		t.Fatalf("failed to query workflow status directly: %v", err)
	}
	if dbStatus != "completed" {
		t.Errorf("database status = %s, want completed", dbStatus)
	}
	var stepStatus string

	err = env.db.QueryRow(`
	SELECT status
	FROM workflow_steps
	WHERE workflow_id = $1
	ORDER BY step_order
	LIMIT 1
`, created.ID).Scan(&stepStatus)

	if err != nil {
		t.Fatalf("failed to query workflow step status: %v", err)
	}

	if stepStatus != "completed" {
		t.Errorf("database step status = %s, want completed", stepStatus)
	}
}

func TestPauseFromPending_ReturnsInvalidStateTransition(t *testing.T) {
	env := setupTestEnv(t)
	created := createWorkflow(t, env, "inc-"+uuid.New().String()) // still "pending"

	resp, err := http.Post(env.server.URL+"/api/v1/workflows/"+created.ID+"/pause", "application/json", nil)
	if err != nil {
		t.Fatalf("POST /pause failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 pausing a pending workflow, got %d", resp.StatusCode)
	}

	var errBody response.ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}
	if errBody.Error.Code != "INVALID_STATE_TRANSITION" {
		t.Errorf("error code = %s, want INVALID_STATE_TRANSITION", errBody.Error.Code)
	}
}

func TestCancelThenDelete(t *testing.T) {
	env := setupTestEnv(t)
	created := createWorkflow(t, env, "inc-"+uuid.New().String())

	cancelBody, _ := json.Marshal(map[string]string{"reason": "integration test cancel"})
	cancelResp, err := http.Post(env.server.URL+"/api/v1/workflows/"+created.ID+"/cancel", "application/json", bytes.NewReader(cancelBody))
	if err != nil {
		t.Fatalf("POST /cancel failed: %v", err)
	}
	defer cancelResp.Body.Close()
	if cancelResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 cancelling workflow, got %d", cancelResp.StatusCode)
	}

	var cancelled response.WorkflowResponse
	if err := json.NewDecoder(cancelResp.Body).Decode(&cancelled); err != nil {
		t.Fatalf("failed to decode cancel response: %v", err)
	}
	if cancelled.Status != "cancelled" {
		t.Errorf("status after cancel = %s, want cancelled", cancelled.Status)
	}

	req, err := http.NewRequest(http.MethodDelete, env.server.URL+"/api/v1/workflows/"+created.ID, nil)
	if err != nil {
		t.Fatalf("failed to build DELETE request: %v", err)
	}
	delResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("DELETE /workflows/{id} failed: %v", err)
	}
	defer delResp.Body.Close()
	if delResp.StatusCode != http.StatusNoContent {
		t.Errorf("expected 204 deleting a cancelled (deletable) workflow, got %d", delResp.StatusCode)
	}

	getResp, err := http.Get(env.server.URL + "/api/v1/workflows/" + created.ID)
	if err != nil {
		t.Fatalf("GET after delete failed: %v", err)
	}
	defer getResp.Body.Close()
	if getResp.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404 fetching a deleted workflow, got %d", getResp.StatusCode)
	}
}

func TestListWorkflows_FiltersAndPaginates(t *testing.T) {
	env := setupTestEnv(t)
	incidentID := "inc-" + uuid.New().String()

	for i := 0; i < 3; i++ {
		createWorkflow(t, env, incidentID)
	}

	url := fmt.Sprintf("%s/api/v1/workflows?incidentId=%s&page=1&pageSize=2", env.server.URL, incidentID)
	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET /workflows (list) failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 listing workflows, got %d", resp.StatusCode)
	}

	var list response.WorkflowListResponse
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		t.Fatalf("failed to decode list response: %v", err)
	}

	if list.Pagination.TotalItems != 3 {
		t.Errorf("totalItems = %d, want 3 (across all pages)", list.Pagination.TotalItems)
	}
	if len(list.Data) != 2 {
		t.Errorf("page length = %d, want 2 (pageSize=2)", len(list.Data))
	}
}

func TestImpactAssessed_PersistsBeforeRecoveryRequest(t *testing.T) {
	env := setupTestEnv(t)

	incidentID := "inc-" + uuid.New().String()
	correlationID := "corr-" + uuid.New().String()
	traceID := "trace-" + uuid.New().String()
	eventID := "evt-" + uuid.New().String()

	output, err := env.nats.SubscribeSync(producer.WorkflowSelectedSubject)
	if err != nil {
		t.Fatal(err)
	}
	if err := env.nats.Flush(); err != nil {
		t.Fatal(err)
	}

	envelope := map[string]interface{}{
		"eventId":       eventID,
		"eventType":     "ImpactCalculated",
		"timestamp":     time.Now().UTC().Format(time.RFC3339),
		"source":        "impact-service-test",
		"traceId":       traceID,
		"correlationId": correlationID,
		"payload": map[string]interface{}{
			"incidentId":       incidentID,
			"severity":         "high",
			"blastRadius":      2,
			"affectedServices": []string{"notification_service", "configuration_service"},
			"impactSummary":    "Notification and configuration services are affected",
		},
	}
	data, err := json.Marshal(envelope)
	if err != nil {
		t.Fatalf("failed to marshal test envelope: %v", err)
	}

	if err := env.nats.Publish(consumer.ImpactAssessedSubject, data); err != nil {
		t.Fatalf("failed to publish ImpactCalculated: %v", err)
	}
	if err := env.nats.Flush(); err != nil {
		t.Fatalf("nats flush failed: %v", err)
	}

	message, err := output.NextMsg(5 * time.Second)
	if err != nil {
		t.Fatalf("Recovery request was not published: %v", err)
	}

	var recoveryEvent struct {
		EventType string `json:"eventType"`
		TraceID   string `json:"traceId"`
		Payload   struct {
			WorkflowID string `json:"workflowId"`
			IncidentID string `json:"incidentId"`
			Action     string `json:"action"`
			Target     string `json:"target"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(message.Data, &recoveryEvent); err != nil {
		t.Fatal(err)
	}
	if recoveryEvent.EventType != "WorkflowStarted" || recoveryEvent.TraceID != traceID ||
		recoveryEvent.Payload.IncidentID != incidentID || recoveryEvent.Payload.Action != "restart_service" ||
		recoveryEvent.Payload.Target != "notification_service" {
		t.Fatalf("unexpected recovery event: %+v", recoveryEvent)
	}

	var correlationFromDB, statusFromDB string
	err = env.db.QueryRow(`SELECT correlation_id, status FROM workflows WHERE id = $1`, recoveryEvent.Payload.WorkflowID).
		Scan(&correlationFromDB, &statusFromDB)
	if err != nil {
		t.Fatalf("failed to query created workflow: %v", err)
	}
	if correlationFromDB != correlationID {
		t.Errorf("workflow correlationId = %s, want %s (must be inherited from the event, not regenerated)", correlationFromDB, correlationID)
	}
	if statusFromDB != "completed" {
		t.Errorf("workflow status = %s, want completed before recovery publication", statusFromDB)
	}

	for table, query := range map[string]string{
		"workflow_steps":          `SELECT COUNT(*) FROM workflow_steps WHERE workflow_id = $1`,
		"workflow_events":         `SELECT COUNT(*) FROM workflow_events WHERE workflow_id = $1`,
		"resolution_reports":      `SELECT COUNT(*) FROM resolution_reports WHERE workflow_id = $1`,
		"resolution_report_steps": `SELECT COUNT(*) FROM resolution_report_steps WHERE report_id = (SELECT id FROM resolution_reports WHERE workflow_id = $1)`,
	} {
		var count int
		if err := env.db.QueryRow(query, recoveryEvent.Payload.WorkflowID).Scan(&count); err != nil || count == 0 {
			t.Fatalf("%s was not persisted before publication: count=%d err=%v", table, count, err)
		}
	}
	var blueprintCount int
	if err := env.db.QueryRow(`SELECT COUNT(*) FROM workflow_blueprints WHERE validation_criteria->>'workflowId' = $1`, recoveryEvent.Payload.WorkflowID).Scan(&blueprintCount); err != nil || blueprintCount != 1 {
		t.Fatalf("workflow blueprint was not persisted: count=%d err=%v", blueprintCount, err)
	}

	if err := env.nats.Publish(consumer.ImpactAssessedSubject, data); err != nil {
		t.Fatal(err)
	}
	time.Sleep(250 * time.Millisecond)
	var workflowCount int
	if err := env.db.QueryRow(`SELECT COUNT(*) FROM workflows WHERE event_id = $1`, eventID).Scan(&workflowCount); err != nil || workflowCount != 1 {
		t.Fatalf("duplicate event was not idempotent: count=%d err=%v", workflowCount, err)
	}
}
