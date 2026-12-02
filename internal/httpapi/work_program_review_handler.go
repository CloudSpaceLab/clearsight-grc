package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/CloudSpaceLab/clearsight-grc/internal/authority"
	"github.com/CloudSpaceLab/clearsight-grc/internal/continuity"
	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/httpx"
	"github.com/CloudSpaceLab/clearsight-grc/internal/workflow"
)

func (a *API) actorProgramReviews(w http.ResponseWriter, r *http.Request) {
	actor, ok := verifiedWorkActor(w, r)
	if !ok {
		return
	}
	kind := r.PathValue("kind")
	command, status, materiality := "program.framework.approve", "PENDING", 4
	switch kind {
	case "framework-adoptions":
	case "assessment-responses":
		command, status, materiality = "program.assessment.review", "SUBMITTED", 3
	default:
		http.NotFound(w, r)
		return
	}

	unavailable := func(stage string, cause error) {
		if cause != nil && a.deps.Logger != nil {
			a.deps.Logger.ErrorContext(r.Context(), "Program review queue unavailable", "kind", kind, "stage", stage, "error", cause)
		}
		httpx.WriteError(w, http.StatusServiceUnavailable, "program_reviews_unavailable", "Program reviews are unavailable.")
	}
	if a.deps.Workflow == nil || a.deps.Continuity == nil || a.deps.Authority == nil {
		unavailable("storage", nil)
		return
	}
	var cursor string
	for name, values := range r.URL.Query() {
		if name == "tenant_id" && len(values) == 1 && values[0] == actor.TenantID {
			continue
		}
		if name != "cursor" || len(values) != 1 || len(values[0]) > 36 {
			httpx.WriteError(w, http.StatusBadRequest, "review_filter_invalid", "Reload Program reviews.")
			return
		}
		cursor = values[0]
	}
	candidates, err := a.deps.Workflow.ProgramReviewCandidates(r.Context(), actor.TenantID, actor.LegalEntityID, actor.PrincipalID, kind, cursor)
	if errors.Is(err, workflow.ErrInvalidWorkCursor) {
		httpx.WriteError(w, http.StatusBadRequest, "review_filter_invalid", "Reload Program reviews.")
		return
	}
	if err != nil {
		unavailable("candidate read", err)
		return
	}
	next := ""
	if len(candidates) > 25 {
		candidates = candidates[:25]
		next = candidates[24].ID
	}
	now := time.Now().UTC()
	inputs := make([]authority.ResolveInput, 0, len(candidates))
	for _, candidate := range candidates {
		inputs = append(inputs, authority.ResolveInput{TenantID: actor.TenantID, LegalEntityID: actor.LegalEntityID,
			ObjectType: "PROGRAM", ObjectID: candidate.ProgramID, Responsibility: authority.ResponsibilityAuthorizer,
			DecisionType: command, Materiality: materiality, At: now})
	}
	outcomes, err := resolveFormLibraryAuthority(r.Context(), a.deps.Authority, inputs)
	if err != nil || len(outcomes) != len(inputs) {
		unavailable("authority lookup", err)
		return
	}
	items := make([]workReviewItem, 0, len(outcomes))
	for i, outcome := range outcomes {
		row := candidates[i]
		if errors.Is(outcome.Err, authority.ErrNoRoute) || errors.Is(outcome.Err, authority.ErrAmbiguousRoute) {
			continue
		}
		if outcome.Err != nil {
			unavailable("authority resolution", outcome.Err)
			return
		}
		if row.AuthorityID == "" || !outcome.Resolution.AllowsPrincipalFor(actor.PrincipalID, row.AuthorityID) {
			continue
		}
		program, err := a.deps.Continuity.GetProgram(r.Context(), actor.TenantID, row.ProgramID)
		if err == nil && program.Program.LegalEntityID == actor.LegalEntityID {
			_, err = a.programForActor(r.Context(), program, nil)
		} else if err == nil {
			continue
		}
		if errors.Is(err, continuity.ErrNotFound) {
			continue
		}
		if err != nil {
			unavailable("Program visibility", err)
			return
		}
		if program.Program.AuthorityPrincipalID != row.AuthorityID {
			continue
		}
		templateCode := ""
		if kind == "framework-adoptions" {
			matched := false
			for _, adoption := range program.FrameworkAdoptions {
				if adoption.ID == row.ID && adoption.Version == row.Version && adoption.Status == continuity.FrameworkAdoptionPending {
					matched = true
					templateCode = adoption.TemplateCode
					break
				}
			}
			if !matched {
				continue
			}
		}
		items = append(items, workReviewItem{ID: row.ID, Kind: kind, Title: row.Title, Status: status, Version: row.Version,
			ProgramID: row.ProgramID, EditionID: row.EditionID, TemplateCode: templateCode, SubmissionID: row.SubmissionID, FormVersion: row.FormVersion})
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": next,
		"scope": map[string]string{"tenant_id": actor.TenantID, "legal_entity_id": actor.LegalEntityID, "principal_id": actor.PrincipalID}})
}
