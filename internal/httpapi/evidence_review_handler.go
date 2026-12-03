package httpapi

import (
	"errors"
	"net/http"

	"github.com/CloudSpaceLab/clearsight-grc/internal/authority"
	"github.com/CloudSpaceLab/clearsight-grc/internal/continuity"
	"github.com/CloudSpaceLab/clearsight-grc/internal/evidence"
	"github.com/CloudSpaceLab/clearsight-grc/internal/identity"
	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/httpx"
	"github.com/CloudSpaceLab/clearsight-grc/internal/thirdparty"
)

func (a *API) getEvidenceReviewSubmission(w http.ResponseWriter, r *http.Request) {
	service, ok := a.evidenceService(w)
	if !ok {
		return
	}
	actor, err := identity.Require(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "identity_required", "A verified sign-in is required.")
		return
	}
	request, err := service.GetRequestForEntity(r.Context(), actor.TenantID, actor.LegalEntityID, r.PathValue("id"))
	if evidenceRequestUnavailable(err) {
		httpx.WriteError(w, http.StatusNotFound, "not_found", "Submitted evidence response not found.")
		return
	}
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "submission_failed", "The submitted evidence response could not be loaded.")
		return
	}
	if !a.canReviewEvidenceSubmission(r, request, actor) {
		httpx.WriteError(w, http.StatusNotFound, "not_found", "Submitted evidence response not found.")
		return
	}
	submission, err := service.GetSubmissionForRequest(r.Context(), actor.TenantID, request.ID)
	if errors.Is(err, evidence.ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "not_found", "Submitted evidence response not found.")
		return
	}
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "submission_failed", "The submitted evidence response could not be loaded.")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, submission)
}

func (a *API) canReviewEvidenceSubmission(r *http.Request, request evidence.Request, actor identity.Actor) bool {
	ctx := r.Context()
	if request.Origin.Type != thirdparty.AddressVerificationRequestOrigin {
		return a.canReadEvidenceRequest(ctx, request) && evidence.RequestReviewableBy(request, actor.PrincipalID)
	}
	if a.deps.Continuity == nil || a.deps.Authority == nil || request.SubjectType != "MATTER" ||
		request.Status != evidence.RequestSubmitted || request.Recipient.PrincipalID == actor.PrincipalID {
		return false
	}
	matter, err := a.deps.Continuity.GetMatter(ctx, actor.TenantID, request.SubjectID)
	if err != nil || !canReadMatterAggregate(ctx, matter) || matter.Matter.LegalEntityID != actor.LegalEntityID {
		return false
	}
	action := matterActionByID(matter, request.Origin.ID)
	if action == nil || action.OwnerPrincipalID != request.Recipient.PrincipalID {
		return false
	}
	assignment, err := a.deps.Continuity.CurrentActionAssignmentVersion(ctx, actor.TenantID, request.SubjectID, action.ID)
	if err != nil || assignment != request.Origin.Version {
		return false
	}
	for _, contract := range matter.VerificationContracts {
		if contract.ActionID == action.ID && contract.Status == continuity.VerificationActive && contract.AuthorityPrincipalID != "" &&
			a.validateStoredResponsibilityActor(ctx, actor.TenantID, actor.LegalEntityID, "VERIFICATION_CONTRACT", contract.ID,
				"matter.outcome.record", max(4, matter.Matter.Priority), authority.ResponsibilityReviewer, contract.AuthorityPrincipalID) == nil {
			return true
		}
	}
	return false
}
