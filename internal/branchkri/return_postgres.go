//go:build postgres

package branchkri

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// Advance updates the return and records its exact response in the same
// transaction. The caller establishes the actor's access to the branch.
func (r *PostgresRepository) Advance(ctx context.Context, scope Scope, returnID string, command ReturnCommand) (Return, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Return{}, err
	}
	defer tx.Rollback(ctx)
	var current Return
	var now time.Time
	err = tx.QueryRow(ctx, `
        SELECT a.id::text,a.branch_scope_id::text,a.respondent_principal_id::text,a.reviewer_principal_id::text,
               a.state,a.version,coalesce(a.current_response_id::text,''),c.form_template_id::text,c.form_template_version,
               coalesce(a.correction_deadline,((c.submission_deadline+1)::timestamp AT TIME ZONE 'Africa/Lagos') - INTERVAL '1 microsecond'),statement_timestamp(),coalesce(a.accepted_response_id::text,'')
        FROM branch_kri_returns a
        JOIN branch_kri_cycles c ON c.id=a.cycle_id AND c.tenant_id=a.tenant_id AND c.legal_entity_id=a.legal_entity_id
        WHERE a.tenant_id::text=$1 AND a.legal_entity_id::text=$2 AND a.id::text=$3
          AND ($4=a.respondent_principal_id::text OR $4=a.reviewer_principal_id::text)
        FOR UPDATE OF a`, scope.TenantID, scope.LegalEntityID, returnID, scope.ActorID).Scan(
		&current.ID, &current.Assignment.BranchID, &current.Assignment.RespondentID, &current.Assignment.ReviewerID,
		&current.State, &current.Version, &current.CurrentResponseID, &current.DefinitionID, &current.DefinitionVersion, &current.DueDate, &now, &current.AcceptedResponseID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Return{}, ErrReturnForbidden
	}
	if err != nil {
		return Return{}, err
	}
	command.ActorID = scope.ActorID
	var proof *VerifiedResponse
	if command.Action == SubmitReturn {
		var value VerifiedResponse
		err = tx.QueryRow(ctx, `
            SELECT v.id::text,d.subject_id::text,s.submitted_by::text,d.form_template_id::text,
                   d.form_template_version,s.submitted_at,true
            FROM capture_response_revisions v
            JOIN capture_form_distributions d ON d.id=v.distribution_id AND d.tenant_id=v.tenant_id AND d.legal_entity_id=v.legal_entity_id
            JOIN capture_submissions s ON s.id=v.submission_id AND s.tenant_id=v.tenant_id AND s.distribution_id=d.id
            WHERE v.tenant_id::text=$1 AND v.legal_entity_id::text=$2 AND v.id::text=$3 AND d.subject_type='BRANCH_KRI_RETURN'
              AND d.subject_id::text=$4 AND v.state='FINAL' AND v.achieved_assurance='INTERNAL_IDENTITY'
              AND NOT EXISTS (SELECT 1 FROM branch_kri_return_events e
                  WHERE e.tenant_id=v.tenant_id AND e.legal_entity_id=v.legal_entity_id AND e.return_id=d.subject_id AND e.response_id=v.id)
        `, scope.TenantID, scope.LegalEntityID, command.ResponseID, returnID).Scan(
			&value.ID, &value.ReturnID, &value.SubmittedBy, &value.DefinitionID, &value.DefinitionVersion, &value.SubmittedAt, &value.Final)
		if errors.Is(err, pgx.ErrNoRows) {
			return Return{}, ErrReturnAction
		}
		if err != nil {
			return Return{}, err
		}
		proof = &value
	}
	next, event, err := current.Transition(command, proof, now)
	if err != nil {
		return Return{}, err
	}
	_, err = tx.Exec(ctx, `
        INSERT INTO branch_kri_return_events (tenant_id,legal_entity_id,return_id,return_version,action,actor_id,response_id,reason,occurred_at)
        VALUES ($1::text::uuid,$2::text::uuid,$3::text::uuid,$4,$5,$6::text::uuid,$7::text::uuid,$8,$9)
    `, scope.TenantID, scope.LegalEntityID, returnID, event.Version, event.Action, event.ActorID, event.ResponseID, event.Reason, event.OccurredAt)
	if err != nil {
		return Return{}, err
	}
	_, err = tx.Exec(ctx, `
        UPDATE branch_kri_returns SET state=$4,version=$5,current_response_id=$6::text::uuid,accepted_response_id=NULLIF($7,'')::uuid,correction_deadline=CASE WHEN $8 THEN $9::timestamptz ELSE correction_deadline END
        WHERE tenant_id::text=$1 AND legal_entity_id::text=$2 AND id::text=$3
    `, scope.TenantID, scope.LegalEntityID, returnID, next.State, next.Version, next.CurrentResponseID, next.AcceptedResponseID, command.Action == StartCorrection, next.DueDate)
	if err != nil {
		return Return{}, err
	}
	payload, err := json.Marshal(map[string]any{"actor_id": event.ActorID, "legal_entity_id": scope.LegalEntityID,
		"return_id": returnID, "response_id": event.ResponseID, "version": event.Version, "action": event.Action})
	if err != nil {
		return Return{}, err
	}
	_, err = tx.Exec(ctx, `
        INSERT INTO outbox_events(tenant_id,aggregate_type,aggregate_id,event_type,payload,occurred_at,available_at,next_attempt_at)
        VALUES ($1::text::uuid,'BRANCH_KRI_RETURN',$2::text::uuid,'BRANCH_KRI_RETURN_CHANGED',$3::jsonb,$4,$4,$4)
    `, scope.TenantID, returnID, payload, event.OccurredAt)
	if err != nil {
		return Return{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return Return{}, err
	}
	return next, nil
}
