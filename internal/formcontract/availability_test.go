package formcontract

import "testing"

func TestAvailabilityIsNotMeasuredZeroOrApprovedNADenominator(t *testing.T) {
	c := Contract{ScoringMode: ScoringRisk, Sections: []Section{{ID: "g", Title: "Group"}}, Fields: []Field{{ID: "a", SectionID: "g", Label: "First", Type: TypeInteger, AllowUnavailable: true, AllowNotApplicable: true}, {ID: "b", SectionID: "g", Label: "Second", Type: TypeInteger}}}
	p := ScoreProfile{Version: "staging-test", Mode: ScoringRisk, Bands: DefaultConcernBands(), Contributions: []ScoreContribution{{ID: "a", Weight: 50, Predicate: Predicate{FieldID: "a", Operator: PredicateGreaterThan, Values: []string{"0"}}, MatchPoints: 100, Missing: MissingZero}, {ID: "b", Weight: 50, Predicate: Predicate{FieldID: "b", Operator: PredicateGreaterThan, Values: []string{"0"}}, MatchPoints: 100, Missing: MissingIndeterminate}}}
	a := TextAnswers(map[string]string{"a": "0", "b": "0"})
	zero, err := EvaluateScoreProfile(p, c, a)
	if err != nil || !zero.Final || zero.RawScore == nil || *zero.RawScore != 0 {
		t.Fatalf("zero: %#v %v", zero, err)
	}
	a["a"] = AnswerValue{Availability: "UNAVAILABLE", AvailabilityReason: "The synthetic inspection source is unavailable."}
	unknown, err := EvaluateScoreProfile(p, c, a)
	if err != nil || unknown.Final || unknown.RawScore != nil || unknown.Coverage != 0.5 {
		t.Fatalf("unknown: %#v %v", unknown, err)
	}
	a["a"] = AnswerValue{Availability: "NOT_APPLICABLE", AvailabilityReason: "The synthetic branch has no matching equipment."}
	na, err := EvaluateScoreProfile(p, c, a)
	if err != nil || !na.Final || na.Coverage != 1 || na.RawScore == nil || *na.RawScore != 0 {
		t.Fatalf("N/A: %#v %v", na, err)
	}
	c.Fields[0].AllowNotApplicable = false
	if _, err = EvaluateScoreProfile(p, c, a); err == nil {
		t.Fatal("unpinned N/A excluded")
	}
}
