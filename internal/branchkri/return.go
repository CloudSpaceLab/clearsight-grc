package branchkri

import (
	"errors"
	"strings"
	"time"
)

type ReturnState string

const (
	ReturnNotStarted      ReturnState = "NOT_STARTED"
	ReturnSubmitted       ReturnState = "SUBMITTED"
	ReturnNeedsCorrection ReturnState = "NEEDS_CORRECTION"
	ReturnAccepted        ReturnState = "ACCEPTED"
)

type ReturnAction string

const (
	StartCorrection   ReturnAction = "START_CORRECTION"
	SubmitReturn      ReturnAction = "SUBMIT"
	RequestCorrection ReturnAction = "REQUEST_CORRECTION"
	AcceptReturn      ReturnAction = "ACCEPT"
)

var (
	ErrReturnAction    = errors.New("branch return action is invalid for its current state")
	ErrReturnForbidden = errors.New("branch return requires the assigned independent actor")
	ErrReturnConflict  = errors.New("branch return changed; reload before trying again")
)

type Return struct {
	ID                 string
	Assignment         Assignment
	DefinitionID       string
	DefinitionVersion  int64
	State              ReturnState
	Version            int64
	AcceptedResponseID string
	CurrentResponseID  string
	DueDate            time.Time
}

// VerifiedResponse comes from the exact V1 form response read, after verifying
// its original subject, identity and published definition.
type VerifiedResponse struct {
	ID                string
	ReturnID          string
	SubmittedBy       string
	DefinitionID      string
	DefinitionVersion int64
	SubmittedAt       time.Time
	Final             bool
}

type ReturnEvent struct {
	ReturnID   string
	Version    int64
	Action     ReturnAction
	ActorID    string
	ResponseID string
	Reason     string
	OccurredAt time.Time
}

type ReturnCommand struct {
	Action             ReturnAction
	ActorID            string
	ExpectedVersion    int64
	ResponseID         string
	Reason             string
	CorrectionDeadline time.Time
}

// Transition returns the new projection and one immutable event. Persist them
// in the same transaction with a version check.
func (r Return) Transition(command ReturnCommand, submitted *VerifiedResponse, now time.Time) (Return, ReturnEvent, error) {
	if command.ExpectedVersion != r.Version {
		return r, ReturnEvent{}, ErrReturnConflict
	}
	if command.ActorID == "" || r.Assignment.RespondentID == r.Assignment.ReviewerID {
		return r, ReturnEvent{}, ErrReturnForbidden
	}
	next := r
	switch command.Action {
	case StartCorrection:
		if command.ActorID != r.Assignment.RespondentID {
			return r, ReturnEvent{}, ErrReturnForbidden
		}
		if r.State != ReturnAccepted || r.CurrentResponseID == "" || len(strings.TrimSpace(command.Reason)) < 10 || len(command.Reason) > 2000 || !command.CorrectionDeadline.After(now) {
			return r, ReturnEvent{}, ErrReturnAction
		}
		next.State = ReturnNeedsCorrection
		next.DueDate = command.CorrectionDeadline
	case SubmitReturn:
		if command.ActorID != r.Assignment.RespondentID {
			return r, ReturnEvent{}, ErrReturnForbidden
		}
		if (r.State != ReturnNotStarted && r.State != ReturnNeedsCorrection) ||
			submitted == nil || submitted.ID == "" || !submitted.Final || submitted.ID != command.ResponseID ||
			submitted.ID == r.CurrentResponseID || submitted.ReturnID != r.ID || submitted.SubmittedBy != command.ActorID ||
			submitted.DefinitionID != r.DefinitionID || submitted.DefinitionVersion != r.DefinitionVersion ||
			submitted.SubmittedAt.IsZero() || submitted.SubmittedAt.After(now) {
			return r, ReturnEvent{}, ErrReturnAction
		}
		next.State, next.CurrentResponseID = ReturnSubmitted, submitted.ID
	case RequestCorrection, AcceptReturn:
		if command.ActorID != r.Assignment.ReviewerID || command.ActorID == r.Assignment.RespondentID {
			return r, ReturnEvent{}, ErrReturnForbidden
		}
		if r.State != ReturnSubmitted || r.CurrentResponseID == "" || r.CurrentResponseID != command.ResponseID ||
			strings.TrimSpace(command.Reason) == "" || len(command.Reason) > 2000 {
			return r, ReturnEvent{}, ErrReturnAction
		}
		next.State = ReturnNeedsCorrection
		if command.Action == AcceptReturn {
			next.State = ReturnAccepted
			next.AcceptedResponseID = r.CurrentResponseID
		}
	default:
		return r, ReturnEvent{}, ErrReturnAction
	}
	next.Version++
	return next, ReturnEvent{ReturnID: r.ID, Version: next.Version, Action: command.Action, ActorID: command.ActorID,
		ResponseID: next.CurrentResponseID, Reason: strings.TrimSpace(command.Reason), OccurredAt: now}, nil
}

func (r Return) Overdue(now time.Time) bool {
	return !r.DueDate.IsZero() && r.State != ReturnAccepted && now.After(r.DueDate)
}
