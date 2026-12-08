//go:build postgres

package branchkri

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
)

func (r *PostgresRepository) SaveContext(ctx context.Context, scope Scope, id string, version int64, value ReturnContext) (int64, error) {
	if err := value.Validate(); err != nil {
		return 0, err
	}
	payload, err := encodeContext(value)
	if err != nil {
		return 0, err
	}
	var next int64
	err = r.pool.QueryRow(ctx, `
  WITH changed AS (
   UPDATE branch_kri_returns SET draft_context=$6::jsonb,context_version=context_version+1
   WHERE tenant_id::text=$1 AND legal_entity_id::text=$2 AND id::text=$3
    AND respondent_principal_id::text=$4 AND context_version=$5 AND state IN ('NOT_STARTED','NEEDS_CORRECTION')
   RETURNING tenant_id,legal_entity_id,id,context_version
  ), event AS (
   INSERT INTO outbox_events(tenant_id,aggregate_type,aggregate_id,event_type,payload,occurred_at,available_at,next_attempt_at)
   SELECT tenant_id,'BRANCH_KRI_RETURN',id,'BRANCH_KRI_CONTEXT_SAVED',
    jsonb_build_object('actor_id',$4::text,'legal_entity_id',legal_entity_id,'context_version',context_version),statement_timestamp(),statement_timestamp(),statement_timestamp()
   FROM changed
  )
  SELECT context_version FROM changed`, scope.TenantID, scope.LegalEntityID, id, scope.ActorID, version, string(payload)).Scan(&next)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrReturnConflict
	}
	return next, err
}
