package evidence

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/CloudSpaceLab/clearsight-grc/internal/formcontract"
)

var ErrWorkbookMapping = errors.New("check the workbook mapping")

type WorkbookCellSource struct {
	Workbook string `json:"workbook"`
	SHA256   string `json:"sha256"`
	Sheet    string `json:"sheet"`
	Cell     string `json:"cell"`
	Value    string `json:"original_value"`
}

type WorkbookRow struct {
	Sheet    string `json:"sheet"`
	Cell     string `json:"cell"`
	Question string `json:"question"`
	Value    string `json:"value"`
	Issue    string `json:"issue,omitempty"`
}

type ReadWorkbookRows func(context.Context, []byte) ([]WorkbookRow, error)

type WorkbookMapping struct {
	WorkbookRow
	FieldID string `json:"field_id,omitempty"`
	Label   string `json:"label,omitempty"`
	answer  formcontract.AnswerValue
}

type WorkbookPreview struct {
	Fingerprint    string            `json:"fingerprint"`
	RequestVersion int64             `json:"request_version"`
	DraftVersion   int64             `json:"draft_version"`
	Rows           []WorkbookMapping `json:"rows"`
}

type ConfirmWorkbookImport struct {
	Fingerprint    string `json:"fingerprint"`
	RequestVersion int64  `json:"request_version"`
	DraftVersion   int64  `json:"draft_version"`
	Rows           []int  `json:"rows"`
}

func (s *Service) PreviewInternalWorkbook(ctx context.Context, requestID string, data []byte, read ReadWorkbookRows) (WorkbookPreview, error) {
	preview, _, err := s.workbookMapping(ctx, requestID, data, read)
	return preview, err
}

func (s *Service) ApplyInternalWorkbook(ctx context.Context, requestID, filename string, data []byte, input ConfirmWorkbookImport, read ReadWorkbookRows) (ResponseDraft, error) {
	preview, draft, err := s.workbookMapping(ctx, requestID, data, read)
	if err != nil {
		return ResponseDraft{}, err
	}
	if preview.DraftVersion != input.DraftVersion || preview.RequestVersion != input.RequestVersion || preview.Fingerprint != input.Fingerprint {
		return ResponseDraft{}, ErrVersionConflict
	}
	if len(input.Rows) == 0 || len(input.Rows) > len(preview.Rows) {
		return ResponseDraft{}, fmt.Errorf("%w: select at least one matched response", ErrWorkbookMapping)
	}
	filename = filepath.Base(strings.ReplaceAll(filename, "\\", "/"))
	if filepath.Ext(strings.ToLower(filename)) != ".xlsx" || len(filename) > 240 {
		return ResponseDraft{}, fmt.Errorf("%w: use a named .xlsx workbook", ErrWorkbookMapping)
	}
	sources := make(map[string]WorkbookCellSource, len(input.Rows))
	for _, index := range input.Rows {
		if index < 0 || index >= len(preview.Rows) {
			return ResponseDraft{}, ErrWorkbookMapping
		}
		row := preview.Rows[index]
		if row.FieldID == "" || row.Issue != "" {
			return ResponseDraft{}, fmt.Errorf("%w: a confirmed row is no longer eligible", ErrWorkbookMapping)
		}
		if _, duplicate := sources[row.FieldID]; duplicate {
			return ResponseDraft{}, fmt.Errorf("%w: select only one cell for each question", ErrWorkbookMapping)
		}
		draft.Answers[row.FieldID] = row.answer
		sources[row.FieldID] = WorkbookCellSource{Workbook: filename, SHA256: preview.Fingerprint, Sheet: row.Sheet, Cell: row.Cell, Value: row.Value}
	}
	return s.SaveInternalResponseDraft(ctx, requestID, SaveDraftInput{
		Answers: draft.Answers, PresentationMode: draft.PresentationMode, ExpectedVersion: draft.Version,
		workbookSources: sources, workbookRequestVersion: preview.RequestVersion,
	})
}

func (s *Service) workbookMapping(ctx context.Context, requestID string, data []byte, read ReadWorkbookRows) (WorkbookPreview, ResponseDraft, error) {
	req, _, err := s.internalDraftRequest(ctx, requestID, nil)
	if err != nil {
		return WorkbookPreview{}, ResponseDraft{}, err
	}
	if req.SubjectType != "PROGRAM" || req.Origin.Type != "FRAMEWORK_ASSESSMENT" || req.AudienceType != "INTERNAL" {
		return WorkbookPreview{}, ResponseDraft{}, ErrNotFound
	}
	draft, err := s.GetInternalAssessmentDraft(ctx, req.ID, nil)
	if err != nil {
		return WorkbookPreview{}, ResponseDraft{}, err
	}
	rows, err := read(ctx, data)
	if err != nil {
		return WorkbookPreview{}, ResponseDraft{}, fmt.Errorf("%w: %v", ErrWorkbookMapping, err)
	}
	contract, err := requestAnswerContract(req)
	if err != nil {
		return WorkbookPreview{}, ResponseDraft{}, err
	}
	visible, err := formcontract.VisibleFields(contract, draft.Answers)
	if err != nil {
		return WorkbookPreview{}, ResponseDraft{}, err
	}
	fields := make(map[string][]formcontract.Field, len(visible)*2)
	for _, field := range visible {
		id, label := workbookQuestionKey(field.ID), workbookQuestionKey(field.Label)
		fields[id] = append(fields[id], field)
		if id != label {
			fields[label] = append(fields[label], field)
		}
	}
	mappings := make([]WorkbookMapping, 0, len(rows))
	for _, row := range rows {
		mapping := WorkbookMapping{WorkbookRow: row}
		matches := fields[workbookQuestionKey(row.Question)]
		if len(matches) == 1 {
			mapping.FieldID, mapping.Label = matches[0].ID, matches[0].Label
		}
		switch {
		case row.Issue != "":
		case strings.TrimSpace(row.Value) == "":
			mapping.Issue = "Blank answer"
		case len(matches) == 0:
			mapping.Issue = "No visible question matches"
		case len(matches) > 1:
			mapping.Issue = "Question label is ambiguous. Use its question ID"
		default:
			field := matches[0]
			answer, supported := workbookAnswer(field, row.Value)
			mapping.answer = answer
			prior := draft.Answers[field.ID]
			if !supported {
				mapping.Issue = "Enter this answer directly in the assessment"
			} else if prior.Answered() && !reflect.DeepEqual(prior, answer) {
				mapping.Issue = "A different answer is already saved"
			} else {
				candidate := cloneAnswerValues(draft.Answers)
				candidate[field.ID] = answer
				if err := s.validateDraftAnswers(ctx, req, candidate); err != nil {
					mapping.Issue = "Value fails this question’s validation"
				}
			}
		}
		mappings = append(mappings, mapping)
	}
	digest := sha256.Sum256(data)
	return WorkbookPreview{Fingerprint: hex.EncodeToString(digest[:]), RequestVersion: req.Version, DraftVersion: draft.Version, Rows: mappings}, draft, nil
}

func workbookQuestionKey(value string) string { return strings.ToLower(strings.TrimSpace(value)) }

func workbookAnswer(field formcontract.Field, value string) (formcontract.AnswerValue, bool) {
	value = strings.TrimSpace(value)
	switch string(field.Type) {
	case "short_text", "long_text", "text", "integer", "decimal", "number", "percentage", "currency",
		"date", "time", "email", "url", "telephone", "yes_no", "single_select", "dropdown", "rating", "linear_scale":
		return formcontract.TextAnswer(value), true
	default:
		return formcontract.AnswerValue{}, false
	}
}
