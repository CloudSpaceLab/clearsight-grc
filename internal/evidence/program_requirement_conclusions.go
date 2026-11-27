package evidence

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/CloudSpaceLab/clearsight-grc/internal/identity"
	platformid "github.com/CloudSpaceLab/clearsight-grc/internal/platform/id"
)

type RequirementConclusion struct {
	ID            string    `json:"id"`
	RequirementID string    `json:"requirement_id"`
	RequestID     string    `json:"request_id"`
	SubmissionID  string    `json:"submission_id"`
	ReviewID      string    `json:"review_id"`
	ReviewedBy    string    `json:"reviewed_by"`
	Conclusion    string    `json:"conclusion"`
	Rationale     string    `json:"rationale"`
	CreatedAt     time.Time `json:"created_at"`
}

type RequirementConclusionSource struct {
	InPostureScope     bool                   `json:"in_posture_scope"`
	HasPriorConclusion bool                   `json:"has_prior_conclusion"`
	RequirementID      string                 `json:"requirement_id"`
	RequirementVersion int64                  `json:"requirement_version"`
	Expectation        string                 `json:"expectation"`
	GroupID            string                 `json:"group_id"`
	RequestID          string                 `json:"request_id"`
	SubmissionID       string                 `json:"submission_id"`
	ReviewID           string                 `json:"review_id"`
	CanRecord          bool                   `json:"can_record"`
	Saved              *RequirementConclusion `json:"saved,omitempty"`
}

type RecordRequirementConclusionInput struct {
	RequirementVersion int64  `json:"requirement_version"`
	SubmissionID       string `json:"submission_id"`
	ReviewID           string `json:"review_id"`
	Conclusion         string `json:"conclusion"`
	Rationale          string `json:"rationale"`
}

type requirementConclusionStore interface {
	RequirementConclusionSources(context.Context, identity.Actor, string) ([]RequirementConclusionSource, error)
	InsertRequirementConclusion(context.Context, identity.Actor, string, string, RecordRequirementConclusionInput, RequirementConclusion) (RequirementConclusion, error)
}

func (s *Service) RequirementConclusions(ctx context.Context, programID string) ([]RequirementConclusionSource, error) {
	actor, err := identity.Require(ctx)
	if err != nil {
		return nil, ErrRecipientMismatch
	}
	store, ok := s.repo.(requirementConclusionStore)
	if !ok {
		return nil, ErrNotFound
	}
	return store.RequirementConclusionSources(ctx, actor, programID)
}

func (s *Service) RecordRequirementConclusion(ctx context.Context, programID, requirementID string, input RecordRequirementConclusionInput) (RequirementConclusion, error) {
	actor, err := identity.Require(ctx)
	if err != nil {
		return RequirementConclusion{}, ErrRecipientMismatch
	}
	if !validRequirementConclusion(&input) {
		return RequirementConclusion{}, ErrDraftInvalid
	}
	store, ok := s.repo.(requirementConclusionStore)
	if !ok {
		return RequirementConclusion{}, ErrNotFound
	}
	id, err := platformid.NewUUIDv7()
	if err != nil {
		return RequirementConclusion{}, err
	}
	value := RequirementConclusion{
		ID: id, RequirementID: requirementID, ReviewedBy: actor.PrincipalID,
		Conclusion: input.Conclusion, Rationale: input.Rationale, CreatedAt: s.now().UTC(),
	}
	return store.InsertRequirementConclusion(ctx, actor, programID, requirementID, input, value)
}

func validRequirementConclusion(input *RecordRequirementConclusionInput) bool {
	input.Rationale = strings.TrimSpace(input.Rationale)
	length := utf8.RuneCountInString(input.Rationale)
	return input.RequirementVersion > 0 && input.SubmissionID != "" && input.ReviewID != "" &&
		length >= 10 && length <= 2000 &&
		(input.Conclusion == "SATISFIED" || input.Conclusion == "PARTIALLY_SATISFIED" || input.Conclusion == "NOT_SATISFIED")
}
