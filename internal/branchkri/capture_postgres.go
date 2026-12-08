//go:build postgres

package branchkri

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (r *PostgresRepository) Capture(ctx context.Context, scope Scope, returnID string) (Capture, error) {
	var capture Capture
	var contextJSON []byte
	err := r.pool.QueryRow(ctx, `
        SELECT a.branch_scope_id::text,c.form_template_id::text,c.form_template_version,a.version,
          coalesce(a.correction_deadline,((c.submission_deadline+1)::timestamp AT TIME ZONE 'Africa/Lagos')),a.draft_context,a.context_version
        FROM branch_kri_returns a
        JOIN branch_kri_cycles c ON c.id=a.cycle_id AND c.tenant_id=a.tenant_id AND c.legal_entity_id=a.legal_entity_id
        WHERE a.tenant_id::text=$1 AND a.legal_entity_id::text=$2 AND a.id::text=$3
          AND a.respondent_principal_id::text=$4 AND a.state IN ('NOT_STARTED','NEEDS_CORRECTION')
    `, scope.TenantID, scope.LegalEntityID, returnID, scope.ActorID).Scan(
		&capture.BranchID, &capture.FormID, &capture.FormVersion, &capture.ReturnVersion, &capture.Deadline, &contextJSON, &capture.ContextVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		return Capture{}, ErrReturnForbidden
	}
	if err == nil {
		err = json.Unmarshal(contextJSON, &capture.Context)
	}
	return capture, err
}
