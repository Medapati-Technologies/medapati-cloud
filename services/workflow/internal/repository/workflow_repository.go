// Package repository is the Workflow Service's data access layer.
// It talks to PostgreSQL directly via database/sql and the pgx
// stdlib driver (registered in internal/database), and returns
// domain types from internal/model -- callers never see a *sql.Row.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/model"
)

// ErrNotFound is returned by GetByID (and surfaced by Update/Delete)
// when no workflow matches the given ID. The Service layer maps this
// to a 404 at the API boundary.
var ErrNotFound = errors.New("workflow not found")

type postgresWorkflowRepository struct {
	db *sql.DB
}

// NewPostgresWorkflowRepository constructs a WorkflowRepository backed
// by the given connection pool.
func NewPostgresWorkflowRepository(db *sql.DB) WorkflowRepository {
	return &postgresWorkflowRepository{db: db}
}

// Create inserts the workflow row and its steps in one transaction --
// a workflow should never exist without the steps it was created
// with, so a partial write must not be possible.
func (r *postgresWorkflowRepository) Create(ctx context.Context, w *model.Workflow) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("repository: begin tx: %w", err)
	}
	defer tx.Rollback() // no-op once committed

	const insertWorkflow = `
		INSERT INTO workflows
        (id, event_id, event_type, trace_id, incident_id, correlation_id, name, status, trigger_source, impact_snapshot)
VALUES ($1, NULLIF($2, ''), NULLIF($3, ''), NULLIF($4, ''), $5, $6, $7, $8, $9, $10)
		RETURNING created_at, updated_at`

	err = tx.QueryRowContext(ctx, insertWorkflow,
		w.ID,
		w.EventID,
		w.EventType,
		w.TraceID,
		w.IncidentID,
		w.CorrelationID,
		w.Name,
		w.Status,
		w.TriggerSource,
		w.ImpactSnapshot,
	).Scan(&w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		return fmt.Errorf("repository: insert workflow: %w", err)
	}

	if err := r.insertSteps(ctx, tx, w.ID, w.Steps); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("repository: commit: %w", err)
	}
	return nil
}

// insertSteps writes each step and reads its generated ID back. It
// takes a *sql.Tx so it can participate in the caller's transaction
// (used by both Create and ReplaceSteps).
func (r *postgresWorkflowRepository) GetByID(
	ctx context.Context,
	id string,
) (*model.Workflow, error) {
	const selectWorkflow = `
		SELECT
			id,
			COALESCE(event_id, ''),
			COALESCE(event_type, ''),
			COALESCE(trace_id, ''),
			incident_id,
			correlation_id,
			name,
			status,
			trigger_source,
			impact_snapshot,
			created_at,
			started_at,
			completed_at,
			updated_at
		FROM workflows
		WHERE id = $1`

	var w model.Workflow

	err := r.db.QueryRowContext(ctx, selectWorkflow, id).Scan(
		&w.ID,
		&w.EventID,
		&w.EventType,
		&w.TraceID,
		&w.IncidentID,
		&w.CorrelationID,
		&w.Name,
		&w.Status,
		&w.TriggerSource,
		&w.ImpactSnapshot,
		&w.CreatedAt,
		&w.StartedAt,
		&w.CompletedAt,
		&w.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("repository: get workflow: %w", err)
	}

	steps, err := r.getSteps(ctx, id)
	if err != nil {
		return nil, err
	}

	w.Steps = steps

	return &w, nil
}

func (r *postgresWorkflowRepository) GetByEventID(ctx context.Context, eventID string) (*model.Workflow, error) {
	var id string
	err := r.db.QueryRowContext(ctx, `SELECT id FROM workflows WHERE event_id = $1`, eventID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: get workflow by event ID: %w", err)
	}
	return r.GetByID(ctx, id)
}

// ReplaceSteps deletes all existing steps for a workflow and inserts
// the new set, atomically. Only called on the edit path, which the
// Service layer restricts to pending workflows.
func (r *postgresWorkflowRepository) ReplaceSteps(ctx context.Context, workflowID string, steps []model.WorkflowStep) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("repository: begin tx: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM workflow_steps WHERE workflow_id = $1`, workflowID); err != nil {
		return fmt.Errorf("repository: delete steps: %w", err)
	}
	if err := r.insertSteps(ctx, tx, workflowID, steps); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("repository: commit: %w", err)
	}
	return nil
}

// Delete removes a workflow. workflow_steps and workflow_events cascade
// via ON DELETE CASCADE (see Phase 3 schema).

func (r *postgresWorkflowRepository) Update(ctx context.Context, workflow *model.Workflow) error {
	const updateWorkflow = `
        UPDATE workflows
        SET name = $2,
            status = $3,
            trigger_source = $4,
            impact_snapshot = $5,
            started_at = $6,
            completed_at = $7,
            updated_at = NOW()
        WHERE id = $1`

	_, err := r.db.ExecContext(
		ctx,
		updateWorkflow,
		workflow.ID,
		workflow.Name,
		workflow.Status,
		workflow.TriggerSource,
		workflow.ImpactSnapshot,
		workflow.StartedAt,
		workflow.CompletedAt,
	)
	if err != nil {
		return fmt.Errorf("repository: update workflow: %w", err)
	}

	return nil
}
func (r *postgresWorkflowRepository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM workflows WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("repository: delete workflow: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("repository: rows affected: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

// List returns a page of workflow summaries (steps are intentionally
// not loaded here -- callers wanting step detail should use GetByID)
// plus the total matching count via a window function, so pagination
// metadata reflects the whole result set, not just the current page.
func (r *postgresWorkflowRepository) List(ctx context.Context, filter ListFilter) ([]*model.Workflow, int, error) {
	query := `
		SELECT id, incident_id, correlation_id, name, status, trigger_source,
		       impact_snapshot, created_at, started_at, completed_at, updated_at,
		       COUNT(*) OVER() AS total_count
		FROM workflows
		WHERE 1 = 1`

	args := []interface{}{}
	argN := 1

	if filter.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", argN)
		args = append(args, filter.Status)
		argN++
	}
	if filter.IncidentID != nil {
		query += fmt.Sprintf(" AND incident_id = $%d", argN)
		args = append(args, *filter.IncidentID)
		argN++
	}

	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argN, argN+1)
	args = append(args, filter.PageSize, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("repository: list workflows: %w", err)
	}
	defer rows.Close()

	var workflows []*model.Workflow
	totalCount := 0
	for rows.Next() {
		w := &model.Workflow{}
		if err := rows.Scan(
			&w.ID, &w.IncidentID, &w.CorrelationID, &w.Name, &w.Status, &w.TriggerSource,
			&w.ImpactSnapshot, &w.CreatedAt, &w.StartedAt, &w.CompletedAt, &w.UpdatedAt,
			&totalCount,
		); err != nil {
			return nil, 0, fmt.Errorf("repository: scan workflow: %w", err)
		}
		workflows = append(workflows, w)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("repository: iterate workflows: %w", err)
	}
	return workflows, totalCount, nil
}

// AppendEvent writes one row to the audit trail. Failures here are
// treated as real errors by the Service layer (not swallowed) --
// per the platform's "Observable By Default" principle, a workflow
// whose history can't be recorded is a problem worth surfacing.
func (r *postgresWorkflowRepository) AppendEvent(ctx context.Context, e *model.WorkflowEvent) error {
	const insertEvent = `
		INSERT INTO workflow_events (id, workflow_id, event_type, payload)
		VALUES ($1, $2, $3, $4)
		RETURNING occurred_at`

	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	if e.Payload == nil {
		e.Payload = []byte(`{}`)
	}
	err := r.db.QueryRowContext(ctx, insertEvent, e.ID, e.WorkflowID, e.EventType, e.Payload).Scan(&e.OccurredAt)
	if err != nil {
		return fmt.Errorf("repository: append event: %w", err)
	}
	return nil
}

// CreateBlueprint stores a workflow blueprint.
func (r *postgresWorkflowRepository) CreateBlueprint(ctx context.Context, blueprint *model.WorkflowBlueprint) error {
	const insertBlueprint = `
		INSERT INTO workflow_blueprints
			(blueprint_id, analysis_id, recovery_strategy, validation_criteria)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at, updated_at`

	if blueprint.BlueprintID == uuid.Nil {
		blueprint.BlueprintID = uuid.New()
	}

	if blueprint.ValidationCriteria == nil {
		blueprint.ValidationCriteria = []byte(`{}`)
	}

	err := r.db.QueryRowContext(
		ctx,
		insertBlueprint,
		blueprint.BlueprintID,
		blueprint.AnalysisID,
		blueprint.RecoveryStrategy,
		blueprint.ValidationCriteria,
	).Scan(
		&blueprint.CreatedAt,
		&blueprint.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("repository: create blueprint: %w", err)
	}

	return nil
}

// GetBlueprintByID retrieves a workflow blueprint by its ID.
func (r *postgresWorkflowRepository) GetBlueprintByID(ctx context.Context, blueprintID uuid.UUID) (*model.WorkflowBlueprint, error) {
	const selectBlueprint = `
		SELECT blueprint_id, analysis_id, recovery_strategy,
		       validation_criteria, created_at, updated_at
		FROM workflow_blueprints
		WHERE blueprint_id = $1`

	blueprint := &model.WorkflowBlueprint{}

	err := r.db.QueryRowContext(ctx, selectBlueprint, blueprintID).Scan(
		&blueprint.BlueprintID,
		&blueprint.AnalysisID,
		&blueprint.RecoveryStrategy,
		&blueprint.ValidationCriteria,
		&blueprint.CreatedAt,
		&blueprint.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("repository: get blueprint: %w", err)
	}

	return blueprint, nil
}

// ListBlueprints returns all workflow blueprints.
func (r *postgresWorkflowRepository) ListBlueprints(ctx context.Context) ([]*model.WorkflowBlueprint, error) {
	const selectBlueprints = `
		SELECT blueprint_id, analysis_id, recovery_strategy,
		       validation_criteria, created_at, updated_at
		FROM workflow_blueprints
		ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, selectBlueprints)
	if err != nil {
		return nil, fmt.Errorf("repository: list blueprints: %w", err)
	}
	defer rows.Close()

	var blueprints []*model.WorkflowBlueprint

	for rows.Next() {
		b := &model.WorkflowBlueprint{}

		if err := rows.Scan(
			&b.BlueprintID,
			&b.AnalysisID,
			&b.RecoveryStrategy,
			&b.ValidationCriteria,
			&b.CreatedAt,
			&b.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("repository: scan blueprint: %w", err)
		}

		blueprints = append(blueprints, b)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate blueprints: %w", err)
	}

	return blueprints, nil
}

func (r *postgresWorkflowRepository) getSteps(ctx context.Context, workflowID string) ([]model.WorkflowStep, error) {
	const selectSteps = `
        SELECT
            id,
            workflow_id,
            step_order,
            action_type,
            COALESCE(description, ''),
            COALESCE(target, '{}'::jsonb),
            COALESCE(reason, ''),
            COALESCE(expected_result, ''),
            status,
            input,
            output,
            started_at,
            completed_at
        FROM workflow_steps
        WHERE workflow_id = $1
        ORDER BY step_order ASC`

	rows, err := r.db.QueryContext(ctx, selectSteps, workflowID)
	if err != nil {
		return nil, fmt.Errorf("repository: get steps: %w", err)
	}
	defer rows.Close()

	var steps []model.WorkflowStep

	for rows.Next() {
		var s model.WorkflowStep

		if err := rows.Scan(
			&s.ID,
			&s.WorkflowID,
			&s.StepOrder,
			&s.ActionType,
			&s.Description,
			&s.Target,
			&s.Reason,
			&s.ExpectedResult,
			&s.Status,
			&s.Input,
			&s.Output,
			&s.StartedAt,
			&s.CompletedAt,
		); err != nil {
			return nil, fmt.Errorf("repository: scan step: %w", err)
		}

		steps = append(steps, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate steps: %w", err)
	}

	return steps, nil
}
func (r *postgresWorkflowRepository) UpdateStep(ctx context.Context, step *model.WorkflowStep) error {
	const updateStep = `
		UPDATE workflow_steps
		SET status = $2,
		    started_at = $3,
		    completed_at = $4,
		    output = $5
		WHERE id = $1`

	_, err := r.db.ExecContext(
		ctx,
		updateStep,
		step.ID,
		step.Status,
		step.StartedAt,
		step.CompletedAt,
		step.Output,
	)
	if err != nil {
		return fmt.Errorf("repository: update step: %w", err)
	}

	return nil
}
func (r *postgresWorkflowRepository) SaveResolutionReport(
	ctx context.Context,
	workflowID string,
	report *model.ResolutionReport,
) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("repository: begin resolution report transaction: %w", err)
	}
	defer tx.Rollback()

	var reportID string

	const reportQuery = `
		INSERT INTO resolution_reports (
			workflow_id,
			event_id,
			event_type,
			trace_id,
			incident_id,
			correlation_id,
			workflow_name,
			status,
			trigger_source,
			severity,
            blast_radius,
            impact_summary,
			recommended_response,
			expected_outcome,
			summary,
			started_at,
			completed_at
		)
		SELECT
			$1,
			$2,
			$3,
			$4,
			$5,
			$6,
			$7,
			$8,
			$9,
			$10,
			$11,
			$12,
			$13,
			$14,
			$15,
			$16,
			$17
		RETURNING id`

	var severity string
	var blastRadius int
	var impactSummary string

	if details, ok := report.ImpactDetails.(map[string]interface{}); ok {
		if value, ok := details["severity"].(string); ok {
			severity = value
		}
		if value, ok := details["blastRadius"].(float64); ok {
			blastRadius = int(value)
		}
		if value, ok := details["impactSummary"].(string); ok {
			impactSummary = value
		}
	}
	err = tx.QueryRowContext(
		ctx,
		reportQuery,
		workflowID,
		report.EventID,
		report.EventType,
		report.TraceID,
		report.IncidentID,
		report.CorrelationID,
		report.WorkflowName,
		report.Status,
		report.TriggerSource,
		severity,
		blastRadius,
		impactSummary,
		report.RecommendedResponse,
		report.ExpectedOutcome,
		report.Summary,
		report.StartedAt,
		report.CompletedAt,
	).Scan(&reportID)

	if err != nil {
		return fmt.Errorf("repository: create resolution report: %w", err)
	}

	const stepQuery = `
		INSERT INTO resolution_report_steps (
			report_id,
			step_order,
			action,
			description,
			target,
			reason,
			expected_result,
			status
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	for _, step := range report.PlanOfAction {
		target := ""

		if value, ok := step.Target.(string); ok {
			target = value
		}

		_, err := tx.ExecContext(
			ctx,
			stepQuery,
			reportID,
			step.StepOrder,
			step.Action,
			step.Description,
			target,
			step.Reason,
			step.ExpectedResult,
			step.Status,
		)
		if err != nil {
			return fmt.Errorf("repository: create resolution report step: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("repository: commit resolution report: %w", err)
	}

	return nil
}

func (r *postgresWorkflowRepository) GetResolutionReport(ctx context.Context, workflowID string) (*model.ResolutionReport, error) {
	const reportQuery = `
		SELECT event_id, event_type, COALESCE(trace_id, ''), incident_id,
		       correlation_id, workflow_name, status, trigger_source,
		       COALESCE(severity, ''), COALESCE(blast_radius, 0),
		       COALESCE(impact_summary, ''), COALESCE(recommended_response, ''),
		       COALESCE(expected_outcome, ''), COALESCE(summary, ''),
		       started_at, completed_at
		FROM resolution_reports
		WHERE workflow_id = $1`

	report := &model.ResolutionReport{}
	var severity, impactSummary string
	var blastRadius int
	err := r.db.QueryRowContext(ctx, reportQuery, workflowID).Scan(
		&report.EventID,
		&report.EventType,
		&report.TraceID,
		&report.IncidentID,
		&report.CorrelationID,
		&report.WorkflowName,
		&report.Status,
		&report.TriggerSource,
		&severity,
		&blastRadius,
		&impactSummary,
		&report.RecommendedResponse,
		&report.ExpectedOutcome,
		&report.Summary,
		&report.StartedAt,
		&report.CompletedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: get resolution report: %w", err)
	}
	report.ImpactDetails = map[string]interface{}{
		"severity":      severity,
		"blastRadius":   blastRadius,
		"impactSummary": impactSummary,
	}

	const stepsQuery = `
		SELECT step_order, action, COALESCE(description, ''), COALESCE(target, ''),
		       COALESCE(reason, ''), COALESCE(expected_result, ''), status
		FROM resolution_report_steps
		WHERE report_id = (SELECT id FROM resolution_reports WHERE workflow_id = $1)
		ORDER BY step_order`
	rows, err := r.db.QueryContext(ctx, stepsQuery, workflowID)
	if err != nil {
		return nil, fmt.Errorf("repository: get resolution report steps: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var step model.POAStep
		var target string
		if err := rows.Scan(&step.StepOrder, &step.Action, &step.Description, &target, &step.Reason, &step.ExpectedResult, &step.Status); err != nil {
			return nil, fmt.Errorf("repository: scan resolution report step: %w", err)
		}
		step.Target = target
		report.PlanOfAction = append(report.PlanOfAction, step)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate resolution report steps: %w", err)
	}
	return report, nil
}

func (r *postgresWorkflowRepository) insertSteps(
	ctx context.Context,
	tx *sql.Tx,
	workflowID string,
	steps []model.WorkflowStep,
) error {
	const query = `
		INSERT INTO workflow_steps (
			id,
			workflow_id,
			step_order,
			action_type,
			description,
			target,
			reason,
			expected_result,
			status,
			input,
			output
                )
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`

	for _, step := range steps {
		if len(step.Input) == 0 {
			step.Input = []byte(`{}`)
		}
		if len(step.Output) == 0 {
			step.Output = []byte(`{}`)
		}
		_, err := tx.ExecContext(
			ctx,
			query,
			step.ID,
			workflowID,
			step.StepOrder,
			step.ActionType,
			step.Description,
			step.Target,
			step.Reason,
			step.ExpectedResult,
			step.Status,
			step.Input,
			step.Output,
		)
		if err != nil {
			return fmt.Errorf("repository: create workflow step: %w", err)
		}
	}

	return nil
}
