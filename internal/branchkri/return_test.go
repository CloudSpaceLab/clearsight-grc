package branchkri

import (
	"errors"
	"testing"
	"time"
)

func TestIkejaPowerOutageReturnLifecycle(t *testing.T) {
	lagos := time.FixedZone("WAT", 3600)
	due := time.Date(2026, 12, 14, 23, 59, 59, 0, lagos)
	now := due.Add(time.Hour)
	r := Return{ID: "ikeja-return", Assignment: Assignment{BranchID: "ikeja", RespondentID: "program-owner", ReviewerID: "internal-auditor"},
		DefinitionID: "synthetic-branch-kri", DefinitionVersion: 3, Version: 1, State: ReturnNotStarted, DueDate: due}
	if !r.Overdue(now) {
		t.Fatal("missing return must appear overdue after cutoff")
	}
	submit := VerifiedResponse{ID: "initial-observation", ReturnID: r.ID, SubmittedBy: r.Assignment.RespondentID,
		DefinitionID: r.DefinitionID, DefinitionVersion: 3, SubmittedAt: now, Final: true}
	command := ReturnCommand{Action: SubmitReturn, ActorID: r.Assignment.RespondentID, ExpectedVersion: 1, ResponseID: submit.ID}
	submitted, initial, err := r.Transition(command, &submit, now)
	if err != nil || submitted.State != ReturnSubmitted || !submitted.Overdue(now) {
		t.Fatalf("late first submission: %+v %v", submitted, err)
	}
	accept := ReturnCommand{Action: AcceptReturn, ActorID: r.Assignment.RespondentID, ExpectedVersion: 2,
		ResponseID: submit.ID, Reason: "Confirm three hours without utility power against the outage log."}
	if _, _, err := submitted.Transition(accept, nil, now); !errors.Is(err, ErrReturnForbidden) {
		t.Fatalf("self approval: %v", err)
	}
	accept.ActorID = "evidence-respondent"
	if _, _, err := submitted.Transition(accept, nil, now); !errors.Is(err, ErrReturnForbidden) {
		t.Fatalf("unassigned reviewer: %v", err)
	}
	correction := accept
	correction.Action, correction.ActorID, correction.Reason = RequestCorrection, r.Assignment.ReviewerID,
		"The outage log shows three hours of utility downtime. Specify when backup power failed and when teller service resumed."
	returned, challenge, err := submitted.Transition(correction, nil, now)
	if err != nil || returned.State != ReturnNeedsCorrection {
		t.Fatalf("request correction: %+v %v", returned, err)
	}
	command.ExpectedVersion = 3
	if _, _, err := returned.Transition(command, &submit, now); !errors.Is(err, ErrReturnAction) {
		t.Fatalf("original reused: %v", err)
	}
	corrected := submit
	corrected.ID = "corrected-observation"
	command.ResponseID = corrected.ID
	corrected.DefinitionVersion = 4
	if _, _, err := returned.Transition(command, &corrected, now); !errors.Is(err, ErrReturnAction) {
		t.Fatalf("wrong pinned revision: %v", err)
	}
	corrected.DefinitionVersion = 3
	revised, resubmission, err := returned.Transition(command, &corrected, now)
	if err != nil || revised.State != ReturnSubmitted {
		t.Fatalf("resubmit: %+v %v", revised, err)
	}
	accept.ActorID, accept.ExpectedVersion, accept.ResponseID = r.Assignment.ReviewerID, 4, corrected.ID
	accept.Reason = "Verified the corrected outage timeline and 20-minute teller interruption before backup restored service."
	accepted, decision, err := revised.Transition(accept, nil, now)
	if err != nil || accepted.State != ReturnAccepted || accepted.Overdue(now) {
		t.Fatalf("independent acceptance: %+v %v", accepted, err)
	}
	if initial.ResponseID != submit.ID || challenge.ResponseID != submit.ID ||
		resubmission.ResponseID != corrected.ID || decision.ResponseID != corrected.ID || decision.Version != 5 {
		t.Fatalf("history did not retain exact response revisions")
	}
	if _, _, err := accepted.Transition(accept, nil, now); !errors.Is(err, ErrReturnConflict) {
		t.Fatalf("stale action: %v", err)
	}
}

func TestAcceptedCorrectionRetainsReportingUntilIndependentAcceptance(t *testing.T) {
	now := time.Now()
	r := Return{ID: "r", Version: 4, State: ReturnAccepted, CurrentResponseID: "accepted", AcceptedResponseID: "accepted", Assignment: Assignment{RespondentID: "owner", ReviewerID: "reviewer"}, DefinitionID: "f", DefinitionVersion: 6}
	command := ReturnCommand{Action: StartCorrection, ActorID: "owner", ExpectedVersion: 4, Reason: "Correct a source discrepancy", CorrectionDeadline: now.Add(time.Hour)}
	bad := command
	bad.ActorID = "reviewer"
	if _, _, err := r.Transition(bad, nil, now); !errors.Is(err, ErrReturnForbidden) {
		t.Fatal("reviewer started correction")
	}
	next, event, err := r.Transition(command, nil, now)
	if err != nil || next.State != ReturnNeedsCorrection || next.AcceptedResponseID != "accepted" || event.Action != StartCorrection {
		t.Fatalf("start: %+v %v", next, err)
	}
	response := VerifiedResponse{ID: "replacement", ReturnID: "r", SubmittedBy: "owner", DefinitionID: "f", DefinitionVersion: 6, SubmittedAt: now, Final: true}
	next, _, err = next.Transition(ReturnCommand{Action: SubmitReturn, ActorID: "owner", ExpectedVersion: 5, ResponseID: "replacement"}, &response, now)
	if err != nil || next.AcceptedResponseID != "accepted" {
		t.Fatal("submission changed accepted reporting")
	}
	next, _, err = next.Transition(ReturnCommand{Action: AcceptReturn, ActorID: "reviewer", ExpectedVersion: 6, ResponseID: "replacement", Reason: "Verified corrected source"}, nil, now)
	if err != nil || next.AcceptedResponseID != "replacement" {
		t.Fatal("independent acceptance did not promote replacement")
	}
}
