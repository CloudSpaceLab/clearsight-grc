package httpapi

import (
	"errors"
	"github.com/CloudSpaceLab/clearsight-grc/internal/branchkri"
	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/httpx"
	"net/http"
	"time"
)

func (a *API) startBranchKRICorrection(w http.ResponseWriter, r *http.Request) {
	actor, _, ok := a.riskActorScope(w, r)
	if !ok {
		return
	}
	var input struct {
		BranchID string `json:"organization_scope_id"`
		Version  int64  `json:"expected_version"`
		Reason   string `json:"reason"`
		Deadline string `json:"submission_deadline"`
	}
	if httpx.DecodeJSON(w, r, &input) != nil {
		httpx.WriteError(w, 400, "branch_kri_correction_invalid", "Enter a correction reason and deadline.")
		return
	}
	zone, _ := time.LoadLocation("Africa/Lagos")
	deadline, err := time.ParseInLocation(time.DateOnly, input.Deadline, zone)
	if err != nil {
		httpx.WriteError(w, 400, "branch_kri_correction_invalid", "Choose a valid correction deadline.")
		return
	}
	deadline = deadline.AddDate(0, 0, 1).Add(-time.Microsecond)
	selected, err := a.resolveOrganizationScopeSelection(r.Context(), actor, input.BranchID, false)
	if err != nil || selected.ID != input.BranchID {
		httpx.WriteError(w, 403, "branch_kri_correction_forbidden", "This return is outside your branch access.")
		return
	}
	reader, ok := a.deps.BranchKRI.(branchkri.RegisterReader)
	repo, writes := a.deps.BranchKRI.(branchkri.ReviewRepository)
	if !ok || !writes {
		httpx.WriteError(w, 503, "branch_kri_unavailable", "Return correction is unavailable.")
		return
	}
	scope := branchkri.Scope{TenantID: actor.TenantID, LegalEntityID: actor.LegalEntityID, ActorID: actor.PrincipalID}
	id := r.PathValue("id")
	items, err := reader.ListReturns(r.Context(), scope, selected.ID, id)
	if err != nil || len(items) != 1 || !items[0].CanCorrect {
		httpx.WriteError(w, 403, "branch_kri_correction_forbidden", "Only the assigned owner can start a correction of an accepted return.")
		return
	}
	_, err = repo.Advance(r.Context(), scope, id, branchkri.ReturnCommand{Action: branchkri.StartCorrection, ExpectedVersion: input.Version, Reason: input.Reason, CorrectionDeadline: deadline})
	switch {
	case errors.Is(err, branchkri.ErrReturnConflict), errors.Is(err, branchkri.ErrReturnAction):
		httpx.WriteError(w, 409, "branch_kri_correction_conflict", "Reload the accepted return and check the reason and future deadline.")
	case err != nil:
		httpx.WriteError(w, 500, "branch_kri_correction_failed", "The correction could not be started.")
	default:
		w.WriteHeader(204)
	}
}
