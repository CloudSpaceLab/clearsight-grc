package httpapi

import (
	"encoding/json"
	"github.com/CloudSpaceLab/clearsight-grc/internal/branchkri"
	"github.com/CloudSpaceLab/clearsight-grc/internal/continuity"
	"github.com/CloudSpaceLab/clearsight-grc/internal/formcontract"
	"github.com/CloudSpaceLab/clearsight-grc/internal/identity"
	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/httpx"
	"net/http"
)

func (a *API) bindBranchKRIFollowup(w http.ResponseWriter, r *http.Request, input *continuity.CreateMatterInput) bool {
	actor, err := identity.Require(r.Context())
	if err != nil {
		return false
	}
	reader, ok := a.deps.BranchKRI.(branchkri.RegisterReader)
	history, hasHistory := a.deps.BranchKRI.(branchkri.ReviewRepository)
	if !ok || !hasHistory {
		httpx.WriteError(w, 503, "branch_kri_unavailable", "The saved KRI source is unavailable.")
		return false
	}
	scope := branchkri.Scope{TenantID: actor.TenantID, LegalEntityID: actor.LegalEntityID, ActorID: actor.PrincipalID}
	items, err := reader.ListReturns(r.Context(), scope, input.OrganizationScopeID, input.SourceID)
	if err != nil || len(items) != 1 || items[0].AcceptedResponseID == "" || input.Type != continuity.MatterControlGap {
		httpx.WriteError(w, 422, "branch_kri_followup_source_invalid", "Choose an accepted KRI exception in this branch.")
		return false
	}
	source := items[0]
	entries, err := history.ReviewHistory(r.Context(), scope, input.OrganizationScopeID, input.SourceID)
	if err != nil {
		httpx.WriteError(w, 503, "branch_kri_unavailable", "The accepted KRI source could not be loaded.")
		return false
	}
	var contract formcontract.Contract
	contract.ScoringMode = formcontract.ScoringRisk
	if json.Unmarshal(source.Definition, &contract) != nil || contract.ScoreProfile == nil {
		httpx.WriteError(w, 422, "branch_kri_followup_source_invalid", "The pinned KRI policy is unavailable.")
		return false
	}
	allowed := []string{actor.PrincipalID}
	for _, entry := range entries {
		if entry.ResponseID == source.AcceptedResponseID && (entry.Action == branchkri.SubmitReturn || entry.Action == branchkri.AcceptReturn) {
			allowed = append(allowed, entry.ActorID)
		}
	}
	answers := map[string]formcontract.AnswerValue{}
	for _, entry := range entries {
		if entry.Action == branchkri.SubmitReturn && entry.ResponseID == source.AcceptedResponseID {
			var values []struct {
				ID    string                   `json:"id"`
				Value formcontract.AnswerValue `json:"value"`
			}
			if json.Unmarshal(entry.Observations, &values) != nil {
				return false
			}
			for _, v := range values {
				answers[v.ID] = v.Value
			}
			break
		}
	}
	score, err := formcontract.EvaluateScoreProfile(*contract.ScoreProfile, contract, answers)
	exception := false
	if err == nil {
		for _, c := range contract.ScoreProfile.Contributions {
			if c.Predicate.FieldID == input.TriggerID {
				for _, result := range score.ContributionResults {
					if result.ID == c.ID && result.Points > 0 {
						exception = true
					}
				}
			}
		}
	}
	if !exception {
		httpx.WriteError(w, 422, "branch_kri_followup_source_invalid", "Choose an exception in the accepted response; draft observations cannot create this follow-up.")
		return false
	}
	input.Scope, _ = json.Marshal(continuity.MatterAccessPolicy{Access: continuity.MatterAccessRestricted, AllowedPrincipalIDs: allowed})
	input.OwnerPrincipalID = actor.PrincipalID
	input.TriggerType = "BRANCH_KRI_EXCEPTION"
	input.TriggerKey = "branch-kri:" + source.ID + ":" + input.TriggerID
	input.KnownFacts, _ = json.Marshal(map[string]any{"return_id": source.ID, "response_id": source.AcceptedResponseID, "question_id": input.TriggerID, "question_revision": source.DefinitionVersion, "policy_revision": contract.ScoreProfile.Version, "reporting_month": source.ReportingMonth})
	return true
}
