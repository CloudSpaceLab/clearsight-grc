//go:build postgres

package evidence

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/CloudSpaceLab/clearsight-grc/internal/identity"
	"github.com/jackc/pgx/v5"
)

// The latest submitted cycle for the pinned question group determines the
// current source. A new response, review, or requirement revision supersedes it.
const requirementPostureScope = `CASE
 WHEN applicability.status IN ('NOT_APPLICABLE','APPLIES_LATER') THEN false
 WHEN applicability.status IN ('APPLICABLE','PARTIALLY_APPLICABLE') THEN true
 ELSE adoption.id IS NOT NULL END`

const requirementConclusionSources = `
 SELECT r.id::text, r.version, r.statement, coalesce(link.group_id,''),
        (` + requirementPostureScope + `) AS in_posture_scope,
        EXISTS (SELECT 1 FROM program_requirement_conclusions prior WHERE prior.tenant_id=p.tenant_id
          AND prior.legal_entity_id=p.legal_entity_id AND prior.program_id=p.id AND prior.requirement_id=r.id) AS has_prior_conclusion,
        coalesce(src.request_id,''), coalesce(src.submission_id,''), coalesce(review.id::text,''),
        coalesce(src.revision,0), coalesce(review.version,0), coalesce(decision.value,'{}'::jsonb),
        coalesce(p.status='ACTIVE' AND p.authority_principal_id::text=$4 AND src.assigned_reviewer=$4
          AND src.created_by<>$4 AND src.submitted_by<>$4 AND src.recipient<>$4
          AND decision.value->>'outcome'='REVIEWED' AND (` + requirementPostureScope + `), false),
        CASE WHEN saved.id IS NULL THEN NULL ELSE jsonb_build_object(
          'id', saved.id, 'requirement_id', saved.requirement_id,'request_id', saved.request_id,
          'submission_id', saved.submission_id, 'review_id', saved.review_id, 'reviewed_by', saved.reviewed_by,
          'conclusion', saved.conclusion, 'rationale', saved.rationale, 'created_at', saved.created_at,
          'requirement_version', saved.requirement_version, 'submission_revision', src.revision, 'review_version', review.version,
          'reviewer_name', (SELECT display_name FROM principals WHERE tenant_id=p.tenant_id AND id=saved.reviewed_by)) END,
        coalesce((SELECT jsonb_agg(jsonb_build_object(
          'id', previous.id, 'requirement_id', previous.requirement_id, 'request_id', previous.request_id,
          'submission_id', previous.submission_id, 'review_id', previous.review_id, 'reviewed_by', previous.reviewed_by,
          'conclusion', previous.conclusion, 'rationale', previous.rationale, 'created_at', previous.created_at,
          'requirement_version', previous.requirement_version, 'submission_revision', original.assessment_revision,
          'review_version', original_review.version, 'reviewer_name', coalesce(person.display_name,'')) ORDER BY previous.created_at DESC, previous.id DESC)
        FROM program_requirement_conclusions previous
        JOIN capture_submissions original ON original.id=previous.submission_id AND original.tenant_id=previous.tenant_id
        JOIN capture_submission_reviews original_review ON original_review.id=previous.review_id
          AND original_review.tenant_id=previous.tenant_id AND original_review.legal_entity_id=previous.legal_entity_id
        LEFT JOIN principals person ON person.tenant_id=previous.tenant_id AND person.id=previous.reviewed_by
        WHERE previous.tenant_id=p.tenant_id AND previous.legal_entity_id=p.legal_entity_id AND previous.program_id=p.id AND previous.requirement_id=r.id
        ), '[]'::jsonb)
 FROM programs p
 JOIN program_requirements r ON r.program_id=p.id AND r.tenant_id=p.tenant_id
 LEFT JOIN program_framework_requirement_questions link ON link.program_id=p.id AND link.tenant_id=p.tenant_id
   AND link.legal_entity_id=p.legal_entity_id AND link.requirement_id=r.id
 LEFT JOIN program_framework_adoptions adoption ON adoption.id=link.adoption_id AND adoption.status='ACTIVE'
   AND adoption.effective_from<=now() AND (adoption.effective_until IS NULL OR adoption.effective_until>now())
 LEFT JOIN LATERAL (
   SELECT a.status
   FROM program_applicability a
   WHERE a.tenant_id=p.tenant_id AND a.program_id=p.id AND a.requirement_id=r.id
     AND a.status<>'SUPERSEDED' AND a.effective_from<=now() AND (a.effective_until IS NULL OR a.effective_until>now())
   ORDER BY a.effective_from DESC, a.version DESC, a.id DESC LIMIT 1
 ) applicability ON true
 LEFT JOIN LATERAL (
   SELECT req.id::text AS request_id, sub.id::text AS submission_id, sub.assessment_revision AS revision, req.known_facts->>'reviewer' AS assigned_reviewer,
     req.created_by::text AS created_by, sub.submitted_by::text AS submitted_by, req.recipient_principal_id::text AS recipient
   FROM capture_requests req
   JOIN capture_submissions sub ON sub.id=(` + assessmentLatestSubmission + `)
   WHERE req.tenant_id=p.tenant_id AND req.legal_entity_id=p.legal_entity_id AND req.subject_id=p.id::text
     AND req.status='SUBMITTED' AND req.subject_type='PROGRAM' AND req.origin_type='FRAMEWORK_ASSESSMENT'
     AND req.known_facts->>'adoption_id'=adoption.id::text AND req.audience_type='INTERNAL'
     AND req.form_template_id=link.form_template_id AND req.form_template_version=link.form_template_version
   ORDER BY req.collection_period_end DESC NULLS LAST, sub.submitted_at DESC, req.id DESC
   LIMIT 1
 ) src ON true
 LEFT JOIN LATERAL (
   SELECT rv.id, rv.version, rv.groups FROM capture_submission_reviews rv
   WHERE rv.tenant_id=p.tenant_id AND rv.legal_entity_id=p.legal_entity_id
     AND rv.request_id=src.request_id::uuid AND rv.submission_id=src.submission_id::uuid
   ORDER BY rv.version DESC LIMIT 1
 ) review ON true
 LEFT JOIN LATERAL (
   SELECT value FROM jsonb_array_elements(review.groups) WHERE value->>'group_id'=link.group_id LIMIT 1
 ) decision ON true
 LEFT JOIN program_requirement_conclusions saved ON saved.tenant_id=p.tenant_id AND saved.legal_entity_id=p.legal_entity_id
   AND saved.program_id=p.id AND saved.requirement_id=r.id AND saved.requirement_version=r.version
   AND saved.request_id=src.request_id::uuid AND saved.submission_id=src.submission_id::uuid AND saved.review_id=review.id
 WHERE p.tenant_id::text=$1 AND p.legal_entity_id::text=$2 AND p.id::text=$3
   AND $4 IN (p.owner_principal_id::text,p.authority_principal_id::text)
   AND r.status='APPROVED' AND r.effective_from<=now() AND (r.effective_until IS NULL OR r.effective_until>now())
   AND ($5='' OR r.id::text=$5)
 ORDER BY r.title,r.id`

type conclusionSource struct {
	RequirementConclusionSource
	submissionRevision, reviewVersion int64
	decision                          GroupReviewDecision
}

func scanRequirementConclusionSource(row interface{ Scan(...any) error }) (conclusionSource, error) {
	var item conclusionSource
	var saved, decision, history []byte
	err := row.Scan(&item.RequirementID, &item.RequirementVersion, &item.Expectation, &item.GroupID, &item.InPostureScope, &item.HasPriorConclusion,
		&item.RequestID, &item.SubmissionID, &item.ReviewID, &item.submissionRevision, &item.reviewVersion, &decision, &item.CanRecord, &saved, &history)
	if err != nil {
		return item, err
	}
	if saved != nil {
		err = json.Unmarshal(saved, &item.Saved)
		item.CanRecord = false
	}
	if err == nil {
		err = json.Unmarshal(decision, &item.decision)
	}
	if err == nil {
		err = json.Unmarshal(history, &item.History)
	}
	return item, err
}

func (r *PostgresRepository) RequirementConclusionSources(ctx context.Context, actor identity.Actor, programID string) ([]RequirementConclusionSource, error) {
	rows, err := r.pool.Query(ctx, requirementConclusionSources, actor.TenantID, actor.LegalEntityID, programID, actor.PrincipalID, "")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]RequirementConclusionSource, 0)
	for rows.Next() {
		item, err := scanRequirementConclusionSource(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item.RequirementConclusionSource)
	}
	return items, rows.Err()
}

func (r *PostgresRepository) InsertRequirementConclusion(ctx context.Context, actor identity.Actor, programID, requirementID string, input RecordRequirementConclusionInput, value RequirementConclusion, verify verifyConclusionArtifact) (RequirementConclusion, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return value, err
	}
	defer tx.Rollback(ctx)

	args := []any{actor.TenantID, actor.LegalEntityID, programID, actor.PrincipalID, requirementID}
	candidate, err := scanRequirementConclusionSource(tx.QueryRow(ctx, requirementConclusionSources+" FOR SHARE OF p,r", args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return value, ErrNotFound
	}
	if err != nil {
		return value, err
	}
	if candidate.RequestID == "" {
		return value, ErrVersionConflict
	}
	// The response and evidence review use the same request lock when they change.
	var locked string
	err = tx.QueryRow(ctx, `SELECT id::text FROM capture_requests WHERE id=$1::uuid AND tenant_id::text=$2
	  AND legal_entity_id::text=$3 FOR UPDATE`, candidate.RequestID, actor.TenantID, actor.LegalEntityID).Scan(&locked)
	if err != nil {
		return value, err
	}
	current, err := scanRequirementConclusionSource(tx.QueryRow(ctx, requirementConclusionSources, args...))
	if err != nil {
		return value, err
	}
	if current.RequestID != locked || current.RequirementVersion != input.RequirementVersion ||
		current.SubmissionID != input.SubmissionID || current.ReviewID != input.ReviewID {
		return value, ErrVersionConflict
	}
	if current.Saved != nil {
		if current.Saved.ReviewedBy == value.ReviewedBy && current.Saved.Conclusion == value.Conclusion && current.Saved.Rationale == value.Rationale {
			return *current.Saved, nil
		}
		return value, ErrVersionConflict
	}
	if !current.CanRecord {
		return value, ErrRecipientMismatch
	}
	if input.Conclusion == "SATISFIED" {
		if !input.CoverageConfirmed {
			return value, ErrConclusionCoverage
		}
		if err = checkSatisfiedSource(ctx, tx, actor, current, value.CreatedAt, verify); err != nil {
			return value, err
		}
	}
	value.RequirementVersion, value.SubmissionRevision, value.ReviewVersion = current.RequirementVersion, current.submissionRevision, current.reviewVersion
	value.RequestID, value.SubmissionID, value.ReviewID = current.RequestID, current.SubmissionID, current.ReviewID
	tag, err := tx.Exec(ctx, `INSERT INTO program_requirement_conclusions
	  (id,tenant_id,legal_entity_id,program_id,requirement_id,requirement_version,request_id,submission_id,review_id,reviewed_by,conclusion,rationale,created_at)
	  VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6,$7::uuid,$8::uuid,$9::uuid,$10::uuid,$11,$12,$13)
	  ON CONFLICT DO NOTHING`, value.ID, actor.TenantID, actor.LegalEntityID, programID, requirementID, input.RequirementVersion,
		value.RequestID, value.SubmissionID, value.ReviewID, value.ReviewedBy, value.Conclusion, value.Rationale, value.CreatedAt)
	if err != nil {
		return value, err
	}
	if tag.RowsAffected() != 1 {
		return value, ErrVersionConflict
	}
	payload, err := json.Marshal(value)
	if err != nil {
		return value, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO outbox_events
	  (tenant_id,aggregate_type,aggregate_id,event_type,payload,occurred_at,available_at,next_attempt_at)
	  VALUES($1::uuid,'EVIDENCE_REQUEST',$2::uuid,'ProgramRequirementConclusionRecorded',$3::jsonb,$4,$4,$4)`,
		actor.TenantID, value.RequestID, string(payload), value.CreatedAt)
	if err != nil {
		return value, err
	}
	return value, tx.Commit(ctx)
}

func checkSatisfiedSource(ctx context.Context, tx pgx.Tx, actor identity.Actor, source conclusionSource, now time.Time, verify verifyConclusionArtifact) error {
	req, err := scanRequest(tx.QueryRow(ctx, requestSelect+` WHERE er.id=$1::uuid AND er.tenant_id=$2::uuid AND er.legal_entity_id=$3::uuid`,
		source.RequestID, actor.TenantID, actor.LegalEntityID))
	if err != nil {
		return err
	}
	submission, err := scanSubmission(tx.QueryRow(ctx, `SELECT `+assessmentSubmissionColumns+`
        FROM capture_submissions sub WHERE sub.id=$1::uuid AND sub.tenant_id=$2::uuid AND sub.request_id=$3::uuid`,
		source.SubmissionID, actor.TenantID, source.RequestID))
	if err != nil {
		return err
	}
	ids, err := satisfiedEvidence(req, submission, source.decision, now)
	if err != nil {
		return err
	}
	for _, id := range ids {
		var artifact Artifact
		err = tx.QueryRow(ctx, `SELECT storage_key, size_bytes, sha256, status, coalesce(created_by::text,'')
          FROM capture_artifacts WHERE id::text=$1 AND tenant_id=$2::uuid AND request_id=$3::uuid FOR SHARE`,
			id, actor.TenantID, source.RequestID).Scan(&artifact.StorageKey, &artifact.SizeBytes, &artifact.SHA256, &artifact.Status, &artifact.CreatedBy)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrConclusionArtifact
		}
		if err != nil {
			return err
		}
		if !eligibleConclusionArtifact(artifact, actor.PrincipalID) || verify(ctx, artifact) != nil {
			return ErrConclusionArtifact
		}
	}
	return nil
}
