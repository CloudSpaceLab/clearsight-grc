package httpapi

import (
	"errors"
	"net/http"

	"github.com/CloudSpaceLab/clearsight-grc/internal/authority"
	"github.com/CloudSpaceLab/clearsight-grc/internal/evidence"
	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/httpx"
)

const requirementConclusionCommand = "program.requirement.conclusion.record"

func (a *API) listRequirementConclusions(w http.ResponseWriter, r *http.Request) {
	service, ok := a.evidenceService(w)
	if !ok {
		return
	}
	actor, aggregate, err := a.bindMonitoringProgram(r, r.PathValue("id"))
	if err != nil {
		writeMonitoringScopeError(w, err)
		return
	}
	if _, err = a.programForActor(r.Context(), aggregate, nil); err != nil {
		httpx.WriteError(w, 404, "not_found", "Program not found.")
		return
	}
	items, err := service.RequirementConclusions(r.Context(), aggregate.Program.ID)
	if writeAssessmentResponseError(w, err) {
		return
	}
	canRecord := a.requireMonitoringResponsibility(r.Context(), actor.TenantID, aggregate.Program,
		"PROGRAM", aggregate.Program.ID, authority.ResponsibilityAuthorizer,
		aggregate.Program.AuthorityPrincipalID, requirementConclusionCommand, 3) == nil
	for i := range items {
		items[i].CanRecord = items[i].CanRecord && canRecord
	}
	w.Header().Set("Cache-Control", "private, no-store")
	program := aggregate.Program
	postureAvailable := program.Status == "ACTIVE" &&
		(actor.PrincipalID == program.OwnerPrincipalID || actor.PrincipalID == program.AuthorityPrincipalID)
	httpx.WriteJSON(w, 200, map[string]any{"items": items, "posture_available": postureAvailable})
}

func (a *API) recordRequirementConclusion(w http.ResponseWriter, r *http.Request) {
	service, ok := a.evidenceService(w)
	if !ok {
		return
	}
	actor, aggregate, err := a.bindMonitoringProgram(r, r.PathValue("id"))
	if err != nil {
		writeMonitoringScopeError(w, err)
		return
	}
	if err = a.requireMonitoringResponsibility(r.Context(), actor.TenantID, aggregate.Program,
		"PROGRAM", aggregate.Program.ID, authority.ResponsibilityAuthorizer,
		aggregate.Program.AuthorityPrincipalID, requirementConclusionCommand, 3); err != nil {
		httpx.WriteError(w, 403, "review_forbidden", "The assigned independent Program reviewer must record this conclusion.")
		return
	}
	var input struct {
		TenantID      string `json:"tenant_id,omitempty"`
		LegalEntityID string `json:"legal_entity_id,omitempty"`
		evidence.RecordRequirementConclusionInput
	}
	if err = httpx.DecodeJSON(w, r, &input); err != nil {
		httpx.WriteError(w, 400, "invalid_request", "Choose a conclusion and give a rationale.")
		return
	}
	value, err := service.RecordRequirementConclusion(r.Context(), aggregate.Program.ID, r.PathValue("requirement_id"), input.RecordRequirementConclusionInput)
	if errors.Is(err, evidence.ErrConclusionCoverage) || errors.Is(err, evidence.ErrConclusionIncomplete) ||
		errors.Is(err, evidence.ErrConclusionExpired) || errors.Is(err, evidence.ErrConclusionArtifact) {
		httpx.WriteError(w, 422, "insufficient_conclusion_evidence", "Satisfied could not be recorded: "+err.Error()+".")
		return
	}
	if writeAssessmentResponseError(w, err) {
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	httpx.WriteJSON(w, 200, value)
}
