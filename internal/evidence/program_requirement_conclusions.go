package evidence

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/CloudSpaceLab/clearsight-grc/internal/formcontract"
	"github.com/CloudSpaceLab/clearsight-grc/internal/identity"
	platformid "github.com/CloudSpaceLab/clearsight-grc/internal/platform/id"
)

var (
	ErrConclusionCoverage   = errors.New("confirm that the reviewed response covers the full requirement")
	ErrConclusionIncomplete = errors.New("one or more questions in this requirement lack a complete answer or verified source")
	ErrConclusionExpired    = errors.New("one or more answers in this requirement are expired or need a fresh observation")
	ErrConclusionArtifact   = errors.New("a supporting file is missing, unverified, or was uploaded by the reviewer")
)

type RequirementConclusion struct {
	RequirementVersion int64     `json:"requirement_version"`
	SubmissionRevision int64     `json:"submission_revision"`
	ReviewVersion      int64     `json:"review_version"`
	ReviewerName       string    `json:"reviewer_name,omitempty"`
	ID                 string    `json:"id"`
	RequirementID      string    `json:"requirement_id"`
	RequestID          string    `json:"request_id"`
	SubmissionID       string    `json:"submission_id"`
	ReviewID           string    `json:"review_id"`
	ReviewedBy         string    `json:"reviewed_by"`
	Conclusion         string    `json:"conclusion"`
	Rationale          string    `json:"rationale"`
	CreatedAt          time.Time `json:"created_at"`
}

type RequirementConclusionSource struct {
	InPostureScope     bool                    `json:"in_posture_scope"`
	HasPriorConclusion bool                    `json:"has_prior_conclusion"`
	RequirementID      string                  `json:"requirement_id"`
	RequirementVersion int64                   `json:"requirement_version"`
	Expectation        string                  `json:"expectation"`
	GroupID            string                  `json:"group_id"`
	RequestID          string                  `json:"request_id"`
	SubmissionID       string                  `json:"submission_id"`
	ReviewID           string                  `json:"review_id"`
	CanRecord          bool                    `json:"can_record"`
	Saved              *RequirementConclusion  `json:"saved,omitempty"`
	History            []RequirementConclusion `json:"history"`
}

type RecordRequirementConclusionInput struct {
	CoverageConfirmed  bool   `json:"coverage_confirmed"`
	RequirementVersion int64  `json:"requirement_version"`
	SubmissionID       string `json:"submission_id"`
	ReviewID           string `json:"review_id"`
	Conclusion         string `json:"conclusion"`
	Rationale          string `json:"rationale"`
}

type verifyConclusionArtifact func(context.Context, Artifact) error

type requirementConclusionStore interface {
	RequirementConclusionSources(context.Context, identity.Actor, string) ([]RequirementConclusionSource, error)
	InsertRequirementConclusion(context.Context, identity.Actor, string, string, RecordRequirementConclusionInput, RequirementConclusion, verifyConclusionArtifact) (RequirementConclusion, error)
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
	return store.InsertRequirementConclusion(ctx, actor, programID, requirementID, input, value, func(ctx context.Context, artifact Artifact) error {
		_, file, err := s.openVerifiedArtifact(ctx, artifact)
		if err != nil {
			return err
		}
		return file.Close()
	})
}

func validRequirementConclusion(input *RecordRequirementConclusionInput) bool {
	input.Rationale = strings.TrimSpace(input.Rationale)
	length := utf8.RuneCountInString(input.Rationale)
	return input.RequirementVersion > 0 && input.SubmissionID != "" && input.ReviewID != "" &&
		length >= 10 && length <= 2000 &&
		(input.Conclusion == "SATISFIED" || input.Conclusion == "PARTIALLY_SATISFIED" || input.Conclusion == "NOT_SATISFIED")
}

func satisfiedEvidence(req Request, sub Submission, group GroupReviewDecision, now time.Time) ([]string, error) {
	contract, err := requestAnswerContract(req)
	if err != nil {
		return nil, ErrConclusionIncomplete
	}
	fields, err := formcontract.VisibleFields(contract, sub.Answers)
	if err != nil || group.Outcome != "REVIEWED" {
		return nil, ErrConclusionIncomplete
	}

	pinned := make(map[string]bool, len(group.ArtifactIDs))
	for _, id := range group.ArtifactIDs {
		pinned[id] = true
	}
	questions := make(map[string]Field, len(req.Fields))
	for _, field := range req.Fields {
		questions[field.ID] = field
	}
	var artifacts []string
	seen := map[string]bool{}
	count := 0
	for _, field := range fields {
		if questions[field.ID].SectionID != group.GroupID {
			continue
		}
		count++
		answer := sub.Answers[field.ID]
		if !answer.Answered() {
			return nil, ErrConclusionIncomplete
		}
		provenance := sub.AnswerProvenance[field.ID]
		if (provenance.ExpiresAt != nil && !provenance.ExpiresAt.After(now)) ||
			(field.AnswerValidityDays > 0 && provenance.ExpiresAt == nil) {
			return nil, ErrConclusionExpired
		}
		if field.Type == formcontract.Type("date") {
			text, _ := answer.ScalarText()
			date, err := time.Parse("2006-01-02", text)
			if err != nil || date.Format("2006-01-02") > now.Format("2006-01-02") {
				return nil, ErrConclusionExpired
			}
		}
		binding := field.ValidationBinding
		if binding != nil {
			current := false
			for _, validation := range provenance.Validations {
				if validation.Mode == BindingUseValidate && validation.BindingID == binding.BindingID &&
					validation.BindingVersion == binding.BindingVersion && validation.State == SourceResolutionCurrent {
					current = true
					break
				}
			}
			if !current {
				return nil, ErrConclusionIncomplete
			}
		}
		if !isFileFieldType(string(field.Type)) {
			continue
		}
		ids, err := answerArtifactIDs(field, answer)
		if err != nil || len(ids) == 0 {
			return nil, ErrConclusionArtifact
		}
		for _, id := range ids {
			if !pinned[id] {
				return nil, ErrConclusionArtifact
			}
			if !seen[id] {
				artifacts = append(artifacts, id)
				seen[id] = true
			}
		}
	}
	if count == 0 {
		return nil, ErrConclusionIncomplete
	}
	return artifacts, nil
}

func eligibleConclusionArtifact(artifact Artifact, reviewer string) bool {
	return artifact.Status == ArtifactAvailable && artifact.CreatedBy != "" && artifact.CreatedBy != reviewer
}
