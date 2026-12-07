//go:build postgres

package evidence

import (
	"context"
	"errors"

	"github.com/CloudSpaceLab/clearsight-grc/internal/formcontract"
	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/id"
	"github.com/jackc/pgx/v5"
)

// Finalize only the distribution already bound to this exact RCSA cycle and
// assigned to the authenticated submitter. All updates share the evidence
// submission transaction so completion cannot get ahead of the saved response.
func finalizeInternalRCSAResponse(ctx context.Context, tx pgx.Tx, request Request, submission Submission) error {
	var distributionID, workspaceID, recipientID string
	err := tx.QueryRow(ctx, `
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
		FOR UPDATE OF c,d,w,r`, request.SubjectID, request.TenantID, request.LegalEntityID, submission.SubmittedBy, request.ID).
		Scan(&distributionID, &workspaceID, &recipientID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrWorkspaceUnavailable
	}
	if err != nil {
		return err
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
	if _, err = tx.Exec(ctx, `UPDATE capture_distribution_recipients SET state='COMPLETED',version=version+1,updated_at=$2 WHERE id=$1::uuid`, recipientID, revision.CreatedAt); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE capture_response_workspaces SET status='COMPLETED',version=version+1,updated_at=$2 WHERE id=$1::uuid`, workspaceID, revision.CreatedAt); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE capture_form_distributions SET status='COMPLETED',version=version+1,updated_at=$2 WHERE id=$1::uuid`, distributionID, revision.CreatedAt)
	return err
}
