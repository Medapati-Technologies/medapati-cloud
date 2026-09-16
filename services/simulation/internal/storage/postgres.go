package storage

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/models"
)

const createSimulationsTableSQL = `
CREATE TABLE IF NOT EXISTS simulations (
	simulation_id    TEXT PRIMARY KEY,
	scenario_id      TEXT NOT NULL,
	scenario_name    TEXT NOT NULL,
	category         TEXT NOT NULL,
	severity         TEXT NOT NULL,
	state            TEXT NOT NULL,
	params           JSONB,
	started_at       TIMESTAMPTZ NOT NULL,
	estimated_end_at TIMESTAMPTZ NOT NULL,
	completed_at     TIMESTAMPTZ,
	scheduled_for    TIMESTAMPTZ,
	repeat_count     INT DEFAULT 0,
	repeat_interval  INT DEFAULT 0,
	current_run      INT DEFAULT 1,
	is_recurring     BOOLEAN DEFAULT FALSE,
	initiated_by     TEXT,
	request_id       TEXT,
	correlation_id   TEXT,
	profile_id       TEXT,
	plan_id          TEXT,
	trace_id         TEXT
);
`

const createProfilesTableSQL = `
CREATE TABLE IF NOT EXISTS simulation_profiles (
	profile_id       TEXT PRIMARY KEY,
	name             TEXT NOT NULL,
	description      TEXT,
	catalog_id       TEXT NOT NULL,
	param_overrides  JSONB,
	repeat_count     INT DEFAULT 0,
	repeat_interval  INT DEFAULT 0,
	tags             JSONB,
	created_by       TEXT,
	created_at       TIMESTAMPTZ NOT NULL,
	updated_at       TIMESTAMPTZ NOT NULL
);
`

const createPlansTableSQL = `
CREATE TABLE IF NOT EXISTS scenario_plans (
	plan_id          TEXT PRIMARY KEY,
	profile_id       TEXT NOT NULL,
	catalog_id       TEXT NOT NULL,
	name             TEXT NOT NULL,
	category         TEXT NOT NULL,
	subcategory      TEXT,
	severity         TEXT NOT NULL,
	final_params     JSONB,
	repeat_count     INT DEFAULT 0,
	repeat_interval  INT DEFAULT 0,
	status           TEXT NOT NULL,
	generated_by     TEXT,
	generated_at     TIMESTAMPTZ NOT NULL
);
`

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) (*PostgresStore, error) {
	for _, stmt := range []string{createSimulationsTableSQL, createProfilesTableSQL, createPlansTableSQL} {
		if _, err := db.Exec(stmt); err != nil {
			return nil, err
		}
	}
	return &PostgresStore{db: db}, nil
}

// --- Simulations -------------------------------------------------------------

func (s *PostgresStore) Save(sim *models.Simulation) error {
	paramsJSON, _ := json.Marshal(sim.Params)

	_, err := s.db.Exec(`
		INSERT INTO simulations (
			simulation_id, scenario_id, scenario_name, category, severity, state,
			params, started_at, estimated_end_at, completed_at, scheduled_for,
			repeat_count, repeat_interval, current_run, is_recurring, initiated_by, request_id,
			correlation_id, profile_id, plan_id, trace_id
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)
		ON CONFLICT (simulation_id) DO UPDATE SET
			state = EXCLUDED.state,
			completed_at = EXCLUDED.completed_at
	`,
		sim.SimulationID, sim.ScenarioID, sim.ScenarioName, sim.Category, sim.Severity, sim.State,
		paramsJSON, sim.StartedAt, sim.EstimatedEndAt, sim.CompletedAt, sim.ScheduledFor,
		sim.RepeatCount, sim.RepeatInterval, sim.CurrentRun, sim.IsRecurring, sim.InitiatedBy, sim.RequestID,
		sim.CorrelationID, sim.ProfileID, sim.PlanID, sim.TraceID,
	)
	return err
}

func (s *PostgresStore) UpdateState(id string, state models.SimulationState, completedAt *time.Time) error {
	_, err := s.db.Exec(
		`UPDATE simulations SET state = $1, completed_at = $2 WHERE simulation_id = $3`,
		state, completedAt, id,
	)
	return err
}

func (s *PostgresStore) Get(id string) (*models.Simulation, bool) {
	row := s.db.QueryRow(`SELECT
		simulation_id, scenario_id, scenario_name, category, severity, state, params,
		started_at, estimated_end_at, completed_at, scheduled_for,
		repeat_count, repeat_interval, current_run, is_recurring, initiated_by, request_id,
		correlation_id, profile_id, plan_id, trace_id
		FROM simulations WHERE simulation_id = $1`, id)

	sim, err := scanSimulation(row)
	if err != nil {
		return nil, false
	}
	return sim, true
}

func (s *PostgresStore) GetAll() []*models.Simulation {
	rows, err := s.db.Query(`SELECT
		simulation_id, scenario_id, scenario_name, category, severity, state, params,
		started_at, estimated_end_at, completed_at, scheduled_for,
		repeat_count, repeat_interval, current_run, is_recurring, initiated_by, request_id,
		correlation_id, profile_id, plan_id, trace_id
		FROM simulations ORDER BY started_at DESC`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	result := make([]*models.Simulation, 0)
	for rows.Next() {
		sim, err := scanSimulation(rows)
		if err != nil {
			continue
		}
		result = append(result, sim)
	}
	return result
}

// scanRow abstracts over *sql.Row and *sql.Rows
type scanRow interface {
	Scan(dest ...interface{}) error
}

func scanSimulation(row scanRow) (*models.Simulation, error) {
	var sim models.Simulation
	var paramsJSON []byte
	var correlationID, profileID, planID, traceID sql.NullString

	err := row.Scan(
		&sim.SimulationID, &sim.ScenarioID, &sim.ScenarioName, &sim.Category, &sim.Severity, &sim.State,
		&paramsJSON, &sim.StartedAt, &sim.EstimatedEndAt, &sim.CompletedAt, &sim.ScheduledFor,
		&sim.RepeatCount, &sim.RepeatInterval, &sim.CurrentRun, &sim.IsRecurring, &sim.InitiatedBy, &sim.RequestID,
		&correlationID, &profileID, &planID, &traceID,
	)
	if err != nil {
		return nil, err
	}

	json.Unmarshal(paramsJSON, &sim.Params)
	sim.CorrelationID = correlationID.String
	sim.ProfileID = profileID.String
	sim.PlanID = planID.String
	sim.TraceID = traceID.String
	return &sim, nil
}

// --- Simulation Profiles -------------------------------------------------------

func (s *PostgresStore) CreateProfile(p *models.SimulationProfile) error {
	overridesJSON, _ := json.Marshal(p.ParamOverrides)
	tagsJSON, _ := json.Marshal(p.Tags)

	_, err := s.db.Exec(`
		INSERT INTO simulation_profiles (
			profile_id, name, description, catalog_id, param_overrides,
			repeat_count, repeat_interval, tags, created_by, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
	`,
		p.ProfileID, p.Name, p.Description, p.CatalogID, overridesJSON,
		p.RepeatCount, p.RepeatInterval, tagsJSON, p.CreatedBy, p.CreatedAt, p.UpdatedAt,
	)
	return err
}

func (s *PostgresStore) UpdateProfile(p *models.SimulationProfile) error {
	overridesJSON, _ := json.Marshal(p.ParamOverrides)
	tagsJSON, _ := json.Marshal(p.Tags)

	res, err := s.db.Exec(`
		UPDATE simulation_profiles SET
			name = $1, description = $2, catalog_id = $3, param_overrides = $4,
			repeat_count = $5, repeat_interval = $6, tags = $7, updated_at = $8
		WHERE profile_id = $9
	`,
		p.Name, p.Description, p.CatalogID, overridesJSON,
		p.RepeatCount, p.RepeatInterval, tagsJSON, p.UpdatedAt, p.ProfileID,
	)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) DeleteProfile(id string) bool {
	res, err := s.db.Exec(`DELETE FROM simulation_profiles WHERE profile_id = $1`, id)
	if err != nil {
		return false
	}
	rows, err := res.RowsAffected()
	return err == nil && rows > 0
}

func (s *PostgresStore) GetProfile(id string) (*models.SimulationProfile, bool) {
	row := s.db.QueryRow(`SELECT
		profile_id, name, description, catalog_id, param_overrides,
		repeat_count, repeat_interval, tags, created_by, created_at, updated_at
		FROM simulation_profiles WHERE profile_id = $1`, id)

	p, err := scanProfile(row)
	if err != nil {
		return nil, false
	}
	return p, true
}

func (s *PostgresStore) ListProfiles() []*models.SimulationProfile {
	rows, err := s.db.Query(`SELECT
		profile_id, name, description, catalog_id, param_overrides,
		repeat_count, repeat_interval, tags, created_by, created_at, updated_at
		FROM simulation_profiles ORDER BY created_at DESC`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	result := make([]*models.SimulationProfile, 0)
	for rows.Next() {
		p, err := scanProfile(rows)
		if err != nil {
			continue
		}
		result = append(result, p)
	}
	return result
}

func scanProfile(row scanRow) (*models.SimulationProfile, error) {
	var p models.SimulationProfile
	var overridesJSON, tagsJSON []byte

	err := row.Scan(
		&p.ProfileID, &p.Name, &p.Description, &p.CatalogID, &overridesJSON,
		&p.RepeatCount, &p.RepeatInterval, &tagsJSON, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	json.Unmarshal(overridesJSON, &p.ParamOverrides)
	json.Unmarshal(tagsJSON, &p.Tags)
	return &p, nil
}

// --- Scenario Plans ----------------------------------------------------------

func (s *PostgresStore) SavePlan(p *models.ScenarioPlan) error {
	paramsJSON, _ := json.Marshal(p.FinalParams)

	_, err := s.db.Exec(`
		INSERT INTO scenario_plans (
			plan_id, profile_id, catalog_id, name, category, subcategory, severity,
			final_params, repeat_count, repeat_interval, status, generated_by, generated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		ON CONFLICT (plan_id) DO UPDATE SET status = EXCLUDED.status
	`,
		p.PlanID, p.ProfileID, p.CatalogID, p.Name, p.Category, p.Subcategory, p.Severity,
		paramsJSON, p.RepeatCount, p.RepeatInterval, p.Status, p.GeneratedBy, p.GeneratedAt,
	)
	return err
}

func (s *PostgresStore) GetPlan(id string) (*models.ScenarioPlan, bool) {
	row := s.db.QueryRow(`SELECT
		plan_id, profile_id, catalog_id, name, category, subcategory, severity,
		final_params, repeat_count, repeat_interval, status, generated_by, generated_at
		FROM scenario_plans WHERE plan_id = $1`, id)

	p, err := scanPlan(row)
	if err != nil {
		return nil, false
	}
	return p, true
}

func (s *PostgresStore) ListPlans() []*models.ScenarioPlan {
	rows, err := s.db.Query(`SELECT
		plan_id, profile_id, catalog_id, name, category, subcategory, severity,
		final_params, repeat_count, repeat_interval, status, generated_by, generated_at
		FROM scenario_plans ORDER BY generated_at DESC`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	result := make([]*models.ScenarioPlan, 0)
	for rows.Next() {
		p, err := scanPlan(rows)
		if err != nil {
			continue
		}
		result = append(result, p)
	}
	return result
}

func scanPlan(row scanRow) (*models.ScenarioPlan, error) {
	var p models.ScenarioPlan
	var paramsJSON []byte

	err := row.Scan(
		&p.PlanID, &p.ProfileID, &p.CatalogID, &p.Name, &p.Category, &p.Subcategory, &p.Severity,
		&paramsJSON, &p.RepeatCount, &p.RepeatInterval, &p.Status, &p.GeneratedBy, &p.GeneratedAt,
	)
	if err != nil {
		return nil, err
	}

	json.Unmarshal(paramsJSON, &p.FinalParams)
	return &p, nil
}
