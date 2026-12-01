package evidence

import (
	"context"
	"encoding/json"
	"github.com/CloudSpaceLab/clearsight-grc/internal/formcontract"
	"github.com/CloudSpaceLab/clearsight-grc/internal/identity"
	"time"
)

type OfflineReturn struct {
	ID             string               `json:"id"`
	DistributionID string               `json:"distribution_id"`
	RecipientID    string               `json:"recipient_id"`
	FormRevision   int64                `json:"form_revision"`
	RecipientName  string               `json:"recipient_name"`
	CoordinatorID  string               `json:"coordinator_id"`
	Fields         []formcontract.Field `json:"fields"`
	Deadline       time.Time            `json:"deadline"`
	State          string               `json:"state"`
	Version        int64                `json:"version"`
	Response       json.RawMessage      `json:"response,omitempty"`
	SHA256         string               `json:"sha256,omitempty"`
	ReceivedAt     *time.Time           `json:"received_at,omitempty"`
	SubmittedAt    *time.Time           `json:"submitted_at,omitempty"`
	RevisionID     string               `json:"revision_id,omitempty"`
}
type OfflineReturnInput struct {
	TenantID        string          `json:"tenant_id,omitempty"`
	LegalEntityID   string          `json:"legal_entity_id,omitempty"`
	Action          string          `json:"action"`
	RecipientID     string          `json:"recipient_id"`
	ID              string          `json:"id"`
	ExpectedVersion int64           `json:"expected_version"`
	Response        json.RawMessage `json:"response,omitempty"`
}
type OfflineResponse struct {
	PackageID    string                              `json:"package_id"`
	RecipientID  string                              `json:"recipient_id"`
	FormRevision int64                               `json:"form_revision"`
	Answers      map[string]formcontract.AnswerValue `json:"answers"`
	Confirmation struct {
		Name         string    `json:"name"`
		Acknowledged bool      `json:"acknowledged"`
		SubmittedAt  time.Time `json:"submitted_at"`
	} `json:"confirmation"`
}
type offlineReturnStore interface {
	OfflineReturns(context.Context, identity.Actor, string, *OfflineReturnInput) ([]OfflineReturn, error)
}

func (s *DistributionService) OfflineReturns(ctx context.Context, distribution string, input *OfflineReturnInput) ([]OfflineReturn, error) {
	actor, err := identity.Require(ctx)
	if err != nil {
		return nil, ErrRecipientMismatch
	}
	bundle, err := s.Get(ctx, actor.TenantID, actor.LegalEntityID, distribution)
	if err != nil {
		return nil, err
	}
	// Distribution creation assigns the accountable coordinator. A copied link
	// cannot confer receipt or submission authority.
	if input != nil && bundle.Distribution.CreatedBy != actor.PrincipalID {
		return nil, ErrRecipientMismatch
	}
	store, ok := s.store.(offlineReturnStore)
	if !ok {
		return nil, ErrWorkspaceUnavailable
	}
	return store.OfflineReturns(ctx, actor, distribution, input)
}
