package monitoring

import "github.com/CloudSpaceLab/clearsight-grc/internal/formcontract"

// A native observation need not invent a scored-question denominator. Preserve
// its own value and condition while leaving the unrelated risk score unassessed.
func evaluateFormObservation(check MonitoringCheck, fields []TemplateField, scored []FormField, answers map[string]formcontract.AnswerValue) (Evaluation, *NativeMeasurement, error) {
	measurement, err := CaptureFormMeasurement(check.Measurement, fields, answers)
	if err != nil {
		return Evaluation{}, nil, err
	}
	if len(scored) == 0 && check.Measurement != nil {
		evaluation := Evaluation{Band: RiskNotAssessed, RuleResults: []RuleResult{}}
		if measurement != nil && measurement.Value != "" {
			evaluation.Coverage = 1
		}
		return evaluation, measurement, nil
	}
	evaluation, err := EvaluateForm(scored, answers, check.Thresholds)
	return evaluation, measurement, err
}
