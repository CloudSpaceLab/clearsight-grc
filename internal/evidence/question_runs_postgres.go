//go:build postgres

package evidence

import (
	"context"
	"encoding/json"
	"github.com/CloudSpaceLab/clearsight-grc/internal/identity"
)

func (r *PostgresRepository) saveQuestionRun(ctx context.Context, a identity.Actor, run QuestionRun) error {
	b, err := json.Marshal(run)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, "INSERT INTO form_question_runs(id,tenant_id,legal_entity_id,principal_id,executed_at,receipt) VALUES($1,$2,$3,$4,$5,$6)", run.ID, a.TenantID, a.LegalEntityID, a.PrincipalID, run.Time, b)
	return err
}
func (r *PostgresRepository) listQuestionRuns(ctx context.Context, a identity.Actor) ([]QuestionRun, error) {
	rows, err := r.pool.Query(ctx, "SELECT receipt FROM form_question_runs WHERE tenant_id=$1 AND legal_entity_id=$2 AND principal_id=$3 ORDER BY executed_at DESC,id DESC LIMIT 100", a.TenantID, a.LegalEntityID, a.PrincipalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []QuestionRun{}
	for rows.Next() {
		var row QuestionRun
		if err := rows.Scan(&row); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}
