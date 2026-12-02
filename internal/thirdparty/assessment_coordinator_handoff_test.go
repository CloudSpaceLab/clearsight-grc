package thirdparty

import (
	"errors"
	"testing"
	"time"
)

func TestCoordinatorHandoffBindsCurrentResponseAndSeparatesReview(t *testing.T) {
	current := Assessment{RequireCoordinatorHandoff: true, Status: AssessmentSubmitted, SubmissionID: "response-1", StartedByPrincipalID: "coordinator"}
	action := AssessmentTransitionRecord{ActorPrincipalID: "coordinator", At: time.Now().UTC(), CoordinatorAction: "forward"}
	if _, err := applyAssessmentCoordinatorHandoff(&current, action); !errors.Is(err, ErrInvalidAssessmentTransition) {
		t.Fatalf("forward before receipt: %v", err)
	}
	action.CoordinatorAction = "receive"
	action.ActorPrincipalID = "reviewer"
	if _, err := applyAssessmentCoordinatorHandoff(&current, action); !errors.Is(err, ErrInvalidAssessmentTransition) {
		t.Fatalf("reviewer recorded receipt: %v", err)
	}
	action.ActorPrincipalID = "coordinator"
	if _, err := applyAssessmentCoordinatorHandoff(&current, action); err != nil {
		t.Fatal(err)
	}
	if assessmentCoordinatorReviewReady(current, "reviewer") {
		t.Fatal("receipt alone allows review")
	}
	action.CoordinatorAction = "forward"
	if _, err := applyAssessmentCoordinatorHandoff(&current, action); err != nil {
		t.Fatal(err)
	}
	if !assessmentCoordinatorReviewReady(current, "reviewer") || assessmentCoordinatorReviewReady(current, "coordinator") {
		t.Fatal("independent review segregation failed")
	}
	current.SubmissionID = "response-2"
	if assessmentCoordinatorReviewReady(current, "reviewer") {
		t.Fatal("prior receipt authorized a corrected response")
	}
}
