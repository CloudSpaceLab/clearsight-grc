//go:build postgres

package evidence

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/CloudSpaceLab/clearsight-grc/internal/branchkri"
	"strings"

	"github.com/CloudSpaceLab/clearsight-grc/internal/formcontract"
	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/id"
	"github.com/jackc/pgx/v5"
)

// Finalize only the distribution that belongs to the exact assessment and
// assigned to the authenticated submitter. All updates share the evidence
// submission transaction so completion cannot get ahead of the saved response.
func finalizeAssignedInternalResponse(ctx context.Context, tx pgx.Tx, request Request, submission Submission) error {
	var distributionID, workspaceID, recipientID string
	query := `
		SELECT d.id::text, w.id::text, r.id::text
		FROM rcsa_cycles c
		JOIN capture_form_distributions d ON d.id=c.first_line_distribution_id
			AND d.tenant_id=c.tenant_id AND d.legal_entity_id=c.legal_entity_id
		JOIN capture_response_workspaces w ON w.distribution_id=d.id AND w.tenant_id=d.tenant_id
		JOIN capture_distribution_recipients r ON r.distribution_id=d.id AND r.tenant_id=d.tenant_id
		WHERE c.id=$1::uuid AND c.tenant_id=$2::uuid AND c.legal_entity_id=$3::uuid
			AND c.status='ASSESSMENT_OPEN' AND c.first_line_owner_principal_id=$4::uuid
			AND d.subject_type='RCSA_CYCLE' AND d.subject_id=c.id AND d.status='OPEN'
			AND w.status='OPEN' AND r.request_id=$5::uuid AND r.principal_id=$4::uuid
			AND r.role='TO' AND r.recipient_type='INTERNAL_PRINCIPAL' AND r.state NOT IN ('REVOKED','COMPLETED')
		FOR UPDATE OF c,d,w,r`
	branchReturn := request.SubjectType == "BRANCH_KRI_RETURN"
	if branchReturn {
		query = `
            SELECT d.id::text, w.id::text, r.id::text
            FROM branch_kri_returns a
            JOIN branch_kri_cycles c ON c.id=a.cycle_id AND c.tenant_id=a.tenant_id AND c.legal_entity_id=a.legal_entity_id
            JOIN capture_form_distributions d ON d.subject_id=a.id AND d.tenant_id=a.tenant_id AND d.legal_entity_id=a.legal_entity_id
                AND d.form_template_id=c.form_template_id AND d.form_template_version=c.form_template_version
            JOIN capture_response_workspaces w ON w.distribution_id=d.id AND w.tenant_id=d.tenant_id
            JOIN capture_distribution_recipients r ON r.distribution_id=d.id AND r.tenant_id=d.tenant_id
            WHERE a.id=$1::uuid AND a.tenant_id=$2::uuid AND a.legal_entity_id=$3::uuid
                AND a.state IN ('NOT_STARTED','NEEDS_CORRECTION') AND a.respondent_principal_id=$4::uuid
                AND d.subject_type='BRANCH_KRI_RETURN' AND d.status='OPEN' AND w.status='OPEN'
                AND r.request_id=$5::uuid AND r.principal_id=$4::uuid AND r.role='TO'
                AND r.recipient_type='INTERNAL_PRINCIPAL' AND r.state NOT IN ('REVOKED','COMPLETED')
            FOR UPDATE OF a,d,w,r`
	}
	err := tx.QueryRow(ctx, query, request.SubjectID, request.TenantID, request.LegalEntityID, submission.SubmittedBy, request.ID).
		Scan(&distributionID, &workspaceID, &recipientID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrWorkspaceUnavailable
	}
	if err != nil {
		return err
	}

	if branchReturn && request.ScoreProfile != nil {
		var payload []byte
		if err := tx.QueryRow(ctx, "SELECT draft_context FROM branch_kri_returns WHERE tenant_id=$1::uuid AND legal_entity_id=$2::uuid AND id=$3::uuid",
			request.TenantID, request.LegalEntityID, request.SubjectID).Scan(&payload); err != nil {
			return err
		}
		var value branchkri.ReturnContext
		if err := json.Unmarshal(payload, &value); err != nil {
			return err
		}
		if value.Validate() != nil || strings.TrimSpace(value.Source) == "" || strings.TrimSpace(value.Remarks) == "" {
			return ErrWorkspaceUnavailable
		}
		contract, err := workspaceScoringContract(request)
		if err != nil {
			return err
		}
		score, err := formcontract.EvaluateScoreProfile(*request.ScoreProfile, contract, submission.Answers)
		if err != nil {
			return err
		}
		for _, contribution := range score.ContributionResults {
			if contribution.Points != 100 {
				continue
			}
			detail := value.Details[contribution.ID]
			if strings.TrimSpace(detail.Summary) == "" || strings.TrimSpace(detail.Impact) == "" ||
				strings.TrimSpace(detail.Owner) == "" || detail.Due == "" || strings.TrimSpace(detail.Action) == "" {
				return ErrWorkspaceUnavailable
			}
		}
	}

	var attestations []string
	for _, field := range request.Fields {
		if field.Type == string(formcontract.TypeAttestation) && submission.Answers[field.ID].Answered() {
			attestations = append(attestations, field.ID)
		}
	}
	revision, err := buildResponseRevision(request, AssuranceInternalIdentity, attestations, submission.Answers)
	if err != nil {
		return err
	}
	revision.ID, err = id.NewUUIDv7()
	if err != nil {
		return err
	}
	revision.TenantID = request.TenantID
	revision.LegalEntityID = request.LegalEntityID
	revision.DistributionID = distributionID
	revision.WorkspaceID = workspaceID
	revision.SubmissionID = submission.ID
	revision.Revision = 1
	revision.CreatedAt = submission.SubmittedAt.UTC()
	revision.SignoffSummary["internal_principal_id"] = submission.SubmittedBy

	if _, err = tx.Exec(ctx, `UPDATE capture_submissions SET distribution_id=$2::uuid WHERE id=$1::uuid`, submission.ID, distributionID); err != nil {
		return err
	}
	if err = insertPostgresResponseRevision(ctx, tx, revision, nil); err != nil {
		return err
	}
	if branchReturn {
		if _, err = tx.Exec(ctx, `
            WITH advanced AS (
                UPDATE branch_kri_returns SET state='SUBMITTED',version=version+1,current_response_id=$4::uuid
                WHERE id=$1::uuid AND tenant_id=$2::uuid AND legal_entity_id=$3::uuid
                RETURNING tenant_id,legal_entity_id,id,version,draft_context
            ), event AS (
                INSERT INTO branch_kri_return_events(tenant_id,legal_entity_id,return_id,return_version,action,actor_id,response_id,reason,occurred_at,context)
                SELECT tenant_id,legal_entity_id,id,version,'SUBMIT',$5::uuid,$4::uuid,'',$6,draft_context FROM advanced
                RETURNING tenant_id,legal_entity_id,return_id,return_version,actor_id,response_id,occurred_at
            )
            INSERT INTO outbox_events(tenant_id,aggregate_type,aggregate_id,event_type,payload,occurred_at,available_at,next_attempt_at)
            SELECT tenant_id,'BRANCH_KRI_RETURN',return_id,'BRANCH_KRI_RETURN_CHANGED',
                jsonb_build_object('legal_entity_id',legal_entity_id,'actor_id',actor_id,'response_id',response_id,'version',return_version,'action','SUBMIT'),
                occurred_at,occurred_at,occurred_at FROM event
        `, request.SubjectID, request.TenantID, request.LegalEntityID, revision.ID, submission.SubmittedBy, revision.CreatedAt); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(ctx, `UPDATE capture_distribution_recipients SET state='COMPLETED',version=version+1,updated_at=$2 WHERE id=$1::uuid`, recipientID, revision.CreatedAt); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE capture_response_workspaces SET status='COMPLETED',version=version+1,updated_at=$2 WHERE id=$1::uuid`, workspaceID, revision.CreatedAt); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE capture_form_distributions SET status='COMPLETED',version=version+1,updated_at=$2 WHERE id=$1::uuid`, distributionID, revision.CreatedAt)
	return err
}
