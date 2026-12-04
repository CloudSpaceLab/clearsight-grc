package httpapi

import (
	"net/http"

	"github.com/CloudSpaceLab/clearsight-grc/internal/authority"
	"github.com/CloudSpaceLab/clearsight-grc/internal/continuity"
	"github.com/CloudSpaceLab/clearsight-grc/internal/identity"
	"github.com/CloudSpaceLab/clearsight-grc/internal/monitoring"
	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/httpx"
)

func (a *API) controlTestContext(w http.ResponseWriter, r *http.Request) (monitoring.Actor, continuity.Program, continuity.ControlImplementation, bool) {
	actor, aggregate, err := a.bindMonitoringProgram(r, r.PathValue("id"))
	if err != nil {
		writeMonitoringScopeError(w, err)
		return actor, continuity.Program{}, continuity.ControlImplementation{}, false
	}
	program := aggregate.Program
	if _, err = a.programForActor(r.Context(), aggregate, nil); err == nil {
		for _, control := range aggregate.ControlImplementations {
			if control.ID != r.PathValue("control_id") {
				continue
			}
			if actor.PrincipalID == control.OwnerPrincipalID && program.AuthorityPrincipalID != "" && actor.PrincipalID != program.AuthorityPrincipalID {
				return actor, program, control, true
			}
			break
		}
	}
	httpx.WriteError(w, http.StatusNotFound, "control_test_unavailable", "Only the control owner can start a test with an independent Program reviewer.")
	return actor, program, continuity.ControlImplementation{}, false
}

func (a *API) getControlTestSetup(w http.ResponseWriter, r *http.Request) {
	service, ok := a.monitoringService(w)
	if !ok {
		return
	}
	actor, program, _, ok := a.controlTestContext(w, r)
	if !ok {
		return
	}
	form, err := service.ControlTestForm(r.Context(), actor, program.ID)
	if err != nil {
		writeMonitoringError(w, err)
		return
	}
	verifiedActor, _ := identity.Require(r.Context())
	labels := a.exactAssessmentLabels(r.Context(), verifiedActor, program.LegalEntityID, []string{program.AuthorityPrincipalID})
	reviewerName := labels[program.AuthorityPrincipalID]
	if reviewerName == "" && a.deps.Authority != nil {
		resolution, err := a.deps.Authority.Resolve(r.Context(), authority.ResolveInput{
			TenantID: actor.TenantID, LegalEntityID: program.LegalEntityID, ObjectType: "PROGRAM", ObjectID: program.ID,
			Responsibility: authority.ResponsibilityAuthorizer, DecisionType: "program.assessment.review", Materiality: 3,
		})
		if err == nil {
			for _, principal := range append(resolution.CandidatePrincipals, resolution.Principal) {
				if principal.ID == program.AuthorityPrincipalID {
					reviewerName = principal.DisplayName
					break
				}
			}
		}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"form": form, "reviewer_name": reviewerName})
}

func (a *API) startControlTest(w http.ResponseWriter, r *http.Request) {
	service, ok := a.monitoringService(w)
	if !ok {
		return
	}
	actor, program, control, ok := a.controlTestContext(w, r)
	if !ok {
		return
	}
	if err := a.requireMonitoringResponsibility(r.Context(), actor.TenantID, program, "PROGRAM", program.ID,
		authority.ResponsibilityOwner, program.OwnerPrincipalID, "program.assessment.create", 2); err != nil {
		httpx.WriteError(w, http.StatusForbidden, "control_test_forbidden", "The current Program owner must start the control test.")
		return
	}
	var input struct {
		TenantID       string `json:"tenant_id,omitempty"`
		LegalEntityID  string `json:"legal_entity_id,omitempty"`
		ProgramID      string `json:"program_id,omitempty"`
		FormID         string `json:"form_template_id"`
		FormVersion    int64  `json:"form_template_version"`
		ControlVersion int64  `json:"control_version"`
	}
	if err := httpx.DecodeJSON(w, r, &input); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "Select the published form revision.")
		return
	}
	if input.ControlVersion != control.Version {
		httpx.WriteError(w, http.StatusConflict, "control_revision_changed", "The control changed. Open it again before starting a test.")
		return
	}
	result, err := service.StartControlTest(r.Context(), actor, program.ID, control.ID,
		program.AuthorityPrincipalID, control.Name, control.Version, input.FormID, input.FormVersion)
	if err != nil {
		writeMonitoringError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, result)
}
