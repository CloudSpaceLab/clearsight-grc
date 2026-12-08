package httpapi

import (
	"errors"
	"github.com/CloudSpaceLab/clearsight-grc/internal/branchkri"
	"github.com/CloudSpaceLab/clearsight-grc/internal/evidence"
	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/httpx"
	"net/http"
)

func (a *API) saveBranchKRIContext(w http.ResponseWriter, r *http.Request) {
	actor, _, ok := a.riskActorScope(w, r)
	if !ok {
		return
	}
	reader, reads := a.deps.BranchKRI.(branchkri.CaptureReader)
	repo, writes := a.deps.BranchKRI.(branchkri.ContextRepository)
	if !reads || !writes {
		httpx.WriteError(w, 503, "branch_kri_unavailable", "Return context is unavailable.")
		return
	}
	var input struct {
		ExpectedVersion int64                   `json:"expected_version"`
		Context         branchkri.ReturnContext `json:"context"`
	}
	if err := httpx.DecodeJSON(w, r, &input); err != nil || input.Context.Validate() != nil {
		httpx.WriteError(w, 400, "branch_kri_context_invalid", "Check the source, dates and exception details.")
		return
	}
	id := r.PathValue("id")
	scope := branchkri.Scope{TenantID: actor.TenantID, LegalEntityID: actor.LegalEntityID, ActorID: actor.PrincipalID}
	capture, err := reader.Capture(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, 403, "branch_kri_context_forbidden", "Only the assigned owner can edit an open return.")
		return
	}
	selected, err := a.resolveOrganizationScopeSelection(r.Context(), actor, capture.BranchID, false)
	if err != nil || selected.ID != capture.BranchID {
		httpx.WriteError(w, 403, "branch_kri_context_forbidden", "The return is outside your branch access.")
		return
	}
	for id, detail := range input.Context.Details {
		if detail.Document == nil {
			continue
		}
		link := detail.Document
		if link.SourceType == "RCSA_CYCLE" {
			if !a.bindBranchKRIExistingRCSADocument(w, r, link) {
				return
			}
			detail.Document = link
			input.Context.Details[id] = detail
			continue
		}
		if a.deps.FormDistributions == nil || link.SubmissionID == "" || link.FieldID == "" || link.ArtifactID == "" || link.ResponseRevisionID == "" {
			httpx.WriteError(w, 422, "branch_kri_document_invalid", "Choose a saved document version available to your account.")
			return
		}
		page, err := a.deps.FormDistributions.ListDocuments(r.Context(), evidence.DocumentQuery{TenantID: actor.TenantID, LegalEntityID: actor.LegalEntityID, PrincipalID: actor.PrincipalID, SubmissionID: link.SubmissionID, FieldID: link.FieldID, ArtifactID: link.ArtifactID, ResponseRevisionID: link.ResponseRevisionID, Limit: 1})
		if err != nil || len(page.Items) != 1 {
			httpx.WriteError(w, 403, "branch_kri_document_forbidden", "This document version is unavailable to your account.")
			return
		}
		document := page.Items[0]
		link.FileName = document.FileName
		link.SHA256 = document.SHA256
		detail.Document = link
		input.Context.Details[id] = detail
	}
	version, err := repo.SaveContext(r.Context(), scope, id, input.ExpectedVersion, input.Context)
	switch {
	case errors.Is(err, branchkri.ErrReturnConflict):
		httpx.WriteError(w, 409, "branch_kri_context_conflict", "Reload the return before saving its context.")
	case err != nil:
		httpx.WriteError(w, 500, "branch_kri_context_failed", "The return context could not be saved.")
	default:
		httpx.WriteJSON(w, 200, map[string]int64{"version": version})
	}
}

// Reuses the existing RCSA first-line evidence access contract; this does not
// grant RCSA participants access to the broader shared document inventory.
func (a *API) bindBranchKRIExistingRCSADocument(w http.ResponseWriter, r *http.Request, link *branchkri.DocumentReference) bool {
	service, ok := a.rcsaService(w)
	if !ok {
		return false
	}
	actor, scope, ok := a.rcsaActorScope(w, r)
	if !ok {
		return false
	}
	deny := func() bool {
		httpx.WriteError(w, 404, "rcsa_response_not_found", "This first-line evidence version is unavailable.")
		return false
	}
	current, err := service.Get(r.Context(), scope, link.SourceID)
	if err != nil || !a.canReadRCSACycle(r.Context(), actor, current.Cycle) {
		return deny()
	}
	cycle := current.Cycle
	if cycle.FirstLineResponseRevisionID != link.ResponseRevisionID || a.deps.FormDistributions == nil || a.deps.Evidence == nil {
		return deny()
	}
	revisions, err := a.deps.FormDistributions.ListResponseRevisions(r.Context(), cycle.TenantID, cycle.LegalEntityID, cycle.FirstLineDistributionID, 100)
	if err != nil {
		return deny()
	}
	for _, rev := range revisions {
		if rev.ID != link.ResponseRevisionID {
			continue
		}
		requestID, _, _, complete := a.rcsaFirstLineContext(r.Context(), cycle)
		submission, err := a.deps.Evidence.GetSubmission(r.Context(), cycle.TenantID, rev.SubmissionID)
		if err != nil || !complete || requestID == "" || submission.RequestID != requestID || submission.SubmittedBy != cycle.FirstLineOwnerID {
			return deny()
		}
		fieldID := ""
		for key, answer := range submission.Answers {
			for _, artifactID := range answer.ArtifactIDs {
				if artifactID == link.ArtifactID {
					fieldID = key
				}
			}
			if answer.Document != nil && answer.Document.ArtifactID == link.ArtifactID {
				fieldID = key
			}
		}
		if fieldID == "" {
			return deny()
		}
		artifact, err := a.deps.Evidence.GetArtifact(r.Context(), cycle.TenantID, requestID, link.ArtifactID)
		if err != nil || artifact.SubmissionID != submission.ID || !evidence.ArtifactUseAllowed(artifact.Status, artifact.DemoUnscannedAllowed) {
			return deny()
		}
		link.SubmissionID = submission.ID
		link.FieldID = fieldID
		link.FileName = artifact.FileName
		link.SHA256 = artifact.SHA256
		return true
	}
	return deny()
}
