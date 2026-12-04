package evidence

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/CloudSpaceLab/clearsight-grc/internal/formcontract"
)

func validateControlTestAnswers(request Request, answers map[string]formcontract.AnswerValue) error {
	if request.KnownFacts["control_revision"] == "" || request.KnownFacts["control_implementation_id"] == "" ||
		request.FormTemplateID == "" || request.FormTemplateVersion < 1 {
		return nil
	}
	text := func(id string) string {
		if value := answers[id].Text; value != nil {
			return strings.TrimSpace(*value)
		}
		return ""
	}
	start, startErr := time.Parse(time.DateOnly, text("period_from"))
	end, endErr := time.Parse(time.DateOnly, text("period_to"))
	tested, testedErr := time.Parse(time.DateOnly, text("tested_on"))
	if startErr != nil || endErr != nil || testedErr != nil || end.Before(start) || tested.Before(end) {
		return fmt.Errorf("the reporting period must end on or before the test date")
	}
	population, populationErr := strconv.Atoi(text("population"))
	sample, sampleErr := strconv.Atoi(text("sample"))
	exceptions, exceptionsErr := strconv.Atoi(text("exceptions"))
	if populationErr != nil || sampleErr != nil || exceptionsErr != nil || sample < 1 || sample > population || exceptions < 0 || exceptions > sample {
		return fmt.Errorf("enter a sample within the population and an exception count within the sample")
	}
	if exceptions > 0 && len(text("handling")) < 15 {
		return fmt.Errorf("explain how the exceptions were handled")
	}
	return nil
}
