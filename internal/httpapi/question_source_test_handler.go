package httpapi

import (
	"github.com/CloudSpaceLab/clearsight-grc/internal/evidence"
	"net/http"
	"strconv"
	"strings"

	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/httpx"
)

func (a *API) testQuestionSource(w http.ResponseWriter, r *http.Request) {
	forms, ok := a.monitoringService(w)
	if !ok {
		return
	}
	capture, ok := a.evidenceService(w)
	if !ok {
		return
	}
	version, err := strconv.ParseInt(r.PathValue("version"), 10, 64)
	if err != nil || version < 1 {
		httpx.WriteError(w, 400, "invalid_form_version", "Choose a valid form revision.")
		return
	}
	var input struct {
		Answer string `json:"answer"`
	}
	if httpx.DecodeJSON(w, r, &input) != nil || strings.TrimSpace(input.Answer) == "" || len(input.Answer) > 400 {
		httpx.WriteError(w, 422, "invalid_test_answer", "Enter a test answer up to 400 bytes.")
		return
	}
	form, err := forms.GetLibraryForm(r.Context(), r.PathValue("id"), version)
	if err != nil {
		writeFormsError(w, err)
		return
	}
	for _, field := range form.Fields {
		if field.ID == r.PathValue("question_id") && field.ValidationBinding != nil {
			result := capture.TestQuestionSource(r.Context(), field, input.Answer)
			if err := capture.SaveQuestionRun(r.Context(), evidence.QuestionRun{FormID: form.ID, FormName: form.Name, Revision: version, Field: field.ID, Label: field.Label, Result: result}); err != nil {
				httpx.WriteError(w, 503, "run_save_failed", "The check could not be recorded.")
				return
			}
			w.Header().Set("Cache-Control", "private, no-store")
			httpx.WriteJSON(w, 200, result)
			return
		}
	}
	httpx.WriteError(w, 404, "question_source_not_found", "This form revision has no source configured for that question.")
}

func (a *API) listQuestionRuns(w http.ResponseWriter, r *http.Request) {
	capture, ok := a.evidenceService(w)
	if !ok {
		return
	}
	runs, err := capture.ListQuestionRuns(r.Context())
	if err != nil {
		httpx.WriteError(w, 503, "run_history_unavailable", "Check history could not be loaded.")
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	httpx.WriteJSON(w, 200, map[string]any{"items": runs})
}
