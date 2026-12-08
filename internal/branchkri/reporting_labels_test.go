package branchkri

import (
	"strings"
	"testing"
)

func TestReportingLabelsBounded(t *testing.T) {
	s := Scope{TenantID: "t", LegalEntityID: "e", ActorID: "a"}
	i := CycleInput{Name: "Synthetic cycle", ReportingMonth: "2026-06", SubmissionDeadline: "2026-12-14", FormID: "f", FormVersion: 3, Assignments: []Assignment{{BranchID: "b", RespondentID: "a", ReviewerID: "r", Region: "Synthetic Lagos", Directorate: "Synthetic South West"}}}
	if err := i.Validate(s); err != nil {
		t.Fatal(err)
	}
	i.Assignments[0].Region = strings.Repeat("x", 161)
	if i.Validate(s) == nil {
		t.Fatal("oversized reporting label accepted")
	}
}
