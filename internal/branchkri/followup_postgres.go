//go:build postgres

package branchkri

import (
	"context"
)

func (r *PostgresRepository) Followups(ctx context.Context, scope Scope, id string) ([]Followup, error) {
	rows, err := r.pool.Query(ctx, `SELECT id::text,title,status,trigger_id,known_facts->>'response_id' FROM matters WHERE tenant_id::text=$1 AND legal_entity_id::text=$2 AND source_type='BRANCH_KRI_RETURN' AND source_id=$3 ORDER BY created_at DESC,id DESC LIMIT 100`, scope.TenantID, scope.LegalEntityID, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Followup{}
	for rows.Next() {
		var f Followup
		if err := rows.Scan(&f.ID, &f.Title, &f.Status, &f.QuestionID, &f.ResponseID); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}
