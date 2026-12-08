//go:build postgres

package branchkri

import (
	"context"
	"encoding/json"
	"github.com/CloudSpaceLab/clearsight-grc/internal/formcontract"
)

func (r *PostgresRepository) ListReturns(ctx context.Context, scope Scope, branchID, returnID string) ([]ReturnSummary, error) {
	rows, err := r.pool.Query(ctx, `
        SELECT a.id::text,c.id::text,c.name,b.name,to_char(c.reporting_month,'YYYY-MM'),
          coalesce((a.correction_deadline AT TIME ZONE 'Africa/Lagos')::date,c.submission_deadline)::text,f.name,c.form_template_version,p.display_name,q.display_name,a.state,a.version,coalesce(a.current_response_id::text,''),(q.id::text=$5 AND a.state='SUBMITTED'),(p.id::text=$5 AND a.state IN ('NOT_STARTED','NEEDS_CORRECTION')),CASE WHEN $4<>'' THEN jsonb_build_object('id',f.id,'code',f.code,'version',f.version,'fields',f.fields,'sections',f.sections,'score_profile',f.score_profile,'purpose',f.purpose) END,f.fields,f.sections,f.score_profile,coalesce(submission.answers,'{}'::jsonb),a.region,a.directorate,coalesce(a.accepted_response_id::text,''),(p.id::text=$5 AND a.state='ACCEPTED'),coalesce(c.program_id::text,''),coalesce(c.program_version,0),c.program_name
        FROM branch_kri_returns a
        JOIN branch_kri_cycles c
          ON c.id=a.cycle_id AND c.tenant_id=a.tenant_id AND c.legal_entity_id=a.legal_entity_id
        JOIN organization_scopes b
          ON b.id=a.branch_scope_id AND b.tenant_id=a.tenant_id AND b.legal_entity_id=a.legal_entity_id
        JOIN monitoring_form_templates f
          ON f.id=c.form_template_id AND f.version=c.form_template_version AND f.tenant_id=c.tenant_id AND f.legal_entity_id=c.legal_entity_id
        LEFT JOIN capture_response_revisions response ON response.tenant_id=a.tenant_id AND response.legal_entity_id=a.legal_entity_id AND response.id=coalesce(a.accepted_response_id,a.current_response_id)
        LEFT JOIN capture_submissions submission ON submission.tenant_id=response.tenant_id AND submission.id=response.submission_id
        JOIN principals p ON p.id=a.respondent_principal_id AND p.tenant_id=a.tenant_id
        JOIN principals q ON q.id=a.reviewer_principal_id AND q.tenant_id=a.tenant_id
        WHERE a.tenant_id::text=$1 AND a.legal_entity_id::text=$2 AND a.branch_scope_id::text=$3
          AND ($4='' OR a.id::text=$4)
          AND ($5 IN (p.id::text,q.id::text) OR EXISTS (
             SELECT 1 FROM outbox_events e WHERE e.tenant_id=c.tenant_id AND e.aggregate_type='BRANCH_KRI_CYCLE'
               AND e.aggregate_id=c.id AND e.event_type='BRANCH_KRI_CYCLE_CREATED' AND e.payload->>'actor_id'=$5
          ))
        ORDER BY c.reporting_month DESC, a.id DESC LIMIT 101`, scope.TenantID, scope.LegalEntityID, branchID, returnID, scope.ActorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]ReturnSummary, 0)
	for rows.Next() {
		var v ReturnSummary
		var fields, sections, profile, answers []byte
		if err := rows.Scan(&v.ID, &v.CycleID, &v.CycleName, &v.BranchName, &v.ReportingMonth, &v.Deadline, &v.DefinitionName,
			&v.DefinitionVersion, &v.RespondentName, &v.ReviewerName, &v.State, &v.Version, &v.CurrentResponseID, &v.CanReview, &v.CanCapture, &v.Definition, &fields, &sections, &profile, &answers, &v.Region, &v.Directorate, &v.AcceptedResponseID, &v.CanCorrect, &v.ProgramID, &v.ProgramVersion, &v.ProgramName); err != nil {
			return nil, err
		}
		contract := formcontract.Contract{ScoringMode: formcontract.ScoringRisk}
		values := map[string]formcontract.AnswerValue{}
		if err := json.Unmarshal(fields, &contract.Fields); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(sections, &contract.Sections); err != nil {
			return nil, err
		}
		if len(profile) > 0 && string(profile) != "null" {
			if err := json.Unmarshal(profile, &contract.ScoreProfile); err != nil {
				return nil, err
			}
		}
		if err := json.Unmarshal(answers, &values); err != nil {
			return nil, err
		}
		visible, err := formcontract.VisibleFields(contract, values)
		if err != nil {
			return nil, err
		}
		completed, expected, unavailable, explicitNA := 0, len(contract.Fields), 0, 0
		for _, field := range visible {
			if a := values[field.ID]; a.Answered() || a.Availability != "" {
				if a.Availability == "UNAVAILABLE" {
					unavailable++
				}
				if a.Availability == "NOT_APPLICABLE" {
					explicitNA++
				}
				completed++
			}
		}
		notApplicable := explicitNA
		shown := map[string]bool{}
		for _, field := range visible {
			shown[field.ID] = true
		}
		for _, field := range contract.Fields {
			if !shown[field.ID] && field.Condition != nil && values[field.Condition.FieldID].Answered() {
				notApplicable++
			}
		}
		completed += notApplicable - explicitNA
		v.Unavailable = &unavailable
		v.Completed, v.Expected, v.NotApplicable = &completed, &expected, &notApplicable
		if contract.ScoreProfile != nil && v.CurrentResponseID != "" {
			scored, err := formcontract.EvaluateScoreProfile(*contract.ScoreProfile, contract, values)
			if err != nil {
				return nil, err
			}
			exceptions := 0
			for _, contribution := range scored.ContributionResults {
				if contribution.Points == 100 {
					exceptions++
				}
			}
			v.Exceptions = &exceptions
		}
		result = append(result, v)
	}
	return result, rows.Err()
}
