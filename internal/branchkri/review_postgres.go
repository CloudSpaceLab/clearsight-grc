//go:build postgres

package branchkri

import (
	"context"
	"encoding/json"
)

func (r *PostgresRepository) ReviewHistory(ctx context.Context, scope Scope, branchID, returnID string) ([]ReviewEntry, error) {
	rows, err := r.pool.Query(ctx, `
        SELECT e.return_version,e.action,e.actor_id::text,p.display_name,e.response_id::text,e.reason,e.occurred_at,e.context,
          CASE WHEN e.action='SUBMIT' THEN (
            SELECT coalesce(jsonb_agg(jsonb_build_object('id',field->>'id','label',field->>'label',
                 'value',s.answers->(field->>'id'),
                 'section_id',coalesce(field->>'section_id',''),
                 'section_name',coalesce((SELECT section->>'title' FROM jsonb_array_elements(q.sections) section
                    WHERE section->>'id'=field->>'section_id' LIMIT 1),'Observations')) ORDER BY ordinal), '[]'::jsonb)
            FROM capture_response_revisions v
            JOIN capture_form_distributions d ON d.tenant_id=v.tenant_id AND d.legal_entity_id=v.legal_entity_id AND d.id=v.distribution_id
            JOIN capture_submissions s ON s.tenant_id=v.tenant_id AND s.id=v.submission_id AND s.distribution_id=d.id
            JOIN capture_requests q ON q.tenant_id=s.tenant_id AND q.id=s.request_id
            CROSS JOIN LATERAL jsonb_array_elements(q.fields) WITH ORDINALITY AS definition(field,ordinal)
            WHERE v.tenant_id=e.tenant_id AND v.legal_entity_id=e.legal_entity_id AND v.id=e.response_id
              AND d.subject_type='BRANCH_KRI_RETURN' AND d.subject_id=e.return_id AND s.answers ? (field->>'id')
          ) END
        FROM branch_kri_return_events e
        JOIN branch_kri_returns a ON a.tenant_id=e.tenant_id AND a.legal_entity_id=e.legal_entity_id AND a.id=e.return_id
        JOIN principals p ON p.tenant_id=e.tenant_id AND p.id=e.actor_id
        WHERE e.tenant_id::text=$1 AND e.legal_entity_id::text=$2 AND a.branch_scope_id::text=$3 AND a.id::text=$4
          AND ($5 IN (a.respondent_principal_id::text,a.reviewer_principal_id::text) OR EXISTS (
            SELECT 1 FROM outbox_events created
            WHERE created.tenant_id=a.tenant_id AND created.aggregate_type='BRANCH_KRI_CYCLE'
              AND created.aggregate_id=a.cycle_id AND created.event_type='BRANCH_KRI_CYCLE_CREATED'
              AND created.payload->>'actor_id'=$5
          ))
        ORDER BY e.return_version DESC`, scope.TenantID, scope.LegalEntityID, branchID, returnID, scope.ActorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := make([]ReviewEntry, 0)
	for rows.Next() {
		var entry ReviewEntry
		var contextJSON []byte
		if err := rows.Scan(&entry.Version, &entry.Action, &entry.ActorID, &entry.ActorName, &entry.ResponseID, &entry.Reason, &entry.OccurredAt, &contextJSON, &entry.Observations); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(contextJSON, &entry.Context); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}
