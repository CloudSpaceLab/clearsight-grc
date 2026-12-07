package httpapi

import (
	"github.com/CloudSpaceLab/clearsight-grc/internal/evidence"
	"io"
	"mime"
	"net/http"
	"sort"
	"strconv"

	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/httpx"
)

func (a *API) getRCSAFirstLineResponse(w http.ResponseWriter, r *http.Request) {
	service, ok := a.rcsaService(w)
	if !ok {
		return
	}
	actor, scope, ok := a.rcsaActorScope(w, r)
	if !ok {
		return
	}
	unavailable := func() {
		httpx.WriteError(w, http.StatusNotFound, "rcsa_response_not_found", "This first-line response is unavailable.")
	}
	current, err := service.Get(r.Context(), scope, r.PathValue("id"))
	if err != nil || !a.canReadRCSACycle(r.Context(), actor, current.Cycle) {
		unavailable()
		return
	}
	cycle := current.Cycle
	if cycle.FirstLineDistributionID == "" || cycle.FirstLineResponseRevisionID == "" || a.deps.FormDistributions == nil || a.deps.Evidence == nil {
		unavailable()
		return
	}
	revisions, err := a.deps.FormDistributions.ListResponseRevisions(r.Context(), cycle.TenantID, cycle.LegalEntityID, cycle.FirstLineDistributionID, 100)
	if err != nil {
		unavailable()
		return
	}
	for _, rev := range revisions {
		if rev.ID != cycle.FirstLineResponseRevisionID {
			continue
		}
		requestID, _, _, complete := a.rcsaFirstLineContext(r.Context(), cycle)
		submission, err := a.deps.Evidence.GetSubmission(r.Context(), cycle.TenantID, rev.SubmissionID)
		if err != nil || !complete || requestID == "" || submission.RequestID != requestID || submission.SubmittedBy != cycle.FirstLineOwnerID {
			break
		}
		documents := make([]map[string]any, 0)
		ids := make(map[string]bool)
		for _, answer := range submission.Answers {
			for _, id := range answer.ArtifactIDs {
				ids[id] = true
			}
			if answer.Document != nil {
				ids[answer.Document.ArtifactID] = true
			}
		}
		query := r.URL.Query()
		if query.Has("artifact_id") || query.Has("revision_id") {
			artifactID := query.Get("artifact_id")
			if query.Get("revision_id") != rev.ID || !ids[artifactID] {
				unavailable()
				return
			}
			artifact, reader, err := a.deps.Evidence.OpenArtifact(r.Context(), cycle.TenantID, requestID, artifactID)
			if err != nil {
				unavailable()
				return
			}
			defer reader.Close()
			if artifact.SubmissionID != submission.ID {
				unavailable()
				return
			}
			documentProtection(w)
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": artifact.FileName}))
			w.Header().Set("Content-Length", strconv.FormatInt(artifact.SizeBytes, 10))
			_, _ = io.CopyN(w, reader, artifact.SizeBytes)
			return
		}
		ordered := make([]string, 0, len(ids))
		for id := range ids {
			ordered = append(ordered, id)
		}
		sort.Strings(ordered)
		for _, id := range ordered {
			artifact, err := a.deps.Evidence.GetArtifact(r.Context(), cycle.TenantID, requestID, id)
			if err == nil && artifact.SubmissionID == submission.ID && evidence.ArtifactUseAllowed(artifact.Status, artifact.DemoUnscannedAllowed) {
				documents = append(documents, map[string]any{"id": id, "file_name": artifact.FileName, "size_bytes": artifact.SizeBytes})
			}
		}
		documentProtection(w)
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"revision": responseRevisionJSON(rev), "answers": submission.Answers, "documents": documents,
		})
		return
	}
	unavailable()
}
