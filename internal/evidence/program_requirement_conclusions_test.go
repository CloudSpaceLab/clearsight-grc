package evidence

import (
	"errors"
	"testing"
	"time"

	"github.com/CloudSpaceLab/clearsight-grc/internal/formcontract"
)

func TestRequirementConclusionValidation(t *testing.T) {
	for _, decision := range []string{"SATISFIED", "PARTIALLY_SATISFIED", "NOT_SATISFIED", "REVIEWED", ""} {
		input := RecordRequirementConclusionInput{RequirementVersion: 1, SubmissionID: "submission", ReviewID: "review", Conclusion: decision, Rationale: "  Reviewed the supplied evidence.  "}
		want := decision != "REVIEWED" && decision != ""
		if validRequirementConclusion(&input) != want || input.Rationale != "Reviewed the supplied evidence." {
			t.Errorf("unexpected validation for %q", decision)
		}
		input.ReviewID = ""
		if validRequirementConclusion(&input) {
			t.Fatal("missing review accepted")
		}
	}
	input := RecordRequirementConclusionInput{RequirementVersion: 1, SubmissionID: "submission", ReviewID: "review", Conclusion: "SATISFIED", Rationale: "    short    "}
	if validRequirementConclusion(&input) {
		t.Fatal("short rationale accepted")
	}
}

func TestSatisfiedEvidence(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	tomorrow := now.Add(24 * time.Hour)
	tests := []struct {
		name   string
		change func(*Request, *Submission, *GroupReviewDecision)
		want   error
	}{
		{name: "reviewed complete and current"},
		{name: "incomplete", change: func(_ *Request, s *Submission, _ *GroupReviewDecision) {
			delete(s.Answers, "review_date")
		}, want: ErrConclusionIncomplete},
		{name: "expires at decision time", change: func(_ *Request, s *Submission, _ *GroupReviewDecision) {
			s.AnswerProvenance["review_date"] = AnswerProvenance{ExpiresAt: &now}
		}, want: ErrConclusionExpired},
		{name: "missing freshness record", change: func(_ *Request, s *Submission, _ *GroupReviewDecision) {
			delete(s.AnswerProvenance, "review_date")
		}, want: ErrConclusionExpired},
		{name: "future observation", change: func(_ *Request, s *Submission, _ *GroupReviewDecision) {
			s.Answers["review_date"] = formcontract.TextAnswer("2026-11-28")
		}, want: ErrConclusionExpired},
		{name: "validation failed", change: func(r *Request, s *Submission, _ *GroupReviewDecision) {
			r.Fields[0].ValidationBinding = &formcontract.ValidationBinding{BindingID: "binding", BindingVersion: 1, ValueField: "observed"}
			s.AnswerProvenance["review_date"] = AnswerProvenance{ExpiresAt: &tomorrow, Validations: []SourceResolution{
				{Mode: BindingUseValidate, BindingID: "binding", BindingVersion: 1, State: SourceResolutionInvalid},
			}}
		}, want: ErrConclusionIncomplete},
		{name: "file missing from pinned review", change: func(_ *Request, _ *Submission, g *GroupReviewDecision) {
			g.ArtifactIDs = []string{"another-document"}
		}, want: ErrConclusionArtifact},
		{name: "follow-up review", change: func(_ *Request, _ *Submission, g *GroupReviewDecision) {
			g.Outcome = reviewFollowUp
		}, want: ErrConclusionIncomplete},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := Request{Sections: []formcontract.Section{{ID: "privacy", Title: "Privacy controls"}}, Fields: []Field{
				{ID: "review_date", SectionID: "privacy", Label: "Review date", Type: "date", Required: true, AnswerValidityDays: 30},
				{ID: "record", SectionID: "privacy", Label: "Approved review", Type: "file", Required: true},
			}}
			submission := Submission{Answers: map[string]formcontract.AnswerValue{
				"review_date": formcontract.TextAnswer("2026-11-25"), "record": {ArtifactIDs: []string{"privacy-record"}},
			}, AnswerProvenance: map[string]AnswerProvenance{"review_date": {ExpiresAt: &tomorrow}}}
			group := GroupReviewDecision{GroupID: "privacy", Outcome: "REVIEWED", ArtifactIDs: []string{"privacy-record"}}
			if test.change != nil {
				test.change(&req, &submission, &group)
			}
			ids, err := satisfiedEvidence(req, submission, group, now)
			if !errors.Is(err, test.want) {
				t.Fatalf("got %v, want %v", err, test.want)
			}
			if err == nil && (len(ids) != 1 || ids[0] != "privacy-record") {
				t.Fatalf("wrong artifact pins: %v", ids)
			}
		})
	}
}

func TestSatisfiedArtifactRequiresIndependentScannedUpload(t *testing.T) {
	for _, test := range []struct {
		status   ArtifactStatus
		uploader string
		want     bool
	}{
		{ArtifactAvailable, "respondent", true},
		{ArtifactStoredUnscanned, "respondent", false},
		{ArtifactQuarantined, "respondent", false},
		{ArtifactAvailable, "reviewer", false},
		{ArtifactAvailable, "", false},
	} {
		if got := eligibleConclusionArtifact(Artifact{Status: test.status, CreatedBy: test.uploader}, "reviewer"); got != test.want {
			t.Errorf("status %s uploader %q: got %v, want %v", test.status, test.uploader, got, test.want)
		}
	}
}
