package evidence

import (
	"context"
	"github.com/CloudSpaceLab/clearsight-grc/internal/formcontract"
	"testing"
)

func TestBranchAvailabilityPinnedEligibilityAndZeroSeparation(t *testing.T) {
	service, _, now := testCaptureService()
	request, err := service.CreateRequest(context.Background(), testRequestInput(now, []Field{{ID: "count", Label: "Faulty lights", Type: "integer", Required: true, AllowUnavailable: true, AllowNotApplicable: true}}))
	if err != nil {
		t.Fatal(err)
	}
	request.SubjectType = "BRANCH_KRI_RETURN"
	for _, availability := range []string{"UNAVAILABLE", "NOT_APPLICABLE"} {
		a := formcontract.AnswerValue{Availability: availability, AvailabilityReason: "Synthetic inspection source could not confirm this observation."}
		if a.Answered() {
			t.Fatal("availability treated as measured answer")
		}
		if err = service.validateAnswers(context.Background(), request, map[string]formcontract.AnswerValue{"count": a}); err != nil {
			t.Fatal(err)
		}
		a.Text = formcontract.TextAnswer("0").Text
		if service.validateAnswers(context.Background(), request, map[string]formcontract.AnswerValue{"count": a}) == nil {
			t.Fatal("availability with measured zero accepted")
		}
	}
	if err = service.validateAnswers(context.Background(), request, formcontract.TextAnswers(map[string]string{"count": "0"})); err != nil {
		t.Fatal(err)
	}
	request.Fields[0].AllowNotApplicable = false
	a := formcontract.AnswerValue{Availability: "NOT_APPLICABLE", AvailabilityReason: "No matching equipment is installed at this synthetic location."}
	if service.validateAnswers(context.Background(), request, map[string]formcontract.AnswerValue{"count": a}) == nil {
		t.Fatal("unpinned N/A accepted")
	}
	request.Fields[0].AllowNotApplicable = true
	a.AvailabilityReason = "short"
	if service.validateAnswers(context.Background(), request, map[string]formcontract.AnswerValue{"count": a}) == nil {
		t.Fatal("missing reason accepted")
	}
	request.SubjectType = "PROGRAM"
	a.AvailabilityReason = "Otherwise valid reason for isolation check."
	if service.validateAnswers(context.Background(), request, map[string]formcontract.AnswerValue{"count": a}) == nil {
		t.Fatal("branch availability leaked into another workflow")
	}
}
