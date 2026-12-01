package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/CloudSpaceLab/clearsight-grc/internal/documentimport"
	"github.com/CloudSpaceLab/clearsight-grc/internal/evidence"
	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/httpx"
)

func (a *API) reviewInternalResponseWorkbook(w http.ResponseWriter, r *http.Request) {
	service, ok := a.evidenceService(w)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, documentimport.MaxResponseWorkbookBytes+65536)
	if err := r.ParseMultipartForm(documentimport.MaxResponseWorkbookBytes + 65536); err != nil {
		httpx.WriteError(w, 400, "invalid_workbook", "Choose an .xlsx workbook of up to 2 MB.")
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, header, err := r.FormFile("workbook")
	if err != nil {
		httpx.WriteError(w, 400, "missing_workbook", "Choose an .xlsx workbook.")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, documentimport.MaxResponseWorkbookBytes+1))
	if err != nil || len(data) > documentimport.MaxResponseWorkbookBytes {
		httpx.WriteError(w, 400, "invalid_workbook", "Choose an .xlsx workbook of up to 2 MB.")
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	id := r.PathValue("id")
	if raw := r.FormValue("confirm"); raw != "" {
		var input evidence.ConfirmWorkbookImport
		if err := json.Unmarshal([]byte(raw), &input); err != nil {
			httpx.WriteError(w, 400, "invalid_mapping", "Check the selected workbook cells.")
			return
		}
		value, err := service.ApplyInternalWorkbook(r.Context(), id, header.Filename, data, input, documentimport.ResponseWorkbookRows)
		if writeWorkbookMappingError(w, err) {
			return
		}
		httpx.WriteJSON(w, 200, value)
		return
	}
	value, err := service.PreviewInternalWorkbook(r.Context(), id, data, documentimport.ResponseWorkbookRows)
	if writeWorkbookMappingError(w, err) {
		return
	}
	httpx.WriteJSON(w, 200, value)
}

func writeWorkbookMappingError(w http.ResponseWriter, err error) bool {
	if errors.Is(err, evidence.ErrWorkbookMapping) {
		httpx.WriteError(w, 422, "invalid_mapping", err.Error())
		return true
	}
	return writeAssessmentResponseError(w, err)
}
