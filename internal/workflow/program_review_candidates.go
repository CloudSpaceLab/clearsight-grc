package workflow

import (
	"context"
	"errors"
)

type ProgramReviewCandidate struct {
	ID, ProgramID, Title, EditionID, SubmissionID, AuthorityID string
	Version, FormVersion                                       int64
}

type programReviewReader interface {
	ProgramReviewCandidates(context.Context, string, string, string, string, string) ([]ProgramReviewCandidate, error)
}

func (s *Service) ProgramReviewCandidates(ctx context.Context, tenant, entity, principal, kind, cursor string) ([]ProgramReviewCandidate, error) {
	if cursor != "" && !validNotificationUUID(cursor) {
		return nil, ErrInvalidWorkCursor
	}
	reader, ok := s.repo.(programReviewReader)
	if !ok {
		return nil, errors.New("Program review storage is unavailable")
	}
	return reader.ProgramReviewCandidates(ctx, tenant, entity, principal, kind, cursor)
}
