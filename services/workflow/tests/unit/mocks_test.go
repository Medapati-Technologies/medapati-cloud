package unit_test

import (
	"context"

	"github.com/google/uuid"

	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/model"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/repository"
)

// mockRepository is a minimal in-memory stand-in for
// repository.WorkflowRepository, used so Service-layer tests never
// touch a real database. It's intentionally simple -- no mocking
// framework, just a map and a few error-injection fields -- matching
// the platform's "Simple Over Clever" principle.
type mockRepository struct {
	workflows    map[string]*model.Workflow
	events       []*model.WorkflowEvent
	reportsSaved int

	createErr       error
	getErr          error
	updateErr       error
	replaceStepsErr error
	deleteErr       error
	listErr         error
}

func newMockRepository() *mockRepository {
	return &mockRepository{workflows: make(map[string]*model.Workflow)}
}

// seed inserts a workflow directly, bypassing Create, for tests that
// want to start from a specific pre-existing state (e.g. "a workflow
// that is already running").
func (m *mockRepository) seed(w *model.Workflow) {
	cp := *w
	cp.Steps = append([]model.WorkflowStep(nil), w.Steps...)
	m.workflows[w.ID] = &cp
}

func (m *mockRepository) Create(ctx context.Context, w *model.Workflow) error {
	if m.createErr != nil {
		return m.createErr
	}
	for i := range w.Steps {
		w.Steps[i].ID = uuid.New()
		w.Steps[i].WorkflowID = w.ID
	}
	m.seed(w)
	return nil
}

func (m *mockRepository) GetByID(ctx context.Context, id string) (*model.Workflow, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	w, ok := m.workflows[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *w
	cp.Steps = append([]model.WorkflowStep(nil), w.Steps...)
	return &cp, nil
}

func (m *mockRepository) GetByEventID(ctx context.Context, eventID string) (*model.Workflow, error) {
	for _, workflow := range m.workflows {
		if workflow.EventID == eventID {
			return m.GetByID(ctx, workflow.ID)
		}
	}
	return nil, repository.ErrNotFound
}

func (m *mockRepository) Update(ctx context.Context, w *model.Workflow) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	existing, ok := m.workflows[w.ID]
	if !ok {
		return repository.ErrNotFound
	}
	existing.Name = w.Name
	existing.Status = w.Status
	existing.StartedAt = w.StartedAt
	existing.CompletedAt = w.CompletedAt
	return nil
}

func (m *mockRepository) ReplaceSteps(ctx context.Context, workflowID string, steps []model.WorkflowStep) error {
	if m.replaceStepsErr != nil {
		return m.replaceStepsErr
	}
	w, ok := m.workflows[workflowID]
	if !ok {
		return repository.ErrNotFound
	}
	for i := range steps {
		steps[i].ID = uuid.New()
		steps[i].WorkflowID = workflowID
	}
	w.Steps = steps
	return nil
}

func (m *mockRepository) Delete(ctx context.Context, id string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	if _, ok := m.workflows[id]; !ok {
		return repository.ErrNotFound
	}
	delete(m.workflows, id)
	return nil
}

func (m *mockRepository) List(ctx context.Context, filter repository.ListFilter) ([]*model.Workflow, int, error) {
	if m.listErr != nil {
		return nil, 0, m.listErr
	}
	var out []*model.Workflow
	for _, w := range m.workflows {
		if filter.Status != "" && string(w.Status) != filter.Status {
			continue
		}
		if filter.IncidentID != nil && w.IncidentID != *filter.IncidentID {
			continue
		}
		out = append(out, w)
	}
	return out, len(out), nil
}

func (m *mockRepository) AppendEvent(ctx context.Context, e *model.WorkflowEvent) error {
	m.events = append(m.events, e)
	return nil
}

func (m *mockRepository) GetBlueprintByID(
	ctx context.Context,
	blueprintID uuid.UUID,
) (*model.WorkflowBlueprint, error) {
	return nil, nil
}
func (m *mockRepository) CreateBlueprint(ctx context.Context, blueprint *model.WorkflowBlueprint) error {
	return nil
}
func (m *mockRepository) ListBlueprints(
	ctx context.Context,
) ([]*model.WorkflowBlueprint, error) {
	return nil, nil
}
func (m *mockRepository) UpdateStep(
	ctx context.Context,
	step *model.WorkflowStep,
) error {
	m.reportsSaved++
	return nil
}
func (m *mockRepository) SaveResolutionReport(
	ctx context.Context,
	workflowID string,
	report *model.ResolutionReport,
) error {
	return nil
}

func (m *mockRepository) GetResolutionReport(context.Context, string) (*model.ResolutionReport, error) {
	return nil, repository.ErrNotFound
}

// mockProducer is a minimal in-memory stand-in for
// service.EventProducer -- records what would have been published so
// tests can assert on it without a real NATS connection.
type mockProducer struct {
	startedCalls   []*model.Workflow
	completedCalls []*model.Workflow
	startedErr     error
	completedErr   error
}

func (m *mockProducer) PublishWorkflowStarted(ctx context.Context, w *model.Workflow) error {
	m.startedCalls = append(m.startedCalls, w)
	return m.startedErr
}

func (m *mockProducer) PublishWorkflowCompleted(ctx context.Context, w *model.Workflow) error {
	m.completedCalls = append(m.completedCalls, w)
	return m.completedErr
}
