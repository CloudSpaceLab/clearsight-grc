package branchkri

import (
	"context"
	"errors"
	"strings"
	"time"
)

type Creator interface {
	Create(context.Context, Scope, CycleInput) (Cycle, error)
}

var (
	ErrInvalid   = errors.New("invalid branch reporting cycle")
	ErrDuplicate = errors.New("a return already exists for this branch and month")
)

type Scope struct {
	TenantID      string
	LegalEntityID string
	ActorID       string
}

type Assignment struct {
	Region       string `json:"region,omitempty"`
	Directorate  string `json:"directorate,omitempty"`
	BranchID     string `json:"branch_id"`
	RespondentID string `json:"respondent_id"`
	ReviewerID   string `json:"reviewer_id"`
}

type CycleInput struct {
	ProgramID          string       `json:"program_id,omitempty"`
	ProgramVersion     int64        `json:"program_version,omitempty"`
	ProgramName        string       `json:"-"`
	Name               string       `json:"name"`
	ReportingMonth     string       `json:"reporting_month"`
	SubmissionDeadline string       `json:"submission_deadline"`
	FormID             string       `json:"form_id"`
	FormVersion        int64        `json:"form_version"`
	Assignments        []Assignment `json:"assignments"`
}

type Cycle struct {
	ID        string   `json:"id"`
	ReturnIDs []string `json:"return_ids"`
}

func (input CycleInput) Validate(scope Scope) error {
	month, monthErr := time.Parse("2006-01", input.ReportingMonth)
	deadline, deadlineErr := time.Parse(time.DateOnly, input.SubmissionDeadline)
	if scope.TenantID == "" || scope.LegalEntityID == "" || scope.ActorID == "" ||
		len(strings.TrimSpace(input.Name)) < 3 || len(input.Name) > 240 ||
		monthErr != nil || deadlineErr != nil || deadline.Before(month.AddDate(0, 1, 0)) ||
		input.FormID == "" || input.FormVersion < 1 || len(input.Assignments) < 1 || len(input.Assignments) > 100 {
		return ErrInvalid
	}
	if (input.ProgramID == "" && input.ProgramVersion != 0) || (input.ProgramID != "" && (len(input.ProgramID) != 36 || input.ProgramVersion < 1)) {
		return ErrInvalid
	}
	branches := make(map[string]bool, len(input.Assignments))
	for _, assignment := range input.Assignments {
		if assignment.BranchID == "" || assignment.RespondentID == "" || assignment.ReviewerID == "" ||
			assignment.RespondentID == assignment.ReviewerID || branches[assignment.BranchID] ||
			len(assignment.Region) > 160 || len(assignment.Directorate) > 160 {
			return ErrInvalid
		}
		branches[assignment.BranchID] = true
	}
	return nil
}
