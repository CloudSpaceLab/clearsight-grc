package branchkri

import (
	"context"
	"encoding/json"
	"strings"
	"time"
)

type DocumentReference struct {
	SourceType         string `json:"source_type,omitempty"`
	SourceID           string `json:"source_id,omitempty"`
	SubmissionID       string `json:"submission_id"`
	FieldID            string `json:"field_id"`
	ArtifactID         string `json:"artifact_id"`
	ResponseRevisionID string `json:"response_revision_id"`
	FileName           string `json:"file_name"`
	SHA256             string `json:"sha256"`
}
type ExceptionDetail struct {
	Document   *DocumentReference `json:"document,omitempty"`
	Context    string             `json:"context,omitempty"`
	Summary    string             `json:"summary"`
	Impact     string             `json:"impact"`
	Owner      string             `json:"owner"`
	Due        string             `json:"due"`
	Action     string             `json:"action"`
	Evidence   string             `json:"evidence"`
	OccurredOn string             `json:"occurred_on"`
}
type ReturnContext struct {
	Sources map[string]string          `json:"sources,omitempty"`
	Source  string                     `json:"source"`
	Remarks string                     `json:"remarks"`
	Details map[string]ExceptionDetail `json:"details"`
}
type ContextRepository interface {
	SaveContext(context.Context, Scope, string, int64, ReturnContext) (int64, error)
}

func (c ReturnContext) Validate() error {
	if len(c.Source) > 1000 || len(c.Remarks) > 4000 || len(c.Details) > 100 || len(c.Sources) > 100 {
		return ErrReturnAction
	}
	for id, source := range c.Sources {
		if strings.TrimSpace(id) == "" || len(id) > 80 || len(source) > 1000 {
			return ErrReturnAction
		}
	}
	for id, d := range c.Details {
		if d.Document != nil && (len(d.Document.SourceType) > 40 || len(d.Document.SourceID) > 80 || len(d.Document.SubmissionID) > 80 || len(d.Document.FieldID) > 80 || len(d.Document.ArtifactID) > 80 || len(d.Document.ResponseRevisionID) > 80 || len(d.Document.FileName) > 500 || len(d.Document.SHA256) > 64) {
			return ErrReturnAction
		}
		if strings.TrimSpace(id) == "" || len(id) > 80 || len(d.Summary) > 2000 || len(d.Impact) > 2000 ||
			len(d.Owner) > 240 || len(d.Action) > 2000 || len(d.Evidence) > 1000 || len(d.Context) > 4000 {
			return ErrReturnAction
		}
		for _, date := range []string{d.Due, d.OccurredOn} {
			if date != "" {
				if _, err := time.Parse(time.DateOnly, date); err != nil {
					return ErrReturnAction
				}
			}
		}
	}
	return nil
}
func encodeContext(c ReturnContext) ([]byte, error) { return json.Marshal(c) }
