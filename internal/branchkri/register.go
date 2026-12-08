package branchkri

import (
	"context"
	"encoding/json"
)

type RegisterReader interface {
	ListReturns(context.Context, Scope, string, string) ([]ReturnSummary, error)
}

type Followup struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Status     string `json:"status"`
	QuestionID string `json:"question_id"`
	ResponseID string `json:"response_id"`
}
type FollowupReader interface {
	Followups(context.Context, Scope, string) ([]Followup, error)
}

type ReturnSummary struct {
	ProgramID          string          `json:"program_id,omitempty"`
	ProgramVersion     int64           `json:"program_version,omitempty"`
	ProgramName        string          `json:"program_name,omitempty"`
	Followups          []Followup      `json:"followups,omitempty"`
	AcceptedResponseID string          `json:"accepted_response_id,omitempty"`
	CanCorrect         bool            `json:"can_correct,omitempty"`
	Region             string          `json:"region,omitempty"`
	Directorate        string          `json:"directorate,omitempty"`
	Unavailable        *int            `json:"unavailable,omitempty"`
	NotApplicable      *int            `json:"not_applicable,omitempty"`
	Completed          *int            `json:"completed,omitempty"`
	Expected           *int            `json:"expected,omitempty"`
	Exceptions         *int            `json:"exceptions,omitempty"`
	Definition         json.RawMessage `json:"definition,omitempty"`
	CanReview          bool            `json:"can_review,omitempty"`
	Version            int64           `json:"version"`
	CurrentResponseID  string          `json:"current_response_id,omitempty"`
	History            []ReviewEntry   `json:"history,omitempty"`
	CanCapture         bool            `json:"can_capture,omitempty"`
	ID                 string          `json:"id"`
	CycleID            string          `json:"cycle_id"`
	CycleName          string          `json:"cycle_name"`
	BranchName         string          `json:"branch_name"`
	ReportingMonth     string          `json:"reporting_month"`
	Deadline           string          `json:"deadline"`
	DefinitionName     string          `json:"definition_name"`
	DefinitionVersion  int64           `json:"definition_version"`
	RespondentName     string          `json:"respondent_name"`
	ReviewerName       string          `json:"reviewer_name"`
	State              ReturnState     `json:"state"`
}
