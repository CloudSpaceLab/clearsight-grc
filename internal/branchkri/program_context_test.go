package branchkri

import "testing"

func TestProgramContextRequiresPinnedRevision(t *testing.T) {
	s := Scope{TenantID: "t", LegalEntityID: "e", ActorID: "a"}
	i := CycleInput{Name: "Synthetic context test", ReportingMonth: "2025-07", SubmissionDeadline: "2026-12-15", FormID: "f", FormVersion: 9, Assignments: []Assignment{{BranchID: "b", RespondentID: "a", ReviewerID: "r"}}}
	if i.Validate(s) != nil {
		t.Fatal("standalone rejected")
	}
	i.ProgramID = "01a23c31-e336-7535-bac5-6f410306f3ff"
	if i.Validate(s) == nil {
		t.Fatal("unpinned Program accepted")
	}
	i.ProgramVersion = 3
	if i.Validate(s) != nil {
		t.Fatal("pinned Program rejected")
	}
	i.ProgramID = ""
	if i.Validate(s) == nil {
		t.Fatal("orphan Program revision accepted")
	}
}
