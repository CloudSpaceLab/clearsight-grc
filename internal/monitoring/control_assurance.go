package monitoring

import (
	"context"
	"strconv"

	"github.com/CloudSpaceLab/clearsight-grc/internal/evidence"
	"github.com/CloudSpaceLab/clearsight-grc/internal/formcontract"
)

const controlTestFormCode = "CONTROL-ASSURANCE-TEST"

func (s *Service) ControlTestForm(ctx context.Context, actor Actor, programID string) (FormTemplate, error) {
	forms, err := s.ListForms(ctx, actor, programID, 100)
	if err != nil {
		return FormTemplate{}, err
	}
	var found FormTemplate
	for _, form := range forms {
		if form.Code == controlTestFormCode && form.IsCurrent && form.Status == LifecycleActive {
			if found.ID != "" {
				return FormTemplate{}, ErrConflict
			}
			found = form
		}
	}
	if found.ID == "" {
		return FormTemplate{}, ErrInactive
	}
	for _, field := range found.Fields {
		if field.ID == "evidence_file" && field.Type == formcontract.TypeFile && field.Required {
			return found, nil
		}
	}
	return FormTemplate{}, ErrInvalid
}

func (s *Service) StartControlTest(ctx context.Context, actor Actor, programID, controlID, reviewer, name string, controlVersion int64, formID string, version int64) (evidence.Request, error) {
	form, err := s.ControlTestForm(ctx, actor, programID)
	if err != nil {
		return evidence.Request{}, err
	}
	if form.ID != formID || form.Version != version {
		return evidence.Request{}, ErrConflict
	}
	if s.requests == nil || controlID == "" || reviewer == "" || reviewer == actor.PrincipalID {
		return evidence.Request{}, ErrInvalid
	}
	fields := make([]evidence.Field, len(form.Fields))
	for index, field := range form.Fields {
		fields[index] = evidence.Field{ID: field.ID, SectionID: field.SectionID, Label: field.Label, Type: string(field.Type),
			Required: field.Required, Description: field.Description, Options: field.Options, AcceptedFormats: field.AcceptedFormats,
			Attestation: field.Attestation, Constraints: field.Constraints, Condition: field.Condition, Scoring: field.Scoring, Assessment: field.Assessment}
	}
	return s.requests.CreateRequest(ctx, evidence.CreateRequestInput{
		TenantID: actor.TenantID, LegalEntityID: actor.LegalEntityID, SubjectType: "PROGRAM", SubjectID: programID,
		Title: "Control test: " + name, Purpose: form.Purpose, WhyYou: "You own the control being tested.",
		Sensitivity: "INTERNAL", AudienceType: "INTERNAL", Deadline: s.now().UTC().AddDate(0, 0, 30),
		Recipient:        evidence.RecipientInput{Type: evidence.RecipientInternalPrincipal, PrincipalID: actor.PrincipalID},
		EstimatedMinutes: estimateMinutes(len(fields)),
		KnownFacts: map[string]string{"reviewer": reviewer, "control_implementation_id": controlID,
			"control_revision": strconv.FormatInt(controlVersion, 10)},
		Presentation: form.Presentation, ScoringMode: form.ScoringMode, ScoreProfile: form.ScoreProfile,
		Sections: form.Sections, Fields: fields, FormTemplateID: form.ID, FormTemplateVersion: form.Version,
		CreatedBy: actor.PrincipalID,
	})
}
