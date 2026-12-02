package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/CloudSpaceLab/clearsight-grc/internal/authority"
	"github.com/CloudSpaceLab/clearsight-grc/internal/monitoring"
	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/httpx"
)

type workReviewItem struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	Title        string `json:"title"`
	Status       string `json:"status"`
	Version      int64  `json:"version"`
	ProgramID    string `json:"program_id,omitempty"`
	EditionID    string `json:"edition_id,omitempty"`
	TemplateCode string `json:"template_code,omitempty"`
	SubmissionID string `json:"submission_id,omitempty"`
	FormVersion  int64  `json:"form_version,omitempty"`
}

func (a *API) actorFormReviews(w http.ResponseWriter, r *http.Request) {
	actor, ok := verifiedWorkActor(w, r)
	if !ok {
		return
	}
	if a.deps.Monitoring == nil || a.deps.Authority == nil {
		httpx.WriteError(w, http.StatusServiceUnavailable, "form_reviews_unavailable", "Form reviews are unavailable.")
		return
	}
	filter := monitoring.FormLibraryFilter{Status: monitoring.LifecyclePendingApproval, Limit: 25}
	for name, values := range r.URL.Query() {
		if name == "tenant_id" && len(values) == 1 && values[0] == actor.TenantID {
			continue
		}
		if name != "cursor" || len(values) != 1 || len(values[0]) > 2048 {
			httpx.WriteError(w, http.StatusBadRequest, "review_filter_invalid", "Reload form reviews.")
			return
		}
		filter.Cursor = values[0]
	}
	page, err := a.deps.Monitoring.ListFormLibrary(r.Context(), filter)
	if err != nil {
		writeFormsError(w, err)
		return
	}

	now := time.Now().UTC()
	inputs := make([]authority.ResolveInput, 0, len(page.Items))
	for _, item := range page.Items {
		form := item.Template
		if form.TenantID != actor.TenantID || form.LegalEntityID != actor.LegalEntityID || form.Status != filter.Status {
			httpx.WriteError(w, http.StatusServiceUnavailable, "form_reviews_unavailable", "Form reviews are unavailable.")
			return
		}
		inputs = append(inputs, authority.ResolveInput{
			TenantID: actor.TenantID, LegalEntityID: actor.LegalEntityID, ObjectType: "FORM_TEMPLATE", ObjectID: form.ID,
			Responsibility: authority.ResponsibilityReviewer, DecisionType: "forms.template.transition", Materiality: 3, At: now,
		})
	}
	outcomes, err := resolveFormLibraryAuthority(r.Context(), a.deps.Authority, inputs)
	if err != nil || len(outcomes) != len(inputs) {
		httpx.WriteError(w, http.StatusServiceUnavailable, "form_reviews_unavailable", "Form reviews are unavailable.")
		return
	}
	items := make([]workReviewItem, 0, len(outcomes))
	for i, outcome := range outcomes {
		if errors.Is(outcome.Err, authority.ErrNoRoute) {
			continue
		}
		if outcome.Err != nil {
			httpx.WriteError(w, http.StatusServiceUnavailable, "form_reviews_unavailable", "Form reviews are unavailable.")
			return
		}
		form := page.Items[i].Template
		if form.SubmittedBy != actor.PrincipalID && outcome.Resolution.AllowsPrincipal(actor.PrincipalID) {
			items = append(items, workReviewItem{ID: form.ID, Kind: "FORM_APPROVAL", Title: form.Name, Status: string(form.Status), Version: form.Version})
		}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"items": items, "next_cursor": page.NextCursor,
		"scope": map[string]string{"tenant_id": actor.TenantID, "legal_entity_id": actor.LegalEntityID, "principal_id": actor.PrincipalID},
	})
}
