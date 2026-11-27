package evidence

import "testing"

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
