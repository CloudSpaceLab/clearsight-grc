package evidence

import (
	"github.com/CloudSpaceLab/clearsight-grc/internal/formcontract"
	"testing"
)

func TestBranchKRIConsistency(t *testing.T) {
	for _, tc := range []struct {
		name    string
		answers map[string]string
		invalid bool
	}{
		{"working exceeds installed", map[string]string{"rotorInstalled": "1", "rotorFunctional": "2"}, true},
		{"working equals installed", map[string]string{"rotorInstalled": "2", "rotorFunctional": "2"}, false},
		{"working CCTV with faults", map[string]string{"cctv": "Yes", "faultyCameras": "2"}, true},
		{"faulty CCTV with no faults", map[string]string{"cctv": "No", "faultyCameras": "0"}, true},
		{"consistent faulty CCTV", map[string]string{"cctv": "No", "faultyCameras": "2"}, false},
		{"zero guards surveillance", map[string]string{"armed24": "Yes", "armedGuards": "0"}, true},
		{"guards present", map[string]string{"armed24": "Yes", "armedGuards": "2"}, false},
		{"missing count remains form concern", map[string]string{"armed24": "Yes"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateBranchKRIAnswers(Request{SubjectType: "BRANCH_KRI_RETURN"}, formcontract.TextAnswers(tc.answers))
			if (err != nil) != tc.invalid {
				t.Fatalf("invalid=%v error=%v", tc.invalid, err)
			}
			if err := validateBranchKRIAnswers(Request{SubjectType: "PROGRAM"}, formcontract.TextAnswers(tc.answers)); err != nil {
				t.Fatal("unrelated form affected", err)
			}
		})
	}
}
