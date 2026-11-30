//go:build postgres

package evidence

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/CloudSpaceLab/clearsight-grc/internal/identity"
	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/id"
	"github.com/jackc/pgx/v5"
	"io"
	"strings"
	"time"
)

func (s *PostgresDistributionStore) OfflineReturns(ctx context.Context, actor identity.Actor, distribution string, input *OfflineReturnInput) ([]OfflineReturn, error) {
	tx, err := s.repo.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	var owner, status string
	var revision int64
	var deadline, routeExpiry time.Time
	err = tx.QueryRow(ctx, "SELECT created_by::text,status,form_template_version,deadline,route_expires_at FROM capture_form_distributions WHERE id=$1::uuid AND tenant_id=$2::uuid AND legal_entity_id=$3::uuid FOR UPDATE", distribution, actor.TenantID, actor.LegalEntityID).Scan(&owner, &status, &revision, &deadline, &routeExpiry)
	if err != nil {
		return nil, ErrNotFound
	}
	now := s.now().UTC()
	if input != nil {
		if owner != actor.PrincipalID {
			return nil, ErrRecipientMismatch
		}
		if status != "OPEN" || !deadline.After(now) || !routeExpiry.After(now) {
			return nil, ErrRequestClosed
		}
		switch input.Action {
		case "issue":
			var requestID string
			err = tx.QueryRow(ctx, "SELECT request_id::text FROM capture_distribution_recipients WHERE id=$1::uuid AND distribution_id=$2::uuid AND recipient_type='EXTERNAL_AUDIENCE' AND role='TO' AND state NOT IN ('REVOKED','COMPLETED')", input.RecipientID, distribution).Scan(&requestID)
			if err != nil {
				return nil, ErrRecipientMismatch
			}
			packageID, e := id.NewUUIDv7()
			if e != nil {
				return nil, e
			}
			_, err = tx.Exec(ctx, "INSERT INTO capture_offline_returns(id,tenant_id,legal_entity_id,distribution_id,recipient_id,request_id,coordinator_id,form_revision,state) VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6::uuid,$7::uuid,$8,'ISSUED') ON CONFLICT(distribution_id,recipient_id) DO NOTHING", packageID, actor.TenantID, actor.LegalEntityID, distribution, input.RecipientID, requestID, actor.PrincipalID, revision)
			if err != nil {
				return nil, err
			}
		case "receive", "submit":
			var requestID, state, recipient, coordinator string
			var version int64
			var raw []byte
			err = tx.QueryRow(ctx, "SELECT request_id::text,state,recipient_id::text,coordinator_id::text,version,response FROM capture_offline_returns WHERE id=$1::uuid AND distribution_id=$2::uuid AND tenant_id=$3::uuid FOR UPDATE", input.ID, distribution, actor.TenantID).Scan(&requestID, &state, &recipient, &coordinator, &version, &raw)
			if err != nil {
				return nil, ErrNotFound
			}
			if coordinator != actor.PrincipalID {
				return nil, ErrRecipientMismatch
			}
			if version != input.ExpectedVersion {
				return nil, ErrVersionConflict
			}
			request, err := scanRequest(tx.QueryRow(ctx, requestSelect+" WHERE er.id=$1::uuid AND er.tenant_id=$2::uuid FOR UPDATE OF er", requestID, actor.TenantID))
			if err != nil {
				return nil, err
			}
			var recipientName, recipientState string
			err = tx.QueryRow(ctx, "SELECT contact_label,state FROM capture_distribution_recipients WHERE id=$1::uuid AND distribution_id=$2::uuid FOR UPDATE", recipient, distribution).Scan(&recipientName, &recipientState)
			if err != nil || recipientState == "REVOKED" || recipientState == "COMPLETED" {
				return nil, ErrRecipientMismatch
			}
			if input.Action == "receive" {
				if state != "ISSUED" {
					return nil, ErrVersionConflict
				}
				raw = input.Response
			} else if state != "RECEIVED" {
				return nil, ErrVersionConflict
			}
			response, err := validateOfflineResponse(raw, input.ID, recipient, revision, recipientName, now)
			if err != nil {
				return nil, err
			}
			if err = validateWorkspaceAnswerSet(ctx, s.repo, request, response.Answers, true, func(ctx context.Context, tenant, requestID, artifact string) (Artifact, error) {
				return s.repo.GetArtifact(ctx, tenant, requestID, artifact)
			}, now); err != nil {
				return nil, err
			}
			if input.Action == "receive" {
				digest := sha256.Sum256(raw)
				_, err = tx.Exec(ctx, "UPDATE capture_offline_returns SET state='RECEIVED',version=version+1,response=$2::jsonb,response_sha256=$3,received_at=$4 WHERE id=$1::uuid", input.ID, string(raw), hex.EncodeToString(digest[:]), now)
			} else {
				err = s.submitOfflineReturn(ctx, tx, actor, distribution, input.ID, recipient, request, response, now)
			}
			if err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("choose issue, receive or submit")
		}
	}
	rows, err := tx.Query(ctx, "SELECT o.id::text,o.recipient_id::text,o.coordinator_id::text,o.form_revision,o.state,o.version,o.response,COALESCE(o.response_sha256,''),o.received_at,o.submitted_at,COALESCE(o.revision_id::text,''),COALESCE(r.contact_label,''),er.fields FROM capture_offline_returns o JOIN capture_distribution_recipients r ON r.id=o.recipient_id JOIN capture_requests er ON er.id=o.request_id WHERE o.distribution_id=$1::uuid AND o.tenant_id=$2::uuid AND o.legal_entity_id=$3::uuid ORDER BY o.id", distribution, actor.TenantID, actor.LegalEntityID)
	if err != nil {
		return nil, err
	}
	result := []OfflineReturn{}
	for rows.Next() {
		var v OfflineReturn
		var fields []byte
		v.DistributionID = distribution
		v.Deadline = deadline
		if err = rows.Scan(&v.ID, &v.RecipientID, &v.CoordinatorID, &v.FormRevision, &v.State, &v.Version, &v.Response, &v.SHA256, &v.ReceivedAt, &v.SubmittedAt, &v.RevisionID, &v.RecipientName, &fields); err != nil {
			rows.Close()
			return nil, err
		}
		if err = json.Unmarshal(fields, &v.Fields); err != nil {
			rows.Close()
			return nil, err
		}
		result = append(result, v)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}
func validateOfflineResponse(raw []byte, packageID, recipient string, revision int64, name string, now time.Time) (OfflineResponse, error) {
	var value OfflineResponse
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if len(raw) == 0 || len(raw) > 2<<20 {
		return value, fmt.Errorf("choose a response file up to 2 MB")
	}
	if err := decoder.Decode(&value); err != nil {
		return value, fmt.Errorf("invalid response file: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return value, fmt.Errorf("choose a single response document")
	}
	if value.PackageID != packageID || value.RecipientID != recipient || value.FormRevision != revision {
		return value, fmt.Errorf("response belongs to another recipient, request or form revision")
	}
	if !value.Confirmation.Acknowledged || strings.TrimSpace(value.Confirmation.Name) == "" || (name != "" && value.Confirmation.Name != name) || value.Confirmation.SubmittedAt.IsZero() || value.Confirmation.SubmittedAt.After(now.Add(time.Minute)) {
		return value, fmt.Errorf("the named recipient must confirm the response and its completion time")
	}
	return value, nil
}
func (s *PostgresDistributionStore) submitOfflineReturn(ctx context.Context, tx pgx.Tx, actor identity.Actor, distribution, packageID, recipient string, request Request, response OfflineResponse, now time.Time) error {
	var workspace, workspaceState string
	var workspaceVersion int64
	err := tx.QueryRow(ctx, "SELECT id::text,status,version FROM capture_response_workspaces WHERE distribution_id=$1::uuid AND tenant_id=$2::uuid FOR UPDATE", distribution, actor.TenantID).Scan(&workspace, &workspaceState, &workspaceVersion)
	if err != nil {
		return err
	}
	var count int
	if err = tx.QueryRow(ctx, "SELECT count(*) FROM capture_response_revisions WHERE workspace_id=$1::uuid", workspace).Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return fmt.Errorf("this workspace already has a submitted response; use its correction workflow")
	}
	if !requestOpenAt(request, now) {
		return ErrRequestClosed
	}
	attestations := []string{}
	for _, field := range request.Fields {
		if field.Type == "attestation" && response.Answers[field.ID].Answered() {
			attestations = append(attestations, field.ID)
		}
	}
	revision, err := buildResponseRevision(request, AssuranceLinkPossession, attestations, response.Answers)
	if err != nil {
		return err
	}
	submissionID, err := id.NewUUIDv7()
	if err != nil {
		return err
	}
	revisionID, err := id.NewUUIDv7()
	if err != nil {
		return err
	}
	revision.ID = revisionID
	revision.TenantID = actor.TenantID
	revision.LegalEntityID = actor.LegalEntityID
	revision.DistributionID = distribution
	revision.WorkspaceID = workspace
	revision.SubmissionID = submissionID
	revision.Revision = 1
	revision.CreatedAt = now
	revision.Current = true
	revision.SignoffSummary["offline_return_id"] = packageID
	revision.SignoffSummary["recipient_id"] = recipient
	revision.SignoffSummary["recipient_name"] = response.Confirmation.Name
	revision.SignoffSummary["recipient_confirmed_at"] = response.Confirmation.SubmittedAt
	revision.SignoffSummary["coordinator_id"] = actor.PrincipalID
	revision.SignoffSummary["capture_method"] = "OFFLINE_RETURN"
	revision.SignoffSummary["identity_verified"] = false
	answers, err := json.Marshal(response.Answers)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "INSERT INTO capture_submissions(id,tenant_id,request_id,submitted_by,channel,answers,answer_provenance,submitted_at,distribution_id) VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,'API',$5::jsonb,'{}'::jsonb,$6,$7::uuid)", submissionID, actor.TenantID, request.ID, actor.PrincipalID, string(answers), now, distribution)
	if err != nil {
		return err
	}
	if err = insertPostgresResponseRevision(ctx, tx, revision, nil); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "UPDATE capture_response_workspaces SET version=version+1,updated_at=$2 WHERE id=$1::uuid", workspace, now)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "UPDATE capture_offline_returns SET state='SUBMITTED',version=version+1,submitted_at=$2,revision_id=$3::uuid WHERE id=$1::uuid", packageID, now, revisionID)
	return err
}
