package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/CloudSpaceLab/clearsight-grc/internal/branchkri"
	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/httpx"
)

func (a *API) reviewBranchKRIReturn(w http.ResponseWriter, r *http.Request) {
	actor, _, ok := a.riskActorScope(w, r)
	if !ok {
		return
	}
	repo, ok := a.deps.BranchKRI.(branchkri.ReviewRepository)
	reader, reads := a.deps.BranchKRI.(branchkri.RegisterReader)
	if !ok || !reads {
		httpx.WriteError(w, http.StatusServiceUnavailable, "branch_kri_unavailable", "Branch return review is unavailable.")
		return
	}
	var input struct {
		BranchID   string                 `json:"organization_scope_id"`
		Version    int64                  `json:"expected_version"`
		ResponseID string                 `json:"response_id"`
		Decision   branchkri.ReturnAction `json:"decision"`
		Reason     string                 `json:"reason"`
	}
	if err := httpx.DecodeJSON(w, r, &input); err != nil || (input.Decision != branchkri.AcceptReturn && input.Decision != branchkri.RequestCorrection) || len(strings.TrimSpace(input.Reason)) < 15 {
		httpx.WriteError(w, http.StatusBadRequest, "branch_kri_review_invalid", "Choose a decision and enter a rationale of at least 15 characters.")
		return
	}
	selected, err := a.resolveOrganizationScopeSelection(r.Context(), actor, input.BranchID, false)
	if err != nil || selected.ID == "" || selected.ID != input.BranchID {
		if err == nil {
			err = errOrganizationScopeForbidden
		}
		writeOrganizationScopeRequestError(w, err, "This return is outside your branch access.")
		return
	}
	scope := branchkri.Scope{TenantID: actor.TenantID, LegalEntityID: actor.LegalEntityID, ActorID: actor.PrincipalID}
	id := r.PathValue("id")
	items, err := reader.ListReturns(r.Context(), scope, selected.ID, id)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "branch_kri_read_failed", "The branch return could not be loaded.")
		return
	}
	if len(items) != 1 || !items[0].CanReview {
		httpx.WriteError(w, http.StatusForbidden, "branch_kri_review_forbidden", "Only the assigned independent reviewer can review this submission.")
		return
	}
	_, err = repo.Advance(r.Context(), scope, id, branchkri.ReturnCommand{Action: input.Decision, ExpectedVersion: input.Version, ResponseID: input.ResponseID, Reason: input.Reason})
	switch {
	case errors.Is(err, branchkri.ErrReturnForbidden):
		httpx.WriteError(w, http.StatusForbidden, "branch_kri_review_forbidden", "Only the assigned independent reviewer can review this submission.")
	case errors.Is(err, branchkri.ErrReturnConflict), errors.Is(err, branchkri.ErrReturnAction):
		httpx.WriteError(w, http.StatusConflict, "branch_kri_review_conflict", "Reload the return and review its current submission.")
	case err != nil:
		httpx.WriteError(w, http.StatusInternalServerError, "branch_kri_review_failed", "The decision could not be saved.")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
