package httpapi

import (
	"encoding/json"
	"errors"
	"github.com/CloudSpaceLab/clearsight-grc/internal/evidence"
	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/httpx"
	"net/http"
)

func (a *API) offlineFormReturns(w http.ResponseWriter, r *http.Request) {
	service, ok := a.formDistributionService(w)
	if !ok {
		return
	}
	var input *evidence.OfflineReturnInput
	if r.Method == http.MethodPost {
		r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
		input = new(evidence.OfflineReturnInput)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(input); err != nil {
			httpx.WriteError(w, 400, "invalid_return", "Check the response file.")
			return
		}
	}
	values, err := service.OfflineReturns(r.Context(), r.PathValue("id"), input)
	if err != nil {
		status := 422
		if errors.Is(err, evidence.ErrRecipientMismatch) || errors.Is(err, evidence.ErrNotFound) {
			status = 403
		}
		if errors.Is(err, evidence.ErrVersionConflict) {
			status = 409
		}
		httpx.WriteError(w, status, "offline_return_invalid", err.Error())
		return
	}
	secureNoStore(w)
	httpx.WriteJSON(w, 200, map[string]any{"items": values})
}
