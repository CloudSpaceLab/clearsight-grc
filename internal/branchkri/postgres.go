//go:build postgres

package branchkri

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct{ pool *pgxpool.Pool }

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// Create stores the pinned definition and all branch slots together. Callers
// must resolve the actor and branch-level authority before invoking it.
func (r *PostgresRepository) Create(ctx context.Context, scope Scope, input CycleInput) (Cycle, error) {
	if err := input.Validate(scope); err != nil {
		return Cycle{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Cycle{}, err
	}
	defer tx.Rollback(ctx)
	cycle, err := createInTx(ctx, tx, scope, input)
	if err != nil {
		return Cycle{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return Cycle{}, err
	}
	return cycle, nil
}

func createInTx(ctx context.Context, tx pgx.Tx, scope Scope, input CycleInput) (Cycle, error) {
	var cycle Cycle
	err := tx.QueryRow(ctx, `
        INSERT INTO branch_kri_cycles (tenant_id,legal_entity_id,name,reporting_month,submission_deadline,form_template_id,form_template_version,program_id,program_version,program_name)
        SELECT f.tenant_id,f.legal_entity_id,$3,$4::text::date,$5::text::date,f.id,f.version,NULLIF($8,'')::uuid,NULLIF($9::bigint,0),$10
        FROM monitoring_form_templates f
        WHERE f.tenant_id::text=$1 AND f.legal_entity_id::text=$2
          AND f.id::text=$6 AND f.version=$7 AND f.status='ACTIVE' AND f.is_current
          AND f.effective_from <= statement_timestamp()
          AND ($8='' OR EXISTS (SELECT 1 FROM programs p WHERE p.id::text=$8 AND p.tenant_id=f.tenant_id AND p.legal_entity_id=f.legal_entity_id AND p.status='ACTIVE' AND p.version=$9))
        RETURNING id::text`, scope.TenantID, scope.LegalEntityID, strings.TrimSpace(input.Name),
		input.ReportingMonth+"-01", input.SubmissionDeadline, input.FormID, input.FormVersion, input.ProgramID, input.ProgramVersion, input.ProgramName).Scan(&cycle.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Cycle{}, ErrInvalid
	}
	if err != nil {
		return Cycle{}, err
	}
	for _, slot := range input.Assignments {
		var id string
		err := tx.QueryRow(ctx, `
            INSERT INTO branch_kri_returns (tenant_id,legal_entity_id,cycle_id,reporting_month,branch_scope_id,respondent_principal_id,reviewer_principal_id,region,directorate)
            SELECT b.tenant_id,b.legal_entity_id,$3::text::uuid,$4::text::date,b.id,p.id,q.id,$8,$9
            FROM organization_scopes b
            JOIN principals p ON p.tenant_id=b.tenant_id AND p.id::text=$6
            JOIN principals q ON q.tenant_id=b.tenant_id AND q.id::text=$7
            WHERE b.tenant_id::text=$1 AND b.legal_entity_id::text=$2 AND b.id::text=$5
              AND p.status='ACTIVE' AND q.status='ACTIVE' AND p.kind='PERSON' AND q.kind='PERSON'
              AND p.valid_from <= statement_timestamp() AND (p.valid_until IS NULL OR p.valid_until > statement_timestamp())
              AND q.valid_from <= statement_timestamp() AND (q.valid_until IS NULL OR q.valid_until > statement_timestamp())
            RETURNING id::text`, scope.TenantID, scope.LegalEntityID, cycle.ID,
			input.ReportingMonth+"-01", slot.BranchID, slot.RespondentID, slot.ReviewerID, strings.TrimSpace(slot.Region), strings.TrimSpace(slot.Directorate)).Scan(&id)
		var constraint *pgconn.PgError
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return Cycle{}, ErrInvalid
		case errors.As(err, &constraint) && constraint.Code == "23505":
			return Cycle{}, ErrDuplicate
		case errors.As(err, &constraint) && constraint.Code == "23514":
			return Cycle{}, ErrInvalid
		case err != nil:
			return Cycle{}, err
		}
		cycle.ReturnIDs = append(cycle.ReturnIDs, id)
	}
	payload, err := json.Marshal(map[string]any{
		"program_id": input.ProgramID, "program_version": input.ProgramVersion, "actor_id": scope.ActorID, "legal_entity_id": scope.LegalEntityID, "cycle_id": cycle.ID, "return_ids": cycle.ReturnIDs,
	})
	if err != nil {
		return Cycle{}, err
	}
	_, err = tx.Exec(ctx, `
        INSERT INTO outbox_events(tenant_id,aggregate_type,aggregate_id,event_type,payload,occurred_at,available_at,next_attempt_at)
        VALUES ($1::text::uuid,'BRANCH_KRI_CYCLE',$2::text::uuid,'BRANCH_KRI_CYCLE_CREATED',$3::jsonb,clock_timestamp(),clock_timestamp(),clock_timestamp())
    `, scope.TenantID, cycle.ID, payload)
	if err != nil {
		return Cycle{}, err
	}
	return cycle, nil
}
