package monitoring

import (
	"github.com/CloudSpaceLab/clearsight-grc/internal/formcontract"
	"testing"
)

func TestNativeFormObservationDoesNotRequireOrInventRiskScore(t *testing.T) {
	check := MonitoringCheck{Thresholds: DefaultThresholds(), Measurement: &MeasurementSpec{Field: "hours", Unit: MeasurementDuration, DurationUnit: DurationHours, Limits: []MeasurementLimit{{Operator: OperatorLessOrEqual, Expected: "2"}}}}
	fields := []TemplateField{{ID: "hours", Label: "Utility downtime", Type: formcontract.TypeDecimal, Required: true}}
	for _, test := range []struct {
		value     string
		condition MeasurementCondition
		coverage  float64
	}{{"0", MeasurementConditionWithin, 1}, {"3", MeasurementConditionBreached, 1}, {"", MeasurementConditionUnknown, 0}} {
		answers := map[string]formcontract.AnswerValue{}
		if test.value != "" {
			answers["hours"] = formcontract.TextAnswer(test.value)
		}
		evaluation, measurement, err := evaluateFormObservation(check, fields, nil, answers)
		if test.value == "" && err == nil && measurement == nil && evaluation.Coverage == 0 && evaluation.Score == nil && evaluation.Band == RiskNotAssessed {
			continue
		}
		if err != nil || measurement == nil || measurement.Value != test.value || measurement.Condition != test.condition || evaluation.Coverage != test.coverage || evaluation.Score != nil || evaluation.Band != RiskNotAssessed {
			t.Fatalf("%q: evaluation=%+v measurement=%+v error=%v", test.value, evaluation, measurement, err)
		}
	}
	if _, _, err := evaluateFormObservation(MonitoringCheck{Thresholds: DefaultThresholds()}, fields, nil, nil); err == nil {
		t.Fatal("unconfigured measurement and absent scoring accepted")
	}
}
