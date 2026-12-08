package evidence

import (
	"fmt"
	"github.com/CloudSpaceLab/clearsight-grc/internal/formcontract"
	"strconv"
	"strings"
)

// These consistency checks apply only to branch reporting answers. Missing and
// typed-value validation remains owned by the pinned form contract.
func validateBranchKRIAnswers(request Request, answers map[string]formcontract.AnswerValue) error {
	if request.SubjectType != "BRANCH_KRI_RETURN" {
		return nil
	}
	text := func(id string) string {
		if value := answers[id].Text; value != nil {
			return strings.TrimSpace(*value)
		}
		return ""
	}
	count := func(id string) (int64, bool) {
		value, err := strconv.ParseInt(text(id), 10, 64)
		return value, err == nil
	}
	installed, hasInstalled := count("rotorInstalled")
	working, hasWorking := count("rotorFunctional")
	if hasInstalled && hasWorking && working > installed {
		return fmt.Errorf("working rotor doors cannot exceed installed rotor doors")
	}
	cameras, hasCameras := count("faultyCameras")
	if hasCameras && ((text("cctv") == "Yes" && cameras > 0) || (text("cctv") == "No" && cameras == 0)) {
		return fmt.Errorf("CCTV status and the faulty-camera count conflict; reconcile both answers")
	}
	guards, hasGuards := count("armedGuards")
	if hasGuards && guards == 0 && text("armed24") == "Yes" {
		return fmt.Errorf("24-hour armed surveillance cannot be confirmed with zero armed guards")
	}
	return nil
}
