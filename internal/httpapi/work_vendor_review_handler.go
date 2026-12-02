package httpapi

import (
	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/httpx"
	"github.com/CloudSpaceLab/clearsight-grc/internal/thirdparty"
	"net/http"
)

func (a *API) actorVendorReviews(w http.ResponseWriter, r *http.Request) {
	actor, ok := verifiedWorkActor(w, r)
	if !ok {
		return
	}
	service, ok := a.vendorWorkService(w)
	if !ok {
		return
	}
	var cursor string
	for name, values := range r.URL.Query() {
		if name == "tenant_id" && len(values) == 1 && values[0] == actor.TenantID {
			continue
		}
		if name != "cursor" || len(values) != 1 || len(values[0]) > 2048 {
			httpx.WriteError(w, http.StatusBadRequest, "review_filter_invalid", "Reload supplier reviews.")
			return
		}
		cursor = values[0]
	}
	vendorActor, err := thirdPartyActor(r)
	if err != nil {
		httpx.WriteError(w, http.StatusForbidden, "work_scope_required", "Your work scope could not be verified.")
		return
	}
	page, err := service.List(r.Context(), vendorActor, thirdparty.VendorWorkListInput{ReviewQueue: true, Cursor: cursor, Limit: 25})
	if err != nil {
		writeVendorWorkError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(page.Items))
	for _, work := range page.Items {
		items = append(items, map[string]any{"id": work.ID, "title": work.Purpose, "version": work.Version,
			"relationship_id": work.RelationshipID, "form_version": work.FormTemplateVersion, "status": work.State, "due_at": work.DueAt})
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": page.NextCursor,
		"scope": map[string]string{"tenant_id": actor.TenantID, "legal_entity_id": actor.LegalEntityID, "principal_id": actor.PrincipalID}})
}

func (a *API) actorVendorAssessmentReviews(w http.ResponseWriter, r *http.Request) {
	a.actorVendorAssessmentQueue(w, r, false)
}
func (a *API) actorVendorCoordination(w http.ResponseWriter, r *http.Request) {
	a.actorVendorAssessmentQueue(w, r, true)
}
func (a *API) actorVendorAssessmentQueue(w http.ResponseWriter, r *http.Request, coordination bool) {
	actor, ok := verifiedWorkActor(w, r)
	if !ok {
		return
	}
	if a.deps.ThirdPartyAssessmentReviews == nil {
		httpx.WriteError(w, http.StatusServiceUnavailable, "vendor_reviews_unavailable", "Vendor assessments are unavailable.")
		return
	}
	cursor := r.URL.Query().Get("cursor")
	if len(cursor) > 2048 {
		httpx.WriteError(w, http.StatusBadRequest, "review_filter_invalid", "Reload vendor assessments.")
		return
	}
	vendorActor, err := thirdPartyActor(r)
	if err != nil {
		httpx.WriteError(w, http.StatusForbidden, "work_scope_required", "Your work scope could not be verified.")
		return
	}
	list := a.deps.ThirdPartyAssessmentReviews.ListQueue
	if coordination {
		list = a.deps.ThirdPartyAssessmentReviews.ListCoordinatorQueue
	}
	page, err := list(r.Context(), vendorActor, cursor)
	if err != nil {
		writeThirdPartyAssessmentError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(page.Items))
	for _, record := range page.Items {
		status := string(record.Status)
		if coordination && record.HandoffSubmissionID == record.SubmissionID && record.CoordinatorReceivedAt != nil {
			status = "RECEIVED"
		}
		items = append(items, map[string]any{"id": record.ID, "title": record.ReviewKind, "version": record.Version,
			"relationship_id": record.RelationshipID, "form_version": record.FormTemplateVersion, "status": status, "due_at": record.ReviewDueAt})
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": page.NextCursor,
		"scope": map[string]string{"tenant_id": actor.TenantID, "legal_entity_id": actor.LegalEntityID, "principal_id": actor.PrincipalID}})
}

func (a *API) vendorCoordinatorHandoff(w http.ResponseWriter, r *http.Request) {
	service, ok := a.assessmentService(w)
	if !ok {
		return
	}
	var input struct {
		TenantID        string `json:"tenant_id,omitempty"`
		LegalEntityID   string `json:"legal_entity_id,omitempty"`
		ExpectedVersion int64  `json:"expected_version"`
		Action          string `json:"action"`
	}
	if err := httpx.DecodeJSON(w, r, &input); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "Reload the supplier response before continuing.")
		return
	}
	record, err := service.CoordinatorHandoff(r.Context(), r.PathValue("id"), input.ExpectedVersion, input.Action)
	if err != nil {
		writeThirdPartyAssessmentError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, record)
}
