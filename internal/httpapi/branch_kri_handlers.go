package httpapi

import (
	"errors"
	"fmt"
	"github.com/CloudSpaceLab/clearsight-grc/internal/evidence"
	"github.com/CloudSpaceLab/clearsight-grc/internal/identity"
	"net/http"
	"time"

	"github.com/CloudSpaceLab/clearsight-grc/internal/authority"
	"github.com/CloudSpaceLab/clearsight-grc/internal/branchkri"
	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/httpx"
)

func (a *API) branchKRIRoutes() []routeSpec {
	return []routeSpec{
		write(http.MethodPost, "/api/v1/branch-kri/returns/{id}/context", a.saveBranchKRIContext, nil),
		write(http.MethodPost, "/api/v1/branch-kri/returns/{id}/capture", a.openBranchKRICapture, bindJSONIdentity(true)),
		read("/api/v1/branch-kri/returns", a.listBranchKRIReturns),
		write(http.MethodPost, "/api/v1/branch-kri/returns/{id}/review", a.reviewBranchKRIReturn, nil),
		write(http.MethodPost, "/api/v1/branch-kri/returns/{id}/correction", a.startBranchKRICorrection, nil),
		material("/api/v1/branch-kri/cycles", "branch-kri.cycle.create", a.createBranchKRICycle, commandPolicy{
			ObjectType: "LEGAL_ENTITY", Responsibility: authority.ResponsibilityOwner,
			Materiality: 3, BindLegalEntity: true, ActorField: noActorField,
		}),
	}
}

func (a *API) createBranchKRICycle(w http.ResponseWriter, r *http.Request) {
	actor, _, ok := a.riskActorScope(w, r)
	if !ok {
		return
	}
	if a.deps.BranchKRI == nil {
		httpx.WriteError(w, http.StatusServiceUnavailable, "branch_kri_unavailable", "Reporting cycle creation is unavailable.")
		return
	}
	var request struct {
		branchkri.CycleInput
		TenantID      string `json:"tenant_id,omitempty"`
		LegalEntityID string `json:"legal_entity_id,omitempty"`
	}
	scope := branchkri.Scope{TenantID: actor.TenantID, LegalEntityID: actor.LegalEntityID, ActorID: actor.PrincipalID}
	if err := httpx.DecodeJSON(w, r, &request); err != nil || request.CycleInput.Validate(scope) != nil {
		httpx.WriteError(w, http.StatusBadRequest, "branch_kri_cycle_invalid", "Check the reporting month, deadline, definition and assignments.")
		return
	}
	input := request.CycleInput
	if input.ProgramID != "" {
		if a.deps.Continuity == nil {
			httpx.WriteError(w, 503, "program_unavailable", "Program context could not be verified.")
			return
		}
		value, readErr := a.deps.Continuity.GetProgram(r.Context(), actor.TenantID, input.ProgramID)
		if readErr == nil {
			value, readErr = a.programForActor(r.Context(), value, nil)
		}
		if readErr != nil || value.Program.ID != input.ProgramID || value.Program.LegalEntityID != actor.LegalEntityID || value.Program.Status != "ACTIVE" || value.Program.Version != input.ProgramVersion {
			httpx.WriteError(w, 422, "branch_kri_program_invalid", "Choose an active Program available to your account and reload its current revision.")
			return
		}
		input.ProgramName = value.Program.Name
	}
	for _, assignment := range input.Assignments {
		for _, id := range []string{actor.PrincipalID, assignment.RespondentID, assignment.ReviewerID} {
			participant := actor
			participant.PrincipalID = id
			selected, err := a.resolveOrganizationScopeSelection(r.Context(), participant, assignment.BranchID, false)
			if err == nil && selected.ID == assignment.BranchID {
				continue
			}
			if err == nil {
				err = errOrganizationScopeForbidden
			}
			writeOrganizationScopeRequestError(w, err, "The cycle creator, return owner and reviewer need access to the reporting branch.")
			return
		}
	}
	cycle, err := a.deps.BranchKRI.Create(r.Context(), scope, input)
	switch {
	case errors.Is(err, branchkri.ErrDuplicate):
		httpx.WriteError(w, http.StatusConflict, "branch_kri_duplicate_return", "A return already exists for this branch and month.")
	case errors.Is(err, branchkri.ErrInvalid):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "branch_kri_cycle_invalid", "Choose an active definition and eligible branch assignments.")
	case err != nil:
		httpx.WriteError(w, http.StatusInternalServerError, "branch_kri_create_failed", "The reporting cycle could not be saved.")
	default:
		httpx.WriteJSON(w, http.StatusCreated, cycle)
	}
}

func (a *API) listBranchKRIReturns(w http.ResponseWriter, r *http.Request) {
	actor, _, ok := a.riskActorScope(w, r)
	if !ok {
		return
	}
	reader, ok := a.deps.BranchKRI.(branchkri.RegisterReader)
	if !ok {
		httpx.WriteError(w, http.StatusServiceUnavailable, "branch_kri_unavailable", "Branch returns are unavailable.")
		return
	}
	branch := r.URL.Query().Get("organization_scope_id")
	selected, err := a.resolveOrganizationScopeSelection(r.Context(), actor, branch, false)
	if err != nil || selected.ID == "" {
		if err == nil {
			err = errOrganizationScopeForbidden
		}
		writeOrganizationScopeRequestError(w, err, "Choose a reporting branch available to your account.")
		return
	}
	returnID := r.URL.Query().Get("return_id")
	items, err := reader.ListReturns(r.Context(), branchkri.Scope{TenantID: actor.TenantID, LegalEntityID: actor.LegalEntityID, ActorID: actor.PrincipalID}, selected.ID, returnID)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "branch_kri_read_failed", "Branch returns could not be loaded.")
		return
	}
	if returnID != "" && len(items) != 1 {
		httpx.WriteError(w, http.StatusNotFound, "branch_kri_return_unavailable", "This return is unavailable in the selected branch.")
		return
	}
	if returnID != "" {
		if repo, ok := a.deps.BranchKRI.(branchkri.ReviewRepository); ok {
			history, err := repo.ReviewHistory(r.Context(), branchkri.Scope{TenantID: actor.TenantID, LegalEntityID: actor.LegalEntityID, ActorID: actor.PrincipalID}, selected.ID, returnID)
			if err != nil {
				httpx.WriteError(w, http.StatusInternalServerError, "branch_kri_read_failed", "Return history could not be loaded.")
				return
			}
			items[0].History = history
			if followups, ok := a.deps.BranchKRI.(branchkri.FollowupReader); ok {
				values, readErr := followups.Followups(r.Context(), branchkri.Scope{TenantID: actor.TenantID, LegalEntityID: actor.LegalEntityID, ActorID: actor.PrincipalID}, returnID)
				if readErr != nil {
					httpx.WriteError(w, 500, "branch_kri_followup_read_failed", "Saved follow-ups could not be loaded.")
					return
				}
				items[0].Followups = values
			}

		}
	}
	truncated := len(items) > 100
	if truncated {
		items = items[:100]
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "truncated": truncated})
}

func (a *API) openBranchKRICapture(w http.ResponseWriter, r *http.Request) {
	actor, _, ok := a.riskActorScope(w, r)
	if !ok {
		return
	}
	reader, ok := a.deps.BranchKRI.(branchkri.CaptureReader)
	if !ok || a.deps.FormDistributions == nil {
		httpx.WriteError(w, http.StatusServiceUnavailable, "branch_kri_unavailable", "Branch return capture is unavailable.")
		return
	}
	returnID := r.PathValue("id")
	scope := branchkri.Scope{TenantID: actor.TenantID, LegalEntityID: actor.LegalEntityID, ActorID: actor.PrincipalID}
	capture, err := reader.Capture(r.Context(), scope, returnID)
	if err != nil {
		if errors.Is(err, branchkri.ErrReturnForbidden) {
			httpx.WriteError(w, http.StatusForbidden, "branch_kri_capture_forbidden", "Only the assigned return owner can open this response.")
		} else {
			httpx.WriteError(w, http.StatusServiceUnavailable, "branch_kri_unavailable", "Branch return capture is unavailable.")
		}
		return
	}
	branch, err := a.resolveOrganizationScopeSelection(r.Context(), actor, capture.BranchID, false)
	if err != nil || branch.ID != capture.BranchID {
		if err == nil {
			err = errOrganizationScopeForbidden
		}
		writeOrganizationScopeRequestError(w, err, "This assignment is outside your branch access.")
		return
	}
	if !capture.Deadline.After(time.Now()) {
		httpx.WriteError(w, http.StatusGone, "branch_kri_capture_closed", "The reporting deadline has passed. This return remains overdue; its response window is closed.")
		return
	}
	service := a.deps.FormDistributions
	prepared, err := service.Prepare(r.Context(), evidence.CreateDistributionInput{
		IdempotencyKey: fmt.Sprintf("branch-kri:%s:%d", returnID, capture.ReturnVersion),
		TenantID:       scope.TenantID, LegalEntityID: scope.LegalEntityID, CreatedBy: scope.ActorID,
		FormTemplateID: capture.FormID, FormTemplateVersion: capture.FormVersion,
		SubjectType: "BRANCH_KRI_RETURN", SubjectID: returnID,
		Title: "Branch KRI return", Purpose: "Report branch observations for the selected reporting period.",
		AccessPolicy: evidence.AccessDirectMagicLink, EstimatedMinutes: 10, Deadline: capture.Deadline, RouteExpiresAt: capture.Deadline,
		Recipients: []evidence.DistributionRecipientInput{{Role: evidence.RecipientTo, Type: evidence.RecipientInternalPrincipal, PrincipalID: scope.ActorID}},
	})
	if err != nil {
		writeFormDistributionError(w, err)
		return
	}
	if prepared.Distribution.Status == evidence.DistributionDraft || prepared.Distribution.Status == evidence.DistributionReady {
		prepared, err = service.Open(r.Context(), scope.TenantID, scope.LegalEntityID, prepared.Distribution.ID, prepared.Distribution.Version, scope.ActorID)
		if err != nil {
			writeFormDistributionError(w, err)
			return
		}
	}
	if prepared.Distribution.Status != evidence.DistributionOpen || len(prepared.Recipients) != 1 || prepared.Recipients[0].RequestID == "" {
		httpx.WriteError(w, http.StatusConflict, "branch_kri_capture_unavailable", "This response is no longer open.")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"request_id": prepared.Recipients[0].RequestID, "context": capture.Context, "context_version": capture.ContextVersion})
}

func (a *API) canSubmitBranchKRIResponse(r *http.Request, actor identity.Actor, returnID string) bool {
	reader, ok := a.deps.BranchKRI.(branchkri.CaptureReader)
	if !ok {
		return false
	}
	scope := branchkri.Scope{TenantID: actor.TenantID, LegalEntityID: actor.LegalEntityID, ActorID: actor.PrincipalID}
	capture, err := reader.Capture(r.Context(), scope, returnID)
	if err != nil {
		return false
	}
	selected, err := a.resolveOrganizationScopeSelection(r.Context(), actor, capture.BranchID, false)
	return err == nil && selected.ID == capture.BranchID
}
