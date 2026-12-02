//go:build postgres

package workflow

import "context"

func (r *PostgresRepository) ProgramReviewCandidates(ctx context.Context, tenant, entity, principal, kind, cursor string) ([]ProgramReviewCandidate, error) {
	query := `
	SELECT a.id::text, p.id::text, p.name || ' · ' || a.framework_code, COALESCE(a.edition_id::text, ''), '', p.authority_principal_id::text, a.version, 0
	FROM program_framework_adoptions a
	JOIN programs p ON p.id=a.program_id AND p.tenant_id=a.tenant_id AND p.legal_entity_id=a.legal_entity_id
	JOIN tenants t ON t.id=a.tenant_id
	WHERE (t.id::text=$1 OR t.slug=$1) AND a.legal_entity_id=$2::uuid AND a.status='PENDING'
	AND a.proposed_by::text<>$3 AND p.status<>'RETIRED' AND p.authority_principal_id IS NOT NULL
	AND a.id>COALESCE(NULLIF($4,'')::uuid,'00000000-0000-0000-0000-000000000000'::uuid)
	ORDER BY a.id LIMIT 26`
	if kind == "assessment-responses" {
		query = `
		SELECT req.id::text, p.id::text, req.title, '', sub.id::text, p.authority_principal_id::text, sub.assessment_revision, req.form_template_version
		FROM capture_requests req
		JOIN programs p ON p.id::text=req.subject_id AND p.tenant_id=req.tenant_id AND p.legal_entity_id=req.legal_entity_id
		JOIN tenants t ON t.id=req.tenant_id
		JOIN LATERAL (SELECT s.id,s.assessment_revision,s.submitted_by FROM capture_submissions s
		  WHERE s.tenant_id=req.tenant_id AND s.request_id=req.id
		  ORDER BY s.assessment_revision DESC,s.submitted_at DESC,s.id DESC LIMIT 1) sub ON true
		WHERE (t.id::text=$1 OR t.slug=$1) AND req.legal_entity_id=$2::uuid AND req.subject_type='PROGRAM'
		AND req.status='SUBMITTED' AND req.form_template_id IS NOT NULL AND req.form_template_version IS NOT NULL
		AND btrim(req.known_facts->>'reviewer')=$3 AND req.created_by::text<>$3 AND sub.submitted_by::text<>$3
		AND p.authority_principal_id IS NOT NULL
		AND NOT EXISTS (SELECT FROM capture_submission_reviews review
		  WHERE review.tenant_id=req.tenant_id AND review.request_id=req.id AND review.submission_id=sub.id)
		AND req.id>COALESCE(NULLIF($4,'')::uuid,'00000000-0000-0000-0000-000000000000'::uuid)
		ORDER BY req.id LIMIT 26`
	}
	rows, err := r.pool.Query(ctx, query, tenant, entity, principal, cursor)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []ProgramReviewCandidate
	for rows.Next() {
		var item ProgramReviewCandidate
		if err := rows.Scan(&item.ID, &item.ProgramID, &item.Title, &item.EditionID, &item.SubmissionID, &item.AuthorityID, &item.Version, &item.FormVersion); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
